## ADDED Requirements

### Requirement: The board's popovers ride the one popover engine

The board's popovers SHALL render through `ui/TorPopover`, each with a
`label`, and SHALL inherit the popover keyboard contract: the More
popover (`DashboardTabs.vue`), a variable's values, the ad hoc filter
and the time range (`DashboardFilterBar.vue`), the widget palette
(`WidgetPalette.vue`) and New dashboard (`DashboardNewPopover.vue`). Their
content, testids and behaviour SHALL be unchanged. The compact tier's
More sheet is not a popover and SHALL NOT change.

#### Scenario: The More popover answers the keyboard

- **WHEN** the board's More trigger is pressed by Enter
- **THEN** the popover opens with focus in its panel; Escape closes it
  and returns focus to the trigger; Tab from the panel's last control
  closes it and lands on the next control after the trigger; a widget's
  ⋯ trigger taking focus closes it, leaving that menu the one popover
  open

#### Scenario: A variable's values load when its popover opens

- **WHEN** a variable chip's popover opens
- **THEN** its values are fetched and listed as before; a pick applies
  as before

#### Scenario: New dashboard's nested select keeps the popover open

- **WHEN** the New dashboard popover is open and an option is chosen in
  its select (whose menu Naive renders outside the panel)
- **THEN** the popover stays open and the choice is applied

### Requirement: The builder's items are named widget groups

Each item of the builder grid (`DashboardGridEditor.vue`) SHALL carry
`role="group"` and `aria-roledescription="widget"`. Its accessible name
SHALL hold the widget's title and its geometry (column, row, size). The
selected item alone SHALL carry `aria-current="true"`. No item SHALL be
a `gridcell` or carry `aria-selected`. The keyboard contract (arrows
move, Shift+arrows resize, Delete removes, Enter opens the config,
Escape deselects and never discards) and the live-region announcements
SHALL be unchanged.

#### Scenario: The builder is axe-clean and announced

- **WHEN** the builder renders in edit mode at 1440
- **THEN** an axe scan reports no `aria-required-parent`, each item is a
  named widget group with its title and geometry, and only the selected
  item carries `aria-current`

#### Scenario: The keyboard contract holds

- **WHEN** a focused item receives ArrowDown, Shift+ArrowRight, Delete,
  Enter or Escape
- **THEN** it moves one cell, grows one column, is removed, opens its
  config, or deselects, each announced as before
