// Integration tests for the template/link surface (openspec
// add-link-templates): engine semantics through the API (contexts,
// filters, missing, locked, env refusal), vars CRUD with lock refusal,
// link-template CRUD + validation, links.yaml layering, and rendered
// links on seeded demo test runs (detail + report links block).
package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// --- small JSON helpers ---------------------------------------------------------

func doJSON(t *testing.T, e *env, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, out := e.do(t, req)
	return resp.StatusCode, out
}

func putJSON(t *testing.T, e *env, path string, body any) (int, map[string]any) {
	return doJSON(t, e, http.MethodPut, path, body)
}

func postBody(t *testing.T, e *env, path string, body any) (int, map[string]any) {
	return doJSON(t, e, http.MethodPost, path, body)
}

func deleteURL(t *testing.T, e *env, path string) (int, map[string]any) {
	return doJSON(t, e, http.MethodDelete, path, nil)
}

// dataMap extracts the {"data": {...}} envelope.
func dataMap(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	d, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("no data object in %v", body)
	}
	return d
}

// --- template vars --------------------------------------------------------------

// TestVarsLifecycleE2E: CRUD round-trip, payload shape, lock refusal
// (env-pinned names), and the render round-trip through link preview.
func TestVarsLifecycleE2E(t *testing.T) {
	// The deployment pins gitlab_host (env names are lowercased);
	// jenkins_url stays editable.
	t.Setenv("TESTORAMA_VAR_GITLAB_HOST", "https://locked.example")
	e := newEnv(t, nil)

	// env-pinned name refuses (locked wins, spec scenario)
	st, body := putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "gitlab_host", "value": "nope"}},
	})
	if st != 409 {
		t.Fatalf("locked var write should refuse with 409, got %d %v", st, body)
	}
	// editable var round-trips with a description
	st, body = putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "jenkins_url", "value": "https://ci.example", "description": "where we run"}},
	})
	if st != 200 {
		t.Fatalf("vars put: %d %v", st, body)
	}

	st, body = doJSON(t, e, http.MethodGet, "/api/v1/config/vars", nil)
	if st != 200 {
		t.Fatalf("vars list: %d %v", st, body)
	}
	d := dataMap(t, body)
	byName := map[string]map[string]any{}
	for _, v := range d["vars"].([]any) {
		m := v.(map[string]any)
		byName[m["name"].(string)] = m
	}
	ed := byName["jenkins_url"]
	if ed == nil || ed["value"] != "https://ci.example" || ed["locked"] != false || ed["description"] != "where we run" {
		t.Fatalf("editable var view: %v", ed)
	}
	lk := byName["gitlab_host"]
	if lk == nil {
		t.Fatalf("locked env var missing from payload: %v", d["vars"])
	}
	if lk["locked"] != true || lk["value"] != "https://locked.example" {
		t.Fatalf("locked var must render the deployment value: %v", lk)
	}

	// render round-trip: {var.*} resolves to the LOCKED value in a template
	id := seedTestRun(t, e, "acme", "vars-1", true)
	st, body = postBody(t, e, "/api/v1/config/links/preview", map[string]any{
		"url_template": "{var.gitlab_host|raw}/{var.jenkins_url|raw}/{props.branch|raw}", "testrun_id": id,
	})
	if st != 200 {
		t.Fatalf("preview: %d %v", st, body)
	}
	pd := dataMap(t, body)
	if pd["url"] != "https://locked.example/https://ci.example/main" {
		t.Fatalf("locked var must win at render: %v", pd["url"])
	}

	// delete round-trip + 404 on absent + 409 on locked
	if st, _ = deleteURL(t, e, "/api/v1/config/vars/jenkins_url"); st != 200 {
		t.Fatalf("vars delete: %d", st)
	}
	if st, _ = deleteURL(t, e, "/api/v1/config/vars/jenkins_url"); st != 404 {
		t.Fatalf("absent delete should 404: %d", st)
	}
	if st, _ = deleteURL(t, e, "/api/v1/config/vars/gitlab_host"); st != 409 {
		t.Fatalf("locked delete should 409: %d", st)
	}
	// invalid names reject loudly
	st, _ = putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "bad name!", "value": "x"}},
	})
	if st != 400 {
		t.Fatalf("invalid name should 400: %d", st)
	}
}

