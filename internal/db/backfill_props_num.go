// backfill_props_num.go — the numeric projection pass at Migrate (fable
// B3-01): migration 00045 adds testrun_properties.num_value, and rows
// written before it (or by lanes the write seam had not reached yet)
// get their projection computed here, Go-side — the strict decimal
// grammar (model.PropNumValue) is not expressible in portable SQL
// (SQLite's CAST coerces junk to 0; Postgres's raises).
//
// Resumable, mirroring backfill.go: the cursor (last processed PK) lives
// in storage_meta ('props_num_backfill' = 'pending' | '<json cursor>' |
// 'done'), each chunk commits its own bounded transaction, and an
// interrupted pass continues at the next boot. The pass is idempotent —
// recomputing a row's projection is always the same value.
package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

const (
	propsNumKey   = "props_num_backfill"
	propsNumChunk = 500 // rows per transaction — bounded WAL, bounded lock
)

// propsNumCursor is the keyset position: the table's PK.
type propsNumCursor struct {
	TestRunID string `json:"t"`
	Key       string `json:"k"`
	Source    string `json:"s"`
}

// runPropsNumBackfill executes the projection pass once migrations are
// applied. Cheap when there is nothing to do ('done' marker): one read.
func (d *DB) runPropsNumBackfill(ctx context.Context) error {
	var marker string
	err := d.Read.QueryRowContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`SELECT value FROM storage_meta WHERE key = ?`), propsNumKey).Scan(&marker)
	if err == sql.ErrNoRows {
		return nil // no 00045 on this DB (or a test DB): nothing to do
	}
	if err != nil {
		return fmt.Errorf("db: props_num marker: %w", err)
	}
	if marker == "done" {
		return nil
	}
	var cur propsNumCursor
	if marker != "pending" {
		_ = json.Unmarshal([]byte(marker), &cur) // unparseable → restart from the top (idempotent)
	}
	start := time.Now()
	rows, updates := d.propsNumPass(ctx, cur)
	if rows < 0 {
		return fmt.Errorf("db: props_num backfill failed (marker %q)", marker)
	}
	if _, err := d.Write.ExecContext(ctx, //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		d.Rebind(`UPDATE storage_meta SET value = 'done' WHERE key = ?`), propsNumKey); err != nil {
		return fmt.Errorf("db: props_num marker done: %w", err)
	}
	if updates > 0 {
		slog.Info("db: property numeric projection backfill complete",
			"rows", rows, "projected", updates, "took", time.Since(start).Round(time.Millisecond).String())
	}
	return nil
}

// propsNumPass walks testrun_properties in PK order, one chunked
// transaction at a time, writing the projection for rows whose stored
// text parses under the strict grammar and whose column does not match.
// Returns rows=-1 on error (retried whole at the next boot — idempotent).
func (d *DB) propsNumPass(ctx context.Context, start propsNumCursor) (rows, updates int) {
	for {
		if err := ctx.Err(); err != nil {
			return -1, updates
		}
		args := []any{start.TestRunID, start.Key, start.Source, propsNumChunk}
		qrows, err := d.Read.QueryContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind: the WHERE clause is afterClause's constant keyset text (its placeholder pair bound) and LIMIT a bound value; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`SELECT testrun_id, key, source, value, num_value FROM testrun_properties
			 WHERE (testrun_id, key, source) > (?, ?, ?)
			 ORDER BY testrun_id, key, source LIMIT ?`), args...)
		if err != nil {
			slog.Warn("db: props_num backfill read failed (retried at next boot)", "err", err.Error())
			return -1, updates
		}
		type item struct {
			testRunID, key, source, value string
			num                           any
		}
		var chunk []item
		for qrows.Next() {
			var it item
			if err := qrows.Scan(&it.testRunID, &it.key, &it.source, &it.value, &it.num); err != nil {
				_ = qrows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				slog.Warn("db: props_num backfill scan failed (retried at next boot)", "err", err.Error())
				return -1, updates
			}
			chunk = append(chunk, it)
		}
		if err := qrows.Err(); err != nil {
			_ = qrows.Close()
			slog.Warn("db: props_num backfill walk failed (retried at next boot)", "err", err.Error())
			return -1, updates
		}
		_ = qrows.Close()
		if len(chunk) == 0 {
			return rows, updates
		}
		last := chunk[len(chunk)-1]

		tx, terr := d.Write.BeginTx(ctx, nil)
		if terr != nil {
			slog.Warn("db: props_num backfill tx failed (retried at next boot)", "err", terr.Error())
			return -1, updates
		}
		for i := range chunk {
			it := &chunk[i]
			n, ok := model.PropNumValue(it.value)
			if !ok {
				if it.num == nil {
					continue // junk text, correctly NULL already
				}
				if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
					`UPDATE testrun_properties SET num_value = NULL WHERE testrun_id = ? AND key = ? AND source = ?`),
					it.testRunID, it.key, it.source); err != nil {
					_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
					slog.Warn("db: props_num backfill update failed (retried at next boot)", "err", err.Error())
					return -1, updates
				}
				updates++
				continue
			}
			if cur, ok2 := it.num.(float64); ok2 && cur == n {
				continue // already correct
			}
			if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
				`UPDATE testrun_properties SET num_value = ? WHERE testrun_id = ? AND key = ? AND source = ?`),
				n, it.testRunID, it.key, it.source); err != nil {
				_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
				slog.Warn("db: props_num backfill update failed (retried at next boot)", "err", err.Error())
				return -1, updates
			}
			updates++
		}
		cursor, _ := json.Marshal(propsNumCursor{TestRunID: last.testRunID, Key: last.key, Source: last.source})
		if _, err := tx.ExecContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this file through d.Rebind (the placeholder dialect); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`UPDATE storage_meta SET value = ? WHERE key = ?`), string(cursor), propsNumKey); err != nil {
			_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
			slog.Warn("db: props_num backfill marker failed (retried at next boot)", "err", err.Error())
			return -1, updates
		}
		if err := tx.Commit(); err != nil {
			slog.Warn("db: props_num backfill commit failed (retried at next boot)", "err", err.Error())
			return -1, updates
		}
		rows += len(chunk)
		start = propsNumCursor{TestRunID: last.testRunID, Key: last.key, Source: last.source}
		if len(chunk) < propsNumChunk {
			return rows, updates
		}
	}
}
