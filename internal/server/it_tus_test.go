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
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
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
// the blob landing succeeds but the attachments-row insert fails, the upload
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

	// the door already landed the blob: the bytes are in the store.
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
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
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

// --- fix-attachments-swapped: the tus writer's cells (the storage delta) ------
// A REF KEEPS ITS FILE (design R1, R4, R6): the tus completion upserts the
// linked ref's row in attachment_sources (result, name, source → hash) in
// the transaction that links, retires a ref by its name AND its source,
// and an explicit resultFile — which names no ref — writes the pair
// (base name, base name). A ref past the storage bound links and keeps no
// source (design R1's second limit). Every cell runs on both engines: the
// upsert's statement must hold on Postgres as on SQLite, and the bound is
// the key's limit there. The batch lane's twins stand in
// internal/ingest/attachment_sources_test.go.

// seedResultWithRefs uploads a live testRun + one result JSON that DECLARES
// the given attachment refs (name, source, type) and answers the run id
// with the result's file name — the name the explicit resultFile lane
// resolves a result by (a JSON-posted result is filed under its uuid).
func seedResultWithRefs(t *testing.T, e *env, refs ...[3]string) (runID, resultFile string) {
	t.Helper()
	sum := sha256.Sum256([]byte(refs[0][1]))
	uuid := "5c1f0a2e-" + hex.EncodeToString(sum[:2]) + "-4ccc-9003-" + hex.EncodeToString(sum[2:8])
	resultFile = uuid + "-result.json"
	status, _, body := postJSON(t, e, "/api/v1/projects/ci/testruns",
		map[string]any{"external_ref": "attsrc-" + uuid})
	if status != http.StatusCreated {
		t.Fatalf("create testRun = %d: %v", status, body)
	}
	runID, _ = body["id"].(string)
	atts := make([]map[string]any, 0, len(refs))
	for _, r := range refs {
		atts = append(atts, map[string]any{"name": r[0], "source": r[1], "type": r[2]})
	}
	status, _, body = postJSON(t, e, "/api/v1/projects/ci/testruns/"+runID+"/results", map[string]any{
		"uuid": uuid, "name": "attachment sources " + uuid, "status": "passed", "stage": "finished",
		"start": time.Now().UnixMilli() - 1000, "stop": time.Now().UnixMilli(),
		"attachments": atts,
	})
	if status != http.StatusOK {
		t.Fatalf("post result = %d: %v", status, body)
	}
	return runID, resultFile
}

// onBothTusEngines runs a cell's body over the full server on SQLite and
// over a disposable Postgres (newPGEnv, which skips loudly without docker).
func onBothTusEngines(t *testing.T, body func(t *testing.T, e *env)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) { body(t, newEnv(t, nil)) })
	t.Run("postgres", func(t *testing.T) { body(t, newPGEnv(t)) })
}

// tusStore creation-with-uploads one attachment into the run under
// filename and answers its content hash; resultFile, when not empty, is
// the explicit result linkage (the CLI's single-ref road).
func tusStore(t *testing.T, e *env, runID, filename string, content []byte, resultFile string) string {
	t.Helper()
	meta := [][2]string{{"filename", filename}}
	if resultFile != "" {
		meta = append(meta, [2]string{"resultfile", resultFile})
	}
	tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
	tc.create(t, tusMount("ci", runID), int64(len(content)), tusMeta(meta...), content)
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// tusStoredCount answers how many links the tus lane has stored into the
// run: the audit log's tus.upload_stored rows naming the run, one per
// landed link (a deduped attachments row included). Durable, and written
// after the link's retirement, so the count is the completion's.
func tusStoredCount(t *testing.T, e *env, runID string) int {
	t.Helper()
	return countEnvRows(t, e, e.dbh.Rebind(
		`SELECT COUNT(*) FROM audit_log WHERE action = 'tus.upload_stored' AND new_value LIKE ?`), "%"+runID+"%")
}

// tusRejections answers how many tus completions the run rejected for the
// reason. The outbox row is read as TEXT (the writer binds JSON bytes,
// which this SQLite driver stores as a BLOB no LIKE matches).
func tusRejections(t *testing.T, e *env, runID, reason string) int {
	t.Helper()
	return countEnvRows(t, e, e.dbh.Rebind(
		`SELECT COUNT(*) FROM event_outbox
		 WHERE testrun_id = ? AND event_type = 'tus.upload_rejected' AND CAST(payload AS TEXT) LIKE ?`),
		runID, "%"+reason+"%")
}

// countEnvRows runs one COUNT(*) query over the env's DB.
func countEnvRows(t *testing.T, e *env, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v (%s)", err, q)
	}
	return n
}

