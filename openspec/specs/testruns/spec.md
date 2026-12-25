# testruns Specification

## Purpose

The test-run and test-case lifecycle: defect-aware verdicts, per-project quality gates, hide and purge semantics, and the case layer with its collaboration surface.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `deletion-hiding` — 9 requirements — hide and purge semantics across entities — secondary: purge rides the storage retention ladder
- `gates` — 5 requirements — per-project quality gate policies evaluated at finish
- `run-verdict` — 4 requirements — defect-aware verdict derivation and its surfacing
- `case-collaboration` — 4 requirements — case comments, membership and the per-case change log
- `case-layer` — 2 requirements — case aggregates and the reconcile drift guard
## Requirements
### Requirement: Hide is the reversible flag on three granularities
The system SHALL provide a reversible hide flag on test runs, test
results and test cases: `hidden`, `hidden_by`, `hidden_at`,
`hidden_reason`, plus a `purge` marker (delete intent). Hiding is the
only state change — DELETE semantics are "hide + purge intent"; the
retention GC executes the irreversible half after its grace window,
anchored at `hidden_at`. Unhiding SHALL clear all five columns
(including purge intent — a delete undone is a hidden row no more).

#### Scenario: Hide, then unhide, restores everything

- **WHEN** a maintainer hides a test run, then unhides it
- **THEN** the run reappears in every list, statistic, dashboard and report with its stored data unchanged

#### Scenario: DELETE is hide-now, GC-later

- **WHEN** a caller issues `DELETE /testruns/{id}` (or passes purge=true)
- **THEN** the entity is hidden immediately (202 answered) and its raw artifacts and rows are removed only by the retention GC pass once the grace window has passed; an unhide before then cancels the deletion entirely

### Requirement: Hidden entities vanish from every statistic
Hidden runs, results and cases SHALL be excluded from lists, RSQL
queries, facets, suggestions, properties, metrics history, dashboards,
case statistics, report synthesis (snapshots and viewer data), SSE
frames and CSV exports — through one hidden-predicate family at each
query surface's WHERE, never per-endpoint conditionals. A hidden run's
results are not statistics; a hidden case's rows leave the case
surfaces.

#### Scenario: One hidden run exits the trend

- **WHEN** a run is hidden
- **THEN** it vanishes from the runs list, its detail answers 404, dashboard trend widgets drop its point, and its results answer 404 at the results endpoints

#### Scenario: Hidden results do not mint triage suggestions

- **WHEN** a result is hidden after its failure minted a suggestion
- **THEN** the triage queue no longer surfaces that suggestion, and the consumer skips hidden results permanently

### Requirement: The ?show=hidden maintainer view
Principals carrying `project-settings:write` in a project (the maintainer/admin role bundles) MAY pass `?show=hidden` to list and read hidden entities, each row carrying its flag block (`hidden`, `hiddenBy`, `hiddenAt`, `hiddenReason`, `purge`). For every other principal the parameter SHALL be
ignored (the ordinary view). Internal consumers (metrics history, dashboards, snapshot
export, report synthesis) SHALL NOT have a show-hidden mode.

#### Scenario: A viewer asking for hidden rows gets the ordinary view

- **WHEN** a viewer-role principal requests `?show=hidden`
- **THEN** hidden entities remain absent and their detail endpoints answer 404

### Requirement: Hiding a result re-derives the parent run's counters
Hiding or unhiding a RESULT SHALL re-derive the parent run's stored
counters through the existing verdict seam: live runs recompute
counters and verdict (RefreshVerdict), finished/closed runs recompute
the plain de-duplicated counters only (RefreshCounters), keeping the
frozen verdict and known/new fail split. This is the one sanctioned
human-action exception to the frozen-history law; hiding a RUN SHALL
NOT rewrite any run's stored data (it only exits aggregates). Every
hide/unhide SHALL be audited with before-values, the counters included,
and emit an SSE event.

#### Scenario: Counters re-derive both ways

