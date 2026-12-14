# Proposal: fix-remoteimport-failure-batch-size

<change type="fix-test-mechanics" scope="server, remoteimport, tests">Configure a small streaming batch size for mid-stream remote-import failure tests while pinning the 256-file production default</change>

## Why

In `precut9` (tip `dce577be`, `~/.tmp-ci/server-shard-2.log`),
`TestRemoteImportMidStreamFailureFinalizesRun`
(`internal/server/it_remoteimport_failure_test.go`) timed out at `65.42s`
under 4-shard `-race` load:
`never reached "error" within 1m0s; filesFetched:523/600, resultsSoFar:512, counts.imported:256`.
The job had already landed batch 1 (`256` results), held batch 2 (`256`),
triggered the non-transient HTTP `500` on file `524`, and entered
`(*Server).finalizeFailedImport` (`FinishTestRun`), where `256` per-event
triage-consumer transactions contended with run finalization on SQLite's
single write connection until the `60s` wait expired.

**Measure & audit on tip `dce577be` (clone `~/.tmp-ci/ri-batch-spec`, logs
`~/.tmp-ci/ri-batch-spec-logs/`, `GOFLAGS=-p=4 GOMAXPROCS=4`)**:

- **Root cause (test mechanics)**: `(*Server).runRemoteImport`
  (`internal/server/routes_remoteimport.go`) passes an empty
  `importfmt.StreamConfig{}` (`importfmt.DefaultStreamBatchFiles = 256`)
  into `importfmt.StreamFormat`, with no `server.Options` override. To
  cross two held-back batch boundaries (land batch 1, hold batch 2, fail
  assembling batch 3) and then verify healed same-run retry convergence,
  `TestRemoteImportMidStreamFailureFinalizesRun` must generate and serve
  `600` HTTP result files across two full jobs (~`1,120` fetches + `856`
  result ingests + two `FinishTestRun` passes).
  - Alone `-race` baseline (`measure-failure-alone-race.log`, load `0.62`):
    `16.34s` cold (including ~`5.3s` one-time `dbtemplate` build; `~11.0s`
    warm; `15.16s` in `measure-siblings-race.log`; `14.38s` in
    `precut9-alone-probe.log`) — only `3.67x`–`4.17x` headroom against
    the `60s` wait ceiling.
- **Full sibling audit (all 40 `TestRemoteImport*` tests across 6 files,
  `-race -parallel=1`, `measure-siblings-race.log`)**:
  - `TestRemoteImportFailureZeroBatchesStaysAbsent`
    (`it_remoteimport_failure_test.go`, `5` files, `failAfter = 0`):
    `0.26s` solo / `0.43s` sweep vs `30s` ceiling (`70x`–`115x` headroom).
  - `TestRemoteImportStreamingBatches` (`it_remoteimport_stream_test.go`,
    `300` files at default `256`-file batching): `6.38s` vs `180s`
    ceiling (`28.2x` headroom, `fix-server-red-set-2`). **Must remain
    unchanged** as the end-to-end production-default `256`-file batching
    pin.
  - `TestRemoteImportIdentityExecutorDerived`
    (`it_remoteimport_identity_test.go`, `300` results + `executor.json`
    at default `256`-file batching): `7.75s` vs `wait.Bound` `350s`
    (`45.2x` headroom, already hardened in `fix-test-mechanics-batch-3`,
    proven green under 20-hog saturated `-race` at `65.3s`). **Stays
    unchanged** as a second default-`256` multi-batch pin.
  - All other `36` `TestRemoteImport*` siblings (`it_remoteimport_test.go`,
    `it_remoteimport_stream_test.go`, `it_remoteimport_identity_test.go`,
    `it_remoteimport_maxfiles_test.go`, `it_remoteimport_refsalt_test.go`):
    `0.00s`–`2.67s` vs `15s`–`30s` ceilings (`9.3x`–`100x+` headroom).
  - `TestRemoteImportMidStreamFailureFinalizesRun` is therefore the sole
    `TestRemoteImport*` test with tight headroom.
