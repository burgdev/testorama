## Why

Allure report integration without writing a viewer (docs/specs/06): link-only and artifact
modes with server-side history synthesis, immutable serving, and renderer hooks (sidecar +
CI-step locus). Dynamic vendored-shell mode is deliberately deferred (spec 06 guardrails
make it a later, opt-in addition).

## What Changes

report.mode per project (link|artifact), history.json/JSONL synthesis from aggregates
(branch/baseline/merged policies), `testorama publish` upload path for rendered reports,
/r/{launchId} immutable serving with deep links + uid mapping cache, render hooks
(allure3 renderer plugin list + postprocess) with CI-side fetch semantics, hooks_skipped
flagging.

## Capabilities

### New Capabilities
- `reports`: report modes, history synthesis, serving, renderer hooks
