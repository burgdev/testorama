// Standing-filter visibility tests for the triage plane (openspec
// add-user-management slice 3): the defect and queue read builders AND
// the boundary - a defect is visible iff it ties to a run inside the
// caller's boundary (an occurrence in a visible run, or a linked case
// appearing in one); a queue entry iff its triggering result's run is.
// Invisible rows read as the honest 404; resolution failures refuse
// fail-closed.
package triage

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/query"
)

// seedVisRun seeds one finished run with a label.platform property, one
// case and one result (the triage plane's run tie).
func seedVisRun(t *testing.T, e *consumerEnv, project, id, platform string) string {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_passed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', 1000, 1000, 0, 1)`, id, project, "ref-"+id)
	if platform != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1000)`, "case-"+id, project, "sk-"+id, "fn-"+id, "n-"+id, id)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'failed', ?, ?, 1000)`, "res-"+id, id, project, "case-"+id, "n-"+id, "fn-"+id)
	return "res-" + id
}

// withStanding installs a one-predicate boundary on the service.
func withStanding(t *testing.T, svc *Service, pred string) {
	t.Helper()
	svc.Standing = func(ctx context.Context, project string) (*query.Visibility, error) {
		return query.NewVisibility([]query.StandingPredicate{{Source: "group:g", Predicate: pred}})
	}
}

func TestDefectVisibilityWhere(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	resIm910 := seedVisRun(t, e, "p1", "run-im910", "im910")
	seedVisRun(t, e, "p1", "run-elara", "elara")
	seedVisRun(t, e, "p1", "run-bare", "")
	withStanding(t, e.svc, "label.platform == im910")

	// d-occ: tied via an occurrence in the im910 run (visible).
	// d-link: tied via a case LINK to the elara run's case (invisible).
	// d-none: no ties at all (invisible under a boundary).
	seedDefect(t, e, "d-occ", "p1", "new")
	seedDefect(t, e, "d-link", "p1", "known")
	seedDefect(t, e, "d-none", "p1", "new")
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('d-occ', ?, 'p1', 'case-run-im910', 'run-im910', 1)`, resIm910)
	must(`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES ('d-link', 'case-run-elara', 1)`)

	defects, total, err := e.svc.ListDefects(ctx, "p1", "", "", "", "", "", 50, 0, "", nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(defects) != 1 || defects[0].ID != "d-occ" {
		t.Fatalf("visible defects: total=%d rows=%+v", total, defects)
	}
	// Detail: invisible = the honest 404 (same as missing).
	if _, _, _, _, _, err := e.svc.GetDefect(ctx, "p1", "d-link"); err == nil || !strings.Contains(err.Error(), "no such defect") {
		t.Fatalf("invisible defect detail: %v", err)
	}
	if _, _, _, _, _, err := e.svc.GetDefect(ctx, "p1", "d-occ"); err != nil {
		t.Fatalf("visible defect detail: %v", err)
	}
	// The case-filter read (case_id) intersects with the boundary.
	byCase, _, err := e.svc.ListDefects(ctx, "p1", "", "", "", "case-run-elara", "", 50, 0, "", nil)
	if err != nil || len(byCase) != 0 {
		t.Fatalf("case-filtered defects under boundary: %v %+v", err, byCase)
	}
}

func TestSuggestionVisibilityWhere(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	resIm910 := seedVisRun(t, e, "p1", "run-im910", "im910")
	resElara := seedVisRun(t, e, "p1", "run-elara", "elara")
	withStanding(t, e.svc, "label.platform == im910")

	must := func(id, caseID, resultID string) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
			 VALUES (?, 'p1', 'fingerprint', ?, ?, ?, 'product', 'open', 1, 1, 1, 1)`), id, "fp-"+id, caseID, resultID); err != nil {
			t.Fatal(err)
		}
	}
	must("s-visible", "case-run-im910", resIm910)
	must("s-invisible", "case-run-elara", resElara)

	suggs, total, err := e.svc.ListSuggestions(ctx, "p1", "", "", "", 50, 0)
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	if total != 1 || len(suggs) != 1 || suggs[0].ID != "s-visible" {
		t.Fatalf("visible queue: total=%d rows=%+v", total, suggs)
	}
	// Confirming an invisible suggestion: GetSuggestion 404s inside the
	// confirm flow - you cannot confirm what you cannot see.
	if _, err := e.svc.GetSuggestion(ctx, "p1", "s-invisible"); err == nil || !strings.Contains(err.Error(), "no such suggestion") {
		t.Fatalf("invisible suggestion: %v", err)
	}
	if _, err := e.svc.GetSuggestion(ctx, "p1", "s-visible"); err != nil {
		t.Fatalf("visible suggestion: %v", err)
	}
}

