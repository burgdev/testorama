package triage

// Resolution policy tests (openspec add-resolution-policies): the policy
// model (parse + validation), the layered resolution (global > project >
// per-defect override, per-field provenance), the triage.yaml → global
// quietWindow mapping, and the sweep's policy dispatch — occurrence
// streaks (linked + scope), the withinDays bound surfacing, the
// human-reopen exemption, and quietWindow compatibility.
//
// Fixtures ride consumerEnv (migrated sqlite + Service); runs/results
// are seeded by direct SQL with controlled created_at ordering.

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// seedRun inserts one testrun of p1 at a given time.
func seedRun(t *testing.T, e *consumerEnv, id string, at int64) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO testruns (id, project_id, created_at) VALUES (?, 'p1', ?)`, id, at); err != nil {
		t.Fatalf("seed run %s: %v", id, err)
	}
}

// seedCase inserts one test case of p1.
func seedCase(t *testing.T, e *consumerEnv, id string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		 VALUES (?, 'p1', ?, 'history-id', ?, ?, 1)`, id, "sk-"+id, "Case."+id, id); err != nil {
		t.Fatalf("seed case %s: %v", id, err)
	}
}

// seedResultOf inserts one result with explicit status/seq/run/time.
func seedResultOf(t *testing.T, e *consumerEnv, id, run, caseID, status string, seq int, at int64) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		 VALUES (abs(random()), ?, ?, 'p1', ?, 'r.json', ?, ?, ?)`, id, run, caseID, seq, status, at); err != nil {
		t.Fatalf("seed result %s: %v", id, err)
	}
}

// fixDefect marks a defect fixed at the given time.
func fixDefect(t *testing.T, e *consumerEnv, id string, at int64) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE defects SET state = 'fixed', fixed_at = ?, updated_at = ? WHERE id = ?`, at, at, id); err != nil {
		t.Fatalf("fix defect %s: %v", id, err)
	}
}

