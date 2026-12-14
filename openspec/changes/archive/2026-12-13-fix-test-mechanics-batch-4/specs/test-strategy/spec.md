# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: The tiers and what each may depend on

The strategy SHALL name the test tiers (unit, integration, web unit,
journey, visual, on demand) and, for each, what a test in it may depend
on, what it SHALL NOT depend on, and its shape. The shape of a web
unit pin that reads a style block SHALL bind what it asserts to the
rule that holds it (the selector, the media prelude when the rule
stands under one, and the declaration in that rule's body, read by a
parse of the rules), never to a window of characters measured from
another rule: a window pins the length of whatever stands between the
two, a comment included. The same law binds a regular expression over
the file's text, a window by another name: it matches wherever the
characters stand (in a comment, under a media prelude, after the last
style tag) and stays green while the rule it means is gone from where
the reader sees it; fix-test-mechanics-batch-2 re-cuts the seven rows
of the cluster audit's step table the first sweep left (the day's
micro re-cut the eighth). `fix-test-mechanics-batch-3` finishes the cluster audit's CSS sweep,
re-cutting its remaining CSS regular expressions (seventeen SFC rule
rows, two SFC negative style checks and five theme-block slices) to
the parsed rule reader so zero CSS regular expressions remain in that
file.
 The kinds SHALL be
defined by what a test does, not by the tier that runs it: a test that
starts a child process, opens a socket, reads a database file or a
container, or reads the wall clock as an input is an integration test
whichever recipe runs it (Tier 1's Go sweep runs both kinds). A unit
test SHALL NOT depend on the network, a child process, the wall clock
or another test's order. A web unit spec that mounts a view opening a live transport or
rendering a lazy async child SHALL stub the transport's network call
(restored per L8) and pre-import or settle the lazy child before
snapshotting a call-count baseline, so neither an unstubbed network
fallback nor a cold dynamic import racing the baseline can flip a
cadence count under load or under isolated `-t` execution
(`fix-test-mechanics-batch-3`, `reportBackgroundLoading.spec.ts`). An integration test SHALL use only resources it owns (a
temp directory, an ephemeral port, a baseline-copy database, a process
or container it started) and SHALL NOT depend on a shared server, a
fixed port, the demo's state directory or a sibling's state. An integration test that starts a server subprocess SHALL bind `:0`
directly in the child and read the assigned URL from the child's own
startup banner rather than probing a port with bind-and-close
(`freePort`) and polling `/api/v1/health` on the closed port (which
opens a TOCTOU window where a concurrent package's `httptest.NewServer`,
such as `cmd/devtool`'s `seedStub`, receives that freed odd ephemeral
port and catches the neighbour's health probe); an intentional
dead-to-live retry test that must reuse one address SHALL still wait
for its own child's startup banner before sending HTTP probes (failing
fast on early child exit), health checks SHALL verify both child
liveness and the server's `{"status":"ok"}` JSON envelope, and test
stubs such as `seedStub` SHALL answer `404` (never `200`) on unknown
routes while recording the request's `User-Agent`
(`fix-test-mechanics-batch-4`: `cmd/testorama/*_test.go`,
`cmd/devtool/seed_scratch_test.go`). A journey
and a visual test SHALL run against the recipe's scratch server with
one worker and no retries.

#### Scenario: An integration test boots its own world
- **WHEN** an integration test needs a server, a database or storage
- **THEN** it starts them itself on an ephemeral port under
  `t.TempDir()`, and calls `t.Parallel()` only when it owns all of
  that state

#### Scenario: A test reaches outside its kind
- **WHEN** a test that is meant as a unit test opens a network
  connection or starts a process (so it is an integration test), or an
  integration test reads a fixed port
- **THEN** the review returns a fix verdict naming the dependency and
  the kind it breaks or the one it should be declared as

#### Scenario: The journeys share the scratch server
- **WHEN** the journey suite runs
- **THEN** every journey walks the recipe's seeded scratch server with
  one worker and zero retries, and none depends on a port other than
  the recipe's

#### Scenario: A comment grows between two rules
- **WHEN** a web unit pin fails on a landed change that moved no rule
  the pin names (a comment grew between the base rule and the rule the
  pin read by a window), and the product computes the landed ruling at
  every tier
- **THEN** the red is ruled a stale pin and re-cut to the landed ruling
  with the source line that holds it cited; the re-cut pin is shown
  green with the rules unmoved, whatever the comment between them, and
  red under a named mutant that moves the rule's media, deletes its
  declaration or drops its items' align; the product is never moved
  back to satisfy a window

#### Scenario: The text still carries the rule
- **WHEN** a web unit pin matched a rule by a regular expression over
  the file's text and a landed change moves that rule under a media
  prelude, or leaves its text in a comment while the live rule changes
- **THEN** the pin is re-cut to the rule's parse; the re-cut pin is
  shown green with the rule unmoved and red under the named mutant
  the regular expression passed

#### Scenario: A lazy child or unstubbed transport races a unit baseline
- **WHEN** a web unit spec snapshots an API call count under fake
  timers while a lazy async child's cold import or an unstubbed live
  SSE `fetch` is still in flight
- **THEN** the spec pre-imports and settles the lazy child before the
  snapshot and stubs `fetch` (restored in `afterEach`), so every cell
  passes in whole-file, isolated `-t`, shuffled and saturated runs,
  and removing the cadence timer reds the cadence cell instead of
  passing on a network-failure fallback

#### Scenario: A child-server test binds an ephemeral port directly instead of probing and closing one
- **WHEN** an integration test starts a server subprocess beside
  concurrent packages binding ephemeral loopback ports in Tier 1
- **THEN** the child binds `:0` atomically and announces its bound URL
  on its startup banner before any health probe is sent (an allowlisted
  fixed-address dead-to-live retry test still waits for its child's
  banner before probing), health waits fail fast if the child exits and
  verify the expected health payload, a static guard prevents
  un-allowlisted bind-and-close server boots, and test stubs return
  `404` recording `User-Agent` on unknown routes so no stray probe can
  false-green a neighbour or poison another package's stub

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
`internal/auth/auth_fixes_test.go`).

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
