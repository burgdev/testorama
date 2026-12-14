package triage

// jsacl_test.go — THE AUTHORSHIP ACL oracles (openspec
// add-js-detector-runtime, task 6), driven through the REAL access
// resolver the server wires (auth.UserStore.EffectiveAccess): the tier
// ladder (project = maintainer/admin; space = a manager bypassing
// standing filters on EVERY member project, fail closed; org = the owner
// only — the org admin is content-blind); the blind 403 (who + the
// tier's requirement, nothing about any slug — the same for a
// nonexistent one); and the ACTIVATION re-check that fails when the
// world drifted since the draft.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/jsdetector"
)

const jsACLFilter = `status = "failed"` // any stored predicate narrows the reader

// aclEnv is a typed world with the real user store wired as the ACL's
// access resolver.
type aclEnv struct {
	*typedEnv
	users *auth.UserStore
	org   string
}

// newACLEnv builds the vantage world: project pa (the vantage) and pm in
// space spc1, pb ungrouped — all in the default org.
func newACLEnv(t *testing.T) *aclEnv {
	t.Helper()
	e := &aclEnv{typedEnv: newTypedEnv(t), users: nil, org: jsOrgDefault}
	e.users = auth.NewUserStore(e.d)
	e.svc.JSAuthorAccess = e.users.EffectiveAccess
	e.addSpace(t, "spc1", e.org)
	e.addProjectIn(t, "pa", e.org, "spc1")
	e.addProjectIn(t, "pm", e.org, "spc1")
	e.addProjectIn(t, "pb", e.org, "")
	return e
}

// user creates a user of the org with a home-org role. The FIRST user of
// an empty install is forced to owner + instance admin — so the owner is
// created first, everywhere.
func (e *aclEnv) user(t *testing.T, login, orgRole string) *auth.UserRecord {
	t.Helper()
	u, err := e.users.CreateUser(context.Background(), auth.NewUser{
		Login: login, DisplayName: login, Email: login + "@example.test", OrgRole: orgRole, Org: e.org})
	if err != nil {
		t.Fatalf("create user %s: %v", login, err)
	}
	return u
}

// vantage renders the request vantage for a user on project pa.
func (e *aclEnv) vantage(u *auth.UserRecord) jsdetector.Vantage {
	return jsdetector.Vantage{OrgID: e.org, ProjectID: "pa", Actor: "user:" + u.ID, UserID: u.ID}
}

// grant gives a user an explicit per-project role ("" filter = none).
func (e *aclEnv) grant(t *testing.T, u *auth.UserRecord, project, role, standing string) {
	t.Helper()
	if err := e.users.SetUserProjectRole(context.Background(), e.org, u.ID, project, role, standing, "test"); err != nil {
		t.Fatalf("grant %s on %s: %v", role, project, err)
	}
}

// spaceGrant gives a user a space-level role.
func (e *aclEnv) spaceGrant(t *testing.T, u *auth.UserRecord, space, role, standing string) {
	t.Helper()
	if err := e.users.SetUserSpaceRole(context.Background(), e.org, u.ID, space, role, standing, "test"); err != nil {
		t.Fatalf("space grant %s on %s: %v", role, space, err)
	}
}

// caps asserts a whole capability triple.
func (e *aclEnv) caps(t *testing.T, u *auth.UserRecord, want jsdetector.Capabilities) jsdetector.Vantage {
	t.Helper()
	v := e.vantage(u)
	got, err := e.svc.Authorship(context.Background(), v)
	if err != nil {
		t.Fatalf("Authorship: %v", err)
	}
	if got != want {
		t.Fatalf("authorship for %s = org:%v space:%v project:%v, want org:%v space:%v project:%v",
			u.Login, got.Org, got.Space, got.Project, want.Org, want.Space, want.Project)
	}
	return v
}

func cap3(org, space, project bool) jsdetector.Capabilities {
	return jsdetector.Capabilities{Org: org, Space: space, Project: project}
}

