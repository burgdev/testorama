# Tasks: fix-touch-floors

Rulings (R), cells (J, U, D) and mutants (M) are in `design.md`. Each cell is written
first and seen red, then the code. The three lots land apart and never run side by side;
the change stays open, its deltas unapplied, until lot 3 lands or leaves. The implementer
never commits. `dev lint` once, at the end of each lot.

## 0. The start

- [x] 0.1 `refine-control-look` and lot 1b of `improve-web-performance` are on `main`.
      The lane starts from that tip and names it. It reads what the two changed in
      `base.css`, `App.vue` and `LabelKindRegistry.vue`, and reports a move first.
      DONE: base `main` 88258110 (both landed there); the clone stands detached on it with the spec laid over.
- [x] 0.2 The sweep run once on that base: a control short today and not in the design's
      tables is named to the master before any code.
      DONE: dump-base.jsonl. The lane could not stop to report: the short controls outside the design's tables are named in the handoff.

## 1. Lot 1, the before side

- [x] 1.1 `web/tests/journey/touch-floors.e2e.ts`: the walk, the 25 points, the list of
      owed controls with their owners; the `@pair` shots before the assertions, at the
      base: shots saved, J1, J2, J5 and J7 red. J4 green.
      DONE: logs in touchfloors-impl-logs/: j-base-2.log, j-base-3.log; before shots in _work/shots/fix-touch-floors/before (pairs-before-390.log, pairs-before-820.log).
- [x] 1.2 `web/tests/touchFloors.spec.ts`: U1 and U2 red.
      DONE: logs in touchfloors-impl-logs/: u-base.log.

## 2. Lot 1, the shared controls

- [x] 2.1 `base.css`: the family on the band's rule, `tor-hit-square` (R4, R5, R9);
      the floor's comment loses "It needs no room" and "Opt-in by class" and points at the
      style guide's rule (R3).
      DONE: logs in touchfloors-impl-logs/: j-tip-final.log, vitest-fix.log. R9 (the dot) is out by the master's ruling.
- [x] 2.2 The primitives: copy button, dialog, the two failed states, page head, zen pill,
      toast, `ScopeEmptyState`, Sign in (R4, R5).
      DONE: logs in touchfloors-impl-logs/: j-tip-final.log.
- [x] 2.3 `TorListRow`'s floor under a coarse pointer (R7), its chapter's heights and the
      media list `ui/torListRow.spec.ts` pins.
      DONE: one floor of 45 (design R7 says 44, 45 with the hairline: a board row wears its own, the handoff says why); j-tip-final.log, vitest-fix.log.
- [x] 2.4 `LabelKindRegistry`: room in the verbs' cell, across a wrap and between rows (R3).
      DONE: the wrapping "Confirm" and "Hide" are `PropertyTypeRegistry`'s cell, not `LabelKindRegistry`'s: the room is there.

## 3. Lot 1, the shell and the named ones

- [x] 3.1 `App.vue`, `ThemeToggle`, `IdentityCluster`, `NavInfoItem` (R6).
      DONE: logs in touchfloors-impl-logs/: j-tip-final.log.
- [x] 3.2 Detach and its rows' room (`ResultDefectLinks`, R3, R4) and History's "×2" (`ComposedResultDetail`).
      DONE: logs in touchfloors-impl-logs/: j-tip-final.log.
- [x] 3.3 Both sort menus (R8): the shared key walk, the focus move, and the pins that read
      `aria-pressed` or count the menu's `menuitemradio`.
      DONE: logs in touchfloors-impl-logs/: vitest-fix.log; also re-pinned `defectsShellRedesign.spec.ts` (the walk now enters the pair).

## 4. Lot 1, the proof

- [x] 4.1 M1 to M17, each red in its cell, the source restored by its sum.
      DONE: logs in touchfloors-impl-logs/: mutants.out, mutants-m1m2.out, mutants/M*.log. M13 (the dot) does not apply.
- [x] 4.2 The zen pill and a toast's close swept live: the spec did not read them.
      DONE: the `zen` and `toast` views of J1 and J2, j-tip-final.log.
- [x] 4.3 D1: the visual tier unchanged at 1440.
      DONE: logs in touchfloors-impl-logs/: visual-{base,base2,tip,tip2}.log and visual-live-{base,tip}.log, both sides re-shot over one database and compared pixel by pixel: no difference above 2 of 255, none the same binary does not show against itself or at the same spot.
- [x] 4.4 The pairs in light and dark at 390 and 820, sums and axe in one manifest; the
      shots that must be equal named as equal.
      DONE: _work/shots/fix-touch-floors/{before,after}: manifest.json, sha256sums.txt; equal-by-sum.txt.
- [x] 4.5 `web/STYLEGUIDE.md`, "A11y floors": the family carries the band, the square, room
      before a shorter band, a row's hairline.
      DONE: `web/STYLEGUIDE.md`, "A11y floors".
- [x] 4.6 The gates: token lint, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `buttonLaw`, `coarseFloor.vis.ts` unedited and green, the type
      check once, the web build's sizes, `openspec validate --strict`, typos, vocabulary.
      DONE: logs in touchfloors-impl-logs/: token-lint.log, vitest-chipbar.log (the law specs),
      visual-coarsefloor.log, types-final.log, bundle-base.log against bundle-final.log
      (JS +1.1 kB, CSS +1.3 kB raw), openspec.log, typos.log, vocab.log, land-check.log,
      build-final.log, lint.log.

## 5. Lot 2: the report, the result view, compare

