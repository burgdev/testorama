// Integration tests for the result-document API (openspec
// add-offline-report, task 1): the canonical per-result document +
// attachment bytes under /api/v1 — byte-parity with the report mount's
// data files (the TUI/web swap rides on that), ETag/If-None-Match
// revalidation, the LIVE/FINISHED cache classes, the (result, hash)
// pairing on the attachment route, and the adversarial auth surface
// (cross-project run ids answer the no-leak 404, write-only keys 403,
// hidden runs/results 404 without an oracle).
package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// documentPath is the per-result document API path.
func documentPath(project, run, rid string) string {
	return "/api/v1/projects/" + project + "/testruns/" + run + "/results/" + rid + "/document"
}

// documentAttachmentPath is the per-result attachment-bytes API path.
func documentAttachmentPath(project, run, rid, hash string) string {
	return "/api/v1/projects/" + project + "/testruns/" + run + "/results/" + rid + "/attachments/" + hash
}

// listResults returns the run's result rows (id-ordered by the listing's
// default seq order).
func listResults(t *testing.T, e *env, project, run string) []map[string]any {
	t.Helper()
	resp, body := e.get(t, "/api/v1/projects/"+project+"/testruns/"+run+"/results?limit=50")
	if resp.StatusCode != 200 {
		t.Fatalf("results listing: status %d body %s", resp.StatusCode, body)
	}
	var doc struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("results listing JSON: %v", err)
	}
	if len(doc.Data) == 0 {
		t.Fatal("no results in the seeded testRun")
	}
	return doc.Data
}

// findResultByName picks one result row from the listing by test name
// (deterministic over the committed fixture regardless of listing order).
func findResultByName(t *testing.T, e *env, project, run, name string) map[string]any {
	t.Helper()
	for _, r := range listResults(t, e, project, run) {
		if n, _ := r["name"].(string); n == name {
			return r
		}
	}
	t.Fatalf("no result named %q in the seeded run", name)
	return nil
}

// etagOf fetches one path and returns its unquoted ETag (200 or fatal).
func etagOf(t *testing.T, e *env, path string) string {
	t.Helper()
	status, hdr, _ := getRaw(t, e, path)
	if status != 200 {
		t.Fatalf("GET %s: status %d", path, status)
	}
	return strings.Trim(hdr.Get("ETag"), `"`)
}

// getRawWith issues a GET with extra headers and returns status/header/body.
func getRawWith(t *testing.T, client *http.Client, url string, hdr map[string]string) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, raw
}

