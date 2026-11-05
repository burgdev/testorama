# report-surface Specification

## ADDED Requirements

### Requirement: Selecting a testrun opens the report directly
The app SHALL route every testrun-open action (runs lists, dashboards,
defect provenance, case history) to the two-panel report at
`/projects/{p}/testruns/{id}/report/`. The `#<result-hash>` SHALL be
the report's selection semantic: selecting a test updates the hash
without history spam, and hash changes (SPA pushes, back/forward,
typed URLs) update the selection. The bare `/testruns/{id}/report/`
SPA route SHALL NOT exist; SPA visits there (and at
`/testruns/{id}/report/testorama/`) SHALL redirect onto the
project-scoped report URL preserving the hash, with the old
`?layout=single#rid` mapping onto the chrome-free external page. The
server's `/testruns/{id}/report/awesome/` viewer and its data files
stay untouched.

#### Scenario: Run open
- **WHEN** a user opens a testrun from any list
- **THEN** the two-panel report renders immediately (no overview
  interstitial); the URL is `/projects/{p}/testruns/{id}/report/` with
  `#<result-hash>` when a result is selected

#### Scenario: Same-run hash push
- **WHEN** an in-report link pushes a new hash on the same run (a
  history dot, a same-run history row)
- **THEN** the selection follows the new hash

#### Scenario: Legacy deep link
- **WHEN** `/testruns/{id}/report/` (or `/report/testorama/`) is opened
  in the app shell
- **THEN** it redirects to `/projects/{p}/testruns/{id}/report/`,
  preserving the `#<result-hash>`; `?layout=single#rid` redirects to
  the external page

### Requirement: Two-panel layout with left-only header
The report SHALL render exactly two panels. Only the left panel SHALL
carry a header (navigation collapsed into it, Allure nav style: a
back-to-overview button, the theme toggle, and a 3-dot menu); no
header shall span both panels. The right panel SHALL be full-height
test details with prev/next and an `n / total` counter at the top
right, or the big "Select a test" empty state when nothing is
selected.

#### Scenario: Header scope
- **WHEN** the report renders
- **THEN** the app shell's topbar never spans the report's panels (the
  route is bare; the report owns its viewport)

### Requirement: Left panel stack
The left panel SHALL render, top to bottom: collapsible run-summary
sections (test summary, global infos, result, defects, attachments) —
Testorama's beyond-Allure addition; a full-width search/filter bar
with tag chips inside the bar (never loose chips outside it); quick
filters Retry, Flaky, and a Transition dropdown; the status-count row
(Total, Failed, Broken, Passed, Skipped) as toggles; order-by
defaulting to test run order; and the tree with a hierarchy-selection
dropdown (reading grouping_options when that capability lands, else
the API's fixed groupers plus any label key).

#### Scenario: Filter composition
- **WHEN** a status toggle, Retry, or Flaky is active
- **THEN** the tree refetches with the composed server-side filter and
  the flat browse set filters identically

#### Scenario: Search and tags
- **WHEN** the search bar carries words or `key:value` tokens
- **THEN** the left panel switches to the flat match list; tag tokens
  render as removable chips inside the bar

### Requirement: Tree initial expansion
The tree SHALL open level 1 on load, and when the run has a failed or
broken result it SHALL auto-open down to the first failure.
User-opened branches SHALL survive filter changes.

#### Scenario: First failure
- **WHEN** a run with failures opens
- **THEN** the tree shows the failing path expanded down to the first
  failed/broken leaf, with nothing selected

### Requirement: Hide via 3-dot menu with confirmation
The report's 3-dot menu SHALL hold Hide (never delete), hiding SHALL
always require an explicit confirmation dialog, and on success the app
SHALL navigate to the Test runs list (never the hidden run's own
detail page) via history replacement so Back cannot return to the
hidden report.

#### Scenario: Hide flow
- **WHEN** Hide is confirmed from the report
- **THEN** the run is hidden, and the app lands on the project's Test
  runs list with Back not returning to the hidden report

### Requirement: History opens the same test
History entries (the History tab's rows and the status dots) SHALL
open the exact same test (its result id) in the target run's report —
never just the run's page. Same-run entries update the current
selection's hash.

#### Scenario: History deep-link
- **WHEN** a history entry for another run is clicked
- **THEN** the target run's report opens with that exact test selected

### Requirement: Full-size dialog, external view, open in Allure
Full-size SHALL open a centered, max-width dialog rendering only the
selected test's details. Open-external SHALL render one test's details
on a chrome-free standalone route (`…/report/external/{resultId}`).
Open-in-Allure SHALL target the vendored awesome viewer, and the
viewer SHALL be served with the brand tokens kept in sync with the
app's brand layer.

#### Scenario: External page
- **WHEN** an external link is opened
- **THEN** the page renders only that test's details — no app chrome,
  no report panels — with a link back to the full report

## MODIFIED Requirements

### Requirement: Report styles namespace
Modified from openspec/specs/ui-refactor/spec.md: the SPA no longer
resolves a style view at `/testruns/{id}/report/` — the server
namespace (testorama default, awesome, artifact negotiation) stays,
and SPA visits redirect per the URL law above. The `#rid` hash
semantics move to the project-scoped report route;
`?layout=single#rid` is superseded by the external page.

#### Scenario: Style routing
- **WHEN** `/report/awesome/` is opened
- **THEN** the vendored app renders as before; the testorama style and
  base path boot the SPA shell and redirect onto the project-scoped
  report
