// textdict_gc.go — the message/trace dictionaries' GC quota (run-9
// audit LOW, fix-audit-run9): migration 00044's dictionaries are
// content-addressed and GLOBAL, with a write side only — result rows
// die on the retention ladder, but their dictionary rows (and the
// SQLite FTS index riding 00044's sync triggers) survived forever: an
// unbounded, tenant-invisible plane. The law here mirrors the blobs
// ledger's refcount discipline: A DICTIONARY ROW DIES WITH ITS LAST
// RESULT REFERENCE — once it is older than the grace window below.
//
// The rate-limiter bucket fix's shape (fix-b4-20 / run-3): retained
// state is bounded by EVICTION of unreferenced entries at amortized
// cost — each DELETE is chunk-bounded (chunk rows per statement, like
// the gc job's incremental_vacuum(2048) page discipline) and each pass
// is quota-bounded (cap rows per dictionary, so one sweep of a huge
// backlog never monopolizes the serialized writer; residue drains on
// the next pass). The server wires the pass on the jobs registry
// (hourly, the tus-janitor lane — internal/server/textdict_gc.go).
//
// Safety (fix round, the sonnet review's must-fix — the earlier
// "dead by construction, never mid-ingest" claim was FALSE on
// Postgres): a dictionary row and its referencing test_results rows
// commit atomically in the SAME transaction, BUT the ingest writer
// resolves existing texts with INSERT .. ON CONFLICT (hash) DO
// NOTHING — for a PRE-EXISTING row (say a recurring "Timeout" whose
// earlier refs retention already purged) that statement inserts
// nothing and takes no lock on the row. A concurrent sweep's DELETE
// runs under READ COMMITTED at statement start: it cannot see the
// ingest's uncommitted result, reads the just-referenced row as an
// orphan, deletes it — and the committed result is left carrying a
// DANGLING message_id/trace_id (message~= / trace~= search silently
// loses it; the raw columns stay correct by dual-write). SQLite never
// shows this (its single write connection serializes sweep and
// ingest); Postgres does. THE GRACE WINDOW closes it by construction:
// the sweep takes only rows older than textDictGCGrace (migration
// 00050's created_at), and no ingest transaction plausibly holds a
// dictionary reference across 24h — batches are bounded and
// short-lived. The 00044 backfill writes the same DO NOTHING shape
// and rides the same window (its INSERTs stamp created_at too).
package ingest

import (
	"context"
	"fmt"
	"time"
)

// Sweep chunk, per-pass quota, and grace-window defaults: 2000-row
// DELETE statements (each rides the ix_results_message_id/trace_id
// partial indexes for the NOT EXISTS probe), a 100k-row per-pass cap
// per dictionary, and a 24h grace window — older than any in-flight
// ingest transaction could plausibly hold a dictionary reference
// (the Postgres DO NOTHING re-use race; SQLite is serialized by its
// single write connection regardless).
const (
	textDictGCChunk = 2000
	textDictGCCap   = 100_000
	textDictGCGrace = 24 * time.Hour
)

// SweepTextDicts runs one dictionary GC pass with the default quota
// and grace window (see sweepTextDicts). Returns the rows reclaimed
// per dictionary.
func (s *Service) SweepTextDicts(ctx context.Context) (messages, traces int64, err error) {
	cutoff := time.Now().UnixMilli() - textDictGCGrace.Milliseconds()
	return s.sweepTextDicts(ctx, textDictGCChunk, textDictGCCap, cutoff)
}

// sweepTextDicts reclaims unreferenced dictionary rows OLDER THAN
// olderThan (created_at, unix ms — the grace window's cutoff),
// chunk-bounded and capped per pass. Raw portable SQL on both
// engines: the LIMIT lives in an IN-subquery's derived table (DELETE
// ... LIMIT is not portable), the table names are the package's two
// fixed literals, and every value is bound — Postgres ships no FTS
// triggers but the dictionaries, refs and grace column are identical
// there.
func (s *Service) sweepTextDicts(ctx context.Context, chunk, cap int, olderThan int64) (messages, traces int64, err error) {
	sweep := func(table, col string) (int64, error) {
		var total int64
		for total < int64(cap) {
			if err := ctx.Err(); err != nil {
				return total, err
			}
			// The last chunk shrinks to the remaining headroom so the
			// pass never overshoots its quota.
			size := int64(chunk)
			if headroom := int64(cap) - total; headroom < size {
				size = headroom
			}
			res, derr := s.db.Write.ExecContext(ctx, s.db.Rebind(fmt.Sprintf(
				`DELETE FROM %s WHERE hash IN (
				   SELECT hash FROM (
				     SELECT d.hash FROM %s d
				     WHERE d.created_at < ?
				       AND NOT EXISTS (SELECT 1 FROM test_results r WHERE r.%s = d.hash)
				     ORDER BY d.hash
				     LIMIT ?
				   ) orphans
				 )`, table, table, col)), olderThan, size)
			if derr != nil {
				return total, fmt.Errorf("%s dictionary gc: %w", table, derr)
			}
			n, _ := res.RowsAffected()
			total += n
			if n < int64(chunk) {
				return total, nil // drained (or under the chunk): pass complete
			}
		}
		return total, nil
	}
	if messages, err = sweep("messages", "message_id"); err != nil {
		return 0, 0, err
	}
	if traces, err = sweep("traces", "trace_id"); err != nil {
		return messages, 0, err
	}
	return messages, traces, nil
}
