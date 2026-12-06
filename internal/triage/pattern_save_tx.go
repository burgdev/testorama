package triage

// pattern_save_tx.go — the pattern save family's three transaction laws
// (openspec fix-triage-followups): THE LOCK ORDER (design 1: the defect
// rows before the pattern row), THE BUDGET (design 2, B1: a verb's write
// transaction under patternSaveBudget) and THE SAVEPOINT (design 5, R2:
// a pattern-row write's unique violation undoes its statement alone, so
// the transaction stays usable for the re-probe that names the holder).
// One file, the helpers the eight verbs share; the verbs' own flow stays
// where it was.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// --- the lock order (design 1) ------------------------------------------------------

// lockDefectRowsTx takes the row lock of every defects row a pattern
// save will write, BEFORE the save writes an EXISTING custom_patterns
// row: one portable no-op UPDATE per id, ascending and distinct (the
// LockPluginRuleOptin precedent, plugin_rules.sql: the booking's
// serialization point). THE LAW (design 1.2): a live attach locks the
// defect row first (attachTx's UPDATE defects) and the pattern row last
// (bumpPatternMatchTx); a save that took its pattern row first closed a
// cycle with it on Postgres (40P01: the raw 500). On Postgres the no-op
// takes the lock attachTx's UPDATE needs and, changing no key, blocks no
// concurrent key-share insert; on SQLite's single writer it is a no-op.
// It writes no value and emits no event; a missing id locks nothing (the
// save's own probe answers its 404). No FOR UPDATE: hard rule 4's
// portable SQL. The ascending order is the family's own: two saves
// never cycle on each other's defect rows.
func (s *Service) lockDefectRowsTx(ctx context.Context, tx *sql.Tx, defectIDs ...string) error {
	seen := make(map[string]bool, len(defectIDs))
	ids := make([]string, 0, len(defectIDs))
	for _, id := range defectIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE defects SET updated_at = updated_at WHERE id = ?`), id); err != nil {
			return fmt.Errorf("lock defect rows: %w", err)
		}
	}
	return nil
}

// --- the savepoint (design 5, R2) ---------------------------------------------------

// patternRowWriteTx runs ONE pattern-row write under SAVEPOINT
// pattern_row: SAVEPOINT, the statement, RELEASE. A failed statement is
// undone ALONE (ROLLBACK TO, then RELEASE) and the transaction stays
// usable on both engines — on Postgres it would otherwise stay aborted,
// and the re-probe that names the holder of the pair the active-pair
// index refused would run inside it (the raw 500 either way). On a
// unique violation the re-probe (dupActivePatternTx, on the usable
// transaction) answers the dedup 409: naming the holder when it finds
// one, the same 409 without a name otherwise. Every other error passes
// as err. SAVEPOINT is portable (hard rule 4); on SQLite it changes
// nothing (a failed statement already rolls back alone). The lock order
// (lockDefectRowsTx) precedes this call: the lock sits before the
// savepoint (tasks.md's sequencing).
func (s *Service) patternRowWriteTx(ctx context.Context, tx *sql.Tx, project, messageRe, traceRe, excludeID string, write func() error) (conflictErr *ingest.APIError, err error) {
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`SAVEPOINT pattern_row`)); err != nil {
		return nil, fmt.Errorf("savepoint pattern_row: %w", err)
	}
	werr := write()
	if werr != nil {
		if _, rerr := tx.ExecContext(ctx, s.db.Rebind(`ROLLBACK TO SAVEPOINT pattern_row`)); rerr != nil {
			return nil, fmt.Errorf("rollback to savepoint pattern_row: %w (after: %w)", rerr, werr)
		}
		_, _ = tx.ExecContext(ctx, s.db.Rebind(`RELEASE SAVEPOINT pattern_row`))
		if !isUniqueViolation(werr) {
			return nil, werr
		}
		dup, derr := s.dupActivePatternTx(ctx, tx, project, messageRe, traceRe, excludeID)
		if derr != nil {
			return nil, fmt.Errorf("dedup probe after the unique violation (%w): %w", werr, derr)
		}
		if dup == "" {
			return conflict("an active custom pattern with this regex pair already exists"), nil
		}
		return conflict("an active custom pattern with this regex pair already exists (%s)", dup), nil
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`RELEASE SAVEPOINT pattern_row`)); err != nil {
		return nil, fmt.Errorf("release savepoint pattern_row: %w", err)
	}
	return nil, nil
}

// --- the budget (design 2, B1) ------------------------------------------------------

// patternSaveBudget bounds each pattern verb's write transaction, from
// BeginTx to Commit: past it database/sql rolls the transaction back (on
// SQLite the single writer is released) and the verb answers 503
// pattern-save-timeout. A package variable so the pin can shorten it.
// Why 60 s: it caps how long one verb holds or waits for the writer,
// and so every other writer's stall. The audit rows after the commit
// and the reload ride the caller's context — a save that commits near
// the budget still writes its rows.
var patternSaveBudget = 60 * time.Second

// patternSaveRetryAfterSeconds is the Retry-After hint on the budget's
// 503 — the busy-class value (ingest's storage-busy 503s carry the same).
const patternSaveRetryAfterSeconds = 2

// patternSaveTimeout is the budget's answer: an honest 503 (the write
// transaction was rolled back; nothing changed), never a hang until the
// client gives up.
func patternSaveTimeout() *ingest.APIError {
	return &ingest.APIError{Status: 503, Code: "pattern-save-timeout",
		Message: fmt.Sprintf("the save waited longer than %d s for the database and was rolled back; nothing changed; retry",
			int(patternSaveBudget/time.Second)),
		Guidance:          "Retry the save; if it times out again, another writer is holding the database",
		RetryAfterSeconds: patternSaveRetryAfterSeconds}
}

// beginPatternSaveTx opens a pattern verb's write transaction under
// patternSaveBudget. The returned context is the one every statement of
// the transaction runs on — BeginTx, the writes, the Commit — so a
// statement blocked past the budget is cut and the transaction rolled
// back; the caller's context is the one the rows after the commit ride
// (the audits, the reload). done releases the budget's timer (the verbs
// call it at the commit, and again in their defer). A BeginTx that
// outlives the budget already answers the 503.
func (s *Service) beginPatternSaveTx(ctx context.Context) (*sql.Tx, context.Context, context.CancelFunc, error) {
	save, cancel := context.WithTimeout(ctx, patternSaveBudget)
	tx, err := s.db.Write.BeginTx(save, nil)
	if err != nil {
		err = patternSaveErr(ctx, save, err)
		cancel()
		return nil, nil, nil, err
	}
	return tx, save, cancel, nil
}

// patternSaveErr answers a failed save: the 503 when the BUDGET expired
// under a live caller (database/sql has rolled the transaction back:
// nothing changed); every other error as it is. A cancel of the caller's
// own context keeps the answer it always had (the caller is done, the
// save is not the one speaking), and a typed refusal the verb authored
// — a 404, a 409, a breadth ask — is never re-dressed as the budget's.
func patternSaveErr(caller, save context.Context, err error) error {
	if err == nil || caller.Err() != nil || !errors.Is(save.Err(), context.DeadlineExceeded) {
		return err
	}
	var apiErr *ingest.APIError
	if errors.As(err, &apiErr) {
		return err
	}
	return patternSaveTimeout()
}
