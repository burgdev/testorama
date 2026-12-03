// Case-description + label sync (openspec add-case-descriptions-
// versions): the LAST-result sync on the ingest path.
//
// THE RULES this pass implements (all decided in the change spec):
//
//   - LAST = newest by RESULT TIME (stop, else start, else the ingest
//     clock), never ingest order: a late old run never overwrites —
//     description_source_at is the guard, and only a STRICTLY newer
//     result time can write.
//   - Change-only writes: description_hash / description_labels_hash
//     are the sha256 of the stored values; an unchanged value costs
//     ZERO writes (the millions bar — description-less reports and
//     re-ingests never touch test_cases through this pass).
//   - The PIN: a manually edited case (description_pinned=1) is never
//     overwritten by the sync; "reset to latest" (the query plane's
//     ResetCaseDescription) clears the pin and re-syncs.
//   - Label promotion rides the label_kinds registry's use_case flag
//     (no parallel settings list): the newest result's labels of the
//     promoted kinds become the case-level label set, written only
//     when the promoted set changes.
//   - Synced changes append NO revision — revisions are the manual-edit
//     history (the ruling whether synced changes append too is BLOCKED
//     on the owner; the hook stays clean for it: this pass deliberately
//     writes no case_revisions row).
//
// COST: O(batch) in memory + one batched state read (chunks of 500)
// + one registry read + writes only for genuinely changed cases. The
// per-result descriptions land in the SPARSE result_descriptions table
// (never the hot test_results plane) in chunked multi-row inserts.
package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/model"
)

// descState is one case's stored sync state (the batched read).
type descState struct {
	pinned     bool
	descHash   string
	labelsHash string
}

// newestVisibleResultTimeSQL is the sync's write guard (review fixes 4
// + 5): the incoming newest time must be >= the case's TRUE newest
// visible result time — read LIVE from the results this transaction
// already inserted, never from a stored stamp. The stored
// description_source_at only advances when the value CHANGES, so an
// equal-hash newer result leaves it behind — a guard against it let a
// late old run (older result time, different value) overwrite both the
// description and the promoted labels. The live subquery closes the
// hole AND keeps the zero-write property: no bookkeeping writes, the
// probe runs only inside the rare change-write, and the
// ix_results_case index serves it. Hidden results and hidden runs
// never guard (the hiding law).
const newestVisibleResultTimeSQL = `(
	SELECT COALESCE(MAX(CASE WHEN r.stop_ms > 0 THEN r.stop_ms
	                         WHEN r.start_ms > 0 THEN r.start_ms
	                         ELSE r.created_at END), 0)
	FROM test_results r JOIN testruns l ON l.id = r.testrun_id
	WHERE r.case_id = test_cases.id AND r.hidden = 0 AND l.hidden = 0
)`

// caseDescWrite is one case's computed write (emitted only on change).
type caseDescWrite struct {
	caseID     string
	time       int64 // the batch's newest result time for the case (guard input)
	desc       string
	descHash   string
	sourceAt   int64 // result time the description synced from
	labelsJSON string
	labelsHash string
	descChange bool
	labelsNew  bool
}

// ResultTimeMs is a result's TIME for last-wins ordering: stop when
// the adapter stamped it, else start, else the ingest clock (a result
// with no timing carries no execution truth — ingest time is the only
// ordering signal left, and the strictly-newer guard still applies).
func ResultTimeMs(r *model.Result, now int64) int64 {
	if r.StopMs > 0 {
		return r.StopMs
	}
	if r.StartMs > 0 {
		return r.StartMs
	}
	return now
}

