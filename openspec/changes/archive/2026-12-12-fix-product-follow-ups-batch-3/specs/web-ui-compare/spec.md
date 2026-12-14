# web-ui-compare Specification

## MODIFIED Requirements

### Requirement: History mode is case-scoped
The history rail SHALL is THE TEST'S OWN attempts (one row per run: run
identity, date, status, the HistoryKeyPicker's label chips) — never
the whole-run case list. Base defaults to the attempt the user came
from. The run-scope pairing stays reachable as the toolbar link
"Compare whole runs" (the existing testrun-compare page, outside the
mode switch). Filters: status chips (multi), "Differs from base"
(status or message vs the base), branch/env run-property facets, the
history token grammar over the loaded attempts.

HISTORY ROW GEOMETRY AND COMPACT WRAP (openspec
fix-product-follow-ups-batch-3, item 7, closing UI review P2-2 and P2-3
on `CompareModeView`): `.cmv-setbase` ("Set as base") SHALL stay on one
line (`white-space: nowrap`) inside a `.cmv-hist-lead` wide enough to
fit it without wrapping (`78px`), keeping desktop history rows uniform
in height; `.cmv-hist-dims` SHALL render only when dimension chips are
present so empty rows lose no trailing gap; `.cmv-hist-main` SHALL clip
its own overflow; and at the compact tier (`@media (max-width: 640px)`)
`.cmv-hist-row` SHALL wrap `.cmv-hist-meta` (and `.cmv-hist-dims` when
present) onto a second line aligned flush under `.cmv-hist-main`
(`padding-left: calc(78px + 16px + 24px)`, matching `.cmv-hist-lead`,
the two 8px gaps, and the 24px `.cmv-hist-status`), so the base row's
`"this attempt"` mark never overlaps the duration and the run link stays
readable with non-zero width.

#### Scenario: the rail and the link

- **WHEN** history mode opens from a result
- **THEN** the rail lists that test's attempts across runs, the base
  mark rides the anchor attempt, and "Compare whole runs" links to
  /testruns/{run}/compare

#### Scenario: History rows stay single-line on Set as base and never overlap at 390

- **WHEN** history mode renders at 1440 and at 390 in both themes
- **THEN** `"Set as base"` renders on 1 line at both widths (before this
  change it wrapped to 2 lines, `38px` tall, bloating non-base rows to
  `47px` against the base row's `34px`), and at 390 on the base row the
  `"this attempt"` mark has `0 px` overlap with `.cmv-hist-meta`
  (before this change: `14 px` overlap), `.cmv-hist-run` has non-zero
  readable width (before this change: `0 px` clipped), `.cmv-hist-meta`
  aligns flush under `.cmv-hist-main`, and the page does not overflow
  `390 px`; dropping `white-space: nowrap` or narrowing `.cmv-hist-lead`
  back to `70px` restores the 2-line wrap and reds the pin, and dropping
  the `@media (max-width: 640px)` wrap restores the `14 px` overlap and
  zero-width run clip and reds the 390 journey cell
