package auth

// oidc.go — OIDC single sign-on for the login plane (openspec
// add-mcp-oidc): a MINIMAL, context-bound OIDC Relying Party —
// discovery fetch + authorization-code + PKCE (S256) exchange +
// userinfo identity. Deliberately NO vendored heavyweight (no
// golang.org/x/oauth2, no JWKS machinery): the flows this server needs
// are three HTTP calls, and hand-rolling three calls with pinned
// security properties is smaller and reviewable.
//
// Identity model (design.md D2): the id_token is NOT validated locally
// (that would pull in JWKS fetch + rotation + RS256/ES256 verification
// — the heavyweight we refuse). Instead the identity comes from the
// issuer's USERINFO endpoint, reached with the just-exchanged access
// token over the SAME TLS-validated discovery chain: the discovery doc
// is fetched from the configured issuer and its `issuer` field MUST
// equal it (RFC-aligned issuer validation — the discovery-poisoning
// guard), so every endpoint we then call was named by the issuer an
// operator pinned. Possession of the access token over that channel
// carries the issuer's signature in practice.
//
// PKCE (RFC 7636, S256): the verifier exists ONLY in the server-side
// state store — never in a cookie, never in the authorize URL, never in
// logs — and is redeemed exactly once with the code. Public client by
// design: there is no client secret anywhere in the config surface.
//
// State (the CSRF/fixation guard): the state value is 256-bit random,
// single-use, expires in 10 minutes, and must be presented BOTH as the
// authorize-round-trip parameter AND as the tor_oidc_state httpOnly
// cookie the server set at flow start (the server handler binds the
// two; StartLogin only mints them). A state whose cookie does not
// match — a different browser, a crafted fixation attempt — fails.
//
// THE STATE LIVES IN THE DATABASE (openspec add-oidc-state-store,
// oidc_state.go): one row per round-trip, written at StartLogin and
// CLAIMED BY DELETE at Redeem, keyed by the state's digest, the verifier
// sealed at rest under the deployment pepper — so any replica finishes a
// sign-in another replica started. This supersedes add-mcp-oidc's design
// D4 ("in-memory flow state": a bounded, swept, 10-minute store on the
// server): the bounds, the sweep and the budget are kept and moved into
// the table, where every replica reads them; a relying party built
// without a store refuses to sign in — there is no memory fallback.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// OIDC errors — sentinel-wrapped so handlers can map them to honest
// operator/user-facing failures without string matching.
var (
	// ErrOIDCDiscovery is a discovery fetch/shape/issuer-mismatch
	// failure (includes poisoning: the doc names a foreign issuer).
	ErrOIDCDiscovery = errors.New("oidc discovery failed")
	// ErrOIDCState is a state mismatch/expiry/reuse — the callback is
	// not bound to the browser that started the flow.
	ErrOIDCState = errors.New("oidc state mismatch")
	// ErrOIDCExchange is the token-endpoint refusal (bad code, wrong
	// PKCE verifier, expired token…).
	ErrOIDCExchange = errors.New("oidc code exchange failed")
	// ErrOIDCIdentity is a userinfo failure or an identity that cannot
	// be mapped (no email, unverified email).
	ErrOIDCIdentity = errors.New("oidc identity unusable")
	// ErrOIDCBusy is the flow-budget refusal (too many concurrent
	// sign-ins from one IP, or the global store bound) — a 503 shape,
	// never a discovery failure (fix round finding 4's mislabel).
	ErrOIDCBusy = errors.New("oidc too many sign-ins in flight")
	// ErrOIDCRedirectURI is a start whose redirect URI exceeds
	// OIDCMaxRedirectURIBytes (a Host header can reach the HTTP server's
	// 1 MB default; the row's size is bounded at the start instead) — a
	// 400 at the start, nothing written (add-oidc-state-store).
	ErrOIDCRedirectURI = errors.New("oidc redirect URI too long")
)

