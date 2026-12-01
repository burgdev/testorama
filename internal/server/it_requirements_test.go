// Integration tests for the requirements & traceability API (openspec
// add-requirements-traceability, slice 1): extraction config surface,
// auto-provisioning from uploaded results (both label and link sources),
// coverage rollup + RSQL, manual/import links vs ingest-owned code links,
// matrix JSON + CSV, scan notes, SSE outbox events, and auth scopes.
package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// reqDo issues a JSON request with the given method and returns status +
// decoded body (nil body for 204s).
func reqDo(e *env, method, url string, body any) (int, map[string]any) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, map[string]any{"error": err.Error()}
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+url, rd)
	if err != nil {
		return 0, map[string]any{"error": err.Error()}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return e.doQuiet(req)
}

// reqGetRaw issues a GET returning status + raw text (CSV assertions).
func reqGetRaw(e *env, url string) (int, string) {
	resp, err := e.client.Get(e.ts.URL + url)
	if err != nil {
		return 0, err.Error()
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// reqUpload posts one allure2 result file to the project batch endpoint.
func reqUpload(t *testing.T, e *env, project, ref, name, historyID, status string,
	labels [][2]string, links []map[string]any) map[string]any {
	t.Helper()
	body := map[string]any{
		"uuid": "u-" + name + "-" + ref, "historyId": historyID,
		"name": name, "fullName": "suite." + name, "status": status,
		"stage": "finished", "start": 1700000000000, "stop": 1700000001000,
	}
	if labels != nil {
		ls := []map[string]string{}
		for _, l := range labels {
			ls = append(ls, map[string]string{"name": l[0], "value": l[1]})
		}
		body["labels"] = ls
	}
	if links != nil {
		body["links"] = links
	}
	raw, _ := json.Marshal(body)
	resp, ub := e.postMultipart(t, "/api/v1/projects/"+project+"/uploads",
		map[string][]byte{name + "-result.json": raw}, map[string]string{"X-Testrun-Ref": ref})
	code := resp.StatusCode
	if code != 200 {
		t.Fatalf("upload %s/%s: %d %v", ref, name, code, ub)
	}
	return ub
}

func reqGet(t *testing.T, e *env, url string) (int, map[string]any) {
	t.Helper()
	return reqDo(e, http.MethodGet, url, nil)
}

func TestRequirementAPIEndToEnd(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)

	// Warm the project row (auto-create happens at ingest; the config
	// table's project FK needs it to exist first).
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)

	// Extraction config: whole-match pattern keys + url template with the
	// {g0} whole-match group var (the g1 path is covered in ingest tests).
	cfgBody := map[string]any{
		"label_name": "requirement", "link_type": "",
		"key_pattern": `REQ-\d+`, "url_template": "https://req.example.test/browse/{g0}",
	}
	code, body := reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config", cfgBody)
	if code != 200 {
		t.Fatalf("config set: %d %v", code, body)
	}

	// Invalid pattern → 400, never stored.
	code, body = reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config",
		map[string]any{"label_name": "requirement", "key_pattern": "("})
	if code != 400 {
		t.Fatalf("invalid pattern must 400, got %d %v", code, body)
	}

	// Unknown project: GET 404s like PUT (which 404s via the FK) —
	// defaults are a per-project surface, not an existence oracle.
	code, body = reqDo(e, http.MethodGet, "/api/v1/projects/ghost/requirements/config", nil)
	if code != 404 {
		t.Fatalf("config get on unknown project must 404, got %d %v", code, body)
	}

	// Upload results: REQ-42 covered by one passing case + one failing
	// case, plus one non-matching label value (ignored + recorded).
	reqUpload(t, e, "proj", "ci#1", "login", "case-login", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)
	reqUpload(t, e, "proj", "ci#1", "pay", "case-pay", "failed",
		[][2]string{{"requirement", "REQ-42"}, {"requirement", "garbage"}}, nil)

	// Manual requirement (active, untested).
	code, mbody := reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements",
		map[string]any{"key": "S009", "title": "Search", "status": "active"})
	if code != 201 {
		t.Fatalf("create requirement: %d %v", code, mbody)
	}

	// List: the auto stub + the manual one, coverage rollup on REQ-42 = 50%.
	code, lbody := reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements?order=key:asc", nil)
	if code != 200 {
		t.Fatalf("list: %d", code)
	}
	items := lbody["data"].([]any)
	if len(items) != 2 {
		t.Fatalf("want 2 requirements, got %v", lbody)
	}
	req42 := items[0].(map[string]any)
	if req42["key"] != "REQ-42" || req42["cases"].(float64) != 2 || req42["passed"].(float64) != 1 {
		t.Fatalf("REQ-42 rollup: %v", req42)
	}
	if req42["coveragePct"].(float64) != 50 {
		t.Fatalf("REQ-42 coverage: %v", req42["coveragePct"])
	}
	if req42["externalUrl"] != "https://req.example.test/browse/REQ-42" {
		t.Fatalf("url template on stub: %v", req42["externalUrl"])
	}

	// RSQL: untested active list, coverage filter.
	code, fbody := reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements?filter=status==active%3Buntested==true", nil)
	if code != 200 || len(fbody["data"].([]any)) != 1 {
		t.Fatalf("untested filter: %d %v", code, fbody)
	}
	code, fbody = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements?filter=coverage=lt=100", nil)
	if code != 200 || len(fbody["data"].([]any)) != 1 {
		t.Fatalf("coverage filter: %d %v", code, fbody)
	}

	// Scan notes: the ignored value is recorded.
	code, nbody := reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/scan-notes", nil)
	if code != 200 || len(nbody["data"].([]any)) != 1 {
		t.Fatalf("scan notes: %d %v", code, nbody)
	}
	if nbody["data"].([]any)[0].(map[string]any)["value"] != "garbage" {
		t.Fatalf("scan note value: %v", nbody)
	}

	// Detail by key: linked cases with verdicts + claim sources.
	code, dbody := reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/REQ-42", nil)
	if code != 200 {
		t.Fatalf("detail: %d", code)
	}
	cases := dbody["data"].(map[string]any)["cases"].([]any)
	if len(cases) != 2 {
		t.Fatalf("detail cases: %v", dbody)
	}
	statuses := map[string]int{}
	for _, c := range cases {
		cm := c.(map[string]any)
		statuses[cm["currentStatus"].(string)]++
		srcs := cm["sources"].([]any)
		if len(srcs) != 1 || srcs[0] != "code" {
			t.Fatalf("claim sources: %v", cm)
		}
	}
	if statuses["passed"] != 1 || statuses["failed"] != 1 {
		t.Fatalf("verdicts: %v", statuses)
	}

	// Manual edits to the stub survive re-ingest (enrichment never clobbers).
	code, _ = reqDo(e, http.MethodPatch, "/api/v1/projects/proj/requirements/REQ-42",
		map[string]any{"title": "Login requirement", "status": "active"})
	if code != 200 {
		t.Fatalf("patch stub: %d", code)
	}
	reqUpload(t, e, "proj", "ci#2", "login2", "case-login3", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)
	_, dbody = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/REQ-42", nil)
	got := dbody["data"].(map[string]any)
	if got["title"] != "Login requirement" || got["status"] != "active" {
		t.Fatalf("manual edits must survive re-provision: %v", got)
	}

	// Code link rows are API-readonly: DELETE with source=code is a 409.
	codeCase := ""
	for _, c := range dbody["data"].(map[string]any)["cases"].([]any) {
		codeCase = c.(map[string]any)["caseId"].(string)
	}
	code, body = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/REQ-42/links/"+codeCase+"?source=code", nil)
	if code != 409 {
		t.Fatalf("code link delete must 409, got %d %v", code, body)
	}

	// Manual link via API (case-login3 not yet linked to REQ-43 — create
	// REQ-43 stub first via upload, then link manually? REQ-43 has no
	// cases; link the passing case manually as a second claim).
	code, body = reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/REQ-42/links",
		map[string]any{"caseId": "c-nope", "source": "manual"})
	if code != 400 {
		t.Fatalf("unknown case must 400, got %d %v", code, body)
	}

	// Matrix: JSON + CSV.
	code, mbody = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/matrix", nil)
	if code != 200 {
		t.Fatalf("matrix: %d", code)
	}
	runs := mbody["data"].(map[string]any)["runs"].([]any)
	if len(runs) != 2 { // ci#1 and ci#2 both have linked-case results
		t.Fatalf("matrix runs: %v", mbody)
	}
	codeCSV, csvBody := reqGetRaw(e, "/api/v1/projects/proj/requirements/matrix?format=csv")
	if codeCSV != 200 {
		t.Fatalf("matrix csv: %d", codeCSV)
	}
	if !strings.Contains(csvBody, "REQ-42") || !strings.Contains(csvBody, "run:ci#1") {
		t.Fatalf("matrix csv content: %q", csvBody)
	}

	// Outbox events landed for the mutations (SSE rides the outbox).
	rows, err := e.dbh.Read.QueryContext(t.Context(),
		`SELECT event_type FROM event_outbox WHERE project_id = 'proj' AND event_type LIKE 'requirement.%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var evs []string
	for rows.Next() {
		var typ string
		_ = rows.Scan(&typ)
		evs = append(evs, typ)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("requirement events: %v", err)
	}
	joined := strings.Join(evs, ",")
	for _, want := range []string{"requirement.created", "requirement.linked", "requirement.updated"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("outbox must carry %s, got %v", want, evs)
		}
	}

	// Delete the manual requirement → 204, gone from the list.
	code, _ = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/S009", nil)
	if code != 204 {
		t.Fatalf("delete: %d", code)
	}
	_, lbody = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements", nil)
	if len(lbody["data"].([]any)) != 1 {
		t.Fatalf("after delete: %v", lbody)
	}
}

// TestRequirementDeleteResurrectGuard: the delete-resurrect guard end
// to end — a code-claimed requirement refuses DELETE (409, guidance
// attached); once the claim reconciles away (label dropped from the
// code) the delete sticks, and a further claim-free ingest must NOT
// resurrect the entity. A fresh claim re-provisions — by design.
func TestRequirementDeleteResurrectGuard(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// Default-empty (G4): a source must exist before anything extracts —
	// the compat config PUT provisions the project's 'requirement' source
	// (unknown project still the honest 404 — the warm upload creates it).
	code, body := reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config",
		map[string]any{"label_name": "requirement"})
	if code != 404 {
		t.Fatalf("config on unknown project must 404, got %d %v", code, body)
	}
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)
	code, body = reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config",
		map[string]any{"label_name": "requirement"})
	if code != 200 {
		t.Fatalf("config set: %d %v", code, body)
	}
	reqUpload(t, e, "proj", "ci#1", "login", "case-login", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)

	// Live code claim → 409, not a silent resurrect-later delete.
	code, body = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/REQ-42", nil)
	if code != 409 {
		t.Fatalf("delete with live code claim must 409, got %d %v", code, body)
	}
	if g, _ := body["guidance"].(string); g == "" {
		t.Fatalf("409 must carry guidance: %v", body)
	}

	// Drop the label from the code: the next run reconciles the claim
	// away, the delete sticks, and re-ingesting claim-free content does
	// not resurrect the entity.
	reqUpload(t, e, "proj", "ci#2", "login", "case-login", "passed", nil, nil)
	code, body = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/REQ-42", nil)
	if code != 204 {
		t.Fatalf("delete after the claim reconciled away must 204, got %d %v", code, body)
	}
	reqUpload(t, e, "proj", "ci#3", "login", "case-login", "passed", nil, nil)
	code, lbody := reqGet(t, e, "/api/v1/projects/proj/requirements")
	if code != 200 || len(lbody["data"].([]any)) != 0 {
		t.Fatalf("no resurrect after a claim-free delete: %d %v", code, lbody)
	}

	// A NEW code claim re-provisions the stub — that is provisioning,
	// not a resurrect.
	reqUpload(t, e, "proj", "ci#4", "login", "case-login", "passed",
		[][2]string{{"requirement", "REQ-42"}}, nil)
	code, lbody = reqGet(t, e, "/api/v1/projects/proj/requirements")
	if code != 200 || len(lbody["data"].([]any)) != 1 {
		t.Fatalf("a fresh claim must re-provision: %d %v", code, lbody)
	}
}

// link's name as key; the manual surface adds import-tier claims beside
// the code claim on the same case.
func TestRequirementLinkSourceAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	reqUpload(t, e, "proj", "ci#0", "warm", "case-warm", "passed", nil, nil)
	code, body := reqDo(e, http.MethodPut, "/api/v1/projects/proj/requirements/config",
		map[string]any{"link_type": "requirement"})
	if code != 200 {
		t.Fatalf("config set: %d %v", code, body)
	}
	reqUpload(t, e, "proj", "ci#1", "checkout", "case-checkout", "passed", nil,
		[]map[string]any{{"name": "REQ-7", "url": "https://tms/REQ-7", "type": "requirement"}})
	code, body = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements", nil)
	if code != 200 || len(body["data"].([]any)) != 1 {
		t.Fatalf("link source extraction: %d %v", code, body)
	}
	if body["data"].([]any)[0].(map[string]any)["key"] != "REQ-7" {
		t.Fatalf("key from link name: %v", body)
	}

	// Detail gives the linked case; an import-tier claim lands beside code.
	code, dbody := reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/REQ-7", nil)
	if code != 200 || len(dbody["data"].(map[string]any)["cases"].([]any)) != 1 {
		t.Fatalf("detail: %d %v", code, dbody)
	}
	caseID := dbody["data"].(map[string]any)["cases"].([]any)[0].(map[string]any)["caseId"].(string)
	code, lbody := reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/REQ-7/links",
		map[string]any{"caseId": caseID, "source": "import"})
	if code != 200 || len(lbody["data"].(map[string]any)["linked"].([]any)) != 1 {
		t.Fatalf("import link: %d %v", code, lbody)
	}

	// The pair now carries both claims; the import claim deletes freely.
	_, dbody = reqDo(e, http.MethodGet, "/api/v1/projects/proj/requirements/REQ-7", nil)
	srcs := dbody["data"].(map[string]any)["cases"].([]any)[0].(map[string]any)["sources"].([]any)
	if len(srcs) != 2 {
		t.Fatalf("claim sources on the pair: %v", srcs)
	}
	code, _ = reqDo(e, http.MethodDelete, "/api/v1/projects/proj/requirements/REQ-7/links/"+caseID+"?source=import", nil)
	if code != 204 {
		t.Fatalf("import unlink: %d", code)
	}

	// Source=code on the create surface is refused.
	code, ebody := reqDo(e, http.MethodPost, "/api/v1/projects/proj/requirements/REQ-7/links",
		map[string]any{"caseId": caseID, "source": "code"})
	if code != 400 {
		t.Fatalf("code-source create must 400, got %d %v", code, ebody)
	}
}
