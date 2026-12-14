// Hiding & deletion (openspec add-deletion-hiding): the write plane for
// the reversible HIDE flag on the three granularities — testrun, result,
// case — plus the purge-eligible marker (DELETE = hide + purge intent;
// the GC retention pass does the irreversible removal after its grace
// window, anchored at hidden_at).
//
// The snapshot-law exception (user-gated Option A): hiding a RESULT
// re-derives the parent run's stored counters through the EXISTING
// verdict seam (RefreshVerdict for a live run, RefreshCounters for a
// frozen one — the same split the ingest straggler path uses). It is the
// one sanctioned human-action counter rewrite; the verdict and the
// known/new fail split of a FINISHED run stay frozen (RefreshCounters
// carries them through untouched). Hiding a RUN re-derives nothing of
// the runs' own data — it only exits aggregates (the query-plane
// predicate + one case-maintenance pass so case stats never lag).
//
// Every action is audited with before-values — the counters included,
// because the counter rewrite is exactly what the audit must explain.
// Hidden flags are DECISION state: the snapshot plane serializes them
// and the rebuild replay re-applies them after re-ingest.
package ingest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/model"
)

// HideTarget names one hiding granularity.
type HideTarget string

const (
	HideRun    HideTarget = "testrun"
	HideResult HideTarget = "result"
	HideCase   HideTarget = "testcase"
)

// Audit actions (audit_log rows; the actor carries the principal).
const (
	AuditHideRun      = "testrun.hide"
	AuditUnhideRun    = "testrun.unhide"
	AuditHideResult   = "result.hide"
	AuditUnhideResult = "result.unhide"
	AuditHideCase     = "testcase.hide"
	AuditUnhideCase   = "testcase.unhide"
	// AuditResurrectCase is the ingest-side auto-unhide (actor=system):
	// a hidden case seen again in a NEW ingest result comes back.
	AuditResurrectCase = "testcase.resurrect"
)

// ReasonHide is the case-layer maintenance reason for flag flips (the
// aggregate's updated_reason column; free text, no CHECK).
const ReasonHide = "hide"

// HiddenState is the flag block shared by all three hidden-bearing
// tables (the API-facing projection of the five columns).
type HiddenState struct {
	Hidden       bool   `json:"hidden"`
	HiddenBy     string `json:"hiddenBy,omitempty"`
	HiddenAt     int64  `json:"hiddenAt,omitempty"`
	HiddenReason string `json:"hiddenReason,omitempty"`
	Purge        bool   `json:"purge,omitempty"`
}

// HideOutcome reports one hide/unhide action's effect: the target's
// hidden state after the write and the parent run's counters
// before/after (result actions re-derive them — Option A).
type HideOutcome struct {
	Target      HideTarget    `json:"target"`
	ID          string        `json:"id"`
	ProjectID   string        `json:"projectId"`
	TestRunID   string        `json:"testRunId,omitempty"`
	After       HiddenState   `json:"after"`
	CountersOld *model.Counts `json:"countersBefore,omitempty"`
	CountersNew *model.Counts `json:"countersAfter,omitempty"`
}

// hiddenCols is the flag block every hidden-bearing table selects.
const hiddenCols = "hidden, hidden_by, hidden_at, hidden_reason, purge"