- **WHEN** a maintainer hides one failed result of a finished run with counters 2/1/1, then unhides it
- **THEN** the stored counters read 1/1/0 after the hide and 2/1/1 after the unhide, and both audit rows carry the before/after counters

#### Scenario: Other runs are never touched

- **WHEN** a result is hidden in run A
- **THEN** run B's stored counters, verdict and snapshots remain byte-identical

### Requirement: Hidden cases resurrect on new ingest
A hidden case that appears in a NEW ingest result SHALL auto-unhide
(resurrect) inside the ingest transaction, audited with actor=system.
Runs and results SHALL NOT resurrect — historical facts stay hidden
until a human unhides them; a re-ingest of the same file replaces rows
per the existing supersede rules.

#### Scenario: The removed test comes back

- **WHEN** a case hidden as obsolete appears in a new run's results
- **THEN** the case is visible again immediately and the audit log records actor=system, action testcase.resurrect

### Requirement: The removed-tests facet
The case list SHALL surface "not seen in N days" as a computed facet:
each case whose maintained (hidden-aware) last_seen predates the
project's `stale_after_days` window carries `stale: true`, and the list
envelope carries the effective `stale_after_days`. The default is 30
days; `0` disables the facet. It is never a state change.

#### Scenario: An aged-out case reads stale

- **WHEN** a case's last visible result is older than the project's stale window
- **THEN** the case list row carries the stale facet and the envelope states the window in days

### Requirement: Hidden flags survive rebuilds
Hidden flags are DECISION state: the state snapshot SHALL carry them
(runs, results, cases) with their purge markers, bounded by a cap; the
import SHALL re-apply them as the section's full truth (rows absent
from the section unhide), re-derive the counters of every run holding
hidden results, and re-run case maintenance for every affected case —
the deterministic rebuild replay (re-ingest → re-apply flags →
re-derive). Purged entities vanish from every future rebuild by
construction (their raw is gone).

#### Scenario: The rebuild replay lands on identical counters

- **WHEN** a snapshot with one hidden result imports into a fresh, re-ingested database with identical deterministic ids
- **THEN** the flag columns are restored byte-for-byte and the run's counters equal their pre-snapshot post-hide values

### Requirement: Purge rides the retention ladder
The GC pass SHALL treat purge-marked entities as expired for every tier
they occupy — attachments, raw objects, result rows, run rows, and
(last tier) case rows whose results died first — gated on the grace
window anchored at hidden_at. Live runs stay exempt; a case with any
remaining result is never deleted (the FK holds). The GC summary SHALL
report cases deleted.

#### Scenario: The delete completes tier by tier

- **WHEN** a run is hidden with purge intent and the grace window passes
- **THEN** the next GC pass tombstones its attachments, deletes its raw objects
  (a packed file's registry and index rows at that pass; its bytes leave with
  its pack), then its result and run rows — and within the grace window nothing
  is removed

#### Scenario: A purge-marked packed file

- **WHEN** a purge-marked result's raw is a member of a pack that other members
  still hold
- **THEN** the pass deletes its registry row and its member's index row, so no
  read resolves it, and its bytes are gone when the pack's last hold is
  released

### Requirement: Scope bundles carry the hiding scopes
The project-role bundles SHALL include `testcases:hide` at editor and
above (a case is a triage object) and `testruns:hide` at maintainer and
above (rewriting which runs count is a maintainer action). The hide,
unhide and DELETE endpoints enforce exactly these scopes; API keys may
carry them only by explicit grant.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Hide endpoints enforce the bundled scopes
- **WHEN** a principal calls the hide, unhide or DELETE endpoints
- **THEN** testcases:hide is enforced at editor and above and testruns:hide at maintainer and above, and an API key carries them only by explicit grant

### Requirement: Per-project gate policies of ordered rules

