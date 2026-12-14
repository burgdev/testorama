package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"errors"
	"testing"
	"time"
)

// seedSpace inserts a space row directly (membership tests FK to it).
func seedSpace(t *testing.T, s *UserStore, id string) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO spaces (id, name, description, position, created_at) VALUES (?, ?, '', 0, ?)`),
		id, id, time.Now().UnixMilli()); err != nil && !isUniqueViolation(err) {
		t.Fatal(err)
	}
}

// assignSeed puts a project into a space via raw SQL (resolution tests
// bypass the store to stay on the read path).
func assignSeed(t *testing.T, s *UserStore, project, spaceID string) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`UPDATE projects SET space_id = ? WHERE id = ?`), spaceID, project); err != nil {
		t.Fatal(err)
	}
}

// TestSpaceCRUD pins the spaces admin surface: create validation,
// honest duplicates, detail joins (members + grants), partial update,
// delete ungrouping its projects (FK SET NULL) and cascading grants.
func TestSpaceCRUD(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedProject(t, s, "payments-api")

	rec, err := s.CreateSpace(ctx, model.DefaultOrgID, "Payments", "the payments lane", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Name != "Payments" || rec.Position != 10 {
		t.Fatalf("record mismatch: %+v", rec)
	}
	if _, err := s.CreateSpace(ctx, model.DefaultOrgID, "Payments", "", 0); !errors.Is(err, ErrSpaceNameTaken) {
		t.Fatalf("duplicate name = %v, want ErrSpaceNameTaken", err)
	}
	if _, err := s.CreateSpace(ctx, model.DefaultOrgID, "  ", "", 0); err == nil {
		t.Fatal("blank name accepted")
	}
	if _, err := s.CreateSpace(ctx, model.DefaultOrgID, "x", "", -1); err == nil {
		t.Fatal("negative position accepted")
	}

	// Assign membership through the store (the audited lane).
	if err := s.AssignProject(ctx, rec.ID, "payments-api", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.AssignProject(ctx, "nope", "payments-api", "admin"); !errors.Is(err, ErrSpaceNotFound) {
		t.Fatalf("unknown space = %v", err)
	}
	if err := s.AssignProject(ctx, rec.ID, "nope", "admin"); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("unknown project = %v", err)
	}

	// One hop: assigning to another space replaces the membership.
	other, err := s.CreateSpace(ctx, model.DefaultOrgID, "Other", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AssignProject(ctx, other.ID, "payments-api", "admin"); err != nil {
		t.Fatal(err)
	}
	detail, err := s.GetSpace(ctx, "", other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Members) != 1 || detail.Members[0].ProjectID != "payments-api" {
		t.Fatalf("member after move: %+v", detail.Members)
	}
	if prev, err := s.GetSpace(ctx, "", rec.ID); err != nil || prev.ProjectCount != 0 {
		t.Fatalf("previous space still holds the project: %v %d", err, prev.ProjectCount)
	}

	// Unassign: only THIS space's membership clears.
	if err := s.UnassignProject(ctx, rec.ID, "payments-api"); err != nil {
		t.Fatal(err) // idempotent: not a member of rec anymore, still no error
	}
	if err := s.UnassignProject(ctx, other.ID, "payments-api"); err != nil {
		t.Fatal(err)
	}
	detail, err = s.GetSpace(ctx, "", other.ID)
	if err != nil || len(detail.Members) != 0 {
		t.Fatalf("unassign left members: %+v", detail.Members)
	}

	// Partial update + rename collision.
	name := "Renamed"
	if _, err := s.UpdateSpace(ctx, other.ID, &name, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateSpace(ctx, other.ID, &name, nil, nil); err != nil {
		t.Fatal(err) // renaming to own name is a no-op, not a violation
	}
	dupe := "Payments"
	if _, err := s.UpdateSpace(ctx, other.ID, &dupe, nil, nil); !errors.Is(err, ErrSpaceNameTaken) {
		t.Fatalf("rename collision = %v", err)
	}
	if _, err := s.UpdateSpace(ctx, "ghost", &name, nil, nil); !errors.Is(err, ErrSpaceNotFound) {
		t.Fatalf("update unknown = %v", err)
	}

	// Delete: ungrouped members + cascaded grants.
	if err := s.AssignProject(ctx, other.ID, "payments-api", "admin"); err != nil {
		t.Fatal(err)
	}
	g, err := s.CreateGroup(ctx, model.DefaultOrgID, "pay-viewers", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, other.ID, RoleViewer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	ok, err := s.DeleteSpace(ctx, other.ID)
	if err != nil || !ok {
		t.Fatalf("delete = %v %v", ok, err)
	}
	if ok, err := s.DeleteSpace(ctx, other.ID); err != nil || ok {
		t.Fatalf("second delete = %v %v, want false nil", ok, err)
	}
	var spaceID *string
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT space_id FROM projects WHERE id = 'payments-api'`)).Scan(&spaceID); err != nil {
		t.Fatal(err)
	}
	if spaceID != nil {
		t.Fatalf("project still grouped after space delete: %v", *spaceID)
	}
	var n int
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COUNT(*) FROM group_space_roles WHERE space_id = ?`), other.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("grants did not cascade with the space")
	}
}

// TestSpaceGrantResolution pins the explicit-beats-inherited contract:
// a space grant fills member projects WITHOUT explicit assignments;
// a project role always wins; nothing leaks to non-members.
func TestSpaceGrantResolution(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	ctx := context.Background()
	for _, p := range []string{"pay-api", "pay-web", "shop-api"} {
		seedProject(t, s, p)
	}
	seedSpace(t, s, "sp-pay")
	assignSeed(t, s, "pay-api", "sp-pay")
	assignSeed(t, s, "pay-web", "sp-pay")
	// shop-api stays ungrouped (the root bucket)

	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "dev.one", DisplayName: "Dev One"})
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.CreateGroup(ctx, model.DefaultOrgID, "payments", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddMember(ctx, g.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, "sp-pay", RoleDeveloper, "", "admin"); err != nil {
		t.Fatal(err)
	}

	ea, err := s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	pa := ea.Projects["pay-api"]
	if pa == nil {
		t.Fatal("space grant did not fill pay-api")
	}
	if len(pa.Roles) != 1 || pa.Roles[0] != RoleDeveloper {
		t.Fatalf("filled roles = %v, want [editor]", pa.Roles)
	}
	if pa.ViaSpace != "sp-pay" {
		t.Fatalf("via_space = %q, want sp-pay", pa.ViaSpace)
	}
	if !pa.Scopes.Grants(Scope{"defects", "write"}) {
		t.Fatal("editor bundle missing from the filled access")
	}
	if ea.Projects["pay-web"] == nil {
		t.Fatal("space grant did not fill pay-web")
	}
	if ea.Projects["shop-api"] != nil {
		t.Fatal("space grant reached an ungrouped project")
	}

	// Explicit beats inherited: a project role wins, the space grant is
	// ignored there (never unioned).
	if err := s.SetUserProjectRole(ctx, "", u.ID, "pay-api", RoleViewer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	ea, err = s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	pa = ea.Projects["pay-api"]
	if pa == nil || len(pa.Roles) != 1 || pa.Roles[0] != RoleViewer {
		t.Fatalf("explicit project role lost to space grant: %+v", pa)
	}
	if pa.ViaSpace != "" {
		t.Fatalf("via_space on an explicit grant = %q", pa.ViaSpace)
	}
	if pa.Scopes.Grants(Scope{"defects", "write"}) {
		t.Fatal("space editor powers leaked through the explicit viewer grant")
	}

	// The principal renders the same reach (GrantsIn consults it).
	p := ea.Principal()
	if !p.GrantsIn("pay-web", Scope{"defects", "write"}) {
		t.Fatal("principal missing the space-filled member grant")
	}
	// The UNGROUPED project: the org viewer default (add-rbac-model)
	// reaches every org project read-only — the space grant's "never
	// widens beyond member projects" law now asserts the WRITE powers,
	// which only the space fill could deliver.
	if !p.GrantsIn("shop-api", Scope{"results", "read"}) {
		t.Fatal("org viewer default missing on the ungrouped project")
	}
	if p.GrantsIn("shop-api", Scope{"defects", "write"}) {
		t.Fatal("space editor powers leaked onto the ungrouped project")
	}

	// Unassigning the project drops the inherited access.
	if err := s.UnassignProject(ctx, "sp-pay", "pay-web"); err != nil {
		t.Fatal(err)
	}
	ea, err = s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ea.Projects["pay-web"] != nil {
		t.Fatal("unassigned project still filled by the space grant")
	}

	// Grant-matrix cell: a project MOVED from space A to space B follows
	// B's grants — A's grant no longer fills it (the move is one hop:
	// membership is replaced, the resolution re-reads it).
	seedSpace(t, s, "sp-b")
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, "sp-b", RoleViewer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	// Back under sp-pay first (its editor grant fills), then the move.
	assignSeed(t, s, "pay-web", "sp-pay")
	ea, err = s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pa := ea.Projects["pay-web"]; pa == nil || pa.ViaSpace != "sp-pay" {
		t.Fatalf("pre-move fill wrong: %+v", pa)
	}
	if err := s.AssignProject(ctx, "sp-b", "pay-web", "admin"); err != nil {
		t.Fatal(err)
	}
	ea, err = s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	pa = ea.Projects["pay-web"]
	if pa == nil {
		t.Fatal("move left pay-web unfilled")
	}
	if pa.ViaSpace != "sp-b" {
		t.Fatalf("via_space after the move = %q, want sp-b", pa.ViaSpace)
	}
	if len(pa.Roles) != 1 || pa.Roles[0] != RoleViewer {
		t.Fatalf("post-move roles = %v, want [viewer] from sp-b", pa.Roles)
	}
	if pa.Scopes.Grants(Scope{"defects", "write"}) {
		t.Fatal("the old space's editor powers survived the move")
	}

	// Grant-matrix cell: deleting the space drops the inherited access —
	// role rows CASCADE, projects.space_id SET NULL (ungrouped = out of
	// reach by construction).
	if ok, err := s.DeleteSpace(ctx, "sp-b"); err != nil || !ok {
		t.Fatalf("delete sp-b: ok=%v err=%v", ok, err)
	}
	ea, err = s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ea.Projects["pay-web"] != nil {
		t.Fatal("deleted space's grant still fills its ex-member")
	}
	// pay-api keeps its explicit viewer grant — only the inherited lane died.
	if pa := ea.Projects["pay-api"]; pa == nil || len(pa.Roles) != 1 || pa.Roles[0] != RoleViewer {
		t.Fatalf("explicit grant lost to a space delete: %+v", pa)
	}
}

// TestSpaceGrantStandingFilters pins that space-grant predicates ride
// the same OR/AND semantics as project grants (group OR, user AND).
func TestSpaceGrantStandingFilters(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	ctx := context.Background()
	seedProject(t, s, "pay-api")
	seedSpace(t, s, "sp-pay")
	assignSeed(t, s, "pay-api", "sp-pay")
	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "dev.two", DisplayName: "Dev Two"})
	if err != nil {
		t.Fatal(err)
	}
	ga, err := s.CreateGroup(ctx, model.DefaultOrgID, "g-a", "")
	if err != nil {
		t.Fatal(err)
	}
	gb, err := s.CreateGroup(ctx, model.DefaultOrgID, "g-b", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{ga.ID, gb.ID} {
		if err := s.AddMember(ctx, g, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, ga.ID, "sp-pay", RoleViewer, "env == 'dev'", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, gb.ID, "sp-pay", RoleViewer, "env == 'prod'", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetUserSpaceRole(ctx, model.DefaultOrgID, u.ID, "sp-pay", RoleViewer, "team == 'core'", "admin"); err != nil {
		t.Fatal(err)
	}
	ea, err := s.EffectiveAccess(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	pa := ea.Projects["pay-api"]
	if pa == nil {
		t.Fatal("space grant did not fill")
	}
	got := map[string]bool{}
	for _, f := range pa.StandingFilters {
		got[f.Predicate] = true
	}
	for _, want := range []string{"env == 'dev'", "env == 'prod'", "team == 'core'"} {
		if !got[want] {
			t.Fatalf("standing filter %q missing from %+v", want, pa.StandingFilters)
		}
	}

	// Invalid roles and unknown principals refuse honestly.
	if err := s.SetUserSpaceRole(ctx, model.DefaultOrgID, u.ID, "sp-pay", "root", "", "admin"); err == nil {
		t.Fatal("unknown role accepted")
	}
	if err := s.SetUserSpaceRole(ctx, model.DefaultOrgID, "ghost", "sp-pay", RoleViewer, "", "admin"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user = %v", err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, ga.ID, "ghost", RoleViewer, "", "admin"); !errors.Is(err, ErrSpaceNotFound) {
		t.Fatalf("unknown space = %v", err)
	}
}

// TestSpaceRolesList pins the detail join: GetSpace lists both grant
// lanes, ListUserSpaceRoles the user's own grants.
func TestSpaceRolesList(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedProject(t, s, "pay-api")
	rec, err := s.CreateSpace(ctx, model.DefaultOrgID, "Payments", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "dev.three", DisplayName: "Dev Three"})
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.CreateGroup(ctx, model.DefaultOrgID, "viewers", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, rec.ID, RoleViewer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetUserSpaceRole(ctx, model.DefaultOrgID, u.ID, rec.ID, RoleMaintainer, "", "admin"); err != nil {
		t.Fatal(err)
	}
	detail, err := s.GetSpace(ctx, "", rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Roles) != 2 {
		t.Fatalf("roles = %+v, want 2 entries", detail.Roles)
	}
	if detail.Roles[0].Kind != "group" || detail.Roles[1].Kind != "user" {
		t.Fatalf("lane order = %+v", detail.Roles)
	}
	if detail.Roles[1].Role != RoleMaintainer {
		t.Fatalf("user grant role = %q", detail.Roles[1].Role)
	}
	own, err := s.ListUserSpaceRoles(ctx, u.ID)
	if err != nil || len(own) != 1 || own[0].PrincipalID != rec.ID {
		t.Fatalf("ListUserSpaceRoles = %+v %v", own, err)
	}
	if err := s.ClearUserSpaceRole(ctx, model.DefaultOrgID, u.ID, rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ClearGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, rec.ID); err != nil {
		t.Fatal(err)
	}
	detail, err = s.GetSpace(ctx, "", rec.ID)
	if err != nil || len(detail.Roles) != 0 {
		t.Fatalf("roles after clear = %+v %v", detail.Roles, err)
	}
}

// TestSpaceReservedGeneralSegment pins the URL grammar's reserved
// segment at the creation/rename seam (orgs.ValidateSpaceSegment): no
// space may own the slug "general" — it names the NULL (ungrouped)
// space in /spaces/general/projects/{seg}.
func TestSpaceReservedGeneralSegment(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	for _, name := range []string{"General", "general", " GENERAL "} {
		if _, err := s.CreateSpace(ctx, model.DefaultOrgID, name, "", 0); err == nil {
			t.Fatalf("CreateSpace(%q): want the reserved-segment refusal", name)
		}
	}
	rec, err := s.CreateSpace(ctx, model.DefaultOrgID, "Payments", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	g := "General"
	if _, err := s.UpdateSpace(ctx, rec.ID, &g, nil, nil); err == nil {
		t.Fatal("rename to General: want the reserved-segment refusal")
	}
	if _, err := s.CreateSpace(ctx, model.DefaultOrgID, "General Ledger", "", 0); err != nil {
		t.Fatalf("general-ledger is not the reserved segment: %v", err)
	}
}
