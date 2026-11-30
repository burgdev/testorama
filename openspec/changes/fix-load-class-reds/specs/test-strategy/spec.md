# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: Every timing bound states its margin and what it proves

Every timing bound that a change adds or widens in a test SHALL state
its margin and what it proves (existing bounds are grandfathered: the
Go tests hold about 544 literal bounds without the comment, ledgered,
not swept):
at its definition, a comment names the quiet-host measurement it is a
multiple of and the fact it proves (a timeout, a budget, a deadline, a
retry limit). A clock that is not the oracle under test SHALL be set
wide enough that it cannot be the thing that ends the scenario on a
saturated box. A bound declared through the one wait helper (the
test-only package `internal/testutil/wait`) SHALL carry its quiet time
and its multiple in its declaration; the helper SHALL record the
measured time and SHALL NOT fail a passing wait on it. A PRODUCT time
bar (a latency the product claims, asserted by a test) SHALL be
asserted in the build that measures the product, the non-race build,
and under the race detector SHALL be recorded without assertion: a
race build measures the detector's overhead, so a bar widened for it
is an arbitrary number. The clause binds product bars added or widened
from `fix-load-class-reds` (2026-11-29) on; the race-build bars already in the tree
(importfmt's perf smoke, the srv startup budget, the soaks) are
ledgered, not swept. The reading that turns the margin into the
product's problem (half the bar, quiet, in the non-race build) SHALL
route the reading to the product's owner as a product fix, never into
a wider bar.

#### Scenario: A budget is read where a kind was expected
- **WHEN** a test observes a breach kind and leaves a job budget at its
  default
- **THEN** the saturated run reads a clock breach instead of the kind,
  and the test is a load-class defect to fix

#### Scenario: A bound is added or widened
- **WHEN** a change adds or widens a timing bound
- **THEN** the bound's comment states the measured quiet time, the
  multiple and what it proves, and the review checks the three

#### Scenario: A bound declared through the helper
- **WHEN** a change adds or widens a timing bound through the one wait
  helper
- **THEN** the declaration names what the bound proves, its quiet time
  and its multiple, a declaration without them is refused, and the
  measured time is logged without failing a passing wait

#### Scenario: A product bar runs under the race detector
- **WHEN** a test carrying a product time bar runs at `-race`
- **THEN** it records its reading with the build's name and skips the
  bar's assertion, naming the detector's overhead, and it never passes
  on the unasserted bar

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading rises above half the
  product bar
- **THEN** the reading goes to the product's owner as a product fix,
  and the bar stays where the product claim put it
