package triage

// Defect read views for the refactored defect surface (openspec
// add-defect-view-refactoring S0): the paged occurrence list (keyset,
// run/case/message context per row), the run timeline (the detail's
// strip chart + the registry sparkline source, batched), and the
// activity feed (the triage action log's read API). All three share the
// defect read gate: GetDefect's project scope + standing-filter
// boundary - an invisible defect is the same honest 404 everywhere, and
// the occurrence rows themselves carry the hidden seam (hidden results
// and results of hidden runs never surface), mirroring the embedded
// occurrence list GetDefect already serves.

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// --- occurrences (paged, keyset) --------------------------------------------------

// MatchState values (the runs scope, owner round 2026-11-10 items 1+3):
// the honest derivations off what the DB knows — the defect_occurrences
// join tells matched, the linked-case results tell ran/passed/skipped.
// The LAST attempt of a (case, run) pair is the row's state (item 5, the
// retry law); earlier attempts carry theirs inside the row's attempt list.
//
// ran means a FAILURE without a match (failed/broken only), the exact
// pair the timeline dot's ranNoMatch counts: the tab's No-match chip
// and the dot must agree on the classification (the review's should 3).
// skipped/unknown attempts are neither a pass nor a failure: neutral.
const (
	MatchStateMatched = "matched" // this defect's signature matched this attempt
	MatchStateRan     = "ran"     // failed/broken without a match: the ranNoMatch law
	MatchStatePassed  = "passed"  // the case passed in this run
	MatchStateSkipped = "skipped" // neither pass nor failure (skipped/unknown): neutral
)

// AttemptView is one attempt of a (case, run) pair (the retry law, item
// 5): the last attempt is the row, earlier attempts ride the row's
// collapsible — retries never render as peer rows.
type AttemptView struct {
	ResultID   string `json:"resultId"`
	Status     string `json:"status"`
	Matched    bool   `json:"matched"` // this attempt is an occurrence of the defect
	DurationMS int64  `json:"durationMs"`
	At         int64  `json:"at"`        // the attempt's start, epoch ms
	AttemptNo  int    `json:"attemptNo"` // 1-based, ingest order (seq: retry = lower)
}

// OccurrenceView is one occurrence row with the context the detail
// table renders: run title + branch, case name, duration, the message's
// first line, and the "changed" mark (the failure body digest differs
// from the defect's first occurrence - the amber differs chip).
//
// The runs scope (owner round 2026-11-10) widens the row set from
// occurrences to the defect's case×run exercise universe and adds the
// match dimension: matchState, the case's full name, the result's own
// full name, and the attempt set behind the row.
//
// Owner round 3 (2026-11-10, item 8) adds runProperties on the runs
// scope: the row's testrun's PUBLIC properties (key→value, last source
// wins, _-prefixed internal keys stripped - the same fold the run
// detail serves), the run group header's props line + popover source.
// Every row of one run carries the same map (the client groups by run
// or by case; a tests-side row still knows its run's properties).
type OccurrenceView struct {
	ResultID         string            `json:"resultId"`
	CaseID           string            `json:"caseId"`
	CaseName         string            `json:"caseName"`
	TestRunID        string            `json:"testrunId"`
	RunTitle         string            `json:"runTitle"`
	Branch           string            `json:"branch"`
	Status           string            `json:"status"`
	DurationMS       int64             `json:"durationMs"`
	MessageFirstLine string            `json:"messageFirstLine"`
	BodyDiffers      bool              `json:"bodyDiffers"`
	CreatedAt        int64             `json:"createdAt"`
	RunTotal         int64             `json:"runTotal"`                 // the run's total result count (testruns counters) — the group row's "3 of 412 failed", one join instead of the old per-run fetches
	MatchState       string            `json:"matchState,omitempty"`     // matched | ran | passed | skipped (runs scope; plain occurrence rows are always matched)
	CaseFullName     string            `json:"caseFullName,omitempty"`   // the case join's full name (the primary label, owner item 2)
	ResultFullName   string            `json:"resultFullName,omitempty"` // the attempt's own full name (parameters ride it)
	Retries          int               `json:"retries,omitempty"`        // attempts behind this row - 1 (runs scope)
	Attempts         []AttemptView     `json:"attempts,omitempty"`       // every attempt of the pair, ingest order, latest last (runs scope)
	RunProperties    map[string]string `json:"runProperties,omitempty"`  // the run's public properties, last source wins, _-prefixed stripped (runs scope, owner round 3 item 8)
}