// syncCaseDescriptionsTx maintains the case-level description + labels
// for every case this batch touched. Called inside the batch
// transaction after the result inserts (out.results is in execution
// order; caseIDs maps stable key → case id, distinctCases is the id
// list, resultIDs[i] pairs with out.results[i]).
func (s *Service) syncCaseDescriptionsTx(ctx context.Context, tx *sql.Tx,
	projectID string, results []model.Result, resultIDs []string,
	caseIDs map[string]string, distinctCases []string, now int64) error {
	if len(distinctCases) == 0 {
		return nil
	}
	q := s.db.Rebind

	// The promoted kinds (label_kinds.use_case, code defaults merged).
	useCaseKinds, err := s.useCaseLabelKindsTx(ctx, tx, projectID)
	if err != nil {
		return err
	}

	// The cases' stored state, one batched read (chunks of 500 — the
	// same batching latestResultsForCasesTx uses).
	states, err := s.caseDescStatesTx(ctx, tx, distinctCases)
	if err != nil {
		return err
	}

	// Per case: the newest result BY RESULT TIME (equal times keep the
	// later execution-order attempt — out.results is execution-sorted,
	// so a later index wins ties deterministically).
	type newest struct {
		result   *model.Result
		time     int64
		resultID string
	}
	byCase := make(map[string]*newest, len(distinctCases))
	for i := range results {
		r := &results[i]
		key, _ := r.StableKey()
		caseID := caseIDs[key]
		if caseID == "" {
			continue
		}
		t := ResultTimeMs(r, now)
		cur, ok := byCase[caseID]
		if !ok {
			byCase[caseID] = &newest{result: r, time: t, resultID: resultIDs[i]}
			continue
		}
		if t >= cur.time {
			byCase[caseID] = &newest{result: r, time: t, resultID: resultIDs[i]}
		}
	}

	// The writes: only what changed, only when allowed. Every write is
	// guarded IN THE SQL (review fix 4's PG half): description_pinned
	// for the description family (a manual edit racing between the
	// batched read and this UPDATE on Postgres must never be
	// overwritten), and the live newest-result-time probe for BOTH
	// families (the late-old-run guard — fixes 4 and 5).
	writes := make([]caseDescWrite, 0, len(byCase))
	for caseID, nw := range byCase {
		st := states[caseID] // zero value when the case is brand new
		w := caseDescWrite{caseID: caseID, time: nw.time}
		// Description: skipped entirely while pinned; written only on
		// hash change (the SQL guard owns the ordering truth).
		if !st.pinned {
			desc := boundCaseDescription(nw.result.Description)
			h := descHash(desc)
			if h != st.descHash {
				w.desc, w.descHash, w.sourceAt = desc, h, nw.time
				w.descChange = true
			}
		}
		// Labels: always maintained (no pin concept), written only on
		// promoted-set change (same live-time guard — fix 5: a late old
		// run used to flip the promoted labels with no guard at all).
		promoted := model.PromoteCaseLabels(nw.result.Labels, useCaseKinds)
		raw, merr := json.Marshal(promoted)
		if merr != nil {
			return fmt.Errorf("marshal promoted labels for %s: %w", caseID, merr)
		}
		lh := descHash(string(raw))
		if lh != st.labelsHash {
			w.labelsJSON, w.labelsHash, w.labelsNew = string(raw), lh, true
		}
		if w.descChange || w.labelsNew {
			writes = append(writes, w)
		}
	}
	for _, w := range writes {
		// One guarded UPDATE per column family — each guard owns its
		// columns (no cross-clobber between the families).
		if w.descChange {
			if _, err := tx.ExecContext(ctx, q(`
				UPDATE test_cases SET description = ?, description_hash = ?, description_source_at = ?
				WHERE id = ? AND description_pinned = 0
				  AND ? >= `+newestVisibleResultTimeSQL),
				w.desc, w.descHash, w.sourceAt, w.caseID, w.time); err != nil {
				return fmt.Errorf("sync case description %s: %w", w.caseID, err)
			}
		}
		if w.labelsNew {
			if _, err := tx.ExecContext(ctx, q(`
				UPDATE test_cases SET labels_json = ?, description_labels_hash = ?
				WHERE id = ?
				  AND ? >= `+newestVisibleResultTimeSQL),
				w.labelsJSON, w.labelsHash, w.caseID, w.time); err != nil {
				return fmt.Errorf("sync case labels %s: %w", w.caseID, err)
			}
		}
	}
	return nil
}

