// Package server wires the HTTP API (v1 paths are canonical, spec 02):
//
//	POST /api/v1/projects/{p}/testruns                 create testRun (external_ref required)
//	POST /api/v1/projects/{p}/testruns/{l}/uploads     zip | multipart (live transports)
//	POST /api/v1/projects/{p}/testruns/{l}/results     one/many result JSONs (live)
//	POST /api/v1/projects/{p}/testruns/{l}/finish      explicit finish
//	POST /api/v1/projects/{p}/testruns/{l}/close       finished → closed
//	DELETE /api/v1/projects/{p}/testruns/{l}/storage   manual delete (disk hygiene, M0)
//	POST /api/v1/projects/{p}/uploads                  batch; auto-resolve testRun by ref; auto-finish unless ?live=1
//	GET  /api/v1/uploads/{id}                          batch status (per-file results)
//	GET  /api/v1/health                                liveness + disk alarm state
//	GET  /files/{ref…}                                 storage read path (this spec's serving contract)
//
// Auth (project-scoped ingest keys) is spec 08 and lands with that change.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/links"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/orgs"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/tracker"
	"github.com/burgdev/testorama/internal/triage"
)

// Server owns the HTTP surface.
type Server struct {
	cfg   *config.Config
	db    *db.DB
	store storage.Storage
	// blobs is the ledger-aware write over store: every content-addressed
	// landing in the server (tus, comment attachments, space icons) asks
	// the blobs ledger through it and never probes presence (openspec
	// fix-storage-trust-registered-blobs).
	blobs      *blobstore.Door
	svc        *ingest.Service
	checker    *ops.Checker
	log        *slog.Logger
	mux        *http.ServeMux
	q          *query.Service       // read API (spec 04)
	vstore     *query.VirtualStore  // virtual-project store (add-virtual-projects)
	vcache     *virtualCache        // its TTL memo (middleware + seam + SSE fan)
	standing   *standingCache       // ONE per-user boundary cache: query + triage + virtual resolvers share it
	lv         *live.Manager        // SSE stream + finisher (spec 05)
	versions   *apiversion.Registry // dated-version registry (spec 10)
	apiDefault string               // project-default version ("" = latest)

	// Auth & config-ops (specs 08/09) - wired in middleware_auth.go.
	authmw         *auth.Middleware    // the ONLY scope-check point
	keys           *auth.KeyStore      // nil in none mode
	users          *auth.UserStore     // user/group/role store (add-user-management)
	sessions       *auth.SessionStore  // nil in none mode (login plane)
	browser        browserAuth         // UI-origin allowlist + bearer-mode opt-in (add-security-gates 8.10/8.11)
	loginLimiter   *auth.IPRateLimiter // per-IP login cap (mount-public route)
	orgLimiter     *auth.IPRateLimiter // per-org-hint login cap (slice 2 no-enumeration)
	accountLimiter *auth.IPRateLimiter // per-ACCOUNT login cap: IP rotation cannot reset the brute-force budget (fail-open at map cap — fix-b4-musts B4-01)
	// knownGood is the login plane's proven-(account, ip-prefix) memory
	// (fix-b4-musts B4-01): a successful login records the pair, and the
	// pair is exempt from the ACCOUNT-side block — the targeted-lockout
	// defence. Bounded + TTL'd (routes_users.go).
	knownGoodMu sync.Mutex
	knownGood   map[string]time.Time
	settings    *config.Settings  // runtime settings (secret write-only)
	audit       *auth.AuditWriter // append-only audit log
	cfgMgr      *config.Manager   // config precedence + hot reload (optional)
	decl        declaredState     // the projects.yaml plane's standing (add-projects-as-config)
	trust       *auth.ProxyTrust  // trusted-proxy client-IP resolution (add-tls; nil = XFF never honored)

	// contentPlane (add-security-gates 8.14): the user-content domain
	// state — the registrable host, the derived signing key, the app-origin
	// set for the content-plane CORS handshake. domain "" = OFF.
	content contentPlane

	// Template vars + run links (add-link-templates) - vars bind the
	// settings DB (editable) with deployment locks winning; run links
	// layer links.yaml (locked) over API-managed link_templates rows.
	vars       *config.Vars
	runLinksFn func() []map[string]any

	// Triage/defects (spec 12, add-triage-defect) - wired below.
	tri        *triage.Service  // queue/defects/mutes domain
	triConsume *triage.Consumer // outbox tailer: match-on-ingest
	linksFn    func() []triage.LinkTemplate

	// Typed external links (add-defect-typed-links): the GENERIC
	// store (defect + testcase owners) + the org-wide link_types
	// registry — wired in routes_extlinks.go.
	extLinks *links.Service

	// Tracker integrations (add-tracker-integrations) - wired in
	// routes_tracker.go: layered defs (trackers.yaml locked + API rows),
	// the async job plane, webhooks. Secrets never cross the API.
	trkStore *tracker.Store
	// trkTokenHosts remembers every token-holding tracker def's last
	// base host (name → host) for the session — the recreate-bypass
	// tombstone (fix-b4-musts; fix-b4-23 note: the FRIENDLY FRONT only,
	// not the authority — the declared-host binding in tracker store's
	// ResolveSecrets survives restarts; this memory does not, by
	// design).
	trkTokenHosts sync.Map
	trk           *tracker.Plane

	// Observability (spec 11, add-observability) - wired in routes_obs.go.
	metrics       *obs.Metrics        // nil only in bare-constructor tests
	scrapeDigest  []byte              // sha256 of TESTORAMA_METRICS_TOKEN (nil = unset)
	scrapeLimiter *auth.IPRateLimiter // pre-auth per-IP cap for /metrics (outside the auth middleware)

	// originGate is the mode-none Host/Origin gate (fix-b4-musts
	// B4-04): nil outside auth mode none. Mounted in Handler() OUTSIDE
	// auth so every surface (API, /files, /mcp, static, /metrics) sits
	// behind it — the DNS-rebinding answer for the mode's anonymous
	// admin principal.
	originGate *auth.OriginGate

	// Report viewer (spec 06, add-reports) - wired in routes_reports.go.
	reports *reports.Synthesizer

	// Jobs registry (spec 09, add-storage-ops) - started in startJobs when
	// the role set includes worker; nil on api-only processes.
	jobs *ops.Registry

	// tus resumable-upload plane (add-tus-uploads) - wired in tus.go;
	// nil when staging construction failed (patterns answer 503).
	tus *tusPlane

	// State snapshots (add-state-snapshots) - wired in routes_snapshot.go;
	// the debounced job rides the ops registry (EnsureJob lane).
	snap *snapshotPlane

	// Remote imports (add-remote-import) - wired in routes_remoteimport.go:
	// job state + the per-import jobs-registry lane.
	imports *importsPlane

	// Plugin plane (add-plugin-system slice 2b) - constructed and mounted
	// in initPlugins (routes_plugin.go); nil only in hand-built tests that
	// bypass NewWithOptions. [FLAGGED shared-wiring mount: 1 field + 1 call]
	plugins *pluginPlane

	// Notification plane (add-notifications) - constructed and mounted in
	// routesNotify (routes_notify.go); the router rides the jobs registry
	// (registerNotifyJob). [FLAGGED shared-wiring mount: 1 field + 2 calls]
	notify *notifyPlane

	// Schedule plane (add-scheduling) - constructed and mounted in
	// routesSchedules (routes_schedules.go); the tick rides the jobs
	// registry (registerScheduleJob). [FLAGGED shared-wiring mount:
	// 1 field + 2 calls]
	schedules *schedulePlane

	// Org plane (openspec add-orgs-tenancy slice 3) - constructed in
	// NewWithOptions, mounted in routesOrgs (routes_orgs.go): the root
	// org CRUD, the slug laws and the org settings tier.
	// [FLAGGED shared-wiring mount: 1 field + 1 init + 1 call]
	orgs *orgs.Store

	// Org URL routing (openspec add-orgs-tenancy slice 4) - the
	// instance-level host/path org grammar (middleware_orgurl.go):
	// {label}.{suffix} hosts and {prefix}/{slug} paths resolve their org
	// before auth (stale labels 301, misses 404, foreign credentials
	// 404 no-leak); both knobs off = the single-org no-op. Boot-time
	// config (TESTORAMA_ORG_HOST_SUFFIX / TESTORAMA_ORG_PATH_PREFIX).
	// [FLAGGED shared-wiring mount: 1 field + 1 init + Handler chain]
	orgRoutes orgRouting

	// Hosted MCP endpoint (add-mcp-remote) - constructed and mounted in
	// routesMCP (routes_mcp.go): the streamable-http transport over the
	// shared tool assembly, gated by the auth-middleware probe at the
	// mount. [FLAGGED shared-wiring mount: 1 field + 1 call]
	mcp *mcpPlane

	// Analytics + error tracking (openspec add-pluggable-analytics): the
	// generic proxy/injection plane built in initAnalytics
	// (routes_analytics.go); provider adapters live in the compiled-in
	// plugin (internal/plugins/analytics). The zero plane (provider
	// "none", empty DSN) is fully inert - zero outbound requests.
	// [FLAGGED shared-wiring mount: 1 field + 1 init + Handler wrap]
	analytics *analyticsPlane

	// OIDC single sign-on (add-mcp-oidc) - the RP built in initAuth
	// when the operator configured an issuer (nil = OFF); the handlers
	// live in routes_oidc.go, the /mcp cookie lane reads its session
	// cookie. [FLAGGED shared-wiring mount: 1 field + 1 call + init]
	oidc *auth.OIDCProvider

	// opt carries construction options to initAuth (IP rate override).
	opt Options

	// jsDet is the JS detector authoring port (openspec add-js-detector-
	// runtime task 9, Zone D — routes_detectors.go): the domain's
	// implementation of jsdetector.Service, wired by serve.go through
	// SetJSDetectorService; nil = the unwired fallback (the switched-off
	// shape). [FLAGGED shared-wiring mount: 1 field — the contracts lane]
	jsDet jsdetector.Service

	// Lifecycle (add-review-hygiene task 1): baseCtx is the parent of
	// every default-context background plane (live tailer, triage
	// consumer, tracker plane, jobs registry); stop cancels it. Tests
	// that pass an explicit Options.*Ctx keep owning that loop directly.
	baseCtx   context.Context
	stop      context.CancelFunc
	closeOnce sync.Once

	// The derived lifecycles of the three caller-context planes
	// (add-full-server-close R-F3, Q-E5): the jobs registry (Options.JobsCtx),
	// the triage consumer (TriageCtx) and the tracker plane (TrackerCtx)
	// each run on a context lifecycleCtx derives from the caller's AND the
	// server's own — whichever ends first ends the plane, and no plane
	// keeps a caller-owned lifetime past Close. The contexts are kept for
	// the pins to read; the releases are kept because the three loops have
	// no done channel to release their own derivation, so Close calls them
	// after its waits: the AfterFunc registration dropped and the child
	// cancelled synchronously, the three are reliably done when Close
	// returns (a closed server holds nothing). One release per non-nil
	// context, in construction order.
	jobsLifecycle    context.Context
	triageLifecycle  context.Context
	trackerLifecycle context.Context
	loopReleases     []func()

	// The detached ingests (openspec add-storage-backpressure, design
	// section 3): an ACCEPTED batch outlives its request on a context tied
	// to baseCtx under the batch budget; each is counted on ingestWG. Close
	// first waits for them within its shutdown grace (ingestGrace), before it
	// ends baseCtx, then again (at most ingestCloseWait) after the tus drain —
	// a plane that writes to the database, like the tus pool.
	ingestWG     ingestGroup
	ingestBudget time.Duration // [ingest] batch_timeout
	storageRetry time.Duration // the gate's inflight_wait, the Retry-After of a storage-slow answer
	// The error writer's minute for the cold storage line (openspec
	// fix-cold-read-503, R5): at most one ERROR line a minute per process,
	// with the cause. The ingest's slowWarnState is the precedent.
	coldLine minuteGate

	// The access recorder (openspec add-access-aware-retention, design
	// §2.4): one per process, the in-memory touched set of the last reads
	// (runs, blobs, packs) landed by its cadence flush and its close
	// flush. THE FIFTH WRITING PLANE: Close waits for its final flush (at
	// most accessFlushWait), the tus pool's and the ingests' precedent; a
	// plane on the server's OWN lifecycle (baseCtx — no caller's context).
	// The stamping call sites are a closed list (routes_* handlers); nil
	// in hand-built test servers, and every stamp then lands nothing.
	access *ops.AccessRecorder
}

