// Query service: endpoint logic for spec 04 (lists, detail, facets,
// suggest, saved filters, CSV export). All SQL is parameterized; property
// access is read-only against the core tables written by ingest.
package query

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Guard-rail constants (spec 04 failure table).
const (
	DefaultLimit      = 50
	MaxLimit          = 1000
	MaxOffset         = 100000
	MaxGroupKeys      = 10000
	DefaultExportCap  = 100000
	DefaultExportTTL  = 15 * time.Minute
	DefaultExportJobs = 2
)

// ListOpts carries the shared list-endpoint query params.
type ListOpts struct {
	Filter    string
	Order     []string
	Limit     int
	Offset    int
	After     string
	GroupBy   string
	Top       int
	Format    string
	StartFrom string
	StartTo   string
	// ShowHidden includes hidden entities (openspec add-deletion-hiding):
	// the maintainer's ?show=hidden view. The SERVER handler sets it after
	// a role check — the service trusts the flag because only that gate
	// ever sets it; internal consumers (metrics, dashboards, snapshots,
	// reports) never do.
	ShowHidden bool
}

// ExportOptions tunes CSV exports; zero values take the defaults
// (100k row cap, 15m job TTL, 2 live jobs). LeaseGrace carries the
// upload-lease warmth window (openspec add-upload-lease): the server
// wires it from the same config.HeartbeatTimeout the finisher and the
// ingest lane use — one inactivity law decides warming everywhere.
type ExportOptions struct {
	Cap     int           // row cap; beyond it exports go async
	TTL     time.Duration // export job lifetime (creation → eviction)
	MaxJobs int           // live (non-evicted) export jobs; beyond → 429
	// LeaseGrace is how long an upload lease stays warm after its last
	// refresh; 0 = ingest.DefaultLeaseGrace. Powers the derived
	// `uploading` flag on the runs rows.
	LeaseGrace time.Duration
}

// Service serves the read API.
type Service struct {
	db        *db.DB
	log       *slog.Logger
	exportCap int
	exportTTL time.Duration
	maxJobs   int
	// leaseGrace is the upload-lease warmth window (ExportOptions.
	// LeaseGrace, defaulted in NewService) — the same inactivity law the
	// finisher applies (openspec add-upload-lease).
	leaseGrace time.Duration

	// treeCache memoizes built classic-grouped tree responses keyed on
	// the run's outbox marker (fable B5-08; tree_cache.go carries the
	// full invalidation audit). nil-safe: a nil cache is a no-op and
	// every request computes, the pre-B5-08 behavior.
	treeCache *treeLRU

	// Standing resolves the row-visibility boundary for one request in
	// one project (add-user-management slice 3, the D5 seam): the server
	// wires the principal-aware resolver; nil = no boundary (hand-built
	// test servers). Reads refuse fail-closed when resolution errors.
	Standing StandingResolver

	// Virtual resolves a project id to its per-principal virtual scope
	// (add-virtual-projects): nil scope = a real project, the seam
	// degrades to today's behavior. Errors fail closed.
	Virtual VirtualResolver

	mu   sync.Mutex
	jobs map[string]*ExportJob

	// Case-comment monotonic ordering state (openspec
	// fix-comments-lifecycle-id-tie): guards lazy nonce init, clock
	// reads, and non-resetting sequence minting; never held across DB I/O.
	commentMu         sync.Mutex
	commentNonce      [6]byte
	commentNonceReady bool
	commentLastMs     int64
	commentSeq        uint32
	commentNow        func() int64 // test hook; nil defaults to nowMsCollab
}

// NewService builds the query service.
func NewService(d *db.DB, eo ExportOptions) *Service {
	if eo.Cap <= 0 {
		eo.Cap = DefaultExportCap
	}
	if eo.TTL <= 0 {
		eo.TTL = DefaultExportTTL
	}
	if eo.MaxJobs <= 0 {
		eo.MaxJobs = DefaultExportJobs
	}
	if eo.LeaseGrace <= 0 {
		eo.LeaseGrace = ingest.DefaultLeaseGrace
	}
	return &Service{db: d, log: slog.Default(), exportCap: eo.Cap,
		exportTTL: eo.TTL, maxJobs: eo.MaxJobs, leaseGrace: eo.LeaseGrace,
		jobs: map[string]*ExportJob{}, treeCache: newTreeLRU(defaultTreeCacheEntries)}
}

func (s *Service) internalQ(err error) *ingest.APIError {
	corr := ids.New()[:12]
	s.log.Error("query internal error", "correlationId", corr, "err", err.Error())
	return &ingest.APIError{Status: 500, Code: "internal",
		Message: "internal error; quote correlation id " + corr + " when reporting this"}
}

func toAPIErr(err error) *ingest.APIError {
	var ae *ingest.APIError
	if errors.As(err, &ae) {
		return ae
	}
	var fe *FilterError
	if errors.As(err, &fe) {
		return apiErrFilter(fe)
	}
	return &ingest.APIError{Status: 500, Code: "internal", Message: err.Error()}
}

func notFound(what, id string) *ingest.APIError {
	return &ingest.APIError{Status: 404, Code: what + "-not-found", Message: "no such " + what + ": " + id}
}

// parseFilterAST parses + validates the filter, injecting start_from/start_to
// sugar (spec 04) as start predicates.
func parseFilterAST(o ListOpts) (node, *ingest.APIError) {
	ast, err := ParseFilter(o.Filter)
	if err != nil {
		return nil, toAPIErr(err)
	}
	var extra []node
	if o.StartFrom != "" {
		extra = append(extra, &cmpNode{field: "start", op: OpGe, values: []string{o.StartFrom}})
	}
	if o.StartTo != "" {
		extra = append(extra, &cmpNode{field: "start", op: OpLe, values: []string{o.StartTo}})
	}
	if len(extra) > 0 {
		if ast != nil {
			extra = append([]node{ast}, extra...)
		}
		ast = &andNode{children: extra}
	}
	return ast, nil
}

// TestRuns --------------------------------------------------------------------

