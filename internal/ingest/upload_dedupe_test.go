// upload_dedupe_test.go — the fix-upload-dedup repros (openspec
// fix-upload-dedup). The owner shape: the same report directory re-uploaded
// into the SAME testrun, each session wrapping its bytes under DIFFERENT
// filenames (a fresh zip/dir root, renamed report folders, client-side
// minted names) — previously every file landed as a NEW registry version
// and the run's results multiplied into phantom retries (2698 rows, 2698
// distinct filenames, one boilerplate message_key ×2626). The law: file
// identity is the sha256 of the bytes, scoped to the testrun — identical
// content is SKIPPED (noop, honest dedup detail), different content (a
// real retry: fresh timing/status/message) lands normally.
package ingest

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// renamedFiles re-wraps the same bytes under new filenames — the owner's
// per-session report root (every upload session of the same directory
// carried its own prefix).
func renamedFiles(prefix string, files []FileInput) []FileInput {
	out := make([]FileInput, len(files))
	for i, f := range files {
		out[i] = FileInput{Name: prefix + f.Name, Content: f.Content}
	}
	return out
}

// storedCount counts the outcomes a remote import would report as
// "imported" (the same honest accounting the direct upload response
// carries per file).
func storedCount(res *BatchResult) int {
	n := 0
	for _, oc := range res.Files {
		if oc.Status == OutcomeStored {
			n++
		}
	}
	return n
}

// TestSameDirectoryTwiceDedupesByContent is THE repro: the same directory
// uploaded twice to the same testrun, the second session's filenames
// prefixed (a fresh zip root). The second upload imports 0, reports every
// file deduped, and the run keeps exactly one result set.
func TestSameDirectoryTwiceDedupesByContent(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#42", Files: files})
	if aerr != nil {
		t.Fatalf("first upload: %d %s", aerr.Status, aerr.Message)
	}
	if storedCount(res1) != len(files) {
		t.Fatalf("first upload stored %d of %d files", storedCount(res1), len(files))
	}

	var rowsBefore int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ?`), res1.TestRunID).Scan(&rowsBefore); err != nil {
		t.Fatal(err)
	}
	if rowsBefore != 3 { // login + the checkout case's two attempts
		t.Fatalf("setup: %d result rows after first upload, want 3", rowsBefore)
	}

	// The re-upload: identical bytes, DIFFERENT filenames, same testrun
	// (same ref → the natural-key resolution pins the run).
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: renamedFiles("results-20261114/", files),
	})
	if aerr != nil {
		t.Fatalf("re-upload: %d %s", aerr.Status, aerr.Message)
	}
	if res2.TestRunID != res1.TestRunID {
		t.Fatalf("re-upload resolved to run %q, want the existing %q", res2.TestRunID, res1.TestRunID)
	}
	if got := storedCount(res2); got != 0 {
		t.Fatalf("re-upload stored %d files, want 0 (identical content must dedupe)", got)
	}
	for _, f := range files {
		oc := outcomeForBatch(res2, "results-20261114/"+f.Name)
		if oc == nil || oc.Status != OutcomeNoop {
			t.Errorf("re-upload of %s = %+v, want noop", f.Name, oc)
			continue
		}
		if !strings.Contains(oc.Detail, "deduped") {
			t.Errorf("re-upload of %s detail = %q, want the honest dedup wording", f.Name, oc.Detail)
		}
	}

	// The run keeps ONE result set: no new rows, no counter movement.
	var rowsAfter int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ?`), res1.TestRunID).Scan(&rowsAfter); err != nil {
		t.Fatal(err)
	}
	if rowsAfter != rowsBefore {
		t.Fatalf("result rows after re-upload = %d, want %d (no multiplication)", rowsAfter, rowsBefore)
	}
	if res2.Counts != res1.Counts {
		t.Fatalf("counters moved on a fully deduped re-upload: %+v → %+v", res1.Counts, res2.Counts)
	}
}

