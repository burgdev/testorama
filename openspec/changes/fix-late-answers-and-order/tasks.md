# Tasks

Lot 1 is Go; lots 2 to 6 are web and may all run at once (`design.md`, "The lots").
Every cell is red at the base on its own assertion and green at the lot's tip; every
mutant is run once and seen red, its file restored to the tip's sum.

## 1. Lot 1: the server's order (item 1)

- [ ] 1.1 `CaseHistory`: the attempt's start and sequence follow the named keys in the
      last key's direction when the caller names no `seq`; the default is `created:desc`
- [ ] 1.2 `internal/query/history_order_test.go`: two attempts whose ids sort against
      their sequences; the default and `created:desc` answer the later attempt first; a
      one-row cursor walk visits both, none twice; `seq:asc` named keeps the older first
- [ ] 1.3 The history endpoint's `order` parameter in `openapi.go` (undocumented today):
      its default and its tie; `api/openapi-v1.json` regenerated
- [ ] 1.4 Mutant: the two keys dropped (the Go cell reds on the id's order)
- [ ] 1.5 Gates: `dev test CaseHistory internal/query`, `dev build`

## 2. Lot 2: the report's head and its Defects tab (items 3, 4, 5)

- [ ] 2.1 `TestRunReportView`: `currentRun` feeds every reader that names the run: the
      pane head's title, the verdict chip, the lifecycle word, the live state, the
      actions menu's Hide or Unhide verb and dialog, the Meta tab and its property
      strip, the switcher's inputs
- [ ] 2.2 `defectPagerText`, `defectPagerIndex` and the Previous and Next verbs wait for
      `defectsUnread` to clear
- [ ] 2.3 `fetchDefects` and `fetchRunSuggestions` keep their failure through
      `useErrorCopy`; `defectsLoadError` covers a failed feed with no row landed; a
      failed feed under landed rows raises one note with Retry
- [ ] 2.4 `testRunReport.spec.ts`: the switch cell (B's read held, then failed); the
      pager cell (the queue held, then four rows); the two failed-feed cells; mutants:
      the head reading `run`, the pager reading the half list, the catch clearing
- [ ] 2.5 `report-switch.e2e.ts` (new): the switch with B held; the Defects tab with the
      queue held; the Defects tab with `/defects` failed; the arrival shot inside each
      condition before the assertions; axe
- [ ] 2.6 Docs: the head's waiting state in `web/STYLEGUIDE.md`'s state ladder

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

## 5. Lot 5: the keys (item 8)

- [ ] 5.1 `TorFilter`: `held` published beside `editing` (the focus within the bar, a
      panel or a dialog open, no grace); `filterEdit` store: `held` beside `editing`
- [ ] 5.2 `RegistryLane.overlayOpen`: reads `held`
- [ ] 5.3 `torFilter.spec.ts` (the two facts through a blur), `defectsFrameV3.spec.ts`
      (Escape then `j` at once moves the cursor); mutant: `overlayOpen` reading
      `editing` again
- [ ] 5.4 `list-keys.e2e.ts`: `filterAtRest` and its two call sites retired; a cell for
      Escape then `j` at once; untraced, each red at the base
- [ ] 5.5 `ds-defects-look.e2e.ts`'s refused-filter cell stays green by its own truth;
      a red at the tip takes the wait the J7 review named, and the handoff says so
- [ ] 5.6 Docs: the filter bar's two facts in `web/styleguide/TorFilterBar.md`

## 6. Lot 6: the compare's base (item 7)

- [ ] 6.1 `CompareModeView`: in defect mode the address's base is one of the walk
      watcher's keys
- [ ] 6.2 `defectCompareGroups.spec.ts`: the held page under a new base, the new walk
      held then answered; mutant: the base out of the keys
- [ ] 6.3 `compare-base.e2e.ts` (new): the defect compare with the new walk held; the
      arrival shot before the assertions; axe

## 7. Every lot's handoff

- [ ] 7.1 The evidence pair of the design's "Evidence": the before at `05ae312c`, the
      after at the tip, one recipe, the logs naming the commit and every shot's sha256
- [ ] 7.2 The type check once before the handoff, its log named; `dev lint` once at the
      end; `openspec validate fix-late-answers-and-order --strict`; the vocabulary gate;
      the typos count
- [ ] 7.3 The settled shots equal by sum on both sides, except lot 4's Defects after a
      switch; the journey cells named for the lander's sharded run
