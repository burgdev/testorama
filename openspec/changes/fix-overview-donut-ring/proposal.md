# Fix the Run totals ring: every verdict paints, about the centre

## Why

THE OWNER'S WORDS (verbatim, the standing ask): "I still see many
issues."

Seen by opus and by the master on the landed demo (build 09998b6f):
the report overview's "Run totals" donut (`StatusDonut.vue`) draws only
part of its ring. On the 6 passed / 2 failed / 1 broken / 1 skipped run
the failed and passed arcs show, the broken and skipped arcs do not,
and the ring is a band along the top and left edges of its box instead
of a ring about the centre figure. Both themes, 1440 and 390, with and
without reduced motion (opus's shot:
`$HOME/.tmp-ci/reconf-opus/shots/donut-no-preference-1440.png`).

The diagnosis (reproduced on the demo `http://127.0.0.1:8670` with a
fresh-context Playwright script, `$HOME/.tmp-ci/donut-repro/`; its
report and shots ride with the spec):

- **The data is whole.** All four `<path>`s are in the DOM with valid
  `d` strings and resolved fills; the four numbers, the ascending sort
  and the pads match the oracle to the digit.
- **The mechanism is one missing attribute.** `ringArc` is d3-shape's
  `arc()`, which emits its path ABOUT THE ORIGIN; the template drops
  those paths into `<svg viewBox="0 0 100 100">` with no translate. The
  ring's centre therefore sits on the svg's top-left corner, and the
  root svg clips everything outside the viewBox: only the quadrant that
  holds the tail of failed and the head of passed paints. The two
  smallest slices (broken, skipped: sorted first from 12 o'clock) fall
  entirely in the clipped three quarters.
- **The reveal mask is innocent** (opus's suspect). At rest the sweep's
  `stroke-dashoffset` is `0px` and Chromium measures the circle at
  313.65 against the 314.16 dash, so the dash is fully on; removing the
  `mask` attribute paints the same pixels.
- **The parity gap is exactly that attribute.** The vendored Awesome
  report's status ring for the same testrun emits the IDENTICAL `d`
  strings (failed `M46.331,-12.232A2,2,0,0,1,48.833,-10.738…`) inside
  `<g transform="translate(50, 50)">`. Our port (f9738d79, "the
  Allure-true donut") carried Allure's math and dropped its group
  translate; nothing measured the painted ring since (the conformance
  spec pins source strings, every other donut test stubs the component).

## What Changes

- **Ruling 1: the slices are drawn about the svg's centre.** One inner
  `<g transform="translate(50 50)">` between the masked group and the
  `<path v-for>` (the oracle's own shape). The translate goes NOT on
  the group that references the mask: a `userSpaceOnUse` mask region is
  read in the referencing element's user space, so a translate there
  moves the mask with the ring and leaves only one quadrant revealed
  (measured: 19 of 72 samples; the design carries the trap).
- **Unchanged, by ruling:** the geometry (inner 40 / outer 50 / corner
  2 / pad 0.03, ascending sort from 12 o'clock), the chart-fill tokens,
  the zero-count ruling, the empty ring, the centre figure and its floor
  rule, the draw sweep and its reduced-motion law, the props and both
  callers.
- **The pins:** the ring tiles the full circle for every verdict mix
  including a zero segment; the slices are centred and the
  mask-referencing group untransformed; the mask complete at rest;
  reduced motion instant. Each with its mutants.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-reports`: ONE requirement is ADDED to the capability, the
  summary ring's law (every verdict paints about the centre; the ring
  tiles the full circle for every mix; the reveal completes at rest and
  instantly under reduced motion). The capability carries no ring
  requirement today; the ring's geometry rulings live in the archived
  `2026-11-22-fix-report-overview` DESIGN §2c and are restated there,
  not moved.

## Impact

- `web/src/components/report/StatusDonut.vue`: one element and one
  attribute in the template, one comment line in the head doc. Sole
  owner: this lane. Both callers (`RunOverviewView.vue`,
  `CaseOverview.vue`) are healed by the one change and are not touched.
- `web/tests/statusDonut.spec.ts` (new): the mount pins. Two source
  pins join `web/tests/donutParity.spec.ts` (P3: the sweep's dash
  against its circumference and the rest rule; P4: reduced motion
  instant).
- The two `report` visual baselines
  (`web/tests/visual/__screenshots__/keyViews.vis.ts-snapshots/report-{light,dark}-linux.png`),
  refreshed once because the ring now paints about the centre (design
  5, task 4.4); shared by protocol with unify-defects-runs-anatomy's
  PAR-N. The two `cases` baselines (`cases-{light,dark}-linux.png`:
  CaseOverview's Case health card wears the same ring) land refreshed
  with them, by the code review's ruling (round 1).
- `openspec/changes/fix-overview-donut-ring/` and its
  `specs/web-ui-reports/spec.md`; the ledger line at the landing.
- Not touched: the tokens, `ui/**`, the vendored package, the API, the
  schema, the server.
- Review tiers: spec opus (two rounds at most, A5); code GLM for a
  routine fix, by mutation (A9); UI opus on the pairs, both themes, 1440
  and 390 (A10, in parallel with the code review).
