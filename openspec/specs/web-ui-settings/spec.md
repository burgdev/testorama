# web-ui-settings Specification

## Purpose

The settings system: the deployment, project and user planes with stated-source resolution, the traceability sources, and the settings-backed template engine for links.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `requirements-sources` — 7 requirements — traceability sources, named, multi-entry, two-plane
- `settings-planes` — 6 requirements — the settings planes, label registry, template variables, export/import
- `link-templates` — 2 requirements — the settings-backed link template engine — secondary: the scheme allowlist is a security law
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

THE MEMBERSHIP IS THE GROUP's NAME (openspec
fix-filter-group-membership-persist: the Settings' Filter groups section wrote
it as a scope group and it never persisted). The Settings' Filter groups
section SHALL assign a saved filter to a filter group by writing the
group's name (`group`) and read the membership off the same field,
never off the scope group (`groupId`, auth-tenancy "Saved-filter scoping
and per-viewer favorites"); the member chip SHALL be the server's stored
row, never a local guess, and a success note SHALL be spoken only when
the write's answer carries the membership asked for: the group's name
after an assign, a row carrying no group after an unassign (an answer
carrying no row speaks the error). A filter whose group names
no filter group SHALL stay reachable in the ungrouped list. The chip's
remove is an icon-only square trigger: its hit area SHALL stand at least
24 by 24 on a fine pointer and 44 by 44 under a coarse pointer by the
house's floor (STYLEGUIDE "A11y floors"), and the group row and its chip
lines SHALL stand far enough apart that no later row or line eats that
extension.
THE ROW's OWN THREE VERBS ARE ONE UNIT (openspec fix-narrow-tier-overflow:
at 390 the row split them across two lines and they hit 24 by 24). The
group row SHALL hold its three icon verbs (Move up, Move down, Delete
group) in one container that carries the row's right alignment by its
own auto margin, so the three wrap onto a line together or stand
together, never split; under a coarse pointer each SHALL stand 44 by 44
by its own box (design-system, "The coarse-pointer floor reaches the
named sites"); on a fine pointer each keeps its 24 by 24 box.

EDIT RIGHTS GATE GROUP ASSIGNMENT IN THE EDITOR (openspec
fix-product-follow-ups-batch-3, item 5: the Ungrouped assign select was
rendered for shared filters a non-maintainer could not edit, leading to
a doomed 403 on pick, and the web `SavedFilter` type lacked `groupId`
and `owner`). The web `SavedFilter` type (`web/src/api/types.ts`) SHALL
declare optional `groupId` and `owner` fields matching the Go and
OpenAPI schemas. `FilterGroupsEditor` SHALL determine per-filter edit
rights mirroring `auth-tenancy`'s `FilterViewer.edits` (admin and
none-mode anonymous edit all; `scope === 'personal'` is editable by its
owner matching `myActor`; `group`, `project`, or omitted scope requires
`canMaintainProject`; an absent/unloaded auth profile fails closed). The
editor SHALL render the Ungrouped assign select (`NSelect`) and the
member chip's remove trigger (`member-x`) ONLY for filters the viewer
can edit; non-editable ungrouped filters SHALL render a quiet read-only
caption ("Maintainer role required") with no select, and non-editable
member chips SHALL render without a remove trigger.

#### Scenario: Rename follows
- **WHEN** a group is renamed on the settings surface
- **THEN** every saved filter carrying the old name moves with it

#### Scenario: The membership persists through the Settings surface
- **WHEN** a viewer who may edit a saved filter picks a filter group for it in the Settings' Filter groups section, then reloads the page
- **THEN** the filter lists among that group's filters on a member chip and has left the ungrouped list, with its scope as it was; removing the chip clears the name and returns the filter to the ungrouped list after a reload; on the tip the write answers 200 and the filter returns to the ungrouped list after the reload

#### Scenario: A write that stored no membership speaks no success
- **WHEN** an assignment's write is answered without the membership, an unassign's write is answered with the group still on the row, or either is refused
- **THEN** no chip is painted or removed, the filter stays where it was and the note is an error; on the tip the assign paints the chip and both notes speak success whatever the answer

#### Scenario: The chip's remove at the phone tier
- **WHEN** the Settings' Filter groups section holds member chips at 390 with touch, one group's chips wrapping onto a second line among them
- **THEN** each chip's remove hits at least 44 by 44 (walked from its centre while the hit stays inside it), on the wrapped lines too, each group row stands at least 44 tall, and a real tap just inside the remove's edge removes the membership; at 1440 with a mouse each remove hits at least 24 by 24 and the chip's painted box is as written; on the tip the remove hits 12 by 15

#### Scenario: The group row's verbs at the phone tier

- **WHEN** the Settings' Filter groups section holds groups of one, two, three and five members at 390 with touch on
- **THEN** every row shows its three verbs on one line, right-aligned, each hit at least 44 by 44, and the row's height grows only by the verbs' line (measured: 148 to 168 for five and three members, 72 to 124 for two, 73 to 92 for one); on the tip the one-member row with a wide chip put Delete alone on a second line and every verb hit 24 by 24

#### Scenario: Non-editable filters offer no Ungrouped select or chip remove

- **WHEN** a developer without `project-settings:write` opens the Settings' Filter groups section holding their own `personal` filter alongside a `project` filter and a `group` filter (both ungrouped and assigned to a display group), or when the auth profile is absent
- **THEN** the developer sees the Ungrouped assign select and chip remove ONLY on their own `personal` filter, sees the read-only caption ("Maintainer role required") with no select on the ungrouped `project` and `group` filters, and sees no remove button on shared member chips; a maintainer or admin sees selects and remove buttons on all editable filters (a foreign `personal` filter stays read-only to a non-admin maintainer), and an absent auth profile fails closed; dropping the `canEditFilter` gate exposes the doomed select on shared filters and reds the pin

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
the order user > project > space > org > built-in default, stating
each value's source as `user`, `project`, `space`, `org` or `default` (the
instance's rows stand outside the list). The seam SHALL treat the planes as a LIST
(extensible by design). The space plane SHALL fill only member
projects; an ungrouped project resolves user > project > org >
built-in. The space KV surface SHALL be admin-bundled (`spaces:read` /
`spaces:write`). The project plane also carries the project's repository (its
address and provider) on the project row itself, outside the KV: it is
the project's identity and never resolves through the ladder.

