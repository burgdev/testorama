// Custom dashboards (openspec add-dashboards, slice 1 — backend): the
// dashboard entity (one JSON doc per row — the Grafana-model document
// with gridPos widgets), scoped CRUD following the saved-filter pattern
// (project = maintainer-curated, personal = the owner's own), default
// templates shipped as code constants, and the widget-data aggregate
// family — ONE batched query surface every widget type reads through.
//
// Visibility: every widget-data query composes the widget's RSQL filter
// with the CALLER's standing-filter boundary through filterAST (the D5
// seam) before compilation — a bounded user's dashboard never leaks an
// invisible run, and the composition cannot be widened by the widget's
// own filter branch. The metric-line widget rides the metrics service's
// own run gate (the same boundary, resolved through this service's
// seam). Resolution failures fail closed everywhere.
package query

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	mh "github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/model"
)

// Dashboard event types (SSE on mutations — broadcast on the project
// topic from the mutation's transaction, the requirements discipline).
// Defined here, not in a shared registry, to keep this change zero-touch
// on shared files.
const (
	EventDashboardCreated = "dashboard.created"
	EventDashboardUpdated = "dashboard.updated"
	EventDashboardDeleted = "dashboard.deleted"
)

// Dashboard scopes (the saved-filter vocabulary minus the group lane —
// dashboards are project-shared or personal, nothing between).
const (
	DashboardScopeProject  = "project"
	DashboardScopePersonal = "personal"
)

func validDashboardScope(scope string) bool {
	return scope == DashboardScopeProject || scope == DashboardScopePersonal
}

// --- the JSON document -----------------------------------------------------------

// DashboardDocVersion is the current dashboard document version
// (add-dashboard-refactoring §3.1, doc v2: 24×40 grid + filters).
// v1 (12×72) docs stay valid forever: saves migrate them to v2 and
// reads normalize them at scan time, so old docs and exports keep
// working. Versions older than 1 or newer than 2 are refused (alpha
// honesty, the settings planes' export rule — no cross-version ceremony).
const DashboardDocVersion = 2
const DashboardDocVersionV1 = 1

// Doc bounds: enough for a dense grid (24 widgets), a raw ECharts option
// override per widget, and a whole-document cap that keeps rows small.
// The v2 grid doubles horizontal resolution (24 columns, 40px rows);
// the height cap keeps the v1 ceiling in pixels (24×72 → 44×40).
const (
	MaxDashboardWidgets  = 24
	MaxWidgetOptionBytes = 16384
	MaxDashboardDocBytes = 262144
	MaxDashboardNameLen  = 128
	MaxWidgetTitleLen    = 256
	MaxWidgetIDLen       = 64
	MaxWidgetGroupByLen  = 128
	MaxWidgetMetricLen   = 128
	MaxWidgetDataBatch   = 16
	DashboardGridCols    = 24
	MaxWidgetH           = 44
	MaxDashboardVars     = 6
)

// DashboardDoc is the stored JSON document: version, name (mirrored from
// the row's name at save time — the row is authoritative), the widget
// grid, the dashboard filter layers (§4), and the auto-refresh default.
// Widgets carry a gridPos on the 24-column grid (x in [0,24), w in [1,24],
// x+w <= 24; y/h unbounded above but capped for sanity).
type DashboardDoc struct {
	Version int               `json:"version"`
	Name    string            `json:"name"`
	Widgets []Widget          `json:"widgets"`
	Filters *DashboardFilters `json:"filters,omitempty"`
	// Refresh is the board's auto-refresh default in seconds (0 = off;
	// min 30). The URL overrides it at view time (§5.1).
	Refresh int `json:"refresh,omitempty"`
	// GroupBy is the board's own default grouping (improve-dashboards
	// design 1): the `?group_by=` grammar — one to three comma-joined
	// levels — the author sets through the builder's settings panel.
	// The URL's non-empty ?group_by wins; Reset returns to it.
	GroupBy string `json:"groupBy,omitempty"`
}

// DashboardFilters are the author-declared filter layers (§4): the
// pinned RSQL (every widget, never opt-out-able), the quick-filter
// menus (viewer picks values from the facets query), and the default
// time range. The viewer's ad-hoc filter and the URL time range live
// in the URL, never the doc.
type DashboardFilters struct {
	Pinned string               `json:"pinned,omitempty"` // RSQL over the testRun grammar
	Vars   []DashboardFilterVar `json:"vars,omitempty"`   // ≤ 6
	Time   *DashboardTimeRange  `json:"time,omitempty"`
}

// DashboardFilterVar is one quick-filter menu: a facets key, a label,
// an optional default selection, and multi-select.
type DashboardFilterVar struct {
	Key     string `json:"key"`
	Label   string `json:"label,omitempty"`
	Default string `json:"default,omitempty"`
	Multi   bool   `json:"multi,omitempty"`
}

// DashboardTimeRange is the board's default time range: a named preset
// (rolling at read time) or a custom epoch-ms range.
type DashboardTimeRange struct {
	Preset string `json:"preset,omitempty"` // 24h | 7d | 30d | 90d | all
	From   int64  `json:"from,omitempty"`   // epoch ms (custom)
	To     int64  `json:"to,omitempty"`     // epoch ms (custom)
}

// The dashboard filter layers a widget may opt out of (§4.2). 'pinned'
// is not among them: the pinned filter defines what the board IS.
const (
	IgnoreFilterVars  = "vars"
	IgnoreFilterAdhoc = "adhoc"
	IgnoreFilterTime  = "time"
)

// Widget is one grid cell: a registered type, a title, its position, the
// guided query config, the display preferences (doc v2, §3.4), and an
// optional raw ECharts option override (the advanced lane — merged over
// the generated option client-side; opaque JSON here, bounded in size only).
type Widget struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Title   string          `json:"title,omitempty"`
	GridPos GridPos         `json:"gridPos"`
	Query   WidgetQuery     `json:"query"`
	Display *WidgetDisplay  `json:"display,omitempty"`
	Option  json.RawMessage `json:"option,omitempty"`
}

// WidgetDisplay (doc v2, §3.4): the per-widget display preferences the
// chart builders read — x-axis label mode, run label mode, legend mode.
type WidgetDisplay struct {
	XLabels  string `json:"xLabels,omitempty"`  // auto | horizontal | angled | vertical
	RunLabel string `json:"runLabel,omitempty"` // auto | name | short-name | short-id | sequence | date (+ legacy title | title+date, still valid in saved docs)
	Legend   string `json:"legend,omitempty"`   // auto | show | hide
	// Form is the AUTHOR's default chart form (improve-dashboards design
	// 3): one of the chart-form vocabulary (validChartForms). Which forms
	// a widget offers depends on its family and axis — the CLIENT
	// resolves an unoffered stored form to the family default; the
	// server validates the vocabulary alone, never the family.
	Form string `json:"form,omitempty"`
}

// validChartForms is the chart-form vocabulary shared with the client's
// lib/chartForms.ts (improve-dashboards design 3): bars (the stacked
// forms' default), horizontal bars, lines, stacked area, steps, 100%
// stacked, the donut, the table.
var validChartForms = map[string]bool{
	"bars": true, "horizontal-bars": true, "lines": true, "area": true,
	"steps": true, "percent": true, "donut": true, "table": true,
}

// GridPos is the cell rectangle on the 24-column grid.
type GridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// Widget query sources: the population a widget aggregates over.
//   - runs:    testRuns (RSQL over the testRun grammar + window)
//   - results: latest results of the selected runs, grouped by a label kind
//   - metric:  the metric-history series surface (metric name required)
const (
	WidgetSourceRuns    = "runs"
	WidgetSourceResults = "results"
	WidgetSourceMetric  = "metric"
)

// WidgetQuery is the guided config every widget type reads (the v2
// builder's semantics: source + filter + group-by + window + the
// dashboard-filter opt-outs).
type WidgetQuery struct {
	Source  string            `json:"source"`
	Filters string            `json:"filters,omitempty"` // RSQL over the testRun grammar
	GroupBy string            `json:"groupBy,omitempty"` // counts-bar key / metric series group key
	Metric  string            `json:"metric,omitempty"`  // metric-line series name; kpi vocabulary for kpi tiles
	Dims    map[string]string `json:"dims,omitempty"`    // metric-line dimension filters
	Window  WidgetWindow      `json:"window,omitempty"`
	// IgnoreDashboardFilters opts this widget out of dashboard filter
	// layers (§4.2): any of vars | adhoc | time. Pinned is not opt-out-able.
	IgnoreDashboardFilters []string `json:"ignoreDashboardFilters,omitempty"`
}

// WidgetWindow bounds the query: start-time range (epoch ms, applied to
// the run start like the list API's start_from/start_to) and a limit
// (runs for trend widgets, buckets for counts-bar, points for
// metric-line).
type WidgetWindow struct {
	From  int64 `json:"from,omitempty"`
	To    int64 `json:"to,omitempty"`
	Limit int   `json:"limit,omitempty"`
}

