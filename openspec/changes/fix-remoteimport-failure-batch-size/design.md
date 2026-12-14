# Design — fix-remoteimport-failure-batch-size

Measured on tip `dce577be` (`~/.tmp-ci/ri-batch-spec-logs/`). Zero edits
under `web/src` (A18: code review alone) and zero migrations. Code cited
by symbol only (A4); both `60s` wait ceilings stay unchanged.

## 1. Measure, Sibling Audit & Concurrency Proof

- **Live red (`precut9`, `server-shard-2.log`)**:
  `TestRemoteImportMidStreamFailureFinalizesRun` timed out at `65.42s`
  under 4-shard `-race` load (`filesFetched = 523/600`, `resultsSoFar = 512`,
  `counts.imported = 256`), inside `(*Server).finalizeFailedImport` while
  `256` triage-consumer transactions contended on SQLite's write pool.
- **Baseline & sibling `-race -parallel=1` sweep (`measure-failure-alone-race.log`,
  `measure-siblings-race.log`, all 40 `TestRemoteImport*` tests)**:
  - `TestRemoteImportMidStreamFailureFinalizesRun` (`600` files x 2 jobs):
    `16.34s` solo cold (`~11.0s` warm; `15.16s` sweep; `14.38s`
    `precut9-alone-probe.log`) vs `60s` ceiling (`3.7x`–`4.2x` headroom)
    — the **only** tight-headroom remote-import test.
  - `TestRemoteImportStreamingBatches` (`300` files, default `256` batch):
    `6.38s` vs `180s` (`28.2x`) — **kept untouched** as the end-to-end
    production-default `256`-file batching pin.
  - `TestRemoteImportIdentityExecutorDerived` (`301` files, default `256`
    batch): `7.75s` vs `wait.Bound` `350s` (`45.2x`, Batch 3) — **kept
    untouched** as a second default-`256` multi-batch pin.
  - `TestRemoteImportFailureZeroBatchesStaysAbsent` (`5` files): `0.26s`
    solo / `0.43s` sweep vs `30s` (`70x`–`115x`). Remaining `36` siblings:
    `0.00s`–`2.67s` vs `15s`–`30s` (`9.3x`–`100x+`).
- **Concurrency proof for `(B=20, N=58, failAfter=56)`**:
  `importfmt.AllureResultsFormat` fetches via `orderedPool` with width
  `W` (`DefaultImportConcurrency = 6`, clamped to `[1, 16]`). Batch 1
  flushes when file `2*B + 1` emits to `Emitter.Add`; batch 2 flushes at
  `3*B + 1`. Because `failingAfterSource` fails the `(failAfter + 1)`-th
  HTTP body fetch across concurrent workers, the earliest walk-order file
  that can fail is `k_min = failAfter - W + 2` (so `(B=16, N=40, F=34)`
  gives `k_min = 30 < 34` under `W = 6` and can flake before batch 1
  flushes). With `B = 20, N = 58, F = 56`: `k_min = 58 - W >= 42 = 2*20 + 2`
  for every legal `W <= 16`; `N = 58 < 61 = 3*20 + 1` makes batch-2 flush
  impossible during the walk; `57 <= 58` guarantees the `500` fires; and
  `58 = 20 + 20 + 18` preserves the 3-batch partial-tail shape. Live
  `-race` probe setting `cfg.Imports.Concurrency` directly on `cfg`
  (`probe-b20-n58-f56-w16-w1-race.log`; `importEnvConfig()` sets
  `Concurrency = 6` so `TESTORAMA_IMPORT_CONCURRENCY` is a no-op):
  `9/9` PASS — `W = 6` `1.68s`–`1.83s` warm (`1.40s`–`1.67s` in
  `probe-b20-n58-f56-race.log`, `~0.8s`–`0.9s`/job, `~65x`–`75x`
  headroom), `W = 16` `1.56s`–`1.67s`, `W = 1` `1.69s`–`1.81s`.

## 2. Minimal Design (Zone: 4 files)

- `internal/server/middleware_auth.go`: add `RemoteImportBatchFiles int`
  to `server.Options` (mirroring `MCPSessionRatePerMin`; `<= 0` defaults
  fail-safely to `importfmt.DefaultStreamBatchFiles = 256`; `> 0` sets a
  custom test batch size). Stored via existing `Server.opt` in
  `internal/server/server.go`; zero production callers set it.
