# Fix the summary ring's tie order: among equal counts, Allure's order; the Case health sentence names unknown

## Why

THE FINDING (opus's re-confirmation of 2026-12-07, its A-1 and A-2; the
record `_work/briefs/reconfirmation-2026-12-07-small-opus.md`, read at
`2725bd55`).

**A-1, the tie order.** The summary ring (`StatusDonut.vue`) sorts its
slices smallest first with d3-shape's `pie()`, whose sort is stable:
equal counts keep the RAW order of the input list. The oracle's input
list is `statusesList` (`@allurereport/core-api` 3.22.1,
`constants.js`: failed, broken, passed, skipped, unknown; the vendored
Awesome bundle carries it as `bA`, and its ring builds its data over
`bA.filter(...)`); ours is `parts`, passed first, from the port
`f9738d79`. The two lists differ in one relation only, passed's place
against failed and broken: whenever passed ties failed or broken, the
oracle lays failed or broken first from 12 o'clock and ours lays passed
first. The archived `2026-12-06-fix-overview-donut-ring` recorded this
as "the owner's ruling to align or keep" (its design 5). That framing
is the defect: AGENTS.md hard rule 6 makes matching Awesome the default
when we have no reason to differ, and no reason is recorded. Aligning
needs no ruling; keeping the drift would.

Measured with the oracle's own math (design 1): the per-status path
strings are identical on every mix without a crossing tie (the demo's
report cells and the cases window) and differ on every crossing tie.
Nothing on the demo moves; and three rows of the existing test table
(the 1 / 1 / 1 / 1, the 1 / 1 / 0 / 1 and the unknown-riding rows) pin
OUR strings today, not the oracle's.

**A-2, the rider.** The Case health ring's accessible sentence
(`donutAria` in `CaseOverview.vue`) names passed, failed, broken and
skipped; the ring it labels paints the unknown count too (`:unknown` is
passed to the ring). The accessible name omits a painted slice and its
counts do not sum to the window (opus's reading on the demo: 21 of 42).

## What Changes

- **Ruling: the ring's slices are ordered by `statusesList`.**
  `parts`' raw list becomes failed, broken, passed, skipped, unknown.
  The sort, the geometry, the zero-count ruling, the filter, the sweep,
  the props and both callers do not move. Among equal counts the ring
  now reads, from 12 o'clock, failed, then broken, then passed, then
  skipped, then unknown, as the oracle's does.
- **The drift is retired from the record as ALIGNED.** This proposal and the CHANGELOG line carry the retirement: aligned by this change; parity is the default; no ruling was needed. The archived design stands as history (the archive is never edited: the ledger's ruling of 2026-12-07).
- **The pins.** The crossing tie (passed 3, failed 3, broken 1) is
  pinned with the oracle's literal strings and order (broken, failed,
  passed); the existing P2 table's literal order moves with the
  component, so its three tied rows turn to the oracle's strings (red
  first, never weakened: the demo run's four literal prefixes and every
  other row stay); a conformance pin reads the oracle's raw order from
  the vendored bundle and ours from the source.
- **The rider: the sentence names every painted count.** `donutAria`
  carries `N unknown` when the window has unknown cases (opus's exact
  patch, one string); a window without unknown keeps the sentence it
  carries today. Pinned, with its two mutants.
- Unchanged, by ruling: the demo cells' strings and the visual
  baselines (no demo testrun or window carries a crossing tie).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-reports`: ONE requirement MODIFIED (the summary ring's law,
  "The summary ring paints every verdict about the centre", in the main
  spec since the archived donut change: it gains the tie order and one
  scenario, the crossing tie); ONE requirement ADDED (the ring's
  accessible sentence names every painted count, unknown included: no
  requirement covers the sentence today).

## Impact

- Zones (design 4): `web/src/components/report/StatusDonut.vue` (the
  raw list's order, one head-doc line),
  `web/src/components/case/CaseOverview.vue` (`donutAria`, one string),
  `web/tests/statusDonut.spec.ts` (the literal order, the crossing-tie
  row and its literal pin), `web/tests/donutParity.spec.ts` (the
  conformance pin), `web/tests/caseShellParity.spec.ts` (the sentence's
  pin, in its honest-window block),  the change directory.
- Not touched: the geometry, the sort, the sweep, the tokens, `ui/**`,
  the vendored package, the API, the schema, the server,
  `RunOverviewView.vue` (its ring is passed no unknown and names the
  four it paints).
- Visual: no baseline refresh is expected (no demo cell carries a
  crossing tie); `dev visual` confirms, run before the pair's testrun is
  seeded. The pair for the UI reading needs ONE crossing-tie testrun,
  seeded through the public wire (design 4).
- Review tiers: spec opus (two rounds at most, A5); code GLM by
  mutation (a routine fix, A9, as the archived donut change); the UI
  reading opus on the pair (hard rule 8: a UI change is visually
  verified with screenshot evidence).
