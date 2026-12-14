// GET /api/v1/me/nav-badges (openspec add-ux-overhaul, lane G6): the
// nav rail's aggregate counts — since-stamp counting through the list's
// own filter compiler, the sticky open-defect total, storage pressure
// behind usage:read, and the self lane's own project isolation (the
// KindSelf route carries no {project} segment for the middleware to
// gate). Adversarial cases: foreign/unknown project, invalid since
// params, the usage:read gate, and the per-count read-scope gates
// (fix round: an ingest-only key must learn nothing about content).
package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// seedNavBadges seeds project p1: two runs after `after`, one before;
// one case first-seen after `after`; one open + one closed defect (both
// tied to a visible run so the triage visibility boundary counts them).
func seedNavBadges(t *testing.T, d *db.DB, after int64) {
	t.Helper()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(t.Context(), d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, after-10000)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	      VALUES ('c-new', 'p1', 'k-new', 'full-name-hash', 's.new', 'new', ?)`, after+500)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	      VALUES ('c-old', 'p1', 'k-old', 'full-name-hash', 's.old', 'old', ?)`, after-5000)
	for i, ts := range []int64{after - 5000, after + 1000, after + 2000} {
		id := "L" + string(rune('a'+i))
		exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, 'p1', ?, 'finished', ?)`, id, id, ts)
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		      VALUES (abs(random()), ?, ?, 'p1', 'c-old', 'f.json', 1, 'failed', ?)`, "r-"+id, id, ts)
	}
	// defects tied to a live run (the triage visibility boundary counts
	// occurrences in visible runs).
	exec(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
	      VALUES ('d-open', 'p1', 'open one', 'new', 'product', 'tester', ?, ?)`, after, after)
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
	      VALUES ('d-open', 'r-La', 'p1', 'c-old', 'La', ?)`, after)
	exec(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
	      VALUES ('d-fixed', 'p1', 'fixed one', 'fixed', 'product', 'tester', ?, ?)`, after, after)
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
	      VALUES ('d-fixed', 'r-La', 'p1', 'c-old', 'La', ?)`, after)
	// suggestions tied to the visible run: one OPEN (the badge's
	// suggested count), one DISMISSED (never counted — the queue's
	// state=open boundary; fix-defect-icon-system §2c)
	exec(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
	      VALUES ('s-open', 'p1', 'fingerprint', 'fp-open', 'c-old', 'r-La', 'product', 'open', 2, ?, ?, ?)`, after, after, after)
	exec(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
	      VALUES ('s-away', 'p1', 'fingerprint', 'fp-away', 'c-old', 'r-La', 'product', 'dismissed', 1, ?, ?, ?)`, after, after, after)
}

func getNavBadges(t *testing.T, ts *httptest.Server, path, token string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	return resp.StatusCode, parsed
}

