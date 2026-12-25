// Package config resolves server configuration: environment (the zero-
// flags deployment path), the global config file testorama.toml (change
// add-config-file), config dir (YAML, spec 09), and their precedence
// resolution — defaults < file < config dir < env < DB runtime overrides
// — plus the hot-reload manager, the runtime settings service and
// export/import.
package config

import (
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// Limits mirror spec 02 "Limits & hardening" (PoC lessons, normative).
type Limits struct {
	// MaxBodyBytes caps a single upload request body (TESTORAMA_MAX_BODY MB, default 100).
	MaxBodyBytes int64
	// MaxFileBytes caps one file inside an upload (default 50 MB).
	MaxFileBytes int64
	// MaxMultipartParts caps multipart part count (default 20000).
	MaxMultipartParts int64
	// ZipBombFactor caps total uncompressed zip content as a multiple of MaxBodyBytes (default 10).
	ZipBombFactor int64
	// MaxBatchFiles caps the number of files one ingest batch may carry
	// (add-chunked-uploads B5-01b; default 20000). One batch is one write
	// transaction — an uncapped batch holds the instance-global SQLite
	// writer for minutes at the 50k shape. Over-cap batches are refused
	// with a 400 naming the cap and the chunking guidance; the CLI chunks
	// below it by default (2000 files). 0 = uncapped (hand-built configs
	// and embedders keep the classic lane).
	MaxBatchFiles int
	// PackCeilingKB is the pack ceiling in KiB (add-ingest-batch-packs,
	// default 64 = 65,536 bytes; TESTORAMA_PACK_CEILING_KB): a file BELOW it
	// is a framed member of its ingest batch's ONE pack object, a file at
	// or above it keeps its own object. One number for result files and
	// attachments alike. 0 = packing off (every file its own object under
	// the earlier key laws; earlier packs still read). Live like its
	// neighbours (the manager's Effective() view).
	PackCeilingKB int
}

// Config is the resolved runtime configuration.
type Config struct {
	// Addr is the HTTP listen address (TESTORAMA_ADDR, default
	// "127.0.0.1:0": loopback with a kernel-picked free port — safe by
	// default, and serve prints the full bound URL at boot. Set an
	// explicit addr (":8080", "0.0.0.0:9000") when CI or other machines
	// need a predictable port.
	Addr string
	// DBURL selects the database: sqlite://path or postgres://dsn (TESTORAMA_DB).
	DBURL string
	// StorageURL selects the storage backend: fs://dir or s3://bucket/prefix (TESTORAMA_STORAGE).
	StorageURL string
	// StorageColdURL is the optional cold storage root in the same two
	// forms (TESTORAMA_STORAGE_COLD, [storage] cold_url): unread objects
	// move there. Empty = no cold tier. Boot-time like StorageURL.
	StorageColdURL string
	// DiskCapRatio triggers the disk alarm when disk usage exceeds it (TESTORAMA_DISK_CAP, default 0.9).
	DiskCapRatio float64
	// StorageMaxInflight bounds the storage WRITES in flight per process, at
	// the wire (openspec add-storage-backpressure; TESTORAMA_STORAGE_MAX_
	// INFLIGHT, [storage] max_inflight; default 8; 0 = no bound). A write
	// that finds no slot within StorageInflightWait answers busy and the
	// ingest answers 429 storage-slow. Boot-time like StorageURL.
	StorageMaxInflight int
	// StorageInflightWait is how long a write waits for a slot before it
	// answers busy (TESTORAMA_STORAGE_INFLIGHT_WAIT, [storage]
	// inflight_wait; default 2s; minimum 100ms). Boot-time.
	StorageInflightWait time.Duration
	// StorageSlowP95MS is the S3 request latency (p95 over one minute, ms)
	// above which the server logs one WARN per method per minute
	// (TESTORAMA_STORAGE_SLOW_P95_MS, [storage] slow_p95_ms; default 1000;
	// 0 = the WARN off). Boot-time.
	StorageSlowP95MS int
	// AutoCreateProjects creates a project on first ingest (default true).
	AutoCreateProjects bool
	// HeartbeatTimeout auto-finishes live test runs after this inactivity
	// (TESTORAMA_HEARTBEAT_TIMEOUT, default 15m; spec 05 finish detection).
	HeartbeatTimeout time.Duration
	// IngestBatchTimeout bounds an accepted batch's life: the ingest runs
	// detached from the client's request once the body is read, for at most
	// this (openspec add-storage-backpressure; TESTORAMA_INGEST_BATCH_TIMEOUT,
	// [ingest] batch_timeout; default 10m). A storage call that stalls past
	// it ends the batch with 429 storage-slow, never a 500. An explicit
	// value is validated at boot to be 1s or more and under
	// HeartbeatTimeout (a detached batch never outlives its run's lease);
	// the default follows a shorter heartbeat at two thirds of it.
	// Boot-time.
	IngestBatchTimeout time.Duration
	// SweepInterval is the finisher + outbox-prune interval
	// (TESTORAMA_SWEEP_INTERVAL, default 30s).
	SweepInterval time.Duration
	// SSEPollInterval is the outbox tail / progress poll interval
	// (TESTORAMA_SSE_POLL, default 200ms).
	SSEPollInterval time.Duration
	// SSEHeartbeat is the SSE stream's keepalive comment interval
	// (TESTORAMA_SSE_HEARTBEAT, default 15s; openspec add-serverless-
	// deploy task 6). Serverless platforms and their load balancers cut
	// idle request connections (Scaleway ~60s class); the periodic
	// ": ping" comment keeps the stream observably alive end to end.
	// Boot-time, env-only; >= 1s (a fat-fingered millisecond value must
	// not turn every stream into a self-DDoS).
	SSEHeartbeat time.Duration
	// SSENotify selects the SSE outbox fan-out wake mode (openspec
	// add-serverless-deploy task 3, env TESTORAMA_SSE_NOTIFY):
	//   auto (default) — Postgres deployments bridge the event outbox
	//                    through LISTEN/NOTIFY (near-instant cross-
	//                    instance fan-out); SQLite keeps the poll loop
	//                    (honest degradation — the embedded DB has no
	//                    server-side notify).
	//   on              — force the bridge; REFUSES to boot against a
	//                    sqlite:// DSN (a multi-instance deployment on a
	//                    file DB is a misconfiguration, not a degrade).
	//   off             — pure polling everywhere (a kill switch for a
	//                    NOTIFY misbehaving in the field).
	// Boot-time, env-only; validated on the merged view in applyEnv.
	SSENotify string
	// UIExternalURL points at the deployment's separately hosted web UI
	// (openspec add-serverless-deploy task 2, env TESTORAMA_UI_EXTERNAL_URL).
	// Set on a UI-less flavor (testo-server), the shell paths answer a
	// JSON notice plus a redirect to this URL — the SPA then rides the
	// cross-site bearer mode (add-security-gates SG-2) against this API.
	// Absolute http(s) URL, validated at boot; empty = the notice carries
	// no redirect. Boot-time, env-only.
	UIExternalURL string
	// UserContentDomain moves user-content document bytes (HTML/SVG
	// attachments, raw report files — add-security-gates task 8.14, env
	// TESTORAMA_USER_CONTENT_DOMAIN or [server] user_content_domain) onto
	// a separate registrable domain, the githubusercontent.com model: the
	// app-plane routes for document-capable bytes redirect to short-lived
	// HMAC-signed URLs on this host, and the host itself serves those two
	// byte mounts under the signature's authority only — no session
	// cookie, no PAT, no API. A bare lowercase registrable host (at least
	// one dot, no scheme/port/path) that is neither the base_url host nor
	// inside the org-host suffix; validated at boot. Empty = OFF, every
	// route serves same-origin exactly as before (the default).
	UserContentDomain string
	// EventWindow is the event_outbox retention size (TESTORAMA_EVENT_WINDOW,
	// default 4096; spec 05 resume window).
	EventWindow int
	// ExportCapRows caps synchronous CSV export; beyond it exports go async
	// (TESTORAMA_EXPORT_CAP, default 100000; spec 04).
	ExportCapRows int
	// ExportJobTTL is the lifetime of an async export job, from creation to
	// eviction (TESTORAMA_EXPORT_TTL, default 15m; spec 04 export lifecycle).
	ExportJobTTL time.Duration
	// MaxExportJobs bounds live (created, not yet downloaded/expired) export
	// jobs; beyond it export requests get 429 guidance
	// (TESTORAMA_MAX_EXPORT_JOBS, default 2).
	MaxExportJobs int
	// APIVersion is the project-default API version (TESTORAMA_API_VERSION,
	// default "" = serve latest; spec 10 resolution order: header > key pin
	// > project default > latest).
	APIVersion string
	// AuthMode is the deployment-time auth mode (TESTORAMA_AUTH, spec 08:
	// none | single-admin | keys; default "none"). Safe by construction:
	// the default bind is loopback-only (127.0.0.1:0), and
	// ValidateLoopbackBind refuses auth=none on any non-loopback bind —
	// so the zero-config first run is auth-free on localhost, and
	// exposing the server to the network forces keys/single-admin at the
	// boot boundary instead of friction on loopback. The zero value means
	// "unset" — hand-built configs (tests/dev) fall back to none; FromEnv
	// always fills the default.
	AuthMode string
	// AdminToken is the admin bearer token (TESTORAMA_ADMIN_TOKEN). When
	// empty, the first boot mints a bootstrap token and prints it once
	// (spec 08 failure table).
	AdminToken string
	// KeyPepper is the API-key hashing pepper (TESTORAMA_KEY_PEPPER or
	// auth.key_pepper in the config dir). Empty in keys mode = ephemeral
	// random pepper + loud warning (keys don't survive restarts).
	KeyPepper string
	// OIDCIssuerURL / OIDCClientID turn on OIDC single sign-on for the
	// login plane (add-mcp-oidc; TESTORAMA_OIDC_ISSUER_URL /
	// TESTORAMA_OIDC_CLIENT_ID, or auth.oidc_* in testorama.toml).
	// Both-or-neither, validated loudly at boot; empty = OIDC OFF (the
	// login door stays password-only, the /mcp cookie lane is inert).
	// No client secret exists by design: the flow is authorization-code
	// + PKCE (public client), so no secret-shaped knob ships at all.
	OIDCIssuerURL string
	OIDCClientID  string
	// OIDCScopes are the scopes requested at the authorize endpoint
	// (TESTORAMA_OIDC_SCOPES comma-separated, or auth.oidc_scopes in
	// testorama.toml). Validated: non-empty tokens, no embedded
	// whitespace, "openid" present. Empty = the default set below.
	OIDCScopes []string
	// OIDCAllowMissingEmailVerified opts into accepting issuer userinfo
	// responses that OMIT the email_verified claim (fix round finding
	// 2; TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED or
	// auth.oidc_allow_missing_email_verified). Default FALSE: a missing
	// claim refuses the login — a self-registering issuer must not mint
	// any address onto any account. An EXPLICIT email_verified=false
	// refuses regardless of this knob. Set only for issuers known never
	// to send the claim.
	OIDCAllowMissingEmailVerified bool
	// The six just-in-time provisioning keys (add-oidc-jit-provisioning;
	// the config spec's letter is the law; each also has an
	// auth.oidc_* spelling in testorama.toml). Every one needs the
	// single sign-on pair; each is validated on the merged view at boot
	// (validateOIDCProvisioning) so a malformed value fails the boot,
	// never a sign-in.
	// OIDCAutoCreateUsers (TESTORAMA_OIDC_AUTO_CREATE_USERS): create an
	// account at the first sign-in of a subject with a verified email no
	// account carries. Default false — the existing-account law stands.
	OIDCAutoCreateUsers bool
	// OIDCRolesClaim (TESTORAMA_OIDC_ROLES_CLAIM): the userinfo claim the
	// role map and the required claim read. "" = off.
	OIDCRolesClaim string
	// OIDCOrgRoleMap (TESTORAMA_OIDC_ORG_ROLE_MAP): comma-separated
	// pattern=role entries. "" = the role sync is off (THE MAP IS THE
	// SWITCH: the claim alone never re-roles an account).
	OIDCOrgRoleMap string
	// OIDCDefaultRole (TESTORAMA_OIDC_DEFAULT_ROLE): the org role of a
	// created account when the map is off, and of no match. Default
	// viewer.
	OIDCDefaultRole string
	// OIDCRequireClaim (TESTORAMA_OIDC_REQUIRE_CLAIM): only subjects
	// whose claim carries this exact value may sign in. "" = off.
	OIDCRequireClaim string
	// OIDCTakeoverExisting (TESTORAMA_OIDC_TAKEOVER_EXISTING): apply the
	// map to accounts that existed before it was turned on (their audit
	// row names what it would change while this is false).
	OIDCTakeoverExisting bool
	// MCPOIDCIssuerURL / MCPOIDCAudience turn on the OIDC resource-server
	// lane — the hosted MCP endpoint (and the API, one resolution path)
	// accepts ACCESS TOKENS from this issuer as Bearer credentials,
	// validated locally (discovery → JWKS → signature) or via RFC 7662
	// introspection (add-mcp-remote slice 2; TESTORAMA_MCP_OIDC_ISSUER_URL
	// / TESTORAMA_MCP_OIDC_AUDIENCE, or auth.mcp_oidc_* in
	// testorama.toml). Both-or-neither, validated loudly at boot; empty
	// = the lane is OFF (today's behavior everywhere — PATs, sessions,
	// keys unchanged). Requires auth.mode keys or single-admin.
	// Routing note: while on, any bearer WITHOUT the tor_ prefix is
	// offered to this issuer — every Testorama-issued credential
	// (admin, PAT, session, key) carries tor_, so keep those whole: a
	// mistyped admin token (lost prefix / mangled) crosses to the
	// issuer and is refused there. It never authenticates either way.
	MCPOIDCIssuerURL string
	MCPOIDCAudience  string
	// MCPOIDCClientID is the optional client id at the issuer — it turns
	// on the introspection fallback for OPAQUE tokens (public client:
	// no secret exists anywhere by law; issuers requiring authenticated
	// introspection are out of scope). TESTORAMA_MCP_OIDC_CLIENT_ID or
	// auth.mcp_oidc_client_id. Empty = opaque tokens refuse.
	MCPOIDCClientID string
	// ConfigDir is the config-as-code directory (TESTORAMA_CONFIG_DIR,
	// spec 09 layout); empty = env-only configuration.
	ConfigDir string
	// BaseURL is the externally visible service URL (links, webhooks).
	BaseURL string
	// OrgHostSuffix turns on SUBDOMAIN org routing (add-orgs-tenancy
	// slice 4, design “URLs & org resolution”): a request whose Host is
	// exactly {label}.{suffix} resolves the label as an org slug — the
	// SaaS-canonical mode, wildcard DNS + wildcard TLS in front. Reserved
	// infra labels (www, api, mcp, …), the bare suffix and deeper hosts
	// stay PLATFORM surfaces. Stale pre-rename hosts 301 to the current
	// owner's canonical host. Boot-time, INSTANCE-level — an
	// infrastructure property (DNS/TLS/cookie scope), never per-org;
	// empty = OFF (the single-org default self-host boots with).
	OrgHostSuffix string
	// OrgPathPrefix turns on PATH org routing (TESTORAMA_ORG_PATH_PREFIX):
	// {prefix}/{org-slug}/… paths strip the prefix, resolve the org and
	// serve the remainder unchanged (routes stay org-free — supported
	// everywhere: self-host behind one host, dev, proxies, no-wildcard-
	// DNS installs). “/”-rooted single lowercase segment; the design's
	// canonical value is /o. Boot-time, instance-level; empty = OFF.
	OrgPathPrefix string
	// AnonymousRead enables single-admin mode's optional anonymous viewer
	// (auth.anonymous_read in the config dir).
	AnonymousRead bool
	// InsecureBind opts INTO auth mode none on a non-loopback bind
	// (auth.insecure_bind in the config file / TESTORAMA_AUTH_INSECURE_BIND
	// env; default false). For trusted intranets and proxy-fronted
	// containers where the reverse proxy provides auth — an informed
	// deployment choice the loopback guard otherwise blocks. /metrics
	// keeps its scrape token regardless of this knob.
	InsecureBind bool
	// AuthAllowedHosts extends mode none's Host/Origin gate past the
	// loopback defaults with explicit operator-chosen hostnames
	// (TESTORAMA_AUTH_ALLOWED_HOSTS, comma-separated; fix-b4-musts
	// B4-04). Host-part compare, port-insensitive: "build.box.example"
	// admits build.box.example:8670. Names here are the operator's
	// rebinding decision — a listed name CAN rebind to the instance;
	// private IP literals are covered by InsecureBind instead. Boot-time
	// only; restart applies.
	AuthAllowedHosts []string
	// TrustedProxies lists reverse-proxy CIDRs whose X-Forwarded-For is
	// honored when resolving client IPs (server.trusted_proxies in the
	// config file / TESTORAMA_TRUSTED_PROXIES comma-separated env; default
	// empty = the header is never trusted). When the DIRECT peer matches a
	// listed CIDR, the pre-auth rate limiter and audit rows key on the
	// forwarded client instead of the proxy IP; untrusted peers keep the
	// peer IP exactly as before (add-tls).
	TrustedProxies []string
	// TLSCertFile / TLSKeyFile enable the built-in TLS listener
	// (server.tls.cert_file / key_file, TESTORAMA_TLS_CERT_FILE /
	// TESTORAMA_TLS_KEY_FILE). Both must be set together — static certs,
	// no ACME (a reverse proxy stays the recommended TLS story). The boot
	// banner shows the https:// URL. Boot-time only: no hot reload.
	TLSCertFile string
	TLSKeyFile  string
	// TLSRedirectHTTP opts into a plain :80 listener that 308-redirects
	// every request to the https URL (server.tls.redirect_http /
	// TESTORAMA_TLS_REDIRECT_HTTP; default false — proxied deployments do
	// NOT want it, the proxy owns port 80).
	TLSRedirectHTTP bool
	// RateIngestPerMin / RateReadPerMin are the per-key rate caps
	// (TESTORAMA_RATE_INGEST / TESTORAMA_RATE_READ; spec 09 defaults
	// 100 / 600; 0 disables).
	RateIngestPerMin int
	RateReadPerMin   int
	// PublicAttachments marks ONLY the attachment serving class as
	// CDN-public (server.public_attachments in the config file /
	// TESTORAMA_PUBLIC_ATTACHMENTS env; default false). Attachment
	// responses are content-addressed and immutable either way; this flips
	// their Cache-Control visibility from private to public — for
	// deployments fronted by an operator-controlled PRIVATE CDN that
	// should retain and serve the bytes. Attachments can be sensitive, so
	// the default stays private everywhere; synthesized report JSON is
	// NEVER publicized by this flag. Boot-time only (immutable responses
	// keep their headers); access control is unaffected in both positions.
	PublicAttachments bool
	// MigrateOnBoot runs the embedded DB migrations at boot (default
	// TRUE — the zero-ops single-binary contract: a fresh box boots
	// fully migrated). Controlled-migration deployments (cloud/rolling:
	// a migrate Job or InitContainer runs `testorama migrate`, replicas
	// boot without migrating) opt out via `serve --no-migrate`,
	// TESTORAMA_MIGRATE_ON_BOOT=0/false, or server.migrate_on_boot=false
	// in testorama.toml. When off, the boot SKIPS the migration run and
	// logs the skip loudly with the applied schema version; a behind
	// database is NOT guarded — the server boots and the first affected
	// queries fail with the migrator's own no-such-column errors
	// (documented tradeoff: a boot guard would duplicate the migrator's
	// job). Boot-time only: restart to apply.
	MigrateOnBoot bool
	// MetricsToken is the global Prometheus scrape token
	// (TESTORAMA_METRICS_TOKEN; spec 11: /metrics accepts this token or the
	// admin token — never a project-scoped key). Empty = admin-only scrape.
	MetricsToken string
	// MetricsMaxSeries caps active metric series (TESTORAMA_METRICS_MAX_SERIES,
	// spec 11 default 20000; <= 0 = default).
	MetricsMaxSeries int
	// OTelEndpoint activates the OpenTelemetry self plane (TESTORAMA_OTEL;
	// "off"/empty = SDK off, no collector connection; "otel://host:4317"
	// = OTLP gRPC traces + metrics).
	OTelEndpoint string
	// Roles selects this process's role set (TESTORAMA_ROLES, spec 09 T2:
	// "api" serves HTTP only, "worker" runs the job registry only,
	// "all" (default) does both — the single-box default).
	Roles  string
	Limits Limits
	// Imports carries the remote-import (add-remote-import D3) server-side
	// knobs: the SSRF posture and the per-import caps. Zero values mean
	// the code defaults (64 MiB per file, 512 MiB total, 10 000 files, 30s
	// per request, no attachment gate, private hosts denied) — hand-built
	// configs (tests, embedders) get the safe baseline without filling it
	// in. The TOML [imports] section sets it at boot; imports.yaml in the
	// config dir overlays allow_private_hosts hot and owns the credential
	// store (credentials never live in testorama.toml — refused there).
	Imports Imports
	// Gates carries the quality-gate deployment bound (add-quality-
	// gates): the per-policy rule cap. Zero values mean the code default
	// (100) — hand-built configs get the safe baseline without filling it
	// in. The TOML [gates] section sets it at boot.
	Gates Gates
	// Trackers carries the issue-tracker plane's hardening knobs
	// (catch-up review #4 F2). The base_url scheme gate (absolute
	// http(s) only) is ALWAYS on — enforced in the tracker package at
	// both def layers; this section's netguard knob is the opt-in
	// private-destination denial for the outbound fetch lane. Boot-time
	// only (testorama.toml [trackers]); restart to apply.
	Trackers Trackers
	// Analytics carries the deployment's GLOBAL analytics wiring
	// (openspec add-pluggable-analytics; testorama.toml [analytics] /
	// TESTORAMA_ANALYTICS_*). The zero-telemetry law: the default
	// (provider "none") injects nothing into the SPA shell, forwards
	// nothing, and makes exactly zero outbound requests. Boot-time only;
	// restart to apply.
	Analytics Analytics
	// Errors carries the Sentry-compatible error-tracking DSN
	// (openspec add-pluggable-analytics; testorama.toml [errors] /
	// TESTORAMA_ERRORS_DSN). Empty = both SDKs (Go backend + SPA) stay
	// compiled-in no-ops. Boot-time only; restart to apply.
	Errors Errors
	// ConfigFile is the testorama.toml that participated in this
	// resolution ("" = none — env-only configuration; discovery in
	// file.go). Boot-time layer: no hot reload, env always wins.
	ConfigFile string
	// ConfigOrigin names where ConfigFile came from: "explicit"
	// (--config), "cwd", "xdg" or "system" (doctor reports it).
	ConfigOrigin string
	// FileWarnings carries the config-file discovery warnings (loud, not
	// fatal — add-config-ux): e.g. testorama.toml and .testorama.toml
	// both existing in the same directory (the canonical name won, the
	// dotfile was ignored). Callers with a UI (serve, doctor) surface
	// them at boot/report time.
	FileWarnings []string
	// FileSet names the environment variables whose value came from the
	// config file — the precedence resolver labels these keys' source
	// "file" (EnvSet marks the env layer; spec 09 + add-config-file).
	// Knobs without an env var (auth.anonymous_read) are recorded
	// path-keyed instead of env-keyed.
	FileSet map[string]bool
	// EnvSet names the environment variables explicitly set for this
	// resolution — the precedence resolver skips config-dir values for
	// these keys (env wins over dir, spec 09).
	EnvSet map[string]bool
}

const (
	defaultMaxBodyMB = 100
	defaultMaxFileMB = 50
	defaultMaxParts  = 20000
	defaultZipFactor = 10
	// defaultMaxBatchFiles (add-chunked-uploads): above today's real-world
	// single-batch shapes (the biggest organic upload is ~2.7k results; the
	// multipart parts cap sits at the same 20k line) while low enough that
	// the 50k pathology (288s-1197s writer holds) can never be POSTed.
	defaultMaxBatchFiles = 20000
	// defaultPackCeilingKB (add-ingest-batch-packs, design §10 ruling 1):
	// the client's threshold ("< 64 KB?") and the bound on a member's size
	// are one number; a result file is 1–10 KB, and an attachment above
	// 64 KiB is mostly compressed media the blob plane dedups across runs,
	// so the ceiling packs the per-object cost where it bites.
	defaultPackCeilingKB = 64
)

// Role values (spec 09 growth path: same binary, roles split api/worker).
// The tokens live in cfgfile (file-layer validation needs them without
// importing this package); these aliases keep the exported surface.
const (
	RoleAll    = cfgfile.RoleAll
	RoleAPI    = cfgfile.RoleAPI
	RoleWorker = cfgfile.RoleWorker
)

// SSE notify modes (TESTORAMA_SSE_NOTIFY; see Config.SSENotify — the
// outbox LISTEN/NOTIFY bridge selector, openspec add-serverless-deploy).
const (
	SSENotifyAuto = "auto"
	SSENotifyOn   = "on"
	SSENotifyOff  = "off"
)

// ValidSSENotifyMode reports whether v is a legal TESTORAMA_SSE_NOTIFY
// token (the boot-time validation's shared law).
func ValidSSENotifyMode(v string) bool {
	return v == SSENotifyAuto || v == SSENotifyOn || v == SSENotifyOff
}

// RunsJobs reports whether the role set runs background jobs (worker).
// The empty role (hand-built configs, pre-dating the knob) means all —
// the spec-09 single-box default.
func RunsJobs(role string) bool { return role == "" || role == RoleAll || role == RoleWorker }

// ServesHTTP reports whether the role set serves HTTP (api); the empty
// role means all (see RunsJobs).
func ServesHTTP(role string) bool { return role == "" || role == RoleAll || role == RoleAPI }

// Auth mode values (spec 08). Tokens aliased from cfgfile (see the
// role block above for why).
const (
	AuthNone        = cfgfile.AuthNone
	AuthSingleAdmin = cfgfile.AuthSingleAdmin
	AuthKeys        = cfgfile.AuthKeys
)

// DefaultOIDCScopes is the scope set requested at the authorize endpoint
// when auth.oidc_scopes / TESTORAMA_OIDC_SCOPES is unset: "openid"
// (discovery — required by ValidateOIDCScopes), "profile" and "email"
// (the identity mapping needs the verified email claim from userinfo).
var DefaultOIDCScopes = []string{"openid", "profile", "email"}

// OIDCConfigured reports whether OIDC single sign-on is on (both the
// issuer and the client id set — the pair is enforced at every layer).
func (c *Config) OIDCConfigured() bool {
	return c.OIDCIssuerURL != "" && c.OIDCClientID != ""
}

// MCPOIDCConfigured reports whether the OIDC resource-server lane is on
// (issuer + audience set — the pair is enforced at every layer).
func (c *Config) MCPOIDCConfigured() bool {
	return c.MCPOIDCIssuerURL != "" && c.MCPOIDCAudience != ""
}

// validateMCPOIDCMerged validates the MERGED resource-server knobs plus
// the cross-checks only the merged view can see (the login-plane law,
// mirrored): pair, issuer shape, audience shape — and the auth-mode
// dependency. The lane maps tokens onto USER principals; auth mode none
// has no user plane, so the knobs refuse to boot there instead of
// mounting a lane that could never resolve anyone.
func validateMCPOIDCMerged(c *Config) error {
	issuer, audience := c.MCPOIDCIssuerURL, c.MCPOIDCAudience
	if issuer == "" && audience == "" && c.MCPOIDCClientID == "" {
		return nil // OFF — nothing to validate
	}
	const knobs = "(auth.mcp_oidc_issuer_url / auth.mcp_oidc_audience / TESTORAMA_MCP_OIDC_ISSUER_URL / TESTORAMA_MCP_OIDC_AUDIENCE)"
	// The pair law, client-id aware: any lone half — including a
	// client id with no issuer — refuses as a pair violation (never as
	// a confusing empty-issuer shape error).
	if issuer == "" || audience == "" {
		return fmt.Errorf("config: oidc resource server: mcp oidc issuer and audience must be set together (got issuer=%q audience=%q client=%q) %s",
			issuer, audience, c.MCPOIDCClientID, knobs)
	}
	if err := cfgfile.ValidateOIDCIssuer(issuer); err != nil {
		return fmt.Errorf("config: TESTORAMA_MCP_OIDC_ISSUER_URL (or auth.mcp_oidc_issuer_url): %w", err)
	}
	if err := cfgfile.ValidateMCPOIDCAudience(audience); err != nil {
		return fmt.Errorf("config: TESTORAMA_MCP_OIDC_AUDIENCE (or auth.mcp_oidc_audience): %w", err)
	}
	if c.MCPOIDCClientID != "" && strings.TrimSpace(c.MCPOIDCClientID) != c.MCPOIDCClientID {
		return fmt.Errorf("config: TESTORAMA_MCP_OIDC_CLIENT_ID (or auth.mcp_oidc_client_id): the client id must be a clean token (no surrounding whitespace), got %q", c.MCPOIDCClientID)
	}
	if c.AuthMode == AuthNone {
		return fmt.Errorf(
			"config: the oidc resource server %s needs the user plane: auth.mode is none. Set auth.mode keys (or single-admin) too — bearer tokens map onto existing users, and mode none has none", knobs)
	}
	return nil
}

// validateOIDCProvisioning validates the six just-in-time provisioning
// keys on the MERGED (file + env) view (add-oidc-jit-provisioning, the
// config spec's letter): a malformed value fails the boot HERE, naming
// its key and — for the map — the entry, never a sign-in. Each key
// needs the single sign-on pair; the map and the required value need
// the claim; the take-over flag needs the map; the claim name and the
// required value carry their shapes; the default role is one of the
// five; the map parses (auth.ParseOIDCRoleMap, the same parser the
// server builds its policy with).
func validateOIDCProvisioning(c *Config) error {
	type knob struct{ file, env string }
	knobs := []struct {
		knob
		set bool
	}{
		{knob{"oidc_auto_create_users", "TESTORAMA_OIDC_AUTO_CREATE_USERS"}, c.OIDCAutoCreateUsers},
		{knob{"oidc_roles_claim", "TESTORAMA_OIDC_ROLES_CLAIM"}, c.OIDCRolesClaim != ""},
		{knob{"oidc_org_role_map", "TESTORAMA_OIDC_ORG_ROLE_MAP"}, c.OIDCOrgRoleMap != ""},
		{knob{"oidc_default_role", "TESTORAMA_OIDC_DEFAULT_ROLE"}, c.OIDCDefaultRole != "" && c.OIDCDefaultRole != auth.OrgViewer},
		{knob{"oidc_require_claim", "TESTORAMA_OIDC_REQUIRE_CLAIM"}, c.OIDCRequireClaim != ""},
		{knob{"oidc_takeover_existing", "TESTORAMA_OIDC_TAKEOVER_EXISTING"}, c.OIDCTakeoverExisting},
	}
	anySet := false
	var names []string
	for _, k := range knobs {
		if k.set {
			anySet = true
			names = append(names, k.env+" (or auth."+k.file+")")
		}
	}
	if !anySet {
		return nil // OFF — nothing to validate
	}
	if !c.OIDCConfigured() {
		return fmt.Errorf(
			"config: the oidc provisioning keys need the single sign-on pair (auth.oidc_issuer_url + auth.oidc_client_id / TESTORAMA_OIDC_ISSUER_URL + TESTORAMA_OIDC_CLIENT_ID); set with the door off: %s",
			strings.Join(names, ", "))
	}
	if c.OIDCRolesClaim != "" {
		if err := cfgfile.ValidateOIDCRolesClaim(c.OIDCRolesClaim); err != nil {
			return fmt.Errorf("config: TESTORAMA_OIDC_ROLES_CLAIM (or auth.oidc_roles_claim): %w", err)
		}
	}
	if c.OIDCOrgRoleMap != "" && c.OIDCRolesClaim == "" {
		return fmt.Errorf("config: TESTORAMA_OIDC_ORG_ROLE_MAP (or auth.oidc_org_role_map) needs the claim it reads: set TESTORAMA_OIDC_ROLES_CLAIM (or auth.oidc_roles_claim)")
	}
	if _, err := auth.ParseOIDCRoleMap(c.OIDCOrgRoleMap); err != nil {
		return fmt.Errorf("config: TESTORAMA_OIDC_ORG_ROLE_MAP (or auth.oidc_org_role_map): %w", err)
	}
	if !auth.ValidOrgRole(c.OIDCDefaultRole) {
		return fmt.Errorf("config: TESTORAMA_OIDC_DEFAULT_ROLE (or auth.oidc_default_role): unknown org role %q (want one of %s)", c.OIDCDefaultRole, strings.Join(auth.OrgRoles, "|"))
	}
	if c.OIDCRequireClaim != "" {
		if c.OIDCRolesClaim == "" {
			return fmt.Errorf("config: TESTORAMA_OIDC_REQUIRE_CLAIM (or auth.oidc_require_claim) needs the claim it reads: set TESTORAMA_OIDC_ROLES_CLAIM (or auth.oidc_roles_claim)")
		}
		if err := cfgfile.ValidateOIDCRequireClaim(c.OIDCRequireClaim); err != nil {
			return fmt.Errorf("config: TESTORAMA_OIDC_REQUIRE_CLAIM (or auth.oidc_require_claim): %w", err)
		}
	}
	if c.OIDCTakeoverExisting && c.OIDCOrgRoleMap == "" {
		return fmt.Errorf("config: TESTORAMA_OIDC_TAKEOVER_EXISTING (or auth.oidc_takeover_existing) needs the role map: set TESTORAMA_OIDC_ORG_ROLE_MAP (or auth.oidc_org_role_map)")
	}
	return nil
}

// validateOIDCMerged runs the shared OIDC validators over the MERGED
// view (defaults+file+env), plus the cross-check only the merged view
// can see: the auth-mode dependency (OIDC mints login-plane sessions —
// auth=none has no login plane, so the knobs refuse to boot there
// instead of mounting a dead door). The pair/issuer/scope laws live in
// cfgfile (one law for the env and file spellings; that layer validates
// its own values with file context, this re-checks the merged result).
func validateOIDCMerged(c *Config) error {
	issuer, client := c.OIDCIssuerURL, c.OIDCClientID
	if issuer == "" && client == "" {
		return nil // OFF — nothing to validate
	}
	const knobs = "(auth.oidc_issuer_url / auth.oidc_client_id / TESTORAMA_OIDC_ISSUER_URL / TESTORAMA_OIDC_CLIENT_ID)"
	if err := cfgfile.ValidateOIDCPair(issuer, client); err != nil {
		return fmt.Errorf("config: oidc login: %w %s", err, knobs)
	}
	if err := cfgfile.ValidateOIDCIssuer(issuer); err != nil {
		return fmt.Errorf("config: TESTORAMA_OIDC_ISSUER_URL (or auth.oidc_issuer_url): %w", err)
	}
	if err := cfgfile.ValidateOIDCScopes(c.OIDCScopes); err != nil {
		return fmt.Errorf("config: TESTORAMA_OIDC_SCOPES (or auth.oidc_scopes): %w", err)
	}
	if c.AuthMode == AuthNone {
		return fmt.Errorf(
			"config: oidc login %s needs the user login plane: auth.mode is none. Set auth.mode keys (or single-admin) too — OIDC mints login sessions, and mode none has no login surface", knobs)
	}
	return nil
}

// envKeys are the knobs the precedence resolver overlays with config-dir
// values when the environment did not set them (spec 09: one env var never
// overrides only part of a file's domain — env switches are coarse).
var envKeys = []string{
	"TESTORAMA_ADDR", "TESTORAMA_DB", "TESTORAMA_STORAGE", "TESTORAMA_STORAGE_COLD", "TESTORAMA_AUTH",
	"TESTORAMA_ADMIN_TOKEN", "TESTORAMA_KEY_PEPPER", "TESTORAMA_BASE_URL",
	"TESTORAMA_MAX_BODY", "TESTORAMA_MAX_FILE", "TESTORAMA_MAX_PARTS",
	"TESTORAMA_ZIP_FACTOR", "TESTORAMA_API_VERSION", "TESTORAMA_TRUSTED_PROXIES",
	"TESTORAMA_PACK_CEILING_KB",
}

// collectEnvSet records which of the overlay-relevant env vars are set.
func collectEnvSet() map[string]bool {
	set := map[string]bool{}
	for _, k := range envKeys {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			set[k] = true
		}
	}
	return set
}