// --- widget type registry ---------------------------------------------------------

// Widget types (slice 1 — registered, guided config; the chart mapping is
// client-side ECharts, never a server-side chart dependency).
const (
	WidgetVerdictTrend = "verdict-trend" // stacked status counts over runs
	WidgetCountsBar    = "counts-bar"    // group-by any registry key / label kind
	WidgetVerdictPie   = "verdict-pie"   // latest run's status mix
	WidgetMetricLine   = "metric-line"   // the metric query surface
	WidgetQualityStack = "quality-stack" // known/new/flaky per run
	WidgetKpi          = "kpi"           // number tile over the latest run
)

// kpiMetrics is the closed kpi vocabulary (query.metric for kpi tiles).
var kpiMetrics = map[string]bool{
	"pass_rate": true, "new_fails": true, "known_fails": true,
	"flaky": true, "total": true, "passed": true, "failed": true,
}

// widgetSources maps each registered type to the source vocabularies it
// accepts. A type missing from the map is not registered.
var widgetSources = map[string][]string{
	WidgetVerdictTrend: {WidgetSourceRuns},
	WidgetVerdictPie:   {WidgetSourceRuns},
	WidgetQualityStack: {WidgetSourceRuns},
	WidgetKpi:          {WidgetSourceRuns},
	WidgetCountsBar:    {WidgetSourceRuns, WidgetSourceResults},
	WidgetMetricLine:   {WidgetSourceMetric},
}

// WidgetTypes lists the registered widget types (the builder's palette).
func WidgetTypes() []string {
	return []string{WidgetVerdictTrend, WidgetCountsBar, WidgetVerdictPie,
		WidgetMetricLine, WidgetQualityStack, WidgetKpi}
}

// validWidgetSource checks type registration + the type's source vocab.
func validWidgetSource(typ, source string) bool {
	allowed, ok := widgetSources[typ]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == source {
			return true
		}
	}
	return false
}

// --- document validation ----------------------------------------------------------

