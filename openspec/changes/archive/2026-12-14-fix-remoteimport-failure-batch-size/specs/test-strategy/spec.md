# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: Every timing bound states its margin and what it proves

Every timing bound that a change adds or widens in a test SHALL state
its margin and what it proves (existing bounds are grandfathered: the
Go tests hold about 544 literal bounds without the comment, ledgered,
not swept):
at its definition, a comment names the quiet-host measurement it is a
multiple of and the fact it proves (a timeout, a budget, a deadline, a
retry limit). A clock that is not the oracle under test SHALL be set
wide enough that it cannot be the thing that ends the scenario on a
saturated box. A bound declared through the one wait helper (the
test-only package `internal/testutil/wait`) SHALL carry its quiet time
and its multiple in its declaration; the helper SHALL record the
measured time and SHALL NOT fail a passing wait on it. A PRODUCT time
bar (a latency the product claims, asserted by a test) SHALL be
asserted in the build that measures the product, the non-race build,
and under the race detector SHALL be recorded without assertion: a
race build measures the detector's overhead, so a bar widened for it
is an arbitrary number. The clause binds product bars added or widened
from `fix-load-class-reds` (2026-11-29) on; the race-build bars already in the tree
(importfmt's perf smoke, the srv startup budget, the soaks) are
ledgered, not swept. The reading that turns the margin into the
product's problem (half the bar, quiet, in the non-race build) SHALL
route the reading to the product's owner as a product fix, never into
a wider bar. A server integration test that passes alone and fails only under
parallel shards or CPU saturation is a load-class defect of the test,
never a reason to widen a literal deadline blindly: a short wall-clock
expiry race converts to an explicit state transition (a far-future
expiry asserted live, then backdated for the sweep), a sequential
flood against a refilling token bucket converts to a barrier-aligned
concurrent wave followed by a `wait.For` refill wait, and a raw
deadline loop on a multi-batch wait converts to `wait.For` declaring
measured `Quiet` and `Multiple`; each fix is verified under
`scripts/stress-run.sh` with its `stress:` report line recorded
(`fix-test-mechanics-batch-3`:
`TestRemoteImportIdentityExecutorDerived`,
`TestTriageMuteExpiryAutoLifts`, `TestTrackerWebhookFloodGuardE2E`). Where a server rate-limiter test already has a configurable rate cap
option (`server.Options.IPRatePerMin`), a throughput-dependent flood
test against a high production rate (`600/min`, whose `720`-request
sequential loop fails below `60.0 req/s` under `-race` shards or
2-vCPU CI runners) SHALL configure a small cap (e.g. `IPRatePerMin: 6`,
`0.1 req/s` refill, `0.2 req/s` 12-request cliff — 300x margin) and
pin pre-cap `401` reach, `429` + `Retry-After` + `rate-limited`
envelope refusal, and cross-IP isolation (`TrustedProxies` +
`X-Forwarded-For`) while a frozen-clock unit pin verifies the zero
default installs `auth.DefaultIPPerMin` (`600`)
(`fix-test-mechanics-batch-4`: `TestIPRateLimitHammerIntegration` in
`internal/server/it_auth_fixes_test.go`,
`TestIPRateLimitDefaultZeroUsesDefaultIPPerMin` in
`internal/auth/auth_fixes_test.go`). The same configurable-cap law binds the hosted `/mcp` plane's two
rate-limit integration tests (`fix-test-mechanics-batch-5`:
`internal/server/it_mcp_test.go`, `internal/server/routes_mcp.go`,
`internal/server/middleware_auth.go`): `server.Options.MCPSessionRatePerMin`
(zero or negative defaulting fail-safely to `mcpPerMin = 240`, pinned by a
frozen-clock unit test) pairs with `server.Options.IPRatePerMin` so
`TestMCPHostedSessionRateLimit` configures a tiny per-session cap
(`MCPSessionRatePerMin: 6`, `N = 12`, `0.20 req/s` cliff vs the old
`20.0 req/s` cliff) while verifying per-session isolation, and
`TestMCPHostedPreAuthRateLimitReplay` configures tiny caps preserving the
production `IPRatePerMin > MCPSessionRatePerMin` asymmetry
(`IPRatePerMin: 8`, `MCPSessionRatePerMin: 4`, `N = 16`, `0.267 req/s`
cliff vs the old `310.0 req/s` cliff) with `TrustedProxies` +
`X-Forwarded-For` isolation so both pre-auth 429 replay AND gate order
(`mcpAuthorize` before the session bucket) stay pinned under one-core
contention. The same configurable-size law binds mid-stream remote-import failure
integration testing (`fix-remoteimport-failure-batch-size`:
`internal/server/middleware_auth.go`,
`internal/server/routes_remoteimport.go`,
`internal/server/routes_remoteimport_test.go`,
`internal/server/it_remoteimport_failure_test.go`):
`server.Options.RemoteImportBatchFiles` (zero or negative defaulting
fail-safely to `importfmt.DefaultStreamBatchFiles = 256` so a negative
value never activates `importfmt.StreamConfig`'s unbounded collector
mode, pinned by a unit test and a production-caller AST guard verifying
zero production callers set the option) SHALL allow
`TestRemoteImportMidStreamFailureFinalizesRun` to configure a small
streaming batch size (`RemoteImportBatchFiles: 20`, `58` result files,
`failAfter: 56` — mathematically guaranteeing batch 1 lands and batch 2
stays held across every legal `importfmt` concurrency `1..16` while
preserving the 3-batch partial-tail shape and the unchanged `60s`
ceiling) instead of serving `600` files twice at the `256`-file
production default, while a separate end-to-end integration test
(`TestRemoteImportStreamingBatches`) stays untouched on the default
`256`-file batch size.

#### Scenario: A budget is read where a kind was expected
- **WHEN** a test observes a breach kind and leaves a job budget at its
  default
- **THEN** the saturated run reads a clock breach instead of the kind,
  and the test is a load-class defect to fix

#### Scenario: A bound is added or widened
- **WHEN** a change adds or widens a timing bound
- **THEN** the bound's comment states the measured quiet time, the
  multiple and what it proves, and the review checks the three

#### Scenario: A bound declared through the helper
- **WHEN** a change adds or widens a timing bound through the one wait
  helper
- **THEN** the declaration names what the bound proves, its quiet time
  and its multiple, a declaration without them is refused, and the
  measured time is logged without failing a passing wait

#### Scenario: A product bar runs under the race detector
- **WHEN** a test carrying a product time bar runs at `-race`
- **THEN** it records its reading with the build's name and skips the
  bar's assertion, naming the detector's overhead, and it never passes
  on the unasserted bar

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading rises above half the
  product bar
- **THEN** the reading goes to the product's owner as a product fix,
  and the bar stays where the product claim put it

#### Scenario: A server integration test reds only under parallel shards or the rig
- **WHEN** a server integration test passes alone and fails under
  parallel shards or `scripts/stress-run.sh` on a raw deadline, a
  short wall-clock expiry race or a sequential flood outpaced by
  bucket refill
- **THEN** the test converts to `internal/testutil/wait` with
  measured `Quiet` and `Multiple`, an explicit state transition or a
  barrier-aligned concurrent wave (never a blindly widened literal
  deadline or fixed sleep), and passes under `scripts/stress-run.sh`
  with its `stress:` report line recorded

#### Scenario: A pre-auth rate-limit integration test configures a small cap instead of racing a 600/min refill
- **WHEN** a pre-auth per-IP rate-limit integration test runs under
  `-race` shards or a CPU-contended 1–2 vCPU runner where a sequential
  flood against the production cap drops below the request rate its
  refill allows
- **THEN** the integration test configures a small per-IP rate cap
  (instead of racing the production 600/min refill) so the flood
  exhausts the burst within a stated wall-clock bound that carries its
  measured margin (twelve requests against a six-per-minute cap hold
  a bound of sixty seconds — over 200 times even the 1-core-contended
  reading, a throughput cliff 300x lower than the production 600/min
  shape), and
  verifies pre-cap `401` reach, `429` refusal carrying `Retry-After`
  and the `rate-limited` envelope, and unthrottled traffic from a
  second client IP behind the trusted proxy, while a frozen-clock
  unit pin proves the zero default enforces the production `600/min`
  cap, keeping the integration test parallel-safe

#### Scenario: Hosted MCP rate-limit integration tests configure tiny caps preserving gate-order asymmetry
- **WHEN** `TestMCPHostedSessionRateLimit` and
  `TestMCPHostedPreAuthRateLimitReplay` run under one-core contention
  where sequential request rates fall below the production `20.0 req/s`
  or `310.0 req/s` refill cliffs
- **THEN** `TestMCPHostedSessionRateLimit` configures
  `server.Options.MCPSessionRatePerMin: 6` (`N = 12`, `0.20 req/s` cliff)
  and verifies pre-cap reach, `429` + `Retry-After` + `rate-limited`
  shape, and an unthrottled second session, while
  `TestMCPHostedPreAuthRateLimitReplay` configures `IPRatePerMin: 8` and
  `MCPSessionRatePerMin: 4` (`N = 16`, `0.267 req/s` cliff, preserving
  `IPRatePerMin > MCPSessionRatePerMin` so inverting gate order in
  `handleMCP` reds on the session limiter) with cross-IP isolation, and a
  frozen-clock unit pin verifies `MCPSessionRatePerMin <= 0` installs the
  production `240/min` cap

#### Scenario: Mid-stream remote-import failure test configures a small batch size while default 256-file batching stays pinned
- **WHEN** `TestRemoteImportMidStreamFailureFinalizesRun` runs under
  parallel `-race` shards where serving `600` result files across two
  jobs at the `256`-file production batch default exceeds its `60s`
  ceiling
- **THEN** the test configures `server.Options.RemoteImportBatchFiles: 20`
  over a `58`-file fixture with `failAfter: 56` (keeping the `60s`
  ceiling unchanged and preserving batch 1 landed, batch 2 held,
  failure assembling batch 3, immediate run finalization, and healed
  same-run retry convergence across every legal concurrency `1..16`),
  while unit tests verify `RemoteImportBatchFiles <= 0` (`0` and `-1`)
  resolves fail-safely to `importfmt.DefaultStreamBatchFiles` (`256`,
  never unbounded) and zero production callers set the option, and
  `TestRemoteImportStreamingBatches` continues pinning default
  `256`-file streaming end to end
