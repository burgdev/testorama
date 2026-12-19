package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// KeyRecord is the API-key row as the domain sees it (never the plaintext
// token — that exists only at creation time).
type KeyRecord struct {
	ID            string   `json:"id"`
	OrgID         string   `json:"org_id"` // the key's ONE org (B6: a PAT never works across orgs)
	Name          string   `json:"name"`
	Prefix        string   `json:"prefix"`
	Projects      []string `json:"projects"` // empty = all projects (admin-issued)
	Scopes        []string `json:"scopes"`
	PinnedVersion string   `json:"pinned_api_version,omitempty"`
	ExpiresAt     *int64   `json:"expires_at,omitempty"` // unix ms
	Revoked       bool     `json:"revoked"`
	CreatedBy     string   `json:"created_by"`
	CreatedAt     int64    `json:"created_at"`
	LastUsedAt    *int64   `json:"last_used_at,omitempty"`
	Version       int64    `json:"key_version"`
}

// NewKey is the creation request. Scopes, Role and Projects are mutually
// combinable: explicit Scopes win, else Role expands, else the spec-08
// default (results:write read:*). Org is REQUIRED (the tenancy law: the
// org is stamped from the resolved context, never the schema default —
// the middleware's project-org gate enforces it at use).
type NewKey struct {
	Name          string
	Org           string
	Projects      []string
	Scopes        []string
	Role          string
	PinnedVersion string
	ExpiresAt     *time.Time
	CreatedBy     string
}

// KeyStore owns the api_keys table: CRUD (admin surface), cached
// authenticate-by-hash for the request path, revocation with immediate
// effect (in-process cache eviction + key-version bump for other nodes),
// and throttled best-effort last_used writes.
type KeyStore struct {
	w, r   *dbqueries.Queries
	d      *db.DB
	pepper []byte
	log    *slog.Logger

	cacheTTL time.Duration
	cache    sync.Map // hash -> cacheEntry
	lastUsed sync.Map // key id -> time.Time of last persisted last_used

	// revMu is the soft-revocation barrier (see Authenticate): it
	// serializes (revocation write + cache drop) against (miss-path
	// lookup + cache store) so a revoked key can never hold a live
	// cache entry past its drop.
	revMu sync.Mutex
	// neg is the bounded negative cache: hashes proven unknown, so junk
	// tokens stop costing DB reads for a short window.
	neg     sync.Map // hash -> time.Time proven-unknown
	negTTL  time.Duration
	negSize atomic.Int32
}

type cacheEntry struct {
	rec *KeyRecord
	at  time.Time
}

const (
	defaultCacheTTL    = 30 * time.Second
	lastUsedThrottle   = 5 * time.Minute
	displayPrefixChars = 6 // tor_ + first chars of the secret
	// negativeCacheTTL bounds how long a proven-unknown token is rejected
	// without a DB read (short: a rotated-in token must not wait long —
	// irrelevant in practice, tokens are minted 256-bit secrets).
	negativeCacheTTL = 5 * time.Second
	// negativeCacheMax bounds the table against distinct-junk floods
	// (valid-shaped but random tokens); the bound is soft and enforced by
	// a full reset (see negStore).
	negativeCacheMax = 4096
)

// NewKeyStore binds the store; pepper may be empty (dev-only; the server
// logs a loud warning when it had to generate an ephemeral one).
func NewKeyStore(d *db.DB, pepper []byte) *KeyStore {
	return &KeyStore{
		w:        dbqueries.NewRebind(d.Write, d.Rebind),
		r:        dbqueries.NewRebind(d.Read, d.Rebind),
		d:        d,
		pepper:   pepper,
		log:      slog.Default(),
		cacheTTL: defaultCacheTTL,
		negTTL:   negativeCacheTTL,
	}
}

