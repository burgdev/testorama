// Storage-policy surface (openspec add-storage-analytics-retention):
// the admin usage analytics read (A8) and the retention pin rung write
// (A1). The usage handler is a thin read-only adapter over internal/ops
// (the ledger usage queries, the usage_snapshots series, the DB-bytes
// probes — zero storage-backend calls); enforcement lives in the auth
// middleware's route table (usage:read admin resource; testruns:write
// project lane for pin/unpin) exactly like every other surface.
//
// Auth boundary (A8, until add-orgs-tenancy lands): self-host is ONE
// invisible org, so the admin plane IS the org view — org-admin sees the
// org, the saas-root distinction arrives with orgs. Reads are audited
// (usage.read); per-project figures are non-additive (the org total is
// the UNION of distinct hashes, never the sum of project rows) and the
// payload labels them; per-project DB bytes are row-proportional
// ESTIMATES and are labeled as such (A7).
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
)

func (s *Server) routesStorage(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/admin/usage", s.handleUsageView)
	m.HandleFunc("POST /api/v1/admin/usage/refresh", s.handleUsageRefresh)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/pin", s.handleRunPin(true))
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/unpin", s.handleRunPin(false))
}

// --- usage analytics (A7/A8) -----------------------------------------------------

// usageProjectView is one project's card in the org view (and the body of
// the project-scope response). BlobBytes is the dedupe-aware SUM over the
// DISTINCT hashes the project's live refs point at; Additive=false on the
// parent org view carries the label law (org = UNION, never the sum).
type usageProjectView struct {
	ID              string                `json:"id"`
	BlobBytes       int64                 `json:"blob_bytes"`
	PinnedBlobBytes int64                 `json:"pinned_blob_bytes"`
	DBBytes         int64                 `json:"db_bytes"`
	DBBytesEstimate bool                  `json:"db_bytes_estimate"`
	DBBytesMethod   string                `json:"db_bytes_method"`
	ResultRows      int64                 `json:"result_rows"`
	AttachmentCount int64                 `json:"attachment_count"`
	Quota           *usageQuotaView       `json:"quota"`
	Retention       usageRetentionView    `json:"retention"`
	Trend           []ops.UsageTrendPoint `json:"trend"`
}

// usageQuotaView is the scope's quota state (bytes 0 = off; Pct null when
// no explicit ceiling applies).
type usageQuotaView struct {
	Bytes       int64    `json:"bytes"`
	Used        int64    `json:"used"`
	Pct         *float64 `json:"pct"`
	SoftPct     float64  `json:"soft_pct"`
	OverSoft    bool     `json:"over_soft"`
	Unreachable bool     `json:"quota_unreachable"`
}

// usageRetentionView is the effective ladder for a scope. Override marks
// a project ladder that differs from the org default (always shorten-only
// — Ladder.ShortenOnly enforced at config load).
type usageRetentionView struct {
	ops.Ladder
	Override bool `json:"override"`
	// NextSweepAt is the ESTIMATED next retention sweep (the gc window
	// anchor); the label rides in the org view's next_sweep block.
	Rules int `json:"rules"`
}

// usageView is the A8 response envelope.
type usageView struct {
	Scope           string                `json:"scope"`  // org | project
	OrgID           *string               `json:"org_id"` // null until add-orgs-tenancy backfills
	GeneratedAt     int64                 `json:"generated_at"`
	AsOf            int64                 `json:"as_of"` // the rollup's last-write stamp; 0 = answered live (no rollup yet)
	BlobBytes       int64                 `json:"blob_bytes"`
	BlobAdditive    bool                  `json:"blob_bytes_additive"` // false: per-project figures are non-additive
	PinnedBlobBytes int64                 `json:"pinned_blob_bytes"`
	DBBytes         int64                 `json:"db_bytes"`
	DBBytesMethod   string                `json:"db_bytes_method"`
	ResultRows      int64                 `json:"result_rows"`
	AttachmentCount int64                 `json:"attachment_count"`
	Quota           usageQuotaView        `json:"quota"`
	Retention       usageRetentionView    `json:"retention"`
	Projects        []usageProjectView    `json:"projects,omitempty"` // org scope only
	Trend           []ops.UsageTrendPoint `json:"trend"`
	NextSweep       *usageNextSweep       `json:"next_sweep,omitempty"`
}

