// Hiding & deletion tests (openspec add-deletion-hiding): Option A (a
// hidden result re-derives the parent run's stored counters through the
// verdict seam — the audited human-action exception to the snapshot
// law), run-hides touching nothing else, resurrection (a hidden case
// seen in a NEW ingest auto-unhides, actor=system), and the purge
// marker's column semantics. The visibility seam (query plane) and the
// GC ladder have their own files.
package ingest

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// hideEnv is one service with two finished runs, each two results over
// two cases; the audit hook records every entry.
type hideEnv struct {
	s        *Service
	project  string
	run1     string
	run2     string
	res1Fail string // run1's failed result
	caseID   string
	audits   []auditEntry
}

type auditEntry struct {
	actor, action, target string
	before, after         map[string]any
}

func newHideEnv(t *testing.T) *hideEnv {
	t.Helper()
	s := newBareService(t)
	e := &hideEnv{s: s, project: "hide-proj"}
	s.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
		b, _ := before.(map[string]any)
		a, _ := after.(map[string]any)
		e.audits = append(e.audits, auditEntry{actor, action, target, b, a})
	}
	for i, ref := range []string{"run-one", "run-two"} {
		res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
			Project: e.project, ExternalRef: ref, Files: []FileInput{
				mkResult("login", "hist-login", "passed"),
				mkResult("checkout", "hist-checkout", "failed"),
			}})
		if aerr != nil {
			t.Fatalf("ingest %s: %v", ref, aerr)
		}
		if i == 0 {
			e.run1 = res.TestRunID
		} else {
			e.run2 = res.TestRunID
		}
	}
	var err error
	ids, err := s.resultIDsForFiles(context.Background(), e.run1, []string{"checkout-result.json"})
	if err != nil {
		t.Fatalf("result id: %v", err)
	}
	e.res1Fail = ids["checkout-result.json"]
	if e.res1Fail == "" {
		t.Fatal("result id: checkout-result.json not found")
	}
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT case_id FROM test_results WHERE id = ?`), e.res1Fail).Scan(&e.caseID); err != nil {
		t.Fatalf("case id: %v", err)
	}
	return e
}

// runCounts loads one run's stored counters.
func (e *hideEnv) runCounts(t *testing.T, run string) model.Counts {
	t.Helper()
	var c model.Counts
	err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky
		 FROM testruns WHERE id = ?`), run).
		Scan(&c.Passed, &c.Failed, &c.Broken, &c.Skipped, &c.Unknown, &c.Total, &c.Flaky)
	if err != nil {
		t.Fatalf("run counts: %v", err)
	}
	return c
}

func TestHideResultReDerivesCounters(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	before := e.runCounts(t, e.run1)
	if before.Total != 2 || before.Failed != 1 || before.Passed != 1 {
		t.Fatalf("setup: unexpected counts %+v", before)
	}

	out, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideResult, e.project, e.res1Fail, true, false, "user:u1", "flaky infra")
	if aerr != nil {
		t.Fatalf("hide result: %v", aerr)
	}
	if !out.After.Hidden {
		t.Fatal("outcome should report hidden")
	}
	if out.CountersOld == nil || out.CountersNew == nil {
		t.Fatal("outcome should carry counters before/after")
	}
	if out.CountersNew.Total != 1 || out.CountersNew.Passed != 1 || out.CountersNew.Failed != 0 {
		t.Fatalf("re-derived counters wrong: %+v", out.CountersNew)
	}

	// The stored row re-derived (Option A: the ONE sanctioned rewrite).
	after := e.runCounts(t, e.run1)
	if after.Total != 1 || after.Passed != 1 || after.Failed != 0 {
		t.Fatalf("stored counters not re-derived: %+v", after)
	}

	// The audit row carries before-values INCLUDING the counters.
	if len(e.audits) != 1 {
		t.Fatalf("audit rows: %d", len(e.audits))
	}
	a := e.audits[0]
	if a.actor != "user:u1" || a.action != AuditHideResult || a.target != "result:"+e.res1Fail {
		t.Fatalf("audit meta wrong: %+v", a)
	}
	cb, ok := a.before["counters"].(map[string]any)
	if !ok || cb["total"] != int64(2) {
		t.Fatalf("audit before-counters missing: %v", a.before)
	}
	ca, ok := a.after["counters"].(map[string]any)
	if !ok || ca["total"] != int64(1) {
		t.Fatalf("audit after-counters missing: %v", a.after)
	}

	// OTHER runs' snapshots are untouched (the Option A boundary).
	if c := e.runCounts(t, e.run2); c.Total != 2 || c.Failed != 1 {
		t.Fatalf("run2 snapshot touched: %+v", c)
	}

	// Unhide re-derives back.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideResult, e.project, e.res1Fail, false, false, "user:u1", ""); aerr != nil {
		t.Fatalf("unhide: %v", aerr)
	}
	if c := e.runCounts(t, e.run1); c.Total != 2 || c.Failed != 1 {
		t.Fatalf("unhide did not re-derive: %+v", c)
	}
}

