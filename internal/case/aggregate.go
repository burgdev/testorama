package testcase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// caseStats is the deterministic recompute of one case's aggregates — a pure
// function of the stored result and testRun rows (see package doc). Maintain,
// rebuild replay (add-storage-ops) and reconcile all call the same compute.
type caseStats struct {
	currentStatus   string
	currentResultID string
	lastTestRunID   string
	lastSeen        int64 // max result created_at (any result, not just latest)
	runs            int64 // testRuns with >=1 remaining result
	flakyEver       int64 // all-time testRuns with retry status disagreement

	windowTestRuns     int64
	windowFlakyTestRun int64
	flakyPct           float64

	durations [][]int64 // RLE multiset [[duration,count],...] sorted by duration
	p50, p95  int64

	flakyByTestRun map[string]bool   // per-testRun flag (recount semantics)
	testRunLatest  map[string]string // testRun id → that testRun's own latest result id
}

// testRunAccum groups one case's results within one testRun, in testRun order.
type testRunAccum struct {
	testRunID string
	created   int64 // testRun created_at (window ordering)

	statuses  map[string]bool
	flakyHint bool // latest result's parser hint

	// latest result of the case in this testRun (highest seq — the same row
	// ingest flags is_latest=1); tracked for current_status, durations, events.
	latestID        string
	latestStatus    string
	latestDur       int64
	latestCreatedAt int64
	latestSeq       int64
}

// errClaimLost marks a lost claim race (INSERT ... ON CONFLICT DO NOTHING
// affected 0 rows — a concurrent writer created the row first).
var errClaimLost = errors.New("claim lost to concurrent writer")

// queryer is the shared read surface of *sql.Tx and *sql.DB pools — compute
// functions run identically inside maintenance transactions and on the read
// pool during reconcile.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// computeCase recomputes one case's stats from the result rows. w is the
// case's project window.
func (m *Maintainer) computeCase(ctx context.Context, q queryer, caseID string, w Window) (*caseStats, error) {
	st := &caseStats{flakyByTestRun: map[string]bool{}, testRunLatest: map[string]string{}}
	rows, err := q.QueryContext(ctx, m.db.Rebind(`
		SELECT r.id, r.testrun_id, r.status, r.flaky_hint, r.duration_ms,
		       r.created_at, r.seq, l.created_at, COALESCE(l.external_ref, '')
		FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		WHERE r.case_id = ? AND r.hidden = 0 AND l.hidden = 0
		ORDER BY l.created_at, COALESCE(l.external_ref, ''), r.seq, r.id`), caseID)
	if err != nil {
		return nil, fmt.Errorf("scan results for case %s: %w", caseID, err)
	}
	defer rows.Close()

	var order []*testRunAccum
	byTestRun := map[string]*testRunAccum{}
	for rows.Next() {
		var id, testRunID, status string
		var flakyHint int
		var dur, created, seq, testRunCreated int64
		if err := rows.Scan(&id, &testRunID, &status, &flakyHint, &dur, &created, &seq, &testRunCreated,
			new(sql.NullString) /* external_ref, ordering only */); err != nil {
			return nil, fmt.Errorf("scan result row for case %s: %w", caseID, err)
		}
		if created > st.lastSeen {
			st.lastSeen = created
		}
		acc, ok := byTestRun[testRunID]
		if !ok {
			acc = &testRunAccum{testRunID: testRunID, created: testRunCreated, statuses: map[string]bool{}}
			byTestRun[testRunID] = acc
			order = append(order, acc)
		}
		acc.statuses[status] = true
		// Rows arrive in (seq, id) order within the testRun: the last write
		// per field is the testRun-latest result.
		acc.latestID, acc.latestStatus, acc.latestDur = id, status, dur
		acc.latestCreatedAt, acc.latestSeq = created, seq
		acc.flakyHint = flakyHint != 0
		st.testRunLatest[testRunID] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate results for case %s: %w", caseID, err)
	}

	st.runs = int64(len(order))
	if st.runs == 0 {
		return st, nil // no remaining results: zeroed stats (queries COALESCE)
	}

	// Durations: one per testRun (its latest result), RLE-encoded sorted.
	durs := make([]int64, 0, len(order))
	for _, acc := range order {
		durs = append(durs, acc.latestDur)
	}
	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	st.durations = rleEncodeCapped(durs, m.durCap)
	st.p50 = rlePercentile(st.durations, 50)
	st.p95 = rlePercentile(st.durations, 95)

	// current_status: the most recently ingested testRun-latest result — the
	// same (created_at DESC, seq DESC) order the pre-aggregate query used,
	// with the result id as a deterministic final tiebreak.
	cur := order[0]
	for _, acc := range order[1:] {
		switch {
		case acc.latestCreatedAt > cur.latestCreatedAt,
			acc.latestCreatedAt == cur.latestCreatedAt && acc.latestSeq > cur.latestSeq,
			acc.latestCreatedAt == cur.latestCreatedAt && acc.latestSeq == cur.latestSeq && acc.latestID > cur.latestID:
			cur = acc
		}
	}
	st.currentStatus, st.currentResultID, st.lastTestRunID = cur.latestStatus, cur.latestID, cur.testRunID

	// Window + flaky flags (recount semantics: statuses disagreed OR the
	// testRun-latest result carries a parser flaky hint).
	const msPerDay = 24 * 60 * 60 * 1000
	cutoff := st.lastSeen - int64(w.Days)*msPerDay
	for i := len(order) - 1; i >= 0; i-- { // newest testRun first
		acc := order[i]
		disagree := len(acc.statuses) > 1
		if disagree {
			st.flakyEver++
		}
		if disagree || acc.flakyHint {
			st.flakyByTestRun[acc.testRunID] = true
		}
		rank := int64(len(order) - i)
		if rank <= int64(w.TestRuns) || acc.created >= cutoff {
			st.windowTestRuns++
			if st.flakyByTestRun[acc.testRunID] {
				st.windowFlakyTestRun++
			}
		}
	}
	if st.windowTestRuns > 0 {
		st.flakyPct = float64(st.windowFlakyTestRun) / float64(st.windowTestRuns)
	}
	return st, nil
}