// defectState reads one defect's state.
func defectState(t *testing.T, e *consumerEnv, id string) string {
	t.Helper()
	var st string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT state FROM defects WHERE id = ?`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// openVerifySuggestions counts the queue's open kind 'verify' rows.
func openVerifySuggestions(t *testing.T, e *consumerEnv) int64 {
	t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM triage_suggestions WHERE kind = 'verify' AND state = 'open'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// --- the policy model ----------------------------------------------------------

func TestParseResolutionPolicy(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantSet bool
		wantErr bool
	}{
		{"empty object", `{}`, false, false},
		{"null", `null`, false, false},
		{"mode only", `{"mode":"manual"}`, true, false},
		{"n only", `{"n":5}`, true, false},
		{"withinDays only", `{"withinDays":14}`, true, false},
		{"complete", `{"mode":"occurrence","n":3,"withinDays":0}`, true, false},
		{"unknown key", `{"modee":"manual"}`, false, true},
		{"bad mode", `{"mode":"yolo"}`, false, true},
		{"n zero", `{"n":0}`, false, true},
		{"n too big", `{"n":99}`, false, true},
		{"negative days", `{"withinDays":-1}`, false, true},
		{"days too big", `{"withinDays":9999}`, false, true},
		{"not an object", `["occurrence"]`, false, true},
	}
	for _, c := range cases {
		p, set, err := ParseResolutionPolicy([]byte(c.raw))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
			continue
		}
		if set != c.wantSet {
			t.Errorf("%s: set = %v, want %v", c.name, set, c.wantSet)
		}
		if err == nil && c.wantSet && !p.set() {
			t.Errorf("%s: parsed policy reports unset", c.name)
		}
	}
}

func TestValidateResolutionPolicy(t *testing.T) {
	n := 3
	days := 7
	if err := ValidateResolutionPolicy(ResolutionPolicy{Mode: ModeOccurrence, N: &n, WithinDays: &days}); err != nil {
		t.Fatalf("complete policy must validate: %v", err)
	}
	// PARTIAL is the storage shape: tightening one field is a legal write.
	if err := ValidateResolutionPolicy(ResolutionPolicy{N: &n}); err != nil {
		t.Fatalf("partial policy must validate: %v", err)
	}
	bad := ResolutionPolicy{Mode: "nope"}
	if err := ValidateResolutionPolicy(bad); err == nil {
		t.Fatal("bad mode must refuse")
	}
	zero := 0
	if err := ValidateResolutionPolicy(ResolutionPolicy{Mode: ModeOccurrence, N: &zero}); err == nil {
		t.Fatal("n=0 must refuse")
	}
}

// --- the layered resolution ----------------------------------------------------

func TestEffectiveResolutionPolicyLayers(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	seedDefect(t, e, "d1", "p1", "new")

	// Nothing stored anywhere: the built-in default answers.
	eff, err := e.svc.EffectiveResolutionPolicy(ctx, "p1", "")
	if err != nil {
		t.Fatal(err)
	}
	if eff.Policy.Mode != ModeOccurrence || eff.Policy.N == nil || *eff.Policy.N != DefaultResolutionN {
		t.Fatalf("default policy: want occurrence N=3, got %+v", eff.Policy)
	}
	if eff.Source != SourceDefault {
		t.Fatalf("default source: got %q", eff.Source)
	}
	for _, f := range []string{"mode", "n", "withinDays"} {
		if eff.Fields[f] != SourceDefault {
			t.Fatalf("field %s: want default source, got %q", f, eff.Fields[f])
		}
	}

	// Global layer: mode + n.
	gn := 5
	if _, err := e.svc.SetGlobalResolutionPolicy(ctx, "admin", ResolutionPolicy{Mode: ModeQuietWindow, N: &gn}); err != nil {
		t.Fatal(err)
	}
	eff, _ = e.svc.EffectiveResolutionPolicy(ctx, "p1", "")
	if eff.Policy.Mode != ModeQuietWindow || eff.Policy.N == nil || *eff.Policy.N != 5 {
		t.Fatalf("global layer: %+v", eff.Policy)
	}
	if eff.Source != SourceGlobal {
		t.Fatalf("source: want global, got %q", eff.Source)
	}

	// Project layer: tightens N only — mode still global, per-field truth.
	pn := 2
	pnJSON, err := json.Marshal(ResolutionPolicy{N: &pn})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', 'resolution_policy', ?, 1, 'tester')`,
		string(pnJSON)); err != nil {
		t.Fatal(err)
	}
	eff, _ = e.svc.EffectiveResolutionPolicy(ctx, "p1", "")
	if eff.Policy.Mode != ModeQuietWindow {
		t.Fatalf("project n-only must not override mode: %+v", eff.Policy)
	}
	if eff.Policy.N == nil || *eff.Policy.N != 2 {
		t.Fatalf("project n: %+v", eff.Policy.N)
	}
	if eff.Source != SourceProject {
		t.Fatalf("headline source: want project, got %q", eff.Source)
	}
	if eff.Fields["mode"] != SourceGlobal || eff.Fields["n"] != SourceProject {
		t.Fatalf("per-field sources: %+v", eff.Fields)
	}

	// Per-defect override: manual wins everything.
	if _, err := e.svc.SetDefectResolutionPolicy(ctx, "tester", "p1", "d1",
		ResolutionPolicy{Mode: ModeManual}, "this one is hands-off"); err != nil {
		t.Fatal(err)
	}
	eff, _ = e.svc.EffectiveResolutionPolicy(ctx, "p1", "d1")
	if eff.Policy.Mode != ModeManual {
		t.Fatalf("override mode: %+v", eff.Policy)
	}
	if eff.Source != SourceOverride || eff.Override == nil || eff.Override.Mode != ModeManual {
		t.Fatalf("override provenance: %+v", eff)
	}
	if eff.Policy.N == nil || *eff.Policy.N != 2 {
		t.Fatalf("override leaves n to the planes: %+v", eff.Policy.N)
	}

	// Clearing the override resumes the chain.
	if _, err := e.svc.ClearDefectResolutionPolicy(ctx, "tester", "p1", "d1", ""); err != nil {
		t.Fatal(err)
	}
	eff, _ = e.svc.EffectiveResolutionPolicy(ctx, "p1", "d1")
	if eff.Policy.Mode != ModeQuietWindow || eff.Source != SourceProject {
		t.Fatalf("after clear: %+v / %s", eff.Policy, eff.Source)
	}
}

