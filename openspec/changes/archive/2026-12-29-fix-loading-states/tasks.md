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

- [x] 2.1 Lot 2 of `improve-web-performance` is on `main`; its held places are read first.
      `b90c7bfe`, read first: `components/late/*`, `HeldRows`, `HeldPane`, `LateFailure`, the report's
      blank pane below 1024 and the card's room. They stand and are reused. The delta of the
      loading-skeletons requirement is re-derived over the text that archive left.
- [x] 2.2 J7 to J10 red at the base.
      `03-j7-j10-base.log`, `04-j9-base.log`, `09-j7code-base.log`; the ten unit cells red on an
      exported base (`05-units-base.log`). J8's position pin is green at the base (the hold of
      `improve-web-performance` delivers it); J8 is red there on the second line and `aria-busy`.
- [x] 2.3 The pills, the overview's cards, the failed tests, a test by its address (R1, R6).
      `14-lot2-cells-tip.log` (32 cells), `40-units-final.log`. The pills' numbers are keyed by the
      run that was read, the Total and the Tests badge too. The trend's card alone waits.
      The test's placeholder is `ResultDetailSkeleton`, extracted from `ComposedResultDetail`, and
      the body that takes its place does not fade in a second time. The unread trend card woke a
      dead resize observer in `RunOverviewView` (it never attached on `main`): removed, so the
      chart's labels stand as they did.
- [x] 2.4 The defect's shape and its pager (R1, R6); the lines of the lot's files (R8).
      J9 and J10 green (`14-lot2-cells-tip.log`). `DefectView` takes `unread` for an address that
      names a suggestion before the list is read; `DefectsView` passes it and holds the pager's
      count. The defect's layout shift at 390, 300 ms a read, three takes each: 0.420 base and
      0.421 tip with ten tests' failures, 0.514 and 0.516 on a defect without (`38-shift-base.log`,
      `39-shift-tip.log`). The moves come after the detail has landed (the head's lines and the tabs
      moving as later reads answer), so the placeholder's shape does not change the sum.
- [x] 2.5 The report's three placeholders wear the shared class (R4).
      U3's two new cells and the R4 cells (`14-lot2-cells-tip.log`, `40-units-final.log`). The held
      pane below 1024 no longer scrolls (axe `scrollable-region-focusable`, red at the base too).
- [x] 2.6 The fix round of both reviews. The Defects tab claims nothing until the run and both
      feeds are read, and a failed results read shows its error with Retry; the overview's refused
      code shows the part's error with Retry (`LateRunOverview`); a failed list behind a suggestion
      address says nothing of the pick and the sheet yields to its error. 16 new cells red at the
      reviewed tip and green now (`58-pair-tip.log`, `55-cells-fix.log`), thirteen mutants red
      (`mutant-f-*.log`), the proof requests (`59-proofs.log`), the pair in
      `_work/shots/fix-loading-states/lot2-fix/`.
      The re-check's round: at full width the layout yields to the list's error too, never a blank
      page (the J9 full width cell, red at `50ffe5d7`); the Defects placeholder holds while the run
      or either feed is unread, rows or none (one unit cell); the run switch clears the confirmed
      count with the other feed counts. The shots in `_work/shots/fix-loading-states/lot2-fix2/`.
      The hazard 6 sheet cell reads the defect feed's landing from the tab's number, not a row.

## 3. Lot 3: compare, the dashboards, the words

- [x] 3.1 Lot 2 of `fix-touch-floors` and lot 2 of `improve-web-performance` are on `main`.
      Both are ancestors of the base `7e0e928f` (the merges of Dec 28): their held places are read first and
      stand; `AttachmentPreview` keeps its shape and loses its dot and its lower case alone.
- [x] 3.2 J11, J12 and U5 red at the base.
      `03-j11-j12-base.log` (24 on their assertions; the other 20 stopped in the fixture), `04-j11-unified-base.log` (those 20, on their assertions), `05-u5-base.log` (U5: 28); the unit pins red
      on an exported base (`17-new-cells-base.log`, 12); the pair's before side red again with its shots
      (`25-pair-before-final.log`, 44 of 44).
