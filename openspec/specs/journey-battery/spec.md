# journey-battery Specification

## Purpose

The journey battery: dispositions, preconditions, stable facts, stale journeys, quarantines, the scale family and recipe scratch
## Requirements
### Requirement: Every journey red at HEAD carries a disposition

Every journey red at HEAD SHALL carry one of three dispositions in the
change's table before the journey suite is called green: fix (this
change), quarantine (with a reason and an owner) or delete (only with a
ruling). This covers the eighteen journeys red before the detector
protocol and the scale family's nineteenth. A journey whose cause an
isolated run does not settle SHALL be routed to the suite's owner with
its file, line and error.

#### Scenario: The suite is called green
- **WHEN** a lane reports the journey suite green
- **THEN** no journey is red without a disposition, and every
  quarantined journey names its reason and its owner

#### Scenario: A red's cause is not settled by the logs
- **WHEN** the isolated run of one of `attachmentBack`, `attachments`,
  the `audit-cells` rung cell, `live-merge` or the `report` back-button
  journey settles its cause
- **THEN** its row gets fix, quarantine or route, with the isolated
  run's error recorded

### Requirement: A journey states its own preconditions

Every journey SHALL state the world it needs in its own setup (the
project, the rail's state, the tree's grouping) and set it, or walk in
by URL. A journey SHALL NOT depend on what a previous journey left in
a remembered preference on the shared scratch server. The same law binds a grown scratch seed (the journey recipe keeps
`.journey/` data across runs by design): a journey that uploads
fixture results into the shared `demo` project SHALL scope each
result's case identity and failure text to the run's own stamp so no
earlier journey's confirmed defect or mute can flip its verdict; a
journey that switches onto a project's dashboards landing SHALL await
the landing's settled state (the read-only default board when board-less
with test runs, the template picker when board-less without any, or
the redirected board route when boards exist) before clicking away;
and a journey that appends a temporary plugin to
`.journey/conf/plugins.yaml` SHALL delete its plugin directory before
rewriting `.journey/conf/plugins.yaml` and poll `GET /api/v1/plugins`
until the plugin disappears from the active host, so grown runs
accumulate no leaked child plugin processes
(`fix-test-mechanics-batch-3`: `nav.e2e.ts`,
`run-switcher-row-semantics.e2e.ts`, `pluginRules.e2e.ts`).
A journey whose world another recipe states (a server in another auth
mode, a loopback identity provider, a seed of its own) SHALL read that
recipe's world in its own setup and, when the world file is absent,
end every one of its cells as a SKIP whose reason names the world and
the recipe to run first — never a throw, never a red
(`fix-viewer-cookie-journey-world`: the three viewer-cookie cells read
`web/tests/journey/viewerCookieWorld.ts`, the
settings-detection-policy-plugins precedent's shape); the seeded
journey gate (`just journey`) reports such cells as skips, and the
cells SHALL run under their own recipe on every push to `main`
(`ci-release`, "Three-tier verify ladder"). A skip under the cells'
own recipe is a red there: the world is that recipe's to state.

#### Scenario: An earlier journey left state behind
- **WHEN** a journey walks into its own project and a later journey
  assumes `demo` (the mechanism that carries it is server-side and
  unconfirmed by reading; the remedy holds whatever it is)
- **THEN** the later journey enters `demo` itself, by URL or through
  the helper, and its URLs name `demo`

#### Scenario: Each journey file runs alone
- **WHEN** any journey file runs alone against a freshly seeded scratch
  server
- **THEN** it passes — or, for a journey whose world another recipe
  states, every one of its cells skips naming that world and the
  recipe — and so does the whole suite in one serial run

#### Scenario: A journey needs another world than the seeded gate's
- **WHEN** the three viewer-cookie cells (`viewerCookie.e2e.ts`'s two,
  `viewerCookieLoop.e2e.ts`'s one) run under the seeded journey gate,
  whose recipe is auth=none without an issuer and writes no
  `.journey-viewer/world.json`
- **THEN** each cell skips with the reason "this journey needs the
  viewer-cookie recipe's world (a logged-in server and the loopback
  identity provider): run just journey-viewer-cookie first (…)", the
  gate reports three skips and exits 0, and no cell throws; with the skip
  removed, the three cells fail on the missing world file (ENOENT):
  that mutant reds

#### Scenario: A journey runs on a grown scratch server
- **WHEN** the journey suite runs against a kept `.journey/` scratch
  server carrying dashboards, confirmed defects and prior plugin
  runs from earlier journeys
- **THEN** each journey's fixture results carry stamp-scoped case
  identity and failure text, project switches onto dashboards await
  the landing's settled route before clicking away, and temporary
  plugin teardown deletes the plugin directory before rewriting
  `plugins.yaml` and waits on `GET /api/v1/plugins` until the plugin
  unloads, so every cell passes on both a clean seed and a grown one

#### Scenario: The newest testruns are journey-made
- **WHEN** the twenty newest testruns of `demo` were all made by
  earlier journeys, none is titled "nightly", and the newest carries no
  results (the state a long serial run leaves: the seed's "nightly"
  lanes have left the window)
- **THEN** a journey whose setup needs a testrun holding a result whose
  case shows a second result across runs (`product-follow-ups-batch-3.e2e.ts`,
  its compare cell) chooses by that need and never by position — the
  first "nightly" testrun holding one, else the newest testrun holding
  one — and its cells pass; a listing in which no testrun holds one is
  no failure: the setup states the precondition itself (two finished
  testruns of one stamp-scoped case through the public API, removed
  before the file ends) and its cells pass all the same

#### Scenario: A fixture's staged state is reached through the public doors on a grown scratch
- **WHEN** the missed trace fixture of `awesome-trace-opener.e2e.ts` (the
  run `journey-trace#2`, idempotent by ref) is found on a kept
  `.journey/` scratch with its ledger row flagged (an earlier run's read
  or sweep flagged it), by either of the two cells that stage it; and
  when a sibling fixture the same file stages through the public doors
  (`journey-trace#4`, staged for the lazy law's window, its own bytes, a
  sibling helper) is found the same way, by EVERY cell that stages it,
  whatever their number
- **THEN** the cell's setup restores the state it needs through the
  public doors before it stages the prune: the attachment's own bytes
  are re-sent alone to the fixture's run (the ingest's repair, as the
  `ingest` requirement "Lone re-send of linked attachment bytes is a
  blob-plane noop" states: the file reports noop, the blob is written
  once and the flag cleared), and the restore is read back: the store
  holds the blob's file again and the API lists the attachment not
  missed; only then is the file removed again; the fixture accumulates
  no run, both cells pass on a clean seed and on a grown one, and with
  the repair skipped the read-back reds (the API still lists the
  attachment missed); the sibling fixture's cells restore each of its
  attachments the same way and pass on both worlds, as cells are added

