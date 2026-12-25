package cfgfile

// testorama.toml — the global config file (change add-config-file).
//
// This package is the FILE LAYER of testorama.toml, split out of
// internal/config (openspec add-thin-client): the client commands
// (run/watch/upload) resolve [cli] settings through the SAME discovery,
// decode and strict validation as the server — without dragging the
// server config's heavy closure (obs, auth→db, plugins) into the thin
// testo-client binary. internal/config imports this package and keeps
// its exported surface stable via thin wrappers.
//
// One file replaces the demo's ~8-env-var spray and the systemd unit's
// env block. Layering: defaults < testorama.toml < config dir (YAML,
// spec 09) < env < DB runtime overrides. Env ALWAYS wins over the file
// (12-factor: CI injects env into a container that also mounts a file).
//
// The file is boot-time only — no hot reload (restart to apply), unlike
// the config dir. Discovery, first hit wins and missing-is-fine:
//
//	--config PATH > ./testorama.toml
//	              > $XDG_CONFIG_HOME/testorama/config.toml
//	              > /etc/testorama/testorama.toml
//
// Strict validation: unknown keys fail with a nearest-match suggestion
// (edit distance over the known schema); secret-shaped names
// (key/token/password/secret) are rejected outright — secrets live in
// env or the settings DB, never in a file that gets committed/pushed.

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	toml "github.com/BurntSushi/toml"

	"github.com/burgdev/testorama/internal/apiversion"
)

// Origins reported by doctor/export for the loaded file.
const (
	FileOriginExplicit = "explicit" // --config PATH
	FileOriginCWD      = "cwd"      // ./testorama.toml
	FileOriginXDG      = "xdg"      // $XDG_CONFIG_HOME/testorama/config.toml
	FileOriginSystem   = "system"   // /etc/testorama/testorama.toml
)

// systemConfigFile is the last discovery candidate (var so tests can
// stub the /etc probe without root).
var systemConfigFile = "/etc/testorama/testorama.toml"

// explicitConfigFile holds the --config path (main strips the flag
// before subcommand dispatch; every FromEnv caller — serve, doctor,
// migrate, job, config — then resolves through it).
var explicitConfigFile struct {
	sync.Mutex
	path string
}

// SetExplicitConfigFile pins the config file path (--config). Takes
// precedence over all discovery candidates. An explicit-but-missing
// path is a startup error, not a silent skip.
func SetExplicitConfigFile(path string) {
	explicitConfigFile.Lock()
	defer explicitConfigFile.Unlock()
	explicitConfigFile.path = path
}

