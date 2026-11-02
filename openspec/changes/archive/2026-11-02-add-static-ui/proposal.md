# Static web UI — nginx image + runtime env.js (split deployment)

## Why

The SPA ships embedded in the Go binary (go:embed) — perfect for the
single-binary default. But deployments that want the UI at the edge
(CDN/static host, nginx in front, separate UI lifecycle) currently
can't: the dist assumes same-origin API and has no runtime
configuration. Adopt the proven wodore pattern (wodore-frontend-quasar):
ONE dist artifact, `@@PLACEHOLDER@@` env.js rewritten at container
start, `Cache-Control: no-store` — configured per deployment without
rebuilding.

## What Changes

- **Runtime env (web)**: `web/public/env.js` ships
  `window.__TESTORAMA_RUNTIME_ENV__ = { apiUrl, reportBase, spaBase }`
  with `@@TESTORAMA_*@@` placeholders; index.html loads it before the
  bundle (not build-processed). `web/src/lib/runtimeEnv.ts` reads it —
  EMPTY values mean same-origin (the embedded mode is unchanged by
  construction). The API client routes through `apiBase()`; report
  viewer links/mounts through `reportBase()`.
- **UI Docker image**: multi-stage `Dockerfile` (pnpm build →
  nginx:alpine + a tiny `replace_vars` + `docker/entrypoint.sh` that
  rewrites env.js from container env at startup). nginx: SPA fallback
  for client routes, `env.js` served `no-store`, hashed assets
  immutable. `docker/nginx-*.conf` variants:
  - `default`: pure static + env.js (UI origin ≠ API origin)
  - `proxy`: proxies `/api` and the report mounts to the server —
    same-origin, needs NO env config at all
- **Server CORS (split mode)**: `http.cors_origins` config (default
  empty = no CORS headers) enabling the cross-origin UI; scoped
  preflight + headers, credentials only for the API key header.
- **Release**: ghcr gains `testorama-ui`; the dist also uploads as a
  run artifact; BUILD:docker labels cover it; deploy docs explain
  embedded (default) vs split.

## Capabilities

| Capability | Effect |
|---|---|
| Split deployment | UI at the edge, API anywhere, one dist artifact |
| Runtime config | env.js placeholders rewritten at container start |
| Proxy variant | same-origin nginx bundle — zero SPA config needed |
| Embedded unchanged | empty env = today's behavior, byte-for-byte |

Pattern credit: wodore-frontend-quasar (public/env.js + replace_vars +
no-store), adapted for Testorama's apiBase/reportBase split.
