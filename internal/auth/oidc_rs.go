package auth

// oidc_rs.go — the OIDC RESOURCE SERVER lane for the hosted MCP endpoint
// (openspec add-mcp-remote slice 2): when the operator configures an
// issuer + audience, the server accepts ACCESS TOKENS from that issuer as
// Bearer credentials. Testorama never issues them — the operator's issuer
// (Zitadel / Keycloak / Authentik / Dex / …) does; we validate:
//
//   - JWTs LOCALLY: discovery → JWKS → signature (stdlib crypto only, no
//     JWT library — the house "no vendored heavyweight" law), with
//     issuer/audience/subject/expiry checks and an explicit clock-skew
//     leeway;
//   - OPAQUE tokens via RFC 7662 introspection, when a client id is
//     configured (the introspection fallback).
//
// Identity maps onto EXISTING users through the SAME (issuer, sub)
// binding the SSO login flow maintains (oidc.go's callback): the binding
// decides first, first sight bootstraps through a verified email, and
// the resolved principal is the user's ordinary one (org membership,
// per-project roles — PrincipalFor). No new permission model exists
// here: a token for an org-A user cannot read org B (the middleware's
// byte-identical no-leak 404), and scope enforcement is the API's own.
//
// Resolution ORDER inside the middleware: this lane runs LAST — after
// the admin token, session and key lanes — and only for tokens that are
// NOT Testorama-shaped (tor_…): an internal credential must never cross
// to the issuer, and a foreign issuer's token is never ours.
//
// Outbound policy mirrors oidc.go: every issuer call (discovery, JWKS,
// introspection) follows the cross-host/scheme-downgrade redirect
// refusal, is bounded by the config timeout, and reads at most 1 MiB.

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// OIDCRSDefaultLeeway is the explicit clock-skew tolerance for exp/nbf
// (design D2: a constant, deliberately NOT a knob — a knob invites
// weakening a security margin). Tokens expired within the leeway pass;
// beyond it they refuse. Both sides are pinned by test.
const OIDCRSDefaultLeeway = 60 * time.Second

// rsCacheTTL is the discovery + JWKS cache lifetime (rotation windows
// are minutes; unknown-kid refresh below covers faster rotation).
const rsCacheTTL = 5 * time.Minute

// rsRefreshMinInterval bounds the forced (unknown-kid) JWKS refresh:
// at most one per process per interval, so a flood of garbage kids
// cannot hammer the issuer (the pre-auth per-IP bucket bounds the
// request rate; this bounds the outbound amplification).
const rsRefreshMinInterval = 30 * time.Second

// rsFailHold is the failure-path budget (review M3): after a FAILED
// discovery or JWKS fetch, the next attempt waits this long — the
// success-path posture of rsRefreshMinInterval, mirrored on failure.
// A cold cache fails fast without dialing, a warm one serves its last
// good value (stale-while-error), and an issuer outage never turns
// inbound token traffic into outbound amplification.
const rsFailHold = rsRefreshMinInterval

// rsIntroNegMax caps the opaque-introspection negative cache (review
// M3): a spray of unique tokens must not grow it without bound — on
// overflow it resets (the negatives are a short-lived shortcut, never
// state).
const rsIntroNegMax = 512

// rsMaxTokenSize caps a bearer token before parsing (a JWT is a few KiB;
// anything larger is abuse, never a credential).
const rsMaxTokenSize = 16 << 10

// rsAllowedAlgs is the asymmetric allowlist. `none` (and anything
// unsigned), the HMAC family (HS* — symmetric; a resource server
// verifying HMAC would need the issuer's SIGNING secret) and every
// unlisted algorithm refuse. crit headers refuse too (no extension is
// implemented, so an extension must not be silently skipped).
var rsAllowedAlgs = map[string]bool{
	"RS256": true, "RS384": true, "RS512": true,
	"PS256": true, "PS384": true, "PS512": true,
	"ES256": true, "ES384": true, "ES512": true,
	"EdDSA": true,
}

// OIDCRSConfig wires the resource server (boot-time: issuer + audience
// from config; the client id is optional and only enables the
// introspection fallback — no secret exists anywhere by law).
type OIDCRSConfig struct {
	IssuerURL string
	Audience  string
	// ClientID enables the RFC 7662 introspection fallback for OPAQUE
	// tokens ("" = opaque tokens refuse). Sent as a form parameter —
	// public client; issuers requiring authenticated introspection are
	// out of scope by the no-secrets law.
	ClientID string
	// HTTPClient carries the outbound calls (nil = default client with
	// the timeout below). Tests inject one pointed at the stub issuer.
	HTTPClient *http.Client
	// Timeout bounds each outbound call (0 = 10s).
	Timeout time.Duration
	// Leeway is the exp/nbf clock-skew tolerance (0 = the explicit
	// default; tests shrink it to pin the boundary).
	Leeway time.Duration
	Log    *slog.Logger
}

// rsDiscovery is the discovery subset the resource server needs.
type rsDiscovery struct {
	Issuer                string `json:"issuer"`
	JWKSURI               string `json:"jwks_uri"`
	IntrospectionEndpoint string `json:"introspection_endpoint"`
}

