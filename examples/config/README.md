# config/ — the reference config and the wiring examples

The configuration corner of the [example gallery](../README.md):
everything here is *read*, not run.

- **`testorama.toml`** — the reference configuration: every knob the
  config schema ships, commented out and grouped by section, with the
  default and the env-var twin named on every line. Valid as shipped
  (all defaults); uncomment what you need. Validate your copy:

  ```sh
  testorama --config examples/config/testorama.toml doctor
  ```

  Docs: [Configure with testorama.toml](../../docs/how-to/configuration.md).

- **`ui-proxy/`** — the RECOMMENDED separate-UI deployment: one origin,
  the UI container reverse-proxies `/api`, the report mounts and
  `/files` to the server (`docker compose up --build` → UI on :8090).

- **`ui-split/`** — the split-UI variant: static UI origin + an
  api-edge nginx adding the CORS headers cross-origin calls need
  (origin allowlist in `api-edge.conf`).

Both wiring examples are config, not suites — they live here since
the gallery restructure. Their docs: [Serve the web UI
separately](../../docs/how-to/static-ui.md) and [TLS and reverse
proxies](../../docs/how-to/tls-reverse-proxy.md).
