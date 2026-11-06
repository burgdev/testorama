# Add plugin platform v1: public surface, format + analytics providers, junit migration

## Why

User rulings (2026-11-06, verbatim intent):

1. **The core is Allure-style. Other formats are plugins that convert
   to Allure** — open-test-reporting AND JUnit XML (both move out of
   core; Allure results stay native).
2. **A plugin is not allowed to use any internal signals — if it
   needs something, we make it public.** Others may write plugins in
   another programming language.
3. **Analytics is also a plugin** (providers only; core keeps config,
   injection point, proxy endpoints, the SPA shim, hard-wired Sentry).
4. **Plugin interfaces must be documented properly — auto-generated
   wherever possible.**
5. **Version compatibility:** the plugin protocol follows the API
   versioning law, adapted to what the platform already has.

Amended after the sonnet architecture review (REVISE → these edits).

## What changes

### 1. Protocol extensions: format conversion (control/data plane split)

Extends the EXISTING `import-format` capability (never a parallel one):

- `format.describe` → id, display name, detection hints, priority
- `format.detect(path)` → verdict + confidence. BOUNDED: size and
  time caps (the plugin reads the file the host points at).
- `format.convert(path, scratchDir)` → SMALL JSON result (counts,
  warnings, checksums). The DATA rides the filesystem: the plugin
  writes a NATIVE allure-results directory into the host-created
  scratch dir; the host ingests it through the existing
  Emitter/batch pipeline (bounded, resumable, idempotent). v1
  assumes a shared filesystem; a future remote plugin may point at
  an object-store URL (still claim check).

**Operational rules (review round 1):**
- Per-method timeouts: `format.convert` gets a large budget (not
  DefaultCallTimeout — a slow healthy convert must not trip the hang
  breaker and disable the plugin). An optional plugin→host
  `progress` notification resets the deadline; a host→plugin
  `cancel` notification aborts.
- Plugin-down behavior: a format whose plugin is disabled/crashed
  fails with a DISTINCT error (503, "format plugin X unavailable") —
  never a generic 422 unknown-format, never fallthrough to another
  format, and detection never silently skips a down plugin.
- scratchDir is per-call, host-created, host-cleaned. The host
  validates the output layout and enforces size + file-count caps,
  rejects symlinks, and schema-validates result JSON. Attachment
  path-safety stays host-side (existing law).

### 1c. Capability grammar (role + resource)

Every capability is `role:resource[.qualifier]`; resources come from
ONE generated registry. Roles are defined by DELIVERY SEMANTICS:

- `provider:*` — host-initiated request/response that supplies a
  capability: `provider:results.format` (junit, OTR),
  `provider:defects.template` (advisory issue templates — the
  existing issueTemplate.prefill), `provider:analytics.collector`
- `hook:*` — in-line, can alter OR VETO the pipeline, carries a fail
  policy: `hook:results.transform` (ingest batches),
  `hook:requests.gate` (the existing request-event allow/deny/suggest)
- `observer:*` — fire-and-forget with an ack: `observer:events`
  (topics stay `resource.event`: testrun.finished, defect.created, …)

SCOPE GUARD (review round 1): this change ships the grammar + the
generated registry only. Token scopes and event topics are NOT
rewritten to reference the registry now (that lands with org
activation — else this becomes a token-scope migration). Bare names
alias for TWO protocol minors (matching the deprecation law).
Manifest stays strict (KnownFields, as today); a NEW manifest key
therefore ships with a min-protocol gate so older hosts reject
cleanly. Manifest `scopes` validation tightens from shape-only to
registry-checked (tokenstore exists now).

### 1d. Directional contract (unchanged in v1)

Host→plugin carries requests + notifications; plugin→host carries
responses + only the `log` notification (plus the new `progress`).
Plugin→host REQUESTS (the scoped API client) are the named slice-2
extension — several candidacy moves below are BLOCKED on it.

### 2. First-party reference plugins (external processes, public surface only)

- `plugins/junit/` (migrated from internal/importfmt) and
  `plugins/otr/` ship in the dist as protocol-speaking processes.
  Cost is paid at server start (supervised, long-lived, backoff
  ladder) — not per ingest. The conformance suite guards against
  drift; no compiled-in tier (two trust tiers = a second code path).
- **Startup**: a missing/broken BUNDLED plugin fails loudly at
  startup (junit/OTR are required functionality). Dist bundling
  covers all platforms (Windows/macOS included).
- **`testo` CLI DECIDED**: the CLI spawns the same plugins over the
  same protocol — NO frozen converter copy in the CLI (that would be
  a quiet trust-tier violation).

### 3. Analytics migration

The analytics lane's providers target `provider:analytics.collector`.
**The host owns the security surface (review round 1)**: CSP origins,
the egress allowlist, and the proxy endpoints. `analytics.describe`
PROPOSES script tag + origins; the host validates origins against an
OPERATOR ALLOWLIST before extending CSP — a plugin can never widen
the CSP by itself.

