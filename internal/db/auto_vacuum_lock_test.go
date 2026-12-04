package db

// auto_vacuum_lock_test.go — the pins of fix-sqlite-auto-vacuum-lock
// (openspec/changes/fix-sqlite-auto-vacuum-lock, design R-V2): the read
// pool's DSN carries no pragma that takes the write lock at open, and
// the write pool's DSN still creates a fresh file INCREMENTAL.

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// TestReadConnectionOpenedUnderWriterAnswersAtOnce (the requirement "A
// connection opened under a writer does not stall"): a file migrated and
// closed, reopened WITHOUT Migrate (both pools empty — openSQLite does
// not ping); a write transaction begun on the write pool
// (_txlock=immediate takes the write lock at BEGIN); under it, a
// read-pool query — its connection opens now — answers within a second
// with no error.
//
// Before the fix the read DSN applied auto_vacuum(INCREMENTAL) at every
// connection open, and that pragma takes the database's write lock: the
// open waited out busy_timeout (30 s) and the query failed SQLITE_BUSY.
// The mutant that puts the pragma back in the read DSN reds this test.
//
// A watchdog fails the test at 2 s instead of waiting out the timeout;
// the transaction rolls back in cleanup, so the stalled open of the red
// tree drains (the lock goes back) before the pool is closed.
func TestReadConnectionOpenedUnderWriterAnswersAtOnce(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	first, err := Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := first.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// Reopened WITHOUT Migrate: no pool has a connection until a
	// statement asks for one.
	d, err := Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if n := d.Read.Stats().OpenConnections; n != 0 {
		t.Fatalf("the read pool holds %d connection(s) before any statement, want 0 (the pin needs the connection to open under the writer)", n)
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin immediate: %v", err)
	}
	// Registered after the close, so it runs before it (cleanups are
	// last-in, first-out): the rollback hands the write lock back while
	// the stalled open of the red tree still waits for it.
	t.Cleanup(func() { _ = tx.Rollback() })

	type answer struct {
		elapsed time.Duration
		err     error
	}
	// Buffered: on the red tree the goroutine's answer comes after the
	// test has ended (the cleanup's rollback drains the open).
	done := make(chan answer, 1)
	start := time.Now()
	go func() {
		var one int
		qerr := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&one)
		done <- answer{elapsed: time.Since(start), err: qerr}
	}()
	select {
	case a := <-done:
		if a.err != nil {
			t.Fatalf("the read pool's first connection, opened under the open write transaction: %v (want no error)", a.err)
		}
		if a.elapsed > time.Second {
			t.Fatalf("the read pool's query answered in %s under the open write transaction, want within a second", a.elapsed)
		}
		t.Logf("the read pool's connection opened under the writer and answered in %s", a.elapsed)
	case <-time.After(2 * time.Second):
		t.Fatal("watchdog: the read pool's first connection did not answer within 2s under the open write transaction (its open waits for the write lock: busy_timeout is 30s, then SQLITE_BUSY)")
	}
	if n := d.Read.Stats().OpenConnections; n != 1 {
		t.Errorf("the read pool holds %d connection(s) after the query, want 1 (opened under the writer)", n)
	}
	if err := tx.Rollback(); err != nil {
		t.Errorf("rollback: %v", err)
	}
}

// TestFreshFileIsCreatedIncremental (the scenario "A fresh file is
// created incremental"): a new file whose first connection is the write
// pool's, its first table created through it, no Migrate conversion run
// — PRAGMA auto_vacuum reads 2 (INCREMENTAL). The write pool's DSN
// carries the pragma, and the driver applies it before
// journal_mode(WAL) materialises page 1, so the flag is in the file's
// header from creation. The mutant that drops the pragma from the write
// DSN reds this test, and Migrate's one-time conversion (NONE -> 2)
// would hide that mutant, so nothing here runs Migrate.
func TestFreshFileIsCreatedIncremental(t *testing.T) {
	ctx := context.Background()
	d, err := Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "fresh.sqlite3"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if n := d.Read.Stats().OpenConnections; n != 0 {
		t.Fatalf("the read pool holds %d connection(s) before any statement, want 0 (the write pool's connection must be the file's first)", n)
	}
	if _, err := d.Write.ExecContext(ctx, `CREATE TABLE pin_b (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("the write pool's first table: %v", err)
	}
	var mode int
	if err := d.Write.QueryRowContext(ctx, `PRAGMA auto_vacuum`).Scan(&mode); err != nil {
		t.Fatalf("pragma auto_vacuum (write pool): %v", err)
	}
	if mode != 2 {
		t.Errorf("a fresh file reads auto_vacuum=%d after the write pool's first table, want 2 (INCREMENTAL; the write DSN's pragma, before any Migrate)", mode)
	}
	// The read pool's connection opens without the pragma and reads the
	// file's own setting.
	if err := d.Read.QueryRowContext(ctx, `PRAGMA auto_vacuum`).Scan(&mode); err != nil {
		t.Fatalf("pragma auto_vacuum (read pool): %v", err)
	}
	if mode != 2 {
		t.Errorf("the read pool reads auto_vacuum=%d on the fresh file, want 2 (the file's setting, which a read connection needs no pragma to see)", mode)
	}
}