- `internal/server/routes_remoteimport.go`: add
  `resolveRemoteImportBatchFiles(opt int) int` returning `opt` if
  `opt > 0`, else `importfmt.DefaultStreamBatchFiles` (`256`). Pass
  `importfmt.StreamConfig{BatchFiles: resolveRemoteImportBatchFiles(s.opt.RemoteImportBatchFiles)}`
  to `importfmt.StreamFormat` inside `(*Server).runRemoteImport`. Crucial:
  `importfmt.StreamConfig.unbounded()` treats `BatchFiles < 0` as
  unbounded collection, so normalizing `<= 0` to `256` fails closed.
- `internal/server/routes_remoteimport_test.go` (`package server`): unit
  pin (`P1`) and production-caller AST guard (`P2`).
- `internal/server/it_remoteimport_failure_test.go`: construct server via
  `server.NewWithOptions` with `IPRatePerMin: -1` and
  `RemoteImportBatchFiles: 20`, `58` files, `failAfter: 56`; assert `20`
  landed on mid-stream failure and `58` on healed convergence; keep both
  `60*time.Second` ceilings unchanged (`P3`).

## 3. Acceptance — Pins & Named Mutants

| Pin | Behaviour verified (parallel-safe, unchanged ceilings) | Named mutant (must red the pin) |
|---|---|---|
| P1 | `TestRemoteImportBatchFilesDefaultZeroAndNegativeUse256`: `DefaultStreamBatchFiles == 256`; `resolveRemoteImportBatchFiles` maps `{0, -1, -256} -> 256` and `20 -> 20`; `importfmt.NewEmitter` fed `257` files with `opt ∈ {0, -1}` flushes `2` batches (`256`, `1`), never unbounded | `M1a`: pass `opt` raw into `StreamConfig` (`-1` triggers `unbounded()`, flushing `1` batch of `257`); `M1b`: return `!= 256` on `opt <= 0` |
| P2 | `TestRemoteImportBatchFilesNotSetInProduction`: `go/parser` AST walk of non-test `.go` under `cmd/` and `internal/` finds zero `KeyValueExpr` or assignment setting `RemoteImportBatchFiles`, with anti-vacuous floor asserting `go.mod`, `>= 100` files, and both production `NewWithOptions` call sites (`cmd/testorama-srv/serve.go`, `internal/commands/full/serve.go`) scanned | `M2a`: set `RemoteImportBatchFiles: 20` in `cmd/testorama-srv/serve.go`; `M2b`: point walk at empty dir (anti-vacuous floor reds) |
| P3 | `TestRemoteImportMidStreamFailureFinalizesRun` (`B=20, N=58, F=56`, `60s` ceilings unchanged, verified at `cfg.Imports.Concurrency ∈ {1, 6, 16}`): Job 1 errors (`import-failed`), run finishes immediately (`implicit-batch`) with `20` results and batch frame `imported == 20`; Job 2 converges on same run with `58` results | `M3a`: ignore `s.opt.RemoteImportBatchFiles` in `(*Server).runRemoteImport` (`58 < 256` lands `0` batches -> `testrunId == ""`); `M3b`: drop `(*Server).finalizeFailedImport` (run stays `live`); `M3c`: set `failAfter = 20` (`<= 2*B + 1 - 16 = 25`, so `k_max <= 36 < 42` for every `W ∈ [1, 16]` -> deterministically `0` batches landed, `testrunId == ""`); `M3d`: return `"UP-" + ids.New()` from `assignedImportRef` in `internal/server/routes_remoteimport.go` (Job 1 passes, Job 2 lands on a distinct run -> deterministically reds same-run retry convergence) |
| P4 | Unchanged `TestRemoteImportStreamingBatches` (`300` files, `RemoteImportBatchFiles == 0`, `>= 2` batch frames) + `TestRemoteImportFailureZeroBatchesStaysAbsent` (`5` files, `failAfter = 0`) remain green | `M4`: raise `resolveRemoteImportBatchFiles(0)` to `>= 300` or `-1` -> `TestRemoteImportStreamingBatches` reds (`got 1 batch frames`) |
