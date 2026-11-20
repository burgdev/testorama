# gates Specification

## Purpose
TBD - created by archiving change add-quality-gates. Update Purpose after archive.
## Requirements

### Requirement: Per-project gate policies of ordered rules

A project SHALL carry at most one gate policy: an ordered list of
1..max_rules rules (deployment cap, default 100) plus a `downgrade`
flag defaulting to false. A rule SHALL be one comparison
`{kind, op?, value}` with `op` ∈ `>` (default) | `>=`, of kinds:
verdict-count rules (`newFails`, `knownFails`, `failed`, `broken`)
over the finish-snapshot counters; `duration` over the run wall time
(finished − created, ms); metric rules (`metricMax`,
`metricMaxDeltaPercent`) on a named metric key over the run's per-key
mean. Writes SHALL require the `project-settings:write` scope and
refuse unknown kinds, metric rules without a metric key, non-finite or
negative values (duration additionally non-zero), and empty rule
lists; the whole list SHALL be replaced atomically by one PUT.

#### Scenario: Policy validation

- **WHEN** a PUT carries an unknown kind, a metric rule without `metric`, a NaN/±Inf value, a zero duration value, an empty rules list, or more rules than the cap
- **THEN** the write refuses with a 400 naming the violated rule index and shape, and the stored policy (if any) is unchanged

#### Scenario: Policy removal

- **WHEN** a DELETE removes the policy
- **THEN** subsequent runs finish without a gate outcome, and runs that already carry one keep it


### Requirement: Gates evaluate inside the finish transaction

Gate evaluation SHALL run inside the same transaction as the verdict
snapshot, on every finish path (explicit, implicit-batch,
heartbeat-timeout), immediately after the counters/verdict snapshot is
computed. The outcome SHALL be stored on the run — `passed` or
`violated` with the violated rules and reasons plus the evaluated rule
snapshot — atomically with the lifecycle transition. Runs finished
with no policy SHALL store no outcome. A straggler batch on a finished
run and an idempotent re-finish SHALL NOT re-evaluate or rewrite the
stored outcome (the snapshot law). The stored result SHALL stay
bounded: the violated and skipped detail lists SHALL carry at most 100
entries each; when more rules matched, the dropped counts SHALL be
noted in the result (`violatedTruncated`, `skippedTruncated`) and the
outcome and the event's count fields SHALL reflect the full
evaluation.

#### Scenario: Report-only outcome lands with the snapshot

- **WHEN** a run finishes whose policy is violated by its counters and `downgrade` is false
- **THEN** the run's stored outcome is `violated` with the violated rule list, and the stored verdict and counters are exactly the snapshot values — no mutation

#### Scenario: Opt-in downgrade

- **WHEN** `downgrade` is true and a violated policy meets a run whose presented snapshot verdict is `passed`
- **THEN** the stored verdict becomes `failed` in the same transaction while the counters stay truthful, and every surface presents the run as failed

#### Scenario: No re-evaluation after the finish

- **WHEN** a late batch lands on the finished run or the finish endpoint is called again
- **THEN** the stored gate outcome and verdict are unchanged

#### Scenario: Detail lists are bounded at a raised cap

- **WHEN** a policy at an operator-raised `max_rules` produces more than 100 violated or skipped rules at finish
- **THEN** the stored result carries the first 100 detail entries of each list and notes the dropped counts, and the `gate.outcome` event's `violatedCount`/`skippedCount` are the true totals


### Requirement: Metric rules read the run-anchored aggregates

Metric rules SHALL be evaluated against the run's per-key mean over
its run-scope metric summaries, and delta rules against the most
recent earlier run's per-key mean of the same key (chronological by
run creation). A `metricMax` rule whose key the run did not report
SHALL be violated with a reason naming the key (fail-closed). A
`metricMaxDeltaPercent` rule without a baseline (no earlier run
carries the key) or with a baseline mean of zero SHALL be skipped with
a reason — never violated, never blocking. When the earlier carrier
was purged by retention (its summaries survive, its run row does not),
the skip reason SHALL name the purge explicitly (the run-purged state
— add-storage-analytics-retention A4), never the "a first run cannot
regress" reading. The delta percentage SHALL
be `(mean − baseline) / |baseline| · 100`, and the rule SHALL be
violated when the worse-direction change exceeds `value`: an increase
when the key's better direction is `lower` or unset, a decrease when
it is `higher`.

#### Scenario: Regression against the previous run

- **WHEN** a run's mean for a gated key rises 25% over the previous run's and the rule allows 10% with no better direction configured
- **THEN** the rule is violated with the observed and baseline values in the reason

#### Scenario: Improvement never violates without a direction

- **WHEN** a run's mean drops 25% under a `metricMaxDeltaPercent` 10 rule with better direction unset
- **THEN** the rule is not violated; with better direction `higher` configured for the key, the same drop IS violated

#### Scenario: The purged baseline carrier

- **WHEN** a delta rule's most recent earlier carrier run was purged by retention and
  no live carrier remains
- **THEN** the rule is skipped with a reason naming the purge (the run-purged state),
  not the first-run reason


### Requirement: Outcomes surface on every read plane

The run payload (finish response, detail, list rows) SHALL carry the
full gate result (outcome, downgrade, evaluated rules, violated,
skipped) when a policy was evaluated at finish, and omit it otherwise.
The testRuns CSV export SHALL carry a trailing `gate` column
(passed | violated | empty). The `testrun.finished` payload SHALL
embed the same gate block, and a `gate.outcome` event SHALL be written
to the outbox whenever a policy evaluated — passed or violated — with
flat top-level fields (`outcome`, `verdict`, `violatedCount`) so
notification predicates can filter it. `gate.outcome` SHALL be a
subscribable event type in both closed-set declarations (notify router
and plugin manifests). The project-plane settings export SHALL carry
the gate policy as a `gates` section, and imports SHALL apply it
upsert-by-key like every other section.

#### Scenario: Notification subscription on gate events

- **WHEN** a subscription names `gate.outcome` with predicate `outcome != passed` and a run finishes with a violated policy
- **THEN** the subscription routes the event like any other

#### Scenario: Export carries the policy

- **WHEN** the project plane is exported and re-imported
- **THEN** the gate policy travels in the `gates` section and applies identically


### Requirement: The rule cap is a deployment knob

The server configuration SHALL expose `gates.max_rules`
(`TESTORAMA_GATE_MAX_RULES`, default 100, range 1..10000) capping one
policy's rule count at write time, in the config file, the
environment, and the published JSON Schema.

#### Scenario: Cap enforced

- **WHEN** a PUT carries more rules than the configured cap
- **THEN** the write refuses with a 400 naming the cap
