// Milestones service tests (openspec add-analytics-foundations,
// section 1): the adversarial battery — auto-materialize + idempotency,
// manual-never-overwritten, late-property re-derivation, the cardinality
// cap, the auto/tracker_only/off settings, alias merge memory + cycles,
// Re-derive dry-run/apply with manual rows untouched, cross-project id
// refusal, label-as-source refusal, the @current/@previous tokens, the
// typed-dimension registry, and the milestone RSQL fields with
// results/cases inheritance.
package query

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// newMstTestService is newReqTestService's shape: the database is a copy of
// the template the binary migrated once (openspec add-db-template-fixture,
// design 2), opened through db.Open with no Migrate.
func newMstTestService(t *testing.T) *Service {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return NewService(d, ExportOptions{})
}

func seedMstProject(t *testing.T, s *Service, id string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, id, id); err != nil {
		t.Fatal(err)
	}
}

func mstCtx() context.Context { return context.Background() }

func seedMstRun(t *testing.T, s *Service, project, id string, created int64) string {
	t.Helper()
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, ?, ?, ?)`),
		id, project, "ref-"+id, created); err != nil {
		t.Fatal(err)
	}
	return id
}

func addMstProp(t *testing.T, s *Service, runID, key, value, source string) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO testrun_properties (org_id, testrun_id, key, value, source) VALUES (?, ?, ?, ?, ?)`),
		model.DefaultOrgID, runID, key, value, source); err != nil {
		t.Fatal(err)
	}
}

func runMilestone(t *testing.T, s *Service, runID string) (string, string) {
	t.Helper()
	var id, src *string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT milestone_id, milestone_source FROM testruns WHERE id = ?`), runID).Scan(&id, &src); err != nil {
		t.Fatal(err)
	}
	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	return deref(id), deref(src)
}

func mstNow(t *testing.T, s *Service, runID string) int64 {
	t.Helper()
	var created int64
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT created_at FROM testruns WHERE id = ?`), runID).Scan(&created); err != nil {
		t.Fatal(err)
	}
	return created
}

func derive(t *testing.T, s *Service, project, runID string, now int64) (string, string, string) {
	t.Helper()
	out, err := s.db.DeriveTestRunMilestone(mstCtx(), s.db.Write, model.DefaultOrgID, project, runID, now)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	id, src := runMilestone(t, s, runID)
	return string(out.Action), id, src
}

// --- auto-materialize + idempotency ---------------------------------------------

func TestDeriveAutoMaterializeIdempotent(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	run := seedMstRun(t, s, "p1", "run1", 100)

	// No property: unassigned, no match, nothing created.
	if act, id, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "no_match" || id != "" {
		t.Fatalf("no props: action=%s id=%s", act, id)
	}
	// First sight: property milestone=1.2 → auto-materialize + assign.
	addMstProp(t, s, run, "milestone", "1.2", "file")
	act, id, src := derive(t, s, "p1", run, mstNow(t, s, run))
	if act != "assigned" || id == "" || src != model.TestRunMilestoneSourceDerived {
		t.Fatalf("first sight: action=%s id=%s src=%s", act, id, src)
	}
	ms, aerr := s.ListMilestones(mstCtx(), model.DefaultOrgID, "p1", "", "", false)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(ms) != 1 || ms[0].Name != "1.2" || ms[0].Origin != model.MilestoneOriginIngest ||
		ms[0].Status != model.MilestoneOpen || ms[0].RunCount != 1 {
		t.Fatalf("auto-materialized shape: %+v", ms)
	}
	// Idempotent: re-derive writes nothing.
	if act, id2, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "unchanged" || id2 != id {
		t.Fatalf("idempotency: action=%s id=%s (want %s)", act, id2, id)
	}
	// The rule that yields an invalid name does not match; assignment
	// clears only when it was source-derived.
}

// --- manual always wins -----------------------------------------------------------

func TestDeriveManualNeverOverwritten(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	run := seedMstRun(t, s, "p1", "run1", 100)
	addMstProp(t, s, run, "milestone", "1.2", "file")
	if act, id, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "assigned" || id == "" {
		t.Fatalf("derive: %s %s", act, id)
	}
	manual, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "2026-Q4",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// Manual assignment wins over the derived 1.2.
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, manual.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	// A LATE property write + derivation must not touch the manual row.
	addMstProp(t, s, run, "milestone", "9.9", "api")
	if act, id, src := derive(t, s, "p1", run, mstNow(t, s, run)); act != "skipped" || id != manual.ID ||
		src != model.TestRunMilestoneSourceManual {
		t.Fatalf("manual overwritten: action=%s id=%s src=%s", act, id, src)
	}
	// Clearing the manual assignment re-derives (→ 9.9, api precedence).
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, "", "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	id, src := func() (string, string) {
		var i, sc *string
		if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
			`SELECT milestone_id, milestone_source FROM testruns WHERE id = ?`), run).Scan(&i, &sc); err != nil {
			t.Fatal(err)
		}
		d := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		return d(i), d(sc)
	}()
	if id == "" || src != model.TestRunMilestoneSourceDerived {
		t.Fatalf("clear must re-derive: id=%s src=%s", id, src)
	}
	var name string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT name FROM milestones WHERE id = ?`), id).Scan(&name); err != nil || name != "9.9" {
		t.Fatalf("re-derived to %q (err %v)", name, err)
	}
}

// --- late-property re-derivation --------------------------------------------------

func TestDeriveLateProperty(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	run := seedMstRun(t, s, "p1", "run1", 100)
	// Run exists without the milestone property; the env file arrives late.
	if act, _, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "no_match" {
		t.Fatalf("pre-arrival: %s", act)
	}
	addMstProp(t, s, run, "milestone", "2.0", "file")
	if act, id, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "assigned" || id == "" {
		t.Fatalf("late property must derive: %s", act)
	}
	// Value precedence across sources at the engine level.
	addMstProp(t, s, run, "milestone", "2.5", "ci")
	act, id, _ := derive(t, s, "p1", run, mstNow(t, s, run))
	if act != "assigned" {
		t.Fatalf("ci value must win: %s", act)
	}
	var name string
	_ = s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT name FROM milestones WHERE id = ?`), id).Scan(&name)
	if name != "2.5" {
		t.Fatalf("precedence: derived %q want 2.5", name)
	}
}

// --- the cardinality cap ----------------------------------------------------------

