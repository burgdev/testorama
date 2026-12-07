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
(`select`) and SHALL be cleared through one seam that the view's
`clearSelection` and the hash watcher's no-result branch both reach.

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
element itself: the copy, download, fullscreen and syntax buttons of
the vendored viewer, and the Wrap toggle, in `TracebackView.vue`. Their
visual size SHALL be unchanged, and on a fine pointer nothing SHALL
change.

#### Scenario: A tap beside a vendored button reaches it

- **WHEN** the traceback viewer renders at 390 with touch on and the
  reader taps the extended area beside its download button
- **THEN** the download runs; the button still paints at its 24 px size

#### Scenario: Desktop is untouched

- **WHEN** the traceback viewer renders at 1440 with a fine pointer
- **THEN** the controls keep their boxes and their visual baseline
  passes
