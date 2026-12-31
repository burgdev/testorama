# api-query Specification

## Purpose

The query and read plane: RSQL filtering, export, case history and full-text search, the SSE live transport, and the typed-dimension system behind typed comparisons.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `query-api` — 17 requirements — the RSQL read plane, export, conformance matrix, caching laws
- `live-events` — 4 requirements — the multiplexed SSE live transport and finish detection
- `typed-dimensions` — 3 requirements — the property and label-kind type system behind typed RSQL — secondary: typing serves analytics and the settings registries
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

GET /projects/{p}/testruns SHALL enrich a page's `knownFailsResolvedSince` badges with ONE probe per project of the page (whether any defect of that project sits resolved with its close time (the single-run badge's: `fixed_at`, else `verified_at`, else `updated_at`) after the oldest `finished_at` among that project's finished runs on the page) and then, for the projects the probe answers some, ONE batched read over their finished runs (a single query computing every row's count, grouped per-run), never one query per row while a batch succeeds. The batched read's semantics SHALL be identical to the single-run badge (the same open/closed defect state sets, the same per-run project and finish-snapshot boundary: each row's badge computed in ITS project, virtual pages included; a failing result counts once however many qualifying defects link it). A probe-level or batch-level query error SHALL fall back to the per-row reads (the additive-badge posture: one bad read logs and skips badges; the rows always serve).

Rationale (fix-list-performance F2, fable review PG-3): the per-row enrich is an N+1 over the page, ≤51 queries per request; on Postgres at a 50k-result run the per-row badge query seq-scans test_results (347–625ms per page measured). One probe plus one batched query collapses the round trips and scans the page's failing results only when a resolved defect can produce a badge.

#### Scenario: One batch for the page

- **WHEN** a page of finished runs is listed whose projects each hold a defect resolved after their oldest finish
- **THEN** every row's `knownFailsResolvedSince` comes from the probe and a single batched query whose counts equal the per-row badge's counts for the same rows (pinned by a parity test across defect states and link levels)

#### Scenario: The batch degrades to per-row on error

- **WHEN** the probe or the batched read fails at the query level
- **THEN** the enrich falls back to per-row reads, a failed per-row read omits only that row's badge, and the page still serves

#### Scenario: Live runs stay untouched

- **WHEN** the page contains live runs (no finish snapshot)
- **THEN** they are excluded from the probe and the batch and carry no badge, as before

