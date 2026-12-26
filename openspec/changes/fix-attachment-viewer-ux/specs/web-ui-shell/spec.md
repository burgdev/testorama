# web-ui-shell delta

## MODIFIED Requirements

### Requirement: The presentation ladder

Surfaces SHALL use the lowest fitting rung: peek (popover), inline
expand, pane/sheet, dialog (acting only), fullscreen (one artifact),
zen (a whole surface without app chrome). The fullscreen rung MAY be
drawn as a window over the page where the page has room for it (web-ui-reports,
"An attachment opens in a dialog where the window has room"): it stays the
fullscreen rung, URL state and for reading, and the two rules on dialogs below
are the act dialog's alone. Each rung follows the contract table in
DESIGN.md §7.5. Dialogs SHALL NOT be URL state, and SHALL NOT show
read-only content (short page help excepted). Local, visible
consequences SHALL be confirmed inline, and `window.confirm`, `alert`
and `prompt` are banned.

#### Scenario: Unsaved dialog

- **WHEN** a user presses Back in a dialog with unsaved input
- **THEN** an inline "Discard changes?" ask appears inside the dialog and nothing closes until they answer

#### Scenario: An artifact in a window

- **WHEN** a user opens an attachment at 1440 and copies the URL
- **THEN** the artifact lies in a window over the report, and the URL reopens it