// TestRunItem is one row of the testRuns list.
type TestRunItem struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"projectId"`
	ExternalRef  string       `json:"externalRef,omitempty"`
	Title        string       `json:"title,omitempty"`
	Lifecycle    string       `json:"lifecycle"`
	Verdict      string       `json:"verdict,omitempty"`
	FinishReason string       `json:"finishReason,omitempty"`
	CreatedAt    int64        `json:"createdAt"`
	StartedAt    int64        `json:"startedAt,omitempty"`
	EndedAt      int64        `json:"endedAt,omitempty"`
	FinishedAt   int64        `json:"finishedAt,omitempty"`
	Counters     model.Counts `json:"counters"`
	// KnownFailsResolvedSince is the LIVE badge: fails whose defects
	// closed after the finish snapshot. Computed at read time for finished
	// runs; never stored, never mutating the snapshot
	// (add-run-verdict-known-fails). 0/omitted otherwise.
	KnownFailsResolvedSince int64 `json:"knownFailsResolvedSince,omitempty"`
	ResultSeq               int64 `json:"resultSeq"`
	// Gate is the finish-time quality-gate outcome (add-quality-gates):
	// nil/omitted when the run finished with no policy.
	Gate *ingest.GateResult `json:"gate,omitempty"`
	// Hidden state (openspec add-deletion-hiding): populated on every
	// read; visible rows answer hidden=false and omit the rest.
	Hidden       bool   `json:"hidden"`
	HiddenBy     string `json:"hiddenBy,omitempty"`
	HiddenAt     int64  `json:"hiddenAt,omitempty"`
	HiddenReason string `json:"hiddenReason,omitempty"`
	Purge        bool   `json:"purge,omitempty"`
	// Retention pin (openspec add-pin-to-cli-and-ui, ruling 2.1): the
	// ladder's exemption flag, read-side only (the pin routes write it;
	// the GC's guard consumes it) — populated on EVERY read like the
	// hidden block's own law, so the report's control and tag and the
	// runs list's badge read it off rows they already fetch. Grouped
	// rows carry no field (a group's pinned membership is not a
	// statistic).
	Pinned bool `json:"pinned"`
	// Upload lease (openspec add-upload-lease): uploading is DERIVED —
	// live AND the lease was refreshed within the grace window (the
	// heartbeat timeout) — so the runs list, report header and TUI render
	// the state with zero heuristics; ended?-class guesses stay reserved
	// for genuinely inconsistent rows. LeaseRefreshedAt is the raw stamp
	// (unix ms, omitted when no lease was ever opened).
	Uploading        bool  `json:"uploading,omitempty"`
	LeaseRefreshedAt int64 `json:"leaseRefreshedAt,omitempty"`
}

// TestRunGroup is one group_by bucket.
type TestRunGroup struct {
	Group        map[string]string `json:"group"`
	TestRuns     int64             `json:"testruns"`
	Counters     model.Counts      `json:"counters"`
	SuccessRatio float64           `json:"successRatio"`
}

const testRunCols = `l.id, l.project_id, l.external_ref, l.title, l.lifecycle, l.finish_reason,
	l.verdict, l.created_at, l.started_at, l.ended_at, l.finished_at,
	l.cnt_passed, l.cnt_failed, l.cnt_broken, l.cnt_skipped, l.cnt_unknown,
	l.cnt_total, l.cnt_flaky, l.result_seq, l.cnt_known_fails, l.cnt_new_fails,
	l.gate_outcome, l.gate_json,
	l.hidden, l.hidden_by, l.hidden_at, l.hidden_reason, l.purge, l.pinned,
	l.lease_refreshed_at`

func scanTestRunInto(scanner interface{ Scan(...any) error }, leaseGrace time.Duration, extra []any) (TestRunItem, error) {
	var it TestRunItem
	var ref, reason, verdict sql.NullString
	var started, ended, finished sql.NullInt64
	var gateOutcome, gateJSON string
	var hiddenAt sql.NullInt64
	var leaseAt sql.NullInt64
	targets := []any{&it.ID, &it.ProjectID, &ref, &it.Title, &it.Lifecycle, &reason, &verdict,
		&it.CreatedAt, &started, &ended, &finished,
		&it.Counters.Passed, &it.Counters.Failed, &it.Counters.Broken, &it.Counters.Skipped,
		&it.Counters.Unknown, &it.Counters.Total, &it.Counters.Flaky, &it.ResultSeq,
		&it.Counters.KnownFails, &it.Counters.NewFails, &gateOutcome, &gateJSON,
		&it.Hidden, &it.HiddenBy, &hiddenAt, &it.HiddenReason, &it.Purge, &it.Pinned, &leaseAt}
	targets = append(targets, extra...)
	if err := scanner.Scan(targets...); err != nil {
		return it, err
	}
	it.HiddenAt = hiddenAt.Int64
	it.ExternalRef, it.FinishReason = ref.String, reason.String
	it.StartedAt, it.EndedAt, it.FinishedAt = started.Int64, ended.Int64, finished.Int64
	// Upload lease (openspec add-upload-lease): derived at read time —
	// live AND refreshed within the grace window (the finisher's own
	// inactivity law, one knob). Cold leases answer uploading=false and
	// the finisher owns the honest timeout lapse.
	it.LeaseRefreshedAt = leaseAt.Int64
	it.Uploading = it.Lifecycle == "live" &&
		ingest.LeaseWarm(leaseAt.Int64, time.Now().UnixMilli(), leaseGrace)
	// Presented verdict (failed | unstable | passed | no-results) from the
	// stored coarse verdict + fail counters — same mapping as the RSQL `verdict`
	// expression and model.PresentedVerdict (add-run-verdict-known-fails;
	// no-results from fix-honest-verdicts: an empty finished run never
	// presents passed).
	it.Verdict = model.PresentedVerdict(verdict.String, it.Counters.NewFails, it.Counters.KnownFails, it.Counters.Total)
	if gateOutcome != "" {
		if res := ingest.ParseGateResult(gateJSON); res != nil {
			it.Gate = res
		} else {
			it.Gate = &ingest.GateResult{Outcome: gateOutcome, Rules: []ingest.GateRule{}}
		}
	}
	return it, nil
}

// TestRunListResult carries rows plus the next-page cursor for link building.
type TestRunListResult struct {
	Items     []TestRunItem
	Total     int64
	NextAfter string
	Limit     int
	Offset    int
	Groups    []TestRunGroup // group_by mode (Items empty)
	GroupKeys []string
}

// compileTestRunWhere builds the shared testruns WHERE (the project
// predicate + the explicit filter AST; the standing boundary composes
// per surface — AST-side for real projects, fragment-side for virtual
// scopes where the boundary is per member). Used by the list, groups,
// facets, counts and CSV surfaces.
func (s *Service) compileTestRunWhere(ctx context.Context, org, project string, ast node, showHidden bool) (string, []any, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return "", nil, aerr
	}
	where, args := sc.projectWhere("l", "l")
	// The hidden-entity seam (add-deletion-hiding): hidden runs exit every
	// run-derived surface here — one AND, every list/group/facet/count/
	// CSV/dashboard consumer inherits it. showHidden is the maintainer's
	// ?show=hidden view, set (and role-checked) by the handler.
	where = andHidden(where, showHidden, hiddenRunPred)
	if ast != nil {
		resolve, aerr := s.testRunFieldResolver(ctx, org, project, sc.projectIDs(), ast)
		if aerr != nil {
			return "", nil, aerr
		}
		fsql, fargs, err := compileFilter(ast, resolve)
		if err != nil {
			return "", nil, toAPIErr(err)
		}
		if fsql != "" {
			where += " AND (" + fsql + ")"
			args = append(args, fargs...)
		}
	}
	if sc.virtual != nil {
		frag, vargs, aerr := s.scopeBoundary(ctx, sc)
		if aerr != nil {
			return "", nil, aerr
		}
		if frag != "" {
			where += " AND " + frag
			args = append(args, vargs...)
		}
	}
	return where, args, nil
}

// ListTestRuns serves GET /projects/{p}/testruns (list, group_by, cursor).
func (s *Service) ListTestRuns(ctx context.Context, org, project string, o ListOpts) (*TestRunListResult, *ingest.APIError) {
	if o.Offset > MaxOffset {
		return nil, &ingest.APIError{Status: 400, Code: "offset-too-deep",
			Message:  fmt.Sprintf("offset %d exceeds the %d limit", o.Offset, MaxOffset),
			Guidance: "use the ?after= keyset cursor for deep paging"}
	}
	// Visibility boundary composes onto the explicit query AST here (the
	// D5 seam) — the page, the group_by aggregation and the cardinality
	// guard all derive from this one WHERE. On a VIRTUAL scope the AST
	// carries the explicit filter only: the per-member boundary composes
	// at compileTestRunWhere (filterAST is scope-aware and skips the
	// caller's own — virtual — boundary to avoid double composition).
	ast, aerr := s.filterAST(ctx, org, project, o)
	if aerr != nil {
		return nil, aerr
	}
	where, args, aerr := s.compileTestRunWhere(ctx, org, project, ast, o.ShowHidden)
	if aerr != nil {
		return nil, aerr
	}

	if o.GroupBy != "" {
		return s.testRunGroups(ctx, org, project, where, args, o)
	}

	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM testruns l WHERE "+where), args...).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}

	cols, fingerprint, aerr := parseOrder(o.Order, resolveTestRun, "created", "desc")
	if aerr != nil {
		return nil, aerr
	}
	curVals, aerr := decodeCursor(o.After, fingerprint, len(cols))
	if aerr != nil {
		return nil, aerr
	}
	fullWhere := where
	qargs := append([]any{}, args...)
	if curVals != nil {
		fullWhere += " AND " + tupleWhere(cols, curVals, "l.id", &qargs)
	}

	var exprs []string
	for _, c := range cols[:len(cols)-1] {
		exprs = append(exprs, c.expr)
	}
	items, next, aerr := s.pageTestRuns(ctx, fullWhere, qargs, cols, exprs, fingerprint, o.Limit, o.Offset)
	if aerr != nil {
		return nil, aerr
	}
	// Live badge for finished runs (add-run-verdict-known-fails):
	// bounded per-row reads for the page (≤ limit rows). Per-row
	// best-effort like the detail path — one failed read logs and skips
	// that row's badge; the rest of the page keeps its badges and the
	// rows always serve.
	s.enrichResolvedSince(ctx, org, project, items)
	return &TestRunListResult{Items: items, Total: total, NextAfter: next,
		Limit: o.Limit, Offset: o.Offset}, nil
}

// enrichResolvedSince fills KnownFailsResolvedSince for the page's
// finished runs (live read; the stored snapshot is never touched).
// ONE batched query covers the page (fix-list-performance, fable PG-3:
// the per-row loop was an N+1 — ≤51 badge reads per request, each a
// scan of the run's failing results on Postgres at bar scale); each
// row's badge computes in the row's REAL project and against its own
// finish snapshot (both joined inside the batch — virtual pages span
// member projects). On a batch-level query error the enrich falls
// back to the per-row reads (the additive-badge posture: one bad read
// logs and skips that row's badge; the rows always serve).
func (s *Service) enrichResolvedSince(ctx context.Context, org, project string, items []TestRunItem) {
	ids := make([]string, 0, len(items))
	for i := range items {
		if items[i].FinishedAt > 0 {
			ids = append(ids, items[i].ID)
		}
	}
	batch, err := ingest.ResolvedSinceFailsBatch(ctx, s.db.Read, s.db.Rebind, ids)
	if err != nil {
		s.log.Warn("resolved-since badge batch read failed; falling back to per-row reads",
			"org", org, "project", project, "rows", len(ids), "err", err.Error())
		s.enrichResolvedSincePerRow(ctx, items)
		return
	}
	for i := range items {
		if n := batch[items[i].ID]; n > 0 {
			items[i].KnownFailsResolvedSince = n
		}
	}
}

// enrichResolvedSincePerRow is the pre-batch shape, kept as the error
// fallback: one ResolvedSinceFails call per finished row, best-effort.
func (s *Service) enrichResolvedSincePerRow(ctx context.Context, items []TestRunItem) {
	for i := range items {
		if items[i].FinishedAt <= 0 {
			continue // live run: no snapshot to resolve against
		}
		n, err := ingest.ResolvedSinceFails(ctx, s.db.Read, s.db.Rebind, items[i].ProjectID, items[i].ID, items[i].FinishedAt)
		if err != nil {
			s.log.Warn("resolved-since badge read failed; badge omitted for this row",
				"testrun", items[i].ID, "err", err.Error())
			continue
		}
		if n > 0 {
			items[i].KnownFailsResolvedSince = n
		}
	}
}

// pageTestRuns runs the paged testRuns query (limit+1 lookahead) and encodes
// the keyset cursor from the last returned row.
func (s *Service) pageTestRuns(ctx context.Context, where string, baseArgs []any,
	cols []orderCol, exprs []string, fingerprint string, limit, offset int) ([]TestRunItem, string, *ingest.APIError) {
	query := "SELECT " + testRunCols
	if len(exprs) > 0 {
		query += ", " + strings.Join(exprs, ", ")
	}
	qargs := append([]any{}, baseArgs...)
	query += " FROM testruns l WHERE " + where + " ORDER BY " + orderClause(cols, "l.id") +
		" LIMIT ? OFFSET ?"
	qargs = append(qargs, limit+1, offset)

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(query), qargs...)
	if err != nil {
		return nil, "", s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()

	items := []TestRunItem{}
	var cursorExtras []any
	hasMore := false
	for rows.Next() {
		extra := make([]any, len(exprs))
		ptrs := make([]any, len(exprs))
		for i := range extra {
			ptrs[i] = &extra[i]
		}
		it, err := scanTestRunInto(rows, s.leaseGrace, ptrs)
		if err != nil {
			return nil, "", s.internalQ(err)
		}
		if len(items) == limit {
			hasMore = true
			break
		}
		items = append(items, it)
		cursorExtras = extra
	}
	if err := rows.Err(); err != nil {
		return nil, "", s.internalQ(err)
	}
	if !hasMore || len(items) == 0 {
		return items, "", nil
	}
	last := items[len(items)-1]
	return items, encodeCursor(fingerprint, cursorValsFromRow(cols, cursorExtras, last.ID)), nil
}

// labelGroupKind resolves one group key against the project's label
// registry: a `label.<kind>` key whose kind is a CHARTABLE registry
// kind (non-hidden, non-draft — the GroupByOptions eligibility) groups
// runs through the labels join (each run joins the group of every
// label value its latest results carry). A `label.*` key that is NOT
// a registry kind stays a plain property read — run properties with
// dotted keys are legal and grouped as-is (today's law, byte-for-byte).
func (s *Service) labelGroupKind(ctx context.Context, org, project, key string) (string, bool) {
	kind, isLabel := strings.CutPrefix(key, "label.")
	if !isLabel || kind == "" || strings.Contains(kind, ".") {
		return "", false
	}
	kinds, aerr := s.ListLabelKinds(ctx, org, project)
	if aerr != nil {
		return "", false // registry unavailable: the property path answers
	}
	for _, k := range kinds {
		if k.Kind == kind {
			if k.Hidden || k.Status == model.LabelKindDraft {
				return "", false
			}
			return kind, true
		}
	}
	return "", false
}

// groupableColumnKind: the built-in kinds runGroupsCore may group by
// (an allow-list: the field's expr is its value).
func groupableColumnKind(k fieldKind) bool {
	switch k {
	case kString, kNumber, kDateMs, kBool, kVocab:
		return true
	}
	return false
}

// runGroupsCore is the ONE grouping engine the runs list and the widget
// surfaces share (fix-dashboards-grouping): per-key CTEs (builtin column
// | run property | LABEL join), the 10k-cardinality guard, the aggregate
// SELECT. top > 0 keeps only each group's newest N runs in the counters
// (the list's ?top); the widget path passes 0 (whole groups).
func (s *Service) runGroupsCore(ctx context.Context, org, project, where string, args []any, keys []string, top int) (*TestRunListResult, *ingest.APIError) {
	if len(keys) > 3 {
		return nil, &ingest.APIError{Status: 400, Code: "bad-group-by",
			Message: "at most 3 group_by keys are supported"}
	}
	var ctes []string
	// cteNames carries each CTE's DECLARED name beside its body: a
	// builtin key makes no CTE, so the slice position and the key index
	// diverge past any column level (fix-grouped-cte-join — the join
	// used to read g0, g1 by position and named tables never declared).
	var cteNames []string
	var cteArgs []any
	sels := make([]string, 0, len(keys)+1)
	groupByCols := make([]string, 0, len(keys))
	for i, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			return nil, &ingest.APIError{Status: 400, Code: "bad-group-by", Message: "empty group_by key"}
		}
		// the LABEL dimension (B2): a registry label kind groups runs
		// through the labels join — label values live in the v2 tables,
		// never testrun_properties, so the property read answers empty
		// (the reproduced silent nothing).
		if kind, ok := s.labelGroupKind(ctx, org, project, k); ok {
			ctes = append(ctes, fmt.Sprintf(
				`g%d AS (SELECT DISTINCT r.testrun_id, lv.value
					FROM label_values lv
					JOIN result_labels rl ON rl.label_id = lv.id
					JOIN test_results r ON r.rid = rl.result_rid
					WHERE lv.project_id = ? AND lv.kind = ? AND r.is_latest = 1 AND r.hidden = 0)`, i))
			cteNames = append(cteNames, fmt.Sprintf("g%d", i))
			cteArgs = append(cteArgs, project, kind)
			// the no value group (D2): the LEFT JOIN keeps the run without a
			// value and the COALESCE reads its NULL as the reserved key ''
			// (one group with a stored empty value, never two).
			sels = append(sels, fmt.Sprintf("COALESCE(g%d.value, '') AS gv%d", i, i))
			groupByCols = append(groupByCols, fmt.Sprintf("gv%d", i))
			continue
		}
		def, ok := testRunFields[k]
		builtin := ok && def.kind != kProp && def.kind != kPropNum
		if !builtin {
			propKey := k
			if ok {
				propKey = def.prop
			}
			// a derived key (<parent>.<group>) reads its own rows (D8).
			table := "testrun_properties"
			if s.isDerivedPropKey(ctx, project, propKey) {
				table = "testrun_derived"
			}
			ctes = append(ctes, fmt.Sprintf(
				"g%d AS (SELECT DISTINCT testrun_id, value FROM %s WHERE key = ?)", i, table))
			cteNames = append(cteNames, fmt.Sprintf("g%d", i))
			cteArgs = append(cteArgs, propKey)
			sels = append(sels, fmt.Sprintf("COALESCE(g%d.value, '') AS gv%d", i, i))
			groupByCols = append(groupByCols, fmt.Sprintf("gv%d", i))
		} else {
			// fix-group-by-milestone-500: an ALLOW-LIST of column kinds
			// (the kinds whose expr IS the field's value). The milestone
			// family (kMilestone, kSet, kIsNull) filters but is no column:
			// refused here, before any CTE or query is built; an unknown
			// future kind is refused the same way.
			if !groupableColumnKind(def.kind) {
				return nil, &ingest.APIError{Status: 400, Code: "bad-group-by",
					Message: fmt.Sprintf("cannot group testruns by %q: it filters but is not a groupable column", k),
					Guidance: "group by a column field, a run property key or a label.<kind>; " +
						"filter with milestone==<name> or milestone.isnull==true"}
			}
			sels = append(sels, def.expr+" AS gv"+strconv.Itoa(i))
			groupByCols = append(groupByCols, fmt.Sprintf("gv%d", i))
		}
	}
	// gcols projects the group value next to the testRun columns.
	gsel := strings.Join(sels, ", ")
	base := "SELECT l.*, " + gsel + " FROM testruns l"
	for _, name := range cteNames {
		base += fmt.Sprintf(" LEFT JOIN %s ON %s.testrun_id = l.id", name, name)
	}
	base += " WHERE " + where
	cteSQL := strings.Join(ctes, ", ")
	if cteSQL != "" {
		cteSQL += ", "
	}
	topCTE := fmt.Sprintf("WITH %stop AS (%s)", cteSQL, base)

	// Cardinality guard: distinct group keys over the filtered set.
	guardSQL := topCTE + " SELECT COUNT(*) FROM (SELECT DISTINCT " + strings.Join(groupByCols, ", ") + " FROM top)"
	var distinct int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(guardSQL), append(append([]any{}, cteArgs...), args...)...).Scan(&distinct); err != nil {
		return nil, s.internalQ(err)
	}
	if distinct > MaxGroupKeys {
		return nil, &ingest.APIError{Status: 400, Code: "group-by-cardinality",
			Message:  fmt.Sprintf("group_by has %d distinct keys (limit %d)", distinct, MaxGroupKeys),
			Guidance: "use the facets endpoint for high-cardinality key histograms"}
	}

	mainArgs := append(append([]any{}, cteArgs...), args...)
	rankedFilter := ""
	if top > 0 {
		rankedFilter = " WHERE rn <= ?"
		mainArgs = append(mainArgs, top)
	}
	mainSQL := topCTE + fmt.Sprintf(`,
ranked AS (SELECT top.*, ROW_NUMBER() OVER (PARTITION BY %s ORDER BY created_at DESC, id DESC) AS rn FROM top),
agg AS (SELECT %s, COUNT(*) AS testRuns,
	SUM(cnt_passed) p, SUM(cnt_failed) f, SUM(cnt_broken) b, SUM(cnt_skipped) s,
	SUM(cnt_unknown) u, SUM(cnt_total) t, SUM(cnt_flaky) fl,
	SUM(cnt_known_fails) kf, SUM(cnt_new_fails) nf,
	AVG(CASE WHEN cnt_total > 0 THEN CAST(cnt_passed AS DOUBLE PRECISION) / cnt_total END) sr
	FROM ranked%s GROUP BY %s)
SELECT %s, testRuns, p, f, b, s, u, t, fl, kf, nf, COALESCE(sr, 0) FROM agg ORDER BY %s`,
		strings.Join(groupByCols, ", "), strings.Join(groupByCols, ", "),
		rankedFilter, strings.Join(groupByCols, ", "),
		strings.Join(groupByCols, ", "), groupOrderClause(groupByCols))

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(mainSQL), mainArgs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	res := &TestRunListResult{GroupKeys: keys, Total: distinct}
	for rows.Next() {
		vals := make([]sql.NullString, len(keys))
		var g TestRunGroup
		g.Group = map[string]string{}
		scanVals := make([]any, 0, len(keys)+9)
		for i := range vals {
			scanVals = append(scanVals, &vals[i])
		}
		scanVals = append(scanVals, &g.TestRuns, &g.Counters.Passed, &g.Counters.Failed,
			&g.Counters.Broken, &g.Counters.Skipped, &g.Counters.Unknown, &g.Counters.Total,
			&g.Counters.Flaky, &g.Counters.KnownFails, &g.Counters.NewFails, &g.SuccessRatio)
		if err := rows.Scan(scanVals...); err != nil {
			return nil, s.internalQ(err)
		}
		for i, k := range keys {
			g.Group[strings.TrimSpace(k)] = vals[i].String
		}
		res.Groups = append(res.Groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return res, nil
}

// groupOrderClause is the hierarchical order of the grouping answer (D3):
// per level, the no value flag (the NULL-safe, cast empty test: a
// nullable column such as external_ref carries NULL, which SQLite and
// Postgres sort at opposite ends), then the parent's rank (its largest
// leaf, a window over the ancestors' values; the last level ranks by its
// own count), then the value. A level's flag orders only among the
// siblings of one parent, after the parent's own rank, so a deeper
// level's no value group never reorders its ancestors.
func groupOrderClause(cols []string) string {
	terms := make([]string, 0, len(cols)*3)
	for i, c := range cols {
		terms = append(terms, fmt.Sprintf("CASE WHEN COALESCE(CAST(%s AS TEXT), '') = '' THEN 1 ELSE 0 END", c))
		if i < len(cols)-1 {
			terms = append(terms, fmt.Sprintf("MAX(testRuns) OVER (PARTITION BY %s) DESC", strings.Join(cols[:i+1], ", ")))
		} else {
			terms = append(terms, "testRuns DESC")
		}
		terms = append(terms, c)
	}
	return strings.Join(terms, ", ")
}

// isDerivedPropKey reports whether the project registers key as a
// derived group (a property_keys row with a parent): its values live in
// testrun_derived (D8). A lookup failure answers false (the property
// path, today's behaviour).
func (s *Service) isDerivedPropKey(ctx context.Context, project, key string) bool {
	var n int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM property_keys WHERE project_id = ? AND key = ? AND parent_key <> ''`),
		project, key).Scan(&n)
	return err == nil && n > 0
}

// testRunGroups serves the runs list's group_by (+top N) through the
// shared engine, with the list's own page limit.
func (s *Service) testRunGroups(ctx context.Context, org, project, where string, args []any, o ListOpts) (*TestRunListResult, *ingest.APIError) {
	res, aerr := s.runGroupsCore(ctx, org, project, where, args, strings.Split(o.GroupBy, ","), o.Top)
	if aerr != nil {
		return nil, aerr
	}
	res.Limit = o.Limit
	return res, nil
}

// TestRun detail ----------------------------------------------------------------

// ReportRef surfaces the stored report URL (from executor.json provenance).
type ReportRef struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// RunLink is one rendered link on a testRun (add-link-templates): the
// template's name/label/icon plus the rendered URL. Value (add-project-
// git-link, design §5.1) is the run's own value the URL was built from,
// present on the three repository links alone (a template link carries
// none).
type RunLink struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
	Icon  string `json:"icon,omitempty"`
	URL   string `json:"url"`
	Value string `json:"value,omitempty"`
}

// TestRunMilestone is the run detail's milestone block (add-analytics-
// foundations §4): the assigned entity + the assignment source
// ('manual' = operator, always wins over derivation; 'source' =
// rule-derived, Re-derive may rewrite it). A nil block marshals as an
// EXPLICIT null — the report header's combobox reads null as
// "Unassigned" (an absent key would read as "this server does not
// report assignments", the degraded state).
type TestRunMilestone struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
}

// TestRunDetail is the full single-testRun view.
type TestRunDetail struct {
	TestRunItem
	Properties map[string]string `json:"properties"`
	ReportRef  *ReportRef        `json:"reportRef,omitempty"`
	// Links are the rendered link templates (add-link-templates); empty
	// when none are configured or applicable.
	Links []RunLink `json:"links,omitempty"`
	// Milestone is the assignment block (add-analytics-foundations §4):
	// {id, name, source} when assigned, EXPLICIT null when not (never
	// omitted — an absent key is the server-does-not-report degraded
	// state the combobox must distinguish from unassigned).
	Milestone *TestRunMilestone `json:"milestone"`
}

