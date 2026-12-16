# auth-tenancy Specification

## Purpose

Identity, roles and isolation: project-scoped API keys and personal tokens, sessions and SSO, org stamps, spaces as containers, and virtual projects as read-only member views.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `auth-tenancy` — 16 requirements — keys, PATs, roles, sessions, SSO, org stamps
- `virtual-projects` — 8 requirements — read-only member views resolved at the WHERE seam
- `spaces` — 4 requirements — single-level containers, grants, the admin surface — secondary: spaces URL and UI bits live in web-ui-shell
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

THE SCOPE GROUP IS THE GROUP SCOPE's OWN (openspec
fix-filter-group-membership-persist: a named group was accepted outside
the group scope and discarded, the write answering 200). The scope
group (`groupId`, the user-management group whose members a group
filter is visible to) is NOT a filter group of the Settings surface:
the display grouping is carried by the group NAME (web-ui-settings
"Grouped saved filters"). A create or an update naming a scope group
while the filter's scope is not the group scope (after the body's own
scope change, when it carries one) SHALL be refused 400 before any role
is asked; a write SHALL NOT accept a group it does not keep. The group
scope SHALL name an existing group: a create or a re-scoping into it
without one SHALL be refused 400, one naming no existing group 404; an
update leaving the scope and the group as they are SHALL keep them; a
re-scoping out of the group scope SHALL clear the stored group (a
personal or project filter carries none).

DELETED RBAC GROUPS NEVER STRAND SAVED FILTERS (openspec
fix-product-follow-ups-batch-3, item 5: deleting a user-management group
cascaded memberships and roles by foreign key while leaving
`saved_filters` rows with `scope='group'` pointing at the deleted
`group_id`, invisible to former members yet still returned to admins and
maintainers with a dead `groupId`). Deleting a user-management group
(`UserStore.DeleteGroup`) SHALL atomically remove all `saved_filters`
rows with `scope = 'group'` and `group_id = <deleted group id>` in the
same database transaction as the `groups` delete (per-viewer
`filter_favorites` cascade via foreign key; `personal`, `project`, and
other groups' filters SHALL remain untouched; group-scoped filters SHALL
NEVER be widened to `project` scope on group deletion). As a read-side
invariant backstop for any pre-existing database row whose scoping group
no longer exists, saved-filter list and single-row reads
(`listFiltersSync`, `getFilterRow` backing `GetFilter`, `UpdateFilter`,
and `DeleteFilter`) SHALL exclude any `scope = 'group'` row whose
`group_id` is absent from `groups` (omitted from `GET /filters`, and
`404` on `GET`, `PUT`, and `DELETE /filters/{id}` for every viewer,
admins and maintainers included), so no API response SHALL return a
group-scoped filter naming a non-existent `groupId`.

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

#### Scenario: A scope group is never discarded
- **WHEN** a viewer who may edit a saved filter updates it naming a `groupId` while its scope is personal or project, or creates one naming a `groupId` without the group scope (a maintainer; an editor naming the project scope)
- **THEN** the write is refused 400 naming the `group` field as the road to a filter group, the editor's by the body and never the role check's 403, and the stored filter is as it was; on the tip the update answers 200 and drops the id, the create answers 201 without it; with the refusal dropped from the update the 200 returns, from the create the 201; with the create's refusal placed after the role check the editor's 403 returns

#### Scenario: The owner's own wire is a refused body, never a re-scoping
- **WHEN** an editor-role user updates their own personal filter naming a `groupId`
- **THEN** the write is refused 400 (the body is wrong whoever sends it), and the same user's update naming a group NAME succeeds as the owner's edit; on the tip the first write is refused 403 as a re-scoping; with the refusal placed after the role check the 403 returns

#### Scenario: An empty scope group on another scope is no write
- **WHEN** a viewer who may edit the filter updates it with an empty `groupId` on a filter whose scope is not the group scope
- **THEN** the update succeeds and the scope and the group are as they were; with the empty group refused the update fails

