package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Config export / import (spec 09): export writes the EFFECTIVE config in
// the same git-friendly schema as the config dir; import validates, reports
// a diff and merges. Secrets NEVER appear in output (admin token, key
// pepper, secret-typed settings) — the export carries structure, the
// secret store carries values. DB runtime overrides are excluded unless
// explicitly requested (the source export stays git-reproducible).

// ExportYAML renders the effective base config as testorama.yaml content.
// Boot-critical keys carry the `# boot` marker; layer sources are noted in
// comments (visible drift); secrets render as empty with a redaction note.
func ExportYAML(snap *Snapshot, includeDBOverrides bool) []byte {
	c := snap.Eff
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# testorama effective configuration (exported %s)", time.Now().UTC().Format(time.RFC3339))
	line("# secrets are never exported; re-provision auth.admin_token /")
	line("# auth.key_pepper from the secret store after a restore.")
	line("")
	line("# boot: applies only after restart")
	line("base_url: %s", RedactURL(c.BaseURL))
	line("db: %s", RedactURL(c.DBURL))
	line("storage: %s", RedactURL(c.StorageURL))
	if c.StorageColdURL != "" {
		line("storage_cold: %s", RedactURL(c.StorageColdURL))
	}
	line("auth:")
	src := func(path string) string {
		if s, ok := snap.Sources[path]; ok {
			return s
		}
		return "default"
	}
	line("  mode: %s # boot; source: %s", c.AuthMode, src("auth.mode"))
	line("  admin_token: \"\" # secret: never exported; source: %s", src("auth.admin_token"))
	line("  key_pepper: \"\" # secret: never exported; source: %s", src("auth.key_pepper"))
	line("  anonymous_read: %v", c.AnonymousRead)
	line("  insecure_bind: %v", c.InsecureBind)
	if c.OIDCConfigured() {
		line("  oidc_issuer_url: %s # boot; source: %s", c.OIDCIssuerURL, src("auth.oidc_issuer_url"))
		line("  oidc_client_id: %s", c.OIDCClientID)
		line("  oidc_scopes: [%s]", strings.Join(c.OIDCScopes, ", "))
		line("  oidc_allow_missing_email_verified: %v", c.OIDCAllowMissingEmailVerified)
	}
	if c.MCPOIDCConfigured() {
		line("  mcp_oidc_issuer_url: %s # boot; source: %s", c.MCPOIDCIssuerURL, src("auth.mcp_oidc_issuer_url"))
		line("  mcp_oidc_audience: %s", c.MCPOIDCAudience)
		if c.MCPOIDCClientID != "" { // optional: never an empty value line
			line("  mcp_oidc_client_id: %s", c.MCPOIDCClientID)
		}
	}
	line("limits:")
	line("  max_body_mb: %d # source: %s", c.Limits.MaxBodyBytes>>20, src("limits.max_body_mb"))
	line("  max_file_mb: %d # source: %s", c.Limits.MaxFileBytes>>20, src("limits.max_file_mb"))
	line("  max_multipart_parts: %d # source: %s", c.Limits.MaxMultipartParts, src("limits.max_multipart_parts"))
	line("  zip_bomb_factor: %d # source: %s", c.Limits.ZipBombFactor, src("limits.zip_bomb_factor"))
	if includeDBOverrides {
		line("")
		line("# DB runtime overrides currently applied (config export --effective):")
		var keys []string
		for p, s := range snap.Sources {
			if s == "db" {
				keys = append(keys, p)
			}
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			line("# (none)")
		}
		for _, p := range keys {
			line("# overridden:db %s", p)
		}
	}
	if snap.Dir != nil && snap.Dir.Retention != nil {
		line("")
		line("# retention (retention.yaml)")
		if snap.Dir.Retention.Days != nil {
			line("retention:")
			line("  days: %d", *snap.Dir.Retention.Days)
		}
	}
	return []byte(b.String())
}

// redacted is the mask replacing credential parts in exported URLs.
const redacted = "REDACTED"

// secretishParam names query parameters that may carry credentials when
// operators inline them (AWS-style keys in DSN query strings).
func secretishParam(k string) bool {
	switch strings.ToLower(k) {
	case "password", "pass", "secret", "secret_key", "secretaccesskey",
		"token", "access_token", "access_key", "accesskey", "apikey", "api_key", "key":
		return true
	}
	return false
}