// TestVarsSetIsAtomic: PUT /config/vars is all-or-nothing — a mid-list
// failure (bad or locked name in entry two) leaves entry one UNWRITTEN,
// matching the link-replace surface one screen below.
func TestVarsSetIsAtomic(t *testing.T) {
	t.Setenv("TESTORAMA_VAR_PINNED", "locked")
	e := newEnv(t, nil)

	// entry 2 has an invalid name: entry 1 must not half-apply
	st, body := putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{
			{"name": "a_ok", "value": "1"},
			{"name": "bad name!", "value": "2"},
		},
	})
	if st != 400 {
		t.Fatalf("bad name should 400: %d %v", st, body)
	}
	// entry 2 names an env-pinned var: 409, still nothing applied
	st, body = putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{
			{"name": "b_ok", "value": "1"},
			{"name": "pinned", "value": "nope"},
		},
	})
	if st != 409 {
		t.Fatalf("locked name should 409: %d %v", st, body)
	}
	_, body = doJSON(t, e, http.MethodGet, "/api/v1/config/vars", nil)
	d := dataMap(t, body)
	for _, v := range d["vars"].([]any) {
		if name := v.(map[string]any)["name"].(string); name == "a_ok" || name == "b_ok" {
			t.Fatalf("rejected batch must not half-apply, found %q: %v", name, d["vars"])
		}
	}
	// a clean multi-entry batch applies together
	st, body = putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{
			{"name": "a_ok", "value": "1"}, {"name": "b_ok", "value": "2"},
		},
	})
	if st != 200 {
		t.Fatalf("clean batch: %d %v", st, body)
	}
	got := map[string]bool{}
	for _, v := range dataMap(t, body)["vars"].([]any) {
		got[v.(map[string]any)["name"].(string)] = true
	}
	if !got["a_ok"] || !got["b_ok"] {
		t.Fatalf("clean batch must apply both: %v", got)
	}
}

// TestEnvAllowlistSecretRefusalE2E (spec scenario "secrets never
// template"): an allowlisted secret-shaped env name never reaches the
// {env.*} context — the placeholder renders empty and reports missing.
func TestEnvAllowlistSecretRefusalE2E(t *testing.T) {
	t.Setenv("GITLAB_HOST", "https://git.example")
	t.Setenv("GITLAB_TOKEN", "sekrit")
	t.Setenv("TESTORAMA_TEMPLATE_ENV", "GITLAB_HOST,GITLAB_TOKEN,MISSING")
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "env-1", true)

	st, body := doJSON(t, e, http.MethodGet, "/api/v1/config/vars", nil)
	if st != 200 {
		t.Fatalf("vars list: %d", st)
	}
	envList := dataMap(t, body)["env"].([]any)
	if len(envList) != 1 || envList[0] != "GITLAB_HOST" {
		t.Fatalf("env allowlist must drop the secret-shaped name: %v", envList)
	}

	st, body = postBody(t, e, "/api/v1/config/links/preview", map[string]any{
		"url_template": "{env.GITLAB_HOST|raw}/{env.GITLAB_TOKEN?}{env.GITLAB_TOKEN}",
		"testrun_id":   id,
	})
	if st != 200 {
		t.Fatalf("preview: %d %v", st, body)
	}
	pd := dataMap(t, body)
	if pd["url"] != "https://git.example/" {
		t.Fatalf("secret env must never template: %q", pd["url"])
	}
	if missing := pd["missing"].([]any); len(missing) != 1 || missing[0] != "env.GITLAB_TOKEN" {
		t.Fatalf("secret env reports missing (refused, absent): %v", pd["missing"])
	}
}

// --- link templates: CRUD + validation --------------------------------------------