// Discover walks the discovery order and returns the first
// existing file plus its origin ("" when no file is configured — a
// perfectly valid env-only deployment). An explicit path that cannot be
// stat'd fails loudly: the operator named it, a typo must not boot a
// default-configured server.
//
// Dotfile twins (add-config-ux): every location accepts both spellings —
// the canonical name and its dot-twin (cwd: testorama.toml /
// .testorama.toml; the XDG dir: config.toml / .config.toml; system:
// testorama.toml / .testorama.toml). The canonical name wins within a
// directory; when BOTH exist there, the duplicate is reported as a
// warning so the operator deletes one instead of editing the ignored
// twin for a week (loud, not silent).
func Discover() (path, origin string, warnings []string, err error) {
	explicitConfigFile.Lock()
	explicit := explicitConfigFile.path
	explicitConfigFile.Unlock()
	if explicit != "" {
		if _, serr := os.Stat(explicit); serr != nil {
			return "", "", nil, fmt.Errorf("config: --config %s: %w", explicit, serr)
		}
		return explicit, FileOriginExplicit, nil, nil
	}
	probe := func(dir, canonical, dotfile string) (string, []string, bool) {
		hasC := fileExists(filepath.Join(dir, canonical))
		hasD := fileExists(filepath.Join(dir, dotfile))
		switch {
		case hasC && hasD:
			return filepath.Join(dir, canonical), []string{fmt.Sprintf(
				"config: both %s and %s exist in %s — using %s; remove one (the dotfile is ignored)",
				canonical, dotfile, dir, canonical)}, true
		case hasC:
			return filepath.Join(dir, canonical), nil, true
		case hasD:
			return filepath.Join(dir, dotfile), nil, true
		}
		return "", nil, false
	}
	if cwd, derr := os.Getwd(); derr == nil {
		if cand, warns, ok := probe(cwd, "testorama.toml", ".testorama.toml"); ok {
			return cand, FileOriginCWD, warns, nil
		}
	}
	if xdg, xerr := os.UserConfigDir(); xerr == nil {
		if cand, warns, ok := probe(filepath.Join(xdg, "testorama"), "config.toml", ".config.toml"); ok {
			return cand, FileOriginXDG, warns, nil
		}
	}
	if cand, warns, ok := probe(filepath.Dir(systemConfigFile), filepath.Base(systemConfigFile), ".testorama.toml"); ok {
		return cand, FileOriginSystem, warns, nil
	}
	return "", "", nil, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Root is the TOML mirror of the env knobs. It is decoded on its
// own — never into Config — so the env mapping stays untouched and
// "key present" stays distinguishable from zero (pointer fields).
// Secrets have NO fields here: any secret-shaped key in the file is an
// unknown key and fails with a set-via-env pointer.
//
// The struct is ALSO the JSON Schema source (schema.go reflect-walks
// it — keep the field doc comments operator-facing: they become the
// editor hovers of the generated schema, so name the env var and the
// default in each).
type Root struct {
	// HTTP listener, API surface, TLS and proxy trust.
	Server *Server `toml:"server"`
	// The database backing the API.
	DB *DB `toml:"db"`
	// Where report files and objects live.
	Storage *Storage `toml:"storage"`
	// Upload and live test-run behavior.
	Ingest *Ingest `toml:"ingest"`
	// Deployment-time authentication mode and opt-ins.
	Auth *Auth `toml:"auth"`
	// Metrics and tracing self-plane.
	Observability *Observability `toml:"observability"`
	// Background-job cadence and export limits.
	Jobs *Jobs `toml:"jobs"`
	// Upload body/file/part/zip hardening caps.
	Limits *Limits `toml:"limits"`
	// Remote-import server-side knobs: SSRF posture and per-import
	// caps. Credentials never live here: the [imports] section has no
	// credential fields and imports.yaml in the config dir owns the
	// secret store.
	Imports *Imports `toml:"imports"`
	// Issue-tracker outbound egress: the SSRF guard is always on for
	// tracker dials (scheme gate enforced at both def layers in the
	// tracker package); this section carries the OPERATOR allowlist
	// admitting on-prem private targets. Definitions live in
	// trackers.yaml (config dir) or the API, never here.
	Trackers *Trackers `toml:"trackers"`
	// Quality-gate deployment bound: the per-policy rule cap. Policy
	// definitions are per-project data (the gates API), never here.
	Gates *Gates `toml:"gates"`
	// Web/TUI analytics: the GLOBAL deployment analytics provider.
	// Zero telemetry by default: the default provider "none" makes
	// the binary phone home exactly zero times. Native providers:
	// umami | plausible; others via plugin builds. Boot-time only;
	// restart to apply.
	Analytics *Analytics `toml:"analytics"`
	// Error tracking: a Sentry-compatible DSN (Sentry SaaS or
	// self-hosted GlitchTip). Empty = off: both SDKs (Go backend + SPA)
	// stay compiled-in no-ops and make zero outbound requests.
	// Boot-time only; restart to apply.
	Errors *Errors `toml:"errors"`
	// Client-side defaults for the CLI family (run/watch/upload).
	// Server-ignored: these knobs steer the CLIENT commands a repo runs
	// (project, api_url, discovery_root, env_file): the team-shared
	// baseline a repository can commit next to its tests. Read via
	// LoadClientSettings (client.go); flags always win over it.
	CLI *CLI `toml:"cli"`
}

// CLI is the [cli] section: client-side defaults for run, watch and
// upload. Every key is optional; values are validated with the same
// strictness as the server sections (non-empty, slug-shaped project,
// http(s) api_url) so a typo fails at load with file context.
type CLI struct {
	// Project id the CLI family uploads to when -p / TESTORAMA_PROJECT
	// are absent. Must be a project id slug (lowercase letters, digits,
	// dashes). Flag and env always win over this value.
	Project *string `toml:"project"`
	// Server base URL for run/watch/upload when -a / TESTORAMA_API_URL
	// are absent. Must be an http(s) URL.
	APIURL *string `toml:"api_url"`
	// Root of the results-dir autodiscovery walk (`testo run` without
	// -d): the results directory may sit at any depth below it. Relative
	// paths resolve against the working directory. Default: the working
	// directory itself.
	DiscoveryRoot *string `toml:"discovery_root"`
	// KEY=VALUE properties file (one per line, # comments) whose entries
	// ride the testrun as properties and expand {KEY} placeholders in
	// --testrun-ref / --title templates (volume-watcher parity).
	EnvFile *string `toml:"env_file"`
}

type Server struct {
	// HTTP listen address. Default "127.0.0.1:0": loopback with a
	// kernel-picked free port (the bound URL is logged at boot); set an
	// explicit address (":8080", "0.0.0.0:9000") when CI or other
	// machines need a predictable port. Must not be empty; remove the
	// line to keep the default. Env: TESTORAMA_ADDR.
	Addr *string `toml:"addr"`
	// Externally visible service URL (links, webhooks). Env:
	// TESTORAMA_BASE_URL.
	BaseURL *string `toml:"base_url"`
	// Project-default API version: "latest" (the default) or a dated
	// code. Env: TESTORAMA_API_VERSION.
	APIVersion *string `toml:"api_version"`
	// This process's role set: "api" (HTTP only), "worker" (job
	// registry only) or "all" (the default, the single-box setup).
	// Env: TESTORAMA_ROLES.
	Roles *string `toml:"roles"`
	// Config-as-code directory (spec 09 layout); empty = env-only
	// configuration. Env: TESTORAMA_CONFIG_DIR.
	ConfigDir *string `toml:"config_dir"`
	// Outbox tail / progress poll interval (SSE). Go duration string;
	// default 200ms. Env: TESTORAMA_SSE_POLL.
	SSEPollInterval *string `toml:"sse_poll_interval"`
	// Event-outbox retention size (live resume window). Default 4096.
	// Env: TESTORAMA_EVENT_WINDOW.
	EventWindow *int `toml:"event_window"`
	// Per-key read rate cap per minute; 0 disables. Default 600. Env:
	// TESTORAMA_RATE_READ.
	RateReadPerMin *int `toml:"rate_read_per_min"`
	// Marks ONLY the attachment serving class CDN-public: attachment
	// responses (report viewer + comment attachments; content-addressed,
	// immutable) answer `Cache-Control: public, immutable, max-age=31536000`
	// instead of private, so an operator-fronted PRIVATE CDN may retain and
	// serve the bytes. Attachments can be sensitive, so default false keeps
	// every response private; synthesized report JSON is never publicized
	// by this flag, and access control is unaffected either way. Boot-time
	// only. Env: TESTORAMA_PUBLIC_ATTACHMENTS.
	PublicAttachments *bool `toml:"public_attachments"`
	// User-content domain: a separate REGISTRABLE host (like
	// usercontent.example.com: lowercase DNS
	// host, no scheme/port/path, at least one dot) that serves the
	// user-content document bytes (HTML/SVG attachments, raw report
	// files) via short-lived signed URLs, the githubusercontent.com
	// model. Empty (default) = OFF, everything serves same-origin.
	// The host must not share a registrable domain with the app
	// (base_url host / org-host suffix); validated at boot. Env:
	// TESTORAMA_USER_CONTENT_DOMAIN.
	UserContentDomain *string `toml:"user_content_domain"`
	// Run the embedded DB migrations at boot. Default true: the
	// zero-ops single-binary contract. Opting out (false) is the
	// controlled-migration posture for cloud/rolling deploys: a migrate
	// Job or InitContainer runs `testorama migrate`, and the replicas
	// boot without migrating (no N-replica migration race, no
	// version-skew window). A behind database is not guarded; queries
	// on missing columns fail at runtime with the migrator's own
	// errors; the skip is logged loudly at boot with the applied schema
	// version. Env: TESTORAMA_MIGRATE_ON_BOOT (0/false opts out);
	// `serve --no-migrate` is the CLI spelling.
	MigrateOnBoot *bool `toml:"migrate_on_boot"`
	// Reverse-proxy CIDRs whose X-Forwarded-For is honored when
	// resolving client IPs (rate limits + audit). Default empty = the
	// header is never trusted. Env: TESTORAMA_TRUSTED_PROXIES
	// (comma-separated).
	TrustedProxies []string `toml:"trusted_proxies"`
	// Built-in TLS listener: static cert/key files (see TLS).
	TLS *TLS `toml:"tls"`
}

// TLS is the optional built-in TLS listener ([server.tls]): static
// cert/key files, plus the opt-in plain :80 → https redirect. ACME stays
// out of scope — a reverse proxy (Caddy) remains the recommended TLS
// story; this is the proxy-less / airgapped option.
type TLS struct {
	// PEM certificate file. Both cert_file and key_file must be set
	// together; must not be empty when the section is present. Env:
	// TESTORAMA_TLS_CERT_FILE.
	CertFile *string `toml:"cert_file"`
	// PEM private-key file (a PATH, not a secret; the pointed-at file
	// holds the key material and is never the config file). Env:
	// TESTORAMA_TLS_KEY_FILE.
	KeyFile *string `toml:"key_file"`
	// Extra plain :80 listener that 308-redirects every request to the
	// https URL. Default false; proxied deployments do NOT want it (the
	// proxy owns port 80). Env: TESTORAMA_TLS_REDIRECT_HTTP.
	RedirectHTTP *bool `toml:"redirect_http"`
}

type DB struct {
	// Database: sqlite://path or postgres://dsn. Must not be empty when
	// present. Env: TESTORAMA_DB.
	URL *string `toml:"url"`
}

type Storage struct {
	// Storage backend: fs://dir or s3://bucket/prefix. Must not be
	// empty when present. Env: TESTORAMA_STORAGE.
	URL *string `toml:"url"`
	// The cold storage root: a second fs://dir or s3://bucket/prefix that
	// unread objects move to. No default: unset means no cold tier. It
	// must not equal, contain or lie inside url. Both roots read the same
	// credentials. Boot-time like url. Must not be empty when present.
	// Env: TESTORAMA_STORAGE_COLD.
	ColdURL *string `toml:"cold_url"`
	// Disk-alarm ratio, in (0,1]. Default 0.9. Env: TESTORAMA_DISK_CAP.
	DiskCap *float64 `toml:"disk_cap"`
	// The bound on concurrent storage WRITES per process, at the wire
	// (every S3 PUT, POST and DELETE takes a slot before it is sent). A
	// write that finds no slot within inflight_wait answers busy and the
	// ingest answers 429 storage-slow. Default 8. Env:
	// TESTORAMA_STORAGE_MAX_INFLIGHT. 0 = no bound. A non-negative
	// integer.
	MaxInflight *int `toml:"max_inflight"`
	// How long a write waits for a slot before it answers busy. Go
	// duration string; default 2s; minimum 100ms. Env:
	// TESTORAMA_STORAGE_INFLIGHT_WAIT.
	InflightWait *string `toml:"inflight_wait"`
	// The S3 request latency (p95 over one minute, in milliseconds) above
	// which the server logs one WARN per method per minute. Default 1000.
	// Env: TESTORAMA_STORAGE_SLOW_P95_MS. 0 = the WARN off. A
	// non-negative integer.
	SlowP95MS *int `toml:"slow_p95_ms"`
}

type Ingest struct {
	// Create a project on first ingest. Default true. Env:
	// TESTORAMA_AUTO_CREATE_PROJECTS.
	AutoCreateProjects *bool `toml:"auto_create_projects"`
	// Auto-finish live test runs after this inactivity (spec 05 finish
	// detection). Go duration string; default 15m. Env:
	// TESTORAMA_HEARTBEAT_TIMEOUT.
	HeartbeatTimeout *string `toml:"heartbeat_timeout"`
	// Per-key ingest rate cap per minute; 0 disables. Default 100. Env:
	// TESTORAMA_RATE_INGEST.
	RatePerMin *int `toml:"rate_per_min"`
	// The budget of an accepted batch's life: the ingest runs detached
	// from the client's request once the body is read, for at most this.
	// A storage call that stalls past it ends the batch with 429
	// storage-slow, never a 500. Go duration string; default 10m;
	// minimum 1s and under heartbeat_timeout. Env:
	// TESTORAMA_INGEST_BATCH_TIMEOUT.
	BatchTimeout *string `toml:"batch_timeout"`
}

type Auth struct {
	// Deployment-time auth mode: none (default, loopback-safe),
	// single-admin or keys. Env: TESTORAMA_AUTH.
	Mode *string `toml:"mode"`
	// single-admin mode's optional anonymous viewer (config-dir
	// parity; no env var, it is path-keyed).
	AnonymousRead *bool `toml:"anonymous_read"`
	// Explicit opt-in for auth=none on a non-loopback bind (trusted
	// intranet / reverse-proxy-fronted only; a WARN is logged at boot, and
	// /metrics keeps its scrape token). Env: TESTORAMA_AUTH_INSECURE_BIND.
	InsecureBind *bool `toml:"insecure_bind"`
	// OIDC login: the issuer URL for single sign-on on the login
	// plane (https:// issuer; http allowed for loopback dev/test issuers).
	// OFF unless set together with oidc_client_id. Env: TESTORAMA_OIDC_ISSUER_URL.
	OIDCIssuerURL *string `toml:"oidc_issuer_url"`
	// OIDC client id (public client, PKCE; no client secret exists by
	// design; secrets never live in this file). Must be set together
	// with oidc_issuer_url. Env: TESTORAMA_OIDC_CLIENT_ID.
	OIDCClientID *string `toml:"oidc_client_id"`
	// OIDCScopes: comma-separated scope tokens; must include "openid"
	// (validated); default ["openid", "profile", "email"]. Env:
	// TESTORAMA_OIDC_SCOPES (comma-separated).
	OIDCScopes []string `toml:"oidc_scopes"`
	// Opt-in for issuers whose userinfo OMITS the email_verified claim:
	// accept the missing claim as verified. Default false; a missing
	// claim refuses the login (an explicit false refuses always). Only
	// for issuers known never to send the claim. Env:
	// TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED.
	AllowMissingEmailVerified *bool `toml:"oidc_allow_missing_email_verified"`
	// Just-in-time provisioning at a single sign-on (the openspec change
	// add-oidc-jit-provisioning): create an account for a subject with a VERIFIED
	// email no account carries (login from preferred_username, display
	// name from name, the default org, the default or mapped role,
	// never the instance-admin flag). Default false: the existing-
	// account law stands. Needs oidc_issuer_url + oidc_client_id. Env:
	// TESTORAMA_OIDC_AUTO_CREATE_USERS.
	OIDCAutoCreateUsers *bool `toml:"oidc_auto_create_users"`
	// The name of the userinfo claim holding the roles/groups (a flat
	// list of strings; e.g. "groups"). Unset = off. Env:
	// TESTORAMA_OIDC_ROLES_CLAIM.
	OIDCRolesClaim *string `toml:"oidc_roles_claim"`
	// The org-role map: comma-separated pattern=role entries, globs
	// allowed (* and ?), FIRST match wins, e.g.
	// "platform-admin=owner,team-*-admin=maintainer". Needs
	// oidc_roles_claim; setting it turns the role sync on (it applies to
	// every sign-in). Unset = off. Env: TESTORAMA_OIDC_ORG_ROLE_MAP.
	OIDCOrgRoleMap *string `toml:"oidc_org_role_map"`
	// The org role an account gets when no map entry matches and at a
	// just-in-time creation with the map off: one of owner, admin,
	// maintainer, developer, viewer. Default viewer. Env:
	// TESTORAMA_OIDC_DEFAULT_ROLE.
	OIDCDefaultRole *string `toml:"oidc_default_role"`
	// Only subjects whose roles claim carries this exact value may sign
	// in (checked at every sign-in, before any lookup or creation; live
	// sessions are not revoked). Needs oidc_roles_claim. Unset = off.
	// Env: TESTORAMA_OIDC_REQUIRE_CLAIM.
	OIDCRequireClaim *string `toml:"oidc_require_claim"`
	// Apply the role map to accounts that existed before it was turned
	// on (their audit row names what it would change while this is
	// off). Default false: those accounts are named, not changed. Needs
	// oidc_org_role_map. Env: TESTORAMA_OIDC_TAKEOVER_EXISTING.
	OIDCTakeoverExisting *bool `toml:"oidc_takeover_existing"`
	// OIDC resource server: the issuer whose ACCESS TOKENS the server
	// accepts as Bearer credentials on /mcp (and the API; one
	// resolution path). https:// issuer (http allowed for loopback
	// dev/test issuers). OFF unless set together with mcp_oidc_audience;
	// requires auth.mode keys or single-admin. While
	// on, any bearer without the tor_ prefix is offered to this issuer:
	// every Testorama-issued credential (admin, PAT, session, key)
	// carries tor_; keep those whole (a mistyped admin token crosses to
	// the issuer and is refused there, so it never authenticates).
	// Env: TESTORAMA_MCP_OIDC_ISSUER_URL.
	MCPOIDCIssuerURL *string `toml:"mcp_oidc_issuer_url"`
	// The audience this server answers to: tokens whose aud does not
	// contain it refuse. Pick the server's own identity at the issuer
	// (e.g. "testorama"). Must be set together with
	// mcp_oidc_issuer_url. Env: TESTORAMA_MCP_OIDC_AUDIENCE.
	MCPOIDCAudience *string `toml:"mcp_oidc_audience"`
	// Optional client id at the issuer; turns on the RFC 7662
	// introspection fallback for OPAQUE tokens (public client: no
	// secret exists anywhere by law). Empty = opaque tokens refuse.
	// Env: TESTORAMA_MCP_OIDC_CLIENT_ID.
	MCPOIDCClientID *string `toml:"mcp_oidc_client_id"`
}

type Observability struct {
	// OpenTelemetry self plane: "off"/empty (the default) or
	// "otel://host:4317" (OTLP gRPC traces + metrics). Env:
	// TESTORAMA_OTEL.
	OTelEndpoint *string `toml:"otel_endpoint"`
	// Cap on active metric series; <= 0 = default. Default 20000.
	// Env: TESTORAMA_METRICS_MAX_SERIES.
	MetricsMaxSeries *int `toml:"metrics_max_series"`
}

type Jobs struct {
	// Finisher + outbox-prune interval. Go duration string; default
	// 30s. Env: TESTORAMA_SWEEP_INTERVAL.
	SweepInterval *string `toml:"sweep_interval"`
	// Row cap for synchronous CSV export (beyond it exports go async).
	// Default 100000. Env: TESTORAMA_EXPORT_CAP.
	ExportCapRows *int `toml:"export_cap_rows"`
	// Lifetime of an async export job, creation to eviction. Go
	// duration string; default 15m. Env: TESTORAMA_EXPORT_TTL.
	ExportJobTTL *string `toml:"export_job_ttl"`
	// Bound on live (created, not yet downloaded/expired) export jobs;
	// beyond it export requests get 429 guidance. Default 2. Env:
	// TESTORAMA_MAX_EXPORT_JOBS.
	MaxExportJobs *int `toml:"max_export_jobs"`
}

type Limits struct {
	// Cap on a single upload request body, in MB. Default 100. Env:
	// TESTORAMA_MAX_BODY. Must be a positive integer.
	MaxBodyMB *int `toml:"max_body_mb"`
	// Cap on one file inside an upload, in MB. Default 50. Env:
	// TESTORAMA_MAX_FILE. Must be a positive integer.
	MaxFileMB *int `toml:"max_file_mb"`
	// Cap on multipart part count. Default 20000. Env:
	// TESTORAMA_MAX_PARTS. Must be a positive integer.
	MaxParts *int `toml:"max_multipart_parts"`
	// Cap on total uncompressed zip content as a multiple of
	// max_body_mb. Default 10. Env: TESTORAMA_ZIP_FACTOR. Must be a
	// positive integer.
	ZipBombFactor *int `toml:"zip_bomb_factor"`
	// Cap on the number of files one ingest batch may carry.
	// Default 20000. Env: TESTORAMA_MAX_BATCH_FILES. 0 = uncapped.
	MaxBatchFiles *int `toml:"max_batch_files"`
	// The pack ceiling in KiB (add-ingest-batch-packs): a file below it is
	// a member of its ingest batch's one pack object, a file at or above
	// it keeps its own object. Default 64. Env: TESTORAMA_PACK_CEILING_KB.
	// 0 = packing off. A non-negative integer.
	PackCeilingKB *int `toml:"pack_ceiling_kb"`
}

// Imports is the [imports] section: remote-import server-side
// defaults (add-remote-import D3). No secret fields exist here — named
// credentials (bearer/header values) live in imports.yaml in the config
// dir, the deployment secret surface; any credential-shaped key in this
// section is refused by the secret-shaped-name check.
type Imports struct {
	// Allow private destinations (loopback, RFC1918, link-local, ULA …)
	// for server-side import fetches. Default false: the SSRF guard
	// refuses them. Intranet artifact hosts opt in explicitly. Hot
	// override: allow_private_hosts in imports.yaml (config dir).
	AllowPrivateHosts *bool `toml:"allow_private_hosts"`
	// Attachment gate in whole MB: attachments larger than this are
	// skipped and recorded during import (never fatal). Default 0 = no
	// gate (only the hard file cap applies). A request may lower it via
	// max_attachment_bytes, never raise it above this ceiling.
	MaxAttachmentMB *int `toml:"max_attachment_mb"`
	// Cap on any single fetched file, in whole MB. Default 64.
	MaxFileMB *int `toml:"max_file_mb"`
	// Cap on the summed import size, in whole MB. Default 512.
	MaxTotalMB *int `toml:"max_total_mb"`
	// Cap on how many files one import may emit. Default 10000.
	MaxFiles *int `toml:"max_files"`
	// Per-HTTP-request timeout, a Go duration string. Default "30s".
	RequestTimeout *string `toml:"request_timeout"`
	// Salt executor-derived import refs with the source URL: a tier-2
	// ref becomes '<job>#<order>@<8hex>' (the sha256 prefix of the
	// normalized URL, the same hash the UP- assignment mints). Opt-in
	// collision split for fleets where bare buildNames repeat across
	// branch jobs. Default false. Explicit refs and UP- assignments are
	// never salted. Boot-time only; restart to apply.
	RefSaltURL *bool `toml:"ref_salt_url"`
}

// Trackers is the [trackers] section: the issue-tracker outbound
// lane's egress knobs (fix-b4-musts B4-02). No secret fields and
// no definitions live here — trackers.yaml in the config dir owns the
// locked def layer (with secrets), the API owns the editable one.
type Trackers struct {
	// AllowPrivateHosts is the OPERATOR allowlist admitting on-prem
	// tracker targets at private addresses through the SSRF netguard
	// (hosts like "jira.corp.local", IP literals, or CIDRs). The guard
	// is ALWAYS ON for tracker egress: a tenant-writable base_url must
	// never reach the operator's internal network, so this list, not a
	// toggle, is the on-prem posture. Config-plane only; never writable
	// through the API. Boot-time only; restart to apply.
	AllowPrivateHosts []string `toml:"allow_private_hosts"`
}

// Gates is the [gates] section: the quality-gate deployment bound
// (openspec add-quality-gates).
type Gates struct {
	// Cap on one project's gate-policy rule count. Positive integer,
	// 1..10000. Default 100. Env: TESTORAMA_GATE_MAX_RULES.
	MaxRules *int `toml:"max_rules"`
}

// Analytics is the [analytics] section (openspec add-pluggable-
// analytics): the deployment's GLOBAL web/TUI analytics wiring. The
// zero-telemetry law: provider "none" (the default) injects nothing,
// forwards nothing, phones home never. Native providers are umami and
// plausible ONLY (auto-pageview disabled; the SPA tracks ROUTE NAMES,
// never paths); any other tool is a plugin build. No identifier-shaped
// values live here — site_id is the tool's public site/website id.
type Analytics struct {
	// Analytics provider: "none" (default, zero telemetry), "umami" or
	// "plausible" (native; compiled in). Env: TESTORAMA_ANALYTICS_PROVIDER.
	Provider *string `toml:"provider"`
	// The provider's script URL, injected into the SPA shell <head> when
	// a native provider is set (https:// URL; for plausible use the
	// manual variant, e.g. script.manual.js; the auto-tracking script is
	// refused at boot). Env: TESTORAMA_ANALYTICS_SCRIPT_URL.
	ScriptURL *string `toml:"script_url"`
	// The tool's site/website id (umami website id; plausible domain).
	// Env: TESTORAMA_ANALYTICS_SITE_ID.
	SiteID *string `toml:"site_id"`
}

// Errors is the [errors] section (openspec add-pluggable-analytics):
// Sentry-compatible error tracking. Works with Sentry SaaS or the
// self-hosted GlitchTip; empty DSN = fully off (no-op SDKs, zero
// outbound requests). The DSN is an ingest endpoint, not a secret
// credential (it is embedded in client bundles by design).
type Errors struct {
	// Sentry-compatible DSN like "https://<key>@glitchtip.example.com/1".
	// Empty (default) = no error tracking. Env: TESTORAMA_ERRORS_DSN.
	DSN *string `toml:"dsn"`
}

// KeySet is the closed key set: section -> leaf keys. Drives
// unknown-key suggestions and doubles as the schema documentation.
var KeySet = map[string][]string{
	"server":        {"addr", "base_url", "api_version", "roles", "config_dir", "sse_poll_interval", "event_window", "rate_read_per_min", "public_attachments", "user_content_domain", "migrate_on_boot", "trusted_proxies"},
	"server.tls":    {"cert_file", "key_file", "redirect_http"},
	"db":            {"url"},
	"storage":       {"url", "cold_url", "disk_cap", "max_inflight", "inflight_wait", "slow_p95_ms"},
	"ingest":        {"auto_create_projects", "heartbeat_timeout", "rate_per_min", "batch_timeout"},
	"auth":          {"mode", "anonymous_read", "insecure_bind", "oidc_issuer_url", "oidc_client_id", "oidc_scopes", "oidc_allow_missing_email_verified", "oidc_auto_create_users", "oidc_roles_claim", "oidc_org_role_map", "oidc_default_role", "oidc_require_claim", "oidc_takeover_existing", "mcp_oidc_issuer_url", "mcp_oidc_audience", "mcp_oidc_client_id"},
	"observability": {"otel_endpoint", "metrics_max_series"},
	"jobs":          {"sweep_interval", "export_cap_rows", "export_job_ttl", "max_export_jobs"},
	"limits":        {"max_body_mb", "max_file_mb", "max_multipart_parts", "zip_bomb_factor", "max_batch_files", "pack_ceiling_kb"},
	"imports":       {"allow_private_hosts", "ref_salt_url", "max_attachment_mb", "max_file_mb", "max_total_mb", "max_files", "request_timeout"},
	"trackers":      {"allow_private_hosts"},
	"gates":         {"max_rules"},
	"analytics":     {"provider", "script_url", "site_id"},
	"errors":        {"dsn"},
	"cli":           {"project", "api_url", "discovery_root", "env_file"},
}

// nonSecretFileKeys are key-SHAPED names that are not secret VALUES:
// server.tls.key_file is a filesystem PATH (the file it points at holds
// the secret — and that file is never the config file), so it stays
// allowed while key/token/password/secret values keep being refused.
var nonSecretFileKeys = map[string]bool{
	"server.tls.key_file": true,
}

// secretishFileKey reports whether a TOML key name is secret-shaped:
// anything key/token/password/secret/credential is refused in the file,
// pointing at env/settings-DB instead (secrets never live in a committed
// file). "credential" joined the set with add-remote-import: import
// credentials are named imports.yaml entries, never TOML values.
func secretishFileKey(name string) bool {
	n := strings.ToLower(name)
	for _, frag := range []string{"token", "password", "secret", "key", "credential"} {
		if strings.Contains(n, frag) {
			return true
		}
	}
	return false
}

// secretEnvFor names the env var a rejected secret-shaped key should be
// set through (known keys map to their env var; anything else gets the
// generic pointer).
func secretEnvFor(leaf string) string {
	switch strings.ToLower(leaf) {
	case "admin_token":
		return "TESTORAMA_ADMIN_TOKEN"
	case "key_pepper":
		return "TESTORAMA_KEY_PEPPER"
	case "metrics_token":
		return "TESTORAMA_METRICS_TOKEN"
	case "credentials", "credential":
		return "imports.yaml in the config dir (TESTORAMA_CONFIG_DIR) — credentials are named entries there, referenced by name in remote-import requests"
	}
	return "the matching TESTORAMA_* env var"
}

// Load reads, decodes and validates one config file. Parse
// errors carry file:line; unknown keys carry a nearest-match
// suggestion; secret-shaped keys are rejected with an env pointer.
func Load(path string) (*Root, error) {
	raw, rerr := os.ReadFile(path) //nolint:gosec // G304: the operator's configuration file: the testorama.toml (or the file a command was pointed at) under TESTORAMA_CONFIG_DIR, the operator's own path; this loader is the validator (KnownFields and the secret-shaped key refusal) (fix-lint-gosec, R-LG-4)
	if rerr != nil {
		return nil, fmt.Errorf("config: %s unreadable: %w", path, rerr)
	}
	var root Root
	md, err := toml.NewDecoder(bytes.NewReader(raw)).Decode(&root)
	if err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return nil, fmt.Errorf("config: %s:%d: %w", path, pe.Position.Line, err)
		}
		return nil, fmt.Errorf("config: %s: %w", path, err)
	}
	if err := validateConfigFile(path, raw, &root, md); err != nil {
		return nil, err
	}
	return &root, nil
}