// ValidateDashboardDoc checks the whole document (shape, registry
// membership, grid sanity, RSQL parseability at save time) and returns
// a normalized copy: trimmed name, default source/metric fills, doc.name
// set from the row name. v1 docs are accepted and MIGRATED to v2 here
// (x*2, w*2, y/h rounded with collision compaction — §3.1), so a v1
// save stores as v2. The stored doc always round-trips valid.
func ValidateDashboardDoc(doc *DashboardDoc, name string) (*DashboardDoc, *ingest.APIError) {
	if doc == nil {
		return nil, badReq("bad-dashboard-doc", "the dashboard needs a doc object {version, name, widgets}")
	}
	if doc.Version != DashboardDocVersion && doc.Version != DashboardDocVersionV1 {
		return nil, badReq("bad-dashboard-doc", "doc.version must be %d or %d (got %d)",
			DashboardDocVersion, DashboardDocVersionV1, doc.Version)
	}
	// v1 saves meet the v1 bounds FIRST (the old error surface), then
	// migrate: the migration's arithmetic lands inside the v2 bounds.
	// migrateDocV1 returns a FRESH doc — the caller's pointer is never
	// mutated (a later validation failure must not corrupt it)
	if doc.Version == DashboardDocVersionV1 {
		for i, w := range doc.Widgets {
			if err := validGridV1(w.GridPos); err != nil {
				return nil, badReq("bad-grid-pos", "widget %d: %v", i, err)
			}
		}
		doc = migrateDocV1(doc)
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > MaxDashboardNameLen {
		return nil, badReq("bad-dashboard-name", "dashboard name must be 1-%d chars", MaxDashboardNameLen)
	}
	if len(doc.Widgets) > MaxDashboardWidgets {
		return nil, badReq("bad-dashboard-doc", "at most %d widgets per dashboard (got %d)",
			MaxDashboardWidgets, len(doc.Widgets))
	}
	out := &DashboardDoc{Version: DashboardDocVersion, Name: name,
		Widgets: make([]Widget, 0, len(doc.Widgets))}
	seen := map[string]bool{}
	for i, w := range doc.Widgets {
		w.ID = strings.TrimSpace(w.ID)
		if w.ID == "" || len(w.ID) > MaxWidgetIDLen || strings.ContainsAny(w.ID, " \x00\r\n\t/\\") {
			return nil, badReq("bad-widget", "widget %d: id must be 1-%d chars without whitespace/slashes", i, MaxWidgetIDLen)
		}
		if seen[w.ID] {
			return nil, badReq("bad-widget", "duplicate widget id %q", w.ID)
		}
		seen[w.ID] = true
		if _, ok := widgetSources[w.Type]; !ok {
			return nil, badReq("bad-widget-type", "widget %s: unknown type %q (registered: %s)",
				w.ID, w.Type, strings.Join(WidgetTypes(), " | "))
		}
		if len(w.Title) > MaxWidgetTitleLen {
			return nil, badReq("bad-widget", "widget %s: title longer than %d chars", w.ID, MaxWidgetTitleLen)
		}
		if err := validGrid(w.GridPos); err != nil {
			return nil, badReq("bad-grid-pos", "widget %s: %v", w.ID, err)
		}
		if err := validWidgetDisplay(w.Display); err != nil {
			return nil, badReq("bad-widget-display", "widget %s: %v", w.ID, err)
		}
		if err := validateIgnoreFilters(w.ID, w.Query.IgnoreDashboardFilters); err != nil {
			return nil, err
		}
		if len(w.Option) > MaxWidgetOptionBytes {
			return nil, badReq("bad-widget-option", "widget %s: option exceeds %d bytes", w.ID, MaxWidgetOptionBytes)
		}
		// Function-safety at save (run-6, defense in depth): the raw option
		// is author-controlled and renders for every viewer of the shared
		// dashboard — it carries the SAME JSON-safe subset metric prefs are
		// held to (the render path re-runs the pass client-side; this row
		// gate keeps hostile strings out of storage at all).
		if len(w.Option) > 0 {
			if err := mh.ValidateOptionJSON(w.Option); err != nil {
				return nil, badReq("bad-widget-option", "widget %s: %v", w.ID, err)
			}
		}
		w.Query = normalizeWidgetQuery(w.Type, w.Query)
		if err := validateWidgetQuery(w.ID, w.Type, w.Query); err != nil {
			return nil, err
		}
		out.Widgets = append(out.Widgets, w)
	}
	if aerr := validateDashboardFilters(doc.Filters); aerr != nil {
		return nil, aerr
	}
	out.Filters = doc.Filters
	out.Refresh = doc.Refresh
	// the board's own default grouping (improve-dashboards design 1):
	// validated as a widget's groupBy, normalized, carried on the doc
	groupBy, aerr := validateDashboardGroupBy(doc.GroupBy)
	if aerr != nil {
		return nil, aerr
	}
	out.GroupBy = groupBy
	if doc.Refresh < 0 || (doc.Refresh > 0 && doc.Refresh < 30) || doc.Refresh > 86400 {
		return nil, badReq("bad-dashboard-refresh", "refresh must be 0 (off) or 30-86400 seconds")
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, badReq("bad-dashboard-doc", "doc does not serialize: %v", err)
	}
	if len(raw) > MaxDashboardDocBytes {
		return nil, badReq("bad-dashboard-doc", "doc exceeds %d bytes (got %d)", MaxDashboardDocBytes, len(raw))
	}
	return out, nil
}

// validGrid checks one cell on the 24-column grid (doc v2).
func validGrid(g GridPos) error {
	if g.X < 0 || g.X >= DashboardGridCols {
		return fmt.Errorf("gridPos.x must be 0-%d (got %d)", DashboardGridCols-1, g.X)
	}
	if g.Y < 0 {
		return fmt.Errorf("gridPos.y must be >= 0 (got %d)", g.Y)
	}
	if g.W < 1 || g.W > DashboardGridCols {
		return fmt.Errorf("gridPos.w must be 1-%d (got %d)", DashboardGridCols, g.W)
	}
	if g.H < 1 || g.H > MaxWidgetH {
		return fmt.Errorf("gridPos.h must be 1-%d (got %d)", MaxWidgetH, g.H)
	}
	if g.X+g.W > DashboardGridCols {
		return fmt.Errorf("gridPos extends past the %d-column grid (x %d + w %d)", DashboardGridCols, g.X, g.W)
	}
	return nil
}

// validGridV1 checks one cell against the v1 (12-column) bounds — the
// gate v1 saves meet before migration.
func validGridV1(g GridPos) error {
	if g.X < 0 || g.X > 11 {
		return fmt.Errorf("gridPos.x must be 0-11 (got %d)", g.X)
	}
	if g.W < 1 || g.W > 12 || g.X+g.W > 12 {
		return fmt.Errorf("v1 gridPos must fit the 12-column grid (x %d, w %d)", g.X, g.W)
	}
	if g.Y < 0 || g.H < 1 || g.H > 24 {
		return fmt.Errorf("v1 gridPos.y/h must be >= 0 / 1-24 (got %d/%d)", g.Y, g.H)
	}
	return nil
}

// v1RowScale maps v1 rows onto v2 rows PIXEL-TRUE: (72+12)/(40+12) =
// 84/52. The literal n*72/40 drifts ~6% with depth (the gap compounds
// differently) and breaks the ±1-row bound by y=7; the pixel scale
// keeps every y/h within half a unit of rounding. The client migration
// (lib/dashboardLayout.ts) carries the SAME constant.
//
// GEOMETRY BOUND, precisely stated (review should-fix 5 — the flat
// ±1-row claim is false for stacks of min-height widgets): a widget's
// rendered top stays within ONE v2 row (52px) of its v1 rendering PLUS
// the accumulated height inflation of widgets stacked above it whose
// mapped height exceeds their source height (≤ 26px each from
// rounding; h=1 widgets are the worst case at +20px each — the v2
// h ≥ 2 floor maps 84px of source onto 104px, so a 24-stack of h=1
// widgets drifts ~20px per widget BY CONSTRUCTION). Deep-stack goldens
// pin the bound on both sides (TestDashboardMigrationGeometry + the
// vitest twin in dashboardLayout.spec).
const v1RowScale = 84.0 / 52.0

// migrateDocV1 rewrites a v1 doc onto the v2 grid (§3.1) and returns
// a FRESH doc — the CALLER'S document is never mutated (review
// smaller-fix: ValidateDashboardDoc receives caller-owned pointers, and
// an in-place rewrite could corrupt the caller's copy mid-validation
// on a later failure path). x*2, w*2; y/h scaled PIXEL-TRUE
// ((72+12)/(40+52… see v1RowScale) with h ≥ 2; then collision
// compaction in reading order (each pushed to the lowest non-
// overlapping y). The same arithmetic the client migration runs
// (lib/dashboardLayout.ts).
func migrateDocV1(src *DashboardDoc) *DashboardDoc {
	out := &DashboardDoc{Version: DashboardDocVersion, Name: src.Name,
		Widgets: make([]Widget, len(src.Widgets)), Filters: src.Filters, Refresh: src.Refresh,
		GroupBy: src.GroupBy}
	copy(out.Widgets, src.Widgets)
	doc := out
	type mapped struct {
		id  string
		pos GridPos
	}
	ms := make([]mapped, 0, len(doc.Widgets))
	for _, w := range doc.Widgets {
		p := GridPos{
			X: w.GridPos.X * 2,
			Y: int(math.Round(float64(w.GridPos.Y) * v1RowScale)),
			W: w.GridPos.W * 2,
			H: int(math.Round(float64(w.GridPos.H) * v1RowScale)),
		}
		if p.H < 2 {
			p.H = 2
		}
		ms = append(ms, mapped{id: w.ID, pos: p})
	}
	sort.SliceStable(ms, func(i, j int) bool {
		if ms[i].pos.Y != ms[j].pos.Y {
			return ms[i].pos.Y < ms[j].pos.Y
		}
		return ms[i].pos.X < ms[j].pos.X
	})
	placed := make([]GridPos, 0, len(ms))
	for i := range ms {
		p := ms[i].pos
		floor := p.Y
		for _, q := range placed {
			if q.Y+q.H > floor {
				floor = q.Y + q.H
			}
		}
		floor++
		for p.Y < floor && gridOverlaps(p, placed) {
			p.Y++
		}
		ms[i].pos = p
		placed = append(placed, p)
	}
	byID := make(map[string]GridPos, len(ms))
	for _, m := range ms {
		byID[m.id] = m.pos
	}
	for i := range doc.Widgets {
		if p, ok := byID[doc.Widgets[i].ID]; ok {
			doc.Widgets[i].GridPos = p
		}
	}
	return doc
}

func gridOverlaps(p GridPos, others []GridPos) bool {
	for _, q := range others {
		if p.X < q.X+q.W && q.X < p.X+p.W && p.Y < q.Y+q.H && q.Y < p.Y+p.H {
			return true
		}
	}
	return false
}

// validateDashboardFilters checks the author-declared filter layers
// (§4): the pinned RSQL parses at save (a stored doc never carries an
// unparsable filter), vars are ≤ 6 with well-shaped keys, and the time
// range is a preset or a sane custom range.
func validateDashboardFilters(f *DashboardFilters) *ingest.APIError {
	if f == nil {
		return nil
	}
	f.Pinned = strings.TrimSpace(f.Pinned)
	if len(f.Pinned) > 2048 {
		return badReq("bad-dashboard-filters", "filters.pinned longer than 2048 chars")
	}
	if f.Pinned != "" {
		if _, err := ParseFilter(f.Pinned); err != nil {
			return badReq("bad-dashboard-filters", "filters.pinned does not parse as RSQL: %v", err)
		}
	}
	if len(f.Vars) > MaxDashboardVars {
		return badReq("bad-dashboard-filters", "at most %d quick filters (got %d)", MaxDashboardVars, len(f.Vars))
	}
	seen := map[string]bool{}
	for i, v := range f.Vars {
		v.Key = strings.TrimSpace(v.Key)
		if v.Key == "" || len(v.Key) > MaxWidgetGroupByLen {
			return badReq("bad-dashboard-filters", "vars[%d].key must be 1-%d chars", i, MaxWidgetGroupByLen)
		}
		if strings.HasPrefix(v.Key, "_") || strings.ContainsAny(v.Key, " \x00\r\n\t") {
			return badReq("bad-dashboard-filters", "vars[%d].key %q is not a chartable key (internal or malformed)", i, v.Key)
		}
		if seen[v.Key] {
			return badReq("bad-dashboard-filters", "duplicate quick-filter key %q", v.Key)
		}
		seen[v.Key] = true
		if len(v.Label) > MaxWidgetTitleLen || len(v.Default) > 256 {
			return badReq("bad-dashboard-filters", "vars[%d] label/default too long", i)
		}
		f.Vars[i] = v
	}
	if f.Time != nil {
		switch f.Time.Preset {
		case "", "24h", "7d", "30d", "90d", "all":
		default:
			return badReq("bad-dashboard-filters", "filters.time.preset must be 24h|7d|30d|90d|all")
		}
		if f.Time.From < 0 || f.Time.To < 0 {
			return badReq("bad-dashboard-filters", "filters.time from/to must be epoch ms >= 0")
		}
		if f.Time.From > 0 && f.Time.To > 0 && f.Time.From > f.Time.To {
			return badReq("bad-dashboard-filters", "filters.time from is after to")
		}
	}
	return nil
}

// validWidgetDisplay checks the display enums (doc v2, §3.4); empty = unset.
func validWidgetDisplay(d *WidgetDisplay) error {
	if d == nil {
		return nil
	}
	switch d.XLabels {
	case "", "auto", "horizontal", "angled", "vertical":
	default:
		return fmt.Errorf("display.xLabels must be auto|horizontal|angled|vertical (got %q)", d.XLabels)
	}
	switch d.RunLabel {
	case "", "auto", "name", "short-name", "short-id", "sequence", "date", "title", "title+date":
	default:
		return fmt.Errorf("display.runLabel must be auto|name|short-name|short-id|sequence|date (legacy title|title+date also valid) (got %q)", d.RunLabel)
	}
	switch d.Legend {
	case "", "auto", "show", "hide":
	default:
		return fmt.Errorf("display.legend must be auto|show|hide (got %q)", d.Legend)
	}
	if d.Form != "" && !validChartForms[d.Form] {
		return fmt.Errorf("display.form must be one of bars|horizontal-bars|lines|area|steps|percent|donut|table (got %q)", d.Form)
	}
	return nil
}

// maxDashboardGroupLevels is the server's own grouping law
// (runGroupsCore refuses a fourth key).
const maxDashboardGroupLevels = 3

// validateDashboardGroupBy checks the document's default grouping with
// a WIDGET's groupBy rules (at most MaxWidgetGroupByLen chars, no
// leading underscore) plus the level law: at most three non-empty
// comma-joined levels. It returns the normalized grammar (each level
// trimmed, joined by one comma).
func validateDashboardGroupBy(groupBy string) (string, *ingest.APIError) {
	g := strings.TrimSpace(groupBy)
	if g == "" {
		return "", nil
	}
	if len(g) > MaxWidgetGroupByLen {
		return "", badReq("bad-dashboard-group-by", "groupBy longer than %d chars", MaxWidgetGroupByLen)
	}
	raw := strings.Split(g, ",")
	if len(raw) > maxDashboardGroupLevels {
		return "", badReq("bad-dashboard-group-by", "at most %d groupBy levels (got %d)", maxDashboardGroupLevels, len(raw))
	}
	levels := make([]string, 0, len(raw))
	for _, level := range raw {
		level = strings.TrimSpace(level)
		if level == "" {
			return "", badReq("bad-dashboard-group-by", "groupBy levels must not be empty")
		}
		if strings.HasPrefix(level, "_") {
			return "", badReq("bad-dashboard-group-by", "internal groupBy keys are hidden")
		}
		levels = append(levels, level)
	}
	return strings.Join(levels, ","), nil
}

// validateIgnoreFilters: the opt-out set is a subset of the three
// layers, no duplicates ('pinned' is not opt-out-able by design).
func validateIgnoreFilters(id string, layers []string) *ingest.APIError {
	if len(layers) == 0 {
		return nil
	}
	seen := map[string]bool{}
	for _, l := range layers {
		if l != IgnoreFilterVars && l != IgnoreFilterAdhoc && l != IgnoreFilterTime {
			return badReq("bad-widget-query", "widget %s: ignoreDashboardFilters entries must be vars|adhoc|time (got %q)", id, l)
		}
		if seen[l] {
			return badReq("bad-widget-query", "widget %s: duplicate ignoreDashboardFilters entry %q", id, l)
		}
		seen[l] = true
	}
	return nil
}

// normalizeWidgetQuery fills the defaults the guided config tolerates
// (omitted source = the type's natural one; kpi defaults to pass_rate)
// and trims the free-text fields — the stored doc always carries the
// normalized shape.
func normalizeWidgetQuery(typ string, q WidgetQuery) WidgetQuery {
	q.Filters = strings.TrimSpace(q.Filters)
	q.GroupBy = strings.TrimSpace(q.GroupBy)
	q.Metric = strings.TrimSpace(q.Metric)
	if q.Source == "" {
		q.Source = defaultSourceFor(typ)
	}
	if typ == WidgetKpi && q.Metric == "" {
		q.Metric = "pass_rate"
	}
	return q
}

// validateWidgetQuery checks one widget's guided config against its type:
// source vocabulary, RSQL parseability (at save — a stored doc never
// carries an unparsable filter), group-by presence where it is the
// chart's essence, the kpi vocabulary, and the window shape.
func validateWidgetQuery(id, typ string, q WidgetQuery) *ingest.APIError {
	if !validWidgetSource(typ, q.Source) {
		return badReq("bad-widget-query", "widget %s (%s): source must be one of %s",
			id, typ, strings.Join(widgetSources[typ], " | "))
	}
	if len(q.Filters) > 2048 {
		return badReq("bad-widget-query", "widget %s: filters longer than 2048 chars", id)
	}
	switch q.Source {
	case WidgetSourceMetric:
		if q.Filters != "" {
			return badReq("bad-widget-query", "widget %s: metric sources filter by dims, not RSQL", id)
		}
		if typ == WidgetMetricLine && (q.Metric == "" || len(q.Metric) > MaxWidgetMetricLen) {
			return badReq("bad-widget-query", "widget %s: metric-line needs a metric name (1-%d chars)", id, MaxWidgetMetricLen)
		}
	case WidgetSourceRuns, WidgetSourceResults:
		if _, err := ParseFilter(q.Filters); err != nil {
			return badReq("bad-widget-filter", "widget %s: filters do not parse as RSQL: %v", id, err)
		}
	}
	if len(q.GroupBy) > MaxWidgetGroupByLen {
		return badReq("bad-widget-query", "widget %s: groupBy longer than %d chars", id, MaxWidgetGroupByLen)
	}
	if strings.HasPrefix(q.GroupBy, "_") {
		return badReq("bad-widget-query", "widget %s: internal groupBy keys are hidden", id)
	}
	if typ == WidgetCountsBar && q.GroupBy == "" {
		return badReq("bad-widget-query", "widget %s: counts-bar needs a groupBy key", id)
	}
	if typ == WidgetKpi && !kpiMetrics[q.Metric] {
		return badReq("bad-widget-query", "widget %s: kpi must be one of pass_rate|new_fails|known_fails|flaky|total|passed|failed", id)
	}
	if q.Window.From < 0 || q.Window.To < 0 {
		return badReq("bad-widget-window", "widget %s: window from/to must be epoch ms >= 0", id)
	}
	if q.Window.From > 0 && q.Window.To > 0 && q.Window.From > q.Window.To {
		return badReq("bad-widget-window", "widget %s: window from is after to", id)
	}
	if q.Window.Limit < 0 || q.Window.Limit > 200 {
		return badReq("bad-widget-window", "widget %s: window.limit must be 0-200", id)
	}
	return nil
}

// defaultSourceFor fills an omitted source with the type's natural one.
func defaultSourceFor(typ string) string {
	if typ == WidgetMetricLine {
		return WidgetSourceMetric
	}
	return WidgetSourceRuns
}

// --- the entity + scoping ---------------------------------------------------------

// Dashboard is one stored dashboard row (doc parsed).
type Dashboard struct {
	ID        string        `json:"id"`
	ProjectID string        `json:"projectId"`
	Name      string        `json:"name"`
	Scope     string        `json:"scope"` // project | personal
	Owner     string        `json:"owner,omitempty"`
	Position  int           `json:"position"`
	Doc       *DashboardDoc `json:"doc"`
	CreatedAt int64         `json:"createdAt"`
	UpdatedAt int64         `json:"updatedAt"`
}

// DashboardViewer is the resolved caller for dashboard reads and writes
// (the saved-filter FilterViewer shape minus the group lane). nil means
// an unrestricted caller (none-mode single admin, hand-built servers).
type DashboardViewer struct {
	Actor string // "user:<id>" | "key:<id>" | "admin" | "anonymous"
	// SharedWrite marks maintainer+ in this project (project-settings:
	// write): may save and edit PROJECT dashboards.
	SharedWrite bool
	// Admin marks the global-admin flag / none-mode.
	Admin bool
}

// sees reports whether the viewer may READ the dashboard: project =
// everyone; personal = the owner (admins see everything).
func (dv *DashboardViewer) sees(d *Dashboard) bool {
	if dv == nil || dv.Admin {
		return true
	}
	if d.Scope == DashboardScopeProject {
		return true
	}
	return d.Owner == dv.Actor
}

// edits reports whether the viewer may MODIFY the dashboard: personal =
// the owner; project = maintainer+ (the saved-filter rule).
func (dv *DashboardViewer) edits(d *Dashboard) bool {
	if dv == nil || dv.Admin {
		return true
	}
	if d.Scope == DashboardScopePersonal {
		return d.Owner == dv.Actor
	}
	return dv.SharedWrite
}

// mayCreate reports whether the viewer may save a dashboard of this
// scope: personal = anyone who reached the write surface; project =
// maintainer+ (a management act).
func (dv *DashboardViewer) mayCreate(scope string) bool {
	if dv == nil || dv.Admin {
		return true
	}
	if scope == DashboardScopePersonal {
		return true
	}
	return dv.SharedWrite
}

const dashboardCols = `id, project_id, scope, owner, name, position, doc, created_at, updated_at`

func scanDashboard(sc interface{ Scan(...any) error }) (*Dashboard, error) {
	var d Dashboard
	var raw string
	if err := sc.Scan(&d.ID, &d.ProjectID, &d.Scope, &d.Owner, &d.Name, &d.Position,
		&raw, &d.CreatedAt, &d.UpdatedAt); err != nil {
		return nil, err
	}
	if d.Scope == "" {
		d.Scope = DashboardScopePersonal
	}
	doc := &DashboardDoc{}
	if err := json.Unmarshal([]byte(raw), doc); err != nil {
		return nil, err
	}
	// v1 docs normalize to v2 AT READ (§3.1): every consumer — the UI,
	// exports, templates — sees the 24×40 grid. The arithmetic is the
	// same migrateDocV1 runs at save. A legacy row that fails even the
	// shallow v1 bounds (hand-built storage) serves as-is: the CLIENT
	// migration clamps it (lib/dashboardLayout.ts migrateDoc).
	if doc.Version == DashboardDocVersionV1 && validDashboardDocShallow(doc) == nil {
		doc = migrateDocV1(doc)
	}
	d.Doc = doc
	return &d, nil
}

// validDashboardDocShallow checks the v1-bounds gates the read-time
// migration needs to be safe (grid bounds only; full validation is the
// save-time job).
func validDashboardDocShallow(doc *DashboardDoc) error {
	for _, w := range doc.Widgets {
		if err := validGridV1(w.GridPos); err != nil {
			return err
		}
	}
	return nil
}

// --- CRUD -------------------------------------------------------------------------

// ListDashboards serves the dashboard menu: the project dashboards
// (everyone) plus the caller's own personal ones, ordered by scope,
// position, name.
func (s *Service) ListDashboards(ctx context.Context, org, project string, dv *DashboardViewer) ([]Dashboard, *ingest.APIError) {
	// A virtual id has no dashboards of its own — the honestly empty
	// list (writes refuse at the middleware; widget data stays keyed by
	// real-project dashboard ids).
	if sc, aerr := s.resolveScope(ctx, org, project); aerr != nil {
		return nil, aerr
	} else if sc.virtual != nil {
		return []Dashboard{}, nil
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	where, args := `project_id = ?`, []any{project}
	if org != "" {
		where += ` AND org_id = ?`
		args = append(args, org)
	}
	if dv != nil && !dv.Admin {
		where += ` AND (scope = 'project' OR (scope = 'personal' AND owner = ?))`
		args = append(args, dv.Actor)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT `+dashboardCols+` FROM dashboards WHERE `+where+
			` ORDER BY CASE scope WHEN 'project' THEN 0 ELSE 1 END, position, name, id`), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []Dashboard{}
	for rows.Next() {
		d, err := scanDashboard(rows)
		if err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// GetDashboard reads one dashboard (scope-gated: a personal dashboard of
// another user is a 404, never a leak).
func (s *Service) GetDashboard(ctx context.Context, org, project, id string, dv *DashboardViewer) (*Dashboard, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT `+dashboardCols+` FROM dashboards WHERE project_id = ? AND id = ? AND org_id = ?`), project, id, org)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		// A failed step is the read's error, never a missing dashboard.
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
		return nil, notFound("dashboard", id)
	}
	d, err := scanDashboard(rows)
	if err != nil {
		return nil, s.internalQ(err)
	}
	if !dv.sees(d) {
		return nil, notFound("dashboard", id)
	}
	return d, nil
}

