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
one worker and no retries. A server integration test that asserts read-only handler behaviour by
bracketing unfiltered whole-table row counts (`audit_log`,
`event_outbox`, and mutation tables) plus row checksums (`d0Snapshot`
and `d0Settle` in `internal/server/it_defectview_d0_test.go`, booted
through `newTriageEnvRaw` in `internal/server/it_triage_test.go`) SHALL
boot its server with `config.RoleAPI` (so `ops.Registry` background
maintenance jobs such as `analytics-rollup`, `audit-prune`,
`state-snapshot`, `usage-refresh`, `milestone-pull`, `quota`, and `gc`
never start and cannot write `job.run` audit rows or `job.finished`
outbox events across the bracket) while keeping `triage.Consumer` live
and `d0Snapshot` completely unfiltered, with `d0Settle` asserting
`RunsJobs() == false` up front (`fix-test-mechanics-batch-6`).
Route-table tenancy, isolation, and RBAC matrices (`foreignMatrixRows`
in `internal/server/it_foreign_id_matrix_test.go`, shared by
`TestForeignIDMatrixIT` and `TestSecurityTenancyMatrixPostgres`, plus
`sweepBodies` in `internal/server/it_security_sweep_internal_test.go`,
shared by `TestSecuritySweepForeignProjectIsolation`,
`TestOrgsCrossOrgRouteSweep`, and `TestRBACRouteTableRoleColumns`)
SHALL NOT depend on live public DNS hostnames such as `example.com` in
remote-import or schedule probe URLs: every such probe body SHALL carry
a literal IP host (zero DNS), using non-private RFC 5737 documentation
IP literals (such as `198.51.100.1`) for parameterized ownership probes
and private loopback literals (such as `127.0.0.1:1`, synchronously
SSRF-refused before enqueue) for non-parameterized project-enqueue
probes (`POST /remote-import`, `POST /schedules`), pinned by in-test
literal-IP guards (`fix-test-mechanics-batch-6`).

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

#### Scenario: Read-only snapshot brackets run on an API-role server without filtering audit or outbox rows
- **WHEN** `TestDefectD0CaseRuns` or `TestDefectD0PatternPreview` runs
  under saturated parallel `-race` shards past the 5 s and 15 s
  `ops.Registry` boot and poll windows
- **THEN** `newTriageEnvRaw` boots `config.RoleAPI` (`RunsJobs() == false`),
  `d0Settle` fails fast if `RunsJobs()` is true and drains
  `triage.Consumer` before bracketing, zero background `job.run` or
  `job.finished` rows can race the read-only bracket, and `d0Snapshot`
  remains completely unfiltered so any rogue `audit_log`,
  `event_outbox`, or `defects` write inside `handleDefectCaseRuns` or
  `handleDefectPatternPreview` reds deterministically

#### Scenario: Tenancy, isolation, and RBAC matrix probes carry DNS-free IP literals without enqueueing outbound fetches
- **WHEN** `TestForeignIDMatrixIT`, `TestSecurityTenancyMatrixPostgres`,
  `TestSecuritySweepForeignProjectIsolation`, `TestOrgsCrossOrgRouteSweep`,
  or `TestRBACRouteTableRoleColumns` runs offline or during a host DNS
  outage
- **THEN** every remote-import and schedule probe URL in
  `foreignMatrixRows` and `sweepBodies` carries a literal IP host (zero
  DNS): parameterized ownership probes use a non-private RFC 5737 IP
  literal (`198.51.100.1`, admitted by `netguard.Guard`), project-level
  enqueue probes (`POST /remote-import`, `POST /schedules`) use a
  private loopback literal (`127.0.0.1:1`, synchronously SSRF-refused
  before job enqueue so authorized RBAC legs never open outbound
  sockets), and in-test guards pin both classes
