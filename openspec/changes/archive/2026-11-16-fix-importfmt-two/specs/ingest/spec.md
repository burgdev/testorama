## ADDED Requirements

### Requirement: File-derived properties land from every batch

`environment.properties` (and every file-derived property source) MUST
attach to the testRun from EVERY batch that carries it — the ingest
commit collects the batch's file-derived properties and upserts them
idempotently (`ON CONFLICT … DO UPDATE` for `source=file` rows). The
write never fires only at run mint or only on the first batch: a
multi-batch import whose walker order puts the property file in a LATER
batch (hex-named result files sort before `environment.properties`; the
report walkers emit widgets-derived properties in the FINAL batch, after
every record) must land those properties exactly as a single-batch
import would. Wrapper executor context still claims its keys on arrival
(any batch); file props fill the rest.

#### Scenario: Multi-batch raw-results import keeps environment.properties

- **WHEN** a results directory larger than one sink batch (e.g. 600
  hex-id result files + `environment.properties`, three 256-file batches,
  the env file in the LAST batch) imports through the streaming sink —
  each batch landing through the real ingest path, the run late-bound
  after the first batch, live throughout, finished explicitly at the end
- **THEN** the finished run carries every `environment.properties` key
  as a `source=file` property row

#### Scenario: Generated-report import keeps widget-derived properties

- **WHEN** a generated report imports in multiple batches and its
  environment widget (`widgets/allure_environment.json` /
  `widgets/environment.json` → `environment.properties`) is emitted in
  the FINAL batch — after every result record
- **THEN** the run carries the widget-derived keys as `source=file`
  property rows

#### Scenario: A later batch's re-uploaded file properties update in place

- **WHEN** a property file re-lands in any batch with changed values
  (a CI retry reusing the run)
- **THEN** the `source=file` rows update in place (the existing DO
  UPDATE law), one row per (testRun, key, source)