// usageNextSweep carries the sweep estimate (labeled: the registry's
// real schedule may drift from the anchor — interval env knobs, CLI-only
// deployments).
type usageNextSweep struct {
	Estimate    bool   `json:"estimate"`
	At          string `json:"at"`
	Interval    string `json:"interval"`
	Anchor      string `json:"anchor"`
	LastRunAt   int64  `json:"last_run_at"` // 0 = never on this DB
	LastOutcome string `json:"last_outcome"`
}

// usageQuery is the shared GET/refresh query contract (scope, project,
// days) — the refresh verb answers the SAME envelope as the read.
type usageQuery struct {
	scope   string
	project string
	days    int
	ok      bool // false = the response was already written
}

// parseUsageQuery validates ?scope / ?project / ?days (default org, 14
// days); on a bad days value it writes the 400 itself and reports ok=false.
func (s *Server) parseUsageQuery(w http.ResponseWriter, q url.Values) usageQuery {
	scope := q.Get("scope")
	if scope == "" {
		scope = "org"
	}
	days := 14
	if v := q.Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n <= 0 || n > 366 {
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-days",
				Message: "days must be a positive integer ≤ 366, got " + strconv.Quote(v)})
			return usageQuery{ok: false}
		} else {
			days = n
		}
	}
	return usageQuery{scope: scope, project: q.Get("project"), days: days, ok: true}
}

