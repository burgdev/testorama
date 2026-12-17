# tui Specification (delta)

## MODIFIED Requirements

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

#### Scenario: The OpenAPI schema names the release's identity keys
- **WHEN** the OpenAPI document's schema for the per-result document
  (`ResultDocument`) is read, and the dated docs snapshot beside it
- **THEN** the schema names `testCaseHash`, `parametersHash`, `retryHash`,
  `environmentHash` and `retriesStatusChange` with their types and their
  meaning — Testorama's own ids and hashes under the release's names,
  `testCaseHash` being the case id and not Allure's md5 — and states that an
  empty `testCase.allureId` is omitted
- **AND** the dated docs snapshot equals the canonical document
