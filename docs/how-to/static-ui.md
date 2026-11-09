# Serve the web UI separately

By default the web UI ships **embedded in the Go binary** — one
static binary serves dashboard, API and reports, and that remains the
recommended deployment. This page is the **opt-in** path for when you
want the UI on its own container lifecycle: an nginx image that serves
the built SPA and is configured **per environment at container start,
without a rebuild**.

Two variants, pick one:

| Variant | Origins | CORS | Config |
|---|---|---|---|
| `proxy` (recommended) | one — nginx serves the SPA and proxies the server planes | none | `TESTORAMA_UI_UPSTREAM` only |
| `static` | two — UI host and API host are different | required at the API edge | `TESTORAMA_API_URL` (+ optional `TESTORAMA_REPORT_URL`) |

## The image

```sh
docker build -f docker/Dockerfile.ui -t testorama-ui .
# or use the published image: ghcr.io/burgdev/testorama-ui (edge / vX.Y.Z / latest)
```

Multi-stage: `pnpm build` of `web/`, then the dist on `nginx:alpine`.
The nginx entrypoint hook (`docker/ui-init.sh`) runs before nginx
starts and does two things: installs the chosen variant's config, and
rewrites the runtime env template. Container variables:

| Variable | Default | Meaning |
|---|---|---|
| `TESTORAMA_UI_MODE` | `static` | `static` or `proxy` |
| `TESTORAMA_API_URL` | *(empty)* | `static` mode: absolute API base (`https://api.example.test`); empty = same-origin |
| `TESTORAMA_REPORT_URL` | = API URL | `static` mode: base of the report mounts when they live on their own origin |
| `TESTORAMA_UI_UPSTREAM` | `http://testorama:8080` | `proxy` mode: the Testorama server address |

Working setups for both variants are in `examples/config/ui-proxy/`
and `examples/config/ui-split/`.

## Proxy variant: one origin, nothing to configure

`TESTORAMA_UI_MODE=proxy` makes nginx serve the SPA *and* reverse-proxy
the server-owned planes — `/api/` (including the live event stream),
`/testruns/` (report and per-result viewer mounts) and `/files/`
(attachments) — to the server. That is the exact split the embedded
server uses internally, so the SPA runs same-origin with **no runtime
env values and no CORS**, uploads stream unbuffered, and SSE frames
flush as they arrive. If you front it with TLS, do it the standard way
([TLS and reverse proxies](tls-reverse-proxy.md)) and set
`TESTORAMA_TRUSTED_PROXIES` so client IPs survive the extra hop.

## Static variant: UI host ≠ API host

`static` mode serves only the SPA; the SPA learns the API origin at
runtime from `env.js`:

- The dist ships `web/public/env.js` verbatim — the bundler never
  processes it — and `index.html` loads it **before** the app bundle.
- The image entrypoint rewrites the `@@…@@` placeholders from
  `TESTORAMA_API_URL` / `TESTORAMA_REPORT_URL` at container start;
  unset variables become empty strings.
- **Empty means same-origin**: `apiBase()` / `reportBase()`
  (`web/src/lib/runtimeEnv.ts`) treat every value that is not an
  absolute `http(s)` base — empty string, an unrewritten placeholder,
  a typo — as same-origin, which is byte-for-byte the embedded
  behavior. The file is served `Cache-Control: no-store`, so a restart
  with new values is visible on the next visit; hashed assets are
  served immutable and the document revalidates.

Report links (`/testruns/{id}/report/…`) are prefixed with the same
runtime base — they open on the API origin, where the report viewer
lives.

## CORS and auth in split deployments — the honest posture

Read this before choosing `static`:

- **Auth is a bearer header, not cookies.** The SPA stores your API
  key in the UI origin's `localStorage` (Settings) and sends it as
  `Authorization: Bearer …` on every call, including the fetch-based
  SSE live stream. There are no cookie sessions, so no credentialed
  CORS and no ambient authority — but the API host must explicitly
  allow the header.
- **The Testorama server emits no CORS headers.** Cross-origin calls
  fail preflight against a bare server, by construction. Split mode
  therefore requires an API-edge reverse proxy that answers preflights
  and adds, for your exact UI origin (scheme+host+port — never `*`):
  `Access-Control-Allow-Origin`, `-Methods` (`GET, POST, PUT, PATCH,
  DELETE, OPTIONS`), `-Headers` (`Authorization, Content-Type,
  Last-Event-ID`), and `Vary: Origin`. A ready snippet ships in
  `examples/config/ui-split/api-edge.conf`.
- **Same-origin is the fix, not a workaround**, when any of this
  bites: the proxy variant (or fronting both containers with one
  proxy) makes the whole question disappear — that is why it is the
  recommended variant.
- **Known same-origin-relative gaps in split mode** (honest list):
  inline attachment opens and the compare view's direct fetches build
  URLs against the UI origin today, so they do not follow
  `TESTORAMA_API_URL`. The main flows — browsing testruns, live
  updates, result trees, report links — do. If you need full parity,
  use the proxy variant.

## Caching rules (both variants)

| Path | Header | Why |
|---|---|---|
| `/env.js` | `no-store` | runtime config must never be stale |
| `/index.html` | `no-cache` | asset names change per build |
| `/assets/*` | `immutable, 1y` | names are content-hashed |