// TestJSAuthorshipTierLadder — the no-standing-filter law per tier
// through the real resolver: the owner authors everywhere; the org admin
// is content-blind (nothing); the org maintainer authors at the space
// and project tiers but never the org's; a plain developer authors
// nothing, a developer raised to maintainer in the vantage project
// authors THAT project only; a standing filter on ANY grant fails closed
// at every tier it reaches.
func TestJSAuthorshipTierLadder(t *testing.T) {
	e := newACLEnv(t)
	owner := e.user(t, "owner", auth.OrgOwner)
	e.caps(t, owner, cap3(true, true, true))

	orgAdmin := e.user(t, "orgadmin", auth.OrgAdmin)
	e.caps(t, orgAdmin, cap3(false, false, false))

	orgMaint := e.user(t, "orgmaint", auth.OrgMaintainer)
	e.caps(t, orgMaint, cap3(false, true, true)) // no governance write: never the org tier

	dev := e.user(t, "dev", auth.OrgDeveloper)
	e.caps(t, dev, cap3(false, false, false))

	// a developer raised to maintainer in the vantage project — that
	// project only (no space reach, no org reach)
	raised := e.user(t, "raised", auth.OrgDeveloper)
	e.grant(t, raised, "pa", auth.RoleMaintainer, "")
	e.caps(t, raised, cap3(false, false, true))

	// a filtered developer at every tier: the explicit grant carries a
	// standing filter — fail closed
	filtered := e.user(t, "filtered", auth.OrgDeveloper)
	e.grant(t, filtered, "pa", auth.RoleMaintainer, jsACLFilter)
	e.caps(t, filtered, cap3(false, false, false))

	// a project-admin grant carrying a filter is narrowed too (whatever the role)
	adminFiltered := e.user(t, "adminfiltered", auth.OrgViewer)
	e.grant(t, adminFiltered, "pa", auth.RoleAdmin, jsACLFilter)
	e.caps(t, adminFiltered, cap3(false, false, false))

	// an org maintainer narrowed by a filtered grant on the vantage: the
	// project and the space (pa is a member) fail closed
	narrowedMaint := e.user(t, "narrowedmaint", auth.OrgMaintainer)
	e.grant(t, narrowedMaint, "pa", auth.RoleDeveloper, jsACLFilter)
	e.caps(t, narrowedMaint, cap3(false, false, false))

	// an org OWNER narrowed by a filtered grant on ANOTHER org project:
	// the org tier (its detector reads every project) fails closed; the
	// unfiltered tiers stand
	narrowedOwner := e.user(t, "narrowedowner", auth.OrgOwner)
	e.grant(t, narrowedOwner, "pb", auth.RoleDeveloper, jsACLFilter)
	e.caps(t, narrowedOwner, cap3(false, true, true))
}

// TestJSAuthorshipSpaceAdmin — the space tier is a manager bypassing
// standing filters on EVERY member project: a space-level admin grant
// carries it (the members inherit the grant); an explicit filtered grant
// on ONE member project narrows it — fail closed.
func TestJSAuthorshipSpaceAdmin(t *testing.T) {
	e := newACLEnv(t)
	e.user(t, "owner", auth.OrgOwner)

	spaceAdmin := e.user(t, "spaceadmin", auth.OrgViewer) // no org-level bypass
	e.spaceGrant(t, spaceAdmin, "spc1", auth.RoleAdmin, "")
	e.caps(t, spaceAdmin, cap3(false, true, true)) // pa is filled by the space grant

	// a space grant that itself carries a standing filter is no manager grant
	filteredGrant := e.user(t, "filteredgrant", auth.OrgViewer)
	e.spaceGrant(t, filteredGrant, "spc1", auth.RoleAdmin, jsACLFilter)
	e.caps(t, filteredGrant, cap3(false, false, false))

	// THE NARROWING: a space admin holding an explicit FILTERED grant on
	// one member project (explicit-beats-inherited there) fails closed at
	// the space tier; the vantage project (another member) stands
	narrowed := e.user(t, "narrowspace", auth.OrgViewer)
	e.spaceGrant(t, narrowed, "spc1", auth.RoleAdmin, "")
	e.grant(t, narrowed, "pm", auth.RoleDeveloper, jsACLFilter)
	e.caps(t, narrowed, cap3(false, false, true))

	// an ungrouped vantage has no space tier at all
	ungrouped := jsdetector.Vantage{OrgID: e.org, ProjectID: "pb", Actor: "user:" + spaceAdmin.ID, UserID: spaceAdmin.ID}
	if got, err := e.svc.Authorship(context.Background(), ungrouped); err != nil || got.Space {
		t.Fatalf("an ungrouped vantage has no space tier: %+v %v", got, err)
	}
}