// TestLinkTemplatesCRUDAndValidationE2E (PoC test_link_crud_and_validation):
// replace-set round-trip, unknown namespace / bad filter / bad condition
// reject at save, delete removes, preview reports missing placeholders.
func TestLinkTemplatesCRUDAndValidationE2E(t *testing.T) {
	e := newEnv(t, nil)

	st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "commit", "url_template": "https://git/{props.branch|raw}"}},
	})
	if st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}
	links := dataMap(t, body)["links"].([]any)
	if len(links) != 1 || links[0].(map[string]any)["name"] != "commit" {
		t.Fatalf("links put response: %v", links)
	}

	st, body = doJSON(t, e, http.MethodGet, "/api/v1/config/links", nil)
	if st != 200 {
		t.Fatalf("links list: %d", st)
	}
	d := dataMap(t, body)
	if ns := d["namespaces"].([]any); len(ns) != 4 {
		t.Fatalf("namespaces: %v", ns)
	}
	if fl := d["filters"].([]any); len(fl) < 7 {
		t.Fatalf("filters vocabulary: %v", fl)
	}

	// validation failures at save time (unknown namespace, bad condition)
	st, _ = putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "bad", "url_template": "{nope.x}"}},
	})
	if st != 400 {
		t.Fatalf("unknown namespace should 400: %d", st)
	}
	st, _ = putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "bad", "url_template": "x", "condition": "group=="}},
	})
	if st != 400 {
		t.Fatalf("bad condition should 400: %d", st)
	}
	st, _ = putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "bad", "url_template": "{props.x|nosuch}"}},
	})
	if st != 400 {
		t.Fatalf("unknown filter should 400: %d", st)
	}

	// the failed PUTs were all-or-nothing: "commit" is still there
	_, body = doJSON(t, e, http.MethodGet, "/api/v1/config/links", nil)
	links = dataMap(t, body)["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("rejected puts must not half-apply: %v", links)
	}

	st, body = deleteURL(t, e, "/api/v1/config/links/commit")
	if st != 200 || len(dataMap(t, body)["links"].([]any)) != 0 {
		t.Fatalf("links delete: %d %v", st, body)
	}

	// preview reports missing placeholders instead of failing (PoC
	// test_link_preview)
	id := seedTestRun(t, e, "acme", "preview-1", true)
	st, body = postBody(t, e, "/api/v1/config/links/preview", map[string]any{
		"url_template": "https://git/{props.branch|raw}/{props.absent}",
	})
	if st != 200 {
		t.Fatalf("preview: %d %v", st, body)
	}
	pd := dataMap(t, body)
	if pd["url"] != "https://git/main/" {
		t.Fatalf("preview url: %v", pd["url"])
	}
	if missing := pd["missing"].([]any); len(missing) != 1 || missing[0] != "props.absent" {
		t.Fatalf("preview missing: %v", pd["missing"])
	}
	if pd["testrun_id"] != id {
		t.Fatalf("preview defaults to the most recent run: %v ≠ %v", pd["testrun_id"], id)
	}
	st, _ = postBody(t, e, "/api/v1/config/links/preview", map[string]any{"url_template": "{x.y}"})
	if st != 400 {
		t.Fatalf("preview unknown namespace should 400: %d", st)
	}
	st, _ = postBody(t, e, "/api/v1/config/links/preview", map[string]any{"url_template": "https://x/", "testrun_id": "nope"})
	if st != 404 {
		t.Fatalf("preview unknown run should 404: %d", st)
	}
	// 8.4: the preview sees what save sees — a disallowed scheme is 400
	// naming the scheme, regardless of the run.
	st, body2 := postBody(t, e, "/api/v1/config/links/preview", map[string]any{
		"url_template": "javascript:alert(1)//{props.branch}", "testrun_id": id})
	if st != 400 {
		t.Fatalf("preview javascript: scheme should 400: %d %v", st, body2)
	}
	if msg, _ := body2["message"].(string); !strings.Contains(msg, "javascript") {
		t.Fatalf("preview scheme refusal should name the scheme: %v", body2)
	}
}

// --- rendered links on seeded demo runs --------------------------------------------