// TestRunETag returns the latest event_outbox id for the testRun (the ETag /
// ?since= marker for the polling fallback, spec 05).
func (s *Service) TestRunETag(ctx context.Context, testRunID string) (string, error) {
	var etag string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(MAX(id), '') FROM event_outbox WHERE testrun_id = ?`), testRunID).Scan(&etag)
	return etag, err
}

// GetTestRunDetail loads one testRun. Conditional-GET matching (ETag /
// If-None-Match quoting, RFC 7232) is applied by the handler. An
// invisible run answers the same 404 as a missing one — the boundary
// never leaks existence.
// GetTestRunDetail loads one testRun. Conditional-GET matching (ETag /
// ?since=) rides the latest event_outbox id. showHidden=false: a hidden
// run is a missing run (the maintainer view calls with true).
func (s *Service) GetTestRunDetail(ctx context.Context, org, project, testRun string) (*TestRunDetail, string, *ingest.APIError) {
	return s.GetTestRunDetailForView(ctx, org, project, testRun, false)
}

// GetTestRunDetailForView is GetTestRunDetail with the hidden-entity
// seam's maintainer override (openspec add-deletion-hiding): a hidden
// run loads only when showHidden is set — the handler role-checks it
// (maintainer+admin), every internal caller keeps the default.
func (s *Service) GetTestRunDetailForView(ctx context.Context, org, project, testRun string, showHidden bool) (*TestRunDetail, string, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, "", aerr
	}
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return nil, "", aerr
	}
	pwhere, pargs := sc.projectWhere("l", "l")
	// Hidden-entity seam: a hidden run is a missing run at the detail
	// entry point — EXCEPT under the maintainer's show=hidden view (the
	// handler role-checks the flag), where the row must load so the
	// unhide button has something to act on.
	q := "SELECT " + testRunCols + " FROM testruns l WHERE l.id = ? AND " + pwhere +
		map[bool]string{true: "", false: " AND " + hiddenRunPred}[showHidden]
	args := append([]any{testRun}, pargs...)
	if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, "", s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, "", notFound("test run", testRun)
	}
	it, err := scanTestRunInto(rows, s.leaseGrace, nil)
	if err != nil {
		return nil, "", s.internalQ(err)
	}
	if err := rows.Err(); err != nil {
		return nil, "", s.internalQ(err)
	}

	propRows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? ORDER BY key, source`), testRun)
	if err != nil {
		return nil, "", s.internalQ(err)
	}
	defer func() { _ = propRows.Close() }()
	props := map[string]string{}
	for propRows.Next() {
		var k, v string
		if err := propRows.Scan(&k, &v); err != nil {
			return nil, "", s.internalQ(err)
		}
		props[k] = v // last source wins per key
	}
	if err := propRows.Err(); err != nil {
		return nil, "", s.internalQ(err)
	}
	public := map[string]string{}
	for k, v := range props {
		if !strings.HasPrefix(k, "_") {
			public[k] = v
		}
	}
	d := &TestRunDetail{TestRunItem: it, Properties: public}
	// The milestone block (add-analytics-foundations §4): one bounded
	// read of the assignment pair + the entity's current name — the
	// combobox's current value + source badge. Absent assignment reads
	// as the explicit null (the block marshals without omitempty).
	var mstID, mstSrc sql.NullString
	var mstName string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT t.milestone_id, t.milestone_source, COALESCE(m.name, '')
		FROM testruns t LEFT JOIN milestones m ON m.id = t.milestone_id
		WHERE t.id = ?`), testRun).Scan(&mstID, &mstSrc, &mstName); err != nil {
		return nil, "", s.internalQ(err)
	}
	if mstID.Valid {
		d.Milestone = &TestRunMilestone{ID: mstID.String, Name: mstName, Source: mstSrc.String}
	}
	// Live badge (add-run-verdict-known-fails): fails whose defects closed
	// after the finish snapshot. Best-effort — the detail must serve even
	// when the defect-plane read fails. The badge always computes in the
	// run's REAL project (on a virtual scope that is the member the run
	// lives in; d.ProjectID is selected either way). ONE badge SQL shape
	// serves every surface now (fable PG-3 residue, fix-ledger-go): the
	// detail rides the SAME batched read the list enrich uses — a
	// one-element batch — so list and detail answer from one
	// parity-pinned query; the per-run form remains only as the list's
	// error fallback.
	if d.FinishedAt > 0 {
		if batch, err := ingest.ResolvedSinceFailsBatch(ctx, s.db.Read, s.db.Rebind, []string{d.ID}); err == nil {
			if n := batch[d.ID]; n > 0 {
				d.KnownFailsResolvedSince = n
			}
		}
	}
	if url := props["report.url"]; url != "" {
		d.ReportRef = &ReportRef{Name: props["build.name"], URL: url}
	}
	etag, err := s.TestRunETag(ctx, testRun)
	if err != nil {
		return nil, "", s.internalQ(err)
	}
	return d, etag, nil
}

// Results ---------------------------------------------------------------------

// ResultItem is one test result row.
type ResultItem struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	StableKey string `json:"stableKey"`
	Status    string `json:"status"`
	Name      string `json:"name,omitempty"`
	FullName  string `json:"fullName,omitempty"`
	Stage     string `json:"stage,omitempty"`
	Message   string `json:"message,omitempty"`
	Duration  int64  `json:"duration"`
	StartMs   int64  `json:"startMs"`
	StopMs    int64  `json:"stopMs"`
	RetryOf   string `json:"retryOf,omitempty"`
	IsLatest  bool   `json:"isLatest"`
	Flaky     bool   `json:"flaky"`
	FlakyHint bool   `json:"flakyHint"`
	Seq       int64  `json:"seq"`
	Filename  string `json:"filename,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	// Hidden state (openspec add-deletion-hiding).
	Hidden       bool   `json:"hidden"`
	HiddenBy     string `json:"hiddenBy,omitempty"`
	HiddenAt     int64  `json:"hiddenAt,omitempty"`
	HiddenReason string `json:"hiddenReason,omitempty"`
	Purge        bool   `json:"purge,omitempty"`
}

const resultCols = `r.id, r.case_id, r.stable_key, r.status, r.name, r.full_name, r.stage, r.message,
	r.duration_ms, r.start_ms, r.stop_ms, r.retry_of, r.is_latest, r.flaky, r.flaky_hint,
	r.seq, r.filename, r.created_at,
	r.hidden, r.hidden_by, r.hidden_at, r.hidden_reason, r.purge`

func scanResultInto(sc interface{ Scan(...any) error }, extra []any) (ResultItem, error) {
	var it ResultItem
	var hiddenAt sql.NullInt64
	targets := []any{&it.ID, &it.CaseID, &it.StableKey, &it.Status, &it.Name, &it.FullName,
		&it.Stage, &it.Message, &it.Duration, &it.StartMs, &it.StopMs, &it.RetryOf,
		&it.IsLatest, &it.Flaky, &it.FlakyHint, &it.Seq, &it.Filename, &it.CreatedAt,
		&it.Hidden, &it.HiddenBy, &hiddenAt, &it.HiddenReason, &it.Purge}
	targets = append(targets, extra...)
	if err := sc.Scan(targets...); err != nil {
		return it, err
	}
	it.HiddenAt = hiddenAt.Int64
	return it, nil
}

// ListResult is the generic paged list result (cursor + total).
type ListResult[T any] struct {
	Items     []T
	Total     int64
	NextAfter string
	Limit     int
	Offset    int
	// State is the listing's explicit data state when the visible rows
	// alone would mislead (add-storage-analytics-retention A4): "purged"
	// marks an empty listing whose every source row was purged by
	// retention — set by CaseHistory today, rendered on the page
	// envelope (page.state). Empty = the ordinary listing.
	State string
}

// resultsWhere builds the shared results WHERE (testRun existence check
// aside): used by ListResults, ResultsTree and the export count
// (async-job sizing). The visibility boundary ANDs on as its own
// fragment — the surface grammar is results RSQL, the boundary's is
// testRun RSQL, but the joined `l` alias keeps the fragment compilable
// in scope (same security property as the AST composition).
func (s *Service) resultsWhere(ctx context.Context, org, project, testRun string, ast node, showHidden bool) (string, []any, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return "", nil, aerr
	}
	pwhere, pargs := sc.projectWhere("r", "l")
	where := "r.testrun_id = ? AND " + pwhere
	// Hidden-entity seam: hidden results AND results of hidden runs both
	// exit (a hidden run's results are not statistics). showHidden is the
	// maintainer view, role-checked at the handler.
	where = andHidden(where, showHidden, hiddenResultPred)
	args := append([]any{testRun}, pargs...)
	if ast != nil {
		resolve, aerr := s.resultFieldResolver(ctx, org, project, sc.projectIDs(), ast)
		if aerr != nil {
			return "", nil, aerr
		}
		fsql, fargs, cerr := compileFilter(ast, resolve)
		if cerr != nil {
			return "", nil, toAPIErr(cerr)
		}
		if fsql != "" {
			where += " AND (" + fsql + ")"
			args = append(args, fargs...)
		}
	}
	// Real scope: the caller's own boundary. Virtual scope: the per-member
	// composition (projectWhere already carries the member set + the
	// virtual predicate — `l` is JOINed on these surfaces, so the
	// testRun-grammar predicate binds; this fragment carries per-member
	// boundaries).
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return "", nil, aerr
	}
	if frag != "" {
		where += " AND " + frag
		args = append(args, vargs...)
	}
	return where, args, nil
}

