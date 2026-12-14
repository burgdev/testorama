// it_security_tenancyguard_test.go — the SENSITIVITY GUARD (openspec
// add-security-gates task 4.6, tenancy-isolation spec "Matrix proves its
// own sensitivity"): with the test-only tenant-predicate bypass armed
// (auth.ArmTenancyBypassForTest — the org-stamp seam, see
// internal/auth/tenancyguard.go), a cross-tenant request the isolation
// suite expects to 404 must instead answer 200 with the foreign org's
// data. A matrix that cannot fail proves nothing; this test is the
// proof it can.
package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/model"
)

// TestSecurityTenancyGuardMatrixFailsOnBypass — the org-plane predicate
// (orgScope's own-org check, fed by the middleware's org stamp) is
// deliberately broken; the cross-org members read that 404s honestly
// must LEAK while the bypass is on, and restore to the no-leak 404 the
// moment it is off.
func TestSecurityTenancyGuardMatrixFailsOnBypass(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, nil)
	// ORG B + a PURE org-B owner (no instance flag — the operations
	// plane would pass orgScope's check by design and prove nothing).
	const orgB = "org_00000000000000000000000002"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'guard-b', 'Guard B', 0)`), orgB); err != nil {
		t.Fatal(err)
	}
	bUser := e.createUser(t, "guard.orgb.owner", false)
	for _, q := range []string{
		`UPDATE users SET org_id = ? WHERE id = ?`,
		`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`,
	} {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), orgB, bUser); err != nil {
			t.Fatal(err)
		}
	}
	bTok := e.login(t, "guard.orgb.owner")

	// The probe: org-B owner reads org A's (the default org's) member
	// list — foreign org, the honest answer is the no-leak 404.
	const probe = "/api/v1/admin/orgs/" + model.DefaultOrgID + "/members"

	if status, raw := e.raw(http.MethodGet, probe, bTok, "", nil); status != http.StatusNotFound {
		t.Fatalf("BASELINE: cross-org members read = %d, want the no-leak 404 (body %s)", status, rlTrunc(raw, 160))
	}

	// ARM the bypass — the guard's whole point: the SAME probe must now
	// fail loudly (200 + org A's member data). If it still 404s, the
	// matrix is insensitive to this predicate rot and the guard is red.
	auth.ArmTenancyBypassForTest(true)
	t.Cleanup(func() { auth.ArmTenancyBypassForTest(false) })
	status, raw := e.raw(http.MethodGet, probe, bTok, "", nil)
	if status == http.StatusNotFound {
		t.Fatal("GUARD FAILURE: the bypass is armed but the cross-org read still 404s — the isolation suite is INSENSITIVE to the org predicate (the matrix cannot fail)")
	}
	if status != http.StatusOK {
		t.Fatalf("armed probe = %d, want the leaking 200 (body %s)", status, rlTrunc(raw, 160))
	}
	if !strings.Contains(raw, "sweep.installer") {
		t.Errorf("armed probe 200 but the foreign org's member (sweep.installer) is absent: %s", rlTrunc(raw, 200))
	}

	// DISARM — the honest answer must return immediately.
	auth.ArmTenancyBypassForTest(false)
	if status, raw := e.raw(http.MethodGet, probe, bTok, "", nil); status != http.StatusNotFound {
		t.Fatalf("post-guard: cross-org members read = %d, want the restored no-leak 404 (body %s)", status, rlTrunc(raw, 160))
	}
}
