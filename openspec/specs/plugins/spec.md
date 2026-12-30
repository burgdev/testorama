# plugins Specification

## Purpose

The plugin platform: sidecar registration and lifecycle, the capability grammar, format conversion, sandboxed JS actions, and iframe UI mounts.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `plugin-system` — 6 requirements — sidecar plugins, transforms, tokens, heartbeats
- `plugin-platform` — 6 requirements — the capability grammar, conversion, version law
- `js-actions` — 1 requirement — sandboxed JS actions on hooks
- `plugin-ui` — 1 requirement — iframe UI mounts with the postMessage bridge
## Requirements
### Requirement: Registered sidecar plugins
Plugins SHALL register via manifest and receive events as at-least-once webhooks with
retries and a dead-letter queue with redelivery.

#### Scenario: Plugin down during event
- **WHEN** a registered plugin is unreachable when an event fires
- **THEN** delivery retries with backoff and lands in the DLQ; the test run flow is unaffected

### Requirement: Sync transforms with backpressure
Transform hooks SHALL run inline under a shared per-batch budget; exceeding it moves
the batch to the async worker; fail policy is per plugin.

#### Scenario: Slow transform
- **WHEN** transforms exceed the batch budget
- **THEN** ingest returns 202 and the batch completes via the worker without data loss

### Requirement: Bounded transform dispatch (per-plugin backpressure)
Plugin transform hooks SHALL run behind per-plugin bounded queues with a global
in-flight budget: admission is bounded in time, a failed admission is dead-lettered
with per-plugin accounting, the per-plugin fail policy decides the batch's fate, and
stop drains admitted work.

#### Scenario: Slow or hung plugin never blocks ingest
- **WHEN** a plugin's transform hook is slow, hung (per-call budget exceeded), or the
  plugin is disabled mid-flight
- **THEN** every ingest batch completes within bounded time: wire calls return on their
  budgets, excess submissions drop at admission, and post-breaker batches carry a
  shorter chain (a disabled plugin exposes no hooks)

#### Scenario: Drop honors the fail policy
- **WHEN** a transform job is dead-lettered at admission (queue full, global budget
  exhausted, dispatcher stopped)
- **THEN** a fail-open plugin's batch commits flagged transform_skipped, and a
  fail-closed plugin's batch is rejected whole (nothing indexed) — per the plugin's
  declared policy

#### Scenario: Dead-letter accounting is observable
- **WHEN** jobs are waiting in a lane or dropped at admission
- **THEN** the plugin's status surfaces pending and dropped counters, and stop drains
  admitted jobs before the workers exit

#### Scenario: Dead-letter warnings carry the logger the dispatcher was given
- **WHEN** a transform job, or an event delivery (the event dispatcher rides the same
  admission rule), is dead-lettered at admission
- **THEN** the warning is written through the logger the dispatcher was given, or
  through its host's logger when none was given, never through the process default
  logger, and it names the plugin and the reason

### Requirement: Plugin registration tokens
Plugin registration SHALL bind one live token per plugin id: minted tokens carry the
plugin's scopes, only peppered digests are retained, and re-registering rotates the
token with immediate effect.

#### Scenario: Re-register rotates
- **WHEN** a plugin id that already holds a token is registered again
- **THEN** the previous token stops verifying immediately and the new token binds the
  freshly granted scopes

#### Scenario: Verification is shape-gated and pepper-bound
- **WHEN** a token with the wrong shape, an unknown/revoked/rotated-away value, or a
token minted under a different pepper is presented
- **THEN** verification fails without revealing anything about other identities

### Requirement: Periodic plugin heartbeats
The host SHALL support an opt-in periodic health.check fan-out over running plugins,
feeding the health surface and the audit trail at the probe cadence.

#### Scenario: Heartbeat feeds status and audit
- **WHEN** a heartbeat tick probes a running plugin
- **THEN** the latest health view lands on the plugin's status and one audit row is
  written per probe, at no more than the configured cadence

#### Scenario: Hung plugin fails the probe toward the breaker
- **WHEN** a probed plugin never answers its health check
- **THEN** the probe is audited as failed and its timeouts count toward the existing
circuit breaker; non-running plugins are not probed

### Requirement: Plugin core (manifest, lifecycle, version negotiation)
The host SHALL discover plugins from the configured plugin dir via validated manifests,
negotiate plugin-API versions with both sides named on refusal, and manage each plugin
as an isolated subprocess with crash-restart backoff and an auto-disable circuit
breaker. API-supplied registration directories (`Server.validatePluginDir`) SHALL
resolve symlinks on both the configured plugin root and the candidate
directory (`filepath.EvalSymlinks`), verify that the resolved directory
lies strictly beneath the resolved plugin root (`filepath.Rel` and
root-prefix check), and pass the reconstructed root-confined path to
`plugin.LoadManifest` and `plugin.ValidateRegistrationDir` so a symlink
directory inside the plugin root cannot direct manifest or entrypoint
reads outside the plugin root (`fix-codeql-first-sweep`).

#### Scenario: Incompatible version refused, both sides named
- **WHEN** a manifest's `api` range excludes the host plugin API (or the handshake
  reports a version outside it)
- **THEN** the plugin is refused without a retry loop, and the error names the plugin
  id, its declared range/version, and the host's current API version and supported
  range

#### Scenario: Crash-looping plugin auto-disabled
- **WHEN** a plugin process exits, or its hook calls time out, on 3 consecutive
  failures without 30 s of stable uptime between them
- **THEN** it is restarted with exponential backoff (250 ms doubling, cap 2 s) until the
  breaker disables it; a disabled plugin exposes no hooks and never blocks the host

#### Scenario: Plugins never see host secrets
- **WHEN** a plugin process starts
- **THEN** its environment contains only injected identity variables and explicitly
  configured non-secret literals — never the host's environment — and hook payloads
  carry no server credentials

#### Scenario: Symlinked plugin directory pointing outside plugin root is refused
- **WHEN** a plugin registration request supplies a directory path inside
  the configured plugin root that is a symlink resolving outside that root
- **THEN** `Server.validatePluginDir` refuses the request before
  `plugin.LoadManifest` or `checkEntrypoint` reads any file outside the
  root, while real subdirectories under a real or symlinked plugin root
  continue to validate and a non-existent candidate directory is refused

### Requirement: Capability grammar & registry (1c)
Every capability SHALL follow the `role:resource[.qualifier]` grammar over the single resource registry. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- Every capability is `role:resource[.qualifier]`; roles by delivery
  semantics (provider / hook / observer). Resources come from ONE
  registry (`internal/plugin/resources.go`) — the source for the
  generated docs.
- Bare 1.0.0 names alias canonical forms below plugin API 1.3.0.
- Manifest capabilities validate against the registry (strict);
  handshake capability extras are tolerated with a warning
  (wire-tolerant). Manifest scopes are registry-checked
  (resource:action grammar).
- Manifest ids (reverse-DNS) and capability grammar are separate
  namespaces; the parser never confuses them.

#### Scenario: Manifest capabilities validate against the registry
- **WHEN** a plugin manifest declares capabilities and scopes
- **THEN** capabilities validate strictly against the one registry and scopes pass the resource:action grammar, while handshake capability extras are tolerated with a warning
- **AND** bare 1.0.0 names alias canonical forms below plugin API 1.3.0

### Requirement: Format conversion (1, 2, 10, 11, 12, 13)
Format plugins SHALL convert through `format.describe`, `format.detect` and `format.convert` under per-method budgets on a host-created, host-cleaned scratch dir. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- `format.describe` (registration-time descriptors: id, name,
  priority, hints) replaces the deprecated `importFormats.list`
  (one-cycle adapter for 1.0.x plugins; removal at 1.3.0).
- `format.detect(path)` returns verdict + confidence; bounded by
  per-file read caps and a detect time budget.
- `format.convert(path, scratchDir)`: SMALL JSON summary on the wire
  (counts, warnings, sha256 checksums); native allure-results layout
  written into a host-created, host-cleaned scratch dir; the host
  ingests via the Emitter/batch pipeline.
- Per-method budgets: convert carries a large budget
  (DefaultConvertTimeout 15m); `progress` notifications reset its
  deadline; host `cancel` aborts. A slow healthy convert never trips
  the hang breaker.
- Scratch validation (adversarial): flat regular files only; symlinks,
  subdirectories, separators, oversize, count overflow, invalid
  result-JSON schema and checksum mismatches are rejected
  (plugin.format_rejected audit).
