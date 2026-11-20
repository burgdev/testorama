# requirements-sources Specification

## Purpose
TBD - created by archiving change add-settings-ux. Update Purpose after archive.
## Requirements

### Requirement: Traceability sources are named, multi-entry, two-plane
The single per-project extraction config row is REPLACED by a named sources list (`requirement_sources`): each source carries a name, `labelName`, `linkType` (independent toggles — empty disables that seam), `keyPattern`, `urlTemplate`, `enabled` and `position`. Source names SHALL be
unique within their plane (global or project) and duplicated names SHALL be refused with
409. Positions SHALL order the list within a plane; equal positions are legal and resolve
deterministically by (position, name). All CRUD rides the API with the full-replace patch
semantics (`name` + the four extraction fields; `enabled`/`position` optional — nil keeps
the current value).

#### Scenario: Duplicate name in one plane refuses

- **WHEN** a source named `prs` exists in the global plane and another `prs` is created there
- **THEN** the create answers 409 with rename guidance, and the second project-plane `prs` (a different namespace) still succeeds

#### Scenario: Position collisions stay deterministic

- **WHEN** two project sources both sit at position 7 (a drag-and-drop mid-flight)
- **THEN** the list orders them by (position, name) — `alpha` before `beta` — never arbitrarily

### Requirement: The global plane is the base list projects inherit

A global-plane source list SHALL exist (`/api/v1/config/requirements-sources`,
admin config scopes). The project view
(`GET /projects/{p}/requirements/sources`) SHALL list every global
source with `origin: global` (provenance) plus the project's own
sources (`origin: project`), ordered global-first then project, each
plane by (position, name) — the same order the extraction engine walks.

#### Scenario: Inheritance is visible with provenance

- **WHEN** a project with one own source reads its sources list while two global sources exist
- **THEN** the list carries three entries: the two globals first (origin `global`), then the project's own (origin `project`)



### Requirement: Projects hide or add — never modify a global

A project SHALL add its own sources freely, and its ONLY power over a
global source SHALL be hiding it for this project (and un-hiding).
PATCH or DELETE of a global source id on the project plane SHALL be
refused 409 with guidance pointing at the hide and the global plane.
Hiding SHALL be idempotent and only valid for global ids (a project
source refuses 400 — disable or delete it instead); un-hiding a
missing hide SHALL answer the honest 404. Hiding a nonexistent or
project-plane source SHALL NOT create hide rows.

#### Scenario: The never-modify rule is enforced

- **WHEN** a project-scoped caller PATCHes or DELETEs a global source id through the project routes
- **THEN** the write answers 409 with hide guidance, and the global source is byte-identical

#### Scenario: A hide of a nonexistent source 404s

- **WHEN** a hide is posted for an id that is no source at all, or for a project-plane source
- **THEN** the nonexistent id answers 404 and the project-plane id answers 400; no hide row exists



### Requirement: Default-empty — extraction never runs silently

A fresh installation SHALL seed no sources: a new project extracts
nothing until a source exists (global inherited or project-owned). The
00025 upgrade migration SHALL migrate every legacy config row to ONE
project source named `requirement` carrying the row's fields verbatim,
seed the implicit default (label + link `requirement`) as an explicit
global source ONCE — only when projects exist (fresh installs seed
nothing) — and hide that global for every project that had a config
row. The extraction seams (labels + links, reconciliation, scan notes)
SHALL behave identically across the upgrade for every project.

#### Scenario: Fresh install is default-empty

- **WHEN** the migrations apply to an empty database and a new project ingests results carrying `requirement` labels
- **THEN** no requirement is provisioned and no code link is created — the effective source list is empty

#### Scenario: Upgrade preserves single-source semantics per project

- **WHEN** a project had an explicit config row (label `story`, pattern `S(\d+)`) and ingests a result carrying both a `story=S007` and a `requirement=REQ-42` label
- **THEN** only `S007`'s key extracts (g1 rule) — the seeded global default stays dark for that project via its migration hide, exactly the pre-upgrade behavior

#### Scenario: Row-less projects inherit exactly the default

- **WHEN** a project had no config row on the legacy deployment
- **THEN** after the upgrade its effective list is exactly the seeded global `requirement` source — the same single-source world as before



### Requirement: The engine walks the effective source list

Requirement extraction at ingest SHALL read the project's EFFECTIVE
source list: enabled global sources not hidden by the project, then
the project's own enabled sources, each plane ordered by (position,
name, id). Claims from all sources union — the FIRST effective source
to claim a key owns its capture groups and URL template. A disabled
(`enabled = 0`) source SHALL be skipped entirely; a source with both
seams empty is inert. Reconciliation (present → upsert code link +
provision stub; absent → delete the code link) and scan notes keep
their existing semantics per source.

#### Scenario: Hiding a global reconciles its claims away

- **WHEN** a global source extracted a claim and the project then hides it
- **THEN** the next ingest touching that case deletes the source='code' link (the stub survives, enrichable) while manual/import links stay untouched



### Requirement: The single-config surface is a compat layer

`GET/PUT /projects/{p}/requirements/config` SHALL stay mounted for the
shipped UI: GET answers the FIRST effective source's fields — zero
config when the effective list is empty — and PUT upserts the
project-plane source named `requirement` AND hides the global
`requirement` default when present, preserving the old contract that
an explicit row IS the extraction (never row-plus-default). The
named-sources surface supersedes it.

#### Scenario: The compat PUT replaces, never adds

- **WHEN** the seeded global `requirement` default is visible for a project and the compat PUT stores a custom config
- **THEN** the project's effective extraction is exactly the PUT body — the global default is hidden in the same transaction



### Requirement: Settings export/import carries the sources world

The project-plane settings export SHALL carry the project's own
sources (`requirement_sources`, portable by name) and the hidden
global NAMES (`requirement_hidden`) — never instance ids; globals
themselves are not project data. Import SHALL upsert sources by name,
resolve hidden names against the target deployment's global plane
(unknown names warn and skip), and still accept the legacy
`requirements_config` section by mapping it to the project
`requirement` source + the default hide. A document carrying both
sections SHALL warn that sources win.

#### Scenario: The hide round-trips by name

- **WHEN** a project export with one hidden global named `base` imports into a fresh project on a deployment whose global plane has a `base`
- **THEN** the import preview counts one `requirement_hidden.add` and the applied project hides exactly that global

#### Scenario: Legacy docs still import

- **WHEN** a pre-sources export document (`requirements_config` only) imports
- **THEN** the project's `requirement` source carries the legacy fields and the global default is hidden — the 00025 mapping, re-applied
