# Tasks: improve-web-performance

Rulings (R1 to R14), pins (P1 to P27) and mutants are in `design.md`. Each cell
is written first and seen red, then the code. Focused cells run through the
devtool; `dev lint` runs once, at the end. The implementer never commits. The
three lots land apart: each is whole without the next, and each lands with its
own cells green and no red cell of a later lot in the tree.

| Lot | Pins | Requirements it makes true |
|---|---|---|
| 1, with 5.0, 5.1 and 5.3 | P1 to P11, P21, P22, P25 to P27; of P19 the input and the scroll | the windowed tree; the search over it; the styles; the windowed list; the input; the scroll; Motion system; the motion probe; the box measured first; the scale family's precondition |
| 2 | P12 to P15, P18, P20, P23; of P19 the largest paint | the first load; the search index; the script budget; the largest paint; the phone head; where budgets are counted |
| 3 | P16, P17, P24 | the early request |

Tasks 1, 5.2, 6 and 7 run in every lot, for that lot's rows. The change stays
open, its deltas unapplied, until the last lot lands or leaves.

## 0. The order

- [ ] 0.1 Lot 1 starts only when lot 3 of `simplify-ui-words` and part B of the
      test view have landed: both hold `TestRunReportView.vue`. The base is that
      `main`, and the before side is taken on it.

## 1. The before side

- [ ] 1.1 Write `web/tests/journey/web-performance.e2e.ts` (the counts) and the
      new legs of `scale.e2e.ts` (the clocks), and run both on a build of the
      base: the reds saved with their numbers. The base has moved since the
      design's tables, so the script per view is taken again beside
      `acc352f3`'s. A view that grew by what landed between the two moves its
      budget by that difference, once, with both numbers in the handoff and
      before the first cell of lot 2; no budget moves later for a red cell.
      Lot 1a: `web-performance.e2e.ts` (the counts) written; red on the spec's
      budgets `counts-spec-budgets-red-base.log` and `-main.log`, green with the
      named numbers `counts-green-base.log` and `-main.log`; bytes before and
      after the base moved are in the handoff. The clock legs are 5.2's (lots 1b
      and 2). Logs: `~/.tmp-ci/perf-impl-logs/`.
      Lot 1b: the report's input and scroll legs written; red on the base
      `scale-p19-base.log`, every value within its limit at the tip
      `scale-p19-tip.log` (no record, so no timed verdict). Logs:
      `~/.tmp-ci/perf-impl-1b-logs/`.
      Lot 2: the late-part, search, small-read and phone-head cells written and
      red on the base `red-e2e-lot2-base.log` (the test case's head already
      held there); the largest paint legs written, desktop and phone, base and
      tip in turn `paint-ab-final.log`, the slow phone `paint-slow-base.log`
      and `paint-slow-tip.log`. Logs: `~/.tmp-ci/perf-impl-lot2-logs/`.
- [ ] 1.2 Write the unit cells for P5, P6, P9, P10, P13 and P16 and see them
      red.
      Lot 1b: P5, P6, P9, P10 and P11 red on the base
      `red-unit-p5-p6-p10-base.log`, `red-unit-tree-base.log`; P13 and P16 are
      lots 2 and 3.
      Lot 2: P13 in `latePart.spec.ts` (the base has no such module, so it is
      seen red under `mutant-p13-held-without-attrs.log`) and in the chart cell
      of `web-performance.e2e.ts`.
- [ ] 1.3 Shoot the base's report at 1440 and 390, both themes: the tree at
      rest, a level opened, a capped level, the flat list, a test open, the tag
      menu, a chart attachment, the Defects tab. The after side uses the same
      recipe.
      Lot 1b: `web/tests/journey/tree-window-capture.mjs`, both sides by one
      run: 64 pairs, no pixel differs (`evidence.log`; the manifest under
      `_work/shots/improve-web-performance/`). The tag menu and a chart
      attachment are lot 2's surfaces and are not shot.
      Lot 2: `web/tests/journey/late-parts-capture.mjs`, both sides by one run
      (`capture-final.log`; the manifest under
      `_work/shots/improve-web-performance/`).

## 2. Lot 1: the tree and what repaints

- [x] 2.1 `virtualList.ts`: a bounded window with true spacers before the
      scroller is known and while the container has no box (R3; P5, P6). The
      three lists that use it today keep their cells green.
      `virtualList.spec.ts`; red `red-unit-p5-p6-p10-base.log`, green
      `unit-related.log`.
- [x] 2.2 `ResultsTreeSidebar.vue` and `TreeNodeRow.vue`: one flat list of open
      rows, windowed; leaf numbers in one pass; level, position and set size
      (R1, R2; P1 to P4, P7, P22).
      `reportTreeWindow.spec.ts` and `web-performance.e2e.ts`; red
      `red-unit-tree-base.log`, `red-e2e-base.log`, `red-e2e-base-390-900.log`,
      green `e2e-perf-tip.log`.
