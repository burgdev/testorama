## MODIFIED Requirements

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
