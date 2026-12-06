// Run verdict seam (openspec add-run-verdict-known-fails). The verdict is
// DERIVED, never a primary fact: a failing result (failed or broken,
// latest attempt per case) is "known" when it links to an OPEN defect —
// either a result-level attachment (defect_occurrences, the triage
// consumer's fingerprint match or a suggestion confirm) or a case-level
// link (defect_links, manual or scope-confirmed). Open/closed defect
// state is triage's (internal/triage/defects.go): open = new | known;
// closed = fixed | verified | invalid. This package READS that state and
// derives — it never duplicates defect data.
//
// Snapshot law: verdict + fail counters are computed from defect state at
// the lifecycle=finished transition and STORED; history never rewrites
// (TeamCity-style). Live reads add knownFailsResolvedSince (fails whose
// defects closed after the snapshot) without mutating stored values.
package ingest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/model"
)

// RowQuerier is the minimal runner the verdict SQL needs (*sql.DB and
// *sql.Tx both satisfy it).
type RowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// RowsQuerier is the multi-row half the batched badge read needs
// (*sql.DB and *sql.Tx both satisfy it).
type RowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// defect-open predicate — MUST mirror triage's open-state set
// (internal/triage/defects.go ListDefects: state "" / "open" → IN
// ('new','known')). Drift here changes the verdict derivation silently;
// TestKnownFailsBranches pins the semantics.
const defectOpenStates = "('new','known')"

// A failing latest result is known when an OPEN defect is attached to the
// result or linked to its case. Shared by the snapshot count and the
// live resolved-since count (the NOT-half below).
const knownFailLinkExists = `
	EXISTS (SELECT 1 FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
		WHERE o.result_id = r.id AND d.project_id = ? AND d.state IN ` + defectOpenStates + `)
	OR EXISTS (SELECT 1 FROM defect_links dl JOIN defects d ON d.id = dl.defect_id
		WHERE dl.case_id = r.case_id AND d.project_id = ? AND d.state IN ` + defectOpenStates + `)`

// knownFailLinkExistsBatch is the same known-fail predicate with the
// per-run project bound as a COLUMN (l.project_id) instead of a `?`
// placeholder — the batched badge joins testruns l and computes each
// run's badge in its own project. MUST stay textually aligned with
// knownFailLinkExists above (same tables, same state set); the parity
// test pins the equivalence.
const knownFailLinkExistsBatch = `
	EXISTS (SELECT 1 FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
		WHERE o.result_id = r.id AND d.project_id = l.project_id AND d.state IN ` + defectOpenStates + `)
	OR EXISTS (SELECT 1 FROM defect_links dl JOIN defects d ON d.id = dl.defect_id
		WHERE dl.case_id = r.case_id AND d.project_id = l.project_id AND d.state IN ` + defectOpenStates + `)`

// KnownFailsInRun counts the testRun's failing results (failed | broken,
// latest attempt per case) that link to an open defect at THIS moment.
// It runs inside the caller's transaction on the finish path so the
// snapshot reads the exact transition-time defect state.
func KnownFailsInRun(ctx context.Context, q RowQuerier, rebind func(string) string,
	projectID, testRunID string) (int64, error) {
	var known int64
	err := q.QueryRowContext(ctx, rebind(
		`SELECT COUNT(*) FROM test_results r
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND r.status IN ('failed','broken')
		AND r.hidden = 0
		AND (`+knownFailLinkExists+`)`),
		testRunID, projectID, projectID).Scan(&known)
	return known, err
}

// ResolvedSinceFails counts the testRun's failing results that are no
// longer known (every defect link now closed) but had at least one defect
// close AFTER the finish snapshot (resolved-at > finishedAt). This is the
// LIVE badge — computed at read time, never stored, never mutating the
// snapshot. A defect that closed before the finish never made the fail
// known, so it never counts here.
//
// Close-time semantics: fixed/verified defects carry exact stamps
// (fixed_at / verified_at). An INVALID defect has no dedicated
// invalidated-at stamp in the triage plane — any later edit (category,
// title) bumps updated_at — so its close-time is approximated by
// updated_at and a later edit of an already-invalid defect can promote a
// pre-finish invalidation into the badge. Accepted trade-off (review
// finding: the badge overcounts conservatively and never rewrites the
// stored snapshot; a precise stamp would need a triage-plane column).
func ResolvedSinceFails(ctx context.Context, q RowQuerier, rebind func(string) string,
	projectID, testRunID string, finishedAt int64) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, rebind(
		`SELECT COUNT(*) FROM test_results r
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND r.status IN ('failed','broken')
		AND r.hidden = 0
		AND NOT (`+knownFailLinkExists+`)
		AND ((SELECT COUNT(*) FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
			WHERE o.result_id = r.id AND d.project_id = ?
			AND d.state IN ('fixed','verified','invalid')
			AND COALESCE(d.fixed_at, d.verified_at, d.updated_at) > ?) > 0
		OR (SELECT COUNT(*) FROM defect_links dl JOIN defects d ON d.id = dl.defect_id
			WHERE dl.case_id = r.case_id AND d.project_id = ?
			AND d.state IN ('fixed','verified','invalid')
			AND COALESCE(d.fixed_at, d.verified_at, d.updated_at) > ?) > 0)`),
		testRunID, projectID, projectID, projectID, finishedAt, projectID, finishedAt).Scan(&n)
	return n, err
}