// windowFor resolves a project's trailing window (case_window_config row or
// suite defaults). A stored 0 disables that dimension. Negative values are
// a hard error, not a silent fallback: they cannot be written through the
// CHECK constraint (migration 00005), and a row that smuggled one in
// (offline edit, cross-dialect restore) must fail loudly rather than
// quietly switch the case to suite defaults.
func (m *Maintainer) windowFor(ctx context.Context, q queryer, projectID string) (Window, error) {
	var lw, dw int
	err := q.QueryRowContext(ctx, m.db.Rebind(
		`SELECT window_testruns, window_days FROM case_window_config WHERE project_id = ?`),
		projectID).Scan(&lw, &dw)
	if errors.Is(err, sql.ErrNoRows) {
		return Window{TestRuns: DefaultWindowTestRuns, Days: DefaultWindowDays}, nil
	}
	if err != nil {
		return Window{}, fmt.Errorf("read case_window_config for %s: %w", projectID, err)
	}
	return resolveWindow(lw, dw)
}

// resolveWindow validates one stored override pair. 0 disables that
// dimension; negatives are rejected with a clear error (see windowFor).
func resolveWindow(lw, dw int) (Window, error) {
	w := Window{TestRuns: DefaultWindowTestRuns, Days: DefaultWindowDays}
	if lw < 0 || dw < 0 {
		return w, fmt.Errorf("case_window_config: negative values (window_testruns=%d, window_days=%d) are invalid — write 0 to disable a dimension", lw, dw)
	}
	w.TestRuns, w.Days = lw, dw
	return w, nil
}