// OccurrencePage is the paged answer: rows newest-first (order=asc
// flips), the cursor for the next page, and the total before paging.
type OccurrencePage struct {
	Items  []OccurrenceView
	Total  int64
	Limit  int
	Cursor string // "" = no further page
}

// occViewRow is one scanned occurrence row. The body fields fold into a
// fixed-size digest (bodyDigest6) immediately - rows never retain
// payload text (the compare plane's memory discipline).
type occViewRow struct {
	view OccurrenceView
	dig  [32]byte
}

// branchPropSQL resolves a run's branch as a scalar subselect: the
// `branch` testRun property, last source wins (the same rule the
// compare plane's history policy reads). No property = ” (property-less
// runs cluster together; clients render ” as no branch). The `o`
// alias is the occurrence walk's; compare_defect.go shares it.
const branchPropSQL = `COALESCE((SELECT p.value FROM testrun_properties p
	WHERE p.testrun_id = o.testrun_id AND p.key = 'branch'
	ORDER BY p.source DESC LIMIT 1), '')`

const occJoinSQL = `FROM defect_occurrences o
	JOIN test_results r ON r.id = o.result_id
	JOIN test_cases c ON c.id = o.case_id
	JOIN testruns l ON l.id = o.testrun_id
	WHERE o.defect_id = ? AND r.hidden = 0 AND l.hidden = 0`

const occSelectSQL = `SELECT o.result_id, o.case_id, COALESCE(c.full_name,''), o.testrun_id,
	COALESCE(l.title,''), ` + branchPropSQL + `,
	COALESCE(r.status,''), COALESCE(r.duration_ms,0), COALESCE(r.message,''), o.created_at,
	COALESCE(l.cnt_total,0),
	r.name, r.full_name, COALESCE(r.trace,''), COALESCE(r.parameters_json,''), COALESCE(r.steps_json,'')`

