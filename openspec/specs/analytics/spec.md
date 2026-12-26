# analytics Specification

## Purpose

The analytics plane: opt-in product telemetry, usage rollups with watermarks, milestones over runs, and metric history with its trends and viewer integration.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `analytics` — 7 requirements — opt-in product telemetry providers — secondary: the TUI proxy lane serves the TUI
- `milestones` — 7 requirements — the milestone entity, aliases and membership derivation
- `metric-history` — 5 requirements — metric extraction, series identity, viewer integration
- `analytics-rollup` — 5 requirements — usage rollups with watermarks and retention interplay
## Requirements
### Requirement: Zero telemetry by default
A deployment with no analytics and no error DSN configured SHALL make
exactly zero outbound requests the operator did not configure: no
check-in, no version ping, no usage stats, no crash reports, no
beacon. The SPA shell SHALL serve byte-identical to the built bundle
(no injected tags, the base CSP unchanged), no analytics provider
adapter SHALL initialize, and the TUI proxy endpoints SHALL drop
every event without forwarding. A test SHALL boot a fresh server,
load the SPA surface and assert zero unexpected connections.

#### Scenario: Fresh boot phones home never
- **WHEN** a server boots with default configuration and a client loads the SPA and the read endpoints
- **THEN** no outbound connection is attempted anywhere, the served shell equals the embedded bundle document, and the CSP is the locked-down baseline

### Requirement: Global analytics config, native providers only
Analytics SHALL be deployment-global configuration (`[analytics]` in
testorama.toml or `TESTORAMA_ANALYTICS_*` env; boot-time only), with
exactly two NATIVE providers: `umami` and `plausible`: plus the
default `none`. Every other tool SHALL be a plugin build registering
through the provider registry, never a config token. Configuration
SHALL validate loudly at boot: unknown provider tokens, a provider
without both `script_url` and `site_id`, stray values next to
`provider = "none"`, and non-http(s) or non-absolute script URLs are
errors.

#### Scenario: Half-configured analytics refuses to boot
- **WHEN** the config sets a provider but not both script_url and site_id (or sets script_url without a provider)
- **THEN** configuration resolution fails at boot naming the offending knob

#### Scenario: Unknown provider is not a config token
- **WHEN** the config sets provider = "matomo"
- **THEN** boot fails listing the native set and pointing at the plugin system

### Requirement: The provider seam mirrors the plugin protocol
The provider seam SHALL match the plugin-platform protocol methods
1:1 (openspec add-plugin-platform: plugins speak public JSON-RPC,
never internal signals): `analytics.describe` (script tag, CSP
origins, config schema fragment for one resolved configuration; an
error is a boot-refusal) and `analytics.forwardEvent` (one server-side
event). Every type crossing the seam SHALL be plain JSON-shaped data,
and the provider package SHALL NOT import server/config internals -
so the compiled-in adapters lift into protocol-speaking processes
with zero reshaping.

#### Scenario: The seam is liftable
- **WHEN** the add-plugin-platform lane moves a provider behind stdio JSON-RPC
- **THEN** the describe/forwardEvent method shapes and payload types are unchanged: only the transport moves

### Requirement: Auto-pageview disabled, route names only (data-content ban)
Provider script tags injected into the SPA shell SHALL disable
auto-pageview tracking: Umami's tag SHALL carry
`data-auto-track="false"` (the switch every supported tracker reads;
`data-auto-pageview` is read only from v3.2.0 on and SHALL NOT stand in
for it); Plausible SHALL only accept the manual
script variant (`script.manual.js` or a manual combo: the
auto-tracking `script.js` is refused at boot). The SPA shim SHALL
track the ROUTE NAME (`to.name`; settings carries the section when it
is one of the settings topics, and the bare route name otherwise), never
the resolved path, and events SHALL carry feature variants only
(compare_mode, filter_applied, export_used, grouping_used with their
whitelisted property keys). No user identifiers, no test data
content, no project/run/test names. A PAGE VIEW IS COUNTED FOR A
NAVIGATION THAT COMPLETED, AND FOR NO OTHER: the SPA hands the shim a
route only when the router reports its navigation as not failed. A
navigation a later one supersedes (cancelled), a navigation a guard
refuses (aborted) and a navigation to the page already shown
(duplicated) count none — the target of a cancelled navigation is a
page the reader never reached. A navigation a guard redirects counts
once, for the route it landed on.

