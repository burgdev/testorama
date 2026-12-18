package auth

// users_oidc_test.go — the store's provisioning pins (openspec
// add-oidc-jit-provisioning, design §10): the creation that never
// bootstraps (P6's second leg, P1's store half), the sync's decision
// table row by row (P10, P11, D3), the sticky hand walked through D1's
// sequence (P12; M12, M12b, M12c, M12d), the one transaction (M12e),
// the last owner (P13), the suspension (P14) and the instance-admin flag
// (P15, M15, M15b).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// strp is users_test.go's; boolp is the bool twin.
func boolp(b bool) *bool { return &b }

type provisionStore struct {
	t   *testing.T
	d   *db.DB
	s   *UserStore
	ctx context.Context
	org string
}

// newProvisionStore binds a store over a fresh database; with absorb, the
// first-user bootstrap absorber (an owner made through the admin path) is
// created first so the fixtures below behave exactly as requested.
func newProvisionStore(t *testing.T, absorb bool) *provisionStore {
	t.Helper()
	p := &provisionStore{t: t, d: testDB(t), ctx: context.Background(), org: model.DefaultOrgID}
	p.s = NewUserStore(p.d)
	if absorb {
		p.admin("env.installer", OrgViewer)
	}
	return p
}

// admin creates an account the administrator's way (CreateUser): the
// record is empty — a PRE-EXISTING account to the map.
func (p *provisionStore) admin(login, role string) *UserRecord {
	p.t.Helper()
	rec, err := p.s.CreateUser(p.ctx, NewUser{Login: login, DisplayName: login, OrgRole: role, Org: p.org})
	if err != nil {
		p.t.Fatalf("CreateUser(%s): %v", login, err)
	}
	return rec
}

// jit creates an account the single sign-on way (CreateUserFromOIDC): the
// record carries the role it gave.
func (p *provisionStore) jit(login, role string) *UserRecord {
	p.t.Helper()
	rec, err := p.s.CreateUserFromOIDC(p.ctx, NewUser{Login: login, Email: login + "@corp.example", OrgRole: role, Org: p.org})
	if err != nil {
		p.t.Fatalf("CreateUserFromOIDC(%s): %v", login, err)
	}
	return rec
}

func (p *provisionStore) get(id string) *UserRecord {
	p.t.Helper()
	rec, err := p.s.GetUserInOrg(p.ctx, p.org, id)
	if err != nil {
		p.t.Fatalf("GetUserInOrg(%s): %v", id, err)
	}
	return rec
}

// row reads the RAW membership row (the stored role and its disabled
// flag), the shape the sync compares.
func (p *provisionStore) row(id string) (role string, disabled int) {
	p.t.Helper()
	if err := p.d.Read.QueryRowContext(p.ctx, p.d.Rebind(
		`SELECT role, disabled FROM org_members WHERE user_id = ? AND org_id = ?`), id, p.org).Scan(&role, &disabled); err != nil {
		p.t.Fatalf("membership row: %v", err)
	}
	return role, disabled
}

func (p *provisionStore) derive(role string) *OIDCDerivedRole {
	return &OIDCDerivedRole{Role: role, Via: "default"}
}

func (p *provisionStore) apply(id string, derived *OIDCDerivedRole, takeover bool) ([]OIDCRoleEvent, string) {
	p.t.Helper()
	ev, v, err := p.s.ApplyOIDCOrgRole(p.ctx, p.org, id, "groups", derived, takeover)
	if err != nil {
		p.t.Fatalf("ApplyOIDCOrgRole: %v", err)
	}
	return ev, v
}

func (p *provisionStore) setRole(id, role string) {
	p.t.Helper()
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, id, strp(role), nil); err != nil {
		p.t.Fatalf("SetOrgMembership(%s → %s): %v", id, role, err)
	}
}

