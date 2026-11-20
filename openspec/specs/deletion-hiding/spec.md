# deletion-hiding Specification

## Purpose
TBD - created by archiving change add-deletion-hiding. Update Purpose after archive.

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
- **THEN** the next GC pass tombstones its attachments, deletes its raw objects, then its result and run rows — and within the grace window nothing is removed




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
