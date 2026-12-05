# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
BEFORE implementation; a fresh-context code review follows each wave's
implementation (sonnet: the advice's tier for L2, because the class
alters no behaviour by construction and each fix carries its own
oracle); fix-first verdicts get a fix round; UX work gets no UI review
here (no UI file is touched). Implementers never commit; the master
lands by strict pathspec and re-checks the committed tree. Commands go
through `just`. Every task names its ZONE (design 4) and its ORACLE
(design 7). A BEFORE red is recorded, never asserted: its log lands
under `$TMPDIR` with this change's prefix (`flm-`), never a bare `/tmp`
name. THE LANE'S ROUTE (design 6): the committed
`scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-mechanical-baseline.txt` at the lane's start, the copy
is lowered with `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt
bash scripts/lint-baseline.sh write` on the lane's tree, the lane's lint
leg is read with the same `LINT_BASELINE`, and the copy's diff against
the committed file is the task note's evidence; the lane never edits the
committed file. THE ORDER (design 5): wave 1 Z1 with Z2, wave 2 Z3 with
Z4, wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes is the first in
its zone. THE START AGAINST THE WORK IN FLIGHT: the product-file findings
may start once task 0 is approved (no open lane holds a Go product
file); a test file `add-db-template-fixture` holds is never touched
while its lane is open (`internal/query/querycount_test.go`,
`internal/db/orgs_stamp_test.go`, `internal/ops/jobs_test.go`: 12
findings of this class, task 6); the
web changes hold web spec files, not Go files; `fix-load-class-reds`
`fix-race-battery-shape` (landed) and the anatomy hold files with no
finding of this class, EXCEPT `internal/triage/defects.go` (Z5, one
QF1001 at `:540`), which the anatomy's task 2.B holds (the Go
sub-zone, a lane of wave 2): the file waits for that task to land and
is wave 3's residue, named in task 3.
THE BOX (design 5): no lane starts, not even an inner loop, while a
reading of `add-db-template-fixture` (designs 8 and 10) or any
measurement holds the box (the race battery's `RACE_P` measurement
landed on 2026-11-30 at 5, its rule in the justfile, and holds the box
no longer); the master names the moment wave 1 starts in task 1's note; a lane's `just testf` and its linter run
are load without a slot and wait with its gate. Within a zone that
holds both (Z3 to Z7) the product files are fixed before the test files.
A finding a lane reads as a product fault is BLOCKED with the finding in
its task note and routed (the proposal's Open questions); no lane rules
it alone. THE LINT FORM WITH A DASH may be quoted only inside backticks,
and is better described.

- [x] 0. THE SPEC REVIEW (sonnet, the class's tier of record; the
      fallback reviewer took the brief while the Claude quota was out,
      the pipeline law's opus confirmation owed on the record once it
      returns, 23:00 Europe/Zurich; design 8 names the same tier). The
      review rules on design 3 (R-LM-1 to R-LM-5:
      the `unused` classification and the `plainBackend` family's move
      into `styled_none.go`, the class as the linter,
      the dead store and the restored assertion, the directives), design
      4 (the zone rulings, R-LM-6), design 5 and 6 (the order, the
      route), the delta's sentence in `ci-release` ("The lint gate is
      honest": the lint runs under the default build tags; a finding
      false under a built flavor is suppressed inline, proven by that
      flavor's build) and the owner's delegation carried verbatim in the
      proposal; its verdict is folded into design.md. Review tier of the
      code review: sonnet, per wave. ORACLE: the review record;
      `npx --no-install openspec validate fix-lint-mechanical --strict`
      ends `Change 'fix-lint-mechanical' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, seven items, folded in one round: the box's
      two measurements named as the start condition; THE MASTER RULED
      THE MOVE for the plainBackend family (into styled_none.go, the file
      behind the tag that constructs it; no directive), the dead
      security helper sameOrigin named for deletion with its comment and
      never a restored call; four counts corrected; opus the owed
      confirmation with sonnet the tier of record; product before tests
      within a zone; task 7's archive order and zone. A fresh re-review
      approved six and left two: the delta's letter still said
      "suppressed inline" where the ruling was the move, and one more
      false comment outside the move's range (ui.go:41 to :44); both
      folded by the master as that re-review wrote them. THE OPUS
      REVIEW IS OWED on the record against _work/briefs/spec-review-lint-debt.md.)

      (THE SONNET REVIEW OF RECORD, 2026-11-30 09:00 (sonnet tier, after
      the quota): every count matched the JSON (the 319 class total, the
      per-zone totals and files, the 53 keys); the plainBackend move right
      with a scratch deletion failing just build thin as its proof; all of
      staticcheck in scope; the baseline route sound; the delta the main
      block plus one sentence and scenario. FIX-FIRST on three items,
      folded by the master at ced925e1: the SA9009 line at
      internal/plugin/protocol.go:29 REWORDED, never closed (closing the
      space would add a second go:generate directive running a command
      named renders); internal/triage/defects.go:540 named as the
      anatomy's task 2.B's, wave 3's residue; THE BOX restated, the race
      battery's measurement landed at RACE_P 5. A fresh sonnet re-review
      of the fold was taken (2026-11-30: both folds faithful, six small
      leftovers folded at this commit); the spec debt of this change is
      CLOSED on the sonnet tier.)
- [x] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes, file-disjoint,
      each in its own worktree). THE START (design 5, THE BOX): this
      wave starts when the master's note on this task names the moment
      it starts, no reading of the fixture and no measurement holding the
      box; until then no lane starts, not even an inner loop. (THE MASTER'S
      NOTE, 2026-12-01 17:30: WAVE 1's Z2 STARTS NOW, Z1 WAITS: the
      context class's wave 1 (L4) ran first on Z1 out of the classes'
      order, the lane gate's red key being its own (its preamble's note
      and FOLLOWUPS 2026-12-01), and mechanical's Z1 lane starts when
      that wave has LANDED, rebased on it (the four routes files and
      tus.go shared); Z2's test files share no file with it or with any
      open lane. THE BOX IS FREE: the race battery's measurement landed
      2026-11-30, the template fixture's readings have not begun, no
      lane holds a slot. ONE FACT FOR THE READING: the born JSON
      (`flg-R4.json`, 2026-11-29) predates the env planes' landing
      (`5139e546`, 2026-12-01), which adopted 33 server constructions
      across 24 test files of this package; the lane reads the born
      JSON, then its OWN JSON on the current tree, and reconciles the
      two by file and line in its record; `just lint` at HEAD names one
      key above the baseline only, `internal/server contextcheck`, the
      context class's residue, not this class's.) ZONE Z1 (11 findings, 9 files):
      `routes_snapshot.go` 2, `routes_reports.go` 2, `handlers.go`,
      `routes_remoteimport.go`, `tus.go`, `routes_oidc.go` (`sameOrigin`: the superseded
      origin check, deleted with its comment, a call never restored),
      `routes_query.go` (`writeListMeta`), `routes_settings.go`
      (`importBody`: the wire shape grepped in the web tree and the docs
      before it goes), `routes_ui.go` (`uiBaseCSPWith`: the pin its
      comment promises is restored or the helper and the two sentences
      go, recorded). ZONE Z2 (122 findings, 31 test files;
      `it_settings_test.go` 24, `it_milestones_api_test.go` 12,
      `it_requirements_sources_test.go` 9, `it_space_icons_test.go` 8,
      `it_templates_test.go` 8, and the twenty-six of design 4.2): the
      dead stores removed or their status asserted where the test's
      claim depends on it (M-M4), the quickfixes by hand with the
      reading kept, `routes_mux_drift_test.go:46` and `:68`
      `reflect.Pointer`, the seven unused test helpers deleted. READING
      BEFORE: the zone's findings on the born JSON (`flg-R4.json`).
      ORACLE: M-M2 (the lane's own JSON holds zero finding of the five
      linters in the zone's files; the package's keys
      `internal/server unused`, `ineffassign`, `staticcheck`, `govet`
      read zero on the copy once BOTH zones have landed, each lane's
      copy showing its own lowering); M-M1 (`just testf` for the touched
      tests' families green; the server battery at the landing); M-M4
      where an assertion was restored; M-M5 (the void-directive guard
      green on the lane's tree); M-M6 (the committed file untouched;
      the gate's verdict line names the copy); the evidence diff quoted
      per key with both numbers. REVIEW: sonnet, by mutation over
      M-M1, M-M2 and M-M4.

      (THE Z2 HALF, DONE 2026-12-01 on the clone `$HOME/.tmp-ci/lm-clone`,
      branch `design-testorama-allure-architecture`, commit `75b88854`
      over `3f7ee6df` (the brief's `d9194dd3` plus the master's ledger
      commit of 17:27, `openspec/FOLLOWUPS.md` only); 31 files, 91 lines
      added, 130 removed; nothing outside `internal/server/*_test.go`.
      THE RECONCILIATION: the born JSON (`flg-R4.json`) holds 122
      findings of the five linters in 31 test files (`ineffassign` 52,
      `staticcheck` 61, `unused` 7, `govet` 2); the lane's own JSON on the
      current tree before any edit (`$TMPDIR/flm-z2-before.json`, 2489
      findings) holds 122 in the same 31 files: 120 on the born line, 2
      MOVED (`it_snapshot_test.go:154` to `:151`, the `ineffassign` and
      `SA4006` pair on `raw`), 0 gone, 0 new; the package's keys read the
      born numbers (`ineffassign` 53, `staticcheck` 66, `unused` 12,
      `govet` 2) and `contextcheck` 18 against the born 16 (the context
      class's, all 18 in product files, named below). THE READING RULE
      APPLIED PER DEAD STORE (R-LM-3): DROPPED means the store became `_`
      because the body's read turns a wrong status red anyway (a positive
      compare, a `dataMap`/`listLinks` fatal, an index panic); RESTORED
      means a wrong status left the claim green (a negative loop, a
      discarded status, a rotate or clear check a nil body passes) and
      the assertion is back with its M-M4 mark. THE FIXES BY FILE (the
      born line): `it_settings_test.go` 24: `:173` RESTORED (MA), `:185`
      dropped, `:199` RESTORED (MB), `:258` dropped, `:264` dropped,
      `:313` RESTORED (MC), `:322` dropped, `:327` dropped, `:399`
      dropped, `:534` dropped, `:722` the finding was on `body` and the
      author's `_ = st` with its warm-coverage comment kept (`st, _ =`),
      `:733` RESTORED (MD2); `it_milestones_api_test.go` 12: `:207`,
      `:318`, `:674`, `:737` dropped; `:717` RESTORED (ME: the PUT's status
      discarded and no body read, the comment's claim that the operator
      confirmed text depending on it, `handlePropertyKeyType` answering
      200); `:723` RESTORED (MF, a negative loop); `it_requirements_sources_test.go`
      9: `reqSrcID` deleted (`:18` to `:30`, no doc comment, no reference
      by grep), `:127`, `:162`, `:209` dropped; `:298` RESTORED (MD1, two
      negative loops); `it_case_collab_test.go` 6: `:140`, `:355` dropped;
      `:372` RESTORED (MG, the owner must be gone); `it_space_icons_test.go`
      8: `:106` the `hdr` SA4006 alone (`st, _, _ =`, `st` declared at
      `:88`); `:177` the `ineffassign` on `servedSVG` with two SA4006
      (`hdr`, `servedSVG`): `st, _, _ =` and `:181`'s `=` made `:=`
      (`st2, hdr, servedSVG :=`); `:239` RESTORED (MH, the URL must
      rotate: a nil body read as the empty string and passed); `:292`
      RESTORED (MI, iconUrl survived the clear); `it_templates_test.go`
      8: `:172` dropped (`dataMap` fatals on a nil body before the
      negative loop), `:284`, `:550`, `:570` dropped; `it_requirements_test.go`
      6: `:199`, `:266`, `:364` dropped; `it_serving_cache_test.go` 6:
      `:119` `if st, _, _ = attachmentGet(...)`, `:273` the `hdr` SA4006
      alone (`status, _, _ =`), `:282` `status, hdr, _ =`, `:299` the
      `hdr` SA4006 alone (`status, _, body =`); `it_query_test.go` 4:
      `:714`, `:936` the finding on `body` with the status read
      (`status, _, _ =`); `it_reports_test.go` 4: `:177` `status, hdr, _ =`,
      `:442` `status, _, _ =`; `it_casedesc_test.go` 2 (`:135` dropped),
      `it_dashboards_test.go` 2 (`:81` dropped), `it_gates_test.go` 2
      (`:90`, `body` dropped, the status read), `it_grouping_presets_test.go`
      2 (`:56`, the same), `it_metrics_test.go` 2 (`:339` dropped),
      `it_report_settings_test.go` 2 (`:58` dropped), `it_result_viewer_test.go`
      2 (`:378`, `body` dropped, the status read), `it_snapshot_test.go`
      2 (`:151` `status, _, hdr :=`), `it_users_test.go` 2 (`:297`
      dropped), `it_visibility_test.go` 2 (`:178` `ids, _ = listRuns(...)`,
      `page` overwritten at `:185`, `listRuns` asserting 200 itself),
      `it_schedules_test.go` 3 (`pollScheduleStatus` deleted at `:252` to
      `:266` with its comment; `:136` dropped), `it_defectview_s0_test.go`
      2 (`s0ConfirmDefect` at `:156` to `:161` and `s0ConfirmSuggResult`
      at `:1053` to `:1066` deleted with their comments; `s0Confirm` is
      used at `:890`, `mstr`, `eventually` and `queueSuggestions`
      elsewhere), `it_plugin_detectors_test.go` 1 (`bootDetPluginEnv` at
      `:177` to `:185` deleted; its comment's facts folded into
      `bootDetPluginEnvTuned`'s, the function that carries the body and
      the `IPRatePerMin: -1`), `it_conservation_test.go` 1 (`attempt`, a
      local type at `:39` to `:42` never used), `it_tus_test.go` 1
      (`strconvParse` at `:178` deleted; `strconv` keeps four uses),
      `it_query_live_gaps_test.go` 1 (SA4010 at `:173`: `wantRefs` never
      read, its own `_ = wantRefs` line saying so; the append, the
      declaration at `:167` and the discard at `:168` deleted, the refs
      asserted by the parity and order checks below), `it_defect_issues_test.go`
      1 (QF1001 at `:619`, "could apply De Morgan's law", by hand: `if
      (a != 201 || b != 409) && (a != 409 || b != 201)`), `it_live_test.go`
      1 (QF1003 at `:152`, "could use tagged switch on f.event", the two
      branches unchanged; `waitBoth`'s one caller is `it_gates_test.go:184`,
      green), `it_results_tree_test.go` 1 (QF1003 at `:612`, "could use
      tagged switch on c.Type", `switch c.Type { case "group": ... case
      "result": ... }`), `it_remoteimport_test.go` 1 (ST1013 at `:406`,
      "should use constant http.StatusUnauthorized instead of numeric
      literal 401"; M-M7: the same 401 on the wire, the family green),
      `routes_mux_drift_test.go` 2 (govet at `:46` and `:68`, "Constant
      reflect.Ptr should be inlined", `reflect.Pointer`). THE KEYS, before
      and after, read from the lane's JSONs on the current tree
      (`flm-z2-before.json` 2489 findings; `flm-z2-final.json` 2367 on the
      committed tree; `Report.Warnings` empty on both):
      `internal/server ineffassign` 53 to 1, `staticcheck` 66 to 5,
      `unused` 12 to 5, `govet` 2 to 0 (dropped); the 11 left are Z1's,
      in the nine product files the spec names (`handlers.go`,
      `routes_oidc.go`, `routes_query.go`, `routes_remoteimport.go`,
      `routes_reports.go`, `routes_settings.go`, `routes_snapshot.go`,
      `routes_ui.go`, `tus.go`); by file the zone reads ZERO (M-M2).
      THE ROUTE, AND ITS REFUSAL (named, not fixed): `write` on the copy
      REFUSED (`$TMPDIR/flm-write.log`: "RED: internal/server contextcheck:
      counted 18, recorded 16", "write: refused, 1 key(s) would rise;
      nothing written"): the rise is the context class's, present in the
      lane's JSON before any edit and all in product files, and the
      script refuses any rise, so the copy (`$TMPDIR/fix-lint-mechanical-baseline.txt`)
      still equals the committed file and could not be lowered by the
      tool; no count was moved by hand. The gate against the copy
      (`$TMPDIR/flm-lint-gate.log`, `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt just lint`):
      "RED: internal/server contextcheck: counted 18, recorded 16", then
      the four fell-without-lowering lines that ARE this lane's lowering,
      each with both numbers, `govet: counted 0, recorded 2`,
      `ineffassign: counted 1, recorded 53`, `staticcheck: counted 5,
      recorded 66`, `unused: counted 5, recorded 12`, and "5 key(s) above
      the baseline (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline.txt,
      2026-11-29)": the rule working as design 6 says, and no other key
      moved (a sixth line would name it). M-M6: `git status` shows
      `scripts/lint-baseline.txt` untouched; the verdict line names the
      copy. THE MASTER'S `write` AT LANDING MEETS THE SAME RISE: routed.
      M-M1 (`just testf`, one run per file, 223 test functions, the logs
      `$TMPDIR/flm-m1-<file>.log`): 28 families green on the first pass,
      with `it_requirements_test.go` and `routes_mux_drift_test.go` re-run
      green on the final tree (`ok` 5.685s, `ok` 1.121s); three families
      carried a red each, all on lines this lane did not touch, each
      attributed: `it_query_test.go` 22 tests, `TestExportJobLifecycle
      :1247` "export B while A is live: want 429, got 202" under the
      family's parallel load, RED ON HEAD TOO with the same message
      (`flm-m1-ab-head-query-family.log`), green alone 3 of 3 on both trees
      interleaved (`flm-ab-export-*`); `it_live_test.go` 8 tests,
      `TestHeartbeatKeepsTestRunAlive :422` "heartbeat: 409 testRun-not-live"
      red on the first pass and on one re-run under load,
      `TestSSEProgressCoalescing :364` "no testrun.progress frame arrived"
      (a 3 s window) red on that same re-run (`flm-m1-it_live_test.go.rerun.log`),
      both green 3 of 3 on both trees interleaved on the quiet box
      (`flm-ab-MINE-*`, `flm-ab-HEAD-*`); one earlier re-run of that family
      was killed by the lane's own 900 s limit with no verdict line, its
      log overwritten by the next (a stall the lane does not explain);
      `it_defectview_s0_test.go` 8 tests, `TestDefectS0MergeAtomic :557`
      "timed out waiting for src2's occurrence re-enters the queue" twice
      on the lane's tree, RED ON HEAD at `:549` "database is locked (5)
      (SQLITE_BUSY)" (`flm-m1-ab-head-mergeatomic.log`): the ledger's
      timing reds of 2026-11-30 (FOLLOWUPS: TestHeartbeatKeepsTestRunAlive,
      TestDefectS0*, TestExportJobLifecycle). M-M4 (each restored
      assertion RED under a scratch status-only mutant of its handler, the
      handler's success write answering 500 with its body intact, and the
      ORIGINAL test GREEN under the same mutant; six mutants fire on the
      Nth success write of the handler because an earlier call in the same
      test asserts that route's status; the scratch edits lived in Z1's
      files for the run only and were reverted by name; the logs
      `$TMPDIR/flm-m4-<id>-{after,before}.log`): MA `routes_settings.go:308`
      (`handleGroupByOptions`, plain): after `it_settings_test.go:175`
      "group-by options: 500", before ok; MB `:185` (`handleLabelKindsList`,
      call 2): `:204` "label-kinds: 500", before ok; MC `:230`
      (`handleFilterGroupsList`, plain): `:321` "filter-groups after preview:
      500", before ok; MD1 `routes_requirements.go:151`
      (`handleReqSourcesProjectList`, plain): `it_requirements_sources_test.go:286`
      "sources after compat PUT: 500", before ok; MD2 the same handler,
      call 2: `it_settings_test.go:744` "sources after legacy apply: 500",
      before ok; ME `routes_milestones.go:333` (`handlePropertyKeyType`,
      call 2, `:686` asserting the first): `it_milestones_api_test.go:720`
      "confirm build type: 500", before ok; MF `:279`
      (`handlePropertyKeysList`, call 3): `:728` "registry after confirm:
      500", before ok; MG `routes_query.go:749` (`handleCasesList`, call
      4: `collabSeedCase` lists first, then `:331`, `:355`, `:372`):
      `it_case_collab_test.go:374` "cases after release: 500", before ok;
      MH `routes_spaces.go:106` (`handleSpaceGet`, call 2, `:145` asserting
      the first): `it_space_icons_test.go:241` "space after replace: 500",
      before ok; MI the same handler, call 3: `:297` "space after clear:
      500", before ok. THE PASS COUNT: MA to MD2, MH and MI stand in the
      first two passes (`flm-m4-summary.txt`, `flm-m4-summary2.txt`); ME's
      first attempt (a plain mutant) tripped `:689`'s own assertion and
      was re-taken as call 2; MF's and MG's first attempts sat on a wrong
      line and a wrong call number (the handler's printed sequence:
      `flm-m4-MG-probe*.log`) and MH was re-taken clean, all three in the
      third pass (`flm-m4-summary3.txt`). TWO LANE SLIPS, NAMED: a scratch
      revert's glob (`routes_*.go`) also reverted `routes_mux_drift_test.go`,
      and a probe's checkout reverted `it_requirements_test.go`; both
      re-applied byte for byte (the diffs re-read) and their families
      re-run green on the final tree. M-M5: a scratch void directive
      planted at `internal/server/it_tus_test.go:2` failed
      `lint-baseline.sh check` in 2.6 s before the linter ("void //nolint
      directive at internal/server/it_tus_test.go:2: the linter list is read
      up to the first //", "RED: 1 void //nolint directive(s), nothing
      linted", `flm-m5-planted.log`); removed, the guard passes (the gate's
      run above walked past it); `Report.Warnings` empty on every JSON.
      OUTSIDE THE ZONE, NAMED, NOT FIXED: `internal/server contextcheck`
      16 to 18 (the context class's residue, the env planes' landing; it
      refuses `write` for every lane on this tree until that class pays
      it); the three timing reds above (the race battery's and the load
      class's). STOPPED BEFORE THE REVIEW (sonnet by mutation is the
      master's).)

      (THE Z1 HALF, DONE 2026-12-01 20:05, in the clone
      `$HOME/.tmp-ci/lm1-clone` on `design-testorama-allure-architecture`,
      cut from `481857d6` (the briefed `d49230a3` plus the ledger commit,
      which touched `openspec/FOLLOWUPS.md` alone: the Go tree, the
      baseline and the justfile identical); the code at `059368cc`. THE
      COPY: `$TMPDIR/fix-lint-mechanical-baseline-z1.txt`, under its own
      name because Z2's lane's copy sits at the design's path and must
      survive its review. THE RECONCILIATION: the born JSON
      (`flg-R4.json`, 2026-11-29) holds 11 class findings in Z1's nine
      files; the lane's own JSON on the cut (`flm-z1-before.json`, 19:05,
      `Report.Warnings` empty, 2472 findings, the package's keys
      identical to the committed file: `unused 12`, `ineffassign 53`,
      `staticcheck 66`, `govet 2`) holds 11 in the same nine files, the
      same linter and text for every one, zero added, zero removed: 7 on
      their born line (`handlers.go:439`, `routes_query.go:134`,
      `routes_settings.go:381`, `routes_snapshot.go:288` twice,
      `routes_ui.go:185`, `tus.go:475`) and 4 moved by the context class's
      wave: `sameOrigin` 456 to 461, the `normalizeImportURL` condition
      1362 to 1371, `quote` 297 to 307, the `TestRunItem` selector 1077
      to 1095. THE FIXES BY FILE: `routes_snapshot.go:288` (`name`,
      SA4006 and ineffassign, one edit): read as a product site first;
      both arms of the if/else overwrite it unconditionally and nothing
      between reads it, every download's name carrying a version or a
      millisecond stamp (no test pins an un-suffixed name, grepped): truly
      overwritten, `name := "state-" + project` to `var name string`.
      `routes_reports.go:307` (`quote`, unused): no build tag on the
      file, a package func, no reflection or glue in its reach (3.1(a) to
      (c) read), no doc comment; the grep over every Go file shows no
      caller in any tagged file (the one other hit a comment in
      `internal/template/template.go` about Python's quote); deleted;
      `json` keeps three users, the import stays. `routes_reports.go:1095`
      (QF1008): `d.TestRunItem.KnownFailsResolvedSince` to
      `d.KnownFailsResolvedSince`; the field is declared once, on the
      embedded `TestRunItem` (`internal/query/service.go:219`), and
      `TestRunDetail` (`:713`) has none of its own; `&d.TestRunItem` on
      the line above stays (`renderStatusLinks` wants the embedded type).
      `handlers.go:439` (QF1001): `!(p.Kind == auth.KindKey &&
      len(p.Projects) == 0)` to `(p.Kind != auth.KindKey ||
      len(p.Projects) != 0)`. `routes_remoteimport.go:1371` (QF1001): the
      default-port test to `(scheme != "http" || port != "80") &&
      (scheme != "https" || port != "443")`; the reading kept: the port
      stays unless it is the scheme's default. `tus.go:475` (QF1001):
      `isHexString`'s test to `(c < '0' || c > '9') && (c < 'a' ||
      c > 'f') && (c < 'A' || c > 'F')`: outside every hex range.
      `routes_oidc.go:456` (`sameOrigin`, unused): deleted with its
      comment, a call never restored (the ruling); the reading: the lenient
      backstop its comment said backs the cookie lanes (an absent Origin
      passes), superseded by the strict allowlist `originAllowed`
      (`middleware_browserauth.go:103`, security-gates 8.9 and 8.10) and
      the missing-Origin-rejects form on both lanes (`routes_oidc.go:413`
      to `:421`, `routes_mcp.go:153` to `:167`); `strings` and `url` keep
      their other users. `routes_query.go:134` (`writeListMeta`, unused):
      deleted; superseded by the method `writeListEnvelope`, whose doc
      sentence named it ("is writeListMeta plus the visibility hint") and
      now reads "is the list envelope plus the visibility hint"
      (`:144`); `nextLink` and `writeJSONRaw` keep their callers.
      `routes_settings.go:378` (`importBody`, unused): the wire shape
      grepped before it went: the web tree POSTs `{doc, apply}`
      (`web/src/components/settings/ExportImportCard.vue:111` and `:124`,
      `ImportPreviewDialog.vue:4` to `:7`), the docs name apply=false
      (`openspec/specs/web-ui-settings/spec.md:216`); the wire is decoded
      by `decodeImportBody`'s own anonymous struct (`:381` to `:384`
      after the edit: `Apply bool` and `Doc json.RawMessage`, the raw form
      strict validation needs), the type reached by nothing (the test's
      `importBody` at `it_settings_test.go:300` is a local
      `map[string]any`); deleted with its comment: no byte on the wire
      changes; `query` keeps its users. `routes_ui.go:185`
      (`uiBaseCSPWith`, unused): THE RULING RECORDED: the helper and its
      doc go, the pin NOT restored, because the parity its comment
      promised is pinned already by `it_security_usercontent_test.go:344`
      (`(&Server{}).uiCSP("'self'", "'self'") != uiBaseCSP`, in
      `TestSecurityUserContentDefaultOff`, green), and `uiCSP` renders
      through the very `uiCSPWith(scriptSrc, connectSrc, "", "")` call
      the wrapper made (`routes_ui.go:207` after the edit): restoring
      would add a Z2 test file (outside this lane's zone) to pin a
      redundant wrapper; the parity claim being tested, nothing is
      routed. THE TWO SENTENCES: the false one in `uiBaseCSP`'s doc
      (`:174` to `:177`) replaced by the true pin reference, and the
      parenthetical in `routes_analytics.go:282` ("not bare
      uiBaseCSPWith") to "never the bare rendering": THE TENTH FILE,
      outside the task's nine and inside Z1 (R-LM-6: every product file
      of the package), one comment line, named for the master's
      pathspec. THE KEYS, before and after on the copy (the evidence
      diff `flm-z1-evidence.diff`: every line a lowered count plus the
      one header): `internal/server ineffassign 53` to `52`;
      `internal/server staticcheck 66` to `61`; `internal/server unused
      12` to `7`; the header line `# Regenerated 2026-12-01 at 481857d6:
      2461 findings in 193 keys.` named as the header, never a rise
      (2461 below the born 2472); no other key moved: the fifteen
      non-class findings in the touched files (fourteen gosec, one
      rowserrcheck) are the same fifteen, three re-numbered by the
      deletions above them (`routes_reports.go:1023` to `:1021`,
      `routes_ui.go:269` to `:263` and `:431` to `:425`), the gosec keys
      unchanged. M-M2: the lane's AFTER JSON (`flm-z1-after.json`,
      warnings empty, 2461 findings) holds ZERO class finding in the
      nine files; the package's keys on it read `unused 7`, `ineffassign
      52`, `staticcheck 61`, `govet 2` (Z2's 122 remain: the keys read
      zero when both zones have landed). M-M1, one `just testf` per
      touched file, the family named, the logs `flm-z1-testf-<file>.log`:
      `TestSnapshot` ok 72.6s;
      `TestReport|TestVerdict|TestResultViewer|TestResultAttachments` ok
      115.9s; `TestBlob` ok 145.5s; `TestRemoteImport` ok 83.5s;
      `TestTus` ok 50.8s;
      `TestOIDC|TestMCPOIDC|TestLoginDoor|TestMCPHostedCredentialMatrix`
      ok 363.0s; `TestQuery` ok 64.7s; `TestSettings` ok 48.7s; the UI
      family (the three UIShell, the five SecurityHeaders, the
      JSDetector and the fourteen SecurityUserContent tests the two HEAD
      reds below excluded by name) ok 131.6s;
      `TestZeroTelemetry|TestAnalytics` ok 64.3s; `just build` green
      (`flm-z1-build.log`). TWO LOAD REDS, green on the re-run and
      proven not this change's: the remoteimport family (five tests one
      pass, two another) and `TestTusPoolTeardownStress` failed while
      another lane's race family (`TestSSE...`) ran under them (load 5.8
      and 7.9 on the 5 and 15 minute averages), every red one shape: an
      import job "never reached done within 20s" whose counts were
      already imported, or a 503 `org-resolution-unavailable` at the tus
      create; both families green on the quieter box
      (`flm-z1-testf-routes_remoteimport.go.log`, `flm-z1-testf-tus.go.log`),
      the stress test green alone in 28.7s
      (`flm-z1-reds-MINE-tus-alone.log`); the remoteimport family on
      HEAD in the same window: green (`flm-z1-testf-routes_remoteimport-HEAD.log`).
      TWO PRE-EXISTING REDS in the UI family, attributed by the HEAD A/B
      on `481857d6` with zero changed files, the messages byte-identical
      (`flm-z1-reds-HEAD.log` against `flm-z1-reds-MINE.log`):
      `TestSecurityUserContentCSPExtras` (`it_security_usercontent_test.go:785`
      and `:794`: the shell CSPs carry no content origin though the
      domain is ON) and `TestUIPathsSubsetOfGolden`
      (`it_ui_paths_golden_test.go:829`: web/src call sites absent from
      the golden: `DELETE /api/v1/projects/*/grouping-presets` at
      `lib/groupingPresets.ts:21`, `GET /api/v1/login` at
      `views/styleguide/fixtures.ts:79`, `:132`, `:171`): neither in this
      class, both ROUTED. M-M4: not owed (no assertion restored in Z1).
      M-M5 (`flm-z1-m-m5.log`): a scratch void directive (the dashed
      form) planted in `routes_snapshot.go` fails
      `scripts/lint-baseline.sh check` before the linter runs, naming file
      and line (`void //nolint directive at
      internal/server/routes_snapshot.go:93` to `:406`, then `RED: 406
      void //nolint directive(s), nothing linted`, rc=1: the plant landed
      on every line, the same mutant at scale); removed, the diff's
      sha256 identical before and after, and the gate green below. M-M6:
      `scripts/lint-baseline.txt` untouched (`git diff --quiet` rc=0).
      THE GATE: `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline-z1.txt
      just lint` rc=0, `lint-baseline: green: 2461 findings in 193 keys,
      none above the baseline
      (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z1.txt,
      2026-12-01)` (`flm-z1-lint.log`). OUTSIDE THE ZONE, named, not
      fixed: the vocabulary gate is red at HEAD on
      `openspec/FOLLOWUPS.md:2608` (the ledger commit `481857d6`'s own
      line, by the stash A/B); the orphaned comment in
      `routes_query.go` (`// writeJSONRaw writes a JSON response body.`
      standing after the function it describes, `:170` after the edit),
      no finding of this class. The lane stops here: the review is the
      master's.)