// waitForTusStored waits until the tus lane has stored want links into the
// run, or a completion was rejected (no-result-references: a declared ref
// is missing; attachment-row-error: the link's transaction failed) — the
// failures the cells then name.
func waitForTusStored(t *testing.T, e *env, runID string, want int) {
	t.Helper()
	rejected := func() bool {
		return tusRejections(t, e, runID, "no-result-references") > 0 ||
			tusRejections(t, e, runID, "attachment-row-error") > 0
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if tusStoredCount(t, e, runID) >= want || rejected() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out: %d of %d links stored by tus, no completion rejected", tusStoredCount(t, e, runID), want)
}

// declaredRefOf answers how many refs with the source the run's results
// still declare.
func declaredRefOf(t *testing.T, e *env, runID, source string) int {
	t.Helper()
	return countEnvRows(t, e, e.dbh.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND attachments_json LIKE ?`),
		runID, `%"source":"`+source+`"%`)
}

// declaredRefTotal answers how many refs the run's results still declare.
func declaredRefTotal(t *testing.T, e *env, runID string) int {
	t.Helper()
	rows, err := e.dbh.Read.Query(e.dbh.Rebind(
		`SELECT attachments_json FROM test_results WHERE testrun_id = ?`), runID)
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
		n += strings.Count(refs, `"source"`)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("declared refs: %v", err)
	}
	return n
}

// attSourceRowsOf answers the run's attachment_sources rows as
// "resultFile|name|source|hash", sorted.
func attSourceRowsOf(t *testing.T, e *env, runID string) []string {
	t.Helper()
	rows, err := e.dbh.Read.Query(e.dbh.Rebind(
		`SELECT r.filename, x.name, x.source, x.hash FROM attachment_sources x
		 JOIN test_results r ON r.id = x.result_id
		 WHERE x.testrun_id = ? ORDER BY r.filename, x.name, x.source`), runID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f, n, src, h string
		if err := rows.Scan(&f, &n, &src, &h); err != nil {
			t.Fatal(err)
		}
		out = append(out, f+"|"+n+"|"+src+"|"+h)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// attachmentsOf answers the run's attachments rows as "name|hash", sorted.
func attachmentsOf(t *testing.T, e *env, runID string) []string {
	t.Helper()
	rows, err := e.dbh.Read.Query(e.dbh.Rebind(
		`SELECT name, hash FROM attachments WHERE testrun_id = ? AND deleted_at IS NULL ORDER BY name, hash`), runID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n, h string
		if err := rows.Scan(&n, &h); err != nil {
			t.Fatal(err)
		}
		out = append(out, n+"|"+h)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// blobRefcountOf answers a hash's ledger refcount in the env's org.
func blobRefcountOf(t *testing.T, e *env, hash string) int64 {
	t.Helper()
	var rc int64
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hash).Scan(&rc); err != nil {
		t.Fatalf("ledger row of %s…: %v", hash[:12], err)
	}
	return rc
}

// wantStrings fails the test naming both sides when they differ; both
// sides are compared as sets (a row's place under a hash order is not
// the cell's to know).
func wantStrings(t *testing.T, what string, got, want []string) {
	t.Helper()
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		t.Errorf("%s:\n got  %v\n want %v", what, g, w)
	}
}

// waitForNoDeclaredRef waits until the tus lane has retired every declared
// ref of the run (the retirement follows the store, off-request).
func waitForNoDeclaredRef(t *testing.T, e *env, runID string) {
	t.Helper()
	waitFor(t, 10*time.Second, "no declared ref is left", func() bool {
		return declaredRefTotal(t, e, runID) == 0
	})
}

// TestTusAttachmentSourceTwoFilesUnderOneName (storage delta, "Two files
// under one name" and "Two refs of one name, two arrivals", by tus;
// design R6): a result declares two refs of one name under two sources
// and the two files arrive by tus, one after the other. The first arrival
// retires its own ref alone; the second links: two attachments rows, each
// ref's source its own hash, no completion rejected with
// no-result-references. M2's tus twin (insertAttachment upserts no source
// row) and M6 (retirement by name) are red here.
func TestTusAttachmentSourceTwoFilesUnderOneName(t *testing.T) {
	onBothTusEngines(t, func(t *testing.T, e *env) {
		runID, resultFile := seedResultWithRefs(t, e,
			[3]string{"notes.md", "a-note.txt", "text/plain"},
			[3]string{"notes.md", "b-note.txt", "text/plain"})
		a, b := []byte("the step's own note"), []byte("the result's own note")

		hashA := tusStore(t, e, runID, "a-note.txt", a, "")
		waitForTusStored(t, e, runID, 1)
		waitFor(t, 10*time.Second, "the first arrival retires its own ref", func() bool {
			return declaredRefTotal(t, e, runID) <= 1
		})
		if n := declaredRefTotal(t, e, runID); n != 1 {
			t.Fatalf("declared refs after the first arrival = %d, want 1 (a ref is retired by its name AND its source: the second stays declared)", n)
		}

		hashB := tusStore(t, e, runID, "b-note.txt", b, "")
		waitForTusStored(t, e, runID, 2)
		if n := tusRejections(t, e, runID, "no-result-references"); n != 0 {
			t.Errorf("completions rejected with no-result-references = %d, want 0 (the second file must link)", n)
		}
		wantStrings(t, "attachments rows", attachmentsOf(t, e, runID), []string{"notes.md|" + hashA, "notes.md|" + hashB})
		wantStrings(t, "the refs' sources", attSourceRowsOf(t, e, runID), []string{
			resultFile + "|notes.md|a-note.txt|" + hashA,
			resultFile + "|notes.md|b-note.txt|" + hashB})
		waitForNoDeclaredRef(t, e, runID)
	})
}

// TestTusAttachmentSourceOneContentUnderTwoSources ("One content under two
// sources", by tus): two refs of one name, two files of the same bytes —
// one attachments row, its blob counted once, and both sources naming its
// hash. M2's tus twin red.
func TestTusAttachmentSourceOneContentUnderTwoSources(t *testing.T) {
	onBothTusEngines(t, func(t *testing.T, e *env) {
		runID, resultFile := seedResultWithRefs(t, e,
			[3]string{"notes.md", "twin-1.txt", "text/plain"},
			[3]string{"notes.md", "twin-2.txt", "text/plain"})
		note := []byte("the same note twice")

		h := tusStore(t, e, runID, "twin-1.txt", note, "")
		waitForTusStored(t, e, runID, 1)
		tusStore(t, e, runID, "twin-2.txt", note, "")
		waitForTusStored(t, e, runID, 2)
		if n := tusRejections(t, e, runID, "no-result-references"); n != 0 {
			t.Errorf("completions rejected with no-result-references = %d, want 0", n)
		}
		wantStrings(t, "attachments rows", attachmentsOf(t, e, runID), []string{"notes.md|" + h})
		if rc := blobRefcountOf(t, e, h); rc != 1 {
			t.Errorf("the blob's ledger refcount = %d, want 1 (counted once)", rc)
		}
		wantStrings(t, "the refs' sources", attSourceRowsOf(t, e, runID), []string{
			resultFile + "|notes.md|twin-1.txt|" + h,
			resultFile + "|notes.md|twin-2.txt|" + h})
		waitForNoDeclaredRef(t, e, runID)
	})
}

// TestTusAttachmentSourceLinkedAgainToOtherBytes ("A ref linked again to
// other bytes", by tus; design R1, R4, R6): an explicit resultFile names
// no ref — its source is the file's base name. Uploaded twice under one
// name, first with bytes new to the run and then with bytes the run
// already holds, the source names the bytes of the latest link and each
// link's attachments row stands. The explicit link retires nothing it
// does not name: a same-named ref under another source stays declared and
// links when its own file arrives by the scan.
func TestTusAttachmentSourceLinkedAgainToOtherBytes(t *testing.T) {
	onBothTusEngines(t, func(t *testing.T, e *env) {
		runID, resultFile := seedResultWithRefs(t, e,
			[3]string{"report.txt", "report.txt", "text/plain"},
			[3]string{"report.txt", "other-report.txt", "text/plain"},
			[3]string{"seed.log", "seed.txt", "text/plain"})
		const seed, report, other = "|seed.log|seed.txt|", "|report.txt|report.txt|", "|report.txt|other-report.txt|"
		seen := []byte("bytes the run holds under another name")

		hashSeen := tusStore(t, e, runID, "seed.txt", seen, "")
		waitForTusStored(t, e, runID, 1)
		// The explicit link names the pair (report.txt, report.txt).
		hashFresh := tusStore(t, e, runID, "report.txt", []byte("the report, its first landing"), resultFile)
		waitForTusStored(t, e, runID, 2)
		// Three refs were declared; the seed's link retired one. The explicit
		// link retires the ref it names alone: ONE stays declared.
		waitFor(t, 10*time.Second, "the explicit link retires the ref it names", func() bool {
			return declaredRefTotal(t, e, runID) <= 1
		})
		if n := declaredRefTotal(t, e, runID); n != 1 {
			t.Fatalf("declared refs after the explicit link = %d, want 1 (it retires the ref it names alone: the same-named ref under another source stays declared)", n)
		}
		if n := declaredRefOf(t, e, runID, "other-report.txt"); n != 1 {
			t.Fatalf("declared refs of other-report.txt after the explicit link = %d, want 1 (the explicit link retires nothing it does not name)", n)
		}
		wantStrings(t, "sources after the first explicit link", attSourceRowsOf(t, e, runID), []string{
			resultFile + report + hashFresh, resultFile + seed + hashSeen})

		// Linked again, with bytes the run has seen before: the source moves.
		tusStore(t, e, runID, "report.txt", seen, resultFile)
		waitForTusStored(t, e, runID, 3)
		wantStrings(t, "sources after the second explicit link", attSourceRowsOf(t, e, runID), []string{
			resultFile + report + hashSeen, resultFile + seed + hashSeen})
		wantStrings(t, "attachments rows (each link's bytes stand)", attachmentsOf(t, e, runID), []string{
			"report.txt|" + hashFresh, "report.txt|" + hashSeen, "seed.log|" + hashSeen})

		// The same-named ref under another source links when its own file arrives.
		otherNote := []byte("the other report")
		hashOther := tusStore(t, e, runID, "other-report.txt", otherNote, "")
		waitForTusStored(t, e, runID, 4)
		if n := tusRejections(t, e, runID, "no-result-references"); n != 0 {
			t.Errorf("completions rejected with no-result-references = %d, want 0 (the ref stayed declared)", n)
		}
		wantStrings(t, "sources after the scan link", attSourceRowsOf(t, e, runID), []string{
			resultFile + other + hashOther, resultFile + report + hashSeen, resultFile + seed + hashSeen})
		wantStrings(t, "attachments rows", attachmentsOf(t, e, runID), []string{
			"report.txt|" + hashFresh, "report.txt|" + hashOther, "report.txt|" + hashSeen, "seed.log|" + hashSeen})
		waitForNoDeclaredRef(t, e, runID)
	})
}

// pastTheBoundSource is a ref's source 3 kB long under the short base name
// note.txt, INCOMPRESSIBLE (the hex of successive digests): with the bound
// dropped, Postgres refuses its index row — a compressible source would be
// TOASTed into the key and the refusal would not show.
func pastTheBoundSource() string {
	var b strings.Builder
	for i := 0; b.Len() < 3000; i++ {
		sum := sha256.Sum256([]byte(strconv.Itoa(i)))
		b.WriteString(hex.EncodeToString(sum[:]))
	}
	return b.String()[:3000] + "/note.txt"
}

// TestTusAttachmentRefPastTheStorageBoundLinks (design R1's second named
// limit; lot 1's code review, the ruling on the key's length): a ref
// whose name and source together exceed attRefKeyMax bytes links by tus —
// the attachments row, attachment.stored, the ref retired — and no source
// names it. Green at the base and at the tip; M12 (the bound dropped)
// reds on both engines: on Postgres the index row is refused and the link
// fails, on SQLite a row lands.
func TestTusAttachmentRefPastTheStorageBoundLinks(t *testing.T) {
	onBothTusEngines(t, func(t *testing.T, e *env) {
		// The source is 3 kB under a short base name: the tus upload is
		// named by the base, the ref as written is not.
		longSource := pastTheBoundSource()
		runID, _ := seedResultWithRefs(t, e, [3]string{"notes.md", longSource, "text/plain"})
		note := []byte("a note under a ref past the storage bound")
		h := tusStore(t, e, runID, "note.txt", note, "")
		waitForTusStored(t, e, runID, 1)
		if n := tusRejections(t, e, runID, "attachment-row-error"); n != 0 {
			t.Errorf("completions rejected with attachment-row-error = %d, want 0 (a ref past the bound links as at the base: the key's size is bounded)", n)
		}
		wantStrings(t, "attachments rows", attachmentsOf(t, e, runID), []string{"notes.md|" + h})
		wantStrings(t, "the refs' sources (none past the bound)", attSourceRowsOf(t, e, runID), nil)
		waitForNoDeclaredRef(t, e, runID)
	})
}
