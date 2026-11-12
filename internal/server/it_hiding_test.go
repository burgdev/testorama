// Deletion & hiding integration tests (openspec add-deletion-hiding):
// the visibility seam end-to-end (one hidden run vanishes from the list,
// the dashboard trend, the report viewer — and returns under
// ?show=hidden), the scope matrix (an editor cannot hide a run; an
// editor CAN hide a case; a viewer can do neither; a maintainer can),
// the DELETE alias (202 + purge intent), and the audit row.
package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// hideITIngest seeds one finished run (a single failed result) through
// the real upload API under project "alpha" and returns its id.
func hideITIngest(t *testing.T, e *authEnv, ref string) string {
	t.Helper()
	body := map[string]any{"historyId": "h-" + ref, "name": "n-" + ref,
		"fullName": "S.n-" + ref, "status": "failed", "start": 1, "stop": 2}
	raw, _ := json.Marshal(body)
	status, _, b := e.call("POST", "/api/v1/projects/alpha/uploads?testrun_ref="+ref, adminToken,
		strings.NewReader(string(raw)), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusOK {
		t.Fatalf("ingest %s: %d %v", ref, status, b)
	}
	id, _ := b["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testrunId in %v", b)
	}
	return id
}

func TestHidingRunVanishesEverywhereIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	runA := hideITIngest(t, e, "hide-a")
	runB := hideITIngest(t, e, "hide-b")

	// Hide run A (the admin token carries every scope).
	status, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+runA+"/hide", adminToken,
		strings.NewReader(`{"reason":"flaky infra"}`), nil)
	if status != http.StatusOK {
		t.Fatalf("hide: %d %v", status, b)
	}

	// List: gone.
	status, _, lb := e.call("GET", "/api/v1/projects/alpha/testruns?limit=50", adminToken, nil, nil)
	if status != 200 {
		t.Fatalf("list: %d", status)
	}
	page := lb["page"].(map[string]any)
	if page["total"] != float64(1) {
		t.Fatalf("list total after hide: %v", page)
	}
	// Detail: 404.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/"+runA, adminToken, nil, nil); status != 404 {
		t.Fatalf("detail after hide: %d", status)
	}
	// Results list of the hidden run: 404.
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/"+runA+"/results", adminToken, nil, nil); status != 404 {
		t.Fatalf("results after hide: %d", status)
	}
	// Report viewer status: 404 (hidden runs are excluded from viewer data).
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/"+runA+"/report", adminToken, nil, nil); status != 404 {
		t.Fatalf("report after hide: %d", status)
	}
	// Dashboard trend (widget data): only the visible run's point.
	wb := `{"queries":[{"ref":"t","type":"verdict-trend","query":{"source":"runs","window":{"limit":30}}}]}`
	status, _, db_ := e.call("POST", "/api/v1/projects/alpha/dashboards/data", adminToken, strings.NewReader(wb), nil)
	if status != 200 {
		t.Fatalf("widgets: %d %v", status, db_)
	}
	if s := mustJSONString(db_); strings.Contains(s, runA) {
		t.Fatalf("hidden run leaked into dashboard trend: %s", s)
	}

	// show=hidden: back, flagged.
	status, _, hb := e.call("GET", "/api/v1/projects/alpha/testruns?show=hidden&limit=50", adminToken, nil, nil)
	if status != 200 {
		t.Fatalf("show=hidden list: %d", status)
	}
	if !strings.Contains(mustJSONString(hb), runA) {
		t.Fatalf("hidden run missing from show=hidden")
	}
	status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/"+runA+"?show=hidden", adminToken, nil, nil)
	if status != 200 {
		t.Fatalf("detail show=hidden: %d", status)
	}

	// The audit row exists (admin audit surface).
	status, _, ab := e.call("GET", "/api/v1/admin/audit?limit=10", adminToken, nil, nil)
	if status != 200 || !strings.Contains(mustJSONString(ab), "testrun.hide") {
		t.Fatalf("audit row missing: %d %v", status, ab)
	}

	// Unhide restores everything.
	if status, _, _ = e.call("POST", "/api/v1/projects/alpha/testruns/"+runA+"/unhide", adminToken, nil, nil); status != 200 {
		t.Fatalf("unhide: %d", status)
	}
	if status, _, _ = e.call("GET", "/api/v1/projects/alpha/testruns/"+runA, adminToken, nil, nil); status != 200 {
		t.Fatalf("detail after unhide: %d", status)
	}
	_ = runB
}

func TestHidingScopeMatrixIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	run := hideITIngest(t, e, "scope-run")
	var caseID string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		e.dbh.Rebind(`SELECT case_id FROM test_results WHERE testrun_id = ?`), run).Scan(&caseID); err != nil {
		t.Fatal(err)
	}

	// Cast: viewer, editor, maintainer (direct roles on alpha).
	mk := func(login, role string) string {
		uid := apiCreateUser(t, e, login, "password-one", false)
		apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", role, "")
		return loginAs(t, e, login, "password-one")
	}
	viewer := mk("hview", "viewer")
	editor := mk("heditor", "developer")
	maint := mk("hmaint", "maintainer")

	// Editor CANNOT hide a run (403, missing scope).
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide", editor, nil, nil); status != http.StatusForbidden {
		t.Fatalf("editor hid a run: %d", status)
	}
	// Viewer cannot hide anything.
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide", viewer, nil, nil); status != http.StatusForbidden {
		t.Fatalf("viewer hid a run: %d", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+caseID+"/hide", viewer, nil, nil); status != http.StatusForbidden {
		t.Fatalf("viewer hid a case: %d", status)
	}
	// Editor CAN hide a case (a case is a triage object).
	if status, _, b := e.call("POST", "/api/v1/projects/alpha/testcases/"+caseID+"/hide", editor,
		strings.NewReader(`{"reason":"obsolete"}`), nil); status != http.StatusOK {
		t.Fatalf("editor case hide: %d %v", status, b)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+caseID+"/unhide", editor, nil, nil); status != http.StatusOK {
		t.Fatalf("editor case unhide: %d", status)
	}
	// Editor CANNOT hide a result.
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/results/r1/hide", editor, nil, nil); status != http.StatusForbidden {
		t.Fatalf("editor hid a result: %d", status)
	}
	// Maintainer CAN hide a run and a result.
	if status, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide", maint, nil, nil); status != http.StatusOK {
		t.Fatalf("maintainer run hide: %d %v", status, b)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/unhide", maint, nil, nil); status != http.StatusOK {
		t.Fatalf("maintainer run unhide: %d", status)
	}
	// ?show=hidden is maintainer-gated: a viewer asking for it gets the
	// ordinary view (the hidden run stays 404).
	e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/hide", maint, nil, nil)
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"?show=hidden", viewer, nil, nil); status != 404 {
		t.Fatalf("viewer show=hidden: %d", status)
	}
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"?show=hidden", maint, nil, nil); status != 200 {
		t.Fatalf("maintainer show=hidden: %d", status)
	}
}

func TestHidingDeleteAliasMarksPurgeIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	run := hideITIngest(t, e, "del-run")

	status, _, b := e.call("DELETE", "/api/v1/projects/alpha/testruns/"+run, adminToken, nil, nil)
	if status != http.StatusAccepted {
		t.Fatalf("delete alias: %d %v", status, b)
	}
	var hidden, purge int
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT hidden, purge FROM testruns WHERE id = ?`), run).Scan(&hidden, &purge); err != nil {
		t.Fatal(err)
	}
	if hidden != 1 || purge != 1 {
		t.Fatalf("purge marker: %d %d", hidden, purge)
	}
	// The row is hidden immediately (the list drops it) — but still there
	// (the GC pass completes the deletion after the grace window).
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns/"+run+"?show=hidden", adminToken, nil, nil); status != 200 {
		t.Fatalf("deleted run not viewable under show=hidden during grace: %d", status)
	}
}

// TestHidingResultCountersIT pins Option A over HTTP: hiding a result
// re-derives the parent run's stored counters; the outcome reports both.
func TestHidingResultCountersIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	run := hideITIngest(t, e, "cnt-run")

	var resID string
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ?`), run).Scan(&resID); err != nil {
		t.Fatal(err)
	}
	status, _, b := e.call("POST", "/api/v1/projects/alpha/testruns/"+run+"/results/"+resID+"/hide",
		adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("hide result: %d %v", status, b)
	}
	var total int64
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT cnt_total FROM testruns WHERE id = ?`), run).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("counters not re-derived over HTTP: %d", total)
	}
	// The outcome body carries counters before/after.
	s := mustJSONString(b)
	if !strings.Contains(s, `"countersBefore"`) || !strings.Contains(s, `"countersAfter"`) {
		t.Fatalf("outcome missing counters: %s", s)
	}
}

func mustJSONString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
