# mcp Specification

## Purpose

The MCP tool server and its auth lanes: OIDC single sign-on, session and bearer credentials, local rotation-aware token validation, and identity mapped onto existing users.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `mcp-server` — 7 requirements — the MCP tool server, OIDC lanes, token validation
## Requirements
### Requirement: MCP tool server
`testo mcp` SHALL expose the query, triage, and report-data surfaces as typed MCP tools
over stdio, authenticated with the existing API key scope model, enabling LLM agents to
investigate and act on test failures without parsing CLI text or raw HTTP. The defect
tools SHALL include custom-pattern list and create (the tier-0 authoring surface:
`list_custom_patterns` reads a project's routing rules with their match counters;
`create_custom_pattern` authors one under the same 2×2, dedup and breadth-confirm laws
as the REST surface, defects:write).

#### Scenario: Agent investigates a failure
- **WHEN** an LLM agent calls the MCP tools to list failed test runs, get results with
  steps and messages, and search for correlated defects
- **THEN** it receives structured JSON per tool call, scoped to the key's projects

#### Scenario: Agent takes action
- **WHEN** an agent calls mute_case with a reason and duration
- **THEN** the mute is created via the triage API (same path as the web UI) with an
  audit row attributing the action

#### Scenario: Agent authors a routing rule
- **WHEN** an agent calls create_custom_pattern with a regex pair and a target defect
- **THEN** the tier-0 rule lands through the same audited path as the web editor
  (preview guard included: a >10% breadth refusal names the numbers until the caller
  confirms), and list_custom_patterns answers it back with mode, auto-merge and the
  match counters

### Requirement: OIDC single sign-on on the login plane
The server SHALL offer an opt-in OIDC single sign-on flow (authorization
code + PKCE S256, public client — no client secret exists) on the login
plane when, and only when, an issuer and client id are configured
(`auth.oidc_issuer_url` / `auth.oidc_client_id` / `auth.oidc_scopes`, env
or TOML; validated loudly at boot; OFF by default and inert surfaces stay
honest about being off). The flow SHALL reuse the existing session
machinery — the minted session is an ordinary login session — and map the
issuer-verified email onto an EXISTING user account, or — only while
`auth.oidc_auto_create_users` is on — create one as the auth-tenancy
spec's just-in-time requirement states, refusing duplicate, disabled, or
explicitly-unverified identities without an account oracle. The flow's
state — the PKCE verifier, the redirect URI, the next path, the issuer
— SHALL live in the database, never in a replica's memory, as the
auth-tenancy spec's sign-in-state requirement states: any replica
redeems a flow another replica started, and a replay is refused on any
replica.

THE LOGIN DOOR'S SENTENCE FOR THE ONE REFUSAL SHAPE SHALL BE TRUE UNDER
EVERY CAUSE THAT LANDS IT (fix-error-copy-by-kind-everywhere). `no-account`
covers, under either auto-creation setting, a sign-in refused by the
required-claim gate (a new or a bound subject), a duplicate email, a
disabled account (found by its verified email or already bound), and an
email lookup or a creation that failed closed; a sign-in whose verified email no
account carries while auto-creation is off; and, while it is on, a login
that cannot be derived or is taken and the empty install — the cause in
the server log, never in the browser. The sentence SHALL read "No
Testorama account is available for your single sign-on identity. Ask an
admin." and SHALL NOT tell the reader an account is missing where an
instance creates accounts itself, nor send the reader to have one
created. The unverified or absent email claim is its own slug
(`email-unverified`, refused before any lookup, auto-creation on or
off) with its own sentence; no new slug is owed and the map SHALL hold
exactly the server's five slugs.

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
  honest reason), no session is minted, and the state is single-use —
  consumed by deletion at the callback, so a replay is refused on any
  replica

#### Scenario: Discovery poisoning is refused
- **WHEN** the issuer's discovery document names a different issuer
  than configured
- **THEN** the flow refuses before any redirect carries the client id,
  with the mismatch named