- Plugin-down: `FormatUnavailableError` ("format plugin X
  unavailable") — never generic unknown-format, never fallthrough,
  never a silent detection skip; callers surface 503.
- Detection order: core formats first; then plugins by priority (desc)
  with plugin-id tie-break; highest confidence wins across claims;
  confidence ties are ClassificationTieError.
- Plugin formats declare `formats:` in the manifest (load-time
  ids — the down-plugin discovery surface; required when the manifest
  api range includes 1.1.0).

#### Scenario: A slow healthy convert never trips the hang breaker
- **WHEN** a convert runs long but keeps emitting progress notifications
- **THEN** the deadline resets on each progress notification, host cancel aborts, and the hang breaker stays quiet
- **AND** the wire carries the small JSON summary and the host ingests the native allure-results layout through the Emitter/batch pipeline

### Requirement: Version law (5, 14)
The plugin protocol version law SHALL hold: `initialize` negotiates through `apiRange`, the wire ignores unknown fields both ways, and the manifest stays strict. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- `initialize` gains `apiRange` (host's full range); the plugin answers
  the version it WILL speak within both ranges; the host accepts and
  speaks exactly that version (1.0.0 exact-echo remains the 1.0-era
  plugin's answer).
- Wire ignores unknown fields both ways; manifest stays strict
  (KnownFields).
- Compat gate both directions: 1.0.0 plugin fixtures against the
  current host AND 1.0.0-shaped host frames against current plugins
  (Go testplugin + the non-Go Python example).

#### Scenario: Compat gate both directions
- **WHEN** the compat fixtures run: 1.0.0 plugin fixtures against the current host and 1.0.0-shaped host frames against current plugins
- **THEN** both directions pass (Go testplugin and the non-Go Python example)

### Requirement: First-party plugins (2, 3, 4)
The distribution SHALL bundle the junit and otr first-party plugins as protocol processes, and a missing required plugin SHALL fail Start loudly. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- `plugins/junit/` (migrated from internal/importfmt; same normative
  dialect mapping; deterministic uuids; suite properties →
  environment.properties) and `plugins/otr/` (both flavors, schema
  0.2.0, namespace recognition; oracle allure3 PR #1117; attachment
  confinement; cycle-safe event linking) — dist-bundled protocol
  processes; the CLI spawns them via SpawnCLIPlugins (no frozen
  converter copy).
- Required-plugin support: Options.RequiredIDs fails Start loudly for
  bundled functionality (server wiring = coordination point).

#### Scenario: Required plugin missing at start
- **WHEN** the server starts with a bundled-required plugin absent
- **THEN** Start fails loudly naming the missing plugin (Options.RequiredIDs)

### Requirement: Analytics (3, 5 — partially delivered)
An analytics plugin SHALL join the CSP policy only through ValidateAnalyticsProposal over the operator allowlist. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- `provider:analytics.collector` capability: analytics.describe /
  analytics.forwardEvent wire + host hooks (AnalyticsCollectors).
- Host owns the security surface: ValidateAnalyticsProposal enforces
  the operator allowlist over proposed CSP origins and the script tag
  origin before anything joins the policy.
- internal/plugins/analytics migration: BLOCKED on the analytics lane's
  fix round (coordination 2026-11-06).

#### Scenario: Unlisted origin never joins the policy
- **WHEN** a plugin proposes an analytics CSP origin not on the operator allowlist
- **THEN** the proposal is rejected before anything joins the policy

### Requirement: Docs (4, 6, 7)
The plugin protocol schema and reference SHALL be generated from source, with a drift test failing the lane gate on staleness. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body is a design-note list without SHALL/scenario -->

- schemas/plugin-protocol.v1.json + docs/reference/plugin-protocol.md
  GENERATED from source (ProtocolDocument → gendocs); drift test fails
  the lane gate on staleness.
- docs/how-to/write-a-plugin.md: the author guide (manifest, lifecycle,
  versioning law, Go example, NON-Go Python example proving language
  independence). zensical nav updated.

#### Scenario: Protocol docs drift
- **WHEN** the protocol source changes without regenerating schemas/plugin-protocol.v1.json and docs/reference/plugin-protocol.md
- **THEN** the drift test fails the lane gate
- **AND** docs/how-to/write-a-plugin.md carries the author guide with the Go and non-Go Python examples

### Requirement: Sandboxed JS Actions
Admin-authored JS SHALL attach to hooks with optional RSQL conditions, execute under hard
guards (timeout, size caps, no I/O), return effects, and be content-hashed into the
transform chain; every run is audited.

#### Scenario: Runaway script
- **WHEN** an action exceeds its timeout
- **THEN** the runtime interrupts it, the run is flagged, and repeated failures disable the
  action automatically

### Requirement: Iframe UI mounts
Plugins with UI capability SHALL get manifest-declared slots (test run/case/defect tab,
settings page) mounted as sandboxed iframes with a postMessage bridge providing a scoped
API client, theming tokens, and event subscription.

#### Scenario: Plugin tab
- **WHEN** a registered plugin declares a test run-tab mount
- **THEN** the tab renders its page in a sandboxed iframe and can call the scoped API

### Requirement: The async park window (transient vs deterministic)

The system SHALL park a failing result whose async primary is
transiently unavailable or has not yet produced a fact (no attach;
the suggestion tiers under the declared fallback's identity), and
SHALL attach the declared builtin fallback IMMEDIATELY for every
deterministic cause — never parking a cause that cannot heal.

#### Scenario: Transient unavailability parks and recovers

- **WHEN** a project's async primary is selected, the producer is
  down or timed out or the fact is not yet stored, and the park
  window is enabled (triage.async_park_max > 0)
- **THEN** no defect attaches at that moment, a park row records
  the (result, type, producer, cause, first-sighting time), the
  triage queue carries the shape under the fallback identity, and
  the missing-facts sweep re-drives the match when the cause
  clears — the attach lands under the async primary

#### Scenario: Deterministic causes fall back instantly

- **WHEN** the classification is kill-switch-off, breaker-disabled,
  unregistered, or gated-off (the space-move instance: the
  project's current space no longer carries the js:s.* entry)
- **THEN** the declared builtin fallback resolves immediately (the
  defect mint carries match_source='fallback'), no park row is
  written, and an unknown classification reads deterministic — an
  unclassifiable unavailability never earns a park

#### Scenario: A healthy producer's no-fact is negative, never fallback

- **WHEN** the producer is healthy and declines to claim the
  result and the retry budget is spent
- **THEN** the park resolves with the negative-fact outcome
  recorded (never retried forever, never attached under the
  fallback — the availability fallback is for unavailable
  producers, not for refusing ones)

#### Scenario: The expiry fallback and the race

- **WHEN** a park outlives async_park_max or exhausts its ≤3
  re-enqueue attempts under an availability cause
- **THEN** the sweep attaches under the declared fallback in one
  transaction whose resolved_at compare-and-set wins exactly once
  — a concurrent resolution or replayed event no-ops (one attach;
  an existing defect's match_source is never rewritten)

### Requirement: The missing-facts sweep

The consumer's sweep loop SHALL drive the park re-enqueue pass
below consumer priority: one park unit per tick, chunked and
resumable from the rows' own next_attempt_at, with the attempt
counter stored on the park row and the 24h zombie reap.

#### Scenario: The bounds hold

- **WHEN** a park ages with the cause persisting
- **THEN** re-enqueues run at Δ = max(async_park_max/4, 5min), at
  most 3 attempts, the fallback resolution lands at
  min(attempts-spent, async_park_max), and a still-unresolved row
  older than 24h force-resolves expired with a log

#### Scenario: Restart resumes

- **WHEN** the process restarts mid-sweep
- **THEN** the parks' own (resolved_at, next_attempt_at, attempts)
  state drives the next discovery scan — no cursor to lose, no
  re-ask of a negative outcome

### Requirement: The facts re-key (fp_gen + detector_id, versioned)

result_fingerprints SHALL carry detector_id and fp_gen (TEXT NOT
NULL DEFAULT '' — '' is gen-0/builtin), key rows by (result_id,
fp_type, detector_id, fp_gen) retaining old generations until the
recompute's completion marker reaps them, and probe identity
through the full key so a producer-name (slug) reuse can never
match old facts.

#### Scenario: A slug reuse never matches

- **WHEN** a new producer registers a type name whose old facts
  exist and computes the same key bytes
- **THEN** its host-side hash differs (the domain tag embeds the
  producer id and generation) and its probes carry the new
  identity — the old rows and old claims are inert

#### Scenario: The legacy backfill and the crash-resume

- **WHEN** the migration runs on either dialect
- **THEN** existing rows read ('', '') via the column defaults (no
  data rewrite), a killed mid-flight migration reapplies whole
  (SQLite's transactional DDL / Postgres's tx), and the down
  migration drops versioned rows and restores the old key on both
  dialects — migration 00051 is never edited

### Requirement: The detector breaker and the per-failure cap

The system SHALL circuit-break a failing async producer per (org,
producer) — consecutive-failure trip, open means not called and
the deterministic fallback path, auto reset after a cooldown plus
an audited manual reset — and SHALL cap stored async types per
failure beyond the builtins.

#### Scenario: The breaker trips and recovers

- **WHEN** a producer fails N consecutive batches (error, timeout,
  or a CPU-pool budget breach — the signal the JS slice wires)
- **THEN** it is not called while open, its types classify
  breaker-disabled (immediate fallback), the trip and every reset
  (auto after cooldown, manual via the audited settings row) write
  audit rows, and a success resets the streak

#### Scenario: The cap enforces on three surfaces

- **WHEN** a policy enables more async types than
  triage.detector_max_types, or a producer answers more types than
  the cap for one result
- **THEN** the policy write is the honest 400 naming the cap, and
  the store drops the per-result overflow with a rate-limited log
  (the stored count never exceeds the cap beyond the builtins)

### Requirement: Host-side key hashing (the sandbox boundary)

Producers SHALL return readable Keys (capped, valid UTF-8) and the
host SHALL compute every stored hash as
sha256(domainTag(type, detector_id, fp_gen) || Key) — gen-0
builtins byte-identical to their legacy streams — with no hash
input, domain tag, or stored identity ever crossing the seam in
either direction.

#### Scenario: The builtins stay byte-identical

- **WHEN** the frozen normalizer corpus runs before and after the
  host-hash machinery lands
- **THEN** the four windows' and the message identity's stored
  hashes are unchanged (the legacy tags ARE the gen-0 tags)

#### Scenario: The seam carries text in, Keys out, nothing back

- **WHEN** a producer's batch is built and its answer stored
- **THEN** the request carries raw text fields only (no hash
  bytes, no tags, no other results' identities), the answer is
  read as a Key and hashed host-side, and no read API, preview, or
  error hands hash inputs back across the seam

### Requirement: The JS detector registry adapter and the project-aware resolver

The system SHALL host every js:&lt;g|s|p&gt;.&lt;slug&gt; type through ONE
js-runtime adapter registered on the Detector registry (the placement
authority — IsAsyncType answers async for the whole js: family), and
SHALL resolve each name through a project-aware resolver: the result's
project maps to (org, space, project), the name's tier picks the
lookup plane, and the detectors row's id — never the adapter's — is
the detector_id threaded through the classifier's ownership arm, the
gen-aware fact read, parkResultTx's detID, StorePluginFacts'
producer column, and the breaker key (org, row id): one org's bad
detector never trips another org's circuit.

- **THE PREFIX-OWNER SLOT (the r2 fold)**: when no exact owner exists and the name starts `js:`, the family adapter answers — the four registry readers (TypeRole, DeclaredConfidence, IsSyncType, DetectorOfType) fall through to it.

#### Scenario: The family adapter answers a name with no exact owner

- **WHEN** the registry is asked for a `js:` name that no exact owner holds
- **THEN** the family adapter answers (primary role, high confidence) without a project in hand

#### Scenario: The row id is the identity everywhere

- **WHEN** a js:p.foo fact stores, a result parks waiting on js:p.foo,
  and the producer's breaker is probed
- **THEN** result_fingerprints.detector_id, result_fp_parks.detector_id
  and the breaker key all carry the detectors ROW's id (the adapter's
  registry id appears nowhere in stored rows or breaker state), and a
  second org running a same-slug detector of its own hashes, parks and
  breaks independently

#### Scenario: Resolution follows the result's chain only

- **WHEN** a policy names js:s.foo and the owning project's CURRENT
  space holds no live space-tier row for that slug, or names js:g.foo
  with no live org-tier row in the result's org
- **THEN** the name classifies unregistered (deterministic — immediate
  fallback) regardless of whether the requesting actor's org owns a
  live row — never the actor's org, never a global namespace

### Requirement: The detectors table and immutable code generations

The system SHALL store JS detectors in a table keyed
(org_id, tier, owner_id, slug) with tier ∈ {org, space, project},
org_id always the owning org, ids prefixed det_ + ULID body (display
DET-&lt;last7&gt; per the ULID display law), and SHALL keep every code
generation as an immutable row (draft → active → retired) that
survives the detector's deletion as the audit trail; deletion is soft
and a same-slug re-create mints a NEW row id so its facts can never
match the old rows' (the host-side domain tag embeds the row id).

#### Scenario: Slug reuse never matches old facts

- **WHEN** a detector row is deleted and a new row is created with the
  same (org, tier, owner, slug), and the new code computes the same
  key bytes an old-generation fact stored
- **THEN** the new row's stored hashes differ (the domain tag names the
  new row id) and its probes never read the old rows — the freed
  unique key re-registers cleanly with zero cross-generation claims

#### Scenario: Generations are immutable and audited

- **WHEN** a draft is activated and later code is replaced
- **THEN** the activated generation row is never edited (a new draft
  mints a new generation row), the trail carries who drafted,
  activated and retired what when, and the migration's down path drops
  both tables whole on each dialect

### Requirement: The JS generation tag

The system SHALL speak every JS fact under the exact composite
fp_gen string `c&lt;codeGen&gt;.e&lt;engineVer&gt;.g&lt;marker&gt;` — codeGen the
ACTIVE generation row's code hash, engineVer the vendored .wasm
checksum (an engine bump IS a deliberate regrouping), marker the
per-(project, detector) x-identity generation marker keyed by the row
id — and asyncFactGen SHALL learn codeGen from the activated
generation row (never from the draft); the seed marker SHALL be
invalidated by ACTIVATION (not only the config-hash), and each seed
chunk SHALL pin one generation for its whole run.

- **THE LEGACY NAMESPACE (the r2 fold)**: existing non-JS facts carry the plain integer marker; JS rows carry the `c<codeGen>.e<engineVer>.g<marker>` shape — distinguishable by the leading `c` + the dotted shape; the resolver treats a legacy marker as gen 0.

#### Scenario: Activation re-keys without a config change

- **WHEN** a detector's new generation is activated with zero knob
  changes (the planes hash is unchanged)
- **THEN** the seed marker reads stale (its completed-under generation
  differs from the current composite), the bounded seed job re-derives
  under the new tag, and facts from before and after the activation
  coexist as distinct identities on the same result

#### Scenario: A chunk never mixes generations

- **WHEN** a seed chunk is mid-flight when an activation lands
- **THEN** the chunk completes under the generation it pinned at its
  start and the next chunk re-pins — no chunk stores facts under two
  tags, and convergence is the marker's own staleness check

### Requirement: The consumer's project-and-generation batch split

The consumer's typed pre-pass SHALL split the JS family's execution
by (project, generation) — today one hookBatch crosses projects and
mixes orgs; each group runs as its own sandbox batch under its own breaker scope,
so one org's failing detector counts against that (org, row id)
circuit only, and a mid-batch activation never mixes generations in
one VM batch; the plugin-hook path keeps its existing batch shape.

- **THE DRAFT BREAKER KEY (the r2 fold)**: before the first activation there is no row id — the breaker key falls back to (org, `draft:<slug>`) for the preview path only (never the consumer's; the consumer only sees activated rows).

#### Scenario: One org's breach does not park another org's results

- **WHEN** a consumer batch carries failing results of two orgs, both
  with js:g primaries of their own, and org A's detector breaches its
  budget
- **THEN** org A's results fold the failure (breaker count, no facts
  from the breached run) while org B's results complete and attach —
  the breaker key carried org B's own row id

### Requirement: Detector authorship ACL

The system SHALL gate authorship on the no-standing-filter law per
tier: the org tier (js:g.) to the ORG OWNER ONLY (the org admin is
content-blind — OrgContentScopes' empty bundle and
OrgRoleBypassesStandingFilters' admin-exclusion make the intersection
of "edits the org plane's fingerprint_policy" and "bypasses standing
filters" exactly the owner), the space tier (js:s.) to a space admin
who bypasses standing filters on EVERY member project (an explicit
per-project grant carrying a standing filter narrows a space admin —
the check fails closed), the project tier (js:p.) to the project
maintainer/admin — never the developer/triage role; the check runs at
AUTHORING time and is RE-CHECKED at ACTIVATION (memberships, space
composition and grants may have drifted since the draft), and the
activation records the re-check.

#### Scenario: The filtered author gets a blind 403

- **WHEN** a standing-filtered developer, a space admin filtered on a
  member project, or an org admin (content-blind) attempts any
  authoring action on any tier
- **THEN** the answer is 403 naming WHO was refused and the TIER's
  requirement — the body reveals nothing about whether the slug or
  row exists, and the same 403 answers for a nonexistent slug

#### Scenario: Stale authorship fails at activation

- **WHEN** a space-tier draft's authoring check passed, then the space
  gains a member project the author cannot read unfiltered, and the
  draft is activated
- **THEN** the activation re-check fails with the same 403 shape, the
  draft stays a draft, and the refusal is audited

### Requirement: The policy-save resolution hook and the tier grammar

The fingerprint-policy save path SHALL gain a save-time hook mounted
in the server's settings handlers (the KV planes validate SHAPE only
— the packages cannot see the registry) that resolves every js:*
entry of primary/suggest/enabled against the detectors table in the
SAVING plane's org — the resolution runs against the table whether or
not the kill switch is on (a switched-off runtime's saved policy
still validates) — rejecting with the honest 400 when the saving org
owns no live row for the name at that tier; and the tier grammar
SHALL hold: the instance and boot planes reject js:* outright, the
org plane may list js:g.* only, the space plane js:g.* and js:s.*,
the project plane js:g.*, js:s.* and its own js:p.* — a tier's names
are listable only at-or-inside the tier's owner plane.

#### Scenario: The cross-org 400 at save time

- **WHEN** org B's project plane saves an enabled[] naming js:g.foo
  that only org A's row owns
- **THEN** the save answers 400 naming the unresolved entry, nothing
  executes, and the same save under the kill switch off still answers
  400 the same way (resolution is table-based, not runtime-based)

#### Scenario: The plane grammar enforces

- **WHEN** the instance or boot plane saves a policy naming any js:*
  entry, or the org plane names js:p.*, or a project plane names
  another project's js:p.*
- **THEN** each save is the honest 400 naming the plane's allowed
  tier vocabulary — tenant-authored executable content is never
  nameable on the operator planes

### Requirement: The JS runtime kill switch

The system SHALL gate the runtime on ONE operator boot key,
triage.js_detectors, a *bool (nil = unset = the shipped default OFF;
explicit true/false the pointer pattern's three-state read), wired at
the server's service construction; OFF means the engine NEVER
instantiates (no wasm compile), authoring's create/draft/preview/
activate answer 409 with the reason while reads and listings stay
200, and a METADATA-ONLY adapter owns the js: family in the registry
so js:* entries with live rows classify kill_switch_off — the dead
cause made assertable, distinct from unregistered (the audit story
differs: an operator flipped a switch vs the slug never existed);
the adapter registers no Detect path and touches no engine.

- **THE ARM ASKS THE RESOLVER (the r2 fold)**: the kill-switch arm checks a live row (a table read — works with the switch off): live row → kill_switch_off; no row → falls through to unregistered.

#### Scenario: Switch off with no live row

- **WHEN** the runtime is off and the js: name has no live detectors row
- **THEN** the classifier answers unregistered (not kill_switch_off) — distinct audit stories

#### Scenario: Off is honest about the cause

- **WHEN** the switch is off, a live js:g.foo row exists, and a
  project with js:g.foo enabled ingests failures
- **THEN** the classification is kill_switch_off (deterministic —
  immediate fallback, match_source='fallback'), the park path never
  runs, and the audit/cause distinguishes it from a never-registered
  slug's unregistered

#### Scenario: Authoring answers 409, reading answers 200

- **WHEN** the switch is off and create/draft/preview/activate are
  called, then the detector list and a detector's reads are called
- **THEN** the four writes answer 409 carrying the switch's name and
  the off state, and the reads answer 200 — a switched-off deployment
  stays inspectable

### Requirement: The stub-WASI surface and the vendored engine

The stub-WASI host module SHALL stub the vendored QuickJS-wasm
module's EXACT import section and nothing more — clock_time_get a
constant, random_get a fixed seed, fd_write discarded, and the
runtime's own needs (proc_exit, args_*, environ_*, fd_close,
fd_seek, fd_fdstat_get, fd_prestat_get, and the named interrupt
import env.should_interrupt) — with every import outside the shipped
set stubbed EBADF/ENOSYS and proc_exit treated as a trap (the script
died, not returned); an import-section PARSE TEST SHALL pin the
vendored module's imports as a subset of the allowlist with ZERO
path_*, sock_* or poll_oneoff imports, and the vendored .wasm SHALL
carry a pinned checksum plus a reproducible build recipe (exact
QuickJS-ng revision — the regex engine calls the interrupt check,
so quickjs-ng ≥ 2024 — flags, toolchain) whose rebuild missing the
checksum fails the vendor step.

#### Scenario: The parse test catches a drifted build

- **WHEN** the vendored .wasm is rebuilt and its import section grew
  (a new path_* or sock_* import, or any import outside the
  allowlist)
- **THEN** the parse test fails naming the unexpected import, the
  checksum pin fails the vendor step, and the engine never boots
  against an unstubbed surface

#### Scenario: The constants hold

- **WHEN** a script reads the clock or draws randomness through WASI
- **THEN** it receives the constant clock and the fixed-seed bytes —
  the WASI layer's determinism stands even where the JS layer's
  throws are bypassed (defence in depth)

### Requirement: The interrupt, the CPU pool, and the per-result budget

The runtime SHALL interrupt scripts through the named host import
env.should_interrupt (listed explicitly in the allowlist): QuickJS's
interpreter and regex engine call it between operations, and the host
answers interrupt when the per-result deterministic op-count budget
or the CPU-pool slot's wall deadline is spent; module instances are
created per result (WithCloseOnContextDone closes the in-flight
instance on context cancel) so ONE slow result's breach fails THAT
result — the batch continues with the next result, the breach folds
as the batch's ErrDetectorBudget outcome (the breaker counts, no
facts store from the breached result), and 499 healthy results never
park as timeout; the CPU pool SHALL have a bounded worker count
(triage.detector_cpu_slots, default min(4, GOMAXPROCS)), a queue
priority (consumer batches above the seed job above previews), and a
preview rate limit (one concurrent preview per org) whose overflow is
the 429 with the error code detector_preview_rate_limited and
Retry-After.

#### Scenario: One slow result does not sink the batch

- **WHEN** a 500-result batch contains one script that spins forever
- **THEN** the op-count budget interrupts exactly that result (its
  answer is nothing, its failure counts once toward the breaker), the
  other 499 results complete and store facts, and the batch outcome
  folds the breach — never a batch-wide timeout classification for
  the healthy majority

#### Scenario: The preview queue yields to production

- **WHEN** consumer batches are draining and a preview is requested
- **THEN** the preview waits behind the consumer work (bounded pool),
  a second concurrent preview for the same org answers 429 with
  detector_preview_rate_limited and Retry-After, and the pool's slot
  measurement starts the 250ms budget only when the slot is entered
  (queue wait never counts against a script)

### Requirement: The memory and stack ceilings

The engine SHALL pin the named ceilings: wazero
WithMemoryLimitPages(1024) — the 64MB hard ceiling — with QuickJS's
JS_SetMemoryLimit set WELL BELOW it (48MB), leaving headroom for the
module's static data, WASM stack and linear-memory slack so QuickJS
throws its catchable OOM BEFORE memory.grow fails at the wasm
boundary; the build recipe pins -z stack-size (1MB) and
JS_SetMaxStackSize sits below it (768KB) so the QuickJS check fires
first — no silent linear-memory corruption from a blown native stack;
the wazero config names the compiler mode on amd64/arm64 with the
interpreter mode the fallback elsewhere.

#### Scenario: The OOM is a JS exception, not a wasm fault

- **WHEN** a script allocates until the ceiling answers
- **THEN** QuickJS raises its out-of-memory error inside the sandbox
  (the result contributes no facts, the failure counts like any
  breach) — the wazero ceiling is never the first refusal the script
  sees, and the stack ceilings' ordering holds in the vendor checks

### Requirement: The spike gate

The JS runtime SHALL be gated by a measured spike BEFORE any engine
dependency enters go.mod: a reference detector script (the purity
API's realistic middle — parse, normalize, group-shape keying) run
over a named synthetic corpus (the generator corpus derived from the
frozen normalizer fixtures' shapes, 50k failures) measuring
results/s/core, p99 per 500-result batch, the fresh-context cost per
result, and the parse-vs-bytecode-vs-frozen-globalThis comparison
THAT SETTLES the purity choice; the numbers decide — the MASTER
decides on the numbers when the floor holds (p99 ≤ 250ms per
500-batch and the provisional throughput floor 200 results/s/core),
the OWNER decides only when the floor is missed (accept lower, ship
the goja re-exec'd-child fallback under rlimits with regexp2
MatchTimeout, or defer); the spike's harness lives on as a `just
bench` target, and wazero (and goja + regexp2 on the fallback path)
stay OUT of go.mod until the decision — the binary-size delta
reported with the numbers (the sandbox-worker subcommand slot in
testorama-srv's main switch reserved for the fallback's re-exec'd
child only).

#### Scenario: The floor holds

- **WHEN** the spike reports wazero meeting p99 and the throughput
  floor on the corpus
- **THEN** the master records the decision with the numbers table,
  wazero enters go.mod at the pinned version, and the goja fallback
  path is not built (the slot stays reserved, documented)

#### Scenario: The floor is missed

- **WHEN** the spike reports wazero below the floor on either axis
- **THEN** the numbers go to the owner with the fallback's own
  measured numbers and the binary-size delta — nothing is merged
  until the owner's call, and no engine dependency sits in go.mod
  meanwhile

### Requirement: Two-layer determinism and the pure per-result API

Determinism SHALL be enforced at BOTH layers with an oracle each: the
JS layer THROWS on Date, Math.random, performance, Intl, WeakRef and
error-stack capture (the vendored build and the purity shim replace
or refuse them), and the WASI layer returns constants (the stub
clock, the fixed-seed random) as defence in depth — a bypass of one
layer still meets the other; the host loops key(result) per result
(the batch array is never shown to user code, a fresh context per
result or the frozen globalThis per the spike's settled choice), one
detector declares exactly ONE type (slugs cannot contain dots — the
vocabulary law), one type stores at most one fact per result per
generation, and every answer walks ValidProducerKey → HostHashKey
(readable Keys in, host-side hashes stored — the sandbox never sees
a hash input).

#### Scenario: Each layer's oracle stands alone

- **WHEN** a script reaches for Date.now() or Math.random through JS,
  and another script reads the clock or draws bytes through WASI
- **THEN** the first throws the determinism error (its preview
  rejects), the second receives the constants (its second pass
  matches), and neither layer's test depends on the other's presence

#### Scenario: The shuffled preview rejects batch-position leaks

- **WHEN** a preview's first pass runs ordered and its second pass
  runs SHUFFLED and re-chunked over the same failures
- **THEN** any difference in the two passes' keys is reported as the
  mismatch it is (the script never activates), and a pure script's
  two passes agree byte-for-byte

### Requirement: The detector HTTP contracts, preview, and activation

The API SHALL expose the authoring lifecycle — create/meta, draft,
preview, activate, plus CRUD reads/listings scoped to what the caller
could author — with the preview bounded to the last N=200 failing
results the author can read, answering merge/split counts, sample
groups of both passes, and the shuffled-second-pass mismatch report;
a rate-limited preview answers 429 detector_preview_rate_limited;
every route enters the OpenAPI table (the drift and golden tests
extend), the MCP surface is RULED OUT for this slice (authoring
executable content stays on the human-in-the-loop GUI/HTTP lanes —
the agent-credential lane may gain read-only listing with the plugin
protocol's MCP exposure, recorded as the ruling's reason), and
ACTIVATION notifies the org's admins (the recompute precedent): the
audited activation emits a subscribable detector.generation.activated
event whose default audience is the org's admins, carrying the
detector, tier and generation.

#### Scenario: The preview answers the author's question

- **WHEN** an eligible author previews a draft
- **THEN** the answer carries the N it ran over, the merge/split
  counts against the current active generations, sample groups, and
  the second-pass mismatch verdict — and a rate-limited call answers
  429 with the code and Retry-After

#### Scenario: Activation is audited and announced

- **WHEN** a generation activates after the ACL re-check passes
- **THEN** the audit row and the org-admin notification both land
  (the event names the detector, tier and generation), and the seed
  obligation the activation creates is visible to the admins it
  notifies

### Requirement: The authoring GUI

The web UI SHALL ship the owner's literal ask in this slice — "add
algorithm just with … js directly in the gui" — as a detector
authoring surface: the tier-scoped list, the meta form (name,
description, the config JSON Schema edited as stored text), the code
editor rendering stored code as UNTRUSTED TEXT (CodeMirror 6 — CSP
rules out Monaco; the CSP unchanged; the code is never evaluated in
the browser), the preview diff view (counts, samples, the mismatch
report) and the activate flow with the staleness re-check surfaced;
the surface follows the testorama-design process (tokens and product
truth from DESIGN.md/PRODUCT.md, the ui/ primitives and laws, the
designSystemLaw ratchet lists stay empty, purposeful motion with
reduced-motion respected), every id shown reads DET-&lt;last7&gt; with
the full id in the title, and the change carries the opus UI review
plus screenshot-verified evidence per the pipeline law.

#### Scenario: Code renders as text, never as script

- **WHEN** the editor displays a stored draft
- **THEN** the code renders through CodeMirror as untrusted text
  (no eval, no script injection path, the CSP header unchanged), and
  the save path round-trips the bytes the server stored

#### Scenario: The tier's author sees the tier's detectors

- **WHEN** an org owner, an eligible space admin and a project
  maintainer each open the authoring surface
- **THEN** each sees exactly the tiers they may author (listings
  scoped like the API's), the 403 shapes surface as the design-law
  error states, and the visual verification evidence (screenshots
  against the tokens) accompanies the change

### Requirement: The detector provider capability and manifest declaration

The system SHALL define the capability `provider:triage.detector` (plugin API 1.2.0, a new `triage` resource in the registry) gating the wire methods `detector.describe` and `detector.detect`, and SHALL require a manifest declaring it to list its detectors under `detectors:` as `{id, types}` entries whose `types` are `{name, role}` objects (the name `plugin:<slug>` shaped, the role `primary` or `suggest`), so type ownership and role are known at load time before any process speaks.

#### Scenario: A manifest declares a detector

- **WHEN** a manifest declares `provider:triage.detector` with `detectors: [{id: failing-file, types: [{name: plugin:failing-file, role: primary}]}]` and an api range including 1.2.0
- **THEN** the manifest loads, the capability appears in the generated protocol reference, and the type `plugin:failing-file` is owned by this plugin even while its process is down

#### Scenario: A declared type is owned and has a role before it is described

- **WHEN** a plugin declares `plugin:failing-file` with role `primary` and its process has not yet answered `detector.describe`
- **THEN** the type is owned, its role is `primary`, and its confidence is unknown and treated as `medium` until a describe answers

#### Scenario: The declaration is required with the capability

- **WHEN** a manifest declares the capability but no `detectors:` entry
- **THEN** the load refuses with an error naming the missing key

#### Scenario: An existing plugin keeps loading

- **WHEN** a plugin whose api range is `>=1.0.0 <2.0.0` and which declares no detector capability loads on the 1.2.0 host
- **THEN** it loads exactly as before

### Requirement: The describe contract is validated against the manifest

The system SHALL call `detector.describe` once per process spawn and SHALL refuse any result whose detector ids or type names differ from the manifest's declaration, whose `needs` leave the vocabulary `status | message | trace | stable_key`, whose role is not `primary` or `suggest` or differs from the manifest's role for that type, whose confidence is not `high` or `medium`, whose generation is empty or not `[A-Za-z0-9._-]{1,32}`, whose `name` exceeds 80 bytes, whose `description` or `warning` exceeds 400 bytes, whose `name`, `description` or `warning` holds a control or bidirectional override character, whose `configSchema` does not compile or exceeds 16 KiB, or that carries a `refines` edge.

#### Scenario: A described type outside the manifest

- **WHEN** a plugin describes `plugin:other` while its manifest declares only `plugin:failing-file`
- **THEN** registration fails with a protocol error, the plugin is not served for detection, an audit row is written, and its declared types read unavailable

#### Scenario: A type owned by another plugin

- **WHEN** two loaded plugins both declare `plugin:dup`
- **THEN** among the loaded manifests the plugin whose id sorts first owns it, the other reads `conflict`, and a reload never flips the owner

#### Scenario: The owner is removed

- **WHEN** the owning plugin's manifest leaves the plugin directory and the host reloads, with no settings edit
- **THEN** the sort is recomputed over the remaining manifests, the former loser owns the type, an audit row `detector.plugin.owner_changed` is written, and facts stored under the removed owner's producer id never match under the new owner's

#### Scenario: Describe text is bounded and clean

- **WHEN** a describe result carries a 500-byte `description`, or a `name` containing a newline or a right-to-left override character
- **THEN** registration refuses with a protocol error naming the field

#### Scenario: A plugin cannot claim a refinement edge

- **WHEN** a describe result carries `refines: ["top"]` on a type
- **THEN** registration refuses with a protocol error naming the field

### Requirement: A plugin detector's config is stored under a derived key and validated against its schema

The system SHALL store a plugin detector's config in the policy's `detectors{}` map under the derived key `p-` followed by the first 16 lowercase hex characters of the SHA-256 of `<pluginId>/<detectorId>` (a key inside the existing `[a-z0-9-]` grammar, so no migration and no edit to the grammar check), SHALL resolve the key back to its detector through the current describe snapshot, SHALL validate a saved value against the detector's described `configSchema` when one is known, SHALL validate a stored value against that schema at grouping time when a schema becomes known only later, refusing the group unsent rather than running the detector on its defaults, and SHALL keep a key whose plugin is gone as an inert, grammar-valid entry.

#### Scenario: Two plugins with the same detector id

- **WHEN** plugins `acme.one` and `acme.two` each describe a detector `failing-file` and a project configures both
- **THEN** the two configs are stored under two different derived keys and neither overwrites the other

#### Scenario: An invalid config is refused at save

- **WHEN** a policy saves a config that violates the detector's described `configSchema`
- **THEN** the save is refused with a 400 naming the violation

#### Scenario: A stored config that fails a later describe

- **WHEN** a stored config was saved while the detector described no schema, and a later describe arrives with a schema the value fails
- **THEN** the group is refused unsent, its `(org, producer)` record reads `error` with detail `config-invalid`, no breaker counts, nothing reaches the plugin, and no read-time step drops the value silently

#### Scenario: A removed plugin's key is inert

- **WHEN** a stored policy holds a derived key whose plugin is no longer loaded
- **THEN** the policy still validates and saves, and the value is never sent to any process

### Requirement: A described config schema resolves no external reference

The system SHALL compile a described `configSchema` hermetically: a `$ref` naming a file or a URL, or a remote `$schema`, SHALL be refused with the describe rejected (the plugin follows the restarting-then-disabled arc), and the host SHALL read no file and make no request on a plugin's behalf; a reference inside the schema SHALL resolve; the schema text SHALL be bounded before it is parsed.

#### Scenario: A schema references a local file

- **WHEN** a described `configSchema` carries `$ref: file:///etc/hostname`
- **THEN** the describe is refused, the audit row names the external reference without any character of the file, and the file is not read

#### Scenario: A schema references a URL

- **WHEN** a described `configSchema` carries a `$ref` to an `http:` or `https:` URL, or a remote `$schema`
- **THEN** the describe is refused and no request is made

#### Scenario: A schema references itself

- **WHEN** a described `configSchema` uses internal `#/` references only, one of them recursive
- **THEN** it compiles within the handshake's timeout

### Requirement: A described config schema is bounded in expansion

The system SHALL refuse, at registration and with the plugin following the restarting-then-disabled arc, a described `configSchema` whose memoized expansion over its subschema and reference graph exceeds 10,000 nodes, counting a reference cycle once; a schema within the bound SHALL compile and validate in time bounded by that expansion. A `$dynamicRef` or `$recursiveRef` keyword SHALL be refused outright: the validator resolves it at validation time, out of the expansion model's reach, and a config schema has no use for dynamic recursion.

#### Scenario: A reference-doubling chain

- **WHEN** a described `configSchema` is a 20-level chain where each level is `allOf` of two references to the next
- **THEN** the describe is refused with the expansion named, and no config is ever validated against it

#### Scenario: A dynamic reference chain

- **WHEN** a described `configSchema` builds its doubling through `$dynamicRef` and `$dynamicAnchor`, so that every static reference lands on a cheap local anchor while the dynamic one lands on the next level
- **THEN** the describe is refused with the keyword named, whatever its computed expansion

#### Scenario: A recursive reference within the bound

- **WHEN** a described `configSchema` uses a recursive internal reference within the bound
- **THEN** it compiles, because the cycle is counted once

### Requirement: The detect wire carries Keys and raw text only

The system SHALL send `detector.detect` requests containing only the fields named in the detector's `needs`, each request identified by a batch-local index `i`, with `message` and `trace` truncated to 16 KiB and `stableKey` to 512 B on a rune boundary, at most 500 requests and 8 MiB per call, and SHALL accept answers whose facts are readable Keys, lawful under the ONE Key law the JS lane also uses (`ValidProducerKey`: non-empty, at most 512 bytes, valid UTF-8), that the host alone hashes under the producer-namespaced domain tag. No result id, project id, org id, case id, defect id, stored hash or domain tag SHALL cross the wire in either direction.

#### Scenario: The request holds no identity

- **WHEN** the host sends a detect call for a group of results
- **THEN** the request JSON contains the detector id, the generation, the config and per-request `i` plus only the declared needs, and contains no result, project, org or case identifier and no hash

#### Scenario: The host hashes

- **WHEN** a plugin answers the Key `failed\nshop.spec.ts\n` for type `plugin:failing-file`
- **THEN** the stored fact is the host's `HostHashKey(type, <pluginId>/<detectorId>, fp_gen, key)` and the plugin never learns the hash

#### Scenario: A decline is not garbage

- **WHEN** a healthy plugin answers `results: []` for a non-empty batch
- **THEN** the batch is `ok`, no facts store, and the park records the negative-fact outcome

### Requirement: One metadata adapter owns the plugin family on the registry

The system SHALL register ONE metadata adapter owning the `plugin:` type-name family on the Detector registry through the prefix-owner slot, answering role, confidence and async placement for each type in the plugin host's current describe snapshot and answering no owner for a name no loaded plugin holds, and SHALL swap the snapshot atomically on every plugin host load, reload, enable and disable without registering or unregistering individual types.

#### Scenario: Placement is the registry's

- **WHEN** the engine asks the registry whether `plugin:failing-file` is sync
- **THEN** the answer is async regardless of the name's prefix, and the type never computes inside the ingest transaction

#### Scenario: A removed type reads unregistered

- **WHEN** a plugin upgrade stops describing a type that a stored policy still enables
- **THEN** the policy still validates and the type classifies `unregistered`, so the declared builtin fallback attaches immediately

### Requirement: The production seam is wired

The system SHALL call `AttachFingerprintHooks` from the server at every plugin host load and reload with one hook per detector of every plugin that declares detectors, whatever the plugin's state, so a type of a plugin that is down or starting is owned and never reads `unregistered`, SHALL unwire the hooks when a reload turns plugins off or a rebuild fails, SHALL make an attach replace only the plugin-hook entries and keep every other producer's outcome (the JS rows' and the unchanged plugin hooks'), SHALL read each hook's liveness from the plugin state on every call rather than caching it at attach, SHALL reset a plugin's per-org triage records when an operator enables it through an explicit call, and SHALL NOT reset them when the plugin crashes and respawns on its own.

#### Scenario: A plugin type matches in production wiring

- **WHEN** a project enables `plugin:failing-file` as its primary and the plugin is running
- **THEN** the consumer's typed pre-pass calls the plugin, stores its facts under the host's hash, and the attach uses them with no test-only attach call

#### Scenario: A down plugin's type is owned

- **WHEN** a project's primary is `plugin:failing-file` and the plugin's process is down or still starting
- **THEN** the type classifies as an unavailable owned type (transient park), never `unregistered`

#### Scenario: An operator's re-arm starts the plugin's records clean

- **WHEN** an operator disables a plugin whose per-org record holds failures and enables it again
- **THEN** the plugin's per-org records are reset before its next call, and its next failure classifies from the plugin's live state

#### Scenario: A crash respawn keeps the per-org count

- **WHEN** a plugin crashes on a call and respawns on its own
- **THEN** every org's consecutive-failure count for it is kept, so an org whose content crashes it three times opens its own breaker before the host's breaker disables it for every tenant

#### Scenario: A reload does not erase another producer's health

- **WHEN** a JS detector row has recorded a failing outcome and a plugin host reload re-attaches the hooks
- **THEN** the JS row's recorded outcome is unchanged

#### Scenario: Disable and enable are seen

- **WHEN** an operator disables a plugin through the admin API and later re-enables it
- **THEN** the next consumer batch skips it while disabled and calls it again once running

### Requirement: Detect calls are grouped per org and minimized

The system SHALL group detect requests by `(org, detector, generation, canonical config hash)`, SHALL include a result only when its project's effective policy names a type that detector owns, SHALL never place results of two orgs in one call, SHALL use the same group call for the seed job (a seed chunk reaches only the detector that owns the seeded type, never every attached plugin; a chunk that finds the plugin's in-flight lock held SHALL defer through a sentinel that stops the pass without writing the completion marker, records no outcome and is not logged as a failure), and SHALL key the triage breaker and the health record per `(org, <pluginId>/<detectorId>)`, one producer id across the owner map, health, breaker and `detector_id`. The bound covers the detect wire only: a plugin's own `torp_` token scopes are operator-granted and separate.

#### Scenario: Org B's plugin never sees org A's failures

- **WHEN** org A enables no plugin type and org B enables `plugin:failing-file`, and both orgs ingest failures in one consumer batch
- **THEN** the plugin receives only org B's failures, in calls that contain no org A result

#### Scenario: Two projects of one org share a call

- **WHEN** two projects of one org enable the same type with the same resolved config
- **THEN** their results ride one call, and a different resolved config splits them into two calls

#### Scenario: The seed job reaches only the owning detector

- **WHEN** a project newly enables `plugin:failing-file` and the seed job derives its window while another plugin `acme.other` is attached and running
- **THEN** only `failing-file`'s detector receives that project's failures, and `acme.other` receives none

#### Scenario: A deferred seed chunk leaves the marker absent

- **WHEN** a seed pass stores chunk 1, then chunk 2 finds the consumer holding the plugin's in-flight lock
- **THEN** the pass stops without writing the completion marker, no outcome is recorded and no failure is logged, and the next tick completes the unit

#### Scenario: One org's failing group does not trip another's circuit or health

- **WHEN** the plugin fails every batch for org A's group and answers org B's group
- **THEN** org A's circuit opens and org B's stays closed, and org B's results classify under org B's own health record, not org A's

#### Scenario: The host breaker is instance-wide

- **WHEN** org A's content makes a plugin hang three consecutive calls
- **THEN** the plugin host disables the plugin for every org, because the host breaker is instance-wide, and every org's types classify `plugin_disabled`

#### Scenario: An operator disables a plugin with calls in flight

- **WHEN** an operator disables a plugin while a batch for one org is written to it and further results arrive
- **THEN** no call of that org counts toward any breaker, no result reads `error`, the abandoned results park transiently, and they are re-asked after the plugin's next successful spawn

### Requirement: Detect calls are concurrent across plugins and serial within one

The system SHALL run the detect calls of different plugins concurrently with a bounded worker set, SHALL allow at most one detect call in flight per plugin, SHALL hold that one-in-flight lock per plugin process at the bridge so the consumer and the seed job share it, SHALL skip the remaining groups of a plugin whose prior call is unanswered or whose batch budget is spent WITHOUT recording any outcome and without touching any breaker (their results park transient, the host breaker counts only the one real hang), SHALL rotate the group start order across batches so the same orgs are not starved, and SHALL cap a plugin's wall time per consumer batch at three call budgets, the determinism probe's call included.

#### Scenario: A hung plugin beside a healthy one

- **WHEN** plugin A never answers and plugin B answers normally for the same consumer batch
- **THEN** plugin B's facts store within B's own call time, the batch takes no longer than A's call budget plus B's time in parallel, and the builtin typed-facts heal is not delayed

#### Scenario: No pile-up on a slow plugin

- **WHEN** a plugin's first call is abandoned at its deadline and two more groups wait for it
- **THEN** the two groups are skipped without being sent, record no outcome, leave their orgs' breakers closed, and the plugin host's hang streak rises by one

#### Scenario: Healthy orgs are not starved or tripped by the cap

- **WHEN** ten orgs each have a group taking 2 s against a 15 s per-plugin cap over several batches
- **THEN** the orgs beyond the cap are skipped with no outcome and no breaker count, the next batch starts where the last stopped, and every org is served within a few batches with every breaker closed

### Requirement: A hung plugin is bounded and its late answer discarded

The system SHALL bound `detector.detect` by the plugin call budget (default 5 s), SHALL NOT extend that deadline on `progress` notifications, SHALL discard any answer arriving after the deadline without storing facts, and SHALL record the outcome `timeout` against the triage breaker and the host's hang streak.

#### Scenario: Progress spam does not keep a call alive

- **WHEN** a plugin sends `progress` notifications every 100 ms during a detect call and never answers
- **THEN** the call times out at the budget

#### Scenario: A late answer is never stored

- **WHEN** a plugin answers a detect call one second after its deadline
- **THEN** no fact from that answer is stored, and the next call to the plugin proceeds normally

#### Scenario: Repeated hangs disable the plugin deterministically

- **WHEN** a plugin hangs on three consecutive calls
- **THEN** the host breaker disables and kills it for every org, its types classify `plugin_disabled`, and the declared builtin fallback attaches immediately instead of a park hour

### Requirement: A nondeterministic plugin is rejected by the determinism probe

The system SHALL, once per `(org, detector)` on the first batch after each process spawn and on every 16th batch after, re-send a sample of at most 8 requests, shuffled and re-indexed, as a second call and SHALL reject the probed group's calls as outcome `error` with detail `nondeterministic`, storing no facts for that group and counting against the breaker, if any request's keys differ between the two calls. The probe SHALL count toward the one-in-flight rule and the three-budget cap, and a probe that times out SHALL record `timeout` and count as a host hang.

#### Scenario: Same input, different Key

- **WHEN** a plugin answers a counter-suffixed Key for the same request on the two calls
- **THEN** the batch is rejected, no facts store, and the breaker counts one failure

#### Scenario: A probe that hangs is a real hang

- **WHEN** the probe call times out
- **THEN** the outcome `timeout` is recorded against that org's breaker, the host's hang streak counts it, and the probed group stores nothing

#### Scenario: A deterministic plugin pays one small call

- **WHEN** a deterministic plugin serves sixteen batches
- **THEN** the probe ran on the first and the sixteenth batch only, and no batch was rejected

### Requirement: A flapping plugin never causes park thrash or an early fallback attach

The system SHALL treat a plugin that crashes or alternates between answering and failing as a transient producer-down cause bounded by the park window, the three-attempt sweep and the 24 h reap, SHALL attach nothing under the declared fallback inside `triage.async_park_max` for a transient cause, and SHALL rely on the supervisor's backoff so no restart storm occurs.

#### Scenario: Crash loop

- **WHEN** a plugin exits mid-detect on every call
- **THEN** the supervisor's backoff and three-streak breaker apply, each batch records `error`, parked results are re-driven at most three times, and no defect attaches under the fallback during the park window

#### Scenario: Recovery re-drives the park

- **WHEN** a plugin that failed three batches answers the fourth
- **THEN** the parked results attach under the plugin's type on the next sweep

### Requirement: Garbage answers are classified, not trusted

The system SHALL reject a whole detect batch (outcome `error`, nothing stored) for STRUCTURAL garbage (a result of the wrong shape, an `i` out of range, negative, duplicate or non-integer, an echoed generation that differs, or a response over 4 MiB), SHALL drop only the offending fact for CONTENT garbage (a key that fails the Key law (empty, over 512 B or invalid UTF-8, judged on the raw bytes before decoding); a type that is unknown, not owned by this plugin, a builtin or a `js:` name; a type not enabled for the group), SHALL drop a result carrying more than 4 facts or one type twice, and SHALL record `error` when at least one fact was answered and none was valid.

#### Scenario: Wrong shape

- **WHEN** a plugin answers `{"results": "none"}`
- **THEN** the batch is rejected with a protocol error and no fact stores

#### Scenario: A plugin cannot write another producer's identity

- **WHEN** plugin A answers a fact of type `plugin:owned-by-b` and a fact of builtin type `top`
- **THEN** both facts are dropped and A's valid facts for its own types store

#### Scenario: An over-long key

- **WHEN** a plugin answers a 600-byte Key for one result and valid Keys for the rest
- **THEN** only that fact is dropped

#### Scenario: Invalid UTF-8 in a key is caught before decoding

- **WHEN** a plugin answers a key whose raw bytes are not valid UTF-8
- **THEN** only that fact is dropped, and a key containing a NUL is accepted and hashed like any other valid text

#### Scenario: A log notification flood

- **WHEN** a plugin sends thousands of `log` notifications per second during a detect call
- **THEN** the host rate-limits that plugin's log lines, counts the drops, and the call's deadline, answer and the host's memory are unaffected

#### Scenario: A non-JSON line

- **WHEN** a plugin writes a non-JSON line to stdout during a call
- **THEN** the host kills the process and the call fails, as for every capability

#### Scenario: Every fact invalid

- **WHEN** a plugin answers only invalid facts for a batch
- **THEN** the outcome is `error`, not a decline

### Requirement: A disabled plugin's types resolve the fallback immediately

The system SHALL classify a selection whose owning plugin is in state `disabled` (an operator disable, `enabled: false` in `plugins.yaml`, or an opened host breaker) as the deterministic cause `plugin_disabled`, attaching the declared builtin fallback immediately with `match_source = 'fallback'`, SHALL keep `loaded`, `starting`, `restarting`, `stopped` and a running plugin without a valid describe as the transient `producer_down`, SHALL order the classifier arms registry, `plugin_disabled`, transient `producer_down`, breaker, health, `no_fact_yet`, and SHALL add NO boot key: the plugin host is the operator's switch.

#### Scenario: Operator disables a plugin

- **WHEN** a project's primary is `plugin:failing-file` and the operator disables the plugin
- **THEN** new failures attach under the fallback immediately and are not parked

#### Scenario: A plugin that keeps answering describe wrongly

- **WHEN** a plugin's describe fails with a protocol error on every spawn
- **THEN** it restarts with its types unavailable and results parked transient three times, then the host disables it and its types classify `plugin_disabled` with the immediate fallback, not an expiry fallback

#### Scenario: A plugin starting up

- **WHEN** the plugin is in `starting`
- **THEN** results park transiently and attach under the plugin's type once it runs

### Requirement: Plugin facts carry the producer and generation identity

The system SHALL store a plugin detector's facts under `detector_id = <pluginId>/<detectorId>` and `fp_gen = p<generation>.g<marker>`, SHALL never match facts across a different detector id or generation, and SHALL persist each producer's last-described generation in a settings row and compare every describe against it, including the first describe after a server boot (an absent row records the generation and fires nothing), SHALL on a changed generation write the audit row `detector.plugin.generation_changed`, treat the plugin-path seed marker as stale when its generation differs from the described one (the second leg the JS path already has) so enabling projects re-derive within the seed job's bounds, and send the existing `detector.generation.activated` event to each org whose projects enable a type of that plugin.

#### Scenario: A generation bump never matches old facts

- **WHEN** a plugin bumps its generation and answers the same Key bytes an old-generation fact stored
- **THEN** the hashes differ and the old fact never matches

#### Scenario: A restart with a bumped generation is detected

- **WHEN** an operator replaces the plugin binary with one describing a new generation and restarts the server
- **THEN** the audit row `detector.plugin.generation_changed` and the activation event fire once, against the persisted last-described generation

#### Scenario: A restart with the same generation fires nothing

- **WHEN** the server restarts and the plugin describes the generation stored in the settings row
- **THEN** no audit row and no event are produced

#### Scenario: Admins are told

- **WHEN** an operator upgrades a plugin so its generation changes and two orgs enable its type while a third does not
- **THEN** the two orgs receive `detector.generation.activated` carrying their enabling-project count, and the third receives nothing

#### Scenario: The seed marker goes stale on a generation change

- **WHEN** a plugin's generation changes while a project's seed marker records the old generation under an unchanged config hash
- **THEN** the seed job treats the unit as pending and re-derives it

#### Scenario: Frozen facts

- **WHEN** a generation changes
- **THEN** facts already stored are not rewritten

### Requirement: Only the operator registers a plugin detector

The system SHALL allow a plugin detector to be registered only through the operator-owned plugin directory, the optional digest pin and the admin `plugins:write` surface, SHALL give no tenant tier any registration, edit or replace right, and SHALL leave enablement as the existing right to edit the plane's `fingerprint_policy`.

#### Scenario: An org-stamped key with the plugin scope cannot register

- **WHEN** an org-stamped key holding `plugins:write` calls the plugin registration endpoint
- **THEN** the instance-plane gate refuses it, and no plugin detector or credential is created

#### Scenario: A project maintainer cannot register

- **WHEN** a project maintainer calls the plugin registration endpoint
- **THEN** the request is refused by the admin scope, and no plugin detector is created

#### Scenario: Enablement is the policy right

- **WHEN** a project maintainer saves a policy enabling an operator-registered `plugin:failing-file`
- **THEN** the save succeeds under the existing policy-edit right and sends only that org's failures to the plugin

### Requirement: The customs kind is the platform's view of the existing pass

The system SHALL present the `custom_patterns` table as the detector kind `custom` through one descriptor in the plugin wire's descriptor shape (`kind: custom`, `evaluation: host`, no types, the active pattern count and highest priority taken from the existing `ListCustomPatterns` read) and one provenance vocabulary (`builtin | plugin | js | custom`) mapped by `DetectorKindOf` over every real `match_source`, `link_kind` and `proposed_by` value, and SHALL give the kind no behavior that evaluates: no regex, matcher construction, cache, priority ordering, link write, SQL or call into the customs pass of its own, and no edit to the archived customs files. A gate SHALL restrict the kind's source file to an allow-list of callable functions.

#### Scenario: The provenance vocabulary is total

- **WHEN** `DetectorKindOf` is run over every `match_source`, `link_kind` and `proposed_by` value the tree can write
- **THEN** each maps to its kind, and an unknown value maps to the named default

#### Scenario: The active count comes from the existing read

- **WHEN** a project has two active and one inactive custom pattern
- **THEN** the descriptor reports `active: 2`, computed from `ListCustomPatterns`, with no new SQL predicate

#### Scenario: No second matcher, by allow-list

- **WHEN** the customs kind's source file is inspected by the gate
- **THEN** it calls only the named allow-listed functions, so a call to `customCandidatesTx`, `attachCustomLinkTx` or any other function fails the gate

#### Scenario: The archived zone is untouched

- **WHEN** the change's diff is taken over `custom_matcher.go`, `matcher.go`, `overrides.go`, `retriage.go`, `custom_patterns.go` and `custom_backfill.go`
- **THEN** it is empty unless a master ruling recorded in the design names the edit

### Requirement: Tier-0 outranks every detector producer

The system SHALL evaluate customs before any plugin or js primary, SHALL never attach under a plugin or js type a failure that a replace or standalone custom claimed, and SHALL let a supplement custom compose by adding its custom-kind link beside the plugin or computed match.

#### Scenario: A replace custom beats a plugin primary

- **WHEN** a replace-mode custom matches a failure and the project's primary is a running plugin type served by the real test plugin
- **THEN** the failure routes through the custom and no plugin-type match attaches

#### Scenario: A supplement composes with a plugin match

- **WHEN** a supplement-mode custom with auto-merge on matches a failure that the plugin primary also matches
- **THEN** the failure keeps the plugin match link and gains a custom-kind link on the custom's target

### Requirement: The candidates read lists registered plugin types and the tier-0 note

The system SHALL extend `GET /api/v1/projects/{project}/detection-policy/candidates` additively with `plugins[]` entries (type, pluginId, detectorId, name, description, role, confidence, strictness, warning, generation, state, configKey, nameable, reason) and a `tier0` object describing the customs kind with the project's active pattern count, SHALL answer the metadata only (never a plugin directory, digest, environment, stderr or config schema text), and SHALL serve it under `project-settings:read` outside any authorship filter.

#### Scenario: A reader sees the registered types

- **WHEN** a project viewer reads the candidates while one plugin runs and one is disabled
- **THEN** both plugin types appear with their states `running` and `disabled`, and no filesystem path or digest appears

#### Scenario: A client reads the config key

- **WHEN** a client reads a plugin type's entry and wants to save that detector's config
- **THEN** the entry carries `configKey` (`p-` and 16 hex), the key the config is stored under, and the OpenAPI schema declares it

#### Scenario: The tier-0 note

- **WHEN** a project has three active custom patterns
- **THEN** `tier0` carries the customs descriptor with `active: 3`

#### Scenario: The existing fields are unchanged

- **WHEN** a client written against the previous response reads the new one
- **THEN** every previous field is present and unchanged

#### Scenario: A disabled plugin keeps its described name

- **WHEN** an operator disables a plugin that had described a detector with the name `Failing file`
- **THEN** the plugin's `plugins[]` entries keep that name, description and confidence, with `state` reading `disabled`

### Requirement: A plugin proposes tier-0 rules and never activates them

The system SHALL land every rule a plugin answers to `detector.rules`
as a row of the existing `custom_patterns` table per project, with the
lifecycle `proposed`, the provenance `proposed_by = plugin:<id>`, the
plugin's `rule_key`, and `content_hash` the SHA-256 of the proposed
regex pair, identified uniquely among plugin-origin rows (`proposed_by <>
''`, a partial unique index: every human row reads '' there) by
`(project_id, proposed_by, rule_key, content_hash)`, and a `proposed` row
SHALL be inactive: it SHALL never
load as a candidate, attach nothing, suggest nothing, and carry
`active = 0`. The booking SHALL run for every real project at every
spawn, one transaction per project, idempotent (the same event booked
twice writes nothing new), bounded to 100 rules per call and 100
live-or-waiting rows per plugin per project, and SHALL mint no defect
and write no link for a proposal. An empty `rules` list SHALL be a
valid answer that books nothing; a key missing from a later answer
SHALL change nothing (its rows stay live-or-waiting and count toward
the cap). Accepting a proposal (`accepted`)
SHALL make the accepting human its author (`created_by`) while
`proposed_by` keeps the plugin, SHALL run the human create path's whole
law on the final shape through the one law the create runs (the 2x2,
the pair dedup 409 on the FINAL pair whatever moved — a proposal whose
own pair an active row holds answers that 409, and the same accept with
an edited, unique pair is accepted — the exact breadth preview and its
409, the pattern-born mint for a standalone: a `proposed` row rehashes
no other rule's defect on an edit), SHALL write the lifecycle and the
whole final shape in one statement, SHALL honour the body's `active`
(`{"active": false}` accepts the row inactive: a human's rule, switched
off, its confirm-gate suggestions released, attaching nothing), and
SHALL revoke the key's other contents as `superseded`. A plugin whose
process is not running SHALL contribute no candidate from its
`auto_merged` rows, read once per batch through the attached host. No
MCP verb, boot key or manifest key SHALL be added for rules.

#### Scenario: A proposal matches nothing

- **WHEN** a failure matching a `proposed` rule's regex arrives in a project whose only custom is that proposal
- **THEN** the failure resolves through the computed ladder exactly as it would without the rule, and no suggestion names the proposal

#### Scenario: The same event twice writes one row set

- **WHEN** one `detector.rules` answer is booked twice into one project
- **THEN** the second booking writes no row and no summary audit row, and neither does any later booking that only re-skips (a held pair, a voided pattern-born defect, a tombstone, a cap refusal): a summary audit row needs a change

#### Scenario: The cap holds

- **WHEN** a plugin answers 100 rules and a project already holds 60 live-or-waiting rows of that plugin
- **THEN** 40 proposals land and the summary audit row counts 60 refused by the cap; a later spawn of the same answer, nothing left to land, writes no row

#### Scenario: Accept records the author

- **WHEN** a developer accepts a standalone proposal as proposed
- **THEN** the row reads `lifecycle = accepted`, `created_by` and `accepted_by` the developer, `proposed_by` still the plugin, its pattern-born defect exists in the same transaction, and a `pattern.accept` audit row is written

#### Scenario: A silent plugin

- **WHEN** a project holds an `auto_merged` rule of a plugin the attached host reports as not running
- **THEN** that rule is not a candidate for the batch, and the row is unchanged

#### Scenario: The fan-out reaches every real project

- **WHEN** the instance holds three real projects and one virtual project
- **THEN** a spawn's booking lands the proposals in the three real projects and none in the virtual one

### Requirement: The auto-merge opt-in is the project admin's switch

The system SHALL store the opt-in in `plugin_rule_optins` keyed by
`(project_id, plugin_id)` with `auto_merge` 0 or 1, `set_by` and
`set_at`, and the ABSENCE of a row SHALL mean OFF, so that every project
and every plugin start with auto-merge off. The read
(`GET /api/v1/projects/{project}/custom-patterns/plugin-opt-ins`) SHALL
ride `defects:read` and answer one entry per plugin that holds an
opt-in row or plugin-origin rows, with its flag, who set it and when,
and how many of its proposals wait and how many it merged. The write
(`PUT /api/v1/projects/{project}/custom-patterns/plugin-opt-ins/{id}`,
the `{id}` segment the plugin id, the route table's `pID` token,
body `{autoMerge: boolean}`) SHALL ride `plugins:write` at the project
plane, which among project roles only the admin's wildcard grants, SHALL
refuse a malformed plugin id with 400, and SHALL be audited
(`pattern.opt_in`, naming the admin and the counts of what the flip
did). Turning the switch ON SHALL, in one transaction, auto-merge, per
key, the newest `proposed` row of that plugin in that project whose
regex pair no active row of the project holds and whose pattern-born
defect is not voided, supersede the key's other contents
(`revoked_kind = superseded`) and release their open suggestions (each
row stays `open` with its candidate cleared), with
one audit row per merge; a proposal skipped for a held pair or a
voided pattern-born defect SHALL stay `proposed` and SHALL be counted
in the `pattern.opt_in` row, and the answer SHALL carry merged,
superseded and skipped counts. Turning it OFF SHALL, in one transaction,
revoke every `auto_merged` row of that plugin in that project
(`revoked_kind = optin_off`, `active = 0`) with one audit row per
revocation, release every open suggestion the revoked rows put in the
queue (each SHALL stay `open` with `defect_id` NULL, `proposed_by` and
`confidence` empty, so the next failure of its shape answers it as it
answers any open suggestion of that shape: an attach resolves it, a
candidate refills it, a candidate-less miss leaves it open; none SHALL
name the revoked rows' pattern-born defects; a row a human dismissed
SHALL NOT be touched), and SHALL NOT touch the plugin's `accepted` or
`proposed` rows; a booking's merge and a flip SHALL serialize on the
project's opt-in row (the booking's first statement takes the row's
lock), so no row merged under ON survives an OFF that commits; the OFF
SHALL apply from the
batch after the flip (the candidates load once per batch). A row revoked by
the switch SHALL merge again at a later booking while the switch is on;
a row revoked by a human or as superseded SHALL never merge again.

#### Scenario: Off by default

- **WHEN** a plugin proposes rules into a project with no opt-in row
- **THEN** every proposal lands `proposed` and nothing merges

#### Scenario: Only the project admin flips it

- **WHEN** a project maintainer, a developer, a viewer and the content-blind org admin each call the PUT, and the project admin and the org owner call it
- **THEN** the first four answer 403 before any handler runs and no row changes, and the last two set the row and write `pattern.opt_in`

#### Scenario: On merges the waiting proposals

- **WHEN** the project admin turns the switch on while two proposals of different keys wait
- **THEN** both become `auto_merged` in one transaction, two `pattern.auto_merge` rows name the admin as `accepted_by`, and the `pattern.opt_in` row says two merged

#### Scenario: Only the newest content of a key merges

- **WHEN** two contents of ONE key wait and the project admin turns the switch on
- **THEN** the newest becomes `auto_merged`, the other becomes `revoked` with `revoked_kind = superseded` and its open suggestions are released (still `open`, no candidate), and the `pattern.opt_in` row says one merged and one superseded

#### Scenario: A held pair is skipped and the flip survives

- **WHEN** a waiting proposal's regex pair is held by an active human-authored rule and the switch is turned on
- **THEN** the transaction commits, that row stays `proposed`, the `pattern.opt_in` row and the answer count one skipped, and a human create of a pair an active plugin row holds answers 409

#### Scenario: Off revokes every merged rule at once

- **WHEN** the project admin turns the switch off while three rules of that plugin are `auto_merged` and a fourth was accepted by a human
- **THEN** the three become `revoked` with `optin_off` in one transaction, three `pattern.revoke` rows are written, every suggestion the three opened is released: it still reads `open` with `defect_id` NULL and `proposed_by` and `confidence` empty, and none names the three rows' pattern-born defects; a later failure of a released shape no defect attaches leaves its row open, a later failure of a released shape the computed ladder attaches resolves its row to the attached defect, and neither row reads `dismissed`; a suggestion a human dismissed is untouched; none of the three loads again, and the accepted row is untouched

#### Scenario: A plugin id the host does not know

- **WHEN** the PUT names a well-formed plugin id that is not loaded and holds no rows
- **THEN** the row is written (a no-op switch) and the read lists it; a malformed id answers 400

### Requirement: An auto-merged rule is fenced five ways

The system SHALL fence every `auto_merged` rule five ways. (1) PRIORITY:
the tier-0 candidates SHALL load human-authored rows (`authored`,
`accepted`) before every plugin-authored row, whatever the priorities,
so that a human rule matching a failure always preempts a plugin rule.
(2) NO TARGET: a plugin rule SHALL be standalone (`target_defect_id`
NULL) by construction: the wire refusing any target field, every
lifecycle writer spelling the NULL, every hand-written path that
reaches a plugin row adopting it for the human first (the human
becomes its author), and a cross-column CHECK refusing the shape, so it
can never be a `replace` over a defect a human linked. (3) THE CONFIRM
GATE: an `auto_merged` row SHALL be stored with the routing flag OFF and
`mode = supplement`, so the customs pass lets the computed ladder
proceed untouched and the rule's contribution is one open confirm-gate
suggestion on its own pattern-born defect per distinct failure shape it
matches (the mint is keyed on the failure's computed fingerprint, never
on the rule: N shapes give N suggestions, shapes already attached to
known defects included); it SHALL never attach a failure, suppress the
computed ladder, or write a link. (4) ONE SWITCH: the opt-in SHALL
revoke every `auto_merged` rule of that plugin in one transaction when
turned off and release the suggestions they opened in that transaction
(the rows stay `open` with their candidate cleared, never dismissed: a
dismiss would silence the shape for good), and a plugin that is not
running SHALL contribute no candidate. (5)
AUDIT: one `pattern.auto_merge` row SHALL be written per auto-merge IN
the same transaction as the merge, with the plugin as actor and the
opt-in's admin as `accepted_by`. The auto-merge writer SHALL never write
a defect's state: a proposal whose pattern hash owns an `invalid`
(voided) pattern-born defect SHALL stay `proposed` and be counted, and
only an accept MAY reactivate it. A merge SHALL supersede the key's
other contents exactly as an accept does. A human edit of an
`auto_merged` row SHALL be an accept (the human becomes its author and
the row leaves the fence); a `PATCH` on a `proposed` or `revoked` row
SHALL answer 409 `pattern-not-a-proposal`.

#### Scenario: The human rule wins whatever the priorities

- **WHEN** a human-authored rule at priority -100 and an auto-merged rule of a plugin at priority 100 match one failure
- **THEN** the human rule answers it and the plugin's suggestion is not minted

#### Scenario: The merged rule suggests and never attaches

- **WHEN** a failure matches an auto-merged rule and its computed fingerprint names a computed defect
- **THEN** the computed match link lands on the computed defect, exactly one open suggestion names the rule's pattern-born defect (proposed by the custom tier, medium confidence), no custom-kind link and no match link lands on the pattern-born defect

#### Scenario: A merged rule never names a target

- **WHEN** the rows of a project are read after a booking merged three rules
- **THEN** every merged row reads `target_defect_id` NULL, `mode` supplement, `auto_merge` 0, `created_by` equal to `proposed_by`, and its pattern-born defect exists

#### Scenario: The hostile rule's cost is the shape count

- **WHEN** an auto-merged `.*` rule stands in a project and N distinct failure shapes arrive
- **THEN** N open confirm-gate suggestions name its pattern-born defect (shapes already attached to known defects included), nothing attaches to it, and turning the switch off leaves 0 of them open naming its pattern-born defect while the N shapes' rows stay `open` with no candidate (`defect_id` NULL, `proposed_by` and `confidence` empty)

#### Scenario: A voided pattern-born defect stays voided

- **WHEN** a proposal's pattern hash owns a defect a human voided (`invalid`) and the switch is on
- **THEN** the row stays `proposed`, counted (always in the flip's answer and `pattern.opt_in` row; in a booking's summary row only when that booking changed a row), the defect still reads `invalid`, and a later accept of the row reactivates it

#### Scenario: A merge supersedes the key's other contents

- **WHEN** content A of a key is `auto_merged` and a later booking brings content B of the same key with the switch on
- **THEN** B merges, A becomes `revoked` with `revoked_kind = superseded`, A's open suggestions are released (still `open`, no candidate), and the summary counts one superseded

#### Scenario: The accept body may give it a target, the plugin may not

- **WHEN** a developer accepts a proposal with `targetDefectId` set and `mode` replace
- **THEN** the accepted row is a replace custom over that target authored by the developer, and the next spawn's identical proposal is a no-op on that row

#### Scenario: An edit adopts

- **WHEN** a developer PATCHes an auto-merged rule's regex
- **THEN** the row becomes `accepted` with the developer as author, and a PATCH on a proposed row answers 409 `pattern-not-a-proposal`

#### Scenario: A tombstone stays revoked

- **WHEN** a plugin re-proposes a content a human revoked, with the switch on
- **THEN** the row stays `revoked`, the booking changes nothing, and no row and no summary audit row is written

### Requirement: Every plugin rule transition is audited

The system SHALL write `plugin.rules_rejected` (actor `system`) once per
refused `detector.rules` answer, `pattern.propose` (actor
`plugin:<id>`) per booking that changed a row (an insert, merge,
re-merge or supersede) and ONLY per such a booking, naming the counts
of new proposals, merges and re-merges, siblings superseded and the
skips it met (tombstones, held pairs, voided pattern-born defects, cap
refusals); a booking that only re-skips (a held pair, a voided
pattern-born defect, a tombstone or a cap refusal persist from spawn to
spawn) SHALL write no row, while the ON flip's answer and its
`pattern.opt_in` row SHALL always count their skips; `pattern.auto_merge`
(actor `plugin:<id>`, target `pattern:<id>`, `accepted_by` the
opt-in's admin) once per auto-merge and re-merge IN the merge's
transaction, `pattern.opt_in` (actor the admin) per flip with the switch
as it was before the flip and the counts of what it did, `pattern.accept`
(actor the human) per accept,
`pattern.revoke` (actor the human — the accepting human for a sibling
an accept supersedes, the row's `revoked_by` — or `system` for the
switch's and the booking's revocations, the kind named) per revocation. The in-transaction rows
SHALL carry the project's org as their tenant stamp and bounded
before/after snapshots with the audit writer's truncation marker, and
SHALL be written through a statement the booking's own transaction
carries, so a merge without its row is impossible.

#### Scenario: N merges, N rows, in the same transaction

- **WHEN** a booking merges three rules and the transaction is aborted after the merges
- **THEN** no rule reads `auto_merged` and no `pattern.auto_merge` row exists; when it commits, three exist, each naming the admin whose opt-in allowed it

#### Scenario: The switch's revocations are rows too

- **WHEN** the switch is turned off and three rules are revoked
- **THEN** three `pattern.revoke` rows with actor `system` and kind `optin_off` exist beside the admin's `pattern.opt_in` row

#### Scenario: A refused answer is one row per spawn

- **WHEN** a plugin answers `detector.rules` with a target field on two spawns
- **THEN** two `plugin.rules_rejected` rows exist, each naming the field, and no rules row exists for that plugin

### Requirement: A manual breaker reset is closed and audited outside the observing transaction

The system SHALL keep a manual breaker reset out of the write
transaction that observes it. A probe that observes an operator's
manual reset (the reset row's `resetAt` later than the circuit's last
trip) while its caller holds a write transaction SHALL answer the
circuit as not blocking, as it does today. It SHALL NOT close the
circuit, write the reset's audit row or issue any other statement on
the write pool while its caller holds that transaction. The circuit
SHALL close and its `detector.breaker.reset` audit row SHALL be written
together by an apply that runs outside any write transaction its own
caller holds: the observing holder's apply once its transaction has
ended, or an earlier apply by any probe that holds none. The row's
shape is unchanged (actor `system`, target
`detector:<producer>@org:<org>`, `path` `manual`) and it is written on
the applying call's context. The close SHALL be a compare-and-set: a
circuit that is already closed, or that has re-tripped since the
reset, is left as it stands and gets no row. A probe that holds no
transaction SHALL close and audit at once through the same
compare-and-set. One manual reset SHALL write exactly one reset row. A
reset row that fails to write SHALL NOT undo the matching or the park
resolution the transaction committed, and SHALL be logged with its
action named.

#### Scenario: The consumer completes under a manual reset

- **WHEN** a project's primary is an async detector whose circuit is open, an operator writes a manual reset after the trip, and the consumer processes a failed result of that project in its write transaction
- **THEN** the event completes, the circuit reads closed, and exactly one `detector.breaker.reset` row with `path` `manual` is written after the transaction has ended

#### Scenario: The park sweep completes under a manual reset

- **WHEN** the park sweep resolves a parked result of that project in its write transaction while the circuit is open and the reset is newer than the trip
- **THEN** the resolution completes, and the reset's row is written after the transaction has ended, never while it holds the write connection

#### Scenario: Two observers write one row

- **WHEN** a transaction's probe observes a reset and a probe outside any transaction closes the same circuit before that transaction ends
- **THEN** exactly one `detector.breaker.reset` row is written for that reset

#### Scenario: A failed reset row never undoes the work

- **WHEN** the reset's audit row fails to write after the consumer's transaction has committed
- **THEN** the event's committed rows stand, the circuit stays closed, and the failure is logged naming `detector.breaker.reset`

### Requirement: A drained seed unit whose pass is complete calls no plugin

The seed job SHALL NOT call a plugin for a unit whose completion marker
is current under the config and the identity the pass pins, such as a
unit queued while the plugin's describe was absent and drained after it
returned.

#### Scenario: the plugin returns between the discovery and the drain

- **WHEN** a seeded project has a later failure with no fact, a
  discovery runs while the owning plugin is not described, and the
  plugin is described again before the queued unit drains
- **THEN** the drain sends the plugin no detect call and the unit leaves
  the queue

### Requirement: A plugin's restart is a batch wait, not a park interval

The system SHALL treat a failing result whose enabled plugin type is owned by a LOADED plugin that will describe again without an operator (loaded, starting, restarting, or running without a valid describe) as waiting for the consumer's next batch after the plugin describes: the result SHALL park as every transient unavailability does (the durable record), SHALL stay in the retry set for at most 60 s from its first sighting, re-joining batches with a backoff of 2 s that doubles to a 15 s cap, and the batch that serves it SHALL resolve its open plugin park at once when the fact stored. A result whose owner is stopped, disabling, disabled or in conflict SHALL NOT wait.

#### Scenario: An ingest during a restart lands when the plugin returns

- **WHEN** a failure is ingested while its plugin is restarting, and the plugin describes again before the wait's window closes
- **THEN** the result parks `producer_down` as before, the next due batch after the plugin returns re-joins it, the recovered plugin's fact stores, and the park resolves attached in that batch — no sweep tick, no park interval waited

#### Scenario: The wait is bounded

- **WHEN** a waiting result's owner is not back inside 60 s of its first sighting, or reads stopped, disabled or in conflict at a re-join, or its project stopped enabling the type
- **THEN** the wait ends at that read and the result is the sweep's, exactly as a park was before

#### Scenario: The backoff paces the wait

- **WHEN** a result waits and its owner is still undescribed at a re-join
- **THEN** it re-joins again after 2 s at its sighting, then 4 s, 8 s and 15 s each time after — never once per poll, at most six re-joins inside the window

#### Scenario: A served re-joined member's park resolves at once

- **WHEN** a batch serves a result it re-joined from the retry set, whether the result waited on a restart or was skipped by the batch's own budget, and the fact stores
- **THEN** the result's open plugin park resolves in that batch through the sweep's own engine (attached, negative when the ladder does not attach, or the fallback when the owner reads disabled or its breaker open by then), under the same compare-and-set; a served result whose fact did not store keeps the sweep's schedule and attempts

#### Scenario: A sent call that crashed is the sweep's

- **WHEN** a detect call is written to a plugin that dies on it
- **THEN** the call is served (its outcome recorded), the result does not wait for the batch, and its park is the sweep's — unchanged