- [x] 5.1 The lot of `improve-web-performance` that holds `TestRunReportView.vue` is on
      `main`, or the master names the order.
      DONE: its lots 1b and 2 are on `main` (`cbf89d0c`, `1d5072dc`); the settled head's
      cells at 390, 641 and 820 are green on the tip (journey-screens.log).
- [x] 5.2 The lot's CSS injected on the base and read, as lot 1's was: a cure that fails or
      changes a control's look goes back to the master before the code.
      DONE: logs in touchfloors-impl-lot2-logs/: inject/lot2e.css, j-inj5.log. No cure
      failed; the pattern helper (`.rxh-toggle`) is lot 3's and stands on the list.
- [x] 5.3 The controls of the design's lot 2 table (R10), their entries off the list.
      DONE: j-final-a.log. No table row kept an exemption.
- [x] 5.4 The compare head at 390 shot first: its height is the UI review's to rule (Q3).
      DONE: _work/shots/fix-touch-floors/lot2/; measured on both binaries (base to tip):
      run compare 175 to 215 px, history 297 to 383, matrix 274 to 360. Above Q3's
      estimate of 45: the UI review rules.
- [x] 5.5 J1 to J5 on the lot's views, a mutant per cure (B, S, W, G, X), the pairs, 4.6.
      DONE: logs in touchfloors-impl-lot2-logs/: red at base pairs-before-*.log and
      j-red-base.log, green j-final-a.log and j-final-b.log; mutants/{B,S,W,G,L,X,J3}.log;
      pairs under _work/shots/fix-touch-floors/lot2/ (equal-by-sum.txt); token-lint.log,
      vitest-final.log, visual-{tip,base}-all.log (70 shots equal pixel by pixel),
      visual-tip-rest.log (`coarseFloor.vis.ts` unedited), types.log, bundle-base.log
      against bundle-tip.log (JS +0.5 kB, CSS +4.5 kB raw), openspec.log, typos.log,
      vocab.log, land-check.log, build.log, lint.log.

## 6. Lot 3: Milestones, the test case, a defect, the heads, the strips

- [x] 6.1 As 5.2, for the lot's CSS.
      DONE: logs in touchfloors-impl-lot3-logs/: inject/lot3.css, j-inj1.log, j-inj2.log.
      No cure changes a control's look. Cures that the injection or the journeys proved
      short were redone in code: a band hung from one side where a centred one is cut
      (milestone rows, the Test cases head at 640, Select mode's checkbox).
- [x] 6.2 The controls of the design's lot 3 table (R10), their entries off the list.
      DONE: journey-final.log. No table row kept an exemption. The
      projects head's "Show hidden" toggle is not drawn below 1024, so `DashboardView`
      is not edited. THE FIX ROUND (the code and UI reviews of lot 3): the
      defect's Test runs tab is RETURNED to `fix-touch-floors-defect-runs` (D-4;
      its verbs stand on the list with that owner, and the cell now opens the
      tab on a defect with occurrences and asserts it is selected); the lot's
      single verbs are floored here with a staged cell each (D-5: the twin
      rows' checkbox and verbs, a claim's Remove, the preview's Merge, the
      feed's Retry, the strip's link, the notice's cross) or are
      returned to the same change (the split strip's cross, the confidence and
      driving defect links), the candidate link staying by R1's sentence exemption; the
      Milestones "1 run" band hangs upward (D-1), the alias chips wear no
      band (D-2), the Overview's issue chips part by 24 (D-3).
- [x] 6.3 J1 to J5 on the lot's views, a mutant per cure, the pairs, 4.6.
      DONE: logs in touchfloors-impl-lot3-logs/: red at base j-red-base.log and
      pairs-before-*.log, green journey-final.log (213 passed);
      mutants/{B,S,W,G,X,L,SEG,ROOM,J3,HANG-M,HANG-C,CHECK,U-trigger,U-clip}.log;
      pairs under _work/shots/fix-touch-floors/lot3/ (pairread.log: 157 shots a side, no
      axe difference, 1440 equal but for the build stamp); token-lint.log, vitest-final.log,
      visual-coarsefloor.log, types.log, bundle-base.log against bundle-final2.log,
      openspec-validate.log, typos.log, vocabulary.log, land-check.log, lint.log.
      The fix round's own: touchfloors-impl-lot3-logs/fixround/ (j-red-tip-a.log and
      j-red-tip-b.log: the new cells red at the reviewed tip; journey-final.log: the whole
      floors file green, 209 passed; mutants/: one per new pin, red, the source
      restored by its sum; the pair re-shot for the states that moved under
      _work/shots/fix-touch-floors/lot3/fixround/).
- [x] 6.4 What is left on the list belongs to the returned changes, by name.
      DONE: every entry left on the list names `fix-touch-floors-settings` (Settings,
      Labels), `fix-touch-floors-dashboards` (the boards) or `fix-touch-floors-defect-runs`
      (the defect's Test runs tab, whose verbs the sweep does not draw are named beside
      the list: the failed feed's Retry, a row's attempts, retry count and properties).
      No view of the walk opens a condition chip or the wide tier:
      `fix-filter-chip-touch` and `fix-touch-floors-wide` hold them (design, "Returned";
      the wide tier holds the defect head's compare picker too), and Detach's off-screen
      question stays the Detach micro (one line of `ResultDefectLinks`).
- [x] 6.5 The fix round: one round answers both reviews (A10).
      DONE: D-1 to D-5 and F-1 to F-6 as the master ruled (the brief of Dec 28, 23:10);
      F-7's wait does not hold (five of the eight shots are still mid-fade), a micro:
      the cures, their cells red at the tip and green at the fix, the four verbatim folds
      and the two design folds, the type check once, the re-shot pair, the gates.
