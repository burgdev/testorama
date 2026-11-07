// Postgres parity for the quota surface (add-storage-quotas): the 00008
// backfill (INSERT..SELECT..GROUP BY over the partial-indexed ledger), the
// reconcile sub-pass (correlated UPDATE + NOT IN insert + NOT EXISTS
// delete), the usage joins and one full enforcement pass. Skips when the
// docker socket is unavailable (sandbox CI) — the SQLite suite carries the
// semantics; this file pins dialect portability.
package ops

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

func TestQuotaOnPostgres(t *testing.T) {
	d := startPG(t)
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := newQuotaEnvDB(t, d, st)

	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	e.seedProject("p1", []qAtt{
		{name: "shared-a", mime: "text/plain", size: 100, ageDays: 10, content: shared},
		{name: "shared-b", mime: "text/plain", size: 100, ageDays: 9, content: shared},
		{name: "large-old", mime: "application/octet-stream", size: 200, ageDays: 8},
		{name: "large-new", mime: "application/octet-stream", size: 200, ageDays: 2},
	})
	e.seedProject("p2", []qAtt{
		{name: "shared-c", mime: "text/plain", size: 100, ageDays: 5, content: shared},
	})
	e.exec(`UPDATE attachments SET deleted_at = ? WHERE project_id = 'p1' AND name = 'shared-b'`, e.ago(1))

	// Backfill over a pre-ledger world: the reconcile sub-pass (the
	// tenancy schema has no migration backfill — the base chain creates
	// the ledger empty in its final org-keyed shape (00008; alpha
	// drop-DB) and the reconcile insert IS the backfill; replaying dead
	// 00008 would drop the org-keyed table).
	e.bootstrapLedger()
	// shared-b is tombstoned pre-backfill: live refs = shared-a (p1) +
	// shared-c (p2) = 2; the tombstone must not count.
	if _, rc, ok := e.ledger(hShared); !ok || rc != 2 {
		t.Errorf("shared refcount after backfill = (%d, %v), want 2", rc, ok)
	}
	if g, _ := GlobalUsage(context.Background(), e.d); g != 500 {
		t.Fatalf("global usage after backfill = %d, want 500 (shared counts once: 100 + 200 + 200)", g)
	}

	// Drift + enforcement on PG.
	e.exec(`UPDATE blobs SET refcount = 42 WHERE hash = ?`, hShared)
	e.view.Quota.Projects["p1"] = 300 // p1 used 500 → free 200 → large-old dies
	s := e.runQuota()
	if _, rc, _ := e.ledger(hShared); rc != 2 {
		t.Errorf("shared refcount after reconcile = %d, want 2 (live refs)", rc)
	}
	if s.LedgerDrift < 1 {
		t.Errorf("drift = %d, want ≥ 1", s.LedgerDrift)
	}
	if e.attLive("a-p1-2") {
		t.Error("the oldest large blob must be tombstoned (oldest-first tier walk)")
	}
	if !e.attLive("a-p1-3") {
		t.Error("the newer large blob must survive (quota met)")
	}
	if u, err := ProjectUsage(context.Background(), e.d, "p1"); err != nil || u != 300 {
		t.Fatalf("p1 usage = %d (%v), want 300", u, err)
	}
	if len(s.Unreachable) != 0 {
		t.Errorf("unreachable = %v, want none", s.Unreachable)
	}
}

// TestQuotaReconcileVsConcurrentPutOnPostgres: the drift-reconcile UPDATE
// is guarded (refcount <> live count), so concurrent puts — the ingest
// maintenance shape: attachment INSERT + refcount++ in one tx — racing a
// reconcile loop must never lose an increment. Under READ COMMITTED an
// UNGUARDED recount overwrites a mid-scan put's +1 with its stale-snapshot
// count; with the guard, healthy rows are never targets at all. Run under
// -race in CI (the PG suite runs there when docker is up).
func TestQuotaReconcileVsConcurrentPutOnPostgres(t *testing.T) {
	d := startPG(t)
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := newQuotaEnvDB(t, d, st)
	ctx := context.Background()

	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	e.seedProject("p1", []qAtt{{name: "shared-a", mime: "text/plain", size: 100, ageDays: 10, content: shared}})
	e.bootstrapLedger()

	const workers, perWorker = 4, 25
	var puts sync.WaitGroup
	puts.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer puts.Done()
			ref := "blobs/" + hShared
			for i := 0; i < perWorker; i++ {
				tx, terr := d.Write.BeginTx(ctx, nil)
				if terr != nil {
					t.Errorf("put tx: %v", terr)
					return
				}
				id := fmt.Sprintf("race-%d-%d", w, i)
				name := fmt.Sprintf("r-%d-%d", w, i)
				_, ierr := tx.ExecContext(ctx, d.Rebind(
					`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
					 VALUES (?, ?, 'p1', 'L-p1', 'r1-p1', ?, 'text/plain', 100, ?, ?, ?)`),
					model.InternalRid(id, name, hShared), id, name, hShared, ref, e.ago(1))
				if ierr == nil {
					_, ierr = tx.ExecContext(ctx, d.Rebind(
						`UPDATE blobs SET refcount = refcount + 1 WHERE hash = ?`), hShared)
				}
				if ierr != nil {
					_ = tx.Rollback()
					t.Errorf("put: %v", ierr)
					return
				}
				if cerr := tx.Commit(); cerr != nil {
					t.Errorf("put commit: %v", cerr)
					return
				}
			}
		}(w)
	}

	// Reconcile loop racing the puts until they drain, then one settle
	// pass over the quiesced world.
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	drained := make(chan struct{})
	go func() { puts.Wait(); close(drained) }()
loop:
	for {
		select {
		case <-drained:
			break loop
		default:
		}
		if _, _, rerr := ReconcileLedger(ctx, d, quiet); rerr != nil {
			t.Errorf("reconcile: %v", rerr)
			break loop
		}
	}
	<-drained
	if _, _, rerr := ReconcileLedger(ctx, d, quiet); rerr != nil {
		t.Errorf("settle reconcile: %v", rerr)
	}

	// No lost increment: refcount == live refs exactly.
	_, rc, ok := e.ledger(hShared)
	var live int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM attachments WHERE hash = ? AND deleted_at IS NULL`), hShared).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if !ok || rc != live {
		t.Errorf("refcount after concurrent puts + reconcile = %d, live refs = %d — an increment was lost", rc, live)
	}
}
