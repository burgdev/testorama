package auth

// routes_plugin_rules_test.go — the plugin rules' four route-table lines
// (openspec add-plugin-supplied-rules, task 5, zone A; design R-R6,
// R-R10 and REVIEW ROUND 1, FIX 9c). The table IS the enforcement
// surface (routes.go: "handlers never scope-check"), so the four lines
// are pinned three ways, each the red-first oracle of its own mutant:
//
//   - THE LINES: ResolveRoute answers the four shapes with the design's
//     verb, scope, KindProject and the captured project, each spelled
//     once; the plugin-id segment is a LISTED token (a {pluginId}
//     spelling normalizes to the same {} in the mux-parity test and in
//     the monotonicity walk, yet never matches a real path — the
//     middleware would 404 the PUT forever; only a real path sees it);
//     the literal opt-ins read is listed BEFORE the {id} read.
//   - THE VERBS: every other verb on the four shapes finds no rule, and
//     the middleware answers the 404 "no such route" that precedes every
//     credential.
//   - THE SCOPES: the role bundles (project and org) and the real
//     middleware agree — the opt-in write is the project admin's alone
//     (the maintainer's project-settings:write does not open it), the
//     two verbs are the developer's defects:write, the read is every
//     reader's, and the project admin's flat star reaches the write at
//     the PROJECT plane while the star gate still refuses it on the
//     INSTANCE plane's plugin routes.

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The plugin rules' shapes: one project, a rule id shaped like a ULID
// and a plugin id shaped like a manifest's. The {id} segment is opaque
// to the table (the handlers validate it) but it must be a LISTED token
// to match at all (FIX 9c).
const (
	pluginRuleProj   = "ci"
	pluginRuleID     = "01HCX3Y4W5V6U7T8S9R0Q1P2M"
	pluginRulePlugin = "acme.triage-rules"
	pluginRuleBase   = "/api/v1/projects/" + pluginRuleProj + "/custom-patterns"
	pluginRuleOptIns = pluginRuleBase + "/plugin-opt-ins"
)

// pluginRuleLine is one of the design's four lines: its verb, a concrete
// path, its scope and the table's segments it resolves from (what
// buildSpecs spells, with the param tokens in place).
type pluginRuleLine struct {
	name   string
	method string
	path   string
	scope  string
	segs   string
}

// pluginRuleLines is the design's four lines (R-R6, R-R10), in the
// order the table lists them.
func pluginRuleLines() []pluginRuleLine {
	const p = "api/v1/projects/" + pProject + "/custom-patterns"
	return []pluginRuleLine{
		{"opt-ins read", http.MethodGet, pluginRuleOptIns, "defects:read", p + "/plugin-opt-ins"},
		{"opt-in write", http.MethodPut, pluginRuleOptIns + "/" + pluginRulePlugin, "plugins:write", p + "/plugin-opt-ins/" + pID},
		{"accept", http.MethodPost, pluginRuleBase + "/" + pluginRuleID + "/accept", "defects:write", p + "/" + pID + "/accept"},
		{"revoke", http.MethodPost, pluginRuleBase + "/" + pluginRuleID + "/revoke", "defects:write", p + "/" + pID + "/revoke"},
	}
}

