# Proposal: fix-virtual-project-resolution

## Why (owner ruling, verbatim)

> "Then it is a virtual project issue?" — confirmed: the query layer
> doesn't resolve through virtual_project_members.

> Owner: yes, dispatch.

## The gap

Virtual projects exist in the DB with their member mappings
(`virtual_project_defs` + `virtual_project_members`), but every
project-scoped query (runs list, report, tree, SSE, dashboards, RSQL)
searches only `WHERE project_id = <virtual-id>` directly. A run
uploaded under a member project (`examples-js`) is invisible when
browsing the virtual project (`Examples`). The owner's understanding
> is correct: virtual projects should look like real projects that
> aggregate and filter their members' results.

## What changes

When a project ID resolves to `kind=virtual`, the query scope expands
to `project_id IN (SELECT project_id FROM virtual_project_members
WHERE vp_id = ?)`. This applies to:
- The runs list (query/service.go)
- The report endpoints (server/routes_reports.go)
- The report tree (query/tree.go)
- The SSE stream (server/routes_live.go)
- Dashboard widgets (query/dashboards.go)
- RSQL filters (query/compile.go)
- The results list (query/service.go)
- The defect occurrence queries

The expansion is a single helper (e.g. `ScopeProjectIDs(ctx, org,
projectID) ([]string, error)`) that returns `[projectID]` for real
projects and the member set for virtual. Every consumer uses it.

## Owner's product vision (recorded verbatim, guides the design)

> "Virtual project should also be managed on Space level, each space
> (e.g. departements) defines its virtual projects. Virtual projects
> should be able to span over spaces, but currently this is not
> needed. But I can image to have personal virtual projects which span
> mutliple projects in different space (everything I work with for
> example), but this is currently not possible in the ui (but DB
> should be able to do that)."

> "Virtual project can change anytime, and still should show the
> corresponding runs .."

The DB already supports cross-space membership (the one-space write law
> is enforced at creation, not in the schema). Dynamic membership works
> by construction (the member join is live). This change wires the
> query layer to the existing model.

## Impact

internal/query/ (the scope helper + all consumers),
internal/server/ (the report/live routes that pass project IDs).
No migration needed — the schema is already correct.
