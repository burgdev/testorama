// Spec-scenario coverage the review round flagged as gaps, filled as
// end-to-end tests: parse-error quarantine (spec 02: per-file parse failure
// quarantines while the batch proceeds), the malformed-label scenario from
// the ingest delta (value-less label skipped, result ingests, no 5xx), and
// the /files traversal defense for the encoded dot-segment forms that DO
// reach the handler behind http.ServeMux (the raw ".." form is 301-cleaned
// by the mux before the handler runs — asserted separately).
package server_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// fileOutcomes maps filename → per-file outcome object of a batch response.
func fileOutcomes(t *testing.T, body map[string]any) map[string]map[string]any {
	t.Helper()
	rawList, ok := body["files"].([]any)
	if !ok {
		t.Fatalf("no files array in response: %v", body)
	}
	out := make(map[string]map[string]any, len(rawList))
	for _, f := range rawList {
		fm, _ := f.(map[string]any)
		name, _ := fm["filename"].(string)
		if name == "" {
			t.Fatalf("outcome without filename: %v", fm)
		}
		out[name] = fm
	}
	return out
}

// --- Parse-error quarantine, e2e (review gap: quarantine path) -----------

// TestParseErrorQuarantinePartialSuccessE2E uploads a batch where one file
// is unparsable: the batch proceeds (200, no 5xx), only parseable results
// count, the bad file is parked byte-exact under the testRun quarantine
// prefix with an ingest.quarantine event, and an identical re-upload of the
// quarantined version reports noop with the quarantine detail.
func TestParseErrorQuarantinePartialSuccessE2E(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	const badName = "99-corrupt-result.json"
	garbage := []byte("\x00\x01 not json — and proud of it")
	batch := make(map[string][]byte, len(files)+1)
	for k, v := range files {
		batch[k] = v
	}
	batch[badName] = garbage

	resp, body := e.postMultipart(t, "/api/v1/projects/qlab/uploads", batch,
		map[string]string{"X-Testrun-Ref": "q#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("partial batch = %d, want 200 (parse errors quarantine, batch proceeds): %v", resp.StatusCode, body)
	}
	c := counters(t, body)
	if f64(t, c, "total") != 2 || f64(t, c, "passed") != 2 || f64(t, c, "flaky") != 1 {
		t.Fatalf("counters = %v, want only the parseable subset (2 total / 2 passed / 1 flaky)", c)
	}
	testRunID, _ := body["testrunId"].(string)
	if testRunID == "" {
		t.Fatalf("no testRunId: %v", body)
	}

	// Per-file outcomes: the bad file quarantined, every good file stored.
	ocs := fileOutcomes(t, body)
	if len(ocs) != len(batch) {
		t.Fatalf("outcomes = %d, want one per uploaded file (%d)", len(ocs), len(batch))
	}
	oc := ocs[badName]
	if oc["status"] != "quarantined" || oc["detail"] != "unparsable; quarantined" {
		t.Errorf("corrupt file outcome = %v, want quarantined/\"unparsable; quarantined\"", oc)
	}
	for name := range files {
		if ocs[name]["status"] != "stored" {
			t.Errorf("good file %s outcome = %v, want stored (batch not poisoned)", name, ocs[name])
		}
	}

	// The quarantined bytes are the file's raw copy — a member of the
	// batch's pack below the pack ceiling, its own object at or above it,
	// never a second object under a quarantine prefix (openspec
	// add-ingest-batch-packs, design §4): the registry row's ref serves
	// the byte-exact original through the server's store, by the row's
	// own shape.
	var qKey string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = ? AND status = 'quarantined' ORDER BY version DESC LIMIT 1`),
		testRunID, badName).Scan(&qKey); err != nil {
		t.Fatalf("quarantine registry row: %v", err)
	}
	if strings.Contains(qKey, "/quarantine/") {
		t.Fatalf("the quarantined file is stored under the retired prefix: %s", qKey)
	}
	rc, err := e.store.Get(context.Background(), qKey)
	if err != nil {
		t.Fatalf("quarantined bytes missing at %s: %v", qKey, err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, garbage) {
		t.Errorf("quarantined bytes mutated: %q", got)
	}

	// The registry row for the quarantined version satisfies the
	// bytes↔content_hash invariant like any stored file.
	assertRegistryBytesMatch(t, e, testRunID)

	// ingest.quarantine event with the parse-error reason.
	payloads := queryStrings(t, e,
		`SELECT payload FROM event_outbox WHERE event_type = 'ingest.quarantine' AND testrun_id = ?`, testRunID)
	if len(payloads) == 0 || !strings.Contains(payloads[0], `"reason":"parse error"`) {
		t.Fatalf("ingest.quarantine payloads = %q, want reason \"parse error\"", payloads)
	}

	// Identical re-upload: the quarantined version is a deterministic
	// parse failure → noop with the quarantine detail; counters unchanged.
	resp2, body2 := e.postMultipart(t, "/api/v1/projects/qlab/uploads", batch,
		map[string]string{"X-Testrun-Ref": "q#1"})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("identical re-upload = %d: %v", resp2.StatusCode, body2)
	}
	oc2 := fileOutcomes(t, body2)[badName]
	if oc2["status"] != "noop" || oc2["detail"] != "identical re-upload of a quarantined version" {
		t.Errorf("re-uploaded quarantine outcome = %v, want noop with quarantine detail", oc2)
	}
	c2 := counters(t, body2)
	for _, k := range []string{"total", "passed", "failed", "broken", "skipped", "unknown", "flaky"} {
		if c[k] != c2[k] {
			t.Fatalf("counters changed on quarantined re-upload: %v → %v", c, c2)
		}
	}
}

// TestQuarantinedReplacementKeepsPriorVersionIndexed pins the "quarantine
// hides nothing" invariant: re-uploading garbage under a filename that has
// an INDEXED version quarantines the new bytes but keeps the prior version
// and its counters untouched (never dropped, never double-counted).
func TestQuarantinedReplacementKeepsPriorVersionIndexed(t *testing.T) {
	e := newEnv(t, nil)
	good := allureFixture(t)["00-login-passed-result.json"]
	const name = "50-report-result.json"

	resp, b1 := e.postMultipart(t, "/api/v1/projects/qrep/uploads?live=1",
		map[string][]byte{name: good}, map[string]string{"X-Testrun-Ref": "rep#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("v1 upload = %d: %v", resp.StatusCode, b1)
	}
	testRunID, _ := b1["testrunId"].(string)
	if f64(t, counters(t, b1), "total") != 1 {
		t.Fatalf("v1 counters = %v", b1["counters"])
	}

	resp2, b2 := e.postMultipart(t, "/api/v1/projects/qrep/uploads?live=1",
		map[string][]byte{name: []byte("{ this is not allure")}, map[string]string{"X-Testrun-Ref": "rep#1"})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("replacement upload = %d, want 200 (quarantine, not 5xx): %v", resp2.StatusCode, b2)
	}
	oc := fileOutcomes(t, b2)[name]
	if oc["status"] != "quarantined" {
		t.Fatalf("replacement outcome = %v, want quarantined", oc)
	}
	if v, _ := oc["version"].(float64); v != 2 {
		t.Errorf("replacement quarantine version = %v, want 2 (next slot, never hides v1)", oc["version"])
	}

	// The prior version stays indexed exactly once with its original status.
	rows := queryStrings(t, e,
		`SELECT status FROM test_results WHERE testrun_id = ? AND filename = ?`, testRunID, name)
	if len(rows) != 1 || rows[0] != "passed" {
		t.Fatalf("indexed results for %s = %v, want exactly the v1 passed row", name, rows)
	}
	// TestRun counters survived the garbage replacement unchanged.
	totals := queryStrings(t, e,
		`SELECT cnt_total || '/' || cnt_passed || '/' || cnt_flaky FROM testruns WHERE id = ?`, testRunID)
	if len(totals) != 1 || totals[0] != "1/1/0" {
		t.Fatalf("testRun counters after quarantine = %v, want 1/1/0 (unchanged)", totals)
	}

	// Both immutable raw versions exist; v1 bytes are untouched.
	keys := queryStrings(t, e,
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version`,
		testRunID, name)
	if len(keys) != 2 || !strings.HasSuffix(keys[1], "-v2") {
		t.Fatalf("raw versions = %v, want v1 + v2", keys)
	}
	rc, err := e.store.Get(context.Background(), keys[0])
	if err != nil {
		t.Fatalf("get v1: %v", err)
	}
	orig, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(orig, good) {
		t.Errorf("v1 raw bytes changed by quarantined replacement")
	}
	assertRegistryBytesMatch(t, e, testRunID)
}