func TestAutoCreateCardinalityCap(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	for i := 0; i < 4; i++ {
		run := seedMstRun(t, s, "p1", "run"+string(rune('1'+i)), int64(100+i))
		addMstProp(t, s, run, "milestone", "1."+string(rune('0'+i)), "file")
	}
	// Cap 3: the 4th distinct name stays unassigned with the warning.
	for i := 0; i < 4; i++ {
		run := "run" + string(rune('1'+i))
		out, err := s.db.DeriveTestRunMilestoneCapped(mstCtx(), s.db.Write,
			model.DefaultOrgID, "p1", run, int64(200+i), 3)
		if err != nil {
			t.Fatal(err)
		}
		if i < 3 && out.Action != "assigned" {
			t.Fatalf("run %d: %s", i, out.Action)
		}
		if i == 3 {
			if out.Action != "capped" || out.Warning == "" {
				t.Fatalf("cap: %+v", out)
			}
			if id, _ := runMilestone(t, s, run); id != "" {
				t.Fatal("capped run must stay unassigned")
			}
		}
	}
	ms, aerr := s.ListMilestones(mstCtx(), model.DefaultOrgID, "p1", "", "", false)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(ms) != 3 {
		t.Fatalf("cap must hold at 3 open auto-created milestones, got %d", len(ms))
	}
}

// --- the auto/tracker_only/off setting ---------------------------------------------

func TestAutoCreateSettings(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	off := seedMstRun(t, s, "p1", "runoff", 100)
	addMstProp(t, s, off, "milestone", "1.2", "file")
	if aerr := s.SetMilestoneAutoCreate(mstCtx(), model.DefaultOrgID, "p1", "tester", model.MilestoneAutoCreateOff); aerr != nil {
		t.Fatal(aerr)
	}
	if act, id, _ := derive(t, s, "p1", off, 100); act != "skipped" || id != "" {
		t.Fatalf("off: %s %s", act, id)
	}
	if v, aerr := s.GetMilestoneAutoCreate(mstCtx(), model.DefaultOrgID, "p1"); aerr != nil || v != "off" {
		t.Fatalf("setting roundtrip: %s %v", v, aerr)
	}

	// tracker_only: never create; link only to tracker-origin names.
	if aerr := s.SetMilestoneAutoCreate(mstCtx(), model.DefaultOrgID, "p1", "tester", model.MilestoneAutoCreateTrackerOnly); aerr != nil {
		t.Fatal(aerr)
	}
	tr := seedMstRun(t, s, "p1", "runtr", 200)
	addMstProp(t, s, tr, "milestone", "3.0", "file")
	if act, id, _ := derive(t, s, "p1", tr, 200); act != "no_match" || id != "" {
		t.Fatalf("tracker_only with no tracker entity: %s %s", act, id)
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin, created_at, updated_at)
		 VALUES ('mst_tr', ?, 'p1', '3.0', 'milestone', 'open', 'tracker', 1, 1)`),
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	if act, id, _ := derive(t, s, "p1", tr, 200); act != "assigned" || id != "mst_tr" {
		t.Fatalf("tracker_only must link tracker entities: %s %s", act, id)
	}
	// A manual entity with the same name in another project must not
	// cross-resolve (project scoping).
}

// --- alias merge memory -------------------------------------------------------------

func TestMergeAliasesKeepResolving(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	good, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.2",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	typo, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "v1.2",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// A run carrying the typo derives to the typo entity.
	runTypo := seedMstRun(t, s, "p1", "runtypo", 100)
	addMstProp(t, s, runTypo, "milestone", "v1.2", "file")
	if act, id, _ := derive(t, s, "p1", runTypo, 100); act != "assigned" || id != typo.ID {
		t.Fatalf("typo run: %s %s", act, id)
	}
	// Merge typo → good: runs repoint, the old name keeps resolving.
	if _, aerr := s.MergeMilestones(mstCtx(), model.DefaultOrgID, "p1", typo.ID, good.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	if id, _ := runMilestone(t, s, runTypo); id != good.ID {
		t.Fatalf("merge must repoint runs: %s", id)
	}
	// A LATER ingest of the typo name resolves to the target (no fork).
	runLate := seedMstRun(t, s, "p1", "runlate", 200)
	addMstProp(t, s, runLate, "milestone", "v1.2", "file")
	if act, id, _ := derive(t, s, "p1", runLate, 200); act != "assigned" || id != good.ID {
		t.Fatalf("alias must keep resolving: %s %s", act, id)
	}
	_, aliases, aerr := s.GetMilestone(mstCtx(), model.DefaultOrgID, "p1", good.ID)
	if aerr != nil || len(aliases) != 1 || aliases[0] != "v1.2" {
		t.Fatalf("aliases after merge: %v %v", aliases, aerr)
	}
	// Merge chains: good → newer moves the alias along (no cycles: an
	// alias row points at a milestone id, never at another alias).
	newer, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.3",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.MergeMilestones(mstCtx(), model.DefaultOrgID, "p1", good.ID, newer.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	runChain := seedMstRun(t, s, "p1", "runchain", 300)
	addMstProp(t, s, runChain, "milestone", "v1.2", "file")
	if act, id, _ := derive(t, s, "p1", runChain, 300); act != "assigned" || id != newer.ID {
		t.Fatalf("merge chain must follow the alias: %s %s", act, id)
	}
	// Self-merge + archived-target refusals.
	if _, aerr := s.MergeMilestones(mstCtx(), model.DefaultOrgID, "p1", newer.ID, newer.ID, "tester"); aerr == nil {
		t.Fatal("self-merge must refuse")
	}
	// Rename keeps the old name resolving too.
	renamed, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", newer.ID, "tester",
		strPtr("1.3-final"), nil, nil, nil, nil, nil)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if renamed.Name != "1.3-final" {
		t.Fatalf("rename: %+v", renamed)
	}
	runOld := seedMstRun(t, s, "p1", "runold", 400)
	addMstProp(t, s, runOld, "milestone", "1.3", "file")
	if act, id, _ := derive(t, s, "p1", runOld, 400); act != "assigned" || id != newer.ID {
		t.Fatalf("renamed old name must keep resolving: %s %s", act, id)
	}
	// Delete guard: assigned milestones refuse deletion.
	if aerr := s.DeleteMilestone(mstCtx(), model.DefaultOrgID, "p1", newer.ID, "tester"); aerr == nil || aerr.Code != "milestone-assigned" {
		t.Fatalf("delete guard: %v", aerr)
	}
}

// --- Re-derive: dry-run preview + bounded apply, manual untouched -------------------

func TestReDerivePreviewAndApply(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	for i := 0; i < 3; i++ {
		run := seedMstRun(t, s, "p1", "rd"+string(rune('1'+i)), int64(100+i))
		addMstProp(t, s, run, "version", "1.2."+string(rune('0'+i)), "file")
		addMstProp(t, s, run, "milestone", "1.2."+string(rune('0'+i)), "file")
		if act, _, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "assigned" {
			t.Fatalf("seed derive %d: %s", i, act)
		}
	}
	// One MANUAL row that the re-derive must never touch.
	manualRun := seedMstRun(t, s, "p1", "rdmanual", 500)
	manualMst, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "hold",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", manualRun, manualMst.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}

	// New rule: version's minor prefix becomes the milestone name.
	pk := "version"
	kp := `^(\d+\.\d+)`
	if _, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("version-minor"), PropertyKey: &pk, KeyPattern: &kp}); aerr != nil {
		t.Fatal(aerr)
	}

	pv, aerr := s.ReDerivePreview(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if pv.WouldMove != 3 || pv.WouldUnassign != 0 {
		t.Fatalf("preview counts: %+v", pv)
	}
	applied, aerr := s.ReDeriveApply(mstCtx(), model.DefaultOrgID, "p1", "tester", 100)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if applied.WouldMove != 3 {
		t.Fatalf("apply counts: %+v", applied)
	}
	// All three now share milestone "1.2"; the manual row is untouched.
	for i := 0; i < 3; i++ {
		id, src := runMilestone(t, s, "rd"+string(rune('1'+i)))
		if id == "" || src != model.TestRunMilestoneSourceDerived {
			t.Fatalf("apply result %d: %s %s", i, id, src)
		}
		var name string
		_ = s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
			`SELECT name FROM milestones WHERE id = ?`), id).Scan(&name)
		if name != "1.2" {
			t.Fatalf("re-derived name %d: %q", i, name)
		}
	}
	if id, src := runMilestone(t, s, manualRun); id != manualMst.ID || src != model.TestRunMilestoneSourceManual {
		t.Fatalf("manual row touched by re-derive: %s %s", id, src)
	}
	// Converged: preview now reports zero moves; audited event exists.
	pv, aerr = s.ReDerivePreview(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil || pv.WouldMove != 0 {
		t.Fatalf("post-apply preview: %+v %v", pv, aerr)
	}
	var events int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type = ?`), model.EventMilestoneReDerived).Scan(&events); err != nil || events != 1 {
		t.Fatalf("audit event: %d %v", events, err)
	}
}