// CreateDashboard saves a new dashboard. The owner binds to the creating
// actor; project-scope creation is maintainer-gated (the saved-filter
// shared-write rule).
func (s *Service) CreateDashboard(ctx context.Context, org, project string, dv *DashboardViewer,
	name, scope string, position int, doc *DashboardDoc) (*Dashboard, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if scope == "" {
		scope = DashboardScopePersonal
	}
	if !validDashboardScope(scope) {
		return nil, badReq("bad-dashboard-scope", "scope must be project|personal, got %q", scope)
	}
	if !dv.mayCreate(scope) {
		return nil, &ingest.APIError{Status: 403, Code: "dashboard-scope-forbidden",
			Message:  "saving a project dashboard requires the maintainer role in this project",
			Guidance: "personal dashboards are everyone's; a maintainer (project-settings:write) curates project dashboards"}
	}
	owner := ""
	if dv != nil {
		owner = dv.Actor
	}
	norm, aerr := ValidateDashboardDoc(doc, name)
	if aerr != nil {
		return nil, aerr
	}
	now := time.Now().UnixMilli()
	// the dsh_ prefix (the URL grammar — ids.PrefixDashboard): new boards
	// read /dashboards/dsh_… in URLs; legacy unprefixed ids stay valid
	d := &Dashboard{ID: ids.NewWithPrefix(ids.PrefixDashboard), ProjectID: project, Name: norm.Name, Scope: scope,
		Owner: owner, Position: position, Doc: norm, CreatedAt: now, UpdatedAt: now}
	raw, err := json.Marshal(norm)
	if err != nil {
		return nil, s.internalQ(err)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO dashboards (id, org_id, project_id, scope, owner, name, position, doc, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		d.ID, org, d.ProjectID, d.Scope, d.Owner, d.Name, d.Position, string(raw), d.CreatedAt, d.UpdatedAt); err != nil {
		return nil, s.internalQ(err)
	}
	if err := s.emitDashEvent(ctx, tx, EventDashboardCreated, project, owner, d); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return d, nil
}

// UpdateDashboard replaces a dashboard (name, position, doc; scope moves
// are maintainer-gated like the saved-filter re-scope rule). Personal
// dashboards stay owner-editable; project dashboards maintainer-editable.
func (s *Service) UpdateDashboard(ctx context.Context, org, project, id string, dv *DashboardViewer,
	name, scope *string, position *int, doc *DashboardDoc) (*Dashboard, *ingest.APIError) {
	cur, aerr := s.GetDashboard(ctx, org, project, id, dv)
	if aerr != nil {
		return nil, aerr
	}
	nextScope := cur.Scope
	if scope != nil && *scope != "" {
		if !validDashboardScope(*scope) {
			return nil, badReq("bad-dashboard-scope", "scope must be project|personal, got %q", *scope)
		}
		nextScope = *scope
	}
	if nextScope != cur.Scope && dv != nil && !dv.Admin && !dv.SharedWrite {
		return nil, &ingest.APIError{Status: 403, Code: "dashboard-scope-forbidden",
			Message:  "re-scoping a dashboard requires the maintainer role in this project",
			Guidance: "the scope boundary decides who sees the dashboard — only maintainers move it"}
	}
	// Demote (project -> personal) keeps the original owner — a mere
	// maintainer demoting someone else's creation could orphan it (the
	// creator holding only viewer afterwards could neither read nor fix
	// the row). Demoting is owner-maintainer or admin only.
	if nextScope != cur.Scope && nextScope == DashboardScopePersonal && cur.Scope == DashboardScopeProject &&
		dv != nil && !dv.Admin && dv.Actor != cur.Owner {
		return nil, &ingest.APIError{Status: 403, Code: "dashboard-scope-forbidden",
			Message:  "demoting a project dashboard to personal requires its owner",
			Guidance: "the row keeps its original owner — only the owner (or an admin) may demote it"}
	}
	if !dv.edits(&Dashboard{Scope: cur.Scope, Owner: cur.Owner}) {
		return nil, &ingest.APIError{Status: 403, Code: "dashboard-forbidden",
			Message: "only the owner edits a personal dashboard; project dashboards are maintainer-curated"}
	}
	nextName := cur.Name
	if name != nil {
		nextName = *name
	}
	nextPos := cur.Position
	if position != nil {
		nextPos = *position
	}
	nextDoc := cur.Doc
	if doc != nil {
		nextDoc = doc
	}
	norm, aerr := ValidateDashboardDoc(nextDoc, nextName)
	if aerr != nil {
		return nil, aerr
	}
	cur.Name, cur.Scope, cur.Position, cur.Doc = norm.Name, nextScope, nextPos, norm
	// A personal dashboard re-scoped by its owner-editor stays owned; a
	// maintainer promoting to project keeps provenance in owner as-is.
	if cur.Scope == DashboardScopePersonal && dv != nil && cur.Owner == "" {
		cur.Owner = dv.Actor
	}
	cur.UpdatedAt = time.Now().UnixMilli()
	raw, err := json.Marshal(cur.Doc)
	if err != nil {
		return nil, s.internalQ(err)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		UPDATE dashboards SET scope = ?, name = ?, position = ?, doc = ?, owner = ?, updated_at = ?
		WHERE project_id = ? AND id = ? AND org_id = ?`),
		cur.Scope, cur.Name, cur.Position, string(raw), cur.Owner, cur.UpdatedAt, project, id, org); err != nil {
		return nil, s.internalQ(err)
	}
	actor := ""
	if dv != nil {
		actor = dv.Actor
	}
	if err := s.emitDashEvent(ctx, tx, EventDashboardUpdated, project, actor, cur); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return cur, nil
}

// DeleteDashboard removes one dashboard (owner / maintainer, per scope).
func (s *Service) DeleteDashboard(ctx context.Context, org, project, id string, dv *DashboardViewer) *ingest.APIError {
	cur, aerr := s.GetDashboard(ctx, org, project, id, dv)
	if aerr != nil {
		return aerr
	}
	if !dv.edits(cur) {
		return &ingest.APIError{Status: 403, Code: "dashboard-forbidden",
			Message: "only the owner deletes a personal dashboard; project dashboards are maintainer-curated"}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM dashboards WHERE project_id = ? AND id = ? AND org_id = ?`), project, id, org); err != nil {
		return s.internalQ(err)
	}
	actor := ""
	if dv != nil {
		actor = dv.Actor
	}
	if err := s.emitDashEvent(ctx, tx, EventDashboardDeleted, project, actor, cur); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// emitDashEvent writes one outbox row inside the caller's transaction
// (in-tx monotonic ids — the triage discipline; broadcast on the project
// topic needs zero extra wiring).
func (s *Service) emitDashEvent(ctx context.Context, tx *sql.Tx, typ, projectID, actor string, d *Dashboard) error {
	if actor == "" {
		actor = "system"
	}
	payload, err := json.Marshal(map[string]any{
		"id": d.ID, "name": d.Name, "scope": d.Scope, "widgets": len(d.Doc.Widgets),
	})
	if err != nil {
		return err
	}
	seq := ids.NewEventSequencer()
	_, err = tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, '', ?, ?, ?)`),
		seq.Next(), projectID, typ, projectID, actor, string(payload), time.Now().UnixMilli())
	return err
}

// --- default templates -------------------------------------------------------------

// DashboardTemplate is one shipped default: a read-only doc served from a
// code constant ("save as" at UI time creates a personal copy).
type DashboardTemplate struct {
	Key         string       `json:"key"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Doc         DashboardDoc `json:"doc"`
}