// --- Scenario: malformed label tolerated (ingest spec delta) -------------

// TestMalformedLabelSkippedE2E uploads a result whose labels include
// value-less and name-less entries: the result still ingests (200, no 5xx)
// and only the clean label lands in test_labels.
func TestMalformedLabelSkippedE2E(t *testing.T) {
	e := newEnv(t, nil)
	result := `{"uuid":"uuid-ml","historyId":"hist-ml","name":"labels","fullName":"suite.labels","status":"passed",` +
		`"labels":[{"name":"story"},{"value":"anonymous"},{"name":"severity","value":"critical"}]}`
	resp, body := e.postMultipart(t, "/api/v1/projects/labtest/uploads",
		map[string][]byte{"00-labels-result.json": []byte(result)},
		map[string]string{"X-Testrun-Ref": "ml#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("malformed-label upload = %d, want 200 (tolerated, no 5xx): %v", resp.StatusCode, body)
	}
	if f64(t, counters(t, body), "total") != 1 {
		t.Fatalf("counters = %v, want the result ingested", body["counters"])
	}
	testRunID, _ := body["testrunId"].(string)

	labels := queryStrings(t, e,
		`SELECT l.name || '=' || l.value FROM test_labels l
		 JOIN test_results r ON r.id = l.result_id
		 WHERE r.testrun_id = ? ORDER BY 1`, testRunID)
	joined := strings.Join(labels, ",")
	if strings.Contains(joined, "story") || strings.Contains(joined, "anonymous") {
		t.Errorf("malformed labels ingested: %v", labels)
	}
	if !strings.Contains(joined, "severity=critical") {
		t.Errorf("clean label dropped alongside malformed ones: %v", labels)
	}
}

// --- /files traversal: the forms that reach the handler -------------------

// TestFilesTraversalRefsRejected exercises the handler's own ref validation
// with encoded dot segments (these pass ServeMux path cleaning and reach
// handleFiles), plus the raw form whose net effect through the mux redirect
// must never be a 200 with content.
func TestFilesTraversalRefsRejected(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	_, body := e.postMultipart(t, "/api/v1/projects/trav/uploads", files,
		map[string]string{"X-Testrun-Ref": "trav#1"})
	testRunID, _ := body["testrunId"].(string)
	if testRunID == "" {
		t.Fatalf("upload failed: %v", body)
	}

	for _, u := range []string{
		"/files/..%2fetc%2fpasswd",
		"/files/..%2F..%2Fetc%2fpasswd",
		"/files/%2e%2e/etc/passwd",
		// Traversal buried after a real prefix, aiming above the root.
		"/files/p/trav/l/" + testRunID + "/raw/..%2f..%2f..%2f..%2f..%2fetc%2fpasswd",
	} {
		resp, b := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+u, nil))
		if resp.StatusCode != http.StatusBadRequest || b["error"] != "bad-ref" {
			t.Errorf("GET %s = %d %v, want 400 bad-ref (handler-level rejection)", u, resp.StatusCode, b)
		}
	}

	// Raw dot segments are cleaned by the mux; the followed response must
	// never serve file content.
	resp, raw := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+"/files/../etc/passwd", nil))
	if resp.StatusCode == http.StatusOK {
		t.Errorf("raw traversal GET = 200 with body %v", raw)
	}
}