// validateConfigFile enforces the strict-file contract: no secrets, no
// unknown keys, enum/range/duration values valid — all with file
// context so a typo fails at boot, not at first use. raw (the file
// bytes) backs the file:line position of empty-boot-value errors.
func validateConfigFile(path string, raw []byte, root *Root, md toml.MetaData) error {
	// Secrets first: a secret-shaped key gets the pointed-at-env error,
	// not the generic unknown-key one.
	for _, k := range md.Keys() {
		if len(k) == 0 {
			continue
		}
		leaf := k[len(k)-1]
		if nonSecretFileKeys[k.String()] {
			continue // path-shaped, not a secret value (see the map's doc)
		}
		if secretishFileKey(leaf) {
			return fmt.Errorf("config: %s: %s is a secret — secrets never live in the config file; set it via env (%s) or the settings DB",
				path, k.String(), secretEnvFor(leaf))
		}
	}
	// Unknown keys: the FIRST in document order (md.Undecoded() lists the
	// keys as the file carries them) ends the load with an error naming
	// it; any further unknown key is not reported. The early end is the
	// intent, written here as the single pass it is: this function is a
	// chain of first-error returns (the secrets loop above ends the same
	// way), so a file is fixed one typo at a time. Reporting every
	// unknown key is a product item on the ledger (fix-lint-mechanical
	// Q-M1, the owner's ruling of 2026-12-03), never a side effect of
	// this check; TestConfigFileUnknownKeyFirstOnly pins the first.
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		got := undecoded[0].String()
		if sug, ok := nearestFileKey(got); ok {
			return fmt.Errorf("config: %s: unknown key %q — did you mean %q?", path, got, sug)
		}
		secs := make([]string, 0, len(KeySet))
		for s := range KeySet {
			secs = append(secs, s)
		}
		sortStrings(secs)
		return fmt.Errorf("config: %s: unknown key %q (known sections: %s)", path, got, strings.Join(secs, ", "))
	}

	// Values (file-sourced, so the messages name the file, not the env).
	// Empty-string boot values are never intentional: `addr = ""` boots
	// auth=keys on a RANDOM port (net.Listen("") binds :0) and empty
	// db/storage URLs die context-free at first connect. Reject at the
	// source, with position (removing the line keeps the default).
	keyPos := func(section, key string) string {
		if ln := fileKeyLine(raw, section, key); ln > 0 {
			return fmt.Sprintf("%s:%d", path, ln)
		}
		return path
	}
	nonEmpty := func(section, key string, v *string) error {
		if v == nil || strings.TrimSpace(*v) != "" {
			return nil
		}
		return fmt.Errorf("config: %s: %s.%s must not be empty — remove the line to keep the default, or set a value",
			keyPos(section, key), section, key)
	}
	dur := func(section, key, raw string) error {
		d, derr := time.ParseDuration(raw)
		switch {
		case derr != nil:
			return fmt.Errorf("config: %s: %s.%s must be a Go duration (e.g. \"15m\"), got %q", path, section, key, raw)
		case d <= 0:
			return fmt.Errorf("config: %s: %s.%s must be positive, got %q", path, section, key, raw)
		}
		return nil
	}
	pos := func(section, key string, v int) error {
		if v <= 0 {
			return fmt.Errorf("config: %s: %s.%s must be a positive integer, got %d", path, section, key, v)
		}
		return nil
	}
	if s := root.Server; s != nil {
		if err := nonEmpty("server", "addr", s.Addr); err != nil {
			return err
		}
		if len(s.TrustedProxies) > 0 {
			// Same parse the server runs: a malformed CIDR must fail at
			// load (with file context), not at the first forwarded request.
			if _, perr := ParseProxyCIDRs(s.TrustedProxies); perr != nil {
				return fmt.Errorf("config: %s: server.trusted_proxies: %w", path, perr)
			}
		}
		if t := s.TLS; t != nil {
			if err := nonEmpty("server.tls", "cert_file", t.CertFile); err != nil {
				return err
			}
			if err := nonEmpty("server.tls", "key_file", t.KeyFile); err != nil {
				return err
			}
			if cerr := ValidateTLSCertPair(deref(t.CertFile), deref(t.KeyFile)); cerr != nil {
				return fmt.Errorf("config: %s: %w", keyPos("server.tls", "cert_file"), cerr)
			}
		}
		if s.SSEPollInterval != nil {
			if err := dur("server", "sse_poll_interval", *s.SSEPollInterval); err != nil {
				return err
			}
		}
		if s.Roles != nil && !ValidRole(*s.Roles) {
			return fmt.Errorf("config: %s: server.roles must be one of api|worker|all, got %q", path, *s.Roles)
		}
		if s.APIVersion != nil {
			if err := apiversion.Default().ValidateDefault(*s.APIVersion); err != nil {
				return fmt.Errorf("config: %s: server.api_version: %w", path, err)
			}
		}
		// user_content_domain: no file-layer shape gate — an explicit empty
		// is a legitimate "off" (the boot default), and the export template
		// round-trips it; the registrable-grammar and separation law needs
		// the MERGED view, so applyEnv runs it — one law for both the env and
		// file spellings (the base_url scheme gate follows the same split).
	}
	if d := root.DB; d != nil {
		if err := nonEmpty("db", "url", d.URL); err != nil {
			return err
		}
	}
	if st := root.Storage; st != nil {
		if err := nonEmpty("storage", "cold_url", st.ColdURL); err != nil {
			return err
		}
		if err := nonEmpty("storage", "url", st.URL); err != nil {
			return err
		}
		if st.DiskCap != nil {
			if *st.DiskCap <= 0 || *st.DiskCap > 1 {
				return fmt.Errorf("config: %s: storage.disk_cap must be in (0,1], got %g", path, *st.DiskCap)
			}
		}
		// max_inflight and slow_p95_ms are the storage knobs where 0 is a
		// legal, meaningful value (no bound; the WARN off); the minimum of
		// inflight_wait is the merged view's law (applyEnv), the shape is
		// the file's.
		if st.MaxInflight != nil && *st.MaxInflight < 0 {
			return fmt.Errorf("config: %s: storage.max_inflight must be a non-negative integer (0 = no bound), got %d", path, *st.MaxInflight)
		}
		if st.SlowP95MS != nil && *st.SlowP95MS < 0 {
			return fmt.Errorf("config: %s: storage.slow_p95_ms must be a non-negative integer (0 = the WARN off), got %d", path, *st.SlowP95MS)
		}
		if st.InflightWait != nil {
			if err := dur("storage", "inflight_wait", *st.InflightWait); err != nil {
				return err
			}
		}
	}
	if i := root.Ingest; i != nil {
		if i.HeartbeatTimeout != nil {
			if err := dur("ingest", "heartbeat_timeout", *i.HeartbeatTimeout); err != nil {
				return err
			}
		}
		if i.BatchTimeout != nil {
			if err := dur("ingest", "batch_timeout", *i.BatchTimeout); err != nil {
				return err
			}
		}
	}
	if a := root.Auth; a != nil {
		if a.Mode != nil && !ValidAuthMode(*a.Mode) {
			return fmt.Errorf("config: %s: auth.mode must be one of none|single-admin|keys, got %q", path, *a.Mode)
		}
		// OIDC (add-mcp-oidc): pair/shape/scope validation on the
		// file-sourced values with file context; the issuer/scopes
		// validators are shared with the env layer (one law both
		// spellings fail under, like ParseProxyCIDRs).
		if err := nonEmpty("auth", "oidc_issuer_url", a.OIDCIssuerURL); err != nil {
			return err
		}
		if err := nonEmpty("auth", "oidc_client_id", a.OIDCClientID); err != nil {
			return err
		}
		issuer, client := deref(a.OIDCIssuerURL), deref(a.OIDCClientID)
		if err := ValidateOIDCPair(issuer, client); err != nil {
			return fmt.Errorf("config: %s: %w (auth.oidc_issuer_url / auth.oidc_client_id / TESTORAMA_OIDC_ISSUER_URL / TESTORAMA_OIDC_CLIENT_ID)", keyPos("auth", "oidc_issuer_url"), err)
		}
		if issuer != "" {
			if err := ValidateOIDCIssuer(issuer); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("auth", "oidc_issuer_url"), err)
			}
		}
		if len(a.OIDCScopes) > 0 {
			if err := ValidateOIDCScopes(a.OIDCScopes); err != nil {
				return fmt.Errorf("config: %s: auth.oidc_scopes: %w", keyPos("auth", "oidc_scopes"), err)
			}
		}
		// Just-in-time provisioning (add-oidc-jit-provisioning): the
		// file-sourced strings carry the empty-boot-value contract and
		// the shared shape validators, with file context; the map's
		// parse, the role vocabulary and the cross-key laws run on the
		// merged view (config.validateOIDCProvisioning), where the env
		// half is seen too.
		for _, k := range []struct {
			key string
			v   *string
		}{{"oidc_roles_claim", a.OIDCRolesClaim}, {"oidc_org_role_map", a.OIDCOrgRoleMap}, {"oidc_default_role", a.OIDCDefaultRole}, {"oidc_require_claim", a.OIDCRequireClaim}} {
			if err := nonEmpty("auth", k.key, k.v); err != nil {
				return err
			}
		}
		if v := deref(a.OIDCRolesClaim); v != "" {
			if err := ValidateOIDCRolesClaim(v); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("auth", "oidc_roles_claim"), err)
			}
		}
		if v := deref(a.OIDCRequireClaim); v != "" {
			if err := ValidateOIDCRequireClaim(v); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("auth", "oidc_require_claim"), err)
			}
		}
		// OIDC resource server (add-mcp-remote slice 2): the same
		// file-context law for the mcp_oidc knobs — pair, issuer shape,
		// audience shape; the merged view (config.validateMCPOIDCMerged)
		// adds the env half and the auth-mode dependency.
		if err := nonEmpty("auth", "mcp_oidc_issuer_url", a.MCPOIDCIssuerURL); err != nil {
			return err
		}
		if err := nonEmpty("auth", "mcp_oidc_audience", a.MCPOIDCAudience); err != nil {
			return err
		}
		if err := nonEmpty("auth", "mcp_oidc_client_id", a.MCPOIDCClientID); err != nil {
			return err
		}
		rsIssuer, rsAudience := deref(a.MCPOIDCIssuerURL), deref(a.MCPOIDCAudience)
		if err := ValidateMCPOIDCPair(rsIssuer, rsAudience); err != nil {
			return fmt.Errorf("config: %s: %w (auth.mcp_oidc_issuer_url / auth.mcp_oidc_audience / TESTORAMA_MCP_OIDC_ISSUER_URL / TESTORAMA_MCP_OIDC_AUDIENCE)", keyPos("auth", "mcp_oidc_issuer_url"), err)
		}
		if rsIssuer != "" {
			if err := ValidateOIDCIssuer(rsIssuer); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("auth", "mcp_oidc_issuer_url"), err)
			}
		}
		if rsAudience != "" {
			if err := ValidateMCPOIDCAudience(rsAudience); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("auth", "mcp_oidc_audience"), err)
			}
		}
	}
	if o := root.Observability; o != nil && o.OTelEndpoint != nil {
		if _, err := NormalizeOTelEndpoint(*o.OTelEndpoint); err != nil {
			return fmt.Errorf("config: %s: observability.otel_endpoint: %w", path, err)
		}
	}
	if j := root.Jobs; j != nil {
		if j.SweepInterval != nil {
			if err := dur("jobs", "sweep_interval", *j.SweepInterval); err != nil {
				return err
			}
		}
		if j.ExportJobTTL != nil {
			if err := dur("jobs", "export_job_ttl", *j.ExportJobTTL); err != nil {
				return err
			}
		}
	}
	if l := root.Limits; l != nil {
		// pack_ceiling_kb is the one limits knob where 0 is a legal,
		// meaningful value (packing off) — the rest go through pos().
		if l.PackCeilingKB != nil && *l.PackCeilingKB < 0 {
			return fmt.Errorf("config: %s: limits.pack_ceiling_kb must be a non-negative integer (0 = packing off), got %d",
				path, *l.PackCeilingKB)
		}
		for key, v := range map[string]*int{
			"max_body_mb":         l.MaxBodyMB,
			"max_file_mb":         l.MaxFileMB,
			"max_multipart_parts": l.MaxParts,
			"zip_bomb_factor":     l.ZipBombFactor,
			"max_batch_files":     l.MaxBatchFiles,
		} {
			if v != nil {
				if err := pos("limits", key, *v); err != nil {
					return err
				}
			}
		}
	}
	if im := root.Imports; im != nil {
		// max_attachment_mb is the one imports knob where 0 is a legal,
		// meaningful value (no gate) — the rest are strictly positive.
		if im.MaxAttachmentMB != nil && *im.MaxAttachmentMB < 0 {
			return fmt.Errorf("config: %s: imports.max_attachment_mb must be a non-negative integer (0 = no attachment gate), got %d",
				path, *im.MaxAttachmentMB)
		}
		for key, v := range map[string]*int{
			"max_file_mb":  im.MaxFileMB,
			"max_total_mb": im.MaxTotalMB,
			"max_files":    im.MaxFiles,
		} {
			if v != nil {
				if err := pos("imports", key, *v); err != nil {
					return err
				}
			}
		}
		if im.RequestTimeout != nil {
			if err := dur("imports", "request_timeout", *im.RequestTimeout); err != nil {
				return err
			}
		}
	}
	if g := root.Gates; g != nil && g.MaxRules != nil {
		if *g.MaxRules < 1 || *g.MaxRules > 10000 {
			return fmt.Errorf("config: %s: gates.max_rules must be in 1..10000 (the rule cap per project policy), got %d",
				path, *g.MaxRules)
		}
	}
	// Analytics + errors (add-pluggable-analytics): one law for the file
	// and env spellings — the shared validators below; file context added
	// here. The both-or-neither pairs fail at load so a half-configured
	// analytics section cannot boot silently doing nothing.
	if a := root.Analytics; a != nil {
		if err := nonEmpty("analytics", "provider", a.Provider); err != nil {
			return err
		}
		if err := nonEmpty("analytics", "script_url", a.ScriptURL); err != nil {
			return err
		}
		if err := nonEmpty("analytics", "site_id", a.SiteID); err != nil {
			return err
		}
		provider, script, site := deref(a.Provider), deref(a.ScriptURL), deref(a.SiteID)
		if err := ValidateAnalyticsPair(provider, script, site); err != nil {
			return fmt.Errorf("config: %s: %w (analytics.provider / analytics.script_url / analytics.site_id / TESTORAMA_ANALYTICS_*)",
				keyPos("analytics", "provider"), err)
		}
		if script != "" {
			if err := ValidateAnalyticsScriptURL(script); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("analytics", "script_url"), err)
			}
		}
	}
	if e := root.Errors; e != nil {
		if err := nonEmpty("errors", "dsn", e.DSN); err != nil {
			return err
		}
		if dsn := deref(e.DSN); dsn != "" {
			if err := ValidateErrorDSN(dsn); err != nil {
				return fmt.Errorf("config: %s: %w", keyPos("errors", "dsn"), err)
			}
		}
	}
	if cli := root.CLI; cli != nil {
		if err := nonEmpty("cli", "project", cli.Project); err != nil {
			return err
		}
		if err := nonEmpty("cli", "api_url", cli.APIURL); err != nil {
			return err
		}
		if err := nonEmpty("cli", "discovery_root", cli.DiscoveryRoot); err != nil {
			return err
		}
		if err := nonEmpty("cli", "env_file", cli.EnvFile); err != nil {
			return err
		}
		if cli.Project != nil && !projectSlugRe.MatchString(*cli.Project) {
			return fmt.Errorf("config: %s: cli.project must be a project id slug (lowercase letters, digits, dashes — the same shape the git fallback slugifies to), got %q",
				keyPos("cli", "project"), *cli.Project)
		}
		if cli.APIURL != nil {
			if u, uerr := url.Parse(*cli.APIURL); uerr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
				return fmt.Errorf("config: %s: cli.api_url must be an http(s) URL like \"http://testorama:8080\", got %q",
					keyPos("cli", "api_url"), *cli.APIURL)
			}
		}
	}
	return nil
}

