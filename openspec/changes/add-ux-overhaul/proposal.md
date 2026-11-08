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

## Decisions needed from the user (BLOCKED until ruled)

1. **Last-board restore across sessions**: code restores (localStorage,
   `DashboardsShell.vue:54`), DESIGN.md says "never across sessions".
   Which is right?
2. **Report `.tor-type-v1` 11px**: raise to the 12px floor or document
   a parity exception (57 uses in report roots)?
3. **`grid-template-rows` collapse animations**: approve as an
   exception or replace with non-layout motion?

## Non-goals

No new features; the just-below-top-10 tail (pill chips, spacing
rhythm sweep, naming cleanup, compare header unification, skeleton
variant) is follow-up material, not this wave.
