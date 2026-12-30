# Tasks: fix-tables-rest

Rulings (R), cells (J4, U1) and their mutants are in `design.md`. Each cell is written
first and seen red at the base, then the code. One lot, one lane, one handoff (A16).
The implementer never commits. `dev web types` once before the handoff; `dev lint` once,
at the end.

## 0. The start

- [ ] 0.1 The lane names its base (`main` at or after `05ae312c`) and reads what `main`
      changed in its nine files since; a move is reported first.
- [ ] 0.2 The file count is nine, tests and documents counted, no baseline (D1). A tenth
      file goes to the master before code.

## 1. The cells, red

- [ ] 1.1 J4 red on the four findings: the widget's weight; the side of Count, Cases and
      Duration; the Status cell's three reads; and green on the other hosts' sides (a red
      outside this count goes back to the master). The before shots saved by the pair
      cell at 1440, 1024, 820 and 390.
      (`J4-red-base.log`; the before shots from the base's binary.)
- [ ] 1.2 U1 red: the scan finds the `groups` prop, the `TestRunGroup` import and the
      view's two passed props. `passRate.spec.ts`'s group-row test goes with the branch
      it mounts. (`U1-red-base.log`.)

## 2. The cures

- [ ] 2.1 Item 1 (R1, R2): `RegistryRow.vue`'s Status cell wraps its glyph in
      `span.dstate-in` and the three flex declarations move to it; `RegistryLane.vue`'s
      Count and Cases heads take `class="num"`, and `.reg th.num` right-aligns.
      (J4, the sides and the cell; mutants `J1-count-num`, `J1-cases-num`,
      `J1-cell-flex-back`.)
- [ ] 2.2 Item 2 (R3): `WidgetRenderer.vue`'s `.wtable th` at weight 500.
      (J4, the form on the sixth host; mutant `J2-widget-600`.)
- [ ] 2.3 Item 3 (R2): `TestRunGroupedList.vue`'s Duration head takes `class="num"`; the
      group head's Duration cell takes `num` with its run rows.
      (J4, the sides on the grouped host; mutants `J3-head-num`, `J3-dash-num`.)
- [ ] 2.4 Item 4 (R4): `TestRunTable.vue`'s `groups` branch leaves whole, with its
      imports and rules; `TestRunsView.vue` passes neither prop; `listsScrollTables.spec.ts`'s read of the branch's `pluralize(` goes too (the code review's lander fold).
      (U1; mutants `U1-prop-back`, `U1-view-passes`.)

## 3. The documents

- [ ] 3.1 `web/STYLEGUIDE.md`, "A column head has one form": the widget leaves "Not yet
      on it"; the section gains the sides (a number head takes its cells' class and
      side, its control whole); its journey line names the six hosts.
- [ ] 3.2 The comments: `TestRunTable.vue` loses its grouped-mode mentions (the doc comment's
  "Grouped mode renders one aggregate row per group" line and its "multi-key group rows" parenthetical;
  the window comment's "the GROUPED table stays full-DOM"); `passRate.spec.ts`'s header loses "and its
  server-ratio group row"; `table-heads.e2e.ts`'s header names the sixth host and its one API write
  (the scratch board); `RegistryRow.vue`'s wrapper cites the house method (`TestRunGroupedList.vue`,
  P1-A).

## 4. The gates and the reviews

- [ ] 4.1 J4 and U1 green; each mutant red in its cell; `dev web types` once, its log
      named; `dev lint` once, at the end.
- [ ] 4.2 The pair (R6: seven slugs, four widths, two themes), each side's log naming its
      commit and every shot's sha256; no baseline retaken (`just visual` reads the same).
- [ ] 4.3 The UI review in its full form over the pair (A18) and the code review, in
      parallel on one commit (A10); one fix round answers both.
