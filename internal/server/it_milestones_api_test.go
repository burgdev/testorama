// Milestones API integration tests (openspec add-analytics-foundations
// §1/§4a): the HTTP contract behind web/src/components/milestones/api.ts
// — CRUD round-trip with alias memory, merge semantics, assign/clear +
// re-derive, the 409/guard shapes the UI surfaces, the typed-dimension
// registry (scan + confirmed-never-reinferred overrides), the scope
// matrix (viewer write 403, org-admin content-blind 403), cross-org
// byte-identical 404s, and the run-detail milestone block.
package server_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// --- small helpers -------------------------------------------------------------

// mstCreate creates a milestone through the API and fails on anything
// but 201. Returns the new id.
func mstCreate(t *testing.T, e *authEnv, project, name string) string {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/projects/"+project+"/milestones",
		jsonBody(t, map[string]any{"name": name}))
	if status != http.StatusCreated {
		t.Fatalf("create milestone %q: %d %v", name, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	if id == "" {
		t.Fatalf("create milestone %q: no id in %v", name, body)
	}
	return id
}

// mstCreateKind creates with an explicit kind (milestone | iteration).
func mstCreateKind(t *testing.T, e *authEnv, project, name, kind string) string {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/projects/"+project+"/milestones",
		jsonBody(t, map[string]any{"name": name, "kind": kind}))
	if status != http.StatusCreated {
		t.Fatalf("create milestone %q kind %q: %d %v", name, kind, status, body)
	}
	id, _ := body["data"].(map[string]any)["id"].(string)
	return id
}

// mstPatchStatus transitions a milestone (used for released/archived).
func mstPatchStatus(t *testing.T, e *authEnv, project, id, status string) {
	t.Helper()
	if s, _, body := e.admin("PATCH", "/api/v1/projects/"+project+"/milestones/"+id,
		jsonBody(t, map[string]any{"status": status})); s != http.StatusOK {
		t.Fatalf("patch milestone %s -> %s: %d %v", id, status, s, body)
	}
}

// mstRun creates a live run through the API (external_ref lane).
func mstRun(t *testing.T, e *authEnv, project, ref string) string {
	t.Helper()
	status, _, body := e.admin("POST", "/api/v1/projects/"+project+"/testruns",
		strings.NewReader(`{"external_ref":"`+ref+`","title":"`+ref+`"}`))
	if status != http.StatusCreated {
		t.Fatalf("create run %s: %d %v", ref, status, body)
	}
	id, _ := body["id"].(string)
	if id == "" {
		t.Fatalf("create run %s: no id in %v", ref, body)
	}
	return id
}

// mstProp SQL-seeds one run property (the derivation engine's input).
func mstProp(t *testing.T, e *authEnv, run, key, value string) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`),
		run, key, value); err != nil {
		t.Fatal(err)
	}
}

// mstAssignRun assigns a run's milestone through the API.
func mstAssignRun(t *testing.T, e *authEnv, project, run, milestoneID string) int {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/projects/"+project+"/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": milestoneID}), nil)
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("assign run %s -> %s: %d %v", run, milestoneID, status, body)
	}
	return status
}

// mstDetailRun reads the run detail's milestone block (inside the
// {data: …} envelope).
func mstDetailRun(t *testing.T, e *authEnv, project, run string) map[string]any {
	t.Helper()
	status, _, body := e.admin("GET", "/api/v1/projects/"+project+"/testruns/"+run, nil)
	if status != http.StatusOK {
		t.Fatalf("run detail %s: %d %v", run, status, body)
	}
	data, _ := body["data"].(map[string]any)
	m, _ := data["milestone"].(map[string]any)
	return m
}

// mstSetSource SQL-rewrites the assignment pair (re-derive fixtures: a
// source-derived row that the current rules would move).
func mstSetSource(t *testing.T, e *authEnv, run, milestoneID string) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE testruns SET milestone_id = ?, milestone_source = 'source' WHERE id = ?`),
		milestoneID, run); err != nil {
		t.Fatal(err)
	}
}

// mstSeedCensus SQL-seeds one census row + its case row on a milestone
// (the leak canary: if a foreign project's census were served, this
// full name and run id are the observable content — names, statuses,
// run ids are the leak surface). The engine fill is the production
// writer; the probes only need the row to exist.
func mstSeedCensus(t *testing.T, e *authEnv, milestone, project, caseName, runID string) {
	t.Helper()
	ctx := context.Background()
	caseID := "case_" + strings.ReplaceAll(caseName, ".", "_")
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, 1)`), caseID, project, "sk_"+caseID, caseName, caseName); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO milestone_cases (milestone_id, org_id, project_id, case_id, testrun_id, status, known, created_at, updated_at)
		VALUES (?, 'org_00000000000000000000000001', ?, ?, ?, 'failed', 0, 1, 1)`),
		milestone, project, caseID, runID); err != nil {
		t.Fatal(err)
	}
}

// --- CRUD round-trip + the guard shapes ------------------------------------------

func TestMilestonesCRUDHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	// create: 201, manual origin, defaults
	status, _, body := e.admin("POST", "/api/v1/projects/alpha/milestones",
		jsonBody(t, map[string]any{"name": "v1.0", "description": "first"}))
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	m1, _ := body["data"].(map[string]any)
	if m1["kind"] != "milestone" || m1["status"] != "open" || m1["origin"] != "manual" || m1["runCount"] != float64(0) {
		t.Fatalf("create shape: %v", m1)
	}
	id1, _ := m1["id"].(string)

	// duplicate name: the honest refusal (400 — the service's shape)
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones",
		jsonBody(t, map[string]any{"name": "v1.0"}))
	if status != http.StatusBadRequest || body["error"] != "milestone-name-taken" {
		t.Fatalf("duplicate: %d %v", status, body)
	}
	// bad name: 400
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones",
		jsonBody(t, map[string]any{"name": "bad\x01con"}))
	if status != http.StatusBadRequest || body["error"] != "bad-milestone-name" {
		t.Fatalf("bad name: %d %v", status, body)
	}

	// get: entity + aliases
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones/"+id1, nil)
	if status != http.StatusOK {
		t.Fatalf("get: %d %v", status, body)
	}
	if body["data"].(map[string]any)["name"] != "v1.0" {
		t.Fatalf("get shape: %v", body)
	}
	if al, ok := body["aliases"].([]any); !ok || len(al) != 0 {
		t.Fatalf("get aliases: %v", body["aliases"])
	}

	// list + kind filter
	iter := mstCreateKind(t, e, "alpha", "sprint-1", "iteration")
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones?kind=iteration", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 1 ||
		body["data"].([]any)[0].(map[string]any)["id"] != iter {
		t.Fatalf("list kind=iteration: %d %v", status, body)
	}
	// bad kind/status filters: 400
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones?kind=nope", nil)
	if status != http.StatusBadRequest || body["error"] != "bad-milestone-kind" {
		t.Fatalf("list bad kind: %d %v", status, body)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones?status=nope", nil)
	if status != http.StatusBadRequest || body["error"] != "bad-milestone-status" {
		t.Fatalf("list bad status: %d %v", status, body)
	}

	// rename: the old name keeps resolving as an alias
	status, _, body = e.admin("PATCH", "/api/v1/projects/alpha/milestones/"+id1,
		jsonBody(t, map[string]any{"name": "v2.0"}))
	if status != http.StatusOK || body["data"].(map[string]any)["name"] != "v2.0" {
		t.Fatalf("rename: %d %v", status, body)
	}
	_, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones/"+id1, nil)
	if al, _ := body["aliases"].([]any); len(al) != 1 || al[0] != "v1.0" {
		t.Fatalf("rename alias: %v", body["aliases"])
	}
	// the old name cannot fork a new entity: alias-conflict 409
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones",
		jsonBody(t, map[string]any{"name": "v1.0"}))
	if status != http.StatusConflict || body["error"] != "alias-conflict" {
		t.Fatalf("alias fork: %d %v", status, body)
	}
	// rename onto another entity's name: 400 (name-taken)
	status, _, body = e.admin("PATCH", "/api/v1/projects/alpha/milestones/"+id1,
		jsonBody(t, map[string]any{"name": "sprint-1"}))
	if status != http.StatusBadRequest || body["error"] != "milestone-name-taken" {
		t.Fatalf("rename collision: %d %v", status, body)
	}

	// release stamps released_at
	status, _, body = e.admin("PATCH", "/api/v1/projects/alpha/milestones/"+id1,
		jsonBody(t, map[string]any{"status": "released"}))
	if status != http.StatusOK {
		t.Fatalf("release: %d %v", status, body)
	}
	if ra, _ := body["data"].(map[string]any)["releasedAt"].(float64); ra <= 0 {
		t.Fatalf("releasedAt not stamped: %v", body["data"])
	}

	// archived excluded unless includeArchived=1
	mstPatchStatus(t, e, "alpha", id1, "archived")
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 1 { // only the iteration
		t.Fatalf("list excludes archived: %v", body)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones?includeArchived=1", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 2 {
		t.Fatalf("includeArchived: %v", body)
	}

	// delete guard: assigned runs refuse; clear then delete. id1 is
	// archived (takes no new assignments) — unarchive first (the manual
	// unrelease path), then assign.
	mstPatchStatus(t, e, "alpha", id1, "open")
	run := mstRun(t, e, "alpha", "crud#1")
	mstAssignRun(t, e, "alpha", run, id1)
	status, _, body = e.admin("DELETE", "/api/v1/projects/alpha/milestones/"+id1, nil)
	if status != http.StatusConflict || body["error"] != "milestone-assigned" {
		t.Fatalf("delete guard: %d %v", status, body)
	}
	mstAssignRun(t, e, "alpha", run, "") // clear (re-derives: no rule match)
	status, _, _ = e.admin("DELETE", "/api/v1/projects/alpha/milestones/"+id1, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete after clear: %d", status)
	}
	status, _, _ = e.admin("GET", "/api/v1/projects/alpha/milestones/"+id1, nil)
	if status != http.StatusNotFound {
		t.Fatalf("get after delete: %d", status)
	}

	// honest 404s: unknown entity + unknown project
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones/mst_nope", nil)
	if status != http.StatusNotFound || body["error"] != "milestone-not-found" {
		t.Fatalf("unknown milestone: %d %v", status, body)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/nope/milestones", nil)
	if status != http.StatusNotFound || body["error"] != "project-not-found" {
		t.Fatalf("unknown project: %d %v", status, body)
	}
}