func TestHideRunTouchesNothingElse(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	c1Before := e.runCounts(t, e.run1)
	c2Before := e.runCounts(t, e.run2)

	out, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, false, "user:u1", "noise run")
	if aerr != nil {
		t.Fatalf("hide run: %v", aerr)
	}
	// The run's OWN stored counters stay frozen (Option A scopes the
	// rewrite to result-hides only).
	if c := e.runCounts(t, e.run1); c != c1Before {
		t.Fatalf("hidden run's counters rewritten: %+v vs %+v", c, c1Before)
	}
	if c := e.runCounts(t, e.run2); c != c2Before {
		t.Fatalf("other run touched: %+v", c)
	}
	// The hidden run's cases re-aggregated: the case's runs drop by 1
	// (the hidden run exits case statistics).
	var runs int64
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT runs FROM case_aggregates WHERE case_id = ?`), e.caseID).Scan(&runs); err != nil {
		t.Fatalf("aggregate read: %v", err)
	}
	if runs != 1 {
		t.Fatalf("case runs after hide: %d (want 1)", runs)
	}
	if !out.After.Hidden || out.CountersNew == nil || out.CountersNew.Total != 2 {
		t.Fatalf("outcome wrong: %+v %+v", out.After, out.CountersNew)
	}
}

func TestHideCaseResurrectsOnNewIngest(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideCase, e.project, e.caseID, true, false, "user:u1", "obsolete"); aerr != nil {
		t.Fatalf("hide case: %v", aerr)
	}
	n := len(e.audits)

	// A NEW ingest touching the same stable key resurrects the case.
	if _, aerr := e.s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: e.project, ExternalRef: "run-three", Files: []FileInput{
			mkResult("checkout", "hist-checkout", "passed"),
		}}); aerr != nil {
		t.Fatalf("ingest: %v", aerr)
	}
	var hidden int
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT hidden FROM test_cases WHERE id = ?`), e.caseID).Scan(&hidden); err != nil {
		t.Fatalf("case read: %v", err)
	}
	if hidden != 0 {
		t.Fatal("case not resurrected")
	}
	// Resurrection audited with actor=system.
	found := false
	for _, a := range e.audits[n:] {
		if a.action == AuditResurrectCase && a.actor == "system" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no resurrection audit: %+v", e.audits[n:])
	}
}

