// tus integration tests (add-tus-uploads): real protocol round-trips
// against the full middleware chain (versioned → authed → mux → tus
// wrapper → tusd) with a minimal hand-rolled tus client (net/http):
// creation-with-upload, mid-upload kill + byte-exact HEAD resume, checksum
// rejection, scoped-key enforcement, blob-store parity with the batch
// lane, and the expiration sweep (unit part lives in tus_internal_test.go).
package server_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// --- minimal tus client (creation, creation-with-upload, PATCH, HEAD) ------

type tusClient struct {
	base  *url.URL // server base
	token string
	http  *http.Client
}

func (tc tusClient) do(method, path string, body io.Reader, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(method, tc.base.String()+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	if tc.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return tc.http.Do(req)
}

// tusMeta serializes Upload-Metadata pairs (tus format: key base64, comma
// separated).
func tusMeta(kv ...[2]string) string {
	var parts []string
	for _, p := range kv {
		parts = append(parts, p[0]+" "+base64.StdEncoding.EncodeToString([]byte(p[1])))
	}
	return strings.Join(parts, ",")
}

// create starts an upload (optionally with the full body —
// creation-with-upload). Returns the Location path (mount-relative).
func (tc tusClient) create(t *testing.T, mount string, length int64, meta string, body []byte) (string, http.Header) {
	t.Helper()
	hdr := map[string]string{
		"Upload-Length":   fmt.Sprint(length),
		"Upload-Metadata": meta,
	}
	var rd io.Reader
	if body != nil {
		hdr["Content-Type"] = "application/offset+octet-stream"
		rd = bytes.NewReader(body)
	}
	resp, err := tc.do(http.MethodPost, mount, rd, hdr)
	if err != nil {
		t.Fatalf("tus create: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("tus create = %d: %s", resp.StatusCode, b)
	}
	loc := resp.Header.Get("Location")
	if loc == "" {
		t.Fatal("tus create: no Location header")
	}
	return loc, resp.Header
}

// headOffset queries the server's current byte offset (resume anchor).
func (tc tusClient) headOffset(t *testing.T, loc string) int64 {
	t.Helper()
	resp, err := tc.do(http.MethodHead, loc, nil, nil)
	if err != nil {
		t.Fatalf("tus head: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tus head = %d", resp.StatusCode)
	}
	off, err := strconv.ParseInt(resp.Header.Get("Upload-Offset"), 10, 64)
	if err != nil {
		t.Fatalf("tus head: Upload-Offset %q: %v", resp.Header.Get("Upload-Offset"), err)
	}
	return off
}

// headOffsetOrReaped is headOffset that accepts the consumer-won race on
// a COMPLETED upload: the completion pool promotes + reaps the staged
// upload off-request, so a lagging HEAD can legitimately see 404 —
// gone=true then, and the caller proves the body was complete via the
// landed attachment row (finish only fires for a full upload).
func (tc tusClient) headOffsetOrReaped(t *testing.T, loc string) (off int64, gone bool) {
	t.Helper()
	resp, err := tc.do(http.MethodHead, loc, nil, nil)
	if err != nil {
		t.Fatalf("tus head: %v", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		off, err := strconv.ParseInt(resp.Header.Get("Upload-Offset"), 10, 64)
		if err != nil {
			t.Fatalf("tus head: Upload-Offset %q: %v", resp.Header.Get("Upload-Offset"), err)
		}
		return off, false
	case http.StatusNotFound:
		return 0, true // already promoted + reaped by the consumer
	default:
		t.Fatalf("tus head = %d", resp.StatusCode)
		return 0, false
	}
}

// patch appends body at offset; returns the new offset (204 contract).
func (tc tusClient) patch(t *testing.T, loc string, offset int64, body []byte) int64 {
	t.Helper()
	resp, err := tc.do(http.MethodPatch, loc, bytes.NewReader(body), map[string]string{
		"Upload-Offset": fmt.Sprint(offset),
		"Content-Type":  "application/offset+octet-stream",
	})
	if err != nil {
		t.Fatalf("tus patch: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("tus patch = %d: %s", resp.StatusCode, b)
	}
	off, err := strconv.ParseInt(resp.Header.Get("Upload-Offset"), 10, 64)
	if err != nil {
		t.Fatalf("tus patch: Upload-Offset %q: %v", resp.Header.Get("Upload-Offset"), err)
	}
	return off
}

func tusMount(project, testRun string) string {
	return "/api/v1/projects/" + project + "/testruns/" + testRun + "/attachments/upload"
}

func tusResource(project, testRun, id string) string {
	return tusMount(project, testRun) + "/" + id
}

// --- fixtures ------------------------------------------------------------------

// seedResultWithAttachmentRef uploads a live testRun + one result JSON that
// DECLARES an attachment source (late-attachment linking target) and returns
// the testRun id.
func seedResultWithAttachmentRef(t *testing.T, e *env, source string) string {
	t.Helper()
	status, _, body := postJSON(t, e, "/api/v1/projects/ci/testruns",
		map[string]any{"external_ref": "tus-" + source})
	if status != http.StatusCreated {
		t.Fatalf("create testRun = %d: %v", status, body)
	}
	runID, _ := body["id"].(string)
	sum := sha256.Sum256([]byte(source))
	result := map[string]any{
		"uuid":   "9a0f6c3e-" + hex.EncodeToString(sum[:2]) + "-4bbb-9002-" + hex.EncodeToString(sum[2:8]),
		"name":   "upload flow " + source,
		"status": "passed",
		"stage":  "finished",
		"start":  time.Now().UnixMilli() - 1000,
		"stop":   time.Now().UnixMilli(),
		"attachments": []map[string]any{{
			"name": source, "source": source, "type": "video/mp4",
		}},
	}
	status, _, body = postJSON(t, e, "/api/v1/projects/ci/testruns/"+runID+"/results", result)
	if status != http.StatusOK {
		t.Fatalf("post result = %d: %v", status, body)
	}
	return runID
}

func postJSON(t *testing.T, e *env, path string, v any) (int, http.Header, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := e.client.Post(e.ts.URL+path, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.Unmarshal(readAll(t, resp.Body), &parsed)
	return resp.StatusCode, resp.Header, parsed
}

func readAll(t *testing.T, r io.Reader) []byte {
	t.Helper()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// waitFor polls cond until true or the deadline (consumer + finisher run
// async behind the HTTP response).
func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func attachmentRow(t *testing.T, e *env, hash string) (name, ref, resultID string, ok bool) {
	t.Helper()
	err := e.dbh.Read.QueryRow(
		`SELECT name, ref, result_id FROM attachments WHERE hash = ?`, hash).
		Scan(&name, &ref, &resultID)
	if err == sql.ErrNoRows {
		return "", "", "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	return name, ref, resultID, true
}

// --- the tests -----------------------------------------------------------------

// TestTusRoundTrip: creation-with-upload lands the finished file in the
// content-addressed blob store (sharded layout), links the attachments row
// (late-attachment by source base name), emits attachment.stored on the SSE
// stream, and serves the bytes via /files.
func TestTusRoundTrip(t *testing.T) {
	e := newEnv(t, nil)
	runID := seedResultWithAttachmentRef(t, e, "video-1-attachment.mp4")

	content := bytes.Repeat([]byte("testorama-tus-payload-"), 90000) // ~2 MB
	hash := sha256.Sum256(content)
	hashHex := hex.EncodeToString(hash[:])

	sse := openSSE(t, e, "project.ci", "")
	t.Cleanup(sse.close)

	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	loc, hdr := tc.create(t, tusMount("ci", runID), int64(len(content)), tusMeta(
		[2]string{"filename", "video-1-attachment.mp4"},
		[2]string{"mime", "video/mp4"},
		[2]string{"sha256", string(hash[:])}, // digest BYTES; tus metadata base64s them
	), content)

	// Location: mount-relative, points back at this testRun's mount.
	want := tusMount("ci", runID)
	if !strings.HasPrefix(loc, want) {
		t.Fatalf("Location %q is not under the mount %q", loc, want)
	}
	if loc == want {
		t.Fatalf("Location %q misses the upload id", loc)
	}
	if got := hdr.Get("Tus-Resumable"); got != "1.0.0" {
		t.Fatalf("Tus-Resumable = %q", got)
	}
	// Creation-with-upload carried the whole body: offset complete —
	// unless the completion consumer already reaped the finished upload
	// (404; the row assertions below then prove the body was complete).
	if off, gone := tc.headOffsetOrReaped(t, loc); !gone && off != int64(len(content)) {
		t.Fatalf("offset after creation-with-upload = %d, want %d", off, len(content))
	}

	// Consumer: blob + attachments row + SSE event.
	waitFor(t, 10*time.Second, "attachments row", func() bool {
		_, _, _, ok := attachmentRow(t, e, hashHex)
		return ok
	})
	frame := sse.wait(t, 10*time.Second, events.AttachmentStored, hashHex)
	if !strings.Contains(frame.data, `"via":"tus"`) {
		t.Fatalf("attachment.stored not marked via tus: %s", frame.data)
	}

	// Sharded blob layout: {org}/blobs/{hash[:2]}/{hash} under the fs root
	// (add-orgs-tenancy rule 7b — the org owns its objects).
	blobPath := filepath.Join(e.store.Root(), model.DefaultOrgID, "blobs", hashHex[:2], hashHex)
	got, err := os.ReadFile(blobPath) //nolint:gosec // G304: the test's own storage root (the env's temp objects dir): the sharded blob path built from the attachment's hash (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("sharded blob: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatal("blob content differs from upload")
	}

	// Attachment row linkage: result declared source → same run.
	name, ref, resultID, ok := attachmentRow(t, e, hashHex)
	if !ok || name != "video-1-attachment.mp4" || ref != model.DefaultOrgID+"/blobs/"+hashHex || resultID == "" {
		t.Fatalf("attachment row = (%q %q %q)", name, ref, resultID)
	}

	// /files serves the blob (content-addressed capability URL, org-scoped).
	resp, err := e.client.Get(e.ts.URL + "/files/" + model.DefaultOrgID + "/blobs/" + hashHex)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /files/{org}/blobs/{hash} = %d", resp.StatusCode)
	}
	if !bytes.Equal(readAll(t, resp.Body), content) {
		t.Fatal("/files blob content differs")
	}

	// Staging is clean after completion (consumer removed the staged file).
	id := strings.TrimPrefix(strings.TrimPrefix(loc, want), "/")
	staged := filepath.Join(e.store.Root(), "tus-staging")
	entries, _ := os.ReadDir(staged)
	for _, en := range entries {
		if strings.HasPrefix(en.Name(), id) {
			t.Fatalf("staged upload %q still present after completion", en.Name())
		}
	}
}

// TestTusResumeAfterKill: a PATCH aborted mid-body (client transport dies)
// keeps the received bytes; HEAD reports the byte-exact offset; the resumed
// PATCH completes the file into the blob store — the flaky-link scenario.
func TestTusResumeAfterKill(t *testing.T) {
	e := newEnv(t, nil)
	run2 := seedResultWithAttachmentRef(t, e, "video-2-attachment.mp4")

	content := bytes.Repeat([]byte("resume-me-"), 240000) // 2.4 MB
	hash := sha256.Sum256(content)
	hashHex := hex.EncodeToString(hash[:])

	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	loc, _ := tc.create(t, tusMount("ci", run2), int64(len(content)), tusMeta(
		[2]string{"filename", "video-2-attachment.mp4"},
	), nil)

	// Kill mid-body: declare the full remaining length, deliver only the
	// first half, then fail the reader — the transport dies mid-request.
	half := len(content) / 2
	req, err := http.NewRequest(http.MethodPatch, e.ts.URL+loc,
		&failingReader{data: content[:half]})
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = int64(len(content))
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Offset", "0")
	req.Header.Set("Content-Type", "application/offset+octet-stream")
	resp, err := e.client.Do(req) // transport fails mid-body
	if err == nil {
		_ = resp.Body.Close() // the test fails right after: the close's error adds nothing
		t.Fatal("expected the killed PATCH to fail client-side")
	}

	// Byte-exact resume anchor: server offset is what arrived (>= half).
	off := tc.headOffset(t, loc)
	if off < int64(half)/2 || off > int64(half) {
		t.Fatalf("offset after kill = %d, want ~%d", off, half)
	}
	// Resume from the server offset and finish.
	if int(off) < len(content) {
		tc.patch(t, loc, off, content[off:])
	}
	waitFor(t, 10*time.Second, "attachments row after resume", func() bool {
		_, _, _, ok := attachmentRow(t, e, hashHex)
		return ok
	})
	blobPath := filepath.Join(e.store.Root(), model.DefaultOrgID, "blobs", hashHex[:2], hashHex)
	got, err := os.ReadFile(blobPath) //nolint:gosec // G304: the test's own storage root (the env's temp objects dir): the sharded blob path built from the attachment's hash (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("resumed blob: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatal("resumed blob content differs")
	}
}

// failingReader delivers data then fails — a connection dying mid-body.
type failingReader struct {
	data []byte
	read int
}

func (f *failingReader) Read(p []byte) (int, error) {
	if f.read >= len(f.data) {
		return 0, fmt.Errorf("connection reset by peer")
	}
	n := copy(p, f.data[f.read:])
	f.read += n
	if f.read >= len(f.data) {
		return n, fmt.Errorf("connection reset by peer")
	}
	return n, nil
}

// TestTusChecksumMismatchRejected: a declared sha256 that does not match the
// finished bytes rejects the upload — no blob, no attachments row, staged
// file dropped, tus.upload_rejected event on the stream.
func TestTusChecksumMismatchRejected(t *testing.T) {
	e := newEnv(t, nil)
	run3 := seedResultWithAttachmentRef(t, e, "video-3-attachment.mp4")

	content := []byte("payload that will not match its declared checksum")
	wrong := sha256.Sum256([]byte("something else"))
	real := sha256.Sum256(content)
	realHex := hex.EncodeToString(real[:])

	sse := openSSE(t, e, "project.ci", "")
	t.Cleanup(sse.close)
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	tc.create(t, tusMount("ci", run3), int64(len(content)), tusMeta(
		[2]string{"filename", "video-3-attachment.mp4"},
		[2]string{"sha256", string(wrong[:])},
	), content)

	frame := sse.wait(t, 10*time.Second, "tus.upload_rejected", "checksum-mismatch")
	if !strings.Contains(frame.data, "video-3-attachment.mp4") {
		t.Fatalf("rejection event missing name: %s", frame.data)
	}
	if _, err := os.Stat(filepath.Join(e.store.Root(), model.DefaultOrgID, "blobs", realHex[:2], realHex)); err == nil {
		t.Fatal("blob written despite checksum mismatch")
	}
	if _, _, _, ok := attachmentRow(t, e, realHex); ok {
		t.Fatal("attachment row written despite checksum mismatch")
	}
}

// writePart writes one multipart part: a part that failed to write would
// hand the server a broken fixture, so the error fails the test.
func writePart(t *testing.T, w io.Writer, b []byte) {
	t.Helper()
	if _, err := w.Write(b); err != nil {
		t.Fatalf("write multipart part: %v", err)
	}
}

// TestTusBatchLaneParity: identical bytes through the BATCH lane and the
// tus lane land in ONE blob (content-addressed dedup across planes — the
// parity pin for blobKeyTus vs the ingest lane's key) and the second store
// reports dedup=true.
func TestTusBatchLaneParity(t *testing.T) {
	e := newEnv(t, nil)
	content := []byte("parity-payload-between-batch-and-tus-lanes")
	hash := sha256.Sum256(content)
	hashHex := hex.EncodeToString(hash[:])

	// Batch lane: multipart with a result JSON DECLARING the attachment
	// source plus the attachment bytes — the batch attachment pass stores
	// the blob only through a declared ref.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	rj, _ := mw.CreateFormFile("file", "parity-batch-result.json")
	writePart(t, rj, []byte(`{"uuid":"9a0f6c3e-4242-4ddd-9004-batch000001","name":"batch parity","status":"passed","stage":"finished","attachments":[{"name":"parity-attachment.mp4","source":"parity-attachment.mp4","type":"video/mp4"}]}`))
	fw, _ := mw.CreateFormFile("file", "parity-attachment.mp4")
	writePart(t, fw, content)
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/ci/uploads?live=1", bytes.NewReader(buf.Bytes()))
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", "parity")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch upload = %d", resp.StatusCode)
	}
	// The batch blob must exist before the tus upload claims its dedup.
	waitFor(t, 10*time.Second, "batch blob", func() bool {
		_, _, _, ok := attachmentRow(t, e, hashHex)
		return ok
	})

	// tus lane: same bytes, second result in a second run.
	runParity := seedResultWithAttachmentRef(t, e, "parity-attachment.mp4")
	sse := openSSE(t, e, "project.ci", "")
	t.Cleanup(sse.close)
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	tc.create(t, tusMount("ci", runParity), int64(len(content)), tusMeta(
		[2]string{"filename", "parity-attachment.mp4"},
	), content)
	frame := sse.wait(t, 10*time.Second, events.AttachmentStored, `"via":"tus"`)
	if !strings.Contains(frame.data, hashHex) {
		t.Fatalf("tus store event missing the hash: %s", frame.data)
	}
	if !strings.Contains(frame.data, `"dedup":true`) {
		t.Fatalf("second store of same content must be a dedup hit: %s", frame.data)
	}

	// ONE blob on disk (sharded), and the tus attachment row links it.
	waitFor(t, 10*time.Second, "tus attachment row", func() bool {
		_, _, _, ok := attachmentRow(t, e, hashHex)
		return ok
	})
	blobPath := filepath.Join(e.store.Root(), model.DefaultOrgID, "blobs", hashHex[:2], hashHex)
	if _, err := os.Stat(blobPath); err != nil {
		t.Fatalf("shared blob: %v", err)
	}
}

// TestTusScopedKeyEnforcement: the whole mount is testruns:write — a
// viewer key (read:*) is 403 on creation AND on resume traffic; a
// write-scoped key works.
func TestTusScopedKeyEnforcement(t *testing.T) {
	e := newAuthEnv(t, nil)
	// testRun in project ci via admin.
	status, _, _ := e.admin("POST", "/api/v1/projects/ci/testruns", strings.NewReader(`{"external_ref":"tus-scope"}`))
	if status != http.StatusCreated {
		t.Fatalf("create testRun = %d", status)
	}
	_, viewer := e.createKey(keyBody("viewer", []string{"ci"}, []string{"read:*"}, ""))
	_, writer := e.createKey(keyBody("writer", []string{"ci"}, []string{"testruns:write", "results:write"}, ""))

	mount := "/api/v1/projects/ci/testruns/l-unknown/attachments/upload"
	hdr := map[string]string{
		"Upload-Length":   "10",
		"Upload-Metadata": tusMeta([2]string{"filename", "v.mp4"}),
	}
	if st, _, _ := e.call(http.MethodPost, mount, viewer, nil, hdr); st != http.StatusForbidden {
		t.Fatalf("viewer creation = %d, want 403", st)
	}
	if st, _, _ := e.call(http.MethodHead, mount+"/someid123", viewer, nil, nil); st != http.StatusForbidden {
		t.Fatalf("viewer HEAD = %d, want 403", st)
	}
	if st, _, _ := e.call(http.MethodOptions, mount, viewer, nil, nil); st != http.StatusForbidden {
		t.Fatalf("viewer OPTIONS = %d, want 403", st)
	}
	// No key at all: 401 before scope logic.
	if st, _, _ := e.call(http.MethodPost, mount, "", nil, hdr); st != http.StatusUnauthorized {
		t.Fatalf("anonymous creation = %d, want 401", st)
	}
	// Writer key passes the scope gate (reaches the wrapper: unknown testRun
	// → binding validation 404, proving enforcement handed off correctly).
	if st, body, _ := e.call(http.MethodPost, mount, writer, nil, hdr); st != http.StatusNotFound {
		t.Fatalf("writer creation on unknown testRun = %d %v, want 404", st, body)
	}
}

// TestTusDiscoveryAndLocationShape: OPTIONS advertises the protocol; the
// Location header is mount-relative (proxy-safe) and resolvable.
func TestTusDiscoveryAndLocationShape(t *testing.T) {
	e := newEnv(t, nil)
	run4 := seedResultWithAttachmentRef(t, e, "video-4-attachment.mp4")
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}

	resp, err := tc.do(http.MethodOptions, tusMount("ci", run4), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("OPTIONS = %d", resp.StatusCode)
	}
	if v := resp.Header.Get("Tus-Version"); v != "1.0.0" {
		t.Fatalf("Tus-Version = %q", v)
	}
	if ext := resp.Header.Get("Tus-Extension"); !strings.Contains(ext, "creation") {
		t.Fatalf("Tus-Extension = %q", ext)
	}
	if ms := resp.Header.Get("Tus-Max-Size"); ms == "" {
		t.Fatal("Tus-Max-Size missing")
	}

	loc, _ := tc.create(t, tusMount("ci", run4), 4, tusMeta([2]string{"filename", "video-4-attachment.mp4"}), nil)
	u, err := url.Parse(loc)
	if err != nil || u.IsAbs() {
		t.Fatalf("Location %q must be relative", loc)
	}
	if !strings.HasPrefix(loc, "/api/v1/projects/ci/") {
		t.Fatalf("Location %q not on the api mount", loc)
	}
}

// TestTusTraversalShapedIdsRejected: ids with dots/separators never reach
// the filestore's path join (wrapper guard + mux cleaning).
func TestTusTraversalShapedIdsRejected(t *testing.T) {
	e := newEnv(t, nil)
	seedResultWithAttachmentRef(t, e, "video-5-attachment.mp4")
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	for _, id := range []string{"a..b", ".hidden", "x/y", "..", "ok%20id"} {
		resp, err := tc.do(http.MethodPatch, tusResource("ci", "l1", id), strings.NewReader("x"), map[string]string{
			"Upload-Offset": "0", "Content-Type": "application/offset+octet-stream",
		})
		if err != nil {
			// "x/y" cannot match the single-segment route: 404 before us.
			continue
		}
		_ = resp.Body.Close() // closed inside the loop: a defer would hold every iteration's body open until the test returns; the body was never read, the close's error has no meaning
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("PATCH id %q = %d, want 404", id, resp.StatusCode)
		}
	}
}