// Corrupt stored rows never 500 the resolution: the bad plane reads as
// unset and the next plane answers (loudly, in the log).
func TestEffectiveResolutionPolicyCorruptRowsFallBack(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('triage.resolution', '{"mode":"nonsense"}', 0, 1, 'x')`); err != nil {
		t.Fatal(err)
	}
	eff, err := e.svc.EffectiveResolutionPolicy(ctx, "p1", "")
	if err != nil {
		t.Fatalf("corrupt global row must not error: %v", err)
	}
	if eff.Policy.Mode != ModeOccurrence || eff.Source != SourceDefault {
		t.Fatalf("corrupt row fell through wrong: %+v / %s", eff.Policy, eff.Source)
	}
}

// --- the triage.yaml mapping ---------------------------------------------------

func TestSeedGlobalResolutionFromConfig(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()

	// Unconfigured: no row is written; occurrence answers.
	if err := e.svc.SeedGlobalResolutionFromConfig(ctx); err != nil {
		t.Fatal(err)
	}
	if _, set, _ := e.svc.GlobalResolutionPolicy(ctx); set {
		t.Fatal("unconfigured deployment must not seed a policy row")
	}

	// Configured window: maps to global quietWindow, once.
	cfg := DefaultSettings()
	days := 10 * 24 * time.Hour
	cfg.VerifyWindow = days
	cfg.VerifyWindowExplicit = true
	svc := NewService(e.d, cfg)
	if err := svc.SeedGlobalResolutionFromConfig(ctx); err != nil {
		t.Fatal(err)
	}
	p, set, err := svc.GlobalResolutionPolicy(ctx)
	if err != nil || !set {
		t.Fatalf("configured deployment must seed: set=%v err=%v", set, err)
	}
	if p.Mode != ModeQuietWindow || p.WithinDays == nil || *p.WithinDays != 10 {
		t.Fatalf("mapped policy: %+v", p)
	}

	// An admin-set row always wins: re-seeding must not clobber it.
	adminN := 4
	if _, err := e.svc.SetGlobalResolutionPolicy(ctx, "admin", ResolutionPolicy{Mode: ModeOccurrence, N: &adminN}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SeedGlobalResolutionFromConfig(ctx); err != nil {
		t.Fatal(err)
	}
	p, _, _ = e.svc.GlobalResolutionPolicy(ctx)
	if p.Mode != ModeOccurrence || p.N == nil || *p.N != 4 {
		t.Fatalf("admin row clobbered by the seed: %+v", p)
	}
}

// --- the sweep: occurrence mode --------------------------------------------------

// Linked defect: N consecutive all-green runs verify; a red run resets
// (needs N fresh); a partial run never counts.
func TestSweepOccurrenceLinkedGreenStreak(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	fixAt := base
	fixDefect(t, e, "d1", fixAt)

	// Two green runs: below N=3 → still fixed.
	for i := 0; i < 2; i++ {
		run := fmt.Sprintf("g%d", i)
		seedRun(t, e, run, fixAt+int64(i+1)*60_000)
		seedResultOf(t, e, run+"r", run, "c1", "passed", 1, fixAt+int64(i+1)*60_000)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("two green runs must not verify (N=3), got %s", got)
	}

	// Third green run: verified, with the policy snapshot in the note.
	seedRun(t, e, "g3", fixAt+3*60_000)
	seedResultOf(t, e, "g3r", "g3", "c1", "passed", 1, fixAt+3*60_000)
	verified, err := e.svc.SweepVerified(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(verified) != 1 || verified[0] != "d1" {
		t.Fatalf("want d1 verified, got %v", verified)
	}
	if got := defectState(t, e, "d1"); got != StateVerified {
		t.Fatalf("want verified, got %s", got)
	}
	note := triageNote(t, e, "d1")
	if want := "occurrence policy N=3 (source: default)"; !contains(note, want) {
		t.Fatalf("verify note must carry the policy snapshot %q: %q", want, note)
	}
}

// A red run of a linked case resets the streak: N greens, red, N greens
// verifies only after the SECOND full streak.
func TestSweepOccurrenceRedRunResetsStreak(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	fixDefect(t, e, "d1", base)

	mk := func(name, status string, i int) {
		seedRun(t, e, name, base+int64(i)*60_000)
		seedResultOf(t, e, name+"r", name, "c1", status, 1, base+int64(i)*60_000)
	}
	mk("g1", "passed", 1)
	mk("g2", "passed", 2)
	mk("red", "failed", 3) // the streak resets here
	mk("g4", "passed", 4)
	mk("g5", "passed", 5)
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("streak of 2 after a red run must not verify, got %s", got)
	}
	mk("g6", "passed", 6)
	verified, err := e.svc.SweepVerified(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(verified) != 1 {
		t.Fatalf("N fresh greens after the reset must verify, got %v", verified)
	}
}

// A flaky pass is ambiguous: never counted as evidence.
func TestSweepOccurrenceFlakyRunNotEvidence(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	fixDefect(t, e, "d1", base)

	// Three "green" runs, but each carries a retried case whose attempts
	// disagreed (failed then passed) — flaky, never N evidence.
	for i := 1; i <= 3; i++ {
		run := fmt.Sprintf("f%d", i)
		at := base + int64(i)*60_000
		seedRun(t, e, run, at)
		seedResultOf(t, e, run+"a", run, "c1", "failed", 1, at)
		seedResultOf(t, e, run+"b", run, "c1", "passed", 2, at)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("flaky passes must never verify, got %s", got)
	}
}

// A run that exercises only part of the linked set is not evidence.
func TestSweepOccurrencePartialRunNotEvidence(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedCase(t, e, "c2")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	link(t, e, "d1", "c2")
	fixDefect(t, e, "d1", base)

	// Three green runs, but c2 never runs: not evidence, no reset either.
	for i := 1; i <= 3; i++ {
		run := fmt.Sprintf("p%d", i)
		at := base + int64(i)*60_000
		seedRun(t, e, run, at)
		seedResultOf(t, e, run+"r", run, "c1", "passed", 1, at)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("partial runs must not verify, got %s", got)
	}
}

// Scope defect: N consecutive scope-matching runs without a fingerprint
// match verify; a matching run (observed as an occurrence) breaks the
// streak.
func TestSweepOccurrenceScopeCleanStreak(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedDefect(t, e, "d1", "p1", "known")
	fixDefect(t, e, "d1", base)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('s1', 'd1', 'project', 'p1')`); err != nil {
		t.Fatal(err)
	}

	// Two clean runs: below N.
	for i := 1; i <= 2; i++ {
		seedRun(t, e, fmt.Sprintf("clean%d", i), base+int64(i)*60_000)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("two clean scope runs must not verify, got %s", got)
	}

	// Third clean run verifies.
	seedRun(t, e, "clean3", base+3*60_000)
	if verified, err := e.svc.SweepVerified(ctx); err != nil || len(verified) != 1 {
		t.Fatalf("three clean scope runs must verify: %v %v", verified, err)
	}
	if got := defectState(t, e, "d1"); got != StateVerified {
		t.Fatalf("want verified, got %s", got)
	}
}