// TestHideLatestResultRethreadsLatestFlag (upload-dedup review finding
// 1): is_latest is a property of the case's VISIBLE chain, never of a
// hidden row. Hiding the latest attempt clears the flag on the hidden
// row and promotes the predecessor — the case stays counted, by its
// last visible attempt; unhiding restores the returned row when it is
// the newest. The repair collapse enforces the same law.
func TestHideLatestResultRethreadsLatestFlag(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	// One case, two attempts (same historyId, distinct files): failed
	// then passed — the passed twin is the case's latest attempt.
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: []FileInput{
			mkResult("checkout-attempt1", "hist-checkout", "failed"),
			mkResult("checkout-attempt2", "hist-checkout", "passed"),
			mkResult("login", "hist-login", "passed"),
		}})
	if aerr != nil {
		t.Fatalf("upload: %d %s", aerr.Status, aerr.Message)
	}
	run := res.TestRunID
	ids, err := s.resultIDsForFiles(ctx, run, []string{"checkout-attempt2-result.json"})
	if err != nil {
		t.Fatalf("latest id: %v", err)
	}
	latest := ids["checkout-attempt2-result.json"]
	if latest == "" {
		t.Fatal("latest id: checkout-attempt2-result.json not found")
	}
	counts := func() (passed, failed, flaky, total int64) {
		t.Helper()
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT cnt_passed, cnt_failed, cnt_flaky, cnt_total FROM testruns WHERE id = ?`), run).
			Scan(&passed, &failed, &flaky, &total); err != nil {
			t.Fatal(err)
		}
		return
	}
	if p, f, fl, tot := counts(); p != 2 || f != 0 || fl != 1 || tot != 2 {
		t.Fatalf("setup counters = passed %d failed %d flaky %d total %d, want 2/0/1/2", p, f, fl, tot)
	}

	if _, aerr := s.SetHidden(ctx, model.DefaultOrgID, HideResult, "p", latest, true, false, "user:u1", "wrong attempt"); aerr != nil {
		t.Fatalf("hide: %v", aerr)
	}
	// The hidden row never keeps the latest flag.
	var hiddenLatest int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT is_latest FROM test_results WHERE id = ?`), latest).Scan(&hiddenLatest); err != nil {
		t.Fatal(err)
	}
	if hiddenLatest != 0 {
		t.Fatal("hidden row kept is_latest = 1 (latest is a visible-chain property)")
	}
	// The predecessor is promoted: exactly one visible latest, and it is
	// the FAILED attempt — the case stays counted by its last visible
	// attempt (counters re-derived through the same seam).
	var promoted string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND case_id =
			(SELECT case_id FROM test_results WHERE id = ?) AND hidden = 0 AND is_latest = 1`),
		run, latest).Scan(&promoted); err != nil {
		t.Fatalf("visible latest after hide: %v", err)
	}
	if promoted == latest {
		t.Fatal("the hidden row itself is still the case's visible latest")
	}
	if p, f, fl, tot := counts(); p != 1 || f != 1 || fl != 0 || tot != 2 {
		t.Fatalf("counters after hide = passed %d failed %d flaky %d total %d, want 1/1/0/2", p, f, fl, tot)
	}

	// Unhide: the returned row is the newest again — latest restored,
	// counters back to the two-case shape.
	if _, aerr := s.SetHidden(ctx, model.DefaultOrgID, HideResult, "p", latest, false, false, "user:u1", ""); aerr != nil {
		t.Fatalf("unhide: %v", aerr)
	}
	var restored int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT is_latest FROM test_results WHERE id = ?`), latest).Scan(&restored); err != nil {
		t.Fatal(err)
	}
	if restored != 1 {
		t.Fatal("unhide did not restore the newest attempt's is_latest")
	}
	if p, f, fl, tot := counts(); p != 2 || f != 0 || fl != 1 || tot != 2 {
		t.Fatalf("counters after unhide = passed %d failed %d flaky %d total %d, want 2/0/1/2", p, f, fl, tot)
	}
}