// ListResults serves GET /testruns/{l}/results (paged, filter incl. testRun.*).
func (s *Service) ListResults(ctx context.Context, org, project, testRun string, o ListOpts) (*ListResult[ResultItem], *ingest.APIError) {
	if o.Offset > MaxOffset {
		return nil, &ingest.APIError{Status: 400, Code: "offset-too-deep",
			Message:  fmt.Sprintf("offset %d exceeds the %d limit", o.Offset, MaxOffset),
			Guidance: "use the ?after= keyset cursor for deep paging"}
	}
	var one int
	// Run existence + boundary. Real scope: the existence check, then the
	// boundary check (an invisible run is a missing run — the honest 404,
	// never a leaky empty 200). Virtual scope: RunVisible IS the existence
	// check (member set + virtual predicate + per-member boundary in one
	// query).
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if sc.virtual != nil {
		if ok, rerr := s.RunVisible(ctx, sc.org, project, testRun); rerr != nil {
			return nil, rerr
		} else if !ok {
			return nil, notFound("test run", testRun)
		}
	} else {
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM testruns WHERE id = ? AND project_id = ?`+map[bool]string{true: "", false: " AND hidden = 0"}[o.ShowHidden]),
			testRun, project).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("test run", testRun)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		if vis, vaerr := s.visibility(ctx, org, project); vaerr != nil {
			return nil, vaerr
		} else if vis.Active() {
			if ok, rerr := s.RunVisible(ctx, sc.org, project, testRun); rerr != nil {
				return nil, rerr
			} else if !ok {
				return nil, notFound("test run", testRun)
			}
		}
	}
	_ = one

	// The explicit filter keeps the results grammar; the boundary rides
	// resultsWhere's own fragment (its AST is testRun RSQL).
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, aerr
	}
	where, args, aerr := s.resultsWhere(ctx, org, project, testRun, ast, o.ShowHidden)
	if aerr != nil {
		return nil, aerr
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE "+where),
		args...).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}
	cols, fingerprint, aerr := parseOrder(o.Order, resolveResult, "seq", "asc")
	if aerr != nil {
		return nil, aerr
	}
	curVals, aerr := decodeCursor(o.After, fingerprint, len(cols))
	if aerr != nil {
		return nil, aerr
	}
	fullWhere := where
	qargs := append([]any{}, args...)
	if curVals != nil {
		fullWhere += " AND " + tupleWhere(cols, curVals, "r.id", &qargs)
	}
	var exprs []string
	for _, c := range cols[:len(cols)-1] {
		exprs = append(exprs, c.expr)
	}
	query := "SELECT " + resultCols
	if len(exprs) > 0 {
		query += ", " + strings.Join(exprs, ", ")
	}
	query += " FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE " + fullWhere +
		" ORDER BY " + orderClause(cols, "r.id") + " LIMIT ? OFFSET ?"
	qargs = append(qargs, o.Limit+1, o.Offset)

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(query), qargs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	res := &ListResult[ResultItem]{Items: []ResultItem{}, Limit: o.Limit, Offset: o.Offset, Total: total}
	var cursorExtras []any
	hasMore := false
	for rows.Next() {
		extra := make([]any, len(exprs))
		ptrs := make([]any, len(exprs))
		for i := range extra {
			ptrs[i] = &extra[i]
		}
		it, err := scanResultInto(rows, ptrs)
		if err != nil {
			return nil, s.internalQ(err)
		}
		if len(res.Items) == o.Limit {
			hasMore = true
			break
		}
		res.Items = append(res.Items, it)
		cursorExtras = extra
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if hasMore && len(res.Items) > 0 {
		res.NextAfter = encodeCursor(fingerprint, cursorValsFromRow(cols, cursorExtras, res.Items[len(res.Items)-1].ID))
	}
	return res, nil
}

// Cases -----------------------------------------------------------------------

// CaseItem is one stable case with cross-testRun stats.
type CaseItem struct {
	ID                 string `json:"id"`
	StableKey          string `json:"stableKey"`
	KeyKind            string `json:"keyKind"`
	Name               string `json:"name,omitempty"`
	FullName           string `json:"fullName,omitempty"`
	FirstSeenTestRunID string `json:"firstSeenTestRunId,omitempty"`
	FirstSeen          int64  `json:"firstSeen"`
	CurrentStatus      string `json:"currentStatus,omitempty"`
	LastSeen           int64  `json:"lastSeen,omitempty"`
	Runs               int64  `json:"runs"`
	Flaky              bool   `json:"flaky"`
	// FlakyPct (add-ui-complete): the maintained trailing-window flaky share
	// (0..1, case_aggregates.flaky_pct) — the cases view renders it as a
	// percent badge. Bool Flaky stays the API-stable all-time flag.
	FlakyPct float64 `json:"flakyPct,omitempty"`
	Muted    bool    `json:"muted"`
	P50      int64   `json:"durationP50,omitempty"`
	P95      int64   `json:"durationP95,omitempty"`
	// Owner (add-case-collaboration): the case's owner member, enriched
	// per page (minimal seam — one IN-list probe, no per-row subqueries).
	// Empty = no owner (the empty state stays empty; RSQL owner==x later).
	OwnerID   string `json:"ownerId,omitempty"`
	OwnerName string `json:"ownerName,omitempty"`
	// Hidden state (openspec add-deletion-hiding).
	Hidden       bool   `json:"hidden"`
	HiddenBy     string `json:"hiddenBy,omitempty"`
	HiddenAt     int64  `json:"hiddenAt,omitempty"`
	HiddenReason string `json:"hiddenReason,omitempty"`
	Purge        bool   `json:"purge,omitempty"`
	// Stale (openspec add-deletion-hiding, the removed-tests facet): the
	// case has not been SEEN (a visible latest result) within the
	// project's stale_after_days window. A computed facet over the
	// maintained last_seen — never a state change.
	Stale bool `json:"stale,omitempty"`
	// lastSeenAgg feeds the stale facet: the maintained (hidden-aware)
	// last_seen from case_aggregates; unexported, never serialized.
	lastSeenAgg int64
}

const caseCols = `c.id, c.stable_key, c.key_kind, c.name, c.full_name, c.first_seen_testrun_id,
	c.first_seen_at` // + current_status, last_seen, runs, flaky, muted (exprs appended)

func resolveHistoryField(name string) (fieldDef, bool) {
	if name == "created" {
		return fieldDef{expr: "l.created_at", kind: kDateMs}, true
	}
	return resolveResult(name)
}

// caseWhere builds the shared cases WHERE + args (the n(now) CTE feeds
// the muted expression); used by caseQuery and the export count. The
// visibility boundary applies as the visible-runs IN-subquery: a case is
// visible iff it appears in at least one run inside the caller's
// boundary (the boundary grammar is testRun RSQL — the cases registry
// has no run join of its own).
func (s *Service) caseWhere(ctx context.Context, nowMs int64, org, project string, o ListOpts) (string, []any, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return "", nil, aerr
	}
	var walkErr *ingest.APIError
	var walk func(n node) *ingest.APIError
	walk = func(n node) *ingest.APIError {
		switch t := n.(type) {
		case *andNode:
			for _, ch := range t.children {
				if e := walk(ch); e != nil {
					return e
				}
			}
		case *orNode:
			for _, ch := range t.children {
				if e := walk(ch); e != nil {
					return e
				}
			}
		case *cmpNode:
			if t.field == "duration_p50" || t.field == "duration_p95" {
				return &ingest.APIError{Status: 400, Code: "unsupported-field",
					Message:  "filtering by " + t.field + " is not supported yet (computed Go-side)",
					Guidance: "filter by duration on the results endpoint, or export to CSV"}
			}
		}
		return nil
	}
	if ast != nil {
		walkErr = walk(ast)
	}
	if walkErr != nil {
		return "", nil, walkErr
	}
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return "", nil, aerr
	}
	pwhere, pargs := sc.projectWhere("c", "")
	where := pwhere
	// Hidden-entity seam: hidden cases exit the cases surface (the
	// show=hidden maintainer view passes the handler-checked flag).
	where = andHidden(where, o.ShowHidden, hiddenCasePred)
	args := append([]any{nowMs}, pargs...) // first arg feeds the n(now) CTE
	if ast != nil {
		fsql, fargs, err := compileFilter(ast, resolveCase)
		if err != nil {
			return "", nil, toAPIErr(err)
		}
		if fsql != "" {
			where += " AND (" + fsql + ")"
			args = append(args, fargs...)
		}
	}
	// Boundary: real scope — the visible-runs IN-subquery over the
	// caller's own boundary; virtual scope — one such subquery per
	// member, carrying the virtual predicate INSIDE (the cases surface
	// hosts no testruns row for it to bind to — virtualCaseFragment
	// wraps it with the subquery's own `l` alias).
	if sc.virtual != nil {
		cfrag, cargs, aerr := virtualCaseFragment(sc)
		if aerr != nil {
			return "", nil, aerr
		}
		if cfrag != "" {
			where += " AND " + cfrag
			args = append(args, cargs...)
		}
	} else {
		vis, aerr := s.visibility(ctx, org, project)
		if aerr != nil {
			return "", nil, aerr
		}
		cfrag, cargs, aerr := visCaseFragment(vis, project)
		if aerr != nil {
			return "", nil, aerr
		}
		if cfrag != "" {
			where += " AND " + cfrag
			args = append(args, cargs...)
		}
	}
	return where, args, nil
}

func (s *Service) caseQuery(ctx context.Context, org, project string, o ListOpts, paging bool) ([]CaseItem, []orderCol, string, *ingest.APIError) {
	nowMs := time.Now().UnixMilli()
	where, args, aerr := s.caseWhere(ctx, nowMs, org, project, o)
	if aerr != nil {
		return nil, nil, "", aerr
	}
	cols, fingerprint, aerr := parseOrder(o.Order, resolveCase, "name", "asc")
	if aerr != nil {
		return nil, nil, "", aerr
	}
	curVals, aerr := decodeCursor(o.After, fingerprint, len(cols))
	if aerr != nil {
		return nil, nil, "", aerr
	}
	fullWhere := where
	qargs := append([]any{}, args...)
	if curVals != nil {
		fullWhere += " AND " + tupleWhere(cols, curVals, "c.id", &qargs)
	}
	var exprs []string
	for _, c := range cols[:len(cols)-1] {
		exprs = append(exprs, c.expr)
	}
	sel := "WITH n(now) AS (SELECT CAST(? AS BIGINT)) SELECT " + caseCols + ", " +
		caseFields["current_status"].expr + ", " + caseFields["last_seen"].expr + ", " +
		caseFields["runs"].expr + ", " + caseFields["flaky"].expr + ", " + caseFields["muted"].expr + ", " +
		// add-case-layer: percentiles from the maintained aggregate columns
		// (same nearest-rank values the maintenance computed from the
		// per-testRun latest durations — no per-request result scan).
		"COALESCE((SELECT a.duration_p50 FROM case_aggregates a WHERE a.case_id = c.id), 0), " +
		"COALESCE((SELECT a.duration_p95 FROM case_aggregates a WHERE a.case_id = c.id), 0), " +
		// add-ui-complete: trailing-window flaky share (0..1) for the cases view badge
		"COALESCE((SELECT a.flaky_pct FROM case_aggregates a WHERE a.case_id = c.id), 0), " +
		// hidden flags (add-deletion-hiding) + the maintained last_seen the
		// stale facet derives from (last_seen expr again: the item's copy
		// may be zeroed when no visible results remain).
		"c.hidden, c.hidden_by, c.hidden_at, c.hidden_reason, c.purge, " +
		caseFields["last_seen"].expr
	if len(exprs) > 0 {
		sel += ", " + strings.Join(exprs, ", ")
	}
	sel += " FROM test_cases c WHERE " + fullWhere + " ORDER BY " + orderClause(cols, "c.id")
	if paging {
		sel += " LIMIT ? OFFSET ?"
		qargs = append(qargs, o.Limit+1, o.Offset)
	} else {
		sel += " LIMIT ?"
		qargs = append(qargs, s.exportCap+1)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sel), qargs...)
	if err != nil {
		return nil, nil, "", s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var items = []CaseItem{}
	var cursorExtras []any
	hasMore := false
	for rows.Next() {
		var it CaseItem
		var cur sql.NullString
		var lastSeen sql.NullInt64
		var flaky, muted int
		var hiddenAt sql.NullInt64
		var lastSeenAgg sql.NullInt64
		nExtra := len(exprs)
		extra := make([]any, nExtra)
		ptrs := make([]any, nExtra)
		for i := range extra {
			ptrs[i] = &extra[i]
		}
		targets := []any{&it.ID, &it.StableKey, &it.KeyKind, &it.Name, &it.FullName,
			&it.FirstSeenTestRunID, &it.FirstSeen, &cur, &lastSeen, &it.Runs, &flaky, &muted,
			&it.P50, &it.P95, &it.FlakyPct,
			&it.Hidden, &it.HiddenBy, &hiddenAt, &it.HiddenReason, &it.Purge, &lastSeenAgg}
		targets = append(targets, ptrs...)
		// pi-lens-ignore: gorm-n-plus-one
		if err := rows.Scan(targets...); err != nil {
			return nil, nil, "", s.internalQ(err)
		}
		it.HiddenAt = hiddenAt.Int64
		it.lastSeenAgg = lastSeenAgg.Int64
		it.CurrentStatus, it.LastSeen, it.Flaky, it.Muted = cur.String, lastSeen.Int64, flaky == 1, muted == 1
		if paging && len(items) == o.Limit {
			hasMore = true
			break
		}
		items = append(items, it)
		cursorExtras = extra
		if !paging && len(items) >= s.exportCap {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, "", s.internalQ(err)
	}
	var next string
	if paging && hasMore && len(items) > 0 {
		next = encodeCursor(fingerprint, cursorValsFromRow(cols, cursorExtras, items[len(items)-1].ID))
	}
	return items, cols, next, nil
}

// casePercentiles and the Go-side nearest-rank helper lived here before the
// case layer (add-case-layer): percentiles now come from the maintained
// case_aggregates columns (internal/case), computed with the same
// nearest-rank formula at maintenance time.

// ListCases serves GET /projects/{p}/testcases.
func (s *Service) ListCases(ctx context.Context, org, project string, o ListOpts) (*ListResult[CaseItem], *ingest.APIError) {
	if o.Offset > MaxOffset {
		return nil, &ingest.APIError{Status: 400, Code: "offset-too-deep",
			Message:  fmt.Sprintf("offset %d exceeds the %d limit", o.Offset, MaxOffset),
			Guidance: "use the ?after= keyset cursor for deep paging"}
	}
	var total int64
	// Honest totals (the virtual-projects law): a virtual scope counts
	// over the same member set + case-visibility boundary the list
	// serves. Real scope keeps today's shape.
	if sc, aerr := s.resolveScope(ctx, org, project); aerr != nil {
		return nil, aerr
	} else if sc.virtual != nil {
		twhere, targs := sc.projectWhere("c", "")
		twhere = andHidden(twhere, o.ShowHidden, hiddenCasePred)
		if cfrag, cargs, caerr := virtualCaseFragment(sc); caerr != nil {
			return nil, caerr
		} else if cfrag != "" {
			twhere += " AND " + cfrag
			targs = append(targs, cargs...)
		}
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			"SELECT COUNT(*) FROM test_cases c WHERE "+twhere), targs...).Scan(&total); err != nil {
			return nil, s.internalQ(err)
		}
	} else if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_cases WHERE project_id = ?`+map[bool]string{true: "", false: " AND hidden = 0"}[o.ShowHidden]), project).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}
	items, _, next, aerr := s.caseQuery(ctx, org, project, o, true)
	if aerr != nil {
		return nil, aerr
	}
	// Stale facet (openspec add-deletion-hiding): "not seen in N days"
	// over the maintained last_seen — the removed-tests surface, a facet
	// per the proposal (never a state change). Computed here, Go-side,
	// from the project's stale_after_days setting (default 30).
	staleCutoff := s.staleCutoffMs(ctx, org, project)
	if staleCutoff > 0 {
		for i := range items {
			items[i].Stale = items[i].lastSeenAgg > 0 && items[i].lastSeenAgg < staleCutoff
		}
	}
	// Owner enrichment (add-case-collaboration): one IN-list probe for
	// the page's owners — the membership seam on the case payload.
	if len(items) > 0 {
		ids := make([]string, len(items))
		for i := range items {
			ids[i] = items[i].ID
		}
		if owners, err := s.CaseOwner(ctx, ids); err == nil {
			for i := range items {
				if m, ok := owners[items[i].ID]; ok {
					items[i].OwnerID, items[i].OwnerName = m.UserID, m.DisplayName
				}
			}
		}
	}
	return &ListResult[CaseItem]{Items: items, Total: total, NextAfter: next, Limit: o.Limit, Offset: o.Offset}, nil
}

// ResultDefect is the history badge's wire pair (fix-defect-surfaces-2
// B-data): the defect attached to the attempt's result, with its
// CURRENT state — the glyph vocabulary the History tab's DFC badge and
// tooltip read. Display-only seam: the tooltip fetches the full defect
// by id on open; nothing here is a lookup key.
type ResultDefect struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// HistoryItem is one result row with its testRun context. Labels carries
// the entry's label pairs ({name, value} — name is the label kind) and
// TestRun.Properties the owning run's PUBLIC property pairs (key→value,
// last source wins, `_`-prefixed internal keys stripped — the same
// posture as the testRun detail) — the report-v3 history-mode payload
// (item 5: the picker over the UNION of labels+properties across runs,
// the chosen subset rendering per attempt). Each rides one bounded
// IN-list read per page, never a fan-out join that would corrupt the
// LIMIT/cursor paging. Defects (fix-defect-surfaces-2) rides the same
// law: one batched defect_occurrences read over the page's result ids
// (ix_occurrences_result), the defect's live state joined in — an
// empty array, never null (the labels precedent).
type HistoryItem struct {
	ResultItem
	TestRun struct {
		ID          string            `json:"id"`
		ExternalRef string            `json:"externalRef,omitempty"`
		Title       string            `json:"title,omitempty"`
		Lifecycle   string            `json:"lifecycle"`
		Verdict     string            `json:"verdict,omitempty"`
		CreatedAt   int64             `json:"createdAt"`
		Properties  map[string]string `json:"properties"`
	} `json:"testrun"`
	Labels  []model.Label  `json:"labels"`
	Defects []ResultDefect `json:"defects"`
}

// StatePurged is the pinned "run purged" state name
// (add-storage-analytics-retention): the data the surface would show
// was removed by retention — the answer says so instead of an empty
// listing or a generic miss.
const StatePurged = "purged"

