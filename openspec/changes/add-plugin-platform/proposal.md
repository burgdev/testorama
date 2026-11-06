# Add plugin platform v1: public surface, format + analytics providers, junit migration

## Why

User rulings (2026-11-06, verbatim intent):

1. **The core is Allure-style. Other formats are plugins that convert
   to Allure** — open-test-reporting AND JUnit XML (both move out of
   core; Allure results stay native).
2. **A plugin is not allowed to use any internal signals — if it
   needs something, we make it public.** Others may write plugins in
   another programming language. (The existing JSON-RPC-over-stdio
   platform already guarantees this for EXTERNAL plugins; first-party
   plugins must ride the SAME public surface — no internal
   shortcuts, dogfooding the contract.)
3. **Analytics is also a plugin** (Umami + Plausible providers; the
   already-ruled core keeps only config + injection point + proxy
   endpoints + the SPA shim + hard-wired Sentry).
4. **Plugin interfaces must be documented properly — and wherever
   possible the docs must be AUTO-GENERATED.**
5. **Version compatibility:** the plugin protocol follows the API
   versioning law (below), not ad-hoc deprecation.

The platform exists: internal/plugin (JSON-RPC/stdio, YAML manifests
with semver + closed capability set, digest-pinned registration,
process host). This change extends it to two new capability kinds and
migrates the first-party formats onto it.

## What changes

### 1. Protocol v1 extensions: two new capabilities

- `format-provider` — RECONCILED with the EXISTING `import-format`
  capability + `importFormats.list` method (v1.0.0 already ships
  them): the capability is extended, not duplicated. Added RPC
  methods:
  - `format.describe` → id, display name, detection hints
    (namespaces, root elements, extensions), priority
  - `format.detect(path)` → verdict (mine/not-mine) + confidence
  - `format.convert(path)` → streamed Allure-results JSONL (the same
    shape the ingest API accepts; attachments referenced by path,
    host copies them with path-safety enforcement HOST-side)
- `analytics-provider`: RPC methods
  - `analytics.describe` → script tag template (with
    auto-pageview-off placeholders), required CSP origins, config
    schema fragment
  - `analytics.forwardEvent(event)` → provider server-side API call
- Capability negotiation stays in the initialize handshake; the
  closed capability set gains exactly `analytics-provider` (the
  format side extends `import-format`).

### 1b. Directional contract (documented, unchanged in v1)

Host→plugin carries requests + notifications; plugin→host carries
  responses + only the `log` notification. Plugin→host REQUESTS
  (callbacks via the scoped API client) are the named slice-2
  extension — not this change.

### 2. First-party reference plugins (external processes, public surface only)

- `plugins/junit/` — JUnit XML (migrated from internal/importfmt
  core; the Go code moves, becomes a plugin binary speaking the
  protocol; tests move with it; core keeps a thin
  compat shim for one release if needed for the `testo` CLI)
- `plugins/otr/` — open-test-reporting (both flavors, schema 0.2.0,
  namespace detection; behavioral oracle: allure3 PR #1117)
- Both ship in the dist (testorama releases bundle the plugins/ dir;
  the server discovers them via the registration dir)
- Ingest detection order: Allure results (core, always first) →
  registered format plugins by declared priority

### 3. Analytics migration

- The analytics lane's provider code (umami/plausible) targets the
  `analytics-provider` capability — same protocol, same manifest
  rules. Its current compiled-in work migrates in its fix round.

### 4. Auto-generated docs (the docu law)

- `schemas/plugin-protocol.v1.json` — generated from the Go RPC
  types (same generator family as config schemas + openapi)
- `docs/reference/plugin-protocol.md` — method table + types,
  AUTO-GENERATED from source (a `just docs protocols` step wired
  into docs build; regeneration is part of the lane gate when
  protocol types change — a drift test fails if docs are stale)
- Hand-written: the author guide (manifest, lifecycle, versioning,
  a Go example + one deliberately non-Go tiny example proving the
  language-independence claim)

### 5. Version compatibility law (user question, pinned)

The plugin protocol is a PRODUCT API — same law as /api/v1:

- **Handshake carries `protocolVersion`** (major.minor). Host and
  plugin each declare supported range.
- **Additive within a major**: new optional fields/methods allowed;
  old plugins keep working (host MUST ignore unknown fields it does
  not know when talking to NEWER plugins — forward tolerance).
- **Deprecation cycle**: mark method/field deprecated → host logs a
  warning when used + docs badge for TWO minor releases → removal
  only at the next MAJOR, with an overlap window where both versions
  are served.
- **Compat gate**: a test matrix runs the current protocol tests
  against the previous minor's fixture responses (drift detection,
  same spirit as the API fixture gate).
- Manifest `version` (plugin semver) stays independent: a plugin's
  own release cadence is not the protocol's.

## Zone

internal/plugin/ (protocol + capability extensions + drift test),
plugins/junit/, plugins/otr/, schemas/ + docs generation wiring,
docs/how-to/plugins.md rewrite + docs/reference/plugin-protocol.md,
internal/importfmt/ (junit extraction + detection-order seam),
internal/ingest (plugin format discovery). The analytics lane keeps
internal/config + server proxy + web shim; its provider code
migrates to plugins/ in coordination.

## Out of scope

- Webhook/notification provider plugins (future capability)
- **UI plugins** — future `add-ui-plugins` change, direction pinned:
  `ui-widget` capability serving a SANDBOXED IFRAME (the attachment
  iframe/CSP machinery reused) + a typed postMessage bridge + the
  plugin's scoped token for data access. Never raw components into
  our bundle (XSS/supply-chain).
- **Upload-based install** (zip → verify → unpack → register, admin
  + config-gated, default off) — follow-up slice; v1 keeps the
  operator-directory + admin-API posture (the API never accepts
  binaries, D-S1.6)
- A plugin SDK in other languages (docs show the wire format;
  community SDKs may follow)
- Moving Allure-results ingest out of core (it IS the core)
