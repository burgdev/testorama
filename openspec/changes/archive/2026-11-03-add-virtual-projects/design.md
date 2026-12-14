# Design — add-virtual-projects (backend slice 1)

## D1 — Identity: virtual ids are prefixed, one resolver, fail-closed

A virtual project's id is minted as `vp_<12 hex>` — the `vp_` prefix
makes it structurally distinguishable from every caller-chosen real
project id, so no lookup ambiguity exists anywhere. Resolution is ONE
seam: the server owns a `query.VirtualStore` (migration 00021) and
wires three consumers from it:

- `query.Service.Virtual` — the query-plane resolver (like `Standing`);
- `auth.MiddlewareConfig.ResolveVirtualProject` — raw member lookup for
  the access check + read-only surface enforcement;
- the SSE handler's topic fan + the projects-list merge.

Every consumer resolves through a shared 15 s TTL cache (the standing
cache precedent — mutations invalidate in-process; cross-node within
TTL). A store error fails CLOSED: reads refuse (500
`virtual-unavailable`), the middleware refuses the request.

## D2 — Composition at the WHERE seam, per member row

The existing standing-filter seam composes one boundary per project.
A virtual project has no boundary OF ITS OWN; instead every read
expands `project_id = ?` into:

```sql
(<alias>.project_id IN (effective members) AND (<virtual predicate>))
AND ( ( <alias>.project_id = m1 AND (<m1 boundary>))
   OR ( <alias>.project_id = m2 )            -- unbounded member
   ... )
```

The effective member set is per principal: a member the principal has
no access to contributes NOTHING (excluded — not unrestricted; the
"no role = invisible" law), an accessible member contributes its own
standing boundary (nil = unrestricted). By construction the viewer sees
exactly the union of what they may see in each member, narrowed by the
virtual predicate — the same security property as the D5 seam (an AND
on the compiled WHERE cannot be widened by user-supplied RSQL). An
effective set of zero members compiles to `1=0` (defense in depth; the
middleware already 404'd no-leak).

Per-member boundaries are computed server-side (the resolver has the
principal + `EffectiveAccess`), reusing `standingCache.boundary` per
member — parse once per TTL window, identical failure classes
(`visibility-invalid` / `visibility-unavailable` fail closed).

## D3 — Read-only by route classification, not per-handler vigilance

Writes on a virtual project refuse 400 `virtual-project-readonly` with
pointed guidance (triage/defects/requirements/uploads/settings stay in
real projects). Enforcement is ONE table in the auth middleware: a
KindProject route on a virtual id is served only when its scope is
`<resource>:read` with resource in the slice-1 read set (testruns,
results, testcases, properties, facets, dashboards, query); every other
scope — all writes, and read surfaces whose data is real-project-owned
(triage, defects, mutes, requirements, filters, project-settings,
metrics, snapshots, tracker, links) — refuses uniformly. The coverage
table below is the honest enumeration of what routes through the seam,
what bypasses by construction, and what refuses.

## D4 — Admin-only CRUD + the audit endpoint

The proposal says "CRUD by maintainer/admin, CREATE = admin". A virtual
project is an instance-level object spanning projects; per-project
maintainers have no instance-wide authority, so slice 1 tightens CRUD
to the admin plane (KindGlobal, `virtual-projects:read|:write` scopes
in `adminResources` — `read:*` never unlocks it). The visibility audit
(`GET /api/v1/admin/virtual-projects/{id}/visibility`) rides the same
plane: per user and per group, the effective member coverage (sees /
missing), plus the inverted per-member gap list — the exclamation-
marker data. Decision recorded for a later slice: introduce an
instance-maintainer notion if maintainers must self-serve.

## D5 — Surfaces

- **Lists/groups/counts/CSV** (testruns, results, cases, history,
  properties, facets, suggest): the shared WHERE builders
  (`compileTestRunWhere`, `resultsWhere`, `caseWhere`, …) take the
  resolved scope — one edit per builder, every derived surface inherits
  (honest counts: totals are computed post-AND).
- **Run-keyed entry points** (run detail, results/tree under a run,
  report viewers, the SSE frame gate): `RunVisible` itself resolves the
  scope — a run exists in a virtual project iff its real project is an
  effective member and it clears that member's boundary and the virtual
  predicate. An out-of-scope run is an honest 404.
- **Rows render with their REAL project**: `testRunCols` already
  selects `l.project_id`; group-by-member is the registry's `group`
  key (`group_by=group`) — no new grammar.
- **SSE**: `project.<vp>` topics fan over the effective member topics
  at subscribe time (middleware admission: ≥1 member); the frame gate
  then gates per member exactly as today; replay matches member topics.
- **Dashboards**: list/get on a virtual project answer honestly empty
  (no rows exist for the id); widget data stays keyed by dashboard id
  (a real project's row). Dashboard writes refuse 400.
- **Metrics, snapshots**: NOT virtualized in slice 1 (their query
  planes live outside this lane's zone and bind their own project
  equality) — they refuse 400 with guidance. Enumerated bypassed-honest
  in the coverage table and the spec.

## D6 — Pragmatic alternative documented, not competing

If the only need is one combined report, one real project + a `repo`
label per upload already delivers it (tree group-by + filters). The
how-to page states when virtual projects are the right tool (repos must
stay separate projects: independent history, permissions, lifecycle).
