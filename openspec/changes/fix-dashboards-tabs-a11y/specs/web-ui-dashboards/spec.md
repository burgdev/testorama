# web-ui-dashboards Specification

## MODIFIED Requirements

### Requirement: Quick access is a tab strip
The quick-access set SHALL render as tabs (router-driven anchors with
real hrefs) under a `role=tablist` contract: `aria-selected` on the
active board only, a roving tabindex, arrow keys moving focus and Enter
opening; Alt+ArrowLeft/Right and pointer drag SHALL reorder and persist
to the caller's tab list. The default board SHALL carry a muted home
glyph and lead; personal boards SHALL carry a muted person glyph (a
glyph, never a hue). The active tab SHALL use the nav-active text color,
weight 600, and a 2px FULL underline in the intent color (never a side
stripe). Tabs beyond the measured width SHALL collapse into a More
popover (always present, its count the total boards) with a search
input, Pinned/Project/Personal sections (name, widget count, pin
toggle), and a footer of + New dashboard and Manage dashboards.

The tablist SHALL own tabs and nothing else. At the wide and narrow
tiers the strip row (the element the suites know as `dashboard-tabs`)
SHALL carry no role; the tablist SHALL be a list element carrying the strip's name and the
explicit `role=tablist` whose entries are presentational wrappers
holding exactly one tab each; the scroller (the measured prefix's
container, the narrow scroll-fade's scroller) SHALL NOT be a list
element and SHALL NOT carry a role; the right cluster (refresh cadence,
fullscreen, the More trigger, Edit) SHALL be a sibling of the scroller,
outside the tablist. The active tab's ⋯ (its context menu's trigger)
SHALL render outside the tablist, as the tablist's sibling, positioned
after the active tab by the flex order (its box unchanged: 1 px after
the active tab), so that every tab's nearest role ancestor is the
tablist and no control but a tab lies under it. The active tab's
underline SHALL span the tab alone (it ends at the tab's right edge; the
⋯ is a separate control). At the compact tier the chip strip (a
`role=tablist` whose children are tabs) and its More trigger (a sibling
of the tablist) SHALL keep their shape. The compact More trigger's
accessible name SHALL contain its visible text ("More" and the count)
both closed and open. An axe scan of the strip SHALL report zero serious
or critical violations at the wide, narrow and compact tiers on a board
route.

#### Scenario: The tab context menu
- **WHEN** the caller right-clicks a tab (or opens the ⋯ on the active
  tab)
- **THEN** the menu offers Set as my default, Set as project default
  (maintainers, project boards), Unpin, Duplicate, Publish to project
  (maintainers, personal), Make a personal copy (project boards), Open
  fullscreen (disabled until slice D), and Copy link

#### Scenario: The tablist owns tabs only
- **WHEN** a board renders at the wide or narrow tier
- **THEN** the strip row carries no role; the element with
  `role=tablist` lies inside it and holds, through presentational
  wrappers, only tabs; no button lies under it; the refresh cadence,
  fullscreen, More and Edit controls and the scroller lie outside it

#### Scenario: Every tab's tablist is its nearest role ancestor
- **WHEN** the reader walks up from any tab, skipping presentational
  wrappers and role-less elements (a role is read as the accessibility
  tree reads it: the explicit attribute, else the implicit role; a bare
  `ul` is a `list`, never skipped)
- **THEN** the first role met is `tablist`, and no `ul` or `ol` inside
  the strip lacks an explicit role

#### Scenario: The ⋯ stays on the active tab, outside the tablist
- **WHEN** a board renders in view mode at the wide or narrow tier
- **THEN** exactly one ⋯ renders, the active board's, outside the
  tablist, 1 px after the active tab and on its line; arrows, Home and
  End, Enter, Alt+arrows and the drag reorder behave as before; the
  collapse law (the measured prefix, the active tab always kept, the
  More count the total) is unchanged

#### Scenario: The compact More trigger's name holds its visible text
- **WHEN** the compact tier renders the More trigger with N boards
- **THEN** its accessible name contains "More N", closed ("open the
  dashboard tools") and open ("close the dashboard tools"), and an axe
  scan of the strip at 390 reports zero serious or critical violations

#### Scenario: The gate is clean on the board
- **WHEN** the a11y gate scans a board at 1440 light
- **THEN** `aria-required-children`, `aria-required-parent` and `list`
  report nothing on the strip, and the known list gains no entry