#### Scenario: Identity maps through the binding, onto an existing account or a just-in-time one
- **WHEN** the issuer's userinfo returns a verified email
- **THEN** the flow mints a login session for the user with that email
  (case-insensitive, canonical lowercased storage) when one exists; with
  just-in-time creation off (the default) an unknown identity mints
  nothing; with it on an unknown identity creates its account as the
  auth-tenancy spec states; an unverified identity mints nothing either
  way; every refusal lands with an honest reason — scopes and standing
  filters stay in the existing admin surface, and so do roles, except
  the org role the operator's role map applies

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

#### Scenario: Just-in-time creation is off by default
- **WHEN** the server boots without `auth.oidc_auto_create_users` and a
  subject with a verified email no account carries signs in
- **THEN** no account is created and no binding is written; the browser
  lands with reason `no-account` — the law before this change, unchanged

#### Scenario: The reader refused by the one shape reads one honest sentence
- **WHEN** the callback refuses a sign-in for any cause that lands
  `no-account`, auto-creation on or off
- **THEN** the login door renders "No Testorama account is available for
  your single sign-on identity. Ask an admin." and no "Ask an admin to
  create one"; with the old text back the pin fails

#### Scenario: The unverified email keeps its own sentence
- **WHEN** the callback refuses with `email-unverified`
- **THEN** the login door renders "The issuer reports your email as
  unverified. Verify it there, then sign in again." — never the
  `no-account` sentence; the map's keys are exactly `state`, `exchange`,
  `no-account`, `email-unverified` and `idp`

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

### Requirement: The hosted MCP endpoint's sessions live in the database
The hosted `/mcp` endpoint's transport sessions SHALL live in the database (the table `mcp_sessions`), one row per session, keyed by the SHA-256 digest of the session id: the id itself SHALL NOT be stored, and the row SHALL hold nothing but that digest, the created time and the last-seen time — no credential, no principal, no scope, no tenant. A session carries no authority of its own: every `/mcp` request is authenticated by the mount from its own credential BEFORE the session is read, and every tool call runs as that credential, so a session presented with another credential acts as that credential and nothing more. The session id SHALL be `mcp-session-` followed by 32 bytes of cryptographic randomness (base64url, 256 bits), minted by the store; only the initialize writes a row: a `GET /mcp` carrying no session id mints nothing; an id of any other shape SHALL be refused before any read. A replica SHALL honour a session another replica minted, and no replica SHALL keep a session in memory as a fallback: a transport built without the store SHALL refuse every session rather than validate from memory.

A session SHALL end by the client's `DELETE /mcp`, which deletes its row from any replica, so the ended id is refused with 404 on every replica — indistinguishable from an id that was never issued, since no tombstone is kept. A session SHALL end by idleness too: one unused for the idle TTL (thirty minutes, compiled — the same TTL on which each replica sweeps its own transport memory) SHALL be refused with 404 and its row removed when next presented, whether or not a sweep has run since. Its last-seen time SHALL advance at most once per sixth of the TTL per session, through a detached best-effort write — one indexed read is all a message costs otherwise. Expired rows SHALL be removed by the next session mint, in the same write and in bounded batches; no periodic job exists for them. The store SHALL run behind the transport's session-id seam (mcp-go's `SessionIdManager`, chosen per request by its resolver): a request-bound mint, read or termination touches the database, while the transport's own memory sweep — which asks with no request — SHALL delete no row, so a replica never ends a session that is live on another. The store's failures SHALL fail closed and be logged: a failed mint issues no session id (the transport's session-less answer, an error in the log), a failed read refuses the session, a failed termination is a 500; the session id value SHALL never reach the logs.

#### Scenario: A session minted on one replica is served on another
- **WHEN** a client initializes against one replica and sends its next message, carrying the issued session id, to another replica over the same database
- **THEN** the second replica serves it — the tool list, a tool call under the presenting credential, an open listening stream — without re-initializing, and no replica holds the session in memory as the authority for that answer

