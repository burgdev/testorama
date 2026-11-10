# Design — reduce-srv-binary

## Measured anatomy (the "why is it >40MB" answer)

Baseline: `just build srv` = **43.38 MB** stripped (`-trimpath -s -w`,
CGO off, overlay dist stub), 719 packages, go1.27.3. Per-family linked
symbol weights (unstripped measurement twin, `go tool nm -size`, non-BSS —
BSS is virtual, not file bytes):

| family | linked symbols | verdict |
|---|---|---|
| `service/s3` (the API client) | 10.78 MB | **floor** — see reflect nuke below |
| credential chain: `config` 0.35 + `sts` 1.42 + `signin` 0.71 + `sso` 0.37 + `ssooidc` 0.45 + `imds` 0.10 | ≈ 3.40 MB | **sheddable** — pulled only by `LoadDefaultConfig` |
| `pgx` family | 3.59 MB | keep (PG-only flavor) |
| `otel` + `grpc` | 2.90 + 2.07 MB | candidate 3 (owner's call) |
| testorama (our code) | ~15.4 MB | the product |
| `transfermanager` | 0.32 MB | keep — multipart-above-8MB is documented behavior |
| `mcp-go` + `uritemplate` + `jsonschema` | 2.39 MB | candidate 3 (owner's call) |
| prometheus | 0.81 MB | keep (metrics contract) |

**The S3 client is a floor, not waste.** A hello-world linking the exact
same client construction (static creds + `NewFromConfig` + HeadObject)
keeps **8 methods** and weighs 11.68 MB. The real server keeps all
~140 S3 operations because `sentry-go.extractReflectedStacktraceMethod`
calls `reflect.Value.MethodByName`, and the Go linker's deadcode pass
(`reflectSeen`, cmd/link/internal/ld/deadcode.go) then keeps **every
exported method of every reachable type**. Verified via
`go build -ldflags=-dumpdep`: `*s3.Client` is marked `<UsedInIface>` and
every op method reachable from it. Defeating that (surgery on sentry, or
a hand-rolled S3 client) is out of scope: the official client is the
compatibility surface for AWS/R2/MinIO/B2.

## Candidate 1 — direct S3 client construction (SHIPPED)

`openS3` builds `aws.Config` directly: credentials from
`AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`/`AWS_SESSION_TOKEN` via
`aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(...))`;
region from `?region=` → `AWS_REGION` → `AWS_DEFAULT_REGION`. The chain
(`config.LoadDefaultConfig`) is opt-in via `?ambient=1`, injected through
`storage.SetAmbientConfigLoader` and registered from
`internal/commands/full` — the fat binary's command package — so the srv
closure (which bans `internal/commands/full`) links none of it.

Design decisions where the brief was open:

- **Fail closed, loudly.** Missing env keys (default lane) or
  `ambient=1` without the chain installed → error at `storage.Open`,
  naming both fixes. Never a silent anonymous-credentials 403: the
  server WRITES, anonymous S3 was never a real deployment.
- **Region now fails closed too.** The ambient chain resolved the region
  from shared files; the default lane has no files, so a deployment with
  no `?region=` and no `AWS_REGION`/`AWS_DEFAULT_REGION` failed late and
  opaquely before — it now fails at open with the knobs named. No
  working deployment regresses (env/query regions behave identically).
- **No credential query params.** The redaction code defends
  `secret_key=`-shaped URL params users invented, but the product law is
  "secrets never live in the file/URL" — env keys only.
- **`AWS_ENDPOINT_URL*`/`AWS_CA_BUNDLE` SDK env discovery** moved to the
  ambient lane; the product knob for endpoints is the documented
  `?endpoint=` parameter.

Measured result: **43.38 → 41.01 MB (−2.37 MB, −5.5%), 719 → 678
packages.** (The 3.40 MB chain symbol sum maps to 2.37 MB of file bytes —
symbol sums include tables/metadata that shrink sublinearly.)

## Candidate 2 — upx (MEASURED, REJECTED)

On the 43.08 MB stripped baseline, live-Postgres cold start measured by
the startup harness (budget: exec → readyz 200 in < 500 ms, pinned by
`TestSrvStartupBudget`):

| variant | size | exec → readyz |
|---|---|---|
| plain | 43.08 MB | **72–125 ms** |
| `upx` (NRV, default) | 14.22 MB | **741 ms — over budget** |
| `upx --lzma` | 10.61 MB | **3,082 ms — 6× over** |

upx wins big on size but the decompression cost lands before `main()` —
it cannot hide behind the listener-binds-first boot design. The brief's
condition ("if upx wins big AND startup holds, propose the flag") fails
on the second clause: no `_build-srv-upx` variant ships. Tradeoffs that
would have come with it, for the record: AV-scanner false positives on
packed binaries (a real problem for a self-hosted product operators
download), and coredumps/`dlv` see packed stubs, not the real layout.
A note in the justfile build dispatcher records the rejection so the
experiment is not re-run blind.

## Candidate 3 — exclusion tags (ARITHMETIC ONLY, owner's call)

Not implemented. Upper-bound saves (linked symbols on the NEW 41.01 MB
binary; `grpc` verified otel-exclusive and `jsonschema` verified
mcp-exclusive in the closure — both would shed whole):

| tag | sheds | symbols ≈ est. file | resulting size ≈ |
|---|---|---|---|
| `srv-nomcp` | mcp-go 1.37 + uritemplate 0.16 + jsonschema 0.86 | ~2.4 MB ≈ ~2 MB | ~39 MB |
| otel-free srv | otel 2.90 + grpc 2.07 | ~5.0 MB ≈ ~4–4.5 MB | ~36.5–37 MB |
| both | | ~7.4 MB ≈ ~6–6.5 MB | ~34.5–35 MB |

The fragmentation cost: two more flavors through the race suite and the
journey gates, and the thin binary loses the /mcp agent plane and/or the
otel export contract — product surfaces, not dead weight. Even both
tags leave ~35 MB (the s3 client floor + pgx + the product itself); the
original ≤20 MB dream predates the keep-list. Recommendation: stay at
one srv flavor; revisit only if the platform enforces a hard image cap
below ~35 MB.