// TestTusBindingIsolation: an upload created under (ci, runA) is invisible
// through a different testRun URL — the no-leak 404 (auth-none mode:
// binding check alone).
func TestTusBindingIsolation(t *testing.T) {
	e := newEnv(t, nil)
	runA := seedResultWithAttachmentRef(t, e, "video-6-attachment.mp4")
	runB := seedResultWithAttachmentRef(t, e, "video-7-attachment.mp4")

	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	loc, _ := tc.create(t, tusMount("ci", runA), 8, tusMeta(
		[2]string{"filename", "video-6-attachment.mp4"},
	), nil)

	// Same id addressed under runB's mount: 404, and HEAD on the true mount
	// still works.
	id := strings.TrimPrefix(loc, tusMount("ci", runA)+"/")
	resp, err := tc.do(http.MethodHead, tusResource("ci", runB, id), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-testRun HEAD = %d, want 404", resp.StatusCode)
	}
	if off := tc.headOffset(t, loc); off != 0 {
		t.Fatalf("true-mount HEAD offset = %d, want 0", off)
	}
	// A staged upload for a closed testRun cannot be created at all.
	postJSON(t, e, "/api/v1/projects/ci/testruns/"+runA+"/close", nil)
	resp, err = tc.do(http.MethodPost, tusMount("ci", runA), nil, map[string]string{
		"Upload-Length": "4", "Upload-Metadata": tusMeta([2]string{"filename", "x.mp4"})})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("creation on closed testRun = %d, want 409", resp.StatusCode)
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// --- review-fix tests (loss path, throughput, mime parity, restart) ----

// TestTusPromoteFailureKeepsStagedAndEmits pins the LOSS-PATH fix: when
// PutIfAbsent succeeds but the attachments-row insert fails, the upload
// must NOT vanish silently — a tus.upload_rejected event fires (the SSE
// client is not left waiting forever), the blob stays in the store, and
// the staged file survives for the TTL sweep / operator salvage instead
// of being deleted by the deferred cleanup.
func TestTusPromoteFailureKeepsStagedAndEmits(t *testing.T) {
	e := newEnv(t, nil)
	runID := seedResultWithAttachmentRef(t, e, "video-9-attachment.mp4")

	content := []byte("promote-failure payload - blob lands, row does not")
	sum := sha256.Sum256(content)
	hashHex := hex.EncodeToString(sum[:])

	// Inject the DB failure at the attachments-row insert: drop the table
	// (blob store, test_results and event_outbox stay intact, so the
	// failure lands exactly at insertAttachment's INSERT).
	if _, err := e.dbh.Write.Exec(`DROP TABLE attachments`); err != nil {
		t.Fatalf("drop attachments: %v", err)
	}

	sse := openSSE(t, e, "project.ci", "")
	t.Cleanup(sse.close)
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	mount := tusMount("ci", runID)
	loc, _ := tc.create(t, mount, int64(len(content)), tusMeta(
		[2]string{"filename", "video-9-attachment.mp4"},
	), content)
	id := strings.TrimPrefix(loc, mount+"/")

	// Rejection is VISIBLE (an event, not just a log).
	frame := sse.wait(t, 10*time.Second, "tus.upload_rejected", "attachment-row-error")
	if !strings.Contains(frame.data, "video-9-attachment.mp4") {
		t.Fatalf("rejection event missing name: %s", frame.data)
	}

	// PutIfAbsent already landed the blob: the bytes are in the store.
	if _, err := os.Stat(filepath.Join(e.store.Root(), model.DefaultOrgID, "blobs", hashHex[:2], hashHex)); err != nil {
		t.Fatalf("blob missing after row-insert failure: %v", err)
	}

	// The staged file + info SURVIVE — no silent loss; the TTL sweep owns
	// them now, and the payload is recoverable from either copy.
	for _, name := range []string{id, id + ".info"} {
		if _, err := os.Stat(filepath.Join(e.store.Root(), "tus-staging", name)); err != nil {
			t.Fatalf("staged %s must survive a failed promote: %v", name, err)
		}
	}
}

// TestTusConcurrentCompletionsSmoke: several creations-with-upload finish
// concurrently through the completion pool (the strict parallelism proof
// is TestTusConsumePoolParallelism; this exercises the real wiring —
// tusd notify → pool → promote → rows — under -race).
func TestTusConcurrentCompletionsSmoke(t *testing.T) {
	e := newEnv(t, nil)

	createQuiet := func(mount, filename string, content []byte) error {
		req, err := http.NewRequest(http.MethodPost, e.ts.URL+mount, bytes.NewReader(content))
		if err != nil {
			return err
		}
		req.Header.Set("Tus-Resumable", "1.0.0")
		req.Header.Set("Upload-Length", strconv.Itoa(len(content)))
		req.Header.Set("Upload-Metadata", tusMeta([2]string{"filename", filename}))
		req.Header.Set("Content-Type", "application/offset+octet-stream")
		resp, err := e.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			b, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("create = %d: %s", resp.StatusCode, b)
		}
		return nil
	}

	const n = 4
	hashes := make([]string, n)
	args := make([]any, n)
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		run := seedResultWithAttachmentRef(t, e, fmt.Sprintf("video-conc%d-attachment.mp4", i))
		content := bytes.Repeat([]byte(fmt.Sprintf("concurrent-completion-%d-", i)), 40000)
		sum := sha256.Sum256(content)
		hashes[i] = hex.EncodeToString(sum[:])
		args[i] = hashes[i]
		wg.Add(1)
		go func(i int, run string, content []byte) {
			defer wg.Done()
			errCh <- createQuiet(tusMount("ci", run),
				fmt.Sprintf("video-conc%d-attachment.mp4", i), content)
		}(i, run, content)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}

	ph := strings.TrimSuffix(strings.Repeat("?,", n), ",")
	waitFor(t, 15*time.Second, "4 concurrent attachment rows", func() bool {
		var got int
		if err := e.dbh.Read.QueryRow(
			`SELECT COUNT(1) FROM attachments WHERE hash IN (`+ph+`)`, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got == n
	})
}

