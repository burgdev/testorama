# Run verdict `unstable`: known-fails-only runs

## Why

Runs today are pass/fail. A run whose failures are ALL linked to open,
known defects (the triage plane's result→defect links) is not news — it is
a known state of the world. Every comparable system derives an amber state
from result-level knowledge (TeamCity mutes, Jenkins UNSTABLE, Azure
partiallySucceeded, Allure TestOps defect-linked results + Unresolved
widget; researched 2026-11, sources in design.md). Nobody stores it as a
primary fact — it is DERIVED from defect links. (User decision.)

## What changes

### Verdict model (runs)

- `passed` — zero failing results (failed or broken).
- `unstable` — failing results exist AND every one links to an OPEN defect
  (zero unknown fails).
- `failed` — at least one unknown fail (no defect link, or linked only to
  resolved/closed defects).
- `canceled` / lifecycle states unchanged; broken counts as a fail for this
  rule; skipped never counts.

### Snapshot + live (the timing law)

- **Snapshot at finish**: when a run transitions to `lifecycle=finished`,
  the verdict AND the counters (knownFails, newFails) are computed from the
  defect state AT THAT MOMENT and stored. History never rewrites
  (TeamCity-style).
- **Live badge**: current reads expose `knownFailsResolvedSince: N` (count
  of run fails whose defects have since resolved) so the UI can show
  "known fails since resolved" without mutating the stored verdict.

### Counters + surfacing

- Run rows / list API: `passed · failed · broken · skipped · knownFails ·
  newFails` (newFails = fails with no open-defect link).
- RSQL: `verdict==unstable`, `newFails>0` filterable.
- SSE `testrun.finished` event carries verdict + counters.
- Report status JSON: same fields.

## Impact

- Slice 1 (this change, backend): model + derivation + snapshot-at-finish +
  counters + API/RSQL/SSE + tests + docs. Zones: internal/model (or
  wherever verdict lives today), internal/query, internal/server (runs
  routes + events — NOT routes_remoteimport.go, parallel lane), internal/db
  (columns/migration as needed), schemas if config touches none.
- Slice 2 (UI): amber rows, counters, "N new" emphasis, verdict chips —
  rides the interactive web lane (steered when slice 1 lands).
- Out of scope, recorded: **mute** (explicit suppression decoupled from
  defects — queue only if noise-suppression becomes real).
