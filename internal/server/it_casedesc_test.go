// Integration tests for the case-description HTTP routes (openspec
// fix-case-description-routes): the thin adapters over internal/query's
// casedesc surface. GET/PUT + reset semantics through the wire (the
// synced state, the manual-edit PIN holding against newer results, the
// reset re-sync), envelope shapes (the web card's contract), 404
// honesty (unknown case/project, and the D5 hidden-case no-leak on
// reads AND writes), body guards, and the case-collaboration scopes
// (testcases:read reads, comments:write writes).
package server_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// descUpload posts one allure2 result carrying a description through
// the REAL batch lane (the ingest sync is part of the contract: the
// case description column fills from the result), with a chosen stop
// time for the LAST rule. Returns the case id (found by name).
func descUpload(t *testing.T, e *env, project, ref, name, description string, stop int64) string {
	t.Helper()
	body := map[string]any{
		"uuid": "u-" + name + "-" + ref, "historyId": "hist-" + name,
		"name": name, "fullName": "suite." + name, "status": "passed",
		"stage": "finished", "start": stop - 1000, "stop": stop,
		"description": description,
	}
	raw, _ := json.Marshal(body)
	resp, ub := e.postMultipart(t, "/api/v1/projects/"+project+"/uploads",
		map[string][]byte{name + "-result.json": raw}, map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != 200 {
		t.Fatalf("upload %s/%s: %d %v", ref, name, resp.StatusCode, ub)
	}
	status, list := reqGet(t, e, "/api/v1/projects/"+project+"/testcases?limit=50")
	if status != 200 {
		t.Fatalf("list cases: %d", status)
	}
	rows, _ := list["data"].([]any)
	for _, r := range rows {
		if m, ok := r.(map[string]any); ok && m["name"] == name {
			id, _ := m["id"].(string)
			return id
		}
	}
	t.Fatalf("uploaded case %s not found", name)
	return ""
}

// TestCaseDescriptionRoutesIT: the card's wire contract end-to-end —
// the synced read, the manual edit's pin, the pin holding against a
// newer result, the reset re-sync, and the 404/400 honesty.
func TestCaseDescriptionRoutesIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProj(t, e.dbh, "acme")

	older, newer := int64(1700000000000), int64(1800000000000)
	caseID := descUpload(t, e, "acme", "ci-old", "Login test", "synced from the older result", older)
	base := "/api/v1/projects/acme/testcases/" + caseID

	// RED-FIRST target: GET answers the synced block (description,
	// pinned=false, sourceAt = the result time).
	status, body := reqGet(t, e, base+"/description")
	if status != 200 {
		t.Fatalf("get description: %d %v", status, body)
	}
	d, _ := body["data"].(map[string]any)
	if d["description"] != "synced from the older result" || d["pinned"] != false {
		t.Fatalf("synced shape: %v", d)
	}
	if d["caseId"] != caseID {
		t.Fatalf("caseId: %v", d)
	}
	if src, _ := d["sourceAt"].(float64); int64(src) != older {
		t.Fatalf("sourceAt = %v, want the result time %d", d["sourceAt"], older)
	}

	// The manual edit: PUT answers the revision (the card's toast reads
	// number/tag straight off data).
	status, body = reqDo(e, http.MethodPut, base+"/description",
		map[string]any{"description": "manual **take**"})
	if status != 200 {
		t.Fatalf("put description: %d %v", status, body)
	}
	rev, _ := body["data"].(map[string]any)
	if rev["kind"] != "description" || rev["number"] != float64(1) {
		t.Fatalf("revision shape: %v", rev)
	}
	if rev["author"] != "anonymous" || rev["id"] == "" {
		t.Fatalf("revision author/id: %v", rev)
	}

	// The read now shows the manual state: pinned, sourceAt cleared.
	status, body = reqGet(t, e, base+"/description")
	if status != 200 {
		t.Fatalf("re-get: %d", status)
	}
	d, _ = body["data"].(map[string]any)
	if d["description"] != "manual **take**" || d["pinned"] != true {
		t.Fatalf("pinned shape: %v", d)
	}
	if src, _ := d["sourceAt"].(float64); src != 0 {
		t.Fatalf("manual sourceAt = %v, want 0", d["sourceAt"])
	}
	if d["revisionCount"] != float64(1) {
		t.Fatalf("revisionCount: %v", d["revisionCount"])
	}

	// THE PIN: a strictly newer result with a different description
	// does NOT overwrite the manual edit (the sync skips pinned cases).
	descUpload(t, e, "acme", "ci-new", "Login test", "a later result's text", newer)
	status, body = reqGet(t, e, base+"/description")
	if status != 200 || body["data"].(map[string]any)["description"] != "manual **take**" {
		t.Fatalf("pin held: %d %v", status, body["data"])
	}

	// RESET: un-pins and re-syncs from the newest result (the wire read
	// answers the refreshed block).
	status, body = reqDo(e, http.MethodPost, base+"/description/reset", nil)
	if status != 200 {
		t.Fatalf("reset: %d %v", status, body)
	}
	d, _ = body["data"].(map[string]any)
	if d["description"] != "a later result's text" || d["pinned"] != false {
		t.Fatalf("reset shape: %v", d)
	}
	if src, _ := d["sourceAt"].(float64); int64(src) != newer {
		t.Fatalf("reset sourceAt = %v, want %d", d["sourceAt"], newer)
	}
	// The reset appended revision 2 (kind pin).
	status, body = reqGet(t, e, base+"/description")
	if body["data"].(map[string]any)["revisionCount"] != float64(2) {
		t.Fatalf("reset revision count: %v", body["data"])
	}

	// A second PUT after reset re-pins (the cycle is repeatable).
	status, _ = reqDo(e, http.MethodPut, base+"/description",
		map[string]any{"description": "pinned again"})
	if status != 200 {
		t.Fatalf("re-pin put: %d", status)
	}

	// 404 honesty: an unknown CASE answers the no-leak 404 on every
	// verb. (An unknown PROJECT on instance-scope principals currently
	// 500s on the SHARED caseVisible gate — orgArgs("") leaves the
	// gate's org_id placeholder unbound; a pre-existing latent bug on
	// every case-collab surface, flagged for a follow-up lane — the
	// query service is out of this lane's zone.)
	for _, probe := range []struct {
		method, path string
	}{
		{"GET", "/api/v1/projects/acme/testcases/nope/description"},
		{"PUT", "/api/v1/projects/acme/testcases/nope/description"},
		{"POST", "/api/v1/projects/acme/testcases/nope/description/reset"},
	} {
		status, body = reqDo(e, probe.method, probe.path,
			map[string]any{"description": "x"})
		if status != 404 {
			t.Fatalf("%s %s = %d %v, want 404", probe.method, probe.path, status, body)
		}
	}

	// Body guards: bad JSON 400s; past the 64 KiB cap 400s (the service
	// law — the route does not pre-truncate).
	req, err := http.NewRequest(http.MethodPut, e.ts.URL+base+"/description",
		strings.NewReader("{not json"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("bad json = %d, want 400", resp.StatusCode)
	}
	over := strings.Repeat("a", (64<<10)+1)
	status, body = reqDo(e, http.MethodPut, base+"/description",
		map[string]any{"description": over})
	if status != 400 {
		t.Fatalf("over-cap put = %d, want 400", status)
	}
	if code, _ := body["error"].(string); code != "bad-case-description" {
		t.Fatalf("over-cap code: %v", body["error"])
	}
}

// TestCaseDescriptionScopesHiddenIT: testcases:read reads (viewer via
// read:*), comments:write writes (developer+); and the D5 boundary —
// a hidden case's description surfaces are the same 404 as a missing
// case's, on reads AND writes (no existence oracle).
func TestCaseDescriptionScopesHiddenIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	itVisRun(t, e, "run-im910", "im910", "finished")
	itVisRun(t, e, "run-elara", "elara", "finished")
	visible, hidden := "case-run-im910", "case-run-elara"
	// A synced description on the visible case's existing result (itVisRun
	// already made the run/case/result rows — only the description rides
	// along here; the sync path itself is covered by the routes IT).
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT OR REPLACE INTO result_descriptions (result_rid, testrun_id, case_id, description, created_at)
		 SELECT rid, ?, ?, ?, ? FROM test_results WHERE id = ?`),
		"run-im910", visible, "the synced text", int64(1700000000000), "res-run-im910"); err != nil {
		t.Fatal(err)
	}

	// A viewer (read:* → testcases:read): the read answers, the writes
	// are scope-walled 403s.
	uid := apiCreateUser(t, e, "dev.descv", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	vtok := loginAs(t, e, "dev.descv", "password-one")
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testcases/"+visible+"/description",
		vtok, nil, nil); status != http.StatusOK {
		t.Fatalf("viewer read: %d", status)
	}
	if status, _, _ := e.call("PUT", "/api/v1/projects/alpha/testcases/"+visible+"/description",
		vtok, jsonBody(t, map[string]any{"description": "no"}), nil); status != http.StatusForbidden {
		t.Fatalf("viewer put = %d, want 403", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+visible+"/description/reset",
		vtok, nil, nil); status != http.StatusForbidden {
		t.Fatalf("viewer reset = %d, want 403", status)
	}

	// A developer (comments:write): the writes go through.
	did := apiCreateUser(t, e, "dev.descw", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+did+"/roles/alpha", "developer", "")
	dtok := loginAs(t, e, "dev.descw", "password-one")
	if status, _, body := e.call("PUT", "/api/v1/projects/alpha/testcases/"+visible+"/description",
		dtok, jsonBody(t, map[string]any{"description": "editor text"}), nil); status != http.StatusOK {
		t.Fatalf("developer put: %d %v", status, body)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+visible+"/description/reset",
		dtok, nil, nil); status != http.StatusOK {
		t.Fatalf("developer reset: %d", status)
	}

	// The D5 boundary: a bounded editor (comments:write, im910-only)
	// gets the SAME 404 on the hidden case as on a missing one — reads
	// and writes alike.
	g := apiCreateGroup(t, e, "desc-editors")
	apiSetRole(t, e, "/api/v1/admin/groups/"+g+"/roles/alpha", "developer", "label.platform == im910")
	bid := apiCreateUser(t, e, "dev.descb", "password-one", false)
	e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+bid, adminToken, nil, nil)
	btok := loginAs(t, e, "dev.descb", "password-one")
	for _, probe := range []struct {
		method, path string
		body         io.Reader
	}{
		{"GET", "/api/v1/projects/alpha/testcases/" + hidden + "/description", nil},
		{"PUT", "/api/v1/projects/alpha/testcases/" + hidden + "/description", jsonBody(t, map[string]any{"description": "x"})},
		{"POST", "/api/v1/projects/alpha/testcases/" + hidden + "/description/reset", nil},
		{"GET", "/api/v1/projects/alpha/testcases/" + visible + "/description", nil}, // sanity: visible answers
	} {
		status, _, _ := e.call(probe.method, probe.path, btok, probe.body, nil)
		want := http.StatusOK
		if probe.path != "/api/v1/projects/alpha/testcases/"+visible+"/description" || probe.method != "GET" {
			want = http.StatusNotFound
		}
		if status != want {
			t.Fatalf("%s %s = %d, want %d", probe.method, probe.path, status, want)
		}
	}
}