// caseHasAnyCarrier: does ANY result row of the case still join a live
// testrun (hidden rows included — hidden ≠ purged)? Purged layers are
// gone; a surviving carrier means an empty listing is view-shaped, not
// retention-shaped, so no purged state is claimed.
func (s *Service) caseHasAnyCarrier(ctx context.Context, caseID string) bool {
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		 WHERE r.case_id = ? LIMIT 1`), caseID).Scan(&one)
	return err == nil
}

// historyOrder completes a case history's order so a run's attempts never
// fall to the id (a hash's order among them). `created` is the testRun's
// time, which every attempt of one run shares: unless the caller names
// `seq`, the attempt's start and its sequence, whichever is not already
// named, follow in the last named key's direction. No order named is
// created:desc.
func historyOrder(order []string) []string {
	if len(order) == 0 {
		order = []string{"created:desc"}
	}
	named := map[string]bool{}
	dir := ""
	for _, item := range order {
		field, d, _ := strings.Cut(item, ":")
		named[strings.TrimSpace(field)] = true
		dir = strings.TrimSpace(d)
	}
	if named["seq"] {
		return order
	}
	order = slices.Clip(order)
	if !named["start"] {
		order = append(order, "start:"+dir)
	}
	return append(order, "seq:"+dir)
}

// CaseHistory serves GET /projects/{p}/testcases/{id}/results — the full
// cross-testRun history (PoC's core query).
func (s *Service) CaseHistory(ctx context.Context, org, project, caseID string, o ListOpts) (*ListResult[HistoryItem], *ingest.APIError) {
	if o.Offset > MaxOffset {
		return nil, &ingest.APIError{Status: 400, Code: "offset-too-deep",
			Message:  fmt.Sprintf("offset %d exceeds the %d limit", o.Offset, MaxOffset),
			Guidance: "use the ?after= keyset cursor for deep paging"}
	}
	var one int
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	pwhere, pargs := sc.projectWhere("c", "")
	cq := `SELECT 1 FROM test_cases c WHERE c.id = ? AND ` + pwhere + map[bool]string{true: "", false: " AND c.hidden = 0"}[o.ShowHidden]
	cargs := append([]any{caseID}, pargs...)
	// A case outside the boundary is a missing case (slice 3): visible
	// iff it appears in at least one run inside the caller's boundary —
	// the same shape the cases list seam uses. Virtual scope: one such
	// check per member, the virtual predicate riding inside each
	// subquery (a case the predicate hides through EVERY member is the
	// honest 404, never a leak).
	if sc.virtual != nil {
		cfrag, cfragArgs, ferr := virtualCaseFragment(sc)
		if ferr != nil {
			return nil, ferr
		}
		if cfrag != "" {
			cq += " AND " + cfrag
			cargs = append(cargs, cfragArgs...)
		}
	} else if vis, vaerr := s.visibility(ctx, org, project); vaerr != nil {
		return nil, vaerr
	} else if vis.Active() {
		cfrag, vargs, ferr := visCaseFragment(vis, project)
		if ferr != nil {
			return nil, ferr
		}
		if cfrag != "" {
			cq += " AND " + cfrag
			cargs = append(cargs, vargs...)
		}
	}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(cq), cargs...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("case", caseID)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, aerr
	}
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return nil, aerr
	}
	rwhere, rargs := sc.projectWhere("r", "l")
	where := "r.case_id = ? AND " + rwhere
	// Hidden-entity seam: hidden runs'/results' rows never render in a
	// case's history (they are not statistics); the show=hidden maintainer
	// view overrides, handler role-checked.
	where = andHidden(where, o.ShowHidden, hiddenResultPred)
	args := append([]any{caseID}, rargs...)
	if ast != nil {
		hResolve, aerr := s.historyFieldResolver(ctx, org, project, sc.projectIDs(), ast)
		if aerr != nil {
			return nil, aerr
		}
		fsql, fargs, cerr := compileFilter(ast, hResolve)
		if cerr != nil {
			return nil, toAPIErr(cerr)
		}
		if fsql != "" {
			where += " AND (" + fsql + ")"
			args = append(args, fargs...)
		}
	}
	// History's joined `l` keeps the testRun-grammar boundary fragment in
	// scope (the same AND-on-the-WHERE property as the list seam).
	if frag != "" {
		where += " AND " + frag
		args = append(args, vargs...)
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE "+where),
		args...).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}
	// The "run purged" state (add-storage-analytics-retention A4): a
	// case whose every attempt died with its runs — or the result-row
	// ladder — answers the explicit purged state on the page envelope,
	// never a silent empty listing. Evidence is three-way: zero visible
	// attempts, no filter shaping the emptiness, and the case's
	// aggregate row proving attempts existed once (aggregates are
	// ingest-written and outlive every result row) while NO carrier
	// result joins a live run anymore (hidden rows included in the probe
	// — hidden ≠ purged; survivors mean the emptiness is view-shaped,
	// and the state stays silent).
	state := ""
	if total == 0 && ast == nil {
		var one int
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM case_aggregates WHERE case_id = ?`), caseID).Scan(&one)
		switch {
		case err == nil && !s.caseHasAnyCarrier(ctx, caseID):
			state = StatePurged
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return nil, s.internalQ(err)
		}
	}
	cols, fingerprint, aerr := parseOrder(historyOrder(o.Order), resolveHistoryField, "created", "desc")
	if aerr != nil {
		return nil, aerr
	}
	curVals, aerr := decodeCursor(o.After, fingerprint, len(cols))
	if aerr != nil {
		return nil, aerr
	}
	fullWhere := where
	qargs := append([]any{}, args...)
	if curVals != nil {
		fullWhere += " AND " + tupleWhere(cols, curVals, "r.id", &qargs)
	}
	var exprs []string
	for _, c := range cols[:len(cols)-1] {
		exprs = append(exprs, c.expr)
	}
	// The testRun verdict column here is the PRESENTED verdict (CASE over
	// the stored coarse verdict + fail counters), matching every other
	// read surface (add-run-verdict-known-fails).
	query := "SELECT " + resultCols + ", l.id, l.external_ref, l.title, l.lifecycle, " +
		presentedVerdictSQL + ", l.created_at"
	if len(exprs) > 0 {
		query += ", " + strings.Join(exprs, ", ")
	}
	query += " FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE " + fullWhere +
		" ORDER BY " + orderClause(cols, "r.id") + " LIMIT ? OFFSET ?"
	qargs = append(qargs, o.Limit+1, o.Offset)

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(query), qargs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	res := &ListResult[HistoryItem]{Items: []HistoryItem{}, Limit: o.Limit, Offset: o.Offset, Total: total, State: state}
	var cursorExtras []any
	hasMore := false
	for rows.Next() {
		var it HistoryItem
		nExtra := len(exprs)
		extra := make([]any, nExtra)
		ptrs := make([]any, nExtra)
		for i := range extra {
			ptrs[i] = &extra[i]
		}
		var hiddenAt sql.NullInt64
		rscan := []any{&it.ID, &it.CaseID, &it.StableKey, &it.Status, &it.Name, &it.FullName,
			&it.Stage, &it.Message, &it.Duration, &it.StartMs, &it.StopMs, &it.RetryOf,
			&it.IsLatest, &it.Flaky, &it.FlakyHint, &it.Seq, &it.Filename, &it.CreatedAt,
			&it.Hidden, &it.HiddenBy, &hiddenAt, &it.HiddenReason, &it.Purge,
			&it.TestRun.ID, &it.TestRun.ExternalRef, &it.TestRun.Title, &it.TestRun.Lifecycle,
			&it.TestRun.Verdict, &it.TestRun.CreatedAt}
		rscan = append(rscan, ptrs...)
		if err := rows.Scan(rscan...); err != nil {
			return nil, s.internalQ(err)
		}
		it.HiddenAt = hiddenAt.Int64
		if len(res.Items) == o.Limit {
			hasMore = true
			break
		}
		res.Items = append(res.Items, it)
		cursorExtras = extra
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	// Per-entry labels + run properties (report-v3 history mode, item 5):
	// two bounded IN-list reads over the page's ids — the rows themselves
	// already passed the boundary and hidden gates, so the pairs add no
	// new surface (a hidden run's props never ride: its row is not on the
	// page; under show=hidden the maintainer sees the row AND its props).
	if err := s.fillHistoryLabels(ctx, res.Items); err != nil {
		return nil, s.internalQ(err)
	}
	if err := s.fillHistoryProps(ctx, res.Items); err != nil {
		return nil, s.internalQ(err)
	}
	if err := s.fillHistoryDefects(ctx, res.Items); err != nil {
		return nil, s.internalQ(err)
	}
	if hasMore && len(res.Items) > 0 {
		res.NextAfter = encodeCursor(fingerprint, cursorValsFromRow(cols, cursorExtras, res.Items[len(res.Items)-1].ID))
	}
	return res, nil
}

// fillHistoryLabels attaches each item's test_labels pairs (sorted by
// kind, then value) — the same {name, value} shape the result doc
// carries. Entries without labels get an empty array, never null.
func (s *Service) fillHistoryLabels(ctx context.Context, items []HistoryItem) error {
	for i := range items {
		items[i].Labels = []model.Label{}
	}
	if len(items) == 0 {
		return nil
	}
	ph := make([]string, len(items))
	args := make([]any, 0, len(items))
	for i, it := range items {
		ph[i] = "?"
		args = append(args, it.ID)
	}
	// Storage v2 (add-storage-v2): the dictionary join — result id →
	// rid (unique) → covering PK-prefix pairs → dictionary rowid. The
	// ORDER BY keeps the first-value-wins tie-break on TEXT value
	// (never dictionary id).
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.id, lv.kind, lv.value
		 FROM test_results r
		 JOIN result_labels rl ON rl.result_rid = r.rid
		 JOIN label_values lv ON lv.id = rl.label_id
		 WHERE r.id IN (`+strings.Join(ph, ", ")+`)
		 ORDER BY r.id, lv.kind, lv.value`), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	byID := make(map[string]int, len(items))
	for i := range items {
		byID[items[i].ID] = i
	}
	for rows.Next() {
		var resultID string
		var l model.Label
		if err := rows.Scan(&resultID, &l.Name, &l.Value); err != nil {
			return err
		}
		if i, ok := byID[resultID]; ok {
			items[i].Labels = append(items[i].Labels, l)
		}
	}
	return rows.Err()
}

// fillHistoryProps attaches each entry's owning-run PUBLIC properties
// (report-v3 item 5): one IN-list read over the page's DISTINCT run
// ids — retries of one run share a run, so distinct ids are ≤ rows.
// Ordering (key, source) makes the last source the winner per key
// (last-source-wins, the testRun detail's rule); `_`-prefixed internal
// keys never ride. Entries always carry a map (never nil), so the
// client can index without guards.
func (s *Service) fillHistoryProps(ctx context.Context, items []HistoryItem) error {
	for i := range items {
		items[i].TestRun.Properties = map[string]string{}
	}
	if len(items) == 0 {
		return nil
	}
	idx := make(map[string][]int, len(items)) // run id → item indexes
	ph := make([]string, 0, len(items))
	args := make([]any, 0, len(items))
	seen := map[string]bool{}
	for i := range items {
		rid := items[i].TestRun.ID
		if rid == "" || seen[rid] {
			continue
		}
		seen[rid] = true
		ph = append(ph, "?")
		args = append(args, rid)
	}
	for i := range items {
		idx[items[i].TestRun.ID] = append(idx[items[i].TestRun.ID], i)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		"SELECT testrun_id, key, value FROM testrun_properties WHERE testrun_id IN ("+strings.Join(ph, ", ")+") ORDER BY testrun_id, key, source"), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var runID, k, v string
		if err := rows.Scan(&runID, &k, &v); err != nil {
			return err
		}
		if strings.HasPrefix(k, "_") {
			continue // internal keys are not history payload
		}
		for _, i := range idx[runID] {
			items[i].TestRun.Properties[k] = v
		}
	}
	return rows.Err()
}

// fillHistoryDefects attaches each attempt's attached defects as the
// badge's wire pair {id, state} (fix-defect-surfaces-2 B-data): ONE
// batched defect_occurrences read over the page's result ids —
// ix_occurrences_result covers the IN-list — joined to defects for the
// CURRENT state, ordered by defect id so the badges never shuffle
// between loads. The rows themselves already passed the boundary and
// hidden gates (an occurrence cannot name a result outside the page),
// so the pairs add no new surface. Entries without occurrences carry
// an empty array, never null — the labels/props precedent.
func (s *Service) fillHistoryDefects(ctx context.Context, items []HistoryItem) error {
	for i := range items {
		items[i].Defects = []ResultDefect{}
	}
	if len(items) == 0 {
		return nil
	}
	ph := make([]string, len(items))
	args := make([]any, 0, len(items))
	idx := make(map[string][]int, len(items))
	for i, it := range items {
		ph[i] = "?"
		args = append(args, it.ID)
		idx[it.ID] = append(idx[it.ID], i)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.result_id, o.defect_id, d.state
		 FROM defect_occurrences o
		 JOIN defects d ON d.id = o.defect_id
		 WHERE o.result_id IN (`+strings.Join(ph, ", ")+`)
		 ORDER BY o.result_id, o.defect_id`), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var rid, did, state string
		if err := rows.Scan(&rid, &did, &state); err != nil {
			return err
		}
		for _, i := range idx[rid] {
			items[i].Defects = append(items[i].Defects, ResultDefect{ID: did, State: state})
		}
	}
	return rows.Err()
}

// Properties & facets -----------------------------------------------------------

// FacetValue is one {value, count} histogram bucket.
type FacetValue struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// PropKeyInfo summarizes one property key.
type PropKeyInfo struct {
	Key       string       `json:"key"`
	Distinct  int64        `json:"distinct"`
	TestRuns  int64        `json:"testruns"`
	TopValues []FacetValue `json:"topValues"`
}

// Properties lists distinct keys + value samples + run counts. TestRuns
// is COUNT(DISTINCT testrun_id) per key, so a testRun carrying the key from
// several sources (or with several values) counts once. The visibility
// boundary applies to BOTH the per-key CTE and the sample scan — counts
// and samples stay honest under a boundary.
func (s *Service) Properties(ctx context.Context, org, project string) ([]PropKeyInfo, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return nil, aerr
	}
	kwhere, kargs := sc.projectWhere("l2", "l2")
	perKeyWhere := kwhere + " AND l2.hidden = 0 AND p2.key NOT LIKE '\\_%' ESCAPE '\\'"
	perKeyArgs := kargs
	mwhere, margs := sc.projectWhere("l", "l")
	mainWhere := mwhere + " AND " + hiddenRunPred + " AND p.key NOT LIKE '\\_%' ESCAPE '\\'"
	mainArgs := margs
	if frag != "" {
		// The CTE walks testruns as l2 — rebind the fragment's `l.` alias
		// onto l2 so the boundary compiles in the CTE's scope.
		//
		// SAFETY of the blind ReplaceAll: the fragment is compiler-
		// generated (compileFilter), never attacker-authored free text —
		// every literal rides as a BOUND argument, so the only `l.`
		// tokens in the string are the compiler's own table-alias
		// references. A stored predicate cannot smuggle the two bytes
		// `l.` into the SQL; it can only supply values that bind as '?'.
		// (If compileFilter ever grows literal interpolation, this
		// rewrite must become an alias-parameterized compile instead.)
		perKeyWhere += " AND " + strings.ReplaceAll(frag, "l.", "l2.")
		perKeyArgs = append(perKeyArgs, vargs...)
		mainWhere += " AND " + frag
		mainArgs = append(mainArgs, vargs...)
	}
	q := `
		WITH per_key AS (
			SELECT p2.key, COUNT(DISTINCT p2.testrun_id) AS testRuns
			FROM testrun_properties p2
			JOIN testruns l2 ON l2.id = p2.testrun_id
			WHERE ` + perKeyWhere + `
			GROUP BY p2.key
		)
		SELECT p.key, p.value, COUNT(DISTINCT p.testrun_id), per_key.testRuns
		FROM testrun_properties p
		JOIN testruns l ON l.id = p.testrun_id
		JOIN per_key ON per_key.key = p.key
		WHERE ` + mainWhere + `
		GROUP BY p.key, p.value, per_key.testRuns ORDER BY p.key`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(perKeyArgs, mainArgs...)...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	order := []string{}
	byKey := map[string]*PropKeyInfo{}
	for rows.Next() {
		var k, v string
		var c, keyTestRuns int64
		if err := rows.Scan(&k, &v, &c, &keyTestRuns); err != nil {
			return nil, s.internalQ(err)
		}
		info, ok := byKey[k]
		if !ok {
			info = &PropKeyInfo{Key: k, TestRuns: keyTestRuns}
			byKey[k] = info
			order = append(order, k)
		}
		info.TopValues = append(info.TopValues, FacetValue{Value: v, Count: c})
		info.Distinct++
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	out := make([]PropKeyInfo, 0, len(order))
	for _, k := range order {
		info := byKey[k]
		sort.SliceStable(info.TopValues, func(i, j int) bool { return info.TopValues[i].Count > info.TopValues[j].Count })
		if len(info.TopValues) > 5 {
			info.TopValues = info.TopValues[:5]
		}
		out = append(out, *info)
	}
	return out, nil
}

// FacetResult is the histogram for one facet key.
type FacetResult struct {
	Facet   string       `json:"facet"`
	Values  []FacetValue `json:"values"`
	Missing int64        `json:"missing"`
	Total   int64        `json:"total"`
}