// Maintain recomputes the aggregates of the given cases inside the caller's
// transaction, detects status transitions against the previously stored
// current_status, and emits case.status_changed events through emit (same
// transaction — atomic with the results that caused them). testRunID is the
// testRun being ingested/finished (flaky detection is per case+testRun);
// reason is recorded as updated_reason.
//
// Idempotent and deterministic: re-running Maintain on unchanged inputs
// yields identical aggregates and no further events.
func (m *Maintainer) Maintain(ctx context.Context, tx *sql.Tx, projectID, testRunID string,
	caseIDs []string, now int64, reason string, emit func(events.Event) error) error {
	if len(caseIDs) == 0 {
		return nil
	}
	ids := append([]string(nil), caseIDs...)
	sort.Strings(ids) // deterministic maintenance order

	w, err := m.windowFor(ctx, tx, projectID)
	if err != nil {
		return err
	}
	// Repair backfills recompute values but fire no events: a repair fixes
	// wrong data (drift, pre-migration rows) — replaying historical
	// transitions into the outbox would lie to consumers about what
	// happened and when.
	emitEvents := reason != ReasonRepair
	for _, caseID := range ids {
		st, err := m.computeCase(ctx, tx, caseID, w)
		if err != nil {
			return err
		}
		var prevStatus string
		rowExists := true
		if err := tx.QueryRowContext(ctx, m.db.Rebind(
			`SELECT current_status FROM case_aggregates WHERE case_id = ?`), caseID).Scan(&prevStatus); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("read aggregate for case %s: %w", caseID, err)
			}
			prevStatus, rowExists = "", false
		}

		// Status transition (spec 01 kinds; canonical order in the const
		// block). Judged on the case's settled current status, not on
		// individual retry rows. The emission is guarded by an atomic claim
		// on the stored row (see claimTransition): under concurrent PG
		// writers on different testRuns, the loser's stale prev_status must
		// not double-fire the winner's transition.
		if emitEvents {
			if kind := transitionKind(prevStatus, st.currentStatus); kind != "" {
				owned, _, err := m.claimTransition(ctx, tx, projectID, caseID, prevStatus, rowExists, st, now, reason)
				if err != nil {
					return err
				}
				if owned {
					if err := m.emitStatusChanged(ctx, tx, emit, projectID, st.lastTestRunID, caseID,
						kind, prevStatus, st.currentStatus, st.currentResultID, now); err != nil {
						return err
					}
				}
				// !owned: a concurrent writer owns this transition (our
				// prev_status was stale). Its event covers the change; our
				// aggregate upsert below still lands, and the next maintenance
				// or reconcile converges the union.
			}

			// TestRun-level flakiness: once per case+testRun (unique index below
			// is the belt-and-braces guard for concurrent writers).
			if testRunID != "" && st.flakyByTestRun[testRunID] {
				var one int
				err := tx.QueryRowContext(ctx, m.db.Rebind(
					`SELECT 1 FROM case_status_history WHERE case_id = ? AND testrun_id = ? AND kind = 'flaky'`),
					caseID, testRunID).Scan(&one)
				if errors.Is(err, sql.ErrNoRows) {
					// The flaky event carries the flaky testRun's OWN latest
					// result (the attempt that settled the disagreement), not
					// the case-latest — which may belong to a different,
					// newer testRun.
					flakyResult := st.testRunLatest[testRunID]
					if flakyResult == "" {
						flakyResult = st.currentResultID
					}
					if err := m.emitStatusChanged(ctx, tx, emit, projectID, testRunID, caseID,
						KindFlaky, "", st.currentStatus, flakyResult, now); err != nil {
						return err
					}
				}
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("read flaky history for case %s: %w", caseID, err)
				}
			}
		}

		if err := m.upsertAggregate(ctx, tx, projectID, caseID, st, now, reason, false); err != nil {
			return err
		}
	}
	return nil
}

