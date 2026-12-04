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

// Delivery modes for a session row (add-security-gates 8.11): the
// cookie lane is the default (” — legacy rows included), 'bearer' marks
// a session minted for the opt-in cross-site bearer mode whose token
// lives in SPA memory only and therefore carries a short IDLE timeout
// (a stolen in-memory token must not outlive the user's absence).
const (
	SessionDeliveryCookie = ""
	SessionDeliveryBearer = "bearer"
)

// DefaultBearerIdleTimeout bounds a bearer-mode session's inactivity
// (task 8.11 "short idle timeout"): past it the session is dead and its
// row reaped, even with absolute TTL left. Cookie sessions keep the
// 30-day idle-free lifetime — the httpOnly cookie is the browser-lane
// credential, and the SPA's reload-keeps-working UX rides it.
const DefaultBearerIdleTimeout = 30 * time.Minute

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
	// bearerIdle is the idle timeout for SessionDeliveryBearer rows
	// (0 = DefaultBearerIdleTimeout).
	bearerIdle time.Duration
	log        *slog.Logger
	// passwordVerify is the login plane's VERIFIER SEAM (fix-b4-musts
	// B4-01): nil = real bcrypt (production); the adversarial tests
	// install a counting/in-flight probe via SetPasswordVerifier. It
	// rides INSIDE the bcrypt gate either way.
	passwordVerify func(storedHash, password string) bool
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
		bearerIdle: DefaultBearerIdleTimeout,
		log:        slog.Default(), lastUsed: map[string]time.Time{}}
}

// SetBearerIdleTimeout overrides the bearer-mode idle timeout (tests,
// future config seam). Non-positive resets to the default.
func (s *SessionStore) SetBearerIdleTimeout(d time.Duration) {
	if d <= 0 {
		d = DefaultBearerIdleTimeout
	}
	s.bearerIdle = d
}

// Mint creates a session for userID and returns the bearer token exactly
// once (never stored or logged in plaintext). The session row carries the
// user's org (org_id NOT NULL — the middleware resolves the org from the
// session's principal, but the row stays honest on its own). Delivery is
// the cookie default (see SessionDeliveryBearer for the cross-site lane).
func (s *SessionStore) Mint(ctx context.Context, userID, name string) (string, *SessionRecord, error) {
	return s.mint(ctx, userID, name, SessionDeliveryCookie)
}

// MintBearer mints a cross-site bearer-mode session (task 8.11): the
// token returns in the login BODY for the SPA to hold in memory only,
// and the row carries SessionDeliveryBearer so Authenticate enforces
// the short idle timeout.
func (s *SessionStore) MintBearer(ctx context.Context, userID, name string) (string, *SessionRecord, error) {
	return s.mint(ctx, userID, name, SessionDeliveryBearer)
}

func (s *SessionStore) mint(ctx context.Context, userID, name, delivery string) (string, *SessionRecord, error) {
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
		`INSERT INTO sessions (id, org_id, user_id, csrf, created_at, expires_at, token_hash, name, last_used_at, delivery)
		 VALUES (?, ?, ?, '', ?, ?, ?, ?, ?, ?)`),
		rec.ID, rec.OrgID, rec.UserID, rec.CreatedAt, rec.ExpiresAt,
		HashToken(s.pepper, token), rec.Name, nil, delivery); err != nil {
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
// costs. Brute force is bounded by the login route's pre-credential
// block check + every-attempt per-IP consumption (fix-b4-musts B4-01;
// the handler owns the buckets — this store owns the COST: every
// bcrypt-shaped operation below rides the process-wide bcrypt gate,
// and a full gate answers ErrBcryptBusy (503 + Retry-After at the
// handler) rather than queueing attacker work).
// orgHint "" accepts any org (the single-surface default);
// a non-empty hint pins the login surface to that org WITHOUT ever
// revealing whether the account exists elsewhere.
func (s *SessionStore) Login(ctx context.Context, orgHint, login, password, sessionName, delivery string) (string, *UserRecord, *SessionRecord, error) {
	u, err := s.users.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Equalize timing with the password check so an unknown
			// login does not answer faster than a wrong password (dummy
			// hash derived at runtime, never a credential).
			if err := s.burnCost(password); err != nil {
				return "", nil, nil, err
			}
			return "", nil, nil, nil
		}
		return "", nil, nil, err
	}
	if orgHint != "" && u.OrgID != orgHint {
		// Wrong-org login: byte-identical failure to a no-such-user —
		// one bcrypt-shaped cost, no oracle that the account exists
		// in another org (design: login without enumeration).
		if err := s.burnCost(password); err != nil {
			return "", nil, nil, err
		}
		return "", nil, nil, nil
	}
	if u.Disabled {
		// Same honest cost as a wrong password — a disabled account must
		// not answer faster than a bad credential.
		if err := s.burnCost(password); err != nil {
			return "", nil, nil, err
		}
		return "", nil, nil, nil
	}
	// MEMBERSHIP DOOR (add-rbac-model task 3.2): a user whose home-org
	// membership row is missing or DISABLED fails byte-identically to a
	// no-such-user login — same timing-equalized path, no oracle that
	// the account exists (suspended membership == suspended account for
	// org purposes; the instance flag never logs in around it).
	if s.users != nil {
		if _, active := s.users.Membership(ctx, u.ID, u.OrgID); !active {
			if err := s.burnCost(password); err != nil {
				return "", nil, nil, err
			}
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
		if err := s.burnCost(password); err != nil {
			return "", nil, nil, err
		}
		return "", nil, nil, nil
	}
	ok, verr := s.verifyGated(hash, password)
	if verr != nil {
		return "", nil, nil, verr
	}
	if !ok {
		return "", nil, nil, nil
	}
	token, rec, err := s.mint(ctx, u.ID, sessionName, delivery)
	if err != nil {
		return "", nil, nil, err
	}
	return token, u, rec, nil
}

