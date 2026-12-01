// Integration tests for the settings planes (openspec add-project-properties,
// backend slice): project KV, label-kind registry (incl. ingest discovery),
// filter groups + grouped saved-filter suggestions, project template vars
// with project>global render resolution, user prefs (settings:self), the
// effective-settings resolution, per-plane export/import with preview diff
// and shape refusal, and the auth scopes (viewer read:*, explicit
// project-settings:write, admin-only global plane).
package server_test

import (
	"net/http"
	"strings"
	"testing"
)

func settingEntries(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	data, _ := body["data"].([]any)
	out := make([]map[string]any, 0, len(data))
	for _, d := range data {
		m, _ := d.(map[string]any)
		out = append(out, m)
	}
	return out
}

func TestSettingsProjectPlaneEndToEnd(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil) // project row

	// KV: set, list, delete; shape validation
	if st, body := reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings", map[string]any{
		"values": map[string]any{"default_group_by": "behaviors", "theme": "dark"}}); st != 200 {
		t.Fatalf("settings put: %d %v", st, body)
	}
	st, body := reqGet(t, e, "/api/v1/projects/proj/settings")
	if st != 200 || len(settingEntries(t, body)) != 2 {
		t.Fatalf("settings list: %d %v", st, body)
	}
	if st, _ := reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings", map[string]any{
		"values": map[string]any{"theme": "neon"}}); st != 400 {
		t.Fatalf("bad theme accepted: %d", st)
	}
	if st, _ := reqDo(e, http.MethodDelete, "/api/v1/projects/proj/settings/theme", nil); st != 204 {
		t.Fatalf("settings delete: %d", st)
	}
	if st, _ := reqDo(e, http.MethodDelete, "/api/v1/projects/proj/settings/theme", nil); st != 404 {
		t.Fatalf("settings delete missing: %d", st)
	}
	if st, _ := reqGet(t, e, "/api/v1/projects/nope/settings"); st != 404 {
		t.Fatalf("unknown project settings: %d", st)
	}

	// label kinds: defaults listed, upsert custom, confirmable drafts
	st, body = reqGet(t, e, "/api/v1/projects/proj/settings/label-kinds")
	if st != 200 {
		t.Fatalf("label kinds: %d", st)
	}
	kinds := settingEntries(t, body)
	if len(kinds) < 10 {
		t.Fatalf("default registry too small: %d", len(kinds))
	}
	if st, body = reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings/label-kinds/band", map[string]any{
		"position": 20, "useTree": true, "useMetadata": true, "useFacet": true}); st != 200 {
		t.Fatalf("label kind put: %d %v", st, body)
	}
	if st, _ := reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings/label-kinds/not%20a%20kind", map[string]any{}); st != 400 {
		t.Fatalf("invalid kind accepted: %d", st)
	}
	if st, _ := reqDo(e, http.MethodDelete, "/api/v1/projects/proj/settings/label-kinds/band", nil); st != 204 {
		t.Fatalf("label kind delete: %d", st)
	}

	// filter groups + grouped saved filters + suggestions carry the group
	if st, _ := reqDo(e, http.MethodPost, "/api/v1/projects/proj/settings/filter-groups", map[string]any{
		"name": "Regression", "position": 0}); st != 201 {
		t.Fatalf("group create: %d", st)
	}
	if st, _ := reqDo(e, http.MethodPost, "/api/v1/projects/proj/settings/filter-groups", map[string]any{
		"name": "Regression", "position": 1}); st != 400 {
		t.Fatalf("duplicate group accepted: %d", st)
	}
	if st, _ := reqDo(e, http.MethodPost, "/api/v1/projects/proj/filters", map[string]any{
		"name": "flaky", "filter": "flaky=ge=1", "favorite": true, "group": "Regression"}); st != 201 {
		t.Fatalf("filter create: %d", st)
	}
	st, body = reqGet(t, e, "/api/v1/query/suggest?project=proj&q=")
	if st != 200 {
		t.Fatalf("suggest: %d", st)
	}
	sugs := dataMap(t, body)["suggestions"].([]any)
	found := false
	for _, s := range sugs {
		m := s.(map[string]any)
		if m["kind"] == "saved-filter" && m["value"] == "flaky" {
			found = true
			if m["group"] != "Regression" {
				t.Fatalf("suggestion group: %v", m)
			}
		}
	}
	if !found {
		t.Fatalf("saved-filter suggestion missing: %v", sugs)
	}

	// group_by options: builtins present, custom tree kinds appear. Add a
	// confirmed custom tree kind to prove label-kind options surface.
	if st, _ := reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings/label-kinds/flakinessBand", map[string]any{
		"position": 30, "useTree": true, "status": "confirmed"}); st != 200 {
		t.Fatalf("custom tree kind put: %d", st)
	}
	st, body = reqGet(t, e, "/api/v1/projects/proj/results/group-by")
	if st != 200 {
		t.Fatalf("group-by: %d", st)
	}
	keys := map[string]bool{}
	for _, o := range settingEntries(t, body) {
		keys[o["key"].(string)] = true
	}
	if !keys["suite"] || !keys["behaviors"] || !keys["file"] || !keys["flakinessBand"] {
		t.Fatalf("group-by options: %v", keys)
	}
	// owner is metadata/facet-only in the default registry — never a tree option
	if keys["owner"] {
		t.Fatal("owner offered as group_by despite useTree=false")
	}
	// composites stand in for their member kinds — the members must not also
	// appear as standalone tree options.
	for _, member := range []string{"parentSuite", "subSuite", "epic", "feature", "story"} {
		if keys[member] {
			t.Fatalf("composite member %q offered as a standalone group_by option: %v", member, keys)
		}
	}
}

