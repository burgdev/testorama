# Tasks — add-virtual-projects (backend slice 1)

## 1. Schema + store

- [x] 1.1 Migration 00021: `virtual_projects` (id, name, predicate,
      position, timestamps, created_by) + `virtual_project_members`
      (vp_id, project_id FK CASCADE, position) — members as a table
      (reverse lookups: SSE fan, audit, project-delete cascade)
- [x] 1.2 `query.VirtualStore`: CRUD (validate name, ≥1 member,
      members exist as REAL projects — virtual-of-virtual refused,
      dedupe + order, predicate parses as testRun RSQL), resolve by id,
      list with substring search; `vp_`-prefixed minted ids

## 2. Query-plane seam (internal/query)

- [x] 2.1 `VirtualScope`/`VirtualMember`/`VirtualResolver` types +
      `Service.Virtual` field; `resolveScope` fail-closed (store error
      → 500 virtual-unavailable; predicate no longer parsing →
      visibility-invalid); zero effective members → `1=0`
- [x] 2.2 `pscope.projectWhere(alias)` — real `alias.project_id = ?` /
      virtual member-IN + predicate; `scopeBoundary` — real
      visFragment / virtual per-member OR (boundary SQL stays `l`-alias
      scoped like every standing fragment)
- [x] 2.3 Surfaces routed through the scope: testRun list/groups/
      counts/CSV (`compileTestRunWhere`), run detail, results + tree +
      counts/CSV (`resultsWhere` + scope-aware run existence), cases
      list/count/CSV (`caseWhere` + virtual case-visibility fragment),
      case history, properties (both CTE aliases), facets, suggest
      (keys + values), `RunVisible`/`RunProject` consumers,
      `filterAST` (virtual: explicit AST only — boundaries compose at
      the builders), `RunBoundary` refuses virtual (fail-closed)
- [x] 2.4 Group-by-member available via the registry `group` key;
      rows carry their real `projectId` (already selected)

## 3. Auth + server (internal/auth, internal/server)

- [x] 3.1 `virtual-projects:read|:write` scopes + adminResources;
      admin-plane routes registered (CRUD + visibility audit)
- [x] 3.2 Middleware: `ResolveVirtualProject` hook — ≥1-member access
      (404 no-leak), GrantsIn-any-member scope check, slice-1 read-set
      table (everything else 400 virtual-project-readonly with pointed
      guidance), events-topic admission for `project.<vp>`
- [x] 3.3 `server/virtual.go`: store wiring, TTL-cached resolvers
      (query-plane per-principal effective members + per-member
      boundary via standingCache; middleware raw members; SSE fan;
      projects-list merge with `kind:"virtual"` + effective member
      count)
- [x] 3.4 `routes_virtual.go`: CRUD handlers + `GET …/{id}/visibility`
      (per user/group sees/missing + per-member blind lists — group
      roles + direct assignments resolved per member); routes() mount
      line [FLAGGED shared wiring]
- [x] 3.5 SSE: `project.<vp>` topics expand to effective member topics
      before Subscribe (gate + replay inherit per-member boundaries)

## 4. Docs + spec

- [x] 4.1 `docs/how-to/virtual-projects.md` (+ zensical nav): creating,
      the read-only law, partial-visibility markers, honest counts law,
      the pragmatic one-project+repo-label alternative
- [x] 4.2 OpenAPI: admin virtual-project routes documented; golden
      regenerated (`just openapi`)
- [x] 4.3 Spec deltas: `virtual-projects/spec.md` (ADDED requirements
      incl. the coverage table requirement + bypassed-honest list)

## 5. Verification

- [x] 5.1 `internal/query/virtual_test.go`: fragment composition
      (members+predicate, per-member boundary OR, zero-member 1=0,
      both-groups union, write-refusal constants)
- [x] 5.2 `internal/server/it_virtual_test.go`: end-to-end — union
      lists across members, per-member standing-filter composition,
      both-groups union, predicate narrowing, write refusals 400,
      bypassed-honest surfaces 400, SSE fan, projects-list badge,
      audit endpoint coverage, no-leak 404 for zero-access principals
- [x] 5.3 Gates: `just testf 'TestVirtual'` on touched packages (race),
      `just build`, `just check fast` scoped, vocabulary gate,
      `just openapi` regenerated
