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

- `format-provider`: EXTENDS the existing `import-format` capability
  (see 1. Reconciliation). RPC methods:
  - `format.describe` → id, display name, detection hints
    (namespaces, root elements, extensions), priority
  - `format.detect(path)` → verdict (mine/not-mine) + confidence
  - `format.convert(path, scratchDir)` → SMALL JSON result (counts,
    warnings, checksums). The DATA rides the filesystem: the plugin
    writes a NATIVE allure-results directory (one result JSON per
    file + attachments) into the host-designated scratch dir; the
    host ingests it through the existing Emitter/batch pipeline
    (bounded memory, resumable, idempotent — the same path real
    Allure imports take). NO streaming payloads over the wire: the
    64 MiB protocol cap marks it control-plane; a 16k-result run
    with stack traces would breach it. Attachment path-safety is
    enforced HOST-side at ingest.
- `analytics-provider`: RPC methods
  - `analytics.describe` → script tag template (with
    auto-pageview-off placeholders), required CSP origins, config
    schema fragment
  - `analytics.forwardEvent(event)` → provider server-side API call
- Capability negotiation stays in the initialize handshake; the
  closed capability set gains exactly `analytics-provider` (the
  format side extends `import-format`).

### 1c. Capability grammar (the de-messing) + org scoping

**Grammar — TWO axes: role + resource.** A capability is
`role:resource[.qualifier]`, where the resource comes from the ONE
resource registry that token scopes (`results:read`) and event
topics (`testrun.finished`) ALREADY use — capabilities are the
third surface joining that registry:

- `provider:results.format` — provides an import format that
  yields results at ingest (junit, OTR)
- `provider:defects.template` — provides defect issue templates
- `provider:analytics.collector` — provides an analytics collector
  (umami, plausible)
- `hook:results.transform` — mutates result batches in-flight at
  ingest (fail policy attached)
- `observer:events` + topic list — topics already follow
  `resource.event` (testrun.finished, defect.created,
  case.comment.created, gate.outcome, schedule.failed)

The resource registry (results, testruns, cases, defects, gates,
schedules, analytics, plugins, settings, ...) is GENERATED into
schemas/plugin-protocol.v1.json + the docs reference — capabilities,
event topics, and token scopes all reference the same table, so
"what data does this plugin touch" is machine-readable from the
manifest. Old bare names map 1:1 and alias for one protocol minor
(deprecation cycle).

**Org scoping** — v1: instance-global (an operator-installed trust
boundary; plugins are code the OPERATOR trusts, like Grafana server
plugins — not tenant-selectable). When orgs land: per-org
ACTIVATION on the host side (the event router + capability
dispatch filter by org policy) — plugin processes stay global,
never per-org installs. No per-org plugin directories.

### 1d. Directional contract (documented, unchanged in v1)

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

## Design vocabulary (named patterns — every clause is a term of art)

One sentence for the docs: *"Testorama's plugin system is a
ports-and-adapters architecture over an MCP-style stdio control
plane, with a claim-check data plane and a single resource registry
governing capabilities, events, and scopes."*

| Decision | The named pattern |
|---|---|
| Small request/response wire; bulk data never on it | Control plane / data plane separation (SDN origin; Kubernetes' API-server/kubelet split). The 64 MiB cap enforces it. |
| Plugin writes scratch-dir artifacts; host ingests via its pipeline | Claim Check (Enterprise Integration Patterns: store payload, pass a reference). Same reliability family as our event outbox. |
| Provider/hook/observer interfaces host-defined, plugins implement | Ports and adapters (hexagonal, Cockburn). The zero-internal-imports law IS the dependency rule: adapters depend on the port, never inward. |
| JSON-RPC over stdio, host spawns, handshake + capability negotiation | The LSP/MCP server model. |
| One resource registry feeding capabilities, topics, token scopes | Capability grammar over a resource registry (the Kubernetes RBAC `resources.verbs` move). |
| Instance-global installs + per-org activation filters | The Grafana server-plugin trust model + policy-based enablement. |

## Plugin candidacy map (what else can move out of core)

MOVE — clean provider seams, each is a future change riding this
platform:
- Notification channels → `provider:notifications.channel` (slack,
  teams, mattermost beyond raw webhooks; observer:events feeds them)
- Issue trackers (defect automation: GitHub/Jira/GL) →
  `provider:defects.tracker` (generalizes the existing
  issue-template capability)
- Export formats (XLSX, JUnit-XML-out, Allure-zip-out) →
  `provider:exports.format`
- More import formats (TRX, xUnit, Cypress, Playwright JSON) →
  `provider:results.format` — the seam this change creates

STAY CORE — deliberate, per-case reasons:
- Auth methods (OIDC, LDAP): security-critical trust paths;
  config-driven like Grafana, not plugin-selectable (revisit only
  with a signing/trust story)
- Storage backends (fs, S3): infrastructure with error semantics
  that leak everywhere; S3 lands in add-serverless-deploy
- Verdict/resolution policies + gates: product identity, not
  extension surface
- URL remote-import FETCHING: SSRF-hardened core (the FORMAT of
  what's fetched already rides the format seam)
- Query/RSQL, report rendering (the parity oracle), the ingest
  pipeline, the plugin host itself: never
