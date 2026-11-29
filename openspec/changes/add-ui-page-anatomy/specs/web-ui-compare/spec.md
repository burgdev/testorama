# web-ui-compare Specification (delta)

## MODIFIED Requirements

### Requirement: The unified compare shell

ONE shell SHALL renders the three compare modes (history, matrix, defect)
at `/projects/:p/compare/:mode` (the mode is a PATH segment: it
changes the entity). Row 1 is a `TorPaneHeader` level 1 (openspec
add-ui-page-anatomy, D10): the back slot ("‹ Run report", a
`RouterLink` whose text is "‹ " followed by the label `Run report`: the
ruling's left-pointing chevron, never "← back to origin"), the h1 "Compare" (never "Compare ·
<mode>"), the Mode switch as tabs in the header, the spacer, and in
the actions slot the pinned-base trigger · Swap · Diff | Side by side
(`?mode=dual`, kept). Row 2: the mode's filter row (the
`CompareFilterBar`, kept as it is: it filters pairs by transition, not
a `TorFilter` grammar). The body is the resizable split: left the
mode's rail, right PairHeader over
PairDiffPane (Diff) or DualReport (Side by side).

THE GRAMMAR: Base is PINNED (row 1 trigger; `?base=` PUSHes; Back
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

#### Scenario: the header reads Compare in every mode

- **WHEN** history, matrix and defect mode render side by side
- **THEN** each header's h1 reads "Compare" at the level-1 rule, the
  mode is the selected tab (its count badge after the label), the back
  link leads the header, and the base trigger, Swap and the
  presentation switch sit in the actions slot on one row at 1440
