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
Every item of a case's result history (`GET /projects/{p}/testcases/{case}/results`) SHALL carry
the entry's label pairs as `labels: [{name, value}]` (name = the label kind),
deterministically ordered by (name, value) — the same shape the result document carries, so
kind-based badge display (the user-scoped badge selection) renders without a second fetch.
Entries without labels SHALL carry an empty array, never null. The pairs add no new surface:
the rows they attach to already passed the caller's visibility boundary.

#### Scenario: The wire shape is pinned

- **WHEN** a case's history lists one entry uploaded with labels `platform=Elara900` and `requirement=REQ-1` beside a label-free retry
- **THEN** the labeled entry carries exactly those two pairs (kind-ordered) and the label-free entry carries `[]`

### Requirement: Case history answers the purged state
The case-history listing (GET /projects/{p}/testcases/{c}/results) SHALL answer
the explicit purged state — the state name is `purged` — when the case's every attempt was
removed by retention: the 200 listing carries page.state = "purged" alongside the honest
zero, never a silently-empty page and never a 404 (the case row survives its runs unless the
case itself was purge-deleted). View-shaped emptiness SHALL NOT claim the state: a surviving
(even hidden) carrier run keeps the state silent — hidden is not purged — and a filter-
shaped empty is the filter's answer.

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



### Requirement: Full-text contains over failure texts

The results RSQL grammar SHALL accept `message~=<text>` and
`trace~=<text>` (contains) over result failure texts, resolving
full-text matches to dictionary hashes and joining to results through
`message_id`/`trace_id`. The operator takes a single search term;
value lists and ordering on these fields SHALL be rejected with
guidance. The dimension is ADDITIVE: structured fields and every
existing operator keep their semantics unchanged, and the predicate
composes with `;`/`,` like any other. On SQLite the term's
whitespace tokens SHALL match as case-insensitive word-prefixes
(AND-ed); on Postgres the term SHALL match as a case-insensitive
substring over the same dictionary. The predicate SHALL flow through
every results-grammar consumer (list/count/CSV, report tree, case
history) without per-surface wiring.

#### Scenario: exact matches at the owner shape

- **WHEN** a run carries 802 failed results over 145 distinct messages
  and the filter is `message~=<a distinctive term>`
- **THEN** the listing returns exactly the results whose message
  matches, in under 100 ms, with the total reflecting the match count

#### Scenario: honest empty

- **WHEN** the term matches no dictionary text
- **THEN** the listing is empty — never an error, never a fallback scan

#### Scenario: unsupported operators refuse loudly

- **WHEN** the filter is `message==x`, `message=gt=x` or
  `message=in=(a,b)`
- **THEN** the API returns 400 with the field's supported operator
  (`~=`) in the message



### Requirement: The report search box carries the message dimension

The report search box's token grammar SHALL accept `message:` tokens —
a bare term (`message:timeout`) or a quoted phrase
(`message:"connection timeout"`) — rendered as chips in the bar (the
tag-chip pattern), ANDed when several are active. Message tokens SHALL
ride the server filter (the flat fetch and the tree filter compose the
`message~=` RSQL), because the client page cap (500) is below a real
run's result count (802 at the owner shape) — only the server sees the
full set. The client-side row filter SHALL apply the tokens as well
(idempotent over the wire-filtered set).

#### Scenario: beyond the client page cap

- **WHEN** a message search matches results that sit beyond the flat
  page's 500-row load
- **THEN** the visible list still shows them (the wire filter resolved
  the full set server-side)

#### Scenario: suggestion chips

- **WHEN** the tag/message menu is open
- **THEN** it offers the run's top failure messages with counts (the
  failure census), click-to-add as a quoted `message:` chip



### Requirement: Numeric property filters use a write-time projection

Numeric comparisons on properties SHALL read a maintained DOUBLE
PRECISION projection written at ingest, not a query-time cast; junk
text SHALL never surface as an opaque 500 (Postgres) or silently
match 0 (SQLite). Untyped property equality remains string
comparison; ordering operators use the projection.

#### Scenario: Ordering by a property with junk text present

- **WHEN** a project holds results whose property value is junk text
  and the filter orders by that property
- **THEN** both dialects return the same rows with no 500 and no
  silent zero-matching



### Requirement: The compile conformance matrix

Every field kind × operator pair SHALL compile and execute on both
dialects, with property-scoped text operators (~=) and =isnull=
defined as key-absent semantics; a pair that cannot compile SHALL
fail with a 400 naming the field and operator, never a 500.

#### Scenario: A text operator on a property field

- **WHEN** a filter applies ~= to a property key
- **THEN** the response is either the matched rows or a 400 naming
  the operator and field — never a 500 from broken SQL



### Requirement: Transform plugins run outside the write transaction

The transform plugin chain SHALL execute before the SQLite write
transaction begins; a slow or failing transform SHALL NOT hold or
re-enter the write lock, and a fail-closed transform SHALL store
nothing.