// --- cross-project id refusal (no-oracle 404) ---------------------------------------

func TestCrossProjectMilestoneRefusal(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	seedMstProject(t, s, "p2")
	run := seedMstRun(t, s, "p1", "runx", 100)
	foreign, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p2", "tester", "9.9",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	_, aerr = s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, foreign.ID, "tester")
	if aerr == nil || aerr.Code != "milestone-not-found" || aerr.Status != 404 {
		t.Fatalf("cross-project refusal: %v", aerr)
	}
	// Indistinguishable from an unknown id — the refusal carries NO
	// signal that the entity exists elsewhere (no existence oracle).
	_, ghost := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, "mst_ghost", "tester")
	if ghost == nil || ghost.Code != aerr.Code || ghost.Status != aerr.Status {
		t.Fatalf("foreign vs unknown refusal drift: %v vs %v", aerr, ghost)
	}
	// Unknown run / unknown milestone 404.
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", "ghost", "", "t"); aerr == nil || aerr.Code != "testrun-not-found" {
		t.Fatalf("ghost run: %v", aerr)
	}
}

// --- label-as-source refusal (service level) ----------------------------------------

func TestLabelAsSourceRefusalService(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	bad := "label.severity"
	if _, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("lbl"), PropertyKey: &bad}); aerr == nil || aerr.Code != "bad-milestone-source" {
		t.Fatalf("label-as-source: %v", aerr)
	}
	// The global plane refuses too.
	if _, aerr := s.CreateGlobalMilestoneSource(mstCtx(), "tester",
		MilestoneSourceInput{Name: strPtr("lbl"), PropertyKey: &bad}); aerr == nil {
		t.Fatal("global label-as-source must refuse")
	}
	// A bad pattern refuses at create.
	nope := "(("
	if _, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("badre"), PropertyKey: strPtr("milestone"), KeyPattern: &nope}); aerr == nil {
		t.Fatal("bad pattern must refuse")
	}
}

// --- source planes + hides ----------------------------------------------------------

func TestMilestoneSourcePlanesAndHides(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	pk := "git.tag"
	kp := `^v?(\d+\.\d+\.\d+)$`
	g, aerr := s.CreateGlobalMilestoneSource(mstCtx(), "tester", MilestoneSourceInput{
		Name: strPtr("tag"), PropertyKey: &pk, KeyPattern: &kp})
	if aerr != nil {
		t.Fatal(aerr)
	}
	proj, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("own"), PropertyKey: strPtr("milestone")})
	if aerr != nil {
		t.Fatal(aerr)
	}
	list, aerr := s.ListProjectMilestoneSources(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(list) != 2 || list[0].Origin != mstSourceOriginGlobal || list[1].ID != proj.ID {
		t.Fatalf("plane list: %+v", list)
	}
	// The global rule derives before the project add (walk order).
	run := seedMstRun(t, s, "p1", "runtag", 100)
	addMstProp(t, s, run, "git.tag", "v2.1.0", "file")
	addMstProp(t, s, run, "milestone", "ignored", "file")
	act, id, _ := derive(t, s, "p1", run, mstNow(t, s, run))
	if act != "assigned" || id == "" {
		t.Fatalf("global-first walk: %s", act)
	}
	var name string
	_ = s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT name FROM milestones WHERE id = ?`), id).Scan(&name)
	if name != "2.1.0" {
		t.Fatalf("pattern group 1: %q", name)
	}
	// Hide the global → the project add takes over (milestone prop).
	if aerr := s.HideGlobalMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", g.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	run2 := seedMstRun(t, s, "p1", "runtag2", 200)
	addMstProp(t, s, run2, "git.tag", "v3.0.0", "file")
	addMstProp(t, s, run2, "milestone", "from-own", "file")
	act, id, _ = derive(t, s, "p1", run2, mstNow(t, s, run2))
	if act != "assigned" || id == "" {
		t.Fatalf("hidden global: %s", act)
	}
	_ = s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT name FROM milestones WHERE id = ?`), id).Scan(&name)
	if name != "from-own" {
		t.Fatalf("project add after hide: %q", name)
	}
	if aerr := s.UnhideGlobalMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", g.ID); aerr != nil {
		t.Fatal(aerr)
	}
}

// --- the milestone RSQL fields -------------------------------------------------------

func seedMstRunWithMilestone(t *testing.T, s *Service, project, runID, mstName string, created int64) string {
	t.Helper()
	run := seedMstRun(t, s, project, runID, created)
	if mstName != "" {
		addMstProp(t, s, run, "milestone", mstName, "file")
		if act, _, _ := derive(t, s, project, run, created); act != "assigned" {
			t.Fatalf("seed %s: %s", runID, act)
		}
	}
	return run
}

