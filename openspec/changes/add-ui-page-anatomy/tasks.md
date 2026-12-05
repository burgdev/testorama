# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit": the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (sonnet, or opus by complexity); UX work
additionally gets the opus UI review; fix-first verdicts get a fix
round; implementers never commit: the master lands by strict pathspec,
then the committed tree is re-checked. Skipping a review step is a
violation, not an optimization. Commands go through `just`. Every task
names its ZONE (design 6) and its ORACLE. The red set: the lanes
start after `quarantine-web-red-set` has landed, and each UI lane
carries its zone's red specs (by cluster, cause-first, a mutant per
fix, the quarantine lifted per test as it is fixed), so no spec file
has two owners. No two open lanes share a file. Each lane works in
its own clone and shoots its sweep there, against its own demo
instance on an unused `DEMO_PORT` (never a demo recipe from the
worktree, never the live demo on 8670 for a write); its run directory
and sheets stay under the clone's `.review/` (gitignored, the evidence
law) and the lane's report names their absolute paths. The gates every
lane runs and records: `bash scripts/token-lint.sh`, `bash
scripts/check-vocabulary.sh`, `just _web-test` (which carries the
quarantine gate, `vue-tsc -b`, vitest and eslint), the zone's vitest
slice and journeys, `web/tests/designSystemLaw.spec.ts` with its
fixtures (red first where a law is the subject: a planted violation in
a SCRATCH COPY must fail the gate, recorded, before the law or the
migration is accepted), `just check-design-zones`, and the visual
suite `just visual` on an unused `JOURNEY_PORT` (the diff images under
`_work/visual-artifacts/` ride with the report; then `just visual
update`; the refreshed baselines land by pathspec with that evidence,
never a refresh without its diffs). The implementation model is the
ux-designer model (glm-5.4 with vision) with the before sheets open
beside the after (design 8); the code review is by mutation (sonnet;
opus for P and for C's third step); the UI review reads the before and
after sheets, by opus BEFORE the lane lands (the fallback with vision
may pre-read, and no lane lands with its opus UI review owed); the
closeout is the opus cross-surface pass (task 5).

- [x] 0. THE SPEC REVIEW (no zone; this change's four files): the
      fallback's verdict first (the design consultant's model with
      vision, fresh context), then the opus spec review when the
      weekly quota returns (it ran out at about 10:30 on 2026-11-29
      and resets at 23:00 Europe/Zurich): the six rulings against
      their records, the anatomy against the sheets, the laws'
      numbers (L26 to L36, design 0) against `laws.ts`, the zone map
      against the tree (`just check-design-zones` on P's map once
      written), the delta requirements against the main specs' letters
      (one requirement, one thing), the copy laws over every line.
      Its verdict is folded into design.md; a fix-first verdict gets
      a fix round before task 1 opens. Review tier of the code
      reviews: sonnet by mutation, opus for P and C3. ORACLE: the
      review record; `npx --no-install openspec validate
      add-ui-page-anatomy --strict` ends `Change 'add-ui-page-anatomy'
      is valid`; `bash scripts/check-vocabulary.sh` and a direct grep
      of the em dash over `openspec/changes/add-ui-page-anatomy/` find
      nothing.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota ran out
      at about 10:30, so GLM reviewers with eyes took the brief; FIVE
      passes, four fix rounds: ten items, eight, four, two, then APPROVED
      by counts the reviewer made itself (39 uppercase rules in reach,
      none unlicensed; 31 empty-state paragraphs, every one a named task
      or outside both arms; 13 row tags, all covered; 21 title rules,
      each with its lane). What the rounds built: the Go sub-zone with
      its compiler arm; the law mechanism wired beside the ratchet's
      loop, scoped to migrated views, its growth check on the branch the
      lanes land on; every scan's selector and receiver named against
      the tree; the parity surfaces kept out of the reach; eight lanes
      with the Test runs table's virtual window stated; the zero-board
      landing ruled a page; the consultant's words put back in the
      consultant's mouth, the save model BLOCKED for the owner's. THE
      OPUS REVIEW IS OWED on the record against the same briefs
      (_work/briefs/spec-review-ui-anatomy.md and its four re-reviews).)

      (THE OPUS REVIEW OF RECORD, 2026-11-29, after the quota returned at
      23:00: CONFIRMED all six rulings, the dark and 820 re-check PAID;
      FIX-FIRST on six items, folded in round five by a GLM lane: (1) R-U3
      keeps the client text pass over suggestion and mute rows, with the
      owner's words of 2026-11-16 verbatim; (2) the Board's Edit stays in
      the strip, out of the header; (3) TorListRow's line form is the
      host's choice, the tier switch List tables' only; (4) TorPaneHeader's
      two-row form, a nav slot, Defects adopts it; (5) the glance's seventh
      question scoped to the list-selection panes, an eighth on the status
      word, both roles' cells; (6) an opus UI review before each lane lands,
      a fallback pre-read allowed; the nit, ONE shell SHALL render. THE
      MASTER'S RULINGS on the lane's three points: the client pass reads
      each bare word as its own term, ACCEPTED, since the owner's both
      means the bar's words mean one thing over titles, suggestions and
      mutes alike, and the whole-string phrase was the first build's
      accident, not a ruling; Show hidden stays on the pane head's top row
      and in the compact more menu, ACCEPTED, a role-gated toggle is what
      a phone drops off a scrolling quick row; the overview title goes to
      lane E against the Allure pair, as the design says. A FRESH OPUS
      RE-REVIEW OF THE FOLD is owed before task 1 opens.

      (THE THREE RE-REVIEWS, 2026-11-29, opus, each fresh: the sixth
      CONFIRMED the master's three rulings and found three items with
      their text (the client pass keyed on the term's field, since the
      bar's rawGrammar maps a bare word to a real title chip before the
      host sees it; the row rule narrowed to its gates, the defect row's
      owner-ruled pixels onto a primitive-owned variant at 640 and below;
      the report and compare lanes told to use the two-row header), folded
      by the master at d69c47f4 and 6a1d1763; the seventh found two faults
      in that fold with their text (the CSS arm reach-wide, never reading
      row files; two mutants for the client pass in place of a duplicate),
      folded at ffbd4dad; the eighth APPROVED at ffbd4dad: the four places
      one letter, both mutants pinning their rules, the citations true to
      the code, the MODIFIED blocks whole, 37 requirements, 111 scenarios,
      seven deltas, the copy laws, validate strict, and the gate landing
      green since the only declarations live outside the reach. Its two
      notes folded with this record: the delta's long line wrapped, the
      law table's summary brought to the arm's own letter. TASK 1 MAY
      OPEN.)
- [x] 1. ZONE P (the primitives, alone first; design 6, row P). The
      master opens it after task 0's verdict. In order, each step its
      own commit by pathspec:
   1. THE SIX PRIMITIVES: `TorPageHeader`, `TorPaneHeader`,
      `TorDetailHeader`, `TorFilterBar`, `TorListRow`, `TorSection`
      under `web/src/components/ui/` with the contracts of design 2
      (L5 imports only; tokens only; the global focus ring; motion
      tokens; 640 and 1023 only) and `web/src/lib/plural.ts`
      (`pluralize(n, noun)`, the one helper `TorPageHeader`'s `count`
      reads: `ui/` may import only `@/lib/*`, and no helper exists
      today), their six `/_styleguide` sections
      (`web/src/views/styleguide/sections/<Name>.vue`, collected by
      the glob, fixtures only), their six chapters
      (`web/styleguide/<Name>.md`) and the six rows in
      `web/STYLEGUIDE.md`'s table (L9: a primitive without either
      entry fails the gate), the "Page anatomy" paragraph among the
      patterns, the gate paragraph's L26 to L36, and their component
      tests under `web/tests/ui/`. The sections join the visual suite
      (`web/tests/visual/styleguide.vis.ts`: its `SECTIONS` list, the
      deterministic registry, gains the six names): twenty-four new
      baselines (six sections, both themes, desktop and 390), the
      first baselines of new files (no diff owed; the shots themselves
      are the evidence). ORACLE:
      the styleguide cells of the six primitives in both themes at
      390 and 1440, both tiers of the glance (the fallback with
      vision may pre-read; opus reads before the lane lands); `designSystemLaw.spec.ts` green (L9, L13,
      L14, L5); `bash scripts/token-lint.sh` green; the component
      tests green with a mutant each (a prop removed, the count
      mispluralized, a second `TorFilter` in the bar, a hand row
      class: each turns its test red).

      (STEP 1 LANDED 2026-11-30 at 4bed73a6: 52 files, the six primitives with their helper, sections, chapters, table rows, twenty-four first baselines and their tests (nine mutants red at their lines). THE OPUS UI REVIEW OF RECORD: FIX-FIRST on four items, each shown in a cell (a section heading cut at phone width; the filter bar section's stand-ins not fully honest; a fixture's cfn prefix; the page header's actions on the description line), and every one of the eight rulings CONFIRMED; a fix round in the lane's clone paid all four and two nits, and a fresh opus pair of eyes APPROVED the pairs. THE OPUS CODE REVIEW OF RECORD: APPROVED (M1, M2, M5, M5b, M6, M8 killed; L5 imports read on the seven files). The master's verification on a pristine copy: 273 passed, 1 skipped, the token lint, the vocabulary, the zones, vue-tsc, eslint all green.)
   2. THE LAWS L26 TO L36 with `web/tests/designLaw/migratedViews.ts`
      (`MIGRATED_VIEWS`, each entry `{ path, rows }`, `ANATOMY_EXEMPT` with
      every reason of design 9, `KEPT_FILES` with every reason of
      design 3), `missingSince(baseText, workingText)` exported from
      `scan.ts` (the growth check's pure comparison), the scans in
      `scan.ts` in the shapes of design 3's table, the ids in
      `laws.ts` as `ANATOMY_LAW_IDS` beside `LAW_IDS` (`LAW_IDS`
      stays L1 to L25: the ratchet loop at `designSystemLaw.spec.ts:337`
      never iterates the anatomy laws, and SEED writes nothing for
      them), the anatomy block (a separate `describe`: the reach
      corpus `reachOf(MIGRATED_VIEWS, zones.md)` minus `KEPT_FILES`;
      zero violations per law; `waivedCountOf(law, reach) === 0`: no
      waivers), the growth check (the base `@{u}` when set, else the
      constant `origin/design-testorama-allure-architecture` with its
      reason beside it: `main` sits at the Initial commit, where the
      list does not exist; the base text read by one `git show
      <base>:<path>` through its own injectable reader;
      `missingSince(baseText, workingText)` the pure comparison; a
      skip printed, never green, where the base cannot be read or the
      list is absent at it; a path of the base list missing from the
      working tree fails naming it), the closeout block (no
      known entry for L26 to L36; the list-equals-page-views
      assertion printing the missing views, its set derived from
      `routes.ts`'s imports outside `views/`), the fixture tests
      (`designSystemLaw.fixtures.spec.ts`, two-sided per law, proven
      in node first; the fixtures pin each law's licensed set and its
      reach: L27's `.focus-title` by file, L28's two edit-surface
      pickers, L30's `rows` scoping (a hand row in a named file fails,
      the same element in an unnamed file of the zone passes), L32's
      uppercase set by form and by file (by form: SIZE and TRACKING,
      never the text colour, a secondary label and a rule declaring
      no colour both passing; by file: the four compare label files,
      the two `.origin-chip` files and the report's view file), L35's
      two prongs (a `<p>` in a named row file fails, the same `<p>` in
      an unnamed file beside its siblings passes), L36's two parity
      files and the licensed plane chip),
      `missingSince`'s unit tests with injected lists, and
      `web/tests/ui/torStatusChip.spec.ts` (the chip maps
      a capitalized input to the palette's lowercase word: L36's one
      component test). `MIGRATED_VIEWS` after this step holds only P's
      own migrated views or is empty: `web/src/views/NotFoundView.vue`
      (it renders `TorResourceState` alone and changes no pixel) is
      the one entry; nothing else is migrated in P. ORACLE, RED
      FIRST: for each law a planted violation in a scratch copy of a
      listed view's reach (a second header at level 1 in the view or
      in its zone's components, a `.title` or `.ov-title` rule at
      xl/600, a loose `TorFilter`, two filters in a bar, a hand `<li
      v-for>` inside a `<ul>` or a classless `<tr v-for>` inside a
      `<tbody>` in a file the scratch entry's `rows` names, a
      `TorDetailHeader` without `id`, an uppercase
      heading outside the licensed set, a sibling `TorToolbarMore`, a
      `.subtitle` count RULE in the view's style block, a prose empty
      `<p>` in a named row file or as a pane root's only child, two
      `TorEmptyState` in one pane root, a `capitalize` anywhere in the
      reach) fails the
      gate naming the file and the law, and the look-alikes pass
      (Preferences' `h2` at md/600, a `th` uppercase, a `.tab-count`
      badge, `DualReport.vue`'s two panes, `MetricHistoryPanel.vue`'s two
      states under ONE root in exclusive branches (`:336` on the root's
      own chain, `:435` in its `v-else`: counted once, a planted second
      in the same branch fails), `ChangeList.vue:176`'s empty paragraph
      beside the `<section v-for>` that renders nothing when empty (two
      child elements in the source: no sole content), `TreeNodeRow.vue`,
      `DashboardRuntime.vue`'s `.focus-title`, the same hand `<li
      v-for>` in a file the entry's `rows` does not name, the four
      compare label files' uppercase, the two `.origin-chip` files'
      uppercase, `ImportPreviewDialog.vue`'s `.plane-chip`,
      `UnassignedRunsLane.vue`'s "No unassigned runs" paragraph beside
      the lane's siblings and `TestRunReportView.vue`'s eight `.rp-none`
      notes, the two cap notes among them); `waivedCountOf` above zero fails
      (the `design-law-ok L28` comment OVER a violation waives it and the
      count turns it red; a comment with no violation under it is counted
      by no one: the code review of record's reading); the growth
      check at P's own base prints skipped (the list is absent there),
      never green, and its unit tests with injected lists name a
      removed path and pass a grown, an equal and a renamed list;
      the unmodified tree green; the list-equals assertion prints
      the missing views (every `web/src/views/*.vue` file and
      `BoardWidgetView.vue` as `routes.ts` imports it, minus the
      exempt, minus NotFoundView) and does not fail until task 5
      turns it on. Opus review (the grammars, the reach and the kept
      files, the growth check, the closeout mechanics).

      (STEP 2 LANDED 2026-11-30 at 83c093b1 with the chip's fix: six files, the eleven scans red-first (each plant naming its file and law, the look-alikes green), MIGRATED_VIEWS at NotFoundView alone, the growth check skipping by name, the closeout printing its eighteen unlisted views, fifteen fixture tests two-sided, the chip's lowercase key. THE OPUS CODE REVIEW OF RECORD: FIX-FIRST on two test-side items (the fill class untested though ruled; the growth check reading any swap as a rename, a hole the reviewer proved) and one strengthening (the pending licence's expiry), the master's F5 ruling AMENDED as objected; a fix round folded all three with their mutants red, a fresh opus pair of eyes CONFIRMED them and found the swap case naming a view a later lane lists (one word, two places, folded by the master in the lane's clone). The master's verification: 141 passed, 3 skipped.)
   3. D1, ATOMICALLY: `web/src/App.vue`'s topbar `TorFilter` block
      (`:1250` to `:1262`) and its `filterable` branch removed, the
      route meta key `filterable` retired (`web/src/router/routes.ts`
      `:205`, the `testruns` record keeps `filterContext`), and
      `web/src/views/TestRunsView.vue` mounts `TorFilterBar` with its
      `TorFilter` bound to `route.query.filter` and `?saved=` through
      the view's `patchQuery` (`:70`, `:86`: the mount plus the four
      bindings), the bar placed as the first row under the view's
      header, nothing else in the file (A1 owns the rest): ONE commit,
      so no commit shows two filters or none. ORACLE: the `testruns`
      cells at 390, 820 and 1440 in both themes (the top bar back to
      one row at 390; the bar no longer squeezed at 820; the filter
      the first row under the header at 1440); the deep link
      `?filter=` restores the chips in the page (a journey step); the
      vitest slice for the filter binding; a grep over `App.vue`
      finds no `TorFilter` element and no `filterable` read. Sonnet
      review by mutation (the binding removed: the journey red).

      (STEP 3 LANDED 2026-11-30 at 49d9524f: nine files, the three edits atomically (App.vue's topbar filter and its coalescer gone; routes.ts's filterable retired; TestRunsView mounts TorFilterBar with the four bindings), the journey ds-runs-filter.e2e.ts, the vitest runsFilterBar.spec.ts with its mutant red, the two runs baselines refreshed with their diffs. THE OPUS UI REVIEW OF RECORD: APPROVED in all six cells (the top bar back to one row at 390; the bar holding crumbs, user and theme at 820, the filter under the header capped at the house token, which the reviewer confirms against the brief's full width; the filter the first row under the header at 1440; dark matching light). THE OPUS CODE REVIEW OF RECORD: APPROVED (M7, the four bindings severed: 6 failed | 1 passed).)
   4. THE ROUTE COMMENT: `web/src/router/routes.ts:92` gains the
      comment stating the route is the Projects overview (R-U5); no
      rename. ORACLE: the comment is present; the URL tests unchanged
      and green.

      (STEP 4 LANDED 2026-11-30 at 4a303e3d: the comment above the /projects route, five lines, all comment, no rename. THE SONNET CODE REVIEW OF RECORD (with steps 5, 7 and 8): APPROVED.)
   5. THE FULLSCREEN FOLD (`fix-fullscreen-echarts`, the advisor's
      fold): `web/src/components/ui/TorFullscreen.vue:334`,
      `.tor-fs-body { max-width: fit-content }`, opened so an ECharts
      attachment's `width: 100%` is no longer cyclic inside it (the
      modal body measured 24px wide, the canvas 0 by 540 at
      1440x900): the reading cap holds for prose and leaves artifact
      bodies their own width. ORACLE: `web/tests/journey/attachments.e2e.ts:33`'s
      quarantine lifts itself (the unexpected pass fails the run, the
      annotation and its block removed in the same commit); the
      before and after shot of the ECharts attachment's fullscreen
      (`web/tests/visual/` or a journey shot, both themes); the
      component test with its mutant (the cap restored: the test
      red). Sonnet review.

      (STEP 5 LANDED 2026-11-30 at b69ca8ab: the body's cap and its dead margin gone with the law and the measured why in the comment; the attachments journey's quarantine lifted itself (the journey red with the annotation kept, Expected to fail, but passed; 2 passed without it; the six journeys that reach a fullscreen 12 passed); torFullscreen.spec.ts with its mutant red at two lines; the shots before and after in both themes. THE SONNET CODE REVIEW OF RECORD: APPROVED (the journey's self-expiring law proven on its own server; the prose widening to the designed measure ACCEPTED as the same defect's cure). The master folded the chapter's missing line, TorFullscreen.md stating the body's width law (the lane's finding 3).)
   6. THE ZONE MAP AND THE WAVE CHECK:
      `openspec/changes/archive/2026-11-24-add-design-system/zones.md`
      gains the anatomy lanes' blocks (design 6's table as `zone`
      fences: P, A1, A1b, B, A2, C, D, F, E; each block APPENDED after
      the phase-E buckets, since `reachOf` takes the last block naming a
      view and an earlier block makes a lane's reach a neighbour's: lane
      P's step 2, ruling F6) with the corrections
      named (`StorageView.vue` to F, `SpaceView.vue` to F, the root
      `TestRunTable.vue` and `TestRunCard.vue` to A1,
      `MilestonesView.vue` and `milestones/**` to A1b, `Metric*.vue`
      to C, `Case*.vue` to A2, `components/report/compare/**` to D,
      the shell views to P) and the phase table of this change (P;
      A1, A1b and B; A2 and C; D, F and E; the closeout).
      `scripts/check-design-zones.sh` gains a `--wave <zones>` mode
      (intersect the named zones' globs, fail on a shared file): its
      header says today that multi-bucket matches are legal (rule 4,
      sequential commits) and it has no phase check, so the wave
      rule of `zones.md` ("lanes of one wave share no file") is
      unchecked; the mode is added beside the orphan rule, which
      stays. The mode intersects `web/src` globs only, so it cannot
      see a spec under `web/tests/` that names two lanes' files: the
      straddlers are assigned by name in the map (design 6: three to
      A1 in wave 2, `auditFixCluster2.spec.ts` to F in wave 4) and the
      master reads those four by eye at each wave's opening. Chosen
      over naming the read-only intersection as the
      oracle because the check then runs in every lane's gate
      (`just check-design-zones --wave <its wave>`) and catches a
      shared file when it is created. ORACLE: `just
      check-design-zones` green (every `web/src` file in at least
      one bucket); `--wave A1,A1b,B`, `--wave A2,C` and `--wave
      D,F,E` green (no shared file: `TestRunsView.vue` is in P and
      A1, sequential by design, and no wave names P); a planted
      second zone name on one file of A1b in a scratch copy of the
      map turns `--wave A1,A1b,B` red naming the file. Opus review
      (with step 2).

      (STEP 6 LANDED 2026-11-30 at f78f111f: the nine blocks appended after the phase-E buckets (ruling F6), the corrections table, the wave table, the --wave mode beside the orphan rule; the three waves green; the mutant red naming the file. THE OPUS CODE REVIEW OF RECORD: FIX-FIRST on two sentences of the map's prose (the not-found view is the first migrated view, not an exempt one; none of the seven shell views sits in DONE), folded by the master into the patch before the landing; every oracle green, the map read against design 6 file by file, both rulings ACCEPTED, the three unzoned exempt views LAWFUL by the design's letter.)
   7. DOCS: root `DESIGN.md` gains the "Page anatomy" section
      (design 1 verbatim: the four archetypes, the Settings family,
      the primitives in order, the member table; no token value
      retyped), and its Components paragraph names the anatomy's
      laws. ORACLE: the section reads whole; `grep -c "Page anatomy"
      DESIGN.md` is one or more; no em dash in the added lines.

      (STEP 7 LANDED 2026-11-30 at 4bbf6bff: the Page anatomy section verbatim with its three substitutions and no token value retyped; the Components paragraph naming L26 to L36; L1-L23 corrected to L1-L25. THE SONNET CODE REVIEW OF RECORD: APPROVED (diffed against design 1 by word).)
   8. THE SHEETS SCRIPT: `_work/ui-sheets.mjs` is carried into
      `scripts/ui-sheets.mjs` (its thirteen groups as constants, the
      two cells the audit asked for the sweeps to add named in its
      header comment) with a `just audit-sheets <run-id>` recipe in
      the `audit` group, so every later lane's clone regenerates the
      cross-surface sheets from its own run. ORACLE: `just
      audit-sheets ui-consistency-1` reproduces the thirteen groups
      from the before run byte-for-byte in layout (the same cell
      mapping; a diff of the manifests, not of the PNG bytes).
   P's sweep: `DEMO_PORT=<unused> just demo` in the clone, `just
   demo rebuild` after the code, then `just audit-frontend --run
   p-after --filter styleguide --phases base` and `--filter testruns
   --phases base,open,role`, and every route base-only as a smoke
   check (`--phases base`); `just audit-sheets p-after`. ORACLE: the
   six primitives' styleguide cells in both themes at 390 and 1440;
   `list-1` at 390 and 820 (the Test runs cell only: the top bar one
   row, the filter in the page); every other base cell pixel-equal to
   its `ui-consistency-1` twin (the master compares the manifests'
   `panelSig` where the sweep records it, and the cells by eye where
   it does not); the manifest checks of design 7. Review tiers:
   opus code review (steps 2 and 6), sonnet by mutation (the rest);
   the UI review on the styleguide cells and `list-1` (the fallback
   with vision may pre-read; opus reads before the lane lands). Visual baselines: the styleguide
   suite's twenty-four new baselines; the key views unchanged in P (the
   `runs` baseline changes: the filter moved; its diff images in the
   report, then `just visual update`). NOT IN P: the stray "0" at
   `ResultDefectLinks.vue:373` is B's (task 2.B), and `SpaceView.vue`'s
   D9 is F's (task 4.F): P touches neither.

      (STEP 8 LANDED 2026-11-30 at 3993452c: scripts/ui-sheets.mjs with its thirteen groups as frozen constants, the audit-sheets recipe, the vocabulary gate's entry; 78 sheets byte-identical to the original's run; the gate's mutant red naming the script's line. THE SONNET CODE REVIEW OF RECORD: APPROVED. TASK 1 WHOLE: eight sub-steps, six commits, three opus and two sonnet reviews of record.)
- [x] 2. ZONES A1, A1b AND B (beside each other; design 6). All three
      wait for P's landing, for `quarantine-web-red-set`, and for the
      landing of `fix-web-red-set`'s lanes H, X and U (its tasks 1, 9,
      10 and 11: `defectsWorkflows.spec.ts`, `defectsPattern.spec.ts`,
      `defectsRoute.spec.ts`, `caseCollab.spec.ts`). The closeout (task
      6) reads the count under this change's own owner too, zero or
      ledgered.
   **2.A1, Test runs (the List master).** `TestRunsView.vue` onto
      `TorPageHeader` (the count through `count`, the toolbar into
      `actions`, the "No test runs yet" title, "Show hidden" as an
      `aria-pressed` toggle); `TestRunTable.vue` rows onto
      `TorListRow as="tr"` (D5: the window rows at `:439` and the
      group rows at `:394`, dense, the group as the title) and, below
      1024, onto the two-line
      `TorListRow` form (D4, R-U6); `runs/TestRunGroupedList.vue`'s
      rows (`:254`) onto `TorListRow as="tr"` likewise. THE VIRTUAL WINDOW STAYS (design
      2): `TestRunTable.vue` is a virtualized semantic `<table>`
      (`useVirtualList` at `:188`, `estimate: 35`, spacer `<tbody>`s
      at `:393` to `:435`); below 1024 the same window drives a `<ul>`
      of `TorListRow` two-line rows at the narrow tier's height: a
      second `useVirtualList` call with the tier's `estimate` (the
      two-line height `TorListRow`'s chapter states), the tier's body
      mounted alone (`v-if` on the tier) so the two measurement
      caches never mix; never un-virtualized (the fetch-all window
      is `add-web-scale`'s reason, and a phone has the smallest DOM
      budget); `lib/virtualList.ts` untouched. The pinned identity
      column and the edge fade retired, `useStickyColumns.ts`
      deleted (only `TestRunTable.vue` reads it); `TestRunCard.vue`
      untouched (the Cards view from 1024); the copy rulings of
      design 5 in the view; the zone's red specs fixed (or
      re-quarantined under a PRODUCT owner with the reason), each
      with its mutant; `TestRunsView.vue` added to `MIGRATED_VIEWS`
      with `rows` naming `components/TestRunTable.vue` and
      `components/runs/TestRunGroupedList.vue`. (P's step 3 hands A1 its two new specs with the view: `web/tests/runsFilterBar.spec.ts` and `web/tests/journey/ds-runs-filter.e2e.ts`, and two stale comments in `TestRunsView.vue` at `:96` and `:453` that still name the top-bar filter; design 2's closing rulings.) ORACLE, THE REAL-BASE
      GROWTH CHECK FIRST (the first lane whose base holds the list:
      `@{u}` carries P's `migratedViews.ts`): green on the clone, and
      a path removed from the working copy's `MIGRATED_VIEWS` turns it
      red naming the path (a skip here is a defect, never a pass);
      then the L26 to L36 scans over the zone (a planted hand `.title`
      rule or `.subtitle` rule in `TestRunsView.vue`, or a classless
      `<tr v-for>` in `TestRunTable.vue` or
      `components/runs/TestRunGroupedList.vue`, in a scratch copy red
      first); the three straddling specs are A1's
      (`scrollFadeOverlay.spec.ts`, `listsScrollTables.spec.ts`,
      `intentTokenMigration.spec.ts`: A1b and D route their requests
      in them to A1); the vitest slice (`testRuns*.spec.ts`,
      the table specs); the journeys of the zone; the cells `list-1`
      (L) at 1440, 820 and 390, both themes: the title at the same y
      as Projects' (`list-3` L), the count under it, one ⋮, no
      sideways scroll at 390 and 820 (`scrollWidth` equal to
      `clientWidth` on the body's container, a journey step), the
      two-line rows, and the window still virtualized at 390 (the
      mounted row count stays near the viewport's: a component test
      on the table); the visual baselines `runs-*` changed with their
      diffs, then refreshed. Sonnet by mutation; the UI review on the
      pairs by opus before the lane lands (the fallback with vision may
      pre-read).
   **2.A1b, Milestones.** `MilestonesView.vue` onto `TorPageHeader`
      (D9: the count "2 milestones" from the prop, the description
      into the one-line `description` slot, the tabs under the
      header, "Show archived", "New milestone" in `actions`);
      `MilestonesTable.vue` rows onto `TorListRow as="tr"` (D5: the
      milestone rows and the nested case rows at `:691`, dense) and,
      below 1024, onto the two-line form (D4, R-U6; a plain table,
      not virtualized: no window to keep); its pinned identity column
      and edge fade retired; the copy rulings of design 5 in the
      view; the page's prose empty state (`MilestonesView.vue:318`,
      "No milestones yet" and its explanation) and the unassigned
      lane's (`milestones/UnassignedRunsLane.vue:80`) onto
      `TorEmptyState` (the List's state ladder; L35 passes both today,
      so they are the lane's task, design 3); the zone's red specs
      fixed (or re-quarantined under a
      PRODUCT owner with the reason), each with its mutant;
      `MilestonesView.vue` added to `MIGRATED_VIEWS` with `rows`
      naming `components/milestones/MilestonesTable.vue`. ORACLE: the
      L26 to L36 scans over the zone (a planted `.title` rule in
      `MilestonesView.vue`, or a hand `<tr v-for>` in
      `MilestonesTable.vue`, in a scratch copy red first;
      `MilestoneCombobox.vue`'s `<li v-for>` options pass: not a row
      file; the three straddling specs are A1's, A1b routes its
      requests in them to A1); the vitest slice (`milestones*.spec.ts`,
      the table spec); the journeys of the zone; the cells `list-2`
      (R), `base-milestones-light-390` and `base-milestones-light-820`,
      both themes: the title at the same y as Test runs', the count
      under it, no sideways scroll, the two-line rows; the visual
      baselines `milestones-*` changed with their diffs, then
      refreshed. Sonnet by mutation; the UI review on the pairs by
      opus before the lane lands (the fallback with vision may
      pre-read).
   **2.B, Defects.** FIRST the Go sub-zone, in the files design 6
      names (`fields.go`, `compile.go`, `triage/defects.go`, and the
      tests by name `internal/query/defects_test.go` and
      `internal/triage/defects_test.go`; disjoint from
      `fix-load-class-reds`' three `fts_*` files): `title` in
      `defectFields` (`internal/query/fields.go`) as a NEW `kText`
      kind, because no plain-column contains arm exists today
      (`kString` goes `compileColCmp` to `stringPred`, which has no
      `~=` case: `title~=card` answers 400 "unsupported operator";
      the only `~=` arms are `kFTS`, a dictionary, and `kSub`, which
      takes `==` and lower-cases its term), with a case in
      `compileCmp` (`internal/query/compile.go:109`) and a
      `compileTextCmp`: `~=` only, one term, `defects.title LIKE ?
      ESCAPE '\'` with the existing `escapeLike`, the SAME predicate
      `?q=` applies per dialect (`title LIKE ?` in
      `internal/triage/defects.go:155`: case-insensitive on SQLite,
      case-sensitive on Postgres, exactly as `?q=` is today; never
      `ILIKE`, which would diverge from `?q=`; the term's own `%`
      and `_` are literal under the filter where `?q=` would read
      them as wildcards: the two agree on every plain word); the
      host's `rawGrammar` on the registry's one `TorFilter` (the
      report's `searchGrammar` hook, `TestRunReportView.vue:1108`:
      each bare word its own `title~=word` term, joined with `and`, so `card
      form` narrows to the titles containing both words in any
      position, never the phrase); the text-mode bar
      (`RegistryLane.vue:861`) removed; `?q=` kept
      (`internal/triage/defects.go:154` to `:156` unchanged); no
      handler change. Its own test first: `just testf
      'TestDefect.*Title' ./internal/query` and `./internal/triage`
      (the two reads `filter=title~=card` and `q=card` list the same
      ids in the same order; `title~=card,status==known` composes;
      `tittle~=card` (a near-miss key) and `title==card` answer 400), with a mutant
      (the field removed: red). THEN the UI: the one `TorFilter` in a `TorFilterBar`
      (`RegistryLane.vue:882`'s bar gone), the quick row and the
      status capsules (`TorStatusCounts`) in the bar's slots (D3),
      THE CLIENT TEXT PASS (the opus review of record, item 1):
      `DefectsView.vue:295` to `:297`'s `filterRows` today removes
      every suggestion and mute row under any non-empty filter; it
      SHALL remove those kinds only when the filter holds a term on a
      field other than `title`, and while every term of the filter is a
      `title~=` term (a bare word's mapping through `rawGrammar`,
      `TorFilter.vue:1083`, or a typed `title~=`; the raw text is gone
      after the commit, so the pass reads the committed chips' values)
      the `rowSearchText` pass (`:283` to `:287`, `registryRows.ts:302`)
      SHALL run over them, each term's value its own term, so the
      owner's "We need both, search and filter" holds in
      one bar (the words find suggestions by message, trace and case,
      mutes by case and reason: the web-ui-defects delta's scenario
      "Bare words keep the suggestions and the mutes"); the one bar's
      placeholder keeps today's promise (`RegistryLane.vue:866`:
      titles, messages, test cases; design 5),
      the registry's pane head onto the TWO-ROW `TorPaneHeader` level 1
      (the opus review of record, item 4: `RegistryLane.vue:748`'s
      one-row `rl-headrow` becomes the top row, the live dot, zen,
      help and the one `TorToolbarMore`, leading with nothing, over
      the title row; design 2), its count line "4 defects · 2 open · 2
      suggested" through the header's `count`/`meta`, `RegistryRow.vue` onto
      `TorListRow` with the owner's id-first order (D5; two lines at
      every tier, the host's line form: design 2), its two
      `min-height` rules (`RegistryRow.vue:577`, 52px; `:880`, 44px at
      640 and below, the owner's ask 9) moved onto the primitive's
      two-line variant that the chapter names (a grep of `min-height`
      in `RegistryRow.vue`'s `.row` finds nothing: the oracle), the
      narrow-tier sheet (R-U1: `DefectsView.vue:133` to `:138`'s
      narrow stack replaced by the compact sheet posture below 1024;
      the m10 scroll-into-view retired), one `TorEmptyState` and no
      prose empty paragraph (D12: `RegistryLane.vue:1462`'s
      `lane-empty` paragraph onto the state; `:1378`'s "loading linked
      cases" line, a `<p class="lane-empty">` without `aria-busy`,
      given the loading grammar (`aria-busy`, as
      `DefectComparePicker.vue:197` does) or a `TorSkeleton`; and
      `defects/tabs/LinksTab.vue:432`'s "No links yet" paragraph, the
      `links-empty` root's only child, onto `TorEmptyState` with its
      `data-testid` kept: L35's two prongs, design 3), the stray "0" at
      `ResultDefectLinks.vue:373` through `TorSection`'s `count` (D14;
      the file is B's and shared: A2 and E route requests to B), the
      defect header onto `TorDetailHeader` level 2 with `kind="defect"`
      (D6) and the Overview's headings onto `TorSection` (D7); the
      zone's red specs fixed (or re-quarantined under a PRODUCT
      owner with the reason), each with its mutant;
      `DefectsView.vue` added to `MIGRATED_VIEWS` with `rows` naming
      `components/defects/RegistryLane.vue`. ORACLE: red first
      for L27 (a scratch copy of `RegistryLane.vue` keeping its
      `.rl-title` pane-head rule at md/600, `:1773`: retired by the
      `TorPaneHeader` swap; the lane's own rows are `RegistryRow`
      components, so the rule is the lane's one L27 finding), L29, L30
      and L35 (a scratch copy with two `TorFilter`s in the
      bar, with a hand row root in `RegistryLane.vue`, and with the
      prose empty paragraph kept in `RegistryLane.vue`, a named row
      file, or as `LinksTab.vue`'s `links-empty` root's only child);
      the
      Go tests above; the vitest slice (`defects*.spec.ts`), among it a
      component test of the client pass (`title~=` terms only, from
      bare words and typed alike: a suggestion matching by message and
      a mute by reason stay in `rows`; a term on another field added:
      both leave; the old any-filter removal replanted: red; the
      predicate keeping the pass while ANY term is a `title~=` term
      (`card` plus `status==open` keeps them): red; the terms' values
      joined as one phrase (`card form` drops a suggestion whose message
      holds "form" before "card"): red); the
      zone's journeys (`ds-defects-*.e2e.ts`, the sheet journey at
      390 and 820); the cells `list-2` (L), `detail-2` (L) at 1440,
      820 and 390 both themes (the h1 at the report's and Cases' y:
      glance question 1), `state-registry-empty-empty-light-390`, and
      `list-2-light-390` L: the detail is the sheet, never the stack
      (the sheet's own cell in the `open` phase); the visual baseline
      `defects-*` changed with its diffs, then refreshed. Sonnet by
      mutation for the Go and the UI; the UI review on the pairs by
      opus before the lane lands (the fallback with vision may
      pre-read).
      (2.B DONE 2026-12-01 at 4e4773fa: the record in fix-web-red-set
      task 3's note; the defect header's swap onto TorDetailHeader PAID
      AS A RECORDED EXCEPTION, design 9, the swap carried to after A2.)

- [x] 3. ZONES A2 AND C (beside each other; design 6). Both wait for

            **3.C LANDED (2026-12-03, the master).** The lane f95c3802 at 4e0deff8
      (round 0, 31 files), its fix rounds fe38b75e (9a28cd7d: the bar
      ONE row, the two verbs at 390, the cards' lines, the `block` option
      on `TorEmptyState` LICENSED additive and default off, `tor-btn`
      primary), d7fe9ec7 (03d7b77d: the "stored chart preference invalid"
      notice restored and pinned, "0 points", the ellipsis, the popover's
      footer, the delta's scenario), 367c005c (f715fbcd: the door for an
      UNPINNED board in the wide More popover with its pin) and
      451d1108 (f0d4c3a4: R1, `spaceRouting.spec.ts` reading the END
      state), rebased onto 1c0d5385; applied by pathspec with
      `migratedViews.ts` merged additively beside A2's entries (40
      files, +2809/-1271). THE OPUS UI ROUNDS
      (`_work/briefs/ui-review-anatomy-c.round1.md` FIX-FIRST,
      `.round2.md` APPROVED with N1) and THE SONNET REVIEW AND RE-READ
      (`_work/briefs/code-review-anatomy-c.round1.md` FIX-FIRST on the
      unpinned door, `.round2.md` APPROVED). THE REVERSAL of step 3
      recorded in design 10 (21e8cb46). THE MASTER'S RULING on the
      landing's stop: `spaceRouting.spec.ts` asserted the MID-NAVIGATION
      path against the letter's own ruling (design 1: project-home
      redirects onto the default board), against the product
      (`ProjectHomeRedirect.vue:29`, f0bc8040, byte-identical at base and
      HEAD) and against its own title; the lane's R1 (the shell
      pre-warmed, the END state asserted) applied as a ZONE EXTENSION of
      this one spec for this landing, fix-web-red-set's owner told; its
      sibling tests' 20 s wall-clock timeouts under load are that spec's
      pre-existing shape (named in the lane's J1). THE FULL `just check
      web` AT THE LANDING: the two base-tree reds alone
      (`mobileReportCompact`, `reportBackNavigation`), 280 files green.
      ON THE CLOSEOUT LIST: the KPI tiles' 1970 date when the filter
      matches no run; a stray divider after Env at 390; the
      `TorDetailHeader` level-2 menu row (zone P); the build stamp
      unmasked in the baselines.
**4.F LANDED (2026-12-03, the master).** The lane aec14ddf at 5ae2c44a
      (round 0), its fix rounds a2a28a17 (f557eeb7: the `TorMetaLine`
      `<wbr>`, the guard's held issue at its row, the Manual switch's
      direct write, the empty values in words, R2 and R3) and 1e5a1d23
      (9c1db4ce: the global Off writing again, the client's gate inside
      the run callback of four forms, the body from every dirty draft at
      run time, the metrics snapshots, the stale line), rebased onto
      22c757cd; applied by pathspec (53 files; `migratedViews.ts` merged
      additively beside D's entries). THE OPUS UI ROUNDS
      (`_work/briefs/ui-review-anatomy-f.round1.md` FIX-FIRST four,
      `.round2.md` APPROVED) and THE SONNET REVIEW AND RE-READ
      (`_work/briefs/code-review-anatomy-f.round1.md` FIX-FIRST on two
      autosave defects, `.round2.md` APPROVED: every item pinned by
      planting its fix back out). THE OWNER'S WORD "Autosave" IS APPLIED.
      THE MASTER'S RULINGS at the landing: the one-line zone extension in
      P's `TorMetaLine.vue` and P's spec; A2's `caseDescription.spec.ts`
      CVL row; E's `groupingSettings.spec.ts:410` (R2); A1's three
      straddlers (R3): all land with F; P, A2, E and A1 TOLD through the
      ledger. P's task-5 list gains four entries. THE FULL `just check
      web`: the re-reader's at load 17 to 56 read 15 files red, 13 load
      flakes and `lastRunsStrip`'s cold-import timeout re-run green 5 of
      5; the master's committed-tree re-check is OWED to the quiet
      window (ruling 5).
      **4.D LANDED (2026-12-03, the master).** The lane 443b93d8 at 7edea4a5
      (round 0), its fix rounds e04e2c4a (8fd1c15d: the zen control's
      rule, the side cards wrapping at 390, the eyebrow pair with a
      second variant seeded, the chip comment's basis, two report
      sentences) and a7fa6803 (3fcd2f52: the `.bt-label` row dropped from
      M6), rebased onto 22c757cd; applied by pathspec (16 files). THE
      OPUS UI ROUNDS (`_work/briefs/ui-review-anatomy-d.round1.md`
      FIX-FIRST three, `.round2.md` APPROVED) and THE SONNET CODE REVIEW
      (`_work/briefs/code-review-anatomy-d.round1.md` FIX-FIRST on one
      test-only P2, folded: `ModeSwitch` type-only, byte-identical
      compiled output; the head's move sound; the lifted rows' mutants
      red; the 390 pin reads the template's AST). THE SEVEN RULINGS
      recorded in design 10. THE FULL `just check web`: the lane's (on
      8fd1c15d and 3fcd2f52) and both reviewers' gates stand with the
      base's two reds alone; THE MASTER'S at the landing ran at load 60
      (seven lanes in their test phases) and is not evidence: the
      committed-tree re-check is OWED to the quiet window (the owner's
      ruling 5 of 2026-12-03).
      
**3.A2 LANDED (2026-12-03, the master).** The lane 1a3a9cb5 at bc29e03d
      (round 0), its fix rounds 4b0f6ae5 (a4259e16: the `hang` on
      `TorListRow`, zone P, LICENSED additive and default off; the copy
      rules; the Description card; 36 pairs) and c62d5c3a (9c3b7059: the
      flaky glyph first in the counts as Allure's `TreeItemInfo` orders
      it; the chapter's default row; the quick row's wrap), rebased onto
      6000cfde as 2181d447; applied by pathspec (24 files, +1402/-956).
      THE OPUS UI ROUNDS (`_work/briefs/ui-review-anatomy-a2.round1.md`
      FIX-FIRST, `.round2.md` FIX-FIRST on one, `.round3.md` APPROVED)
      and THE SONNET CODE REVIEW
      (`_work/briefs/code-review-anatomy-a2.round1.md` APPROVED: the
      `hang` additive, the three lifted rows' mutants red, the law red
      first, the glyph pin red both ways, the copy pins red, the
      baselines' last diff row 11's band alone). RULED by the reviews:
      the pitch 43.73 px (the neighbours 41.7 and 52), no hairline
      between rows, "Failures" the report's word, Group by at
      `--tor-control-h`. THE FULL `just check web` AT THE LANDING under
      load 38: the two base-tree reds plus three files red only in the
      full run and GREEN alone (78 tests), GREEN at the base tree too.
      ON THE CLOSEOUT LIST (zone P, the next touch of `TorListRow.vue`):
      the hang's empty id part when the host omits the slot (guard with
      `v-if="$slots[name]"`); `hang` with `variant="tall"` drops the
      floor (document or pin); `TorDetailHeader` at level 2 with no back
      link gives the menu its own row in the split; the build stamp
      unmasked in the visual baselines; a removal owner for the interim
      host `:deep` rules (`CaseDetailView.vue` :912 to :917).
      wave 2's landing.
      STARTED (2026-12-02, the master): wave 2 on the tree at 6aaed1e2;
      the lanes on GLM, visible, file-disjoint, in their own clones on
      3ef86ca2: A2 (1a3a9cb5, Cases and the Detail master) beside C
      (f95c3802, the Board and the Lists). The reports owed at
      `_work/briefs/impl-anatomy-a2.report.md` and
      `_work/briefs/impl-anatomy-c.report.md`, the pairs under
      `_work/shots/`; the opus UI review on the pairs and the code
      reviews after the Claude limit lifts (14:10).
   **3.A2, Cases and the Detail master.** `CasesView.vue`'s pane head
      onto the two-row `TorPaneHeader` level 1 (the Overview verb in
      `nav`, the live dot and the "Show hidden" toggle in `actions` on
      the top row, the "Flat ▾" grouping select (`:913` to `:975`)
      onto the filter bar's `quick` slot as "Group by: Flat" or "Group
      by: By package", the h1 and its count on the title row: design
      2, the opus review of record's item 4) and its filter bar onto
      `TorFilterBar` (already one `TorFilter`: `CasesView.vue:1025`);
      `CaseOverview.vue`'s h2 onto `TorPaneHeader` level 2 (D2: the
      repeated "Test cases" title and count gone; the heading never
      larger than the h1); the list rows onto `TorListRow` (D5, the
      classless `<li>` of the flat window at `:1199` and of the tree
      window at `:1285`; the
      case order kept: status, index, title, meta; the name over the
      `fn:` line at every tier, the host's two-line assignment: design
      2); `CaseDetailView.vue`
      onto `TorDetailHeader` (D6: `kind="case"` and the id, the
      `fn:` hash or full name moving to the meta line as a fact; the
      chip inline; D13's grammar), its sections onto `TorSection`
      (D7: the uppercase eyebrow cards become sentence-case sections,
      `card` only where the section is a unit, each with its why in
      the report), the back link "‹ Test cases" (D13), the meta line
      through `TorMetaLine`, the em dash in the "Unhide" note (`:525`
      approx.) replaced; `CaseMetricsView.vue` onto
      `TorDetailHeader` with the back "‹ Test case" (D13: the kicker
      "CASE METRICS" and the `.cm-title` class retired); the zone's
      red specs fixed (or re-quarantined under a PRODUCT owner with
      the reason), each with its mutant; the three views added to
      `MIGRATED_VIEWS` (`CasesView.vue` with `rows` naming itself; the
      two Detail views name none); `cases/CaseLinksTab.vue:343`'s
      "No links yet" paragraph (the `case-links-empty` root's only
      child) onto `TorEmptyState` with its `data-testid` kept (L35's
      sole-content prong, design 3); `cases/CaseMembersPanel.vue:311`'s
      `.owner-label` onto the licensed `.tor-eyebrow` (design 3, L32:
      no hand copy of the muted form left in A2's reach). ORACLE: red first for L27
   (the `CaseOverview.vue:238` h2 rule at `-xl` in a scratch copy),
   L30 (a hand `<li v-for class="crow">` in a scratch copy of
   `CasesView.vue`) and
   L31 (a `TorDetailHeader` without `id`); the vitest slice
   (`case*.spec.ts`, `caseShellParity.spec.ts`, `caseMasterDetail.spec.ts`);
   the zone's journeys (`ds-runs-*.e2e.ts`'s cases half); the cells
   `list-1` (R), `detail-1` (R), `board-2` (L) at 1440, 820 and 390
   both themes: the right pane's heading at or below the left's size,
   `CASE-887F608` in the header with the full id in `title`, no
   uppercase section heading, the glance question 7 yes; a grep for
   the em dash (U+2014) over the `<template>` block and the string
   literals of `CaseDetailView.vue` (the comment lines removed)
   finds nothing; the visual
   baseline `cases-*` changed with its diffs, then refreshed. Sonnet
   by mutation; the UI review on the pairs by opus before the
   lane lands (the fallback with vision may pre-read). A
   `MetricHistoryPanel.vue` change is routed to C.
   **3.C, the Board and the Lists of the dashboards section.** The
   Board's three steps IN ORDER (`DashboardBoardView.vue`): (1) the
   title-row menu deleted (its two verbs, `:279` to `:289`, are a
   strict subset of the active tab's menu, `DashboardTabs.vue:428`
   to `:447`; L33); (2) "n widgets · updated" moved from the footer
   into `TorPageHeader`'s count/meta (L34), the header under the
   strip as the first content row; (3) the filter bar moved under
   the header: `DashboardFilterBar` carries a `TorFilter` (`:429`),
   so it sits INSIDE a `TorFilterBar` as the search row (the wrapper
   in the component's own template: view mode under the header,
   edit mode under the edit bar, as the dashboards spec says); the
   edit surface's own pickers (`DashboardSettingsPanel.vue:151`,
   `WidgetConfigPanel.vue:186`) are L28's licensed sites and are not
   wrapped (design 9), and the PENDING third licence,
   `DashboardFilterBar.vue:429` in `L28_LICENSED_FILES`, is REMOVED in
   this step's commit (lane P's step 2 left it there until this wrapper:
   design 2's closing rulings); this reverses add-dashboard-refactoring 4.1
   with the why in the
   report (the 390 cell: the title was the third row and truncated);
   if lane C runs long, step 3 is the first thing the master moves
   to a follow-up task inside this change, never dropped (the change
   does not archive with it undone). "More ▾" and Edit stay where
   they are. `DashboardView.vue` (the Projects list, route `dashboard`)
   and `DashboardsManage.vue` onto the List anatomy (`TorPageHeader`
   with the count "4 projects" and "New project" in `actions`, the
   rows onto `TorListRow` (the Projects table's `<tr>` at
   `DashboardView.vue:606` and the cards' `<li class="pcard">` at
   `:429`; `DashboardsManage.vue:204`'s and `:284`'s `<li class="row">`),
   the cards as the Cards form from 1024;
   `DashboardsManage.vue:173`'s hand empty section onto `TorEmptyState`
   ("No dashboards yet", the hint as its `hint`) with the template
   picker as its body: L35's file prong, design 3);
   `DashboardsLanding.vue` (route `dashboards`: a page when the
   project has no board, design 9; the master's ruling on the third
   review's item 3) onto the List anatomy: `TorPageHeader` with the
   title "Dashboards" and the count "0 dashboards" through `count`,
   the template picker as the body under one `TorEmptyState` ("No
   dashboards yet", today's hint as its `hint`, the "or" line with
   `DashboardNewPopover` after it), the loading and error branches
   keeping their lines, the `h1.empty-title` hand page-title rule
   (`:160`, the eleventh copy) retired;
   `MetricHistoryPanel.vue` (with `MetricPlot.vue` and
   `MetricSparkline.vue`) onto the section grammar where it renders a
   heading (its `.plot-title` h3, `:533`, onto `TorSection`: L27 names
   it, design 3); `analytics/LastRunsStrip.vue:308`'s `.title` onto
   the licensed `.tor-eyebrow` (design 3, L32);
   `DashboardRuntime.vue`'s `.focus-title` stays (L27's licensed
   non-page title); the zone's red specs fixed (or re-quarantined under a
   PRODUCT owner with the reason), each with its mutant;
   `DashboardBoardView.vue`, `DashboardView.vue`,
   `DashboardsManage.vue` and `DashboardsLanding.vue` added to
   `MIGRATED_VIEWS` (the two Lists with `rows` naming their own view
   file; the landing (`rows: []`: it renders no rows) and the board
   name none); the sweep adds `board-widget` (not shot before),
   `board-edit` and the landing with no board (a state cell not shot
   before, recorded). ORACLE: red
   first for L27 (a scratch copy of `MetricHistoryPanel.vue` keeping
   its `.plot-title` h3 at md/600, and of `DashboardsLanding.vue`
   keeping `h1.empty-title` at xl/600; `DashboardRuntime.vue`'s
   `.focus-title` passes by file), L30 (a hand `<li v-for class="pcard">` in a scratch copy
   of `DashboardView.vue`; `DashboardTabs.vue`'s own `<li>`s and
   `DashboardFilterBar.vue`'s options pass: not row files), L33 (a
   sibling `TorToolbarMore` in a scratch copy) and L34 (a
   `.page-count` rule planted in `DashboardBoardView.vue`'s style
   block: the grammar reads style blocks); the vitest slice
   (`dashboard*.spec.ts`, `dashboards*.spec.ts`); the zone's journeys
   (`ds-shell-*.e2e.ts`'s dashboards half, `boardFullscreen.spec.ts`
   green); the cells `board-1`, `list-3`, `detail-3` (L), `shell-1`
   (the landing with a board and project-home still pixel-identical
   to `board-1`) and the landing with no board (the header over the
   picker, the count "0 dashboards", no hand title) at
   1440, 820 and 390 both themes: the title the first content row
   under the strip at every width, one menu, the count in the header
   once, no button in the header (the one Edit is the strip's: the
   opus review of record, item 2), the 390 title no longer truncated; the visual baselines
   `board-*` and `projects-overview-*` changed with their diffs, then
   refreshed. Opus review for step 3 (a reversed ruling), sonnet by
   mutation for the rest; the UI review on the pairs by opus before
   the lane lands (the fallback with vision may pre-read).

- [x] 4. ZONES D, F AND E (design 6; file-disjoint, E thin and

      STARTED (2026-12-03, the master): wave 3 on the tree at e4c292a5

      (A2) and 324635b5 (C); lanes D and F on GLM, visible, in their
      own clones on 324635b5; E alone after them, gated on pixel
      equality. THE RULING since C's landing: THE LANE'S LAST GATE IS
      THE FULL `just check web` (the base tree's known reds named:
      `mobileReportCompact`, `reportBackNavigation`; a load flake re-run
      alone and named). The reports owed at
      `_work/briefs/impl-anatomy-d.report.md` and
      `impl-anatomy-f.report.md`, the pairs under `_work/shots/`.
      gated; the master may run D beside F, then E alone). All wait
      for wave 3's landing.
      LANE E OPENED (2026-12-03, the master, under the owner's "Yes" to
      full width): beside F's fix round 2 (file-disjoint: E is the report
      views, F the settings), on GLM; its four swaps gated on pixel
      equality or E drops out (design 6, row E). The report owed at
      `_work/briefs/impl-anatomy-e.report.md`.
   **4.D, the compare modes.** `CompareShell.vue` (`components/report/compare/`,
      D's by the carve-out) onto the two-row `TorPaneHeader`
      level 1 (the back link and `actions` on the top row, the h1
      "Compare" on the title row: design 2; D10: the back slot "‹ Run
      report", the title "Compare" never "Compare · history", the
      `ModeSwitch` as tabs, the base trigger, Swap and the
      presentation switch in `actions`); `CompareFilterBar` kept
      (not a `TorFilter` grammar); `CompareResultsView.vue:234`'s
      `capStatus` and `PairHeader.vue:52`'s capitalizing retired
      (L36: the compare chips read lowercase); `TestRunCompareView.vue`'s
      title row onto the header (the title "Compare", the BASE and
      CURRENT triggers and the Diff | Side by side switch in
      `actions`); `CompareResultsView.vue` (the front door's page
      body: the h1 "Compare", its mode "Results" as the tab, the back
      link in the back slot) onto the header; the zone's red specs
      fixed (or re-quarantined under a PRODUCT owner with the
      reason), each with its mutant; `CompareModeView.vue:2077`'s
      `.cmv-pdelta-title` onto the licensed `.tor-eyebrow` (design 3,
      L32); `CompareModeView.vue`,
      `TestRunCompareView.vue` and `CompareResultsView.vue` added to
      `MIGRATED_VIEWS` with `rows: []` (the compare rail is not among
      the nine row files), `CompareEntryView.vue` to `ANATOMY_EXEMPT` with
      its reason (the front door); D routes its requests in
      `intentTokenMigration.spec.ts` (A1's) and `auditFixCluster2.spec.ts`
      (F's) to their owners. ORACLE: red first for L27 (a scratch
      copy of `CompareShell.vue` keeping its `.csh-title` at md/600,
      `:358`, and of `TestRunCompareView.vue` its `.cv-title`,
      `:1159`: both retired by the `TorPaneHeader` swap) and for L36 (a
      `text-transform: capitalize` rule planted in a scratch copy of
      `CompareModeView.vue`: the grammar reads CSS, so `capStatus`'s
      retirement is the task, not the oracle); the vitest slice (`compare*.spec.ts`); the
      journeys of the zone; the cells `detail-2` (R), `list-4` (R),
      `board-2` (R) and the `compare-entry`/`compare-mode` cells at
      1440, 820 and 390 both themes: the h1 "Compare" in every mode,
      the back link leading, the chips lowercase; the baselines of
      the compare key views unchanged (none in the six) or refreshed
      with diffs if the suite grows one. Sonnet by mutation; the UI
      review on the pairs by opus before the lane lands (the fallback
      with vision may pre-read).
   **4.F, the Settings family's headers and Storage's and Space's
   bodies.** `SettingsView.vue` and `PreferencesView.vue` onto
      `TorPageHeader` with the page name as the h1 (D11's header
      half); each topic's heading a `TorPaneHeader` level 2 (an h2 at
      md/600: today `PreferencesView.vue:130`'s `.topic-header h1`
      and `GlobalSettingsSection.vue:120`'s h2, visibly above the
      row-group labels, which a `TorSection` h3 at sm/600 would
      equal); the sub-sections `TorSection` (Settings' h3s as they
      are; Preferences' row-group `h2`s, `preferences/{Appearance,ConnectionData,Defaults}Section.vue:119`,
      by a heading swap only: the rows keep their grammar); the row
      grammar untouched; THE SAVE MODEL: Settings autosaves as
      Preferences does (the owner's "Autosave", 2026-12-02): every
      change persisting at once, no pending state and no Save button
      over a section's standing settings. The law governs those; a
      form opened by an explicit act (Add, Edit, Rename, an upload)
      that commits one entity whole keeps its labelled commit, as
      Preferences' API key entry does (design 10: a ruling of the
      spec review of 2026-12-02, item 2, not the lane's to make).
      THE WRITE'S RULES (design 10): a select or toggle writes on its
      change; a text field commits on change (blur or Enter), never
      per keystroke; a value that fails the client's check is never
      written (the error shows at the field and the last saved value
      stands: `RequirementsConfigForm.vue`'s `patternError` `:44` is
      the model, its gate `:75`); a write the server refuses shows
      its error at the field and the field keeps the user's text
      (`link-types-save-error` `:235` and `COPY.notSaved` `detectionPolicy.ts:884`) are the
      models); a standing setting's write is silent on success, as
      Preferences' selects and toggles are (`DefaultsSection.vue`
      writes without a toast): the per-write success toast goes with
      the Save button (`COPY.saved`, `detectionPolicy.ts:882`;
      `ResolutionPolicyForm.vue:138`), and the journeys that pin it
      assert the write instead (`journey/settings-detection-policy.e2e.ts:67`,
      `journey/settings-detection-policy-plugins.e2e.ts:114`).
      Two acts are not drafts and stay: `DetectionPolicyForm.vue`'s
      "Stop overriding" (`detection-policy-stop` `:776` and `:810`,
      its dialog `:834`: the DELETE of a key) and
      `ReportDefaultsForm.vue`'s pick of Manual, itself a change that
      persists on the switch (the `manualDraft` flag `:72` and its
      "mode flips back if left unsaved" go; the tabs it opens then
      write each of their own changes). RED-FIRST, ONE WORDING with
      the delta (design 10): every section draft is converted
      red-first; its spec asserts the write on commit and that the
      Save, dirty and Discard testids are gone, and fails on today's
      tree before the edit. THE SURFACES TODAY (`web/src/components/settings/`
      unless named): `SettingsView.vue` holds none (its one "Saved",
      `:641`, is the Filters empty state's copy). The SECTION DRAFTS,
      a Save button over a dirty or unsaved note: `CaseVersionLabelForm.vue`
      (`cvl-save` `:322` in the project scope and `:406` in the
      global one; "unsaved changes" `:330` and `:414`),
      `DetectionPolicyForm.vue` (`detection-policy-save` `:766`,
      `-discard` `:785` rendering `COPY.discard`
      (`detectionPolicy.ts:881`), `-unsaved` `:793` rendering
      `COPY.unsaved` (`:877`; the `<span>` `:788`); `COPY.saved`
      `:882`), `LinkTypesEditor.vue` (`link-types-save` `:216`,
      `link-types-dirty` `:253`, `link-types-save-error` `:235`),
      `MetricsSettingsForm.vue` (`mx-save` `:197`),
      `TemplateVarsEditor.vue` (per row: `var-save-<name>` `:256` over
      a `drafts` map and `dirty(i)`, `:59`; its Add variable is
      already immediate, `:78`), `ReportDefaultsForm.vue`
      (`report-grouping-tabs-save`, "Save tabs", `:511`;
      `custom-grouping-save`, "Save hierarchies", `:656`; its Default
      group by select, `:675` to `:685`, already persists on change,
      `@update:value="save"`: the page's own precedent),
      `RequirementsConfigForm.vue` (`rq-save` `:162`, its Discard
      `:167`) and `ResolutionPolicyForm.vue` (`resolution-save`
      `:382`; "unsaved changes": the `<span>` `:387`, its text
      `:390`). The CREATE OR EDIT FORMS whose commit is labeled Save
      STAY, each opened by an explicit act that commits one entity
      whole, a kind Preferences keeps too (`pref-api-key-save`,
      `ConnectionDataSection.vue:123`): `GlobalSettingsSection.vue`
      (the add row's `global-upsert` `:262`),
      `PropertyTypeRegistry.vue` (`editingKey` `:88`, opened by
      `pt-edit-<key>` `:408`, the editor `:438` to `:489`),
      `SpaceIconEditor.vue` (the file, the crop `:305`,
      `space-icon-apply` `:338`), `SpacesSection.vue` (`renamingId`
      `:41`, the inline rename `:321`, Esc cancels `:328`,
      `space-rename-save` `:333`) and `VirtualProjectsSection.vue`
      (`editingId` `:102`, opened by `vp-new` `:271`, `vp-form-save`
      `:372`, the form's submit `:291`). Their pins need no edit
      under the ruling: `settingsAdminPlane.spec.ts:75` and `:89`,
      `propertyTypeRegistry.spec.ts:153` and `:223`,
      `spaceIconPipeline.spec.ts:175`, `spacesAdmin.spec.ts:118`,
      `virtualProjectsSpaceBinding.spec.ts:275`, `:294` and `:353`
      (C's file under fix-web-red-set, untouched). Already on the
      ruling's model, each act its own write:
      `FilterGroupsEditor.vue`, `LabelKindRegistry.vue`,
      `GlobalRequirementsSources.vue` and `RequirementsSourcesSection.vue`.
      THE SPECS THAT PIN THE SECTION DRAFTS TODAY (`web/tests/`; F's
      by file in design 6's row F): `caseDescription.spec.ts:378`,
      `:387`, `:423`, `:445` (`cvl-save`; the file also covers A2's
      `CaseDescriptionCard` and `CaseChangelogPanel`, and A2 lands in
      wave 3 before F: F edits its four lines and nothing else in
      it); `detectionPolicyForm.spec.ts` (`detection-policy-save`
      throughout, `-unsaved` at `:259`, `:296`, `:307`, `:352`,
      `-discard` at `:294` and `:714`); `detectionPolicyPlugins.spec.ts:514`
      and `:612`; `detectionPolicyModel.spec.ts:631` to `:637` (the
      product-words test reads `COPY.unsaved` as a fact: the key
      keeps a string, or the spec names what replaces it, never
      `undefined`); `settingsLinkTypes.spec.ts:45` to `:146`
      (`link-types-save`, `-dirty`, `-save-error`);
      `settingsProjectPlane.spec.ts:104` (Save tabs), `:173` and
      `:189` (`mx-save`), `:362` and `:387` (Save hierarchies);
      `resolutionPolicyForm.spec.ts:94` and `:136`;
      `settingsAdminPlane.spec.ts:122` (`var-save-base_url`);
      `groupingSettings.spec.ts:410` (Save tabs) is E's under
      fix-web-red-set and E runs beside F: F routes that request to E
      (the click goes; the PUT the row asserts lands on the tabs'
      own acts); the journeys
      `journey/settings-detection-policy.e2e.ts:66`, `:83`, `:88`
      and `journey/settings-detection-policy-plugins.e2e.ts:113`,
      `:141`; `rq-save` is pinned by no spec today, so F writes
      `web/tests/requirementsConfigForm.spec.ts` (its own, design
      6's row F), red on today's tree before the edit: a committed
      change PUTs the `/requirements` config with no `rq-save` and no
      Discard. `StorageView.vue` onto
      `TorPageHeader` (D9: the three-line description into the
      one-line `description` slot, "Refresh" in `actions`, the
      uppercase KPI eyebrows onto `TorSection` or the licensed
      `.tor-eyebrow` where they are labels) and its per-project table
      onto `TorListRow as="tr"` with the two-line form below 1024
      (design 1's ruling: the sticky first column `.pin` and the
      scroll fade retired, R-U6); `SpaceView.vue` onto
      `TorPageHeader` with the count (D9: "4 projects" from the prop,
      the rest of the line as `meta`) and its member list (`<li
      v-for class="member">`) onto `TorListRow` (design 1), its
      per-verdict roll-up (`<li v-for class="roll">` in
      `<ul class="agg-rollup">`, `:201`: counters, not rows) off the
      `<ul>`/`<li>` grammar (a `<dl>`, or `TorStatusCounts`), since
      `SpaceView.vue` is a rows file and L30 reads it (design 3); the
      four
      em dashes of the two files replaced (`StorageView.vue:129`
      the refresh error template, `:147` the subtitle, `:157` the
      `:title`; `PreferencesView.vue:43` the topic sentence; the
      fifth, `CaseDetailView.vue`'s note, is A2's); the zone's red
      specs fixed (or re-quarantined under a PRODUCT owner with the
      reason), each with its mutant; `PreferencesView.vue:178`'s
      `.rail-eyebrow` onto the licensed `.tor-eyebrow` (the rail does
      not use it today) and its `.rail-title` (`:169`, the rail's copy
      of the page name) retired, the h1 naming the page (design 3,
      L27 and L32); `settings/ImportPreviewDialog.vue`'s `.plane-chip`
      stays (L36's licensed non-status site);
      `web/tests/auditFixCluster2.spec.ts`
      is F's (it names D's files 6 times and F's 13: D routes its
      requests in it to F); the four views added to
      `MIGRATED_VIEWS` (`StorageView.vue` and `SpaceView.vue` with
      `rows` naming themselves; Settings and Preferences name none).
      ORACLE: red first for L27 (a `.title` rule in
      a scratch copy), L30 (the classless `<tr v-for>` in a
      scratch copy of `StorageView.vue` and the `<li v-for
      class="member">` in `SpaceView.vue`, the roll-up's `<li v-for>`
      too until it leaves the `<ul>`; `settings/SpacesSection.vue`'s
      member list passes: not a row file) and L32 (an uppercase rule
      outside the licensed set in a scratch copy of
      `PreferencesView.vue`); the vitest slice
      (`settings*.spec.ts`, `preferences*.spec.ts`, `storage*.spec.ts`,
   `space*.spec.ts`);
   the journeys of the zone (`settings-*.e2e.ts`); the cells
   `settings-1`, `settings-2`, `list-4` (L), `shell-2` (R) at 1440,
   820 and 390 both themes: both Settings-family titles at the same
   y and reading the page name, the topic headings at the same y
   and visibly above the row-group labels, Storage's rows two-line
   at 390 with no sideways scroll; a grep for the em dash (U+2014)
   over the `<template>` blocks and the string literals of
   `StorageView.vue` and `PreferencesView.vue` (the comment lines
   removed: the `//` and `*` lines of the script blocks, the
   `<!-- -->` of the templates, the `/* */` of the styles; the
   whole-file count is about 10 and 6 today, all but the copy in
   comments) finds nothing. Sonnet by
   mutation; the UI review on the pairs by opus before the lane lands
   (the fallback with vision may pre-read).
   **4.E, the report, thin and gated.** FOUR swaps only:
      **4.E DROPPED OUT (2026-12-04, the lane b38e3a1c; the report
      `_work/briefs/impl-anatomy-e.report.md`, the evidence under
      `_work/shots/e-dropped-out/`):** the gate decided. Swaps 1 (the
      pane head), 2 (the filter bar) and 4 (the pill) are pixel-equal
      on every cell (swap 1 needs the six INTERIM `:deep` rules the
      report names for zone P); SWAP 3, the run id in the meta line, is
      not pixel-equal in any placement: the head has no line that takes
      the 80px id without growing (58px free against 88 needed at 1440
      on the parity run, 82 at 390: 8 cells fail in the sub row, 6 of 36
      in the fact line). THE MASTER'S RULINGS: (i) E stays out and
      `TestRunReportView.vue` joins `ANATOMY_EXEMPT` at task 5 (the
      closeout), the why recorded in design 10; (ii) the three equal
      swaps (the lane's labelled, unlanded patches) and the head
      redesign become a follow-up spec (`fix-report-anatomy`, BLOCKED on
      a design ruling for the head's room); (iii) the parity check
      ledgered: the overview title is OUR addition (the vendored report
      carries one title over a single column), and the predecessor's "the
      id fits at every tier" was false (its probe passed those cells on
      a build that rendered no id).
   `TestRunReportView.vue`'s pane head onto `TorPaneHeader` level 1
      in its two rows (the top row: the crumb row and the Overview
      verb in `nav`, the live dot, ⤢ and ⋮ in `actions`; the title
      row: the run's h1 and its meta; design 2), the `rp-headrow` over
      `rp-titleblock` pixel-equal; its filter
      bar onto `TorFilterBar` (the one `TorFilter` with its
      `searchGrammar` hook in the `search` slot; the quick row and
      the Σ counts in theirs); the run's id through `TorEntityId` in the
      meta line (rule 7: `RUN-` plus the last 7 characters of the run
      id, the full id in `title`; the run's name stays the title);
      the verdict pill lowercase (R-U4: `RunOverviewView.vue:436`'s
      `capitalize` removed, the `.ov-verdict` reading "failed";
      `ResultDefectsTab.vue:615`'s `.rdt-chip` likewise). THE PARITY
      CHECK (design 9's ruling, before the first swap): the overview
      title (`RunOverviewView.vue`'s `.ov-title`, an h2 at xl: on
      `detail-1-light-1440` L the right pane's "Error panel showcase",
      larger than the md h1 and repeating it) is read against
      `.parity/awesome-light.png` and `.parity/awesome-dark.png`. If
      awesome carries such a title, E writes that the keep is parity;
      if it does not (the spec's reading of the light oracle: ONE
      title, the run's name over a single column, and no overview
      pane), E writes in its report that the title is OUR addition, as
      the verdict pill was, kept under the pixel gate in this change
      and recorded as a ruling. Either way it is not swapped: the four
      swaps stand. THE GATE:
      the after cells pixel-equal to the before at 1440, 820 and 390
      in both themes (`maxDiffPixelRatio` 0.001, the visual suite's
      threshold, on the report's cells and the Allure parity pair
      from `just parity-capture`), except the four swapped regions
      the lane names and masks (the pane head, the filter bar, the
      meta line's id, the pill's word). If the gate cannot be met, E
      DROPS OUT: the report stays the reference the primitives were
      cut from, `TestRunReportView.vue` joins `ANATOMY_EXEMPT` with
      that reason, recorded in the archive notes, and nothing in
      `report/**` is touched (the tree, the status letters,
      `.tor-type-v1`, `ComposedResultDetail` are not touched either
      way). If it lands, `TestRunReportView.vue` joins
      `MIGRATED_VIEWS`. ORACLE: the pixel gate's diff images (both
      themes, three widths) in the report; the parity pair unchanged
      (`just parity-capture`, the critic round of the allure-parity
      skill); red first for L27 (a scratch copy of
      `TestRunReportView.vue` keeping its `.rp-title` at md/600,
      `:5249`: retired by the first swap) and for L36 (a `text-transform: capitalize` rule
      planted in a scratch copy of `TestRunReportView.vue`:
      `RunOverviewView.vue` is a kept file, outside the reach, so a
      planted `.ov-verdict` rule there is not flagged by design; the
      report's internals are `KEPT_FILES`, design 3, and E's swaps in
      them are tasks); the vitest slice (`testRunReport*.spec.ts`, the zone's
      red specs); the journeys (`ds-report-*.e2e.ts`); the visual
      baseline `report-*` changed with its diffs, then refreshed.
      Sonnet by mutation; the UI review on the pairs by OPUS before the
      lane lands (the parity surface; the fallback with vision may
      pre-read).

- [x] 5. THE CROSS-SURFACE PASS AND THE LAWS' CLOSEOUT (no zone of
      its own; the master, with opus): after every lane has landed,
      `MIGRATED_VIEWS` plus `ANATOMY_EXEMPT` equals the set of page
      views (every `web/src/views/*.vue` file plus every routed
      component outside `views/`, DERIVED from `routes.ts`'s imports
      matching `@/(?!views)`: today `components/dashboards/BoardWidgetView.vue`,
      never hard-coded, so a new routed non-view cannot escape both
      lists); the gate's assertion turned ON:
      `designSystemLaw.spec.ts` fails while a view is missing; the
      growth check green against the real base (`@{u}`), never
      skipped; D9 for Space is assigned ONCE
      (lane F, design 6; P does not touch `SpaceView.vue`); the
      committed tree's full sweep (`just audit-frontend --run
      ui-anatomy-1 --phases base,styleguide,open,hover,state,role,focus`
      against a fresh demo instance on an unused `DEMO_PORT`, the
      same matrix as `ui-consistency-1`) and all thirteen sheets
      regenerated (`just audit-sheets ui-anatomy-1`); opus reads them
      and answers the EIGHT glance questions PER ROW in writing
      (design 7: question 5 "same slots, same height law"; question 7
      on the list-selection rows only, the report's overview title a
      kept parity site by design 9's ruling, which lane E checked
      against the awesome pair; question 8 the status word's case and
      the copy, read by eye on the sheets because L36's scan is CSS
      only; the admin-only actions read on both roles' cells), with the
      manifest checks per cell against its `ui-consistency-1` twin
      (`minFontPx` not below the before, `smallInteractive` no new
      box, axe contrast no new failure, `scrollGate` where the before
      passed); a "no" is a fix round for the owning zone, never a
      waiver; the sweep's own trigger-completeness check is reported
      honestly (its 31 failures at the before are the harness's,
      ledgered). ORACLE: the record of the eight answers per row
      (thirteen groups, both themes, three widths); the gate green
      with the assertion on and every known list empty; the sheet
      files under `.review/sheets-ui-anatomy-1/` named in the
      archive notes; the opus UI reviews of every lane on the record,
      each read before its lane landed (none owed). This pass is the
      gate the change archives behind.

      (THE CLOSEOUT'S CODE AND LAWS, DONE 2026-12-04, the GLM lane's
      work resumed and completed by the sonnet continuation lane on c6dc741d; the report `_work/briefs/impl-anatomy-task5.report.md`
      holds the commits, each pin red first and each screenshot pair; the
      landing sha is the master's to fill, and the sweep `ui-anatomy-1`
      with its thirteen sheets and eight answers per row stays the
      master's with opus, so the box above is theirs to tick.) THE
      MASTER'S RULINGS APPLIED: (1) `TestRunReportView.vue` joins
      `ANATOMY_EXEMPT` as the one exempt PRODUCT page, by the pixel
      gate's verdict (lane E dropped out: 58px free against 88 needed),
      the head NOT redesigned, its three pixel-equal swaps waiting on
      `fix-report-anatomy` (BLOCKED on the owner's head-room ruling).
      (2) ZONE P'S LIST CLOSED, each fix with a pin red on the base:
      `TorListRow`'s lead guards its parts (a lead slot the host omits
      hangs nothing: no empty element, no stray 4px; the Cases tree
      leaf's title x 256 to 252 at 1440) and the hang with
      `variant="tall"` is ruled (the tall floor wins, 52 and 44: the
      tall rules follow the hang's; the compact tall rule touches the
      inline inset only); `TorDetailHeader` at level 2 without `back`
      joins the actions to the title row (the embedded case detail's
      head 153 to 109px, its menu at the right of the title's line);
      `TorPaneHeader` gains `inset` (`pane`, the masters' 4/12/8;
      `edge`, the sides dropped; `none`, no inset), the three
      compensations gone (the Defects overview's hang, Settings' and
      Preferences' `:deep` zeros) and the seventeen heads on the prop,
      every head's padding and x read equal before and after;
      `TorSection`'s 28px floor is the aside's (a head without one reads
      19.5px where it read 28); the invalid-field rule is the design
      system's ONCE (`base.css`, THE INVALID FIELD: `aria-invalid` paints
      the danger border on text inputs and native selects, and reaches
      the Naive select's border layer), the five Settings copies retired
      pixel for pixel and the detection policy's marked select painted
      at last; root `DESIGN.md`'s "nor is the save model" replaced by the
      ruling (Settings autosaves). (3) THE LAWS' CLOSEOUT: the gate's
      assertion is ON (`MIGRATED_VIEWS` plus `ANATOMY_EXEMPT` equals the
      page views: 31 page views, 18 migrated, 13 exempt; red first on
      the base list, naming `TestRunReportView.vue`; `closeoutGaps` in
      `scan.ts` with its unit pins), the growth check PASSED against
      `origin/design-testorama-allure-architecture` (never skipped),
      the ratchet lists empty and the anatomy laws green over every
      surface the waves touched. FOUND, NOT MINE, with the A/B: the
      board's axe gate (three violations in `DashboardTabs.vue`) and the
      stale key-view baselines (the nav's Preferences entry, the seed's
      three projects) are red on the base tree too (the report).

- [x] 6. THE COMMITTED-TREE RE-CHECK (the master, after the last
      landing): from a `git archive` of HEAD in a clean clone:
      `just _web-test` (the token lint, the vocabulary and quarantine
      gates, `vue-tsc -b`, vitest, eslint) with the
      `designSystemLaw.spec.ts` closeout block green;
      `just check-design-zones`; `just check web` (the lane gate's
      web leg); the visual suite `just visual` green against the
      committed baselines (a fresh journey server on an unused
      `JOURNEY_PORT`, `just journey-clean` first so no stale binary
      is shot); the docs build (`just _docs-build`) ONLY if a
      docs-site page was touched (DESIGN.md is not rendered there:
      checked, it is only named in `developers/frontend-audit.md`;
      no page is owed by this change); the sweep smoke of every
      route (`just audit-frontend --run ui-anatomy-committed
      --phases base`, every base cell present, 0 errored, the
      manifest checks against `ui-consistency-1`); the quarantine
      count under `fix-web-red-set` read before and after (each
      lane's lifts recorded; the count only fell). ORACLE: the logs
      under `$TMPDIR` with this change's prefix (`upa-`); the
      committed sweep's manifest; the record of what each lane's
      red-spec work reached, in the archive notes.

## THE LANDED WAVES (the master's notes, 2026-12-04 08:50 by the box clock)

- Task 1, zone P (the primitives): landed with its reviews of record
  (`fdff17e2`, the zone map at `f78f111f`; the first landing's eight
  props ruled at `774ca980`).
- Task 2, zones A1, A1b and B: lane B at `4e4773fa` (recorded at
  `7358aa41`, the demo at `517e2c8c`), A1 and A1b as a train at
  `6aaed1e2`.
- Task 3 (A2 and C): `e4c292a5`, `324635b5` (tick already in place).
- Task 4, zones D and F: `7e4b5b19`, `d5599548`. LANE E DROPPED OUT on
  its gate (its run id fits no head line: 58 px free against 88
  needed); ruled by the master: `TestRunReportView.vue` joins
  `ANATOMY_EXEMPT` at task 5; the follow-up `fix-report-anatomy` stays
  BLOCKED on the owner's head-room ruling.

## TASK 5 LANDED (the master's note, 2026-12-04 13:15 by the box clock)

- Landed as the lane's four commits cherry-picked: `59b352d4` (zone
  P's six items), `3243ac65` (the closeout assertion: 31 views, 18
  migrated, 13 exempt each with a reason; the growth check against the
  branch; the ratchet lists empty; `TestRunReportView.vue` in
  `ANATOMY_EXEMPT` by the master's ruling), `b1fe47c5` (DESIGN.md's
  sentence: Settings autosaves; the DONE note), `1c7e0610` (fix round
  1: opus's CSS reaching Naive's invalid layers, its pin red then
  green, six mutants red; sonnet's two folds).
- The reviews of record: opus UI round 1 FIX-FIRST on one P1 with the
  approval pre-committed on this landing (`ui-review-anatomy-task5.round1.md`);
  sonnet code rounds 1 (APPROVED-WITH-FOLDS) and 2 (APPROVED:
  `code-review-anatomy-task5.round2.md`: the CSS a substring by
  script, seven mutants red, all 36 invalid cells the danger colour on
  both layers with the focus glow kept).
- Gates: the full `just check web` on the lane's tree at load 0.7: 285
  files passed, the two allowed reds; the vocabulary gate; validate
  strict.
- ROUTED by the master's rulings: `CaseDetailView.vue`'s two `:deep`
  margin rules stay (R1: the zone-P question of a primitive's outer
  margin in a flex-gap column is a follow-up that retires them); the
  unmasked build stamp in the visual baselines goes to the next micro
  (R2: the nav's build line and Settings' about-ui-build into
  SHARED_MASKS); the six unhandled-error families the base tree shows
  too.
- Task 6 (the committed-tree re-check) is the final battery's web leg.

## THE MASTER'S RE-CHECK NOTE (2026-12-05)

Task 6 DONE: the committed-tree re-check on 2026-12-05: the quiet web
leg on the landed tree (`d-web.log`: 286 files passed, the two allowed
reds `mobileReportCompact` and `reportBackNavigation`); the anatomy's
law specs, the fixtures spec and the sub-row spec 150 passed at the
report head's landing; the growth check ran against the branch in the
lane's clone (skipped in an archive extract: expected, no base to
read); the demo rebuilt on the landed tree. Landed waves: P (fdff17e2),
B (4e4773fa), A1 and A1b (6aaed1e2), A2 (e4c292a5), C (324635b5), D
(7e4b5b19), F (d5599548), task 5 (59b352d4 to 1c7e0610); the report
view's exemption lifted by fix-report-anatomy (d6b52ac9). ROUTED: the
zone-P outer-margin question (CaseDetailView's two `:deep` rules), the
report baselines' refresh with the build stamp masks (the micro), the
six unhandled-error families the base shows. Archived.