// SetHidden flips one entity's hide flag (hide when hidden=true, unhide
// when false). purge marks delete intent (only meaningful while hiding;
// unhiding always clears it — a delete undone is a hidden row no more).
// actor/reason land in the columns and the audit row; the audit row also
// carries the before-values, counters included.
func (s *Service) SetHidden(ctx context.Context, org string, target HideTarget, project, id string,
	hidden, purge bool, actor, reason string) (*HideOutcome, *APIError) {
	if len(reason) > 2000 {
		return nil, apiErr(400, "bad-reason", "reason exceeds 2000 characters", "shorten the reason")
	}
	now := nowMillis()

	var out *HideOutcome
	var aerr *APIError
	var recordAudit func()
	commit := func() error {
		tx, terr := s.db.Write.BeginTx(ctx, nil)
		if terr != nil {
			return terr
		}
		defer func() { _ = tx.Rollback() }()
		var apiErr *APIError
		out, apiErr = s.setHiddenTx(ctx, tx, target, project, id, hidden, purge, actor, reason, now, &recordAudit)
		if apiErr != nil {
			aerr = apiErr
			return errStopRetry
		}
		return tx.Commit()
	}
	if _, err := retryOnBusy(ctx, 3, busyRetryPause, func() (struct{}, error) {
		return struct{}{}, commit()
	}); err != nil {
		if aerr != nil {
			return nil, aerr
		}
		if !errors.Is(err, errStopRetry) {
			return nil, s.internalErr(err)
		}
	}
	// The audit row lands only for the COMMITTED action (a rolled-back
	// attempt re-builds the entry; the last one wins).
	if recordAudit != nil {
		recordAudit()
	}
	return out, nil
}

// errStopRetry aborts the busy-retry wrapper: an API-level error inside
// the transaction is final (a 404 never becomes a busy retry).
var errStopRetry = errors.New("api error inside transaction")

