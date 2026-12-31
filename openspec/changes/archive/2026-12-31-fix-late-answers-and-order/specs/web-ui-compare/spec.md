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
A base read by an earlier walk and not on the new walk's loaded pages
SHALL still compare: its document is asked under its own test run, and its
status, test name and test run are the ones read. In defect mode Swap SHALL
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
  run and the trigger names that test run; the rows of earlier walks
  forgotten reds the cell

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
