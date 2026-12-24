# test-strategy Specification

## Purpose

The test strategy: the strategy document, the tiers and their dependencies, the laws for oracles, timing bounds, mutants, reds and timeouts
## Requirements
### Requirement: The strategy document

The repository SHALL publish the test strategy as a developer page at
`docs-site/docs/developers/test-strategy.md`, listed in the Developers
sidebar and linked from `DEVELOPMENT.md`'s verification battery. The
page SHALL state the tiers, what each may depend on, and the laws of
this capability, each with its rationale and a precedent in the tree.
A law SHALL NOT be added to the page without a ledgered item, a failing
test or a recipe's behaviour behind it.

The page SHALL cite the justfile by the names `just` spells — a
recipe's own name (`just test-saturated`, `_demo-live`) or a
variable's (`RACE_P`, `RACE_SLOTS`) — never by a `justfile:` line
number: a line number rots at every edit (by the docs micro of
2026-12-22 every one of the page's thirty-six `justfile:` citations
had rotted, none still inside the recipe it named). The page SHALL cite
every other file the same way: by the name of the test, the function,
the config key, the workflow's job or the cell the sentence names, never
by a `path:line` (by the docs micro of 2026-12-24 the sixty-two that
remained were re-cited, each read at the base first: a precedent whose
quarantine the tree had lifted is written as lifted, in the tense the
tree shows). A count of callers the page states SHALL be counted from
the tree at the change: the pidfile script has nine sites (the micro
found the ninth, `_docs-screenshots`).

#### Scenario: A reader finds the strategy
- **WHEN** a reader opens the Developers section of the docs site
- **THEN** the page is listed there, builds under the strict docs
  build, and names only recipes that exist

#### Scenario: A law arrives without evidence
- **WHEN** a change proposes a new law for the page
- **THEN** the change cites the ledger item, the failing test or the
  recipe's behaviour behind it, or lists the law as an open question
  for the owner instead

#### Scenario: A reader follows a citation
- **WHEN** the page names a recipe of the justfile, a private recipe,
  or a variable the recipes read
- **THEN** it is spelled as the justfile spells it (the recipe's own
  name, the variable's own name) and never as a `justfile:` line
  number, and the name exists in the justfile

#### Scenario: A reader follows a citation to a test, a script or a key
- **WHEN** the page names a test, a helper, a script, a workflow's job
  or a config key of a file outside the justfile
- **THEN** the file is cited by the name the tree spells (the test's
  own name, the function's, the key's, the job's), never by a line
  number, the name exists in the file, and no `path:number` token
  remains on the page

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

#### Scenario: A fixture's relative stamp is driven on a simulated clock, both sides of midnight
- **WHEN** a web unit fixture derives a stamp from the clock (now minus
  five minutes) and the view renders it by a same-day comparison
  (time-only when the stamp shares the mount's calendar day, dated
  otherwise), so a run inside the first five minutes after local
  midnight lands the stamp on the previous day and a same-day
  expectation reds — the whole-suite run that crossed local midnight
  being the recorded red
- **THEN** the cell fixes the clock instead and drives both sides of a
  simulated midnight: at 23:59 the fresh fixture (the simulated now
  minus five minutes) lands the same day and pins the time-only form;
  at 00:01 the fresh fixture rebuilt from the same simulated now lands
  the previous day and pins the dated form, its expectation built with
  the same comparison and the same formatter the view runs (never a
  hard-coded string); the cell reads the real clock never and is green
  at every real wall-clock time by construction; the comparison removed
  reds at the 00:01 leg and inverted reds at the 23:59 leg (each
  deterministically), and the clock control removed is the standing
  defect back — its red rate is the five-minute window itself, a red
  under repetition being evidence, never the oracle
  (`fix-test-mechanics-batch-10`, `web/tests/storageView.spec.ts`)

#### Scenario: A frame the test itself seeds is awaited by a marker ordered last, under a bound derived from the poll
- **WHEN** integration tests seed the outbox with frames the transport
  delivers behind its own poll (a live tail, fanned over virtual topics
  or bounded by visibility, gated per frame) and must prove that a
  forbidden frame never reaches the wire while an awaited one does —
  the standing shape of both SSE tests being a shared wait budget whose
  reader helper consumes the lines it does not match (a forbidden frame
  arriving before the awaited one is swallowed unread), a fixed sleep
  before the negative read and random seed ids, starved under the race
  detector's load (the recorded red: the bare frame timeout twice in
  300 race iterations, at 5.78 s warm and 10.67 s cold)
- **THEN** the awaited frame is the test's own LAST-seeded row, minted
  time-ordered after the forbidden ones by one sequencer (the outbox id
  law's shape) with its order checked as a precondition, so its arrival
  on the wire is the fact that every seeded row was already broadcast
  and judged: the fixed sleep and the post-marker drain are deleted,
  every line the wait consumes is checked for a forbidden run id (a
  leak keeps its own fault line), and the reader helper that swallowed
  lines is removed with its last caller; the wait goes through the one
  wait helper with its bound derived from the poll interval by type —
  the cadence the test's env sets itself, times a stated multiple wide
  enough that a saturated box cannot be the thing that ends the
  scenario (a hundred polls), the measured time recorded on every green
  run; the wait's failure names the awaited fact and its derivation
  and first dumps the transport's state (the outbox rows, the stream
  open or ended, the lines seen), so the transport's liveness is told
  from the gate's verdict; the pin is the standing tests' sibling over
  the ONE body both run: AFTER the connect and BEFORE the seed the read
  pool's every connection is pinned, the stall timed from the seed, the
  pins released inside the declared bound — green at the stall plus one
  poll — and the bound shortened below the stall reds on every run, no
  tick able to read the marker before the release
  (`fix-test-mechanics-batch-11`, `internal/server`,
  `TestVirtualSSEIT`, `TestVisibilitySSEIT`)

#### Scenario: An exclusivity test counts the overlaps against the lease's own law, never the first winner
- **WHEN** a test proves a job lease exclusive between two registries
  over one database and a legitimate steal happens — the challenger's
  claim succeeds because the holder's lease is past expiry plus the
  margin by the challenger's clock (a stalled heartbeat, as in the
  recorded CI red; the test forces the same steal itself through the
  injected clock, so the proof needs no stall and no luck)
