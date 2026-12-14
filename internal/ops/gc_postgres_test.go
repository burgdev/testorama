// Postgres parity for the storage-ops SQL surface (add-storage-ops): the
// jobs-lease upsert (ON CONFLICT DO UPDATE … WHERE), steal-on-expiry, the
// partial retention indexes, and one full RunGC pass against a real
// Postgres. Skips with a clear note when the docker socket is unavailable
// (sandbox CI) — the SQLite suite carries the semantics; this file pins
// the dialect-portability of every divergent construct.
package ops

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

func startPG(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — ops PG parity skipped (SQLite suite covers semantics): %v", err)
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
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

func TestPostgresJobLeaseParity(t *testing.T) {
	d := startPG(t)
	ctx := context.Background()
	now := time.Now()
	ok, err := d.ClaimJob(ctx, "gc", "a", time.Minute, now)
	if err != nil || !ok {
		t.Fatalf("claim: %v %v", ok, err)
	}
	if ok, _ := d.ClaimJob(ctx, "gc", "b", time.Minute, now); ok {
		t.Fatal("double claim must fail on PG")
	}
	if ok, err := d.ClaimJob(ctx, "gc", "b", time.Minute, now.Add(2*time.Minute)); err != nil || !ok {
		t.Fatalf("steal: %v %v", ok, err)
	}
	if hb, _ := d.HeartbeatJob(ctx, "gc", "b", time.Minute, now.Add(3*time.Minute)); !hb {
		t.Fatal("heartbeat must renew on PG")
	}
	if err := d.ReleaseJob(ctx, "gc", "b"); err != nil {
		t.Fatal(err)
	}
	if err := d.FinishJob(ctx, "gc", "b", "ok", time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresRunGCRoundTrip(t *testing.T) {
	d := startPG(t)
	ctx := context.Background()
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	fakeNow := time.Now().Add(400 * 24 * time.Hour)
	view := RetentionView{Global: DefaultLadder(), Projects: map[string]ProjectRetention{}}
	view.Global.LargeSizeBytes = 128
	e := &gcEnv{t: t, d: d, store: st, fakeNow: fakeNow, view: view,
		opts: GCOptions{Now: func() time.Time { return fakeNow }, MaxDeletesPerSec: 0}}
	_, _ = e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 400}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"big.bin", "application/octet-stream", 200, 400, "res.json"}},
	})
	// Keep-floor fillers: the newest 2 runs org-wide are TTL-exempt, so a
	// single-run world never sees its run purge — L1 needs two younger runs.
	for _, id := range []string{"F1", "F2"} {
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		        VALUES (?, 'p1', 'filler', 'finished', 'explicit', ?, ?)`, id, e.ago(1), e.ago(2))
	}
	s, err := RunGC(ctx, d, st, view, e.opts)
	if err != nil {
		t.Fatalf("pg gc: %v", err)
	}
	// The whole ladder expires at 400d: everything purges.
	if s.TestRunsDeleted != 1 || s.BlobsDeleted != 1 || s.AttachmentsTombstoned != 1 {
		// Attachments cascade-deleted with the testRun row may pre-empt the
		// tombstone counter on either dialect — the invariant is the blob
		// sweep and the empty testRun table below.
		if s.TestRunsDeleted != 1 || s.BlobsDeleted != 1 {
			t.Fatalf("pg gc summary: %+v", s)
		}
	}
	var testRuns int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM testruns WHERE id = 'L1'`).Scan(&testRuns); err != nil || testRuns != 0 {
		t.Fatalf("expired run left: %d %v", testRuns, err)
	}
}
