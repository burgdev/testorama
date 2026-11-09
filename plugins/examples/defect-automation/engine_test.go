package main

// engine_test.go — the rules' unit contract (the proposal's law, tested
// literally): N CONSECUTIVE green runs resolve, any fail resets the
// counter, a human re-open exempts for the lifetime, flaky doesn't
// count by default, project scoping is structural, and every replay is
// idempotent. The API seam is a fake; the E2E (internal/server
// it_defectauto_test.go) runs the same law through the real server.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// fakeAPI records calls and serves canned data per project.
type fakeAPI struct {
	t *testing.T

	projects map[string]*fakeProject

	transitions []string // "project/defect:to"
	listedFor   []string // every ListOpenDefects project (scope proof)
	failCalls   int      // transitions asked to fail with a transport error
}

type fakeProject struct {
	results  map[string][]resultItem // run id → rows
	defects  map[string]*defectDetail
	issues   map[string][]issueLink
	terminal bool // next Transition returns a terminal 409
}

func newFakeAPI(t *testing.T) *fakeAPI {
	return &fakeAPI{t: t, projects: map[string]*fakeProject{}}
}

func (f *fakeAPI) proj(id string) *fakeProject {
	p := f.projects[id]
	if p == nil {
		p = &fakeProject{results: map[string][]resultItem{}, defects: map[string]*defectDetail{}}
		f.projects[id] = p
	}
	return p
}

func (f *fakeAPI) ListRunResults(_ context.Context, project, run string) ([]resultItem, error) {
	if p, ok := f.projects[project]; ok {
		if rows, ok := p.results[run]; ok {
			return rows, nil
		}
	}
	return nil, &apiError{Status: 404, Code: "not-found", Message: "no such run"}
}

func (f *fakeAPI) ListOpenDefects(_ context.Context, project string) ([]defectItem, error) {
	f.listedFor = append(f.listedFor, project)
	p := f.projects[project]
	if p == nil {
		return nil, nil
	}
	var out []defectItem
	for id, d := range p.defects {
		if isOpenState(d.State) {
			out = append(out, defectItem{ID: id, State: d.State})
		}
	}
	return out, nil
}

func (f *fakeAPI) GetDefect(_ context.Context, project, id string) (*defectDetail, error) {
	if p, ok := f.projects[project]; ok {
		if d, ok := p.defects[id]; ok {
			cp := *d
			return &cp, nil
		}
	}
	return nil, &apiError{Status: 404, Code: "not-found", Message: "no such defect"}
}

func (f *fakeAPI) ListIssues(_ context.Context, project, id string) ([]issueLink, error) {
	if p, ok := f.projects[project]; ok {
		return p.issues[id], nil
	}
	return nil, nil
}

func (f *fakeAPI) Transition(_ context.Context, project, id, to, note string) error {
	if f.failCalls > 0 {
		f.failCalls--
		return &apiError{Status: 500, Code: "internal", Message: "synthetic transport failure"}
	}
	if p := f.projects[project]; p != nil && p.terminal {
		return &apiError{Status: 409, Code: "conflict", Message: "transition not allowed (raced)"}
	}
	d := f.proj(project).defects[id]
	if d == nil {
		return &apiError{Status: 404, Code: "not-found", Message: "no such defect"}
	}
	d.State = to
	f.transitions = append(f.transitions, project+"/"+id+":"+to+" :: "+note)
	return nil
}

// --- harness -------------------------------------------------------------------

// rig wires an automation over a fake API + memory state.
type rig struct {
	a   *automation
	api *fakeAPI
}

func newRig(t *testing.T, vals map[string]string) *rig {
	t.Helper()
	cfg, err := parseSettings("test", mergeVals(map[string]string{
		"api_url": "http://api.test", "api_key": "tor_test",
		"auto_resolve_after_runs": "2",
	}, vals))
	if err != nil {
		t.Fatalf("parseSettings: %v", err)
	}
	api := newFakeAPI(t)
	store := &memStateStore{}
	st, _ := store.Load()
	return &rig{a: &automation{cfg: cfg, st: st, store: store, api: api}, api: api}
}

func mergeVals(base, over map[string]string) map[string]string {
	for k, v := range over {
		base[k] = v
	}
	return base
}

// deliver runs one event through processEvent and fails the test on a
// transport error.
func (r *rig) deliver(t *testing.T, ev eventMessage) ack {
	t.Helper()
	res, err := r.a.processEvent(context.Background(), ev)
	if err != nil {
		t.Fatalf("processEvent(%s %s): transport error: %v", ev.Type, ev.ID, err)
	}
	ack, ok := res.(ack)
	if !ok {
		t.Fatalf("processEvent returned %T, want ack", res)
	}
	return ack
}