// handleUsageView serves GET /api/v1/admin/usage?scope=org|project
// (&project=<id> for the project scope, &days=<trend length, default 14>).
// Every read is audited (A8); every number comes from the rollup
// (usage_snapshots) or a DB probe — the storage backend is never touched.
func (s *Server) handleUsageView(w http.ResponseWriter, r *http.Request) {
	q := s.parseUsageQuery(w, r.URL.Query())
	if !q.ok {
		return
	}
	ctx := r.Context()
	// ORG BINDING (add-audit-fixes-3 finding 2): the org stamp the
	// middleware resolved — "" is the instance plane (operator token,
	// instance_admin flag) and keeps the whole-instance view; a
	// non-empty stamp binds every figure to that org (project cards,
	// blob/pinned unions, row counts — the per-project plane never
	// answers outside the caller's tenant).
	org := s.orgRootStamp(r)
	view, aerr := s.buildUsageView(ctx, org, q.scope, q.project, q.days)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(ctx)
	s.audit.Record(ctx, auth.AuditEntry{
		Actor: p.Actor(), Action: auth.AuditUsageRead, Target: "usage:" + q.scope,
		After: map[string]any{"scope": q.scope, "days": q.days}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": view})
}

// handleUsageRefresh serves POST /api/v1/admin/usage/refresh (openspec
// add-usage-precompute): the manual freshness verb — recompute the usage
// rollup from the live ledger NOW (the maintenance cost, ~seconds at
// ref-heavy shapes), then answer the SAME envelope as the GET so the
// caller swaps the payload in one round trip. Recomputed derived data
// only: no user content is written, so the verb rides the usage:read
// plane; the answer is audited like every usage read (usage.read rows
// with refresh=true).
func (s *Server) handleUsageRefresh(w http.ResponseWriter, r *http.Request) {
	q := s.parseUsageQuery(w, r.URL.Query())
	if !q.ok {
		return
	}
	ctx := r.Context()
	if _, err := ops.RecomputeUsageRollup(ctx, s.db, time.Now()); err != nil {
		s.writeErr(w, apiErrUsage(500, "usage-scan", err.Error()))
		return
	}
	org := s.orgRootStamp(r)
	view, aerr := s.buildUsageView(ctx, org, q.scope, q.project, q.days)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(ctx)
	s.audit.Record(ctx, auth.AuditEntry{
		Actor: p.Actor(), Action: auth.AuditUsageRead, Target: "usage:" + q.scope,
		After: map[string]any{"scope": q.scope, "days": q.days, "refresh": true}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": view})
}

// buildUsageView assembles the analytics payload (org or project
// scope). org non-empty binds every figure to that org (an org-stamped
// principal's view); "" is the whole-instance view (the operator
// plane, unchanged).
//
// READ PATH (openspec add-usage-precompute): the instance plane reads
// the PRECOMPUTED rollup — usage_snapshots' latest bucket, one PK-range
// scan whose cost is independent of the ledger's shape — because live
// aggregation floored ~1.2s at the owner shape even after the index
// wave. The rollup path stamps as_of; two shapes keep the legacy live
// path: org-bound principals (their per-tenant unions cannot come from
// instance-total rows — their precompute is the tenancy lane's work)
// and the no-rollup-yet fresh install (empty DBs answer live in
// milliseconds; the next scheduled pass or a manual refresh writes the
// first bucket).
func (s *Server) buildUsageView(ctx context.Context, org, scope, project string, days int) (*usageView, *ingest.APIError) {
	if scope != "org" && scope != "project" {
		return nil, apiErrUsage(400, "bad-scope", "scope must be org or project, got "+strconv.Quote(scope))
	}
	ids, err := s.projectIDs(ctx, org)
	if err != nil {
		return nil, apiErrUsage(500, "project-scan", err.Error())
	}
	if scope == "project" {
		if project == "" {
			return nil, apiErrUsage(400, "project-required", "scope=project needs ?project=<id>")
		}
		if !containsStr(ids, project) {
			return nil, apiErrUsage(404, "project-not-found", "no such project "+project)
		}
	}
	rollup, rerr := ops.LatestUsageRollup(ctx, s.db)
	if rerr != nil {
		return nil, apiErrUsage(500, "rollup-scan", rerr.Error())
	}
	if org == "" && rollup != nil {
		return s.buildUsageViewRollup(ctx, scope, project, days, ids, rollup)
	}
	return s.buildUsageViewLive(ctx, org, scope, project, days, ids)
}

// buildUsageViewRollup is the instance plane's precomputed path: every
// byte/row figure comes from the rollup's latest bucket (as_of stamps
// it); the ONLY live reads left are cheap metadata — the project list,
// the quota/retention config resolution, the jobs registry (next sweep)
// and the in-memory quota-run state. The just-now ledger delta (uploads
// landing since the stamp) is deliberately NOT aggregated live: the
// hourly cadence or the manual refresh verb picks it up (the stated
// delta policy — add-usage-precompute).
func (s *Server) buildUsageViewRollup(ctx context.Context, scope, project string, days int, ids []string, rollup *ops.UsageRollup) (*usageView, *ingest.APIError) {
	// Quota + retention resolution mirrors the status endpoint (env >
	// config dir; a malformed env degrades to the error view, not a 500).
	retView, err := s.retentionView()
	if err != nil {
		return nil, apiErrUsage(503, "retention-unresolved", err.Error())
	}
	now := time.Now()
	out := &usageView{Scope: scope, GeneratedAt: now.UnixMilli(), AsOf: rollup.AsOf, BlobAdditive: false}

	// Org totals: the UNION of distinct hashes (the rollup's org row),
	// never the sum of project rows — BlobAdditive=false is the label
	// law (A3). DB bytes: the whole-DB figure probed at write time; the
	// method label rides by dialect (the writer probed that dialect).
	out.BlobBytes = rollup.Org.BlobBytes
	out.PinnedBlobBytes = rollup.Org.PinnedBlobBytes
	out.DBBytes = rollup.Org.DBBytes
	out.DBBytesMethod = ops.DBBytesSQLite
	if s.db.Dialect == db.DialectPostgres {
		out.DBBytesMethod = ops.DBBytesPostgres
	}
	out.ResultRows = rollup.Org.ResultRows
	out.AttachmentCount = rollup.Org.AttachmentCount
	unreachable := s.usageUnreachable()
	out.Quota = usageQuotaView{Bytes: retView.Quota.GlobalBytes, Used: out.BlobBytes,
		SoftPct: ops.DefaultQuotaSoftPct, Unreachable: unreachable["global"]}
	if retView.Quota.GlobalBytes > 0 {
		pct := float64(out.BlobBytes) / float64(retView.Quota.GlobalBytes)
		out.Quota.Pct = &pct
		out.Quota.OverSoft = pct >= ops.DefaultQuotaSoftPct
	}
	out.Retention = usageRetentionView{Ladder: retView.Global, Rules: len(retView.RulesFor(""))}
	trend, terr := ops.UsageHistory(ctx, s.db, "", days)
	if terr != nil {
		return nil, apiErrUsage(500, "trend-scan", terr.Error())
	}
	out.Trend = trend

	// Every project's trailing trend in ONE scan (the per-card queries
	// were the old path's N+1); a project missing from the bucket (created
	// since the last pass) renders zero figures + "no snapshots yet" —
	// the as-of stamp carries the staleness.
	historyAll, herr := ops.UsageHistoryAll(ctx, s.db, days)
	if herr != nil {
		return nil, apiErrUsage(500, "trend-scan", herr.Error())
	}
	if scope == "org" {
		out.Projects = make([]usageProjectView, 0, len(ids))
		for _, p := range ids {
			row := rollup.Projects[p]
			out.Projects = append(out.Projects, s.usageProjectCardFromFigures(retView, p,
				row.BlobBytes, row.PinnedBlobBytes, row.DBBytes,
				row.ResultRows, row.AttachmentCount, unreachable[p], historyAll[p]))
		}
		out.NextSweep = s.usageNextSweep(ctx, now)
		return out, nil
	}
	// Project scope: the same card, promoted to the top level.
	row := rollup.Projects[project]
	card := s.usageProjectCardFromFigures(retView, project,
		row.BlobBytes, row.PinnedBlobBytes, row.DBBytes,
		row.ResultRows, row.AttachmentCount, unreachable[project], historyAll[project])
	out.BlobBytes = card.BlobBytes
	out.PinnedBlobBytes = card.PinnedBlobBytes
	out.DBBytes = card.DBBytes
	out.DBBytesMethod = card.DBBytesMethod
	out.ResultRows = card.ResultRows
	out.AttachmentCount = card.AttachmentCount
	if limit, ok := retView.Quota.For(project); ok {
		pct := float64(card.BlobBytes) / float64(limit)
		out.Quota = usageQuotaView{Bytes: limit, Used: card.BlobBytes, Pct: &pct,
			SoftPct: ops.DefaultQuotaSoftPct, OverSoft: pct >= ops.DefaultQuotaSoftPct, Unreachable: unreachable[project]}
	}
	ladder := retView.LadderFor(project)
	out.Retention = usageRetentionView{Ladder: ladder, Override: ladder != retView.Global,
		Rules: len(retView.RulesFor(project))}
	out.Trend = card.Trend
	out.NextSweep = s.usageNextSweep(ctx, now)
	return out, nil
}

// buildUsageViewLive is the legacy whole-live path: org-bound
// principals (per-tenant unions) and the no-rollup-yet fresh install
// (as_of stays 0 — the view renders "live"). Behavior identical to the
// pre-precompute read; the shape is the perf floor this change removes
// from the instance plane's open path.
func (s *Server) buildUsageViewLive(ctx context.Context, org, scope, project string, days int, ids []string) (*usageView, *ingest.APIError) {
	// Quota + retention resolution mirrors the status endpoint (env >
	// config dir; a malformed env degrades to the error view, not a 500).
	retView, err := s.retentionView()
	if err != nil {
		return nil, apiErrUsage(503, "retention-unresolved", err.Error())
	}
	now := time.Now()
	out := &usageView{Scope: scope, GeneratedAt: now.UnixMilli(), BlobAdditive: false}
	if org != "" {
		// The stamp the finding demanded: the org view states its tenant
		// (nil stays the instance plane's answer).
		o := org
		out.OrgID = &o
	}

	projects, err := ops.ProjectUsageAll(ctx, s.db)
	if err != nil {
		return nil, apiErrUsage(500, "usage-scan", err.Error())
	}
	global, err := ops.GlobalUsage(ctx, s.db)
	if err != nil {
		return nil, apiErrUsage(500, "usage-scan", err.Error())
	}
	perDB, dbMethod, dberr := s.usageDBBytes(ctx)
	if dberr != nil {
		return nil, apiErrUsage(500, "db-probe", dberr.Error())
	}
	pinned, err := ops.PinnedUsageAll(ctx, s.db)
	if err != nil {
		return nil, apiErrUsage(500, "pinned-scan", err.Error())
	}
	resultRows, attCounts, err := s.usageRowCounts(ctx)
	if err != nil {
		return nil, apiErrUsage(500, "row-scan", err.Error())
	}
	unreachable := s.usageUnreachable()

	// Org totals: the UNION of distinct hashes (GlobalUsage), never the
	// sum of project rows — BlobAdditive=false is the label law (A3).
	// ORG-BOUND principals (finding 2) get the same laws ONE TENANT
	// DOWN: the org's blob/pinned unions (dedupe-aware inside the
	// tenant), row counts over the org's projects only, and the
	// row-share sum for DB bytes (the physical file is instance-wide —
	// the label says so). The instance plane ("") is unchanged.
	blobBill, pinnedBill := global, pinned[""]
	dbBytes, dbLabel := perDB[""], dbMethod
	if org != "" {
		blobBill, err = s.orgBlobUnion(ctx, org)
		if err != nil {
			return nil, apiErrUsage(500, "usage-scan", err.Error())
		}
		pinnedBill, err = s.orgPinnedUnion(ctx, org)
		if err != nil {
			return nil, apiErrUsage(500, "usage-scan", err.Error())
		}
		dbBytes = 0
		for _, p := range ids {
			dbBytes += perDB[p]
		}
		dbLabel = dbMethod + " (org row-share estimate)"
	}
	out.BlobBytes = blobBill
	out.PinnedBlobBytes = pinnedBill
	out.DBBytes, out.DBBytesMethod = dbBytes, dbLabel
	for _, p := range ids {
		out.ResultRows += resultRows[p]
		out.AttachmentCount += attCounts[p]
	}
	out.Quota = usageQuotaView{Bytes: retView.Quota.GlobalBytes, Used: blobBill, SoftPct: ops.DefaultQuotaSoftPct,
		Unreachable: unreachable["global"]}
	if retView.Quota.GlobalBytes > 0 {
		pct := float64(blobBill) / float64(retView.Quota.GlobalBytes)
		out.Quota.Pct = &pct
		out.Quota.OverSoft = pct >= ops.DefaultQuotaSoftPct
	}
	out.Retention = usageRetentionView{Ladder: retView.Global, Rules: len(retView.RulesFor(""))}
	// The org-level trend rides the ""-sentinel snapshot series, which
	// is the INSTANCE total — an org-bound principal gets no trend
	// rather than the cross-tenant series (per-project card trends stay:
	// they are keyed by project id, already org-filtered here).
	if org == "" {
		trend, terr := ops.UsageHistory(ctx, s.db, "", days)
		if terr != nil {
			return nil, apiErrUsage(500, "trend-scan", terr.Error())
		}
		out.Trend = trend
	}
	if scope == "org" {
		out.Projects = make([]usageProjectView, 0, len(ids))
		for _, p := range ids {
			trend, terr := ops.UsageHistory(ctx, s.db, p, days)
			if terr != nil {
				trend = nil // the card degrades to no-sparkline, never a 500
			}
			out.Projects = append(out.Projects, s.usageProjectCardFromFigures(retView, p,
				projects[p], pinned[p], perDB[p], resultRows[p], attCounts[p], unreachable[p], trend))
		}
		out.NextSweep = s.usageNextSweep(ctx, now)
		return out, nil
	}
	// Project scope: the same card, promoted to the top level.
	card := s.usageProjectCard(ctx, retView, project, perDB[project], ops.DBBytesEstimate,
		projects[project], pinned[project], resultRows[project], attCounts[project], unreachable[project], days)
	out.BlobBytes = card.BlobBytes
	out.PinnedBlobBytes = card.PinnedBlobBytes
	out.DBBytes = card.DBBytes
	out.DBBytesMethod = card.DBBytesMethod
	out.ResultRows = card.ResultRows
	out.AttachmentCount = card.AttachmentCount
	if limit, ok := retView.Quota.For(project); ok {
		pct := float64(card.BlobBytes) / float64(limit)
		out.Quota = usageQuotaView{Bytes: limit, Used: card.BlobBytes, Pct: &pct,
			SoftPct: ops.DefaultQuotaSoftPct, OverSoft: pct >= ops.DefaultQuotaSoftPct, Unreachable: unreachable[project]}
	}
	ladder := retView.LadderFor(project)
	out.Retention = usageRetentionView{Ladder: ladder, Override: ladder != retView.Global,
		Rules: len(retView.RulesFor(project))}
	out.Trend = card.Trend
	out.NextSweep = s.usageNextSweep(ctx, now)
	return out, nil
}

// usageProjectCard builds one project's card from LIVE figures (the
// legacy path) — trend read per card. DB bytes here are the
// row-proportional ESTIMATE (DBBytesEstimate=true — A7 label law).
func (s *Server) usageProjectCard(ctx context.Context, retView ops.RetentionView, project string,
	dbBytes int64, dbMethod string, blobBytes, pinnedBytes, resultRows, attCount int64,
	unreachable bool, days int) usageProjectView {
	trend, err := ops.UsageHistory(ctx, s.db, project, days)
	if err != nil {
		trend = nil // the card degrades to no-sparkline, never a 500
	}
	return s.usageProjectCardFromFigures(retView, project, blobBytes, pinnedBytes, dbBytes,
		resultRows, attCount, unreachable, trend)
}

// usageProjectCardFromFigures assembles one project's card from
// already-read figures + trend — the rollup path passes the bucket row
// and the one-scan history; the live path wraps this with its own
// queries. DB bytes are the row-proportional ESTIMATE
// (DBBytesEstimate=true — A7 label law, unchanged by the precompute).
func (s *Server) usageProjectCardFromFigures(retView ops.RetentionView, project string,
	blobBytes, pinnedBytes, dbBytes, resultRows, attCount int64,
	unreachable bool, trend []ops.UsageTrendPoint) usageProjectView {
	ladder := retView.LadderFor(project)
	qv := usageQuotaView{Used: blobBytes, SoftPct: ops.DefaultQuotaSoftPct, Unreachable: unreachable}
	if limit, ok := retView.Quota.For(project); ok && limit > 0 {
		pct := float64(blobBytes) / float64(limit)
		qv.Bytes = limit
		qv.Pct = &pct
		qv.OverSoft = pct >= ops.DefaultQuotaSoftPct
	}
	if trend == nil {
		trend = []ops.UsageTrendPoint{} // array, never null (the wire law)
	}
	return usageProjectView{ID: project, BlobBytes: blobBytes, PinnedBlobBytes: pinnedBytes,
		DBBytes: dbBytes, DBBytesEstimate: true, DBBytesMethod: ops.DBBytesEstimate,
		ResultRows: resultRows, AttachmentCount: attCount, Quota: &qv,
		Retention: usageRetentionView{Ladder: ladder, Override: ladder != retView.Global,
			Rules: len(retView.RulesFor(project))},
		Trend: trend}
}

// retentionView resolves the retention+quota view the SAME way the
// jobs' hot-reload lane does (env + config dir via the manager when
// wired) — the analytics surface never reports a policy the sweep
// would not apply.
func (s *Server) retentionView() (ops.RetentionView, error) {
	var dir *config.DirConfig
	if s.cfgMgr != nil {
		if snap := s.cfgMgr.Current(); snap != nil {
			dir = snap.Dir
		}
	}
	envLadder, err := ops.RetentionFromEnv(os.Getenv)
	if err != nil {
		return ops.RetentionView{}, err
	}
	return ops.ResolveRetention(envLadder, dir)
}

// usageDBBytes returns per-project DB byte estimates plus the org ("" key)
// measured whole-DB bytes and the method label.
func (s *Server) usageDBBytes(ctx context.Context) (map[string]int64, string, error) {
	whole, method, err := ops.DBBytes(ctx, s.db)
	if err != nil {
		return nil, "", err
	}
	per, err := ops.ProjectDBBytes(ctx, s.db)
	if err != nil {
		return nil, "", err
	}
	per[""] = whole
	return per, method, nil
}

// usageRowCounts reads the context counts (result rows, live attachment
// refs) per project in two grouped scans.
func (s *Server) usageRowCounts(ctx context.Context) (results, attachments map[string]int64, err error) {
	results, attachments = map[string]int64{}, map[string]int64{}
	rows, qerr := s.db.Read.QueryContext(ctx, `SELECT project_id, COUNT(*) FROM test_results GROUP BY project_id`)
	if qerr != nil {
		return nil, nil, qerr
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		var n int64
		if serr := rows.Scan(&p, &n); serr != nil {
			return nil, nil, serr
		}
		results[p] = n
	}
	if rerr := rows.Err(); rerr != nil {
		return nil, nil, rerr
	}
	rows, qerr = s.db.Read.QueryContext(ctx,
		`SELECT project_id, COUNT(*) FROM attachments WHERE deleted_at IS NULL GROUP BY project_id`)
	if qerr != nil {
		return nil, nil, qerr
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		var n int64
		if serr := rows.Scan(&p, &n); serr != nil {
			return nil, nil, serr
		}
		attachments[p] = n
	}
	if rerr := rows.Err(); rerr != nil {
		return nil, nil, rerr
	}
	return results, attachments, nil
}

// usageUnreachable maps the last quota run's unreachable scopes (nil
// metrics / no run yet → empty map).
func (s *Server) usageUnreachable() map[string]bool {
	out := map[string]bool{}
	if s.metrics == nil {
		return out
	}
	if st := s.metrics.QuotaRunState(); st != nil {
		for _, scope := range st.Unreachable {
			out[scope] = true
		}
	}
	return out
}

// usageNextSweep builds the labeled estimate block from the gc window
// anchor + the registry's last recorded gc run.
func (s *Server) usageNextSweep(ctx context.Context, now time.Time) *usageNextSweep {
	anchor, err := ops.GCAnchorFromEnv(nil)
	if err != nil {
		anchor = ops.DefaultGCAnchor
	}
	at := ops.NextSweep(now, anchor, ops.DefaultGCInterval)
	ranAt, outcome, _, _ := ops.LastSweep(ctx, s.db)
	return &usageNextSweep{Estimate: true,
		At: at.UTC().Format(time.RFC3339), Interval: ops.DefaultGCInterval.String(), Anchor: anchor,
		LastRunAt: ranAt, LastOutcome: outcome}
}

// projectIDs lists project ids (the org view iterates them in order).
// org non-empty narrows the list to that org's projects — an
// org-bound principal's view never names (nor counts) a foreign
// project (add-audit-fixes-3 finding 2: project existence is tenant
// metadata too).
func (s *Server) projectIDs(ctx context.Context, org string) ([]string, error) {
	q, args := `SELECT id FROM projects`, []any{}
	if org != "" {
		q += ` WHERE org_id = ?`
		args = append(args, org)
	}
	q += ` ORDER BY id`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if serr := rows.Scan(&id); serr != nil {
			return nil, serr
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// orgBlobUnion is the org-bound view's blob bill: SUM(blobs.size)
// over the org's live blobs — dedupe-aware inside the tenant exactly
// like GlobalUsage's instance union (blobs are (org_id, hash)-keyed
// with org-scoped refcounts, so the org's union is one grouped scan,
// never the sum of the non-additive per-project cards).
func (s *Server) orgBlobUnion(ctx context.Context, org string) (int64, error) {
	var n int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(SUM(size), 0) FROM blobs WHERE org_id = ? AND refcount > 0`), org).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// orgPinnedUnion is the org-bound view's pinned bill: the ledger bytes
// held by hashes with at least one LIVE ref on a pinned run INSIDE the
// org, deduped across the org's projects (the same law as the instance
// ""-key pinned union, scoped one tenant down).
func (s *Server) orgPinnedUnion(ctx context.Context, org string) (int64, error) {
	var n int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COALESCE(SUM(b.size), 0)
		FROM (SELECT DISTINCT a.org_id, a.hash FROM attachments a
		      WHERE a.deleted_at IS NULL AND a.org_id = ?
		        AND a.testrun_id IN (SELECT t.id FROM testruns t
		                             JOIN projects p ON p.id = t.project_id
		                             WHERE t.pinned = 1 AND p.org_id = ?)) live
		JOIN blobs b ON b.hash = live.hash AND b.org_id = live.org_id`),
		org, org).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func containsStr(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

func apiErrUsage(status int, code, msg string) *ingest.APIError {
	return &ingest.APIError{Status: status, Code: code, Message: msg}
}

// --- the pin rung (A1) ------------------------------------------------------------

// handleRunPin flips a testrun's pin. Pin semantics: exempt from the TTL
// sweep and quota enforcement; NEVER changes visibility (a hidden pinned
// run stays hidden — pin is not an un-hide) and never resurrects
// tombstoned layers; pinned bytes keep counting toward quota. Project
// isolation: a foreign project's run id is a 404, never a cross-project
// write. Audited + evented like the hide/unhide actions.
func (s *Server) handleRunPin(pin bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		project, run := r.PathValue("project"), r.PathValue("testRun")
		var body struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) // empty body fine
		if len(body.Reason) > 2000 {
			s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-reason",
				Message: "reason exceeds 2000 characters"})
			return
		}
		p := auth.PrincipalFromContext(r.Context())
		now := time.Now().UnixMilli()
		v := 0
		if pin {
			v = 1
		}
		res, err := s.db.Write.ExecContext(r.Context(), s.db.Rebind(
			`UPDATE testruns SET pinned = ? WHERE id = ? AND project_id = ?`), v, run, project)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "testrun-not-found",
				Message: "no such test run " + run})
			return
		}
		action := auth.AuditRunUnpin
		eventType := events.TestRunUnpinned
		if pin {
			action, eventType = auth.AuditRunPin, events.TestRunPinned
		}
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: action, Target: "testrun:" + run,
			After: map[string]any{"pinned": pin, "reason": body.Reason}, SourceIP: s.clientIP(r),
		})
		// Best-effort event row (the live tail carries no pin semantics;
		// the audit row is the durable record). The id is TIME-ORDERED: the
		// live tail waters at the greatest id, so a random id would silence
		// every later event (fix-outbox-random-id-strand).
		payload, _ := json.Marshal(map[string]any{"pinned": pin, "reason": body.Reason})
		_, _ = s.db.Write.ExecContext(r.Context(), s.db.Rebind(
			`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`),
			ids.NewEvent(), eventType, project, run, p.Actor(), payload, now)
		s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
			"id": run, "projectId": project, "pinned": pin,
		}})
	}
}
