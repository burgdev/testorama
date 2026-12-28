# Tasks: fix-loading-states

Rulings (R), cells (J, U) and mutants are in `design.md`. Each cell is written first and
seen red, then the code. The four lots land apart; the change stays open, its deltas
unapplied, until the last one lands or leaves. The implementer never commits. `dev lint`
once, at the end of each lot.

## 0. Lot 0: the tree opens at the first failure

- [x] 0.1 It has left for `fix-report-tree-arrival` (A20) with R7, J1, U1, its shots and the
      requirement "Tree initial expansion"; it is on `main` before lot 2 starts.
      Done: landed as `c4b0c6be`.

## 1. Lot 1: the lists (1a: 1.1 to 1.5, 1.8) and the shell (1b: 1.5a to 1.7)

- [x] 1.1 `refine-control-look` and lot 1 of `fix-touch-floors` are on `main`. The lane
      reads what they moved in `base.css`, `App.vue`, `TorPageHeader.vue` and
      `RegistryLane.vue`, and reports a conflict first.
      Read before editing: no conflict; their bands, fonts, fills and borders stand.
- [x] 1.2 `loading-states.e2e.ts`: the held reads, the shots before the assertions, a
      manifest of commit and sha256; J2 and J3 red at the base (J4 to J6 with 1b). U2 to U4 red.
      1a: J2 and J3 red at the base (`03-j2j3-base.log`), U2 to U4 red (`09-u234-base.log`); J2 on
      Test runs is green at the base (it shows no count while loading) and its mutant reds it.
- [x] 1.3 `TorSkeleton`'s six shapes, the fill on the shared class (R3, R4).
      U2 and U3 green (`36-specs.log`). U3's scan found two wearers with a fill of their own outside
      1a's list, `report/RunAttention.vue` and `late/HeldRows.vue`: their fills went with R4, and the
      UI review reads their darker blocks on the report.
- [x] 1.4 The two headers' `counting` block and `TorStatusCount` without a number (R2, R4).
      U4 green (`36-specs.log`).
- [x] 1.5 The lists: Test runs, Test cases with its overview, Defects with its lane,
      Milestones, Projects, Manage dashboards (R1, R2).
      J2 and J3 green (`fix/17-after-shots.log`). THE FIX ROUND (the code and UI reviews, the master's
      rulings of 2026-12-28): a project switch keeps no number and no row of the former project
      (keyed by project: Test runs, Test cases with its overview, Defects, Milestones); Projects'
      retry keeps its placeholder; a failed first read holds the count line empty (`unread`); the
      dashboard tab strip holds its height while the boards are unread, and J3 on Manage dashboards
      reads from the strip's top; Projects from 1024 up draws the `cards` shape.
- [x] 1.5a Lot 1b, after 1a and lot 2 of `improve-web-performance`: J4 to J6 red at the base;
      Space, Settings (R1).
      J4 to J6 and the five shape cells red at the base (`03-j456-base.log`, 44 of 44), green at
      the tip (`28-pair-final.log`, 48 of 48). A space's placeholder takes the `rows` shape (its members
      have no columns) and the counter bar's place is held while a member is unread.
- [x] 1.6 The test case page and the four one-attribute files (R3).
      A held cell for each of the five (`R3, ...` in `loading-states.e2e.ts`).
- [x] 1.7 `RunSwitcher` and the comparison's trail (R5); the two pins of `oneShell.spec.ts`.
      The trail lives in `App.vue`: the run segment alone is touched. The raw id had filled the
      trigger's and the link's caps, and the short id alone let the top bar unwrap and wrap again
      (the two 820 cells of `web-performance.e2e.ts`): the report's trail, where nothing follows,
      holds the 260px cap of an unnamed run (`22-j4-width-red.log`, `23-width-green.log`). The
      comparison's link and selectors hold no room: something follows each, and the room was a hole
      of 108 and 144 px, for ever after a failed read (the UI review's fold). On a phone a short id
      is shown whole. A switcher with no run chosen keeps its neutral dot.
- [x] 1.8 The docs of the design's "Zone".
      Chapters, `/_styleguide` sections, STYLEGUIDE, DESIGN.md; the eight header baselines
      regenerated (`24-visual-pair.log`).

## 2. Lot 2: the report and the defect

- [ ] 2.1 Lot 2 of `improve-web-performance` is on `main`; its held places are read first.
- [ ] 2.2 J7 to J10 red at the base.
- [ ] 2.3 The pills, the overview's cards, the failed tests, a test by its address (R1, R6).
- [ ] 2.4 The defect's shape and its pager (R1, R6); the lines of the lot's files (R8).
- [ ] 2.5 The report's three placeholders wear the shared class (R4).

## 3. Lot 3: compare, the dashboards, the words

- [ ] 3.1 Lot 2 of `fix-touch-floors` and lot 2 of `improve-web-performance` are on `main`.
- [ ] 3.2 J11, J12 and U5 red at the base.
- [ ] 3.3 Both comparisons: the chips, the pairs' shape (R1, R3).
- [ ] 3.4 The board: one placeholder from the landing to the widgets; the landing's failure
      on `TorErrorState`, with its role and its Retry (R3).
- [ ] 3.5 The remaining lines (R8), the live dot gone from each, and the pins the design names.

## 4. Every lot

- [ ] 4.1 Every mutant of the lot run once and seen red, the source restored by its sum.
      1a: eleven mutants red, each restored by sha256 (`mutant-*.log`).
      1b: fourteen mutants red, each restored by sha256 (`mutant-*.log` in the lot's logs).
- [ ] 4.2 The unit specs of the touched files, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `scripts/token-lint.sh`, `dev web types` once, the bundle's sizes
      by view, `openspec validate --strict`, typos, vocabulary.
      1a: `36-specs.log`, `19-token-lint.log`, `37-types.log`, `28-bundle-delta.log`.
      1b: `20-specs.log`, `15-token-lint.log`, `11-types.log`, `13-bundle-delta.log`.
- [ ] 4.3 A search of `web/tests/journey/` for each word the lot removes.
      1a: the lot removes no word; the whole journey suite (`25-journey.log`), then the Defects
      files on the last tree (`39-defects-journeys.log`).
      1b: the lot removes no word; the whole journey suite (`14-journey.log`), then the files of
      the trail, the switcher and compare on the last tree (`27-journey-final.log`).
- [ ] 4.4 The pairs at 390 and 1440 in both themes, one reduced-motion shot per shape, axe on
      every held state; the settled screens named as equal by their sums (lot 0 excepted).
      1a: `_work/shots/fix-loading-states/` (`compare.txt`, two manifests; `41-pair.log`).
      1b: `_work/shots/fix-loading-states/lot1b/` (`compare.txt`, two manifests; `28-pair-final.log`).
- [ ] 4.5 The code review and the UI review in its full form.
