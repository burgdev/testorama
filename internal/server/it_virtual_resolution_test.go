// fix-virtual-project-resolution (server plane): the synthesis-keyed
// report surfaces through a virtual URL. The auth middleware and the
// query seam already resolve virtual scopes; the two /api/v1 report
// endpoints that hand the URL project to the synthesizer did not —
// reports.Build / AttachmentsFor bind their own project equality, so a
// run the visibility gate had just proven viewable 404'd at the build
// (the run lives in a MEMBER project, never under the virtual id).
// synthesisProject resolves the run's real member project for exactly
// those two endpoints. The battery also pins the owner's adversarial
// law end-to-end: a 3-member virtual project shows every member's runs
// through the virtual URL, a non-member's runs never appear, and
// removing a member drops its runs IMMEDIATELY (the mutation
// invalidates the resolver cache in-process).
package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// vresEnv builds the resolution cast: three member projects (m1..m3)
// plus the outsider "outs", one failed run each (the census and the
// report build both want results), and a virtual project over the
// three members. Every run's failing result carries the SAME frozen
// message_key so the failure-census since-probe has a cross-member
// first occurrence to find.
func vresEnv(t *testing.T) (e *authEnv, vp string) {
	t.Helper()
	e = newAuthEnv(t, nil)
	for _, p := range []string{"m1", "m2", "m3", "outs"} {
		seedProj(t, e.dbh, p)
	}
	vresRun(t, e, "m1", "rv-one", 1000)
	vresRun(t, e, "m2", "rv-two", 2000)
	vresRun(t, e, "m3", "rv-three", 3000)
	vresRun(t, e, "outs", "rv-out", 500) // NOT a member — and the earliest occurrence
	vp = vtCreate(t, e, `{"name":"Resolve","members":["m1","m2","m3"]}`)
	return e, vp
}

