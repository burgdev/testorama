package plugin

// tokenstore.go — the DB-backed registration-token store (openspec:
// add-plugin-system, slice 2b). The slice-2a TokenRegistry (token.go) is
// the storage-free primitive; this file maps the same semantics onto the
// plugin_tokens table (migration 00012) so registrations survive server
// restarts and multiple processes agree on one source of truth.
//
// Semantics carried over verbatim (D-S2a.3):
//
//   - ONE LIVE TOKEN PER ID: plugin_id is the primary key; Mint over an
//     existing id ROTATES in place (the previous digest is overwritten,
//     so the old token stops verifying immediately).
//   - PEPPERED DIGESTS AT REST: sha256(pepper||token), hex. Raw tokens
//     are returned by Mint exactly once and never persisted, listed or
//     logged. Verification is a constant-shape digest lookup — no
//     plaintext comparisons anywhere.
//   - SCOPE GRAMMAR: the narrow plugin grammar validated at MINT (the
//     cheap gate) — `resource:action`, `read:*`, `*`; god-scope wildcard
//     combinations never store.
//
// Hand SQL + Rebind (the tracker-store precedent; sqlc stays the
// auth/config pilot): `?` placeholders rebound per dialect, portable
// across SQLite and Postgres.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// TokenRecord is the admin view of one registration — everything EXCEPT
// the token itself (the digest never leaves this package's SQL).
type TokenRecord struct {
	ID         string
	Scopes     []string
	IssuedAt   time.Time
	IssuedBy   string
	LastUsedAt time.Time // zero = never verified
}

// TokenStore is the persistent registration store. Safe for concurrent
// use (the sql pools are); construct with NewTokenStore after the
// deployment pepper is resolved — changing the pepper invalidates every
// minted token (by design: the pepper is deployment identity).
type TokenStore struct {
	d      *db.DB
	pepper []byte
}

// NewTokenStore binds the store. pepper prefixes the token digest; a nil
// pepper is allowed for tests but production always passes one (the
// server resolves it env → settings → generated-and-stored, see
// routes_plugin.go).
func NewTokenStore(d *db.DB, pepper []byte) *TokenStore {
	return &TokenStore{d: d, pepper: pepper}
}

// Mint registers (or re-registers) a plugin and returns its NEW token
// exactly once. Re-registering ROTATES: the previous token stops
// verifying immediately, at most one live token per id. rotated reports
// whether an earlier token existed (the audit row distinguishes
// register from rotate). The id must be manifest-shaped; every scope
// must follow the narrow plugin grammar.
func (s *TokenStore) Mint(ctx context.Context, id string, scopes []string, issuedBy string) (token string, rec TokenRecord, rotated bool, err error) {
	if err := validateRegistration(id, scopes); err != nil {
		return "", TokenRecord{}, false, err
	}
	tok, err := NewPluginToken()
	if err != nil {
		return "", TokenRecord{}, false, err
	}
	raw, err := json.Marshal(scopes)
	if err != nil {
		return "", TokenRecord{}, false, fmt.Errorf("plugin: token store: scopes: %w", err)
	}
	now := time.Now().UTC()
	var one int
	if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT 1 FROM plugin_tokens WHERE plugin_id = ?`), id).Scan(&one); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return "", TokenRecord{}, false, fmt.Errorf("plugin: token store: rotation probe: %w", err)
		}
	} else {
		rotated = true
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(`
		INSERT INTO plugin_tokens (plugin_id, token_digest, scopes, issued_at, issued_by, last_used_at)
		VALUES (?, ?, ?, ?, ?, 0)
		ON CONFLICT (plugin_id) DO UPDATE SET
		    token_digest = excluded.token_digest,
		    scopes       = excluded.scopes,
		    issued_at    = excluded.issued_at,
		    issued_by    = excluded.issued_by,
		    last_used_at = 0`), id, digestWith(s.pepper, tok), string(raw), now.UnixMilli(), issuedBy); err != nil {
		return "", TokenRecord{}, false, fmt.Errorf("plugin: token store: mint %s: %w", id, err)
	}
	return tok, TokenRecord{ID: id, Scopes: append([]string(nil), scopes...), IssuedAt: now, IssuedBy: issuedBy}, rotated, nil
}

// Verify resolves a token to its bound identity and stamps last_used_at
// (best-effort: a failed stamp never fails verification). Rejected
// shapes, unknown, rotated-away and revoked tokens all fail with
// ErrInvalidToken — wrapped detail names nothing about other identities.
func (s *TokenStore) Verify(ctx context.Context, token string) (PluginIdentity, error) {
	if !ValidPluginTokenFormat(token) {
		return PluginIdentity{}, fmt.Errorf("%w: not a plugin token", ErrInvalidToken)
	}
	digest := digestWith(s.pepper, token)
	rec, ok, err := s.GetByDigest(ctx, digest)
	if err != nil {
		return PluginIdentity{}, err
	}
	if !ok {
		return PluginIdentity{}, fmt.Errorf("%w: unknown, rotated or revoked", ErrInvalidToken)
	}
	// The last_used stamp is keyed by DIGEST, not plugin_id: rotation
	// swaps the row's digest in place, so an id-keyed stamp could land on
	// the successor token when a rotate interleaves this lookup and write
	// (cosmetic, but then a never-verified token reports a last use). The
	// digest is UNIQUE (migration 00012) — the stamp only ever marks the
	// row whose token was actually verified. Recorded decision (review
	// finding 3): stamp by digest.
	_, _ = s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE plugin_tokens SET last_used_at = ? WHERE token_digest = ?`), time.Now().UTC().UnixMilli(), digest)
	return PluginIdentity{ID: rec.ID, Scopes: rec.Scopes, IssuedAt: rec.IssuedAt}, nil
}

