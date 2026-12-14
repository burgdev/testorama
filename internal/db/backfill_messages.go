// backfill_messages.go — the message-search dictionary pass at Migrate
// (openspec add-message-search): migration 00044 ships the dictionaries
// EMPTY; pre-existing test_results rows get their message/trace hashes
// resolved here. SQL cannot sha256 portably (SQLite has no digest
// function and Postgres' needs pgcrypto), so the pass is Go-side — the
// storage-v2 content-pass shape (backfill.go): keyset chunks over
// (created_at, rid), one bounded transaction per chunk, the storage_meta
// cursor advancing INSIDE each chunk's transaction, 'done' at the end.
//
// Rows written AFTER this change are born with ids (the ingest writer
// resolves dictionaries at insert — dual-write), and the pass skips
// them untouched: a row whose stored ids already equal the computed
// hashes costs one comparison, never a rewrite.
//
// FTS sync is free on SQLite: the dictionary INSERTs fire the
// external-content triggers (00044) — the pass never touches the FTS
// tables, so there is no rebuild window and no drift.
package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"
)

const messageBackfillKey = "message_search_backfill"

// MessageHash is the dictionary key: sha256 hex of the text. Shared by
// the ingest writer (insert-time resolve) and this backfill — the ONE
// definition, so dual-write and backfill can never disagree.
func MessageHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// runMessageSearchBackfill executes the dictionary pass once migrations
// are applied. Cheap when there is nothing to do ('done', or a pre-00044
// schema): one marker read.
func (d *DB) runMessageSearchBackfill(ctx context.Context) error {
	var marker string
	err := d.Read.QueryRowContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`SELECT value FROM storage_meta WHERE key = ?`), messageBackfillKey).Scan(&marker)
	if err == sql.ErrNoRows {
		return nil // pre-00044 schema state (or a test DB): nothing to do
	}
	if err != nil {
		return fmt.Errorf("db: message_search marker: %w", err)
	}
	if marker == "done" {
		return nil
	}
	cur := backfillCursor{}
	if marker != "pending" {
		if c, ok := parseCursor(marker); ok {
			cur = c
		}
	}
	start := time.Now()
	rows, msgs, traces := d.messageSearchPass(ctx, cur)
	if rows < 0 {
		return fmt.Errorf("db: message_search backfill failed (marker %q)", marker)
	}
	// The pass flips its own marker to 'done' inside the final chunk;
	// flip defensively here too (a crash between the last chunk commit
	// and this write only costs a no-op rescan).
	if _, err := d.Write.ExecContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`UPDATE storage_meta SET value = 'done' WHERE key = ?`), messageBackfillKey); err != nil {
		return fmt.Errorf("db: message_search marker done: %w", err)
	}
	if rows > 0 {
		slog.Info("db: message_search dictionary backfill complete",
			"rows", rows, "messages", msgs, "traces", traces,
			"took", time.Since(start).Round(time.Millisecond).String())
		d.storageV2Hygiene(ctx) // bounded WAL discipline (no vacuum: the pass is additive)
	}
	return nil
}

