package config

// file.go — the file-layer shim (openspec add-thin-client): the
// discovery/decode/validate core of testorama.toml moved to the light
// leaf package internal/config/cfgfile so the client commands
// (run/watch/upload, shared with the thin testo-client binary) resolve
// [cli] settings without linking this package's heavy closure
// (obs → prometheus/otel, auth → db → sqlite, plugins). This file keeps
// internal/config compiling unchanged: aliases for the moved types and
// functions, the file→Config overlay (apply — the one piece that needs
// the Config type, so it lives here), and re-exports of the public
// surface other packages rely on.
//
// Layering unchanged: defaults < testorama.toml < config dir (YAML,
// spec 09) < env < DB runtime overrides. Env ALWAYS wins over the file
// (12-factor: CI injects env into a container that also mounts a file).
//
// The file is boot-time only — no hot reload (restart to apply), unlike
// the config dir. Discovery order, first hit wins and missing-is-fine:
//
//	--config PATH > ./testorama.toml
//	              > $XDG_CONFIG_HOME/testorama/config.toml
//	              > /etc/testorama/testorama.toml
//
// Strict validation (in cfgfile): unknown keys fail with a
// nearest-match suggestion, secret-shaped names (key/token/password/
// secret/credential) are rejected outright — secrets live in env or the
// settings DB, never in a file that gets committed/pushed.