// rsJWK is one parsed JWKS key (exactly one family is set).
type rsJWK struct {
	kid string
	// alg is the JWK's PUBLISHED algorithm ("" when the issuer omits
	// it); when set, the token header must agree (review M7).
	alg string
	rsa *rsa.PublicKey
	ec  *ecdsa.PublicKey
	ed  ed25519.PublicKey
}

// OIDCResourceServer validates issuer access tokens and maps them onto
// user principals. Safe for concurrent use.
type OIDCResourceServer struct {
	cfg OIDCRSConfig
	hc  *http.Client
	log *slog.Logger
	// users resolves the identity mapping (nil = bare validation, tests).
	users *UserStore

	mu     sync.Mutex // guards the caches below
	disc   rsDiscovery
	discAt time.Time
	jwks   map[string]*rsJWK
	jwksAt time.Time
	// lastForced bounds forced JWKS refreshes (rsRefreshMinInterval).
	lastForced time.Time
	// discFailAt / jwksFailAt arm the failure-path budget (rsFailHold,
	// review M3): the timestamp of the last FAILED fetch of each kind —
	// zeroed again on the next success.
	discFailAt time.Time
	jwksFailAt time.Time
	// introNeg is the short negative cache for FAILED introspections,
	// keyed by sha256(token) → refuse-until (review M3, the issuer-down
	// posture): a token whose introspection just failed does not dial
	// again inside the window. Only transport-shaped failures (the
	// issuer unreachable or erroring) cache; an authoritative
	// active:false verdict never does — that is an answer, not a
	// failure.
	introNeg map[[sha256.Size]byte]time.Time
	// fetchMu serializes outbound fetches so concurrent cold starts
	// coalesce into one request per endpoint.
	fetchMu sync.Mutex
}

// NewOIDCResourceServer builds the lane. The issuer shape was validated
// at config load; construction never fails and never dials (the first
// validated token pays the discovery fetch, like the login plane).
func NewOIDCResourceServer(cfg OIDCRSConfig, users *UserStore) *OIDCResourceServer {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.Leeway <= 0 {
		cfg.Leeway = OIDCRSDefaultLeeway
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.Timeout}
	} else {
		c := *cfg.HTTPClient
		if c.Timeout == 0 {
			c.Timeout = cfg.Timeout
		}
		cfg.HTTPClient = &c
	}
	// Same outbound-redirect law as oidc.go: never follow a redirect
	// that changes host or downgrades https→http.
	base := cfg.HTTPClient
	cfg.HTTPClient = &http.Client{
		Transport:     base.Transport,
		Timeout:       base.Timeout,
		Jar:           base.Jar,
		CheckRedirect: oidcRedirectPolicy,
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &OIDCResourceServer{cfg: cfg, hc: cfg.HTTPClient, log: cfg.Log, users: users,
		introNeg: make(map[[sha256.Size]byte]time.Time)}
}

// Config returns the effective config (leeway resolved).
func (rs *OIDCResourceServer) Config() OIDCRSConfig { return rs.cfg }

// Authenticate validates one bearer token and maps it onto a principal.
// nil means "not ours / refused" — the middleware answers 401 (the
// challenge shape is the middleware's, this lane never writes).
// Testorama-prefixed tokens are never validated: tor_… is OURS (even
// malformed — the prefix, not the format, decides), the local lanes
// already refused it, and an internal credential must never cross to
// the issuer.
func (rs *OIDCResourceServer) Authenticate(ctx context.Context, token string) *Principal {
	if rs == nil || token == "" || strings.HasPrefix(token, TokenPrefix) || len(token) > rsMaxTokenSize {
		return nil
	}
	var id *RSIdentity
	var err error
	switch {
	case looksLikeJWT(token):
		// A JWT-shaped token is validated locally and NEVER falls back
		// to introspection (design D2: a dotted token is a JWT attempt;
		// the fallback is for opaque tokens only).
		id, err = rs.validateJWT(ctx, token)
	default:
		if rs.cfg.ClientID == "" {
			return nil // opaque tokens need the introspection fallback
		}
		id, err = rs.introspect(ctx, token)
	}
	if err != nil {
		rs.log.Debug("oidc rs: token refused", "err", err.Error(),
			"shape", map[bool]string{true: "jwt", false: "opaque"}[looksLikeJWT(token)])
		return nil
	}
	if rs.users == nil {
		return nil // bare-validation construction (unit tests)
	}
	return rs.mapIdentity(ctx, id)
}

// RSIdentity is the validated token identity (the mapping input).
type RSIdentity struct {
	Sub           string
	Email         string
	EmailVerified bool
	Expiration    time.Time // zero when the issuer asserted none
}