#### Scenario: Entering the group scope names an existing group
- **WHEN** a maintainer re-scopes a personal or project filter to the group scope
- **THEN** a body naming no group is refused 400, one naming no existing group 404, one naming an existing group moves the filter with it; with the required-group check dropped the first write succeeds, with the existence check dropped the second does

#### Scenario: Leaving the group scope clears the group
- **WHEN** a maintainer re-scopes a group filter to personal or project
- **THEN** the stored scope group is cleared and the answer carries no `groupId`; a body naming a `groupId` on the way out is refused 400; with the clear dropped the group survives the move

#### Scenario: An unchanged scope and group are kept
- **WHEN** a maintainer updates a group filter naming its name alone, its scope alone, its scope and its group again, or its group alone
- **THEN** each update succeeds and the filter keeps its scope and its group; with the refusal reading the body's scope alone the last update is refused

#### Scenario: Deleting an RBAC group removes its group-scoped saved filters atomically
- **WHEN** an admin deletes a user-management group that owns a `scope='group'` saved filter (with a per-viewer favorite), alongside a `project` filter, a `personal` filter, and a second group's filter
- **THEN** the delete answers `204`, the deleted group's saved filter and its `filter_favorites` rows are removed in the same transaction, former members, maintainers, and admins all see it absent from `GET /filters` and get `404` on `GET`/`PUT`/`DELETE /filters/{id}`, while the `project`, `personal`, and other group's filters survive untouched; dropping the in-transaction `saved_filters` sweep leaves the row in `saved_filters` (redding the storage pin)

#### Scenario: A pre-existing stranded group-scoped filter never surfaces on any API road
- **WHEN** a `saved_filters` row carries `scope='group'` with a `group_id` absent from `groups` (e.g. a row predating the cascade fix) and a member, maintainer, or admin calls `GET /filters`, `GET /filters/{id}`, `PUT /filters/{id}`, or `DELETE /filters/{id}`
- **THEN** the stranded filter is omitted from every viewer's list and every single-row road answers `404` (never returning a dead `groupId` and never widening visibility to `project`); dropping the `EXISTS(SELECT 1 FROM groups ...)` backstop from `listFiltersSync` or `getFilterRow` returns the dead `groupId` to admins and maintainers and reds the pin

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

### Requirement: Virtual projects as read-only member views

A virtual project SHALL be an admin-created instance-level object: a
name, an ordered list of member projects, an optional RSQL predicate
over the testRun grammar, and a display position. Its id SHALL be
minted with a `vp_` prefix (never colliding with caller-chosen project
ids). Creation, update and deletion SHALL be admin-plane actions
(`virtual-projects:write` scope; `read:*` SHALL NOT unlock them); a
member SHALL be accepted only when it names an existing REAL project
(virtual-of-virtual SHALL be refused with the cycle named), members
SHALL be deduplicated preserving order, and a predicate that does not
parse as testRun RSQL SHALL be refused at write time.

