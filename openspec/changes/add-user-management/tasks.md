# Tasks — add-user-management

Backend slice 1+2 landed in this lane; slices 3–4 are queued (schema
already in 00019 — no second migration needed).

## 1. Roles + groups (slice 1) — LANDED

- [x] 1.1 Migration 00019: groups, group_members, group_project_roles,
      user_project_roles, users.is_admin; sessions token_hash/name/
      last_used_at; saved_filters scope/owner/group_id +
      filter_favorites (slice-4 columns, defaults preserve behavior)
- [x] 1.2 Five project roles as scope bundles (ProjectRoleScopes;
      viewer ⊂ editor ⊂ maintainer, admin = *, service narrow-no-reads);
      users/groups added to adminResources (read:* never unlocks)
- [x] 1.3 UserStore: user CRUD (bcrypt, honest 409/404), groups +
      membership (idempotent), per-project assignment both lanes with
      project-existence + RSQL write-time validation, EffectiveAccess
      union resolution + principal cache (15 s TTL, in-process
      invalidation)
- [x] 1.4 Management API (admin-scoped routes users:/groups:): users,
      groups, members, roles/{project} — audit on every action; route
      table + mux + OpenAPI + golden regenerated
- [x] 1.5 Middleware: KindUser principals, ProjectScopes per-project
      GrantsIn for KindProject routes, empty-list-means-nothing for
      users, global-admin flag; admin → session → key resolution order

## 2. Login (slice 2) — LANDED

- [x] 2.1 bcrypt password lane (password.go; 8–72 chars, 72-byte bcrypt
      bound refused not truncated); tokens stay sha256(pepper||token)
- [x] 2.2 SessionStore: mint (token returned once), authenticate (join
      user, disable-aware, expiry reaping), revoke/revoke-all-keep,
      throttled last_used; 30-day default TTL
- [x] 2.3 Login route: mount-public with dedicated per-IP cap (10/min),
      timing-equalized honest 401, audit success/failure; none mode 503
- [x] 2.4 Me plane: GET /me (full profile + effective access for user
      sessions, flat summary otherwise), PUT /me/password (current
      password required; other sessions revoked), session self-service
      (list / revoke / logout)
- [x] 2.5 Revocation cascades: admin reset + disable revoke all sessions

## 2b. Personal access tokens (steer slice) — LANDED

- [x] 2b.1 POST /api/v1/me/tokens: user-minted keys with the scope
      ceiling enforced AT MINT (excess scopes → 400 naming the scope —
      refuse, never clamp; omitted scopes = the intersection across the
      token's projects; project narrowing allowed, foreign refused;
      global-admin minters unrestricted); token shown once
- [x] 2b.2 GET /api/v1/me/tokens (name, scopes, created, last-used —
      never the key), DELETE /api/v1/me/tokens/{id} (ordinary key
      revocation, ownership-bound, no oracle)
- [x] 2b.3 Admin visibility: PATs are ordinary api_keys rows
      (created_by user:<id>) in the existing admin keys list
- [x] 2b.4 Audit pat.mint / pat.revoke with the user actor; MCP note in
      docs (PAT or session = the testo mcp Bearer)

## 3. Standing filters as visibility (slice 3) — LANDED

- [x] 3.1 Visibility AST injection at the query-plane WHERE seam
      (parseFilterAST/compile*Where + the defect/case/triage read
      builders): (OR of group predicates) AND (user predicate) AND
      (explicit query); applies to lists, details, trees, facets,
      suggestions, CSV/exports, SSE topics, report data paths
- [x] 3.2 Bypass for project-settings writers (maintainer/admin +
      global-admin) at every enforced path
- [x] 3.3 UI hint: visibility_active + honest counts in envelopes;
      suggestions surface standing predicates read-only
- [x] 3.4 Review-fix round (slices 3+4 audit): snapshot exports are
      per-principal (fresh = a boundary-gated VIEW matching the gated
      endpoints; stored lanes + ?store=1 refuse 403 under a boundary);
      requirements coverage/matrix/link-writes gated (invisible case =
      the missing-case refusal); metrics registry/series/charts +
      run-level deltas gated; SSE gate re-resolves on the 15 s TTL and
      drops its seen cache (empty-project frames run-keyed); notify
      delivery gated per audience (skip + notify.skipped/visibility
      audit); parse-once per-TTL visibility memo; boundary indexes in
      00019; visibility-invalid vs -unavailable split for parse fails

### Re-scoping decisions (review round, recorded)

- Snapshots serialize NO runs/results/cases by design (add-state-
  snapshots' DR contract). The review's "per-principal export" is
  therefore the case/run-DERIVED half: defects + links + scopes,
  mutes, tracker issues — gated by the exact predicates the list
  endpoints use. Config-plane sections (settings, windows, filters,
  plugin state, templates, trackers) stay whole: no run data, and a
  view-export must stay importable-shape stable.
- Stored snapshot lanes refuse under a boundary rather than filtering
  a stored document: stored versions are immutable full-state DR
  artifacts; a filtered read would leak by omission (un-importable
  anyway) and ?store=1 from a bounded principal would persist a
  silently partial version.
- Requirement ROWS stay visible under a boundary (human-entered
  planning entities, like project settings); only their case-derived
  values (coverage counts, linked-case lists, matrix columns/cells,
  link writes) are gated — the reviewer's leak was case existence/
  state, not the requirement keys.
- Notify group audiences deliver when ANY member can see the run (a
  broadcast is deliverable when someone in the group could see it);
  project audiences are admin-configured broadcasts and pass as-is;
  user audiences with no role in the project are invisible (no role =
  not their run to know).
- Parse-fail vs resolution-fail split: a stored predicate that no
  longer parses refuses with visibility-invalid (maintainer action);
  store failures refuse with visibility-unavailable.

## 4. Saved-filter scoping (slice 4) — LANDED

- [x] 4.1 personal|group|project scopes enforced at write (editor saves
      personal only; group/project = maintainer+)
- [x] 4.2 Per-viewer favorites over filter_favorites (favoriting a
      shared filter is a personal act); migrate the favorite flag

## 5. Docs + specs — LANDED (slices 1–2 scope)

- [x] 5.1 docs/how-to/users.md + zensical.toml nav
- [x] 5.2 openspec delta under specs/auth-tenancy
- [x] 5.3 Delta updates when slices 3–4 land (visibility + filter
      scoping requirements moved from "queued" to scenarios)