- **THEN** the test is GREEN under the steal and states the lease's law,
  never the first holder's victory: every run's entry and exit is
  recorded, and the assertions are that no run BEGINS while another's
  lease is live (for every pair in flight at one instant the later run's
  entry, by its own registry's clock, is at or past the earlier run's
  `lease_until` plus the steal margin — the comparison the claim itself
  makes), that every dispossessed run ENDS (its exit waited for as a
  fact), and that exactly one run is in flight with the row naming it;
  the test is built in two phases — the plain contention with both clocks real,
  where the window is the defect's opportunity and never the oracle (a
  lease handed to both, the claim's guard dropped, reds there on every
  run; a lawful steal read inside it is logged as the load event it is
  and the count agrees with the steals read), then a forced steal through
  the challenger's injected clock, set past the TTL and the margin (the
  first-holder assertion restored reds after it with the recorded line
  `lease not exclusive: a=1 b=1`; the lost-lease abort removed reds at
  the dispossessed run's exit); the handover that follows `RemoveJob` is
  by the run's release (the `server-ops` requirement "A job's release
  outlives its loop's cancellation"), awaited as that fact and never as
  an expiry
  (`fix-job-lease-lifetime`, `internal/ops`,
  `TestEnsureJobLeaseExclusive`)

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

### Requirement: A gate or a security-critical oracle is proven red under a named mutant

