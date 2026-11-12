// Pen-test round for triage e2e (openspec add-triage-defects, spec 12):
// named scenario cross-checks (recurring failure → known rendering;
// defect-fixed → mute lift → re-evaluate), the NEGATIVE halves of both
// verified paths (a red linked case and a scope-matching failure after
// fixed_at must BLOCK auto-verify), the prefill ?testRun= override, and
// the no-silent-action sweep (a scope-matching failure creates a
// suggestion ONLY). All assertions are on real data: occurrence rows,
// mute rows/absence, suggestion state, case-view flags.
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/triage"
)

// defectDetail fetches one defect's detail view.
func (e *triageEnv) defectDetail(t *testing.T, id string) map[string]any {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("defect detail %s: %d %v", id, code, body)
	}
	return body["data"].(map[string]any)
}

func (e *triageEnv) defectState(t *testing.T, id string) string {
	t.Helper()
	return mstr(t, e.defectDetail(t, id)["defect"].(map[string]any), "state")
}

// caseMuted reports the case view's muted flag for one case.
func (e *triageEnv) caseMuted(t *testing.T, caseID string) bool {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/testcases", nil)
	if code != 200 {
		t.Fatalf("cases: %d %v", code, body)
	}
	for _, c := range body["data"].([]any) {
		cm := c.(map[string]any)
		if cm["id"] == caseID {
			return cm["muted"] == true
		}
	}
	t.Fatalf("case %s not found in case view", caseID)
	return false
}

// mutesForCase lists mutes (all=1 includes expired-but-unswept rows).
func (e *triageEnv) mutesForCase(t *testing.T, caseID string) []map[string]any {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID+"&all=1", nil)
	if code != 200 {
		t.Fatalf("mutes: %d %v", code, body)
	}
	raw, _ := json.Marshal(body["data"])
	var out []map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

// confirmFirst confirms the single open suggestion → (defectID, caseID).
func (e *triageEnv) confirmFirst(t *testing.T) (string, string) {
	t.Helper()
	open := e.queueSuggestions(t, "open")
	if len(open) != 1 {
		t.Fatalf("want exactly 1 open suggestion, got %d", len(open))
	}
	caseID := mstr(t, open[0], "caseId")
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, open[0], "id")+"/confirm",
		map[string]any{"category": "product"}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, body)
	}
	return mstr(t, body["data"].(map[string]any), "defectId"), caseID
}

// transition moves a defect; fatal on anything but 200.
func (e *triageEnv) transition(t *testing.T, id, to string) {
	t.Helper()
	code, body := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition", map[string]any{"to": to}, nil)
	if code != 200 {
		t.Fatalf("transition %s: %d %v", to, code, body)
	}
}

