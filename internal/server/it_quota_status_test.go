// /api/v1/status storage-usage fields (openspec add-storage-quotas): the
// status endpoint reports ledger-derived usage + quota state (status:read
// scope; zero storage-backend calls). Quota limits resolve env > config
// dir exactly like the quota job; a zero/off quota still reports usage.
package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatusStorageUsageFields(t *testing.T) {
	// Env-set global quota (env wins over any config dir — none here).
	t.Setenv("TESTORAMA_QUOTA_GLOBAL_BYTES", "1000")
	srv, d, cancel := bootRoleServer(t, "all")
	defer cancel()
	ctx := t.Context()

	// Seed one project with a live blob (400B) and one tombstoned hash
	// (500B — tombstones stop counting the moment they land).
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	now := int64(1730000000000)
	exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES ('L1', 'p1', 'l', 'finished', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	      VALUES ('c1', 'p1', 'k1', 'full-name-hash', 's.x', 'x', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
	      VALUES (abs(random()), 'r1', 'L1', 'p1', 'c1', 'f.json', 1, 'passed', ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a1', 'p1', 'L1', 'r1', 'live.bin', 'text/plain', 400, 'h-live', 'blobs/h-live', ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at, deleted_at)
	      VALUES (abs(random()), 'a2', 'p1', 'L1', 'r1', 'gone.bin', 'text/plain', 500, 'h-gone', 'blobs/h-gone', ?, ?)`, now, now)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h-live', 400, 400, 1, ?)`, now)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h-gone', 500, 500, 0, ?)`, now)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := ts.Client().Get(ts.URL + "/api/v1/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var out struct {
		Data struct {
			StorageUsage struct {
				GlobalBytes int64    `json:"global_bytes"`
				QuotaBytes  int64    `json:"quota_bytes"`
				Pct         *float64 `json:"pct"`
				Projects    []struct {
					ID          string   `json:"id"`
					Used        int64    `json:"used"`
					Quota       *int64   `json:"quota"`
					Pct         *float64 `json:"pct"`
					OverSoft    bool     `json:"over_soft"`
					Unreachable bool     `json:"quota_unreachable"`
				} `json:"projects"`
			} `json:"storage_usage"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	u := out.Data.StorageUsage
	if u.GlobalBytes != 400 {
		t.Errorf("global_bytes = %d, want 400 (live blob only; tombstoned hash uncounted)", u.GlobalBytes)
	}
	if u.QuotaBytes != 1000 {
		t.Errorf("quota_bytes = %d, want 1000 (env)", u.QuotaBytes)
	}
	if u.Pct == nil || *u.Pct != 0.4 {
		t.Errorf("pct = %v, want 0.4", u.Pct)
	}
	if len(u.Projects) != 1 || u.Projects[0].ID != "p1" || u.Projects[0].Used != 400 {
		t.Fatalf("projects = %+v, want one p1 row with used 400", u.Projects)
	}
	p := u.Projects[0]
	if p.Quota != nil || p.Pct != nil {
		t.Errorf("per-project quota/pct = %v/%v, want null/null (no explicit per-project ceiling)", p.Quota, p.Pct)
	}
	if p.OverSoft || p.Unreachable {
		t.Errorf("over_soft/unreachable = %v/%v, want false/false before any quota run", p.OverSoft, p.Unreachable)
	}
}

func TestStatusStorageUsageQuotaOff(t *testing.T) {
	// Default: quota off — usage still reported, pct null, nothing enforced.
	srv, d, cancel := bootRoleServer(t, "all")
	defer cancel()
	ctx := t.Context()
	now := int64(1730000000000)
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h', 10, 10, 1, ?)`, now); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := ts.Client().Get(ts.URL + "/api/v1/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Data struct {
			StorageUsage struct {
				GlobalBytes int64    `json:"global_bytes"`
				QuotaBytes  int64    `json:"quota_bytes"`
				Pct         *float64 `json:"pct"`
			} `json:"storage_usage"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Data.StorageUsage.GlobalBytes != 10 || out.Data.StorageUsage.QuotaBytes != 0 {
		t.Errorf("usage = %+v, want global 10 / quota 0 (off by default)", out.Data.StorageUsage)
	}
	if out.Data.StorageUsage.Pct != nil {
		t.Errorf("pct = %v, want null when the quota is off", out.Data.StorageUsage.Pct)
	}
}
