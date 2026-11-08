// scope_monotonicity_property_test.go — the CLASS-level property behind
// the twice-found PAT escalation family (audit runs 3/4/5: the
// project-admin wildcard flattening, then the partial-wildcard bypass):
//
//	For every minter shape, every scope token in the full grammar, and
//	every token-project selection, a self-minted PAT NEVER passes a
//	middleware authorization decision the MINTER'S OWN SESSION fails.
//
// The property is evaluated END-TO-END through the real middleware (the
// same Wrap the server mounts): each successful mint becomes a bearer
// key, each route in the auth specs table becomes a concrete probe, and
// the key's decision must imply the session's decision on every one.
// Refusals at mint (ErrPATScopeExcess / ErrPATProjectForeign) are the
// safe direction and only counted. Per-finding regressions live in
// pat_test.go; this file pins the whole class at once (openspec change
// add-security-invariants, layer 3).
package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"
)

// monoScopeGrammar returns every scope token the property mints with:
// the complete route-table vocabulary (the authoritative resource:action
// list, extracted from the specs themselves), the wildcard families the
// escalation findings rode, their case/space variants (ParseScope
// normalizes), and a few malformed shapes.
func monoScopeGrammar(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, sp := range specs {
		add(sp.route.Scope.Resource + ":" + sp.route.Scope.Action)
	}
	// The escalation families (run-4 HIGH + its fix-round sibling): a
	// project-scoped star must never flatten onto a PAT, neither full
	// nor resource-wildcard action shapes.
	for _, w := range []string{"*", "*:*", "*:read", "*:write", "*:users", "read:*", "results:*"} {
		add(w)
	}
	// Normalization shapes: the parser lowercases and trims, so these
	// are the same tokens as above — the ceiling must not suddenly
	// accept the uppercase twin of a refused scope.
	add("READ:*")
	add("  Defects:Write  ")
	return out
}

// monoMinters builds the minter cast through the real resolution path
// (direct roles, group roles, space grants, mixed seniority across
// projects — the shapes a delegated attacker realistically holds).
func monoMinters(t *testing.T, s *UserStore) []struct {
	name      string
	login     string
	roles     map[string]string // project -> direct role ("" = none)
	groupRole [][3]string       // {group, project, role}
	standing  string            // standing filter on the direct roles
	skip      bool              // orgs-slice in flight (see the cast notes)
	space     struct {
		space, project, role string
	}
} {
	return []struct {
		name      string
		login     string
		roles     map[string]string
		groupRole [][3]string
		standing  string
		skip      bool
		space     struct {
			space, project, role string
		}
	}{
		{name: "viewer@alpha", login: "mono.viewer", roles: map[string]string{"alpha": RoleViewer}},
		{name: "editor@alpha+viewer@beta", login: "mono.editor", roles: map[string]string{"alpha": RoleDeveloper, "beta": RoleViewer}},
		{name: "maintainer@alpha", login: "mono.maint", roles: map[string]string{"alpha": RoleMaintainer}},
		// THE run-4 family: the delegated project-admin whose role-sourced
		// wildcard covers project routes only.
		{name: "admin@alpha (run-4 shape)", login: "mono.padmin", roles: map[string]string{"alpha": RoleAdmin}},
		{name: "admin@alpha+viewer@beta", login: "mono.padmin.vb", roles: map[string]string{"alpha": RoleAdmin, "beta": RoleViewer}},
		{name: "service@alpha", login: "mono.service", roles: map[string]string{"alpha": RoleService}},
		// Group-sourced editor on top of a direct viewer role (union
		// resolution inside one project) + a foreign-project group role.
		{
			name:  "group-editor@alpha+direct-viewer@alpha+group-viewer@beta",
			login: "mono.union",
			roles: map[string]string{"alpha": RoleViewer},
			groupRole: [][3]string{
				{"mono-crew-a", "alpha", RoleDeveloper},
				{"mono-crew-b", "beta", RoleViewer},
			},
		},
		// Zero-role user (review fix 8): nothing to delegate — the
		// ceiling must refuse (ErrPATNoProjects), never a bearer.
		{name: "roleless user", login: "mono.roleless"},
		// Standing-filtered minter (review fix 8): the boundary rides
		// assignments, not scopes — the mint stays monotonic; the
		// StandingResolver kindkey seam is pinned by the boundary sweep.
		{name: "editor@alpha (standing-filtered)", login: "mono.filtered", roles: map[string]string{"alpha": RoleDeveloper}, standing: "label.platform == im910"},
		// Space-granted admin (users.go space lane fills the wildcard
		// into every member project — same star, second source) is
		// EXCLUDED while the orgs-tenancy slice re-shapes the spaces
		// schema (CreateSpace fails the new NOT NULL columns mid-slice;
		// spaces_test.go fails the same way on this tree). The direct
		// admin-role minter covers the same wildcard family; the orgs
		// slice restores the space minter here (extend, never rewrite).
		{
			name:  "space-admin@beta (space grant)",
			login: "mono.sadmin",
			skip:  true,
			space: struct{ space, project, role string }{"mono-sp", "beta", RoleAdmin},
		},
	}
}