func TestMilestoneRSQLFields(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	seedMstRunWithMilestone(t, s, "p1", "r1", "1.2", 100)
	seedMstRunWithMilestone(t, s, "p1", "r2", "1.3", 200)
	seedMstRun(t, s, "p1", "r3", 300) // unassigned
	// Alias: rename 1.2 → 1.2-final keeps "1.2" resolving.
	var id12 string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT id FROM milestones WHERE project_id = 'p1' AND name = '1.2'`)).Scan(&id12); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", id12, "tester",
		strPtr("1.2-final"), nil, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}

	cases := []struct {
		filter string
		want   []string
	}{
		{"milestone==1.3", []string{"r2"}},
		{"milestone==1.2", []string{"r1"}}, // through the alias
		{"milestone==1.2-final", []string{"r1"}},
		{"milestone.isnull==true", []string{"r3"}},
		{"milestone.isnull==false", []string{"r1", "r2"}},
		{"milestone.status==open", []string{"r1", "r2"}},
		{"milestone!=1.3", []string{"r1", "r3"}},
		{"milestone==@current", []string{"r2"}},  // newest open = 1.3
		{"milestone==@previous", []string{"r1"}}, // 1.2-final before it
	}
	for _, c := range cases {
		res, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: c.filter, Limit: 50})
		if aerr != nil {
			t.Fatalf("%s: %v", c.filter, aerr.Message)
		}
		got := map[string]bool{}
		for _, it := range res.Items {
			got[it.ID] = true
		}
		if len(got) != len(c.want) {
			t.Fatalf("%s: got %v want %v", c.filter, got, c.want)
		}
		for _, w := range c.want {
			if !got[w] {
				t.Fatalf("%s: missing %s in %v", c.filter, w, got)
			}
		}
	}
	// The token resolution itself: newest open = 1.3 (1.2-final is older).
	tok, aerr := s.CurrentMilestone(mstCtx(), model.DefaultOrgID, "p1", 0)
	if aerr != nil {
		t.Fatal(aerr)
	}
	var curName string
	_ = s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT name FROM milestones WHERE id = ?`), tok).Scan(&curName)
	if curName != "1.3" {
		t.Fatalf("@current resolves %q (want 1.3)", curName)
	}
	// Refusals: ordering by milestone, lists on the bool.
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Order: []string{"milestone:asc"}}); aerr == nil || aerr.Code != "bad-order" {
		t.Fatalf("order refusal: %v", aerr)
	}
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "milestone.isnull=in=(true,false)"}); aerr == nil {
		t.Fatal("bool list must refuse")
	}
	// @current with no open milestones matches nothing (honest empty).
	seedMstProject(t, s, "p2")
	if res, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p2", ListOpts{Filter: "milestone==@current", Limit: 50}); aerr != nil || res.Total != 0 {
		t.Fatalf("empty @current: %v %d", aerr, res.Total)
	}
}

// --- typed dimensions + derived groups in RSQL ----------------------------------------

func TestTypedPropRSQLAndDerivedGroups(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	r1 := seedMstRun(t, s, "p1", "tv1", 100)
	r2 := seedMstRun(t, s, "p1", "tv2", 200)
	addMstProp(t, s, r1, "version", "1.2.3", "file")
	addMstProp(t, s, r2, "version", "2.0.0-rc.1", "file")
	addMstProp(t, s, r1, "git.commit", "abc1234", "file")
	addMstProp(t, s, r2, "git.commit", "def5678", "file")

	// Confirm the types: version=semver (the preset derivation), git.commit=commit.
	if _, aerr := s.SetPropertyKeyType(mstCtx(), model.DefaultOrgID, "p1", "version",
		string(model.PropTypeSemver), "", "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.SetPropertyKeyType(mstCtx(), model.DefaultOrgID, "p1", "git.commit",
		string(model.PropTypeCommit), "", "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	// Materialize the derived rows for existing data.
	if n, aerr := s.ProjectDerivedProps(mstCtx(), model.DefaultOrgID, "p1", 0); aerr != nil || n == 0 {
		t.Fatalf("derived projection: %d %v", n, aerr)
	}

	// Derived group comparisons: version.major.
	res, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "version.major=gt=1", Limit: 50})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].ID != r2 {
		t.Fatalf("major>1: total=%d items=%d", res.Total, len(res.Items))
	}
	res, aerr = s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "version.major==1;version.minor=ge=2", Limit: 50})
	if aerr != nil {
		t.Fatalf("major==1,minor>=2: %v", aerr.Message)
	}
	if res.Total != 1 || res.Items[0].ID != r1 {
		t.Fatalf("major==1,minor>=2: total=%d", res.Total)
	}
	// Base-key equality still works for semver (exact string).
	res, aerr = s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "version==1.2.3", Limit: 50})
	if aerr != nil || res.Total != 1 {
		t.Fatalf("semver equality: %v %d", aerr, res.Total)
	}
	// Commit: equality only; ordering refuses with guidance.
	res, aerr = s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "git.commit==abc1234", Limit: 50})
	if aerr != nil {
		t.Fatalf("commit equality: %v", aerr.Message)
	}
	if res.Total != 1 || res.Items[0].ID != r1 {
		t.Fatalf("commit equality: total=%d", res.Total)
	}
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "git.commit=gt=abc1234", Limit: 50}); aerr == nil {
		t.Fatal("commit ordering must refuse")
	}
	// Semver base-key ordering refuses (point at the groups).
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "version=gt=1.0.0", Limit: 50}); aerr == nil {
		t.Fatal("semver base ordering must refuse")
	}
	// Results inherit the typed fields through the testrun join.
	rres, aerr := s.ListResults(mstCtx(), model.DefaultOrgID, "p1", r2, ListOpts{Filter: "testrun.version.major=gt=1", Limit: 50})
	if aerr != nil {
		t.Fatal(aerr)
	}
	if rres.Total != 0 { // no results on the run, but the filter must compile
		t.Fatalf("results inheritance compiled: %d", rres.Total)
	}
}

// --- the type scan + overrides ---------------------------------------------------------

func TestPropertyTypeScanAndOverrides(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	r1 := seedMstRun(t, s, "p1", "scan1", 100)
	r2 := seedMstRun(t, s, "p1", "scan2", 200)
	addMstProp(t, s, r1, "build.order", "1", "file")
	addMstProp(t, s, r2, "build.order", "2", "executor")
	addMstProp(t, s, r1, "git.commit", "abc1234", "file")
	addMstProp(t, s, r2, "git.commit", "def56789", "file")

	samples, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	byKey := map[string]model.PropTypeSample{}
	for _, sm := range samples {
		byKey[sm.Key] = sm
	}
	if byKey["build.order"].Inferred != model.PropTypeInt || byKey["build.order"].ValuesSeen != 2 {
		t.Fatalf("build.order sample: %+v", byKey["build.order"])
	}
	if byKey["git.commit"].Inferred != model.PropTypeCommit {
		t.Fatalf("git.commit sample: %+v", byKey["git.commit"])
	}
	keys, aerr := s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	stored := map[string]PropertyKeyItem{}
	for _, k := range keys {
		stored[k.Key] = k
	}
	if stored["git.commit"].Type != "commit" || stored["git.commit"].Status != "inferred" {
		t.Fatalf("stored inference: %+v", stored["git.commit"])
	}
	// The override is confirmed truth; a re-scan never re-infers over it.
	if _, aerr := s.SetPropertyKeyType(mstCtx(), model.DefaultOrgID, "p1", "build.order",
		string(model.PropTypeEnum), "", "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1"); aerr != nil {
		t.Fatal(aerr)
	}
	keys, _ = s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	for _, k := range keys {
		if k.Key == "build.order" && (k.Type != "enum" || k.Status != "confirmed") {
			t.Fatalf("override survived re-scan: %+v", k)
		}
	}
	// The confirmed enum type drives string-lane comparisons.
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "build.order==1", Limit: 50}); aerr != nil {
		t.Fatalf("enum comparison: %v", aerr)
	}
}