THE CASE VERSION LABEL RIDES BESIDE THE LIST (openspec effective-version-label).
The project's effective-settings read (`GET /projects/{p}/settings/effective`)
SHALL carry a top-level field `caseVersionLabel` beside `data`, always present,
with exactly two members: `value` and `source`. It SHALL be the answer of the
resolver that tags the manual revisions (the project's `cases.version_label`,
else the instance's, else off), so a user, space or org row of that name never
answers. `source` SHALL be `project`, `global` or `default`; `value` SHALL be
the parsed key (`label:<kind>` or `property:<key>`), `""` for off, or `null`
where the instance row that applies parses to a key and is flagged secret. A stored value that is
no valid key SHALL read as off, on either plane, a flagged row alike. The label SHALL NOT join
`data`, whose entries, order and shape stay as they are.

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, the project's space sets `default_project`, and the principal's org stores a `ui.theme` row
- **THEN** the effective read answers theme from `user`, density from `project`, `default_project` from `space`, and a theme-less principal answers `org` — never silently merged

#### Scenario: Ungrouped skips the space plane
- **WHEN** a project belongs to no space and the same key exists on the org plane
- **THEN** the effective read answers `org` for that key (the space plane contributes nothing)

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401

#### Scenario: The repository is not a KV key
- **WHEN** a project with a repository has its effective settings read and its settings listed, exported and imported
- **THEN** no `repo` key appears in either (the repository rides the project row; the export and import documents are unchanged)

#### Scenario: The inherited version label
- **WHEN** the instance stores `label:version`, plain or JSON-quoted, and the project stores no value
- **THEN** the effective read carries `caseVersionLabel` with value `label:version` and source `global`, and a manual revision written next is tagged from that label; with no row on either plane it carries `""` and `default`

#### Scenario: The project's own version label
- **WHEN** the project stores `property:build.version`, or the empty value, over an instance label
- **THEN** the field carries that value, or `""`, with source `project`; with the empty value taken as unset the pin fails

#### Scenario: A plane the label does not ask
- **WHEN** the caller's preferences or the project's space hold a row named `cases.version_label`
- **THEN** the field does not move; with the key resolved over the list's planes the pin fails

#### Scenario: The list is unchanged
- **WHEN** the version label is stored on the instance and in the project
- **THEN** `data` holds the entries it held before, in the same order, and none for the label

### Requirement: Template engine with settings-backed variables
The platform SHALL render `{ns.key}` templates over test run context with locked-vs-editable
variable origins and an allowlisted env namespace, reporting unresolvable placeholders at
save time, and SHALL expose configurable link templates whose rendered URLs surface on
test runs and reports.

#### Scenario: Commit link from properties
- **WHEN** a test run carries props.git_hash and a template https://git/{var.gitlab_host}/{props.project}/-/commit/{props.git_hash} is configured
- **THEN** test run detail and the report links block show the rendered URL; a test run without git_hash shows no broken link (optional placeholder)

#### Scenario: Locked variable wins
- **WHEN** gitlab_host is set both in TESTORAMA_VARS_FILE and via the API
- **THEN** templates render the locked value and the API reports the entry locked: true, refusing API overwrite

#### Scenario: Secrets never template
- **WHEN** TESTORAMA_TEMPLATE_ENV includes a secret-shaped name
- **THEN** it is refused from the {env.*} context regardless of the allowlist

#### Scenario: One links.yaml, two surfaces
- **WHEN** links.yaml carries run links (scope run) alongside triage prefill templates (scope test or defect)
- **THEN** each surface skips the other's entries and both keep working from the same file

#### Scenario: Issue templates share the engine
- **WHEN** the tracker-integrations change ports prefill/issue templates onto the shared engine
- **THEN** the engine is the single substitution surface (namespaces, filters, save-time validation); until then the triage prefill surface keeps its minimal substitution and is unaffected by run-link configuration

#### Scenario: Repository links from the project's setting
- **WHEN** a project carries a repository (`url`, `provider: gitlab`) and a test run in it carries the properties `git.commit`, `git.branch` and `git.merge_request`, with no template configured anywhere
- **THEN** the test run detail and the report links block carry three more links after every template link: `commit` (label `Commit`) at `<url>/-/commit/<sha>`, `branch` (label `Branch`) at `<url>/-/tree/<branch>` and `merge_request` (label `Merge request`) at `<url>/-/merge_requests/<id>`, each with a `value` holding the run's own value; with provider `github` the three read `<url>/commit/<sha>`, `<url>/tree/<branch>` and `<url>/pull/<id>`, and the third label reads `Pull request`

#### Scenario: The setting is the only source of the address
- **WHEN** a test run carries a property naming a repository address (for example `repo_url` or `CI_PROJECT_URL`) while its project has a repository set, or none
- **THEN** no link is built from the run's property: the address and the provider come from the project row alone (a run supplies the commit, the branch and the merge-request id, never the host), so an uploader cannot choose where a reader's links point

#### Scenario: A run with a missing or malformed value shows no broken link
- **WHEN** the project has a repository and the run carries no `git.commit`, or one that is not 7 to 64 hex digits; a branch that fails the ref-name grammar (a `..` segment, a leading dash, a space, a control character, over 255 bytes); or a merge-request id that is not 1 to 12 digits
- **THEN** that link is omitted and the others still render; the commit sha falls back, in order, to `git_sha`, `GIT_SHA`, `GITHUB_SHA`, `CI_COMMIT_SHA` (the ci-feedback plugin's published table), while the branch and the merge-request id read their `git.*` property only

#### Scenario: A template of the same name wins
- **WHEN** the deployment's run-link templates (links.yaml or the API layer) carry a link named `commit`, `branch` or `merge_request` and the project also has a repository
- **THEN** that name renders once, the template's; the setting never duplicates or overrides what the deployment wrote by hand

#### Scenario: The setting's link equals the template's
- **WHEN** one run is rendered through the setting and through an API link template `<url>/-/commit/{props.git.commit}`
- **THEN** the two commit URLs are byte-identical (one engine, one encoding) and both pass the same render-side scheme gate

### Requirement: Link scheme allowlist
When a link template is saved, the server SHALL accept it only if its
literal prefix (before the first variable) is a URL with an `http`,
`https` or `mailto` scheme. When a template is rendered, the server
SHALL drop any resulting link whose scheme is outside that allowlist,
after variable substitution. A variable value therefore cannot turn a
link into `javascript:`/`data:`. Links that are already stored and
fail the rule SHALL be reported by `testorama doctor` (or an
equivalent admin check) and rendered as text.

#### Scenario: Script scheme on save
- **WHEN** an admin saves the template `javascript:alert(1)`
- **THEN** the API responds 400 naming the disallowed scheme

#### Scenario: Scheme injected through a variable
- **WHEN** the template `{props.link}` renders with
  `props.link = "javascript:alert(1)"`
- **THEN** the rendered link is omitted, and the value is available
  only as text

### Requirement: The fifth window in the policy vocabulary

The fingerprint policy vocabulary SHALL accept `assertion_strict`
as a primary-role builtin window on every validation surface — the
enabled[] active set, the primary/match_type selectors, and the
same-layer coherence law — identically on the triage parse and the
settings KV write plane (the mirrored-vocabulary law: the two
planes move in one change).

#### Scenario: enabled[] carries the fifth window

- **WHEN** a policy layer spells enabled: ["top", "bottom",
  "assertion_strict"]
- **THEN** the write validates (the accepted-list error text names
  all five windows and the async families) and the resolver lands
  the entry in the active windows, seeding its facts per the
  active-set ruling

#### Scenario: The coherence law covers it

- **WHEN** a layer spells primary: "assertion_strict" beside an
  enabled[] list that omits it
- **THEN** the write is the honest 400 (the primary needs itself
  active — the same-layer coherence law's mirror on both planes);
  across layers the resolver extends storage so matching's needs
  never fall out of the active set

#### Scenario: suggest and fallback refuse it

- **WHEN** a layer spells assertion_strict in suggest[] or as the
  fallback
- **THEN** the write is refused — suggest entries are routing hints
  (message or async names only) and the fallback must be a
  hole-free stored fact family (the four windows)

#### Scenario: The legacy dialect spells it too

- **WHEN** a layer spells match_type: "assertion_strict"
- **THEN** it validates and parses into the detection structure's
  primary 1:1 (the dialect law unchanged — one layer, one spelling)

### Requirement: The policy editor lists registered plugin types with their state

The detection policy editor SHALL offer every registered plugin type (whatever its state) from the candidates read in the per-role chains (matching type: primary-role types; suggestions: suggest-role types with their declared confidence; active types: all), SHALL render each row's state (`running`, `starting`, `down`, `disabled`, `conflict`, `unavailable`) and its `warning` text as untrusted escaped text, SHALL never offer a plugin type as the fallback, and SHALL keep the typed "Add a plugin type" entry for names no loaded plugin owns, labelled unregistered.

#### Scenario: A running plugin type is selectable

- **WHEN** the candidates list `plugin:failing-file` running with role primary
- **THEN** the matching type select offers it and the active types list shows it with a running state

#### Scenario: A disabled plugin type is honest

- **WHEN** a stored policy enables a plugin type whose plugin is disabled
- **THEN** the row shows the disabled state and the note that matching uses the built-in fallback

#### Scenario: A suggest-role plugin type joins the ordered list

- **WHEN** a plugin type has role suggest and confidence medium
- **THEN** it can be added to the suggestions list, moved up and down, and shows its confidence

#### Scenario: A warning is text

- **WHEN** a plugin's warning contains angle brackets
- **THEN** it renders literally as text, never as markup

#### Scenario: A type nobody owns

- **WHEN** the policy names `plugin:gone` and no loaded plugin owns it
- **THEN** the row reads unregistered, remains removable, and the form still saves

### Requirement: The editor states that custom patterns run first

The detection policy editor SHALL show a read-only tier-0 note from the candidates read's `tier0` object, stating that the project's active custom patterns run before this chain and outrank it, with the active count, and SHALL NOT offer a custom pattern as a policy type.

#### Scenario: The note with patterns

- **WHEN** the project has three active custom patterns
- **THEN** the note says custom patterns run first and names the count three

#### Scenario: The note with none

- **WHEN** the project has no active custom patterns
- **THEN** the note is hidden or reads zero, and no layout shift occurs on load

### Requirement: An inherited value states its plugin types' state

The detection policy editor SHALL render, for every plugin type in a field's inherited (effective) value while that field is on Inherit, the same state chip as the Manual rows, the state's note in that field's context when the state is not running, and the plugin's warning for an enabled type, all read-only with no tick, reorder or remove controls, and SHALL resolve them from the same candidates read (unresolved while it is pending or failed, unregistered once it is in without the type).

#### Scenario: A space policy names a disabled plugin

- **WHEN** the project inherits a matching type `plugin:failing-file` from its space and that plugin is disabled
- **THEN** the inherited value shows the Disabled chip and the note that matching uses the built-in fallback, with no control to change it

#### Scenario: An inherited running type stays quiet

- **WHEN** the project inherits an active types list naming a running plugin type with no warning
- **THEN** the inherited value shows the Running chip and no note

#### Scenario: Inherited before the read answers

- **WHEN** the candidates read is pending or failed and the inherited value names a plugin type
- **THEN** the type reads unresolved, never unregistered

### Requirement: The JS-off note speaks only of JS types

When JS detectors are switched off on the server, the detection policy editor SHALL word its note so that it claims only that ticked JS detector types are idle, and SHALL NOT claim that every ticked type is idle while a plugin type is ticked.

#### Scenario: A plugin type is ticked while JS detectors are off

- **WHEN** JS detectors are off on the server and the policy ticks a running plugin type
- **THEN** the note says that ticked JS detector types are saved but do not run until an operator turns them on, and says nothing that denies the plugin type runs

### Requirement: Settings and Preferences name the page in the h1

Settings and Preferences SHALL render the PAGE name as the h1 through
`TorPageHeader` ("Settings", "Preferences"), full width, above the
scope switch (Settings only) and the sub-nav (openspec
add-ui-page-anatomy, D11's header half). Each topic's heading SHALL be a
level-2 header (`TorPaneHeader` `level="2"`: an h2 at
`--tor-text-md`/600, its sentence under it), visibly above the
sub-sections, which SHALL be `TorSection` (a sentence-case h3):
Settings' h3s as they are, and Preferences' row-group headings (today
`h2` at md/600) by a heading swap only, the rows keeping their grammar,
rendered in the topic column. The row grammar SHALL stay Preferences' (label
and hint on the left, control on the right, a rule between rows) and
Settings' rows SHALL NOT be re-skinned onto it in this change; THE SAVE
MODEL of Settings SHALL be autosave (the owner's ruling of 2026-12-02,
verbatim "Autosave"): every change persisting at once as Preferences
does, no pending state and no Save button over a section's standing
settings (the law governs those; a form opened by an explicit act,
Add, Edit, Rename or an upload, that commits one entity whole keeps
its labelled commit, as Preferences' API key entry does); a text
field commits on change (blur or Enter), never per keystroke, and a
value that fails the client's check is never written (the error
shows at the field and the last saved value stands), as a write the
server refuses shows its error at the field and keeps the user's
text; the section drafts task 4.F names are converted red-first:
every spec asserts the write on commit and that the Save, dirty and
Discard testids are gone, and fails on today's tree before the edit.

#### Scenario: Preferences names the page

- **WHEN** Preferences renders the Appearance topic after its lane
- **THEN** the h1 reads "Preferences" at the page-title rule, the
  sub-nav and "Appearance" sit below it, "Appearance" as a level-2
  header above its `TorSection` row groups, and the rows keep their
  grammar and autosave

#### Scenario: Settings keeps its placement

- **WHEN** Settings renders a scope after its lane
- **THEN** the h1 reads "Settings" above the scope switch and the
  sub-nav as today, the topics are level-2 headers over `TorSection`
  sub-sections, and each section saves on every change (autosave)

#### Scenario: The two read alike at the top

- **WHEN** settings-1 and settings-2 render side by side after lane F
- **THEN** both pages' titles sit at the same y and read the page
  name, and the topic headings sit at the same y in both, visibly
  above the row-group labels

### Requirement: The tokens section says it needs sign-in

The preferences' tokens section (`/preferences/tokens`) SHALL render a
one-line note under auth mode none saying that changing the appearance
needs a signed-in session, in the page's own voice, and SHALL NOT change
the section's controls.

#### Scenario: The tokens section under auth none

- **WHEN** an anonymous reader opens `/preferences/tokens` on a server whose auth mode is none
- **THEN** the section renders its controls with a one-line note that changing the appearance needs sign-in, and the note is absent under any other auth mode

### Requirement: The import file input is named and leaves the Tab order

The settings export/import card (`ExportImportCard.vue`) SHALL, at
every mount (Server at the global scope, General at the project
scope, Preferences › Connection & data), give its hidden file input the
accessible name "Import <plane> settings file" and SHALL take it out of
the Tab order. The visible "Import…" button SHALL stay the one keyboard
and pointer path to the file picker.

#### Scenario: One stop for the keyboard

- **WHEN** a keyboard user tabs through Settings › General to the
  import control and presses it
- **THEN** the Tab order holds the "Import…" button and not the file
  input, pressing the button opens the file picker, and the import
  preview flow runs as before

#### Scenario: The input is named for assistive technology

- **WHEN** the card renders
- **THEN** the file input's accessible name is "Import <plane> settings
  file", and an axe scan of General at the project scope and of
  Server at the global scope reports no `label` violation

### Requirement: The auto-create setting's chosen row reads its hint at the secondary tier

The auto-create setting's hint SHALL read `--color-text-secondary` on
the chosen row (`.auto-row.on` in the milestone sources card's
auto-create setting, `MilestoneSourcesCard.vue`: the accent fill, at
rest while the setting holds that value), on a row under the pointer
(`.auto-row:hover`: the control-hover fill, a hover part of the
step-up rule, the master's ruling beside the law) and
`--color-text-muted` on a
plain row: the muted-on-fill law (design-system's L21) applied where
its landed scanner cannot see (the row's fill arrives through a
`:class` binding). The plain rule SHALL keep the muted token, and the
step-up SHALL name the token and never a literal.

#### Scenario: The chosen option's hint

- **WHEN** the card renders the auto-create setting with a value set,
  in either theme
- **THEN** the chosen option's hint reads `--color-text-secondary`
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light) and the other
  options' hints keep the muted token (`rgb(162, 175, 174)` dark,
  `rgb(89, 100, 99)` light); the hint measures at least 4.5:1 in both
  themes on the accent fill over the card's primary surface (7.75:1
  dark and 6.69:1 light by the gate's unrounded math), where the muted
  tier read 6.24:1 and 4.98:1 before this change

#### Scenario: The gate measures the hint and reads the source law

- **WHEN** the contrast gate's walk runs with the chosen row's hint
  among its sites
- **THEN** it measures at least 4.5:1 in both themes and is not
  skipped; the source law finds `.auto-row.on .auto-hint` and
  `.auto-row:hover .auto-hint` naming
  `--color-text-secondary` and never a literal, and `.auto-hint` still
  naming the muted token; with the step-up dropped its source-law pin
  fails while its number reads the muted tier at 4.98:1 and up (on the
  accent fill the source law is the gate, not the number)

### Requirement: The detection policy row's id prefix steps under the pointer

The detection policy row's id prefix SHALL step to
`--color-text-secondary` under the pointer: in
`DetectionPolicyActiveTypes.vue` the id mounted on a type's row
(`.dp-id`) steps through the step-up `.dp-row:hover .tor-eid`
(design-system: "An entity id's prefix steps on every fill that reaches
it"), at least 4.5:1 in each theme: 6.69:1 light and 7.75:1 dark on the
accent fill over the card (the muted tier read 4.98 and 6.24: over AA,
muted on a fill against the law's letter). At rest the prefix stays
muted. The row renders only for a type that carries an id, which the
clean seed has none of (only a JS detector type's row carries one):
this site's pin is the contrast gate's, by the rules' own tokens, and
its page cell comes with the first journey world that builds one.

#### Scenario: A type with an id under the pointer

- **WHEN** a detection policy type that carries an id renders its row on
  a fine pointer and the pointer rests on the row, in either theme
- **THEN** the row's id prefix reads `--color-text-secondary` on the
  accent fill over the card (about 6.69:1 light and 7.75:1 dark), and
  with the pointer away it reads `--color-text-muted`

#### Scenario: The gate measures the site

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the site is measured on the accent fill over `.card`'s
  surface at least 4.5:1 in both themes, and with the step-up dropped
  its cells fail and the walk counts the pair as skipped (counted,
  never the muted ink measured as a pass)

### Requirement: The Detectors registry's id column keeps the chip room

The row grid of the Settings page's JS detectors section (`DetectorsSection.vue`: the Detectors registry of this requirement's title) SHALL keep a fixed id track
(`--det-id-col`, 8rem: 128 px) so every name starts at the same edge,
and the copy chip in it SHALL render in the id grammar's face (the mono
family at 12 px: 107 px wide whatever the id's characters), which
leaves the track at least 12 px of room at the wide tier (measured on
the tip: 121 and 120 px in the row's proportional face, 7 and 8 px of
room, the width following the id's characters). The registry lists no
row on an anonymous server: the cell reads the section's own rows over
a mocked listing.

#### Scenario: The registry's chip in its column

- **WHEN** the Detectors registry lists two project-tier detectors at 1440 and at 390, in either theme, the listing answered by the journey's own mock
- **THEN** each row's chip computes the mono family at 12 px, stands 107 px wide, and its right edge leaves at least 12 px before the id track's end at the wide tier, the name starting at the track's end plus the row's gap; on the tip the chip read the row's 14 px sans face and stood 120 to 125 px wide

### Requirement: The settings sections' failed loads read their failure by kind
The settings sections' failed loads SHALL read their failure by kind:
the detection policy form's read (`DetectionPolicyForm`) and the
detectors registry's listing (`DetectorsSection`) SHALL derive their
error state's copy from the failure kind through the one shape the
design-system spec states, under the operations "Detection policy
unavailable" and "Detectors unavailable". A 503 that carries its own
guidance SHALL read "server error (503)" in the title and keep the
guidance as the hint (the unwired resolver's answer,
`detection_policy_unavailable`, keeps its own guidance). A 401 or 403
SHALL keep the reachability hint with the scope's name in the title. The
candidates read's inline line (the checklist's "could not be loaded"
issue) is not this rung and SHALL stay as it is.

#### Scenario: The detection policy's 503
- **WHEN** the policy read answers 503 `detection_policy_unavailable`
  with its own guidance and no correlation id
- **THEN** the form's error state reads "Detection policy unavailable:
  server error (503)" and the hint is the server's guidance, verbatim;
  with the server's message kept in the title or the guidance dropped
  the pin fails

#### Scenario: The detectors registry's 403
- **WHEN** the listing answers 403 naming the missing scope
- **THEN** the section reads "Detectors unavailable: <the scope's
  message>" with the reachability hint, and a Retry that reloads; under
  a 500 the id line and the quote hint render

### Requirement: A setting is explained in one line and its key is in the tooltip
An inheritable setting SHALL show its name and at most one hint. Its stored key
SHALL be the tooltip of the name and SHALL NOT be visible text, on every section
that renders such a row. On the project's Reports page Report defaults and
Metrics extraction SHALL each be explained in one line that says what the reader
gets. What a line says about a
choice SHALL be what the server does with it: Metrics "Auto" finds metrics in
CSV and JSON attachments, and "Strict" differs from it only in skipping JSON
that is not marked as metrics. The page's description SHALL state the order in
which a value is found: the project's own, its space's, the global one. The
project scope of a server without projects SHALL show one text in every section,
"Upload a first test run to create a project, or change the global settings.",
never "testrun".

#### Scenario: The grouping tabs
- **WHEN** a project's Reports page renders
- **THEN** "Grouping tabs" shows with the hint "The tabs a report shows, in this
  order.", `grouping_options` is the name's tooltip and is nowhere in the visible
  text; a row that prints the key reds the cell

#### Scenario: The metrics choices
- **WHEN** the Metrics section renders
- **THEN** Auto reads "Finds metrics in CSV and JSON attachments." and Strict
  reads "Like Auto, but skips JSON that is not marked as metrics."; neither says
  that Strict limits which columns are accepted

#### Scenario: No project yet
- **WHEN** General, JS detectors, Detection policy or Milestone sources opens at the project
  scope of a server without projects
- **THEN** that one text shows with the action "Open global settings" and the pane
  holds no "testrun"; the old text in any section reds the cell

### Requirement: The version label's form states a global value it cannot read
At the project scope `CaseVersionLabelForm` SHALL take the project's value and
the inherited one from `caseVersionLabel` of the project's effective-settings
read, so a reader without instance rights reads the value in force and its
source. It SHALL ask the instance's settings read at the project scope only
where the source is `project`, for the global row of the chain: the value for a
reader who may read it, "not visible to this role" after a 403, "could not be
read" after any other failure. At the global scope it SHALL read the instance's
settings.

The form SHALL treat an unanswered value as unknown, never as unset: a `null`
value or a 403 reads "not visible to this role"; any other failure, or an
answer without the field, reads "could not be read". At the project scope the
global layer SHALL state that phrase, so the inherited preview never reads "the
built-in default". A read SHALL be keyed to its ask, its project and a sequence
each newer ask raises: an answer or a failure SHALL land only while both are still
the form's, and a failure for a newly chosen project SHALL clear the former
project's values. While the value is unknown and the scope edited is not known
to store one:

- no radio of the key qualifier SHALL be checked until the reader picks one;
- at the project scope, Manual SHALL write nothing until a value is picked, and
  the preview keeps the inherited answer until then. The editor reads "Nothing
  is saved until you pick a value." until a qualifier is chosen, then that
  qualifier's hint; a qualifier with an empty key writes nothing. A valid key,
  or a click on Off, is a picked value and is written;
- at the global scope, the effective note SHALL name the phrase, never "off".

Where the value is known, Manual SHALL write the seeded effective value at once,
whatever the reader's role. While that write is in flight, or after it is refused,
the preview SHALL keep naming the inherited answer and its source, never "not set"
from this project.

#### Scenario: A Manual not yet stored
- **WHEN** the effective read answers `label:version` from `global`, or `""` from
  `default`, the reader clicks Manual, and the write is held or refused with 403
- **THEN** the preview still reads "label:version" from global, or "the built-in
  default", and a refusal shows its error under the key; with the inherited
  preview tied to the unknown value alone the pin fails

#### Scenario: A maintainer's project form
- **WHEN** the instance read is refused to the reader and the effective read
  answers `label:version` from `global`
- **THEN** the preview reads "label:version" from global, the selector reads
  "Inherit from global", and no request goes to the instance read; with the
  inherited layer taken from the instance read the pin fails

#### Scenario: A maintainer's Manual
- **WHEN** that reader clicks Manual
- **THEN** `label:version` is written to the project once; with the guard of the
  unknown value left on the pin fails

#### Scenario: No label anywhere, and a label turned off
- **WHEN** the effective read answers `""` from `default`, or `""` from `global`
- **THEN** the preview reads "the built-in default", or "off · revisions
  untagged" from global

#### Scenario: A value that is not stated
- **WHEN** the effective read answers `null` from `global` and the reader clicks
  Manual, then a qualifier, and commits an empty key
- **THEN** the preview reads "not visible to this role" and no write is sent;
  with `null` read as `""`, or the guard on the Manual switch dropped, the pin
  fails

#### Scenario: A picked value is written
- **WHEN** that reader, on Manual, commits a valid key, or clicks Off
- **THEN** exactly that value is written to the project (Off writes `""`); with
  Off sent through the unchanged check the pin fails

#### Scenario: A failed effective read
- **WHEN** the effective read answers 500, or 200 without the field, and the
  reader clicks Manual
- **THEN** the preview reads "could not be read" and no write is sent; with the
  missing answer read as "not set" the pin fails

#### Scenario: The project's own value
- **WHEN** the effective read answers `property:v` from `project`
- **THEN** Manual is chosen and the preview names this project; the chain's
  global row holds the instance's value for an instance admin and "not visible
  to this role" for a maintainer; Inherit deletes the project's row and the
  preview then names the inherited value

#### Scenario: The project's own Off
- **WHEN** the effective read answers `""` from `project`
- **THEN** Manual is chosen, Off is checked, the preview reads "off · revisions untagged"
  from this project, and no write is sent; with the empty value read as unset the pin fails

#### Scenario: A late answer after a project switch
- **WHEN** the reader moves from a project storing `property:old` to one storing no
  value, and the first project's read answers, or fails, after the second's
- **THEN** the second project's answer stands, Inherit over the inherited value, and the
  late answer or failure moves nothing; with the late answer applied the pin fails

#### Scenario: The global tab, refused
- **WHEN** the global read answers 403 at the global scope
- **THEN** no qualifier radio is checked and the effective note reads "not
  visible to this role"

### Requirement: Off on the Global tab says why it saves nothing
A click on Off SHALL send no write and SHALL show a message naming the reason,
on the Global tab of the version label's form while the global value is unread:
"not visible to this role" after a 403, "could not be read" after any other
failure. The message SHALL go when a qualifier is picked.

#### Scenario: Off after a refused or failed read
- **WHEN** the global read answered 403 or 500 and the reader clicks Off
- **THEN** the message appears as an alert and no write is sent; with the click
  left silent the pin fails

### Requirement: The repository form on the project's General page

At the project scope the Settings page's General section SHALL open with
the repository, ahead of Export / import: the heading `Repository`, the help sentence `Link every
test run's commit, branch and merge request to this project's
repository. Paste the repository's web address and pick its provider;
each change saves at once.`, a Provider select (`GitLab`, `GitHub`; no
value when the project has none) and a Repository address field (the
one text field through `TorInput`). The pair SHALL save together,
through the Settings family's autosave queue, when either control
commits and both hold a value (never per keystroke, never half a pair);
an incomplete pair writes nothing and shows no error; clearing the
address restores the stored value on commit (removal is the labelled
`Remove repository` action, which clears the pair). A write the server
refuses SHALL show the server's message verbatim at the field in an
alert, mark the refused control `aria-invalid` through the house rule,
and keep the typed text. A principal without `project-settings:write`
in the project SHALL see the pair read-only with the caption
`Maintainer role required` and no remove action; an absent auth profile
fails closed. The section SHALL render in both themes at 390 and 1440
with no sideways scroll, and its evidence SHALL be the before and after
pair the change's one recipe captures.

#### Scenario: The pair saves together
- **WHEN** a maintainer picks the provider, enters the address and commits either control
- **THEN** one `PUT /api/v1/projects/<id>/repo` leaves with the pair, the field fills with the normalized address the server answers, and a commit while either control is empty sends nothing

#### Scenario: A refused address keeps the reader's text
- **WHEN** the server refuses the pair with its message
- **THEN** the message renders verbatim in the alert beside the field, the refused control is marked `aria-invalid`, the typed text stays, and no second write leaves

#### Scenario: Read-only without the maintain scope
- **WHEN** a viewer, or a browser whose auth profile is absent, opens General at the project scope
- **THEN** both controls are disabled, the remove action is absent, and the caption `Maintainer role required` shows

#### Scenario: A repository the file set shows as any other
- **WHEN** the config dir declares a project's `repo` and a maintainer opens General at that project's scope
- **THEN** the Repository section shows the declared pair as it shows a route-set one, with no marker (the repository is the row's own and resolves through no plane), and a change saved on the form stands until the next application of the file, which writes the declared pair back

### Requirement: Settings lists only what the scope can change

The Settings page SHALL list, at each scope, the sections that scope can change and no other,
in one fixed order. A section SHALL carry the same label and the same relative place at every
scope that has it.

| Label | In the address | Global | Project |
|---|---|---|---|
| General | `general` | | yes |
| Spaces | `spaces` | yes | |
| Virtual projects | `virtual-projects` | yes | |
| Reports | `reports` | | yes |
| Filter groups | `filters` | | yes |
| Labels and properties | `labels` | yes | yes |
| Defect verification | `defects` | yes | yes |
| Detection policy | `detection-policy` | | yes |
| JS detectors | `detectors` | | yes |
| Requirement sources | `requirements` | yes | yes |
| Milestone sources | `milestones` | yes | yes |
| Link types | `links` | yes | |
| Template variables | `variables` | yes | |
| Server | `server` | yes | |

The list SHALL depend on the scope alone, never on the reader's rights. Who may write a field
SHALL be decided where it was before: Repository, Detection policy and Filter groups keep their
read-only state, JS detectors the server's answer on who may write, every other form the server's
refusal, and the server's answer is final. No section SHALL be a page that
only says where a setting lives; the one page without a form is that of a server without
projects, at the project scope. A section that holds one part SHALL be labelled with that
part's heading; "Labels and properties" keeps its label at Global, where it holds the case
version label alone. The column SHALL carry no caption and no group headings. The browser tab
SHALL name the open section by its label.

#### Scenario: A project's sections
- **WHEN** Settings opens at the project scope, at 390 or at 1440
- **THEN** the list reads General, Reports, Filter groups, Labels and properties, Defect
  verification, Detection policy, JS detectors, Requirement sources, Milestone sources, and each
  opens a page with a form and no "open it elsewhere" block; a section offered at a scope without
  a form reds the cell

#### Scenario: The global sections
- **WHEN** Settings opens at the global scope, at 390 or at 1440
- **THEN** the list reads Spaces, Virtual projects, Labels and properties, Defect verification,
  Requirement sources, Milestone sources, Link types, Template variables, Server

#### Scenario: A viewer and a maintainer
- **WHEN** a viewer and then a maintainer of the project open Settings at its scope
- **THEN** both see the same nine sections; the viewer's Repository is read-only with "Maintainer
  role required" and the maintainer's takes input; a list filtered by the reader's rights reds
  the cell

### Requirement: Reports and Server gather what General mixed

At the project scope the section Reports SHALL hold Report defaults, then Metrics extraction, and
the section General SHALL hold the repository, then Export / import. At the global scope the
section Server SHALL hold Runtime settings, then Export / import, then About. About SHALL be a
block with its own heading that shows the product, the server's version where the reader may read
it, the UI build and the link to the API's health; no other section SHALL show it. Each form
SHALL read and write what it did before it moved: the export of General is the project's, the
export of Server is the server's.

#### Scenario: Reports
- **WHEN** a reader opens Reports at a project's scope
- **THEN** "Report defaults" and "Metrics extraction" are its headings, in that order, the tab
  reads "Reports · Settings · Testorama", and neither heading stands on General

#### Scenario: Server
- **WHEN** a reader opens Server
- **THEN** "Runtime settings", "Export / import" and "About" stand in that order, About shows the
  UI build, and Export asks the server's export; a project's path given to it reds the cell

#### Scenario: About without the admin right
- **WHEN** a reader who may not read the server's status opens Server
- **THEN** About shows the product, the UI build and the health link, and no version line

### Requirement: Settings has two scopes and keeps the project

The scope switch SHALL offer Project, then Global, with Project the default, and SHALL NOT offer
a space: a space's name, icon and projects are edited under Global, Spaces. The page SHALL NOT
read the list of spaces for the switch. When the reader switches, the open section SHALL stay if
the new scope has it, and the new scope's first section SHALL open otherwise. A switch and a
section pick SHALL each be one history entry. The project named in the address SHALL stay in it
at Global, through a switch, a section pick and a redirect, and SHALL be the project edited on
the way back. Neither the switch nor an address SHALL grant a right: a reader without it meets
the server's refusal.

#### Scenario: The section stays
- **WHEN** a reader on Requirement sources at a project switches to Global
- **THEN** Requirement sources opens at Global

#### Scenario: The section is not there
- **WHEN** a reader on Reports switches to Global, then presses Back
- **THEN** Spaces opens; after Back, Reports at the same project is open again

#### Scenario: The project is kept
- **WHEN** a reader on a project that is not the first of the list switches to Global, picks a
  section, and switches back
- **THEN** the same project is selected and is the one the forms write to; an address that drops
  the project at Global reds the cell

#### Scenario: The switch by keyboard
- **WHEN** the switch has the focus and an arrow key is pressed
- **THEN** the other scope is chosen and takes the focus, with one tab stop for the two

### Requirement: An address of Settings opens the section it names

The section in an address SHALL win over its scope: a section the named scope does not have
SHALL open at the scope that has it. The page SHALL show the resolved section from its first
frame, and the address SHALL be put right without a history entry, on every arrival. `tab=admin`
SHALL stand for the global scope, whatever `scope` says. The old addresses SHALL open as follows.

| Address | Opens |
|---|---|
| `general` at Global | Server |
| `general` at Project, or without a scope | General |
| `links` at Project, or without a scope | General |
| `detectors`, `detection-policy`, `filters` at Global | the same section at Project |
| `variables`, `spaces`, `virtual-projects` at Project, or without a scope | the same section at Global |
| any section of the list, `runtime`, `integrations`, an unknown one or none, at `scope=space` | Global, Spaces |
| `runtime` at Project, at Global or without a scope; `tab=admin` without a valid section | Server |
| `integrations` at Project, at Global or without a scope | Template variables |
| `members`, `gates`, `danger` | where `general` opens |
| no section, or an unknown one | the scope's first section: General, or Spaces at Global |
| `preferences`, `tokens`, `sessions`, `notifications`, `tab=user` | their page in Preferences |

A well-formed `focus` of the detection policy SHALL survive the move to Project; a malformed one
SHALL be dropped. `space` SHALL leave the address.

#### Scenario: An old bookmark
- **WHEN** a reader opens `?scope=global&section=general`, or `?scope=project&section=links`
- **THEN** Server opens at Global, or General with the repository at that project; the address
  says so, and Back leaves Settings

#### Scenario: A link to a detector's row
- **WHEN** `?scope=global&section=detection-policy&focus=js:p.x&project=demo` is opened
- **THEN** Detection policy opens at the project demo with that row in focus; a dropped `focus`
  reds the cell

#### Scenario: A space's old address
- **WHEN** `?scope=space&space=<id>&section=labels` is opened
- **THEN** Global, Spaces opens and the address names no space

### Requirement: A session's expiry reads forward

My sessions SHALL state under Expires when a session ends. A coming moment SHALL read "in" and its
largest whole unit, never rounded up, in the units of the past times beside it ("in 40s", "in 3h",
"in 1d", "in 2mo"); a moment that has passed SHALL read as a past time does. It SHALL NOT read
"just now" for a session that is still good. The full date stays in the title.

#### Scenario: A session good for two more days
- **WHEN** a session ends 44 hours from now
- **THEN** Expires reads "in 1d" with the date in its title (it read "just now"); the past-time
  words back reds the cell

#### Scenario: A session that has ended
- **WHEN** the list holds a session that ended four hours ago
- **THEN** Expires reads "4h ago"

### Requirement: A row of Defaults stacks only where its control does not fit

In Preferences, Defaults, a row SHALL stand its label beside its control while the section has at
least 524 px of room, and over it below that, with a mouse as under a finger;
from 641 up (at 640 and below the house's compact tier keeps the label over its control). The grouping switch
SHALL show both its labels whole at every width from 360 up. The segments keep their floor.

#### Scenario: A touch laptop
- **WHEN** Defaults renders at 1440 with touch on
- **THEN** each label stands beside its control, as with a mouse (every row was stacked)

#### Scenario: A narrow window with a mouse
- **WHEN** Defaults renders at 1024 and at 820 with a mouse
- **THEN** the rows are stacked and "Project default" and "Remember my choice" each stand whole on
  one line (both were cut in half); the rule kept for a finger alone reds the cell

### Requirement: The chips of Settings wear the inks of a fill

The remove on a filter's chip in Filter groups and the "draft" chip in Label kinds SHALL wear
`--color-text-secondary` and read at least 4.5:1 in both themes. "draft" SHALL be told from
"default" by its words and its stronger border, not by a test status's colour.

#### Scenario: A draft kind
- **WHEN** Label kinds lists a kind found in recent results, in the light theme
- **THEN** "draft · found 1mo ago" reads at least 4.5:1 (it read 4.36:1); the skipped status's ink
  back reds the cell

#### Scenario: A filter in a group
- **WHEN** a filter's chip renders in Filter groups in either theme
- **THEN** its remove wears the secondary ink; the muted ink back reds the cell

### Requirement: The property type's editor stands in from its ground

In the property keys, in the table form and in the rows, the editor of a key's type SHALL stand at least 8 px in
from the edges of its tinted ground on every side. Save type and Cancel SHALL stand side by side on one
line and SHALL wrap as one. The page SHALL NOT scroll sideways with the editor open.

#### Scenario: The editor at every form

- **WHEN** a key's type is edited at 390, 820, 1024 and 1440, with a mouse and with touch on, with
  "derive fields by regex" off and on
- **THEN** the label "Type" starts 8 px inside the ground (it stood at 0), Save type and Cancel share one
  line (at 390 and 820 they stood on two), and the page does not scroll sideways; the inset or the group
  taken away reds the cell

