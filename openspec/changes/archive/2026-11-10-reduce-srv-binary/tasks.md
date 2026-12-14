# Tasks — reduce-srv-binary

## 1. Measure first (the anatomy)

- [x] 1.1 Baseline: `just build srv` = 43.38 MB / 719 packages; unstripped
      measurement twin + `go tool nm -size` per-package aggregation
      (`$TMPDIR/agg2.sh` — throwaway harness, not committed)
- [x] 1.2 Family table: s3 10.78 MB, credential chain ≈ 3.40 MB, pgx 3.59,
      otel+grpc 4.97, mcp family 2.39, transfermanager 0.32 (design.md)
- [x] 1.3 Root cause of the s3-client floor: sentry →
      `reflect.Value.MethodByName` → linker `reflectSeen` keeps every
      exported method of every reachable type (verified via
      `-ldflags=-dumpdep` + the 8-method hello-world control)
- [x] 1.4 `go version -m` module inventory: 19 aws/smithy modules at
      baseline, 12 after (chain family gone from the closure)

## 2. Candidate 1 — direct S3 client construction (shipped)

- [x] 2.1 `internal/storage/s3.go`: `openS3` builds the client from
      env-key static credentials + region fallback
      (`?region=` → `AWS_REGION` → `AWS_DEFAULT_REGION`); fail-closed
      errors naming both fixes (env keys / `?ambient=1`; region knobs)
- [x] 2.2 `?ambient=1` opt-in: `storage.SetAmbientConfigLoader` hook;
      registered from `internal/commands/full/storage_ambient.go` (the
      fat binary only — shared wiring, flagged in the lane report)
- [x] 2.3 Unit battery `internal/storage/s3_config_test.go`: env-key
      lane, region fallback order, missing-keys fail-closed naming both
      fixes, missing-region fail-closed, ambient loader honored
      end-to-end through `openS3`, ambient-without-loader names the
      flavor
- [x] 2.4 MinIO conformance through the DEFAULT lane (`t.Setenv` env
      keys; admin client off `LoadDefaultConfig`)
- [x] 2.5 Measured: 43.38 → 41.01 MB (−2.37 MB), 719 → 678 packages

## 3. Gates (the win is pinned)

- [x] 3.1 `cmd/testorama-srv/srv_test.go` closure guard bans the chain
      (`aws-sdk-go-v2/config`, `feature/ec2/imds`, `service/sts`,
      `service/sso`, `service/signin`); keep-list gains
      `aws-sdk-go-v2/service/s3` explicitly
- [x] 3.2 Size gate re-measured to the honest floor: 47 MB (baseline
      41.01 + ~15% growth headroom, same ratio as before)
- [x] 3.3 justfile `_build-srv` twin: closure grep extended with the
      chain; size constant 47 MB; gate messages updated
- [x] 3.4 srv suites green: closure + size + surface + sqlite-refusal +
      roles + notice + startup budget (live PG)

## 4. Candidate 2 — upx (measured, rejected)

- [x] 4.1 `upx` (NRV): 43.08 → 14.22 MB but readyz 741 ms > 500 ms
- [x] 4.2 `upx --lzma`: 43.08 → 10.61 MB but readyz 3,082 ms (6× over)
- [x] 4.3 No `_build-srv-upx` variant (the brief's "wins big AND startup
      holds" fails); rejection note in the justfile dispatcher comment;
      tradeoffs (AV scanners, coredump readability) in design.md

## 5. Candidate 3 — exclusion tags (arithmetic only, per brief)

- [x] 5.1 `srv-nomcp` ≈ −2 MB (mcp-go 1.37 + uritemplate 0.16 +
      jsonschema 0.86 symbols; jsonschema verified mcp-exclusive)
- [x] 5.2 otel-free ≈ −4–4.5 MB (otel 2.90 + grpc 2.07; grpc verified
      otel-exclusive)
- [x] 5.3 NOT implemented — fragmentation + surface loss is the owner's
      call; recommendation in design.md (stay one flavor)

## 6. Docs + spec

- [x] 6.1 `docs/how-to/configure-server.md`: env-key credentials section
      + `ambient=1` + flavor note
- [x] 6.2 `docs/how-to/serverless.md`: env-key note on the S3 bullet
- [x] 6.3 Spec delta: `specs/storage/spec.md` (credential construction
      requirement)
- [ ] 6.4 zensical nav: no new page — existing pages edited in place
      (nav unchanged)

## 7. Verification

- [x] 7.1 `just build srv` green with the new gates; line prints
      41.01 MB / 678 packages
- [x] 7.2 Storage suites: `just testf "S3|Storage|Open|Compress"
      ./internal/storage/` green (incl. live MinIO conformance)
- [x] 7.3 srv package suites green (closure/size/surface/startup)
- [x] 7.4 Fat binary compiles with the ambient registration
      (`just build dev`); commands/full tests green
- [ ] 7.5 `just check` — BLOCKED, pre-existing on HEAD: the full race
      suite fails in internal/server with TestLoginRateLimit*
      (5 tests, `401 want 429` — reproduced on a pristine `git archive`
      of HEAD, untouched by this lane) and
      TestDefectV2SuggestionOccurrences (same HEAD reproduction; the
      test file is mid-flight in the parallel defect-view lane in this
      worktree). Every package this lane touched is green under
      `-race -count=1` (storage, commands/full, cmd/testorama-srv,
      including the live-PG startup budget).

### Review verdict (claude-sonnet, GREEN 2026-11-10; closure mutation caught)

Task 5 done. The behavior change is LEDGERED as breaking-for-the-fat-
binary: the default S3 lane is env-key; IMDS/IRSA/shared-file
deployments add ?ambient=1 (fail-closed error names both fixes;
documented). Minors: the default lane ignores AWS_PROFILE/AWS_ENDPOINT_URL*
(unless ambient; one doc line added); ambientConfigLoader tests must
not run parallel; the empty-?region fall-through untested; the guard
substring bans intended.
