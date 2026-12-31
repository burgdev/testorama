# Tasks: fix-touch-floors-rest

Rulings (R), cells (K, D), mutants (M) and the measured table are in `design.md`. Each cell is
written first and seen red at the lot's base, then the code. The lots land in the design's
order, 1, 2, 3, 6, 4, 5; where a second lane is free, the pairs 1 with 2, 3 with 6 and 4 with
5 run beside each other, and the second of a pair to land merges `main` and runs
`touch-floors.e2e.ts` whole again. Lot 4 waits for lots 1 and 3, lot 6 for lot 2. The change stays open, its deltas unapplied, until the last lot lands: lot 5, or lot 4 where the two ran beside each other and it lands second. The implementer never commits. `dev lint`
and `dev web types` once, at the end of each lot.

## 0. The start of each lot

- [x] 0.1 The lane names its base on `main` and reads what moved there in the lot's files.
      Lot 1: base `b89e212c` (spec tip `0797b0e8`); nothing outside `openspec/` moved there.
- [x] 0.2 The lot's views are read once at the base by the floors' own walk (`readControls`,
      the 25 points): a short control that is not in the design's tables is named to the
      master before any code.
      Lot 1: three short controls outside the design table, cured and named to the master: a variable's
      rows, the unsaved-changes bar's verbs, the new popover's scope radios (`K-red-base*.log`).
      Lot 6: every short control on the lot's pages is the design's table's, bar the detail tabs, which
      read 43 once the quiet "updated" line is gone (the strip's scroller clips the tab's 44th row);
      cured under a finger and ruled by the master (`red-base.log`, `probe/strip.log`).
- [x] 0.3 The before side of the evidence pair, light and dark, at the lot's widths, its sums
      and commit in its log.
      Lot 1: `_work/shots/fix-touch-floors-rest/lot1/manifest.json`, 118 shots a side (`pair-before.log`).
      Lot 6: `_work/shots/fix-touch-floors-rest/lot6/{before,after}/manifest.json` (`pair-before.log`,
      `pair-after.log`).
- [ ] 0.4 The file count is taken again. More than ten stops the lot and goes to the master.
      Lot 1: 10 files outside `openspec/`.

## 1. Lot 1: the boards, read

- [x] 1.1 K1, K2, K3 and D1 red on the board, its More sheet and menu, Manage, the new
      popover, the delete question, the filter bar with its three sheets, the bare header, zen,
      focus and the empty board, at 390 and 820.
      Done: `K-red-base-final.log`, `K-late-red-base.log`; D1 green at base (`D1-green-base-2.log`).
- [x] 1.2 `base.css`: the rows of every dropdown menu stand 44 under a coarse pointer (R5);
      `.n-dropdown-option` joins the sweep's `CONTROLS`, so J1 and J2 read them (K2).
      Done: `base.css`, with a height cap so a menu scrolls (`Mscroll.log`); `K-green.log`.
