# Result formats

What Testorama reads today, field by field: **Allure2** result directories
(normalizer `allure2@1`) and **JUnit** XML (normalizer `junit@1`). Both are
auto-detected from file names inside any upload — you never declare the
format. Everything else in an upload (logs, screenshots, unknown files) is
stored raw as an attachment.

Later formats (allure3, CTRF, TRX, Go test2json) are registry additions; no
date promised.

## Allure2 (`*-result.json`)

The canonical lane — everything the Allure adapters emit is consumed:

| Allure2 field | Maps to | Notes |
| --- | --- | --- |
| `uuid` | result id | absent → derived from the filename |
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

Case identity (retry chains and de-duplicated counters hinge on it) — first
match wins:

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
test run must exist) — the executor.json fallback does not exist for this
format.

## Import-only formats (plugin platform)

Everything above is what a plain UPLOAD may contain. The IMPORT lanes
(remote import, `testo` CLI) additionally classify and convert through
the plugin platform ([the plugin protocol](plugin-protocol.md)): JUnit
XML and Open Test Reporting (OTR, schema 0.2.0 — both event-based and
hierarchical XML) arrive as first-party format plugins
(`testorama.junit`, `testorama.otr`) speaking the public protocol, and
third-party formats plug into the same seam. Plugin converts write the
native allure-results layout (including `environment.properties` from
suite-level properties; Surefire rerun dialects land as passed + a
`flaky` label — the allure2 schema has no flaky field) and the host
validates that output adversarially before it ingests.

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
  [Upload results](../how-to/upload-results.md).
