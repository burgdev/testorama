// Verdict snapshot tests (openspec add-run-verdict-known-fails, task 1.5):
// every derivation branch, the snapshot law (defect state at the finish
// transition, never rewritten), the live resolved-since badge, and the
// idempotent re-finish. Defect rows are seeded directly (the triage
// package owns their writes; the verdict seam only READS them).
package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// mkResult builds one allure2 result file; distinct historyId = distinct
// case, same historyId = retry of the same case. Filenames MUST end in
// -result.json (the allure2 result suffix — anything else is stored raw).
func mkResult(name, historyID, status string) FileInput {
	return FileInput{Name: name + "-result.json", Content: []byte(fmt.Sprintf(
		`{"historyId":%q,"name":%q,"fullName":"Suite.%s","status":%q,"start":1000,"stop":1500}`,
		historyID, historyID, historyID, status))}
}

// seedDefect inserts one defect in the given state and links it to the
// run's fail #failIdx (ordered by seq): level 0 = case-level link
// (defect_links), level 1 = result-level occurrence
// (defect_occurrences). State "" defaults to open (new).
var seedSeq int

func seedDefect(t *testing.T, s *Service, project, testRunID, state string, level, failIdx int) string {
	t.Helper()
	if state == "" {
		state = "new"
	}
	seedSeq++
	defectID := fmt.Sprintf("defect-%d-%s-%d-%d", seedSeq, state, level, failIdx)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, ?, 'product', 'test', 1, 1, 0)`),
		defectID, project, defectID, state); err != nil {
		t.Fatalf("seed defect: %v", err)
	}
	if level == 0 { // case-level link (defect_links)
		var caseID string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT case_id FROM test_results WHERE testrun_id = ? AND is_latest = 1 AND status IN ('failed','broken')
			 ORDER BY seq LIMIT 1 OFFSET ?`), testRunID, failIdx).Scan(&caseID); err != nil {
			t.Fatalf("case for link: %v", err)
		}
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, 1)`), defectID, caseID); err != nil {
			t.Fatalf("seed link: %v", err)
		}
	} else { // result-level occurrence (defect_occurrences)
		var resultID, caseID string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT id, case_id FROM test_results WHERE testrun_id = ? AND is_latest = 1 AND status IN ('failed','broken')
			 ORDER BY seq LIMIT 1 OFFSET ?`), testRunID, failIdx).Scan(&resultID, &caseID); err != nil {
			t.Fatalf("result for occurrence: %v", err)
		}
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			 VALUES (?, ?, ?, ?, ?, 1)`), defectID, resultID, project, caseID, testRunID); err != nil {
			t.Fatalf("seed occurrence: %v", err)
		}
	}
	return defectID
}

// failCases returns the run's failing latest results (case ids), ordered
// by seq — index-aligned targets for seedDefect.
func failCaseCount(t *testing.T, s *Service, testRunID string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND is_latest = 1 AND status IN ('failed','broken')`),
		testRunID).Scan(&n); err != nil {
		t.Fatalf("count fails: %v", err)
	}
	return n
}

// storedRow reads the raw snapshot columns (coarse verdict + counters) —
// what MUST NOT change after the finish transition.
type storedRow struct {
	coarse         string
	known, newFail int64
}

