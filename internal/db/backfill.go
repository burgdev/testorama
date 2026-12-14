// backfill.go — the storage-v2 content pass at Migrate
// (add-storage-v2): SQL cannot zstd, so pre-existing test_results rows
// are rewritten here — steps_json compressed, attachments_json retired
// down to the still-unlinked declared refs.
//
// Resumable: the cursor (last processed (created_at, rid)) lives in
// storage_meta ('storage_v2_backfill' = 'pending' | '<created_at>:<rid>'
// | 'done'), so an interrupted pass (crash, restart) continues at the
// next boot instead of rescanning the big DB or skipping rows. Rows
// written AFTER this change are born compressed; the pass only visits
// rows the cursor has not passed.
//
// WAL hygiene (the advisor's migration bar): each chunk commits its
// own bounded transaction (the -wal never holds the whole rewrite),
// journal_size_limit (DSN) bounds the file, a TRUNCATE checkpoint runs
// after the final chunk, and chunked incremental_vacuum returns the
// freed pages on SQLite (auto_vacuum=INCREMENTAL).
package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

const (
	backfillKey   = "storage_v2_backfill"
	backfillChunk = 200 // rows per transaction — bounded WAL, bounded lock
)

type backfillCursor struct {
	createdAt int64
	rid       int64
}

func (c backfillCursor) afterClause(alias string, args *[]any) string {
	// Keyset on the table's PK order (created_at, rid).
	*args = append(*args, c.createdAt, c.rid)
	return "(" + alias + ".created_at, " + alias + ".rid) > (?, ?)"
}

// runStorageV2Backfill executes the content pass once migrations are
// applied. Cheap when there is nothing to do (marker 'done' or an
// empty table): one marker read, at most one probe chunk.
func (d *DB) runStorageV2Backfill(ctx context.Context) error {
	var marker string
	err := d.Read.QueryRowContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`SELECT value FROM storage_meta WHERE key = ?`), backfillKey).Scan(&marker)
	if err == sql.ErrNoRows {
		return nil // pre-storage_v2 schema state (or a test DB): nothing to do
	}
	if err != nil {
		return fmt.Errorf("db: storage_v2 marker: %w", err)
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
	rows, stepsDone, attsDone := d.storageV2Pass(ctx, cur)
	if rows < 0 {
		return fmt.Errorf("db: storage_v2 backfill failed (marker %q)", marker)
	}
	// The marker flips to done INSIDE the last chunk's transaction by
	// the pass itself; flip it defensively here too (a crash between
	// the last chunk and this write only costs a no-op rescan).
	if _, err := d.Write.ExecContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`UPDATE storage_meta SET value = 'done' WHERE key = ?`), backfillKey); err != nil {
		return fmt.Errorf("db: storage_v2 marker done: %w", err)
	}
	if rows > 0 {
		slog.Info("db: storage_v2 content backfill complete",
			"rows", rows, "steps_compressed", stepsDone, "attachment_refs_retired", attsDone,
			"took", time.Since(start).Round(time.Millisecond).String())
		d.storageV2Hygiene(ctx)
	}
	return nil
}