- [x] 2.3 `TestRunReportView.vue`: the keyboard walks the tree's rows, the
      focused row stays mounted, the flat list windowed (R1, R2; P3, P8).
      `web-performance.e2e.ts` (the thirty Downs, the flat list);
      `red-e2e-base.log`, `e2e-perf-tip.log`.
- [x] 2.4 The reveal plays for rows of the reader's own expand (R2; P9), and
      the source-scan spec follows the moved rules.
      `reportTreeWindow.spec.ts`, `treeStylesRevival.spec.ts`;
      `unit-related.log`.
- [x] 2.5 `preactIsland.ts` paints once per change (R4; P10).
      `preactIsland.spec.ts`; `red-unit-p5-p6-p10-base.log`,
      `unit-related.log`.
- [x] 2.6 `base.css`: the live dot's ring by transform and opacity (R5; P11).
      `reportTreeWindow.spec.ts`; `red-unit-tree-base.log`,
      `unit-related.log`; the dot at two held instants beside the base's in the
      evidence pair.

## 3. Lot 2: the arrival

- [x] 3.1 The chart engine, the markdown renderer, the Defects tab's views and
      the metric history load when needed, with their place held and an error
      with Retry (R6; P12, P13).
      `web-performance.e2e.ts` and `latePart.spec.ts`; red
      `red-e2e-lot2-base.log`, green `perf-tip-final.log`.
- [x] 3.2 The search index on demand; the tag menu's loading and failure lines;
      the label filter's rows (R7; P14, P23).
      `web-performance.e2e.ts`; `perf-tip-final.log`; the menu's loading and
      failed lines held to the menu's own items (`tagmenu-axe-red.log`).
- [x] 3.2a The small read of the mount after the first paint, and in Retry (R8;
      P15). `viewerCookieLoop.e2e.ts` is not edited: `just
      journey-viewer-cookie` runs it green, and red under both mutants of P15.
      `viewer-cookie-final.log` (3 of 3); `mutant-p15-no-small-read.log`,
      `mutant-p15-not-on-retry.log`.
- [x] 3.3 The phone heads hold their height (R10; P18).
      `web-performance.e2e.ts`; red `red-e2e-lot2-base.log`, green
      `perf-tip-final.log`.

## 4. Lot 3: the early request

- [ ] 4.1 The build's list of files by view and the early request in the
      document's head (R9; P16, P17, P24).
- [ ] 4.2 Five rounds against lot 2's build, in turn, on the desktop and phone
      profiles. A median first paint later than the slowest of lot 2's five on
      any page of either: the lot goes to the second change, and its
      requirement leaves this change's delta with P16, P17 and P24.

## 5. The harness

- [ ] 5.0 The reference, before any timed cell is written (R13; P25, P26): the
      workload and the pure judge in one module of `web/tests/journey/`; the
      record file beside it; `just scale record`, run on a quiet box at 1, 4
      and 6 times slower. The module replaces `scale-floor.mjs` in the `scale`
      recipe, in `check-vocabulary.sh`'s allowlist and in `test-strategy.md`.
      The four standing legs of `scale.e2e.ts` take it too; a scroll's own idle
      frames stay as the zero of its delta, never as a verdict.
      Lot 1a: module, judge, recipe, allowlist, `test-strategy.md` and the four
      standing legs done (`p25-green.log`, `p26-plain-green.log`,
      `p26-quiet-green.log`, `scale-trace-off.log`). OWED, the box never being
      quiet: the record. `reference-record.json` is `{}`; every take was refused
      for its spread (`record-try6.log`, `p26-record-recipe.log`,
      `record-pinning-diagnostic-quiet.log`).
