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
full expanded RSQL and saved-filter id annotations.

#### Scenario: A shared link outliving the filter

- **WHEN** a URL carries a filter whose saved annotation names a
  deleted or changed filter
- **THEN** the expression still applies and renders as plain tokens

### Requirement: Quick favorite chips

The testruns, cases, and dashboard surfaces SHALL offer quick
favorite chips outside the filter input, capped at six visible with a
searchable overflow, and two favorites referencing the same key set
SHALL combine with or.

#### Scenario: Linux and Windows

- **WHEN** the viewer presses the Linux chip and then the Windows
  chip, both filtering on the platform field
- **THEN** the query joins them with or, visible as a connector

