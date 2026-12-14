// The failure-reason projection read (openspec add-analytics-foundations
// §2 + §4b): groups a run's failed/broken results by their ingest-stamped
// message_key (the projection identity: status + first normalized message
// line), answering the Failures tab's "why is this run red" census. The
// stamp is frozen at match time; this read NEVER recomputes keys.
//
// Semantics (the S4b wire contract, mirrored from the UI fetcher's
// documented shape — views/TestRunReportView.vue):
//   - count: THIS run's latest-attempt failing results sharing the key
//     (is_latest=1, hidden results excluded — the display seam).
//   - message: the representative FIRST LINE, raw, from this run's
//     newest occurrence (created_at, id tiebreak).
//   - since/sinceRun: the first occurrence PROJECT-WIDE for that key,
//     walked over non-hidden runs (the same lh-join seam every query-
//     plane read uses); hidden runs never contribute "since".
//   - defectId: the representative row's match-time defect snapshot.
//   - resultIds: this run's results in the group, newest first, ≤20
//     (the drill-down set — bounded; count stays the honest total).
//   - groups: count-desc, then messageKey for a stable order; `limit`
//     bounds the group count (default 50, capped at MaxLimit).
package query

import (
	"context"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// FailureReasonGroup is one failure-reason census row (§4b contract).
type FailureReasonGroup struct {
	MessageKey string   `json:"messageKey"`
	Status     string   `json:"status"`
	Message    string   `json:"message"`
	Count      int64    `json:"count"`
	Since      int64    `json:"since"`
	SinceRun   string   `json:"sinceRun,omitempty"`
	DefectID   string   `json:"defectId,omitempty"`
	ResultIDs  []string `json:"resultIds"`
}

// failureGroupResultCap bounds resultIds per group (the drill-down set).
const failureGroupResultCap = 20

// censusKeyChunk caps one message-key IN (...) batch of the census's
// batched first-occurrence pass (the bounded-batch law; paramsChunk and
// matrixReqChunk are the siblings).
const censusKeyChunk = 200

// defaultFailureGroupsLimit is the group-count default (the UI asks 50).
const defaultFailureGroupsLimit = 50

// FailureGroups answers the run's failure-reason census. The run gate is
// the shared compare gate (org + project boundary + hidden + visibility
// seam — an invisible run answers the same honest 404 everywhere).
func (s *Service) FailureGroups(ctx context.Context, org, project, run string, limit int, showHidden bool) ([]FailureReasonGroup, *ingest.APIError) {
	if limit <= 0 {
		limit = defaultFailureGroupsLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.gateCompareRun(ctx, sc, project, run, showHidden); aerr != nil {
		return nil, aerr
	}
	// One walk over the run's failing latest attempts, grouped in Go:
	// ordered by key then newest-first, so each group's first row is the
	// representative and resultIds fall out newest-first.
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT message_key, status, message, COALESCE(defect_id,''), id, created_at
		 FROM test_results
		 WHERE testrun_id = ? AND is_latest = 1 AND hidden = 0
		   AND status IN ('failed','broken') AND message_key <> ''
		 ORDER BY message_key, created_at DESC, id DESC`), run)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	type acc struct {
		g         FailureReasonGroup
		results   []string
		represent bool
	}
	groups := map[string]*acc{}
	order := []string{}
	for rows.Next() {
		var key, status, message, defectID, resultID string
		var createdAt int64
		if err := rows.Scan(&key, &status, &message, &defectID, &resultID, &createdAt); err != nil {
			return nil, s.internalQ(err)
		}
		g, ok := groups[key]
		if !ok {
			g = &acc{}
			g.g.MessageKey = key
			groups[key] = g
			order = append(order, key)
		}
		g.g.Count++
		if !g.represent {
			// newest row in the walk for this key = the representative
			g.represent = true
			g.g.Status = status
			g.g.DefectID = defectID
			if i := strings.IndexByte(message, '\n'); i >= 0 {
				message = message[:i]
			}
			g.g.Message = message
		}
		if len(g.results) < failureGroupResultCap {
			g.results = append(g.results, resultID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	// First occurrence across the scope's project set: the URL project
	// on a real read, every EFFECTIVE member on a virtual one (the
	// aggregate view the virtual project IS — a key first seen in ANY
	// member's runs is the first occurrence the view reports; the run
	// gate above has already refused zero-member scopes). ONE batched
	// windowed query per key chunk (optimize-db-schema: the per-group
	// probe loop was an N+1 — one first-occurrence query per message key;
	// ROW_NUMBER over the chunk's IN-list computes every group's arg-min
	// (created_at, id) in one pass), over non-hidden runs unless the
	// maintainer view asked otherwise. optimize-read-paths TASK 0(b):
	// the probe runs AFTER the sort and covers ONLY the returned
	// (top-limit) groups — a project carrying ten thousand live keys
	// pays fifty anchors at limit 50, not ten thousand — and the chunk
	// WHERE echoes the partial index's predicate (`message_key <> ''`),
	// without which the planner may not even consider ix_results_message_key
	// and every chunk degrades to a project-slice scan over
	// ix_results_project (EXPLAIN-pinned in failures_census_plan_test.go).
	for _, key := range order {
		g := groups[key]
		// a key missing from every chunk's result degrades to since=0 —
		// the census never fails on it (the same law the per-group miss had)
		g.g.ResultIDs = g.results
		if g.g.ResultIDs == nil {
			g.g.ResultIDs = []string{}
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := groups[order[i]], groups[order[j]]
		if a.g.Count != b.g.Count {
			return a.g.Count > b.g.Count
		}
		return a.g.MessageKey < b.g.MessageKey
	})
	out := make([]FailureReasonGroup, 0, len(order))
	for _, key := range order {
		if len(out) >= limit {
			break
		}
		out = append(out, groups[key].g)
	}
	ids := sc.projectIDs()
	inPh := placeholders(len(ids))
	inArgs := make([]any, len(ids))
	for i, id := range ids {
		inArgs[i] = id
	}
	hid := map[bool]string{true: "", false: " AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)"}[showHidden]
	for start := 0; start < len(out); start += censusKeyChunk {
		end := start + censusKeyChunk
		if end > len(out) {
			end = len(out)
		}
		chunk := out[start:end]
		keys := make([]string, 0, len(chunk))
		for _, g := range chunk {
			keys = append(keys, g.MessageKey)
		}
		keyPh := placeholders(len(keys))
		args := make([]any, 0, len(inArgs)+len(keys))
		args = append(args, inArgs...)
		for _, k := range keys {
			args = append(args, k)
		}
		sinceRows, serr := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT message_key, created_at, testrun_id FROM (
				SELECT r.message_key, r.created_at, r.testrun_id,
				       ROW_NUMBER() OVER (PARTITION BY r.message_key ORDER BY r.created_at ASC, r.id ASC) AS rn
				FROM test_results r
				WHERE r.project_id IN (`+inPh+`) AND r.message_key IN (`+keyPh+`) AND r.message_key <> ''`+hid+`
			) ranked WHERE rn = 1`), args...)
		if serr != nil {
			return nil, s.internalQ(serr) // the batch IS the page now: it cannot degrade per-group
		}
		byKey := make(map[string]*FailureReasonGroup, len(chunk))
		for i := range chunk {
			byKey[chunk[i].MessageKey] = &chunk[i]
		}
		for sinceRows.Next() {
			var key string
			var since int64
			var sinceRun string
			if err := sinceRows.Scan(&key, &since, &sinceRun); err != nil {
				_ = sinceRows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the key-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, s.internalQ(err)
			}
			if g, ok := byKey[key]; ok && g != nil {
				g.Since = since
				g.SinceRun = sinceRun
			}
		}
		if err := sinceRows.Err(); err != nil {
			_ = sinceRows.Close()
			return nil, s.internalQ(err)
		}
		_ = sinceRows.Close()
	}
	return out, nil
}