- [x] 3.3 Both comparisons: the chips, the pairs' shape (R1, R3).
      J11 green (`26-pair-after-final.log`). `CompareFilterBar` takes a chip without a `count`: a short block,
      the name "Failed, loading", no click; `unread` after a failed read, the block's place held empty and no claim. The run
      comparison's chips count once the pairing answered, a failed one never; its pairs' rows stand where the
      change list lands (left and width within 2 px; at 390 the chips' second line, known only with the counts, moves it down 44 px, as at the base) and the sentence "pairing the two runs…" is gone. `CompareModeView`
      reads each rail for its own answer (a failed read: the house error state with Retry in the rail; a
      second read of the same walk keeps what stands); the defect comparison's chips count at once on an
      address that names no defect (nothing is read there: `control-look`'s J4 cell, four times red at the
      first whole-suite run `21-journey-full.log`, green on the final tip `23-journey-recheck.log`).
- [x] 3.4 The board: one placeholder from the landing to the widgets; the landing's failure
      on `TorErrorState`, with its role and its Retry (R3).
      J12 green (`26-pair-after-final.log`). `DashboardsLanding` draws the `board` placeholder while it reads and
      `TorErrorState` (an alert, with Retry) when the read fails; `DashboardBoardView` keeps a board that
      stands through a second read and says "not found" only once the list is read; `DashboardRuntime` holds
      the four cards under the board's own head (`TorSkeleton` gains `titled`). Six cells of
      `dashboardShellRoutes.spec.ts` and one of `torSkeleton.spec.ts` red at the base (`17-new-cells-base.log`).
- [x] 3.5 The remaining lines (R8), the live dot gone from each, and the pins the design names.
      U5 green (`06-u5-green.log`): the scan, and the 26 swept lines each on a busy element. The pins that
      moved: `dashboardShellRoutes.spec.ts` (two "Opening…"), `false-facts.e2e.ts` (one "Opening…", the defect
      Overview's lines by their case), `ds-defects-look.e2e.ts` (`/Loading the/` at none), `refreshStates.spec.ts`,
      `defectsDetailTabs.spec.ts`, `intentTokenMigration.spec.ts` (`08-moved-pins.log`). `run-view.e2e.ts` is
      untouched: "Loading the failed tests" stays.

## 4. Every lot

- [x] 4.1 Every mutant of the lot run once and seen red, the source restored by its sum.
      1a: eleven mutants red, each restored by sha256 (`mutant-*.log`).
      1b: fourteen mutants red, each restored by sha256 (`mutant-*.log` in the lot's logs).
      2: fifteen mutants red, each restored by sha256 (`mutant-*.log` in the lot's logs).
      3: eleven mutants red: eight unit mutants each restored by sha256 (`mutant-*.log`), the three that need
      a server (the run comparison's counts, the history rail's counts, the widgets' sentence back) in a copy
      of the tree, bundled and served there, their cells red before their first assertion
      (`18-journey-mutant-edits.log`, `19-mutant-bundle.log`, `mutant-journey-*.log`); the tree itself never
      held one.
      3, the fix round: twelve unit mutants red, each restored by sha256 (`fixround/mutant-*.log`), and eight
      journey mutants in one bundled copy of the tree, each cell red on its own message
      (`fixround/06-journey-mutant-edits.log`, `mutant-journey-cells.log`, `mutant-journey-attachments.log`).
- [x] 4.2 The unit specs of the touched files, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `scripts/token-lint.sh`, `dev web types` once, the bundle's sizes
      by view, `openspec validate --strict`, typos, vocabulary.
      1a: `36-specs.log`, `19-token-lint.log`, `37-types.log`, `28-bundle-delta.log`.
      1b: `20-specs.log`, `15-token-lint.log`, `11-types.log`, `13-bundle-delta.log`.
      2: `40-units-final.log` (91 files), `42-land-check.log` (law specs, token lint, openspec,
      vocabulary, typos), `19-types.log`, `44-bundle-delta.log` (js+css +711 B raw, +160 B gzip).
      3: `07-unit-first.log`, `09-compare-cells.log`, `29-land-check.log` (law specs, token lint, openspec,
      vocabulary, typos), `27-types-final.log`, `32-bundle-delta.log` (js+css +2360 B raw, +744 B gzip).
      3, the fix round: the whole unit suite on the final tree, 357 files, 7724 passed, 2 skipped
      (`fixround/13-units-all.log`, and again after the last edit, `fixround/18-units-after-last-edit.log`); `dev web types` exit 0 (`fixround/12-types.log`); `land-check`
      (`fixround/14-land-check.log`).
- [x] 4.3 A search of `web/tests/journey/` for each word the lot removes.
      1a: the lot removes no word; the whole journey suite (`25-journey.log`), then the Defects
      files on the last tree (`39-defects-journeys.log`).
      1b: the lot removes no word; the whole journey suite (`14-journey.log`), then the files of
      the trail, the switcher and compare on the last tree (`27-journey-final.log`).
      2: the words are "Loading run overview…", "resolving result…", "loading defect…", and the
      lower-case "loading history…" and "deriving transitions…": only the new cells name them
      (`36-words-grep.log`; the comparison's "resolving result…" is lot 3's). The 66 journey files of
      the screens touched: 1255 passed, 104 skipped, 0 failed (`32-journey-affected.log`).
      3: the words are "Opening…", "Loading dashboard…", "Loading widgets…", "pairing the two runs…" and the
      twenty-six lower-case lines: only the new cells and the three pins that moved name them
      (`33-words-grep.log`). The whole journey suite on the final tip (`34-journey-final.log`): 1464 passed,
      104 skipped, 0 failed; the run before the last fix (`21-journey-full.log`) had four red, the J4 cell of
      `control-look` on the defect comparison's chips.
      3, the fix round: the changed wording is pinned by no other journey file (grepped). The lot's cells on
      a fresh world: 72 of 72 (`fixround/05-journey-lot3-fresh.log`); after the attachments cell's last edit, 64 of 64 (`fixround/08-pair-after.log`).
- [x] 4.4 The pairs at 390 and 1440 in both themes, one reduced-motion shot per shape, axe on
      every held state; the settled screens named as equal by their sums (lot 0 excepted).
      1a: `_work/shots/fix-loading-states/` (`compare.txt`, two manifests; `41-pair.log`).
      1b: `_work/shots/fix-loading-states/lot1b/` (`compare.txt`, two manifests; `28-pair-final.log`).
      2: `_work/shots/fix-loading-states/lot2/` (`compare.txt`, `settled.txt`, two manifests, a second
      take; `29-pair-before-2.log`, `30-pair-after-2.log`). 16 of 18 settled names have an equal shot.
      The overview at 390 differs by 1 to 2 colour levels in both themes; repainted whole, base and tip
      are byte-identical, with identical boxes and computed styles (`settled.txt`).
      3: `_work/shots/fix-loading-states/lot3/` (`compare.txt`, two manifests, the sheets;
      `25-pair-before-final.log`, `26-pair-after-final.log`): both sides shot on one world and one clock. 6 of
      12 settled names byte-equal (every 390 pair); the six at 1440 differ by the build stamp's clock in the
      rail and anti-aliasing on rounded corners. Of the key views only `projects-overview` (light) ran (`31-visual-ab-overview.log`): base and tip
      byte-identical on one fresh seed; the 17 after it did not run on either side. It is red at the base too (its baseline predates
      the seed's runs), not this change's.
      3, the fix round: `_work/shots/fix-loading-states/lot3/fixround/` (`before/` at `7e0e928f`, `reviewed/`
      at `378a3c55`, `after/`; three manifests, `compare.txt`, `compare-reviewed-to-after.txt`): one snapshot
      world, one clock, 88 shots a side. The settled screens equal the base's by sum at 390; at 1440 they
      differ by the build stamp and at most one colour level on corners.
- [x] 4.5 The code review and the UI review in its full form.
