# Report redesign: the two-panel Allure-grade test report

## Why

The user's verdict (verbatim requirements, this change IS their spec):
the report must look and behave like Allure awesome — "against the
previous request, when I select a testrun it should open the report (no
test overview)"; the current full-width header "I don't want anymore,
only on the left"; and the detail surfaces need Allure's two-panel
shape. The overview-default from the web-polish batch is REVERTED by
this change (user decision supersedes).

## What Changes

### Routing (URL law)

- Selecting a testrun opens the REPORT directly — no overview
  interstitial (the overview stays reachable via nav/header).
- The report URL becomes
  `/projects/{p}/testruns/{id}/report/#<result-hash>` (the project-
  scoped path), replacing `?view=…&r=…`.
- The bare `/testruns/{id}/report/…` SPA route is REMOVED (the server's
  `/testruns/{id}/report/awesome/` vendored viewer stays — it is the
  parity oracle and the "open in Allure" target).

### Layout — two panels, Allure style

- **LEFT panel only** carries the header (no full-width header spanning
  both panels): the current navigation (crumbs, lifecycle, counters,
  actions) collapses into that left header. Nav style same as Allure.
- **LEFT panel, top to bottom:** collapsible run-summary sections —
  Test summary, global infos, Result, Defects, Attachments, … (our
  beyond-Allure addition: collapsible, not in the awesome report) →
  full-width search/filter (tags belong in the filter bar, NOT as quick
  chips) → quick filters: Retry, Flaky, Transition (dropdown) → status
  counts row (Total, Failed, Broken, Passed, Skipped) → order-by
  (default: test run order) → the tree. **Somewhere a hierarchy
  selection dropdown** (ours, not an Allure concept — rides
  grouping_options from add-grouping-settings).
- **RIGHT panel:** full-height test details, prev/next test buttons top
  right. Empty state: big "Select a test". The details style is already
  good — keep improving, especially initial expansion: always open
  level 1; if the run has a failure, auto-open down to the first fail.

### Behaviors

- **Hide/delete NOT in the report UI**: a 3-dot menu in the left header
  holds Hide (only hide — no delete here); always a confirmation dialog
  before hiding; on hide, navigate back to the test-run overview.
- **History deep-links**: clicking a history link opens the EXACT same
  test (same stable key) selected in the other testrun — never just the
  run overview.
- **Full-size view (ours, beyond Allure)**: a centered DIALOG with only
  the test details at full width (sensible max-width).
- **Open external**: a standalone view rendering ONLY this test's
  details — no navigation chrome at all — shareable for showing someone.
- **Open in Allure**: links to the vendored awesome report for the run;
  the awesome viewer is served with OUR tokens (brand.css) — keep the
  served brand.css in sync with web/src/styles/brand.css.

## Capability: report-surface

### ADDED Requirement: Selecting a testrun opens the report directly

- **WHEN** a user opens a testrun from any list
- **THEN** the two-panel report renders immediately (no overview step);
  the URL is `/projects/{p}/testruns/{id}/report/#<hash>` when a result
  is selected, and the bare `/testruns/{id}/report/` route no longer
  exists

### ADDED Requirement: Two-panel layout with left-only header

- **WHEN** the report renders
- **THEN** only the left panel carries the header (navigation collapsed
  into it, Allure nav style); the right panel is full-height test
  details with prev/next at top right, or the big "Select a test" empty
  state

### ADDED Requirement: Left panel stack

- **WHEN** the left panel renders
- **THEN** collapsible summary sections (test summary, global infos,
  result, defects, attachments) sit above a full-width search/filter,
  then quick filters (Retry, Flaky, Transition dropdown; no tag chips),
  then the status-count row, then order-by (default run order), then
  the tree with a hierarchy-selection dropdown

### ADDED Requirement: Hide via 3-dot menu with confirmation

- **WHEN** hide is triggered from the report
- **THEN** it lives in a 3-dot menu (no delete), requires explicit
  confirmation, and on success navigates to the test-run overview

### ADDED Requirement: History opens the same test

- **WHEN** a history link is clicked
- **THEN** the target testrun opens with the SAME test (stable key)
  selected

### ADDED Requirement: Full-size dialog, external view, open in Allure

- **WHEN** full-size / open-external / open-in-Allure are used
- **THEN** full-size is a centered max-width dialog with only the
  details; external is a chrome-free standalone route; open-in-Allure
  targets the awesome viewer served with our brand tokens

## Tasks

- [ ] 1. Routing: report-default on run open; the new URL shape; remove
      the bare `/testruns/{id}/report/` SPA route (web router; the
      server's awesome viewer route untouched)
- [ ] 2. Layout: left-only header (nav collapsed in, Allure style),
      right full-height details + prev/next + "Select a test" empty
      state; remove the spanning header
- [ ] 3. Left stack: collapsible summary sections, search/filter
      (tags in the bar), quick filters, status row, order-by, hierarchy
      dropdown (reads grouping_options when that lands)
- [ ] 4. Tree initial expansion: level 1 always open; auto-open to
      first failure when one exists
- [ ] 5. Hide 3-dot + confirmation + navigate-on-hide; history
      deep-links to the same test
- [ ] 6. Full-size dialog; external chrome-free route; open-in-Allure
      with served brand.css synced from web/src/styles/brand.css
- [ ] 7. Screenshot pairs (ours vs awesome, same run) every step;
      impeccable + DESIGN.md + PRODUCT.md; vue-tsc/eslint strict/
      vitest + journey steps for the new URL law
- [ ] 8. Review (glm-5.3 max), fix round, commit, push, demo rebuild,
      archive

### Interactions and motion (user law, added mid-work per rule 7)

- Every interaction must WORK correctly: hover/focus/active states,
  keyboard operability (tree, tabs, filters, prev/next, dialogs),
  correct click targets, toggles that reflect real state, no dead
  controls. The journey tests assert the critical ones.
- Motion per the impeccable skill: animation WHEREVER it aids
  understanding — panel transitions, collapsible-section expansion,
  dialog open/close, tree expand/collapse, filter application — never
  decorative-only. Respects reduced-motion.
