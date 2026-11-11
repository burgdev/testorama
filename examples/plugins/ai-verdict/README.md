# ai-verdict — the AI-verdict ingest contract (format doc)

This plugin IS the format documentation for the **AI-verdict ingest
contract**: how an
EXTERNAL AI runner contributes a free-text **verdict** and a suggested
**next action** per test result. It is a plugin example, **never a
runner** — Testorama never runs tests (the scope law); it stores what
runner-side tooling produces.

## The contract

A result MAY carry one optional field:

```json
{
  "uuid": "…",
  "status": "failed",
  "aiVerdict": { "verdict": "flaky infra — the DB pool exhausted", "nextAction": "rerun once; if it persists, ticket INFRA-42" }
}
```

Rules:

- **Shape**: a JSON object with a non-empty `"verdict"` (free text) and
  an optional `"nextAction"` (free text). Anything else is recorded and
  skipped by ingest — never fatal for the batch.
- **Bound**: the payload is capped at 4 KiB (`model.AIVerdictMaxLen`).
  A verdict is a sentence or two, not an essay.
- **Storage**: one column, `test_results.ai_verdict`, stored verbatim at
  ingest and surfaced read-only. Nothing scores, interprets, or acts on
  it inside Testorama.
- **Sources**: any supplier may set it —
  - a runner-side script writing the field into the result JSON
    (allure-results uploads pass it through untouched);
  - a **transform plugin** like this one (see below);
  - remote imports (`allure2-report`/`allure3-report` records carry the
    field through — fidelity rule: missing fields stay missing).
- **Absence is the default**: no field, no column content; the contract
  is opt-in per result.

## What this plugin does

Many CI wrappers cannot fork the test adapter to emit the field, but
they CAN append a **parameter** to each result. This plugin promotes
that marker into the contract field:

1. reads the batch in `transform.apply`;
2. for each result carrying a parameter named `aiVerdict`, validates the
   payload (shape + bound) and copies it into the result's `aiVerdict`
   field;
3. removes the marker parameter (parameters are user data — the promoted
   copy must not double-count in parameter facets);
4. skips malformed markers with a stderr note — fail-open, never fatal.

## Try it

```sh
cd examples/plugins/ai-verdict
go build -o ai-verdict .

./ai-verdict <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"host":{"name":"testorama","version":"dev"},"api":"1.0.0","capabilities":["hook:results.transform"]}}
{"jsonrpc":"2.0","id":2,"method":"transform.apply","params":{"results":[{"uuid":"r1","status":"failed","parameters":[{"name":"aiVerdict","value":"{\"verdict\":\"flaky infra\",\"nextAction\":\"rerun once\"}"}]}]}}
{"jsonrpc":"2.0","method":"shutdown","params":{}}
EOF
```

The second reply shows the batch with `aiVerdict` set and the marker
parameter gone.

## Install

Copy this directory — with the built binary next to `plugin.yaml` — into
your configured plugins dir:

```yaml
enabled: true
dir: /var/lib/testorama/plugins
```

The host discovers it, handshakes, and applies it to every ingest batch
(fail-open: a broken plugin never blocks a test run).

The full plugin protocol reference:
The walkthrough for plugin authoring is
[docs/developers/write-a-plugin.md](../../../docs/developers/write-a-plugin.md);
the full protocol reference is
[docs/reference/plugins.md](../../../docs/reference/plugins.md).