// --- merge semantics -------------------------------------------------------------

func TestMilestonesMergeHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	a := mstCreate(t, e, "alpha", "merge-src")
	b := mstCreate(t, e, "alpha", "merge-dst")
	run := mstRun(t, e, "alpha", "merge#1")
	mstAssignRun(t, e, "alpha", run, a)

	// self-merge refuses
	status, _, body := e.admin("POST", "/api/v1/projects/alpha/milestones/"+a+"/merge",
		jsonBody(t, map[string]any{"into": a}))
	if status != http.StatusBadRequest || body["error"] != "self-merge" {
		t.Fatalf("self merge: %d %v", status, body)
	}
	// archived target refuses
	arch := mstCreate(t, e, "alpha", "merge-arch")
	mstPatchStatus(t, e, "alpha", arch, "archived")
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/"+a+"/merge",
		jsonBody(t, map[string]any{"into": arch}))
	if status != http.StatusBadRequest || body["error"] != "target-archived" {
		t.Fatalf("archived target: %d %v", status, body)
	}
	// missing target: 404
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/"+a+"/merge",
		jsonBody(t, map[string]any{"into": "mst_missing"}))
	if status != http.StatusNotFound || body["error"] != "milestone-not-found" {
		t.Fatalf("missing target: %d %v", status, body)
	}

	// the real merge: runs repoint, the name becomes an alias of the target
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/"+a+"/merge",
		jsonBody(t, map[string]any{"into": b}))
	if status != http.StatusOK || body["data"].(map[string]any)["id"] != b {
		t.Fatalf("merge: %d %v", status, body)
	}
	status, _, _ = e.admin("GET", "/api/v1/projects/alpha/milestones/"+a, nil)
	if status != http.StatusNotFound {
		t.Fatalf("merged source still served: %d", status)
	}
	_, _, body = e.admin("GET", "/api/v1/projects/alpha/milestones/"+b, nil)
	aliases := map[string]bool{}
	for _, al := range body["aliases"].([]any) {
		aliases[al.(string)] = true
	}
	if !aliases["merge-src"] {
		t.Fatalf("merge alias missing: %v", body["aliases"])
	}
	if body["data"].(map[string]any)["runCount"] != float64(1) {
		t.Fatalf("merge runCount: %v", body["data"])
	}
	// the run's detail follows the merge target (assignment source kept)
	if m := mstDetailRun(t, e, "alpha", run); m["id"] != b {
		t.Fatalf("run not repointed: %v", m)
	}
}

// --- assignment + the run-detail block ---------------------------------------------

func TestRunMilestoneAssignHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta")

	m := mstCreate(t, e, "alpha", "assign-me")
	iter := mstCreateKind(t, e, "alpha", "iter-1", "iteration")
	arch := mstCreate(t, e, "alpha", "assign-arch")
	mstPatchStatus(t, e, "alpha", arch, "archived")
	foreign := mstCreate(t, e, "beta", "foreign-m")
	run := mstRun(t, e, "alpha", "assign#1")

	// an unassigned run serves the EXPLICIT null (not an absent key): the
	// combobox reads null as Unassigned, absent as server-does-not-report
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/alpha/testruns/"+run, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(raw), `"milestone":null`) {
		t.Fatalf("unassigned detail must carry milestone:null, got %s", truncateStr(string(raw), 300))
	}

	// assign: 204, manual source, name resolved
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": m}), nil); status != http.StatusNoContent {
		t.Fatalf("assign: %d %v", status, body)
	}
	if blk := mstDetailRun(t, e, "alpha", run); blk["id"] != m || blk["name"] != "assign-me" || blk["source"] != "manual" {
		t.Fatalf("assigned detail block: %v", blk)
	}

	// guard matrix: iteration 400, archived 409, foreign milestone 404
	// (indistinguishable from an unknown id — no existence oracle)
	status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": iter}), nil)
	if status != http.StatusBadRequest || body["error"] != "milestone-not-assignable" {
		t.Fatalf("iteration assign: %d %v", status, body)
	}
	status, _, body = e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": arch}), nil)
	if status != http.StatusConflict || body["error"] != "milestone-archived" {
		t.Fatalf("archived assign: %d %v", status, body)
	}
	// same-org cross-project id: the 404 carries NO signal that the
	// entity exists (the refusal is byte-shape-identical to the unknown
	// id below, modulo the id itself)
	fs, fb := e.rawCall(t, http.MethodPost, "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, `{"milestoneId":"`+foreign+`"}`)
	if fs != http.StatusNotFound || !strings.Contains(string(fb), "milestone-not-found") {
		t.Fatalf("cross-project assign: %d %s", fs, fb)
	}
	// missing run / milestone: 404s
	status, _, body = e.call("POST", "/api/v1/projects/alpha/testruns/run_missing/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": m}), nil)
	if status != http.StatusNotFound || body["error"] != "testrun-not-found" {
		t.Fatalf("missing run: %d %v", status, body)
	}
	us, ub := e.rawCall(t, http.MethodPost, "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, `{"milestoneId":"mst_missing"}`)
	if us != fs {
		t.Fatalf("foreign vs unknown milestone refusal status drift: %d vs %d", fs, us)
	}
	if strings.ReplaceAll(string(fb), foreign, "X") != strings.ReplaceAll(string(ub), "mst_missing", "X") {
		t.Fatalf("foreign vs unknown milestone refusal shape drift:\n%s\n%s", fb, ub)
	}

	// clear + re-derive: the run carries milestone=<name> — the default
	// source rule derives it back with source='source' (the Opus law)
	mstProp(t, e, run, "milestone", "assign-me")
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": ""}), nil); status != http.StatusNoContent {
		t.Fatalf("clear: %d %v", status, body)
	}
	if blk := mstDetailRun(t, e, "alpha", run); blk["id"] != m || blk["source"] != "source" {
		t.Fatalf("clear+re-derive block: %v", blk)
	}
}