// The row's size bounds (add-oidc-state-store, design 6.7/6.8): the two
// persisted request-shaped values are cut at the seams that write them —
// the redirect URI refuses the start, the next path drops to the default
// (an attack value's peer) — so a row is a few kilobytes at most and the
// table at its cap a few megabytes.
const (
	// OIDCMaxRedirectURIBytes bounds the redirect URI a start accepts.
	OIDCMaxRedirectURIBytes = 2048
	// OIDCMaxNextBytes bounds the ?next= path kept for the landing.
	OIDCMaxNextBytes = 2048
)

// OIDCScopesDefault is the scope set the server requests when the
// config carries none (mirrors config.DefaultOIDCScopes; duplicated
// here so the auth package owns its wire behavior).
var OIDCScopesDefault = []string{"openid", "profile", "email"}

// OIDCStateCookie is the flow-correlation cookie (set at login start,
// required at the callback, httpOnly + SameSite=Lax, 10-minute life).
const OIDCStateCookie = "tor_oidc_state"

// The SSO login-session cookie now shares the browser session lane's
// __Host-session name (add-security-gates 8.8): set by the OIDC
// callback, accepted by the auth middleware and the hosted /mcp
// mount alongside Bearer credentials, cleared on logout. See cookie.go
// (HostSessionCookie / LegacySessionCookie) — the pre-cookie-mode name
// tor_session survives only as the legacy constant logout clears.

// OIDCConfig wires the provider (boot-time: issuer/client from config,
// nothing secret — the flow is PKCE-only by design).
type OIDCConfig struct {
	IssuerURL string
	ClientID  string
	Scopes    []string // empty = OIDCScopesDefault
	// AllowMissingEmailVerified opts into accepting userinfo responses
	// that OMIT the email_verified claim (fix round finding 2: the
	// default REFUSES a missing claim — a self-registering issuer that
	// never sends it must not be able to mint admin@corp.com onto an
	// account; an explicit false always refuses, knob or not). Set for
	// issuers known never to send the claim, with that trust explicit.
	AllowMissingEmailVerified bool
	// Provisioning is the compiled just-in-time policy (add-oidc-jit-
	// provisioning, design §2): the six keys resolved once at boot. It
	// rides the provider — the callback reaches it through the one
	// s.oidc field it already holds; no Server field is added. The zero
	// value is every provision off (today's law).
	Provisioning OIDCProvisioning
	// HTTPClient carries the outbound calls (nil = a default client
	// with the timeout below). Tests inject one pointed at the stub
	// issuer; production keeps the default.
	HTTPClient *http.Client
	// Timeout bounds each outbound call (0 = 10s).
	Timeout time.Duration
	// RequestTTL is how long a minted flow state stays redeemable
	// (0 = 10 minutes — the authorize round-trip budget).
	RequestTTL time.Duration
	Log        *slog.Logger
}

// OIDCDiscovery is the subset of the discovery document the flow needs.
type OIDCDiscovery struct {
	Issuer           string `json:"issuer"`
	AuthzEndpoint    string `json:"authorization_endpoint"`
	TokenEndpoint    string `json:"token_endpoint"`
	UserInfoEndpoint string `json:"userinfo_endpoint"`
}

// discoveryTTL: re-fetch the discovery doc at this cadence (JWKS-style
// key rotation windows make shorter pointless for our use — we hold no
// keys; endpoints move on provider re-config, 5 minutes notices).
const discoveryTTL = 5 * time.Minute

// maxPendingFlows bounds the GLOBAL state store (the lastUsedBound
// precedent: past the bound the sweep refuses NEW flows). The real
// distributed-DoS bound is per-IP (oidcPerIPFlows below); the global
// cap exists so a fleet of IPs cannot grow the store unboundedly. Both
// caps are counted on the table, across replicas, inside the start's
// one write (add-oidc-state-store).
const maxPendingFlows = 4096

// oidcPerIPFlows caps LIVE flows per client IP (fix round finding 6):
// a browser holds one, maybe two; 8 in flight from one IP is abuse.
// The 10/min login limiter bounds the mint RATE per IP; this bounds
// the CONCURRENT backlog per IP — together they make the global cap
// effectively unreachable (a distributed flood needs one IP to hold
// 9 before the store as a whole cares).
const oidcPerIPFlows = 8

