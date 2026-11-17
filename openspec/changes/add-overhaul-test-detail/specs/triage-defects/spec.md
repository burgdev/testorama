# triage-defects Specification

## MODIFIED Requirements

### Requirement: The run page carries a Defects tab

The test run page SHALL show a Defects tab listing only the defects
related to that run: a master-detail whose left plane carries the
defects-context structured filter (status/category/testcase/testrun)
scoped `testrun==<this run>`, the run's defect rows, and the
merge-candidate suggestions into this run's defects; selecting a
defect shows all tests with that defect in this run in the right
plane. Each row keeps an open-the-defect-page affordance.

#### Scenario: Opening a test run

- **WHEN** the owner opens a test run and picks the Defects tab
- **THEN** the tab lists that run's defects and no others, with the
  structured filter scoped to the run

#### Scenario: The structured filter narrows within the run

- **WHEN** the viewer adds `status==known` on the tab's filter
- **THEN** the tab's defect rows narrow to this run's defects with
  that status (the run scope stays ANDed)

## ADDED Requirements

### Requirement: Defect deep links stay open beyond the registry's pages

A defect-detail URL (the report's Defects tab links, pasted links,
bookmarks) SHALL open the defect's detail pane regardless of whether
the defect appears in the registry feed's loaded pages — the URL is
the truth; registry page caps, searches and filters never clear a
defect id the route names.

#### Scenario: A defect past page one of the registry

- **WHEN** a defect beyond the registry's first open/closed pages is
  deep-linked (the report's Defects tab row on a registry with more
  than one page)
- **THEN** the defect's detail pane opens; the selection is not
  cleared by the registry feed landing
