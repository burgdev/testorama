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

- [ ] 3.1 `web/src/lib/lastRuns.ts`: the start-time rule exported beside `runAttempts`
- [ ] 3.2 `ComposedResultDetail.historyRunRows`: `latest` and `attempts` by the rule
- [ ] 3.3 `CaseDetailView`: `latestFailure`, `statusKey`, `headTitle`, `identityItem`
      by the rule
- [ ] 3.4 `lastRunsStrip.spec.ts`, `composedResultDetail.spec.ts`,
      `caseDefectLinks.spec.ts`: the cells of the design's table, the wire older first;
      mutants: each reader taking the first row again
- [ ] 3.5 `attempt-order.e2e.ts` (new): the case page and the History tab under a held
      history answered older first; the arrival shot before the assertions; axe

## 4. Lot 4: the switches (items 2, 6)

- [ ] 4.1 `MilestonesView`: `loadSeq` and `unassignedSeq`, taken at the ask, checked
      before every write and `finally`
- [ ] 4.2 `useDefectsRoute`: the list keys re-seed from the address when the project
      changes, before the new project is read
- [ ] 4.3 `milestones.spec.ts` (away and back, both reads, landed and failed),
      `defectsRoute.spec.ts` (the keys after a switch); mutants: the sequence check
      dropped, the re-seed dropped
- [ ] 4.4 `switch-answers.e2e.ts` (new): Milestones away and back with the first answer
      let in; Defects with `?status=open&q=login` switched; the arrival shots; axe

## 5. Lot 6: the compare's base (item 7)

- [ ] 5.1 `CompareModeView`: in defect mode the address's base is one of the walk
      watcher's keys (defect mode alone: the other modes' walks re-fire on no base change)
- [ ] 5.2 `defectCompareGroups.spec.ts`: the held page under a new base, the new walk
      held then answered; mutant: the base out of the keys
- [ ] 5.3 `compare-base.e2e.ts` (new): the defect compare with the new walk held; the
      arrival shot before the assertions; axe

## 6. Every lot's handoff

- [ ] 6.1 The evidence pair of the design's "Evidence": the before at `05ae312c`, the
      after at the tip, one recipe, the logs naming the commit and every shot's sha256
- [ ] 6.2 The type check once before the handoff, its log named; `dev lint` once at the
      end; `openspec validate fix-late-answers-and-order --strict`; the vocabulary gate;
      the typos count
- [ ] 6.3 The settled shots equal by sum on both sides, except lot 4's Defects after a
      switch and lot 2's Defects tab under a failed feed; the journey cells named for the
      lander's sharded run
