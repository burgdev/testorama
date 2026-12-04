// Allure-parity retry semantics (user decision, pinned per
// allurereport.org/docs/history-and-retries): the results DIRECTORY is the
// boundary — same-historyId files inside one dir are attempts of the same
// case, and a later attempt chains onto the earlier via retry_of within
// the run. An uncleaned, accumulated dir re-uploaded into a FRESH run
// therefore lands its attempts AS RETRIES (natural chaining: same case +
// same run + later seq = retry_of; counters deduplicated per case; flaky
// when a case's attempts disagree) — deliberately NOT content-deduped
// across runs. These tests pin that behavior so no future "fix" regresses
// the parity.
package ingest

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// parityFiles loads the full accumulated-dir shape: the login pass plus
// the checkout case's two attempts (failed first, passed retry — same
// historyId "hist-checkout-1", the retry flagged "retry": true).
func parityFiles(t *testing.T) []FileInput {
	t.Helper()
	names := []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
		"02-checkout-passed-retry-result.json",
	}
	files := make([]FileInput, 0, len(names))
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join("testdata", "allure2", n)) //nolint:gosec // G304: the test's own committed fixture: testdata/allure2 joined with a name from the test's own list (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read fixture %s: %v", n, err)
		}
		files = append(files, FileInput{Name: n, Content: data})
	}
	return files
}

// TestUncleanedDirReuploadLandsAsRetries is the pinned user scenario: the
// same accumulated dir uploaded into run A, then re-uploaded (uncleaned)
// into a FRESH run B. All files store in B — no cross-run content dedup —
// and B shows the checkout case as a retry chain with per-case deduplicated
// counters and a flaky flag where the attempts disagree.
func TestUncleanedDirReuploadLandsAsRetries(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	resA, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "run-a", Files: files})
	if aerr != nil {
		t.Fatalf("run A: %d %s", aerr.Status, aerr.Message)
	}
	if resA.Counts.Total != 2 || resA.Counts.Passed != 2 || resA.Counts.Flaky != 1 {
		t.Fatalf("run A counters = %+v, want total=2 passed=2 flaky=1 (checkout failed→passed)", resA.Counts)
	}

	// The uncleaned dir lands wholesale in the fresh run: every file STORES
	// (byte-identical content under another run is NOT a noop — Allure
	// parity: the dir is the boundary, the accumulated attempts are real).
	resB, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "run-b", Files: files})
	if aerr != nil {
		t.Fatalf("run B: %d %s", aerr.Status, aerr.Message)
	}
	for _, f := range files {
		oc := outcomeForBatch(resB, f.Name)
		if oc == nil || oc.Status != OutcomeStored {
			t.Errorf("run B outcome for %s = %+v, want stored (no cross-run dedup)", f.Name, oc)
		}
	}
	// Counters deduplicate per CASE: two cases, latest attempts both
	// passed, checkout flaky (attempts disagree).
	if resB.Counts.Total != 2 || resB.Counts.Passed != 2 || resB.Counts.Failed != 0 || resB.Counts.Flaky != 1 {
		t.Errorf("run B counters = %+v, want total=2 passed=2 failed=0 flaky=1", resB.Counts)
	}

	// The retry chain inside run B: the checkout case carries two attempts;
	// the passed retry (later seq) is latest and chains retry_of to the
	// failed first attempt; the failed attempt is not latest.
	var attempts int
	var failedNotLatest, latestChained int
	var latestStatus string
	rows, err := s.db.Read.QueryContext(ctx, `
		SELECT r.status, r.is_latest, r.retry_of
		FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE l.external_ref = 'run-b' AND c.name = 'guest can check out'
		ORDER BY r.seq`)
	if err != nil {
		t.Fatalf("select run B checkout attempts: %v", err)
	}
	defer rows.Close()
	chain := []struct {
		status   string
		isLatest bool
		retryOf  string
	}{}
	for rows.Next() {
		var st string
		var latest int
		var retryOf string
		if err := rows.Scan(&st, &latest, &retryOf); err != nil {
			t.Fatalf("scan attempt: %v", err)
		}
		chain = append(chain, struct {
			status   string
			isLatest bool
			retryOf  string
		}{st, latest == 1, retryOf})
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	attempts = len(chain)
	if attempts != 2 {
		t.Fatalf("checkout attempts in run B = %d, want 2 (the accumulated dir's failed + retry): %+v", attempts, chain)
	}
	for _, a := range chain {
		switch {
		case a.status == "failed":
			if a.isLatest {
				t.Errorf("failed first attempt is latest in run B: %+v", chain)
			} else {
				failedNotLatest++
			}
		case a.status == "passed" && a.isLatest:
			latestStatus = a.status
			if a.retryOf != "" {
				latestChained++
			}
		}
	}
	if failedNotLatest != 1 {
		t.Errorf("failed attempt count (non-latest) = %d, want 1", failedNotLatest)
	}
	if latestStatus != "passed" || latestChained != 1 {
		t.Errorf("latest attempt = %q chained=%d, want the passed retry chained via retry_of: %+v", latestStatus, latestChained, chain)
	}
}