#### Scenario: A slow transform during concurrent writes

- **WHEN** a transform sleeps while other results land concurrently
- **THEN** the other writes complete without blocking on the
  transform



### Requirement: The blob ledger has one owner

The blob ledger SHALL be mutated only through its owning seam, and
the reconcile SHALL count all three referrer tables (results,
run_artifacts, and the third). A blob referenced only by
run_artifacts SHALL keep its ledger row.

#### Scenario: An artifact-only reference

- **WHEN** a sweep pass encounters a blob referenced solely by a
  run_artifacts row
- **THEN** the blob's ledger row survives the reconcile



### Requirement: Confirmed-numeric fields compare numerically

The system SHALL compare literals on confirmed-numeric fields (the field
registry's numeric kind, e.g. build_order) numerically and SHALL reject
non-finite or non-decimal literals with 400.

#### Scenario: Junk literal on a numeric field

- **WHEN** a filter compares build_order to a non-numeric literal
- **THEN** the response is 400 naming the field



### Requirement: The finisher reads heartbeat-sourced activity only

The system SHALL weigh only heartbeat-sourced property values in the
live-timeout heartbeat term, so a results-file property cannot pin a
run live forever.

#### Scenario: Far-future file-sourced heartbeat

- **WHEN** a live testrun carries a file-sourced _heartbeat_at in the
  far future
- **THEN** the run still times out once its real activity lapses



### Requirement: The conformance matrix sees real rows

The system SHALL run the operator x field conformance matrix against a
populated dataset (junk, extreme, and boundary values present) on every
dialect it can reach, and SHALL report dialects it skipped.

#### Scenario: A row-level cast error

- **WHEN** a populated row would break a query shape on one dialect
- **THEN** the matrix fails naming the operator and field



### Requirement: Tree responses cache only on a complete invalidation clock
The grouped-tree response cache (keyed on the request shape plus the run's outbox marker) SHALL bypass
— never store nor serve — any tree shape whose invalidation clock is incomplete:

- defect grouping (defect state changes emit project-scoped events;
  no run marker moves);
- custom grouping tokens (their levels resolve through project
  settings, which bump no marker);
- filters referencing a milestone ENTITY dimension — `testrun.milestone`
  (name/alias match, including the @current/@previous tokens) or
  `testrun.milestone.status` — because milestone renames, status flips
  and token shifts move no run marker.

Filters over `testrun.milestone.isnull` and `testrun.verdict` (and
every results-grammar field) stay cacheable: assignment changes emit
run-scoped events, and every verdict-writing transaction (ingest,
finish + gate, hide re-derive, repair, quota row deletes) moves the
marker. The consistency law: any committed transaction that changes a
run's classic-grouped tree shape moves the run's outbox marker.


#### Scenario: A milestone-entity filter never populates the cache

- **WHEN** a tree is requested with a filter on `testrun.milestone`
  or `testrun.milestone.status`
- **THEN** the response is a per-request compute — the cache neither
  stores nor serves the shape

#### Scenario: A milestone rename changes the filtered answer

- **WHEN** a milestone-filtered tree answered non-empty and the
  milestone is renamed (an entity-level change that moves no run
  marker)
- **THEN** the next filtered tree request reflects the rename (the
  name match no longer holds), because the shape was never cached

### Requirement: The runs list batches the live badge enrich

GET /projects/{p}/testruns SHALL enrich a page's
`knownFailsResolvedSince` badges with ONE batched read over the page's
finished runs (a single query computing every row's count, grouped per
run), not one query per row. The batched read's semantics SHALL be
identical to the single-run badge (the same open/closed defect state
sets, the same per-run project and finish-snapshot boundary — each
row's badge computed in ITS project, virtual pages included). A
batch-level query error SHALL fall back to the per-row reads (the
additive-badge posture: one bad read logs and skips badges; the rows
always serve).

Rationale (fix-list-performance F2, fable review PG-3): the per-row
enrich is an N+1 over the page — ≤51 queries per request; on Postgres
at a 50k-result run the per-row badge query seq-scans test_results
(347–625ms per page measured, the review's PG-3). One batched query
collapses the round trips and scans the page's failing results once.

#### Scenario: One query for the page

- **WHEN** a page of finished runs is listed
- **THEN** every row's `knownFailsResolvedSince` comes from a single
  batched query whose counts equal the per-row badge's counts for the
  same rows (pinned by a parity test across defect states and link
  levels)

#### Scenario: The batch degrades to per-row on error

- **WHEN** the batched read fails at the query level
- **THEN** the enrich falls back to per-row reads, a failed per-row
  read omits only that row's badge, and the page still serves

#### Scenario: Live runs stay untouched

- **WHEN** the page contains live runs (no finish snapshot)
- **THEN** they are excluded from the batch and carry no badge, as
  before
