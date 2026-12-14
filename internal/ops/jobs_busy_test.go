package ops

// jobs_busy_test.go — B5-04 (the Block 5 judgment's must): background
// jobs on the write pool (state-snapshot, analytics rollup) failed
// SQLITE_BUSY under the 8-parallel upload burst (block-5-evidence §2.3:
// "job failed job=state-snapshot … database is locked"). Lock contention
// against ingest is NORMAL for jobs — the registry must retry BUSY in
// place and record a distinct `busy` outcome (the next tick retries
// naturally), never paging an operator with `error`.

import (
	"context"
	"database/sql"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// busyPair opens the ops DB plus a foreign writer and produces one REAL
// SQLITE_BUSY error (the ingest tests' captureBusy517 mechanics: a stale
// read snapshot a foreign commit invalidates, no string lookalikes). The
// database is a copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 6: the second connection opens on the
// copy's path), and the foreign writer opens on the same path.
func busyPair(t *testing.T) (*db.DB, error) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	path := dbtemplate.Copy(t, dir, "jobs.db")
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	foreign, err := sql.Open("sqlite", "file:"+path+
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(2000)&_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatalf("foreign open: %v", err)
	}
	t.Cleanup(func() { _ = foreign.Close() })

	tx, err := d.Read.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("deferred begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&one); err != nil {
		t.Fatalf("snapshot read: %v", err)
	}
	ftx, ferr := foreign.BeginTx(ctx, nil)
	if ferr != nil {
		t.Fatalf("foreign begin: %v", ferr)
	}
	if _, ferr = ftx.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('f', 'f', 1)`); ferr != nil {
		t.Fatalf("foreign write: %v", ferr)
	}
	if ferr = ftx.Commit(); ferr != nil {
		t.Fatalf("foreign commit: %v", ferr)
	}
	_, werr := tx.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('v', 'v', 1)`)
	if werr == nil || !db.IsSQLiteBusy(werr) {
		t.Fatalf("harness: expected a busy-class write error, got %v", werr)
	}
	return d, werr
}

// TestJobRunRetriesBusyInPlace: one transient BUSY inside a job pass
// retries within the same RunOnce (the lease + heartbeat still own it)
// and the pass converges — outcome ok, no error surfaced.
func TestJobRunRetriesBusyInPlace(t *testing.T) {
	d, busyErr := busyPair(t)
	reg := NewRegistry(d, RegistryOptions{LeaseTTL: time.Minute})
	var calls atomic.Int32
	if err := reg.Register(Job{Name: "busy-once", Run: func(context.Context) (map[string]any, error) {
		if calls.Add(1) == 1 {
			return nil, busyErr
		}
		return map[string]any{"n": 1}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.RunOnce(context.Background(), "busy-once"); err != nil {
		t.Fatalf("RunOnce with one transient BUSY = %v — jobs must retry busy in place", err)
	}
	if got := calls.Load(); got < 2 {
		t.Fatalf("job calls = %d, want ≥2 (one busy retry)", got)
	}
}

// TestJobBusyOutcomeIsNotError: residual BUSY (retry budget spent) is
// recorded with outcome `busy` — a warn-class state the next tick
// retries — never outcome `error` (operators do not page on lock
// contention), while the run still returns the busy error to the caller.
func TestJobBusyOutcomeIsNotError(t *testing.T) {
	d, busyErr := busyPair(t)
	m := obs.NewMetrics(nil, 0)
	reg := NewRegistry(d, RegistryOptions{LeaseTTL: time.Minute, Metrics: m})
	if err := reg.Register(Job{Name: "busy-always", Run: func(context.Context) (map[string]any, error) {
		return nil, busyErr
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.RunOnce(context.Background(), "busy-always"); !db.IsSQLiteBusy(err) {
		t.Fatalf("RunOnce err = %v, want the busy error surfaced to the caller", err)
	}
	if got := jobOutcomeCount(t, m, "busy-always", "busy"); got != 1 {
		t.Fatalf("job_finished_total{outcome=busy} = %d, want 1 (the honest outcome label)", got)
	}
	if got := jobOutcomeCount(t, m, "busy-always", "error"); got != 0 {
		t.Fatalf("job_finished_total{outcome=error} = %d, want 0 — busy is not an error", got)
	}
}

// jobOutcomeCount reads testorama_job_finished_total{job,outcome} off
// the scrape surface (the TestJobFinishedMetrics gather pattern).
func jobOutcomeCount(t *testing.T, m *obs.Metrics, job, outcome string) int {
	t.Helper()
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		if f.GetName() != "testorama_job_finished_total" {
			continue
		}
		for _, mm := range f.GetMetric() {
			jobL, outL := "", ""
			for _, lp := range mm.GetLabel() {
				switch lp.GetName() {
				case "job":
					jobL = lp.GetValue()
				case "outcome":
					outL = lp.GetValue()
				}
			}
			if jobL == job && outL == outcome {
				return int(mm.GetCounter().GetValue())
			}
		}
	}
	return 0
}