// New builds the server and its routes. checker may be nil (disk cap off).
func New(cfg *config.Config, d *db.DB, st storage.Storage, svc *ingest.Service, checker *ops.Checker) *Server {
	return NewWithOptions(cfg, d, st, svc, checker, Options{})
}

// NewWithOptions is the full constructor: Options wires the config manager
// (hot reload); zero Options keep the historical New() behavior.
func NewWithOptions(cfg *config.Config, d *db.DB, st storage.Storage, svc *ingest.Service,
	checker *ops.Checker, opts Options) *Server {
	// Product-plane metrics (spec 11): one registry for the whole server;
	// the store is metered through the same instance so every storage op
	// lands in testorama_storage_ops_total.
	metrics := obs.NewMetrics(d, cfg.MetricsMaxSeries)
	backend := storageScheme(cfg.StorageURL)
	if backend != "" {
		st = obs.NewMeteredStore(st, backend, metrics)
	}
	// The cold root's operations count in the same series under cold-fs or
	// cold-s3 (add-cold-storage-tier, design §8). It reports nothing to the
	// S3 wire plane: a cold store is slow on purpose.
	if cold := storage.ColdOf(st); cold != nil {
		cold.Meter(func(inner storage.Storage) storage.Storage {
			return obs.NewMeteredStore(inner, "cold-"+cold.Backend(), metrics)
		})
	}
	svc.AttachMetrics(metrics, backend)
	// STORAGE BACKPRESSURE (openspec add-storage-backpressure, design
	// sections 1, 3 and 4), wired here so every construction (the full
	// server, the serverless flavor) carries it: the storage's write gate
	// admits the ingest's batches (the reservation before the transaction;
	// nil for the fs backend — every batch admitted), the S3 wire plane
	// reports to the metrics, the p95 WARN reads its threshold off the
	// backend's settings, and an accepted batch outlives its request under
	// the configured budget.
	gate := storage.GateOf(st)
	svc.SetAdmission(gate)
	obs.WireStorageMetrics(st, metrics)
	metrics.SetStorageSlowThreshold(storage.SlowP95MSOf(st))
	// THE VERIFYING READ (openspec fix-storage-trust-registered-blobs,
	// design §4): the server wraps its store ONCE, outside the metered
	// store — every reader below (the synthesizer, the attachment and
	// artifact routes, tus, the comment attachment route, the icon route)
	// reads through it, and a blob read that is evidence of a bad object
	// flags the ledger row. The ledger-aware door is built over the final
	// store; nothing probes presence on a write path.
	st = blobstore.NewReader(st, d)
	warnColdUnavailable(d, st, slog.Default())
	s := &Server{cfg: cfg, db: d, store: st, blobs: blobstore.NewDoor(st, d), svc: svc, checker: checker,
		log: slog.Default(), mux: http.NewServeMux(), opt: opts,
		metrics: metrics}
	s.ingestBudget = cfg.IngestBatchTimeout
	if s.ingestBudget <= 0 {
		s.ingestBudget = ingest.DefaultBatchTimeout // a hand-built Config (tests, embedders)
	}
	s.storageRetry = storage.DefaultInflightWait
	if gate != nil && gate.Wait() > 0 {
		s.storageRetry = gate.Wait()
	}
	// Lifecycle base (add-review-hygiene task 1): planes started without
	// an explicit Options context derive from this cancelable context so
	// Close() stops them - the server owns its loops' lifetime, not the
	// test harness's cleanup ordering.
	s.baseCtx, s.stop = context.WithCancel(context.Background())
	// THE ACCESS RECORDER (openspec add-access-aware-retention, design
	// §2.4): one per process, its cadence loop a plane on the server's
	// OWN lifecycle (baseCtx — no caller's context; Close ends it and
	// waits, bounded, for the final flush — the fifth writing plane).
	// The stamping call sites are the closed list of design §2.2 (the
	// run-scoped GET family, the byte planes); everything else — the
	// sweep's probes, the rebuild, the jobs, the health checks, the
	// export/import planes, the computed path — never stamps.
	s.access = ops.NewAccessRecorder(d, ops.AccessOptions{Log: slog.Default()})
	s.access.Start(s.baseCtx)
	if cfg.MetricsToken != "" {
		s.scrapeDigest = auth.DigestToken(cfg.MetricsToken)
	}
	// Trusted proxies (add-tls): client-IP resolution for the pre-auth
	// limiter and audit rows. Config validates the CIDR list at boot; a
	// hand-built Config that slips through fails CLOSED here (trust off,
	// one loud line) rather than booting with a half-parsed list. The
	// object is ALWAYS live (empty = trust nothing) so the reload hook
	// can hot-swap the list into the one pointer the middleware holds.
	trust, terr := auth.NewProxyTrust(cfg.TrustedProxies)
	switch {
	case terr != nil:
		slog.Error("trusted proxies invalid; X-Forwarded-For stays untrusted", "err", terr.Error())
		trust = &auth.ProxyTrust{}
	case trust == nil:
		trust = &auth.ProxyTrust{} // empty list: same no-trust behavior, but swappable
	}
	s.trust = trust
	// Browser auth modes (add-security-gates 8.10/8.11): the UI-origin
	// allowlist (strict Origin check + credentialed CORS) and the
	// cross-site bearer-mode opt-in. Parsed BEFORE initAuth — the auth
	// middleware consumes the same list; a wildcard or malformed origin
	// REFUSES TO START here (panics, naming the setting).
	s.browser = parseBrowserAuth(os.Getenv)
	if s.browser.bearerMode {
		s.log.Warn("auth: cross-site bearer mode is ON (TESTORAMA_BEARER_MODE) — the weaker option: " +
			"the SPA holds the session token in memory only (re-login after every reload) and the session " +
			"idles out quickly; prefer same-origin, or same-site split with TESTORAMA_UI_ORIGINS")
	}
	// User-content domain (add-security-gates 8.14): the separate
	// registrable host for HTML/SVG attachment + raw-file bytes. Parsed
	// from the CONFIG (validated at boot — env or testorama.toml), with
	// the same UI-origin list feeding its CORS handshake. An unset key
	// pepper means an ephemeral signing key (warned inside).
	s.content = newContentPlane(cfg, s.browser.list, s.log)
	// /metrics lives outside the auth middleware (Prometheus convention,
	// non-/api/v1 path), so the middleware's pre-auth per-IP limiter cannot
	// cover it - the scrape handler runs its own bucket (routes_obs.go).
	s.scrapeLimiter = auth.NewIPRateLimiter(scrapePerMin)
	s.audit = auth.NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind))
	s.audit.AttachMetrics(metrics) // spec 11: testorama_audit_actions_total
	// Hide/unhide + resurrection audit bridge (add-deletion-hiding):
	// ingest-side actions (the flag flips, the Option A counter rewrite,
	// the case auto-unhide) land in the same audit_log every other plane
	// writes. [FLAGGED shared-wiring: 5 lines]
	if svc != nil {
		w := s.audit
		svc.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
			w.Record(ctx, auth.AuditEntry{Actor: actor, Action: action, Target: target, Before: before, After: after})
		}
	}
	// Upload-lease grace lockstep (openspec add-upload-lease): the
	// finisher's HeartbeatTimeout IS the lease grace — one inactivity
	// law. Constructors that already set ingest.Options.LeaseGrace
	// (tests pinning a tiny window on both) keep theirs; a defaulted
	// service aligns with the configured timeout here so no wiring site
	// can let the two drift apart.
	if cfg.HeartbeatTimeout > 0 {
		svc.AlignLeaseGrace(cfg.HeartbeatTimeout)
	}
	s.q = query.NewService(d, query.ExportOptions{
		Cap:     cfg.ExportCapRows,
		TTL:     cfg.ExportJobTTL,
		MaxJobs: cfg.MaxExportJobs,
		// Same lockstep on the read side: the derived uploading flag on
		// the runs rows uses the same window the finisher does.
		LeaseGrace: cfg.HeartbeatTimeout,
	})
	// Virtual projects (add-virtual-projects): the store + cache exist in
	// every mode; the resolvers wire in routes() (routesQuery) and
	// middleware_auth.go. [FLAGGED shared-wiring: 3 fields + 2 init lines]
	s.vstore = query.NewVirtualStore(d)
	s.vcache = &virtualCache{entries: map[string]*virtualEntry{}}
	s.standing = &standingCache{entries: map[string]*standingEntry{}}
	s.reports = reports.NewSynthesizer(d, st)
	s.lv = live.New(d, live.Options{
		PollInterval:     cfg.SSEPollInterval,
		Window:           cfg.EventWindow,
		HeartbeatTimeout: cfg.HeartbeatTimeout,
		SweepInterval:    cfg.SweepInterval,
		Notify:           cfg.SSENotify, // add-serverless-deploy task 3 [FLAGGED shared-wiring: 1 line]
		Metrics:          metrics,
	})
	s.lv.Start(s.baseCtx)
	s.cfgMgr = opts.Manager
	if opts.Manager != nil {
		// The projects.yaml application rides every successful reload
		// (add-projects-as-config design §4): the hook runs the
		// changed-guard + application beside the rejected-reload alarm
		// hook below. A refusal lands its records (audit row, alarm,
		// projects_error) and stands; the declarations of the last
		// applied snapshot stand with it.
		opts.Manager.OnReload(s.declaredReloadHook)
	}
	if opts.Manager != nil {
		// Rejected-reload ops alarm (spec 09): the event_outbox entry makes
		// the rejection visible on the SSE stream / webhook replay - the
		// audit row alone is invisible to dashboards. Registered on the
		// MANAGER so one emission point covers watcher-triggered and
		// API-triggered reloads alike (no double events).
		opts.Manager.OnReload(func(old, fresh *config.Snapshot) {
			if fresh.Err == nil {
				// trusted_proxies is a HOT knob (add-tls): the live trust
				// object follows the fresh snapshot, so limiter buckets
				// and audit rows key on the new list without a restart.
				// Replace revalidates and keeps the OLD list (loud line)
				// on a bad one - the same fail-closed posture as boot.
				if rerr := s.trust.Replace(fresh.Eff.TrustedProxies); rerr != nil {
					s.log.Error("config: trusted_proxies rejected on reload; keeping last-good list",
						"err", rerr.Error())
				}
				return
			}
			actx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			live.EmitAlarm(actx, s.db, s.log, "config.reload_rejected",
				map[string]any{"error": fresh.Err.Error(), "kept": "last-good"})
		})
	}
	s.initAuth()
	// Push-time space resolution (openspec add-push-space-default): the
	// server injects the identity→spaces lookup from the auth store into
	// the ingest service — ingest stays auth-free, the law lives there.
	// [FLAGGED shared-wiring: 1 closure on the shared svc]
	if s.users != nil {
		svc.SpaceMemberships = func(ctx context.Context, org, userID string) ([]ingest.SpaceRef, error) {
			rows, err := s.users.UserSpaces(ctx, org, userID)
			if err != nil {
				return nil, err
			}
			refs := make([]ingest.SpaceRef, 0, len(rows))
			for _, sp := range rows {
				refs = append(refs, ingest.SpaceRef{ID: sp.ID, Slug: sp.Slug, Name: sp.Name})
			}
			return refs, nil
		}
	}
	// Org plane (add-orgs-tenancy slice 3): one store for the root CRUD,
	// the slug laws and the org settings tier (shares the DB).
	s.orgs = orgs.NewStore(d)
	// Org URL routing (add-orgs-tenancy slice 4): the parsed host/path
	// grammar the middleware chain consumes.
	s.orgRoutes = newOrgRouting(cfg.OrgHostSuffix, cfg.OrgPathPrefix)
	// Template vars + run link templates (add-link-templates): a broken
	// TESTORAMA_VARS_FILE disables the locked layer loudly (payload
	// carries the error) - the editable surface keeps serving.
	s.vars = config.NewVars(d, os.Getenv, s.settingsAuditHook)
	s.runLinksFn = s.buildRunLinksFn(opts)
	s.initTriage(opts)
	s.initTracker(opts)
	s.initVersioning()
	s.initTus()
	s.initSnapshot()
	s.imports = &importsPlane{jobs: map[string]*importState{}}
	s.initPlugins() // add-plugin-system 2b [FLAGGED mount line]
	// Analytics + errors (add-pluggable-analytics): resolves the
	// provider adapters, the <head> injection, the CSP merge and the
	// Sentry-compatible SDK BEFORE routes() (the shell handlers read the
	// precomputed tags/CSP) and before anything logs through s.log at
	// error level (the bridge is live from here on).
	s.initAnalytics() // add-pluggable-analytics [FLAGGED mount line]
	// NOTE (add-spaces fix): initAuth() ALREADY built the user-management
	// stores (unconditionally, before the none-mode branch) and bound the
	// SAME UserStore instance into the SessionStore. The second
	// initUserManagement() call that used to live here REPLACED s.users
	// with a fresh instance - admin role writes then invalidated a store
	// the session middleware never read, so login principals stayed stale
	// for the cache TTL (a post-login role change had no effect for up to
	// 15s). One store per process, sessions included.
	s.routes()
	// Job registry (spec 09): worker-role processes own the recurring
	// maintenance behind DB leases (jobs.go). Tests control the loop's
	// lifetime via Options.JobsCtx like TriageCtx.
	if config.RunsJobs(s.cfg.Roles) {
		// The registry's lifecycle derives through the one helper
		// (add-full-server-close R-F3, Q-E5): the caller's JobsCtx (nil =
		// Background) AND the server's own, so a supplied context ends on
		// Close too; the remote-imports plane and the register* lanes below
		// ride the same derived context.
		jobsCtx, jobsRelease := s.lifecycleCtx(opts.JobsCtx)
		s.jobsLifecycle = jobsCtx
		s.loopReleases = append(s.loopReleases, jobsRelease)
		s.jobs = s.startJobs(jobsCtx)
		// Message/trace dictionary GC (run-9 LOW, fix-audit-run9): the
		// global dictionaries reclaim orphans hourly behind the lease.
		s.registerTextDictGC(jobsCtx) // fix-audit-run9 [FLAGGED shared-wiring: jobs lane]
		// Staged-upload expiration rides the same registry (hourly sweep,
		// default 24h TTL - tus.go). EnsureJob is the post-Start lane: the
		// ops package's static table belongs to a parallel slice.
		s.registerTusJanitor(jobsCtx)
		// Debounced state-snapshot writer (add-state-snapshots): same
		// EnsureJob lane, DB lease = single writer across worker processes.
		s.registerSnapshotJob(jobsCtx)
		// Notification router + daily digest flush (add-notifications): same
		// EnsureJob lane; the lease keeps the outbox tail single-writer.
		s.registerNotifyJob(jobsCtx) // add-notifications [FLAGGED shared-wiring: jobs lane]
		// Scheduler tick (add-scheduling): same EnsureJob lane - the DB
		// lease keeps firing single-writer across worker processes.
		s.registerScheduleJob(jobsCtx) // add-scheduling [FLAGGED shared-wiring: jobs lane]
		// Remote imports (add-remote-import): the plane's registry parent
		// context (per-import jobs are ensured at request time).
		s.imports.ctx = jobsCtx
	}
	return s
}

