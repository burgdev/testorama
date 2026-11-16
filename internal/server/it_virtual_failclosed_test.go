// it_virtual_failclosed_test.go — the virtual-resolve fail-closed law
// (add-audit-fixes-3 finding 6, both halves):
//
//   - SERVER HALF: when the virtual resolver's store read FAILS, the
//     middleware answers the uniform 503 (virtual-resolution-
//     unavailable) — an unresolved id is never degraded to
//     real-project treatment (the pre-fix downgrade armed writes on
//     read-only virtual views through the real-project branch, which
//     is unconditionally true for OrgRole principals).
//   - INGEST HALF (task 8): a kind='virtual' project id reaching the
//     ingest lane is refused with the SAME pointed 400 the middleware's
//     read-only surface table gives — defense in depth behind the
//     resolver gate.
//
// The store-error injection is a mid-test DROP of virtual_project_defs
// (the resolver's kind lookup table): every resolution then errors —
// virtual AND real ids alike — and the whole project plane fails
// closed, exactly like the org-resolution gate's store failure.
package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// bootVirtualFailEnv boots a full server the test can reach by value
// (the cache invalidation seam needs the *Server, not just the test
// server). Modeled on bootSweepEnv; keys mode with the sweep operator
// token; the pre-auth IP cap off.
func bootVirtualFailEnv(t *testing.T) (*Server, *httptest.Server, *db.DB) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "vfc.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "vfc.db"),
		StorageURL:   "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio: 0.90, AutoCreateProjects: true,
		AuthMode: config.AuthKeys, AdminToken: sweepAdminToken,
		KeyPepper: "vfc-pepper", RateReadPerMin: 100000, RateIngestPerMin: 100000,
		Limits: config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	return srv, ts, d
}

// vfcFire issues one authenticated request against the boot's server.
func vfcFire(t *testing.T, ts *httptest.Server, method, path, body string) (int, string) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, ts.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// TestVirtualResolveFailsClosed is finding 6's server half: the
// control leg (uniform 400 on a healthy resolver), the injected
// store-failure leg (uniform 503 — never real-project treatment, never
// a write-through), and the real-project control that survives.
func TestVirtualResolveFailsClosed(t *testing.T) {
	t.Parallel()
	srv, ts, d := bootVirtualFailEnv(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	for _, p := range []string{"vfc-a", "vfc-b"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, ?)`),
			p, model.DefaultOrgID, p, p, now); err != nil {
			t.Fatal(err)
		}
	}
	st, body := vfcFire(t, ts, http.MethodPost, "/api/v1/admin/virtual-projects",
		`{"name":"VfcCombo","members":["vfc-a","vfc-b"]}`)
	if st != http.StatusCreated {
		t.Fatalf("create virtual project: %d %s", st, body)
	}
	var created map[string]any
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	vp, _ := created["data"].(map[string]any)["id"].(string)
	if vp == "" {
		t.Fatalf("create response: %s", body)
	}

	// CONTROL (healthy resolver): the write lane answers the UNIFORM
	// pointed 400 — the read-only virtual surface.
	if st, body := vfcFire(t, ts, http.MethodPost, "/api/v1/projects/"+vp+"/testruns",
		`{"external_ref":"x"}`); st != http.StatusBadRequest || !strings.Contains(body, "virtual-project-readonly") {
		t.Fatalf("control write on the virtual id: (%d, %s), want the uniform virtual-project-readonly 400", st, body)
	}

	// INJECT the resolver store failure: drop the kind-lookup table and
	// drop the cache's memoized entry, so the next resolution hits the
	// store and errors.
	if _, err := d.Write.ExecContext(ctx, `DROP TABLE virtual_project_defs`); err != nil {
		t.Fatalf("inject store failure: %v", err)
	}
	srv.invalidateVirtual(vp)

	// THE LAW: the same write on the SAME id now answers the uniform
	// 503 — never real-project treatment (pre-fix: the write reached
	// the ingest lane), never a silent 201.
	if st, body := vfcFire(t, ts, http.MethodPost, "/api/v1/projects/"+vp+"/testruns",
		`{"external_ref":"x"}`); st != http.StatusServiceUnavailable ||
		!strings.Contains(body, "virtual-resolution-unavailable") {
		t.Fatalf("write under resolver failure: (%d, %s), want the fail-closed virtual-resolution-unavailable 503", st, body)
	}
	// Reads fail closed identically (no data-plane degradation either).
	if st, body := vfcFire(t, ts, http.MethodGet, "/api/v1/projects/"+vp+"/testruns", ""); st != http.StatusServiceUnavailable {
		t.Fatalf("read under resolver failure: (%d, %s), want the same fail-closed 503", st, body)
	}
	// A REAL project id fails closed too under the store failure (the
	// kind lookup rides the same table — the whole plane refuses, the
	// posture of the org-resolution gate).
	if st, _ := vfcFire(t, ts, http.MethodPost, "/api/v1/projects/vfc-a/testruns",
		`{"external_ref":"x"}`); st != http.StatusServiceUnavailable {
		t.Fatalf("real-project write under resolver failure: %d, want the fail-closed 503 (never fail-open)", st)
	}

	// No write landed on the virtual view row while the resolver errored.
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE project_id = ?`), vp).Scan(&n); err != nil || n != 0 {
		t.Fatalf("testruns on the virtual view under failure: %d (err %v) — the write-through must not land", n, err)
	}
}

