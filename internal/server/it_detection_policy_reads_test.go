package server_test

// it_detection_policy_reads_test.go — THE DETECTION POLICY'S TWO READS
// through real requests (openspec add-policy-picker, task 6; design §3)
// over the two-org jsHookWorld (it_js_policy_hook_test.go: org A with the
// space spc_hook and the projects p_hook / pz_hook, org B with pb_hook,
// and five detector rows across the three tiers). The server under test
// runs with the JS runtime OFF (the shipped default) — both reads are
// table-based and stay answerable, exactly as the listing does.
//
// THE ORACLES (tasks.md task 6):
//   (a) the candidates of the ungrouped p_hook are js:g.shared and
//       js:p.pone, never js:p.pzone nor org B's js:g.foreign; once p_hook
//       moves into spc_hook the read also answers js:s.sone — and a
//       project maintainer who is no space admin reads the same rows
//       while GET /detectors still lists the project tier alone (the one
//       detector read outside the authorship filter); the rows are
//       metadata only, the display law holds, a draft-only row carries an
//       empty active handle, runtime is false;
//   (b) a read-scoped token reads 200 on both routes, a token without
//       project-settings:read is refused, an unknown project answers 404
//       on both, ?plane=space answers 400 bad-plane (the auth table rows
//       pinned);
//   (c) after PUT /settings with the form's body (primary and enabled
//       naming js:p.pone) the effective read reports source project for
//       both fields and inherited equals the pre-save effective;
//   (d) a hand-corrupted org row lands in ignored and the answer is
//       still 200;
//   (e) a legacy project layer reads dialect legacy and its
//       rewrite.layer PUTs with 200 — then Stop overriding clears it;
//   (f) FIX ROUND 1 (design §3.3 item 8): org A's owner session on org
//       B's project path gets the same 404 BYTES as an unknown project
//       on both routes — the middleware answers the foreign project, the
//       handler's own probe (bound to the request's org) answers the
//       unknown one for an org-bound principal, and the two writers must
//       not differ even by key order;
//   (g) FIX ROUND 1 (item 11): the value cap is BEHAVIOURAL — a
//       fingerprint_policy value of exactly limits.valueBytesMax bytes
//       saves through PUT /settings, one byte more is refused naming the
//       cap, and nothing lands.
//
// TestDetectionPolicyReadsUnwired keeps the registry's unwired posture
// (the seam): the candidates read answers the detector reads' 503, the
// effective read stays answerable, and the 404 still comes first.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/jsdetector"
)

const (
	dpRead    = "/api/v1/projects/%s/detection-policy"
	dpCand    = dpRead + "/candidates"
	dpSetting = "/api/v1/projects/%s/settings"
)

// dpGet issues one GET with a token and answers status + parsed body.
func dpGet(t *testing.T, e *jsEnv, token, path string) (int, map[string]any) {
	t.Helper()
	status, _, body := e.call("GET", path, token, nil, nil)
	return status, body
}

// dpData answers the effective read's data object.
func dpData(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	data, _ := body["data"].(map[string]any)
	if data == nil {
		t.Fatalf("the read carries no data object: %v", body)
	}
	return data
}

// dpField answers fields.<key> of the effective read's data.
func dpField(t *testing.T, data map[string]any, key string) map[string]any {
	t.Helper()
	fields, _ := data["fields"].(map[string]any)
	f, _ := fields[key].(map[string]any)
	if f == nil {
		t.Fatalf("fields.%s missing: %v", key, data["fields"])
	}
	return f
}

// dpSub answers one provenance object's named sub-object (enabled's
// windows / async halves).
func dpSub(t *testing.T, f map[string]any, key string) map[string]any {
	t.Helper()
	sub, _ := f[key].(map[string]any)
	if sub == nil {
		t.Fatalf("%v missing inside %v", key, f)
	}
	return sub
}

// dpStrings renders a JSON array of strings (nil-safe).
func dpStrings(v any) []string {
	raw, _ := v.([]any)
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		s, _ := r.(string)
		out = append(out, s)
	}
	return out
}

func dpJoin(ss []string) string { return strings.Join(ss, ",") }