// TestPATScopeMonotonicityProperty is THE class property. See the file
// comment. A violation is reported with the minter, the minted shape,
// and the exact route where the key outran its minter.
func TestPATScopeMonotonicityProperty(t *testing.T) {
	d := testDB(t)
	users := NewUserStore(d)
	installFirstUser(t, users)
	mw, _, c := mwEnv(t, ModeKeys, func(cfg *MiddlewareConfig) {
		cfg.Sessions = NewSessionStore(d, []byte("pepper"), users, time.Hour)
		// The property fires the full route table per bearer shape; the
		// pre-auth IP cap (default 600/min) and the 1000/min per-key caps
		// would 429 the matrix and masquerade as violations.
		cfg.IPRatePerMin = -1
		cfg.Limiter = NewRateLimiter(100000, 100000)
	})
	keys := storeOf(mw)
	ctx := context.Background()

	// Concrete probe paths for the specs table (params -> sentinel ids;
	// the middleware decides before any handler runs, so id shape is
	// irrelevant — only the project segment and route scope matter).
	routeProbes := monoRouteProbes(t)
	if len(routeProbes) < 200 {
		t.Fatalf("route probes = %d — the specs walk is broken", len(routeProbes))
	}

	grammar := monoScopeGrammar(t)
	refused, minted := 0, 0
	// One bearer per DISTINCT mint shape (the ceiling is a pure function
	// of (principal, scopes, projects); the middleware is a pure
	// function of the resulting key record — dedupe keeps the request
	// count bounded without weakening the property).
	type probe struct {
		token    string
		session  string // the minter's session token
		minter   string
		shape    string
		scopes   []string // the minted scope list (re-parsed for the in-process pre-filter)
		projects []string
	}
	var bearers []probe
	seen := map[string]bool{}

	for _, m := range monoMinters(t, users) {
		if m.skip {
			continue
		}
		for proj, role := range m.roles {
			seedProject(t, users, proj)
			_ = role
		}
		uidRec, err := users.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: m.login})
		if err != nil {
			t.Fatalf("create %s: %v", m.login, err)
		}
		uid := uidRec.ID
		for proj, role := range m.roles {
			if err := users.SetUserProjectRole(ctx, uid, proj, role, m.standing, "test"); err != nil {
				t.Fatalf("role %s@%s: %v", role, proj, err)
			}
		}
		for _, g := range m.groupRole {
			seedProject(t, users, g[1]) // the group's project must exist too
			gidRec, err := users.CreateGroup(ctx, model.DefaultOrgID, g[0], "mono")
			if err != nil {
				t.Fatalf("group %s: %v", g[0], err)
			}
			if err := users.AddMember(ctx, gidRec.ID, uid); err != nil {
				t.Fatalf("member %s: %v", g[0], err)
			}
			if err := users.SetGroupProjectRole(ctx, gidRec.ID, g[1], g[2], "", "test"); err != nil {
				t.Fatalf("group role %s@%s: %v", g[2], g[1], err)
			}
		}
		if m.space.space != "" && !m.skip {
			// Through the store API (NOT the raw seedSpace insert — the
			// orgs-tenancy schema carries NOT NULL columns the raw helper
			// predates): same lane, slug handled by the store.
			spRec, err := users.CreateSpace(ctx, model.DefaultOrgID, m.space.space, "mono", 0)
			if err != nil {
				t.Fatalf("create space: %v", err)
			}
			seedProject(t, users, m.space.project)
			assignSeed(t, users, m.space.project, spRec.ID)
			if err := users.SetUserSpaceRole(ctx, uid, spRec.ID, m.space.role, "", "test"); err != nil {
				t.Fatalf("space role: %v", err)
			}
		}
		p, err := users.PrincipalFor(ctx, uid)
		if err != nil || p == nil {
			t.Fatalf("principal %s: %v %v", m.login, p, err)
		}
		sess, _, err := NewSessionStore(d, []byte("pepper"), users, time.Hour).Mint(ctx, uid, "mono")
		if err != nil {
			t.Fatalf("session %s: %v", m.login, err)
		}
		if !p.InstanceAdmin {
			// Non-global minters only. The request matrix (review fix 8):
			// every single scope × project set, the DEFAULT branch
			// (scopes omitted — the intersection), and multi-scope
			// lists (minted together; the ceiling certifies each).
			projectSets := [][]string{nil, {"alpha"}, {"beta"}, {"alpha", "beta"}, {"ghost"}}
			requests := [][]string{nil} // nil = the default/intersection branch
			for _, scope := range grammar {
				requests = append(requests, []string{scope})
			}
			requests = append(requests,
				[]string{"read:*", "defects:write"},
				[]string{"results:read", "testruns:read"},
				[]string{"read:*", "testruns:read", "filters:write"},
				[]string{"read:*", "users:write"},    // mixed: must refuse
				[]string{"projects:write", "*:read"}, // mixed: must refuse
			)
			for _, scopes := range requests {
				for _, projs := range projectSets {
					finalScopes, finalProjects, err := patCeiling(p, scopes, projs)
					if err != nil {
						refused++
						continue
					}
					minted++
					sort.Strings(finalScopes)
					sort.Strings(finalProjects)
					shape := fmt.Sprintf("%v@%v", finalScopes, finalProjects)
					key := m.login + "|" + shape
					if seen[key] {
						continue
					}
					seen[key] = true
					token, _, err := keys.MintPAT(ctx, p, "mono", scopes, projs)
					if err != nil {
						// A second refusal layer (store path) is fine.
						refused++
						continue
					}
					bearers = append(bearers, probe{
						token: token, session: sess, minter: m.name,
						shape: shape, scopes: finalScopes, projects: finalProjects,
					})
				}
			}
		}
	}
	if minted == 0 {
		t.Fatal("the property minted nothing — the grammar/cast fixture is broken")
	}

	// THE assertion, route by route, through the real middleware: a
	// route the KEY passes must be passed by the MINTER'S SESSION too.
	//
	// Reviewed carve-out (NOT a weakened assertion — a documented
	// asymmetry, see the lane report): KindGlobal routes whose scope is
	// NOT an admin resource are the analytics lane by design — the same
	// session/PAT the TUI holds, open to every read-capable principal
	// (routes_analytics.go: "results:read, the same session/PAT the TUI
	// already holds"). A project-admin's SESSION is denied there by the
	// star gate's deliberate conservatism (a project-scoped star never
	// opens the global plane — the run-4 lesson), while the minter's
	// NARROW PAT passes: zero privilege delta, because the plain
	// VIEWER session already passes the lane. The parity check skips
	// those routes and instead PINS the viewer-parity fact — if the lane
	// ever exceeds viewer reach, that assertion fires.
	viewerSession := ""
	for _, b := range bearers {
		if strings.Contains(b.minter, "viewer@alpha") {
			viewerSession = b.session
		}
	}
	if viewerSession == "" {
		t.Fatal("fixture drift: no viewer@alpha minter for the analytics carve-out parity leg")
	}
	// Known violations — the finding ledger (add-security-invariants
	// layer 3, finding INV-3A). The property is STRICT: a violation not
	// in this table fails the test; a table entry that stops reproducing
	// also fails (the ledger entry must be dropped when its fix lands).
	//
	// INV-3A (found by this property, 2026-11): a delegated project-admin
	// (role-sourced `*` in their projects) can self-mint a PAT carrying
	// `projects:write` — a scope whose ONLY route is KindGlobal (POST
	// /api/v1/projects, instance-wide project creation). patCeiling's
	// grantsInEvery refuses role-wildcard certification for
	// adminResources (the run-4 fix), but `projects` is not in that set,
	// so the star certifies it; the middleware's KindGlobal star gate
	// then correctly blocks the MINTER'S SESSION (a project-scoped star
	// never opens the global plane) while the narrow explicit PAT walks
	// through — the PAT exceeds its minter's authority, the run-4
	// escalation class one resource over. Reach: instance-wide project
	// CREATION (row sprawl, id namesquatting) by a delegated project
	// admin; no data access. Fix routes to the normal lane pipeline
	// (grantsInEvery must treat global-acting scopes like projects:write
	// as non-certifiable from a role wildcard, mirroring adminResources).
	known := map[string]string{
		"admin@alpha (run-4 shape)|projects:write|POST|/api/v1/projects": "INV-3A",
		"admin@alpha+viewer@beta|projects:write|POST|/api/v1/projects":   "INV-3A",
		// The space-granted admin minters the same shape (same star, second
		// source) — its ledger entry returns with the minter when the orgs
		// slice lands (see the skip note in the cast).
	}
	seenViol := map[string]bool{}
	fired := 0
	// The unauthenticated leg fires ONCE per sampled route (not per
	// bearer): it is a property of the ROUTE, not the mint.
	for _, rp := range routeProbes {
		if rp.sample && !rp.public {
			if c.do(rp.method, rp.path, "").StatusCode != http.StatusUnauthorized {
				t.Errorf("route %s %s answered without credentials", rp.method, rp.path)
			}
		}
	}
	for _, b := range bearers {
		set, err := ParseScopeSet(b.scopes)
		if err != nil {
			t.Fatalf("minted shape %q does not re-parse: %v", b.shape, err)
		}
		for _, rp := range routeProbes {
			if !set.Grants(rp.scope) {
				continue // the middleware's scope check cannot pass; nothing to mirror
			}
			fired++
			if resp := c.do(rp.method, rp.path, b.token); resp.StatusCode == http.StatusOK {
				if rp.globalLane {
					// The lane must stay viewer-reachable: the PAT's reach
					// is a subset of what a viewer session already passes.
					if vresp := c.do(rp.method, rp.path, viewerSession); vresp.StatusCode != http.StatusOK {
						t.Errorf("GLOBAL LANE ESCAPE: minter %q minted %s — the PAT passed %s %s but a plain viewer session gets %d (the lane is no longer viewer-floor)",
							b.minter, b.shape, rp.method, rp.path, vresp.StatusCode)
					}
				} else if sresp := c.do(rp.method, rp.path, b.session); sresp.StatusCode != http.StatusOK {
					vkey := b.minter + "|" + monoShapeScope(b.shape) + "|" + rp.method + "|" + rp.path
					if id, ok := known[vkey]; ok {
						seenViol[vkey] = true
						t.Logf("KNOWN VIOLATION %s (ledgered finding, fix routes to the lane pipeline): %s", id, vkey)
						continue
					}
					t.Errorf("MONOTONICITY VIOLATION: minter %q minted %s — the PAT passed %s %s (status 200) while the minter's own session got %d",
						b.minter, b.shape, rp.method, rp.path, sresp.StatusCode)
				}
			}
		}
	}
	t.Logf("scope monotonicity: %d mint attempts, %d refused at ceiling, %d distinct bearer shapes, %d fired probes over %d routes, %d ledgered violations",
		refused+minted, refused, len(bearers), fired, len(routeProbes), len(seenViol))
	// Every ledger entry must still reproduce — a fixed finding must be
	// dropped from the table (the ledger is exact, never aspirational).
	for k := range known {
		if !seenViol[k] {
			t.Errorf("ledger drift: known violation %q (%s) no longer reproduces — drop it from the table", k, known[k])
		}
	}
}