THE UMAMI SEND: for page views and events alike the shim SHALL hand
the tracker a function (`umami.track(build)`), never a name or an
object. The payload the tracker offers that function holds the
resolved path, the page title and the referrer, so the shim SHALL
return a payload built from an allowlist and SHALL pass nothing else
through. A page view carries exactly `website`, `hostname`, `screen`,
`language` (the tracker's own values) and `url` (the route name). An
event carries those five, with `url` the route name of the last page
view, plus `name` and, when the event has properties, `data`. No
`title`, no `referrer`, and no key a later tracker adds.

THE TRACKER ARRIVES AFTER THE BUNDLE: the server's tag runs after the
bundle's own script, so the shim SHALL look for Umami's global at
each send, never once at import. A send made before the page's `load`
event while the global is absent SHALL be held and sent, in the order
made, on `load` or just ahead of the next send made once the global
exists, whichever comes first; with the global still absent after
`load` it is dropped.

THE OLDEST SUPPORTED TRACKER is Umami v2.1.0, the first release tag
whose `track` takes a function. An older tracker records nothing from
the web UI (v2.0 refuses the function, v1 has no `umami.track`) and
receives no path and no title from the shim.

#### Scenario: Umami's own tracking is off
- **WHEN** a deployment configures umami
- **THEN** the injected tag carries the script URL, the website id and
  `data-auto-track="false"`, and nothing else; with that attribute
  removed or renamed the tag's cell reds

#### Scenario: A send carries the allowed keys and no others
- **WHEN** the tracker's own payload holds a page title, a resolved
  path, a referrer, a tag and a distinct id, and the SPA sends a page
  view and then an event
- **THEN** each payload holds exactly the keys named above, with the
  route name as `url`; a `title` or a `referrer` passed through, the
  path taken as `url`, or the object or name form in place of the
  function form reds

#### Scenario: A page view made before the tracker has run is sent once it has
- **WHEN** the page has not loaded, the tracker's global does not yet
  exist, two page views are made, and then the tracker runs and the
  page loads
- **THEN** the tracker receives both route names, in order, once each;
  with the global read once at import, or with nothing held, it
  receives none

#### Scenario: No tracker, nothing sent later
- **WHEN** the page has loaded without the tracker's global and a page
  view is made
- **THEN** it is dropped: a tracker that appears afterwards receives
  only what is made after it

#### Scenario: An unknown settings section is not sent
- **WHEN** the SPA lands on `/settings?section=secret-project`
- **THEN** the page view's `url` is `settings`; with the section sent
  unchecked the cell reds

#### Scenario: Plausible auto-tracking script refused
- **WHEN** a deployment configures plausible with the default auto-tracking script URL
- **THEN** the server boots with analytics OFF, loudly (log + event-stream alarm), naming the manual variant as the fix

#### Scenario: Route names, never paths
- **WHEN** the SPA navigates to /projects/acme/testruns/42/report
- **THEN** the tracked pageview is the route name "testrun-report", and nothing containing the project or run id is transmitted

#### Scenario: A failed navigation counts no page view
- **WHEN** the SPA's page-view subscription runs on a real router: first
  the report's deep-link sequence — the flat report URL lands, the
  resolver's first redirect is still pending when a fragment navigation
  onto the same flat URL supersedes it, and the resolver's second
  redirect lands on the space-scoped report URL with the fragment; then,
  each on its own, a plain navigation, a navigation a later one
  supersedes, a navigation a guard refuses, a navigation to the page
  already shown, and a navigation a guard redirects to another route
- **THEN** the sequence counts exactly ONE page view for
  `testrun-report` — the cancelled redirect's target is never counted,
  its landing is — and every navigation of it that completed counts
  once; the plain navigation counts one, for its route; the superseded
  navigation counts none and the later one counts one, for its route;
  the refused and duplicated navigations count none; the redirected one
  counts one, for the route it landed on; with the failure check removed
  the sequence counts `testrun-report` twice and each failed navigation
  counts one for its target; with the check
  inverted only failed navigations are counted — the sequence's one
  `testrun-report` view is the cancelled redirect's, its landing
  uncounted, and the plain navigation counts none (each red)

#### Scenario: A subscription that is not afterEach is told from the app's line on every guard phase
- **WHEN** the page-view law's cells install the subscription before a
  `beforeResolve` guard that holds a navigation until a later one
  supersedes it, on a minimal real router
- **THEN** the superseded navigation counts none and the later one
  its own (the list is the later route alone); a subscription wired
  to `beforeResolve` through a wrapper that hands the route alone
  survives the standing cells (a navigation cancelled in the
  `beforeEach` phase never reaches a `beforeResolve` guard) and reds
  here, counting the superseded navigation too; the law's own mutants
  red here as on the standing shape; the same wiring made raw (the
  function itself, which declares three parameters) hangs every
  navigation — a red by timeout in a cell and a dead app at the first
  navigation — and is recorded, not pinned
  (`fix-test-mechanics-batch-9`, `web/tests/analytics.spec.ts`)

#### Scenario: The app's own line is read
- **WHEN** the cells install the subscription themselves and no cell
  reads the app's bootstrap
- **THEN** a source pin reads the bootstrap's text with comments
  dropped first (the button law's precedent: a comment cannot opt
  anyone in): the page-view function is handed to exactly one router
  hook and that hook is `afterEach`, by name, bare; the line rewired to
  `beforeEach` or `beforeResolve`, raw or through a wrapper that hands
  the route alone, or to an `afterEach` wrapper that drops the failure,
  reds the pin naming the line; the live line gone while a comment still
  names it reds too (`fix-test-mechanics-batch-9`, `web/src/main.ts`,
  `bootstrap`)

### Requirement: Shell injection point + CSP extension in core
The server SHALL own the generic `<head>` injection point: when a
native provider is configured, its script tag is injected before
`</head>` in the SPA shell document; when an error DSN is configured,
a `<meta name="testorama-errors-dsn">` tag is injected (no inline
scripts: the CSP keeps no inline carve-outs). The CSP SHALL extend
exactly two directives: the script's origin joins `script-src`, the
provider's beacon origin and the error-DSN ingest origin join
`connect-src`; every other directive is unchanged.

#### Scenario: Unconfigured shell is untouched
- **WHEN** no analytics and no error DSN are configured
- **THEN** the shell document and CSP serve exactly as built

### Requirement: The TUI proxy lane (server forwards, closed grammar)
The TUI SHALL NOT integrate an analytics SDK. The server SHALL expose
`GET /api/v1/analytics/active` (the TUI's once-on-connect check;
`active:false` means the TUI never sends another analytics call) and
`POST /api/v1/analytics/event` (fire-and-forget, 204 always; the
server forwards to the configured provider's server-side API or
silently drops when analytics is unset). Both SHALL authenticate with
the session/PAT the TUI already holds at `results:read`: no new
scope. The proxy SHALL forward a CLOSED event grammar only
(tui_view, tui_connected, compare_mode, filter_applied, export_used,
grouping_used, with whitelisted property keys and short string
values); anything else drops. A TUI User-Agent on the active check
SHALL fire exactly one `tui_connected` event per server process, only
when analytics is configured.

#### Scenario: Offline TUI is naturally silent
- **WHEN** the TUI runs against a local file (no server)
- **THEN** no analytics endpoint exists, no call is made

#### Scenario: Smuggled payloads never forward
- **WHEN** a client posts a valid-grammar event with a non-whitelisted property key or an unknown event name
- **THEN** the endpoint answers 204 and forwards only the whitelisted grammar (nothing else)

### Requirement: Sentry-compatible error tracking hard-wired in core
Error tracking SHALL be core wiring (never part of the analytics
plugin): a `[errors]` DSN (Sentry SaaS or the API-compatible
self-hosted GlitchTip) initializes the Go SDK in `cmd` main() BEFORE
any command dispatch: config parse, DB open, migration failures and
boot panics are captured: hooking panic recovery (request
middleware) and error-return paths (the process logger's error-level
bridge). The SPA SDK init SHALL be the first thing its entry module
does (before the app mounts), gated on the injected meta tag. An
empty DSN SHALL leave both SDKs as compiled-in no-ops: nothing
initializes, zero outbound requests. Error events only: no tracing,
no sessions, no replays.

#### Scenario: Crash before the server boots is captured
- **WHEN** a migration or config error aborts a configured deployment's boot
- **THEN** the error is reported to the configured DSN before the process exits

#### Scenario: Empty DSN is a true no-op
- **WHEN** a deployment leaves errors.dsn empty
- **THEN** no SDK initializes, no outbound request is made, and the shell carries no error-DSN meta tag

### Requirement: The milestone entity with aliases and merge
A milestone SHALL be a project-scoped entity (kind release|iteration,
status planned|open|released|archived, dates, origin
manual|ingest|tracker|api, an optional tracker binding, a computed sort
key, and a verdict) with `UNIQUE (project_id, kind, name)`. A merge SHALL
repoint assigned runs and defect stamps to the target milestone, keep the
old name resolving as an alias, and delete the source row; alias lookups
SHALL resolve in both name and RSQL contexts, and an alias that would
shadow an existing name or alias SHALL be refused in both directions.

#### Scenario: Merge keeps the old name resolving
- **WHEN** milestone "1.2.3" (typo of "1.2") is merged into "1.2"
- **THEN** its runs and defect stamps repoint to "1.2", the row "1.2.3"
  disappears, and a later ingest naming "1.2.3" resolves to "1.2" through
  the alias instead of materializing a new milestone

#### Scenario: Alias shadowing is refused
- **WHEN** an alias is added whose name equals an existing milestone name
  or an existing alias of another milestone in the project
- **THEN** the write is refused with a conflict error, never silently
  re-pointed

### Requirement: Source rules over run properties
Milestone source rules SHALL mirror the requirement_sources pattern:
global (`project_id=''`) and project planes with per-project hides, an
ordered walk, each rule naming a run property key ONLY (labels are
refused as a source), a ReDoS-bounded key pattern, and a name template
with `{g0}`/`{gN}` group expansion. The absent-rows default SHALL be one
rule: key `milestone`, whole value. Property value precedence within a
key SHALL be api > ci > executor > transform:* > file.

#### Scenario: The default rule needs no configuration
- **WHEN** a run carries property `milestone=1.2` and no source rules
  exist
- **THEN** the run derives milestone name "1.2" exactly as if the default
  rule were configured

#### Scenario: Labels cannot be a source
- **WHEN** a source rule names a label kind as its property key
- **THEN** the rule is refused at write time (labels are result-level and
  multi-valued per run)

### Requirement: Membership derivation with manual precedence
`testruns.milestone_id` + `milestone_source` SHALL be derived on every
run-property write (idempotently; late properties re-derive), with
`manual` assignments always winning over `source` derivation — ingest
never overwrites a manual assignment, and clearing a manual assignment
re-derives from the rules. A Re-derive action SHALL dry-run preview the
move counts ("N runs would move, M become unassigned") and then run a
bounded, audited job over `milestone_source='source'` rows only. Unassigned
runs SHALL be first-class: `milestone=isnull=true` in RSQL and an
"Unassigned runs" bucket on the milestones page.

#### Scenario: Manual wins, always
- **WHEN** a run is manually assigned to milestone X and a later property
  write would derive milestone Y
- **THEN** the run stays on X (0 rows updated by the guarded write) and
  the source chip reads "manual"

#### Scenario: Re-derive never touches manual rows
- **WHEN** the re-derive job runs after source rules change
- **THEN** only `milestone_source='source'` rows move, manual assignments
  are untouched, and the dry-run preview counts match the applied result

### Requirement: Auto-materialize with guard rails
An unknown name yielded by a rule SHALL materialize a milestone with
origin=ingest and status=open (no draft state). Guard rails SHALL apply:
a per-project cap (default 100) on open origin=ingest milestones — beyond
it the run stays unassigned and the ingest response carries a warning —
and the project setting `milestones.auto_create` = auto|tracker_only|off.

#### Scenario: The cardinality cap refuses loudly
- **WHEN** a pattern like `.*` on `git.branch` would create the 101st
  open ingest-origin milestone in a project
- **THEN** the run stays unassigned, no milestone is created, and the
  ingest batch response carries the cap warning

### Requirement: milestone_cases census and the frozen verdict
`milestone_cases` SHALL hold the per-milestone per-case final status
(latest finished assigned run, latest seq within the run), the known flag
aligned with the run verdict's open-defect law (an OPEN defect new|known
linked through defect_occurrences OR defect_links; the bare match-time
defect_id snapshot is NOT known; non-failing statuses are never known),
and the stamping testrun_id with NO FK (rows may outlive the run). The
milestone verdict SHALL be the ordered rule new-failed > broken > known >
unknown/not-run > passed over that census, recomputed on run finish, and
FROZEN at released: entering released/archived force-stamps once (the
release transition's own write), the fill then no-ops for frozen
milestones so runs assigned or merged after a release never make the
census disagree with the frozen verdict, and a manual unrelease
re-enables the live fill.

#### Scenario: The freeze covers the census
- **WHEN** a run is assigned to a released milestone after its verdict
  froze
- **THEN** FillMilestoneCases no-ops for that milestone and the frozen
  verdict and census stay the pair they were stamped as

#### Scenario: Known follows open defects, not the snapshot
- **WHEN** a failing result's only defect evidence is a match-time
  defect_id snapshot whose defect has since closed
- **THEN** the case stamps known=0 (resolved is not known), matching the
  run verdict's cnt_known_fails semantics

### Requirement: Defect milestone stamps
`defects.introduced_milestone_id` + `fixed_milestone_id` SHALL be stamped
at first occurrence and at the fixed transition respectively, so
"regressed in 1.4 after being fixed in 1.3" stays answerable; a merge
repoints the stamps before the source row dies.

#### Scenario: The regression question survives
- **WHEN** a defect's first occurrence lands in milestone 1.3 and it
  transitions to fixed while 1.4 is assigned
- **THEN** the defect reads introduced_in 1.3 / fixed_in 1.4

### Requirement: RSQL milestone fields
The query API SHALL accept `milestone==<name|alias>` (resolution through
aliases), `milestone.status==<status>`, `milestone=isnull=true`, and the
relative tokens `@current`/`@previous` (latest open by due_at, then
sort_key) on the testruns surface, with results and cases inheriting the
fields through the testrun join.

#### Scenario: The relative token follows the release
- **WHEN** a dashboard filter carries `milestone==@current` and a new
  open milestone with an earlier due_at appears
- **THEN** the filter resolves to that new milestone on the next read
  without editing the dashboard

### Requirement: Metric extraction from attachments
Metric attachments in the three supported carrier formats SHALL be extracted at ingest
into typed metric rows at result grain, behind a per-project toggle that is off by
default, with detection that never relies on ambiguous content sniffing.

#### Scenario: Long CSV auto-detected
- **WHEN** a test attaches a CSV whose first two header cells are exactly `metric,value`
- **THEN** each row becomes a typed metric row (number/state/categorical) with unit,
  optional t (anchored to result execution time) and allowlisted dim columns, attached
  to the producing result/case/test run

#### Scenario: Wide CSV by declared MIME marker
- **WHEN** a test attaches a CSV declared `text/csv+metrics` whose first column is `t`
  with one value column per metric
- **THEN** each column fans out to series rows for that metric; a structurally identical
  CSV without the declared marker is never extracted

#### Scenario: Viewer sees plain types
- **WHEN** an attachment declared `text/csv+metrics` is served to the embedded viewer or
  downloaded via the raw endpoint
- **THEN** the content type presented is `text/csv` (suffix dropped) and rendering is
  identical to any other CSV attachment

#### Scenario: Quarantine on unit drift
- **WHEN** a metric that has always been reported in `ms` arrives reported in `s`
- **THEN** the rows are stored but flagged (quarantine), never silently merged into the
  existing series, and the metric registry surfaces the conflict

### Requirement: Series identity with dimension model
A metric series SHALL be identified by case x metric name x identity-dims sourced from
an explicit per-project dim allowlist that defaults to empty, where each allowlisted
dimension is classed identity (partitions series) or breakdown (annotates points), and
test parameters already folded into case identity SHALL NOT be double-counted as dims.

#### Scenario: Allowlist gates test run properties
- **WHEN** test run properties include high-cardinality keys (build.order, external_ref)
  and the allowlist is empty
- **THEN** no property becomes a series dim; series stay case-grained

#### Scenario: Breakdown dims annotate, not fragment
- **WHEN** app_version is allowlisted as breakdown and a new release runs
- **THEN** the series continues with version annotating points (color-by/filter), not a
  new one-point series per release

### Requirement: Forever retention with rebuild safety
Scalar metrics and per-run series summaries (min/max/mean/p95/count) SHALL be retained
forever as a case_aggregates sibling, raw dense points SHALL prune with their attachment
blob, and the metrics table SHALL be registered in the rebuild-exclusion and
state-snapshot sets so a rebuild preserves metric history beyond attachment retention.

#### Scenario: History outlives attachments
- **WHEN** an attachment with dense points prunes at 30d and the platform is later
  rebuilt from raw + snapshot
- **THEN** every scalar and per-run summary remains queryable and the case trend is
  unchanged

### Requirement: Query API and chart preferences
The API SHALL expose a metric registry (names, types, units, quarantine flags) and
filtered series queries (time window, dims, breakdown), and each metric SHALL carry an
ECharts option JSON chart preference that is auto-proposed by value type and
user-overridable with defaults when unset, restricted to the JSON-safe subset.

#### Scenario: Default chart by type
- **WHEN** a metric of type state has no user chart preference
- **THEN** the API returns an auto-proposed timeline-lane ECharts option; a user
  override is returned once set and falls back to the default if invalid

#### Scenario: Grouping by point context
- **WHEN** a user chart preference sets query.group_by to env.serial_number (a test run
  property from environment.properties) on a numeric metric
- **THEN** the series query returns one bucket per serial via joins over the result's
  test run properties, and the rendered chart (e.g. histogram) groups per serial without
  any denormalized storage

### Requirement: Viewer integration without forking
The embedded Allure viewer SHALL remain byte-identical (golden fetch-contract guarded)
while metric attachments in the viewer surface a same-origin mini-plot iframe and an
open-series deep link via a shell augmentation script riding the existing nonce
injection, and the plot SHALL render from the metrics table so it survives attachment
pruning.

#### Scenario: Pruned attachment still plots
- **WHEN** a test run's metric attachment has been pruned by retention and its viewer is
  opened
- **THEN** the attachment shows the standard missed placeholder while the injected
  series link and iframe still render the full history from the metrics table

### Requirement: analytics_daily slice replace
`analytics_daily` SHALL aggregate project x UTC day x [optional promoted
property] x milestone_id with status/verdict counts, duration sums,
new/known fail counters and gate counters (`cnt_gate_runs` fed by a
non-empty per-run gate outcome, `cnt_gate_passed` by outcome 'passed').
milestone_id SHALL be a grouping key from day one; unassigned runs
aggregate to the '' bucket; runs without the promoted property aggregate
to the '' value bucket. Each (project, day, promoted key) slice SHALL be
replaced atomically (DELETE+INSERT in one transaction) as a pure function
of live, non-hidden testruns — re-runs never double, and promoted values
SHALL cap at 256 characters in the bucket key (Postgres btree entry
safety; longer values share a prefix bucket). The promoted-property
winner per run SHALL follow the precedence api > ci > executor >
transform:* > file with first-seen winning ties inside a tier.

#### Scenario: Unassigned runs roll into the NULL bucket
- **WHEN** a project's day contains one assigned and one unassigned run
- **THEN** the day's slice carries two milestone buckets: the milestone's
  id and the '' bucket — never a dropped run

#### Scenario: The slice is idempotent
- **WHEN** the same (project, day, key) slice rolls twice with no world
  change between
- **THEN** the second pass writes the same rows (replace, not append)

#### Scenario: The no-promoted-key day slice rolls on both dialects
- **WHEN** a project's day slice rolls with NO promoted key on SQLite and
  on Postgres
- **THEN** both dialects answer the day's buckets with identical rows (the
  '' value bucket included), and the GROUP BY names an expression, never
  a bare constant: the '' restored as a grouping term reds the Postgres
  leg alone (SQLSTATE 42601) while SQLite stays green — a constant is a
  lawful, grouping-inert term there. The Postgres leg runs on Docker in
  CI and never skips on the dialect