// TestResolveRoutePluginRuleLines pins the four lines as the design
// spells them: the verb, the scope, KindProject (the {project} segment
// is the tenant), each spelled ONCE; the plugin-id segment captured by a
// listed token (FIX 9c); the literal opt-ins read listed BEFORE the {id}
// read (FIX 9c, the defects/timeline precedent: ResolveRoute takes the
// first match). Red under the lines' absence (the four 404), under a
// scope or kind mutant, under a {pluginId} spelling and under the
// literal moved after the {id} read.
func TestResolveRoutePluginRuleLines(t *testing.T) {
	for _, ln := range pluginRuleLines() {
		rt, project, ok := ResolveRoute(ln.method, ln.path)
		if !ok {
			t.Errorf("%s: %s %s resolves to no rule — the middleware 404s it before the mux answers",
				ln.name, ln.method, ln.path)
			continue
		}
		if got := rt.Scope.Resource + ":" + rt.Scope.Action; got != ln.scope {
			t.Errorf("%s: scope = %s, want %s", ln.name, got, ln.scope)
		}
		if rt.Kind != KindProject {
			t.Errorf("%s: kind = %d, want KindProject (%d): the {project} segment is the tenant",
				ln.name, rt.Kind, KindProject)
		}
		if rt.Method != ln.method {
			t.Errorf("%s: route method = %s, want %s", ln.name, rt.Method, ln.method)
		}
		if project != pluginRuleProj {
			t.Errorf("%s: project = %q, want %q", ln.name, project, pluginRuleProj)
		}
	}

	// THE TOKEN LAW (FIX 9c): ResolveRoute treats only its LISTED tokens
	// as params. The mux-parity test and the monotonicity walk normalize
	// every {...} to {} and cannot see a {pluginId} spelling; only a
	// real path can — an unlisted token would 404 the PUT forever.
	for _, id := range []string{pluginRulePlugin, "acme-rules", "a1", "rules.v2"} {
		_, project, ok := ResolveRoute(http.MethodPut, pluginRuleOptIns+"/"+id)
		if !ok || project != pluginRuleProj {
			t.Errorf("opt-in write with the plugin id %q: ok=%v project=%q, want ok with project %q — the segment must be the pID token",
				id, ok, project, pluginRuleProj)
		}
	}

	// THE TABLE: each line spelled once (a duplicate is a dead enforcement
	// entry), and the literal read before the {id} read.
	counts := map[string]int{}
	literalAt, idReadAt := -1, -1
	for i, sp := range specs {
		joined := strings.Join(sp.segs, "/")
		counts[sp.method+" "+joined]++
		if sp.method != http.MethodGet {
			continue
		}
		switch joined {
		case "api/v1/projects/" + pProject + "/custom-patterns/plugin-opt-ins":
			literalAt = i
		case "api/v1/projects/" + pProject + "/custom-patterns/" + pID:
			idReadAt = i
		}
	}
	for _, ln := range pluginRuleLines() {
		if n := counts[ln.method+" "+ln.segs]; n != 1 {
			t.Errorf("%s: spelled %d times in the table, want once", ln.name, n)
		}
	}
	if literalAt < 0 || idReadAt < 0 {
		t.Fatalf("the literal opt-ins read (at %d) or the {id} read (at %d) is missing from the table", literalAt, idReadAt)
	}
	if literalAt > idReadAt {
		t.Errorf("the literal opt-ins read is listed at %d, AFTER the {id} read at %d — ResolveRoute takes the first match; the design lists the literal first (FIX 9c)",
			literalAt, idReadAt)
	}
}

// TestResolveRoutePluginRuleUnlawfulVerbsRefused: the four shapes carry
// exactly one verb each. Every other verb on them finds NO rule, and the
// middleware's answer is the 404 "no such route" that precedes every
// credential — the same for the strongest project key and for no key at
// all. (PATCH and DELETE on the bare literal are NOT unlawful: they are
// the {id} shapes with a no-such-id, and the handler's 404 answers.)
func TestResolveRoutePluginRuleUnlawfulVerbsRefused(t *testing.T) {
	rule := pluginRuleBase + "/" + pluginRuleID
	optIn := pluginRuleOptIns + "/" + pluginRulePlugin
	unlawful := []struct{ method, path string }{
		// accept and revoke are POST verbs
		{http.MethodGet, rule + "/accept"}, {http.MethodPut, rule + "/accept"},
		{http.MethodPatch, rule + "/accept"}, {http.MethodDelete, rule + "/accept"},
		{http.MethodGet, rule + "/revoke"}, {http.MethodPut, rule + "/revoke"},
		{http.MethodPatch, rule + "/revoke"}, {http.MethodDelete, rule + "/revoke"},
		// the opt-ins collection is a GET
		{http.MethodPost, pluginRuleOptIns}, {http.MethodPut, pluginRuleOptIns},
		// the opt-in is a PUT
		{http.MethodGet, optIn}, {http.MethodPost, optIn},
		{http.MethodPatch, optIn}, {http.MethodDelete, optIn},
	}
	for _, u := range unlawful {
		if rt, _, ok := ResolveRoute(u.method, u.path); ok {
			t.Errorf("%s %s resolved to %s (kind %d) — an unlawful verb on the plugin rules' shapes must find no rule",
				u.method, u.path, rt.Scope.Resource+":"+rt.Scope.Action, rt.Kind)
		}
	}
	mw, _, c := mwEnv(t, ModeKeys, nil)
	star := mint(t, mw, func(nk *NewKey) {
		nk.Name = "plugin-rule-star"
		nk.Scopes = []string{"*"}
	})
	principals := []struct{ name, token string }{
		{"the project-scoped star key", star},
		{"no credential", ""},
	}
	for _, u := range unlawful {
		for _, pr := range principals {
			resp := c.do(u.method, u.path, pr.token)
			status := resp.StatusCode
			var body map[string]any
			if status == http.StatusNotFound {
				body = bodyJSON(t, resp)
			}
			_ = resp.Body.Close()
			if status != http.StatusNotFound {
				t.Errorf("%s %s as %s: %d, want the 404 of an unlisted route (the table denies before any credential is read)",
					u.method, u.path, pr.name, status)
				continue
			}
			if body["error"] != "not-found" {
				t.Errorf("%s %s as %s: error = %v, want not-found", u.method, u.path, pr.name, body["error"])
			}
		}
	}
}