// initTriage builds the triage domain + the outbox-consumer matcher loop
// and starts it on a context DERIVED from the caller's (Options.TriageCtx;
// Background in production) and the server's own lifecycle: the caller's
// cancel ends the loop deterministically (tests' restart scenarios), and
// so does Close, which never cancels the caller's context itself.
func (s *Server) initTriage(opts Options) {
	settings := opts.Triage
	if settings == nil {
		st, err := triage.LoadSettings(s.cfg.ConfigDir)
		if err != nil {
			s.log.Error("triage: settings invalid; conservative defaults kept", "err", err.Error())
			st = triage.DefaultSettings()
		}
		settings = &st
	}
	s.tri = triage.NewService(s.db, *settings)
	// add-js-detector-runtime task 6 [FLAGGED shared-wiring: 1 hook — the
	// authorship ACL reads the actor's effective access FRESH from the store
	// (jsacl.go): the same resolver the visibility plane uses, uncached —
	// the activation re-check depends on it.
	s.tri.JSAuthorAccess = s.users.EffectiveAccess
	// add-js-detector-runtime [FLAGGED shared-wiring: 1 call — THE SEAM. The
	// triage service implements the authoring port (jsdetector_service.go:
	// the eight verbs beside jsacl.go's Authorship and the switch); this is
	// the one line that makes the routes consume the REAL domain instead of
	// the unwired fallback (routes_detectors.go). Nil restores the fallback —
	// the pre-wiring guard's shape (TestJSDetectorUnwiredFallback).
	s.SetJSDetectorService(s.tri)
	s.extLinks = links.NewService(s.db)
	// DATA BUG B1 (add-defect-view-refactoring): wire the triage
	// matcher onto the ingest result-insert path — a failure matching an
	// existing defect stamps test_results.defect_id + records the
	// occurrence in the SAME transaction as the insert (the async
	// consumer stays as the suggestion-tier engine + safety net).
	s.svc.AttachDefectMatcher(s.tri)
	// Allure categories import (openspec add-categories-import): the
	// ingest hook hands the batch's stored raw categories files to the
	// triage seeder post-commit (best-effort, never fails the import).
	// [FLAGGED shared-wiring: 1 line]
	s.svc.AttachCategoriesSeeder(s.tri)
	// add-resolution-policies: a CONFIGURED triage.yaml verify window
	// maps to the global quietWindow policy once (an admin-set row always
	// wins). Unconfigured deployments answer the new default.
	if err := s.tri.SeedGlobalResolutionFromConfig(context.Background()); err != nil {
		s.log.Warn("triage: resolution policy seed failed", "err", err.Error())
	}
	// add-triage-fingerprint-scope: CONFIGURED triage.yaml fingerprint
	// knobs (case_scoped / signature_anchor) map onto the global
	// triage.fingerprint row once, the same law — restarts never flip
	// the formula back and forth, and admins edit the row at runtime.
	if err := s.tri.SeedGlobalFingerprintFromConfig(context.Background()); err != nil {
		s.log.Warn("triage: fingerprint policy seed failed", "err", err.Error())
	}
	// add-triage-fingerprint-scope (fix round MUST-3): the formula stamp
	// — a FRESH database (no defects yet) is marked v2-aligned at first
	// boot; an UPGRADED database (defects exist, no stamp) warns on EVERY
	// boot, naming the completion command, until `testorama admin
	// fingerprint-recompute` runs (the pass stamps the row) — the silent
	// v1→v2 over-split the flip law forbids stays loud in the boot log.
	if err := s.tri.StampFingerprintFormula(context.Background()); err != nil {
		s.log.Warn("triage: fingerprint formula stamp failed", "err", err.Error())
	}
	audit := s.audit
	s.tri.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
		audit.Record(ctx, auth.AuditEntry{Actor: actor, Action: action, Target: target, Before: before, After: after})
	}
	s.triConsume = triage.NewConsumer(s.db, s.tri, *settings)
	// The consumer's lifecycle derives through the one helper
	// (add-full-server-close R-F3, Q-E5): the caller's TriageCtx (nil =
	// Background) AND the server's own, whichever ends first.
	runCtx, release := s.lifecycleCtx(opts.TriageCtx)
	s.triageLifecycle = runCtx
	s.loopReleases = append(s.loopReleases, release)
	s.triConsume.Start(runCtx)
	s.linksFn = s.buildLinksFn(opts)
}