- [x] 1.3 The strip, More, Manage, the templates, the popovers and the filter bar wear their
      cures (the design's lot 1 table). At 390 the Filter sheet gives its two chips 2 px, inside
      the sheet or by its offset (Q9): they answer 44.
      Done: `K-green.log`, `journey-touch-floors.log`.
- [x] 1.4 `STYLEGUIDE.md`: "A11y floors" names the menu's rows and a sheet's room over its
      own trigger.
      Done: `web/STYLEGUIDE.md`, "A11y floors".
- [x] 1.5 The owed list loses the dashboards' entries and gains the conditions on the board's
      filter sheets, owed by lot 3 (K3).
      Done: `journey-touch-floors.log` (J1 reds on a stale entry).
- [x] 1.6 M1 red in K1 (a tab's menu without the band); M2 red in K1 only through K2's new
      control; M19 red in D1.
      Done: `M1.log`, `M2.log` (`M2b.log`: green without the new control), `M19.log`.

## 2. Lot 2: the Test runs tab and the three controls

- [x] 2.1 Staged on the wire: retries on the first rows, properties past the line's cut, a
      branch; the split strip by a real hand-off from the compare view (Q4), not by markup.
      Done: Staged in `touch-floors.e2e.ts` (`stageRuns`, `openSplit`); the strip by the compare view's bulk split.
- [x] 2.2 K4 red at 390, 820 and 1024 with touch and at 820, 1180 and 1366 with a mouse, where the layout moves too; K5, K1 and K3 red at 390 and 820 with touch; K4 read at 1440 and D1 there with a mouse.
      Done: Red at `b89e212c`: `pair-before.log` (37 failed; the 8 light cells that pass are K4 at 1440, D1, the confidence link at 390, already whole, and the control-free properties popover).
- [x] 2.3 `RunsSurface` is a container; its tool line wraps at 767 px or less (R2).
      Done: `pair-after.log` (87 passed).
- [x] 2.4 `RunsRow`: the row in lines, the name whole, the band on the row's link, the caret
      44 wide, the retry count 13 px under the row's top (R3), the attempts wrapping.
      Done: `pair-after.log`; 1440 mouse in D1.
- [x] 2.5 `RunsGroupHeader`: the head in lines, the id a 44 px box whose line is 1 px taller
      at 390, the properties' verb, the head not sticky in a narrow pane.
      Done: `pair-after.log`; `vitest.log` (the M8 sibling pins).
- [x] 2.6 `SignatureTab`, `DefectHeader` and `MuteOverview`: the split strip's cross 44 wide,
      the confidence link and the driving defect's link banded (22 and 11 px between lines).
      Done: `pair-after.log` (split-strip, confidence, mute-driven).
- [x] 2.7 The owed list loses `fix-touch-floors-defect-runs`' entries (K3).
      Done: `pair-after.log`; `.torf-clear` is lot 3's and joins the owed list under lot 3.
- [x] 2.8 M3, M4 and M5 red in K4; M6 red in K1 (J1) at 390; M7 red in K1; M19 red in D1.
      Done: `mutants/M3.log` to `M7.log` and `M19.log`, each red, sources restored by sum.

Lot 2's start and gates (the shared tasks of sections 0 and 7 stay open for the other lots).
Logs in `~/.tmp-ci/tfrest-impl-lot2-logs/`. Base `b89e212c`, the commit the design measured.
7 files and this one. Found outside the design's tables: with the split strip open, the pattern
editor's "Regex helper" answers 34 px tall at 390 and 42 at 820, at the base too. The before and
after pair: `_work/shots/refine-shell-and-tables/lot2/`. The UI review is the reviewers'.
The fix round (both records' F1 to F3, the UI's F2 to F7): `fix-red-tip.log` red at `0d532960`,
`pair-after.log` 101 green, `mutants/MF1`, `MF2`, `MF3` and `M3` to `M6`, `M19` again (`run-*.log`).

## 3. Lot 3: the filter chips

- [ ] 3.1 K6, K7, K8, K9, K1 and D1 red at 390 and 820 with touch, and with a mouse for K6's
      other half.
- [ ] 3.2 `TorFilter`: under a finger the name and each value wear the band, a value's button
      fills its chip, the crosses in the bar are not drawn, the grips only in block fields, 44
      wide with `touch-action: none` (R6).
- [ ] 3.3 `TorFilterValueStep`: "Remove condition", drawn under a coarse pointer alone; it
      takes the condition out of the address, the list reads again, focus lands on the
      filter's input. Q1 is ruled (R6): removing takes two taps, and no fallback is built.
- [ ] 3.4 `TorFilterLane`: a group's block puts its verbs on a first line and its conditions
      under them; Ungroup and an unparsed condition's cross stand 44 wide.
- [ ] 3.5 The edited field's room (R7): its lines 20 px apart, 46 at one line, 134 at three
      and no scroll at 390; an empty field 32 at rest and focused.
- [ ] 3.6 `TorFilterPicker` and `TorGroupByPicker`: the commit verb and every row banded; the
      Group by card staged at 390 (Q5).
- [ ] 3.7 `STYLEGUIDE.md`: "A11y floors" names the card's verb and the grip's rule.
      `filter-field.e2e.ts` re-pins its cell of three conditions at 390 and 360;
      `torFilterBlocks.spec.ts` its cell of the grips: with a mouse as today, under a finger
      the bar's grips leave the accessibility tree and the dialog's stay.
- [ ] 3.8 M8 and M9 red in K6 and K7; M10 red in K8; M11 red in K1 (J2); M12 red in K9; M19
      red in D1.
- [ ] 3.9 The owed list loses the conditions on the board's filter sheets (K3).

## 4. Lot 6: wide touch screens, the defects

- [x] 4.1 K12, K5, K1, K3 and D1 red at 1024, 1180 and 1440 with touch, the rail expanded and
      collapsed.
- [x] 4.2 `detail-chrome.css`: the right bar's icons 44 wide, the bar 46 tall; the report's
      and the Test cases' right bar shot too.
- [x] 4.3 `DefectHeader`: the way back, the compare caret, Change state, the rename pencil
      with 2 px more from the "2×" link when the rail is collapsed.
- [x] 4.4 `DefectComparePicker`: the cross, the dots (wrapping, 22 px between lines), the three
      verbs, All occurrences.
- [x] 4.5 `RegistryLane`: the table's heads banded, the select-all 44 wide, the keyboard help
      not drawn under a finger (R10); `RegistryRow`: the checkbox 44 wide, the title banded,
      Confirm and Demute banded; `OverviewTab`: the test's link a 44 px box;
      `DefectsOverview`: Show the table banded.
- [x] 4.6 The owed list holds lot 5's entries alone (K3).
- [x] 4.7 M17 and M18 red in K12; M19 red in D1.

Lot 6's start and gates. Logs in `~/.tmp-ci/tfrest-impl-lot6-logs/`. Base `45b6920d` (main, the
design's `b89e212c` plus lots 1 and 2 and `fix-tables-rest`). 10 files outside `openspec/` (the eight
of the zone, `DefectView.vue` included, the cells file and the helper). Red at the base on the final
recipe: `pair-before.log`, 48 failed and 65 passed (the passes: the owed list's, the scoped views',
D1 and K12's other half; the first plain run `red-base.log` read 40 and 22). Green at the tip:
`pair-after.log` 113 passed; the whole file once on a fresh world `journey-whole-run2.log`, 387
passed and 1 red on lot 1's board at a page load, alone twice (`dash-var-again.log`). The mutants:
`mutants/M17`, `M18`, `M19` and the lane's (`Mtab` by the master's ruling, `Mbar`, `Mrow`, `Mth`,
`Mpicker`, `Mcase`, `Mpencil`, `Mstate`), each red on the final source, each restored by the zone's
sums. The pair: `_work/shots/fix-touch-floors-rest/lot6/{before,after}/`, 132 shots a side, the rail
expanded and collapsed. Two cures beyond the design's letter, both for the reviews: the detail tabs'
43 (the strip's clip, cured under a finger by the master's ruling; its row for the design's table is
in the handoff) and the pencil's 4 px (the design's 2 left the point taken). The lot does not read
the compare page: its bar's chip "All" (lot 5's) answers 41 or 45 by rounding, a flicker no owed
entry holds; the design's K3 line on it returns to the master.