### 5. Version compatibility law (uses what exists — review round 1)

- NO new `protocolVersion` field: the EXISTING handshake `api` field
  is extended. New rule: the plugin returns the version it will
  speak, within both ranges; the host picks the highest common
  version. `InitializeParams` gains a host-range field (a plugin can
  finally see what the host supports).
- Strictness split: the WIRE ignores unknown fields both ways;
  the MANIFEST stays strict (KnownFields) — new manifest keys carry
  a min-protocol gate. The host tolerates unknown capabilities
  declared in the HANDSHAKE (warning), rejects unknown ones in the
  manifest (as today).
- Deprecation: "two minor releases" means PROTOCOL minors.
- Compat gate runs BOTH directions: previous-minor plugin fixtures
  against the current host, AND previous-minor host requests against
  the current plugins (via the non-Go example).

### 7. Reconciliation with the existing platform

- `importFormats.list` (id/name only, host-side plumbing owned by
  remote-import): DEPRECATED on the standard schedule; a core
  adapter keeps serving it one cycle; `format.describe` replaces it.
- Detection order: Allure results first (core), then plugins by
  declared priority; equal priority → plugin id order. When several
  plugins claim a file: highest confidence wins; a confidence TIE is
  an error — never silent first-wins.
- Naming: manifest `id` is dotted reverse-DNS; capability grammar is
  dotted after the colon. Unrelated namespaces — the parser must not
  confuse them (examples show both).

## Design vocabulary (named patterns — every clause is a term of art)

*"Testorama's plugin system is a ports-and-adapters architecture over
an MCP-style stdio control plane, with a claim-check data plane and a
single resource registry governing capabilities, events, and scopes."*

| Decision | The named pattern |
|---|---|
| Small request/response wire; bulk data never on it | Control plane / data plane separation (SDN; Kubernetes' API-server/kubelet). The 64 MiB cap enforces it. |
| Plugin writes scratch-dir artifacts; host ingests via its pipeline | Claim Check (EIP). Same reliability family as our event outbox. |
| Provider/hook/observer interfaces host-defined, plugins implement | Ports and adapters (hexagonal). Zero-internal-imports = the dependency rule. |
| JSON-RPC over stdio, host spawns, handshake + capability negotiation | The LSP/MCP server model. |
| One resource registry feeding capabilities (scopes/topics later) | Capability grammar over a resource registry (K8s RBAC move). |
| Instance-global installs + per-org activation filters | Grafana server-plugin trust model + policy-based enablement. |

Org scoping: instance-global installs in v1; when orgs land, per-org
ACTIVATION enforced by the host at dispatch AND event routing (an
inactive format plugin is not even consulted for that org's uploads);
plugin processes stay global; credentials stay instance-global —
per-org needs pass per-call config (e.g. site id in
`analytics.forwardEvent`), never per-org process credentials.

## Plugin candidacy map (review round 1, amended)

MOVE — riding this platform:
- Notification channels → `observer:events` consumers (the email
  plugin is the existing precedent); richer channels (slack, teams)
  as plugin processes
- `provider:defects.tracker` (create/link/sync: GitHub, Jira, GL) —
  BLOCKED on slice-2 plugin→host requests; separate from the
  advisory `provider:defects.template` (which exists today);
  internal/tracker stays core until the capability lands
- Export formats (`provider:exports.format`: XLSX, JUnit-out,
  Allure-zip-out) — also BLOCKED on slice-2 (exports READ data)
- More import formats → `provider:results.format` (TRX, xUnit,
  Cypress, Playwright JSON)

STAY CORE — deliberate:
- Auth methods (OIDC, LDAP): trust paths, config-driven like
  Grafana. BUT a claims/group-mapping hook (OIDC groups → roles) is
  a plausible future `hook` — mapping, not authentication.
- Storage backends (fs, S3 in add-serverless-deploy): error
  semantics leak; infrastructure.
- Verdict/resolution policies, gates: product identity.
- URL remote-import FETCHING: SSRF-hardened core; the FORMAT of
  what's fetched already rides the seam.

NEVER: query/RSQL, report rendering (parity oracle), the ingest
pipeline, the plugin host.

## Zone

internal/plugin/ (protocol + capability extensions + drift tests),
plugins/junit/, plugins/otr/, schemas/ + docs generation wiring,
docs/how-to/plugins.md rewrite + docs/reference/plugin-protocol.md,
internal/importfmt/ (junit extraction + detection-order seam),
internal/ingest (plugin format discovery). Analytics providers
coordinate with the analytics lane.

## Out of scope

- Webhook/notification provider plugins (future capability)
- UI plugins (`add-ui-plugins`: sandboxed iframe + postMessage +
  scoped token — never raw bundle injection)
- Upload-based install (zip → verify → operator dir → register;
  admin + config-gated, default off — v1 keeps D-S1.6)
- A plugin SDK in other languages (the non-Go example proves the
  wire; community SDKs may follow)
- Moving Allure-results ingest out of core
