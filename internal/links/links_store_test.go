// Store + registry battery for the links package (openspec
// add-defect-typed-links): the generic external_links table (both
// owners), the unknown=>other type rule, the issue-URL parse on
// issue-type adds, the re-paste refresh that never touches state, the
// has_state-gated lifecycle, the builtin issue protections, the in-use
// 409, the merge move (URL-deduped), and the orphan sweep.
package links

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// newEnv: one migrated database with a project, a defect and a case to
// own links (external_links carries no owner FK — the rows are seeded
// straight, like the merge/GC lanes would see them).
func newEnv(t *testing.T) (*Service, *db.DB) {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "links.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO defects
		(id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		VALUES ('dfc_a', 'p1', 'd', 'known', 'product', 't', 1, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO test_cases
		(id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		VALUES ('case_x', 'org_00000000000000000000000001', 'p1', 'sk', 'testcase-id', 'n', 'n', 1)`); err != nil {
		t.Fatal(err)
	}
	return NewService(d), d
}

func mustAdd(t *testing.T, s *Service, ctx context.Context, kind, owner, typ, url string) *Link {
	t.Helper()
	l, err := s.Add(ctx, model.DefaultOrgID, "tester", "p1", kind, owner, typ, url, "")
	if err != nil {
		t.Fatalf("add %s %s: %v", typ, url, err)
	}
	return l
}

// TestAddTypeResolution pins the owner's unknown=>other rule: an
// unknown key never refuses the paste — it lands as other — while
// known keys pass through; the id grammar is lnk_.
func TestAddTypeResolution(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	for i, row := range []struct{ ask, want string }{
		{"", TypeOther},                    // absent type
		{"issue", TypeIssue},               // the builtin
		{"requirement", "requirement"},     // seeded
		{"Spec", TypeOther},                // case-folded: not a slug key
		{"no-such-type", TypeOther},        // unknown => other
		{"UPPER", TypeOther},               // uppercased: unknown
		{"issue ", TypeIssue},              // trimmed
		{"bad key with spaces", TypeOther}, // malformed: unknown
	} {
		l := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", row.ask,
			"https://x.example/doc/"+string(rune('a'+i)))
		if l.TypeKey != row.want {
			t.Errorf("ask %q: stored type %q, want %q", row.ask, l.TypeKey, row.want)
		}
		if len(l.ID) != 30 || l.ID[:4] != "lnk_" {
			t.Errorf("id %q is not a lnk_ 30-char ULID", l.ID)
		}
	}
}

// TestAddIssueParseDerivesTrackerRef: issue-type adds parse the URL
// (github/gitlab → tracker+ref; anything else http(s) → bare); other
// types never carry a tracker/ref even on github URLs.
func TestAddIssueParseDerivesTrackerRef(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	gh := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://github.com/acme/app/issues/42")
	if gh.Tracker != "github" || gh.Ref != "acme/app#42" {
		t.Fatalf("github parse: %+v", gh)
	}
	gl := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://gitlab.com/g/p/-/issues/7")
	if gl.Tracker != "gitlab" || gl.Ref != "g/p#7" {
		t.Fatalf("gitlab parse: %+v", gl)
	}
	foreign := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://jira.example/browse/QA-1")
	if foreign.Tracker != "" || foreign.Ref != "" {
		t.Fatalf("foreign issue host must stay bare: %+v", foreign)
	}
	req := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", "requirement", "https://github.com/acme/specs/issues/1")
	if req.Tracker != "" || req.Ref != "" {
		t.Fatalf("non-issue type must not parse: %+v", req)
	}
}

// TestAddValidatesURL: the URL gate for every type (absolute http(s),
// no credentials, size cap) and the title cap.
func TestAddValidatesURL(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	for _, bad := range []string{
		"", "not a url", "ftp://x.example/", "javascript:alert(1)",
		"https://user:pw@x.example/", "https://github.com@evil.example/x",
		"https://x.example/" + string(make([]byte, 2100)),
	} {
		if _, err := s.Add(ctx, model.DefaultOrgID, "t", "p1", OwnerDefect, "dfc_a", "requirement", bad, ""); err == nil {
			t.Errorf("url %q… must refuse", bad[:min(24, len(bad))])
		}
	}
	if _, err := s.Add(ctx, model.DefaultOrgID, "t", "p1", OwnerDefect, "dfc_a", "other",
		"https://x.example/ok", string(make([]byte, 600))); err == nil {
		t.Error("over-cap title must refuse")
	}
	if _, err := s.Add(ctx, model.DefaultOrgID, "t", "p1", "dog", "dfc_a", "other",
		"https://x.example/ok", ""); err == nil {
		t.Error("unknown owner kind must refuse")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestAddRepasteRefreshesButKeepsState: the (owner, url) upsert
// refreshes type/title/stamps but NEVER the state columns — a closed
// issue link stays closed across a re-paste (the owner's lifecycle ask).
func TestAddRepasteRefreshesButKeepsState(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	first := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://github.com/acme/app/issues/9")
	if _, err := s.SetState(ctx, "closer", OwnerDefect, "dfc_a", first.ID, StateClosed); err != nil {
		t.Fatal(err)
	}
	again, err := s.Add(ctx, model.DefaultOrgID, "re-paster", "p1", OwnerDefect, "dfc_a",
		TypeIssue, "https://github.com/acme/app/issues/9", "fresh title")
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID {
		t.Fatalf("re-paste minted a new row: %s vs %s", again.ID, first.ID)
	}
	if again.State != StateClosed || again.StateBy != "closer" || again.StateAt == 0 {
		t.Errorf("re-paste touched the lifecycle: %+v", again)
	}
	if again.Title != "fresh title" || again.AddedBy != "re-paster" {
		t.Errorf("re-paste did not refresh the display fields: %+v", again)
	}
	// A re-paste under a DIFFERENT type re-types the row (the human's
	// latest word wins) and THE STATE FOLLOWS THE NEW TYPE (review
	// must-fix): the stateless requirement DROPS the closed lifecycle
	// entirely — state '' with the stamps cleared — so nothing renders
	// dimmed or 'closed' and no reopen is ever needed.
	reTyped, err := s.Add(ctx, model.DefaultOrgID, "t2", "p1", OwnerDefect, "dfc_a",
		"requirement", "https://github.com/acme/app/issues/9", "")
	if err != nil {
		t.Fatal(err)
	}
	if reTyped.TypeKey != "requirement" || reTyped.State != "" || reTyped.StateBy != "" || reTyped.StateAt != 0 {
		t.Fatalf("re-type to a stateless type must clear the lifecycle: %+v", reTyped)
	}
	// The reverse: a stateless row re-pasted under a STATEFUL type is
	// born open (never '' under a type that carries the lifecycle —
	// the legacy POST /issues path hits exactly this shape when it
	// re-pastes an old requirement URL as an issue).
	reOpened, err := s.Add(ctx, model.DefaultOrgID, "t3", "p1", OwnerDefect, "dfc_a",
		TypeIssue, "https://github.com/acme/app/issues/9", "")
	if err != nil {
		t.Fatal(err)
	}
	if reOpened.TypeKey != TypeIssue || reOpened.State != StateOpen {
		t.Fatalf("re-type to a stateful type must be born open: %+v", reOpened)
	}
	// And a kept flip survives a stateful→stateful re-type: close the
	// row again, re-paste as issue — the human's closed stays.
	if _, err := s.SetState(ctx, "closer2", OwnerDefect, "dfc_a", reOpened.ID, StateClosed); err != nil {
		t.Fatal(err)
	}
	keptClosed, err := s.Add(ctx, model.DefaultOrgID, "t4", "p1", OwnerDefect, "dfc_a",
		TypeIssue, "https://github.com/acme/app/issues/9", "")
	if err != nil {
		t.Fatal(err)
	}
	if keptClosed.State != StateClosed || keptClosed.StateBy != "closer2" {
		t.Fatalf("a stateful re-type must keep the human's flip: %+v", keptClosed)
	}
}

// TestListNewestFirst: newest first, both owner kinds isolated.
func TestListNewestFirst(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	a := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://x.example/1")
	b := mustAdd(t, s, ctx, OwnerTestCase, "case_x", "requirement", "https://x.example/2")
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE external_links SET added_at = added_at + 1000 WHERE id = ?`), b.ID); err != nil {
		t.Fatal(err)
	}
	dl, err := s.List(ctx, OwnerDefect, "dfc_a")
	if err != nil || len(dl) != 1 || dl[0].ID != a.ID {
		t.Fatalf("defect list: %v %+v", err, dl)
	}
	cl, err := s.List(ctx, OwnerTestCase, "case_x")
	if err != nil || len(cl) != 1 || cl[0].ID != b.ID {
		t.Fatalf("case list: %v %+v", err, cl)
	}
	if gone, err := s.List(ctx, OwnerDefect, "dfc_nope"); err != nil || len(gone) != 0 {
		t.Fatalf("unknown owner: %v %+v", err, gone)
	}
}

// TestRemoveAndSetState404s: unknown link ids answer the no-leak 404 on
// every mutation.
func TestRemoveAndSetState404s(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	if err := s.Remove(ctx, OwnerDefect, "dfc_a", "lnk_nope"); err == nil {
		t.Error("remove unknown must 404")
	}
	if _, err := s.SetState(ctx, "t", OwnerDefect, "dfc_a", "lnk_nope", StateOpen); err == nil {
		t.Error("state unknown must 404")
	}
	// Cross-owner: a case-owned id is invisible on the defect plane.
	c := mustAdd(t, s, ctx, OwnerTestCase, "case_x", TypeIssue, "https://x.example/case")
	if err := s.Remove(ctx, OwnerDefect, "dfc_a", c.ID); err == nil {
		t.Error("cross-owner remove must 404")
	}
}

// TestSetStateLifecycle: the closed-button ask end-to-end — open flip,
// closed flip, stateless-type 409, unregistered-type 409 (renders as
// Other), and the state value gate.
func TestSetStateLifecycle(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	iss := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://github.com/a/b/issues/1")
	if iss.State != StateOpen {
		t.Fatalf("a stateful type's fresh row starts open: %+v", iss)
	}
	closed, err := s.SetState(ctx, "alice", OwnerDefect, "dfc_a", iss.ID, StateClosed)
	if err != nil || closed.State != StateClosed || closed.StateBy != "alice" || closed.StateAt == 0 {
		t.Fatalf("close: %v %+v", err, closed)
	}
	reopened, err := s.SetState(ctx, "bob", OwnerDefect, "dfc_a", iss.ID, StateOpen)
	if err != nil || reopened.State != StateOpen || reopened.StateBy != "bob" {
		t.Fatalf("reopen: %v %+v", err, reopened)
	}
	req := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", "requirement", "https://x.example/spec")
	if _, err := s.SetState(ctx, "t", OwnerDefect, "dfc_a", req.ID, StateClosed); err == nil {
		t.Error("a stateless type must refuse the flip (409)")
	}
	// An unregistered type_key (a row whose registry row was force-dropped
	// out-of-band) renders as Other — stateless, so the flip refuses.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO external_links (id, project_id, owner_kind, owner_id, type_key, url, added_by, added_at)
		 VALUES ('lnk_ghost', 'p1', 'defect', 'dfc_a', 'ghost', 'https://x.example/g', 't', 1)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetState(ctx, "t", OwnerDefect, "dfc_a", "lnk_ghost", StateOpen); err == nil {
		t.Error("an unregistered type must refuse the flip (renders as Other)")
	}
	iss2 := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://github.com/a/b/issues/2")
	for _, bad := range []string{"", "OPEN", "resolved", "closed "} {
		if _, err := s.SetState(ctx, "t", OwnerDefect, "dfc_a", iss2.ID, bad); err == nil {
			t.Errorf("state %q must refuse", bad)
		}
	}
}

// TestRegistrySeedsAndOrder: the migration seeds issue (builtin,
// has_state) first, then requirement, then other.
func TestRegistrySeedsAndOrder(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	types, err := s.Registry(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) < 3 {
		t.Fatalf("seed registry missing: %+v", types)
	}
	if types[0].Key != TypeIssue || !types[0].Builtin || !types[0].HasState {
		t.Fatalf("issue must lead, builtin, stateful: %+v", types[0])
	}
	if types[1].Key != "requirement" || types[2].Key != "other" {
		t.Fatalf("seed order: %+v", types)
	}
	if types[1].Icon != "clipboard-check" || types[0].Icon != "bug" || types[2].Icon != "link" {
		t.Fatalf("seed icons: %+v", types)
	}
}

// TestReplaceRegistryProtections: the builtin issue row is relabelable
// but never deletable and never stateless; duplicate/bad keys refuse;
// position follows the list order; non-builtin rows never mint builtin.
func TestReplaceRegistryProtections(t *testing.T) {
	s, _ := newEnv(t)
	ctx := context.Background()
	// Relabel the builtin + drop requirement (unreferenced): allowed.
	types, err := s.ReplaceRegistry(ctx, "admin", []LinkType{
		{Key: "issue", Label: "Ticket", Icon: "alert", HasState: true},
		{Key: "other", Label: "Other", HasState: false},
		{Key: "spec", Label: "Spec", HasState: true},
	})
	if err != nil {
		t.Fatalf("relabel: %v", err)
	}
	if len(types) != 3 || types[0].Key != "issue" || types[0].Label != "Ticket" || !types[0].Builtin {
		t.Fatalf("relabel result: %+v", types)
	}
	if types[2].Key != "spec" || !types[2].HasState || types[2].Builtin {
		t.Fatalf("spec row: %+v", types[2])
	}
	// Dropping the builtin: refuse.
	if _, err := s.ReplaceRegistry(ctx, "admin", []LinkType{{Key: "other", Label: "Other"}}); err == nil {
		t.Error("dropping the builtin issue must refuse")
	}
	// Silently de-stating the builtin: refuse.
	if _, err := s.ReplaceRegistry(ctx, "admin", []LinkType{{Key: "issue", Label: "Issue", HasState: false}}); err == nil {
		t.Error("de-stating the builtin issue must refuse")
	}
	// Duplicate keys / bad grammar / empty labels / empty list.
	for _, bad := range [][]LinkType{
		{{Key: "issue", Label: "I", HasState: true}, {Key: "issue", Label: "I", HasState: true}},
		{{Key: "issue", Label: "I", HasState: true}, {Key: "Bad_Key", Label: "B"}},
		{{Key: "issue", Label: "", HasState: true}},
		{},
	} {
		if _, err := s.ReplaceRegistry(ctx, "admin", bad); err == nil {
			t.Errorf("bad set %+v must refuse", bad)
		}
	}
	// A spec-typed link now exists; dropping spec must 409 with the count.
	mustAdd(t, s, ctx, OwnerDefect, "dfc_a", "spec", "https://x.example/s")
	_, err = s.ReplaceRegistry(ctx, "admin", []LinkType{
		{Key: "issue", Label: "Issue", HasState: true},
		{Key: "other", Label: "Other"},
	})
	var inUse *ErrTypeInUse
	if err == nil || !asErrTypeInUse(err, &inUse) || inUse.Dropped["spec"] != 1 {
		t.Fatalf("in-use drop: %v", err)
	}
}

func asErrTypeInUse(err error, target **ErrTypeInUse) bool {
	for e := err; e != nil; {
		if iu, ok := e.(*ErrTypeInUse); ok {
			*target = iu
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		e = u.Unwrap()
	}
	return false
}

// TestMoveOwnerLinksTx: the merge move — URLs the survivor already
// carries keep the SURVIVOR's row (its state wins); the rest re-own.
func TestMoveOwnerLinksTx(t *testing.T) {
	s, d := newEnv(t)
	ctx := context.Background()
	// seed a source defect row (the store's Add needs no defect FK).
	mustAdd(t, s, ctx, OwnerDefect, "dfc_src", TypeIssue, "https://github.com/a/b/issues/1")
	mustAdd(t, s, ctx, OwnerDefect, "dfc_src", "requirement", "https://x.example/spec")
	keep := mustAdd(t, s, ctx, OwnerDefect, "dfc_tgt", TypeIssue, "https://github.com/a/b/issues/1")
	if _, err := s.SetState(ctx, "who", OwnerDefect, "dfc_tgt", keep.ID, StateClosed); err != nil {
		t.Fatal(err)
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := MoveOwnerLinksTx(ctx, tx, d.Rebind, OwnerDefect, "dfc_src", "dfc_tgt")
	if err != nil || moved != 1 {
		t.Fatalf("move: %v %d", err, moved)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tgt, err := s.List(ctx, OwnerDefect, "dfc_tgt")
	if err != nil || len(tgt) != 2 {
		t.Fatalf("survivor: %v %+v", err, tgt)
	}
	src, err := s.List(ctx, OwnerDefect, "dfc_src")
	if err != nil || len(src) != 0 {
		t.Fatalf("source must be empty: %v %+v", err, src)
	}
	for _, l := range tgt {
		if l.URL == "https://github.com/a/b/issues/1" && (l.ID != keep.ID || l.State != StateClosed) {
			t.Errorf("dedupe must keep the survivor's row and state: %+v", l)
		}
	}
}

// TestSweepOrphanLinks: both owner kinds sweep when the owner row is
// gone; live-owner links survive.
func TestSweepOrphanLinks(t *testing.T) {
	s, d := newEnv(t)
	ctx := context.Background()
	live := mustAdd(t, s, ctx, OwnerDefect, "dfc_a", TypeIssue, "https://x.example/live")
	mustAdd(t, s, ctx, OwnerTestCase, "case_x", "requirement", "https://x.example/case-live")
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM test_cases WHERE id = 'case_x'`); err != nil {
		t.Fatal(err)
	}
	mustAdd(t, s, ctx, OwnerDefect, "dfc_gone", TypeIssue, "https://x.example/orphan")
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM defects WHERE id = 'dfc_gone'`); err != nil {
		t.Fatal(err)
	}
	n, err := SweepOrphanLinks(ctx, d)
	if err != nil || n != 2 {
		t.Fatalf("sweep: %v %d", err, n)
	}
	if left, _ := s.List(ctx, OwnerDefect, "dfc_a"); len(left) != 1 || left[0].ID != live.ID {
		t.Fatalf("live link reaped: %+v", left)
	}
	if n2, err := SweepOrphanLinks(ctx, d); err != nil || n2 != 0 {
		t.Fatalf("second sweep must be a no-op: %v %d", err, n2)
	}
}
