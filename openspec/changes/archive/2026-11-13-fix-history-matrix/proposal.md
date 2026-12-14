# Proposal: fix-history-matrix (the history inflation, the matrix duplication, the clipped columns menu)

## Why (owner rulings, verbatim — 2026-11-13)

> "This test shows many histry entries (see image), but I have only
> two runs, so I should see at max 2 entries (the current run and the
> one before)."

> "There are two versions, but under matrix I see the 'base' (the
> current, On) and then the other (Off) and then the On version again
> (2nd time), dont show the same in the matrix again, jsut clearly
> highliehgt the current/base version."

> "Another issue, the columne menu is hidden (2nd image)."

## The three fixes

### 1. The history inflation (per-run collapse)

The History tab lists EVERY attempt (retries included): the owner's
case shows 12 rows (8 retries from the current run + 3 from the prior
run + the this-testrun marker) where 2 runs mean at most 2 entries.
The tab badge already counts the deduped per-run set (it says 1).

The list MUST collapse to one entry per run: the LATEST attempt per
run, its retry count available as a marker. The per-attempt detail
stays reachable via the Retries tab. The this-testrun marker keeps
identifying the current run's entry.

> Owner refinement (2026-11-13, verbatim): "it should be possible to
> collapse out the retries, they might be sometimes from interest" —
> the collapse is the DEFAULT (one entry per run, the latest attempt),
> and the retries stay expandable IN PLACE: the attempt-count marker
toggles that run's earlier attempts open/closed inline.

### 2. The matrix duplication (per-variant collapse + base highlight)

The matrix renders On, Off, On (3 rows) for a 2-value parameter
space — the base version duplicated by its retries (the badge
correctly says 2). The matrix MUST show one row per parameter
combination (the latest attempt), NEVER a duplicate; the base/current
version's row is CLEARLY highlighted (the owner: "just clearly
highlight the current/base version").

### 3. The columns menu clipped

The matrix's columns picker opens at the left viewport edge, sliding
under the nav sidebar (its left half hidden). It MUST anchor to its
trigger button and clamp within the content area — never under the
sidebar, never off-screen.

## Verification

All three verified visually on the demo (the owner's exact URLs) with
the vision reviewer before archive.
