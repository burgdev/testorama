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
