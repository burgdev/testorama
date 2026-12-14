## ADDED Requirements

### Requirement: A manual breaker reset is closed and audited outside the observing transaction

The system SHALL keep a manual breaker reset out of the write
transaction that observes it. A probe that observes an operator's
manual reset (the reset row's `resetAt` later than the circuit's last
trip) while its caller holds a write transaction SHALL answer the
circuit as not blocking, as it does today. It SHALL NOT close the
circuit, write the reset's audit row or issue any other statement on
the write pool while its caller holds that transaction. The circuit
SHALL close and its `detector.breaker.reset` audit row SHALL be written
together by an apply that runs outside any write transaction its own
caller holds: the observing holder's apply once its transaction has
ended, or an earlier apply by any probe that holds none. The row's
shape is unchanged (actor `system`, target
`detector:<producer>@org:<org>`, `path` `manual`) and it is written on
the applying call's context. The close SHALL be a compare-and-set: a
circuit that is already closed, or that has re-tripped since the
reset, is left as it stands and gets no row. A probe that holds no
transaction SHALL close and audit at once through the same
compare-and-set. One manual reset SHALL write exactly one reset row. A
reset row that fails to write SHALL NOT undo the matching or the park
resolution the transaction committed, and SHALL be logged with its
action named.

#### Scenario: The consumer completes under a manual reset

- **WHEN** a project's primary is an async detector whose circuit is open, an operator writes a manual reset after the trip, and the consumer processes a failed result of that project in its write transaction
- **THEN** the event completes, the circuit reads closed, and exactly one `detector.breaker.reset` row with `path` `manual` is written after the transaction has ended

#### Scenario: The park sweep completes under a manual reset

- **WHEN** the park sweep resolves a parked result of that project in its write transaction while the circuit is open and the reset is newer than the trip
- **THEN** the resolution completes, and the reset's row is written after the transaction has ended, never while it holds the write connection

#### Scenario: Two observers write one row

- **WHEN** a transaction's probe observes a reset and a probe outside any transaction closes the same circuit before that transaction ends
- **THEN** exactly one `detector.breaker.reset` row is written for that reset

#### Scenario: A failed reset row never undoes the work

- **WHEN** the reset's audit row fails to write after the consumer's transaction has committed
- **THEN** the event's committed rows stand, the circuit stays closed, and the failure is logged naming `detector.breaker.reset`
