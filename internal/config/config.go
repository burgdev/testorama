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
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/obs"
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
}

// Config is the resolved runtime configuration.
type Config struct {
	// Addr is the HTTP listen address (TESTORAMA_ADDR, default ":8080").
	Addr string
	// DBURL selects the database: sqlite://path or postgres://dsn (TESTORAMA_DB).
	DBURL string
	// StorageURL selects the storage backend: fs://dir or s3://bucket/prefix (TESTORAMA_STORAGE).
	StorageURL string
	// DiskCapRatio triggers the disk alarm when disk usage exceeds it (TESTORAMA_DISK_CAP, default 0.9).
	DiskCapRatio float64
	// AutoCreateProjects creates a project on first ingest (default true).
	AutoCreateProjects bool
	// HeartbeatTimeout auto-finishes live launches after this inactivity
	// (TESTORAMA_HEARTBEAT_TIMEOUT, default 15m; spec 05 finish detection).
	HeartbeatTimeout time.Duration
	// SweepInterval is the finisher + outbox-prune interval
	// (TESTORAMA_SWEEP_INTERVAL, default 30s).
	SweepInterval time.Duration
	// SSEPollInterval is the outbox tail / progress poll interval
	// (TESTORAMA_SSE_POLL, default 200ms).
	SSEPollInterval time.Duration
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
	// none | single-admin | keys; production default "keys"). The zero
	// value means "unset" — hand-built configs (tests/dev) fall back to
	// none; FromEnv always fills the default.
	AuthMode string
	// AdminToken is the admin bearer token (TESTORAMA_ADMIN_TOKEN). When
	// empty, the first boot mints a bootstrap token and prints it once
	// (spec 08 failure table).
	AdminToken string
	// KeyPepper is the API-key hashing pepper (TESTORAMA_KEY_PEPPER or
	// auth.key_pepper in the config dir). Empty in keys mode = ephemeral
	// random pepper + loud warning (keys don't survive restarts).
	KeyPepper string
	// ConfigDir is the config-as-code directory (TESTORAMA_CONFIG_DIR,
	// spec 09 layout); empty = env-only configuration.
	ConfigDir string
	// BaseURL is the externally visible service URL (links, webhooks).
	BaseURL string
	// AnonymousRead enables single-admin mode's optional anonymous viewer
	// (auth.anonymous_read in the config dir).
	AnonymousRead bool
	// RateIngestPerMin / RateReadPerMin are the per-key rate caps
	// (TESTORAMA_RATE_INGEST / TESTORAMA_RATE_READ; spec 09 defaults
	// 100 / 600; 0 disables).
	RateIngestPerMin int
	RateReadPerMin   int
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
	// ConfigFile is the testorama.toml that participated in this
	// resolution ("" = none — env-only configuration; discovery in
	// file.go). Boot-time layer: no hot reload, env always wins.
	ConfigFile string
	// ConfigOrigin names where ConfigFile came from: "explicit"
	// (--config), "cwd", "xdg" or "system" (doctor reports it).
	ConfigOrigin string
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
)

// Role values (spec 09 growth path: same binary, roles split api/worker).
const (
	RoleAll    = "all"
	RoleAPI    = "api"
	RoleWorker = "worker"
)

// ValidRole reports whether r is a known role value.
func ValidRole(r string) bool {
	switch r {
	case RoleAll, RoleAPI, RoleWorker:
		return true
	}
	return false
}

// RunsJobs reports whether the role set runs background jobs (worker).
// The empty role (hand-built configs, pre-dating the knob) means all —
// the spec-09 single-box default.
func RunsJobs(role string) bool { return role == "" || role == RoleAll || role == RoleWorker }

// ServesHTTP reports whether the role set serves HTTP (api); the empty
// role means all (see RunsJobs).
func ServesHTTP(role string) bool { return role == "" || role == RoleAll || role == RoleAPI }

// Auth mode values (spec 08).
const (
	AuthNone        = "none"
	AuthSingleAdmin = "single-admin"
	AuthKeys        = "keys"
)

// ValidAuthMode reports whether m is a known deployment-time auth mode.
func ValidAuthMode(m string) bool {
	switch m {
	case AuthNone, AuthSingleAdmin, AuthKeys:
		return true
	}
	return false
}