// mapIdentity applies the SSO callback's mapping laws (design D4):
// binding decides first; first sight bootstraps through a verified
// email onto an EXISTING user; the principal is the user's ordinary
// one. Disabled/deleted users resolve to nothing (PrincipalFor).
func (rs *OIDCResourceServer) mapIdentity(ctx context.Context, id *RSIdentity) *Principal {
	u, err := rs.users.UserByOIDCIdentity(ctx, rs.cfg.IssuerURL, id.Sub)
	switch {
	case err == nil:
		// Bound: the binding decides forever (an email change at the
		// IdP never remaps onto a different account).
	case errors.Is(err, ErrNotFound):
		if id.Email == "" || !id.EmailVerified {
			rs.log.Info("oidc rs: subject has no binding and no verified email to bootstrap",
				"issuer", rs.cfg.IssuerURL)
			return nil
		}
		u, err = rs.users.GetUserByEmail(ctx, id.Email)
		if err != nil {
			// Unknown, duplicate-email or disabled: one honest refusal,
			// no account oracle (GetUserByEmail fails closed on dupes).
			rs.log.Info("oidc rs: verified email maps to no single account", "issuer", rs.cfg.IssuerURL)
			return nil
		}
		// The login callback's disabled-account guard, mirrored (review
		// M6): a disabled account is never ADOPTED — linking it would
		// burn the binding permanently (PrincipalFor already refuses
		// disabled users; this keeps the row from ever existing).
		if u.Disabled {
			rs.log.Info("oidc rs: verified email maps to a disabled account — refusing the bootstrap",
				"issuer", rs.cfg.IssuerURL, "login", u.Login)
			return nil
		}
		// First-subject-only bootstrap (review M6): an account that
		// already holds ANY binding at this issuer is never adopted by a
		// SECOND subject — an issuer that re-issues a user's email to a
		// new person (offboarded employee, recycled address) must not
		// hand them the account through a fresh (issuer, sub) row.
		// Re-binding is an operator action, never a bearer-token one.
		bound, berr := rs.userHasIssuerBinding(ctx, u.ID)
		if berr != nil {
			rs.log.Error("oidc rs: issuer-binding check failed", "err", berr.Error())
			return nil
		}
		if bound {
			rs.log.Info("oidc rs: account already bound to another subject at this issuer — refusing the second binding",
				"issuer", rs.cfg.IssuerURL, "login", u.Login)
			return nil
		}
		if lerr := rs.users.LinkOIDCIdentity(ctx, rs.cfg.IssuerURL, id.Sub, u.ID, id.Email); lerr != nil {
			rs.log.Error("oidc rs: identity link failed", "err", lerr.Error())
			return nil
		}
		rs.log.Info("oidc rs: identity linked on first bearer use",
			"issuer", rs.cfg.IssuerURL, "login", u.Login)
	default:
		rs.log.Error("oidc rs: identity lookup failed", "err", err.Error())
		return nil
	}
	p, err := rs.users.PrincipalFor(ctx, u.ID)
	if err != nil {
		rs.log.Error("oidc rs: principal resolution failed", "err", err.Error())
		return nil
	}
	return p // nil for disabled/deleted (the 401 is the middleware's)
}