// TestResultDocumentAPI pins the document route's contract: 200 with the
// synthesized document, byte-identical to the report mount's data file
// (same bytes AND same ETag — the two surfaces can never drift), ETag
// revalidation (304), the LIVE vs FINISHED cache classes, and the
// no-oracle 404s for unknown or malformed result ids.
func TestResultDocumentAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "doc", "run-1", false)
	login := findResultByName(t, e, "doc", id, "user can log in")
	rid := resultID(login)

	status, hdr, body := getRaw(t, e, documentPath("doc", id, rid))
	if status != 200 {
		t.Fatalf("document: status %d body %s", status, body)
	}
	if ct := hdr.Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("document content-type = %q", ct)
	}
	etag := strings.Trim(hdr.Get("ETag"), `"`)
	if etag == "" {
		t.Fatal("document carries no ETag")
	}
	// FINISHED run: bounded freshness window (the serving/caching policy).
	if cc := hdr.Get("Cache-Control"); cc != "private, max-age=300" {
		t.Errorf("finished document cache-control = %q, want private, max-age=300", cc)
	}

	// Wire shape: the document parses and carries the awesome contract's
	// top-level keys (the golden test below pins the full shape).
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("document JSON: %v", err)
	}
	for _, k := range []string{"id", "name", "status", "start", "stop", "duration",
		"labels", "parameters", "steps", "error", "testCase", "setup", "teardown",
		"history", "retries", "breadcrumbs", "attachments", "order", "testorama"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("document missing key %q", k)
		}
	}
	if v, _ := doc["name"].(string); v != "user can log in" {
		t.Errorf("document name = %q", v)
	}
	if v, _ := doc["status"].(string); v != "passed" {
		t.Errorf("document status = %q", v)
	}

	// BYTE PARITY with the report mount: the API document is the exact
	// file the vendored viewer fetches — same bytes, same validator.
	mStatus, mHdr, mBody := getRaw(t, e, "/testruns/"+id+"/report/awesome/data/test-results/"+rid+".json")
	if mStatus != 200 {
		t.Fatalf("mount data file: status %d", mStatus)
	}
	if !bytes.Equal(body, mBody) {
		t.Errorf("API document and mount data file differ (%d vs %d bytes)", len(body), len(mBody))
	}
	if strings.Trim(mHdr.Get("ETag"), `"`) != etag {
		t.Errorf("API document ETag %q != mount ETag %q — the surfaces drifted", etag, strings.Trim(mHdr.Get("ETag"), `"`))
	}

	// Conditional GET: a matching If-None-Match answers 304.
	cStatus, _, _ := getRawWith(t, e.client, e.ts.URL+documentPath("doc", id, rid),
		map[string]string{"If-None-Match": `"` + etag + `"`})
	if cStatus != http.StatusNotModified {
		t.Errorf("If-None-Match revalidation = %d, want 304", cStatus)
	}

	// LIVE run: mutable-while-live — revalidate every fetch, no window.
	liveID := seedEmbedded(t, e, "doc", "run-live", true)
	liveLogin := findResultByName(t, e, "doc", liveID, "user can log in")
	liveRID := resultID(liveLogin)
	lStatus, lHdr, _ := getRaw(t, e, documentPath("doc", liveID, liveRID))
	if lStatus != 200 {
		t.Fatalf("live document: status %d", lStatus)
	}
	if cc := lHdr.Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("live document cache-control = %q, want private, no-cache", cc)
	}

	// LIVE INVALIDATION (review fix): a mutation moves the validator on
	// BOTH surfaces, and the two stay equal to each other throughout — the
	// memoized snapshot rebuilds on its stamp inputs (counters, result
	// seq), so the API document and the mount data file invalidate
	// together and can never drift apart.
	liveMount := "/testruns/" + liveID + "/report/awesome/data/test-results/" + liveRID + ".json"
	a1 := etagOf(t, e, documentPath("doc", liveID, liveRID))
	m1 := etagOf(t, e, liveMount)
	if a1 == "" || a1 != m1 {
		t.Fatalf("pre-mutation live ETags: api %q mount %q (want equal, non-empty)", a1, m1)
	}
	// Mutate: post ONE genuinely new result to the live run (the per-result
	// lane) — a new row moves Total and ResultSeq, both ETag inputs. (A
	// re-upload of the same fixture files is idempotent by filename and
	// moves nothing — the counters and seq stay put, verified while writing
	// this test.)
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/doc/testruns/"+liveID+"/results",
		strings.NewReader(`{"name":"live-invalidation-probe","status":"passed","start":1,"stop":2}`))
	req.Header.Set("Content-Type", "application/json")
	presp, pbody := e.do(t, req)
	if presp.StatusCode != 200 {
		t.Fatalf("post new result to live run: status %d body %v", presp.StatusCode, pbody)
	}
	a2 := etagOf(t, e, documentPath("doc", liveID, liveRID))
	m2 := etagOf(t, e, liveMount)
	if a2 == a1 {
		t.Errorf("live document ETag did not move after mutation: %q", a2)
	}
	if m2 == m1 {
		t.Errorf("live mount ETag did not move after mutation: %q", m2)
	}
	if a2 != m2 {
		t.Errorf("post-mutation live ETags drifted: api %q mount %q", a2, m2)
	}

	// Unknown result id: the listing route's 404, no oracle.
	uStatus, _, uBody := getRaw(t, e, documentPath("doc", id, "no-such-result"))
	if uStatus != 404 {
		t.Fatalf("unknown result: status %d body %s", uStatus, uBody)
	}
	var uErr ingest.APIError
	if err := json.Unmarshal(uBody, &uErr); err != nil || uErr.Code != "result-not-found" {
		t.Errorf("unknown result body = %s (want error result-not-found)", uBody)
	}
	// Malformed result id (path separators smuggled through %-encoding):
	// same 404, never a different answer shape.
	mfStatus, _, _ := getRaw(t, e, "/api/v1/projects/doc/testruns/"+id+"/results/a%2Fb/document")
	if mfStatus != 404 {
		t.Errorf("malformed result id: status %d, want 404", mfStatus)
	}
}

