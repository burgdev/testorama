package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/db"
)

// ErrVisibilityUnavailable marks a row-visibility boundary that could not
// be resolved: reads refuse fail-closed (never degrade to "no boundary").
// The API layer maps it onto the visibility-unavailable 500 envelope.
var ErrVisibilityUnavailable = errors.New("visibility boundary unavailable")

// QueryService is the read/settings surface for the metrics API (thin,
// like internal/query): registry, series with grouping over point context,
// settings, chart preferences.
type QueryService struct {
	db *db.DB
	// StandingFilter resolves the request's row-visibility boundary as a
	// compiled testruns fragment — "(sql)" over the `l` alias + positional
	// args; ("", nil) = no boundary. The server wires query.Service's
	// boundary through (internal/query may not be imported here — the
	// settings plane already imports this package). nil = unrestricted
	// (hand-built servers). Errors fail closed (ErrVisibilityUnavailable).
	StandingFilter func(ctx context.Context, project string) (string, []any, error)
}

// visGate renders the AND-able visible-runs gate for a column holding a
// testrun id: every metric row and summary rides a run, so the boundary
// (run-keyed) maps cleanly onto "the row's run is visible". The gate is
// UNCONDITIONAL in one respect (openspec add-deletion-hiding): hidden
// runs never feed metric history — there is no show-hidden view here,
// statistics exclude hidden entities full stop. Returns ("", nil) only
// when no boundary applies AND ... which never happens post-hiding: the
// hidden predicate alone always renders a fragment.
func (s *QueryService) visGate(ctx context.Context, project, col string) (string, []any, error) {
	inner := "l.project_id = ? AND l.hidden = 0"
	args := []any{project}
	if s.StandingFilter != nil {
		frag, fargs, err := s.StandingFilter(ctx, project)
		if err != nil {
			return "", nil, fmt.Errorf("%w: %w", ErrVisibilityUnavailable, err)
		}
		if frag != "" {
			inner += " AND (" + frag + ")"
			args = append(args, fargs...)
		}
	}
	return " AND " + col + " IN (SELECT l.id FROM testruns l WHERE " + inner + ")", args, nil
}

// hiddenRowGate is the RESULT+CASE half of the hidden-entity seam
// (add-deletion-hiding), applied beside the run-keyed visGate: metric_rows
// carry result_id and case_id, so a hidden RESULT (of a visible run) and
// a hidden CASE drop out of samples, registry counts and charts. Empty
// ids are run-anchored rows (the perf/coverage population, migration
// 00018) — no result/case to hide, they stay (their RUN gate governs).
func hiddenRowGate(alias string) string {
	c := func(col string) string {
		if alias == "" {
			return col
		}
		return alias + "." + col
	}
	return " AND (" + c("result_id") + " = '' OR NOT EXISTS (SELECT 1 FROM test_results hr WHERE hr.id = " + c("result_id") + " AND hr.hidden = 1))" +
		" AND (" + c("case_id") + " = '' OR NOT EXISTS (SELECT 1 FROM test_cases hc WHERE hc.id = " + c("case_id") + " AND hc.hidden = 1))"
}

// hiddenCaseGate is hiddenRowGate's case half for metric_run_summaries
// (no result_id column — summaries aggregate a run's points per case).
func hiddenCaseGate(alias string) string {
	c := "case_id"
	if alias != "" {
		c = alias + "." + c
	}
	return " AND (" + c + " = '' OR NOT EXISTS (SELECT 1 FROM test_cases hc WHERE hc.id = " + c + " AND hc.hidden = 1))"
}

// NewQueryService builds the read service over the shared DB handle.
func NewQueryService(d *db.DB) *QueryService { return &QueryService{db: d} }

// RegistryItem is one metric in the project registry.
type RegistryItem struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Units        []string `json:"units"`
	Quarantined  int64    `json:"quarantined"`
	UnitConflict bool     `json:"unitConflict"`
	Cases        int64    `json:"cases"`
	Points       int64    `json:"points"`
	Dense        bool     `json:"dense"`
	Scalar       bool     `json:"scalar"`
	EarliestAt   int64    `json:"earliestAt"`
	LatestAt     int64    `json:"latestAt"`
}

