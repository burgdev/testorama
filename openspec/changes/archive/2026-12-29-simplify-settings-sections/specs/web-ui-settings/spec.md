## RENAMED Requirements

- FROM: `### Requirement: The repository form at the project's Links topic`
- TO: `### Requirement: The repository form on the project's General page`

## ADDED Requirements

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

## MODIFIED Requirements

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