// FromEnv resolves the process configuration: defaults < config file
// (testorama.toml — discovered, or pinned by --config via
// SetExplicitConfigFile) < env. The config dir (spec 09) overlays
// between file and env via the Manager. Env ALWAYS wins over the file
// (CI-safe: env is injected into containers that also mount a file).
func FromEnv() (*Config, error) {
	path, origin, warnings, derr := discoverConfigFile()
	if derr != nil {
		return nil, derr
	}
	var root *fileRoot
	if path != "" {
		var ferr error
		if root, ferr = loadConfigFile(path); ferr != nil {
			return nil, ferr
		}
	}
	c := defaultConfig()
	if root != nil {
		if aerr := applyFileRoot(root, c, path); aerr != nil {
			return nil, aerr
		}
	}
	if err := applyEnv(c); err != nil {
		return nil, err
	}
	c.ConfigFile, c.ConfigOrigin, c.FileWarnings = path, origin, warnings
	return c, nil
}

// FromEnvOnly resolves the process configuration from defaults + env
// with NO config-file discovery and NO config-dir overlay (openspec
// add-serverless-deploy task 2: env-only config — the serverless flavor
// never reads testorama.toml on its cold path; containers get injected
// env, a mounted file would be silent state). Every knob keeps its env
// spelling and validation — this is the same resolver minus the file
// layers, not a second config surface.
func FromEnvOnly() (*Config, error) {
	c := defaultConfig()
	if err := applyEnv(c); err != nil {
		return nil, err
	}
	c.ConfigFile, c.ConfigOrigin = "", "" // no file participated
	c.FileWarnings = nil
	return c, nil
}