// buildLinksFn resolves prefill-link templates: hot through the config
// manager when wired (links.yaml reloads live), else read once from the
// config dir at startup.
func (s *Server) buildLinksFn(opts Options) func() []triage.LinkTemplate {
	if opts.Manager != nil {
		return func() []triage.LinkTemplate {
			snap := opts.Manager.Current()
			if snap == nil || snap.Dir == nil {
				return nil
			}
			t, err := triage.ParseTemplates(snap.Dir.Links)
			if err != nil {
				s.log.Warn("links.yaml invalid", "err", err.Error())
				return nil
			}
			return t
		}
	}
	if s.cfg.ConfigDir == "" {
		return func() []triage.LinkTemplate { return nil }
	}
	t, err := triage.LoadLinksFile(s.cfg.ConfigDir + "/links.yaml")
	if err != nil {
		s.log.Warn("links.yaml unreadable", "err", err.Error())
	}
	return func() []triage.LinkTemplate { return t }
}

func (s *Server) linkTemplates() []triage.LinkTemplate {
	if s.linksFn == nil {
		return nil
	}
	return s.linksFn()
}

// initTracker wires the tracker plane (add-tracker-integrations): the
// store resolves trackers.yaml (locked layer, secrets live there or in
// TESTORAMA_TRACKER_*; never in the DB), the plane runs the outbox tailer
// + job worker on a context derived from the caller's (Options.TrackerCtx)
// and the server's own - mirroring the triage consumer (every process
// tails; effects are idempotent/deduped).
func (s *Server) initTracker(opts Options) {
	s.trkStore = tracker.NewStore(s.db, s.buildTrackersFileFn(opts), os.Getenv)
	audit := s.audit
	s.trk = tracker.NewPlane(s.db, s.tri, s.trkStore, tracker.PlaneOptions{
		Vars:              func(ctx context.Context) map[string]string { return s.vars.Effective(ctx) },
		BaseURL:           s.cfg.BaseURL,
		Poll:              opts.TrackerPoll,
		AllowPrivateHosts: s.cfg.Trackers.AllowPrivateHosts, // operator egress allowlist (B4-02); the guard itself is always on
		Audit: func(ctx context.Context, actor, action, target string, before, after any) {
			audit.Record(ctx, auth.AuditEntry{Actor: actor, Action: action, Target: target,
				Before: before, After: after})
		},
	})
	// The plane's lifecycle derives through the one helper
	// (add-full-server-close R-F3, Q-E5): the caller's TrackerCtx (nil =
	// Background) AND the server's own, whichever ends first.
	runCtx, release := s.lifecycleCtx(opts.TrackerCtx)
	s.trackerLifecycle = runCtx
	s.loopReleases = append(s.loopReleases, release)
	s.trk.Start(runCtx)
}

// buildTrackersFileFn resolves trackers.yaml: hot through the config
// manager when wired, else a live read from the config dir per call
// (config-surface reads are rare; the file stays reloadable either way).
func (s *Server) buildTrackersFileFn(opts Options) func() []map[string]any {
	if opts.Manager != nil {
		return func() []map[string]any {
			snap := opts.Manager.Current()
			if snap == nil || snap.Dir == nil {
				return nil
			}
			return snap.Dir.Trackers
		}
	}
	if s.cfg.ConfigDir == "" {
		return nil
	}
	return func() []map[string]any {
		raw, err := os.ReadFile(s.cfg.ConfigDir + "/trackers.yaml")
		if err != nil {
			return nil // absent file = no locked layer; unreadable logged by FileErr
		}
		var list []map[string]any
		if err := parseYAMLList(raw, &list); err != nil {
			return nil
		}
		return list
	}
}

// Handler returns the root handler: the whole /api/v1 tree wrapped in the
// version-resolution middleware (spec 10) with the AUTH MIDDLEWARE INSIDE
// it (the version resolver consults the key pin before scopes are
// checked); /files is protected by the same auth layer, unversioned.
// The ORG URL grammar (add-orgs-tenancy slice 4) wraps outside versioning
// — the path seam must strip /o/{org} before either gates on the path
// shape — with the credential cross-check inside auth where the org
// stamp lives.
func (s *Server) Handler() http.Handler {
	// Sentry-compatible panic capture (errors.dsn set, core plane in
	// internal/obs - initialized in cmd main before the server boots):
	// mounted OUTERMOST so middleware panics are covered too; a nil
	// plane keeps the handler untouched (zero-telemetry: no SDK, no
	// wrapper). The security-header baseline (add-security-gates 8.7)
	// wraps OUTERMOST of it, so 5xx/401/403/429 responses carry it too.
	// [FLAGGED shared-wiring mount: 1 wrap each — the security-gates lane]
	// CORS (8.10) sits inside the header baseline but OUTSIDE auth: a
	// preflight carries no credentials and must never meet the 404.
	// The mode-none ORIGIN GATE (fix-b4-musts B4-04) wraps the rest —
	// outside auth/versioning so /mcp, static and /metrics sit behind it
	// too, inside errorsMiddleware so its 421/403s carry the header
	// baseline. orgURL stays OUTSIDE the gate: it consumes the Host
	// (org-subdomain routing) and must not run against a foreign Host.
	// Wire compression (fix-b5-quick B5-05) wraps OUTERMOST of the core
	// plane: one gzip negotiator over API JSON, UI statics and the report
	// viewer, with the judgment's named exclusions (SSE, /files bytes,
	// artifact bodies, the token plane) enforced in middleware_compress.go.
	// [FLAGGED shared-wiring mount: 1 wrap — the fix-b5-quick lane]
	core := s.compressResponses(s.orgURL(s.versioned(s.authed(s.orgCheck(s.mux)))))
	if s.originGate != nil {
		core = s.originGate.Wrap(core)
	}
	return s.securityHeaders(s.contentDomain(s.cors(s.errorsMiddleware(core))))
}

