## ADDED Requirements

### Requirement: A plugin's restart is a batch wait, not a park interval

The system SHALL treat a failing result whose enabled plugin type is owned by a LOADED plugin that will describe again without an operator (loaded, starting, restarting, or running without a valid describe) as waiting for the consumer's next batch after the plugin describes: the result SHALL park as every transient unavailability does (the durable record), SHALL stay in the retry set for at most 60 s from its first sighting, re-joining batches with a backoff of 2 s that doubles to a 15 s cap, and the batch that serves it SHALL resolve its open plugin park at once when the fact stored. A result whose owner is stopped, disabling, disabled or in conflict SHALL NOT wait.

#### Scenario: An ingest during a restart lands when the plugin returns

- **WHEN** a failure is ingested while its plugin is restarting, and the plugin describes again before the wait's window closes
- **THEN** the result parks `producer_down` as before, the next due batch after the plugin returns re-joins it, the recovered plugin's fact stores, and the park resolves attached in that batch — no sweep tick, no park interval waited

#### Scenario: The wait is bounded

- **WHEN** a waiting result's owner is not back inside 60 s of its first sighting, or reads stopped, disabled or in conflict at a re-join, or its project stopped enabling the type
- **THEN** the wait ends at that read and the result is the sweep's, exactly as a park was before

#### Scenario: The backoff paces the wait

- **WHEN** a result waits and its owner is still undescribed at a re-join
- **THEN** it re-joins again after 2 s at its sighting, then 4 s, 8 s and 15 s each time after — never once per poll, at most six re-joins inside the window

#### Scenario: A served re-joined member's park resolves at once

- **WHEN** a batch serves a result it re-joined from the retry set, whether the result waited on a restart or was skipped by the batch's own budget, and the fact stores
- **THEN** the result's open plugin park resolves in that batch through the sweep's own engine (attached, negative when the ladder does not attach, or the fallback when the owner reads disabled or its breaker open by then), under the same compare-and-set; a served result whose fact did not store keeps the sweep's schedule and attempts

#### Scenario: A sent call that crashed is the sweep's

- **WHEN** a detect call is written to a plugin that dies on it
- **THEN** the call is served (its outcome recorded), the result does not wait for the batch, and its park is the sweep's — unchanged
