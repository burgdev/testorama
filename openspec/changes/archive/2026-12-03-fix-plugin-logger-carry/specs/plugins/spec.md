# plugins Specification (delta)

## MODIFIED Requirements

### Requirement: Bounded transform dispatch (per-plugin backpressure)
Plugin transform hooks SHALL run behind per-plugin bounded queues with a global
in-flight budget: admission is bounded in time, a failed admission is dead-lettered
with per-plugin accounting, the per-plugin fail policy decides the batch's fate, and
stop drains admitted work.

#### Scenario: Slow or hung plugin never blocks ingest
- **WHEN** a plugin's transform hook is slow, hung (per-call budget exceeded), or the
  plugin is disabled mid-flight
- **THEN** every ingest batch completes within bounded time: wire calls return on their
  budgets, excess submissions drop at admission, and post-breaker batches carry a
  shorter chain (a disabled plugin exposes no hooks)

#### Scenario: Drop honors the fail policy
- **WHEN** a transform job is dead-lettered at admission (queue full, global budget
  exhausted, dispatcher stopped)
- **THEN** a fail-open plugin's batch commits flagged transform_skipped, and a
  fail-closed plugin's batch is rejected whole (nothing indexed) — per the plugin's
  declared policy

#### Scenario: Dead-letter accounting is observable
- **WHEN** jobs are waiting in a lane or dropped at admission
- **THEN** the plugin's status surfaces pending and dropped counters, and stop drains
  admitted jobs before the workers exit

#### Scenario: Dead-letter warnings carry the logger the dispatcher was given
- **WHEN** a transform job, or an event delivery (the event dispatcher rides the same
  admission rule), is dead-lettered at admission
- **THEN** the warning is written through the logger the dispatcher was given, or
  through its host's logger when none was given, never through the process default
  logger, and it names the plugin and the reason
