## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Traceback clipping and title actions
Tracebacks over the clip length SHALL render clipped with an expanding
"..." row; download + fullscreen SHALL sit on the error-block title
(inline variant keeps the in-body controls); a wrap toggle SHALL
indicate its pressed state.

### Requirement: History mode power
History SHALL show dates (absolute, relative tooltip); a filter input
SHALL evaluate CLIENT-SIDE over the loaded attempts using the shared
token parser (extracted to lib/), composing AND with the status RSQL;
labels+properties per attempt SHALL come from the history API (backend
delta, hidden-scoped); a picker over the UNION of keys across runs
SHALL choose the rendered subset; chosen LABELS also render as quick
filter chips; the picker choice persists (pinia + the user-pref plane).

### Requirement: Run context in nav
The breadcrumb SHALL reflect the report; a RunSwitcher dropdown
(standalone component, role/exclude props) SHALL list runs with status
+ labels + a quick filter (keyboard-complete).

### Requirement: Live ordering and flat view
Order changes SHALL re-sort the tree live (no parent close/open); flat
rows SHALL show the full-ID subtitle; retries SHALL collapse to the
last attempt (start-time rule) with a retry icon+count (Allure-verified
anatomy).


## ADDED Requirements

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