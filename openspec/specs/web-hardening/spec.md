# web-hardening Specification

## Purpose
TBD - created by archiving change add-security-gates. Update Purpose after archive.

## Requirements

### Requirement: Ingested content is untrusted
Everything that comes from uploads and imports SHALL be rendered as
text and never as HTML or script: test names, parameters, labels,
messages, traces, logs, step titles, links and attachment names.
Attachments whose type is HTML or SVG SHALL only be shown in a
sandboxed iframe (`sandbox` with no `allow-scripts`/`allow-same-origin`)
or as a download with `Content-Disposition: attachment`. They SHALL
never be inlined into the SPA's DOM. A Playwright e2e test SHALL ingest
a fixture full of XSS payloads (script tags, event-handler attributes,
`javascript:` URLs, SVG with script, Markdown/HTML injection in every
text field) and assert that no payload runs and no `dialog`/console
marker fires on the testrun, report, results tree, case detail,
compare and attachment views.

#### Scenario: Script in a test name
- **WHEN** a result named `<img src=x onerror=alert(1)>` is ingested and
  viewed
- **THEN** the name shows as literal text and no script runs

#### Scenario: HTML attachment
- **WHEN** a user opens an HTML attachment containing `<script>`
- **THEN** it renders in a sandboxed frame with scripts disabled, or
  downloads

### Requirement: Safe URLs in links
The SPA SHALL only render links whose scheme is allowed. Every `href`/`src` built from data (link templates, tracker links,
result links, issue URLs, attachment URLs) SHALL go through one shared
helper. The helper SHALL allow only `http:`, `https:`, `mailto:`, the
SPA's own relative paths and `blob:` URLs the SPA created itself. Any
other scheme (`javascript:`, `data:`, `vbscript:`) SHALL be rendered
as plain text. A repo Semgrep/eslint rule SHALL flag a `:href` or
`:src` binding that doesn't use the helper. This is a second layer on
top of the server-side check in the link-templates spec.

#### Scenario: javascript: link reaches the browser
- **WHEN** an API response contains a link URL `javascript:alert(document.cookie)`
  (for example from older stored data)
- **THEN** the SPA shows it as text, not as a clickable link

