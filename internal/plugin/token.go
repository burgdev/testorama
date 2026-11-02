package plugin

// token.go — the plugin registration/identity primitives (openspec:
// add-plugin-system, slice 2a). These are the in-package foundations the
// slice-2b registration API surfaces over HTTP: token mint/verify/rotate/
// revoke plus the identity binding. No routes here (no server deps —
// internal/plugin stays importable by anything).
//
// Model (mirrors the suite-wide token discipline of spec 08/09; the
// constants are re-declared rather than imported so the plugin core keeps
// pulling no data-plane dependencies):
//
//   - Tokens are `torp_<43 base62 chars>` ≈ 256 bits of entropy — the
//     same shape/entropy class as user API keys (tor_), under a distinct
//     prefix so a plugin token can never be confused with one at a
//     verification boundary.
//   - Only the sha256(pepper||token) digest is retained; the minted
//     token is shown exactly once. The pepper is the deployment secret
//     (env/config dir), never stored next to the registry.
//   - MINTING ROTATES: registering an id that already holds a token
//     invalidates the old one ("tokens rotated on re-register", change
//     proposal) — at most one live token per plugin id.
//   - Scopes follow the resource:action grammar (results:write, read:*,
//     *) validated at mint; the manifest's scopes list is the authority
//     a registration will bind.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// PluginTokenPrefix identifies plugin registration tokens on the wire
// (distinct from user keys' tor_ so the two namespaces never mix).
const PluginTokenPrefix = "torp_"

// pluginTokenLen mirrors the API-key entropy class: 43 base62 chars ≈
// 256.4 bits — 32 random bytes sampled without modulo bias.
const (
	pluginTokenAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	pluginTokenLen      = 43
)

// Sentinel errors for verification/registry operations.
var (
	// ErrInvalidToken: unknown/revoked/rotated-away token, or wrong shape.
	ErrInvalidToken = errors.New("plugin token rejected")
	// ErrUnknownPlugin: registry operation naming an unregistered id.
	ErrUnknownPlugin = errors.New("plugin not registered")
)

// NewPluginToken generates a fresh registration token:
// torp_<43 base62 chars> ≈ 32 bytes of entropy, unbiased via rejection.
func NewPluginToken() (string, error) {
	buf := make([]byte, pluginTokenLen*2)
	out := make([]byte, 0, pluginTokenLen)
	for len(out) < pluginTokenLen {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("plugin: token entropy: %w", err)
		}
		for _, b := range buf {
			if b >= 248 { // 4 full 62-blocks; reject the biased tail
				continue
			}
			out = append(out, pluginTokenAlphabet[int(b)%62])
			if len(out) == pluginTokenLen {
				break
			}
		}
	}
	return PluginTokenPrefix + string(out), nil
}

// ValidPluginTokenFormat reports whether tok has the torp_ base62 shape.
// Cheap pre-filter so junk never reaches the digest lookup.
func ValidPluginTokenFormat(tok string) bool {
	if len(tok) <= len(PluginTokenPrefix)+8 || len(tok) > len(PluginTokenPrefix)+64 {
		return false
	}
	if !strings.HasPrefix(tok, PluginTokenPrefix) {
		return false
	}
	// Index BYTES: iterating runes and narrowing to byte(c) would let
	// multibyte characters whose low byte lands in base62 pass (digest
	// lookup still rejects them, but the shape check must not lie).
	for i := len(PluginTokenPrefix); i < len(tok); i++ {
		if !isBase62Token(tok[i]) {
			return false
		}
	}
	return true
}