SPACE BOUND (owner ruling 2026-11-09, verbatim: "We dont need space
wide runs and dashboards, but virtual projects are space bound"): the
create/edit surfaces SHALL constrain a virtual project's members to
ONE space. The write-path server validation of the binding (members
share a space, existing cross-space rows grandfathered until their
next write) has landed (the server half of this change); the wire
shape of the writes stays UNCHANGED (name, members, predicate,
position: no space field is invented: the binding is derived
server-side from the members and stamped on the rows).

#### Scenario: Virtual-of-virtual refused

- **WHEN** an admin creates a virtual project whose member list names another virtual project id
- **THEN** the write refuses with an error naming the virtual member id

#### Scenario: Bad predicate refused at write time

- **WHEN** an admin saves a virtual project whose predicate does not parse as testRun RSQL
- **THEN** the write refuses with the parse error, and no row is stored

### Requirement: Reads resolve at the WHERE seam, composed per member row

Every project-scoped read on a virtual project id SHALL resolve to the
effective member set at the same WHERE seam the standing filters use:
`project_id IN (effective members) AND <virtual predicate>`, composed
with the caller's standing boundary PER MEMBER ROW — a member the
principal has no access to SHALL contribute nothing (excluded, never
unrestricted); an accessible member contributes its own standing
boundary. By construction the viewer SHALL see exactly the union of
what they may see in each member, narrowed by the virtual predicate.
Resolution failures SHALL fail closed (refuse the read, never degrade
to an unbounded or partially-bounded query); a zero-member effective
set SHALL answer empty. Counts and totals SHALL be computed post-AND
(the honest counts law: two viewers with different visibility see
different totals on the same virtual project).

#### Scenario: Per-member standing composition

- **WHEN** a viewer bounded to `label.platform==web` in member A and unbounded in member B reads a virtual project's run list
- **THEN** the list contains B's runs and only A's web runs, with totals computed over exactly that set

#### Scenario: No access to any member

- **WHEN** a principal with access to none of the members requests any virtual-project route
- **THEN** the answer is the no-leak 404, byte-identical to an unknown project

### Requirement: Slice-1 read surface set, writes refused with guidance

On a virtual project the served surface SHALL be exactly the read set:
testRun lists/groups/counts/CSV, run detail, results + results tree +
counts/CSV, cases list/history/counts/CSV, properties, facets,
suggestions, dashboards list/get (honestly empty — no dashboards exist
for the id), report links (run-keyed, boundary-checked), and SSE
`project.<vp>` topics fanned over the effective member topics. Every
other project-scoped surface SHALL refuse 400 `virtual-project-readonly`
with guidance naming the real-project path (uploads, triage, defects,
mutes, requirements, saved filters, settings, metrics, snapshots,
trackers, links, and every write). Rows SHALL render with their REAL
project id, and grouping by member SHALL be available (the registry
`group` key).

#### Scenario: Upload to a virtual project

- **WHEN** any principal POSTs results or an upload batch to a virtual project id
- **THEN** the response is 400 with guidance to upload to a member (real) project

#### Scenario: Triage queue on a virtual project

- **WHEN** a viewer opens the triage queue path under a virtual project id
- **THEN** the response is 400 `virtual-project-readonly` naming triage as a real-project surface

#### Scenario: Metrics and snapshots enumerated as bypassed

- **WHEN** a viewer requests metrics or a snapshot under a virtual project id
- **THEN** the response is the same 400 refusal (slice 1 enumerates them bypassed-honest: their query planes are not virtualized)

### Requirement: Partial-visibility audit

An admin-plane endpoint SHALL report, for one virtual project, the
effective member coverage per user and per group — which members each
sees and which they are missing (group roles and direct assignments
resolved per member project, the global-admin flag seeing all) — plus
the inverted per-member gap list (which users and groups cannot see
each member). This is the data behind the member and user/group
exclamation markers.

#### Scenario: Group sees only some members

- **WHEN** a group holds a role in members A and B of virtual project over {A, B, C}
- **THEN** the audit reports the group as seeing [A, B] and missing [C], and member C's gap list names the group

### Requirement: Projects list and identity

GET /api/v1/projects SHALL include virtual projects the principal can
see (access to at least one member), each carrying `kind: "virtual"`
and the count of members EFFECTIVE for that principal (never the full
membership — hidden member existence is not leaked to non-admins).

#### Scenario: Project-scoped key sees its slice

- **WHEN** a key scoped to project A lists projects and a virtual project spans A and B
- **THEN** the virtual project is listed with memberCount 1 (A only), and a virtual project spanning only B and C is absent

### Requirement: The web member picker is space-first

The virtual-project create/edit surface (Settings, global scope) SHALL
require a SPACE selection before any member can be picked, and the
member picker's options SHALL be exactly the chosen space's real
projects: no project of another space, no ungrouped project, and no
virtual project is ever offered. Switching the space SHALL drop from
the draft every member the new space cannot hold, and members of the
edited virtual project that fall outside the chosen space SHALL be
named (never silently discarded); a member id no longer in the
projects listing SHALL read as `deleted project <id>`, never a bare
id, and the save SHALL PUT only the in-space member ids. The editor
SHALL wait for the projects listing before opening an edit or create
(an empty member index SHALL NOT preselect a space from it): until
it loads the actions stay disabled with a loading note.
Client-side validation SHALL refuse a save with no space or no
member before any write leaves the browser.

#### Scenario: Cross-space assembly is impossible

- **WHEN** an admin opens the member picker after choosing the Payments space
- **THEN** the offered projects are exactly Payments' real projects, and no interaction with the picker can select a Shop or ungrouped project

#### Scenario: Switching the space prunes the draft

- **WHEN** two members of one space are picked and the admin switches the space selector to another space
- **THEN** both members leave the draft, and a save requires re-picking members of the new space

#### Scenario: Grandfathered mixed set edited

- **WHEN** an admin edits a virtual project whose members span several spaces
- **THEN** no space is preselected, and after picking one the members outside it are listed by name as dropped on save

#### Scenario: Deleted member named honestly, dropped on save

- **WHEN** an admin edits a virtual project whose known members prove one space but whose list also carries an id the projects listing no longer has
- **THEN** the space preselects, the gone member reads `deleted project <id>` in the outside list, and the save PUTs only the in-space member ids

#### Scenario: The editor waits for the member world

- **WHEN** the projects listing has not loaded yet and the admin clicks New or Edit
- **THEN** the action is disabled with a loading note; once the listing lands the editor opens with the space preselected (never a space-less start from an empty index)

### Requirement: The space binding is displayed honestly

Every surface that lists or edits a virtual project SHALL show its
space binding, taken from the WIRE FIELD first: the virtual-project
wire rows (the admin CRUD rows and the public projects listing)
carry spaceId/spaceName (stamped on every write, re-stamped when a
member moves), and a stamped field IS the binding: it SHALL NOT be
re-derived from members and 'Mixed' SHALL NOT override a stamp (a
stamped empty value means ungrouped). Only when the field is absent
SHALL the space be DERIVED from the member projects (old-server
tolerance): all members in one space SHALL read as that space's name;
members across several spaces (or a space member plus an ungrouped
member) SHALL read as Mixed (this fallback path ONLY); no member in
any space SHALL read as No space. The projects overview cards and
list rows SHALL keep the `(view)` marker for virtual projects and add
the binding; a stamped public-listing row SHALL show its space to
every viewer (no admin reach needed). Where the viewer cannot know
(no field, and no admin reach for the member ids), the space SHALL be
absent, never guessed.

#### Scenario: One-space view on the overview

- **WHEN** an admin opens the projects overview and a virtual project's members all sit in the Payments space
- **THEN** its card carries the (view) marker and the Payments space

#### Scenario: Mixed view on the overview

- **WHEN** an unstamped virtual project's members span two spaces (grandfathered) and the viewer derives them via the admin plane
- **THEN** its card carries the (view) marker and the Mixed label

#### Scenario: No derivation, no invention

- **WHEN** a viewer without admin reach opens the projects overview and a listing row carries no space field
- **THEN** virtual project cards carry the (view) marker and NO space label (nothing is fabricated)

#### Scenario: A stamp binds, full stop

- **WHEN** a virtual-project row carries spaceId/spaceName, even when the viewer's project index cannot resolve a single member (all deleted)
- **THEN** every surface reads that space from the field, the public listing shows it to viewers without admin reach, and no member-derived guess (Mixed included) overrides it

### Requirement: Scope-set resolution for project-keyed reads
Reads that key rows by project but cannot host the WHERE seam's compiled predicate SHALL
resolve through the scope's project id set: `[project]` for a real project, the EFFECTIVE
member set for a virtual one (resolved live at every read — dynamic membership by
construction: a member added or removed changes the view on the next request, with in-
process cache invalidation on the mutation making it immediate on the serving node). This
law SHALL cover:

- the failure-reason census' first-occurrence probe (the `since`/
  `sinceRun` fields walk every member's results; a NON-member's
  earlier occurrence is never the answer);
