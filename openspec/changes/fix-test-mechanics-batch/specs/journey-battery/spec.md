# journey-battery Specification (delta)

## MODIFIED Requirements

### Requirement: A journey waits on a stable fact

A journey SHALL wait for a fact (an attribute, a URL, a scroll
position, a count) and SHALL NOT sleep for a fixed time and then read.
The law binds new journey code; the fixed waits that predate it stand
grandfathered where they are, and the two journeys the ledger caught
landing after it with no exception recorded (the row semantics' four,
the tab trap's six) are converted by fix-test-mechanics-batch — a
fixed wait that lands after the law carries the reason it exists in
its change's approved spec, or the review names the site and the fact
it should wait on.

#### Scenario: The scroll position
- **WHEN** a journey asserts something that needs a list scrolled
- **THEN** it polls the scroll position until it holds, and states the
  row count that makes the scroll possible

#### Scenario: A fixed wait lands with no recorded reason
- **WHEN** a change lands a journey that sleeps a fixed time and then
  reads, and its approved spec records no reason for the wait
- **THEN** the review returns a fix verdict naming the site and the
  fact it should wait on, and the wait is converted to that fact