func isBase62Token(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// ValidPluginScope reports whether s follows the plugin scope grammar:
// `resource:action`, the viewer wildcard `read:*`, or `*`. Wildcards are
// deliberately NARROWER than the user-key grammar (design D-S2a.3): `*`
// is valid only as a whole scope (the admin wildcard), an action `*`
// only in the documented `read:*` form — `*:*`, `*:write` and
// `results:*` are god-scopes rejected at MINT (the cheap gate), never
// at verification. Parts are [a-z0-9_-] (≤48 chars).
func ValidPluginScope(s string) bool {
	if s == "*" {
		return true
	}
	i := strings.IndexByte(s, ':')
	if i <= 0 || i == len(s)-1 {
		return false
	}
	res, act := s[:i], s[i+1:]
	if !validScopePart(res) {
		return false // resources are never wildcards (no *:write god-scopes)
	}
	if act == "*" {
		return res == "read" // read:* is the one action wildcard
	}
	return validScopePart(act)
}

// validScopePart reports whether p is a plain scope part: [a-z0-9_-],
// 1..48 chars. Wildcards are NOT accepted here — ValidPluginScope
// handles the two documented forms itself.
func validScopePart(p string) bool {
	if p == "" || len(p) > 48 {
		return false
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// PluginIdentity is what a verified token binds: the plugin id, the
// scopes granted at mint, and when. The slice-2b API layer maps
// Authorization: Bearer torp_… → this identity → the plugin's requests.
type PluginIdentity struct {
	ID       string
	Scopes   []string
	IssuedAt time.Time
}

// TokenRegistry is the in-memory registration-token store: mint, verify,
// rotate (mint over an existing id), revoke. The slice-2b server owns
// its persistence mapping (the primitives are deliberately storage-free
// so tests and the future DB-backed store share semantics). Safe for
// concurrent use. A nil pepper is allowed (tests); production passes the
// deployment pepper.
type TokenRegistry struct {
	pepper []byte

	mu       sync.Mutex
	byDigest map[string]PluginIdentity // live digests only (rotation/revoke remove)
	byID     map[string]string         // plugin id → its live digest
}

// NewTokenRegistry builds a registry. pepper prefixes the token digest
// (sha256(pepper||token)); changing it invalidates every minted token.
func NewTokenRegistry(pepper []byte) *TokenRegistry {
	return &TokenRegistry{
		pepper:   pepper,
		byDigest: map[string]PluginIdentity{},
		byID:     map[string]string{},
	}
}

// validateRegistration is the shared mint gate: manifest-shaped id,
// plugin-grammar scopes, no duplicates. Both the in-memory registry and
// the DB-backed store call it so the two can never drift.
func validateRegistration(id string, scopes []string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("plugin: register: id %q must match the manifest id grammar %s", id, idPattern.String())
	}
	seen := map[string]bool{}
	for _, s := range scopes {
		if !ValidPluginScope(s) {
			return fmt.Errorf("plugin: register %s: scope %q must be resource:action, read:* or *", id, s)
		}
		if seen[s] {
			return fmt.Errorf("plugin: register %s: scope %q declared twice", id, s)
		}
		seen[s] = true
	}
	return nil
}

// Mint registers (or re-registers) a plugin and returns its NEW token
// exactly once. Re-registering ROTATES: the previous token stops
// verifying immediately. The id must be manifest-shaped (same grammar as
// plugin.yaml ids); every scope must follow the resource:action grammar.
func (r *TokenRegistry) Mint(id string, scopes []string) (string, error) {
	if err := validateRegistration(id, scopes); err != nil {
		return "", err
	}
	tok, err := NewPluginToken()
	if err != nil {
		return "", err
	}
	dig := r.digest(tok)
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.byID[id]; ok {
		delete(r.byDigest, old) // rotate: at most one live token per id
	}
	sc := append([]string(nil), scopes...) // owned copy (no caller aliasing)
	if sc == nil {
		sc = []string{}
	}
	r.byDigest[dig] = PluginIdentity{ID: id, Scopes: sc, IssuedAt: time.Now().UTC()}
	r.byID[id] = dig
	return tok, nil
}

// Verify resolves a token to its bound identity. Rejected shapes,
// unknown, rotated-away and revoked tokens all fail with ErrInvalidToken
// (wrapped detail names nothing about OTHER identities).
func (r *TokenRegistry) Verify(token string) (PluginIdentity, error) {
	if !ValidPluginTokenFormat(token) {
		return PluginIdentity{}, fmt.Errorf("%w: not a plugin token", ErrInvalidToken)
	}
	dig := r.digest(token)
	r.mu.Lock()
	id, ok := r.byDigest[dig]
	r.mu.Unlock()
	if !ok {
		return PluginIdentity{}, fmt.Errorf("%w: unknown, rotated or revoked", ErrInvalidToken)
	}
	return id, nil
}

// Revoke drops a plugin's live token (Verify of it fails from now on).
// Reports whether a token existed.
func (r *TokenRegistry) Revoke(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	dig, ok := r.byID[id]
	if !ok {
		return false
	}
	delete(r.byID, id)
	delete(r.byDigest, dig)
	return true
}

// Registered lists the ids holding live tokens (id-sorted; admin view).
func (r *TokenRegistry) Registered() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.byID))
	for id := range r.byID {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// digest derives the at-rest form: sha256(pepper || token), hex.
func (r *TokenRegistry) digest(token string) string { return digestWith(r.pepper, token) }

// digestWith is the shared at-rest form for both token stores
// (in-memory registry and DB-backed store): sha256(pepper||token), hex.
func digestWith(pepper []byte, token string) string {
	h := sha256.New()
	h.Write(pepper)
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))
}