func TestSettingsLabelDiscoveryAtIngest(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	// upload results with a custom label kind + a default kind
	reqUpload(t, e, "proj", "ci#1", "labeled", "case-l1", "passed",
		[][2]string{{"band", "high"}, {"epic", "EP-1"}}, nil)

	st, body := reqGet(t, e, "/api/v1/projects/proj/settings/label-kinds")
	if st != 200 {
		t.Fatalf("label kinds: %d", st)
	}
	var band, epic *map[string]any
	for _, k := range settingEntries(t, body) {
		kind, _ := k["kind"].(string)
		if kind == "band" {
			kk := k
			band = &kk
		}
		if kind == "epic" {
			kk := k
			epic = &kk
		}
	}
	if band == nil {
		t.Fatalf("discovered kind missing from registry: %v", body)
	}
	if (*band)["status"] != "draft" {
		t.Fatalf("discovered kind not draft: %v", *band)
	}
	if epic != nil && (*epic)["status"] != "default" {
		t.Fatalf("default kind materialized at ingest: %v", *epic)
	}

	// drafts stay out of group_by options until confirmed
	st, body = reqGet(t, e, "/api/v1/projects/proj/results/group-by")
	if st != 200 {
		t.Fatalf("group-by options: %d %v", st, body)
	}
	for _, o := range settingEntries(t, body) {
		if o["key"] == "band" {
			t.Fatalf("draft in group-by options: %v", o)
		}
	}
	// confirm it — then it appears
	if st, body = reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings/label-kinds/band", map[string]any{
		"position": 20, "useTree": true, "useMetadata": true, "useFacet": true,
		"status": "confirmed"}); st != 200 {
		t.Fatalf("confirm: %d %v", st, body)
	}
	_, body = reqGet(t, e, "/api/v1/projects/proj/results/group-by")
	hasBand := false
	for _, o := range settingEntries(t, body) {
		if o["key"] == "band" {
			hasBand = true
		}
	}
	if !hasBand {
		t.Fatal("confirmed kind missing from group-by options")
	}

	// re-ingest is a no-op (no rewrite of the confirmed row)
	reqUpload(t, e, "proj", "ci#2", "labeled-2", "case-l2", "passed",
		[][2]string{{"band", "low"}}, nil)
	st, body = reqGet(t, e, "/api/v1/projects/proj/settings/label-kinds")
	if st != 200 {
		t.Fatalf("label-kinds: %d %v", st, body)
	}
	for _, k := range settingEntries(t, body) {
		if k["kind"] == "band" && k["status"] != "confirmed" {
			t.Fatalf("re-ingest rewrote the confirmed row: %v", k)
		}
	}
}

