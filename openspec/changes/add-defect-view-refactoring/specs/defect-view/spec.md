# Defect view (detail v2) — spec delta

Detailed design: DESIGN-DETAIL-V2.md (referenced; the requirements live
here). Owner rulings 2026-11-09 recorded verbatim in proposal.md.

## ADDED Requirements

### Requirement: One defect view for every subject kind
The detail surface for registry rows SHALL be a single view component
rendering a subject of kind defect, suggestion, or mute. All kinds
SHALL share the same header grammar, strip slot, tab bar and tab
bodies; kinds differ only in primary verb, stepper state, and which
tabs are disabled (with a one-sentence reason).

#### Scenario: queue row opens the tabbed view
- **WHEN** a queue (suggestion) row is opened
- **THEN** the same view renders with the Queue glyph, the confirm /
  merge / verify verbs, and the strip slot armed per tier
- **AND** the tab ids are identical to a defect's

#### Scenario: confirming transforms the view in place
- **WHEN** a suggestion is confirmed while its view is open
- **THEN** the URL replaces to the new defect, the header crossfades
  to Known, and the selected tab is kept (no "Open" toast)

### Requirement: Two widths, one component
The view SHALL render in a pane width (the registry split) and a full
width (`?full=1`, in-place expand: list hidden, shell kept, prev/next
pager over the filtered registry). An `Open standalone` affordance
SHALL produce `?nav=0&full=1`. Esc SHALL close in order: open strip,
then full width, then the detail.

#### Scenario: full width survives reload
- **WHEN** a defect deep link carries `?full=1&tab=signature`
- **THEN** reload and Back preserve both keys

### Requirement: The tab set
Tabs SHALL be Overview, Test runs, Test cases, Issues, Signature,
Activity (owner ruling Q10: "Signature" per the designer). The pattern
editor SHALL live in the Signature tab (Q3). Empty tabs disable with a
reason; the selected tab persists across selection and kind changes.

### Requirement: The Signature surface
The Signature tab SHALL show: the matching rule sentence; the message
line and BOTH trace windows (entry and root-cause), each tagged
[matching key] or [info only] in text plus glyph; every fingerprint
input with the full hash and a Copy affordance; the raw sample; a
"Same root cause" list with per-row Merge here / Merge selected here;
and the pattern editor below. No value SHALL be readable only in a
tooltip; hashes and messages wrap or offer Copy.

#### Scenario: root-cause merge
- **WHEN** the root-cause surface lists siblings sharing the
  root-cause window
- **THEN** each row offers a consequence-first merge into the open
  defect, and suggestion rows offer Attach here

### Requirement: Activity always shown (owner ruling Q8)
The Activity tab SHALL be enabled for defects, suggestions, and mutes;
a subject-scoped activity feed SHALL back it (suggestion and mute
events included). Until a subject has events, the tab shows an honest
empty state, never a disabled tab.

### Requirement: Issues tab
The Issues tab SHALL list linked issues (tracker glyph, ref, title,
source, state, addedBy/when, open + remove with undo), a paste-URL add
bar, a Create issue tracker picker, and the Copy issue text composer
dialog. Suggestions disable Issues with "Issues attach to defects.
Confirm first." (Q5).

## MODIFIED Requirements

### Requirement: Entry points consistent (was: right-pane detail)
Every entry (registry row, row verb, overview stat, deep link,
compare back-link, report chips) SHALL open the same view at the same
route; outside entries land in the pane with full width remembered for
the session (Q2); tracker-issue links carry `?full=1`.

## Backend asks (separate lane, owner-accepted Q6/Q7/Q8) — DELIVERED
- stored root-cause signature + root_cause_key index — landed with the
  fingerprint round (base 1ad33f6)
- GET /defects/{id}/root-cause-siblings (+ suggestion twin) — the
  group rides the defect detail as `rootCauseGroup` (landed) plus
  open-suggestion ROWS (`suggestions[]`, Attach-here verbs) and the
  suggestion twin GET /triage/queue/{id} (`rootCauseGroup`), this lane
- confirm a suggestion into an arbitrary defect — POST
  /triage/queue/{id}/confirm `{targetDefectId}` (fingerprint kind
  only; invalid target 409, foreign/invisible the honest 404)
- GET /triage/queue/{id}/occurrences (suggestion test runs) — Q7's
  new endpoint: exact-fingerprint rows across test cases when
  case_scoped is off, keyset-paged; scope kind = the case's
  failed/broken results; verify kind = honest empty
- subject-scoped activity feed (defects, suggestions, mutes) — the
  triage log extended with `suggestion_id` (migration 00037):
  GET /triage/queue/{id}/activity (keyed rows + synthesized mint /
  legacy resolution) and GET /mutes/{id}/activity (the created event
  while the mute lives), both on the /defects/{id}/activity shape.
  A lifted mute deletes its subject — its feed 404s with it (Q8's
  "always show" covers every subject that exists)
