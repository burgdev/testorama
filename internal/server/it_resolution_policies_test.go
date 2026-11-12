// Integration tests for resolution policies (openspec
// add-resolution-policies): the effective-policy surface with per-field
// provenance, the global admin editor, the project KV layer, per-defect
// overrides riding the defect detail, and the withinDays bound surfacing
// in the triage queue end-to-end (mint → confirm verifies).
package server_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// seedProj ingests one passed result: auto-creates the `proj` project
// (project-scoped surfaces 404 unknown projects) and a green run.
func (e *triageEnv) seedProj(t *testing.T) {
	t.Helper()
	code, body := e.upload(t, map[string]any{
		"uuid": "seed-1", "historyId": "seed-h", "name": "Seed.smoke", "fullName": "Seed.smoke",
		"status": "passed", "start": 1, "stop": 2,
	})
	if code != 201 && code != 200 {
		t.Fatalf("seed upload: %d %v", code, body)
	}
}

// The effective read answers the built-in default with provenance.
func TestResolutionPolicyEffectiveDefault(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	e.seedProj(t)
	code, body := e.get(t, "/api/v1/projects/proj/defects/resolution-policy", nil)
	if code != 200 {
		t.Fatalf("effective read: %d", code)
	}
	data, _ := body["data"].(map[string]any)
	pol, _ := data["policy"].(map[string]any)
	if pol["mode"] != "occurrence" {
		t.Fatalf("default mode: %v", pol["mode"])
	}
	if n, _ := pol["n"].(float64); n != 3 {
		t.Fatalf("default N: %v", pol["n"])
	}
	if data["source"] != "default" {
		t.Fatalf("default source: %v", data["source"])
	}
}

// The global admin editor validates and the effective read names the
// plane per field.
func TestResolutionPolicyGlobalEditorAndProvenance(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	e.seedProj(t)

	// Invalid mode: honest 400.
	if code, _ := e.put(t, "/api/v1/admin/triage/resolution-policy",
		map[string]any{"mode": "sometimes"}); code != 400 {
		t.Fatalf("bad mode must 400, got %d", code)
	}
	// Valid partial: mode only.
	if code, _ := e.put(t, "/api/v1/admin/triage/resolution-policy",
		map[string]any{"mode": "quietWindow", "withinDays": 14}); code != 200 {
		t.Fatalf("global put: %d", code)
	}
	// Project tightens N through the settings KV.
	if code, _ := e.put(t, "/api/v1/projects/proj/settings",
		map[string]any{"values": map[string]any{"resolution_policy": map[string]any{"n": 5}}}); code != 200 {
		t.Fatalf("project kv put: %d", code)
	}
	// The honest 400 for junk shapes.
	if code, _ := e.put(t, "/api/v1/projects/proj/settings",
		map[string]any{"values": map[string]any{"resolution_policy": map[string]any{"mode": "nope"}}}); code != 400 {
		t.Fatalf("junk mode must 400, got %d", code)
	}

	code, body := e.get(t, "/api/v1/projects/proj/defects/resolution-policy", nil)
	if code != 200 {
		t.Fatalf("effective read: %d", code)
	}
	data, _ := body["data"].(map[string]any)
	pol, _ := data["policy"].(map[string]any)
	if pol["mode"] != "quietWindow" {
		t.Fatalf("mode must come from global: %v", pol["mode"])
	}
	if n, _ := pol["n"].(float64); n != 5 {
		t.Fatalf("n must come from project: %v", pol["n"])
	}
	if data["source"] != "project" {
		t.Fatalf("headline source: %v", data["source"])
	}
	fields, _ := data["fields"].(map[string]any)
	if fields["mode"] != "global" || fields["n"] != "project" {
		t.Fatalf("per-field sources: %v", fields)
	}
}

