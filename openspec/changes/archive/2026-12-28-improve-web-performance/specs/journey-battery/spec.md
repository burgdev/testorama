## ADDED Requirements

### Requirement: Performance budgets are counted in the gate and timed on a quiet box

The web performance budgets SHALL be pinned in two places. The journey gate
SHALL assert what does not depend on the box: the bytes of script a view asks
for on a first visit, which files are among them, how many rows are mounted,
how many requests precede the first paint. The scale family SHALL time what
does: the answer to an input, the dropped frames of a scroll and the largest
paint, on its own fixtures and under its own precondition.

The gate's seed SHALL carry a run large enough for a row count to fail: 600
results in three suites, whose tree arrives with 204 rows open and holds 584
with every level open. It SHALL be seeded by the public API into a project of
its own, once. The counts on the 10,000 result run SHALL stay in the scale
family.

A count that reds SHALL name the view, the budget, the measured value and the
five largest files, so the reader sees what joined the route. A timed cell
SHALL take the median of three visits that count.

#### Scenario: A heavy import joins a route

- **WHEN** a change imports the chart engine statically into the report
- **THEN** the journey gate fails on every box, naming the report, its budget
  and the chart engine's file

#### Scenario: The box is busy

- **WHEN** the journey gate runs while other lanes load the box
- **THEN** no performance cell in it reads a clock, and none fails for the load

#### Scenario: The tree's scroll regresses on a quiet box

- **WHEN** the reference stands at its record and the report tree's scroll drops
  five frames or more in two seconds
- **THEN** the family fails naming the tree and the count

#### Scenario: Every row is mounted again

- **WHEN** a change renders every open row of the report's tree
- **THEN** the journey gate fails on every box, on the 600 result run, with 204
  rows against the bound of 100

### Requirement: A timed cell measures the box before it judges the page

A cell that reads a clock SHALL first time a fixed reference workload, and SHALL
time it again after each visit, once the visit's page is closed. The workload SHALL be the same computation every
time (script, then elements built and laid out), run in the same browser at the
same processor slow-down, on an empty page with none of the product's code or
styles, as the median of five. Neither the load average nor the frame rate of an
idle page SHALL decide whether the box is quiet.

The workload's quiet-box duration SHALL be recorded for each processor model,
browser version and slow-down in a committed file. Only the recording command
SHALL write it, never a test run, and it SHALL refuse takes that spread more
than 1.25 times. The record and the quiet-box run SHALL be taken by hand on a
quiet box with the processor's clock held (no boost, one kind of core, the same
for both), and the record committed. A record SHALL name that state beside the
processor and the browser, and a run in another state SHALL report "not
measured: no reference for this box".

A visit SHALL count only when the reference before it and the reference after it
both ran within 1.25 times the record. A visit that does not count SHALL be
taken again, up to six visits for the three that count. For a visit that counts, the limit SHALL be
multiplied by the slower reference's ratio to the record, and SHALL never be
made tighter. When the median is over the limit and the visits that count spread
more than 1.5 times, two more SHALL be taken and the five judged. A cell that is then
over its limit SHALL be judged once more from the start, and SHALL fail only when
both judgements are over: a burst that falls inside the visits and between the
references is seen by neither reference.

A cell with fewer than three visits that count SHALL report "not measured: busy
box"; a cell over its limit whose five visits still spread more than 1.5 times
"not measured: unsteady"; a box without a record "not measured: no reference for
this box". Each SHALL name the cell, the reference, the record and the values
read, and SHALL fail nothing outside the quiet-box run.

#### Scenario: The box is slower than the factor

- **WHEN** the reference runs at 1.3 times its record or slower, before or after
  every visit
- **THEN** the cell reports "not measured: busy box" with both durations and does
  not fail; judging the visits anyway reds the harness's own cell

#### Scenario: The box turns busy during a visit

- **WHEN** the reference before a visit is within the factor and the one after it
  is not
- **THEN** the visit does not count and is taken again; dropping the second
  reference reds the unit cell

#### Scenario: The box is a little slower

- **WHEN** both references run at 1.2 times the record and an input with a limit
  of 200 ms is answered in 230
- **THEN** the cell passes, its limit being 240, and prints the value, the limit
  and the ratio; judging against 200 reds the unit cell

#### Scenario: The product is slower

- **WHEN** the reference stands at its record and a view paints over its budget in
  three visits within 1.5 times of each other
- **THEN** the cell fails with the values and the budget: the reference holds no
  product code, so a slower product never reads as a busy box

### Requirement: The motion probe reads its own windows

The styleguide's motion probe SHALL judge only the frames inside the
interaction it measures. It is a timed cell: it SHALL take the reference before
and after its interactions, and on a box slower than the factor it SHALL report
"not measured: busy box" and fail nothing outside the quiet-box run. Its dropped-frame rule SHALL compare like
with like: a frame's time and its limit are both wall time, or both budget
time.
An interaction that is over the budget when this requirement lands SHALL
be named in the probe with its measured number, SHALL not get worse by more than
10 percent, and SHALL leave the list when it is cured.

#### Scenario: A slow frame between two interactions

- **WHEN** a frame is dropped before the first interaction starts
- **THEN** the probe does not count it; reading the whole run's frames reds
  the probe's own unit cell

#### Scenario: A slow frame inside an interaction

- **WHEN** an animation frame inside the card's opening exceeds the budget
- **THEN** the probe fails and names the interaction and the frame

## MODIFIED Requirements

### Requirement: The scale family states its precondition

The scale family SHALL run where its precondition is stated: a recipe
that times the reference workload ("A timed cell measures the box before
it judges the page") before the first timed cell and, when it runs slower
than the factor allows, reports the run as not measured with the
reference, its record and the load instead of failing. A box without a record
is not a busy one: there the recipe SHALL go on, every leg and the motion probe
SHALL run with their counted checks judged, and each timed reading SHALL report
"not measured: no reference for this box" and fail nothing outside the
quiet-box run. The motion probe SHALL run in both forms of the recipe. Its fixtures
SHALL be seeded by the recipe, idempotently, before the tests, and
never inside a timed test.

The quiet-box run SHALL be the same recipe in its strict form, run by
hand on a quiet box before a release. It SHALL measure every timed cell,
the motion probe's among them, and SHALL fail on a cell that is over its
limit and on a cell that is not measured, for whatever reason. It SHALL
fail too when the reference runs more than 1.25 times faster than its
record, which was then taken on a busy box and is recorded again.

#### Scenario: The box is busy
- **WHEN** the reference runs slower than the factor allows
- **THEN** the recipe reports not measured with the reference and the
  record, and fails no test

#### Scenario: The box has no record
- **WHEN** the plain run starts on a box without a record
- **THEN** it seeds and runs every leg and the motion probe, judges their counted
  checks, reports each timed reading "not measured: no reference for this box"
  and exits 0; stopping before the seed reds the harness's own cell

#### Scenario: The box is quiet and the surface regresses
- **WHEN** the reference is within the factor and a scroll exceeds its
  frame budget
- **THEN** the recipe fails naming the surface and the measurement

#### Scenario: The fixtures are absent
- **WHEN** the recipe starts on a scratch server without the scale
  fixtures
- **THEN** it seeds them before the first test and reports progress,
  and no timed test waits on the seed

#### Scenario: A measurement is missing in the quiet-box run
- **WHEN** the quiet-box run ends with one timed cell not measured and
  every other one green
- **THEN** it fails naming the cell and the reason; the same result in
  the plain run exits 0