// envKeys are the knobs the precedence resolver overlays with config-dir
// values when the environment did not set them (spec 09: one env var never
// overrides only part of a file's domain — env switches are coarse).
var envKeys = []string{
	"TESTORAMA_ADDR", "TESTORAMA_DB", "TESTORAMA_STORAGE", "TESTORAMA_AUTH",
	"TESTORAMA_ADMIN_TOKEN", "TESTORAMA_KEY_PEPPER", "TESTORAMA_BASE_URL",
	"TESTORAMA_MAX_BODY", "TESTORAMA_MAX_FILE", "TESTORAMA_MAX_PARTS",
	"TESTORAMA_ZIP_FACTOR", "TESTORAMA_API_VERSION",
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
	path, origin, derr := discoverConfigFile()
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
		if aerr := root.apply(c, path); aerr != nil {
			return nil, aerr
		}
	}
	if err := applyEnv(c); err != nil {
		return nil, err
	}
	c.ConfigFile, c.ConfigOrigin = path, origin
	return c, nil
}

// defaultConfig is the built-in baseline every layer overlays
// (spec 02 limits, spec 08 auth defaults, spec 05 timing windows).
func defaultConfig() *Config {
	return &Config{
		Addr:               ":8080",
		DBURL:              "sqlite://data/testorama.db",
		StorageURL:         "fs://data",
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		HeartbeatTimeout:   15 * time.Minute,
		SweepInterval:      30 * time.Second,
		SSEPollInterval:    200 * time.Millisecond,
		EventWindow:        4096,
		ExportCapRows:      100000,
		ExportJobTTL:       15 * time.Minute,
		MaxExportJobs:      2,
		AuthMode:           AuthKeys,
		RateIngestPerMin:   100,
		RateReadPerMin:     600,
		MetricsMaxSeries:   obs.DefaultMaxSeries,
		OTelEndpoint:       obs.OTelOff,
		Roles:              RoleAll,
		Limits: Limits{
			MaxBodyBytes:      int64(defaultMaxBodyMB) << 20,
			MaxFileBytes:      int64(defaultMaxFileMB) << 20,
			MaxMultipartParts: defaultMaxParts,
			ZipBombFactor:     defaultZipFactor,
		},
	}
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
	sweepInterval, err := envDur("TESTORAMA_SWEEP_INTERVAL", c.SweepInterval)
	if err != nil {
		return err
	}
	ssePoll, err := envDur("TESTORAMA_SSE_POLL", c.SSEPollInterval)
	if err != nil {
		return err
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
	c.AutoCreateProjects = envBool("TESTORAMA_AUTO_CREATE_PROJECTS", c.AutoCreateProjects)
	c.HeartbeatTimeout = heartbeatTimeout
	c.SweepInterval = sweepInterval
	c.SSEPollInterval = ssePoll
	c.EventWindow = eventWindow
	c.ExportCapRows = exportCap
	c.ExportJobTTL = exportTTL
	c.MaxExportJobs = maxExportJobs
	c.APIVersion = envOr("TESTORAMA_API_VERSION", c.APIVersion)
	c.AuthMode = authMode
	c.AdminToken = envOr("TESTORAMA_ADMIN_TOKEN", "")
	c.KeyPepper = envOr("TESTORAMA_KEY_PEPPER", "")
	c.ConfigDir = envOr("TESTORAMA_CONFIG_DIR", c.ConfigDir)
	c.BaseURL = envOr("TESTORAMA_BASE_URL", c.BaseURL)
	c.RateIngestPerMin = rateIngest
	c.RateReadPerMin = rateRead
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
	}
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

// ValidateLoopbackBind enforces the spec-08 guard: auth mode `none` is a
// dev/localhost convenience and MUST refuse to start on a non-loopback
// bind — no accidental open box. An empty host (":8080") binds every
// interface and is rejected too.
func ValidateLoopbackBind(mode, addr string) error {
	if mode != AuthNone {
		return nil
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("config: cannot parse bind address %q: %w", addr, err)
	}
	if host == "" {
		return fmt.Errorf("config: auth mode none refuses a non-loopback bind: %q listens on all interfaces; set TESTORAMA_ADDR=127.0.0.1:8080 or use auth mode keys/single-admin", addr)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("config: auth mode none refuses a non-loopback bind %q; bind 127.0.0.1/localhost or use auth mode keys/single-admin", addr)
}
