// fix-virtual-project-resolution (query plane): the surfaces that key
// rows by project but could not host projectWhere's compiled predicate
// now resolve through the scope's project id set (pscope.projectIDs) —
// the failure-census since-probe, the defect-grouped tree's confirmed
// links, and the RSQL typed-property registry. Before this change each
// bound the URL project directly: under a virtual id (which owns no
// runs, no defects, no registry rows) they answered since=0, defectless
// trees and degraded text comparisons — a virtual project that looked
// like a real one everywhere EXCEPT the surfaces named in the owner's
// ruling ("virtual projects should look like real projects that
// aggregate and filter their members' results").
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// vpResRun seeds one finished run with ONE failing latest result whose
// frozen message_key is key (the census identity), created at ts.
func vpResRun(t *testing.T, s *Service, project, run, key string, ts int64) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", run, err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		ON CONFLICT(id) DO NOTHING`, project, project)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`, run, project, "ref-"+run, ts, ts)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, ?)`,
		"case-"+run, project, "sk-"+run, "fn-"+run, "n-"+run, run, ts)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'failed', ?, ?, ?, ?, ?)`,
		"res-"+run, run, project, "case-"+run, "n-"+run, "fn-"+run, "boom line\nsecond", key, ts)
}

// TestVirtualFailureGroupsSince pins the since-probe's scope: the
// first occurrence walks the scope's project set — every EFFECTIVE
// member on a virtual read (the earliest across the aggregate), the
// project itself on a real read — and a non-member's earlier result is
// NEVER the answer (the member set is the boundary).
func TestVirtualFailureGroupsSince(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	ctx := context.Background()
	// One frozen failure key across three projects; gamma is NOT a
	// member and holds the globally earliest occurrence — it must lose
	// to the member set, not win it.
	const key = "failed:checkout timeout"
	vpResRun(t, s, "gamma", "g-early", key, 500)  // non-member, earliest overall
	vpResRun(t, s, "alpha", "a-first", key, 1000) // member, earliest IN scope
	vpResRun(t, s, "beta", "b-mid", key, 3000)    // member
	vpResRun(t, s, "alpha", "a-new", key, 5000)   // member, the queried run
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha"},
		VirtualMember{Project: "beta"}))

	groups, aerr := s.FailureGroups(ctx, model.DefaultOrgID, "vp_x", "a-new", 50, false)
	if aerr != nil {
		t.Fatalf("virtual census: %v", aerr)
	}
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1: %+v", len(groups), groups)
	}
	g := groups[0]
	if g.Count != 1 || g.Since != 1000 || g.SinceRun != "a-first" {
		t.Fatalf("virtual since = count %d since %d run %q, want the member set's earliest (a-first@1000, never gamma@500): %+v",
			g.Count, g.Since, g.SinceRun, g)
	}

	// The REAL project read keeps today's behavior exactly (the set is
	// [project]: alpha's own earliest).
	if groups, aerr = s.FailureGroups(ctx, model.DefaultOrgID, "alpha", "a-new", 50, false); aerr != nil {
		t.Fatalf("real census: %v", aerr)
	} else if groups[0].Since != 1000 || groups[0].SinceRun != "a-first" {
		t.Fatalf("real since: %+v", groups[0])
	}
	// beta's own read sees only beta's runs.
	if groups, aerr = s.FailureGroups(ctx, model.DefaultOrgID, "beta", "b-mid", 50, false); aerr != nil {
		t.Fatalf("beta census: %v", aerr)
	} else if groups[0].SinceRun != "b-mid" {
		t.Fatalf("beta since run: %+v", groups[0])
	}
}

// vpDefectSeed builds the defect-grouping fixture across members: run
// dgt-run in member "dgt" with results r1 (defect dfc_a) and r2
// (defectless), plus a defect in NON-member "other" linked to r2 — the
// member set must admit dgt's defect and exclude the foreign one.
func vpDefectSeed(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	for _, p := range []string{"dgt", "second", "other"} {
		must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, p, p)
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at, finished_at)
		VALUES ('dgt-run', 'dgt', 'ref-dg', 'finished', 'failed', 1, 2)`)
	for i := 1; i <= 2; i++ {
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'dgt', ?, 'full-name-hash', ?, ?, 'dgt-run', 1)`,
			vpCase(i), "sk-"+vpCase(i), "fn-"+vpCase(i), vpCase(i))
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (abs(random()), ?, 'dgt-run', 'dgt', ?, 'f.json', ?, 'failed', ?, ?, 1)`,
			vpRes(i), vpCase(i), i, "t"+vpRes(i), "fn"+vpRes(i))
	}
	must(`INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
		VALUES ('dfc_a', 'dgt', 'Failed: login matrix collapsed', 'known', 1, 1)`)
	must(`INSERT INTO defects (id, project_id, title, state, created_at, updated_at)
		VALUES ('dfc_foreign', 'other', 'a defect in a non-member project', 'known', 1, 1)`)
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('dfc_a', ?, 'dgt', ?, 'dgt-run', 1)`, vpRes(1), vpCase(1))
	// The occurrence row lives in dgt's run, but the DEFECT is
	// other-project: the member set excludes it exactly as the real
	// project's equality did.
	must(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
		VALUES ('dfc_foreign', ?, 'other', ?, 'dgt-run', 1)`, vpRes(2), vpCase(2))
}

