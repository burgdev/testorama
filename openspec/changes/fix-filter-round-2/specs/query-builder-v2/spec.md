## ADDED Requirements

### Requirement: The dialog expert mode

The expand dialog SHALL hide the raw RSQL lane behind an expert-mode
switch; when enabled the lane SHALL render syntax-highlighted RSQL
(key, operator, value colored), two-way synced with the tokens.

#### Scenario: Opening the dialog

- **WHEN** the viewer opens the expand dialog
- **THEN** only the token builder shows; the RSQL lane is absent until
  the expert-mode switch is on

### Requirement: Templates combine and render as names

Applying a saved template or favorite SHALL combine with the current
query via the connector rule (never replace it), and the bar SHALL
render only the named chip with a hover tooltip carrying the template's
RSQL — never the template's raw tokens inline.

#### Scenario: A template beside an active filter

- **WHEN** a filter is active and the viewer applies a template
- **THEN** the query keeps the active filter AND the template's
  expression, joined by the connector rule, and the bar shows the
  existing tokens plus ONE named chip whose tooltip shows the
  template's RSQL

### Requirement: The filter on defects and inside a testrun

The unified filter SHALL appear on the defects surface (text-mode
shell minimum) and inside a testrun (the report results filter with
context run-results: result fields, labels, message text).

#### Scenario: Filtering results inside a testrun

- **WHEN** the viewer filters the results inside an open testrun
- **THEN** the TorFilter surface offers the run-results groups (result
  status, name, labels, message text) and the tree search's parity
  behavior is preserved

## MODIFIED Requirements

### Requirement: Named saved filters

A saved filter applied to the query SHALL render as a single named
token (bookmark glyph, name, scope glyph), with the URL keeping the
full expanded RSQL and saved-filter id annotations. The topbar mount
SHALL keep the bar vertically aligned with its row, and in-bar
interactions SHALL keep the editing overlay open (only blur-outside
or Escape collapses it); the dialog's picker SHALL stay contained
within the dialog body.

#### Scenario: A shared link outliving the filter

- **WHEN** a URL carries a filter whose saved annotation names a
  deleted or changed filter
- **THEN** the expression still applies and renders as plain tokens

#### Scenario: Interacting inside the editing overlay

- **WHEN** the overlay is open and the viewer clicks a token or the
  input
- **THEN** the overlay stays open and the picker or value step shows;
  the bar does not collapse