// --- the census boundary: cross-project / cross-org leak probes -------------------

// TestMilestoneCasesBoundaryHTTP pins the review's leak bar on the case
// census: GET /projects/B/milestones/{A's id}/cases must NEVER serve
// A's census rows (case names, statuses, run ids). The same-org
// cross-project probe is the sharper one — the project EXISTS in the
// org, so the org gate passes and only the milestone-ownership guard
// stands in the way; the cross-org-with-own-project probe lives in
// TestMilestonesCrossOrgHTTP (its earlier legs only exercised the org
// gate on the VICTIM's own path — exactly the gap the review named).
func TestMilestoneCasesBoundaryHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	seedProj(t, e.dbh, "beta") // SAME org, another project
	victim := mstCreate(t, e, "alpha", "census-victim")
	mstSeedCensus(t, e, victim, "alpha", "leak.canary.case", "run_leak_1")

	// control: the OWNING project reads its census (the fixture is live)
	status, _, body := e.admin("GET", "/api/v1/projects/alpha/milestones/"+victim+"/cases", nil)
	if status != http.StatusOK {
		t.Fatalf("owning census: %d %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("owning census rows: %v", body["data"])
	}
	row, _ := rows[0].(map[string]any)
	if row["fullName"] != "leak.canary.case" || row["testrunId"] != "run_leak_1" || row["status"] != "failed" {
		t.Fatalf("canary row shape: %v", row)
	}

	// same-org cross-project: the family 404, never alpha's rows, and
	// byte-shape-identical to the unknown-id refusal (modulo the id —
	// the refusal must not confirm the entity exists in another project)
	fs, fb := e.rawCall(t, http.MethodGet, "/api/v1/projects/beta/milestones/"+victim+"/cases", adminToken, "")
	if fs != http.StatusNotFound || !strings.Contains(string(fb), "milestone-not-found") {
		t.Fatalf("cross-project census: %d %s", fs, fb)
	}
	if strings.Contains(string(fb), "leak.canary.case") || strings.Contains(string(fb), "run_leak_1") {
		t.Fatalf("cross-project census leaked alpha rows: %s", truncateStr(string(fb), 200))
	}
	us, ub := e.rawCall(t, http.MethodGet, "/api/v1/projects/beta/milestones/mst_missing/cases", adminToken, "")
	if us != fs || strings.ReplaceAll(string(fb), victim, "X") != strings.ReplaceAll(string(ub), "mst_missing", "X") {
		t.Fatalf("cross-project vs unknown census refusal drift: (%d,%s) vs (%d,%s)", fs, fb, us, ub)
	}
}

// --- assign/clear bump the run-detail ETag (the staleness probe) --------------------

// TestRunMilestoneAssignETagHTTP pins the review's staleness bar: the
// detail's conditional GET is keyed on MAX(event_outbox.id) for the
// RUN, so the assign/clear events must carry the run — otherwise
// If-None-Match keeps answering 304 with the STALE milestone block
// after a combobox assign.
func TestRunMilestoneAssignETagHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	m := mstCreate(t, e, "alpha", "etag-me")
	run := mstRun(t, e, "alpha", "etag#1")

	// detailGET answers the status, the served ETag, and the milestone
	// block for one (optionally conditional) detail GET.
	detailGET := func(ifNoneMatch string) (int, string, map[string]any) {
		t.Helper()
		hdr := map[string]string{}
		if ifNoneMatch != "" {
			hdr["If-None-Match"] = ifNoneMatch
		}
		st, h, body := e.call(http.MethodGet, "/api/v1/projects/alpha/testruns/"+run, adminToken, nil, hdr)
		data, _ := body["data"].(map[string]any)
		blk, _ := data["milestone"].(map[string]any)
		return st, h.Get("ETag"), blk
	}

	// baseline: 200 + ETag + unassigned null; revalidating the fresh
	// ETag answers 304 (the contract the mutations must not break)
	st, etag, blk := detailGET("")
	if st != http.StatusOK || etag == "" || blk != nil {
		t.Fatalf("baseline detail: %d %q %v", st, etag, blk)
	}
	if st, _, _ = detailGET(etag); st != http.StatusNotModified {
		t.Fatalf("fresh etag must revalidate 304: %d", st)
	}

	// Event ids carry a 48-bit millisecond prefix, so MAX(id) — the
	// etag — is deterministic only ACROSS milliseconds. Park past the
	// baseline event's millisecond so the assign event strictly sorts
	// above it; same before the clear.
	time.Sleep(6 * time.Millisecond)

	// assign: the event carries the run → the etag bumps → the OLD
	// If-None-Match must answer 200 with the FRESH block (a 304 here is
	// the stale-milestone-block bug)
	mstAssignRun(t, e, "alpha", run, m)
	st, etag2, blk := detailGET(etag)
	if st != http.StatusOK {
		t.Fatalf("assign must invalidate the conditional GET (got %d — stale 304)", st)
	}
	if blk["id"] != m || blk["source"] != "manual" {
		t.Fatalf("assigned block after revalidation: %v", blk)
	}
	if etag2 == "" || etag2 == etag {
		t.Fatalf("assign must bump the etag: %q -> %q", etag, etag2)
	}
	if st, _, _ = detailGET(etag2); st != http.StatusNotModified {
		t.Fatalf("post-assign etag must revalidate 304: %d", st)
	}

	time.Sleep(6 * time.Millisecond)

	// clear: likewise — 200 (not 304) + the null block (no rule matches,
	// re-derive leaves the run unassigned)
	if status, _, body := e.call(http.MethodPost, "/api/v1/projects/alpha/testruns/"+run+"/milestone",
		adminToken, jsonBody(t, map[string]any{"milestoneId": ""}), nil); status != http.StatusNoContent {
		t.Fatalf("clear: %d %v", status, body)
	}
	st, _, blk = detailGET(etag2)
	if st != http.StatusOK {
		t.Fatalf("clear must invalidate the conditional GET (got %d — stale 304)", st)
	}
	if blk != nil {
		t.Fatalf("cleared block must be null: %v", blk)
	}
}

