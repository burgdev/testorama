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
  or sweep flagged it), by either of the two cells that stage it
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
  attachment missed)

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
  a trace-typed zip, the explicit finish) and the blob's file is removed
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
