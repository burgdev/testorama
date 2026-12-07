# Design: fix-donut-tie-order

## 0. The words, and the rule

THE FINDING (opus, verbatim, A-1): "Design 5 calls the tie order 'the
owner's ruling to align or keep'. AGENTS.md rule 6 makes parity the
default when we have no reason to differ. Aligning therefore needs no
ruling; keeping the drift would. No reason to differ is recorded. The
head doc's own reason ('the small failure slices sit together where the
eye starts') argues for failed and broken first among ties."

THE RULE (the master's, verbatim): "the ring's slices ordered by
`statusesList` (the oracle's order), the tie-break drift retired from
the record as ALIGNED; the tied case pinned (the crossing tie: passed 3,
failed 3, broken 1: ours broken-passed-failed today, the oracle
broken-failed-passed); the existing pins that read ours in the old order
adapted, never weakened; the aria label names every count the ring draws
incl. unknown (its pin with its mutant)."

## 1. The mechanism, by symbol

`StatusDonut.vue`: `parts` builds `raw` passed first and keeps
`d.count > 0`; `slices` hands it to `ringPie`, d3-shape's `pie()` with
`.sortValues((a, b) => a - b)`. The sort runs on the index array with
`Array.prototype.sort` (stable since ES2019), so equal counts keep the
raw order; the oracle's bundle sorts the same way (the record:
`p.sort((e,n)=>t(g[e],g[n]))`).

The oracle's raw order: `@allurereport/core-api` 3.22.1 `constants.js`
exports `statusesList = ["failed", "broken", "passed", "skipped",
"unknown"]`; the vendored `app-4b6bc06b227d316516c2.js` carries it as
`bA` (`const r=["failed","broken","passed","skipped","unknown"]`), and
its ring builds
`r.bA.filter((t=>!!e?.[t])).map((t=>({status:t,count:e[t]})))` before
the same `pie().padAngle(.03).sortValues(((e,t)=>e-t))` (the archived
change's design 2 measured the identical `d` strings). Truthiness and
`> 0` are one filter for counts.

The two lists differ in one relation only: passed's place against
failed and broken. Every other pair keeps its relative order in both.
Computed with the oracle's four numbers (inner 40, outer 50, corner 2,
pad 0.03) over both lists:

| Mix (passed / failed / broken / skipped / unknown) | Clockwise from 12 o'clock, ours today | The oracle | Strings |
|---|---|---|---|
| 6 / 2 / 1 / 1 (the demo's report cell) | broken, skipped, failed, passed | the same | the same |
| 8 / 0 / 0 / 0 and 7 / 0 / 0 / 1 (the other cells) | one ring; skipped, passed | the same | the same |
| the cases window | no crossing tie (passed-dominant by the seed's latest statuses) | the same | the same |
| 1 / 1 / 1 / 1 | passed, failed, broken, skipped | failed, broken, passed, skipped | DIFFER |
| 1 / 1 / 0 / 1 | passed, failed, skipped | failed, passed, skipped | DIFFER |
| 1 / 1 / 0 / 1 / 2 | passed, failed, skipped, unknown | failed, passed, skipped, unknown | DIFFER |
| 3 / 3 / 1 / 0 (the crossing tie) | broken, passed, failed | broken, failed, passed | DIFFER |
| 3 / 2 / 2 / 0 (failed ties broken) | failed, broken, passed | the same | the same |

Three DIFFER rows are rows of the archived P2 table: `expectedSlices`
computes their strings over the test's OWN passed-first literal, so
today they pin ours, not the oracle's (the archived design 3 said so:
"equal to the oracle's strings wherever the tied statuses keep their
relative order in the oracle's `statusesList`"). Moving the literal is
the red-first of this change; the qualifier retires with it.

THE CROSSING TIE'S STRINGS (the oracle's; ours today hands the middle
string to passed and the last to failed):

- broken, 0° → 52.41°: `M0.96,-47.909A2,2,0,0,1,3.084,-49.905`
- failed, 52.41° → 206.21°: `M38.549,-28.463A2,2,0,0,1,41.426,-27.998`
- passed, 206.21° → 360°: `M-22.018,42.56A2,2,0,0,1,-24.804,43.414`

The rider: `CaseOverview.vue`'s `counts` counts a case with no
`currentStatus` as unknown, the template passes
`:unknown="counts.unknown"` to the ring, and `donutAria` names four.
`RunOverviewView.vue` passes no `unknown` and names the four it passes:
whole, not this change's.

## 2. The change

1. `StatusDonut.vue`: `parts`' raw list in `statusesList` order. The
   head doc's sort sentence gains the tie law with its citation (the
   core-api constant, the bundle's `bA.filter`). Nothing else in the
   component moves.
2. `CaseOverview.vue`: `donutAria`'s template literal carries opus's
   exact patch: `` skipped` `` becomes
   `` skipped${counts.value.unknown ? `, ${counts.value.unknown} unknown` : ''}` ``.
   The clause is conditional on purpose: the four-status sentence is
   the landed, reviewed copy (the A5 qualifier rides it) and most
   windows carry no unknown; the conditional leaves every such window's
   accessible name as it is.
3. The record: the retirement lives in this change's proposal and the CHANGELOG line: aligned by this change; parity is the default, hard rule 6; no ruling was needed. The archived design is never edited (the ledger's ruling of 2026-12-07): its section 5 observation stands as history, its "owner's ruling to align or keep" superseded here.

## 3. The pins and their mutants

Mechanics are the implementer's (A4). P1 to P4 of the archived design
stay as they are.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P5 | The crossing tie (passed 3, failed 3, broken 1) joins P2's table, so the strings line and the order line cover it; and one literal line: broken's `d` begins `M0.96,-47.909`, failed's `M38.549,-28.463`, passed's `M-22.018,42.56`; clockwise from 12 o'clock: broken, failed, passed | `parts` back to passed first (the tip's order) | the literal line: failed reads the passed position's string |
| P2, adapted | `expectedSlices`' literal is `statusesList`; the three tied rows expect the oracle's strings; the demo run's four literal prefixes and every other row stay as they are | the same mutant | the strings line and the order line on 1 / 1 / 1 / 1, 1 / 1 / 0 / 1, 1 / 1 / 0 / 1 / 2 and 3 / 3 / 1; the demo's four prefixes stay green (no crossing tie: no demo string changes) |
| | | two equal counts swapped in the raw list (broken and skipped: the archived mutant) | the strings line on 6 / 2 / 1 / 1 |
| P6 | Conformance, source: the vendored bundle's ring builds its data over `bA` by `filter` then `map`, `bA` being the five statuses in `statusesList` order; and the `status:` entries of our `parts` raw list read in that order | our raw list in any other order | the order line |
| P7 | The sentence: the case overview mounted over a window of N cases of which k unknown (k > 0), the ring's `aria-label` (role img, inside the overview pane) carries `k unknown` beside the four counts, and the named counts sum to N; with k = 0 the sentence carries no unknown clause | the clause dropped (the tip's string) | the `k unknown` line and the sum (N − k) |
| | | the conditional made unconditional (`0 unknown` on every window) | the k = 0 leg |

