# User management: users, groups, roles, login — and standing filters as visibility

## Why

The spec-08 scaffolding exists (users/sessions tables, fine-grained route
scopes, API keys as principals, audit) but no login UX, groups, roles,
or management surface. User decisions 2026-11: four roles + a service
role (NOT "ci" — naming collision with executors); saved filters scoped
per USER, GROUP and PROJECT with per-role save permissions; and
STANDING FILTERS per group/user that define what a member SEES —
enforced server-side (row-level visibility), e.g. group im910 →
`label.platform == im910`, group elara → elara; a member of both sees
the UNION and can narrow further with their own filters.

## Roles (scope bundles, assigned per project via groups or directly)

| Role | Gets |
|---|---|
| viewer | all `*:read` within visibility (below) |
| editor | viewer + triage (defects, links, requirement links, personal saved filters) |
| maintainer | editor + project settings (imports, requirements config, trackers, label registry, GROUP/PROJECT saved filters) — bypasses standing filters (must see all to configure) |
| admin | maintainer + global (users, groups, plugins, global settings, auth) |
| **service** | narrow write scopes for machine principals (`results:write`, `imports:write`, own-run reads) — the API-key model formalized; named service, not ci/agent (executor-name collision) |

- Effective scopes = union of group roles + direct assignment; global
  admin = user flag. Login: bcrypt passwords (self-hosted single binary)
  + the existing proxy-header path (forward-auth/OIDC ahead); long-lived
  bearer sessions (consistent with the key model, no cookie/CSRF
  surface).

## Saved filters — three scopes, per-role permissions

- Scope: `personal` (owner only) | `group` (members of one group) |
  `project` (everyone in the project).
- **editor saves PERSONAL only**; group/project save = maintainer+.
- Favorites: a `favorite` flag now scoped per viewer (personal favorites
  table; favoriting a group/project filter is a personal act — the
  favorite is yours, the filter is shared).

## Standing filters (the visibility model)

- Per group, optionally per user (user-level narrows further):
  an RSQL predicate stored on the group/user (project-scoped).
- **Effective visibility** for a non-maintainer on a project =
  `(OR of the user's groups' standing predicates) AND (user standing
  predicate) AND (the explicit query)`. No groups with predicates +
  no user predicate → no restriction (the default).
- Enforced INSIDE the query plane (server-side predicate injection —
  not a UI default; crafting RSQL cannot escape it). Applies to lists,
  detail reads, trees, suggestions, exports/CSV, SSE topics, and the
  report viewers' data paths.
- Roles with project-settings write (maintainer/admin) bypass — they
  must see everything to configure it; the UI states when a boundary is
  active ("filtered by your groups' visibility" hint, honest counts).
- Saved-filter suggestions surface standing predicates read-only so
  members can see (not edit) the boundary.

## Impact

- Backend: groups/membership/role-assignment tables + management API,
  login/sessions, standing-predicate injection in the query plane (the
  deep part — every read path), saved-filter scoping migration,
  per-viewer favorites; audit everywhere (role changes, boundary edits).
- UI (later slice): Settings → Users & Groups, login page, the
  visibility hint; rides add-project-properties' Settings work.
- Queued behind add-project-properties (user-settings plane synergy).
