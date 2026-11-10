# Split deployment: separate UI and API origins (openspec: add-static-ui)

The `ui` container runs in **static** mode — it serves only the SPA,
and `TESTORAMA_API_URL` is rewritten into `/env.js` at container start
(no rebuild per environment). The SPA then calls the API cross-origin,
and the browser session is the host-only `__Host-session` cookie:
the Testorama server itself emits the credentialed CORS (and runs the
cookie-Origin check) from the UI-origin allowlist — set
`TESTORAMA_UI_ORIGINS=http://localhost:8090` on the **server** and the
`api-edge` nginx (see `api-edge.conf`) is a plain TLS-terminating
reverse proxy with no CORS block to keep in sync.

```sh
docker compose up --build
# UI  → http://localhost:8090   (set your API key in Settings)
# API → http://localhost:8081
```

The UI origin `http://localhost:8090` goes into the server's
`TESTORAMA_UI_ORIGINS` (the compose file wires it) — replace it (and
the token) for a real deployment.
Know the trade-offs before choosing split mode: cross-origin limits
are listed honestly in
[Serve the web UI separately](../../docs/how-to/static-ui.md) — when in
doubt, prefer the [proxy bundle](../ui-proxy/), which is same-origin
and needs none of this.