- the defect-grouped results tree's confirmed links (a member
  project's defects group under the virtual URL exactly as under the
  real one; a defect outside the member set never groups);
- the RSQL typed-property registry (the typed semantics of the
  aggregate view are the UNION of the members' confirmed
  property_keys, first-wins in stored member order — a key typed
  differently in two members keeps the earlier member's type, never a
  mix, and no key silently degrades to text comparison under a
  virtual URL);
- the synthesis report endpoints (report status and per-result
  attachments): when the URL project is a virtual id, the synthesis
  SHALL key on the run's REAL member project (resolved after the
  visibility gate proved the run viewable — the resolution redirects
  the build, never the access; a virtual-store failure on that path
  fails closed 503 like the query seam).

#### Scenario: Failure census across members

- **WHEN** a failure key's earliest occurrence lives in member A and the queried run lives in member B of the same virtual project, while an even earlier occurrence lives in a non-member project
- **THEN** the census through the virtual URL reports member A's occurrence as `since`/`sinceRun`, never the non-member's

#### Scenario: Defect tree through the virtual URL

- **WHEN** a member run's results carry confirmed-defect links in their (member) project and the tree is requested with group=defect through the virtual URL
- **THEN** the defect groups render exactly as under the real member URL, and a defect owned by a non-member project leaves its result a defectless leaf