// dashboardTemplates are the shipped defaults (served verbatim, never
// stored — the registry of one-click starting points).
var dashboardTemplates = []DashboardTemplate{
	{
		Key:         "last-test-runs",
		Name:        "Last test runs",
		Description: "The latest run at a glance: KPI tiles over the newest run plus the stacked verdict trend.",
		Doc: DashboardDoc{Version: DashboardDocVersion, Name: "Last test runs", Widgets: []Widget{
			{ID: "w1", Type: WidgetKpi, Title: "Pass rate", GridPos: GridPos{X: 0, Y: 0, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "pass_rate"}},
			{ID: "w2", Type: WidgetKpi, Title: "New fails", GridPos: GridPos{X: 6, Y: 0, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "new_fails"}},
			{ID: "w3", Type: WidgetKpi, Title: "Flaky cases", GridPos: GridPos{X: 12, Y: 0, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "flaky"}},
			{ID: "w4", Type: WidgetKpi, Title: "Results", GridPos: GridPos{X: 18, Y: 0, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "total"}},
			{ID: "w5", Type: WidgetVerdictTrend, Title: "Verdicts over the last runs", GridPos: GridPos{X: 0, Y: 4, W: 24, H: 7},
				Query: WidgetQuery{Source: WidgetSourceRuns, Window: WidgetWindow{Limit: 30}}},
		}},
	},
	{
		Key:         "trends",
		Name:        "Trends",
		Description: "Run history: the stacked verdict trend and the known/new/flaky quality stack.",
		Doc: DashboardDoc{Version: DashboardDocVersion, Name: "Trends", Widgets: []Widget{
			{ID: "w1", Type: WidgetVerdictTrend, Title: "Verdict trend", GridPos: GridPos{X: 0, Y: 0, W: 24, H: 9},
				Query: WidgetQuery{Source: WidgetSourceRuns, Window: WidgetWindow{Limit: 60}}},
			{ID: "w2", Type: WidgetQualityStack, Title: "Known / new / flaky per run", GridPos: GridPos{X: 0, Y: 9, W: 24, H: 9},
				Query: WidgetQuery{Source: WidgetSourceRuns, Window: WidgetWindow{Limit: 60}}},
		}},
	},
	{
		Key:         "quality",
		Name:        "Quality",
		Description: "Defect-aware quality: the quality stack, severity mix and per-verdict run counts.",
		Doc: DashboardDoc{Version: DashboardDocVersion, Name: "Quality", Widgets: []Widget{
			{ID: "w1", Type: WidgetQualityStack, Title: "Known / new / flaky per run", GridPos: GridPos{X: 0, Y: 0, W: 14, H: 9},
				Query: WidgetQuery{Source: WidgetSourceRuns, Window: WidgetWindow{Limit: 30}}},
			{ID: "w2", Type: WidgetCountsBar, Title: "Results by severity", GridPos: GridPos{X: 14, Y: 0, W: 10, H: 9},
				Query: WidgetQuery{Source: WidgetSourceResults, GroupBy: "severity"}},
			{ID: "w3", Type: WidgetKpi, Title: "New fails", GridPos: GridPos{X: 0, Y: 9, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "new_fails"}},
			{ID: "w4", Type: WidgetKpi, Title: "Known fails", GridPos: GridPos{X: 6, Y: 9, W: 6, H: 4},
				Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "known_fails"}},
			{ID: "w5", Type: WidgetCountsBar, Title: "testRuns by verdict", GridPos: GridPos{X: 12, Y: 9, W: 12, H: 7},
				Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "verdict", Window: WidgetWindow{Limit: 20}}},
		}},
	},
}

