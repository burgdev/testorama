package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
)

// Login sessions (add-user-management slice 2): long-lived bearer tokens
// in the API-key model — a tor_-shaped 256-bit secret minted once, the
// row stores sha256(pepper||token) exactly like api_keys, revocation is
// a row delete with immediate effect. No cookies, no CSRF surface: the
// token travels in the Authorization header only, so cross-site requests
// cannot carry it.

// DefaultSessionTTL is the session lifetime (30 days — "long-lived" per
// the approved spec; logout and password changes revoke early).
const DefaultSessionTTL = 30 * 24 * time.Hour

// sessionLastUsedThrottle bounds last_used_at writes (like keys).
const sessionLastUsedThrottle = 5 * time.Minute

// SessionRecord is the session row (never the token — that exists only
// at mint time).
type SessionRecord struct {
	ID         string `json:"id"`
	OrgID      string `json:"org_id"`
	UserID     string `json:"user_id"`
	Name       string `json:"name,omitempty"` // device/label hint ("ci-laptop")
	CreatedAt  int64  `json:"created_at"`
	ExpiresAt  int64  `json:"expires_at"`
	LastUsedAt *int64 `json:"last_used_at,omitempty"`
}

// SessionStore owns the sessions table.
type SessionStore struct {
	d      *db.DB
	users  *UserStore
	pepper []byte
	ttl    time.Duration
	log    *slog.Logger
	// lastUsed throttles last_used_at writes (session id -> last
	// persisted time). luMu guards it: Authenticate runs on request
	// goroutines. The map is trimmed when sessions die (revoke/reap) and
	// hard-bounded — sessions that expire without a final request would
	// otherwise accumulate forever.
	luMu     sync.Mutex
	lastUsed map[string]time.Time
}

// lastUsedBound caps the throttle map (the key store's negative-cache
// precedent: past the bound the whole map resets — the worst effect is
// one extra throttled write per live session).
const lastUsedBound = 4096

// NewSessionStore binds the store; pepper matches the key pepper
// (TESTORAMA_KEY_PEPPER / auth.key_pepper — one deployment secret for
// every hashed token lane).
func NewSessionStore(d *db.DB, pepper []byte, users *UserStore, ttl time.Duration) *SessionStore {
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	return &SessionStore{d: d, users: users, pepper: pepper, ttl: ttl,
		log: slog.Default(), lastUsed: map[string]time.Time{}}
}

// Mint creates a session for userID and returns the bearer token exactly
// once (never stored or logged in plaintext). The session row carries the
// user's org (org_id NOT NULL — the middleware resolves the org from the
// session's principal, but the row stays honest on its own).
func (s *SessionStore) Mint(ctx context.Context, userID, name string) (string, *SessionRecord, error) {
	token, err := NewToken()
	if err != nil {
		return "", nil, err
	}
	u, err := s.users.GetUser(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	now := Now()
	rec := &SessionRecord{ID: ids.New(), UserID: userID, OrgID: u.OrgID,
		Name: strings.TrimSpace(name), CreatedAt: now.UnixMilli(),
		ExpiresAt: now.Add(s.ttl).UnixMilli()}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO sessions (id, org_id, user_id, csrf, created_at, expires_at, token_hash, name, last_used_at)
		 VALUES (?, ?, ?, '', ?, ?, ?, ?, ?)`),
		rec.ID, rec.OrgID, rec.UserID, rec.CreatedAt, rec.ExpiresAt,
		HashToken(s.pepper, token), rec.Name, nil); err != nil {
		return "", nil, fmt.Errorf("auth: mint session: %w", err)
	}
	return token, rec, nil
}

// timingEqualize is the seam behind CheckPasswordTimingDummy (tests
// swap it to count equalizer runs — every refused login shape that does
// not run a real bcrypt comparison must run exactly one dummy).
var timingEqualize = CheckPasswordTimingDummy

// Login verifies login + password and mints a session. A wrong password,
// unknown login, disabled user, unset password — and, orgs slice 2, a
// login belonging to a DIFFERENT org than the (optional) org hint — all
// answer the same (nil, nil): the caller renders one honest 401, no
// oracle which part failed, and every non-bcrypt path runs the timing
// dummy so the wrong-org shape costs exactly what a wrong password
// costs. Brute force is bounded by the login route's per-IP and per-org
// limiters. orgHint "" accepts any org (the single-surface default);
// a non-empty hint pins the login surface to that org WITHOUT ever
// revealing whether the account exists elsewhere.
func (s *SessionStore) Login(ctx context.Context, orgHint, login, password, sessionName string) (string, *UserRecord, *SessionRecord, error) {
	u, err := s.users.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Equalize timing with the password check so an unknown
			// login does not answer faster than a wrong password (dummy
			// hash derived at runtime, never a credential).
			timingEqualize(password)
			return "", nil, nil, nil
		}
		return "", nil, nil, err
	}
	if orgHint != "" && u.OrgID != orgHint {
		// Wrong-org login: byte-identical failure to a no-such-user —
		// one bcrypt-shaped cost, no oracle that the account exists
		// in another org (design: login without enumeration).
		timingEqualize(password)
		return "", nil, nil, nil
	}
	if u.Disabled {
		// Same honest cost as a wrong password — a disabled account must
		// not answer faster than a bad credential.
		timingEqualize(password)
		return "", nil, nil, nil
	}
	// MEMBERSHIP DOOR (add-rbac-model task 3.2): a user whose home-org
	// membership row is missing or DISABLED fails byte-identically to a
	// no-such-user login — same timing-equalized path, no oracle that
	// the account exists (suspended membership == suspended account for
	// org purposes; the instance flag never logs in around it).
	if s.users != nil {
		if _, active := s.users.Membership(ctx, u.ID, u.OrgID); !active {
			timingEqualize(password)
			return "", nil, nil, nil
		}
	}
	hash, err := s.users.PasswordHash(ctx, u.ID)
	if err != nil {
		return "", nil, nil, err
	}
	if hash == "" {
		// No password ever set (service account, proxy-auth principal):
		// refuse, but at password-check cost.
		timingEqualize(password)
		return "", nil, nil, nil
	}
	if !CheckPassword(hash, password) {
		return "", nil, nil, nil
	}
	token, rec, err := s.Mint(ctx, u.ID, sessionName)
	if err != nil {
		return "", nil, nil, err
	}
	return token, u, rec, nil
}

// Authenticate resolves a bearer token to a request principal (session
// row → user → effective access). nil means not a live session — the
// middleware falls through to the key lane / 401.
func (s *SessionStore) Authenticate(ctx context.Context, token string) *Principal {
	if !ValidTokenFormat(token) {
		return nil
	}
	var sessionID, userID string
	var expires int64
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT s.id, s.user_id, s.expires_at FROM sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = ?`), HashToken(s.pepper, token)).
		Scan(&sessionID, &userID, &expires)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session lookup", "err", err.Error())
		}
		return nil
	}
	if Now().UnixMilli() >= expires {
		s.reap(context.Background(), sessionID) // expired: drop the row
		return nil
	}
	p, err := s.users.PrincipalFor(ctx, userID)
	if err != nil {
		s.log.Error("auth: session principal", "err", err.Error())
		return nil
	}
	if p == nil { // deleted or disabled user
		return nil
	}
	s.touchLastUsed(sessionID)
	return p
}

