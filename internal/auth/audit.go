package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"sync"
	"time"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
)

// Audit actions (spec 08 audit log coverage: key admin, config changes,
// settings changes; triage/mutes/merges and plugin lifecycle join later).
const (
	AuditKeyCreate          = "key.create"
	AuditKeyRevoke          = "key.revoke"
	AuditConfigReload       = "config.reload"
	AuditConfigReloadReject = "config.reload.rejected"
	AuditSettingsSet        = "settings.set"
	AuditSettingsDelete     = "settings.delete"
	AuditConfigExport       = "config.export"
	AuditConfigImport       = "config.import"
	AuditAdminBootstrap     = "admin.bootstrap"

	// Storage analytics + retention (add-storage-analytics-retention):
	// the admin usage reads are audited (A8 — admin-plane read), and the
	// pin rung writes are audited like every hide/unhide action.
	AuditUsageRead = "usage.read"
	AuditRunPin    = "testrun.pin"
	AuditRunUnpin  = "testrun.unpin"

	// AuditAuthzDeny (add-security-gates 6.5): every 403 the auth
	// middleware answers — the Origin gate, the scope check, the star
	// gate, the events-lane widenings — lands as one of these rows with
	// the principal's actor string and the org plane in effect.
	AuditAuthzDeny = "authz.deny"

	// AuditViewerAuthRefuse (fix-report-viewer-session-cookie design
	// §3): every 401 the report viewer's auth demand answers — no
	// credential, a dead cookie, an unknown token — lands one row with
	// the refusal's fresh correlation id (the same id the 401 body
	// carries, so support can join a reader's report to the refusal).
	// The target is method+path, query stripped, the deny-row law.
	AuditViewerAuthRefuse = "viewer.auth.refuse"
	// The declared-projects application's own rows (add-projects-as-config
	// design §6): the update and the refusal name the declaration; a
	// declared create and a declared move reuse the standing actions
	// (project.create, space.project.assign/unassign) so one action keeps
	// one meaning across every writer.
	AuditProjectDeclareUpdate   = "project.declare.update"
	AuditProjectDeclareRejected = "project.declare.rejected"
)

// auditBound caps the before/after snapshots (spec 08: bounded) — 4 KiB
// each, truncated with an explicit marker so truncation is visible.
const auditBound = 4 << 10

// AuditWriter appends rows to audit_log. Best-effort by design: an audit
// failure must not fail the audited operation — it logs loudly instead.
type AuditWriter struct {
	w       *dbqueries.Queries
	log     *slog.Logger
	metrics *obs.Metrics // spec 11 audit surface: testorama_audit_actions_total
	mu      sync.Mutex
	lastMs  int64 // last emitted timestamp: same-ms bursts stay strictly increasing
}

// NewAuditWriter binds the writer to the write pool.
func NewAuditWriter(d *dbqueries.Queries) *AuditWriter {
	return &AuditWriter{w: d, log: slog.Default()}
}

// AttachMetrics connects the audit counter (spec 11: every audited
// action is also testorama_audit_actions_total{action}). Nil-safe to
// call or omit; recording works unmetered.
func (a *AuditWriter) AttachMetrics(m *obs.Metrics) {
	if a == nil {
		return
	}
	a.metrics = m
}

// AuditEntry is one audit record; Before/After are JSON-snapshotted and
// bounded by the writer.
type AuditEntry struct {
	Actor    string // admin | key:<id> | user:<id> | system
	Action   string
	Target   string
	Before   any
	After    any
	SourceIP string
	// Org is the row's TENANT STAMP (add-audit-fixes-4 finding 3):
	// empty = resolve from the context (request lanes carry the
	// middleware's stamped org and the acting principal — see
	// auditOrgFromContext); an explicit value wins for callers that
	// already hold the org (background jobs).
	Org string
}

// auditWriteBudget bounds each audit row's write on the caller's context
// (fix-triage-followups, design 2, B2): the writer stays best-effort, so
// a starved write pool — every connection held elsewhere, on SQLite the
// one writer inside a save's transaction — is given up on within the
// budget instead of pinning the request until the client does. A write
// the pool can serve is not cut (SQLite's own busy_timeout sits inside
// the same order); the context's values stay. A package variable, as the
// triage's patternSaveBudget, so the pin can shorten it.
var auditWriteBudget = 30 * time.Second

