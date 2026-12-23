# Result formats

What Testorama reads today, field by field: **Allure2** result directories
(normalizer `allure2@1`) and **JUnit** XML (normalizer `junit@1`). Both are
auto-detected from file names inside any upload; you never declare the
format. Everything else in an upload (logs, screenshots, unknown files) is
stored raw as an attachment.

The Allure results format is shared by the Allure 2 and Allure 3
adapters, so results from either generation land unchanged; published
Allure 2 and Allure 3 report sites are additionally importable through
the URL import ([Import from a URL](../send-results/import.md)). Later
formats (CTRF, TRX, Go test2json) are registry additions; no date
promised.

## Allure2 (`*-result.json`)

The canonical format: everything the Allure adapters emit is consumed:

| Allure2 field | Maps to | Notes |
| --- | --- | --- |
| `uuid` | result id | absent → derived from the filename. Also the **pairing key for containers**: a `*-container.json`'s `children` name these uuids (the file's own value, never its name — allure-pytest names every file with a fresh uuid), so a test's set-up and tear-down attach to the result whose `uuid` they name |
| `historyId` | case identity | case-key candidate (2nd priority) |
| `testCaseId` | case identity | case-key candidate; a `testCaseId`/**`ALLURE_ID`** label wins |
| `name` | result name | |
| `fullName` | result full name | last-resort case key (hashed) |
| `status` | result status | `passed` \| `failed` \| `broken` \| `skipped` \| `unknown`; anything else → `unknown`, never fatal |
| `statusDetails.message` (or `statusMessage`) | message | `statusDetails` wins |
| `statusDetails.trace` | trace | |
| `stage` | stage | |
| `start` / `stop` | start/stop (unix ms) | duration derived when absent |
| `parameters` | test parameters | parameterized results key separately |
| `labels` | test labels | malformed entries (no name/value) are skipped, not fatal |
| `links` | links | |
| `steps` | steps | preserved verbatim (JSON) |
| `attachments` | attachment refs | matched by source name to files in the same or any batch of the test run |

Case identity (retry chains and de-duplicated counters hinge on it),
first match wins:

1. an `ALLURE_ID` or `testCaseId` **label**,
2. the `testCaseId` field,
3. the `historyId` field,
4. a hash of `fullName`.

### Allure2 directory context files

| File | Effect |
| --- | --- |
| `executor.json` | CI context → test run properties; `buildName` + `buildOrder` also form the default test run `external_ref` (`ci-tests#42`) |
| `environment.properties` | key=value lines → test run properties |
| `categories.json` | stored raw only (not parsed yet) |
| `*-container.json` | parsed: a test's set-up and tear-down (`befores` / `afters`), paired to the results its `children` name by their `uuid`; stored raw with its registry row as a result file is. Rendered as the report's Set up and Tear down groups, in chronological order beside the result file's own stages; a fixture's attachments stay under the fixture; the result's own status, timing and body never change. A container that arrives before or after its result still pairs; a re-sent container changes nothing; a changed one replaces its earlier fixtures. Runs ingested before this paired with nothing (no backfill) |
| `*-attachment.*` | stored raw + content-addressed blob (`blobs/<sha256>`, deduped across test runs) |

## JUnit XML (`*.xml`)

`<testsuites>` or bare `<testsuite>` roots, nested suites included; tolerant
of the Ant/JUnit4/5, Surefire/Failsafe, pytest, Jest, and Cypress dialects
(unknown attributes ignored):

| JUnit element | Maps to | Notes |
| --- | --- | --- |
| `testcase/@name` | result name | |
| `testcase/@classname` (+ name) | full name | absent → suite path (`unit / auth`) |
| `testcase/@time` | duration | seconds → ms |
| `testcase/failure` | `failed` | message attr, else body text |
| `testcase/error` | `broken` | |
| `testcase/skipped` | `skipped` | |
| `testcase/flakyFailure`, `rerunFailure` | `passed` + flaky | Surefire rerun dialect |
| (none of the above) | `passed` | the parser never emits `unknown` |
| failure/error body text | trace | fallback: `system-err` |
| `testcase/properties/property` | test parameters | |
| `testsuite/properties/property` | test run properties | |
| `testsuite/@timestamp` | ordering anchor | used when a case carries no times; offset-less stamps read as UTC |
| suite name | `suite` label | nested suites join as `parent / child` |

JUnit carries **no CI metadata**: nothing in the XML tells Testorama which
test run the run belongs to, so the upload must carry `X-Testrun-Ref` (or the
test run must exist); the executor.json fallback does not exist for this
format.

## Import-only formats (plugin platform)

Everything above is what a plain UPLOAD may contain. The IMPORT paths
(remote import, `testo` CLI) additionally classify and convert through
the plugin platform ([the plugin protocol](plugins.md)): JUnit
XML and Open Test Reporting (OTR, schema 0.2.0: both event-based and
hierarchical XML) arrive as first-party format plugins
(`testorama.junit`, `testorama.otr`) speaking the public protocol, and
third-party formats plug into the same interface. Plugin converts write the
native allure-results layout (including `environment.properties` from
suite-level properties; Surefire rerun dialects land as passed + a
`flaky` label; the allure2 schema has no flaky field) and the host
validates that output adversarially before it ingests.

### Cucumber JSON (`cucumberjson` plugin)

Cucumber's native JSON report (the array-of-features shape emitted by
the Cucumber family (Ruby/reference, Cucumber-JVM, Cucumber-JS,
SpecFlow, behave). Detection: a `.json` file that parses as an array
with at least one feature-shaped element (`keyword: "Feature"` + an
`elements` array); auto-detected inside any import source:

| Cucumber JSON element | Maps to | Notes |
| --- | --- | --- |
| `elements[]` (type ≠ `background`) | one result | backgrounds are ignored (matching the Allure 3 reference behavior) |
| `uri`/feature `name`/feature `id` + `#` + scenario `name`/`id` | full name | empty strings count as missing |
| feature `name` | `feature` label | |
| feature + scenario `tags` | `tag` labels | |
| `steps[]` | nested steps | `keyword name` joined (trimmed; placeholders when either half is missing) |
| step `result.status` | step status | passed/skipped(+pending)/failed; `undefined`/`ambiguous` → `broken`; anything else → `unknown` |
| worst step by priority | result status | failed < broken < unknown < skipped < passed, first wins ties; no steps → `unknown` + "Step results are missing" |
| `result.error_message` | trace | also kept on passed steps (step level only) |
| `before[]` / `after[]` hooks | leading / trailing steps | spec extension (embeddings and all); the Allure 3 reference ignores hooks |
| `doc_string` | "Description" attachment | `text/markdown` unless `content_type` set |
| `rows` (data table) | "Data" attachment | `text/csv`, RFC 4180 quoting, CRLF rows |
| `embeddings[]` | attachments | base64-decoded, `mime_type` or `application/octet-stream`, named `name`/"Embedding"/"Embedding N" |
| step durations | (none) | the format carries no wall clock: durations are NOT synthesized (no start/stop), matching the Allure 2 cucumber family |

### Xcode result bundles (`xcresult` plugin)

Apple `.xcresult` bundles. The plugin reads the bundle's relational
object store (`database.sqlite3`, the Xcode 16+ `xcresulttool`
storage) natively: **no macOS, no `xcrun`, no Xcode needed**; bundles
convert on any Testorama host. (Pre-Xcode-16 bundles, whose store is
the proprietary plist archive, are refused with a clear error, never
a silent empty report.) Detection: a directory named `*.xcresult` or
holding an `Info.plist` in one of the bundle's well-known locations.

| Bundle object | Maps to | Notes |
| --- | --- | --- |
| `TestCaseRun` | one result | per action/test-plan/testable/suite/run chain |
| identifier URL | full name | |
| test `summary` / `name` | result name | display summary wins; `name` also lands on the `testMethod` label |
| run `result` | status | Success/Expected Failure → `passed`; Failure → `failed` (or `broken` when the worst failure is a thrown error); Skipped → `skipped` |
| failures + expected failures | zero-duration steps | message = compact description (expected ones prefixed with the failure reason); multiple failures aggregate to the oracle's "N failures have occured…" messages |
| symbolicated call stacks | traces | only symbolized frames; `compiler-generated` dropped |
| activities | nested steps | chronological; attachment-container activities flatten to attachments; `allure.*` activities apply the Allure API (labels, links, parameters, name, flaky/muted/known) |
| bundle/testables/suites | labels | `parentSuite` (bundle) / `suite` / `subSuite` (display names), `testClass` (suite identifiers), `package` (project.bundle), `host` (the Mac driving the run) |
| destination / arguments / repetitions / plans | parameters | Device (+ Device Details when several destinations, excluded), test arguments, Repetition (excluded), Test Plan (excluded, when several) |
| tracked issues | `issue` links | URL or bare identifier |
| attachment payloads | native attachments | extracted from the bundle's `Data/` store, typed by UTI → media type, nameless ones "Attachment"/"Attachment N" |
| action start + run duration | start/stop | the oracle carries duration only; Testorama anchors at the action's real start (the same anchoring rule the core JUnit parser applies) |

Building the first-party format plugins for the plugin dir:

```sh
go build -o <plugins-dir>/junit/junit        ./plugins/junit
go build -o <plugins-dir>/otr/otr            ./plugins/otr
go build -o <plugins-dir>/cucumberjson/cucumberjson ./plugins/cucumberjson
go build -o <plugins-dir>/xcresult/xcresult  ./plugins/xcresult
```

(the `plugin.yaml` manifests copy along from each plugin directory;
see [Manage plugins](../self-hosting/plugins.md))

## Shared behavior

- Filenames drive detection: `*-result.json` = Allure2 result, `*.xml` =
  JUnit, everything else = raw/attachment. Directory nesting is flattened
  (dispatch is on the base name).
- One result file = one parsed result (JUnit XMLs expand to many); one
  *case* per dedup key, latest attempt counts, retries chain (`retry_of`),
  disagreements mark the case `flaky`.
- Parse failures never reject the batch: the file is quarantined
  (`ingest.quarantine`), the rest indexes.
- Uploads are content-hashed per filename: identical bytes → `noop`; changed
  bytes → new immutable version (`-v2`) and re-index. See
  [Send results](../send-results/index.md).