### Requirement: No open redirects
The post-login `next` parameter and every other redirect target SHALL
be accepted only when it is a same-origin relative path (it starts with
a single `/`, not `//` or `/\`). Anything else falls back to the
landing page.

#### Scenario: External next
- **WHEN** login completes with `?next=//evil.example/`
- **THEN** the user lands on the default page

### Requirement: Cookie sessions for the browser
Browser sessions SHALL use a cookie instead of a token in
`localStorage`. The cookie is `__Host-session`, `HttpOnly`, `Secure`,
`SameSite=Lax`, `Path=/`, and it SHALL have no `Domain` attribute, so
it belongs to exactly one host. The SPA SHALL NOT store a session
token in `localStorage`, `sessionStorage` or any other script-readable
place. On upgrade, an existing `localStorage` key is removed.

Personal access tokens stay bearer tokens for the CLI, CI, MCP and API
clients, unchanged. A request carrying an `Authorization` header is
authenticated by that header and not by the cookie.

#### Scenario: Script cannot read the session
- **WHEN** a user logs in through the SPA
- **THEN** the session is in an `HttpOnly` cookie, and
  `document.cookie`, `localStorage` and `sessionStorage` contain no
  session token

#### Scenario: Logout
- **WHEN** the user logs out
- **THEN** the server deletes the session row and clears the cookie

### Requirement: Origin check on cookie-authenticated writes
The server SHALL check `Origin` on cookie-authenticated writes. Every state-changing request (POST, PUT, PATCH, DELETE) authenticated
by the session cookie SHALL be rejected with 403 unless its `Origin`
header exactly matches the serving host, or an entry in the configured
UI-origin allowlist (scheme + host + port). A missing `Origin` is
rejected as well. `SameSite` alone SHALL NOT be relied on, because all
subdomains of one registrable domain (for example
`{org}.testorama.io`) are the same site.

#### Scenario: Request from another org's subdomain
- **WHEN** a page on `evil.testorama.io` sends a credentialed POST to
  `acme.testorama.io/api/...`
- **THEN** the API responds 403 and nothing changes

#### Scenario: Suffix lookalike refused
- **WHEN** the serving host is `example.com` and a cookie-authenticated
  write carries `Origin: https://evil.example.com` or
  `https://notexample.com` (hosts that merely END with the serving host)
- **THEN** the API responds 403 — the host compare is exact after the
  case and trailing-dot fold (`https://example.com.` still matches),
  never a suffix match; `null`, userinfo-bearing
  (`https://example.com@evil.com`) and malformed origins never pass

#### Scenario: Same-origin write
- **WHEN** the SPA served from `acme.testorama.io` sends a POST to its
  own `/api`
- **THEN** the Origin check passes

### Requirement: Deployment modes for browser auth
Browser auth SHALL support these deployment modes:
- **Same origin** (embedded server, `ui-proxy` bundle, SaaS where each
  org host serves both the UI and `/api`): cookie sessions with no
  CORS. This SHALL be the default and the documented recommendation.
- **Same site, different hosts** (for example `cloud.example.com` UI +
  `api.example.com` API): cookie sessions with credentialed CORS. The
  server itself SHALL emit the CORS headers from the same UI-origin
  allowlist the Origin check uses: `Access-Control-Allow-Origin` with
  the exact matching origin (never `*`, never an unchecked echo),
  `Access-Control-Allow-Credentials: true` and `Vary: Origin`. The SPA
  sends `credentials: 'include'`.
- **Cross site** (UI and API on different registrable domains): the
  cookie would be a third-party cookie that browsers block. This mode
  SHALL require an explicit opt-in setting (bearer mode). In bearer
  mode the SPA keeps the session token in memory only, never in
  `localStorage`. The session has a short idle timeout, and the server
  logs a startup warning saying bearer mode is the weaker option. In
  bearer mode an origin in the UI-origin allowlist SHALL receive the
  session token in the login response body (never a `Set-Cookie` — a
  host-only `SameSite=Lax` cookie is unusable cross-site) together
  with the CORS headers the same allowlist emits; the token
  authenticates via the `Authorization` header, so credentialed CORS
  is not required for it. Same-host logins keep the cookie even in
  bearer mode (same-origin browsers keep the stronger credential).

#### Scenario: Wildcard refused
- **WHEN** an operator configures the UI-origin allowlist as `*`
- **THEN** the server refuses to start, naming the setting

#### Scenario: Bearer mode from an allowlisted origin
- **WHEN** bearer mode is enabled and the SPA's origin is in the
  UI-origin allowlist
- **THEN** the login preflight is answered with the exact-origin CORS
  echo, login returns the token in the body with the same
  `Access-Control-Allow-Origin` (so a real browser can read it), sets
  no cookie, and the session idles out on the bearer timeout

#### Scenario: Cookie delivery stays the allowlist default
- **WHEN** the SPA's origin is in the UI-origin allowlist and bearer
  mode is NOT enabled
- **THEN** login sets the `__Host-session` cookie (the credentialed
  CORS split mode) and never returns a token in the body

#### Scenario: Cross-site without opt-in
- **WHEN** the SPA's origin is on a different site than the API and
  bearer mode is not enabled
- **THEN** login fails with a message pointing to the deployment-modes
  docs, rather than appearing to succeed without a working session

### Requirement: Tokens never in URLs or logs
A session token or PAT SHALL NOT appear in URLs, browser history,
server access logs or error reports.

#### Scenario: Token never in URL
- **WHEN** any SPA flow completes (login, SSO callback, deep link)
- **THEN** no session or API token appears in `location`, browser
  history or server access logs

### Requirement: User content on a separate site
Hosted deployments SHALL keep user content off the app's site. In hosted (SaaS) deployments, ingested content that can carry markup
or script SHALL be served from a separate registrable domain (for
example `testorama-usercontent.io`) that receives no session cookie.
That covers HTML/SVG attachments, raw report HTML and any other
user-uploaded file served inline. Self-hosted deployments MAY keep it
on the same origin, with the sandbox CSP and
`Content-Disposition: attachment` rules from "Ingested content is
untrusted". The user-content host SHALL serve only content addressed
by unguessable, short-lived signed URLs, and it SHALL serve no API.

#### Scenario: Malicious HTML attachment in SaaS
- **WHEN** a user opens an HTML attachment that runs script
- **THEN** the script runs on the user-content domain, cannot read or
  set cookies for `testorama.io`, and its requests to the API carry no
  session

### Requirement: Security response headers on every UI and API response
UI responses SHALL carry: the CSP (`script-src 'self'`, `object-src
'none'`, `base-uri 'none'`, `frame-ancestors 'none'` unless an
embedding feature needs otherwise, `form-action 'self'`),
`X-Content-Type-Options: nosniff`, `Referrer-Policy:
strict-origin-when-cross-origin` (or stricter), `Cross-Origin-Opener-Policy:
same-origin`, and `Strict-Transport-Security` when served over TLS. API
responses SHALL carry `nosniff` and `Cache-Control: no-store` for
authenticated JSON. CORS SHALL be off by default, and when enabled it SHALL follow
"Deployment modes for browser auth".
`style-src 'unsafe-inline'` stays allowed (naive-ui), and the reason is
documented in the CSP code. A test SHALL assert each header on a
representative UI, API, report and attachment response.

#### Scenario: Header regression
- **WHEN** a change drops `frame-ancestors` from the UI CSP
- **THEN** the header test fails, naming the missing directive
