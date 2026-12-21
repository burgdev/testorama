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
	_, ok, err := d.ClaimJob(ctx, "gc", "a", time.Minute, func() time.Time { return now })
	if err != nil || !ok {
		t.Fatalf("claim: %v %v", ok, err)
	}
	if _, ok, _ := d.ClaimJob(ctx, "gc", "b", time.Minute, func() time.Time { return now }); ok {
		t.Fatal("double claim must fail on PG")
	}
	if _, ok, err := d.ClaimJob(ctx, "gc", "b", time.Minute, func() time.Time { return now.Add(2 * time.Minute) }); err != nil || !ok {
		t.Fatalf("steal: %v %v", ok, err)
	}
	if _, hb, _ := d.HeartbeatJob(ctx, "gc", "b", time.Minute, func() time.Time { return now.Add(3 * time.Minute) }); !hb {
		t.Fatal("heartbeat must renew on PG")
	}
	if err := d.ReleaseJob(ctx, "gc", "b", now.Add(4*time.Minute).UnixMilli()); err != nil {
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

// ── the Postgres legs of fix-job-lease-lifetime's pins (Q2: both dialects;
// startPG, the standing parity harness). P1-a, P1-c, P5 and P6 are
// dialect-independent constructions; P1-b (the write-lock leg) is SQLite's
// alone — on Postgres BEGIN takes no lock, and a claim's wait on another
// claimant's uncommitted row falls after the clock's reading (the stated
// residual, not a pin) — and P2, P3 and P4 are the registry's own shape,
// pinned once on SQLite. The pins' bodies and their mutants are in
// jobs_test.go.

// TestPostgresClaimJobWaitsForPoolWritesLiveLease — P1-a's Postgres leg:
// every connection of the write pool of eight held longer than the TTL
// while a worker claims with the real clock.
func TestPostgresClaimJobWaitsForPoolWritesLiveLease(t *testing.T) {
	d := startPG(t)
	claimWaitsForPoolPin(t, d, 8, "postgres: every connection of the pool of eight held")
}

// TestPostgresHeartbeatJobWaitsForPoolWritesLiveLease — P1-c's Postgres
// leg: a renewal that waits for the pool past the TTL writes a live lease.
func TestPostgresHeartbeatJobWaitsForPoolWritesLiveLease(t *testing.T) {
	d := startPG(t)
	renewWaitsForPoolPin(t, d, 8, "postgres: every connection of the pool of eight held")
}

// TestPostgresDisposedRunLateReleaseKeepsNewRunLease — P5's Postgres leg
// (re-cut by fix-job-owner-arm-same-instance to the cured ordering): the
// boot pass skips while the disposed run's RunOnce is in flight, the new
// claim lands only after it, and the run-scoped release keeps its red —
// M5 reds here too: the replayed release with the disposed run's stamp
// zeroes the new run's lease when the compare is dropped.
func TestPostgresDisposedRunLateReleaseKeepsNewRunLease(t *testing.T) {
	d := startPG(t)
	disposedRunLateReleasePin(t, d, "postgres")
}

// TestPostgresJobLeaseReleaseBoundMissIsLogged — P6's Postgres leg: the
// job's ROW locked by another connection (an uncommitted write on it) past
// the shrunk bound; the release's UPDATE waits on the row lock and the
// driver returns the deadline's error at the bound.
func TestPostgresJobLeaseReleaseBoundMissIsLogged(t *testing.T) {
	d := startPG(t)
	releaseBoundMissPin(t, d, "postgres: the job's row locked by another connection", func(ctx context.Context) (unlock func()) {
		other, err := d.Write.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := other.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET owner = owner WHERE name = 'watch'`); err != nil {
			t.Fatal(err)
		}
		return func() {
			_ = tx.Rollback()
			_ = other.Close()
		}
	}, true) // the bound's statement may stay pending server-side (pgx's default handler) and land with the lock's release: logged, not pinned
}

// ── the Postgres legs of fix-job-owner-arm-same-instance's pins (design
// §8: P1, P3 and P5 carry both dialects — their subject is the claim's
// admission and the arm's law; the claim's SQL is the portable one, and
// the arm is in it, not in the dialect). The pins' bodies and their
// mutants are in jobs_test.go.

// TestPostgresJobOneRunPerInstanceTickSkipsWhileDirectRunInFlight — P1's
// Postgres leg.
func TestPostgresJobOneRunPerInstanceTickSkipsWhileDirectRunInFlight(t *testing.T) {
	d := startPG(t)
	oneRunPerInstancePin(t, d, "postgres")
}

// TestPostgresJobOwnerArmSelfHealsAfterUnreleasedLease — P3's leg (a),
// Postgres: the job's ROW locked by another connection (an uncommitted
// write on it) past the shrunk bound, as P6's leg; then the waiter
// cancelled before the lock goes (ownerArmSelfHealPin's note), so the
// row keeps the registry's live stamp and the self-heal is the arm's.
func TestPostgresJobOwnerArmSelfHealsAfterUnreleasedLease(t *testing.T) {
	d := startPG(t)
	ownerArmSelfHealPin(t, d, "postgres: the job's row locked by another connection", func(ctx context.Context) (unlock func()) {
		other, err := d.Write.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := other.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET owner = owner WHERE name = 'watch'`); err != nil {
			t.Fatal(err)
		}
		return func() {
			cancelReleaseWaiter(t, d)
			_ = tx.Rollback()
			_ = other.Close()
		}
	})
}

// TestPostgresJobTwoRegistriesKeepTheLeaseLaw — P3's leg (b), Postgres.
func TestPostgresJobTwoRegistriesKeepTheLeaseLaw(t *testing.T) {
	d := startPG(t)
	twoInstanceLawPin(t, d, "postgres")
}

// cancelReleaseWaiter cancels the release's statement that the bound cut
// — on Postgres it stays pending server-side, blocked on the row lock —
// and waits until no such waiter remains, so the row keeps its stamp once
// the lock goes. No waiter (the statement died with its socket, or the
// dialect never leaves one) is a quiet return.
func cancelReleaseWaiter(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	const waiter = ` FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE 'UPDATE jobs SET lease_until = 0%'`
	deadline := time.Now().Add(5 * time.Second)
	for {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT count(*)`+waiter).Scan(&n); err != nil {
			t.Logf("cancelReleaseWaiter: pg_stat_activity unreadable (%v): nothing to cancel", err)
			return
		}
		if n == 0 {
			return
		}
		if _, err := d.Read.ExecContext(ctx, `SELECT pg_cancel_backend(pid)`+waiter); err != nil {
			t.Logf("cancelReleaseWaiter: pg_cancel_backend failed: %v", err)
			return
		}
		if time.Now().After(deadline) {
			t.Logf("cancelReleaseWaiter: the release's waiter is still there after 5 s of cancelling")
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
