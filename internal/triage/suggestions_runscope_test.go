package triage

// suggestions_runscope_test.go — the queue's run dimension (openspec
// fix-suggestions-surface): GET /triage/queue?testrun=<id> scopes the
// feed to the suggestions claiming failures IN that run. The owner's
// report: "I have a test run which fails, but no defects, is this
// possible?" — yes; the failures pend as suggestions until confirmed,
// and the run page needs the honest, run-scoped feed to show them.

import (
	"context"
	"testing"
)

// runScopeEnv: the knobs env (real matcher through the poll — the
// suggestions mint the way production mints them; seedResultProj for
// the multi-run seeding).
type runScopeEnv struct {
	*knobsEnv
}

func newRunScopeEnv(t *testing.T) *runScopeEnv {
	t.Helper()
	return &runScopeEnv{knobsEnv: newKnobsEnv(t)}
}

func TestListSuggestionsForRunScopesToFingerprints(t *testing.T) {
	e := newRunScopeEnv(t)
	ctx := context.Background()

	// Run r1: two failures of one shape (same fingerprint — one
	// suggestion, occurrences 2, runOccurrences 2) + one failure of a
	// second shape (its own suggestion).
	msgA := "RuntimeError: Get ticket information failed"
	traceA := "lib/client.py:12 in get\nlib/api.py:40 in call"
	e.seedResultProj(t, "p1", "r1", "res-a1", "case-a", "failed", msgA, traceA)
	e.seedResultProj(t, "p1", "r1", "res-a2", "case-b", "failed", msgA, traceA)
	e.seedResultProj(t, "p1", "r1", "res-b1", "case-c", "broken", "zeep Fault: StartStream timeout", "soap/pipeline.py:3 in start")
	// Run r2: one failure of shape A (the same suggestion claims it too
	// — the suggestion is project-wide; the run scope must still count
	// ONLY r1's failures) and a pass.
	e.seedResultProj(t, "p1", "r2", "res-a3", "case-a", "failed", msgA, traceA)
	e.seedResultProj(t, "p1", "r2", "res-p", "case-z", "passed", "", "")
	c := e.consumer
	c.initCursor(ctx)
	if err := c.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}

	rows, total, err := e.svc.ListSuggestionsForRun(ctx, "p1", "r1", "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSuggestionsForRun: %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("want 2 run-scoped suggestions (shape A + shape B), got total=%d rows=%d", total, len(rows))
	}
	byMsg := map[string]Suggestion{}
	for _, r := range rows {
		byMsg[r.SampleMessage] = r
	}
	a, ok := byMsg[msgA]
	if !ok {
		t.Fatalf("shape A's suggestion missing from the r1 feed: %+v", rows)
	}
	if a.RunOccurrences != 2 {
		t.Fatalf("shape A: runOccurrences want 2 (r1's two failures; r2's third stays out), got %d", a.RunOccurrences)
	}
	b, ok := byMsg["zeep Fault: StartStream timeout"]
	if !ok {
		t.Fatalf("shape B's suggestion missing from the r1 feed: %+v", rows)
	}
	if b.RunOccurrences != 1 {
		t.Fatalf("shape B: runOccurrences want 1, got %d", b.RunOccurrences)
	}
	if b.Occurrences < 1 {
		t.Fatalf("shape B: whole-history occurrences want >=1, got %d", b.Occurrences)
	}

	// r2: shape A's suggestion only (its own failure), runOccurrences 1.
	rows, total, err = e.svc.ListSuggestionsForRun(ctx, "p1", "r2", "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSuggestionsForRun r2: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].SampleMessage != msgA {
		t.Fatalf("r2 feed: want only shape A, got total=%d rows=%+v", total, rows)
	}
	if rows[0].RunOccurrences != 1 {
		t.Fatalf("r2 shape A: runOccurrences want 1, got %d", rows[0].RunOccurrences)
	}
}

func TestListSuggestionsForRunGreenRunAnswersEmpty(t *testing.T) {
	e := newRunScopeEnv(t)
	ctx := context.Background()
	e.seedResultProj(t, "p1", "rg", "res-g", "case-g", "passed", "", "")
	c := e.consumer
	c.initCursor(ctx)
	if err := c.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
	rows, total, err := e.svc.ListSuggestionsForRun(ctx, "p1", "rg", "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSuggestionsForRun: %v", err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("a green run answers the honest empty feed, got total=%d rows=%d", total, len(rows))
	}
}

func TestListSuggestionsForRunAttachedFailureCarriesNoSuggestion(t *testing.T) {
	e := newRunScopeEnv(t)
	ctx := context.Background()
	// Confirm the shape once (creates the defect), then the SAME shape
	// failing in a later run ATTACHES (tier 2) — no suggestion exists to
	// scope, and the run feed honestly shows none.
	msg := "AssertionError: patient count mismatch"
	trace := "tests/test_worklist.py:7 in test_count"
	e.seedResultProj(t, "p1", "r0", "res-0", "case-w", "failed", msg, trace)
	c := e.consumer
	c.initCursor(ctx)
	if err := c.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
	before, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 50, 0)
	if err != nil || len(before) != 1 {
		t.Fatalf("seed suggestion: rows=%d err=%v", len(before), err)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "tester", "p1", before[0].ID, "", "", ""); err != nil {
		t.Fatalf("ConfirmSuggestion: %v", err)
	}
	e.seedResultProj(t, "p1", "r9", "res-9", "case-w", "failed", msg, trace)
	c.initCursor(ctx)
	if err := c.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce 2: %v", err)
	}
	rows, total, err := e.svc.ListSuggestionsForRun(ctx, "p1", "r9", "open", "fingerprint", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSuggestionsForRun: %v", err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("an attached failure carries no suggestion row, got total=%d rows=%+v", total, rows)
	}
}

func TestListSuggestionsForRunScopeKindJoinsByCase(t *testing.T) {
	e := newRunScopeEnv(t)
	ctx := context.Background()
	e.seedResultProj(t, "p1", "rs", "res-s", "case-s", "failed", "infra down", "")
	c := e.consumer
	c.initCursor(ctx)
	if err := c.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
	// a scope suggestion for case-s (the human-links shape): in the run
	// iff the case carries a failed/broken result in it.
	now := nowMillis()
	// the scope suggestion's candidate defect (the FK needs the row;
	// the scope kind links a CASE to a defect, the human-judged shape)
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		 VALUES ('d1', 'p1', 'infra: backend down', 'known', 'env', 'tester', ?, ?)`), now, now); err != nil {
		t.Fatalf("seed defect: %v", err)
	}
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
			category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
			first_seen_at, last_seen_at, updated_at)
		 VALUES ('sg-scope-1', 'p1', 'scope', '', 'd1', 'case-s', 'res-s', 'product', 'open', 'failed', 'infra down', '', 1, 'res-s', ?, ?, ?)`),
		now, now, now); err != nil {
		t.Fatalf("seed scope suggestion: %v", err)
	}
	rows, total, err := e.svc.ListSuggestionsForRun(ctx, "p1", "rs", "open", "scope", "", 50, 0)
	if err != nil {
		t.Fatalf("ListSuggestionsForRun: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].ID != "sg-scope-1" {
		t.Fatalf("scope row: want the case's suggestion in the run feed, got total=%d rows=%+v", total, rows)
	}
	if rows[0].RunOccurrences != 1 {
		t.Fatalf("scope row runOccurrences: want 1, got %d", rows[0].RunOccurrences)
	}
}
