package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/server"
)

// TestSavedFilterScopeGroupWritesIT: the scope group's write promise over
// the wire (openspec fix-filter-group-membership-persist, auth-tenancy
// "Saved-filter scoping and per-viewer favorites"; P8). The Settings
// editor's own road by a developer on their own filter (the refusal's
// status, code and guidance; the row untouched), the lawful wire beside
// it, the maintainer's create and update, the editor's create naming the
// project scope (the body's 400, never the role check's 403), and the
// group scope's two roads: in with an existing group, out again with the
// stored group cleared. ON THE TIP: the developer's road answered 403,
// the maintainer's 200 and 201 with the id dropped.
func TestSavedFilterScopeGroupWritesIT(t *testing.T) {
	t.Parallel()
	e, _, _, _, maint := itVisEnv(t)
	filtersPath := "/api/v1/projects/alpha/filters"
	const scopeGroupOnTheTip = "some-filter-group" // a filter group's id: never a scope group
	const expr = "lifecycle == finished"

	// A plain developer (no group, no standing predicate) and their own
	// personal filter: the editor's road.
	uid := apiCreateUser(t, e, "dev.plain", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	devTok := loginAs(t, e, "dev.plain", "password-one")
	status, _, body := e.call("POST", filtersPath, devTok,
		jsonBody(t, map[string]any{"name": "mine", "filter": expr}), nil)
	if status != http.StatusCreated {
		t.Fatalf("developer personal save: %d %v", status, body)
	}
	mineID, _ := body["data"].(map[string]any)["id"].(string)
	status, _, body = e.call("GET", filtersPath+"/"+mineID, devTok, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("read the developer's filter: %d %v", status, body)
	}
	rowBefore := fmt.Sprint(body["data"])

	// The editor's own wire on the developer's own filter: 400 with the
	// code and a guidance naming the group field, the row unmoved. On the
	// tip: 403 (a re-scoping the owner never attempted).
	status, _, body = e.call("PUT", filtersPath+"/"+mineID, devTok,
		jsonBody(t, map[string]any{"name": "mine", "filter": expr, "groupId": scopeGroupOnTheTip}), nil)
	if status != http.StatusBadRequest || body["error"] != "bad-filter-body" ||
		!strings.Contains(fmt.Sprint(body["guidance"]), "group") {
		t.Fatalf("the developer's road over the wire: %d %v", status, body)
	}
	status, _, body = e.call("GET", filtersPath+"/"+mineID, devTok, nil, nil)
	if status != http.StatusOK || fmt.Sprint(body["data"]) != rowBefore {
		t.Fatalf("a refused write moved the row: before %s, after %d %v", rowBefore, status, body)
	}

	// The lawful wire beside it: the group NAME is the owner's edit.
	status, _, body = e.call("PUT", filtersPath+"/"+mineID, devTok,
		jsonBody(t, map[string]any{"group": "Regression"}), nil)
	if status != http.StatusOK || fmt.Sprint(body["data"].(map[string]any)["group"]) != "Regression" {
		t.Fatalf("the group NAME over the wire: %d %v", status, body)
	}

	// The maintainer: a project filter naming a scope group is refused and
	// keeps its row; a create naming one is refused and writes no row.
	status, _, body = e.call("POST", filtersPath, maint.token,
		jsonBody(t, map[string]any{"name": "everyone", "filter": expr, "scope": "project"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("maintainer project save: %d %v", status, body)
	}
	sharedID, _ := body["data"].(map[string]any)["id"].(string)
	status, _, body = e.call("GET", filtersPath+"/"+sharedID, maint.token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("read the maintainer's filter: %d %v", status, body)
	}
	sharedBefore := fmt.Sprint(body["data"])
	status, _, body = e.call("PUT", filtersPath+"/"+sharedID, maint.token,
		jsonBody(t, map[string]any{"groupId": scopeGroupOnTheTip}), nil)
	if status != http.StatusBadRequest || body["error"] != "bad-filter-body" {
		t.Fatalf("a named scope group on a project filter: %d %v", status, body)
	}
	status, _, body = e.call("GET", filtersPath+"/"+sharedID, maint.token, nil, nil)
	if status != http.StatusOK || fmt.Sprint(body["data"]) != sharedBefore {
		t.Fatalf("a refused write moved the row: before %s, after %d %v", sharedBefore, status, body)
	}
	_, _, body = e.call("GET", filtersPath, maint.token, nil, nil)
	listed := func() int {
		n := 0
		if list, ok := body["data"].([]any); ok {
			for _, f := range list {
				if m, ok := f.(map[string]any); ok && m["name"] == "posted" {
					n++
				}
			}
		}
		return n
	}
	if listed() != 0 {
		t.Fatalf("a posted filter pre-exists the cell: %d", listed())
	}
	status, _, _ = e.call("POST", filtersPath, maint.token,
		jsonBody(t, map[string]any{"name": "posted", "filter": expr, "groupId": scopeGroupOnTheTip}), nil)
	if status != http.StatusBadRequest {
		t.Fatalf("a create naming a scope group without the group scope: %d", status)
	}
	// The editor's create naming the project scope: the body's 400, never the
	// role check's 403 (on the tip: 403).
	status, _, body = e.call("POST", filtersPath, devTok,
		jsonBody(t, map[string]any{"name": "posted", "filter": expr, "scope": "project", "groupId": scopeGroupOnTheTip}), nil)
	if status != http.StatusBadRequest || body["error"] != "bad-filter-body" {
		t.Fatalf("the developer's create naming the project scope over the wire: %d %v", status, body)
	}
	_, _, body = e.call("GET", filtersPath, maint.token, nil, nil)
	if listed() != 0 {
		t.Fatalf("a refused create wrote a row: %d", listed())
	}

	// The maintainer around the group scope: in with an existing group, and
	// out again (the stored group cleared).
	gCrew := apiCreateGroup(t, e, "crew-scope-group")
	status, _, body = e.call("PUT", filtersPath+"/"+sharedID, maint.token,
		jsonBody(t, map[string]any{"scope": "group", "groupId": gCrew}), nil)
	if status != http.StatusOK || fmt.Sprint(body["data"].(map[string]any)["groupId"]) != gCrew {
		t.Fatalf("entering the group scope with an existing group: %d %v", status, body)
	}
	status, _, body = e.call("PUT", filtersPath+"/"+sharedID, maint.token,
		jsonBody(t, map[string]any{"scope": "project"}), nil)
	if status != http.StatusOK || body["data"].(map[string]any)["groupId"] != nil {
		t.Fatalf("leaving the group scope clears the group: %d %v", status, body)
	}
}

// TestSavedFilterOpenAPIDeclaresTheScopeGroup: the public document declares
// the saved filter's scoping fields and the update's refusal (openspec
// fix-filter-group-membership-persist, P9). The golden test pins the
// committed artifact against the code; this pins the content a Z3 nobody
// touches would omit (the field the editor sent was never on the public
// document). No IT environment: the document renders in-process (the
// house's precedent: TestDetectionPolicyCandidatesOpenAPIDeclaresPlugins).
func TestSavedFilterOpenAPIDeclaresTheScopeGroup(t *testing.T) {
	t.Parallel()
	doc, err := server.OpenAPIv1()
	if err != nil {
		t.Fatalf("render openapi: %v", err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
		Paths map[string]map[string]struct {
			Description string `json:"description"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(doc, &spec); err != nil {
		t.Fatal(err)
	}
	declared := func(schema, key string) {
		t.Helper()
		sc, ok := spec.Components.Schemas[schema]
		if !ok {
			t.Errorf("%s is not declared", schema)
			return
		}
		raw, ok := sc.Properties[key]
		if !ok {
			t.Errorf("%s does not declare %s", schema, key)
			return
		}
		var prop struct {
			Type        string `json:"type"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &prop); err != nil || prop.Type != "string" || prop.Description == "" {
			t.Errorf("%s.%s is not a described string: %s", schema, key, string(raw))
		}
	}
	for _, key := range []string{"scope", "groupId"} {
		declared("FilterBody", key)
	}
	for _, key := range []string{"scope", "groupId", "owner"} {
		declared("SavedFilter", key)
	}
	put, ok := spec.Paths["/api/v1/projects/{project}/filters/{id}"]["put"]
	if !ok || !strings.Contains(put.Description, "groupId") || !strings.Contains(put.Description, "400") {
		t.Errorf("the PUT's description does not state the refusal: %q", put.Description)
	}
}
