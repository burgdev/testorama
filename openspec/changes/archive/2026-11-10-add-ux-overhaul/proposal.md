# Add UX overhaul (the audit wave)

## Why

The Opus read-only audit (AUDIT.md, evidence base — every finding cited
with file:line, blockers and top-10 re-verified against code or demo)
found 4 blockers, ~20 majors, and a long tail of cross-cutting
inconsistencies across the shipped UI: wrong-project Settings, report
destroys itself on a failed background refresh, dashboard double-save,
broken project-switch on spaces, the undo promise breaking on
navigation, error text that hides outages as empty states, four
breadcrumb implementations, and an icon language inverted against the
allure-parity law.

## What changes

Six lanes over disjoint zones (the audit's own split, section 6):

- **A: Shell/nav/crumbs** — blockers #1 (Settings wrong project) and
  #4 (project switch on spaces/compare) + major #7 (nav highlight,
  one crumb component, project name not id)
- **B: Report states** — blocker #2 (failed refresh keeps data, inline
  retry; no tree-emptying; no tab flicker on live settle) + the same
  pattern in TestRunsView/CasesView
- **C: Dashboards** — blocker #3 (double save) + major #8 (one Edit,
  filter bar placement, empty-board state, Esc exits, beforeunload,
  leave-bar focus)
- **D: Defects/triage** — major #5 (undo survives in-section
  navigation; single actions get undo; bulk honors the t2 confirm) +
  the defects keymap part of #10 (one keymap owner, overlay guards)
- **E: Tokens + icons (cross-cutting)** — major #9 (TorIcon registry →
  allureIcons first; one icon per concept; the 4 undefined CSS vars;
  status-hue-as-intent → --color-intent-*; srcdoc font fix) — parity
  screenshot pairs required per allure-parity skill
- **F: Error copy + a11y overlays** — major #6 (one errorText helper
  carrying guidance; outages never read as empty) + the overlay half
  of #10 (focus-trap composable from RunGlobalsFold, named icon
  buttons, tree roving tabindex, no window.confirm)

## User rulings (recorded verbatim, 2026-11-09)

1. **Last-board restore across sessions**: "Go to default view" - the
   localStorage restore in `DashboardsShell.vue:54` is REMOVED; a
   fresh session lands on the default board view. DESIGN.md's
   "never across sessions" stands.
2. **Report `.tor-type-v1` 11px**: "For some text 11px might be okay,
   e.g. small subtitle with id or so. All relevant text should be
   min 12" - auxiliary metadata (small subtitles, id chips, tertiary
   labels) MAY stay 11px; all content-relevant text rises to the
   12px floor. Lane E classifies the 57 uses into these two buckets.
3. **`grid-template-rows` collapse animations**: "Keep" - approved as
   a sanctioned exception to the no-layout-motion rule.

## Non-goals

No new features; the just-below-top-10 tail (pill chips, spacing
rhythm sweep, naming cleanup, compare header unification, skeleton
variant) is follow-up material, not this wave.

## Owner round 2026-11-09 (post-demo, verbatim): the nav rail + project overview

- 'Mini menu is nto good, the logo needs to be centered, move
  everything to the right.'
- 'increase icons (and text size in normal mode) as well.'
- 'The server info "tooltip" is vertical (2nd image). Do not use
  question mark icon, but (i) info. It also moves (the three icons on
  the bottom), I am not sure what exactly. But measure both
  positions, it is not allowed to move up or down.'
- 'Did you change the Project icon?' (answer: YES - lane E reoriented
  the TorIcon registry to the Allure package's own icons, 39
  concepts; the project icon changed appearance with that migration)
- 'In the project overview I just wanna see the project cards, not
  recent run cards. The project name is the most important, mabe add
  a small tren graph or dots (I prefer graph with pas courve ..) And
  the circle with the latest number'