#### Scenario: A terminated session is refused on every replica
- **WHEN** a client sends `DELETE /mcp` for its session to one replica and then presents that session id to any replica
- **THEN** the delete answers 2xx, the row is gone, and every later message with that id is refused with 404 — the same 404 as an id that was never issued

#### Scenario: An expired session is refused and removed
- **WHEN** a session idle for longer than the TTL is presented to any replica
- **THEN** it is refused with 404 and its row is removed by that presentation (a detached best-effort delete), whether or not a mint has swept since; a session kept in use is not expired, its last-seen time having advanced at most once per sixth of the TTL

#### Scenario: The row is a digest and two timestamps
- **WHEN** a session has been minted and the table is read with plain SQL
- **THEN** the row's key is the 64-hex SHA-256 of the session id the client carries, never the id; the row has exactly the three columns (the digest, the created time, the last-seen time); and a thousand mints issue a thousand distinct ids, each `mcp-session-` plus 43 base64url characters

#### Scenario: The gate order holds
- **WHEN** a request reaches `/mcp` without a valid credential, or from a drained pre-auth bucket, carrying a well-formed session id
- **THEN** the auth middleware's own response (401, 400, 429) is replayed as before and the session store is never read; the limiter's verdict precedes the session read likewise

#### Scenario: A replica's own memory sweep ends no live session
- **WHEN** a session was minted on one replica, that replica has not seen it for longer than the TTL, and the session is in use on another replica
- **THEN** the first replica's transport sweep frees its own memory for the session and the session still validates on the other replica: the sweep asks the store with no request and deletes nothing

#### Scenario: The sweep rides the next mint
- **WHEN** rows of sessions nobody presented again are past the TTL and a client initializes on any replica
- **THEN** that mint's one write removes a bounded batch of them before it adds its own; the table never grows with a deployment's mints, and no periodic job exists for it

#### Scenario: A store failure fails closed
- **WHEN** the database refuses the store's write at a mint, its read at a message, or its delete at a termination
- **THEN** the mint issues no session id (the transport answers without one and the next message is refused 400), the message is refused 404, the termination is a 500 with the row kept for a retry; each failure is logged at error level and no session is honoured from memory

#### Scenario: The session id never reaches the logs
- **WHEN** a session is minted, served, terminated, expired, swept by a replica's own transport sweep or the store fails
- **THEN** no log line carries the session id value — its digest may appear — and the boot line names the session store as the database

#### Scenario: The standing hosted-endpoint pins hold
- **WHEN** the hosted endpoint's standing pins run — the handshake and tool list, the caller's scopes enforced per call, revocation immediate, the per-session and pre-auth rate buckets and their order, the session-header pin, the cookie and bearer lanes
- **THEN** each is green unchanged: the store moves where a session id validates and changes no answer, scope or order

#### Scenario: A detached write survives the request's cancellation
- **WHEN** a validate schedules a detached write (a touch past a sixth of
  the TTL, or an expired row's delete) on a request context, the single
  writer is held so the write cannot complete inside the request's
  lifetime, the request's context is cancelled right after the call, and
  the writer is then released
- **THEN** the write still lands on the store's own background context —
  the row's last-seen advances, the expired row is removed: a detached
  write runs on a context the request cannot cancel; with the request's
  context threaded into the detached write the write resumes only after
  the release, fails on the cancelled context and the row is left
  unadvanced (red at both writes, deterministically — the held writer
  leaves no race window), while every standing detached-write pin stays
  green under the same threading — which is why the pin exists; a source
  read holds the shape beside it: no function literal a validate hands
  to the store's detach names the request's context variable, so the
  threading restored reds that read too, naming the literal; the
  construction that makes the request's context unreachable by type —
  the detach accepting a function that takes no context, the two writes
  built by methods of the digest alone — is ruled in the change and
  lands when product code moves, the source read updated with it in the
  same change
  (`fix-test-mechanics-batch-10`, `internal/mcp`,
  `TestMCPSessionStoreDetachedWritesCarryNoRequestValues`)