// RedactURL masks credential-bearing parts of a db/storage URL while
// keeping its shape (scheme, host, path) visible for drift triage: the
// userinfo password and secret-shaped query values render as REDACTED.
// Secrets NEVER appear in exports (spec 09) — a DSN like
// postgres://u:pass@h/db exports as postgres://u:REDACTED@h/db. Non-URL
// values (fs paths, cred-less sqlite/s3 URLs) pass through unchanged.
func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" && u.User == nil {
		return raw // not a URL — nothing credential-shaped to mask
	}
	if u.User != nil {
		if _, hasPW := u.User.Password(); hasPW {
			u.User = url.UserPassword(u.User.Username(), redacted)
		}
	}
	q := u.Query()
	changed := false
	for k := range q {
		if secretishParam(k) {
			q.Set(k, redacted)
			changed = true
		}
	}
	if changed {
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// DiffSummary lists the overlay-relevant differences between two snapshots
// (bounded, audit-friendly: "limits.max_body_mb: 100 → 1").
func DiffSummary(old, new *Snapshot) []string {
	if old == nil || new == nil || old.Eff == nil || new.Eff == nil {
		return nil
	}
	var out []string
	cmp := func(path, a, b string) {
		if a != b {
			out = append(out, path+": "+a+" → "+b)
		}
	}
	cmp("base_url", old.Eff.BaseURL, new.Eff.BaseURL)
	cmp("db", old.Eff.DBURL, new.Eff.DBURL)
	cmp("storage", old.Eff.StorageURL, new.Eff.StorageURL)
	cmp("storage_cold", old.Eff.StorageColdURL, new.Eff.StorageColdURL)
	cmp("auth.mode", old.Eff.AuthMode, new.Eff.AuthMode)
	cmp("auth.anonymous_read", fmt.Sprint(old.Eff.AnonymousRead), fmt.Sprint(new.Eff.AnonymousRead))
	cmp("auth.insecure_bind", fmt.Sprint(old.Eff.InsecureBind), fmt.Sprint(new.Eff.InsecureBind))
	cmp("auth.oidc_issuer_url", old.Eff.OIDCIssuerURL, new.Eff.OIDCIssuerURL)
	cmp("auth.oidc_client_id", old.Eff.OIDCClientID, new.Eff.OIDCClientID)
	cmp("auth.oidc_scopes", strings.Join(old.Eff.OIDCScopes, ","), strings.Join(new.Eff.OIDCScopes, ","))
	// Just-in-time provisioning (add-oidc-jit-provisioning, D4): one line
	// per key, so an import that turns the map on shows its diff line.
	cmp("auth.oidc_auto_create_users", fmt.Sprint(old.Eff.OIDCAutoCreateUsers), fmt.Sprint(new.Eff.OIDCAutoCreateUsers))
	cmp("auth.oidc_roles_claim", old.Eff.OIDCRolesClaim, new.Eff.OIDCRolesClaim)
	cmp("auth.oidc_org_role_map", old.Eff.OIDCOrgRoleMap, new.Eff.OIDCOrgRoleMap)
	cmp("auth.oidc_default_role", old.Eff.OIDCDefaultRole, new.Eff.OIDCDefaultRole)
	cmp("auth.oidc_require_claim", old.Eff.OIDCRequireClaim, new.Eff.OIDCRequireClaim)
	cmp("auth.oidc_takeover_existing", fmt.Sprint(old.Eff.OIDCTakeoverExisting), fmt.Sprint(new.Eff.OIDCTakeoverExisting))
	cmp("auth.mcp_oidc_issuer_url", old.Eff.MCPOIDCIssuerURL, new.Eff.MCPOIDCIssuerURL)
	cmp("auth.mcp_oidc_audience", old.Eff.MCPOIDCAudience, new.Eff.MCPOIDCAudience)
	cmp("auth.mcp_oidc_client_id", old.Eff.MCPOIDCClientID, new.Eff.MCPOIDCClientID)
	cmp("limits.max_body_mb", fmt.Sprint(old.Eff.Limits.MaxBodyBytes>>20), fmt.Sprint(new.Eff.Limits.MaxBodyBytes>>20))
	cmp("limits.max_file_mb", fmt.Sprint(old.Eff.Limits.MaxFileBytes>>20), fmt.Sprint(new.Eff.Limits.MaxFileBytes>>20))
	return out
}

// ImportFile validates an exported testorama.yaml, reports its diff against
// the current snapshot, and merges it into the config dir (backup-free
// merge: unknown keys are ignored per the PoC import semantics; the file
// lands as testorama.yaml for the next reload/restart). Secrets in the
// import payload are refused — import is a git-surface operation.
func ImportFile(dirPath string, raw []byte, current *Snapshot) (diff []string, err error) {
	base := &BaseFile{}
	if err := strictUnmarshal(raw, base, "import"); err != nil {
		return nil, err
	}
	if base.Auth.AdminToken != "" || base.Auth.KeyPepper != "" {
		return nil, fmt.Errorf("config: import refuses secrets (auth.admin_token / auth.key_pepper must be empty; re-provision from the secret store)")
	}
	if err := validateBase(base); err != nil {
		return nil, err
	}
	if current != nil && current.Eff != nil {
		// Merge semantics (PoC import rule): absent keys leave the current
		// value; present keys replace it. Start from the current effective
		// config so the diff shows only real changes.
		proj := *current.Eff
		if base.BaseURL != "" {
			proj.BaseURL = base.BaseURL
		}
		if base.DB != "" {
			proj.DBURL = base.DB
		}
		if base.Storage != "" {
			proj.StorageURL = base.Storage
		}
		if base.StorageCold != "" {
			proj.StorageColdURL = base.StorageCold
		}
		if base.Auth.Mode != "" {
			proj.AuthMode = base.Auth.Mode
		}
		if base.Auth.AnonymousRead != nil {
			proj.AnonymousRead = *base.Auth.AnonymousRead
		}
		if base.Limits.MaxBodyMB != nil {
			proj.Limits.MaxBodyBytes = int64(*base.Limits.MaxBodyMB) << 20
		}
		if base.Limits.MaxFileMB != nil {
			proj.Limits.MaxFileBytes = int64(*base.Limits.MaxFileMB) << 20
		}
		diff = DiffSummary(current, &Snapshot{Eff: &proj})
		// Dir-layer blind spot: the import REPLACES testorama.yaml, so a key
		// currently sourced from the dir and absent from the import file
		// silently regresses to its default/env value on the next reload —
		// the projection above (which keeps the current value) would hide
		// it as "no change". Report the drop explicitly instead.
		diff = append(diff, dirDroppedByImport(base, current)...)
	}
	if dirPath == "" {
		return diff, fmt.Errorf("config: import needs TESTORAMA_CONFIG_DIR (no config dir configured)")
	}
	// 0700, not 0755: the dir carries secrets in sibling files (spec 09
	// file-permission note — doctor flags anything looser than 0600/0700).
	if err := os.MkdirAll(dirPath, 0o700); err != nil {
		return diff, err
	}
	// Write with 0600: the dir may hold tokens in other files (spec 09).
	if err := os.WriteFile(filepath.Join(dirPath, "testorama.yaml"), raw, 0o600); err != nil {
		return diff, err
	}
	return diff, nil
}

// dirDroppedByImport lists overlay keys whose value currently comes from
// the config dir but which the import file does not carry: once the file
// lands as testorama.yaml those keys regress to their default/env values.
// Each entry names the key, its current value and the regression so the
// import diff reports it instead of a silent "no change".
func dirDroppedByImport(base *BaseFile, current *Snapshot) []string {
	inImport := map[string]bool{
		"base_url":                   base.BaseURL != "",
		"db":                         base.DB != "",
		"storage":                    base.Storage != "",
		"storage_cold":               base.StorageCold != "",
		"auth.mode":                  base.Auth.Mode != "",
		"limits.max_body_mb":         base.Limits.MaxBodyMB != nil,
		"limits.max_file_mb":         base.Limits.MaxFileMB != nil,
		"limits.max_multipart_parts": base.Limits.MaxParts != nil,
		"limits.zip_bomb_factor":     base.Limits.ZipBombFactor != nil,
		// auth.anonymous_read is undetectable as "absent" (bool zero
		// value) — but the merge always applies it, so DiffSummary already
		// surfaces any flip.
	}
	var dropped []string
	for _, key := range sortedOverlayKeys(inImport) {
		if current.Sources[key] == "dir" && !inImport[key] {
			dropped = append(dropped, fmt.Sprintf(
				"%s: %s → (dropped: dir-only value not carried by the import file; reload falls back to the default/env value)",
				key, overlayValue(key, current.Eff)))
		}
	}
	return dropped
}

func sortedOverlayKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func overlayValue(key string, eff *Config) string {
	if eff == nil {
		return ""
	}
	switch key {
	case "base_url":
		return eff.BaseURL
	case "db":
		return RedactURL(eff.DBURL)
	case "storage":
		return RedactURL(eff.StorageURL)
	case "storage_cold":
		return RedactURL(eff.StorageColdURL)
	case "auth.mode":
		return eff.AuthMode
	case "limits.max_body_mb":
		return fmt.Sprint(eff.Limits.MaxBodyBytes >> 20)
	case "limits.max_file_mb":
		return fmt.Sprint(eff.Limits.MaxFileBytes >> 20)
	case "limits.max_multipart_parts":
		return fmt.Sprint(eff.Limits.MaxMultipartParts)
	case "limits.zip_bomb_factor":
		return fmt.Sprint(eff.Limits.ZipBombFactor)
	}
	return ""
}

// --- config-file formats (add-config-file) -------------------------------------
//
// export --format toml|json|env renders the EFFECTIVE config in the
// testorama.toml schema (file.go), as shell-export lines, or as JSON.
// Secrets NEVER appear in any format — TOML carries commented env
// placeholders, env format comments the variables, JSON omits the
// fields. Credentialed db/storage URLs export REDACTED (same policy as
// ExportYAML); re-provision credentials from the secret store.

// ExportTOML renders the effective config as a testorama.toml. The
// output is a valid, bootable file: export > file > `testorama
// --config … serve` reproduces this configuration (minus secrets,
// which live in env).
func ExportTOML(c *Config) []byte {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	// Taplo/editor schema association FIRST — the directive is a TOML
	// comment, so parsing is unaffected; Taplo reads it before anything
	// else. Pins the MAJOR float: the export speaks config format v1, so
	// it validates against the latest v1 schema forever (design.md
	// serving: versioned filenames are the ranges).
	line("#:schema " + SchemaDirectiveURL())
	line("# testorama configuration (exported %s)", time.Now().UTC().Format(time.RFC3339))
	line("# Secrets are never exported; set them via env instead:")
	line("#   TESTORAMA_ADMIN_TOKEN=…   (admin bearer token)")
	line("#   TESTORAMA_KEY_PEPPER=…    (api-key hashing pepper)")
	line("#   TESTORAMA_METRICS_TOKEN=… (prometheus scrape token)")
	line("# Credentialed URLs export as REDACTED — the TESTORAMA_DB /")
	line("# TESTORAMA_STORAGE / TESTORAMA_BASE_URL values above may carry it;")
	line("# re-provide the real DSN/URL from your secret store before booting")
	line("# on this file (a REDACTED value connects with wrong credentials).")
	line("")
	line("[server]")
	line("addr = %s", tomlQuote(c.Addr))
	line("base_url = %s", tomlQuote(RedactURL(c.BaseURL)))
	line("api_version = %s", tomlQuote(c.APIVersion))
	line("roles = %s", tomlQuote(c.Roles))
	line("config_dir = %s", tomlQuote(c.ConfigDir))
	line("sse_poll_interval = %s", tomlQuote(c.SSEPollInterval.String()))
	line("event_window = %d", c.EventWindow)
	line("rate_read_per_min = %d", c.RateReadPerMin)
	line("public_attachments = %t", c.PublicAttachments)
	line("user_content_domain = %s", tomlQuote(c.UserContentDomain))
	line("migrate_on_boot = %t", c.MigrateOnBoot)
	line("trusted_proxies = %s", tomlArray(c.TrustedProxies))
	// TLS section only when configured: an always-on empty section would
	// trip the not-empty-boot-value contract (cert_file = "" fails boot).
	if c.TLSCertFile != "" && c.TLSKeyFile != "" {
		line("")
		line("[server.tls]")
		line("cert_file = %s", tomlQuote(c.TLSCertFile))
		line("key_file = %s", tomlQuote(c.TLSKeyFile))
		line("redirect_http = %t", c.TLSRedirectHTTP)
	}
	line("")
	line("[db]")
	line("url = %s", tomlQuote(RedactURL(c.DBURL)))
	line("")
	line("[storage]")
	line("url = %s", tomlQuote(RedactURL(c.StorageURL)))
	if c.StorageColdURL != "" {
		line("cold_url = %s", tomlQuote(RedactURL(c.StorageColdURL)))
	}
	line("disk_cap = %s", strconv.FormatFloat(c.DiskCapRatio, 'f', -1, 64))
	line("max_inflight = %d", c.StorageMaxInflight)
	line("inflight_wait = %s", tomlQuote(c.StorageInflightWait.String()))
	line("slow_p95_ms = %d", c.StorageSlowP95MS)
	line("")
	line("[ingest]")
	line("auto_create_projects = %t", c.AutoCreateProjects)
	line("heartbeat_timeout = %s", tomlQuote(c.HeartbeatTimeout.String()))
	line("rate_per_min = %d", c.RateIngestPerMin)
	line("batch_timeout = %s", tomlQuote(c.IngestBatchTimeout.String()))
	line("")
	line("[auth]")
	line("mode = %s", tomlQuote(c.AuthMode))
	line("anonymous_read = %t", c.AnonymousRead)
	line("insecure_bind = %t", c.InsecureBind)
	// OIDC (add-mcp-oidc): values when ON; a commented block when OFF —
	// `oidc_issuer_url = ""` would fail the not-empty-boot-value
	// contract, so the off state exports as a comment, like secrets.
	if c.OIDCConfigured() {
		line("oidc_issuer_url = %s", tomlQuote(c.OIDCIssuerURL))
		line("oidc_client_id = %s", tomlQuote(c.OIDCClientID))
		line("oidc_scopes = %s", tomlArray(c.OIDCScopes))
		line("oidc_allow_missing_email_verified = %t", c.OIDCAllowMissingEmailVerified)
		// Just-in-time provisioning (add-oidc-jit-provisioning, the export
		// law per surface): the two flags and the default role with their
		// defaults under a configured pair; the claim, the map and the
		// required value only when set (never an empty boot value).
		line("oidc_auto_create_users = %t", c.OIDCAutoCreateUsers)
		line("oidc_default_role = %s", tomlQuote(c.OIDCDefaultRole))
		line("oidc_takeover_existing = %t", c.OIDCTakeoverExisting)
		if c.OIDCRolesClaim != "" {
			line("oidc_roles_claim = %s", tomlQuote(c.OIDCRolesClaim))
		}
		if c.OIDCOrgRoleMap != "" {
			line("oidc_org_role_map = %s", tomlQuote(c.OIDCOrgRoleMap))
		}
		if c.OIDCRequireClaim != "" {
			line("oidc_require_claim = %s", tomlQuote(c.OIDCRequireClaim))
		}
	} else {
		line("# OIDC single sign-on is OFF. To turn it on:")
		line("# oidc_issuer_url = \"https://sso.example.com\"  # env TESTORAMA_OIDC_ISSUER_URL")
		line("# oidc_client_id = \"testorama\"  # env TESTORAMA_OIDC_CLIENT_ID")
		line("# oidc_scopes = [\"openid\", \"profile\", \"email\"]  # env TESTORAMA_OIDC_SCOPES (comma-separated)")
		line("# oidc_allow_missing_email_verified = false  # env TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED (only for issuers omitting the claim)")
		line("# oidc_auto_create_users = false  # env TESTORAMA_OIDC_AUTO_CREATE_USERS (create the account at a subject's first sign-in)")
		line("# oidc_default_role = \"viewer\"  # env TESTORAMA_OIDC_DEFAULT_ROLE")
		line("# oidc_roles_claim = \"groups\"  # env TESTORAMA_OIDC_ROLES_CLAIM (the userinfo claim holding roles or groups)")
		line("# oidc_org_role_map = \"platform-admin=owner,team-*-dev=developer\"  # env TESTORAMA_OIDC_ORG_ROLE_MAP (first match wins; setting it turns the role sync on)")
		line("# oidc_require_claim = \"testorama-users\"  # env TESTORAMA_OIDC_REQUIRE_CLAIM (only subjects holding this value may sign in)")
		line("# oidc_takeover_existing = false  # env TESTORAMA_OIDC_TAKEOVER_EXISTING (apply the role map to accounts that predate it)")
	}
	// OIDC resource server (add-mcp-remote slice 2): same on/off export
	// law — empty boot values export as comments, never as empty
	// strings (the not-empty-boot-value contract).
	if c.MCPOIDCConfigured() {
		line("mcp_oidc_issuer_url = %s", tomlQuote(c.MCPOIDCIssuerURL))
		line("mcp_oidc_audience = %s", tomlQuote(c.MCPOIDCAudience))
		if c.MCPOIDCClientID != "" {
			// Optional knob: an empty value would fail the file's
			// not-empty-boot-value contract on re-load, so the
			// JWT-only setup exports the line as a comment.
			line("mcp_oidc_client_id = %s", tomlQuote(c.MCPOIDCClientID))
		} else {
			line("# mcp_oidc_client_id = \"testorama-mcp\"  # env TESTORAMA_MCP_OIDC_CLIENT_ID (optional: opaque-token introspection fallback)")
		}
	} else {
		line("# The OIDC resource-server lane (bearer access tokens on /mcp) is OFF. To turn it on:")
		line("# mcp_oidc_issuer_url = \"https://sso.example.com\"  # env TESTORAMA_MCP_OIDC_ISSUER_URL")
		line("# mcp_oidc_audience = \"testorama\"  # env TESTORAMA_MCP_OIDC_AUDIENCE (the audience this server answers to at the issuer)")
		line("# mcp_oidc_client_id = \"testorama-mcp\"  # env TESTORAMA_MCP_OIDC_CLIENT_ID (optional: opaque-token introspection fallback)")
	}
	line("")
	line("[observability]")
	line("otel_endpoint = %s", tomlQuote(c.OTelEndpoint))
	line("metrics_max_series = %d", c.MetricsMaxSeries)
	line("")
	line("[jobs]")
	line("sweep_interval = %s", tomlQuote(c.SweepInterval.String()))
	line("export_cap_rows = %d", c.ExportCapRows)
	line("export_job_ttl = %s", tomlQuote(c.ExportJobTTL.String()))
	line("max_export_jobs = %d", c.MaxExportJobs)
	line("")
	line("[limits]")
	line("max_body_mb = %d", c.Limits.MaxBodyBytes>>20)
	line("max_file_mb = %d", c.Limits.MaxFileBytes>>20)
	line("max_multipart_parts = %d", c.Limits.MaxMultipartParts)
	line("zip_bomb_factor = %d", c.Limits.ZipBombFactor)
	return []byte(b.String())
}

// ExportJSON renders the effective config in the testorama.toml schema
// as JSON (tooling/machine consumption). Secrets are omitted entirely.
func ExportJSON(c *Config) []byte {
	doc := map[string]any{
		"exported": time.Now().UTC().Format(time.RFC3339),
		"note":     "secrets are never exported — set TESTORAMA_ADMIN_TOKEN / TESTORAMA_KEY_PEPPER / TESTORAMA_METRICS_TOKEN via env",
		"server": map[string]any{
			"addr": c.Addr, "base_url": RedactURL(c.BaseURL), "api_version": c.APIVersion,
			"roles": c.Roles, "config_dir": c.ConfigDir,
			"sse_poll_interval": c.SSEPollInterval.String(),
			"event_window":      c.EventWindow, "rate_read_per_min": c.RateReadPerMin,
			"public_attachments": c.PublicAttachments,
			"migrate_on_boot":    c.MigrateOnBoot,
			"trusted_proxies":    c.TrustedProxies,
			"tls":                tlsJSON(c),
		},
		"db": map[string]any{"url": RedactURL(c.DBURL)},
		"storage": map[string]any{
			"url":           RedactURL(c.StorageURL),
			"disk_cap":      c.DiskCapRatio,
			"max_inflight":  c.StorageMaxInflight,
			"inflight_wait": c.StorageInflightWait.String(),
			"slow_p95_ms":   c.StorageSlowP95MS,
		},
		"ingest": map[string]any{
			"auto_create_projects": c.AutoCreateProjects,
			"heartbeat_timeout":    c.HeartbeatTimeout.String(),
			"rate_per_min":         c.RateIngestPerMin,
			"batch_timeout":        c.IngestBatchTimeout.String(),
		},
		"auth": map[string]any{"mode": c.AuthMode, "anonymous_read": c.AnonymousRead, "insecure_bind": c.InsecureBind,
			"oidc": oidcJSON(c), "mcp_oidc": mcpOIDCJSON(c)},
		"observability": map[string]any{
			"otel_endpoint": c.OTelEndpoint, "metrics_max_series": c.MetricsMaxSeries,
		},
		"jobs": map[string]any{
			"sweep_interval": c.SweepInterval.String(), "export_cap_rows": c.ExportCapRows,
			"export_job_ttl": c.ExportJobTTL.String(), "max_export_jobs": c.MaxExportJobs,
		},
		"limits": map[string]any{
			"max_body_mb": c.Limits.MaxBodyBytes >> 20, "max_file_mb": c.Limits.MaxFileBytes >> 20,
			"max_multipart_parts": c.Limits.MaxMultipartParts, "zip_bomb_factor": c.Limits.ZipBombFactor,
		},
	}
	if c.StorageColdURL != "" {
		if st, ok := doc["storage"].(map[string]any); ok {
			st["cold_url"] = RedactURL(c.StorageColdURL)
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return []byte("{}\n")
	}
	return append(out, '\n')
}

// ExportEnv renders the effective config as shell-export lines — the
// CI/systemd env-spray replacement. Secrets render as comments.
func ExportEnv(c *Config) []byte {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# testorama environment (exported %s) — source me: . ./testorama.env", time.Now().UTC().Format(time.RFC3339))
	line("# Secrets are never exported — set these directly:")
	line("#   export TESTORAMA_ADMIN_TOKEN=…")
	line("#   export TESTORAMA_KEY_PEPPER=…")
	line("#   export TESTORAMA_METRICS_TOKEN=…")
	line("# Values exported as REDACTED (credentialed URLs — TESTORAMA_DB,")
	line("# TESTORAMA_STORAGE, TESTORAMA_BASE_URL) are commented out below so")
	line("# sourcing cannot poison the env; re-provide them from your secret store.")
	line("")
	kv := [][2]string{
		{"TESTORAMA_ADDR", c.Addr},
		{"TESTORAMA_BASE_URL", RedactURL(c.BaseURL)},
		{"TESTORAMA_API_VERSION", c.APIVersion},
		{"TESTORAMA_ROLES", c.Roles},
		{"TESTORAMA_CONFIG_DIR", c.ConfigDir},
		{"TESTORAMA_DB", RedactURL(c.DBURL)},
		{"TESTORAMA_STORAGE", RedactURL(c.StorageURL)},
		{"TESTORAMA_DISK_CAP", strconv.FormatFloat(c.DiskCapRatio, 'f', -1, 64)},
		{"TESTORAMA_STORAGE_MAX_INFLIGHT", strconv.Itoa(c.StorageMaxInflight)},
		{"TESTORAMA_STORAGE_INFLIGHT_WAIT", c.StorageInflightWait.String()},
		{"TESTORAMA_STORAGE_SLOW_P95_MS", strconv.Itoa(c.StorageSlowP95MS)},
		{"TESTORAMA_AUTH", c.AuthMode},
		{"TESTORAMA_OIDC_ISSUER_URL", c.OIDCIssuerURL},
		{"TESTORAMA_OIDC_CLIENT_ID", c.OIDCClientID},
		{"TESTORAMA_OIDC_SCOPES", strings.Join(c.OIDCScopes, ",")},
		{"TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED", strconv.FormatBool(c.OIDCAllowMissingEmailVerified)},
		{"TESTORAMA_OIDC_AUTO_CREATE_USERS", strconv.FormatBool(c.OIDCAutoCreateUsers)},
		{"TESTORAMA_OIDC_ROLES_CLAIM", c.OIDCRolesClaim},
		{"TESTORAMA_OIDC_ORG_ROLE_MAP", c.OIDCOrgRoleMap},
		{"TESTORAMA_OIDC_DEFAULT_ROLE", c.OIDCDefaultRole},
		{"TESTORAMA_OIDC_REQUIRE_CLAIM", c.OIDCRequireClaim},
		{"TESTORAMA_OIDC_TAKEOVER_EXISTING", strconv.FormatBool(c.OIDCTakeoverExisting)},
		{"TESTORAMA_AUTO_CREATE_PROJECTS", strconv.FormatBool(c.AutoCreateProjects)},
		{"TESTORAMA_HEARTBEAT_TIMEOUT", c.HeartbeatTimeout.String()},
		{"TESTORAMA_INGEST_BATCH_TIMEOUT", c.IngestBatchTimeout.String()},
		{"TESTORAMA_SWEEP_INTERVAL", c.SweepInterval.String()},
		{"TESTORAMA_SSE_POLL", c.SSEPollInterval.String()},
		{"TESTORAMA_EVENT_WINDOW", strconv.Itoa(c.EventWindow)},
		{"TESTORAMA_RATE_INGEST", strconv.Itoa(c.RateIngestPerMin)},
		{"TESTORAMA_RATE_READ", strconv.Itoa(c.RateReadPerMin)},
		{"TESTORAMA_MIGRATE_ON_BOOT", strconv.FormatBool(c.MigrateOnBoot)},
		{"TESTORAMA_TRUSTED_PROXIES", strings.Join(c.TrustedProxies, ",")},
		{"TESTORAMA_TLS_CERT_FILE", c.TLSCertFile},
		{"TESTORAMA_TLS_KEY_FILE", c.TLSKeyFile},
		{"TESTORAMA_TLS_REDIRECT_HTTP", strconv.FormatBool(c.TLSRedirectHTTP)},
		{"TESTORAMA_OTEL", c.OTelEndpoint},
		{"TESTORAMA_METRICS_MAX_SERIES", strconv.Itoa(c.MetricsMaxSeries)},
		{"TESTORAMA_EXPORT_CAP", strconv.Itoa(c.ExportCapRows)},
		{"TESTORAMA_EXPORT_TTL", c.ExportJobTTL.String()},
		{"TESTORAMA_MAX_EXPORT_JOBS", strconv.Itoa(c.MaxExportJobs)},
		{"TESTORAMA_MAX_BODY", strconv.Itoa(int(c.Limits.MaxBodyBytes >> 20))},
		{"TESTORAMA_MAX_FILE", strconv.Itoa(int(c.Limits.MaxFileBytes >> 20))},
		{"TESTORAMA_MAX_PARTS", strconv.Itoa(int(c.Limits.MaxMultipartParts))},
		{"TESTORAMA_ZIP_FACTOR", strconv.Itoa(int(c.Limits.ZipBombFactor))},
		{"TESTORAMA_PACK_CEILING_KB", strconv.Itoa(c.Limits.PackCeilingKB)},
	}
	if c.StorageColdURL != "" {
		kv = append(kv, [2]string{"TESTORAMA_STORAGE_COLD", RedactURL(c.StorageColdURL)})
	}
	for _, e := range kv {
		if strings.Contains(e[1], redacted) {
			// A live REDACTED export would poison the env (sourcing it
			// replaces the real DSN with a broken one) — comment it out.
			line("# export %s=%s  # REDACTED at export — re-provide the real value", e[0], shellQuote(e[1]))
			continue
		}
		line("export %s=%s", e[0], shellQuote(e[1]))
	}
	return []byte(b.String())
}

// tomlArray renders a TOML string array ("trusted_proxies = [\"10.0.0.0/8\"]");
// nil/empty renders an empty array, which round-trips as "not set".
func tomlArray(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = tomlQuote(s)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// tlsJSON renders the tls sub-object for ExportJSON (null when off).
func tlsJSON(c *Config) any {
	if c.TLSCertFile == "" || c.TLSKeyFile == "" {
		return nil
	}
	return map[string]any{"cert_file": c.TLSCertFile, "key_file": c.TLSKeyFile,
		"redirect_http": c.TLSRedirectHTTP}
}

// oidcJSON renders the OIDC login sub-object for ExportJSON (null when
// off). The client id and issuer are PUBLIC values (a PKCE public client
// has no secret), so they export — unlike admin_token/key_pepper.
func oidcJSON(c *Config) any {
	if !c.OIDCConfigured() {
		return nil
	}
	m := map[string]any{"issuer_url": c.OIDCIssuerURL, "client_id": c.OIDCClientID,
		"scopes": c.OIDCScopes, "allow_missing_email_verified": c.OIDCAllowMissingEmailVerified,
		// The export law per surface (add-oidc-jit-provisioning, D4): the
		// two flags and the default role always under a configured pair;
		// the three optional keys only when set.
		"auto_create_users": c.OIDCAutoCreateUsers, "default_role": c.OIDCDefaultRole,
		"takeover_existing": c.OIDCTakeoverExisting}
	if c.OIDCRolesClaim != "" {
		m["roles_claim"] = c.OIDCRolesClaim
	}
	if c.OIDCOrgRoleMap != "" {
		m["org_role_map"] = c.OIDCOrgRoleMap
	}
	if c.OIDCRequireClaim != "" {
		m["require_claim"] = c.OIDCRequireClaim
	}
	return m
}

// mcpOIDCJSON renders the OIDC resource-server sub-object for
// ExportJSON (null when off). All three values are public (a public
// client has no secret), so they export like the login-plane OIDC.
func mcpOIDCJSON(c *Config) any {
	if !c.MCPOIDCConfigured() {
		return nil
	}
	return map[string]any{"issuer_url": c.MCPOIDCIssuerURL, "audience": c.MCPOIDCAudience,
		"client_id": c.MCPOIDCClientID}
}

// tomlQuote renders a TOML basic string. Like strconv.Quote but every
// control byte escapes as \uXXXX (TOML has no \x escapes).
func tomlQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// shellQuote single-quotes a value POSIX-style ('…' with '\” escapes)
// so $, backticks and quotes never expand.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
