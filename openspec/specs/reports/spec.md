# reports Specification

## Purpose
TBD - created by archiving change add-reports. Update Purpose after archive.
## Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy





### Requirement: Golden fetch contract
Each vendored Awesome build SHALL be covered by a recorded fetch-contract fixture; the
synthesizer SHALL satisfy every recorded path/shape, CI-enforced on every re-vendor.

#### Scenario: Re-vendor with a synthesizer gap
- **WHEN** a new Awesome build fetches a data file the synthesizer does not produce
- **THEN** the golden contract test fails before release





### Requirement: Link-only mode
The system SHALL support link-only mode pointing at externally hosted reports (incl.
allure2 CLI builds); embedded and link modes coexist per project.

#### Scenario: Allure 2 report via link
- **WHEN** a project sets report.mode=link with a report_url to an allure2 build
- **THEN** the test run links out and nothing is synthesized





### Requirement: Custom label hierarchies

Users SHALL create custom grouping hierarchies from label KEYS (the
user's wording: 'label.platform > label.subplatform'), multi-level
(2-5 levels), each with a name and optionally an icon. The level
picker SHALL offer autocomplete from the project's EXISTING label keys
(the label registry). Nested unknown-level skipping applies per level
(a result missing a mid-level key attaches to its nearest known
ancestor, per the existing law). Custom hierarchies appear in the
grouping dropdown alongside the built-ins and persist per project.

#### Scenario: building a custom hierarchy
- **WHEN** a user opens the custom-grouping editor and types 'plat'
- **THEN** the level-1 picker autocompletes from the project's label registry (e.g. platform); adding level 2 offers the remaining keys (e.g. subplatform); the hierarchy gets a name, an optional icon, and appears in the grouping dropdown

#### Scenario: mixed-level results
- **WHEN** a custom hierarchy label.platform > label.subplatform renders a result with only platform
- **THEN** the result attaches under its platform node at the level it has (no unknown-subplatform node)






### Requirement: Detail meta anatomy (supersedes v2's meta tabs)
The detail view SHALL render Summary/Parameters/Links/Labels/Environment
as collapsible sections in the main body (open by default, show-more
over 8 rows, rendered only when non-empty); the tab strip SHALL carry
only the data tabs (History/Matrix/Retries/Metrics/Attachments) with
icons + disable states.

#### Scenario: meta sections return inline
- **WHEN** a result with labels, parameters, links and environment renders
- **THEN** each renders as an open collapsible section in the Summary body, hidden when empty, show-more over 8 rows




### Requirement: List-view tabs
The report's left pane SHALL offer Summary/Infos/Defects/Attachments
tabs (icons + counts; no result tab), replacing v2's run-summary
collapsibles.

#### Scenario: tabs with counts
- **WHEN** the report left pane renders with a run carrying 2 defects and 4 attachments
- **THEN** the tabs show Defects (2) and Attachments (4); Summary is default




### Requirement: Traceback clipping and title actions
Tracebacks over the clip length SHALL render clipped with an expanding
"..." row; download + fullscreen SHALL sit on the error-block title
(inline variant keeps the in-body controls); a wrap toggle SHALL
indicate its pressed state.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Long traceback clips with actions on the title
- **WHEN** a traceback renders over the clip length
- **THEN** it renders clipped with an expanding "..." row, download + fullscreen sit on the error-block title (inline variant keeps the in-body controls), and the wrap toggle indicates its pressed state


### Requirement: History mode power
History SHALL show dates (absolute, relative tooltip); a filter input
SHALL evaluate CLIENT-SIDE over the loaded attempts using the shared
token parser (extracted to lib/), composing AND with the status RSQL;
labels+properties per attempt SHALL come from the history API (backend
delta, hidden-scoped); a picker over the UNION of keys across runs
SHALL choose the rendered subset; chosen LABELS also render as quick
filter chips; the picker choice persists (pinia + the user-pref plane).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: History filter evaluates client-side
- **WHEN** history mode renders with attempts loaded and the user types in the filter input
- **THEN** the filter evaluates client-side over the loaded attempts through the shared token parser, composing AND with the status RSQL
- **AND** dates show absolute with a relative tooltip; labels+properties come from the history API (hidden-scoped); the picker chooses the rendered subset over the union of keys


### Requirement: Run context in nav
The breadcrumb SHALL reflect the report; a RunSwitcher dropdown
(standalone component, role/exclude props) SHALL list runs with status
+ labels + a quick filter (keyboard-complete).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Breadcrumb and RunSwitcher carry the run context
- **WHEN** the report renders under the shell
- **THEN** the breadcrumb reflects the report and the RunSwitcher dropdown lists runs with status + labels + a quick filter, keyboard-complete


### Requirement: Live ordering and flat view
Order changes SHALL re-sort the tree live (no parent close/open); flat
rows SHALL show the full-ID subtitle; retries SHALL collapse to the
last attempt (start-time rule) with a retry icon+count (Allure-verified
anatomy).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Order change re-sorts without collapsing
- **WHEN** the user changes the ordering while the tree is open
- **THEN** the tree re-sorts live with no parent close/open, flat rows show the full-ID subtitle, and retries collapse to the last attempt (start-time rule) with a retry icon+count