// projectSlugRe is the project-id shape the [cli] section and the CLI's
// git/cwd fallback slugifier produce: lowercase letters, digits, dashes.
var projectSlugRe = regexp.MustCompile(`^[a-z0-9-]+$`)

// deref reads a pointer's value ("" for nil — pointer fields keep
// present/absent distinguishable, validation wants the plain value).
func deref[T any](v *T) T {
	var zero T
	if v == nil {
		return zero
	}
	return *v
}

// fileKeyLine locates the 1-based line of `key =` for section in raw:
// a bare key under its [section] header or a dotted `section.key =`.
// 0 = not found (caller falls back to path-only context). Runs only
// after a successful parse, so the key exists in any sane layout;
// inline tables and quoted keys fall back gracefully.
func fileKeyLine(raw []byte, section, key string) int {
	inSec := false
	for i, ln := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			inSec = t == "["+section+"]"
			continue
		}
		if (inSec && isKeyAssign(t, key)) || isKeyAssign(t, section+"."+key) {
			return i + 1
		}
	}
	return 0
}

// isKeyAssign reports whether line begins with `key =` (space/tab
// between the key and `=` optional).
func isKeyAssign(line, key string) bool {
	rest, ok := strings.CutPrefix(line, key)
	return ok && (strings.HasPrefix(rest, "=") ||
		strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "\t"))
}

