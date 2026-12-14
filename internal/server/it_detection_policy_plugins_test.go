package server_test

// it_detection_policy_plugins_test.go — THE SURFACING (openspec
// add-detector-plugin-protocol, task 7, ZONE S): the candidates read
// (GET /api/v1/projects/{project}/detection-policy/candidates?plane=project)
// gains, additively and under project-settings:read, the plugins array
// (every registered plugin type, whatever its state) and the tier0
// object (the customs kind's descriptor). The field names are the
// client's (web/src/api/types.ts PluginPolicyCandidate and
// Tier0Descriptor); the rows are METADATA ONLY.
//
// THE ORACLES: the spec's "A reader sees the registered types" and "A
// client reads the config key"; "The tier-0 note" (three active custom
// patterns); "The existing fields are unchanged" (a previous-shape
// client); the leak test (no directory, digest, environment, stderr or
// schema text); and the OpenAPI document declaring plugins, configKey
// and tier0 (the golden test pins the committed artifact beside them).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/server"
)

// pluginCandidateKeys is the exact field set of one plugins[] entry, in
// the client's declaration order (web/src/api/types.ts).
var pluginCandidateKeys = []string{
	"type", "pluginId", "detectorId", "name", "description", "role", "confidence", "strictness",
	"warning", "generation", "state", "configKey", "nameable", "reason",
}

// pluginCandidateKeysSorted is the same set in sorted order (the order a
// decoded JSON object's keys are listed in).
var pluginCandidateKeysSorted = func() []string {
	out := append([]string(nil), pluginCandidateKeys...)
	sort.Strings(out)
	return out
}()

// derivedConfigKey recomputes the derived policy key (design 2.2): p-
// plus the first 16 lowercase hex characters of sha256("<pluginId>/<detectorId>").
func derivedConfigKey(producer string) string {
	sum := sha256.Sum256([]byte(producer))
	return "p-" + hex.EncodeToString(sum[:])[:16]
}

// candidatesRaw reads the candidates with a token and answers the whole
// body (raw map) and its marshaled bytes.
func candidatesRaw(t *testing.T, e *detEnv, token, project string) (map[string]any, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.url+"/api/v1/projects/"+project+"/detection-policy/candidates?plane=project", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("candidates = %d %s", resp.StatusCode, raw)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("the candidates body is not JSON: %v", err)
	}
	return body, raw
}

func pluginRowKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestDetectionPolicyCandidatesPlugins — spec "A reader sees the
// registered types" and "A client reads the config key": both plugin
// types appear with their states running and disabled, every field the
// client declares is present and no other, the config key is the
// derived one, a viewer reads them too (outside any authorship filter),
// and no filesystem path or digest appears.
func TestDetectionPolicyCandidatesPlugins(t *testing.T) {
	dir := t.TempDir()
	running := detPluginSpec{id: detPluginID, slug: detSlug, role: "primary"}
	off := detPluginSpec{id: "testorama.off", slug: "other-file", role: "suggest", disabled: true}
	e := bootDetectorEnv(t, dir, dir+"/test.db", nil, running, off)
	e.waitPluginState(detPluginID, "running")
	e.waitPluginState("testorama.off", "disabled")
	const project = "demo"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, 'org_00000000000000000000000001', NULL, 1)`), project, project); err != nil {
		t.Fatal(err)
	}

	body, raw := candidatesRaw(t, e, pluginAdminToken, project)
	plugins, _ := body["plugins"].([]any)
	if len(plugins) != 2 {
		t.Fatalf("plugins = %s, want the two registered types", raw)
	}
	rows := map[string]map[string]any{}
	for _, p := range plugins {
		m, _ := p.(map[string]any)
		rows[m["type"].(string)] = m
	}
	got := make([]string, 0, len(rows))
	for typ := range rows {
		got = append(got, typ)
	}
	sort.Strings(got)
	if want := []string{"plugin:failing-file", "plugin:other-file"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("plugins lists every registered type, got %v", got)
	}
	r := rows["plugin:failing-file"]
	if k := pluginRowKeys(r); strings.Join(k, ",") != strings.Join(pluginCandidateKeysSorted, ",") {
		t.Fatalf("a plugins[] entry carries exactly the client's fields, got %v", k)
	}
	for key, want := range map[string]any{
		"type": detType, "pluginId": detPluginID, "detectorId": detSlug,
		"name": "Testplugin " + detSlug, "description": "One defect per failing file (the test double).",
		"role": "primary", "confidence": "high", "strictness": "window", "warning": "",
		"generation": "1", "state": "running", "configKey": derivedConfigKey(detProducer),
		"nameable": true, "reason": "",
	} {
		if r[key] != want {
			t.Errorf("plugins[failing-file].%s = %v, want %v", key, r[key], want)
		}
	}
	o := rows["plugin:other-file"]
	if o["pluginId"] != "testorama.off" || o["state"] != "disabled" || o["role"] != "suggest" ||
		o["configKey"] != derivedConfigKey("testorama.off/other-file") || o["nameable"] != true {
		t.Errorf("the disabled plugin's type reads disabled with its manifest's half and its key, got %v", o)
	}
	if reason, _ := o["reason"].(string); !strings.Contains(reason, "built-in fallback") {
		t.Errorf("the disabled state carries the honest note, got %q", reason)
	}
	// METADATA ONLY: no filesystem path, no digest, no environment
	for _, forbidden := range []string{dir, "sha256:", "TESTPLUGIN", "stderr", "configSchema", "testplugin", `"env"`} {
		if bytes.Contains(raw, []byte(forbidden)) {
			t.Errorf("the response leaks %q: %s", forbidden, raw)
		}
	}
	// the previous top-level fields are unchanged
	if body["plane"] != "project" || body["runtime"] != false {
		t.Errorf("plane/runtime = %v/%v, want project/false", body["plane"], body["runtime"])
	}
	if data, ok := body["data"].([]any); !ok || len(data) != 0 {
		t.Errorf("data (the js rows) stays an empty array, got %v", body["data"])
	}
	// the auth table: the scope is project-settings:read, so read:* reads it and a viewer sees the types
	_, viewer := e.call(http.MethodPost, "/api/v1/admin/keys", map[string]any{
		"name": "det-viewer", "projects": []string{project}, "scopes": []string{"read:*"}}, "")
	if viewer == nil {
		t.Fatal("mint the viewer key")
	}
	vtoken, _ := viewer["token"].(string)
	if vtoken == "" {
		t.Fatalf("the viewer key carries a token: %v", viewer)
	}
	vbody, _ := candidatesRaw(t, e, vtoken, project)
	if vplugins, _ := vbody["plugins"].([]any); len(vplugins) != 2 {
		t.Fatalf("a project viewer reads the plugin types too (the read sits outside the authorship filter), got %v", vbody["plugins"])
	}
}

// TestDetectionPolicyCandidatesConflictLoserIsListed — task 7's THE
// CONFLICT LOSER IS LISTED on the server's wire (design 2.1's table row
// "loser of a type-ownership conflict | conflict | the owner's | the
// owner's"; the docs lane's find): two loaded plugins declare one type
// and the read carries BOTH declarations — the owner's row running, and
// the loser's own row in state conflict, with its own plugin id and its
// detector's derived key, the display fields of its own describe and
// the honest note — so the editor's row model (which groups a type's
// entries and composes the ownership and conflict lists from them) can
// render the Conflict chip and the ownership note. The wire stays at the
// client's fourteen fields (the master's ruling R-1): each of the two
// entries carries exactly those and no cross-reference list.
func TestDetectionPolicyCandidatesConflictLoserIsListed(t *testing.T) {
	dir := t.TempDir()
	owner := detPluginSpec{id: "testorama.aaa", slug: detSlug, role: "primary"}
	loser := detPluginSpec{id: "testorama.bbb", slug: detSlug, role: "primary"}
	e := bootDetectorEnv(t, dir, dir+"/test.db", nil, owner, loser)
	e.waitPluginState("testorama.aaa", "running")
	e.waitPluginState("testorama.bbb", "running")
	const project = "demo"
	e.ensureProject(t, project)

	body, raw := candidatesRaw(t, e, pluginAdminToken, project)
	plugins, _ := body["plugins"].([]any)
	if len(plugins) != 2 {
		t.Fatalf("a type two plugins declare reaches the editor as TWO entries (the owner's and the conflict loser's), got %s", raw)
	}
	var order []string
	byPlugin := map[string]map[string]any{}
	for _, p := range plugins {
		m, _ := p.(map[string]any)
		if m["type"] != detType {
			t.Fatalf("every entry lists the one declared type, got %v", m)
		}
		if k := pluginRowKeys(m); strings.Join(k, ",") != strings.Join(pluginCandidateKeysSorted, ",") {
			t.Errorf("an entry carries exactly the client's fields (no cross-reference list: the client composes them), got %v", k)
		}
		order = append(order, m["pluginId"].(string))
		byPlugin[m["pluginId"].(string)] = m
	}
	if got := strings.Join(order, ","); got != "testorama.aaa,testorama.bbb" {
		t.Errorf("the owner's row comes first and the loser's after it (the snapshot's plugin id order), got %s", got)
	}
	o, l := byPlugin["testorama.aaa"], byPlugin["testorama.bbb"]
	if o == nil || l == nil {
		t.Fatalf("the read carries each declarer's own row: %s", raw)
	}
	// THE OWNER: running, its described half, its own derived key
	if o["state"] != "running" || o["name"] != "Testplugin "+detSlug || o["detectorId"] != detSlug ||
		o["configKey"] != derivedConfigKey("testorama.aaa/"+detSlug) || o["reason"] != "" {
		t.Errorf("the owner's row runs with its described half and its own derived key, got %v", o)
	}
	// THE LOSER: its own row, state conflict, the honest note
	if l["state"] != "conflict" || l["detectorId"] != detSlug || l["role"] != "primary" || l["nameable"] != true ||
		l["configKey"] != derivedConfigKey("testorama.bbb/"+detSlug) {
		t.Errorf("the loser's own row reads conflict with its own plugin id and its detector's derived key, got %v", l)
	}
	if l["name"] != "Testplugin "+detSlug || l["confidence"] != "high" {
		t.Errorf("the loser's row keeps the display fields of its own describe, got %v", l)
	}
	if reason, _ := l["reason"].(string); !strings.Contains(reason, "another loaded plugin owns") {
		t.Errorf("the conflict state carries the honest note, got %q", reason)
	}
	// METADATA ONLY still: no filesystem path, no digest, no environment
	for _, forbidden := range []string{dir, "sha256:", "TESTPLUGIN", "testplugin"} {
		if bytes.Contains(raw, []byte(forbidden)) {
			t.Errorf("the response leaks %q: %s", forbidden, raw)
		}
	}
}

// TestDetectionPolicyCandidatesTier0 — spec "The tier-0 note" with
// three active custom patterns: tier0 carries the customs descriptor
// with active 3 and the highest active priority; the archived read's
// own count answers when one goes inactive (2); with no pattern the
// descriptor reads zero and never a null.
func TestDetectionPolicyCandidatesTier0(t *testing.T) {
	dir := t.TempDir()
	e := bootDetectorEnv(t, dir, dir+"/test.db", nil, detPluginSpec{id: detPluginID, slug: detSlug, role: "primary"})
	e.waitPluginState(detPluginID, "running")
	const project = "demo"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, 'org_00000000000000000000000001', NULL, 1)`), project, project); err != nil {
		t.Fatal(err)
	}
	body, raw := candidatesRaw(t, e, pluginAdminToken, project)
	tier0, _ := body["tier0"].(map[string]any)
	if tier0 == nil {
		t.Fatalf("the read carries the tier0 object: %s", raw)
	}
	if k := pluginRowKeys(tier0); strings.Join(k, ",") != "active,evaluation,highestPriority,id,kind,types" {
		t.Fatalf("tier0 carries exactly the client's fields, got %v", k)
	}
	if tier0["id"] != "custom-patterns" || tier0["kind"] != "custom" || tier0["evaluation"] != "host" || tier0["active"] != float64(0) {
		t.Fatalf("the empty descriptor reads custom-patterns, custom, host and zero, got %v", tier0)
	}
	if types, ok := tier0["types"].([]any); !ok || len(types) != 0 {
		t.Fatalf("a custom pattern is never a policy type: types is an empty array, got %v", tier0["types"])
	}
	// three active custom patterns, the third with the highest priority
	ids, highest := []string{}, 0
	for i, p := range []struct {
		msg  string
		prio int
	}{{"boom one", 10}, {"boom two", 20}, {"boom three", 30}} {
		code, out := e.call(http.MethodPost, "/api/v1/projects/"+project+"/custom-patterns", map[string]any{
			"messageRe": p.msg, "traceRe": "", "priority": p.prio}, "")
		if code != http.StatusCreated {
			t.Fatalf("custom pattern %d = %d %v", i, code, out)
		}
		ids = append(ids, out["data"].(map[string]any)["id"].(string))
		highest = p.prio
	}
	body, _ = candidatesRaw(t, e, pluginAdminToken, project)
	tier0, _ = body["tier0"].(map[string]any)
	if tier0["active"] != float64(3) || tier0["highestPriority"] != float64(highest) {
		t.Fatalf("three active patterns read active 3 and the highest priority %d, got %v", highest, tier0)
	}
	// one goes inactive: the existing read's own count answers 2
	code, out := e.call(http.MethodPatch, "/api/v1/projects/"+project+"/custom-patterns/"+ids[2], map[string]any{"active": false}, "")
	if code != http.StatusOK {
		t.Fatalf("deactivate the third pattern = %d %v", code, out)
	}
	body, _ = candidatesRaw(t, e, pluginAdminToken, project)
	tier0, _ = body["tier0"].(map[string]any)
	if tier0["active"] != float64(2) || tier0["highestPriority"] != float64(20) {
		t.Fatalf("two active patterns read active 2 and the highest active priority 20, got %v", tier0)
	}
}