### Requirement: A journey waits on a stable fact

A journey SHALL wait for a fact (an attribute, a URL, a scroll
position, a count) and SHALL NOT sleep for a fixed time and then read.
The law binds new journey code; the fixed waits that predate it stand
grandfathered where they are, and the two journeys the ledger caught
landing after it with no exception recorded (the row semantics' four,
the tab trap's six) are converted by fix-test-mechanics-batch — a
fixed wait that lands after the law carries the reason it exists in
its change's approved spec, or the review names the site and the fact
it should wait on.

A state the product releases after a paint (the vendored viewer's scroll
lock) is waited for, never read once after the element that owned it
left. A delay the product chooses is a fact as the product REQUESTS it: a
journey SHALL pin the delay the page hands its timer, and SHALL NOT bound
it from above by elapsed wall clock, which a busy box stretches. A
recorder a journey installs in the page SHALL be in place, its
installation awaited, before the input it records is sent: sent together,
the input can be handled first.

The three journeys that batch's code review caught in the same debt
(the defect look's eleven, the runs narrow's fifteen, the mobile
comments' two: twenty-eight sites, the ledger's twenty-two and the
phone tier batch's six) are converted by fix-test-mechanics-batch-2;
the tree's other post-law waits are ledgered in its follow-ups list
with their count in the change's record, not swept by it. A scroll the
journey brings about itself (a viewport grown so every row enters the
lane's box) is waited on the same way: the growth runs inside the poll
until the position holds and stays held, never a fixed number of
growths before a poll that cannot grow; the registry row-name
journey's settle is converted by the same change.

#### Scenario: The scroll position
- **WHEN** a journey asserts something that needs a list scrolled
- **THEN** it polls the scroll position until it holds, and states the
  row count that makes the scroll possible

#### Scenario: A fixed wait lands with no recorded reason
- **WHEN** a change lands a journey that sleeps a fixed time and then
  reads, and its approved spec records no reason for the wait
- **THEN** the review returns a fix verdict naming the site and the
  fact it should wait on, and the wait is converted to that fact

#### Scenario: A lock released after the paint
- **WHEN** a journey closes the trace notice and reads the page's scroll
  lock
- **THEN** it polls until the lock is released; with the lock held for
  good the poll times out red

#### Scenario: An exit delay on a busy box
- **WHEN** the house-laws cell closes the notice by Escape under
  `prefers-reduced-motion: reduce` on a loaded box
- **THEN** it passes whatever time elapsed, the notice having requested
  one delay of 80ms for its close; a close that requests the 120ms of the
  fade, or closes with no delay, reds it

#### Scenario: The journey brings the scroll about itself
- **WHEN** a journey grows the viewport so a list fits its lane and
  the page grows with it under load (a late batch of rows)
- **THEN** the poll grows and reads until the position holds across
  two reads, the clock bounding the whole; a fixed number of growths
  before a poll that cannot grow is not a wait on the fact, and the
  review names it

### Requirement: A stale journey is brought to the product's truth

A journey that fails because the product's contract moved SHALL be
rewritten to the product's current truth (a selector, an accessible
name, a storage key, a control's state) and shown green, and the
rewrite SHALL cite the source line that holds the new truth.

#### Scenario: The badge's accessible name changed
- **WHEN** the nav item's aria-label reads `Test runs, 1 new test run`
- **THEN** the journey asserts that spelling, citing the store line
  that builds it

#### Scenario: A width moved from local storage to preferences
- **WHEN** the report's tree width is stored as a preference
- **THEN** the journey asserts the width through the preference or
  through the reload, never through the retired key

#### Scenario: A dialog's markup changed
- **WHEN** the hide confirmation no longer carries the journey's
  selector
- **THEN** the journey locates the dialog by its current contract, and
  still proves the hide and the unhide

#### Scenario: The missed flag's truth is the ledger's, never a probe
- **WHEN** the journey `awesome-trace-opener.e2e.ts` stages its missed
  trace fixture (the run `journey-trace#2`: one failed result carrying
  a trace-typed zip at or above the pack ceiling — a standalone blob under
  the default world (`limits.pack_ceiling_kb`, 64 KiB; below it the zip
  would be a member of its batch's pack, with no file to remove), the
  staging pinning that size against the knob so a later ceiling change
  reds there naming it — and the explicit finish) and the blob's file is
  removed
  from the journey store behind the ledger, an object removed from
  storage without the ledger knowing it, the state the `web-ui-reports`
  requirement "Missing attachments follow the registry" and the
  `storage` requirement "A registered-but-absent blob is flagged, never
  probed for" state (`fix-storage-trust-registered-blobs`: the report
  reads the ledger and the eager per-attachment probe is gone)
- **THEN** the cell `trace-blocked-notice-missed` is re-cut to that truth
  in three phases, each read back before the next: (a) THE LAZY TRUTH,
  the store holds no file for the hash and the API lists the attachment
  not missed (the ledger's row stands unflagged); (b) THE FIRST LAWFUL
  FLAG, the read: one request for the attachment's bytes, to the viewer
  URL the API's own listing hands out, made by the cell's request
  context and never by the page (the fetch guard would count the
  designed 404, and the vendored download saves a 404's body as the
  file), answers 404 `report-attachment-unavailable` (the storage's
  not-found); (c) the API now lists the attachment missed, and the
  mount's vendored row marks it missed and disables its download, the
  notice reads its no-download copy, and every assertion of the
  standing cell holds as before; with the reader's not-found flag
  removed (`blobstore.Reader`) the read still answers 404 and phase (c)
  reds; with the memo's flagged-set input removed (`store.attStamp`)
  phase (c) reds the same way; with the eager per-attachment probe
  restored phase (a) reds (the old law: the CI's red on the landed
  tree); with the prune skipped phase (a) reds on the store's read and
  phase (b) on the status (200, the bytes) (each red)

#### Scenario: The sweep flags the row through its own door
- **WHEN** a second cell of the same file stages the same state (the
  file removed behind the ledger, the row unflagged) and calls the GC's
  verify through the job's own door, the journey world's own binary
  under the journey recipe's environment, `admin job run gc` (the server
  offers no route for it: the job is the registry's, called by the CLI
  or by the server's own daily schedule), reading the run's summary
  from the process's output
- **THEN** the job ran (its outcome is `ok`, never `skipped`: a
  skipped claim is a red, never a pass), the summary counts at least
  one row flagged missing (`blobs_missing_flagged`), the API lists the
  fixture's attachment missed, and the mount's vendored row marks it
  missed and disables its download; the cell waits on the process's
  exit, never a fixed time, and gives itself the sweep's own duration;
  with the sweep's flag removed (`verifyBlobs`) the summary counts none
  and the API still lists the attachment present (red); and the sweep is
  the world's own nightly pass called by name: a kept scratch older
  than the ladder's shortest TTL or grace window is pruned as its own
  02:00 pass prunes it, and `just journey-clean` is the remedy when a
  fixture dies of it

#### Scenario: A packed attachment is missed from its tombstone through the ladder's own door
- **WHEN** a third cell of the same file stages the packed world's own
  truth (openspec add-ingest-batch-packs, ruling 8): a run
  `journey-trace#3` in its own project `journey-trace-pack`, one failed
  result carrying a SMALL trace-typed zip — below the pack ceiling, a
  member of its batch's pack, read back so (no blob file for its hash,
  one pack object under the run's `packs/` prefix carrying the pack's
  magic) — the API's listing read before any tombstone (not missed; the
  read builds the report's memoized snapshot, the reader's common case),
  then the attachment tombstoned through the retention ladder's own
  door: the project's settings file in the journey config dir giving it
  a one-byte ceiling (`storage.quota_bytes`), and `admin job run quota`,
  the journey world's own binary under the recipe's environment, awaited
  on its exit
- **THEN** the job exits zero with its sweep not refused, the listing
  after the door says `missed` with no read of the bytes and no GC run
  between the two listings, and the mount's vendored row marks the
  attachment missed and disables its download; with the tombstone rule
  removed (`reports.store`'s truth table) the listing after the door
  says present (red); with the run's tombstones dropped from the memo's
  stamp (`reports.store.attStamp`) the listing after the door says
  present, the cached snapshot's word (red); on a kept scratch the
  tombstone stands (no door un-tombstones a reference): the cell
  re-asserts it, its fresh-world legs named in its log, and passes all
  the same; every other cell of the file reads its attachments through
  the mount's own doors and never a blob file by path, so the packed
  world moves none of them

### Requirement: Quarantines are explicit, ledgered and self-expiring

A quarantined journey or spec SHALL carry the runner's expected-failure
annotation, which runs the test and fails the run when it passes
(`test.fail()` in Playwright, `it.fails` in vitest; never `test.fixme`
or a skip, which never run and so can never report an unexpected pass),
with a reason and an owner. A check in Tier 2 SHALL grep for both forms,
fail on an annotation without a reason or an owner and SHALL print the
count. A quarantined test that passes SHALL fail the run by name so
that its quarantine is lifted.

#### Scenario: The reason or the owner is missing
- **WHEN** a quarantine annotation lacks its reason or its owner
- **THEN** `just check` fails naming the file and the line

#### Scenario: The quarantined test starts passing
- **WHEN** the product fix lands and the quarantined test passes
- **THEN** the run fails naming the unexpected pass, and the change
  that landed the fix removes the annotation

#### Scenario: The count is read
- **WHEN** Tier 2 runs
- **THEN** the check prints the number of quarantined tests beside its
  result

### Requirement: The scale family states its precondition

The scale family SHALL run where its precondition is stated: a recipe
that times the reference workload ("A timed cell measures the box before
it judges the page") before the first timed cell and, when it runs slower
than the factor allows, reports the run as not measured with the
reference, its record and the load instead of failing. A box without a record
is not a busy one: there the recipe SHALL go on, every leg and the motion probe
SHALL run with their counted checks judged, and each timed reading SHALL report
"not measured: no reference for this box" and fail nothing outside the
quiet-box run. The motion probe SHALL run in both forms of the recipe. Its fixtures
SHALL be seeded by the recipe, idempotently, before the tests, and
never inside a timed test.

The quiet-box run SHALL be the same recipe in its strict form, run by
hand on a quiet box before a release. It SHALL measure every timed cell,
the motion probe's among them, and SHALL fail on a cell that is over its
limit and on a cell that is not measured, for whatever reason. It SHALL
fail too when the reference runs more than 1.25 times faster than its
record, which was then taken on a busy box and is recorded again.

#### Scenario: The box is busy
- **WHEN** the reference runs slower than the factor allows
- **THEN** the recipe reports not measured with the reference and the
  record, and fails no test

#### Scenario: The box has no record
- **WHEN** the plain run starts on a box without a record
- **THEN** it seeds and runs every leg and the motion probe, judges their counted
  checks, reports each timed reading "not measured: no reference for this box"
  and exits 0; stopping before the seed reds the harness's own cell

#### Scenario: The box is quiet and the surface regresses
- **WHEN** the reference is within the factor and a scroll exceeds its
  frame budget
- **THEN** the recipe fails naming the surface and the measurement

#### Scenario: The fixtures are absent
- **WHEN** the recipe starts on a scratch server without the scale
  fixtures
- **THEN** it seeds them before the first test and reports progress,
  and no timed test waits on the seed

#### Scenario: A measurement is missing in the quiet-box run
- **WHEN** the quiet-box run ends with one timed cell not measured and
  every other one green
- **THEN** it fails naming the cell and the reason; the same result in
  the plain run exits 0

### Requirement: The journey recipe owns its scratch state

The journey recipe SHALL treat its scratch directory as its own: a
fresh start seeds it with the owner-data guard overridden for that
directory alone, with a comment saying why no owner data can be there.
The seed's guard SHALL read each size as one number, the directory's
total (`du -sm`; a first line would be a subdirectory's size), and SHALL
name the directory it measured in its message, so that it protects the
owner's `.demo` data from a wipe instead of being silently inert.

#### Scenario: The scratch directory has grown
- **WHEN** the scratch directory holds more than the standard seed
  footprint
- **THEN** the journey seed runs, and the guard's refusal cannot fire
  on the recipe's own directory

#### Scenario: A directory with subdirectories
- **WHEN** a directory's total exceeds the limit and its first
  subdirectory does not
- **THEN** the guard compares the total as a number (no `integer
  expression expected`), refuses, and its message names the directory
  it measured

### Requirement: The seed scripts keep their scratch private to the run

A seed script SHALL write every file a run creates — the response
capture an id is read from, the id, a request body, a fixture's upload
files — under ONE directory the run owns, made with `mktemp -d` under
`${TMPDIR:-$HOME/.tmp-ci}` (the parent created when absent), and SHALL
remove it on every exit path: a normal end, a failed command, an
explicit `exit`, and an interrupt (INT, TERM or HUP; SIGKILL excepted).
The scripts this binds — `web/scripts/demo-seed.sh`,
`web/tests/journey/seed-journey.sh` and `scripts/demo-triage-repair.sh`
— SHALL name no path under `/tmp`. Nothing else SHALL change: the same
requests in the same order, the same lines said, the same exit codes.

#### Scenario: Two seeds run at once
- **WHEN** two runs of one seed script run at once under ONE shared
  `TMPDIR` (every lane's, under the justfile's one `export TMPDIR`),
  each against its own fresh server, and each create is answered to
  both runs together
- **THEN** each run ends with exit 0, and the ids it read from its
  response capture are its own server's: every testrun id a run
  addresses on its server is one that server minted, none is empty, no
  server is addressed with another's id, and no directory of either run
  remains under the `TMPDIR` they share

#### Scenario: The run is interrupted, or fails
- **WHEN** a run is sent TERM to its process group while a request is
  in flight, ends on a failed command, or exits explicitly before its
  work is done
- **THEN** no directory of the run remains under the `TMPDIR` the run
  was given

#### Scenario: A fixed path is written back
- **WHEN** a `/tmp/` literal is written back into one of the three
  scripts
- **THEN** the source pin reds, naming the file and the line

### Requirement: The fetch guard judges a failure by its kind
Every journey's fetch guard SHALL judge a failure by its kind. The
guard (`collectFetchFailures` in `web/tests/journey/helpers.ts`) SHALL
count as a failed fetch: an HTTP status of 400 or more (except the
designed probes the helper names), a request that failed for a server or
network reason (its own error text — a refused connection, a failed
request, an unresolved name), or a page error. A CANCELLED request —
`net::ERR_ABORTED`, the text Chromium gives a client-side cancellation (by
its construction: a navigation's cancel of what was still in flight, an
`AbortController`, a teardown — any method, any URL) — SHALL NOT count: it
is not a server or network failure. The
exemption SHALL match that full text and nothing else, and SHALL be
pinned by negative controls that stage a refused and a failed request and
read the guard's list by name (`fetchGuard.e2e.ts`).
A positive control SHALL stage a cancelled request on an API URL
(`route.abort('aborted')`, witnessed on `requestfailed` as exactly that
text) and read the guard's live list free of it; the same cell SHALL read
the exemption exact: the text with a suffix, or behind one, given to the
collector, is counted.

#### Scenario: A navigation-cancelled request does not fail a cell
- **WHEN** a journey leaves a page by `goto` while that page's requests
  are still in flight, and the harness reports them on `requestfailed`
  as `net::ERR_ABORTED`
- **THEN** the guard records none of them and the cell's `clean` holds

#### Scenario: A refused connection fails a cell
- **WHEN** the events stream's request is refused at the route level
  (`net::ERR_CONNECTION_REFUSED`) or an API request fails
  (`net::ERR_FAILED`)
- **THEN** the guard records it by name with its text, and a cell
  asserting `clean` reds

#### Scenario: A cancelled API request is exempt, and only by its exact text
- **WHEN** an API request is aborted at the route level and the harness
  reports it on `requestfailed` as `net::ERR_ABORTED`
- **THEN** the guard's list does not name it, while the collector, given
  the same text with a suffix or behind one, records it

#### Scenario: A cell's own staged answer is read by name, never exempted
- **WHEN** a journey stages a condition whose designed answer is an HTTP
  status of 400 or more that the PAGE itself fetches (the embedded
  report's own download of an attachment removed behind the ledger's
  back, answered by the storage's not-found inside the lazy law's window;
  `awesome-trace-opener.e2e.ts`, its `attachment-download-refused`,
  `attachment-refused-in-modal` and `attachment-guard-scope` cells)
- **THEN** the cell reads the guard's live list (`fetchFailures`) and
  asserts it equals exactly the lines its staging designed (each refused
  read's status, method and URL, and the routed status it staged), never
  `clean`, and `DESIGNED_PROBES` gains no entry for it (the helper's
  exemptions are the product's standing contracts, never one cell's
  staged condition); with the shell's refusal leaving an uncaught error
  in the page the list carries a PAGEERROR line and the cell reds

### Requirement: Performance budgets are counted in the gate and timed on a quiet box

The web performance budgets SHALL be pinned in two places. The journey gate
SHALL assert what does not depend on the box: the bytes of script a view asks
for on a first visit, which files are among them, how many rows are mounted,
how many requests precede the first paint. The scale family SHALL time what
does: the answer to an input, the dropped frames of a scroll and the largest
paint, on its own fixtures and under its own precondition.

The gate's seed SHALL carry a run large enough for a row count to fail: 600
results in three suites, whose tree arrives with 204 rows open and holds 584
with every level open. It SHALL be seeded by the public API into a project of
its own, once. The counts on the 10,000 result run SHALL stay in the scale
family.

A count that reds SHALL name the view, the budget, the measured value and the
five largest files, so the reader sees what joined the route. A timed cell
SHALL take the median of three visits that count.

#### Scenario: A heavy import joins a route

- **WHEN** a change imports the chart engine statically into the report
- **THEN** the journey gate fails on every box, naming the report, its budget
  and the chart engine's file

#### Scenario: The box is busy

- **WHEN** the journey gate runs while other lanes load the box
- **THEN** no performance cell in it reads a clock, and none fails for the load

#### Scenario: The tree's scroll regresses on a quiet box

- **WHEN** the reference stands at its record and the report tree's scroll drops
  five frames or more in two seconds
- **THEN** the family fails naming the tree and the count

#### Scenario: Every row is mounted again

- **WHEN** a change renders every open row of the report's tree
- **THEN** the journey gate fails on every box, on the 600 result run, with 204
  rows against the bound of 100

### Requirement: A timed cell measures the box before it judges the page

A cell that reads a clock SHALL first time a fixed reference workload, and SHALL
time it again after each visit, once the visit's page is closed. The workload SHALL be the same computation every
time (script, then elements built and laid out), run in the same browser at the
same processor slow-down, on an empty page with none of the product's code or
styles, as the median of five. Neither the load average nor the frame rate of an
idle page SHALL decide whether the box is quiet.

The workload's quiet-box duration SHALL be recorded for each processor model,
browser version and slow-down in a committed file. Only the recording command
SHALL write it, never a test run, and it SHALL refuse takes that spread more
than 1.25 times. The record and the quiet-box run SHALL be taken by hand on a
quiet box with the processor's clock held (no boost, one kind of core, the same
for both), and the record committed. A record SHALL name that state beside the
processor and the browser, and a run in another state SHALL report "not
measured: no reference for this box".

A visit SHALL count only when the reference before it and the reference after it
both ran within 1.25 times the record. A visit that does not count SHALL be
taken again, up to six visits for the three that count. For a visit that counts, the limit SHALL be
multiplied by the slower reference's ratio to the record, and SHALL never be
made tighter. When the median is over the limit and the visits that count spread
more than 1.5 times, two more SHALL be taken and the five judged. A cell that is then
over its limit SHALL be judged once more from the start, and SHALL fail only when
both judgements are over: a burst that falls inside the visits and between the
references is seen by neither reference.

A cell with fewer than three visits that count SHALL report "not measured: busy
box"; a cell over its limit whose five visits still spread more than 1.5 times
"not measured: unsteady"; a box without a record "not measured: no reference for
this box". Each SHALL name the cell, the reference, the record and the values
read, and SHALL fail nothing outside the quiet-box run.

#### Scenario: The box is slower than the factor

- **WHEN** the reference runs at 1.3 times its record or slower, before or after
  every visit
- **THEN** the cell reports "not measured: busy box" with both durations and does
  not fail; judging the visits anyway reds the harness's own cell

#### Scenario: The box turns busy during a visit

- **WHEN** the reference before a visit is within the factor and the one after it
  is not
- **THEN** the visit does not count and is taken again; dropping the second
  reference reds the unit cell

#### Scenario: The box is a little slower

- **WHEN** both references run at 1.2 times the record and an input with a limit
  of 200 ms is answered in 230
- **THEN** the cell passes, its limit being 240, and prints the value, the limit
  and the ratio; judging against 200 reds the unit cell

#### Scenario: The product is slower

- **WHEN** the reference stands at its record and a view paints over its budget in
  three visits within 1.5 times of each other
- **THEN** the cell fails with the values and the budget: the reference holds no
  product code, so a slower product never reads as a busy box

### Requirement: The motion probe reads its own windows

The styleguide's motion probe SHALL judge only the frames inside the
interaction it measures. It is a timed cell: it SHALL take the reference before
and after its interactions, and on a box slower than the factor it SHALL report
"not measured: busy box" and fail nothing outside the quiet-box run. Its dropped-frame rule SHALL compare like
with like: a frame's time and its limit are both wall time, or both budget
time.
An interaction that is over the budget when this requirement lands SHALL
be named in the probe with its measured number, SHALL not get worse by more than
10 percent, and SHALL leave the list when it is cured.

#### Scenario: A slow frame between two interactions

- **WHEN** a frame is dropped before the first interaction starts
- **THEN** the probe does not count it; reading the whole run's frames reds
  the probe's own unit cell

#### Scenario: A slow frame inside an interaction

- **WHEN** an animation frame inside the card's opening exceeds the budget
- **THEN** the probe fails and names the interaction and the frame

### Requirement: A clone's journey world can be copied from a snapshot

`just journey-world-seed make` SHALL seed one world with the journey
serve recipe, stop its server, and keep the database, the blobs and a
`seed-info` naming the commit, the key, the clock, the testrun count and
the file count. `just journey-world-seed apply <tree>` SHALL copy that
world into the tree's journey directory (a clone's or a lane
workspace's) and print one seeded line.

The snapshot SHALL be keyed by a hash of the inputs of the tree it is
applied to: the two seed scripts, the fixtures they upload, the
migrations, the test plugin and the journey serve recipe. `apply` SHALL
refuse a snapshot of other inputs, and one older than the age bound (24
hours by default), and SHALL name the cure. `apply` SHALL never replace a
world that is there. `make` SHALL refuse changed product code (the key
cannot see it), a tree that already holds a world, and a port another
process holds, and SHALL write no snapshot when it refuses.

The provisioning of a lane workspace SHALL apply the snapshot and SHALL
go on without a world when it is refused, keeping the line. `just
lane-seeds`, run by the master after a merge, and at any beat that finds
the newest journey world older than 12 hours (`lane-workspaces`, "A
workspace starts from its base's build"), SHALL remake the snapshot in
the base workspace at the merged commit when the newest is older than
half the age bound or of other inputs, so that a lane on a working day
finds one within the bound: it runs `just journey-clean`, then `just
journey-world-seed make`, since `make` refuses a tree that holds a world.

A lane that needs a fresh world (a migration, a fixture change, a change
to what ingest or triage stores) SHALL seed it itself, as before.

#### Scenario: A stale snapshot is refused

- **WHEN** `apply` runs for a tree whose seed script, fixture,
  migration, test plugin or serve recipe differs from the snapshot's
- **THEN** it ends non-zero, writes no world and names `just
  journey-world-seed make`
- **AND** a change to any other recipe leaves the snapshot applicable

#### Scenario: A current snapshot is applied

- **WHEN** `apply` runs for a tree with the snapshot's inputs and no
  world
- **THEN** the tree holds the database and the blobs, and the line says
  from which commit, when, under which key and how many testruns and
  files

#### Scenario: The snapshot has aged past the bound

- **WHEN** a lane workspace is provisioned and the newest snapshot is
  older than the age bound
- **THEN** the provisioning goes on, the workspace holds no world, and
  the line names the cure

#### Scenario: The snapshot nears the bound

- **WHEN** `just lane-seeds` runs and the newest snapshot is 13 hours old
- **THEN** it runs `just journey-clean`, then remakes it

### Requirement: Journey files run on local shards

`just journey-shards <N> <files...>` SHALL run the files on N shards, each
with its own applied world, server, port, artifacts directory and one
Playwright process with one filter. Each shard's port SHALL be free before
its server starts and held by that server after. N SHALL be lowered, and
the line SHALL say so, when the available memory is under 2 GB a shard.
With fewer files than shards the cells of a file SHALL be split; with at
least as many, whole files, at least one on every shard. A journey file
that reads or writes the world's files SHALL use its own shard's world.

One shard run at a time SHALL go in a clone: a second is refused and
touches nothing of the first. Servers a killed run left SHALL be stopped,
by recorded pid and executable, before the ports are checked. `just
journey-clean` SHALL stop such servers before it removes their worlds, and
SHALL refuse while a shard run is going, whose servers and worlds stand.

The run SHALL end with one summary that adds the counts of all shards and
names the failed cells. A shard that had nothing to run SHALL be reported
as such and is no failure. It SHALL fail when any shard fails, when a shard
ends without a summary, and when no cell ran. Every server the run started
SHALL be stopped when it ends, by its recorded pid and executable.

#### Scenario: One shard fails

- **WHEN** one of N shards ends red, or ends without a closing count
- **THEN** the run ends non-zero and the summary names that shard

#### Scenario: Files of unequal length

- **WHEN** a file of 1 cell and a file of 134 cells run on 2 shards and
  every cell passes
- **THEN** each shard runs one of the files and the run ends green

#### Scenario: A run after a killed one

- **WHEN** a shard run was killed and its servers still hold their ports
- **THEN** the next run stops them and goes on

#### Scenario: A second run during a live one

- **WHEN** `just journey-shards` or `just journey-clean` runs in a clone
  whose shard run is going, on any port range
- **THEN** it ends non-zero, and the live run's servers and worlds stand

#### Scenario: A box short of memory

- **WHEN** 4 shards are asked for and 5 GB are available
- **THEN** 2 shards run and the run says it lowered N

### Requirement: A letter after a Tab walk waits for the letters to be live

A journey SHALL wait for a filter bar that had the focus to rest before it
presses one of a list's letters, whether the focus left it by a Tab walk or
by a blur: the wait is the journey's own discipline (the bar at rest is a
stable fact: its overlay, its +N and its class settle together), kept from
fix-small-2026-12-29-list-keys-j7-world. Since fix-registry-key-race it is
no longer the product's need: the letters are live the moment the focus
leaves the bar (web-ui-defects, "The registry's letters are live the moment
the filter bar loses the focus"). The wait is the shared helper
(`filterAtRest`), never a sleep.

#### Scenario: The Defects walk on a fast runner
- **WHEN** a J7 cell Tabs through the filter bar into the Defects list and
  its next letter is `j` or `x`, with tracing off
- **THEN** it waits until the bar has left its editing state, and the letter
  acts; without the wait, a letter that lands while the bar still holds that
  state is dropped and the cell reds

#### Scenario: A refused filter, then the letters
- **WHEN** a cell blurs the filter bar after a refused filter and presses `j`
  then `x` over the list the refusal has emptied
- **THEN** it waits until the bar has left its editing state first, so the
  letters are live and still select nothing because no row stands; without
  the wait the letters are dropped and the cell proves nothing

### Requirement: A fixture credential is built at run time

A journey SHALL build a fake credential it answers with at run time from
plain parts, and SHALL NOT write it whole as a literal: the secret scan reads
a key-shaped literal as a leak, whatever file holds it.

#### Scenario: The minted token the reveal dialog shows
- **WHEN** a cell stages the server's answer to a token being minted and the
  secret scan reads the tree with its committed configuration
- **THEN** the cell's reveal dialog shows the built token and the scan reports
  nothing in the journey's files

### Requirement: A journey file too long for one CI shard is dealt by cells

A journey file whose cells do not fit one CI shard SHALL run in parallel
mode (`test.describe.configure({ mode: 'parallel' })`), so that `--shard`
deals its cells in chunks. Every cell of such a file SHALL stand on what
the file's `beforeAll` seeds and on what the cell itself does, never on a
cell before it: a chunk runs on a server that the earlier chunks never
touched. The server still sees one cell at a time (one worker).
`touch-floors.e2e.ts` is such a file.

#### Scenario: The touch floors are dealt over several shards

- **WHEN** `playwright test --list --shard=i/16` runs over the journey gate
- **THEN** `touch-floors.e2e.ts`'s cells are listed by more than one shard,
  each cell by exactly one; with the file's parallel mode removed one shard
  lists all of them

#### Scenario: A chunk starts in the middle of the file

- **WHEN** a shard runs its chunk on its own fresh server
- **THEN** its cells pass with no earlier chunk run there

### Requirement: The touch floors run when a change can move them

The journey gate on `main` SHALL run `touch-floors.e2e.ts` when the run's
commit differs, in `web/`, in `scripts/journey*`, in the `justfile` or in
`.github/workflows/ci.yaml`, from the newest of its ancestors whose `ci`
push run on `main` ended `success`; it SHALL skip that one file only when
it does not. A rename counts both its paths. Whenever the difference
cannot be established (no such run, no token, an API or diff error, an
empty diff) the file SHALL run. A manual run with `all_journeys` set SHALL
run it. A skip SHALL be said in the journey job's log:
`journeys: touch-floors skipped by the plan (no web change)`. Every other
file of the gate SHALL run on every run that runs the gate, and `just
journey` with `JOURNEY_TOUCH_FLOORS` unset SHALL run every one of them.
A pull request runs the cells of that file it names
(`pull-request-flow`).

#### Scenario: A server-only push behind a green one
- **WHEN** a push to `main` changes Go, docs or specs alone and the run of
  the commit before it ended `success`
- **THEN** `plan` publishes `touch_floors=false`, no shard lists a cell of
  `touch-floors.e2e.ts`, every other file runs (`touch-floors-settings.e2e.ts`
  included) and each journey job's log says the skip

#### Scenario: A server-only push behind a cancelled web push
- **WHEN** a push changes `web/`, its run is cancelled by a server-only
  push, and the newest green run is older than both
- **THEN** `touch_floors` is `true`; with the base taken from the push's
  `before`, or with `false` answered when no green run is found, the pin
  reds

#### Scenario: The plan cannot tell
- **WHEN** the API refuses, names no green ancestor, or the token is absent
- **THEN** `touch_floors` is `true`

