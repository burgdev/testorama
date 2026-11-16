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

## Capabilities

### triage-defects

- The defects registry filters structurally (search AND filter), the
  run page shows its run's defects, and no popup clips behind the rail.
