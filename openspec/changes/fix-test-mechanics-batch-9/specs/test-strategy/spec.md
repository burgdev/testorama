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

#### Scenario: A parallel test's helper writes a shared counter
- **WHEN** a helper that tests marked `t.Parallel()` all reach (a seed
  of test rows numbering its ids from a package-level counter) writes
  that counter with a plain increment
- **THEN** the counter is made race-free instead — an atomic, or a
  value each test owns — and the ids stay unique within one database;
  the package's focused run under `-race` is green with the parallel
  tests concurrent; a static read of the package's test files holds the
  rule (a package-level variable the helper writes is written through
  `sync/atomic`, or the helper writes none), so the plain increment
  restored reds that read on every run, naming the statement; under
  the detector the same mutant reds only when two increments land
  within each other's next few sync operations — its count is
  recorded in the change, a red under repetition being evidence,
  never the oracle (`fix-test-mechanics-batch-9`, `internal/ingest`,
  `seedDefect`)

### Requirement: No oracle waits on a transient state

A test SHALL wait for a stable fact (a row's value, a pass's state, a
child's greeting, a spawn epoch, an element's attribute) and SHALL NOT
read a state that a fixed delay was meant to reach. The clock SHALL
bound only how long the fact is awaited. For journeys the law binds
new code and the rows the change names; existing fixed waits are
ledgered, not swept.

#### Scenario: A test starts a detached pass
- **WHEN** a test's own action starts an asynchronous pass whose writes
  can collide with the test's
- **THEN** the test waits until the pass's state leaves `running`
  before its next write

#### Scenario: A journey needs the page scrolled
- **WHEN** a journey asserts something that needs a scroll position
- **THEN** it polls the position until it holds, and never sleeps for a
  fixed time and then reads

#### Scenario: The wait is removed, or anchored too early
- **WHEN** the wait on the stable fact is deleted from a test that
  needs it, or anchored on a fact that precedes the one the next write
  needs