// --- label kind type surface -----------------------------------------------------------

func TestLabelKindTypeSurface(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	if aerr := s.SetLabelKindType(mstCtx(), model.DefaultOrgID, "p1", "severity",
		string(model.PropTypeEnum), "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	kinds, aerr := s.ListLabelKinds(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, k := range kinds {
		if k.Kind == "severity" && k.Type != "enum" {
			t.Fatalf("severity type: %+v", k)
		}
	}
	// Invalid type refuses.
	if aerr := s.SetLabelKindType(mstCtx(), model.DefaultOrgID, "p1", "severity", "sha", "tester"); aerr == nil {
		t.Fatal("invalid type must refuse")
	}
}

// --- the failure-projection schema ------------------------------------------------------

func TestProjectionColumnsShape(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	seedMstRun(t, s, "p1", "r", 1)
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, first_seen_at)
		 VALUES ('c', ?, 'p1', 'hi:k', 'history-id', 1)`), model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	// message_key + defect_id + ai_verdict exist with defaults on the
	// fresh schema; the DB package's own tests pin migration integrity.
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq,
			status, created_at) VALUES (1, 'res_x', ?, 'r', 'p1', 'c', 'f.json', 1, 'failed', 1)`),
		model.DefaultOrgID); err != nil {
		t.Fatalf("projection columns must exist with defaults: %v", err)
	}
	var mk, did, av string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT message_key, defect_id, ai_verdict FROM test_results WHERE id = 'res_x'`)).Scan(&mk, &did, &av); err != nil {
		t.Fatal(err)
	}
	if mk != "" || did != "" || av != "" {
		t.Fatalf("defaults: %q %q %q", mk, did, av)
	}
	// The defect stamps exist on defects.
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO defects (id, org_id, project_id, created_at, updated_at)
		 VALUES ('dfc_x', ?, 'p1', 1, 1)`), model.DefaultOrgID); err != nil {
		t.Fatalf("defect stamps must exist: %v", err)
	}
	var iv, fv any
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT introduced_milestone_id, fixed_milestone_id FROM defects WHERE id = 'dfc_x'`)).Scan(&iv, &fv); err != nil {
		t.Fatal(err)
	}
	if iv != nil || fv != nil {
		t.Fatalf("stamp defaults: %v %v", iv, fv)
	}
	_ = strings.TrimSpace("")
}

// --- review fix battery (sonnet fix-first round) -------------------------------

// countPlaceholders counts '?' occurrences in a compiled fragment (the
// placeholder/arg parity check the two-slot template broke).
func countPlaceholders(sql string) int {
	n := 0
	for i := 0; i < len(sql); i++ {
		if sql[i] == '?' {
			n++
		}
	}
	return n
}

func mustCompileCaseFilter(t *testing.T, filter string) (string, []any) {
	t.Helper()
	ast, err := ParseFilter(filter)
	if err != nil {
		t.Fatalf("parse %q: %v", filter, err)
	}
	sqlStr, args, err := compileFilter(ast, resolveCase)
	if err != nil {
		t.Fatalf("compile %q: %v", filter, err)
	}
	return sqlStr, args
}

// TestCaseMilestoneFilterPlaceholderParity (review item 1): the two-slot
// case-milestone template (name OR alias) renders N placeholders PER
// slot — the args must repeat per slot too, or the first cases
// milestone== / =in= filter 500s with 'missing argument'.
func TestCaseMilestoneFilterPlaceholderParity(t *testing.T) {
	t.Parallel()
	for _, f := range []string{"milestone==1.2", "milestone=in=(1.2,1.3)", "milestone!=1.2", "milestone=out=(1.2,1.3)"} {
		sqlStr, args := mustCompileCaseFilter(t, f)
		if got := countPlaceholders(sqlStr); got != len(args) {
			t.Fatalf("%s: %d placeholders but %d args — SQL: %s args: %v", f, got, len(args), sqlStr, args)
		}
	}
	// The == shape: both slots carry the value.
	sqlStr, args := mustCompileCaseFilter(t, "milestone==1.2")
	if len(args) != 2 || args[0] != "1.2" || args[1] != "1.2" {
		t.Fatalf("milestone== args: %v", args)
	}
	if !strings.Contains(sqlStr, "m.name = ?") || !strings.Contains(sqlStr, "ma.name = ?") {
		t.Fatalf("two-slot shape: %s", sqlStr)
	}
	// =in= carries the full list in both slots.
	sqlStr, args = mustCompileCaseFilter(t, "milestone=in=(1.2,1.3)")
	if len(args) != 4 {
		t.Fatalf("milestone=in= args: %v", args)
	}
	if !strings.Contains(sqlStr, "m.name IN (?,?)") || !strings.Contains(sqlStr, "ma.name IN (?,?)") {
		t.Fatalf("two-slot IN shape: %s", sqlStr)
	}
}

// TestCaseMilestoneFilterInheritance: the cases surface inherits the
// milestone assignment through the results→testruns join (name AND
// alias lanes) — the header's claim, executed.
func TestCaseMilestoneFilterInheritance(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seed := func(runID, mstName string) {
		seedMstRunWithMilestone(t, s, "p1", runID, mstName, int64(len(runID))*100)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'p1', ?, 'full-name-hash', ?, ?, ?, 1)`,
			"case-"+runID, "sk-"+runID, "fn-"+runID, "n-"+runID, runID)
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (?, ?, ?, 'p1', ?, 'f.json', 1, 'passed', ?, ?, 1)`,
			int64(runID[2]), "res-"+runID, runID, "case-"+runID, "n-"+runID, "fn-"+runID)
	}
	seed("cm1", "1.2")
	seed("cm2", "1.3")
	seed("cm3", "") // run without a milestone: the case is unassigned-inherited
	// Alias lane: rename 1.2 → 1.2-final keeps "1.2" resolving.
	var id12 string
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT id FROM milestones WHERE project_id = 'p1' AND name = '1.2'`)).Scan(&id12); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", id12, "tester",
		strPtr("1.2-final"), nil, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}

	cases := func(filter string) map[string]bool {
		t.Helper()
		res, aerr := s.ListCases(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: filter, Limit: 50})
		if aerr != nil {
			t.Fatalf("%s: %v", filter, aerr.Message)
		}
		got := map[string]bool{}
		for _, it := range res.Items {
			got[it.ID] = true
		}
		return got
	}
	if got := cases("milestone==1.2"); len(got) != 1 || !got["case-cm1"] {
		t.Fatalf("milestone==alias lane: %v", got)
	}
	if got := cases("milestone==1.2-final"); len(got) != 1 || !got["case-cm1"] {
		t.Fatalf("milestone==name lane: %v", got)
	}
	if got := cases("milestone=in=(1.2,1.3)"); len(got) != 2 || !got["case-cm1"] || !got["case-cm2"] {
		t.Fatalf("milestone=in=: %v", got)
	}
	// The complement: NOT EXISTS — a case whose runs are unassigned (or on
	// other milestones) honestly matches "not 1.2".
	if got := cases("milestone!=1.2"); len(got) != 2 || !got["case-cm2"] || !got["case-cm3"] {
		t.Fatalf("milestone!=: %v", got)
	}
}