// defect-closed predicate shared by the badge PROBE and the batched
// badge read: the three closed states and the close-time expression
// (exact stamps for fixed/verified, updated_at for invalid — see
// ResolvedSinceFails). MUST stay aligned with the per-run form's state
// set and COALESCE; TestResolvedSinceFailsBatchParity pins it.
const defectClosedStates = "('fixed','verified','invalid')"
const defectClosedAt = "COALESCE(d.fixed_at, d.verified_at, d.updated_at)"

// badgePageRun: one finished run of the page, as testruns states it.
type badgePageRun struct {
	id         string
	project    string
	finishedAt int64
}

// readBadgePage reads the page's FINISHED runs (project + finish
// snapshot) from testruns itself; a live run (no finish snapshot) is
// not returned and never badged.
func readBadgePage(ctx context.Context, q RowsQuerier, rebind func(string) string, testRunIDs []string) ([]badgePageRun, error) {
	ph := make([]string, len(testRunIDs))
	args := make([]any, 0, len(testRunIDs))
	for i, id := range testRunIDs {
		ph[i] = "?"
		args = append(args, id)
	}
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT id, project_id, finished_at FROM testruns
		WHERE id IN (`+strings.Join(ph, ", ")+`) AND finished_at > 0`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]badgePageRun, 0, len(testRunIDs))
	for rows.Next() {
		var r badgePageRun
		if err := rows.Scan(&r.id, &r.project, &r.finishedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// badgeProbe: does any defect of the project sit closed (fixed, verified,
// invalid) with its close time strictly AFTER oldest — the oldest finish
// of the project's runs on the page? The project scope is the badge's
// own boundary (a defect never badges another project's run); the
// strict > is the per-run form's (a close exactly AT the finish never
// badged anything).
func badgeProbe(ctx context.Context, q RowsQuerier, rebind func(string) string, project string, oldest int64) (bool, error) {
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT EXISTS (SELECT 1 FROM defects d
		WHERE d.project_id = ? AND d.state IN `+defectClosedStates+`
		AND `+defectClosedAt+` > ?)`), project, oldest)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, rows.Err()
	}
	// a BOOL: `EXISTS` is boolean on Postgres (pgx hands database/sql a Go
	// bool for OID 16, which an int scan refuses — the code review's F1,
	// proven on postgres:17-alpine) and 0/1 on SQLite (convertible)
	var some bool
	if err := rows.Scan(&some); err != nil {
		return false, err
	}
	return some, rows.Err()
}

