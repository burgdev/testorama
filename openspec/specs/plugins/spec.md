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

