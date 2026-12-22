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