// scanOccView folds one row; payload text streams through the digest.
// Every plain occurrence row carries the match dimension's honest
// base: matchState matched, the case's full name and the result's own.
func scanOccView(sc interface{ Scan(...any) error }) (*occViewRow, error) {
	var row occViewRow
	var name, fullName, message, trace, params, steps string
	if err := sc.Scan(&row.view.ResultID, &row.view.CaseID, &row.view.CaseName, &row.view.TestRunID,
		&row.view.RunTitle, &row.view.Branch, &row.view.Status, &row.view.DurationMS, &message,
		&row.view.CreatedAt, &row.view.RunTotal, &name, &fullName, &trace, &params, &steps); err != nil {
		return nil, err
	}
	row.view.MessageFirstLine = boundText(firstLine(message), 300)
	row.view.MatchState = MatchStateMatched
	row.view.CaseFullName = row.view.CaseName
	row.view.ResultFullName = boundText(fullName, 500)
	row.dig = bodyDigest6(name, fullName, message, trace, params, steps)
	return &row, nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// ListDefectOccurrences pages a defect's occurrences newest-first by
// (created_at, result_id) - order=asc walks oldest-first. bodyDiffers
// compares each row's failure-body digest against the defect's FIRST
// occurrence (oldest by the same order): the "changed since it
// appeared" mark. The gate is GetDefect (project scope + boundary +
// existence); rows add the hidden seam. scope "runs" (owner round
// 2026-11-10) swaps the row set for the runs-tab universe — see
// listDefectRuns; every other value keeps the occurrence walk.
func (s *Service) ListDefectOccurrences(ctx context.Context, project, defectID, scope, order, cursor string, limit int) (*OccurrencePage, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if scope == "runs" {
		return s.listDefectRuns(ctx, defectID, cursor, limit)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	asc := order == "asc"
	fingerprint := "defect-occurrences/" + defectID + "/" + order
	var curAt int64
	var curRID string
	if cursor != "" {
		vals, aerr := decodeCursorT(cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		curAt = vals[0].(int64)
		curRID, _ = vals[1].(string)
	}

	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) `+occJoinSQL), defectID).Scan(&total); err != nil {
		return nil, fmt.Errorf("count occurrences: %w", err)
	}

	// The differs reference: the defect's first occurrence (oldest by
	// (created_at, result_id)). Absent (retention pruned every row) =>
	// no reference => differs stays false everywhere, never an error.
	var ref *occViewRow
	if rrow, err := scanOccView(s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		occSelectSQL+` `+occJoinSQL+` ORDER BY o.created_at, o.result_id LIMIT 1`), defectID)); err == nil {
		ref = rrow
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("load occurrence reference: %w", err)
	}

	q := occSelectSQL + ` ` + occJoinSQL
	args := []any{defectID}
	if cursor != "" {
		if asc {
			q += ` AND (o.created_at > ? OR (o.created_at = ? AND o.result_id > ?))`
		} else {
			q += ` AND (o.created_at < ? OR (o.created_at = ? AND o.result_id < ?))`
		}
		args = append(args, curAt, curAt, curRID)
	}
	dir := "DESC"
	if asc {
		dir = "ASC"
	}
	q += ` ORDER BY o.created_at ` + dir + `, o.result_id ` + dir + ` LIMIT ?`
	// limit+1 probe: the +1 row IS the hasNext signal (a whole-set
	// COUNT cannot answer "is a page final" — rows may hide mid-walk and
	// the cursor leaves an unknowable remainder), so the fetch asks for
	// one extra row and the cursor is emitted only when that row exists
	// (the final page never advertises a next, exact multiples included).
	args = append(args, limit+1)

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("list occurrences: %w", err)
	}
	defer func() { _ = rows.Close() }()
	page := &OccurrencePage{Items: []OccurrenceView{}, Total: total, Limit: limit}
	var last *occViewRow
	more := false
	for rows.Next() {
		row, serr := scanOccView(rows)
		if serr != nil {
			return nil, fmt.Errorf("scan occurrence: %w", serr)
		}
		if len(page.Items) == limit {
			more = true // the probe row: nothing more than a hasNext flag
			break
		}
		if ref != nil {
			row.view.BodyDiffers = row.dig != ref.dig
		}
		page.Items = append(page.Items, row.view)
		last = row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// The differs mark for the page's own reference row (the first
	// occurrence IS the reference): identical by construction. The
	// cursor rides the probe's hasNext only — never the whole-set count.
	if more && last != nil {
		page.Cursor = encodeCursorT(fingerprint,
			strconv.FormatInt(last.view.CreatedAt, 10), last.view.ResultID)
	}
	return page, nil
}

// --- the runs scope (owner round 2026-11-10, items 1+3+5) ---------------------------
//
// The runs tab's universe: every (case, run) pair the defect's cases
// exercised — linked ∪ affected cases × their LATEST attempt per run —
// each row carrying the honest match state (matched / ran / passed),
// the case's full name (the primary label; the res_ id is auxiliary)
// and the attempt set behind the row (the retry law: the last attempt
// is the row, earlier attempts ride the collapsible, never peers).
// Rows walk newest run first, then case name — the tab groups by run.

// runsCaseSetSQL: the defect's linked ∪ affected cases (the case-runs
// rail's law; a linked case that never failed still exercises the
// defect's universe — its passed runs are the verification evidence).
const runsCaseSetSQL = `(SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
	UNION SELECT oc.case_id FROM defect_occurrences oc WHERE oc.defect_id = ?)`

// listDefectRuns walks the runs scope. Keyset on (run created DESC, run
// id DESC, case full name ASC, case id ASC); the limit+1 probe keeps
// the final-page law (never advertise a next past the last row).
func (s *Service) listDefectRuns(ctx context.Context, defectID, cursor string, limit int) (*OccurrencePage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	fingerprint := "defect-runs/" + defectID
	var curAt int64
	var curRun, curCaseName, curCaseID string
	if cursor != "" {
		vals, aerr := decodeCursorRuns(cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		at, perr := strconv.ParseInt(vals[0], 10, 64)
		if perr != nil {
			return nil, badReqCursor("cursor payload is malformed (runAt is not a timestamp)")
		}
		curAt, curRun, curCaseName, curCaseID = at, vals[1], vals[2], vals[3]
	}

	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results r
			JOIN testruns l ON l.id = r.testrun_id
			WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0
				AND r.case_id IN (`+runsCaseSetSQL+`)`),
		defectID, defectID).Scan(&total); err != nil {
		return nil, fmt.Errorf("count run rows: %w", err)
	}

	// The differs reference: the defect's first (oldest) visible
	// occurrence, the same law the occurrence walk reads. Absent => no
	// reference => differs stays false everywhere, never an error.
	var ref *occViewRow
	if rrow, err := scanOccView(s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		occSelectSQL+` `+occJoinSQL+` ORDER BY o.created_at, o.result_id LIMIT 1`), defectID)); err == nil {
		ref = rrow
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("load occurrence reference: %w", err)
	}

	q := `SELECT r.id, r.case_id, COALESCE(c.full_name,''), r.full_name,
		r.testrun_id, COALESCE(l.title,''), COALESCE((SELECT p.value FROM testrun_properties p
			WHERE p.testrun_id = r.testrun_id AND p.key = 'branch'
			ORDER BY p.source DESC LIMIT 1), ''),
		COALESCE(r.status,''), COALESCE(r.duration_ms,0), COALESCE(r.message,''), l.created_at,
		COALESCE(l.cnt_total,0),
		r.name, COALESCE(r.trace,''), COALESCE(r.parameters_json,''), COALESCE(r.steps_json,'')
		FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0
			AND r.case_id IN (` + runsCaseSetSQL + `)`
	args := []any{defectID, defectID}
	if cursor != "" {
		q += ` AND (l.created_at < ? OR (l.created_at = ? AND (l.id < ? OR (l.id = ? AND
			(c.full_name > ? OR (c.full_name = ? AND c.id > ?))))))`
		args = append(args, curAt, curAt, curRun, curRun, curCaseName, curCaseName, curCaseID)
	}
	q += ` ORDER BY l.created_at DESC, l.id DESC, c.full_name ASC, c.id ASC LIMIT ?`
	args = append(args, limit+1) // the probe row: hasNext only, never listed

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("list run rows: %w", err)
	}
	page := &OccurrencePage{Items: []OccurrenceView{}, Total: total, Limit: limit}
	var listed []runsRowT
	for rows.Next() {
		var row runsRowT
		var name, message, trace, params, steps, resultFullName string
		if err := rows.Scan(&row.view.ResultID, &row.view.CaseID, &row.view.CaseName, &resultFullName,
			&row.view.TestRunID, &row.view.RunTitle, &row.view.Branch,
			&row.view.Status, &row.view.DurationMS, &message, &row.view.CreatedAt, &row.view.RunTotal,
			&name, &trace, &params, &steps); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan run row: %w", err)
		}
		if len(listed) == limit {
			page.Cursor = "probe" // the +1 row: hasNext only
			break
		}
		row.view.MessageFirstLine = boundText(firstLine(message), 300)
		row.view.CaseFullName = row.view.CaseName
		row.view.ResultFullName = boundText(resultFullName, 500)
		// The honest derivation (the review's should 3): ran claims a
		// FAILURE without a match: failed/broken only, exactly the pair
		// the timeline dot's ranNoMatch counts. A skipped or unknown
		// attempt is neither a pass nor a failure: the neutral state,
		// never a no-match claim.
		switch row.view.Status {
		case "passed":
			row.view.MatchState = MatchStatePassed
		case "failed", "broken":
			row.view.MatchState = MatchStateRan
		default:
			row.view.MatchState = MatchStateSkipped
		}
		row.dig = bodyDigest6(name, resultFullName, message, trace, params, steps)
		listed = append(listed, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(listed) == 0 {
		return page, nil
	}

	// The runs' public properties (owner round 3, item 8): one batched
	// read over the page's DISTINCT runs, folded with the run detail's
	// own law (last source wins per key, _-prefixed internal keys
	// stripped). Every row of a run shares the folded map.
	runProps, err := s.runsProperties(ctx, listed)
	if err != nil {
		return nil, err
	}

	// Which of the page's latest attempts are occurrences (the match
	// join; rids only — the pair's match fact never loads bodies).
	ridArgs := make([]any, len(listed))
	for i, row := range listed {
		ridArgs[i] = row.view.ResultID
	}
	occRIDs, err := s.occurrenceRIDs(ctx, defectID, ridArgs)
	if err != nil {
		return nil, err
	}

	// The attempt sets per pair (the retry law): every visible attempt of
	// each listed (case, run), ingest order — the row keeps the LAST, the
	// collapsible gets them all with their own match flags.
	attempts, err := s.pairAttempts(ctx, defectID, listed)
	if err != nil {
		return nil, err
	}

	last := listed[len(listed)-1]
	for i := range listed {
		row := &listed[i]
		key := row.view.CaseID + "\x00" + row.view.TestRunID
		row.view.RunProperties = runProps[row.view.TestRunID]
		if occRIDs[row.view.ResultID] {
			row.view.MatchState = MatchStateMatched
			if ref != nil {
				row.view.BodyDiffers = row.dig != ref.dig
			}
		}
		if atts, ok := attempts[key]; ok {
			row.view.Attempts = atts
			row.view.Retries = len(atts) - 1
			if row.view.Retries < 0 {
				row.view.Retries = 0
			}
		}
		page.Items = append(page.Items, row.view)
	}
	if page.Cursor == "probe" {
		page.Cursor = encodeCursorT(fingerprint,
			strconv.FormatInt(last.view.CreatedAt, 10), last.view.TestRunID,
			last.view.CaseFullName, last.view.CaseID)
	}
	return page, nil
}

