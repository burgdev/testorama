# mcp-server Specification (delta)

## ADDED Requirements

### Requirement: OIDC single sign-on on the login plane
The server SHALL offer an opt-in OIDC single sign-on flow (authorization
code + PKCE S256, public client — no client secret exists) on the login
plane when, and only when, an issuer and client id are configured
(`auth.oidc_issuer_url` / `auth.oidc_client_id` / `auth.oidc_scopes`, env
or TOML; validated loudly at boot; OFF by default and inert surfaces stay
honest about being off). The flow SHALL reuse the existing session
machinery — the minted session is an ordinary login session — and map the
issuer-verified email onto an EXISTING user account, refusing unknown,
disabled, or explicitly-unverified identities without an account oracle.

#### Scenario: Operator wires an issuer
- **WHEN** the server boots with issuer + client id set (auth mode keys
  or single-admin)
- **THEN** the login door shows the single sign-on option, and the flow
  endpoints are live (start, callback, claim), sharing the login plane's
  per-IP rate cap with password login

#### Scenario: A partial or impossible configuration fails at boot
- **WHEN** only one of issuer/client is set, the issuer is not an
  https URL (http loopback excepted) or carries a query/fragment, the
  scope set lacks openid, or auth mode is none
- **THEN** boot fails loudly naming the knob(s) — never a silent dead
  door

#### Scenario: State fixation and replay are refused
- **WHEN** a callback arrives whose state parameter does not equal the
  httpOnly tor_oidc_state cookie and a live, unconsumed server-side
  flow
- **THEN** the flow refuses (browser lands on the login door with an
  honest reason), no session is minted, and the state is single-use

#### Scenario: Discovery poisoning is refused
- **WHEN** the issuer's discovery document names a different issuer
  than configured
- **THEN** the flow refuses before any redirect carries the client id,
  with the mismatch named

#### Scenario: Identity maps onto existing accounts only
- **WHEN** the issuer's userinfo returns a verified email
- **THEN** the flow mints a login session for the user with that email
  (case-insensitive, canonical lowercased storage); unknown or unverified
  identities mint nothing and land with honest reasons — roles, scopes
  and standing filters stay in the existing admin surface

#### Scenario: Emails are unique identity keys (fix round)
- **WHEN** an admin creates or updates a user with an email another
  account already carries (any case shape)
- **THEN** the write refuses with 409 — the existing account wins, never
  a silent second mapping; legacy duplicate rows (if any survive the
  migration) fail CLOSED: the lookup resolves to NO account, never an
  arbitrary one

#### Scenario: The subject binding survives IdP email changes (fix round)
- **WHEN** an SSO subject that already logged in once presents a
  DIFFERENT email at a later login (changed at the issuer, e.g. an
  admin's address)
- **THEN** the sign-in still maps onto the account bound at first
  login — the (issuer, sub) binding decides, the email claim does not

#### Scenario: A missing verified claim refuses by default (fix round)
- **WHEN** userinfo omits the email_verified claim and the deployment
  did not opt in (oidc_allow_missing_email_verified, default false)
- **THEN** the bootstrap mapping refuses (an explicit false refuses
  always, opt-in or not)

### Requirement: Session-cookie lane on the hosted MCP endpoint
The hosted `/mcp` endpoint SHALL accept the OIDC session cookie
(`tor_session`, httpOnly, SameSite=Lax) as a credential alongside
Authorization Bearer credentials, ONLY while OIDC single sign-on is
configured, resolving it through the same auth middleware per request so
expiry, revocation and disabled accounts fail the next request.

#### Scenario: The fallback matrix
- **WHEN** a client presents an Authorization Bearer credential (PAT,
  API key or session token) to `/mcp`
- **THEN** it authenticates with OIDC off AND on — Bearer credentials
  never depend on OIDC

- **WHEN** a client presents the session cookie to `/mcp`
- **THEN** it authenticates only with OIDC on; with OIDC off even a
  genuine session token in the cookie stays 401 (the lane is opt-in)

- **WHEN** a client presents no credential
- **THEN** the response keeps the API's own 401 + WWW-Authenticate
  contract, unchanged

#### Scenario: Expired session behind the cookie
- **WHEN** the session carried by the cookie expires or is revoked
- **THEN** the NEXT `/mcp` request fails with 401, exactly like the
  header lane