#### Scenario: Typed filter semantics survive the virtual URL

- **WHEN** member A confirms `build.number` as int with runs carrying 10 and 9, and the filter `build.number=gt=9` runs through the virtual URL
- **THEN** only the 10-run matches (numeric semantics held — a text comparison would match nothing, since '10' sorts before '9')

#### Scenario: Report status through the virtual URL

- **WHEN** a viewer opens a member run's report-status endpoint under the virtual project's URL
- **THEN** the endpoint answers the run's synthesis (the mode envelope), byte-equivalent to the real member URL — not a 404 from a virtual-id project equality; a run outside the member set stays the honest 404

#### Scenario: Removing a member drops its runs immediately

- **WHEN** an admin PUTs a smaller member list and the same viewer re-reads the virtual project's run list
- **THEN** the removed member's runs are gone from the list on that very read, and its runs answer 404 through the virtual URL while the remaining members keep serving

### Requirement: Spaces in every project URL
The web UI SHALL carry a space segment in EVERY project-scoped SPA URL —
`/spaces/{space}/projects/{project}/…` — including the default space
(the reserved `general` segment names ungrouped projects). Flat
project paths (`/projects/{p}/…`) SHALL redirect TO their space-scoped
form (resolving the project's own space from the visibility-scoped
projects listing; unknown projects degrade to `general` — the server's
URL grammar heals or misses honestly), never away from it. The rest of
the path, the query and the hash SHALL ride the redirect verbatim. The
segment grammar SHALL mirror the server's URL law: space id or slug
interchangeably, `general` reserved; the SPA treats the segment as
opaque and reuses the current URL's segment for same-project
navigation. API calls SHALL NOT change (the space is URL routing
only); the server's 301 project-URL redirect stays. The reversed redirect SHALL answer every navigation
that lands on a flat project path while an earlier redirect from that
path is still resolving — with the path, the query and the hash of THAT
navigation — so the latest navigation is the one redirected, never an
earlier one left spent; a navigation that leaves the flat path is not
redirected.

#### Scenario: A grouped project's URL
- **WHEN** a project belongs to space `sp1` and any project page opens
- **THEN** the URL is `/spaces/sp1/projects/{p}/…` and every internal
  link onto that project carries the same space segment

#### Scenario: The default space is in the URL
- **WHEN** a project belongs to no space
- **THEN** its URLs use the reserved `general` segment
  (`/spaces/general/projects/{p}/…`) like any other space

