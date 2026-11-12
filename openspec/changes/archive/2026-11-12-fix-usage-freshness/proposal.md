# Proposal: fix-usage-freshness (throttled recompute on run finish)

## Why (owner, verbatim)

> "Should we not update after every new run, probably denounced for 1
> minute or so?"

The hourly analytics-job cadence means a freshly uploaded run's bytes
are invisible to the storage view for up to an hour. The manual refresh
verb exists but requires knowing to press it.

**Owner correction (design change, verbatim):**

> "Should not reset, just dont run multiple. But with reset it would
> never update if i have many test runs coming"

A reset-on-every-finish debounce would starve the recompute forever
under sustained CI traffic. The law is a THROTTLE, not a
reset-debounce.

## What changes

- A throttled usage-recompute listener on the `testrun.finished` event
  (the event_outbox tail — the same source the SSE tailer reads; every
  finish path writes the row, so the listener couples to none of them):

  1. the FIRST finish observed in a quiet period schedules a recompute
     at window-start + window;
  2. subsequent finishes during the window do NOTHING (no timer reset —
     the already-scheduled recompute covers them);
  3. a finish landing around a running recompute arms exactly ONE
     follow-up at the next window boundary (grid-anchored to
     last-fire + window);
  4. never multiple recomputes per window, never concurrent (the state
     machine advances only inside one synchronous Tick, behind the job
     registry's DB lease).

  Net effect: at most one recompute per window, never starved, always
  covering the latest state.

- The recompute is the existing `RecomputeUsageRollup` (178ms measured)
  — no new computation, just a new trigger. Registration follows the
  state-snapshot job pattern: a registry job at a 15s poll cadence
  whose Run is one listener Tick; quiet passes write no audit row.
- The window is configurable (`TESTORAMA_USAGE_REFRESH_DEBOUNCE`, Go
  duration, default 60s; `0` = disabled — the hourly analytics job
  stays as the idle-period floor). The env name keeps the original
  "debounce" wording; the semantics are the throttle above.
- The as-of stamp on the view reflects near-live state after uploads;
  the "as of HH:MM" copy stays honest.

## Regression criteria

- A burst of N finishes = exactly ONE recompute after the window
  (not 0, not N).
- Sustained finishes = recomputes fire at every window boundary,
  exactly one window apart (the grid never drifts — no starvation).
- A finish right after a fire = exactly one follow-up at the next
  boundary, never a second recompute inside the same window.
- A failed recompute retries on the next grid slot.
- `0` disables the listener; the hourly job is unaffected.

## Impact

internal/ops (the listener + throttle + registration in the default
job set), no API change (the as-of field is already there), no change
to internal/live or internal/ingest (the outbox is read, never
re-wired).