// Create mints a key: generates the token (returned ONCE — never stored or
// logged in plaintext), persists the peppered hash, returns the record.
// The record IS the row's, `prefix` included: the display hint — the
// token's first displayPrefixChars characters, never more of the token —
// is computed ONCE and given to the record and to the row (one value; the
// two never read each other), so a mint answers the record the read and
// the list answer (fix-key-create-returns-its-prefix).
// validatePin (optional) gates PinnedVersion (the server passes the
// apiversion registry check: supported or removed, never never-existing).
func (s *KeyStore) Create(ctx context.Context, nk NewKey, validatePin func(string) error) (string, *KeyRecord, error) {
	if model.IDKind(nk.Org) != model.PrefixOrg {
		return "", nil, fmt.Errorf("auth: create key: org must be an org_ id (got %q)", nk.Org)
	}
	scopes := nk.Scopes
	if len(scopes) == 0 && nk.Role != "" {
		rs, ok := RoleScopes(nk.Role)
		if !ok {
			return "", nil, fmt.Errorf("auth: unknown role %q (viewer|triager|editor|admin)", nk.Role)
		}
		scopes = rs
	}
	if len(scopes) == 0 {
		scopes = DefaultKeyScopes
	}
	set, err := ParseScopeSet(scopes)
	if err != nil {
		return "", nil, fmt.Errorf("auth: %w", err)
	}
	if v := strings.TrimSpace(nk.PinnedVersion); v != "" && validatePin != nil {
		if err := validatePin(v); err != nil {
			return "", nil, fmt.Errorf("auth: pinned_api_version: %w", err)
		}
	}
	token, err := NewToken()
	if err != nil {
		return "", nil, err
	}
	projects := dedupe(nk.Projects)
	pj, _ := json.Marshal(projects)
	var expires *int64
	if nk.ExpiresAt != nil {
		ms := nk.ExpiresAt.UnixMilli()
		expires = &ms
	}
	now := Now().UnixMilli()
	// The display hint, computed once: the SAME slice goes to the record
	// returned here and to the row written below — one value, never one
	// reading the other (a line's removal must be able to empty the one
	// and not the other, or the mint's equality with the read goes blind).
	prefix := token[:displayPrefixChars]
	rec := &KeyRecord{
		ID:            ids.New(),
		OrgID:         nk.Org,
		Name:          strings.TrimSpace(nk.Name),
		Prefix:        prefix,
		Projects:      projects,
		Scopes:        ScopeSet(set).Strings(),
		PinnedVersion: strings.TrimSpace(nk.PinnedVersion),
		ExpiresAt:     expires,
		CreatedBy:     nk.CreatedBy,
		CreatedAt:     now,
		Version:       1,
	}
	sj, _ := json.Marshal(rec.Scopes)
	if err := s.w.CreateAPIKey(ctx, dbqueries.CreateAPIKeyParams{
		ID: rec.ID, OrgID: rec.OrgID, Name: rec.Name, KeyHash: HashToken(s.pepper, token),
		Prefix: prefix, Projects: string(pj),
		Scopes:           string(sj),
		PinnedApiVersion: rec.PinnedVersion, ExpiresAt: expires,
		CreatedBy: rec.CreatedBy, CreatedAt: now,
	}); err != nil {
		return "", nil, fmt.Errorf("auth: create key: %w", err)
	}
	return token, rec, nil
}

// Grants reports whether the key's scope set covers required (parsed
// on demand — records are cached).
func (k *KeyRecord) Grants(required Scope) bool {
	set, err := ParseScopeSet(k.Scopes)
	if err != nil {
		return false
	}
	return set.Grants(required)
}

// List returns the org's keys (admin surface; no hashes involved).
// "" org = every org (the operator scope).
func (s *KeyStore) List(ctx context.Context, org string) ([]*KeyRecord, error) {
	rows, err := s.r.ListAPIKeys(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*KeyRecord, 0, len(rows))
	for i := range rows {
		if org != "" && rows[i].OrgID != org {
			continue
		}
		out = append(out, record(&rows[i]))
	}
	return out, nil
}

// Get returns one key by id. org (when non-empty) scopes the read — a
// foreign-org key is the same not-found as an unknown one.
func (s *KeyStore) Get(ctx context.Context, org, id string) (*KeyRecord, error) {
	row, err := s.r.GetAPIKey(ctx, id)
	if err != nil {
		return nil, err
	}
	if org != "" && row.OrgID != org {
		return nil, sql.ErrNoRows
	}
	return record(&row), nil
}

