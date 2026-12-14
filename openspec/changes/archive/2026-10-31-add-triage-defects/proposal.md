# Triage and defects: fingerprint matching, queue APIs, mutes with auto-lift, prefill links

## Why

The M1 daily driver had no dedicated home (change-set review gap #1): core triage queue,
defect model + fingerprint matching, flaky mute/quarantine, and the prefill-link tier —
core product, deliberately NOT plugin-gated (architecture §12, Opus spec review).

## What Changes

Defect/triage/mutes workflows: fingerprint matching on ingest (attach-or-suggest), triage
queue APIs, defect state machine incl. verified semantics, mute/quarantine with reason +
expiry (defect-driven + manual), prefill-link templates with markers, N:M + scoped links.

## Capabilities

### New Capabilities
- `triage-defects`: triage queue, defect lifecycle, mutes, prefill links
