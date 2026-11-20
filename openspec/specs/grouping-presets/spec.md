# grouping-presets Specification

## Purpose
TBD - created by archiving change fix-dashboards-grouping. Update Purpose after archive.
## Requirements

### Requirement: Grouping presets — favorites and templates

The grouping dimension picker (every surface that carries it) SHALL
offer a gallery above the field list: the viewer's FAVORITES (starred
grouping presets, personal scope) and TEMPLATES (project-scope
presets plus a built-in gallery derived from the project's live
registries — e.g. "by verdict", "by environment", "by platform +
branch" when both dimensions exist). One click on a gallery row SHALL
apply the preset's grouping (writing the surface's URL state, so an
applied preset is deep-linkable exactly like a filter favorite). The
current grouping SHALL be starrable from the popover (a name is asked
once; the preset then applies in one click forever).

Presets SHALL be stored per project with scope `personal` (owner
only) or `project` (maintainer-published), carrying the context
(testruns | dashboard), the comma-joined group keys, a favorite flag
and a position; the store SHALL follow the saved-filters pattern
(portable SQL, audited mutations).

#### Scenario: A favorite applies in one click

- **WHEN** the viewer stars the "by platform" grouping and later opens
  the picker
- **THEN** the gallery lists "by platform" under Favorites and one
  click applies it — the URL carries the group keys, the widgets/list
  re-group

#### Scenario: Built-in templates reflect the registry

- **WHEN** the project carries env.* properties and a platform
  property
- **THEN** the template gallery offers "by environment" and "by
  platform" rows (derived from the live registries, marked built-in),
  and a project without env properties offers no env template


### Requirement: Hidden properties leave the pickers, never the data

The properties settings (Labels and properties section) SHALL offer a
per-row hide control for run property keys (env.*, build.*,
executor.*, every key) and for label kinds. A hidden property SHALL
NOT appear in the filter field pickers, the filter suggest key feed,
or the grouping pickers — picker visibility only: the data stays,
queries referencing hidden keys still compile and answer, and saved
URLs referencing hidden keys still filter and group (graceful, never
an error). Inference scans SHALL preserve the hidden flag.

#### Scenario: A hidden label vanishes from both pickers

- **WHEN** a label kind is marked hidden in the properties settings
- **THEN** the TorFilter field picker and the grouping picker no
  longer list it, while a saved URL filtering on it still applies

#### Scenario: A hidden env property stays queryable

- **WHEN** `env.region` is hidden and a dashboard quick filter or URL
  references `env.region==eu`
- **THEN** the filter composes and the board answers the narrowed
  population (no 400, no silent drop)
