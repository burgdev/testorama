# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The deliberately not unified surfaces

The report's internals SHALL NOT be brought onto the anatomy in this
change (the tree rows, the status letters, the `.tor-type-v1` sizes,
`ComposedResultDetail`); neither SHALL the `CompareFilterBar`,
`report-compare`, `login`, `not-found`'s `TorResourceState` grammar,
the styleguide, the bare mounts, the resolvers (`landing`,
`project-home`, `project-space-redirect`, `report-legacy`: a redirect
and nothing else), the dashboards shell,
`board-widget`, the compare modes' `PairHeader` nor the dashboards edit
surface's two pickers (`DashboardSettingsPanel.vue`, `WidgetConfigPanel.vue`,
L28's licensed sites). Each SHALL be listed in `ANATOMY_EXEMPT`, in
`KEPT_FILES`, or among a law's named licensed sites, each with its
reason, never silently. The dashboards shell's `''` child
(`DashboardsLanding.vue`, route `dashboards`) is NOT a resolver and
SHALL be on the anatomy: it replaces onto the board only when the
project has one; with none and with test runs in the project it is the
read-only default board under `TorPageHeader` (web-ui-dashboards, "A
project with test runs and no board opens on a read-only default
board"), and with neither it is the zero-row List, which lane C
SHALL migrate (`TorPageHeader` with the title and the count "0
dashboards", the template picker as the body: design 9).

#### Scenario: The exemption list names every non-page

- **WHEN** the closeout reads `ANATOMY_EXEMPT`
- **THEN** every entry carries a reason, and no product page is in it
  (if lane E dropped out, `TestRunReportView.vue` is there with the
  pixel-gate reason, recorded in the archive notes)

#### Scenario: The zero-board landing is a page

- **WHEN** a project has no board and no test run and route `dashboards` renders
  after lane C
- **THEN** the page shows `TorPageHeader` ("Dashboards", "0
dashboards"), the template picker as the body under one
  `TorEmptyState`, and no hand page-title rule; `DashboardsLanding.vue`
  is in `MIGRATED_VIEWS` and in no exemption list
