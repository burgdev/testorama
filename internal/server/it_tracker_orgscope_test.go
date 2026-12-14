package server

// it_tracker_orgscope_test.go — the audit-4 round-2 residual's ROUTE
// site, closed by add-audit-followups: resolveCreateTracker
// (routes_defect_issues.go) disambiguated a named tracker through the
// INSTANCE-WIDE Def(name) layer, so a caller could distinguish "a
// foreign org's tracker exists" (409 tracker-not-applicable, echoing
// the def's name) from "no such tracker" (404) — a cross-org existence
// oracle. The landed fix scopes the lookup to the CALLER's org
// (Effective(s.org(r)) pattern): a foreign name is byte-identical to a
// nonexistent one. (The tracker-plane sites of the same residual — the
// webhook marker-adoption gate and runJob's defect-org scoping — are
// pinned in internal/tracker's tests.)

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestTrackerNameResolveOrgScopedGhostTwin: on the defect issue-create
// route, naming a FOREIGN org's tracker must answer the byte-identical
// no-leak 404 of a ghost twin (nonexistent name); a same-org def that
// exists but does not serve the project keeps its honest 409; the
// foreign def's endpoint is never called.
func TestTrackerNameResolveOrgScopedGhostTwin(t *testing.T) {
	t.Parallel()
	b := bootBattEnv(t)
	e := b.sweepEnv

	// The foreign def's endpoint — the tripwire: a broken scope would
	// have the create CALL it (org B's repo, org B's token lane).
	var foreignHits int32
	foreignTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&foreignHits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(foreignTS.Close)

	// ORG B (the foreign tenant) configures its tracker under ITS org
	// (the session's org stamp scopes the ReplaceAPI write).
	if st, body := e.call(http.MethodPut, "/api/v1/config/trackers", b.bSess, map[string]any{
		"trackers": []map[string]any{{
			"name": "gh-foreign", "type": "github", "base_url": foreignTS.URL, "repo": "acme-b/foreign",
			"projects": []string{orgBProj}, "rate_per_min": 6000, "timeout_ms": 2000,
		}},
	}); st != http.StatusOK {
		t.Fatalf("org-B tracker put: %d %v", st, body)
	}

	// The ROOT-org tenant cast: an API-created root-org user + session
	// (the boot admin token is instance-scoped by design — it sees every
	// org's rows; the ghost-twin law is a TENANT law). The owner
	// membership carries the content wildcard (defects:write) org-wide,
	// exactly like the battery's org-B cast.
	probeLogin := "tena.root.trackerprobe"
	probeUser := e.createUser(t, probeLogin, true)
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE org_members SET role = 'owner', disabled = 0 WHERE user_id = ?`), probeUser); err != nil {
		t.Fatalf("probe membership: %v", err)
	}
	probeSess := e.login(t, probeLogin)

	// The caller's OWN org keeps two defs: one that SERVES the project
	// (so the named-disambiguation branch is reached, not the early
	// 409 no-tracker) and one that exists but does not serve it
	// (projects: elsewhere) — the honest 409 branch.
	if st, body := e.call(http.MethodPut, "/api/v1/config/trackers", probeSess, map[string]any{
		"trackers": []map[string]any{
			{"name": "gh-serve", "type": "github", "base_url": foreignTS.URL, "repo": "acme/serve",
				"rate_per_min": 6000, "timeout_ms": 2000},
			{"name": "gh-own", "type": "github", "base_url": foreignTS.URL, "repo": "acme/own",
				"projects": []string{"elsewhere"}, "rate_per_min": 6000, "timeout_ms": 2000},
		},
	}); st != http.StatusOK {
		t.Fatalf("root-org tracker put: %d %v", st, body)
	}

	// A defect in the root-org project (direct seed — the create route
	// only needs the defect to exist past its gate).
	ctx := t.Context()
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_at, updated_at)
		 VALUES ('dfc_orgscope_probe1', 'tena-a', 'probe', 'new', 'product', 1, 1)`)); err != nil {
		t.Fatalf("seed defect: %v", err)
	}

	path := "/api/v1/projects/tena-a/defects/dfc_orgscope_probe1/issues/create"
	// The 404 body echoes the REQUESTED name by design (the caller
	// supplied it — no oracle); byte-identity is asserted on the
	// name-normalized body. The pre-fix oracle this pins shut: the
	// foreign name answered 409 tracker-not-applicable (echoing the
	// def's name AND the project) while a nonexistent one 404'd —
	// existence across tenants was distinguishable.
	probes := []struct {
		name    string
		tracker string
	}{
		{"foreign-org tracker", "gh-foreign"},
		{"ghost twin (nonexistent)", "gh-never-exists"},
	}
	var ghostStatus int
	var ghostBody string
	for i, pr := range probes {
		st, body := e.raw(http.MethodPost, path, probeSess,
			fmt.Sprintf(`{"tracker":%q}`, pr.tracker), nil)
		norm := strings.ReplaceAll(body, pr.tracker, "<name>")
		if i == 0 {
			ghostStatus, ghostBody = st, norm
		} else if st != ghostStatus || norm != ghostBody {
			t.Errorf("CROSS-ORG ORACLE [tracker resolve]: foreign tracker = (%d, %s) but the ghost twin = (%d, %s) — a foreign-org tracker name must be indistinguishable from nonexistent",
				ghostStatus, truncateForSweep(ghostBody, 200), st, truncateForSweep(norm, 200))
		}
	}
	if ghostStatus != http.StatusNotFound {
		t.Errorf("foreign tracker resolve = %d, want the no-leak 404", ghostStatus)
	}

	// Own-org control: gh-own exists in the caller's layer and does not
	// serve tena-a — the honest 409 (proves the 404 above is the org
	// wall, not a dead route).
	if st, body := e.raw(http.MethodPost, path, probeSess, `{"tracker":"gh-own"}`, nil); st != http.StatusConflict {
		t.Errorf("own-org not-serving resolve = (%d, %s), want 409 tracker-not-applicable", st, truncateForSweep(body, 200))
	}

	// The foreign def was never called, and no issue row was filed.
	if n := atomic.LoadInt32(&foreignHits); n != 0 {
		t.Errorf("foreign tracker endpoint hit %d time(s) — the foreign def must never act", n)
	}
	var links int
	if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(
		`SELECT COUNT(*) FROM tracker_issues WHERE defect_id = 'dfc_orgscope_probe1'`)).Scan(&links); err != nil {
		t.Fatalf("count tracker_issues: %v", err)
	}
	if links != 0 {
		t.Errorf("tracker_issues rows = %d, want 0 (nothing was filed)", links)
	}
}