func TestHiddenResultDoesNotResurrectOnReingest(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	// Hide the RESULT. Runs/results never resurrect: a re-ingest of
	// OTHER files under the same run leaves the hidden row untouched.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideResult, e.project, e.res1Fail, true, false, "user:u1", ""); aerr != nil {
		t.Fatalf("hide: %v", aerr)
	}
	if _, aerr := e.s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: e.project, ExternalRef: "run-one", Live: true, Files: []FileInput{
			mkResult("login2", "hist-login2", "passed"),
		}}); aerr != nil {
		t.Fatalf("re-ingest: %v", aerr)
	}
	var hidden int
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE id = ? AND hidden = 1`), e.res1Fail).Scan(&hidden); err != nil {
		t.Fatalf("count: %v", err)
	}
	if hidden != 1 {
		t.Fatal("hidden result resurrected by re-ingest")
	}

	// A CHANGED file supersedes its rows per the existing delete+insert
	// rules — the hidden row is REPLACED (deleted, never un-hidden), and
	// the replacement is a NEW visible fact. Deterministic ids can repeat
	// (the occurrence counter restarts when the supersede deletes the
	// prior rows), so the assertions key on the flag, not the id.
	if _, aerr := e.s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: e.project, ExternalRef: "run-one", Live: true, Files: []FileInput{
			mkResult("checkout", "hist-checkout", "passed"),
		}}); aerr != nil {
		t.Fatalf("superseding ingest: %v", aerr)
	}
	var stillHidden int
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND filename = 'checkout-result.json' AND hidden = 1`),
		e.run1).Scan(&stillHidden); err != nil {
		t.Fatal(err)
	}
	if stillHidden != 0 {
		t.Fatal("hidden row survived the replace path (or was un-hidden in place)")
	}
	var unhidden int
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND filename = 'checkout-result.json' AND hidden = 0`),
		e.run1).Scan(&unhidden); err != nil {
		t.Fatal(err)
	}
	if unhidden != 1 {
		t.Fatalf("replacement row missing: %d", unhidden)
	}
}

func TestSetHiddenProjectIsolationAndErrors(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	// Foreign project: a plain 404, never a cross-project write.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, "other-proj", e.run1, true, false, "user:u1", ""); aerr == nil || aerr.Status != 404 {
		t.Fatalf("foreign project: %+v", aerr)
	}
	// Unknown entity: 404.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, "l-nope", true, false, "user:u1", ""); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown run: %+v", aerr)
	}
	// Bad reason: 400.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, false, "user:u1", string(make([]byte, 3000))); aerr == nil || aerr.Status != 400 {
		t.Fatalf("long reason: %+v", aerr)
	}
}

// TestPurgeMarkerColumns pins the DELETE-alias semantics at the column
// level: hide+purge sets the intent columns; unhide clears everything.
func TestPurgeMarkerColumns(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, true, "user:u1", "junk"); aerr != nil {
		t.Fatalf("delete alias: %v", aerr)
	}
	var hidden, purge int
	var by string
	var at int64
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT hidden, hidden_by, hidden_at, purge FROM testruns WHERE id = ?`), e.run1).
		Scan(&hidden, &by, &at, &purge); err != nil {
		t.Fatalf("read: %v", err)
	}
	if hidden != 1 || purge != 1 || by != "user:u1" || at <= 0 {
		t.Fatalf("flag columns: %d %d %q %d", hidden, purge, by, at)
	}
	// Unhide clears the purge intent with the flag.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, false, false, "user:u1", ""); aerr != nil {
		t.Fatalf("unhide: %v", aerr)
	}
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT hidden, purge FROM testruns WHERE id = ?`), e.run1).Scan(&hidden, &purge); err != nil {
		t.Fatalf("read: %v", err)
	}
	if hidden != 0 || purge != 0 {
		t.Fatalf("unhide did not clear: %d %d", hidden, purge)
	}
}

// TestHideOutcomeJSON pins the wire shape (the web view renders it).
func TestHideOutcomeJSON(t *testing.T) {
	out := &HideOutcome{Target: HideResult, ID: "r1", ProjectID: "p", TestRunID: "l1",
		After: HiddenState{Hidden: true, HiddenBy: "user:u"}}
	b, err := json.Marshal(map[string]any{"data": out})
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"target":"result"`, `"id":"r1"`, `"testRunId":"l1"`, `"hidden":true`, `"hiddenBy":"user:u"`} {
		if !contains(s, want) {
			t.Fatalf("json missing %s: %s", want, s)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

// TestRehideKeepsGraceAnchor pins the review fix: re-hiding an already-
// hidden entity must NOT reset hidden_at — the purge grace window anchors
// at the FIRST hide (double-pressing delete must not buy a fresh window).
func TestRehideKeepsGraceAnchor(t *testing.T) {
	e := newHideEnv(t)
	ctx := context.Background()

	first, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, true, "user:u1", "first")
	if aerr != nil {
		t.Fatalf("hide: %v", aerr)
	}
	at1 := first.After.HiddenAt
	if at1 <= 0 {
		t.Fatal("no anchor recorded")
	}
	// A later re-hide (different actor/reason, same purge intent): the
	// anchor and the reported outcome keep the ORIGINAL hidden_at.
	second, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, true, "user:u2", "again")
	if aerr != nil {
		t.Fatalf("re-hide: %v", aerr)
	}
	if second.After.HiddenAt != at1 {
		t.Fatalf("grace anchor reset on re-hide: %d vs %d", second.After.HiddenAt, at1)
	}
	var at int64
	if err := e.s.db.Read.QueryRowContext(ctx, e.s.db.Rebind(
		`SELECT hidden_at FROM testruns WHERE id = ?`), e.run1).Scan(&at); err != nil || at != at1 {
		t.Fatalf("stored anchor changed: %d (want %d) err=%v", at, at1, err)
	}
	// Unhide clears the anchor; a FRESH hide then anchors at the new time.
	if _, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, false, false, "user:u2", ""); aerr != nil {
		t.Fatalf("unhide: %v", aerr)
	}
	third, aerr := e.s.SetHidden(ctx, model.DefaultOrgID, HideRun, e.project, e.run1, true, true, "user:u2", "fresh")
	if aerr != nil {
		t.Fatalf("fresh hide: %v", aerr)
	}
	if third.After.HiddenAt <= at1 {
		t.Fatalf("fresh hide did not re-anchor: %d <= %d", third.After.HiddenAt, at1)
	}
}