// Defaults returns a fresh copy of the built-in baseline (the same
// single source of truth the JSON Schema cross-checks against). The
// `testo init` starter file is rendered from it, so the generated file
// can never drift from what the loader would boot with.
func Defaults() *Config { return defaultConfig() }

// StorageOptions builds the S3 backend's boot-time settings from the
// config (openspec add-storage-backpressure, design section 7): the write
// bound and its wait, the slow-storage WARN's threshold. Every production
// storage.OpenWith site passes it; the fs backend ignores it. config may
// import storage, never the reverse.
func (c *Config) StorageOptions() storage.OpenOptions {
	return storage.OpenOptions{
		MaxInflight:  c.StorageMaxInflight,
		InflightWait: c.StorageInflightWait,
		SlowP95MS:    c.StorageSlowP95MS,
	}
}

// defaultConfig is the built-in baseline every layer overlays
// (spec 02 limits, spec 08 auth defaults, spec 05 timing windows).
func defaultConfig() *Config {
	return &Config{
		Addr:                "127.0.0.1:0",
		DBURL:               "sqlite://data/testorama.db",
		StorageURL:          "fs://data",
		DiskCapRatio:        0.90,
		StorageMaxInflight:  storage.DefaultMaxInflight,
		StorageInflightWait: storage.DefaultInflightWait,
		StorageSlowP95MS:    storage.DefaultSlowP95MS,
		AutoCreateProjects:  true,
		HeartbeatTimeout:    15 * time.Minute,
		IngestBatchTimeout:  10 * time.Minute,
		SweepInterval:       30 * time.Second,
		SSEPollInterval:     200 * time.Millisecond,
		SSEHeartbeat:        15 * time.Second,
		SSENotify:           SSENotifyAuto,
		EventWindow:         4096,
		ExportCapRows:       100000,
		ExportJobTTL:        15 * time.Minute,
		MaxExportJobs:       2,
		AuthMode:            AuthNone,
		OIDCDefaultRole:     auth.OrgViewer,
		MigrateOnBoot:       true,
		RateIngestPerMin:    100,
		RateReadPerMin:      600,
		MetricsMaxSeries:    obs.DefaultMaxSeries,
		OTelEndpoint:        obs.OTelOff,
		Roles:               RoleAll,
		Imports:             DefaultImports(),
		Gates:               DefaultGates(),
		Analytics:           Analytics{Provider: cfgfile.AnalyticsNone},
		Limits: Limits{
			MaxBodyBytes:      int64(defaultMaxBodyMB) << 20,
			MaxFileBytes:      int64(defaultMaxFileMB) << 20,
			MaxMultipartParts: defaultMaxParts,
			ZipBombFactor:     defaultZipFactor,
			MaxBatchFiles:     defaultMaxBatchFiles,
			PackCeilingKB:     defaultPackCeilingKB,
		},
	}
}