// Facets computes the value histogram of one key over the filtered set.
func (s *Service) Facets(ctx context.Context, org, project, facet string, o ListOpts) (*FacetResult, *ingest.APIError) {
	ast, aerr := s.filterAST(ctx, org, project, o)
	if aerr != nil {
		return nil, aerr
	}
	where, args, aerr := s.compileTestRunWhere(ctx, org, project, ast, o.ShowHidden)
	if aerr != nil {
		return nil, aerr
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM testruns l WHERE "+where), args...).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}
	res := &FacetResult{Facet: facet, Total: total, Values: []FacetValue{}}
	def, ok := testRunFields[facet]
	builtin := ok && def.kind != kProp && def.kind != kPropNum
	var q string
	var qargs []any
	if builtin {
		q = fmt.Sprintf(`SELECT %s, COUNT(*) FROM testruns l WHERE %s AND %s IS NOT NULL
			GROUP BY %s ORDER BY 2 DESC LIMIT 50`, def.expr, where, def.expr, def.expr)
		qargs = args
	} else {
		propKey := facet
		if ok {
			propKey = def.prop
		}
		if strings.HasPrefix(propKey, "_") {
			// Internal keys stay hidden here like in properties/suggest.
			return nil, &ingest.APIError{Status: 400, Code: "bad-facet",
				Message: fmt.Sprintf("facet %q is not available; internal keys are hidden", facet)}
		}
		q = fmt.Sprintf(`SELECT fv.value, COUNT(*)
			FROM testruns l
			JOIN (SELECT DISTINCT testrun_id, value FROM testrun_properties WHERE key = ?) fv
			  ON fv.testrun_id = l.id
			WHERE %s GROUP BY fv.value ORDER BY 2 DESC LIMIT 50`, where)
		qargs = append([]any{propKey}, args...)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), qargs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var covered int64
	for rows.Next() {
		var v string
		var c int64
		if err := rows.Scan(&v, &c); err != nil {
			return nil, s.internalQ(err)
		}
		res.Values = append(res.Values, FacetValue{Value: v, Count: c})
		covered += c
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if total > covered {
		res.Missing = total - covered
	}
	return res, nil
}

// Projects --------------------------------------------------------------------

// RepoRef is the project's repository pair (openspec add-project-git-link,
// design §2/§4): the normalized web address and its provider, one pair on
// the project row. On the JSON surface the project read carries it as
// `repo` or ABSENT (nil — the struct's omitempty grammar: absent means
// none; optional, never nullable, in the OpenAPI).
type RepoRef struct {
	URL      string `json:"url"`
	Provider string `json:"provider"`
}

// ProjectItem is one row of GET /api/v1/projects.
type ProjectItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	TestRuns    int64  `json:"testruns"`
	LastTestRun int64  `json:"lastTestRunAt,omitempty"`
	// Virtual entries (add-virtual-projects): kind "virtual", members =
	// the count EFFECTIVE for this viewer (the full membership is not
	// leaked), position = the admin-set display order.
	Kind     string `json:"kind,omitempty"`
	Members  int    `json:"members,omitempty"`
	Position int    `json:"position,omitempty"`
	// Space membership (add-spaces): the container this project belongs
	// to ("" = ungrouped). The picker groups by spaceName; ungrouped
	// projects sort last (the root bucket).
	SpaceID   string `json:"spaceId,omitempty"`
	SpaceName string `json:"spaceName,omitempty"`
	// SpaceSlug (fix-ledger-go, the İ edge): the space's SERVER-derived
	// URL slug (orgs.Slugify), carried so the client resolves a healed
	// slug segment against the server's own value instead of a mirrored
	// grammar — JS "İ".toLowerCase() and Go unicode.ToLower disagree
	// (U+0307), so any client re-derivation drifts on some names.
	SpaceSlug string `json:"spaceSlug,omitempty"`
	// SpaceIcon (fix-nav-selectors): the space's icon URL ("" = none —
	// the client renders the letter fallback). Rides spaceId so the
	// selector groups render the glyph beside the group's projects.
	SpaceIcon string `json:"spaceIcon,omitempty"`
	// Repo (add-project-git-link, design §4): the repository pair on the
	// project read (`data.repo`), ABSENT (nil) when the project has
	// none. The LIST carries none (the pair is the single read's payload;
	// the list query stays lean).
	Repo *RepoRef `json:"repo,omitempty"`
}

// Projects lists (and substring-searches) projects. Ordering groups by
// space (position, then name — add-spaces); ungrouped projects sit at
// the end (NULL = the root bucket). Within a bucket, project id.
func (s *Service) Projects(ctx context.Context, org, q string) ([]ProjectItem, *ingest.APIError) {
	sqlStr := `SELECT p.id, p.name, p.description, p.created_at, COUNT(l.id), COALESCE(MAX(l.created_at), 0),
			COALESCE(p.space_id, ''), COALESCE(sp.name, ''), COALESCE(sp.slug, ''), COALESCE(sp.icon_hash, ''), COALESCE(sp.id, '')
		FROM projects p
		LEFT JOIN testruns l ON l.project_id = p.id
		LEFT JOIN spaces sp ON sp.id = p.space_id`
	var args []any
	// kind='virtual' rows NEVER ride the base list (their projects-list
	// entries are the per-principal EFFECTIVE views virtualProjectItems
	// appends — kind "virtual" + member counts; serving the raw row too
	// duplicated every virtual as a plain project).
	switch {
	case org != "" && q != "":
		sqlStr += " WHERE p.kind = 'real' AND p.org_id = ? AND (p.id LIKE ? OR p.name LIKE ?)"
		args = append(args, org, "%"+q+"%", "%"+q+"%")
	case org != "":
		sqlStr += " WHERE p.kind = 'real' AND p.org_id = ?"
		args = append(args, org)
	case q != "":
		sqlStr += " WHERE p.kind = 'real' AND (p.id LIKE ? OR p.name LIKE ?)"
		args = append(args, "%"+q+"%", "%"+q+"%")
	default:
		sqlStr += " WHERE p.kind = 'real'"
	}
	sqlStr += ` GROUP BY p.id, sp.id
		ORDER BY CASE WHEN p.space_id IS NULL THEN 1 ELSE 0 END,
		COALESCE(sp.position, 0), COALESCE(sp.name, ''), p.id`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(sqlStr), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []ProjectItem{}
	for rows.Next() {
		var it ProjectItem
		var last int64
		var iconHash, iconSpaceID string
		if err := rows.Scan(&it.ID, &it.Name, &it.Description, &it.CreatedAt, &it.TestRuns, &last,
			&it.SpaceID, &it.SpaceName, &it.SpaceSlug, &iconHash, &iconSpaceID); err != nil {
			return nil, s.internalQ(err)
		}
		it.LastTestRun = last
		it.SpaceIcon = auth.SpaceIconURL(iconSpaceID, iconHash)
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// GetProject answers ONE project row (the single-project read behind
// GET /api/v1/projects/{project} — the milestones settings card's
// project header). Same shape as the listing (real projects only:
// virtual rows never ride the base reads — the listing appends their
// per-principal effective views), org-scoped, honest 404 on miss. The
// display filter (project-scoped keys see only their own projects)
// stays the handler's job exactly like the listing.
func (s *Service) GetProject(ctx context.Context, org, project string) (*ProjectItem, *ingest.APIError) {
	var it ProjectItem
	var last int64
	var repoURL, repoProvider string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT p.id, p.name, p.description, p.created_at, COUNT(l.id), COALESCE(MAX(l.created_at), 0),
			COALESCE(p.space_id, ''), COALESCE(sp.name, ''), p.repo_url, p.repo_provider
		FROM projects p
		LEFT JOIN testruns l ON l.project_id = p.id
		LEFT JOIN spaces sp ON sp.id = p.space_id
		WHERE p.kind = 'real' AND p.org_id = ? AND p.id = ?
		GROUP BY p.id, sp.id`), org, project).
		Scan(&it.ID, &it.Name, &it.Description, &it.CreatedAt, &it.TestRuns, &last, &it.SpaceID, &it.SpaceName, &repoURL, &repoProvider)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("project", project)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	it.LastTestRun = last
	// The pair (add-project-git-link): stored ('', '') means none —
	// `repo` stays absent; the pair law makes the two columns agree.
	if repoURL != "" {
		it.Repo = &RepoRef{URL: repoURL, Provider: repoProvider}
	}
	return &it, nil
}

// Suggest ---------------------------------------------------------------------

// Suggestion is one autocomplete hint.
type Suggestion struct {
	Kind  string `json:"kind"` // key | operator | value | saved-filter
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
	Count int64  `json:"count,omitempty"`
	Group string `json:"group,omitempty"` // saved-filter kind: the filter's group
}

// likeEsc is the SQL ESCAPE character for LIKE guards (a single backslash).
const likeEsc = `\`

// allOps is the operator set; numeric/date keys narrow it (no in/out).
var allOps = []string{"==", "!=", "=gt=", "=ge=", "=lt=", "=le=", "=in=", "=out="}
var narrowOps = []string{"==", "!=", "=gt=", "=ge=", "=lt=", "=le="}

// Suggest is the partial-RSQL autocomplete (keys → operators → top-10
// values). Value and property-key suggestions read run data, so the
// visibility boundary applies; the saved-filter lane is scoped to the
// viewer (fv) and the standing predicates surface read-only so members
// can see (never edit) their boundary.
func (s *Service) Suggest(ctx context.Context, org, project, q string, fv *FilterViewer) ([]Suggestion, *ingest.APIError) {
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	tail, _ := splitTail(q)
	key, rest, hasOp := cutOp(tail)
	if !hasOp {
		return s.suggestKeys(ctx, org, project, tail, sc, fv)
	}
	if key != "" && !validFieldName(key) {
		return nil, nil
	}
	def, ok := resolveTestRun(key)
	if !ok || key == "" {
		return nil, nil
	}
	// Complete operator?
	if _, valPrefix, complete := matchCompleteOp(rest); complete {
		return s.suggestValues(ctx, org, project, key, def, valPrefix, sc)
	}
	if partialOp(rest) {
		return s.suggestOperators(key, def, rest), nil
	}
	return nil, nil
}

// splitTail returns the text after the last top-level boundary (; , ( space).
func splitTail(q string) (string, bool) {
	depth := 0
	inQuote := byte(0)
	last := -1
	for i := 0; i < len(q); i++ {
		c := q[i]
		if inQuote != 0 {
			switch c {
			case '\\':
				i++
			case inQuote:
				inQuote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			inQuote = c
		case '(':
			depth++
		case ')':
			depth--
		case ';', ',', ' ':
			if depth == 0 {
				last = i
			}
		}
	}
	if last >= 0 {
		return q[last+1:], true
	}
	return q, false
}

// cutOp splits "key==prefix" into key, rest (from the first = or !).
func cutOp(tail string) (key, rest string, hasOp bool) {
	for i := 0; i < len(tail); i++ {
		if tail[i] == '=' || tail[i] == '!' {
			return tail[:i], tail[i:], true
		}
	}
	return tail, "", false
}

func matchCompleteOp(rest string) (op, valPrefix string, complete bool) {
	for _, o := range allOps {
		if strings.HasPrefix(rest, o) {
			return o, rest[len(o):], true
		}
	}
	return "", "", false
}

// partialOp reports whether rest can still become a valid operator prefix.
func partialOp(rest string) bool {
	for _, o := range allOps {
		if len(rest) < len(o) {
			// compare char-by-char allowing the rest to be a prefix of o
			if strings.HasPrefix(o, rest) {
				return true
			}
			continue
		}
	}
	for _, o := range allOps {
		if strings.HasPrefix(o, rest) || strings.HasPrefix(rest, o) {
			return true
		}
	}
	return false
}

func (s *Service) suggestKeys(ctx context.Context, org, project, prefix string, sc *pscope, fv *FilterViewer) ([]Suggestion, *ingest.APIError) {
	var out []Suggestion
	for _, name := range sortedTestRunFieldNames() {
		if strings.HasPrefix(name, prefix) {
			def := testRunFields[name]
			label := def.label
			if label == "" {
				label = name
			}
			out = append(out, Suggestion{Kind: "key", Value: name, Label: label})
		}
	}
	if project != "" {
		frag, vargs, aerr := s.scopeBoundary(ctx, sc)
		if aerr != nil {
			return nil, aerr
		}
		pwhere, pargs := sc.projectWhere("l", "l")
		q := "SELECT DISTINCT p.key FROM testrun_properties p " +
			"JOIN testruns l ON l.id = p.testrun_id " +
			"WHERE " + pwhere + " AND p.key NOT LIKE '" + likeEsc + "_%' ESCAPE '" + likeEsc + "'" +
			// picker visibility only (fix-dashboards-grouping): a hidden
			// registry key leaves the SUGGEST feed — the data stays and a
			// typed/saved filter on it still compiles and answers
			" AND NOT EXISTS (SELECT 1 FROM property_keys hk WHERE hk.project_id = l.project_id AND hk.key = p.key AND hk.hidden = 1)"
		args := pargs
		if frag != "" {
			q += " AND " + frag
			args = append(args, vargs...)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				return nil, s.internalQ(err)
			}
			if strings.HasPrefix(k, prefix) {
				out = append(out, Suggestion{Kind: "key", Value: k, Label: k + " (property)"})
			}
		}
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
		// Saved-filter favorites surface inline in key position (spec 04);
		// the group rides along so the builder can group suggestions
		// (add-project-properties). Favorites are the VIEWER's (slice 4).
		for _, f := range s.listFiltersSync(ctx, org, project, fv) {
			if f.Favorite && (prefix == "" || strings.HasPrefix(strings.ToLower(f.Name), strings.ToLower(prefix))) {
				out = append(out, Suggestion{Kind: "saved-filter", Value: f.Name, Label: f.Filter, Group: f.Group})
			}
		}
		// The visibility boundary surfaces read-only (add-user-management
		// slice 3): members see the predicates shaping what they see; the
		// suggestion is informational, never insertable as a filter chip.
		// A virtual scope surfaces each member's predicates, labeled with
		// the member project.
		var preds []StandingPredicate
		if sc.virtual != nil {
			preds = sc.scopePredicates()
		} else if vis, vaerr := s.visibility(ctx, org, project); vaerr != nil {
			return nil, vaerr
		} else {
			preds = vis.Predicates()
		}
		for _, pred := range preds {
			if prefix == "" || strings.HasPrefix(pred.Predicate, prefix) {
				out = append(out, Suggestion{Kind: "standing-filter", Value: pred.Predicate,
					Label: "visibility boundary (" + pred.Source + ") - read-only"})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value < out[j].Value })
	if len(out) > 20 {
		out = out[:20]
	}
	return out, nil
}

func sortedTestRunFieldNames() []string {
	names := make([]string, 0, len(testRunFields))
	for n := range testRunFields {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (s *Service) suggestOperators(key string, def fieldDef, partial string) []Suggestion {
	ops := allOps
	if def.kind == kNumber || def.kind == kDateMs || def.kind == kPropNum {
		ops = narrowOps
	}
	var out []Suggestion
	for _, o := range ops {
		if strings.HasPrefix(o, partial) {
			out = append(out, Suggestion{Kind: "operator", Value: o, Label: key + o})
		}
	}
	return out
}

func (s *Service) suggestValues(ctx context.Context, org, project, key string, def fieldDef, prefix string, sc *pscope) ([]Suggestion, *ingest.APIError) {
	if project == "" {
		return nil, nil
	}
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return nil, aerr
	}
	pwhere, pargs := sc.projectWhere("l", "l")
	// Hidden-entity seam: hidden runs contribute neither property keys nor
	// value samples — autocomplete never hints at hidden data.
	pwhere += " AND " + hiddenRunPred
	var out []Suggestion
	if def.kind == kProp || def.kind == kPropNum {
		q := `
			SELECT p.value, COUNT(DISTINCT p.testrun_id) FROM testrun_properties p
			JOIN testruns l ON l.id = p.testrun_id
			WHERE ` + pwhere + ` AND p.key = ? AND p.value LIKE ?`
		args := append(append([]any{}, pargs...), def.prop, prefix+"%")
		if frag != "" {
			q += " AND " + frag
			args = append(args, vargs...)
		}
		q += `
			GROUP BY p.value ORDER BY 2 DESC LIMIT 10`
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var v string
			var c int64
			if err := rows.Scan(&v, &c); err != nil {
				return nil, s.internalQ(err)
			}
			out = append(out, Suggestion{Kind: "value", Value: v, Count: c})
		}
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
		return out, nil
	}
	// Built-in columns: only simple column expressions.
	if def.expr == "" || strings.ContainsAny(def.expr, "()") {
		return nil, nil
	}
	q := fmt.Sprintf(
		`SELECT %s, COUNT(*) FROM testruns l WHERE `+pwhere+` AND %s IS NOT NULL AND CAST(%s AS TEXT) LIKE ?`,
		def.expr, def.expr, def.expr)
	args := append(append([]any{}, pargs...), prefix+"%")
	if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	q += fmt.Sprintf(`
		GROUP BY %s ORDER BY 2 DESC LIMIT 10`, def.expr)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v string
		var c int64
		if err := rows.Scan(&v, &c); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, Suggestion{Kind: "value", Value: v, Count: c})
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// Saved filters -----------------------------------------------------------------

// Saved-filter scopes (add-user-management slice 4): personal (owner
// only), group (members of one group), project (everyone in the
// project). Rows predating the scoping migration read scope='project'
// with an empty owner — behavior preserved byte-for-byte.
const (
	FilterScopePersonal = "personal"
	FilterScopeGroup    = "group"
	FilterScopeProject  = "project"
)

// SavedFilter is one named RSQL filter (spec 04 saved filters). Group +
// GroupOrder place it in a filter GROUP (the display grouping,
// add-project-properties; an empty group is ungrouped) — distinct from
// the scoping group (FilterGroupID, the access-boundary group).
// Favorite is the REQUESTING viewer's flag (per-viewer favorites,
// slice 4: favoriting a shared filter is a personal act).
type SavedFilter struct {
	ID            string `json:"id"`
	ProjectID     string `json:"projectId"`
	Name          string `json:"name"`
	Filter        string `json:"filter"`
	Description   string `json:"description,omitempty"`
	Favorite      bool   `json:"favorite"`
	Group         string `json:"group,omitempty"`
	GroupOrder    int    `json:"groupOrder,omitempty"`
	Scope         string `json:"scope"`             // personal | group | project
	Owner         string `json:"owner,omitempty"`   // personal: the owner actor ("user:<id>" | "key:<id>")
	FilterGroupID string `json:"groupId,omitempty"` // group scope: the owning group id
	CreatedAt     int64  `json:"createdAt"`
	UpdatedAt     int64  `json:"updatedAt"`
}

// FilterViewer is the resolved caller for saved-filter reads and
// writes. nil means an unrestricted caller (none-mode single admin,
// hand-built test servers).
type FilterViewer struct {
	Actor string // "user:<id>" | "key:<id>" | "admin" | "anonymous"
	// Groups are the viewer's group ids — group-scope read visibility.
	Groups []string
	// SharedWrite marks maintainer+ in this project (project-settings:
	// write): may save group/project filters and edit shared ones.
	SharedWrite bool
	// Admin marks the global-admin flag / none-mode: sees and saves
	// everything (the management view).
	Admin bool
}

// sees reports whether the viewer may READ the filter (read scoping:
// personal = owner, group = members (or the managers' shared plane),
// project = everyone).
func (fv *FilterViewer) sees(f *SavedFilter) bool {
	if fv == nil || fv.Admin {
		return true
	}
	switch f.Scope {
	case FilterScopeProject:
		return true
	case FilterScopePersonal:
		return f.Owner == fv.Actor
	case FilterScopeGroup:
		if fv.SharedWrite {
			return true // maintainers manage the shared plane they configure
		}
		for _, g := range fv.Groups {
			if g == f.FilterGroupID {
				return true
			}
		}
	}
	return false
}

// edits reports whether the viewer may MODIFY the filter's content:
// personal = the owner; group/project = maintainer+ (re-scoping a
// filter is a management act). Favoriting is governed by sees alone.
func (fv *FilterViewer) edits(f *SavedFilter) bool {
	if fv == nil || fv.Admin {
		return true
	}
	if f.Scope == FilterScopePersonal {
		return f.Owner == fv.Actor
	}
	return fv.SharedWrite
}

// validFilterScope is the closed scope vocabulary.
func validFilterScope(scope string) bool {
	return scope == FilterScopePersonal || scope == FilterScopeGroup || scope == FilterScopeProject
}

// errScopeGroupOutsideScope refuses a body naming a scope group for a
// filter outside the group scope: the id is never dropped in silence (the
// write once accepted it, discarded it and answered 200).
// The display grouping (a filter group of the Settings surface) is the
// group NAME, another field.
func errScopeGroupOutsideScope() *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-filter-body",
		Message:  "groupId names the scope group (who may see a filter with scope group) and is read with scope=group only; a filter group is assigned through group, the group's name",
		Guidance: "to place this filter in a filter group, send group with the group's name; to share it with one group, send scope=group and groupId"}
}

const savedFilterCols = `id, project_id, name, filter, description, group_name, group_order, created_at, updated_at, scope, owner, group_id`

// scanFilterInto reads one saved_filters row PLUS the trailing
// per-viewer favorite projection (the EXISTS(...) or 0 column every
// list/get query appends after savedFilterCols).
func scanFilterInto(sc interface{ Scan(...any) error }) (*SavedFilter, error) {
	var f SavedFilter
	var fav int
	if err := sc.Scan(&f.ID, &f.ProjectID, &f.Name, &f.Filter, &f.Description,
		&f.Group, &f.GroupOrder, &f.CreatedAt, &f.UpdatedAt, &f.Scope, &f.Owner, &f.FilterGroupID, &fav); err != nil {
		return nil, err
	}
	f.Favorite = fav == 1
	if f.Scope == "" {
		f.Scope = FilterScopeProject // pre-migration rows
	}
	return &f, nil
}

// ValidateFilter parses + compiles a filter against the testRun registry.
func ValidateFilter(f string) *ingest.APIError {
	ast, err := ParseFilter(f)
	if err != nil {
		return toAPIErr(err)
	}
	if ast == nil {
		return nil
	}
	if _, _, cerr := compileFilter(ast, resolveTestRun); cerr != nil {
		return toAPIErr(cerr)
	}
	return nil
}

// TestRunWhere compiles a testRun RSQL filter to a WHERE fragment with
// positional args (dialect '?' placeholders; callers Rebind for Postgres).
// Link templates reuse the exact filter-selector semantics for their
// per-run condition (add-link-templates).
func TestRunWhere(f string) (string, []any, error) {
	ast, err := ParseFilter(f)
	if err != nil {
		return "", nil, err
	}
	if ast == nil {
		return "", nil, nil
	}
	return compileFilter(ast, resolveTestRun)
}

// GetTestRunItem loads one testRun row by id (any project) — the
// link-template preview renders against it (add-link-templates).
func (s *Service) GetTestRunItem(ctx context.Context, org, testRun string) (*TestRunItem, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		"SELECT "+testRunCols+" FROM testruns l WHERE l.id = ?"+orgEq(org, "l")),
		append([]any{testRun}, orgArgs(org)...)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	it, err := scanTestRunInto(rows, s.leaseGrace, nil)
	if err != nil {
		return nil, err
	}
	return &it, rows.Err()
}

// TestRunProps loads a testRun's public properties (all sources merged,
// last source wins per key; internal `_` keys hidden — same posture as
// GetTestRunDetail). The link-template render context for {props.*}
// (add-link-templates).
func (s *Service) TestRunProps(ctx context.Context, org, testRun string) (map[string]string, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? ORDER BY key, source`), testRun)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	props := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		props[k] = v // last source wins per key
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	public := map[string]string{}
	for k, v := range props {
		if !strings.HasPrefix(k, "_") {
			public[k] = v
		}
	}
	return public, nil
}

// CreateFilter validates and stores a saved filter. group is the
// (free-form) display group name — persisted groups live in the settings
// surface, but session-local builder groups may not exist as rows. Scope
// enforcement is at WRITE (never a silent downgrade): an editor saving a
// group/project filter is refused 403; group scope must name an existing
// group. A body naming a scope group (groupID) while the filter's scope is
// not the group scope is refused 400 before any role is asked: never
// stored, never discarded (the display grouping is the group NAME).
// Omitted scope saves personal (the safe default — the shared
// plane is opt-in). A nil FilterViewer is the unrestricted none-mode
// caller.
func (s *Service) CreateFilter(ctx context.Context, org, project, name, filter, description string,
	favorite bool, group string, groupOrder int, scope, groupID string, fv *FilterViewer) (*SavedFilter, *ingest.APIError) {
	if strings.TrimSpace(name) == "" {
		return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body", Message: "name is required"}
	}
	if len(group) > 128 {
		return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body", Message: "group longer than 128 chars"}
	}
	if scope == "" {
		scope = FilterScopePersonal
	}
	if !validFilterScope(scope) {
		return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body",
			Message: fmt.Sprintf("scope must be one of personal|group|project, got %q", scope)}
	}
	// The scope group has a home in the group scope alone: the body is
	// wrong whoever sends it, so the refusal comes before any role is asked.
	if scope != FilterScopeGroup && groupID != "" {
		return nil, errScopeGroupOutsideScope()
	}
	if scope != FilterScopePersonal && fv != nil && !fv.SharedWrite && !fv.Admin {
		return nil, &ingest.APIError{Status: 403, Code: "filter-scope-forbidden",
			Message:  "saving " + scope + " filters requires the maintainer role in this project",
			Guidance: "editors save personal filters; a maintainer (project-settings:write) curates group/project filters"}
	}
	owner := ""
	if scope == FilterScopePersonal && fv != nil {
		owner = fv.Actor
	}
	if scope == FilterScopeGroup {
		if groupID == "" {
			return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body",
				Message:  "group scope requires groupId (the owning group)",
				Guidance: "pass the group id whose members may see this filter"}
		}
		var one int
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM groups WHERE id = ?`), groupID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("group", groupID)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
	} else {
		groupID = ""
	}
	if aerr := ValidateFilter(filter); aerr != nil {
		return nil, aerr
	}
	now := time.Now().UnixMilli()
	f := &SavedFilter{ID: ids.New(), ProjectID: project, Name: name, Filter: filter,
		Description: description, Group: group, GroupOrder: groupOrder,
		Scope: scope, Owner: owner, FilterGroupID: groupID,
		CreatedAt: now, UpdatedAt: now}
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO saved_filters (id, org_id, project_id, name, filter, description, group_name, group_order, created_at, updated_at, scope, owner, group_id)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		f.ID, org, f.ProjectID, f.Name, f.Filter, f.Description,
		f.Group, f.GroupOrder, f.CreatedAt, f.UpdatedAt, f.Scope, f.Owner, f.FilterGroupID)
	if err != nil {
		return nil, s.internalQ(err)
	}
	// The creating viewer's favorite is a per-viewer act (slice 4); the
	// legacy favorite column stays 0 — snapshot readers keep their shape,
	// reads resolve through filter_favorites.
	if favorite && fv != nil {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT OR IGNORE INTO filter_favorites (filter_id, viewer, created_at) VALUES (?, ?, ?)`),
			f.ID, fv.Actor, now); err != nil {
			return nil, s.internalQ(err)
		}
		f.Favorite = true
	}
	return f, nil
}

