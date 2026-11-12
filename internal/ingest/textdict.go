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
func (s *Service) textDictID(ctx context.Context, tx *sql.Tx, table, text string, memo map[string]bool) (string, error) {
	if text == "" {
		return "", nil
	}
	id := db.MessageHash(text)
	if memo[id] {
		return id, nil
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO `+table+` (hash, text) VALUES (?, ?) ON CONFLICT (hash) DO NOTHING`),
		id, text); err != nil {
		return "", fmt.Errorf("%s dictionary insert: %w", table, err)
	}
	memo[id] = true
	return id, nil
}