// Imports is the remote-import knob set (add-remote-import D3). The
// values here are the SERVER-side defaults; the importfmt package's own
// fetch defaults mirror them. MaxAttachmentBytes 0 = no attachment gate
// (oversized attachments then only fail against MaxFileBytes, as an
// error — the gate is what makes skipping non-fatal).
type Imports struct {
	// AllowPrivateHosts opts into private destinations for server-side
	// import fetches (loopback, RFC1918, link-local, …). Default false —
	// the SSRF guard refuses them. Flippable at runtime through
	// imports.yaml in the config dir (hot-reload lane).
	AllowPrivateHosts bool
	// MaxAttachmentBytes gates attachments during import (oversized →
	// skipped + recorded, never fatal). 0 = no gate. A request may lower
	// it (max_attachment_bytes) but never raise it above this ceiling.
	MaxAttachmentBytes int64
	// MaxFileBytes caps any single fetched file (hard error over).
	MaxFileBytes int64
	// MaxTotalBytes caps the summed import size (hard error over).
	MaxTotalBytes int64
	// MaxFiles caps the number of files one import may emit.
	MaxFiles int
	// RequestTimeout bounds each HTTP request an import makes.
	RequestTimeout time.Duration
	// Concurrency is the import walk's worker-pool width (openspec
	// add-import-parallel): file fetches run in parallel (bounded,
	// order-preserving — batch composition and resume keys are
	// unchanged). Env: TESTORAMA_IMPORT_CONCURRENCY, validated at
	// boot, bounds 1..16, default 6. File-schema v1 is env-only (no
	// testorama.toml spelling yet).
	Concurrency int
	// RefSaltURL salts executor-derived import refs with the source URL
	// (add-remote-import identity, ref-collision steer): when true, a
	// tier-2 ref becomes '<job>#<order>@<8hex>' where the 8hex is the
	// sha256 prefix of the normalized URL — the SAME hash the UP-
	// assignment mints. Same-URL re-imports still converge; two branch
	// jobs sharing buildName and buildOrder (different artifact URLs) get
	// distinct runs. Default false — the Allure-canonical job#order
	// semantics stay for well-formed buildNames. Explicit refs and UP-
	// assignments are never salted. A per-project project_settings row
	// (imports.ref_salt_url, read through the settings GET seam) wins
	// over this global value.
	RefSaltURL bool
}

