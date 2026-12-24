# journey-battery Specification (delta)

## MODIFIED Requirements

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
