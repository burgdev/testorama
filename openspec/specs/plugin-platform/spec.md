# plugin-platform Specification

## Purpose
TBD - created by archiving change add-plugin-platform. Update Purpose after archive.
## Requirements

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