// TestSharedRunAppendChainsNewAttempts pins the demo's non-clean mode: one
// SHARED run (same ref) receiving a genuinely-new execution of a case
// chains it onto the case's previous latest via retry_of — the natural
// cross-batch chaining (prevLatest seeded from the DB), which is what an
// accumulating dir fed by repeated suite runs produces inside one run.
func TestSharedRunAppendChainsNewAttempts(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "shared", Files: files})
	if aerr != nil {
		t.Fatalf("first batch: %d %s", aerr.Status, aerr.Message)
	}
	if res1.Counts.Total != 2 || res1.Counts.Flaky != 1 {
		t.Fatalf("first batch counters = %+v, want total=2 flaky=1", res1.Counts)
	}

	// The suite runs again into the same dir: a NEW execution of checkout
	// (new uuid + new times = new bytes; the stale files re-upload identically).
	base, err := os.ReadFile(filepath.Join("testdata", "allure2", "01-checkout-failed-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	newAttempt := FileInput{
		Name: "03-checkout-failed-retry-0002-result.json",
		Content: []byte(strings.Replace(string(base),
			`"uuid": "9a0f6c3e-2222-4bbb-9002-000000000002"`,
			`"uuid": "ddddeeee-4444-4ddd-9004-000000000004"`, 1)),
	}
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "shared",
		Files: append(files, newAttempt)})
	if aerr != nil {
		t.Fatalf("second batch: %d %s", aerr.Status, aerr.Message)
	}

	// Identical stale files noop per (run, filename, hash); the NEW attempt
	// stores and chains onto the case's previous latest (the passed retry).
	if oc := outcomeForBatch(res2, newAttempt.Name); oc == nil || oc.Status != OutcomeStored {
		t.Errorf("new attempt outcome = %+v, want stored", oc)
	}
	for _, f := range files {
		if oc := outcomeForBatch(res2, f.Name); oc == nil || oc.Status != OutcomeNoop {
			t.Errorf("identical re-upload of %s in the shared run = %+v, want noop (per-run registry)", f.Name, oc)
		}
	}
	// Latest of the checkout case is now the NEW failed attempt, chained
	// via retry_of; the case turns non-flaky→failed and counters follow the
	// latest (failed=1), still deduplicated per case.
	var retryOf string
	var latestStatus string
	if err := s.db.Read.QueryRowContext(ctx, `
		SELECT r.retry_of, r.status FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE l.external_ref = 'shared' AND c.name = 'guest can check out' AND r.is_latest = 1`).
		Scan(&retryOf, &latestStatus); err != nil {
		t.Fatalf("select shared-run latest: %v", err)
	}
	if latestStatus != "failed" {
		t.Errorf("shared-run latest checkout status = %q, want failed (the new attempt)", latestStatus)
	}
	if retryOf == "" {
		t.Error("shared-run latest checkout attempt has no retry_of — the new execution must chain onto the case's previous latest")
	}
	if res2.Counts.Total != 2 || res2.Counts.Failed != 1 || res2.Counts.Passed != 1 {
		t.Errorf("shared-run counters = %+v, want total=2 failed=1 passed=1 (per-case latest)", res2.Counts)
	}
}

// outcomeForBatch finds one file's outcome in a batch response.
func outcomeForBatch(res *BatchResult, filename string) *FileOutcome {
	for i := range res.Files {
		if res.Files[i].Filename == filename {
			return &res.Files[i]
		}
	}
	return nil
}

// TestFlakyRowFlagMatchesCounter (add-review-hygiene N3): cnt_flaky and
// the row-level flaky flag are ONE contract — a case's latest attempt
// carries flaky=1 exactly when the case counted flaky. Before the fix
// the flag was a literal 0 at INSERT and never updated, so a run with
// cnt_flaky=1 had no flagged row anywhere (the results list, the report
// tree and RSQL flaky=true were all blind). Also pins the hide
// re-derive: hiding the attempt that made the case flaky clears the
// flag with the counter (recountTx owns both).
func TestFlakyRowFlagMatchesCounter(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "flaky-flag", Files: parityFiles(t)})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	if res.Counts.Flaky != 1 {
		t.Fatalf("setup: flaky counter = %d, want 1 (checkout failed→passed)", res.Counts.Flaky)
	}
	// THE contract: exactly one flagged row, and it is the flaky case's
	// LATEST attempt (the passed retry — de-duplicated view truth).
	type flaggedRow struct {
		status   string
		isLatest int
		caseName string
	}
	var got []flaggedRow
	rows, err := s.db.Read.QueryContext(ctx, `
		SELECT r.status, r.is_latest, c.name
		FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE l.external_ref = 'flaky-flag' AND r.flaky = 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var f flaggedRow
		if err := rows.Scan(&f.status, &f.isLatest, &f.caseName); err != nil {
			t.Fatal(err)
		}
		got = append(got, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("flagged rows = %+v, want exactly the one flaky case's latest (cnt_flaky=1 needs a visible row)", got)
	}
	if got[0].status != "passed" || got[0].isLatest != 1 || got[0].caseName != "guest can check out" {
		t.Fatalf("flagged row = %+v, want the checkout case's latest passed retry", got[0])
	}

	// Hide re-derive: hiding the failed first attempt leaves the case's
	// attempts agreeing (passed only) — counter AND flag must clear.
	var failedID string
	if err := s.db.Read.QueryRowContext(ctx, `
		SELECT r.id FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE l.external_ref = 'flaky-flag' AND r.status = 'failed'`).Scan(&failedID); err != nil {
		t.Fatal(err)
	}
	out, aerr := s.SetHidden(ctx, model.DefaultOrgID, HideResult, "p", failedID, true, false, "user:u1", "flaky infra")
	if aerr != nil {
		t.Fatalf("hide: %d %s", aerr.Status, aerr.Message)
	}
	if out.CountersNew == nil || out.CountersNew.Flaky != 0 {
		t.Fatalf("after hide: counters = %+v, want flaky=0 (attempts now agree)", out.CountersNew)
	}
	var still int
	if err := s.db.Read.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		WHERE l.external_ref = 'flaky-flag' AND r.flaky = 1`).Scan(&still); err != nil {
		t.Fatal(err)
	}
	if still != 0 {
		t.Fatalf("stale flaky flag on %d row(s) after the hide re-derive — flag and counter must move together", still)
	}
}
