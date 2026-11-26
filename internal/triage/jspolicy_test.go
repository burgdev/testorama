package triage

// jspolicy_test.go — THE POLICY-SAVE HOOK + PLANE GRAMMAR oracles
// (openspec add-js-detector-runtime, task 7): every js:* entry of a
// saved policy resolves against the detectors table in the SAVING
// plane's org; the tier grammar holds (the instance plane rejects js:*
// outright, the org plane lists js:g.* only, the space plane js:g.* and
// js:s.*, the project plane js:g.*, js:s.* and its OWN js:p.*); the
// cross-org enable is the honest 400; and the resolution is TABLE-BASED —
// it runs identically with the kill switch off.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// wantPolicy400 asserts the hook's honest 400 and names a needle.
func wantPolicy400(t *testing.T, err error, needle string) {
	t.Helper()
	var api *ingest.APIError
	if !errors.As(err, &api) || api.Status != 400 {
		t.Fatalf("want a 400 APIError naming %q, got %v", needle, err)
	}
	if !strings.Contains(api.Message, needle) {
		t.Fatalf("the 400 must name %q, got %q", needle, api.Message)
	}
}

func TestJSPolicySaveHookGrammarAndResolution(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgA, orgB := jsOrgDefault, "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addSpace(t, "spc1", orgA)
	e.addSpace(t, "spc2", orgA)
	e.addProjectIn(t, "p1", orgA, "") // ungrouped at first
	e.addProjectIn(t, "q1", orgA, "")
	e.addProjectIn(t, "qb", orgB, "")
	e.addJSDetector(t, orgA, JSTierOrg, orgA, "gshared")
	e.addJSDetector(t, orgA, JSTierSpace, "spc1", "sone")
	e.addJSDetector(t, orgA, JSTierSpace, "spc2", "stwo")
	e.addJSDetector(t, orgA, JSTierProject, "p1", "pone")
	e.addJSDetector(t, orgA, JSTierProject, "q1", "qone")
	e.addJSDetector(t, orgB, JSTierOrg, orgB, "foreign")
	// The runtime is OFF throughout (DefaultSettings) — the hook is
	// table-based and never consults the switch.

	// (1) THE INSTANCE PLANE rejects every js:* — the operator planes' law
	inst := PolicyVantage{Plane: PolicyPlaneInstance}
	for _, p := range []FingerprintPolicy{
		{Enabled: []string{"top", "bottom", "js:g.gshared"}},
		{Primary: "js:g.gshared", Enabled: []string{"top", "bottom"}},
		{Suggest: []string{"js:g.gshared"}},
		{MatchType: "js:g.gshared"},
		{PluginTypes: []string{"js:g.gshared"}},
	} {
		wantPolicy400(t, e.svc.CheckJSPolicy(ctx, inst, p), "operator planes")
	}
	if err := e.svc.CheckJSPolicy(ctx, inst, FingerprintPolicy{Enabled: []string{"top", "bottom", "plugin:a"}}); err != nil {
		t.Fatalf("a js-free instance policy passes the hook: %v", err)
	}
	// the instance plane's own write refuses too
	_, err := e.svc.SetGlobalFingerprintPolicy(ctx, "t", FingerprintPolicy{Enabled: []string{"top", "bottom", "js:g.gshared"}})
	wantPolicy400(t, err, "operator planes")

	// (2) THE ORG PLANE lists js:g.* only — and only ITS OWN rows
	org := PolicyVantage{Plane: PolicyPlaneOrg, Org: orgA}
	if err := e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:g.gshared"}, Primary: "js:g.gshared"}); err != nil {
		t.Fatalf("the org's own js:g resolves: %v", err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"top", "js:s.sone"}}), "the org plane may name js:g.* only")
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"top", "js:p.pone"}}), "the org plane may name js:g.* only")
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"top", "js:g.foreign"}}), "js:g.foreign")
	// org B's vantage resolves org B's row
	if err := e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneOrg, Org: orgB}, FingerprintPolicy{Enabled: []string{"js:g.foreign"}}); err != nil {
		t.Fatalf("org B's own row resolves on org B's plane: %v", err)
	}

	// (3) THE SPACE PLANE lists js:g.* and js:s.* — the plane's OWN space
	spc := PolicyVantage{Plane: PolicyPlaneSpace, Org: orgA, Space: "spc1"}
	if err := e.svc.CheckJSPolicy(ctx, spc, FingerprintPolicy{Enabled: []string{"js:g.gshared", "js:s.sone"}}); err != nil {
		t.Fatalf("the space's js:g + its own js:s resolve: %v", err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, spc, FingerprintPolicy{Enabled: []string{"js:p.pone"}}), "the space plane may name js:g.* and js:s.*")
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, spc, FingerprintPolicy{Enabled: []string{"js:s.stwo"}}), "js:s.stwo") // another space's row

	// (4) THE PROJECT PLANE lists js:g.*, js:s.* (its CURRENT space) and its OWN js:p.*
	prj := PolicyVantage{Plane: PolicyPlaneProject, Org: orgA, Project: "p1"}
	if err := e.svc.CheckJSPolicy(ctx, prj, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:g.gshared", "js:p.pone"}}); err != nil {
		t.Fatalf("the project's js:g + its own js:p resolve: %v", err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, prj, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:s.sone"}}), "js:s.sone") // ungrouped: no space plane
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE projects SET space_id = 'spc1' WHERE id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.CheckJSPolicy(ctx, prj, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:s.sone"}}); err != nil {
		t.Fatalf("grouped into spc1, the space's js:s resolves on the project plane: %v", err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, prj, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:p.qone"}}), "its own js:p.*") // another project's js:p

	// (5) THE CROSS-ORG 400: org B's project plane names org A's slug —
	// nothing resolves, nothing executes
	qb := PolicyVantage{Plane: PolicyPlaneProject, Org: orgB, Project: "qb"}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, qb, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:g.gshared"}}), "js:g.gshared")
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, qb, FingerprintPolicy{Enabled: []string{"top", "bottom", "js:p.pone"}}), "js:p.pone")

	// (6) THE ROLE LAW: a js detector is primary — never a suggest entry
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Suggest: []string{"js:g.gshared"}}), "primary-role")

	// (7) the legacy spellings ride the same hook
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{MatchType: "js:g.foreign"}), "js:g.foreign")
	if err := e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{PluginTypes: []string{"js:g.gshared"}}); err != nil {
		t.Fatalf("a lawful legacy plugin_types entry passes: %v", err)
	}

	// (8) the entry list, in a stable order, both spellings
	got := JSPolicyEntries(FingerprintPolicy{Primary: "js:g.a", MatchType: "js:g.b", Suggest: []string{"message", "js:g.c"},
		Enabled: []string{"top", "js:g.d"}, PluginTypes: []string{"plugin:x", "js:g.e"}})
	want := []JSPolicyEntry{{"primary", "js:g.a"}, {"match_type", "js:g.b"}, {"suggest", "js:g.c"}, {"enabled", "js:g.d"}, {"plugin_types", "js:g.e"}}
	if len(got) != len(want) {
		t.Fatalf("entries = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entries[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}

	// (9) nothing to resolve / no saving org / a nil service: the hook is silent
	var none *Service
	if err := none.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"js:g.gshared"}}); err != nil {
		t.Fatalf("a nil service answers nothing: %v", err)
	}
	// no saving org stamped: the PLANE'S ENTITY names it (an instance-scoped
	// principal carries no stamp on the space plane) — an existing project
	// resolves through its own org; an unknown one stays the shape
	// validation's business
	if err := e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneProject, Project: "p1"}, FingerprintPolicy{Enabled: []string{"js:g.gshared"}}); err != nil {
		t.Fatalf("an unstamped vantage derives the project's org and resolves: %v", err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneProject, Project: "p1"}, FingerprintPolicy{Enabled: []string{"js:g.foreign"}}), "js:g.foreign")
	if err := e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneSpace, Space: "spc1"}, FingerprintPolicy{Enabled: []string{"js:s.sone"}}); err != nil {
		t.Fatalf("an unstamped space vantage derives the space's org: %v", err)
	}
	if err := e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneProject, Project: "no-such-project"}, FingerprintPolicy{Enabled: []string{"js:g.gshared"}}); err != nil {
		t.Fatalf("an unknown plane entity names no org: the shape validation is the plane's own: %v", err)
	}
	if err := e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"top", "bottom"}}); err != nil {
		t.Fatalf("a js-free policy passes: %v", err)
	}

	// (10) a soft-deleted row does not resolve
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE js_detectors SET deleted_at = ? WHERE slug = 'gshared' AND org_id = ?`, nowMillis(), orgA); err != nil {
		t.Fatal(err)
	}
	wantPolicy400(t, e.svc.CheckJSPolicy(ctx, org, FingerprintPolicy{Enabled: []string{"js:g.gshared"}}), "js:g.gshared")
}

// TestJSPolicySaveHookIsTableBasedNotRuntimeBased — the same save under
// the kill switch ON answers exactly as OFF: the resolution reads the
// detectors table, never the runtime.
func TestJSPolicySaveHookIsTableBasedNotRuntimeBased(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	orgA, orgB := jsOrgDefault, "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addProjectIn(t, "qb", orgB, "")
	e.addJSDetector(t, orgA, JSTierOrg, orgA, "mine") // org A's row only
	qb := PolicyVantage{Plane: PolicyPlaneProject, Org: orgB, Project: "qb"}
	p := FingerprintPolicy{Enabled: []string{"top", "bottom", "js:g.mine"}}

	offErr := e.svc.CheckJSPolicy(ctx, qb, p)
	wantPolicy400(t, offErr, "js:g.mine")
	e.svc.jsDetectorsOn = func() bool { return true }
	onErr := e.svc.CheckJSPolicy(ctx, qb, p)
	wantPolicy400(t, onErr, "js:g.mine")
	var a, b *ingest.APIError
	if !errors.As(offErr, &a) || !errors.As(onErr, &b) || a.Message != b.Message || a.Code != b.Code {
		t.Fatalf("the off-switch save must 400 IDENTICALLY: off=%v on=%v", offErr, onErr)
	}
	// and a lawful entry resolves the same way too (no live row → 400; live → nil)
	e.addJSDetector(t, orgB, JSTierOrg, orgB, "mine")
	if err := e.svc.CheckJSPolicy(ctx, qb, p); err != nil {
		t.Fatalf("org B's own row resolves with the switch on: %v", err)
	}
}
