# Spaces: single-level project grouping (navigation, bulk roles, a middle settings plane)

## Why

User ask 2026-11-04: projects are flat; teams with many projects want
navigation grouping, one-grant-covers-many role assignment, and an
aggregation scope. User GROUPS already exist (permission principals) —
this is a different concept: a shared CONTAINER for projects.

**Naming (user gates):** recommended **space** — short, collision-free
(user groups own "group"), reads well in pickers ("Space: Payments").
Alternatives: **org** (GitHub; implies a forced company root — heavy
for small self-hosted), **workspace** (generic; Atlassian/Grafana
weight), **folder** (navigation-only; undersells the roles/settings
planes). Default: space.

## What changes

- **Single level only.** A project belongs to at most one space
  (nullable `space_id`); ungrouped projects sit at the root. NO
  nesting, no inheritance chains — one hop everywhere.
- **Navigation:** the project picker groups by space; a space landing
  page lists member projects + aggregate health. Project URLs stay
  FLAT (`/projects/{name}` unchanged) — a space is an index, not a
  path prefix, so moving a project never breaks links.
- **Roles:** a user or user-group can hold a role ON A SPACE. Effective
  role on a member project = the project's explicit grant if present,
  else the space grant (explicit-beats-inherited). Space grants never
  widen powers beyond member projects (role-sourced wildcards stay
  project-scoped; only `users.is_admin` stays global — unchanged).
- **Settings plane order:** global > space > project > user — the
  settings seam treats planes as a LIST (extensible by design; the
  settings-UX work in flight keeps this open).
- **Aggregation:** dashboards, metrics, and exports accept a space
  scope (rides the existing scope generalization; visibility seam
  applies per member project as with virtual projects).
- **Standing filters / virtual projects: unchanged** — personal
  visibility constructs; spaces are shared containers. The two compose
  (a VP over a space's members is just a filter).

## Explicitly not

- Multi-level nesting (GitLab-style) — recursive resolution, rename
  semantics, cycle guards; rejected for a self-hosted tool at this
  scale.
- Space-level quotas/retention (possible follow-up).
- URL path prefixes.

## Impact

- Zones: migrations (one table + nullable column; next free number),
  auth (space-grant resolution, one hop; scope table entries for space
  CRUD — `spaces:read|write`, admin-only create), server routes (space
  CRUD + membership), query (space scoping), web (picker grouping +
  landing page), docs. Sequencing: queued behind the settings-UX and
  filter work (user deadline); the plane-list guard lands NOW in the
  settings work so this slots in without redesign.
