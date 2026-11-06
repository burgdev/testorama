## MODIFIED Requirements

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
