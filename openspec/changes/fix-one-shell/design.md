# Design - fix-one-shell

## Context

The audit's M4/M5/M10/C2 findings all say the same thing: one shell
grammar, one heading law, one missing-resource grammar. This lane
touches the app shell (App.vue), the three split views (report,
compare, defects), and the resource-error surfaces. It must not
regress the mobile pass (lane D owns the collapse work; this lane only
needs no NEW breakage at 375px) or the parity scale (`.tor-type-v1`
roots keep their pinned sizes).

## Decisions

### D1 - the run switcher moves to the top bar (not a dead leaf)

The report's trail ends in the RunSwitcher (a control, not a link).
Moving it into the top bar keeps the affordance AND completes the
trail; the top bar is already a switcher surface (project select,
dashboard select). Alternatives rejected: a plain run-name leaf in the
top bar with the switcher demoted into the report's headrow (the
headrow is crowded, and a switcher trigger showing the run title would
duplicate the pane's h1 one line below).

The shell needs the run's TITLE for the switcher trigger and the
compare run segment. A tiny pinia store (`runContext`) holds
id-keyed loaded run details; the report and compare views write theirs
on fetch, the shell reads `runFor(routeId)`. Keyed by id so a stale
detail can never render under a different run's URL (the badrun case:
the fetch fails, nothing is written, the trigger honestly shows the
raw id until the user picks a run).

### D2 - bare mounts keep their in-pane trail

`?nav=0` (report, defect detail) strips the shell; there the pane
crumbbar stays - it is the only navigation context the surface has.
The condition lives with each surface (`shellPresent` in the report,
`standalone` threaded into RegistryLane), not in route meta.

### D3 - the h1 law

- Split views: LEFT pane title is the page h1 (report run title,
  registry "Defects"); right-pane titles demote to h2. This matches
  the existing defect-header law (R10: the subject title is an h2).
- Compare: new h1 "Compare" in the split-title grammar (16px/600)
  leading the selector row - the page names itself, the two selectors
  name the subjects.
- Resource-miss pages: the ResourceState component's title is the h1
  (it replaces the whole page content, so it is the page's only h1).
- The router 404 adopts ResourceState and gains its h1 the same way.

### D4 - ResourceState, one grammar two modes

Props: `{ kind, error, backLabel, backTo }` + `retry` emit. Mode is
derived from the captured error: `errorStatus(err) === 404` renders
the not-found branch (h1 "Kind not found", hint, back link, NO
retry); anything else renders the error branch (h1 "Kind did not
load", message + guidance, Retry + back link). Kind words follow the
vocabulary law: "Test run", "Test case", "Defect", "Project".

`errorStatus` lands in `errorText.ts` (the ONE error-copy helper)
next to `errorText()`, duck-typing `{ status }` like the existing
helpers duck-type `{ message, guidance }`.

### D5 - the tab-overflow pattern is a composable

`useScrollFades(el)` returns `'none' | 'start' | 'middle' | 'end'`
keyed to the strip's scroll position (scroll listener + ResizeObserver
on the strip and its children - the defect detail's existing logic,
byte-for-byte semantics). The report's pane tabs adopt it with the
same mask-image grammar already shipped in DefectView. DefectView
re-points to the composable (one implementation, two strips).

### D6 - the project select exists only in project scope

`route.params.project` gates the select segment. Global routes keep
the root link + their section leaf ("Settings", "Storage"); the
projects overview shows just the "Projects" root. The nav rail (and
the overview's project cards) remain the way into a project from a
global page.

### D7 - Milestones icon

Lucide `Milestone` (the concept-exact glyph); allureIcons has no
milestone/signpost concept (checked: only `lineHelpersFlag`, which is
the flag/marker concept). Registry comment documents the split per
the iconography law.

## Risks / notes

- The top bar grows one segment on report/compare routes; at 375px it
  wraps (flex-wrap already on) - acceptable until lane D's collapse.
- `switchProject` on the report route keeps landing on the new
  project's FIRST_SECTION (existing behavior; the stale run id is not
  the new project's).
- Tests that pinned the OLD two-grammar behavior (the compare-page
  crumb, the registry lane crumb, the report crumb bar) are updated in
  the same change; the sweep re-run is the acceptance evidence.
