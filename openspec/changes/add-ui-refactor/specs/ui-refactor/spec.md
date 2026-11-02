# ui-refactor

## ADDED Requirements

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

### Requirement: One wrapped viewer at both zoom levels

Both the report dialog and the per-test detail view MUST be the wrapped
web-awesome viewer (dialog = full report; pane = its native single-test
route). A hand-built test-detail pane MUST NOT remain. Section order and
formatting are the viewer's own — parity is by construction.

#### Scenario: Same test, same layout

- **WHEN** the same result opens in the pane and in the report dialog
- **THEN** both render through the identical viewer — same order,
  properties format, and attachment behavior, including inline
  attachment opening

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