#### Scenario: The promoted-key slice groups by the value expression on both dialects
- **WHEN** a promoted key is set and the day slice rolls on either dialect
- **THEN** the GROUP BY names the capped value expression, and both
  dialects answer identical bucket rows for the same world; a grouping
  term that drops the expression, or a bind argument that replaces it,
  reds the leg on both

#### Scenario: The e2e job's day counts read back on Postgres
- **WHEN** the Postgres end-to-end job ingests testruns and runs the
  rollup job (the one-shot command; the hourly tick never fires inside
  the job's window)
- **THEN** the job's log carries no day-slice failure, and the counts of
  every UTC day the job's uploads touched read back equal to the
  ingested world (the '' milestone bucket, no promoted key set) — on a
  tree where the rollup fails per project the
  job still exits green with empty analytics_daily, so the read-back is
  the pin's load-bearing half

### Requirement: Late signals name their days
The incremental walks (run finishes, result writes) SHALL return the
affected (project, run-created-day) slices and the rollup SHALL recompute
them even outside the trailing window — a late batch on an 8-day-old run
re-rolls its own day. Hide/unhide/purge write no created_at anywhere and
SHALL stay the reconcile job's territory.

#### Scenario: The 8-day-old late batch
- **WHEN** results are re-uploaded into a finished run created 8 days ago
  (finished_at never moves)
- **THEN** the results walk names the run's created day and the rollup
  recomputes that day outside the trailing window

### Requirement: Watermarks only advance
Analytics watermark cursors SHALL advance only in keyset order — an
overlapping job pass and a manual CLI pass can never drag a cursor back;
equal positions are no-ops. Concurrent same-slice rollups on Postgres MAY
deadlock; the loser errors and the next idempotent pass heals.

#### Scenario: The stale writer cannot rewind
- **WHEN** an overlapping pass that walked an older chunk tries to write
  its watermark after a newer pass already advanced past it
- **THEN** the cursor keeps the newer position (the guarded upsert
  refuses the rewind)

### Requirement: Promoted-key switch re-rolls bounded history
Changing a project's promoted key SHALL kick a bounded backfill — every
day from the project's first run to today, oldest first, capped (~10
years); history past the cap waits for `job run analytics-reconcile`.

