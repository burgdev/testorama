# Serve the web UI separately

By default the web UI ships **embedded in the Go binary** — one
static binary serves dashboard, API and reports, and that remains the
recommended deployment. This page is the **opt-in** path for when you
want the UI on its own container lifecycle: an nginx image that serves
the built SPA and is configured **per environment at container start,
without a rebuild**.

It is also the map of the **deployment modes for browser auth** (same
origin / same-site split / cross-site) — read [that section](#deployment-modes-for-browser-auth)
before splitting anything, and the [user-content domain](#serve-user-content-from-a-separate-domain-saas)
section when you run a hosted multi-tenant instance.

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

## Deployment modes for browser auth

Browser sessions are a **host-only `__Host-session` httpOnly cookie**
(same-origin by default; no token in `localStorage` anymore). Which
mode you run in is decided by where the SPA is served from — and the
server helps at every step:

| Mode | Setup | What happens |
|---|---|---|
| **Same origin** (default, recommended) | nothing — embedded server or the `proxy` variant | the cookie just works; no CORS at all |
| **Same site, different hosts** | `TESTORAMA_UI_ORIGINS=https://ui.example.test` on the server | the server itself answers preflights and emits **credentialed CORS for exactly that origin** (never `*` — a wildcard entry refuses to start), and the same list admits the SPA's Origin on cookie-authenticated writes |
| **Cross site** | add `TESTORAMA_BEARER_MODE=1` **and** keep the origin in `TESTORAMA_UI_ORIGINS` | login returns the session token in the body; the SPA keeps it **in memory only** (a reload means logging in again) and the session idles out after 30 minutes |

Notes:

- **Same-site split needs no proxy CORS anymore.** The Testorama
  server emits the CORS headers itself from
  `TESTORAMA_UI_ORIGINS` — one setting drives both the credentialed
  CORS and the cookie-write Origin check. The old nginx CORS block is
  gone from `examples/config/ui-split/api-edge.conf` (it is a plain
  proxy now); if you still run one from an older setup, remove it —
  a proxy echoing origins the server does not know re-opens what the
  Origin check closes.
- **Cross-site without the opt-in fails honestly**: login answers
  `403 origin-not-allowed` naming both fixes (the allowlist for the
  same-site split, bearer mode for cross-site) instead of appearing
  to succeed with a session the browser will never send back.
- **The BFF alternative**: if you need cross-site *without* the
  re-login-on-reload trade-off, put a backend-for-frontend in front —
  serve the SPA and proxy `/api` from one origin (the `proxy`
  variant of this image, or any reverse proxy doing path-based
  routing). Same-origin cookies then apply and bearer mode is
  unnecessary. This is the documented shape for cross-site setups that
  cannot accept an in-memory token.
- **One-time logout**: the move from `localStorage` bearer tokens to
  cookie sessions logged every browser out once, at the upgrade —
  the old key is deleted on first load. Plan the announcement for
  your users when you deploy the upgrade.
- CLI, CI and MCP authentication is unchanged: PATs stay bearer
  tokens and never touch the cookie lane.

## Caching rules (both variants)

| Path | Header | Why |
|---|---|---|
| `/env.js` | `no-store` | runtime config must never be stale |
| `/index.html` | `no-cache` | asset names change per build |
| `/assets/*` | `immutable, 1y` | names are content-hashed |

## Serve user content from a separate domain (SaaS)

Hosted multi-tenant deployments can keep **user-content document
bytes off the app's site** — the `raw.githubusercontent.com` model.
Ingested HTML/SVG attachments and raw report files are attacker-
controllable: on the app's own registrable domain they would be
same-site with the app (cookie tossing onto the parent domain,
`SameSite` slips). A separate **registrable** domain makes that
content cross-site by construction.

The knob (default **off** — self-hosting keeps today's same-origin
serving, with the sandbox-CSP and `Content-Disposition` rules that
already landed):

```toml
[server]
user_content_domain = "usercontent.example.com"   # env: TESTORAMA_USER_CONTENT_DOMAIN
```

What it does when set:

- **Redirect seam.** The routes that serve document-capable bytes
  (HTML/XHTML/SVG — by declared type or file extension) answer with a
  `302` to a freshly minted **signed URL** on the content domain:
  `https://usercontent.example.com{path}?exp=…&sig=…`. Images, video,
  archives and synthesized report data stay same-origin — only
  attacker-controllable document bytes move (the scope law; moving
  the synthesized files would break the report viewer's fetch
  contract).
- **The signature** is an HMAC-SHA256 over
  *domain + method + path + expiry*, keyed by a subkey derived from
  the deployment's `auth.key_pepper`. URLs live **5 minutes**; every
  visit re-mints. A token is domain-bound (it verifies on no other
  host, and the application routes never consult `sig`/`exp` at
  all), method-bound (GET/HEAD only) and path-bound (a tampered
  path under a stolen signature is refused).
- **The content host serves no API and no cookies.** It resolves
  exactly two byte mounts — `/files/…` and the report-viewer
  attachment mounts — under the signature's authority; every other
  path answers the same 404. No session cookie is ever set or read
  there (a forged `Cookie` header authenticates nothing). The mint
  itself always happens behind the application's normal auth — a
  signed URL is a short-lived capability for a principal who could
  read the bytes anyway.
- **Wiring**: point the domain's DNS/TLS at the **same** Testorama
  process (a proxy vhost is the norm — see
  [TLS and reverse proxies](tls-reverse-proxy.md)); the server
  recognizes the host by its `Host` header. The shell CSPs admit the
  content origin (`img-src`/`connect-src`/`frame-src`) so the
  redirect stays usable in the UI. Set `auth.key_pepper`
  (`TESTORAMA_KEY_PEPPER`) so signatures survive restarts — an
  unset pepper means an ephemeral signing key (warned at boot; a
  5-minute worst-case window).
- **Validation at boot**: the value must be a bare lowercase
  registrable host (no scheme/port/path) that shares **no
  registrable domain** with the app — neither the `base_url` host
  nor inside `org_host_suffix`. A `usercontent.yourapp.io` beside an
  `*.yourapp.io` org suffix refuses to start, naming the setting:
  that host would be same-site with the app and the separation
  would be fiction.

The client-side sandbox remains the render boundary (HTML/SVG
attachments render in a sandboxed iframe regardless); the domain
separation is defense-in-depth for plugin and misconfiguration
cases — a document mis-served from the content host can never
execute against the application's origin.
