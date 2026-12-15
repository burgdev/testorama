// Storage analytics API + the pin rung (openspec
// add-storage-analytics-retention A1/A8): the admin usage read's auth
// boundary (admin-plane, audited; read:* and project wildcards never open
// it), the payload's label laws (org = UNION of distinct hashes, project
// DB bytes = estimates), the snapshot trend, and pin/unpin semantics
// (pin never un-hides; foreign runs 404; audited).
package server_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ops"
)

// writeSnapshotsForTest runs the quota job's snapshot write (phase E)
// directly against the env's DB — the trend source under test is the
// table + the API read, not the job scheduling.
func writeSnapshotsForTest(t *testing.T, e *obsEnv) error {
	t.Helper()
	ctx := t.Context()
	per, err := ops.ProjectUsageAll(ctx, e.dbh)
	if err != nil {
		return err
	}
	global, err := ops.GlobalUsage(ctx, e.dbh)
	if err != nil {
		return err
	}
	return ops.WriteUsageSnapshots(ctx, e.dbh, time.Now(), per, global)
}

func seedUsageWorld(t *testing.T, e *obsEnv) {
	t.Helper()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	now := int64(1730000000000)
	for _, p := range []string{"pa", "pb"} {
		exec(`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`, p, p, now)
		exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		      VALUES (?, ?, 'k', 'full-name-hash', 's.t', 't', ?)`, "c-"+p, p, now)
		exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, ?, 'l', 'finished', ?)`,
			"L-"+p, p, now)
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		      VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'passed', ?)`, "r-"+p, "L-"+p, p, "c-"+p, now)
	}
	// A3's pinned scenario: ONE shared blob referenced by both projects.
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('shared', 400, 400, 2, ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a1', 'pa', 'L-pa', 'r-pa', 'shot.png', 'image/png', 400, 'shared', 'blobs/shared', ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a2', 'pb', 'L-pb', 'r-pb', 'shot.png', 'image/png', 400, 'shared', 'blobs/shared', ?)`, now)
}

