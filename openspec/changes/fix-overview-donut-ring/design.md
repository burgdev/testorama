# Design: fix-overview-donut-ring

## 0. The words, and the ruling

THE OWNER'S WORDS (verbatim): "I still see many issues." This change
answers one of them: the Run totals ring that paints a quadrant.

THE RULING: the slices are drawn about the svg's centre, by one inner
`<g transform="translate(50 50)">` between the mask-referencing group
and the `<path v-for>`. Nothing else in `StatusDonut.vue` moves: not
the geometry, not the sort, not the tokens, not the sweep. The design
basis is the archived `2026-11-22-fix-report-overview` DESIGN §2c
(Allure's geometry in a `0 0 100 100` viewBox) and the Allure parity
skill (rule 6: the vendored report is the oracle); the motion basis is
the design system's S6 (a transition over the draw token, reduced motion
through the token block), unchanged.

## 1. The mechanism, by symbol

`StatusDonut.vue` computes `slices` with `ringPie` / `ringArc`
(d3-shape's `pie()` and `arc()`). d3's arc generator emits its path
about the ORIGIN: the outer arc of the failed slice is
`M46.331,-12.232 … A50,50,0,0,1,30.181,39.864`, coordinates centred on
(0, 0). The template renders those paths as children of
`<g mask="url(#tor-donut-reveal)">` directly inside
`<svg viewBox="0 0 100 100">`; no element carries a translate. So the
ring's centre is the svg's top-left corner and the root svg clips
(overflow hidden) every point outside the viewBox.

Measured on the demo (fresh context, light, 1440): the wrap and the svg
are 144 × 144 at (705, 206) with the CTM scale 1.44, while the passed
path's screen rect runs x 633 → 742 and the failed path's 739 → 777:
three quarters of the ring outside the box. Only the quadrant
x ≥ 0, y ≥ 0 of d3's frame paints, which is 3 to 6 o'clock of the true
ring: there sit the tail of failed (74° → 146°, cut at 90°) and the head
of passed (146° → 360°, cut at 180°). Broken (0° → 37°) and skipped
(37° → 74°), the smallest counts sorted first from 12 o'clock, lie
entirely in the clipped part. Around the box's centre a 5° scan of the
mid-band paints 4 samples of 72.

The mask is innocent: at rest `getComputedStyle(.sweep)` reads
`stroke-dashoffset: 0px`, `stroke-dasharray: 314.159px`, and
`getTotalLength()` reads 313.65 (Chromium's measure of the r = 50
circle), so the dash is fully on. Removing the `mask` attribute, or
replacing the dash with a plain white rect, paints the same 4 samples.
Identical in both themes, both widths, both motion settings.

The defect was born in f9738d79 ("the Allure-true donut", the d3 port)
and survived because nothing measured the painted ring:
`donutParity.spec.ts` pins source strings, and `caseShellParity`,
`caseMasterDetail` stub the component.

## 2. The parity note: the oracle measured, and the trap

The vendored Awesome report (`/testruns/<run>/report/awesome/`, Allure
3.16) renders a status ring of 88 px for the same testrun. Its four
paths carry the IDENTICAL `d` strings ours do (failed
`M46.331,-12.232A2,2,0,0,1,48.833,-10.738`, broken
`M0.96,-47.909…`, passed `M25.708,40.438…`, skipped `M29.62,-37.667…`)
and sit inside `<g transform="translate(50, 50)">` (the package's pie
layer: `e("g",{transform:"translate("+i[0]+","+i[1]+")"`)`. Our port
reproduced the math to the digit and dropped the group translate. The
delta of this change is therefore none on these runs: after it, ours IS
the oracle's ring at 144 instead of 88 wherever no tie crosses the two
raw orders (design 3, P2).

THE TRAP (measured, and the reason the ruling names an INNER group): a
`userSpaceOnUse` mask region is read in the user space of the element
that references the mask. A `transform="translate(50 50)"` on the
masked `<g>` itself moves the mask region (and its sweep circle, drawn
at cx = cy = 50) along with the ring: the ring recentres and the mask
then reveals only its bottom-right quadrant, 19 of 72 samples, broken
and skipped still missing. The inner group keeps the mask in viewBox
space. The per-path transform (on each `<path>`) is the equivalent
shape; the pins accept both, the ruling names the group.

## 3. The pins and their mutants

What the tests pin (the mechanics are the implementer's, A4). The mount
pins live in a new `web/tests/statusDonut.spec.ts` (vitest, jsdom,
`@vue/test-utils`); the two source pins join `donutParity.spec.ts`
(the conformance law's pattern). Every mutant is run on a scratch copy
and is RED where the table says.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P1 | Centred: for every mix, each slice path's accumulated translate from itself up to the svg is (50, 50), equal to the sweep circle's `cx`/`cy` and the empty ring's; the group that references the mask carries no `transform` | the translate removed (the tip's template) | the sum reads (0, 0) |
| | | the translate moved onto the mask-referencing group (the trap) | the "no transform on the mask's group" line |
| P2 | Tiling, for every mix of the table below: the paths, keyed by status in `parts`' raw order, carry the expected strings for that mix (d3-shape with the geometry's four numbers over `parts`' raw order, the stable sort's tie-break; these equal the oracle's strings wherever the tied statuses keep their relative order in the oracle's `statusesList`, failed, broken, passed, skipped: so on 6 / 2 / 1 / 1, whose one tie is broken and skipped, and never when passed ties with failed or broken; the 6 / 2 / 1 / 1 run also pins the oracle's four measured `d` prefixes literally), each filled with its own status token; read from the `d`, their outer arcs run clockwise from 12 o'clock, the separations between neighbours are all equal, and the spans plus the separations close the full circle | the zero filter dropped (`d.count > 0` to `>=`) | a sliver path on the mixes with a zero |
| | | `unknown` riding unconditionally | an extra path on a mix without unknown |
| | | `.sortValues((a, b) => a - b)` to `(a, b) => b - a` | the order line: largest first from 12 |
| | | the arc's `padAngle` set to 0 (`.padAngle(0)`; removing the call is no mutant: the arc's default accessor reads the datum's pad) | the strings line |
| | | two equal counts swapped in `parts`' raw order (broken and skipped) | the strings line on the 6 / 2 / 1 / 1 mix (the stable sort keeps the raw order) |
| P3 | The mask at rest: the sweep's `stroke-dasharray` attribute is at least 2π times its `r`; the `.sweep` rule's rest offset is 0 and the dash-out sits only under `.donut-wrap:not(.mounted)` (source) | the dash array below the circumference | the numeric line |
| | | the rest offset set to the dash length | the source line |
| P4 | Reduced motion instant: the sweep's `transition` names `var(--tor-motion-draw)` and `var(--tor-ease-out)` and no literal duration; the file carries no `@keyframes` (source; the token block re-steps the draw token to 0ms under reduce) | a literal `600ms` | the pin |

P2's table: (6, 2, 1, 1) the demo run; (1, 1, 1, 1); (5, 0, 0, 0) one
full ring, no seam; (0, 0, 0, 3) skipped alone; (3, 1, 0, 0) a zero
segment beside a zero; (1, 1, 0, 1) a zero between two non-zero; plus
`unknown: 2` on (1, 1, 0, 1); and (0, 0, 0, 0): no path, the empty
ring about the centre, the centre reading the empty value.

The existing conformance pins (the four numbers, the sort, the fill
token, the floor rule) stay as they are.

## 4. The UI review's oracle (opus, on the pairs)

The cells: the demo runs `run_01M85SK6HC2J28W79PPMHGTJ4S` (6 / 2 / 1 /
1), `run_01M85SK6RRBD335YVVDA65N0Z0` (8 / 0 / 0 / 0, one full ring)
and `run_01M85SK6P075PGQ8G4GA0TN0VX` (7 / 0 / 0 / 1); the report
overview at 1440 and at 390 (the run-summary sheet, `#summary`); both
themes; both motion settings; and the case overview's ring once. The
pair: the Awesome header ring at `/testruns/<run>/report/awesome/` on
the same run, at 1440, both themes.

The readings, from the diagnosis's script (`repro.mjs`, its scan and
its DOM facts) on the AFTER:

