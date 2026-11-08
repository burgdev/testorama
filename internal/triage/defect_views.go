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
	"fmt"
	"strconv"
	"strings"
)

// --- occurrences (paged, keyset) --------------------------------------------------

// OccurrenceView is one occurrence row with the context the detail
// table renders: run title + branch, case name, duration, the message's
// first line, and the "changed" mark (the failure body digest differs
// from the defect's first occurrence - the amber differs chip).
type OccurrenceView struct {
	ResultID         string `json:"resultId"`
	CaseID           string `json:"caseId"`
	CaseName         string `json:"caseName"`
	TestRunID        string `json:"testrunId"`
	RunTitle         string `json:"runTitle"`
	Branch           string `json:"branch"`
	Status           string `json:"status"`
	DurationMS       int64  `json:"durationMs"`
	MessageFirstLine string `json:"messageFirstLine"`
	BodyDiffers      bool   `json:"bodyDiffers"`
	CreatedAt        int64  `json:"createdAt"`
	RunTotal         int64  `json:"runTotal"` // the run's total result count (testruns counters) — the group row's "3 of 412 failed", one join instead of the old per-run fetches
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
// runs cluster together; clients render ” as no branch).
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
func scanOccView(sc interface{ Scan(...any) error }) (*occViewRow, error) {
	var row occViewRow
	var name, fullName, message, trace, params, steps string
	if err := sc.Scan(&row.view.ResultID, &row.view.CaseID, &row.view.CaseName, &row.view.TestRunID,
		&row.view.RunTitle, &row.view.Branch, &row.view.Status, &row.view.DurationMS, &message,
		&row.view.CreatedAt, &row.view.RunTotal, &name, &fullName, &trace, &params, &steps); err != nil {
		return nil, err
	}
	row.view.MessageFirstLine = boundText(firstLine(message), 300)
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
// existence); rows add the hidden seam.
func (s *Service) ListDefectOccurrences(ctx context.Context, project, defectID, order, cursor string, limit int) (*OccurrencePage, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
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

// --- timeline (detail strip chart + registry sparkline) ----------------------------

// TimelineTick is one run that exercised the defect's cases: occurrence
// count in that run (hidden-aware) and whether a linked case ran green
// in it (the verification evidence dot). Newest-first.
type TimelineTick struct {
	TestRunID   string `json:"testrunId"`
	RunTitle    string `json:"runTitle"`
	Branch      string `json:"branch"`
	At          int64  `json:"at"`
	Occurrences int64  `json:"occurrences"`
	Evidence    bool   `json:"evidence"`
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
			  AND r3.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?))
		FROM testruns l
		WHERE l.project_id = ? AND l.hidden = 0
		  AND (l.id IN (SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = ?)
		   OR l.id IN (SELECT r.testrun_id FROM test_results r
		               WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?)))
		ORDER BY l.created_at DESC, l.id DESC LIMIT ?`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q),
		defectID, defectID, project, defectID, defectID, runs)
	if err != nil {
		return nil, fmt.Errorf("defect timeline: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []TimelineTick
	for rows.Next() {
		var t TimelineTick
		if err := rows.Scan(&t.TestRunID, &t.RunTitle, &t.At, &t.Branch, &t.Occurrences, &t.Evidence); err != nil {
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