// DashboardTemplates serves the shipped defaults (read-only copies; the
// docs are validated by test to always round-trip).
func DashboardTemplates() []DashboardTemplate {
	out := make([]DashboardTemplate, len(dashboardTemplates))
	for i, t := range dashboardTemplates {
		deep, err := json.Marshal(t.Doc)
		if err != nil {
			continue // unreachable: the constants are marshal-stable
		}
		doc := DashboardDoc{}
		_ = json.Unmarshal(deep, &doc)
		out[i] = t
		out[i].Doc = doc
	}
	return out
}

// --- the widget-data aggregate family ----------------------------------------------

// WidgetDataQuery is one entry of the batched widget-data request: the
// widget's ref (the response aligns on it), its type and guided query.
type WidgetDataQuery struct {
	Ref   string      `json:"ref"`
	Type  string      `json:"type"`
	Query WidgetQuery `json:"query"`
}

// WidgetDataResult is one query's outcome: Data on success, Error (a
// 400-class code + message) when THIS query is bad. A visibility
// failure never lands here — it fails the whole request (fail closed).
type WidgetDataResult struct {
	Ref   string `json:"ref"`
	Type  string `json:"type"`
	Data  any    `json:"data,omitempty"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// TrendPoint is one run of a verdict-trend / quality-stack series.
type TrendPoint struct {
	TestRunID string `json:"testrunId"`
	Title     string `json:"title,omitempty"`
	// ExternalRef is the run's reference — the LIST ROW's own grammar
	// reads it first (external ref, else title, else the RUN- short id);
	// the chart table's run cell and the run-link strip read it the same
	// way (improve-dashboards, opus's G3)
	ExternalRef string       `json:"externalRef,omitempty"`
	CreatedAt   int64        `json:"createdAt"`
	Counts      model.Counts `json:"counts"`
}

// QualityPoint is one run's defect-aware quality mix.
type QualityPoint struct {
	TestRunID   string `json:"testrunId"`
	Title       string `json:"title,omitempty"`
	ExternalRef string `json:"externalRef,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	KnownFails  int64  `json:"knownFails"`
	NewFails    int64  `json:"newFails"`
	Flaky       int64  `json:"flaky"`
}

// LatestRun is the verdict-pie population (one run's status mix).
type LatestRun struct {
	TestRunID   string       `json:"testrunId"`
	Title       string       `json:"title,omitempty"`
	ExternalRef string       `json:"externalRef,omitempty"`
	CreatedAt   int64        `json:"createdAt"`
	Counts      model.Counts `json:"counts"`
}

// KpiValue is one number tile over the latest run.
type KpiValue struct {
	Kpi       string  `json:"kpi"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"` // ratio | count
	TestRunID string  `json:"testrunId"`
	CreatedAt int64   `json:"createdAt"`
}

// CountBucket is one counts-bar bucket: the group key with its testRun
// count (runs source) or result count (results source) and the summed
// status mix.
type CountBucket struct {
	Key      string       `json:"key"`
	TestRuns int64        `json:"testRuns,omitempty"`
	Results  int64        `json:"results,omitempty"`
	Counts   model.Counts `json:"counts"`
	// Parts carries one value per group_by level under two or more
	// levels (improve-dashboards design 1): the level-1 band first, the
	// deeper levels after. `Key` stays the " · "-joined whole. Absent
	// under one level (the key IS the level).
	Parts []string `json:"parts,omitempty"`
}

// CountsBarData is the counts-bar answer.
type CountsBarData struct {
	Source  string        `json:"source"`
	GroupBy string        `json:"groupBy"`
	Buckets []CountBucket `json:"buckets"`
}

