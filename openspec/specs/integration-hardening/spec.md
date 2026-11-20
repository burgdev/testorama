# integration-hardening Specification

## Purpose
TBD - created by archiving change add-integration-hardening. Update Purpose after archive.

## Requirements

### Requirement: The regression baseline map
Every user-found integration bug SHALL be pinned by a regression test in
the cheapest tier that reproduces it, and the map (bug → pinning test,
name and file) SHALL live in one auditable place
(`internal/server/it_regression_baseline_test.go`). A map entry naming a
test that does not exist at the tree is a defect of the map; the map is
audited against the tree whenever the baseline changes.

#### Scenario: A new user-found integration bug lands

- **WHEN** an integration-level bug is found by a user
- **THEN** the fix's lane adds a regression pin in the cheapest tier that reproduces it and updates the map entry; the pin fails before the fix and passes after

#### Scenario: The map goes stale

- **WHEN** a pinned test is renamed or removed
- **THEN** the map is updated in the same change; a map entry naming a nonexistent test is treated as a broken pin


### Requirement: UI paths are a subset of the API golden
Every `/api/v1/...` request the web SPA can emit SHALL exist in the
committed OpenAPI golden (`api/openapi-v1.json`) as the same
(method, path-shape) pair. Extraction is lexer-based (comments skipped,
template interpolations normalized to path segments with ternary
alternatives expanded), covering string and template literals in
scripts and path-carrying attributes in templates. In-flight routes
riding an open openspec change MAY sit in a self-cleaning allowlist
whose entries name their owning change; an entry whose route has landed
in the golden fails the test until removed.

#### Scenario: The API renames a route the UI still calls

- **WHEN** a route the UI emits is renamed or removed from the golden
- **THEN** the contract test reds with the exact file:line of the UI call site

#### Scenario: The UI calls an undocumented surface

- **WHEN** a view or store emits a request against a path absent from the golden
- **THEN** the contract test reds — no silent undocumented-contract growth

#### Scenario: A consumer surface loses its wiring

- **WHEN** a core consumer surface (testruns list/detail, results, tree, cases, dashboards data, suggest, metrics) has no live UI call site
- **THEN** the reverse smoke reds — the hand-written-path failure mode cannot hide behind an empty view


### Requirement: Foreign-id ownership matrix
For every parameterized `/projects/{project}/...` API route — derived from the golden route table, so the matrix cannot silently shrink when routes are added — a request carrying a resource id that EXISTS under a different project SHALL answer
404 (or the route's documented non-404 contract: idempotent purge, upsert into the caller's
own namespace, honest empty list), and the response body SHALL NEVER carry the foreign
resource's data (leak markers assert the negative). Params the seed bundle cannot resolve
fail the matrix run — a new parameterized route MUST grow a seed.

#### Scenario: The lying 200 class

- **WHEN** a handler serves another project's row for a foreign id
- **THEN** the matrix reds twice: the status is neither 404 nor a documented accept, and the foreign marker appears in the body

#### Scenario: Hidden and deleted ids

- **WHEN** a resource is hidden or deleted under its owning project
- **THEN** its id answers 404 from the foreign project AND (for reads) from its own project without `?show=hidden`; a deleted id is dead everywhere

#### Scenario: Known gap discipline

- **WHEN** a route temporarily accepts a non-404 answer that leaks classification (existence/kind oracle)
- **THEN** the acceptance carries a KNOWN GAP note naming the defect and the removal condition; the gap is reported to the orchestrator as a fix-first candidate

### Requirement: Conservation invariants at the ingest→synthesis seam
After EVERY mutation path (batch upload, changed-content re-upload, explicit create+post+finish, result hide/unhide/delete, run hide/unhide/delete, snapshot export→corrupt→import replay), the stored run counters SHALL equal
an independent recomputation from the raw result rows (per-case latest visible attempt wins;
hidden attempts never happened; a case whose attempts disagreed is flaky) and the API SHALL
serve exactly the stored numbers. Every ingested attachment ref SHALL surface in the
synthesized result doc — top-level, step-nested at any depth, staged before/test/after, and
deduplicated same-content aliases — with step-scoped refs folded inline into their step's
children; every attachment link the doc surfaces SHALL resolve to the exact ingested bytes
(content-addressed), never a placeholder. Every history entry SHALL satisfy the viewer's
date predicate (stop > 0, or start > 0 and duration > 0).

#### Scenario: A mutation path forgets to re-derive

- **WHEN** any handler writes result rows without re-deriving the run's counters
- **THEN** the seam assertion reds: stored ≠ recomputed, regardless of which handler wrote the rows

#### Scenario: A step-nested attachment is dropped

- **WHEN** an allure2 result attaches files inside nested steps or staged before/after groups
- **THEN** every ref appears in the synthesized doc (inline in its step, and in the attachments array) with byte-exact blob content

#### Scenario: Snapshot import restores corrupted counters

- **WHEN** a project's stored counters are corrupted and the snapshot is re-imported
- **THEN** runs holding hidden results re-derive their counters to the recomputed truth

### Requirement: Migration completeness for statically referenced tables
Every table name statically referenced in the Go sources' SQL (FROM/JOIN/INTO/UPDATE/TABLE, case-sensitive keywords, comments stripped) SHALL have
a CREATE TABLE in `internal/db/migrations/` or be an explicitly recorded exception (goose
bookkeeping tables, composed CTE scaffolds). A referenced-but-never-created table fails the
test before the query can 500 in production; created-but-unreferenced tables are fine
(dynamic/janitor use).

#### Scenario: The requirements-missing-table class

- **WHEN** a runtime query references a table no migration creates
- **THEN** the completeness test reds at commit time with the first reference site (file:line)
