# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The detection policy editor

The project settings SHALL carry a detection policy editor that edits
the project's `fingerprint_policy` value as a form, never raw JSON:
four fields, each an inherit-or-set-here row with the chain of the
planes above and the value each contributes — Active types
(`enabled`), Matching type (`primary`), Fallback (`fallback`) and
Suggestions (`suggest`). The editor SHALL read the effective policy
from the server's per-field provenance read and never resolve the
planes itself; a field on Inherit SHALL be omitted from the saved
layer; the save SHALL go through the project settings endpoint and its
save-time hook, and a refusal SHALL surface inline naming the entry.
The form SHALL block, before the save, every bound the server enforces,
naming the entry.

#### Scenario: The loop closes in the browser

- **WHEN** a project maintainer opens Settings → Project → Detection
  policy, ticks a JS detector's type under Active types, chooses it as
  the matching type and saves
- **THEN** the stored layer is exactly what the form composed (the
  two fields, no null-valued key), the effective read reports
  `project` as the source of both fields, and the editor's sentence
  says failures try the detector first and what matching falls back to

#### Scenario: The inherited state comes from the server

- **WHEN** the project stores no policy and its space stores
  `enabled: ["top", "bottom", "js:s.shared"]`
- **THEN** every row reads Inherit, the Active types row's preview
  names the space as the answering plane and shows its list, the
  chain list under "all layers" shows the space's layer over the
  deployment defaults, and the matching type and fallback previews
  show the built-in rule from the built-in default

#### Scenario: A list set here replaces, it never adds

- **WHEN** the user switches the Active types row from Inherit to
  Manual on that project
- **THEN** the row starts from the effective list (the space's three
  types, all ticked), the row's hint says a list set here replaces the
  inherited one, and saving after unticking one type stores the other
  two on the project — the space's list no longer reaches it

#### Scenario: Nothing ticked means the default, never all

- **WHEN** a Manual Active types row has nothing ticked
- **THEN** the row says "Nothing ticked. This means the default: top
  and bottom stay active, with no JS or plugin types." and saving
  stores `enabled: []`

#### Scenario: Each role offers only its vocabulary

- **WHEN** the editor is open on a project with one nameable JS
  detector and one typed plugin entry
- **THEN** the Matching type select offers `auto`, the five windows,
  the JS type and the plugin type, and never `message`; the Fallback
  select offers exactly `top`, `bottom`, `case_top` and `case_bottom`;
  the Suggestions list accepts `message` and plugin types only, shows
  each entry's declared confidence, is reordered with Move up and Move
  down, and never offers a window or a `js:` type; the Active types
  checklist never shows `message` or a custom pattern

#### Scenario: A layer in the older spelling is read-only until rewritten

- **WHEN** the project stores a policy spelled with the legacy fields
  (`match_type`, `plugin_types`, `case_scoped`, `signature_anchor`)
- **THEN** the editor shows it as a read-only panel in product words
  with one action, "Rewrite to the current spelling"; the confirmation
  lists what carries over and, per formula knob, what this project
  sets today and which plane answers after the rewrite; confirming
  saves the server-computed layer through the same settings endpoint,
  after which the form is editable

#### Scenario: A rewrite is offered only when it would save

- **WHEN** the legacy layer has no mappable field, or the rewrite
  recipe would be refused by the server's own save path
- **THEN** no rewrite action is offered: the first case says nothing
  maps, the second shows the server's reason, and "Stop overriding"
  remains available in both

#### Scenario: The detectors map survives an unrelated edit

- **WHEN** the project's stored layer carries a `detectors` map and
  the user ticks a type and saves
- **THEN** the saved layer carries the same `detectors` value
  unchanged, shown as "Per-detector settings: N entries, carried
  unchanged", and no control in this editor edits it

#### Scenario: The kill switch is off

- **WHEN** the candidates read reports `runtime: false`
- **THEN** every JS row stays tickable, one note above the list says
  "JS detectors are off on this server (triage.js_detectors). Ticked
  types are saved, but nothing runs until an operator turns them on.",
  and saving a ticked JS type succeeds (the hook never consults the
  switch)

#### Scenario: A detector with no active version

- **WHEN** a candidate has no active generation
- **THEN** its row is tickable and notes "Not activated yet. Saved,
  but it keys nothing until a version is activated."

#### Scenario: An entry no live detector answers any more

- **WHEN** the stored layer names a `js:` type that is not among the
  candidates (the detector was deleted, or the project moved to
  another space)
- **THEN** the entry renders as a ticked, disabled row with the note
  "Stored on this project, but no live detector answers this name for
  this project any more. It may have been deleted, or the project
  moved to another space. Remove it to save." and a Remove action;
  it is never dropped silently, and Save stays blocked, naming the
  entry, until the user removes it

#### Scenario: The save never reaches the hook for a row the plane forbids

- **WHEN** the candidates read carries a row with `nameable: false`
- **THEN** the row renders disabled with the read's reason, cannot be
  ticked, and never enters the saved body

#### Scenario: The form blocks what the server would refuse

- **WHEN** the draft spells a matching type whose window is not in
  the layer's Active types list, or more than 16 entries, or a
  duplicate, or more async entries than the read's `limits.asyncMax`,
  or an empty matching type or fallback, or a malformed plugin entry
- **THEN** Save is disabled and an inline message names the entry and
  the bound, and nothing is sent

#### Scenario: A refusal after the read still surfaces inline

