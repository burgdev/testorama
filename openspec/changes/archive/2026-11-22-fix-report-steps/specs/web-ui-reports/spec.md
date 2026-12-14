# web-ui-reports Specification

## ADDED Requirements

### Requirement: Result stages collapse with durations and shared-fixture marking

The result detail's step view SHALL make the setup/test-body/teardown
stages collapsible with per-stage durations (setup and teardown
collapsed by default), show per-step durations, mark fixture steps
whose timestamps show they were not re-run in this test (faded, with a
toggle), present the header duration as one clock-iconed row of three
faded/bold values (body-only on mobile), and show the full-name copy
chip as the subtitle per the Allure pattern.

#### Scenario: A class fixture re-listed per test

- **WHEN** a result's beforeStages carry a stage whose time window is
  re-listed verbatim by two or more DISTINCT results of the run AND
  ends before this result's own start
- **THEN** the stage renders faded with the shared-fixture note, and
  the toggle hides it

#### Scenario: The window's owner ran it (fix round)

- **WHEN** the witness set of a before window includes the result
  whose own start follows the setup's stop (the earliest-starting
  witness — the run's first test, whose setup ended just before its
  own start; symmetric for after windows: the latest-stopping witness
  whose teardown starts right after its own stop)
- **THEN** that owner result renders the stage UNFADED — the fade
  applies to every result except the window's owner, because the
  owner actually ran the fixture in its own test

#### Scenario: One result re-listing its own window twice (fix round)

- **WHEN** a single result lists the same window twice (a nested
  carrier re-listing its session fixture)
- **THEN** it is ONE witness, not two — the shared test counts
  DISTINCT results, and the stage never fades off a single result's
  duplicated listing

#### Scenario: A stage timed via the nested time object (fix round)

- **WHEN** a stage carries its window only as `time:{start,stop}`
  (the java adapter shape, no top-level timestamps)
- **THEN** it enters the shared-window index and fades exactly like
  the bare top-level shape, while still rendering its durations

#### Scenario: A function fixture that re-ran in this test

- **WHEN** a before stage's one-time window is unique to this result
  (no other result re-lists it), however adjacent to the result's own
  window it ran
- **THEN** the stage renders unfaded (it WAS re-run in this test)

#### Scenario: An untimed fixture stage

- **WHEN** a stage carries no complete start/stop window
- **THEN** it is never marked shared (no window, no claim)

#### Scenario: The stage defaults

- **WHEN** a result opens with no failure in its setup or teardown
- **THEN** Set up and Tear down start collapsed and the Test body
  starts expanded

#### Scenario: The first failure opens its stage

- **WHEN** the first failed or broken step in document order lives in
  Set up (for example a fixture whose own step failed)
- **THEN** the Set up section starts expanded (the failure must
  reveal itself); the failure-free stages keep the collapsed default

#### Scenario: Per-step durations

- **WHEN** a step carries start/stop (or duration)
- **THEN** its row shows the duration in the vendored report's format
  (a 0-length step reads `0s`; an untimed step reads `unknown`), and a
  COLLAPSED parent shows the subtree window total

#### Scenario: The header duration row

- **WHEN** the doc carries stage timings
- **THEN** the header renders one clock icon + three values (setup
  faded, body bold, teardown faded); at ≤640px only the body value
  renders, and the severity chip drops its text label (the colored
  icon stays)

#### Scenario: Shared stages never count toward the span (fix round)

- **WHEN** a stage group mixes shared stages (one-time windows from
  other results' runs) with this result's own stages
- **THEN** the section header's span covers ONLY the non-shared
  stages — ALWAYS, regardless of the eye toggle (the ruling: the
  toggle is a visibility choice over the rows, never a redefinition
  of the stage's own cost; a session window polluted the specimen's
  teardown span to ~168ms when its real teardown was ~1ms)

#### Scenario: The subtitle

- **WHEN** a result carries a fullName
- **THEN** the subtitle renders the RAW fullName string with a
  copy-to-clipboard button first (the vendored test-result-fullname
  pattern), never a module-context crumb trail