Red first: P5, P6 and P7 are red on the tip; P2's strings and order
lines are red on the tip once its literal has moved, green after. One
change is NOT a mutant: reordering the test's literal together with the
component keeps P2 green, and P6 is the pin that reads the bundle, so
the pair cannot both drift.

## 4. Zones, the evidence, the risks

Zones: `web/src/components/report/StatusDonut.vue`,
`web/src/components/case/CaseOverview.vue`,
`web/tests/statusDonut.spec.ts`, `web/tests/donutParity.spec.ts`,
`web/tests/caseShellParity.spec.ts` (sole owner: this lane),  the change directory. Not touched: `RunOverviewView.vue`,
the tokens, `ui/**`, the vendored package, the visual baselines. Order: none; self-contained (A14's cap). ARCHIVE ORDER: the micro (`fix-micro-2026-12-06`) archives first; this delta then folds ONTO the main spec as it stands then, keeping the micro's two clauses (its region SHALL clause and the mask scenario's AND line). Had this change archived first, the micro's fold keeps the tie sentence and the crossing-tie scenario. A MODIFIED fold replaces the whole block: never over a stale base.

The evidence (hard rule 8): no demo cell changes, so `dev visual` runs
on the aligned build BEFORE the pair's testrun exists and stays green
with no refresh; a red cell stops the lane. The pair needs ONE
crossing-tie testrun, seeded through the public wire the demo seed uses
(create, results with three passed, three failed and one broken,
finish): ours at its report overview and the Awesome report at
`/testruns/<id>/report/awesome/`, the same run, 1440 and 390, both
themes, with each DOM's slice order (by fill token) and `d` strings
logged beside the screenshots; the run is hidden afterwards through the
product's own hide, so no other lane's cell moves.

Risks: none to the API or the schema. Observations OUT OF SCOPE,
recorded: the mask id is per document (the archived design's); the run
overview's sentence names its four statuses at zero too (the landed
copy: the zero-count ruling is the ring's, not the sentence's).
