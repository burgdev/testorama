# config/ — the deploy wiring examples

The server-wiring corner of the [example gallery](../README.md):
everything here is *read*, not run.

- **`ui-proxy/`** — the RECOMMENDED separate-UI deployment: one origin,
  the UI container reverse-proxies `/api`, the report mounts and
  `/files` to the server (`docker compose up --build` → UI on :8090).

- **`ui-split/`** — the split-UI variant: static UI origin + an
  api-edge nginx adding the CORS headers cross-origin calls need
  (origin allowlist in `api-edge.conf`).

Both are deploy wiring, not suites and not the demo — they live here
while the demo app (its test suites and its reference
`testorama.toml`) lives in [`examples/demo/`](../demo/). Their docs:
[Serve the web UI
separately](../../docs/how-to/static-ui.md) and [TLS and reverse
proxies](../../docs/how-to/tls-reverse-proxy.md).
