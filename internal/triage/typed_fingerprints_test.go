package triage

// typed_fingerprints_test.go — the typed fingerprint world's law tests
// (openspec add-fingerprint-types): facts seeded per failing result
// (the millions bar), claims for EVERY stored type on every member
// gain (X7), the match_type flip changing MATCHING only (storage
// untouched, no backfill owed), the auto rule over stored types, the
// legacy policy mapping, the alternate-anchor related surface, and
// retention riding the results.

import (
	"context"
	"testing"
	"time"
)

// typedEnv drives the typed world through the consumer's own poll.
type typedEnv struct {
	matchEnv
}

func newTypedEnv(t *testing.T) *typedEnv {
	t.Helper()
	return &typedEnv{matchEnv: *newMatchEnv(t)}
}

// setPolicy writes/overwrites the project-plane policy row.
func (e *typedEnv) setPolicy(t *testing.T, project, json string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`, project, project, time.Now().UnixMilli()); err != nil {
		t.Fatalf("ensure project: %v", err)
	}
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 'test')
		 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`),
		project, ProjectFingerprintKey, json, time.Now().UnixMilli()); err != nil {
		t.Fatalf("set project policy: %v", err)
	}
}

// factsOf answers a result's stored (type, hash) rows.
func (e *typedEnv) factsOf(t *testing.T, resultID string) map[string]string {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(),
		`SELECT fp_type, hash FROM result_fingerprints WHERE result_id = ?`, resultID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var ty, h string
		if err := rows.Scan(&ty, &h); err != nil {
			t.Fatal(err)
		}
		out[ty] = h
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("facts of %s: %v", resultID, err)
	}
	return out
}

// claimsOf answers a defect's registry claims by type.
func (e *typedEnv) claimsOf(t *testing.T, project, defectID string) map[string]string {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(),
		`SELECT fp_type, fingerprint FROM defect_fingerprint_aliases WHERE project_id = ? AND defect_id = ?`,
		project, defectID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var ty, h string
		if err := rows.Scan(&ty, &h); err != nil {
			t.Fatal(err)
		}
		out[ty] = h
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("claims of %s: %v", defectID, err)
	}
	return out
}

