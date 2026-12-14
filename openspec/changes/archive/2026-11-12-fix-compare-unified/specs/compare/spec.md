# compare Specification (delta)

## ADDED Requirements

### Requirement: The unified compare shell

ONE shell SHALL renders the three compare modes (history, matrix, defect)
at `/projects/:p/compare/:mode` (the mode is a PATH segment — it
changes the entity). Row 1: `← back to origin` · the h1 · the Mode
switch · the spacer · the pinned-base trigger · Swap · Diff | Side by
side (`?mode=dual`, kept). Row 2: the mode's filter row. The body is
the resizable split: left the mode's rail, right PairHeader over
PairDiffPane (Diff) or DualReport (Side by side).

THE GRAMMAR: Base is PINNED (row 1 trigger; `?base=` PUSHes — Back
restores the old base); Target is the RAIL selection (`#rid`,
replace-written). Every rail row offers "Set as base". Swap trades
the two in every mode. The shell's keyboard: j/k and ↑/↓ step the
rail, b sets the base on the focused row, d/s switch the
presentation, `/` focuses the filter. The split bounds law applies
(240/560 rail, 280 right).

#### Scenario: the one grammar

- **WHEN** a mode renders
- **THEN** the base trigger names the pinned base, rail rows are
  targets on click (#rid replace), "Set as base" pushes a new ?base=
  (Back restores the old), and Swap trades base and target

#### Scenario: the back link

- **WHEN** the shell renders
- **THEN** the deterministic back lands on the run report (the
  anchor result re-selected via #rid, the originating ?tab= kept);
  defect mode backs to the defect's Test cases tab

### Requirement: History mode is case-scoped

The history rail SHALL is THE TEST'S OWN attempts (one row per run: run
identity, date, status, the HistoryKeyPicker's label chips) — never
the whole-run case list. Base defaults to the attempt the user came
from. The run-scope pairing stays reachable as the toolbar link
"Compare whole runs" (the existing testrun-compare page, outside the
mode switch). Filters: status chips (multi), "Differs from base"
(status or message vs the base), branch/env run-property facets, the
history token grammar over the loaded attempts.

#### Scenario: the rail and the link

- **WHEN** history mode opens from a result
- **THEN** the rail lists that test's attempts across runs, the base
  mark rides the anchor attempt, and "Compare whole runs" links to
  /testruns/{run}/compare

### Requirement: Matrix mode is a parameter table

The matrix rail SHALL is a compact TABLE: columns = ONLY the parameters
that VARY across the variants (constants collapse into one muted
"Shared:" caption); cells differing from the base read the
--tor-diff-* tokens (the table previews the parameter diff); the
current variant is INCLUDED and carries the base mark (glyph + text);
column headers sort. Labels ride the HistoryKeyPicker columns. The
base-picker popover is the same table.

DATA: the listing is fetched ONCE with the opt-in parameters field
(`GET /testruns/{run}/results?fields=parameters` — the backend field
this change adds; `parameters: [{name, value}]` per item, absent for
others, byte-identical envelopes without the opt-in). Group-by (when
≥2 params vary): any varying param, the grouped column moves to the
group header (status capsules, worst-first) with a "Compare with
base" quick action; `?group=` persists (replace). Filters: status
chips, one facet dropdown per VARYING param, "Differs from base",
text over values.

The report's Matrix tab renders the SAME table component (the
current variant included and marked base, the CompareButton leading)
so the tab is matrix mode's preview.

#### Scenario: the table

- **WHEN** a matrix test with 3 variants (2 varying params, 1 shared)
  opens in matrix mode
- **THEN** the rail shows 2 param columns + the Shared caption, the
  current variant's row carries the base mark, and a differing cell
  reads the diff tokens

#### Scenario: the wire field

- **WHEN** the results list is requested without ?fields=parameters
- **THEN** the envelope is byte-identical to before; WITH the opt-in
  each item carries its parameter pairs (nil for none — never an
  empty array)

### Requirement: Defect mode in the shell

The defect rail SHALL is the existing CaseRunGroups (case × run), the
endpoint's base resolution stays authoritative (the Oldest default
entry clears ?base=), and the bulk tiers (Compare selected · Split
selected off… · Mute selected cases… · Link cases) ride the rail's
checkbox selection exactly as before. PairHeader's line 2 carries
BOTH test names (base muted, target primary) + the defect
fingerprint. The diff body reads Error FIRST (message → trace →
steps); Side by side renders through DualReport.

#### Scenario: defect entry

- **WHEN** a defect compare opens (or the legacy
  /defects/:id/compare URL redirects in)
- **THEN** CaseRunGroups renders the occurrences, the resolved base
  is marked, a landing without a hash auto-picks the oldest MATCH as
  the target (never an empty pane), and the bulk bar appears on
  checkbox selection

### Requirement: The mode switch

A segmented control History SHALL · Matrix · Defect (count badges; matrix
carries the variant count, history the attempt count). Unavailable
modes stay VISIBLE, disabled, with their reason as the tooltip ("No
parameter variants", "Not linked to a defect"). Switching KEEPS the
anchor result and picks a sensible default target (the previous
attempt / the first differing variant / the oldest match); no
auto-switching — the entry point decides the initial mode. The Defect
segment carries the anchor result's defect (?defect=; several defects
→ a small menu).

#### Scenario: switching keeps the anchor

- **WHEN** the user switches matrix → history
- **THEN** run/result stay in the URL, the base returns to the anchor
  default, and the rail is the test's attempts

### Requirement: The pair line is the mode's what-differs

PairHeader's line 2 SHALL is mode-specific: history renders
`RUN-AAA · #24 · date → RUN-BBB · #25 · date` plus every CHANGED run
property as a diff chip; matrix renders only the CHANGED params as
chips (`browser chrome → firefox`) with "+N identical" as a muted
disclosure, and the diff body LEADS with the Parameters delta
(3-column key/base/target, changed rows marked with the amber data
mark) plus a "Same run · RUN-XXXX" caption (run/env/timing are
identical by construction); defect renders both names + the
fingerprint. Sections identical on both sides collapse (the C2 law).

#### Scenario: the matrix pair line

- **WHEN** the target differs from the base in one of three params
- **THEN** line 2 carries exactly one diff chip plus "+2 identical",
  and the diff body's Parameters lead marks the changed row

## ADDED Requirements

### Requirement: Legacy compare URLs

`/projects/:p/compare?left&right&leftRun&rightRun` (cross-run, A≠B) SHALL
routes into HISTORY mode (anchor+base = left, target = right, no
probe fetch — the case resolves from the anchor's document);
same-run pairs (?run=, or leftRun==rightRun) route into MATRIX mode.
One-sided, empty and ?case= links keep the direct CompareResultsView
as the honest fallback. `/defects/:id/compare` redirects into defect
mode (query + hash preserved, defect id → ?defect=); the standalone
DefectCompareView is retired — its behavior lives in the shell's
defect mode.

#### Scenario: the legacy front door

- **WHEN** a legacy cross-run link opens
- **THEN** the shell's history mode renders with the anchor's own
  attempt list, base = the anchor, target = the linked historical
  attempt