import (
	"fmt"
	"time"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

// fileRoot aliases the moved mirror struct so FromEnv, schema.go and
// the tests keep their names (schema.go's reflect walk and the JSON
// Schema generator target the same type).
type fileRoot = cfgfile.Root

// fileSchema aliases the closed key set (unknown-key suggestions and
// the schema cross-check in schema_test read it).
var fileSchema = cfgfile.KeySet

// Origins reported by doctor/export for the loaded file.
const (
	FileOriginExplicit = cfgfile.FileOriginExplicit // --config PATH
	FileOriginCWD      = cfgfile.FileOriginCWD      // ./testorama.toml
	FileOriginXDG      = cfgfile.FileOriginXDG      // $XDG_CONFIG_HOME/testorama/config.toml
	FileOriginSystem   = cfgfile.FileOriginSystem   // /etc/testorama/testorama.toml
)

// SetExplicitConfigFile pins the config file path (--config). The main
// (fat or thin — same law) strips the flag before subcommand dispatch
// and every loader then resolves through it. Takes precedence over all
// discovery candidates. An explicit-but-missing path is a startup
// error, not a silent skip.
func SetExplicitConfigFile(path string) { cfgfile.SetExplicitConfigFile(path) }

// discoverConfigFile is the package-internal spelling of cfgfile.Discover.
func discoverConfigFile() (path, origin string, warnings []string, err error) {
	return cfgfile.Discover()
}

// loadConfigFile is the package-internal spelling of cfgfile.Load.
func loadConfigFile(path string) (*fileRoot, error) { return cfgfile.Load(path) }

// ValidRole reports whether r is a legal server.roles value (the token
// set and the check live in cfgfile — one source of truth).
func ValidRole(r string) bool { return cfgfile.ValidRole(r) }

// ValidAuthMode reports whether m is a legal auth.mode value.
func ValidAuthMode(m string) bool { return cfgfile.ValidAuthMode(m) }

// ValidateTLSCertPair enforces the both-or-neither contract of
// server.tls.cert_file / key_file (env or file context is added by the
// caller). A cert without its key (or vice versa) would boot plain HTTP
// while the operator believes TLS is on — fail at the boundary instead.
func ValidateTLSCertPair(certFile, keyFile string) error {
	return cfgfile.ValidateTLSCertPair(certFile, keyFile)
}

// deref reads a pointer's value ("" for nil — pointer fields keep
// present/absent distinguishable, the overlay wants the plain value).
func deref[T any](v *T) T {
	var zero T
	if v == nil {
		return zero
	}
	return *v
}

// applyFileRoot overlays the file onto a defaults-resolved Config,
// recording which env knobs the file provided (FileSet — the Manager
// labels the source layer "file" for doctor/export visibility). Was
// fileRoot.apply before the cfgfile split; it stays here because it
// writes *Config, a type the leaf package must not know.
func applyFileRoot(f *fileRoot, c *Config, path string) error {
	fs := map[string]bool{}
	setStr := func(v *string, envName string, dst *string) {
		if v != nil {
			*dst = *v
			fs[envName] = true
		}
	}
	setInt := func(v *int, envName string, dst *int) {
		if v != nil {
			*dst = *v
			fs[envName] = true
		}
	}
	setDur := func(v *string, envName string, dst *time.Duration) error {
		if v == nil {
			return nil
		}
		d, err := time.ParseDuration(*v)
		if err != nil || d <= 0 {
			// cfgfile validation already reported with file context;
			// unreachable in practice, kept defensive.
			return fmt.Errorf("config: %s: invalid duration %q", path, *v)
		}
		*dst = d
		fs[envName] = true
		return nil
	}
	if s := f.Server; s != nil {
		setStr(s.Addr, "TESTORAMA_ADDR", &c.Addr)
		setStr(s.BaseURL, "TESTORAMA_BASE_URL", &c.BaseURL)
		// User-content domain (add-security-gates 8.14): file spelling of
		// the SaaS content-host knob; applyEnv validates the merged view
		// (env wins per knob, like base_url).
		setStr(s.UserContentDomain, "TESTORAMA_USER_CONTENT_DOMAIN", &c.UserContentDomain)
		setStr(s.APIVersion, "TESTORAMA_API_VERSION", &c.APIVersion)
		setStr(s.Roles, "TESTORAMA_ROLES", &c.Roles)
		setStr(s.ConfigDir, "TESTORAMA_CONFIG_DIR", &c.ConfigDir)
		if err := setDur(s.SSEPollInterval, "TESTORAMA_SSE_POLL", &c.SSEPollInterval); err != nil {
			return err
		}
		setInt(s.EventWindow, "TESTORAMA_EVENT_WINDOW", &c.EventWindow)
		setInt(s.RateReadPerMin, "TESTORAMA_RATE_READ", &c.RateReadPerMin)
		if s.PublicAttachments != nil {
			c.PublicAttachments = *s.PublicAttachments
			fs["TESTORAMA_PUBLIC_ATTACHMENTS"] = true
		}
		if s.MigrateOnBoot != nil {
			c.MigrateOnBoot = *s.MigrateOnBoot
			fs["TESTORAMA_MIGRATE_ON_BOOT"] = true
		}
		if s.TrustedProxies != nil {
			c.TrustedProxies = s.TrustedProxies
			fs["TESTORAMA_TRUSTED_PROXIES"] = true
		}
		if t := s.TLS; t != nil {
			setStr(t.CertFile, "TESTORAMA_TLS_CERT_FILE", &c.TLSCertFile)
			setStr(t.KeyFile, "TESTORAMA_TLS_KEY_FILE", &c.TLSKeyFile)
			if t.RedirectHTTP != nil {
				c.TLSRedirectHTTP = *t.RedirectHTTP
				fs["TESTORAMA_TLS_REDIRECT_HTTP"] = true
			}
		}
	}
	if d := f.DB; d != nil {
		setStr(d.URL, "TESTORAMA_DB", &c.DBURL)
	}
	if st := f.Storage; st != nil {
		setStr(st.URL, "TESTORAMA_STORAGE", &c.StorageURL)
		setStr(st.ColdURL, "TESTORAMA_STORAGE_COLD", &c.StorageColdURL)
		if st.DiskCap != nil {
			c.DiskCapRatio = *st.DiskCap
			fs["TESTORAMA_DISK_CAP"] = true
		}
		setInt(st.MaxInflight, "TESTORAMA_STORAGE_MAX_INFLIGHT", &c.StorageMaxInflight)
		if err := setDur(st.InflightWait, "TESTORAMA_STORAGE_INFLIGHT_WAIT", &c.StorageInflightWait); err != nil {
			return err
		}
		setInt(st.SlowP95MS, "TESTORAMA_STORAGE_SLOW_P95_MS", &c.StorageSlowP95MS)
	}
	if i := f.Ingest; i != nil {
		if i.AutoCreateProjects != nil {
			c.AutoCreateProjects = *i.AutoCreateProjects
			fs["TESTORAMA_AUTO_CREATE_PROJECTS"] = true
		}
		if err := setDur(i.HeartbeatTimeout, "TESTORAMA_HEARTBEAT_TIMEOUT", &c.HeartbeatTimeout); err != nil {
			return err
		}
		if err := setDur(i.BatchTimeout, "TESTORAMA_INGEST_BATCH_TIMEOUT", &c.IngestBatchTimeout); err != nil {
			return err
		}
		setInt(i.RatePerMin, "TESTORAMA_RATE_INGEST", &c.RateIngestPerMin)
	}
	if a := f.Auth; a != nil {
		setStr(a.Mode, "TESTORAMA_AUTH", &c.AuthMode)
		// OIDC (add-mcp-oidc): the three knobs overlay with env-keyed
		// FileSet marks (they all have env spellings); pair/shape/scope
		// validation runs in cfgfile at load and again on the merged
		// view in applyEnv — env wins per knob here.
		setStr(a.OIDCIssuerURL, "TESTORAMA_OIDC_ISSUER_URL", &c.OIDCIssuerURL)
		setStr(a.OIDCClientID, "TESTORAMA_OIDC_CLIENT_ID", &c.OIDCClientID)
		// OIDC resource server (add-mcp-remote slice 2): same env-keyed
		// overlay for the mcp knobs; pair/shape validation ran in cfgfile
		// at load and runs again on the merged view in applyEnv.
		setStr(a.MCPOIDCIssuerURL, "TESTORAMA_MCP_OIDC_ISSUER_URL", &c.MCPOIDCIssuerURL)
		setStr(a.MCPOIDCAudience, "TESTORAMA_MCP_OIDC_AUDIENCE", &c.MCPOIDCAudience)
		setStr(a.MCPOIDCClientID, "TESTORAMA_MCP_OIDC_CLIENT_ID", &c.MCPOIDCClientID)
		if a.OIDCScopes != nil {
			c.OIDCScopes = a.OIDCScopes
			fs["TESTORAMA_OIDC_SCOPES"] = true
		}
		if a.AllowMissingEmailVerified != nil {
			c.OIDCAllowMissingEmailVerified = *a.AllowMissingEmailVerified
			fs["TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED"] = true
		}
		// Just-in-time provisioning (add-oidc-jit-provisioning): the six
		// knobs overlay with env-keyed FileSet marks; the shapes ran in
		// cfgfile at load; the cross-key laws and the map's parse run on
		// the merged view in applyEnv (validateOIDCProvisioning).
		setStr(a.OIDCRolesClaim, "TESTORAMA_OIDC_ROLES_CLAIM", &c.OIDCRolesClaim)
		setStr(a.OIDCOrgRoleMap, "TESTORAMA_OIDC_ORG_ROLE_MAP", &c.OIDCOrgRoleMap)
		setStr(a.OIDCDefaultRole, "TESTORAMA_OIDC_DEFAULT_ROLE", &c.OIDCDefaultRole)
		setStr(a.OIDCRequireClaim, "TESTORAMA_OIDC_REQUIRE_CLAIM", &c.OIDCRequireClaim)
		if a.OIDCAutoCreateUsers != nil {
			c.OIDCAutoCreateUsers = *a.OIDCAutoCreateUsers
			fs["TESTORAMA_OIDC_AUTO_CREATE_USERS"] = true
		}
		if a.OIDCTakeoverExisting != nil {
			c.OIDCTakeoverExisting = *a.OIDCTakeoverExisting
			fs["TESTORAMA_OIDC_TAKEOVER_EXISTING"] = true
		}
		if a.AnonymousRead != nil {
			c.AnonymousRead = *a.AnonymousRead
			// Path-keyed (no env var exists for this knob): markDefaults
			// attributes Sources["auth.anonymous_read"] = "file" from it.
			fs["auth.anonymous_read"] = true
		}
		if a.InsecureBind != nil {
			c.InsecureBind = *a.InsecureBind
			fs["auth.insecure_bind"] = true
		}
	}
	if o := f.Observability; o != nil {
		setStr(o.OTelEndpoint, "TESTORAMA_OTEL", &c.OTelEndpoint)
		setInt(o.MetricsMaxSeries, "TESTORAMA_METRICS_MAX_SERIES", &c.MetricsMaxSeries)
	}
	if j := f.Jobs; j != nil {
		if err := setDur(j.SweepInterval, "TESTORAMA_SWEEP_INTERVAL", &c.SweepInterval); err != nil {
			return err
		}
		setInt(j.ExportCapRows, "TESTORAMA_EXPORT_CAP", &c.ExportCapRows)
		if err := setDur(j.ExportJobTTL, "TESTORAMA_EXPORT_TTL", &c.ExportJobTTL); err != nil {
			return err
		}
		setInt(j.MaxExportJobs, "TESTORAMA_MAX_EXPORT_JOBS", &c.MaxExportJobs)
	}
	if l := f.Limits; l != nil {
		if l.MaxBodyMB != nil {
			c.Limits.MaxBodyBytes = int64(*l.MaxBodyMB) << 20
			fs["TESTORAMA_MAX_BODY"] = true
		}
		if l.MaxFileMB != nil {
			c.Limits.MaxFileBytes = int64(*l.MaxFileMB) << 20
			fs["TESTORAMA_MAX_FILE"] = true
		}
		if l.MaxParts != nil {
			c.Limits.MaxMultipartParts = int64(*l.MaxParts)
			fs["TESTORAMA_MAX_PARTS"] = true
		}
		if l.ZipBombFactor != nil {
			c.Limits.ZipBombFactor = int64(*l.ZipBombFactor)
			fs["TESTORAMA_ZIP_FACTOR"] = true
		}
		if l.MaxBatchFiles != nil {
			c.Limits.MaxBatchFiles = *l.MaxBatchFiles
			fs["TESTORAMA_MAX_BATCH_FILES"] = true
		}
		if l.PackCeilingKB != nil {
			c.Limits.PackCeilingKB = *l.PackCeilingKB
			fs["TESTORAMA_PACK_CEILING_KB"] = true
		}
	}
	if im := f.Imports; im != nil {
		if im.AllowPrivateHosts != nil {
			c.Imports.AllowPrivateHosts = *im.AllowPrivateHosts
			fs["imports.allow_private_hosts"] = true
		}
		if im.RefSaltURL != nil {
			c.Imports.RefSaltURL = *im.RefSaltURL
			fs["imports.ref_salt_url"] = true
		}
		if im.MaxAttachmentMB != nil {
			c.Imports.MaxAttachmentBytes = int64(*im.MaxAttachmentMB) << 20
			fs["imports.max_attachment_mb"] = true
		}
		if im.MaxFileMB != nil {
			c.Imports.MaxFileBytes = int64(*im.MaxFileMB) << 20
			fs["imports.max_file_mb"] = true
		}
		if im.MaxTotalMB != nil {
			c.Imports.MaxTotalBytes = int64(*im.MaxTotalMB) << 20
			fs["imports.max_total_mb"] = true
		}
		if im.MaxFiles != nil {
			c.Imports.MaxFiles = *im.MaxFiles
			fs["imports.max_files"] = true
		}
		if im.RequestTimeout != nil {
			d, derr := time.ParseDuration(*im.RequestTimeout)
			if derr != nil || d <= 0 {
				return fmt.Errorf("config: %s: imports.request_timeout invalid (validated earlier): %q", path, *im.RequestTimeout)
			}
			c.Imports.RequestTimeout = d
			fs["imports.request_timeout"] = true
		}
	}
	if tr := f.Trackers; tr != nil {
		if tr.AllowPrivateHosts != nil {
			c.Trackers.AllowPrivateHosts = tr.AllowPrivateHosts
			// Path-keyed (no env var for this knob): markDefaults attributes
			// Sources["trackers.allow_private_hosts"] = "file" from it.
			fs["trackers.allow_private_hosts"] = true
		}
	}
	// Analytics + errors (add-pluggable-analytics): the file overlays
	// with env-keyed FileSet marks; the merged pair/shape validation runs
	// in applyEnv over the merged view (env wins per knob here, the
	// TLS/OIDC precedent).
	if a := f.Analytics; a != nil {
		setStr(a.Provider, "TESTORAMA_ANALYTICS_PROVIDER", &c.Analytics.Provider)
		setStr(a.ScriptURL, "TESTORAMA_ANALYTICS_SCRIPT_URL", &c.Analytics.ScriptURL)
		setStr(a.SiteID, "TESTORAMA_ANALYTICS_SITE_ID", &c.Analytics.SiteID)
	}
	if e := f.Errors; e != nil {
		setStr(e.DSN, "TESTORAMA_ERRORS_DSN", &c.Errors.DSN)
	}
	if g := f.Gates; g != nil && g.MaxRules != nil {
		c.Gates.MaxRules = *g.MaxRules
		fs["TESTORAMA_GATE_MAX_RULES"] = true
	}
	c.FileSet = fs
	return nil
}