// dpTypesOf renders the candidate rows' type names in order.
func dpTypesOf(rows []any) []string {
	out := make([]string, 0, len(rows))
	for _, raw := range rows {
		if row, _ := raw.(map[string]any); row != nil {
			s, _ := row["type"].(string)
			out = append(out, s)
		}
	}
	return out
}

// dpCandidateTypes reads the candidates and answers their type names.
func dpCandidateTypes(t *testing.T, e *jsEnv, token, path string) []string {
	t.Helper()
	status, body := dpGet(t, e, token, path)
	if status != http.StatusOK {
		t.Fatalf("candidates %s = %d %v", path, status, body)
	}
	rows, _ := body["data"].([]any)
	return dpTypesOf(rows)
}

func TestDetectionPolicyReadsIT(t *testing.T) {
	t.Parallel()
	e := newJSDetectorEnv(t, false)
	jsHookWorld(t, e.authEnv)
	a := e.authEnv
	const read = "/api/v1/projects/p_hook/detection-policy"
	const cand = read + "/candidates"

	// the auth table rows ----------------------------------------------------
	t.Run("the auth table: both routes on project-settings:read, KindProject", func(t *testing.T) {
		for _, path := range []string{read, cand} {
			route, project, ok := auth.ResolveRoute("GET", path)
			if !ok {
				t.Fatalf("%s is not in the auth table", path)
			}
			if got := route.Scope.Resource + ":" + route.Scope.Action; got != "project-settings:read" {
				t.Errorf("%s scope = %s, want project-settings:read", path, got)
			}
			if route.Kind != auth.KindProject || project != "p_hook" {
				t.Errorf("%s kind/project = %d/%q, want KindProject/p_hook", path, route.Kind, project)
			}
		}
	})

	// (b) the scope, the unknown project, the plane parameter ------------------
	t.Run("the scope: read:* reads both, a token without project-settings:read is refused", func(t *testing.T) {
		_, ro := a.createKey(keyBody("dp-read", []string{"p_hook"}, []string{"read:*"}, ""))
		for _, path := range []string{read, cand} {
			if status, body := dpGet(t, e, ro, path); status != http.StatusOK {
				t.Errorf("read:* key on %s = %d %v, want 200 (project-settings:read rides read:*)", path, status, body)
			}
		}
		_, under := a.createKey(keyBody("dp-noscope", []string{"p_hook"}, []string{"results:read"}, ""))
		for _, path := range []string{read, cand} {
			status, raw := a.rawCall(t, "GET", path, under, "")
			if status != http.StatusForbidden || !strings.Contains(string(raw), "project-settings:read") {
				t.Errorf("a key without the scope on %s = %d %s, want the middleware's 403 naming project-settings:read", path, status, truncateFor(string(raw), 160))
			}
		}
		// no token at all: the middleware's 401
		if status, _ := a.rawCall(t, "GET", read, "", ""); status != http.StatusUnauthorized {
			t.Errorf("no token = %d, want 401", status)
		}
	})

	t.Run("an unknown project answers 404 on both; the plane parameter is honest", func(t *testing.T) {
		for _, path := range []string{fmt.Sprintf(dpRead, "dp-ghost"), fmt.Sprintf(dpCand, "dp-ghost")} {
			status, body := dpGet(t, e, adminToken, path)
			if status != http.StatusNotFound || body["error"] != "project-not-found" {
				t.Errorf("unknown project on %s = %d %v, want 404 project-not-found", path, status, body)
			}
		}
		for _, plane := range []string{"space", "org", "instance", "global"} {
			status, body := dpGet(t, e, adminToken, cand+"?plane="+plane)
			msg, _ := body["message"].(string)
			if status != http.StatusBadRequest || body["error"] != "bad-plane" || !strings.Contains(msg, "project plane only") {
				t.Errorf("plane=%s = %d %v, want 400 bad-plane naming the served plane", plane, status, body)
			}
		}
		// an absent plane reads as project
		if status, body := dpGet(t, e, adminToken, cand); status != http.StatusOK || body["plane"] != "project" {
			t.Errorf("an absent plane = %d %v, want 200 with plane project", status, body)
		}
	})

	// (a) the candidates are what the plane may name ---------------------------
	t.Run("the candidates: the plane's vantage, in the listing's order, metadata only", func(t *testing.T) {
		status, body := dpGet(t, e, adminToken, cand+"?plane=project")
		if status != http.StatusOK {
			t.Fatalf("candidates = %d %v", status, body)
		}
		if body["plane"] != "project" || body["runtime"] != false {
			t.Errorf("plane/runtime = %v/%v, want project/false (the kill switch as this read saw it)", body["plane"], body["runtime"])
		}
		rows, _ := body["data"].([]any)
		if got := dpJoin(dpTypesOf(rows)); got != "js:g.shared,js:p.pone" {
			t.Fatalf("the ungrouped p_hook's candidates = %s, want js:g.shared,js:p.pone (never js:p.pzone nor org B's js:g.foreign)", got)
		}
		for _, raw := range rows {
			row, _ := raw.(map[string]any)
			id, _ := row["id"].(string)
			for _, forbidden := range []string{"configSchema", "generations", "code", "activeCodeHash", "engineVersion"} {
				if _, has := row[forbidden]; has {
					t.Errorf("a candidate row carries %q — metadata only: %v", forbidden, row)
				}
			}
			for _, key := range []string{"id", "displayId", "type", "slug", "name", "description", "tier", "ownerId", "activeGenerationId", "draftGenerationId", "nameable", "reason"} {
				if _, has := row[key]; !has {
					t.Errorf("a candidate row misses %q: %v", key, row)
				}
			}
			display, _ := row["displayId"].(string)
			if display != jsdetector.DisplayID(id) || !strings.HasPrefix(display, "DET-") {
				t.Errorf("display law: %v.displayId = %v", id, row["displayId"])
			}
			if row["nameable"] != true || row["reason"] != "" {
				t.Errorf("at the project plane every listed row is nameable: %v", row)
			}
			if row["activeGenerationId"] != "" {
				t.Errorf("a row with no generation carries an empty active handle: %v", row)
			}
		}
		// org B's vantage: its own org row alone
		if got := dpCandidateTypes(t, e, adminToken, "/api/v1/projects/pb_hook/detection-policy/candidates"); dpJoin(got) != "js:g.foreign" {
			t.Errorf("org B's project = %s, want js:g.foreign alone", dpJoin(got))
		}

		// A PROJECT MAINTAINER who is no space admin (the project tier alone)
		maintID := apiCreateUser(t, a, "dp.maint", "password-one", false)
		apiSetRole(t, a, "/api/v1/admin/users/"+maintID+"/roles/p_hook", "maintainer", "")
		maint := loginAs(t, a, "dp.maint", "password-one")
		if got := dpCandidateTypes(t, e, maint, cand); dpJoin(got) != "js:g.shared,js:p.pone" {
			t.Errorf("the maintainer's candidates = %s, want the org and the project rows", dpJoin(got))
		}
		// after the move into spc_hook the read also answers the space's row
		if _, err := e.dbh.Write.ExecContext(context.Background(), `UPDATE projects SET space_id = 'spc_hook' WHERE id = 'p_hook'`); err != nil {
			t.Fatal(err)
		}
		if got := dpCandidateTypes(t, e, maint, cand); dpJoin(got) != "js:g.shared,js:s.sone,js:p.pone" {
			t.Errorf("the maintainer's candidates after the move = %s, want js:g.shared,js:s.sone,js:p.pone", dpJoin(got))
		}
		// ... while the authoring listing for the SAME caller still filters
		status, _, body = e.call("GET", "/api/v1/projects/p_hook/detectors", maint, nil, nil)
		listed, _ := body["data"].([]any)
		if status != http.StatusOK || dpJoin(dpTypesOf(listed)) != "js:p.pone" {
			t.Errorf("the maintainer's GET /detectors = %d %v, want js:p.pone alone (authorship still filters)", status, body["data"])
		}
	})

	// (c) the loop's read-back ---------------------------------------------------
	t.Run("after the form's save the project answers both fields; inherited is the pre-save effective", func(t *testing.T) {
		_, before := dpGet(t, e, adminToken, read)
		prePrimary := dpField(t, dpData(t, before), "primary")["effective"]
		preEnabled := dpField(t, dpData(t, before), "enabled")["effective"]
		// the form's body: the two fields, no null-valued key, the detector ticked and chosen
		status, _, body := e.admin("PUT", fmt.Sprintf(dpSetting, "p_hook"), jsonBody(t, map[string]any{
			"values": map[string]any{"fingerprint_policy": map[string]any{
				"primary": "js:p.pone", "enabled": []string{"top", "bottom", "js:p.pone"}}}}))
		if status != http.StatusOK {
			t.Fatalf("the form's save = %d %v", status, body)
		}
		_, after := dpGet(t, e, adminToken, read)
		data := dpData(t, after)
		for _, key := range []string{"primary", "enabled"} {
			if got := dpField(t, data, key); got["source"] != "project" {
				t.Errorf("%s.source after the save = %v, want project", key, got["source"])
			}
		}
		enabled := dpField(t, data, "enabled")
		if w := dpSub(t, enabled, "windows"); w["source"] != "project" || dpJoin(dpStrings(w["effective"])) != "top,bottom" {
			t.Errorf("enabled.windows = %v, want project with top,bottom", w)
		}
		if as := dpSub(t, enabled, "async"); as["source"] != "project" || dpJoin(dpStrings(as["effective"])) != "js:p.pone" {
			t.Errorf("enabled.async = %v, want project with js:p.pone", as)
		}
		if p := dpField(t, data, "primary"); p["effective"] != "js:p.pone" || p["inherited"] != prePrimary || p["inheritedSource"] != "default" {
			t.Errorf("primary = %v, want js:p.pone from project inheriting %v from default", p, prePrimary)
		}
		if got := dpJoin(dpStrings(enabled["effective"])); got != "top,bottom,js:p.pone" {
			t.Errorf("enabled.effective = %s", got)
		}
		if got := dpJoin(dpStrings(enabled["inherited"])); got != dpJoin(dpStrings(preEnabled)) || enabled["inheritedSource"] != "default" {
			t.Errorf("enabled.inherited = %s from %v, want the pre-save effective %v from default", got, enabled["inheritedSource"], preEnabled)
		}
		stored, _ := data["stored"].(map[string]any)
		if stored == nil || stored["dialect"] != "detection" {
			t.Errorf("stored = %v, want the project's detection layer", data["stored"])
		}
		var planes []string
		layers, _ := data["layers"].([]any)
		for _, raw := range layers {
			l, _ := raw.(map[string]any)
			planes = append(planes, l["plane"].(string))
		}
		if dpJoin(planes) != "project" {
			t.Errorf("layers = %s, want the project plane alone", dpJoin(planes))
		}
		if data["rewrite"] != nil {
			t.Errorf("rewrite = %v, want null", data["rewrite"])
		}
		// the vocabulary and the limits ride the read
		vocab, _ := data["vocabulary"].(map[string]any)
		limits, _ := data["limits"].(map[string]any)
		if vocab == nil || vocab["fallbacks"] == nil || vocab["jsFamily"] == nil || limits == nil || limits["enabledMax"] != float64(16) || limits["valueBytesMax"] != float64(4096) {
			t.Errorf("vocabulary = %v, limits = %v", vocab, limits)
		}
	})

	// (d) honesty ------------------------------------------------------------------
	t.Run("a hand-corrupted org row is ignored and said; the answer is still 200", func(t *testing.T) {
		if _, err := e.dbh.Write.ExecContext(context.Background(), `INSERT INTO org_settings (org_id, key, value, updated_at, updated_by) VALUES (?, 'fingerprint_policy', ?, ?, 'test')
			ON CONFLICT(org_id, key) DO UPDATE SET value = excluded.value`, jsHookOrgA, `{"primary":"top","match_type":"bottom"}`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { // a plain context: t.Context is cancelled by then
			if _, err := e.dbh.Write.ExecContext(context.Background(), `DELETE FROM org_settings WHERE org_id = ? AND key = 'fingerprint_policy'`, jsHookOrgA); err != nil {
				t.Fatal(err)
			}
		})
		status, body := dpGet(t, e, adminToken, read)
		if status != http.StatusOK {
			t.Fatalf("a corrupt plane never fails the read: %d %v", status, body)
		}
		data := dpData(t, body)
		ignored, _ := data["ignored"].([]any)
		if len(ignored) != 1 {
			t.Fatalf("ignored = %v, want the org row", data["ignored"])
		}
		ig, _ := ignored[0].(map[string]any)
		reason, _ := ig["reason"].(string)
		if ig["plane"] != "org" || ig["field"] != nil || !strings.Contains(reason, "mixed dialects") {
			t.Errorf("ignored[0] = %v, want the org plane with the parse's reason", ig)
		}
		layers, _ := data["layers"].([]any)
		for _, raw := range layers {
			if l, _ := raw.(map[string]any); l["plane"] == "org" {
				t.Errorf("layers lists the corrupt org plane: %v", l)
			}
		}
		if p := dpField(t, data, "primary"); p["source"] == "org" {
			t.Errorf("primary is answered from the corrupt org row: %v", p)
		}
	})

	// (e) the legacy rewrite --------------------------------------------------------
	t.Run("a legacy layer reads legacy and its rewrite saves", func(t *testing.T) {
		status, _, body := e.admin("PUT", fmt.Sprintf(dpSetting, "p_hook"), jsonBody(t, map[string]any{
			"values": map[string]any{"fingerprint_policy": map[string]any{"match_type": "bottom", "plugin_types": []string{"plugin:one"}}}}))
		if status != http.StatusOK {
			t.Fatalf("the legacy save = %d %v", status, body)
		}
		_, read1 := dpGet(t, e, adminToken, read)
		data := dpData(t, read1)
		stored, _ := data["stored"].(map[string]any)
		if stored == nil || stored["dialect"] != "legacy" {
			t.Fatalf("stored = %v, want the legacy dialect", data["stored"])
		}
		rw, _ := data["rewrite"].(map[string]any)
		if rw == nil || rw["blocked"] != nil {
			t.Fatalf("rewrite = %v, want the offered recipe", data["rewrite"])
		}
		layer, _ := rw["layer"].(map[string]any)
		if layer == nil || layer["primary"] != "bottom" || dpJoin(dpStrings(layer["enabled"])) != "top,bottom,plugin:one" {
			t.Fatalf("rewrite.layer = %v, want primary bottom and enabled top,bottom,plugin:one", layer)
		}
		// the recipe PUTs as-is
		status, _, body = e.admin("PUT", fmt.Sprintf(dpSetting, "p_hook"), jsonBody(t, map[string]any{
			"values": map[string]any{"fingerprint_policy": layer}}))
		if status != http.StatusOK {
			t.Fatalf("the rewrite's save = %d %v", status, body)
		}
		_, read2 := dpGet(t, e, adminToken, read)
		data = dpData(t, read2)
		if stored, _ = data["stored"].(map[string]any); stored == nil || stored["dialect"] != "detection" || data["rewrite"] != nil {
			t.Errorf("after the rewrite: stored = %v rewrite = %v, want detection and no recipe", data["stored"], data["rewrite"])
		}
		if p := dpField(t, data, "primary"); p["effective"] != "bottom" || p["source"] != "project" {
			t.Errorf("primary after the rewrite = %v, want bottom from project", p)
		}
		if as := dpSub(t, dpField(t, data, "enabled"), "async"); dpJoin(dpStrings(as["effective"])) != "plugin:one" {
			t.Errorf("enabled.async after the rewrite = %v, want plugin:one", as["effective"])
		}
		// Stop overriding: the DELETE clears the plane, every row back to Inherit
		if status, _ := a.rawCall(t, "DELETE", "/api/v1/projects/p_hook/settings/fingerprint_policy", adminToken, ""); status != http.StatusNoContent {
			t.Fatalf("stop overriding = %d, want 204", status)
		}
		_, read3 := dpGet(t, e, adminToken, read)
		data = dpData(t, read3)
		if _, has := data["stored"]; has {
			t.Errorf("stored must be absent after the delete: %v", data["stored"])
		}
		if p := dpField(t, data, "primary"); p["source"] != "default" || p["effective"] != "" {
			t.Errorf("primary after the delete = %v, want the derivation from default", p)
		}
	})
	// (f) the cross-org 404, by bytes -------------------------------------------------
	t.Run("org A's token on org B's project path: the same 404 BYTES as an unknown project, on both routes", func(t *testing.T) {
		// an org-A owner session: a user created through the API, then MOVED
		// to org A (the tenancy battery's own cast — the membership row is
		// the door; owner carries the content wildcard org-wide, so an
		// unknown project passes the middleware's isolation and reaches
		// the handler's own probe)
		oaID := apiCreateUser(t, a, "dp.orga", "password-one", false)
		for _, stmt := range []struct {
			q  string
			as []any
		}{
			{`UPDATE users SET org_id = ? WHERE id = ?`, []any{jsHookOrgA, oaID}},
			{`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`, []any{jsHookOrgA, oaID}},
		} {
			if _, err := e.dbh.Write.ExecContext(context.Background(), stmt.q, stmt.as...); err != nil {
				t.Fatalf("move the user to org A: %v", err)
			}
		}
		oa := loginAs(t, a, "dp.orga", "password-one")
		norm := func(b []byte) string {
			return strings.NewReplacer("pb_hook", "<project>", "dp-ghost-orga", "<project>").Replace(string(b))
		}
		for _, path := range []string{read, cand} {
			foreign := strings.Replace(path, "p_hook", "pb_hook", 1)
			ghost := strings.Replace(path, "p_hook", "dp-ghost-orga", 1)
			fs, fb := a.rawCall(t, "GET", foreign, oa, "")
			gs, gb := a.rawCall(t, "GET", ghost, oa, "")
			if fs != http.StatusNotFound || gs != http.StatusNotFound {
				t.Errorf("foreign = %d, unknown = %d on %s; want 404 and 404", fs, gs, path)
			}
			if norm(fb) != norm(gb) {
				t.Errorf("the two 404s differ BY BYTES on %s (a key order alone is an existence oracle):\n foreign %s\n unknown %s", path, norm(fb), norm(gb))
			}
			// and they are the middleware's no-leak envelope (sorted keys), naming neither org
			if body := norm(fb); !strings.HasPrefix(body, `{"error":"project-not-found","guidance":"create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS","message":"project \"<project>\" does not exist","status":404}`) {
				t.Errorf("the 404 is not the middleware's no-leak bytes on %s: %s", path, body)
			}
			if strings.Contains(string(fb)+string(gb), jsHookOrgB) {
				t.Errorf("a 404 names the foreign org: %s %s", fb, gb)
			}
		}
		// the control: the same org-A owner reads its OWN project 200 on both
		for _, path := range []string{read, cand} {
			if status, _ := dpGet(t, e, oa, path); status != http.StatusOK {
				t.Errorf("org A's owner on its own project %s = %d, want 200", path, status)
			}
		}
	})

	// (g) the value cap, behavioural ----------------------------------------------------
	t.Run("the value cap: limits.valueBytesMax bytes save, one more is refused and nothing lands", func(t *testing.T) {
		_, body := dpGet(t, e, adminToken, read)
		limits, _ := dpData(t, body)["limits"].(map[string]any)
		if limits == nil {
			t.Fatalf("limits missing: %v", body)
		}
		capBytes, _ := limits["valueBytesMax"].(float64)
		if capBytes != 4096 {
			t.Fatalf("limits.valueBytesMax = %v, want 4096", limits["valueBytesMax"])
		}
		// a valid detection layer of an exact byte length: the detectors map
		// carries a padded config (shape-only on this plane; no shipped
		// detector declares a schema)
		layerOf := func(n int) json.RawMessage {
			t.Helper()
			base, _ := json.Marshal(map[string]any{"detectors": map[string]any{"pad": map[string]any{"note": ""}}})
			raw, err := json.Marshal(map[string]any{"detectors": map[string]any{"pad": map[string]any{"note": strings.Repeat("a", n-len(base))}}})
			if err != nil || len(raw) != n {
				t.Fatalf("a %d-byte layer: %d bytes (%v)", n, len(raw), err)
			}
			return raw
		}
		put := func(layer json.RawMessage) (int, map[string]any) {
			t.Helper()
			status, _, body := e.admin("PUT", fmt.Sprintf(dpSetting, "p_hook"), jsonBody(t, map[string]any{
				"values": map[string]json.RawMessage{"fingerprint_policy": layer}}))
			return status, body
		}
		t.Cleanup(func() { // a plain context: t.Context is cancelled by then
			_, _ = a.rawCall(t, "DELETE", "/api/v1/projects/p_hook/settings/fingerprint_policy", adminToken, "")
		})
		status, body := put(layerOf(int(capBytes)))
		if status != http.StatusOK {
			t.Fatalf("%d bytes must save: %d %v", int(capBytes), status, body)
		}
		if stored := storedProjectPolicy(t, a, "p_hook"); len(stored) != int(capBytes) {
			t.Errorf("the stored value is %d bytes, want the %d saved", len(stored), int(capBytes))
		}
		// the read reports it as a stored detection layer
		_, after := dpGet(t, e, adminToken, read)
		if stored, _ := dpData(t, after)["stored"].(map[string]any); stored == nil || stored["dialect"] != "detection" {
			t.Errorf("stored = %v, want the padded detection layer", dpData(t, after)["stored"])
		}
		status, body = put(layerOf(int(capBytes) + 1))
		msg, _ := body["message"].(string)
		if status != http.StatusBadRequest || body["error"] != "bad-settings-value" || !strings.Contains(msg, fmt.Sprintf("fingerprint_policy exceeds %d bytes", int(capBytes))) {
			t.Errorf("%d bytes = %d %v, want 400 bad-settings-value naming the %d-byte cap", int(capBytes)+1, status, body, int(capBytes))
		}
		if stored := storedProjectPolicy(t, a, "p_hook"); len(stored) != int(capBytes) {
			t.Errorf("the refused save landed: the stored value is %d bytes, want the %d-byte one", len(stored), int(capBytes))
		}
	})
}

