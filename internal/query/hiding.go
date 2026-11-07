// The hidden-entity seam (openspec add-deletion-hiding): ONE predicate
// family joining the hidden flags of testruns / test_results / test_cases
// across the query plane, exactly like the standing-filter seam composes
// boundaries — every run-derived surface ANDs the run predicate, every
// result-derived surface ANDs both, every case surface ANDs the case
// predicate. Surfaces with their own SQL (properties, suggest values,
// dashboards' label bar, metrics history, report synthesis) AND the same
// predicates at their own WHEREs — the identical boundary at each
// surface's own gate. Each such surface carries its ANDs EXPLICITLY: a
// new surface must remember its own predicate (the run-half alone is not
// enough where results/cases are the rows being counted).
//
// ?show=hidden is the maintainer-only escape hatch: the SERVER handler
// sets ListOpts.ShowHidden after a role check (maintainer+admin see
// everything they configure — the standing-filter bypass rule); the
// service trusts the flag because only that gate ever sets it. Internal
// consumers (metrics history, dashboards, snapshots, report synthesis)
// never pass it: statistics exclude hidden entities, full stop.
package query

import (
	"context"
	"encoding/json"
	"time"
)

// Hidden predicates. Aliases are the query plane's canonical ones:
// `l` = testruns, `r` = test_results, `c` = test_cases.
const (
	// hiddenRunPred excludes hidden testruns wherever the `l` alias is
	// in scope (lists, groups, facets, counts, CSV, dashboard widgets,
	// metrics-history run gates, report trend points).
	hiddenRunPred = "l.hidden = 0"
	// hiddenResultPred excludes hidden results AND results of hidden
	// runs wherever `r` JOINs `l` (result lists, trees, case history,
	// report viewer rows): a hidden run's results are not statistics.
	hiddenResultPred = "r.hidden = 0 AND l.hidden = 0"
	// hiddenCasePred excludes hidden cases on the cases surface.
	hiddenCasePred = "c.hidden = 0"
)

// andHidden appends `AND <pred>` unless the caller carries the
// maintainer's show-hidden view.
func andHidden(where string, showHidden bool, pred string) string {
	if showHidden {
		return where
	}
	return where + " AND " + pred
}

// hiddenRunFragment is the run predicate for seams OUTSIDE this package
// (metrics history's run gate, the SSE tail, report synthesis): the
// alias contract is the caller's — here the testruns table is aliased
// `l` (the shape every external consumer already uses).
func hiddenRunFragment() string { return hiddenRunPred }

// DefaultStaleAfterDays is the removed-tests window when a project sets
// no stale_after_days (openspec add-deletion-hiding: "a case not seen
// for N days", default 30).
const DefaultStaleAfterDays = 30

// StaleKey is the project-settings key carrying the window (a positive
// integer of days; 0 disables the facet — a project can turn "not seen
// in N days" off explicitly).
const StaleKey = "stale_after_days"

// StaleAfterDays resolves the project's effective removed-tests window
// (setting > default). The setting's shape is validated on every
// project-settings write (validateSettingValue); a hand-corrupted row
// falls back to the default rather than refusing every case list.
func (s *Service) StaleAfterDays(ctx context.Context, org, project string) int {
	days := DefaultStaleAfterDays
	var raw []byte
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = '`+StaleKey+`'`),
		project).Scan(&raw); err == nil {
		var v int
		if json.Unmarshal(raw, &v) == nil && v >= 0 {
			days = v
		}
	}
	return days
}

// staleCutoffMs is the last_seen timestamp under which a case reads
// stale (0 = the facet is off: the project set stale_after_days = 0).
func (s *Service) staleCutoffMs(ctx context.Context, org, project string) int64 {
	days := s.StaleAfterDays(ctx, org, project)
	if days <= 0 {
		return 0
	}
	return time.Now().UnixMilli() - int64(days)*24*60*60*1000
}