// userHasIssuerBinding reports whether the user already holds ANY
// subject binding at the configured issuer (review M6's adoption
// guard — see mapIdentity). Raw portable SQL, read replica, same seam
// as UserStore's binding queries.
func (rs *OIDCResourceServer) userHasIssuerBinding(ctx context.Context, userID string) (bool, error) {
	var n int
	if err := rs.users.d.Read.QueryRowContext(ctx, rs.users.d.Rebind(
		`SELECT COUNT(*) FROM oidc_identities WHERE issuer = ? AND user_id = ?`),
		rs.cfg.IssuerURL, userID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// --- JWT validation ---------------------------------------------------------

// looksLikeJWT: ANY token containing a dot routes to the JWT lane
// (review M5) — the documented contract says opaque = NO dots. A
// dotted token is always a JWT attempt: malformed shapes (wrong
// segment count, empty segments, unparseable headers) refuse FAST in
// local validation and are NEVER sent to introspection.
func looksLikeJWT(token string) bool {
	return strings.Contains(token, ".")
}

// rsJWTHeader is the JWS protected header subset we consume.
type rsJWTHeader struct {
	Alg  string   `json:"alg"`
	Kid  string   `json:"kid"`
	Typ  string   `json:"typ"`
	Crit []string `json:"crit"`
}

// rsJWTPayload is the claim subset we enforce; aud is raw (string or
// array — parsed below), numbers via json.Number to refuse odd shapes,
// email/email_verified raw for the tolerant-but-fail-closed parse
// (rsEmailClaim / rsVerifiedClaim, review M8).
type rsJWTPayload struct {
	Iss           string          `json:"iss"`
	Sub           string          `json:"sub"`
	Aud           json.RawMessage `json:"aud"`
	Exp           *json.Number    `json:"exp"`
	Nbf           *json.Number    `json:"nbf"`
	Email         json.RawMessage `json:"email"`
	EmailVerified json.RawMessage `json:"email_verified"`
}

func (rs *OIDCResourceServer) validateJWT(ctx context.Context, token string) (*RSIdentity, error) {
	parts := strings.Split(token, ".")
	// The router sends EVERY dotted token here (review M5), so the
	// compact-JWS shape is enforced in one place: exactly three
	// non-empty segments (JWS unsecured/detached variants and the
	// five-segment JWE form refuse — this lane verifies signed
	// access tokens, nothing else).
	if len(parts) != 3 {
		return nil, fmt.Errorf("not a compact JWS: %d dot-separated segments (want 3)", len(parts))
	}
	for _, p := range parts {
		if p == "" {
			return nil, errors.New("not a compact JWS: an empty segment")
		}
	}
	header, err := rsB64JSON(parts[0])
	if err != nil {
		return nil, fmt.Errorf("header: %v", err)
	}
	var h rsJWTHeader
	if err := json.Unmarshal(header, &h); err != nil {
		return nil, fmt.Errorf("header is not JSON: %v", err)
	}
	if !rsAllowedAlgs[h.Alg] {
		// alg=none, HMAC, unknown families — one honest refusal before
		// any key material flows.
		return nil, fmt.Errorf("algorithm %q is not allowed (asymmetric allowlist only)", h.Alg)
	}
	if h.Kid == "" {
		return nil, errors.New("header carries no kid (cannot select a key)")
	}
	if len(h.Crit) > 0 {
		return nil, errors.New("crit extensions are not supported and are refused")
	}
	payload, err := rsB64JSON(parts[1])
	if err != nil {
		return nil, fmt.Errorf("payload: %v", err)
	}
	var p rsJWTPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("payload is not JSON: %v", err)
	}
	if p.Iss != rs.cfg.IssuerURL {
		return nil, fmt.Errorf("issuer %q is not the configured issuer", p.Iss)
	}
	if err := rsAudienceContains(p.Aud, rs.cfg.Audience); err != nil {
		return nil, err
	}
	if p.Sub == "" {
		return nil, errors.New("subject claim is missing")
	}
	now := Now()
	if p.Exp == nil {
		return nil, errors.New("exp claim is missing (expiry is required)")
	}
	exp, err := p.Exp.Int64()
	if err != nil {
		return nil, errors.New("exp is not a number")
	}
	if now.After(time.Unix(exp, 0).Add(rs.cfg.Leeway)) {
		return nil, fmt.Errorf("token expired at %d (leeway %s)", exp, rs.cfg.Leeway)
	}
	var nbf time.Time
	if p.Nbf != nil {
		n, err := p.Nbf.Int64()
		if err != nil {
			return nil, errors.New("nbf is not a number")
		}
		nbf = time.Unix(n, 0)
		if nbf.After(now.Add(rs.cfg.Leeway)) {
			return nil, fmt.Errorf("token not valid before %d (leeway %s)", n, rs.cfg.Leeway)
		}
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("signature encoding: %v", err)
	}
	key, err := rs.keyFor(ctx, h.Kid)
	if err != nil {
		return nil, err
	}
	// A published JWK may pin its intended algorithm (RFC 7517 §4.4);
	// when it does, the token header must agree (review M7 — an
	// RS256-published key never verifies a PS256 token). A key without
	// an alg keeps the family-match-only law (many issuers omit it).
	if key.alg != "" && key.alg != h.Alg {
		return nil, fmt.Errorf("key id %q is published for alg %s but the token header names %s", h.Kid, key.alg, h.Alg)
	}
	signingInput := []byte(parts[0] + "." + parts[1])
	if err := rsVerifySig(key, h.Alg, signingInput, sig); err != nil {
		return nil, fmt.Errorf("signature: %v", err)
	}
	email := rsEmailClaim(p.Email)
	id := &RSIdentity{Sub: p.Sub,
		Email:         strings.TrimSpace(strings.ToLower(email)),
		EmailVerified: rsVerifiedClaim(p.EmailVerified),
		Expiration:    time.Unix(exp, 0),
	}
	return id, nil
}

// rsEmailClaim parses the email claim TOLERANTLY but fails closed
// (review M8): a JSON string is used as-is; a missing or null claim
// is no email; every OTHER shape (number, boolean, object, array) is
// treated as NO email too — an email the lane cannot understand must
// never bootstrap an account.
func rsEmailClaim(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}

// rsVerifiedClaim parses email_verified tolerantly, failing closed
// (review M8): JSON true, or the STRING "true" (IdPs that stringify
// booleans), verifies; JSON false, the string "false", a missing/null
// claim and every other shape do not.
func rsVerifiedClaim(raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strings.EqualFold(strings.TrimSpace(s), "true")
	}
	return false
}