// TestCreateUserFromOIDCNeverBootstraps is P6's second leg and P1's store
// half: on an EMPTY table the just-in-time creation writes
// instance_admin false and the GIVEN role (M6b: the bootstrapping
// CreateUser would mint the instance admin and owner), the record with
// it, the display name cut at 128 runes; a password or the flag is
// refused; the admin path's first-user law is untouched; CountUsers and
// the unique keys read as before.
func TestCreateUserFromOIDCNeverBootstraps(t *testing.T) {
	p := newProvisionStore(t, false)
	if n, err := p.s.CountUsers(p.ctx); err != nil || n != 0 {
		t.Fatalf("CountUsers on an empty table = %d, %v", n, err)
	}
	rec, err := p.s.CreateUserFromOIDC(p.ctx, NewUser{Login: "Alice.Zhang", Email: "Alice@Corp.Example.com",
		DisplayName: strings.Repeat("n", OIDCDisplayNameMaxRunes+40), OrgRole: OrgDeveloper, Org: p.org})
	if err != nil {
		t.Fatalf("CreateUserFromOIDC: %v", err)
	}
	if rec.InstanceAdmin || rec.OrgRole != OrgDeveloper || rec.OIDCAppliedRole != OrgDeveloper ||
		rec.Login != "alice.zhang" || rec.Email != "alice@corp.example.com" || utf8.RuneCountInString(rec.DisplayName) != OIDCDisplayNameMaxRunes {
		t.Fatalf("created = %+v", rec)
	}
	got := p.get(rec.ID)
	if got.InstanceAdmin || got.OrgRole != OrgDeveloper || got.OIDCAppliedRole != OrgDeveloper || got.OIDCRoleByHand {
		t.Fatalf("stored = %+v (the first-user bootstrap must never run here)", got)
	}
	if role, _ := p.row(rec.ID); role != OrgDeveloper {
		t.Fatalf("membership role = %q", role)
	}
	if n, err := p.s.CountUsers(p.ctx); err != nil || n != 1 {
		t.Fatalf("CountUsers = %d, %v", n, err)
	}
	for name, nu := range map[string]NewUser{
		"a password": {Login: "pw", Email: "pw@corp.example", Password: "secret", Org: p.org},
		"the flag":   {Login: "flag", Email: "flag@corp.example", InstanceAdmin: true, Org: p.org},
		"no email":   {Login: "noemail", Org: p.org},
	} {
		if _, err := p.s.CreateUserFromOIDC(p.ctx, nu); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	if _, err := p.s.CreateUserFromOIDC(p.ctx, NewUser{Login: "alice.zhang", Email: "other@corp.example", OrgRole: OrgViewer, Org: p.org}); !errors.Is(err, ErrLoginTaken) {
		t.Fatalf("a taken login = %v, want ErrLoginTaken", err)
	}
	if _, err := p.s.CreateUserFromOIDC(p.ctx, NewUser{Login: "other", Email: "Alice@Corp.Example.com", OrgRole: OrgViewer, Org: p.org}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("a taken email = %v, want ErrEmailTaken", err)
	}
	// The admin path's first-user law is untouched: on an empty table the
	// bootstrapping CreateUser still mints the instance admin and owner.
	p2 := newProvisionStore(t, false)
	first := p2.admin("first", OrgViewer)
	if !first.InstanceAdmin || first.OrgRole != OrgOwner || first.OIDCAppliedRole != "" {
		t.Fatalf("the admin path's first user = %+v, want instance admin + owner and an empty record", first)
	}
}

// TestApplyOIDCOrgRoleTable walks design §6's rows 1, 4, 4′, 6 and 7 on
// a pre-existing and a created account.
func TestApplyOIDCOrgRoleTable(t *testing.T) {
	p := newProvisionStore(t, true)
	pre := p.admin("pre", OrgMaintainer) // record empty — pre-existing
	jit := p.jit("jit", OrgDeveloper)    // record developer

	// Row 6 — the steady state (C = A = R): nothing written, no row (D3,
	// M10c: an audit row on an unchanged role).
	ev, v := p.apply(jit.ID, p.derive(OrgDeveloper), false)
	if v != OIDCRoleSteady || len(ev) != 0 {
		t.Fatalf("steady state = %q %v, want steady and no row", v, ev)
	}
	if g := p.get(jit.ID); g.OrgRole != OrgDeveloper || g.OIDCAppliedRole != OrgDeveloper {
		t.Fatalf("the steady state wrote something: %+v", g)
	}

	// Row 7 — APPLY (C = A ≠ R): the role, the record, one row.
	ev, v = p.apply(jit.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleApplied || len(ev) != 1 || ev[0].Action != OIDCRoleApplied ||
		ev[0].Before["org_role"] != OrgDeveloper || ev[0].After["org_role"] != OrgViewer ||
		ev[0].After["via"] != "default" || ev[0].After["matched"] != "" {
		t.Fatalf("apply = %q %v", v, ev)
	}
	if g := p.get(jit.ID); g.OrgRole != OrgViewer || g.OIDCAppliedRole != OrgViewer {
		t.Fatalf("after apply = %+v", g)
	}

	// Row 1 — the claim is ABSENT: one row, nothing else.
	ev, v = p.apply(jit.ID, nil, false)
	if v != OIDCRoleAbsent || len(ev) != 1 || ev[0].After["claim"] != "groups" || ev[0].After["org_role"] != OrgViewer || ev[0].Before["org_role"] != OrgViewer {
		t.Fatalf("absent = %q %v", v, ev)
	}
	if g := p.get(jit.ID); g.OrgRole != OrgViewer || g.OIDCAppliedRole != OrgViewer {
		t.Fatalf("an absent claim changed something: %+v", g)
	}

	// Row 4 — a PRE-EXISTING account, the take-over key off, R ≠ C: NAMED
	// (one deferred row), nothing written (M11: applied without the key).
	ev, v = p.apply(pre.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleDeferred || len(ev) != 1 || ev[0].Action != OIDCRoleDeferred ||
		ev[0].Before["org_role"] != OrgMaintainer || ev[0].After["org_role"] != OrgMaintainer || ev[0].After["wanted"] != OrgViewer {
		t.Fatalf("deferred = %q %v", v, ev)
	}
	if g := p.get(pre.ID); g.OrgRole != OrgMaintainer || g.OIDCAppliedRole != "" || g.OIDCRoleByHand {
		t.Fatalf("a pre-existing account was changed under the key off: %+v", g)
	}
	// Row 4 with R = C: nothing to name — no row, still pre-existing.
	if ev, v = p.apply(pre.ID, p.derive(OrgMaintainer), false); v != OIDCRoleSteady || len(ev) != 0 {
		t.Fatalf("deferred with nothing to name = %q %v", v, ev)
	}
	if g := p.get(pre.ID); g.OIDCAppliedRole != "" {
		t.Fatalf("an agreed pre-existing account was adopted silently: %+v", g)
	}

	// Row 4′ — the take-over key on: R = C → ADOPTED (the record, one row, no change).
	ev, v = p.apply(pre.ID, p.derive(OrgMaintainer), true)
	if v != OIDCRoleAdopted || len(ev) != 1 || ev[0].Action != OIDCRoleAdopted || ev[0].After["org_role"] != OrgMaintainer {
		t.Fatalf("adopted = %q %v", v, ev)
	}
	if g := p.get(pre.ID); g.OrgRole != OrgMaintainer || g.OIDCAppliedRole != OrgMaintainer {
		t.Fatalf("after adopt = %+v", g)
	}
	// Adopted once, it follows the map whatever the key is later set to.
	ev, v = p.apply(pre.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleApplied || len(ev) != 1 || ev[0].Action != OIDCRoleApplied {
		t.Fatalf("an adopted account under the key off = %q %v", v, ev)
	}
	if g := p.get(pre.ID); g.OrgRole != OrgViewer || g.OIDCAppliedRole != OrgViewer {
		t.Fatalf("after apply on the adopted account = %+v", g)
	}
}

// TestApplyOIDCOrgRoleStickyHand is P12 — D1's sequence walked step by
// step: the edit (released, the mark set), the dip (the claim absent),
// the return with a derived value EQUAL to the stored hand value (the
// round-1 trap: no re-arm — M12c), the hand-back (resumed — M12d), the
// map governing again (M12: the compare dropped would apply at the
// edit; M12b: the mark ignored would apply at the kept steps).
func TestApplyOIDCOrgRoleStickyHand(t *testing.T) {
	p := newProvisionStore(t, true)
	u := p.jit("alice", OrgDeveloper)
	expect := func(step string, ev []OIDCRoleEvent, v, wantV string, wantEvents ...string) {
		t.Helper()
		if v != wantV || len(ev) != len(wantEvents) {
			t.Fatalf("%s: verdict %q events %v, want %q %v", step, v, ev, wantV, wantEvents)
		}
		for i, w := range wantEvents {
			if ev[i].Action != w {
				t.Fatalf("%s: event %d = %s, want %s", step, i, ev[i].Action, w)
			}
		}
	}
	state := func(step, role, record string, hand bool) {
		t.Helper()
		if g := p.get(u.ID); g.OrgRole != role || g.OIDCAppliedRole != record || g.OIDCRoleByHand != hand {
			t.Fatalf("%s: state = role %q record %q hand %v, want %q %q %v", step, g.OrgRole, g.OIDCAppliedRole, g.OIDCRoleByHand, role, record, hand)
		}
	}

	// The creating sign-in: the map derives developer — row 6, nothing.
	ev, v := p.apply(u.ID, p.derive(OrgDeveloper), false)
	expect("creating sign-in", ev, v, OIDCRoleSteady)
	state("creating sign-in", OrgDeveloper, OrgDeveloper, false)

	// An administrator demotes by hand, then signs in: row 5 — RELEASED,
	// the mark set, one row naming the stored role and the record.
	p.setRole(u.ID, OrgViewer)
	ev, v = p.apply(u.ID, p.derive(OrgDeveloper), false)
	expect("the edit", ev, v, OIDCRoleReleased, OIDCRoleReleased)
	if ev[0].After["org_role"] != OrgViewer || ev[0].After["record"] != OrgDeveloper || ev[0].Before["org_role"] != OrgDeveloper {
		t.Fatalf("released row = %v", ev[0])
	}
	state("the edit", OrgViewer, OrgDeveloper, true)

	// The IdP dips — the claim is ABSENT: row 1, one absent row, nothing else.
	ev, v = p.apply(u.ID, nil, false)
	expect("the dip", ev, v, OIDCRoleAbsent, OIDCRoleAbsent)
	if ev[0].After["claim"] != "groups" || ev[0].After["org_role"] != OrgViewer {
		t.Fatalf("absent row = %v", ev[0])
	}
	state("the dip", OrgViewer, OrgDeveloper, true)

	// The IdP returns deriving VIEWER — EQUAL to the stored hand value:
	// row 2, kept, no row, no write. A re-arm by value would record
	// viewer here and apply developer at the next step (M12c).
	ev, v = p.apply(u.ID, p.derive(OrgViewer), false)
	expect("the trap moment", ev, v, OIDCRoleKept)
	state("the trap moment", OrgViewer, OrgDeveloper, true)
	// And developer again: still kept — the demotion is never undone.
	ev, v = p.apply(u.ID, p.derive(OrgDeveloper), false)
	expect("the return", ev, v, OIDCRoleKept)
	state("the return", OrgViewer, OrgDeveloper, true)

	// The hand-back: the administrator sets the role to the record's value
	// (developer); the map derives developer — row 3: RESUMED, one row,
	// then row 6 (nothing more).
	p.setRole(u.ID, OrgDeveloper)
	ev, v = p.apply(u.ID, p.derive(OrgDeveloper), false)
	expect("the hand-back", ev, v, OIDCRoleResumed, OIDCRoleResumed)
	state("the hand-back", OrgDeveloper, OrgDeveloper, false)

	// The map governs again: the IdP removes the group — row 7.
	ev, v = p.apply(u.ID, p.derive(OrgViewer), false)
	expect("the map governs", ev, v, OIDCRoleApplied, OIDCRoleApplied)
	state("the map governs", OrgViewer, OrgViewer, false)

	// A second hand, then a hand-back with ANOTHER derived role: both rows,
	// in order.
	p.setRole(u.ID, OrgMaintainer)
	ev, v = p.apply(u.ID, p.derive(OrgViewer), false)
	expect("the second hand", ev, v, OIDCRoleReleased, OIDCRoleReleased)
	p.setRole(u.ID, OrgViewer) // = the record → the hand-back
	ev, v = p.apply(u.ID, p.derive(OrgDeveloper), false)
	expect("resumed, then applied", ev, v, OIDCRoleApplied, OIDCRoleResumed, OIDCRoleApplied)
	state("resumed, then applied", OrgDeveloper, OrgDeveloper, false)
}

// TestApplyOIDCOrgRoleOneTransaction is D2's pin (M12e): the compare
// runs INSIDE the write's transaction under the org's governance lock,
// so an administrator's edit landing between the compare and the write
// cannot be overwritten — it waits for the commit and stands. The hook
// receives the compare's transaction: nil under a mutant that moved the
// compare outside it, where the edit lands at once and is overwritten.
func TestApplyOIDCOrgRoleOneTransaction(t *testing.T) {
	p := newProvisionStore(t, true)
	u := p.jit("alice", OrgDeveloper) // C = A = developer
	edited := make(chan error, 1)
	var hookTx *sql.Tx
	oidcRoleSyncHook = func(stage string, tx *sql.Tx) {
		hookTx = tx
		edit := func() {
			_, _, err := p.s.SetOrgMembership(p.ctx, p.org, u.ID, strp(OrgMaintainer), nil)
			edited <- err
		}
		if tx == nil {
			edit() // the compare ran outside the transaction: nothing is held
			return
		}
		go edit() // the transaction holds the single writer: the edit waits for the commit
	}
	t.Cleanup(func() { oidcRoleSyncHook = nil })
	ev, v, err := p.s.ApplyOIDCOrgRole(p.ctx, p.org, u.ID, "groups", p.derive(OrgViewer), false)
	if err != nil {
		t.Fatalf("ApplyOIDCOrgRole: %v", err)
	}
	if hookTx == nil {
		t.Fatal("the compare ran outside the write's transaction (M12e)")
	}
	if v != OIDCRoleApplied || len(ev) != 1 {
		t.Fatalf("verdict %q events %v, want applied once", v, ev)
	}
	if err := <-edited; err != nil {
		t.Fatalf("the administrator's edit: %v", err)
	}
	g := p.get(u.ID)
	if g.OrgRole != OrgMaintainer || g.OIDCAppliedRole != OrgViewer {
		t.Fatalf("the administrator's edit was overwritten by the sync's write: role %q record %q, want maintainer / viewer", g.OrgRole, g.OIDCAppliedRole)
	}
	// The next sign-in sees the hand and releases the account to it.
	ev, v = p.apply(u.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleReleased || len(ev) != 1 {
		t.Fatalf("the sign-in after the edit = %q %v, want released", v, ev)
	}
}

// TestApplyOIDCOrgRoleLastOwner is P13: the org's only active owner is
// never demoted by the map — the write is refused (one `refused` row
// naming the guard and the wanted role), the role and the record stay,
// at every sign-in until a second owner exists (M13).
func TestApplyOIDCOrgRoleLastOwner(t *testing.T) {
	p := newProvisionStore(t, true)
	absorber, err := p.s.GetUserByLogin(p.ctx, "env.installer")
	if err != nil {
		t.Fatalf("the absorber: %v", err)
	}
	boss := p.jit("boss", OrgOwner)   // a platform-admin the map gave owner
	p.setRole(absorber.ID, OrgViewer) // allowed: boss is an owner too
	for i := 0; i < 2; i++ {
		ev, v := p.apply(boss.ID, p.derive(OrgViewer), false)
		if v != OIDCRoleRefused || len(ev) != 1 || ev[0].Action != OIDCRoleRefused ||
			ev[0].Before["org_role"] != OrgOwner || ev[0].After["org_role"] != OrgOwner ||
			ev[0].After["wanted"] != OrgViewer || ev[0].After["reason"] != "last-owner" {
			t.Fatalf("sign-in %d = %q %v", i+1, v, ev)
		}
		if g := p.get(boss.ID); g.OrgRole != OrgOwner || g.OIDCAppliedRole != OrgOwner {
			t.Fatalf("sign-in %d changed the last owner: %+v", i+1, g)
		}
	}
	// A second owner appearing lets the demotion land.
	p.admin("owner2", OrgOwner)
	ev, v := p.apply(boss.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleApplied || len(ev) != 1 {
		t.Fatalf("with a second owner = %q %v, want applied", v, ev)
	}
	if g := p.get(boss.ID); g.OrgRole != OrgViewer || g.OIDCAppliedRole != OrgViewer {
		t.Fatalf("after the demotion landed: %+v", g)
	}
}

// TestApplyOIDCOrgRoleSuspensionStays is P14: the sync changes the stored
// role of a suspended membership and never lifts the suspension (M14).
func TestApplyOIDCOrgRoleSuspensionStays(t *testing.T) {
	p := newProvisionStore(t, true)
	u := p.jit("alice", OrgDeveloper)
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, u.ID, nil, boolp(true)); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if role, disabled := p.row(u.ID); role != OrgDeveloper || disabled != 1 {
		t.Fatalf("suspended row = %q %d", role, disabled)
	}
	ev, v := p.apply(u.ID, p.derive(OrgMaintainer), false)
	if v != OIDCRoleApplied || len(ev) != 1 {
		t.Fatalf("verdict %q %v, want applied", v, ev)
	}
	if role, disabled := p.row(u.ID); role != OrgMaintainer || disabled != 1 {
		t.Fatalf("after the sync the row = %q %d, want the role changed and the suspension kept", role, disabled)
	}
	if r, active := p.s.Membership(p.ctx, u.ID, p.org); active || r != "" {
		t.Fatalf("the suspension was lifted: %q %v", r, active)
	}
	// The listing shape carries the RAW stored role of a suspended row
	// (the door is Membership's, asserted above); the record follows.
	if g := p.get(u.ID); g.OrgRole != OrgMaintainer || g.OIDCAppliedRole != OrgMaintainer {
		t.Fatalf("after the sync = %+v", g)
	}
}

// TestApplyOIDCOrgRoleNeverWritesTheFlag is P15 at the store: a created
// account's flag is false, a claim mapping to owner sets the org role
// and never the flag (M15), and the sync never clears a hand-set flag
// (M15b).
func TestApplyOIDCOrgRoleNeverWritesTheFlag(t *testing.T) {
	p := newProvisionStore(t, true)
	u := p.jit("alice", OrgViewer)
	if p.get(u.ID).InstanceAdmin {
		t.Fatal("a created account carries the instance-admin flag")
	}
	ev, v := p.apply(u.ID, &OIDCDerivedRole{Role: OrgOwner, Via: "map:platform-admin", Matched: "platform-admin"}, false)
	if v != OIDCRoleApplied || len(ev) != 1 || ev[0].After["via"] != "map:platform-admin" || ev[0].After["matched"] != "platform-admin" {
		t.Fatalf("verdict %q %v", v, ev)
	}
	if g := p.get(u.ID); g.OrgRole != OrgOwner || g.InstanceAdmin {
		t.Fatalf("a claim mapping to owner wrote the flag or missed the role: %+v", g)
	}
	if _, err := p.s.UpdateUser(p.ctx, u.ID, UserUpdate{InstanceAdmin: boolp(true)}); err != nil {
		t.Fatalf("set the flag by hand: %v", err)
	}
	ev, v = p.apply(u.ID, p.derive(OrgViewer), false)
	if v != OIDCRoleApplied || len(ev) != 1 {
		t.Fatalf("verdict %q %v", v, ev)
	}
	if g := p.get(u.ID); !g.InstanceAdmin || g.OrgRole != OrgViewer {
		t.Fatalf("the sync touched the hand-set flag: %+v", g)
	}
}

// TestSetOrgMembershipGuardsUserDisabledSoleOwner is the admin route's own
// guard, pinned beside the sync's (the code review's D1): a USER-disabled
// sole owner — a state the guarded routes cannot reach (disabling the sole
// ACTIVE owner is refused), forced here by a direct update — cannot be
// demoted or suspended through SetOrgMembership: ErrLastOwner answers, as
// on main. The sync never runs for a disabled user (the callback refuses
// the sign-in before it), so the seam needs no user-disabled clause:
// setOrgMembershipTx is the admin route's guard lifted out UNCHANGED (the
// master's ruling on design §8).
func TestSetOrgMembershipGuardsUserDisabledSoleOwner(t *testing.T) {
	p := newProvisionStore(t, false)          // an empty table
	owner := p.admin("first", OrgViewer)      // the first-user law: instance admin + owner
	other := p.admin("second", OrgMaintainer) // a non-owner beside the sole owner
	_ = other
	if _, err := p.d.Write.ExecContext(p.ctx, `UPDATE users SET disabled = 1 WHERE id = ?`, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, owner.ID, strp(OrgViewer), nil); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("a user-disabled sole owner was DEMOTED through the admin route: err = %v, want ErrLastOwner", err)
	}
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, owner.ID, nil, boolp(true)); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("a user-disabled sole owner was SUSPENDED through the admin route: err = %v, want ErrLastOwner", err)
	}
	if role, disabled := p.row(owner.ID); role != OrgOwner || disabled != 0 {
		t.Fatalf("the membership moved: role %q disabled %d, want owner / 0", role, disabled)
	}
	// The user enabled again: still the sole ACTIVE owner, still refused.
	if _, err := p.d.Write.ExecContext(p.ctx, `UPDATE users SET disabled = 0 WHERE id = ?`, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, owner.ID, strp(OrgViewer), nil); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("the sole active owner was demoted: err = %v, want ErrLastOwner", err)
	}
	// A second owner lets the demotion land (the guard counts, never blocks).
	p.admin("third", OrgOwner)
	if _, _, err := p.s.SetOrgMembership(p.ctx, p.org, owner.ID, strp(OrgViewer), nil); err != nil {
		t.Fatalf("with a second owner the demotion must land: %v", err)
	}
}