// OIDCProvider is the RP: discovery cache + the database state store +
// the two exchanges. Safe for concurrent use. A provider without a store
// refuses StartLogin and Redeem with ErrOIDCStore — the unit seams that
// never touch the state (Discovery, the exchanges) keep working.
type OIDCProvider struct {
	cfg   OIDCConfig
	store *OIDCStateStore
	hc    *http.Client
	log   *slog.Logger

	mu     sync.Mutex
	disc   OIDCDiscovery
	discAt time.Time
}

// NewOIDCProvider builds the RP over the state store. The issuer shape
// was validated at config load; construction never fails. store may be
// nil for the seams that never touch the state (the unit tests of
// discovery and the exchanges); the two state calls refuse then.
func NewOIDCProvider(cfg OIDCConfig, store *OIDCStateStore) *OIDCProvider {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.RequestTTL <= 0 {
		cfg.RequestTTL = 10 * time.Minute
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = OIDCScopesDefault
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.Timeout}
	} else {
		// An injected client keeps its own transport but inherits the
		// timeout unless it set one (test stubs on httptest are fast;
		// the timeout still bounds a hung issuer).
		c := *cfg.HTTPClient
		if c.Timeout == 0 {
			c.Timeout = cfg.Timeout
		}
		cfg.HTTPClient = &c
	}
	// The outbound-redirect policy (fix round finding 5): discovery,
	// token and userinfo calls NEVER follow a redirect that changes
	// host or downgrades https→http — the token POST carries the
	// code_verifier and the userinfo call the access token, and a
	// redirecting endpoint must not shuttle those to another origin.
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
	return &OIDCProvider{cfg: cfg, store: store, hc: cfg.HTTPClient, log: cfg.Log}
}

// oidcRedirectPolicy is the outbound redirect law for every issuer
// call: same host, no scheme downgrade, at most 3 hops. A violation
// stops the chain and the caller fails with its own honest error.
func oidcRedirectPolicy(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return fmt.Errorf("oidc: more than 3 redirects from %s", via[0].URL)
	}
	first := via[0].URL
	if req.URL.Host != first.Host {
		return fmt.Errorf("oidc: refusing cross-host redirect %s → %s", first.Host, req.URL.Host)
	}
	if first.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("oidc: refusing scheme downgrade %s → %s for %s", first.Scheme, req.URL.Scheme, req.URL.Host)
	}
	return nil
}

// Config returns the effective provider config (scopes resolved).
func (p *OIDCProvider) Config() OIDCConfig { return p.cfg }

// wellKnownURL renders the discovery URL for the configured issuer per
// the OIDC Discovery spec: an issuer WITHOUT a path appends
// /.well-known/openid-configuration; an issuer WITH a path (Keycloak
// realms, Zitadel organizations) inserts the well-known segment
// between the host and the issuer path.
func wellKnownURL(issuer string) (string, error) {
	u, err := url.Parse(issuer)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("%w: issuer %q is not an absolute URL", ErrOIDCDiscovery, issuer)
	}
	if u.Path == "" || u.Path == "/" {
		return strings.TrimSuffix(issuer, "/") + "/.well-known/openid-configuration", nil
	}
	return u.Scheme + "://" + u.Host + "/.well-known/openid-configuration" + u.Path, nil
}