// GetByDigest resolves one row by its at-rest digest (the verification
// lookup; ok=false when no live token matches).
func (s *TokenStore) GetByDigest(ctx context.Context, digest string) (TokenRecord, bool, error) {
	row := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT plugin_id, scopes, issued_at, issued_by, last_used_at FROM plugin_tokens WHERE token_digest = ?`), digest)
	rec, err := scanToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return TokenRecord{}, false, nil
	}
	if err != nil {
		return TokenRecord{}, false, fmt.Errorf("plugin: token store: verify: %w", err)
	}
	return rec, true, nil
}

// Revoke drops a plugin's live token (Verify of it fails from now on).
// Reports whether a token existed.
func (s *TokenStore) Revoke(ctx context.Context, id string) (bool, error) {
	res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM plugin_tokens WHERE plugin_id = ?`), id)
	if err != nil {
		return false, fmt.Errorf("plugin: token store: revoke %s: %w", id, err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// Get returns one registration (ok=false when the id holds no token).
func (s *TokenStore) Get(ctx context.Context, id string) (TokenRecord, bool, error) {
	row := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT plugin_id, scopes, issued_at, issued_by, last_used_at FROM plugin_tokens WHERE plugin_id = ?`), id)
	rec, err := scanToken(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return TokenRecord{}, false, nil
	}
	if err != nil {
		return TokenRecord{}, false, fmt.Errorf("plugin: token store: get %s: %w", id, err)
	}
	return rec, true, nil
}

// List returns every registration, id-sorted (admin view; no digests).
func (s *TokenStore) List(ctx context.Context) ([]TokenRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT plugin_id, scopes, issued_at, issued_by, last_used_at FROM plugin_tokens ORDER BY plugin_id`))
	if err != nil {
		return nil, fmt.Errorf("plugin: token store: list: %w", err)
	}
	defer rows.Close()
	var out []TokenRecord
	for rows.Next() {
		rec, err := scanToken(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("plugin: token store: list row: %w", err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func scanToken(scan func(...any) error) (TokenRecord, error) {
	var (
		rec       TokenRecord
		scopesRaw string
		issuedMS  int64
		usedMS    int64
	)
	if err := scan(&rec.ID, &scopesRaw, &issuedMS, &rec.IssuedBy, &usedMS); err != nil {
		return TokenRecord{}, err
	}
	if err := json.Unmarshal([]byte(scopesRaw), &rec.Scopes); err != nil {
		rec.Scopes = nil
	}
	rec.IssuedAt = time.UnixMilli(issuedMS).UTC()
	if usedMS > 0 {
		rec.LastUsedAt = time.UnixMilli(usedMS).UTC()
	}
	return rec, nil
}