// TestVirtualIngestLaneRefusal is finding 6's ingest half (task 8):
// the ingest service refuses a kind='virtual' project id ITSELF — the
// uniform pointed 400, the same code the middleware gives — so the
// defense holds even on a path the middleware's arming missed.
func TestVirtualIngestLaneRefusal(t *testing.T) {
	t.Parallel()
	_, ts, d := bootVirtualFailEnv(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	for _, p := range []string{"vfc-a", "vfc-b"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, ?)`),
			p, model.DefaultOrgID, p, p, now); err != nil {
			t.Fatal(err)
		}
	}
	st, body := vfcFire(t, ts, http.MethodPost, "/api/v1/admin/virtual-projects",
		`{"name":"VfcIngest","members":["vfc-a","vfc-b"]}`)
	if st != http.StatusCreated {
		t.Fatalf("create virtual project: %d %s", st, body)
	}
	var created map[string]any
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	vp, _ := created["data"].(map[string]any)["id"].(string)

	// The wire gate still fires first (control: uniform 400).
	if st, body := vfcFire(t, ts, http.MethodPost, "/api/v1/projects/"+vp+"/testruns",
		`{"external_ref":"x"}`); st != http.StatusBadRequest || !strings.Contains(body, "virtual-project-readonly") {
		t.Fatalf("wire gate: (%d, %s), want the virtual-project-readonly 400", st, body)
	}

	// The INGEST LANE, called directly (the middleware is not in the
	// way): the same pointed refusal — never a run row on the view.
	dir := t.TempDir()
	vst, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(d, vst, ingest.Options{AutoCreateProjects: true})
	_, _, aerr := svc.CreateTestRun(ctx, model.DefaultOrgID, vp, "vfc-ref", "", nil, "", "")
	if aerr == nil || aerr.Status != http.StatusBadRequest || aerr.Code != "virtual-project-readonly" {
		t.Fatalf("ingest lane CreateTestRun on the virtual id = %v, want the uniform virtual-project-readonly 400", aerr)
	}
	_, aerr2 := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: vp, ExternalRef: "vfc-ref",
		Files: []ingest.FileInput{{Name: "res.json", Content: []byte(`{"name":"x","status":"passed"}`)}},
	})
	if aerr2 == nil || aerr2.Status != http.StatusBadRequest || aerr2.Code != "virtual-project-readonly" {
		t.Fatalf("ingest lane IngestBatch on the virtual id = %v, want the uniform virtual-project-readonly 400", aerr2)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE project_id = ?`), vp).Scan(&n); err != nil || n != 0 {
		t.Fatalf("testruns on the virtual view: %d (err %v)", n, err)
	}
}