// Record appends the entry (never returns an error — best effort). The
// metric counts the audited ACTION (spec 11) even when the row write
// fails — the action happened; the failed write is already loudly logged.
// The row write runs under auditWriteBudget (B2): the failure law is the
// same one — the row is logged `audit: write failed` with the action
// named — and the audited operation is neither failed nor pinned by the
// wait.
func (a *AuditWriter) Record(ctx context.Context, e AuditEntry) {
	a.metrics.AuditAction(e.Action)
	org := e.Org
	if org == "" {
		org = auditOrgFromContext(ctx)
	}
	if org == "" {
		// Fully instance-scope row (the operator, background jobs): the
		// column is NOT NULL, so the stamp is the default org — the
		// instance-plane List ("") reads the whole stream regardless, and
		// no org-bound reader sees another tenant's rows (their own actors'
		// rows carry their org above).
		org = model.DefaultOrgID
	}
	wctx, cancel := context.WithTimeout(ctx, auditWriteBudget)
	defer cancel()
	err := a.w.InsertAudit(wctx, dbqueries.InsertAuditParams{
		ID: ids.New(), OrgID: org, Actor: e.Actor, Action: e.Action, Target: e.Target,
		OldValue: boundJSON(e.Before), NewValue: boundJSON(e.After),
		SourceIp: e.SourceIP, CreatedAt: a.nextMs(),
	})
	if err != nil {
		a.log.Error("audit: write failed", "action", e.Action, "err", err.Error())
	}
}

// auditOrgFromContext resolves a row's tenant stamp from the acting
// context — the deny rows' orgPlane law, reused for the write path
// (finding 3): the ACTING PRINCIPAL's org first (a key's stamp, a
// session's org), then the request's org stamp (project-plane rows
// carry the project's org), else "" (the instance scope).
func auditOrgFromContext(ctx context.Context) string {
	if p := PrincipalFromContext(ctx); p != nil && p.OrgID != "" {
		return p.OrgID
	}
	return OrgFromContext(ctx)
}

// nextMs returns the current wall-clock millisecond, bumped past the
// last emitted one: a burst of rows written within the same millisecond
// still gets strictly increasing created_at values, so ORDER BY
// created_at DESC surfaces read back in insertion order instead of
// shuffling on the random-id tie-break (the changelog sequence went
// nondeterministic under no-race bursts — TestCaseChangelogIT). The
// skew a burst can introduce is bounded by its length (a handful of
// ms) — negligible against the 180-day retention window.
func (a *AuditWriter) nextMs() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := Now().UnixMilli()
	if now <= a.lastMs {
		now = a.lastMs + 1
	}
	a.lastMs = now
	return now
}

// boundJSON marshals v and truncates to the audit bound with a marker.
func boundJSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"unserializable"}`
	}
	if len(b) <= auditBound {
		return string(b)
	}
	return string(b[:auditBound]) + `…<truncated>`
}

// AuditRow is the wire shape of one audit row (admin query surface).
type AuditRow struct {
	ID        string `json:"id"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Before    string `json:"before,omitempty"`
	After     string `json:"after,omitempty"`
	SourceIP  string `json:"source_ip"`
	CreatedAt int64  `json:"created_at"`
}

// List queries the audit log (admin surface; newest first). org non-empty
// is the org-bound read (finding 3): one tenant's rows only, via
// ListAuditOrg; "" is the instance plane — the whole stream, unchanged.
func (a *AuditWriter) List(ctx context.Context, org string, limit, offset int64) ([]AuditRow, error) {
	var rows []dbqueries.AuditLog
	var err error
	if org != "" {
		rows, err = a.w.ListAuditOrg(ctx, org, limit, offset)
	} else {
		rows, err = a.w.ListAudit(ctx, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	out := make([]AuditRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, AuditRow{
			ID: r.ID, Actor: r.Actor, Action: r.Action, Target: r.Target,
			Before: r.OldValue, After: r.NewValue, SourceIP: r.SourceIp, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// Prune deletes audit rows older than the retention window (spec 09
// retention.audit_days, default 180) and reports how many went. Best-effort
// like every audit path: a prune failure logs loudly, never fails the
// caller's sweep. Called from the serve retention tick.
func (a *AuditWriter) Prune(ctx context.Context, days int) int64 {
	if days <= 0 {
		days = DefaultAuditDays
	}
	cutoff := Now().AddDate(0, 0, -days).UnixMilli()
	n, err := a.w.PruneAuditBefore(ctx, cutoff)
	if err != nil {
		a.log.Error("audit: prune failed", "err", err.Error())
		return 0
	}
	if n > 0 {
		a.log.Info("audit: pruned rows past retention", "days", days, "rows", n)
	}
	return n
}

// DefaultAuditDays is the audit retention window when retention.yaml does
// not set audit_days (spec 09 defaults).
const DefaultAuditDays = 180

// SourceIP extracts the host part of RemoteAddr (no port in audit
// rows). SplitHostPort understands bracketed IPv6 peers
// ("[2001:db8::1]:4444" → "2001:db8::1"); a bare host without a port
// is returned unchanged (add-tls: the trusted-proxy chain needs a
// parseable IP, and a leading bracket broke net.ParseIP for IPv6
// proxies).
func SourceIP(remoteAddr string) string {
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return host
	}
	return remoteAddr
}
