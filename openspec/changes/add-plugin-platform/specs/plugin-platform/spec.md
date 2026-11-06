# Plugin platform v1 — spec delta

## What

This change extends the plugin platform (stdio JSON-RPC, manifests,
capability negotiation) with format-conversion providers
(claim-check), the analytics-provider capability, the capability
grammar over a generated resource registry, generated protocol docs,
first-party junit/OTR plugin processes, and the review-round-1
operational rules.

## ADDED Requirements

### Requirement: Capability grammar & registry (1c)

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

### Requirement: Format conversion (1, 2, 10, 11, 12, 13)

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

### Requirement: Version law (5, 14)

- `initialize` gains `apiRange` (host's full range); the plugin answers
  the version it WILL speak within both ranges; the host accepts and
  speaks exactly that version (1.0.0 exact-echo remains the 1.0-era
  plugin's answer).
- Wire ignores unknown fields both ways; manifest stays strict
  (KnownFields).
- Compat gate both directions: 1.0.0 plugin fixtures against the
  current host AND 1.0.0-shaped host frames against current plugins
  (Go testplugin + the non-Go Python example).

### Requirement: First-party plugins (2, 3, 4)

- `plugins/junit/` (migrated from internal/importfmt; same normative
  dialect mapping; deterministic uuids; suite properties →
  environment.properties) and `plugins/otr/` (both flavors, schema
  0.2.0, namespace recognition; oracle allure3 PR #1117; attachment
  confinement; cycle-safe event linking) — dist-bundled protocol
  processes; the CLI spawns them via SpawnCLIPlugins (no frozen
  converter copy).
- Required-plugin support: Options.RequiredIDs fails Start loudly for
  bundled functionality (server wiring = coordination point).

### Requirement: Analytics (3, 5 — partially delivered)

- `provider:analytics.collector` capability: analytics.describe /
  analytics.forwardEvent wire + host hooks (AnalyticsCollectors).
- Host owns the security surface: ValidateAnalyticsProposal enforces
  the operator allowlist over proposed CSP origins and the script tag
  origin before anything joins the policy.
- internal/plugins/analytics migration: BLOCKED on the analytics lane's
  fix round (coordination 2026-11-06).

### Requirement: Docs (4, 6, 7)

- schemas/plugin-protocol.v1.json + docs/reference/plugin-protocol.md
  GENERATED from source (ProtocolDocument → gendocs); drift test fails
  the lane gate on staleness.
- docs/how-to/write-a-plugin.md: the author guide (manifest, lifecycle,
  versioning law, Go example, NON-Go Python example proving language
  independence). zensical nav updated.