// previousShapeClient is a client written against the PREVIOUS
// response: it knows neither plugins nor tier0.
type previousShapeClient struct {
	Data    []map[string]any `json:"data"`
	Plane   string           `json:"plane"`
	Runtime bool             `json:"runtime"`
}

// TestDetectionPolicyCandidatesPreviousShape — spec "The existing
// fields are unchanged": a client that knows neither new field still
// parses the new response, in a world WITH js rows (their shape and
// order unchanged) and with the plugin plane off (plugins is an empty
// array, never null).
func TestDetectionPolicyCandidatesPreviousShape(t *testing.T) {
	e := newJSDetectorEnv(t, false)
	jsHookWorld(t, e.authEnv)
	const cand = "/api/v1/projects/p_hook/detection-policy/candidates?plane=project"
	status, _, body := e.call("GET", cand, adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("candidates = %d %v", status, body)
	}
	raw, _ := json.Marshal(body)
	var prev previousShapeClient
	if err := json.Unmarshal(raw, &prev); err != nil {
		t.Fatalf("a previous-shape client still parses the response: %v", err)
	}
	if prev.Plane != "project" || prev.Runtime != false {
		t.Errorf("plane/runtime = %v/%v", prev.Plane, prev.Runtime)
	}
	if got := dpJoin(dpTypesOf(body["data"].([]any))); got != "js:g.shared,js:p.pone" {
		t.Errorf("the js rows are unchanged, got %s", got)
	}
	if len(prev.Data) != 2 {
		t.Errorf("the previous client sees the two js rows, got %d", len(prev.Data))
	}
	plugins, ok := body["plugins"].([]any)
	if !ok || len(plugins) != 0 {
		t.Errorf("with the plugin plane off plugins is an empty array, got %v", body["plugins"])
	}
	tier0, ok := body["tier0"].(map[string]any)
	if !ok || tier0["active"] != float64(0) || tier0["id"] != "custom-patterns" {
		t.Errorf("tier0 rides the read with no pattern, got %v", body["tier0"])
	}
}