// Gates is the quality-gate knob set (openspec add-quality-gates).
// Policy DEFINITIONS live per project (gate_policies, the API plane);
// this is the deployment-wide shape bound only.
type Gates struct {
	// MaxRules caps one project's gate-policy rule count
	// (TESTORAMA_GATE_MAX_RULES, default 100). A policy write above the
	// cap refuses with 400; existing policies are never truncated.
	MaxRules int
}

// DefaultGates returns the gate-policy baseline.
func DefaultGates() Gates { return Gates{MaxRules: 100} }

// WithDefaults floors a zero MaxRules onto the default (hand-built
// configs and partial file sections normalize to the safe baseline).
func (g Gates) WithDefaults() Gates {
	if g.MaxRules <= 0 {
		return DefaultGates()
	}
	return g
}

// DefaultImports returns the safe remote-import baseline: private hosts
// denied, no attachment gate, importfmt's fetch caps. Zero-value Imports
// (hand-built configs) normalize to exactly this view.
func DefaultImports() Imports {
	return Imports{
		AllowPrivateHosts: false,
		MaxFileBytes:      64 << 20,
		MaxTotalBytes:     512 << 20,
		MaxFiles:          10000,
		RequestTimeout:    30 * time.Second,
		Concurrency:       6,
	}
}

// clampImportConcurrency floors a hand-built Concurrency into the
// knob's bounds (1..16 — importfmt's pool bounds; keep the two in
// sync).
func clampImportConcurrency(n int) int {
	if n < 1 {
		return 1
	}
	if n > 16 {
		return 16
	}
	return n
}

// WithDefaults normalizes a zero/partial Imports view onto the safe
// baseline (per-field: zero keeps the default; a smaller non-zero cap
// stays, a larger one stays too — the resolver layers explicitly).
func (i Imports) WithDefaults() Imports {
	d := DefaultImports()
	if i.MaxFileBytes > 0 {
		d.MaxFileBytes = i.MaxFileBytes
	}
	if i.MaxTotalBytes > 0 {
		d.MaxTotalBytes = i.MaxTotalBytes
	}
	if i.MaxFiles > 0 {
		d.MaxFiles = i.MaxFiles
	}
	if i.RequestTimeout > 0 {
		d.RequestTimeout = i.RequestTimeout
	}
	if i.Concurrency != 0 {
		// Hand-built views normalize into the knob's bounds (the env
		// spelling is validated loudly at boot; this is the defensive
		// floor for programmatic configs — zero keeps the default, any
		// non-zero value clamps minimally into 1..16 like importfmt).
		d.Concurrency = clampImportConcurrency(i.Concurrency)
	}
	d.MaxAttachmentBytes = i.MaxAttachmentBytes // 0 = no gate, a legal value
	d.AllowPrivateHosts = i.AllowPrivateHosts
	d.RefSaltURL = i.RefSaltURL
	return d
}

// Trackers is the issue-tracker plane's knob set (fix-b4-musts
// B4-02). The safe-by-default posture is GUARDED: every outbound
// tracker fetch dials through the SSRF netguard, private destinations
// refuse, redirects stay same-host. On-prem Jira Data Center and other
// private targets are admitted through the operator allowlist below —
// the config plane's explicit choice, never a tenant-writable one.
type Trackers struct {
	// AllowPrivateHosts names hosts ("jira.corp.local"), IP literals
	// and CIDRs whose private destinations the tracker egress may dial
	// ([trackers] allow_private_hosts in testorama.toml; config-plane
	// only, boot-time, restart applies). Everything outside the list
	// keeps the default-deny private posture; the refusal error names
	// this key so on-prem operators land on the fix directly.
	AllowPrivateHosts []string
}

// Analytics is the [analytics] section (openspec add-pluggable-
// analytics): the deployment's GLOBAL web/TUI analytics wiring. One
// deployment = one config — infrastructure concern, not product. The
// zero value (Provider "" or "none") means ZERO telemetry: no script
// injection, no event forwarding, no outbound requests at all.
type Analytics struct {
	// Provider is the analytics provider token: "none" (default),
	// "umami" or "plausible" (the NATIVE compiled-in providers). Every
	// other tool is a plugin build, never a config token.
	Provider string
	// ScriptURL is the provider's script URL, injected into the SPA
	// shell <head> when a native provider is set (http(s) only; the
	// plausible adapter requires the manual script variant).
	ScriptURL string
	// SiteID is the tool's site/website id (umami website id, plausible
	// domain) — public by design, never a user identifier.
	SiteID string
}

// Errors is the [errors] section (openspec add-pluggable-analytics):
// Sentry-compatible error tracking (Sentry SaaS or self-hosted
// GlitchTip). Empty DSN = off.
type Errors struct {
	// DSN is the Sentry-compatible DSN; empty = no error tracking.
	DSN string
}

