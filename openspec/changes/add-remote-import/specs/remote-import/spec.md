# remote-import Specification (delta) — static-host report fixes

Update to the archived add-remote-import change's remote-import spec:
classification and the static-host path set learn the shapes real
publishers serve.

## MODIFIED Requirements

### Requirement: URL as an upload source

The `testo upload` command MUST accept an HTTP(S) URL as the source. The
client MUST resolve the location shape — single archive (zip/tar.gz),
HTTP directory listing, or published Allure 2/3 report — classify the
format, transform to results, and upload through the existing batch/tus
lanes. Static-report marker probing MUST try `widgets/summary.json`
(allure2, first) and the report root's `summary.json` and
`test-results.json` (allure3) — the root `summary.json` marker
complements the widgets probe, never replaces it. The allure3 result
index (`test-results.json`) MUST be accepted in every shape allure3 CLI
versions emit — the `{byId:{}}` map, `{results:[{id}…]}`, a bare array
of `{id}` objects, and `{testResults:…}` variants — with ids
charset-validated whatever shape delivered them. With `--include-report`
the client uploads the zipped location to the run-level snapshot lane
(`POST …/testruns/{ref}/remote-import/snapshot`, scope `imports:write`)
— the tus lane is result-scoped by contract and cannot carry a run-level
zip.

#### Scenario: Archive URL ingests as raw results

- **WHEN** the URL serves a zip containing `allure-results/*-result.json`
- **THEN** the archive is stream-unzipped, results parse through the
  allure2 lane, and the batch response reports imported/deduped counts

#### Scenario: Published report URL ingests test data

- **WHEN** the URL is an Allure 2 report root (has `data/test-cases/`
  and `widgets/`)
- **THEN** per-test records, attachment bytes, executor, and environment
  properties import as results with attachments
- **AND** history depth beyond the report's aggregates is absent, not
  synthesized

#### Scenario: Owner-shaped allure3 index still classifies

- **WHEN** a static-hosted allure3 report serves a `test-results.json`
  that is not the 3.16.0 `{byId:{}}` map (a `results` wrapper, a bare
  entry array, or a `testResults` variant) and its `widgets/` tree
  carries no `summary.json`
- **THEN** the index parses, ids are charset-validated, and the location
  classifies and imports exactly like the fixture shape (hostile ids in
  any shape are dropped selectively — never a fetch path)

#### Scenario: Root summary.json marks a static report

- **WHEN** a static host serves a published report whose root carries
  `summary.json` but whose `widgets/summary.json` and result index are
  absent or unparsable
- **THEN** the root summary classifies the location as a static report
  tree; the classify-error envelope (when formats still do not match)
  names every probe tried, markers included

#### Scenario: Unrecognized location fails honestly

- **WHEN** the location matches no registered format and none is forced
- **THEN** the command exits non-zero with a classification error naming
  what was probed

## ADDED Requirements

### Requirement: Static-host known path set

On static report hosts (directory indexes off), the location's listing
surface MUST enumerate the report vocabulary the import formats read:
the widget files (`widgets/executor.json`, `widgets/executors.json`,
`widgets/environment.json`, `widgets/allure_environment.json`,
`widgets/summary.json`) and the known root files (`index.html`,
`summary.json`, `test-results.json`). Enumeration MUST be
existence-checked — a static listing never names a file the host does
not serve — and a Walk from the root MUST cover exactly that set. The
report data directories keep their index-driven enumeration; hash-named
attachment bytes remain reachable by reference only.

#### Scenario: Widget files enumerate on a static host

- **WHEN** a static-hosted Allure 2 report carries
  `widgets/executors.json` and `widgets/environment.json` but no
  `widgets/executor.json`
- **THEN** listing `widgets` names the two served files (and every other
  known name the host serves), never the absent one

#### Scenario: Environment and executor land in the ingested run

- **WHEN** a static-hosted Allure 2 report imports and its batch ingests
- **THEN** the batch carries `executor.json` (from the executor widget,
  array form resolved by latest buildOrder) and `environment.properties`
  (from the environment widget), and the run's property rows carry the
  executor facts (executor source) and the environment keys (file
  source)