// TestRealRetryStillLands: changed content (a genuine re-run: fresh
// timing, status and message) under a NEW filename is NOT content the run
// ever saw — it lands as a new result and renders as a retry of its case.
func TestRealRetryStillLands(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	login, err := readFileFixture("00-login-passed-result.json")
	if err != nil {
		t.Fatal(err)
	}
	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#7", Files: []FileInput{{Name: "00-login-passed-result.json", Content: login}},
	})
	if aerr != nil {
		t.Fatalf("first upload: %d %s", aerr.Status, aerr.Message)
	}
	if res1.Counts.Total != 1 || res1.Counts.Passed != 1 {
		t.Fatalf("setup counters = %+v, want 1 passed", res1.Counts)
	}

	// The real retry: same case (historyId), freshly executed — new uuid,
	// new timing, failed with a message. Different bytes, different name.
	var body map[string]any
	if err := json.Unmarshal(login, &body); err != nil {
		t.Fatal(err)
	}
	body["uuid"] = "9a0f6c3e-9999-4ddd-9009-000000000009"
	body["retry"] = true
	body["status"] = "failed"
	body["start"] = 1767139300000
	body["stop"] = 1767139302800
	body["statusDetails"] = map[string]any{"message": "session expired mid-login"}
	retry, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#7",
		Files: []FileInput{{Name: "03-login-failed-retry-result.json", Content: retry}},
	})
	if aerr != nil {
		t.Fatalf("retry upload: %d %s", aerr.Status, aerr.Message)
	}
	if oc := outcomeForBatch(res2, "03-login-failed-retry-result.json"); oc == nil || oc.Status != OutcomeStored {
		t.Fatalf("real retry outcome = %+v, want stored (changed content lands)", oc)
	}
	if res2.Counts.Total != 1 || res2.Counts.Failed != 1 {
		t.Fatalf("counters after retry = %+v, want total=1 failed=1 (latest attempt wins)", res2.Counts)
	}

	// Retry chain: the new attempt chains to the original (retry_of), the
	// original loses latest, and BOTH rows stay visible (a real retry, not
	// a dedup).
	var firstID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = ?`),
		res1.TestRunID, "00-login-passed-result.json").Scan(&firstID); err != nil {
		t.Fatal(err)
	}
	var retryOf string
	var isLatest int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT retry_of, is_latest FROM test_results WHERE testrun_id = ? AND filename = ?`),
		res1.TestRunID, "03-login-failed-retry-result.json").Scan(&retryOf, &isLatest); err != nil {
		t.Fatal(err)
	}
	if retryOf != firstID {
		t.Fatalf("retry_of = %q, want the first attempt %q (renders as a retry)", retryOf, firstID)
	}
	if isLatest != 1 {
		t.Fatal("the newest attempt must carry is_latest")
	}
	var rows int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ?`), res1.TestRunID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("result rows = %d, want 2 (a real retry keeps both attempts)", rows)
	}
}

// TestSameBatchIdenticalTwinsDedupe: two byte-identical files under
// different names in ONE batch — the first lands, the second dedupes (the
// landed set grows as the batch stages).
func TestSameBatchIdenticalTwinsDedupe(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	data, err := readFileFixture("00-login-passed-result.json")
	if err != nil {
		t.Fatal(err)
	}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#9",
		Files: []FileInput{
			{Name: "a/00-login-passed-result.json", Content: data},
			{Name: "b/00-login-passed-result.json", Content: data},
		},
	})
	if aerr != nil {
		t.Fatalf("batch: %d %s", aerr.Status, aerr.Message)
	}
	if got := storedCount(res); got != 1 {
		t.Fatalf("stored %d files, want 1 (the identical twin dedupes in-batch)", got)
	}
	if oc := outcomeForBatch(res, "b/00-login-passed-result.json"); oc == nil || oc.Status != OutcomeNoop {
		t.Errorf("twin outcome = %+v, want noop", oc)
	}
	if res.Counts.Total != 1 {
		t.Fatalf("counters = %+v, want total=1 (one landing, not two)", res.Counts)
	}
}

// TestQuarantinedReuploadUnderNewNameDedupes: an unparsable file's
// identical bytes re-arriving under a different name dedupe too — the
// deterministic parser would fail identically; the bytes stay parked
// under the first quarantine key and no shadow quarantine event fires.
func TestQuarantinedReuploadUnderNewNameDedupes(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := fixtureFiles(t) // includes bad-result.json
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#11", Files: files}); aerr != nil {
		t.Fatalf("first upload: %d %s", aerr.Status, aerr.Message)
	}
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#11", Files: renamedFiles("r2/", files),
	})
	if aerr != nil {
		t.Fatalf("re-upload: %d %s", aerr.Status, aerr.Message)
	}
	oc := outcomeForBatch(res2, "r2/bad-result.json")
	if oc == nil || oc.Status != OutcomeNoop {
		t.Fatalf("quarantined twin outcome = %+v, want noop (deduped)", oc)
	}
	if oc != nil && !strings.Contains(oc.Detail, "deduped") {
		t.Errorf("quarantined twin detail = %q, want the dedup wording", oc.Detail)
	}
	var rows int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND status = 'quarantined'`),
		res2.TestRunID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("quarantined registry rows = %d, want 1 (the deduped twin mints none)", rows)
	}
}

// readFileFixture is the shared testdata reader (one place for the path).
func readFileFixture(name string) ([]byte, error) {
	return os.ReadFile("testdata/allure2/" + name) //nolint:gosec // G304: the test's own committed fixture: testdata/allure2 joined with a name from the test's own callers (fix-lint-gosec, R-LG-4)
}