// nearestFileKey suggests the closest known key for an unknown one:
// candidates are the section names and every section.leaf path; a
// suggestion is offered when the edit distance is small relative to
// the name (typos), otherwise the caller lists the sections.
func nearestFileKey(got string) (string, bool) {
	best, bestD := "", -1
	consider := func(cand string) {
		if d := editDistance(strings.ToLower(got), strings.ToLower(cand)); bestD < 0 || d < bestD {
			best, bestD = cand, d
		}
	}
	for sec, leaves := range KeySet {
		consider(sec)
		for _, leaf := range leaves {
			consider(sec + "." + leaf)
		}
	}
	if bestD <= 2 || bestD*3 <= len(got) {
		return best, true
	}
	return "", false
}

// editDistance is Levenshtein distance (suggestion quality only — not
// security-sensitive).
func editDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = minInt(prev[j]+1, minInt(cur[j-1]+1, prev[j-1]+cost))
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// ParseProxyCIDRs is the shared validator behind auth.NewProxyTrust and
// auth.Replace (boot and reload parse identically — a list that boots
// must also reload, and vice versa). It lives in this leaf package so
// file validation does not import the auth package (whose service layer
// pulls the database); auth delegates here. Pure net.ParseCIDR/IP work.
func ParseProxyCIDRs(cidrs []string) ([]*net.IPNet, error) {
	parsed := make([]*net.IPNet, 0, len(cidrs))
	for _, raw := range cidrs {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			return nil, fmt.Errorf("auth: trusted proxy entry is empty (got %q)", raw)
		}
		if _, ipnet, err := net.ParseCIDR(entry); err == nil {
			parsed = append(parsed, ipnet)
			continue
		}
		if ip := net.ParseIP(entry); ip != nil {
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			parsed = append(parsed, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		return nil, fmt.Errorf("auth: trusted proxy %q is not a CIDR or IP", raw)
	}
	return parsed, nil
}

// NormalizeOTelEndpoint validates the TESTORAMA_OTEL / observability.
// otel_endpoint spelling: empty or "off" disables; anything else must be
// otel://host:port. Moved from internal/obs (same reason as
// ParseProxyCIDRs: the obs package imports the OTLP SDK); obs delegates
// here so env, file and config-dir validation stay one code path.
func NormalizeOTelEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == OTelOff {
		return "", nil
	}
	const scheme = "otel://"
	if !strings.HasPrefix(raw, scheme) {
		return "", fmt.Errorf("TESTORAMA_OTEL must be %q or otel://host:port, got %q", "off", raw)
	}
	host := strings.TrimPrefix(raw, scheme)
	if host == "" || !strings.Contains(host, ":") {
		return "", fmt.Errorf("TESTORAMA_OTEL endpoint needs host:port, got %q", raw)
	}
	return host, nil
}