// TestRenderedLinksOnDetailAndReportE2E (PoC test_rendered_links + spec
// scenario "commit link from properties"): seeded demo runs carry
// branch/platform properties; configured templates render into the
// testRun detail and the report links block; unresolved placeholders and
// non-matching conditions both suppress the link; {testrun.*} and {var.*}
// namespaces resolve.
func TestRenderedLinksOnDetailAndReportE2E(t *testing.T) {
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "links-1", true) // fixture: branch=main, platform=linux

	_, _ = putJSON(t, e, "/api/v1/config/vars", map[string]any{
		"vars": []map[string]any{{"name": "gitlab_host", "value": "https://git.example"}},
	})
	st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{
			{"name": "commit", "url_template": "{var.gitlab_host|raw}/{props.branch|raw}/-/commit/{props.git_hash?}"},
			{"name": "tree", "url_template": "{var.gitlab_host|raw}/-/tree/{props.branch|raw}", "condition": "group==acme"},
			{"name": "elsewhere", "url_template": "https://other/{props.branch|raw}", "condition": "group==nightly"},
			{"name": "missing", "url_template": "https://git/{props.absent}"},
			{"name": "off", "url_template": "{var.gitlab_host|raw}/disabled", "enabled": false},
			{"name": "meta", "url_template": "{var.gitlab_host|raw}/runs/{testrun.id}/status/{testrun.status|raw}"},
		},
	})
	if st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}
	// Scheme gate (catch-up review F3 + openspec add-security-gates 8.4):
	// non-allowed schemes are REFUSED AT SAVE now (the 8.4 breaking
	// change) — the render-side gate is still proven against STORED
	// offenders the way they can only exist today: rows planted straight
	// into the table by a pre-allowlist deployment (SQL, not the API).
	for _, legacy := range []struct{ name, tpl string }{
		{"js", "javascript:alert(1)//{props.branch|raw}"},
		{"data", "data:text/html,<b>{props.branch|raw}"},
		{"rel", "//evil.example/{props.branch|raw}"},
	} {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
			 VALUES (?, 'run', '', '', ?, '', '', 0, 1)`), legacy.name, legacy.tpl); err != nil {
			t.Fatal(err)
		}
	}

	st, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if st != 200 {
		t.Fatalf("detail: %d %v", st, body)
	}
	links := listLinks(t, dataMap(t, body))
	want := []map[string]string{
		{"name": "commit", "url": "https://git.example/main/-/commit/"},
		{"name": "meta", "url": "https://git.example/runs/" + id + "/status/passed"},
		{"name": "tree", "url": "https://git.example/-/tree/main"},
	}
	if len(links) != len(want) {
		t.Fatalf("detail links = %v, want %v", links, want)
	}
	for i, w := range want {
		if links[i]["name"] != w["name"] || links[i]["url"] != w["url"] {
			t.Fatalf("link[%d] = %v, want %v", i, links[i], w)
		}
	}
	// label defaults to the name
	if links[0]["label"] != "commit" {
		t.Fatalf("label default: %v", links[0])
	}

	// report status merges the rendered links into the links block
	st, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id+"/report")
	if st != 200 {
		t.Fatalf("report status: %d %v", st, body)
	}
	statusLinks := dataMap(t, body)["links"].([]any)
	if len(statusLinks) != 3 {
		t.Fatalf("report links block: %v", statusLinks)
	}
	first := statusLinks[0].(map[string]any)
	if first["label"] != "commit" || first["url"] != "https://git.example/main/-/commit/" {
		t.Fatalf("report link[0]: %v", first)
	}

	// a run WITHOUT git_hash shows no broken link (the commit template is
	// fully optional there) — and a second project's run matches no
	// condition-gated template
	other := seedTestRun(t, e, "nightly", "links-2", true)
	st, _, body = getJSON(t, e, "/api/v1/projects/nightly/testruns/"+other)
	if st != 200 {
		t.Fatalf("other detail: %d", st)
	}
	otherLinks := listLinks(t, dataMap(t, body))
	// commit (optional git_hash) + meta render; tree's condition excludes
	// the nightly group; elsewhere's condition includes it
	names := map[string]bool{}
	for _, l := range otherLinks {
		names[l["name"]] = true
	}
	if !names["elsewhere"] || names["tree"] || names["missing"] || names["off"] {
		t.Fatalf("condition gating on nightly run: %v", otherLinks)
	}
}

// TestDetailConditionalGetSeesLinkEdits: the detail ETag tracks ingest
// events, but links render read-side — a link PUT fires no event. With
// links configured, the conditional GET must answer 200 (with the fresh
// links) instead of a stale 304; with no links, 304 stays correct.
func TestDetailConditionalGetSeesLinkEdits(t *testing.T) {
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "cond-1", true)

	// No links configured yet: the ingest-event ETag is a complete
	// invalidation — an unchanged conditional GET still 304s.
	st, hdr, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	if st != 200 {
		t.Fatalf("detail: %d %v", st, body)
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("detail missing ETag")
	}
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
	req.Header.Set("If-None-Match", etag)
	if resp, _ := e.do(t, req); resp.StatusCode != http.StatusNotModified {
		t.Fatalf("no-links unchanged conditional GET: want 304, got %d", resp.StatusCode)
	}

	// PUT a link (read-side config — no ingest event): the SAME
	// conditional GET must now answer 200 carrying the rendered link.
	if st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "tree", "url_template": "https://git.example/-/tree/{props.branch|raw}"}},
	}); st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}
	req, _ = http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/acme/testruns/"+id, nil)
	req.Header.Set("If-None-Match", etag)
	resp, body := e.do(t, req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("link edit must be visible to a conditional client: want 200, got %d", resp.StatusCode)
	}
	links := listLinks(t, dataMap(t, body))
	if len(links) != 1 || links[0]["name"] != "tree" || links[0]["url"] != "https://git.example/-/tree/main" {
		t.Fatalf("200 body must carry the fresh links: %v", links)
	}
	if resp.Header.Get("ETag") != etag {
		t.Fatalf("ETag stays the event etag: %q ≠ %q", resp.Header.Get("ETag"), etag)
	}
}

func listLinks(t *testing.T, data map[string]any) []map[string]string {
	t.Helper()
	raw, ok := data["links"].([]any)
	if !ok {
		t.Fatalf("no links in detail: %v", data)
	}
	out := make([]map[string]string, 0, len(raw))
	for _, l := range raw {
		m := l.(map[string]any)
		row := map[string]string{"name": m["name"].(string)}
		if v, ok := m["label"].(string); ok {
			row["label"] = v
		}
		if v, ok := m["icon"].(string); ok {
			row["icon"] = v
		}
		row["url"] = m["url"].(string)
		out = append(out, row)
	}
	return out
}

// --- links.yaml layering --------------------------------------------------------

// TestLinksYamlLayeringE2E: config-dir links.yaml entries are the locked
// deployment layer — they render, win over same-named API rows, refuse
// API writes, and coexist with triage prefill entries (scope test|defect)
// in the same file.
func TestLinksYamlLayeringE2E(t *testing.T) {
	dir := t.TempDir()
	yaml := `
# deployment-owned run links (add-link-templates)
- name: deploy
  scope: run
  url_template: https://deploy.example/{props.branch|raw}
  label: Deployment
  sort_order: 1
# same name as an API row below: the file must win
- name: shared
  scope: run
  url_template: https://file.example/{props.branch|raw}
# triage prefill template in the same file (scope test) — must keep working
- name: issue
  scope: test
  url: https://tracker.example/new?title={test.name}
`
	if err := os.WriteFile(filepath.Join(dir, "links.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.ConfigDir = dir
	})
	id := seedTestRun(t, e, "acme", "yaml-1", true)

	// API layer: "shared" collides with the file (locked wins), "api-only" adds
	st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "shared", "url_template": "https://api.example/x"}},
	})
	if st != 409 {
		t.Fatalf("PUT naming a links.yaml entry should 409: %d %v", st, body)
	}
	st, body = putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{{"name": "apirow", "url_template": "https://api.example/{props.branch|raw}"}},
	})
	if st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}

	_, body = doJSON(t, e, http.MethodGet, "/api/v1/config/links", nil)
	d := dataMap(t, body)
	byName := map[string]map[string]any{}
	for _, l := range d["links"].([]any) {
		m := l.(map[string]any)
		byName[m["name"].(string)] = m
	}
	if byName["deploy"] == nil || byName["deploy"]["locked"] != true || byName["deploy"]["origin"] != "file" {
		t.Fatalf("file entry must be locked/file: %v", byName["deploy"])
	}
	if byName["apirow"]["locked"] != false || byName["apirow"]["origin"] != "api" {
		t.Fatalf("api entry must be unlocked/api: %v", byName["apirow"])
	}

	// delete of a locked name refuses
	if st, _ = deleteURL(t, e, "/api/v1/config/links/deploy"); st != 409 {
		t.Fatalf("locked delete should 409: %d", st)
	}

	// render: file entry wins (deploy + apirow; no "issue" — triage scope)
	_, _, body = getJSON(t, e, "/api/v1/projects/acme/testruns/"+id)
	links := listLinks(t, dataMap(t, body))
	got := map[string]string{}
	for _, l := range links {
		got[l["name"]] = l["url"]
	}
	if got["deploy"] != "https://deploy.example/main" {
		t.Fatalf("file layer must render: %v", got)
	}
	if got["apirow"] != "https://api.example/main" {
		t.Fatalf("api layer must render: %v", got)
	}
	if _, triageLeak := got["issue"]; triageLeak {
		t.Fatalf("test-scope prefill must not render as a run link: %v", got)
	}

	// the triage surface still parses the SAME file (scope test entry
	// survives the run-link skip)
	st, body = doJSON(t, e, http.MethodGet, "/api/v1/projects/acme/links", nil)
	if st != 200 {
		t.Fatalf("triage links surface: %d %v", st, body)
	}
	found := false
	if arr, ok := body["data"].([]any); ok {
		for _, l := range arr {
			if l.(map[string]any)["name"] == "issue" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("triage prefill entry lost from links.yaml: %v", body)
	}
}

// TestPreviewFilterMatrixE2E drives the engine's filter matrix through
// the preview API against a seeded run (percent-encode default, raw
// opt-out, first_line, truncate, default, optional marker, literals).
func TestPreviewFilterMatrixE2E(t *testing.T) {
	e := newEnv(t, nil)
	id := seedTestRun(t, e, "acme", "filters-1", true)
	cases := []struct{ tpl, url, missing string }{
		{"{props.branch}", "main", ""}, // no special chars in fixture branch — safe both ways
		{"https://x/{props.platform}", "https://x/linux", ""},
		{"{props.branch?}{props.absent?}", "main", ""}, // optional renders, never reports missing
		// 8.4: every literal prefix now opens http(s)/mailto — literal
		// braces stay pinned as ENGINE shapes, riding an allowed prefix.
		{"https://x/{{literal}}", "https://x/{literal}", ""},
		{"https://x/{props.absent}y", "https://x/y", "props.absent"},
	}
	for _, c := range cases {
		st, body := postBody(t, e, "/api/v1/config/links/preview", map[string]any{
			"url_template": c.tpl, "testrun_id": id,
		})
		if st != 200 {
			t.Fatalf("preview %q: %d %v", c.tpl, st, body)
		}
		pd := dataMap(t, body)
		if pd["url"] != c.url {
			t.Errorf("preview %q = %q, want %q", c.tpl, pd["url"], c.url)
		}
		if c.missing == "" {
			if m := pd["missing"].([]any); len(m) != 0 {
				t.Errorf("preview %q missing = %v", c.tpl, m)
			}
		} else if m := pd["missing"].([]any); len(m) != 1 || m[0] != c.missing {
			t.Errorf("preview %q missing = %v, want [%s]", c.tpl, m, c.missing)
		}
	}
}

// --- the project repository pair's built links (add-project-git-link) ----

// seedRunWithProps seeds a finished run whose environment.properties is
// the given body (the builder's value source).
func seedRunWithProps(t *testing.T, e *env, project, ref, props string) string {
	t.Helper()
	files := allureFixture(t)
	files["environment.properties"] = []byte(props)
	body := uploadFiles(t, e, "/api/v1/projects/"+project+"/uploads", files,
		map[string]string{"X-Testrun-Ref": ref})
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

// repoLinksOf fetches the detail's links and indexes them by name.
func repoLinksOf(t *testing.T, e *env, project, run string) map[string]map[string]string {
	t.Helper()
	st, _, body := getJSON(t, e, "/api/v1/projects/"+project+"/testruns/"+run)
	if st != 200 {
		t.Fatalf("detail: %d %v", st, body)
	}
	raw, ok := dataMap(t, body)["links"].([]any)
	out := map[string]map[string]string{}
	for _, l := range raw {
		m := l.(map[string]any)
		row := map[string]string{"url": m["url"].(string)}
		if v, ok := m["label"].(string); ok {
			row["label"] = v
		}
		if v, ok := m["value"].(string); ok {
			row["value"] = v
		}
		out[m["name"].(string)] = row
	}
	_ = ok
	return out
}

const (
	shaFull    = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	shaOdd     = "c0ffee"
	gitlabBase = "https://git.example.com/team/tool"
	githubBase = "https://github.com/o/r"
)

// TestRepoLinksBuiltPerProviderE2E is P5: a run with the three properties
// in a GitLab project and in a GitHub project answers the six URLs of
// design section 5.1 with their labels and values on the detail AND the
// report status (M5a swapped templates, M5b dropped value, M5c a label
// not following the provider).
func TestRepoLinksBuiltPerProviderE2E(t *testing.T) {
	e := newEnv(t, nil)
	props := "git.commit=" + shaFull + "\ngit.branch=feature/one\ngit.merge_request=42\n"
	idGL := seedRunWithProps(t, e, "glproj", "repo-gl", props)
	idGH := seedRunWithProps(t, e, "ghproj", "repo-gh", "git.commit="+shaFull+"\ngit.branch=main\ngit.merge_request=7\n")

	if st, body := putRepo(t, e, "glproj", map[string]string{"url": gitlabBase, "provider": "gitlab"}); st != 200 {
		t.Fatalf("gitlab put: %d %v", st, body)
	}
	if st, body := putRepo(t, e, "ghproj", map[string]string{"url": githubBase, "provider": "github"}); st != 200 {
		t.Fatalf("github put: %d %v", st, body)
	}

	gl := repoLinksOf(t, e, "glproj", idGL)
	if len(gl) != 3 {
		t.Fatalf("gitlab links = %d, want 3 (M7c checks the no-pair case)", len(gl))
	}
	wantGL := map[string][3]string{
		// name: url, label, value
		"commit":        {gitlabBase + "/-/commit/" + shaFull, "Commit", shaFull},
		"branch":        {gitlabBase + "/-/tree/feature%2Fone", "Branch", "feature/one"},
		"merge_request": {gitlabBase + "/-/merge_requests/42", "Merge request", "42"},
	}
	for name, want := range wantGL {
		got, ok := gl[name]
		if !ok {
			t.Fatalf("gitlab: no %s link: %v", name, gl)
		}
		if got["url"] != want[0] || got["label"] != want[1] || got["value"] != want[2] {
			t.Errorf("gitlab %s = %v, want %v (M5a/M5b/M5c)", name, got, want)
		}
	}

	gh := repoLinksOf(t, e, "ghproj", idGH)
	if len(gh) != 3 {
		t.Fatalf("github links = %d, want 3", len(gh))
	}
	wantGH := map[string][3]string{
		"commit":        {githubBase + "/commit/" + shaFull, "Commit", shaFull},
		"branch":        {githubBase + "/tree/main", "Branch", "main"},
		"merge_request": {githubBase + "/pull/7", "Pull request", "7"},
	}
	for name, want := range wantGH {
		got, ok := gh[name]
		if !ok {
			t.Fatalf("github: no %s link: %v", name, gh)
		}
		if got["url"] != want[0] || got["label"] != want[1] || got["value"] != want[2] {
			t.Errorf("github %s = %v, want %v (M5a/M5b/M5c)", name, got, want)
		}
	}

	// The report status carries the same links with their values.
	st, _, body := getJSON(t, e, "/api/v1/projects/glproj/testruns/"+idGL+"/report")
	if st != 200 {
		t.Fatalf("report status: %d %v", st, body)
	}
	raw, _ := dataMap(t, body)["links"].([]any)
	if len(raw) != 3 {
		t.Fatalf("report links = %d, want 3", len(raw))
	}
	byLabel := map[string]map[string]any{}
	for _, l := range raw {
		m := l.(map[string]any)
		byLabel[m["label"].(string)] = m
	}
	mr, ok := byLabel["Merge request"]
	if !ok {
		t.Fatalf("report: no Merge request label (M5c): %v", byLabel)
	}
	if mr["url"] != wantGL["merge_request"][0] || mr["value"] != "42" {
		t.Fatalf("report merge_request = %v", mr)
	}
}

// TestRepoLinksEquivalenceE2E is P6: an API link template over the SAME
// base and the setting's commit render byte-identical URLs for one run
// (M6: a second encoding path). The template rides a different NAME so
// both render (a template named commit would win, P8's law).
func TestRepoLinksEquivalenceE2E(t *testing.T) {
	e := newEnv(t, nil)
	id := seedRunWithProps(t, e, "acme", "repo-eq", "git.commit="+shaFull+"\n")
	if st, body := putRepo(t, e, "acme", map[string]string{"url": gitlabBase, "provider": "gitlab"}); st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}
	st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{
			{"name": "commit-props", "url_template": gitlabBase + "/-/commit/{props.git.commit}"},
		},
	})
	if st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}
	links := repoLinksOf(t, e, "acme", id)
	tpl, ok := links["commit-props"]
	if !ok {
		t.Fatalf("the template link is gone: %v", links)
	}
	built, ok := links["commit"]
	if !ok {
		t.Fatalf("the built link is gone: %v", links)
	}
	if tpl["url"] != built["url"] {
		t.Fatalf("M6: the two paths disagree: %q vs %q", tpl["url"], built["url"])
	}
}

// TestRepoLinkReaderE2E is P7: the reader's grammars and fallback order —
// an invalid value drops its OWN link alone; no pair, no links whatever
// the properties; no properties, no links (M7a/M7b/M7c).
func TestRepoLinkReaderE2E(t *testing.T) {
	e := newEnv(t, nil)
	seedTestRun(t, e, "acme", "repo-reader-warmup", true) // acme exists before the PUT
	if st, body := putRepo(t, e, "acme", map[string]string{"url": gitlabBase, "provider": "gitlab"}); st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}

	t.Run("the sha fallback order", func(t *testing.T) {
		// git.commit wins over the table's later keys.
		id := seedRunWithProps(t, e, "acme", "repo-fallback",
			"git_sha=1111111111111111111111111111111111111111\ngit.commit="+shaFull+"\n")
		links := repoLinksOf(t, e, "acme", id)
		c, ok := links["commit"]
		if !ok {
			t.Fatal("no commit link")
		}
		if c["value"] != shaFull {
			t.Fatalf("M7a: the fallback order broke: value = %q", c["value"])
		}
	})

	t.Run("invalid values drop their own link alone", func(t *testing.T) {
		// 6-hex sha, ".." branch, "12a" id: only those three drop.
		id := seedRunWithProps(t, e, "acme", "repo-invalid",
			"git.commit=abcdef\ngit.branch=..\ngit.merge_request=12a\n")
		links := repoLinksOf(t, e, "acme", id)
		if len(links) != 0 {
			t.Fatalf("all three values are invalid; links = %v", links)
		}
		// A 65-hex sha: one byte over the length bound; a non-hex sha:
		// right length, wrong alphabet. Each drops its own link alone.
		id = seedRunWithProps(t, e, "acme", "repo-invalid-sha",
			"git.commit="+strings.Repeat("a", 65)+"\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("a 65-hex sha linked (M7a): %v", links)
		}
		id = seedRunWithProps(t, e, "acme", "repo-invalid-sha2",
			"git.commit=notahexsha\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("a non-hex sha linked (M7a): %v", links)
		}
		// One valid value among invalid neighbors: its link alone.
		id = seedRunWithProps(t, e, "acme", "repo-invalid2",
			"git.commit=abcdef\ngit.branch=main\n")
		links = repoLinksOf(t, e, "acme", id)
		if len(links) != 1 || links["branch"] == nil {
			t.Fatalf("want the branch link alone: %v", links)
		}
		if links["branch"]["value"] != "main" {
			t.Fatalf("branch value = %v", links["branch"])
		}
	})

	t.Run("the branch grammar's edges", func(t *testing.T) {
		for i, branch := range []string{"-dash", "has space", "bad\\slash", strings.Repeat("a", 256)} {
			id := seedRunWithProps(t, e, "acme", fmt.Sprintf("repo-branch-%d", i),
				"git.branch="+branch+"\n")
			links := repoLinksOf(t, e, "acme", id)
			if _, bad := links["branch"]; bad {
				t.Fatalf("branch %q linked (M7b)", branch)
			}
		}
	})

	t.Run("the id grammar's edges", func(t *testing.T) {
		id := seedRunWithProps(t, e, "acme", "repo-id-zero", "git.merge_request=000\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("an all-zero id linked: %v", links)
		}
		id = seedRunWithProps(t, e, "acme", "repo-id-long", "git.merge_request=1234567890123\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("a 13-digit id linked: %v", links)
		}
	})

	t.Run("no pair, no links; no properties, no links", func(t *testing.T) {
		// A pair but no properties: the pair alone links nothing.
		id := seedRunWithProps(t, e, "acme", "repo-noprops", "branch=main\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("links without properties: %v", links)
		}
		// The pair removed: no links whatever the properties (M7c).
		if st, body := deleteURL(t, e, "/api/v1/projects/acme/repo"); st != 204 {
			t.Fatalf("clear: %d %v", st, body)
		}
		id = seedRunWithProps(t, e, "acme", "repo-nopair", "git.commit="+shaFull+"\n")
		if links := repoLinksOf(t, e, "acme", id); len(links) != 0 {
			t.Fatalf("links without a pair (M7c): %v", links)
		}
	})
}

// TestRepoLinkPrecedenceE2E is P8: a template named commit and the
// setting: ONE commit link, the template's (M8: both).
func TestRepoLinkPrecedenceE2E(t *testing.T) {
	e := newEnv(t, nil)
	id := seedRunWithProps(t, e, "acme", "repo-prec", "git.commit="+shaFull+"\n")
	if st, body := putRepo(t, e, "acme", map[string]string{"url": gitlabBase, "provider": "gitlab"}); st != 200 {
		t.Fatalf("put: %d %v", st, body)
	}
	st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{
			{"name": "commit", "url_template": "https://tpl.example/{props.git.commit|raw}", "label": "Template commit"},
			{"name": "branch", "url_template": "https://tpl.example/tree/{props.git.branch?}"},
		},
	})
	if st != 200 {
		t.Fatalf("links put: %d %v", st, body)
	}
	links := repoLinksOf(t, e, "acme", id)
	if c, ok := links["commit"]; !ok {
		t.Fatalf("no commit link: %v", links)
	} else if c["url"] != "https://tpl.example/"+shaFull || c["label"] != "Template commit" {
		t.Fatalf("the template's commit did not win (M8): %v", c)
	}
	if b, ok := links["branch"]; !ok || b["url"] != "https://tpl.example/tree/" {
		// The template's branch wins too (its placeholder resolves empty —
		// the run carries no git.branch; the "uncapped list" keeps it).
		t.Fatalf("the template branch: %v (want the template's)", b)
	}
	if _, ok := links["merge_request"]; ok {
		t.Fatalf("the builder's merge_request should ride the uncapped list: %v", links)
	}
}
