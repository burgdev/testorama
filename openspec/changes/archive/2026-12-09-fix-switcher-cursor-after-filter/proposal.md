# Fix the run switcher's cursor after a filter: the cursor belongs to a testrun

## Why

ONE FINDING (P2), N3 of the opus UI re-confirmation of
`fix-run-switcher-row-semantics` on its landed tree
(`_work/briefs/ui-reconfirmation-fix-run-switcher-row-semantics-opus.md`),
the master's brief of 2026-12-09 quoting it: "After a filter is typed in
the run switcher, the keyboard's cursor keeps its old position number, so
it can rest on some other run, and Enter opens that run. The usual
behaviour: keep the same run if it is still listed, else the first
match." THE RECORD's own words: "the cursor keeps its INDEX. It does not
always park at 0. … The cursor stays at index 2, now a different run,
while the current run sits at index 1. Enter then picks that row. The
highlight shows where Enter lands, so nothing happens silently, but it
surprises. … The scope toggle parked at 0 (seen at 1440)."

THE MEASURE (design 1), on the tip `98b4ec15` (the component, its unit
spec and the reports block byte-identical at `9dbc4028`), in Chromium
against the built tip on the lane's private port: the finding stands
exactly as recorded (the report of the demo seed's `live-run-44`, "live"
typed: the cursor on `live-run-43` at index 2, the current testrun at
index 1, Enter opening `live-run-43`), and it is ONE law breaking on
every change of the listed rows, not on the filter alone. Over every
current testrun of the demo seed by five filters, in the report's trail
switcher and the compare page's Base and Current selectors (105 cells):
after a filter the cursor rests on another testrun in 17 and Enter opens
it (in 3 the current testrun is still listed and the cursor sits on an
older one at the old index; in 14 it has left the list and the cursor
sits on a later match: the last in 12, a middle one in 2); after the
scope toggle it rests on the NEWEST testrun in 95 (Enter
opens it in 19 of 21 cells); the same filter text rests it on two
testruns by two roads; a walk off the current testrun is undone by the
next filter. On the compare page Enter moves the compare base to
another testrun. The open itself holds (the scoped list is one row: one
testrun per project and external ref).

The cause (design 2), measured and cited: the cursor's state is an
INDEX (`active`), and every change of the list is read through the old
index against the new list.

## What Changes

- **THE LAW (design 3).** THE CURSOR BELONGS TO A TESTRUN, NEVER TO A
  POSITION. The open hands the cursor the current testrun; whenever the
  listed rows change (a quick filter typed or cleared, at once or a
  letter at a time; the scope toggled; a page landing; the rows
  re-queried) the cursor rests on the testrun it rested on while that
  testrun is still listed, at its place in the new list, and on the
  FIRST listed testrun once it has left the list; Enter opens the
  testrun under the cursor and stays quiet on the current one. With no
  rows the cursor rests nowhere and its testrun is remembered, so one
  filter text rests it on one testrun by every road.
- **The fix (design 3.2): in the switcher's zone; the engine does not
  move.** The cursor's state becomes the testrun under it, by id
  (`activeRunId`); `active`, the row's index that the options, the
  descendant and the scroll read, is derived from it; the open hands the
  current testrun; one function (`settleCursor`), run on every change of
  `visible`, is the law; the keys' `move` and the option's `@mousemove`
  write the id. Measured: 37 lines added, 18 removed, in
  `RunSwitcher.vue` alone. `toggleScope` is not touched: the toggle is a
  list change like any other (the held testrun, the current one, survives
  the reload).
- **The pins (design 4):** the journey's cells in a real browser (the
  report's trail switcher and the compare page's two selectors: the
  kept testrun, the first match, the toggle); the unit cells (the kept
  testrun at once and typed, the typo's road, the first match, the
  walked testrun, the empty road, the cleared filter, the toggle with
  the detail known and unknown, the cold open, the pointer, the
  invariant); the 26 standing cells kept; the BEFORE and AFTER pairs in
  both themes.
