# Fix the counts bar's raw key: a value literally reading "no value" stays apart from the reserved group in the stacked bars

## Why

THE MASTER'S DISPATCH (the lane's brief of 2026-12-08, verbatim): "THE FINDING
(opus, F-OP-5 in `_work/briefs/ui-confirmation-improve-dashboards-2.opus.md`: the
record has the exact fix and its test): `countsModel` in
`web/src/lib/dashboardCharts.ts` groups the counts bar's columns, series and
cells by their PRINTED label, so a value that literally reads "no value" merges
with the true no-value group (the counts summed; the reserved runs unmuted: one
red five-run segment in the middle order; an unmuted column of 10 in the first);
present at the merge base before C2; the leaf path and the donut keep them
apart. THE FIX: key the columns, series and cells by the RAW values (the
record's exact fix); its test (the record's)."

THE RECORD (opus, F-OP-5, its own words): "The defect: `countsModel`
(`dashboardCharts.ts`) keys three things by the PRINTED label (`valueLabel`): the
level-1 columns (`level1.includes(c)`), the series (`names.includes(s)`, where
`s = p.slice(1).map(valueLabel).join(' · ')`) and the cells. A reserved `''` and
a genuine `"no value"` therefore collapse into one key: Their counts are summed
into one column or series. The merged mark takes the first appearance's raw
value (`raw1` / `parts2`). When the genuine value comes first, the reserved runs
paint unmuted." MEASURED, on a clean seed with one failed run whose
`label.suite` reads "no value": "Middle order: the finished stack shows one
5-run red 'no value · failed' block (1 genuine + 4 reserved). ... First order:
one 'no value' column of 10 (1 + 9), wholly unmuted. Muted is 0, against 7,026
on the clean seed. The leaf path, the donut and the trend keep the two apart
(`bucketLeaves` keys bands by the raw part)." WHY NOT BLOCKING: "It is
pre-existing: `838f4fe5` has the same printed-label keys. It needs a label whose
value is literally 'no value'." ROUTING: "a logic change, not
verbatim-trivial. It belongs in `openspec/FOLLOWUPS.md` as its own change, not
as a fix round on this one." QUEUED there as `fix-counts-bar-raw-key`.

THE SPEC'S TWO RECORDS OF THE MERGE. The landed law keeps the merge as a
recorded difference in two main specs, both cut away by this change: the chart
status law (`design-system`, "A verdict-grouped chart wears the status law"):
"a genuine value literally reading 'no value' is a value (the stacked counts
bars keeping the no value bucket law's label-keyed merge of the two, its
recorded difference)"; and the no value bucket law (`web-ui-dashboards`, "The no
value bucket on the board"): "The stacked counts bars SHALL keep their
label-keyed merge of the two (a recorded difference between one widget's bars
and donut)". Both sentences date from `fix-no-value-groups-floor-and-legend`
(D7, the difference recorded when the pie went raw-keyed) and
`improve-dashboards-2` (the carve-out carried into the chart status law's
fix round 6). No doc under `DESIGN.md`, `web/STYLEGUIDE.md` or `docs-site/`
carries the sentence (grep 0 at `e040ccaf`): the specs alone move.

This is the fix-forward on C2 (`improve-dashboards-2`, archived
`2026-12-08-improve-dashboards-2`): one model's keys, one pin with its mutant,
two MODIFIED requirement blocks. Routine (AGENTS.md hard rule 2): the spec
review at opus, the code review at GLM by mutation, the opus UI review on the
re-shot finding cells (rule 8).

## What Changes

- **The identity goes raw; the print stays the printed label** (design 3).
  `countsModel` keys its level-1 columns, its deeper-level series and its cells
  by the RAW level values (the reserved key `''` and a genuine "no value" are
  two keys), and keeps the printed label as the display name everywhere a
  reader meets it: the axis data and the axis labels, the legend's text, the
  tooltip's lines and heading.
