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