// upsertAggregate writes one case's recomputed aggregate row. With
// onConflictDoNothing it doubles as the missing-row transition claim
// (claimTransition): INSERT ... ON CONFLICT DO NOTHING reports 0 rows when
// a concurrent creator won the row — see the RowsAffected note there.
func (m *Maintainer) upsertAggregate(ctx context.Context, tx *sql.Tx, projectID, caseID string,
	st *caseStats, now int64, reason string, onConflictDoNothing bool) error {
	payload, err := json.Marshal(st.durations)
	if err != nil {
		return fmt.Errorf("marshal durations for case %s: %w", caseID, err)
	}
	conflict := `ON CONFLICT (case_id) DO UPDATE SET
				current_status = excluded.current_status,
				last_seen = excluded.last_seen,
				last_testrun_id = excluded.last_testrun_id,
				runs = excluded.runs,
				flaky_ever = excluded.flaky_ever,
				window_testruns = excluded.window_testruns,
				window_flaky_testruns = excluded.window_flaky_testruns,
				flaky_pct = excluded.flaky_pct,
				durations_json = excluded.durations_json,
				duration_p50 = excluded.duration_p50,
				duration_p95 = excluded.duration_p95,
				updated_at = excluded.updated_at,
				updated_reason = excluded.updated_reason`
	if onConflictDoNothing {
		conflict = `ON CONFLICT (case_id) DO NOTHING`
	}
	res, err := tx.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen,
			last_testrun_id, runs, flaky_ever, window_testruns, window_flaky_testruns,
			flaky_pct, durations_json, duration_p50, duration_p95, updated_at, updated_reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`+conflict),
		caseID, projectID, st.currentStatus, st.lastSeen, st.lastTestRunID,
		st.runs, st.flakyEver, st.windowTestRuns, st.windowFlakyTestRun, st.flakyPct,
		string(payload), st.p50, st.p95, now, reason)
	if err != nil {
		return fmt.Errorf("upsert aggregate for case %s: %w", caseID, err)
	}
	if onConflictDoNothing {
		if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
			return errClaimLost
		}
	}
	return nil
}

// claimTransition atomically claims the right to emit one status
// transition for a case — the upsert-guard against double-firing under
// concurrent PG writers (spec 01: serialized same-testRun writers are
// covered by the testRun-row lock; DIFFERENT-testRun writers race here).
//
// Semantics by row state:
//   - row missing: the claim INSERTs the full recomputed row with ON
//     CONFLICT DO NOTHING. Winner (1 row) owns the new_failure emission; a
//     loser (0 rows — concurrent creator won) re-reads the winner's status
//     and re-decides the transition against it.
//   - row present: the claim is a compare-and-set UPDATE — set
//     current_status = to WHERE case_id = ? AND current_status = from.
//     On Postgres, a blocked claim UPDATE re-evaluates the WHERE clause
//     against the committed row after the lock holder commits (read
//     committed), so exactly one of the racing writers gets 1 row back.
//     On SQLite the single serialized writer means claims only fail when
//     the predicate is genuinely stale (the unit-test path).
//
// Returns (owned, currentStoredStatus, err); currentStoredStatus is only
// meaningful when owned is false.
func (m *Maintainer) claimTransition(ctx context.Context, tx *sql.Tx, projectID, caseID, from string,
	rowExists bool, st *caseStats, now int64, reason string) (bool, string, error) {
	if !rowExists {
		// Claim-by-insert: the full recomputed row, conflict-do-nothing.
		// Inserting it means this transaction owns the new_failure emission.
		err := m.upsertAggregate(ctx, tx, projectID, caseID, st, now, reason, true)
		if err == nil {
			return true, "", nil
		}
		if !errors.Is(err, errClaimLost) {
			return false, "", err
		}
		// Lost the insert race: re-read the winner's status and re-decide
		// against it (same tx, fresh statement).
		var cur string
		if err := tx.QueryRowContext(ctx, m.db.Rebind(
			`SELECT current_status FROM case_aggregates WHERE case_id = ?`), caseID).Scan(&cur); err != nil {
			return false, "", fmt.Errorf("re-read aggregate for case %s: %w", caseID, err)
		}
		if cur == st.currentStatus {
			// The concurrent creator landed the same status (e.g. both
			// failing): the new_failure is its event, not ours.
			return false, cur, nil
		}
		// Different settled status: fall through to the CAS path with the
		// winner's status as the honest `from`.
		from = cur
	}
	res, err := tx.ExecContext(ctx, m.db.Rebind(
		`UPDATE case_aggregates SET current_status = ? WHERE case_id = ? AND current_status = ?`),
		st.currentStatus, caseID, from)
	if err != nil {
		return false, "", fmt.Errorf("claim transition for case %s: %w", caseID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("claim transition for case %s: rows: %w", caseID, err)
	}
	if n == 1 {
		return true, "", nil
	}
	// Lost the race: report the row's actual status so the caller can
	// re-decide (and skip emitting against its stale view).
	var cur string
	if err := tx.QueryRowContext(ctx, m.db.Rebind(
		`SELECT current_status FROM case_aggregates WHERE case_id = ?`), caseID).Scan(&cur); err != nil {
		return false, "", fmt.Errorf("re-read aggregate for case %s: %w", caseID, err)
	}
	return false, cur, nil
}

// emitStatusChanged writes the event_outbox row (through the caller's emit,
// so it lands in the same transaction) and its case_status_history row.
// The flaky kind omits the empty "from" key (there is no from-status — the
// payload stays additive-safe for consumers).
func (m *Maintainer) emitStatusChanged(ctx context.Context, tx *sql.Tx, emit func(events.Event) error,
	projectID, testRunID, caseID, kind, from, to, resultID string, now int64) error {
	var stableKey string
	if err := tx.QueryRowContext(ctx, m.db.Rebind(
		`SELECT stable_key FROM test_cases WHERE id = ?`), caseID).Scan(&stableKey); err != nil {
		return fmt.Errorf("read case row %s for event: %w", caseID, err)
	}
	payload := map[string]any{
		"caseId": caseID, "stableKey": stableKey, "kind": kind,
		"to": to, "resultId": resultID,
	}
	if kind != KindFlaky {
		payload["from"] = from // "" only for new_failure (first sighting)
	}
	if err := emit(events.New(events.TestCaseStatusChanged, projectID, testRunID, payload)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO case_status_history (id, case_id, project_id, testrun_id, result_id,
			kind, from_status, to_status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		ids.New(), caseID, projectID, testRunID, resultID, kind, from, to, now)
	if err != nil {
		return fmt.Errorf("insert case_status_history (%s) for case %s: %w", kind, caseID, err)
	}
	return nil
}

// transitionKind classifies a settled current-status transition into the
// spec 01 kinds. Regression only from a passing state; new_failure for a
// first sighting or from skipped/unknown; recovered from failing to passed;
// failed↔broken stays silent (no change in failure state); skipped/unknown
// targets never classify.
func transitionKind(from, to string) string {
	failing := func(s string) bool {
		return s == string(model.StatusFailed) || s == string(model.StatusBroken)
	}
	switch {
	case failing(to):
		switch {
		case from == "", from == string(model.StatusSkipped), from == string(model.StatusUnknown):
			return KindNewFailure
		case from == string(model.StatusPassed):
			return KindRegression
		default:
			return "" // already failing
		}
	case to == string(model.StatusPassed) && failing(from):
		return KindRecovered
	}
	return ""
}

// rleEncode run-length-encodes an ascending duration list.
func rleEncode(sorted []int64) [][]int64 {
	out := [][]int64{}
	for _, d := range sorted {
		if n := len(out); n > 0 && out[n-1][0] == d {
			out[n-1][1]++
			continue
		}
		out = append(out, []int64{d, 1})
	}
	return out
}

// rleEncodeCapped RLE-encodes an ascending duration list with a hard bound
// on distinct entries (DefaultDurationCap by default). When the raw
// distinct count exceeds cap, durations are quantized to the smallest
// power-of-ten millisecond bucket that brings the distinct-bucketed count
// within cap (starting at 100ms). Quantization is a pure function of the
// input multiset and cap — deterministic and rebuild-stable — and a
// monotonically non-decreasing elementwise map, so nearest-rank
// percentile POSITIONS are preserved exactly and each reported percentile
// reads low by less than one bucket (the documented accuracy tradeoff:
// bounded JSON size in exchange for sub-bucket duration precision).
func rleEncodeCapped(sorted []int64, cap int) [][]int64 {
	if cap <= 0 {
		cap = DefaultDurationCap
	}
	rle := rleEncode(sorted)
	if len(rle) <= cap {
		return rle
	}
	for bucket := int64(100); ; bucket *= 10 {
		out := [][]int64{}
		for _, d := range sorted {
			q := d / bucket * bucket
			if n := len(out); n > 0 && out[n-1][0] == q {
				out[n-1][1]++
				continue
			}
			out = append(out, []int64{q, 1})
		}
		if len(out) <= cap || bucket > 1<<50 {
			return out // bounded (or inputs beyond any realistic duration)
		}
	}
}

// rlePercentile reproduces the previous Go-side nearest-rank EXACTLY,
// including its 0-based indexing quirk: idx = (p*n+99)/100 clamped to n-1
// selects the sorted[idx] element — rank idx+1 in 1-based terms. Equivalence
// with the pre-aggregate API values depends on this exact formula.
func rlePercentile(rle [][]int64, p int) int64 {
	var total int64
	for _, e := range rle {
		total += e[1]
	}
	if total == 0 {
		return 0
	}
	idx := (int64(p)*total + 99) / 100 // 0-based element index (legacy)
	if idx >= total {
		idx = total - 1
	}
	var seen int64
	for _, e := range rle {
		seen += e[1]
		if idx < seen { // the entry covering 0-based position idx
			return e[0]
		}
	}
	return rle[len(rle)-1][0] // unreachable; defensive
}
