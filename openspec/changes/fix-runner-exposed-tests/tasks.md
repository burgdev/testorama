# Tasks: fix-runner-exposed-tests

THE LAWS: private clone `~/.tmp-ci/ret-spec` (branch `ret-spec`, base
`8413968f`); worktree READ-ONLY; logs under `~/.tmp-ci/ret-spec-logs/`;
nothing under bare `/tmp`; heavy Go under `scripts/compile-slot.sh` with
`GOFLAGS=-p=4 GOMAXPROCS=4`; test files and `internal/testutil/cienv`
only (zero non-test production Go files, zero `web/src/` edits).

## 0. Spec-phase measures (recorded on `b9afbcb4`, re-checked on `8413968f`)

- [x] 0.1 Measure CI detector variable tables across `internal/vcs`,
      `internal/commands`, `internal/cli`, `internal/dogfood`, and
      `scripts/testo.sh` (52 unique variables across 12 providers +
      generic `CI`).
- [x] 0.2 Run outside-the-test UTC audit probe (`audit_probe.go` ->
      `audit-probe.log`): prove 5/5 production inserts
      (`auth.AuditWriter.Record`, `ops.Registry.recordRun`) succeed 200
      days apart at identical UTC ms while `TestPruneAudit`'s raw SQL
      formula collides (`UNIQUE`).
- [x] 0.3 Measure timezone convention across `justfile`, `.github/`,
      `scripts/`, `cmd/`, `internal/`, `web/` (0 `TZ` pins -> per-test
      law) and run `internal/ops`, `internal/schedule`, `internal/notify`,
      `cmd/devtool` in `TZ=UTC` (`tz-utc-pkgs.log`).
- [x] 0.4 Reproduce Items 1–3 red on tip (`item1-gh.log`, `item2-gh.log`,
      `item2-gitlab.log`, `item2-jenkins.log`, `item3-utc.log`), audit
      all `cmd/testorama` `exec.Command` and `os.Environ` sites, and
      diagnose server shards 2–4 `requireWebBundle` failures
      (`item4-server-ci-nobundle.log`, returned to `fix-ci-gates-alpha`).
- [x] 0.5 Assemble `specs/ci-release/spec.md` (`CI pipeline`, 0 lost
      words) via `~/.tmp-ci/ret-spec-logs/build-deltas.py` against
      `8413968f` and pass spec gates (`openspec validate --strict`,
      vocabulary, typos, deltas check, `design.md` <= 120 lines).

## 1. Stdlib-only `internal/testutil/cienv` and bidirectional exact-set guard

- [x] 1.1 Add stdlib-only test helper package `internal/testutil/cienv`
      (`os`, `slices`, `strings`, `testing`) owning the canonical 52-var
      list and exposing `Vars`, `Scrub` (`t.Setenv` + `os.Unsetenv`),
      and `CleanEnviron` (**zero production edits**).
- [x] 1.2 Add `internal/testutil/cienv/cienv_test.go`: (a) full-list
      scrub + restore + `CleanEnviron` preservation self-test; (b)
      bidirectional `go/ast` exact-set guard over `internal/vcs/vcs.go`
      `providers`, `internal/commands/watch.go` `executorFromEnv`,
      `internal/cli/progressbar.go` `ciEnvVars`, and
      `internal/dogfood/dogfood.go` `buildContext` / `writeContextFiles`
      with a non-zero floor per symbol; verify mutants `M-CI-DRIFT`
      (unregistered read) and `M-CI-DEAD` (stale entry) both red.

## 2. Item 1 — `cmd/testorama` complete child-env wall & static guard

- [x] 2.1 Add `e2eBaseEnv` (`cienv.CleanEnviron(os.Environ())`),
      `e2eCommand`, and `e2eCommandContext` in
      `cmd/testorama/e2e_test.go`; route EVERY child spawn of the binary
      and `scripts/testo.sh` through `e2eBaseEnv` — including `e2eRun`,
      `newE2EProc`, all 11+ nil-env direct `exec.Command` sites across
      `testo_e2e_test.go`, `tus_e2e_test.go`, `mcp_e2e_test.go`,
      `autodiscovery_e2e_test.go`, `configfile_e2e_test.go`, and
      `sandbox_worker_e2e_test.go`, plus all 3 `os.Environ()` loops
      (`cleanTestoramaEnv`, `TestE2ECIUploadLive`, `serveRun`) — leaving
      only `e2eRunEnv`'s caller-supplied `env` as passed.