// TestResultDocumentWireGolden pins the document's wire shape against a
// committed golden (the conformance_test pattern: ingest the frozen
// fixture, canonicalize deterministically, compare — a synthesis change
// that moves the document reds here; regenerate with
// `go test ./internal/server -run TestResultDocumentWireGolden -update-golden`).
func TestResultDocumentWireGolden(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "golden", "wire-1", false)
	login := findResultByName(t, e, "golden", id, "user can log in")

	_, _, body := getRaw(t, e, documentPath("golden", id, resultID(login)))
	got := canonicalJSON(t, body)
	path := filepath.Join("testdata", "result-document.golden.json")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // G301: the repository's testdata directory, created by -update-golden: 0755 is the tree's directory mode (fix-lint-gosec, R-LG-3)
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil { //nolint:gosec // G306: a golden file committed to the tree, written by -update-golden: 0644 is the repository's file mode (fix-lint-gosec, R-LG-3)
			t.Fatal(err)
		}
		t.Logf("golden updated: %s", path)
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // G304: the test's own golden file, a constant testdata path of this package (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read golden (regenerate with -update-golden): %v", err)
	}
	if !bytes.Equal(got, bytes.TrimRight(want, "\n")) {
		t.Fatalf("per-result document wire shape drifted from %s — regenerate with -update-golden after review", path)
	}
}

// docIDRe scrubs grammar-conforming entity ids from golden values: the
// deterministic run_/res_ mints embed the mint-time timestamp
// (add-orgs-tenancy rule 2), so ids are volatile between runs. The id
// SHAPE is pinned by the model grammar tests; this golden pins the wire
// shape around it.
var docIDRe = regexp.MustCompile(`\b(org|spc|pro|run|res|usr|grp|dfc|dsh)_[0-9A-HJKMNP-TVWXYZ]{26}\b`)

// canonicalJSON re-renders a JSON body deterministically (object keys
// sorted, numbers preserved verbatim, id tokens scrubbed) so goldens
// compare bytes.
func canonicalJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	raw = docIDRe.ReplaceAll(raw, []byte("<scrubbed:id>"))
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("canonicalJSON decode: %v", err)
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("canonicalJSON encode: %v", err)
	}
	return out
}