- **WHEN** a detector is deleted between the candidates read and the
  save, and the user saves a layer naming it
- **THEN** the hook's 400 is shown as an inline alert with the
  server's message and guidance, the row it names is marked, focus
  moves to the alert, and the stored row is unchanged

#### Scenario: The stored row cannot be read

- **WHEN** the effective read reports the project's stored layer as
  invalid
- **THEN** the editor is read-only with the server's reason and the
  two ways out: fix it through the API, or "Stop overriding"; a
  corrupt plane above is stated as ignored with its reason, never
  shown as not set

#### Scenario: A viewer reads, a maintainer edits

- **WHEN** the caller lacks `project-settings:write` on the project
- **THEN** every row's selector is disabled, the controls are
  read-only, the previews and the chain still render, and no Save or
  Stop overriding action is offered

#### Scenario: Unsaved changes are stated

- **WHEN** the draft differs from the stored layer
- **THEN** an "unsaved changes" note is shown with a Discard changes
  action, and Save is enabled only when the guard is clean and at
  least one field is set; when the draft sets nothing and a row is
  stored, the action is "Stop overriding" (the DELETE of the key)

### Requirement: The detection policy topic and the activation handoff

The settings shell SHALL carry a new topic entry
`detection-policy` ("Detection policy") after `detectors`, live at the
project scope. A deep link SHALL focus a type through
`?focus=<type>`, keyed on the TYPE the policy stores (never a `DET-`
id). The detector GUI's activation result SHALL link into the editor
with the activated detector's type focused, in a new tab so the
author's editor stays open; activation itself SHALL never tick
anything. The editor's help SHALL point at the guide's "Add the
detector to a policy" section, whose heading and anchor stay
unchanged.

#### Scenario: The activation result leads to the policy

- **WHEN** a detector activates and no project's policy lists its type
  yet
- **THEN** the result reads "To make it key anything, add it to this
  project's policy:" with the link "Add it to this project's policy",
  whose href resolves to this project's Detection policy topic with
  `focus` set to the detector's type, and opens in a new tab

#### Scenario: The focused row arrives

- **WHEN** the editor opens with a well-formed `focus` naming a
  candidate of this project
- **THEN** the row scrolls into view, flashes once (reduced motion
  respected) and its checkbox takes focus; the URL is not rewritten

#### Scenario: The focused type cannot be named here

- **WHEN** the editor opens with a well-formed `focus` naming a type
  that has no row on this project (deleted, another project's, another
  space's)
- **THEN** the editor works normally and shows "The link points at
  {type}. No detector with that type can be named on this project. It
  may have been deleted, or it belongs to another project or space.";
  a malformed `focus` is dropped from the URL and no note is shown

#### Scenario: The guide's section survives as the editor's help

- **WHEN** the docs guide is rebuilt
- **THEN** the heading "## Add the detector to a policy" is
  byte-unchanged, the anchor `add-the-detector-to-a-policy` still
  resolves, and the editor's help link and the copy spec's anchor test
  point at it

### Requirement: The detection policy plane mapping

The editor SHALL ship at the project plane only. The shell's global
scope (the instance plane, which rejects every `js:*` entry and is
written today only through the generic instance settings editor), the
space scope and the org plane SHALL render the shell's one empty state
with the reason and one action to a project. The per-field row SHALL
reuse `InheritableSetting` (one row per policy field; the pinned mode
is never offered — the chain is fixed and no `/source` write exists
for this key); the plane vocabulary gains the org plane and the Inherit
title enumerates the layers actually present. No new `ui/` primitive
SHALL be added.

#### Scenario: Global and space explain where the editor lives

- **WHEN** the Detection policy topic is open at the global or the
  space scope
- **THEN** the empty state names the reason in its title and body
  ("The detection policy is edited per project" / "No space-level
  detection policy editor yet") and offers "Open a project", which
  keeps the topic

#### Scenario: The row never offers a pinned mode

- **WHEN** any detection policy row renders at the project scope
- **THEN** its selector has exactly Inherit and Manual, and a chain
  that includes an org layer names it "the org"

### Requirement: The editor is honest before it is complete

The detection policy editor SHALL act on a well-formed focus while the
Active types row is on Inherit without changing the row. It SHALL NOT
call a stored JS entry deleted while the candidates are unknown, and
SHALL block the save meanwhile. It SHALL keep a carried detectors map
when no field is set. It SHALL attribute every shown value to the plane
the server names.

#### Scenario: The handoff arrives on Inherit

- **WHEN** the editor is opened with a well-formed focus on a type and
  Active types is on Inherit
- **THEN** the editor says the type is not ticked because this project
  inherits its active types, moves focus to the row's control, and
  leaves the row on Inherit

#### Scenario: The candidates are not known yet

- **WHEN** a stored JS entry exists and the candidates read is pending
  or has failed
- **THEN** the entry reads "checking" or "could not be checked" with no
  Remove action, and Save is blocked by one guard issue naming the
  cause, with Retry on failure

#### Scenario: Only the carried map remains

- **WHEN** every field is set to Inherit and the stored layer carries a
  detectors map
- **THEN** Save sends the map alone, and "Stop overriding" is a
  separate action whose confirmation names the per-detector settings it
  drops

#### Scenario: The chain names the server's plane

- **WHEN** a plane sets a value the resolver skips
- **THEN** the chain and the Inherit preview attribute the shown value
  to the plane the server names in `inheritedSource`, not to the plane
  that spelled the skipped value

