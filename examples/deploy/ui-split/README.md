# Split deployment: separate UI and API origins (openspec: add-static-ui)

The `ui` container runs in **static** mode — it serves only the SPA,
and `TESTORAMA_API_URL` is rewritten into `/env.js` at container start
(no rebuild per environment). The SPA then calls the API cross-origin,
which needs CORS: the Testorama server emits none, so the `api-edge`
nginx (see `api-edge.conf`) adds the allowlist headers in front of the
server.

```sh
docker compose up --build
# UI  → http://localhost:8090   (set your API key in Settings)
# API → http://localhost:8081
```

The UI origin `http://localhost:8090` is allowlisted in
`api-edge.conf` — replace it (and the token) for a real deployment.
Know the trade-offs before choosing split mode: cross-origin limits
are listed honestly in
[Serve the web UI separately](../../docs/how-to/static-ui.md) — when in
doubt, prefer the [proxy bundle](../ui-proxy/), which is same-origin
and needs none of this.
