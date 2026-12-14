// textdict.go — the content-addressed text dictionaries' writer resolve
// (openspec add-message-search): messages/traces hold each DISTINCT
// failure text once, keyed by its sha256 hex. Because the key is
// computable from the content, resolving a text to its id is ONE
// idempotent INSERT (ON CONFLICT DO NOTHING) with NO read-back — the
// label_values resolve needs its SELECT because its id is a rowid; the
// text dictionaries' id IS the hash.
//
// The dictionary insert shares the batch transaction (a failure rolls
// back with the batch, exactly like a label insert) and fires the FTS5
// sync triggers on SQLite (00044) — the index stays current by
// construction, and no writer ever touches the FTS tables directly.
package ingest

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/burgdev/testorama/internal/db"
)

// textDictID resolves (or inserts) the dictionary row for text and
// returns its hash (” for empty text — never a dictionary row). memo
// is the batch-local collapse: the first sight of a text inserts once,
// every repeat in the batch is a map hit (the specimen: 802 results
// over 145 distinct messages attempt 145 inserts, not 802).
//
// table is a CLOSED SET of two names ("messages", "traces"), chosen by
// the switch below: the statement is written per case, so a name
// outside the set errors before any statement runs and no caller can
// carry an identifier into the SQL text (the gosec reading's note,
// fix-lint-gosec task 9; the switch is fix-micro-2026-12-05-tools, R5).
//
// created_at is stamped on INSERT (the GC grace window's clock —
// migration 00050): ON CONFLICT DO NOTHING on a PRE-EXISTING row
// leaves that row's original stamp untouched (its age is its true
// age), and the GC never sweeps a row younger than the window — so
// the row this re-uses cannot vanish from under this transaction on
// Postgres (see textdict_gc.go's safety note: the DO NOTHING re-use
// inserts and locks nothing; READ COMMITTED + a concurrent sweep was
// the dangling-reference race the window closes).
func (s *Service) textDictID(ctx context.Context, tx *sql.Tx, table, text string, memo map[string]bool) (string, error) {
	var stmt string
	switch table {
	case "messages":
		stmt = s.db.Rebind(`INSERT INTO messages (hash, text, created_at) VALUES (?, ?, ?) ON CONFLICT (hash) DO NOTHING`)
	case "traces":
		stmt = s.db.Rebind(`INSERT INTO traces (hash, text, created_at) VALUES (?, ?, ?) ON CONFLICT (hash) DO NOTHING`)
	default:
		return "", fmt.Errorf("text dictionary %q: not one of the two dictionaries (messages, traces)", table)
	}
	if text == "" {
		return "", nil
	}
	id := db.MessageHash(text)
	if memo[id] {
		return id, nil
	}
	if _, err := tx.ExecContext(ctx, stmt, id, text, nowMillis()); err != nil {
		return "", fmt.Errorf("%s dictionary insert: %w", table, err)
	}
	memo[id] = true
	return id, nil
}
