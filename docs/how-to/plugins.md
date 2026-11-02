# Manage plugins

How to run Testorama's plugin host, register plugins, mint and rotate
their tokens, and operate the admin API. For the plugin-side wire format
(manifests, stdio JSON-RPC, hooks) see [Explaining
plugins](/explanation/plugins).

## Enable the plugin host

Plugins are **off** until a `plugins.yaml` in the config dir enables
them (`TESTORAMA_CONFIG_DIR`, default `/etc/testorama`):

```yaml
enabled: true
dir: /var/lib/testorama/plugins   # absolute; one subdirectory per plugin
defaults:
  timeout: 5s                      # per hook call
  fail: fail-open                  # default transform fail policy
plugins:
  - id: testorama.hello
    enabled: true
    args: ["--verbose"]
    env: {FLAG: "1"}               # literals only; secret-shaped names refused
    timeout: 2s
    fail: fail-closed
    digest: sha256:…               # entrypoint pin (supply-chain)
```

The server discovers each plugin from `dir/<name>/plugin.yaml` on boot
(and on [config reload](/how-to/configure-server)); a broken manifest is
load-fatal. While the host is off, every `/api/v1/plugins` route answers
**503** with the reason — nothing else changes (ingest, queries and
uploads are untouched; plugin transforms add zero overhead when off).

## The token pepper

Registration tokens are stored as `sha256(pepper||token)` digests. The
pepper resolves once per server boot, in this order:

1. `TESTORAMA_PLUGIN_PEPPER` (env always wins — spec 09 precedence)
2. the `plugins.token_pepper` settings row (secret-typed, write-only)
3. **generated once** on first boot and persisted to that settings row

The pepper is a hashing key, not a credential: its value is never
printed, logged, or rendered through the settings API. Because it
persists, **plugin tokens survive restarts** — a redeploy does not
invalidate them. If the pepper cannot be persisted (read-only DB), the
plugin subsystem refuses to start (loud log + `plugins.off` alarm)
rather than mint tokens that would silently die on the next restart.
That refusal is **total, never half-on**: while the plane is off, no
plugin process exists and no transform attaches, and every
`/api/v1/plugins` route answers 503 **carrying the reason** (an
empty-reason 503 is a bug). A [config reload](/how-to/configure-server)
retries the pepper: if the store has become writable (or the env
variable appeared), the plane comes fully on — the `plugins.off` alarm
is superseded by a `plugins.on` event, no restart needed; if resolution
still fails, the plane stays fully off and re-fires the alarm.

Two server processes sharing one database that race the first boot
**converge on one pepper**: the generated row is inserted
insert-if-absent and re-read, so the loser adopts the winner's value —
tokens minted by either process verify on both.

## Register a plugin and mint its token

Registration binds a plugin identity (`id` + `scopes`) to one live
`torp_` token. The token is shown **exactly once**, in the response:

```sh
curl -X POST https://testorama.example/api/v1/plugins \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{"id": "testorama.hello", "scopes": ["results:read"]}'
```

```json
{"data": {"id": "testorama.hello", "scopes": ["results:read"],
          "rotated": false, "issued_at": "2026-11-02T16:20:00Z",
          "token": "torp_…store-me-now…"}}
```

Rules (by design):

- **`id` is required.** It is the binding the token mints against; a
  body without it is rejected up front (with `dir` set, the id must
  match the manifest's).
- **One live token per id.** Re-registering **rotates**: the previous
  token stops verifying immediately.
- **Scopes follow the narrow grammar**: `resource:action`, `read:*`, or
  `*`. God-scope wildcards (`results:*`, `*:write`, `*:*`) are rejected
  at mint.
- The optional `dir` field validates a manifest directory (must be
  absolute and **inside** the configured plugin root; manifest loads,
  API version negotiates, entrypoint passes the digest/symlink gate).
  The API never starts a process — boot/reload does. A registered-but-
  not-loaded plugin reports state `unloaded`.
- Raw tokens are never stored, listed, or logged — only their peppered
  digests.

## Operate plugins

| Route | What it does |
| --- | --- |
| `GET /api/v1/plugins` | Status list: state, restarts, last error, dispatch pending/dropped, last health, digest pin, token binding — plus the plane-level `audit.dropped` counter (lifecycle audit rows the async bridge dropped because the writer lagged; observability, never correctness) |
| `GET /api/v1/plugins/{id}` | One plugin's status |
| `GET /api/v1/plugins/{id}/health` | Live `health.check` probe |
| `POST /api/v1/plugins/{id}/disable` | Stop the process (operator disable) |
| `POST /api/v1/plugins/{id}/enable` | Re-arm a disabled plugin |
| `POST /api/v1/plugins/{id}/token` | Rotate the token (omitted scopes keep the grant) |
| `DELETE /api/v1/plugins/{id}/token` | Revoke the token |
| `DELETE /api/v1/plugins/{id}` | Unregister: revoke token + disable process |
| `POST /api/v1/plugins/verify` | Resolve a `torp_` token to id + scopes |

**Scopes**: plugins are an *admin* resource in the auth role table —
`plugins:write` for mutations, an explicit `plugins:read` key for the
status surface. The viewer wildcard `read:*` deliberately does **not**
unlock it (registration mints credentials, exactly like the keys
surface). Wrong-scope callers get 403 naming the missing scope.

### Disabling mid-flight

Disabling a plugin stops its process; transform batches already admitted
settle per the plugin's **fail policy** (`fail-open`: logged +
`transform_skipped` flag; `fail-closed`: the batch is rejected 409,
nothing indexed). New batches simply carry a shorter chain — a disabled
plugin exposes no hooks. Config-disabled plugins (`enabled: false` in
`plugins.yaml`) refuse API enable: edit the file and reload; the API
never overrides the config file.

### Health heartbeat

The periodic `health.check` fan-out is **off unless configured**. Set the
cadence with `TESTORAMA_PLUGIN_HEARTBEAT=30s` (env) or the
`plugins.heartbeat_interval` settings row (a Go duration or plain
seconds; applied at boot). Each tick probes every running plugin: the
latest view lands on the plugin's status and one `plugin.heartbeat`
audit row is written per probe. Probe timeouts count toward the circuit
breaker — a plugin that only hangs on health checks still trips it.

## Where things surface

- **Audit trail** (`GET /api/v1/admin/audit`): the full lifecycle —
  `plugin.discovered/loaded/started/crashed/timed_out/circuit_open/
  stopped/api_disabled/api_enabled/heartbeat` — plus the admin rows
  (`plugin.register`, `plugin.rotate`, `plugin.token.rotate/revoke`,
  `plugin.unregister`, `plugin.disable/enable`).
- **Ingest**: transform plugins run in the batch chain after the
  declared transforms; the recorded `transform_chain` on the testRun is
  exactly the chain that ran (a late-joining plugin appears from the
  next batch on).
- **Config reload**: changing `plugins.yaml` rebuilds the whole
  generation (host + dispatcher) — never edit a running plugin's config
  in place. Tokens and the pepper are reload-stable; a reload that finds
  the pepper unresolved retries it (see above).
- **Server shutdown**: when the server's background-loops context ends,
  the plane tears down in order (ingest source detached → dispatcher
  drained → host stopped → processes reaped) and the lifecycle-audit
  bridge performs a bounded final drain — teardown rows are written
  before the process exits.