### Requirement: Multiplexed SSE stream
GET /api/v1/events SHALL carry all subscribed topics on one stream with canonical event
names (spec 01 registry), view-only progress events, and Last-Event-ID resume from the
event outbox. Every event the stream carries SHALL be reached however or whenever
it was written: the stream's cursor is the greatest identifier it has
seen, so every outbox identifier SHALL carry its writing millisecond as
the prefix (time-ordered, never random) and an ops alarm or a run pin or
unpin event never silences an event written in a later millisecond
(`fix-outbox-random-id-strand`). An installation that already holds events
written with a random identifier SHALL be repaired when its schema is
next migrated (at start by default; where start-up migration is off, by
the out-of-band migration, after which the live event stream resumes at
the server's next start):
every such event whose identifier sorts more than a day above the moment
it was written is removed and the stream's reading position becomes the
newest remaining event, so the next event whose identifier sorts above it
is carried to a stream opened after the repair (a genuine event a clock
wrote ahead stays the newest and holds the stream until the clock passes
it — it is never removed; a stream whose last event is a removed one
receives nothing after it reconnects either — both clients re-send that
last event id — until a reload opens a fresh stream; a separate change
resets it); the owner's call, so that no flood of stale notifications
follows: the events left behind before the repair are not sent later.

#### Scenario: Resume after reconnect
- **WHEN** a client reconnects with Last-Event-ID within the outbox window
- **THEN** missed events for its topics are replayed in order

#### Scenario: Outbox overflow
- **WHEN** the reconnect point is older than the outbox window
- **THEN** the server emits `resume: reset` and the client refetches full state
- **AND** the reset is one event frame whose event name is `resume:reset` (one word on the wire; the spaced token above names it), whose data
  carries the action `reset` and a reason and which carries no event id; the server emits it
  under that one name and every client — the web live store and the TUI's
  stream reader — acts on exactly that name

#### Scenario: A reconnect point above the newest retained event
- **WHEN** a client reconnects with a Last-Event-ID greater than the newest event the outbox retains (the server never issued such an id: only a removed event or a restored database puts a client there)
- **THEN** the server emits the reset frame under the same name, replays nothing, clears that client's reading position so every event written afterwards is carried to it live, and the client refetches full state and keeps applying the live frames

#### Scenario: The reset frame reaches every client
- **WHEN** the server writes the reset frame and a web live store or a TUI stream reader receives its bytes
- **THEN** the web live store fires every consumer's refetch advisory — the same advisory each (re)connect fires, which each view answers with its own true-up — and the TUI's stream reader signals its refetch and drops its resume cursor, and both keep streaming; and the server's frame name, the web store's name and the TUI reader's name are one and the same name

#### Scenario: An alarm or pin event never silences the stream
- **WHEN** an ops alarm is raised or a run is pinned or unpinned and a later event lands in the outbox
- **THEN** the stream carries the alarm or pin event and the later event, in writing order across milliseconds, and the cursor stays inside the time-ordered identifier range

#### Scenario: An installation that already holds randomly identified events streams again after its next start
- **WHEN** an installation holding events written with a random identifier starts after the repair
- **THEN** every such event whose identifier sorts more than a day above the moment it was written is removed, the stream's reading position is the newest remaining event, and the next event whose identifier sorts above it is carried to a stream opened after the repair (one whose last event was a removed one is not carried, reconnects included, until a separate change resets it)

**Non-goal (this change):** multi-replica T2 fanout — single-node stream; the shared
outbox/Redis constraint lands with T2 (spec 05).

### Requirement: Finish detection

The staleness finisher's activity inputs MUST include the upload lease
refresh timestamp alongside creation, latest batch completion, and
heartbeat; the heartbeat endpoint MUST also refresh an open upload lease
(an open lease is uploader liveness — a heartbeating uploader keeps its
lease warm through long quiet phases). The timeout CLAIM MUST re-prove
staleness at UPDATE time with the same last-activity predicate and the
sweep's own cutoff: a lease or heartbeat refresh landing between the
stale SELECT and the claim MUST leave the run live (RowsAffected 0,
no testrun.finished event, no spurious timeout finish).

#### Scenario: A dead uploader lapses

- **WHEN** an uploader dies mid-session and its lease stops refreshing
- **THEN** the staleness finisher fires the timeout inside the grace
  window and the run ends with finish_reason timeout

#### Scenario: A refresh wins the SELECT-to-claim race

- **WHEN** a run is selected as stale and a lease/heartbeat refresh
  lands after the SELECT but before the claim UPDATE
- **THEN** the claim matches zero rows, the run stays live, and no
  testrun.finished event is emitted; a still-stale run claimed with the
  same cutoff finishes with reason timeout

### Requirement: Per-batch summary event

Every committed ingest batch SHALL emit exactly one `batch.ingested`
outbox event carrying the testrun id, the batch id, the file and
result counts, and the run's post-batch counters — and the SSE plane
(the live tail AND the Last-Event-ID replay) SHALL broadcast exactly
that one summary frame per committed batch, never one frame per
result: `result.ingested` outbox rows stay in the outbox (direct
outbox tailers — triage, notify, tracker — keep consuming them) but
never ride the SSE wire. The subscriber buffer behavior (1,024 frames,
drop-and-reconnect on overflow) and the replay window (4,096 rows) are
unchanged; a batch of N results must not overflow a healthy
subscriber, whatever N.

Rationale (Block 5 B5-06): a committed 50k batch used to fan out 50k
per-result frames in one burst — instant overflow of the 1,024-frame
subscriber buffer and a guaranteed `resume: reset` against the
4,096-row replay window. With chunked uploads the commit cadence is
per-chunk; one summary frame per batch carries the same information
(counts + counters) at O(1) frames.

#### Scenario: A committed batch announces itself

- **WHEN** an ingest batch commits (any transport)
- **THEN** the outbox carries one `batch.ingested` event for it with
  the batch id, file/result counts and the run's counters

#### Scenario: One frame per batch on the wire

- **WHEN** a batch of N results commits while a subscriber watches the
  run's or project's topic
- **THEN** the subscriber receives exactly ONE `batch.ingested` frame
  for it and ZERO `result.ingested` frames, whatever N

#### Scenario: Replay coalesces identically

- **WHEN** a client reconnects with a Last-Event-ID inside the window
  and the missed window contains per-result rows
- **THEN** the replayed stream carries the coalesced frames (one per
  batch), never the per-result flood; frame ids still advance past
  every skipped row

#### Scenario: Direct outbox tailers are unaffected

- **WHEN** the triage consumer, notify router or tracker plane tails
  `event_outbox`
- **THEN** per-result `result.ingested` rows are still there, in id
  order, unchanged

#### Scenario: Unknown consumers are unaffected

- **WHEN** a consumer that predates `batch.ingested` receives it
- **THEN** the frame is ignored (unknown event types never break the
  stream contract)

### Requirement: The shared live transport defaults to the platform fetch
The web client's shared live connection (the fetch-based SSE transport) SHALL use
the platform `fetch` when no test fetcher is injected: a healthy deployment MUST reach the
SSE stream on first connect, and the polling fallback MUST engage only after genuine
transport failures (proxy-stripped streams, server down), never because no fetcher was
provided. Injected fetchers keep precedence (tests and sandboxed environments).

Rationale (fix-list-performance F1): the store required an injected
fetcher but no production caller passed one — every live page's
`connect()` threw synchronously, four instant "failures" tripped the
poll fallback within ~2s, and every open tab refetched the full runs
list every 3s forever (38 identical list GETs measured in 64s on an
idle page; at the review's bar scale each poll costs 347–625ms of DB
time — PG-3).

#### Scenario: SSE-first with no injected fetcher

- **WHEN** a consumer subscribes without a fetcher and the events
  endpoint is reachable
- **THEN** the connection uses the platform fetch, reaches conn=live,
  and no poll timer is created

#### Scenario: The poll fallback still guards broken streams

- **WHEN** the events endpoint genuinely fails repeatedly
- **THEN** the fallback poll engages exactly as before (re-probing
  SSE every 5th tick), and recovers to SSE when the stream returns

### Requirement: One type system for property keys and label kinds

One typed registry SHALL cover BOTH run property keys and label kinds:
the `property_keys` registry (beside `label_kinds`, which gains the same
type column) types them with the enum
text|int|float|semver|date|enum|commit. Types SHALL auto-infer on first
seen (int: `-?\d+` within int64; float: any other parseable decimal incl.
scientific, with nan/inf/hex-float refused; semver: the semver grammar
with prerelease/build; date: ISO 8601 / RFC 3339 / yyyy-MM-dd / epoch
seconds (10-digit) / epoch millis (13-digit), stored as ms; commit:
all-hex length 6-64 with ULID-shaped bodies staying text and short hashes
counting as commits; enum: <=20 distinct values in the first N runs as a
suggestion only; text fallback) and SHALL be overridable in settings — a
confirmed type is never re-inferred.

#### Scenario: Short hash is a commit, ULID is not
- **WHEN** values `abc1234` (7-hex) and `01ARZ3NDEKTSV4RRFFQ69G5FAV`
  (ULID body) are first seen
- **THEN** the key infers commit and text respectively — equality/filter
  only on commits, never numeric sort

#### Scenario: Confirmed types stick
- **WHEN** a user confirms a key as date and later values arrive that
  would infer int
- **THEN** the confirmed date type wins; no re-inference ever runs on a
  confirmed key

### Requirement: Named-group regex derivation with the semver preset
A typed key SHALL accept an optional regex with named groups; each group
registers as a queryable derived field (parent key, group name, group
type) materialized as projection rows on parse, and the semver preset
SHALL provide major/minor/patch int groups out of the box (so
`version.major > 1` works on `1.2.3-rc.4` unconfigured).

#### Scenario: The user's major.minor falls out free
- **WHEN** key `version` carries `1.2.3-rc.4` and the semver preset
- **THEN** `version.major == 1` and `version.minor == 2` resolve as int
  comparisons in RSQL without any user-written regex

### Requirement: Typed RSQL comparisons
RSQL SHALL honor the confirmed registry type for comparisons (`>`
`<` `==` on typed keys and derived fields: semver-aware version
comparison, date comparison on stored ms, git.commit equality) instead of
lexical text ordering.

#### Scenario: Version comparison is semver, not lexical
- **WHEN** a filter reads `version>1.9.0` and a run carries
  `version=1.10.0`
- **THEN** the run matches (1.10 > 1.9 numerically), where lexical text
  ordering would have excluded it

### Requirement: The defect filter accepts a title text field

`GET /projects/{p}/defects?filter=` SHALL resolve a `title` field in
the defect grammar (`defectFields` in `internal/query/fields.go`) as a
text field of a new `kText` kind, compiled in
`internal/query/compile.go`: `~=` only, one term, `defects.title LIKE ?
ESCAPE '\'` with the existing `escapeLike`, because no plain-column
contains arm exists today (a `kString` field has no `~=` case and
answers 400). `title~=word` SHALL match the defects whose title contains
`word` through the same predicate `?q=word` applies today in
`internal/triage/defects.go` (`title LIKE ?`, the term between two
percent signs: case-insensitive on SQLite, case-sensitive on Postgres,
per dialect, exactly as `?q=` is; never `ILIKE`, which would diverge
from `?q=`). The term's own `%` and `_` SHALL be literal under the
filter (escaped, as every `~=` term is) where `?q=` reads them as
wildcards; the two SHALL agree on every plain word. The registry SHALL
stay closed (an unknown key still answers 400), `title` with any
operator but `~=` SHALL answer 400, no handler shall change, and `?q=`
SHALL keep its behaviour.

#### Scenario: A title term narrows like the search

- **WHEN** the registry is read with `filter=title~=card` and again
  with `q=card`
- **THEN** both responses list the same defect ids in the same order
  (the two SERVER reads of the defect feed: the suggestion and the
  mute rows are the client's pass, the web-ui-defects delta's scenario
  "Bare words keep the suggestions and the mutes")

#### Scenario: A title term composes with the structured terms

- **WHEN** the registry is read with
  `filter=title~=card,status==known`
- **THEN** only the known defects whose title contains "card" are
  listed

#### Scenario: The registry stays closed

- **WHEN** the registry is read with `filter=tittle~=card` (a near-miss
  key: one letter added), or with `filter=title==card` (the one
  operator the text field lacks)
- **THEN** the API answers 400 naming the key or the operator, as before

### Requirement: The runs grouping joins each declared CTE by its own name

The runs grouping behind `group_by` and `groupBy` SHALL join every CTE it
declares exactly once, by the name it was declared with. The testruns
list (`GET /projects/{p}/testruns`) and the widget batch
(`POST /projects/{p}/dashboards/data`) answer through one grouping engine
whose `WITH` clause names each CTE by its KEY's index; a builtin
column level (`verdict`, `lifecycle`, `external_ref`, …) declares no CTE
and SHALL NOT shift the names of the CTEs declared after it. Every ordered
grouping of one to three levels over the supported dimensions (builtin
columns, run properties, registry label kinds) SHALL answer 200 within the
guard rails (a group-by over 10k distinct keys stays the 400 of RSQL filtering's Guard rails) with its
groups on both surfaces; no order SHALL answer 500 that differs from a
working order only in the order of its levels, on SQLite or on Postgres.

Rationale (fix-grouped-cte-join, the dashboards' UI review F1): the
engine named its CTEs by the KEY's index but joined them by the CTE
slice's position — a builtin key at level 1 declared no CTE, so the first
join named `g0`, a table the `WITH` never declared (`no such table: g0`;
`relation "g0" does not exist`); a column in the middle of three levels
named `g1`. Fourteen ordered pairs were tried on the demo: six refused.

#### Scenario: A column then a property answers (the review's six)

- **WHEN** `group_by` is one of `verdict,PLATFORM`, `verdict,env.os`,
  `lifecycle,PLATFORM`, `external_ref,PLATFORM`, `verdict,RUN_INDEX`,
  `external_ref,build.name`
- **THEN** the testruns list and a runs counts-bar under the same
  `groupBy` both answer 200, and every group carries both levels' values

#### Scenario: A column then a label answers

- **WHEN** `group_by` is `verdict,label.env` and `label.env` is a
  confirmed registry kind
- **THEN** both surfaces answer 200 with the groups of the label join,
  as `label.env,verdict` already did

#### Scenario: A column in the middle of three levels answers

- **WHEN** `group_by` is `PLATFORM,verdict,env.os` (or
  `verdict,PLATFORM,env.os`)
- **THEN** both surfaces answer 200 and every level constrains the
  groups: a testrun carrying `PLATFORM` but not `env.os` is in no group

#### Scenario: The working orders keep answering

- **WHEN** `group_by` is the reverse of any order above, or a
  column-only order (`verdict,lifecycle`, `lifecycle,external_ref`)
- **THEN** both surfaces answer 200 as before the fix

#### Scenario: Both surfaces, one answer

- **WHEN** the same `group_by` is asked of the testruns list and of a
  runs counts-bar in the widget batch
- **THEN** the buckets equal the list's groups in number and in testrun
  counts

### Requirement: The order of the grouping levels changes no count

A grouping level SHALL count the testruns its dimension's law names, in every position: a
builtin column level every testrun of the filtered set; a run-property level the testruns
carrying that property; a registry label level the testruns whose latest results carry a
value of the kind. The same unordered levels SHALL answer the same testrun counts in
either order. A testrun without a value at a property or label level SHALL join that
level's no value group (see "The no value group" below) and SHALL NOT vanish from the
answer: the owner's ruling of 2026-12-07 ("yes, runs without a property value should form
a 'no value' group for properties and labels alike"), which replaces the inner-join law
this requirement pinned when the valueless had no group to join.

#### Scenario: The sums are the levels' laws

- **WHEN** four testruns of six results each — three carrying `PLATFORM`, two carrying
  `env.os`, two carrying the label `env` on their latest results, one carrying no
  property — are grouped by `verdict,PLATFORM`, by `verdict,env.os`, by
  `verdict,label.env` and by `verdict,lifecycle`
- **THEN** the valued groups' testrun counts are 3, 2 and 2, each group reporting six
  results per testrun, the column level counts all 4 under its lifecycles, and every
  property or label level also answers the no value group carrying the runs without a
  value, so each level's groups together sum to 4

#### Scenario: Either order, the same sums

- **WHEN** the same testruns are grouped by `PLATFORM,verdict`
- **THEN** the groups answer the same counts as `verdict,PLATFORM`, the no value group
  included

#### Scenario: A deeper level's valueless runs sit in its no value group

- **WHEN** the same testruns are grouped by `PLATFORM,verdict,env.os` and one of the
  three `PLATFORM` testruns carries no `env.os`
- **THEN** the valued `env.os` groups hold 2, the no value group under that testrun's
  `PLATFORM` band holds 1, and the `PLATFORM` band's groups sum to its 3 (2 + 1), the
  no value level-1 band carrying the fourth

### Requirement: The badge batch probes resolved defects first

The runs list's batched badge read (`knownFailsResolvedSince`) SHALL first answer one probe per project of the page: whether any defect of that project sits in a resolved state (`fixed`, `verified`, `invalid`) with its close time (the single-run badge's: `fixed_at`, else `verified_at`, else `updated_at`) after the oldest `finished_at` among that project's runs on the page. When no defect does, every badge of the page SHALL be zero and the batch SHALL NOT read `test_results`. When some defect does, the batch SHALL drive from those defects' occurrences and case links into the page's failing results, and its counts SHALL equal the single-run badge's for every row (the same state sets, the strict `>` on the finish snapshot, the per-run project boundary). The OpenAPI text of the runs list's `top` parameter SHALL read "each group's newest N runs in the counters", the document SHALL describe `CountBucket.parts`, `WidgetDisplay.form` and `DashboardDoc.groupBy`, and `api/openapi-v1.json` SHALL be regenerated to match.

#### Scenario: A project without resolved defects

- **WHEN** a page of finished runs belongs to a project whose defects are all open
- **THEN** the batch answers zero badges from the probe alone and no query of the batch reads `test_results`

#### Scenario: A defect resolved after a finish

- **WHEN** a defect closes after one run of the page finished and the run's failing result links to it
- **THEN** the batch reports that run's badge exactly as the single-run badge does

#### Scenario: The boundary stays strict

- **WHEN** a defect's resolution time equals a run's `finished_at`
- **THEN** that run's badge is zero, in the batch and in the single-run badge alike

### Requirement: The no value group

A run of the filtered set without a value at a run-property or registry-label level SHALL
join a visible "no value" group at that level, on both grouping surfaces (the testruns
list and the widget batch's buckets). A missing value and a stored empty value SHALL be
ONE group. The group's value on the wire SHALL be the reserved key, the empty string, on
the existing fields (`Group` values, bucket `parts`); no sentinel string, no new field, no
migration. The group SHALL sort after every valued group among its siblings under the
same parent, however many testruns it holds; the valued groups SHALL keep today's order
at every level (a parent ranked by its largest leaf, no value leaves included), so a
deeper level's no value group SHALL NOT reorder its ancestors. The order SHALL read a NULL
group value as empty, so the result is the same on SQLite and Postgres. The counting law
for valued runs SHALL be unchanged. Every testrun of the filtered set SHALL sit in at
least one group at each level; a testrun counts once per distinct value it carries there
(today's multi-value law), and one carrying none sits in the no value group; where each
testrun carries at most one value and no `top` is asked, the groups SHALL sum to the
filtered set's total. A derived property key SHALL group through its derived values
(`testrun_derived`), so its runs carrying a value sit in their valued groups. A builtin column
level (`verdict`, `lifecycle`, `external_ref`, …) SHALL NOT gain the group through this
requirement; where a column value is empty the existing empty group keeps its runs and
gains only the same presentation law (last). The label level's no value group SHALL hold
the runs whose latest results carry no value of the kind.

#### Scenario: The demo's platform grouping reconciles

- **WHEN** the demo project (43 testruns, 31 without `PLATFORM`) is grouped by
  `PLATFORM`
- **THEN** the answer carries the valued groups (12 testruns) and one "no value" group
  carrying 31, and the groups' testrun counts sum to 43

#### Scenario: A missing and an empty value are one group

- **WHEN** one testrun carries `PLATFORM=''` and another carries no `PLATFORM`, grouped
  by `PLATFORM`
- **THEN** exactly one "no value" group answers, carrying both testruns

#### Scenario: A stored value never merges into the no value group

- **WHEN** a testrun carries `PLATFORM=linux`, grouped by `PLATFORM`
- **THEN** the `linux` group answers apart from the "no value" group

#### Scenario: The no value group sorts last

- **WHEN** a grouping answers where the no value group holds more testruns than some
  valued group
- **THEN** the "no value" group is still the last group at its level

#### Scenario: Column levels never gain the group

- **WHEN** the set is grouped by `verdict` or by `lifecycle`
- **THEN** no "no value" group answers (every testrun carries both), and the counts sum
  to the filtered set's total

#### Scenario: A deeper no value group never reorders the bands

- **WHEN** testruns are grouped by `PLATFORM,env.os`, where `linux` holds 10 testruns
  none of which carries `env.os`, `mac` holds 2 testruns carrying it, and some testruns
  carry no `PLATFORM`
- **THEN** `linux` ranks before `mac` at level 1, `linux`'s no value group is its last
  child, and the level-1 no value group is last

#### Scenario: A multi-valued run keeps today's law

- **WHEN** one testrun's latest results carry two values of the label kind `env` and
  another testrun carries none, grouped by `label.env`
- **THEN** the first testrun counts once in each of its two valued groups and not in the
  no value group, and the second sits in the no value group alone

#### Scenario: A NULL column value sorts last on both engines

- **WHEN** testruns without an `external_ref` are grouped by `external_ref`, on SQLite and
  on Postgres
- **THEN** their group is the last group on both engines

#### Scenario: A derived key groups by its derived values

- **WHEN** testruns carry `version` values under a semver parent and are grouped by the
  derived key `version.major`
- **THEN** each testrun carrying a derived value sits in its valued group, and only the
  testruns without one sit in the no value group

#### Scenario: The widget buckets carry the same group

- **WHEN** a runs counts-bar widget asks the same `groupBy` through the widget batch
- **THEN** the buckets equal the list's groups in number and counts, the "no value"
  bucket included

### Requirement: The empty compare on every property kind

A testrun filter comparing a property key to the empty literal (`key==''`) SHALL compile
to the empty-text compare on the key's own rows (the run properties, or the derived values
for a derived key) for EVERY property kind: an untyped key, a registry numeric field
(`build_order`), a confirmed int, float, date, enum, text, commit or semver key, and a
derived key. It SHALL answer the testruns carrying the key with an empty stored value and
SHALL NOT answer 400. Every non-empty literal and every ordering operator SHALL keep
today's typed behaviour.

#### Scenario: A numeric field's empty compare answers

- **WHEN** the testruns are filtered by `(build_order=='',build_order=isnull=true)`
- **THEN** the answer is the testruns whose `build.order` is empty or absent, with no 400

#### Scenario: A non-empty numeric compare stays numeric

- **WHEN** the testruns are filtered by `build_order==7`
- **THEN** a testrun carrying `build.order` = `7.0` matches, as today

### Requirement: A filter-only field is refused as a group level

The grouping engine SHALL admit a group level by an ALLOW-LIST and refuse every other
built-in. An admitted level is a built-in COLUMN field (one of the column kinds: a
string, number, date, boolean or vocabulary column: `verdict`, `lifecycle`,
`external_ref`, the counters and the dates), a registry label kind (`label.<kind>`), or
a run property: a bare key (one that merely starts with a refused field's name, such as
`milestone.note`, is a property and groups as one), or one of the two registry property
aliases `build_name` and `build_order`, which group as their run properties `build.name`
and `build.order` today and after this requirement. A testRun built-in of any other
kind is FILTER-ONLY: its level SHALL answer 400 `bad-group-by`, the key named in the
message, on both grouping surfaces (the testruns list and the widget batch) and on
SQLite and on Postgres, and SHALL NOT answer 500. Today the filter-only family is
`milestone` (a name, alias or `@current` / `@previous` match), `milestone.status` and
`milestone.isnull`; a kind not on the list, today's or one added later, is refused
alike. The refusal SHALL be the same in every level position. In the widget batch it
SHALL be that widget's own error (`error.code` `bad-group-by`), the other widgets' data
intact. The refused fields SHALL keep filtering, in a grouped request and in an
ungrouped one alike: the refusal is the group level's alone, never the filter's.

#### Scenario: The milestone match is refused, never a 500

- **WHEN** the testruns list is asked `group_by=milestone`, and a runs counts-bar in the
  widget batch is asked `groupBy=milestone`, on SQLite and on Postgres
- **THEN** the list answers 400 `bad-group-by` with `milestone` named in the message, the
  batch answers 200 with that widget's `error.code` `bad-group-by` naming `milestone`, and
  no answer is 500

#### Scenario: The family is refused alike, in any position

- **WHEN** the testruns list is asked `group_by=milestone.status`, `milestone.isnull`,
  `verdict,milestone` and `milestone,verdict`
- **THEN** each answers 400 `bad-group-by` naming the refused key as a whole (a message
  that names only `milestone` does not name `milestone.status`), the last two naming
  `milestone`

#### Scenario: A refused widget spares its neighbours

- **WHEN** a widget batch holds two runs counts-bars, one under `groupBy=verdict` and one
  under `groupBy=milestone`
- **THEN** the batch answers 200: the first widget carries its buckets, the second carries
  `error.code` `bad-group-by` and no data

#### Scenario: The allow-list groups as before: every column kind, the aliases, a look-alike property

- **WHEN** four testruns, three carrying `build.name` and `build.order` (two of them the
  same values), are grouped by the vocabulary columns `verdict` and `lifecycle`, by the
  string column `external_ref`, by the date column `created`, by the counter `total`,
  by the property aliases `build_name` and `build_order`, and by the run property
  `milestone.note`, which only one of them carries
- **THEN** each answers 200 with the groups and testrun counts it answered before this
  requirement (`verdict`: failed 2, passed 2; `lifecycle`: finished 4; `external_ref`
  and `created`: four groups of one; `total`: one group of four; `build_name` (`b1` 2,
  `b2` 1) and `build_order` (`7` 2, `8` 1), each with its no value group of one), and
  the property answers its one carrier under its value and the other three in the no
  value group

#### Scenario: The refused fields keep filtering

- **WHEN** one of the four testruns is assigned to the open milestone `v1.0` and the
  others are unassigned, and the testruns list is asked `filter=milestone.isnull==true`
  with `group_by=verdict`; `filter=milestone==v1.0` with `group_by=lifecycle` and
  without grouping; `filter=milestone==@current` with `group_by=verdict`; and
  `filter=milestone.status==open` and `filter=milestone.status==released` with
  `group_by=lifecycle` (the field's own grammar: `open`, `released`, `archived`)
- **THEN** each answers 200: the first grouping covers only the three unassigned
  testruns; the `v1.0`, `@current` and `status==open` groupings and the ungrouped list
  cover only the assigned one; the `status==released` grouping covers none (no groups)

### Requirement: Label kinds are filter-addressable on testruns

On a real project, the testruns filter SHALL resolve a `label.<kind>` field whose kind is
a chartable registry label kind (non-hidden, non-draft, the grouping engine's eligibility)
through the labels store, with the membership the grouping speaks: the runs whose latest,
non-hidden results carry a value of the kind. `==` and `=in=` SHALL answer the runs
carrying any of the values; `!=` and `=out=` SHALL answer the complement, so a run
carrying no value of the kind honestly matches "not x"; several values of the kind on
one run's latest results SHALL answer that run once. A run carrying the kind only on a
superseded or a hidden result SHALL NOT answer the value. The empty literal (`==''`) SHALL
be the no-value spelling: it SHALL answer exactly the runs the level's no value group
holds (the runs carrying no value of the kind, a stored empty value included). Inside an
`=in=` or `=out=` list the empty literal SHALL carry the same meaning: each value's probe
ORed with the no-value union, `=out=` negating the whole. A `label.<kind>` key that is
not a chartable registry kind (absent, dotted, hidden, draft) SHALL keep the run-property
path byte-for-byte, in the same registry-first precedence the grouping speaks, so a
filter and its grouping over the same key read the same store on a real project. On a
virtual project this requirement SHALL NOT promise that reconciliation: the registry
read is the virtual project's own (a kind confirmed in a member alone stays the property
path) and the grouping's label level reads an empty store, while the filter answers the
members' values for a kind the virtual project's registry charts. A quoted field
(`'label.<kind>'`) SHALL resolve as the same field: a registry kind outside the filter's
field-name grammar (a hyphen) is addressable quoted and refused bare, as the grammar
rules every field. The ordering operators and `~=` on a label field, and
`label.<kind>=isnull=`, SHALL refuse loudly (400), never the every-run answer the
property path returned; ordering by a label field (`order=label.<kind>:asc`) SHALL answer
400 as it does today (the static resolver's property refusal). A saved filter's text,
once applied, SHALL be read through the same per-request resolution: its label conditions
SHALL answer as this requirement rules, and a saved refused spelling (`=isnull=`, an
ordering operator, `~=` on a label field) SHALL answer 400 on read, where `=isnull=`
answered every testrun before; the saved-filter validation (`ValidateFilter`, static and
project-less) keeps accepting the spelling at save time in this change. The answer SHALL
be the same on SQLite and Postgres (portable SQL).

The label probe SHALL be evaluated once per statement on each engine. Its subquery SHALL name
each run once (`SELECT DISTINCT tr.testrun_id`), so the planner sizes its set by runs and not by
results and the once-proof SHALL hold past the planner's hash estimate: on Postgres every probe
SHALL stay a hashed SubPlan while the labelled runs in scope fit `hash_mem`; a set sized by
results crossed that budget at about 150k labelled results and turned every probe into a SubPlan
rescanned for every run of the list (its count: runs x results).

#### Scenario: The valued compare answers the labels store

- **WHEN** five testruns are filtered by `label.env`: one carries `env=linux` on its
  three latest results, one carries `env=linux` only on a superseded result, one carries
  `env=linux` only on a hidden latest result, one carries `env=mac`, and one carries
  both `linux` and `mac` on its latest results
- **THEN** `label.env==linux` answers the first and the fifth once each and not the
  second, third or fourth, `label.env==mac` answers the fourth and the fifth, and the
  grouping by `label.env` seats the same runs under the same values

#### Scenario: The empty compare is the no-value spelling

- **WHEN** the same set also holds a testrun carrying no `env` value at all, one whose
  latest results carry a stored empty `env` value alone, and one carrying a stored empty
  `env` beside `env=linux` on its latest results
- **THEN** `label.env==''` answers the superseded-only carrier, the hidden-only carrier,
  the valueless testrun, the stored-empty carrier and the mixed carrier (five), and not
  the three-latest-results `linux` carrier, the `mac` carrier or the two-value carrier of
  the first scenario: exactly the membership of the level's no value group, which seats
  the mixed carrier there and under `linux` alike, so the leaf fetch reconciles with its
  header count

#### Scenario: Negation is the complement, lists OR, and predicates compose

- **WHEN** the set of the scenarios above is filtered with `label.env!=linux`, with
  `label.env=in=(mac,'')`, with `label.env=out=(mac,'')`, and separately with
  `verdict==failed;label.env==linux`
- **THEN** the negation answers the superseded-only, hidden-only, `mac`, valueless and
  stored-empty testruns and none of the three `linux` carriers (the mixed carrier among
  them: it carries `linux`), `=in=` answers every testrun but the three-latest-results
  `linux` carrier (the first of the first scenario), `=out=` answers that carrier alone,
  and the composition ANDs the label predicate with the verdict predicate

#### Scenario: The registry first, the property path otherwise

- **WHEN** a project has a chartable registry kind `env` and, beside it, a confirmed run
  property literally named `label.env` carrying a value no label carries; a hidden and a
  draft registry kind of that project carry label values on a testrun's latest results,
  and a run property is stored under the hidden kind's key on another testrun; and
  another project has no `env` kind but a dotted run property named `label.ghost`
- **THEN** the first project's filter and grouping both answer the labels store for
  `label.env` (the property's own value answers nothing), the hidden and draft kinds'
  keys answer only the run property stored under the hidden key (their label values
  answer nothing), and `label.ghost` answers the run property it is

#### Scenario: A kind outside the field-name grammar is addressable quoted

- **WHEN** a project's registry charts a kind `build-number` and a testrun carries
  `build-number=canary` on its latest results
- **THEN** the filter `'label.build-number'==canary` answers that testrun through the
  labels store, and the bare spelling `label.build-number==canary` is a parser 400, as
  the grammar rules every field

#### Scenario: The refusals

- **WHEN** the list is asked the filter `label.env=isnull=true`, `label.env=gt=a` or
  `label.env~=a`, or the order `label.env:asc`
- **THEN** each answers 400 with the field named, and no spelling answers every testrun

#### Scenario: A saved filter's read is ruled, never silent

- **WHEN** a filter saved before this change carries `label.env=isnull=true` (then
  answering every testrun) and another carries `label.env==linux`, each is applied to the
  list, and the first is submitted again to the saved-filter validation
- **THEN** the first answers 400 with the refusal named on read while the validation
  accepts it unchanged (static and project-less), and the second answers the labels store

#### Scenario: The probe is sized by runs, not by results

- **WHEN** a project on Postgres carries many more labelled results than runs (about 5,000
  latest results carrying `env` over a handful of testruns) and its testruns list is filtered by
  `label.env==linux`, `label.env==''`, `label.env!=linux`, `label.env=in=(linux,'')` or
  `label.env=out=(linux,'')` with the planner's hash budget held small (`work_mem` of `64kB`)
- **THEN** every label probe is still evaluated once per statement (the plan shows a hashed
  SubPlan over the runs and never a plain SubPlan over the results, never a semi join), the
  answers are the ones the scenarios above rule, and the results and history filters answer
  the same membership; a subquery naming a run once per result instead shows the plain SubPlan
  and fails this scenario

### Requirement: Grouped reads are valid on every dialect
A read that aggregates SHALL be valid on Postgres as it is on SQLite:
every column it selects or orders by outside an aggregate SHALL be a
grouping column, or belong to a table whose whole primary key is among
the grouping columns (Postgres grants exactly that dependence; SQLite
accepts the loose form and hides the defect until the first Postgres
deployment). The project listing (`(*query.Service).Projects`) and the
single-project read (`(*query.Service).GetProject`) SHALL group by the
project's primary key together with the space's, so the space columns
they select and order by are valid on both dialects, and one Postgres
leg SHALL pin both reads on a database clustered with the C collation.
Every other grouped read that joins a second table SHALL satisfy the
same law; the audit at this change's landing found no other read in
default of it.

#### Scenario: The project listing and the single read answer on Postgres
- **WHEN** `Projects` and `GetProject` run on a Postgres database clustered
  with the C collation over spaces, their member projects, ungrouped
  projects and two runs on one member
- **THEN** the listing answers in bucket order (space position, then
  project id within the bucket; ungrouped projects last), each row
  carrying its space's id, name and slug — empty on an ungrouped row —
  its run count and its last run's stamp; `GetProject` answers the same
  row for one project and the honest 404 for a missed one; with
  `GROUP BY p.id` alone restored on either read that read fails with
  SQLSTATE 42803 and the pin reds

### Requirement: The pinned state rides the run row
The testruns list and detail rows SHALL carry `pinned` on every read (true
when the run is pinned, false otherwise — the hidden state's own law:
populated always, omitted never), through the one scan seam every run read
flows through, so the report's control and tag and the runs list's badge read
the state from the rows they already fetch with zero client-side heuristics
and zero extra requests. The grouped rows SHALL carry no pinned field (a
group's pinned membership is not a statistic).

#### Scenario: A pinned run answers pinned on both reads
- **WHEN** a run is pinned and the runs list and the run detail are read
- **THEN** both rows answer `pinned: true` and an unpinned run answers `pinned: false`, never omitted; a scan that drops the field reds both reads

#### Scenario: The state rides hidden rows too
- **WHEN** a hidden run is pinned and the maintainer's show-hidden read is taken
- **THEN** the row answers `pinned: true` with its hidden state intact — the pin never changed the visibility, and the row carries both states independently

### Requirement: A CSV's pass rate is rounded down

A CSV export that prints a pass rate SHALL round it down, never to the nearest,
so that it reads 100 only when every test or case it rates passed. The
requirements matrix's `coverage_pct` column (the share of a requirement's cases
that pass) SHALL keep one decimal and round that decimal down, and SHALL stay
empty for a requirement with no cases.

#### Scenario: One case short of 2,000
- **WHEN** the matrix is exported for a requirement with 1,999 of 2,000 cases
  passing
- **THEN** its line's `coverage_pct` reads `99.9`; rounding to the nearest reads
  `100.0` and reds the cell

#### Scenario: Every case passes
- **WHEN** the matrix is exported for a requirement whose cases all pass
- **THEN** its line's `coverage_pct` reads `100.0`

### Requirement: A case's history lists a run's attempts newest first
The case-history listing (GET /projects/{p}/testcases/{c}/results) SHALL
order a run's attempts by the attempt's own time, never by its id: when
the order names no `seq`, the attempt's start time and its sequence (the
run's ingest order), whichever the order named neither, SHALL follow the
named keys in the last named key's direction, and the id SHALL decide only
a tie that remains. When no order is named the default SHALL be
`created:desc`: the newest testrun first and, within it, the newest attempt
first. A caller that names `seq` SHALL keep its order. The keyset cursor's
fingerprint SHALL name every key of the order, so a cursor minted for
another order is refused.

#### Scenario: Two attempts whose ids sort against their order
- **WHEN** a testrun holds two attempts of a case whose result ids sort in
  the inverse of their ingest order, and the history is read with no
  order and with `order=created:desc`
- **THEN** the first row is the later attempt's, for both reads; the id's
  order deciding the tie reds the cell

#### Scenario: The walk under the new keys
- **WHEN** the history is read one row at a time through `after` cursors
- **THEN** every row is visited once, in the order above, and a cursor
  minted for another order is refused as such

#### Scenario: A caller names the sequence
- **WHEN** the history is read with `order=created:desc&order=seq:asc`
- **THEN** the older attempt stands first within each testrun, as asked

### Requirement: The root of a results tree always answers

A results tree asked for its root (no `node`) SHALL answer 200 for every testrun the caller may
read, in every grouping, the defect grouping included. Where no result matches the filter, or the
testrun has no result, the answer SHALL be the empty level: `children` an empty list, `results` 0,
`levels` named as for any other root. A NAMED node that matches no result SHALL keep its 404
`tree-node-not-found`, and a testrun that does not exist or is not visible SHALL keep its own 404.

#### Scenario: A filter that matches nothing

- **WHEN** the root is asked with `filter=flaky==true` over a testrun of 8 passed results, by suite
  and by defect
- **THEN** each answers 200 with an empty `children`, `results` 0 and its `levels`; the root sent
  through the named node's check reds the test in that grouping

#### Scenario: A testrun with no result

- **WHEN** the root of a testrun that has just started is asked with no filter
- **THEN** it answers 200 with an empty level

#### Scenario: A named node that matches nothing

- **WHEN** a node that the filter left empty, or that never existed, is asked by its path
- **THEN** the answer is 404 `tree-node-not-found`, as before