func vpRes(i int) string  { return "res-vp-" + string(rune('0'+i)) }  //nolint:gosec // G115: i is the seed loop's index, 1 or 2 (vpDefectSeed's two cases and results), so '0'+i is a digit rune by construction (fix-lint-gosec, R-LG-1)
func vpCase(i int) string { return "case-vp-" + string(rune('0'+i)) } //nolint:gosec // G115: the same index, 1 or 2 (vpDefectSeed's loop), a digit rune by construction (fix-lint-gosec, R-LG-1)

// TestVirtualDefectTree pins the defect-grouped tree through a virtual
// id: the member project's confirmed defects group exactly as they do
// under the real URL (before the fix d.project_id = <vp> matched
// nothing — every row collapsed to a defectless leaf), and a
// non-member's defect still never groups.
func TestVirtualDefectTree(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	vpDefectSeed(t, s)
	ctx := context.Background()
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "dgt"},
		VirtualMember{Project: "second"}))

	res, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "vp_x", "dgt-run", TreeOpts{Group: "defect"})
	if aerr != nil {
		t.Fatalf("virtual defect tree: %v", aerr)
	}
	if len(res.Children) != 2 {
		t.Fatalf("children = %d, want dfc_a group + 1 defectless leaf: %+v", len(res.Children), res.Children)
	}
	grp, leaf := res.Children[0], res.Children[1]
	if grp.Type != "group" || grp.Key != "dfc_a" || grp.Name != "Failed: login matrix collapsed" {
		t.Fatalf("group child = %+v, want dfc_a under its title", grp)
	}
	if grp.Meta == nil || grp.Meta.Kind != "defect" || grp.Meta.State != "known" {
		t.Fatalf("dfc_a meta = %+v", grp.Meta)
	}
	if leaf.Type != "result" || leaf.Result == nil || leaf.Result.ID != vpRes(2) {
		t.Fatalf("leaf child = %+v, want r2 (its defect lives in a NON-member project)", leaf)
	}
	// The expansion resolves through the virtual id too.
	exp, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "vp_x", "dgt-run", TreeOpts{Group: "defect", Node: "dfc_a"})
	if aerr != nil {
		t.Fatalf("virtual defect expansion: %v", aerr)
	}
	if len(exp.Children) != 1 || exp.Children[0].Result.ID != vpRes(1) {
		t.Fatalf("dfc_a expansion = %+v", exp.Children)
	}
}

// vpTypedRun seeds one finished run with a numeric property (no
// message_key — the census is not under test here).
func vpTypedRun(t *testing.T, s *Service, project, run, key, value string, ts int64) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", run, err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		ON CONFLICT(id) DO NOTHING`, project, project)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_passed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'passed', ?, ?, 1, 1)`, run, project, "ref-"+run, ts, ts)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value) VALUES (?, ?, ?, 'file', ?)`, run, key, value, model.PropNumProjection(value))
}