// TestTusMimeParityWithBatchLane: identical PNG bytes with NO declared
// type through the BATCH lane (result JSON declares the attachment
// without a type) and the TUS lane (no mime metadata) store the SAME
// effective mime — both lanes sniff magic bytes when the declared type
// is empty/generic (parity fix: tus used to store "" verbatim).
func TestTusMimeParityWithBatchLane(t *testing.T) {
	e := newEnv(t, nil)
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("png-parity-payload-"), 300)...)
	sum := sha256.Sum256(png)
	hashHex := hex.EncodeToString(sum[:])

	// Batch lane: declared type is absent in the result JSON.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	rj, _ := mw.CreateFormFile("file", "mime-parity-result.json")
	writePart(t, rj, []byte(`{"uuid":"9a0f6c3e-4242-4ddd-9004-mimeparity01","name":"mime parity","status":"passed","stage":"finished","attachments":[{"name":"mime-parity.png","source":"mime-parity.png"}]}`))
	fw, _ := mw.CreateFormFile("file", "mime-parity.png")
	writePart(t, fw, png)
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/ci/uploads?live=1", bytes.NewReader(buf.Bytes()))
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", "mime-parity")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch upload = %d", resp.StatusCode)
	}

	// tus lane: same bytes, no mime metadata.
	runTus := seedResultWithAttachmentRef(t, e, "mime-parity.png")
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	tc.create(t, tusMount("ci", runTus), int64(len(png)), tusMeta(
		[2]string{"filename", "mime-parity.png"},
	), png)

	waitFor(t, 10*time.Second, "both lanes' rows", func() bool {
		var n int
		_ = e.dbh.Read.QueryRow(`SELECT COUNT(1) FROM attachments WHERE hash = ?`, hashHex).Scan(&n)
		return n == 2
	})
	rows, err := e.dbh.Read.Query(`SELECT mime FROM attachments WHERE hash = ?`, hashHex)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var mimes []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			t.Fatal(err)
		}
		mimes = append(mimes, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("attachment mimes: %v", err)
	}
	if len(mimes) != 2 || mimes[0] != mimes[1] {
		t.Fatalf("lanes disagree on mime: %v", mimes)
	}
	if mimes[0] != "image/png" {
		t.Fatalf("effective mime = %q, want sniffed image/png", mimes[0])
	}
}