// TestDetectionPolicyReadsUnwired — the registry's unwired posture (THE
// SEAM, SetJSDetectorService(nil) — it_detectors_test.go's own guard):
// the candidates read answers the detector reads' 503, never an empty
// list in place of a refusal, while the effective read STAYS answerable —
// it is the triage service's read (the planes resolve from the settings
// tables), not the registry's. The unknown-project 404 precedes the
// wiring on both. (The effective read's own tri == nil guard — a bare
// Server{} literal, which no constructor produces: NewWithOptions always
// constructs the triage service — is defensive.)
func TestDetectionPolicyReadsUnwired(t *testing.T) {
	t.Parallel()
	e := newJSDetectorEnv(t, false)
	seedProj(t, e.dbh, "uw-dp")
	const read = "/api/v1/projects/uw-dp/detection-policy"
	const cand = read + "/candidates"
	// THE WIRING: untouched, both reads are the real services' (200)
	for _, path := range []string{read, cand} {
		if status, _, body := e.admin("GET", path, nil); status != http.StatusOK {
			t.Fatalf("the wired default: %s = %d %v, want 200 (the real services answer from construction)", path, status, body)
		}
	}
	e.srv.SetJSDetectorService(nil)
	if status, _, body := e.admin("GET", cand, nil); status != http.StatusServiceUnavailable || body["error"] != "detector_registry_unavailable" {
		t.Errorf("unwired candidates = %d %v, want 503 detector_registry_unavailable", status, body)
	}
	if status, _, body := e.admin("GET", read, nil); status != http.StatusOK {
		t.Errorf("the effective read is the triage service's, not the registry's = %d %v, want 200", status, body)
	}
	for _, path := range []string{"/api/v1/projects/uw-ghost/detection-policy", "/api/v1/projects/uw-ghost/detection-policy/candidates"} {
		if status, _, body := e.admin("GET", path, nil); status != http.StatusNotFound || body["error"] != "project-not-found" {
			t.Errorf("unwired unknown project on %s = %d %v, want 404 project-not-found first", path, status, body)
		}
	}
}
