# Reduce the testo-server binary: direct S3 client construction (env-key credentials by default)

Owner's question, recorded verbatim:

> Why is testo-server still >40MB. Can it be reduced?

This change answers it with measurements and ships the one reduction that
keeps every documented credential source working: the S3 client is built
directly from static env credentials (the product's "secrets stay in env"
law) instead of the AWS SDK's ambient discovery chain, with the full chain
available behind `?ambient=1`.

## Why

The serverless flavor (`bin/testo-server`, `just build srv`) is the
product's cold-start surface — image pull + sandbox dominate real cold
starts, and the binary is the artifact operators cache. Measured anatomy
(43.38 MB stripped, 719 packages, go1.27.3):

- `service/s3` ≈ **10.8 MB of linked symbols** — the S3 API client itself.
  This is a FLOOR, not waste: `sentry-go` calls
  `reflect.Value.MethodByName`, which makes the Go linker keep **every
  exported method of every reachable type** (`reflectSeen` in
  cmd/link deadcode) — so all ~140 S3 operations stay linked no matter
  which six we call. Verified: a hello-world linking the identical client
  shape keeps 11 methods; the real server keeps 140 because of the
  reflect nuke, and defeating that is out of this change's scope.
- **Credential-chain-only machinery ≈ 3.2 MB of linked symbols**:
  `config` (0.35) + `feature/ec2/imds` (0.10) + `service/sts` (1.28+0.08)
  + `service/sso` (0.30+0.07) + `service/ssooidc` (0.32+0.07) +
  `service/signin` (0.53+0.15) — all pulled in exclusively by
  `config.LoadDefaultConfig` in `openS3`. None of it is needed when the
  keys come from env, which is where the product already tells operators
  to put them ("Secrets never live in the file — keys and tokens stay in
  env").
- `transfermanager` ≈ 0.32 MB — small, and multipart-above-8MB is
  documented behavior (docs/explanation/specs/03-storage.md §Abstraction);
  kept.

## What Changes

- **`internal/storage/s3.go`**: `openS3` builds the client directly —
  credentials from `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`/
  `AWS_SESSION_TOKEN` via `aws.NewCredentialsCache(
  credentials.NewStaticCredentialsProvider(...))`, region from
  `?region=` → `AWS_REGION` → `AWS_DEFAULT_REGION`. No ambient discovery
  by default: missing env keys fail closed at open with an error naming
  both fixes (set the env keys, or opt into `?ambient=1`).
- **`?ambient=1` opt-in** on the storage URL restores today's full
  `LoadDefaultConfig` chain (env, shared config/credentials files, IMDS
  instance profiles, web identity, ECS container credentials, SDK env
  endpoint/CA discovery) — no documented source is silently dropped, it
  moves behind one query knob. The loader is injected via
  `storage.SetAmbientConfigLoader`, registered by
  `internal/commands/full` (the fat binary's command package) so the srv
  flavor links none of it.
- **Closure + size gates tightened**: the srv closure guard (srv_test.go
  + justfile) now also bans `aws-sdk-go-v2/config`, `feature/ec2/imds`,
  `service/sts`, `service/sso(oic)`, `service/signin` from the flavor's
  dependency closure, pinning the win; the size gate is re-measured to
  the honest new floor.
- **`just build srv-upx`** (measure-first, opt-in variant): `upx --lzma`
  on the stripped binary, off by default — the lane ships the plain
  binary. Tradeoffs (AV scanners, coredump readability, decompression
  cost vs the 500 ms readyz budget) measured and documented below.
- **Exclusion tags measured, NOT implemented** (owner's call): the
  arithmetic for a `srv-nomcp` tag and an otel-free srv flavor is
  recorded in design.md; the fragmentation cost (two flavors to test,
  feature loss in the thin binary) is not this lane's decision to make.

## Impact

- `internal/storage/` (client construction + tests),
  `internal/commands/full/storage_ambient.go` (loader registration —
  shared wiring, flagged), `cmd/testorama-srv/srv_test.go` (gates),
  `justfile` (closure grep + upx variant), docs (configure-server.md
  credential section, serverless.md), `openspec/changes/reduce-srv-binary/`.
- Behavior: env-key deployments (the documented default posture) work
  identically. Deployments relying on shared files / IMDS / container
  credentials must add `?ambient=1` — the failure without it is a loud
  boot-time error naming the knob, never a silent 403.
- go.mod unchanged (config stays a dependency: ambient lane + tests).