// rsAudienceContains enforces the audience law: aud is a string or an
// array of strings and MUST contain the configured audience.
func rsAudienceContains(raw json.RawMessage, want string) error {
	if len(raw) == 0 {
		return errors.New("aud claim is missing")
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if single == want {
			return nil
		}
		return fmt.Errorf("audience %q does not include %q", single, want)
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err == nil {
		for _, a := range many {
			if a == want {
				return nil
			}
		}
		return fmt.Errorf("audiences %v do not include %q", many, want)
	}
	return errors.New("aud claim is neither a string nor an array of strings")
}

// rsB64JSON base64url-decodes one JWS segment.
func rsB64JSON(seg string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(seg)
}

// rsVerifySig verifies with stdlib crypto; the key's family MUST match
// the algorithm family (kty confusion refuses).
func rsVerifySig(key *rsJWK, alg string, signingInput, sig []byte) error {
	switch alg {
	case "RS256", "RS384", "RS512", "PS256", "PS384", "PS512":
		if key.rsa == nil {
			return fmt.Errorf("kid is not an RSA key (alg %s)", alg)
		}
		h, opts, err := rsHash(alg)
		if err != nil {
			return err
		}
		digest := rsDigest(h, signingInput)
		if alg[0] == 'P' {
			return rsa.VerifyPSS(key.rsa, h, digest, sig, opts.(*rsa.PSSOptions))
		}
		return rsa.VerifyPKCS1v15(key.rsa, h, digest, sig)
	case "ES256", "ES384", "ES512":
		if key.ec == nil {
			return fmt.Errorf("kid is not an EC key (alg %s)", alg)
		}
		curve, ok := rsESCurve[alg]
		if !ok || key.ec.Curve != curve {
			return fmt.Errorf("EC curve does not match alg %s", alg)
		}
		size := (key.ec.Curve.Params().BitSize + 7) / 8
		if len(sig) != 2*size {
			return fmt.Errorf("ECDSA signature length %d != 2×%d", len(sig), size)
		}
		r := new(big.Int).SetBytes(sig[:size])
		s := new(big.Int).SetBytes(sig[size:])
		if !ecdsa.Verify(key.ec, rsDigest(rsHashName(alg), signingInput), r, s) {
			return errors.New("ecdsa verification failed")
		}
		return nil
	case "EdDSA":
		if key.ed == nil {
			return errors.New("kid is not an Ed25519 key")
		}
		if !ed25519.Verify(key.ed, signingInput, sig) {
			return errors.New("ed25519 verification failed")
		}
		return nil
	}
	return fmt.Errorf("algorithm %q left the allowlist mid-verification", alg)
}

var rsESCurve = map[string]elliptic.Curve{
	"ES256": elliptic.P256(), "ES384": elliptic.P384(), "ES512": elliptic.P521(),
}

// rsHash maps alg → hash + PSS options.
func rsHash(alg string) (crypto.Hash, crypto.SignerOpts, error) {
	switch alg {
	case "RS256", "PS256":
		return crypto.SHA256, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA256}, nil
	case "RS384", "PS384":
		return crypto.SHA384, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA384}, nil
	case "RS512", "PS512":
		return crypto.SHA512, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA512}, nil
	}
	return 0, nil, fmt.Errorf("algorithm %q has no hash mapping", alg)
}

func rsHashName(alg string) crypto.Hash {
	switch alg {
	case "ES384":
		return crypto.SHA384
	case "ES512":
		return crypto.SHA512
	default:
		return crypto.SHA256
	}
}

func rsDigest(h crypto.Hash, b []byte) []byte {
	switch h {
	case crypto.SHA384:
		s := sha512.Sum384(b)
		return s[:]
	case crypto.SHA512:
		s := sha512.Sum512(b)
		return s[:]
	default:
		s := sha256.Sum256(b)
		return s[:]
	}
}

// --- discovery + JWKS -------------------------------------------------------

// discovery returns the validated, cached discovery document. The
// document's issuer MUST equal the configured issuer (poisoning guard —
// a lying document refuses before any key or token material flows) and
// its endpoints MUST be absolute https with a scheme at least as
// strong as the issuer's own (validRSEndpoint, review M10 — an https
// issuer can never name an http endpoint, loopback included).
// Failure posture (review M3): a FAILED fetch arms the rsFailHold
// budget — inside the window the lane never dials again; a previously
// good document is served STALE (stale-while-error), a cold cache
// fails fast. The success path keeps the rsCacheTTL law.
func (rs *OIDCResourceServer) discovery(ctx context.Context) (rsDiscovery, error) {
	rs.mu.Lock()
	if d, ok := rs.cachedDiscLocked(); ok {
		rs.mu.Unlock()
		return d, nil
	}
	rs.mu.Unlock()

	rs.fetchMu.Lock()
	defer rs.fetchMu.Unlock()
	// Re-check under the fetch lock: a concurrent fetch may have won.
	rs.mu.Lock()
	if d, ok := rs.cachedDiscLocked(); ok {
		rs.mu.Unlock()
		return d, nil
	}
	hold := Now().Sub(rs.discFailAt) < rsFailHold
	stale, haveStale := rs.disc, !rs.discAt.IsZero()
	rs.mu.Unlock()
	if hold {
		if haveStale {
			return stale, nil
		}
		return rsDiscovery{}, fmt.Errorf("discovery: the issuer recently failed and the %s failure budget is armed", rsFailHold)
	}

	wk, err := wellKnownURL(rs.cfg.IssuerURL)
	if err != nil {
		return rsDiscovery{}, err
	}
	var d rsDiscovery
	if err := rs.fetchJSON(ctx, http.MethodGet, wk, nil, &d); err != nil {
		if rerr := rs.discoveryFailed(err); rerr != nil {
			return rsDiscovery{}, rerr
		}
		return stale, nil // stale-while-error (haveStale held at capture)
	}
	if d.Issuer != rs.cfg.IssuerURL {
		return rsDiscovery{}, fmt.Errorf(
			"the discovery document at %s names issuer %q but the server is configured for %q — refusing (issuer mismatch)",
			wk, d.Issuer, rs.cfg.IssuerURL)
	}
	if err := validRSEndpoint(rs.cfg.IssuerURL, d.JWKSURI); err != nil {
		return rsDiscovery{}, fmt.Errorf("discovery jwks_uri: %v", err)
	}
	if d.IntrospectionEndpoint != "" {
		if err := validRSEndpoint(rs.cfg.IssuerURL, d.IntrospectionEndpoint); err != nil {
			return rsDiscovery{}, fmt.Errorf("discovery introspection_endpoint: %v", err)
		}
	}
	rs.mu.Lock()
	rs.disc, rs.discAt, rs.discFailAt = d, Now(), time.Time{}
	rs.mu.Unlock()
	return d, nil
}

