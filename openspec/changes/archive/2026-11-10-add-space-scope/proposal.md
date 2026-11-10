# Space scope for dashboards, metrics and exports

## Why

Re-specced out of add-review-hygiene task 9 (= add-spaces follow-up
6.2, which the ledger queued as "rides the existing scope
generalization"). Verified state at the hand-off (2026-11-06): the
scope generalization EXISTS and is the right rail — `resolveScope`
(internal/query/virtual.go) resolves a project id to a real project or
a VIRTUAL project (member set + predicate), and every run-walking
surface (lists, CSV exports, facets, suggest, dashboards, metrics)
already reads through `pscope.projectWhere`. Spaces have the full
admin plane (CRUD, membership, grants, settings — add-spaces) but NO
read surface of their own: nothing can address "the runs of all
projects in space S" for a dashboard, a metric or an export.

## What changes (the design decision this change must make first)

The core question is the ADDRESSING SHAPE — three candidate designs:

1. **Space-as-virtual-project**: a space materializes as an
   auto-maintained virtual project (member set = the space's projects,
   updated on assign/unassign). Every scoped surface — dashboards,
   metrics, exports, even the report tree — works with zero per-surface
   changes; the cost is a visible synthetic project id in listings
   (suppressible) and double-counting wherever project rows and their
   space roll up together.
2. **Explicit space read plane**: `/api/v1/spaces/{id}/dashboards|…`
   mounts that resolve the space's member set through the SAME pscope
   seam (a space flavor of VirtualScope). No synthetic projects; the
   cost is per-surface route wiring and a scope table entry
   (`spaces:read` already exists from add-spaces).
3. **Query-time composition only**: no server surface; dashboards gain
   a multi-project widget query (source=runs, projects=[…]) the client
   fills from the space's members. Cheapest, but exports and metrics
   stay per-project and the aggregation law (one WHERE, one boundary)
   fragments.

Recommendation to carry into design.md: (2) — it keeps the one-scope
law (every aggregate walks one compiled WHERE) and reuses both the
existing seam and the existing scope vocabulary.

## Non-goals

- No new aggregation math: dashboards/metrics/exports keep their
  per-run semantics; a space scope only WIDENS the run population the
  same WHERE walks (cnt_* are per-run stored, summed by the widgets).
- No changes to space admin (add-spaces owns that surface).
- The space landing page (add-spaces 6.1) landed with add-review-
  hygiene task 8 and stays client-composed.

## Zone (provisional — design.md finalizes)

internal/query (the scope seam + widget/export surfaces),
internal/server (route mounts if design 2), internal/auth (scope table
rows), docs/.

## Owner ruling 2026-11-09 (verbatim — supersedes the addressing question)

- 'We dont need space wide runs and dashboards, but virtual projects
  are space bound'

DECISION: NO space read surface (shapes 1/2/3 above are all rejected
- spaces stay org structure + navigation only). Instead: VIRTUAL
PROJECTS gain a space binding - a virtual project's member projects
must all belong to ONE space (the picker constrains to a space; the
server validates members-share-a-space on create/edit). Cross-space
virtual projects are no longer creatable; existing ones grandfathered
(validated on next write).

Rescope: this change becomes 'virtual projects are space bound' -
the member-picker constraint (web) + the write-path validation
(server) + the space column on virtual projects. The dashboards/
metrics/exports scope work is DROPPED (not deferred - rejected).