func TestUsageAPIAdminBoundaryAndAudit(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)

	// The viewer wildcard must NOT open the admin plane (usage is an
	// admin resource; read:* never unlocks it).
	viewer := e.mintKey(t, `{"name":"viewer","scopes":["read:*"],"projects":["pa"]}`)
	if code, _ := e.get("/api/v1/admin/usage", viewer); code != 403 {
		t.Fatalf("viewer key (read:*) = %d, want 403 (usage is an admin resource)", code)
	}
	// A project-scoped WILDCARD never opens the admin plane either (the
	// KindGlobal gate): cross-plane escalation must 403, not leak.
	wild := e.mintKey(t, `{"name":"wild","scopes":["*"],"projects":["pa"]}`)
	if code, _ := e.get("/api/v1/admin/usage", wild); code != 403 {
		t.Fatalf("project-scoped wildcard = %d, want 403 (admin plane needs an unrestricted principal)", code)
	}
	// No token: 401.
	if code, _ := e.get("/api/v1/admin/usage", ""); code != 401 {
		t.Fatalf("no token = %d, want 401", code)
	}
	// An explicit usage:read grant DOES open it (deliberate admin issue).
	usageKey := e.mintKey(t, `{"name":"usage","scopes":["usage:read"]}`)
	if code, _ := e.get("/api/v1/admin/usage", usageKey); code != 200 {
		t.Fatalf("usage:read key = %d, want 200", code)
	}

	// Admin token: the org view.
	code, raw := e.get("/api/v1/admin/usage?scope=org", adminToken)
	if code != 200 {
		t.Fatalf("org view = %d: %s", code, truncate(raw, 300))
	}
	var out struct {
		Data struct {
			Scope         string  `json:"scope"`
			OrgID         *string `json:"org_id"`
			BlobBytes     int64   `json:"blob_bytes"`
			BlobAdditive  bool    `json:"blob_bytes_additive"`
			DBBytes       int64   `json:"db_bytes"`
			DBBytesMethod string  `json:"db_bytes_method"`
			ResultRows    int64   `json:"result_rows"`
			Projects      []struct {
				ID         string `json:"id"`
				BlobBytes  int64  `json:"blob_bytes"`
				DBBytes    int64  `json:"db_bytes"`
				DBEstimate bool   `json:"db_bytes_estimate"`
				Quota      *struct {
					Bytes int64 `json:"bytes"`
					Used  int64 `json:"used"`
				} `json:"quota"`
				Retention struct {
					Override bool `json:"override"`
				} `json:"retention"`
			} `json:"projects"`
			NextSweep *struct {
				Estimate bool   `json:"estimate"`
				At       string `json:"at"`
			} `json:"next_sweep"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	d := out.Data
	if d.Scope != "org" || d.OrgID != nil {
		t.Fatalf("scope/org_id = %s/%v (org_id null until add-orgs-tenancy)", d.Scope, d.OrgID)
	}
	if d.BlobBytes != 400 {
		t.Fatalf("org blob_bytes = %d, want 400 (UNION of distinct hashes — the shared blob counts once)", d.BlobBytes)
	}
	if d.BlobAdditive {
		t.Fatal("blob_bytes_additive must be false: per-project figures are non-additive (label law)")
	}
	if len(d.Projects) != 2 {
		t.Fatalf("projects = %d, want 2", len(d.Projects))
	}
	for _, p := range d.Projects {
		if p.BlobBytes != 400 {
			t.Fatalf("project %s blob_bytes = %d, want 400 (each project counts the shared hash fully)", p.ID, p.BlobBytes)
		}
		if !p.DBEstimate {
			t.Fatalf("project %s db_bytes must be labeled an estimate", p.ID)
		}
		if p.Retention.Override {
			t.Fatalf("project %s has no override configured", p.ID)
		}
	}
	if d.DBBytes <= 0 || d.DBBytesMethod == "" {
		t.Fatalf("whole-DB bytes must carry a method label: %d %q", d.DBBytes, d.DBBytesMethod)
	}
	if d.NextSweep == nil || !d.NextSweep.Estimate || d.NextSweep.At == "" {
		t.Fatalf("next_sweep estimate must be present and labeled: %+v", d.NextSweep)
	}

	// Project scope: same math scoped; ghost projects 404.
	if code, raw2 := e.get("/api/v1/admin/usage?scope=project&project=pa", adminToken); code != 200 {
		t.Fatalf("project view = %d: %s", code, truncate(raw2, 300))
	}
	if code, _ := e.get("/api/v1/admin/usage?scope=project&project=ghost", adminToken); code != 404 {
		t.Fatal("unknown project must 404")
	}
	if code, _ := e.get("/api/v1/admin/usage?scope=bogus", adminToken); code != 400 {
		t.Fatal("bad scope must 400")
	}

	// Every read is audited (A8): usage.read rows name the scope.
	code, raw = e.get("/api/v1/admin/audit?limit=50", adminToken)
	if code != 200 || !strings.Contains(raw, "usage.read") {
		t.Fatalf("usage reads must be audited (code=%d): %s", code, truncate(raw, 300))
	}
}

func TestUsageAPITrendFromSnapshots(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	// One snapshot write (the quota job's phase E) seeds the trend.
	if err := writeSnapshotsForTest(t, e); err != nil {
		t.Fatal(err)
	}
	code, raw := e.get("/api/v1/admin/usage?days=7", adminToken)
	if code != 200 {
		t.Fatalf("usage = %d", code)
	}
	var out struct {
		Data struct {
			BlobBytesAdditive bool `json:"blob_bytes_additive"`
			Trend             []struct {
				Day       string `json:"day"`
				BlobBytes int64  `json:"blob_bytes"`
			} `json:"trend"`
			Projects []struct {
				ID    string `json:"id"`
				Trend []struct {
					Day       string `json:"day"`
					BlobBytes int64  `json:"blob_bytes"`
				} `json:"trend"`
			} `json:"projects"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if out.Data.BlobBytesAdditive {
		t.Fatal("blob_bytes_additive must be false: per-project figures are non-additive (the label law rides every response)")
	}
	if len(out.Data.Trend) != 1 || out.Data.Trend[0].BlobBytes != 400 {
		t.Fatalf("org trend = %+v, want one point at 400", out.Data.Trend)
	}
	if len(out.Data.Projects) != 2 {
		t.Fatalf("projects = %d", len(out.Data.Projects))
	}
	for _, p := range out.Data.Projects {
		if len(p.Trend) != 1 || p.Trend[0].BlobBytes != 400 {
			t.Fatalf("project %s trend = %+v, want one point at 400", p.ID, p.Trend)
		}
	}
}

// TestUsageViewReadsRollupNotLedger (openspec add-usage-precompute): the
// view's open path serves the PRECOMPUTED rollup — ledger changes after
// the last rollup pass do NOT move the figures (as_of stamps them) —
// until the manual refresh verb recomputes from the live ledger.
func TestUsageViewReadsRollupNotLedger(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	if err := writeSnapshotsForTest(t, e); err != nil {
		t.Fatal(err)
	}
	// The ledger moves AFTER the rollup pass: a new 500-byte blob lands
	// on pa (refcount 1). The view must keep serving the rollup's world.
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	now := int64(1730000000000)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('new', 500, 500, 1, ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a-new', 'pa', 'L-pa', 'r-pa', 'new.bin', 'application/octet-stream', 500, 'new', 'blobs/new', ?)`, now)

	type envelope struct {
		Data struct {
			AsOf      int64 `json:"as_of"`
			BlobBytes int64 `json:"blob_bytes"`
			Projects  []struct {
				ID        string `json:"id"`
				BlobBytes int64  `json:"blob_bytes"`
			} `json:"projects"`
		} `json:"data"`
	}
	code, raw := e.get("/api/v1/admin/usage?scope=org", adminToken)
	if code != 200 {
		t.Fatalf("usage = %d: %s", code, truncate(raw, 300))
	}
	var got envelope
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatal(err)
	}
	if got.Data.BlobBytes != 400 {
		t.Fatalf("org blob_bytes = %d, want 400 — the view serves the ROLLUP, not the mutated ledger", got.Data.BlobBytes)
	}
	if got.Data.AsOf == 0 {
		t.Fatal("as_of must stamp the rollup's write (the freshness law)")
	}
	for _, p := range got.Data.Projects {
		if p.ID == "pa" && p.BlobBytes != 400 {
			t.Fatalf("pa blob_bytes = %d, want the rollup's 400 (the new blob waits for the next pass)", p.BlobBytes)
		}
	}

	// The refresh verb recomputes from the live ledger NOW: the union
	// grows to 900 (400 shared + 500 new — still one copy of 'shared'),
	// pa's card counts both its hashes, and the stamp advances.
	code, raw = e.post("/api/v1/admin/usage/refresh", adminToken, "")
	if code != 200 {
		t.Fatalf("refresh = %d: %s", code, truncate(raw, 300))
	}
	var fresh envelope
	if err := json.Unmarshal([]byte(raw), &fresh); err != nil {
		t.Fatal(err)
	}
	if fresh.Data.BlobBytes != 900 {
		t.Fatalf("refreshed org blob_bytes = %d, want 900 (the live union)", fresh.Data.BlobBytes)
	}
	if fresh.Data.AsOf == 0 || fresh.Data.AsOf < got.Data.AsOf {
		t.Fatalf("refreshed as_of = %d, must advance past %d", fresh.Data.AsOf, got.Data.AsOf)
	}
	for _, p := range fresh.Data.Projects {
		if p.ID == "pa" && p.BlobBytes != 900 {
			t.Fatalf("refreshed pa blob_bytes = %d, want 900 (shared + new)", p.BlobBytes)
		}
	}

	// The refresh answer is audited like every usage read (the after
	// payload is JSON-escaped INSIDE the audit list's `after` string).
	code, raw = e.get("/api/v1/admin/audit?limit=50", adminToken)
	if code != 200 || !strings.Contains(raw, `\"refresh\":true`) {
		t.Fatalf("refresh must be audited with its marker (code=%d): %s", code, truncate(raw, 300))
	}
}

// TestUsageViewLiveFallbackWhenNoRollup: no snapshot rows exist (fresh
// install, jobs never ran) — the read answers the LIVE world once with
// as_of 0 (the view renders "live"), never an empty rollup view.
func TestUsageViewLiveFallbackWhenNoRollup(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	// Deliberately NO writeSnapshotsForTest here.
	code, raw := e.get("/api/v1/admin/usage?scope=org", adminToken)
	if code != 200 {
		t.Fatalf("usage = %d: %s", code, truncate(raw, 300))
	}
	var out struct {
		Data struct {
			AsOf      int64 `json:"as_of"`
			BlobBytes int64 `json:"blob_bytes"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if out.Data.BlobBytes != 400 || out.Data.AsOf != 0 {
		t.Fatalf("fallback = blob %d as_of %d, want the live 400 with as_of 0", out.Data.BlobBytes, out.Data.AsOf)
	}
}

// TestUsageRefreshAuthBoundary: the refresh verb rides the SAME admin
// plane as the read — viewer wildcards never reach it, an explicit
// usage:read grant does (no new scope exists; derived data only).
func TestUsageRefreshAuthBoundary(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	viewer := e.mintKey(t, `{"name":"v","scopes":["read:*"]}`)
	if code, _ := e.post("/api/v1/admin/usage/refresh", viewer, ""); code != 403 {
		t.Fatalf("viewer refresh = %d, want 403 (usage is an admin resource)", code)
	}
	if code, _ := e.post("/api/v1/admin/usage/refresh", "", ""); code != 401 {
		t.Fatalf("anonymous refresh = %d, want 401", code)
	}
	usageKey := e.mintKey(t, `{"name":"u","scopes":["usage:read"]}`)
	if code, raw := e.post("/api/v1/admin/usage/refresh", usageKey, ""); code != 200 {
		t.Fatalf("usage:read refresh = %d: %s", code, truncate(raw, 300))
	}
	// The read's query contract validates the same way.
	if code, _ := e.post("/api/v1/admin/usage/refresh?days=bogus", usageKey, ""); code != 400 {
		t.Fatal("bad days must 400 on refresh too")
	}
}

func TestRunPinUnpinAPI(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	// The pa run is hidden: pinning must NOT un-hide it (pin ≠ un-hide).
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`UPDATE testruns SET hidden = 1, hidden_by = 'u', hidden_at = 1730000000000 WHERE id = 'L-pa'`)

	// A viewer key cannot pin (testruns:write is the management lane).
	viewer := e.mintKey(t, `{"name":"v","scopes":["read:*"],"projects":["pa"]}`)
	if code, _ := e.post("/api/v1/projects/pa/testruns/L-pa/pin", viewer, `{}`); code != 403 {
		t.Fatalf("viewer pin = %d, want 403", code)
	}
	// A maintainer can (testruns:write is in the maintainer bundle... an
	// explicit grant stands in for the role bundle at key level).
	maint := e.mintKey(t, `{"name":"m","scopes":["testruns:write"],"projects":["pa"]}`)

	code, raw := e.post("/api/v1/projects/pa/testruns/L-pa/pin", maint, `{"reason":"release evidence"}`)
	if code != 200 {
		t.Fatalf("pin = %d: %s", code, truncate(raw, 300))
	}
	var pinned, hidden int
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT pinned, hidden FROM testruns WHERE id = 'L-pa'`).Scan(&pinned, &hidden); err != nil {
		t.Fatal(err)
	}
	if pinned != 1 || hidden != 1 {
		t.Fatalf("pinned=%d hidden=%d — pin must never change visibility", pinned, hidden)
	}

	// Foreign project's run: 404, never a cross-project write.
	if code, _ := e.post("/api/v1/projects/pb/testruns/L-pa/pin", maint, `{}`); code != 404 {
		t.Fatalf("cross-project pin = %d, want 404", code)
	}
	// Ghost run: 404.
	if code, _ := e.post("/api/v1/projects/pa/testruns/ghost/pin", maint, `{}`); code != 404 {
		t.Fatalf("ghost pin = %d, want 404", code)
	}

	// Unpin clears it.
	if code, _ = e.post("/api/v1/projects/pa/testruns/L-pa/unpin", maint, `{}`); code != 200 {
		t.Fatalf("unpin = %d", code)
	}
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT pinned FROM testruns WHERE id = 'L-pa'`).Scan(&pinned); err != nil || pinned != 0 {
		t.Fatalf("pinned after unpin = %d (%v)", pinned, err)
	}

	// Both actions are audited.
	code, raw = e.get("/api/v1/admin/audit?limit=50", adminToken)
	if code != 200 || !strings.Contains(raw, "testrun.pin") || !strings.Contains(raw, "testrun.unpin") {
		t.Fatalf("pin/unpin must be audited (code=%d): %s", code, truncate(raw, 300))
	}
}

// TestRunPinEventIdTimeOrdered (fix-outbox-random-id-strand, P5): the pin
// route's testrun.pinned event carries a TIME-ORDERED outbox id — the live
// tail waters at the greatest id and never returns below it, so the random
// id the route used to mint silenced every later event on the SSE stream.
func TestRunPinEventIdTimeOrdered(t *testing.T) {
	t.Parallel()
	e := newObsEnv(t, nil)
	seedUsageWorld(t, e)
	maint := e.mintKey(t, `{"name":"m","scopes":["testruns:write"],"projects":["pa"]}`)

	before := time.Now().Add(-time.Minute).UnixMilli()
	if code, raw := e.post("/api/v1/projects/pa/testruns/L-pa/pin", maint, `{"reason":"release evidence"}`); code != 200 {
		t.Fatalf("pin = %d: %s", code, truncate(raw, 300))
	}
	after := time.Now().Add(time.Minute).UnixMilli()
	var id string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT id FROM event_outbox WHERE event_type = 'testrun.pinned' AND testrun_id = 'L-pa'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if len(id) != 32 || strings.ToLower(id) != id {
		t.Fatalf("pin event id %q is not 32 lower-case hex chars", id)
	}
	ms, err := strconv.ParseInt(id[:12], 16, 64)
	if err != nil {
		t.Fatalf("pin event id %q: prefix is not hex: %v", id, err)
	}
	if ms < before || ms > after {
		t.Fatalf("pin event id %q: prefix is not the request's millisecond (ms=%d, want [%d, %d])", id, ms, before, after)
	}
	if later := fmt.Sprintf("%012x%020x", uint64(time.Now().UnixMilli())+1, 1); later <= id {
		t.Fatalf("an id minted one millisecond after the pin sorts at or below it: %q vs %q — the pin would silence the live tail", later, id)
	}
}
