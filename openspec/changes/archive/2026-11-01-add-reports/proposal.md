# Reports: vendored Allure 3 Awesome embedded, data synthesized with cross-branch history

## Why

Report viewing without building anything (docs/specs/06, reoriented 2026-10-31): embed the
vendored Allure 3 Awesome UI in our web app and synthesize the data files it fetches from
storage/DB — including cross-branch history. No `allure generate` in CI, no renderer sidecar.

## What Changes

Vendor the pinned Awesome build (per-release re-vendor with golden fetch-contract test),
serve it at /report-viewer/{launchId}/, synthesize widgets/tree/test-case/attachment data per
launch (history policies: branch/baseline/merged), mount it in the web UI (launch Report tab,
iframe), link-only mode for external/v2 reports, per-launch ETag caching + live
re-synthesis, "report unavailable" fallback, branding via Awesome options at synthesis time.

## Capabilities

### New Capabilities
- `reports`: embedded viewer, data synthesis, history policies, link mode