// ingestGroup counts the detached ingests in flight. Not a sync.WaitGroup:
// a request still served after a late HTTP Shutdown may count its batch just
// as the count reaches zero under Close's wait, and a WaitGroup reused before
// that Wait returned panics.
type ingestGroup struct {
	mu   sync.Mutex
	n    int
	done chan struct{} // closed when n falls to zero; nil while n is zero
}

// noIngest is the answer of idle when nothing is in flight.
var noIngest = func() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}()

// Add counts delta more (or fewer) batches in flight.
func (g *ingestGroup) Add(delta int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.n == 0 && delta > 0 {
		g.done = make(chan struct{})
	}
	g.n += delta
	switch {
	case g.n < 0:
		panic("server: negative ingest count")
	case g.n == 0 && g.done != nil:
		close(g.done)
		g.done = nil
	}
}

// Done counts one batch ended.
func (g *ingestGroup) Done() { g.Add(-1) }

// idle returns a channel closed once the count reaches zero: already closed
// when nothing is in flight.
func (g *ingestGroup) idle() <-chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.done == nil {
		return noIngest
	}
	return g.done
}

// Wait returns once the count has reached zero.
func (g *ingestGroup) Wait() { <-g.idle() }

// pluginCloseWait bounds how long Server.Close waits, after the tus pool's
// own tusCloseWait and the detached ingests' ingestCloseWait, for the
// plugin plane to settle (WaitPluginTeardown: the last generation torn
// down, every buffered lifecycle audit row written, every reported detector
// describe booked) and for the analytics forward loop to return, BOTH under
// ONE deadline: the worst case is ingestGrace + tusCloseWait +
// ingestCloseWait + pluginCloseWait + accessFlushWait, 10 s + 5 s + 10 s +
// 10 s + 2 s = 37 s. A healthy Close is far below it (a hostless plane is
// three channel closes). A var (not a const) so the wedged-close pin can run
// fast (the
// tusCloseWait precedent).
var pluginCloseWait = 10 * time.Second

// ingestCloseWait bounds how long Server.Close waits, after the tus pool's
// drain, for the detached ingests to end (add-storage-backpressure): a
// cancelled batch returns at its next request — a wire attempt ends at
// once on its context — so a healthy Close is far below it; the worst case
// is ingestGrace + tusCloseWait + ingestCloseWait + pluginCloseWait +
// accessFlushWait, 10 s + 5 s + 10 s + 10 s + 2 s = 37 s. A var (not a const)
// so the wedged-close pin runs fast.
var ingestCloseWait = 10 * time.Second

// ingestGrace is the shutdown grace (openspec fix-batch-queued-small-1224):
// how long Server.Close lets the detached ingests finish BEFORE it ends the
// server's lifecycle, which cancels them. A batch is detached so that it
// lands when its client has gone, and such a client may never re-send it. A
// fixed bound, the HTTP Shutdown's own ten seconds; no setting. With nothing
// in flight it costs nothing. A var so the pins run fast.
var ingestGrace = 10 * time.Second

// accessFlushWait bounds how long Server.Close waits for the access
// recorder's final flush (add-access-aware-retention, design §2.4 — the
// fifth writing plane, best-effort: a failure past the bound logs and
// proceeds; the lost cadence is the stamp law's stated failure mode).
// A var (not a const) so a wedged-close pin runs fast, the
// ingestCloseWait precedent.
var accessFlushWait = 2 * time.Second

// lifecycleCtx derives a plane's lifecycle context from the caller's
// (nil = Background) AND the server's own: whichever ends first ends the
// plane. THE ONE DERIVATION of every plane that takes a caller's context
// (add-full-server-close R-F3, Q-E5 — the five lines the plugin plane and
// the analytics loop shared since fix-env-planes-close R-E2/R-E3, now
// also the jobs registry, the triage consumer and the tracker plane). The
// child is cancelled, never the caller's own context: a caller that
// reuses it for a second server keeps it. release drops the AfterFunc
// registration and cancels the child — both idempotent, a second call is
// safe — so a plane that observes its own end calls it there, and Close
// calls the ones the three loops hold (loopReleases): a closed server
// holds nothing. The cancel travels INSIDE release, which is what the
// lostcancel check reads as its owner.
func (s *Server) lifecycleCtx(caller context.Context) (ctx context.Context, release func()) {
	parent := caller
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(s.baseCtx, cancel)
	return ctx, func() { stop(); cancel() }
}

// Close stops every background plane the server started. EVERY plane ends
// on the server's own lifecycle (Close), and a plane that takes a caller's
// context (Options.JobsCtx, TriageCtx or TrackerCtx) ALSO ends with that
// context, whichever comes first — no plane keeps a caller-owned lifetime
// past Close. FIRST, while the lifecycle still runs, it waits up to
// ingestGrace for the detached ingests in flight: a batch that ends inside
// the grace ends as with no shutdown; one still running is cancelled with
// the lifecycle, and one Warn line says the grace expired. The planes: the
// live tailer, the tus completion pool and the
// detached ingests (the accepted batches outliving their requests,
// add-storage-backpressure; the server's lifecycle alone: they take no
// caller's context), the access recorder's cadence loop
// (add-access-aware-retention, the stamp flush's ticker; the server's
// lifecycle alone too); the plugin
// plane (its audit and generation drainers, its watchers, the attached
// generation's host and processes) and the analytics forward loop (both
// on JobsCtx); the jobs registry (with the remote-imports plane and the
// job lanes it parents; JobsCtx), the triage consumer (TriageCtx) and the
// tracker plane (TrackerCtx). Close WAITS, bounded, for the planes that
// write to the database: the tus completion pool (at most tusCloseWait),
// then the detached ingests (at most ingestCloseWait), then the plugin
// plane's teardown and the analytics loop together (at most
// pluginCloseWait, one deadline), then the access recorder's final flush
// (at most accessFlushWait, best-effort); past a bound it logs that the
// plane did not settle and proceeds — the worst case, the grace included,
// 10 s + 5 s + 10 s + 10 s + 2 s, 37 s. The jobs registry, the triage
// consumer and
// the tracker plane end at their next tick on the context Close derived
// for them, and Close does not wait for them; it RELEASES every derived
// lifecycle — the AfterFunc registration dropped, the child cancelled
// synchronously, never the caller's own context — so the three are
// reliably done when Close returns. The DB, storage and HTTP mux stay
// owned by their constructors. Idempotent; a second call, or a call after
// the caller cancelled JobsCtx (the plane already settled), returns at
// once. Tests call it before closing the DB (add-review-hygiene task 1:
// closed test DBs used to leave tracker pollers spinning ~forever); a
// server that is never closed keeps its process-exit semantics.
func (s *Server) Close() {
	s.closeOnce.Do(func() {
		// THE SHUTDOWN GRACE: every plane an ingest uses is still running.
		if !waitUntil(s.ingestWG.idle(), time.Now().Add(ingestGrace)) {
			s.log.Warn("ingest: the shutdown grace expired; cancelling the batches still in flight",
				"waited", ingestGrace.String())
		}
		if s.stop != nil {
			s.stop()
		}
		// add-js-detector-runtime task 8 [FLAGGED shared-wiring: 1 call —
		// the JS detector runtime's CPU pool, if the kill switch ever built
		// one, ends with the server (refuses jobs, ends the running ones,
		// lets every warm sandbox child exit).
		if s.tri != nil {
			s.tri.Close()
		}
		// fix-tus-pool-race (review MUST 2) [FLAGGED shared-wiring: surgical
		// Close wait — the only server.go line of the change]: cancelling
		// baseCtx narrows the tus-pool teardown race but does not close it —
		// a worker past finish's entry/pre-promote guards keeps running
		// after Close returned, against a DB the caller is about to close.
		// Wait for the pool to actually FINISH (bounded, so a wedged pool
		// cannot hang shutdown; whatever it holds stays staged for the next
		// boot's recovery pass).
		if done := s.tusPoolDone(); done != nil {
			select {
			case <-done:
			case <-time.After(tusCloseWait):
				s.log.Warn("tus: completion pool did not drain at close; proceeding",
					"waited", tusCloseWait.String())
			}
		}
		// The detached ingests (add-storage-backpressure): one that outlived
		// the grace was cancelled by s.stop() above (its context derives from
		// baseCtx through an AfterFunc) and ends at its next request; Close
		// waits for the count, bounded, the tus pool's precedent — a detached
		// batch still writing against the database the caller is about to
		// close is the race the tus wait closed for its own plane.
		if !waitUntil(s.ingestWG.idle(), time.Now().Add(ingestCloseWait)) {
			s.log.Warn("ingest: a detached batch did not settle at close; proceeding",
				"waited", ingestCloseWait.String())
		}
		// fix-env-planes-close R-E2/R-E3: the plugin plane and the analytics
		// forward loop were cancelled by s.stop() above (each derives its
		// lifecycle from baseCtx through an AfterFunc), and their teardown
		// runs concurrently with the tus drain; the WAITS are sequential,
		// so Close's worst case is their sum (stated on Close).
		// Both wait under ONE bound, a deadline started here and read as the
		// REMAINING time by each wait (a single-shot timer channel would be
		// consumed by the first wait and hang the second on a wedged pair).
		// The plugin plane's buffered audit rows and describe bookings are
		// written by its drainers before planeDone closes, so a database
		// closed right after Close loses none of them.
		deadline := time.Now().Add(pluginCloseWait)
		if ch := s.WaitPluginTeardown(); ch != nil && !waitUntil(ch, deadline) {
			s.log.Warn("plugins: plane did not settle at close; proceeding",
				"waited", pluginCloseWait.String())
		}
		if ch := s.analyticsLoopDone(); ch != nil && !waitUntil(ch, deadline) {
			s.log.Warn("analytics: forward loop did not settle at close; proceeding",
				"waited", pluginCloseWait.String())
		}
		// THE ACCESS RECORDER's final flush (add-access-aware-retention,
		// design §2.4): the fifth writing plane, best-effort under
		// accessFlushWait — the stamps read within the last cadence land
		// before the caller's next teardown step (the DB close); a failure
		// past the bound logs and proceeds, the lost cadence the stamp
		// law's stated failure mode. The cadence loop itself ended with
		// baseCtx (s.stop above) — the flush's wait covers its exit too
		// (one deadline, two waits, the plugin/analytics precedent), so
		// the loop is gone once Close returns.
		if s.access != nil {
			fctx, fcancel := context.WithTimeout(context.Background(), accessFlushWait)
			_ = s.access.Close(fctx)
			fcancel()
		}
		// add-full-server-close R-F3: the three loops (jobs registry, triage
		// consumer, tracker plane) hold no done channel to release their own
		// derivation, so Close does it — the AfterFunc registration dropped and
		// the child cancelled synchronously, which s.stop() above only does "a
		// moment later" (the AfterFunc runs in its own goroutine). Not a wait:
		// the loops end at their next tick (R-F4); the calls are what makes
		// the three derived contexts reliably done when Close returns.
		for _, release := range s.loopReleases {
			release()
		}
	})
}