// messageSearchPass walks test_results in (created_at, rid) order, one
// chunked transaction at a time, filling the dictionaries and setting
// message_id/trace_id. Returns rows=-1 on error (retried at next boot).
func (d *DB) messageSearchPass(ctx context.Context, start backfillCursor) (rows, msgs, traces int) {
	msgMemo := map[string]bool{} // hash → dictionary row seen (collapses repeats across chunks)
	trMemo := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return -1, msgs, traces
		}
		args := make([]any, 0, 3)
		where := start.afterClause("r", &args)
		args = append(args, backfillChunk)
		qrows, err := d.Read.QueryContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind: the WHERE clause is afterClause's constant keyset text (its placeholder pair bound) and LIMIT a bound value; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`SELECT r.created_at, r.rid, r.message, r.trace, r.message_id, r.trace_id
			 FROM test_results r WHERE `+where+`
			 ORDER BY r.created_at, r.rid LIMIT ?`), args...)
		if err != nil {
			slog.Warn("db: message_search backfill read failed (retried at next boot)", "err", err.Error())
			return -1, msgs, traces
		}
		type item struct {
			createdAt, rid             int64
			message, trace             string
			messageID, traceID         string
			wantMessageID, wantTraceID string
		}
		var chunk []item
		for qrows.Next() {
			var it item
			if err := qrows.Scan(&it.createdAt, &it.rid, &it.message, &it.trace, &it.messageID, &it.traceID); err != nil {
				_ = qrows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				slog.Warn("db: message_search backfill scan failed (retried at next boot)", "err", err.Error())
				return -1, msgs, traces
			}
			chunk = append(chunk, it)
		}
		if err := qrows.Err(); err != nil {
			_ = qrows.Close()
			slog.Warn("db: message_search backfill walk failed (retried at next boot)", "err", err.Error())
			return -1, msgs, traces
		}
		_ = qrows.Close()
		if len(chunk) == 0 {
			return rows, msgs, traces // complete: runMessageSearchBackfill flips the marker
		}
		last := chunk[len(chunk)-1]

		tx, terr := d.Write.BeginTx(ctx, nil)
		if terr != nil {
			slog.Warn("db: message_search backfill tx failed (retried at next boot)", "err", terr.Error())
			return -1, msgs, traces
		}
		for i := range chunk {
			it := &chunk[i]
			// created_at rides the INSERT (migration 00050): the backfill
			// writes the same DO NOTHING shape as the ingest writer, so its
			// rows take the same GC grace window — a row an in-flight chunk
			// re-uses cannot be swept from under it on Postgres.
			stamp := time.Now().UnixMilli()
			if it.message != "" {
				it.wantMessageID = MessageHash(it.message)
				if !msgMemo[it.wantMessageID] {
					if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
						`INSERT INTO messages (hash, text, created_at) VALUES (?, ?, ?) ON CONFLICT (hash) DO NOTHING`),
						it.wantMessageID, it.message, stamp); err != nil {
						_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
						slog.Warn("db: message_search backfill dictionary insert failed (retried at next boot)", "err", err.Error())
						return -1, msgs, traces
					}
					msgMemo[it.wantMessageID] = true
					msgs++
				}
			}
			if it.trace != "" {
				it.wantTraceID = MessageHash(it.trace)
				if !trMemo[it.wantTraceID] {
					if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
						`INSERT INTO traces (hash, text, created_at) VALUES (?, ?, ?) ON CONFLICT (hash) DO NOTHING`),
						it.wantTraceID, it.trace, stamp); err != nil {
						_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
						slog.Warn("db: message_search backfill dictionary insert failed (retried at next boot)", "err", err.Error())
						return -1, msgs, traces
					}
					trMemo[it.wantTraceID] = true
					traces++
				}
			}
			// Rows born with ids (the writer's dual-write) pass through
			// untouched: one comparison, never a rewrite.
			if it.messageID != it.wantMessageID || it.traceID != it.wantTraceID {
				if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
					`UPDATE test_results SET message_id = ?, trace_id = ? WHERE rid = ?`),
					it.wantMessageID, it.wantTraceID, it.rid); err != nil {
					_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
					slog.Warn("db: message_search backfill update failed (retried at next boot)", "err", err.Error())
					return -1, msgs, traces
				}
			}
		}
		// The cursor is a BOUND VALUE (the SQL stays a fixed literal with
		// ? placeholders): fmt.Sprintf builds the value, never the SQL.
		cursor := fmt.Sprintf("%d:%d", last.createdAt, last.rid)
		if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`UPDATE storage_meta SET value = ? WHERE key = ?`),
			cursor, messageBackfillKey); err != nil {
			_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
			slog.Warn("db: message_search backfill marker failed (retried at next boot)", "err", err.Error())
			return -1, msgs, traces
		}
		if err := tx.Commit(); err != nil {
			slog.Warn("db: message_search backfill commit failed (retried at next boot)", "err", err.Error())
			return -1, msgs, traces
		}
		rows += len(chunk)
		start = backfillCursor{createdAt: last.createdAt, rid: last.rid}
		if len(chunk) < backfillChunk {
			return rows, msgs, traces
		}
	}
}
