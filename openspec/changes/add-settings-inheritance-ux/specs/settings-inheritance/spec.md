# Changes: settings-inheritance capability

## ADDED Requirements

### Requirement: Selectable at every level

The settings plane SHALL offer every inheritable setting for explicit
selection at each level it can apply (project, space, global). WHEN an
inheritable setting renders at project level THEN an explicit selector
SHALL offer "inherit from space" (the default, unset), "inherit from
global" (pinned, explicit: the row beats the space plane), and "manual
value", each with an effective-value preview naming the winning layer;
a space-level selector SHALL offer "inherit from global" and "manual";
the global level SHALL render a plain editor. Selecting "manual" SHALL
show the value editor immediately (no unlock-then-edit two-step), and
inheritance SHALL carry a link icon (never an eye).

#### Scenario: Project row pinned past the space

- **WHEN** a project in a space with a set space value picks "inherit from global"
- **THEN** the effective preview names the global layer's value as the winner, and the space value does not apply

#### Scenario: Manual is one click

- **WHEN** the selector sits on inherit and the user picks "manual"
- **THEN** the editor for the value renders immediately with the last-known draft seeded

### Requirement: Resolved reads for every viewer

WHEN a maintainer opens settings THEN the resolved chain (default /
global / space / project, and the user level for preference-kind keys
only) SHALL be readable at project-read access, and every write SHALL
be validated against the server registry. The chain preview SHALL list
every layer's would-be value with the winner marked, and the preview
SHALL derive from that data (never a hardcoded fallback).

#### Scenario: Reader sees the provenance

- **WHEN** a project-read principal opens a project's settings
- **THEN** every inheritable row states the layer that currently answers and the value it contributes

### Requirement: Every key has a consumer

WHEN the change archives THEN no inheritable setting SHALL exist
without a real consuming feature, and default-group-by SHALL have
exactly one store. A key whose consumer does not exist SHALL be
dropped from the settings surfaces rather than rendered as a dead
control.

#### Scenario: Dead key retired

- **WHEN** a KV key has no consumer outside the settings page (verified: theme, density, table_columns, default_project)
- **THEN** the key's editor rows are removed from every settings surface (web: landed; server registry cleanup rides the API slices)