- **Two series that print the same label stay two series** (design 3 and 4):
  each series' engine identity, its `name` (and so its `id` through
  `seriesId`), is its raw key; the legend and the tooltip print it through the
  house's print (`valueLabel` per part), the pie legend's landed pattern. THE
  RECORD'S READING, MOVED ON THE ENGINE'S OWN SOURCE (laid before the spec
  review): the record would keep the printed `name` and make the `id` raw, and
  calls the legend "a check, not a change"; the vendored engine's
  `LegendModel._updateData` removes a duplicate legend NAME, so two printed
  names are ONE entry that toggles both marks — the merge again, one layer up.
  The raw name is what makes "two legend entries" true (design 4).
- **The pin, with its mutant** (design 5): the record's — the genuine and the
  reserved group side by side, first and middle order; the genuine mark in its
  hue, the reserved one muted; two marks; the counts 1 and 9, never 10 (and the
  middle order's 1 and 4, the finding's own numbers); the flat counts bar's
  triple kept; bars and horizontal bars; both themes; the legend's two entries
  and the tooltip's heading reading "no value" on the reserved column. The
  mutant: the printed key back. The existing stacked legs that pin the MERGE
  (`xAxis.data` of two columns for three buckets) are rewritten to the truth,
  as are nine more standing legs that read a stacked series' name as its
  printed label (design 3).
- **The two carve-outs are removed** from the main specs (design 6): each
  MODIFIED block is the current main text byte-exact at `e040ccaf` plus the
  cut and one scenario.
- **No token, wire, grammar, migration, doc or host-markup change.** The flat
  counts bar, the donut, the pie, the trend and the leaf path are untouched.
  Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: MODIFIED requirement "A verdict-grouped chart wears the
  status law" (the main spec's block at `e040ccaf` byte-exact, the carve-out
  parenthesis removed, one scenario added: "A literal 'no value' value and the
  reserved group are two columns and two series" — the genuine column and
  series in their hue and unmuted, the reserved muted, the two apart in the
  engine's order, bars and horizontal bars, flat at one level and banded under
  levels, in either theme).
- `web-ui-dashboards`: MODIFIED requirement "The no value bucket on the board"
  (the main spec's block at `e040ccaf` byte-exact, the label-keyed sentence
  replaced by the raw-key law for the counts bar, one scenario added: "A
  literal 'no value' value and the reserved group are two columns and two
  series in the counts bar" — the counts 1 and 9 and 1 and 4, distinct ids,
  two legend entries, the heading "no value", the flat triple as today).

## Impact

- **Code (by symbol; two zones, design 7):** Z1 `web/src/lib/dashboardCharts.ts`
  (`countsModel`; `renderPlot`'s legend block and `plotTooltip`'s series line,
  which print a series' raw name through `valueLabel`; `PlotSeries`'s doc).
  Z2 `web/tests/dashboardCharts.spec.ts` (the R3 pin's stacked legs rewritten,
  the new pin). `WidgetRenderer.vue`, the tokens, the pie builders,
  `bucketLeaves` and the journeys untouched.
- **Pins and mutants (design 5):** one pin, four legs (first order, middle
  order, the flat triple, the legend and the heading), both themes; the mutant
  (the printed key back at any of the three keys) reds the first and middle
  legs; a raw axis data reds the heading leg; a printed series name reds the
  legend leg; the bare fallback at the forced one-series legend reds the
  forced-legend leg.
- **Behaviour outside the dashboards:** none. `renderPlot` is the dashboards'
  alone, and its other families' series names are status words or metric names
  that never carry the reserved key (the print is a no-op for them).
- **Docs:** none carry the carve-out; the specs are the change's documents.
- **Visual evidence (rule 8, design 8):** the finding's own cells re-shot on
  the fixed build by the opus UI review (the genuine-value run seeded after a
  clean seed, first and middle order, bars and horizontal bars, both themes):
  two marks, 1 and 9 / 1 and 4. No new `.vis.ts` cell: the defect is in the
  option and the unit pin is the reproduction the repo keeps; the fixture (a
  run whose `label.suite` reads "no value") is not the suite's.
- **The order:** none. No in-flight change touches Z1 or Z2 (the ledger's
  queue read at `e040ccaf`: `openspec/changes/` holds the archive alone).

## Deferred

(None of the brief's. The legend's select-by-name residual closes with the raw
name, design 4. The lane's re-shot cells and the reviewer's probe scripts are
the lanes' own, never in the tree.)