// setHiddenTx is the transactional core: flag flip, Option A counter
// re-derivation, case maintenance, event + audit.
// setHiddenTx binds every lookup to the path project (project isolation:
// a foreign project's entity id is a 404, never a cross-project write).
// The audit row is DEFERRED: building it inside the transaction is fine,
// recording it is not (the writer runs on the same write pool the tx
// holds a connection from — recording in-tx deadlocks a single-connection
// pool). SetHidden records it after the commit, best-effort like every
// audit path.
func (s *Service) setHiddenTx(ctx context.Context, tx *sql.Tx, target HideTarget, project, id string,
	hidden, purge bool, actor, reason string, now int64, recordAudit *func()) (*HideOutcome, *APIError) {
	q := s.db.Rebind
	emit := func(e events.Event) error { return s.emit(ctx, tx, e) }

	var rowProject, testRunID string
	var before, after HiddenState
	var countersOld, countersNew model.Counts
	var haveCounters bool
	var caseMaint []string // case ids needing aggregate maintenance
	var eventType string

	switch target {
	case HideRun:
		var hiddenAt sql.NullInt64
		err := tx.QueryRowContext(ctx, q(`SELECT project_id, cnt_passed, cnt_failed, cnt_broken,
				cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails, `+hiddenCols+`
			FROM testruns WHERE id = ? AND project_id = ?`), id, project).
			Scan(&rowProject, &countersOld.Passed, &countersOld.Failed, &countersOld.Broken,
				&countersOld.Skipped, &countersOld.Unknown, &countersOld.Total, &countersOld.Flaky,
				&countersOld.KnownFails, &countersOld.NewFails,
				&before.Hidden, &before.HiddenBy, &hiddenAt, &before.HiddenReason, &before.Purge)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFoundAPI("test run", id)
		}
		if err != nil {
			return nil, s.internalErr(err)
		}
		before.HiddenAt = hiddenAt.Int64
		if err := writeHidden(ctx, tx, q, "testruns", id, hidden, purge, actor, reason, now, &after); err != nil {
			return nil, s.internalErr(err)
		}
		// Counters/verdict of THIS run are untouched (Option A scopes the
		// rewrite to result-hides only); the run merely exits aggregates.
		countersNew, haveCounters = countersOld, true
		testRunID = id
		eventType = pickEvent(hidden, events.TestRunHidden, events.TestRunUnhidden)
		// The run's cases exit the case-layer aggregates: one maintenance
		// pass recomputes them from the hidden-aware scan.
		cids, qerr := distinctCaseIDs(ctx, tx, q,
			`SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ?`, id)
		if qerr != nil {
			return nil, s.internalErr(qerr)
		}
		caseMaint = cids

	case HideResult:
		var hiddenAt sql.NullInt64
		var caseID string
		err := tx.QueryRowContext(ctx, q(`SELECT project_id, testrun_id, case_id, `+hiddenCols+`
			FROM test_results WHERE id = ? AND project_id = ?`), id, project).
			Scan(&rowProject, &testRunID, &caseID,
				&before.Hidden, &before.HiddenBy, &hiddenAt, &before.HiddenReason, &before.Purge)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFoundAPI("result", id)
		}
		if err != nil {
			return nil, s.internalErr(err)
		}
		before.HiddenAt = hiddenAt.Int64
		if err := writeHidden(ctx, tx, q, "test_results", id, hidden, purge, actor, reason, now, &after); err != nil {
			return nil, s.internalErr(err)
		}
		// The is_latest law (upload-dedup review finding 1): latest is a
		// property of the case's VISIBLE chain, never of a hidden row. The
		// hidden row loses the flag and the newest visible attempt takes it
		// (a hide promotes the predecessor, an unhide restores the returned
		// row when it is newest), retry_of relinking so the chain never
		// dangles into hidden rows — the repair collapse's own semantics.
		// This runs BEFORE the counter seam so RefreshVerdict's
		// is_latest-paired known-fails math agrees with recountTx's
		// last-visible-attempt derivation.
		if hidden {
			if _, err := tx.ExecContext(ctx, q(`UPDATE test_results SET is_latest = 0 WHERE id = ?`), id); err != nil {
				return nil, s.internalErr(err)
			}
		}
		if err := s.rethreadCaseTx(ctx, tx, testRunID, caseID); err != nil {
			return nil, s.internalErr(err)
		}
		// Option A: the parent run's stored counters re-derive (live runs
		// recompute the verdict too — no frozen snapshot exists; frozen
		// runs keep verdict + known/new, exactly like a straggler batch).
		var lifecycle string
		if err := tx.QueryRowContext(ctx, q(`SELECT lifecycle, cnt_passed, cnt_failed, cnt_broken,
				cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails
			FROM testruns WHERE id = ?`), testRunID).
			Scan(&lifecycle, &countersOld.Passed, &countersOld.Failed, &countersOld.Broken,
				&countersOld.Skipped, &countersOld.Unknown, &countersOld.Total, &countersOld.Flaky,
				&countersOld.KnownFails, &countersOld.NewFails); err != nil {
			return nil, s.internalErr(err)
		}
		fresh, rerr := s.refreshForHide(ctx, tx, project, testRunID, lifecycle)
		if rerr != nil {
			return nil, rerr
		}
		countersNew, haveCounters = fresh, true
		eventType = pickEvent(hidden, events.ResultHidden, events.ResultUnhidden)
		caseMaint = []string{caseID}

	case HideCase:
		var hiddenAt sql.NullInt64
		err := tx.QueryRowContext(ctx, q(`SELECT project_id, `+hiddenCols+`
			FROM test_cases WHERE id = ? AND project_id = ?`), id, project).
			Scan(&rowProject, &before.Hidden, &before.HiddenBy, &hiddenAt, &before.HiddenReason, &before.Purge)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFoundAPI("test case", id)
		}
		if err != nil {
			return nil, s.internalErr(err)
		}
		before.HiddenAt = hiddenAt.Int64
		if err := writeHidden(ctx, tx, q, "test_cases", id, hidden, purge, actor, reason, now, &after); err != nil {
			return nil, s.internalErr(err)
		}
		eventType = pickEvent(hidden, events.TestCaseHidden, events.TestCaseUnhidden)

	default:
		return nil, apiErr(400, "bad-hide-target", "unknown hide target "+string(target), "")
	}

	// Case-layer maintenance inside the same transaction: the hidden-aware
	// computeCase recomputes aggregates so case stats (and the stale
	// facet's last_seen input) never lag the flag flip.
	if len(caseMaint) > 0 && s.cases != nil {
		if err := s.cases.Maintain(ctx, tx, project, "", caseMaint, now, ReasonHide, emit); err != nil {
			return nil, s.internalErr(err)
		}
	}

	payload := map[string]any{"actor": actor, "reason": reason, "purge": purge && hidden}
	switch target {
	case HideResult:
		payload["resultId"] = id
		payload["counters"] = countersMap(&countersNew)
	case HideCase:
		payload["caseId"] = id
	}
	if err := emit(events.New(eventType, project, testRunID, payload)); err != nil {
		return nil, s.internalErr(err)
	}

	// Audit (before-values carry the counters — the rewrite is the thing
	// the audit must explain). Built here, recorded by SetHidden AFTER the
	// commit (see the signature note): best-effort by design, like every
	// audit path — a failed row logs loudly; the action stays committed.
	if s.Audit != nil && recordAudit != nil {
		action := hideAction(target, hidden)
		target2, id2 := target, id
		auditBefore := map[string]any{
			"hidden": before.Hidden, "purge": before.Purge,
			"hiddenBy": before.HiddenBy, "hiddenAt": before.HiddenAt, "hiddenReason": before.HiddenReason,
		}
		auditAfter := map[string]any{"hidden": after.Hidden, "purge": after.Purge}
		if haveCounters {
			auditBefore["counters"] = countersMap(&countersOld)
			auditAfter["counters"] = countersMap(&countersNew)
		}
		record := s.Audit
		*recordAudit = func() {
			record(ctx, actor, action, string(target2)+":"+id2, auditBefore, auditAfter)
		}
	}

	return &HideOutcome{Target: target, ID: id, ProjectID: rowProject, TestRunID: testRunID,
		After: after, CountersOld: auditCounts(haveCounters, countersOld),
		CountersNew: auditCounts(haveCounters, countersNew)}, nil
}

