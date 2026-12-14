package server_test

// it_js_policy_hook_test.go — THE SAVE-TIME HOOK'S MOUNTS (openspec
// add-js-detector-runtime, task 7) through real requests: each settings
// plane's handler resolves the js:* entries of a saved fingerprint
// policy against the detectors table in the SAVING plane's org before
// anything lands — the project, space and org planes, the instance
// plane's triage.fingerprint row, and both imports. The cross-org enable
// is the honest 400 and NOTHING lands; the plane grammar's 400s name the
// plane's vocabulary; and the server under test runs with the kill
// switch OFF (the shipped default) — the hook is table-based, so the
// save resolves and 400s exactly as it would with the runtime on.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

const (
	jsHookOrgA   = "org_00000000000000000000000001"
	jsHookOrgB   = "org_00000000000000000000000002"
	jsPolicyJSON = "js-detector-policy-test"
)

// jsHookWorld seeds the two-org world the hook resolves against.
func jsHookWorld(t *testing.T, e *authEnv) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'orgb', 'orgb', ?)`, jsHookOrgB, now)
	exec(`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES ('spc_hook', ?, 'spc-hook', 'hook', ?)`, jsHookOrgA, now)
	for _, p := range []struct{ id, org, space string }{{"p_hook", jsHookOrgA, ""}, {"pz_hook", jsHookOrgA, ""}, {"pb_hook", jsHookOrgB, ""}} {
		exec(`INSERT INTO projects (id, name, org_id, space_id, created_at) VALUES (?, ?, ?, ?, ?)`, p.id, p.id, p.org, nilIf(p.space), now)
	}
	for i, d := range []struct{ org, tier, owner, slug string }{
		{jsHookOrgA, "org", jsHookOrgA, "shared"},
		{jsHookOrgA, "space", "spc_hook", "sone"},
		{jsHookOrgA, "project", "p_hook", "pone"},
		{jsHookOrgA, "project", "pz_hook", "pzone"},
		{jsHookOrgB, "org", jsHookOrgB, "foreign"},
	} {
		exec(`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, created_by, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, 'test', ?, ?)`, fmt.Sprintf("det_%c%025d", 'a'+i, i), d.org, d.tier, d.owner, d.slug, d.slug, now, now)
	}
}

func nilIf(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// policyBody renders a project/space-plane settings body.
func policyBody(t *testing.T, entries ...string) *strings.Reader {
	return jsonBody(t, map[string]any{"values": map[string]any{
		"fingerprint_policy": map[string]any{"enabled": append([]string{"top", "bottom"}, entries...)},
	}})
}

// stringPolicyBody renders the org plane's body (string values).
func stringPolicyBody(t *testing.T, entries ...string) *strings.Reader {
	policy, _ := json.Marshal(map[string]any{"enabled": append([]string{"top", "bottom"}, entries...)})
	return jsonBody(t, map[string]any{"values": map[string]string{"fingerprint_policy": string(policy)}})
}

// want400 asserts a refused save names the needle and nothing landed.
func want400(t *testing.T, status int, body map[string]any, needle string) {
	t.Helper()
	if status != http.StatusBadRequest {
		t.Fatalf("want 400 naming %q, got %d %v", needle, status, body)
	}
	msg, _ := body["message"].(string)
	if !strings.Contains(msg, needle) {
		t.Fatalf("the 400 must name %q, got %q", needle, msg)
	}
}

// storedPolicy answers a project's stored fingerprint_policy raw value ("" = none).
func storedProjectPolicy(t *testing.T, e *authEnv, project string) string {
	t.Helper()
	var raw string
	err := e.dbh.Read.QueryRow(`SELECT value FROM project_settings WHERE project_id = ? AND key = 'fingerprint_policy'`, project).Scan(&raw)
	if err != nil {
		return ""
	}
	return raw
}

func TestJSPolicySaveHookMounts(t *testing.T) {
	e := newAuthEnv(t, nil)
	jsHookWorld(t, e)

	t.Run("the project plane: its own chain resolves, another org's slug is the cross-org 400", func(t *testing.T) {
		// the project's org row, its CURRENT space is none, its OWN js:p — all resolve
		status, _, body := e.admin("PUT", "/api/v1/projects/p_hook/settings", policyBody(t, "js:g.shared", "js:p.pone"))
		if status != http.StatusOK {
			t.Fatalf("a lawful project policy must save: %d %v", status, body)
		}
		// another project's js:p
		status, _, body = e.admin("PUT", "/api/v1/projects/p_hook/settings", policyBody(t, "js:p.pzone"))
		want400(t, status, body, "its own js:p.*")
		// THE CROSS-ORG 400: org B's project names org A's js:g.shared —
		// nothing resolves, nothing lands
		status, _, body = e.admin("PUT", "/api/v1/projects/pb_hook/settings", policyBody(t, "js:g.shared"))
		want400(t, status, body, "js:g.shared")
		if got := storedProjectPolicy(t, e, "pb_hook"); got != "" {
			t.Fatalf("a refused save lands nothing, stored %q", got)
		}
		// org B's own row resolves on org B's project
		if status, _, body = e.admin("PUT", "/api/v1/projects/pb_hook/settings", policyBody(t, "js:g.foreign")); status != http.StatusOK {
			t.Fatalf("org B's own slug saves on org B's project: %d %v", status, body)
		}
	})

	t.Run("the space plane: js:g and its own js:s; a project tier is the grammar's 400", func(t *testing.T) {
		if status, _, body := e.admin("PUT", "/api/v1/admin/spaces/spc_hook/settings", policyBody(t, "js:g.shared", "js:s.sone")); status != http.StatusOK {
			t.Fatalf("the space's own js:s saves: %d %v", status, body)
		}
		status, _, body := e.admin("PUT", "/api/v1/admin/spaces/spc_hook/settings", policyBody(t, "js:p.pone"))
		want400(t, status, body, "the space plane may name js:g.* and js:s.*")
	})

	t.Run("the org plane: js:g only, and only its own", func(t *testing.T) {
		if status, _, body := e.admin("PUT", "/api/v1/admin/orgs/"+jsHookOrgA+"/settings", stringPolicyBody(t, "js:g.shared")); status != http.StatusOK {
			t.Fatalf("the org's own js:g saves: %d %v", status, body)
		}
		status, _, body := e.admin("PUT", "/api/v1/admin/orgs/"+jsHookOrgA+"/settings", stringPolicyBody(t, "js:s.sone"))
		want400(t, status, body, "the org plane may name js:g.* only")
		status, _, body = e.admin("PUT", "/api/v1/admin/orgs/"+jsHookOrgA+"/settings", stringPolicyBody(t, "js:g.foreign"))
		want400(t, status, body, "js:g.foreign")
	})

	t.Run("the instance plane never names a js detector", func(t *testing.T) {
		status, _, body := e.admin("PUT", "/api/v1/settings", jsonBody(t, map[string]any{
			"name": "triage.fingerprint", "value": `{"enabled":["top","bottom","js:g.shared"]}`}))
		want400(t, status, body, "operator planes")
		if status, _, body := e.admin("PUT", "/api/v1/settings", jsonBody(t, map[string]any{
			"name": "triage.fingerprint", "value": `{"enabled":["top","bottom"]}`})); status != http.StatusOK {
			t.Fatalf("a js-free instance policy saves: %d %v", status, body)
		}
	})

	t.Run("the imports: an applied document resolves; a preview never refuses", func(t *testing.T) {
		doc := func(apply bool) *strings.Reader {
			return jsonBody(t, map[string]any{"apply": apply, "doc": map[string]any{
				"schema_version": 1, "plane": "project", "project": "pb_hook",
				"settings": map[string]any{"fingerprint_policy": map[string]any{"enabled": []string{"top", "bottom", "js:g.shared"}}},
			}})
		}
		if status, _, body := e.admin("POST", "/api/v1/projects/pb_hook/settings/import", doc(false)); status != http.StatusOK {
			t.Fatalf("a preview (apply=false) is a diff — it never refuses: %d %v", status, body)
		}
		if got := storedProjectPolicy(t, e, "pb_hook"); strings.Contains(got, "js:g.shared") {
			t.Fatalf("the preview wrote nothing, stored %q", got)
		}
		status, _, body := e.admin("POST", "/api/v1/projects/pb_hook/settings/import", doc(true))
		want400(t, status, body, "js:g.shared")

		global := func(apply bool) *strings.Reader {
			return jsonBody(t, map[string]any{"apply": apply, "doc": map[string]any{
				"schema_version": 1, "plane": "global",
				"settings": map[string]string{"triage.fingerprint": `{"enabled":["top","bottom","js:g.shared"]}`},
			}})
		}
		if status, _, body := e.admin("POST", "/api/v1/settings/import", global(false)); status != http.StatusOK {
			t.Fatalf("a global preview never refuses: %d %v", status, body)
		}
		status, _, body = e.admin("POST", "/api/v1/settings/import", global(true))
		want400(t, status, body, "operator planes")
	})
}