- every slice path's screen rect lies inside the svg's 144 box, about
  its centre (the centre figure's centre, the ring's centre);
- the mid-band scan at rest paints at least 68 of 72 samples, with all
  four fills present on the 6 / 2 / 1 / 1 run (the unpainted samples
  are the pads; painted means a chroma above the card background's, the
  dark skipped slate's 26 included: `coverage()`'s `s > 30` reads 64 in
  dark and is not the reading (the AFTER shape measures 71 of 72 in
  both themes)), one unbroken ring on the 8 / 0 / 0 / 0 run;
- under reduce the first painted frame is complete; with no preference
  the ring is partial at about 150 ms and complete by 700 ms (the
  sweep still earns its place);
- ours reads as the Awesome ring on the same run: the same four slices
  in the same order, the same separations, the rounded ends; the one
  difference is the size (144 against 88, ruling 2c).

## 5. Zones, order, risks

Zones: `web/src/components/report/StatusDonut.vue` (sole owner: this
lane), `web/tests/statusDonut.spec.ts` (new),
`web/tests/donutParity.spec.ts` (two source pins),
`web/tests/visual/__screenshots__/keyViews.vis.ts-snapshots/report-{light,dark}-linux.png`
(refreshed at the landing: the lane's `dev visual update` in task 4.4,
the master landing the two files by strict pathspec and re-checking `dev
visual` on the committed tree; shared by protocol with
unify-defects-runs-anatomy's PAR-N, which names the same files: whoever
lands second refreshes once); the `cases-{light,dark}-linux.png` pair
(the Case health card's ring, landed refreshed by the code review's
ruling of round 1), the change directory. Not touched: the
two callers (healed by the one change), the tokens, `ui/**`, the
vendored package. Order: none; the change is self-contained and small
(A14's cap admits it).

Risks: none to the API or the schema. Three observations OUT OF SCOPE,
recorded so they are not lost: the mask id `tor-donut-reveal` is fixed
per document (two rings on one surface would share the first's mask;
today each surface wears one ring); the tie-break: d3's stable sort
keeps the RAW order among equal counts, the oracle's is `statusesList`
(failed, broken, passed, skipped, unknown) and ours is `parts` (passed
first), so on a passed/failed or passed/broken tie the oracle lays
failed or broken first from 12 o'clock and ours lays passed first
(f9738d79's order: the owner's ruling to align or keep, not this
change's), and the dark theme's skipped segment is the oracle's own
low-chroma slate (`103,114,129` on `20,27,27`), parity rather than
drift.
