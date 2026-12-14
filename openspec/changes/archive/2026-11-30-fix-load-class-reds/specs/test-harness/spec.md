# test-harness Specification (delta)

## ADDED Requirements

### Requirement: The engine's golden, shuffled second pass and isolation oracles read their own budget under the race battery

The engine's oracles SHALL keep their assertions whole (the
cross-engine golden, `TestEngineMatchesSpikeGojaGolden`: the 1,000
keys byte for byte with no error and 270 distinct keys; the shuffled
second pass, `TestShuffledSecondPassAgrees`: the two passes' agreement
on every key and the stateless script's `#1` suffix; the isolation
test, `TestOneSlowResultIsolation`: the spinner's `step_budget`
breach, 499 healthy keys, the stats, the batch bound) and SHALL set
every clock that is not their oracle wide enough that the lane gate's
race battery cannot make it the thing that ends a result: the golden's
and the shuffled pass's per-result wall and match timeout beside the
job budget they already widen, the isolation test's per-result wall at
the step oracle's figure. Each widened clock SHALL carry the comment
law L3 asks for (the quiet reading, the multiple, what it proves). The
regex oracle's own test SHALL keep pinning the default match timeout
with its own limits.

#### Scenario: The battery reads a wall where the golden has a key
- **WHEN** the three tests run in the lane gate's race battery, every
  package at `-race` twenty-wide on this box, or in its reproduction:
  the named test's `-race -count=20` run beside the heavy manifest's
  six packages' `-race` runs (triage, auth, ingest, db, ops and query,
  each a `-run` of one cheap test), inside a `race_slots` take or
  inside the gate's own battery, their pids recorded
- **THEN** the golden answers its 1,000 keys with no breach, the
  shuffled pass agrees on every key, and the isolation test reads the
  `step_budget` breach, twenty runs of twenty

#### Scenario: An uncounted loop is planted
- **WHEN** the step statement is dropped from every loop body (the
  instrumentation's one loop case) in a scratch copy, the test
  unmodified
- **THEN** the isolation test fails first at its batch bound (`the
  batch took ...: the spinner sank it`), and with that bound lifted in
  the same copy reads `want breach step_budget, got result_wall`, the
  before red's own line; the golden is not part of this mutant (a
  counter changes no key)

#### Scenario: A batch stops at its first breach
- **WHEN** a scratch edit makes `KeyBatch` return at the first error
- **THEN** the isolation test fails its stats line (`want 499 keys and
  exactly one breach`), recorded

#### Scenario: A product mutant alters one key
- **WHEN** a scratch edit to the engine alters one result's key bytes
- **THEN** the golden fails with `N of 1000 keys differ from the
  spike's goja golden`, naming a result

#### Scenario: State survives a result
- **WHEN** a scratch edit lets one runtime's state survive a result
- **THEN** the shuffled second pass fails its stateful leg with `state
  survived a result`, and the shuffled pass disagrees where the leak
  reaches it

### Requirement: The lease law is driven by the finisher's own sweep

The lease test (`TestLeaseRefreshDelaysTimeoutFinish`) SHALL assert
its two facts through the finisher's own sweep run by the test, never
through a timer that races the finisher's window: the testrun's
creation backdated past the window so the lease is its only activity;
rounds of a lease refresh followed by one run of the finisher's sweep
(`finishTimedOut`), each asserted live with no finish event; then the
lapse, a stamp backdated past the window and one more sweep, asserted
finished with reason `timeout` and exactly one finish event. The
window SHALL be wide enough that no descheduling under the battery's
load can read a fresh stamp as stale between the refresh and the
sweep, with its figure and its reason stated (L3). The background
finisher the harness starts SHALL stay running; the claim's predicate
SHALL make the finish once.

#### Scenario: The battery loads the box
- **WHEN** the test runs in the lane gate's race battery or in its
  reproduction (the named test's `-race -count=20` run beside the
  heavy manifest's six packages' `-race` runs, inside a `race_slots`
  take or inside the gate's own battery, their pids recorded)
- **THEN** every round reads live, the lapse reads finished with
  reason `timeout`, and no timer's wake-up is part of the reading,
  twenty runs of twenty

#### Scenario: The lease leg is removed from the predicate
- **WHEN** a scratch edit drops the lease line from both dialect
  strings of the staleness predicate
- **THEN** the first round's assertion fails with `lifecycle =
  finished`, because the creation is older than the window and nothing
  else is fresh, and the red run is recorded

### Requirement: The search bar is asserted in the build that measures the product

The owner-shape search test SHALL assert its 100 ms latency bar only in
the non-race build, behind its quiet precondition as before
(`TestMessageSearchOwnerShapeEvidence`), and SHALL read the build's
identity from a `//go:build race` pair in its test package (a `race`
file and a `!race` file carrying one constant). Under the race
detector the latency leg SHALL record its five reads with the build's
name and skip naming the reading and the reason; it SHALL NOT assert
the bar and SHALL NOT pass on an unasserted bar. The exactness and the
size legs SHALL assert in both builds.

#### Scenario: Tier 1 runs without the detector
- **WHEN** the test runs in the non-race build on a quiet box
- **THEN** the bar is asserted and the reading is logged with its
  margin (the quiet reading against 100 ms)

#### Scenario: Tier 2 runs under the detector
- **WHEN** the test runs at `-race`
- **THEN** the latency leg logs its reading, skips naming the build
  and the detector's overhead, and the exactness and size legs still
  assert

#### Scenario: The box is loaded in the non-race build
- **WHEN** the non-race build reads the box over its quiet line before
  or after the five reads
- **THEN** the leg skips naming both readings and the search's time,
  and the bar is not asserted

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading rises above about 50 ms,
  half the bar
- **THEN** the reading is routed to the search's owner with its
  evidence, and a product fix is owed before any bar is widened

#### Scenario: A slow search is planted
- **WHEN** a scratch slowdown is planted in the query's FTS path (a
  product edit; the test unmodified)
- **THEN** the non-race build fails the bar on a quiet box, and the
  race build skips with the reading (the cost of the ruling, recorded)