func TestSettingsProjectVarsResolution(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// seed both runs first (projects auto-create at ingest; the project
	// vars surface 404s unknown projects like every other project plane)
	acmeID := seedTestRun(t, e, "acme", "vars-1", true) // fixture carries branch=main
	otherID := seedTestRun(t, e, "other", "vars-2", true)
	// global var + project var with the same name; project wins at render
	if st, _ := putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "gitlab_host", "value": "https://global.git"}}}); st != 200 {
		t.Fatalf("global var: %d", st)
	}
	if st, _ := putJSON(t, e, "/api/v1/projects/acme/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "gitlab_host", "value": "https://acme.git"}}}); st != 200 {
		t.Fatalf("project var: %d", st)
	}
	// a run link renders with the project value
	if st, _ := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "host", "url_template": "{var.gitlab_host|raw}/x/{props.branch|raw}"}}}); st != 200 {
		t.Fatalf("links put: %d", st)
	}
	st, body := reqGet(t, e, "/api/v1/projects/acme/config/vars")
	if st != 200 {
		t.Fatalf("project vars list: %d", st)
	}
	payload := dataMap(t, body)
	eff := payload["effective"].([]any)
	var host string
	for _, v := range eff {
		m := v.(map[string]any)
		if m["name"] == "gitlab_host" {
			host = m["value"].(string)
		}
	}
	if host != "https://acme.git" {
		t.Fatalf("effective var not project-scoped: %q", host)
	}
	id := acmeID
	st, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if st != 200 {
		t.Fatalf("detail: %d", st)
	}
	links := listLinks(t, dataMap(t, body))
	if len(links) == 0 || links[0]["url"] != "https://acme.git/x/main" {
		t.Fatalf("project var not used at render: %v", links)
	}

	// delete the project var → the run falls back to the global value
	if st, _ := reqDo(e, http.MethodDelete, "/api/v1/projects/acme/config/vars/gitlab_host", nil); st != 200 {
		t.Fatalf("project var delete: %d", st)
	}
	_, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	links = listLinks(t, dataMap(t, body))
	if len(links) == 0 || links[0]["url"] != "https://global.git/x/main" {
		t.Fatalf("global fallback broken: %v", links)
	}
	// a SECOND project with no rows keeps rendering the global value
	_, _, body = getJSON(t, e, "/api/v1/projects/other/testruns/"+otherID)
	links = listLinks(t, dataMap(t, body))
	if len(links) == 0 || links[0]["url"] != "https://global.git/x/main" {
		t.Fatalf("cross-project fallback broken: %v", links)
	}
}

func TestSettingsExportImportProjectAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	if st, _ := reqDo(e, http.MethodPut, "/api/v1/projects/proj/settings", map[string]any{
		"values": map[string]any{"default_group_by": "behaviors"}}); st != 200 {
		t.Fatal("seed settings")
	}
	if st, _ := reqDo(e, http.MethodPost, "/api/v1/projects/proj/settings/filter-groups", map[string]any{
		"name": "Nightly", "position": 2}); st != 201 {
		t.Fatal("seed group")
	}
	if st, _ := putJSON(t, e, "/api/v1/projects/proj/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "deploy_env", "value": "staging"}}}); st != 200 {
		t.Fatal("seed var")
	}

	st, body := reqGet(t, e, "/api/v1/projects/proj/settings/export")
	if st != 200 {
		t.Fatalf("export: %d", st)
	}
	doc := dataMap(t, body)
	if doc["schema_version"].(float64) != 1 || doc["plane"] != "project" {
		t.Fatalf("doc header: %v", doc)
	}

	// import into a fresh project: preview, apply, verify
	reqUpload(t, e, "proj2", "ci#0", "warm", "case-warm2", "passed", nil, nil)
	importBody := map[string]any{"apply": false, "doc": doc}
	if st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import", importBody); st != 200 {
		t.Fatalf("preview: %d %v", st, body)
	}
	diff := dataMap(t, body)
	if diff["apply"] != false {
		t.Fatalf("preview flagged apply: %v", diff)
	}
	counts := diff["counts"].(map[string]any)
	if counts["filter_groups.add"].(float64) != 1 || counts["vars.add"].(float64) != 1 {
		t.Fatalf("preview counts: %v", counts)
	}
	// nothing landed yet
	st, body = reqGet(t, e, "/api/v1/projects/proj2/settings/filter-groups")
	if st != 200 {
		t.Fatalf("filter-groups after preview: %d %v", st, body)
	}
	if len(settingEntries(t, body)) != 0 {
		t.Fatalf("preview wrote groups: %v", body)
	}

	importBody["apply"] = true
	if st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import", importBody); st != 200 {
		t.Fatalf("apply: %d %v", st, body)
	}
	_, body = reqGet(t, e, "/api/v1/projects/proj2/settings/filter-groups")
	entries := settingEntries(t, body)
	if len(entries) != 1 || entries[0]["name"] != "Nightly" {
		t.Fatalf("applied groups: %v", entries)
	}
	_, body = reqGet(t, e, "/api/v1/projects/proj2/config/vars")
	payload := dataMap(t, body)
	if len(payload["project"].([]any)) != 1 {
		t.Fatalf("applied vars: %v", payload)
	}

	// unknown shapes refused (alpha honesty)
	st, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import", map[string]any{
		"apply": true, "doc": map[string]any{"schema_version": 1, "plane": "project", "surprise": 1}})
	if st != 400 {
		t.Fatalf("unknown shape accepted: %d", st)
	}
	st, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import", map[string]any{
		"apply": true, "doc": map[string]any{"schema_version": 7, "plane": "project"}})
	if st != 400 {
		t.Fatalf("future schema accepted: %d", st)
	}
	st, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import", map[string]any{
		"apply": true, "doc": map[string]any{"schema_version": 1, "plane": "global"}})
	if st != 400 {
		t.Fatalf("wrong plane accepted: %d", st)
	}
}