// --- Re-derive: preview / apply / manual-never-touched ------------------------------

func TestMilestonesReDeriveHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	one := mstCreate(t, e, "alpha", "rd-one")
	two := mstCreate(t, e, "alpha", "rd-two")

	// rA derives cleanly from its property; rB is source-derived onto the
	// WRONG entity (a stale rule outcome the apply must move); rC is a
	// manual assignment (never touched).
	rA := mstRun(t, e, "alpha", "rd#1")
	mstProp(t, e, rA, "milestone", "rd-one")
	rB := mstRun(t, e, "alpha", "rd#2")
	mstProp(t, e, rB, "milestone", "rd-two")
	mstSetSource(t, e, rB, one)
	rC := mstRun(t, e, "alpha", "rd#3")
	mstAssignRun(t, e, "alpha", rC, one)

	// preview: dry-run — the walk covers SOURCE-derived rows only (the
	// service law: manual rows never walked; never-derived rows derive
	// at ingest, not here) — so rB is the one walkable row, rA (no
	// assignment yet) is outside the walk, rC is manual.
	status, _, body := e.admin("POST", "/api/v1/projects/alpha/milestones/re-derive/preview", nil)
	if status != http.StatusOK {
		t.Fatalf("preview: %d %v", status, body)
	}
	pv, _ := body["data"].(map[string]any)
	if pv["wouldMove"] != float64(1) || pv["wouldUnassign"] != float64(0) {
		t.Fatalf("preview counts: %v", pv)
	}
	if pv["examined"].(float64) < 1 {
		t.Fatalf("preview examined: %v", pv)
	}
	if blk := mstDetailRun(t, e, "alpha", rB); blk["id"] != one {
		t.Fatalf("preview must not write: %v", blk)
	}

	// apply: rB moves to its derived target; rC stays manual on `one`
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/re-derive",
		jsonBody(t, map[string]any{"limit": 100}))
	if status != http.StatusOK {
		t.Fatalf("apply: %d %v", status, body)
	}
	ap, _ := body["data"].(map[string]any)
	if ap["wouldMove"] != float64(1) { // rB (the only source-derived row)
		t.Fatalf("apply moves: %v", ap)
	}
	if ap["milestonesFilled"].(float64) < 1 {
		t.Fatalf("apply milestonesFilled: %v", ap)
	}
	if blk := mstDetailRun(t, e, "alpha", rB); blk["id"] != two || blk["source"] != "source" {
		t.Fatalf("apply rB: %v", blk)
	}
	if blk := mstDetailRun(t, e, "alpha", rC); blk["id"] != one || blk["source"] != "manual" {
		t.Fatalf("apply must not touch manual rows: %v", blk)
	}

	// idempotent: a second preview reports nothing to do
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/milestones/re-derive/preview", nil)
	if status != http.StatusOK {
		t.Fatalf("preview 2: %d %v", status, body)
	}
	if pv2, _ := body["data"].(map[string]any); pv2["wouldMove"] != float64(0) {
		t.Fatalf("preview after apply: %v", pv2)
	}

	// an empty CHUNKED body (no Content-Length header → ContentLength
	// -1) decodes to io.EOF: the default budget, not a 400 (the review's
	// chunked-body probe — the anonymous-reader wrapper defeats Go's
	// known-body types so the client sends chunked)
	creq, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/alpha/milestones/re-derive",
		struct{ io.Reader }{strings.NewReader("")})
	creq.Header.Set("Authorization", "Bearer "+adminToken)
	cresp, err := e.client.Do(creq)
	if err != nil {
		t.Fatal(err)
	}
	defer cresp.Body.Close()
	raw, _ := io.ReadAll(cresp.Body)
	if cresp.StatusCode != http.StatusOK {
		t.Fatalf("empty chunked re-derive: %d %s", cresp.StatusCode, truncateStr(string(raw), 200))
	}

	// unknown project: 404
	status, _, _ = e.admin("POST", "/api/v1/projects/nope/milestones/re-derive/preview", nil)
	if status != http.StatusNotFound {
		t.Fatalf("preview unknown project: %d", status)
	}
}

