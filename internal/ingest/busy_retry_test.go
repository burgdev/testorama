package ingest

// busy_retry_test.go — the batch-seam lock-contention retry (locked-517
// incident): the retry loop restarts an idempotent batch commit while the
// error classifies as SQLITE_BUSY (including the 517 snapshot form), the
// end-to-end ingest waits out a foreign writer holding the SQLite write
// lock instead of surfacing a 500, and non-contention errors pass through
// after exactly one attempt.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// captureBusy517 produces a REAL driver busy error (SQLITE_BUSY_SNAPSHOT,
// 517) using the incident's mechanics: a deferred read transaction whose
// snapshot a second connection invalidates. The ingest tests reuse this
// as an authentic *sqlite.Error for the retry classifier — no string
// lookalikes.
func captureBusy517(t *testing.T, victim, foreign *sql.DB) error {
	t.Helper()
	ctx := context.Background()
	tx, err := victim.BeginTx(ctx, nil)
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
	return werr
}

// busyRetryDBs hands back the service's database and a second, foreign
// connection on the same file: a copy of the template the binary migrated
// once (openspec add-db-template-fixture, design 6, the second
// connection on the copy's path), opened through db.Open with no Migrate.
func busyRetryDBs(t *testing.T) (*db.DB, *sql.DB) {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "busy.db")
	d, err := db.Open(context.Background(), "sqlite://"+path)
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
	return d, foreign
}

// TestRetryOnBusyRestartsAndConverges: busy-class failures restart the
// fn whole; the third attempt's success escapes; the pauses are bounded
// and exponential (shrunk here so the test stays fast).
func TestRetryOnBusyRestartsAndConverges(t *testing.T) {
	d, foreign := busyRetryDBs(t)
	busyErr := captureBusy517(t, d.Read, foreign)

	calls := 0
	pause := time.Millisecond
	out, err := retryOnBusy(context.Background(), 4, pause, func() (string, error) {
		calls++
		if calls < 3 {
			return "", busyErr
		}
		return "landed", nil
	})
	if err != nil || out != "landed" {
		t.Fatalf("retryOnBusy = (%q, %v), want (landed, nil) after 3 attempts", out, err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3 (two busy restarts, one success)", calls)
	}
}

// TestRetryOnBusyNonBusyPassesThrough: a non-contention error (constraint
// violation, schema error, anything) must NOT restart the batch — one
// call, the error verbatim.
func TestRetryOnBusyNonBusyPassesThrough(t *testing.T) {
	perm := errors.New("UNIQUE constraint failed: permanent per attempt")
	calls := 0
	_, err := retryOnBusy(context.Background(), 4, time.Millisecond, func() (int, error) {
		calls++
		return 0, perm
	})
	if !errors.Is(err, perm) {
		t.Fatalf("err = %v, want the original non-busy error", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1 — non-busy errors never restart", calls)
	}
}

// TestRetryOnBusyBounded: a permanently contended seam surfaces the last
// busy error after exactly `attempts` calls — the loop never spins.
func TestRetryOnBusyBounded(t *testing.T) {
	d, foreign := busyRetryDBs(t)
	busyErr := captureBusy517(t, d.Read, foreign)
	calls := 0
	_, err := retryOnBusy(context.Background(), 3, time.Millisecond, func() (int, error) {
		calls++
		return 0, fmt.Errorf("insert batch: %w", busyErr)
	})
	if !db.IsSQLiteBusy(err) {
		t.Fatalf("err = %v, want the last busy-class error", err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3 (the bound) — a held lock must surface, not spin", calls)
	}
}

// TestRetryOnBusyContextCancel: cancellation during a backoff returns the
// pending error at once instead of running another attempt.
func TestRetryOnBusyContextCancel(t *testing.T) {
	d, foreign := busyRetryDBs(t)
	busyErr := captureBusy517(t, d.Read, foreign)
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	start := time.Now()
	_, err := retryOnBusy(ctx, 4, 50*time.Millisecond, func() (int, error) {
		calls++
		if calls == 1 {
			cancel() // fires during the first backoff
		}
		return 0, busyErr
	})
	if !db.IsSQLiteBusy(err) {
		t.Fatalf("err = %v, want the pending busy error", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1 — a canceled context must not re-attempt", calls)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("cancellation returned after %v — backoff ignored the context", elapsed)
	}
}

// TestBatchWaitsForForeignWriter is the incident's IT shape: a second
// connection (what `testorama job run` on cron, a worker replica or
// reconcile --repair is to the serve process) holds the SQLite write
// lock while a batch lands. The ingest must WAIT the holder out
// (busy_timeout on the immediate BEGIN) and land the batch — never
// surface `insert batch: database is locked` as a 500.
func TestBatchWaitsForForeignWriter(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "busy.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true})

	// Seed the project so the foreign write is a plain row insert.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}

	foreign, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "busy.db")+
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(2000)&_pragma=foreign_keys(ON)&_txlock=immediate")
	if err != nil {
		t.Fatalf("foreign open: %v", err)
	}
	defer foreign.Close()

	// The foreign writer holds the write lock ~400ms, then commits.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ftx, ferr := foreign.BeginTx(ctx, nil)
		if ferr != nil {
			t.Errorf("foreign begin: %v", ferr)
			return
		}
		if _, ferr = ftx.ExecContext(ctx,
			`INSERT INTO projects (id, name, created_at) VALUES ('cron-job', 'cron-job', 2)`); ferr != nil {
			t.Errorf("foreign write: %v", ferr)
			_ = ftx.Rollback()
			return
		}
		time.Sleep(400 * time.Millisecond) // the held window
		if ferr = ftx.Commit(); ferr != nil {
			t.Errorf("foreign commit: %v", ferr)
		}
	}()

	files := fixtureFiles(t)
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "busy#1", Live: true, Files: files,
	})
	wg.Wait()
	if aerr != nil {
		t.Fatalf("IngestBatch under a foreign writer = %d %s (%s) — must wait the holder out, not 500",
			aerr.Status, aerr.Message, aerr.Code)
	}
	stored := 0
	for _, f := range res.Files {
		if f.Status == OutcomeStored {
			stored++
		}
	}
	if stored == 0 {
		t.Fatalf("no files stored: %v", res.Files)
	}
	// The foreign write landed too — both writers converged.
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("projects = %d, want 2 (seed + foreign cron write)", n)
	}
}
