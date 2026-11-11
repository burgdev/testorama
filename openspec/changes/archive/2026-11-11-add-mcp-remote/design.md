# Design — add-mcp-remote slice 2 (OIDC bearer on /mcp)

Slice-1 decisions (the mount owns auth via the middleware probe; in-process
tool execution; stateful sessions; rate buckets) live in the archived
design.md and are UNCHANGED. This file designs the resource-server lane.

## D1 — The middleware is still the only resolution point

The OIDC bearer lane is a new credential KIND in
`MiddlewareConfig.OIDCBearer` (`*auth.OIDCResourceServer`), resolved LAST
in `resolvePrincipal` (after admin → session → key lanes; a JWT never
collides with `tor_`-shaped tokens, but the local lanes are cheaper and
network-free). Both existing consumers of resolution inherit the lane
unchanged:

- the /mcp mount's probe (`mcpAuthorize`) re-enters the middleware, so the
  pre-handshake gate accepts OIDC bearers with no mount code;
- every `tools/call` self-round-trip re-enters the middleware with the
  caller's original Bearer (the JWT), so per-call re-validation is the
  JWT's own (JWKS is cached; a rotated-out key fails the NEXT request —
  revocation semantics are the token's, plus the user-side checks below).

Consequence (deliberate, recorded): the lane is accepted server-wide, not
only under /mcp — the audience names the SERVER, and a second,
mount-private resolution path is exactly what slice-1 design D1 refused.
The /mcp endpoint is the motivating consumer and the documented surface.

Review-round addendum (M11, recorded): the embedded report viewer's own
guard resolves the admin/session/key lanes only — an OIDC bearer fails
closed there (401). Secure by omission; widening the viewer guard is a
viewer-lane change, not this one. Documented in the how-to.

## D2 — Validation: local JWT first, introspection only for opaque tokens

- **JWT-shaped** (three dot-separated non-empty segments, header parses):
  local validation ONLY. Header: `alg` must be in the asymmetric allowlist
  (RS256/384/512, PS256/384/512, ES256/384/512, EdDSA) — `none`, HMAC
  (HS*) and anything unknown refuse; `kid` required; `crit` non-empty
  refuses (no extensions are implemented); `typ` ignored (JWT / at+jwt /
  absent all fine). Claims: `iss` must equal the configured issuer
  (exact); `aud` (string or array) must contain the configured audience;
  `sub` required; `exp` required and honored with an explicit 60s leeway
  (`OIDCRSDefaultLeeway`); `nbf` honored with the same leeway when
  present. Signature verified with stdlib crypto (no JWT/JWKS library —
  the house "no vendored heavyweight" law): RSA PKCS#1v15, RSA-PSS,
  ECDSA (raw r||s), Ed25519; the key's kty/crv must match the alg family
  (cross-family confusion refuses).
- **Opaque** (no dots): RFC 7662 introspection at the issuer's
  `introspection_endpoint`, ONLY when a client id is configured (public
  client — `client_id` as a form parameter, no secret exists anywhere by
  law). `active=true` + `sub` + `aud` (containing ours; required — the
  conservative mirror of the JWT lane) + `iss` checked when present;
  `exp` respected when present. No positive cache: introspection runs
  per validation, so issuer-side revocation is immediate (documented
  tradeoff; the JWT lane is the primary path).
- **Never ours**: a `tor_`-shaped token (ValidTokenFormat) is refused
  without any outbound call — an internal credential must never cross to
  the issuer. A JWT-shaped token that fails local validation is NEVER
  retried at introspection (a dotted token is a JWT attempt; falling
  back would blur the validation story for no gain).

Review-round addenda: the JWT router is ANY-dot (M5) — every bearer
containing a dot validates locally, with the exact three-non-empty-
segment compact-JWS shape enforced inside validateJWT; opaque means no
dots, matching the documented contract. A published JWK's parameters
bind it (M7): a stated alg must equal the token header's alg, and a
key_ops without verify is never used. email/email_verified parse
tolerantly but fail closed (M8): stringified booleans verify; shapes
the lane cannot understand are absent/unverified and never bootstrap.
FAILED introspections (transport-shaped) negatively cache the token
hash for 30s (M3) — authoritative active:false verdicts never cache.

## D3 — Discovery + JWKS with rotation

Discovery (`/.well-known/openid-configuration`, issuer-path form for
Keycloak realms — same `wellKnownURL` helper as the login plane) is
fetched from the configured issuer, cached 5 minutes, and its `issuer`
MUST equal the configured issuer (the poisoning guard — a lying discovery
document refuses before any key or token material flows). `jwks_uri` (and
`introspection_endpoint`, when used) must be absolute https — http allowed
only on loopback hosts (the login-plane endpoint law).

