package ops

// oneshot_test.go — the jobs one-shot pass specs (openspec
// add-serverless-deploy task 4b): the advisory-lock overlap guard
// (Postgres: a held lock skips cleanly; SQLite: the guard is a no-op and
// the job leases carry the guarantee), migrations run inside the
// guarded section, and the pass runs the recurring registry set with a
// summary per job.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// sqlitePass boots a migrated-free sqlite DB pair for the pass (the pass
// itself migrates — that is part of what is under test).
func sqlitePassDB(t *testing.T) (*db.DB, storage.Storage, *config.Config) {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(dir, "pass.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	return d, st, &config.Config{}
}

func TestRunOneShotPassSQLite(t *testing.T) {
	d, st, cfg := sqlitePassDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := RunOneShotPass(ctx, cfg, d, st, nil)
	if err != nil {
		t.Fatalf("pass: %v (res %+v)", err, res)
	}
	if res.Skipped != "" {
		t.Fatalf("sqlite pass must never skip (no advisory guard): %q", res.Skipped)
	}
	if !res.Migrated {
		t.Errorf("migrated flag false — the pass migrates first")
	}
	if len(res.Jobs) != len(OneShotJobs) {
		t.Fatalf("job summaries: %d, want %d (%v)", len(res.Jobs), len(OneShotJobs), res.Jobs)
	}
	for i, want := range OneShotJobs {
		if got := res.Jobs[i]["job"]; got != want {
			t.Errorf("job %d: %v, want %q", i, got, want)
		}
		if outcome := res.Jobs[i]["outcome"]; outcome != "ok" {
			t.Errorf("job %s outcome %v", want, outcome)
		}
	}
	// The schema actually landed (the pass was the deploy step).
	if v, err := latestAppliedMigration(ctx, d); err != nil || v <= 0 {
		t.Errorf("migrations not applied by the pass: version=%d err=%v", v, err)
	}
}

// latestAppliedMigration reads the goose high-water mark.
func latestAppliedMigration(ctx context.Context, d *db.DB) (int, error) {
	var v int64
	err := d.Read.QueryRowContext(ctx,
		`SELECT MAX(version_id) FROM goose_db_version WHERE is_applied = 1`).Scan(&v)
	return int(v), err
}

func TestAdvisoryPassLockOverlapPG(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — advisory-lock PG parity skipped: %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)

	// A first caller holds the lock on its OWN dedicated connection (a
	// pass in flight — cron fired mid-pass).
	release, free, err := AcquireAdvisoryPass(ctx, d)
	if err != nil || !free {
		t.Fatalf("first acquire: free=%v err=%v", free, err)
	}
	// The second caller (the racing scheduler) must see it held…
	_, free2, err := AcquireAdvisoryPass(ctx, d)
	if err != nil {
		t.Fatalf("second acquire: %v", err)
	}
	if free2 {
		t.Fatalf("second acquire succeeded while the first held the lock — the overlap guard is broken")
	}
	// …and a full one-shot pass under the held lock skips cleanly
	// (exit-0 semantics: idempotent maintenance never needs to pile up).
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	res, perr := RunOneShotPass(pctx, &config.Config{}, d, st, nil)
	if perr != nil {
		t.Fatalf("pass under held lock: %v", perr)
	}
	if res.Skipped == "" {
		t.Fatalf("pass ran while the advisory lock was held — the overlap guard is broken (res %+v)", res)
	}
	if len(res.Jobs) != 0 {
		t.Errorf("skipped pass must run no jobs (got %v)", res.Jobs)
	}
	// Releasing lets the next pass through.
	release()
	res2, perr2 := RunOneShotPass(pctx, &config.Config{}, d, st, nil)
	if perr2 != nil {
		t.Fatalf("pass after release: %v", perr2)
	}
	if res2.Skipped != "" || !res2.Migrated {
		t.Fatalf("pass after release: %+v (want a full pass)", res2)
	}
	if len(res2.Jobs) != len(OneShotJobs) {
		t.Errorf("job summaries after release: %d", len(res2.Jobs))
	}
}

// TestAdvisoryPassLockSQLiteNoop: the guard is a no-op on non-Postgres
// dialects (always free, empty release) — the file DB's own write
// discipline plus the job leases carry the guarantee there.
func TestAdvisoryPassLockSQLiteNoop(t *testing.T) {
	d, _, _ := sqlitePassDB(t)
	release, free, err := AcquireAdvisoryPass(context.Background(), d)
	if err != nil || !free {
		t.Fatalf("sqlite acquire: free=%v err=%v", free, err)
	}
	release() // must not panic
	// And still acquirable after the noop release.
	_, free2, _ := AcquireAdvisoryPass(context.Background(), d)
	if !free2 {
		t.Errorf("sqlite re-acquire after noop release: not free")
	}
}