#### Scenario: The reversed redirect
- **WHEN** a flat project URL is visited (`/projects/{p}/testruns`,
  an old bookmark or history entry)
- **THEN** the SPA redirects to `/spaces/{space}/projects/{p}/testruns`
  with `{space}` the project's own space, the query and hash preserved

#### Scenario: A navigation supersedes the reversed redirect
- **WHEN** a flat project URL has begun its redirect, the redirect is
  still resolving, and a navigation lands on that same flat URL carrying
  a hash or query change
- **THEN** the resolver issues its redirect again for the new route: the
  space-scoped URL carries that hash and query, and the destination view
  mounts with them; a navigation that leaves the flat URL instead lands
  on its own record, unanswered by the resolver

#### Scenario: Space-scoped URLs resolve directly
- **WHEN** a space-scoped URL is visited or reloaded
- **THEN** it resolves its route directly (no redirect strips the space
  segment) and the server's canonical 301 heals stale shapes first

### Requirement: Single-level project containers
The platform SHALL keep spaces as single-level shared containers for
projects: a project belongs to AT MOST one space (a nullable
`space_id`; NULL = ungrouped, the root bucket), assignment to another
space MOVES the project (no nesting, no inheritance chains — one hop
everywhere), and project URLs SHALL stay flat — a space is an index,
never a path prefix, so moving a project never breaks links. Deleting a
space SHALL ungroup its member projects (nothing else changes); space
role grants and settings cascade with the row.

#### Scenario: One space per project
- **WHEN** a project that already sits in space A is assigned to space B
- **THEN** the project's membership is B (the previous space is replaced — there is never a second membership)

#### Scenario: Delete ungroups
- **WHEN** an operator deletes a space holding member projects
- **THEN** every member project survives ungrouped, its runs and links untouched, and the space's role grants vanish from every effective resolution

### Requirement: One-grant-covers-many roles, explicit beats inherited
A user or user-group SHALL be able to hold one role ON A SPACE (the
same five-role vocabulary as project grants, with the same standing
filter semantics). The effective role in a member project SHALL be the
project's explicit grant for that principal when present, ELSE the
space grant — an explicit project role always wins over the space role.
Space grants SHALL never widen powers beyond member projects (the
resolution joins on `projects.space_id`, so ungrouped projects are out
of reach by construction); only `users.is_admin` stays global.

#### Scenario: The grant fills the gap
- **WHEN** a group carries an editor grant on a space and a member project has no explicit grant for a member of that group
- **THEN** that user's effective access in the project is the space grant's editor bundle (with the space standing predicates), and the project's effective-access answer names the filling space

#### Scenario: Explicit beats inherited
- **WHEN** the same principal also holds an explicit viewer role in the member project
- **THEN** the project role answers (viewer) — the space grant stops mattering there, and clearing the space grant changes nothing for that project

#### Scenario: Ungrouped is unreachable
- **WHEN** a principal's only grants are space grants
- **THEN** ungrouped projects answer 404 for that principal (no existence leak) regardless of the role strength on the space

### Requirement: Admin-bundled space surface, audited
Space CRUD, project membership and the space-grant role lanes SHALL be
admin-plane routes guarded by the `spaces:read` / `spaces:write`
scopes; the resource SHALL be admin-bundled so the viewer wildcard
`read:*` and project-bounded role wildcards never unlock it. Project
membership changes (assign/unassign) SHALL be audit-logged; space
create/update/delete SHALL be audit-logged with the delete naming the
ungrouped member projects.

#### Scenario: read:* never unlocks spaces
- **WHEN** a key holding only `read:*` calls any admin spaces route
- **THEN** the call refuses with 403 while the same key reads projects fine

#### Scenario: Assignments are audited
- **WHEN** a project is assigned to or ungrouped from a space
- **THEN** the audit log carries the actor, the space and the project for that mutation