// runFinished builds a testrun.finished event for one run whose cases
// carry the given statuses (flaky → passed retry disagreement).
func runFinished(project, run string, cases map[string]string) eventMessage {
	return runFinishedFlaky(project, run, cases, nil)
}

func runFinishedFlaky(project, run string, cases map[string]string, flaky map[string]bool) eventMessage {
	var rows []resultItem
	seq := int64(0)
	for caseID, status := range cases {
		seq++
		rows = append(rows, resultItem{ID: "r-" + run + "-" + caseID, CaseID: caseID, Status: status, Seq: seq})
		if flaky[caseID] {
			// A failed attempt BEFORE the passing one (seq earlier) —
			// retries disagreed → flaky.
			rows = append(rows, resultItem{ID: "r-" + run + "-" + caseID + "-0", CaseID: caseID, Status: statusFailed, Seq: seq - 1})
		}
	}
	return runFinishedRows(project, run, rows)
}

func runFinishedRows(project, run string, rows []resultItem) eventMessage {
	return eventMessage{ID: "ev-" + run, Type: "testrun.finished", Project: project,
		TestRun: run, OccurredAt: time.Now().UnixMilli(), Payload: map[string]any{"verdict": "passed"}}
}

// stateChanged builds a defect.state_changed event.
func stateChanged(project, defectID, from, to, actor string) eventMessage {
	return eventMessage{ID: fmt.Sprintf("ev-sc-%s-%s-%s-%s", project, defectID, from, to),
		Type: "defect.state_changed", Project: project, Actor: actor,
		Payload: map[string]any{"defectId": defectID, "from": from, "to": to}}
}

func defectUpdatedTracker(project, defectID, tracker, actor string) eventMessage {
	return eventMessage{ID: "ev-du-" + project + "-" + defectID, Type: "defect.updated",
		Project: project, Actor: actor,
		Payload: map[string]any{"defectId": defectID, "change": "tracker", "tracker": tracker}}
}

// seedDefect installs one open defect with explicit links. bornAt
// pins the creation timestamp for the evidence gate (zero = unguarded,
// the pre-gate behavior).
func (r *rig) seedDefect(project, id, state string, cases ...string) *defectDetail {
	d := &defectDetail{State: state, CaseIDs: cases, CreatedAt: 1}
	r.api.proj(project).defects[id] = d
	return d
}

// seedRun installs one run's raw result rows in the fake.
func (r *rig) seedRun(project, run string, rows ...resultItem) {
	r.api.proj(project).results[run] = rows
}

// deliveredCount counts transitions recorded on one defect.
func (r *rig) deliveredCount(defectPath string) int {
	n := 0
	for _, tr := range r.api.transitions {
		if strings.HasPrefix(tr, defectPath+":") {
			n++
		}
	}
	return n
}

// --- rule 1: N consecutive green runs ------------------------------------------

func TestConsecutiveGreenRunsResolveAtN(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "3"})
	r.seedDefect("p1", "d1", "known", "caseA")
	for i := 1; i <= 2; i++ {
		run := fmt.Sprintf("run%d", i)
		r.api.projects["p1"].results[run] = []resultItem{{ID: "x" + run, CaseID: "caseA", Status: statusPassed, Seq: 1}}
		ackRes := r.deliver(t, runFinished("p1", run, map[string]string{"caseA": statusPassed}))
		if !ackRes.Accepted {
			t.Fatalf("run%d refused: %s", i, ackRes.Detail)
		}
	}
	if got := r.api.projects["p1"].defects["d1"].State; got != "known" {
		t.Fatalf("after 2 greens state = %s, want known (N=3)", got)
	}
	// Third green run resolves.
	r.api.projects["p1"].results["run3"] = []resultItem{{ID: "x3", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	ackRes := r.deliver(t, runFinished("p1", "run3", map[string]string{"caseA": statusPassed}))
	if !ackRes.Accepted || !strings.Contains(ackRes.Detail, "resolved d1") {
		t.Fatalf("third green: %+v", ackRes)
	}
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("state = %s, want fixed", got)
	}
	// The note carries the rule + the evidence runs.
	if len(r.api.transitions) != 1 {
		t.Fatalf("transitions = %v", r.api.transitions)
	}
	note := r.api.transitions[0]
	for _, want := range []string{"auto-resolved by testorama.defect-automation", "3 consecutive", "run1, run2, run3"} {
		if !strings.Contains(note, want) {
			t.Errorf("note missing %q: %s", want, note)
		}
	}
}

