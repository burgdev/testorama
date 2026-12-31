# security Specification

## Purpose

The security plane: swept isolation invariants, browser-facing web hardening, scanning gates and dependency policy, the tenancy matrices, and the security review discipline.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `security-invariants` — 11 requirements — swept isolation and hardening invariants
- `web-hardening` — 9 requirements — browser-facing web security laws
- `security-scanning` — 8 requirements — the scanning gates, cadence and baselines
- `tenancy-isolation` — 5 requirements — the cross-tenant and in-tenant role matrices
- `dependency-policy` — 3 requirements — dependency selection criteria and supply-chain hardening
- `security-audit-skill` — 3 requirements — the security-audit skill and the review-step security pass
## Requirements
### Requirement: Foreign-project isolation is swept, not per-route

The repository SHALL carry a table-driven sweep that walks the ENTIRE
mounted route table (the drift tests' mux walk) and asserts, for every
route carrying a project path or derived ref, that a project-A-scoped
principal's probe against project-B resources is byte-identical —
modulo the request's own echoed tokens — to the same probe against
nonexistent ids, across the viewer/editor/project-admin principal cast
and unauthenticated; and that no foreign data markers surface.

#### Scenario: The sweep cannot silently shrink

- **WHEN** a new parameterized route is mounted without a seed in the
  sweep's param table
- **THEN** the sweep fails its completeness assertion (no silent skip)

#### Scenario: A distinguishable refusal is a finding

- **WHEN** a foreign-resource probe answers a different status or byte
  body than the storage-miss control (a classification- or
  validation-order oracle)
- **THEN** the sweep fails (or the shape is ledgered as an exact known
  finding that must be dropped when its fix lands)

### Requirement: Standing-filter visibility is swept on both planes
The repository SHALL carry a mux-driven sweep asserting that
out-of-boundary rows are byte-indistinguishable from nonexistent rows
on reads AND unreachable on writes for the bounded viewer, the bounded
editor, and the viewer's PAT (the StandingResolver kindkey lane), with
unbounded-admin control legs proving the seeds exist.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Standing-filter sweep runs in the suite
- **WHEN** the sweep suite runs
- **THEN** the mux-driven sweep asserts standing-filter visibility on both planes and fails on any regression

### Requirement: PAT scope monotonicity is a property, not cases
The repository SHALL carry a property test that, for every minter shape
(direct/group/project-admin/service roles, mixed seniority) × the full
scope grammar (the route-table vocabulary plus the wildcard families
and their case/space variants) × token-project selections, proves
through the real middleware that a successfully minted PAT never passes
an authorization decision the minter's own session fails. Refusals at
the ceiling are the safe direction; known violations ride an exact
ledger.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Scope monotonicity property holds for every minter shape
- **WHEN** the property test runs over every minter shape
- **THEN** a minted PAT's scope set stays monotone under the defined lattice and the property fails on any violation

### Requirement: Ref grammars hold under the standing attack table
The repository SHALL carry attack tables (files refs, tracker names,
project segments, stored widget options) covering %-encodings, path
normalization, traversal, suffix tricks, backslashes, unicode folds,
null bytes and overlong UTF-8 — each row declaring its honest answer
class, with byte-identity to the canonical miss where applicable and
over-blocking guards (legitimate refs still serve). Relative storage keys (`storage.ValidateKey`) and location-relative
import paths (`importfmt.safeRel`) SHALL explicitly refuse scheme-relative
prefixes (`//` and `/\`) before backslash and single-leading-slash
checks (`fix-guards-complete-legible`), making both leading-slash guards
complete and directly legible to CodeQL's `go/bad-redirect-check` query
without changing acceptance of any legitimate key or relative path
(including single-character leading segments such as `p/...` and `a/b`). Storage keys and JSON upload filenames SHALL obey the same
cross-platform containment law (`fix-codeql-first-sweep`): `storage.ValidateKey` SHALL reject backslashes, NUL bytes, and Windows
drive or volume prefixes (`filepath.VolumeName` plus an OS-independent
ASCII `<letter>:` check) alongside empty, absolute, `.`, and `..`
segments; `storage.FS.path` SHALL wrap BOTH the `blobKeyHash` fanout
branch and the generic branch in a single post-join containment check
strictly beneath the cleaned storage root (`filepath.Rel` and root-prefix
check that does not double the separator when `cleanRoot` already ends in
`filepath.Separator`, such as `/` or `C:\`); and
`Server.decodeJSONResults` (single-object and array arms) SHALL normalize
client-supplied result ids through `sanitizeUploadName`, matching the
multipart and zip decoders.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Attack table rejects every hostile ref
- **WHEN** the standing attack table runs against the ref grammars (files refs, tracker names, and friends)
- **THEN** every hostile entry is rejected by the grammar under test

#### Scenario: Storage keys and relative import paths refuse scheme-relative prefixes explicitly
- **WHEN** `storage.ValidateKey` or `importfmt.safeRel` receives a
  scheme-relative prefix (`//evil.example/x`, `/\evil.example/x`, `//`,
  or `/\`)
- **THEN** both validators refuse the input with an explicit
  scheme-relative rejection (`importfmt.safeRel` wrapping
  `ErrUnsafePath`), while single-leading-slash and backslash inputs stay
  refused and legitimate single-letter-segment keys and paths
  (`p/demo/l/r1/raw/result-1.json`, `a/b.json`, `tus-staging`) remain
  accepted

#### Scenario: Storage keys and JSON uploads reject cross-platform traversal
- **WHEN** a storage key carries a backslash, NUL byte, or Windows drive
  prefix (such as `p/demo/l/r1/raw/..\..\escape.txt`, `C:/Windows/Temp/x`,
  `C:foo.txt`, or `a\x00b`), or a JSON result upload carries internal
  traversal segments or backslashes in `uuid` (such as `a/b/../../c` or
  `a\..\b`)
- **THEN** `storage.ValidateKey` rejects the hostile key, `storage.FS.path`
  enforces root containment across both the blob-fanout and generic
  branches without doubling a root trailing separator, and
  `Server.decodeJSONResults` normalizes the result id through
  `sanitizeUploadName` before storage

### Requirement: A hostile snapshot corpus stands against the importer
The repository SHALL carry a corpus of malicious snapshot bundles run
under both authorization postures (fail-closed and allow-all) asserting
the standing invariant: refused imports leave victim and instance-global
state byte-identical; accepted imports never mutate the victim project.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Malicious snapshot bundles fail closed
- **WHEN** the hostile snapshot corpus runs through the importer
- **THEN** every malicious bundle fails closed without partial state or panic

### Requirement: Browser-driven security regressions run in CI
The repository SHALL run, in CI (chromium-only), real-browser
regressions against the real web/src tree: ingestor-controlled URLs
never bind javascript:/data: hrefs (and the payloads never execute,
under the shipped CSP variants AND without any CSP); stored widget
tooltip options render richText with no injected DOM; and the served
CSP is byte-equal to the shipped go and nginx policies (both carrying
`script-src 'self'`, with inline execution actually blocked).

The href-sink regression SHALL mount BOTH report href-sink surfaces —
the report menu's External report entry (`report.url`, read with the
menu open) AND the lazily-mounted
Meta tab links section (`report.links`) — asserting that hostile schemes
render as inert non-anchor elements while a legitimate `https:` control
link renders as a visible anchor, so neither an unvisited tab nor an
over-blocking guard can pass vacuously.

The stored-widget tooltip regression SHALL exercise BOTH sanitizer
legs on stored `verdict-pie` widgets carrying `renderMode: 'html'`:
one carrying the run-6 `javascript:` + HTML `formatter` (proving
`EVALISH` rejection falls back to the safe built option) AND one
carrying an HTML-only `formatter` with no `EVALISH` keywords (proving
`hardenTooltip` forces `renderMode: 'richText'` on accepted options).
For each widget, the regression SHALL scroll `<canvas>` into view,
hover a plotted slice, and verify a live canvas `richText` tooltip
rendered (ECharts instance `renderMode === 'richText'`, `confine ===
true`, and visible ZRender tooltip `TSpan` text on canvas) with zero
injected tooltip DOM elements and zero payload beacons.

The no-build transform server (`serve-src.mjs`) SHALL supply a
production `import.meta.env` binding to transpiled `/src/` ESM modules
and SHALL sandbox `/nm/` strictly to the resolved `web/node_modules`
directory (`realpathSync`), supporting symlinked lane checkouts while
refusing any traversal outside `web/node_modules` with `403`.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Real-browser regressions gate CI
- **WHEN** CI runs the chromium-only security browser suite
- **THEN** the real-browser regressions execute and fail the build on regression

#### Scenario: Report href-sink surfaces are both mounted and non-vacuous
- **WHEN** the href-sink regression opens the seeded testrun report under `CSP=go`, `CSP=nginx` and `CSP=none` with its Meta tab active
- **THEN** `report.url` (`javascript:`) renders in the open menu as a visible, disabled, non-anchor entry, `report.links` renders `payload-link` (`javascript:`) and `data-link` (`data:`) as inert text and `ok-link` (`https://example.test/report`) as a visible anchor, zero anchors anywhere carry `javascript:`, `data:` or `vbscript:` hrefs, and clicking any slipped payload anchor opens zero popups and fires zero beacons
- **AND** bypassing `safeHref` reds the cell with hostile anchors bound and popups opened on click

#### Scenario: Stored widget tooltip options prove both sanitizer legs on canvas richText
- **WHEN** the tooltip regression opens the seeded dashboard under `CSP=none` and `CSP=go` and hovers the plotted donut ring of both `w-hostile` (run-6 `javascript:` + HTML payload with `renderMode: 'html'`) and `w-hostile-html` (HTML-only payload without `EVALISH` keywords with `renderMode: 'html'`)
- **THEN** both widgets render visible canvas `richText` tooltips (`renderMode === 'richText'`, `confine === true`, visible ZRender tooltip `TSpan` text on `<canvas>`) with zero injected DOM elements (`#tooltipPayloadLink`, `#tooltipHtmlImg`, `img[src="x"]`), zero payload beacons (`tooltip-img-ran`, `tooltip-link-ran`, `tooltip-html-img-ran`), and zero console errors
- **AND** dropping `sanitizeOption` in `WidgetRenderer` reds both widgets (`renderMode: 'html'`, DOM injection, and `tooltip-img-ran` firing under `CSP=none`), and dropping `hardenTooltip` in `metricCharts` (while keeping `walk()`) reds `w-hostile-html` (`renderMode: 'html'`, DOM injection, and `tooltip-html-img-ran` firing under `CSP=none`)

#### Scenario: The transform server supplies production import.meta.env and sandboxes node_modules
- **WHEN** `serve-src.mjs` serves `web/src` to Chromium over either a real or symlinked `web/node_modules`
- **THEN** modules reading `import.meta.env.DEV` mount cleanly in production mode with zero runtime errors, `/nm/` imports under the resolved `web/node_modules` directory serve `200`, and `/nm/` path traversals outside `web/node_modules` are refused with `403`

### Requirement: Rate-limiter load properties are pinned
The repository SHALL pin that the pre-auth limiter stays O(1)-amortized
per Allow past its cardinality threshold (bounded wall budget under
synthetic IP cardinality), retains its hard map bound under floods, and
stays correct under concurrent Allow calls (race-detector-backed).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Pre-auth limiter stays O(1)-amortized under load
- **WHEN** the pinned load properties run
- **THEN** the pre-auth limiter stays O(1)-amortized within its pinned bounds

### Requirement: The login rate limiter bounds every attempt

The login limiter SHALL count every password attempt (correct or not)
toward its bound, with a known-good (account, IP) exemption for
honest users, so password guessing is bounded.

#### Scenario: Repeated correct guesses

- **WHEN** an attacker submits correct passwords repeatedly from one
  IP
- **THEN** the attempts count toward the limiter bound and are
  eventually refused

### Requirement: Tracker egress is guarded by default

The tracker client SHALL dial through the netguard allowlist by
default (same-host redirects only; no query-string injection into the
base URL), with an operator allowlist for on-prem endpoints.

#### Scenario: A tracker base_url pointing at a private host

- **WHEN** a tracker definition targets a private address outside the
  allowlist
- **THEN** the egress is refused

### Requirement: Blob URLs check tenancy at serve time

A blob URL SHALL serve only while the blob is referenced by a result
visible to the caller's project; revoked or foreign-project references
answer 404.

#### Scenario: A revoked credential's known hash

- **WHEN** a caller whose credential lost files:read requests a blob
  URL they previously saw
- **THEN** the answer is 404

### Requirement: Auth mode none gates on Origin

The none-mode insecure-bind path SHALL reject requests whose Host or
Origin is not the loopback or an explicitly allowed host, so DNS
rebinding cannot drive a local instance.

#### Scenario: A foreign-origin request to a local instance

- **WHEN** a page on an external origin requests an admin endpoint of
  a loopback-bound none-mode instance
- **THEN** the request is refused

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

Markdown mounted exclusively through
`web/src/components/markdown/TorMarkdown.vue` — `CaseCommentsPanel.vue`
(case comments), `CaseDescriptionCard.vue` (case descriptions synced
from the case's newest ingested test result until manually pinned),
`TorMarkdownEditor.vue` (live preview), and future defect-note
surfaces — SHALL be the sole sanctioned `v-html` exception to design D11
alongside the sandboxed attachment frame (`openspec fix-ci-gates-alpha`).
This exception rests strictly on the renderer
`web/src/lib/markdown/renderer.ts` being safe by construction, never on
assuming trusted-only input (`esc()` on every literal text run and
attribute value, `safeSchemeHref()` on every URL, strict tag and
attribute allowlists in `scanHtmlTag()` with inline-HTML `style`
attributes disallowed, no raw user bytes emitted), pinned by the
adversarial suite `web/tests/markdownXss.spec.ts` (which SHALL assert
no `style` attribute survives outside hardcoded GFM table alignment on
`TH`/`TD`). `.semgrep/web.yml` (`web-no-v-html`) SHALL exclude only the
root-anchored single file path
`/web/src/components/markdown/TorMarkdown.vue` while continuing to
block `v-html` in every other file under `web/src/**` (including any
nested path carrying the same trailing segments), and `TorMarkdown.vue`
SHALL keep its justified inline `eslint-disable vue/no-v-html` comment.
Report-surface result descriptions (`DescriptionSection.vue`,
`AttachmentChip.vue`) SHALL remain outside `TorMarkdown` on Allure's
`MarkdownPreview`.

Uploaded ECharts chart attachments (both explicitly declared
`application/vnd.echarts+json` or `*.echarts.json` attachments and
bare `application/json` attachments upgraded by `looksLikeEchartsOption`,
on every `AttachmentChip` mount: inline step preview, fullscreen
`TorFullscreen` modal, and expanded Attachments tab pane or sheet)
SHALL pass through the shared chart option sanitizer (`sanitizeOption`,
which runs the allowlist `walk` and deep `hardenTooltip` pass) AND the
canvas/richText image-URL refusal guard (`assertNoImageUrls`) ONCE at
parse time BEFORE the house's chart theme tokens (`textStyle`,
`CATEGORICAL_PALETTE`) are merged and BEFORE any option reaches
`<VChart>`:

- Options accepted by both guards SHALL render on `<canvas>` with every
  `tooltip` object at any depth (top-level, per-series, `axisPointer`,
  or missing) forced to `{ renderMode: 'richText', confine: true }`, so
  an HTML-bearing `formatter` renders only as inert canvas text with
  zero DOM injection, zero same-origin or cross-origin image/beacon
  requests, zero script execution, and zero CSP console errors across
  `CSP=none`, `CSP=go`, and `CSP=nginx`.
- Options carrying any canvas or richText image-URL reference at any
  depth — any string matching unanchored `/image:\/\//i` (including
  `series[].symbol`, `legend.icon`, `dataZoom[].handleIcon`, `gauge`
  `pointer.icon`, `axisLine.symbol`, `itemStyle.decal.symbol`,
  `emptyimage://` / `emptyImage://` prefix-stripped variants,
  protocol-relative `image:////...`, and bare-relative paths) OR any
  object with an own string `image` property (including root
  `backgroundColor`, hardened `tooltip.backgroundColor`, `axisLabel` /
  `label` `rich.*.backgroundColor`, `series[].itemStyle.color`, and
  root `color[]` patterns) — SHALL be refused via `OptionUnsafeError`
  so ZRender's `loadImage` (`new Image()`) never initiates a same-origin
  or cross-origin network request on open or on hover.
- Options rejected by the grammar (`OptionUnsafeError` for `EVALISH`
  strings such as `javascript:`, `function`, `=>`, `eval(`, `new
  Function`, `import(`, `require(`; prototype-pollution keys
  `__proto__`, `constructor`, `prototype`; canvas/richText image-URL
  references; non-object roots; or non-finite numbers) or exceeding
  safe validation depth (`RangeError`) SHALL be refused cleanly with a
  named `role="alert"` message (`data-testid="echarts-error"`) in both
  the inline preview and the fullscreen modal; `<VChart>` SHALL NOT
  mount, and the source-code toggle (`CodeViewer`, inert text) and
  download action SHALL remain available so the reader can inspect the
  raw JSON safely.
- Plain `application/json` attachments that do not match
  `looksLikeEchartsOption` SHALL remain unaffected as text in
  `CodeViewer`.
- Real-browser security regressions in `web/tests/security/security.e2e.ts`
  (ordered after `fix-security-browser-suite`) SHALL pin all three
  guards on uploaded ECharts attachments (`EVALISH` refusal, HTML-only
  `hardenTooltip` canvas `richText` closure, and canvas/richText
  image-URL refusal, plus shape-probed `application/json`) across
  `CSP=none`, `CSP=go`, and `CSP=nginx`.

Server-side HTML error rendering and remote directory-listing parsing
SHALL uphold the same untrusted-input posture (`fix-codeql-first-sweep`):
`Server.serveUIShell404` SHALL escape the reflected request path
(`r.URL.Path`) with stdlib `html.EscapeString` inside `<code>` while
keeping verbatim JSON quotes for the constant-message error payload inside
`<pre>`, and `importfmt.parseListing` SHALL admit listing anchors only
through an explicit `http`/`https` and same-scheme allowlist
(`resolved.Scheme` equal to `base.Scheme` and `resolved.Host` equal to
`base.Host`, case-insensitively) instead of a scheme prefix denylist.

#### Scenario: Script in a test name
- **WHEN** a result named `<img src=x onerror=alert(1)>` is ingested and
  viewed
- **THEN** the name shows as literal text and no script runs

#### Scenario: HTML attachment
- **WHEN** a user opens an HTML attachment containing `<script>`
- **THEN** it renders in a sandboxed frame with scripts disabled, or
  downloads

#### Scenario: TorMarkdown stays safe by construction under anchored semgrep and XSS pins
- **WHEN** `just _sec-semgrep` scans `web/src` and `web/tests/markdownXss.spec.ts` runs
- **THEN** `/web/src/components/markdown/TorMarkdown.vue`'s single
  `v-html="render.html"` binding passes under its root-anchored D11 rule
  exception while any `v-html` added to any sibling or nested path under
  `web/src/**` fails `semgrep.web-no-v-html`, and every adversarial XSS
  payload in `markdownXss.spec.ts` (including inline-HTML `style=`
  smuggling, unescaped runs, and `javascript:` URLs) renders inert

#### Scenario: Hostile ECharts attachment with EVALISH or prototype-pollution option is refused
- **WHEN** a viewer opens an uploaded `application/vnd.echarts+json`
  (`*.echarts.json`) or shape-probed `application/json` chart
  attachment whose option carries a `javascript:` / `function` / arrow
  / `eval(` / `new Function` / `import(` / `require(` string, a
  `__proto__` / `constructor` / `prototype` key, a non-object root, or
  adversarial deep nesting (`RangeError`), in the inline preview, the
  fullscreen modal, or the expanded Attachments tab
- **THEN** `AttachmentChip` refuses the chart with a named
  `role="alert"` message (`data-testid="echarts-error"`), `<VChart>`
  does not mount, zero DOM elements are injected, zero beacons or
  scripts fire across `CSP=none`, `CSP=go`, and `CSP=nginx`, and the
  reader can still toggle `Source code` (`CodeViewer`, inert text) or
  download the raw bytes

#### Scenario: HTML-only ECharts attachment formatter hardens to canvas richText
- **WHEN** a viewer opens an uploaded `application/vnd.echarts+json`
  or shape-probed `application/json` chart attachment whose top-level,
  per-series, or `axisPointer` `tooltip` sets an HTML-only `formatter`
  (carrying `<img src=x onerror=...>` and same-origin or cross-origin
  `<img>` beacon tags, with no `EVALISH` keywords) and either omits
  `renderMode` or requests `renderMode: 'html'`, and hovers the plotted
  chart across `CSP=none`, `CSP=go`, and `CSP=nginx`
- **THEN** `sanitizeOption` / `hardenTooltip` forces every `tooltip`
  object at every depth to `{ renderMode: 'richText', confine: true }`
  before the house's theme tokens (`textStyle`, `CATEGORICAL_PALETTE`)
  are merged, the chart renders on `<canvas>` with theme colors
  applied, hovering paints only inert ZRender `TSpan` text on canvas,
  zero `<img>` or `<a>` elements are injected into the DOM, zero
  same-origin or cross-origin beacon requests fire, zero inline
  handlers execute, and zero CSP console errors occur

#### Scenario: Canvas and richText image-URL vectors in ECharts attachments are refused
- **WHEN** a viewer opens an uploaded `application/vnd.echarts+json`
  (`*.echarts.json`) or shape-probed `application/json` chart
  attachment carrying an `image://` substring (`series[].symbol`,
  `legend.icon`, `dataZoom[].handleIcon`, `gauge` `pointer.icon`,
  `axisLine.symbol`, `series[].itemStyle.decal.symbol`, including
  `emptyimage://` / `emptyImage://`, protocol-relative, or
  whitespace/case variants) or an own `{ image: <string> }` object
  (root `backgroundColor`, hardened `tooltip.backgroundColor`,
  `axisLabel`/`label` `rich.*.backgroundColor`,
  `series[].itemStyle.color`, or root `color[]` pattern, with
  same-origin, cross-origin, protocol-relative, or bare-relative URLs)
  across `CSP=none`, `CSP=go`, and `CSP=nginx`
- **THEN** `AttachmentChip` refuses the option via `OptionUnsafeError`
  with the named `role="alert"` message (`data-testid="echarts-error"`),
  `<VChart>` does not mount, zero same-origin or cross-origin HTTP
  image/beacon requests fire on open or hover, zero CSP console errors
  occur, and `Source code` (`CodeViewer`, inert text) plus download
  remain available

#### Scenario: Legitimate ECharts attachment keeps rendering with theme tokens
- **WHEN** a viewer opens a benign uploaded ECharts attachment (such as
  `chart.echarts.json` in `attachments.e2e.ts`) in the inline preview
  or fullscreen modal in light or dark theme
- **THEN** the chart renders onto `<canvas>` with `renderMode:
  'richText'`, `confine: true`, and the house's `textStyle` and
  `CATEGORICAL_PALETTE` defaults merged after sanitization, vector
  `path://` symbols remain allowed, and plain `application/json`
  attachments that do not match `looksLikeEchartsOption` continue
  rendering as text without refusal

#### Scenario: Remote directory listing rejects non-HTTP and cross-scheme anchors
- **WHEN** `importfmt.parseListing` parses an HTML listing under an `http:`
  base URL containing opaque or authority-bearing `data:`, `vbscript:`,
  `JAVASCRIPT:`, or cross-scheme `https:` anchors targeting the same host
- **THEN** every non-HTTP and cross-scheme anchor is dropped, while
  same-scheme `http:` and relative child anchors continue to resolve

#### Scenario: Browser 404 page escapes reflected path while keeping JSON error payload quotes
- **WHEN** a browser requests an unknown shell path carrying HTML markup
  or quote characters
- **THEN** `Server.serveUIShell404` escapes `r.URL.Path` via
  `html.EscapeString` inside `<code>`, preserves literal JSON quotes for
  the constant-message error payload inside `<pre>`, and emits `uiBaseCSP`
  and `X-Content-Type-Options: nosniff`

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

#### Scenario: The repository links bind through the helper
- **WHEN** the report head's commit chip and the Links section's repository links render
- **THEN** every `href` binds through the shared helper; the server refuses a `javascript:`, protocol-relative, credentialed or attribute-breaking repository address at save (never storing it), percent-encodes every run value it places in a path segment, and makes no request to the repository host, and opens no connection to it (a dial that sends nothing is a contact)

#### Scenario: The repository host is never contacted, by connection as by request
- **WHEN** the repository address points at a local listener that counts every connection it accepts, the pair is set through the route, and then the project, a testrun detail and a report status are read
- **THEN** the listener counts zero connections: a server that dials the host and sends nothing is caught by that count, as one that sends a request is, and a pin that would pass a tree carrying either defect is a defect of the pin
- **AND** a probe in the route's handler (`handleRepoSet`) that dials the declared host and closes without a request reds the pin naming the connection count, and so does one that sends a request; a count taken on the call that waits for a connection instead of on a connection accepted reds the clean tree and is no cure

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

THE COOKIE LANE IS ONE RESOLUTION, SHARED BY EVERY AUTHENTICATED
SURFACE. The auth middleware and the report viewer's mounts SHALL
resolve a request's credential through the ONE shared resolver
(`ResolveCredential`, `internal/auth`): the header token first (the
bearer or `X-Testorama-Key` carrier: the admin digest, the session
store, the key store, then the OIDC resource-server lane where the
caller rides it; the report viewer keeps its recorded deviation of
taking no OIDC bearers), and ONLY when no header token is present,
the `__Host-session` cookie resolved through the session store
ONLY, never the key lane, with the principal copied and marked
`ViaCookie` per request. The shared resolver owns the copy-and-mark
itself, so the middleware's invariants cannot drift: the user
store's shared principal cache is never mutated (a bearer request
must never cache `ViaCookie`; a cookie-authenticated request's
principal never leaks into a keyed lane). A cookie whose value is
not a live session (expired, revoked, or shaped like an API key)
authenticates nothing and answers 401.

#### Scenario: Script cannot read the session
- **WHEN** a user logs in through the SPA
- **THEN** the session is in an `HttpOnly` cookie, and
  `document.cookie`, `localStorage` and `sessionStorage` contain no
  session token

#### Scenario: Logout
- **WHEN** the user logs out
- **THEN** the server deletes the session row and clears the cookie

#### Scenario: The report viewer reads the cookie
- **WHEN** a browser holding a live `__Host-session` cookie and no
  `Authorization` or `X-Testorama-Key` header asks any report viewer
  mount for a run its session's principal may read
- **THEN** the mount answers 200 exactly as the `/api/v1` tree does
  for the same cookie; with the resolver's cookie lane removed, the
  mount answers 401 and the pin fails

#### Scenario: The header wins over the cookie
- **WHEN** a request carries a header token AND a `__Host-session`
  cookie (the header token an API key, the cookie a stale or foreign
  session)
- **THEN** the request is authenticated by the header token alone,
  never by the cookie; with the precedence inverted (the cookie
  consulted while a header token rides), the pin fails

#### Scenario: A key-shaped cookie value is refused
- **WHEN** the `__Host-session` cookie's value is a syntactically
  valid API key
- **THEN** it authenticates nothing: the cookie lane resolves through
  the session store only, so the answer is 401, never the key
  lane's 200

#### Scenario: An expired or revoked session's cookie is refused
- **WHEN** the cookie's session has expired or was revoked
- **THEN** the mount answers 401 with the viewer's own refusal shape
  (the correlation id in the body, the same id a 5xx carries), never
  a fall-through to any other lane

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

### Requirement: Single local security entry point
`just security` SHALL run every local security scanner and exit
non-zero when any of them fails. The scanners are: govulncheck (root
module), osv-scanner (go.sum and web/pnpm-lock.yaml),
gitleaks, Semgrep (registry packs plus `.semgrep/` repo rules), zizmor
over `.github/workflows/`, the org-scope SQL lint, and
`pnpm audit --audit-level=high`. Each scanner SHALL also be runnable on
its own through a private `_sec-*` recipe. CI SHALL invoke the same
recipes rather than re-implementing their flags. `just setup` SHALL
report every scanner binary that is missing, naming the install command.

#### Scenario: Clean tree passes
- **WHEN** `just security` runs on a tree with no unbaselined findings
- **THEN** it exits 0 and prints one summary line per scanner

#### Scenario: One scanner fails
- **WHEN** gitleaks detects a secret but every other scanner is clean
- **THEN** `just security` still runs the remaining scanners, then exits
  non-zero naming gitleaks as the failing gate

#### Scenario: Missing tool
- **WHEN** `osv-scanner` is not installed and `just setup` runs
- **THEN** setup reports it as missing, with its install command

### Requirement: Reachability-based Go vulnerability gate
Go dependency vulnerabilities SHALL be gated with govulncheck in
symbol-reachability mode. A vulnerability whose vulnerable symbol is
reachable from Testorama code SHALL fail the PR gate. One that is
present in the module graph but unreachable SHALL be reported without
failing it.

#### Scenario: Reachable CVE
- **WHEN** a dependency bump introduces a CVE whose vulnerable function
  is called from `internal/`
- **THEN** the PR security job fails and names the CVE id and the call
  path

#### Scenario: Unreachable CVE
- **WHEN** a vulnerable package is in go.sum but none of its vulnerable
  symbols is called
- **THEN** the job passes and the finding appears in the job output

### Requirement: Hardened static analysis

`.golangci.yml` SHALL enable `gosec`, `bodyclose`, `noctx`,
`sqlclosecheck`, `rowserrcheck`, `errorlint` and `contextcheck` on top
of the standard set. `web/eslint.config.js` SHALL set `vue/no-v-html`
to `error`. A finding SHALL be suppressed only inline, on the
offending line, with a reason in the parsed form `//nolint:<linter> //
<reason>`, or the eslint-disable equivalent with a description (the
linter list ends at the first `//`; a reason written
after a dash or a space is read as linter names and suppresses
nothing); a gosec suppression's reason SHALL name its rule and the fact
that makes the finding safe (the input's source, its confinement, the
bound of a conversion, the owner of a file).
Path-wide or linter-wide excludes for these security linters
SHALL NOT be added, with four recorded rulings that amend this law,
two exclusion rules and two recorded refusals, each carried in
`.golangci.yml` with its comment naming the ruling and the reason: `noctx` and `contextcheck` are
excluded in `_test.go` files (hygiene linters, not security linters: a
test's request without a context ends with the binary); a product
file's finding of these two linters SHALL be paid by the context
discipline: work that belongs to a request SHALL receive the request's
context, work that must outlive the request SHALL take
`context.WithoutCancel` of the request's context with a comment naming
what outlives what (the values kept, the cancellation dropped) or, when
it must end at the service's shutdown, the service's root context
where the service has one, and where it has none the line SHALL carry
an inline suppression naming the lifetime and the shutdown gap; a
context a job registry stores for a loop's lifetime SHALL never be
request-derived (the server's root is passed, and the line carries an
inline suppression naming the storage); a shutdown path's fresh context
SHALL stay under an inline suppression naming the reason; and a child
process its owner ends by its own lifecycle, or a goroutine its owner
ends by its own lifecycle (a supervisor its host's Stop closes), SHALL
keep its command or its go statement under an inline suppression naming
that lifecycle (R-LC-4); errcheck runs
with golangci v2's `std-error-handling` exclusion preset (the standard
unchecked-error exclusions: `Close`, `Flush`, the print family,
`os.Remove`, `os.Setenv` and their like, in product code as well; the
preset's known cost, an unchecked `Close` on a written resource, is
paid by the code and by gosec's G104, which stays enabled: a `Close`
on a resource that was written SHALL be checked, a `Close` on a
resource that was only read SHALL be deferred or, where a defer is
wrong, closed explicitly, by resource: a rows or statement closed outside a
defer as `_ =` with an inline `//nolint:sqlclosecheck // <reason>`, any
other read-side resource as `_ =` with a comment stating why the error
has no meaning (the linter's finding suppressed only where it stands:
a nolint on a `_ = f.Close()` has no finding behind it and nolintlint
reports the directive as unused), and a bare `Close` statement SHALL
NOT be written); `gosec`, `bodyclose`, `sqlclosecheck`
and `rowserrcheck` stay on test files (a leak in a test hides a real
leak signal); and no gosec exclusion for test files is added (ruled at
the birth's uncapped count by rule: G101, fixture credentials, 7 and
G304, test paths, 106 of the test files' 744 gosec findings, neither
dominant; a test file's gosec finding is paid under the same rulings
as a product file's, its fixture suppressed inline with the fixture
named). An integer conversion of an input from outside the function
(an archive's bytes, a request's size, a token's bytes, a filesystem's
signed counts (a BSD `Bavail`)) SHALL be bounded by a check with a test, and a conversion
bounded by construction SHALL be suppressed with the bound stated. Where CodeQL flags a guarded check because the bound or allowlist is
indirect, the guard SHALL be expressed directly so the analysis sees it
without a suppression (`fix-codeql-first-sweep`): `units.ParseBytes` SHALL
guard BOTH its fractional path (`math.IsInf(total, 0) || total >=
float64(math.MaxInt64)`, preventing IEEE-754 rounding of `MaxInt64` to
`2^63` from wrapping to a negative `int64`) and its integer path
(`n > math.MaxInt64` before `math.MaxInt64/mul`); `metrics.mergeDims`
SHALL clone via `maps.Clone` rather than passing summed map lengths into
`make`; `query.parseOrder` SHALL assign literal `"ASC"`/`"DESC"` constants
in its direction switch; `config.ValidateOrgRouting` SHALL explicitly
refuse protocol-relative `//` and `/\` path prefixes; and
`server.newOrgRouting` SHALL refuse backslash prefixes and collapse extra
leading `/` characters to a single `/` prefix (hardening hand-built
configs).

#### Scenario: Unjustified suppression

- **WHEN** a change adds `//nolint:gosec` with no reason text
- **THEN** `just lint` fails (golangci `nolintlint` with
  `require-explanation`)

#### Scenario: Raw HTML in a Vue template

- **WHEN** a component adds `v-html` without a justified disable comment
- **THEN** `just web test` fails at the eslint step

#### Scenario: A void suppression

- **WHEN** a change adds `//nolint:gosec` followed by a reason with no
  `//` separator
- **THEN** `just lint` fails naming the file and the line, and the
  suppression is not counted as one

#### Scenario: A product file drops its context

- **WHEN** a file that is not a `_test.go` file makes an HTTP request
  without a context, or a function that is not in a test file drops
  the context it was given
- **THEN** `just lint` reports the `noctx` or `contextcheck` finding
  and fails

#### Scenario: A test file leaks a response body

- **WHEN** a `_test.go` file closes no response body
- **THEN** `just lint` reports the `bodyclose` finding, because the
  resource linters stay on test files

#### Scenario: A bare Close on a written resource

- **WHEN** a change writes a file and then closes it with a bare
  `Close` statement, or closes a read-only rows set outside a defer
- **THEN** `just lint` reports the gosec G104 finding on the written
  file and fails, where a checked `Close` on the written file reports
  nothing; a deferred Close on the read-only rows reports nothing; an
  explicitly discarded one outside a defer is reported by
  sqlclosecheck and carries its inline reason

#### Scenario: A detached touch keeps the request's values

- **WHEN** a session's last-used touch is detached from the request
  with `context.WithoutCancel` and the client disconnects before the
  write runs
- **THEN** the write lands under a context that carries a value the
  test planted on the request's context, after that context was
  cancelled, and a scratch edit that passes the request's own context
  instead turns the test red

#### Scenario: A shutdown path keeps its fresh context

- **WHEN** the watch agent's signal context is cancelled and its
  flush-and-finish path runs on a fresh context
- **THEN** `just lint` is green for the three call lines because each
  carries a scoped `contextcheck` suppression naming the shutdown, and
  a scratch edit that hands the shutdown the signal's context fails
  the shutdown test

#### Scenario: An unbounded conversion of an archive's size

- **WHEN** an upload's zip entry claims an uncompressed size above the
  signed 64-bit range and the cap is compared through a signed
  conversion
- **THEN** `just lint` reports the gosec G115 finding until the
  comparison is moved into the wider type, and the test that a crafted
  entry is refused is red before the fix and green after it

#### Scenario: A test file's fixture credential

- **WHEN** a test carries a fixture credential for a local test server
- **THEN** `just lint` reports the gosec G101 finding unless the
  fixture is made un-credential-shaped or suppressed inline with the
  fixture named, never through an exclusion of test files

#### Scenario: Fractional byte-size boundary refuses IEEE-754 overflow
- **WHEN** `units.ParseBytes` parses a fractional size whose float value
  reaches or exceeds `float64(math.MaxInt64)` (such as
  `9223372036854775296.5b`, `9223372036854775807.5b`, or
  `8388607.999999999999999tb`)
- **THEN** `units.ParseBytes` returns an overflow error and zero bytes
  rather than wrapping to a negative `int64`, while values below the
  boundary (`9223372036854774784.5b`, `9223372036854775807b`, `1.5mb`)
  continue to parse cleanly

#### Scenario: Org path-prefix validation rejects protocol-relative prefixes
- **WHEN** `config.ValidateOrgRouting` or `server.newOrgRouting` receives
  a prefix carrying `//` or `/\`
- **THEN** `ValidateOrgRouting` refuses both `//` and `/\` with an error,
  and `newOrgRouting` refuses backslash prefixes (`prefix == ""`) and
  collapses extra leading slashes to a single `/` prefix

### Requirement: Secret scanning
Secret scanning SHALL run on every PR over the PR's commits, and
locally through `just security` over the working tree.
`.gitleaks.toml` SHALL allowlist only named demo/fixture paths (for
example `.demo*/` and test fixtures carrying obviously fake tokens),
and each allowlist entry SHALL carry a comment saying why.

#### Scenario: Leaked credential
- **WHEN** a PR commit contains an AWS access key or a Testorama PAT
  outside an allowlisted fixture path
- **THEN** the PR security job fails and identifies the file and the
  rule id, without printing the secret value

### Requirement: CI security workflow and cadence
`.github/workflows/security.yml` SHALL follow the repo's workflow
conventions: every action pinned to a commit SHA with a version
comment, top-level `permissions: contents: read`, `security-events:
write` granted only to the jobs that upload SARIF, and
`persist-credentials: false` on checkout. It SHALL run three tiers:
- **PR + push to main** (blocking): `just security` and the
  tenancy-isolation tests.
- **Nightly** (reporting): Go fuzz targets (time-boxed), OWASP ZAP API
  scan against a demo server driven by `api/openapi-v1.json` and
  authenticated with a PAT, Trivy image scans of the four shipped image
  builds (`Dockerfile`, `Dockerfile.srv`, `docker/Dockerfile.ui`,
  `docker/Dockerfile.client`), and
  Trivy config scan of the Dockerfiles and compose examples.
- **Weekly + PR** (reporting to code scanning): CodeQL for `go` and
  `javascript-typescript` with the `security-extended` suite, and
  OpenSSF Scorecard (weekly only).
Each scheduled tier SHALL also run on a manual dispatch of the workflow
that names it, on the ref it is given. A dispatch SHALL queue behind a
run in flight on that ref instead of cancelling it. The PR/push tier
SHALL NOT be dispatchable.
Results from Trivy, CodeQL, ZAP and Scorecard SHALL be uploaded as
SARIF to GitHub code scanning wherever the tool produces SARIF.
The `codeql` job SHALL additionally grant `actions: read` alongside
`contents: read` and `security-events: write` so
`github/codeql-action/analyze` can query workflow-run metadata
(`get-a-workflow-run`) on private repositories, and SHALL probe
`GET /repos/{owner}/{repo}/code-scanning/alerts?per_page=1` through
env-passed values before initializing CodeQL: when GitHub answers HTTP
403 or 404 (except HTTP 404 `"no analysis found"`, which indicates code
scanning is enabled with zero prior analyses uploaded), the job SHALL
emit a named `::notice::` and skip gracefully (report-only until the
repository owner enables GitHub Advanced Security / code scanning); on
HTTP 200 or any unexpected status or transport failure, the job SHALL
proceed and fail closed (`openspec fix-ci-gates-alpha`).

#### Scenario: Workflow self-check
- **WHEN** zizmor runs over `security.yml`
- **THEN** it reports no unpinned actions, no template injection and no
  excessive permissions

#### Scenario: Nightly finding
- **WHEN** the nightly Trivy scan finds a HIGH CVE in the base image
- **THEN** the job fails, the finding appears in the repo's code
  scanning alerts, and PR jobs are unaffected

#### Scenario: CodeQL job carries actions: read and probes code scanning
- **WHEN** `security.yml` runs the `codeql` matrix on a private
  repository pull request
- **THEN** the job's `permissions` block grants `actions: read`,
  `contents: read` and `security-events: write`, zizmor reports zero
  excessive-permission or template-injection findings, and when GitHub
  Advanced Security / code scanning is disabled (HTTP 403 or non-empty
  disabled 404) the pre-step emits a named notice and skips CodeQL
  gracefully while proceeding fail-closed on HTTP 200, 404 `"no analysis
  found"`, or unexpected errors

### Requirement: Automated dependency updates
`.github/dependabot.yml` SHALL open weekly, grouped update PRs for the
gomod ecosystem (root), npm (`web/`), github-actions and
docker. Security updates SHALL NOT wait for the weekly window.

#### Scenario: Actions bump keeps pins
- **WHEN** Dependabot updates a SHA-pinned action
- **THEN** the PR updates both the SHA and the trailing version comment

### Requirement: Fuzz targets for untrusted-input parsers
Go native fuzz targets (`FuzzXxx`) SHALL exist for: scope parsing
(`auth.ParseScope`, `auth.ParseScopeSet`), every `internal/importfmt`
result parser, slug and URL segment resolution, and upload/tus header
parsing. Each target SHALL seed its corpus from existing test inputs.
A crasher SHALL be committed under `testdata/fuzz/` alongside its fix.

#### Scenario: Nightly fuzz
- **WHEN** the nightly job runs each fuzz target for its time box
- **THEN** a panic or hang fails the job, and the failing input is
  uploaded as an artifact

### Requirement: Triaged baselines
Any finding that is accepted rather than fixed SHALL be recorded where
the tool expects it: an inline suppression with a reason, a
`.semgrepignore`/`.gitleaks.toml` entry with a comment, an
osv-scanner/govulncheck ignore entry with a reason and a review-by
date, or a CodeQL dismissal with a reason. `docs/how-to/security-scanning.md`
SHALL describe this policy. Repository-scoped CodeQL exclusions SHALL live in
`.github/codeql/codeql-config.yml` wired into `.github/workflows/security.yml`'s
`Initialize CodeQL` step (`config-file`), with `paths-ignore` restricted
strictly to non-shipped trees (`openspec/**`, `internal/script/bench/**`,
and `web/tests/**`, each single-quoted in YAML with its reason comment and
excluding zero shipped code) and `query-filters` excluding
`go/log-injection` with a comment stating the invariant (structured
`log/slog` handlers quote/escape both messages and attribute values, so
forged log lines are impossible; re-enable if an unstructured raw-line
logger is ever introduced). False-positive CodeQL alerts whose runtime
guard the analysis cannot model across transports (the
six `go/request-forgery` importer alerts guarded by `netguard.Guard`,
`guardedImportClient`, `acceptRemoteImport`, `importfmt.safeRel`, and
`importfmt.underRoot`, where CodeQL's `RequestForgeryCustomizations.qll`
models no transport-level SSRF barrier; the two `go/bad-redirect-check`
`*Server` taint smears in `storage.ValidateKey` and `importfmt.safeRel`
originally listed by `fix-codeql-first-sweep` were retired by completing
their `//` and `/\` checks in `fix-guards-complete-legible`) SHALL be
dismissed by the owner in GitHub Code Scanning UI after merge (PR-only
alerts cannot be dismissed before merge) and documented alongside the
CodeQL config in `DEVELOPMENT.md` (`Security gates`, the active docs
location after `fix-repo-layout`); `go/request-forgery` SHALL NOT be
excluded via `query-filters` because it guards every other outbound HTTP
fetch in the repository (`fix-codeql-first-sweep`, reconciled by
`fix-guards-complete-legible`).

#### Scenario: Expired accepted vulnerability
- **WHEN** an osv-scanner ignore entry passes its review-by date
- **THEN** `just security` fails until the entry is renewed with a new
  reason or removed

#### Scenario: CodeQL config limits exclusions to non-shipped paths and structured logging
- **WHEN** CI initializes CodeQL from `.github/workflows/security.yml`
- **THEN** `Initialize CodeQL` loads `.github/codeql/codeql-config.yml`
  alongside `queries: security-extended`, ignoring only `'openspec/**'`,
  `'internal/script/bench/**'`, and `'web/tests/**'`, excluding only
  `go/log-injection` with its re-enable comment, leaving `web/src/**` and
  all shipped Go packages scanned, and recording the six `internal/importfmt/` `go/request-forgery` post-merge
  UI dismissals in `DEVELOPMENT.md` (with both `go/bad-redirect-check`
  alerts cleared at source)

#### Scenario: CodeQL baseline retains request-forgery coverage and lists only the six importer dismissals
- **WHEN** CodeQL `security-extended` runs on the Go codebase after the
  two `go/bad-redirect-check` checks are completed
- **THEN** both `go/bad-redirect-check` alerts (`internal/importfmt/safe.go`
  and `internal/storage/storage.go`) clear, `go/request-forgery` remains
  enabled in `.github/codeql/codeql-config.yml`, and `DEVELOPMENT.md`
  records exactly the six `internal/importfmt/` `go/request-forgery`
  alerts for owner post-merge UI dismissal

### Requirement: Cross-tenant route matrix
A test SHALL enumerate every operation in `api/openapi-v1.json` and
call each one as tenant A against resource ids that belong to tenant B.
Tenant B's resources SHALL include at least a project, a testrun, a
testcase, an attachment, a comment, a saved filter, a dashboard, a PAT,
a user/group membership, and a webhook/notification target where those
resources exist. Every such call SHALL return 404. The response body
SHALL NOT reveal whether B's resource exists, and B's data SHALL be
byte-identical after the run. The tenant boundary is the project today
(auth-tenancy "Single middleware enforcement") and SHALL become the org
when add-orgs-tenancy lands, with the org fixtures added in that same
lane. The matrix SHALL be authenticated both as a user session and as
a PAT.

#### Scenario: Cross-tenant read
- **WHEN** tenant A's admin calls `GET` on tenant B's testrun id
- **THEN** the response is 404 with the same body shape as a request
  for a random non-existent id

#### Scenario: Cross-tenant write
- **WHEN** tenant A's admin calls `POST`/`PATCH`/`DELETE` on tenant B's
  project, comment or attachment
- **THEN** the response is 404 and tenant B's rows, blobs and audit log
  are unchanged

#### Scenario: Run on both stores
- **WHEN** the matrix runs in CI
- **THEN** it runs against SQLite and against Postgres (testcontainers),
  and both must pass

### Requirement: New routes are covered automatically
The route matrix SHALL be driven by the OpenAPI document rather than a
hand-maintained list. An operation SHALL be excluded only through an
explicit allowlist entry in the test file, with a reason (for example
an unauthenticated health endpoint or global-admin-only routes tested
elsewhere). The test SHALL fail when the OpenAPI document has an
operation that is neither exercised nor allowlisted.

#### Scenario: Unlisted new endpoint
- **WHEN** a change adds a route to the OpenAPI document and adds no
  fixture or allowlist entry for it
- **THEN** the matrix test fails, naming the operation

#### Scenario: Path parameter without a fixture
- **WHEN** a new route uses a path parameter type the matrix has no
  tenant-B fixture for
- **THEN** the test fails naming the parameter rather than skipping the
  route

### Requirement: In-tenant role and scope matrix
A second matrix SHALL verify privilege boundaries inside one tenant.
For each role (viewer, editor, maintainer, admin, service) and for
PATs minted with reduced scope sets, every operation SHALL be allowed
or denied as `auth.RoleScopes`/`auth.ProjectRoleScopes` and the
operation's required scope dictate. A denied call SHALL return 403
naming the missing scope (in-tenant), while cross-tenant calls stay
404.

#### Scenario: Viewer writes
- **WHEN** a viewer calls an operation that requires `results:write`
- **THEN** the response is 403 naming `results:write`

#### Scenario: PAT above its minter
- **WHEN** a PAT is used for an operation outside its scope set, even
  though its minter's role would allow it
- **THEN** the response is 403

### Requirement: Org-scope SQL lint
`scripts/check-org-scope.sh` (run by `just security` and CI) SHALL
fail when an sqlc query or migration-defined view that reads or writes
a tenant-owned table has no tenant predicate (`project_id`, and
`org_id` once orgs land). The exception is a query annotated with a
`-- tenancy: global — <reason>` comment. The list of tenant-owned
tables SHALL be derived from the schema (the tables that carry the
tenant column), not maintained by hand.

#### Scenario: Missing predicate
- **WHEN** a new query `SELECT * FROM test_results WHERE id = $1` is
  added
- **THEN** the lint fails, naming the query and the missing tenant
  column

#### Scenario: Justified global query
- **WHEN** a retention job's query carries
  `-- tenancy: global — retention sweeps all tenants`
- **THEN** the lint passes and lists it in its "global queries" summary

### Requirement: Matrix proves its own sensitivity
The isolation suite SHALL contain a guard test proving the matrix can
fail: with a tenant predicate deliberately bypassed (through a
test-only hook, not by editing production SQL), at least one matrix
case SHALL fail.

#### Scenario: Mutation check
- **WHEN** the test-only bypass is enabled for one store function
- **THEN** the matrix reports a cross-tenant 200, and the guard test
  asserts that failure

### Requirement: Selection criteria for new dependencies
Every new dependency SHALL meet the criteria below. Before a change adds a dependency (Go module or npm package, direct or
as a new transitive subtree) or a GitHub Action, the lane SHALL check
it against these criteria and record the result in the change's
design.md or lane report:
- **Need**: the standard library, `golang.org/x/*`, an existing
  dependency or a small amount of own code cannot do the job
  reasonably. A dependency is not added for a function you could write
  in under about 50 lines.
- **License**: on the allowlist in `docs/how-to/dependencies.md`
  (permissive licenses compatible with Apache-2.0: MIT, BSD-2/3,
  Apache-2.0, ISC, MPL-2.0 for unmodified use; OFL for fonts). GPL,
  AGPL, SSPL and licenses that are missing or unclear are rejected.
  The owner may admit ONE named package under the weak-copyleft arm of a
  dual licence (EPL-2.0) by a dated ruling, used unmodified from npm,
  recorded as a NAME-level exception in the license gate
  (`PKG_EXCEPTIONS` in `just _sec-licenses`, its reason carrying the
  ruling, the arm, the unmodified use and the shipped notice) — never by
  widening the licence string. A NAME-level exception SHALL name the
  licence it admits: the exact string `pnpm licenses list` groups the
  package under (`EPL-2.0 OR GPL-3.0-or-later` for `elkjs`; `Unknown`,
  pnpm's own word, for a package whose metadata declares none). The
  gate SHALL red on an excepted package declared under any other
  string, as it reds on a package without a ruling. A pin SHALL prove
  it: a copy of the inventory with the package's licence string changed
  reds, the real string stays green. `elkjs` (under
  `@allurereport/web-components` through `mermaid`) is the first (the
  owner's ruling of 2026-12-16).
- **Health**: maintained (a release or meaningful commit in the last
  12 months, issues being answered), more than one maintainer or
  backed by an organization, no unpatched known vulnerabilities, and
  an OpenSSF Scorecard/deps.dev score checked and noted.
- **Footprint**: the size of the transitive tree it pulls in, and
  for npm, no `install`/`postinstall` scripts. An exception must be
  explicitly allowlisted in `pnpm.onlyBuiltDependencies` with a reason.
- **Reach**: for Go, no cgo, `unsafe` or network/exec side effects at
  `init` time unless that is the package's purpose. For npm, runtime
  `dependencies` stay minimal: build and test tools go in
  `devDependencies`.

#### Scenario: Rejected license
- **WHEN** a change adds an npm package under AGPL-3.0
- **THEN** the license check in `just security` fails, naming the
  package and its license

#### Scenario: Trivial dependency
- **WHEN** a lane proposes a package for a single small helper
- **THEN** the review rejects it in favor of own code, citing this
  requirement

#### Scenario: Owner-admitted package under a dual licence's weak-copyleft arm
- **WHEN** a dependency update pulls a transitive package under
  `EPL-2.0 OR GPL-3.0-or-later` and the owner rules it admissible under
  the EPL-2.0 arm
- **THEN** the license gate carries a NAME-level exception for that
  package whose reason names the ruling, the arm, the unmodified use and
  the notice, the licence string stays closed for every other package, the
  web build ships the third-party notices naming the package under its arm
  with its copyright line and source, and a rejected-licence package
  without a ruling still reds the gate

#### Scenario: The admitted package declares another licence
- **WHEN** a later `elkjs` release declares another licence string
  (`GPL-3.0-or-later` alone, or none, which pnpm lists as `Unknown`)
- **THEN** `just security licenses` reds naming `elkjs` and the string it
  found, as it would for a package without a ruling, and only a new ruling
  on that string re-admits it

### Requirement: Mechanical dependency gates
`just security` SHALL include a license gate: `go-licenses` over the
Go modules, and `pnpm licenses list` checked against the allowlist.
PRs SHALL run GitHub's dependency-review action, which fails when a PR
adds a dependency with a HIGH+ advisory or a disallowed license, and
comments with the list of added dependencies. The `licenses/` +
`NOTICE` attribution SHALL be regenerated or checked whenever the
dependency set changes. The web build SHALL also generate its own
third-party notices from the installed production tree (`pnpm licenses
list --prod`), never hand-written: a file in `web/dist` carrying every
production dependency with its version, licence identifier, copyright
line (or the statement that none is stated), source and full licence
text (the package's own file; where it ships none, the repository's text
for that identifier, named as such, or else the identifier alone with a
statement saying so) — an owner-admitted dual-licensed package under
its arm, with its copyright line or that statement and where its source
lives — plus a one-line banner on every built JavaScript and CSS asset
pointing at it. The banner SHALL be added by the build before asset names
are hashed: its bytes SHALL be covered by every bannered asset's hashed
name, so an edited banner ships under new names and the same banner
builds the same names. The notice file itself SHALL keep its stable,
unhashed name and be served as every unhashed bundle file is
(`Cache-Control: no-cache`, revalidated on every use), so its reader
always receives the current text. The Go binary SHALL serve that file at
its stable URL as an exact bundle file (text/plain, never the SPA
history fallback), pinned by an integration test that reads the served
text and by a build-level test that builds a small project through the
real plugin.
Before invoking `actions/dependency-review-action`, the
`dependency-review` job SHALL probe
`GET /repos/{owner}/{repo}/dependency-graph/compare/{base}...{head}`
using the job's `GITHUB_TOKEN`: when GitHub answers HTTP 403 or 404
(Dependency graph with GitHub Advanced Security not enabled on a private
repository), the job SHALL emit a named `::notice::` and skip
gracefully (report-only until the repository owner enables the
setting); on HTTP 200 or any unexpected status, the action SHALL run
and gate normally (`openspec fix-ci-gates-alpha`).
 The Go-embedded static trees are the license gate's third leg.
`just security licenses` SHALL run the vendored viewer's inventory check
(`internal/reports/vendor/**`: the tree's identity, every row's presence
marker and the copyleft family strings against the checked-in inventory)
beside `go-licenses` and the pnpm allowlist. The vendored tree's notice
SHALL be generated from that inventory and served by the binary as this
requirement's web-build notice is.

#### Scenario: New dependency in a PR
- **WHEN** a PR adds a Go module
- **THEN** the dependency-review job lists it, checks its advisories
  and license, and the PR fails if either is disallowed

#### Scenario: Private repository without Dependency graph enabled skips gracefully
- **WHEN** a PR runs `dependency-review` on a private repository whose
  Dependency graph and Advanced Security setting is off and the compare
  API probe answers HTTP 403 or 404
- **THEN** the probe emits a named notice explaining the disabled
  repository setting and skips `actions/dependency-review-action`
  without failing the PR check

#### Scenario: The notices reach a browser from the running binary
- **WHEN** the built binary serves `GET /third-party-notices.txt`
- **THEN** it answers 200 as text/plain with the admitted package's
  entry (`elkjs`, `EPL-2.0 OR GPL-3.0-or-later`, the Eclipse Public
  License text) and not the SPA shell, and a binary built without the
  bundle takes the counted skip for that pin

#### Scenario: A new embedded library without a row
- **WHEN** a re-vendor changes the vendored tree and no inventory row is
  added for a library it embeds
- **THEN** `just security licenses` fails on the changed tree identity, and
  stays red until the inventory is re-made and the notice regenerated

#### Scenario: The banner's bytes are covered by the asset names
- **WHEN** the web build runs twice with the same banner text and once
  more with the text edited
- **THEN** the first two builds name every JavaScript chunk and CSS asset
  identically, the third names every one of them differently (the entry
  page's stylesheet link included), each built JavaScript and CSS asset
  carries the banner exactly once ahead of the application's own code,
  and every asset the built page or a chunk names exists in the build

#### Scenario: The notice file is revalidated, never cached as immutable
- **WHEN** a browser that stored `/third-party-notices.txt` asks for it
  again after a deploy changed its text
- **THEN** the answer carries `Cache-Control: no-cache` (never the
  `immutable` contract of `/assets/`), so the browser asked the server
  first and received the current text under the same URL

#### Scenario: Source maps stay off while the banner's hook returns no map
- **WHEN** the web build is configured with `build.sourcemap` on
- **THEN** the notices plugin refuses the build by name before anything
  is written (its hook prepends a line and returns no map: a silent
  one-line shift otherwise)

#### Scenario: A high advisory on a development-only dependency blocks the gate
- **WHEN** the dependency audit finds a HIGH or CRITICAL advisory in the web
  lockfile on a package that only a development chain imports (a test
  environment's parser, a build tool)
- **THEN** the gate blocks exactly as for a production dependency until the
  lockfile names the fixed version, and the bump changes the lockfile's
  version and integrity alone (no edit to `package.json` when the importer's
  range admits the fix)

### Requirement: Supply-chain hardening for installs
- **npm**: installs SHALL use the frozen lockfile (already the case).
  pnpm SHALL be configured with `minimumReleaseAge` of at least 3 days
  (except for packages that have a security advisory), so a hijacked
  release published minutes ago is not installed. Build scripts stay
  restricted to `onlyBuiltDependencies`.
- **Go**: builds SHALL run with `-mod=readonly`, the default
  `GOPROXY` and checksum database (`GONOSUMDB`/`GOFLAGS=-insecure` are
  never set). `replace` directives in go.mod SHALL point only to local
  in-repo paths, never to forks, unless the change justifies it.
- **Actions**: GitHub Actions SHALL be pinned by commit SHA (already
  the case) and only taken from the `actions/*`, `github/*` or
  well-known vendor organizations, unless the change justifies it.

#### Scenario: Fresh malicious release
- **WHEN** a dependency publishes a new version one hour before
  `just web install`
- **THEN** pnpm resolves the previous version, and Dependabot proposes
  the new one once it is older than the minimum release age (a minor
  or a patch: `dependabot.yml` ignores `version-update:semver-major`
  for npm, so a major is a deliberate change; a security update is
  never held back)

#### Scenario: Fork replace
- **WHEN** a change adds `replace example.com/x => github.com/someone/x-fork`
- **THEN** review rejects it unless design.md justifies it, and the
  justification names the upstream issue

### Requirement: security-audit skill
A project skill `security-audit` SHALL live at
`.agents/skills/security-audit/SKILL.md`, the canonical skill folder.
`.claude/skills/security-audit` SHALL be a relative symlink to
`../../.agents/skills/security-audit`, so Claude Code discovers the
same file. No copy is kept. The skill's description SHALL trigger on
work that touches any of:
- `internal/auth/`
- `internal/server/routes_*`
- `internal/db/migrations/`
- `internal/netguard/`
- upload/tus handling
- `internal/mcp/`
- `internal/plugin/`
- CSP/attachment-serving code
- `web/src/api/`
- any web code that renders ingested content

The skill SHALL contain:
- the Testorama threat model:
  - assets: user and org data, credentials, blobs;
  - actors: anonymous, cross-tenant user, low-role user, CI service
    principal, malicious plugin, malicious report content;
  - entry points: REST API, SPA, OIDC callback, uploads/tus, MCP,
    plugin host, outbound fetches;
- the auth checklist from the design doc (OIDC, LDAP, sessions/PATs,
  passwords, web headers/CSP, attachments, SSRF, audit logging);
- the web checklist from the web-hardening spec;
- the dependency checklist from the dependency-policy spec;
- an implementer workflow: run `just security`, triage the output,
  write the adversarial test *before* the fix, and extend the tenancy
  matrix for every new route;
- a reviewer workflow: an adversarial pass ("can tenant A read or
  change tenant B's data, can a low-privilege principal escalate, can
  ingested content run script"), where each finding carries a severity,
  a `file:line`, the attacker precondition, and a failing test or an
  exact reproduction. A finding without those SHALL be marked as
  unverified.

#### Scenario: Skill triggers on auth work
- **WHEN** a lane edits `internal/auth/oidc.go`
- **THEN** the skill's description matches the work, so the agent loads
  the checklist

#### Scenario: One file, two discovery paths
- **WHEN** `.agents/skills/security-audit/SKILL.md` is edited
- **THEN** `.claude/skills/security-audit/SKILL.md` resolves to the same
  content, and `just check committed` fails if the symlink is missing
  or broken

### Requirement: Security pass in the existing review step
There SHALL NOT be a separate security agent. When a change's diff
touches any of the skill's trigger paths, the existing fresh-context
review (AGENTS.md law #4) SHALL load the `security-audit` skill and run
its reviewer workflow in addition to the normal review. That change
SHALL NOT be committed while its HIGH/CRITICAL findings are open,
unless the user explicitly accepts them. `AGENTS.md` and the
`testorama-lane` skill SHALL document this. The built-in
`/security-review` command remains an optional ad-hoc check.

#### Scenario: Auth change review
- **WHEN** a change modifies `internal/auth/sessions.go`
- **THEN** its review loads `security-audit`, reports findings in the
  required format, and the commit waits until HIGH/CRITICAL findings
  are fixed or accepted by the user

### Requirement: LDAP checklist carried into add-ldap-auth
The skill's LDAP section SHALL require all of the following:
- filter escaping via `ldap.EscapeFilter` for every user-supplied
  value;
- LDAPS or StartTLS with certificate verification on (no
  `InsecureSkipVerify`);
- rejection of an empty password before any bind (an empty password
  makes the bind unauthenticated, which servers report as success);
- dial and search timeouts;
- one generic error for unknown user and for wrong password;
- login rate limiting through the existing limiter.

When add-ldap-auth is specced, its spec SHALL include these as
requirements.

#### Scenario: Empty-password bypass
- **WHEN** the LDAP login is called with a valid username and an empty
  password
- **THEN** it is rejected before any bind, with the same error as a
  wrong password

### Requirement: The declared projects file is read as root-owned configuration

`projects.yaml` SHALL be treated as the deployment's own
configuration, written by the config dir's owner alone: the server
SHALL only read it (no route writes it; the config import lands
`testorama.yaml` alone; `testo set project` writes the per-project
settings file), and its power (creating projects, moving them into
spaces whose grants then cover them, setting the repository every
reader's run links point at) SHALL ride the trust and the audit
trail of `testorama.yaml`. The loader SHALL read the file
defensively: bounded at one mebibyte; decoded through the document
node with every anchor, alias and merge key refused by line (no alias
is ever expanded); a declared id SHALL never be joined into a path by
the server and its grammar SHALL admit no separator. The application
SHALL land declared projects in the default org only and SHALL refuse,
writing nothing, an id another org's project carries (no cross-tenant
takeover), a virtual project's id, and a slug another row holds where
the declared row would sit. A `repo` key SHALL carry the
repository pair under the repository's own law: the loader SHALL
judge it at the load (`ParseRepoAddress`) and carry the normalized
pair, never the raw text, so no form the law refuses a maintainer is
stored from the file; the pair SHALL be written only by the
application's transaction through the route's own statement, and no
repository host SHALL ever be contacted at the load, the application
or the reload. A space move
SHALL go through the membership calls' own cores (the virtual-binding
restamp and the grant-cache drop), never a statement that skips them.
Every row the application writes SHALL be audited as `system` with
the file named.

#### Scenario: A YAML bomb is refused by line
- **WHEN** the file carries an anchor with an alias, a merge key, or more than one mebibyte
- **THEN** the load refuses naming the line (or the size) before any declaration is read, and no alias is expanded

#### Scenario: A foreign id is refused and nothing is written
- **WHEN** the file declares an id that a project of another org carries, beside a valid new entry
- **THEN** the application refuses naming the entry, the valid entry is not created, the foreign row is untouched, and the audit log carries `project.declare.rejected`

#### Scenario: A refused repository address is refused at the load
- **WHEN** a declaration carries a `repo` the address law refuses (the git remote form, a `javascript:` address, a credentialed address, a known host with the other provider)
- **THEN** the load fails naming `projects.yaml`, the line, the entry and the law's own message, nothing is stored, and nothing is fetched from any host

#### Scenario: No route writes the file
- **WHEN** the config import runs and `testo set project` writes a settings file
- **THEN** `projects.yaml` is unchanged by both

#### Scenario: A declared repository is never fetched
- **WHEN** the declared address points at a local listener that counts connections and the server boots, then reloads, with the file
- **THEN** the listener counts zero connections and the project read carries the stored pair

### Requirement: One instance setting is readable in a project
The project's effective-settings read SHALL disclose exactly one instance
setting, `cases.version_label`, to a reader who holds `project-settings:read` in
that project, and of it only the parsed key in force and the word naming its
source. It SHALL NOT disclose:

- another instance setting, by name or by value;
- the row's writer or its time;
- the stored text where it is no valid key, a flagged row alike: the read answers off;
- the value of a row flagged secret, to any reader: the read answers `null`;
- the instance's value where the project stores its own.

The instance's settings read SHALL stay refused to every project role, by that role
alone, and the effective read SHALL gain no route, scope or role. Another instance
setting SHALL join a project's read only by an amendment of this requirement that
names the setting, the members it discloses and the flag that hides its value, and
that amendment SHALL be reviewed with the security look.

#### Scenario: A viewer reads the label and nothing else
- **WHEN** the instance stores the label and other settings, and a `read:*` key
  of the project calls `GET /api/v1/settings`, then the project's effective read
- **THEN** the first answers 403; the second answers 200 with the label's value
  and source, and holds no other instance setting's name or value, no writer and
  no time; with the row sent whole the pin fails

#### Scenario: Text that is no key
- **WHEN** the instance row of that name holds a text that is no valid key
- **THEN** the read answers `""` from `global` and the text is nowhere in the
  body; with the stored text sent the pin fails

#### Scenario: A secret row
- **WHEN** the instance row is flagged secret, holding a valid key or a text that is no key
- **THEN** a viewer and an instance admin alike read `null` from `global` in the
  first case and `""` in the second; the text is nowhere in either body, and a
  manual revision is tagged in the first case and untagged in the second; with
  the flag not read, or a flagged text that is no key answered `null`, the pin fails

#### Scenario: The instance's value behind an override
- **WHEN** the project stores `label:mine` and the instance row holds `label:theirs`
- **THEN** the field carries `label:mine` from `project`, and `label:theirs` is
  nowhere in the body; with an inherited member added under an override the pin fails

#### Scenario: No access to the project
- **WHEN** a reader without the project, or the service role, calls the read
- **THEN** the first gets the 404 of an unknown project and the second a 403, and
  neither body holds the label

### Requirement: A blocking web lockfile advisory is cured by the in-range bump

A HIGH or CRITICAL npm advisory in `web/pnpm-lock.yaml` SHALL be cured
by the bump alone: the lockfile names the fixed version, made by pnpm in
a real install (`pnpm update <package>`), with `web/package.json`
unchanged whenever the range admits the fix — for an overridden package
the override IS the range. Medium and Low advisories
SHALL ride the same bump when the bump stays within the declared range;
never a major bump of a direct dependency. The install cooldown
(`minimumReleaseAge`) SHALL hold for the cure: a fix version newer than
the cooldown takes an exclusion by ruling in the spec, never silently.
An advisory whose fix lies outside the range SHALL be returned as a queue
line naming its fix version, neither forced nor baselined. The leg
SHALL also be read through `pnpm audit --audit-level=high` (`_sec-web`),
which passes with Medium and Low findings alone.

#### Scenario: The gate at the base
- **WHEN** `just _sec-deps` runs on a tree whose `web/pnpm-lock.yaml`
  names `ws@8.23.2`
- **THEN** it exits 1 and prints the two blocking lines,
  `ws@8.23.2 GHSA-25qv-j4h4-x525 HIGH` and
  `ws@8.23.2 GHSA-8862-65x6-997w HIGH`

#### Scenario: The cure at the tip
- **WHEN** the lockfile names `ws@8.23.4` and `web/package.json` is
  unchanged
- **THEN** `just _sec-deps` exits 0 with `security: no npm HIGH+
  advisories`, `just _sec-web` exits 0 with `1 low | 1 moderate`,
  `pnpm install --frozen-lockfile` answers `Already up to date`, and the
  diff outside `openspec/` names `web/pnpm-lock.yaml` alone

#### Scenario: `ws` alone reverted
- **WHEN** `ws` alone is reverted: the cured lockfile names `ws@8.23.2`
  again (it names `ws`'s version on three lines — the `packages:` key,
  jsdom's dependency line, the `snapshots:` key) and every other package
  stays at the tip
- **THEN** the gate exits 1 naming exactly the two `ws@8.23.2` HIGH
  lines, and no other

#### Scenario: The cooldown holds for the cure
- **WHEN** a package's newest in-range version is younger than
  `minimumReleaseAge` and an older in-range version is past the fix
- **THEN** the lockfile names the older version and the change carries no
  `minimumReleaseAgeExclude` entry

#### Scenario: A fix outside the range
- **WHEN** the lockfile's `glob@14.0.9` carries a Medium and a Low
  advisory whose fixes lie in 15.x and the override reads `^14.0.6`
- **THEN** the gate passes (the findings are below HIGH), the override is
  unchanged, and the advisory is returned as a queue line naming the
  override's target range