// runsRowT is the runs scope's scan fold (shared by the walk and the
// attempt loader's signature).
type runsRowT struct {
	view OccurrenceView
	dig  [32]byte
}

// runsProperties folds the page's runs' PUBLIC properties (owner
// round 3, item 8): one IN-batched read (page size bounds the run
// count), ORDER BY testrun_id, key, source so the LAST write per key
// wins - exactly GetTestRunDetailForView's fold - with _-prefixed
// internal keys stripped and the per-run key count capped (first 100
// by key order; a run past the cap is pathological, and the cap keeps
// a hostile property flood off the wire, never an error).
func (s *Service) runsProperties(ctx context.Context, listed []runsRowT) (map[string]map[string]string, error) {
	seen := map[string]bool{}
	var ids []any
	for _, row := range listed {
		if !seen[row.view.TestRunID] {
			seen[row.view.TestRunID] = true
			ids = append(ids, row.view.TestRunID)
		}
	}
	out := map[string]map[string]string{}
	q := `SELECT testrun_id, key, value FROM testrun_properties
		WHERE testrun_id IN (` + placeholders(len(ids)) + `)
		ORDER BY testrun_id, key, source`
	args := ids
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("run properties: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var runID, k, v string
		if err := rows.Scan(&runID, &k, &v); err != nil {
			return nil, err
		}
		if strings.HasPrefix(k, "_") {
			continue // internal keys never leave the server
		}
		m := out[runID]
		if m == nil {
			m = map[string]string{}
			out[runID] = m
		}
		if len(m) < 100 {
			m[k] = v // last source wins (the ORDER BY walks sources ascending)
		} else if _, ok := m[k]; ok {
			m[k] = v // an existing key always takes its last source
		}
	}
	return out, rows.Err()
}

