package triage

// context_threads_test.go — fix-lint-context, M-C4 for the two
// transaction helpers (design 3.1): the thread reaches a query (each
// helper's statement is tx.ExecContext under the context it is given),
// and a context that is already cancelled stops the write. The
// transaction is begun under a LIVE context and the helper is handed a
// CANCELLED one, so the one cancellation point in play is the helper's
// own statement: the transaction's own cancellation (database/sql's
// awaitDone) is never armed. The mutant that hands the statement a bare
// context (context.Background(), the shape before the thread) lands
// both rows and turns every leg red. The triage row names no defect (the
// mute and override sites' own shape: the empty ref is NULL, no foreign
// key to satisfy).

import (
	"context"
	"errors"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestTriageHelpersRunOnGivenContext: emit and triageRow run their
// statement on the context they are GIVEN (not the transaction's, not a
// bare one): a cancelled one stops the write, and nothing lands.
func TestTriageHelpersRunOnGivenContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// A copy of the template this binary migrated once (openspec
	// add-db-template-fixture, design 2), opened through db.Open with no
	// Migrate.
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "threads.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	// THE TRANSACTION'S OWN CONTEXT STAYS LIVE: begun under ctx, so
	// database/sql arms no rollback; the helper's statement is the only
	// place the cancelled context is read.
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	// stopped: cancelled BEFORE the helpers run, derived from the live
	// context (the values are the transaction's; the cancellation is the
	// leg).
	stopped, cancel := context.WithCancel(ctx)
	cancel()

	seq := ids.NewEventSequencer()
	eerr := emit(stopped, tx, d.Rebind, seq, EventDefectUpdated, "proj_threads", "", ActorSystem, map[string]any{"k": "v"})
	rerr := triageRow(stopped, tx, d.Rebind, "proj_threads", "", "", ActorSystem, "the note")

	if !errors.Is(eerr, context.Canceled) {
		t.Errorf("M-C4 emit: a cancelled context must stop the outbox write, got err=%v", eerr)
	}
	if !errors.Is(rerr, context.Canceled) {
		t.Errorf("M-C4 triageRow: a cancelled context must stop the triage row, got err=%v", rerr)
	}

	// NOTHING LANDED: read on the same transaction (its rows are its own).
	var n int
	if err := tx.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM event_outbox WHERE project_id = ?`), "proj_threads").Scan(&n); err != nil {
		t.Fatalf("count the outbox rows: %v", err)
	}
	if n != 0 {
		t.Errorf("M-C4 emit: %d outbox row(s) landed under a cancelled context, want 0", n)
	}
	if err := tx.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM triage WHERE project_id = ?`), "proj_threads").Scan(&n); err != nil {
		t.Fatalf("count the triage rows: %v", err)
	}
	if n != 0 {
		t.Errorf("M-C4 triageRow: %d triage row(s) landed under a cancelled context, want 0", n)
	}
}

// TestTriageHelpersRunOnALiveContext is the control leg: the same
// transaction, a live context, both rows land (the helpers write; the
// cancelled leg above refused, it did not merely fail).
func TestTriageHelpersRunOnALiveContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// A copy of the template, as above.
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "threads-live.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	seq := ids.NewEventSequencer()
	if err := emit(ctx, tx, d.Rebind, seq, EventDefectUpdated, "proj_threads_live", "", ActorSystem, map[string]any{"k": "v"}); err != nil {
		t.Fatalf("emit on a live context: %v", err)
	}
	if err := triageRow(ctx, tx, d.Rebind, "proj_threads_live", "", "", ActorSystem, "the note"); err != nil {
		t.Fatalf("triageRow on a live context: %v", err)
	}

	var n int
	if err := tx.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM event_outbox WHERE project_id = ?`), "proj_threads_live").Scan(&n); err != nil {
		t.Fatalf("count the outbox rows: %v", err)
	}
	if n != 1 {
		t.Errorf("outbox rows on a live context: got %d, want 1", n)
	}
	if err := tx.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM triage WHERE project_id = ?`), "proj_threads_live").Scan(&n); err != nil {
		t.Fatalf("count the triage rows: %v", err)
	}
	if n != 1 {
		t.Errorf("triage rows on a live context: got %d, want 1", n)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	// and the read pool sees them after the commit
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM triage WHERE project_id = ?`), "proj_threads_live").Scan(&n); err != nil {
		t.Fatalf("count the committed triage rows: %v", err)
	}
	if n != 1 {
		t.Errorf("committed triage rows: got %d, want 1", n)
	}
}