// waitUntil waits for ch or the deadline, whichever comes first: true
// when ch closed, false at the deadline (at once when it already
// passed: a wait after one that spent the whole bound warns immediately).
func waitUntil(ch <-chan struct{}, deadline time.Time) bool {
	select {
	case <-ch:
		return true
	default:
	}
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-ch:
		return true
	case <-timer.C:
		return false
	}
}

func (s *Server) routes() {
	m := s.mux
	m.HandleFunc("POST /api/v1/projects/{project}/testruns", s.handleTestRunCreate)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/uploads", s.handleTestRunUpload)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/uploads/landed", s.handleLandedHashes) // add-chunked-uploads [FLAGGED shared-wiring mount: resume probe]
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/results", s.handleResultPost)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/finish", s.handleFinish)
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/close", s.handleClose)
	m.HandleFunc("DELETE /api/v1/projects/{project}/testruns/{testRun}/storage", s.handleStorageDelete)
	m.HandleFunc("POST /api/v1/projects/{project}/uploads", s.handleProjectUpload)
	m.HandleFunc("GET /api/v1/uploads/{id}", s.handleBatchStatus)
	m.HandleFunc("GET /api/v1/health", s.handleHealth)
	m.HandleFunc("GET /files/{ref...}", s.handleFiles)
	s.routesQuery(m)
	s.routesLive(m)
	s.routesAdmin(m)
	s.routesStorage(m) // add-storage-analytics-retention [FLAGGED shared-wiring mount: 1 line]
	s.routesTemplates(m)
	s.routesTriage(m)
	s.routesCustom(m)
	s.routesRequirements(m)   // add-requirements-traceability [FLAGGED shared-wiring mount: 1 line]
	s.routesComments(m)       // add-case-collaboration [FLAGGED shared-wiring mount: 1 line]
	s.routesCaseDesc(m)       // fix-case-description-routes [FLAGGED shared-wiring mount: 1 line]
	s.routesResolve(m)        // fix-case-view task 3b [FLAGGED shared-wiring mount: 1 line]
	s.routesSettings(m)       // add-project-properties [FLAGGED shared-wiring mount: 1 line]
	s.routesRepo(m)           // add-project-git-link [FLAGGED shared-wiring mount: 1 line]
	s.routesReportSettings(m) // add-report-settings [FLAGGED shared-wiring mount: 1 line]
	s.routesNotify(m)         // add-notifications [FLAGGED shared-wiring mount: 1 line]
	s.routesSchedules(m)      // add-scheduling [FLAGGED shared-wiring mount: 1 line]
	s.routesTracker(m)
	s.routesExtlinks(m) // add-defect-typed-links [FLAGGED shared-wiring mount: 1 line]
	s.routesObs(m)
	s.routesReports(m)
	s.routesDocuments(m) // add-offline-report task 1 [FLAGGED shared-wiring mount: 1 line]
	s.routesCompare(m)   // add-report-v3 C3 [FLAGGED shared-wiring mount: 1 line]
	s.routesUI(m)
	s.routesMetrics(m)
	s.routesGates(m)  // add-quality-gates [FLAGGED shared-wiring mount: 1 line]
	s.routesBadges(m) // add-ux-overhaul lane G [FLAGGED shared-wiring mount: 1 line]
	s.routesTus(m)
	s.routesSnapshot(m)
	s.routesRemoteImport(m)
	s.routesPlugin(m)          // add-plugin-system 2b [FLAGGED mount line]
	s.routesUsers(m)           // add-user-management [FLAGGED mount line]
	s.routesDashboards(m)      // add-dashboards slice 1 [FLAGGED shared-wiring mount: 1 line]
	s.routesMCP(m)             // add-mcp-remote slice 1 [FLAGGED mount line]
	s.routesOIDC(m)            // add-mcp-oidc [FLAGGED mount line]
	s.routesVirtual(m)         // add-virtual-projects slice 1 [FLAGGED shared-wiring mount: 1 line]
	s.routesHiding(m)          // add-deletion-hiding [FLAGGED shared-wiring mount: 1 line]
	s.routesSpaces(m)          // add-spaces [FLAGGED shared-wiring mount: 1 line]
	s.routesOrgs(m)            // add-orgs-tenancy slice 3 [FLAGGED shared-wiring mount: 1 line]
	s.routesAnalytics(m)       // add-pluggable-analytics [FLAGGED mount line]
	s.routesArtifacts(m)       // add-run-artifacts [FLAGGED shared-wiring mount: 1 line — POST/GET run-artifacts routes; auth table + openapi entries follow the same change]
	s.routesMilestones(m)      // add-analytics-foundations §1/§4 API [FLAGGED shared-wiring mount: 1 line — milestones/property-keys routes; auth table + openapi entries in the same change]
	s.routesGroupingPresets(m) // fix-dashboards-grouping [FLAGGED shared-wiring mount: 1 line — grouping-presets CRUD; auth table + openapi entries in the same change]
	s.routesDetectors(m)       // add-js-detector-runtime task 9 [FLAGGED shared-wiring mount: 1 line — the authoring surface; auth table + openapi entries in the same change]
	s.routesDetectionPolicy(m) // add-policy-picker task 5 [FLAGGED shared-wiring mount: 1 line — the two reads; auth table + openapi entries in the same change]
}

// warnColdUnavailable logs the boot's one ERROR line when rows say cold and
// the cold root is unset or its marker is absent (add-cold-storage-tier,
// design §5.3). It never refuses the start: the hot data and new uploads
// still work.
func warnColdUnavailable(d *db.DB, st storage.Storage, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	anyCold, err := blobledger.AnyCold(ctx, d.Read)
	if err != nil {
		log.Warn("storage: the look for cold rows failed", "err", err.Error())
		return
	}
	if !anyCold {
		return
	}
	cold := storage.ColdOf(st)
	if cold == nil {
		log.Error("storage: rows say cold and storage.cold_url (TESTORAMA_STORAGE_COLD) is unset: reads of those objects fail until it is set again")
		return
	}
	marked, err := cold.HasMarker(ctx)
	if err != nil {
		log.Error("storage: the cold root does not answer: reads of cold objects fail until it does", "err", err.Error())
	} else if !marked {
		log.Error("storage: rows say cold and the cold root's marker is absent (an unmounted disk or a wrong bucket): reads of those objects fail until it is back", "marker", storage.ColdMarkerKey)
	}
}

// storageScheme extracts the backend name for metric labels
// ("fs", "s3"); "" for unknown URLs.
func storageScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] == ':' {
			if len(raw) >= i+3 && raw[i+1] == '/' && raw[i+2] == '/' {
				return raw[:i]
			}
			return ""
		}
	}
	return ""
}

// Metrics exposes the product-plane metrics (cmd/serve bridges them into
// OTel when TESTORAMA_OTEL is set).
func (s *Server) Metrics() *obs.Metrics { return s.metrics }