// resultDefect answers a result's defect stamp ("" = none).
func (e *typedEnv) resultDefect(t *testing.T, resultID string) string {
	t.Helper()
	var d string
	_ = e.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE id = ?`, resultID).Scan(&d)
	return d
}

// TestFactsSeededPerFailingResult — THE MILLIONS BAR: a failing result
// carries exactly one row per registered SYNC type (the builtin four +
// the message detector's identity — the registry's answer, nothing
// more), a passing result carries none, and the rows are frozen
// (a re-poll writes nothing new).
func TestFactsSeededPerFailingResult(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "f1", "c1", "failed", "boom one", "at Case.c1 (x.ts:1)")
	e.poll(t)
	facts := e.factsOf(t, "f1")
	syncTypes := activeFloorOf(t, e.svc, "p1")
	if len(facts) != len(syncTypes) {
		t.Fatalf("failing result carries %d fact rows, want exactly %d (the ACTIVE sync set — the default [top, bottom] + the message backbone)",
			len(facts), len(syncTypes))
	}
	for _, ty := range syncTypes {
		if facts[ty] == "" {
			t.Fatalf("the %s fact is missing", ty)
		}
	}
	// the message detector's fact IS the historical m1 hash (the
	// domain-tag law: gen-0's tag is the legacy tag, byte-identical)
	cfg := DefaultSettings().Fingerprint
	if want := MessageKey(cfg, "failed", "boom one"); facts[FPTypeMessage] != want {
		t.Fatalf("message fact = %s, want the historical m1 hash %s", facts[FPTypeMessage], want)
	}
	// frozen at first write: the re-poll changes nothing
	e.poll(t)
	if again := e.factsOf(t, "f1"); len(again) != len(syncTypes) {
		t.Fatalf("re-poll changed the fact set: %d -> %d", len(syncTypes), len(again))
	}

	// a passing result never touches the table
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, message, trace, created_at)
		 VALUES (999, 'f2', 'l1', 'p1', 'c1', 'r.json', 2, 'passed', '', '', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if n := len(e.factsOf(t, "f2")); n != 0 {
		t.Fatalf("passing result carries %d fact rows, want 0", n)
	}

	// the unscoped top fact IS the historical v2 hash (byte-identical:
	// stored defects of the pre-typed world keep matching)
	if want := Fingerprint(cfg, "sk-c1", "failed", "boom one", "at Case.c1 (x.ts:1)"); facts[FPTypeTop] != want {
		t.Fatalf("top fact = %s, want the historical v2 hash %s", facts[FPTypeTop], want)
	}
}

// TestClaimsCoverEveryStoredType — X7's core: a defect gaining a member
// (the confirm mint, the tier-2 attach) writes one registry claim per
// EVERY stored type's hash of that member.
func TestClaimsCoverEveryStoredType(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r1", "c1", "failed", "boom claims", "at Case.c1 (x.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("no suggestion minted")
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	claims := e.claimsOf(t, "p1", out.DefectID)
	facts := e.factsOf(t, "r1")
	if len(claims) < len(activeFloorOf(t, e.svc, "p1")) {
		t.Fatalf("the confirm claimed %d type(s), want >= %d (every stored type)", len(claims), len(activeFloorOf(t, e.svc, "p1")))
	}
	for ty, h := range facts {
		if claims[ty] != h {
			t.Fatalf("the %s claim = %s, want the fact hash %s", ty, claims[ty], h)
		}
	}

	// the tier-2 attach path (the consumer) writes them too: a second
	// failure of the shape attaches and re-claims without churn
	e.seedResultFull(t, "r2", "c2", "failed", "boom claims", "at Case.c1 (x.ts:1)")
	e.poll(t)
	if got := e.resultDefect(t, "r2"); got != out.DefectID {
		t.Fatalf("the second failure attached to %s, want %s", got, out.DefectID)
	}
	if claims2 := e.claimsOf(t, "p1", out.DefectID); len(claims2) != len(claims) {
		t.Fatalf("same-shape re-attach churned the claim set: %d -> %d", len(claims), len(claims2))
	}
}

// TestMatchTypeFlipMatchesWithoutBackfill — THE FLIP TEST (the spec's
// anchor-flip scenario): a defect minted under top keeps attaching
// after the project flips to bottom — the every-type claims answer —
// while the STORED FACTS of every earlier result stay byte-identical
// (a flip changes matching only, never storage).
func TestMatchTypeFlipMatchesWithoutBackfill(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	msg := "boom flip"
	trace := "at Flip.Code.first (f.ts:1)\nat Flip.Code.second (f.ts:2)\nat Flip.Code.third (f.ts:3)\nat Flip.Code.root (f.ts:4)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	before := e.factsOf(t, "r1")
	if before[FPTypeTop] == before[FPTypeBottom] {
		t.Fatal("the fixture must differ across anchors")
	}
	if got := e.resultDefect(t, "r1"); got != out.DefectID {
		t.Fatalf("pre-flip attach = %s, want %s", got, out.DefectID)
	}

	// THE FLIP: top -> bottom, through the project plane.
	e.setPolicy(t, "p1", `{"match_type":"bottom"}`)

	// storage untouched: the earlier facts are byte-identical
	if after := e.factsOf(t, "r1"); !mapEq(after, before) {
		t.Fatalf("the flip must not rewrite stored facts: %v -> %v", before, after)
	}

	// matching moved: the same shape's next failure attaches to the SAME
	// defect through the bottom-type claim — no backfill, no new
	// suggestion, no over-split.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r2"); got != out.DefectID {
		t.Fatalf("post-flip attach = %s, want %s (the every-type claim answers under bottom)", got, out.DefectID)
	}
	if rows := e.openFingerprintSuggestion(t); rows != nil {
		t.Fatalf("the flip must not re-mint a suggestion for a claimed shape, got %s", rows.ID)
	}
}

func mapEq(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TestAutoRuleOverStoredTypes — the selector's auto: broken failures
// match under bottom, failed under top (the owner's ruling), and both
// answers live off the SAME stored facts.
func TestAutoRuleOverStoredTypes(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	// A broken failure of a shape mints under bottom when auto is set.
	e.setPolicy(t, "p1", `{"match_type":"auto"}`)
	msg := "conn refused"
	trace := "at Net.dial (n.ts:1)\nat Net.retry (n.ts:2)\nat Deep.root (d.ts:1)"
	e.seedResultFull(t, "r1", "c1", "broken", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("no suggestion minted under auto")
	}
	if sg.FpType != FPTypeBottom {
		t.Fatalf("auto + broken must mint under %s, got %s", FPTypeBottom, sg.FpType)
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// a failed result of a DIFFERENT shape mints under top
	e.seedResultFull(t, "r2", "c2", "failed", "boom failed", "at Case.c2 (x.ts:1)")
	e.poll(t)
	sg2 := e.openFingerprintSuggestion(t)
	if sg2 == nil || sg2.FpType != FPTypeTop {
		t.Fatalf("auto + failed must mint under %s, got %+v", FPTypeTop, sg2)
	}
	// the broken shape keeps attaching under auto (bottom claim)
	e.seedResultFull(t, "r3", "c3", "broken", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r3"); got != out.DefectID {
		t.Fatalf("auto broken re-attach = %s, want %s", got, out.DefectID)
	}
}

// TestLegacyPolicyMapsToType — a pre-typed policy row (case_scoped)
// still keys matching, now through the type vocabulary: the same
// failure in a second case is a DIFFERENT shape under case_top.
func TestLegacyPolicyMapsToType(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.setPolicy(t, "p1", `{"case_scoped":true}`)
	msg := "boom scoped"
	trace := "at Case.c1 (x.ts:1)\nat Deep.root (d.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil || sg.FpType != FPTypeCaseTop {
		t.Fatalf("case_scoped must mint under %s, got %+v", FPTypeCaseTop, sg)
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// the same shape in a SECOND case: a different case_top hash — the
	// scoped law (one defect per case+signature), now a typed answer.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r2"); got != "" {
		t.Fatalf("case-scoped: the second case must NOT attach to %s", got)
	}
	if sg2 := e.openFingerprintSuggestion(t); sg2 == nil {
		t.Fatal("case-scoped: the second case mints its own suggestion")
	}
	// and flipping the selector to the unscoped top merges the view: the
	// second case's failure now attaches to the defect (the top claim).
	e.setPolicy(t, "p1", `{"match_type":"top"}`)
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r3"); got != out.DefectID {
		t.Fatalf("unscoped flip: the third case must attach to %s, got %q", out.DefectID, got)
	}
}

// TestRelatedByAlternateAnchor — the defect detail's alternate-anchor
// query: two defects whose members share the RAISE CHAIN (bottom hash)
// while their top hashes differ surface as related — read-time,
// mergeable states only, hidden results contributing nothing.
func TestRelatedByAlternateAnchor(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	// 4 frames each, the SAME message; the LAST three frames (the
	// bottom window) are shared, the first (the top window's head)
	// differs — two top identities, one raise chain.
	common := "at Common.one (c1.ts:1)\nat Common.two (c2.ts:1)\nat Common.three (c3.ts:1)"
	traceA := "at A.first (a.ts:1)\n" + common
	traceB := "at B.first (b.ts:1)\n" + common
	e.seedResultFull(t, "ra1", "ca", "failed", "boom shared", traceA)
	e.seedResultFull(t, "rb1", "cb", "failed", "boom shared", traceB)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two open suggestions, got %d (%v)", len(items), err)
	}
	dA, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	dB, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[1].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if dA.Defect.Fingerprint == dB.Defect.Fingerprint {
		t.Fatal("the fixture must differ on the top anchor")
	}
	g, err := e.svc.RelatedByAlternateAnchor(ctx, "p1", dA.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	if g.FpType != FPTypeBottom {
		t.Fatalf("a top-minted defect queries the %s anchor, got %s", FPTypeBottom, g.FpType)
	}
	found := false
	for _, m := range g.Members {
		if m.ID == dB.DefectID {
			found = true
			if m.SharedHash == "" || m.FpType != FPTypeBottom {
				t.Fatalf("the member must name the shared typed hash: %+v", m)
			}
		}
	}
	if !found {
		t.Fatalf("the raise-chain sibling %s must surface, got %+v", dB.DefectID, g.Members)
	}

	// hidden results contribute nothing: hide the sibling's member and
	// the group empties (the visibility law).
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`UPDATE test_results SET hidden = 1 WHERE id = 'rb1'`)); err != nil {
		t.Fatal(err)
	}
	g2, err := e.svc.RelatedByAlternateAnchor(ctx, "p1", dA.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range g2.Members {
		if m.ID == dB.DefectID {
			t.Fatal("a hidden member's defect must not surface in the group")
		}
	}
}

// TestFactsRideResultRetention — task 5b: result_fingerprints rows are
// reclaimed with their results (the GC ladder's CASCADE; no
// facts-specific GC exists or is wanted).
func TestFactsRideResultRetention(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r1", "c1", "failed", "boom retention", "at Case.c1 (x.ts:1)")
	e.poll(t)
	if n := len(e.factsOf(t, "r1")); n == 0 {
		t.Fatal("the fixture result must carry facts")
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM test_results WHERE id = 'r1'`); err != nil {
		t.Fatal(err)
	}
	if n := len(e.factsOf(t, "r1")); n != 0 {
		t.Fatalf("retention must reclaim the facts with the result, %d rows left", n)
	}
}
