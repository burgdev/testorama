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
the landing's settled state (the template picker when board-less, or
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
that measures the main thread's idle floor before the scroll probe and,
when the floor exceeds the family's bound, reports the run as not
measurable with the measured load instead of failing. Its fixtures
SHALL be seeded by the recipe, idempotently, before the tests, and
never inside a timed test.

#### Scenario: The box is busy
- **WHEN** the idle floor exceeds the probe's bound
- **THEN** the recipe reports not measurable with the floor it
  measured, and fails no test

#### Scenario: The box is quiet and the surface regresses
- **WHEN** the floor is within the bound and a scroll exceeds its frame
  budget
- **THEN** the recipe fails naming the surface and the measurement

#### Scenario: The fixtures are absent
- **WHEN** the recipe starts on a scratch server without the scale
  fixtures
- **THEN** it seeds them before the first test and reports progress,
  and no timed test waits on the seed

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