// discoveryFailed records a failed discovery attempt (arming the
// failure budget); nil means a previously good document exists and the
// caller serves it stale (stale-while-error).
func (rs *OIDCResourceServer) discoveryFailed(err error) error {
	rs.mu.Lock()
	rs.discFailAt = Now()
	rs.mu.Unlock()
	if !rs.discAt.IsZero() {
		rs.log.Warn("oidc rs: discovery refresh failed — serving the stale document", "err", err.Error())
		return nil
	}
	return fmt.Errorf("discovery: %v", err)
}

// cachedDiscLocked is the fresh-document check (mu held).
func (rs *OIDCResourceServer) cachedDiscLocked() (rsDiscovery, bool) {
	if !rs.discAt.IsZero() && Now().Sub(rs.discAt) < rsCacheTTL && rs.disc.JWKSURI != "" {
		return rs.disc, true
	}
	return rsDiscovery{}, false
}

// validRSEndpoint tightens the login-plane endpoint law for the
// resource server (review M10): the base shape law (validIssuerEndpoint
// — absolute https, http on loopback) PLUS a scheme-strength rule: an
// endpoint's scheme must be at least as strong as the configured
// issuer's. An https issuer therefore can never name an http endpoint —
// not even a loopback one: a production issuer has no business naming
// a plain-HTTP JWKS, and a lying discovery document must not move key
// traffic onto plain http. (The login plane keeps the shared base law;
// its mirror is queued for its own lane.)
func validRSEndpoint(issuerURL, endpoint string) error {
	if err := validIssuerEndpoint(endpoint); err != nil {
		return err
	}
	iu, err := url.Parse(issuerURL)
	if err != nil || iu.Scheme != "https" {
		return nil // loopback/dev issuers keep the base law
	}
	eu, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("%q is not a parseable URL", endpoint)
	}
	if eu.Scheme != "https" {
		return fmt.Errorf("%q is not https — an endpoint must be at least as strong as its issuer (%s)", endpoint, issuerURL)
	}
	return nil
}

// keyFor resolves the signing key for kid: cached JWKS first; an
// unknown kid forces ONE refresh (rate-limited process-wide) before
// refusing — rotation mid-session works, garbage kid floods do not.
// Failure posture (review M3): a FAILED fetch arms the rsFailHold
// budget — inside the window the lane never dials again; stale keys
// are served when the kid is among them (stale-while-error), anything
// else fails fast. Discovery resolves BEFORE the JWKS fetch lock: its
// own coalescing (fetchMu) must never nest under keyFor's (mutexes are
// not reentrant — the nesting deadlocked the cold path; this order is
// law).
func (rs *OIDCResourceServer) keyFor(ctx context.Context, kid string) (*rsJWK, error) {
	rs.mu.Lock()
	if rs.jwks != nil && Now().Sub(rs.jwksAt) < rsCacheTTL {
		if k, ok := rs.jwks[kid]; ok {
			rs.mu.Unlock()
			return k, nil
		}
	}
	rs.mu.Unlock()

	d, err := rs.discovery(ctx)
	if err != nil {
		return nil, err
	}

	rs.fetchMu.Lock()
	defer rs.fetchMu.Unlock()
	rs.mu.Lock()
	// Re-check: a concurrent refresh may have landed the key.
	if rs.jwks != nil {
		if k, ok := rs.jwks[kid]; ok && Now().Sub(rs.jwksAt) < rsCacheTTL {
			rs.mu.Unlock()
			return k, nil
		}
	}
	live := rs.jwks != nil && Now().Sub(rs.jwksAt) < rsCacheTTL
	staleKeys, haveStale := rs.jwks, rs.jwks != nil
	hold := Now().Sub(rs.jwksFailAt) < rsFailHold
	// TTL-expired cache refreshes freely; a live cache with a MISSING
	// kid refreshes only within the forced-refresh budget.
	if live {
		if Now().Sub(rs.lastForced) < rsRefreshMinInterval {
			rs.mu.Unlock()
			return nil, fmt.Errorf("key id %q unknown and the forced-refresh budget is spent (rotation window)", kid)
		}
		rs.lastForced = Now()
	}
	rs.mu.Unlock()
	// Failure budget (review M3): a recent FAILED JWKS fetch means no
	// dial — serve the stale key when we have the kid, refuse fast
	// otherwise (the budget records FAILED attempts too, so an issuer
	// outage cannot amplify inbound traffic into outbound fetches).
	if hold {
		if haveStale {
			if k, ok := staleKeys[kid]; ok {
				return k, nil
			}
		}
		return nil, fmt.Errorf("key id %q: the issuer's JWKS recently failed and the %s failure budget is armed", kid, rsFailHold)
	}

	keys, err := rs.fetchJWKS(ctx, d.JWKSURI)
	if err != nil {
		rs.mu.Lock()
		rs.jwksFailAt = Now()
		rs.mu.Unlock()
		if haveStale {
			if k, ok := staleKeys[kid]; ok {
				rs.log.Warn("oidc rs: JWKS refresh failed — serving the stale key", "kid", kid, "err", err.Error())
				return k, nil
			}
		}
		return nil, err
	}
	rs.mu.Lock()
	rs.jwks, rs.jwksAt, rs.jwksFailAt = keys, Now(), time.Time{}
	rs.mu.Unlock()
	if k, ok := keys[kid]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("key id %q not in the issuer's JWKS", kid)
}

