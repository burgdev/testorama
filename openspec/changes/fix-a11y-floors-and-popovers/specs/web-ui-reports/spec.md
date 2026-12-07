## ADDED Requirements

### Requirement: The report tree's selection clears with its detail

The report tree SHALL hold no selection once the report is left with
no selected test result by any close path (the "Close selection"
button, the Overview verb, the sheet's Back, Escape or backdrop, the
honest Back's first level, or a route hash that carries no result id):
no row SHALL carry `aria-selected="true"` or the selected fill, and no
group row the ancestor tint. The tree's roving tab stop SHALL then follow its
own rule (the last-focused row, else the first root). Selecting a result
after that SHALL select it as before.

The tree's selection state (the selected result id, the selected path
and the ancestor set in `ResultsTreeSidebar.vue`) SHALL have one writer
(`select`) and SHALL follow the view's selected result id through one
prop: an id naming a leaf in a loaded level is selected (without
emitting `select` back to the view), an empty, unresolved or unloaded
id clears the three, the sidebar's plain `load()` clears through the
same seam and every level landing re-projects. Unbound (the compare
view), the sidebar keeps its click-only selection.

#### Scenario: Close selection clears the row

- **WHEN** a test is selected in the tree and "Close selection" is
  pressed
- **THEN** no tree row is `aria-selected="true"`, none wears the
  selected fill, no group row wears the ancestor tint, and the hash is
  empty

#### Scenario: Back clears the row

- **WHEN** a test is selected and browser Back returns to the empty
  hash
- **THEN** the tree holds no selection; browser Forward selects that
  row again

#### Scenario: A selection from outside the tree moves the row

- **WHEN** a test's row is selected and prev/next, a search hit or a
  defect's test row opens another result the loaded tree holds
- **THEN** that row alone is `aria-selected="true"`; a result no loaded
  leaf carries leaves the tree unselected

#### Scenario: The Overview verb and the sheet's Back clear the row

- **WHEN** a test is selected and the Overview verb is pressed, or on a
  phone the detail sheet is dismissed by its Back, Escape or the
  backdrop
- **THEN** the tree holds no selection

#### Scenario: A hand-made link with no result id selects nothing

- **WHEN** the report is opened on a hash that carries no result id
- **THEN** no tree row is selected

#### Scenario: Selecting again works

- **WHEN** the selection was cleared and a leaf is selected again
- **THEN** that leaf alone is `aria-selected="true"`, its ancestors wear
  the ancestor tint, and the detail opens

### Requirement: The traceback viewer's controls meet the coarse floor

On a coarse pointer the traceback viewer's own controls SHALL have a
hit area of at least 44 px in each direction, drawn by the button
element itself: the vendored viewer's copy, download, fullscreen and
syntax buttons (`TracebackView.vue`; the block variant's copy, download
and fullscreen sit on the error-block title, `ResultErrorBlock.vue`),
and the Wrap toggle. Their visual size SHALL be unchanged, and on a fine
pointer nothing SHALL change.

#### Scenario: A tap beside a vendored button reaches it

- **WHEN** the traceback viewer renders at 390 with touch on and the
  reader taps the extended area beside its download button
- **THEN** the download runs; the button still paints at its 24 px size

#### Scenario: Desktop is untouched

- **WHEN** the traceback viewer renders at 1440 with a fine pointer
- **THEN** the controls keep their boxes and their visual baseline
  passes