// --- the sweep: withinDays bound + queue surfacing -----------------------------

// The bound passing without N leaves the defect fixed and mints exactly
// one kind 'verify' queue row; dismissing it never re-mints on the same
// anchor; a re-fix (new anchor) may surface again.
func TestSweepWithinDaysBoundSurfacesOnce(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := time.Now().UnixMilli() - 20*24*60*60*1000 // bound passed

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	fixDefect(t, e, "d1", base)

	// Project policy: occurrence, N=3, withinDays=14 — no green runs at
	// all since the fix.
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES ('p1', 'resolution_policy', '{"mode":"occurrence","n":3,"withinDays":14}', 1, 'tester')`); err != nil {
		t.Fatal(err)
	}

	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("the bound must never silently flip: got %s", got)
	}
	if n := openVerifySuggestions(t, e); n != 1 {
		t.Fatalf("want exactly one open verify surfacing, got %d", n)
	}
	// Re-sweep: idempotent.
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if n := openVerifySuggestions(t, e); n != 1 {
		t.Fatalf("re-sweep must not re-mint, got %d", n)
	}

	// The queue row carries the human-decision copy.
	var msg string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT sample_message FROM triage_suggestions WHERE kind = 'verify' AND state = 'open'`).Scan(&msg); err != nil {
		t.Fatal(err)
	}
	if !contains(msg, "needs a human decision") {
		t.Fatalf("surfacing copy: %q", msg)
	}

	// Dismiss: stays fixed, no re-mint on this anchor.
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "", "", 50, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("queue listing: %v %d", err, len(items))
	}
	if err := e.svc.DismissSuggestion(ctx, "tester", "p1", items[0].ID, "keep waiting", DismissOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if n := openVerifySuggestions(t, e); n != 0 {
		t.Fatalf("dismissed surfacing re-minted, got %d", n)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("dismiss keeps the defect fixed, got %s", got)
	}

	// A re-fix moves the anchor: the bound (now relative to the NEW
	// fixed_at) has not passed yet — no re-surfacing.
	newFix := time.Now().UnixMilli() - 24*60*60*1000
	fixDefect(t, e, "d1", newFix)
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if n := openVerifySuggestions(t, e); n != 0 {
		t.Fatalf("new anchor within the bound must not surface, got %d", n)
	}
}