func TestAnyFailResetsTheCounter(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "2"})
	r.seedDefect("p1", "d1", "known", "caseA")
	green := func(run string) {
		r.api.projects["p1"].results[run] = []resultItem{{ID: "g" + run, CaseID: "caseA", Status: statusPassed, Seq: 1}}
		r.deliver(t, runFinished("p1", run, map[string]string{"caseA": statusPassed}))
	}
	fail := func(run string, status string) {
		r.api.projects["p1"].results[run] = []resultItem{{ID: "f" + run, CaseID: "caseA", Status: status, Seq: 1}}
		r.deliver(t, runFinished("p1", run, map[string]string{"caseA": status}))
	}
	green("run1")
	fail("run2", statusFailed) // reset
	green("run3")
	if got := r.api.projects["p1"].defects["d1"].State; got != "known" {
		t.Fatalf("premature resolve after reset: %s", got)
	}
	green("run4")
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("state = %s after 2 consecutive post-fail greens, want fixed", got)
	}
	// Evidence runs are the post-fail ones only.
	note := r.api.transitions[len(r.api.transitions)-1]
	if !strings.Contains(note, "run3, run4") || strings.Contains(note, "run1") {
		t.Errorf("evidence should be run3, run4 only: %s", note)
	}
	// broken resets too; unknown resets too (any fail).
	r.seedDefect("p1", "d2", "known", "caseB")
	for i, status := range []string{statusBroken, statusUnknown} {
		run := fmt.Sprintf("r2-%d", i)
		r.api.projects["p1"].results[run] = []resultItem{{ID: "u" + run, CaseID: "caseB", Status: status, Seq: 1}}
		r.deliver(t, runFinished("p1", run, map[string]string{"caseB": status}))
	}
	if tr := r.a.st.Defects[defectKey("p1", "d2")]; tr.Streak != 0 {
		t.Errorf("broken/unknown did not keep the streak at zero: %d", tr.Streak)
	}
}

func TestFlakyPassDoesNotCountByDefault(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	r.seedDefect("p1", "d1", "known", "caseA")
	// Flaky pass: failed attempt then passing latest.
	r.api.projects["p1"].results["run1"] = []resultItem{
		{ID: "a1", CaseID: "caseA", Status: statusFailed, Seq: 1},
		{ID: "a2", CaseID: "caseA", Status: statusPassed, Seq: 2},
	}
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	if got := r.api.projects["p1"].defects["d1"].State; got != "known" {
		t.Fatalf("flaky pass resolved the defect (default must not count): %s", got)
	}
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr.Streak != 0 {
		t.Fatalf("flaky counted: streak = %d, want 0", tr.Streak)
	}
	// But it does not RESET either — it is ambiguity, not failure: a
	// later clean green at N=1 resolves.
	r.api.projects["p1"].results["run2"] = []resultItem{{ID: "b1", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, runFinished("p1", "run2", map[string]string{"caseA": statusPassed}))
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("clean green after flaky did not resolve: %s", got)
	}
}

func TestFlakyCountsAsPassWhenConfigured(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1", "flaky_counts_as_pass": "true"})
	r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].results["run1"] = []resultItem{
		{ID: "a1", CaseID: "caseA", Status: statusFailed, Seq: 1},
		{ID: "a2", CaseID: "caseA", Status: statusPassed, Seq: 2},
	}
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("flaky_counts_as_pass did not resolve: %s", got)
	}
	if note := r.api.transitions[0]; !strings.Contains(note, "[flaky passes counted]") {
		t.Errorf("note should disclose the flaky rule: %s", note)
	}
}

func TestPartialCoverageIsNotEvidence(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	r.seedDefect("p1", "d1", "known", "caseA", "caseB")
	// Only caseA exercised (green): not full evidence.
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	if got := r.api.projects["p1"].defects["d1"].State; got != "known" {
		t.Fatalf("partial coverage resolved: %s", got)
	}
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr.Streak != 0 {
		t.Fatalf("partial coverage counted: %d", tr.Streak)
	}
	// A skipped linked case is equally not evidence.
	r.api.projects["p1"].results["run2"] = []resultItem{
		{ID: "a2", CaseID: "caseA", Status: statusPassed, Seq: 1},
		{ID: "b2", CaseID: "caseB", Status: statusSkipped, Seq: 2},
	}
	r.deliver(t, runFinished("p1", "run2", map[string]string{"caseA": statusPassed, "caseB": statusSkipped}))
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr.Streak != 0 {
		t.Fatalf("skipped linked case counted: %d", tr.Streak)
	}
}

func TestNewDefectResolvesThroughTheAcknowledgeHop(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	r.seedDefect("p1", "d1", "new", "caseA")
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("state = %s, want fixed (via the two hops)", got)
	}
	if len(r.api.transitions) != 2 {
		t.Fatalf("transitions = %v, want the new→known→fixed pair", r.api.transitions)
	}
	if !strings.Contains(r.api.transitions[0], ":known") || !strings.Contains(r.api.transitions[1], ":fixed") {
		t.Fatalf("hop order wrong: %v", r.api.transitions)
	}
	if !strings.Contains(r.api.transitions[0], "en route to auto-resolve") {
		t.Errorf("acknowledge hop note should name the reason: %s", r.api.transitions[0])
	}
}