func storedSnapshot(t *testing.T, s *Service, testRunID string) storedRow {
	t.Helper()
	var r storedRow
	var coarse *string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT verdict, cnt_known_fails, cnt_new_fails FROM testruns WHERE id = ?`), testRunID).
		Scan(&coarse, &r.known, &r.newFail); err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	if coarse != nil {
		r.coarse = *coarse
	}
	return r
}

func uploadLive(t *testing.T, s *Service, ref string, files ...FileInput) string {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: ref, Live: true, Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	return res.TestRunID
}

func finishRun(t *testing.T, s *Service, testRunID string) *TestRunView {
	t.Helper()
	v, aerr := s.FinishTestRun(context.Background(), model.DefaultOrgID, "proj", testRunID, "", nil)
	if aerr != nil {
		t.Fatalf("FinishTestRun: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	return v
}

// TestVerdictSnapshotBranches covers every derivation branch at the
// finish transition (task 1.5): passed / unstable (case-link and
// occurrence-link) / failed (unknown fail, or only-closed links) /
// broken-counts-as-fail / skipped-never-counts / empty run.
func TestVerdictSnapshotBranches(t *testing.T) {
	cases := []struct {
		name string
		// upload
		files []FileInput
		// defects to seed BEFORE finish: state ("" = open), link level
		// (0 = case link, 1 = occurrence), and the fail index to target
		defects []struct {
			state string
			level int
			fail  int
		}
		// expectations on the finished run
		wantVerdict string // presented (view)
		wantCoarse  string // stored column
		wantKnown   int64
		wantNew     int64
	}{
		{
			name:        "all passed",
			files:       []FileInput{mkResult("a", "case-a", "passed"), mkResult("b", "case-b", "passed")},
			wantVerdict: "passed", wantCoarse: "passed",
		},
		{
			name:  "all fails case-linked to open defects",
			files: []FileInput{mkResult("a", "case-a", "failed"), mkResult("b", "case-b", "failed")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"", 0, 0}, {"", 0, 1}},
			wantVerdict: "unstable", wantCoarse: "failed", wantKnown: 2,
		},
		{
			name:  "all fails occurrence-linked to open defects",
			files: []FileInput{mkResult("a", "case-a", "failed")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"known", 1, 0}},
			wantVerdict: "unstable", wantCoarse: "failed", wantKnown: 1,
		},
		{
			name:  "all known except one new",
			files: []FileInput{mkResult("a", "case-a", "failed"), mkResult("b", "case-b", "failed"), mkResult("c", "case-c", "failed")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"", 0, 0}, {"", 1, 1}},
			wantVerdict: "failed", wantCoarse: "failed", wantKnown: 2, wantNew: 1,
		},
		{
			name:  "broken with open link is known",
			files: []FileInput{mkResult("a", "case-a", "broken")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"", 0, 0}},
			wantVerdict: "unstable", wantCoarse: "broken", wantKnown: 1,
		},
		{
			name:        "broken without link fails",
			files:       []FileInput{mkResult("a", "case-a", "broken")},
			wantVerdict: "failed", wantCoarse: "broken", wantNew: 1,
		},
		{
			name:  "fail linked only to a fixed defect is unknown",
			files: []FileInput{mkResult("a", "case-a", "failed")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"fixed", 0, 0}},
			wantVerdict: "failed", wantCoarse: "failed", wantNew: 1,
		},
		{
			name:  "open and closed defects on one fail: open wins",
			files: []FileInput{mkResult("a", "case-a", "failed")},
			defects: []struct {
				state string
				level int
				fail  int
			}{{"fixed", 0, 0}, {"", 1, 0}},
			wantVerdict: "unstable", wantCoarse: "failed", wantKnown: 1,
		},
		{
			name:        "skipped never counts",
			files:       []FileInput{mkResult("a", "case-a", "skipped"), mkResult("b", "case-b", "passed")},
			wantVerdict: "passed", wantCoarse: "passed",
		},
		{
			name:  "empty run finished honestly",
			files: nil,
			// fix-honest-verdicts (audit C1): a finished run that uploaded
			// NOTHING presents no-results — never passed (a CI job that
			// produced no results must not read green). Coarse stays
			// skipped (the legacy zero-state column).
			wantVerdict: "no-results", wantCoarse: "skipped",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newBareService(t)
			var testRunID string
			if tc.files == nil {
				v, created, aerr := s.CreateTestRun(context.Background(), model.DefaultOrgID, "proj", "empty#1", "", nil, "", "")
				if aerr != nil || !created {
					t.Fatalf("CreateTestRun: %v %v", aerr, created)
				}
				testRunID = v.ID
			} else {
				testRunID = uploadLive(t, s, "verdict#"+tc.name, tc.files...)
			}
			maxFail := 0
			for _, d := range tc.defects {
				if d.fail+1 > maxFail {
					maxFail = d.fail + 1 // several defects may target ONE fail
				}
			}
			if n := failCaseCount(t, s, testRunID); n < maxFail {
				t.Fatalf("test setup: %d fails < %d distinct fails to link", n, maxFail)
			}
			for _, d := range tc.defects {
				seedDefect(t, s, "proj", testRunID, d.state, d.level, d.fail)
			}
			view := finishRun(t, s, testRunID)
			if view.Verdict != tc.wantVerdict {
				t.Errorf("presented verdict = %q, want %q", view.Verdict, tc.wantVerdict)
			}
			if view.Counts.KnownFails != tc.wantKnown || view.Counts.NewFails != tc.wantNew {
				t.Errorf("counters knownFails/newFails = %d/%d, want %d/%d",
					view.Counts.KnownFails, view.Counts.NewFails, tc.wantKnown, tc.wantNew)
			}
			row := storedSnapshot(t, s, testRunID)
			if row.coarse != tc.wantCoarse || row.known != tc.wantKnown || row.newFail != tc.wantNew {
				t.Errorf("stored snapshot = %q %d/%d, want %q %d/%d",
					row.coarse, row.known, row.newFail, tc.wantCoarse, tc.wantKnown, tc.wantNew)
			}
		})
	}
}

// TestVerdictSnapshotImmutableOnResolution pins the snapshot law: a
// defect closing AFTER the finish never rewrites the stored verdict or
// counters; the live badge (knownFailsResolvedSince) counts it instead.
// The idempotent re-finish must not recompute either.
func TestVerdictSnapshotImmutableOnResolution(t *testing.T) {
	s := newBareService(t)
	testRunID := uploadLive(t, s, "immutable#1",
		mkResult("a.json", "case-a", "failed"), mkResult("b.json", "case-b", "failed"))
	defectID := seedDefect(t, s, "proj", testRunID, "", 0, 0)
	// Second fail: another open defect, result-level.
	seedDefect(t, s, "proj", testRunID, "known", 1, 1)

	view := finishRun(t, s, testRunID)
	if view.Verdict != "unstable" || view.Counts.KnownFails != 2 || view.Counts.NewFails != 0 {
		t.Fatalf("finish snapshot = %q %d/%d, want unstable 2/0", view.Verdict, view.Counts.KnownFails, view.Counts.NewFails)
	}
	snap := storedSnapshot(t, s, testRunID)

	// Both defects resolve AFTER the finish (fixed_at > finished_at).
	res := finishRun(t, s, testRunID) // idempotent re-finish FIRST: no recompute
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE defects SET state='fixed', fixed_at = (SELECT finished_at FROM testruns WHERE id = ?) + 60000,
		 updated_at = (SELECT finished_at FROM testruns WHERE id = ?) + 60000 WHERE id = ?`),
		testRunID, testRunID, defectID); err != nil {
		t.Fatalf("resolve defect: %v", err)
	}

	after := storedSnapshot(t, s, testRunID)
	if after != snap {
		t.Errorf("stored snapshot rewrote after resolution: %+v -> %+v", snap, after)
	}
	if v2, aerr := s.FinishTestRun(context.Background(), model.DefaultOrgID, "proj", testRunID, "", nil); aerr != nil {
		t.Fatalf("re-finish: %v", aerr)
	} else if v2.Verdict != res.Verdict || v2.Counts.KnownFails != res.Counts.KnownFails {
		t.Errorf("re-finish recomputed the snapshot: %q %d -> %q %d", res.Verdict, res.Counts.KnownFails, v2.Verdict, v2.Counts.KnownFails)
	}

	var finishedAt int64
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT finished_at FROM testruns WHERE id = ?`), testRunID).Scan(&finishedAt); err != nil {
		t.Fatal(err)
	}
	// Live badge: one defect (case-level, defectID) resolved after the
	// snapshot; the occurrence-linked one is still open, so that fail
	// remains known and does not count.
	n, err := ResolvedSinceFails(context.Background(), s.db.Read, s.db.Rebind, "proj", testRunID, finishedAt)
	if err != nil {
		t.Fatalf("ResolvedSinceFails: %v", err)
	}
	if n != 1 {
		t.Errorf("knownFailsResolvedSince = %d, want 1", n)
	}
}

// TestKnownFailsResolvedSinceNotCountedWhenResolvedBeforeFinish: a defect
// closed before the finish never made the fail known at the snapshot and
// must not appear in the live badge either.
func TestKnownFailsResolvedSinceNotCountedWhenResolvedBeforeFinish(t *testing.T) {
	s := newBareService(t)
	testRunID := uploadLive(t, s, "before#1", mkResult("a.json", "case-a", "failed"))
	// Defect already fixed LONG before the run finishes.
	defectID := seedDefect(t, s, "proj", testRunID, "fixed", 0, 0)
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE defects SET fixed_at = 1, updated_at = 1 WHERE id = ?`), defectID); err != nil {
		t.Fatal(err)
	}
	finishRun(t, s, testRunID)
	var finishedAt int64
	_ = s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT finished_at FROM testruns WHERE id = ?`), testRunID).Scan(&finishedAt)
	n, err := ResolvedSinceFails(context.Background(), s.db.Read, s.db.Rebind, "proj", testRunID, finishedAt)
	if err != nil {
		t.Fatalf("ResolvedSinceFails: %v", err)
	}
	if n != 0 {
		t.Errorf("knownFailsResolvedSince = %d, want 0 (defect closed before the snapshot)", n)
	}
}

// TestVerdictFrozenOnStragglerBatch pins the snapshot law's straggler
// hole (review finding 1): only CLOSED runs reject batches, so a late
// batch can land on an already-FINISHED run — while a defect linked to
// a snapshot fail has since resolved. The batch must refresh only the
// PLAIN per-status counters (counts may grow); the stored verdict and
// the knownFails/newFails split stay frozen at their finish-time values
// — recomputing from current defect state would silently flip
// unstable → failed with no re-finish event.
func TestVerdictFrozenOnStragglerBatch(t *testing.T) {
	s := newBareService(t)
	ref := "straggler#1"
	testRunID := uploadLive(t, s, ref,
		mkResult("a.json", "case-a", "failed"), mkResult("b.json", "case-b", "failed"))
	defectA := seedDefect(t, s, "proj", testRunID, "", 0, 0)
	seedDefect(t, s, "proj", testRunID, "known", 1, 1)

	view := finishRun(t, s, testRunID)
	if view.Verdict != "unstable" || view.Counts.KnownFails != 2 || view.Counts.NewFails != 0 {
		t.Fatalf("finish snapshot = %q %d/%d, want unstable 2/0", view.Verdict, view.Counts.KnownFails, view.Counts.NewFails)
	}
	snap := storedSnapshot(t, s, testRunID)
	var finishedAt, failedBefore int64
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT finished_at, cnt_failed FROM testruns WHERE id = ?`), testRunID).
		Scan(&finishedAt, &failedBefore); err != nil {
		t.Fatal(err)
	}
	if failedBefore != 2 {
		t.Fatalf("setup: cnt_failed = %d, want 2", failedBefore)
	}

	// Defect A resolves AFTER the finish: at current defect state only one
	// fail would still be known — a naive recompute would flip the run to
	// failed 1/1. This is exactly what must NOT happen.
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE defects SET state='fixed', fixed_at = ?, updated_at = ? WHERE id = ?`),
		finishedAt+60000, finishedAt+60000, defectA); err != nil {
		t.Fatalf("resolve defect: %v", err)
	}

	// Straggler batch: same external_ref, run already finished — a third,
	// defect-less failing result. Accepted (not quarantined): only closed
	// runs reject; the plain counters grow, the snapshot stays frozen.
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: ref, Live: true,
		Files: []FileInput{mkResult("late.json", "case-late", "failed")},
	})
	if aerr != nil {
		t.Fatalf("straggler IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if res.TestRunID != testRunID {
		t.Fatalf("straggler created a new testRun %s", res.TestRunID)
	}

	// FROZEN: verdict + known/new split unchanged by the late batch.
	if after := storedSnapshot(t, s, testRunID); after != snap {
		t.Errorf("straggler rewrote the snapshot: %+v -> %+v", snap, after)
	}
	// Counts MAY grow as plain counts: cnt_failed now 3.
	var failedAfter, finishedAfter int64
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT cnt_failed, finished_at FROM testruns WHERE id = ?`), testRunID).
		Scan(&failedAfter, &finishedAfter); err != nil {
		t.Fatal(err)
	}
	if failedAfter != 3 {
		t.Errorf("plain cnt_failed = %d, want 3 (counts grow as plain counts)", failedAfter)
	}
	if finishedAfter != finishedAt {
		t.Errorf("straggler re-finished the run: finished_at %d -> %d", finishedAt, finishedAfter)
	}
	// No second testrun.finished event for the straggler batch.
	var finishedEvents int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE testrun_id = ? AND event_type = 'testrun.finished'`),
		testRunID).Scan(&finishedEvents); err != nil {
		t.Fatal(err)
	}
	if finishedEvents != 1 {
		t.Errorf("testrun.finished events = %d, want 1 (no silent re-finish)", finishedEvents)
	}
	// The presented view still reads the frozen snapshot: unstable.
	v, verr := s.loadTestRunView(context.Background(), testRunID)
	if verr != nil {
		t.Fatalf("loadTestRunView: %v", verr)
	}
	if v.Verdict != "unstable" {
		t.Errorf("presented verdict after straggler = %q, want unstable (frozen)", v.Verdict)
	}
}

// TestFinishEventPayloadShape pins the SSE testrun.finished payload:
// reason + presented verdict + the full counter set (knownFails/newFails
// included).
func TestFinishEventPayloadShape(t *testing.T) {
	counts := model.Counts{Passed: 1, Failed: 2, Total: 3, KnownFails: 2}
	payload := FinishEventPayload("implicit-batch", counts, nil)
	if payload["reason"] != "implicit-batch" {
		t.Errorf("reason = %v", payload["reason"])
	}
	if payload["verdict"] != "unstable" {
		t.Errorf("verdict = %v, want unstable", payload["verdict"])
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Counters struct {
			KnownFails int64 `json:"knownFails"`
			NewFails   int64 `json:"newFails"`
			Failed     int64 `json:"failed"`
			Total      int64 `json:"total"`
		} `json:"counters"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Counters.KnownFails != 2 || decoded.Counters.NewFails != 0 || decoded.Counters.Failed != 2 || decoded.Counters.Total != 3 {
		t.Errorf("payload counters = %+v, want knownFails=2 newFails=0 failed=2 total=3", decoded.Counters)
	}
}