// TestResultDocumentAttachmentsAPI pins the attachment-bytes route: the
// exact blob bytes stream with the mount's serving contract (content type
// from the strict inline allowlist, ETag = blob hash, immutable cache,
// 304 revalidation), and the (result, hash) PAIRING is enforced — a hash
// linked to a different result of the run answers 404 like a foreign one.
func TestResultDocumentAttachmentsAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "doc", "run-1", false)
	login := findResultByName(t, e, "doc", id, "user can log in")
	// The checkout RETRY (passed attempt) carries NO attachments — the
	// pairing probe below needs a result that links nothing.
	var retry map[string]any
	for _, r := range listResults(t, e, "doc", id) {
		if n, _ := r["name"].(string); n == "guest can check out" {
			if st, _ := r["status"].(string); st == "passed" {
				retry = r
			}
		}
	}
	if retry == nil {
		t.Fatal("no passed checkout attempt (the retry fixture row) in the seeded run")
	}
	// The FAILED checkout attempt links the SAME screenshot blob login
	// does (the fixture references one file; content addressing dedupes
	// it) — the shared-blob probe below needs a SECOND linking result.
	var failedAttempt map[string]any
	for _, r := range listResults(t, e, "doc", id) {
		if n, _ := r["name"].(string); n == "guest can check out" {
			if st, _ := r["status"].(string); st == "failed" {
				failedAttempt = r
			}
		}
	}
	if failedAttempt == nil {
		t.Fatal("no failed checkout attempt in the seeded run")
	}

	// The listing route is the hash source of truth.
	lr, lb := e.get(t, "/api/v1/projects/doc/testruns/"+id+"/results/"+resultID(login)+"/attachments")
	if lr.StatusCode != 200 {
		t.Fatalf("attachment listing: status %d body %s", lr.StatusCode, lb)
	}
	var list struct {
		Data []struct {
			Hash string `json:"hash"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(lb), &list); err != nil || len(list.Data) == 0 {
		t.Fatalf("attachment listing parse: %v (%s)", err, lb)
	}
	hash := list.Data[0].Hash

	status, hdr, body := getRaw(t, e, documentAttachmentPath("doc", id, resultID(login), hash))
	if status != 200 {
		t.Fatalf("attachment bytes: status %d body %s", status, body)
	}
	want, err := os.ReadFile(filepath.Join("..", "ingest", "testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, want) {
		t.Errorf("attachment bytes differ from the fixture blob (%d vs %d)", len(body), len(want))
	}
	if ct := hdr.Get("Content-Type"); ct != "image/png" {
		t.Errorf("attachment content-type = %q, want image/png", ct)
	}
	if hdr.Get("ETag") != `"`+hash+`"` {
		t.Errorf("attachment ETag = %q, want the blob hash", hdr.Get("ETag"))
	}
	if disp := hdr.Get("Content-Disposition"); disp != "inline" {
		t.Errorf("attachment disposition = %q, want inline", disp)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("attachment cache-control = %q", cc)
	}
	// Content-addressed: revalidation is a free 304.
	cStatus, _, _ := getRawWith(t, e.client, e.ts.URL+documentAttachmentPath("doc", id, resultID(login), hash),
		map[string]string{"If-None-Match": `"` + hash + `"`})
	if cStatus != http.StatusNotModified {
		t.Errorf("attachment If-None-Match = %d, want 304", cStatus)
	}

	// SHARED BLOB (review fix): the same content-addressed hash serves 200
	// under EVERY result that links it — login AND the failed checkout
	// attempt — with identical bytes. Prove the linkage first (the failed
	// attempt's listing carries the hash), so the positive GETs cannot be
	// vacuous.
	_, flb := e.get(t, "/api/v1/projects/doc/testruns/"+id+"/results/"+resultID(failedAttempt)+"/attachments")
	if !strings.Contains(flb, hash) {
		t.Fatalf("failed attempt's listing does not carry the shared hash — fixture drift: %s", flb)
	}
	s2, _, b2 := getRaw(t, e, documentAttachmentPath("doc", id, resultID(failedAttempt), hash))
	if s2 != 200 {
		t.Errorf("shared blob under the second linking result: status %d, want 200", s2)
	} else if !bytes.Equal(b2, body) {
		t.Errorf("shared blob bytes differ between linkings (%d vs %d bytes)", len(b2), len(body))
	}

	// PAIRING: the shared hash EXISTS in this run but the RETRY result
	// links nothing — asking for it under the retry's path is a 404 (the
	// route is scoped to the result, not the run; the positive probes
	// above prove this 404 is the pairing gate, not a blob miss).
	pStatus, _, pBody := getRaw(t, e, documentAttachmentPath("doc", id, resultID(retry), hash))
	if pStatus != 404 {
		t.Errorf("unlinked hash under a result with no attachments: status %d, want 404", pStatus)
	}
	var pErr ingest.APIError
	if err := json.Unmarshal(pBody, &pErr); err != nil || pErr.Code != "attachment-not-found" {
		t.Errorf("unlinked hash body = %s (want attachment-not-found)", pBody)
	}
	// The retry's own attachment listing is honestly empty.
	if s, _, rb := getRaw(t, e, "/api/v1/projects/doc/testruns/"+id+"/results/"+resultID(retry)+"/attachments"); s != 200 || !strings.Contains(string(rb), `"data":[]`) {
		t.Errorf("retry attachment listing = %d %s (want empty data)", s, rb)
	}

	// Unknown hash, malformed hash (traversal shape), unknown result.
	if s, _, _ := getRaw(t, e, documentAttachmentPath("doc", id, resultID(login), strings.Repeat("ab", 32))); s != 404 {
		t.Errorf("unknown hash: status %d, want 404", s)
	}
	if s, _, _ := getRaw(t, e, "/api/v1/projects/doc/testruns/"+id+"/results/"+resultID(login)+"/attachments/%2e%2e"); s != 404 {
		t.Errorf("dot-dot hash: status %d, want 404", s)
	}
	if s, _, _ := getRaw(t, e, documentAttachmentPath("doc", id, "no-such-result", hash)); s != 404 {
		t.Errorf("unknown result: status %d, want 404", s)
	}
}

// --- adversarial auth (keys mode) ---------------------------------------------------

// authGetRaw issues a bearer GET on an authEnv and returns raw bytes.
func authGetRaw(t *testing.T, e *authEnv, path, token string) (int, http.Header, []byte) {
	t.Helper()
	hdr := map[string]string{}
	if token != "" {
		hdr["Authorization"] = "Bearer " + token
	}
	return getRawWith(t, e.client, e.ts.URL+path, hdr)
}

// seedAuthRun uploads the embed fixture into an authEnv (admin token).
func seedAuthRun(t *testing.T, e *authEnv, project, ref string) string {
	t.Helper()
	payload, contentType := multipartBody(t, embedFixture(t))
	status, _, body := e.call("POST", "/api/v1/projects/"+project+"/uploads", adminToken,
		bytes.NewReader(payload), map[string]string{"Content-Type": contentType, "X-Testrun-Ref": ref})
	if status != 200 {
		t.Fatalf("seed upload %s/%s: status %d body %v", project, ref, status, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testrunId in %v", body)
	}
	return id
}

// authFindResultByName picks a result id by test name on an authEnv.
func authFindResultByName(t *testing.T, e *authEnv, project, run, name, token string) string {
	t.Helper()
	status, _, body := e.call("GET", "/api/v1/projects/"+project+"/testruns/"+run+"/results?limit=50", token, nil, nil)
	if status != 200 {
		t.Fatalf("results listing: status %d body %v", status, body)
	}
	raw, _ := json.Marshal(body["data"])
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("results listing rows: %v", err)
	}
	for _, r := range rows {
		if n, _ := r["name"].(string); n == name {
			id, _ := r["id"].(string)
			return id
		}
	}
	t.Fatalf("no result named %q", name)
	return ""
}

// TestResultDocumentAuthAdversarial pins the API plane's enforcement on
// the document + attachment routes: a read-only key READS (the surface is
// a read), a write-only key is refused naming the scope, anonymous is
// 401, and a cross-project run id answers the no-leak 404 —
// byte-identical to the same key asking for a nonexistent run.
func TestResultDocumentAuthAdversarial(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, viewerToken := e.createKey(keyBody("viewer", []string{"alpha"}, []string{"read:*"}, ""))
	_, ciToken := e.createKey(keyBody("ci-only", []string{"alpha"}, []string{"results:write"}, ""))

	alphaRun := seedAuthRun(t, e, "alpha", "run-1")
	betaRun := seedAuthRun(t, e, "beta", "run-1")
	rid := authFindResultByName(t, e, "alpha", alphaRun, "user can log in", adminToken)

	// Read-only key reads both surfaces (200, real document).
	s, _, b := authGetRaw(t, e, documentPath("alpha", alphaRun, rid), viewerToken)
	if s != 200 {
		t.Fatalf("viewer key document: status %d body %s", s, b)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil || doc["name"] != "user can log in" {
		t.Fatalf("viewer key document body: %v", err)
	}
	// The attachment hash comes from the listing (viewer-readable).
	ls, _, lb := e.call("GET", "/api/v1/projects/alpha/testruns/"+alphaRun+"/results/"+rid+"/attachments", viewerToken, nil, nil)
	if ls != 200 {
		t.Fatalf("viewer key attachment listing: status %d body %v", ls, lb)
	}
	lraw, _ := json.Marshal(lb["data"])
	var items []struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(lraw, &items); err != nil || len(items) == 0 {
		t.Fatalf("attachment listing parse: %v (%s)", err, lraw)
	}
	if s, _, _ := authGetRaw(t, e, documentAttachmentPath("alpha", alphaRun, rid, items[0].Hash), viewerToken); s != 200 {
		t.Errorf("viewer key attachment bytes: status %d, want 200", s)
	}

	// Write-only key (CI lane): refused, naming the missing scope.
	s, _, fb := e.call("GET", documentPath("alpha", alphaRun, rid), ciToken, nil, nil)
	if s != 403 {
		t.Fatalf("write-only key document: status %d body %v (want 403)", s, fb)
	}
	if msg, _ := fb["message"].(string); !strings.Contains(msg, "results:read") {
		t.Errorf("403 body does not name the scope: %v", fb)
	}
	if s, _, _ := e.call("GET", documentAttachmentPath("alpha", alphaRun, rid, items[0].Hash), ciToken, nil, nil); s != 403 {
		t.Errorf("write-only key attachment: status %d, want 403", s)
	}

	// Anonymous: 401 with the WWW-Authenticate challenge.
	s, hh, _ := authGetRaw(t, e, documentPath("alpha", alphaRun, rid), "")
	if s != 401 {
		t.Errorf("anonymous document: status %d, want 401", s)
	}
	if hh.Get("WWW-Authenticate") == "" {
		t.Error("anonymous document carries no WWW-Authenticate")
	}

	// CROSS-PROJECT RUN ID: the viewer key may name project alpha, but
	// beta's run id under alpha's path answers the no-leak 404 —
	// byte-identical to the answer for a run that does not exist.
	xStatus, _, xBody := authGetRaw(t, e, documentPath("alpha", betaRun, rid), viewerToken)
	if xStatus != 404 {
		t.Fatalf("cross-project run: status %d body %s (want 404)", xStatus, xBody)
	}
	nStatus, _, nBody := authGetRaw(t, e, documentPath("alpha", "ffffffffffffffffffffffff", rid), viewerToken)
	if nStatus != 404 {
		t.Fatalf("nonexistent run: status %d (want 404)", nStatus)
	}
	if !bytes.Equal(xBody, nBody) {
		t.Errorf("cross-project 404 leaks (bodies differ):\n foreign-run: %s\n unknown-run: %s", xBody, nBody)
	}
	xaStatus, _, xaBody := authGetRaw(t, e, documentAttachmentPath("alpha", betaRun, rid, items[0].Hash), viewerToken)
	if xaStatus != 404 || !bytes.Equal(xaBody, nBody) {
		t.Errorf("cross-project attachment: status %d body %s — must match the unknown-run 404", xaStatus, xaBody)
	}

	// Control: the admin token reads across projects.
	if s, _, _ := authGetRaw(t, e, documentPath("beta", betaRun, authFindResultByName(t, e, "beta", betaRun, "user can log in", adminToken)), adminToken); s != 200 {
		t.Errorf("admin cross-project read: status %d, want 200", s)
	}
}

// TestResultDocumentHiddenRun pins the standing-filter boundary on the
// document surface: a hidden run (and a hidden result) answer 404 without
// an oracle — the same bytes a genuinely missing run answers with.
func TestResultDocumentHiddenRun(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, viewerToken := e.createKey(keyBody("viewer", []string{"alpha"}, []string{"read:*"}, ""))

	run := seedAuthRun(t, e, "alpha", "hide-1")
	loginID := authFindResultByName(t, e, "alpha", run, "user can log in", adminToken)
	checkoutID := authFindResultByName(t, e, "alpha", run, "guest can check out", adminToken)

	// Control: both documents read before hiding.
	if s, _, _ := authGetRaw(t, e, documentPath("alpha", run, loginID), viewerToken); s != 200 {
		t.Fatalf("pre-hide document: status %d, want 200", s)
	}

	// HIDDEN RESULT: the result drops from synthesis — its document 404s
	// with the result-not-found shape while the sibling still serves.
	if s, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/results/"+loginID+"/hide",
		adminToken, strings.NewReader(`{"reason":"test"}`), nil); s != 200 {
		t.Fatalf("hide result: status %d body %v", s, b)
	}
	if s, _, b := authGetRaw(t, e, documentPath("alpha", run, loginID), viewerToken); s != 404 {
		t.Fatalf("hidden result document: status %d body %s (want 404)", s, b)
	}
	if s, _, _ := authGetRaw(t, e, documentPath("alpha", run, checkoutID), viewerToken); s != 200 {
		t.Errorf("sibling document after hiding login: status %d, want 200", s)
	}

	// HIDDEN RUN: the whole run vanishes — 404 byte-identical to an
	// unknown run id (existence never leaks through the document surface).
	// Before hiding, capture a REAL linked hash and prove it serves — the
	// post-hide 404 must be the visibility gate, never an unknown-hash
	// miss (review fix: a fabricated hash would 404 either way).
	lstat, _, lbody := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"/results/"+checkoutID+"/attachments", viewerToken, nil, nil)
	if lstat != 200 {
		t.Fatalf("pre-hide attachment listing: status %d body %v", lstat, lbody)
	}
	lraw, _ := json.Marshal(lbody["data"])
	var atts []struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(lraw, &atts); err != nil || len(atts) == 0 {
		t.Fatalf("pre-hide attachment listing parse: %v (%s)", err, lraw)
	}
	realHash := atts[0].Hash
	if s, _, _ := authGetRaw(t, e, documentAttachmentPath("alpha", run, checkoutID, realHash), viewerToken); s != 200 {
		t.Fatalf("pre-hide attachment bytes (control): status %d, want 200", s)
	}
	if s, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide",
		adminToken, strings.NewReader(`{"reason":"test"}`), nil); s != 200 {
		t.Fatalf("hide run: status %d body %v", s, b)
	}
	hStatus, _, hBody := authGetRaw(t, e, documentPath("alpha", run, checkoutID), viewerToken)
	if hStatus != 404 {
		t.Fatalf("hidden run document: status %d body %s (want 404)", hStatus, hBody)
	}
	nStatus, _, nBody := authGetRaw(t, e, documentPath("alpha", "ffffffffffffffffffffffff", checkoutID), viewerToken)
	if nStatus != 404 || !bytes.Equal(hBody, nBody) {
		t.Errorf("hidden-run 404 leaks (status %d/%d, bodies %s vs %s)", hStatus, nStatus, hBody, nBody)
	}
	// The attachment bytes vanish with the run too: the REAL linked hash
	// (served 200 moments ago) answers the same unknown-run 404.
	aStatus, _, aBody := authGetRaw(t, e, documentAttachmentPath("alpha", run, checkoutID, realHash), viewerToken)
	if aStatus != 404 || !bytes.Equal(aBody, nBody) {
		t.Errorf("hidden-run attachment: status %d body %s — want the unknown-run 404", aStatus, aBody)
	}
}
