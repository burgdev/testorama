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
breaker.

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