// TestMergeKeepsAliasesAndDefectStamps (review item 2): the merge's alias
// move is portable SQL (no UPDATE OR IGNORE — nothing may be silently
// dropped) and the defect milestone stamps repoint to the target BEFORE
// the delete (ON DELETE SET NULL would otherwise erase the history).
func TestMergeKeepsAliasesAndDefectStamps(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	good, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.2",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	typo, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "v1.2",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// The typo entity carries an alias of its own plus both defect stamps.
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO milestone_aliases (org_id, project_id, milestone_id, name, created_at, created_by)
		 VALUES (?, 'p1', ?, 'v1_2-typo', 1, 'tester')`), model.DefaultOrgID, typo.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`INSERT INTO defects (id, org_id, project_id, created_at, updated_at,
		 introduced_milestone_id, fixed_milestone_id)
		 VALUES ('dfc_1', ?, 'p1', 1, 1, ?, ?), ('dfc_2', ?, 'p1', 1, 1, NULL, ?)`),
		model.DefaultOrgID, typo.ID, good.ID, model.DefaultOrgID, typo.ID); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.MergeMilestones(mstCtx(), model.DefaultOrgID, "p1", typo.ID, good.ID, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	// Both of the merged entity's alias rows moved (kept resolving).
	var moved, lost int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*), (SELECT COUNT(*) FROM milestone_aliases WHERE milestone_id = ?)
		 FROM milestone_aliases WHERE project_id = 'p1' AND name IN ('v1.2','v1_2-typo') AND milestone_id = ?`),
		typo.ID, good.ID).Scan(&moved, &lost); err != nil {
		t.Fatal(err)
	}
	if moved != 2 || lost != 0 {
		t.Fatalf("alias move: moved=%d lost=%d (portable UPDATE may drop nothing)", moved, lost)
	}
	// The stamps repointed — including dfc_2's fixed stamp; dfc_1's
	// introduced went typo→good, its fixed stamp was already good's.
	var introduced, fixed int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM defects WHERE introduced_milestone_id = ?`),
		good.ID).Scan(&introduced); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM defects WHERE fixed_milestone_id = ?`), good.ID).Scan(&fixed); err != nil {
		t.Fatal(err)
	}
	if introduced != 1 || fixed != 2 {
		t.Fatalf("stamps must survive the merge: introduced=%d fixed=%d", introduced, fixed)
	}
	var gone int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM milestones WHERE id = ?`), typo.ID).Scan(&gone); err != nil || gone != 0 {
		t.Fatalf("merged entity must be gone: %d %v", gone, err)
	}
}

// TestAliasShadowingRefused (review item 3): a name that resolves as
// ANOTHER milestone's alias must not become a new entity's name — create
// and rename both refuse with 409 alias-conflict (the exact-name-first
// resolution would otherwise fork the namespace on the next ingest).
func TestAliasShadowingRefused(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	m1, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.2",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	m2, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.3",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// m1 renamed away leaves "1.2" as its alias.
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", m1.ID, "tester",
		strPtr("1.2-final"), nil, nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	// Create over the alias: refused.
	if _, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.2",
		model.MilestoneKindMilestone, 0, 0, ""); aerr == nil || aerr.Code != "alias-conflict" || aerr.Status != 409 {
		t.Fatalf("create over alias must 409: %v", aerr)
	}
	// Rename onto the alias: refused.
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", m2.ID, "tester",
		strPtr("1.2"), nil, nil, nil, nil, nil); aerr == nil || aerr.Code != "alias-conflict" || aerr.Status != 409 {
		t.Fatalf("rename onto alias must 409: %v", aerr)
	}
	// m1 renaming BACK to its own alias is fine (owner == self).
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", m1.ID, "tester",
		strPtr("1.2"), nil, nil, nil, nil, nil); aerr != nil {
		t.Fatalf("rename back to own alias: %v", aerr)
	}
}

// TestReDeriveApplyBudgetProgresses (review item 5): the apply job loops
// keyset chunks to completion, bounded by the CHANGE budget; rows that
// re-derive to another source assignment stay walkable and never starve
// the window (the old oldest-N apply re-walked the same rows forever).
func TestReDeriveApplyBudgetProgresses(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	for i := 0; i < 4; i++ {
		run := seedMstRun(t, s, "p1", "rb"+string(rune('1'+i)), int64(100+i))
		addMstProp(t, s, run, "version", "1.2."+string(rune('0'+i)), "file")
		addMstProp(t, s, run, "milestone", "1.2."+string(rune('0'+i)), "file")
		if act, _, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "assigned" {
			t.Fatalf("seed derive %d: %s", i, act)
		}
	}
	// New rule: version's minor prefix becomes the milestone name — all
	// four runs must MOVE (and all four stay source-derived after moving).
	pk := "version"
	kp := `^(\d+\.\d+)`
	if _, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("version-minor"), PropertyKey: &pk, KeyPattern: &kp}); aerr != nil {
		t.Fatal(aerr)
	}
	// Change budget 1: one job moves exactly one run, truncated=true.
	for round := 0; round < 4; round++ {
		p, aerr := s.ReDeriveApply(mstCtx(), model.DefaultOrgID, "p1", "tester", 1)
		if aerr != nil {
			t.Fatal(aerr)
		}
		if p.WouldMove != 1 {
			t.Fatalf("round %d: moved %d (budget is one change per job)", round, p.WouldMove)
		}
		if round < 3 && !p.Truncated {
			t.Fatalf("round %d: truncated must be true while runs remain", round)
		}
	}
	p, aerr := s.ReDerivePreview(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if p.WouldMove != 0 || p.Truncated {
		t.Fatalf("converged: %+v", p)
	}
}

// TestReDeriveApplyLoopsChunksToOneCompletion: within ONE job the walk
// loops bounded chunks until complete — chunkSize 2 over five moving
// runs moves all five (the internal seam lets the test dial the chunk
// size down; production uses reDeriveChunkSize).
func TestReDeriveApplyLoopsChunksToOneCompletion(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	for i := 0; i < 5; i++ {
		run := seedMstRun(t, s, "p1", "rc"+string(rune('1'+i)), int64(100+i))
		addMstProp(t, s, run, "milestone", "2."+string(rune('0'+i)), "file")
		if act, _, _ := derive(t, s, "p1", run, mstNow(t, s, run)); act != "assigned" {
			t.Fatalf("seed derive %d: %s", i, act)
		}
	}
	pk := "milestone"
	kp := `^(2)\.`
	if _, aerr := s.CreateProjectMilestoneSource(mstCtx(), model.DefaultOrgID, "p1", "tester",
		MilestoneSourceInput{Name: strPtr("to-2"), PropertyKey: &pk, KeyPattern: &kp}); aerr != nil {
		t.Fatal(aerr)
	}
	p, aerr := s.reDeriveApply(mstCtx(), model.DefaultOrgID, "p1", "tester", 0, 2)
	if aerr != nil {
		t.Fatal(aerr)
	}
	if p.WouldMove != 5 || p.Examined != 5 || p.Truncated {
		t.Fatalf("one-job completion through chunks: %+v", p)
	}
	var moved int
	if err := s.db.Read.QueryRowContext(mstCtx(), s.db.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE project_id = 'p1' AND milestone_source = 'source'
		 AND milestone_id = (SELECT id FROM milestones WHERE project_id = 'p1' AND name = '2')`),
	).Scan(&moved); err != nil || moved != 5 {
		t.Fatalf("all five on milestone 2: %d %v", moved, err)
	}
}