// decodeCursorRuns validates the runs walk's 4-value keyset cursor
// ((runAt, runId, caseName, caseId)) against its fingerprint — the
// decodeCursorT law, one dimension wider.
func decodeCursorRuns(after, fingerprint string) ([4]string, *ingest.APIError) {
	var out [4]string
	raw, err := base64.RawURLEncoding.DecodeString(after)
	if err != nil {
		return out, badReqCursor("cursor is not valid base64")
	}
	var p cursorPayloadT
	if err := json.Unmarshal(raw, &p); err != nil {
		return out, badReqCursor("cursor payload is malformed")
	}
	if p.F != fingerprint {
		return out, badReqCursor("cursor was built for a different walk (scope); drop ?cursor= and restart paging")
	}
	if len(p.V) != 4 {
		return out, badReqCursor("cursor payload is malformed (needs the (runAt, runId, caseName, caseId) quad)")
	}
	if _, err := strconv.ParseInt(p.V[0], 10, 64); err != nil {
		return out, badReqCursor("cursor payload is malformed (runAt is not a timestamp)")
	}
	out[0], out[1], out[2], out[3] = p.V[0], p.V[1], p.V[2], p.V[3]
	return out, nil
}

// occurrenceRIDs answers which of rids are visible occurrences of the
// defect (the match map; hidden results never match — the seam keeps
// its law on the runs scope too).
func (s *Service) occurrenceRIDs(ctx context.Context, defectID string, rids []any) (map[string]bool, error) {
	out := make(map[string]bool, len(rids))
	q := `SELECT o.result_id FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		WHERE o.defect_id = ? AND r.hidden = 0
			AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
			AND o.result_id IN (` + placeholders(len(rids)) + `)`
	args := append([]any{defectID}, rids...)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("run-row match map: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var rid string
		if err := rows.Scan(&rid); err != nil {
			return nil, err
		}
		out[rid] = true
	}
	return out, rows.Err()
}