- [x] 5.0a `just scale quiet-box`: the strict form, with the motion probe. No
      workflow names it (the owner's "no nightly run (yet)").
      `p26-quiet-green.log`: exit 1 naming all 17 timed readings on a busy box.
- [x] 5.1 `perf.vis.ts`: windows, the reference, like with like, the named card
      opening (R12, R13; P21).
      P21 `p21-p25-green.log`, `mutant-p21-read-whole-run.log`; its visits run in
      `probe-trace-off.log`. The limits on a quiet box are 7.3's.
- [ ] 5.2 `scale.e2e.ts`: the input legs, the tree's
      scroll, the largest paint, the named surfaces with their numbers (R11;
      P19, P20).
      Lot 1b: the input legs and the scroll of the tree and the flat list of
      the 10,000 result report done (`scale-p19-tip.log`,
      `scale-p19-base.log`); the largest paint is lot 2's.
      Lot 2: the largest paint legs and the named numbers over 2.5 s
      (`paint-ab-final.log`). OWED to a quiet box: the record, and the named
      numbers taken again against it. P19's mutant does not move the largest
      paint: the largest run arrives with 59 open rows
      (`mutant-p19-unwindowed-paint.log`, `p19-tip-phone-1.log`,
      `p19-mutant-phone-1.log`).
- [x] 5.3 `seed-journey.sh --rows`: the 600 result run in a project of its own,
      idempotent by its ref, called by `web-performance.e2e.ts` in its own setup
      as `--testview` is (R14; P27). Its cost: three posts, 175 KB, under a
      second. P22 makes a live run of its own in the same project, and finishes and
      removes it whether it passes or not.
      `seed-rows-first.log`; P27 `mutant-p27-one-suite.log`, green
      `counts-green-main.log`.

## 6. The docs

- [ ] 6.1 `web/STYLEGUIDE.md`: a long list is windowed and what that asks of
      its keyboard and its positions; a heavy part loads late and holds its
      place. `DESIGN.md`: the live dot's ring; the budgets' table by reference
      to the spec. `test-strategy.md`: the reference, the two ways to run the
      family, the quiet-box run before a release.
      Lot 1a: `DESIGN.md`'s budgets and `test-strategy.md` done. The styleguide
      and the live dot's ring are lot 1b's.
      Lot 1b: the styleguide's windowed list, `DESIGN.md`'s ring, the scale
      family's report legs in `test-strategy.md` and the runs guide's note on
      the browser's find done; the late part is lot 2's.
      Lot 2: the styleguide's late part and the largest paint legs in
      `test-strategy.md` done.

## 7. The checks

- [ ] 7.1 The unit cells, the law specs (`glyphLaw`, `designSystemLaw`,
      `reportTypeFloor`) and `scripts/token-lint.sh` green.
      Lot 1a: `vitest-final.log`, `land-check-final.log`.
      Lot 1b: `unit-related.log` (89 files, the three law specs among them),
      `token-lint.log`.
      Lot 2: the whole web unit suite `unit-all.log` and the one pin it moved
      `unit-chipverbs.log`; `land-check.log` (the law specs and token lint).
- [ ] 7.2 `web-performance.e2e.ts` and every journey file that reads the
      report's tree green on the built tip.
      Lot 1a: the whole journey battery, `journey-full.log` (822 passed, 7
      skipped, 0 failed).
      Lot 1b: the whole battery on a fresh world, `journey-all.log` (875
      passed, 8 skipped, 0 failed); `e2e-perf-tip.log` again on the final
      tree.
      Lot 2: the whole battery `battery.log` (1019 passed, 19 skipped, 2
      failed: the lane's own left-over viewer-cookie world; without it they
      skip `viewer-skip.log` and pass under their recipe
      `viewer-cookie-final.log`).
- [ ] 7.3 `just scale quiet-box` three times on a quiet box: every timed cell
      measured and green, the reference and its record in the log. `just scale`
      once on a busy box: exit 0, and no cell red.
      Lot 1a: the busy-box plain run done (`p26-plain-busy.log`, exit 0). The
      three quiet-box runs are OWED to the quiet window.
- [ ] 7.4 Every mutant of the pins' table run once and seen red.
      Lot 1a, all red: `mutant-p20.log`, `mutant-p21-read-whole-run.log`, the six
      `mutant-p25-*.log`, `mutant-p26-judge-anyway.log`,
      `mutant-p26-pass-missing.log`, `mutant-p27-one-suite.log`.
      Lot 1b, all red: `mutant-p1-*` to `mutant-p11-*`,
      `mutant-p19-unwindowed-journey.log`, `mutant-p22-leave-scroll-journey.log`,
      `mutant-p22-flat-leave-scroll-journey.log` (the flat list's place)
      (each restored byte for byte, its sha256 in the log).
      Lot 2: red, `mutant-p12-*`, `mutant-p13-*`, `mutant-p14-*`,
      `mutant-p15-*`, `mutant-p18-*`, `mutant-p23-*` (the P20 mutant is
      `mutant-p12-static-chart.log`: 766 KB against 550). NOT red:
      `mutant-p19-unwindowed-paint.log` (see 5.2).
- [ ] 7.5 The after shots; the pair, axe and the numbers in the handoff. The
      cheap-form UI read is owed where a pixel moves: the live dot (R5), a late
      part's held place (R6), the tag menu's loading and failure lines (R7), the
      phone heads (R10). R8 owes none. A
      change whose number does not beat the base's spread is taken out, and
      named.
      Lot 1b: the pair and axe in `evidence.log`; the numbers in the handoff.
      Lot 2: the pair, the held and failed frames and axe in
      `capture-final.log`; the numbers in the handoff.
- [ ] 7.6 Each lot's handoff names its bundle delta: the script per view of the
      budget's table, before and after, in KB compressed.
      Lot 1a: zero, no product file.
      Lot 1b: the report with a test open 1,043.4 to 1,047.0 KB, test runs
      385.8 to 386.6, test cases 671.4 to 672.3, the other five views the
      same.
      Lot 2: the report with a test open 1,047.5 to 536.2 KB, test cases 673.7
      to 441.6, test case 608.4 to 375.1, Defects 539.9 to 544.2, test runs
      389.2 to 390.2, projects 328.2 to 328.5, storage 326.0 to 326.4, settings
      411.3 to 411.7.