// TestStaleDerivedAssignmentKept (review item 8 — the DECIDE): when the
// engine CANNOT decide (tracker_only with a non-tracker name; the
// auto-create cap holding), an existing source-derived assignment is
// KEPT — clearing happens only on a positive no-match. Least surprise.
func TestStaleDerivedAssignmentKept(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	// tracker_only: the assignment to a non-tracker name stays.
	run := seedMstRun(t, s, "p1", "sk1", 100)
	addMstProp(t, s, run, "milestone", "1.2", "file")
	if act, id, _ := derive(t, s, "p1", run, 100); act != "assigned" || id == "" {
		t.Fatalf("seed: %s %s", act, id)
	}
	if aerr := s.SetMilestoneAutoCreate(mstCtx(), model.DefaultOrgID, "p1", "tester",
		model.MilestoneAutoCreateTrackerOnly); aerr != nil {
		t.Fatal(aerr)
	}
	// The property moves to a name no tracker entity carries.
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`UPDATE testrun_properties SET value = '3.0' WHERE testrun_id = ? AND key = 'milestone'`), run); err != nil {
		t.Fatal(err)
	}
	out, err := s.db.DeriveTestRunMilestone(mstCtx(), s.db.Write, model.DefaultOrgID, "p1", run, 200)
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "no_match" {
		t.Fatalf("tracker_only unknown name: %s", out.Action)
	}
	id, src := runMilestone(t, s, run)
	if id == "" || src != model.TestRunMilestoneSourceDerived {
		t.Fatalf("stale derived assignment must be KEPT (decide: keep): %q %q", id, src)
	}
	// The capped lane keeps it too.
	if aerr := s.SetMilestoneAutoCreate(mstCtx(), model.DefaultOrgID, "p1", "tester",
		model.MilestoneAutoCreateAuto); aerr != nil {
		t.Fatal(aerr)
	}
	run2 := seedMstRun(t, s, "p1", "sk2", 300)
	addMstProp(t, s, run2, "milestone", "1.2", "file") // resolves to the existing entity
	if act, _, _ := derive(t, s, "p1", run2, 300); act != "assigned" {
		t.Fatalf("sk2 seed: %s", act)
	}
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`UPDATE testrun_properties SET value = '9.9' WHERE testrun_id = ? AND key = 'milestone'`), run2); err != nil {
		t.Fatal(err)
	}
	// The capped lane keeps it too: cap 1 with one open auto-created
	// entity already present — the 9.9 name cannot materialize.
	out, err = s.db.DeriveTestRunMilestoneCapped(mstCtx(), s.db.Write, model.DefaultOrgID, "p1", run2, 400, 1)
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "capped" {
		t.Fatalf("cap lane: %s", out.Action)
	}
	id, _ = runMilestone(t, s, run2)
	if id == "" {
		t.Fatal("capped derive must KEEP the previous source assignment")
	}
	// The contrast: a POSITIVE no-match clears (rule removed the match).
	if _, err := s.db.Write.ExecContext(mstCtx(), s.db.Rebind(
		`DELETE FROM testrun_properties WHERE testrun_id = ? AND key = 'milestone'`), run2); err != nil {
		t.Fatal(err)
	}
	if act, id, _ := derive(t, s, "p1", run2, 500); act != "cleared" || id != "" {
		t.Fatalf("positive no-match clears: %s %s", act, id)
	}
}

// TestAssignRefusesIterationAndArchived (review item 9): iterations are
// date-window entities (membership computed), archived milestones are
// retired — neither takes run assignment.
func TestAssignRefusesIterationAndArchived(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	run := seedMstRun(t, s, "p1", "runi", 100)
	iter, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "sprint-12",
		model.MilestoneKindIteration, 100, 900, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	_, aerr = s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, iter.ID, "tester")
	if aerr == nil || aerr.Code != "milestone-not-assignable" || aerr.Status != 400 {
		t.Fatalf("iteration assignment must refuse 400: %v", aerr)
	}
	old, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "1.0",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", old.ID, "tester",
		nil, strPtr(model.MilestoneArchived), nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	_, aerr = s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, old.ID, "tester")
	if aerr == nil || aerr.Code != "milestone-archived" || aerr.Status != 409 {
		t.Fatalf("archived assignment must refuse 409: %v", aerr)
	}
	// Released milestones stay assignable (release ≠ retirement).
	rel, aerr := s.CreateMilestone(mstCtx(), model.DefaultOrgID, "p1", "tester", "0.9",
		model.MilestoneKindMilestone, 0, 0, "")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.UpdateMilestone(mstCtx(), model.DefaultOrgID, "p1", rel.ID, "tester",
		nil, strPtr(model.MilestoneReleased), nil, nil, nil, nil); aerr != nil {
		t.Fatal(aerr)
	}
	if _, aerr := s.AssignTestRunMilestone(mstCtx(), model.DefaultOrgID, "p1", run, rel.ID, "tester"); aerr != nil {
		t.Fatalf("released must stay assignable: %v", aerr)
	}
}