JWKS: cached 5 minutes keyed by kid (RSA `n`/`e`, EC `crv`/`x`/`y`, OKP
Ed25519 `x`; `use=enc` keys skipped). An unknown `kid` triggers ONE forced
refresh, process-wide rate-limited to one per 30s (rotation windows are
minutes, not milliseconds; the pre-auth per-IP bucket already bounds
request rate). Still-unknown kid after refresh → refuse. Rotation
mid-session therefore works: the issuer publishes a new kid, the next
token's miss forces the refresh, validation proceeds. Rotation LATENCY
for retired keys is the cache TTL (≤5 minutes) — operators overlap
retired keys for at least that window (M9 doc truth).

Review-round addenda (M3/M10): the failure path is budgeted like the
success path — a FAILED discovery or JWKS fetch arms a 30-second hold
during which the lane does not dial again (a warm cache serves its last
good value stale — stale-while-error — a cold one fails fast), so an
issuer outage never amplifies inbound token traffic into outbound
fetches. Endpoint schemes must be at least as strong as the configured
issuer's (validRSEndpoint, M10): an https issuer never names an http
endpoint, loopback included; the login plane keeps the shared base law
(mirror queued for its own lane).

## D4 — Identity mapping: the SSO flow's laws, unchanged

The validated identity `(iss, sub, email, email_verified)` maps through
the SAME seams the SSO callback uses — no new table, no new rule:

1. `(issuer, sub)` binding (`oidc_identities`) decides first — once
   bound, ALWAYS bound, so a changed-email token can never remap onto a
   different account;
2. first sight bootstraps through a VERIFIED email onto an EXISTING user
   (`GetUserByEmail` — fails closed on duplicates); unverified/absent
   email without a binding refuses (401, no account oracle);
3. the resolved user goes through `UserStore.PrincipalFor` — disabled or
   deleted users resolve to nothing (401), and every request re-maps, so
   disabling the account (or changing roles/org) takes effect on the
   NEXT request.

Review-round addendum (M6): the bootstrap guards mirror the login
callback and harden past it — a DISABLED matched account is never
adopted (no binding is written), and an account that already holds ANY
subject binding at the same issuer is never adopted by a SECOND subject
(the re-issued-email account-adoption hole; the bootstrap is
first-subject-only per issuer — re-binding is an operator action). The
link audit-row gap stays D4's recorded limitation below, unchanged.

The bootstrap link is logged (issuer, sub, login) — the middleware owns
no audit recorder; the identity-link audit row remains the SSO login
flow's. Recorded limitation, accepted for slice 2.

## D5 — Failure shapes

- Missing token (RS configured or not): the middleware's existing 401 +
  `WWW-Authenticate: Bearer realm="testorama"` — slice 1's mirrored
  shape, unchanged.
- Present-but-invalid token with the RS configured: 401 +
  `WWW-Authenticate: Bearer realm="testorama", error="invalid_token",
  error_description="…"` (RFC 6750) — the /mcp mount replays it
  byte-for-byte like every other middleware verdict; bodies stay the
  API's JSON envelope (never HTML). Protocol-level failures after the
  gate stay JSON-RPC errors from the transport.
- RS unconfigured: byte-identical pre-slice-2 behavior (pinned: the
  loopback/demo none-mode posture stays open).

## D6 — Config

Boot-time only (restart applies), TOML `auth.mcp_oidc_*` + env
`TESTORAMA_MCP_OIDC_*`, file < env, validated on the MERGED view:

- `mcp_oidc_issuer_url` + `mcp_oidc_audience`: both-or-neither; issuer
  shape = the login-plane law (absolute https, http only on loopback, no
  query/fragment); audience non-empty, no whitespace.
- `mcp_oidc_client_id`: optional; non-empty when set; turns on the
  introspection fallback.
- auth.mode none + any mcp_oidc knob set → boot fails loudly (the
  login-plane OIDC law: there is no user plane to map onto).

No leeway knob: the clock-skew tolerance is the explicit constant
`auth.OIDCRSDefaultLeeway` (60s), documented in the how-to — a knob
invites weakening a security margin for no operational gain.

## D7 — Scope (explicitly out)

No OAuth authorize/token endpoints of our own, no RFC 9728
`oauth-protected-resource` metadata document (the 401 challenges stay
RFC 6750 — honest, and MCP clients accept a plain Bearer challenge; the
metadata document is a follow-up if a client needs it), no new
permission model, no web UI, no migration.
