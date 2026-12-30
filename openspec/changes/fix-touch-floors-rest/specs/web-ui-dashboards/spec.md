## MODIFIED Requirements

### Requirement: Edit mode is visible
The dashboard builder SHALL paint the snap lattice behind the widgets in
edit mode (lane and line tokens, neutral or accent, fading in over
200ms, always ≥6 spare rows below the last widget), every widget SHALL
carry an always-on edit bar (grip + title + Configure / Duplicate /
Remove; the bar is the drag handle); under a coarse pointer the three
verbs stand behind one, per "A tile in the editor shows one verb under a
finger", resize grips SHALL be visible
(corner grip plus right/bottom edge strips), and the drag/resize
placeholder SHALL read as a drop target carrying a live size badge in
grid units.

#### Scenario: The grid reads as a snap target
- **WHEN** edit mode opens
- **THEN** the lattice, per-widget chrome, and resize grips are visible
  without hover, the drop target is styled with the target tokens, and a
  size badge tracks the gesture in grid units (e.g. 8 × 5)

## ADDED Requirements

### Requirement: Every control of a board answers a finger over 44 px

Under `@media (pointer: coarse)` every control of the dashboards SHALL answer a tap over at
least 44 px of height, and one without visible text over 44 px of width too, at rest and with
its sheets, menus, popovers and questions open: the tab strip (a tab's menu, the pin,
Auto-refresh, Fullscreen, Edit, More), the More sheet and menu with Manage dashboards,
Manage (a board's row menu, the templates, the new popover, the delete question), the filter
bar (Filter, Time range, Reset, a variable, Apply, the time presets, the ad-hoc group and its
verbs), the bare header's icons, the zen and focus views' exits, the empty board's verb, and
the editor (Refresh data, Cancel, Save, Dashboard settings, Add widget, the palette, the
settings panel's verbs, a checkbox's line in the config panel). A sheet SHALL open clear of
its own trigger's band. A menu's own trigger, while its menu is open, is a control under an
open layer: the menu opens where the engine places it, and the trigger answers 44 the moment
the menu closes. The board's filter row SHALL stand 44 instead of 32 under a coarse
pointer, and all under it 12 px lower; Manage SHALL keep its height. With a fine pointer no
box and no baseline SHALL change.

#### Scenario: A board and its sheets under a finger

- **WHEN** a board renders at 390, 820 and 1024 with touch on, at rest, with the More sheet,
  a tab's menu, the refresh menu, the Filter, Time range and ad-hoc sheets, the widget menu,
  zen, focus and the empty board
- **THEN** every control's hit area spans at least 44 px tall (44 wide where it is
  icon-only), no point of a control's paint answers another, the Filter and Time range chips
  answer 44 with their sheet open, and a tap 1 px inside the band of Auto-refresh, Edit,
  Manage dashboards and Apply does what a tap at the centre does; on the tip 205 of their
  readings were short and the chips 42 at 390; at 1440 with a mouse no box differs

#### Scenario: Manage under a finger

- **WHEN** Manage renders at 390 and 820 with touch on, with the new popover and the delete
  question open
- **THEN** every row's menu stands 44 wide, a template answers 44 tall with 18 px between
  the lines, Cancel, Create, Delete and Keep answer 44 tall, and the page keeps its height;
  on the tip the menu was 26 by 26 and the templates 26 tall

### Requirement: A tile in the editor shows one verb under a finger

Under `@media (pointer: coarse)` a tile in the board's editor SHALL show ONE icon verb in its
bar, 44 by 44 at the bar's right end, named "Actions for" and the widget's title; its menu
SHALL hold Configure, Duplicate and Remove, with the words and the effects they have today,
and Configure's test id. The bar SHALL stand 44 tall instead of 32 and the tile SHALL keep
its size. The top resize handle SHALL stop short of the verb. Both forms SHALL be in the
markup and the pointer SHALL pick one, the other `display: none`, so no reader hears both.
With a fine pointer the three verbs SHALL stand as today, 24 by 24 and 2 px apart.

#### Scenario: A tile's bar under a finger

- **WHEN** the editor renders at 820 and 1024 with touch on
- **THEN** each tile's bar shows one verb whose name holds the widget's title, its box is 44
  by 44, the menu's three rows do what the three verbs do, and a drag that starts on the bar
  beside the verb moves the tile; on the tip the three verbs stood 24 by 24, 2 px apart, in a
  bar of 32

#### Scenario: A tile's bar with a mouse

- **WHEN** the editor renders at 1440 and 820 with a fine pointer
- **THEN** the three verbs Configure, Duplicate and Remove are drawn as today, the one verb
  is in the markup and not in the accessibility tree, and no box differs from the tip