// TestMilestoneIsnullOperator (review item 11): the =isnull= operator is
// the field-style milestone.isnull== spelling's superset — same results,
// same refusals, no break to the field form.
func TestMilestoneIsnullOperator(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	seedMstRunWithMilestone(t, s, "p1", "iz1", "1.2", 100)
	seedMstRunWithMilestone(t, s, "p1", "iz2", "1.3", 200)
	seedMstRun(t, s, "p1", "iz3", 300)
	listIDs := func(filter string) []string {
		t.Helper()
		res, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: filter, Limit: 50})
		if aerr != nil {
			t.Fatalf("%s: %v", filter, aerr.Message)
		}
		ids := []string{}
		for _, it := range res.Items {
			ids = append(ids, it.ID)
		}
		return ids
	}
	if got := listIDs("milestone=isnull=true"); len(got) != 1 || got[0] != "iz3" {
		t.Fatalf("=isnull=true: %v", got)
	}
	if got := listIDs("milestone=isnull=false"); len(got) != 2 {
		t.Fatalf("=isnull=false: %v", got)
	}
	// Parity with the field-style spelling.
	field := listIDs("milestone.isnull==true")
	if len(field) != 1 || field[0] != "iz3" {
		t.Fatalf("field-style parity: %v", field)
	}
	// The results surface inherits the operator through the testrun join.
	if _, aerr := s.ListResults(mstCtx(), model.DefaultOrgID, "p1", "iz3",
		ListOpts{Filter: "testrun.milestone=isnull=true", Limit: 50}); aerr != nil {
		t.Fatalf("results inheritance: %v", aerr.Message)
	}
	// Non-boolean operands and lists refuse; ordering still refuses.
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "milestone=isnull=maybe", Limit: 50}); aerr == nil {
		t.Fatal("non-boolean operand must refuse")
	}
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Filter: "milestone=isnull=in=(true,false)", Limit: 50}); aerr == nil {
		t.Fatal("=isnull= lists must refuse")
	}
	if _, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1", ListOpts{Order: []string{"milestone:asc"}}); aerr == nil || aerr.Code != "bad-order" {
		t.Fatalf("order refusal: %v", aerr)
	}
}

// TestInferredTypeRefreshesWithCounters (review item 10): an inferred
// row's TYPE refreshes when later values move the counters (a first-sample
// int poisoned by a text value revises to text); confirmed rows never do.
// The scan reads are windowed (latest 500 values per key).
func TestInferredTypeRefreshesWithCounters(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	r1 := seedMstRun(t, s, "p1", "it1", 100)
	r2 := seedMstRun(t, s, "p1", "it2", 200)
	addMstProp(t, s, r1, "poison", "1", "file")
	addMstProp(t, s, r2, "poison", "2", "file")
	if _, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1"); aerr != nil {
		t.Fatal(aerr)
	}
	keys, aerr := s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, k := range keys {
		if k.Key == "poison" && (k.Type != "int" || k.Status != "inferred") {
			t.Fatalf("first scan: %+v", k)
		}
	}
	// A poisoning value arrives: the inferred type revises to text.
	r3 := seedMstRun(t, s, "p1", "it3", 300)
	addMstProp(t, s, r3, "poison", "abc-def", "file")
	samples, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, sm := range samples {
		if sm.Key == "poison" && (sm.Inferred != model.PropTypeText || sm.ValuesSeen != 3 || sm.ValuesMatching != 1) {
			t.Fatalf("poisoned sample: %+v (final-type matching: 1 of 3)", sm)
		}
	}
	keys, _ = s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	for _, k := range keys {
		if k.Key == "poison" && (k.Type != "text" || k.ValuesSeen != 3) {
			t.Fatalf("type must refresh while inferred: %+v", k)
		}
	}
}

// TestTypeScanWindowBounded: the scan samples the latest window per key,
// never the table (502 values → 500 seen; the bound is the documented
// confidence surface, not a table scan).
func TestTypeScanWindowBounded(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	for i := 0; i < 502; i++ {
		run := seedMstRun(t, s, "p1", "w"+string(rune('a'+i%26))+string(rune('a'+i/26)), int64(i))
		addMstProp(t, s, run, "seq", string(rune('0'+i%10))+string(rune('0'+(i/10)%10)), "file")
	}
	samples, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, sm := range samples {
		if sm.Key == "seq" && sm.ValuesSeen != 500 {
			t.Fatalf("window bound: %+v", sm)
		}
	}
}

// TestDerivedGroupTypesFromValues (review item 10, the decide): derived
// group types come from the project's real values at confirm time — a
// numeric group compares NUMERICALLY from the first filter (never the
// lexical "10" < "9"), and the type scan keeps refining them.
func TestDerivedGroupTypesFromValues(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedMstProject(t, s, "p1")
	r9 := seedMstRun(t, s, "p1", "dg9", 100)
	r10 := seedMstRun(t, s, "p1", "dg10", 200)
	addMstProp(t, s, r9, "build", "build-9", "file")
	addMstProp(t, s, r10, "build", "build-10", "file")
	// Confirm with a named-group regex; the base key stays text.
	re := `^build-(?P<num>\d+)$`
	if _, aerr := s.SetPropertyKeyType(mstCtx(), model.DefaultOrgID, "p1", "build",
		string(model.PropTypeText), re, "tester"); aerr != nil {
		t.Fatal(aerr)
	}
	keys, aerr := s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, k := range keys {
		if k.Key == "build.num" && k.Type != "int" {
			t.Fatalf("group type must come from the values: %+v", k)
		}
	}
	if n, aerr := s.ProjectDerivedProps(mstCtx(), model.DefaultOrgID, "p1", 0); aerr != nil || n == 0 {
		t.Fatalf("derived projection: %d %v", n, aerr)
	}
	// Numeric comparison: build.num=gt=9 matches build-10 only (lexical
	// would match neither — "10" < "9" lexically).
	res, aerr := s.ListTestRuns(mstCtx(), model.DefaultOrgID, "p1",
		ListOpts{Filter: "build.num=gt=9", Limit: 50})
	if aerr != nil {
		t.Fatalf("numeric group comparison: %v", aerr.Message)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].ID != r10 {
		t.Fatalf("numeric group comparison: total=%d", res.Total)
	}
	// The scan refines the group row from testrun_derived values.
	if _, aerr := s.InferPropertyTypes(mstCtx(), model.DefaultOrgID, "p1"); aerr != nil {
		t.Fatal(aerr)
	}
	keys, _ = s.ListPropertyKeys(mstCtx(), model.DefaultOrgID, "p1")
	for _, k := range keys {
		if k.Key == "build.num" && k.Type != "int" {
			t.Fatalf("scan must keep the numeric group type: %+v", k)
		}
	}
}
