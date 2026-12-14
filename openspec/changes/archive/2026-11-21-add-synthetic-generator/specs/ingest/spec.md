# ingest Specification

## ADDED Requirements

### Requirement: The synthetic generator produces scale fixtures

A generator SHALL produce Allure2-results directories at the 4000-
result/1GB shape with deep hierarchy, controlled status randomness,
grouping labels (per-run and per-result), setup/teardown stages,
metrics, raw and HTML descriptions, mixed attachments with a
controlled duplicate fraction, and parameterized retry chains, fast
enough to generate in under a minute.

#### Scenario: A default run

- **WHEN** the generator runs with default flags
- **THEN** a ~4000-result ~1GB results directory exists that ingests
    cleanly with the expected grouping labels and retry chains