// applyEnv overlays the process environment onto a base config
// (defaults, or defaults+file): every knob falls back to the base value
// when its env var is unset, so env unconditionally wins over the file.
func applyEnv(c *Config) error {
	maxBodyMB, err := envInt("TESTORAMA_MAX_BODY", int(c.Limits.MaxBodyBytes>>20))
	if err != nil {
		return err
	}
	maxFileMB, err := envInt("TESTORAMA_MAX_FILE", int(c.Limits.MaxFileBytes>>20))
	if err != nil {
		return err
	}
	maxParts, err := envInt("TESTORAMA_MAX_PARTS", int(c.Limits.MaxMultipartParts))
	if err != nil {
		return err
	}
	zipFactor, err := envInt("TESTORAMA_ZIP_FACTOR", int(c.Limits.ZipBombFactor))
	if err != nil {
		return err
	}
	maxBatchFiles, err := envInt("TESTORAMA_MAX_BATCH_FILES", c.Limits.MaxBatchFiles)
	if err != nil {
		return err
	}
	if maxBatchFiles < 0 {
		return fmt.Errorf("config: TESTORAMA_MAX_BATCH_FILES must be ≥ 0 (0 = uncapped), got %d", maxBatchFiles)
	}
	// The pack ceiling (add-ingest-batch-packs): 0 turns packing off, so
	// the legal range is ≥ 0, not the strictly-positive caps'.
	packCeilingKB, err := envInt("TESTORAMA_PACK_CEILING_KB", c.Limits.PackCeilingKB)
	if err != nil {
		return err
	}
	if packCeilingKB < 0 {
		return fmt.Errorf("config: TESTORAMA_PACK_CEILING_KB must be ≥ 0 (0 = packing off), got %d", packCeilingKB)
	}
	// Quality-gate rule cap (add-quality-gates): validated here so a typo
	// fails at boot, not at the first policy PUT.
	gateMaxRules, err := envInt("TESTORAMA_GATE_MAX_RULES", c.Gates.MaxRules)
	if err != nil {
		return err
	}
	if gateMaxRules < 1 || gateMaxRules > 10000 {
		return fmt.Errorf("config: TESTORAMA_GATE_MAX_RULES must be in 1..10000, got %d", gateMaxRules)
	}
	eventWindow, err := envInt("TESTORAMA_EVENT_WINDOW", c.EventWindow)
	if err != nil {
		return err
	}
	exportCap, err := envInt("TESTORAMA_EXPORT_CAP", c.ExportCapRows)
	if err != nil {
		return err
	}
	maxExportJobs, err := envInt("TESTORAMA_MAX_EXPORT_JOBS", c.MaxExportJobs)
	if err != nil {
		return err
	}
	heartbeatTimeout, err := envDur("TESTORAMA_HEARTBEAT_TIMEOUT", c.HeartbeatTimeout)
	if err != nil {
		return err
	}
	// The storage write bound and its wait (add-storage-backpressure):
	// validated here so a typo fails at boot, not at the first busy write.
	// The two knobs where 0 is legal (no bound; the WARN off) are ≥ 0, the
	// rest are range-checked the same way from both spellings.
	maxInflight, err := envInt("TESTORAMA_STORAGE_MAX_INFLIGHT", c.StorageMaxInflight)
	if err != nil {
		return err
	}
	if maxInflight < 0 {
		return fmt.Errorf("config: storage.max_inflight (TESTORAMA_STORAGE_MAX_INFLIGHT) must be ≥ 0 (0 = no bound on concurrent storage writes), got %d", maxInflight)
	}
	inflightWait, err := envDur("TESTORAMA_STORAGE_INFLIGHT_WAIT", c.StorageInflightWait)
	if err != nil {
		return err
	}
	if inflightWait < 100*time.Millisecond {
		return fmt.Errorf("config: storage.inflight_wait (TESTORAMA_STORAGE_INFLIGHT_WAIT) must be a duration >= 100ms (the wait a write gives the bound), got %q", inflightWait.String())
	}
	slowP95MS, err := envInt("TESTORAMA_STORAGE_SLOW_P95_MS", c.StorageSlowP95MS)
	if err != nil {
		return err
	}
	if slowP95MS < 0 {
		return fmt.Errorf("config: storage.slow_p95_ms (TESTORAMA_STORAGE_SLOW_P95_MS) must be ≥ 0 (0 = the slow-storage WARN off), got %d", slowP95MS)
	}
	batchTimeout, err := envDur("TESTORAMA_INGEST_BATCH_TIMEOUT", c.IngestBatchTimeout)
	if err != nil {
		return err
	}
	if batchTimeout < time.Second {
		return fmt.Errorf("config: ingest.batch_timeout (TESTORAMA_INGEST_BATCH_TIMEOUT) must be a duration >= 1s, got %q", batchTimeout.String())
	}
	// The budget must stay under the lease grace, so a detached batch never
	// outlives its run's lease. An EXPLICIT budget at or over the heartbeat
	// fails on the MERGED view, so the file spelling fails exactly like the
	// env spelling (the tls.redirect_http precedent), naming both keys and
	// both env spellings. The DEFAULT budget follows a shorter lease instead
	// (two thirds of it): a deployment that only lowers the heartbeat keeps
	// booting, under the lease by construction. The derivation keeps the
	// 1s minimum (the spec's own words): two thirds of a heartbeat under
	// 1.5s is under it, and no budget of 1s or more stays under such a
	// heartbeat, so boot fails naming both keys and both spellings.
	if batchTimeout >= heartbeatTimeout {
		explicit := strings.TrimSpace(os.Getenv("TESTORAMA_INGEST_BATCH_TIMEOUT")) != "" || c.FileSet["TESTORAMA_INGEST_BATCH_TIMEOUT"]
		if explicit {
			return fmt.Errorf("config: ingest.batch_timeout (TESTORAMA_INGEST_BATCH_TIMEOUT) must be under ingest.heartbeat_timeout (TESTORAMA_HEARTBEAT_TIMEOUT): a detached batch must never outlive its run's lease, got %q with heartbeat %q", batchTimeout.String(), heartbeatTimeout.String())
		}
		batchTimeout = heartbeatTimeout * 2 / 3
		if batchTimeout < time.Second {
			return fmt.Errorf("config: ingest.batch_timeout (TESTORAMA_INGEST_BATCH_TIMEOUT) must be a duration >= 1s and under ingest.heartbeat_timeout (TESTORAMA_HEARTBEAT_TIMEOUT): the default follows a shorter heartbeat at two thirds of it, %q under a %q heartbeat; raise the heartbeat or set a budget of at least 1s under it", batchTimeout.String(), heartbeatTimeout.String())
		}
	}
	sweepInterval, err := envDur("TESTORAMA_SWEEP_INTERVAL", c.SweepInterval)
	if err != nil {
		return err
	}
	ssePoll, err := envDur("TESTORAMA_SSE_POLL", c.SSEPollInterval)
	if err != nil {
		return err
	}
	// SSE keepalive (add-serverless-deploy task 6): >= 1s — the comment
	// ticker runs per connected stream, so sub-second values are a
	// self-inflicted flood, never a legit platform-timeout answer.
	sseHeartbeat, err := envDur("TESTORAMA_SSE_HEARTBEAT", c.SSEHeartbeat)
	if err != nil {
		return err
	}
	if sseHeartbeat < time.Second {
		return fmt.Errorf("config: TESTORAMA_SSE_HEARTBEAT must be a duration >= 1s (platform keepalive), got %q", sseHeartbeat.String())
	}
	exportTTL, err := envDur("TESTORAMA_EXPORT_TTL", c.ExportJobTTL)
	if err != nil {
		return err
	}
	rateIngest, err := envInt("TESTORAMA_RATE_INGEST", c.RateIngestPerMin)
	if err != nil {
		return err
	}
	rateRead, err := envInt("TESTORAMA_RATE_READ", c.RateReadPerMin)
	if err != nil {
		return err
	}
	// Import walk concurrency (add-import-parallel): validated here so
	// a typo fails at boot, not at the first remote import — the house
	// knob discipline (bounds mirror internal/importfmt's pool).
	importConcurrency, err := envInt("TESTORAMA_IMPORT_CONCURRENCY", c.Imports.Concurrency)
	if err != nil {
		return err
	}
	if importConcurrency < 1 || importConcurrency > 16 {
		return fmt.Errorf("config: TESTORAMA_IMPORT_CONCURRENCY must be in 1..16, got %d", importConcurrency)
	}
	// Observability knobs (spec 11; env-only in v1 — no config-dir schema
	// yet). The OTel endpoint is validated here so a typo fails at boot,
	// not at first scrape; the file layer validates its own values at
	// load (file.go) with file-context errors.
	otelEndpoint, err := obs.NormalizeOTelEndpoint(envOr("TESTORAMA_OTEL", c.OTelEndpoint))
	if err != nil {
		return err
	}
	metricsMaxSeries, err := envInt("TESTORAMA_METRICS_MAX_SERIES", c.MetricsMaxSeries)
	if err != nil {
		return err
	}
	authMode := envOr("TESTORAMA_AUTH", c.AuthMode)
	if !ValidAuthMode(authMode) {
		return fmt.Errorf("config: TESTORAMA_AUTH must be one of none|single-admin|keys, got %q", authMode)
	}
	roles := envOr("TESTORAMA_ROLES", c.Roles)
	if !ValidRole(roles) {
		return fmt.Errorf("config: TESTORAMA_ROLES must be one of api|worker|all, got %q", roles)
	}
	c.Addr = envOr("TESTORAMA_ADDR", c.Addr)
	c.DBURL = envOr("TESTORAMA_DB", c.DBURL)
	c.StorageURL = envOr("TESTORAMA_STORAGE", c.StorageURL)
	c.StorageColdURL = envOr("TESTORAMA_STORAGE_COLD", c.StorageColdURL)
	c.AutoCreateProjects = envBool("TESTORAMA_AUTO_CREATE_PROJECTS", c.AutoCreateProjects)
	c.PublicAttachments = envBool("TESTORAMA_PUBLIC_ATTACHMENTS", c.PublicAttachments)
	c.MigrateOnBoot = envBool("TESTORAMA_MIGRATE_ON_BOOT", c.MigrateOnBoot)
	c.InsecureBind = envBool("TESTORAMA_AUTH_INSECURE_BIND", c.InsecureBind)
	// Mode-none Host/Origin gate allowlist (fix-b4-musts B4-04):
	// explicit hostnames past the loopback defaults. Validated here so a
	// typo fails at boot, not at the first foreign-Host 421.
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_AUTH_ALLOWED_HOSTS")); v != "" {
		c.AuthAllowedHosts = splitCommaList(v)
	}
	for _, h := range c.AuthAllowedHosts {
		h = strings.TrimSpace(h)
		if h == "" || strings.ContainsAny(h, "/?#") {
			return fmt.Errorf("config: TESTORAMA_AUTH_ALLOWED_HOSTS entries must be bare hostnames (got %q)", h)
		}
	}
	// Proxy trust (add-tls): validated here so a typo fails at boot, not
	// at the first spoofed header. Unset keeps the file layer's list.
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_TRUSTED_PROXIES")); v != "" {
		c.TrustedProxies = splitCommaList(v)
	}
	if _, err := auth.NewProxyTrust(c.TrustedProxies); err != nil {
		return fmt.Errorf("config: TESTORAMA_TRUSTED_PROXIES (or server.trusted_proxies): %w", err)
	}
	// TLS (add-tls): static cert/key pair; both-or-neither is checked
	// after the merge so a file+env mix-up fails with one clear error.
	c.TLSCertFile = envOr("TESTORAMA_TLS_CERT_FILE", c.TLSCertFile)
	c.TLSKeyFile = envOr("TESTORAMA_TLS_KEY_FILE", c.TLSKeyFile)
	c.TLSRedirectHTTP = envBool("TESTORAMA_TLS_REDIRECT_HTTP", c.TLSRedirectHTTP)
	if err := ValidateTLSCertPair(c.TLSCertFile, c.TLSKeyFile); err != nil {
		return err
	}
	// redirect_http without a cert/key pair would silently no-op: the
	// :80 listener only exists when TLS is on (serve wires it under the
	// same condition). Validated here on the MERGED view so the file
	// spelling fails exactly like the env spelling.
	if err := ValidateTLSRedirect(c.TLSRedirectHTTP, c.TLSCertFile, c.TLSKeyFile); err != nil {
		return err
	}
	c.HeartbeatTimeout = heartbeatTimeout
	c.StorageMaxInflight = maxInflight
	c.StorageInflightWait = inflightWait
	c.StorageSlowP95MS = slowP95MS
	c.IngestBatchTimeout = batchTimeout
	c.SweepInterval = sweepInterval
	c.SSEPollInterval = ssePoll
	c.SSEHeartbeat = sseHeartbeat
	c.EventWindow = eventWindow
	c.ExportCapRows = exportCap
	c.ExportJobTTL = exportTTL
	c.MaxExportJobs = maxExportJobs
	c.APIVersion = envOr("TESTORAMA_API_VERSION", c.APIVersion)
	c.AuthMode = authMode
	c.AdminToken = envOr("TESTORAMA_ADMIN_TOKEN", "")
	c.KeyPepper = envOr("TESTORAMA_KEY_PEPPER", "")
	// OIDC login (add-mcp-oidc): env overlays the file, then the MERGED
	// trio is validated (pair, issuer shape, scopes) so a file+env mix-up
	// fails with one clear error — the TLS pair's merged-view precedent.
	// OFF unless issuer AND client id are both set.
	c.OIDCIssuerURL = envOr("TESTORAMA_OIDC_ISSUER_URL", c.OIDCIssuerURL)
	c.OIDCClientID = envOr("TESTORAMA_OIDC_CLIENT_ID", c.OIDCClientID)
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_OIDC_SCOPES")); v != "" {
		c.OIDCScopes = splitCommaList(v)
	}
	c.OIDCAllowMissingEmailVerified = envBool("TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED", c.OIDCAllowMissingEmailVerified)
	// Just-in-time provisioning (add-oidc-jit-provisioning): env
	// overlays the file per key; the six are validated on the MERGED
	// view below — before validateOIDCMerged's "door off → nothing to
	// validate" return, because a provisioning key with the door off
	// refuses the boot too.
	c.OIDCAutoCreateUsers = envBool("TESTORAMA_OIDC_AUTO_CREATE_USERS", c.OIDCAutoCreateUsers)
	c.OIDCRolesClaim = envOr("TESTORAMA_OIDC_ROLES_CLAIM", c.OIDCRolesClaim)
	c.OIDCOrgRoleMap = envOr("TESTORAMA_OIDC_ORG_ROLE_MAP", c.OIDCOrgRoleMap)
	c.OIDCDefaultRole = envOr("TESTORAMA_OIDC_DEFAULT_ROLE", c.OIDCDefaultRole)
	c.OIDCRequireClaim = envOr("TESTORAMA_OIDC_REQUIRE_CLAIM", c.OIDCRequireClaim)
	c.OIDCTakeoverExisting = envBool("TESTORAMA_OIDC_TAKEOVER_EXISTING", c.OIDCTakeoverExisting)
	if c.OIDCConfigured() {
		if len(c.OIDCScopes) == 0 {
			c.OIDCScopes = DefaultOIDCScopes
		}
	}
	if err := validateOIDCProvisioning(c); err != nil {
		return err
	}
	if err := validateOIDCMerged(c); err != nil {
		return err
	}
	// OIDC resource server (add-mcp-remote slice 2): env overlays the
	// file, then the MERGED trio is validated (pair, issuer/audience
	// shape, auth-mode dependency) — the login-plane precedent. OFF
	// unless issuer AND audience are both set.
	c.MCPOIDCIssuerURL = envOr("TESTORAMA_MCP_OIDC_ISSUER_URL", c.MCPOIDCIssuerURL)
	c.MCPOIDCAudience = envOr("TESTORAMA_MCP_OIDC_AUDIENCE", c.MCPOIDCAudience)
	c.MCPOIDCClientID = envOr("TESTORAMA_MCP_OIDC_CLIENT_ID", c.MCPOIDCClientID)
	if err := validateMCPOIDCMerged(c); err != nil {
		return err
	}
	// Analytics + error tracking (add-pluggable-analytics): env overlays
	// the file, then the MERGED trio/DSN is validated so a file+env mix-up
	// fails with one clear error at boot — never a half-configured
	// deployment that silently tracks nothing (or worse, something).
	c.Analytics.Provider = envOr("TESTORAMA_ANALYTICS_PROVIDER", c.Analytics.Provider)
	c.Analytics.ScriptURL = envOr("TESTORAMA_ANALYTICS_SCRIPT_URL", c.Analytics.ScriptURL)
	c.Analytics.SiteID = envOr("TESTORAMA_ANALYTICS_SITE_ID", c.Analytics.SiteID)
	if c.Analytics.Provider == "" {
		c.Analytics.Provider = cfgfile.AnalyticsNone
	}
	if err := cfgfile.ValidateAnalyticsPair(c.Analytics.Provider, c.Analytics.ScriptURL, c.Analytics.SiteID); err != nil {
		return fmt.Errorf("config: analytics (TESTORAMA_ANALYTICS_* / analytics.*): %w", err)
	}
	if c.Analytics.ScriptURL != "" {
		if err := cfgfile.ValidateAnalyticsScriptURL(c.Analytics.ScriptURL); err != nil {
			return fmt.Errorf("config: TESTORAMA_ANALYTICS_SCRIPT_URL (or analytics.script_url): %w", err)
		}
	}
	c.Errors.DSN = envOr("TESTORAMA_ERRORS_DSN", c.Errors.DSN)
	if c.Errors.DSN != "" {
		if err := cfgfile.ValidateErrorDSN(c.Errors.DSN); err != nil {
			return fmt.Errorf("config: TESTORAMA_ERRORS_DSN (or errors.dsn): %w", err)
		}
	}
	c.ConfigDir = envOr("TESTORAMA_CONFIG_DIR", c.ConfigDir)
	c.BaseURL = envOr("TESTORAMA_BASE_URL", c.BaseURL)
	// Org URL routing modes (add-orgs-tenancy slice 4): env-only boot
	// knobs, validated on the merged view so a typo fails at boot, not
	// at the first request on an org host. Hosts fold case (DNS law);
	// the prefix keeps its spelling but must be the canonical shape.
	c.OrgHostSuffix = strings.ToLower(envOr("TESTORAMA_ORG_HOST_SUFFIX", c.OrgHostSuffix))
	c.OrgPathPrefix = envOr("TESTORAMA_ORG_PATH_PREFIX", c.OrgPathPrefix)
	if err := ValidateOrgRouting(c.OrgHostSuffix, c.OrgPathPrefix); err != nil {
		return err
	}
	// SSE outbox bridge (add-serverless-deploy task 3): validated on the
	// MERGED view so a typo fails at boot, and an explicit `on` against a
	// sqlite:// DSN refuses — a multi-instance fan-out deployment on a
	// file DB is a misconfiguration, not a degrade (honest degradation is
	// what `auto` does; `on` is the operator asserting Postgres).
	c.SSENotify = strings.ToLower(strings.TrimSpace(envOr("TESTORAMA_SSE_NOTIFY", c.SSENotify)))
	if c.SSENotify == "" {
		c.SSENotify = SSENotifyAuto
	}
	if !ValidSSENotifyMode(c.SSENotify) {
		return fmt.Errorf("config: TESTORAMA_SSE_NOTIFY must be one of auto|on|off, got %q", c.SSENotify)
	}
	if c.SSENotify == SSENotifyOn && strings.HasPrefix(strings.ToLower(c.DBURL), "sqlite") {
		return fmt.Errorf("config: TESTORAMA_SSE_NOTIFY=on needs the Postgres LISTEN/NOTIFY bridge, but TESTORAMA_DB is a sqlite:// DSN — use Postgres for multi-instance SSE fan-out, or leave TESTORAMA_SSE_NOTIFY on auto (SQLite polls)")
	}
	// Externally hosted UI (add-serverless-deploy task 2): absolute
	// http(s) URL; validated on the merged view like the routing knobs.
	c.UIExternalURL = strings.TrimSpace(envOr("TESTORAMA_UI_EXTERNAL_URL", c.UIExternalURL))
	if err := ValidateUIExternalURL(c.UIExternalURL); err != nil {
		return err
	}
	// User-content domain (add-security-gates task 8.14): a separate
	// registrable host for HTML/SVG attachment and raw-file bytes, or
	// empty = OFF (same-origin serving, today's behavior). Validated on
	// the MERGED view against base_url and the org-host suffix so a
	// same-site "separation" (the cookie-tossing / SameSite slip the
	// knob exists to close) fails at boot, not at the first attachment.
	c.UserContentDomain = strings.ToLower(strings.TrimSpace(envOr("TESTORAMA_USER_CONTENT_DOMAIN", c.UserContentDomain)))
	if err := ValidateUserContentDomain(c.UserContentDomain, c.BaseURL, c.OrgHostSuffix); err != nil {
		return err
	}
	c.RateIngestPerMin = rateIngest
	c.RateReadPerMin = rateRead
	c.Imports.Concurrency = importConcurrency
	c.MetricsToken = envOr("TESTORAMA_METRICS_TOKEN", "")
	c.MetricsMaxSeries = metricsMaxSeries
	c.OTelEndpoint = otelEndpoint
	c.Roles = roles
	c.EnvSet = collectEnvSet()
	c.Limits = Limits{
		MaxBodyBytes:      int64(maxBodyMB) * 1024 * 1024,
		MaxFileBytes:      int64(maxFileMB) * 1024 * 1024,
		MaxMultipartParts: int64(maxParts),
		ZipBombFactor:     int64(zipFactor),
		MaxBatchFiles:     maxBatchFiles,
		PackCeilingKB:     packCeilingKB,
	}
	c.Gates = Gates{MaxRules: gateMaxRules}
	if v := os.Getenv("TESTORAMA_DISK_CAP"); v != "" {
		r, perr := strconv.ParseFloat(v, 64)
		if perr != nil || r <= 0 || r > 1 {
			return fmt.Errorf("config: TESTORAMA_DISK_CAP must be in (0,1], got %q", v)
		}
		c.DiskCapRatio = r
	}
	// Unknown default versions fail startup loudly (spec 10); a removed
	// version is accepted and floors at request time. File-sourced values
	// were validated at load (file.go); this re-check covers the merged
	// view (env may have changed it).
	if err := apiversion.Default().ValidateDefault(c.APIVersion); err != nil {
		return fmt.Errorf("config: TESTORAMA_API_VERSION: %w", err)
	}
	if c.Limits.MaxBodyBytes <= 0 || c.Limits.MaxFileBytes <= 0 ||
		c.Limits.MaxMultipartParts <= 0 || c.Limits.ZipBombFactor <= 0 {
		return fmt.Errorf("config: upload limits must be positive")
	}
	return nil
}