- [x] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). (THE
      MASTER'S NOTE, 2026-12-02 04:55: WAVE 2 STARTS NOW, both zones:
      wave 1 landed at 2638c98c, L3, L4 and L5 have landed on Z1 and Z2
      only, so Z3 and Z4 are L2's first; the box free (the race
      battery's measurement landed, the fixture's readings not begun,
      no lane holding a slot); the born JSON (`flg-R4.json`,
      2026-11-29) is current for these packages except where the
      landings since touched them: lane B's Go sub-zone (4e4773fa,
      internal/query/compile.go and fields.go) and the usage view
      (14241fb0, a server test file): each lane reads the born JSON,
      then its OWN JSON on the current tree, and reconciles; `just
      lint` at HEAD reads GREEN at 1796 findings in 183 keys.)
      ZONE Z3
      (52 findings, 15 files; the product files first, design 5):
      `discovery.go:77` (the unused `gosec` directive; the lane's JSON
      read for a gosec finding on the line or its neighbour),
      `watch.go:926` (`(*agent).finish`), `full/aliases.go` (`newClient`),
      `full/mcp.go` (`firstNonEmptyStr`), `full/setcmd.go` (`env`),
      `tus.go`; then the test files: the 31 `nolintlint` directives of
      `cmd/testorama` (30 `noctx` ones deleted, `e2e_test.go:171`
      reduced to its `gosec` half with its G204 reason),
      `cmd/testorama/mcp_e2e_test.go` 14 (ten S1021 among them),
      `internal/commands/upload_stream_test.go` (three unused fields).
      ZONE Z4 (20 findings, 7 files; the product files first):
      `internal/query/service.go`
      7 (`pageInfo`, `pageLinks`, `envelope`, `listEnvelope`, `boolInt`),
      `compare.go`, `hiding.go`
      (`hiddenRunFragment`), `requirements.go` (`reqLinkSourceVocab`),
      `internal/snapshot/import.go` (`globalSections`), then
      `dashboards_test.go`; NOT
      `internal/query/querycount_test.go` (8, held: task 6). ORACLE:
      M-M2 (Z4 by file except the held file, whose 8 are named);
      M-M1 (`just testf '.' ./cmd/testorama` with the e2e fixture's own
      bound, `./internal/commands/...`, `./internal/query`, `./internal/snapshot`);
      M-M5; M-M6; the evidence diff per key. REVIEW: sonnet, by
      mutation (the reviewer re-plants M-M5 in `cmd/testorama`).

      (THE Z3 HALF, DONE 2026-12-02 05:05, in the clone
      `$HOME/.tmp-ci/lm3-clone` on `design-testorama-allure-architecture`,
      cut from `ab6ce50e` (the briefed `076f21ae` plus the master's ledger
      commit, which touched `openspec/FOLLOWUPS.md` alone: the Go tree, the
      baseline and the justfile identical); the code at `0b4aaa15`; 15
      files, 56 lines added, 156 removed; nothing outside the zone (the
      list `flm-z3-files-touched.txt`). THE COPY:
      `$TMPDIR/fix-lint-mechanical-baseline-z3.txt`, under its own name
      because Z2's copy sits at the design's path and Z1's under `-z1`,
      each to survive its review. THE RECONCILIATION: the born JSON
      (`flg-R4.json`, 2026-11-29) holds 52 findings of the five linters in
      Z3's 15 files (`nolintlint` 32, `staticcheck` 13, `unused` 7); the
      lane's own JSON on the cut (`flm-z3-before.json`, 04:47,
      `Report.Warnings` empty, 1796 findings, the committed file's own
      total) holds 52 in the same 15 files, every one on its born line with
      the same linter and text: 52 on the born line, 0 moved, 0 gone,
      0 new; the zone's six class keys read the committed file's numbers.
      THE PRODUCT FILES FIRST (design 5), six findings in six files.
      `internal/commands/discovery.go:77`: the `gosec` directive ("unused
      for linter gosec": every argument of the `exec.CommandContext` call
      a literal, so G204 has nothing to report) deleted; the JSON on the
      tree read for a gosec finding on the line or its neighbour: none
      (the file's one gosec finding is `:163` G304, unmoved).
      `internal/commands/watch.go:926` (`(*agent).finish`, unused): no
      caller (`run.go:432` and the two watch lanes `:438` and `:543` call
      `finishWith` with the very arguments its body passed), no build tag
      in the package, no interface reaching it; deleted, and the one
      sentence naming it in `finishWith`'s doc (`:903`, "finish() keeps
      the watch-lane shape") replaced by the true statement: the watch
      lanes pass `executorFromEnv()` and no hint.
      `internal/commands/full/aliases.go:20` (`newClient`, unused): the
      compat alias of `commands.NewClient` the file's header describes; no
      caller in package `full` (the `newClient` calls elsewhere are
      `commands.newClient` of `client.go:28` and the conformance plugin's
      own; the package's files spell `commands.NewClient`, `testo.go:120`
      and `login.go:184`, `:220`, `:364`, `:514`); no tag, no reflection;
      deleted with its comment, the `time` import following it (its only
      user); `client` and `counts` stay. `internal/commands/full/mcp.go:88`
      (`firstNonEmptyStr`, unused): no caller in `full` (the same-named
      helpers of importfmt, server, reports and the examples are other
      packages' own); deleted with its comment.
      `internal/commands/full/setcmd.go:208` (`setProjectOpts.env`, an
      unused field): the file's pattern is `testoCommon(fs, &o.env)` in
      every `set*Flags` and `o.env` through every `set*Cmd`;
      `setProjectFlags` never calls it and `setProjectCmd` (`:329`) edits a
      local YAML through `config.FromEnv()`, reading no `o.env`: the
      sibling pattern's leftover; no struct tag; deleted, the struct's
      alignment unchanged. `internal/commands/tus.go:95` (QF1001, "could
      apply De Morgan's law"): `!(r >= '0' && r <= '9' || r == '.')` to
      `(r < '0' || r > '9') && r != '.'`: the first rune that is neither
      a digit nor a dot, the token's number and unit split;
      `TestParseTusThreshold` green. THEN THE TEST FILES, 46 findings in
      nine files. THE 31 DIRECTIVES of `cmd/testorama` ("unused for linter
      noctx": R-L3 takes `noctx` out of `_test.go`): the 30 naming `noctx`
      alone DELETED, the code kept: `autodiscovery_e2e_test.go` 5 (`:332`,
      `:358`, `:429`, `:440`, `:464`), `configfile_e2e_test.go` 1 (`:104`),
      `e2e_test.go` 8 (`:275`, `:306`, `:334`, `:835`, `:1196`, `:1481`,
      `:1488`, `:1509`), `errors_e2e_test.go` 2 (`:59`, `:117`),
      `mcp_e2e_test.go` 4 (`:582`, `:698`, `:852`, `:897`),
      `testo_e2e_test.go` 5 (`:122`, `:301`, `:720`, `:978`, `:989`),
      `tus_e2e_test.go` 2 (`:155`, `:181`), `upload_url_e2e_test.go` 3
      (`:87`, `:181`, `:223`); `e2e_test.go:171` reduced to its `gosec`
      half, `//nolint:gosec // G204: the harness's own command, every site
      passes the harness's own arguments (temp dirs, ports, URLs it
      started; this package's freshly built binary, bash, a script of this
      repo), never input`, the `noctx` half and its sentence dropped, the
      G204 reason kept whole; gofmt reflowed the one neighbour whose
      trailing comment had been aligned to a deleted directive
      (`e2e_test.go:1480`, `_ = base`); the package's six other `gosec`
      directives each suppress a finding and stay.
      `cmd/testorama/mcp_e2e_test.go` 14: the four directives above (the
      helpers `apiGetJSONAuth` and
      `startE2EServerAuthKeys`, `TestE2EMCPMetricSeries`,
      `TestE2EMCPScopeEnforcement`) and ten S1021 ("should merge variable
      declaration with assignment on next line": `:305`, `:332`, `:343`,
      `:381`, `:396`, `:405`, `:432`, `:479` in
      `TestE2EMCPToolsAndDrillDown`, `:724` and `:748` in
      `TestE2EMCPScopeEnforcement`): each `var x struct{...}` followed by
      `x = callToolJSON[struct{...}](...)` merged into
      `x := callToolJSON[...]`, the declared block proven textually
      identical to the type argument at all ten (a script refusing any
      differing site), so `x` keeps its type and its value.
      `cmd/testorama/upload_url_e2e_test.go` 5: the three directives
      above; `:147` ST1013, `401` to `http.StatusUnauthorized` (M-M7: the
      same 401 on the wire, `TestE2EUploadURLHeaderEnv` green); `:369`
      QF1012, `w.Write([]byte(fmt.Sprintf(...)))` to `fmt.Fprintf(w, ...)`
      in `genLargeResultsZip` (the bytes identical by the linter's
      definition; its reader `TestE2EUploadURLStreamingLargeZip` green).
      `internal/commands/upload_stream_test.go` 3:
      `fakeImportServer.noLeaseMux` (`:40`, with its comment) and
      `fakeStream.estimates`, `.progress` (`:117`, `:118`) deleted:
      declared and never read nor written in the package (the fake's `run`
      hands the estimate and the progress to the callbacks and records
      nothing in them; `upload_props_test.go`'s two `fakeStream` values
      never touch them); gofmt re-aligned the surviving fields of both
      structs. THE KEYS, before and after on the copy (read from the
      lane's JSONs, `flm-z3-keys-before.txt` against
      `flm-z3-keys-after.txt`): the six class keys of the zone's packages
      DROPPED, zero: `cmd/testorama nolintlint 31`, `staticcheck 12`;
      `internal/commands nolintlint 1`, `staticcheck 1`, `unused 4`;
      `internal/commands/full unused 3`. THE EVIDENCE DIFF
      (`flm-z3-evidence.diff`, taken on the committed tree): six dropped
      lines and the header, `# Regenerated 2026-12-02 at 398dda5e: 1796
      findings in 183 keys.` to `# Regenerated 2026-12-02 at 0b4aaa15:
      1744 findings in 177 keys.`, named as the header, never a rise; no
      other key moved: the non-class keys of the zone's packages read the
      same numbers (`cmd/testorama gosec 42`, `bodyclose 2`, `errorlint 3`;
      `internal/commands gosec 53`, `noctx 1`, `contextcheck 3`, `errcheck
      1`, `errorlint 14`, `bodyclose 4`; `internal/commands/full gosec
      49`, `noctx 9`, `errcheck 1`, `bodyclose 1`), and the 183 non-class
      findings of the zone's directories are the same 183, re-numbered by
      the deletions above them (`setcmd.go`'s nine gosec by one line,
      `:303` to `:302` through `:432` to `:431`; `watch.go`'s three by
      three, `:1007` to `:1004` and `:1245` to `:1242` twice;
      `mcp_e2e_test.go`'s three, `:594` to `:527`, `:617` to `:550`, `:620`
      to `:553`; `upload_stream_test.go`'s four, `:143` to `:140`, `:147`
      to `:144`, `:164` to `:161`, `:391` to `:388`). THE ROUTE: `write`
      on the copy accepted (rc=0, `flm-z3-write.log`: "written:
      /home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z3.txt (2026-12-02
      at 0b4aaa15): 1744 findings in 177 keys"), nothing risen, no new
      key. M-M2: the lane's AFTER JSON (`flm-z3-after.json`,
      `Report.Warnings` empty, 1744 findings) holds ZERO finding of the
      five linters in the zone's 15 files; the gate's own log on the
      committed tree agrees (no line of those files with those linters
      among its 1744). M-M1 (`just testf`, both families green on the
      first pass, `flm-z3-testf.done`): `just testf '.'
      ./internal/commands/...` ok, `internal/commands` 12.834s and
      `internal/commands/full` 91.900s (wall 131 s,
      `flm-z3-testf-__internal_commands____.log`); `just testf '.'
      ./cmd/testorama` under the recipe's own 20 m bound (the sweep's
      ceiling for the package, not a heavy row; the fixture bounds its own
      cleanup through `e2eCleanupBound`) ok 114.849s (wall 119 s, 60 test
      functions in 9 files, `flm-z3-testf-__cmd_testorama.log`);
      `just build` green (`flm-z3-build.log`); `just vet` green after the
      product fixes (`flm-z3-vet-product.log`). M-M4: not owed (the zone
      holds no dead store; no assertion restored). M-M7: the ST1013 line
      the same 401 on the wire; the QF1012 line the same bytes (the
      fixture's reader, the upload URL family, green). M-M5
      (`flm-z3-m5-planted.log`): a scratch void directive (the dashed
      form) planted at `cmd/testorama/e2e_test.go:2` failed
      `scripts/lint-baseline.sh check` before the linter ran, naming file
      and line ("void //nolint directive at cmd/testorama/e2e_test.go:2:
      the linter list is read up to the first //; write
      //nolint:<linter> // <reason>", then "RED: 1 void //nolint
      directive(s), nothing linted", rc=1); removed, the tree diff's
      sha256 identical before and after (15c03b74b8ee3770); the one
      directive kept parses (`Report.Warnings` empty on every JSON).
      M-M6: `scripts/lint-baseline.txt` untouched (`git diff --quiet HEAD
      -- scripts/lint-baseline.txt` rc=0); the verdict line names the
      copy. THE GATE, on the committed tree:
      `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline-z3.txt just
      lint` rc=0, "lint-baseline: green: 1744 findings in 177 keys, none
      above the baseline
      (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z3.txt,
      2026-12-02)" (`flm-z3-lint.log`). THE COMMITS carry the identity the
      clone resolves with the author variables unset, as the brief said
      (the Z1 lane's form); the master lands by pathspec: the fifteen
      files, then this note. OUTSIDE THE ZONE, named, not fixed:
      `cmd/gendocs-cli/main_test.go:65`, the `gosec,noctx` multi-liner
      (Z7's, task 4); `cmd/testorama/sandbox_worker_e2e_test.go:96`, a
      `gosec` directive whose reason carries an em-dash (no finding of
      this class; untouched). STOPPED BEFORE THE REVIEW (sonnet by
      mutation is the master's; the reviewer re-plants M-M5 in
      `cmd/testorama`).)

      (THE Z4 HALF, DONE 2026-12-02 05:15, in the clone
      `$HOME/.tmp-ci/lm4-clone` on `design-testorama-allure-architecture`,
      cut from `ab6ce50e` (the briefed `076f21ae` plus the ledger commit,
      which touched `openspec/FOLLOWUPS.md` alone: the Go tree, the baseline
      and the justfile identical); the code at `8cb85497`; 6 files, 9 lines
      added, 66 removed; nothing outside `internal/query/service.go`,
      `compare.go`, `hiding.go`, `requirements.go`, `dashboards_test.go` and
      `internal/snapshot/import.go`; the held file
      `internal/query/querycount_test.go` untouched. THE COPY:
      `$TMPDIR/fix-lint-mechanical-baseline-z4.txt`, under its own name
      because the design's path holds Z2's lane's copy. THE
      RECONCILIATION: the born JSON (`flg-R4.json`, 2026-11-29) holds 20
      class findings in Z4's 7 files (`unused` 9, `staticcheck` 11); the
      lane's own JSON on the cut (`flm-z4-before.json`, 04:47,
      `Report.Warnings` empty, 1796 findings in 183 keys, the committed
      file's own numbers) holds 20 in the same 7 files: 20 on the born line,
      the same linter and text for every one (`flm-z4-reconciliation.txt`:
      the two lists byte for byte), 0 moved, 0 gone, 0 new (lane B's Go
      sub-zone, `compile.go` and `fields.go`, carries none;
      `dashboards_test.go` is unchanged since `91c6928c`); the zone's keys
      read the committed numbers: `internal/query staticcheck 11`,
      `unused 8`, `internal/snapshot unused 1`. THE FIXES BY FILE (the
      born line): `internal/query/service.go` 7: `pageInfo` `:128`,
      `pageLinks` `:133`, `envelope` `:136`, `listEnvelope` `:142` (unused):
      one family, deleted together with its `// Envelope` section header
      (`:126`): the header named the section the family alone filled, and
      the error helpers that stood under it (`internalQ`, `toAPIErr`,
      `notFound`, `parseFilterAST`) keep their own doc comments (the spec
      silent on the header: this lane's decision, recorded). The reading:
      no build tag on the file (the package's two tags are test files), no
      `reflect` importer among its product files, and the word-boundary
      grep over every Go file of the tree names the four inside
      `internal/query` by nothing but each other (`pageInfo` and
      `pageLinks` by `envelope` and `listEnvelope`, `envelope` by
      `listEnvelope`, `listEnvelope` by nothing); every other hit is
      another package's own declaration of the same name
      (`internal/mcp/tools.go:115`, `internal/commands/full/testo.go:171`
      and its alias `wireviews.go:21`, the local types and variables of
      `it_storage_analytics_test.go:244`, `routes_remoteimport.go:767`,
      `mcp/prompt.go:188`) or prose about the WIRE envelope; the live
      list envelope is the server's `writeListEnvelope`
      (`routes_query.go:144`), rendering the same keys from its own
      types. `boolInt` `:2873` (unused): no doc comment, no caller in the
      package (the grep: the seven other `boolInt` are `internal/auth`,
      `metrics`, `ingest` twice, `db`, `notify` and `examples/synthetic`'s
      own); deleted. `:2150` (QF1003, "could use tagged switch on c"):
      `splitTail`'s in-quote chain `if c == '\\' { i++ } else if c ==
      inQuote { inQuote = 0 }` to `switch c { case '\\': ... case
      inQuote: ... }`, the linter's own suggested fix; the reading kept:
      inside a quote a backslash skips the next byte, the quote's own
      byte closes it, every other byte falls through (no default, as no
      else before). `:3226` (SA4001, "`*&x` will be simplified to `x`. It
      will not copy `x`."): `WriteResultsCSV`'s `q := *(&o)` to `q := o`;
      `o` is a value parameter, the dereference of its own address is the
      copy itself, and the three fields overwritten on the next lines are
      overwritten on the copy, the caller's `o` untouched as before.
      `compare.go:211` (QF1003, "could use tagged switch on baseID"):
      `CompareRuns`'s `if baseID == "" {...} else if baseID == current
      {...}` to `switch baseID { case "": ... case current: ... }`; the
      first match wins in both forms, the branches unchanged (`baseID`,
      `policy` and `aerr` assigned by `=`, as before). `hiding.go:55`
      (`hiddenRunFragment`, unused): deleted with its comment; the
      reading: unexported, while its comment said it served "seams
      OUTSIDE this package", which cannot reach it; those seams write
      the predicate literally (`internal/metrics/query.go:44`,
      `internal/reports/store.go:401` and `:442`,
      `internal/server/visibility.go:272`, `routes_templates.go:731`:
      `l.hidden = 0`); the word grepped over Go, markdown, the web tree
      and the YAML: no other reference; `hiddenRunPred` keeps its
      callers. `requirements.go:80` (`reqLinkSourceVocab`, unused): the
      line deleted from the var block, its two siblings used by
      `requirementFields` (`:86`, `:87` after the edit); no field of the
      registry names it; the link sources are compared literally
      (`:628` to `:702` after the edit: `model.ReqLinkManual`,
      `ReqLinkImport`, `ReqLinkCode`), never through the slice; no other
      reference by grep. `internal/snapshot/import.go:53` (`globalSections`,
      unused): READ AS A SECURITY SITE FIRST, then deleted with its doc
      comment; the reading: the global-sections gate is LIVE
      (`importSections` calls `deniedGlobalSections` before any write,
      `:228` born, `:218` after; the function at `:293` born, `:280`
      after, carries the six names inline: its `counts` map and its
      ordered slice), the package-level map fed nothing (its plane
      column, `config` or `plugins`, read nowhere: `globalAuth(name)`
      answers per name), and the gate is pinned by
      `import_security_test.go:119` and `hostile_corpus_test.go:108`:
      the map was the vocabulary's first form, superseded by the
      function's own list; no byte of behaviour changes. ONE DOC
      SENTENCE corrected with it: `ErrGlobalSectionsDenied`'s "from the
      fixed globalSections vocabulary" (`:64` born, `:48` after) named
      the deleted map; it now reads "from the fixed vocabulary
      deniedGlobalSections walks, never document bytes" (the dash
      replaced by a comma: the copy law). `dashboards_test.go:81`
      (unused, "field u is unused"): NOT DELETED; the finding leaves by
      UNIFYING: `dashRun`'s parameter `c` (`:40` to `:42` born) carried
      its own inline copy of the eight-field struct, not the `cnt`
      alias declared at `:80`, so the two reads of `c.u` (`:51`, `:55`)
      read the PARAMETER's field and the alias's `u` was set by none of
      the four `cnt{...}` literals (`:618`, `:619`, `grouping_test.go:31`,
      `:32`); the field was reached by TYPE IDENTITY alone (the
      literals assign because the two struct literals were identical),
      which the linter cannot see: deleting `u` from the alias breaks
      the build (a seven-field alias no longer assigns to the
      eight-field parameter), and deleting it from both would hard-code
      the helper's `cnt_unknown` to a literal, a counter the helper
      could no longer express. The parameter now takes the alias
      (`c cnt`, `:41` after): one type, the field read twice (`:49`,
      `:53` after), the four callers unchanged, M-M1 green. (The
      classification: not 3.1(d) dead; the structural remedy the flavor
      cases take, so the finding never arises; no directive.) THE KEYS,
      before and after on the copy (the evidence diff
      `flm-z4-evidence.diff`: three class lines plus the one header):
      `internal/query staticcheck 11` to `8`; `internal/query unused 8`
      DROPPED; `internal/snapshot unused 1` DROPPED; the header line
      `# Regenerated 2026-12-02 at 398dda5e: 1796 findings in 183 keys.`
      to `# Regenerated 2026-12-02 at ab6ce50e: 1784 findings in 181
      keys.` named as the header, never a rise (1784 below 1796: the
      twelve paid); no other key moved, no cross-class line (the zone's
      gosec 34 and 13, errcheck 4 and 1, errorlint 4 and 4,
      rowserrcheck 14, sqlclosecheck 22 and 2: the same keys, line for
      line). `write` refused nothing (`flm-z4-write.log`: "written:
      ... (2026-12-02 at ab6ce50e): 1784 findings in 181 keys"). M-M2:
      the lane's AFTER JSON (`flm-z4-after.json`, warnings empty, 1784
      findings in 181 keys) holds EIGHT class findings in the zone, all
      the held file's (the SA1019 of task 6 at `querycount_test.go:88`,
      `:94`, `:110`, `:116`, `:131`, `:136`, `:151`, `:155`, named), ZERO
      in the six files touched and in every other file of the zone.
      M-M1, one `just testf` per package (the logs
      `flm-z4-m1-<package>.log`): `just testf '.' ./internal/snapshot`
      `ok` 229.629s (18 tests); `just testf '.' ./internal/query 25m`
      `ok` 821.573s (216 tests, one run, inside the heavy package's
      ceiling); `just build` and `just vet` green on the lane's tree
      (`flm-z4-build.log`, `flm-z4-vet.log`); gofmt clean. M-M4: not
      owed (no assertion restored in Z4). M-M5 (`flm-z4-m5-planted.log`):
      a scratch void directive (the dashed form) planted at
      `internal/query/hiding.go:2` fails `scripts/lint-baseline.sh check`
      in 2 s before the linter runs, naming file and line ("void //nolint
      directive at internal/query/hiding.go:2: the linter list is read
      up to the first //; write //nolint:<linter> // <reason>", then
      "RED: 1 void //nolint directive(s), nothing linted", rc=1);
      removed, the file's sha256 identical before and after
      (`flm-z4-m5-removed.txt`), and the gate green below; the lane
      wrote no directive; `Report.Warnings` empty on every JSON. M-M6:
      `git diff --quiet scripts/lint-baseline.txt` rc=0; the verdict
      line names the copy. THE GATE: `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline-z4.txt
      just lint` rc=0, "lint-baseline: green: 1784 findings in 181 keys,
      none above the baseline
      (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z4.txt,
      2026-12-02)" (`flm-z4-lint-gate.log`); the vocabulary gate "vocab:
      OK" on the lane's tree; no em-dash on an added line (the grep
      over the diff: 0). OUTSIDE THE CLASS, named, not fixed: the
      `GlobalAuth` field's doc (`import.go:123` born, `:107` after)
      lists five of the six global sections, omitting `link_types`: a
      prose omission no linter reports. STOPPED BEFORE THE REVIEW
      (sonnet by mutation is the master's.)
- [x] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). (THE
      MASTER'S NOTE, 2026-12-02 08:45: WAVE 3 STARTS NOW, Z5 first and
      Z6 beside it as the lane budget allows: L2 is the first class on
      both zones; the box free; the born JSON (`flg-R4.json`,
      2026-11-29) is current for these packages except where the
      landings since touched them (the usage view 14241fb0, a server
      test file; lane B's Go sub-zone 4e4773fa in internal/query and
      internal/triage/defects_test.go): each lane reads the born JSON,
      then its OWN JSON, and reconciles; `just lint` at HEAD reads
      GREEN at 1632 findings in 164 keys.) ZONE Z5
      (34 findings, 22 files; the product files first, design 5):
      `internal/triage/defect_issues.go` 7,
      `detector_config.go` 3 (the ST1005 error string: the old text
      grepped in the tests and the web tree, updated with it; M-M7),
      `internal/importfmt/pluginadapt.go` 2, `importfmt.go` (`reasonAttachmentGate`),
      `location.go` (`maxOf`), `parallel.go` (`skip`: a field of a
      result struct, read twice: a decoder's field would be a routed
      knob), `listing.go`, `ziprange.go`;
      `internal/triage/fingerprint_hook.go`, `defects.go`, `fingerprint.go`,
      `fpolicy_read.go`,
      `service.go`, `suggestions_runscope.go`, `breaker.go`
      (`breakerCooldown`),
      `suggestions_lifecycle.go` (`suggestionQuietCount`), `verify.go`
      (`scopesByDefect`); then the test files: `pluginadapt_test.go` 3,
      `ziprange_test.go` (`zeroAt`), `adversarial_test.go`,
      `jshash_boundary_test.go` (SA1019:
      `go/parser.ParseDir` replaced by the walk the deprecation names),
      `fingerprint_hook_test.go` (`release`). ZONE Z6 (3 findings, 3 files;
      the product files first):
      `plugins/examples/defect-automation/config.go`
      (`sortedProjectIDs`: the ci-feedback plugin's own is
      used, this one is not), `plugins/examples/email/render.go:36`
      (SA9003: the empty branch deleted, or given the body its comment
      promises; a promised behaviour missing is BLOCKED with the
      finding), then `plugins/examples/defect-automation/engine_test.go`
      (SA4005). ORACLE: M-M2, M-M1 (`just testf '.' ./internal/triage`,
      `./internal/importfmt/...`, `./plugins/examples/...`), M-M7 for
      the error text, M-M5, M-M6; the evidence diff per key. REVIEW:
      sonnet.

      (HELD BY ANOTHER CHANGE: `internal/triage/defects.go`, one QF1001
      at `:540`, is the anatomy's task 2.B's; the file waits for that
      task to land and is this wave's residue: the sonnet review of
      record, 2026-11-30.)
      (THE Z5 HALF, DONE 2026-12-02, in the clone `$HOME/.tmp-ci/lm5-clone`
      on `design-testorama-allure-architecture`, cut from `14bce69a` (the
      briefed `517d2a62` plus the master's ledger commit, which touched
      `openspec/FOLLOWUPS.md` alone: the Go tree, the baseline and the
      justfile identical); the code at ``ad1b5385``; 23 files, 87 lines added, 179 removed;
      nothing outside Z5 (the list `flm-z5-files-touched.txt`): the
      twenty-two files the task names plus `internal/triage/plugindetector_config_test.go`,
      the one site that matched the ST1005 text (a test file of the zone).
      THE COPY: `$TMPDIR/fix-lint-mechanical-baseline-z5.txt`, under its
      own name because the design's path holds Z2's copy and Z1's, Z3's
      and Z4's sit under their suffixes, each to survive its review. THE
      RECONCILIATION: the born JSON (`flg-R4.json`, 2026-11-29) holds 34
      class findings in Z5's 22 files (`staticcheck` 20, `unused` 10,
      `ineffassign` 4); the lane's own JSON on the cut
      (`flm-z5-before.json`, 08:25, `Report.Warnings` empty, 1632
      findings in 164 keys, the committed file's own total) holds 34 in
      the same 22 files: 34 on the born line, identical in linter and
      text, 0 moved, 0 gone, 0 new (the two lists byte for byte
      identical, `flm-z5-reconciliation.txt`); the zone's six class keys
      read the committed numbers (`internal/importfmt ineffassign 3`,
      `staticcheck 5`, `unused 5`; `internal/triage ineffassign 1`,
      `staticcheck 15`, `unused 5`). THE PRODUCT FILES FIRST (design 5),
      26 findings in 17 files. `internal/triage/defect_issues.go` 7
      (`:353`, `:380`, `:412`, `:414`, `:417`, `:419`, `:436`, every one
      QF1012 "Use fmt.Fprintf(...) instead of
      WriteString(fmt.Sprintf(...))"): `b.WriteString(fmt.Sprintf(...))`
      to `fmt.Fprintf(&b, ...)` on each line, the arguments untouched;
      `strings.Builder` writes through `io.Writer` and never fails, so
      the bytes are the same, and M-M7 pins it: a scratch test (never
      committed, deleted before the AFTER JSON) rendered every arm the
      seven lines serve (the text environment lines, the "and N more"
      case line, the run links with and without a base URL in both
      formats, the history lines, the id fallbacks) into eight bodies
      whose sha256 is IDENTICAL before and after the edit
      (`flm-z5-m7-capture-compare.txt`, the combined `d309f675` on both);
      errcheck's preset excludes the print family, so no errcheck rose.
      `internal/triage/detector_config.go` 3: `:207` ST1005 twice (the
      first letter capitalized, the final punctuation): "The config for
      %s %w. Simplify it or ask the plugin author to." to "the config
      for %s %w. Simplify it or ask the plugin author to" (the sentence
      boundary stays; M-M7: the old spelling grepped over the Go tree,
      the web tree, the docs and `openspec/`: ONE site outside the line,
      `plugindetector_config_test.go:83`, `strings.HasPrefix(err.Error(),
      "The config for plugin:failing-file could not be validated")`,
      updated to the new spelling; the web tree holds none, by the four
      greps: "The config for", "Simplify it or ask", "plugin author
      to", "could not be validated against its schema"); the match is
      live: with the new text and the old assertion the test is RED
      ("the timeout refusal must stand alone and name the type; got: the
      config for plugin:failing-file could not be validated against its
      schema in time. Simplify it or ask the plugin author to",
      `flm-z5-m7-after-with-old-assertion.log`), green after the update.
      `:322` `schemaCache` (unused): deleted with its comment; the
      reading: the Service holds the cache's own two fields (`schemaMu
      sync.Mutex`, `schemas map[string]*jsonschema.Schema`,
      `service.go:53` and `:54`), the type was a first form nothing
      constructs; no build tag on the package's product files; the
      file's one `reflect` use is `DeepEqual` (`:503` after), no lookup
      by name; `sync` lost its only user and the import went.
      `internal/importfmt/pluginadapt.go` 2 (`:220`, `:225`, QF1008
      "could remove embedded field "pluginFormat" from selector"):
      `b.pluginFormat.importStaged(...)` to `b.importStaged(...)`,
      `b.pluginFormat.streamStaged(...)` to `b.streamStaged(...)`: the
      same method on the same embedded value. `internal/importfmt/importfmt.go`
      1 (`:120` `reasonAttachmentGate`, unused): born unused in
      `cfc79b25` (the total-cap lane's warning alone carries a reason,
      `addSkipTotal`; the per-file gate records `{name, size, limit}`
      and narrates nothing, `TestAttachmentGateSkipsAndRecords` pinning
      the record alone; `git log -S` names two commits only, the born
      one and the spec that names it); deleted with its comment line,
      the block collapsed to the one const it had left, its doc comment
      rewritten in the singular. `internal/importfmt/location.go` 1
      (`:413` `maxOf`, unused): no doc comment, no caller in the package
      at birth (`5a89db4d`: `git grep` at that commit shows the
      declaration alone; the tree's other `maxOf` hit is `maxOff`,
      another word); deleted. `internal/importfmt/parallel.go` 1 (`:109`
      `fetchResult.skip`, unused): READ TWICE as the brief asks: a field
      of a RESULT struct (a worker's return value, constructed by
      `fetchFull` and `fetchGated` and handed to the sink), never a
      decoder's (no struct tag, no decoder, no config plane reaches it);
      the history: read at `junit.go:96` and written at `junit.go:135`
      at birth (`2a52c730`), orphaned when the junit format left the
      package for its plugin (`423fbbe9`); no reader or writer in the
      package now; the field deleted with the doc sentence that
      described it (the struct's first sentence kept). Not a routed
      knob: nothing fills it. `internal/importfmt/listing.go` 1 (`:309`,
      ineffassign `full`): the product reading first: `full := name` is
      overwritten by BOTH arms of the if/else with the same expression
      `want + "/" + name`, born so (`5a89db4d`: both arms identical
      since birth), and nothing between reads it; the value the
      function answers per child is unchanged (the child's
      manifest-relative path, a file's entry under `want` carrying the
      prefix too); the store and the two-arm if collapsed to the one
      expression, the reading kept as a comment; not a product fault
      (nothing was meant to be returned, logged or written).
      `internal/importfmt/ziprange.go` 1 (`:420`, QF1011): `var data
      io.Reader = payload` to `data := payload`; `io.LimitReader`'s
      declared return type is `io.Reader`, so the inferred type is the
      same static type and the `flate.NewReader` reassignment compiles
      as before. `internal/triage/fingerprint_hook.go` 1 (`:330`,
      ineffassign `o`): `o := fpOutcomeOK` is overwritten by every arm
      of the switch (`err == nil`, the timeout, the budget, `default`:
      a closed switch); `var o fpOutcome`; not a product fault (the
      `err == nil` arm writes the value the dead store held).
      `internal/triage/defects.go` 1 (`:540`, QF1001): `!(history &&
      occurredAt < d.recurrenceAnchor())` to `!history || occurredAt >=
      d.recurrenceAnchor()`, the reading kept as a comment (in history
      mode an occurrence at or after the anchor reopens, one predating
      it reopens nothing). THE HOLD ON THIS FILE, READ: it was the
      anatomy's task 2.B's ("waits for that task to land and is this
      wave's residue"); 2.B LANDED at `4e4773fa` (2026-12-01, an
      ancestor of the cut) and touched `internal/triage/defects_test.go`
      alone in this package (`defects.go` byte-identical to the born
      tree), so the hold's own condition is met and the finding is paid
      here as the wave's residue; if the master reads the hold as still
      standing, this one line reverts by name. `internal/triage/fingerprint.go`
      1 (`:483`, S1017): `r := raw; if strings.HasSuffix(r, "\r") { r =
      r[:len(r)-1] }` to `r := strings.TrimSuffix(raw, "\r")`: the
      suffix is one byte, the slice of `len-1` is the trim when the
      suffix is present, the unchanged raw line when not.
      `internal/triage/fpolicy_read.go` 1 (`:294`, QF1001): `!((r >= 'a'
      && r <= 'z') || r == '_')` to `(r < 'a' || r > 'z') && r != '_'`:
      the separator class, neither a lowercase letter nor an underscore.
      `internal/triage/service.go` 1 (`:1309`, QF1002): the tagless
      `switch { case aerr == nil: ... default: ... }` to `switch aerr {
      case nil: ... default: ... }`: the same comparison of the
      interface value against nil, the branches unchanged.
      `internal/triage/suggestions_runscope.go` 1 (`:128`, QF1002): the
      tagless switch on `sg.Kind == "fingerprint"`, `"scope"`,
      `"category"` to `switch sg.Kind { case "fingerprint": ... case
      "scope": ... case "category": ... default: continue }`, the
      branches unchanged. `internal/triage/breaker.go` 1 (`:240`,
      `(*Service).breakerCooldown`, unused): its comment claimed "a tiny
      helper for tests" and no test names it (the analysis covers
      tests; `git log -S` names the born commit alone, `ee3cbaf3`);
      deleted with its comment; `time` lost its only user and the
      import went. `internal/triage/suggestions_lifecycle.go` 1 (`:346`
      `suggestionQuietCount`, unused): the registry line's helper ("N
      quiet failures since dismissal"), born unused (`6f655c72`); the
      registry reads the row's `DismissedSeen` itself (the dismiss
      description in `internal/server/openapi.go` names the field);
      deleted with its comment. `internal/triage/verify.go` 1 (`:615`
      `(*Service).scopesByDefect`, unused): used at `8b1b622b`
      (`verify.go:109` and `:130`, the sweep's scope-only batch) and
      orphaned by `9cb4bb65` ("Resolution policies fix: partial
      exercises are NEUTRAL"), which split the sweep into
      `sweepQuietWindow` and `sweepOccurrence`; deleted with its comment
      (38 lines); `strings` keeps three users. THEN THE TEST FILES, 8
      findings in 5 files. `internal/importfmt/pluginadapt_test.go` 3
      (`:72` thrice: ineffassign and SA4006 on `manifest`, SA4017 on
      the `Sprintf`): the first `manifest := fmt.Sprintf(...)`, the one
      with `formats: [%s]` and `strings.TrimPrefix(p.name, "junit")`,
      is overwritten unconditionally by both arms of the if/else that
      follow; deleted, `var manifest string` declared, the two manifests
      kept verbatim (the reading kept as a comment); `strings` keeps
      its other users. `internal/importfmt/ziprange_test.go` 2 (`:344`
      the `zeroAt` type, `:346` its `ReadAt`): the sparse ReaderAt born
      beside `prefixSuffixReader` (`d385de9d`) and never used (the
      tests use the sibling); deleted with its doc comment.
      `internal/importfmt/adversarial_test.go` 1 (`:98`, ineffassign
      `rec`): `rec := &pathRecorder{}` in the `t.Run` closure is
      overwritten by `srv, rec := recordingServer(t, mux)` (a `:=` that
      declares `srv` and assigns `rec` in the same scope); the recorder
      the loop below reads is the server's; the dead store deleted.
      `internal/triage/jshash_boundary_test.go` 1 (`:41`, SA1019):
      `parser.ParseDir` (deprecated since Go 1.25) replaced by the
      directory walk: `os.ReadDir(".")`, every `.go` that is not
      `_test.go` parsed by `parser.ParseFile` one by one, the same
      files ParseDir read under the old filter, the tree's own idiom for
      source scans (`internal/server/env_close_law_test.go:63` to
      `:73`, `it_postgres_rebind_sweep_test.go:389`,
      `internal/triage/customs_kind_test.go:146`); THE DECISION (the
      spec said "the walk the deprecation names"): the module the
      deprecation names, `golang.org/x/tools/go/packages`, is not in
      go.mod (not even indirect), and a dependency added is go.mod and
      go.sum, outside the zone, and `packages.Load` shells out to `go
      list` inside a test; ROUTED as a question if the master wants the
      module instead. `io/fs` and `path/filepath` lost their users and
      the imports went, `os` came; the `t.Errorf` message on the
      re-indented line had its em-dash replaced by a colon (the copy law
      on an added line; no test asserts on it).
      `internal/triage/fingerprint_hook_test.go` 1 (`:149` the
      `hungHook.release` field, unused): a `sync.Mutex` never locked
      (the hook hangs on `<-ctx.Done()`), born so (`06575a92`); deleted;
      `sync` lost its only user and the import went (`sync/atomic`
      stays). THE KEYS, before and after on the copy (the evidence diff
      `flm-z5-evidence.diff`): the six class keys of the zone DROPPED:
      `internal/importfmt ineffassign 3`, `staticcheck 5`, `unused 5`;
      `internal/triage ineffassign 1`, `staticcheck 15`, `unused 5`. TWO
      CROSS-CLASS LINES lowered with the deletion of `scopesByDefect`
      (design 6, their class named): `internal/triage gosec 127` to
      `124` (L5's: three G104 "Errors unhandled" on the dead function's
      three `rows.Close()` calls, `verify.go:638`, `:645`, `:648` on the
      born line) and `internal/triage sqlclosecheck 39` to `38` (the
      resources class's: "Close should use defer" at `:638`). The header
      line `# Regenerated 2026-12-02 at 05f13954: 1632 findings in 164
      keys.` to `# Regenerated 2026-12-02 at 14bce69a: 1594 findings in
      158 keys.` named as the header, never a rise (1594 below the
      1632: the thirty-eight paid); no other key moved: the zone's
      other non-class keys read the same numbers (`internal/importfmt
      errcheck 3`, `gosec 126`; `internal/triage contextcheck 48`,
      `errcheck 5`, `errorlint 24`, `rowserrcheck 9`), and the 377
      non-class findings of the zone's directories are the same 377 (by
      file, linter and text), 41 renumbered by the edits above them
      (`flm-z5-nonclass-renumbering.txt`), 0 new. THE ROUTE: `write` on
      the copy accepted (rc=0, `flm-z5-write.log`: "written:
      /home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z5.txt
      (2026-12-02 at 14bce69a): 1594 findings in 158 keys"), nothing
      risen, no new key. ONE LANE SLIP, NAMED: the first `write` and the
      first gate ran on the WORKTREE's tree, not the clone's (the
      script's own sha line read `96080b22`, the master's ledger commit
      of that minute; 1632 findings; the worktree's status clean before
      and after, nothing written there but the lane's own copy), read
      so and discarded; the copy restored from the committed file (the
      sha256 `d1c5a024` on both) and both re-run with the directory and
      the sha printed inside the run (`flm-z5-write.log`,
      `flm-z5-lint-gate.log`: `/home/tobias/.tmp-ci/lm5-clone`,
      `14bce69a`); the cause not found (the same command form ran in the
      clone before and after). M-M2: the lane's AFTER JSON
      (`flm-z5-after.json`, `Report.Warnings` empty, 1594 findings)
      holds ZERO finding of the five linters in the zone's files; the
      gate's own listing agrees (0 lines). M-M1, one `just testf` per
      touched file, the family named per file and its match count read
      through `go test -list` first (an empty match would print `ok`
      too; `flm-z5-m1-triage-matchcounts.txt`), the logs
      `flm-z5-m1-<file>.log` and the summaries `flm-z5-m1-summary.txt`
      (importfmt) and `flm-z5-m1-summary-triage.txt` (triage), every
      one rc=0 and `ok` under `-race`: `internal/importfmt`:
      `importfmt.go` (`TestAttachmentGate`, 2 tests) ok 1.642s;
      `listing.go` (the manifest, static-host and listing families, 11)
      ok 1.499s; `location.go` (the open-local, file-cap and fetch-bound
      tests, 7) ok 2.423s; `parallel.go` (`TestParallelWalk`,
      `TestOrderedPool`, the budget and total-cap tests, 16) ok 12.454s;
      `pluginadapt.go` (the plugin-format, classify and confidence
      tests, 8) ok 1.642s; `ziprange.go` (`TestZipRange`, the zip
      estimates, 12) ok 1.742s; `pluginadapt_test.go` (the same 8) ok
      1.967s; `ziprange_test.go` (`TestZipRange`, 7) ok 1.988s;
      `adversarial_test.go` (its fifteen, 17 matched with the siblings)
      ok 1.759s; then the whole package `just testf '.' ./internal/importfmt/...`
      ok 128.575s (137 tests). `internal/triage`, each under the 45 m
      ceiling: `defect_issues.go` (the six composer tests) ok 1.414s;
      `detector_config.go` (the policy, schema and plugin-config tests,
      12) ok 161.275s; `fingerprint_hook.go` (the hook health, breaker
      and facts tests, 7) ok 96.009s; `defects.go` (the stamp, reopen
      and backfill tests, 6) ok 50.831s; `fingerprint.go` (the
      surviving-frames and signature tests, 6) ok 1.815s;
      `fpolicy_read.go` (the fingerprint policy, backfill and candidates
      tests, 18) ok 238.129s; `service.go` (`TestBulkConfirmOneMembersPass`)
      ok 7.592s; `suggestions_runscope.go` (the eight run-scope tests) ok
      48.343s; `breaker.go` (the four breaker tests) ok 26.189s;
      `suggestions_lifecycle.go` (the dismiss and quiet-window tests,
      10) ok 62.439s; `verify.go` (the sweep and resolution tests, 16) ok
      89.372s; `jshash_boundary_test.go` (`TestTheSandboxNeverSeesAHash*`,
      2) ok 7.468s; `fingerprint_hook_test.go` (its six) ok 46.318s;
      `plugindetector_config_test.go` (`TestPluginConfig*`, 6, the
      updated ST1005 assertion among them) ok 63.562s. THE HEAVY RUN,
      ONCE, on the final tree: `just testf '.' ./internal/triage 45m`
      ok 2073.854s (367 tests, the wall 2075 s or 34.6 min, the load 1.47 before and 1.31 after, no other test or linter running) (`flm-z5-m1-PKG-triage-all.log`, the load read
      before and after in the log). `just build` green (`flm-z5-build.log`);
      `go vet` on the two packages green (`flm-z5-vet.log`); gofmt
      clean. M-M4: not owed (the zone holds no restored assertion: the
      three test dead stores were all overwritten before any read, the
      one `rec` by the very recorder the loop reads). M-M7: the QF1012
      capture above; the ST1005 text above (one site named, zero
      misses); no ST1013 in the zone. M-M5 (`flm-z5-m5-planted.log`): a
      scratch void directive (the dashed form) planted at
      `internal/triage/verify.go:2` failed `scripts/lint-baseline.sh
      check` before the linter ran, naming file and line ("void //nolint
      directive at internal/triage/verify.go:2: the linter list is read
      up to the first //; write //nolint:<linter> // <reason>", then
      "RED: 1 void //nolint directive(s), nothing linted", rc=1);
      removed, the file's sha256 identical before and after
      (`flm-z5-m5-before.sha`, `flm-z5-m5-after.sha`); the lane wrote no
      directive, and `Report.Warnings` is empty on every JSON. M-M6:
      `git diff --quiet HEAD -- scripts/lint-baseline.txt` rc=0; the
      verdict line names the copy. THE GATE, on the final tree:
      `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline-z5.txt just
      lint` rc=0, "lint-baseline: green: 1594 findings in 158 keys, none
      above the baseline
      (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z5.txt,
      2026-12-02)" (`flm-z5-lint-gate.log`); the vocabulary gate "vocab:
      OK" on the lane's tree; no em-dash on an added line (the grep
      over the diff: 0). THE COMMITS carry the identity the clone
      resolves with; the master lands by pathspec: the twenty-three
      files, then this note. OUTSIDE THE ZONE OR THE CLASS, named, not
      fixed: `internal/triage contextcheck 48` (the context class's);
      the duplicated doc paragraph on `compiledSchema`
      (`detector_config.go`: two "// compiledSchema answers" paragraphs,
      the first still saying "REGISTERED detector", a prose duplication
      no linter reports); `internal/server/routes_plugin.go:1292` (the
      context class's task 6, never touched); `openspec/changes/add-full-server-close/proposal.md:12`
      and `:23` (MD029, another change's file, the pi-lens delta); the
      master's HEAD moving to `96080b22` (the ledger) while the lane
      ran, the cause of the slip above. STOPPED BEFORE THE REVIEW
      (sonnet by mutation is the master's).)

      (THE Z6 HALF, DONE 2026-12-02 09:55, in the clone
      `$HOME/.tmp-ci/lm6-clone` on `design-testorama-allure-architecture`,
      cut from `b95b2657` (the briefed `59284e05` plus the master's ledger
      commit, which touched `openspec/FOLLOWUPS.md` alone: the Go tree, the
      baseline and the justfile identical); the code at `16463a72`; 3
      files, 4 lines added, 21 removed; nothing outside
      `plugins/examples/defect-automation/config.go`,
      `plugins/examples/defect-automation/engine_test.go` and
      `plugins/examples/email/render.go`. THE COPY:
      `$TMPDIR/fix-lint-mechanical-baseline-z6.txt`, under its own name
      because the design's path holds Z2's lane's copy and Z1's, Z3's,
      Z4's and Z5's sit under their suffixes. THE RECONCILIATION: the
      born JSON (`flg-R4.json`, 2026-11-29) holds 3 findings of the five
      linters in Z6's 3 files (`unused` 1, `staticcheck` 2); the lane's
      own JSON on the cut (`flm-z6-before.json`, 09:48,
      `Report.Warnings` empty, 1618 findings in 161 keys, the committed
      file's own numbers) holds 3 in the same 3 files, every one on its
      born line with the same linter and text (`flm-z6-reconciliation.txt`):
      3 on the born line, 0 moved, 0 gone, 0 new; the zone's nine keys
      read the committed file's numbers. THE FIXES BY FILE (the born
      line), the product files first.
      `plugins/examples/defect-automation/config.go:233`
      (`(*settings).sortedProjectIDs`, unused): 3.1(d), DEAD UNDER EVERY
      FLAVOR, deleted with its comment ("renders the override projects
      (error detail)") and the `sort` import that only it used; the
      reading: no build tag in the package, no `reflect` importer, the
      wire dispatching on method strings in `main.go`'s handler and no
      handler reaching it (`.resolve(` at `engine.go:116` and `:316`,
      `.anyRuleOn(` at `main.go:255`, `.sortedProjectIDs(` nowhere in the
      package); born in `7e76e763` with its comment and never a call in
      any historical line (`git log -S`); the name's other holders are
      the ci-feedback plugin's own helper (another package's, used by its
      `config_test.go:141`) and this change's spec.
      `plugins/examples/email/render.go:36` (SA9003, "empty branch"):
      the empty branch DELETED with its comment; NO PROMISED BEHAVIOUR
      IS MISSING, nothing BLOCKED: the comment ("The audience's channel
      address (the To: header).") is a noun phrase naming what the field
      is, not a sentence promising a write; the To: header is written
      where the file's own header says the wire path lives, by
      `buildMessage` (`main.go:259`, from `nt.Recipient`), the recipient
      being required (`main.go:167` refuses the empty one) and validated
      (`main.go:208`) before `renderBody` is ever called (`main.go:214`),
      so the condition held at every render; the header is pinned by
      `TestBuildMessage` (`render_test.go`: "To: to@example.test"),
      green. The comment's knowledge has no doc-comment home: the
      `eventNotification` fields carry none (`main.go:65` to `:72`, a
      mirror of the wire). `plugins/examples/defect-automation/engine_test.go:874`
      (SA4005, "ineffective assignment to field failingClient.failed"):
      the store REMOVED, with the flag it was for and the guard that read
      it, and the type's comment corrected to what the double does; the
      reading: `Transition` has a VALUE receiver, so `f.failed = true`
      wrote the call's own copy and reached no caller; both construction
      sites (`:844` and `:856` at the born line) build the double with
      `failed` at its zero value, so the guard was always taken and EVERY
      call answered the error: the comment's "failing the first
      Transition call" was false before the edit as after it. The test's
      claim does not depend on first against every: the seeded defect is
      `known`, so the delivery makes one hop (known to fixed,
      `engine.go:448`), refused with the 401 (terminal, accepted=false)
      or the 500 (transport). Behaviour byte-identical by the two
      construction sites, and green on both trees (the A/B below). THE
      LANE'S DECISION, recorded: the design's letter says "the
      ineffective field store removed"; the lane took the store WITH the
      flag and guard it left dead in the same double (never true at
      either site) and corrected the sentence beside it (the change's
      pattern: Z3's `finishWith` doc, Z4's `ErrGlobalSectionsDenied`
      doc), rather than leave a guard no call could take under a
      sentence saying so; a pointer receiver would have made the old
      comment true by changing the double's behaviour, which this class
      forbids. THE KEYS, before and after on the copy, three DROPPED:
      `plugins/examples/defect-automation staticcheck 1`,
      `plugins/examples/defect-automation unused 1`,
      `plugins/examples/email staticcheck 1` (`flm-z6-keys-before.txt`
      against `flm-z6-keys-after.txt`). THE EVIDENCE DIFF
      (`flm-z6-evidence.diff`, taken on the committed tree): the three
      dropped lines plus the one header, `# Regenerated 2026-12-02 at
      6ec8df71: 1618 findings in 161 keys.` to `# Regenerated 2026-12-02
      at 16463a72: 1615 findings in 158 keys.`, named as the header,
      never a rise; no other key moved: the zone's non-class keys read
      the same numbers (`ci-feedback errorlint 11, gosec 3`;
      `defect-automation errorlint 8, gosec 4`; `email errorlint 1`;
      `txt-report gosec 1`), and the zone's 28 non-class findings are
      the same 28 (`flm-z6-m-m2.txt`: 20 unmoved, 8 re-numbered by the
      import line removed above them, the G101 at `config.go:23` to
      `:22` and the seven errorlint at `:163` to `:162`, `:169` to
      `:168`, `:175` to `:174`, `:204` to `:203`, `:210` to `:209`,
      `:216` to `:215`, `:222` to `:221`). THE ROUTE: `write` on the copy
      accepted (rc=0, `flm-z6-write.log`: "written:
      /home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z6.txt
      (2026-12-02 at 16463a72): 1615 findings in 158 keys"), nothing
      risen, no new key. M-M2: the lane's AFTER JSON (`flm-z6-after.json`,
      `Report.Warnings` empty, 1615 findings in 158 keys) holds ZERO
      finding of the five linters in the zone's files (3 to 0; every
      linter 31 to 28). M-M1 (`just testf '.' ./plugins/examples/... 20m`,
      green on the first pass, `flm-z6-testf-plugins-examples.log`):
      `plugins/examples/ci-feedback` ok 1.581s (39 tests),
      `plugins/examples/defect-automation` ok 1.022s (33),
      `plugins/examples/email` ok 1.013s (7), `plugins/examples/txt-report`
      ok 1.050s (2); the named tests at the two edited sites
      (`flm-z6-testf-named-MINE.log`):
      `TestTerminalRefusalsRefuseAndTransportRetries` ok 1.011s,
      `TestRender|TestBuildMessage` ok 1.011s; THE HEAD A/B with the
      three files at `b95b2657` and the rest of the tree identical: the
      same two runs ok 1.010s and 1.011s (`flm-z6-testf-named-HEAD.log`),
      the tree restored (`git diff HEAD` empty, `16463a72`); `just build`
      and `just vet` green (`flm-z6-build.log`, `flm-z6-vet.log`); gofmt
      clean. M-M4: not owed (no assertion restored; the zone's one store
      is a test double's copy, not a product question). M-M7: not owed
      (no QF1012, ST1005 or ST1013 in the zone). M-M5
      (`flm-z6-m5-planted.log`): a scratch void directive (the dashed
      form) planted at `plugins/examples/email/render.go:2` failed
      `scripts/lint-baseline.sh check` in 3 s before the linter ran,
      naming file and line ("void //nolint directive at
      plugins/examples/email/render.go:2: the linter list is read up to
      the first //; write //nolint:<linter> // <reason>", then "RED: 1
      void //nolint directive(s), nothing linted", rc=1); removed, the
      file's sha256 identical before and after (`flm-z6-m5-removed.txt`);
      the lane wrote no directive; `Report.Warnings` empty on every JSON.
      M-M6: `git diff --quiet HEAD -- scripts/lint-baseline.txt` rc=0
      (`flm-z6-m-m6.txt`); the verdict line names the copy. THE GATE, on
      the committed tree:
      `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline-z6.txt just
      lint` rc=0, "lint-baseline: green: 1615 findings in 158 keys, none
      above the baseline
      (/home/tobias/.tmp-ci/fix-lint-mechanical-baseline-z6.txt,
      2026-12-02)" (`flm-z6-lint.log`); the vocabulary gate "vocab: OK"
      on the lane's tree (`flm-z6-vocab.log`); no em-dash on an added
      line (the grep over the code diff and this note: 0). THE COMMITS
      carry the identity the environment resolves (the bot, the Z5
      lane's form); this brief, silent on the identity, is named for the
      master's ruling; the master lands by pathspec: the three files,
      then this note. OUTSIDE THE CLASS, named, not fixed: the G101 at
      `config.go:22` (L5's); the tracked 10 MB binary
      `plugins/examples/defect-automation/defect-automation`, the
      justfile's own build output (`justfile:104`) committed with the
      plugin's birth (`7e76e763`). STOPPED BEFORE THE REVIEW (sonnet is
      the master's.)

      (LANDED 2026-12-02, the master: Z5's code ad1b5385 (23 files,
      +87/-179) and Z6's 16463a72 (3 files, +4/-21) applied by pathspec
      from their clones onto f9324896, the Z6 review's nit folded at
      `engine_test.go:842`; the reviews of record APPROVED: Z5
      (`_work/briefs/code-review-lint-mechanical-z5.round1.md`: every
      ruling by mutation, the ST1005 site one across the tree, the
      QF1012 re-render identical on 16 bodies, the whole triage package
      `ok 2613.9s` under its ceiling, the fresh-cache difference the
      two contextcheck keys of the fresh-cache spec's) and Z6
      (`_work/briefs/code-review-lint-mechanical-z6.round1.md`). THE
      BASELINE COMMIT IS DEFERRED to the fresh-cache spec's landing: a
      fresh `write` is refused on the two stale keys it corrects
      upward (R-C2), and a warm reading is not evidence (R-C5); the
      nine keys this wave drops (six in Z5, three in Z6) lower in that
      one write. The committed-tree battery on this landing is owed to
      the next quiet box.)
- [x] 4. WAVE 4, Z7 ALONE (design 4.7; 77 findings, 48 files; the
      STARTED (2026-12-02, the master): Z7 alone, one lane on GLM,
      visible, in its own clone on 9b119110 (mechanical is the first
      class to visit Z7). The lane reads its class findings on a FRESH
      linter cache (the spec fix-lint-gate-fresh-cache: a reused cache
      is not evidence). The report owed at
      `_work/briefs/impl-lint-mechanical-z7.report.md`; the sonnet
      review after the Claude limit lifts (14:10).
      largest zone, one lane; the product files before the test files,
      design 5). THE PRODUCT FILES FIRST (60 findings), the `plainBackend`
      MOVE first (`internal/cli/ui.go:75` to `:104`: the family and its
      comment, 15 findings, into `internal/cli/styled_none.go`, the file
      behind the `nostyle` tag that constructs it; the comment corrected:
      the `nostyle` build alone, since `styled.go:58` to `:64` builds
      `lipglossBackend` for every writer under the default tags; no
      directive written, 3.1(a)); then M-M3: a scratch copy with
      `plainBackend` deleted fails `just build thin`, recorded; the
      lane's tree builds `just build`, `just build thin` and `just build
      srv`, and `just testf '.' ./internal/cli` is green. Then the rest
      of the product files: `internal/plugin/hooks.go` 3,
      `internal/reports/shell.go` 3, `synthesize.go` 3, `internal/live/manager.go`
      3, `internal/tui/render.go` 2, `internal/tui/model.go` 2, the
      directive without a reason in `internal/tui/wire.go:380`
      (`revive`: not enabled, the directive goes), the unused `gosec`
      directive of `internal/tui/termios_unix.go:20` (with
      `internal/commands/discovery.go:77` paid in wave 2), and the
      twenty-nine single-finding product files of design 4.7, among them
      the three product readings: `internal/config/cfgfile/file.go:631`
      (SA4004), `internal/plugin/protocol.go:29` (SA9009: `go generate`
      in a scratch copy, the diff read and recorded),
      `internal/plugin/dispatch.go:122` and `events.go:94` (the `log`
      stores), `internal/ops/gc.go`. THEN THE TEST FILES (13 findings;
      the two held files' 4 are task 6's): `internal/ids/sequencer_pentest_test.go`
      2, `internal/auth/ratelimit_test.go` 2 (QF1009: the two time
      comparisons re-read), `internal/config/cfgfile/file_test.go` 2,
      `cmd/gendocs-cli/main_test.go:65` (its `noctx` half dropped), and
      the seven single-finding test files of design 4.7; NOT
      `internal/db/orgs_stamp_test.go`
      nor `internal/ops/jobs_test.go` (held: task 6). ORACLE: M-M3; the interface doc at `ui.go:41` to `:44` corrected with the move (design 3.1(a))
      recorded (the mutant red, the three
      flavors green, the package's tests green); M-M2 (Z7 by file except
      the two held files; `internal/cli` holds no `unused` finding and
      no directive); M-M1
      (`just testf '.' ./<package>` for each touched package; the tui,
      cli and plugin packages named in the note); M-M5; M-M6; the
      evidence diff per key, its one `# Regenerated` header line named
      as the header, never a rise (design 6). REVIEW: sonnet, by
      mutation over M-M3 and
      M-M5 (the reviewer re-plants both).

      (THE Z7 WAVE, DONE 2026-12-02 15:40, in the clone
      `$HOME/.tmp-ci/lm7-clone` on `design-testorama-allure-architecture`,
      cut from `f586aa15` (the briefed `d353c469` plus one ledger commit,
      `openspec/FOLLOWUPS.md` alone: the Go tree, the baseline and the
      justfile identical); the code at `3e0a9095`.
      44 files, 97 lines added, 227 removed; nothing outside Z7. The
      copy: `$HOME/.tmp-ci/lm7-baseline.txt`; every log under
      `$HOME/.tmp-ci/lm7-logs/`. THE READINGS ARE FRESH (the spec
      fix-lint-gate-fresh-cache, R-C1; its script task not landed, so
      the lane passed `GOLANGCI_LINT_CACHE=$(mktemp -d)` as a command
      prefix to every linter run, its own and the script's, and read
      the load before and after each). THE RECONCILIATION: the born
      JSON (`flg-R4.json`, 2026-11-29) holds 77 class findings in Z7's
      48 files; the lane's own fresh JSON on the cut
      (`$HOME/.tmp-ci/lm7-born.json`, 12:55, 123 s, `Report.Warnings`
      empty, 1626 findings in 161 keys: the fresh-cache spec's own
      reading) holds 77 in the same 48 files, every one on its born line
      with the same linter and text (the two lists byte for byte
      identical, `lm7-z7-born.txt` against `lm7-z7-mine-before.txt`): 77
      on the born line, 0 moved, 0 gone, 0 new. Against the committed
      file that fresh reading differs on two keys alone, the context
      class's (`internal/server contextcheck 1` read 7,
      `internal/triage contextcheck 48` read 50: R-C2's correction, not
      landed). THE RESULT: 70 findings paid (57 product, 13 test), 3
      BLOCKED and routed (below), 4 held (task 6's); the zone's 31
      class keys: 26 DROPPED, 1 LOWERED, 4 standing with their findings
      (the BLOCKED one's and the two held files').

      THE PRODUCT FILES FIRST (60 findings: 57 paid, 3 BLOCKED), the
      move first (task 4's order). (1) THE MOVE (15 `unused`, 3.1(a),
      M-M3): `plainBackend` and its fourteen methods, `ui.go:74` to
      `:104`, cut and pasted into `styled_none.go`, the file behind the
      `nostyle` tag that constructs it (`styled_none.go:12` the type's
      only namer in the tree, grepped; nothing outside `internal/cli`
      names it); `fmt` and `sync` follow the family (`styled_none.go`
      imports `fmt`, `io`, `sync`), `ui.go` keeps both (the interface's
      `spinnerLoop` signature and the plain core). The moved comment
      CORRECTED: the type backs the `nostyle` build alone, this file
      being its only constructor, the default build rendering its plain
      path through `lipglossBackend` (styled.go) with the color profile
      forced to plain, so both paths write the same bytes; its old
      sentence "AND every non-TTY run of the default build" was false
      at HEAD (`styled.go:58` to `:64` builds `lipglossBackend` for
      every writer). The interface's doc (`ui.go:41` to `:46` after
      the edit) CORRECTED with it: the plain family lives in
      `styled_none.go` and answers the `nostyle` build alone; under the
      default tags the backend owns both paths. No directive written
      (the package's one directive is the pre-existing `gosec` one at
      `progressbar_unix.go:28`, L5's). M-M3 (`lm7-m3-mutant-thin.log`):
      in the scratch copy `$HOME/.tmp-ci/lm7-scratch` with the family
      deleted from `styled_none.go`, `just build thin` FAILS rc=1,
      `internal/cli/styled_none.go:16:55: undefined: plainBackend`; the
      reach BEFORE the move, the same deletion on HEAD's two files:
      `just build thin` FAILS rc=1, `styled_none.go:12:55: undefined:
      plainBackend` (`lm7-m3-before-thin.log`). The lane's tree:
      `just build` green (`lm7-build.log`), `just build thin` green
      (8.14 MB, 236 packages, charm/server/db hits 0;
      `lm7-build-thin.log`), `just build srv` green (49.99 MB, 699
      packages; `lm7-build-srv.log`), `just testf '.' ./internal/cli` ok
      1.034s (`lm7-testf-internal_cli.log`), and the same package
      under the flavor that reaches the family, `GOFLAGS=-tags=nostyle
      just testf '.' ./internal/cli` ok 1.032s on the scratch
      (`lm7-cli-nostyle-testf.log`). (2) THE DEAD DECLARATIONS (14
      `unused`, 3.1(d); the grep over every Go file of the tree names
      no holder in any tagged file, the package's files import no
      `reflect`, and the plugin host is no plugin glue), each deleted
      with its comment: `cmd/devtool/delegates.go:19` `planCommon` (born
      `49239b10`, never a reference: the planners take `*commonOpts`);
      `cmd/devtool/exec.go:256` `runNative` (born the same, never a
      call: the non-just runners call `runStream` directly);
      `internal/auth/middleware.go:1050` `hexVal` (no doc comment; born
      `297a38f7` with no caller in `auth`; the `hexVal` of
      `internal/tui/wash.go:73` is the tui's own);
      `internal/config/manager.go:327` `bootCriticalKeys` (born
      `297a38f7`, never a reference: `freezeBoot` names the six fields
      themselves); `internal/live/manager.go:129` `.lifecycle` and
      `:130` `.seen` (fields of `activityState`, no tag, no decoder:
      never set, never read) and `:436` `evt` (a local alias of
      `outboxEvt`, never used, the line deleted); the `activity` map
      that held the `activityState` values went with its type and its
      initializer line (`:147`, `:172`): born `86a46be4` and never
      read or written after `New` in any historical line
      (`git log -S'm.activity'` is empty), the live rate cap being
      `actSilent` and `activityEvery` (THE LANE'S DECISION, recorded:
      the design names the two fields; an empty struct's map read by
      nothing is a shape no reader understands, so the map, the type
      and the initializer line went with them; a deletion, proven by
      the package's build and tests); `internal/ops/retention.go:226`
      `ruleAction.matched` (born `83812a75`, never set: the literal at
      `:234` sets `keep` and `ttlDays`, the unmatched answer being the
      nil return; no tag); `internal/reports/synthesize.go:803`
      `suiteGroupChain` (born `04e507be`, never a reference; the live
      `suitePath` spells its three labels itself) and `:1514`
      `convertSteps` (born `04e507be`, its last caller gone at
      `4589d23e`; deleted with its doc, and the one sentence naming it
      in `convStageList`'s doc, `:1705`, now reads `convStepList`, the
      function the stages and the steps share); `internal/tui/keys.go:60`
      `isBack` (born `0828ebe9` with one caller, removed at
      `7860cd63`); `internal/tui/steps.go:177` `toggleAt` (born
      `0828ebe9`, never a call: the keyboard path toggles at the
      cursor); `internal/tui/model.go:416` `frameGeom.paneH` (born
      `0828ebe9`, never set nor read; the literal at `render.go:37` is
      keyed) and `:1778` `(*Model).applySearch` (born `0828ebe9`, never
      a call: `handleSearchKey`, `view.go:714` and `:720`, writes the
      two lines itself; deleted with its doc). (3) THE DIRECTIVES (2
      `nolintlint`, 3.5): `internal/tui/wire.go:380` `//nolint:revive`
      (no reason, and `revive` is not enabled in `.golangci.yml`: it
      suppresses nothing; the directive deleted, the line kept);
      `internal/tui/termios_unix.go:20` the `gosec` directive on the
      `ioctl` signature line (unused for gosec; the file's one gosec
      finding sits on `:21` under its own directive, which stays): the
      directive deleted, and the lane's AFTER JSON holds no gosec
      finding on `:20` or its neighbour (`lm7-after.json`), so none
      moved. (4) THE QUICKFIXES BY HAND (24 `staticcheck` in the
      product files, 3.3; the linter's sentence kept): QF1001 (De
      Morgan, 12 product sites), the condition rewritten so the first
      offending byte or the refusal is read directly:
      `internal/auth/oidc.go:320` `u.Scheme != "https" && (u.Scheme !=
      "http" || !loopback)` (a non-https scheme is refused unless it is
      http on a loopback host); `internal/auth/scope.go:44`,
      `internal/model/milestones.go:187`, `internal/model/model.go:285`,
      `internal/model/proptypes.go:312`, `internal/plugin/token.go:138`
      and `internal/config/settings.go:93` (the character-class
      negations: `c != '-' && c != '_' && (c < 'a' || c > 'z') && ...`,
      each char class the same set); `internal/cli/progressbar.go:93`
      `v != "" && (k != "CI" || !strings.EqualFold(v, "false"))`;
      `internal/ingest/service.go:383` `(c < '0' || c > '9') && (c <
      'a' || c > 'f')` (the sha256 alphabet's lowercase half);
      `internal/notify/validate.go:30` `(kind != "user" && kind !=
      "group" && kind != "project") || rest == ""`;
      `internal/orgs/settings.go:96` `value != "" &&
      !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value,
      "https://")`; `internal/tui/view.go:1493` `(m.view !=
      viewRunDetail || m.detail == nil || (!m.detail.grouped &&
      !m.detail.picker))`, both levels pushed (the inner `!(a || b)`
      would read as the next finding). QF1002 (tagged switch, 2):
      `internal/metrics/query.go:744` `switch err { case nil: ... case
      sql.ErrNoRows: ... default: ... }`, the branches unchanged;
      `internal/tui/api.go:344` `switch c := s[i]; c {` with `case
      '[':`, `case ']':`, `case 'P', 'X', '^', '_':`, the branches
      unchanged (the three case comments' dashes replaced by colons:
      the copy law on a changed line). QF1012 (3): `internal/reports/shell.go:151`,
      `:154`, `:160` `fmt.Fprintf(&b, ...)` for
      `b.WriteString(fmt.Sprintf(...))` (M-M7: the shell family green,
      `TestShellInlineOptionsNoScriptBreakout`, `TestShellBenignShapeUnchanged`
      among them, the bytes identical by the linter's definition). S1011
      (3): `internal/tui/render.go:896` `lines = append(lines,
      r.tree.render(m, w, treeH, r.scroll)...)`, `:1775` `out =
      append(out, s.pairs...)`, and `internal/reports/synthesize.go:1373`
      `bodySteps = append(bodySteps, attachments...)`; S1016 (3): `internal/plugin/hooks.go:159`,
      `:179`, `:199` `IssuePrefill(out)`, `RequestResponse(out)`,
      `EventDeliverResult(out)` for the field-by-field literals (the
      wire types `issuePrefillResult`, `requestEventResult`,
      `eventDeliverResult` mirror the host types field for field and
      tag for tag, `protocol.go:419` to `:525`, and each literal copied
      every field: the conversion is the same value; it stays legal
      while they stay identical, which is the point of the mirror);
      S1017 (1): `internal/tui/highlight.go:165` `t =
      strings.TrimPrefix(t, "- ")` for the guarded `t = t[2:]` (the
      prefix is two ASCII bytes). (5) THE DEAD STORE (1 `ineffassign`,
      R-LM-3): `internal/ops/gc.go:367` `ttlDays := -1` to `var
      ttlDays int`: every path to the read either assigns it (the rule
      hit, the large branch, the default) or `continue`s (the exempt
      hit), so the `-1` was never read, truly overwritten, removed.
      (6) SA9009: `internal/plugin/protocol.go:29` the prose line
      `// go:generate renders ...` reworded to `// The go:generate
      directive renders ...` (never closing the space, the sonnet
      ruling): `go generate -x ./internal/plugin/` in the scratch runs
      ONE command (`go run ./gendocs -root ../..`), rc=0, and its diff
      is empty (the status before and after identical;
      `lm7-generate.log`, `lm7-generate-x.log`). (7) BLOCKED, ROUTED,
      NOT FIXED (3 findings; each read as a product question, the
      proposal's law): `internal/config/cfgfile/file.go:631` SA4004
      ("the surrounding loop is unconditionally terminated"): the
      `for _, k := range md.Undecoded()` loop of `validateConfigFile`
      ends at its first turn, both of its branches returning an error
      naming the current key (with a suggestion, else the known
      sections); the reading FOR the intent: the function is a chain
      of first-error returns (the secrets loop above it returns at the
      first secret the same way), every path names the key it holds,
      and no test pins two unknown keys in one file
      (`file_test.go:227` to `:230`, one each); the reading AGAINST:
      nothing in the doc says the first unknown key alone is reported,
      and a user with three typos sees one at a time; the two rulings,
      for the owner: (a) the early end is the intent: the loop is
      written as the single pass it is (`if undecoded :=
      md.Undecoded(); len(undecoded) > 0 { got := undecoded[0].String()
      ... }`), behaviour-preserving, this class's fix in a fix round;
      (b) every unknown key was meant to be reported: a behaviour
      change, the product ledger's (item 8). The key
      `internal/config/cfgfile staticcheck 1` stands until ruled.
      `internal/plugin/dispatch.go:122` and `events.go:94` SA4006
      ("this value of log is never used"): `NewTransformDispatcher` and
      `NewEventDispatcher` take `log *slog.Logger` ("log may be nil
      (host logger)"), fall back to `h.log` when it is nil, and then
      build the struct with `log: slog.Default()`, so the parameter
      and the fallback are never read (born so at `4017b626`; the same
      commit `664812e2` for the events dispatcher); the production
      caller passes the server's logger (`routes_plugin.go:417`,
      `s.log`), which the dispatcher ignores: its two dead-letter
      warnings (`dispatch.go:328`, `events.go:262`) go through
      `slog.Default()` (the bridge the binaries install,
      `cmd/testorama/main.go:265`), not through the logger it was
      given. A value that was meant to be written (into the struct)
      and is not: BLOCKED. The two rulings, for the owner: (a) the
      dispatcher carries the logger it is given (`if log == nil { log
      = slog.Default() }` around the host fallback, then `log: log`):
      a behaviour change in which handler and attributes those
      warnings carry, the product ledger's; (b) `slog.Default()` is
      the intent: the parameter, its doc sentence and the fallback go
      (fifteen call sites pass `nil` or `s.log`). The key
      `internal/plugin staticcheck` reads 2 until ruled. M-M4: not
      owed in Z7 (no assertion restored: the one test dead store
      below was dropped, its value re-stored before any read).

      THEN THE TEST FILES (13 paid of 17; the held 4 are task 6's):
      `internal/ids/sequencer_pentest_test.go:43` (`ineffassign` and
      SA4006 on `lastMS`, one edit): the first store deleted and the
      second (`:60` after the edit) made the declaration (`lastMS, _,
      _ := decode(...)`), the same id decoded twice, the first value
      never read (R-LM-3: truly overwritten, dropped; no status, no
      assertion at stake); `internal/auth/ratelimit_test.go:161` and
      `:162` QF1009 (inside `TestIPRateLimiterBoundedCardinality`):
      `l2.lastSweep.Equal(swept)` on the `if` line and
      `!l2.lastSweep.Equal(swept)` as the Fatalf's `moved` argument,
      for the two `==` comparisons (the sweep's presence compared by
      the instant, the truthier comparison); THE LANE'S DECISION,
      recorded: the third comparison of the same pair, `:154`'s
      `l2.lastSweep != swept`, unflagged (the linter reads `==` only),
      rewritten the same way (`!l2.lastSweep.Equal(swept)`) so the
      test compares one pair one way; `just testf '.' ./internal/auth`
      green below);
      `internal/config/cfgfile/file_test.go:18` `useConfigFile` and
      `:35` `fullFile` (born `983edcc8` in package `config`'s file
      with their callers; copied into the new package `cfgfile` at
      `a48e492f` while the callers stayed in `internal/config`
      (`file_test.go:24`, `:41`, that package's own live copies): no
      caller ever in `cfgfile`; both deleted with their comments,
      `fullFile` a forty-two-line fixture); `cmd/gendocs-cli/main_test.go:65` the `gosec,noctx`
      multi-liner reduced to its `gosec` half with the G204 part of
      its reason (`//nolint:gosec // G204: the suite's own build of
      ./cmd/testorama (the _docs-cli recipe's command) into the
      directory TestMain records; never a path from elsewhere`), the
      `noctx` half and its context clause dropped (R-L3);
      `internal/cli/progressbar_test.go:159` S1030 `buf.Bytes()`;
      `internal/mcp/hosted_test.go:95` ST1013
      `http.StatusText(http.StatusBadGateway)` (the flagged literal,
      the argument; `ae.Status` is an `int` field and its `502`
      comparison stays; M-M7: the same 502 on the wire);
      `internal/model/ids_test.go:120` QF1001 `if a >= later` for
      `if !(a < later)` (the linter's comparison form; the same
      assertion: the ids sort by their timestamp);
      `internal/notify/router_test.go:95` S1001 `copy(out, a.rows)`;
      `internal/offline/export_breakout_test.go:28` S1039 the raw
      string without `fmt.Sprintf` (no verbs, no arguments; the
      `fmt` import only it used deleted with it);
      `internal/reports/conformance_attachments_test.go:377`
      `contextsOf` (born `3a41ba98` with one caller, removed at
      `64a1dd39`; no doc comment). NOT TOUCHED, the held files:
      `internal/db/orgs_stamp_test.go:649` (the `err` pair) and
      `internal/ops/jobs_test.go:276`, `:278` (the two `errcheck`
      directives): task 6's.

      THE KEYS, before and after (the committed file's key lines
      against two fresh readings of `3e0a9095`, which agree on every
      line but one: the lane's AFTER JSON, `lm7-evidence-afterjson.diff`,
      and the script's own `write` in born mode on a scratch route,
      `$HOME/.tmp-ci/lm7-born-mode.txt`, absent, every key written and
      none compared, R-C2's procedure; `lm7-evidence.diff`). DROPPED,
      26: `cmd/devtool unused 2`; `cmd/gendocs-cli nolintlint 1`;
      `internal/auth staticcheck 4`, `unused 1`; `internal/cli
      staticcheck 2`, `unused 15`; `internal/config staticcheck 1`,
      `unused 1`; `internal/config/cfgfile unused 2`; `internal/ids
      ineffassign 1`, `staticcheck 1`; `internal/ingest staticcheck 1`;
      `internal/live unused 3`; `internal/mcp staticcheck 1`;
      `internal/metrics staticcheck 1`; `internal/model staticcheck 4`;
      `internal/notify staticcheck 2`; `internal/offline staticcheck 1`;
      `internal/ops ineffassign 1`, `unused 1`; `internal/orgs
      staticcheck 1`; `internal/reports staticcheck 4`, `unused 3`;
      `internal/tui nolintlint 2`, `staticcheck 5`, `unused 4`.
      LOWERED, 1: `internal/plugin staticcheck 7` to `2` (the two
      BLOCKED `log` stores). STANDING, 4, their findings named above:
      `internal/config/cfgfile staticcheck 1`; `internal/db
      ineffassign 1`, `staticcheck 1`; `internal/ops nolintlint 2`.
      No other key moved: the 873 non-class findings of Z7's files are
      the same 873 by file, linter and text (the 95 in the 44 touched
      files: 79 on their line, 16 re-numbered by the edits above them,
      0 new, 0 gone; `lm7-nonclass-renumber.txt`), and every key
      outside the zone reads the committed number but the two the
      fresh cache names: `internal/server contextcheck 1` read 7 and
      `internal/triage contextcheck 48` read 50 (the context class's
      eight residue findings, the fresh-cache spec's R-C2 and R-C3;
      present in the lane's born reading too), and in ONE of the three
      fresh runs `internal/ingest gosec 68` read 105 (the G701
      variance, R-C4: the gosec class's and the master's experiment;
      the other two runs read 68). THE TOTAL: 1626 findings in 161
      keys at the cut, 1556 in 135 on the committed tree (the
      born-mode file reads 1593 in 135: the G701 outlier's 37).
      THE ROUTE, AND ITS REFUSAL (named, not worked around): `write`
      on the copy (`lm7-write.log`), read on a fresh private cache,
      REFUSED: "RED: internal/server contextcheck: counted 7, recorded
      1", "RED: internal/triage contextcheck: counted 50, recorded
      48", "write: refused, 2 key(s) would rise; nothing written". The
      rise is the context class's, present in every fresh reading and
      all in files outside this zone, and the script refuses any rise;
      the copy therefore still equals the committed file (sha256
      `32b65ac1`, `lm7-copy-origin.txt`) and could not be lowered by
      the tool; no count was moved by hand (R-C5: the master's `write`
      at landing meets the same rise until the fresh-cache change's
      task 2 lands). The evidence above is the script's own born-mode
      reading and the lane's JSON, never an edit. THE GATE:
      `GOLANGCI_LINT_CACHE=<fresh> LINT_BASELINE=$HOME/.tmp-ci/lm7-baseline.txt
      just lint` rc=1 (`lm7-lint-gate-text.log`, the verdict lines
      `lm7-lint-gate-verdict.txt`): "RED: internal/server contextcheck:
      counted 7, recorded 1" and "RED: internal/triage contextcheck:
      counted 50, recorded 48" (the context class's), then the 27
      fell-without-lowering lines that ARE this lane's lowering, each
      with both numbers (26 keys "counted 0, recorded N" and
      `internal/plugin staticcheck: counted 2, recorded 7`), and "29
      key(s) above the baseline (/home/tobias/.tmp-ci/lm7-baseline.txt,
      2026-12-02)": the rule working as design 6 says, no thirtieth
      line, so no other key moved; `internal/ingest gosec` read 68 in
      this run. M-M2: the AFTER JSON (`$HOME/.tmp-ci/lm7-after.json`,
      `Report.Warnings` empty, 1556 findings in 135 keys) holds 7
      class findings in the zone and no more (`lm7-z7-after.txt`): the
      3 BLOCKED (`cfgfile/file.go:631`, `plugin/dispatch.go:122`,
      `plugin/events.go:94`) and the 4 held; ZERO in the other 45
      files of the zone; `internal/cli` holds no `unused` finding.
      M-M1 (`just testf`, one run per touched package, the tree
      `3e0a9095`, every run green on the first pass, the logs
      `lm7-testf-<package>.log` and the summary
      `lm7-testf-summary.txt`; the box shared, the load 3 to 37 over
      the two hours): `./cmd/devtool` ok 1.063s; `./internal/cli` ok
      1.034s; `./internal/config` ok 248.5s; `./internal/config/cfgfile`
      ok 1.045s; `./internal/ids` ok 1.139s; `./internal/live` ok
      604.3s; `./internal/mcp` ok 2.253s; `./internal/metrics` ok
      442.0s; `./internal/model` ok 1.057s; `./internal/notify` ok
      286.1s; `./internal/offline` ok 123.8s; `./internal/orgs` ok
      378.8s; `./internal/plugin` ok 192.0s; `./internal/reports` ok
      157.7s; `./internal/tui` ok 14.5s; `./cmd/gendocs-cli` ok 6.364s
      (the suite builds the fat binary itself); the three heavy rows of
      `scripts/test-heavy.txt` each alone under its own ceiling:
      `just testf '.' ./internal/auth 25m` ok 1390.4s on the
      RE-RUN (the first run hit the ceiling at load 3 to 37, red by
      the timeout alone: the alarm fired inside `TestUserCRUD`'s
      bcrypt under `-race`, no test red, `lm7-testf-internal_auth.log`;
      the heavy list's own reading for the package is 13.9 min alone on
      a quiet box, green in the quiet run alone of its eleven,
      `scripts/test-heavy.txt:83` to `:90`; the re-run began at load
      1.3 and read 10.1 after another lane's spike to 18.6 in between,
      `lm7-testf-internal_auth.rerun.log`);
      `just testf '.' ./internal/ingest 25m` ok 1356.4s (22.6 min,
      the load 3.7 before and 8.6 after);
      `just testf '.' ./internal/ops 25m` ok 1263.1s (21.0
      min, the load 5.2 before and 8.7 after). `just build`
      green (`lm7-build.log`), `just vet` green (`lm7-vet.log`),
      gofmt clean over the tracked Go files (`lm7-gofmt.log`). M-M5
      (`lm7-m5-planted.log`, `lm7-m5-removed.txt`): a scratch void
      directive (the dashed form) planted at `internal/tui/keys.go:2`
      of the scratch copy failed `scripts/lint-baseline.sh check`
      before the linter ran, naming file and line ("void //nolint
      directive at internal/tui/keys.go:2: the linter list is read up
      to the first //; write //nolint:<linter> // <reason>", then
      "RED: 1 void //nolint directive(s), nothing linted", rc=1);
      removed, the file's sha256 identical before and after
      (`7cf2d872`); the lane wrote one directive's half and it parses
      (`Report.Warnings` empty on every JSON). ONE LANE SLIP, NAMED:
      the scratch copy was cut before the code commit, so the
      `git checkout` that removed the plant restored `f586aa15`'s
      `keys.go` (the sha256 mismatch showed it); the file was copied
      back from the clone and verified byte-identical to the committed
      version; the clone itself was never planted in. M-M6:
      `scripts/lint-baseline.txt` untouched (`git diff --quiet HEAD --
      scripts/lint-baseline.txt` rc=0); the verdict line names the
      copy. The vocabulary gate "vocab: OK" on the lane's tree, 3034
      files (`lm7-vocab.log`); no em-dash on an added line (the grep
      over the diff: 0; the three case comments of `tui/api.go`
      rewritten with colons); `npx --no-install openspec validate
      fix-lint-mechanical --strict` ends `Change 'fix-lint-mechanical' is
      valid`, with this note in the file (`lm7-validate.log`). THE COMMITS carry
      the identity the clone resolves with the author variables unset,
      as the brief said (the Z1 and Z3 lanes' form); the master lands
      by pathspec: the forty-four files, then this note. OUTSIDE THE
      ZONE OR THE CLASS, NAMED, NOT FIXED: the orphaned doc comment in
      `internal/config/cfgfile/file_test.go` (`:26` to `:28` after the
      edit: "TestConfigFilePrecedence pins ...", the test itself in
      package `config`, `internal/config/file_test.go:88`), prose no
      linter reports; `internal/tui/termios_unix.go:16` to `:18`, a
      comment carrying an em-dash (prose, unchanged); the pre-existing
      `//nolint:revive // explicit empty array (CLI parity)` at
      `internal/reports/shell.go:115`, with its reason and no finding
      of this class; `scripts/lint-baseline.sh` not yet reading its
      own private cache (the fresh-cache change's task 1, the lane's
      prefix standing in); the two context keys and the G701 variance
      (above). STOPPED BEFORE THE REVIEW (sonnet by mutation is the
      master's; the reviewer re-plants M-M3 and M-M5.))

      (LANDED 2026-12-02, the master: the code 3e0a9095 applied by pathspec
      onto 5bf61b23; the review of record
      `_work/briefs/code-review-lint-mechanical-z7.round1.md` APPROVED:
      the move's two mutants reproduced, five dead declarations proven
      across every .go file regardless of tag, the De Morgan rewrites
      exact by an exhaustive old-versus-new scratch test, the three
      refused keys none of Z7's. THE MASTER'S LEDGER CORRECTED on the
      reviewer's N1: the `isBack` family was PAID and proven, not
      blocked; the blocked findings are the two rulings Q-M1 and Q-M2,
      the owner's. N2 routed: the `oidc.go:320`, `scope.go:44` and
      `reports/shell.go` rewrites are pinned by no test (the gap
      predates the lane). THE BASELINE COMMIT IS DEFERRED to the
      fresh-cache landing, with wave 3's.)
- [x] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (zone C,
      the master alone). The wave's code lands by strict pathspec; on
      the committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing but the `# Regenerated` header
      line, whose day and sha are the landing's; a line of another
      class lowered
      by a cross-class edit quoted with its class named), and lands the
      file as its own commit; then the committed-tree battery, whose
      lint leg reads green with the lowered file. ORACLE: the battery's
      log shows `lint-baseline: green` with the lowered total; `git log`
      shows the code commit and the file commit consecutive; the file's
      diff is lowered counts and dropped keys only; the vocabulary gate
      on the committed tree; no em-dash on an added line (a grep over
      the diff, zero).
      (DONE FOR WAVE 1, 2026-12-01: the code at 2638c98c (Z1's ten
      product files and Z2's thirty-one test files by strict pathspec,
      with two web-tree doc pointers that named the deleted
      uiBaseCSPWith corrected in the same commit, the sonnet Z1
      review's one non-blocking item), THE FILE at f22387de,
      consecutive: `internal/server ineffassign 53`, `staticcheck
      66`, `unused 12` and `govet 2` DROPPED (zero), nothing risen, no
      new key, 193 keys to 189, 2472 findings to 2339; `just lint` on
      the committed tree GREEN. THE REVIEWS OF RECORD: the sonnet Z2
      review (2607f869) APPROVED, the ten restored dead stores each
      proven under a 500, the three reds ruled not Z2's, one harness
      finding routed (the shared cleanup's ts.Close() blocking on an
      open SSE connection); the sonnet Z1 review (63b809c6) APPROVED,
      sameOrigin already dead and the live lanes stricter, the
      equivalence rewrites proven by a scratch test. The master's
      verification before the commit: the build, gofmt, vet, the OIDC
      and settings families green under race, the vocabulary gate (a
      repair of two ledger lines of the master's own, 8cfccfd2),
      validate.)
      (DONE FOR WAVE 2, 2026-12-02: the code at dff33d9c (Z3's fifteen
      files under cmd/testorama and internal/commands, Z4's six under
      internal/query and internal/snapshot, the two notes, this
      directory; the vocabulary gate 0, no em dash on an added line),
      THE FILE at 6cefdf12, consecutive: cmd/testorama nolintlint 31
      and staticcheck 12, internal/commands nolintlint 1, staticcheck
      1 and unused 4, internal/commands/full unused 3, internal/query
      unused 8 and internal/snapshot unused 1 DROPPED; internal/query
      staticcheck 11 LOWERED to 8 (the held querycount file's, task
      6's); nothing risen, 183 keys to 175, 1796 findings to 1732;
      `just lint` on the committed tree GREEN. THE REVIEWS OF RECORD:
      the sonnet Z3 review (26fc2d05) APPROVED, every deletion proven
      unused, the ten merges identical by script, M-M5 planted and
      refused; the sonnet Z4 review (61b348e1) APPROVED, the
      globalSections gate proven live by a mutant (the deny condition
      turned off: TestGlobalSectionsDeniedWithoutAuthorization and
      TestHostileSnapshotCorpus red), the rewrites equivalent on every
      byte, internal/query green under its 25 m ceiling (742 s). The
      master's verification before the commit: the build, gofmt, vet,
      the snapshot import and security tests green (98 s), the two
      commands packages green.)

- [x] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s

      Q-M1 RULED BY THE OWNER (2026-12-03, "Yes" to proposal 2):
      `config/cfgfile/file.go:631`'s `md.Undecoded()` loop is written as
      THE SINGLE PASS it behaves as (early end intended: no behaviour
      change), with a two-unknown-key test pinning that only the first
      is reported; "report every unknown key" is a product item on the
      ledger, not this class's. The fix round is this task's first item.

      (Q-M1 FIXED 2026-12-04, the fix round, in the clone
      `$HOME/.tmp-ci/qm1-clone` cut from `e16d2523`: the pin at
      `da19246d`, the rewrite at `f8f4a64a`, the bot's identity (the
      environment's GIT_* kept); the worktree never touched.) THE PIN
      FIRST, on the before tree (`file.go` as `e16d2523` carries it):
      `TestConfigFileUnknownKeyFirstOnly`,
      `internal/config/cfgfile/file_test.go:204`, two fixtures, each
      with the first unknown key sorting AFTER the second, so the pin
      reads the document's order and never a sorted one: sections
      (`[sever]`, then `[jbos]`: the error carries `unknown key
      "sever"` and `did you mean "server"?`, never `jbos`) and
      top-level leaves (`zonk`, then `alpha`: `unknown key "zonk"` and
      the known-sections list, never `alpha`); GREEN on the before
      tree (`just dev test '.' ./internal/config/cfgfile`:
      `ok ... 1.061s`, `$HOME/.tmp-ci/qm1-logs/pin-before.log`). THE
      REWRITE (`f8f4a64a`, +11/-2, `qm1-logs/rewrite.diff`): `for _, k
      := range md.Undecoded() {` and `got := k.String()` became `if
      undecoded := md.Undecoded(); len(undecoded) > 0 {` and `got :=
      undecoded[0].String()`; the two error returns unchanged byte
      for byte; no directive written (the finding is GONE: no SA4004
      in either lint run); the comment above says why the early end
      is the intent (a chain of first-error returns, a file fixed one
      typo at a time; every unknown key is a product item on the
      ledger, `openspec/FOLLOWUPS.md`'s Q-M1 line). GREEN again: `ok
      ... 1.047s` (`qm1-logs/pin-after.log`). THE PIN'S TEETH, three
      mutants planted on `f8f4a64a` by `qm1-logs/plant.py`, each
      restored byte-identical to its blob (sha256 `5713cb28...`;
      `qm1-logs/mutants.txt`): every unknown key joined (`unknown key
      "sever, sever.addr, jbos, jbos.sweep_interval"`), the last key
      (`"jbos.sweep_interval"`, `"alpha"`), sorted then first
      (`"jbos"`, `"alpha"`): both subtests red under each
      (`qm1-logs/mutant-{all,last,sorted}.log`). THE GATES, in order:
      `just vet` (`go vet ./...`) exit 0 (`qm1-logs/vet.log`; the
      direct call ran slotted under `/tmp`, outside the justfile's
      `$HOME/.tmp-ci` pool: named); gofmt 0 files
      (`qm1-logs/gofmt.log`); the copy `$HOME/.tmp-ci/qm1-baseline.txt`
      born a byte-identical copy of the committed file (sha256
      `63b8e502...`, `qm1-logs/copy-origin.txt`), `write` at `f8f4a64a`
      refusing nothing: "written ... (2026-12-04 at f8f4a64a): 404
      findings in 45 keys" (`qm1-logs/write.log`); THE EVIDENCE, the
      copy's diff against the committed file: `internal/config/cfgfile
      staticcheck 1` DROPPED, the header's `405 findings in 46 keys`
      to `404 in 45`, every other key line identical, no cross-class
      line (`qm1-logs/baseline-diff.log`); `LINT_BASELINE=<the copy>
      just dev lint` ONCE: `lint-baseline: green: 404 findings in 45
      keys, none above the baseline` (`qm1-logs/lint.log`); the
      vocabulary gate "vocab: OK" with this note in the file
      (`qm1-logs/vocab.log`), 0 em-dashes on the added lines and no
      hit of the gate's word either (`qm1-logs/diff-greps.log`);
      `npx --no-install openspec validate fix-lint-mechanical
      --strict` valid (`qm1-logs/openspec.log`). M-M6: the committed
      file untouched from the cut (`git diff --quiet e16d2523 HEAD --
      scripts/lint-baseline.txt` rc=0, `qm1-logs/m-m6.txt`). A LANE
      SLIP, named: the first planting of the three mutants wrote
      literal escapes into the file (three build failures, not
      readings), redone from the script, each restore verified; the
      vocabulary gate's first reading was red on this note itself (it
      quoted the banned word), reworded before the commit. THE
      MASTER'S LOWERING: the one key drops, nothing else moves. The
      report: `_work/briefs/fix-lint-mechanical-qm1.report.md`. A GLM
      review follows (routine, ruling 1).)
      lanes have landed, its design 10's rule): `internal/query/querycount_test.go`
      (8 SA1019: the counting driver wrapper implements the `Context`
      variants beside the legacy ones, and a test that the counters
      move under both paths, M-M1 and a scratch mutant that disables one
      path), `internal/db/orgs_stamp_test.go` (1 `ineffassign`, 1
      `staticcheck`: the dead store read per R-LM-3) and
      `internal/ops/jobs_test.go` (2 `nolintlint`: the two `errcheck`
      directives at `:276` and `:278` get their reason or go; the
      errcheck finding each suppressed, if any, is L3's and is named in
      the note for that lane). The master
      schedules this task when the holder's lane on each file has
      landed; if a file was never held when its wave ran, its findings
      were paid there and this task records it. ORACLE: M-M2 for the
      three files; M-M1 (`just testf '.' ./internal/query`, the db and
      ops tests named in the note); the evidence diff; the master's
      lowering as in task 5. REVIEW: sonnet.
      (TAKEN 2026-12-04, the lane impl-lint-held-files, the clone
      `$HOME/.tmp-ci/lint-held-clone`, the commit after the resource
      class's on `9e11e387`; the worktree and the baseline file never
      touched. THE READING, fresh and private
      (`lint-held-logs/reading-before.json`, the same 39 in 14 keys):
      this class's 10 findings in 3 keys, `internal/db ineffassign 1`,
      `internal/db staticcheck 1`, `internal/query staticcheck 8`, in
      the two files the task names (`internal/ops/jobs_test.go` carries
      none at `ec6495d2`: its two directives were paid before this
      task; no `nolintlint` key stands).
      `internal/db/orgs_stamp_test.go` :649 (:661 after the resource
      commit's lines), `ineffassign` and `SA4006` on the one store,
      read per R-LM-3: `provider, err := goose.NewProvider(...)` in
      `TestMigrationUpDownUpCycle`, the error never read while the
      next statement dereferences the provider; the store was MEANT to
      be read: the assertion is RESTORED (`if err != nil {
      t.Fatalf("goose provider: %v", err) }`), the test STRONGER (a
      provider the constructor refuses now fails by name, where the
      first `DownTo` dereferenced nil); no directive.
      `internal/query/querycount_test.go`, EIGHT `SA1019`, the fix of
      R-LM-2's table: the counting wrapper implements the Context pair
      on its statement (`countingStmt.ExecContext` and `QueryContext`,
      the missing pair: the prepared path database/sql takes when the
      conn's fast path answers ErrSkip called the deprecated
      `driver.Stmt.Exec`/`Query` before), and every legacy method the
      interfaces require (`countingConn.Begin`, `countingStmt.Exec`
      and `Query`) and the legacy `Execer`/`Queryer` pair kept beside
      the Context pair each TAKE the Context pair, so one code path
      counts and the wrapped conn always sees a context; the legacy
      fallbacks to the inner's deprecated methods (`c.inner.Begin()`
      twice, the `driver.Execer`/`Queryer` probes and their
      `st.Exec`/`st.Query`) are gone: unreachable for the seam's one
      driver (modernc.org/sqlite implements ConnBeginTx,
      ConnPrepareContext, ExecerContext, QueryerContext,
      StmtExecContext and StmtQueryContext), and an inner without the
      Context interfaces is refused by name (`errNoContextVariant`)
      where it was silently called through a deprecated method;
      `valuesToNamed` lifts the legacy `driver.Value` arguments. No
      directive written. THE READING KEPT: the linter's sentences were
      the eight deprecation notices (Execer, Queryer, Stmt.Exec,
      Stmt.Query, Conn.Begin twice). THE PIN (M-M1),
      `TestQueryCounterCountsBothPaths`: the fast path's query and
      exec, the prepared path's exec and query, a transaction through
      BeginTx (no count), and the legacy pair called direct on the
      seam's own type each move the counter exactly once; THREE
      MUTANTS planted by `lint-held-logs/plant-mutants.py` on the
      final bytes (sha256 `035f4892...`), each restored byte-identical
      (`mutants-restore.txt`): the statement's `countQuery` dropped
      (red: "the prepared path's query: queries 1 execs 2, want
      2/2"), the conn's `countQuery` dropped (red: "the fast path's
      query: queries 0 execs 0, want 1/0"), the legacy statement's
      Query routed to the refusal (red: "the legacy stmt query: ...
      does not implement"); the logs `mutant-m1-stmt-query.log`,
      `mutant-m2-conn-query.log`, `mutant-m3-legacy-routes.log`. Two
      slips of the lane, named: the first draft's drain helper hid the
      close and rows.Err from the row analyzers and its legacy leg
      called the pair through `driver.Stmt` (four resource findings
      and two SA1019 on the test itself, read on the lane's own JSON
      and fixed: the drains inlined with the defer, the legacy leg
      through `*countingStmt`); the first planting round ran on the
      test's earlier bytes and was repeated on the final ones. THE
      GATES: gofmt 0; vet 0; the families green under race through the
      devtool: query 27.2 s (`TestQueryCounterCountsBothPaths`, the
      three n1 pins, the census count), db 93.9 s
      (`TestMigrationUpDownUpCycle`); the guard probe of the resource
      note stands (M-M5). THE READING AFTER, fresh and private
      (`reading-after-mechanical.json`): 7 findings in 1 key; the
      three key lines above DROPPED, nothing risen, no new key, no
      warning; zero finding in the two files. THE EXPECTED BASELINE at
      this class's landing (after the resource class's): 17 findings
      in 4 keys to 7 in 1. The report:
      `_work/briefs/impl-lint-held-files.report.md`.)

- [x] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery, and after `fix-lint-gate`'s archive: the main specs carry
      the gate's blocks only then, so this change's MODIFIED stands on
      the gate's delta until that archive). ZONE:
      `openspec/changes/fix-lint-mechanical/` to `openspec/changes/archive/`.
      The change cannot archive while a key of this class
      (`unused`, `ineffassign`, `staticcheck`, `govet`, `nolintlint`)
      remains in `scripts/lint-baseline.txt`, or while a finding of the
      class is BLOCKED and unrouted. ORACLE: `grep -E '
      (unused|ineffassign|staticcheck|govet|nolintlint) [0-9]+$'
      scripts/lint-baseline.txt` prints nothing; the file's header
      still names the four owner changes (the last change rewrites
      it); `npx --no-install openspec validate fix-lint-mechanical
      --strict` passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole.

## THE MASTER'S NOTES (2026-12-05)

- Task 6 DONE: the held files paid at 471d6d01 (`4093aaed`: the goose
  dead store fixed by the restored error assertion; eight SA1019
  findings by routing the counting seam through the Context pair; the
  sonnet review APPROVED-WITH-FOLDS).
- Task 7 DONE: no key of the class remains (`golangci-lint run ./...`
  prints `0 issues.`); fix-lint-gate archived 2026-11-29;
  the battery's legs read individually on the committed tree on
2026-12-05 (the quiet readings of record: `just lint` `0 issues.`, the
sweep 61 packages `ok`, the web leg's two allowed reds, the builds and
the strict docs build; the server battery's cut at its 20 m alarm is a
ledger item, `fix-server-battery-bound`: R1 and R2 landed, its cost
setter owed a quiet proof run). ARCHIVED IN ONE COMMIT WITH fix-lint-gosec, so the main
  spec never loses the fresh-cache rule (this block predates that
  letter; gosec's delta carries it).
