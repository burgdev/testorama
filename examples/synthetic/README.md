# synthetic — the scale fixture generator

`gen` emits Allure2-results directories shaped like a real large CI run:
thousands of results, deep hierarchy, setup/teardown stages, metrics and
descriptions, mixed small/medium/large attachments with a controlled
duplicate fraction, and retry chains — fast enough that the default
~1 GB run generates in **well under a minute** (measured: 1.01 GiB in
12.5 s on the dev box).

```sh
go run ./examples/synthetic/gen                       # 4000 results, ~1GB, seed 1
go run ./examples/synthetic/gen -retries 3 -seed 7    # flaky retry chains
go run ./examples/synthetic/gen -results 10000        # same ~1GB budget, more cases
go run ./examples/synthetic/gen -series nightly -run 1..N  # a believable series
```

Measured on the dev box (proof, 2026-11-21): the default run generates
in **8.4 s** (945 MiB, 110+ MB/s); ingesting it (4000 results, ~1 GB
zipped+POSTed, sqlite) takes ~2.5 min via `testo upload` and ~22 s via
`testo run` live-streaming a 600-case run.

Stdlib only, one binary, fully deterministic: the same
`-seed` (+ `-series`/`-run`) and flags reproduce the run byte-for-byte,
so reruns verify storage dedup without noise.

## The model

**One run.** `-results N` logical test cases, each a stable identity:
name, package path, `historyId`/`testCaseId`, hierarchy labels
(`parentSuite > suite > subSuite` + a dotted `package` for depth 3-6,
`epic > feature > story` behaviors), owner/severity, and — for the
failing ones — a stable failure identity: kind (assertion / panic /
setup cascade), message, and a go-style trace (goroutine headers,
`file.go:line` frames with pc offsets, vendored module-cache frames,
repeated raise chains; testify shapes put `Error Trace:` frames FIRST).
Identities are **unique per series, assertion-guarded**: the case count
equals `-results` exactly — no phantom retries from name collisions.

**Statuses.** `-failrate` (band 0-0.20) and `-skiprate` (0-0.05) are
AROUND-targets, not pins: the rest passes.

**Attachments.** Every attempt carries a KB text log and a long-CSV
metrics carrier (`metric,value,unit`); `-image-every N`th case a medium
image (100 KB-5 MB, PNG magic), `-video-every N`th a large video
(10-80 MB, MP4 magic). `-dupfrac` of the images reuse one of a few
BASE images — byte-identical files under distinct names — so the
storage dedup finds SOME duplicates, never all. Binary bytes come from
seeded pattern buffers tiled with per-image rotations: no crypto, no
per-pixel work, memcpy speed.

**Retries.** `-retries K` (0-3) grants up to K retries — a chain
carries at most K+1 attempts. Flaky tests retry UNTIL THE TEST PASSES
(failed, failed, … passed); a minority exhausts K and stays failed.
Attempts share `historyId` but never `(start, stop)` and never bytes —
the clone-skip law: identical historyId+start+stop never duplicates.

**Budget.** `-budget` (default 1 GiB) caps attachment bytes: as
`-results` grows, the heavy classes thin out so the byte total stays
near the cap while the case count grows (see the table).

**Series.** `-series NAME -run N` produces run-to-run continuity:

- a persistent **core** failing set — same tests, same traces (rare,
  rule-bound jitter: numeric line drift anywhere, frame swaps only
  between the top-3/bottom-3 surviving anchors) → the SAME defects
  recurring, occurrence counts growing run over run;
- **churn** as onset+duration intervals — a new defect opens, persists
  a few runs, heals (never a per-run flicker); new churn defects differ
  in WORDS, not numbers, so they group as their own defects;
- a stable **flaky** population whose luck redraws per run;
- per-run constants (one serial of `-serials`, one platform) and a
  fixed-past clock (2026-11-01 anchor; never future timestamps);
- `executor.json` `buildOrder` advances with `-run`.

## Flags

| flag | default | meaning |
|---|---|---|
| `-out DIR` | `synthetic-results` | output dir (must be empty; `-force` removes) |
| `-seed N` | `1` | PRNG seed — same seed + flags = same bytes |
| `-results N` | `4000` | logical test cases (retry attempts add files) |
| `-failrate F` | `0.12` | failed+broken around-target, band 0-0.20 |
| `-skiprate F` | `0.03` | skipped around-target, band 0-0.05 |
| `-serials N` | `8` | serial pool size (run draws one, constant per run) |
| `-platforms A,B,C` | `linux,darwin,windows` | platform pool (run draws one) |
| `-dupfrac F` | `0.10` | fraction of images reusing a base image |
| `-retries K` | `0` | max retries per chain (chain ≤ K+1 attempts) |
| `-budget B` | 1 GiB | attachment byte cap (approximate; 0 = uncapped) |
| `-image-every N` | `8` | medium image per Nth case (0 = off) |
| `-video-every N` | `500` | large video per Nth case (0 = off) |
| `-series NAME` | — | fixes a stable test universe across `-run` |
| `-run N` | `1` | run index in the series (clock, churn, flaky luck) |
| `-churn F` | `0.015` | per-run churn share (onset+duration intervals) |
| `-start MS` | seed-derived | run start, unix ms (fixed-past default) |
| `-quiet` | — | suppress the summary |

## Sizing (defaults, seed 1)

| `-results` | budget | on disk | images | videos | files | gen time |
|---|---|---|---|---|---|---|
| 1000 | 1 GiB | ~0.5 GiB | ~140 | 2 | ~2100 | ~2 s |
| 4000 | 1 GiB | **945 MiB** | 572 | 8 | ~12.6k | **8.4 s** |
| 10000 | 1 GiB | 840 MiB | 358 (thinned) | 15 | ~20.4k | 3.4 s |
| 2000 | 48 MiB | ≤ 48 MiB | 16 | 0 | ~4k | ~2 s |

The cap is APPROXIMATE: the tuner grows `-image-every`/
`-video-every` until the plan's estimate fits (then fine-walks back
down to land near the cap) and the runtime guard hard-stops heavy
writes at the cap — but the per-result log + metrics carriers
(~5.4 KB/result, included in the plan, exempt from the guard) can
push the total a few percent past `-budget` when draws run hot.
Log-uniform sizes vary ±15% around the plan — "around 1 GB", by
design.

## Ingesting the fixture

Batch upload of a finished directory (zip + one POST):

```sh
just upload -- -a http://127.0.0.1:PORT -p synthetic \
  -R synthetic-seed1 -d ./synthetic-results
```

Live streaming — `testo run` WRAPS the generator (results upload while
they are written; the generator streams file-by-file):

```sh
just build
TESTORAMA_RESULTS=/tmp/synthetic-live ./bin/testorama run \
  -a http://127.0.0.1:PORT -p synthetic -R synthetic-live-1 \
  -d /tmp/synthetic-live -- \
  go run ./examples/synthetic/gen -out /tmp/synthetic-live -seed 42
```

A series (the believable history): generate runs 1..N, upload each with
`-R nightly#N`; the same defects recur (growing occurrence counts),
churn opens and heals a few, flaky chains land as retries.

## Vocabulary

`testrun` / `testcase` everywhere — including the generated content.