- [x] 2.2 Add a package-wide `go/ast` guard test in `cmd/testorama` that
      walks every `exec.Command` / `exec.CommandContext` /
      `os.StartProcess` and `os.Environ` use in `cmd/testorama/*_test.go`
      and fails on any un-routed one (`syscall.Exec` needs no walk:
      process replacement, not a child spawn); verify `TestE2EUploadExecutorMerge` passes clean
      and under GitHub/GitLab/Jenkins env sets, and verify both
      `M-SCRUB-E2E` and `M-E2E-GUARD` red.

## 3. Item 2 — `internal/commands` upload/watch test isolation

- [x] 3.1 Call `cienv.Scrub(t)` before test-specific `t.Setenv` across
      all upload and watch tests in `internal/commands`
      (`upload_git_test.go`, `upload_props_test.go`,
      `upload_stream_test.go`, `watch_executor_test.go`, and siblings).
- [x] 3.2 Verify `go test -count=1 ./internal/commands` passes clean AND
      under the GitHub, GitLab, and Jenkins CI env sets (all 7 PR #1
      tests green); verify mutant `M-SCRUB-CMD` reds under those vars.

## 4. Item 3 — `internal/ops` `TestPruneAudit` timezone independence & survivor identity

- [x] 4.1 Update `TestPruneAudit` (`internal/ops/jobs_test.go`) to use
      `ids.New`, an explicit UTC reference timestamp
      (`time.Date(..., time.UTC)`), and assert **which row survived**
      (surviving row's `id` equals the fresh ID and `created_at` equals
      the fresh timestamp, not merely `COUNT(*) == 1`).
- [x] 4.2 Verify `TestPruneAudit` passes under `TZ=UTC`,
      `TZ=Europe/Berlin`, and `TZ=Asia/Tokyo`; verify mutants
      `M-AUDIT-TZ` (local `150405.000` IDs) and `M-AUDIT-PRED` (inverted
      `pruneAudit` `<` predicate) both red in `TZ=UTC`.

## 5. Item 4 — `internal/server` shards 2–4 open slot

- [x] 5.1 Read PR #1's `dfff6cfd` server shard logs once reported:
      confirm `requireWebBundle` failures stay routed to
      `fix-ci-gates-alpha` (never weakened); apply the same isolation /
      timezone laws + repro + mutant to any additional runner-exposed
      test defect steered into Slot 4; return any load-class failure by
      name.

## 6. Verification gates (implementation handoff — focused lane)

- [x] 6.1 Run focused Go tests (`internal/testutil/cienv`,
      `internal/testutil/wait`, `internal/commands`, `cmd/testorama`,
      `internal/ops`) clean, with runner CI vars, and with `TZ=UTC`.
- [x] 6.2 Confirm zero production files touched (`git diff` restricted
      to `internal/testutil/cienv/` and `*_test.go` plus `openspec/`),
      run `dev build` and `dev lint` (once at the end).
- [x] 6.3 Re-run `build-deltas.py --check --root`,
      `bash scripts/check-vocabulary.sh`, `./devtool typos`,
      `openspec validate fix-runner-exposed-tests --strict`, and confirm
      `git diff -- web/src` is empty (A18).

## 7. Master's pre-cut gate (release train committed-tree check, A15/A17 — NOT the focused lane's)

- [ ] 7.1 **Master task (quiet window, before alpha cut)**: run ONE
      full-battery sweep under `TZ=UTC` on this box (full Go battery
      with embedded web bundle + `web` unit vitest suite); return any
      newly exposed UTC-only failure by name into Slot 4 or a follow-up
      batch under the same per-test law.