// ValidRole reports whether r is a legal server.roles value.
func ValidRole(r string) bool {
	switch r {
	case RoleAPI, RoleWorker, RoleAll:
		return true
	}
	return false
}

// ValidAuthMode reports whether m is a legal auth.mode value.
func ValidAuthMode(m string) bool {
	switch m {
	case AuthNone, AuthSingleAdmin, AuthKeys:
		return true
	}
	return false
}

// ValidateTLSCertPair enforces the both-or-neither contract of
// server.tls.cert_file / key_file (env or file context is added by the
// caller). A cert without its key (or vice versa) would boot plain HTTP
// while the operator believes TLS is on — fail at the boundary instead.
func ValidateTLSCertPair(certFile, keyFile string) error {
	if (certFile == "") != (keyFile == "") {
		return fmt.Errorf("config: tls cert_file and key_file must be set together (got cert=%q key=%q)", certFile, keyFile)
	}
	return nil
}

// ValidateOIDCRolesClaim validates the name of the claim the role map
// reads (add-oidc-jit-provisioning): 1-128 characters of letters,
// digits and `_ - . : /` — a JWT claim name's shape (groups, roles,
// urn:…, an https URL). The whitespace, `=` and `,` the map and the
// environment spellings lean on are refused.
func ValidateOIDCRolesClaim(name string) error {
	if n := len(name); n == 0 || n > 128 {
		return fmt.Errorf("oidc roles claim must be 1-128 characters (got %d)", n)
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '_' || r == '-' || r == '.' || r == ':' || r == '/':
		default:
			return fmt.Errorf("oidc roles claim %q is not a claim name (letters, digits and _ - . : / only)", name)
		}
	}
	return nil
}