- **Concurrency-safe batch/file sizing (and live `-race` probe)**:
  - `importfmt.AllureResultsFormat` fetches files through `orderedPool`
    (`internal/importfmt/parallel.go`) with concurrency `W`
    (`DefaultImportConcurrency = 6`, clamped to `[1, 16]` =
    `[MinImportConcurrency, MaxImportConcurrency]`). Under `W` in-flight
    fetches, `failingAfterSource`'s `(failAfter + 1)`-th HTTP body fetch
    can strike a walk-order file as early as `k_min = failAfter - W + 2`.
  - Batch 1 flushes when file `2*B + 1` emits to `Emitter.Add`; batch 2
    flushes at `3*B + 1`. A naive `(B=16, N=40, failAfter=34)` triple
    yields `k_min = 30 < 34 = 2*16 + 2` under default `W = 6` and can
    abort before batch 1 lands.
  - Choosing **`RemoteImportBatchFiles: 20`, `58` result files,
    `failAfter: 56`** satisfies `k_min = 56 - W + 2 >= 42 = 2*20 + 2`
    even at `MaxImportConcurrency = 16`, `N = 58 < 61 = 3*20 + 1` (batch
    2 can never flush during the walk for any `W`), `57 <= 58` (the 500
    always fires), and `58 = 20 + 20 + 18` (identical 3-batch
    partial-tail topology to `600 = 256 + 256 + 88`).
  - Live `-race` probes (`probe-b20-n58-f56-w16-w1-race.log`, setting
    `cfg.Imports.Concurrency` directly on `cfg` because
    `importEnvConfig()` initializes `Imports.Concurrency = 6` and
    `Imports.WithDefaults()` ignores `TESTORAMA_IMPORT_CONCURRENCY`,
    load `0.88 -> 1.37`): `9/9` PASS across `W = 6` (`7.61s` cold incl.
    `dbtemplate`; `1.68s`–`1.83s` warm, `3/3`), `W = 16` (`1.56s`–`1.67s`
    warm, `3/3`), and `W = 1` (`1.69s`–`1.81s` warm, `3/3`), alongside
    `probe-b20-n58-f56-race.log` (`W = 6` across all 13 env-driven runs:
    `1.40s`–`1.67s` warm -> `~0.8s`–`0.9s` per job, `~65x`–`75x` per-job
    headroom on the unchanged `60s` ceiling).
- **Fail-safe default nuance (`importfmt.StreamConfig.unbounded`)**:
  In `internal/importfmt/stream.go`, `StreamConfig.BatchFiles < 0`
  enables `unbounded()` (the whole-import collector path, disabling
  streaming). Normalizing `RemoteImportBatchFiles <= 0` to
  `importfmt.DefaultStreamBatchFiles` (`256`) inside
  `resolveRemoteImportBatchFiles` guarantees negative values fail closed
  to default `256`-file streaming and can never disable batching.

## Owner Requirements Table

