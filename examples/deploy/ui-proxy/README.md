# Serve the UI separately: proxy bundle (openspec: add-static-ui)

One origin for everything — the RECOMMENDED separate-UI deployment.
The `ui` container serves the SPA and reverse-proxies `/api`, the
`/testruns` report mounts and `/files` attachments to the server, so
the SPA runs same-origin exactly like the embedded default: no
`env.js` values, no CORS, no extra configuration beyond the upstream.

```sh
docker compose up --build
# UI  → http://localhost:8090
```

The example uses a single-admin token — change it before anything
real. For auth modes, TLS and `base_url`, see
[Configure the server](../../docs/how-to/configure-server.md) and
[TLS and reverse proxies](../../docs/how-to/tls-reverse-proxy.md).
