# query-api Specification

## Purpose
TBD - created by archiving change add-query-live-api. Update Purpose after archive.
## Requirements
### Requirement: RSQL filtering
List endpoints SHALL accept an RSQL `filter` with standard FIQL operators over built-in
fields (lifecycle/verdict vocabulary) and test run properties; key-scoped predicates are
inner-join for every operator; malformed filters return 400 with token/position detail.

#### Scenario: Negation on absent property
- **WHEN** filtering `branch!=main`
- **THEN** test runs without a branch property are excluded (documented semantics)

#### Scenario: Guard rails
- **WHEN** a group-by exceeds 10k distinct keys, an `=in=` list exceeds 1000 values, or
  offset exceeds 100k
- **THEN** the API returns 400/413/400 respectively with guidance (use facet / cursor)

### Requirement: Export
`&format=csv` SHALL bypass paging and stream the full filtered result (server cap 100k rows).

#### Scenario: Export large result
- **WHEN** a filter matches 5 000 test runs and CSV is requested
- **THEN** the response streams 5 000 rows ignoring limit/offset

### Requirement: Case-history rows carry their labels

Every item of a case's result history
(`GET /projects/{p}/testcases/{case}/results`) SHALL carry the
entry's label pairs as `labels: [{name, value}]` (name = the label
kind), deterministically ordered by (name, value) — the same shape the
result document carries, so kind-based badge display (the
user-scoped badge selection) renders without a second fetch. Entries
without labels SHALL carry an empty array, never null. The pairs add
no new surface: the rows they attach to already passed the caller's
visibility boundary.

#### Scenario: The wire shape is pinned

- **WHEN** a case's history lists one entry uploaded with labels `platform=Elara900` and `requirement=REQ-1` beside a label-free retry
- **THEN** the labeled entry carries exactly those two pairs (kind-ordered) and the label-free entry carries `[]`

### Requirement: Case history answers the purged state
The case-history listing (GET /projects/{p}/testcases/{c}/results)
SHALL answer the explicit purged state — the state name is `purged` —
when the case's every attempt was removed by retention: the 200
listing carries page.state = "purged" alongside the honest zero, never
a silently-empty page and never a 404 (the case row survives its runs
unless the case itself was purge-deleted). View-shaped emptiness SHALL
NOT claim the state: a surviving (even hidden) carrier run keeps the
state silent — hidden is not purged — and a filter-shaped empty is the
filter's answer.

#### Scenario: every attempt died with its runs
- **WHEN** a case's runs were purged by the retention sweep (or the result-row ladder
  emptied it of carriers) and the history is read
- **THEN** the listing answers 200 with page.state "purged" over the empty page, proving
  attempts existed via the case's aggregate row

#### Scenario: hidden is not purged
- **WHEN** the case's only surviving carrier run is hidden and the visible history is empty
- **THEN** the listing answers the ordinary empty page (no state), and ?show=hidden
  restores the attempt with no state either

### Requirement: latest_per_group query parameter

The testruns list (and its CSV export) SHALL accept
`latest_per_group=1` together with `group_by=<kind>`: each group
collapses to its newest row server-side. The parameter is composable
with `filter` and `order`.

#### Scenario: CSV respects the collapse

- **WHEN** exporting with `group_by=branch&latest_per_group=1`
- **THEN** the CSV contains one row per group (its newest)

> Note: this delta is the seam the web lane sends today; the
> server-side implementation belongs to the query-plane lane
> (add-query-builder-v2 task 5.1, BLOCKED there).

### Requirement: Upload lease state on the run row

The testRuns list and detail rows MUST expose the derived lease state
without client-side heuristics: `uploading: true` iff the run is live
and its lease was refreshed within the grace window (the heartbeat
timeout), plus the raw `leaseRefreshedAt` timestamp. Client-side
`ended?`-class inconsistency flags stay reserved for genuinely
inconsistent rows (live, no warm lease, stale recorded end time) —
never for leased runs.

#### Scenario: Runs list carries uploading

- **WHEN** a live run's lease was refreshed within the grace window
- **THEN** the runs list and detail rows answer `uploading: true` and
  the lease refresh timestamp

#### Scenario: Cold lease is not uploading

- **WHEN** a live run's lease refresh is older than the grace window
- **THEN** the row answers `uploading: false` (the finisher owns the
  honest lapse)