func TestNavBadgesCountsAndIsolation(t *testing.T) {
	srv, d, cancel := bootRoleServer(t, "all")
	defer cancel()
	after := int64(1730000000000)
	seedNavBadges(t, d, after)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	base := "/api/v1/me/nav-badges?project=p1"

	// the since stamps count through the list seam: 2 of 3 runs, 1 of 2
	// cases, 1 of 2 defects (open lane only)
	status, body := getNavBadges(t, ts, base+"&since_runs="+strconv.FormatInt(after, 10)+"&since_cases="+strconv.FormatInt(after, 10), "")
	if status != http.StatusOK {
		t.Fatalf("badges = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if got := data["new_testruns"]; got != float64(2) {
		t.Errorf("new_testruns = %v, want 2", got)
	}
	if got := data["new_testcases"]; got != float64(1) {
		t.Errorf("new_testcases = %v, want 1", got)
	}
	if got := data["open_defects"]; got != float64(1) {
		t.Errorf("open_defects = %v, want 1 (open lane only, fixed excluded)", got)
	}
	// suggested_defects (fix-defect-icon-system §2c): the OPEN queue
	// total — one open suggestion, the dismissed one excluded
	if got := data["suggested_defects"]; got != float64(1) {
		t.Errorf("suggested_defects = %v, want 1 (state open only, dismissed excluded)", got)
	}
	// THE GATE (§2c): the badge count EQUALS the registry's Suggested
	// chip count — the queue endpoint's own total for the same project
	qstatus, qbody := getNavBadges(t, ts, "/api/v1/projects/p1/triage/queue?limit=1", "")
	if qstatus != http.StatusOK {
		t.Fatalf("queue = %d: %v", qstatus, qbody)
	}
	qpage, _ := qbody["page"].(map[string]any)
	if qtotal, _ := qpage["total"].(float64); qtotal != 1 {
		t.Errorf("queue total = %v, want 1 (the badge must equal the registry's Suggested chip count)", qpage["total"])
	}
	// no cap configured → storage null (no badge), never an error
	if data["storage"] != nil {
		t.Errorf("storage = %v, want explicit null (quota off)", data["storage"])
	}

	// absent stamps = the first-visit baseline: no "everything is new"
	status, body = getNavBadges(t, ts, base, "")
	if status != http.StatusOK {
		t.Fatalf("badges (no since) = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if got := data["new_testruns"]; got != float64(0) {
		t.Errorf("new_testruns (absent since) = %v, want 0", got)
	}
	if got := data["open_defects"]; got != float64(1) {
		t.Errorf("open_defects (sticky) = %v, want 1", got)
	}
	if got := data["suggested_defects"]; got != float64(1) {
		t.Errorf("suggested_defects (sticky) = %v, want 1", got)
	}

	// honest 400s: missing project, malformed or negative since
	if status, _ := getNavBadges(t, ts, "/api/v1/me/nav-badges", ""); status != http.StatusBadRequest {
		t.Errorf("missing project = %d, want 400", status)
	}
	if status, _ := getNavBadges(t, ts, base+"&since_runs=1730-01-01", ""); status != http.StatusBadRequest {
		t.Errorf("date-literal since_runs = %d, want 400 (unix ms only)", status)
	}
	if status, _ := getNavBadges(t, ts, base+"&since_cases=-5", ""); status != http.StatusBadRequest {
		t.Errorf("negative since_cases = %d, want 400", status)
	}

	// auth=none: the anonymous principal is unrestricted (AllowedProject
	// passes everything, exactly like the middleware's KindProject lane);
	// an unknown project is an honest all-zero answer, never an error.
	status, body = getNavBadges(t, ts, "/api/v1/me/nav-badges?project=nope", "")
	if status != http.StatusOK {
		t.Fatalf("unknown project (none-mode) = %d, want 200", status)
	}
	data, _ = body["data"].(map[string]any)
	if data["new_testruns"] != float64(0) || data["new_testcases"] != float64(0) || data["open_defects"] != float64(0) || data["suggested_defects"] != float64(0) {
		t.Errorf("unknown project counts = %v, want all zero", data)
	}
}

// TestNavBadgesPerCountReadScopes (fix round, the Opus security
// finding — adversarial): KindSelf skips the middleware's scope check,
// so the handler must gate each count on its surface's own read scope.
// An ingest-only CI key (results:write, pinned to p1) is ALLOWED on the
// project yet must learn NOTHING about its content: every count zeroes.
// A defects-only reader proves the gates are per-count, not all-or-
// nothing: it sees the open-defect total and neither new-* count.
func TestNavBadgesPerCountReadScopes(t *testing.T) {
	e := newAuthEnv(t, nil)
	after := int64(1730000000000)
	seedNavBadges(t, e.dbh, after)
	q := "/api/v1/me/nav-badges?project=p1&since_runs=" + strconv.FormatInt(after, 10) +
		"&since_cases=" + strconv.FormatInt(after, 10)

	// the ingest-only CI key: results:write answers the badge route
	// (self plane, project pinned) — and every content count zeroes
	_, ingestToken := e.createKey(keyBody("ci-ingest", []string{"p1"}, []string{"results:write"}, ""))
	status, body := getNavBadges(t, e.ts, q, ingestToken)
	if status != http.StatusOK {
		t.Fatalf("ingest-only badges = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["new_testruns"] != float64(0) || data["new_testcases"] != float64(0) || data["open_defects"] != float64(0) || data["suggested_defects"] != float64(0) {
		t.Errorf("ingest-only counts = %v, want all zero (no read scope: no badge, never a count leak)", data)
	}
	if data["storage"] != nil {
		t.Errorf("ingest-only storage = %v, want null (usage:read is an admin resource)", data["storage"])
	}

	// the defects-only reader: per-count gates, not all-or-nothing — the
	// sticky total reads, the run/case counts stay zero
	_, defectToken := e.createKey(keyBody("defect-viewer", []string{"p1"}, []string{"defects:read"}, ""))
	status, body = getNavBadges(t, e.ts, q, defectToken)
	if status != http.StatusOK {
		t.Fatalf("defect-only badges = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if got := data["open_defects"]; got != float64(1) {
		t.Errorf("defect-only open_defects = %v, want 1 (its own surface's scope)", got)
	}
	if data["new_testruns"] != float64(0) || data["new_testcases"] != float64(0) {
		t.Errorf("defect-only new counts = %v, want both zero (no testruns/testcases read)", data)
	}
	if got := data["suggested_defects"]; got != float64(1) {
		t.Errorf("defect-only suggested_defects = %v, want 1 (the queue rides the same defects:read gate)", got)
	}
}

func TestNavBadgesStorageQuotaAndScopeGate(t *testing.T) {
	// env quota: 1000-byte cap with one 800-byte live blob → pct 0.8
	t.Setenv("TESTORAMA_QUOTA_GLOBAL_BYTES", "1000")
	srv, d, cancel := bootRoleServer(t, "all")
	defer cancel()
	now := int64(1730000000000)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(t.Context(), d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	      VALUES ('c1', 'p1', 'k1', 'full-name-hash', 's.x', 'x', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES ('L1', 'p1', 'l', 'finished', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
	      VALUES (abs(random()), 'r1', 'L1', 'p1', 'c1', 'f.json', 1, 'passed', ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a1', 'p1', 'L1', 'r1', 'b.bin', 'text/plain', 800, 'h1', 'blobs/h1', ?)`, now)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h1', 800, 800, 1, ?)`, now)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// anonymous admin (auth=none) holds usage:read: the storage block
	status, body := getNavBadges(t, ts, "/api/v1/me/nav-badges?project=p1", "")
	if status != http.StatusOK {
		t.Fatalf("badges = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	st, _ := data["storage"].(map[string]any)
	if st == nil {
		t.Fatalf("storage = %v, want the quota pair for the anonymous admin", data["storage"])
	}
	if st["used_bytes"] != float64(800) || st["cap_bytes"] != float64(1000) {
		t.Errorf("storage bytes = %v/%v, want 800/1000", st["used_bytes"], st["cap_bytes"])
	}
	if pct, _ := st["pct"].(float64); pct != 0.8 {
		t.Errorf("storage pct = %v, want 0.8", st["pct"])
	}

	// keys mode: read:* never unlocks usage (admin resource) — the
	// scoped key gets counts but storage null, and the no-leak 404 for a
	// project outside its pin (the self lane's own isolation).
	e := newAuthEnv(t, nil)
	seedNavBadges(t, e.dbh, now)
	_, viewerToken := e.createKey(keyBody("viewer-key", []string{"p1"}, []string{"read:*"}, ""))
	status, body = getNavBadges(t, e.ts, "/api/v1/me/nav-badges?project=p1", viewerToken)
	if status != http.StatusOK {
		t.Fatalf("viewer badges = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if data["storage"] != nil {
		t.Errorf("viewer storage = %v, want null (usage:read is an admin resource; read:* never unlocks it)", data["storage"])
	}
	if data["open_defects"] != float64(1) {
		t.Errorf("viewer open_defects = %v, want 1 (counts are the key's own project)", data["open_defects"])
	}
	status, body = getNavBadges(t, e.ts, "/api/v1/me/nav-badges?project=other", viewerToken)
	if status != http.StatusNotFound {
		t.Fatalf("foreign project = %d, want the no-leak 404: %v", status, body)
	}
	if code, _ := body["error"].(string); code != "project-not-found" {
		t.Errorf("foreign project code = %v, want project-not-found", body["error"])
	}
}