func TestRunsPredatingTheDefectNeverCount(t *testing.T) {
	// A defect filed between a run's finish and the router's pass must
	// not resolve on history it never observed (the E2E caught this:
	// deferred delivery hands old events to young defects).
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	d.CreatedAt = 2_000
	r.seedRun("p1", "run-old", resultItem{ID: "o", CaseID: "caseA", Status: statusPassed, Seq: 1})
	ev := eventMessage{ID: "ev-old", Type: "testrun.finished", Project: "p1", TestRun: "run-old",
		OccurredAt: 1_000, Payload: map[string]any{}} // finished BEFORE the defect existed
	ackRes := r.deliver(t, ev)
	if !ackRes.Accepted || d.State != "known" {
		t.Fatalf("pre-creation run resolved the defect: %s %+v", d.State, ackRes)
	}
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr != nil && tr.Streak != 0 {
		t.Fatalf("pre-creation run counted: %d", tr.Streak)
	}
	// A run after creation counts normally.
	r.seedRun("p1", "run-new", resultItem{ID: "n", CaseID: "caseA", Status: statusPassed, Seq: 1})
	r.deliver(t, eventMessage{ID: "ev-new", Type: "testrun.finished", Project: "p1", TestRun: "run-new",
		OccurredAt: 3_000, Payload: map[string]any{}})
	if d.State != "fixed" {
		t.Fatalf("post-creation green did not resolve: %s", d.State)
	}
}

// --- the same-millisecond boundary (owner decision: <=) -------------------------

// finishedAt builds a testrun.finished with an explicit occurrence ms
// (the boundary tests must NOT depend on wall-clock ms luck).
func finishedAt(evID, run string, at int64) eventMessage {
	return eventMessage{ID: evID, Type: "testrun.finished", Project: "p1", TestRun: run,
		OccurredAt: at, Payload: map[string]any{"verdict": "passed"}}
}

// TestSameMillisecondRunIsNotEvidence: the boundary is <= — a green run
// finishing in the SAME ms the defect was created is ambiguous evidence
// and is under-counted (a false resolve costs more than a delayed one;
// see engine.go's gate comment). One ms later it counts. The resolve
// fires exactly once, and a replay of the resolving event (fresh event
// id — worst case, a dedupe-ring miss) never double-fires.
func TestSameMillisecondRunIsNotEvidence(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	d.CreatedAt = 1_000

	// Same-ms green: NOT evidence.
	r.seedRun("p1", "run-same", resultItem{ID: "s", CaseID: "caseA", Status: statusPassed, Seq: 1})
	ackRes := r.deliver(t, finishedAt("ev-same", "run-same", 1_000))
	if !ackRes.Accepted || d.State != "known" {
		t.Fatalf("same-ms green resolved the defect: %s %+v", d.State, ackRes)
	}
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr != nil && tr.Streak != 0 {
		t.Fatalf("same-ms green counted: streak %d", tr.Streak)
	}

	// +1ms green IS evidence (the boundary is exactly <=, not <).
	r.seedRun("p1", "run-after", resultItem{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1})
	ackRes = r.deliver(t, finishedAt("ev-after", "run-after", 1_001))
	if d.State != "fixed" || !strings.Contains(ackRes.Detail, "resolved d1") {
		t.Fatalf("distinct-ms green did not resolve: %s %+v", d.State, ackRes)
	}
	// No double-fire: exactly one resolve transition for this defect.
	if n := r.deliveredCount("p1/d1"); n != 1 {
		t.Fatalf("transitions = %d, want exactly the one resolve", n)
	}
	// Replay of the resolving event under a FRESH id: the defect is
	// closed, hence not in the open list, hence a no-op — zero further
	// transitions, state untouched.
	ackRes = r.deliver(t, finishedAt("ev-after-replay", "run-after", 1_001))
	if !ackRes.Accepted {
		t.Fatalf("replay refused: %+v", ackRes)
	}
	if n := r.deliveredCount("p1/d1"); n != 1 {
		t.Fatalf("replay double-fired: transitions = %d", n)
	}
	if d.State != "fixed" {
		t.Fatalf("replay moved the resolved defect: %s", d.State)
	}
}