// Discovery returns the (cached) discovery document, validated: the
// doc's issuer MUST equal the configured issuer — a mismatch is
// discovery poisoning (a mis-issued document, a hostile mirror, a
// proxy rewrite) and the flow refuses before any redirect carries a
// client id to attacker-named endpoints.
func (p *OIDCProvider) Discovery(ctx context.Context) (OIDCDiscovery, error) {
	p.mu.Lock()
	if !p.discAt.IsZero() && Now().Sub(p.discAt) < discoveryTTL && p.disc.Issuer != "" {
		d := p.disc
		p.mu.Unlock()
		return d, nil
	}
	p.mu.Unlock()

	wk, err := wellKnownURL(p.cfg.IssuerURL)
	if err != nil {
		return OIDCDiscovery{}, err
	}
	d, err := p.fetchDiscovery(ctx, wk)
	if err != nil {
		return OIDCDiscovery{}, err
	}
	if d.Issuer != p.cfg.IssuerURL {
		return OIDCDiscovery{}, fmt.Errorf(
			"%w: the discovery document at %s names issuer %q but the server is configured for %q — refusing (issuer mismatch)",
			ErrOIDCDiscovery, wk, d.Issuer, p.cfg.IssuerURL)
	}
	for name, ep := range map[string]string{
		"authorization_endpoint": d.AuthzEndpoint,
		"token_endpoint":         d.TokenEndpoint,
	} {
		if err := validIssuerEndpoint(ep); err != nil {
			return OIDCDiscovery{}, fmt.Errorf("%w: discovery %s: %w", ErrOIDCDiscovery, name, err)
		}
	}
	if d.UserInfoEndpoint != "" { // optional in discovery, required by us
		if err := validIssuerEndpoint(d.UserInfoEndpoint); err != nil {
			return OIDCDiscovery{}, fmt.Errorf("%w: discovery userinfo_endpoint: %w", ErrOIDCDiscovery, err)
		}
	}
	p.mu.Lock()
	p.disc, p.discAt = d, Now()
	p.mu.Unlock()
	return d, nil
}

func (p *OIDCProvider) fetchDiscovery(ctx context.Context, wk string) (OIDCDiscovery, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wk, nil)
	if err != nil {
		return OIDCDiscovery{}, fmt.Errorf("%w: %w", ErrOIDCDiscovery, err)
	}
	resp, err := p.hc.Do(req)
	if err != nil {
		return OIDCDiscovery{}, fmt.Errorf("%w: %s unreachable: %w", ErrOIDCDiscovery, wk, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return OIDCDiscovery{}, fmt.Errorf("%w: %s answered %d", ErrOIDCDiscovery, wk, resp.StatusCode)
	}
	var d OIDCDiscovery
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	if err := dec.Decode(&d); err != nil {
		return OIDCDiscovery{}, fmt.Errorf("%w: %s carries no JSON document: %w", ErrOIDCDiscovery, wk, err)
	}
	return d, nil
}

// validIssuerEndpoint enforces the endpoint shape the flow dials:
// absolute https (http for loopback stubs), no fragment.
func validIssuerEndpoint(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("%q is not an absolute URL", raw)
	}
	loopback := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "https" && (u.Scheme != "http" || !loopback) {
		return fmt.Errorf("%q must be https", raw)
	}
	return nil
}

