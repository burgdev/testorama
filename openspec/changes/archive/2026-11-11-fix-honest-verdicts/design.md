# Design notes - fix-honest-verdicts (lane A, continuation)

## The verdict rule (audit C1)

`model.PresentedVerdict` gains a 4th input (`counters.total`) and a new
derived value: `no-results`. The branch order is load-bearing:

```
coarse failed/broken  → failed / unstable (unchanged, FIRST)
coarse *, total == 0  → no-results          (new)
coarse passed/unknown/skipped → passed      (legacy rows that carry results)
empty coarse          → ""                  (live run, nothing derived)
```

- **Why after the failed/broken branches:** the gate-downgrade and the
  drift guard store coarse `failed` with ZERO counters (a policy rewrote
  the verdict; counters stay truthful). Those rows must keep presenting
  `failed` — an empty run downgraded by a violated min-results policy is
  exactly the red the operator asked for (gates.go now downgrades
  `no-results` runs too, same transaction as before).
- **Legacy rows:** coarse `unknown`/`skipped` with results still present
  `passed` (zero failing results); the same rows EMPTY now present
  `no-results`. History is never rewritten — this is a read-side
  derivation over the stored snapshot in every surface.

## Severity order (the RSQL `order=verdict` rank)

passed (0) < no-results (1) < unstable (2) < failed (3). A run that
uploaded nothing carries no failure signal, but it is not a healthy
pass either — it sits between.

## The word and the hue (the "never a status hue" law)

The wire value is `no-results`; every DISPLAY surface renders the
spaced word **no results**. The state is NEUTRAL on every surface:
muted text, hollow dot / no tinted fill (web), the plain dim chip
(TUI). An empty run is an observation, not a status.

- Web: `StatusLabel`/`StatusChip` word maps + `.tor-status-*` neutral
  rules in base.css; the run-header pill (RunOverviewView) and the
  project-card ring (DashboardView: no arc, `—` number, honest
  aria-label and meta line — "no results", never "0% pass"/"no runs")
  follow. `RunVerdict` types the derived vocabulary in api/types.ts.
- TUI: `VerdictChip`/`VerdictColor` neutral cases + `verdictWord`.

## M6 verdict: the new/known derivation is NOT per-run-isolated

`TestVerdictRepeatFailBecomesKnown` (internal/server) pins it: the
finish snapshot recomputes known/new from the defect state of ITS
moment, so a defect confirmed after run 1 flips run 2's same-case
failure to `known` (unstable); run 1 stays frozen (snapshot law). The
demo's repeating `new 2` is therefore honest per-run knowledge — no
confirmed defect matched those cases at their finish moments. The UI
half of M6 is the column rename: the runs-list exceptions column
(live badge, hidden/finish flags, new-fails/flaky/slow tags) is now
named **Triage**, not Lifecycle.

## The RUN- short id in the TUI (audit T2)

`shortRunID` (internal/tui/wire.go) is the Go twin of the web's
`runIdentity.ts` law: `RUN-` + the last 7 chars of the ULID body.
Column budget: shown at table width ≥ 60 (12 cols), after the verdict
column; the verdict column widens 10 → 11 so "no results" never
truncates.