func TestSettingsUserPrefsAndGlobalPlane(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil) // none-mode: everyone is the anonymous admin principal

	// prefs on the shared anonymous principal (add-settings-redesign R1):
	// every write is refused (prefs-need-identity) and the reads answer
	// empty — this browser keeps its prefs locally, nothing is stored
	// server-side under the shared row (the walls are pinned
	// exhaustively in it_prefs_reset_test.go; here the none-mode shape)
	if st, body := reqDo(e, http.MethodPut, "/api/v1/me/prefs", map[string]any{
		"values": map[string]any{"theme": "dark"}}); st != 403 {
		t.Fatalf("anonymous prefs put: %d %v", st, body)
	}
	st, body := reqGet(t, e, "/api/v1/me/prefs")
	if st != 200 || len(settingEntries(t, body)) != 0 {
		t.Fatalf("anonymous prefs get: %d %v", st, body)
	}

	// prefs CRUD + export/import roundtrip on an authenticated session
	// (settings:self — no scope needed, own row)
	ae := newAuthEnv(t, nil)
	sess := prefsUser(t, ae, "settings.userprefs.admin")
	if st, _, body := ae.call(http.MethodPut, "/api/v1/me/prefs", sess, jbody(map[string]any{
		"values": map[string]any{"theme": "dark", "default_project": "proj", "table_columns": []string{"name", "verdict"}}}), nil); st != 200 {
		t.Fatalf("prefs put: %d %v", st, body)
	}
	st, _, body = ae.call(http.MethodGet, "/api/v1/me/prefs", sess, nil, nil)
	if st != 200 || len(settingEntries(t, body)) != 3 {
		t.Fatalf("prefs get: %d %v", st, body)
	}
	if st, _, _ := ae.call(http.MethodPut, "/api/v1/me/prefs", sess, jbody(map[string]any{
		"values": map[string]any{"theme": "neon"}}), nil); st != 400 {
		t.Fatalf("bad pref accepted: %d", st)
	}
	if st, _, _ := ae.call(http.MethodDelete, "/api/v1/me/prefs/table_columns", sess, nil, nil); st != 204 {
		t.Fatalf("prefs delete: %d", st)
	}

	// user export/import roundtrip
	st, _, body = ae.call(http.MethodGet, "/api/v1/me/prefs/export", sess, nil, nil)
	if st != 200 || dataMap(t, body)["plane"] != "user" {
		t.Fatalf("user export: %d %v", st, body)
	}
	if st, _, body = ae.call(http.MethodPost, "/api/v1/me/prefs/import", sess, jbody(map[string]any{
		"apply": true, "doc": map[string]any{"schema_version": 1, "plane": "user",
			"settings": map[string]any{"density": "compact"}}}), nil); st != 200 {
		t.Fatalf("user import: %d %v", st, body)
	}
	_, _, body = ae.call(http.MethodGet, "/api/v1/me/prefs", sess, nil, nil)
	entries := settingEntries(t, body)
	if len(entries) != 3 { // theme + default_project survived; density added
		t.Fatalf("prefs after import: %v", entries)
	}
	hasDensity := false
	for _, ent := range entries {
		if ent["key"] == "density" && ent["value"] == "compact" {
			hasDensity = true
		}
	}
	if !hasDensity {
		t.Fatalf("imported density missing: %v", entries)
	}

	// global plane export/import: set a runtime setting + var, export, flip, import
	if st, _ := reqDo(e, http.MethodPut, "/api/v1/settings", map[string]any{
		"name": "ui.density", "value": "compact"}); st != 200 {
		t.Fatalf("global setting put: %d", st)
	}
	st, body = reqGet(t, e, "/api/v1/settings/export")
	if st != 200 {
		t.Fatalf("global export: %d", st)
	}
	gdoc := dataMap(t, body)
	if gdoc["plane"] != "global" {
		t.Fatalf("global doc: %v", gdoc)
	}
	settings := gdoc["settings"].(map[string]any)
	if settings["ui.density"] != "compact" {
		t.Fatalf("global doc settings: %v", settings)
	}
	// change the value in the doc and import back
	gdoc["settings"].(map[string]any)["ui.density"] = "comfortable"
	if st, body = reqDo(e, http.MethodPost, "/api/v1/settings/import", map[string]any{
		"apply": true, "doc": gdoc}); st != 200 {
		t.Fatalf("global import: %d %v", st, body)
	}
	diff := dataMap(t, body)
	if len(diff["changes"].([]any)) != 1 {
		t.Fatalf("global import diff: %v", diff)
	}
	// secret-shaped names are refused with a warning, never written
	gdoc["settings"].(map[string]any)["auth.admin_token"] = "tor_secret"
	if st, body = reqDo(e, http.MethodPost, "/api/v1/settings/import", map[string]any{
		"apply": true, "doc": gdoc}); st != 200 {
		t.Fatalf("global import 2: %d %v", st, body)
	}
	diff = dataMap(t, body)
	warned := false
	for _, w := range diff["warnings"].([]any) {
		if strings.Contains(w.(string), "admin_token") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("secret-shaped import not warned: %v", diff)
	}
}