// --- shared plumbing ---------------------------------------------------------

func (s *Server) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// ERROR ANSWERS NEVER CARRY FRESHNESS (the retro review's fix 1):
	// the finished-run pre-check (runDataCaching) stamps ETag +
	// `private, max-age=300` BEFORE the handler's own validation runs,
	// so a 400 (bad limit), 404 (invisible run) or 500 slipping past
	// that stamp would otherwise cache the ERROR for five minutes.
	// Every JSON error path funnels through this writer — strip the
	// validator and force the API plane's no-store default, so only
	// successful (or 304) answers ever carry the frozen policy.
	if status >= 400 {
		w.Header().Del("ETag")
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		s.log.Error("write response", "err", err)
	}
}

func (s *Server) writeErr(w http.ResponseWriter, err error) {
	var apiErr *ingest.APIError
	switch {
	case errors.As(err, &apiErr):
		// The ingest's envelope (or any APIError) as it is.
	case storage.IsVerdict(err):
		// The storage's verdicts (openspec add-storage-backpressure, design
		// section 3): a slow or saturated object storage is never a 500. A
		// write's verdict (the gate's ErrBusy, a slow put or delete) answers
		// the 429 storage-slow; a read's the 503 storage-slow — one code,
		// the same Retry-After (the gate's wait rounded up). The ingest's own
		// answers carry the three stages (ingest.StorageSlowError); this is
		// every other route's.
		apiErr = storageSlowAnswer(err, s.storageRetry, storage.WriteVerdict(err))
	case coldAway(err):
		// THE COLD ROOT AWAY (openspec fix-cold-read-503, R1 to R5): a request
		// the cold storage would have to answer for while that root is unset,
		// unmounted or refusing is never the opaque 500 — one writer classifies,
		// so every road ending here gets the answer. The verdicts come first:
		// a slow cold S3 carries both kinds and keeps its storage-slow with its
		// Retry-After (waiting cures that one). The condition is logged at ERROR
		// with its cause, once a minute (R5): a disk that drops out at noon is
		// heard of before the nightly sweep, and a script reading forty old
		// files writes one line, not forty. A caller who left is not this
		// condition (coldAway), keeps the default below and never uses the minute.
		if s.coldLine.allow() {
			s.log.Error(coldUnavailableLine, "err", err.Error())
		}
		apiErr = coldUnavailableAnswer()
	default:
		// Opaque 500 with a correlation id: the real error (driver/SQL/path
		// text included) is logged internally, never leaked (spec 02).
		corr := ids.New()[:12]
		s.log.Error("internal error", "correlationId", corr, "err", err.Error())
		apiErr = &ingest.APIError{Status: 500, Code: "internal",
			Message: "internal error; quote correlation id " + corr + " when reporting this"}
	}
	// The busy-class 503 carries its retry hint as the machine header
	// (fix-b5-quick B5-04): non-CLI clients converge on Retry-After
	// instead of guessing. Stamped at the ONE error writer so no route
	// can forget it. The batch cap rides the same lane (add-chunked-
	// uploads B5-01b): X-Max-Batch-Files lets a chunking client re-plan
	// without parsing prose.
	if apiErr.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", itoa(apiErr.RetryAfterSeconds))
	}
	if apiErr.BatchCap > 0 {
		w.Header().Set("X-Max-Batch-Files", itoa(apiErr.BatchCap))
	}
	s.writeJSON(w, apiErr.Status, apiErr)
}

// itoa keeps the hot error path free of a fmt import cycle-of-thought;
// strconv is the honest spelling.
func itoa(n int) string { return strconv.Itoa(n) }

// minuteGate lets one line a minute through (openspec fix-cold-read-503,
// R5: the writer's cold storage line is logged at most once a minute, not
// once per read and not never — a disk that drops out at noon must be
// heard of before the nightly sweep). now is the clock (nil: time.Now; a
// cell moves it through the package's test bridge).
type minuteGate struct {
	mu  sync.Mutex
	now func() time.Time
	at  time.Time // the last line's time; zero: none yet
}

// allow reports whether a line may be written now, and remembers it if so.
func (g *minuteGate) allow() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if g.now != nil {
		now = g.now()
	}
	if !g.at.IsZero() && now.Sub(g.at) < time.Minute {
		return false
	}
	g.at = now
	return true
}

// coldUnavailableMessage, coldUnavailableGuidance and coldUnavailableLine are
// the one error writer's words for the cold root away (openspec
// fix-cold-read-503, R3 and R5). The message carries the whole fact: the
// app's attachment line shows the message alone, never the guidance, and
// "that holds older files" explains the term to a reader who never heard
// it. It promises no file's safety: while the root is away, an object that
// is in neither root gets the same answer (absent cannot tell the two
// apart). The cause never reaches the answer; it goes to the line.
const (
	coldUnavailableMessage  = "the cold storage that holds older files is not available right now; the request was not served"
	coldUnavailableGuidance = "try again once it is back; if this lasts, tell whoever runs this Testorama: the cold storage is unset, not mounted or wrong"
	coldUnavailableLine     = "storage: the cold storage is away: a request that needed it was not served"
)

// coldAway reports whether err is the cold root's own answer to a request it
// could not serve: storage.ErrColdUnavailable whose cause is not the
// caller's ended request (R2). A departure (context.Canceled,
// context.DeadlineExceeded) wrapped by the second look, the marker's look or
// the manual delete's listing is not an outage: the S3's verdict answers the
// caller's own context error bare, and the storage never shows its own
// timeout as one, so nothing else is let through.
func coldAway(err error) bool {
	return errors.Is(err, storage.ErrColdUnavailable) &&
		!errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

// coldUnavailableAnswer is the error writer's envelope for the cold root
// away (R3, R4): the 503, the code, the two sentences, no RetryAfterSeconds
// — someone has to mount a disk or repair a setting, and a number of
// seconds would be invented; a client obeying it would knock every two
// seconds for hours. The storage-slow answer keeps its header. No
// correlation id: there is nothing to look up that the line does not say.
func coldUnavailableAnswer() *ingest.APIError {
	return &ingest.APIError{
		Status:   http.StatusServiceUnavailable,
		Code:     "storage-cold-unavailable",
		Message:  coldUnavailableMessage,
		Guidance: coldUnavailableGuidance,
	}
}

// storageSlowAnswer is the error writer's storage-slow envelope (openspec
// add-storage-backpressure, design section 3): a write's verdict the 429, a
// read's the 503, one code, the guidance and the Retry-After of the gate's
// wait rounded up to whole seconds. The retryAfterCap import's 30s is the
// ceiling (the CLI's shared Retry caps there).
func storageSlowAnswer(err error, wait time.Duration, write bool) *ingest.APIError {
	status := http.StatusServiceUnavailable
	if write {
		status = http.StatusTooManyRequests
	}
	secs := int(math.Ceil(wait.Seconds()))
	if secs < 1 {
		secs = 1
	}
	if secs > 30 {
		secs = 30
	}
	var slow *storage.SlowError
	what := "the object storage is slow or saturated"
	if errors.As(err, &slow) && slow.Class != "" {
		what = "the object storage did not answer within its budget (" + slow.Class + ")"
	}
	message := what + "; the request was not served"
	if write {
		message = what + "; the write was refused"
	}
	return &ingest.APIError{
		Status: status, Code: "storage-slow",
		Message:           message,
		Guidance:          "retry shortly with the same request (uploads are idempotent); the testo CLI waits the Retry-After automatically",
		RetryAfterSeconds: secs,
	}
}

// limited wraps an upload handler with the request-body cap (hot-reloaded
// TESTORAMA_MAX_BODY / limits.max_body_mb when a manager is wired).
func (s *Server) limited(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, s.limits().MaxBodyBytes)
		h(w, r)
	}
}

// decodeUpload turns a request body into batch files: multipart (curl-style
// directory upload), zip, or raw JSON result(s). Enforces the PoC hardening
// limits: part count, per-file size, zip-slip sanitization, zip-bomb guard.
func (s *Server) decodeUpload(w http.ResponseWriter, r *http.Request) (files []ingest.FileInput, form formParams, ok bool) {
	form = readFormParams(r)
	ct := r.Header.Get("Content-Type")
	switch {
	case strings.HasPrefix(ct, "multipart/"):
		files, ok = s.decodeMultipart(w, r, &form)
		return files, form, ok
	case strings.HasPrefix(ct, "application/zip"), ct == "application/octet-stream":
		files, ok = s.decodeZip(w, r)
		return files, form, ok
	case strings.HasPrefix(ct, "application/json"), ct == "":
		files, ok = s.decodeJSONResults(w, r)
		return files, form, ok
	default:
		s.writeJSON(w, http.StatusUnsupportedMediaType, &ingest.APIError{
			Status: 415, Code: "unsupported-media-type",
			Message: "upload must be multipart/form-data, application/zip, or application/json"})
		return nil, form, false
	}
}

type formParams struct {
	testRunRef string
	title      string
	space      string
}

func readFormParams(r *http.Request) formParams {
	return formParams{
		testRunRef: firstNonEmptyStr(r.Header.Get("X-Testrun-Ref"), r.URL.Query().Get("testrun_ref")),
		title:      r.URL.Query().Get("title"),
		space:      spaceParam(r),
	}
}

