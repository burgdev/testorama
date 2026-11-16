# The defect surfaces: filter beside search, the run tab, the clipped menu

## Why (the owner, 2026-11-16, verbatim)

"The defect page does not show the global filter field. We need both,
search and filter, e.g. only defects from one test run. Also when I open
a test run I want a defect tab where I see only defects related to this
run .. When I click [Category v], the menu is cliped by the left menu .."

Today the defects registry carries only the text search (TorFilter
mode="text"); the structured filter never reached it. The run page has
no defects tab. The Category quick-filter's popup renders behind the
left rail (the stacking-context class the Block-2 judgment routed).

## What Changes

1. The registry gains the structured TorFilter beside the search — the
   defects context (status, category, test case, and the TESTRUN
   dimension: only defects from one test run), the unified one-height
   law, quick chips for the common shapes (the open/suggested pills
   become the context's chips or stay beside — the design pass decides).
2. The run page gains a Defects tab scoped to that run (the run's
   defects only), riding the same filter machinery.
3. The Category popup (and any quick-filter popup on this surface)
   renders ABOVE the rail — the containment/z fix (a stacking token or
   the popup strategy), verified at both tiers.

## Design decisions (the lane's pass, 2026-11-16)

- THE TWO BARS stack (search, then filter) in the filter cluster:
   the pane's width law (240-560px) leaves no room for two half-width
   bars to carry filter chips; the pills stay as the status quick
   shape (the owner's chips, whole-set counts), the builder carries
   the full dimensions.
- THE FILTER SPEAKS THE DEFECT GRAMMAR: `?filter=` rides the defect
   feeds server-side (the badges keep their whole-set counts); under
   an active filter, suggestions and mutes leave the list (a
   suggestion or a mute is not a defect and cannot match the
   grammar; the empty state names the filter).
- THE API: `GET /defects?filter=` with a closed four-field registry
   (status, category, testcase, testrun — testcase matches the case
   id OR stable key over links ∪ occurrences; testrun matches
   occurrences.testrun_id). Unknown fields 400. The B3 rules ride
   the shared compiler (the conformance matrix gained the defect
   surface).
- THE RUN TAB: the B1A per-case fan-out is retired for ONE
   server-side fetch (`filter=testrun==<id>&state=all`); the footer
   became "This run in Defects →" carrying the prefilled filter
   (the registry stays reachable, now scoped).
- THE POPUP: the Category quick filter teleports to body, fixed and
   viewport-clamped under its trigger (the MilestonesTable row-menu
   law) — body level clears the lane's overflow clip AND the rail's
   stacking at every tier. The other lane popups open inward (Sort,
   the ⋯ menu right-aligned; Group-by pane-wide) and never reach the
   pane edge — verified by capture at both tiers.

## Capabilities

### triage-defects

- The defects registry filters structurally (search AND filter), the
  run page shows its run's defects, and no popup clips behind the rail.
