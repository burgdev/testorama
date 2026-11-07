# testorama.xcresult — the Xcode result bundle format plugin

First-party `provider:results.format` plugin (openspec:
add-format-plugins-2): unpacks Apple **Xcode result bundles**
(`.xcresult`) and converts them to the native allure-results layout,
speaking the public stdio JSON-RPC wire ([the generated
reference](/reference/plugin-protocol)).

**Storage**: the plugin reads the bundle's relational object store
(`database.sqlite3` — the Xcode 16+ `xcresulttool` storage backend)
directly, implementing the **legacy xcresulttool object-graph
semantics** natively in Go: no macOS, no `xcrun`, no Xcode required —
bundles convert on any Testorama host. (Pre-Xcode-16 bundles, whose
object store is the proprietary plist-archive `Data/` stream, are
refused with a clear error; the payload store IS read for attachments.)

**Oracle**: the mapping is ported from Allure 3's xcresult reader
(allure-framework/allure3, `packages/reader/src/xcresult`), with the
reader's test bundles vendored under `testdata/oracle/` (compacted,
row-identical — see `testdata/oracle/NOTICE.md`) as parity evidence:

- one `TestCaseRun` → one result; `fullName` = the identifier URL;
  `name` = the display summary, else the function name
- statuses: Success/Expected Failure → passed, Failure → failed
  (broken when the worst failure step is a thrown error), Skipped →
  skipped, anything else unknown
- failures and expected failures become zero-duration steps carrying
  message (compact description), trace (symbolicated call stack) and
  attachments; step/test status and the aggregated
  "N failures have occured…" messages follow the oracle's worst-status
  rules exactly
- activities → nested steps (chronological, stable), attachment-container
  activities flatten to attachments, "allure.*" activities apply the
  Allure API (labels, links, parameters, name, flaky/muted/known)
- labels: host (the Mac driving the run), package (project.bundle),
  testClass/testMethod, parentSuite (bundle) / suite / subSuite, tags
- parameters: test arguments (parameter name or label), repetition
  (excluded), test plan (excluded, when several plans ran), device +
  device details (excluded, when several destinations ran)
- tracked issues → `issue` links; skip notices → skipped message/trace
- native attachments extracted from the bundle payload store, typed by
  the UTI → media-type table, default-named "Attachment"/"Attachment N"

**Divergences from the oracle** (Testorama's allure2 scratch schema has
no channel, or determinism is the law — each pinned by a test comment):

- `precondition`/`expectedResult` Allure-API values are dropped (no
  allure2 field; `description` is kept)
- the oracle anchors only durations; Testorama needs a timeline, so
  each result is anchored at its action's start (real bundle data) and
  the duration rides stop − start — the same anchoring law the core
  JUnit parser applies to timestamp-less suites
- result uuids are deterministic (`sha256` over bundle path + test +
  run) — the oracle randomUUIDs; re-imports must dedupe
- `historyId` folds in the non-excluded parameter values (same test,
  other arguments → a different case; retries chain)

## Layout

- `bundle.go` — bundle detection (Info.plist in known locations or a
  `.xcresult` name — the oracle's non-macOS heuristic)
- `db.go` — the read-only sqlite load of the object graph
- `uti.go` — the UTI → media-type table (the oracle's, verbatim)
- `convert.go` — the mapping + the claim-check convert
- `apicall.go` — the "allure.*" activity API parser
- `rpc.go` — the wire surface; `main.go` — the entrypoint
- `xcresult_test.go` — oracle-parity tests over the vendored bundles;
  `conformance_test.go` — the wire gate

Detection: a directory named `*.xcresult` or holding an `Info.plist`
in one of the bundle's well-known locations (and a parseable
`database.sqlite3`); confidence 0.9, priority 120.