A project SHALL carry at most one gate policy: an ordered list of
1..max_rules rules (deployment cap, default 100) plus a `downgrade`
flag defaulting to false. A rule SHALL be one comparison
`{kind, op?, value}` with `op` ∈ `>` (default) | `>=`, of kinds:
verdict-count rules (`newFails`, `knownFails`, `failed`, `broken`)
over the finish-snapshot counters; `duration` over the run wall time
(finished − created, ms); metric rules (`metricMax`,
`metricMaxDeltaPercent`) on a named metric key over the run's per-key
mean. Writes SHALL require the `project-settings:write` scope and
refuse unknown kinds, metric rules without a metric key, non-finite or
negative values (duration additionally non-zero), and empty rule
lists; the whole list SHALL be replaced atomically by one PUT.

#### Scenario: Policy validation

- **WHEN** a PUT carries an unknown kind, a metric rule without `metric`, a NaN/±Inf value, a zero duration value, an empty rules list, or more rules than the cap
- **THEN** the write refuses with a 400 naming the violated rule index and shape, and the stored policy (if any) is unchanged

#### Scenario: Policy removal

- **WHEN** a DELETE removes the policy
- **THEN** subsequent runs finish without a gate outcome, and runs that already carry one keep it

### Requirement: Gates evaluate inside the finish transaction

Gate evaluation SHALL run inside the same transaction as the verdict
snapshot, on every finish path (explicit, implicit-batch,
heartbeat-timeout), immediately after the counters/verdict snapshot is
computed. The outcome SHALL be stored on the run — `passed` or
`violated` with the violated rules and reasons plus the evaluated rule
snapshot — atomically with the lifecycle transition. Runs finished
with no policy SHALL store no outcome. A straggler batch on a finished
run and an idempotent re-finish SHALL NOT re-evaluate or rewrite the
stored outcome (the snapshot law). The stored result SHALL stay
bounded: the violated and skipped detail lists SHALL carry at most 100
entries each; when more rules matched, the dropped counts SHALL be
noted in the result (`violatedTruncated`, `skippedTruncated`) and the
outcome and the event's count fields SHALL reflect the full
evaluation.

#### Scenario: Report-only outcome lands with the snapshot

- **WHEN** a run finishes whose policy is violated by its counters and `downgrade` is false
- **THEN** the run's stored outcome is `violated` with the violated rule list, and the stored verdict and counters are exactly the snapshot values — no mutation

#### Scenario: Opt-in downgrade

- **WHEN** `downgrade` is true and a violated policy meets a run whose presented snapshot verdict is `passed`
- **THEN** the stored verdict becomes `failed` in the same transaction while the counters stay truthful, and every surface presents the run as failed

#### Scenario: No re-evaluation after the finish

- **WHEN** a late batch lands on the finished run or the finish endpoint is called again
- **THEN** the stored gate outcome and verdict are unchanged

#### Scenario: Detail lists are bounded at a raised cap

- **WHEN** a policy at an operator-raised `max_rules` produces more than 100 violated or skipped rules at finish
- **THEN** the stored result carries the first 100 detail entries of each list and notes the dropped counts, and the `gate.outcome` event's `violatedCount`/`skippedCount` are the true totals

### Requirement: Metric rules read the run-anchored aggregates

Metric rules SHALL be evaluated against the run's per-key mean over
its run-scope metric summaries, and delta rules against the most
recent earlier run's per-key mean of the same key (chronological by
run creation). A `metricMax` rule whose key the run did not report
SHALL be violated with a reason naming the key (fail-closed). A
`metricMaxDeltaPercent` rule without a baseline (no earlier run
carries the key) or with a baseline mean of zero SHALL be skipped with
a reason — never violated, never blocking. When the earlier carrier
was purged by retention (its summaries survive, its run row does not),
the skip reason SHALL name the purge explicitly (the run-purged state
— add-storage-analytics-retention A4), never the "a first run cannot
regress" reading. The delta percentage SHALL
be `(mean − baseline) / |baseline| · 100`, and the rule SHALL be
violated when the worse-direction change exceeds `value`: an increase
when the key's better direction is `lower` or unset, a decrease when
it is `higher`.

#### Scenario: Regression against the previous run

- **WHEN** a run's mean for a gated key rises 25% over the previous run's and the rule allows 10% with no better direction configured
- **THEN** the rule is violated with the observed and baseline values in the reason