// Confirming a verify row verifies the defect (the human decision).
func TestSweepVerifyConfirmVerifies(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := time.Now().UnixMilli() - 20*24*60*60*1000

	seedDefect(t, e, "d1", "p1", "known")
	fixDefect(t, e, "d1", base)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('s1', 'd1', 'project', 'p1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES ('p1', 'resolution_policy', '{"withinDays":14}', 1, 'tester')`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "", "", 50, 0)
	if err != nil || len(items) != 1 {
		t.Fatalf("queue: %v %d", err, len(items))
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "tester", "p1", items[0].ID, "", "", "")
	if err != nil {
		t.Fatalf("confirm verify row: %v", err)
	}
	if out.DefectID != "d1" || defectState(t, e, "d1") != StateVerified {
		t.Fatalf("confirm must verify the defect: %+v %s", out, defectState(t, e, "d1"))
	}
	note := triageNote(t, e, "d1")
	if !contains(note, "human decision") {
		t.Fatalf("confirm note: %q", note)
	}
}

// --- the sweep: manual mode + the exemption ------------------------------------

// Manual never auto-verifies (and does not surface — no bound is set).
func TestSweepManualNeverVerifies(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	fixDefect(t, e, "d1", base)
	for i := 1; i <= 5; i++ {
		run := fmt.Sprintf("m%d", i)
		seedRun(t, e, run, base+int64(i)*60_000)
		seedResultOf(t, e, run+"r", run, "c1", "passed", 1, base+int64(i)*60_000)
	}
	if _, err := e.svc.SetGlobalResolutionPolicy(ctx, "admin", ResolutionPolicy{Mode: ModeManual}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("manual must never auto-verify, got %s", got)
	}
}

// THE LAW: a human reopen pins the exemption; automation never verifies
// that defect again until a human verifies or voids it.
func TestHumanReopenExemption(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")

	// fixed → verified by the streak, then a human reopens.
	fixDefect(t, e, "d1", base)
	for i := 1; i <= 3; i++ {
		run := fmt.Sprintf("h%d", i)
		seedRun(t, e, run, base+int64(i)*60_000)
		seedResultOf(t, e, run+"r", run, "c1", "passed", 1, base+int64(i)*60_000)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if defectState(t, e, "d1") != StateVerified {
		t.Fatal("precondition: verified")
	}
	if _, err := e.svc.Transition(ctx, "user:ada", "p1", "d1", StateKnown, "not actually fixed"); err != nil {
		t.Fatal(err)
	}
	var exempt int
	if err := e.d.Read.QueryRowContext(ctx, `SELECT verify_exempt FROM defects WHERE id = 'd1'`).Scan(&exempt); err != nil {
		t.Fatal(err)
	}
	if exempt != 1 {
		t.Fatal("a human reopen must pin verify_exempt")
	}

	// Re-fix by the human, then five green runs: STILL fixed (exempt).
	fixDefect(t, e, "d1", base+10*60_000)
	for i := 1; i <= 5; i++ {
		run := fmt.Sprintf("x%d", i)
		seedRun(t, e, run, base+int64(10+i)*60_000)
		seedResultOf(t, e, run+"r", run, "c1", "passed", 1, base+int64(10+i)*60_000)
	}
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("exempt defect must never auto-verify, got %s", got)
	}

	// A human verify clears the pin (the lifetime ended, by a human).
	if _, err := e.svc.Transition(ctx, "user:ada", "p1", "d1", StateKnown, "reopened again"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "user:ada", "p1", "d1", StateVerified, "verified by hand"); err != nil {
		t.Fatal(err)
	}
	if err := e.d.Read.QueryRowContext(ctx, `SELECT verify_exempt FROM defects WHERE id = 'd1'`).Scan(&exempt); err != nil {
		t.Fatal(err)
	}
	if exempt != 0 {
		t.Fatal("a human verify must clear the pin")
	}

	// The system's own recurrence reopen never pins: drive attachTx's
	// reopen (ActorSystem) on a verified defect inside one transaction.
	seedDefect(t, e, "d2", "p1", StateVerified)
	seedCase(t, e, "c2")
	seedRun(t, e, "sys1", base)
	seedResultOf(t, e, "sys1r", "sys1", "c2", "failed", 1, base)
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := e.svc.defectTx(ctx, tx, "p1", "d2")
	if err != nil {
		t.Fatal(err)
	}
	seq := ids.NewEventSequencer()
	if _, err := e.svc.attachTx(ctx, tx, seq, d2, "sys1r", "c2", "p1", "sys1", base, false, ActorSystem); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d2"); got != StateKnown {
		t.Fatalf("recurrence must reopen to known, got %s", got)
	}
	var exempt2 int
	if err := e.d.Read.QueryRowContext(ctx, `SELECT verify_exempt FROM defects WHERE id = 'd2'`).Scan(&exempt2); err != nil {
		t.Fatal(err)
	}
	if exempt2 != 0 {
		t.Fatal("the system's own reopen must never pin the exemption")
	}
}