// vresRun seeds one finished failed run + case + failing result with
// the shared message_key (the frozen census identity).
func vresRun(t *testing.T, e *authEnv, project, id string, created int64) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`, id, project, "ref-"+id, created, created)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, ?)`,
		"case-"+id, project, "sk-"+id, "fn-"+id, "n-"+id, id, created)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'failed', ?, ?, 'checkout timeout', 'failed:checkout timeout', ?)`,
		"res-"+id, id, project, "case-"+id, "n-"+id, "fn-"+id, created)
}

// TestVirtualReportStatusIT: the report-status route through the
// virtual URL answers the run's real synthesis (200 + mode), the
// outsider's run is the honest 404 through the same URL, and the
// failure census rides the member set (since = the earliest
// occurrence INSIDE the members, never the outsider's earlier one).
func TestVirtualReportStatusIT(t *testing.T) {
	t.Parallel()
	e, vp := vresEnv(t)

	// BEFORE the fix this was a 404: RunVisible proved the member run
	// viewable, then reports.Build(vp, …) filtered project_id=<vp> and
	// found nothing.
	status, _, body := e.admin("GET", "/api/v1/projects/"+vp+"/testruns/rv-two/report", nil)
	if status != http.StatusOK {
		t.Fatalf("report status through vp: %d %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data == nil || data["mode"] == nil {
		t.Fatalf("report status envelope: %v", body)
	}

	// The outsider's run never exists through the virtual URL.
	if status, _, _ = e.admin("GET", "/api/v1/projects/"+vp+"/testruns/rv-out/report", nil); status != http.StatusNotFound {
		t.Fatalf("outsider run through vp: %d, want 404", status)
	}

	// The failure census through the virtual URL: since walks the
	// member set — m1's 1000 (the earliest INSIDE the members), never
	// the outsider's 500.
	status, _, body = e.admin("GET", "/api/v1/projects/"+vp+"/testruns/rv-two/failure-groups", nil)
	if status != http.StatusOK {
		t.Fatalf("failure groups through vp: %d %v", status, body)
	}
	groups, _ := body["data"].([]any)
	if len(groups) != 1 {
		t.Fatalf("groups through vp: %d %v", len(groups), body["data"])
	}
	g := groups[0].(map[string]any)
	if g["sinceRun"] != "rv-one" {
		t.Fatalf("since through vp = %v, want rv-one (the member set's earliest, never the outsider's rv-out)", g["sinceRun"])
	}
}

// TestVirtualResultAttachmentsIT: the per-result attachments listing
// resolves the snapshot through the run's real member project (200
// with the honest empty list) instead of 404ing at the virtual id.
func TestVirtualResultAttachmentsIT(t *testing.T) {
	t.Parallel()
	e, vp := vresEnv(t)
	status, _, body := e.admin("GET",
		"/api/v1/projects/"+vp+"/testruns/rv-two/results/res-rv-two/attachments", nil)
	if status != http.StatusOK {
		t.Fatalf("attachments through vp: %d %v", status, body)
	}
	if items, ok := body["data"].([]any); !ok || len(items) != 0 {
		t.Fatalf("attachments through vp: %v (want the honest empty list)", body["data"])
	}
	// A foreign result id keeps the 404 shape.
	if status, _, _ = e.admin("GET",
		"/api/v1/projects/"+vp+"/testruns/rv-two/results/res-rv-out/attachments", nil); status != http.StatusNotFound {
		t.Fatalf("foreign result attachments through vp: %d, want 404", status)
	}
}

// TestVirtualThreeMemberAggregationIT: the owner's adversarial law,
// end-to-end through the virtual URL — every member's runs visible,
// the non-member's runs never, and a removed member's runs drop
// IMMEDIATELY (in-process cache invalidation on the mutation).
func TestVirtualThreeMemberAggregationIT(t *testing.T) {
	t.Parallel()
	e, vp := vresEnv(t)

	// All three members' runs through the virtual URL; the outsider's
	// run (rv-out) never appears.
	got := vtList(t, e, adminToken, vp)
	wantVtIDs(t, got, "rv-three", "rv-two", "rv-one")

	// Remove m3: its run drops from the view on the very next read —
	// dynamic membership is live, no TTL wait on this node.
	status, _, body := e.admin("PUT", "/api/v1/admin/virtual-projects/"+vp,
		strings.NewReader(`{"members":["m1","m2"]}`))
	if status != http.StatusOK {
		t.Fatalf("remove member: %d %v", status, body)
	}
	wantVtIDs(t, vtList(t, e, adminToken, vp), "rv-two", "rv-one")

	// m3's run is now the honest 404 through the virtual URL — detail,
	// report status and census all refuse it.
	for _, path := range []string{
		"/testruns/rv-three",
		"/testruns/rv-three/report",
		"/testruns/rv-three/failure-groups",
	} {
		if status, _, _ = e.admin("GET", "/api/v1/projects/"+vp+path, nil); status != http.StatusNotFound {
			t.Fatalf("removed member's %s through vp: %d, want 404", path, status)
		}
	}
	// The remaining members keep serving (report status included).
	if status, _, body = e.admin("GET", "/api/v1/projects/"+vp+"/testruns/rv-two/report", nil); status != http.StatusOK {
		t.Fatalf("surviving member report status: %d %v", status, body)
	}
	if data, _ := body["data"].(map[string]any); data == nil || data["mode"] == nil {
		t.Fatalf("surviving member report envelope: %v", body)
	}
	// And re-adding m3 restores the view (the set is read live).
	if status, _, _ = e.admin("PUT", "/api/v1/admin/virtual-projects/"+vp,
		strings.NewReader(`{"members":["m1","m2","m3"]}`)); status != http.StatusOK {
		t.Fatalf("re-add member: %d", status)
	}
	wantVtIDs(t, vtList(t, e, adminToken, vp), "rv-three", "rv-two", "rv-one")
}