// bootTusEnv boots a full server (same wiring as newEnv) over the GIVEN
// directory, so a second boot sees the first one's DB, storage root and
// tus staging — the restart-resume scenario.
func bootTusEnv(t *testing.T, dir string) *env {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: 0.90,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	// Stop the background planes before the DB goes away (same hygiene as
	// newEnv's cleanup — fix-tus-pool-race: the tus completion pool must
	// observe the server's lifecycle, not outlive the closed DB).
	t.Cleanup(func() { ts.Close(); srv.Close(); _ = d.Close() })
	return &env{ts: ts, srv: srv, dbh: d, store: st, svc: svc, client: ts.Client()}
}

// TestTusResumeAcrossServerRestart pins the .info durability claim: a
// partial upload survives a full server replacement (fresh process over
// the same DB + storage root) — HEAD answers the byte-exact offset, the
// resumed PATCH completes, and the checksum declared BEFORE the restart
// is verified end-to-end across it.
func TestTusResumeAcrossServerRestart(t *testing.T) {
	dir := t.TempDir()
	e1 := bootTusEnv(t, dir)
	runID := seedResultWithAttachmentRef(t, e1, "video-8-attachment.mp4")

	content := bytes.Repeat([]byte("restart-resume-"), 100000) // 1.4 MB
	half := len(content) / 2
	sum := sha256.Sum256(content)
	hashHex := hex.EncodeToString(sum[:])

	tc := tusClient{base: mustURL(t, e1.ts.URL), http: e1.client}
	mount := tusMount("ci", runID)
	loc, _ := tc.create(t, mount, int64(len(content)), tusMeta(
		[2]string{"filename", "video-8-attachment.mp4"},
		[2]string{"sha256", string(sum[:])}, // declared before the restart
	), nil)
	id := strings.TrimPrefix(loc, mount+"/")
	if off := tc.patch(t, loc, 0, content[:half]); off != int64(half) {
		t.Fatalf("offset after first half = %d, want %d", off, half)
	}

	// The staged .info (offset, binding, checksum metadata) is on disk —
	// then "crash": replace the process with a fresh boot over the same
	// DB + storage root.
	if _, err := os.Stat(filepath.Join(e1.store.Root(), "tus-staging", id+".info")); err != nil {
		t.Fatalf("staged .info missing before restart: %v", err)
	}
	e1.ts.CloseClientConnections()
	e1.ts.Close()
	_ = e1.dbh.Close()
	e2 := bootTusEnv(t, dir)

	// HEAD through the NEW process: offset and binding survived.
	tc2 := tusClient{base: mustURL(t, e2.ts.URL), http: e2.client}
	if off := tc2.headOffset(t, loc); off != int64(half) {
		t.Fatalf("offset after restart = %d, want %d (staged .info durability)", off, half)
	}
	// Resume and finish: the pre-restart checksum verifies end-to-end.
	if off := tc2.patch(t, loc, int64(half), content[half:]); off != int64(len(content)) {
		t.Fatalf("offset after resume = %d, want %d", off, len(content))
	}
	waitFor(t, 10*time.Second, "attachments row after restart-resume", func() bool {
		_, _, _, ok := attachmentRow(t, e2, hashHex)
		return ok
	})
	blobPath := filepath.Join(e2.store.Root(), model.DefaultOrgID, "blobs", hashHex[:2], hashHex)
	got, err := os.ReadFile(blobPath) //nolint:gosec // G304: the test's own storage root (the env's temp objects dir): the sharded blob path built from the attachment's hash (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("resumed blob: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatal("restart-resumed blob content differs")
	}
}

