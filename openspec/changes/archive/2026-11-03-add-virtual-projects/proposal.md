# Virtual projects: filter-based views over one or more real projects

## Why

User ask 2026-11: multiple git repos with tests, each a Testorama
project — but one combined test report/view. A VIRTUAL project =
{member projects + optional RSQL predicate (e.g. a label that defines
the global product)} behaving like a project everywhere read-side.
Permission worry: members may differ per user — addressed below.

## Feasibility (the architectural facts)

- ONE deep seam: the query plane's project predicate. Every read builds
  `WHERE project_id = ?`; virtual projects resolve to
  `project_id IN (members) AND <predicate>` at that seam. This is the
  SAME machinery as add-user-management's standing filters (predicate
  injection per viewer) — build once, share. Standing filters then
  compose per member row (a user sees, in the virtual view, exactly the
  union of what they may see in each member, narrowed by the virtual
  predicate) — permission differences are handled by construction.
- Slice 1 is READ-ONLY: runs/cases lists, results trees, report links,
  metrics, dashboards, exports. Writes (triage, defects, requirements,
  uploads) stay in real projects — a virtual project has no ingest and
  no entities of its own; result/testcase rows render with their REAL
  project shown (group-by member available everywhere).
- Honest counts: dashboards/widgets over a virtual project differ per
  viewer when their visibility differs (same law as standing filters —
  stated, not hidden).

## What changes (slice 1)

- `virtual_project`: id, name, member project ids, optional RSQL
  predicate, order; CRUD by maintainer/admin (a virtual project lives
  at the instance level — it may span projects; permission to CREATE =
  admin, to see = access to at least one member).
- Query plane: the project resolver (virtual → member set + predicate)
  applied at the shared WHERE seam + composed with standing filters;
  SSE topics fan out over members; CSV/exports respect it.
- UI: project list shows virtual projects (badge); everywhere a project
  switcher exists, virtual entries work read-only (edit affordances
  hidden with a one-line explanation).
- **Partial-visibility markers** (user ask): the member list and the
  user/group lists surface WHO cannot see ALL members — an exclamation
  marker on a member ("these users can't see this repo") and on a
  user/group ("sees only N of M members") — so maintainers immediately
  spot accidental blindness. Backend: an admin/maintainer visibility-
  audit endpoint computing effective member coverage per user/group
  (group roles + direct assignments resolved per member project).
- Out of scope: writes through virtual views, virtual-of-virtual
  (refuse — cycle), per-virtual dashboards (ride add-dashboards).

## Pragmatic alternative (documented, not competing)

If the ONLY need is one combined report: upload all repos' results into
ONE real project with a `repo` label per upload (env-file expansion
already supports it) — tree group_by + filters already deliver the
combined view. Virtual projects are for when repos must stay separate
projects (independent history, permissions, or lifecycle).

## Impact

- Zones: query/server (the resolver + CRUD — migration), web (project
  switcher + read-only affordances). Queued behind add-user-management
  (shares the predicate-injection seam; landing order matters).