// ValidateOIDCRequireClaim validates the required-claim value
// (add-oidc-jit-provisioning): 1-256 characters, no surrounding
// whitespace, no control character and no glob — `*` and `?` are never
// a pattern here, so a value carrying one is a mistake the boot names
// rather than a silent match-nothing.
func ValidateOIDCRequireClaim(value string) error {
	if n := len(value); n == 0 || n > 256 {
		return fmt.Errorf("oidc require claim must be 1-256 characters (got %d)", n)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("oidc require claim must not carry surrounding whitespace, got %q", value)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("oidc require claim must not carry control characters, got %q", value)
		}
		if r == '*' || r == '?' {
			return fmt.Errorf("oidc require claim is one exact value, never a glob (got %q)", value)
		}
	}
	return nil
}

// ValidateOIDCPair enforces the both-or-neither contract of the OIDC
// login knobs (add-mcp-oidc): issuer and client id are set together or
// not at all — a lone half would boot a login door that can never work
// while the operator believes SSO is on. Shared by the file and env
// layers; the caller adds layer context to the error.
func ValidateOIDCPair(issuer, clientID string) error {
	if (issuer == "") != (clientID == "") {
		return fmt.Errorf("oidc issuer and client id must be set together (got issuer=%q client=%q)", issuer, clientID)
	}
	return nil
}

// ValidateMCPOIDCPair enforces the both-or-neither contract of the OIDC
// resource-server knobs (add-mcp-remote slice 2): issuer and audience
// are set together or not at all — a lone half would boot a lane that
// can never validate a token while the operator believes bearer SSO is
// on. Shared by the file and env layers.
func ValidateMCPOIDCPair(issuer, audience string) error {
	if (issuer == "") != (audience == "") {
		return fmt.Errorf("mcp oidc issuer and audience must be set together (got issuer=%q audience=%q)", issuer, audience)
	}
	return nil
}

// ValidateMCPOIDCAudience validates the audience shape: a non-empty
// token without whitespace — it is a compared string on every token
// validation, never a URL (the issuer shape law stays with the issuer
// knob, ValidateOIDCIssuer, shared with the login plane).
func ValidateMCPOIDCAudience(audience string) error {
	t := strings.TrimSpace(audience)
	if t == "" {
		return fmt.Errorf("mcp oidc audience must not be empty")
	}
	if t != audience || strings.ContainsAny(audience, " \t\r\n") {
		return fmt.Errorf("mcp oidc audience must be a clean token without surrounding or embedded whitespace, got %q", audience)
	}
	return nil
}

