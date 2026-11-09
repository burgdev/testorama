# Combine projects into a virtual project

You run tests for one product across several git repositories, each its
own Testorama project — but you want ONE combined test report. A
**virtual project** is a read-only view over one or more real projects,
optionally narrowed by a filter: pick the member projects, add a
predicate like `label.repo==backend` when you only want one slice, and
every read surface — run lists, results trees, case history, metrics
facets, dashboards' data sources, CSV exports — serves the union.

## When you do not need this

If the only goal is one combined report, the simplest tool is often the
right one: upload every repository's results into ONE real project and
tag each upload with a `repo` label (the CLI's env-file expansion can
inject `TESTORAMA_LABEL_repo=$REPO` per CI job). The results tree's
group-by and the list filters already deliver the combined view, and
there is nothing extra to administer.

Keep repositories as separate projects — and reach for a virtual
project — when they need independent history, permissions, or
lifecycle: separate ingest keys, separate standing-filter boundaries,
separate retention.

## Space bound (the owner's ruling)

Virtual projects are **space bound**: the member projects of one
virtual project all belong to ONE space. In the UI you pick the space
first and then choose members from that space only, so a cross-space
virtual project cannot be assembled. The projects overview shows each
virtual project with its `(view)` marker and its space (a view whose
members span several spaces reads as Mixed: that is the grandfathered
pre-ruling shape, and saving it through the UI rebinds it to one
space).

## Create one (admin)

The UI path: **Settings, Global scope, Virtual projects**. Pick the
space, pick the members, optionally add a filter, save. The API path:

```sh
curl -X POST http://localhost:8080/api/v1/admin/virtual-projects \
  -H "Authorization: Bearer tor_…" \
  -H "Content-Type: application/json" \
  -d '{"name":"Platform","members":["backend","frontend"]}'
```

- `members` must be existing REAL projects — a virtual project cannot
  nest inside another (refused with the cycle named).
- `predicate` (optional) is a testRun-grammar RSQL filter, e.g.
  `"label.tier==integration"`; it is validated at save time and narrows
  every read through the view.
- The id is minted with a `vp_` prefix, so it can never collide with a
  real project id.

List, inspect, update and delete live on the same admin surface
(`GET/PUT/DELETE /api/v1/admin/virtual-projects/{id}`). Every action is
audited.

## The visibility law (why this is safe)

A virtual project resolves at the same query-plane seam as the
[user standing filters](users.md): each read expands to

```sql
project_id IN (member projects) AND (virtual predicate)
```

composed with the CALLER's boundary **per member row**. A member you
have no access to contributes nothing at all; a member you can see
contributes exactly what you may see there. In other words: you see
precisely the union of what you are allowed to see in each member,
narrowed by the virtual predicate — by construction, never by UI
pre-filtering that a crafted query could dodge.

Honest counts follow: two people with different visibility see different
totals on the same virtual project. That is the same law standing
filters already follow — stated, not hidden.

Rows always render with their REAL project id (`projectId` on every
run row), and `group_by=group` groups the list by member project.

## Read-only by design

A virtual project has no ingest and no entities of its own. Writes —
uploads, triage, defects, requirements, saved-filter changes, settings,
dashboard edits — refuse with `400 virtual-project-readonly` and
guidance pointing at the member projects. Slice-1 read surface set:

| Surface | On a virtual project |
| --- | --- |
| Run lists, groups, facets, counts, CSV export | union over members, per-viewer |
| Run detail, results, results tree | run-keyed; the run must live in a member you can see |
| Cases + case history | union; a case is visible through any member you can see it in |
| Properties, suggestions | union over the effective members |
| Dashboards list | honestly empty (dashboards belong to real projects) |
| Report links / viewers | run-keyed, boundary-checked |
| SSE `project.<vp>` topics | fanned over your effective member topics |
| Notification subscriptions scoped to the virtual id | accepted but never fire — events carry REAL project ids; scope subscriptions to the member projects |
| Metrics, snapshots, settings, triage, defects, requirements, filters | refused (`400`) — real-project surfaces |

## Partial visibility: who is blind?

When members have different audiences, some users see only part of the
view. The audit endpoint computes exactly that — the data behind the
member and user/group exclamation markers in the UI:

```sh
curl -H "Authorization: Bearer tor_…" \
  http://localhost:8080/api/v1/admin/virtual-projects/{id}/visibility
```

The response lists, per user and per group, the `sees` / `missing`
member sets (group roles and direct assignments resolved per member,
global admins see everything), plus `memberGaps` — the inverted view
naming who cannot see EACH member. Spot the accidental blindness before
your users do.