#### Scenario: Improvement never violates without a direction

- **WHEN** a run's mean drops 25% under a `metricMaxDeltaPercent` 10 rule with better direction unset
- **THEN** the rule is not violated; with better direction `higher` configured for the key, the same drop IS violated

#### Scenario: The purged baseline carrier

- **WHEN** a delta rule's most recent earlier carrier run was purged by retention and
  no live carrier remains
- **THEN** the rule is skipped with a reason naming the purge (the run-purged state),
  not the first-run reason

### Requirement: Outcomes surface on every read plane

The run payload (finish response, detail, list rows) SHALL carry the
full gate result (outcome, downgrade, evaluated rules, violated,
skipped) when a policy was evaluated at finish, and omit it otherwise.
The testRuns CSV export SHALL carry a trailing `gate` column
(passed | violated | empty). The `testrun.finished` payload SHALL
embed the same gate block, and a `gate.outcome` event SHALL be written
to the outbox whenever a policy evaluated — passed or violated — with
flat top-level fields (`outcome`, `verdict`, `violatedCount`) so
notification predicates can filter it. `gate.outcome` SHALL be a
subscribable event type in both closed-set declarations (notify router
and plugin manifests). The project-plane settings export SHALL carry
the gate policy as a `gates` section, and imports SHALL apply it
upsert-by-key like every other section.

#### Scenario: Notification subscription on gate events

- **WHEN** a subscription names `gate.outcome` with predicate `outcome != passed` and a run finishes with a violated policy
- **THEN** the subscription routes the event like any other

#### Scenario: Export carries the policy

- **WHEN** the project plane is exported and re-imported
- **THEN** the gate policy travels in the `gates` section and applies identically

### Requirement: The rule cap is a deployment knob

The server configuration SHALL expose `gates.max_rules`
(`TESTORAMA_GATE_MAX_RULES`, default 100, range 1..10000) capping one
policy's rule count at write time, in the config file, the
environment, and the published JSON Schema.

#### Scenario: Cap enforced

- **WHEN** a PUT carries more rules than the configured cap
- **THEN** the write refuses with a 400 naming the cap