// WidgetData serves the batched aggregate family: every widget type's
// data through ONE surface, each query composed with the caller's
// standing-filter boundary (fail closed on resolution errors — the whole
// request refuses, never a silently unbounded widget).
func (s *Service) WidgetData(ctx context.Context, org, project string, queries []WidgetDataQuery) ([]WidgetDataResult, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if len(queries) == 0 {
		return nil, badReq("bad-widget-data", "the batch needs at least one query")
	}
	if len(queries) > MaxWidgetDataBatch {
		return nil, badReq("bad-widget-data", "at most %d queries per batch (got %d)", MaxWidgetDataBatch, len(queries))
	}
	out := make([]WidgetDataResult, 0, len(queries))
	itemErr := func(q WidgetDataQuery, code, format string, a ...any) {
		out = append(out, WidgetDataResult{Ref: q.Ref, Type: q.Type, Error: &struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}{Code: code, Message: fmt.Sprintf(format, a...)}})
	}
	for _, q := range queries {
		if _, ok := widgetSources[q.Type]; !ok {
			itemErr(q, "bad-widget-type", "unknown widget type %q (registered: %s)", q.Type, strings.Join(WidgetTypes(), " | "))
			continue
		}
		q.Query = normalizeWidgetQuery(q.Type, q.Query)
		// Every query re-validates at DATA time too: a hand-written batch
		// (no save-time validation behind it) meets the same rules.
		if aerr := validateWidgetQuery(refOr(q), q.Type, q.Query); aerr != nil {
			out = append(out, WidgetDataResult{Ref: q.Ref, Type: q.Type, Error: &struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{Code: "bad-widget-query", Message: aerr.Message}})
			continue
		}
		var data any
		var err *ingest.APIError
		switch q.Type {
		case WidgetVerdictTrend:
			data, err = s.widgetTrend(ctx, org, project, q.Query, false)
		case WidgetQualityStack:
			data, err = s.widgetTrend(ctx, org, project, q.Query, true)
		case WidgetVerdictPie:
			data, err = s.widgetLatestRun(ctx, org, project, q.Query)
		case WidgetKpi:
			data, err = s.widgetKpi(ctx, org, project, q.Query)
		case WidgetCountsBar:
			data, err = s.widgetCountsBar(ctx, org, project, q.Query)
		case WidgetMetricLine:
			data, err = s.widgetMetricLine(ctx, org, project, q.Query)
		}
		if err != nil {
			if err.Status >= 500 {
				return nil, err // visibility + store failures fail the batch closed
			}
			out = append(out, WidgetDataResult{Ref: q.Ref, Type: q.Type, Error: &struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}{Code: err.Code, Message: err.Message}})
			continue
		}
		out = append(out, WidgetDataResult{Ref: q.Ref, Type: q.Type, Data: data})
	}
	return out, nil
}

func refOr(q WidgetDataQuery) string {
	if q.Ref != "" {
		return q.Ref
	}
	return "widget"
}

// widgetWhere composes the widget's RSQL + window with the caller's
// standing-filter boundary (the D5 seam, the same composition point the
// lists use) and compiles the testruns WHERE.
func (s *Service) widgetWhere(ctx context.Context, org, project string, q WidgetQuery) (string, []any, *ingest.APIError) {
	o := ListOpts{Filter: q.Filters}
	if q.Window.From > 0 {
		o.StartFrom = strconv.FormatInt(q.Window.From, 10)
	}
	if q.Window.To > 0 {
		o.StartTo = strconv.FormatInt(q.Window.To, 10)
	}
	ast, aerr := s.filterAST(ctx, org, project, o)
	if aerr != nil {
		return "", nil, aerr
	}
	return s.compileTestRunWhere(ctx, org, project, ast, false)
}

// runWindowLimit bounds trend series length (default 30, cap 200).
func runWindowLimit(w WidgetWindow) int {
	if w.Limit <= 0 {
		return 30
	}
	if w.Limit > 200 {
		return 200
	}
	return w.Limit
}

// runGroupBuckets is the WIDGET grouping engine entry (fix-dashboards-
// grouping B1/B2): the composed board dimension answered as buckets —
// one per group value, every counter summed over the group's runs —
// through the same runGroupsCore the runs list speaks (builtin columns,
// run properties, and the label.<kind> labels join all resolve here).
// Ordered by the engine's hierarchical order (groupOrderClause: the no
// value flag, the parent's largest leaf, the value), truncated to limit
// with one slot reserved for the no value band when one is present
// (add-no-value-groups L10): the first limit−1 distinct valued level-1
// values (first appearance = largest leaf) are kept with EVERY leaf they
// hold, the whole no value band follows last.
//
// LEVELS (improve-dashboards design 1): under two or more keys every
// bucket carries `parts` (one value per level; the joined `key` stays)
// and THE LIMIT COUNTS LEVEL-1 BANDS, each carried whole: the groups
// arrive by size, so a band's leaves may sit apart in that order — the
// first `limit−1` distinct valued level-1 values (first appearance =
// largest leaf) are kept with EVERY leaf they hold, and a band beyond
// the limit is cut whole, never partially (a cut band would read as a
// false composition). The count stays bounded: the window's runs, one
// leaf each.
func (s *Service) runGroupBuckets(ctx context.Context, org, project string, q WidgetQuery, limit int) (*CountsBarData, *ingest.APIError) {
	where, args, aerr := s.widgetWhere(ctx, org, project, q)
	if aerr != nil {
		return nil, aerr
	}
	keys := strings.Split(q.GroupBy, ",")
	res, aerr := s.runGroupsCore(ctx, org, project, where, args, keys, 0)
	if aerr != nil {
		return nil, aerr
	}
	data := &CountsBarData{Source: WidgetSourceRuns, GroupBy: q.GroupBy, Buckets: []CountBucket{}}
	leveled := len(keys) >= 2
	// The no value band (add-no-value-groups L10): the engine answers it
	// LAST (D3), so without a reservation the limit cuts it first. One
	// slot is reserved: the valued bands take limit-1 (by today's order),
	// the whole no value band follows.
	hasNoValue := false
	for _, g := range res.Groups {
		if g.Group[strings.TrimSpace(keys[0])] == "" {
			hasNoValue = true
			break
		}
	}
	valuedCap := limit
	if hasNoValue {
		valuedCap = limit - 1
	}
	bands := map[string]bool{} // the valued level-1 values kept, in first-appearance order
	valued := 0                // the flat path's kept valued buckets
	for _, g := range res.Groups {
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, g.Group[strings.TrimSpace(k)])
		}
		noValue := parts[0] == ""
		if !noValue {
			if leveled {
				if !bands[parts[0]] {
					if len(bands) >= valuedCap {
						continue // a band beyond the limit: cut whole
					}
					bands[parts[0]] = true
				}
			} else {
				if valued >= valuedCap {
					continue // the no value bucket still follows
				}
				valued++
			}
		}
		b := CountBucket{
			Key: strings.Join(parts, " · "), TestRuns: g.TestRuns, Results: g.Counters.Total, Counts: g.Counters,
		}
		if leveled {
			b.Parts = parts
		}
		data.Buckets = append(data.Buckets, b)
	}
	return data, nil
}

// widgetTrend serves verdict-trend (stacked status counts per run) and
// quality-stack (known/new/flaky per run): the same bounded run window,
// oldest first. THE BOARD DIMENSION (fix-dashboards-grouping B1): a
// composed groupBy switches the widget to GROUPED mode — one bucket per
// group value, the counters summed over the group's runs — answered in
// the buckets shape the grouped chart builders render (the time axis
// becomes the group axis; kpis and per-run trends never see this path).
func (s *Service) widgetTrend(ctx context.Context, org, project string, q WidgetQuery, quality bool) (any, *ingest.APIError) {
	if g := strings.TrimSpace(q.GroupBy); g != "" {
		return s.runGroupBuckets(ctx, org, project, q, runWindowLimit(q.Window))
	}
	where, args, aerr := s.widgetWhere(ctx, org, project, q)
	if aerr != nil {
		return nil, aerr
	}
	limit := runWindowLimit(q.Window)
	args = append(args, limit)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT l.id, l.title, l.external_ref, l.created_at,
		       l.cnt_passed, l.cnt_failed, l.cnt_broken, l.cnt_skipped, l.cnt_unknown, l.cnt_total,
		       l.cnt_flaky, l.cnt_known_fails, l.cnt_new_fails
		FROM testruns l WHERE `+where+`
		ORDER BY l.created_at DESC, l.id DESC LIMIT ?`), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	revTrend := []TrendPoint{}
	revQuality := []QualityPoint{}
	for rows.Next() {
		var id, title, ref string
		var created int64
		var c model.Counts
		if err := rows.Scan(&id, &title, &ref, &created,
			&c.Passed, &c.Failed, &c.Broken, &c.Skipped, &c.Unknown, &c.Total,
			&c.Flaky, &c.KnownFails, &c.NewFails); err != nil {
			return nil, s.internalQ(err)
		}
		if quality {
			revQuality = append(revQuality, QualityPoint{TestRunID: id, Title: title, ExternalRef: ref,
				CreatedAt: created, KnownFails: c.KnownFails, NewFails: c.NewFails, Flaky: c.Flaky})
		} else {
			revTrend = append(revTrend, TrendPoint{TestRunID: id, Title: title, ExternalRef: ref, CreatedAt: created, Counts: c})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if quality {
		out := make([]QualityPoint, 0, len(revQuality))
		for i := len(revQuality) - 1; i >= 0; i-- {
			out = append(out, revQuality[i])
		}
		return out, nil
	}
	out := make([]TrendPoint, 0, len(revTrend))
	for i := len(revTrend) - 1; i >= 0; i-- {
		out = append(out, revTrend[i])
	}
	return out, nil
}

// widgetLatestRun serves verdict-pie: the newest run inside the composed
// filter + boundary (its status mix is the pie). EMPTY runs never become
// the target (add-review-hygiene task 7): a just-opened or abandoned run
// with zero results would render pass_rate 0% as if everything failed —
// the newest run WITH data is the honest latest. All-empty windows keep
// the empty shape below. THE BOARD DIMENSION (fix-dashboards-grouping
// B1): a composed groupBy switches the pie to GROUPED mode — one bucket
// per group value with its run count — the pie of the same buckets a
// counts-bar would show (run counts per group value, categorical hues).
func (s *Service) widgetLatestRun(ctx context.Context, org, project string, q WidgetQuery) (any, *ingest.APIError) {
	if g := strings.TrimSpace(q.GroupBy); g != "" {
		limit := q.Window.Limit
		if limit <= 0 {
			limit = 20
		}
		if limit > 50 {
			limit = 50
		}
		return s.runGroupBuckets(ctx, org, project, q, limit)
	}
	where, args, aerr := s.widgetWhere(ctx, org, project, q)
	if aerr != nil {
		return nil, aerr
	}
	where += " AND l.cnt_total > 0"
	args = append(args, 1)
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT l.id, l.title, l.external_ref, l.created_at,
		       l.cnt_passed, l.cnt_failed, l.cnt_broken, l.cnt_skipped, l.cnt_unknown, l.cnt_total,
		       l.cnt_flaky, l.cnt_known_fails, l.cnt_new_fails
		FROM testruns l WHERE `+where+`
		ORDER BY l.created_at DESC, l.id DESC LIMIT ?`), args...)
	var lr LatestRun
	err := row.Scan(&lr.TestRunID, &lr.Title, &lr.ExternalRef, &lr.CreatedAt,
		&lr.Counts.Passed, &lr.Counts.Failed, &lr.Counts.Broken, &lr.Counts.Skipped,
		&lr.Counts.Unknown, &lr.Counts.Total, &lr.Counts.Flaky, &lr.Counts.KnownFails, &lr.Counts.NewFails)
	if errors.Is(err, sql.ErrNoRows) {
		return LatestRun{}, nil // no runs in window: empty pie, not an error
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	return lr, nil
}