// Revoke disables a key with immediate effect: the row flips (version bump
// invalidates other nodes' caches on their next refresh) and every in-process
// cache entry for the id is dropped. Returns false when already revoked or
// unknown (idempotent admin UX: still false→404). ORG PREDICATE
// (add-audit-fixes-4 finding 4): org (when non-empty) scopes the revoke
// like Get — a foreign-org key is the same not-found as an unknown one,
// so one tenant's keys:write can never revoke another tenant's
// credential (cross-tenant denial-of-service). "" is the instance
// plane (the operator token; the creator-scoped internal lanes whose
// own predicate is the scope).
func (s *KeyStore) Revoke(ctx context.Context, org, id string) (bool, error) {
	if org != "" {
		if _, err := s.Get(ctx, org, id); err != nil {
			return false, nil // foreign org: the same not-found as unknown
		}
	}
	now := Now().UnixMilli()
	// revMu (see Authenticate): the row flip and the cache drop are one
	// atomic step against miss-path stores, closing the window where a
	// lookup completed pre-revoke gets cached post-dropCache.
	s.revMu.Lock()
	defer s.revMu.Unlock()
	n, err := s.w.RevokeAPIKey(ctx, &now, id)
	if err != nil {
		return false, err
	}
	s.dropCache(id)
	return n > 0, nil
}

