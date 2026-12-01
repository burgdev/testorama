// Wire compression e2e (openspec change fix-b5-quick, B5-05 — the Block 5
// judgment's must: the server ships NO compression anywhere; 1.15MB raw
// entry, 2.9MB report opens, 150KiB defect-tree JSON per refresh, all
// identity on the wire). These tests pin the gzip contract AND the
// judgment's named exclusions: SSE streams, attachment/blob bytes,
// secret-bearing (token-mint) responses.
//
// The Go client transparently decompresses when IT added Accept-Encoding,
// so every probe here sets the header EXPLICITLY (which disables the
// transparent path) and inspects Content-Encoding on the raw response.
package server_test

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// assetSrcRe picks one hashed bundle asset (src/href) out of the shell
// document for the static-asset probe.
var assetSrcRe = regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`)

// gzGET fetches path with an explicit Accept-Encoding: gzip, reads the
// body to its end, closes it and returns the raw response plus the
// undecoded body. The directive tells bodyclose the helper is the one
// that closes (it skips a function that returns *http.Response and would
// otherwise hold every caller to a close of the already-closed body).
//
//bodyclose:handled
func gzGET(t *testing.T, e *env, path string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	raw, rerr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if rerr != nil {
		t.Fatalf("read %s: %v", path, rerr)
	}
	return resp, raw
}

// identityGET fetches path without content negotiation; like gzGET it
// reads the body to its end and closes it (see gzGET).
//
//bodyclose:handled
func identityGET(t *testing.T, e *env, path string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	raw, rerr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if rerr != nil {
		t.Fatalf("read %s: %v", path, rerr)
	}
	return resp, raw
}

// genResults builds n synthetic allure2 results (the block-5 probe
// family's shape: names, six labels, steps, a failure message) so the
// compression probes exercise a REAL heavy list payload (~25KiB at 50
// results, the digest's measured results-page size) instead of the
// three-result fixture's 1.4KB.
func genResults(n int, prefix string) map[string][]byte {
	files := map[string][]byte{}
	for i := 0; i < n; i++ {
		status, trace := "passed", ""
		if i%3 == 0 {
			status = "failed"
			trace = strings.Repeat("at step "+prefix+" frame line — trace depth for the compression probe\n", 6)
		}
		body := fmt.Sprintf(`{"uuid":"%s-%04d","historyId":"hist-%s-%04d","testCaseId":"tc-%s-%04d",`+
			`"name":"generated case %s %d","fullName":"Compression.%s generated case %d",`+
			`"status":"%s","stage":"finished","start":1767139200000,"stop":1767139209000,`+
			`"labels":[{"name":"suite","value":"Compression"},{"name":"story","value":"%s"},`+
			`{"name":"host","value":"probe-host"},{"name":"thread","value":"probe-1"},`+
			`{"name":"tag","value":"generated"},{"name":"severity","value":"critical"}],`+
			`"steps":[{"name":"step one","status":"passed","start":1767139200100,"stop":1767139200200},`+
			`{"name":"step two","status":"passed","start":1767139200200,"stop":1767139200300}],`+
			`"statusDetails":{"message":"assertion %d failed for %s","trace":%q}}`,
			prefix, i, prefix, i, prefix, i, prefix, i, prefix, i, status, prefix, i, prefix, trace)
		files[fmt.Sprintf("%s-%04d-result.json", prefix, i)] = []byte(body)
	}
	return files
}

// TestWireCompressionHeavyJSON: the judgment's headline surface — a heavy
// API JSON response (the results list, ~25KiB with 50 generated results)
// compresses: Content-Encoding: gzip, Vary: Accept-Encoding, body gunzips
// to the exact identity payload, and the compressed size is a fraction.
func TestWireCompressionHeavyJSON(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/wire-compress/uploads", genResults(50, "gen"),
		map[string]string{"X-Testrun-Ref": "wc#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	runID, _ := body["testrunId"].(string)
	path := "/api/v1/projects/wire-compress/testruns/" + runID + "/results?limit=50"

	plainResp, plain := identityGET(t, e, path)
	if plainResp.StatusCode != http.StatusOK {
		t.Fatalf("identity GET = %d", plainResp.StatusCode)
	}
	if len(plain) <= 1024 {
		t.Fatalf("fixture too small to exercise the threshold: %d bytes", len(plain))
	}

	gzResp, gz := gzGET(t, e, path)
	if gzResp.StatusCode != http.StatusOK {
		t.Fatalf("gzip GET = %d", gzResp.StatusCode)
	}
	if ce := gzResp.Header.Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip (B5-05: no compression anywhere)", ce)
	}
	if gzResp.Header.Get("Vary") != "Accept-Encoding" {
		t.Fatalf("Vary = %q, want Accept-Encoding", gzResp.Header.Get("Vary"))
	}
	zr, err := gzip.NewReader(strings.NewReader(string(gz)))
	if err != nil {
		t.Fatalf("gunzip: %v", err)
	}
	decoded, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip read: %v", err)
	}
	if string(decoded) != string(plain) {
		t.Fatalf("gunzipped body != identity body (%d vs %d bytes)", len(decoded), len(plain))
	}
	if len(gz) >= len(plain) {
		t.Fatalf("compressed body (%d bytes) not smaller than identity (%d)", len(gz), len(plain))
	}
	t.Logf("results list: identity %d bytes, gzip %d bytes (%.1f%%)",
		len(plain), len(gz), 100*float64(len(gz))/float64(len(plain)))
}

// TestWireCompressionVaryOnIdentity: an eligible response served identity
// (client sent no gzip) still carries Vary: Accept-Encoding so shared
// caches never mix encodings.
func TestWireCompressionVaryOnIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, _ := identityGET(t, e, "/api/v1/health")
	_ = resp.Body.Close()
	if resp.Header.Get("Vary") != "Accept-Encoding" {
		t.Fatalf("identity response Vary = %q, want Accept-Encoding", resp.Header.Get("Vary"))
	}
}

// TestWireCompressionSmallStaysIdentity: sub-threshold bodies stay
// identity (the CPU/framing overhead would exceed the saving).
func TestWireCompressionSmallStaysIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, raw := gzGET(t, e, "/api/v1/health")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health = %d", resp.StatusCode)
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("small response Content-Encoding = %q, want identity", ce)
	}
	if len(raw) > 1024 {
		t.Fatalf("health body unexpectedly large: %d", len(raw))
	}
}

// TestWireCompressionSSEStaysIdentity: the live-update stream is excluded
// by name (the judgment: "EXCLUDE text/event-stream (or flush-aware)") —
// SSE framing must never pass through a compressor.
func TestWireCompressionSSEStaysIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("events content-type = %q", ct)
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("SSE Content-Encoding = %q, want identity", ce)
	}
	// The stream must deliver frames without a compressor in the way:
	// drain a little (the retry/reconnect hello arrives immediately) and
	// close.
	_, _ = io.ReadFull(resp.Body, make([]byte, 1))
}

// TestWireCompressionFilesPlaneStaysIdentity: attachment/blob bytes ship
// in their stored encoding, opaque to the server — the /files plane is
// excluded by path (and by content type).
func TestWireCompressionFilesPlaneStaysIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/wire-files/uploads", allureFixture(t),
		map[string]string{"X-Testrun-Ref": "wf#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	runID, _ := body["testrunId"].(string)
	var key string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		e.dbh.Rebind(`SELECT storage_key FROM upload_files
			WHERE testrun_id = ? AND status != 'noop' ORDER BY filename LIMIT 1`), runID).Scan(&key); err != nil {
		t.Fatalf("registry key: %v", err)
	}
	fresp, raw := gzGET(t, e, "/files/"+key)
	if fresp.StatusCode != http.StatusOK {
		t.Fatalf("files GET = %d (%s)", fresp.StatusCode, key)
	}
	if ce := fresp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("files plane Content-Encoding = %q, want identity", ce)
	}
	if len(raw) == 0 {
		t.Fatal("no attachment bytes")
	}
}

// TestWireCompression304StaysIdentity: a 304 Not Modified (the run-detail
// ETag plane) never gains a Content-Encoding.
func TestWireCompression304StaysIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/wire-304/uploads", allureFixture(t),
		map[string]string{"X-Testrun-Ref": "w3#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	runID, _ := body["testrunId"].(string)
	path := "/api/v1/projects/wire-304/testruns/" + runID
	first, _ := gzGET(t, e, path)
	etag := first.Header.Get("ETag")
	if etag == "" {
		t.Fatal("run detail carries no ETag — fixture drift")
	}
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("If-None-Match", etag)
	notMod, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("conditional GET: %v", err)
	}
	_ = notMod.Body.Close()
	if notMod.StatusCode != http.StatusNotModified {
		t.Fatalf("conditional GET = %d, want 304", notMod.StatusCode)
	}
	if ce := notMod.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("304 Content-Encoding = %q, want none", ce)
	}
}

// TestWireCompressionStaticAsset: the embedded bundle's hashed assets
// (the 1.15MB raw entry family — the judgment's first-paint number)
// compress on the wire.
func TestWireCompressionStaticAsset(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// Discover one hashed asset name from the shell document.
	shellResp, shell := identityGET(t, e, "/")
	_ = shellResp.Body.Close()
	name := ""
	for _, m := range assetSrcRe.FindAllStringSubmatch(string(shell), 1) {
		name = m[1]
	}
	if name == "" {
		t.Skip("no hashed asset referenced in the shell (bundle shape changed)")
	}
	gzResp, gz := gzGET(t, e, name)
	if gzResp.StatusCode != http.StatusOK {
		t.Fatalf("asset GET = %d", gzResp.StatusCode)
	}
	if ce := gzResp.Header.Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("asset Content-Encoding = %q, want gzip (B5-05: entry ships raw)", ce)
	}
	if gzResp.Header.Get("Vary") != "Accept-Encoding" {
		t.Fatalf("asset Vary = %q", gzResp.Header.Get("Vary"))
	}
	if len(gz) == 0 {
		t.Fatal("empty asset body")
	}
	plainResp, plain := identityGET(t, e, name)
	_ = plainResp.Body.Close()
	zr, err := gzip.NewReader(strings.NewReader(string(gz)))
	if err != nil {
		t.Fatalf("gunzip asset: %v", err)
	}
	decoded, _ := io.ReadAll(zr)
	if string(decoded) != string(plain) {
		t.Fatalf("gunzipped asset != identity asset (%d vs %d bytes)", len(decoded), len(plain))
	}
	if len(gz) >= len(plain) {
		t.Fatalf("asset gzip (%d) not smaller than raw (%d)", len(gz), len(plain))
	}
	t.Logf("asset %s: identity %d bytes, gzip %d bytes (%.1f%%)",
		name, len(plain), len(gz), 100*float64(len(gz))/float64(len(plain)))
}

// TestWireCompressionTokenMintStaysIdentity: token-mint routes never
// content-code their bodies (BREACH: no compression oracle next to a
// minted secret). Mints are POSTs — structurally outside the GET-only
// compression lane — and the path class is excluded outright.
func TestWireCompressionTokenMintStaysIdentity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	for _, path := range []string{"/api/v1/auth/login", "/api/v1/me/tokens", "/api/v1/admin/keys"} {
		req, err := http.NewRequest(http.MethodPost, e.ts.URL+path, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("Content-Type", "application/json")
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if ce := resp.Header.Get("Content-Encoding"); ce != "" {
			t.Fatalf("%s Content-Encoding = %q, want identity (secret-bearing route)", path, ce)
		}
	}
}