// widgetKpi serves the kpi tile: one vocabulary metric over the newest
// run inside the composed filter + boundary. A kpi is a SCALAR — it
// never re-buckets (fix-dashboards-grouping B1): a board grouping
// riding the query (a hand-written batch, a future composer bug) is
// dropped here, the tile keeps its per-run answer.
func (s *Service) widgetKpi(ctx context.Context, org, project string, q WidgetQuery) (any, *ingest.APIError) {
	kpi := q.Metric
	if kpi == "" {
		kpi = "pass_rate"
	}
	q.GroupBy = ""
	raw, aerr := s.widgetLatestRun(ctx, org, project, q)
	if aerr != nil {
		return nil, aerr
	}
	lr := raw.(LatestRun)
	if lr.TestRunID == "" {
		return KpiValue{Kpi: kpi, Unit: kpiUnit(kpi)}, nil
	}
	var v float64
	switch kpi {
	case "pass_rate":
		if lr.Counts.Total > 0 {
			v = float64(lr.Counts.Passed) / float64(lr.Counts.Total)
		}
	case "new_fails":
		v = float64(lr.Counts.NewFails)
	case "known_fails":
		v = float64(lr.Counts.KnownFails)
	case "flaky":
		v = float64(lr.Counts.Flaky)
	case "total":
		v = float64(lr.Counts.Total)
	case "passed":
		v = float64(lr.Counts.Passed)
	case "failed":
		v = float64(lr.Counts.Failed)
	}
	return KpiValue{Kpi: kpi, Value: v, Unit: kpiUnit(kpi),
		TestRunID: lr.TestRunID, CreatedAt: lr.CreatedAt}, nil
}

func kpiUnit(kpi string) string {
	if kpi == "pass_rate" {
		return "ratio"
	}
	return "count"
}

// widgetCountsBar serves counts-bar: run counts grouped by a registry
// key (built-in testRun field, run property, or registry label kind
// through the labels join — fix-dashboards-grouping B2), or result
// counts grouped by a label kind (the project's label registry) — both
// over the composed filter + boundary population. The runs path rides
// the ONE shared grouping engine (runGroupsCore): every counter summed
// per bucket, the label.<kind> resolution the runs list speaks.
func (s *Service) widgetCountsBar(ctx context.Context, org, project string, q WidgetQuery) (any, *ingest.APIError) {
	limit := q.Window.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	if q.Source == WidgetSourceResults {
		return s.widgetCountsByLabel(ctx, org, project, q, limit)
	}
	return s.runGroupBuckets(ctx, org, project, q, limit)
}

// widgetCountsByLabel is counts-bar over results: latest results of the
// visible run population, grouped by one label kind from the project's
// registry (the run boundary gates via a testruns subquery over the
// composed WHERE — the results surface never sees an invisible run).
func (s *Service) widgetCountsByLabel(ctx context.Context, org, project string, q WidgetQuery, limit int) (any, *ingest.APIError) {
	kind := strings.TrimSpace(q.GroupBy)
	kinds, aerr := s.ListLabelKinds(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	known, usable := false, false
	for _, k := range kinds {
		if k.Kind != kind {
			continue
		}
		known = true
		usable = !k.Hidden && k.Status != model.LabelKindDraft
		break
	}
	if !known || !usable {
		return nil, badReq("bad-widget-group-by",
			"groupBy %q is not an available label kind in this project (hidden and draft kinds are not chartable)", kind)
	}
	where, args, aerr := s.widgetWhere(ctx, org, project, q)
	if aerr != nil {
		return nil, aerr
	}
	data := &CountsBarData{Source: WidgetSourceResults, GroupBy: kind, Buckets: []CountBucket{}}
	// Storage v2 (add-storage-v2): the group-by-value path resolves the
	// DICTIONARY under (project, kind) FIRST — a UNIQUE-index seek
	// bounded by this project's values — then fans out through the
	// covering pair index to results by rid. The pre-change plan searched
	// ix_labels_name_value on name alone: every same-named label across
	// ALL projects walked (the specimen: a 5-value severity chart
	// visited 78k label rows) — the dashboards seek defect this fixes.
	// lv.value keeps the GROUP BY / ORDER BY keys; r filters stay as-is.
	sqlq := `SELECT lv.value, COUNT(*), COUNT(DISTINCT r.testrun_id),
			SUM(CASE WHEN r.status = 'passed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'failed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'broken' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'skipped' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'unknown' THEN 1 ELSE 0 END),
			COUNT(*)
		FROM label_values lv
		JOIN result_labels rl ON rl.label_id = lv.id
		JOIN test_results r ON r.rid = rl.result_rid
		WHERE lv.project_id = ? AND lv.kind = ?
		  AND r.is_latest = 1 AND r.hidden = 0
		  AND r.testrun_id IN (SELECT l.id FROM testruns l WHERE ` + where + `)
		GROUP BY lv.value ORDER BY 2 DESC, 1 LIMIT ?`
	args = append([]any{project, kind}, args...)
	args = append(args, limit)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sqlq), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var b CountBucket
		var total int64
		if err := rows.Scan(&b.Key, &b.Results, &b.TestRuns, &b.Counts.Passed, &b.Counts.Failed,
			&b.Counts.Broken, &b.Counts.Skipped, &b.Counts.Unknown, &total); err != nil {
			return nil, s.internalQ(err)
		}
		b.Counts.Total = total
		data.Buckets = append(data.Buckets, b)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return data, nil
}

// widgetMetricLine serves metric-line through the metric-history query
// surface (registry, series, grouping): the widget's standing boundary
// rides the metrics service's run gate, resolved through THIS service's
// seam so the batch shares one boundary resolution shape.
func (s *Service) widgetMetricLine(ctx context.Context, org, project string, q WidgetQuery) (any, *ingest.APIError) {
	mq := mh.NewQueryService(s.db)
	mq.StandingFilter = func(ctx context.Context, proj string) (string, []any, error) {
		frag, args, aerr := s.RunBoundary(ctx, org, proj)
		if aerr != nil {
			return "", nil, errors.New(aerr.Message)
		}
		return frag, args, nil
	}
	res, err := mq.Series(ctx, project, mh.SeriesOpts{
		Name:    strings.TrimSpace(q.Metric),
		Dims:    q.Dims,
		GroupBy: strings.TrimSpace(q.GroupBy),
		From:    q.Window.From,
		To:      q.Window.To,
		Limit:   q.Window.Limit,
	})
	if err != nil {
		if errors.Is(err, mh.ErrVisibilityUnavailable) {
			return nil, &ingest.APIError{Status: 500, Code: "visibility-unavailable",
				Message:  "the visibility boundary could not be resolved: " + err.Error(),
				Guidance: "retry; if this persists, an operator must check the auth store"}
		}
		return nil, badReq("bad-metric-query", "%v", err)
	}
	return res, nil
}