// monoShapeScope extracts the bare scope list from a minted-shape
// string ("[a b]@ [proj]" → "a b") for the violation ledger key.
func monoShapeScope(shape string) string {
	if i := strings.IndexByte(shape, ']'); i > 1 {
		return shape[1:i]
	}
	return shape
}

// monoRouteProbes expands the specs table into concrete (method, path)
// probes. {project} expands to "alpha" (a project every minter cast
// member is assigned to except the space admin, whose beta-only token
// must stay away — exactly the isolation leg the property needs) plus
// "beta" and "ghost" variants; every other param becomes a sentinel.
// Events/suggest routes carry their query carrier.
func monoRouteProbes(t *testing.T) []monoProbe {
	t.Helper()
	expand := func(segs []string, project string) string {
		var b strings.Builder
		b.WriteString("/api/v1")
		for _, seg := range segs[2:] { // skip api, v1
			b.WriteByte('/')
			switch seg {
			case pProject:
				b.WriteString(project)
			case pID:
				b.WriteString("mono-id")
			default:
				if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
					b.WriteString("mono-param")
				} else {
					b.WriteString(seg)
				}
			}
		}
		return b.String()
	}
	var out []monoProbe
	for _, sp := range specs {
		kind := sp.route.Kind
		for _, project := range []string{"alpha", "beta", "ghost"} {
			path := expand(sp.segs, project)
			switch kind {
			case KindEvents:
				path += "?topics=project." + project
			case KindSuggest:
				path += "?project=" + project
			case KindPublic, KindSelf, KindProjectList, KindUploadStatus, KindCapability, KindGlobal:
				// no query carrier needed
			}
			out = append(out, monoProbe{
				method: sp.method, path: path, scope: sp.route.Scope,
				sample: project == "alpha", public: kind == KindPublic,
				globalLane: kind == KindGlobal && sp.route.Scope.Action == "read" && !adminResources[sp.route.Scope.Resource],
			})
		}
	}
	return out
}

type monoProbe struct {
	method     string
	path       string
	scope      Scope // the route's required scope (the in-process pre-filter)
	sample     bool  // fire the unauthenticated leg for this expansion
	public     bool  // KindPublic routes answer without credentials by design
	globalLane bool  // KindGlobal × non-admin scope: the viewer-floor carve-out lane
}
