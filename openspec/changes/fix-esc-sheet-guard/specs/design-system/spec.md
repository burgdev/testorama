# design-system Specification (delta)

## ADDED Requirements

### Requirement: Esc in a filled text field clears the field

A text entry SHALL hold the first Esc only when it declares
`data-tor-esc-self` (it handles Esc itself); `TorInput` SHALL clear a
filled field on the first Esc and announce it, and an empty field's Esc
SHALL be the layer stack's. A raw filled input or a contenteditable
without the declaration SHALL pass Esc to the stack.

#### Scenario: Two Escapes from a filled field in a dialog

- **WHEN** a dialog holds a filled `TorInput` and Esc is pressed twice
- **THEN** the first clears the field and announces "Cleared" while the
  dialog stays, and the second closes the dialog and returns focus to
  the opener

#### Scenario: An undeclared entry never swallows Esc

- **WHEN** Esc is pressed in a raw filled `<input>` or a contenteditable
  without `data-tor-esc-self`
- **THEN** the top layer acts on it at once

### Requirement: The sheet guards unsaved changes on every close path

`TorSheet` SHALL accept `dirty`, `dirtyLabel` and `discard`, and WHEN
dirty SHALL interpose an ask bar (focus on Keep editing) before Esc, a
mask tap, the ← Back row, the bottom sheet's ×, and hardware Back or
Forward close it; a discard SHALL close through the path that asked
(the replayed traversal when Back crossed a URL-backed sheet).

#### Scenario: Discard over a URL-backed sheet

- **WHEN** hardware Back crosses a dirty URL-backed sheet and Discard is
  chosen
- **THEN** the sheet closes by the replayed traversal, not by a host URL
  write, and the destination is reached once

#### Scenario: The sheet opens a second time

- **WHEN** a `TorSheet` is closed and opened again
- **THEN** its content is clickable (no stale inert mark)