// ValidateOrgRouting checks the org URL routing knobs (add-orgs-
// tenancy slice 4): the suffix must be a lowercase dotted DNS host
// (each label 1-63 chars, [a-z0-9-], no leading/trailing hyphen — no
// scheme, port or path ever rides it); the prefix must be a single
// “/”-rooted lowercase path segment (/o canonical). Empty = OFF for
// either — the self-host single-org default.
func ValidateOrgRouting(suffix, prefix string) error {
	if suffix != "" {
		for _, label := range strings.Split(suffix, ".") {
			if !isDNSLabel(label) {
				return fmt.Errorf("config: TESTORAMA_ORG_HOST_SUFFIX must be a lowercase DNS host like testorama.io (got %q)", suffix)
			}
		}
	}
	if prefix != "" {
		if len(prefix) < 2 || prefix[0] != '/' || prefix[1] == '/' || prefix[1] == '\\' || !isDNSLabel(prefix[1:]) {
			return fmt.Errorf("config: TESTORAMA_ORG_PATH_PREFIX must be a /-rooted single lowercase segment like /o (got %q)", prefix)
		}
	}
	return nil
}

// ValidateUserContentDomain checks the user-content domain knob
// (add-security-gates task 8.14): empty = off; otherwise a bare
// LOWERCASE REGISTRABLE host — every label RFC-1123 (isDNSLabel), at
// least two labels (a registrable domain has a dot; a bare TLD or an
// in-addr suffix is not one), no scheme, port or path — that shares NO
// registrable domain with the app itself: not the base_url host, and
// (when org hosts ride a suffix) not that suffix nor inside it. A
// content host inside the app's site would defeat the knob's whole
// point: script on it stays same-site with the app (cookie tossing,
// SameSite slips — design D11 "User content on a separate site").
func ValidateUserContentDomain(v, baseURL, orgHostSuffix string) error {
	if v == "" {
		return nil
	}
	labels := strings.Split(v, ".")
	if len(labels) < 2 {
		return fmt.Errorf("config: TESTORAMA_USER_CONTENT_DOMAIN must be a registrable domain with at least one dot like usercontent.example.com (got %q)", v)
	}
	if len(v) > 253 {
		return fmt.Errorf("config: TESTORAMA_USER_CONTENT_DOMAIN exceeds the 253-byte DNS host limit")
	}
	for _, label := range labels {
		if !isDNSLabel(label) {
			return fmt.Errorf("config: TESTORAMA_USER_CONTENT_DOMAIN must be a lowercase DNS host like usercontent.example.com (got %q)", v)
		}
	}
	if suffix := strings.TrimSpace(orgHostSuffix); suffix != "" {
		if v == suffix || strings.HasSuffix(v, "."+suffix) {
			return fmt.Errorf("config: TESTORAMA_USER_CONTENT_DOMAIN %q sits inside the org-host suffix %q — the content host must be a SEPARATE registrable domain, or its script stays same-site with the app (cookie tossing; design D11)", v, suffix)
		}
	}
	if baseURL != "" {
		if u, err := neturl.Parse(strings.TrimSpace(baseURL)); err == nil && u.Host != "" {
			host := strings.ToLower(u.Hostname())
			if v == host || strings.HasSuffix(v, "."+host) {
				return fmt.Errorf("config: TESTORAMA_USER_CONTENT_DOMAIN %q must differ from the base_url host %q — the content host exists to get user content OFF the app's site", v, host)
			}
		}
	}
	return nil
}