// --- the typed-dimension registry ---------------------------------------------------

func TestPropertyKeysHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	for i, v := range []struct{ ref, key, val string }{
		{"pk#1", "version", "1.2.3"},
		{"pk#2", "build", "147"},
		{"pk#3", "gitsha", "abc1234"},
	} {
		run := mstRun(t, e, "alpha", v.ref)
		mstProp(t, e, run, v.key, v.val)
		_ = i
	}

	// empty registry before any scan
	status, _, body := e.admin("GET", "/api/v1/projects/alpha/property-keys", nil)
	if status != http.StatusOK || len(body["data"].([]any)) != 0 {
		t.Fatalf("empty registry: %d %v", status, body)
	}

	// the scan: inferred types with confidence samples
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/property-keys/scan", nil)
	if status != http.StatusOK {
		t.Fatalf("scan: %d %v", status, body)
	}
	samples := map[string]string{}
	for _, s := range body["data"].([]any) {
		sm := s.(map[string]any)
		samples[sm["key"].(string)] = sm["inferred"].(string)
	}
	if samples["build"] != "int" || samples["version"] != "semver" || samples["gitsha"] != "commit" {
		t.Fatalf("scan samples: %v", samples)
	}
	_, _, body = e.admin("GET", "/api/v1/projects/alpha/property-keys", nil)
	rows := map[string]map[string]any{}
	for _, r := range body["data"].([]any) {
		rm := r.(map[string]any)
		rows[rm["key"].(string)] = rm
	}
	if rows["build"]["status"] != "inferred" || rows["build"]["type"] != "int" {
		t.Fatalf("registry after scan: %v", rows["build"])
	}

	// the settings override: semver confirm registers the preset's
	// derived fields (version.major/minor/patch as int)
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/property-keys/version/type",
		jsonBody(t, map[string]any{"type": "semver"}))
	if status != http.StatusOK {
		t.Fatalf("set type: %d %v", status, body)
	}
	rows = map[string]map[string]any{}
	for _, r := range body["data"].([]any) {
		rm := r.(map[string]any)
		rows[rm["key"].(string)] = rm
	}
	if rows["version"]["status"] != "confirmed" || rows["version"]["regex"] == "" {
		t.Fatalf("confirmed version: %v", rows["version"])
	}
	if rows["version.major"]["parentKey"] != "version" || rows["version.major"]["type"] != "int" {
		t.Fatalf("derived major: %v", rows["version.major"])
	}

	// bad type / bad regex: honest 400s
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/property-keys/version/type",
		jsonBody(t, map[string]any{"type": "wat"}))
	if status != http.StatusBadRequest || body["error"] != "bad-prop-type" {
		t.Fatalf("bad type: %d %v", status, body)
	}
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/property-keys/version/type",
		jsonBody(t, map[string]any{"type": "text", "regex": "(?P<1bad>x"}))
	if status != http.StatusBadRequest || body["error"] != "bad-derived-regex" {
		t.Fatalf("bad regex: %d %v", status, body)
	}

	// confirmed-never-reinferred: build's values are all ints, but the
	// operator confirmed text — the scan must not revise it
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/property-keys/build/type",
		jsonBody(t, map[string]any{"type": "text"}))
	if status != http.StatusOK {
		t.Fatalf("confirm build type: %d %v", status, body)
	}
	status, _, body = e.admin("POST", "/api/v1/projects/alpha/property-keys/scan", nil)
	if status != http.StatusOK {
		t.Fatalf("scan 2: %d %v", status, body)
	}
	status, _, body = e.admin("GET", "/api/v1/projects/alpha/property-keys", nil)
	if status != http.StatusOK {
		t.Fatalf("registry after confirm: %d %v", status, body)
	}
	for _, r := range body["data"].([]any) {
		rm := r.(map[string]any)
		if rm["key"] == "build" && (rm["type"] != "text" || rm["status"] != "confirmed") {
			t.Fatalf("scan revised a confirmed row: %v", rm)
		}
	}

	// the label-side override (the shared type system's other half)
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/settings/label-kinds/owner/type",
		jsonBody(t, map[string]any{"type": "int"}))
	if status != http.StatusNoContent {
		t.Fatalf("label kind type: %d %v", status, body)
	}
	_, _, body = e.admin("GET", "/api/v1/projects/alpha/settings/label-kinds", nil)
	found := false
	for _, r := range body["data"].([]any) {
		rm := r.(map[string]any)
		if rm["kind"] == "owner" {
			found = true
			if rm["type"] != "int" {
				t.Fatalf("label kind type not persisted: %v", rm)
			}
		}
	}
	if !found {
		t.Fatalf("label kind owner missing from registry")
	}
	status, _, body = e.admin("PUT", "/api/v1/projects/alpha/settings/label-kinds/owner/type",
		jsonBody(t, map[string]any{"type": "wat"}))
	if status != http.StatusBadRequest || body["error"] != "bad-prop-type" {
		t.Fatalf("label kind bad type: %d %v", status, body)
	}
}