// vpConfirmKey confirms a property key's type in one project (the
// project row is ensured first — property_keys carries the FK).
func vpConfirmKey(t *testing.T, s *Service, project, key, typ string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
			ON CONFLICT(id) DO NOTHING`), project, project); err != nil {
		t.Fatalf("seed project %s: %v", project, err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO property_keys (project_id, key, type, status, updated_at) VALUES (?, ?, ?, 'confirmed', 1)`),
		project, key, typ); err != nil {
		t.Fatalf("confirm %s/%s: %v", project, key, err)
	}
}

// TestVirtualTypedProps pins the RSQL typed-property registry through a
// virtual id: the typed semantics are the UNION of the members'
// confirmed keys (first member wins a key typed differently in two
// members — stored member order is the deterministic tie-break).
// Before the fix the registry read property_keys of the VIRTUAL id
// (empty) and every confirmed comparison silently degraded to text.
func TestVirtualTypedProps(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	// alpha confirms build.number=int; its runs carry 10 and 9 — the
	// pair where text and numeric orderings DISAGREE ('10' < '9' as
	// text, 10 > 9 numeric).
	vpConfirmKey(t, s, "alpha", "build.number", "int")
	vpTypedRun(t, s, "alpha", "a-ten", "build.number", "10", 3000)
	vpTypedRun(t, s, "alpha", "a-nine", "build.number", "9", 2000)
	// beta confirms build.suite=text (a registry only the union sees).
	vpConfirmKey(t, s, "beta", "build.suite", "text")
	vpTypedRun(t, s, "beta", "b-smoke", "build.suite", "smoke", 1000)
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha"},
		VirtualMember{Project: "beta"}))

	// Numeric semantics held: =gt=9 matches ONLY the 10 run (a text
	// comparison would match NOTHING — '10' sorts before '9').
	got := vListIDs(t, s, "vp_x", "build.number=gt=9")
	wantIDs(t, got, "a-ten")
	// The second member's confirmed key is in the union: equality
	// filters by it under the virtual URL.
	wantIDs(t, vListIDs(t, s, "vp_x", "build.suite==smoke"), "b-smoke")

	// Real reads keep today's behavior (alpha's own registry).
	wantIDs(t, vListIDs(t, s, "alpha", "build.number=gt=9"), "a-ten")

	// Deterministic conflict resolution: beta ALSO confirms
	// build.number — as text. The stored member order [alpha, beta]
	// keeps alpha's int semantics; the reversed scope [beta, alpha]
	// takes beta's text semantics (both orders are stable, never a mix).
	vpConfirmKey(t, s, "beta", "build.number", "text")
	wantIDs(t, vListIDs(t, s, "vp_x", "build.number=gt=9"), "a-ten")
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "beta"},
		VirtualMember{Project: "alpha"}))
	wantIDs(t, vListIDs(t, s, "vp_x", "build.number=gt=9"))
}

// TestVirtualPurgeTombstone pins the compare lane's purged-run marker
// through a virtual id: a member's tombstone is known-gone under the
// virtual URL too (the helper extraction from runPurgeTombstoned's
// inline expansion — same behavior, one seam).
func TestVirtualPurgeTombstone(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	ctx := context.Background()
	vpResRun(t, s, "alpha", "a-gone", "failed:gone", 1000)
	vpResRun(t, s, "beta", "b-live", "failed:live", 2000)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at) VALUES (?, ?, 1)`),
		"a-gone", "alpha"); err != nil {
		t.Fatal(err)
	}
	withVirtual(t, s, vpScope("vp_x",
		VirtualMember{Project: "alpha"},
		VirtualMember{Project: "beta"}))
	sc, aerr := s.resolveScope(ctx, model.DefaultOrgID, "vp_x")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if !s.runPurgeTombstoned(ctx, sc, "a-gone") {
		t.Fatal("member tombstone not seen through the virtual scope")
	}
	if s.runPurgeTombstoned(ctx, sc, "b-live") {
		t.Fatal("live member run reported purged")
	}
}
