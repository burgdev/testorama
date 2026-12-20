# test-strategy Specification (delta)

## MODIFIED Requirements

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
- **WHEN** a test proves a job lease exclusive between two registries by
  asserting that the first holder's counter alone advanced after a
  fixed window — an assertion that demands the first holder always
  win, which a legitimate steal breaks (the recorded CI red: both
  counters at one after the holder's lease-lost warning, when a
  stalled heartbeat let the lease lapse past its margin)
- **THEN** every run is entered in a ledger (its worker, the real
  time, its registry's clock, the lease row as its own entry read it)
  and exits under the ledger's lock, and the assertion states the
  lease's law: no run BEGINS while another's lease is live — for every
  pair in flight at one instant the later run's entry, by its own
  registry's clock, is at or past the earlier run's lease_until plus
  the steal margin (the comparison the claim itself makes) — every
  dispossessed run ENDS (its exit waited for as a fact), and exactly
  one run is in flight with the row naming it; the body runs two
  phases: the plain contention with both clocks real — the window is the
  defect's opportunity, never the oracle: its laws are what the phase
  asserts, a lease handed to both (the claim's guard dropped) reds the
  ledger there on every run, and a lawful steal read inside it (the
  recorded stall: a heartbeat let lapse past its margin) is logged as the
  load event it is, the count agreeing with the steals read and every
  dispossessed run's exit waited for, the run in flight becoming the
  next phase's holder — then the challenger's clock switched past the
  TTL and the margin through the injected clock — a closure the test
  owns — so its next tick steals lawfully and the test is GREEN under
  it; the first-holder assertion restored reds after the second phase's
  steal with the recorded line (the first phase carries none: its count
  agrees with the steals read), and the lost-lease abort removed reds at
  the exit; the handover that follows is by the lease's expiry (the
  release write rides the cancelled loop context), waited for with that
  expiry as its quiet time
  (`fix-test-mechanics-batch-11`, `internal/ops`,
  `TestEnsureJobLeaseExclusive`)