// reap deletes one session row (expired / revoked).
func (s *SessionStore) reap(ctx context.Context, id string) {
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM sessions WHERE id = ?`), id); err != nil {
		s.log.Warn("auth: session reap failed", "id", id, "err", err.Error())
		return
	}
	s.forgetLastUsed(id)
}

// touchLastUsed persists last_used_at at most once per throttle window
// (best effort, off the request path — mirrors the key store).
func (s *SessionStore) touchLastUsed(id string) {
	now := Now()
	s.luMu.Lock()
	if t, ok := s.lastUsed[id]; ok && now.Sub(t) < sessionLastUsedThrottle {
		s.luMu.Unlock()
		return
	}
	if len(s.lastUsed) >= lastUsedBound {
		s.lastUsed = map[string]time.Time{}
	}
	s.lastUsed[id] = now
	s.luMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ms := now.UnixMilli()
		if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
			`UPDATE sessions SET last_used_at = ? WHERE id = ?`), ms, id); err != nil {
			s.log.Warn("auth: session last_used update failed", "id", id, "err", err.Error())
		}
	}()
}

// forgetLastUsed drops throttle entries for dead sessions (revoke,
// revoke-all, expiry reaping) so the map cannot outlive its sessions.
func (s *SessionStore) forgetLastUsed(ids ...string) {
	s.luMu.Lock()
	for _, id := range ids {
		delete(s.lastUsed, id)
	}
	s.luMu.Unlock()
}

// SessionIDByToken resolves the presenting token's session id ("" when
// not a live session) — logout and password-change need the CURRENT
// session to keep it while revoking the others.
func (s *SessionStore) SessionIDByToken(token string) string {
	if !ValidTokenFormat(token) {
		return ""
	}
	var id string
	err := s.d.Read.QueryRowContext(context.Background(), s.d.Rebind(
		`SELECT id FROM sessions WHERE token_hash = ?`), HashToken(s.pepper, token)).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

// List returns a user's sessions (self surface; newest first).
func (s *SessionStore) List(ctx context.Context, userID string) ([]SessionRecord, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT id, user_id, name, created_at, expires_at, last_used_at
		 FROM sessions WHERE user_id = ? ORDER BY created_at DESC`), userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []SessionRecord{}
	for rows.Next() {
		var r SessionRecord
		var last sql.NullInt64
		if err := rows.Scan(&r.ID, &r.UserID, &r.Name, &r.CreatedAt, &r.ExpiresAt, &last); err != nil {
			return nil, err
		}
		if last.Valid {
			v := last.Int64
			r.LastUsedAt = &v
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Revoke removes one session, bound to its owner (self-service can only
// drop own rows). Returns false when no such session for that user.
func (s *SessionStore) Revoke(ctx context.Context, userID, sessionID string) (bool, error) {
	res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM sessions WHERE id = ? AND user_id = ?`), sessionID, userID)
	if err != nil {
		return false, fmt.Errorf("auth: revoke session: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		s.forgetLastUsed(sessionID)
	}
	return n > 0, nil
}

// RevokeAllForUser drops every session of a user except keep ("" drops
// all) — password change keeps the current session, admin reset and
// disable drop everything. Reports how many went.
func (s *SessionStore) RevokeAllForUser(ctx context.Context, userID, keep string) (int64, error) {
	// Collect the doomed ids first: the throttle map is keyed by session
	// id, so the trim needs the list before the rows vanish.
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT id FROM sessions WHERE user_id = ?`), userID)
	if err != nil {
		return 0, fmt.Errorf("auth: revoke sessions: %w", err)
	}
	var doomed []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, fmt.Errorf("auth: revoke sessions: %w", err)
		}
		if id != keep {
			doomed = append(doomed, id)
		}
	}
	rows.Close()
	q := `DELETE FROM sessions WHERE user_id = ?`
	args := []any{userID}
	if keep != "" {
		q += ` AND id != ?`
		args = append(args, keep)
	}
	res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(q), args...)
	if err != nil {
		return 0, fmt.Errorf("auth: revoke sessions: %w", err)
	}
	s.forgetLastUsed(doomed...)
	n, _ := res.RowsAffected()
	return n, nil
}
