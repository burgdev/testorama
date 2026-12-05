# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: The board view's edit surface (ux-overhaul lane C)

The dashboards section SHALL offer exactly ONE primary Edit action per
board: the tab strip's Edit button in view mode (which reads "Edit a
copy" for a project board the caller cannot maintain), with the strip's
right cluster (Edit, refresh cadence, fullscreen) replaced by the sticky
edit bar while on the `board-edit` route. The viewer's header and filter
bar SHALL follow the Board anatomy (openspec add-ui-page-anatomy, D8 and
the rulings on the Board): the tab strip stays above everything (it is
the section's navigation and stays mounted across board switches), then
the `TorPageHeader` (the board's name, "Shared with project" as the meta,
and "n widgets · updated …" as the count/meta: the header carries the
title, the meta and the count ONLY, with no `actions` slot; the one
primary Edit action stays the tab strip's, never the header's; and no
`TorToolbarMore` of its own: the title-row menu is deleted
because its two verbs are a strict subset of the active tab's menu),
then the filter bar (the `DashboardFilterBar`, whose `TorFilter` sits
inside a `TorFilterBar` in both view and edit mode; the edit surface's
own pickers are not page filters) as one row directly under the header, before the
widget grid (this reverses add-dashboard-refactoring section 4.1; the
gain is the 390 cell, where the title was the third row and
truncated). A board with no widgets SHALL render the shared
empty state with the edit verb ("Add widgets", or "Edit a copy" for a
non-maintainer on a project board) instead of a blank grid, and widget
counts SHALL pluralize ("1 widget", "2 widgets"). The footer meta line
under the grid ("n widgets · updated …") SHALL move into the header's
count/meta and SHALL NOT render twice.

#### Scenario: One Edit button, in the strip

- **WHEN** a board renders in view mode
- **THEN** exactly one primary Edit action exists (the tab strip's),
  and while the `board-edit` route is active no Edit, refresh, or
  fullscreen control renders in the strip (the edit bar owns the
  surface)

#### Scenario: The filter bar sits under the header

- **WHEN** a board renders in view mode with filters declared or
  applied
- **THEN** the header precedes the filter bar, which precedes the
  widget grid in the DOM and on screen (edit mode's draft-bound bar
  keeps its place under the edit bar), and the title is the first
  content row under the tab strip

#### Scenario: One menu, in the strip

- **WHEN** a board renders in view mode
- **THEN** the title row carries no menu of its own; "Publish to
  project" and "Make a personal copy" are reached from the active
  tab's menu, or the strip's More sheet at the compact tier (where the
  strip renders no tabs); Publish shows only to a maintainer (no
  disabled twin), and the "More" trigger of the strip stays (the
  tabs law)

#### Scenario: The count sits in the header

- **WHEN** a board with two widgets renders
- **THEN** "2 widgets · updated …" renders once, in the header's
  count/meta, and no meta line renders under the grid

#### Scenario: An empty board teaches

- **WHEN** a board has zero widgets and renders in view mode
- **THEN** the shared empty state renders with the edit verb, never a
  blank grid; in bare/TV mode the state renders without the verb
