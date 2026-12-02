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
- [ ] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). (THE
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

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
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
- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 77 findings, 48 files; the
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

- [ ] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s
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

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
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