// ValidateOIDCIssuer validates the OIDC issuer URL shape (add-mcp-
// oidc): an absolute https URL, or http for a loopback host (dev/test
// issuers — an https-only law would force self-signed cert pain on
// loopback stubs while gaining nothing). Query strings and fragments
// are refused: an issuer is an origin+path identity, never a request.
func ValidateOIDCIssuer(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("oidc issuer must be a URL, got %q", raw)
	}
	if u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("oidc issuer must be an absolute URL like \"https://sso.example.com\", got %q", raw)
	}
	loopback := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "https" && (u.Scheme != "http" || !loopback) {
		if loopback {
			return fmt.Errorf("oidc issuer must be https (http is allowed only on loopback hosts), got %q", raw)
		}
		return fmt.Errorf("oidc issuer must be an https URL like \"https://sso.example.com\", got %q", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return fmt.Errorf("oidc issuer must carry no query string or fragment (it is an origin+path identity, not a request), got %q", raw)
	}
	if u.User != nil {
		return fmt.Errorf("oidc issuer must carry no userinfo, got %q", raw)
	}
	return nil
}

// ValidateOIDCScopes validates the requested scope set (add-mcp-oidc):
// every token non-empty, no whitespace/commas (the authorize URL joins
// scopes with spaces — a comma or space inside one token would silently
// split it into something else), and \"openid\" present (OIDC discovery
// is the whole point; a scope set without it is a typo, not a choice).
func ValidateOIDCScopes(scopes []string) error {
	if len(scopes) == 0 {
		return nil // unset = the default set; the config layer fills it
	}
	hasOpenID := false
	for _, s := range scopes {
		t := strings.TrimSpace(s)
		if t == "" {
			return fmt.Errorf("scopes must not contain empty entries, got %v", scopes)
		}
		if t != s || strings.ContainsAny(s, " ,") {
			return fmt.Errorf("scope %q carries whitespace — pass clean tokens ([\"openid\", \"profile\", \"email\"] in TOML, comma-separated in TESTORAMA_OIDC_SCOPES)", s)
		}
		if t == "openid" {
			hasOpenID = true
		}
	}
	if !hasOpenID {
		return fmt.Errorf("scopes must include \"openid\" (OIDC login needs discovery and the id-token lane), got %v", scopes)
	}
	return nil
}

// ValidateAnalyticsProvider reports whether p is a legal analytics.
// provider value: "none" (the zero-telemetry default) or one of the
// NATIVE providers (umami, plausible — openspec add-pluggable-analytics;
// every other tool is a plugin build, never a config token here).
func ValidAnalyticsProvider(p string) bool {
	switch p {
	case AnalyticsNone, AnalyticsUmami, AnalyticsPlausible:
		return true
	}
	return false
}

// ValidateAnalyticsPair enforces the all-or-neither contract of the
// [analytics] knobs: provider "none" (or unset) means ZERO telemetry —
// a stray script_url/site_id next to it is a typo that would silently
// do nothing, so it refuses; a real provider needs BOTH the script URL
// and the site id (each alone boots a half-configured injection).
// Shared by the file and env layers; the caller adds layer context.
func ValidateAnalyticsPair(provider, scriptURL, siteID string) error {
	if provider != "" && !ValidAnalyticsProvider(provider) {
		return fmt.Errorf("analytics provider must be one of none|umami|plausible (others are plugin builds, not config tokens), got %q", provider)
	}
	if provider == "" || provider == AnalyticsNone {
		if scriptURL != "" || siteID != "" {
			return fmt.Errorf("analytics script_url/site_id are set without a provider — set analytics.provider (umami|plausible) too, or remove them (provider none = zero telemetry)")
		}
		return nil
	}
	if scriptURL == "" || siteID == "" {
		return fmt.Errorf("analytics provider %q needs both script_url and site_id (got script_url=%q site_id=%q)", provider, scriptURL, siteID)
	}
	return nil
}

// ValidateAnalyticsScriptURL validates the analytics script URL shape:
// an absolute http(s) URL (the browser fetches it; anything else would
// be a dead injection). Loopback hosts are allowed: self-hosted Umami/
// Plausible on the same box is a first-class deployment.
func ValidateAnalyticsScriptURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("analytics script_url must be an absolute http(s) URL like \"https://umami.example.com/script.js\", got %q", raw)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("analytics script_url must be http(s), got %q", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("analytics script_url must be a plain URL (no query, fragment or userinfo), got %q", raw)
	}
	if !ValidHostShape(u.Host) {
		return fmt.Errorf("analytics script_url host %q carries URL-unsafe characters (host CSP-injection guard: hosts are letters, digits, dots, dashes, colons and IPv6 brackets only)", u.Host)
	}
	return nil
}

// hostShapeRe is the URL-host grammar the CSP-injection guard enforces
// (fix-round finding 3): url.Parse accepts hosts like
// "a.com;script-src" verbatim, and a host carrying `;`, `,`, `'` or
// whitespace would splice a NEW DIRECTIVE into the CSP when the host
// is joined into script-src/connect-src. Letters, digits, dots,
// dashes, IPv6 brackets and the port colon only.
var hostShapeRe = regexp.MustCompile(`^[A-Za-z0-9.\-\[\]:]+$`)

// ValidHostShape reports whether a URL host is CSP-splice-safe (the
// guard behind analytics script_url and the errors DSN; both file and
// env spellings route through it).
func ValidHostShape(host string) bool {
	return host != "" && hostShapeRe.MatchString(host)
}

// ValidateErrorDSN validates a Sentry-compatible DSN (Sentry SaaS or
// self-hosted GlitchTip): scheme https (http allowed: GlitchTip behind
// plain HTTP on an intranet is a legitimate self-host), a public key in
// userinfo, a host, and a single-segment numeric project id path. The
// DSN is an ingest endpoint by design (client SDKs embed it), not a
// secret credential.
func ValidateErrorDSN(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("errors dsn must be a Sentry-compatible DSN like \"https://<key>@glitchtip.example.com/1\", got %q", raw)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("errors dsn must be https (http only for self-hosted intranet GlitchTip), got %q", raw)
	}
	if u.User == nil || u.User.Username() == "" {
		return fmt.Errorf("errors dsn must carry its public key in userinfo (\"https://<key>@host/<project>\"), got %q", raw)
	}
	if !ValidHostShape(u.Host) {
		return fmt.Errorf("errors dsn host %q carries URL-unsafe characters (host CSP-injection guard: hosts are letters, digits, dots, dashes, colons and IPv6 brackets only)", u.Host)
	}
	proj := strings.Trim(u.Path, "/")
	if proj == "" || strings.Contains(proj, "/") || !isDigits(proj) {
		return fmt.Errorf("errors dsn path must be the numeric project id (\"https://<key>@host/1\"), got %q", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		// Legacy DSNs carry a `#<secret>` fragment; modern ones never do.
		return fmt.Errorf("errors dsn must carry no query string or fragment (modern DSNs are \"https://<key>@host/<project>\"), got %q", raw)
	}
	return nil
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(s) > 0
}

// Role/auth enum tokens (mirrored from internal/config — the file layer
// validates them before the config package overlays anything; the
// constants live here so this package stays dependency-light).
const (
	RoleAPI         = "api"
	RoleWorker      = "worker"
	RoleAll         = "all"
	AuthNone        = "none"
	AuthSingleAdmin = "single-admin"
	AuthKeys        = "keys"

	// Analytics provider tokens (add-pluggable-analytics): none is the
	// zero-telemetry default; umami + plausible are the NATIVE compiled-in
	// providers; every other tool is a plugin build.
	AnalyticsNone      = "none"
	AnalyticsUmami     = "umami"
	AnalyticsPlausible = "plausible"

	// OTelOff is the observability.otel_endpoint / TESTORAMA_OTEL
	// disable token ("off" — the SDK is never initialized). obs.OTelOff
	// aliases it from the heavy side.
	OTelOff = "off"
)

// SecretishFileKey reports whether a TOML key name is secret-shaped:
// anything key/token/password/secret/credential is refused in the file,
// pointing at env/settings-DB instead (secrets never live in a
// committed file). Exported for the config package's export tests,
// which assert no secret-shaped key leaks into an export.
func SecretishFileKey(name string) bool { return secretishFileKey(name) }