// UpdateFilter merges changes into an existing saved filter. Read
// scoping first (an invisible filter is a 404, never a 403 — no
// oracle); content edits require edit rights; the favorite flag is the
// VIEWER's own (anyone who can see the filter may favorite it — a
// personal act on a shared object). Re-scoping is management: a scope
// or groupId change requires maintainer+. A body naming a scope group
// (groupId) while the filter's scope after the body is not the group scope
// is refused 400 before any role is asked: never stored, never discarded
// (the display grouping is the group NAME, the owner's content edit).
func (s *Service) UpdateFilter(ctx context.Context, org, project, id string, name, filter, description *string,
	favorite *bool, group *string, groupOrder *int, scope, groupID *string, fv *FilterViewer) (*SavedFilter, *ingest.APIError) {
	f, ok := s.getFilterRow(ctx, org, project, id, fv)
	if !ok {
		return nil, notFound("filter", id)
	}
	// The scope group has a home in the group scope alone. The refusal
	// comes before any role is asked (the body is wrong whoever sends it)
	// and reads the scope AFTER the body: a group filter named with its
	// group again is kept, one leaving the scope with a group in its body
	// is refused. The clear on leaving (below) stays the law's own.
	if groupID != nil && *groupID != "" {
		scopeAfter := f.Scope
		if scope != nil && validFilterScope(*scope) {
			scopeAfter = *scope
		}
		if scopeAfter != FilterScopeGroup {
			return nil, errScopeGroupOutsideScope()
		}
	}
	contentChange := name != nil || filter != nil || description != nil || group != nil || groupOrder != nil
	scopeChange := (scope != nil && *scope != f.Scope) || (groupID != nil && *groupID != f.FilterGroupID)
	if (contentChange || scopeChange) && !fv.edits(f) {
		return nil, &ingest.APIError{Status: 403, Code: "filter-forbidden",
			Message:  "only the owner edits a personal filter; group/project filters are maintainer-curated",
			Guidance: "favorite the filter instead, or save your own copy as a personal filter"}
	}
	if scopeChange {
		if fv != nil && !fv.SharedWrite && !fv.Admin {
			return nil, &ingest.APIError{Status: 403, Code: "filter-scope-forbidden",
				Message:  "re-scoping a filter requires the maintainer role in this project",
				Guidance: "the scope boundary decides who sees the filter — only maintainers move it"}
		}
		if scope != nil {
			if !validFilterScope(*scope) {
				return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body",
					Message: fmt.Sprintf("scope must be one of personal|group|project, got %q", *scope)}
			}
			f.Scope = *scope
		}
		if groupID != nil {
			f.FilterGroupID = *groupID
		}
		if f.Scope == FilterScopeGroup {
			if f.FilterGroupID == "" {
				return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body",
					Message: "group scope requires groupId (the owning group)"}
			}
			var one int
			err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
				`SELECT 1 FROM groups WHERE id = ?`), f.FilterGroupID).Scan(&one)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, notFound("group", f.FilterGroupID)
			}
			if err != nil {
				return nil, s.internalQ(err)
			}
		} else {
			f.FilterGroupID = ""
		}
		f.Owner = ""
		if f.Scope == FilterScopePersonal && fv != nil {
			f.Owner = fv.Actor // re-scoping to personal binds to the mover
		}
	}
	if name != nil {
		if strings.TrimSpace(*name) == "" {
			return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body", Message: "name cannot be empty"}
		}
		f.Name = *name
	}
	if filter != nil {
		if aerr := ValidateFilter(*filter); aerr != nil {
			return nil, aerr
		}
		f.Filter = *filter
	}
	if description != nil {
		f.Description = *description
	}
	if group != nil {
		if len(*group) > 128 {
			return nil, &ingest.APIError{Status: 400, Code: "bad-filter-body", Message: "group longer than 128 chars"}
		}
		f.Group = *group
	}
	if groupOrder != nil {
		f.GroupOrder = *groupOrder
	}
	f.UpdatedAt = time.Now().UnixMilli()
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE saved_filters SET name = ?, filter = ?, description = ?, group_name = ?, group_order = ?, updated_at = ?, scope = ?, owner = ?, group_id = ?
			 WHERE id = ? AND project_id = ?`),
		f.Name, f.Filter, f.Description, f.Group, f.GroupOrder, f.UpdatedAt,
		f.Scope, f.Owner, f.FilterGroupID, f.ID, f.ProjectID)
	if err != nil {
		return nil, s.internalQ(err)
	}
	// Per-viewer favorite: insert/delete the viewer's own row (allowed
	// for anyone who can see the filter — even without edit rights).
	if favorite != nil && fv != nil {
		if *favorite {
			if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
				`INSERT OR IGNORE INTO filter_favorites (filter_id, viewer, created_at) VALUES (?, ?, ?)`),
				f.ID, fv.Actor, time.Now().UnixMilli()); err != nil {
				return nil, s.internalQ(err)
			}
		} else {
			if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM filter_favorites WHERE filter_id = ? AND viewer = ?`), f.ID, fv.Actor); err != nil {
				return nil, s.internalQ(err)
			}
		}
		f.Favorite = *favorite
	}
	return f, nil
}

// DeleteFilter removes a saved filter (favorites cascade with it).
// Invisible filters 404; non-deletable visible ones 403.
func (s *Service) DeleteFilter(ctx context.Context, org, project, id string, fv *FilterViewer) *ingest.APIError {
	f, ok := s.getFilterRow(ctx, org, project, id, fv)
	if !ok {
		return notFound("filter", id)
	}
	if !fv.edits(f) {
		return &ingest.APIError{Status: 403, Code: "filter-forbidden",
			Message: "only the owner deletes a personal filter; group/project filters are maintainer-curated"}
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM saved_filters WHERE id = ? AND project_id = ?`), id, project)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("filter", id)
	}
	return nil
}

// GetFilter loads one saved filter (scoped to the viewer; an invisible
// filter is a plain 404).
func (s *Service) GetFilter(ctx context.Context, org, project, id string, fv *FilterViewer) (*SavedFilter, *ingest.APIError) {
	f, ok := s.getFilterRow(ctx, org, project, id, fv)
	if !ok {
		return nil, notFound("filter", id)
	}
	return f, nil
}

// ListFilters lists a project's saved filters, scoped to the viewer with
// per-viewer favorite flags.
func (s *Service) ListFilters(ctx context.Context, org, project string, fv *FilterViewer) ([]SavedFilter, *ingest.APIError) {
	return s.listFiltersSync(ctx, org, project, fv), nil
}

func (s *Service) listFiltersSync(ctx context.Context, org, project string, fv *FilterViewer) []SavedFilter {
	// Per-viewer favorite projection (SELECT-list ? binds before WHERE ?s).
	favSel := "0"
	args := []any{}
	if fv != nil {
		favSel = "EXISTS(SELECT 1 FROM filter_favorites ff WHERE ff.filter_id = f.id AND ff.viewer = ?)"
		args = append(args, fv.Actor)
	}
	where := "f.project_id = ? AND (f.scope != 'group' OR EXISTS(SELECT 1 FROM groups g WHERE g.id = f.group_id))"
	args = append(args, project)
	if fv != nil && !fv.Admin {
		where += " AND (f.scope = 'project' OR (f.scope = 'personal' AND f.owner = ?)"
		args = append(args, fv.Actor)
		if fv.SharedWrite {
			where += " OR f.scope = 'group'"
		} else if len(fv.Groups) > 0 {
			where += " OR (f.scope = 'group' AND f.group_id IN (" + placeholders(len(fv.Groups)) + "))"
			for _, g := range fv.Groups {
				args = append(args, g)
			}
		}
		where += ")"
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT `+savedFilterCols+`, `+favSel+` FROM saved_filters f WHERE `+where+
			` ORDER BY f.group_name, f.group_order, f.created_at, f.id`), args...)
	if err != nil {
		s.log.Error("list filters", "err", err.Error())
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []SavedFilter
	for rows.Next() {
		f, err := scanFilterInto(rows)
		if err != nil {
			continue
		}
		out = append(out, *f)
	}
	if err := rows.Err(); err != nil {
		// No error channel here (the listing answers an empty list, the
		// query failure's own posture above): logged, never a partial list.
		s.log.Error("list filters", "err", err.Error())
		return nil
	}
	return out
}

