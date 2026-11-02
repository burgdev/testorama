# Plugins

How Testorama extends without forking: plugins are separate processes that
speak a small JSON-RPC protocol over stdio, discovered from a configured
directory. This is the plain-language companion to spec
[07](specs/07-plugins.md) (hook taxonomy, lanes, security model); the
openspec change `add-plugin-system` tracks the build. A complete,
dependency-free reference implementation lives at
[examples/plugins/hello](https://github.com/burgdev/testorama/blob/main/examples/plugins/hello/README.md) — if this
page and that file ever disagree, the code wins and this page is a bug.

Status: **the plugin core ships in this repo (manifest discovery,
version negotiation, lifecycle, transforms, import-format registration,
issue prefill, request events). Server wiring — event webhook delivery,
ingest-pipeline activation, the registration API — follows in slice 2 of
the change.** Until then, plugins can be loaded and called, but nothing
in the request path calls them yet.

## The model in one paragraph

A plugin is a directory under your plugins dir containing a `plugin.yaml`
manifest and an executable. The host scans the dir, validates manifests,
refuses anything whose declared version range doesn't include the host's
plugin API (naming both sides), then starts each entrypoint as a
subprocess with a **clean environment** and performs a small handshake.
From then on the host calls the hooks the manifest declares; the plugin
answers over stdout. Crashes restart with backoff until a circuit
breaker disables the plugin — a broken plugin never takes the host down,
and a disabled plugin never blocks a test run (its hooks stop firing or
fail per the declared policy).

## The manifest

```yaml
# <plugins-dir>/<something>/plugin.yaml
id: testorama.hello        # unique per install; reverse-DNS optional
name: Hello plugin
description: Adds one label to every result.
version: 1.0.0             # the plugin's own semver
api: ">=1.0.0 <2.0.0"      # host plugin-API versions this plugin supports
entrypoint: ./hello        # executable inside the plugin dir
capabilities: [transform, import-format, issue-template, request-event]
transforms:
  - hook: transform_results
    fail: fail-open        # or fail-closed
scopes: []                 # Testorama API scopes needed (slice 2 tokens)
```

Rules that matter:

- **`api` is the compatibility gate.** The host's current plugin API is
  `1.0.0` (supported range `>=1.0.0 <2.0.0`). If your range excludes it,
  the host refuses the plugin at load with an error naming your declared
  range and the host's version — upgrade the plugin or the host, no
  guesswork. During the handshake the plugin must *echo* the API version
  the host sent; a plugin reporting a different version is refused the
  same way.
- **`entrypoint` is `./`-relative and stays inside the plugin dir** — no
  absolute paths, no `..`.
- **`capabilities` is a closed vocabulary** (`transform`,
  `import-format`, `issue-template`, `request-event`, `events`) and the
  running process must report exactly what the manifest declares — a
  manifest/process mismatch is refused.
- **`fail`** declares what happens to an ingest batch when your
  transform errors or times out: `fail-open` passes results through
  (flagged `transform_skipped`), `fail-closed` rejects the whole batch.

## The wire protocol (for non-Go authors)

JSON-RPC 2.0 over the plugin's **stdin/stdout**, one JSON message per
line, UTF-8. stderr is captured for diagnostics (it lands in host logs
and error messages) but is never protocol. Max message size: 64 MiB.
Your process must:

1. Read lines from stdin forever; each line is a request
   `{"jsonrpc":"2.0","id":1,"method":"…","params":{…}}` or a
   notification (no `id`).
2. Reply with exactly one line per request:
   `{"jsonrpc":"2.0","id":1,"result":{…}}` or
   `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"…"}}`.
3. Respond to `initialize`, then run until you receive the `shutdown`
   notification — then exit 0 promptly (the host force-kills after ~3 s).

### Handshake

```json
→ {"jsonrpc":"2.0","id":1,"method":"initialize","params":{
     "host":{"name":"testorama","version":"…"},
     "api":"1.0.0",
     "capabilities":["transform","import-format","issue-template","request-event"]}}
← {"jsonrpc":"2.0","id":1,"result":{
     "plugin":{"id":"testorama.hello","name":"Hello plugin","version":"1.0.0"},
     "api":"1.0.0",
     "capabilities":["transform","import-format","issue-template","request-event"]}}
→ {"jsonrpc":"2.0","method":"initialized","params":{}}
```

Your `id` must match the manifest, your `api` must echo the host's, and
your `capabilities` must equal the manifest's. Any mismatch is a
refusal with an error that says what differs.

### Methods the host calls

| Method | When | `params` → `result` |
|---|---|---|
| `health.check` | on demand (status page) | `{}` → `{"status":"ok"}` (`degraded` + `detail` allowed) |
| `transform.apply` | ingest, per batch | `{"results":[…]}` → `{"results":[…]}` — **same length, full batch back** |
| `importFormats.list` | once at start | `{}` → `{"formats":[{"id":"hello.fmt","name":"…"}]}` |
| `issueTemplate.prefill` | creating an issue about a result | `{"project","testrun_ref","result"}` → `{"title","body","labels"}` |
| `requestEvent.handle` | triage mutations in flight | `{"type","actor","project","subject","op","payload","occurred_at"}` → `{"action","mutations","reason"}` |

Transforms may add labels/properties to results; they may not add,
drop, or re-identify them (stable keys are host territory — determinism
before trust). Request-event responses are **advice**: return
`"action":"allow"`, `"deny"` (with `reason`) or `"suggest"` with
`mutations` (`label.add`, `label.remove`, `status.set`,
`defect.suggest`); the caller applies them through the recorded
pipeline.

The only plugin→host message is the `log` notification
(`{"method":"log","params":{"level":"warn","message":"…"}}`) — forwarded
to host logs under your plugin id. Plugin→host *requests* don't exist
in v1 (no callbacks).

### Environment (secrets policy)

Your process starts with a **clean environment** — nothing inherited
from the host. You receive:

```text
TESTORAMA_PLUGIN_ID=testorama.hello
TESTORAMA_PLUGIN_API=1.0.0
TESTORAMA_PLUGIN_DIR=/var/lib/testorama/plugins/hello
```

plus any literal `env:` entries configured for you in `plugins.yaml`.
Names that look like secrets (`token`, `secret`, `password`, `pepper`,
`credential`) are refused at config-validation time — plugins never see
server secrets; server-held credentials for a plugin's own outbound use
arrive with slice 2's scoped tokens. Budgets are host-enforced: every
call has a timeout (default 5 s), the handshake 10 s.

There is **no `PATH`** in that clean environment (nothing is
inherited), so `#!/usr/bin/env bash`-style shebangs cannot exec — `env`
has nothing to look the interpreter up in. Script plugins must use
absolute interpreter shebangs (`#!/bin/bash`, `#!/usr/bin/python3`,
`#!/usr/local/bin/node`), reference any binaries they call by absolute
path, and be executable (`chmod +x`).

## Lifecycle and failure behavior

```text
discovered → loaded → starting → running ⇄ restarting → stopped
                                  │
                                  └─ refused / 3 consecutive failures
                                     → disabled (circuit breaker)
```

| What happens | What the host does |
|---|---|
| Process crashes | pending calls fail; restart after backoff (250 ms doubling, cap 2 s); after 3 consecutive failures → `disabled` |
| Hook call times out | caller gets a `TimeoutError`; 3 consecutive timeouts → `disabled` |
| Version mismatch (manifest or handshake) | refused permanently — no retry loop — error names plugin and host versions |
| Pinned digest mismatch | refused permanently (see below) |
| Non-JSON stdout | framing is unrecoverable: process killed, treated as a crash |
| Host shuts down | `shutdown` notification, 3 s grace, then kill |

A plugin that ran stably for 30 s starts a fresh failure streak. A
`disabled` plugin stays disabled until the host reloads (config change
or restart) — auto-re-enable would fight the breaker's whole point.

Every transition is audited (`plugin.discovered`, `plugin.loaded`,
`plugin.rejected`, `plugin.started`, `plugin.restarted`,
`plugin.crashed`, `plugin.timed_out`, `plugin.circuit_open`,
`plugin.stopped`) — the audit sink wiring ships with slice 2.

## Configuring (`plugins.yaml`)

In the [config dir](specs/09-config-ops.md):

```yaml
enabled: true
dir: /var/lib/testorama/plugins
defaults:
  timeout: 5s        # per hook call
  fail: fail-open    # default policy (manifest can override)
plugins:
  - id: testorama.hello
    enabled: true
    args: ["--verbose"]        # extra argv for the entrypoint
    env: {FLAG: "on"}          # literal env; secret-shaped names refused
    timeout: 2s                # per-plugin call budget
    fail: fail-closed          # per-plugin policy
    digest: sha256:…           # pin the entrypoint binary (recommended)
```

Validation is strict: unknown keys, relative `dir`, bad durations,
duplicate ids, malformed digests and secret-shaped env names are all
load-fatal with a `plugins.yaml:`-prefixed error — a rejected reload
keeps the last-good snapshot. A `plugins:` entry for an id with no
matching plugin directory is logged (stale config shouldn't brick the
host). Overrides for per-plugin values resolve
**config > manifest > defaults**.

To pin a plugin's binary, hash the entrypoint:

```sh
sha256sum /var/lib/testorama/plugins/hello/hello
```

and put `sha256:<that hex>` in `digest`. The pin is checked at load and
at every (re)start.

## What's deliberately not here (yet)

Slice 2 of the change wires the host into the server: event webhook
delivery with retries/DLQ, transform activation in the ingest pipeline
(budget, async worker), the HTTP registration API with rotating scoped
tokens, schedules, render hooks, UI mounts, and periodic health
heartbeats. WASM and in-process lanes stay as documented stubs (spec 07
lists the lane contracts). Nothing in this page's protocol is expected
to break when they land — the wire contract is versioned by `api`.