// pairAttempts loads every visible attempt of the page's (case, run)
// pairs, ingest order (seq: retry = lower), matched flags against the
// occurrence map. One bounded OR-pair walk — page size caps it.
func (s *Service) pairAttempts(ctx context.Context, defectID string, listed []runsRowT) (map[string][]AttemptView, error) {
	// the distinct pairs (a case can carry several rows across runs, a
	// run several cases — the pair set is what the walk wants)
	type pair struct{ caseID, runID string }
	seen := map[pair]bool{}
	var pairs []pair
	for _, row := range listed {
		p := pair{row.view.CaseID, row.view.TestRunID}
		if !seen[p] {
			seen[p] = true
			pairs = append(pairs, p)
		}
	}
	// every attempt rid of the page (latest + superseded) feeds the
	// match map once — one occurrence lookup serves row and attempts
	var probe []any
	q := `SELECT r.id, r.case_id, r.testrun_id, r.status, COALESCE(r.duration_ms,0),
		r.start_ms, r.is_latest FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		WHERE r.hidden = 0 AND l.hidden = 0 AND (`
	args := make([]any, 0, len(pairs)*2)
	for i, p := range pairs {
		if i > 0 {
			q += ` OR `
		}
		q += `(r.case_id = ? AND r.testrun_id = ?)`
		args = append(args, p.caseID, p.runID)
	}
	q += `) ORDER BY r.case_id, r.testrun_id, r.seq, r.id`
	type attRow struct {
		caseID, runID, rid, status string
		dur, start                 int64
		latest                     bool
	}
	var raw []attRow
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("pair attempts: %w", err)
	}
	for rows.Next() {
		var a attRow
		var latest int
		if err := rows.Scan(&a.rid, &a.caseID, &a.runID, &a.status, &a.dur, &a.start, &latest); err != nil {
			rows.Close()
			return nil, err
		}
		a.latest = latest == 1
		probe = append(probe, a.rid)
		raw = append(raw, a)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if len(raw) == 0 {
		return map[string][]AttemptView{}, nil
	}
	matched, err := s.occurrenceRIDs(ctx, defectID, probe)
	if err != nil {
		return nil, err
	}
	out := map[string][]AttemptView{}
	for _, a := range raw {
		key := a.caseID + "\x00" + a.runID
		n := len(out[key]) + 1
		out[key] = append(out[key], AttemptView{
			ResultID: a.rid, Status: a.status, Matched: matched[a.rid],
			DurationMS: a.dur, At: a.start, AttemptNo: n,
		})
	}
	return out, nil
}