// getFilterRow loads one row for the viewer (invisible → not found;
// the favorite flag resolves for the viewer when one is given).
func (s *Service) getFilterRow(ctx context.Context, org, project, id string, fv *FilterViewer) (*SavedFilter, bool) {
	favSel := "0"
	args := []any{}
	if fv != nil {
		favSel = "EXISTS(SELECT 1 FROM filter_favorites ff WHERE ff.filter_id = f.id AND ff.viewer = ?)"
		args = append(args, fv.Actor)
	}
	args = append(args, id, project)
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT `+savedFilterCols+`, `+favSel+` FROM saved_filters f WHERE f.id = ? AND f.project_id = ? AND (f.scope != 'group' OR EXISTS(SELECT 1 FROM groups g WHERE g.id = f.group_id))`), args...)
	f, err := scanFilterInto(row)
	if err != nil {
		return nil, false
	}
	if !fv.sees(f) {
		return nil, false
	}
	return f, true
}

// CSV export --------------------------------------------------------------------

// ExportCap reports the configured row cap.
func (s *Service) ExportCap() int { return s.exportCap }

// NewExportJob starts an async CSV export job (writes into memory, capped
// by exportCap rows) and returns it immediately. The write runs detached
// from any request (context.Background) — jobs must outlive their request.
// Rejected with 429-style guidance when the live-job cap is reached.
func (s *Service) NewExportJob(org, filename string, write func(ctx context.Context, jw io.Writer) (int, *ingest.APIError)) (*ExportJob, *ingest.APIError) {
	return s.createExport(org, filename, "text/csv; charset=utf-8", func(j *ExportJob) error {
		n, aerr := write(context.Background(), &j.buf)
		j.mu.Lock()
		j.rows = n
		j.mu.Unlock()
		if aerr != nil {
			return errors.New(aerr.Error())
		}
		return nil
	})
}

// ExportJob is an async CSV export (beyond the cap, spec 04). State is
// mutex-guarded: the builder goroutine writes, the HTTP handlers read.
// Jobs live until downloaded or evicted by the TTL (spec 04 export
// lifecycle: bounded memory, buffers freed once served).
type ExportJob struct {
	ID       string `json:"id"`
	Filename string `json:"-"`
	// Org is the tenant the job was created under (fix round: the
	// registry is keyed by id alone — the org predicate below is what
	// keeps a foreign org from polling or downloading another tenant's
	// CSV). "" never occurs in production (the middleware always
	// stamps); it admits the operator's instance scope.
	Org string `json:"-"`

	mu          sync.Mutex
	status      string // queued | running | done | failed
	rows        int
	errMsg      string
	buf         bytes.Buffer
	contentType string
	expiresAt   time.Time
}

// setStatus transitions the job state under lock.
func (j *ExportJob) setStatus(status, errMsg string, rows int) {
	j.mu.Lock()
	j.status, j.errMsg = status, errMsg
	j.rows = rows
	j.mu.Unlock()
}

// View returns the JSON-facing snapshot (safe from any goroutine).
func (j *ExportJob) View() (id, status string, rows int, errMsg string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.ID, j.status, j.rows, j.errMsg
}

// bytes returns the finished CSV body (zero ok until done).
func (j *ExportJob) bytes() (body []byte, contentType, filename string, ok bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.status != "done" {
		return nil, "", "", false
	}
	return j.buf.Bytes(), j.contentType, j.Filename, true
}

// createExport registers the job and runs it detached. The job map is
// bounded: expired jobs are evicted first, then the live-job cap is
// enforced (429 guidance — download or wait, then retry).
func (s *Service) createExport(org, filename, contentType string, run func(j *ExportJob) error) (*ExportJob, *ingest.APIError) {
	now := time.Now()
	s.mu.Lock()
	s.sweepExpiredLocked(now)
	if len(s.jobs) >= s.maxJobs {
		s.mu.Unlock()
		return nil, &ingest.APIError{Status: 429, Code: "export-jobs-full",
			Message:  fmt.Sprintf("export job limit reached (%d live jobs)", s.maxJobs),
			Guidance: "download the finished exports or wait for them to expire, then retry"}
	}
	j := &ExportJob{ID: ids.New(), Org: org, Filename: filename, contentType: contentType,
		status: "queued", expiresAt: now.Add(s.exportTTL)}
	s.jobs[j.ID] = j
	s.mu.Unlock()
	go func() {
		j.setStatus("running", "", 0)
		if err := run(j); err != nil {
			j.setStatus("failed", err.Error(), j.rows)
			return
		}
		j.setStatus("done", "", j.rows)
	}()
	return j, nil
}

// sweepExpiredLocked evicts jobs past their TTL (their buffers become
// unreachable → freed); caller holds s.mu.
func (s *Service) sweepExpiredLocked(now time.Time) {
	for id, j := range s.jobs {
		if now.After(j.expiresAt) {
			delete(s.jobs, id)
		}
	}
}

// ExportStatus returns the job view (expired jobs read as not found).
// org predicates the read (fix round: a foreign org's job is the SAME
// not-found as an unknown/expired id — no cross-tenant polling oracle;
// "" = the operator's instance scope).
func (s *Service) ExportStatus(org, id string) (*ExportJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepExpiredLocked(time.Now())
	j, ok := s.jobs[id]
	if ok && org != "" && j.Org != org {
		return nil, false
	}
	return j, ok
}

// ExportBytes returns the finished CSV body and deletes the job
// (delete-after-download: the buffer is freed once served). org
// predicates the download exactly like ExportStatus (fix round: a
// foreign org NEVER receives another tenant's rows).
func (s *Service) ExportBytes(org, id string) ([]byte, string, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepExpiredLocked(time.Now())
	j, ok := s.jobs[id]
	if !ok {
		return nil, "", "", false
	}
	if org != "" && j.Org != org {
		return nil, "", "", false
	}
	body, contentType, filename, done := j.bytes()
	if done {
		delete(s.jobs, id)
	}
	return body, contentType, filename, done
}

// TestRunCount runs the shared filter/count for export sizing.
func (s *Service) TestRunCount(ctx context.Context, org, project string, o ListOpts) (int64, *ingest.APIError) {
	ast, aerr := s.filterAST(ctx, org, project, o)
	if aerr != nil {
		return 0, aerr
	}
	where, args, aerr := s.compileTestRunWhere(ctx, org, project, ast, o.ShowHidden)
	if aerr != nil {
		return 0, aerr
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM testruns l WHERE "+where), args...).Scan(&total); err != nil {
		return 0, s.internalQ(err)
	}
	return total, nil
}

// ResultCount runs the shared results filter/count for export sizing
// (async-job decision, spec 04: any list endpoint over the cap → job).
func (s *Service) ResultCount(ctx context.Context, org, project, testRun string, o ListOpts) (int64, *ingest.APIError) {
	var one int
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return 0, aerr
	}
	if sc.virtual != nil {
		if ok, rerr := s.RunVisible(ctx, sc.org, project, testRun); rerr != nil {
			return 0, rerr
		} else if !ok {
			return 0, notFound("test run", testRun)
		}
	} else {
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM testruns WHERE id = ? AND project_id = ?`+map[bool]string{true: "", false: " AND hidden = 0"}[o.ShowHidden]),
			testRun, project).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, notFound("test run", testRun)
		}
		if err != nil {
			return 0, s.internalQ(err)
		}
		if vis, vaerr := s.visibility(ctx, org, project); vaerr != nil {
			return 0, vaerr
		} else if vis.Active() {
			if ok, rerr := s.RunVisible(ctx, sc.org, project, testRun); rerr != nil {
				return 0, rerr
			} else if !ok {
				return 0, notFound("test run", testRun)
			}
		}
	}
	_ = one
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return 0, aerr
	}
	where, args, aerr := s.resultsWhere(ctx, org, project, testRun, ast, o.ShowHidden)
	if aerr != nil {
		return 0, aerr
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE "+where),
		args...).Scan(&total); err != nil {
		return 0, s.internalQ(err)
	}
	return total, nil
}

// CaseCount runs the shared cases filter/count for export sizing.
func (s *Service) CaseCount(ctx context.Context, org, project string, o ListOpts) (int64, *ingest.APIError) {
	where, args, aerr := s.caseWhere(ctx, time.Now().UnixMilli(), org, project, o)
	if aerr != nil {
		return 0, aerr
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"WITH n(now) AS (SELECT CAST(? AS BIGINT)) SELECT COUNT(*) FROM test_cases c WHERE "+where),
		args...).Scan(&total); err != nil {
		return 0, s.internalQ(err)
	}
	return total, nil
}

// CaseCounters is the cases view's TRUE totals row (openspec
// add-web-scale): per-current-status counts over the WHOLE match set —
// the server-side aggregate mirroring the run view's counters, never
// the loaded window's sums. Computed over the same caseWhere the list
// walks (filter + hidden + visibility boundary), one GROUP BY.
type CaseCounters struct {
	Total   int64 `json:"total"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Passed  int64 `json:"passed"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
}

// CaseStatusCounts answers GET /projects/{p}/testcases/counters: the
// current-status histogram for the match set. The client passes its
// base+pills filter (NOT the status quick-pick itself — the counts row
// stays meaningful while a status is selected, the run view's counters
// law); unknown covers ” and any non-status vocabulary value.
func (s *Service) CaseStatusCounts(ctx context.Context, org, project string, o ListOpts) (*CaseCounters, *ingest.APIError) {
	where, args, aerr := s.caseWhere(ctx, time.Now().UnixMilli(), org, project, o)
	if aerr != nil {
		return nil, aerr
	}
	status := caseFields["current_status"].expr
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		"WITH n(now) AS (SELECT CAST(? AS BIGINT)) SELECT "+status+", COUNT(*) FROM test_cases c WHERE "+where+
			" GROUP BY "+status), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	c := &CaseCounters{}
	for rows.Next() {
		var st string
		var n int64
		if err := rows.Scan(&st, &n); err != nil {
			return nil, s.internalQ(err)
		}
		c.Total += n
		switch st {
		case "failed":
			c.Failed = n
		case "broken":
			c.Broken = n
		case "passed":
			c.Passed = n
		case "skipped":
			c.Skipped = n
		default:
			c.Unknown += n
		}
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return c, nil
}

// WriteTestRunsCSV streams the filtered testRun set as CSV (no paging).
func (s *Service) WriteTestRunsCSV(ctx context.Context, w io.Writer, org, project string, o ListOpts) (int, *ingest.APIError) {
	ast, aerr := s.filterAST(ctx, org, project, o)
	if aerr != nil {
		return 0, aerr
	}
	where, args, aerr := s.compileTestRunWhere(ctx, org, project, ast, o.ShowHidden)
	if aerr != nil {
		return 0, aerr
	}
	cols, _, aerr := parseOrder(o.Order, resolveTestRun, "created", "desc")
	if aerr != nil {
		return 0, aerr
	}
	qargs := append([]any{}, args...)
	query := "SELECT " + testRunCols + " FROM testruns l WHERE " + where +
		" ORDER BY " + orderClause(cols, "l.id") + " LIMIT ?"
	qargs = append(qargs, s.exportCap+1)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(query), qargs...)
	if err != nil {
		return 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "external_ref", "title", "lifecycle", "verdict", "finish_reason",
		"created_at", "started_at", "ended_at", "finished_at",
		"passed", "failed", "broken", "skipped", "unknown", "total", "flaky",
		"known_fails", "new_fails", "result_seq", "gate"})
	n := 0
	for rows.Next() {
		if n >= s.exportCap {
			break
		}
		it, err := scanTestRunInto(rows, s.leaseGrace, nil)
		if err != nil {
			return n, s.internalQ(err)
		}
		gate := "" // '' = finished with no policy (never conflated with passed)
		if it.Gate != nil {
			gate = it.Gate.Outcome
		}
		_ = cw.Write([]string{it.ID, it.ExternalRef, it.Title, it.Lifecycle, it.Verdict, it.FinishReason,
			iso(it.CreatedAt), iso(it.StartedAt), iso(it.EndedAt), iso(it.FinishedAt),
			strconv.FormatInt(it.Counters.Passed, 10), strconv.FormatInt(it.Counters.Failed, 10),
			strconv.FormatInt(it.Counters.Broken, 10), strconv.FormatInt(it.Counters.Skipped, 10),
			strconv.FormatInt(it.Counters.Unknown, 10), strconv.FormatInt(it.Counters.Total, 10),
			strconv.FormatInt(it.Counters.Flaky, 10),
			strconv.FormatInt(it.Counters.KnownFails, 10), strconv.FormatInt(it.Counters.NewFails, 10),
			strconv.FormatInt(it.ResultSeq, 10), gate})
		n++
	}
	// The export cap's break leaves the rows unexhausted and unerrored;
	// only a failed step lands here (a truncated CSV is never served as
	// complete).
	if err := rows.Err(); err != nil {
		return n, s.internalQ(err)
	}
	cw.Flush()
	return n, nil
}

// WriteResultsCSV streams a testRun's filtered results as CSV.
func (s *Service) WriteResultsCSV(ctx context.Context, w io.Writer, org, project, testRun string, o ListOpts) (int, *ingest.APIError) {
	q := o
	q.Limit = s.exportCap
	q.After = "" // exports bypass paging
	q.Offset = 0
	res, aerr := s.ListResults(ctx, org, project, testRun, q)
	if aerr != nil {
		return 0, aerr
	}
	return writeResultsItems(w, res.Items), nil
}

func writeResultsItems(w io.Writer, items []ResultItem) int {
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "case_id", "stable_key", "status", "name", "full_name",
		"duration_ms", "start_ms", "stop_ms", "retry_of", "is_latest", "flaky", "seq", "filename", "created_at"})
	for _, it := range items {
		_ = cw.Write([]string{it.ID, it.CaseID, it.StableKey, it.Status, it.Name, it.FullName,
			strconv.FormatInt(it.Duration, 10), strconv.FormatInt(it.StartMs, 10),
			strconv.FormatInt(it.StopMs, 10), it.RetryOf, boolStr(it.IsLatest), boolStr(it.Flaky),
			strconv.FormatInt(it.Seq, 10), it.Filename, iso(it.CreatedAt)})
	}
	cw.Flush()
	return len(items)
}

// WriteCasesCSV streams the stable-case set as CSV (with percentiles).
func (s *Service) WriteCasesCSV(ctx context.Context, w io.Writer, org, project string, o ListOpts) (int, *ingest.APIError) {
	items, _, _, aerr := s.caseQuery(ctx, org, project, o, false)
	if aerr != nil {
		return 0, aerr
	}
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "stable_key", "key_kind", "name", "full_name", "current_status",
		"runs", "flaky", "muted", "first_seen", "last_seen", "duration_p50", "duration_p95"})
	for _, it := range items {
		_ = cw.Write([]string{it.ID, it.StableKey, it.KeyKind, it.Name, it.FullName, it.CurrentStatus,
			strconv.FormatInt(it.Runs, 10), boolStr(it.Flaky), boolStr(it.Muted),
			iso(it.FirstSeen), iso(it.LastSeen),
			strconv.FormatInt(it.P50, 10), strconv.FormatInt(it.P95, 10)})
	}
	cw.Flush()
	return len(items), nil
}

func iso(ms int64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// orgEq renders the tenancy predicate for a table alias ("" org = the
// instance scope — no predicate). Query-package convenience over the
// pscope seam for id-lookup sites that walk no pscope.
func orgEq(org, alias string) string {
	if org == "" {
		return ""
	}
	return " AND " + alias + ".org_id = ?"
}

// orgArgs mirrors orgEq for bound arguments (nil when the org is the
// instance scope).
func orgArgs(org string) []any {
	if org == "" {
		return nil
	}
	return []any{org}
}