// TestSettingsGlobalPlaneSecretVars covers the secret-shaped var laws on the
// global plane: export never emits a secret-shaped var (Fix 6), and import
// gives preview<->apply parity — a secret-shaped var warns and is counted
// neither in the preview diff nor the apply (Fix 2).
func TestSettingsGlobalPlaneSecretVars(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil) // none-mode: anonymous admin principal

	// seed a plain var and a secret-shaped one
	if st, _ := putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{
			{"name": "deploy_env", "value": "staging"},
			{"name": "api_token", "value": "tor_shh"},
		}}); st != 200 {
		t.Fatalf("seed vars: %d", st)
	}

	// Fix 6: export omits the secret-shaped var, keeps the plain one
	st, body := reqGet(t, e, "/api/v1/settings/export")
	if st != 200 {
		t.Fatalf("global export: %d", st)
	}
	gdoc := dataMap(t, body)
	varsOut := map[string]bool{}
	if raw, ok := gdoc["vars"].([]any); ok {
		for _, v := range raw {
			varsOut[v.(map[string]any)["name"].(string)] = true
		}
	}
	if !varsOut["deploy_env"] {
		t.Fatalf("plain var missing from export: %v", gdoc["vars"])
	}
	if varsOut["api_token"] {
		t.Fatalf("secret-shaped var leaked into export: %v", gdoc["vars"])
	}

	// Fix 2: import a doc that lists BOTH; secret-shaped must warn and be
	// counted neither in the preview nor the apply (preview<->apply parity).
	doc := map[string]any{"schema_version": 1, "plane": "global",
		"vars": []map[string]any{
			{"name": "new_plain", "value": "1"},
			{"name": "db_password", "value": "tor_shh2"},
		}}
	preview := func(apply bool) map[string]any {
		st, body := reqDo(e, http.MethodPost, "/api/v1/settings/import", map[string]any{"apply": apply, "doc": doc})
		if st != 200 {
			t.Fatalf("global import (apply=%v): %d %v", apply, st, body)
		}
		return dataMap(t, body)
	}
	for _, apply := range []bool{false, true} {
		diff := preview(apply)
		counts, _ := diff["counts"].(map[string]any)
		// the secret-shaped var contributes no add in either phase
		for _, c := range diff["changes"].([]any) {
			ch := c.(map[string]any)
			if ch["section"] == "vars" && ch["key"] == "db_password" {
				t.Fatalf("secret-shaped var in diff (apply=%v): %v", apply, ch)
			}
		}
		warned := false
		for _, w := range diff["warnings"].([]any) {
			if strings.Contains(w.(string), "db_password") {
				warned = true
			}
		}
		if !warned {
			t.Fatalf("secret-shaped var not warned (apply=%v): %v", apply, diff)
		}
		if counts["vars.add"] == nil || counts["vars.add"].(float64) != 1 {
			t.Fatalf("vars.add should count only the plain var (apply=%v): %v", apply, counts)
		}
	}

	// apply landed the plain var but never the secret-shaped one
	_, body = reqGet(t, e, "/api/v1/config/vars")
	names := map[string]bool{}
	for _, v := range dataMap(t, body)["vars"].([]any) {
		names[v.(map[string]any)["name"].(string)] = true
	}
	if !names["new_plain"] {
		t.Fatalf("plain var not applied: %v", names)
	}
	if names["db_password"] {
		t.Fatalf("secret-shaped var was written on import: %v", names)
	}
}

