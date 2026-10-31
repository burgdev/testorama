package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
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
	line("base_url: %s", c.BaseURL)
	line("db: %s", RedactURL(c.DBURL))
	line("storage: %s", RedactURL(c.StorageURL))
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
	cmp("auth.mode", old.Eff.AuthMode, new.Eff.AuthMode)
	cmp("auth.anonymous_read", fmt.Sprint(old.Eff.AnonymousRead), fmt.Sprint(new.Eff.AnonymousRead))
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
		if base.Auth.Mode != "" {
			proj.AuthMode = base.Auth.Mode
		}
		proj.AnonymousRead = base.Auth.AnonymousRead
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