// --- the scope matrix ---------------------------------------------------------------

func TestMilestonesScopeMatrixHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")

	uid := apiCreateUser(t, e, "mst.dev", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	dev := loginAs(t, e, "mst.dev", "password-one")
	uid = apiCreateUser(t, e, "mst.mnt", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "maintainer", "")
	mnt := loginAs(t, e, "mst.mnt", "password-one")
	uid = apiCreateUser(t, e, "mst.view", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	view := loginAs(t, e, "mst.view", "password-one")
	// the content-blind org admin (governance-only by construction)
	uid = apiCreateUser(t, e, "mst.orgadmin", "password-one", false)
	if status, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/org-role", adminToken,
		jsonBody(t, map[string]any{"role": "admin"}), nil); status != http.StatusOK {
		t.Fatalf("org role: %d %v", status, body)
	}
	orgadm := loginAs(t, e, "mst.orgadmin", "password-one")

	run := mstRun(t, e, "alpha", "scope#1")
	mst := mstCreate(t, e, "alpha", "scope-m")

	// viewer: every read passes (read:*), every write 403s naming the scope
	for _, leg := range []struct {
		method, path string
		body         io.Reader
		want         int
	}{
		{"GET", "/api/v1/projects/alpha/milestones", nil, 200},
		{"GET", "/api/v1/projects/alpha/milestones/" + mst, nil, 200},
		{"GET", "/api/v1/projects/alpha/milestones/" + mst + "/cases", nil, 200},
		{"POST", "/api/v1/projects/alpha/milestones/re-derive/preview", nil, 200},
		{"GET", "/api/v1/projects/alpha/property-keys", nil, 200},
		{"POST", "/api/v1/projects/alpha/milestones", jsonBody(t, map[string]any{"name": "nope"}), 403},
		{"PATCH", "/api/v1/projects/alpha/milestones/" + mst, jsonBody(t, map[string]any{"name": "nope"}), 403},
		{"DELETE", "/api/v1/projects/alpha/milestones/" + mst, nil, 403},
		{"POST", "/api/v1/projects/alpha/milestones/" + mst + "/merge", jsonBody(t, map[string]any{"into": mst}), 403},
		{"POST", "/api/v1/projects/alpha/milestones/re-derive", nil, 403},
		{"POST", "/api/v1/projects/alpha/testruns/" + run + "/milestone", jsonBody(t, map[string]any{"milestoneId": mst}), 403},
		{"POST", "/api/v1/projects/alpha/property-keys/scan", nil, 403},
		{"PUT", "/api/v1/projects/alpha/property-keys/version/type", jsonBody(t, map[string]any{"type": "text"}), 403},
		{"PUT", "/api/v1/projects/alpha/settings/label-kinds/owner/type", jsonBody(t, map[string]any{"type": "int"}), 403},
	} {
		status, _, body := e.call(leg.method, leg.path, view, leg.body, nil)
		if status != leg.want {
			t.Errorf("viewer %s %s: %d want %d (%v)", leg.method, leg.path, status, leg.want, body)
		}
	}
	// the 403 names the missing scope (the denial contract)
	_, _, body := e.call("POST", "/api/v1/projects/alpha/milestones", view,
		jsonBody(t, map[string]any{"name": "nope"}), nil)
	if msg, _ := body["message"].(string); !strings.Contains(msg, "project-settings:write") {
		t.Fatalf("viewer write denial must name the scope: %v", body)
	}

	// developer: reads pass, the settings-plane writes still refuse
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/milestones", dev, nil, nil); status != http.StatusOK {
		t.Fatalf("developer read: %d", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/milestones", dev,
		jsonBody(t, map[string]any{"name": "nope"}), nil); status != http.StatusForbidden {
		t.Fatalf("developer create: %d", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone", dev,
		jsonBody(t, map[string]any{"milestoneId": mst}), nil); status != http.StatusForbidden {
		t.Fatalf("developer assign: %d", status)
	}

	// maintainer: the full write plane (the maintainer bundle carries it)
	if status, _, body := e.call("POST", "/api/v1/projects/alpha/milestones", mnt,
		jsonBody(t, map[string]any{"name": "mnt-made"}), nil); status != http.StatusCreated {
		t.Fatalf("maintainer create: %d %v", status, body)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/milestone", mnt,
		jsonBody(t, map[string]any{"milestoneId": mst}), nil); status != http.StatusNoContent {
		t.Fatalf("maintainer assign: %d", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/property-keys/scan", mnt, nil, nil); status != http.StatusOK {
		t.Fatalf("maintainer scan: %d", status)
	}
	if status, _, _ := e.call("PUT", "/api/v1/projects/alpha/property-keys/build/type", mnt,
		jsonBody(t, map[string]any{"type": "int"}), nil); status != http.StatusOK {
		t.Fatalf("maintainer type override: %d", status)
	}

	// org admin: content-blind — reads AND writes all refuse
	for _, leg := range []struct {
		method, path string
		body         io.Reader
	}{
		{"GET", "/api/v1/projects/alpha/milestones", nil},
		{"GET", "/api/v1/projects/alpha/property-keys", nil},
		{"POST", "/api/v1/projects/alpha/milestones/re-derive/preview", nil},
		{"POST", "/api/v1/projects/alpha/milestones", jsonBody(t, map[string]any{"name": "nope"})},
		{"POST", "/api/v1/projects/alpha/testruns/" + run + "/milestone", jsonBody(t, map[string]any{"milestoneId": mst})},
	} {
		if status, _, body := e.call(leg.method, leg.path, orgadm, leg.body, nil); status != http.StatusForbidden {
			t.Errorf("org-admin %s %s: %d want 403 (%v)", leg.method, leg.path, status, body)
		}
	}
}

// --- cross-org: byte-identical 404s -------------------------------------------------

func TestMilestonesCrossOrgHTTP(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	// org A (the default): project + milestone; org B: project + an owner
	seedProj(t, e.dbh, "orga-proj")
	mst := mstCreate(t, e, "orga-proj", "cross-org-m")
	orgB := "org_00000000000000000000000002"
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'acme-b', 'Acme B', 0)`, orgB)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('orgb-proj', ?, 'orgb-proj', 'orgb-proj', 1)`, orgB)
	uid := apiCreateUser(t, e, "mst.orgb", "password-one", false)
	must(`UPDATE users SET org_id = ? WHERE id = ?`, orgB, uid)
	must(`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`, orgB, uid)
	orgb := loginAs(t, e, "mst.orgb", "password-one")

	// raw legs: the foreign-org probes all answer the middleware's
	// no-leak 404 — BYTE-IDENTICAL across the whole route family for
	// the same project (the org gate answers before any handler runs,
	// so reads and writes are indistinguishable from each other) — and
	// never org-A data. (The middleware's shape deliberately mirrors the
	// INGEST unknown-project 404; the query service's ghost answer
	// carries no guidance — a pre-existing systemic split the vacuous
	// org battery never caught, so this test pins what holds: one
	// stable byte-shape for every foreign-org probe + no leak.)
	probe := func(method, path, bodyStr string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(bodyStr))
		req.Header.Set("Authorization", "Bearer "+orgb)
		req.Header.Set("Content-Type", "application/json")
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	readLegs := []string{
		"/api/v1/projects/orga-proj/milestones",
		"/api/v1/projects/orga-proj/milestones/" + mst,
		"/api/v1/projects/orga-proj/milestones/" + mst + "/cases",
		"/api/v1/projects/orga-proj/property-keys",
	}
	firstStatus, firstBody := 0, ""
	for i, path := range readLegs {
		fs, fb := probe(http.MethodGet, path, "")
		if fs != http.StatusNotFound {
			t.Errorf("cross-org read leg %d: %d want 404", i, fs)
		}
		if strings.Contains(fb, "cross-org-m") {
			t.Errorf("cross-org read leg %d leaked org-A data: %s", i, truncateStr(fb, 160))
		}
		if i == 0 {
			firstStatus, firstBody = fs, fb
		} else if fs != firstStatus || fb != firstBody {
			t.Errorf("cross-org read leg %d shape drift: (%d,%s) vs (%d,%s)", i, fs, truncateStr(fb, 160), firstStatus, truncateStr(firstBody, 160))
		}
	}
	// writes answer the same byte-shape as reads
	bodyStr := `{"name":"nope"}`
	fs, fb := probe(http.MethodPost, "/api/v1/projects/orga-proj/milestones", bodyStr)
	if fs != firstStatus || fb != firstBody {
		t.Errorf("cross-org write shape drift: (%d,%s) vs (%d,%s)", fs, truncateStr(fb, 160), firstStatus, truncateStr(firstBody, 160))
	}
	// ghost projects: honest 404s (no existence games)
	if gs, _ := probe(http.MethodGet, "/api/v1/projects/orgb-ghost/milestones", ""); gs != http.StatusNotFound {
		t.Errorf("ghost project: %d want 404", gs)
	}
	// own-org control: the same principal reads its own project fine
	if status, _, body := e.call("GET", "/api/v1/projects/orgb-proj/milestones", orgb, nil, nil); status != http.StatusOK {
		t.Fatalf("own-org control: %d %v", status, body)
	}
	// the seeded org-A milestone id never leaks through the org-B
	// project — the entity read AND the case census. The census leg is
	// the review's exact bar: an org-B owner (their OWN project, so the
	// org gate passes and the project exists) requesting org-A's
	// milestone id must get the 404, never org-A's census rows (the
	// earlier legs only proved the org gate on the victim's own paths).
	mstSeedCensus(t, e, mst, "orga-proj", "leak.canary.case", "run_orga_leak_1")
	if status, _, body := e.call("GET", "/api/v1/projects/orgb-proj/milestones/"+mst, orgb, nil, nil); status != http.StatusNotFound {
		t.Fatalf("foreign milestone through own project: %d %v", status, body)
	}
	cs, cb := e.rawCall(t, http.MethodGet, "/api/v1/projects/orgb-proj/milestones/"+mst+"/cases", orgb, "")
	if cs != http.StatusNotFound || !strings.Contains(string(cb), "milestone-not-found") {
		t.Fatalf("foreign census through own project: %d %s", cs, cb)
	}
	if strings.Contains(string(cb), "leak.canary.case") || strings.Contains(string(cb), "run_orga_leak_1") {
		t.Fatalf("cross-org census leaked org-A rows: %s", truncateStr(string(cb), 200))
	}
}

// truncateStr keeps failure output readable.
func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
