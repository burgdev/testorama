# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: No oracle waits on a transient state

A test SHALL wait for a stable fact (a row's value, a pass's state, a
child's greeting, a spawn epoch, an element's attribute) and SHALL NOT
read a state that a fixed delay was meant to reach. The clock SHALL
bound only how long the fact is awaited. For journeys the law binds
new code and the rows the change names; existing fixed waits are
ledgered, not swept.

#### Scenario: A test starts a detached pass
- **WHEN** a test's own action starts an asynchronous pass whose writes
  can collide with the test's
- **THEN** the test waits until the pass's state leaves `running`
  before its next write

#### Scenario: A journey needs the page scrolled
- **WHEN** a journey asserts something that needs a scroll position
- **THEN** it polls the position until it holds, and never sleeps for a
  fixed time and then reads

#### Scenario: The wait is removed, or anchored too early
- **WHEN** the wait on the stable fact is deleted from a test that
  needs it, or anchored on a fact that precedes the one the next write
  needs
- **THEN** a deterministic oracle fails naming it (a static pin on the
  wait's anchor, or a hold point that holds the window open); a red
  under repetition is evidence, never the oracle

#### Scenario: A resume test's stale id is pruned by the window before the reconnect
- **WHEN** a server integration test shrinks the outbox retention window
  so its own sweep prunes, and resumes the stream with a Last-Event-ID
  older than every retained row
- **THEN** the upload whose id becomes that stale marker writes no more
  outbox rows than the prune threshold (`window + window/4`), so the
  sweep's DELETE never races the tail's poll for the marker's own
  frame, and before the reconnect the test reads the fact through the
  database — no row with an id at or below the marker remains — in a
  bounded poll that fails naming the precondition when the fact never
  holds; the reset frame is thereby caused by the window, never by
  timing luck

#### Scenario: A fact the product publishes behind its own poll is waited for, never read behind a fixed delay
- **WHEN** a web unit cell acts on the mounted view (a step that
  re-creates a pane's bar behind its detail's fetch) and the product
  publishes the fact the cell reads next (the focus, put back from
  the pane's own 25 ms poll) only on a later tick
- **THEN** the cell awaits the fact through the shared helper
  (`waitForFact`) after the action and reads it once it holds, never
  behind a fixed number of flushes and macrotask hops; the publication
  removed reds at the wait's message naming the fact, the publication
  held back leaves the cell green, and the same copy with the wait
  removed reds under the hold on every run (its rate without one is
  recorded in the change: a red under repetition is evidence, never
  the oracle) (`fix-test-mechanics-batch-7`,
  `web/tests/reportPaneKeys.spec.ts`)

#### Scenario: A detached pass outlives its test into the next test's clock override
- **WHEN** a test's own action kicks a detached pass (a re-triage lane
  on a background context, reading the package clock through
  `nowMillis`) and the test ends, or a later test overrides that clock
- **THEN** the kicking test awaits the pass in a cleanup registered
  after the kick, so it runs before the environment's own cleanups on
  a green or a red, and the overriding test writes the package clock
  only at its two quiet points (before its environment exists, and
  restored after the environment's cleanups), moving it through an
  atomic in between; the wait removed reds under `-race` with the two
  tests in file order once the box is loaded (a probabilistic mutant:
  its count is recorded in the change) (`fix-test-mechanics-batch-7`,
  `internal/triage`)
