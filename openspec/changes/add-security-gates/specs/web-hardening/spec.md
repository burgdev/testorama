## ADDED Requirements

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

### Requirement: Browser credential exposure is decided and documented
Browser token storage SHALL be an explicit, recorded decision. The SPA currently stores its bearer token in `localStorage`
(`web/src/api/client.ts`), which was justified for single-operator
self-hosting. Before multi-org/SaaS ships, the change SHALL record the
user's decision in design.md and apply it:
- (a) move browser sessions to an httpOnly, Secure, `__Host-`,
  SameSite=Lax cookie with an Origin check on state-changing requests;
  PATs remain bearer tokens for CLI and CI; or
- (b) keep `localStorage`, with a short session TTL plus idle timeout,
  and server-side revocation listed in the Self plane.

Whichever is chosen, a session token SHALL NOT appear in URLs, logs or
error reports.

#### Scenario: Token never in URL
- **WHEN** any SPA flow completes (login, SSO callback, deep link)
- **THEN** no session or API token appears in `location`, browser
  history or server access logs

### Requirement: Security response headers on every UI and API response
UI responses SHALL carry: the CSP (`script-src 'self'`, `object-src
'none'`, `base-uri 'none'`, `frame-ancestors 'none'` unless an
embedding feature needs otherwise, `form-action 'self'`),
`X-Content-Type-Options: nosniff`, `Referrer-Policy:
strict-origin-when-cross-origin` (or stricter), `Cross-Origin-Opener-Policy:
same-origin`, and `Strict-Transport-Security` when served over TLS. API
responses SHALL carry `nosniff` and `Cache-Control: no-store` for
authenticated JSON. Any CORS SHALL be off by default and, when
configured, use an explicit origin allowlist; credentials SHALL never
be combined with a wildcard.
`style-src 'unsafe-inline'` stays allowed (naive-ui), and the reason is
documented in the CSP code. A test SHALL assert each header on a
representative UI, API, report and attachment response.

#### Scenario: Header regression
- **WHEN** a change drops `frame-ancestors` from the UI CSP
- **THEN** the header test fails, naming the missing directive