// refreshForHide re-derives one run's stored counters after a result's
// hidden flag flipped (Option A): live runs recompute everything
// (RefreshVerdict), frozen runs keep the verdict + known/new split and
// take plain counters only (RefreshCounters) — the straggler-batch split.
func (s *Service) refreshForHide(ctx context.Context, tx *sql.Tx, project, testRunID, lifecycle string) (model.Counts, *APIError) {
	var fresh model.Counts
	var err error
	if lifecycle == string(model.LifecycleLive) {
		fresh, err = RefreshVerdict(ctx, tx, s.db.Rebind, project, testRunID)
	} else {
		fresh, err = RefreshCounters(ctx, tx, s.db.Rebind, testRunID)
	}
	if err != nil {
		return fresh, s.internalErr(fmt.Errorf("re-derive counters: %w", err))
	}
	return fresh, nil
}

// writeHidden updates one table's flag block. Unhide clears everything.
// A RE-HIDE keeps the original hidden_at (COALESCE): the purge grace
// window anchors at the FIRST hide — re-hiding must not reset the undo
// window (a delete pressed twice must not gain a fresh grace period).
func writeHidden(ctx context.Context, tx *sql.Tx, q func(string) string,
	table, id string, hidden, purge bool, actor, reason string, now int64, out *HiddenState) error {
	var res sql.Result
	var err error
	if hidden {
		p := 0
		if purge {
			p = 1
		}
		res, err = tx.ExecContext(ctx, q(
			`UPDATE `+table+` SET hidden = 1, hidden_by = ?, hidden_at = COALESCE(hidden_at, ?), hidden_reason = ?, purge = ? WHERE id = ?`),
			actor, now, reason, p, id)
	} else {
		res, err = tx.ExecContext(ctx, q(
			`UPDATE `+table+` SET hidden = 0, hidden_by = '', hidden_at = NULL, hidden_reason = '', purge = 0 WHERE id = ?`), id)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	// Report the EFFECTIVE anchor: a re-hide keeps the original hidden_at
	// (the grace window does not reset), so read it back rather than
	// assuming `now` — the API outcome and the audit row must state the
	// anchor the GC will actually use.
	at := now
	if hidden {
		if err := tx.QueryRowContext(ctx, q(`SELECT hidden_at FROM `+table+` WHERE id = ?`), id).Scan(&at); err != nil {
			return err
		}
	}
	*out = HiddenState{Hidden: hidden, HiddenBy: actor, HiddenAt: at, HiddenReason: reason, Purge: purge && hidden}
	return nil
}

// ResurrectCase is the ingest-side auto-unhide: a hidden case appearing
// in a NEW ingest result comes back (audited, actor=system; the human
// unhide stays available for runs/results — historical facts do not
// resurrect). Runs inside the caller's ingest transaction.
func (s *Service) ResurrectCase(ctx context.Context, tx *sql.Tx, project, caseID, testRunID string, now int64) error {
	q := s.db.Rebind
	res, err := tx.ExecContext(ctx, q(
		`UPDATE test_cases SET hidden = 0, hidden_by = '', hidden_at = NULL, hidden_reason = '', purge = 0
		WHERE id = ? AND hidden = 1`), caseID)
	if err != nil {
		return fmt.Errorf("resurrect case %s: %w", caseID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil // not hidden: nothing to resurrect
	}
	if s.Audit != nil {
		// Queued, not recorded: this runs INSIDE the ingest transaction
		// and the single-connection write pool forbids an in-tx audit
		// write. The commit path (commitBatchRetryBusy) flushes it after
		// Commit and drops it on rollback — the audit row exists exactly
		// when the resurrection does.
		s.queueAudit(func() {
			s.Audit(ctx, events.ActorSystem, AuditResurrectCase, "testcase:"+caseID,
				map[string]any{"hidden": true}, map[string]any{"hidden": false, "resurrectedBy": testRunID})
		})
	}
	return s.emit(ctx, tx, events.New(events.TestCaseResurrected, project, testRunID,
		map[string]any{"caseId": caseID, "testRunId": testRunID}))
}

// distinctCaseIDs collects the case ids of one query (DISTINCT or not —
// callers pass the shape they need).
func distinctCaseIDs(ctx context.Context, tx *sql.Tx, q func(string) string, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, q(query), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var cid string
		if err := rows.Scan(&cid); err != nil {
			return nil, err
		}
		out = append(out, cid)
	}
	return out, rows.Err()
}

// hideAction maps (target, hidden) to the audit action name.
func hideAction(t HideTarget, hidden bool) string {
	switch {
	case t == HideRun && hidden:
		return AuditHideRun
	case t == HideRun:
		return AuditUnhideRun
	case t == HideResult && hidden:
		return AuditHideResult
	case t == HideResult:
		return AuditUnhideResult
	case t == HideCase && hidden:
		return AuditHideCase
	default:
		return AuditUnhideCase
	}
}

func pickEvent(hidden bool, whenHidden, whenUnhidden string) string {
	if hidden {
		return whenHidden
	}
	return whenUnhidden
}

// countersMap renders a counters snapshot for events and audit rows.
func countersMap(c *model.Counts) map[string]any {
	if c == nil {
		return nil
	}
	return map[string]any{
		"passed": c.Passed, "failed": c.Failed, "broken": c.Broken, "skipped": c.Skipped,
		"unknown": c.Unknown, "total": c.Total, "flaky": c.Flaky,
		"knownFails": c.KnownFails, "newFails": c.NewFails,
	}
}

// auditCounts returns nil for absent counters (the case plane carries
// none), the value otherwise — the outcome JSON stays honest.
func auditCounts(have bool, c model.Counts) *model.Counts {
	if !have {
		return nil
	}
	return &c
}

// notFoundAPI is hide.go's 404 (same shape the query plane serves).
func notFoundAPI(what, id string) *APIError {
	return apiErr(404, what+"-not-found", what+" "+id+" not found", "")
}
