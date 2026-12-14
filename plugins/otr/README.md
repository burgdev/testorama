# testorama.otr — the Open Test Reporting format plugin

First-party `provider:results.format` plugin (openspec:
add-plugin-platform): converts [Open Test Reporting](https://github.com/ota4j-team/open-test-reporting)
XML into the native allure-results layout, speaking the public stdio
JSON-RPC wire ([the generated reference](/reference/plugin-protocol)).

**Both flavors, schema 0.2.0**: event-based (`<e:events>`) and
hierarchical (`<h:execution>`). Recognition is NAMESPACE-based — any
prefix, any producer; older schema versions are not supported.

**Oracle**: the mapping is ported from Allure 3's
open-test-reporting reader (allure-framework/allure3 PR #1117):

- statuses: SUCCESSFUL→passed, FAILED→failed, ERRORED→broken,
  SKIPPED|ABORTED→skipped
- suite labels from the hierarchy (parentSuite / suite / subSuite)
- tags, infrastructure labels (core + java), Java source identities
  (class/method/classpath/package/directory/file + file positions)
- `fullName` is the JSON-array form (source identity + node path)
- attachments: `data` → JSON, `output` → text, `file` → resolved
  relative to the report and CONFINED to its directory (missing or
  escaping files warn and skip — never abort)
- CONTAINER nodes with failed/broken status become run warnings;
  TEST / CONTAINER_AND_TEST / untyped-leaf nodes become results
- event-based parent cycles break at the closing edge

Deterministic uuids (`sha256` over the source-relative path + node
path) make re-imports dedupe.

## Layout

- `xml.go` — namespace-aware element tree (0.2.0 namespace constants)
- `model.go` — the report-tree reconstruction (both flavors) + timing
  (ISO-8601 datetimes and durations, calendar-anchored)
- `metadata.go` — node types, sources, tags, infrastructure, details
- `convert.go` — the claim-check convert (allure-results + checksums
  + progress/cancel)
- `rpc.go` — the wire surface; `main.go` — the entrypoint
- `otr_test.go` — format semantics; `conformance_test.go` — the gate

Detection: an XML root in an OTR 0.2.0 namespace, confidence 0.95,
priority 110.