// ResolvedSinceFailsBatch is the page-shaped form of ResolvedSinceFails:
// the live badge for every given run, answered in at most three steps
// (improve-dashboards design 2a — the resolved-defects-first probe).
// Each run's badge computes in its OWN project and against its OWN
// finish snapshot, both read from testruns itself, so the two forms
// answer identically — pinned by TestResolvedSinceFailsBatchParity and
// the boundaries of TestResolvedSinceFailsBatchBoundaries. Runs with no
// qualifying fails simply do not appear in the map.
//
//  1. THE PAGE: the given runs' project + finished_at (one read of
//     testruns; live runs — no finish snapshot — drop out here).
//  2. THE PROBE, one per project of the page: does any defect of that
//     project sit closed with its close time after the OLDEST finish
//     of that project's runs on the page? None can badge otherwise, so
//     a "none" answers every badge of that project zero and
//     test_results is never read for it (the measured win: the fixture
//     page spent 93-99 ms walking 6,831 failing results to answer zero
//     badges — its twelve defects are all open).
//  3. THE DRIVEN READ, one over every hit project's runs: it drives
//     from the qualifying closed defects (the few) through their
//     occurrences and case links into the page's failing results (the
//     many), still comparing each defect's close time with ITS run's
//     finish, and counts BY RESULT (a failing result counts once
//     however many qualifying defects link it — the per-run form's
//     COUNT(*) is over results; the UNION dedupes the two link levels
//     and repeated links).
//
// Why a batch at all: the runs list used to run the per-run query once
// per finished row (an N+1 over the page — on Postgres at a 50k-result
// run each read seq-scans test_results; fable review PG-3, 347-625ms
// per page measured). One probe plus at most one driven read replaces
// ≤ limit+1 round trips, and the read runs only when a badge can exist.
func ResolvedSinceFailsBatch(ctx context.Context, q RowsQuerier, rebind func(string) string,
	testRunIDs []string) (map[string]int64, error) {
	out := make(map[string]int64, len(testRunIDs))
	if len(testRunIDs) == 0 {
		return out, nil
	}

	// 1. the page's runs: project + finish snapshot, from testruns itself
	// (the signature keeps []string — virtual pages span projects, and
	// the run row is the truth for both values).
	runs, err := readBadgePage(ctx, q, rebind, testRunIDs)
	if err != nil {
		return nil, err
	}
	type projectPage struct {
		ids    []string
		oldest int64
	}
	page := map[string]*projectPage{}
	var order []string // first-seen project order (stable probing)
	for _, run := range runs {
		pp := page[run.project]
		if pp == nil {
			pp = &projectPage{oldest: run.finishedAt}
			page[run.project] = pp
			order = append(order, run.project)
		}
		if run.finishedAt < pp.oldest {
			pp.oldest = run.finishedAt
		}
		pp.ids = append(pp.ids, run.id)
	}

	// 2. the probe: ONE per project — a closed defect of that project
	// closed strictly after the project's oldest finish. The project
	// scope is the badge's own boundary (a defect never badges another
	// project's run); the strict > is the per-run form's.
	var hitIDs []string
	var hitProjects []string
	for _, project := range order {
		some, err := badgeProbe(ctx, q, rebind, project, page[project].oldest)
		if err != nil {
			return nil, err
		}
		if !some {
			continue // every badge of this project is zero; test_results is never read for it
		}
		hitProjects = append(hitProjects, project)
		hitIDs = append(hitIDs, page[project].ids...)
	}
	if len(hitIDs) == 0 {
		return out, nil // the probe alone answered the page
	}

	// 3. the driven read over the hit projects' runs (ONE query).
	projectPH := make([]string, len(hitProjects))
	for i := range hitProjects {
		projectPH[i] = "?"
	}
	idPH := make([]string, len(hitIDs))
	// every branch of the UNION binds the same projects + runs once
	branchArgs := make([]any, 0, len(hitProjects)+len(hitIDs))
	for _, p := range hitProjects {
		branchArgs = append(branchArgs, p)
	}
	for i, id := range hitIDs {
		idPH[i] = "?"
		branchArgs = append(branchArgs, id)
	}
	drivenArgs := append(append(make([]any, 0, 2*len(branchArgs)), branchArgs...), branchArgs...)
	// Each branch starts at the qualifying defects and walks inward (the
	// few outer, the many inner): the link by defect, the result by its
	// key, the run by its key with the project boundary in the join.
	driven := func(link string) string {
		return `SELECT r.id, r.testrun_id
		FROM defects d
		` + link + `
		JOIN testruns l ON l.id = r.testrun_id AND l.project_id = d.project_id
		WHERE d.project_id IN (` + strings.Join(projectPH, ", ") + `)
		AND d.state IN ` + defectClosedStates + `
		AND ` + defectClosedAt + ` > l.finished_at
		AND r.testrun_id IN (` + strings.Join(idPH, ", ") + `)
		AND r.is_latest = 1 AND r.status IN ('failed','broken') AND r.hidden = 0
		AND NOT (` + knownFailLinkExistsBatch + `)`
	}
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT x.testrun_id, COUNT(*) FROM (`+
			// by result-level occurrence
			driven(`JOIN defect_occurrences o ON o.defect_id = d.id
			JOIN test_results r ON r.id = o.result_id`)+
			` UNION `+
			// by case-level link (a case link knows the run's own cases)
			driven(`JOIN defect_links dl ON dl.defect_id = d.id
			JOIN test_results r ON r.case_id = dl.case_id`)+
			`) x GROUP BY x.testrun_id`), drivenArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// RefreshCounters re-derives only the PLAIN de-duplicated counters of a
// testRun whose verdict snapshot is already frozen (lifecycle != live —
// the straggler-batch path: only CLOSED runs reject batches, so a late
// batch can still land on a finished run). The stored verdict and the
// known/new fail split are deliberately NOT touched (snapshot law):
// recomputing them from CURRENT defect state would let a defect that
// resolved between the finish and the late batch silently flip the
// stored verdict — no re-finish event, no trace. Returns the fresh
// counters with the frozen known/new values carried through.
func RefreshCounters(ctx context.Context, tx *sql.Tx, rebind func(string) string,
	testRunID string) (model.Counts, error) {
	var counts model.Counts
	counts, started, ended, err := recountTx(ctx, rebind, tx, testRunID)
	if err != nil {
		return counts, err
	}
	if err := tx.QueryRowContext(ctx, rebind(
		`SELECT cnt_known_fails, cnt_new_fails FROM testruns WHERE id = ?`), testRunID).
		Scan(&counts.KnownFails, &counts.NewFails); err != nil {
		return counts, err
	}
	if _, err := tx.ExecContext(ctx, rebind(`
		UPDATE testruns SET cnt_passed=?, cnt_failed=?, cnt_broken=?, cnt_skipped=?,
			cnt_unknown=?, cnt_total=?, cnt_flaky=?, started_at=?, ended_at=?
		WHERE id = ?`),
		counts.Passed, counts.Failed, counts.Broken, counts.Skipped,
		counts.Unknown, counts.Total, counts.Flaky,
		nullableInt(started), nullableInt(ended), testRunID); err != nil {
		return counts, fmt.Errorf("update counters: %w", err)
	}
	return counts, nil
}

// RefreshVerdict recomputes the de-duplicated counters AND the
// defect-aware fail knowledge for one testRun and writes them to
// testruns, inside the caller's transaction. The live per-batch preview
// and the finish snapshot share it — the snapshot is simply the last
// write, taken at the lifecycle=finished transition with the defect
// state of that exact moment. Returns the full counter set (coarse
// verdict included) for event payloads and views.
func RefreshVerdict(ctx context.Context, tx *sql.Tx, rebind func(string) string,
	projectID, testRunID string) (model.Counts, error) {
	var counts model.Counts
	counts, started, ended, err := recountTx(ctx, rebind, tx, testRunID)
	if err != nil {
		return counts, err
	}
	known := int64(0)
	if fails := counts.Fails(); fails > 0 {
		known, err = KnownFailsInRun(ctx, tx, rebind, projectID, testRunID)
		if err != nil {
			return counts, err
		}
		if known > fails {
			known = fails // is_latest drift guard: known can never exceed fails
		}
	}
	counts.KnownFails, counts.NewFails = known, counts.Fails()-known
	if _, err := tx.ExecContext(ctx, rebind(`
		UPDATE testruns SET cnt_passed=?, cnt_failed=?, cnt_broken=?, cnt_skipped=?,
			cnt_unknown=?, cnt_total=?, cnt_flaky=?, cnt_known_fails=?, cnt_new_fails=?,
			verdict=?, started_at=?, ended_at=?
		WHERE id = ?`),
		counts.Passed, counts.Failed, counts.Broken, counts.Skipped,
		counts.Unknown, counts.Total, counts.Flaky, counts.KnownFails, counts.NewFails,
		string(counts.CoarseVerdict()),
		nullableInt(started), nullableInt(ended), testRunID); err != nil {
		return counts, fmt.Errorf("update counters: %w", err)
	}
	return counts, nil
}

// FinishEventPayload builds the testrun.finished event payload: reason
// plus the snapshot verdict (presented vocabulary) + counters, so SSE
// consumers get the finish-time facts with the transition itself. The
// gate block (add-quality-gates) rides along when a policy evaluated in
// the same transaction (nil = no policy; omitted, never null).
func FinishEventPayload(reason string, c model.Counts, gate *GateResult) map[string]any {
	payload := map[string]any{
		"reason":  reason,
		"verdict": model.PresentedVerdict(string(c.CoarseVerdict()), c.NewFails, c.KnownFails, c.Total),
		"counters": map[string]any{
			"passed": c.Passed, "failed": c.Failed, "broken": c.Broken, "skipped": c.Skipped,
			"unknown": c.Unknown, "total": c.Total, "flaky": c.Flaky,
			"knownFails": c.KnownFails, "newFails": c.NewFails,
		},
	}
	// A downgraded run (opt-in) presents failed in this payload: the
	// coarse verdict was rewritten in the same transaction, so derive
	// from the stored state, not the pre-gate counts. A no-results run
	// downgraded by a violated policy (e.g. a min-results rule) reads
	// failed too — the operator asked for red (fix-honest-verdicts).
	if gate != nil {
		g := *gate
		if g.Downgrade && g.Outcome == GateOutcomeViolated && c.Fails() == 0 &&
			(payload["verdict"] == string(model.VerdictPassed) || payload["verdict"] == string(model.VerdictNoResults)) {
			payload["verdict"] = string(model.VerdictFailed)
		}
		payload["gate"] = g
	}
	return payload
}