// TestSameMillisecondLateGreenMidStreakNotCounted: the E2E-observed flip
// (a defect created in the very ms run-1 finished resolving on
// [run1,run2] instead of [run2,run3]), unit-pinned: a late-delivered
// same-ms green never joins a warm streak, and the evidence note names
// exactly the runs that counted.
func TestSameMillisecondLateGreenMidStreakNotCounted(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "2"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	d.CreatedAt = 1_000
	green := func(evID, run string, at int64) ack {
		r.seedRun("p1", run, resultItem{ID: evID, CaseID: "caseA", Status: statusPassed, Seq: 1})
		return r.deliver(t, finishedAt(evID, run, at))
	}

	if a := green("ev-g1", "run-g1", 1_005); strings.Contains(a.Detail, "resolved") {
		t.Fatalf("streak=1 resolved under N=2: %+v", a)
	}
	// Late delivery of a green that finished in the defect's birth ms:
	// skipped — streak stays 1, no resolve.
	green("ev-same", "run-same", 1_000)
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr == nil || tr.Streak != 1 {
		t.Fatalf("late same-ms green joined the streak: %+v", tr)
	}
	if d.State != "known" {
		t.Fatalf("same-ms green resolved mid-streak: %s", d.State)
	}
	// The second distinct-ms green reaches N=2 on exactly [g1, g2].
	a := green("ev-g2", "run-g2", 1_006)
	if d.State != "fixed" || !strings.Contains(a.Detail, "resolved d1") {
		t.Fatalf("second distinct-ms green did not resolve: %s %+v", d.State, a)
	}
	if n := r.deliveredCount("p1/d1"); n != 1 {
		t.Fatalf("transitions = %d, want exactly one resolve", n)
	}
	// The evidence note backs the resolve with exactly the two
	// distinct-ms runs — run-same never entered the evidence.
	note := r.api.transitions[0]
	if strings.Contains(note, "run-same") || !strings.Contains(note, "run-g1") || !strings.Contains(note, "run-g2") {
		t.Fatalf("evidence runs wrong: %s", note)
	}
}

// TestSameMillisecondFailDoesNotResetLateDeliveredStreak: the whole
// same-ms boundary is skipped, fails included — deliberately. At
// creation the streak is necessarily zero (nothing to reset), and a
// same-ms fail arriving late mid-streak sits temporally AT the defect's
// origin, BEFORE the greens that warmed the streak, so skipping it
// keeps the streak temporally honest. A distinct-ms fail still resets
// hard.
func TestSameMillisecondFailDoesNotResetLateDeliveredStreak(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "2"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	d.CreatedAt = 1_000
	deliver := func(evID, run string, at int64, status string) ack {
		r.seedRun("p1", run, resultItem{ID: evID, CaseID: "caseA", Status: status, Seq: 1})
		return r.deliver(t, finishedAt(evID, run, at))
	}

	deliver("ev-g1", "run-g1", 1_005, statusPassed) // streak 1
	// Same-ms fail, delivered LATE: skipped — no reset, no count.
	ackRes := deliver("ev-f0", "run-f0", 1_000, statusFailed)
	if !ackRes.Accepted {
		t.Fatalf("same-ms fail refused: %+v", ackRes)
	}
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr == nil || tr.Streak != 1 {
		t.Fatalf("same-ms fail changed the streak: %+v, want streak 1 (skipped)", tr)
	}
	// Distinct-ms fail: THE LAW — any fail resets.
	deliver("ev-f1", "run-f1", 1_006, statusFailed)
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr == nil || tr.Streak != 0 {
		t.Fatalf("distinct-ms fail did not reset: %+v", tr)
	}
	if d.State != "known" {
		t.Fatalf("fail path resolved the defect: %s", d.State)
	}
}

// --- the reopen exemption (the law) ----------------------------------------------

func TestHumanReopenExemptsForCurrentLifetime(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")

	green := func(run string) {
		r.api.projects["p1"].results[run] = []resultItem{{ID: "g" + run, CaseID: "caseA", Status: statusPassed, Seq: 1}}
		r.deliver(t, runFinished("p1", run, map[string]string{"caseA": statusPassed}))
	}

	green("run1")
	if d.State != "fixed" {
		t.Fatalf("first green should resolve: %s", d.State)
	}

	// A HUMAN reopens: fixed → known, actor user:7.
	d.State = "known"
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "user:7"))

	// Greens pile up but never resolve the exempt defect.
	for i := 2; i <= 5; i++ {
		run := fmt.Sprintf("run%d", i)
		r.api.projects["p1"].results[run] = []resultItem{{ID: "g" + run, CaseID: "caseA", Status: statusPassed, Seq: 1}}
		ackRes := r.deliver(t, runFinished("p1", run, map[string]string{"caseA": statusPassed}))
		if strings.Contains(ackRes.Detail, "resolved") {
			t.Fatalf("exempt defect resolved at run%d: %+v", i, ackRes)
		}
		if d.State != "known" {
			t.Fatalf("exempt defect left known at run%d: %s", i, d.State)
		}
	}

	// A human closes it again (known→fixed): the lifetime — and the
	// exemption — end there.
	d.State = "fixed"
	r.deliver(t, stateChanged("p1", "d1", "known", "fixed", "user:7"))
	if _, still := r.a.st.Defects[defectKey("p1", "d1")]; still {
		t.Fatal("closed lifetime should drop the tracker entry")
	}

	// The system's recurrence re-open (actor system) starts a FRESH,
	// non-exempt lifetime: greens resolve again.
	d.State = "known"
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "system"))
	green("run6")
	if d.State != "fixed" {
		t.Fatalf("system re-open should not keep the exemption: %s", d.State)
	}
}

