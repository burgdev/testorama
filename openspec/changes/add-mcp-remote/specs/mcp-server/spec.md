# mcp-server Specification (delta) — OIDC bearer authentication

## ADDED Requirements

### Requirement: OIDC bearer tokens as credentials (resource-server lane)
The server SHALL accept access tokens from an operator-configured OIDC
issuer as Bearer credentials when, and only when, issuer AND audience are
configured (`auth.mcp_oidc_issuer_url` / `auth.mcp_oidc_audience`, env
`TESTORAMA_MCP_OIDC_ISSUER_URL` / `TESTORAMA_MCP_OIDC_AUDIENCE`; optional
`auth.mcp_oidc_client_id` enabling opaque-token introspection). The lane
SHALL resolve through the auth middleware — the single enforcement point —
after the existing credential lanes, and every tools/call SHALL
re-validate through the same middleware with the caller's original Bearer.

#### Scenario: A valid JWT authenticates the MCP handshake
- **WHEN** the resource server is configured and /mcp carries a JWT
  signed by the issuer's published key with the configured issuer,
  audience, subject and non-expired timestamps (60s clock-skew leeway)
- **THEN** the pre-handshake gate resolves the caller and the MCP
  initialize handshake proceeds (JSON-RPC), with tool calls executing as
  the mapped user's principal

#### Scenario: Unconfigured keeps today's posture
- **WHEN** no mcp_oidc knobs are set
- **THEN** resolution, failure shapes and the loopback/demo none-mode
  open endpoint are byte-identical to pre-slice-2 behavior (pinned by
  test)

#### Scenario: Missing or invalid token with the lane configured
- **WHEN** a request carries no credential, or a token that fails
  validation (bad signature, wrong issuer or audience, expired beyond
  the leeway, refused algorithm, unknown key id, inactive introspection)
- **THEN** the answer is 401 with `WWW-Authenticate` (RFC 6750; the
  invalid-token shape carries `error="invalid_token"`) and the API's JSON
  error envelope — never an HTML page; on /mcp this is the middleware's
  mirrored response, and protocol-level failures past the gate stay
  JSON-RPC errors

### Requirement: Token validation is local, asymmetric and rotation-aware
JWT validation SHALL use the issuer's discovery document (fetched from
the configured issuer, whose `issuer` claim MUST equal the configured
issuer — a lying discovery document refuses) and JWKS (kid-keyed cache
with a forced refresh on unknown kid, rate-limited process-wide; an
asymmetric-algorithm allowlist with `none` and HMAC refused; `crit`
extensions refused; kty/crv family matching). Opaque tokens SHALL be
validated only via RFC 7662 introspection when a client id is configured
(active + issuer + audience + subject checks mirroring the JWT lane).
Testorama-shaped (`tor_`) tokens SHALL never be sent to the issuer.

#### Scenario: JWKS rotation mid-session
- **WHEN** the issuer rotates its signing key and a token arrives with
  the new kid
- **THEN** the unknown-kid forced refresh fetches the new JWKS and the
  token validates; a kid still unknown after refresh refuses

#### Scenario: alg=none or a symmetric algorithm
- **WHEN** a token header names `none`, an HMAC family algorithm, or any
  unlisted algorithm
- **THEN** validation refuses before any key lookup

#### Scenario: Published JWK parameters are honored
- **WHEN** a token names PS256 while its key id resolves to a JWK
  published with alg RS256 — or the JWK's key_ops lacks verify
- **THEN** validation refuses (or the key is skipped): a published
  algorithm binds its key; keys are for verification only when
  key_ops says so (or is absent)

#### Scenario: Dotted bearers are JWT attempts
- **WHEN** any bearer containing a dot arrives (two segments, four
  segments, empty segments — not a three-segment compact JWS) with the
  introspection fallback configured
- **THEN** it refuses in LOCAL validation with zero outbound traffic —
  a dotted token is never introspected (opaque = no dots)

#### Scenario: Endpoint schemes are at least as strong as the issuer's
- **WHEN** a discovery document from an https-configured issuer names
  an http jwks_uri or introspection_endpoint (loopback included)
- **THEN** validation refuses before any key or token material flows

#### Scenario: Issuer outage with a warm cache
- **WHEN** the discovery or JWKS cache has lapsed and the issuer's
  endpoint errors
- **THEN** the last good document/keys are served stale (stale-while-
  error) for known key ids, no further dial happens inside the
  30-second failure budget, and a cold cache fails fast — inbound
  token traffic never amplifies into outbound fetches

#### Scenario: Opaque token repeated during an issuer outage
- **WHEN** an opaque token's introspection fails transport-style and
  the same token is presented again within the failure budget
- **THEN** it is refused without another outbound call (a short
  per-token-hash negative cache); an issuer's authoritative
  active:false verdict is never cached as a failure

#### Scenario: Tolerant claims, closed failures
- **WHEN** email_verified arrives as the string "true" (an IdP that
  stringifies booleans), or email arrives as a non-string
- **THEN** the stringified true verifies exactly like a boolean true,
  while the non-string email counts as absent — no shape the lane
  cannot understand ever bootstraps an account

### Requirement: Identity maps onto existing users — no new permission model
A validated token SHALL map through the `(issuer, sub)` binding the SSO
login flow maintains (first sight bootstraps through a verified email
onto an EXISTING user; duplicate emails fail closed; unverified or absent
email without a binding refuses with no account oracle) and resolve to
the user's ordinary principal — org membership, per-project roles,
standing filters. Disabled or deleted users SHALL resolve to nothing,
effective on the next request.

#### Scenario: Cross-org replay is refused
- **WHEN** a token mapping to an org-A user addresses an org-B project
- **THEN** the answer is the byte-identical no-leak 404 — a token for
  org A never reads org B

#### Scenario: Scope parity with PATs
- **WHEN** a mapped user's principal lacks a scope a tool's route
  requires
- **THEN** the tool call fails with the API's own 403 missing-scope
  shape — exactly as the same user's PAT would

#### Scenario: Re-issued email cannot adopt a bound account
- **WHEN** a NEW subject at the issuer presents a verified email owned
  by an account that already holds another subject binding at that
  issuer (offboarded employee, recycled address)
- **THEN** no second binding is written and the token refuses — the
  bootstrap is first-subject-only per issuer; re-binding is an operator
  action

#### Scenario: Disabled accounts are never adopted
- **WHEN** a verified email matches an existing but DISABLED account
  with no binding for the token's subject
- **THEN** the bootstrap refuses and leaves no binding behind

#### Scenario: The report viewer takes no OIDC bearers (recorded deviation)
- **WHEN** an OIDC bearer addresses an embedded report-viewer URL
- **THEN** the viewer's guard answers 401 (fail closed) — it resolves
  the admin/session/key lanes only; viewer links need a PAT, a session
  or the admin token. Secure by omission, recorded against D1's
  server-wide claim

### Requirement: The configuration fails loudly and only boots ready
The mcp_oidc knobs SHALL validate at boot on the merged (file + env)
view: issuer and audience both-or-neither; issuer an absolute https URL
(http only on loopback, no query/fragment); audience a non-empty
whitespace-free string; a non-empty client id when set; and auth.mode
none SHALL refuse (no user plane to map onto). The knobs are boot-time:
restart applies.

#### Scenario: Partial or impossible configuration
- **WHEN** only the issuer, or only the audience, is set — or the issuer
  is malformed, or auth mode is none
- **THEN** boot fails naming the knob(s) — never a silently dead lane