// rsJWKSDoc / rsJWKRaw are the JWKS wire shapes.
type rsJWKSDoc struct {
	Keys []rsJWKRaw `json:"keys"`
}

type rsJWKRaw struct {
	Kty    string   `json:"kty"`
	Kid    string   `json:"kid"`
	Use    string   `json:"use"`
	Alg    string   `json:"alg"`
	KeyOps []string `json:"key_ops"`
	Crv    string   `json:"crv"`
	N      string   `json:"n"`
	E      string   `json:"e"`
	X      string   `json:"x"`
	Y      string   `json:"y"`
}

func (rs *OIDCResourceServer) fetchJWKS(ctx context.Context, uri string) (map[string]*rsJWK, error) {
	var doc rsJWKSDoc
	if err := rs.fetchJSON(ctx, http.MethodGet, uri, nil, &doc); err != nil {
		return nil, fmt.Errorf("jwks: %v", err)
	}
	if len(doc.Keys) == 0 {
		return nil, errors.New("jwks: the document carries no keys")
	}
	out := map[string]*rsJWK{}
	for _, raw := range doc.Keys {
		k, err := parseJWK(raw)
		if err != nil {
			// One malformed key does not sink the document (issuers
			// mix families we do not consume); skip it.
			rs.log.Debug("oidc rs: skipping unusable JWKS key", "kid", raw.Kid, "err", err.Error())
			continue
		}
		if _, dup := out[raw.Kid]; !dup {
			out[raw.Kid] = k
		}
	}
	if len(out) == 0 {
		return nil, errors.New("jwks: no usable signing keys in the document")
	}
	return out, nil
}

