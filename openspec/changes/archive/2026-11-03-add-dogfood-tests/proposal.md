# Dogfood tests — Testorama tests itself

## Why

Testorama ingests Allure results, but its own test evidence is synthetic:
handcrafted fixtures and generated demo data. We never run the product on
the output of the adapters the real world uses. Every format-drift bug
(allure-go changes a field, Playwright timestamps shift) would be
invisible until a user hits it.

Dogfooding closes the loop: our Go suites emit real allure results via
allure-go, our web E2E emits Playwright/allure results, CI uploads both
through `testo upload` to an ephemeral self-hosted instance, and the
pipeline verifies ingest + query + viewer rendering against them. We use
what we build, and the fixtures stop being the only format oracle.

## What Changes

- **allure-go adapter in the Go suites** — a lightweight test wrapper
  (TestMain / testify hook) that writes `allure-results/` from the
  existing suites: package, suite name mapping, steps from subtests,
  attachments from test artifacts. Opt-in via env (`TESTORAMA_DOGFOOD=1`)
  so local runs stay unchanged.
- **Playwright web E2E** — `web/tests/` gains Playwright specs (smoke:
  login-less navigation, runs table, filter builder, report viewer) wired
  to allure result emission (`allure-playwright`); screenshots and traces
  become allure attachments.
- **Dogfood CI lane** — a dedicated workflow: run suites with
  `TESTORAMA_DOGFOOD=1` → `testo serve` (ephemeral, loopback, auth=none)
  → `testo upload` both result sets (exercises batch, watch and tus paths)
  → assert via REST: run counts, case history links, metrics from
  attachment carriers, viewer data files render (fetch the synthesized
  datasets and assert shapes).
- **Real-format drift guard** — the dogfood lane doubles as an early
  warning: if allure-go or allure-playwright output drifts from our
  parser's expectations, this lane fails before users notice.

## Capabilities

| Capability | Effect |
|---|---|
| Self-hosted evidence | Testorama's own test history lives in Testorama |
| Real-adapter oracle | Parser validated against real adapter output, not fixtures |
| E2E web coverage | Playwright smoke specs on the shipped SPA |
| CI lane | Upload + verify pipeline exercised on every push |

Blocked-by: `go.mod` free (after in-flight lanes), `web/` free (after
metric slice 2) — slices can land independently.