// randomURL is the flow-secret generator: n random bytes, base64url,
// no padding (the RFC 7636 verifier/unreserved alphabet family).
func randomURL(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("oidc: entropy: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// pkceChallenge derives the S256 challenge from a verifier.
func pkceChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// StartLogin mints one flow (state + PKCE verifier), stores it
// server-side, and returns the authorize URL to redirect the browser
// to. The state cookie is the CALLER's job (the handler sets it from
// State — the pairing is what the callback checks). ip is the client
// IP for the per-IP concurrency cap (fix round finding 6).
type OIDCLogin struct {
	AuthorizeURL string
	State        string
}

func (p *OIDCProvider) StartLogin(ctx context.Context, redirectURI, next, ip string) (OIDCLogin, error) {
	if p.store == nil {
		return OIDCLogin{}, fmt.Errorf("%w: no state store configured", ErrOIDCStore)
	}
	if len(redirectURI) > OIDCMaxRedirectURIBytes {
		return OIDCLogin{}, fmt.Errorf("%w: %d bytes, at most %d", ErrOIDCRedirectURI, len(redirectURI), OIDCMaxRedirectURIBytes)
	}
	d, err := p.Discovery(ctx)
	if err != nil {
		return OIDCLogin{}, err
	}
	state, err := randomURL(32)
	if err != nil {
		return OIDCLogin{}, err
	}
	verifier, err := randomURL(32) // 43 chars — inside RFC 7636's 43..128
	if err != nil {
		return OIDCLogin{}, err
	}

	// ONE write: the sweep of expired rows, the two live counts (the caps,
	// across replicas — exact under SQLite's write lock), the insert with
	// the verifier sealed. The store answers the cap that refused.
	now := Now()
	verdict, live, err := p.store.Put(ctx, OIDCFlowRecord{
		StateHash: OIDCStateDigest(state), Issuer: p.cfg.IssuerURL, RedirectURI: redirectURI,
		Verifier: verifier, NextPath: next, ClientIP: ip,
		CreatedAt: now.UnixMilli(), ExpiresAt: now.Add(p.cfg.RequestTTL).UnixMilli(),
	}, oidcPerIPFlows, maxPendingFlows)
	switch {
	case err != nil:
		return OIDCLogin{}, err
	case verdict == OIDCPutPerIPCap:
		return OIDCLogin{}, fmt.Errorf("%w: %d concurrent sign-ins from this client — finish or wait for one to expire (10-minute budget)", ErrOIDCBusy, live)
	case verdict == OIDCPutGlobalCap:
		return OIDCLogin{}, fmt.Errorf("%w: the server's sign-in budget is exhausted — retry shortly", ErrOIDCBusy)
	}

	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {p.cfg.ClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {strings.Join(p.cfg.Scopes, " ")},
		"state":                 {state},
		"code_challenge":        {pkceChallenge(verifier)},
		"code_challenge_method": {"S256"},
	}
	au, err := url.Parse(d.AuthzEndpoint)
	if err != nil {
		return OIDCLogin{}, fmt.Errorf("%w: authorization_endpoint %q: %w", ErrOIDCDiscovery, d.AuthzEndpoint, err)
	}
	au.RawQuery = q.Encode()
	return OIDCLogin{AuthorizeURL: au.String(), State: state}, nil
}

// OIDCIdentity is the mapped end-user (userinfo claims).
type OIDCIdentity struct {
	Sub            string
	Email          string
	EmailVerified  bool
	PreferredLogin string
	Name           string
	// Claims is the raw userinfo document (add-oidc-jit-provisioning):
	// the roles claim is read from it by name at the callback, through
	// OIDCProvisioning.Derive — the same pinned channel (userinfo over
	// the issuer's discovered endpoint) that carries the email trust.
	// The typed fields above stay the identity; nothing else of this
	// map is ever trusted as one.
	Claims map[string]any
	// Next is the sanitized ?next= path the consumed flow carried ("" =
	// default): Redeem answers it from the one read of the row, and the
	// handler re-runs it through oidcNext before the landing — a row is
	// data, not a verdict (add-oidc-state-store). userinfo never sets it.
	Next string
}

// Redeem consumes the flow state and completes the code exchange:
// stateParam (the redirect's ?state=) must equal cookieState (the
// httpOnly cookie the handler reads) and both must name a live,
// unconsumed flow. THE ORDER (add-oidc-state-store, design 3): the
// binding check; Take — the read, then the delete that IS the claim
// (exactly one caller wins; the loser is a replay); the expiry; the
// issuer (a row minted under another issuer refuses BEFORE any call to
// an issuer: the verifier never leaves for a foreign token endpoint);
// then the exchange with the row's OWN redirect URI and verifier — the
// OAuth law (the token request's redirect_uri equals the authorize
// request's) kept by the row, not rebuilt from the callback's request;
// then userinfo. The row is consumed whatever the verdict (single-use,
// even on failure).
func (p *OIDCProvider) Redeem(ctx context.Context, stateParam, cookieState, code string) (OIDCIdentity, error) {
	if p.store == nil {
		return OIDCIdentity{}, fmt.Errorf("%w: no state store configured", ErrOIDCStore)
	}
	if stateParam == "" || cookieState == "" || stateParam != cookieState {
		return OIDCIdentity{}, fmt.Errorf(
			"%w: the sign-in round-trip is not bound to this browser (state parameter and cookie must both be present and equal)", ErrOIDCState)
	}
	rec, claimed, err := p.store.Take(ctx, OIDCStateDigest(stateParam))
	if err != nil {
		if errors.Is(err, ErrOIDCSeal) {
			return OIDCIdentity{}, fmt.Errorf("%w: the state cannot be opened (sealed under another pepper, or altered); restart the sign-in: %w", ErrOIDCState, err)
		}
		return OIDCIdentity{}, err // ErrOIDCStore: the store's own class
	}
	if !claimed {
		return OIDCIdentity{}, fmt.Errorf("%w: unknown or already-used state (sign-ins are single-use; restart the sign-in)", ErrOIDCState)
	}
	if Now().After(time.UnixMilli(rec.ExpiresAt)) {
		return OIDCIdentity{}, fmt.Errorf("%w: the sign-in request expired (10-minute budget); restart it", ErrOIDCState)
	}
	if rec.Issuer != p.cfg.IssuerURL {
		return OIDCIdentity{}, fmt.Errorf("%w: the state was minted for another issuer; restart the sign-in", ErrOIDCState)
	}

	d, err := p.Discovery(ctx)
	if err != nil {
		return OIDCIdentity{}, err
	}
	access, err := p.exchange(ctx, d.TokenEndpoint, code, rec.RedirectURI, rec.Verifier)
	if err != nil {
		return OIDCIdentity{}, err
	}
	id, err := p.userinfo(ctx, d.UserInfoEndpoint, access)
	if err != nil {
		return OIDCIdentity{}, err
	}
	id.Next = rec.NextPath
	return id, nil
}

// exchange runs the authorization-code + PKCE redemption at the token
// endpoint (POST, form-encoded — RFC 6749 §4.1.3 + RFC 7636 §4.6).
func (p *OIDCProvider) exchange(ctx context.Context, tokenEndpoint, code, redirectURI, verifier string) (string, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {p.cfg.ClientID},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint,
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrOIDCExchange, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %s unreachable: %w", ErrOIDCExchange, tokenEndpoint, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: the issuer refused the code (status %d: %s) — the code, redirect_uri or PKCE verifier did not match", ErrOIDCExchange, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.AccessToken == "" {
		return "", fmt.Errorf("%w: token response carries no access_token", ErrOIDCExchange)
	}
	return tok.AccessToken, nil
}

// userinfo fetches the end-user claims with the fresh access token.
func (p *OIDCProvider) userinfo(ctx context.Context, endpoint, accessToken string) (OIDCIdentity, error) {
	if endpoint == "" {
		return OIDCIdentity{}, fmt.Errorf("%w: the issuer's discovery document names no userinfo_endpoint", ErrOIDCIdentity)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return OIDCIdentity{}, fmt.Errorf("%w: %w", ErrOIDCIdentity, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := p.hc.Do(req)
	if err != nil {
		return OIDCIdentity{}, fmt.Errorf("%w: %s unreachable: %w", ErrOIDCIdentity, endpoint, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return OIDCIdentity{}, fmt.Errorf("%w: userinfo answered %d", ErrOIDCIdentity, resp.StatusCode)
	}
	var u struct {
		Sub            string `json:"sub"`
		Email          string `json:"email"`
		EmailVerified  *bool  `json:"email_verified"`
		PreferredLogin string `json:"preferred_username"`
		Name           string `json:"name"`
	}
	if err := json.Unmarshal(body, &u); err != nil {
		return OIDCIdentity{}, fmt.Errorf("%w: userinfo carries no JSON: %w", ErrOIDCIdentity, err)
	}
	if u.Sub == "" {
		return OIDCIdentity{}, fmt.Errorf("%w: userinfo carries no subject claim", ErrOIDCIdentity)
	}
	// email_verified policy (fix round finding 2): an EXPLICIT false
	// always refuses; an ABSENT claim refuses UNLESS the deployment
	// opted in (AllowMissingEmailVerified) for a terse issuer — the
	// default assumes a self-registering IdP could omit the claim and
	// mint any address onto any account.
	verified := false
	if u.EmailVerified != nil {
		verified = *u.EmailVerified
	} else if p.cfg.AllowMissingEmailVerified {
		verified = true
	}
	// The raw document beside the typed identity (the roles claim's
	// home): the typed decode above already proved the body is JSON.
	var claims map[string]any
	if err := json.Unmarshal(body, &claims); err != nil {
		return OIDCIdentity{}, fmt.Errorf("%w: userinfo carries no JSON object: %w", ErrOIDCIdentity, err)
	}
	return OIDCIdentity{Sub: u.Sub, Email: strings.TrimSpace(strings.ToLower(u.Email)),
		EmailVerified: verified, PreferredLogin: u.PreferredLogin, Name: u.Name,
		Claims: claims}, nil
}
