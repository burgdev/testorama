# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows each
wave's implementation (OPUS on every product file, the advice's tier for
L5, because a gosec finding is a security reading and every G115 is a
ruling; SONNET on the test files); fix-first verdicts get a fix round;
UX work gets no UI review here (no UI file is touched). Implementers
never commit; the master lands by strict pathspec and re-checks the
committed tree. Commands go through `just`. Every task names its ZONE
(design 4) and its ORACLE (design 7). A BEFORE red is recorded, never
asserted: its log lands under `$TMPDIR` with this change's prefix
(`fls-`), never a bare `/tmp` name. THE LANE'S ROUTE (design 6): the
committed `scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-gosec-baseline.txt` at the lane's start, the copy is
lowered with `LINT_BASELINE=$TMPDIR/fix-lint-gosec-baseline.txt bash
scripts/lint-baseline.sh write` on the lane's tree, the lane's lint leg
is read with the same `LINT_BASELINE`, and the copy's diff is the task
note's evidence; the lane never edits the committed file. THE CLOSE
FORM (`fix-lint-resources`, R-LR-1) is law for every `Close` a lane
writes (design 3.3). THE ORDER (design 5): wave 1 Z1 with Z2, wave 2
Z3 with Z4, wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes starts when
L4's lane has left its zone, and reads ITS OWN numbers (the earlier
classes removed the findings on their lines). THE START AGAINST THE
WORK IN FLIGHT: THE BOX IS A STANDING CONDITION: no lane runs lint or a
test until the master records the box free (the race battery's `RACE_P`
measurement held it and was lifted on 2026-11-30; the template
fixture's readings, `add-db-template-fixture` design 8, hold it again
when they run); the anatomy's P lane and the sweep's lanes hold web
test files only, so no file here. The ledger's order puts the template
fixture before the lint debt, so the held test files are landed by
these waves; a holder still open on a file blocks that file and its
findings are the residue
(task 6); the docs page is shared and this change's correction is LAST
in its order (task 7 waits its turn). A finding that names a real
weakness is not suppressed: BLOCKED with the finding in the task note
and routed as a SECURITY bug (the proposal's Open questions); the opus
review rules each. THE LINT FORM WITH A DASH may be quoted only inside
backticks, and is better described.

- [x] 0. THE OPUS SPEC REVIEW (the fallback reviewer first while the
      Claude quota is out, the OPUS review of record once
      it returns, 23:00 Europe/Zurich, against the same brief). The
      review rules on design 3 (R-LG-1 to R-LG-9: the G115 table and its
      45 rulings, the close form for G104, the mode literals and the
      two deployment-sensitive directories, the paths' four sources and
      the walk, the subprocesses, the statements, the tail, the
      cookies, and R-LG-9's reading that rules NO gosec test exclude),
      design 4 (the zone rulings, R-LG-11), design 5 and 6 (the order,
      the route), design 9 (R-LG-10: the guard surviving in
      `scripts/lint-directives.sh`, the recipe, the battery's line, the
      deletions, the docs, the three letters), the deltas in `ci-release`
      (the RENAMED block: "The lint baseline is a dated debt list" to
      "The lint gate is plain and guarded", its final letter under the
      new name, and "The lint gate is honest": its planted-finding
      scenario's WHEN freed of the baseline)
      and `security` ("Hardened static analysis": R-L6 resolved, on the
      letters L3 and L4 leave) and the owner's delegation carried
      verbatim in the proposal; its verdict is folded into design.md.
      Review tier of the code review: opus on product files, sonnet on
      tests, per wave. ORACLE: the review record; `npx --no-install
      openspec validate fix-lint-gosec --strict` ends `Change
      'fix-lint-gosec' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, ten corrections and the master's ruling on the
      optional note (the final letter RENAMED to what it says), folded in
      one round; a re-review left three: the delta carried the context
      class's letter from before its fix and the resources class's old
      close form (the last change to archive would have silently reverted
      both in the main spec); one directive per line on the same-linter
      multi-rule lines; a MODIFIED block for the gate's own letter so the
      main spec carries the final letters. Folded in a second round and
      proven by diff: three hunks against the context class's corrected
      letter, two against the mechanical class's landed one, the master's
      own counts the same. THE OPUS REVIEW IS OWED on the record against
      _work/briefs/spec-review-lint-debt.md; taken 2026-11-30, the note below.)

      (THE OPUS REVIEW OF RECORD, 2026-11-30, after the quota returned:
      every count matched the JSON to the finding (1258 in 47 keys, the
      per-rule product and test split, every zone's total and file
      count, the 45 G115 sites, the 196 G104 on L3's lines), the zones
      file-disjoint, the rulings lawful as written (R-LG-9 not an
      amendment of SG-1; the G204 and G702 treatment; the baseline
      route). FIX-FIRST on nine items, folded by a GLM round with every
      citation verified at HEAD: the G115 table's wrong conversions
      (the block size at free_unix.go:15, the already-guarded imports,
      the unreachable refusal at ids.go:156, the uint32 bound and the
      units wording); the held files recounted (eight, 37; two files
      the fixture does not route, paid in wave 4); the archive order
      gated on the three classes ahead; the L3 and L5 overlap (two G701
      sites L5's) and three cross-references; the ci-release delta's
      letter and scenario and the recipe's two statements; the stale
      measurement text. The master folded the round's four leftovers:
      this delta's copy of the context class's letter synced to its
      amended form (the touch scenario by a planted value; the scope
      parenthetical gone; the lifecycle clause); the slice's length
      qualified into an int; the archive gate in design 9.8; the
      linter's presence in the proposal. A fresh opus re-review of both lint folds was taken (2026-11-30, replicated-cerf: FIX-FIRST on six small items, folded; the fallback confirmed the fold; THE OPUS CONFIRMATION OF THE THIRD ROUND, 2026-11-30 09:00: CONTEXT and GOSEC both APPROVED, every item read as folded, no duplicated sentence in either change, the chained letter equal, the spec debt of this change CLOSED.)
- [ ] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes,
      file-disjoint). (THE MASTER'S NOTE, 2026-12-02 00:25: WAVE 1
      STARTS NOW, both zones: L2, L3 and L4 (the context class out of
      order by the master's note in its own change) have LANDED on Z1
      and Z2, so the zone is L5's; the box free (the race battery's
      measurement landed 2026-11-30, the fixture's readings not begun,
      no lane holding a slot); the born JSON (`flg-R4.json`,
      2026-11-29) predates FOUR landings that edited this package
      (the env planes 5139e546, the context class a0a4b9c9, mechanical
      2638c98c, resources 817ee904): each lane reads the born JSON,
      then its OWN JSON on the current tree, and reconciles the two by
      file and line in its record; `just lint` at HEAD reads GREEN at
      1972 findings in 184 keys, the package's one key its own
      `gosec 176` (lowered by the resources class's cross-class lines
      from 229); the G118 pair's lines (`routes_remoteimport.go`,
      `routes_schedules.go`) carry the context class's
      `//nolint:contextcheck` directives already: the comma-list
      extension design 3.1 names is this wave's, read as they stand.)
      ZONE Z1 (26 findings, 11 product files): the G115
      at `server.go:966` FIRST (the cap compared in `uint64`; M-G2: a
      zip entry claiming a size above `MaxInt64` refused, red before),
      the G705 sites (`middleware_compress.go:206`, `routes_admin.go:378`,
      `routes_ui.go:269`, `:431`: the bytes' source named;
      `routes_reports.go:1005`: the artifact's content type,
      disposition and `nosniff` named, or BLOCKED), the G124 pair
      (`routes_oidc.go:242` the conditional named; `:268` the deletion
      cookie given `Secure: s.oidcSecure(r)`, the parity test extended:
      M-G8), the G304 of `tus.go` (4) and `routes_plugin.go:584` (the
      confinement named or BLOCKED), the G301 of `tus.go:217`, `:228`
      (the upload directories 0750: M-G4 with the srv startup test),
      the G104 of `tus.go` (2), `routes_storage.go` (4), `server.go`
      (3) in the close form, and the G118 pair
      `routes_remoteimport.go:630` and `routes_schedules.go:625` (L4's
      `contextcheck` lines, extended to the comma list of design 3.1
      and 3.8: the rooted run's `context.Background()` fallback at
      `:633` and `:628` named). ZONE Z2 (203 findings, 49 test files):
      `it_oidc_test.go` 37 (the fake IdP's cookies: G124 on the
      requests' cookies, the directive naming the wire side;
      `it_oidc_test.go:88` the fake's redirect), `it_tus_test.go` 19,
      `it_auth_test.go` 13 (`:32` the fixture credential:
      un-credential-shaped or the directive), `it_plugins_test.go` 12,
      `it_security_sessions_test.go` 12, and the rest of design 4.2:
      the mode literals (G306 25, G301 23), the temp paths (G304 15,
      G703 14), the closes (G104 99), the suite's own commands (G204 6:
      the directives of the parsed form, the e2e files' precedent).
      READING BEFORE: the zone's findings on the lane's OWN JSON (the
      birth's `flg-R4.json` for the comparison). ORACLE: M-G1 (Z1 and
      Z2 by file; `internal/server gosec` reads zero on the copy once
      BOTH have landed); M-G2 for the G115; M-G4 for the modes; M-G5
      (every directive parsed, specific, suppressing exactly its
      finding); M-G6; M-G7 (`just testf` for the touched families; the
      OIDC suite for M-G8; the server battery and the security sweeps
      at the landing); the evidence diff per key with both numbers.
      REVIEW: OPUS on the product files (the G115 and the G705 ruling
      by ruling), sonnet on the test files.

- [ ] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). ZONE Z3
      (144 findings, 43 files; 20 product, 23 test): the G602 at
      `internal/commands/verbosity.go:283` (read: a real index or a
      stated bound) and Z3's one G115, `cmd/testorama/upload_url_e2e_test.go:376`
      (a fixture, `buf[i] = byte(i * 31)`: the bound stated; sonnet),
      `internal/commands/upload.go`
      (8 G304: the user's own paths, named), `full/setcmd.go` 9 (the
      walk at `:308`: the ownership or the root-scoped form; the modes
      at `:418`, `:421`, `:428`, `:432`), `internal/commands/full/offline.go`
      and `full/query.go` (the opener's argv: the URL validator named
      or BLOCKED), `full/serve.go` (`:279` G102 by design, named;
      `:388` G710 read against "No open redirects"), `full/login.go`
      (`:192` G117 the request's own body over TLS; `:539` G101 a
      label), `full/mcp.go:68` (G706: the structured form first),
      `run.go:500` (G306 0600, G703 the state file's owner named),
      `tus.go` (3), `watch.go` (3), `full/urlsource.go` (6), and the
      test files (`cmd/testorama/autodiscovery_e2e_test.go` 9,
      `e2e_test.go` 8, `testo_e2e_test.go` 8, `full/setcmd_test.go` 8,
      `internal/commands/tus_test.go` 8, `discovery_test.go` 6, the
      rest). ZONE Z4 (47 findings, 13 files): `internal/query/collab.go`
      13 and `internal/snapshot/import.go` 7 (G104: the close form),
      `resolve.go` 3, `settings.go` 2, `requirements.go:73` (G101: the
      SQL constant's word, named); the test files
      (`import_security_test.go` 5, `case_fields_golden_test.go` 3,
      `compare_test.go:588` the memory readings' bound, the two digit
      runes of `virtual_resolution_test.go`, ...); NOT
      `readpaths_baseline_test.go` if held (task 6). ORACLE: M-G1 (Z3
      and Z4 by file; the five keys read zero on the copy); M-G2 where
      a bounds check was ruled; M-G3 for a handled product error;
      M-G5; M-G6; M-G7 (`just testf '.' ./internal/commands/...`,
      `./cmd/testorama` with the e2e fixture's bound, `./internal/query`,
      `./internal/snapshot`); the evidence diff per key. REVIEW: OPUS
      on the product files, sonnet on the tests.

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
      (253 findings, 49 files; 25 product, 24 test): the G115 of
      `internal/importfmt/ziprange.go` (7: bounds checks against the
      archive's size and `MaxInt64`, the hostile archives of
      `adversarial_test.go` extended: M-G2) and `archive.go:185`,
      `internal/triage/fingerprint_types.go:288` (the length's bound
      stated); `internal/triage/custom_patterns.go` 15,
      `fingerprint_backfill.go` 12, `seed_job.go` 10 (`:478` G602: the
      bound read, a check with a test if real), `case_runs.go` 9,
      `pattern_preview.go` 9, `subject_runs.go` 9, `verify.go` 8 and
      the rest of the product files (the close form for G104 121, the
      modes for G306 and G301, the paths' sources for G304 20 and G703
      23, the walks' ownership for G122 5, `plugindetector.go:1351`
      G404 read); the test files (`internal/importfmt/allure3_test.go`
      17, `pluginadapt_test.go` 17, `estimate_test.go` 12 with its G115
      fixtures' bounds stated, `importfmt_test.go` 11, ...). ZONE Z6
      (38 findings, 17 files): `examples/synthetic/audit/harness.go` 7
      (the harness's own binaries and paths, named; the listener's mode
      and log), `explain.go` 4, `report.go`, the plugins' `state.go`
      (the host-handed paths' confinement named), `plugins/junit/convert.go`
      (`:33`, `:224`), `plugins/conformance/conformance.go` (`:367`,
      `:379`), `defect-automation/config.go:23` (G101 read), and the
      test files (`junit_test.go` 4, `payload_ref_confinement_test.go`
      3, ...). ORACLE: M-G1 (Z5 and Z6 by file; the eleven keys read
      zero on the copy); M-G2 for every ziprange bound; M-G5; M-G6;
      M-G7 (`just testf '.' ./internal/importfmt/...`,
      `./internal/triage` with the heavy manifest's ceiling,
      `./plugins/...`, `./examples/synthetic/...`); the evidence diff
      per key. REVIEW: OPUS on the product files (the eight G115
      rulings of ziprange and archive read one by one), sonnet on the
      tests.

- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 547 findings, 125 files; the
      longest lane; the master may land it in two or three strict
      pathspecs of ONE worktree, never two lanes in the zone). THE
      PRODUCT SITES, by ruling: the G115 (24: `internal/auth/key.go:53`
      and `internal/tui/wash.go:68` the byte checks with tests;
      `internal/db/free_unix.go:15` the block size's bound stated (the
      same as diskcap); `internal/model/ids.go:156` the stamp's bound
      stated, or the clamp with a table test;
      `internal/script/imports.go:70`, `:183` the guard moved into
      `uint64` before the conversion; `internal/db/db.go:323`,
      `internal/units/units.go:77`,
      `:80` read; `internal/ids/ids.go:94`, `:95` (6),
      `internal/offline/fixture.go:220`, `:222` (4), `:244`,
      `internal/ops/diskcap_unix.go:17` the bounds stated); the G701
      of the three backfills (19: each statement a constant with bound
      values, the list named; a user value in a text is BLOCKED as a
      security bug); `internal/ops/usage.go:88` (G201: `dbAllocTables`
      named); the G702 of `internal/tui/exec.go` (the validator named
      or BLOCKED); `internal/offline/fixture.go` 17 (the fixture's
      modes, seed and bytes named); `internal/db/db.go:151` (the data
      directory 0750: the Dockerfile read, M-G4 with the srv startup
      test) and `internal/storage/fs.go` 9 (`:45`, `:85`, `:236`,
      `:239` the storage root's mode: the compose files read whether
      nginx reads the blobs from the disk; `:274` the key's
      confinement named); `internal/plugin/process.go:120` (G204: the
      manifest's validation and the directory's trust named);
      `internal/ops/gc.go` 24, `quota.go` 12, `internal/auth/spaces.go`
      12, `internal/auth/users.go` 6, `internal/ingest/service.go` 10
      (the close form); the rest of the 48 product files of design
      4.7; then the 77 test files (`cmd/devtool/report_test.go` 20,
      `cmd/testorama-srv/startup_test.go` 20, `cmd/devtool/examples_test.go`
      17, `internal/tui/pipe_test.go` 11, `internal/config/vars_test.go`
      11, `internal/offline/export_test.go` 10, `internal/plugin/host_test.go`
      10, `internal/netguard/netguard_test.go:76` (G112: the test
      server's `ReadHeaderTimeout` set), ...); NOT the held files
      (task 6). ORACLE: M-G1 (Z7 by file; the thirty keys read zero on
      the copy); M-G2 for every product bounds check (the token byte,
      the hex digit; the import sizes by its existing-check clause: the
      existing overrun tests and the mutant); M-G3; M-G4 for every
      product mode; M-G5; M-G6; M-G7
      (`just testf '.' ./<package>` per touched package; the auth
      suites, the isolation and standing-filter sweeps at the landing,
      which prove every confinement a directive names); the evidence
      diff per key. REVIEW: OPUS on the product files (every G115
      ruling, every confinement named in a directive read against its
      code), sonnet on the tests; the reviewer re-plants M-G2 and
      M-G5.

- [ ] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (the
      master alone), until the last key reads zero. The wave's code
      lands by strict pathspec; on the committed tree the master runs
      `bash scripts/lint-baseline.sh write` (which refuses any rise or
      new key), reads the file's diff against the lane's evidence (the
      same keys lowered or dropped, the same numbers, plus nothing),
      and lands the file as its own commit; then the committed-tree
      battery, its lint leg green with the lowered file. ORACLE: the
      battery's log shows `lint-baseline: green` with the lowered
      total; `git log` shows the code commit and the file commit
      consecutive; the file's diff is lowered counts and dropped keys
      only; the vocabulary gate; no em-dash on an added line (a grep
      over the diff, zero). AFTER THE LAST WAVE AND TASK 6: the file
      holds its header alone (no key): recorded, and task 7 starts.

- [ ] 6. THE HELD FILES (the residue; the files a wave could not take
      because a lane of another change held them: at the birth 37
      findings in eight files the template fixture's design 10 routes
      (`internal/ingest/profile_harness_test.go` 13,
      `internal/db/defects_attach_cost_test.go` 5,
      `internal/triage/plugindetector_main_test.go` 5,
      `internal/query/readpaths_baseline_test.go` 4,
      `internal/ops/jobs_test.go` 3, `internal/ops/usage_rollup_test.go`
      3, `internal/ops/usage_perf_test.go` 2, `internal/ingest/service_test.go`
      2; NOT `internal/ops/oneshot_test.go` (2 findings) and NOT
      `internal/db/storage_v2_test.go` (2 findings): the fixture's
      design 10 lists both NOT ROUTED (`sqlitePassDB`, NO-SCHEMA; and
      `package db`, INTERNAL-TEST), so both are paid in wave 4); by
      this change's time the fixture has landed and most were paid in
      their waves). The master
      schedules this task when each holder has landed; a file never
      held was paid in its wave and this task records it. ORACLE: M-G1
      for the files; M-G7; the evidence diff; the master's lowering as
      in task 5. REVIEW: sonnet (test files).

- [ ] 7. THE END OF THE DEBT LIST (design 9, RULING R-LG-10; zones:
      `scripts/` (the new guard script; the two deletions), the
      `justfile` (the `lint` recipe and the battery's line),
      `.golangci.yml` (two comments), the docs page's lint section and
      its three gates-table rows (LAST in the page's order: the task
      waits its turn behind the changes in flight), `DEVELOPMENT.md`'s
      row; the three spec letters are this change's deltas). AFTER task
      6's landing shows the file with no key: (a) the guard moves
      VERBATIM from `scripts/lint-baseline.sh` step 1 to
      `scripts/lint-directives.sh` (the file walk's two branches, the
      fewer-than-ten refusal, the awk block and its regex, the red line
      naming file and line; the header comment stating the law and the
      origin); (b) the `lint` recipe becomes the shebang recipe of
      design 9 (the guard, then the plain `golangci-lint run ./...`,
      the reduced leg when the linter is absent); (c)
      `_check-committed-full`'s lint line becomes `just lint` (the
      pinned route gone with the variable); (d) `git rm
      scripts/lint-baseline.sh scripts/lint-baseline.txt`; (e) the two
      comments of `.golangci.yml` (the guard's new script; R-L6
      resolved as R-LG-9 with the reading); (f) the docs page's rows
      and section, `DEVELOPMENT.md`'s row; (g) the spec letters, three:
      this change's deltas are the final letters (the archive applies
      them: `ci-release`'s RENAMED block and its two MODIFIED blocks
      under one section, `security`'s MODIFIED block; design 9.7). ORACLE: M-G9 (a planted finding in a scratch copy fails
      `just lint` naming package, linter and line, no baseline in
      between); M-G10 (a scratch void directive fails
      `scripts/lint-directives.sh` before the linter runs, naming file
      and line; the same file without it passes); M-G11
      (`golangci-lint run ./...` on the committed tree prints `0
      issues` and exits 0: the first zero since 2026-11-06, recorded);
      M-G12 (`LINT_BASELINE` exported to a scratch file changes
      nothing: recorded); `just -n lint` prints the recipe without a
      parse error; `just check lint` and `just lint` agree on the same
      tree; `golangci-lint config verify` passes and `run` prints no
      warning (the R-L3 rule still excludes, the preset still applies);
      `just docs build` green with the page; every recipe the section
      names exists in `just --list` (a grep, zero misses); the
      vocabulary gate; no em-dash on an added line (a grep over the
      diff, zero). REVIEW: OPUS whole (the recipe, the new script, the
      three letters); the reviewer re-plants M-G9 and M-G10.

- [ ] 8. THE BATTERY AND THE ARCHIVE (the master's). The code of task
      7 lands by strict pathspec; the committed-tree battery runs
      (M-G13: its lint leg is the guard and the plain run, `0 issues`
      on the committed tree, the legs after it running; the battery's
      log under `$TMPDIR` with the `fls-` prefix). Then the change
      archives, and it cannot archive before `fix-lint-mechanical`,
      `fix-lint-resources` and `fix-lint-context` have archived (the
      security delta stands on L3's and L4's letters, the ci-release
      "honest" block on L2's); at the archive, each delta's block is
      diffed against the main block, only this change's hunks differing;
      `grep -E ' gosec [0-9]+$' scripts/lint-baseline.txt`
      is moot (the file is gone); `ls scripts/lint-baseline.*` prints
      nothing; `git log` shows the deletion commit and the archive
      commit consecutive or with only the battery's record between;
      `npx --no-install openspec validate fix-lint-gosec --strict`
      passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole,
      and the main specs carry the final letters ("The lint gate is
      plain and guarded", renamed from the debt list's requirement,
      "The lint gate is honest", and "Hardened static analysis").
