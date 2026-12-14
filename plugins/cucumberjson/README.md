# testorama.cucumberjson — the Cucumber JSON format plugin

First-party `provider:results.format` plugin (openspec:
add-format-plugins-2): converts Cucumber's native JSON report (the
array-of-features shape emitted by the Cucumber family — Ruby/reference,
Cucumber-JVM, Cucumber-JS, SpecFlow, behave) into the native
allure-results layout, speaking the public stdio JSON-RPC wire ([the
generated reference](/reference/plugin-protocol)).

**Oracle**: the mapping is ported from Allure 3's cucumberjson reader
(allure-framework/allure3, `packages/reader/src/cucumberjson`), with the
reader-test fixtures vendored under `testdata/oracle/` as parity
evidence (Apache-2.0, see `testdata/oracle/NOTICE.md`):

- one element (`type != background`) → one result; backgrounds are
  ignored (the oracle's TODO, pinned by its tests)
- `fullName` = `<uri || feature name || feature id>#<scenario name ||
  scenario id>` (empty strings count as missing; both scenario parts
  missing → a deterministic digest — the oracle randomizes here, we do
  not: re-imports must dedupe)
- labels: `feature` (feature name) + feature tags then scenario tags as
  `tag` labels
- steps: `keyword name` (trimmed; placeholders when either half is
  missing), status map `passed→passed, failed→failed, skipped/pending→
  skipped, undefined/ambiguous→broken, anything else→unknown`
- step messages are the oracle's fixed sentences ("The step didn't
  match any definition", …); `error_message` rides as the trace
- the TEST status comes from the worst step (failed < broken < unknown
  < skipped < passed, first wins on ties); no steps → `unknown` +
  "Step results are missing"
- duration = sum of step durations (ns → ms, rounded after summing);
  the format carries NO wall clock, so results carry no start/stop and
  durations are not synthesized (matches the Allure 2 cucumber family)
- attachments per step, in the oracle's order: doc string
  (`value ?? content`) → "Description" (content type or
  `text/markdown`); data table (`rows`) → "Data" (`text/csv`,
  RFC 4180 quoting, CRLF rows); Cucumber-JS `arguments`
  (`content`/`rows` flavors); `embeddings` → base64-decoded payloads,
  named by `name` or "Embedding" ("Embedding N" when several), typed
  by `mime_type` or `application/octet-stream` (empty/invalid data
  still attaches an empty file — the oracle's tolerance law)

**Extension over the oracle (this change's spec)**: `before`/`after`
hook steps ride the case — `before` hooks become leading steps,
`after` hooks trailing steps, embeddings and all; they join the status
priority and the duration sum exactly like scenario steps. The oracle
reader ignores hooks; the fixtures have none, so no oracle pin is
broken.

Deterministic uuids (`sha256` over the source-relative path + feature
+ element index) make re-imports dedupe.

## Layout

- `convert.go` — the claim-check convert (allure-results + checksums
  + progress/cancel)
- `rpc.go` — the wire surface; `main.go` — the entrypoint
- `cucumberjson_test.go` — oracle-parity tests over the vendored
  fixtures + hook coverage; `conformance_test.go` — the wire gate

Detection: a `.json` file (or a directory holding one) that parses as
a JSON array with at least one feature-shaped element
(`keyword == "feature"`, case-insensitive, + an `elements` array);
confidence 0.95, priority 105.