// placeholders renders n portable SQL parameter markers (the OR-pair
// walk's IN lists; Rebind rewrites them per driver).
func placeholders(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('?')
	}
	return b.String()
}

// --- timeline (detail strip chart + registry sparkline) ----------------------------

// TimelineTick is one run that exercised the defect's cases: occurrence
// count in that run (hidden-aware) and whether a linked case ran green
// in it (the verification evidence dot). Newest-first.
//
// The owner round 2026-11-10 adds the retry-law derivations:
// latestOccurrences (occurrences riding a LATEST attempt — the hit
// dot's count: a retried case's run is ONE dot, the newest attempt's
// outcome), ranNoMatch (pairs whose latest attempt failed/broke
// without matching — the honest "failed elsewhere" fact the FX-2
// ledger wanted) and retries (superseded attempts of the defect's
// cases in the run, the aria mention).
type TimelineTick struct {
	TestRunID         string `json:"testrunId"`
	RunTitle          string `json:"runTitle"`
	Branch            string `json:"branch"`
	At                int64  `json:"at"`
	Occurrences       int64  `json:"occurrences"`
	Evidence          bool   `json:"evidence"`
	LatestOccurrences int64  `json:"latestOccurrences"`
	RanNoMatch        int64  `json:"ranNoMatch"`
	Retries           int64  `json:"retries"`
}

// DefectTimeline answers the last `runs` runs that had an occurrence or
// exercised a linked case, newest first. The occurrence count is
// hidden-seam aware; evidence = at least one latest-attempt passed
// result of a linked case in that run.
func (s *Service) DefectTimeline(ctx context.Context, project, defectID string, runs int) ([]TimelineTick, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if runs <= 0 || runs > 100 {
		runs = 30
	}
	return s.defectTimelineTxless(ctx, project, defectID, runs)
}