// storeResultDescriptionsTx lands the batch's non-empty per-result
// descriptions in the sparse side table (chunked multi-row inserts,
// idempotent on the rid PK — re-ingests write nothing). The ingest
// sync itself reads nothing from here (it works from the in-memory
// batch); this is the durable source the case view's per-result
// description and "reset to latest" read.
func (s *Service) storeResultDescriptionsTx(ctx context.Context, tx *sql.Tx,
	org, testRunID string, results []model.Result, resultIDs []string,
	caseIDs map[string]string, now int64) error {
	type row struct {
		rid  int64
		cid  string
		desc string
	}
	var rows []row
	for i := range results {
		if desc := boundCaseDescription(results[i].Description); desc != "" {
			key, _ := results[i].StableKey()
			rows = append(rows, row{rid: model.InternalRid(resultIDs[i]), cid: caseIDs[key], desc: desc})
		}
	}
	if len(rows) == 0 {
		return nil
	}
	q := s.db.Rebind
	const chunk = 100
	for i := 0; i < len(rows); i += chunk {
		end := i + chunk
		if end > len(rows) {
			end = len(rows)
		}
		var b strings.Builder
		args := make([]any, 0, (end-i)*6)
		b.WriteString(`INSERT INTO result_descriptions (result_rid, org_id, testrun_id, case_id, description, created_at) VALUES `)
		for j := i; j < end; j++ {
			if j > i {
				b.WriteByte(',')
			}
			b.WriteString("(?, ?, ?, ?, ?, ?)")
			args = append(args, rows[j].rid, org, testRunID, rows[j].cid, rows[j].desc, now)
		}
		b.WriteString(` ON CONFLICT(result_rid) DO NOTHING`)
		if _, err := tx.ExecContext(ctx, q(b.String()), args...); err != nil {
			return fmt.Errorf("store result descriptions: %w", err)
		}
	}
	return nil
}

// caseDescStatesTx reads the sync state of the given cases in one
// batched pass (chunks of 500).
func (s *Service) caseDescStatesTx(ctx context.Context, tx *sql.Tx, caseIDs []string) (map[string]descState, error) {
	out := make(map[string]descState, len(caseIDs))
	for i := 0; i < len(caseIDs); i += 500 {
		end := i + 500
		if end > len(caseIDs) {
			end = len(caseIDs)
		}
		slice := caseIDs[i:end]
		marks := make([]string, len(slice))
		args := make([]any, 0, len(slice))
		for j, id := range slice {
			marks[j] = "?"
			args = append(args, id)
		}
		rows, err := tx.QueryContext(ctx, s.db.Rebind(
			`SELECT id, description_pinned, description_hash, description_labels_hash
			 FROM test_cases WHERE id IN (`+strings.Join(marks, ",")+`)`), args...)
		if err != nil {
			return nil, fmt.Errorf("read case description states: %w", err)
		}
		for rows.Next() {
			var id string
			var st descState
			var pinned int
			if err := rows.Scan(&id, &pinned, &st.descHash, &st.labelsHash); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the case-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("scan case description state: %w", err)
			}
			st.pinned = pinned == 1
			out[id] = st
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("iterate case description states: %w", err)
		}
		_ = rows.Close()
	}
	return out, nil
}

// descHash is the change-only guard's sha256 (hex) — the shared
// model.DescriptionSyncHash definition (one contract for the sync and
// the manual writes).
func descHash(s string) string {
	return model.DescriptionSyncHash(s)
}

// boundCaseDescription truncates a synced description to the stored
// column's bound (the parse side already dropped junk; this bounds
// honest-but-huge payloads with a visible marker) — rune-safe via
// model.TruncateCaseDescription (review fix 7: a byte cut split
// multibyte characters and Postgres rejected the upload).
func boundCaseDescription(s string) string {
	return model.TruncateCaseDescription(s)
}