// TestScopePluginRuleOptInIsTheProjectAdmins is R-R6's law at the scope
// level, in two halves that must agree: the role bundles (the table the
// design states) and the real middleware's decision on the four lines.
// Among project roles only the admin's flat wildcard grants the opt-in
// write — the maintainer's project-settings:write does NOT open it (the
// design's named mutant moves the PUT to that scope) — the org owner's
// content star grants it, the content-blind org admin reaches nothing;
// the two verbs ride the developer's defects:write; every content role
// reads the opt-ins. The plane is pinned with the same key twice: the
// project admin's star reaches the write at the PROJECT plane and the
// star gate refuses it on the INSTANCE plane's plugin routes (R-R6's
// other mutant, the instance-plane lane again).
func TestScopePluginRuleOptInIsTheProjectAdmins(t *testing.T) {
	defectsRead := Scope{Resource: "defects", Action: "read"}
	defectsWrite := Scope{Resource: "defects", Action: "write"}
	pluginsWrite := Scope{Resource: "plugins", Action: "write"}
	type grants struct{ read, verbs, optIn bool }
	parse := func(scopes []string) ScopeSet {
		t.Helper()
		if len(scopes) == 0 {
			return nil // the content-blind org admin: the empty content set
		}
		set, err := ParseScopeSet(scopes)
		if err != nil {
			t.Fatalf("bundle %v: %v", scopes, err)
		}
		return set
	}
	check := func(lane, role string, scopes []string, want grants) {
		t.Helper()
		set := parse(scopes)
		if got := set.Grants(defectsRead); got != want.read {
			t.Errorf("%s role %s: defects:read = %v, want %v", lane, role, got, want.read)
		}
		if got := set.Grants(defectsWrite); got != want.verbs {
			t.Errorf("%s role %s: defects:write = %v, want %v", lane, role, got, want.verbs)
		}
		if got := set.Grants(pluginsWrite); got != want.optIn {
			t.Errorf("%s role %s: plugins:write = %v, want %v (R-R6: among project roles only the admin's wildcard grants the opt-in; the org owner's star, and nobody else)",
				lane, role, got, want.optIn)
		}
	}
	// THE PROJECT LADDER (the override vocabulary).
	projectWant := map[string]grants{
		RoleViewer:     {read: true, verbs: false, optIn: false},
		RoleDeveloper:  {read: true, verbs: true, optIn: false},
		RoleMaintainer: {read: true, verbs: true, optIn: false}, // carries project-settings:write — and that must not open the opt-in
		RoleAdmin:      {read: true, verbs: true, optIn: true},  // the flat star covers PROJECT routes only
	}
	for _, role := range []string{RoleViewer, RoleDeveloper, RoleMaintainer, RoleAdmin} {
		scopes, ok := ProjectRoleScopes(role)
		if !ok {
			t.Fatalf("project role %q unknown", role)
		}
		check("project", role, scopes, projectWant[role])
	}
	// THE ORG LADDER (the default across every project of the org).
	orgWant := map[string]grants{
		OrgViewer:     {read: true, verbs: false, optIn: false},
		OrgDeveloper:  {read: true, verbs: true, optIn: false},
		OrgMaintainer: {read: true, verbs: true, optIn: false},
		OrgAdmin:      {},                                     // content-blind by the ruling
		OrgOwner:      {read: true, verbs: true, optIn: true}, // the content star
	}
	for _, role := range []string{OrgViewer, OrgDeveloper, OrgMaintainer, OrgAdmin, OrgOwner} {
		scopes, ok := OrgContentScopes(role)
		if !ok {
			t.Fatalf("org role %q unknown", role)
		}
		check("org", role, scopes, orgWant[role])
	}
	// The viewer alias reads the switch and never writes it: plugins is
	// an admin resource, read:* never unlocks it.
	viewer := Scope{Resource: "read", Action: "*"}
	if !viewer.Grants(defectsRead) || viewer.Grants(pluginsWrite) || !adminResources["plugins"] {
		t.Errorf("read:*: defects:read=%v plugins:write=%v adminResources[plugins]=%v — want read the opt-ins, never write one",
			viewer.Grants(defectsRead), viewer.Grants(pluginsWrite), adminResources["plugins"])
	}

	// THE MIDDLEWARE agrees, decision by decision, on the real lines:
	// each key is bound to the one project and carries the bundle.
	developer, _ := ProjectRoleScopes(RoleDeveloper)
	maintainer, _ := ProjectRoleScopes(RoleMaintainer)
	mw, _, c := mwEnv(t, ModeKeys, nil)
	keys := []struct {
		name   string
		scopes []string
	}{
		{"viewer", []string{"read:*"}},
		{"developer", developer},
		{"maintainer", maintainer},
		{"project admin", []string{"*"}},
		{"operator's plugins:write key", []string{"plugins:write"}},
	}
	probes := []struct {
		name   string
		method string
		path   string
		scope  Scope
	}{
		{"opt-ins read", http.MethodGet, pluginRuleOptIns, defectsRead},
		{"opt-in write", http.MethodPut, pluginRuleOptIns + "/" + pluginRulePlugin, pluginsWrite},
		{"accept", http.MethodPost, pluginRuleBase + "/" + pluginRuleID + "/accept", defectsWrite},
		{"revoke", http.MethodPost, pluginRuleBase + "/" + pluginRuleID + "/revoke", defectsWrite},
	}
	tokens := map[string]string{}
	for _, k := range keys {
		set := parse(k.scopes)
		tok := mint(t, mw, func(nk *NewKey) {
			nk.Name = "plugin-rule-" + k.name
			nk.Scopes = k.scopes
		})
		tokens[k.name] = tok
		for _, p := range probes {
			want := http.StatusForbidden
			if set.Grants(p.scope) {
				want = http.StatusOK
			}
			resp := c.do(p.method, p.path, tok)
			status := resp.StatusCode
			var body map[string]any
			if status == http.StatusForbidden {
				body = bodyJSON(t, resp)
			}
			_ = resp.Body.Close()
			if status != want {
				t.Errorf("%s: %s = %d, want %d (the bundle grants %s: %v)", k.name, p.name, status, want,
					p.scope.Resource+":"+p.scope.Action, set.Grants(p.scope))
				continue
			}
			if want != http.StatusForbidden {
				continue
			}
			if body["error"] != "forbidden" || !contains(body["message"], p.scope.Resource+":"+p.scope.Action) {
				t.Errorf("%s: %s refused without naming the missing scope: %v", k.name, p.name, body)
			}
		}
	}
	// THE PLANE, the same key twice: the project admin's star reaches
	// the write on the project lane (above) and the star gate refuses it
	// on the instance plane's plugin routes.
	resp := c.do(http.MethodPost, "/api/v1/plugins", tokens["project admin"])
	body := bodyJSON(t, resp)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden ||
		!strings.Contains(fmt.Sprint(body["message"]), "unrestricted principal") {
		t.Errorf("the project-scoped star key on the INSTANCE plane's POST /api/v1/plugins: %d %v, want the star gate's 403 — the opt-in write belongs to the project plane, not to this one",
			resp.StatusCode, body)
	}
}