| # | Dispatch ask (verbatim) | Absorption |
|---|---|---|
| 1 | Audit `it_remoteimport_failure_test.go`, `routes_remoteimport.go`, `server.go` (`Options`), and sibling `it_remoteimport_*_test.go` | Audited all 40 `TestRemoteImport*` tests (`measure-siblings-race.log`), `server.Options` (declared in `internal/server/middleware_auth.go`, stored in `internal/server/server.go`), and `(*Server).runRemoteImport`. Only `TestRemoteImportMidStreamFailureFinalizesRun` needs a smaller batch size; `TestRemoteImportStreamingBatches` and `TestRemoteImportIdentityExecutorDerived` keep default `256`. |
| 2 | Minimal fix: optional `server.Options.RemoteImportBatchFiles int` (`<= 0` -> `256`, zero prod change, pinned by unit test verifying `0` and `-1` resolve to `256` and zero prod callers set it), 60s ceiling UNCHANGED | Mirrors `MCPSessionRatePerMin` in Batch 5: adds `RemoteImportBatchFiles` to `server.Options` (`internal/server/middleware_auth.go`), `resolveRemoteImportBatchFiles` in `internal/server/routes_remoteimport.go`, unit + emitter + production-caller AST tests in `internal/server/routes_remoteimport_test.go`; both `60s` waits stay unchanged. |
| 3 | Reduce `it_remoteimport_failure_test.go` fixture while keeping a separate test pinning default 256-file batching unchanged | Reduces `TestRemoteImportMidStreamFailureFinalizesRun` to `RemoteImportBatchFiles: 20`, `58` files, `failAfter: 56` (`~1.58s` warm total, `~75x` per-job headroom, invariant across `W ∈ [1..16]`); keeps `TestRemoteImportStreamingBatches` untouched on default `256`. |
| 4 | Zero `web/src` diff (A18), zero migrations, concrete pins + mutants, MODIFIED delta on `test-strategy/spec.md` via rooted `build-deltas.py` | Zone is 4 Go files under `internal/server/`; zero `web/src` diff (code review alone), zero migrations; delta assembled and verified (`0` lost words). |

## What Changes

- **Server option & resolver (`internal/server/middleware_auth.go`,
  `internal/server/routes_remoteimport.go`)**:
  - Add `RemoteImportBatchFiles int` to `server.Options` in
    `internal/server/middleware_auth.go` (adjacent to
    `MCPSessionRatePerMin`).
  - Add `resolveRemoteImportBatchFiles(opt int) int` in
    `internal/server/routes_remoteimport.go` returning `opt` when
    `opt > 0` and `importfmt.DefaultStreamBatchFiles` (`256`) otherwise,
    and pass `importfmt.StreamConfig{BatchFiles: resolveRemoteImportBatchFiles(s.opt.RemoteImportBatchFiles)}`
    to `importfmt.StreamFormat` inside `(*Server).runRemoteImport`.
  - Zero production callers (`cmd/testorama-srv/serve.go`,
    `internal/commands/full/serve.go`, `server.New`) set the field.
- **Tests (`internal/server/routes_remoteimport_test.go`,
  `internal/server/it_remoteimport_failure_test.go`)**:
  - Add `internal/server/routes_remoteimport_test.go` (`package server`)
    pinning `resolveRemoteImportBatchFiles` for `0`, `-1`, `-256`, and
    `20`, verifying `importfmt.NewEmitter` flushes `256 + 1` (two
    batches, never unbounded) on `opt ∈ {0, -1}`, and guarding via Go
    AST scan that zero non-test files under `cmd/` or `internal/` set
    `RemoteImportBatchFiles`.
  - Update `TestRemoteImportMidStreamFailureFinalizesRun` in
    `internal/server/it_remoteimport_failure_test.go` to configure
    `server.Options{IPRatePerMin: -1, RemoteImportBatchFiles: 20}` with
    `58` result files and `failAfter = 56`, asserting `20` landed on
    failure and `58` after healed convergence, with both `60s` ceilings
    unchanged.
  - Leave `TestRemoteImportFailureZeroBatchesStaysAbsent` and
    `TestRemoteImportStreamingBatches` untouched.
- **Spec delta (`openspec/changes/fix-remoteimport-failure-batch-size/specs/test-strategy/spec.md`)**:
  - Modifies `### Requirement: Every timing bound states its margin and what it proves`
    in `openspec/specs/test-strategy/spec.md` via rooted
    `build-deltas.py` (`0` lost words).

## Impact

- **Zone (4 files, disjoint; zero `web/src/` diff per A18; zero
  migrations)**: `internal/server/middleware_auth.go`,
  `internal/server/routes_remoteimport.go`,
  `internal/server/routes_remoteimport_test.go`,
  `internal/server/it_remoteimport_failure_test.go`.
- **Production behaviour**: zero change (`RemoteImportBatchFiles` is
  unset by every production caller and defaults fail-safely to
  `importfmt.DefaultStreamBatchFiles = 256`).
