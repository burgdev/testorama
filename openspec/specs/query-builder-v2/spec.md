# query-builder-v2 Specification

## Purpose
TBD - created by archiving change fix-filter-unification. Update Purpose after archive.
## Requirements

### Requirement: One filter component, every surface

The web SPA SHALL provide one filter component (TorFilter) used by
every filterable surface, with a context prop selecting which field
groups apply per surface, and SHALL NOT infer context from the route.

#### Scenario: Inside a testrun

- **WHEN** the filter renders in a single-testrun results context
- **THEN** only the context-appropriate groups (result fields, text,
  labels) are offered; constant-per-run groups (properties, run
  fields, status) are hidden

#### Scenario: Settings-defined fields only

- **WHEN** the field picker lists env, label, build, or executor keys
- **THEN** only keys registered in project settings (property_keys,
  label_kinds) are offered; unregistered keys typed raw render with a
  warning glyph and are never offered


### Requirement: The one-height token law

Every inline item in the filter bar SHALL render at exactly the token
height (24px) and the bar at the control height (32px), enforced by a
component test across both themes and the composed-report scope.

#### Scenario: The and/or connector

- **WHEN** an and/or connector renders beside field and value chips
- **THEN** its height equals every other token (no line-box drift,
  app font, no italic)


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


### Requirement: Quick favorite chips

The testruns, cases, and dashboard surfaces SHALL offer quick
favorite chips outside the filter input, capped at six visible with a
searchable overflow, and two favorites referencing the same key set
SHALL combine with or.

#### Scenario: Linux and Windows

- **WHEN** the viewer presses the Linux chip and then the Windows
  chip, both filtering on the platform field
- **THEN** the query joins them with or, visible as a connector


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
