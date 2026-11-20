# settings-planes Specification

## Purpose
TBD - created by archiving change add-project-properties. Update Purpose after archive.
## Requirements

### Requirement: Three settings planes with stated-source resolution
The platform SHALL store settings on three planes — global (admin runtime
settings + template vars), project (a per-project KV plus the surfaces the
requirements change started: extraction config, metrics settings, label
registry, filter groups, project vars) and user (per-principal preferences
server-side) — and every effective-settings read SHALL resolve overlapping
keys in the order user > project > global > built-in default, stating each
value's source.

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, and a global `ui.theme` settings row exists
- **THEN** the effective read answers theme from `user`, density from `project`, and a theme-less principal answers `global` — never silently merged

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401


### Requirement: Label-kind registry with ingest discovery
The platform SHALL keep a per-project label-kind registry — display name,
order, and independent usage toggles (tree grouping / metadata / filter
facet) plus a hidden kill switch — preseeded with the Allure vocabulary,
and ingest SHALL auto-register unknown label kinds as draft entries that
stay hidden from facets and group_by options until an operator confirms
them; discovery never rewrites existing rows.

#### Scenario: Draft noise control
- **WHEN** an upload carries a never-seen label kind
- **THEN** it appears in the registry as `draft` (below the fold) and is absent from group_by options and facets until confirmed

#### Scenario: Defaults never materialize
- **WHEN** an upload carries standard kinds (suite, epic, package…)
- **THEN** no registry rows are written — the code-level defaults answer until an operator edits one (the edited kind materializes as status `default`)


### Requirement: Grouped saved filters
SavedFilter SHALL carry a group and an order within the group; filter
groups SHALL be persisted and editable through the project settings
surface (rename follows the filters carrying the name, delete ungroups
them), and saved-filter suggestions SHALL report the filter's group.

#### Scenario: Rename follows
- **WHEN** a group is renamed on the settings surface
- **THEN** every saved filter carrying the old name moves with it


### Requirement: Project-scoped template variables
Template variables SHALL resolve project > global at render time (the
deployment-locked layer still wins over both); the global scope stays the
existing table with unchanged behavior, and per-project CRUD refuses
locked names.

#### Scenario: Project override with global fallback
- **WHEN** a project defines `gitlab_host` and the global scope also carries one
- **THEN** that project's run links render the project value; other projects and a deleted project var fall back to the global value


### Requirement: Versioned per-plane export and import
Each plane SHALL export as one schema-versioned JSON document; import
SHALL validate the document strictly (unknown keys, wrong plane or
unsupported schema_version refused), preview a diff of what changes and
what stays, and apply as an upsert-by-key (never deleting rows absent
from the document); the global plane is admin-only and its import skips
secret-shaped and deployment-locked names with warnings.

#### Scenario: Honest refusal
- **WHEN** an import document carries a top-level key this build does not know
- **THEN** the import refuses with 400 naming the key — no partial apply

#### Scenario: Preview never writes
- **WHEN** an import runs with apply=false
- **THEN** the response states every add/update and per-section keep counts, and nothing is written



### Requirement: Four settings planes with stated-source resolution
The platform SHALL store settings on four planes — global (admin
runtime settings + template vars), space (a per-space KV covering the
space's member projects; single-level project containers, `add-spaces`),
project (a per-project KV plus the surfaces the requirements change
started: extraction config, metrics settings, label registry, filter
groups, project vars) and user (per-principal preferences server-side)
— and every effective-settings read SHALL resolve overlapping keys in
the order user > project > space > global > built-in default, stating
each value's source. The seam SHALL treat the planes as a LIST
(extensible by design). The space plane SHALL fill only member
projects; an ungrouped project resolves user > project > global >
built-in. The space KV surface SHALL be admin-bundled (`spaces:read` /
`spaces:write`).

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, the project's space sets `default_project`, and a global `ui.theme` settings row exists
- **THEN** the effective read answers theme from `user`, density from `project`, `default_project` from `space`, and a theme-less principal answers `global` — never silently merged

#### Scenario: Ungrouped skips the space plane
- **WHEN** a project belongs to no space and the same key exists on the global plane
- **THEN** the effective read answers `global` for that key (the space plane contributes nothing)

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401