// storageV2Pass walks test_results in (created_at, rid) order, one
// chunked transaction at a time, rewriting rows whose content still
// needs work and advancing the marker. Returns rows=-1 on error.
func (d *DB) storageV2Pass(ctx context.Context, start backfillCursor) (rows, stepsDone, attsDone int) {
	for {
		if err := ctx.Err(); err != nil {
			return -1, stepsDone, attsDone
		}
		args := make([]any, 0, 3)
		where := start.afterClause("r", &args)
		args = append(args, backfillChunk)
		qrows, err := d.Read.QueryContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind: the WHERE clause is afterClause's constant keyset text (its placeholder pair bound) and LIMIT a bound value; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`SELECT r.created_at, r.rid, r.id, r.steps_json, r.attachments_json
			 FROM test_results r WHERE `+where+`
			 ORDER BY r.created_at, r.rid LIMIT ?`), args...)
		if err != nil {
			slog.Warn("db: storage_v2 backfill read failed (retried at next boot)", "err", err.Error())
			return -1, stepsDone, attsDone
		}
		type item struct {
			createdAt, rid int64
			id             string
			steps, atts    []byte
		}
		var chunk []item
		for qrows.Next() {
			var it item
			if err := qrows.Scan(&it.createdAt, &it.rid, &it.id, &it.steps, &it.atts); err != nil {
				_ = qrows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				slog.Warn("db: storage_v2 backfill scan failed (retried at next boot)", "err", err.Error())
				return -1, stepsDone, attsDone
			}
			chunk = append(chunk, it)
		}
		if err := qrows.Err(); err != nil {
			_ = qrows.Close()
			slog.Warn("db: storage_v2 backfill walk failed (retried at next boot)", "err", err.Error())
			return -1, stepsDone, attsDone
		}
		_ = qrows.Close()
		if len(chunk) == 0 {
			return rows, stepsDone, attsDone // complete: the marker flips in runStorageV2Backfill
		}
		last := chunk[len(chunk)-1]

		// Linked attachment names per result in this chunk: one IN-list
		// probe over the attachments table (the retirement's truth).
		ids := make([]string, len(chunk))
		for i := range chunk {
			ids[i] = chunk[i].id
		}
		linked, lerr := d.linkedAttachmentNames(ctx, ids)
		if lerr != nil {
			slog.Warn("db: storage_v2 backfill attachments probe failed (retried at next boot)", "err", lerr.Error())
			return -1, stepsDone, attsDone
		}

		tx, terr := d.Write.BeginTx(ctx, nil)
		if terr != nil {
			slog.Warn("db: storage_v2 backfill tx failed (retried at next boot)", "err", terr.Error())
			return -1, stepsDone, attsDone
		}
		for i := range chunk {
			it := &chunk[i]
			newSteps, stepsWork := backfillSteps(it.steps)
			newAtts, attsWork, retired := backfillAttachments(it.atts, linked[it.id])
			if stepsWork || attsWork {
				if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
					`UPDATE test_results SET steps_json = ?, attachments_json = ? WHERE rid = ?`),
					newSteps, newAtts, it.rid); err != nil {
					_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
					slog.Warn("db: storage_v2 backfill update failed (retried at next boot)", "err", err.Error())
					return -1, stepsDone, attsDone
				}
				stepsDone += boolInt(stepsWork)
				attsDone += retired
			}
		}
		// The cursor is a BOUND VALUE (the SQL stays a fixed literal with
		// ? placeholders): fmt.Sprintf builds the value, never the SQL.
		cursor := fmt.Sprintf("%d:%d", last.createdAt, last.rid)
		if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`UPDATE storage_meta SET value = ? WHERE key = ?`),
			cursor, backfillKey); err != nil {
			_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
			slog.Warn("db: storage_v2 backfill marker failed (retried at next boot)", "err", err.Error())
			return -1, stepsDone, attsDone
		}
		if err := tx.Commit(); err != nil {
			slog.Warn("db: storage_v2 backfill commit failed (retried at next boot)", "err", err.Error())
			return -1, stepsDone, attsDone
		}
		rows += len(chunk)
		start = backfillCursor{createdAt: last.createdAt, rid: last.rid}
		if len(chunk) < backfillChunk {
			return rows, stepsDone, attsDone
		}
	}
}

// backfillSteps compresses legacy JSON; already-compressed rows pass.
func backfillSteps(b []byte) (out []byte, changed bool) {
	if IsCompressedContent(b) || len(b) <= len("[]") {
		return b, false
	}
	return CompressContent(b), true
}

// backfillAttachments drops declared refs that already have an
// attachments row (the linking state keeps only still-unlinked refs).
func backfillAttachments(refs []byte, linked map[string]bool) (out []byte, changed bool, retired int) {
	if len(refs) == 0 || string(refs) == "[]" || len(linked) == 0 {
		return refs, false, 0
	}
	var raw []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
		Type   string `json:"type"`
	}
	if json.Unmarshal(refs, &raw) != nil || len(raw) == 0 {
		return refs, false, 0
	}
	keep := raw[:0]
	for _, r := range raw {
		if linked[r.Name] {
			retired++
			continue
		}
		keep = append(keep, r)
	}
	if retired == 0 {
		return refs, false, 0
	}
	if len(keep) == 0 {
		return []byte("[]"), true, retired
	}
	enc, err := json.Marshal(keep)
	if err != nil {
		return refs, false, 0
	}
	return enc, true, retired
}

// linkedAttachmentNames loads the DISTINCT (result_id, name) pairs of
// existing attachment rows for the chunk's results.
func (d *DB) linkedAttachmentNames(ctx context.Context, ids []string) (map[string]map[string]bool, error) {
	ph := make([]string, len(ids))
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args = append(args, id)
	}
	rows, err := d.Read.QueryContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind: the IN list is strings.Join of the placeholder slice (one ? per bound id); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		`SELECT DISTINCT result_id, name FROM attachments WHERE result_id IN (`+
			strings.Join(ph, ",")+`)`), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]bool{}
	for rows.Next() {
		var rid, name string
		if err := rows.Scan(&rid, &name); err != nil {
			return nil, err
		}
		if out[rid] == nil {
			out[rid] = map[string]bool{}
		}
		out[rid][name] = true
	}
	return out, rows.Err()
}

// storageV2Hygiene is the post-pass disk discipline: truncate the WAL
// (the rewrite streamed through it; journal_size_limit bounds but does
// not shrink it) and return freed pages on SQLite (chunked
// incremental_vacuum — auto_vacuum=INCREMENTAL is the shipped default;
// on NONE-mode files this is a no-op until the one-time VACUUM
// conversion, which runs before this pass in Migrate).
func (d *DB) storageV2Hygiene(ctx context.Context) {
	if d.Dialect != DialectSQLite {
		return
	}
	if _, err := d.Write.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		slog.Warn("db: storage_v2 post-backfill WAL checkpoint failed (the next checkpoint truncates)", "err", err.Error())
	}
	// incremental_vacuum returns NO rows (a command pragma), so the
	// loop polls freelist_count between bounded steps until the free
	// list drains — pages back to the OS.
	prev := int64(-1)
	for {
		var freelist int64
		if err := d.Write.QueryRowContext(ctx, `PRAGMA freelist_count`).Scan(&freelist); err != nil || freelist == 0 {
			return
		}
		// A NONE-mode file silently no-ops incremental_vacuum (no error),
		// so the free list never drains: stop when a step made no progress
		// instead of spinning at boot forever.
		if prev >= 0 && freelist >= prev {
			return
		}
		prev = freelist
		if _, err := d.Write.ExecContext(ctx, `PRAGMA incremental_vacuum(512)`); err != nil {
			// non-auto_vacuum files reject it; any other failure is
			// non-fatal (pages return on the next pass).
			slog.Warn("db: storage_v2 incremental_vacuum failed (non-fatal)", "err", err.Error())
			return
		}
		if err := ctx.Err(); err != nil {
			return
		}
	}
}

func parseCursor(marker string) (backfillCursor, bool) {
	at, rid, ok := strings.Cut(marker, ":")
	if !ok {
		return backfillCursor{}, false
	}
	createdAt, err1 := strconv.ParseInt(at, 10, 64)
	ridN, err2 := strconv.ParseInt(rid, 10, 64)
	if err1 != nil || err2 != nil {
		return backfillCursor{}, false
	}
	return backfillCursor{createdAt: createdAt, rid: ridN}, true
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
