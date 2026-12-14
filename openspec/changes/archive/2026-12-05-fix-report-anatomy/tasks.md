# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (two
rounds at most, A5) BEFORE any implementation; the code review
(sonnet, by mutation) and the UI review (opus, on the pairs) run in
parallel on one commit (A10); fix-first verdicts get one fix round to
the same implementer (A7); implementers never commit: the master lands
by strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev …`), never raw `go test`, `npm` or
`pnpm`. ORDER: this change lands AFTER `add-ui-page-anatomy` task 5
(which puts `TestRunReportView.vue` in `ANATOMY_EXEMPT`); task 1's
before cells are shot on that tree.

## 1. The before, on the tree with the exemption

- [x] 1.1 Clone the tip after `add-ui-page-anatomy` task 5 has landed;
      build and serve it (the BEFORE) on an unused port with the
      journey seed lane E used (the sweep's runs, the empty run, the
      parity run `ci-nightly#1` with its manual milestone). Shoot the
      gate's cells (design 6: the sweep's 36 report cells plus lane
      E's 52), clock frozen, reduced motion, fonts settled; record per
      cell the boxes of the four masked regions, the head's height,
      the top of the pane tabs strip. ORACLE: the cells and the boxes
      log; the parity cells read 145 (1440), 125 (820), 140 (390).
      DONE (fra lane, 2026-12-04): BEFORE = the tip `39543d2d` (anat5 uncommitted, so no exemption on it: see 4.1) on :8679 with lane E's seed plus five extra runs; 86 cells shot per side (the sweep's run and the parity run: overview, tests, defects, meta, result, bare; the summary sheet; plus the exception cells x-band, x-timeout, x-implicit, x-hidden, x-purge, x-empty), clock frozen, reduced motion; region boxes in `$HOME/.tmp-ci/fra-shots/gate/before-evidence.log`. The parity cells read 145 / 125 / 140.

## 2. The sub row: the resting word out, the id in

- [x] 2.1 The lifecycle item of `.rp-sub` renders "live now" (with its
      dot) for a live run and "closed" for a closed run, and NOTHING
      for a finished run; "finished by <reason>" for a non-explicit
      finish and the hidden tag are unchanged (design 3, C1).
- [x] 2.2 The run's id joins the sub row LAST through `TorEntityId`
      (`kind="run"`, the default text form; design 4); no host rule
      touches its `white-space`, `display` or width.
