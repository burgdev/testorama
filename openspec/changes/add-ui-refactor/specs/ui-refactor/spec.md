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

### Requirement: Report dialog

Opening a report from a test run MUST open the embedded viewer in an
in-page dialog with a fullscreen toggle and an external-link button
(target=_blank to the canonical report URL), without navigating away
from the runs context.

#### Scenario: Open in place

- **WHEN** a user opens a run's report and then closes the dialog
- **THEN** the runs context (filters, selection, scroll) is unchanged

### Requirement: Detail layout parity

Both the custom result pane and the embedded viewer MUST render test
details in the order header/status, properties, error, steps/body, with
properties formatted identically (key + chip values, count badges).

#### Scenario: Same test, same layout

- **WHEN** the same result opens in the pane and in the viewer
- **THEN** section order and property formatting match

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