A gate or a security-critical oracle SHALL be proven red under a named
mutant before it is trusted: an oracle that guards a gate (a guard, a
sweep, an allowlist, a manifest's drift check, a quarantine check) or a
security-critical property. The mutant is the defect the oracle exists
for, planted in the test or in a scratch copy; the oracle fails naming
it; the red run is recorded in the change that adds the oracle. An
oracle that can skip, or walk nothing, SHALL refuse to pass silently
when it does.

#### Scenario: The mutant is planted
- **WHEN** the named mutant is applied and the oracle runs
- **THEN** the oracle fails with a message naming the mutant, and
  passes again once the mutant is removed

#### Scenario: The oracle has nothing to check
- **WHEN** a sweep finds no site, a walk reads an empty list, or a
  toolchain the oracle needs is absent
- **THEN** the oracle fails, or reports the absence in its result, and
  never passes as a proof of the thing it could not check

#### Scenario: The red run is missing
- **WHEN** a change adds such an oracle and names neither a mutant nor
  a red run
- **THEN** the review returns a fix verdict

### Requirement: No red stays without a disposition

Every test red at HEAD (Go, web unit, journey, visual) SHALL carry one
of three dispositions in a committed place before its suite is called
green: fix (the change that owns it, with its task), quarantine (an
in-file expected-failure annotation that runs the test, `test.fail()` or
`it.fails`, with a reason and an owner, lifted when the test passes), or delete (only with the ruling that retired the
assertion). A test SHALL NOT be deleted for being red.

#### Scenario: A red is found at HEAD
- **WHEN** a lane finds a test red at a pristine HEAD
- **THEN** the change that picks it up records its file, line and
  error, and gives it one of the three dispositions

#### Scenario: The disposition is quarantine
- **WHEN** a red is quarantined
- **THEN** its annotation (`test.fail()` or `it.fails`, never a skip)
  names the reason and the owner, the gate no longer counts it, and a
  run in which it passes fails by name so the quarantine is lifted

#### Scenario: A red test is deleted
- **WHEN** a change proposes deleting a red test
- **THEN** it cites the ruling that retired the assertion; a test
  deleted only for being red is a review finding

### Requirement: A focused run may widen its own timeout; a gate may not

`just testf`, the lane's focused run, SHALL accept a third,
positional parameter, the timeout, that reaches `go test` unchanged
and defaults to its previous value, and the gate recipes (`_test-tier2`,
`_test-full`) SHALL keep their fixed per-run timeout for the sweep,
with one named exception: a package named in the heavy-package manifest
(`scripts/test-heavy.txt`) runs alone under its manifest ceiling, a
dated debt with its owner change (ci-release, "The heavy-package
manifest"), and never under a wider sweep. `just testf` SHALL refuse
a `GOFLAGS` that carries a flag it sets itself (`-count`, `-run`,
`-timeout`), running nothing.

#### Scenario: A lane widens a focused run
- **WHEN** a lane runs `just testf '^TestX' ./internal/x 30m`
- **THEN** the printed command carries `-timeout 30m` and nothing else
  changes

#### Scenario: A gate is not widened
- **WHEN** `just check` runs
- **THEN** `_test-tier2` runs the sweep with its fixed `-timeout 20m`,
  each package named in the heavy-package manifest runs alone under
  its ceiling, and a timeout that fires in the sweep is a budget
  defect to disposition, never a wider gate

#### Scenario: A ceiling is raised, or a row is added
- **WHEN** a change raises a manifest ceiling or adds a row after the
  founding
- **THEN** the review returns a fix verdict, because the sweep's fixed
  ceiling is the law and the manifest names dated debts, not budgets

#### Scenario: A flag the recipe sets arrives in GOFLAGS
- **WHEN** `GOFLAGS` carries `-count`, `-run` or `-timeout`, a flag
  `just testf` sets itself (its own flag wins, so the setting is
  silently void)
- **THEN** the recipe refuses, naming the package argument as the route
  for a repeat count, and runs nothing; `just _fast` keeps honouring
  `GOFLAGS`

### Requirement: A bulk quarantine is a dated, owned list that only shrinks

A bulk quarantine (one owner for a suite's reds) SHALL be bounded four
ways. When a suite carries more reds than one change can disposition
one by one, each red may take the quarantine disposition (an in-file
expected-failure annotation that runs the test, with a reason and an
owner) under ONE owner, the change that will sweep them, and then:
the list of the quarantined tests SHALL be printed in the change's
proposal (file and title, each with its first error line), dated by
the run that read it, and only tests on that list SHALL carry that
owner; no new entry SHALL join the list (a red found later gets its
own disposition by its cause); the count SHALL only fall, since the
form lifts itself the day the test passes; and the owner change SHALL
NOT archive while one annotation under that owner remains. The suite's
verdict SHALL be read honestly: its failed count at zero, its
unhandled-error count at zero or with every error in the change's
table of unhandled errors under its disposition; exit zero SHALL be
reached only on an unhandled-error count of zero, and a clause owed on
the suite's green SHALL be discharged only on exit zero. The cost
SHALL be recorded in the change: an expected failure also passes on a
new failure mode, so every Reason line SHALL carry the error the
quarantine was placed for, and the sweep SHALL compare before it
lifts. THE OWNER CHANGE'S CLOSEOUT: the sweep SHALL give every
annotation under the owner exactly one of three ends: FIXED (the spec
brought to the product's truth with the source line cited, or the
product fixed in the zone that owns it; the annotation deleted in the
same commit; the fix proven by a mutant that turns the test red at its
line), DELETED (only with the ruling that retired the assertion,
cited), or RE-QUARANTINED as a product red under the owner of the
product fault (the Owner line re-pointed, the evidence carried;
counted as lifted here and owed there). The sweep SHALL be ordered by
cause and by the zones of the UI change in flight, so that no spec
file has two owners at a time: a spec whose fix needs a product edit
in a zone SHALL go to that zone's lane, and the sweep's own lanes SHALL
take the cross-cutting causes and the files no zone owns, landing
before the zone lanes open on them. The owner change SHALL archive
only when the owner's count over the spec tree reads zero and the
whole suite, run in one reading of a pristine copy, exits zero with
no unhandled error; on that day the clause owed on the suite's green
SHALL be recorded as discharged, on the tasks that carried it, with
the landing sha. The owner of a re-quarantined row SHALL be an open
lane (the request routed to it under the UI change's rule, the row
lifted in its landing with its mutant) or an entry the ledger opens,
never a lane that has landed; that owner's change SHALL read the count
under its own owner at its closeout, zero or ledgered. The share of
product reds SHALL be counted at every landing: the count SHALL be of
every row whose end found the product wrong (FIXED as a product fault
in a zone and RE-QUARANTINED together), running across the landings;
at 40 the master is warned, and at 73 (about thirty percent of the
list) the fix lanes SHALL be routed to product zones instead, the order
with the UI lanes SHALL be re-planned, and the owner change SHALL be
blocked with the advice's words until the re-plan lands.

#### Scenario: The list is read at HEAD
- **WHEN** the change runs the whole slice at HEAD before it annotates
- **THEN** a listed test red there is annotated, a listed test that
  passes there is not (it lifted before the quarantine, and the list
  says so), and a red at HEAD that is not in the list gets its own
  disposition by its cause, never this owner

#### Scenario: An annotation joins the set
- **WHEN** a test of the list receives `it.fails` with the marker
- **THEN** the comment block directly above it holds QUARANTINE, a
  `Reason:` line with the test's first error line and its cluster, and
  `Owner: fix-web-red-set`; the test's body is unchanged (save the
  teardown edit of the error scenario below, and a declaration written
  as one `each` over listed tests, which becomes one expected-failure
  declaration per test with its statements unchanged); and
  `scripts/check-quarantine.sh` counts it

#### Scenario: A new red is found while the set stands
- **WHEN** a test outside the list is red at a landing
- **THEN** it is fixed in the change that owns its cause or quarantined
  under that owner, and an annotation under `fix-web-red-set` on a test
  outside the list is a review finding

#### Scenario: The count rises
- **WHEN** a landing leaves more annotations under the owner than the
  list names
- **THEN** the review returns a fix verdict naming the file, and the
  landing does not stand

#### Scenario: A quarantined test starts passing
- **WHEN** a fix lands behind a quarantined test and the test passes
- **THEN** the slice fails naming the unexpected pass, the change that
  landed the fix deletes the annotation and lowers the count in its
  record, and the count never rises again

#### Scenario: The owner change asks to archive
- **WHEN** `fix-web-red-set` has tasks left and an annotation under its
  owner remains
- **THEN** the archive is refused until the owner's grep over the spec
  tree reads zero, re-quarantines under a product owner counting as
  lifted here and as owed there

#### Scenario: A new failure mode hides behind an annotation
- **WHEN** a quarantined test fails for a reason other than its Reason
  line
- **THEN** the sweep, comparing the error it fixed with the recorded
  one, records a new finding routed with its evidence instead of
  lifting the annotation

#### Scenario: The slice's verdict after the quarantine
- **WHEN** every red of the list is annotated and the slice runs
- **THEN** the failed count reads 0; the unhandled-error count reads
  0, or every error is a row of the change's table of unhandled errors
  with its disposition; the exit code is 0 only on an unhandled-error
  count of 0, and a clause owed on the suite's green is discharged
  only on exit 0

#### Scenario: An error is ended at its test's teardown
- **WHEN** an unhandled error of the evidence run is attributable to a
  listed test (its latest test is a row of the list) and survives the
  annotation
- **THEN** the change ends the leak at that test's own teardown
  without touching its assertion, each edit against the error's row,
  and the after run's unhandled-error count falls by the number ended

#### Scenario: An error the change does not end
- **WHEN** an unhandled error originates in a test that is not on the
  list (a test that passes, or a file outside the list's files)
- **THEN** the change edits nothing for it, ledgers it to the sweep
  with its test and its line, and the slice's exit code stays 1 until
  the sweep ends it

#### Scenario: The sweep lifts a stale spec
- **WHEN** a quarantined test fails on a selector, a name, a key or a
  route the product moved
- **THEN** the spec is rewritten to the product's current truth with
  the source line that holds it cited, the annotation is deleted in
  the same commit, and the mutant (the product line reverted in a
  scratch copy) turns the test red at its line, recorded before the
  copy is discarded

#### Scenario: The sweep finds a product fault in a zone
- **WHEN** a quarantined test is right and the product is wrong in a
  file a UI lane of the change in flight owns
- **THEN** that lane fixes the product and lifts the spec together
  under its own task, by this change's requirement: the fix restores a
  behaviour an existing spec already pins, so it changes no requirement
  a `web-ui-*` spec states and needs no delta; the row's record is this
  change's, the lane's landing record names the edit, and the mutant is
  the product fix reverted. A fix that would change a stated requirement,
  or that no open lane can take, is a product red under its owner
  change, which owes its own spec

#### Scenario: The sweep finds a product fault no lane can fix
- **WHEN** a quarantined test is right, the product is wrong, and no
  open lane owns the fault (a file outside every zone, a ruling
  needed, or the zone's lane retired)
- **THEN** the annotation stays with its Owner line re-pointed to the
  change that owns the fault (opened in the ledger with the row, the
  error and the product line at fault), its Reason line updated, and
  the row counts as lifted here and as owed there

#### Scenario: The sweep meets a spec of a retired feature
- **WHEN** a quarantined test pins a behaviour a ruling retired
- **THEN** the test is deleted with the change and the ruling cited,
  and a delete without its ruling is a review finding

#### Scenario: A flake lifts itself
- **WHEN** a listed test passes in some readings of identical code and
  fails in others (a toast read at an instant, a count read after a
  fixed sleep)
- **THEN** its pass does not end it: the spec is converted to wait on
  a stable fact through the shared helper, and the conversion is
  proven by the mutant that removes the fact's publication and by the
  second that proves the wait (the test-harness requirement)

#### Scenario: The sweep's lanes and the UI lanes share a file
- **WHEN** a sweep lane must edit a spec file a UI lane's zone owns
  (a cross-cutting cause, an error outside the list)
- **THEN** the sweep lane lands first, by the named lines only, and
  releases the file; the zone lane reads the sweep's record before it
  opens on the file, and two open lanes never share the file

#### Scenario: The product-red share passes the trigger
- **WHEN** the running count of product reds (every row whose end
  found the product wrong, both ends together) passes about thirty
  percent of the list at a landing
- **THEN** the fix lanes are routed to product zones, the order with
  the UI lanes is re-planned, and the owner change is blocked with the
  advice's words until the re-plan lands

#### Scenario: The owner change closes out
- **WHEN** the owner's grep over `web/tests` reads zero and the whole
  slice runs on a pristine copy
- **THEN** the checker reads only the other owners' quarantines, the
  run reads `Tests 0 failed` and `Errors 0 errors` and exits 0, the
  clause owed on the suite's green is recorded as discharged on the
  tasks that carried it with the landing sha, every re-quarantined row
  is named in the record with its owner (an open lane, or a ledger
  entry; never a lane that has landed), and the change archives

### Requirement: A cell restores what it stubs

A test that stubs a global SHALL restore the stub inside the cell that
made it: a viewport stub lives inside its cell, and no stub of a shared
object (a spied getter on `document`, the clock, a method on an
element) SHALL outlive its own cell into the later cells of its file,
on a green or on a red; a file's run SHALL leave no stubbed global
behind it.
A mounted wrapper is owed the same: no wrapper a cell mounts that
bears a layer owner (a dialog, a popover, a sheet) SHALL outlive its
own cell, its registered cleanups run, with a layer open or closing.
A close in flight holds an exit timer that only the unmount clears,
and fired past the environment it throws where no cell can name it; so
a spec unmounts every wrapper it mounts in an afterEach, that hook
asserts the layer stack is empty once it has, and a leaked layer,
named, is drained: a leak reds at its own cell alone, never the cells
after it (fix-test-mechanics-batch-2, the dialog exit-timer leaker). Toast auto-dismissal timers carry the same obligation: a toast
pushed on real timers arms a dismissal timeout in `useToastStore`
that `wrapper.unmount()` does not cancel (Pinia's `install` does
not dispose stores on app unmount); when that timer fires in a later
cell, Pinia's action wrapper calls `setActivePinia` with the dead
cell's Pinia and hijacks the global active Pinia. Every new or
converted spec whose cells mount views pushing toasts on real timers
SHALL drain each cell's Pinia toast timers through `drainToasts` in
`afterEach` (after unmounting wrappers and before restoring real
timers) so no dismissal timer outlives its cell; the nineteen
pre-existing sibling mounted-view specs carrying bare
`useToastStore()` calls are ledgered as returned candidates, not
swept here (`fix-defects-inert-keys-toast`,
`web/tests/defectsWorkflows.spec.ts` and
`web/tests/helpers/stableFact.ts`). `fix-test-mechanics-batch-5` sweeps all nineteen returned mounted-view
specs so that every one installs a tracked Pinia on its mounts and drains
each cell's toast timers through `drainToasts` in `afterEach` (after
wrapper unmount and before `vi.useRealTimers()`), closing the active-Pinia
hijack class across the web unit suite.
 Where a cell's body cannot be trusted to restore (a red
path, a timeout whose `finally` waits for the body to settle), the
hook that owns the stub's scope SHALL assert the stub is gone, so a
leaked stub reds at its own cell in every cell order.

#### Scenario: A stub outlives its cell
- **WHEN** a cell leaves a global stubbed and a later cell reads the
  stubbed value where the real one was due
- **THEN** the review returns a fix verdict naming the stub and its
  cell; the cell restores the stub in its own body, and the mutant
  that drops the restore reds in every cell order, at the leaking
  cell itself

#### Scenario: A wrapper outlives its cell with a close in flight
- **WHEN** a cell confirms a dialog's ask (its exit fade begins), ends
  without unmounting the wrapper, and the file's afterEach wipes the
  body alone
- **THEN** the hook that unmounts the spec's wrappers finds a layer
  still on the stack and reds at that cell, naming it, and drains the
  layer so the cells after it are judged on their own; a wrapper the
  cell already unmounted, by its own hand or by a cleanup it
  registered, is no leak; the mutant that leaves one wrapper untracked
  reds at that cell alone, in every file order

#### Scenario: A toast dismissal timer outlives its cell
- **WHEN** an earlier cell in a new or converted mounted-view spec
  pushes toasts on real timers (such as a short plain toast
  alongside a longer actionable toast) and its body ends without
  dismissing them
- **THEN** draining each of the cell's Pinias through `drainToasts`
  in `afterEach` (after wrapper unmount and before restoring real
  timers) cancels every pending dismissal timeout so later cells
  never suffer an active-Pinia hijack, while the mutant that omits
  draining (or clears `toasts` without cancelling timers) reds
  deterministically

#### Scenario: All nineteen returned mounted-view specs drain their own Pinia toast timers
- **WHEN** any of the nineteen converted mounted-view specs (such as
  `web/tests/jsDetectorsEditor.spec.ts`,
  `web/tests/defectsUnifiedRegistry.spec.ts`,
  `web/tests/filterGroupsEditor.spec.ts`, or
  `web/tests/ui/modalContainment.spec.ts`) runs under high load or with
  inter-cell latency spanning the 3500 ms, 6000 ms, or 8000 ms toast TTLs
- **THEN** each cell's `afterEach` unmounts its wrappers and drains its
  own Pinia via `drainToasts` before restoring real timers, zero orphaned
  dismissal timers survive into later cells, and every toast read, write,
  or absence assertion reads the mount's own Pinia via `toastsOf` /
  `piniaOf`

### Requirement: A terminal-rendering pin reads a modelled screen
A test that pins where bytes land on a terminal SHALL read the
terminal's byte stream through a screen model (a row, a column, a
region, the cursor are what it pins): the model keeps rows, the cursor,
the scroll region and the saved cursor, interprets every sequence the
stream contains, and fails naming any sequence it cannot interpret. A
search over the byte stream proves nothing about rows and SHALL NOT
stand for such a pin.
The pty such a test reads SHALL come from a test-only helper on
`golang.org/x/sys/unix` with per-GOOS files; where the helper has no
implementation the test file is absent by build tag and the change
names the absence (never a silent skip on a system that has the
toolchain).

#### Scenario: The model refuses what it cannot read
- **WHEN** the stream carries a sequence outside the model's set
- **THEN** the test fails naming the sequence; it never passes having
  ignored it

#### Scenario: The model is proven red under a named mutant
- **WHEN** the footer's row addressing is removed (the frame written
  without addressing row H)
- **THEN** the footer pin fails on the modelled screen, and passes again
  once the addressing is restored; the red run is recorded in the
  change that adds the model

#### Scenario: A pty the helper cannot open
- **WHEN** the helper cannot open a pty (no `/dev/ptmx`, a refused
  ioctl, an exhausted file table)
- **THEN** the test fails naming the cause; it never skips to green

