# mcp Specification (delta)

## MODIFIED Requirements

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
