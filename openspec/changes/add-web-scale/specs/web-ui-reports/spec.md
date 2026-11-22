# web-ui-reports Specification

## ADDED Requirements

### Requirement: Large flat lists render virtualized with true totals

The test case list and the flat test run list SHALL render through a
windowed virtual list with all matching items loaded (a paginated
walk at open), show server-side status totals for the whole match
set, and present status quick filters and test-run steps with icon
shapes rather than capital letters.

#### Scenario: Ten thousand cases

- **WHEN** the case list opens on a project with 10,000 cases
- **THEN** all rows are reachable by scroll without a load-more
  button, the counts row shows totals summing to the match set, and
  the list scrolls within the perf budget
