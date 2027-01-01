## ADDED Requirements

### Requirement: The pair header of a defect compare never guesses its base

In defect mode the pair header SHALL read the base's status and test name from its row on a loaded
page of the walk, or else from the base the walk's answer names, from the moment the pair stands. The transition SHALL
be derived from that status. The header SHALL NOT state a status, a name or a transition that was not
read, and what it says of a pair SHALL NOT change when the base's own row lands.

#### Scenario: The base's page is still out

- **WHEN** a defect compare opens, the walk's second page holds the base and has not answered, and the
  selected row's body differs from the base's
- **THEN** the header names both tests and says "Content changed", as it does once the page has
  landed; the field ignored reads "Still failing" with one name and reds the cell

#### Scenario: A broken base on no page

- **WHEN** the base is a broken result that the walk's rows do not hold
- **THEN** the header reads broken for the base; a fallback to "failed" reds the test

## MODIFIED Requirements

### Requirement: Defect mode in the shell
The defect rail SHALL is the existing CaseRunGroups (case × run), the
endpoint's base resolution stays authoritative (the Oldest default
entry clears ?base=), and the bulk tiers (Compare selected · Split
selected off… · Mute selected cases… · Link cases) ride the rail's
checkbox selection exactly as before. PairHeader's line 2 carries
BOTH test names (base muted, target primary) + the defect
fingerprint. The diff body reads Error FIRST (message → trace →
steps); Side by side renders through DualReport.
The walk SHALL be keyed by the base of the address: "Set as base" in
defect mode SHALL ask a new walk for the new base; the rows read under
the former base SHALL go, a page of the former walk still out SHALL never
land, and until the new walk answers the rail SHALL show its loading
state and the base trigger SHALL name no base it has not read (never
"oldest" over an explicit `?base=`).
A base on no loaded page of the walk SHALL still compare, whether an earlier
walk read its row or none did: its document is asked under its own test run,
and its status, test name and test run are the ones the walk's answer names.
The base and its policy SHALL be the ones of the walk's first page: a later
page, asked with the base pinned, SHALL change neither, so a default base
keeps the word "default" and the menu's "Oldest occurrence" stays marked. In defect mode Swap SHALL
be disabled while the target is no occurrence of the defect, and SHALL say
why.
The bounded auto-walk's page budget SHALL be each walk's own: a new
base's walk asks its pages fresh, unspent by the walks before it.

#### Scenario: defect entry

- **WHEN** a defect compare opens (or the legacy
  /defects/:id/compare URL redirects in)
- **THEN** CaseRunGroups renders the occurrences, the resolved base
  is marked, a landing without a hash auto-picks the oldest MATCH as
  the target (never an empty pane), and the bulk bar appears on
  checkbox selection

#### Scenario: Set as base while a page is out

- **WHEN** the defect rail shows its first page, the next page is still
  being read, and the reader picks "Set as base" on another row
- **THEN** the rail shows its loading state with no row of the former
  base, the late page lands nowhere, and the new walk's rows and resolved
  base stand when it answers; the walk left unkeyed by the base reds the
  cell

#### Scenario: a base picked from a later page

- **WHEN** the reader loads the walk's next page, sets a row of it as base,
  and the new walk answers without that row
- **THEN** the pair stands, the base document is asked under the row's test
  run and the trigger names that test run; the base read from the new walk's
  rows alone reds the cell

#### Scenario: The next page of a default base lands

- **WHEN** a defect compare opens with no base in the address and the walk's
  second page lands
- **THEN** the trigger still says "default" and "Oldest occurrence" is still
  marked; the policy taken from every page reds the test

#### Scenario: Swap over a run that is no occurrence

- **WHEN** the target is a run that does not match the defect
- **THEN** Swap is disabled and says "Only an occurrence of the defect can be
  the base"; the `match` clause dropped reds the cell

#### Scenario: the auto-walk budget is each walk's own

- **WHEN** every page of the walk answers a next link and the matches
  stay more than the loaded rows, so the first walk spends its whole
  page budget, and the reader sets a new base
- **THEN** the new walk asks as many pages by itself as the first; the
  reset of `autoWalks` in `resetWalk` dropped reds the cell

### Requirement: The base menu of a defect compare lists every base it has read

In defect mode the base menu SHALL list every matching run the view has read for the open defect:
the rows of the walk's loaded pages and the rows that earlier walks of the same defect read, each
once, newest first, each under its own test name. The current base SHALL be marked wherever it is
one of them. A base on none of those rows SHALL be listed too, from the walk's answer, marked and in
its place by date; where the same test of the same run already has an entry, that entry SHALL be the
marked one and no second SHALL stand. Until the walk of the new base has answered, the menu SHALL list no row from an earlier
walk, and the trigger keeps the rule of "Defect mode in the shell". What was read for one defect or
project SHALL NOT be listed under another.

#### Scenario: A base picked from a later page

- **WHEN** the reader loads the walk's second page, sets a row of it as base, and the new walk
  answers with its first page alone
- **THEN** the menu lists that run under its test name, marked, in its place by date, beside the
  loaded rows and with no run twice; the menu of loaded rows alone reds the cell

#### Scenario: The new walk is still out

- **WHEN** the reader sets a new base and the new walk has not answered
- **THEN** the menu lists no run of the former walk

#### Scenario: Another defect

- **WHEN** the compare moves to another defect without leaving the page
- **THEN** the menu lists no run read for the former defect; the memory kept across defects reds
  the test

#### Scenario: A base on no page

- **WHEN** the base's test has run in more runs since than the walk shows, and the menu is opened
- **THEN** the menu lists the base's run under its test name, marked; the menu of read rows alone reds
  the test

### Requirement: A defect compare reads each side under its own run

In defect mode the pair SHALL be read under each side's own testrun. Where the
base's row is on no page the view has read, the view SHALL take its run from the
base the walk's answer names, for a default base and a named one alike, with no
further request and without waiting for a later page. The view SHALL NOT ask for
a document under no run.

#### Scenario: The default base is on a later page

- **WHEN** a defect compare opens, the oldest occurrence's test sorts past the
  walk's first page, and no later page has been read
- **THEN** the pair stands and the defect's occurrences are not asked; the run
  read from the rows alone leaves "a side could not be loaded" and the cell reds

#### Scenario: A named base on a later page, opened from its address

- **WHEN** an address that names a base from the walk's second page is opened
- **THEN** the pair stands before that page has landed, and no document was asked
  under no run

#### Scenario: A named base on no page

- **WHEN** an address names a base whose test has run in more than 30 runs since
- **THEN** the diff stands, Side by side shows the base's test in its column, and
  neither "a side could not be loaded" nor "Select a test" renders; the column
  built from the rows alone reds the cell
