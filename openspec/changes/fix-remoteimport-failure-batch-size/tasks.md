# Tasks — fix-remoteimport-failure-batch-size

Section 0 records the spec lane's measures on tip `dce577be` (clone
`~/.tmp-ci/ri-batch-spec`, logs `~/.tmp-ci/ri-batch-spec-logs/`).
Sections 1 to 3 open ONLY after spec approval. Always export
`TMPDIR="$HOME/.tmp-ci"`, run Go tests and lint via the devtool
(`just dev test` / `just dev lint`, which own `scripts/compile-slot.sh`
and `GOFLAGS=-p=4 GOMAXPROCS=4`; never raw `go test` or nested compile
slots), keep edits strictly inside the 4-file zone map (zero edits under
`web/src/`, zero migrations), and keep both `60*time.Second` ceilings
unchanged.

## 0. Measure & Spec (done on tip `dce577be`)

- [x] 0.1 Audit `internal/server/it_remoteimport_failure_test.go`,
      `internal/server/routes_remoteimport.go` (`(*Server).runRemoteImport`),
      `internal/server/middleware_auth.go` (`server.Options`),
      `internal/server/server.go` (`NewWithOptions`),
      `internal/importfmt/stream.go` (`StreamConfig.unbounded`),
      `internal/importfmt/parallel.go` (`orderedPool`), and all 40
      `TestRemoteImport*` siblings across 6 files.
- [x] 0.2 Measure alone `-race` timings (`measure-failure-alone-race.log`:
      `TestRemoteImportMidStreamFailureFinalizesRun` `16.34s` cold /
      `~11.0s` warm, `TestRemoteImportFailureZeroBatchesStaysAbsent`
      `0.26s`; `measure-siblings-race.log`: `TestRemoteImportStreamingBatches`
      `6.38s / 180s`, `TestRemoteImportIdentityExecutorDerived`
      `7.75s / 350s`, remaining 36 tests `0.00s`–`2.67s`) and probe the
      concurrency-safe `(B=20, N=58, failAfter=56)` fixture with explicit
      `cfg.Imports.Concurrency ∈ {6, 16, 1}` set directly on `cfg`
      (`probe-b20-n58-f56-w16-w1-race.log`: `9/9` PASS — `W = 6`
      `1.68s`–`1.83s` warm, `W = 16` `1.56s`–`1.67s`, `W = 1`
      `1.69s`–`1.81s`; plus `probe-b20-n58-f56-race.log` `W = 6`
      `1.40s`–`1.67s` warm -> `~0.8s`–`0.9s`/job, `~65x`–`75x` headroom
      on unchanged `60s` ceiling; noting `importEnvConfig()` pins
      `Concurrency = 6` so `TESTORAMA_IMPORT_CONCURRENCY` is a no-op).
- [x] 0.3 Assemble `specs/test-strategy/spec.md` delta via rooted
      `~/.tmp-ci/ri-batch-spec-logs/build-deltas.py` (`0` lost words,
      `--check --root` verified on fail and pass), validate strict,
      vocabulary, org-scope, `./devtool typos`, and A4 (`design.md <= 80`
      lines, zero `:line` citations).

## 1. Server option & fail-closed batch-size resolver

- [ ] 1.1 Add `RemoteImportBatchFiles int` to `server.Options` in
      `internal/server/middleware_auth.go` with doc comment noting `<= 0`
      defaults fail-safely to `importfmt.DefaultStreamBatchFiles` (`256`,
      never activating `StreamConfig.unbounded`) and `> 0` overrides the
      streaming batch file count for deterministic multi-batch failure
      integration tests.
- [ ] 1.2 Add `resolveRemoteImportBatchFiles(opt int) int` in
      `internal/server/routes_remoteimport.go` (`if opt > 0 { return opt };
      return importfmt.DefaultStreamBatchFiles`) and pass
      `importfmt.StreamConfig{BatchFiles: resolveRemoteImportBatchFiles(s.opt.RemoteImportBatchFiles)}`
      into `importfmt.StreamFormat` inside `(*Server).runRemoteImport`.

## 2. Unit pins, AST production-caller guard & failure-test fixture

- [ ] 2.1 Add `internal/server/routes_remoteimport_test.go` (`package server`)
      implementing parallel-safe `P1`
      (`TestRemoteImportBatchFilesDefaultZeroAndNegativeUse256`: asserts
      `DefaultStreamBatchFiles == 256`, `resolveRemoteImportBatchFiles`
      for `0`, `-1`, `-256`, `20`, and `importfmt.NewEmitter` flushing
      `256 + 1` over `257` inputs for `opt ∈ {0, -1}`) and `P2`
      (`TestRemoteImportBatchFilesNotSetInProduction`: `go/parser` AST
      walk over non-test `.go` files under `cmd/` and `internal/`
      verifying zero `KeyValueExpr` or assignment sets
      `RemoteImportBatchFiles`, with anti-vacuous floor confirming
      `go.mod`, `>= 100` files, and both production `NewWithOptions`
      call sites `cmd/testorama-srv/serve.go` and
      `internal/commands/full/serve.go` were scanned).
- [ ] 2.2 Update `TestRemoteImportMidStreamFailureFinalizesRun` in
      `internal/server/it_remoteimport_failure_test.go` to construct its
      server with `server.Options{IPRatePerMin: -1, RemoteImportBatchFiles: 20}`,
      generate `58` result files, set `failAfter = 56`, update expected
      counts (`20` landed on mid-stream failure, `20` on last batch
      frame, `58` after healed convergence), and keep both
      `60*time.Second` ceilings unchanged with a comment recording the
      measured warm `-race` timing and concurrency invariant (`W ∈ [1..16]`).
      Leave `TestRemoteImportFailureZeroBatchesStaysAbsent` and
      `TestRemoteImportStreamingBatches` untouched.

## 3. Mutation verification & lane gates

- [ ] 3.1 Verify every named mutant (`M1a`, `M1b`, `M2a`, `M2b`, `M3a`,
      `M3b`, `M3c`, `M3d`, `M4`) deterministically reds its pin in scratch
      edits and restore cleanly.
- [ ] 3.2 Run focused tests via the devtool (no raw `go test`, no nested
      `compile-slot.sh`; `TMPDIR="$HOME/.tmp-ci"`):
      - `just dev test '^(TestRemoteImportBatchFiles|TestRemoteImportMidStreamFailureFinalizesRun|TestRemoteImportFailureZeroBatchesStaysAbsent|TestRemoteImportStreamingBatches)$' ./internal/server`
      - Scratch concurrency legs setting `cfg.Imports.Concurrency = 16` and
        `cfg.Imports.Concurrency = 1` directly on `cfg` in
        `TestRemoteImportMidStreamFailureFinalizesRun` (note:
        `TESTORAMA_IMPORT_CONCURRENCY` is ignored by `importEnvConfig()` /
        `Imports.WithDefaults()`), each run via
        `just dev test '^TestRemoteImportMidStreamFailureFinalizesRun$' ./internal/server`,
        then restore `cfg.Imports.Concurrency` to default `6`
      - `TMPDIR="$HOME/.tmp-ci" bash scripts/stress-run.sh "$(nproc)" just dev test '^TestRemoteImportMidStreamFailureFinalizesRun$' ./internal/server`
        (recording the `stress:` report line)
      - `openspec validate fix-remoteimport-failure-batch-size --strict`,
        `build-deltas.py --check --root`, `bash scripts/check-vocabulary.sh`,
        `bash scripts/check-org-scope.sh`, `./devtool typos`, and `just dev lint`
        once at the end; confirm empty diff under `web/src/` and
        `internal/db/migrations/`.