func TestSystemReopenDoesNotExempt(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	green := func(run string) {
		r.api.projects["p1"].results[run] = []resultItem{{ID: "g" + run, CaseID: "caseA", Status: statusPassed, Seq: 1}}
		r.deliver(t, runFinished("p1", run, map[string]string{"caseA": statusPassed}))
	}
	green("run1")
	d.State = "known"
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "system"))
	green("run2")
	if d.State != "fixed" {
		t.Fatalf("system re-open then green should re-resolve: %s", d.State)
	}
}

func TestTrackerActorReopenExemptsToo(t *testing.T) {
	// A tracker re-open (someone reopened the MR/issue) is human-in-origin.
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "g1", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	d.State = "known"
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "tracker:github"))
	r.api.projects["p1"].results["run2"] = []resultItem{{ID: "g2", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, runFinished("p1", "run2", map[string]string{"caseA": statusPassed}))
	if d.State != "known" {
		t.Fatalf("tracker re-open must exempt (a person moved the issue): %s", d.State)
	}
}

func TestKeyActorReopenExemptsByClass(t *testing.T) {
	// A key actor — including the plugin's own dedicated key (audit rows
	// land as key:<id>) — is a human by class: person-operated credentials
	// exempt on re-open, completing the user:7 / system / tracker:github
	// table. (The engine itself can never reopen anything: its only
	// to:known hop departs from new, and isReopen requires fixed/verified.)
	if !humanActor("key:3") {
		t.Fatal("humanActor(key:3) = false: key actors are exempt-by-class")
	}
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	r.seedRun("p1", "run1", resultItem{ID: "g1", CaseID: "caseA", Status: statusPassed, Seq: 1})
	r.deliver(t, runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	d.State = "known"
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "key:3"))
	r.seedRun("p1", "run2", resultItem{ID: "g2", CaseID: "caseA", Status: statusPassed, Seq: 1})
	ackRes := r.deliver(t, runFinished("p1", "run2", map[string]string{"caseA": statusPassed}))
	if d.State != "known" || strings.Contains(ackRes.Detail, "resolved") {
		t.Fatalf("key re-open must exempt (a person's credential): %s %+v", d.State, ackRes)
	}
}

// --- scoping (the adversarial law) --------------------------------------------------

func TestRunsInAnotherProjectNeverTouchForeignDefects(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	// The defect lives in project A, linked to a case whose STABLE KEY
	// also exists in project B (case ids are project-scoped hashes; the
	// collision the law guards against is any future engine that keys
	// by case id alone).
	r.seedDefect("projA", "dA", "known", "caseA-projA")
	for i := 1; i <= 3; i++ {
		run := fmt.Sprintf("runB%d", i)
		r.seedRun("projB", run, resultItem{ID: "b" + run, CaseID: "caseA-projB", Status: statusPassed, Seq: 1})
		r.deliver(t, runFinished("projB", run, map[string]string{"caseA-projB": statusPassed}))
	}
	if got := r.api.projects["projA"].defects["dA"].State; got != "known" {
		t.Fatalf("projB greens resolved projA's defect: %s", got)
	}
	// Scope proof: every ListOpenDefects call named the event's project.
	for _, p := range r.api.listedFor {
		if p != "projB" {
			t.Fatalf("engine consulted project %q while evaluating a projB event", p)
		}
	}

	// And the per-project switch: projB disabled, its own defects stay.
	r2 := newRig(t, map[string]string{
		"auto_resolve_after_runs": "1",
		"project.projB.enabled":   "false",
	})
	r2.seedDefect("projB", "dB", "known", "caseX")
	r2.seedRun("projB", "run1", resultItem{ID: "c1", CaseID: "caseX", Status: statusPassed, Seq: 1})
	ackRes := r2.deliver(t, runFinished("projB", "run1", map[string]string{"caseX": statusPassed}))
	if !strings.Contains(ackRes.Detail, "off for project") {
		t.Fatalf("per-project kill switch ignored: %+v", ackRes)
	}
	if got := r2.api.projects["projB"].defects["dB"].State; got != "known" {
		t.Fatalf("disabled project still resolved: %s", got)
	}
}