// verifyGated runs one REAL password verification under the bcrypt
// gate. The injected verifier (tests: counting/width probes) rides
// INSIDE the gate so the concurrency bound the tests observe is the
// bound production bcrypt lives under.
func (s *SessionStore) verifyGated(hash, password string) (bool, error) {
	if err := acquireBcryptSlot(); err != nil {
		return false, err
	}
	defer releaseBcryptSlot()
	if s.passwordVerify != nil {
		return s.passwordVerify(hash, password), nil
	}
	return CheckPassword(hash, password), nil
}

// burnCost runs one timing-equalizing dummy bcrypt under the gate (the
// refused-login shapes that never reach a real comparison).
func (s *SessionStore) burnCost(password string) error {
	if err := acquireBcryptSlot(); err != nil {
		return err
	}
	defer releaseBcryptSlot()
	timingEqualize(password)
	return nil
}

// SetPasswordVerifier installs a test verifier for the login plane
// (fix-b4-musts B4-01's adversarial tests: a counting verifier proves
// blocked guesses never reach bcrypt; an in-flight counter proves the
// gate's width). The seam is package-internal state — production code
// never touches it, and the default (nil) is real bcrypt. Set BEFORE
// requests fly (the store is shared per server; racing setters are a
// test bug).
func (s *SessionStore) SetPasswordVerifier(fn func(storedHash, password string) bool) {
	s.passwordVerify = fn
}

// Authenticate resolves a bearer token to a request principal (session
// row → user → effective access). nil means not a live session — the
// middleware falls through to the key lane / 401. Bearer-mode rows
// (delivery 'bearer') additionally die on IDLE: a token that lives in
// SPA memory only must not outlive the user's absence — last activity
// is max(last_used_at, the in-memory throttle map's exact time, mint
// time), so the 5-minute persistence throttle never extends idle life
// by more than the persistence gap.
func (s *SessionStore) Authenticate(ctx context.Context, token string) *Principal {
	if !ValidTokenFormat(token) {
		return nil
	}
	var sessionID, userID string
	var expires, createdAt int64
	var delivery string
	var lastUsed sql.NullInt64
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT s.id, s.user_id, s.expires_at, s.created_at, s.delivery, s.last_used_at FROM sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = ?`), HashToken(s.pepper, token)).
		Scan(&sessionID, &userID, &expires, &createdAt, &delivery, &lastUsed)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session lookup", "err", err.Error())
		}
		return nil
	}
	// The two reaps are hygiene and complete whatever the client does
	// next: the request's values are kept, its cancellation dropped
	// (fix-lint-context R-LC-2, the detach).
	if Now().UnixMilli() >= expires {
		s.reap(context.WithoutCancel(ctx), sessionID) // expired: drop the row
		return nil
	}
	if delivery == SessionDeliveryBearer && s.bearerIdleExpired(sessionID, createdAt, lastUsed) {
		s.reap(context.WithoutCancel(ctx), sessionID) // idle: drop the row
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
	s.touchLastUsed(ctx, sessionID)
	return p
}

// bearerIdleExpired reports whether a bearer-mode session's idle
// window has lapsed. Last activity is the freshest of: the persisted
// last_used_at, the in-memory throttle map entry (exact, written at
// most every 5 minutes), and — when NO activity was ever recorded —
// the row's mint time (a never-used bearer token must idle out too;
// last_used_at stays NULL until the first touch).
func (s *SessionStore) bearerIdleExpired(sessionID string, createdAt int64, lastUsed sql.NullInt64) bool {
	idle := s.bearerIdle
	if idle <= 0 {
		idle = DefaultBearerIdleTimeout
	}
	anchor := createdAt
	if lastUsed.Valid && lastUsed.Int64 > anchor {
		anchor = lastUsed.Int64
	}
	s.luMu.Lock()
	if t, ok := s.lastUsed[sessionID]; ok && t.UnixMilli() > anchor {
		anchor = t.UnixMilli()
	}
	s.luMu.Unlock()
	return Now().UnixMilli()-anchor >= idle.Milliseconds()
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
// (best effort, off the request path; the key store's twin). The touch
// outlives the request it was born on: its context is the request's with
// the cancellation dropped (R-LC-2, the detach), so a client that hangs
// up does not lose the touch.
func (s *SessionStore) touchLastUsed(ctx context.Context, id string) {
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
		// The detached context keeps the request's values as they are at
		// the touch (never a principal: Authenticate runs before one is
		// attached) and survives its cancel (fix-lint-context R-LC-2).
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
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
// session to keep it while revoking the others. The lookup is a query on
// the caller's context (fix-lint-context task 6, R-LC-1): a request
// already cancelled answers "" like an unknown token.
func (s *SessionStore) SessionIDByToken(ctx context.Context, token string) string {
	if !ValidTokenFormat(token) {
		return ""
	}
	var id string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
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
	defer rows.Close()
	var doomed []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, fmt.Errorf("auth: revoke sessions: %w", err)
		}
		if id != keep {
			doomed = append(doomed, id)
		}
	}
	// The ids trim the last-used cache only: the DELETE below is the
	// revocation, and its callers (password change, admin reset, disable)
	// read no error from it, so a failed walk is logged and the revoke
	// proceeds rather than leaving the sessions alive.
	if err := rows.Err(); err != nil {
		s.log.Warn("auth: revoke sessions: listing the ids failed; the revoke proceeds", "err", err.Error())
	}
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