#### Scenario: The switch recomputes the new dimension
- **WHEN** the promoted key changes from '' to 'env'
- **THEN** existing day slices re-roll with the env value dimension and
  the ''-key slices are gone

### Requirement: The retention-tombstone interplay (delivered law)
Retention purges and the analytics surfaces SHALL interact one way: a
purged run's `milestone_cases` stamps are the milestone's surviving
memory — the fill never erases rows whose testrun_id sits in
`run_purge_tombstones`, only a live newer result may supersede them
through the upsert; the rollup instead reflects live truth — any named
day re-roll drops the purged run's contributions honestly (absence, not
zeros). Because the reconcile walk anchors at the earliest surviving
run's created_at, days entirely before that anchor keep their last-rolled
rows: the sealed prefix IS the post-retention history the rollup exists
to preserve. Non-tombstoned stale rows (a live run unassigned or hidden)
SHALL clear on the next fill.

#### Scenario: The purged run leaves the rollup, not the census
- **WHEN** a milestone's only run is retention-purged (tombstone + row
  delete) and the milestone re-fills and its day re-rolls
- **THEN** the case stamps survive every re-fill (the post-retention
  "what was in X" answer) while the day's slice loses the run's counts

#### Scenario: The sealed prefix keeps pre-anchor history
- **WHEN** retention has purged every run older than the earliest
  surviving run and reconcile passes
- **THEN** the older days' analytics_daily rows keep their last-rolled
  counts (the walk starts at the anchor; sealed days are memory, not
  staleness)

#### Scenario: Live evidence supersedes the memory
- **WHEN** a case with a tombstoned stamp receives a newer live result in
  an assigned run
- **THEN** the upsert replaces the stamp with the live final status

