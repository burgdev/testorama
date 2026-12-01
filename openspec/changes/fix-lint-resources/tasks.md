# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
BEFORE implementation; a fresh-context code review follows each wave's
implementation (sonnet, BY MUTATION: the advice's tier and method for
L3, because errcheck and errorlint change error paths and each changed
path carries a test or a stated reason); fix-first verdicts get a fix
round; UX work gets no UI review here (no UI file is touched).
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just`. Every task
names its ZONE (design 4) and its ORACLE (design 7). A BEFORE red is
recorded, never asserted: its log lands under `$TMPDIR` with this
change's prefix (`flr-`), never a bare `/tmp` name. THE LANE'S ROUTE
(design 6): the committed `scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-resources-baseline.txt` at the lane's start, the copy
is lowered with `LINT_BASELINE=$TMPDIR/fix-lint-resources-baseline.txt
bash scripts/lint-baseline.sh write` on the lane's tree, the lane's lint
leg is read with the same `LINT_BASELINE`, and the copy's diff is the
task note's evidence; the lane never edits the committed file. THE
CLOSE FORM (design 3.1, R-LR-1) is law for every `Close` a lane writes,
split by resource: a rows or a statement deferred, or where a defer is
wrong discarded explicitly with the finding suppressed inline with the
loop as its reason; a body, a file or the DB deferred, discarded
explicitly with its reason, or checked with a test; never bare, and no
added line of the lane's diff a bare `Close` (M-R5's grep, recorded). THE ORDER (design 5): wave 1 Z1 with Z2, wave 2 Z3 with Z4,
wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in different
zones, each in its own worktree; the classes visit a zone in the order
L2, L3, L4, L5, so each of this change's lanes starts when L2's lane
has left its zone. THE START AGAINST THE WORK IN FLIGHT: the
product-file findings of a zone may start once task 0 is approved and
L2 has left it (no open lane holds a Go product file); a test file
`add-db-template-fixture` holds is never touched while its lane is open
(nine files, 25 findings of this class: task 6); the web changes hold web
spec files, not Go files; `fix-load-class-reds` and
`fix-race-battery-shape` hold files with no finding of this class. THE
BOX (design 5): no lane starts, not even an inner loop, while a
reading of `add-db-template-fixture` (designs 8 and 10) or any
measurement holds the box (the race battery's `RACE_P` measurement
landed on 2026-11-30 at 5, its rule in the justfile, and holds the box
no longer); the master names the moment wave 1 starts in task 1's note; a lane's `just testf` and its linter run
are load without a slot and wait with its gate. A
finding a lane reads as a product fault is BLOCKED with the finding in
its task note and routed (the proposal's Open questions); no lane rules
it alone. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE SPEC REVIEW (sonnet, the class's tier of record; the
      fallback reviewer took the brief while the Claude quota was out,
      the pipeline law's opus confirmation owed on the record once it
      returns, 23:00 Europe/Zurich; design 8 names the same tier). The
      review rules on design 3 (R-LR-1 to R-LR-6:
      the close form split by resource (3.1 (a) and (b)), the helper shape for the
      test suites' bodies, the rows.Err error path with its test or its
      stated reason, the errcheck readings per product site, the three
      errorlint conversions and the chain rule), design 4 (the zone
      rulings, R-LR-7), design 5 and 6 (the order, the route, the
      cross-class lines that lower gosec's keys), the delta in
      `security` ("Hardened static analysis": the R-L4 clause's known
      cost closed by the close form) and the owner's delegation carried
      verbatim in the proposal; its verdict is folded into design.md.
      Review tier of the code review: sonnet, per wave. ORACLE: the
      review record; `npx --no-install openspec validate
      fix-lint-resources --strict` ends `Change 'fix-lint-resources' is
      valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, five items, folded in one round: THE CLOSE FORM
      SPLIT BY RESOURCE (a discarded Close on sql.Rows or sql.Stmt leaves
      the sqlclosecheck finding: defer, or an explicit close with the
      finding suppressed inline naming the loop), the letter and its
      scenario rewritten; the 436 bare closes partitioned (106 this
      class's, 330 L5's); M-R5 reads the lane's added lines for a bare
      Close, never the key's net; the box's two measurements named; four
      counts corrected. A fresh re-review APPROVED, its one note on the
      Cleanup closure form carried by the design's own rule. THE OPUS
      REVIEW IS OWED on the record against _work/briefs/spec-review-lint-debt.md.)

      (THE SONNET REVIEW OF RECORD, 2026-11-30 09:00 (sonnet tier, after
      the quota): every count matched the JSON (the 808 class total, the
      per-zone totals and files, the 75 keys); the close form split
      correctly by resource; the baseline route sound; the delta the
      main block plus the R-L4 amendment. FIX-FIRST on six items, folded
      by the master: the letter split by resource (a nolint only where a
      finding stands, or nolintlint reports the directive unused), the
      split carried into the context and gosec deltas by the chain law;
      the false G701 claim retired (a rows.Err check clears no taint
      finding; the 2 G701, 8 G306 and 7 G301 stay L5's); the new
      scenario made two with a THEN true under the baseline (the key's
      net, the diff's grep the second oracle); the held count corrected
      to nine files and 25 findings, storage_v2_test.go live in Z7 (the
      fixture lists it NOT ROUTED); M-R5's grep taught the closure form;
      THE BOX restated, the race battery's measurement landed. A fresh
      sonnet re-review of the fold was taken (2026-11-30: both folds
      faithful, six small leftovers folded at this commit); the spec debt
      of this change is CLOSED on the sonnet tier.)
- [ ] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes, file-disjoint).
      THE START (design 5, THE BOX): this wave starts when the master's
      note on this task names the moment it starts, no reading of
      the fixture and no measurement holding the box; until then no lane
      starts, not even an inner loop. (THE MASTER'S NOTE, 2026-12-01
      21:25: WAVE 1 STARTS NOW, both zones: L2 (mechanical) and L4
      (context, out of order by the master's note in its own change)
      have LANDED on Z1 and Z2, so the zone is L3's; the box free (the
      race battery's measurement landed 2026-11-30, the fixture's
      readings not begun, no lane holding a slot; mechanical's wave 2
      waits for these two lanes); the born JSON (`flg-R4.json`,
      2026-11-29) predates THREE landings that edited this package's
      files (the env planes at 5139e546, the context class at a0a4b9c9,
      mechanical at 2638c98c): each lane reads the born JSON, then its
      OWN JSON on the current tree, and reconciles the two by file and
      line in its record; `just lint` at HEAD reads GREEN at 2339
      findings in 189 keys, the package's four mechanical keys and its
      contextcheck residue at 1 all that remain of the five classes
      there.) ZONE Z1 (13 findings, 9 product files): `routes_templates.go`
      (`:630` a `rows.Err` check with its test or reason; two rows sets
      deferred), `server.go` (two `%w`), `routes_storage.go` (two
      defers), `routes_notify.go`, `routes_plugin.go`, `routes_tracker.go`,
      `spaceicon.go`, `versioning.go`, `tus.go` (`:846` a `rows.Err`
      check). ZONE Z2 (301 findings, 49 test files): the two suites'
      request helpers first (`it_test.go` 54, `it_orgs_url_test.go`
      50: the helper shape of design 3.2 where one helper serves the
      suite, recorded per helper), then `it_oidc_test.go` 31,
      `it_query_test.go` 16, `it_metrics_test.go` 12,
      `it_chunk_cap_test.go` 9, `it_compression_test.go` 9,
      `it_tus_test.go` 9, `spec_scenarios_test.go` 8 and the forty
      others of design 4.2: bodies closed, rows deferred, `rows.Err`
      checked (the test files' checks: a test where the path is
      reachable, the reason where not), the discarded errors asserted
      in their closures or discarded with the reason, the six
      errorlint sites converted with their tests or reasons. READING
      BEFORE: the zone's findings on the born JSON (`flg-R4.json`).
      ORACLE: M-R1 (the lane's own JSON holds zero finding of the five
      linters in the zone's files; the package's five keys read zero on
      the copy once BOTH zones have landed; every sqlclosecheck
      suppression listed with its line); M-R2 for every product
      error path added (the two `rows.Err` checks of Z1 red first:
      a context cancelled after the first row returns the error);
      M-R4 if a body site is product (none in Z1: recorded); M-R5 (the
      gosec keys `internal/server gosec` LOWERED on the copy by the
      cross-class lines, never raised; the diff's grep for a bare
      `Close`, zero hits, recorded); M-R6; M-R7; M-R8 (`just testf`
      for the touched families; the server battery at the landing); the
      evidence diff quoted per key with both numbers. REVIEW: sonnet,
      by mutation over M-R2 and M-R5.

- [ ] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). ZONE Z3
      (26 findings, 13 files): `internal/commands/upload.go` 8 (the
      `%w` conversions with the callers' `errors.Is` on one chain, one
      test), `upload_serverlane_test.go` 4, `internal/commands/tus.go`
      (`:359` and `:376`: M-R4, a test that the
      upload's body is closed on both paths), `verbosity_test.go` 2,
      `cmd/testorama/autodiscovery_e2e_test.go` 2, and the eight
      single-finding files (`full/groups.go:481` the unchecked
      `io.WriteString`: returned and tested). ZONE Z4 (51 findings, 21
      files): `internal/query/settings.go` 9, `service.go` 6 (six
      `rows.Err` checks: the partial-result hazard of the proposal's
      Open questions read per site), `collab.go` 5, `milestones.go` 4,
      `internal/snapshot/import.go` 3 (`:204` the deferred rollback
      discarded explicitly), the six two-finding files and the nine
      singles of design 4.4; NOT `requirements_test.go`,
      `readpaths_baseline_test.go`, `failures_census_plan_test.go`
      (held: task 6). ORACLE: M-R2 (Z4's product `rows.Err` checks red
      first; `grouping_presets.go:226` the reporter read, handled and
      tested or discarded with the reason); M-R1, M-R5, M-R6, M-R7,
      M-R8 (`just testf '.' ./internal/commands/...`, `./cmd/testorama`
      with the e2e fixture's own bound, `./internal/query`,
      `./internal/snapshot`); the evidence diff per key. REVIEW: sonnet,
      by mutation (the reviewer re-plants M-R5: a bare `Close` in a
      scratch copy, which the diff's grep names).

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
      (80 findings, 34 files): `internal/triage/detector_config.go` 7
      (errorlint: the conversions with the chain rule),
      `seed_job.go` 5, `verify.go` 5, `custom_patterns.go` 5,
      `consumer.go` 4, `fingerprint_backfill.go` 4, `mutes.go` 3,
      `case_runs.go` 3, `pattern_preview.go` 3, `subject_runs.go` 3,
      the eight two-finding files and the fourteen singles (the three
      importfmt test files' discarded errors asserted or discarded with
      the reason). ZONE Z6 (29 findings, 8 files):
      `plugins/examples/ci-feedback/config.go` 9 and
      `plugins/examples/defect-automation/config.go` 7 (the plugins'
      config errorlint: the chain rule), `examples/synthetic/audit/harness.go`
      5 (the two waits at `:196` and `:199` discarded with the reason
      or reported; three errorlint), `explain.go` 4 (three defers and
      `:117` a `rows.Err` check), and the four single-finding plugin
      mains. ORACLE: M-R2, M-R3 (the chain tests), M-R1, M-R5, M-R6,
      M-R7, M-R8 (`just testf '.' ./internal/triage`,
      `./internal/importfmt/...`, `./plugins/...`,
      `./examples/synthetic/...`); the evidence diff per key. REVIEW:
      sonnet.

- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 308 findings, 99 files; the
      largest zone, one lane; it starts when L2's Z7 lane has landed).
      THE PRODUCT SITES FIRST: the twelve rollbacks (ten bare on the
      backfills' error paths discarded explicitly with the reason of
      design 3.5, the two deferred ones likewise; a two-phase rollback
      read and routed if the caller needs its error),
      `internal/plugin/process.go:160` (`killProcessGroup` handled and
      tested), `internal/offline/export.go:258` (`fmt.Sscanf` handled:
      a malformed number is an input error, tested),
      `internal/auth/oidc_rs.go` 15 and `oidc.go` 11 (the OIDC
      adapters' errorlint: the chain rule per chain, the sentinels the
      callers match named), `internal/ingest/service.go` 13,
      `internal/ops/gc.go` 10, `internal/metrics/query.go` 7,
      `internal/auth/spaces.go` 4, `internal/ops/quota.go` 4 and the
      rest of the product sqlclosecheck and rowserrcheck sites of design
      4.7; then the test files (`internal/auth/middleware_test.go` 17:
      the helper shape; `cmd/devtool/report_test.go` 11,
      `cmd/devtool/examples_test.go` 10, `internal/tui/pipe_test.go` 9,
      `cmd/testorama-srv/startup_test.go` 7, and the rest); NOT the ten
      held files (task 6). ORACLE: M-R2 for every product error path
      added or changed; M-R3 for every errorlint chain; M-R5 (the gosec
      keys of `internal/db`, `internal/auth`, `internal/ops` and the
      rest LOWERED, never raised); M-R1, M-R6, M-R7, M-R8 (`just testf
      '.' ./<package>` per touched package; the e2e packages with their
      fixture's bound); the evidence diff per key. REVIEW: sonnet, by
      mutation over M-R2, M-R3 and M-R5.

- [ ] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone). The wave's code lands by strict pathspec; on the
      committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing but the `# Regenerated` header
      line, whose day and sha are the landing's; the gosec keys lowered
      by the
      cross-class lines quoted with their class named), and lands the
      file as its own commit; then the committed-tree battery, its lint
      leg green with the lowered file. ORACLE: the battery's log shows
      `lint-baseline: green` with the lowered total; `git log` shows
      the code commit and the file commit consecutive; the file's diff
      is lowered counts and dropped keys only; the vocabulary gate; no
      em-dash on an added line (a grep over the diff, zero).

- [ ] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s
      lanes have landed, its design 10's rule): nine files, 25 findings
      (`internal/db/storage_v2_test.go` is LIVE in Z7, not held: the
      fixture lists it NOT ROUTED; its 3 findings are paid in Z7's wave):
      `internal/ingest/profile_harness_test.go` (3 errcheck),
      `internal/query/requirements_test.go` (3 errcheck),
      `internal/ops/usage_perf_test.go` (1 errcheck, 2 rowserrcheck),
      `internal/db/defects_attach_cost_test.go` (2 rowserrcheck, 2
      sqlclosecheck), `internal/db/orgs_stamp_test.go` (4 rowserrcheck,
      1 sqlclosecheck), `internal/query/readpaths_baseline_test.go` (1
      rowserrcheck, 1 sqlclosecheck), `internal/ops/usage_rollup_test.go`
      (1 rowserrcheck, 1 sqlclosecheck), `internal/ingest/service_test.go`
      (1 rowserrcheck, 1 sqlclosecheck),
      `internal/query/failures_census_plan_test.go` (1 rowserrcheck).
      The master schedules this task when the holder's lane on each file
      has landed; a file never held when its wave ran was paid there and
      this task records it. ORACLE: M-R1 for the nine files; M-R8
      (`just testf '.' ./internal/query`, the db, ingest and ops tests
      named in the note); the evidence diff; the master's lowering as in
      task 5. REVIEW: sonnet.

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery, and after `fix-lint-gate`'s archive: the main specs carry
      the gate's blocks only then, so this change's MODIFIED stands on
      the gate's delta until that archive). ZONE:
      `openspec/changes/fix-lint-resources/` to `openspec/changes/archive/`.
      The change cannot archive while a key of this class
      (`bodyclose`, `sqlclosecheck`, `rowserrcheck`, `errcheck`,
      `errorlint`) remains in `scripts/lint-baseline.txt`, or while a
      finding of the class is BLOCKED and unrouted. ORACLE: `grep -E '
      (bodyclose|sqlclosecheck|rowserrcheck|errcheck|errorlint)
      [0-9]+$' scripts/lint-baseline.txt` prints nothing; the file's
      header still names the four owner changes; `npx --no-install
      openspec validate fix-lint-resources --strict` passes; the
      archive commit carries the change under `openspec/changes/archive/`
      with the tasks' DONE notes whole.
