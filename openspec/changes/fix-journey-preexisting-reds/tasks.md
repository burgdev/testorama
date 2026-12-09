# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: two style rules on product components and four cells; by
mutation, A9) and the UI review (opus: the two surfaces at 390 and 1440
in both themes, A10) run in parallel on one commit; a fix-first verdict
gets one fix round to the same implementer (A7); implementers never
commit: the master lands by strict pathspec, then the committed tree is
re-checked. Commands go through the devtool (`just dev ...`), never raw
`npm` or `pnpm`; `dev lint` ONCE, at the end. Symbols, not line numbers
(A4); the test mechanics are the implementer's; what each test pins and
which mutant reds is this spec's (design 5).
FOUR REDS, two product defects under them (D-A, D-B), four cells re-pinned,
five zones (design 6). THE CUT: design-system, ONE block ADDED, ONE block
MODIFIED, each cut from the current main spec (design, THE CUT).
THE ORDER: Z2 waits for `fix-named-card-keyboard-walk` to land
(`TorFilter.vue` is its file), or the master folds the rule by pathspec.

## 1. The before, in the implementer's lane (the lane's own clone and scratch server)

- [x] 1.1 The four cells as they stand, by file, on the tip. ORACLE: RED,
      each on its LEG: `audit-cells` three times (the waits on
      `testrun-table`, on `defect-search-input`, the `.new-dash-pop`
      visibility), `ds-runs-grid` once (the wait on `tr.tor-list-row`);
      no law assertion reached.
