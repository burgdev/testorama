# testdata/report + testdata/report-static — provenance

Both directories are a TRIMMED but UNMODIFIED slice of a genuine Allure 2
report generated with the official CLI:

- suite: scratch pytest + allure-pytest + pytest-rerunfailures run
  (nested `allure.step` contexts, a failing step with a per-step JSON
  attachment, a broken test, a session-fixture attachment, and one test
  that fails its first attempt and passes on rerun)
- executor.json + environment.properties written into the raw
  allure-results (CI-context shape)
- generated: `allure generate` — **allure-commandline 2.34.1**
  (downloaded from Maven Central:
  `io.qameta.allure:allure-commandline:2.34.1`)

The entity shapes in `data/test-cases/*.json` were additionally verified
against the upstream sources the review names (allure-framework/allure2,
master): `allure-plugin-api/src/main/java/io/qameta/allure/entity/
TestResult.java` and `StageResult.java` (flat `statusMessage`/
`statusTrace`, `testStage`/`beforeStages`/`afterStages`),
`entity/Step.java` (recursive steps, flat status fields), and
`allure-generator/src/main/java/io/qameta/allure/retry/RetryItem.java`
(`{uid, status, statusDetails: <string>, time}` in `extra.retries`).

Trimmed from the CLI output (not consumed by the importer, kept out to
keep the fixture reviewable): `app.js`, `styles.css`, `favicon.ico`,
`plugin/`, `export/`, `history/`, `data/*.csv`, `data/packages.json`,
`data/categories.json`, some widgets. Nothing in the retained files was
edited. `report/` is served by an autoindex host in tests; `report-static/`
is byte-identical and served by a no-listing static host (its real-world
deployment shape — GH-Pages).

What the fixture pins (see `assertGenuineReportImport`):

- flat `statusMessage`/`statusTrace` on cases and steps
- `testStage` with nested steps, per-step attachment refs and parameters
- `beforeStages` attachments (the environment fixture output)
- `extra.retries` on the latest attempt + the hidden earlier-attempt
  entity file (`hidden: true`, `retry: true`)
- widgets: `executors.json` (array; buildOrder 7 wins),
  `environment.json` (items), `summary.json` (reportName + time)

## testdata/report-legacy — provenance

Handcrafted (NOT CLI output): the RESULT-file shape for case files
(nested `statusDetails{}`, top-level `steps`/`attachments`/`retries`,
source-named `-result.json` case files, a `data/test-cases.json` flat
index). Kept as the tolerance fixture — the importer still accepts this
shape, but it is not what real reports emit. `testdata/results/` (raw
allure-results shape) is likewise handcrafted but shape-checked against
genuine `allure-pytest` output.