### Requirement: Defect-aware verdict derivation (single source of truth)
The testRun verdict SHALL be derived from the run's failing results and
their defect knowledge by one normative function: `passed` = zero
failing results (failed or broken — broken counts as a fail, skipped
and unknown-status results never count; an empty run finished honestly
derives passed); `unstable` = fails exist AND every fail links to an
OPEN defect; `failed` = at least one unknown fail (no link, or links
only to resolved/closed defects). Open defect state = new | known
(the triage plane's set); a fail is linked when a defect is attached to
the result (occurrence) or linked to its case.

#### Scenario: All fails known

- **WHEN** a finished run's every failing result links to an open defect
- **THEN** the run's verdict is `unstable` and `newFails` is 0

#### Scenario: One unknown fail

- **WHEN** one failing result links only to a fixed defect (or nothing)
- **THEN** the verdict is `failed` regardless of the other known fails

### Requirement: Snapshot at finish (history never rewrites)
At the lifecycle=finished transition — explicit finish, implicit batch finish, and heartbeat-timeout finish alike — the verdict AND the `knownFails` / `newFails` counters SHALL be
computed from the defect state at that exact moment, in the transition's transaction, and
stored. No later read, defect transition, or re-finish (idempotent) MAY rewrite the stored
values.

#### Scenario: Defect resolves after the finish

- **WHEN** a defect linked to a snapshotted fail transitions to
  fixed/verified/invalid after the run finished
- **THEN** the stored verdict and counters stay unchanged

#### Scenario: Straggler batch after the finish

- **WHEN** a batch lands on an already-finished run (only closed runs
  reject batches) and a snapshot fail's defect has since closed
- **THEN** the plain per-status counters refresh with the batch's
  results while the stored verdict and the knownFails/newFails split
  stay frozen at their finish-time values

#### Scenario: Idempotent re-finish

- **WHEN** an explicit finish is called on an already-finished run
- **THEN** no recompute happens and the stored snapshot is returned

### Requirement: Live knownFailsResolvedSince badge
Current reads (run list, run detail, report status) SHALL expose
`knownFailsResolvedSince`: the count of the run's fails that now link
only to defects closed AFTER the run's finish snapshot. It is computed
at read time and never stored or mutated into the snapshot; a defect
closed before the finish never counts.

#### Scenario: Badge counts post-finish resolutions

- **WHEN** a run finished unstable and one of its defects later fixes
- **THEN** reads report the stored `unstable` snapshot plus
  `knownFailsResolvedSince: 1`

### Requirement: Surfacing (rows, RSQL, SSE, report status)
Run list/detail rows SHALL carry the per-status counters plus
`knownFails` and `newFails`; the RSQL `verdict` field SHALL filter on
the presented vocabulary (`failed | unstable | passed`) with
`known_fails` / `new_fails` numeric fields; the SSE `testrun.finished`
event SHALL carry the snapshot verdict + counters; the report-status
JSON SHALL carry the same fields (verdict, knownFails, newFails,
knownFailsResolvedSince).

#### Scenario: RSQL verdict filter

- **WHEN** filtering `verdict==unstable`
- **THEN** exactly the runs whose snapshot has fails, all known, match

#### Scenario: Ordering by verdict sorts by severity

- **WHEN** listing runs with `order=verdict`
- **THEN** rows sort by severity — passed, then unstable, then failed
  (descending: failed first) — never by the accidental alphabetical
  order of the presented strings

### Requirement: Comments on test cases

The platform SHALL provide comments on test CASES as relational rows
(id, case, author with captured display name, markdown body capped at
16 KiB, created/edited timestamps and flag, soft-delete marker), with
a paginated chronological list (oldest first; a descending order
option), creation open to editor-and-above principals, edits
restricted to the author, and deletion allowed to the author or a
maintainer-and-above principal. A deleted comment SHALL remain
visible as an honest placeholder (deleted flag, body withheld,
attachments dropped) and SHALL be counted by the list total; deleted
comments SHALL refuse edits. Comment attachment bytes SHALL live in
the content-addressed blob plane with refs stored on rows hanging off
the comment, capped at 5 attachments of 4 MiB each, and the storage
ledger SHALL count comment refs as live references on every
reconcile, GC mark and orphan path so a live comment's blobs are
never reaped; a missing blob SHALL render an explicit missing marker
and the byte stream SHALL answer 404 — never fabricated bytes.
Deleting a comment SHALL drop its attachment refs and decrement the
ledger in the same transaction. Every comment mutation SHALL emit a
`case.comment.*` outbox event in the mutation's transaction and write
an append-only audit row targeting the case. Comments created sequentially on one test case within the same unix
millisecond, across a backward wall-clock step, sequentially across
service instances, or after pre-existing comments SHALL preserve
deterministic creation order — roots in creation order and each root's
replies in creation order under the default oldest-first list, and
roots reversed with each root's replies reversed under `order=desc` —
never inverting on an identifier tie-break, while single-service
same-millisecond bursts preserve their truthful wall-clock
`created_at` without artificial forward timestamp drift
(`fix-comments-lifecycle-id-tie`).

#### Scenario: Editor comments, viewer reads

- **WHEN** an editor-role user posts a comment on a case and a viewer-role user lists the thread

- **THEN** the create answers 201 and the viewer's list shows the comment with author and captured display name

- **AND** the viewer's own create/edit/delete attempts answer 403

#### Scenario: Edit-then-delete lifecycle stays honest

- **WHEN** the author edits a comment and a maintainer then deletes it

- **THEN** the edit records the edited flag and timestamp with before/after audit snapshots

- **AND** the thread still lists the row as a deleted placeholder (no body, no attachments) counted in the total

- **AND** further edits answer 409 and a second delete answers 409

#### Scenario: Attachment integrity under blob loss

- **WHEN** a comment's blob row and object are removed out from under a live comment

- **THEN** the listing marks the attachment missing and the byte stream answers 404

- **AND** when the comment itself is deleted, its refs drop and the ledger refcounts decrement in the same transaction

#### Scenario: Same-millisecond comments keep creation order

- **WHEN** two or more comments (roots or replies) are created sequentially on one test case within the same unix millisecond, across a backward wall-clock step, or sequentially across two service instances

- **THEN** the chronological list returns roots in creation order and each root's replies in creation order (oldest first), and `order=desc` returns roots in reverse creation order with each root's replies in reverse creation order, never inverting on an identifier tie-break

- **AND** single-service same-millisecond bursts preserve their wall-clock `created_at` without artificial forward timestamp drift

### Requirement: Case membership and responsibility

The platform SHALL provide per-case membership rows referencing the
users table with roles owner, reviewer and watcher, display names
captured at write so deployments without login still render, exactly
zero-or-one owner per case, and no forced owner. Assigning a second
owner SHALL refuse with a conflict directing the caller to change the
existing owner's role first. The cases list payload SHALL surface the
current owner (id and display name); removing the owner SHALL return
the case to the empty state. Membership writes SHALL require the
collaboration write scope (editor and above); reads ride the viewer
wildcard. Every membership mutation SHALL emit a `case.member.*`
outbox event in the mutation's transaction and write an audit row
targeting the case. The cases list filter surface SHALL expose the
membership as RSQL set filters — `owner==`, `reviewer==`, `watcher==`
and `member==` (any role) — where `!=`/`=out=` are the honest
complements (an owner-less case matches "not owned by x") and ordering
by a set filter SHALL refuse with a clear 400.

#### Scenario: Exactly one owner

- **WHEN** a case has an owner and a different user is assigned the owner role

- **THEN** the assignment answers 409 naming the existing owner

- **AND** after the current owner is demoted, the new assignment succeeds and the cases list reflects the new owner

#### Scenario: Membership changes surface in the case payload

- **WHEN** an owner is added, changed, or removed

- **THEN** the cases list item for that case carries the new ownerId/ownerName, or omits them when owner-less

#### Scenario: Membership filters on the cases list

- **WHEN** the cases list is filtered `owner==<userId>` or `member=in=(a,b)`

- **THEN** only cases carrying those members answer, and `owner!=<userId>` returns every case NOT owned by that user including owner-less ones

### Requirement: Per-case change log over the audit plane

The platform SHALL render one chronological change log per case,
newest-first and paginated, as a VIEW over the append-only audit
plane — never a separate mutable store. The view SHALL include the
case's comment lifecycle, membership changes, defect/requirement
link changes (matched by the case id inside the audited payload),
and case-field edits (hide/unhide/purge/resurrect rows targeted at
the case), each entry carrying actor, action, field-level
before/after snapshots and timestamp. Reads SHALL require only the
collaboration read scope (the viewer wildcard); the admin audit
surface remains separately gated. Nothing in the change log SHALL be
editable or removable. Comment bodies SHALL also be searchable from
the cases list filter surface: `comment==<term>` matches cases with
at least one live (non-deleted) comment containing the term
(case-insensitive substring; LIKE wildcards in the term are literal;
deleted comment bodies never match).

#### Scenario: Edit-aware chronological shape

- **WHEN** a case accumulates a requirement link, a defect link, membership changes and a comment that is created, edited and deleted

- **THEN** the changelog lists all seven actions newest-first with the comment edit carrying before/after snapshots

- **AND** pagination preserves the honest total

#### Scenario: Case-field edits land in the changelog

- **WHEN** a case is hidden and unhidden (or auto-resurrected by a new ingest)

- **THEN** those actions appear in the changelog newest-first with field-level before/after snapshots, alongside comments and membership rows

- **AND** a `comment==<term>` cases-list filter matches only cases whose live comments contain the term

#### Scenario: Unknown and invisible cases

- **WHEN** the changelog (or comments, members, attachment bytes) is requested for a case that does not exist or lies outside the caller's standing visibility boundary

- **THEN** every surface answers the same 404 as a missing case — reads and writes alike, never an existence oracle

### Requirement: Collaboration respects the visibility boundary
All case-collaboration surfaces — comment reads and writes, attachment byte streams, membership reads and writes, and the changelog — SHALL apply
the case-visibility boundary the cases surface applies: a case visible only in runs outside
the caller's boundary behaves exactly like a missing case. Bypassing roles see the
unfiltered surfaces.

#### Scenario: Bounded viewer

- **WHEN** a viewer bounded to label.platform == im910 requests comments, members or changelog for a case seen only in an elara run

- **THEN** each request answers 404, identical to an unknown case

- **AND** the same requests for an im910-run case succeed, while a bounded editor's write against the hidden case also answers 404

### Requirement: Case aggregates
The system SHALL maintain per-case aggregates (flaky%, duration p50/p95, last_seen,
status-change history) updated incrementally on ingest and test run finish, per the spec-01
flaky definition.

#### Scenario: Flaky percentage
- **WHEN** a case shows differing retry statuses in 3 of its last 30 test runs
- **THEN** its flaky% reflects 10% under the trailing-window definition

### Requirement: Reconcile drift guard
A nightly reconcile SHALL recompute aggregates and report drift; unexplained drift raises
a warning rather than silently rewriting history.

#### Scenario: Incremental drift
- **WHEN** incremental maintenance diverges from recompute beyond epsilon
- **THEN** the reconcile job reports the drift and emits a warning metric

### Requirement: A result's set-up and tear-down are its containers' fixtures

A result's set-up and tear-down stages SHALL be the union of the stages
its own file carries (the staged carrier's beforeStages and afterStages)
and the fixtures of every container paired to that attempt, ordered by
start with ties and untimed stages in document order (the file's own
first). The result's status, start, stop, duration and body SHALL be its
file's own: nothing SHALL be derived from a fixture, and a failed fixture
SHALL be shown with its own status while the result's status stays as
written. The pairing unit SHALL be the attempt, never the case.

#### Scenario: Both sources in one group
- **WHEN** a result file carries a beforeStage starting at 1800 and two
  paired containers carry befores starting at 1900 and 1850
- **THEN** Set up lists them in the order 1800, 1850, 1900, and Test body
  stays the file's own steps

#### Scenario: A failed fixture leaves the result's status alone
- **WHEN** a paired before is failed with a statusDetails and the result
  file says passed
- **THEN** the result stays passed with its own message, and the fixture
  shows failed with its message

#### Scenario: The durations
- **WHEN** a result's befores ran from 1900 to 1990 and the result from
  2000 to 2500
- **THEN** the result's duration is 500 and the fixture's is 90

### Requirement: A run read stamps the run
Every run-scoped read SHALL stamp the run's access (the storage capability's
requirement "The access stamp" carries the column, the cadence and the flush):
the run detail, the result list, the results tree, the failure groups, the
report status, the compare read (both runs it names), the run's artifacts list
and body, the result's document and attachments list, and the report
viewer family — the shell, the style data, the tree
data, the synthesized data files, the attachment entries and the per-result
viewer. The stamp SHALL land where the handler resolves the run: a request
answered from a memoized snapshot, an ETag or a 304 still stamps; a miss or a
refusal stamps nothing; one request stamps the run once, whatever it reads. A
listing SHALL stamp nothing (the runs list answers many runs; a case history is
the case's surface, not the run's), and the live stream stamps nothing (a live
run is TTL-exempt).

#### Scenario: The detail read stamps the run
- **WHEN** an authorized reader opens a run's detail and the flush lands
- **THEN** the run's stamp carries the read's time (unix seconds), and the runs
  list read before it stamped nothing

#### Scenario: The report's attachments stamp the run, its blobs and its packs
- **WHEN** the report viewer serves a run's attachment (a blob or a pack member)
- **THEN** the run is stamped by the request and the blob or pack by the byte
  plane — one request, one run stamp, the objects it served

#### Scenario: A denied read and a miss stamp nothing
- **WHEN** a principal without the run's scope requests the run's detail, or the
  id is unknown
- **THEN** no stamp lands: the refusal and the miss resolved nothing

