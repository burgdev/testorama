# Design — add-user-management

Backend slices 1 + 2 landed here (roles/groups/assignment/management API;
login/sessions/me plane + password change). Slices 3 (standing filters
as row-level visibility) and 4 (saved-filter scoping + per-viewer
favorites) are queued lanes — their SCHEMA already landed in
`internal/db/migrations/00019_user_management.sql` so they need no second
migration.

## Decisions

### Roles are scope bundles; two vocabularies (D1)

The five project roles (`viewer|editor|maintainer|admin|service`) expand
to scope bundles in `internal/auth/scope.go` (`ProjectRoleScopes`). The
middleware keeps checking `resource:action` only — roles are sugar at
assignment-resolution time. The KEY role vocabulary (spec 08:
`viewer|triager|editor|admin` for API keys) is untouched: same names for
viewer/editor/admin, different bundles (key-editor ≠ project-editor:
the former carries `testruns:write`/`reruns:write`, the latter triage +
requirements writes). `service` replaces "ci" in the user-plane
vocabulary (executor-name collision, user decision 2026-11).

The project-admin bundle's `*` is ROLE-SOURCED and stays bounded by the
assignment (review-fix decision): it covers project routes only —
`GrantsIn` within the assigned projects. The no-project admin plane
(KindGlobal routes) refuses any project-bounded wildcard: a
project-admin session, and a PAT minted under it, get 403 there. Only
the `users.is_admin` flag (or an admin-issued unrestricted key) opens
the global plane. Narrow explicit scopes on scoped keys keep their
meaning there (a scoped `read:*` key still reads `/api/v1/status`), so
the gate keys on the wildcard, not on project-scopedness alone.

Coarse-grammar calls (there is no `links:write` resource):

- editor carries `requirements:write` for requirement LINKS — that also
  opens requirement entity writes. Accepted; narrowing would need a new
  scope resource.
- maintainer = editor + `project-settings:write` + `imports:write` +
  `tracker:write` (the approved table's "project settings" parenthetical).
  No `testruns:write`: run closing / tus manual uploads stay key lanes.
- service carries NO read wildcard — "own-run reads" needs the
  visibility machinery (slice 3); until then machine principals that must
  read use a key or a viewer role. Documented in the how-to. ONE narrow
  exception (review fix): `uploads:read` for the CI lane's batch-status
  poll (`GET /api/v1/uploads/{id}`) — without it the service bundle
  could upload and finish but 403 at its own poll. Batch ids are
  unguessable and project-isolated via ResolveUploadProject (the
  tus-HEAD / remote-import-status precedents).

### Assignment shape (D2)

Per-project roles live in two lanes — `group_project_roles`
(group_id, project_id, role, standing_filter) and `user_project_roles`
(user_id, project_id, role, standing_filter). Effective roles per
project = UNION of the user's groups' roles + the direct role; global
admin = the `users.is_admin` flag (every scope, every project).
Assignments FK to `projects(id)` and validate the project's existence at
write time (honest 404, not a raw constraint error).

The standing filter rides the ASSIGNMENT row (not the group row alone):
the proposal's "(project-scoped)" predicate — one row per
(principal, project) is exactly the shape the visibility slice ORs/ANDs.

### Login = the key model (D3)

bcrypt for human passwords (slow adaptive hash, cost 10, 8–72 chars —
bcrypt reads 72 BYTES, longer input is refused up front, not silently
truncated; the byte bound is checked before hashing so multi-byte
passphrases that pass a rune count still refuse with a clear error);
sha256(pepper||token) for session tokens — they are minted 256-bit
secrets resolved per request, the same lane as API keys (`tor_` shape,
hashed at rest, revocation = row delete). No cookies, no CSRF surface.
TTL 30 days. Login equalizes timing across EVERY refusal shape —
unknown login, wrong password, disabled account, no password set all
cost one bcrypt-shaped comparison (the three non-bcrypt paths run the
timing dummy) and answer one honest 401; a dedicated per-IP login
limiter (10/min per instance, in-memory — its own bucket, the
mount-public tracker-webhook precedent) bounds brute force alongside
bcrypt. Sessions' `token_hash` unique index is PARTIAL
(`WHERE token_hash <> ''`): the column defaults to '' and legacy or
hand-inserted empties must not brick mints.

`auth.mode none` refuses login (503): a minted token would be inert under
the anonymous admin principal, and none mode IS the proxy-auth path
(forward-auth/OIDC ahead) — unchanged.

### User principals in the one middleware (D4)

`Principal` gained `KindUser`, `ProjectScopes map[string]ScopeSet`,
`GlobalAdmin`, `BypassesStandingFilters`. Resolution order:
admin token → login session → API key. The scope check for
`KindProject` routes now calls `GrantsIn(project, scope)` — a user's
flat `Scopes` are only the union across projects (kept for display),
so project A's grant can never open project B. `AllProjects()` treats
the user kind's empty list as "no projects" (for keys it stays "all
projects" — the admin-issued global-key contract). Project isolation
(404-no-leak) runs BEFORE the scope check, unchanged, and now keys off
the user's assigned-project list. Effective access resolves cache-first
(15 s TTL, invalidated in-process by every mutation; cross-node changes
propagate within the TTL — role writes are admin-rare).

### The injection seam for slice 3 (D5) — the shape the next lane builds on

Standing filters are enforced INSIDE the query plane, never as UI
prefill. Concretely, per read path:

1. The request's principal resolves once per request (already in
   context). For a non-bypass principal with standing predicates in the
   route's project, build the visibility AST:
   `(OR of group predicates) AND (user predicate)` — parse each stored
   predicate with `query.ParseFilter` (validated at write, see D6).