- **The mutants:** the tip's own law (the index kept: seven unit cells
  red); every list change resting the cursor on the first row (nine
  red); the held testrun forgotten when the list empties (four); the
  fallback re-finding the page's testrun first (one); the pointer still
  writing an index (one); the open's hand of the current testrun dropped
  (one).
- **Spec:** ONE MODIFIED requirement (below), cut from the current main
  spec (`9dbc4028`).
- **Docs:** the block is the doc; the component's header comment gains
  the law's sentence (Z1). No other line is falsified.
- **No engine, token, wire, grammar, migration, host or CSS change.**
  Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-reports`: ONE requirement, MODIFIED.
  - "Run context in nav": the block AS THE MAIN SPEC READS IT (byte for
    byte this change's base: 171 lines kept) plus one law, THE CURSOR
    BELONGS TO A TESTRUN, NEVER TO A POSITION (the open's hand; the
    kept testrun at its new place; the first match once it left; Enter's
    meaning; the empty list's memory; the measure on the tip), and
    eight scenarios: "A quick filter keeps the cursor on its testrun",
    "The compare page's two selectors keep the cursor on their
    testrun", "A quick filter that leaves the cursor's testrun out rests
    it on the first match", "The cursor's testrun, not the page's", "One
    filter text, one road", "The scope toggle parks the cursor on the
    current testrun", "The open parks the cursor on the current
    testrun" and "The cursor's law in the unit tier", each naming its
    mutant.
- NOT MODIFIED, and why: design-system "The popover keyboard contract"
  (the engine disowns arrow roving, add-design-system's DESIGN.md §3.6;
  `fix-switcher-overflow-tab-trap` owns that block's next edits);
  `web-ui-query-builder`'s filter component (the pickers' roving is
  theirs: the master's "pickers' combobox laws" spec, opened 15:11 at
  port 8929, design 5); `web-ui-defects` (`ResultDefectLinks` rests its
  cursor on the first pickable row already).

## Impact

- **Code (by symbol; four zones, design 8):** Z1
  `web/src/components/report/RunSwitcher.vue` (`activeRunId`, the
  derived `active`, `settleCursor` and its `watch(visible)`, the open's
  hand in `watch(open)`, `move` in `onFilterKey`, the option's
  `@mousemove`, the header's KEYBOARD paragraph); Z2
  `web/tests/reportV3RunSwitcher.spec.ts` (the new describe); Z3
  `web/tests/journey/run-switcher-cursor-after-filter.e2e.ts` (new); Z4
  the spec block. `TorPopover.vue`, `TorGroupByPicker.vue`,
  `TorFilterPicker.vue`, `TorFilter.vue`, `TorPopover.spec.ts`,
  `torFilter.spec.ts`, `layers.ts`, `base.css`, `tokens.css`,
  `web/styleguide/*`, `web/STYLEGUIDE.md`, `web/tests/designLaw/*`
  untouched.
- **Pins and mutants (design 4):** eight pins; the mutants that red them
  named per pin, each run by the spec lane (the unit tier) and restored.
- **Docs:** the block (rule 5) and the component's header comment; no
  other line is falsified.
- **The kin hosts, by reading and one measured cell (design 5):** the
  engine has no cursor law; the two pickers clamp an index; the
  milestone combobox parks on the current milestone and has no law on a
  refilter; the defect links rest on the first pickable row; the
  detectors keep a selected tier while it has rows. None is this
  change's.
- **Found on the way, flagged to the master, NOT absorbed (design 6):**
  the grouping picker's Enter after a matching search applies "No
  grouping" (measured: the pickers' spec's); the pickers' clamp law is
  the same class by reading.
- **The order:** no file and no requirement block shared with the two
  changes in flight at `9dbc4028` (`fix-named-card-keyboard-walk`,
  `fix-switcher-overflow-tab-trap`); either order lands. The journey
  directory is shared by name alone: this change claims its file's name.

## Deferred

NONE of this change's own. Design 6's findings are the master's to
queue, each with its measure.