// defectTimelineTxless is the raw tick scan shared by the single and
// batched endpoints (the gate has already run).
func (s *Service) defectTimelineTxless(ctx context.Context, project, defectID string, runs int) ([]TimelineTick, error) {
	// Runs that had an occurrence OR exercised a linked case. The branch
	// rides the same property rule as the occurrence rows.
	q := `SELECT l.id, COALESCE(l.title,''), l.created_at,
		COALESCE((SELECT p.value FROM testrun_properties p
			WHERE p.testrun_id = l.id AND p.key = 'branch'
			ORDER BY p.source DESC LIMIT 1), ''),
		(SELECT COUNT(*) FROM defect_occurrences o2
			JOIN test_results r2 ON r2.id = o2.result_id
			WHERE o2.defect_id = ? AND o2.testrun_id = l.id AND r2.hidden = 0),
		EXISTS (SELECT 1 FROM test_results r3
			WHERE r3.testrun_id = l.id AND r3.is_latest = 1 AND r3.status = 'passed' AND r3.hidden = 0
			  AND r3.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?)),
		(SELECT COUNT(*) FROM defect_occurrences o5
			JOIN test_results r5 ON r5.id = o5.result_id
			WHERE o5.defect_id = ? AND o5.testrun_id = l.id AND r5.hidden = 0 AND r5.is_latest = 1),
		(SELECT COUNT(*) FROM test_results r4
			WHERE r4.testrun_id = l.id AND r4.is_latest = 1 AND r4.status IN ('failed','broken')
			  AND r4.hidden = 0
			  AND r4.case_id IN (` + runsCaseSetSQL + `)
			  AND NOT EXISTS (SELECT 1 FROM defect_occurrences o4 WHERE o4.defect_id = ? AND o4.result_id = r4.id)),
		(SELECT COUNT(*) FROM test_results r6
			WHERE r6.testrun_id = l.id AND r6.is_latest = 0 AND r6.hidden = 0
			  AND r6.case_id IN (` + runsCaseSetSQL + `))
		FROM testruns l
		WHERE l.project_id = ? AND l.hidden = 0
		  AND (l.id IN (SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = ?)
		   OR l.id IN (SELECT r.testrun_id FROM test_results r
		               WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?)))
		ORDER BY l.created_at DESC, l.id DESC LIMIT ?`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q),
		defectID, defectID, defectID, defectID, defectID, defectID, defectID, defectID, project, defectID, defectID, runs)
	if err != nil {
		return nil, fmt.Errorf("defect timeline: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []TimelineTick
	for rows.Next() {
		var t TimelineTick
		if err := rows.Scan(&t.TestRunID, &t.RunTitle, &t.At, &t.Branch, &t.Occurrences, &t.Evidence,
			&t.LatestOccurrences, &t.RanNoMatch, &t.Retries); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DefectTimelinesBatch is the registry sparkline source: up to 50
// defect ids, each with its last `runs` ticks. Unknown, foreign or
// boundary-invisible ids are silently absent from the answer - a
// sparkline degrades, and a batch read is no existence oracle (the same
// law GetDefect enforces per id, batched).
func (s *Service) DefectTimelinesBatch(ctx context.Context, project string, ids []string, runs int) (map[string][]TimelineTick, error) {
	if len(ids) == 0 {
		return nil, badReq("ids must not be empty")
	}
	if len(ids) > 50 {
		return nil, badReq("timeline batch cap is 50 ids per call")
	}
	if runs <= 0 || runs > 100 {
		runs = 30
	}
	out := make(map[string][]TimelineTick, len(ids))
	for _, id := range ids {
		if _, ok := out[id]; ok {
			continue // duplicate id: one answer, not two queries
		}
		if _, _, _, _, _, err := s.GetDefect(ctx, project, id); err != nil {
			continue // invisible/unknown/foreign: absent, never an oracle
		}
		ticks, err := s.defectTimelineTxless(ctx, project, id, runs)
		if err != nil {
			return nil, err
		}
		out[id] = ticks
	}
	return out, nil
}

// --- activity (the triage log feed) -------------------------------------------------

// ActivityEntry is one triage action row, newest first: the audit
// provenance of every defect mutation (transitions, links, merges,
// mutes, system reopens - every path writes triageRow).
type ActivityEntry struct {
	ID        string `json:"id"`
	Actor     string `json:"actor"`
	Note      string `json:"note"`
	ResultID  string `json:"resultId,omitempty"`
	CreatedAt int64  `json:"createdAt"`
}

// DefectActivity pages the defect's action log.
func (s *Service) DefectActivity(ctx context.Context, project, defectID string, limit, offset int) ([]ActivityEntry, int64, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM triage WHERE project_id = ? AND defect_id = ?`),
		project, defectID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count activity: %w", err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, COALESCE(actor,''), note, COALESCE(result_id,''), created_at
		 FROM triage WHERE project_id = ? AND defect_id = ?
		 ORDER BY created_at DESC, id LIMIT ? OFFSET ?`),
		project, defectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list activity: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ActivityEntry
	for rows.Next() {
		var a ActivityEntry
		if err := rows.Scan(&a.ID, &a.Actor, &a.Note, &a.ResultID, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if out == nil {
		out = []ActivityEntry{}
	}
	return out, total, nil
}
