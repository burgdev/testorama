# offline-report Specification

## Purpose
TBD - created by archiving change add-offline-report. Update Purpose after archive.
## Requirements

### Requirement: The result-document API

GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/document SHALL
return the synthesized per-result document (the same shape the awesome
data serves) with an ETag from the snapshot; a sibling attachments
route serves the raw blobs. Both use the API plane's project-scope +
run-visibility checks. The old report-mount routes remain (the vendored
viewer consumes them).

#### Scenario: the TUI reads the API, not the awesome path
- **WHEN** the TUI opens a result detail
- **THEN** it fetches /api/v1/.../results/{rid}/document and .../attachments/{hash}; zero reads under /report/awesome/


### Requirement: Offline mode

testo tui PATH SHALL ingest a local allure-results dir in-process
(scratch dir: SQLite + blobs under os.MkdirTemp), synthesize via the
same Synthesizer, and render the same views — no server, no network.
The scratch dir SHALL be removed on every exit path (defer, SIGINT/
SIGTERM) and stale dirs swept on boot. RSS target: 16k results
≤512 MB.

#### Scenario: run → browse, zero setup
- **WHEN** testo tui ./allure-results runs
- **THEN** results appear in the same views as the server mode; exiting (q or Ctrl-C) removes the scratch dir entirely
