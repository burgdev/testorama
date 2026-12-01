# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit": the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (sonnet, or opus by complexity); fix-first
verdicts get a fix round; implementers never commit: the master lands
by strict pathspec, then the committed tree is re-checked. Skipping a
review step is a violation, not an optimization. Commands go through
`just`. Every task names its ZONE (design 5) and its ORACLE. THE
LANDING ORDER is design 6's, not this list's: tasks 1, 9, 10 and 11
(the sweep's own lanes) land FIRST, beside the anatomy's P and before
the anatomy's wave 2 opens, and release their files; tasks 2 to 8
(the zones) land with the anatomy's waves, each in the landing that
puts its views on the anatomy. THE THREE ENDS of every row are design
4's (fixed with a mutant red at its line, a product fix in a zone by
this change's requirement; deleted with the ruling cited;
re-quarantined as a product red under the owner of the product fault:
an OPEN lane, or a ledger entry once that lane has landed, never a
lane that has landed), and the oracle of every lane is the same: the
owner's grep (`grep -rn "Owner: fix-web-red-set" web/tests | wc -l`)
before and after its landing, per file; the slice's `Tests` and
`Errors` lines; and the record, per row, of its end and its evidence.
The product-red count runs across the landings (design 8: every row
whose end found the product wrong, both ends together; 40 warns, 73
blocks). A BEFORE red is
recorded, never asserted: its log lands under `$TMPDIR` with this
change's prefix (`fwr-`), never a bare `/tmp` name. A review runs on
the fallback while the Claude weekly quota is out (it ran out at about
10:30 on 2026-11-29 and resets at 23:00 Europe/Zurich); the sonnet and
opus confirmations are owed on the record, named at each landing. A
lane works in its own clone, never in the shared checkout. No lane
runs a test, a lint, a sweep, a build or a demo while a measurement
owns the box: the master says when the box is free.