// --- quietWindow compatibility -------------------------------------------------

// quietWindow mode keeps the legacy rule: scope defect quiet for D days
// verifies; the window comes from the POLICY's withinDays.
func TestSweepQuietWindowLegacyScopeRule(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	days := 7
	base := time.Now().UnixMilli() - int64(days)*24*60*60*1000

	seedDefect(t, e, "d1", "p1", "known")
	fixDefect(t, e, "d1", base)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('s1', 'd1', 'project', 'p1')`); err != nil {
		t.Fatal(err)
	}
	wd := days
	if _, err := e.svc.SetGlobalResolutionPolicy(ctx, "admin",
		ResolutionPolicy{Mode: ModeQuietWindow, WithinDays: &wd}); err != nil {
		t.Fatal(err)
	}
	// A failed result INSIDE the window (scope-matching): must block.
	seedRun(t, e, "bad", base+24*60*60*1000)
	seedCase(t, e, "c9")
	seedResultOf(t, e, "badr", "bad", "c9", "failed", 1, base+24*60*60*1000)
	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatal(err)
	}
	if got := defectState(t, e, "d1"); got != StateFixed {
		t.Fatalf("a scope-matching failure inside the window must block, got %s", got)
	}
	// Quiet past the window: verify.
	if _, err := e.d.Write.ExecContext(ctx, `DELETE FROM test_results WHERE id = 'badr'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx, `DELETE FROM testruns WHERE id = 'bad'`); err != nil {
		t.Fatal(err)
	}
	if verified, err := e.svc.SweepVerified(ctx); err != nil || len(verified) != 1 {
		t.Fatalf("quiet window must verify: %v %v", verified, err)
	}
	if got := defectState(t, e, "d1"); got != StateVerified {
		t.Fatalf("want verified, got %s", got)
	}
	note := triageNote(t, e, "d1")
	if !contains(note, "quietWindow policy") {
		t.Fatalf("quietWindow note must name the policy: %q", note)
	}
}