// parseJWK turns one raw JWK into a verified-family key. use=enc keys
// and unknown kty/crv skip (error); the alg/kty/crv family match is
// enforced again at verification time.
func parseJWK(raw rsJWKRaw) (*rsJWK, error) {
	if raw.Kid == "" {
		return nil, errors.New("key carries no kid")
	}
	if raw.Use != "" && raw.Use != "sig" {
		return nil, fmt.Errorf("use=%q is not a signing key", raw.Use)
	}
	// key_ops, when the issuer states it, must include verify (RFC 7517
	// §6; review M7): a key published for signing only is never used to
	// verify tokens here.
	if len(raw.KeyOps) > 0 {
		verify := false
		for _, op := range raw.KeyOps {
			if op == "verify" {
				verify = true
				break
			}
		}
		if !verify {
			return nil, fmt.Errorf("key_ops %v does not include verify", raw.KeyOps)
		}
	}
	k := &rsJWK{kid: raw.Kid, alg: raw.Alg}
	switch raw.Kty {
	case "RSA":
		nb, err := base64.RawURLEncoding.DecodeString(raw.N)
		if err != nil || len(nb) == 0 {
			return nil, errors.New("RSA key has no modulus")
		}
		eb, err := base64.RawURLEncoding.DecodeString(raw.E)
		if err != nil || len(eb) == 0 {
			return nil, errors.New("RSA key has no exponent")
		}
		e := 0
		for _, b := range eb {
			e = e<<8 | int(b)
		}
		if e < 3 || e > 1<<31 {
			return nil, errors.New("RSA exponent out of range")
		}
		k.rsa = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}
	case "EC":
		curve, ok := map[string]elliptic.Curve{
			"P-256": elliptic.P256(), "P-384": elliptic.P384(), "P-521": elliptic.P521(),
		}[raw.Crv]
		if !ok {
			return nil, fmt.Errorf("EC curve %q is not supported", raw.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(raw.X)
		if err != nil || len(xb) == 0 {
			return nil, errors.New("EC key has no x")
		}
		yb, err := base64.RawURLEncoding.DecodeString(raw.Y)
		if err != nil || len(yb) == 0 {
			return nil, errors.New("EC key has no y")
		}
		// SEC 1 uncompressed point: 0x04 || X || Y, coordinates padded to
		// the curve size. ParseUncompressedPublicKey performs the
		// on-curve and infinity checks the deprecated raw-coordinate path
		// used to hand-roll (SA1019: never touch .X/.Y or IsOnCurve).
		size := (curve.Params().BitSize + 7) / 8
		if len(xb) > size || len(yb) > size {
			return nil, errors.New("EC coordinates exceed the curve size")
		}
		point := make([]byte, 1+2*size)
		point[0] = 0x04
		copy(point[1+size-len(xb):1+size], xb)
		copy(point[1+2*size-len(yb):], yb)
		ec, err := ecdsa.ParseUncompressedPublicKey(curve, point)
		if err != nil {
			return nil, fmt.Errorf("EC point invalid: %v", err)
		}
		k.ec = ec
	case "OKP":
		if raw.Crv != "Ed25519" {
			return nil, fmt.Errorf("OKP curve %q is not supported", raw.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(raw.X)
		if err != nil || len(xb) != ed25519.PublicKeySize {
			return nil, errors.New("Ed25519 key x is malformed")
		}
		k.ed = ed25519.PublicKey(xb)
	default:
		return nil, fmt.Errorf("key type %q is not supported", raw.Kty)
	}
	return k, nil
}

// --- introspection (RFC 7662) ----------------------------------------------

// introspect validates an OPAQUE token at the issuer's introspection
// endpoint (public client: client_id as a form parameter, no secret).
// The active/iss/aud/sub checks mirror the JWT lane; exp is honored
// when present (an issuer asserting active without exp owns that
// token's lifetime). No positive cache: issuer-side revocation applies
// on the next request (documented tradeoff, design D2). FAILED calls
// (issuer unreachable or erroring) negatively cache the TOKEN for
// rsFailHold (review M3): inside the window the same token refuses
// fast without a dial — an issuer outage must not amplify opaque-token
// traffic into outbound introspection calls.
func (rs *OIDCResourceServer) introspect(ctx context.Context, token string) (*RSIdentity, error) {
	if rs.introNegHit(token) {
		return nil, fmt.Errorf("introspection recently failed for this token (negative cache, %s window)", rsFailHold)
	}
	d, err := rs.discovery(ctx)
	if err != nil {
		return nil, err
	}
	if d.IntrospectionEndpoint == "" {
		return nil, errors.New("the issuer's discovery document names no introspection_endpoint")
	}
	form := strings.NewReader(url.Values{
		"token":     {token},
		"client_id": {rs.cfg.ClientID},
	}.Encode())
	var resp struct {
		Active        bool            `json:"active"`
		Iss           string          `json:"iss"`
		Sub           string          `json:"sub"`
		Aud           json.RawMessage `json:"aud"`
		Exp           *json.Number    `json:"exp"`
		Email         json.RawMessage `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
	}
	if err := rs.fetchJSON(ctx, http.MethodPost, d.IntrospectionEndpoint, form, &resp); err != nil {
		rs.introNegRecord(token)
		return nil, fmt.Errorf("introspection: %v", err)
	}
	if !resp.Active {
		return nil, errors.New("the token is not active at the issuer")
	}
	if resp.Iss != "" && resp.Iss != rs.cfg.IssuerURL {
		return nil, fmt.Errorf("introspection names issuer %q, configured %q", resp.Iss, rs.cfg.IssuerURL)
	}
	if err := rsAudienceContains(resp.Aud, rs.cfg.Audience); err != nil {
		return nil, fmt.Errorf("introspection: %v", err)
	}
	if resp.Sub == "" {
		return nil, errors.New("introspection carries no subject")
	}
	id := &RSIdentity{Sub: resp.Sub,
		Email:         strings.TrimSpace(strings.ToLower(rsEmailClaim(resp.Email))),
		EmailVerified: rsVerifiedClaim(resp.EmailVerified),
	}
	if resp.Exp != nil {
		if exp, err := resp.Exp.Int64(); err == nil {
			if Now().After(time.Unix(exp, 0).Add(rs.cfg.Leeway)) {
				return nil, fmt.Errorf("introspected token expired at %d (leeway %s)", exp, rs.cfg.Leeway)
			}
			id.Expiration = time.Unix(exp, 0)
		}
	}
	return id, nil
}

// --- outbound ----------------------------------------------------------------

// introNegHit reports a cached recent FAILURE for this token (mu held
// by the helpers; expiry is lazy).
func (rs *OIDCResourceServer) introNegHit(token string) bool {
	sum := sha256.Sum256([]byte(token))
	rs.mu.Lock()
	defer rs.mu.Unlock()
	until, ok := rs.introNeg[sum]
	if !ok {
		return false
	}
	if Now().After(until) {
		delete(rs.introNeg, sum)
		return false
	}
	return true
}

// introNegRecord caches a failed introspection for this token. The map
// is capped (rsIntroNegMax) — on overflow it resets: negatives are a
// bounded shortcut under a unique-token spray, never state to defend.
func (rs *OIDCResourceServer) introNegRecord(token string) {
	sum := sha256.Sum256([]byte(token))
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.introNeg == nil {
		rs.introNeg = make(map[[sha256.Size]byte]time.Time)
	}
	if len(rs.introNeg) >= rsIntroNegMax {
		rs.introNeg = make(map[[sha256.Size]byte]time.Time)
	}
	rs.introNeg[sum] = Now().Add(rsFailHold)
}

// fetchJSON performs one bounded issuer call. Non-200 answers carry a
// short body excerpt server-side (the log), never to the caller.
func (rs *OIDCResourceServer) fetchJSON(ctx context.Context, method, uri string, body io.Reader, out any) error {
	var req *http.Request
	var err error
	if body != nil {
		req, err = http.NewRequestWithContext(ctx, method, uri, body)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req, err = http.NewRequestWithContext(ctx, method, uri, nil)
		if err != nil {
			return err
		}
	}
	resp, err := rs.hc.Do(req)
	if err != nil {
		return fmt.Errorf("%s unreachable: %v", uri, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", uri, resp.StatusCode)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s carries no JSON document: %v", uri, err)
	}
	return nil
}

// urlValuesEncode and the hex helper were removed in favor of
// net/url's standard form encoding (one law, not two).
