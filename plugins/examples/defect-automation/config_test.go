package main

// config_test.go — the settings gate: strict parsing (unknown keys and
// malformed values are loud), per-project overrides, and the
// health-check honesty (a credential with every rule off is degraded,
// not ok).

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestParseSettingsDefaults(t *testing.T) {
	s, err := parseSettings("da", map[string]string{
		"api_url":                 "http://127.0.0.1:8080/",
		"api_key":                 "tor_x",
		"auto_resolve_after_runs": "3",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.APIURL != "http://127.0.0.1:8080" {
		t.Errorf("api_url trailing slash not trimmed: %q", s.APIURL)
	}
	if !s.Enabled || s.AutoResolveAfterRuns != 3 || s.FlakyCountsAsPass || s.ResolveOnIssueClosed {
		t.Errorf("defaults wrong: %+v", s)
	}
	if got := strings.Join(s.IssueClosedStates, ","); got != "closed,done,resolved" {
		t.Errorf("default closed states = %q", got)
	}
	eff := s.resolve("anything")
	if !eff.Enabled || eff.AutoResolveAfterRuns != 3 {
		t.Errorf("resolve for unknown project = %+v", eff)
	}
	if !s.anyRuleOn() {
		t.Error("N=3 should count as a rule on")
	}
}

func TestParseSettingsPerProjectOverrides(t *testing.T) {
	s, err := parseSettings("da", map[string]string{
		"api_url":                 "http://api.test",
		"api_key":                 "tor_x",
		"auto_resolve_after_runs": "2",
		"project.payroll.auto_resolve_after_runs": "5",
		"project.payroll.flaky_counts_as_pass":    "true",
		"project.staging.enabled":                 "false",
		"project.staging.resolve_on_issue_closed": "true",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pr := s.resolve("payroll")
	if pr.AutoResolveAfterRuns != 5 || !pr.FlakyCountsAsPass || pr.AutoResolveAfterRuns == s.AutoResolveAfterRuns {
		t.Errorf("payroll overrides not applied: %+v", pr)
	}
	st := s.resolve("staging")
	if st.Enabled || !st.ResolveOnIssueClosed {
		t.Errorf("staging overrides not applied: %+v", st)
	}
	// Unmentioned project inherits the globals.
	other := s.resolve("other")
	if other.AutoResolveAfterRuns != 2 || other.Enabled != true || other.FlakyCountsAsPass {
		t.Errorf("inheritance wrong: %+v", other)
	}
}

func TestParseSettingsStrictness(t *testing.T) {
	base := map[string]string{"api_url": "http://a", "api_key": "tor_x"}
	cases := []struct {
		name string
		vals map[string]string
		want string
	}{
		{"unknown key", mergeVals(copyVals(base), map[string]string{"auto_resolve_after_run": "3"}), "unknown key"},
		{"bad N", mergeVals(copyVals(base), map[string]string{"auto_resolve_after_runs": "soon"}), "integer"},
		{"N over cap", mergeVals(copyVals(base), map[string]string{"auto_resolve_after_runs": "101"}), "range"},
		{"bad bool", mergeVals(copyVals(base), map[string]string{"flaky_counts_as_pass": "maybe"}), "boolean"},
		{"bad global enabled", mergeVals(copyVals(base), map[string]string{"enabled": "nope"}), "boolean"},
		{"missing api_url", map[string]string{"api_key": "tor_x"}, "api_url is required"},
		{"bad api_url scheme", mergeVals(copyVals(base), map[string]string{"api_url": "ftp://x"}), "http(s)"},
		{"missing api_key", map[string]string{"api_url": "http://a"}, "api_key is required"},
		{"unknown project key", mergeVals(copyVals(base), map[string]string{"project.p1.n": "1"}), "unknown project setting"},
		{"malformed project key", mergeVals(copyVals(base), map[string]string{"project.p1": "1"}), "project.<projectId>.<setting>"},
		{"empty closed states", mergeVals(copyVals(base), map[string]string{"issue_closed_states": " , "}), "at least one state"},
	}
	for _, c := range cases {
		_, err := parseSettings("da", c.vals)
		if err == nil {
			t.Errorf("%s: accepted %+v", c.name, c.vals)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not name %q", c.name, err, c.want)
		}
	}
}

// TestParseSettingsUnwrapsCause pins the %w of setGlobal/setProject (seven
// wrap sites): the parser's message is the CAUSE on the chain
// (errors.Unwrap reaches it), not only text inside the box; the box
// keeps the cause's text.
func TestParseSettingsUnwrapsCause(t *testing.T) {
	base := map[string]string{"api_url": "http://a", "api_key": "tor_x"}
	cases := []struct{ key, val, cause string }{
		{"enabled", "nope", "want a boolean"},
		{"auto_resolve_after_runs", "soon", "want an integer"},
		{"flaky_counts_as_pass", "maybe", "want a boolean"},
		{"resolve_on_issue_closed", "maybe", "want a boolean"},
		{"project.p1.enabled", "nope", "want a boolean"},
		{"project.p1.auto_resolve_after_runs", "soon", "want an integer"},
		{"project.p1.flaky_counts_as_pass", "maybe", "want a boolean"},
		{"project.p1.resolve_on_issue_closed", "maybe", "want a boolean"},
	}
	for _, c := range cases {
		t.Run(c.key+"="+c.val, func(t *testing.T) {
			_, err := parseSettings("da", mergeVals(copyVals(base), map[string]string{c.key: c.val}))
			if err == nil {
				t.Fatalf("%s=%q parsed", c.key, c.val)
			}
			cause := errors.Unwrap(err)
			if cause == nil {
				t.Fatalf("%s=%q: the cause is unreachable: the chain ends at the box (%q)", c.key, c.val, err)
			}
			if !strings.Contains(cause.Error(), c.cause) {
				t.Fatalf("%s=%q: cause %q lacks %q", c.key, c.val, cause, c.cause)
			}
			if !strings.Contains(err.Error(), cause.Error()) {
				t.Fatalf("%s=%q: the box %q lost the cause's text %q", c.key, c.val, err, cause)
			}
		})
	}
}

func TestAnyRuleOffIsDegraded(t *testing.T) {
	// The health.check honesty: nothing can ever fire.
	s, err := parseSettings("da", map[string]string{
		"api_url": "http://a", "api_key": "tor_x",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.anyRuleOn() {
		t.Fatal("no rules configured should not count as on")
	}
	// Kill switch alone also degrades.
	s2, err := parseSettings("da", map[string]string{
		"api_url": "http://a", "api_key": "tor_x",
		"auto_resolve_after_runs": "3", "enabled": "false",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s2.anyRuleOn() {
		t.Fatal("enabled=false should not count as on")
	}
}

func TestIssueClosedStatesNormalizeMultiWord(t *testing.T) {
	// The closed set must land in the SAME normalized form the engine's
	// lookup uses (lowercase, spaces→underscores): a configured
	// multi-word state ("In Progress") has to match the tracker's
	// "In Progress" — parseCSV's old lowercase-only left "in progress"
	// facing a lookup key of "in_progress", never matching.
	s, err := parseSettings("da", map[string]string{
		"api_url":             "http://a",
		"api_key":             "tor_x",
		"issue_closed_states": "In Progress, DONE",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := strings.Join(s.IssueClosedStates, "|"); got != "in_progress|done" {
		t.Fatalf("closed states = %q, want in_progress|done", got)
	}
}

func copyVals(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

// --- state ------------------------------------------------------------------------

func TestStateSeenRingAndEvidenceCap(t *testing.T) {
	s := newState()
	s.seen("e1")
	if !s.hasSeen("e1") || s.hasSeen("e2") {
		t.Fatal("seen ring broken")
	}
	for i := 0; i < seenRingCap+50; i++ {
		s.seen("e")
	}
	if len(s.Seen) != seenRingCap {
		t.Fatalf("ring grew to %d, want capped at %d", len(s.Seen), seenRingCap)
	}

	tr := &defectTracker{}
	for i := 0; i < 10; i++ {
		tr.countRun("run", 3) // same id: idempotent
	}
	if tr.Streak != 1 || len(tr.Runs) != 1 {
		t.Fatalf("same run counted %d times", tr.Streak)
	}
	tr.reset()
	if tr.Streak != 0 || tr.Runs != nil {
		t.Fatal("reset left residue")
	}
	for i := 0; i < 8; i++ {
		tr.countRun(string(rune('a'+i)), 3)
	}
	if len(tr.Runs) != 3 || tr.Streak != 8 {
		t.Fatalf("evidence cap not applied: streak=%d runs=%v", tr.Streak, tr.Runs)
	}
	// The newest runs survive the cap.
	if tr.Runs[0] != "f" || tr.Runs[len(tr.Runs)-1] != "h" {
		t.Fatalf("cap kept the wrong window: %v", tr.Runs)
	}
}

func TestCountRunEvictedReplayNeverCrossesTheThreshold(t *testing.T) {
	// A run id trimmed out of the capped evidence window, replayed
	// after eviction, re-counts — pinned here as PROVABLY INERT: eviction
	// needs cap distinct newer greens without a reset, so a live tracker
	// with a full window already sits at Streak ≥ cap ≥ N (exempt, or
	// resolved-and-dropped). The replay can only bump an already-crossed
	// threshold, never carry a defect across it.
	const cap = 2 // == evidenceCap(N=2)
	tr := &defectTracker{}
	tr.countRun("a", cap)
	tr.countRun("b", cap)
	tr.countRun("c", cap) // evicts "a"
	if tr.Streak != 3 || len(tr.Runs) != 2 {
		t.Fatalf("streak=%d runs=%v, want 3 over the newest 2", tr.Streak, tr.Runs)
	}
	// The invariant the inertness rests on, checked where it matters:
	// at eviction (hence at any later replay) Streak ≥ cap.
	if tr.Streak < cap {
		t.Fatalf("invariant broken: streak %d below cap %d at eviction", tr.Streak, cap)
	}
	before := tr.Streak
	tr.countRun("a", cap) // replay after eviction
	if tr.Streak != before+1 {
		t.Fatalf("replay after eviction did not re-count: %d", tr.Streak)
	}
	if len(tr.Runs) != cap {
		t.Fatalf("replay grew the window: %v", tr.Runs)
	}
}

func TestFileStateStoreRoundTrip(t *testing.T) {
	path := t.TempDir() + "/state.json"
	store := &fileStateStore{path: path}
	st, err := store.Load()
	if err != nil {
		t.Fatalf("fresh load: %v", err)
	}
	if len(st.Defects) != 0 {
		t.Fatal("fresh state not empty")
	}
	st.tracker("p1", "d1").countRun("run1", 2)
	st.seen("ev1")
	if err := store.Save(st); err != nil {
		t.Fatalf("save: %v", err)
	}
	again, err := store.Load()
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if !again.hasSeen("ev1") || again.Defects[defectKey("p1", "d1")].Streak != 1 {
		t.Fatalf("round trip lost data: %+v", again)
	}
	// Corrupt file: fresh, not fatal.
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Load()
	if err != nil {
		t.Fatalf("corrupt state should start fresh, got error: %v", err)
	}
	if len(fresh.Defects) != 0 {
		t.Fatal("corrupt state not fresh")
	}
}