// TestJSAuthorshipStaleRecheckFailsAtActivation — the authoring-time
// check passed, then the space gains a member project the author cannot
// read unfiltered: the activation RE-CHECK fails with the same blind 403,
// the record says why, and the refusal is audited.
func TestJSAuthorshipStaleRecheckFailsAtActivation(t *testing.T) {
	e := newACLEnv(t)
	e.user(t, "owner", auth.OrgOwner)
	ctx := context.Background()
	author := e.user(t, "stale", auth.OrgViewer)
	e.spaceGrant(t, author, "spc1", auth.RoleAdmin, "")
	v := e.vantage(author)

	// authoring time: granted, and the record says so
	rec, forbidden := e.svc.JSACLRecheckFor(ctx, v, jsdetector.TierSpace, "spc1")
	if forbidden != nil || !rec.Granted || rec.Actor != v.Actor || rec.Tier != jsdetector.TierSpace || rec.OwnerID != "spc1" || rec.CheckedAt == 0 {
		t.Fatalf("the authoring-time re-check must be granted and recorded: %+v %v", rec, forbidden)
	}
	// the world drifts: a new member project where the author holds an
	// explicit filtered grant
	e.addProjectIn(t, "pnew", e.org, "spc1")
	e.grant(t, author, "pnew", auth.RoleDeveloper, jsACLFilter)

	var audited []string
	e.svc.Audit = func(_ context.Context, actor, action, target string, before, after any) {
		audited = append(audited, actor+"|"+action+"|"+target)
	}
	if fe := e.svc.AuthorizeJSAuthor(ctx, v, jsdetector.TierSpace, "spc1"); fe == nil {
		t.Fatal("the stale authorship must fail at activation")
	}
	rec, forbidden = e.svc.JSACLRecheckFor(ctx, v, jsdetector.TierSpace, "spc1")
	if forbidden == nil || rec.Granted || !strings.Contains(rec.Reason, jsdetector.Requirement(jsdetector.TierSpace)) {
		t.Fatalf("the activation re-check refuses and names the requirement: %+v %v", rec, forbidden)
	}
	if len(audited) != 1 || !strings.Contains(audited[0], "user:"+author.ID) || !strings.Contains(audited[0], "detector.authorship.refused") || !strings.Contains(audited[0], "js-tier:space") {
		t.Fatalf("the refusal is audited (who, tier — never a slug): %v", audited)
	}
}

// TestJSAuthorshipBlind403 — the refusal names WHO and the TIER's
// requirement and NOTHING about the slug or the row: the check takes no
// slug, so a nonexistent slug and an existing one answer the same; a
// foreign owner answers the same too.
func TestJSAuthorshipBlind403(t *testing.T) {
	e := newACLEnv(t)
	e.user(t, "owner", auth.OrgOwner)
	ctx := context.Background()
	dev := e.user(t, "dev", auth.OrgDeveloper)
	e.grant(t, dev, "pa", auth.RoleDeveloper, jsACLFilter) // the filtered developer
	v := e.vantage(dev)

	// at every tier the filtered developer is refused with the tier's words
	for tier, owner := range map[string]string{
		jsdetector.TierOrg: e.org, jsdetector.TierSpace: "spc1", jsdetector.TierProject: "pa",
	} {
		fe := e.svc.AuthorizeJSAuthor(ctx, v, tier, owner)
		if fe == nil || fe.Actor != v.Actor || fe.Tier != tier || fe.Requirement != jsdetector.Requirement(tier) {
			t.Fatalf("%s tier: the blind 403 names who and the requirement — got %+v", tier, fe)
		}
		if !strings.Contains(fe.Error(), v.Actor) || strings.Contains(fe.Error(), "slug") {
			t.Fatalf("the 403 text: %q", fe.Error())
		}
	}
	// the same 403 for a slug that does not exist and one that does — the
	// ACL never sees a slug (the caller must run it BEFORE any lookup)
	e.addJSDetector(t, e.org, JSTierProject, "pa", "exists")
	a := e.svc.AuthorizeJSAuthor(ctx, v, jsdetector.TierProject, "pa")
	b := e.svc.AuthorizeJSAuthor(ctx, v, jsdetector.TierProject, "pa")
	if a.Error() != b.Error() {
		t.Fatalf("the refusal must not depend on the slug: %q vs %q", a.Error(), b.Error())
	}
	// another project as the owner: the same shape (never whether it exists)
	if fe := e.svc.AuthorizeJSAuthor(ctx, v, jsdetector.TierProject, "no-such-project"); fe == nil || fe.Actor != v.Actor || fe.Requirement != jsdetector.Requirement(jsdetector.TierProject) {
		t.Fatalf("an unknown owner answers the same blind 403: %+v", fe)
	}
	// the org tier's owner must be the vantage's org itself
	owner := e.user(t, "owner2", auth.OrgOwner)
	e.grant(t, owner, "pb", auth.RoleDeveloper, jsACLFilter) // narrowed elsewhere — still fine at other tiers
	if fe := e.svc.AuthorizeJSAuthor(ctx, e.vantage(owner), jsdetector.TierOrg, "some-other-org"); fe == nil {
		t.Fatal("the org tier is authored for the vantage's own org only")
	}
	// a maintainer of the vantage project is granted there, refused elsewhere
	maint := e.user(t, "maint", auth.OrgDeveloper)
	e.grant(t, maint, "pa", auth.RoleMaintainer, "")
	if fe := e.svc.AuthorizeJSAuthor(ctx, e.vantage(maint), jsdetector.TierProject, "pa"); fe != nil {
		t.Fatalf("a project maintainer authors the project tier: %v", fe)
	}
	if fe := e.svc.AuthorizeJSAuthor(ctx, e.vantage(maint), jsdetector.TierProject, "pb"); fe == nil {
		t.Fatal("another project is refused")
	}
}

