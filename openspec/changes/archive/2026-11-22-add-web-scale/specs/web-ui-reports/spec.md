# web-ui-reports Specification

## ADDED Requirements

### Requirement: Large flat lists render virtualized with true totals

The test case list and the flat test run list SHALL render through a
windowed virtual list with all matching items loaded (a paginated
walk at open), show server-side status totals for the whole match
set, and present status quick filters and test-run steps with icon
shapes rather than capital letters. THE VIRTUALIZATION LAW (the
owner's mid-flight ruling, 2026-11-22, verbatim): "In flat make it a
proper infinity list, but dont load all into dom. Maybe use something
like swiper.js or do it properly your self. Same for hierarchy with
many tests.." — the case view's hierarchy tree windows its flattened
rows the same way (house-built, zero new dependencies).

#### Scenario: Ten thousand cases

- **WHEN** the case list opens on a project with 10,000 cases
- **THEN** all rows are reachable by scroll without a load-more
  button, the counts row shows totals summing to the match set, and
  the list scrolls within the perf budget (the two-rung ruling:
  Δ≤4ms real work at 1x + <50ms mean at 4x)

#### Scenario: The window follows the scrollbar (the opus fix round)

- **WHEN** a virtualized list (the case list's own scroller, the runs
  table's ancestor pane scroller, or the runs cards grid's row units)
  is scrolled to its middle
- **THEN** the mounted window is the rows under the viewport — the
  first mounted row's index matches the scroll position within the
  overscan reach, never parked past the screen under a truthful
  scrollbar; re-creating the container (a zero-result filter, a
  table↔cards switch) keeps the list live; leaving the page releases
  the scroller binding (nothing leaks into the app shell's pane)

#### Scenario: The flat runs list at two thousand runs (the opus fix
round's fixture ruling)

- **WHEN** the flat runs list opens on the scale project seeded with
  2,000 runs
- **THEN** the walk loads every row, the mounted table rows stay
  O(viewport), the window tracks the pane scrollbar, and a live
  arrival merges page one by id — the walked list and the scroll
  position stay put (no snap-back, no per-arrival re-walk)

#### Scenario: The fully-expanded hierarchy at ten thousand cases

- **WHEN** the case view's tree mode opens fully expanded on a
  project with 10,000 cases
- **THEN** the mounted DOM stays bounded to the viewport window — a
  10k-row tree never puts 10k nodes in the document