// --- replay + crash-window idempotency ----------------------------------------------

func TestDuplicateDeliveryNeverCountsTwice(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "2"})
	r.seedDefect("p1", "d1", "known", "caseA")
	ev := runFinished("p1", "run1", map[string]string{"caseA": statusPassed})
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	r.deliver(t, ev)
	r.deliver(t, ev) // replay: same event id
	r.deliver(t, ev) // and again
	if tr := r.a.st.Defects[defectKey("p1", "d1")]; tr.Streak != 1 {
		t.Fatalf("streak = %d after replays, want 1", tr.Streak)
	}
}

func TestCrashWindowRedeliveryIsIdempotent(t *testing.T) {
	// The state write failed after the transitions ran (the crash
	// window): the redelivery must not double-count the run nor
	// double-resolve (the defect is closed; the open list no longer
	// carries it).
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1}}
	ev := runFinished("p1", "run1", map[string]string{"caseA": statusPassed})

	// First delivery: the TRANSITION succeeds but the persist fails —
	// simulate by breaking the store after wiring (the store Save error
	// path turns the delivery into a transport error).
	r.a.store = &memStateStore{err: errors.New("disk full")}
	if _, err := r.a.processEvent(context.Background(), ev); err == nil {
		t.Fatal("persist failure should surface as transport error")
	}
	// The defect was resolved in the API world.
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("transition should have applied: %s", got)
	}
	// Recovery: store works again; the router redelivers.
	store := &memStateStore{}
	st, _ := store.Load()
	r.a.store = store
	r.a.st = st
	r.deliver(t, ev)
	if got := r.api.projects["p1"].defects["d1"].State; got != "fixed" {
		t.Fatalf("redelivery broke the defect: %s", got)
	}
	if n := r.deliveredCount("p1/d1"); n != 1 {
		t.Fatalf("transitions = %d, want exactly 1 across the crash window", n)
	}
}

// --- rule 2: issue-closed -----------------------------------------------------------

func TestIssueClosedResolvesWithEvidenceNote(t *testing.T) {
	r := newRig(t, map[string]string{
		"auto_resolve_after_runs": "0",
		"resolve_on_issue_closed": "true",
	})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].issues = map[string][]issueLink{
		"d1": {{Tracker: "github", IssueKey: "42", State: "closed"}},
	}
	ackRes := r.deliver(t, defectUpdatedTracker("p1", "d1", "github", "tracker:github"))
	if !strings.Contains(ackRes.Detail, "resolved d1") {
		t.Fatalf("issue-closed did not resolve: %+v", ackRes)
	}
	if d.State != "fixed" {
		t.Fatalf("state = %s, want fixed", d.State)
	}
	if note := r.api.transitions[0]; !strings.Contains(note, "issue 42 on github closed") ||
		!strings.Contains(note, "actor tracker:github") {
		t.Errorf("note missing evidence: %s", note)
	}
}

func TestIssueClosedStateSetIsConfigurable(t *testing.T) {
	r := newRig(t, map[string]string{
		"auto_resolve_after_runs": "0",
		"resolve_on_issue_closed": "true",
		"issue_closed_states":     "Done,_shipped",
	})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].issues = map[string][]issueLink{
		"d1": {{Tracker: "jira", IssueKey: "QA-7", State: "Done"}},
	}
	r.deliver(t, defectUpdatedTracker("p1", "d1", "jira", "tracker:jira"))
	if d.State != "fixed" {
		t.Fatalf("custom closed-state set ignored: %s", d.State)
	}
	// "closed" (the default set) no longer counts.
	d2 := r.seedDefect("p1", "d2", "known", "caseB")
	r.api.projects["p1"].issues["d2"] = []issueLink{{Tracker: "jira", IssueKey: "QA-8", State: "closed"}}
	r.deliver(t, defectUpdatedTracker("p1", "d2", "jira", "tracker:jira"))
	if d2.State != "known" {
		t.Fatalf("override set did not replace the default: %s", d2.State)
	}
}

func TestIssueClosedMultiWordStateMatches(t *testing.T) {
	// The closed set is normalized to the tracker plane's form at parse
	// time, so a multi-word configured state matches a multi-word issue
	// state (spaces→underscores on both sides of the lookup).
	r := newRig(t, map[string]string{
		"auto_resolve_after_runs": "0",
		"resolve_on_issue_closed": "true",
		"issue_closed_states":     "in progress",
	})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].issues = map[string][]issueLink{
		"d1": {{Tracker: "jira", IssueKey: "QA-9", State: "In Progress"}},
	}
	ackRes := r.deliver(t, defectUpdatedTracker("p1", "d1", "jira", "tracker:jira"))
	if !strings.Contains(ackRes.Detail, "resolved d1") || d.State != "fixed" {
		t.Fatalf("multi-word closed state did not match: %s %+v", d.State, ackRes)
	}
}