## 5. Lot 4: the board's editor

- [ ] 5.1 K10, K1 and D1 red at 820 and 1024 with touch; the collapse toggle at 1024 stands on the
      owed list, owed by lot 5 (K3).
- [ ] 5.2 `DashboardGridEditor`: under a finger a tile's bar shows one icon verb, 44 by 44,
      "Actions for" and the widget's title; its menu holds Configure, Duplicate and Remove,
      which keep their test ids; both forms are in the markup and the pointer picks one (R4).
      The top resize handle stops short of the verb.
- [ ] 5.3 `DashboardBuilder`, `WidgetPalette`, `DashboardSettingsPanel`, `WidgetConfigPanel`:
      the design's lot 4 table.
- [ ] 5.4 M13 and M14 red in K10 and K1; M19 red in D1.
- [ ] 5.5 `STYLEGUIDE.md` and `styleguide/TorListRow.md` take the guide's words for lots 4, 5
      and 6: a tile's one verb under a finger; a link exempt by its row only where that row
      stands 44 or more; the table row's 45 and the sorting head's 46; the rail's toggle in the
      house square.

## 6. Lot 5: wide touch screens, the shell and the lists

- [ ] 6.1 K1, K2, K5, K11 and D1 red at 1024, 1180 and 1440 with touch, every wide page read
      with the rail expanded and collapsed.
- [ ] 6.2 `App.vue`: the expanded toggle wears the square and the mini toggle takes road A (R9,
      Q8 ruled): its paint 3 px further right, its box x 50 to 94 and y 4 to 48, the topbar's left
      padding 14 px wider in the mini rail.
- [ ] 6.3 `TestRunTable`: the heads that sort banded, the head 46; `TorListRow` as a table
      row 45 under a finger; the link exempt only where its row is 44 or more (K2).
- [ ] 6.4 `DashboardView`, `CasesView` (the room from 1024 up), `CaseOverview`,
      `MilestonesTable`, `ResultsTreeSidebar`, `CompareFilterBar`: the design's lot 5 table.
      `TorListRow` draws on many pages: the handoff names each view whose rows moved.
- [ ] 6.5 K11 on Defects (its rows stand 45 only now) green.
- [ ] 6.6 M15 red in K1 at 1024 with the rail expanded, and in K1 (J2) with it
      collapsed; M16 red in K11; M19 red in D1.
- [ ] 6.7 The owed list is empty (K3).

## 7. The gates of each lot

- [ ] 7.1 The token lint; the law specs `designSystemLaw`, `glyphLaw`, `reportTypeFloor`,
      `touchFloors`; the unit specs that mount the lot's components.
- [ ] 7.2 The lot's cells of `touch-floors.e2e.ts`; the second of a parallel pair runs the
      file whole.
- [ ] 7.3 The after side of the evidence pair, the rail expanded and collapsed in lots 5 and
      6; what is equal by its sum is named.
- [ ] 7.4 The code review and the full UI review on the same commit.
- [ ] 7.5 At the last lot to land: the deltas applied, the change archived.
