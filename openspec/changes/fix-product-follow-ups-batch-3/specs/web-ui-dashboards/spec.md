# web-ui-dashboards Specification

## MODIFIED Requirements

### Requirement: Keyboard, undo, and first-fit placement in the builder
The grid editor SHALL be keyboard-operable per the a11y law: Tab
  reaches widgets (tabindex on grid items, aria geometry in the label),
  arrows move one cell, Shift+arrows resize one cell (minimum sizes per
  type, collisions denied with an announcement), Delete removes (with
  an undo toast), Enter opens the config panel, Esc deselects and never
  discards. Every move/resize/add/remove SHALL announce through a
  polite live region ("Nightly trend moved to column 9, row 4").
  Ctrl/Cmd+Z and Shift+Z drive a 50-op snapshot history over the draft
  (undo/redo work from anywhere in edit mode); Ctrl/Cmd+S saves. + Add
  widget SHALL place the new widget at the FIRST free slot large enough
  for the type's default size (not always the bottom), select it, open
  its config, scroll it into view, and play a one-shot 320ms accent
  outline pulse (skipped under reduced motion). The builder SHALL be
  split: DashboardGridEditor (grid + gestures), WidgetConfigPanel (the
  shared TorFilter with raw-RSQL text mode, the pinned-filters
  read-only line, a group-by select fed by registry keys + label kinds,
  and a Display section: x-axis labels / run label / legend, stored as
  widget.display), DashboardSettingsPanel (name, visibility, pinned +
  quick filters, auto-refresh default, set-as-project-default, delete
  with an inline confirm), WidgetPalette (a LIST of types, never a card
  grid), and a useDashboardDraft composable owning the draft + history.
  Config changes preview debounced at 400ms in place on the grid; a
  save 400 highlights the NAMED widget's panel inline (no hint copy).

  CONSUMED ESCAPE IN THE GRID EDITOR (openspec
  fix-product-follow-ups-batch-3, item 2: before this change, an Escape
  consumed in capture phase by `layers.ts` to raise `unsaved-confirm` on
  a dirty draft or to close an open layer still deselected the focused
  grid widget): `DashboardGridEditor` `onKeydown` SHALL honour
  `e.defaultPrevented` on Escape (leaving the focused widget selected
  when an earlier consumer already handled the key), and SHALL call
  `e.preventDefault()` when it deselects a selected widget on an
  unconsumed Escape (leaving Escape unprevented when no widget is
  selected).

#### Scenario: The keyboard contract
- **WHEN** a focused widget receives ArrowDown, Shift+ArrowRight,
  Delete, Enter, or Esc
- **THEN** it moves one cell, grows one column, is removed with an undo
  toast + announcement, opens its config, or deselects (respectively);
  a blocked move announces the block and mutates nothing

#### Scenario: Consumed Escape never also deselects a focused grid widget
- **WHEN** a focused selected grid widget receives an Escape whose
  `defaultPrevented` is already `true` (for example, on a dirty board
  draft where `layers.ts` raised `unsaved-confirm`, or while an overlay
  layer closed), and then receives an unconsumed Escape on a clean board
- **THEN** the consumed Escape leaves the widget selected
  (`aria-current="true"`, no `select(null)` emitted), while the
  unconsumed Escape deselects the widget and marks `defaultPrevented`
  (an unconsumed Escape with nothing selected leaves `defaultPrevented`
  false); dropping `e.defaultPrevented` or `e.preventDefault()` reds the
  unit and journey pins

#### Scenario: Undo over the draft history
- **WHEN** the caller presses Ctrl/Cmd+Z (or Shift+Z) anywhere in edit
  mode after layout or config edits
- **THEN** the last semantic operation is undone (redone), up to 50
  operations; Esc never discards the draft

#### Scenario: First-fit placement
- **WHEN** a widget type is picked from the palette
- **THEN** it lands at the first free slot fitting its default size,
  is selected with its config open, scrolls into view, and pulses once
  in the accent color
