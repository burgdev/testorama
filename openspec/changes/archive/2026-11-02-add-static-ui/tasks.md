# Tasks — add-static-ui

## 1. Runtime env (web)

- [x] 1.1 `web/public/env.js` `@@PLACEHOLDER@@` template, shipped verbatim (bundler never processes it), loaded by index.html before the app bundle
- [x] 1.2 `web/src/lib/runtimeEnv.ts` reader — fail-closed sanitizer (absolute http(s) only, trailing `/` stripped, everything else = same-origin), `apiBase()` / `reportBase()`
- [x] 1.3 API client + report/viewer links route through the runtime bases; empty env = embedded behavior, byte-for-byte

## 2. UI container image

- [x] 2.1 `docker/Dockerfile.ui` — multi-stage (pnpm build → nginx:1.28-alpine), pnpm pinned via corepack from `web/package.json` `packageManager` (single pin)
- [x] 2.2 `docker/Dockerfile.ui.dockerignore` — node-build context only; Go tree, tooling and caches excluded
- [x] 2.3 `docker/ui-init.sh` entrypoint hook — variant pick, env.js rewrite, `^https?://` fail-fast on the URL vars, `nginx -t` before start
- [x] 2.4 `docker/nginx-default.conf` — static variant: SPA-only serving, no-store env.js, split-mode CSP (`media-src`/API-origin `img-src`/`frame-ancestors`), `listen [::]:80`
- [x] 2.5 `docker/nginx-proxy.conf` — proxy variant: same-origin, `/api` `/testruns` `/files` upstream planes, unbuffered uploads + SSE, `listen [::]:80`
- [x] 2.6 build-time `nginx -t` ship-check of BOTH confs (Dockerfile final stage; proxy placeholder substituted with a stand-in for the check)

## 3. Split-mode docs & examples

- [x] 3.1 `docs/how-to/static-ui.md` — variants, container variables, CORS/auth posture, honest split-mode gap list, caching rules
- [x] 3.2 `docs/zensical.toml` nav entry
- [x] 3.3 `examples/deploy/ui-proxy/` — compose + README (recommended variant)
- [x] 3.4 `examples/deploy/ui-split/` — compose + README + `api-edge.conf` CORS edge snippet (origin allowlist, preflight answered at the edge with Methods/Headers, fail-closed for unknown origins), `listen [::]:80`

## 4. Review fixes (fix round)

- [x] 4.1 (review 1) `api-edge.conf` preflight now returns `Access-Control-Allow-Methods` + `Access-Control-Allow-Headers` (and on actual responses), gated on the same origin allowlist — conf and `docs/how-to/static-ui.md` agree exactly: `GET, POST, PUT, PATCH, DELETE, OPTIONS` / `Authorization, Content-Type, Last-Event-ID`. No tus headers: uploads are CLI-side, the SPA never uploads; docs promise none.
- [x] 4.2 (review 3) `docker/nginx-default.conf` CSP: `frame-ancestors 'self'` added; `media-src` + API-origin `img-src` widened the same way connect-src/frame-src were (video/image attachment previews in split mode); `default-src 'none'` base kept
- [x] 4.3 (ride-along 5) `Dockerfile.ui.dockerignore` excludes the Go tree, Python tooling and caches
- [x] 4.4 (ride-along 6) `Dockerfile.ui` uses `corepack enable` + the `packageManager` pin instead of a hardcoded pnpm version
- [x] 4.5 (ride-along 7) IPv6: `listen [::]:80` implemented in all served confs (choice: implemented rather than documented-around)
- [x] 4.6 (ride-along 8) `ui-init.sh` fails fast when `TESTORAMA_API_URL`/`TESTORAMA_REPORT_URL` are set but not absolute `http(s)` URLs (mirrors `normalizeBase`; static mode only — proxy mode ignores the values with a warning)

## 5. Open

- [ ] 5.1 (review 2 — steered to the web lane) `web/src/components/report/resultDoc.ts` builds same-origin URLs instead of going through `reportBase()`  <!-- deferred: web report wave (superseded path) -->
