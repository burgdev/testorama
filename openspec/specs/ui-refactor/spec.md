# ui-refactor Specification

## Purpose
TBD - created by archiving change add-ui-refactor. Update Purpose after archive.
## Requirements
### Requirement: Navigation spine

The primary navigation MUST be `Dashboard · Test runs · Test cases ·
Defects · Settings`. A standalone Reports entry MUST NOT exist; the
report viewer MUST open from test-run surfaces.

#### Scenario: Reports is not a destination

- **WHEN** any navigation renders
- **THEN** no Reports entry appears and the viewer is reachable from
  test runs only

### Requirement: Standalone report URL renders the same viewer

The standalone `/testruns/{id}/report/` URL MUST render the same
wrapped viewer as the dialog and pane — UNLESS the testrun carries an
uploaded pre-generated report (report-snapshot artifact), in which case
that report MUST be served as-is at the URL.

#### Scenario: Same render standalone

- **WHEN** a testrun without an uploaded report is opened at its
  `/report/` URL
- **THEN** the page is the SPA shell mounting the wrapped viewer on
  the run's synthesized datasets — identical rendering to the dialog

#### Scenario: Uploaded custom report takes over

- **WHEN** a testrun has a report-snapshot artifact (remote import with
  `--include-report`)
- **THEN** `/report/` serves the uploaded static report, not the
  synthesized viewer

### Requirement: Report dialog

Opening a report from a test run MUST open the embedded viewer in an
in-page dialog with a fullscreen toggle and an external-link button
(target=_blank to the canonical report URL), without navigating away
from the runs context.

#### Scenario: Open in place

- **WHEN** a user opens a run's report and then closes the dialog
- **THEN** the runs context (filters, selection, scroll) is unchanged

### Requirement: Hybrid report surfaces

The report dialog MUST be the wrapped web-awesome viewer and MUST open
in split view (docked beside the runs context) with a fullscreen
toggle. The test-detail pane MUST be a custom view composed from
`@allurereport/web-components` (no full-report boot per selection),
rendering status header, properties, error, steps, and attachments via
the package's components. The standalone `/report/` URL MUST carry the
brand tokens in its served shell (no indigo without the SPA).

#### Scenario: Pane is instant

- **WHEN** a result row is selected
- **THEN** the detail renders from one API fetch — no report boot

#### Scenario: External viewer follows our colors

- **WHEN** `/testruns/{id}/report/` is opened outside the SPA
- **THEN** accents use the brand teal via the served shell's token block

### Requirement: Viewer brand theming

The embedded viewer mount MUST receive Testorama brand tokens (accent,
elevation, fonts) via the existing nonce'd shell; failure-status colors
stay Allure-true.

#### Scenario: No indigo accents

- **WHEN** the viewer renders
- **THEN** selection/active accents use the brand teal, not Allure
  indigo

### Requirement: Per-pane scrolling

The run-detail page MUST NOT produce a document-level scrollbar; each
pane scrolls independently. A regression test MUST pin this.

#### Scenario: Long run detail

- **WHEN** a run's results exceed the viewport
- **THEN** document.documentElement scrollHeight equals viewport height

### Requirement: Results tree grouping

The results API MUST expose grouped tree nodes for a run (`group_by`
suite/behaviors/package/file/any-label) with per-node counts and verdict
mix, children loaded lazily. The runs-detail results pane MUST offer a
collapsible tree view driven by it, with flat mode as a toggle.

#### Scenario: Large run navigates by suite

- **WHEN** a 5k-result run is grouped by suite
- **THEN** only node summaries load initially and expanding a node
  fetches its children

#### Scenario: Attachment opens inline

- **WHEN** an attachment is opened from the pane's Attachments tab
- **THEN** it renders through the served attachment mount with the
  correct content type

### Requirement: Extensible detail surfaces

The pane's attachment rendering MUST dispatch through a registry:
attachments carrying metric refs (per the snapshot metrics block) MUST
render an inline chart with a raw-data toggle; unknown types fall
through to the default renderer. The History tab MUST offer
label/env/param dimension filters (shared vocabulary with the filter
builder and metrics) driving server-side result filtering.

#### Scenario: Metric attachment renders as a chart

- **WHEN** a `text/csv` attachment carries metric refs on its result
- **THEN** the Attachments tab renders it as an inline chart with a
  raw-data toggle, not raw text

#### Scenario: History filtered by platform

- **WHEN** the History tab filters `platform=android`
- **THEN** only results with that label are listed, filtered
  server-side

### Requirement: Report styles namespace

The report mount MUST expose styles as route segments:
`/report/testorama/` (composed view, the default) and
`/report/awesome/` (the vendored app). The base path MUST serve an
uploaded artifact when present, else the testorama style. The SPA's
selection semantics live on the project-scoped report route
(`add-report-redesign`): no hash -> full report with nothing selected;
`#rid` -> full report with that test selected; the old
`?layout=single#rid` detail-only mount is superseded by the
chrome-free external page (SPA visits at the legacy style paths
redirect there). The testorama style MUST render all three stage
groups (setup, run steps, teardown) with attachments, and tabs for
History (dimension-filtered), Retries, Metrics, and Attachments.

#### Scenario: Style routing

- **WHEN** `/report/testorama/` and `/report/awesome/` are opened
- **THEN** each renders its style; future styles may join the namespace
  without touching the others

#### Scenario: Hash parity

- **WHEN** the same `#rid` opens in both styles
- **THEN** both show the full report with that test selected

#### Scenario: Setup and teardown render

- **WHEN** a result has beforeStages or afterStages
- **THEN** the testorama style renders them as first-class sections
  alongside run steps

#### Scenario: History filtered by a status set

- **WHEN** the History tab selects multiple status chips (e.g. failed
  and broken)
- **THEN** the server-side filter ORs the statuses — attempts matching
  either status are listed, never zero rows

#### Scenario: Truncated tree levels surface their cap

- **WHEN** a tree level exceeds the children cap (200 default, 1000
  max)
- **THEN** both tree surfaces show a showing-N-of-M indicator with a
  load-more affordance — never a silent truncation

### Requirement: New-project action on the projects landing

The projects landing SHALL offer a New project action, visible only to
principals that may create projects (the global-admin flag, the admin
key, auth=none's everyone-admin, an unrestricted key, or a key carrying
`projects:write` — a project-scoped wildcard principal does NOT see it).
The action opens a dialog with a required name and an optional
description; submitting creates the project through
`POST /api/v1/projects` and navigates into the (empty) project. The
dialog SHALL show the id the server will derive from the name, keep
focus management honest (focus starts in the name field, Esc closes, a
create in flight owns the dialog), and surface failures inline with
what-happened + what-to-do-next copy (a `409` names the taken name;
submitting without a name never reaches the API).

#### Scenario: Create and navigate

- **WHEN** an entitled principal submits the dialog with a name
- **THEN** the project is created through the API, the landing's project
  list refreshes, and the app navigates to the new project's Test runs
  section

#### Scenario: Hidden without the right

- **WHEN** a viewer key or a project-scoped wildcard principal renders
  the landing
- **THEN** no New project action appears (a dead button is never shown)

#### Scenario: Collision is inline and honest

- **WHEN** the create answers `409 project-name-taken`
- **THEN** the dialog stays open with an inline error naming the
  collision, and no navigation happens