func TestIssueClosedHonorsExemptionAndOpenState(t *testing.T) {
	r := newRig(t, map[string]string{
		"auto_resolve_after_runs": "0",
		"resolve_on_issue_closed": "true",
	})
	exempt := r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].issues = map[string][]issueLink{
		"d1": {{Tracker: "github", IssueKey: "1", State: "closed"}},
	}
	// Human re-open earlier: exempt.
	r.deliver(t, stateChanged("p1", "d1", "fixed", "known", "user:9"))
	ackRes := r.deliver(t, defectUpdatedTracker("p1", "d1", "github", "tracker:github"))
	if !strings.Contains(ackRes.Detail, "exempt") || exempt.State != "known" {
		t.Fatalf("exempt defect resolved on issue close: %+v %s", ackRes, exempt.State)
	}
	// A closed defect is a no-op.
	closed := r.seedDefect("p1", "d2", "fixed", "caseB")
	r.api.projects["p1"].issues["d2"] = []issueLink{{Tracker: "github", IssueKey: "2", State: "closed"}}
	r.deliver(t, defectUpdatedTracker("p1", "d2", "github", "tracker:github"))
	if closed.State != "fixed" || len(r.api.transitions) != 0 {
		t.Fatalf("closed defect touched: %s %v", closed.State, r.api.transitions)
	}
}

func TestNonTrackerDefectUpdateIgnored(t *testing.T) {
	r := newRig(t, map[string]string{
		"auto_resolve_after_runs": "0",
		"resolve_on_issue_closed": "true",
	})
	d := r.seedDefect("p1", "d1", "known", "caseA")
	ev := eventMessage{ID: "ev-x", Type: "defect.updated", Project: "p1",
		Payload: map[string]any{"defectId": "d1", "change": "unlink"}}
	r.deliver(t, ev)
	if d.State != "known" || len(r.api.transitions) != 0 {
		t.Fatalf("non-tracker update acted: %s %v", d.State, r.api.transitions)
	}
}

// --- terminal vs transport -----------------------------------------------------------

func TestTerminalRefusalsRefuseAndTransportRetries(t *testing.T) {
	r := newRig(t, map[string]string{"auto_resolve_after_runs": "1"})
	r.seedDefect("p1", "d1", "known", "caseA")
	r.api.projects["p1"].results["run1"] = []resultItem{{ID: "a", CaseID: "caseA", Status: statusPassed, Seq: 1}}

	// A 401 (bad key) is TERMINAL: accepted=false, the router audits and
	// advances — retrying a bad key cannot heal.
	r.api.failCalls = 0
	r.api.proj("p1").terminal = false
	r.api.projects["p1"].defects["d1"].State = "known"
	// Swap the client for one that answers 401 once on transition.
	orig := r.a.api
	r.a.api = failingClient{apiClient: orig, status: 401}
	res, err := r.a.processEvent(context.Background(), runFinished("p1", "run1", map[string]string{"caseA": statusPassed}))
	r.a.api = orig
	if err != nil {
		t.Fatalf("terminal 401 surfaced as transport: %v", err)
	}
	if ackRes := res.(ack); ackRes.Accepted {
		t.Fatalf("401 should refuse terminally: %+v", ackRes)
	}

	// A 500 is TRANSPORT: error → the router holds the cursor and retries.
	r.a.st = newState() // fresh: the refused event was still recorded
	r.a.api = failingClient{apiClient: orig, status: 500}
	if _, err := r.a.processEvent(context.Background(),
		eventMessage{ID: "ev-run1b", Type: "testrun.finished", Project: "p1", TestRun: "run1",
			Payload: map[string]any{}}); err == nil {
		t.Fatal("500 should surface as transport error")
	}
	r.a.api = orig
}

// failingClient wraps an apiClient failing the first Transition call.
type failingClient struct {
	apiClient
	status int
	failed bool
}

func (f failingClient) Transition(ctx context.Context, project, id, to, note string) error {
	if !f.failed {
		f.failed = true
		return &apiError{Status: f.status, Code: "code", Message: "synthetic"}
	}
	return f.apiClient.Transition(ctx, project, id, to, note)
}

// --- ignored types --------------------------------------------------------------------

func TestUnrelatedEventTypesAreAcknowledged(t *testing.T) {
	r := newRig(t, nil)
	for _, typ := range []string{"defect.created", "schedule.failed"} {
		ackRes := r.deliver(t, eventMessage{ID: "ev-" + typ, Type: typ, Project: "p1"})
		if !ackRes.Accepted || !strings.Contains(ackRes.Detail, "ignored") {
			t.Fatalf("%s: %+v", typ, ackRes)
		}
	}
}
