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
- [x] 2. ZONES A1 AND A1b (design 5; they land with the anatomy's wave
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

      (LANDED 2026-12-01 with the anatomy's wave 2 at `6aaed1e2`, A1 and
      A1b as a train: A1's 5 rows FIXED as stale specs with their mutants
      red at their lines (row 122 the status-hue ledger's entry for the
      report tab strip's Defects lane chip; rows 123, 124 and 126 the
      menu read in the document through the shell's outlets, its exit
      fade on the fake clock; row 125 the toolbar read inside
      `TorPageHeader`); A1b carried none; no product red, no
      re-quarantine; the owner's grep for the two files reads 0 on the
      committed tree. The lane's record:
      `_work/briefs/impl-anatomy-a1.REPORT-full.md`, section 5. The
      review of record: the sonnet code re-reviews of both rounds
      APPROVED, the opus UI re-reviews APPROVED.)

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

- [x] 4. ZONE A2, Cases (design 5; the anatomy's wave 3). The spec
      file: `caseShellParity.spec.ts` (3, A 3: the divider's value and
      the bounds, read on the separator once A2 has migrated Cases).
      A2 takes `caseCollab.spec.ts` after task 9. The product
      files are the anatomy's A2's. ORACLE: each of the 3 rows fixed
      with a mutant red at its line, deleted with the ruling cited, or
      re-quarantined as a product red under its owner; the
      annotations lifted; each product edit A2's landing record names
      with its mutant; the owner's grep for the file reads 0; the
      slice's count per file; the review under the anatomy's tier.

      (LANDED 2026-12-03 with the anatomy's wave 3 at `e4c292a5`: A2's 3
      rows FIXED as stale specs, the split divider's pick read through
      the device pref the product writes (`split.case`, the prefs
      store's bucket, `useSplitWidth.ts`), their three mutants red at
      their lines; no re-quarantine; the owner's grep for the file reads
      0 on the committed tree. The lane's record:
      `_work/briefs/impl-anatomy-a2.report.md`, "The red rows". The
      review of record: the sonnet code review
      (`_work/briefs/code-review-anatomy-a2.round1.md`) APPROVED beside
      the opus UI round 3.)

- [x] 5. ZONE C, the dashboards section (design 5; the anatomy's wave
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

      (LANDED 2026-12-03 with the anatomy's wave 3 at `324635b5`: C's 33
      rows FIXED as stale specs, every fix the spec's own mount or read
      (the mount's auth settled before the prefs engine, the layer
      stack's router binding raised the way `main.ts` binds it, the
      dialog read through the document, the device pref through the
      mount's own Pinia), two brought to a ruling rather than deleted
      (row 85 the header before the bar, row 71 the chart-status
      ruling), each with its mutant red at its line; no product red, no
      re-quarantine; the owner's grep for the nine files reads 0 on the
      committed tree. The lane's record:
      `_work/briefs/impl-anatomy-c.report.md`, section 4. The review of
      record: the sonnet re-read
      (`_work/briefs/code-review-anatomy-c.round2.md`) APPROVED beside
      the opus UI re-review.)

- [x] 6. ZONE D, the compare modes (design 5; the anatomy's wave 4).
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

      (LANDED 2026-12-03 at `7e4b5b19`, THE NOTE ALONE (8 lines of the
      anatomy's tasks.md): D's delta IS in `e44d7b5b`, twenty seconds
      earlier, under the title of another change's spec draft ("Spec
      draft fix-plugin-logger-carry (Q-M2)"): the compare views,
      `compareAnatomy.spec.ts`, the two kept rows of
      `attachmentCompareViews.spec.ts` (24 and 27: FIXED as stale
      specs, the retired key `tor.compare-mode.image` read through the
      preferences store) and row 94's end (task 3's note). Two changes'
      work in one commit under the other's title, a pathspec mix at the
      landing, named here for the record (history is never rewritten).
      The owner's grep for the two files reads 0 on the committed tree.
      The lane's record: `_work/briefs/impl-anatomy-d.report.md`. The
      review of record: the sonnet review APPROVED, the opus UI rounds
      APPROVED.)

- [x] 7. ZONE F, the Settings family (design 5; the anatomy's wave 4).
      No annotated spec file is F's by its product files (named so the
      count is whole); F takes `detectionPolicyForm.spec.ts` after H
      (task 9) and routes its requests in `groupingSettings.spec.ts`
      and `virtualProjectsSpaceBinding.spec.ts` to E and C. ORACLE:
      the owner's grep names no file of F's; each product edit F's
      landing record names with its mutant (the requests routed to it);
      the slice's count.

      (LANDED 2026-12-03 at `d5599548`: no annotated spec file is F's
      and the owner's grep names none; the checker read 133 at the
      lane's gate, none added and none lifted (166 before A2, 136 before
      C). F's one request into E's file, `groupingSettings.spec.ts:410`
      (the Save tabs PUT), was routed to E in the letter and E dropped
      out: it is owed with task 8's rows. The review of record: the
      sonnet review FIX-FIRST on two autosave defects, then APPROVED;
      the opus UI rounds FIX-FIRST four, then APPROVED.)

- [x] 8. ZONE E, the report (design 5; the anatomy's wave 4, thin and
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

      (SWEEP REPORT LANE DONE 2026-12-05 by a sonnet lane in its clone,
      eleven commits on f0e867b0, the owner's grep for the sixteen
      files 129 to 0: 128 rows FIXED AS STALE SPECS, 1 RE-QUARANTINED
      AS A PRODUCT RED, none deleted. THE CAUSES: the client mock
      without `buildUrl` that swrApi's cache key calls (the tree and
      detail reads failed silently: most of the S1 and A rows); the
      TorPopover menus, the Sort-by menu and the tag popup teleported
      to the layer root (read from the document); the defect row's
      selected state as `aria-selected` on the TorListRow and its open
      verb an empty stretched button; the `#summary` rung as URL
      state; the split width as the device pref `split.report`; the
      head's separator in TorMetaLine; the flat list mounting only in
      the Flat grouping; the registry's own empty copy; the chart stub
      without `useChartTheme`; the signed-in prefs world the grouping
      memory needs; the new-items pill holding the tree under the
      reader. THE ONE PRODUCT EDIT: `TestRunReportView.vue`, the tags
      trigger drops its second `@click` (the merged listener naive-ui
      called as a function: the menu was dead on click in the product
      too) and the census feed watches `tagMenuOpen`; mutant: the
      click restored, errors 1 to 3 and three rows red. ERRORS: 1 to 3
      ended by that edit; 9 by the space-scoped URL AND the mock's
      `buildUrl` (the boot failed, the error state's back link then
      resolved without a spaceId on the legacy path: the two together
      bring it back); `reportBackNavigation`'s one (the row's open
      button) and `milestoneCombobox`'s one (wrappers never unmounted,
      a popover exit timer firing after teardown) taken. THE
      RE-QUARANTINE: `reportDetailSheet.spec.ts`, "a selection TAKES
      the sheet over", Owner `report-sheet-summary-race` (a ledger
      entry the master opens: a leaf picked under the open `#summary`
      sheet pushes `#ra`, then `watch(selected)`,
      TestRunReportView.vue, replaces the hash from the stale parsed
      hash and the selection is lost). THE PRODUCT-RED COUNT of this
      lane: 2 (one fixed in the zone, one re-quarantined). The slice's
      last reading and the gates are in
      `_work/briefs/impl-web-red-set-e.report.md`; the code review
      (sonnet) and the opus confirmation are owed.)

      (FIX ROUND 1, 2026-12-05, by a continuation lane in the same
      clone on 36946d43 (the sonnet lane's, taken on its provider's
      limit). THE REVIEW OF RECORD: the GLM fallback's FALLBACK
      VERDICT APPROVED-WITH-FOLDS, sonnet to re-confirm
      (`_work/briefs/code-review-web-red-set-e.round1.md`). THE THREE
      FOLDS, verbatim (A8), one commit each: F1 the #summary row's
      title (reportDetailSheet.spec.ts:492: the close REPLACES the
      rung away, the hash bare again; the old title's "no history
      litter" was a law the body did not pin); F2
      reportV3List.spec.ts:292's comment (both defects ride as rows;
      the landing's first-row pick is reportDefectsPicker.spec.ts:231's
      pin); F3 the re-quarantine's citation (reportDetailSheet.spec.ts
      :521 at head: `watch(selected)`, TestRunReportView.vue, the
      sheet-posture block; the old range was 28 lines off). OWED 1,
      THE REPLACE-ON-CLOSE PIN (S6 7.8): row 196, after the bare hash
      (reportDetailSheet.spec.ts:510-515), `router.back()` lands on
      the bare report and the sheet stays closed; green at head (18
      passed | 1 expected fail), RED under the mutant x14, the close
      PUSHES (`onSheetClose`'s `'replace'` made `'push'`,
      TestRunReportView.vue:756): `expected '#summary' not to be
      '#summary'` at :514. OWED 3, THE LAST ALLOWED RED: "the registry
      row diets and end-truncates at the tier" (mobileReportCompact)
      read `min-height: 44px` in RegistryRow.vue's compact block,
      where Lane B (4e4773fa) had removed it into TorListRow.vue's
      `.tor-list-row-tall` under the 640 px tier; the base's own red,
      identical on f0e867b0. THE OWNER'S RULING, recorded in the row's
      comment (mobileReportCompact.spec.ts:416-418): the registry
      row's tall form is TorListRow's ("never a min-height in the host
      file", L30's CSS arm). The row reads the floor in
      `styleOf(TORROW)`'s compact block (:420) and forbids
      `min-height` in the host's (:421); green 34/34, RED under the
      mutant, the floor put back in the host's compact block (`not to
      contain 'min-height'` at :421). THE GATES on 0cbd6d93
      (`GOFLAGS=-p=4 GOMAXPROCS=4`): the three touched spec files
      with two workers, `3 passed (3)`, `65 passed | 1 expected fail
      (66)`; THE FULL `just check web` ONCE, the box quiet (load
      1.46 on 20 cores, no compile running; 296 s): token-lint OK,
      the vocabulary gate OK (3018 files), the quarantine gate OK (2
      annotations), vue-tsc OK, vitest `Test Files 288 passed (288)`,
      `Tests 4177 passed | 1 expected fail | 1 skipped (4179)`, NO
      `Errors` line, the web lint leg 0 errors (513 warnings, the
      pre-existing count), the recipe's exit 0; `just lint` once,
      `0 issues.`; the owner's grep 0. THE ORACLE OF THIS TASK NOW
      MET WHOLE: every test file green, the one expected fail the
      re-quarantined product race (Owner `report-sheet-summary-race`),
      errors 0. OWED STILL: the sonnet re-confirmation; the opus
      confirmation before the closeout; the ledger entry
      `report-sheet-summary-race` (with the review's note: the push +
      replace pair leaves two identical bare-report entries, so one
      hardware Back after a dismissal is a dead step; outside this
      zone since S6). Logs `$HOME/.tmp-ci/wrs-e-logs/fix1/`.)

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
      (NOT LANDED, read at the closeout on 2026-12-05: the anatomy's
      lane E DROPPED OUT on its pixel gate (2026-12-04: the run id fits
      no head line, 58 px free against 88 needed), and by design 6.3 the
      sweep opens ITS OWN REPORT LANE for these 16 files with this
      task's zone and oracle: THAT LANE WAS NEVER OPENED (no clone under
      `$HOME/.tmp-ci`, no ledger line). The report head's change
      (`fix-report-anatomy`, landed `d6b52ac9`, archived) took the head,
      not these rows: its record names neither a lift nor an error of
      this set. ON THE COMMITTED TREE the owner's grep reads 129 for
      the 16 files, every count design 5's own, and errors 1 to 3
      (`testRunReport.spec.ts`) and 9 (`scrollLaw.spec.ts`) stand in the
      final battery's web leg. The 129 rows, the four errors, F's
      request of task 7's note and the opus confirmation of the parity
      surface are OWED to this task's lane. Task 12's note carries the
      reading.)

- [x] 12. THE CLOSEOUT (the master's record, no lane; after every task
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

      (THE CLOSEOUT READ ON 2026-12-05, A DRAFT from a clone at
      `3e237945` for the master's signature: NOT MET on its own oracle,
      so the box stays open by this change's law ("it cannot archive
      while one of the 244 remains"; the quarantine's bound 4). Each
      oracle as it reads.)

      ((a) THE OWNER'S GREP on the committed tree reads 129, not 0:
      `grep -rn "Owner: fix-web-red-set" web/tests | wc -l` = 129, in 16
      files. EVERY ROW IS TASK 8's (zone E, the report), each count
      design 5's own, none re-pointed to another owner and none lifted:
      `git log -G"Owner: fix-web-red-set" -- web/tests` names
      `324635b5` (lane C) as the last commit that removed an Owner line,
      and nothing after it. By file: `reportDetailSheet.spec.ts` 19,
      `testRunReport.spec.ts` 14, `groupingSettings.spec.ts` 12,
      `reportV3List.spec.ts` 10, `refreshStates.spec.ts` 10,
      `reportDefectsPicker.spec.ts` 9, `attachmentHtmlRender.spec.ts` 9,
      `reportFilterGroups.spec.ts` 8, `liveTreeMerge.spec.ts` 8,
      `reportDefectsUx.spec.ts` 7, `reportBackgroundLoading.spec.ts` 6,
      `reportRunSuggestions.spec.ts` 5, `reportDefectsTabLink.spec.ts`
      5, `runViewAndMarkers.spec.ts` 3, `scrollLaw.spec.ts` 2,
      `phantomSelection.spec.ts` 2. THEIR OWNER: this change's own
      REPORT LANE, the one design 6.3 opens when E drops out ("the sweep
      opens its own report lane for them (129 tests) with task 8's zone
      and oracle"); it was never opened, and neither the anatomy
      (archived `cafb46d1`) nor the report head (`fix-report-anatomy`,
      landed `d6b52ac9`, archived `0a8926eb`) names one of them. The
      other 115 rows read 0, file by file: U 14, H 45, B 13, A1 5, A2 3,
      C 33, D 2. THE COUNT'S PATH, by the commits that removed Owner
      lines: `bb82dc29` +244; `743ecae5` (H) -45 to 199; `c467dc51` (U)
      -14 to 185; `4e4773fa` (B) -13 to 172; `6aaed1e2` (A1 and A1b)
      -5 to 167; `e4c292a5` (A2) -3 to 164; `324635b5` (C) -33 to
      131; `e44d7b5b` (D's two) -2 to 129. It only fell.)

      ((b) THE CHECKER: `bash scripts/check-quarantine.sh` reads
      `quarantine: OK, 130 expected-failure annotation(s), each with its
      reason and owner; 288 spec files walked`, exit 0. The 130 are the
      129 of (a) and ONE of the three journeys' cells:
      `web/tests/journey/audit-cells.e2e.ts:506`, "the coarse-pointer
      floor at 390: zero interactive boxes under 44px on the defects
      surface (S-C5)", `Owner: the 44px change`. The two the task names
      are lifted: `attachments.e2e.ts:33` by the anatomy's P
      (`b69ca8ab`) and `audit-cells.e2e.ts:238` by task 11
      (`c467dc51`). The other owners' quarantines read 1, inside the
      task's 1 to 3; NO product red is re-quarantined under its own
      owner on the tree. The one that was, `defectsFloorsFx.spec.ts` row
      94 (re-pointed to lane D at B's `4e4773fa`), was ended at D's
      `e44d7b5b`: its one assertion line, BaseTrigger's `.bt-label`,
      dropped with the ruling cited (a control label and not a section
      head; its weight 500 is the S-C3 #4 ruling, `32bc56bc`). The
      oracle's letter ("counts only the other owners' quarantines") is
      NOT met: 129 of the 130 are this owner's.)

      ((c) THE WHOLE SLICE, NOT RUN here (the master's ruling: the final
      battery's quiet web leg is the reading):
      `~/.tmp-ci/final-battery-logs/d-web.log`, leg (d), at `45e52387`
      (its first line the load line, `8.88 9.29 8.55` at 15:43; no
      file under `web/` differs between `45e52387` and `3e237945`).
      ITS LINES: `Test Files  2 failed | 286 passed (288)`; `Tests  2
      failed | 4046 passed | 129 expected fail | 2 skipped (4179)`;
      `Errors  11 errors`; vitest's `ELIFECYCLE  Test failed` (exit 1)
      after `EXIT check 0`; `Duration  274.02s`. THE ORACLE'S FOUR
      LINES, each read: `Test Files` all passed, NOT MET (286 of 288);
      `Tests 0 failed`, NOT MET (2 failed, and the line carries this
      change's own 129 expected fail, the rows of (a)); `Errors 0
      errors`, NOT MET (11); exit 0, NOT MET. THE TWO RED TESTS are the
      base tree's known reds, the ledger's "two allowed reds" since
      C's landing (2026-12-03): `mobileReportCompact.spec.ts` "ask 9:
      the defect view gets the same treatment > the registry row diets
      and end-truncates at the tier" (`:415`, `to contain 'min-height:
      44px'`; its spec's change is `fix-mobile-report`) and
      `reportBackNavigation.spec.ts` "the DEFECT-TEST drill-down opens
      as its own history entry (Back returns inside the report)"
      (`:355`, `waitFor timeout: the defect row to render`; the report's
      back law of 2026-11-09). Neither file is among the 44 and neither
      ever carried an Owner line: never this owner's rows. THE LEDGER
      NAMES NO OWNER CHANGE for either and opens no follow-up for them:
      the anatomy's closeout note and the report head's task 6.2 record
      them as allowed exceptions only. So the `Test Files` line is met
      by every file but those two, and those two are owed to a
      follow-up NOT YET OPENED. THE 11 ERRORS, by family:
      `testRunReport.spec.ts` 3, `TypeError: originalHandler is not a
      function` at naive-ui's `Popover.js:49`, the design's ERRORS 1
      TO 3 (rows 235, 241, 242, the merged listener: E's by design 3,
      STANDING); `scrollLaw.spec.ts` 1, `Missing required param
      "spaceId"` in `useLink`, the design's ERROR 9 (row 230: E's,
      STANDING); `reportBackNavigation.spec.ts` 6 (one `Cannot read
      properties of undefined (reading 'id')` at `OverviewTab.vue:158`,
      an immediate watch reading `props.defect.id` before the first
      flush; five `null (reading 'emitsOptions')` after unmount) and
      `milestoneCombobox.spec.ts` 1 (`ReferenceError: document is not
      defined` at `ui/layers.ts:356`, a TorPopover close timer firing
      after jsdom's teardown): seven outside the nine and outside the
      44, the families the ledger read as load flakes on 2026-11-29
      ("Load flakes outside lane X's file") and the report head's lane
      corrected to "a pre-existing timing trait at the default worker
      count" (2026-12-04); the anatomy's closeout ROUTED them without
      naming an owner. OF THE NINE, five are ended and absent from this
      log: error 4 (H, `743ecae5`), errors 5 and 6 (X, `c44d5092`),
      errors 7 and 8 (B, `4e4773fa`); the seventh the ledger named on
      2026-11-30 (`listsScrollTables.spec.ts`, `Missing required param
      "testrunId"`) is absent too, ended by A1's mounts (`6aaed1e2`);
      FOUR STAND, all task 8's. ONE CORRECTION to the reading's own
      report (`_work/briefs/final-battery-2026-12-05.report.md`, leg
      (d)): it reads the leg "vitest 2 failed / 4046 passed / 129
      expected-fail: exactly the allowed reds" and names neither the
      `Errors` line nor the exit. `just test` green with the empty
      manifest (the Tier 1 run, `$TMPDIR/fwr-test-tier1.log`): NOT RUN,
      its log absent under `$TMPDIR` and `$HOME/.tmp-ci`; the battery's
      quiet sweep (61 packages `ok`) is Tier 2's leg, not this oracle's.
      The web gate's chain is the ledger's item "The web gate chains
      lint after a test run that exits on any unhandled error", OWED TO
      THIS CLOSEOUT and STILL OWED: `just _web-test` reads `check && test
      && lint` unchanged, and the leg's lint was read apart by the
      readings lane (`check` 0, `lint` 0).)

      ((d) THE OWED CLAUSE: ABSENT. No line of `openspec/FOLLOWUPS.md`
      discharges it (no match for "discharged", "empty manifest", "2.3,
      3.6" or "3.6 and 8.1"): the archived test strategy's tasks 2.3,
      3.6 and 8.1
      (`openspec/changes/archive/2026-11-29-add-test-strategy/tasks.md`)
      still read their OWED notes ("`just test` is green with the empty
      manifest" waits on the web red set's ruling, open question 13).
      The clause STAYS OWED, and must: it is discharged only on the
      closeout's exit 0, and (c) reads exit 1 on eleven errors. THE
      NUMBERS the same line was to correct are ALREADY corrected, by
      the quarantine's own fold `2af2ecaa` (2026-11-30): the ledger's
      entry reads "244 tests in 44 files", the quarantine's task 5
      precedent "244 tests, 44 files, the reading at `197c6946`", and
      the strategy page's L7 paragraph
      (`docs-site/docs/developers/test-strategy.md`) the same; nothing
      is left for the line to correct, and the precedent's close in one
      sentence stays task 13's.)

      ((e) THE RECORD'S RECONCILIATION: 244 = 115 ended + 129 standing.
      The 115 by lane and landing commit: H `743ecae5` 45, U `c467dc51`
      14, B `4e4773fa` 13, A1 and A1b `6aaed1e2` 5, A2 `e4c292a5` 3, C
      `324635b5` 33, D `e44d7b5b` 2 (X `c44d5092` carried none: its two
      errors). THE THREE ENDS as the lanes' records carry them (the
      reports under `_work/briefs/impl-anatomy-*.md`, the specs' LIFTED
      comments): FIXED, a stale spec, 114 (H 45 by the Pinia shape; U
      14; B 12; A1 5; A2 3; C 33, two brought to a ruling rather than
      deleted, rows 85 and 71; D 2); DELETED with the ruling cited, 1 at
      the assertion's grain (row 94, (b)); FIXED, a product fault in a
      zone, 0 recorded by any lane; RE-QUARANTINED under another owner
      on the tree, 0. THE PRODUCT-RED COUNT (design 9's watch, both
      product-wrong ends): 1 of 244 (0.4 percent), row 94; 40 never
      crossed, 73 never crossed. The 129 are unjudged: the count is
      taken again when their lane reports.)

      (THE PER-ZONE LANDING RECORD (the brief's (e)): each sha, its
      lane and its review of record, read from the ledger and the
      lanes' notes. Tasks 1 and 11, lane U: `c467dc51` (2026-11-30);
      the fallback code review (GLM) APPROVED, the sonnet confirmation
      of record APPROVED (2026-11-30, 13:10). Task 9, lane H:
      `743ecae5` (2026-11-30); the sonnet review of record, by
      mutation per cluster, APPROVED. Task 10, lane X: `c44d5092`
      (2026-11-30); the sonnet review of record, by mutation,
      APPROVED. Task 3, lane B: `4e4773fa` (2026-12-01); the fallback
      code review, its sonnet confirmation APPROVED, the opus UI
      re-review APPROVED. Task 2, A1 and A1b: `6aaed1e2` (2026-12-01);
      the sonnet code re-reviews of both rounds APPROVED, the opus UI
      re-reviews APPROVED. Task 4, A2: `e4c292a5` (2026-12-03); the
      sonnet code review APPROVED, the opus UI round 3 APPROVED.
      Task 5, C: `324635b5` (2026-12-03); the sonnet re-read APPROVED,
      the opus UI re-review APPROVED. Task 6, D: `7e4b5b19`
      (2026-12-03), THE NOTE ALONE, its delta and its three lifts in
      `e44d7b5b` (task 6's note); the sonnet review of record
      APPROVED, the opus UI rounds APPROVED. Task 7, F: `d5599548`
      (2026-12-03); the sonnet review FIX-FIRST on two, then APPROVED;
      the opus UI rounds FIX-FIRST four, then APPROVED. Task 8, E: NO
      LANDING OF ITS OWN (its note above).)

      (THE CONFIRMATIONS OWED AT EACH LANDING (the brief's (f)). ON THE
      RECORD: a sonnet code review by mutation at every landing of this
      change's own lanes (U, H, X, B) and of the anatomy's lanes that
      carried rows (A1 and A1b, A2, C, D, F); an opus UI review at
      every landing that changed a view (B, A1 and A1b, A2, C, D, F;
      none owed to U, H or X, which changed no view). OWED, by name:
      (1) TASK 8's "opus confirmation owed before the closeout whatever
      the fallback approved (the parity surface)": no review exists,
      its rows unlifted; its brief is the report lane's, to be written
      when the lane opens. (2) DESIGN 7's letter, "on the fallback ...
      the sonnet and opus confirmations owed on the record and named
      at each landing": the OPUS CODE confirmations of U's fallback
      review (tasks 1 and 11; the brief of its fallback round) and of
      B's (task 3; `_work/briefs/code-review-anatomy-b.round1.md`) are
      not on the record by name; the ledger read the debt as "the opus
      or sonnet confirmation" and closed U's on the sonnet
      confirmation alone, B's on sonnet's plus the opus UI review. The
      master rules whether the letter still owes them.)

      ((f) THE ANATOMY'S TASK 2 carries the wait, read at
      `openspec/changes/archive/2026-12-05-add-ui-page-anatomy/tasks.md`:
      "`fix-web-red-set`'s lanes H, X and U (its tasks 1, 9, 10 and 11:
      `defectsWorkflows.spec.ts`, `defectsPattern.spec.ts`,
      `defectsRoute.spec.ts`, `caseCollab.spec.ts`)", the four files
      named, with its closeout clause ("The closeout (task 6) reads the
      count under this change's own owner too, zero or ledgered"): the
      amendment of task 0's folding is in place, and its closeout read
      the count at every landing, only falling. ONE GAP in its record,
      named: its task 6 oracle promised "the record of what each lane's
      red-spec work reached, in the archive notes", and its archived
      files carry no such record; the per-row record lives in the
      lanes' reports under `_work/briefs/` (untracked) and in the
      specs' LIFTED comments.)

      (WHAT THE CLOSEOUT OWES, in order, for the master: task 8's
      lane, the sweep's own report lane over the 16 files and their 129
      rows (design 6.3: a product fault in the report's files becomes a
      product red under an entry the ledger opens), ending errors 1 to
      3 and 9 with their mutants; the seven errors outside the nine
      given their owners by a ledger entry (the report's spec, the
      defects' `OverviewTab`, P's `ui/layers.ts`), no lane being open
      for them; the two allowed reds' follow-up opened by name; the
      web gate's lint read apart from the test's exit; the two opus
      confirmations named above; THEN this task's four oracles read
      again on one run of a pristine copy, the Tier 1 run, the ledger
      line of (d), and the tick. THE BOX STAYS OPEN.)

- [x] 13. THE ARCHIVE (the master's, after task 12, and AFTER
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

## THE CLOSEOUT OF RECORD (the master's note, 2026-12-05; the slice reading on the final landed tree)

- Task 12: (a) THE OWNER'S GREP on the committed tree reads 0 (from
  244 at the quarantine; 115 ended by the zones' waves, 129 by the
  report lane's task 8 and its fix round; 1 re-quarantined as a product
  red under its owner `report-sheet-summary-race`, its marker saying
  so); (b) THE CHECKER: `quarantine: OK, 2 expected-failure
  annotation(s), each with its reason and owner` (the re-quarantined
  race and one other owner's); (c) THE WHOLE SLICE on the final landed
  tree (`_work/briefs/final-web-check-2026-12-05.report.md` on
  74c52201, load 1.9 at the start, the recipe's worker cap): `Test
  Files 290 passed (290)`, `Tests 4191 passed | 1 expected fail | 1
  skipped`, NO Errors line, EXIT=0 with the web lint leg; the Tier 1 Go
  run is the committed-tree legs' (the sweep 61 ok, the heavy rows
  under their ceilings, 2026-12-05's readings); (d) THE OWED CLAUSE
  discharged (exit 0): the numbers it was to correct were already
  corrected at 2af2ecaa. D's delta of record rode e44d7b5b; the web
  gate's last allowed red (mobileReportCompact) was a stale source pin,
  fixed in task 8's fix round with its mutant; the lane that dropped
  out (E) was replaced by the report lane and the continuation.
- Task 13: the quarantine's archive (2026-12-01) and the anatomy's
  (2026-12-05) precede this one; the main spec's `test-harness` Purpose
  line gains the vitest stable-fact wait through this archive; the
  reviews of record are the closeout draft (GLM), the zone E review
  (GLM FALLBACK VERDICT; sonnet's confirmation owed at 21:20) and the
  earlier waves' (the ledger). Archived.