- [x] 0. THE SPEC REVIEW (no zone; this change's four files): the
      fallback's verdict first, then the opus review when the weekly
      quota returns. Read against the record: the clusters and their
      counts against `qwr-sidecar.json` and the owner's grep (244 in
      44 files at `eb03dff3`); the nine errors against
      `mvg-qwr-gates/slice.log` and the stacks of `qwr-exp3` to
      `qwr-exp6`; the zone table (design 5) against the anatomy's
      design 6 and the spec files' imports (every one of the 44 files
      once, every straddler named); the MODIFIED requirement against
      the quarantine's delta WHOLE (its text verbatim until the
      amendment, its name verbatim; if the quarantine's text is
      amended before its archive, this block is re-quoted at task 0);
      the stable-fact contract against the test strategy's "No oracle
      waits on a transient state" and the timing-bound law; the
      expected dispositions (design 9) and the trigger's rule against
      the advice's words; the owner's delegation carried verbatim in
      the proposal. Its verdict is folded into design.md; a fix-first
      verdict gets a fix round before task 1 opens (the fallback's
      first, 2026-11-29, seven items, folded: the second mutant that
      proves the wait; the count's definition; the anatomy's wait,
      written by that round into the anatomy's task 2, the one line of
      that change it touches; the re-quarantine's owner; the record's
      numbers; the scope statement; the form). Review tier of the
      code reviews: sonnet per cluster, by mutation (design 7).
      ORACLE: the review record; `npx --no-install openspec validate
      fix-web-red-set --strict` ends `Change 'fix-web-red-set' is
      valid`; `bash scripts/check-vocabulary.sh` and a direct grep of
      the em dash over `openspec/changes/fix-web-red-set/` find
      nothing.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being
      out, a GLM reviewer took the brief; FIX-FIRST, seven items, all
      spec text, folded in one round (the second mutant that proves the
      WAIT; the trigger's count over both ends; the anatomy's wait
      written into its own task 2; the re-quarantine's owner an open
      lane or a ledger entry; the record's numbers, 244 in 44 files,
      row 107 annotated and lifted; the scope statement; the form; the
      archive order); a fresh re-review found every item folded and one
      number left, folded by the master in the commit after the spec's.
      THE OPUS REVIEW IS OWED on the record against
      _work/briefs/spec-review-web-red-sweep.md.)

      (THE OPUS REVIEW OF RECORD, 2026-11-29, after the quota returned:
      every ruling CONFIRMED (the fallback's approval and its seven
      folded items; the waves; the OWED clause of task 8; the closeout of
      task 12 requiring Errors 0, none of the nine carried; both deltas,
      the MODIFIED block whole by diff against the quarantine's own
      delta, lawful through task 13's order; the copy laws; the
      stable-fact contract; the 30 percent trigger). FIX-FIRST on five
      items, all text, folded by the master: (1) `caseCollab.spec.ts`
      had two open lanes in wave 1, ruled to H, X keeping
      `defectsRoute.spec.ts` alone and its oracle falling by two; (2)
      the cause of errors 5 and 6: both stacks end in the getter
      `CasesView.vue:699` registered, the second reached from
      `DefectsView.vue:1120`'s subscribe, which passes no key; (3) error
      9's line: the legacy push is at `:148`; (4) lane U's six shell
      files re-run on a tree carrying P's D1 before U lands; (5) Q16's
      title rewritten to the law, no rung named, no em dash. The
      reviewer's count: 2 requirements, 25 scenarios, two deltas, 14
      tasks; the owner's grep reads 244 in 44 files, a plain grep 245
      through a comment. A FRESH OPUS RE-REVIEW OF THE FOLD is owed
      before task 1 opens.

      (THE RE-REVIEW, 2026-11-29, opus, fresh: the citations true to the
      code, the MODIFIED block whole by diff against the quarantine's
      delta, the counts matched, the copy laws, validate. FIX-FIRST on
      five items, folded by the master: two survivors of the fold (A2
      takes caseCollab after task 9; X's oracle reads one file), the
      zone map P's while P is open and lane U's edit on P's landed map,
      the report lane's cross-reference to task 8, and the re-run's
      record given its place in task 1's oracle; with the reviewer's
      note, that tasks 1 and 11 are one lane, said in both. A THIRD
      FRESH RE-REVIEW is owed before task 1 opens.)

      (THE THIRD RE-REVIEW, 2026-11-29, opus, fresh: every folded item in
      place, the old wording gone, each wave 1 lane's files listed with
      no overlap in time, tasks 8 and 10 and design 6.3 in agreement,
      the MODIFIED block whole by diff, the counts, the copy laws,
      validate. FIX-FIRST on two items, both consequences of the rule
      that U lands after P, folded by the master: design 6.1 now lands
      U after P whole, its map entry on P's landed map; and U lands
      after H as well, or a remainder found after its landing is a
      product red under a ledger entry. A FOURTH FRESH RE-REVIEW is
      owed before task 1 opens.)

      (THE FOURTH RE-REVIEW, 2026-11-29, opus, fresh: every earlier item
      in place, the hand-offs H then U and P then U read, the MODIFIED
      block whole, the counts, the copy laws, validate. FIX-FIRST on two
      items and a nit, folded by the master: the one rule, U lands after
      P whole (its map step) and after H, now in the same words in task
      1, task 11's heading and design 6.1; a dropped closing parenthesis
      in the second record restored. A FIFTH FRESH RE-REVIEW, scoped to
      the three sentences, is owed before task 1 opens.)

      (THE FIFTH RE-REVIEW, 2026-11-29, opus, fresh: task 11's heading
      and design 6.1 read the same, the clauses, the parenthesis, the
      MODIFIED block, the counts, the copy laws, validate. FIX-FIRST on
      ONE sentence, task 1's, and the fault was in the text the fourth
      re-review supplied: after H pointed at task 11, the lane's own
      task, and an old alternative stood that let U land early. Folded
      by the master in the reviewer's words: after P whole (its map
      step, the anatomy's task 1.6) and after H (task 9), rebased onto
      both landings. The reviewer stated that with this sentence fixed
      the change is ready; a SIXTH FRESH CONFIRMATION of the one
      sentence is owed before TASK 1 opens; lanes H and X (tasks 9
      and 10), which the sentence does not govern, open now.)

      (THE SIXTH CONFIRMATION, 2026-11-29, opus, fresh: APPROVED at
      60359553. Task 1's sentence, task 11's heading and design 6.1 say
      one thing; the old alternative gone from the live text; the
      citations hold (the anatomy's 1.3 is D1, 1.6 the zone map; task 9
      is lane H); the MODIFIED block whole; 2 requirements, 25
      scenarios, two deltas, 14 tasks, 1 ticked; the copy laws; validate
      strict. THE SPEC IS CLOSED: a review of record and five fresh
      re-reviews, the folds shrinking from five items to one sentence.
      Task 1, lane U, opens by its own rule once P and H have landed;
      lanes H and X opened at 60359553.)
- [x] 1. LANE U (P's zone), the shell's and `ui/`'s own specs (design
      5, row U's first six files; the sweep's own SHELL LANE carries
      them, since the anatomy's P task carries no red specs; it lands
      in wave 1, beside the anatomy's P; its six files are re-run on a
      tree that carries P's D1 (the anatomy's task 1.3: the topbar
      `TorFilter` removed, `filterable` retired) before U lands: U lands
      after P whole (its map step, the anatomy's task 1.6) and after
      H (task 9), rebased onto both landings with the six files
      re-run, recorded). The spec files under
      `web/tests/`: `appLanding.spec.ts` (6, A 6: the landing's route
      names moved; the spec's router pushes are brought to `routes.ts`'s
      current names, the lines cited), `navRailRound3.spec.ts` (2, A
      2: source scans over `App.vue`'s style), `shellNavOverhaul.spec.ts`
      (1, A 1: the Settings entry point's href), `sidebarChrome.spec.ts`
      (2, A 1, S2 1; its test at `:233` to `:254` was retargeted by the
      anatomy's P3 to pin the removed compact filter rule's absence, the
      annotated rows untouched), `spaceMarkLetter.spec.ts` (1, A 1: the rail's
      space options), `runTotals.spec.ts` (1, A 1: `TorCounterBar`
      mounted alone, the straddler over `ui/` that is U's). The product
      files (`App.vue`, `components/nav/**`, `components/ui/**`, the
      shell views) are the anatomy's P's: a row whose fix needs a
      product edit there is ROUTED to P's lane while P is open (the
      request under the anatomy's rule: the row lifted in P's landing
      with its mutant, its record this change's), and is a product red
      under a ledger entry once P has landed (the Owner line re-pointed
      to the entry's change with the evidence); never edited here, and
      never under a lane that has landed. ORACLE: each of the 13 rows
      fixed with a mutant red at its line, or re-quarantined under its
      owner with the reason; the annotations lifted; each product edit
      P's landing record names with its mutant; the owner's grep for
      the six files reads 0 before any re-quarantine under the new
      owner is counted, and the slice's count for each file; the
      slice's `Tests` and `Errors` lines; the six files' reading on a
      tree carrying P's D1 (P's landing sha named), recorded before U
      lands; sonnet by mutation (the fallback first, the confirmation
      owed).

      (LANE U DONE 2026-11-30 at c467dc51 by a GLM lane in its clone on the landed P and H: the thirteen shell rows fixed as STALE SPECS with their mutants red at their lines, the annotations lifted, no product red and no re-quarantine. THE TASK'S CAUSE FOR THE APP LANDING WAS WRONG, corrected by the lane's reading, which the review confirmed: the route names never moved (routes.ts:96, :161); the six rows were the resolver's start_page through the prefs store (AppLanding.vue:47, since 01082288), the per-browser memory through prefs.lastProject (:53), and the auth probe (prefs.ts:391) that App.vue:695 kicks and the old spec never did. The rail's two: an unanchored indexOf matching a theme comment (App.vue:609) and the tip as TorPopover's slot since S6b. The href: the memory in the prefs store (App.vue:268). The sidebar's two: the popover engine's facts on the fake clock through pastOwnTimer. The space options: the nav_collapsed device pref. The run totals: the pill's two figures (22769b05). THE FALLBACK CODE REVIEW OF RECORD (GLM, Claude's five-hour limit being spent; the sonnet confirmation OWED at 09:00): APPROVED on the fallback, no fix-first item; twelve mutants re-planted, eleven killed at their lines, one held by its nature (a prefix-preserving class rename a substring scan cannot see); the before map re-read independently, thirteen red each with its Reason line as its first error; the owner's grep 199 to 185, never rose. The master's verification on a pristine copy: the eight files 58 passed, vue-tsc and eslint clean, the whole slice 276 files passed with the red set's six errors.)
      (THE SONNET CONFIRMATION OF RECORD, 2026-11-30 at 13:10, a
      CONTINUATION: the first confirmation lane died mid-build at about
      11:34 with its clone at 22c527c9 and no web dist; the second
      resumed from that clone, built the dist first, and read every
      oracle true: APPROVED, no fix-first item, the fallback's verdict
      confirmed. The eight files 58 passed; the owner's grep 185; the
      checker 186; the whole slice 276 files, 3751 passed, 185 expected
      fail, 2 skipped, the red set's six errors and no stray failure.
      FOUR MUTANTS re-planted, each killed at its line: AppLanding.vue:47
      at appLanding.spec.ts:96; App.vue:1558 (a REAL rename, placeholder
      to hint; a prefix-preserving one, placeholderX, survived, the one
      the fallback held by nature) at navRailRound3:127; the metrics
      registry entry at docsLinks:80; TorStatusCount.vue:118 at
      runTotals:118. Q16 on JOURNEY_PORT 18785: six passed with the 44px
      cell expected-fail; the forced first rung (useNameFit.ts:56) red
      at :249 by 201 pixels; an EXTRA mutant, rung 1 skipped, red at
      :270 (the FIRST that fits), the half the brief's mutant does not
      reach. The gates green: token lint, vocabulary, design zones (422
      files), vue-tsc, eslint on the nine files. The rulings: the
      registry edit, the landing's cause, the sidebar fake clock (on the
      fallback's reading, no sidebar mutant planted), the Q16 law as
      written, the probe's coupling to data-rung noted for a later
      cleanup, PILLS_REF's stale name kept at the re-seed's cost. Three
      journey servers stopped by pid, nothing on 18785, the scratch
      clone removed. THE RECORD IS CLOSED; the logs under
      $HOME/.tmp-ci/rvu2-*.)
- [ ] 2. ZONES A1 AND A1b (design 5; they land with the anatomy's wave
      2, after tasks 1, 9, 10 and 11). A1's spec files: the two
      straddlers the anatomy names A1's, `listsScrollTables.spec.ts`
      (4: A 1, S2 1, T 2; the `RouterLink` stub at `:85` given its
      shape and the route, the compact toolbar's selectors to the
      List anatomy's truth once A1 has migrated Test runs) and
      `intentTokenMigration.spec.ts` (1, A 1: the status-hue ledger
      gains the entry for the selector that reads a hue, with the
      reason, or the reader is re-quarantined under the owner of its
      file). A1b carries none (named so the count is whole). The
      product files are the anatomy's A1's and A1b's. ORACLE: each of
      the 5 rows fixed with a mutant red at its line, deleted with the
      ruling cited, or re-quarantined as a product red under its
      owner; the annotations lifted; each product edit A1's landing
      record names with its mutant; the owner's grep for the two
      files reads 0 (or the re-quarantined rows by their new owner);
      the slice's count per file; the slice's `Tests` and `Errors`
      lines; the review under the anatomy's tier for the landing, the
      red-spec record read by this change's master.

- [x] 3. ZONE B, Defects (design 5; the anatomy's wave 2). The spec
      files: `defectCompareGroups.spec.ts` (2: A 1, S1 1),
      `defectsFloorsFx.spec.ts` (2, A 2: a product line in D's
      `report/compare/BaseTrigger.vue` is D's, routed, or a product
      red), `defectsRunsParity.spec.ts` (1, M 1) and
      `defectsRunsPolish.spec.ts` (2: A 1, M 1), which also END ERRORS
      7 AND 8 (design 3: the mount installs the route; the mutant, the
      route removed, returns the two errors), `defectsShellRedesign.spec.ts`
      (1, A 1), `defectsSuggestionLifecycle.spec.ts` (5, T 5: the
      mount installs a router, the same cause as errors 7 and 8:
      `SuggestionOverview` renders `ResultErrorBlock`, `TracebackView`,
      `useOverlayRoute`). B takes
      `defectsRoute.spec.ts` after X (task 10) and `defectsWorkflows.spec.ts`
      after H (task 9). The product files are the anatomy's B's.
      ORACLE: each of the 13 rows fixed with a mutant red at its line,
      deleted with the ruling cited, or re-quarantined as a product
      red under its owner; the annotations lifted; each product edit B's
      landing record names with its mutant; errors 7 and 8 gone from
      the whole slice's `Errors` line; the owner's grep for the six
      files reads 0 (or the re-quarantined rows by their new owner);
      the slice's count per file; the review under the anatomy's tier,
      the red-spec record read by this change's master.
      (LANE B DONE 2026-12-01 at 4e4773fa by a GLM lane in its clone on
      the landed P, H, X and U, continued after GLM's limit and fixed
      once: 13 rows lifted by their causes with their mutants red (the
      compare spec's teleported read, the router missing from three
      mounts, the class list read as a substring, the legacy prefs key,
      the T cluster's router), one RE-QUARANTINED under lane D
      (defectsFloorsFx row 94: BaseTrigger's weight 500 is lane D's
      file); the owner's grep 185 to 172; the fallback code review's
      two items and the opus UI review's six P1s folded (D7 onto
      TorSection in the detail's own OverviewTab, Provenance's note
      outside the dl, the empty state's four ills, no Overview under a
      failed load, back-name Defects, the placeholder in the closed
      vocab's form) and the master-assigned widening (filterContexts
      gains the title field: the bare-word chip no longer "tok field
      unknown"); the defect header a RECORDED EXCEPTION (design 9). The
      sonnet confirmation of the fallback review CONFIRMED, APPROVED,
      every fold mutant red; the opus UI re-review APPROVED. The
      baselines' refresh absorbs nine landings' drift since dcdd7d9c,
      said in the record. The master's verification on the worktree:
      the zone slice 17 files 319 passed, the law 137, vue-tsc, eslint
      on the 12 files, the token lint, the quarantine 174, the zones
      422, the Go sub-zone ok twice.)

- [ ] 4. ZONE A2, Cases (design 5; the anatomy's wave 3). The spec
      file: `caseShellParity.spec.ts` (3, A 3: the divider's value and
      the bounds, read on the separator once A2 has migrated Cases).
      A2 takes `caseCollab.spec.ts` after task 9. The product
      files are the anatomy's A2's. ORACLE: each of the 3 rows fixed
      with a mutant red at its line, deleted with the ruling cited, or
      re-quarantined as a product red under its owner; the
      annotations lifted; each product edit A2's landing record names
      with its mutant; the owner's grep for the file reads 0; the
      slice's count per file; the review under the anatomy's tier.

- [ ] 5. ZONE C, the dashboards section (design 5; the anatomy's wave
      3). The spec files: `boardWidgetView.spec.ts` (5, A 5),
      `dashboardChartLabels.spec.ts` (1, A 1: `lib/dashboardCharts`,
      no zone's file; a product fix there is this lane's by subject,
      recorded), `dashboardShellRoutes.spec.ts` (6: A 5, S1 1),
      `dashboardTabs.spec.ts` (4, A 4), `dashboards.spec.ts` (2: A 1,
      S1 1), `dashboardsUxOverhaul.spec.ts` (8: A 5, S1 2, S2 1; row
      84's toast read converted by H in task 9, its own cause C's),
      `primitives.spec.ts` (1, A 1), `projectCreate.spec.ts` (5: A 1,
      S1 1, S2 3), `virtualProjectsSpaceBinding.spec.ts` (1, S2 1). The
      product files are the anatomy's C's (`settings/VirtualProjectsSection`
      is F's: routed). ORACLE: each of the 33 rows fixed with a mutant
      red at its line, deleted with the ruling cited, or
      re-quarantined as a product red under its owner; the annotations
      lifted; each product edit C's landing record names with its
      mutant; the owner's grep for the nine files reads 0 (or the
      re-quarantined rows by their new owner); the slice's count per
      file; the review under the anatomy's tier.

- [ ] 6. ZONE D, the compare modes (design 5; the anatomy's wave 4).
      The spec files `attachmentCompareViews.spec.ts` (28) and
      `attachmentPairing.spec.ts` (18) after H (task 9): none expected
      to remain (every row is the P cluster's); a row that stays red
      by a NEW reason after the Pinia shape is D's here, its Reason
      line re-read. The product files are the anatomy's D's
      (`components/report/compare/**`). ORACLE: each product edit D's
      landing record names with its mutant; the owner's grep for the
      two files reads 0 (or the re-quarantined rows by their new
      owner); the slice's count per file; the review under the
      anatomy's tier.

- [ ] 7. ZONE F, the Settings family (design 5; the anatomy's wave 4).
      No annotated spec file is F's by its product files (named so the
      count is whole); F takes `detectionPolicyForm.spec.ts` after H
      (task 9) and routes its requests in `groupingSettings.spec.ts`
      and `virtualProjectsSpaceBinding.spec.ts` to E and C. ORACLE:
      the owner's grep names no file of F's; each product edit F's
      landing record names with its mutant (the requests routed to it);
      the slice's count.

- [ ] 8. ZONE E, the report (design 5; the anatomy's wave 4, thin and
      gated). The spec files: `attachmentHtmlRender.spec.ts` (9, M 9:
      the `vue-router` mock at `:43` exports `useRouter`),
      `groupingSettings.spec.ts` (12: A 9, S1 3), `liveTreeMerge.spec.ts`
      (8: A 2, S1 6), `phantomSelection.spec.ts` (2: A 1, S1 1),
      `refreshStates.spec.ts` (10: A 7, S1 1, S2 2),
      `reportBackgroundLoading.spec.ts` (6, A 6),
      `reportDefectsPicker.spec.ts` (9: A 1, S1 8),
      `reportDefectsTabLink.spec.ts` (5, S1 5), `reportDefectsUx.spec.ts`
      (7: A 1, S1 3, S2 3), `reportDetailSheet.spec.ts` (19: A 15, S1
      3, S2 1), `reportFilterGroups.spec.ts` (8, F 8: the fixture
      loads the run the filter sits under, or the testid to its place
      under the one-shell state), `reportRunSuggestions.spec.ts` (5,
      S1 5), `reportV3List.spec.ts` (10: A 2, S1 7, S2 1; the three
      1700 ms sleeps converted by H in task 9),
      `runViewAndMarkers.spec.ts` (3, A 3), `scrollLaw.spec.ts` (2, A
      2; it also ENDS ERROR 9: the spec's URL brought to the
      space-scoped route, the mutant the legacy path restored), and
      `testRunReport.spec.ts` (14: A 12, S1 1, S2 1; rows 235, 241 and
      242 also END ERRORS 1 TO 3 by design 3's reading: the merged
      listener's fix in the view, or in the spec's mount; the mutant
      the duplicate click source restored). The product files are the
      anatomy's E's (`TestRunReportView.vue`, `components/report/**`
      minus `compare/**`); `components/filter/**` is P's and
      `composables/useOverlayRoute.ts` the shell's (P's): a fix
      needed there is routed to P's lane while P is open, or the row
      is a product red under a ledger entry once P has landed. IF E
      DROPS OUT (its pixel gate unmet, recorded in the
      anatomy's archive notes), the sweep opens its own REPORT LANE
      for these 16 files with this task's zone and oracle, and a
      product fault in the report's files becomes a product red under
      an entry the ledger opens. ORACLE: each of the 129 rows fixed
      with a mutant red at its line, deleted with the ruling cited, or
      re-quarantined as a product red under its owner; the annotations
      lifted; each product edit E's landing record names with its
      mutant (the merged-listener fix among them, design 3); errors 1
      to 3 and 9 gone from the whole slice's `Errors` line; the
      owner's grep for the 16 files reads 0 (or the re-quarantined
      rows by their new owner); the slice's count per file; the review
      under the anatomy's tier, the opus confirmation owed before the
      closeout whatever the fallback approved (the parity surface).

- [x] 9. LANE H, THE HELPERS: the stable-fact helper, the flake
      cluster, and the P cluster (the sweep's own; the ONE owner of
      the shared test helpers and `web/tests/setup*` while it is open,
      released at its landing; it lands in wave 1, beside the
      anatomy's P, before task 2 opens). ZONE: `web/tests/helpers/stableFact.ts`
      (new: `waitForFact`, `piniaOf`, `toastsOf`, the debounce shape;
      design 2's contract, the bound's comment with its quiet
      measurement, its multiple and the fact it proves, the reading
      recorded) and the mount helper or the per-spec `beforeEach` that
      is the Pinia shape (`web/tests/setup.ts` unchanged, or changed
      with its reason, never a Pinia for every spec file); the P rows
      of `attachmentCompareViews.spec.ts` (28), `attachmentPairing.spec.ts`
      (18) and `echartsCore.spec.ts` (1); the flake sites of design 2's
      table: `caseCollab.spec.ts:485`, `defectsWorkflows.spec.ts`
      `:849`, `:892`, `detectionPolicyForm.spec.ts` `:353`, `:371`,
      `defectsPattern.spec.ts:545`, `reportV3List.spec.ts` `:460`,
      `:482`, `:529`, and the toast read in row 84's body of
      `dashboardsUxOverhaul.spec.ts` (the row stays C's: its Reason is
      another assertion). THE THREE FILES pass to D and U (task 11) at
      the landing. ORACLE: each of the 47 P rows lifted by the shape,
      its mutant the shape's line removed in a scratch copy of the file
      (the rows red again with the Pinia line, recorded; a row that
      stays red by a NEW reason keeps its annotation, its Reason line
      re-read, and is handed to the file's zone lane by name); each
      converted flake site proven by its TWO mutants (the publication
      removed in a scratch copy: the spec red naming the fact; the
      publication held back in a scratch copy: the spec passes, and the
      same copy with the wait removed fails naming the fact; both reds
      recorded) and green in the after-state readings under load
      (evidence, recorded); the owner's grep falls by the rows lifted
      and never rises; the slice's count per file; the whole slice's
      `Tests` and `Errors` lines (error 4 is H's too, in the same file
      `caseCollab.spec.ts`: the `@/api/client` mock exports `ApiError`
      through `importOriginal`; the mutant, the spread removed,
      returns the error; H is the file's one owner in wave 1); the
      review
      checks the setup file against design 2's refusal; sonnet by
      mutation, per cluster.

      (LANE H DONE 2026-11-30 by a GLM lane in its clone: the helper by
      design 2's contract with its bound's quiet and loaded readings in
      its comment and eight unit tests (both mutants as fixture modes);
      the P shape in three files, 45 rows lifted, 2 kept for D with
      their Reasons re-read; every flake site converted and proven by
      its two mutants; error 4 ended; one conversion outside the named
      lines, defectsWorkflows.spec.ts:767 to :769, the named sites'
      twin, ACCEPTED by the master. The owner's grep 244 to 199, never
      rose; the slice's Errors line down by its one. THE SONNET REVIEW OF
      RECORD, by mutation per cluster: APPROVED, no fix-first item; the
      shape's line removed kills exactly the 45; both re-planted sites
      bite and pass as they should; error 4's mutant kills; the bound of
      2000 ms ACCEPTED as the single bound; the fake-clock install and
      the poll's advance ACCEPTED, masking nothing; the three
      unprovable sites ACCEPTED for this landing, handed to E and C.
      Its one load failure, detectionPolicyForm.spec.ts's "Policy
      rewritten" read at an unconverted instant toast read, the same
      twin, FOLDED BY THE MASTER at the landing with the reviewer's own
      replacement; F is told in the ledger.)
- [x] 10. LANE X, THE NINE ERRORS (the sweep's own; it lands in wave
      1, beside the anatomy's P). ZONE:
      `defectsRoute.spec.ts`, a spec file outside the annotated 44
      (errors 5 and 6: the `@/api/client` mock exports `storedKey`; the
      mutant, the export removed, returns the two); error 4 is H's
      (task 9); B takes the file at the landing. The six errors inside the zone files are
      designed here (design 3) and ended by their zone lanes with
      their rows (task 8: errors 1 to 3 and 9; task 3: errors 7 and
      8). ORACLE: the whole slice's `Errors` line falls by two at
      this landing (error 4 falls at H's) and reads 0 at the closeout; each error's mutant
      red (the error returns) recorded in a scratch copy; the slice's
      `Tests` line unchanged (no test fails, none newly passes); the
      owner's grep unchanged (no annotation in the file); sonnet
      by mutation.

      (DONE 2026-11-29 by a GLM lane in its clone at 60359553: one line,
      `defectsRoute.spec.ts:25`, the mock built with `importOriginal` so
      `storedKey` is the real one, the mocked api kept. The file focused:
      19 passed, no Errors line, exit 0; the whole slice's Errors line 9
      before and 7 after in the clean run (the seven the other lanes'),
      the Tests line unchanged in that run. THE MUTANT, the spread
      removed: the two errors return with the design's stacks
      (`CasesView.vue:699:75` from `:699:20` and from
      `DefectsView.vue:1120:25`). The owner's grep 0 in the file, 244 in
      the tree, before and after. THE SONNET REVIEW OF RECORD, by
      mutation in a clone at 68f59da0 plus the patch: APPROVED, no
      fix-first item; M1 killed (the two errors), M2 killed (the api key
      dropped: 6 failed of 19, the spec's own apiMock still answering),
      M3 HOLDS and should (the `<object>` parameter is harmless, the
      runner's default already the module's type; `<unknown>` fails
      vue-tsc as the proof); the house shape matched at
      `defectsWorkflows.spec.ts:29` and `reportCompareView.spec.ts:26`;
      eslint on the file clean but for two pre-existing harness warnings;
      the cause true to the code. Rulings: the per-file oracle plus one
      clean whole-slice reading ACCEPTED as this lane's evidence; lint
      read on the file directly ACCEPTED, the gate on the whole tree the
      master's. THE COUNT RECONCILED: the quarantine script's 247 are
      the owner's 244 plus three journey skips that predate the change.
      Two harness gaps ledgered: the web gate chains lint after a run
      that exits on any unhandled error; no recipe takes a file filter.)

- [x] 11. LANE U, THE UNASSIGNED (the sweep's own; THE SAME LANE AS
      TASK 1, one lane with two tasks, design 5's one U row; it lands
      in wave 1, beside the anatomy's P, after P whole (its map step,
      the anatomy's task 1.6) and after H: tasks 1 and 9).
      ZONE: `docsLinks.spec.ts` (1, A 1:
      the eleven guides pages without a registry entry gain theirs in
      `web/src/docs-links.ts` (a product file no anatomy zone owns: it
      sits in the `OUT` bucket of `zones.md`, the design system's
      archived map that the anatomy's P updates, so the bucket is read
      first and the entry is recorded as the named exception in the
      anatomy's `zones.md`, by a spec update to the map, never a
      silent edit; the map is P's while P is open, so this lane makes
      that edit on P's landed map, lane U landing after P, task 1,
      recorded), each with the page's
      route and title, or, if the registry's contract was retired by a
      ruling, the test is deleted with the ruling cited),
      `echartsCore.spec.ts` after H (task 9: the remainder, none
      expected; U lands after H as well as after P, or a remainder
      found after U's landing is a product red under a ledger entry), and Q16, the journey
      `web/tests/journey/audit-cells.e2e.ts:238` (the report status
      pills at 390, the owner the frontend audit's follow-up, not this
      owner's count: its assertion becomes the real law, at 390 the
      row does not overflow and the chosen rung is the FIRST that
      fits; the quarantine lifted in the same edit; the test's title
      rewritten to the law, with no rung named and no em dash ("the
      report status pills at 390: every pill keeps a real rendered
      figure on the first rung that fits"); `statusCountsRung.spec.ts`
      stays; the mutant a forced rung 0, the cell red; if the owner
      wants the rung-2 rendering pinned, the fixture is re-tuned with
      margin and the lane asks). ORACLE: the 1 annotated row fixed
      with a mutant red at its line (the registry entry removed in a
      scratch copy: the test red), or deleted with the ruling cited;
      the annotation lifted; the owner's grep for the file reads 0;
      the journey cell green with its quarantine gone and red under
      the forced rung 0 (recorded); the slice's count per file; sonnet
      by mutation.

      (LANE U DONE 2026-11-30 at c467dc51, the same lane: docsLinks.spec.ts's row fixed by FOUR registry entries (metrics, quality gates, spaces, web navigation), not eleven: the registry held eleven of fifteen guides pages, the task's count the spec's unmeasured one; keyed by subject under a one-sentence extension of the registry's law; the named exception on P's landed zones.md (the file stays OUT). RULED by the master on the review's reading: NOT a product red, the task's own letter routing it. echartsCore.spec.ts: no remainder (H lifted its row; three tests green). Q16 (audit-cells.e2e.ts): the law as written (the row does not overflow, expect.poll at most 1; the rung among the host's allowed 0, 1, 2; the FIRST that fits, the rung below overflowing by more than 1; every pill exactly one rendered figure reading the API counter), its quarantine lifted in the same edit, the title rewritten to the law with no rung named and no em dash; the forced-rung-0 mutant red at :249 by 201 pixels, restored and green; the shots at 390 both themes before, after and under the mutant under the lane's scratch. The fallback review: six passed with the 44px cell still expected-fail, the rung probe reading landed rung 1 with overflow {0: 201, 1: 0, 2: 0}. THE FIRST WAVE OF THE SWEEP IS COMPLETE: X, H and U landed; the owner's count 244 to 185.)
- [ ] 12. THE CLOSEOUT (the master's record, no lane; after every task
      above is ticked). (a) THE OWNER'S GREP: `grep -rn "Owner:
      fix-web-red-set" web/tests | wc -l` reads 0 on the committed
      tree (the count under this change's own owner: zero, the
      quarantine's bound 4, nothing under it ledgered away), and read
      at every landing before it only fell (the landings' record),
      every re-quarantined row named in the record with its owner (an
      open lane, or a ledger entry; never a lane that has landed);
      (b) THE CHECKER: `bash scripts/check-quarantine.sh`
      reads `OK` and counts only the other owners' quarantines: the
      three journeys' cells less the two lifted beside this change
      (`attachments.e2e.ts:33` by the anatomy's P,
      `audit-cells.e2e.ts:238` by task 11), so 1 at the earliest and 3
      at the latest, plus any product red re-quarantined under its own
      owner (each named in the record with its row and its owner);
      (c) THE WHOLE SLICE, in one run of a pristine copy of the
      committed tree (a `git archive` clone under `$TMPDIR`, the web
      dependencies installed offline, `just _web-vitest`, its log
      `$TMPDIR/fwr-vitest-closeout.log` with its load line): `Test
      Files` all passed, `Tests 0 failed`, `Errors 0 errors`, exit 0;
      `just test` green with the empty manifest on the committed tree
      (the Tier 1 run, its log `$TMPDIR/fwr-test-tier1.log`); (d) THE
      OWED CLAUSE discharged: the ledger line records that the
      archived test strategy's tasks 2.3, 3.6 and 8.1 read their
      clause ("`just test` is green with the empty manifest")
      discharged at the landing sha of (c), with the three ends'
      counts (fixed, deleted, re-quarantined by owner), the nine
      errors' ends, and the product reds by owner; the same ledger
      line CORRECTS THE RECORD'S NUMBERS: `openspec/FOLLOWUPS.md:1031`'s
      "45 files" is the HEAD run's failed-file count (the sidecar's
      45 files, `qwr-vitest-head.log:7326`), the owner's set being
      244 tests in 44 files; and the quarantine's task 5 precedent
      ("244 tests, 45 files, the reading at `197c6946`") mixes the two
      readings, so the line says the L7 paragraph's precedent is 244
      tests in 44 files, the owner's grep, and the master carries the
      correction when the page's turn comes; (e) THE RECORD's
      reconciliation: the sum of the lanes' lifts equals 244 less the
      rows re-quarantined; the product-red count (design 9's watch:
      every row whose end found the product wrong, FIXED as a product
      fault in a zone and RE-QUARANTINED together) stated with its
      share, and 40 and 73 never crossed, or the warning and the
      block on record; (f) the anatomy's task 2 carries the wait on
      tasks 1, 9, 10 and 11 with the four files named, and its
      closeout clause (the amendment made at task 0's folding,
      checked here). ORACLE: the grep line; the checker's
      line; the two logs' `Tests`, `Errors` and exit lines; the ledger
      line; the counts' sum.

- [ ] 13. THE ARCHIVE (the master's, after task 12, and AFTER
      `quarantine-web-red-set`'s own archive: this change's MODIFIED
      block modifies a requirement that is the quarantine's, not yet
      in the main spec, so the quarantine archives first and the block
      lands on its text; if the quarantine's text is amended before
      its archive, the block is re-quoted at task 0): the change
      archives behind the closeout's record; at the archive the main
      spec's `test-harness` Purpose line gains the vitest stable-fact
      wait (its five requirements are Go's today; the ADDED requirement
      is the first vitest one); the opus spec review (task 0) and the
      sonnet and opus code-review confirmations owed at each landing
      are on the record, or the archive notes name each one still owed
      with its brief; the strategy page's L7 paragraph (the
      quarantine's task 5, verbatim its design 7) names the
      precedent's close in one sentence the master appends through the
      page's one owner at that time, its precedent 244 tests in 44
      files (task 12d's correction). ORACLE: `openspec validate` on
      the archived tree; the archive notes; the page's sentence; the
      Purpose line.