// TestJSAuthorshipNonMembersAndFailures — operator principals never
// author; a foreign-org user, an unknown user and a disabled membership
// author nothing (no error); an unwired resolver is loud; a resolver
// failure propagates (never a grant on an error).
func TestJSAuthorshipNonMembersAndFailures(t *testing.T) {
	e := newACLEnv(t)
	e.user(t, "owner", auth.OrgOwner)
	ctx := context.Background()

	// an operator principal (no user id)
	got, err := e.svc.Authorship(ctx, jsdetector.Vantage{OrgID: e.org, ProjectID: "pa", Actor: "admin"})
	if err != nil || got != (jsdetector.Capabilities{}) {
		t.Fatalf("operator principals never author: %+v %v", got, err)
	}
	// an unknown user
	got, err = e.svc.Authorship(ctx, jsdetector.Vantage{OrgID: e.org, ProjectID: "pa", Actor: "user:ghost", UserID: "usr_ghost"})
	if err != nil || got != (jsdetector.Capabilities{}) {
		t.Fatalf("an unknown user authors nothing: %+v %v", got, err)
	}
	// a foreign-org user in this org's vantage
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	foreign, err := e.users.CreateUser(ctx, auth.NewUser{Login: "foreign", DisplayName: "f", Email: "f@example.test", OrgRole: auth.OrgOwner, Org: orgB})
	if err != nil {
		t.Fatal(err)
	}
	got, err = e.svc.Authorship(ctx, jsdetector.Vantage{OrgID: e.org, ProjectID: "pa", Actor: "user:" + foreign.ID, UserID: foreign.ID})
	if err != nil || got != (jsdetector.Capabilities{}) {
		t.Fatalf("a foreign-org user authors nothing here: %+v %v", got, err)
	}
	// a suspended membership authors nothing
	suspended := e.user(t, "suspended", auth.OrgOwner)
	if _, _, err := e.users.SetOrgMembership(ctx, e.org, suspended.ID, nil, &[]bool{true}[0]); err != nil {
		t.Fatal(err)
	}
	got, err = e.svc.Authorship(ctx, e.vantage(suspended))
	if err != nil || got != (jsdetector.Capabilities{}) {
		t.Fatalf("a suspended membership authors nothing: %+v %v", got, err)
	}

	// unwired: loud
	svc := NewService(nil, DefaultSettings())
	if _, err := svc.Authorship(ctx, jsdetector.Vantage{OrgID: e.org, ProjectID: "pa", UserID: "usr_x"}); !errors.Is(err, errJSAuthorshipUnwired) {
		t.Fatalf("an unwired resolver must be loud, got %v", err)
	}
	// a resolver failure propagates — never a grant on an error
	e.svc.JSAuthorAccess = func(context.Context, string) (*auth.EffectiveAccess, error) { return nil, errors.New("store down") }
	if _, err := e.svc.Authorship(ctx, e.vantage(e.user(t, "late", auth.OrgOwner))); err == nil {
		t.Fatal("a resolver failure must propagate")
	}
	if _, fe := e.svc.JSACLRecheckFor(ctx, e.vantage(e.user(t, "late2", auth.OrgOwner)), jsdetector.TierProject, "pa"); fe == nil {
		t.Fatal("a resolver failure refuses (fail closed) with the blind 403")
	}
}
