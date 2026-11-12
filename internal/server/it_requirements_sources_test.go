// Integration tests for the named traceability-sources API (openspec
// add-settings-ux G1-G4): the global base list (config plane), the
// project view (own adds + inherited globals with provenance + hide),
// the never-modify-a-global rule, default-empty, the compat single-config
// seam, adversarial shapes (duplicate names, hides of nonexistent
// sources, position collisions), and the auth scope split between the
// planes. Extraction semantics ride the same reconciliation the engine
// tests pin; here the API end of the seam is the law.
package server_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func reqSrcID(t *testing.T, e *env, url string) string {
	t.Helper()
	code, body := reqGet(t, e, url)
	if code != 200 && code != 201 {
		t.Fatalf("%s: %d %v", url, code, body)
	}
	d, _ := body["data"].(map[string]any)
	id, _ := d["id"].(string)
	if id == "" {
		t.Fatalf("no id in %v", body)
	}
	return id
}

// TestRequirementSourcesLifecycle: G1-G4 end to end — global base list,
// project inheritance with provenance, hide/unhide, never-modify, and
// default-empty on a fresh project.
func TestRequirementSourcesLifecycle(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	// G4: default-empty — a fresh project has NO sources (the implicit
	// 'requirement' default is gone; extraction never runs silently).
	code, body := reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	if code != 200 || len(body["data"].([]any)) != 0 {
		t.Fatalf("default-empty: %d %v", code, body)
	}
	code, cfg := reqGet(t, e, "/api/v1/projects/proj/requirements/config")
	if code != 200 || cfg["data"].(map[string]any)["label_name"] != "" {
		t.Fatalf("compat GET on an empty world: %d %v", code, cfg)
	}

	// G2: the global base list (admin config plane).
	code, body = reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"name": "requirements", "labelName": "requirement", "linkType": "requirement",
	})
	if code != 201 {
		t.Fatalf("global create: %d %v", code, body)
	}
	code, body = reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"name": "prs", "linkType": "pr", "keyPattern": `PR-(\d+)`, "urlTemplate": "https://pr.example.test/{g1}",
	})
	if code != 201 {
		t.Fatalf("global create 2: %d %v", code, body)
	}
	// Duplicate name in the SAME plane → 409 (rename guidance).
	code, body = reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"name": "prs", "linkType": "issue"})
	if code != 409 {
		t.Fatalf("dup name must 409, got %d %v", code, body)
	}
	// Same name on the PROJECT plane is a different namespace: allowed.
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources", map[string]any{
		"name": "prs", "labelName": "pull-request"})
	if code != 201 {
		t.Fatalf("cross-plane same name must be allowed: %d %v", code, body)
	}

	// G2 inheritance: the project view lists globals first (provenance
	// global), then the project's adds.
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	if code != 200 {
		t.Fatalf("project view: %d", code)
	}
	items := body["data"].([]any)
	if len(items) != 3 {
		t.Fatalf("want 3 sources (2 global + 1 project), got %v", body)
	}
	first := items[0].(map[string]any)
	second := items[1].(map[string]any)
	third := items[2].(map[string]any)
	if first["name"] != "requirements" || first["origin"] != "global" || first["position"].(float64) != 0 {
		t.Fatalf("global base order: %v", first)
	}
	if second["name"] != "prs" || second["origin"] != "global" {
		t.Fatalf("global order: %v", second)
	}
	if third["name"] != "prs" || third["origin"] != "project" {
		t.Fatalf("project adds after globals: %v", third)
	}

	// Never-modify (the decided model): a project cannot PATCH or DELETE
	// a global source — 409 with hide guidance.
	globalID := first["id"].(string)
	code, body = reqDo(e, http.MethodPatch, "/api/v1/projects/proj/requirements/sources/"+globalID,
		map[string]any{"name": "hijacked"})
	if code != 409 || body["guidance"] == nil {
		t.Fatalf("patch of a global must 409 with guidance, got %d %v", code, body)
	}
	code, body = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/sources/"+globalID, nil)
	if code != 409 {
		t.Fatalf("delete of a global must 409, got %d %v", code, body)
	}

	// G3: hide — the project's ONLY say over a global.
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+globalID+"/hide", nil)
	if code != 200 {
		t.Fatalf("hide: %d %v", code, body)
	}
	if d, _ := body["data"].(map[string]any); d == nil || d["hidden"] != true {
		t.Fatalf("hide returns the source with hidden=true: %v", body)
	}
	// Idempotent.
	code, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+globalID+"/hide", nil)
	if code != 200 {
		t.Fatalf("hide is idempotent, got %d", code)
	}
	// The view carries hidden=true (still listed, provenance intact).
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	items = body["data"].([]any)
	if items[0].(map[string]any)["hidden"] != true {
		t.Fatalf("hidden flag in the project view: %v", items[0])
	}
	// The compat view walks the EFFECTIVE list: the hidden global is not
	// the primary anymore — the next effective source answers.
	code, cfg = reqGet(t, e, "/api/v1/projects/proj/requirements/config")
	if code != 200 {
		t.Fatalf("compat GET: %d", code)
	}
	if d := cfg["data"].(map[string]any); d["link_type"] != "pr" {
		t.Fatalf("compat primary after hide: %v", d)
	}

	// Unhide; a second unhide is the honest 404.
	code, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+globalID+"/unhide", nil)
	if code != 204 {
		t.Fatalf("unhide: %d", code)
	}
	code, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+globalID+"/unhide", nil)
	if code != 404 {
		t.Fatalf("unhide of a missing hide must 404, got %d", code)
	}

	// Adversarial hides.
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/nope/hide", nil)
	if code != 404 {
		t.Fatalf("hide of a nonexistent source must 404, got %d %v", code, body)
	}
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/ghost/requirements/sources/"+globalID+"/hide", nil)
	if code != 404 {
		t.Fatalf("hide on an unknown project must 404, got %d %v", code, body)
	}
	// Hiding a PROJECT source is refused — disable or delete it instead.
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	projID := body["data"].([]any)[2].(map[string]any)["id"].(string)
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+projID+"/hide", nil)
	if code != 400 {
		t.Fatalf("hide of a project source must 400, got %d %v", code, body)
	}

	// G1 CRUD: PATCH is a full replace of name+fields (enabled/position
	// optional); positions order the list; collisions resolve
	// deterministically by (position, name).
	code, body = reqDo(e, http.MethodPatch, "/api/v1/projects/proj/requirements/sources/"+projID,
		map[string]any{"name": "prs", "labelName": "pull-request", "position": 0})
	if code != 200 || body["data"].(map[string]any)["position"].(float64) != 0 {
		t.Fatalf("patch position: %d %v", code, body)
	}
	// enabled=nil keeps the current flag; explicit false sticks.
	code, body = reqDo(e, http.MethodPatch, "/api/v1/projects/proj/requirements/sources/"+projID,
		map[string]any{"name": "prs", "labelName": "pull-request", "enabled": false})
	if code != 200 || body["data"].(map[string]any)["enabled"] != false {
		t.Fatalf("patch enabled: %d %v", code, body)
	}
	// Validation: bad regex never stores; negative position refuses.
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources",
		map[string]any{"name": "bad", "labelName": "x", "keyPattern": "("})
	if code != 400 {
		t.Fatalf("bad pattern must 400, got %d %v", code, body)
	}
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources",
		map[string]any{"name": "bad", "position": -1})
	if code != 400 {
		t.Fatalf("negative position must 400, got %d %v", code, body)
	}
	code, body = reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"labelName": "x"})
	if code != 400 {
		t.Fatalf("nameless source must 400, got %d %v", code, body)
	}

	// Delete: project source 204; global source 204 (its hides cascade).
	code, _ = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/sources/"+projID, nil)
	if code != 204 {
		t.Fatalf("project source delete: %d", code)
	}
	code, _ = reqDo(e, http.MethodDelete, "/api/v1/config/requirements-sources/"+globalID, nil)
	if code != 204 {
		t.Fatalf("global source delete: %d", code)
	}
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	if len(body["data"].([]any)) != 1 {
		t.Fatalf("after deletes: %v", body)
	}
	// A deleted source's hide is gone with it (cascade).
	var hidden int
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM requirement_source_hides`).Scan(&hidden); err != nil || hidden != 0 {
		t.Fatalf("hides must cascade with their source: %v (%d)", err, hidden)
	}
}

// TestRequirementSourcesPositionCollision: equal positions are not an
// error — the list order is deterministic (position, then name).
func TestRequirementSourcesPositionCollision(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)
	mk := func(name string) {
		code, body := reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources",
			map[string]any{"name": name, "labelName": "x", "position": 7})
		if code != 201 {
			t.Fatalf("create %s at position 7: %d %v", name, code, body)
		}
	}
	mk("beta")
	mk("alpha") // same position — collision by design, resolved by name
	code, body := reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	if code != 200 {
		t.Fatalf("list: %d", code)
	}
	items := body["data"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["name"] != "alpha" || items[1].(map[string]any)["name"] != "beta" {
		t.Fatalf("collision order must be (position, name): %v", body)
	}
}

// TestRequirementSourcesExtractionEndToEnd: the engine reads the
// EFFECTIVE list through the API world — a global source extracts for an
// inheriting project; hiding it reconciles the claims away at the next
// ingest touching the case.
func TestRequirementSourcesExtractionEndToEnd(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	code, body := reqDo(e, http.MethodPost, "/api/v1/config/requirements-sources", map[string]any{
		"name": "requirements", "labelName": "requirement", "keyPattern": `REQ-\d+`,
		"urlTemplate": "https://req.example.test/browse/{g0}"})
	if code != 201 {
		t.Fatalf("global create: %d %v", code, body)
	}
	srcID := body["data"].(map[string]any)["id"].(string)

	// The inheriting project extracts through the global source.
	reqUpload(t, e, "proj", "ci#1", "login", "case-login", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/REQ-42")
	if code != 200 {
		t.Fatalf("stub must be provisioned via the inherited global: %d %v", code, body)
	}
	if d := body["data"].(map[string]any); d["externalUrl"] != "https://req.example.test/browse/REQ-42" {
		t.Fatalf("inherited source's template: %v", d["externalUrl"])
	}

	// Hide it: the next ingest touching the case reconciles the claim away
	// (the STUB survives — enrichable — but its linked-case list empties).
	code, _ = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/sources/"+srcID+"/hide", nil)
	if code != 200 {
		t.Fatalf("hide: %d", code)
	}
	reqUpload(t, e, "proj", "ci#2", "login", "case-login", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/REQ-42")
	if code != 200 {
		t.Fatalf("stub survives the hide: got %d %v", code, body)
	}
	if cases := body["data"].(map[string]any)["cases"].([]any); len(cases) != 0 {
		t.Fatalf("hidden source's claims must reconcile away: %v", cases)
	}

	// The compat single-config PUT preserves the old contract: explicit
	// config IS the extraction — the global default hides, the project's
	// own 'requirement' source answers.
	code, _ = reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config",
		map[string]any{"label_name": "story"})
	if code != 200 {
		t.Fatalf("compat PUT: %d", code)
	}
	code, body = reqGet(t, e, "/api/v1/projects/proj/requirements/sources")
	for _, it := range body["data"].([]any) {
		m := it.(map[string]any)
		if m["name"] == "requirement" {
			if m["origin"] != "project" || m["labelName"] != "story" {
				t.Fatalf("compat PUT must own the project 'requirement' source: %v", m)
			}
		}
		if m["name"] == "requirements" && m["hidden"] != true {
			t.Fatalf("compat PUT must hide the global default: %v", m)
		}
	}
}

// TestRequirementSourcesScopeSplit: the two planes are two scopes — a
// requirements:write key manages PROJECT sources but cannot reach the
// global config plane; config:write can.
func TestRequirementSourcesScopeSplit(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	// Project row (the sources routes 404 without it).
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatalf("seed project: %v", err)
	}

	_, reqKey := e.createKey(keyBody("req-mgr", []string{"proj"}, []string{"requirements:write"}, ""))
	_, cfgKey := e.createKey(keyBody("cfg-mgr", []string{}, []string{"config:write"}, ""))

	// requirements:write reaches the project plane…
	st, _, body := e.call(http.MethodPost, "/api/v1/projects/proj/requirements/sources", reqKey,
		strings.NewReader(`{"name":"local","labelName":"x"}`), nil)
	if st != http.StatusCreated {
		e.t.Fatalf("requirements:write must manage project sources: %d %v", st, body)
	}
	// …but never the global config plane.
	st, _, body = e.call(http.MethodGet, "/api/v1/config/requirements-sources", reqKey, nil, nil)
	if st != http.StatusForbidden {
		e.t.Fatalf("requirements:write must not read the global plane, got %d %v", st, body)
	}
	st, _, _ = e.call(http.MethodPost, "/api/v1/config/requirements-sources", reqKey,
		strings.NewReader(`{"name":"g","labelName":"x"}`), nil)
	if st != http.StatusForbidden {
		e.t.Fatalf("requirements:write must not write the global plane, got %d", st)
	}
	// config:write manages the global plane — but the plane is
	// INSTANCE-PLANE since the fix-round law (add-audit-fixes-4 MUST-1):
	// the operator-minted key is org-stamped (the default-org clamp) and
	// meets the tenant refusal; the OPERATOR drives the lane. The split
	// itself (config:write never carries requirements:write) is pinned on
	// the project plane below, where the refusal is the scope check.
	st, _, body = e.call(http.MethodPost, "/api/v1/config/requirements-sources", cfgKey,
		strings.NewReader(`{"name":"base","labelName":"requirement"}`), nil)
	if st != http.StatusForbidden || !strings.Contains(fmt.Sprint(body), "instance-plane-only") {
		e.t.Fatalf("config:write key on the global plane = %d %v, want the instance-plane 403", st, body)
	}
	st, _, body = e.call(http.MethodPost, "/api/v1/config/requirements-sources", adminToken,
		strings.NewReader(`{"name":"base","labelName":"requirement"}`), nil)
	if st != http.StatusCreated {
		e.t.Fatalf("operator (config:write plane) must manage global sources: %d %v", st, body)
	}
	// …and does not carry the project requirements scope.
	st, _, _ = e.call(http.MethodPost, "/api/v1/projects/proj/requirements/sources", cfgKey,
		strings.NewReader(`{"name":"p","labelName":"x"}`), nil)
	if st != http.StatusForbidden {
		e.t.Fatalf("config:write must not manage project sources, got %d", st)
	}
}

// TestReqSourcesCrossProject404: a project source id is scoped to its
// owner — PATCH/DELETE under ANOTHER project's path answer 404 with no
// foreign row in the body (the load-time ownership check + the UPDATE's
// RowsAffected guard; the pre-fix cross-project PATCH matched 0 rows
// silently and answered the foreign source with 200).
func TestReqSourcesCrossProject404(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "projA", "ci#0", "warm-a", "case-warm-a", "passed", nil, nil)
	reqUpload(t, e, "projB", "ci#0", "warm-b", "case-warm-b", "passed", nil, nil)

	code, body := reqDo(e, http.MethodPost, "/api/v1/projects/projB/requirements/sources", map[string]any{
		"name": "b-only", "labelName": "requirement"})
	if code != 201 {
		t.Fatalf("create on projB: %d %v", code, body)
	}
	foreignID := body["data"].(map[string]any)["id"].(string)

	// Cross-project PATCH: 404, no data row, no leak of the foreign name.
	code, body = reqDo(e, http.MethodPatch, "/api/v1/projects/projA/requirements/sources/"+foreignID,
		map[string]any{"name": "hijacked", "labelName": "stolen"})
	if code != 404 || body["data"] != nil {
		t.Fatalf("cross-project PATCH must 404 with no data, got %d %v", code, body)
	}
	if raw := fmt.Sprint(body); strings.Contains(raw, "b-only") || strings.Contains(raw, "projB") {
		t.Fatalf("404 must not leak the foreign row: %v", body)
	}
	// Cross-project DELETE: 404, foreign row intact.
	code, body = reqDo(e, http.MethodDelete, "/api/v1/projects/projA/requirements/sources/"+foreignID, nil)
	if code != 404 {
		t.Fatalf("cross-project DELETE must 404, got %d %v", code, body)
	}
	code, body = reqGet(t, e, "/api/v1/projects/projB/requirements/sources")
	if code != 200 {
		t.Fatalf("list projB: %d", code)
	}
	items := body["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["name"] != "b-only" || items[0].(map[string]any)["origin"] != "project" {
		t.Fatalf("projB's source must be untouched: %v", body)
	}
}

// TestReqSourceHideForeignNoOracle (add-review-hygiene task 10, closing
// the add-integration-hardening KNOWN GAP): the hide lane must check
// OWNERSHIP before classifying the source — a foreign project hiding
// another project's source gets the same 404 a nonexistent id gets
// (byte-shaped alike: no existence, no kind), while the OWNING project
// keeps the honest source-not-global guidance.
func TestReqSourceHideForeignNoOracle(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "projA", "ci#0", "warm-a", "case-warm-a", "passed", nil, nil)
	reqUpload(t, e, "projB", "ci#0", "warm-b", "case-warm-b", "passed", nil, nil)

	code, body := reqDo(e, http.MethodPost, "/api/v1/projects/projB/requirements/sources", map[string]any{
		"name": "b-only", "labelName": "requirement"})
	if code != 201 {
		t.Fatalf("create on projB: %d %v", code, body)
	}
	srcID := body["data"].(map[string]any)["id"].(string)

	// The foreign hide: 404 — and INDISTINGUISHABLE from a nonexistent id
	// (the old answer was 400 source-not-global: an existence + kind
	// oracle the foreign-id matrix had accepted as a gap).
	code, foreign := reqDo(e, http.MethodPost, "/api/v1/projects/projA/requirements/sources/"+srcID+"/hide", nil)
	if code != 404 {
		t.Fatalf("foreign hide: %d %v, want 404", code, foreign)
	}
	code, missing := reqDo(e, http.MethodPost, "/api/v1/projects/projA/requirements/sources/src-nope/hide", nil)
	if code != 404 {
		t.Fatalf("missing hide: %d %v, want 404", code, missing)
	}
	if em, _ := foreign["error"].(string); em == "" || em != missing["error"] {
		t.Fatalf("foreign hide error %q vs missing %q — the shape must match exactly (no oracle)", em, missing["error"])
	}
	if raw := fmt.Sprint(foreign); strings.Contains(raw, "b-only") || strings.Contains(raw, "source-not-global") {
		t.Fatalf("foreign 404 must not leak the source or its kind: %v", foreign)
	}

	// The owning project keeps the honest guidance (400, named code).
	code, own := reqDo(e, http.MethodPost, "/api/v1/projects/projB/requirements/sources/"+srcID+"/hide", nil)
	if code != 400 || own["error"] != "source-not-global" {
		t.Fatalf("owning hide: %d %v, want 400 source-not-global (guidance preserved)", code, own)
	}
	// And no hide row was written by the probe.
	code, body = reqGet(t, e, "/api/v1/projects/projB/requirements/sources")
	if code != 200 {
		t.Fatalf("list projB: %d", code)
	}
	for _, it := range body["data"].([]any) {
		if it.(map[string]any)["id"] == srcID && it.(map[string]any)["hidden"] == true {
			t.Fatalf("hide leaked through: %v", it)
		}
	}
}
