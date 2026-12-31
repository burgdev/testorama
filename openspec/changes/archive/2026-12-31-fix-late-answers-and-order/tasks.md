# Tasks

Lot 1 is Go; lots 2 to 4 and 6 are web and may all run at once (`design.md`, "The lots").
Every cell is red at the base on its own assertion and green at the lot's tip; every
mutant is run once and seen red, its file restored to the tip's sum.

## 1. Lot 1: the server's order (item 1)

- [x] 1.1 `CaseHistory`: the attempt's start and sequence, whichever the order named
      neither, follow the named keys in the last key's direction when the caller names no
      `seq`; the default is `created:desc`
- [x] 1.2 `internal/query/history_order_test.go`: two attempts whose ids sort against
      their sequences; the default and `created:desc` answer the later attempt first; a
      one-row cursor walk visits both, none twice; `seq:asc` named keeps the older first
- [x] 1.3 The history endpoint's `order` parameter in `openapi.go` (undocumented today):
      its default and its tie; `api/openapi-v1.json` regenerated
- [x] 1.4 Mutant: the two keys dropped (the Go cell reds on the id's order)
- [x] 1.5 Gates: `dev test CaseHistory internal/query`, `dev build`; the handoff names the
      readers of the default whose output turns (the TUI's history list, the CLI's history
      table, the MCP's get_case_history and its prompt packet)

Lot 1 note (implemented): the keys are appended by `historyOrder` (`internal/query/service.go`);
`compile.go` is untouched, so the cursor's fingerprint names them. The cells pin the two
keys apart as well: the start decides over the sequence, the sequence breaks a start tie,
and each follows when the other is named alone. The dated copy of the artifact
(`docs-site/static/openapi-specs/2026-11-09.json`) moved with `api/openapi-v1.json`,
byte for byte: `TestDeleteGroupOpenAPIDeclaresFilterCascadeAndDocsMatch` pins the two
equal. Lot 1 adds no journey cell and owes no shot.

## 2. Lot 2: the report's head and its Defects tab (items 3, 4, 5)

Lot 2 note (2026-12-30, the implementer): items 3, 4 and 5 are implemented and
verified in one lane; the head's waiting state is written into
`web/STYLEGUIDE.md`'s Loading pattern; the defect pager's held place is
`DefectView.vue`'s own (`pagerHeld`: the position's room kept by its own
glyphs, "0 / 0", hidden) beside the sheet's pager in the view; the evidence
pair (27 shots a side, one database, one clock) and every mutant's red are
in the lot's handoff.

- [x] 2.1 `TestRunReportView`: `currentRun` feeds every reader that names the run: the
      pane head's title, the verdict chip, the lifecycle word, the live state, the
      actions menu's Hide or Unhide verb and dialog, the Meta tab and its property
      strip, the switcher's inputs, the hidden, pinned and finished-by tags, the attention
      card, the build and commit chips, the milestone control, the Keep forever verb and
      its dialog; the boot watcher clears `report` on a run switch
- [x] 2.2 `defectPagerText`, `defectPagerIndex` and the Previous and Next verbs wait for
      `defectsUnread` to clear; the boot watcher raises `dseq`, `rsgseq` and
      `cheapSeq` on a run switch
- [x] 2.3 `fetchDefects` and `fetchRunSuggestions` keep their failure through
      `useErrorCopy`; `defectsLoadError` covers a failed feed with no row landed; a
      failed feed under landed rows raises one note with Retry
- [x] 2.4 `testRunReport.spec.ts`: the switch cell (B's read held, then failed); the
      pager cell (the queue held, then four rows); the three failed-feed cells; the
      changed filter whose read fails; mutants: the former filter's rows kept, the head reading `run`, the pager reading the half list, the catch clearing, the
      switch's three raises dropped (one mutant each), the clear of `report` dropped
- [x] 2.5 `report-switch.e2e.ts` (new): the switch with B held; the Defects tab with the
      queue held; the Defects tab with `/defects` failed; the arrival shot inside each
      condition before the assertions; axe
- [x] 2.6 Docs: the head's waiting state in `web/STYLEGUIDE.md`'s state ladder

## 3. Lot 3: the readers (item 1)

Lot note (2026-12-30, the lot's lane; logs under `/home/tobias/.tmp-ci/lateanswers-impl-lot3-logs/`):
ONE rule, `newerAttempt`, `newestFirst` and `latestAttempt` in `web/src/lib/lastRuns.ts`, and
`runAttempts` itself stands on it; the three readers take it, and no reader under the zone reads
`history[0]` or the wire's first row. The pair: `_work/shots/fix-late-answers-and-order/lot3/{before,after}/`,
12 shots a side, `pair.json` and `compare.json` beside them.

- [x] 3.1 `web/src/lib/lastRuns.ts`: the start-time rule exported beside `runAttempts`
      (`newerAttempt`, `newestFirst`, `latestAttempt`; `runAttempts` reads them). The rule's cells
      in `lastRunsStrip.spec.ts` red at the base (the exports absent) and green at the tip
      (`vitest-new-cells-at-base.log`, `vitest-zone-at-tip.log`: 159 passed).
- [x] 3.2 `ComposedResultDetail.historyRunRows`: `latest` and `attempts` by the rule
      (the entry's cell: the representative is the newest, its chip and link, the earlier attempts
      newest first, the client filter reads the representative; mutants M1 the first row again and
      M2 the attempts unsorted, both red: `mutant-M1.out`, `mutant-M2.out`).
- [x] 3.3 `CaseDetailView`: `latestFailure`, `statusKey`, `headTitle`, `identityItem`
      by the rule (`newestAttempt`; `latestFailure` is the rule's pick over the failing rows). Two
      cells in `caseDefectLinks.spec.ts` (the wire older first; the case's own read failed); mutants
      M3 to M6, one per reader, each red (`mutant-M3.out` to `mutant-M6.out`).
- [x] 3.4 `lastRunsStrip.spec.ts`, `composedResultDetail.spec.ts`,
      `caseDefectLinks.spec.ts`: the cells of the design's table, the wire older first; mutants: each
      reader taking the first row again (and M7, the rule itself returning the first row: six cells
      red, `mutant-M7-latestAttempt-first-row.log`); every restore checked by sha256 (`tip/SUMS`).
- [x] 3.5 `attempt-order.e2e.ts` (new): the case page and the History tab under a held
      history answered older first; the arrival shot before the assertions; axe
      (9 cells: J1, J2 and the settled J3 at 1440-light, 1440-dark and 390-light; the before 6 red on
      the defect line's sentence and the entry's status, 3 green settled; the after 9 passed;
      `journey-before.log`, `journey-after.log`).

## 4. Lot 4: the switches (items 2, 6)

Lot note (2026-12-31, the lot's lane; logs under `/home/tobias/.tmp-ci/lateanswers-impl-lot4-logs/`):
Milestones keys both reads by a sequence taken at the ask; the composable reads every list key
from the address again at a project change. `DefectsView` drops the debounced read the re-seeded
search and filter would arm, since the switch's own read already asks under them. The pair:
`_work/shots/fix-late-answers-and-order/lot4/{before,after}/`, 21 shots a side with their
`manifest.json`; 9 settled equal by sum, 12 arrival shots differ.
Fix round: `DefectsView` clears the former project's filter refusal at a switch; `ReDerivePanel` is
keyed by project (ruled into the lot), so no dry run crosses a switch. Journey cells M3 and D3
added; their pair: `lot4/fixround/{before,after}/` (the after holds all 33 shots, the 21 above
unchanged by sum; 6 new arrival shots differ, 6 new settled shots equal).

- [x] 4.1 `MilestonesView`: `loadSeq` and `unassignedSeq`, taken at the ask, checked
      before every write and `finally`
- [x] 4.2 `useDefectsRoute`: the list keys re-seed from the address when the project
      changes, before the new project is read
- [x] 4.3 `milestones.spec.ts` (away and back, both reads, landed and failed),
      `defectsRoute.spec.ts` (the keys after a switch); mutants: the sequence check
      dropped, the re-seed dropped
- [x] 4.4 `switch-answers.e2e.ts` (new): Milestones away and back with the first answer
      let in; Defects with `?status=open&q=login` switched; the arrival shots; axe

## 5. Lot 6: the compare's base (item 7)

Lot note (2026-12-31, the lot's lane; logs under `/home/tobias/.tmp-ci/lateanswers-impl-lot6-logs/`,
on `40af822f`): the defect base is a walk key, and an unread walk names no base (the trigger's
value and `default`, the menu's Oldest mark); Oldest still clears a named base while the walk is
unread; a named base on no loaded row is not called "oldest". The pair: `_work/shots/fix-late-answers-and-order/lot6/{before,after}/`, 12 shots a side,
the settled three equal by sum (the nav's build stamp masked). Not cured, reported in the handoff:
the server refuses a `?base=` that is no matched occurrence, so Swap over a non-matching target and
a picker row whose latest attempt is no occurrence now reach the error state.

- [x] 5.1 `CompareModeView`: in defect mode the address's base is one of the walk
      watcher's keys (defect mode alone: the other modes' walks re-fire on no base change)
- [x] 5.2 `defectCompareGroups.spec.ts`: the held page under a new base, the new walk
      held then answered; mutant: the base out of the keys
- [x] 5.3 `compare-base.e2e.ts` (new): the defect compare with the new walk held; the
      arrival shot before the assertions; axe
- [x] 5.4 The fix round (code review D1 to D3, UI review F1 and F2): the rows earlier
      walks read stand in for a base on a later page; the auto-walk budget is per walk;
      Swap takes only an occurrence; cells and mutants for each, `compare-base.e2e.ts`
      J3 and J4

## 6. Every lot's handoff

- [ ] 6.1 The evidence pair of the design's "Evidence": the before at `05ae312c`, the
      after at the tip, one recipe, the logs naming the commit and every shot's sha256
- [ ] 6.2 The type check once before the handoff, its log named; `dev lint` once at the
      end; `openspec validate fix-late-answers-and-order --strict`; the vocabulary gate;
      the typos count
- [ ] 6.3 The settled shots equal by sum on both sides, except lot 4's Defects after a
      switch and lot 2's Defects tab under a failed feed; the journey cells named for the
      lander's sharded run