// declaredRefCount reports how many declared refs in the run's results
// name the given source (the attachments_json linking state).
func declaredRefCount(t *testing.T, e *env, runID, source string) int {
	t.Helper()
	rows, err := e.dbh.Read.Query(
		`SELECT attachments_json FROM test_results WHERE testrun_id = ?`, runID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var refs string
		if err := rows.Scan(&refs); err != nil {
			t.Fatal(err)
		}
		n += strings.Count(refs, source)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("attachment refs: %v", err)
	}
	return n
}

// TestTusRetiresDeclaredRefs (add-storage-v3): attachments_json is LINKING
// STATE on both upload lanes. A tus-uploaded attachment that links to its
// declaring result retires the declared ref through the SAME bounded chunk
// pass the batch lane runs post-link — parity with the ingest-side law
// (a ref with an attachments row is spent; a leftover ref is inert, but a
// retired one keeps the declared-ref scans from re-resolving it forever).
func TestTusRetiresDeclaredRefs(t *testing.T) {
	e := newEnv(t, nil)

	// --- tus lane: result declares the ref, tus completes the bytes.
	source := "retire-me-attachment.mp4"
	runID := seedResultWithAttachmentRef(t, e, source)
	if n := declaredRefCount(t, e, runID, source); n == 0 {
		t.Fatal("setup: the declared ref is missing before the upload")
	}
	content := []byte("retirement-payload")
	hash := sha256.Sum256(content)
	hashHex := hex.EncodeToString(hash[:])

	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	tc.create(t, tusMount("ci", runID), int64(len(content)), tusMeta(
		[2]string{"filename", source},
	), content)
	waitFor(t, 10*time.Second, "attachments row", func() bool {
		_, _, _, ok := attachmentRow(t, e, hashHex)
		return ok
	})
	waitFor(t, 10*time.Second, "tus lane retires the declared ref", func() bool {
		return declaredRefCount(t, e, runID, source) == 0
	})

	// --- batch lane parity: same shape through /uploads — the result
	// JSON declares a ref, the sibling file carries the bytes, the
	// post-link pass retires the declared ref exactly like the tus lane.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	rj, _ := mw.CreateFormFile("file", "retire-batch-result.json")
	writePart(t, rj, []byte(`{"uuid":"9a0f6c3e-4242-4ddd-9004-retire00001","name":"retire parity","status":"passed","stage":"finished","attachments":[{"name":"retire-batch.log","source":"retire-batch.log","type":"text/plain"}]}`))
	fw, _ := mw.CreateFormFile("file", "retire-batch.log")
	writePart(t, fw, content)
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/ci/uploads", bytes.NewReader(buf.Bytes()))
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", "retire-parity")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch upload = %d: %s", resp.StatusCode, body)
	}
	var batchRes struct {
		TestRunID string `json:"testRunId"`
	}
	if err := json.Unmarshal(body, &batchRes); err != nil || batchRes.TestRunID == "" {
		t.Fatalf("batch response carries no testRunId: %s", body)
	}
	waitFor(t, 10*time.Second, "batch lane retires the declared ref", func() bool {
		return declaredRefCount(t, e, batchRes.TestRunID, "retire-batch.log") == 0
	})
}