- [x] 2.3 Pins (the mechanics are the implementer's): the four
      lifecycle cases of 2.1 (a timeout finish reads "finished by
      timeout" once); the hidden tag as before (a hidden run under
      `?show=hidden` reads "hidden", a purge-pending one
      "deleted: purge pending"); the fixture's id `run_`-shaped (a
      foreign id renders raw through the passthrough); the id's text
      is `RUN-` plus the last seven characters of the run id, its
      `title` the full id, the last child of the sub row. ORACLE: red
      first for each pin (the word restored; the hidden tag dropped;
      the id absent; the id's prefix dropped), then green.
- [x] 2.4 The compact form's name yields (design 5, E1; the master's
      zone grant, design 9): in `MilestoneCombobox.vue`, under the
      `compact` class alone (the report's sub row passes it;
      `UnassignedRunsLane` does not), the control's root takes design
      5's MECHANISM (the line break computed on the floor, not the
      whole name) and the name truncates with an ellipsis down to the
      floor, the trigger's existing
      `title` keeping the full name; nothing else in the file moves.
      ORACLE: the band cell of 5.3 (the name ellipsized, the id on one
      line, the head equal); `UnassignedRunsLane`'s control pinned
      without the compact class.
      DONE: `TestRunReportView.vue` lifecycle item `v-else-if="run && run.lifecycle !== 'finished'"`.
      DONE: `TorEntityId kind="run" :id="testrunId"`, last child of `.rp-sub`; no host rule on it.
      DONE: `web/tests/reportHeadSubRow.spec.ts` (8 pins), RED first (`fra-logs/pins-red-1.log`: 5 failed), green after (`pins-green-1.log`); the six pin mutants red (`fra-logs/mutants/m-*.log`).
      DONE: `MilestoneCombobox.vue` `.mst-combo.compact` rules (basis = frame 108.1 + floor, `min-width: 0; max-width: max-content`, trigger and name free to shrink). FIX ROUND 1: the floor is **59 px**, after the WIDEST verdict chip (failed 52, passed/broken 60, skipped 64, unknown 72, no results 76 measured; 78 by the review): 342-78-16-80-108.1 = 59.9 at 1440 (83.9 at 390). The first figures, 86 (the spec) and then 85 (task 5.1), were measured with the "failed" chip alone and let the id add a line (head 144.5 to 164.5 at 1440) on a passed, broken or skipped band run. Band cells per verdict word (the run detail's verdict patched on the wire, the real chip renders the word), failed, passed, broken, skipped, unknown, no results, unstable at 1440, 820, 390 in both themes: head and strip top equal to BEFORE, or smaller where BEFORE wrapped (unknown, unstable, no results at 1440: 165 to 144.5); name ellipsized to 85.9 (failed), 77.9 (passed, broken), 73.9 (skipped), 65.9 (unknown), 61.9 (no results) at 1440. Pin: `reportHeadSubRow.spec.ts` "the floor leaves the widest chip, the id and the frame their room" (red at 85, green at 59); mutant "the floor back at 85": band cell 1440 passed/broken/skipped 144.5 to 164.5.

## 3. The three equal swaps and the INTERIM rules

- [x] 3.1 Re-apply lane E's sub-row patch
      (`_work/shots/e-dropped-out/patches/E-attempt-r1-subrow-NOT-LANDED.patch`)
      on the tip by hand, reading each hunk: the pane head on
      `TorPaneHeader` level 1 in its two rows, the filter bar on
      `TorFilterBar`, the pill and defect chips lowercase (the two
      `capitalize` lines in `RunOverviewView.vue` and
      `ResultDefectsTab.vue`) (design 7).
- [x] 3.2 The six INTERIM host rules (a to f, design 7), each beside the
      hand rule it copies, each comment naming zone P as its removal
      owner; the fold's `frees` measures the primitive's title row and
      the host's tail. Add the six to the anatomy's closeout list for
      zone P.
- [x] 3.3 The pins on the old head's classes in the report's specs
      updated to the primitive's (the zone slice red before, green
      after; each pin's intent kept, named in the report).
      DONE: lane E's sub-row patch applied hunk by hunk on the tip (it applied clean); the two `capitalize` lines retired.
      DONE (the six INTERIM rules ride with the patch, each naming zone P). OWED TO THE MASTER: the six on the anatomy's closeout list (a file outside this zone).
      DONE: `testRunReport.spec.ts` `.rp-left .rp-title` to `.tor-pane-header-title` (the only pin on the old head's classes).

## 4. The exemption lifted

- [x] 4.1 `web/tests/designLaw/migratedViews.ts`: the report's entry
      leaves `ANATOMY_EXEMPT` and joins `MIGRATED_VIEWS` (`rows: []`)
      in the same change (design 8). ORACLE: red first for L27 (a
      scratch copy keeping `.rp-title` at md/600) and L36 (a planted
      `text-transform: capitalize` in a scratch copy of the view),
      each restored and the restore's checksum logged; the anatomy
      block green with the report listed.
      DONE (fix round 1: the anatomy closeout had landed with the report exempt): the report's `ANATOMY_EXEMPT` entry and its two lines in `designSystemLaw.fixtures.spec.ts` ("the lists, pinned") are deleted, the three stale reasons reworded; the law spec 96 passed and the fixtures spec 43 passed (`fra-logs/fix1-law.log`, `fix1-fixtures.log`); the closeout prints "31 page view(s); 19 migrated, 12 exempt; 0 missing, 0 unknown" (18 and 13 before the lift). L27 and L36 plants red (`fra-logs/mutants/l27-rp-title.log`, `l36-capitalize.log`), restored.

## 5. The pixel gate

- [x] 5.1 Shoot the AFTER on the same seed and cells as 1.1. ORACLE:
      G1 to G4 (design 6) on every cell: the head's height equal to
      the before to the pixel; outside the four masks the comparator
      passes at `maxDiffPixelRatio` 0.001 and the pane tabs strip's
      top is unmoved; the id one line, its text the display form. The
      real id's box width at each width is logged and design 5's band
      boundaries recomputed from it. The triptychs (before, after,
      diff) and the comparator's logs ride with the report.
- [x] 5.2 The mutants of design 10, each run on a scratch copy and
      each RED where the table says (the id wrapped; the head 20 px
      taller; the strip 4 px lower under an equal head; the compact
      rules reduced to the ellipsis alone; the word
      restored; the prefix dropped; "closed" or the hidden tag dropped;
      the report in both lists; the report moved back to
      `ANATOMY_EXEMPT`, red only at the committed-tree re-check), each
      restored.
- [x] 5.3 The band and the exception cells at 1440, 820 and 390, both
      themes: a finished run with a manual milestone name of about 100
      px at 1440 and 130 at 390, a finish by timeout, a finish by
      implicit-batch. ORACLE: the band run's head equal before and
      after (G2), its name ellipsized with the full name in the title;
      no exception cell taller after than before except E1's named
      second line (+20 px), each such cell named.
      DONE: G2 and G3 equal on all 52 gate cells (head and strip top, `fra-logs/gate-g2g3g4.log`); masked comparator 76 pass / 12 fail, the 12 are the named exception cells (5.3); outside-mask maximum 1205 px = 0.00093; id box 80 x 12 on every cell.
      DONE: every mutant red where the table says, logs `fra-logs/mutants/`; 'moved back to ANATOMY_EXEMPT' is green in the clone (its base predates the entry), owed to the committed-tree re-check.
      DONE: band cell equal (145 / 125 / 140, name ellipsized); residue cells named in the report: timeout at 390 and implicit at 390 +20 (E1's second line), purge-pending at 1440 +19 (the before was clipped by the title block's max-height 120), timeout at 1440 -10, purge at 390 -5.

## 6. The lane's gates

- [x] 6.1 The report's vitest slice (`testRunReport*.spec.ts` and the
      zone's other report specs), the journeys (`ds-report-*.e2e.ts`),
      `dev check` (the lane gate), `dev lint` once at the end; the
      visual baselines `report-*` changed with their diffs read, then
      refreshed. ORACLE: the logs under `$TMPDIR` with the prefix
      `fra-`.
- [x] 6.2 Copy laws: no em dash in the touched UI copy; the vocabulary
      gate green (testrun, testcase); the status word lowercase.
      DONE with named exceptions: slice green but the two allowed reds (`mobileReportCompact`, `reportBackNavigation`); journeys 89 passed / 2 failed, both in `audit-cells.e2e.ts` and both red on the BEFORE tree too (`fra-logs/journey-ab-before.log`); `dev web lint` 0 errors (the view's indent warnings fixed by `eslint --fix`, whitespace-only); the `report-*` visual baselines are NOT refreshed: they fail on the BEFORE tree with the same magnitude (40524 px vs 41150), stale against this machine, so refreshing them would bake unrelated drift (the master's call at the quiet window).
      DONE: no em dash in the touched UI copy, the vocabulary gate green (the forbidden word absent from the diff), the status word lowercase (the two `capitalize` lines gone).

## 7. Reviews and landing (the master)

- [x] 7.1 Code review (sonnet, by mutation) and UI review (opus, the
      pairs both themes at 1440, 820 and 390, the parity pair from
      `just parity-capture` unchanged) on one commit; one fix round
      answers both.
- [x] 7.2 Land by strict pathspec after `add-ui-page-anatomy` task 5;
      the committed tree re-checked; E1's outcome and the INTERIM
      rules' removal owner recorded in the ledger.

## LANDED (the master's note, 2026-12-05 12:10 by the box clock)

The lane's six commits cherry-picked (`3741c892` the id on the sub row,
`b89ee964` the notes, `ec954f0e` the compact control pinned to the
sub row alone, `173b4f66` fix round 1: the floor at 59 px after the
widest chip with its pin, `00b04a72` the exemption lift,
`ca43b0bd` design 5). The reviews of record: opus UI rounds 1
(APPROVED) and 2 (APPROVED-WITH-FOLDS: F1 the overview pill's
`'no results'`, applied here); sonnet code rounds 1 (FIX-FIRST on the
floor) and 2 (APPROVED: the pin tight at 59, 60 reds too). The six
interim rules registered in the anatomy's closeout list and the L1
regex note ledgered (its owner's). On the landed tree: the closeout
reads 31 views, 19 migrated, 12 exempt; the law, fixtures and sub-row
specs 150 passed; `just lint` `0 issues.`. Task 6 (the committed-tree
re-check) is the final battery's web leg.

## THE MASTER'S LANDING NOTE (2026-12-05)

7.1 DONE: sonnet code round 1 FIX-FIRST on the floor (measured with one
chip word), round 2 APPROVED (the pin tight at 59 px, 60 reds too; the
lift's three edits exact; 42 band cells equal or smaller); opus UI
round 1 APPROVED (84 head crops, the purge cell's +19 px ruled a fixed
hidden clip), round 2 APPROVED-WITH-FOLDS (F1 the overview pill's
'no results', applied).
7.2 DONE: landed at d6b52ac9 after add-ui-page-anatomy task 5 (the
lane's six commits 3741c892 to ca43b0bd cherry-picked; the exemption
lifted; the six interim rules registered in the anatomy's closeout
list); the closeout reads 31 views, 19 migrated, 12 exempt; the quiet
web leg on the committed tree with its two allowed reds (2026-12-05);
`just lint` `0 issues.`. ROUTED: the compact frame's measured 108.1 px
as a token; the compact summary's legend overlap at 390 (the micro); L1's
regex note (its owner's). Archived.