// Registry lists the project's metrics (names, types, units, quarantine
// flags) — GROUP BY (name, type, unit) merged in Go so a metric that
// changed type or unit mid-history still renders as one entry with the
// units it has used and the quarantine count. Case counting is
// scope-aware: run-anchored rows (case_id ”, the perf/coverage
// population) never count as a case.
func (s *QueryService) Registry(ctx context.Context, projectID string) ([]RegistryItem, error) {
	gate, gargs, verr := s.visGate(ctx, projectID, "testrun_id")
	if verr != nil {
		return nil, verr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT name, type, unit, COUNT(*),
			COUNT(DISTINCT CASE WHEN scope = 'case' THEN case_id END),
			SUM(quarantine), MAX(dense), MIN(dense), MIN(captured_at), MAX(captured_at)
		FROM metric_rows WHERE project_id = ?`+gate+hiddenRowGate("")+`
		GROUP BY name, type, unit`), append([]any{projectID}, gargs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byName := map[string]*RegistryItem{}
	var order []string
	for rows.Next() {
		var name, typ, unit string
		var cnt, cases, quarantined int64
		var maxDense, minDense int
		var earliest, latest int64
		if err := rows.Scan(&name, &typ, &unit, &cnt, &cases, &quarantined,
			&maxDense, &minDense, &earliest, &latest); err != nil {
			return nil, err
		}
		it, ok := byName[name]
		if !ok {
			it = &RegistryItem{Name: name, Type: typ}
			byName[name] = it
			order = append(order, name)
		}
		if unit != "" && !contains(it.Units, unit) {
			it.Units = append(it.Units, unit)
		}
		it.Points += cnt
		if cases > it.Cases {
			it.Cases = cases // per-group distinct; max is the union
		}
		it.Quarantined += quarantined
		if maxDense == 1 {
			it.Dense = true
		}
		if minDense == 0 {
			it.Scalar = true
		}
		if it.EarliestAt == 0 || (earliest > 0 && earliest < it.EarliestAt) {
			it.EarliestAt = earliest
		}
		if latest > it.LatestAt {
			it.LatestAt = latest
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(order)
	out := make([]RegistryItem, 0, len(order))
	for _, n := range order {
		it := byName[n]
		it.UnitConflict = it.Quarantined > 0
		out = append(out, *it)
	}
	return out, nil
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// SeriesOpts filters one series query.
type SeriesOpts struct {
	Name    string
	Case    string
	Scope   string // '' = both; 'case' | 'run' restricts to one scope
	From    int64  // epoch ms, 0 = open
	To      int64  // epoch ms, 0 = open
	Dims    map[string]string
	GroupBy string
	Limit   int
}

// SeriesPoint is one point of one group bucket.
type SeriesPoint struct {
	CapturedAt int64             `json:"capturedAt"`
	Value      float64           `json:"value,omitempty"`
	ValueStr   string            `json:"valueStr,omitempty"`
	Unit       string            `json:"unit,omitempty"`
	Quarantine bool              `json:"quarantine,omitempty"`
	CaseID     string            `json:"caseId"`
	TestRunID  string            `json:"testrunId"`
	ResultID   string            `json:"resultId"`
	Dims       map[string]string `json:"dims,omitempty"`
}

// rawPoint is a fetched row before grouping.
type rawPoint struct {
	SeriesPoint
	typ string
}

// RunSummary is one per-run summary in the window (forever-lived — the
// history that survives attachment pruning).
type RunSummary struct {
	TestRunID string   `json:"testrunId"`
	CaseID    string   `json:"caseId"`
	Name      string   `json:"name"`
	Unit      string   `json:"unit,omitempty"`
	Count     int64    `json:"count"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	Mean      *float64 `json:"mean,omitempty"`
	P95       *float64 `json:"p95,omitempty"`
	FirstAt   int64    `json:"firstAt"`
	LastAt    int64    `json:"lastAt"`
}

// SeriesResult answers one series query.
type SeriesResult struct {
	Metric  RegistryItem  `json:"metric"`
	GroupBy string        `json:"groupBy,omitempty"`
	Series  []SeriesGroup `json:"series"`
	Runs    []RunSummary  `json:"runs"`
	Total   int64         `json:"total"`
}

// SeriesGroup is one group_by bucket ("" when ungrouped).
type SeriesGroup struct {
	Group  string        `json:"group"`
	Points []SeriesPoint `json:"points"`
}

// Series runs one filtered series query. Group keys resolve at query time
// from the point's context — envelope/CSV dims (dim.*), testRun properties
// (env.*), test labels (label.* / tag) and result parameters (param.*) —
// joined/batched here, never denormalized onto the rows.
func (s *QueryService) Series(ctx context.Context, projectID string, o SeriesOpts) (*SeriesResult, error) {
	if o.Name == "" {
		return nil, fmt.Errorf("metric name is required")
	}
	limit := o.Limit
	if limit <= 0 {
		limit = 2000
	}
	if limit > 10000 {
		limit = 10000
	}
	gate, gargs, verr := s.visGate(ctx, projectID, "m.testrun_id")
	if verr != nil {
		return nil, verr
	}
	sb := strings.Builder{}
	sb.WriteString(`
		SELECT m.captured_at, m.value_num, m.value_str, m.unit, m.quarantine,
		       m.case_id, m.testrun_id, m.result_id, m.dims_json, m.type
		FROM metric_rows m
		WHERE m.project_id = ? AND m.name = ?`)
	args := append([]any{projectID, o.Name}, gargs...)
	sb.WriteString(gate)
	sb.WriteString(hiddenRowGate("m"))
	if o.Case != "" {
		sb.WriteString(" AND m.case_id = ?")
		args = append(args, o.Case)
	}
	if o.Scope == ScopeCase || o.Scope == ScopeRun {
		sb.WriteString(" AND m.scope = ?")
		args = append(args, o.Scope)
	}
	if o.From > 0 {
		sb.WriteString(" AND m.captured_at >= ?")
		args = append(args, o.From)
	}
	if o.To > 0 {
		sb.WriteString(" AND m.captured_at <= ?")
		args = append(args, o.To)
	}
	// Dims filters belong in the SQL, BEFORE the limit: a Go-side
	// post-filter would only see the limit-fetched window and silently
	// drop matches beyond it (and under-report Total). Both dialects take
	// the key and value as bound parameters — SQLite json_extract with a
	// JSON-escaped path argument, Postgres the ->> operator (plain-text
	// key). Semantics: a point matches when dims_json CARRIES the key with
	// exactly that value; a missing key never matches (NULL), not even
	// against an empty-string filter.
	if len(o.Dims) > 0 {
		dimKeys := make([]string, 0, len(o.Dims))
		for k := range o.Dims {
			dimKeys = append(dimKeys, k)
		}
		sort.Strings(dimKeys) // deterministic SQL and placeholder order
		for _, k := range dimKeys {
			if s.db.Dialect == db.DialectPostgres {
				sb.WriteString(" AND m.dims_json ->> ? = ?")
				args = append(args, k, o.Dims[k])
			} else {
				kq, _ := json.Marshal(k)
				sb.WriteString(" AND json_extract(m.dims_json, ?) = ?")
				args = append(args, "$."+string(kq), o.Dims[k])
			}
		}
	}
	sb.WriteString(" ORDER BY m.captured_at, m.id LIMIT ?")
	args = append(args, limit+1)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sb.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pts []rawPoint
	for rows.Next() {
		var p rawPoint
		var value sql.NullFloat64
		var dims string
		if err := rows.Scan(&p.CapturedAt, &value, &p.ValueStr, &p.Unit, &p.Quarantine,
			&p.CaseID, &p.TestRunID, &p.ResultID, &dims, &p.typ); err != nil {
			return nil, err
		}
		p.Value = value.Float64
		_ = json.Unmarshal([]byte(dims), &p.Dims)
		pts = append(pts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	total := int64(len(pts))
	if len(pts) > limit {
		pts = pts[:limit]
	}

	res := &SeriesResult{Metric: RegistryItem{Name: o.Name}, Total: total, GroupBy: o.GroupBy}
	if len(pts) > 0 {
		res.Metric.Type = pts[0].typ
		seenUnit := map[string]bool{}
		for _, p := range pts {
			if p.Unit != "" && !seenUnit[p.Unit] {
				seenUnit[p.Unit] = true
				res.Metric.Units = append(res.Metric.Units, p.Unit)
			}
			if p.Quarantine {
				res.Metric.Quarantined++
			}
		}
		res.Metric.Points = total
		res.Metric.UnitConflict = res.Metric.Quarantined > 0
	}

	// Group resolution (query-time joins, no denormalization).
	groups := map[string]*SeriesGroup{}
	if o.GroupBy != "" {
		if !ValidGroupBy(o.GroupBy) {
			return nil, fmt.Errorf("group_by %q is not a point-context key (dim.<k> | env.<k> | label.<name> | param.<name> | tag)", o.GroupBy)
		}
		keys, gerr := s.groupKeys(ctx, o.GroupBy, pts)
		if gerr != nil {
			return nil, gerr
		}
		for i := range pts {
			g := groupsOr(&groups, keys[i])
			g.Points = append(g.Points, pts[i].SeriesPoint)
		}
	} else {
		g := &SeriesGroup{}
		for i := range pts {
			g.Points = append(g.Points, pts[i].SeriesPoint)
		}
		groups[""] = g
	}
	names := make([]string, 0, len(groups))
	for k := range groups {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, n := range names {
		res.Series = append(res.Series, *groups[n])
	}

	runs, rerr := s.runSummaries(ctx, projectID, o)
	if rerr != nil {
		return nil, rerr
	}
	res.Runs = runs
	return res, nil
}

func groupsOr(mp *map[string]*SeriesGroup, key string) *SeriesGroup {
	if g, ok := (*mp)[key]; ok {
		return g
	}
	g := &SeriesGroup{Group: key}
	(*mp)[key] = g
	return g
}

func (s *QueryService) runSummaries(ctx context.Context, projectID string, o SeriesOpts) ([]RunSummary, error) {
	gate, gargs, verr := s.visGate(ctx, projectID, "testrun_id")
	if verr != nil {
		return nil, verr
	}
	sb := strings.Builder{}
	sb.WriteString(`
		SELECT testrun_id, case_id, name, unit, cnt, min, max, mean, p95, first_at, last_at
		FROM metric_run_summaries WHERE project_id = ? AND name = ?`)
	args := append([]any{projectID, o.Name}, gargs...)
	sb.WriteString(gate)
	sb.WriteString(hiddenCaseGate(""))
	if o.Case != "" {
		sb.WriteString(" AND case_id = ?")
		args = append(args, o.Case)
	}
	if o.Scope == ScopeCase || o.Scope == ScopeRun {
		sb.WriteString(" AND scope = ?")
		args = append(args, o.Scope)
	}
	if o.From > 0 {
		sb.WriteString(" AND last_at >= ?")
		args = append(args, o.From)
	}
	if o.To > 0 {
		sb.WriteString(" AND last_at <= ?")
		args = append(args, o.To)
	}
	sb.WriteString(" ORDER BY last_at, testrun_id LIMIT 500")
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sb.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunSummary
	for rows.Next() {
		var r RunSummary
		var minV, maxV, meanV, p95V sql.NullFloat64
		if err := rows.Scan(&r.TestRunID, &r.CaseID, &r.Name, &r.Unit, &r.Count,
			&minV, &maxV, &meanV, &p95V, &r.FirstAt, &r.LastAt); err != nil {
			return nil, err
		}
		if minV.Valid {
			v := minV.Float64
			r.Min = &v
		}
		if maxV.Valid {
			v := maxV.Float64
			r.Max = &v
		}
		if meanV.Valid {
			v := meanV.Float64
			r.Mean = &v
		}
		if p95V.Valid {
			v := p95V.Float64
			r.P95 = &v
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// groupKeys resolves the group key of every point, batched by key kind.
func (s *QueryService) groupKeys(ctx context.Context, groupBy string, pts []rawPoint) ([]string, error) {
	out := make([]string, len(pts))
	switch {
	case strings.HasPrefix(groupBy, "dim."):
		key := groupBy[4:]
		for i := range pts {
			out[i] = pts[i].Dims[key]
		}
		return out, nil
	case groupBy == "tag" || strings.HasPrefix(groupBy, "label."):
		name := "tag"
		if strings.HasPrefix(groupBy, "label.") {
			name = groupBy[6:]
		}
		byResult := map[string]string{}
		if err := s.batchedLabels(ctx, name, distinctResultIDs(pts), byResult); err != nil {
			return nil, err
		}
		for i := range pts {
			out[i] = byResult[pts[i].ResultID]
		}
		return out, nil
	case strings.HasPrefix(groupBy, "env."):
		key := groupBy[4:]
		byTestRun := map[string]string{}
		if err := s.batchedProps(ctx, key, distinctTestRunIDs(pts), byTestRun); err != nil {
			return nil, err
		}
		for i := range pts {
			out[i] = byTestRun[pts[i].TestRunID]
		}
		return out, nil
	case strings.HasPrefix(groupBy, "param."):
		key := groupBy[6:]
		params, err := s.parameters(ctx, distinctResultIDs(pts))
		if err != nil {
			return nil, err
		}
		for i := range pts {
			out[i] = params[pts[i].ResultID][key]
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported group_by %q", groupBy)
}

// batch resolution chunk (IN-list size).
const batchChunk = 500

func distinctResultIDs(pts []rawPoint) []string {
	seen := map[string]bool{}
	var out []string
	for i := range pts {
		if id := pts[i].ResultID; id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func distinctTestRunIDs(pts []rawPoint) []string {
	seen := map[string]bool{}
	var out []string
	for i := range pts {
		if id := pts[i].TestRunID; id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// batchedLabels resolves label values per result id.
func (s *QueryService) batchedLabels(ctx context.Context, name string, resultIDs []string, into map[string]string) error {
	for start := 0; start < len(resultIDs); start += batchChunk {
		end := start + batchChunk
		if end > len(resultIDs) {
			end = len(resultIDs)
		}
		chunk := resultIDs[start:end]
		sb := strings.Builder{}
		sb.WriteString(`SELECT result_id, value FROM test_labels WHERE name = ? AND result_id IN (`)
		sb.WriteString(strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ","))
		sb.WriteString(`)`)
		args := make([]any, 0, len(chunk)+1)
		args = append(args, name)
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sb.String()), args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var rid, value string
			if err := rows.Scan(&rid, &value); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				return err
			}
			if _, ok := into[rid]; !ok { // first label wins (deterministic)
				into[rid] = value
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()
	}
	return nil
}

// batchedProps resolves testRun-property values per testRun id.
func (s *QueryService) batchedProps(ctx context.Context, key string, testRunIDs []string, into map[string]string) error {
	for start := 0; start < len(testRunIDs); start += batchChunk {
		end := start + batchChunk
		if end > len(testRunIDs) {
			end = len(testRunIDs)
		}
		chunk := testRunIDs[start:end]
		sb := strings.Builder{}
		sb.WriteString(`SELECT testrun_id, value FROM testrun_properties WHERE key = ? AND testrun_id IN (`)
		sb.WriteString(strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ","))
		sb.WriteString(`)`)
		args := make([]any, 0, len(chunk)+1)
		args = append(args, key)
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sb.String()), args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var lid, value string
			if err := rows.Scan(&lid, &value); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				return err
			}
			if _, ok := into[lid]; !ok {
				into[lid] = value
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()
	}
	return nil
}

// parameters loads result parameters (name → value per result id) — Go-side
// resolution keeps the dialect out of the SQL (json_extract differs).
func (s *QueryService) parameters(ctx context.Context, resultIDs []string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for start := 0; start < len(resultIDs); start += batchChunk {
		end := start + batchChunk
		if end > len(resultIDs) {
			end = len(resultIDs)
		}
		chunk := resultIDs[start:end]
		sb := strings.Builder{}
		sb.WriteString(`SELECT id, parameters_json FROM test_results WHERE id IN (`)
		sb.WriteString(strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ","))
		sb.WriteString(`)`)
		args := make([]any, 0, len(chunk))
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sb.String()), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id, raw string
			if err := rows.Scan(&id, &raw); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, err
			}
			params := map[string]string{}
			var parsed []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			}
			if json.Unmarshal([]byte(raw), &parsed) == nil {
				for _, p := range parsed {
					params[p.Name] = p.Value
				}
			}
			out[id] = params
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return out, nil
}

// --- settings ------------------------------------------------------------------

// SettingsView is the project's metric settings as served by the API.
type SettingsView Config

// Settings reads the project's settings (absent row = defaults).
func (s *QueryService) Settings(ctx context.Context, projectID string) (SettingsView, error) {
	cfg, err := loadConfig(ctx, s.db, projectID)
	if err != nil {
		return SettingsView{}, err
	}
	if cfg.Dims == nil {
		cfg.Dims = []DimRule{}
	}
	return SettingsView(cfg), nil
}

// SaveSettings validates and persists settings.
func (s *QueryService) SaveSettings(ctx context.Context, projectID string, cfg Config, now int64) error {
	return SaveConfig(ctx, s.db, projectID, cfg, now)
}

// --- chart preferences ----------------------------------------------------------

// ChartView is the GET /chart response: the metric's shape, the stored
// preference (when one exists and validates) and the effective preference
// actually rendering — stored wins, the auto-proposed default by type
// otherwise (and when a stored pref has gone invalid, default wins and
// invalid=true explains why).
type ChartView struct {
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Scalar    bool       `json:"scalar"`
	Stored    *ChartPref `json:"stored,omitempty"`
	Invalid   bool       `json:"invalid,omitempty"`
	Effective ChartPref  `json:"effective"`
	Default   ChartPref  `json:"default"`
}

// Chart reads one metric's chart preference. Returns (nil, false, nil)
// when the metric has no rows in the project (the caller 404s).
func (s *QueryService) Chart(ctx context.Context, projectID, name string) (*ChartView, bool, error) {
	// Metric shape from the registry columns. Aggregates without GROUP BY
	// always answer one row (NULLs when no rows match) — scan nullable and
	// treat an invalid type as "no such metric". Under a boundary the
	// shape query rides the gate: a metric whose only rows live in
	// invisible runs 404s exactly like a missing one.
	gate, gargs, verr := s.visGate(ctx, projectID, "testrun_id")
	if verr != nil {
		return nil, false, verr
	}
	var typ sql.NullString
	var maxDense, minDense sql.NullFloat64
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT type, MAX(dense), MIN(dense) FROM metric_rows WHERE project_id = ? AND name = ?`+gate+hiddenRowGate("")),
		append([]any{projectID, name}, gargs...)...).Scan(&typ, &maxDense, &minDense)
	if err == sql.ErrNoRows || (err == nil && !typ.Valid) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	def := DefaultChartPref(name, ValueType(typ.String), minDense.Float64 == 0)
	view := &ChartView{Name: name, Type: typ.String, Scalar: minDense.Float64 == 0,
		Default: def, Effective: def}

	var prefJSON string
	err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT pref_json FROM metric_chart_prefs WHERE project_id = ? AND name = ?`),
		projectID, name).Scan(&prefJSON)
	switch err {
	case nil:
		var pref ChartPref
		if jerr := json.Unmarshal([]byte(prefJSON), &pref); jerr == nil &&
			ValidateChartPref([]byte(prefJSON)) == nil {
			p := pref
			view.Stored = &p
			view.Effective = pref
		} else {
			// Stored but no longer valid (validation evolved, or smuggled
			// past an older write path): fall back to the default, loudly.
			view.Invalid = true
		}
	case sql.ErrNoRows:
		// no stored pref — default stays effective
	default:
		return nil, false, err
	}
	return view, true, nil
}

// SaveChart validates and persists one metric's chart preference.
func (s *QueryService) SaveChart(ctx context.Context, projectID, name string, pref []byte, now int64) error {
	if err := ValidateChartPref(pref); err != nil {
		return err
	}
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO metric_chart_prefs (project_id, name, pref_json, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (project_id, name) DO UPDATE SET
			pref_json = excluded.pref_json, updated_at = excluded.updated_at`),
		projectID, name, string(pref), now)
	return err
}

// --- run-level metrics (perf files) --------------------------------------------

// RunMetricValue is one individual current measurement of a run-level
// metric key (Allure's "Current values" list): the measured object, its
// value, its own timing window and the file it was read from.
type RunMetricValue struct {
	Object  string  `json:"id"`
	Value   float64 `json:"value"`
	StartMs int64   `json:"startMs"`
	StopMs  int64   `json:"stopMs"`
	File    string  `json:"file"`
}

// RunMetric is one run-level metric key on a testRun's surface: the
// per-key aggregates of the run's measurements (Count/Total/Avg/Min/Max —
// Allure's report row), the delta of the average against the previous run
// that carried the key (what Allure saves into history is the average per
// key per run), and the current measurements per object.
type RunMetric struct {
	Name    string           `json:"name"`
	Unit    string           `json:"unit,omitempty"`
	Count   int64            `json:"count"`
	Total   *float64         `json:"total,omitempty"`
	Min     *float64         `json:"min,omitempty"`
	Max     *float64         `json:"max,omitempty"`
	Mean    *float64         `json:"mean,omitempty"` // average-per-key-per-run
	Objects int64            `json:"objects"`        // distinct measured objects
	LastAt  int64            `json:"lastAt"`
	Values  []RunMetricValue `json:"values,omitempty"`

	PreviousRunID string   `json:"previousRunId,omitempty"`
	PreviousMean  *float64 `json:"previousMean,omitempty"`
	PreviousAt    int64    `json:"previousAt,omitempty"`
	Delta         *float64 `json:"delta,omitempty"`        // mean - previousMean
	DeltaPercent  *float64 `json:"deltaPercent,omitempty"` // relative to |previousMean|
	Better        string   `json:"better,omitempty"`       // configured lower|higher
	// Worse flags a delta that is a change for the WORSE per the better
	// direction (nil when no direction is configured or no previous run
	// exists — no verdict is invented).
	Worse *bool `json:"worse,omitempty"`
}

// runKeyAgg aggregates one key's run-scope summary rows (per measured
// object) into the per-key row: count = SUM(cnt), mean = weighted by cnt
// (SUM(mean*cnt)/SUM(cnt) — exactly the overall mean), min/max = envelope.
type runKeyAgg struct {
	count   int64
	objects int64
	weight  float64 // sum(mean*cnt) — only over summaries that HAVE a mean
	total   float64
	meanSet bool
	min     float64
	max     float64
	hasMin  bool
	hasMax  bool
	unit    string
	lastAt  int64
}

func (a *runKeyAgg) add(cnt int64, minV, maxV, meanV sql.NullFloat64, unit string, lastAt int64) {
	a.count += cnt
	a.objects++
	if meanV.Valid {
		a.weight += meanV.Float64 * float64(cnt)
		a.total += meanV.Float64 * float64(cnt)
		a.meanSet = true
	}
	if minV.Valid && (!a.hasMin || minV.Float64 < a.min) {
		a.min = minV.Float64
		a.hasMin = true
	}
	if maxV.Valid && (!a.hasMax || maxV.Float64 > a.max) {
		a.max = maxV.Float64
		a.hasMax = true
	}
	if unit != "" {
		a.unit = unit
	}
	if lastAt > a.lastAt {
		a.lastAt = lastAt
	}
}

// RunMetrics surfaces one testRun's run-level metric keys: per-key
// aggregates of the run, the current per-object values, and the delta of
// the average against the most recent earlier run carrying the key. The
// better direction (metrics settings) turns a delta into a worse/better
// verdict; without it deltas render directionless.
func (s *QueryService) RunMetrics(ctx context.Context, projectID, testRunID string) ([]RunMetric, error) {
	// This run's run-scope summaries, aggregated per key.
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT name, unit, cnt, min, max, mean, last_at
		FROM metric_run_summaries
		WHERE project_id = ? AND testrun_id = ? AND scope = 'run'
		ORDER BY name, identity_json`), projectID, testRunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byName := map[string]*runKeyAgg{}
	var order []string
	for rows.Next() {
		var name, unit string
		var cnt, lastAt int64
		var minV, maxV, meanV sql.NullFloat64
		if err := rows.Scan(&name, &unit, &cnt, &minV, &maxV, &meanV, &lastAt); err != nil {
			return nil, err
		}
		a, ok := byName[name]
		if !ok {
			a = &runKeyAgg{}
			byName[name] = a
			order = append(order, name)
		}
		a.add(cnt, minV, maxV, meanV, unit, lastAt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return nil, nil
	}

	// Current measurements per key (bounded — the per-run raw window).
	valRows, verr := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT name, identity_json, value_num, captured_at, stop_at, attachment
		FROM metric_rows
		WHERE project_id = ? AND testrun_id = ? AND scope = 'run'
		ORDER BY name, captured_at, id
		LIMIT 5000`), projectID, testRunID)
	if verr != nil {
		return nil, verr
	}
	defer valRows.Close()
	values := map[string][]RunMetricValue{}
	for valRows.Next() {
		var name, identity, attachment string
		var value float64
		var start, stop int64
		if err := valRows.Scan(&name, &identity, &value, &start, &stop, &attachment); err != nil {
			return nil, err
		}
		object := objectOfIdentity(identity)
		values[name] = append(values[name], RunMetricValue{
			Object: object, Value: value, StartMs: start, StopMs: stop, File: attachment})
	}
	if err := valRows.Err(); err != nil {
		return nil, err
	}

	cfg, cerr := loadConfig(ctx, s.db, projectID)
	if cerr != nil {
		return nil, cerr
	}

	out := make([]RunMetric, 0, len(order))
	for _, name := range order {
		a := byName[name]
		rm := RunMetric{Name: name, Unit: a.unit, Count: a.count, Objects: a.objects, LastAt: a.lastAt}
		if a.meanSet {
			total := a.total
			mean := a.weight / float64(a.count)
			rm.Total = &total
			rm.Mean = &mean
			if a.hasMin {
				minV := a.min
				rm.Min = &minV
			}
			if a.hasMax {
				maxV := a.max
				rm.Max = &maxV
			}
		}
		rm.Values = values[name]

		// Previous run carrying this key: the most recent OTHER testRun
		// with run-scope summaries for the name (last_at = that run's
		// latest measurement — the history ordering Allure uses).
		prev, pok, perr := s.previousRunKey(ctx, projectID, testRunID, name)
		if perr != nil {
			return nil, perr
		}
		if pok {
			rm.PreviousRunID = prev.runID
			rm.PreviousAt = prev.agg.lastAt
			if prev.agg.meanSet && rm.Mean != nil {
				pm := prev.agg.weight / float64(prev.agg.count)
				rm.PreviousMean = &pm
				delta := *rm.Mean - pm
				rm.Delta = &delta
				if pm != 0 {
					// Relative to |previousMean| (the struct contract): a
					// magnitude ratio must not flip sign on negative baselines
					// (a drop from -200 to -100 is a +50% change, not -50%).
					pct := delta / math.Abs(pm) * 100
					rm.DeltaPercent = &pct
				}
			}
		}
		if dir, ok := cfg.Better[name]; ok {
			rm.Better = string(dir)
			if rm.Delta != nil && *rm.Delta != 0 {
				worse := (*rm.Delta > 0) == (dir == BetterLower)
				rm.Worse = &worse
			}
		}
		out = append(out, rm)
	}
	return out, nil
}

// previousRunKey resolves the most recent EARLIER run carrying a
// run-scope summary for one metric key, aggregated over that run's
// objects. "Previous" is chronological (testruns.created_at — a run
// started after this one is a successor, not a predecessor, whatever
// its measurement timestamps say). Ties on created_at break on testrun
// id (DESC) so the pick is deterministic; runs created in the SAME
// millisecond as this one are never its predecessors (strict <) — a
// same-timestamp pair renders directionless rather than guessing an
// order.
//
// Two steps on purpose: resolve the previous RUN first (one cheap row),
// then aggregate ALL of that run's objects for the key unbounded — a
// LIMIT over summary ROWS here would cap the previous run's OBJECTS,
// not runs, and silently mis-delta keys with more objects than the
// limit (objects per key are bounded by the cardinality cap, not by any
// query window).
func (s *QueryService) previousRunKey(ctx context.Context, projectID, testRunID, name string) (struct {
	runID string
	agg   runKeyAgg
}, bool, error) {
	var out struct {
		runID string
		agg   runKeyAgg
	}
	var thisCreated int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT created_at FROM testruns WHERE id = ?`), testRunID).Scan(&thisCreated); err != nil {
		return out, false, nil // unknown run (or pruned): no delta, never an error
	}
	// The previous run must itself be inside the caller's boundary: a
	// delta against an invisible run would leak its id, timing and mean.
	prevGate, pgargs, verr := s.visGate(ctx, projectID, "s.testrun_id")
	if verr != nil {
		return out, false, verr
	}
	var prevID string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT s.testrun_id FROM metric_run_summaries s
		JOIN testruns t ON t.id = s.testrun_id
		WHERE s.project_id = ? AND s.scope = 'run' AND s.name = ?
		  AND s.testrun_id != ? AND t.created_at < ?`+prevGate+hiddenCaseGate("s")+`
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT 1`), append([]any{projectID, name, testRunID, thisCreated}, pgargs...)...).Scan(&prevID)
	// (*sql.Row).Scan answers sql.ErrNoRows bare (sql.go), so the
	// wrapping-aware form matches the same value.
	if errors.Is(err, sql.ErrNoRows) {
		return out, false, nil
	}
	if err != nil {
		return out, false, err
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT unit, cnt, min, max, mean, last_at
		FROM metric_run_summaries
		WHERE project_id = ? AND testrun_id = ? AND scope = 'run' AND name = ?`),
		projectID, prevID, name)
	if err != nil {
		return out, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var unit string
		var cnt, lastAt int64
		var minV, maxV, meanV sql.NullFloat64
		if err := rows.Scan(&unit, &cnt, &minV, &maxV, &meanV, &lastAt); err != nil {
			return out, false, err
		}
		out.agg.add(cnt, minV, maxV, meanV, unit, lastAt)
	}
	if err := rows.Err(); err != nil {
		return out, false, err
	}
	out.runID = prevID
	return out, true, nil
}

// objectOfIdentity unwraps the measured-object id from a run-anchored
// row's canonical identity JSON ({"id": "..."}); anything else reads as
// the raw string (defensive — the column is ours, but never trust stored
// JSON shape on the read path).
func objectOfIdentity(identity string) string {
	var m map[string]string
	if json.Unmarshal([]byte(identity), &m) == nil {
		if id, ok := m["id"]; ok && id != "" {
			return id
		}
	}
	return identity
}