// TestDetectionPolicyCandidatesLeak — the leak test on the whole
// response body with a running and a disabled plugin: no directory, no
// digest, no environment variable, no stderr and no schema text, in
// any field of any row or of the envelope.
func TestDetectionPolicyCandidatesLeak(t *testing.T) {
	dir := t.TempDir()
	e := bootDetectorEnv(t, dir, dir+"/test.db", nil,
		detPluginSpec{id: detPluginID, slug: detSlug, role: "primary", env: map[string]string{
			"TESTPLUGIN_DETECTOR_SCHEMA": `{"type":"object","properties":{"min":{"type":"integer"}}}`}},
		detPluginSpec{id: "testorama.off", slug: "other-file", role: "primary", disabled: true})
	e.waitPluginState(detPluginID, "running")
	const project = "demo"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, 'org_00000000000000000000000001', NULL, 1)`), project, project); err != nil {
		t.Fatal(err)
	}
	_, raw := candidatesRaw(t, e, pluginAdminToken, project)
	lower := strings.ToLower(string(raw))
	for _, forbidden := range []string{
		dir,                   // the plugin directory
		"sha256:",             // a digest pin
		"testplugin_detector", // the environment (the double's knobs)
		"plugins.yaml",        // the host config
		"stderr",              // the process's stderr
		// the schema text: the described schema names one property
		"configschema", `"properties"`, `"min"`, `"integer"`,
		"config_key", "directory", "digest", "environment", "entrypoint",
	} {
		if strings.Contains(lower, strings.ToLower(forbidden)) {
			t.Errorf("the response carries %q: %s", forbidden, raw)
		}
	}
}

// TestDetectionPolicyCandidatesOpenAPIDeclaresPlugins — the OpenAPI
// document declares the two additive fields on the candidates read, the
// plugin row with its configKey, and the tier-0 descriptor with the
// client's fields (the golden test pins the committed artifact).
func TestDetectionPolicyCandidatesOpenAPIDeclaresPlugins(t *testing.T) {
	doc, err := server.OpenAPIv1()
	if err != nil {
		t.Fatalf("render openapi: %v", err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(doc, &spec); err != nil {
		t.Fatal(err)
	}
	schemas := spec.Components.Schemas
	cand, ok := schemas["DetectionPolicyCandidates"]
	if !ok {
		t.Fatal("DetectionPolicyCandidates is not declared")
	}
	// the document is pretty-printed: compare each property semantically
	prop := func(key string) any {
		var v any
		if err := json.Unmarshal(cand.Properties[key], &v); err != nil {
			t.Fatalf("DetectionPolicyCandidates.properties.%s is not JSON: %v", key, err)
		}
		return v
	}
	for key, want := range map[string]any{
		"plugins": map[string]any{"type": "array", "items": map[string]any{"$ref": "#/components/schemas/PluginPolicyCandidate"}},
		"tier0":   map[string]any{"$ref": "#/components/schemas/Tier0Descriptor"},
	} {
		if got := prop(key); !reflect.DeepEqual(got, want) {
			t.Errorf("DetectionPolicyCandidates.properties.%s = %v, want %v", key, got, want)
		}
		if !strListed(cand.Required, key) {
			t.Errorf("DetectionPolicyCandidates requires %s (a 200 always carries it)", key)
		}
	}
	// data is compared whole; plane is pinned by its shape and its
	// description's wording (the description's punctuation is the
	// policy picker's own text, not this change's).
	if got := prop("data"); !reflect.DeepEqual(got, map[string]any{
		"type": "array", "items": map[string]any{"$ref": "#/components/schemas/PolicyCandidate"}}) {
		t.Errorf("the previous field data is unchanged: %v", got)
	}
	plane, ok := prop("plane").(map[string]any)
	if !ok || plane["type"] != "string" || !strings.Contains(plane["description"].(string), "the plane served (the only one this change answers)") {
		t.Errorf("the previous field plane is unchanged: %v", plane)
	}
	row, ok := schemas["PluginPolicyCandidate"]
	if !ok {
		t.Fatal("PluginPolicyCandidate is not declared")
	}
	have := keysOfRaw(t, row.Properties)
	if strings.Join(have, ",") != strings.Join(pluginCandidateKeysSorted, ",") {
		t.Errorf("PluginPolicyCandidate declares exactly the client's fields, got %v", have)
	}
	for _, key := range pluginCandidateKeys {
		if !strListed(row.Required, key) {
			t.Errorf("PluginPolicyCandidate requires %s", key)
		}
	}
	t0, ok := schemas["Tier0Descriptor"]
	if !ok {
		t.Fatal("Tier0Descriptor is not declared")
	}
	if got := strings.Join(keysOfRaw(t, t0.Properties), ","); got != "active,evaluation,highestPriority,id,kind,types" {
		t.Errorf("Tier0Descriptor declares the client's fields, got %s", got)
	}
}

func strListed(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func keysOfRaw(t *testing.T, props map[string]json.RawMessage) []string {
	t.Helper()
	out := make([]string, 0, len(props))
	for k := range props {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestDetectionPolicyCandidatesDisabledKeepsDescribe — spec "A disabled
// plugin keeps its described name" (f6752887, design 2.1's THE LAST
// VALID DESCRIBE IS KEPT FOR DISPLAY): a plugin that described its
// detector (the double's name, description and confidence; the
// scenario's "Failing file" is the same contract) is disabled by an
// operator, and its plugins[] entry keeps that name, that description
// and that confidence with state reading disabled. Before the ruling a
// disabled plugin's row lost the whole described half (the describe
// belonged to the process the disable killed). The re-enable brings the
// type back to running with the same described half.
func TestDetectionPolicyCandidatesDisabledKeepsDescribe(t *testing.T) {
	dir := t.TempDir()
	e := bootDetectorEnv(t, dir, dir+"/test.db", nil, detPluginSpec{id: detPluginID, slug: detSlug, role: "primary"})
	e.waitPluginState(detPluginID, "running")
	const project = "demo"
	e.ensureProject(t, project)

	before, _ := e.candidates(t, project)
	row := before[detType]
	if row == nil || row["state"] != "running" || row["name"] != "Testplugin "+detSlug ||
		row["description"] != "One defect per failing file (the test double)." || row["confidence"] != "high" {
		t.Fatalf("the running plugin's type carries its described name, description and confidence, got %v", row)
	}
	name, desc, conf := row["name"], row["description"], row["confidence"]

	// the operator disables the plugin through the admin API
	code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, "")
	if code != http.StatusOK {
		t.Fatalf("disable = %d %v", code, out)
	}
	after := e.waitCandidateState(t, project, detType, "disabled")
	if after["state"] != "disabled" || after["name"] != name || after["description"] != desc || after["confidence"] != conf {
		t.Fatalf("a disabled plugin keeps its described name, description and confidence with state disabled: want name %v, description %v, confidence %v, got %v",
			name, desc, conf, after)
	}

	// enabled again: running, the same described half
	if code, out = e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, ""); code != http.StatusOK {
		t.Fatalf("enable = %d %v", code, out)
	}
	again := e.waitCandidateState(t, project, detType, "running")
	if again["name"] != name || again["description"] != desc || again["confidence"] != conf {
		t.Fatalf("the re-enabled plugin's type carries the same described half, got %v", again)
	}
}