func TestSettingsAuthScopes(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)

	// mint a viewer key (read:*) and a settings key
	viewer := mintSettingsKey(t, e, `{"name":"v","scopes":["read:*"],"projects":["proj"]}`)
	writer := mintSettingsKey(t, e, `{"name":"w","scopes":["read:*","project-settings:write"],"projects":["proj"]}`)

	// warm the project (admin creates the testrun — the viewer key is
	// read-only by design)
	if st, _, _ := e.admin(http.MethodPost, "/api/v1/projects/proj/testruns",
		strings.NewReader(`{"external_ref":"warm"}`)); st != 201 {
		t.Fatalf("warm testrun: %d", st)
	}

	// viewer (read:*) reads the project plane; writes need the explicit scope
	if st, _, _ := e.call(http.MethodGet, "/api/v1/projects/proj/settings", viewer, nil, nil); st != 200 {
		t.Fatalf("viewer read: %d", st)
	}
	if st, _, _ := e.call(http.MethodGet, "/api/v1/projects/proj/settings/label-kinds", viewer, nil, nil); st != 200 {
		t.Fatalf("viewer label kinds: %d", st)
	}
	if st, _, _ := e.call(http.MethodGet, "/api/v1/projects/proj/settings/export", viewer, nil, nil); st != 200 {
		t.Fatalf("viewer export: %d", st)
	}
	if st, _, body := e.call(http.MethodPut, "/api/v1/projects/proj/settings", viewer,
		strings.NewReader(`{"values":{"theme":"dark"}}`), nil); st != 403 {
		t.Fatalf("viewer write not 403: %d %v", st, body)
	}
	// project isolation: writer scoped to proj cannot touch another
	// project — a no-leak 404 (spec 08: never a 403 that reveals it exists)
	if st, _, _ := e.call(http.MethodPut, "/api/v1/projects/other/settings", writer,
		strings.NewReader(`{"values":{"theme":"dark"}}`), nil); st != 404 {
		t.Fatalf("scoped write isolation: %d", st)
	}
	if st, _, _ := e.call(http.MethodPut, "/api/v1/projects/proj/settings", writer,
		strings.NewReader(`{"values":{"theme":"dark"}}`), nil); st != 200 {
		t.Fatalf("writer write: %d", st)
	}

	// me/prefs: any authenticated key manages its own row (KindSelf)
	if st, _, body := e.call(http.MethodPut, "/api/v1/me/prefs", viewer,
		strings.NewReader(`{"values":{"theme":"light"}}`), nil); st != 200 {
		t.Fatalf("key prefs put: %d %v", st, body)
	}
	if st, _, body := e.call(http.MethodGet, "/api/v1/me/prefs", viewer, nil, nil); st != 200 {
		t.Fatalf("key prefs get: %d", st)
	} else {
		data := body["data"].([]any)
		if len(data) != 1 {
			t.Fatalf("key prefs: %v", data)
		}
	}
	// another key sees only its own (empty) row
	if st, _, body := e.call(http.MethodGet, "/api/v1/me/prefs", writer, nil, nil); st != 200 {
		t.Fatalf("writer prefs: %d", st)
	} else if data := body["data"].([]any); len(data) != 0 {
		t.Fatalf("prefs isolation: %v", data)
	}
	// no token → 401
	if st, _, _ := e.call(http.MethodGet, "/api/v1/me/prefs", "", nil, nil); st != 401 {
		t.Fatalf("unauthenticated prefs: %d", st)
	}

	// global plane: settings resource is admin-gated (read:* never unlocks)
	if st, _, _ := e.call(http.MethodGet, "/api/v1/settings/export", viewer, nil, nil); st != 403 {
		t.Fatalf("viewer global export: %d", st)
	}
	if st, _, _ := e.call(http.MethodPost, "/api/v1/settings/import", viewer,
		strings.NewReader(`{"apply":false,"doc":{}}`), nil); st != 403 {
		t.Fatalf("viewer global import: %d", st)
	}
	if st, _, _ := e.admin(http.MethodGet, "/api/v1/settings/export", nil); st != 200 {
		t.Fatalf("admin global export: %d", st)
	}
}

// mintSettingsKey creates one API key and returns its token.
func mintSettingsKey(t *testing.T, e *authEnv, body string) string {
	t.Helper()
	st, _, parsed := e.admin(http.MethodPost, "/api/v1/admin/keys", strings.NewReader(body))
	if st != http.StatusCreated {
		t.Fatalf("mint key: %d %v", st, parsed)
	}
	token, _ := parsed["token"].(string)
	if token == "" {
		t.Fatalf("no token in %v", parsed)
	}
	return token
}