- **THEN** a deterministic oracle fails naming it (a static pin on the
  wait's anchor, or a hold point that holds the window open); a red
  under repetition is evidence, never the oracle

#### Scenario: A resume test's stale id is pruned by the window before the reconnect
- **WHEN** a server integration test shrinks the outbox retention window
  so its own sweep prunes, and resumes the stream with a Last-Event-ID
  older than every retained row
- **THEN** the upload whose id becomes that stale marker writes no more
  outbox rows than the prune threshold (`window + window/4`), so the
  sweep's DELETE never races the tail's poll for the marker's own
  frame, and before the reconnect the test reads the fact through the
  database — no row with an id at or below the marker remains — in a
  bounded poll that fails naming the precondition when the fact never
  holds; the reset frame is thereby caused by the window, never by
  timing luck

#### Scenario: A fact the product publishes behind its own poll is waited for, never read behind a fixed delay
- **WHEN** a web unit cell acts on the mounted view (a step that
  re-creates a pane's bar behind its detail's fetch) and the product
  publishes the fact the cell reads next (the focus, put back from
  the pane's own 25 ms poll) only on a later tick
- **THEN** the cell awaits the fact through the shared helper
  (`waitForFact`) after the action and reads it once it holds, never
  behind a fixed number of flushes and macrotask hops; the publication
  removed reds at the wait's message naming the fact, the publication
  held back leaves the cell green, and the same copy with the wait
  removed reds under the hold on every run (its rate without one is
  recorded in the change: a red under repetition is evidence, never
  the oracle) (`fix-test-mechanics-batch-7`,
  `web/tests/reportPaneKeys.spec.ts`)

#### Scenario: A detached pass outlives its test into the next test's clock override
- **WHEN** a test's own action kicks a detached pass (a re-triage lane
  on a background context, reading the package clock through
  `nowMillis`) and the test ends, or a later test overrides that clock
- **THEN** the kicking test awaits the pass in a cleanup registered
  after the kick, so it runs before the environment's own cleanups on
  a green or a red, and the overriding test writes the package clock
  only at its two quiet points (before its environment exists, and
  restored after the environment's cleanups), moving it through an
  atomic in between; the wait removed reds under `-race` with the two
  tests in file order once the box is loaded (a probabilistic mutant:
  its count is recorded in the change) (`fix-test-mechanics-batch-7`,
  `internal/triage`)

#### Scenario: A detached pass outlives its test: the environment drains the lane
- **WHEN** a test's own action kicks a detached pass (a re-triage lane
  on a background context) through an environment whose constructor
  opens the database and builds the lane's service, and the test ends
  on a green or a red
- **THEN** the constructor registers ONE drain — a package function
  over the service, never a method, and never a copy per environment —
  in a cleanup registered after its database close, so it runs before
  the close and every lane is idle (no lane running, no kick waiting)
  before the database closes and the next test's first write; a test
  that never kicked skips the wait; a cell that needs the pass's fact
  before its own next write keeps its own await (the previous
  scenario's form), and no other cell owes one; a cell that plants a
  running lane releases it in a cleanup of its own, run before the
  drain; the drain removed reds under `-race` under the hold (the pass
  held open past its test's end, the next test in file order writing
  the package clock), and the same hold with the drain is green (the
  report's count is recorded in the change: a red under repetition is
  evidence, never the oracle) (`fix-test-mechanics-batch-8`,
  `internal/triage`)

#### Scenario: A kill's gate is the server's published fact, never the client's event
- **WHEN** an end-to-end test kills a client mid-transfer to prove a
  resume from what the server holds, and the client's progress event
  reports the client's own position (bytes read, sent afterwards)
- **THEN** the kill waits, through the shared helper, for the server's
  published fact (the bytes staged, which only grow) to reach the
  floor the test asserts, and never kills on the client's event; the
  client's event may stay as the cue that the transfer is under way;
  no deadline is widened and the product is unchanged; with the cue
  held a chunk before the floor, the gate removed reds naming the
  staged offset and the gate kept is green
  (`fix-test-mechanics-batch-8`, `cmd/testorama/tus_e2e_test.go`)

#### Scenario: A wait's anchor is read before the act that produces the fact
- **WHEN** a test polls for a fact an upcoming call produces (a re-armed
  plugin's attach, read as the spawn epoch moving past an anchor) and
  reads the anchor after that call has returned
- **THEN** the anchor is read before the call instead: a goroutine the
  call started may land the fact before the test's own read, and an
  anchor that already holds the fact it awaits makes the wait
  unsatisfiable at any budget; a static read of the test holds the
  order (the anchor's assignment precedes the call in the loop's
  statement order), so the anchor read moved back after the call reds
  naming the order; under the forced interleaving (the fact made to
  land before the read) the moved anchor reds on every run and the
  cure is green; the wait's budget is not the defect and is not
  widened — it states its measured time and what it proves (law L3);
  and a timeout dumps the host's state before failing, so the
  anchor's signature (the fact landed, the anchor equal to the live
  value) is told from a slow spawn (the fact not yet landed, a spawn
  on a stack) and from a lost spawn (no process, no spawn on any
  stack) by evidence (`fix-test-mechanics-batch-9`, `internal/plugin`,
  `TestDetectorRearmDisableEnableAtOnceIsNotACrash`)

#### Scenario: A count of what the test's own act started reads its own live frames
- **WHEN** a test counts what its own act started (the supervise loops of
  the host a subtest starts) against a baseline of the whole process read
  before the act
- **THEN** the count is bound to the live frames of THIS subtest's host
  instead: the loops it began carry its mark (a goroutine label set around
  the two calls that begin a loop), and the count reads the labelled
  goroutine profile, so a frame of another owner — dying or alive, of a
  previous subtest, a previous test or a parallel test's host — is
  invisible by construction and no baseline is read; a stale loop of this
  host stays counted (the law's oracle); the cell proves its mechanics
  first (a labelled loop is seen, an unlabelled one is not), so a
  mechanics drift reads as its own red; the mutant — the process-wide
  baseline restored — reds under the hold (a foreign supervise frame held
  alive through the first read and released before the second), naming
  the frame (`fix-test-mechanics-batch-9`, `internal/plugin`,
  `TestDetectorRearmDisableEnableAtOnceIsNotACrash`)

#### Scenario: The drain's registration is held by a static read
- **WHEN** an environment's drain is registered by its constructors
  (the three that open a database and build the lane's service) and a
  hold's report depends on the detector's own edges
- **THEN** a static read of the constructors' files holds each
  registration: exactly one call to the package function, in a cleanup
  registered after the database's close (so it runs before it); one
  registration removed, the cleanup moved ahead of the close, a
  second registration, or a method or a renamed copy in its place
  reds the read, naming the constructor and its file; a constructor
  or a file gone reds it by name, never a silent pass
  (`fix-test-mechanics-batch-9`, `internal/triage`,
  `drainRetriageLanes`)