func TestTriageVisibilityFailClosed(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	seedDefect(t, e, "d1", "p1", "new")
	e.svc.Standing = func(ctx context.Context, project string) (*query.Visibility, error) {
		return nil, errors.New("store down")
	}
	if _, _, err := e.svc.ListDefects(ctx, "p1", "", "", "", "", "", 50, 0, "", nil); err == nil {
		t.Fatal("resolver error must refuse the read (fail-closed)")
	}
	// A boundary that parses but does not compile also refuses.
	e.svc.Standing = func(ctx context.Context, project string) (*query.Visibility, error) {
		return query.NewVisibility([]query.StandingPredicate{{Source: "user", Predicate: "lifecycle == bogus"}})
	}
	if _, _, err := e.svc.ListDefects(ctx, "p1", "", "", "", "", "", 50, 0, "", nil); err == nil {
		t.Fatal("invalid predicate must refuse the read (fail-closed)")
	}
	// No boundary resolver: unrestricted (hand-built default).
	e.svc.Standing = nil
	if _, total, err := e.svc.ListDefects(ctx, "p1", "", "", "", "", "", 50, 0, "", nil); err != nil || total != 1 {
		t.Fatalf("unrestricted: %v %d", err, total)
	}
}

// TestWritePlaneStandingBoundary is the run-3 regression
// (triage-write-plane-standing-boundary-bypass): every mutating triage
// surface - defect transition, pattern override, case links/scopes and
// mutes - honors the SAME standing-filter tie as the read plane. An
// out-of-boundary defect/case answers the honest 404 (byte-identical to
// the nonexistent answer: no existence oracle, no mutation, no row
// disclosure through the write's return value).
func TestWritePlaneStandingBoundary(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	resIm910 := seedVisRun(t, e, "p1", "run-im910", "im910")
	seedVisRun(t, e, "p1", "run-elara", "elara")
	withStanding(t, e.svc, "label.platform == im910")

	seedDefect(t, e, "d-out", "p1", "known")  // tied ONLY to the elara run (invisible)
	seedDefect(t, e, "d-vis", "p1", "known")  // tied to the im910 run (visible)
	seedDefect(t, e, "d-nope", "p1", "known") // does not exist? no - seeded; use a truly missing id for the control
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('d-out', (SELECT id FROM test_results WHERE case_id = 'case-run-elara' LIMIT 1), 'p1', 'case-run-elara', 'run-elara', 1)`)
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('d-vis', ?, 'p1', 'case-run-im910', 'run-im910', 1)`, resIm910)

	// The honest-404 control: what a MISSING defect answers.
	_, _, _, _, _, missErr := e.svc.GetDefect(ctx, "p1", "d-ghost")
	if missErr == nil || !strings.Contains(missErr.Error(), "no such defect") {
		t.Fatalf("missing-defect control: %v", missErr)
	}

	// Every write surface on the INVISIBLE defect refuses with the same
	// honest 404 - never a success that discloses or mutates the row.
	calls := map[string]func() error{
		"transition": func() error {
			_, err := e.svc.Transition(ctx, "u", "p1", "d-out", "fixed", "")
			return err
		},
		"pattern override": func() error {
			_, err := e.svc.SavePatternOverride(ctx, "u", "p1", "d-out", "^boom.*", "", "")
			return err
		},
		"pattern clear": func() error {
			_, err := e.svc.ClearPatternOverride(ctx, "u", "p1", "d-out", "")
			return err
		},
		"add link": func() error {
			return e.svc.AddLink(ctx, "u", "p1", "d-out", "case-run-im910")
		},
		"remove link": func() error {
			return e.svc.RemoveLink(ctx, "u", "p1", "d-out", "case-run-elara")
		},
		"add scope": func() error {
			return e.svc.AddScope(ctx, "u", "p1", "d-out", "label", "x=1")
		},
		"remove scope": func() error {
			return e.svc.RemoveScope(ctx, "u", "p1", "d-out", "sc-1")
		},
	}
	for name, call := range calls {
		err := call()
		if err == nil {
			t.Errorf("%s on the invisible defect SUCCEEDED - the write plane bypassed the boundary", name)
			continue
		}
		if got, want := err.Error(), missErr.Error(); !strings.Contains(got, "no such defect") || got != want && !strings.Contains(got, "d-out") {
			// The refusal must be the SAME shape as the missing-row 404
			// (id aside - never a distinct "invisible" error).
			t.Errorf("%s refusal = %q, want the honest no-such-defect 404 (control %q)", name, got, want)
		}
	}

	// Mutes: an out-of-boundary CASE answers the honest case 404; the
	// visible case still mutes.
	_, mErr := e.svc.CreateMute(ctx, "u", "p1", "silence", "", nil, []string{"case-run-elara"}, "")
	if mErr == nil || !strings.Contains(mErr.Error(), "no such case") {
		t.Fatalf("mute on out-of-boundary case = %v, want the honest case 404", mErr)
	}
	if _, mErr = e.svc.CreateMute(ctx, "u", "p1", "silence", "", nil, []string{"case-run-im910"}, ""); mErr != nil {
		t.Fatalf("mute on the visible case refused: %v", mErr)
	}

	// Within-boundary controls: the visible defect transitions and
	// overrides fine (no over-strong claim).
	if _, err := e.svc.Transition(ctx, "u", "p1", "d-vis", "fixed", ""); err != nil {
		t.Fatalf("visible transition refused: %v", err)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "u", "p1", "d-vis", "^ok.*", "", ""); err != nil {
		t.Fatalf("visible pattern override refused: %v", err)
	}

	// And the invisible defect's state really is untouched (the row read
	// bypasses the boundary deliberately: the DB is the oracle here).
	var state string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT state FROM defects WHERE id = 'd-out'`)).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "known" {
		t.Fatalf("invisible defect mutated through the write plane: state=%s", state)
	}
}