2. The seam is `parseFilterAST`/`compile*Where` in
   `internal/query/service.go` (and the defect/case/triage read paths'
   equivalent WHERE builders): AND the visibility node onto the explicit
   query AST BEFORE compilation, so every compiled read — lists, detail
   reads, trees, facets, suggestions, CSV/exports — inherits it and
   crafted RSQL cannot escape it (an AND on the compiled WHERE cannot be
   widened by the user-supplied branch).
3. Paths that bypass the query plane's filter seam (SSE topics, report
   data reducers, snapshot exports) get the predicate at their own
   WHERE/scan boundary — enumerate them per the proposal's list.
4. The UI hint comes from `/api/v1/me` today (`standing_filters` +
   `bypasses_standing_filters` per project); the list envelope gains
   `visibility_active` + honest counts at slice 3.

`Principal.BypassesStandingFilters` (maintainer/admin anywhere, or the
project-local flag from `/api/v1/me`) is metadata for the UI and the
slice-3 bypass check; authorization itself stays scope-based.

### Write-time validation (D6)

Standing predicates validate as RSQL at assignment write
(`UserStore.ValidateFilter`, wired to `query.ParseFilter` in the server —
no import cycle). A malformed boundary must fail at the admin's PUT,
never as a 500 on every read once enforcement lands. The saved-filter
scope columns (slice 4) land with defaults that preserve today's
behavior byte-for-byte.

### PAT ceiling: refuse, never clamp (D7 — steer slice)

Personal access tokens are ordinary `api_keys` rows minted from the me
plane (`internal/auth/pat.go`), bound to the minter via
`created_by = user:<id>`. The scope ceiling is enforced AT MINT, not at
use: excess scopes refuse 400 NAMING the scope (picked over silent
clamping — the same honesty as the 403-that-names-the-missing-scope;
a clamped token would surprise its minter at the worst moment).
Omitted scopes mint the INTERSECTION of the minter's effective scopes
across the token's projects ("exactly as capable as me, everywhere it
reaches") — the key model is flat-scopes-per-project-list, so a token
reaching both an editor and a viewer project must be viewer-grade.
Project narrowing is allowed (foreign projects refuse); global-admin
minters may mint anything including unrestricted tokens. A later role
demotion narrows the USER immediately; the PAT never held more than
they did. Admin visibility rides the existing admin keys list; MCP
docs note that a PAT or session serves as the `testo mcp` Bearer.

## What landed (slices 1–2) vs queued

- Landed: migration 00019 (full-change schema), role bundles + admin
  resources (`users`, `groups` join `adminResources` — `read:*` never
  unlocks them), groups/membership/assignment stores, management API
  (admin), login/logout/sessions/me/password plane, PAT slice
  (me-plane key minting with the mint-time scope ceiling), middleware
  integration (`KindUser`, `GrantsIn`), audit rows for every action,
  OpenAPI surface + golden, docs how-to + nav.
- Queued: slice 3 (visibility enforcement per D5 + `visibility_active`
  hint + suggestion surfacing), slice 4 (saved-filter scoping +
  per-viewer favorites over the `filter_favorites` table), the Settings
  UI (rides add-project-properties' Settings work).

## Testing

`internal/auth/users_test.go` pins the stores (CRUD, honest duplicates,
idempotent membership, assignment guards, the union resolution, the
role-less-empty-means-nothing principal, cache invalidation, disable/
delete killing principals, session lifecycle incl. expiry reaping and
every login refusal shape — each refusal shape timing-equalized, the
partial token index tolerating empty hashes, the last-used map trimmed
on revocation — and the bcrypt bounds incl. the multi-byte byte
ceiling). `internal/server/it_users_test.go` pins the HTTP surface
end-to-end: management CRUD + audit, login/session/password flows with
their revocation cascades, the per-project scope wall (editor-in-alpha
sees 404-no-leak for beta; viewer gets a 403 naming `defects:write`;
maintainer writes project settings; service writes but cannot read;
global-admin opens the admin plane), none-mode 503, the blind login
rate cap, and the PAT plane (`internal/auth/pat_test.go` pins the
ceiling matrix + store round-trip; `TestPATPlane` pins mint/use/
last-used/revoke/admin-visibility over HTTP). Review-fix pins:
disable/delete revoke the user's PATs (401 after, `pat.revoke` audited
with the cause), the service role runs its full CI lane incl. the
uploads poll, the project-admin role and its PAT stay off the
no-project admin plane (403) while `*` keeps working in-project, the
is_admin flag still opens it, group deletion over HTTP cascades
members+roles while users survive, and the failed-login audit actor
clamps the raw body login.