// Scenario: Recurring failure (spec triage-defects) — the same failure
// signature arrives in a later testRun → attaches to the existing defect
// and renders as a KNOWN failure: real occurrence rows (two distinct
// results of the same case), suppressed re-triage (no new suggestion row
// at all), and the known-rendering surfaces (case view muted, exactly
// one defect-driven mute).
func TestTriageScenarioRecurringFailureAutoAttachKnownRendering(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// TestRun 1: the failure enters triage once and is confirmed.
	if code, ub := e.upload(t, failedResult("r1000000-0000-0000-0000-000000000001",
		"hist-scenario-a", "ScenarioA.checkout pays", msgDeclined, traceDeclined(10))); code != 200 {
		t.Fatalf("upload 1: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	defectID, caseID := e.confirmFirst(t)
	if got := e.defectState(t, defectID); got != "known" {
		t.Fatalf("confirmed defect state: want known, got %s", got)
	}

	// TestRun 2 (LATER, new uuid/testRun): same signature under noise —
	// same message, trace line numbers moved.
	if code, ub := e.upload(t, failedResult("r2000000-0000-0000-0000-000000000002",
		"hist-scenario-a", "ScenarioA.checkout pays", msgDeclined, traceDeclined(999))); code != 200 {
		t.Fatalf("upload 2: %d %v", code, ub)
	}

	// Known-failure rendering: the defect carries TWO occurrence rows —
	// distinct result ids, both the SAME case, both failed.
	eventually(t, "recurring failure attached", func() bool {
		d := e.defectDetail(t, defectID)["defect"].(map[string]any)
		return mnum(t, d, "occurrences") == 2 && d["state"] == "known"
	})
	detail := e.defectDetail(t, defectID)
	occs := detail["occurrences"].([]any)
	if len(occs) != 2 {
		t.Fatalf("occurrence rows: want 2, got %d", len(occs))
	}
	seen := map[string]bool{}
	for _, o := range occs {
		om := o.(map[string]any)
		if mstr(t, om, "caseId") != caseID {
			t.Fatalf("occurrence on a foreign case: %v", om)
		}
		if mstr(t, om, "status") != "failed" {
			t.Fatalf("occurrence status: %v", om)
		}
		seen[mstr(t, om, "resultId")] = true
	}
	if len(seen) != 2 {
		t.Fatalf("occurrence rows are not two distinct results: %v", occs)
	}

	// Suppressed re-triage: no open suggestion AND no new row at all —
	// the queue's full history still counts exactly the original one.
	if got := len(e.queueSuggestions(t, "open")); got != 0 {
		t.Fatalf("recurring failure re-opened triage: %d open", got)
	}
	code, qb := e.get(t, "/api/v1/projects/proj/triage/queue?state=all", nil)
	if code != 200 || mnum(t, qb["page"].(map[string]any), "total") != 1 {
		t.Fatalf("suggestion rows minted by the recurring failure: %d %v", code, qb)
	}

	// Known rendering in the UI surfaces: case muted, exactly one
	// defect-driven mute (the re-attach must not mint a second row).
	if !e.caseMuted(t, caseID) {
		t.Fatal("case view does not render the known failure as muted")
	}
	if mutes := e.mutesForCase(t, caseID); len(mutes) != 1 || mstr(t, mutes[0], "defectId") != defectID {
		t.Fatalf("defect-driven mutes: want exactly 1 for %s, got %v", defectID, mutes)
	}
}

// Scenario: Defect-driven mute lifts (spec triage-defects) — defect →
// fixed ⇒ mutes it drove are lifted (real row absence + lift history),
// and the affected case re-evaluates on the next run: the returning
// signature reopens the defect AND re-arms the mute through it.
func TestTriageScenarioDefectFixedLiftsMutesAndReevaluates(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	if code, ub := e.upload(t, failedResult("b1000000-0000-0000-0000-000000000001",
		"hist-scenario-b", "ScenarioB.pays", msgDeclined, traceDeclined(4))); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	defectID, caseID := e.confirmFirst(t)
	if mutes := e.mutesForCase(t, caseID); len(mutes) != 1 || mstr(t, mutes[0], "defectId") != defectID {
		t.Fatalf("defect-driven mute missing before fix: %v", mutes)
	}

	// fixed → the mute it drove is lifted: row gone, case unmuted, and
	// the lift is written to the triage action history.
	e.transition(t, defectID, "fixed")
	eventually(t, "mute lifted on fixed", func() bool {
		return len(e.mutesForCase(t, caseID)) == 0 && !e.caseMuted(t, caseID)
	})
	var lifts int64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM triage WHERE defect_id = ? AND note LIKE 'mute lifted (case %'`, defectID).Scan(&lifts); err != nil {
		t.Fatal(err)
	}
	if lifts != 1 {
		t.Fatalf("lift history rows: want 1, got %d", lifts)
	}

	// Re-evaluate on the next run: the signature returns (new testRun) →
	// the defect reopens to known and the case is muted AGAIN — through
	// the defect, never as a silent standalone suppression.
	if code, ub := e.upload(t, failedResult("b2000000-0000-0000-0000-000000000002",
		"hist-scenario-b", "ScenarioB.pays", msgDeclined, traceDeclined(58))); code != 200 {
		t.Fatalf("recurring upload: %d %v", code, ub)
	}
	eventually(t, "defect reopened known", func() bool {
		d := e.defectDetail(t, defectID)["defect"].(map[string]any)
		return d["state"] == "known" && mnum(t, d, "occurrences") == 2
	})
	eventually(t, "case re-muted through the reopened defect", func() bool {
		mutes := e.mutesForCase(t, caseID)
		return len(mutes) == 1 && mstr(t, mutes[0], "defectId") == defectID && e.caseMuted(t, caseID)
	})

	// And the lift is repeatable: fixed again → the re-armed mute lifts.
	e.transition(t, defectID, "fixed")
	eventually(t, "mute lifted again", func() bool { return len(e.mutesForCase(t, caseID)) == 0 })
}

// Verified path 1, NEGATIVE half: a linked case that fails AFTER
// fixed_at (a DIFFERENT signature, so it cannot attach/reopen) must
// BLOCK auto-verification — the linked set is not all green. The green
// run afterwards flips it (positive half in the same test).
func TestTriageLinkedCaseRedAfterFixBlocksAutoVerify(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	// occurrence, N=1: one all-green run verifies; the red run blocks.
	if code, b := e.put(t, "/api/v1/admin/triage/resolution-policy", map[string]any{"n": 1}); code != 200 {
		t.Fatalf("policy: %d %v", code, b)
	}

	if code, ub := e.upload(t, failedResult("n1000000-0000-0000-0000-000000000001",
		"hist-redblock", "Redblock.case settles", msgDeclined, traceDeclined(6))); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestions(t, "open")) == 1 })
	defectID, _ := e.confirmFirst(t)
	e.transition(t, defectID, "fixed")

	// Same historyId → SAME case, but a different failure signature: it
	// must land in the queue, not on this defect.
	if code, ub := e.upload(t, failedResult("n2000000-0000-0000-0000-000000000002",
		"hist-redblock", "Redblock.case settles", "settled wrong: alien signature",
		"AlienError: not the same failure\n    at Z (z.ts:12)")); code != 200 {
		t.Fatalf("red upload: %d %v", code, ub)
	}
	eventually(t, "alien signature enters triage on its own", func() bool {
		return len(e.queueSuggestions(t, "open")) == 1
	})

	// >10 verify sweeps later the defect must STILL be fixed: the linked
	// case has no green run at/after fixed_at.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if got := e.defectState(t, defectID); got != "fixed" {
			t.Fatalf("auto-verified (%s) while a linked case is red after fixed_at", got)
		}
		time.Sleep(90 * time.Millisecond)
	}
	// The alien failure never touched the defect: still one occurrence.
	if n := len(e.defectDetail(t, defectID)["occurrences"].([]any)); n != 1 {
		t.Fatalf("alien signature attached to the defect: %d occurrences", n)
	}

	// The case goes green → all linked cases green after fixed_at →
	// auto-verified (positive half).
	if code, ub := e.upload(t, passedResult("n3000000-0000-0000-0000-000000000003",
		"hist-redblock", "Redblock.case settles")); code != 200 {
		t.Fatalf("green upload: %d %v", code, ub)
	}
	eventually(t, "auto-verified once the linked case is green", func() bool {
		return e.defectState(t, defectID) == "verified"
	})
}

// Verified path 2, NEGATIVE half: a scope-matching failure AFTER
// fixed_at (inside the verify window) must BLOCK the scope-only defect's
// auto-verification — and the scope suggestion it spawns must stay open
// (a human links it; nothing is silent).
func TestTriageScopeMatchAfterFixBlocksAutoVerify(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, func(s *triage.Settings) {
		s.VerifyWindow = 300 * time.Millisecond
	})
	if code, ub := e.upload(t, passedResult("k0000000-0000-0000-0000-000000000000",
		"hist-scope-block-seed", "ScopeBlock.seed")); code != 200 {
		t.Fatalf("seed: %d %v", code, ub)
	}

	code, body := e.post(t, "/api/v1/projects/proj/defects", map[string]any{
		"title": "nightly branch is broken", "scopes": []string{"rsql:branch==nightly"},
	}, nil)
	if code != 201 {
		t.Fatalf("create: %d %v", code, body)
	}
	id := mstr(t, body["data"].(map[string]any), "id")
	e.transition(t, id, "known")
	e.transition(t, id, "fixed")

	// A scope-matching failure strictly after fixed_at. NOTE: the matcher
	// suggests scope links only for new/known defects — a FIXED scope
	// defect gets no scope suggestion; its recurrence protection is the
	// verify sweep's candidate scan, and the failure itself surfaces in
	// the queue via its own fingerprint suggestion.
	time.Sleep(60 * time.Millisecond)
	raw, _ := json.Marshal(failedResult("k1000000-0000-0000-0000-000000000001",
		"hist-scope-block", "ScopeBlock.replication", "connection refused",
		"ConnectionRefusedError: connect ECONNREFUSED 10.0.0.9:5432"))
	if code, ub := e.uploadMultipart(t, map[string][]byte{
		"k1000000-0000-0000-0000-000000000001-result.json": raw,
		"environment.properties":                           []byte("branch=nightly\n"),
	}, "scope-block-1"); code != 200 {
		t.Fatalf("nightly upload: %d %v", code, ub)
	}
	// The failure is real data the matcher processed: its own signature
	// enters the queue (positive control — the block below is not vacuous).
	eventually(t, "failure enters triage via its fingerprint", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if s["kind"] == "fingerprint" {
				return true
			}
		}
		return false
	})

	// Well past window + many sweeps: still fixed (the failure matches
	// the scope in every candidate scan — it must block verification).
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if got := e.defectState(t, id); got != "fixed" {
			t.Fatalf("scope-only defect auto-verified (%s) despite a matching failure after fixed_at", got)
		}
		time.Sleep(90 * time.Millisecond)
	}
}

// Prefill ?testRun= override: the explicit testRun wins over the result's
// own testRun — props and testRun.url render from the OVERRIDDEN testRun
// (control render from the result's own testRun proves non-vacuity).
func TestTriagePrefillTestRunOverrideWins(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFileT(t, filepath.Join(dir, "links.yaml"), `
- name: board
  scope: test
  title: "{test.name} @ {props.branch}"
  url: "https://board.example/new?b={props.branch}&u={testrun.url}&t={title}"
`)
	e := newTriageEnvRaw(t, func(c *config.Config) { c.BaseURL = "https://to.example" }, nil, dir)

	up := func(uuid, hist, name, msg, branch, ref string) string {
		raw, _ := json.Marshal(failedResult(uuid, hist, name, msg, msg+"\n    at X (x.ts:1)"))
		code, body := e.uploadMultipart(t, map[string][]byte{
			uuid + "-result.json":    raw,
			"environment.properties": []byte("branch=" + branch + "\n"),
		}, ref)
		if code != 200 {
			t.Fatalf("upload %s: %d %v", ref, code, body)
		}
		return mstr(t, body, "testrunId")
	}
	testRunA := up("o1000000-0000-0000-0000-000000000001", "hist-ov-a", "Ov.case a", "alpha boom", "alpha", "ov-alpha")
	testRunB := up("o2000000-0000-0000-0000-000000000002", "hist-ov-b", "Ov.case b", "beta boom", "beta", "ov-beta")

	eventually(t, "two suggestions", func() bool { return len(e.queueSuggestions(t, "open")) == 2 })
	var caseA string
	for _, s := range e.queueSuggestions(t, "open") {
		if strings.Contains(mstr(t, s, "sampleMessage"), "alpha boom") {
			caseA = mstr(t, s, "caseId")
		}
	}
	if caseA == "" {
		t.Fatal("case A not found in queue")
	}

	render := func(extra string) url.Values {
		code, body := e.get(t, "/api/v1/projects/proj/testcases/"+caseA+"/prefill?template=board"+extra, nil)
		if code != 200 {
			t.Fatalf("prefill %q: %d %v", extra, code, body)
		}
		u, err := url.Parse(mstr(t, body["data"].(map[string]any), "url"))
		if err != nil {
			t.Fatalf("unparsable render: %v", err)
		}
		return u.Query()
	}

	// Control: the case's own testRun (alpha) supplies props and testRun.url.
	q := render("")
	if got := q.Get("b"); got != "alpha" {
		t.Fatalf("default render branch: want alpha, got %q", got)
	}
	if got := q.Get("u"); got != "https://to.example/testruns/"+testRunA {
		t.Fatalf("default render testRun url: %q", got)
	}

	// Override: ?testrun= wins over the result's own test run.
	q = render("&testrun=" + url.QueryEscape(testRunB))
	if got := q.Get("b"); got != "beta" {
		t.Fatalf("override render branch: want beta (the OVERRIDDEN testRun's props), got %q", got)
	}
	if got := q.Get("u"); got != "https://to.example/testruns/"+testRunB {
		t.Fatalf("override render testRun url: %q", got)
	}
}

// No-silent-action sweep, full surface: ingesting a scope-matching
// failure creates the scope suggestion (and the fingerprint suggestion
// for its signature) and NOTHING else — zero occurrences, zero links,
// zero mutes (defect-scoped AND project-wide), case view unmuted.
func TestTriageScopeMatchCreatesSuggestionOnlyFullSweep(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	if code, ub := e.upload(t, passedResult("z0000000-0000-0000-0000-000000000000",
		"hist-sweep-seed", "Sweep.seed")); code != 200 {
		t.Fatalf("seed: %d %v", code, ub)
	}

	code, body := e.post(t, "/api/v1/projects/proj/defects", map[string]any{
		"title": "nightly infra again", "scopes": []string{"rsql:branch==nightly"},
	}, nil)
	if code != 201 {
		t.Fatalf("create defect: %d %v", code, body)
	}
	id := mstr(t, body["data"].(map[string]any), "id")
	e.transition(t, id, "known")

	raw, _ := json.Marshal(failedResult("z1000000-0000-0000-0000-000000000001",
		"hist-sweep", "Sweep.replication works", "connection refused",
		"ConnectionRefusedError: connect ECONNREFUSED 10.0.0.7:5432"))
	if code, ub := e.uploadMultipart(t, map[string][]byte{
		"z1000000-0000-0000-0000-000000000001-result.json": raw,
		"environment.properties":                           []byte("branch=nightly\n"),
	}, "sweep-1"); code != 200 {
		t.Fatalf("upload: %d %v", code, ub)
	}

	// The scope suggestion appears (positive control — the matcher RAN).
	var scopeCase string
	eventually(t, "scope suggestion open", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if s["kind"] == "scope" && s["defectId"] == id {
				scopeCase = mstr(t, s, "caseId")
				return true
			}
		}
		return false
	})

	// ZERO side effects on the defect.
	detail := e.defectDetail(t, id)
	if n := len(detail["links"].([]any)); n != 0 {
		t.Fatalf("silent auto-link: %d links", n)
	}
	if n := len(detail["occurrences"].([]any)); n != 0 {
		t.Fatalf("silent auto-attach: %d occurrences", n)
	}
	if n := len(detail["mutes"].([]any)); n != 0 {
		t.Fatalf("silent auto-mute: %d mutes", n)
	}
	// ZERO mutes project-wide (page envelope total, not just this defect).
	code, mb := e.get(t, "/api/v1/projects/proj/mutes?all=1", nil)
	if code != 200 || mnum(t, mb["page"].(map[string]any), "total") != 0 {
		t.Fatalf("mutes minted by a scope match: %d %v", code, mb)
	}
	// The case view does not render muted.
	if e.caseMuted(t, scopeCase) {
		t.Fatal("scope-matched case renders muted without any human action")
	}
	// Data-plane proof, not just API views.
	for _, q := range []string{
		fmt.Sprintf("SELECT COUNT(*) FROM defect_links WHERE defect_id = '%s'", id),
		fmt.Sprintf("SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = '%s'", id),
		fmt.Sprintf("SELECT COUNT(*) FROM mutes WHERE defect_id = '%s'", id),
	} {
		var n int64
		if err := e.dbh.Read.QueryRowContext(context.Background(), q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("silent action reached the data plane: %s → %d", q, n)
		}
	}
}