// TestSettingsExportImportRequirementSources (add-settings-ux): the
// project export carries the named traceability sources + hidden global
// NAMES (portable identity); import re-applies both, and the LEGACY
// requirements_config section still maps to the project 'requirement'
// source with the global default hidden (the 00025 mapping, re-applied).
func TestSettingsExportImportRequirementSources(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	// Seed: one global (base list) + one project source + a hide.
	st, body := reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"name": "base", "labelName": "requirement"})
	if st != 201 {
		t.Fatalf("seed global: %d %v", st, body)
	}
	globalID := body["data"].(map[string]any)["id"].(string)
	st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources", map[string]any{
		"name": "local", "labelName": "story", "position": 4})
	if st != 201 {
		t.Fatalf("seed project source: %d %v", st, body)
	}
	st, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+globalID+"/hide", nil)
	if st != 200 {
		t.Fatalf("seed hide: %d", st)
	}

	st, body = reqGet(t, e, "/api/v1/projects/proj/settings/export")
	if st != 200 {
		t.Fatalf("export: %d", st)
	}
	doc := dataMap(t, body)
	srcs, _ := doc["requirement_sources"].([]any)
	if len(srcs) != 1 {
		t.Fatalf("export carries the project source only (globals are not project data): %v", doc)
	}
	if s := srcs[0].(map[string]any); s["name"] != "local" || s["labelName"] != "story" || s["position"].(float64) != 4 {
		t.Fatalf("exported source: %v", s)
	}
	hidden, _ := doc["requirement_hidden"].([]any)
	if len(hidden) != 1 || hidden[0] != "base" {
		t.Fatalf("hidden globals export as NAMES: %v", hidden)
	}
	if _, has := doc["requirements_config"]; has {
		t.Fatalf("new exports drop the legacy section: %v", doc)
	}

	// Import into a fresh project on the SAME deployment: the hide
	// resolves by name against the existing global.
	reqUpload(t, e, "proj2", "ci#0", "warm", "case-warm2", "passed", nil, nil)
	st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import",
		map[string]any{"apply": false, "doc": doc})
	if st != 200 {
		t.Fatalf("preview: %d %v", st, body)
	}
	counts := dataMap(t, body)["counts"].(map[string]any)
	if counts["requirement_sources.add"].(float64) != 1 || counts["requirement_hidden.add"].(float64) != 1 {
		t.Fatalf("preview counts: %v", counts)
	}
	st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import",
		map[string]any{"apply": true, "doc": doc})
	if st != 200 {
		t.Fatalf("apply: %d %v", st, body)
	}
	st, body = reqGet(t, e, "/api/v1/projects/proj2/requirements/sources")
	if st != 200 {
		t.Fatalf("list: %d", st)
	}
	var sawLocal, sawHiddenBase bool
	for _, it := range body["data"].([]any) {
		m := it.(map[string]any)
		if m["name"] == "local" && m["origin"] == "project" {
			sawLocal = true
		}
		if m["name"] == "base" && m["hidden"] == true {
			sawHiddenBase = true
		}
	}
	if !sawLocal || !sawHiddenBase {
		t.Fatalf("imported world: local=%v hiddenBase=%v (%v)", sawLocal, sawHiddenBase, body)
	}

	// Legacy doc (pre-sources exports): requirements_config maps to the
	// project 'requirement' source and hides the global DEFAULT.
	st, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/config",
		map[string]any{"label_name": "story"})
	_ = st // (warm coverage of PUT outside the assertions)
	legacy := map[string]any{
		"schema_version": 1, "plane": "project", "project": "proj2",
		"requirements_config": map[string]any{"label_name": "legacy", "link_type": ""}}
	st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import",
		map[string]any{"apply": true, "doc": legacy})
	if st != 200 {
		t.Fatalf("legacy apply: %d %v", st, body)
	}
	st, body = reqGet(t, e, "/api/v1/projects/proj2/requirements/sources")
	if st != 200 {
		t.Fatalf("sources after legacy apply: %d %v", st, body)
	}
	for _, it := range body["data"].([]any) {
		m := it.(map[string]any)
		if m["name"] == "requirement" && m["origin"] == "project" && m["labelName"] != "legacy" {
			t.Fatalf("legacy section must own the 'requirement' source: %v", m)
		}
	}

	// Both sections present: sources win, the legacy one warns.
	both := map[string]any{
		"schema_version": 1, "plane": "project", "project": "proj2",
		"requirements_config": map[string]any{"label_name": "x"},
		"requirement_sources": []map[string]any{{"name": "both", "labelName": "y"}}}
	st, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj2/settings/import",
		map[string]any{"apply": false, "doc": both})
	if st != 200 {
		t.Fatalf("both preview: %d %v", st, body)
	}
	warned := false
	for _, w := range dataMap(t, body)["warnings"].([]any) {
		if strings.Contains(w.(string), "requirements_config ignored") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("both-sections doc must warn: %v", body)
	}
}