// ValidateUIExternalURL checks the hosted-UI redirect knob (openspec
// add-serverless-deploy task 2): empty = off; otherwise an ABSOLUTE
// http(s) URL with a host — the redirect's Location header is built from
// it, so a relative or schemeless value must fail at boot, not at the
// first browser hit.
func ValidateUIExternalURL(v string) error {
	if v == "" {
		return nil
	}
	u, err := neturl.Parse(v)
	if err != nil {
		return fmt.Errorf("config: TESTORAMA_UI_EXTERNAL_URL must be an absolute http(s) URL, got %q: %w", v, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: TESTORAMA_UI_EXTERNAL_URL must be an absolute http(s) URL like https://ui.example.com (got %q)", v)
	}
	return nil
}

// isDNSLabel: 1-63 chars, lowercase letters/digits/inner hyphens, no
// leading or trailing hyphen (RFC 1123 label law, lowercase only —
// org slugs and the routing knobs are lowercase by design).
func isDNSLabel(s string) bool {
	if len(s) < 1 || len(s) > 63 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' && i > 0 && i < len(s)-1:
		default:
			return false
		}
	}
	return true
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// envDur reads a duration knob (e.g. "15m", "300ms") with a default;
// malformed or non-positive values fail loudly, like envInt.
func envDur(key string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be a duration, got %q", key, v)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be positive, got %q", key, v)
	}
	return d, nil
}

// envInt reads an integer knob; malformed values fail loudly (like
// TESTORAMA_DISK_CAP) instead of silently falling back to the default.
// Non-positive values flow through — downstream defaults handle them.
func envInt(key string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be an integer, got %q", key, v)
	}
	return n, nil
}

func envBool(key string, def bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return def
		}
		return b
	}
	return def
}

// splitCommaList splits a comma-separated env knob ("10.0.0.0/8,
// 192.168.1.5"), trimming whitespace; empty input yields nil.
func splitCommaList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if e := strings.TrimSpace(part); e != "" {
			out = append(out, e)
		}
	}
	return out
}

// ValidateTLSRedirect rejects redirect_http=true without a cert/key
// pair: the :80 → https listener only opens when TLS itself is on, so
// the knob alone would silently no-op while the operator believes the
// redirect is live. One rule for every layer (file, env, merged).
func ValidateTLSRedirect(redirect bool, certFile, keyFile string) error {
	if !redirect {
		return nil
	}
	if certFile == "" || keyFile == "" {
		return fmt.Errorf(
			"config: tls.redirect_http needs the TLS listener on: set server.tls.cert_file + key_file (env TESTORAMA_TLS_CERT_FILE / TESTORAMA_TLS_KEY_FILE) too, or unset server.tls.redirect_http (env TESTORAMA_TLS_REDIRECT_HTTP)")
	}
	return nil
}

// IsLoopbackBind reports whether addr binds a loopback interface (the
// safe default; empty-host wildcards like ":8080" are NOT loopback).
func IsLoopbackBind(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// ValidateLoopbackBind enforces the spec-08 guard: auth mode `none` is a
// loopback convenience and must not ACCIDENTALLY bind a non-loopback
// interface — no accidental open box. Informed deployments can opt in
// with insecureBind (auth.insecure_bind / TESTORAMA_AUTH_INSECURE_BIND):
// the guard then allows it and serve logs a prominent WARN. The error
// names every fix — the loopback bind, enabling auth, or the exact
// opt-in knob — plus the /metrics reminder.
func ValidateLoopbackBind(mode, addr string, insecureBind bool) error {
	if mode != AuthNone {
		return nil
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("config: cannot parse bind address %q: %w", addr, err)
	}
	if host != "" && host != "localhost" &&
		!(func() bool { ip := net.ParseIP(host); return ip != nil && ip.IsLoopback() })() {
		if insecureBind {
			return nil // explicit opt-in: allowed; serve warns at boot
		}
		return fmt.Errorf("config: auth mode none refuses a non-loopback bind %q. Either bind loopback (TESTORAMA_ADDR=127.0.0.1:8080), enable auth (TESTORAMA_AUTH=keys and create an API key, or TESTORAMA_AUTH=single-admin with TESTORAMA_ADMIN_TOKEN), or — trusted intranet / reverse-proxy-fronted deployments only — explicitly opt in with 'testorama serve --insecure', TESTORAMA_AUTH_INSECURE_BIND=1, or auth.insecure_bind = true in testorama.toml; /metrics keeps its scrape token in every mode", addr)
	}
	if host == "" && !insecureBind {
		return fmt.Errorf("config: auth mode none refuses a non-loopback bind: %q listens on all interfaces. Either bind loopback (TESTORAMA_ADDR=127.0.0.1:8080), enable auth (TESTORAMA_AUTH=keys and create an API key, or TESTORAMA_AUTH=single-admin with TESTORAMA_ADMIN_TOKEN), or — trusted intranet / reverse-proxy-fronted deployments only — explicitly opt in with 'testorama serve --insecure', TESTORAMA_AUTH_INSECURE_BIND=1, or auth.insecure_bind = true in testorama.toml; /metrics keeps its scrape token in every mode", addr)
	}
	return nil
}