// --- helpers -------------------------------------------------------------------

func link(t *testing.T, e *consumerEnv, defectID, caseID string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, 1)`, defectID, caseID); err != nil {
		t.Fatalf("link %s→%s: %v", defectID, caseID, err)
	}
}

// triageNote reads the newest triage action row's note for a defect.
func triageNote(t *testing.T, e *consumerEnv, defectID string) string {
	t.Helper()
	var note string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT note FROM triage WHERE defect_id = ? ORDER BY created_at DESC, id DESC LIMIT 1`, defectID).Scan(&note); err != nil {
		t.Fatal(err)
	}
	return note
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestSweepOccurrencePartialRunNeutralThenVerify (review fix): partial
// exercises are NEUTRAL (no increment, no reset - design.md:30). The
// sequence partial -> green -> partial -> green -> green must verify at
// N=3 (the partials never break the streak).
func TestSweepOccurrencePartialRunNeutralThenVerify(t *testing.T) {
	e := newDefectsEnv(t)
	ctx := context.Background()
	base := int64(1_700_000_000_000)

	seedCase(t, e, "c1")
	seedCase(t, e, "c2")
	seedDefect(t, e, "d1", "p1", "known")
	link(t, e, "d1", "c1")
	link(t, e, "d1", "c2")
	fixDefect(t, e, "d1", base)

	seedRun(t, e, "r-p1", base+1_000)
	seedResultOf(t, e, "res-a1", "r-p1", "c1", "passed", 1, base+1_100)
	// r-p1 is PARTIAL (c1 only, c2 missing) - NEUTRAL

	seedRun(t, e, "r-g1", base+2_000)
	seedResultOf(t, e, "res-b1", "r-g1", "c1", "passed", 1, base+2_100)
	seedResultOf(t, e, "res-b2", "r-g1", "c2", "passed", 1, base+2_100)
	// r-g1 is full green - streak = 1

	seedRun(t, e, "r-p2", base+3_000)
	seedResultOf(t, e, "res-c2", "r-p2", "c2", "passed", 1, base+3_100)
	// r-p2 is PARTIAL (c2 only) - NEUTRAL (does NOT reset)

	seedRun(t, e, "r-g2", base+4_000)
	seedResultOf(t, e, "res-d1", "r-g2", "c1", "passed", 1, base+4_100)
	seedResultOf(t, e, "res-d2", "r-g2", "c2", "passed", 1, base+4_100)
	// r-g2 is full green - streak = 2

	seedRun(t, e, "r-g3", base+5_000)
	seedResultOf(t, e, "res-e1", "r-g3", "c1", "passed", 1, base+5_100)
	seedResultOf(t, e, "res-e2", "r-g3", "c2", "passed", 1, base+5_100)
	// r-g3 is full green - streak = 3 -> VERIFY

	if _, err := e.svc.SweepVerified(ctx); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	var state string
	if err := e.d.Read.QueryRowContext(ctx,
		"SELECT state FROM defects WHERE id = 'd1'").Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "verified" {
		t.Errorf("state = %q, want verified (3 consecutive full greens with neutral partials; N=3)", state)
	}
}
