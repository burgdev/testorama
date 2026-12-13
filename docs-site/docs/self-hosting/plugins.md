# Plugins (operating)

How to run the plugin host, register plugins, and mint their tokens,
the operator view. For writing a plugin, see
[Write a plugin](../developers/write-a-plugin.md); the wire format
reference is [generated](../reference/plugins.md).

## Enable the plugin host

Plugins are **off** until a `plugins.yaml` in the config dir enables
them (`TESTORAMA_CONFIG_DIR`, unset by default; for example `/etc/testorama`):

```yaml
enabled: true
dir: /var/lib/testorama/plugins   # absolute; one subdirectory per plugin
defaults:
  timeout: 5s                     # per hook call
  fail: fail-open                 # default transform fail policy
plugins:
  - id: testorama.hello
    enabled: true
    args: ["--verbose"]
    env: {FLAG: "1"}              # literals only; secret-shaped names refused
    timeout: 2s
    fail: fail-closed
    digest: sha256:…              # entrypoint pin (supply-chain)
```

The server discovers each plugin from `dir/<name>/plugin.yaml` on boot
and on config reload; a broken manifest is load-fatal. While the host
is off, every `/api/v1/plugins` route answers **503** with the reason;
ingest, queries, and uploads are untouched.

## The token pepper

Plugin registration tokens are stored as peppered digests. The pepper
resolves from `TESTORAMA_PLUGIN_PEPPER`, else a persisted settings
row, else it is generated once on first boot, so **plugin tokens
survive restarts**. If the pepper cannot be persisted (read-only DB),
the plugin system refuses to start entirely (loud log plus a
`plugins.off` alarm) rather than mint tokens that silently die on the
next restart. Two server processes racing first boot converge on one
pepper.

## Register a plugin and mint its token

Registration binds a plugin identity to one live `torp_` token, shown
exactly once:

```sh
curl -X POST https://testorama.example/api/v1/plugins \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{"id": "testorama.hello", "scopes": ["results:read"]}'
# → {"data":{"id":"testorama.hello","scopes":["results:read"],
#    "token":"torp_…store-me-now…",…}}
```

- **One live token per id.** Re-registering rotates: the previous
  token stops verifying immediately.
- Scopes follow the narrow grammar (`resource:action`, `read:*`, or
  `*`); god-scope wildcards are rejected at mint.
- Raw tokens are never stored, listed, or logged, only digests.
- With `dir` configured, the id must match the manifest's; a
  registered-but-not-loaded plugin reports state `unloaded`.

## Operate

| Route | What it does |
| --- | --- |
| `GET /api/v1/plugins` | status list: state, restarts, last error, health |
| `GET /api/v1/plugins/{id}/health` | live health probe |
| `POST /api/v1/plugins/{id}/disable` / `enable` | stop / re-arm the process |
| `POST /api/v1/plugins/{id}/token` | rotate (omitted scopes keep the grant) |
| `DELETE /api/v1/plugins/{id}/token` | revoke |
| `DELETE /api/v1/plugins/{id}` | unregister: revoke + disable |
| `POST /api/v1/plugins/verify` | resolve a `torp_` token to id + scopes |

Plugins are an admin resource: `plugins:write` for mutations, an
explicit `plugins:read` for status; the viewer wildcard `read:*`
deliberately does not unlock it (registration mints credentials).

- **Disabling mid-flight** stops the process; admitted batches settle
  per the plugin's fail policy (`fail-open`: logged and skipped;
  `fail-closed`: the batch is rejected 409, nothing indexed).
  Config-disabled plugins refuse API enable: edit the file and
  reload; the API never overrides the config file.
- **Health heartbeat** is off unless configured:
  `TESTORAMA_PLUGIN_HEARTBEAT=30s` probes every running plugin; probe
  timeouts count toward the circuit breaker.
- **Audit**: the full lifecycle (`plugin.discovered/loaded/started/
  crashed/timed_out/circuit_open/stopped`, registration and rotation
  rows) lands in the admin audit log; the recorded transform chain on
  each test run is exactly the chain that ran.
- **Config reload** rebuilds the whole generation, never edit a
  running plugin's config in place. Tokens and the pepper are
  reload-stable.
