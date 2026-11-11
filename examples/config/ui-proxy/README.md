# Serve the UI separately: proxy bundle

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
[Configuration](../../docs/self-hosting/configuration.md) and
[Reverse proxies](../../docs/self-hosting/reverse-proxy.md).
