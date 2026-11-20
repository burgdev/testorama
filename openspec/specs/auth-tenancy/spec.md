# auth-tenancy Specification

## Purpose
TBD - created by archiving change add-auth-config. Update Purpose after archive.
## Requirements

### Requirement: Project-scoped API keys
Keys SHALL carry resource:action scopes and a pinned API version, be stored hashed, and be
revocable with immediate effect.

#### Scenario: Scoped key rejected
- **WHEN** a key with results:write read:* calls an admin endpoint
- **THEN** the request is denied with 403 naming the missing scope


### Requirement: Single middleware enforcement
Every request SHALL resolve (principal, project, action) in one middleware before handlers;
handlers never scope-check themselves.

#### Scenario: Cross-project access
- **WHEN** a key scoped to project A queries project B
- **THEN** the response is 404-without-existence-leak semantics (no cross-project data)


### Requirement: Roles as per-project scope bundles
Users SHALL hold one of five roles per project — viewer, editor,
maintainer, admin, service — assigned directly or through group
membership, with the effective role set being the union of the user's
groups' roles and the user's direct role. Roles SHALL expand to
resource:action scope bundles enforced by the single auth middleware;
the service role (machine principals) SHALL carry narrow write scopes
plus `uploads:read` (the CI lane's batch-status poll) and no read
wildcard. The project-admin role's wildcard SHALL be bounded by the
assignment: it SHALL cover project routes within the assigned projects
and SHALL NOT open the no-project admin plane (only the global-admin
flag or an unrestricted key opens it).

#### Scenario: Editor through a group
- **WHEN** a user's group holds the editor role in project alpha and the user has no direct role
- **THEN** the user's requests in alpha carry the editor bundle (reads, triage writes, personal filter saves)
- **AND** requests in any project without an assignment answer 404 without existence leak

#### Scenario: Union of lanes
- **WHEN** a user is viewer via a group AND maintainer by direct assignment in the same project
- **THEN** the effective access is the union (maintainer ⊇ viewer) with the maintainer's project-settings writes

#### Scenario: Role-less user sees nothing
- **WHEN** a user has no assignment in any project and no global-admin flag
- **THEN** their empty project list means no access — never all projects

#### Scenario: Service role runs its CI lane end to end
- **WHEN** a service-role user creates a testRun, uploads a batch, polls the batch status and finishes the run
- **THEN** every step is authorized by the service bundle (the poll via uploads:read) — no read wildcard is granted

#### Scenario: Project-admin role stays off the admin plane
- **WHEN** a project-admin-role user (or a PAT they minted) calls a no-project admin endpoint such as /api/v1/admin/keys
- **THEN** the response is 403 naming the unrestricted-principal boundary, while the same wildcard keeps authorizing project routes inside the assigned projects


### Requirement: Personal access tokens capped at the minter
Login users SHALL mint personal access tokens (ordinary API keys bound
to the minter) through the me plane, with the token's scope set capped
AT MINT to the minter's own effective scopes in every project the token
reaches; excess scopes SHALL refuse with an error naming the scope
(never a silent clamp), and omitted scopes SHALL mint the intersection
across the token's projects. The key material SHALL be shown exactly
once; lists show name, scopes, created and last-used only. Revocation
SHALL use the ordinary key semantics, ownership-bound. Admins SHALL
see all tokens (no key material), and every mint/revoke SHALL be
audited with the user actor.

#### Scenario: Viewer's PAT cannot write
- **WHEN** a viewer-role user mints a PAT without naming scopes
- **THEN** the PAT carries the read wildcard only and write calls answer 403

#### Scenario: Excess scope refused at mint
- **WHEN** an editor in alpha only mints a PAT naming defects:write that would also reach beta (where they are viewer)
- **THEN** the mint refuses 400 naming defects:write — the ceiling is enforced at mint, not just at use

#### Scenario: PAT as the agent Bearer
- **WHEN** a PAT or login session is used as the Bearer for testo mcp
- **THEN** it authorizes like any key principal with the same scopes


### Requirement: Global-admin flag
The users table SHALL carry a global-admin flag granting every scope in
every project (the user-plane equivalent of the bootstrap admin token),
independent of per-project assignment.

#### Scenario: Global admin opens the management plane
- **WHEN** a flagged user calls an admin-surface endpoint
- **THEN** the request is authorized like the admin token


### Requirement: User and group management API
Users, groups, membership, and per-project role assignment SHALL be
managed through admin-scoped routes (users:/groups: scopes) that
`read:*` never unlocks, with every action audited. Standing-filter
predicates stored on assignment rows SHALL be validated as RSQL at
write time.

#### Scenario: Viewer cannot manage users
- **WHEN** a viewer-role user calls POST /api/v1/admin/users
- **THEN** the response is 403 naming the missing users:write scope

#### Scenario: Malformed boundary refused at write
- **WHEN** an admin assigns a role with a standing filter that does not parse as RSQL
- **THEN** the write fails 400 and nothing is stored


### Requirement: Login with bcrypt and long-lived bearer sessions
Users SHALL log in with login + bcrypt-verified password. Sessions are
minted once, hashed at rest like API keys, and revocable. How the
session is delivered depends on the client:
- **Browser (SPA)**: the session SHALL be delivered only as a
  `__Host-session` cookie (`HttpOnly`, `Secure`, `SameSite=Lax`,
  `Path=/`, no `Domain`), and the response body SHALL NOT contain the
  token. Cookie-authenticated state-changing requests are subject to
  the Origin check (web-hardening "Origin check on cookie-authenticated
  writes"). In the opt-in cross-site bearer mode, the token is returned
  in the body for in-memory use, with a short idle timeout.
- **Non-browser clients** (`testo login`, scripts) are login requests
  that carry no `Origin` header. They SHALL receive the bearer token in
  the body as today, and no cookie, so existing CLI versions keep
  working. A request that carries an `Origin` header SHALL always get
  the browser delivery. The only exception is opt-in bearer mode with
  an allowlisted origin.

Login SHALL be rate-capped per client IP (per instance, in-memory) and
SHALL answer one honest 401 for unknown login, wrong password,
disabled account, and no-password accounts — every refusal shape
costing one bcrypt-shaped comparison (timing-equalized). Passwords
longer than bcrypt's 72-BYTE input limit SHALL be refused at
validation with a clear error. In auth mode none the login surface
SHALL refuse (503) — the anonymous/proxy-header path stays unchanged.

#### Scenario: Wrong password, no oracle
- **WHEN** a login attempt uses an unknown login, a wrong password, a disabled account, or an account with no password set
- **THEN** the response is an identical 401 (timing-equalized), audited as a failed login with a bounded actor

#### Scenario: Browser login sets a cookie, not a token
- **WHEN** the SPA logs in
- **THEN** the response sets `__Host-session` and its body contains no
  session token

#### Scenario: CLI login gets a bearer token
- **WHEN** `testo login` logs in (no `Origin` header)
- **THEN** the response body carries the bearer session token and no
  cookie is set

#### Scenario: Browser cannot ask for a bearer token
- **WHEN** a request with `Origin: https://acme.testorama.io` logs in
  while bearer mode is off
- **THEN** it gets the cookie, and the body contains no token

#### Scenario: Password change revokes other devices
- **WHEN** a user changes their password (current password required)
- **THEN** the presenting session survives and every other session of that user is revoked

#### Scenario: Admin reset and disable kill sessions
- **WHEN** an admin resets a user's password or disables the account
- **THEN** every live session of that user stops authenticating

#### Scenario: Disable and delete kill the machine credentials too
- **WHEN** an admin disables or deletes a user who holds personal access tokens
- **THEN** every PAT of that user stops authenticating immediately, with a pat.revoke audit row per key naming the cause (revocation is terminal — re-enabling resurrects nothing)

### Requirement: Self plane
Authenticated principals SHALL read their own identity
(GET /api/v1/me — user profile with groups and effective per-project
access for login sessions), manage their own sessions, and change their
own password — bound to the caller, with no scope able to widen or
narrow it.

#### Scenario: Me shows the boundary
- **WHEN** a user whose group carries a standing filter calls GET /api/v1/me
- **THEN** the response lists the effective roles, scopes, and the standing-filter boundary (read-only)


### Requirement: Standing filters as row-level visibility
Effective visibility for a non-bypassing principal SHALL be
`(OR of the user's groups' standing predicates) AND (the user's standing
predicate) AND (the explicit query)`, enforced server-side inside the
query plane (predicate injection at the WHERE seam — not UI prefill) on
lists, detail reads, trees, suggestions, exports/CSV, SSE topics, and
report data paths. Roles with project-settings write (maintainer/admin)
SHALL bypass; responses SHALL state when a boundary is active.

#### Scenario: Crafted RSQL cannot escape
- **WHEN** a bounded viewer queries with a filter contradicting their boundary
- **THEN** the effective predicate still applies (the boundary ANDs onto the compiled WHERE)

#### Scenario: Maintainer sees everything
- **WHEN** a maintainer-role user reads a project where their group carries a standing filter
- **THEN** no boundary applies (managers must see what they configure)

#### Scenario: Member of both groups sees the union
- **WHEN** a viewer belongs to a group bounded to `label.platform == im910` and another bounded to `label.platform == elara` in the same project
- **THEN** their reads see the union of both platforms, narrowed further by their own direct predicate if one is stored

#### Scenario: Invisible rows answer like missing ones
- **WHEN** a bounded viewer requests a detail, tree, queue entry or report path for a row outside the boundary
- **THEN** the response is the same 404 a missing row produces — the boundary never leaks existence

#### Scenario: Broken boundary fails closed
- **WHEN** a stored standing predicate no longer parses or compiles
- **THEN** reads refuse with a named error (visibility-invalid / visibility-unavailable) instead of serving unbounded data

#### Scenario: Machine principals carry no boundary
- **WHEN** a request authenticates as an API key, PAT or the admin token
- **THEN** no standing-filter boundary applies (keys have no group/user identity); session principals with no stored predicates are equally unrestricted

#### Scenario: The boundary is visible to the member
- **WHEN** a bounded viewer lists runs or calls autocomplete
- **THEN** list envelopes carry visibility_active with honest post-boundary totals, and the suggestions surface the standing predicates read-only

#### Scenario: Requirements coverage rides the boundary
- **WHEN** a bounded viewer lists requirements, reads one requirement's linked cases, builds the traceability matrix (or its CSV), or links cases to a requirement
- **THEN** coverage counts, the linked-case list and the matrix run columns count visible cases/runs only, and a write naming an invisible case answers exactly like a missing one (no existence oracle)

#### Scenario: Metric surfaces ride the boundary
- **WHEN** a bounded viewer reads the metrics registry, a series (with its run summaries) or a chart
- **THEN** only their runs' points and summaries aggregate, a metric living only in invisible runs answers the chart's 404, and run-level deltas never resolve an invisible previous run

#### Scenario: A bounded snapshot export is a view
- **WHEN** a bounded viewer exports fresh project state (GET …/snapshot)
- **THEN** the case/run-derived sections (defects + links + scopes, mutes, tracker issues) ship only what the boundary admits, matching the gated list endpoints; the stored lanes (?stored, ?version) and ?store=1 refuse (403) — a bounded export is never a persisted, silently partial state version

#### Scenario: Notification delivery is boundary-gated
- **WHEN** the router delivers a run-scoped event to a subscription whose audience is a bounded user (or a group whose every bounded member is outside the boundary)
- **THEN** the delivery skips with a notify.skipped audit row (reason visibility) instead of sending the payload; run-less events pass; resolution failures fail closed

#### Scenario: The SSE boundary follows assignment changes
- **WHEN** a boundary is granted, tightened or revoked while an SSE stream is connected
- **THEN** the frame gate re-resolves within the standing-cache TTL window (no reconnect needed) and drops its per-run cache on every re-resolution, so tightening cannot keep serving cached runs; run-keyed frames with an empty project id pass through the same run-keyed check


### Requirement: Saved-filter scoping and per-viewer favorites
Saved filters SHALL be scoped personal (owner), group (members), or
project (everyone); editors SHALL save personal filters only
(enforced at write; group/project saves are maintainer+). The favorite
flag SHALL be per viewer — favoriting a shared filter is a personal
act stored in a per-viewer favorites table.

#### Scenario: Editor cannot save a shared filter
- **WHEN** an editor-role user saves a filter with group or project scope
- **THEN** the write is refused; personal saves succeed

#### Scenario: Read visibility follows the scope
- **WHEN** a viewer lists a project's saved filters
- **THEN** project filters appear for everyone, group filters for the group's members (and maintainers), personal filters for their owner only — pre-existing rows keep their project-wide visibility

#### Scenario: Favoriting is a personal act
- **WHEN** a viewer favorites a group or project filter
- **THEN** only that viewer's list shows it as favorite; other viewers' flags are untouched

#### Scenario: Invisible filters never leak
- **WHEN** a viewer requests a foreign personal filter by id
- **THEN** the response is a plain 404, indistinguishable from a missing filter


### Requirement: Explicit project creation

`POST /api/v1/projects` `{name, description?}` SHALL create a project
explicitly — the admin-scoped alternative to first-ingest auto-create for
CI-locked installs (`TESTORAMA_AUTO_CREATE_PROJECTS=false`). The route
SHALL require the `projects:write` scope on the no-project admin plane
(the admin token, a global-admin user, an unrestricted key, or a key
issued that explicit scope; a viewer wildcard or a project-scoped
wildcard SHALL be refused 403). The id SHALL derive from the name through
the slug grammar (lowercase letters, digits, dashes). A taken name or
derived id SHALL answer `409 project-name-taken`. The creation SHALL be
audited (`project.create`) and SHALL emit the same `project.created`
outbox event the auto-create path emits, with the creating principal as
actor.

#### Scenario: Create, then ingest into a locked install

- **WHEN** auto-create is off and an admin creates a project, then a CI
  key uploads results to that project id
- **THEN** the upload succeeds against the explicitly created row — the
  unknown-project 404 only answers ids that were never created

#### Scenario: Collision is honest

- **WHEN** a project is created with a name (or derived id) that already
  exists
- **THEN** the answer is `409 project-name-taken` naming the collision —
  never a second row shadowing one addressable id

#### Scenario: Viewer key never creates

- **WHEN** a key carrying only `read:*` calls the route
- **THEN** the answer is `403` naming the missing `projects:write` scope
- **WHEN** a key carrying a project-scoped wildcard calls the route
- **THEN** the answer is `403` naming the unrestricted-principal boundary
  (the admin plane never opens to a project-bounded wildcard)


### Requirement: The login door redirects to SSO when configured
When single sign-on is configured, `GET /login` SHALL answer a redirect
into the OIDC flow (issuer + client id, auth mode keys or single-admin;
the same state + PKCE S256 start the SSO button uses) instead
of rendering the local login form first. The redirect chain SHALL be
issuer-config-only: every hop is named by the server, and no request
parameter can bend it anywhere but the configured issuer or the
server's own flow start. `GET /login` SHALL render the SPA login
surface instead when single sign-on is off, when the request carries
an `sso` parameter (the callback landing — a finished or failed flow
must never bounce back to the issuer), or when it explicitly asks for
the local form (`?local=1`) AND local password logins exist; with
only single sign-on available there SHALL be no local-form surface at
all.

#### Scenario: SSO on, plain visit
- **WHEN** an unauthenticated browser loads /login on a server with
  single sign-on configured
- **THEN** the response is a 302 whose chain ends on the CONFIGURED
  issuer's authorize endpoint with an S256 code challenge, a state
  parameter, and no code_verifier on the wire

#### Scenario: The redirect never trusts the request
- **WHEN** /login is requested with any ?next= value from the
  open-redirect attack table (scheme-relative, absolute, backslash,
  control characters) or any other request-supplied URL
- **THEN** no Location in the chain contains the attack value, and
  the only origin named is the configured issuer; a sanitized
  same-origin relative ?next= rides through to the flow start

#### Scenario: The escape hatch and the landing
- **WHEN** /login?local=1 is requested while local password logins
  exist, or /login?sso=… (ok or err) is requested at all
- **THEN** the SPA login surface renders (200), never a redirect to
  the issuer

#### Scenario: SSO off
- **WHEN** /login is requested on a server with no issuer configured
- **THEN** the SPA login surface renders exactly as before

#### Scenario: Client-side navigation honors the same law (task 4)
- **WHEN** the SPA navigates to /login in-app (the auth-guard bounce
  after a 401, the sign-in chip, sign-out) on a server with single
  sign-on configured, without an `sso` parameter or the local hatch
- **THEN** the SPA does not render the local form: it performs a
  full-page pass through the server's /login door so the server's
  redirect chain applies, carrying only a sanitized same-origin
  relative ?next= (the SPA names no issuer and builds no authorize
  URL itself); the same three shapes that spare a full-page load
  (`?sso=…`, `?local=1` while local password logins exist, SSO off)
  render the SPA surface instead, and a failed SSO status probe
  fails open so the password door stays reachable

#### Scenario: One signal decides both halves
- **WHEN** the SPA needs to know whether the door redirects (the
  router guard) or whether the SSO button and the local hatch are
  valid (the login view)
- **THEN** both read the same server-provided signal
  (GET /api/v1/auth/oidc/status), which answers configured only when
  the user login plane is on: the exact condition under which
  local password logins exist and the ?local=1 hatch is honored


### Requirement: Org stamps are enforced on every lane

Every API lane that resolves a tenant-scoped resource SHALL enforce the
caller's org stamp before reading or writing: a resource outside the
caller's org answers the byte-identical not-found response as a nonexistent
resource (no existence oracle, no status-code tell), on every principal
shape (session, org-stamped key, wildcard PAT). Store seams key on
(org, resource) with the empty-string org reserved for the instance plane.

#### Scenario: A foreign space's settings lane

- **WHEN** an org-A-stamped key with spaces scopes calls any of the seven
  space settings or space-role lanes on an org-B space
- **THEN** the response is byte-identical to the same call against a
  nonexistent space, org-B's rows are untouched, and the own-org control
  lane still succeeds

#### Scenario: The instance planes refuse org-stamped principals

- **WHEN** an org-stamped key with any narrow explicit scope (config:*,
  settings:*, notify:*, plugins:*, status:read) calls any instance-plane
  lane — the settings/config export-import family, admin config
  status/reload, the global triage resolution policy, template vars,
  run-link templates (including preview), the global requirement-source
  and milestone-source planes, the notifications admin manage plane,
  any plugin registry or plugin-credential lane (register, verify,
  token mint/revoke, disable/enable, unregister), or GET /api/v1/status
- **THEN** the answer is the uniform 403 instance-plane-only refusal,
  byte-identical across every family modulo the surface name, written
  before any body parse or wiring check; nothing the request carried is
  mutated; the operator token and instance_admin principals keep the
  whole surface; and the route-table inventory refuses any future lane
  landing as "open"

#### Scenario: /status is instance observability

- **WHEN** any org-bound principal calls GET /api/v1/status
- **THEN** the answer is the instance-plane refusal (the payload carries
  config drift, plugin registry health and the instance-wide storage
  usage ledger — every org's bytes mixed), and the principal's own
  usage view remains available on the org-stamped usage surface
  (admin/usage?scope=org)

#### Scenario: The tracker config family is org-store scoped

- **WHEN** an org-stamped config:read/write key lists, replaces, deletes
  or previews tracker definitions
- **THEN** the store resolves inside the caller's org layer (the preview's
  by-name lookup included — a foreign org's tracker name is the
  byte-identical 404 of a nonexistent name), the caller's replace lands
  only its own org's rows, and the deployment's file layer stays visible
  to every org exactly as the list lane shows it

#### Scenario: The analytics proxy lanes are non-tenant by design

- **WHEN** an org-bound session, PAT or narrow results:read key calls the
  analytics active check or event lane
- **THEN** the lanes serve every principal identically (the active check
  answers exactly the three global fields with no org dimension,
  byte-identical per principal) and the event lane forwards only the
  closed event grammar — no tenant data can enter or leave the plane
  (the payload law is the enforcement, not a gate)


### Requirement: Storage accounting carries the owning org

Blob registration, upload rows, and attachment references SHALL stamp the
owning org at write time: byte-identical content imported by two orgs
never shares a blob object, a purge of one org's object never invalidates
another org's live artifact, and GC/quota joins attribute bytes to the
owning org only.

#### Scenario: Two orgs import the same archive

- **WHEN** org A and org B each import a byte-identical report archive
- **THEN** two org-keyed blob objects exist with org-stamped upload rows,
  and deleting org A's stored object leaves org B's report serving
  byte-exact


### Requirement: Login limiters spend on failures only

Login rate-limit buckets (per-account, per-org-hint, per-IP) SHALL consume
budget on failed attempts only; a correct-credential login SHALL reset the
spender's buckets, and response shapes SHALL stay uniform across known and
unknown accounts (no enumeration).

#### Scenario: A drained org bucket and a correct login

- **WHEN** failures have drained the per-org-hint bucket and the victim
  then submits correct credentials with the hint
- **THEN** the login succeeds with a token and the bucket resets


### Requirement: Known-good pairs outlive idle sessions

The system SHALL keep a known-good address pair's account-block
exemption for the session lifetime (30 days) and SHALL evict
oldest-first under map pressure, never by whole-map wipe.

#### Scenario: The idle-session return

- **WHEN** a pair succeeded from address A, the account is later
  drained from address B, and a login arrives from A past the old
  30-minute TTL
- **THEN** the login from A succeeds
