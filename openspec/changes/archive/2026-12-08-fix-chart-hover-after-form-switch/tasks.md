# Tasks: fix-chart-hover-after-form-switch

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The visual suite runs through the root justfile's `visual` recipe (`dev visual`), never a bare `playwright`. The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Five zones (design 7); no in-flight change touches them. THE ORDER IS RED FIRST: the unit pin (Z2) and the cell (Z3) are written and run RED on the tree before Z1's entry or Z5's guard exists — both guards absent is the one tree on which the hover's cases red — and their counts recorded; then Z1 and Z5; then the unit pin green; then the doc line.

## 1. Z1 and Z5: the motion block and the builder's guard

- [x] 1.1 `chartAnim()` (`web/src/lib/echartsCore.ts`): under reduced motion (`reducedMotion()`) the returned block carries `stateAnimation: { duration: 0 }`; at the default motion it carries no `stateAnimation` key; the return type names the entry; the doc comment states the law and its why (the chart's hover states instant under reduced motion; a morph at a zero update duration must never start from a fill the state transition rewrote — design 2, design 4).
- [x] 1.2 The guard (`web/src/lib/dashboardCharts.ts`, design 4): the four sites that write `universalTransition: true` on a series — `renderPlot`'s `base`, `pieOption`, `leveledPieOption`'s `ring`, `metricLineOption` — write it from the same motion probe, `MOTION.update > 0`, evaluated per build as `ANIM()` is (a literal read at each site, or one helper the block's home exports; typed); the comment at the sites (or the helper's doc) states the why: `animateElementStyles` has no zero-duration guard, and a one-keyframe colour track writes a fill the canvas cannot parse.
- [x] 1.3 Nothing else: `MOTION`, `reducedMotion`, `useChartTheme`, `CHART_LANGUAGE` and `SERIES_EMPHASIS` untouched; the builders' option shapes otherwise as they are; `WidgetRenderer.vue` (the `VChart` mount, the `option` computed) untouched.

## 2. Z3: the visual cell (`web/tests/visual/dashboardsHoverAfterSwitch.vis.ts`)

- [x] 2.1 The cell per design 6: the scratch board of the tooltip cell's shape (`counts-bar` over runs by verdict, `display: { form: 'bars' }`), deleted BY NAME before the create, in the body's `finally` and in an `afterEach`; per theme: the three guards (the card and its canvas whole inside the viewport, `elementFromPoint` at the hover point the canvas, the chart settled), the FIRST hover proven by the tooltip's overlay colour (the tooltip cell's measure), the switch by testid (`widget-form-w1`, its `horizontal-bars` item) with the trigger's name read back, the three `getImageData` reads (rest with the pointer parked away, a hover on the `failed` row, away again); each of the first two rows' fills counted by exact colour against the scheme's entries, the floors set from a clean run and stated in the file's header; the header names the binding (the suite's `prepareView` emulates reduced motion; the defect lives there alone).
- [x] 2.2 The RED run on the tree before 1.1 and 1.2, counts recorded per theme (`passed`'s count at zero), and the GREEN run after; both in the handoff beside the finding's shots (`HV-*-0`, `HV-*-rest6s`, `HH-h1-*-0`), the UI review's evidence (hard rule 8).

## 3. Z2: the unit pins (`web/tests/chartHoverAfterSwitch.spec.ts`, new)

- [x] 3.1 P1 (design 5): `chartAnim()` under the `matchMedia` stub for `prefers-reduced-motion: reduce` (the `dashboardChartForms.spec.ts` precedent) carries the zero state animation; at the default motion none.
- [x] 3.2 P2 (design 5): the vendored `echarts` in its server-side mode (the SVG renderer, a `null` host, `ssr: true`; real timers for the engine's frames and its 300 ms state transitions; the suite's jsdom; a `node` docblock only if it must, and there `ssr: true` is load-bearing (design 5)), fed a verdict counts bar's Bars and Horizontal bars options from `countsBarOption` itself: `highlight` on one datum, `downplay`, a wait past the state transition, then the horizontal option by a plain merge (the defect holds under every merge plan probed — design 2), under reduced motion; a second case: the Bars option again with one count changed (a data update), the same assertion; a third case, no hover: a two-level grouping's Bars option (the deeper level no status, so the hues are the index-keyed fallback), then the option again with a group appearing first, every datum's element read; the assertion reads the datum's element (`getData().getItemGraphicEl`) and its `style.fill`: it parses and equals the datum's hue (the third case: its new hue).
- [x] 3.3 P4 (design 5): every series the four builders emit (a builder that reaches each site) carries `universalTransition` false under the stub, true at the default motion.
- [x] 3.4 The mutants, logged (A9): the entry dropped from the block (P1 red; P2 and P3 green — the guard holds the hover's path); the entry left outside the reduced-motion branch (P1 red); the guard dropped, the literal `true` back at the four sites (P4 red; P2's third case red on `rgba(0,0,0,NaN)`, its hover cases green — the entry holds them); both dropped, the tree before the fix (P2's every case and P3 red: the red-first runs themselves); each restored, green.

## 4. Z4: the doc line (`DESIGN.md`)

- [x] 4.1 The "Motion and status" bullet: the clause appended to "at the chart update duration (200ms; 0 under reduced motion)" — under reduced motion the chart's hover states (the engine's `stateAnimation`) are instant too and the form switch's morph does not run (design 7).

## 5. The gates

- [x] 5.1 The unit slice by file, the by-hand form above: `tests/chartHoverAfterSwitch.spec.ts` green whole, and `tests/dashboardCharts.spec.ts` and `tests/dashboardChartForms.spec.ts` green beside it (the block's and the builder's readers).
- [x] 5.2 The cell through the suite's recipe (`dev visual`): green after 1.1 and 1.2; the suite's count one more than before. (by hand on a clean seed: the suite never runs through its installing recipe in a lane; the count 36 to 37 read from the listing and the cell green four times)
- [x] 5.3 `dev build` and `dev check` (the lane gate) green. (by hand: the hand build stood in; the lane never runs the installing recipes)
- [x] 5.4 `openspec validate fix-chart-hover-after-form-switch --strict` green.
- [x] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 5.6 `./devtool typos` green.
- [x] 5.7 The web gates at the landing, named for the master's committed-tree check: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); this change's web surfaces: `lib/echartsCore.ts`, `lib/dashboardCharts.ts` and the two new test files.
- [x] 5.8 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [x] 6.1 The reviews at design 8's tiers; the spec review rules design 3's departure first (the brief's reset against the motion block); the owner's ruling on the second guard stands RECORDED (design 8: taken in this change — both paths cured, no visible morph dropped under reduced motion); a fix round answers a fix-first; the code and UI reviews in parallel (A10). (on the fallback while Claude was closed; opus and sonnet re-confirm at the 21:20 reset)
- [x] 6.2 The MODIFIED blocks re-verified byte-exact against the main spec as the landing finds it (cut at `bbdbd226`; the additions: the four scenarios in web-ui-dashboards, the one paragraph and the two scenarios in design-system, nothing else).
- [x] 6.3 The ledger line (A12): O1 of the spot check closed by this change's commit.
- [x] 6.4 Archive the change.
