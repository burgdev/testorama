# Fix: one shell (the UX audit's lane C)

## Why

The full-product UX audit (`redo-docs/evidence/ux-architecture-audit.md`,
lane order item 3) found the app speaking TWO layout grammars: on
Projects, Dashboards, Test runs, Test cases, Settings and Storage the
breadcrumb sits in the 48px top bar, while on Run, Report, Compare and
Defects the top bar is an empty band and the breadcrumb moves down into
the left pane at 12-13px. The run page carries two `<h1>`s with the same
text, Compare carries none, the run-detail tab strip clips with no
overflow affordance, global pages show a disabled-looking "Select
project" placeholder (contrast 1.51), Milestones is reachable only from
Settings, and an unknown run renders a bare one-line error with no
heading, no breadcrumb and no way back (contrast 4.09 at 14px).

## What changes (per finding)

### M4 - one shell, one h1 per page

- The breadcrumb ALWAYS lives in the top bar: `App.vue` stops hiding
  its trail on the report / compare / defects routes (the
  `CRUMB_OWNERS` set is retired; `meta.hideCrumbs` stays as the general
  hook for genuinely owning surfaces).
- The report's trail tail (the run switcher) moves INTO the top bar
  segment grammar - Projects / [project select] / Test runs /
  [RunSwitcher] - beside the project and dashboard selects that already
  live there. A tiny `runContext` store (pinia) feeds the current run's
  loaded title to the shell (id-keyed: a stale detail never renders
  under another run's route).
- The compare trail becomes Projects / [project] / Test runs / [run
  name, linked to its report] / Compare.
- The in-pane crumbbars (report, defects registry lane) unmount when
  the app shell is present; the BARE mounts (?nav=0 - no shell) keep
  them, since there the pane trail is the only navigation context.
- Exactly one h1 per page: the split views' LEFT pane keeps the h1 (the
  report's run title, the registry's "Defects"); the RIGHT pane titles
  demote to h2 (the run overview title, the selected test's heading).
  ComposedResultDetail gains a `headingTag` prop (default `h2` - every
  live mount is a split pane) and the one bare page that hosts it as
  its primary heading (ReportExternalView) passes `h1`.
- Compare gains the h1 it never had ("Compare", the split-pane title
  grammar - 16px/600, leading the selector row).

### M5 - run-detail tab strip overflow affordance

The left-pane summary tabs (Summary / Infos / Failures / Defects /
Attachments) scroll horizontally with the scrollbar hidden - "A…"
clips with no sign more exists. Fix: the C3 edge-fade pattern already
in the defect detail's tab strip (scroll listener + ResizeObserver
keying a `data-scroll` attr, gradient mask fades on the overflowing
side(s), smooth scroll only when motion is safe). The logic is
extracted into ONE composable (`useScrollFades`) shared by the defect
detail strip and the report's pane tabs.

### M10 - honest global chrome + Milestones in the nav

- The project select renders ONLY where a project is in scope: on
  global pages (projects overview, Settings, Storage, the space page,
  the catch-all) the fake "Select project" placeholder is GONE - the
  trail reads Projects / <section leaf>. This also removes the audit's
  1.51-contrast placeholder finding at its root.
- Milestones joins the rail's project group (Dashboards / Test runs /
  Test cases / Defects / Milestones) with a Lucide `milestone` glyph
  (allureIcons has no milestone concept; the registry documents the
  decision). `PROJECT_SECTIONS` already carries it.

### C2 - one shared not-found / error state for resources

New `ResourceState` component - the EmptyState grammar (watermark,
title, hint, teal verb action) with an `<h1>` title, used by every
resource surface instead of per-surface variants:

- 404 (`errorStatus(err) === 404`, a new `errorText.ts` helper): h1
  "Resource not found" (kind words: "Test run not found", "Test case
  not found", "Defect not found", "Project not found"), an honest
  hint, and a "Back to ..." link. No Retry - retrying a 404 is
  pointless (the audit's law).
- other errors: h1 "Resource did not load", the message + guidance
  copy, Retry AND the back link.

Adopted at: the report's boot error (the audit's `badrun` evidence),
the compare page's load error, the case detail error, the defect
detail error, and the router-level 404 (which also gains its h1).
List-level failures that are NOT missing resources keep their
ErrorState + retry (a failed runs list is an outage, not a missing
run).

## Impact

Files: `web/src/App.vue` (the trail + the global-page select), the new
`web/src/stores/runContext.ts`, `web/src/lib/nav.ts` +
`web/src/components/TorIcon.vue` (Milestones), the new
`web/src/composables/useScrollFades.ts` (shared with DefectView's
strip), the new `web/src/components/ResourceState.vue`, the report
view (+ RunOverviewView, ComposedResultDetail headingTag,
ReportExternalView), the compare view, the defects shell
(RegistryLane crumbbar, DefectView detail error), CaseDetailView,
NotFoundView, `web/src/lib/errorText.ts` (status helper), and specs
(`web/tests`). No `internal/` or `cmd/` files; `brand.css` /
`detail-chrome.css` untouched (no token work needed).

Non-goals (other lanes): the mobile top-bar collapse and stacked
tables (C3/M9 - lane D), the rail's Project/Instance group labels
(M10's third bullet - the minors sweep), chart axes (M7 - lane E).

## Acceptance

Re-run the audit sweep (`evidence/sweep/audit.mjs` shape) against a
SCRATCH server (journey port 8891, never the 8670 demo): h1count = 1
on every app route (0 nowhere), no "Select project" placeholder on
global routes, and screenshot pairs at 1440 AND 375 in BOTH themes for
every touched surface. Gates: `pnpm vue-tsc -b && pnpm vitest run`
green, `just check fast` clean.
