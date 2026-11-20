# run-artifacts Specification

## Purpose
TBD - created by archiving change add-run-artifacts. Update Purpose after archive.

## Requirements

### Requirement: Run-artifact storage
The platform SHALL store run-scoped artifacts in a `run_artifacts` table
with kind (stdout | stderr | error | attachment), name, provenance
source (ingested | api | cli), org_id on every row (the tenancy law),
inline TEXT bodies for text kinds capped at write time, and
content-addressed blob-plane refs (`{org}/blobs/{sha256}` + the blobs
ledger, deduped within the org only) for attachment rows. Row identity
is (testrun_id, kind, name, source): a re-write from the same lane
replaces (latest stdout wins), identical re-ingests are idempotent, and
distinct lanes never clobber each other.

#### Scenario: Idempotent re-ingest
- **WHEN** the same results batch (same `*-globals.json` bytes) uploads
  twice
- **THEN** the run's run_artifacts rows are unchanged (the registry
  noop gates the row pass, exactly like executor.json properties)

#### Scenario: Provenance-scoped replace
- **WHEN** the API lane writes stdout and later the CLI lane writes
  stdout with different content
- **THEN** both rows exist (their source columns differ) and each lane's
  next write replaces only its own row


### Requirement: Allure3 globals ingest convention
The ingest pipeline SHALL read the allure3 results-dir convention — any
file matching `*-globals.json` with `{attachments: [{name, type, source,
environment}], errors: [{message, trace, expected, actual,
environment}]}` — matching the allure3 reader's shapes field-for-field:
unknown fields tolerated, absent members empty, malformed JSON
quarantined like a bad result file. Entries anchor to the run the batch
belongs to (the executor.json journal discipline). Global attachment
bytes resolve from the same batch, an earlier batch's registry, or a
later batch (late linking); a never-arriving source stays an honestly
PENDING row (ref empty), never fabricated bytes.

#### Scenario: Same-batch bytes
- **WHEN** a batch carries a globals file and the attachment file its
  source names
- **THEN** the attachment row lands resolved (hash + blob ref + size)

#### Scenario: Late bytes
- **WHEN** the referenced attachment file arrives in a LATER batch on
  the same run
- **THEN** the pending row fills (blob + ledger + updated row) — never a
  second row


### Requirement: Run-artifacts API
`POST /api/v1/projects/{p}/testruns/{r}/artifacts` (results:write — the CI key lane) SHALL
register global errors and stdout/stderr captures from JSON bodies and global attachments
from multipart file parts; `GET …/artifacts` SHALL answer the globals section (per-kind
counts + 4 KiB capped previews); `GET …/artifacts/{id}` SHALL serve full bodies — inline
text verbatim for text kinds, the blob stream for attachments under the attachment serving
policy (allowlisted inline types, svg CSP pin, active types inert, everything else
downloads). A closed run refuses writes 409. Foreign-org and foreign-project runs answer
404s byte-identical to missing ones; every write is org-stamped.

#### Scenario: Crash capture from CI
- **WHEN** `testo upload --global-stderr crash.log --global-error 'segfault'`
  runs with `--testrun-ref` and no results dir
- **THEN** the ref's run resolves idempotently, both globals register,
  and the run finishes (a complete run with no results)

#### Scenario: Byte-identical foreign 404
- **WHEN** one org's principal probes another org's run id on any
  artifact route
- **THEN** the response is byte-identical to the same probe with a
  nonexistent run id

### Requirement: Globals surfaces
The run detail envelope SHALL carry a `globals` key (the same counts +
previews section) whenever the run has artifacts, absent otherwise; the
TUI run detail SHALL expose the same section as a fold (the [a] plane:
cursor-walkable rows, full-body open via the attachment opener ladder,
esc closes the fold before the detail); `testo run` SHALL auto-capture
the wrapped command's exit code and output tails as run globals on
failure (best-effort — the finish must land even when the capture lane
is down).

#### Scenario: The fold
- **WHEN** a run with global errors is open in the TUI run detail and
  [a] is pressed
- **THEN** the globals fold renders (errors first, counts line, previews)
  and enter on a row opens its full body

#### Scenario: Failed command capture
- **WHEN** the command wrapped by `testo run` exits non-zero
- **THEN** the run carries a global error naming the exit code (signal
  context included) plus stdout/stderr tail globals
