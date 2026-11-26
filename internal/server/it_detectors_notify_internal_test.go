package server

// it_detectors_notify_internal_test.go — the org-governance audience rule
// (openspec add-js-detector-runtime task 9, Zone E): the activation's
// detector.generation.activated event is ORG-scoped (project "", run "")
// and its DEFAULT AUDIENCE is the org's admins. The notify visibility
// gate (visibility.go's orgGovernanceVisible) answers that question per
// audience: an active owner/admin member of the event's org and the
// instance plane see it; a content role (maintainer/developer/viewer)
// and every other org's member do not — the content-blind ruling
// inverted for governance events. Project-scoped events keep their
// standing rule (the regression leg). Internal (package server): the
// gate is the router's unexported seam; the end-to-end routing of the
// event (owner routed, developer skipped) is it_detectors_test.go's
// activation leg.

import (
	"context"
	"net/http"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/model"
)

func TestOrgGovernanceNotifyAudience(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, nil)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	// ORG B (a second tenant) — the cross-org leg.
	const orgB = model.PrefixOrg + "00000000000000000000000002"
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'gov-b', 'Gov B', 0)`, orgB)

	// The default org's cast: the owner (the env's bootstrap absorber —
	// instance_admin + owner), an org admin (content-blind, governance),
	// a maintainer and a viewer (content roles), plus org B's owner.
	var installer string
	if err := e.dbh.Read.QueryRowContext(ctx, `SELECT id FROM users WHERE login = 'sweep.installer'`).Scan(&installer); err != nil {
		t.Fatal(err)
	}
	newUser := func(login, role string) string {
		status, body := e.admin("POST", "/api/v1/admin/users", map[string]any{
			"login": login, "password": "password-one", "display_name": login, "org_role": role})
		if status != http.StatusCreated {
			t.Fatalf("create %s: %d %v", login, status, body)
		}
		return body["data"].(map[string]any)["id"].(string)
	}
	admin := newUser("gov.admin", auth.OrgAdmin)
	maintainer := newUser("gov.maint", auth.OrgMaintainer)
	viewer := newUser("gov.viewer", auth.OrgViewer)
	orgBOwner := newUser("gov.b", auth.OrgOwner)
	must(`UPDATE users SET org_id = ? WHERE id = ?`, orgB, orgBOwner)
	must(`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`, orgB, orgBOwner)

	// Two groups of the default org: one holding the org admin, one
	// holding only the viewer (a group sees what ANY member sees).
	mkGroup := func(name string, user string) {
		status, body := e.admin("POST", "/api/v1/admin/groups", map[string]any{"name": name, "description": "gov"})
		if status != http.StatusCreated {
			t.Fatalf("group %s: %d %v", name, status, body)
		}
		gid := body["data"].(map[string]any)["id"].(string)
		if status, body := e.admin("POST", "/api/v1/admin/groups/"+gid+"/members/"+user, nil); status != http.StatusOK && status != http.StatusCreated {
			t.Fatalf("member %s: %d %v", name, status, body)
		}
	}
	mkGroup("gov-admins", admin)
	mkGroup("gov-viewers", viewer)

	vis := e.srv.notifyVisibility()
	orgA := model.DefaultOrgID
	for _, c := range []struct {
		audience, org string
		want          bool
		why           string
	}{
		{"user:" + installer, orgA, true, "the org owner + instance admin (the default audience)"},
		{"user:" + admin, orgA, true, "the org admin: content-blind, but governance is theirs (the default audience)"},
		{"user:" + maintainer, orgA, false, "a content role never receives the org's governance event"},
		{"user:" + viewer, orgA, false, "a content role never receives the org's governance event"},
		{"user:" + orgBOwner, orgA, false, "another org's owner is outside the tenant boundary"},
		{"user:" + orgBOwner, orgB, true, "org B's owner sees org B's governance events"},
		{"user:" + admin, orgB, false, "the default org's admin is outside org B"},
		{"user:admin", orgA, true, "the operator token's own display key is the instance plane"},
		{"user:anonymous", orgA, true, "the none-mode operator's display key is the instance plane"},
		{"user:nobody-xyz", orgA, false, "an audience that resolves to nothing fails closed"},
		{"group:gov-admins", orgA, true, "a group with the org admin sees it (any member)"},
		{"group:gov-viewers", orgA, false, "a group of content roles does not"},
		{"group:no-such-group", orgA, false, "an unknown group has no member to admit"},
		{"project:p1", orgA, true, "a project broadcast is the admin's call (unchanged)"},
		{"user:" + admin, "", false, "an unstamped event has no audience — fail closed"},
	} {
		got, err := vis(ctx, c.audience, "", "", c.org)
		if err != nil || got != c.want {
			t.Errorf("org-scoped event: vis(%q, org %q) = (%v, %v), want %v — %s", c.audience, c.org, got, err, c.want, c.why)
		}
	}
	// Regression leg: PROJECT-scoped events keep the standing rule — the
	// org viewer floor reaches every org project (run-less project event
	// → visible) and the content-blind admin does not. (That rule does
	// not consult the org: cross-org isolation of project events is the
	// tenancy battery's law — it_notify_isolation_test.go — not the
	// gate's; the governance branch above IS org-bound.)
	proj := "gov-proj"
	if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": proj}); status != http.StatusCreated {
		t.Fatalf("project: %d %v", status, body)
	}
	for _, c := range []struct {
		audience string
		want     bool
		why      string
	}{
		{"user:" + viewer, true, "the org viewer floor reaches every org project"},
		{"user:" + maintainer, true, "the maintainer bypasses standing filters"},
		{"user:" + admin, false, "the content-blind admin reads no org content"},
	} {
		got, err := vis(ctx, c.audience, proj, "", orgA)
		if err != nil || got != c.want {
			t.Errorf("project-scoped event: vis(%q, %q) = (%v, %v), want %v — %s", c.audience, proj, got, err, c.want, c.why)
		}
	}
}