// spaceParam reads the explicit space segment off an upload request
// (openspec add-push-space-default, resolution 1): the X-Space header
// (transport-independent — zip POSTs carry no form fields) or ?space=,
// with the multipart form field filling the same slot as testrun_ref's.
// Slug, id and the reserved "general" are all accepted (the
// opaque-segment law); resolution happens server-side at mint only.
func spaceParam(r *http.Request) string {
	return strings.TrimSpace(firstNonEmptyStr(r.Header.Get("X-Space"), r.URL.Query().Get("space")))
}

func (s *Server) decodeMultipart(w http.ResponseWriter, r *http.Request, form *formParams) ([]ingest.FileInput, bool) {
	mr, err := r.MultipartReader()
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-multipart", Message: err.Error()})
		return nil, false
	}
	var files []ingest.FileInput
	var parts int64
	for {
		part, err := mr.NextPart()
		// Only the bare sentinel ends the loop: mime/multipart's nextPart
		// wraps io.EOF ("multipart: NextPart: %w") for a body cut before
		// its final boundary, and that truncation is a 400 below.
		if err == io.EOF { //nolint:errorlint // R-LR-6: the wrapped io.EOF is the truncation, not the clean end
			break
		}
		if err != nil {
			status, code := 400, "bad-multipart"
			var maxBytes *http.MaxBytesError
			if errors.As(err, &maxBytes) {
				// The capped request body ran out mid-stream: 413, not 400.
				status, code = 413, "body-too-large"
			}
			s.writeJSON(w, status, &ingest.APIError{Status: status, Code: code, Message: err.Error()})
			return nil, false
		}
		parts++
		if parts > s.cfg.Limits.MaxMultipartParts {
			s.writeJSON(w, 413, &ingest.APIError{
				Status: 413, Code: "too-many-parts",
				Message: fmt.Sprintf("multipart exceeds %d parts", s.cfg.Limits.MaxMultipartParts)})
			return nil, false
		}
		name := part.FormName()
		if filename := part.FileName(); filename != "" {
			name = sanitizeUploadName(filename)
		} else {
			// Form fields ride along (testrun_ref, title).
			val, err := io.ReadAll(io.LimitReader(part, 1<<20))
			_ = part.Close() // a read-side close inside the loop: a broken stream surfaces at the next NextPart (fix-lint-resources, R-LR-1)
			if err == nil {
				switch strings.ToLower(name) {
				case "testrun_ref", "external_ref":
					if form.testRunRef == "" {
						form.testRunRef = strings.TrimSpace(string(val))
					}
				case "title":
					if form.title == "" {
						form.title = strings.TrimSpace(string(val))
					}
				case "space":
					if form.space == "" {
						form.space = strings.TrimSpace(string(val))
					}
				}
			}
			continue
		}
		content, err := io.ReadAll(io.LimitReader(part, s.cfg.Limits.MaxFileBytes+1))
		_ = part.Close() // a read-side close inside the loop: a broken stream surfaces at the next NextPart (fix-lint-resources, R-LR-1)
		if err != nil {
			var maxBytes *http.MaxBytesError
			if errors.As(err, &maxBytes) {
				s.writeJSON(w, 413, &ingest.APIError{
					Status: 413, Code: "body-too-large",
					Message: fmt.Sprintf("upload exceeds body limit of %d bytes", s.cfg.Limits.MaxBodyBytes)})
				return nil, false
			}
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "read-part", Message: err.Error()})
			return nil, false
		}
		if int64(len(content)) > s.cfg.Limits.MaxFileBytes {
			s.writeJSON(w, 413, &ingest.APIError{
				Status: 413, Code: "file-too-large",
				Message: fmt.Sprintf("%s exceeds per-file limit of %d bytes", name, s.cfg.Limits.MaxFileBytes)})
			return nil, false
		}
		files = append(files, ingest.FileInput{Name: name, Content: content})
	}
	return files, true
}

func (s *Server) decodeZip(w http.ResponseWriter, r *http.Request) ([]ingest.FileInput, bool) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeJSON(w, 413, &ingest.APIError{
			Status: 413, Code: "body-too-large",
			Message: fmt.Sprintf("upload exceeds body limit of %d bytes", s.cfg.Limits.MaxBodyBytes)})
		return nil, false
	}
	zr, err := newZipBytes(body)
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-zip", Message: err.Error()})
		return nil, false
	}
	var files []ingest.FileInput
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := sanitizeUploadName(f.Name)
		// Zip guards (spec 02): no ../, no absolute paths (sanitize), zip-bomb
		// guard - total uncompressed ≤ factor × body cap. The claimed size
		// is compared in uint64: through int64 a claim above MaxInt64
		// turned negative and passed the cap (the cap itself is positive:
		// config.applyEnv refuses a non-positive limit; fix-lint-gosec, R-LG-1).
		if f.UncompressedSize64 > uint64(s.cfg.Limits.MaxFileBytes) { //nolint:gosec // G115: the cap is positive by construction (config.applyEnv refuses a non-positive upload limit on every load path), so the widening cannot wrap (fix-lint-gosec, R-LG-1)
			s.writeJSON(w, 413, &ingest.APIError{
				Status: 413, Code: "file-too-large",
				Message: fmt.Sprintf("%s exceeds per-file limit", name)})
			return nil, false
		}
		rc, err := f.Open()
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-zip", Message: err.Error()})
			return nil, false
		}
		content, err := io.ReadAll(io.LimitReader(rc, s.cfg.Limits.MaxFileBytes+1))
		_ = rc.Close() // a read-side close inside the loop: a defer would hold every entry open until the function returns (fix-lint-resources, R-LR-1)
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-zip", Message: err.Error()})
			return nil, false
		}
		if int64(len(content)) > s.cfg.Limits.MaxFileBytes {
			s.writeJSON(w, 413, &ingest.APIError{
				Status: 413, Code: "file-too-large",
				Message: fmt.Sprintf("%s exceeds per-file limit", name)})
			return nil, false
		}
		total += int64(len(content))
		if total > s.cfg.Limits.MaxBodyBytes*s.cfg.Limits.ZipBombFactor {
			s.writeJSON(w, 413, &ingest.APIError{
				Status: 413, Code: "zip-bomb",
				Message: "total uncompressed size exceeds the allowed multiple of the body cap"})
			return nil, false
		}
		files = append(files, ingest.FileInput{Name: name, Content: content})
	}
	return files, true
}

func (s *Server) decodeJSONResults(w http.ResponseWriter, r *http.Request) ([]ingest.FileInput, bool) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeJSON(w, 413, &ingest.APIError{
			Status: 413, Code: "body-too-large",
			Message: fmt.Sprintf("upload exceeds body limit of %d bytes", s.cfg.Limits.MaxBodyBytes)})
		return nil, false
	}
	// One result object or an array of them: name each file from its uuid.
	// The names carry the -result.json suffix the parser dispatch keys on -
	// the per-result lane is defined by result JSON bodies (spec 02).
	var one map[string]any
	if json.Unmarshal(body, &one) == nil && one != nil {
		rawName, _ := one["uuid"].(string)
		name, ok := s.safeJSONResultName(w, rawName, fmt.Sprintf("anon-%d", nowMillis()))
		if !ok {
			return nil, false
		}
		return []ingest.FileInput{{Name: name + "-result.json", Content: body}}, true
	}
	var many []json.RawMessage
	if err := json.Unmarshal(body, &many); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json",
			Message: "body must be a result JSON object or an array of them"})
		return nil, false
	}
	files := make([]ingest.FileInput, 0, len(many))
	for i, raw := range many {
		var probe struct {
			UUID string `json:"uuid"`
		}
		rawName := ""
		if json.Unmarshal(raw, &probe) == nil {
			rawName = probe.UUID
		}
		name, ok := s.safeJSONResultName(w, rawName, fmt.Sprintf("anon-%d-%d", nowMillis(), i))
		if !ok {
			return nil, false
		}
		files = append(files, ingest.FileInput{Name: name + "-result.json", Content: raw})
	}
	return files, true
}

// safeJSONResultName validates and normalizes a client-supplied JSON result
// uuid at the HTTP door (fix-codeql-first-sweep R1): NUL bytes, backslashes,
// traversal/vanishing paths, and keys rejected by storage.ValidateKey answer
// HTTP 400 bad-filename instead of leaking 500s or platform separator drift.
func (s *Server) safeJSONResultName(w http.ResponseWriter, raw, fallback string) (string, bool) {
	if raw == "" {
		return fallback, true
	}
	if strings.ContainsRune(raw, 0) {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{
			Status: http.StatusBadRequest, Code: "bad-filename",
			Message: "result uuid must not contain NUL bytes",
		})
		return "", false
	}
	if strings.Contains(raw, "\\") {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{
			Status: http.StatusBadRequest, Code: "bad-filename",
			Message: fmt.Sprintf("unsafe result uuid %q: backslash not allowed", raw),
		})
		return "", false
	}
	clean := sanitizeUploadName(raw)
	if clean != raw || storage.ValidateKey(clean+"-result.json") != nil {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{
			Status: http.StatusBadRequest, Code: "bad-filename",
			Message: fmt.Sprintf("unsafe result uuid %q", raw),
		})
		return "", false
	}
	return clean, true
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func nowMillis() int64 { return timeNow().UnixMilli() }
