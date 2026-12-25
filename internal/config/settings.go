package config

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

// Settings service (spec 09): editable runtime key/value settings in the
// DB, with the PoC rules kept — locked env vars always win, secret-typed
// values are write-only (never rendered back, never exported).
//
// Rows named "config.<path>" are DB runtime overrides of config-dir values
// (precedence defaults < dir < env < DB) and are consumed by the Manager.
//
// Admin token digest lives here too: "auth.admin_token" holds the sha256
// hex of the bootstrap token (secret-typed).

// SettingView is the wire shape; secrets never carry their value.
type SettingView struct {
	Name      string `json:"name"`
	Secret    bool   `json:"secret"`
	HasValue  bool   `json:"has_value"`
	Value     string `json:"value,omitempty"` // only for non-secrets
	UpdatedAt int64  `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

// ErrLockedEnv rejects writes to settings whose locked env var is set
// (env always wins — spec 09 precedence; the API maps this to 409).
var ErrLockedEnv = errors.New("setting is locked by an environment variable")

// lockedEnv maps setting names to their locked env vars (coarse switches,
// spec 09 env mapping).
var lockedEnv = map[string]string{
	"auth.mode":        "TESTORAMA_AUTH",
	"auth.admin_token": "TESTORAMA_ADMIN_TOKEN",
	"db.url":           "TESTORAMA_DB",
	"storage.url":      "TESTORAMA_STORAGE",
	"storage.cold_url": "TESTORAMA_STORAGE_COLD",
	"base.url":         "TESTORAMA_BASE_URL",
}

// secretShape forces the secret flag for secret-shaped names even when the
// caller forgot it (defense in depth for the never-render rule).
func secretShape(name string) bool {
	n := strings.ToLower(name)
	for _, marker := range []string{"token", "secret", "password", "pepper", "credential"} {
		if strings.Contains(n, marker) {
			return true
		}
	}
	return false
}

// AuditFunc records a settings change (wired to the audit writer by the
// server; nil = no auditing — tests).
type AuditFunc func(actor, action, target, ip string, before, after any)

// Settings is the runtime settings service.
type Settings struct {
	r, w  *dbqueries.Queries
	audit AuditFunc
}

// NewSettings binds the service; audit may be nil.
func NewSettings(d *db.DB, audit AuditFunc) *Settings {
	return &Settings{
		r:     dbqueries.NewRebind(d.Read, d.Rebind),
		w:     dbqueries.NewRebind(d.Write, d.Rebind),
		audit: audit,
	}
}

// validSettingName admits the operator-authored setting keys. The colon
// is the house SEPARATOR for scoped rows (triage.detector.breaker:<org>:<row>
// is the breaker's manual-reset row — the S5 docs lane found the admin API
// refusing the very name the breaker documents). The scoped rows keep
// their dotted prefix; the colon never leads and never repeats.
func validSettingName(name string) error {
	if name == "" || len(name) > 128 {
		return fmt.Errorf("invalid setting name %q", name)
	}
	for i, c := range name {
		if c != '.' && c != '-' && c != '_' && c != ':' && (c < 'a' || c > 'z') &&
			(c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return fmt.Errorf("invalid setting name %q (want [a-zA-Z0-9._:-])", name)
		}
		if c == ':' && (i == 0 || i == len(name)-1) {
			return fmt.Errorf("invalid setting name %q (a colon never leads or trails)", name)
		}
	}
	if strings.Contains(name, "::") {
		return fmt.Errorf("invalid setting name %q (no empty scope segments)", name)
	}
	return nil
}

// List returns every setting; secrets render without their value.
func (s *Settings) List(ctx context.Context) ([]SettingView, error) {
	rows, err := s.r.ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SettingView, 0, len(rows))
	for _, row := range rows {
		out = append(out, view(row.Name, row.Value, row.Secret != 0, row.UpdatedAt, row.UpdatedBy))
	}
	return out, nil
}

// Get returns one setting.
func (s *Settings) Get(ctx context.Context, name string) (SettingView, bool, error) {
	row, err := s.r.GetSetting(ctx, name)
	if errors.Is(err, errNoRow) {
		return SettingView{}, false, nil
	}
	if err != nil {
		return SettingView{}, false, err
	}
	return view(row.Name, row.Value, row.Secret != 0, row.UpdatedAt, row.UpdatedBy), true, nil
}

// Set upserts a setting. Locked env (when set) wins with ErrLockedEnv;
// secret names/flags force write-only storage. Audited.
func (s *Settings) Set(ctx context.Context, name, value string, secret bool, actor, ip string) (SettingView, error) {
	if err := validSettingName(name); err != nil {
		return SettingView{}, err
	}
	if env, locked := lockedEnv[name]; locked && strings.TrimSpace(os.Getenv(env)) != "" {
		return SettingView{}, fmt.Errorf("%w: %s is set", ErrLockedEnv, env)
	}
	if secretShape(name) {
		secret = true
	}
	before, _, _ := s.Get(ctx, name)
	now := time.Now().UTC().UnixMilli()
	if err := s.w.UpsertSetting(ctx, name, value, b2i(secret), now, actor); err != nil {
		return SettingView{}, err
	}
	if s.audit != nil {
		var after any
		if !secret {
			after = value
		} else {
			after = "<secret>"
		}
		s.audit(actor, "settings.set", name, ip, settingAuditBefore(before), after)
	}
	return view(name, value, secret, now, actor), nil
}

// Delete removes a setting; returns false when absent. Audited.
func (s *Settings) Delete(ctx context.Context, name string, actor, ip string) (bool, error) {
	before, ok, err := s.Get(ctx, name)
	if err != nil || !ok {
		return ok, err
	}
	n, err := s.w.DeleteSetting(ctx, name)
	if err != nil {
		return false, err
	}
	if s.audit != nil {
		s.audit(actor, "settings.delete", name, ip, settingAuditBefore(before), nil)
	}
	return n > 0, nil
}

// SetAdminToken rotates the admin token from its PLAINTEXT. Locked env
// (when set) wins with ErrLockedEnv; the stored row is the sha256-hex
// DIGEST — never the raw token (plaintext at rest, and BootstrapAdmin's
// hex.DecodeString would fail after restart → admin lockout). Audited as
// a secret (value never rendered). Mirrors bootstrap's digest path.
func (s *Settings) SetAdminToken(ctx context.Context, token, actor, ip string) (SettingView, error) {
	if env, locked := lockedEnv["auth.admin_token"]; locked && strings.TrimSpace(os.Getenv(env)) != "" {
		return SettingView{}, fmt.Errorf("%w: %s is set", ErrLockedEnv, env)
	}
	before, _, _ := s.Get(ctx, "auth.admin_token")
	now := time.Now().UTC().UnixMilli()
	if err := s.w.UpsertSetting(ctx, "auth.admin_token", sha256Hex(token), 1, now, actor); err != nil {
		return SettingView{}, err
	}
	if s.audit != nil {
		s.audit(actor, "settings.set", "auth.admin_token", ip, settingAuditBefore(before), "<secret>")
	}
	// The view carries the DIGEST as its (hidden) value so has_value is
	// true — the secret flag keeps it from ever rendering.
	return view("auth.admin_token", sha256Hex(token), true, now, actor), nil
}

// sha256Hex is the admin-token digest (sha256, no pepper — matches
// auth.HashToken(nil, …) / BootstrapAdmin's hex.DecodeString round-trip).
func sha256Hex(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// AdminTokenDigest implements auth.AdminTokenStore.
func (s *Settings) AdminTokenDigest(ctx context.Context) (string, bool, error) {
	row, err := s.r.GetSetting(ctx, "auth.admin_token")
	if errors.Is(err, errNoRow) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return row.Value, true, nil
}

// SetAdminTokenDigest implements auth.AdminTokenStore.
func (s *Settings) SetAdminTokenDigest(ctx context.Context, digestHex string) error {
	now := time.Now().UTC().UnixMilli()
	return s.w.UpsertSetting(ctx, "auth.admin_token", digestHex, 1, now, "system")
}

// ListConfigOverrides returns the DB runtime overrides ("config.*" rows).
func (s *Settings) ListConfigOverrides(ctx context.Context) (map[string]string, error) {
	rows, err := s.r.ListConfigOverrides(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, row := range rows {
		out[strings.TrimPrefix(row.Name, "config.")] = row.Value
	}
	return out, nil
}

func view(name, value string, secret bool, updated int64, by string) SettingView {
	v := SettingView{Name: name, Secret: secret, HasValue: value != "",
		UpdatedAt: updated, UpdatedBy: by}
	if !secret {
		v.Value = value
	}
	return v
}

// settingAuditBefore renders the pre-change state without leaking secrets.
func settingAuditBefore(before SettingView) any {
	if !before.HasValue && before.Name == "" {
		return nil
	}
	if before.Secret {
		return map[string]any{"name": before.Name, "secret": true}
	}
	return map[string]any{"name": before.Name, "value": before.Value}
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// errNoRow is database/sql's sentinel, aliased so callers compare without
// importing database/sql themselves.
var errNoRow = sql.ErrNoRows
