# ui-shell Specification

## MODIFIED Requirements

### Requirement: Deterministic back affordances

Every in-page back affordance on a test-detail surface SHALL navigate to a
deterministic destination derived from the resource in view — never
`router.back()`/history, which depends on how the page was entered and does
nothing when a shareable URL is opened directly (a pasted link, a new tab, a
bookmark). The sibling surfaces set the grammar: ResourceState's back link
goes to the section list, the defect compare's back goes to the defect, the
report's `(< back)` goes one level down — an open test selection closes, an
open tab-local selection (a defect on the Defects tab, an attachment on the
Attachments tab) closes, and otherwise it navigates to the project's runs
list, session flags riding along. The report's back button SHALL never
render disabled.

#### Scenario: The direct-compare page opened by a shared link

- **WHEN** a user opens `/projects/{p}/compare?left&right&run` directly (no
  in-app history behind the entry) and clicks `< Back`
- **THEN** the app navigates to the pair's run report (the `?run=` run),
  never a no-op

#### Scenario: No run context resolvable

- **WHEN** the compare page renders a guidance or error state with no run
  resolvable from the URL or the loaded pair and the user clicks `< Back`
- **THEN** the app navigates to the project's runs list

#### Scenario: The session flags survive the compare round trip

- **WHEN** any test-detail-opening link navigates (the report's last-runs
  strip cells, the case detail's history rows, the detail pane's vs links,
  the compare page's back)
- **THEN** `?nav=0` and `?show=hidden` ride along on the target URL, and
  the compare's own pair params (`left/right/leftRun/rightRun/run/case`)
  never leak onto the report URL

#### Scenario: The report's back at the entry posture

- **WHEN** the report is open with no test selected, no tab-local
  selection, and the viewer clicks `(< back)`
- **THEN** the app navigates to the project's runs list (the section-list
  grammar), keeping `?show=hidden`; the button was never disabled

#### Scenario: The report's back closes the tab-local selection first

- **WHEN** a defect is selected on the Defects tab (no test open) and the
  viewer clicks `(< back)`
- **THEN** the defect's test list closes back to the tab's overview state
  (no route change)

### Requirement: The Meta panel follows the Allure metadata anatomy

The run's metadata surface SHALL render through the shared
MetadataSection component (the per-result Labels/Parameters anatomy):
quiet section header with Counter island, the two-column
`name → values` grid, values as quiet chips with copy affordance,
show-more over 8 rows. The tab, the section titles, and every label
read **Meta** (Allure calls the surface Metadata; the owner's word is
Meta). The sections read **Environments** (env.*/environment.* keys,
prefix-stripped), **Executor** (executor.*/build.*), and **Other**
(the remaining properties), and the tab carries the run's rendered
report links. The empty state SHALL name what lands here for a live
run.

#### Scenario: The metadata grid at a glance

- **WHEN** the Meta tab renders for a run carrying 14 properties
- **THEN** the sections show their counters, env.* rows prefix-stripped
  under Environments, executor/build rows under Executor, values render
  as chips whose full text rides the title attribute