// A defect's override rides the detail view; clearing it resumes the
// chain.
func TestResolutionPolicyPerDefectOverride(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	e.seedProj(t)
	code, body := e.post(t, "/api/v1/projects/proj/defects",
		map[string]any{"title": "flaky checkout", "category": "product"}, nil)
	if code != 201 {
		t.Fatalf("create defect: %d", code)
	}
	d, _ := body["data"].(map[string]any)
	id, _ := d["id"].(string)

	if code, _ := e.put(t, "/api/v1/projects/proj/defects/"+id+"/resolution-policy",
		map[string]any{"mode": "manual", "n": 7}); code != 200 {
		t.Fatalf("override put: %d", code)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d", code)
	}
	data, _ := body["data"].(map[string]any)
	eff, _ := data["resolutionPolicy"].(map[string]any)
	if eff == nil {
		t.Fatal("defect detail must carry resolutionPolicy")
	}
	pol, _ := eff["policy"].(map[string]any)
	if pol["mode"] != "manual" {
		t.Fatalf("override mode: %v", pol["mode"])
	}
	if n, _ := pol["n"].(float64); n != 7 {
		t.Fatalf("override n: %v", pol["n"])
	}
	if eff["source"] != "override" {
		t.Fatalf("override source: %v", eff["source"])
	}
	def, _ := data["defect"].(map[string]any)
	if ov, _ := def["resolutionOverride"].(map[string]any); ov == nil || ov["mode"] != "manual" {
		t.Fatalf("defect carries the raw override: %v", def["resolutionOverride"])
	}

	// Clear: the chain resumes.
	if code, _ := e.del(t, "/api/v1/projects/proj/defects/"+id+"/resolution-policy"); code != 200 {
		t.Fatalf("override clear: %d", code)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects/resolution-policy?defect="+id, nil)
	if code != 200 {
		t.Fatalf("effective read: %d", code)
	}
	data, _ = body["data"].(map[string]any)
	if data["source"] != "default" {
		t.Fatalf("after clear: %v", data["source"])
	}
}

// The withinDays bound surfaces in the queue end-to-end: a fixed defect
// whose bound passed without N mints a kind=verify row; confirming it
// verifies the defect through the public API.
func TestResolutionPolicyWithinDaysSurfacesAndConfirms(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	e.seedProj(t)

	// Project policy: occurrence, N=3, withinDays=7.
	if code, _ := e.put(t, "/api/v1/projects/proj/settings",
		map[string]any{"values": map[string]any{"resolution_policy": map[string]any{
			"mode": "occurrence", "n": 3, "withinDays": 7}}}); code != 200 {
		t.Fatalf("project policy: %d", code)
	}

	// A defect with a project scope, fixed 10 days ago, no runs since.
	code, body := e.post(t, "/api/v1/projects/proj/defects",
		map[string]any{"title": "env flapper", "scopes": []string{"project:proj"}}, nil)
	if code != 201 {
		t.Fatalf("create defect: %d", code)
	}
	d, _ := body["data"].(map[string]any)
	id, _ := d["id"].(string)
	if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
		map[string]any{"to": "known"}, nil); code != 200 {
		t.Fatalf("known: %d", code)
	}
	if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
		map[string]any{"to": "fixed"}, nil); code != 200 {
		t.Fatalf("fixed: %d", code)
	}
	// Age the fix past the bound.
	past := time.Now().Add(-10 * 24 * time.Hour).UnixMilli()
	if _, err := e.dbh.Write.Exec(`UPDATE defects SET fixed_at = ? WHERE id = ?`, past, id); err != nil {
		t.Fatal(err)
	}

	// The sweep runs every 80ms; the verify row must appear and stay ONE.
	var row map[string]any
	deadline := time.Now().Add(5 * time.Second)
	for row == nil && time.Now().Before(deadline) {
		code, body = e.get(t, "/api/v1/projects/proj/triage/queue?kind=verify", nil)
		if code == 200 {
			if items, _ := body["data"].([]any); len(items) > 0 {
				row, _ = items[0].(map[string]any)
			}
		}
		if row == nil {
			time.Sleep(120 * time.Millisecond)
		}
	}
	if row == nil {
		t.Fatal("the withinDays bound must surface a kind=verify queue row")
	}
	if row["defectId"] != id {
		t.Fatalf("surfaced row defect: %v", row["defectId"])
	}
	if m, _ := row["sampleMessage"].(string); m == "" || !contains(m, "human decision") {
		t.Fatalf("surfaced copy: %v", row["sampleMessage"])
	}

	// Confirm: the human verifies.
	if code, _ := e.post(t, "/api/v1/projects/proj/triage/queue/"+fmt.Sprint(row["id"])+"/confirm",
		map[string]any{}, nil); code != 200 {
		t.Fatalf("confirm verify row: %d", code)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d", code)
	}
	data, _ := body["data"].(map[string]any)
	def, _ := data["defect"].(map[string]any)
	if def["state"] != "verified" {
		t.Fatalf("confirm must verify, got %v", def["state"])
	}
}

// A human reopen through the public API pins the exemption and the
// detail view states it.
func TestResolutionPolicyHumanReopenExemptInView(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	e.seedProj(t)
	code, body := e.post(t, "/api/v1/projects/proj/defects",
		map[string]any{"title": "stubborn one"}, nil)
	if code != 201 {
		t.Fatalf("create: %d", code)
	}
	d, _ := body["data"].(map[string]any)
	id, _ := d["id"].(string)
	for _, to := range []string{"known", "fixed", "verified"} {
		if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
			map[string]any{"to": to}, nil); code != 200 {
			t.Fatalf("%s: %d", to, code)
		}
	}
	if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+id+"/transition",
		map[string]any{"to": "known", "note": "not actually fixed"}, nil); code != 200 {
		t.Fatalf("human reopen: %d", code)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("detail: %d", code)
	}
	data, _ := body["data"].(map[string]any)
	eff, _ := data["resolutionPolicy"].(map[string]any)
	if exempt, _ := eff["exempt"].(bool); !exempt {
		t.Fatalf("detail must state the exemption: %v", eff["exempt"])
	}
}

// The stored global row exports through the settings plane's global
// document (the settings-table row rides the existing export).
func TestResolutionPolicyRidesGlobalExport(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	if code, _ := e.put(t, "/api/v1/admin/triage/resolution-policy",
		map[string]any{"mode": "quietWindow", "withinDays": 9}); code != 200 {
		t.Fatalf("global put: %d", code)
	}
	code, body := e.get(t, "/api/v1/settings", nil)
	if code != 200 {
		t.Fatalf("settings list: %d", code)
	}
	items, _ := body["data"].([]any)
	found := false
	for _, it := range items {
		if m, _ := it.(map[string]any); m != nil && m["name"] == "triage.resolution" {
			found = true
			raw, _ := json.Marshal(m["value"])
			if !contains(string(raw), "quietWindow") {
				t.Fatalf("stored row value: %s", raw)
			}
		}
	}
	if !found {
		t.Fatal("the policy row must ride the settings plane")
	}
}
