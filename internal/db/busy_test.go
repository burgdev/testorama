package db

// busy_test.go — the locked-517 incident's mechanics, pinned at the
// driver level (insert batch: database is locked (517) = SQLITE_BUSY_
// SNAPSHOT): a DEFERRED transaction takes a WAL read snapshot at its
// first read; when a SECOND connection commits a write inside the
// read-to-write upgrade window, SQLite's walBeginWriteCheck memcmp
// fails the header comparison and returns BUSY|(2<<8) at once — the
// busy handler is NOT invoked for snapshot staleness, so busy_timeout
// never engages and the single-connection write pool cannot save a
// transaction that already holds its only conn. The Write pool's
// _txlock=immediate closes the window: the write lock is taken at BEGIN,
// under busy_timeout, so there is no upgrade path at all.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"modernc.org/sqlite"
)

// foreignDial opens a SECOND handle to the same file — exactly what
// `testorama job run` on cron, a worker-role replica or reconcile
// --repair look like to the serve process's pools: separate sqlite
// connections (locking is per-connection through the shared file), same
// database.
func foreignDial(t *testing.T, path, txlock string, busyMs int) *sql.DB {
	t.Helper()
	dsn := "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		fmt.Sprintf("&_pragma=busy_timeout(%d)", busyMs) +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)" + txlock
	f, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("foreign open: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// busySnapshotRepro reproduces the incident's exact error, deterministically,
// on a deferred read-transaction: read (snapshot) → foreign commit → write.
// Returns the write error for classifier assertions.
func busySnapshotRepro(t *testing.T, victim *sql.DB, foreign *sql.DB) error {
	t.Helper()
	ctx := context.Background()
	tx, err := victim.BeginTx(ctx, nil) // plain BEGIN: deferred
	if err != nil {
		t.Fatalf("begin deferred: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&one); err != nil {
		t.Fatalf("snapshot read: %v", err)
	}
	// Foreign writer commits INSIDE the victim's read window.
	ftx, ferr := foreign.BeginTx(ctx, nil)
	if ferr != nil {
		t.Fatalf("foreign begin: %v", ferr)
	}
	if _, ferr = ftx.ExecContext(ctx, `INSERT INTO projects (id, name, created_at)
		VALUES ('foreign-1', 'foreign-1', 1)`); ferr != nil {
		t.Fatalf("foreign write: %v", ferr)
	}
	if ferr = ftx.Commit(); ferr != nil {
		t.Fatalf("foreign commit: %v", ferr)
	}
	_, werr := tx.ExecContext(ctx, `INSERT INTO projects (id, name, created_at)
		VALUES ('victim-2', 'victim-2', 2)`)
	return werr
}

func busyTestDB(t *testing.T) (*DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d, path
}

// TestSQLiteBusySnapshotRepro pins the origin error: a deferred
// read-transaction whose snapshot another connection invalidates fails
// its first write with SQLITE_BUSY_SNAPSHOT (517) — immediately, not
// after busy_timeout — and IsSQLiteBusy classifies it as restartable
// lock contention. This is the mechanism behind `insert batch: database
// is locked (517)` on the Read-pool-shaped (deferred) transaction; the
// Write pool itself now begins IMMEDIATE (next test), which is why the
// production path no longer has this window.
func TestSQLiteBusySnapshotRepro(t *testing.T) {
	d, path := busyTestDB(t)
	foreign := foreignDial(t, path, "", 2000)
	werr := busySnapshotRepro(t, d.Read, foreign)
	if werr == nil {
		t.Fatal("deferred read→write upgrade with an invalidated snapshot must fail (expected 517)")
	}
	var serr *sqlite.Error
	if !errors.As(werr, &serr) {
		t.Fatalf("write error is not a driver *sqlite.Error: %v", werr)
	}
	if got := serr.Code(); got != 517 {
		t.Errorf("code = %d (%s), want 517 SQLITE_BUSY_SNAPSHOT: %v", got, sqlite.ErrorCodeString[got&0xff], werr)
	}
	if !IsSQLiteBusy(werr) {
		t.Errorf("IsSQLiteBusy(517) = false, want true (restartable contention)")
	}
	// Wrapped errors classify through fmt.Errorf chains (the ingest error
	// sites wrap: "insert batch: %w").
	if !IsSQLiteBusy(fmt.Errorf("insert batch: %w", werr)) {
		t.Errorf("IsSQLiteBusy through a %%w chain = false, want true")
	}
	// The busy handler really never ran for the snapshot failure: the
	// foreign writer was GONE (committed) by the write attempt — nothing
	// was contended, only stale — so even a 0ms busy_timeout would behave
	// identically. The classifier, not the timeout, is what makes this
	// restartable.
}

// TestWritePoolBeginsImmediate pins the fix: the Write pool's
// transactions take the write lock at BEGIN (busy_timeout guards the
// acquisition), so a foreign commit BEFORE our transaction can never
// leave it reading a stale snapshot mid-flight — there is no
// read-to-write upgrade window left. The snapshot the tx reads is the
// one it writes against. (A foreign commit INSIDE our window is now
// impossible by construction — that lock visibility is pinned by
// TestWritePoolLockVisibleToForeignWriter.)
func TestWritePoolBeginsImmediate(t *testing.T) {
	d, path := busyTestDB(t)
	foreign := foreignDial(t, path, "", 2000)
	ctx := context.Background()
	// A foreign writer commits — the staleness seed from the 517 repro.
	ftx, ferr := foreign.BeginTx(ctx, nil)
	if ferr != nil {
		t.Fatalf("foreign begin: %v", ferr)
	}
	if _, ferr = ftx.ExecContext(ctx, `INSERT INTO projects (id, name, created_at)
		VALUES ('foreign-1', 'foreign-1', 1)`); ferr != nil {
		t.Fatalf("foreign write: %v", ferr)
	}
	if ferr = ftx.Commit(); ferr != nil {
		t.Fatalf("foreign commit: %v", ferr)
	}
	// Our batch-shaped transaction: BEGIN (takes the write lock NOW) →
	// read phase → write phase. No upgrade window; no 517.
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin immediate: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&one); err != nil {
		t.Fatalf("read inside immediate tx: %v", err)
	}
	if _, werr := tx.ExecContext(ctx, `INSERT INTO projects (id, name, created_at)
		VALUES ('write-pool-1', 'write-pool-1', 1)`); werr != nil {
		t.Fatalf("write after a foreign commit (fresh snapshot, lock held from BEGIN): %v", werr)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("projects = %d, want 2 (foreign + ours)", n)
	}
}

// TestWritePoolLockVisibleToForeignWriter proves BEGIN IMMEDIATE took
// the write lock at open (not lazily at the first write): while a
// Write-pool transaction is in its READ phase, a foreign writer with a
// short busy_timeout cannot take the writer lock. Under the old deferred
// BEGIN the foreign writer would succeed mid-read-phase — the exact
// window the 517 came from.
func TestWritePoolLockVisibleToForeignWriter(t *testing.T) {
	d, path := busyTestDB(t)
	foreign := foreignDial(t, path, "", 500)
	ctx := context.Background()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin immediate: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&one); err != nil {
		t.Fatalf("read: %v", err)
	}
	// Foreign write attempt with a 500ms busy budget: must exhaust it
	// (the write lock is already ours) and report SQLITE_BUSY. The
	// foreign BEGIN itself is deferred and lock-free — contention shows
	// at its first WRITE.
	start := time.Now()
	ftx, ferr := foreign.BeginTx(ctx, nil)
	if ferr != nil {
		t.Fatalf("foreign begin: %v", ferr)
	}
	_, ferr = ftx.ExecContext(ctx, `INSERT INTO projects (id, name, created_at)
		VALUES ('foreign-late', 'foreign-late', 1)`)
	elapsed := time.Since(start)
	_ = ftx.Rollback()
	if ferr == nil {
		t.Fatal("foreign writer took the write lock during our read phase — the Write pool's BEGIN is not IMMEDIATE")
	}
	if !IsSQLiteBusy(ferr) {
		t.Fatalf("foreign begin error = %v, want SQLITE_BUSY (lock held)", ferr)
	}
	if elapsed < 400*time.Millisecond {
		t.Errorf("foreign writer gave up after %v — busy_timeout (500ms expected) not honored on the foreign conn", elapsed)
	}
}

// TestIsSQLiteBusyRejectsOthers: non-contention driver errors must not
// classify as busy (the retry seam must not restart e.g. constraint
// violations — those are permanent per attempt).
func TestIsSQLiteBusyRejectsOthers(t *testing.T) {
	d, _ := busyTestDB(t)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO nosuchtable VALUES (1)`); err == nil {
		t.Fatal("insert into missing table must fail")
	} else if IsSQLiteBusy(err) {
		t.Errorf("IsSQLiteBusy(schema error) = true, want false: %v", err)
	}
	if IsSQLiteBusy(errors.New("database is locked (517)")) {
		t.Error("IsSQLiteBusy(string lookalike) = true — classification must be by driver type, not text")
	}
	if IsSQLiteBusy(nil) {
		t.Error("IsSQLiteBusy(nil) = true")
	}
}
