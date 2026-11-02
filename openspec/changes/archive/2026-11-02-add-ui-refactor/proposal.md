# UI refactor — navigation, report dialog, detail parity, tree grouping

## Why

Three surfaces show the same test and disagree: the custom result pane,
the embedded Allure viewer, and the runs list. Navigation carries a
Reports entry that duplicates a button, the report navigates away from
the runs context instead of opening in place, one global scrollbar
fights the per-pane model, and large test sets have no grouping — a
flat 5k-row table is not navigation. Consolidate: one navigation
spine, report-in-place as a dialog, one detail layout (properties
first), one brand palette everywhere including the vendored viewer, and
Allure-style tree grouping on our own surfaces.

## What Changes

- **Navigation**: `Dashboard · Test runs · Test cases · Defects ·
  Settings`. Reports entry REMOVED (the viewer opens from test runs).
  Test runs gets a play/run-style icon. Dashboard is the new landing
  (health summary, recent runs, project cards — starts as the current
  projects overview promoted to the nav slot).
- **Report dialog**: "Open report" opens the embedded viewer in a large
  in-page dialog (near-full viewport) with a fullscreen toggle and an
  external-link button (opens `…/report/` with `target=_blank`);
  per-result links in the pane do the same for `…/results/{id}/report/`.
  No navigation away from the runs context.
- **One viewer, highest level (reuse-first)**: the full web-awesome
  report app wrapped ONCE as a Vue component and used at two zoom
  levels — the report dialog (fullscreen toggle + external link) and
  the per-test pane (its native single-test route). The hand-built
  detail pane and its widgets retire; no component assembly from
  lower-level pieces.
- **Per-pane scroll, again**: the run-detail page still grows one global
  scrollbar alongside the pane's; the body `overflow` model is pinned by
  a layout regression test (Playwright smoke from add-dogfood-tests
  slice B asserts no document-level scroll on run detail).
- **Viewer brand theming**: both the pane and the vendored Allure
  viewer mount get Testorama brand tokens by overriding the package's
  own layer-2 CSS variables (brand.css already mirrors those blocks) —
  the viewer stops shipping Allure indigo. Failure-red semantics stay
  Allure-true.
- **Attachment open fixed** in the custom pane's Attachments tab
  (currently broken for inline viewing) — attachment links route
  through the served attachment mount with correct content types.
- **Results tree grouping (server + web)**:
  - API: `GET …/testruns/{id}/results/tree?group_by=suite` — grouped
    nodes with per-node counts + verdict mix, children lazy (`?node=`),
    grouper keys: `suite` (parentSuite/suite/subSuite), `behaviors`
    (epic/feature/story), `package`, or any label key (Allure-3-style
    flexible grouping); `group_by=file` from the case's source file
    when known.
  - Web: the runs-detail results pane becomes a collapsible tree with
    per-node verdict dots + counts, filter chips drive server-side
    node filters; flat mode stays as a toggle for small runs.

## Capabilities

| Capability | Effect |
|---|---|
| Navigation spine | Dashboard/Test runs/Test cases/Defects/Settings; no Reports |
| Report dialog | Viewer opens in-place, fullscreen + external link |
| Detail parity | One layout + property format, both panes |
| Brand in viewer | Teal tokens replace Allure indigo in the vendored mount |
| Tree grouping | Server-side grouped nodes scale past flat lists |

Blocked-by: `web/**` (web-housekeeping lane) and `internal/server`
routes (tracker lane) — dispatch when both land; slices can split
(server tree API first).