- [x] 1.2 The laws measured by hand, the legs replaced (design 1's table).
      ORACLE: the switcher cell GREEN (the menu 240 on its floor, rows
      44); the popover RED at 83.6vw (326px); the registry's sweep by the
      landed measure: none under 44 tall, four icon-only actions 24 wide;
      the grouped cell GREEN ("{n} test runs · in {g} groups", the heads
      summing to n).
- [x] 1.3 The BEFORE pairs (localStorage cleared, the theme asserted before
      each shot): the New-dashboard popover open at 390 and 1440, the
      Defects registry and the Test runs list at 390, 820 (touch) and
      1440, in both themes, and the Defects registry at 390 once more
      with a token filter applied. ORACLE: the panel 326 wide at every width;
      the four actions 24 wide.

## 2. R1 first: the placeholder ruling (design 3), recorded before any UI review

- [x] 2.1 The question put to the designer (`lane-designer`) with the pair
      of 390 shots from 1.3 and the measured row (374 wide: four 44-wide
      targets and a lane that cannot stay 248): accept the clipped
      placeholder (the bar's documented law: decorative at rest), rule
      shorter compact copy for the Defects placeholder, or rule an
      ellipsis on it at rest (design 3's third road). ORACLE: the
      ruling, its why and its STYLEGUIDE/PRODUCT.md basis recorded in the
      lane's record and in Z5; silence is not an outcome (the precedent:
      a clipped placeholder was a UI review's P1).

## 3. Z1: the New-dashboard panel (`web/src/components/dashboards/DashboardNewPopover.vue`)

- [x] 3.1 THE TWO RULES (design 2): `.new-pop` at `width: 300px`; a
      `@media (max-width: 640px)` block setting the form to
      `calc(92vw - 2 * var(--tor-space-3) - 2px)`; the `min()` gone; the
      comment saying what the rule computes (the card is the 92vw). No
      template, testid or behaviour change. ORACLE: J2 green at 390 (the
      card at least 351px, inside the viewport, the document 390 wide)
      and at 1440 (under 340px); U1 green; m2a reds J2 ("got 83.6vw,
      326px") and U1.

## 4. Z2: the filter bar's actions (`web/src/components/filter/TorFilter.vue`, after the order)

- [x] 4.1 THE COARSE RULE (design 3): under `@media (pointer: coarse)`,
      `.tok.add, .torf-action { min-width: 44px; }`, placed after
      `.torf-action:disabled`; nothing else in the file. ORACLE: J3 green
      (the four actions hit 44x44); V1 green (the tap on the help
      action's left band opens the syntax help); U2 green; at 1440 with a
      fine pointer the four actions still 24x24 (hit 24x25) and the
      BEFORE shot of 1.3 pixel-identical; m3a reds J3 and V1 naming the
      four; m3b (`min-height` for `min-width`) reds J3 naming the four at
      24 wide.

## 5. Z3: the four cells (`web/tests/journey/audit-cells.e2e.ts`, `web/tests/journey/ds-runs-grid.e2e.ts`)

- [x] 5.1 CELL 1, the switcher (design 4): the leg waits on
      `ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]`;
      the assertions unchanged, plus the menu's box inside the viewport;
      the header's "cell 1" paragraph carries the tier sentence and
      cites `TestRunTable.vue`'s `testrun-rows`. ORACLE: green on the tip
      and on the fix; the tier's rows gone (a table rendered below 1024)
      reds it at the wait.
- [x] 5.2 CELL 2, the New-dashboard popover: the panel of record
      `.tor-pop:has([data-testid="new-dashboard-popover"])`, `settledWidth`;
      at 390 at least 0.9 of the viewport, inside it, the document not
      widened, Escape closes; at 1440 under 340px. ORACLE: RED on the tip
      ("got 83.6vw, 326px"), GREEN with 3.1.
- [x] 5.3 CELL 3, the coarse-pointer floor, the quarantine LIFTED: the
      registry opened on `ds-defects-floors.e2e.ts`'s facts, the old
      testid asserted gone; the sweep (pass A at rest, the scroller paged,
      each control measured whole between the bars; the hit walked from
      the centre; tall for all, wide too where no visible text); `neverFree`
      asserted empty; the skip link logged as out of reach; the
      self-check by the runtime clip of `[data-testid="registry-refresh"]`'s
      parent; `test.fail(` and the QUARANTINE block deleted together.
      ORACLE: RED on the tip naming the four actions ("own 24x24 hit
      24x44"), GREEN with 4.1 (37 measured, none out of reach but the skip
      link, `neverFree` empty); `bash scripts/check-quarantine.sh` prints
      one fewer; `bash scripts/check-vocabulary.sh` green (the deleted
      block carried no word it owed).
- [x] 5.4 CELL 4, the grouped runs: the leg waits on
      `[data-testid="grouped-runs"] table` and the count line; the
      level-1 heads' `.gcount` summed, every band opened, the leaf heads
      counted and summed; the count line's three reads; the palette's
      word through `tr.ghead .gval`; the file header's sentence about
      the multi-key table replaced by the nested grid's, citing
      `TestRunGroupedList.vue`. ORACLE: green on the tip and on the fix;
      m4 reds it ("Expected '{runs} test runs', received '{groups} test
      runs · in {groups} groups'").

## 6. Z4: the unit pins and the visual row

- [x] 6.1 U1, `web/tests/auditFixCluster1.spec.ts`, S-C4 block: the
      new-dashboard pin re-cut to the two rules, with
      `not.toMatch(/min\(300px,\s*calc\(92vw/)` and no raw `26px`.
      ORACLE: green with 3.1; m2a and m2b red.
- [x] 6.2 U2, the same file, S-C5 block: one pin that `TorFilter.vue`
      carries the coarse rule naming both selectors. ORACLE: green with
      4.1; m3a and m3b red; the block's standing pins ("the button family
      extends its HIT area, never its box") untouched and green.
- [x] 6.3 V1, `web/tests/visual/coarseFloor.vis.ts`: one row, the Defects
      registry's four filter actions by `sweepOf`, and a real tap 1px
      inside the help action's left band opening the syntax help.
      ORACLE: the cell green with 4.1 (run through `just visual` by the
      master's word: the heavy gate is the quiet window's); m3a red.

## 7. Z5: docs (`web/STYLEGUIDE.md`)

- [x] 7.1 "A11y floors": the enumerated sites of the 44-wide rule gain
      "the filter bar's add, save, expand and syntax-help actions"; R1's
      recorded outcome beside them. ORACLE: `bash scripts/token-lint.sh`
      green; the sentence true to Z2's rule.

## 8. The mutants, the gates, the handoff

- [x] 8.1 The mutants of design 5, each run once and its red line
      recorded beside its pin (m2a, m2b, m2c, m3a, m3b, m4; m1 recorded
      as F-ceil's evidence, GREEN by design).
- [x] 8.2 The lane's gates through the devtool: the change's slice
      (`auditFixCluster1.spec.ts`, the two journey files by file on the
      lane's scratch server), `dev build`, then vue-tsc, then THE WEB
      GATES by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`), `bash scripts/token-lint.sh`,
      `bash scripts/check-quarantine.sh`, `bash scripts/check-vocabulary.sh`;
      `dev lint` ONCE, at the end.
- [x] 8.3 The AFTER pairs of 1.3's surfaces and widths, both themes, and
      the 1440 pixel identity against the BEFORE shots. ORACLE: the
      popover 358.8 wide at 390 and 326 at 1440; the four actions 44
      wide at 390 and 820 touch, 24 at 1440 fine.
- [x] 8.4 The handoff: the files-touched list COMPLETE (the master's
      pathspec: Z1 to Z5), the mutants' red lines, R1's record, the
      quarantine count before and after, the five findings of design 7
      restated for the ledger (F-ceil, F-gap, F-scroll, F-shell,
      F-scope), and the web
      surfaces named for the landing's gates (the dashboards manage page,
      the Defects registry, the Test runs list).
- [x] 8.5 The committed-tree check (the master): the whole journey once,
      208 run, 0 failed, the four cells green, the quarantine count one
      lower; the spec blocks archived (design-system: one added, one
      modified).
