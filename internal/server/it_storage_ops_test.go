// Roles split (spec 09 T2): TESTORAMA_ROLES=api serves HTTP but runs no
// jobs; worker runs the job registry but does not serve; all (default)
// does both. The serve command gates its HTTP listener on the same config
// helpers (worker-only never binds).
package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// bootRoleServer builds a full server with the given role and a cancellable
// jobs context.
func bootRoleServer(t *testing.T, role string) (*server.Server, *db.DB, context.CancelFunc) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "roles.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() }) // the env's database, closed when the test ends: nothing is read back after it, the error has no meaning
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "roles.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		AutoCreateProjects: true, Roles: role,
		Limits: config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20, MaxMultipartParts: 100, ZipBombFactor: 10},
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	jobsCtx, cancel := context.WithCancel(context.Background())
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{JobsCtx: jobsCtx})
	// Cancel first, then Close (the plugin plane, the tus pool and the
	// base-context loops end with the env, fix-env-planes-close); the db
	// closes last (its cleanup is registered above). Close ends the jobs
	// registry's DERIVED context too (add-full-server-close R-F3: it rides
	// a child of JobsCtx and of the server's own lifecycle, whichever ends
	// first — never JobsCtx itself) — the cancel first is still the lawful
	// order (the listener, the server, then the database; the cancel is the
	// env's own step before them). The cancel returned to the caller is the
	// same function, idempotent.
	t.Cleanup(func() { cancel(); srv.Close() })
	return srv, d, cancel
}

func TestRolesSplit(t *testing.T) {
	t.Parallel()
	// Config helpers (the serve gate reads the same pair).
	if !config.ServesHTTP(config.RoleAPI) || config.RunsJobs(config.RoleAPI) {
		t.Fatal("api must serve HTTP only")
	}
	if config.ServesHTTP(config.RoleWorker) || !config.RunsJobs(config.RoleWorker) {
		t.Fatal("worker must run jobs only")
	}
	if !config.ServesHTTP(config.RoleAll) || !config.RunsJobs(config.RoleAll) {
		t.Fatal("all must do both")
	}
	for _, bad := range []string{"bogus", "", "api,worker"} {
		if config.ValidRole(bad) {
			t.Fatalf("%q must not be a valid role", bad)
		}
	}

	// api-only process: full HTTP surface, no registry.
	apiSrv, apiDB, apiCancel := bootRoleServer(t, config.RoleAPI)
	defer apiCancel()
	if apiSrv.RunsJobs() {
		t.Fatal("api-only server must not run jobs")
	}
	if apiSrv.Jobs() != nil {
		t.Fatal("api-only server must not hold a registry")
	}
	if code := doReq(t, apiSrv, "GET", "/api/v1/health"); code != http.StatusOK {
		t.Fatalf("api-only server must serve HTTP, health = %d", code)
	}
	time.Sleep(300 * time.Millisecond) // RunOnStart stagger is 5s; nothing may fire even then
	rows, err := apiDB.ListJobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("api-only process must leave the jobs table untouched, got %d rows", len(rows))
	}

	// worker-only process: registry present, HTTP handler not the product
	// (serve never binds — see the Roles gate in cmd/testorama/serve.go).
	wSrv, wDB, wCancel := bootRoleServer(t, config.RoleWorker)
	defer wCancel()
	if !wSrv.RunsJobs() || wSrv.Jobs() == nil {
		t.Fatal("worker-only server must run the job registry")
	}
	// The worker's one-shot run claims, executes and records.
	summary, err := wSrv.Jobs().RunOnce(context.Background(), ops.JobAuditPrune)
	if err != nil {
		t.Fatalf("worker one-shot: %v", err)
	}
	if summary["outcome"] != "ok" {
		t.Fatalf("summary: %+v", summary)
	}
	rows, err = wDB.ListJobs(context.Background())
	if err != nil || len(rows) != 1 || rows[0].Name != ops.JobAuditPrune || rows[0].Runs != 1 {
		t.Fatalf("worker lease row: %+v %v", rows, err)
	}
	// The scheduled loop is live too (auditable via the registry): the
	// registry's RunOnStart slots stagger (analytics-rollup 5s, audit-
	// prune 15s, milestone-pull 25s...), so the deadline must cover the
	// slot, not the old single-job 5s stagger — and OTHER jobs' boot
	// passes seed their own rows over the window, so the audit-prune row
	// is found BY NAME, never by row count.
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		rows, err := wDB.ListJobs(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.Name == ops.JobAuditPrune && r.Runs >= 2 {
				return // boot pass fired
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("worker's scheduled boot pass never ran (RunOnStart)")
}

// Default (all) keeps the single-box behavior: serving + jobs.
func TestRolesDefaultRunsJobs(t *testing.T) {
	t.Parallel()
	srv, _, cancel := bootRoleServer(t, "")
	defer cancel()
	if !srv.RunsJobs() {
		t.Fatal("default role must run jobs (single-box: serve does everything)")
	}
}

func doReq(t *testing.T, srv *server.Server, method, path string) int {
	t.Helper()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	req, err := http.NewRequest(method, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
