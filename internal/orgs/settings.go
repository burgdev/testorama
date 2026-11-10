// Org settings tier (openspec add-orgs-tenancy slice 3, task 3.2): the
// KV plane's ORG scope — "today's global tier BECOMES the org tier"
// (the settings spec's MODIFIED requirement). The instance `settings`
// table keeps instance-level config only (SMTP storage/license plane,
// boot config keeps listen addr / DB DSN / storage default / TLS).
//
// The enumerated per-org DB-backed keys (design Decisions → Settings
// tiers): OIDC (issuer/client), SMTP override, retention defaults,
// quota, storage backend. Storing the rows is THIS slice's law; their
// BEHAVIORAL consumers land in their own slices (storage per org =
// task 6, OIDC per org = task 7, plans/quota/rate-limits = task 8).
//
// Secrets law: a secret-class key (client secrets, SMTP passwords,
// credential-bearing URLs) is WRITE-ONLY — reads answer the marker,
// never the value (the instance settings table's secret posture).
package orgs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SettingEntry is one org-settings row as the admin surface renders it
// (secret values never cross the read path).
type SettingEntry struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Secret    bool   `json:"secret"`
	UpdatedAt int64  `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

// ErrSettingNotFound: DELETE on an absent key (honest 404).
var ErrSettingNotFound = errors.New("orgs: no such setting")

// settingMax bounds every value (KV hygiene; JSON-ish ui.* values ride
// well under this).
const settingMax = 4096

// settingKeyRe is the liberal key grammar: the org_settings KV is a
// seam other changes own keys on (org email, sharing.public, analytics
// toggles…), so unknown keys are legal when well-formed.
var settingKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// secretish reports whether a KEY is secret-class by shape (the class
// law: write-only, never rendered) — belt to the registry's braces.
// Suffix matching on dotted segments catches api_token, client_secret,
// smtp_password and every future spelling of the same idea.
func secretish(key string) bool {
	for _, part := range strings.Split(key, ".") {
		if strings.HasSuffix(part, "secret") || strings.HasSuffix(part, "password") ||
			strings.HasSuffix(part, "passwd") || strings.HasSuffix(part, "token") {
			return true
		}
	}
	return false
}

// uiThemeVocab / uiDensityVocab mirror the retired global tier's
// validators (internal/query themeVocab/densityVocab — the org tier
// replaced those rows verbatim; the accepted values must not drift).
// Org rows store PLAIN strings (the effective read marshals them), so
// the vocab check runs on the raw value.
var (
	uiThemeVocab   = map[string]bool{"system": true, "light": true, "dark": true}
	uiDensityVocab = map[string]bool{"comfortable": true, "compact": true}
)

// validateSetting enforces the typed laws of the enumerated per-org
// keys (design's DB-backed list). Unknown-but-well-formed keys pass —
// other changes own their schemas.
func validateSetting(key, value string) error {
	if !settingKeyRe.MatchString(key) {
		return fmt.Errorf("orgs: bad setting key %q (want [a-z0-9][a-z0-9._-]{0,63})", key)
	}
	if len(value) > settingMax {
		return fmt.Errorf("orgs: setting %s exceeds %d characters", key, settingMax)
	}
	switch key {
	case "ui.theme":
		if !uiThemeVocab[value] {
			return fmt.Errorf("orgs: ui.theme must be one of system|light|dark (got %q)", value)
		}
	case "ui.density":
		if !uiDensityVocab[value] {
			return fmt.Errorf("orgs: ui.density must be one of comfortable|compact (got %q)", value)
		}
	case "oidc.issuer":
		if value != "" && !(strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")) {
			return fmt.Errorf("orgs: oidc.issuer must be an http(s) URL")
		}
	case "smtp.port":
		if value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 65535 {
				return fmt.Errorf("orgs: smtp.port must be 1-65535")
			}
		}
	case "retention.default_days":
		if value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 || n > 3650 {
				return fmt.Errorf("orgs: retention.default_days must be 0-3650")
			}
		}
	case "smtp.host":
		if len(value) > 253 || strings.ContainsAny(value, " \t\r\n/") {
			return fmt.Errorf("orgs: smtp.host must be a hostname")
		}
	case "storage.url":
		// Credential-bearing by construction (s3://key:secret@…): the
		// SECRET-class marker comes from the registry; shape-wise any
		// non-empty scheme-bearing URL is accepted — the storage slice
		// (task 6) owns the live probe + the refuse-with-blobs law.
		if value != "" && !strings.Contains(value, "://") {
			return fmt.Errorf("orgs: storage.url must be a scheme-bearing URL (fs://…, s3://…)")
		}
	}
	return nil
}

// secretSettingKeys are the registry's secret-class entries (write-only
// reads). storage.url joins them: an S3 URL carries credentials in the
// authority.
var secretSettingKeys = map[string]bool{
	"oidc.client_secret": true,
	"smtp.password":      true,
	"storage.url":        true,
}

func settingIsSecret(key string) bool {
	return secretSettingKeys[key] || secretish(key)
}

// ListSettings reads the org's whole settings tier, secrets masked to
// the marker (the value never crosses the read path).
func (s *Store) ListSettings(ctx context.Context, org string) ([]SettingEntry, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT key, value, updated_at, updated_by FROM org_settings WHERE org_id = ? ORDER BY key`), org)
	if err != nil {
		return nil, fmt.Errorf("orgs: list settings: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []SettingEntry{}
	for rows.Next() {
		var e SettingEntry
		if err := rows.Scan(&e.Key, &e.Value, &e.UpdatedAt, &e.UpdatedBy); err != nil {
			return nil, err
		}
		if settingIsSecret(e.Key) && e.Value != "" {
			e.Value, e.Secret = "", true
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SetSetting upserts one org-settings row (validated; actor stamped) and
// answers the masked view — a secret write never echoes its value.
func (s *Store) SetSetting(ctx context.Context, org, key, value, actor string) (SettingEntry, error) {
	if err := validateSetting(key, value); err != nil {
		return SettingEntry{}, err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO org_settings (org_id, key, value, updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT (org_id, key) DO UPDATE SET
			value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, key, value, time.Now().UnixMilli(), actor); err != nil {
		return SettingEntry{}, fmt.Errorf("orgs: set setting: %w", err)
	}
	e := SettingEntry{Key: key, UpdatedAt: time.Now().UnixMilli(), UpdatedBy: actor}
	if settingIsSecret(key) && value != "" {
		e.Secret = true
	} else {
		e.Value = value
	}
	return e, nil
}

// SetSettings upserts a WHOLE batch atomically (the admin PUT seam):
// every key is validated BEFORE any write, and every row lands in ONE
// transaction — a later invalid key leaves NOTHING persisted, not even
// the earlier keys (a partial batch would strand a value — possibly a
// SECRET — while the response says 400). Returns the written keys,
// sorted (the audit row's payload; the audit itself is the handler's,
// recorded only after the commit).
func (s *Store) SetSettings(ctx context.Context, org string, values map[string]string, actor string) ([]string, error) {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := validateSetting(k, values[k]); err != nil {
			return nil, err
		}
	}
	if len(keys) == 0 {
		return keys, nil
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("orgs: set settings: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixMilli()
	for _, k := range keys {
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO org_settings (org_id, key, value, updated_at, updated_by)
				 VALUES (?, ?, ?, ?, ?)
				 ON CONFLICT (org_id, key) DO UPDATE SET
				value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			org, k, values[k], now, actor); err != nil {
			return nil, fmt.Errorf("orgs: set settings: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("orgs: set settings: %w", err)
	}
	return keys, nil
}

// DeleteSetting removes one key (404-shaped when absent).
func (s *Store) DeleteSetting(ctx context.Context, org, key string) error {
	res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM org_settings WHERE org_id = ? AND key = ?`), org, key)
	if err != nil {
		return fmt.Errorf("orgs: delete setting: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrSettingNotFound
	}
	return nil
}

// SettingValue reads one raw value (the CONSUMER seam for the later
// slices — OIDC per org, retention defaults, quota; never the admin
// read path, which goes through ListSettings' masking).
func (s *Store) SettingValue(ctx context.Context, org, key string) (string, bool, error) {
	var value string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT value FROM org_settings WHERE org_id = ? AND key = ?`), org, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("orgs: setting value: %w", err)
	}
	return value, true, nil
}
