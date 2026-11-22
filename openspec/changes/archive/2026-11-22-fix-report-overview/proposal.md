# The report overview batch: donut parity, the status badge, the fades, the skeleton, the caching

## Why (the owner, 2026-11-22, verbatim + the screenshot analyses)

"allure donat and status numbers, the color (and style) is different
to ours... Make look donat similiar (with small separation, radius).
The status numbers I also like (where I see the names). Use something
similiar in the overview, but still use the icons as well (also add a
total icon which we can use everywhere). Check with UX designer."
"Do we not have one unified status number bage component and very
similair with name (e.g. Failed). But both should show the icon, the
name should only show the icon if not enaugh space (or with prop
(show/auto/hide). Especialy useful for mobiel views."
"Failures is cut of. Defects has a transistion to transparent.
Transisiton is only needed when I can scroll it (only on mobile or
with touch). Maybe we can move the order menu down to the hierarchy
selection, and just with a order icon."
"When I open a test run I see a list loading placeholder above The
hiearchy seelctor, thies does not make sense"
"Are test resutls properly cached? When I reaload a test detail view
it always takes quite long, should be almost instand the second time"

(The chart-status color fix LANDED — the demo predates it; the
rebuild covers it.)

## What Changes

1. THE DONUT PARITY (StatusDonut): Allure's proportions (ring ~1/3
   radius, the big pass % center) + the owner's small segment
   separation; usable in dashboards later (the refactor is later).
2. THE UNIFIED STATUS BADGE (designer-checked): ONE component —
   icon+count, optional name (e.g. "Failed"), prop show/auto/hide
   (auto = name hides when space is tight); the overview's number
   row Allure-styled (name above, swatch+bold count) WITH icons; a
   TOTAL icon for everywhere.
3. THE FADE LAW: edge-fade masks only when the strip can actually
   scroll (touch/coarse or real overflow) — never decorative on
   desktop static rows; the Failures cut-off fixed.
4. THE ORDER MENU moves to the hierarchy row, icon-only.
5. THE MISPLACED SKELETON: the list placeholder renders in the list
   body (it overlapped the Defect filter button).
6. THE RESULT CACHE: finished-run report data cached client-side
   (SWR-style; results immutable once the run ends) — second load
   near-instant; investigate the API cache headers for the same win.

## The oracle

Pairs vs Allure's summary widget (the same run); the badge at
320/390/1024 (auto hiding the name); the reload-timing numbers
(before/after, second-load target < 300ms).