// RevokeByCreator flips every LIVE key minted by actor (created_by =
// "user:<id>" — the PAT lane) with immediate effect, going through the
// ordinary Revoke path per key (row flip + version bump + in-process
// cache drop). Disable and delete of a user call it: the account's
// machine credentials must die with it — api_keys has no FK to users,
// so nothing else would retire them. Returns the revoked key ids (the
// caller writes one audit row per key naming the cause).
func (s *KeyStore) RevokeByCreator(ctx context.Context, actor string) ([]string, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT id FROM api_keys WHERE created_by = ? AND revoked = 0 ORDER BY id`), actor)
	if err != nil {
		return nil, fmt.Errorf("auth: revoke-by-creator lookup: %w", err)
	}
	defer func() { _ = rows.Close() }()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("auth: revoke-by-creator scan: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("auth: revoke-by-creator rows: %w", err)
	}
	for _, id := range ids {
		// "" org: the creator predicate IS the scope (an account's
		// machine credentials die with it, wherever they were minted).
		if _, err := s.Revoke(ctx, "", id); err != nil {
			return ids, fmt.Errorf("auth: revoke-by-creator %s: %w", id, err)
		}
	}
	return ids, nil
}

// dropCache evicts cache entries belonging to the key id (scan: the cache
// is keyed by hash but sized like the key table — admin-managed, small).
func (s *KeyStore) dropCache(id string) {
	s.cache.Range(func(k, v any) bool {
		if e, ok := v.(cacheEntry); ok && e.rec != nil && e.rec.ID == id {
			s.cache.Delete(k)
		}
		return true
	})
}

// Authenticate resolves a bearer token to a usable key record, or nil
// (unknown, revoked, expired, malformed). Cache-first with a short TTL so
// the request path stays off the DB; revocations are immediate in-process.
// Best-effort last_used is refreshed at most once per few minutes.
//
// The stdlib's *Context sibling pair (fix-lint-context R-LC-6): a request
// path calls AuthenticateContext with its own context; this is the
// wrapper on a bare context for a caller that has none.
func (s *KeyStore) Authenticate(token string) *KeyRecord {
	return s.AuthenticateContext(context.Background(), token)
}

// AuthenticateContext is Authenticate on the caller's context: the lookup
// runs under it, and the throttled touch outlives it (R-LC-2, the detach).
func (s *KeyStore) AuthenticateContext(ctx context.Context, token string) *KeyRecord {
	if !ValidTokenFormat(token) {
		return nil
	}
	hash := HashToken(s.pepper, token)
	now := Now()
	// Negative cache (pre-auth amplification): a valid-shaped token proven
	// unknown within the last negTTL is rejected without touching the DB —
	// unknown tokens would otherwise cost a full lookup on EVERY request
	// (twice, in fact: the versioning middleware's key-pin resolve plus
	// authn). Safe: tokens are minted 256-bit secrets, so a proven-unknown
	// hash cannot later belong to a real key.
	if v, ok := s.neg.Load(hash); ok {
		if at, ok := v.(time.Time); ok && now.Sub(at) < s.negTTL {
			return nil
		}
	}
	if v, ok := s.cache.Load(hash); ok {
		if e, ok := v.(cacheEntry); ok && now.Sub(e.at) < s.cacheTTL {
			rec := usable(e.rec, now)
			if rec != nil {
				s.touchLastUsed(ctx, rec, now)
			}
			return rec
		}
	}
	// revMu is the check-drop-check barrier against soft revocation
	// (dropCache alone is not enough): a miss-path DB lookup can complete
	// just before Revoke's row flip, and its cache.Store land just after
	// Revoke's dropCache — leaving a live entry for a revoked key for up
	// to cacheTTL. Holding revMu across (lookup + store) here and across
	// (row flip + dropCache) in Revoke makes that interleaving
	// impossible: either this store lands before the drop (evicted) or
	// the lookup already sees the flipped row. Revocations are rare admin
	// ops and misses run once per TTL per key, so the serialization cost
	// is negligible.
	s.revMu.Lock()
	row, err := s.r.LookupAPIKeyByHash(ctx, hash)
	if err != nil {
		s.revMu.Unlock()
		if errors.Is(err, sql.ErrNoRows) {
			s.negStore(hash, now) // proven unknown — cheap reject next time
			return nil
		}
		// DB errors are NOT negatively cached (availability ≠ absence).
		s.log.Error("auth: key lookup", "err", err.Error())
		return nil
	}
	rec := record(&row)
	s.cache.Store(hash, cacheEntry{rec: rec, at: now})
	s.revMu.Unlock()
	rec = usable(rec, now)
	if rec != nil {
		s.touchLastUsed(ctx, rec, now) // best-effort, off the revMu section
	}
	return rec
}

// negStore records a proven-unknown hash. Bounded: once past
// negativeCacheMax entries the whole table resets — crude but sufficient,
// a flood of distinct junk tokens only evicts other junk entries, and the
// soft bound may drift by a few entries under concurrency without any
// correctness impact.
func (s *KeyStore) negStore(hash string, at time.Time) {
	if s.negSize.Add(1) > negativeCacheMax {
		s.neg.Range(func(k, _ any) bool {
			s.neg.Delete(k)
			return true
		})
		s.negSize.Store(1)
	}
	s.neg.Store(hash, at)
}

// PinnedVersion returns the token's pinned API version ("" when the token
// is not a usable key) — the spec-10 resolution carrier the versioning
// middleware consults between header and project default.
func (s *KeyStore) PinnedVersion(token string) string {
	if rec := s.Authenticate(token); rec != nil {
		return rec.PinnedVersion
	}
	return ""
}

// usable applies the runtime validity rules (revocation, expiry).
func usable(rec *KeyRecord, now time.Time) *KeyRecord {
	if rec == nil || rec.Revoked {
		return nil
	}
	if rec.ExpiresAt != nil && now.UnixMilli() >= *rec.ExpiresAt {
		return nil
	}
	return rec
}

// touchLastUsed persists last_used_at at most once per throttle window,
// detached from the request path (best effort, spec 08). The touch
// outlives the request it was born on: its context is the request's with
// the cancellation dropped (fix-lint-context R-LC-2, the detach), so a
// client that hangs up does not lose the touch.
func (s *KeyStore) touchLastUsed(ctx context.Context, rec *KeyRecord, now time.Time) {
	if v, ok := s.lastUsed.Load(rec.ID); ok {
		if t, ok := v.(time.Time); ok && now.Sub(t) < lastUsedThrottle {
			return
		}
	}
	s.lastUsed.Store(rec.ID, now)
	go func() {
		// The detached context keeps the request's values as they are at
		// the touch (never a principal: the middleware authenticates before
		// one is attached) and survives its cancel (fix-lint-context R-LC-2).
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		ms := now.UnixMilli()
		if err := s.w.TouchAPIKeyLastUsed(ctx, &ms, rec.ID); err != nil {
			s.log.Warn("auth: last_used update failed", "key", rec.ID, "err", err.Error())
		}
	}()
}

func record(row *dbqueries.ApiKey) *KeyRecord {
	var projects []string
	_ = json.Unmarshal([]byte(row.Projects), &projects)
	var scopes []string
	_ = json.Unmarshal([]byte(row.Scopes), &scopes)
	return &KeyRecord{
		ID: row.ID, OrgID: row.OrgID, Name: row.Name, Prefix: row.Prefix,
		Projects: projects, Scopes: scopes,
		PinnedVersion: row.PinnedApiVersion, ExpiresAt: row.ExpiresAt,
		Revoked: row.Revoked != 0, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
		LastUsedAt: row.LastUsedAt, Version: row.Version,
	}
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
