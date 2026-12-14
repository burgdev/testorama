# testorama.junit — the JUnit XML format plugin

First-party `provider:results.format` plugin (openspec:
add-plugin-platform): converts JUnit XML reports into the native
allure-results layout, speaking the public stdio JSON-RPC wire
([the generated reference](/reference/plugin-protocol)).

**Migrated from `internal/importfmt`** — the dialect mapping is the
same normative mapping the batch parser implements:

| JUnit | Testorama |
| --- | --- |
| `<failure>` | failed |
| `<error>` | broken |
| `<skipped>` | skipped |
| Surefire `<flakyFailure>` / `<rerunFailure>` | passed + `flaky` label |
| suite `<properties>` | `environment.properties` entries |
| `<system-err>` | the result's trace |

## Identity law (dedupe)

Result uuids are DETERMINISTIC — the file's `sha256("junit:"+source-
relative path)` plus a zero-padded per-file case ordinal (the ordinal
is per FILE, not per suite: nested suites restart their indexes, and a
per-suite index would collide two results of one document); historyIds
— `sha256("history:"+fullName)` — so re-imports of the same tree
dedupe through Testorama's idempotent upserts, exactly like the old
core pipeline's filename-derived keys.

## Layout

- `main.go` / `rpc.go` — the wire surface (through `plugins/wire`, the
  stdlib-only JSON-RPC loop first-party Go plugins share)
- `convert.go` — the detection probe (testsuites/testsuite root,
  bounded) and the claim-check convert (scratch-dir allure-results +
  checksums + progress/cancel)
- `junit_test.go` — the migrated format semantics
- `conformance_test.go` — the conformance gate
  ([plugins/conformance](../conformance))

Detection: `*.xml` with a `testsuites`/`testsuite` root
(Ant/JUnit4/5, Surefire/Failsafe, pytest, Jest, Cypress dialects),
confidence 0.9, priority 100.
