// Grouping presets + property visibility over the wire (openspec
// fix-dashboards-grouping): the CRUD surface the picker gallery reads,
// and the picker-hiding write — hidden keys leave the suggest feed
// while queries on them still answer.
package server_test

import (
	"net/http"
	"net/url"
	"testing"
)

func TestGroupingPresetsHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	// empty list
	status, _, body := e.admin("GET", "/api/v1/projects/alpha/grouping-presets?context=dashboard", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 0 {
		t.Fatalf("empty list: %d %v", status, body)
	}

	// create a personal favorite
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/grouping-presets",
		jsonBody(t, map[string]any{"name": "by platform", "context": "dashboard", "groupBy": "label.platform", "favorite": true}))
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	id := body["data"].(map[string]any)["id"].(string)

	// a maintainer-published template
	status, _, _ = e.admin("POST", "/api/v1/projects/alpha/grouping-presets",
		jsonBody(t, map[string]any{"name": "by environment", "context": "testruns", "groupBy": "env", "scope": "project"}))
	if status != http.StatusCreated {
		t.Fatalf("template create: %d", status)
	}

	// list: both contexts
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/grouping-presets", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 2 {
		t.Fatalf("list both: %d %v", status, body)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/grouping-presets?context=dashboard", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Fatalf("list dashboard: %d %v", status, body)
	}

	// patch: unstar
	status, _, body = e.admin("PATCH", "/api/v1/projects/alpha/grouping-presets/"+id, jsonBody(t, map[string]any{"favorite": false}))
	if status != http.StatusOK || body["data"].(map[string]any)["favorite"] != false {
		t.Fatalf("patch: %d %v", status, body)
	}

	// validation: 4 keys refuse
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/grouping-presets",
		jsonBody(t, map[string]any{"name": "bad", "groupBy": "a,b,c,d"}))
	if status != http.StatusBadRequest {
		t.Fatalf("4 keys accepted: %d", status)
	}

	// delete
	status, _, _ = e.admin("DELETE", "/api/v1/projects/alpha/grouping-presets/"+id, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete: %d", status)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/grouping-presets", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Fatalf("after delete: %d %v", status, body)
	}
}

func TestPropertyKeyVisibilityHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	run := mstRun(t, e, "alpha", "pv#1")
	mstProp(t, e, run, "env.region", "eu")

	// the key is suggestable before hiding
	status, _, body := e.admin("GET", "/api/v1/query/suggest?project=alpha&q=env.", nil)
	if status != http.StatusOK {
		t.Fatalf("suggest before: %d %v", status, body)
	}
	saw := false
	for _, s := range body["data"].(map[string]any)["suggestions"].([]any) {
		if sm, ok := s.(map[string]any); ok && sm["value"] == "env.region" {
			saw = true
		}
	}
	if !saw {
		t.Fatalf("env.region not suggested before hiding: %v", body)
	}

	// hide it (the registry row upserts on demand)
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/property-keys/env.region/visibility", jsonBody(t, map[string]any{"hidden": true}))
	if status != http.StatusOK {
		t.Fatalf("hide: %d %v", status, body)
	}
	hidden := false
	for _, k := range body["data"].([]any) {
		if km, ok := k.(map[string]any); ok && km["key"] == "env.region" {
			hidden = km["hidden"] == true
		}
	}
	if !hidden {
		t.Fatalf("registry row not hidden: %v", body)
	}

	// gone from the suggest feed; a filter on it still answers
	status, _, body = e.admin("GET", "/api/v1/query/suggest?project=alpha&q=env.", nil)
	if status != http.StatusOK {
		t.Fatalf("suggest after: %d %v", status, body)
	}
	sugs, _ := body["data"].(map[string]any)["suggestions"].([]any) // nil when nothing matches
	for _, s := range sugs {
		if sm, ok := s.(map[string]any); ok && sm["value"] == "env.region" {
			t.Fatalf("env.region still suggested after hiding: %v", sm)
		}
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/testruns?filter="+url.QueryEscape("env.region==eu"), nil)
	if status != http.StatusOK || int(body["page"].(map[string]any)["total"].(float64)) != 1 {
		t.Fatalf("filter on hidden key: %d %v", status, body)
	}
}
