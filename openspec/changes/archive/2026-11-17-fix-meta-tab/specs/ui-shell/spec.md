# ui-shell Specification

## ADDED Requirements

### Requirement: The report's meta-tab law (fresh runs open on Meta)

The run-summary tab strip SHALL open on **Meta** when the loaded run
has zero results (the upload-start state: properties have landed, no
results yet), regardless of the session-persisted tab pick; the
auto-pick SHALL NOT persist to the session store. When the first
results arrive on such a run, the panel SHALL return once to Summary
unless the user has interacted with the strip since the auto-pick. A
user's explicit tab choice (click or arrow key) SHALL always win over
both, and SHALL persist session-scoped per project as before. Runs
with results keep the existing law unchanged (session pick, Summary
default).

#### Scenario: A fresh upload opens on Meta

- **WHEN** a viewer opens the report of a live run whose counters
  total zero and whose properties carry `executor.name` and
  `env.browser`
- **THEN** the Meta tab is selected, its panel lists the properties
  (env.* keys prefix-stripped first), and the session tab store is
  unchanged by the auto-pick

#### Scenario: Results land, the default returns

- **WHEN** the panel sits on the auto-picked Meta tab and the run's
  counters grow past zero through the live refresh
- **THEN** the panel switches to Summary exactly once; a viewer who
  clicked any tab in between keeps that tab

#### Scenario: The user's pick is sovereign

- **WHEN** the viewer clicks any tab on a resultless run
- **THEN** that tab shows and persists (session-scoped, per project);
  the auto-pick does not fire again for that visit

## ADDED Requirements

### Requirement: The Meta panel follows the Allure metadata anatomy

The run's metadata panel SHALL render through the shared
MetadataSection component (the per-result Labels/Parameters anatomy):
quiet section header with Counter island, the two-column
`name → values` grid, values as quiet chips with copy affordance,
show-more over 8 rows. The tab, the section title, and every label
read **Meta** (Allure calls the surface Metadata; the owner's word is
Meta). The empty state SHALL name what lands here for a live run.

#### Scenario: The metadata grid at a glance

- **WHEN** the Meta tab renders for a run carrying 14 properties
- **THEN** the section shows the counter 14, env.* rows first
  (prefix-stripped), the rest alphabetically, and values render as
  chips whose full text rides the title attribute
