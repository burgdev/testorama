# security Specification (delta)

## MODIFIED Requirements

### Requirement: Ref grammars hold under the standing attack table
The repository SHALL carry attack tables (files refs, tracker names,
project segments, stored widget options) covering %-encodings, path
normalization, traversal, suffix tricks, backslashes, unicode folds,
null bytes and overlong UTF-8 — each row declaring its honest answer
class, with byte-identity to the canonical miss where applicable and
over-blocking guards (legitimate refs still serve). Storage keys and JSON upload filenames SHALL obey the same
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
guard the analysis cannot model across transports or struct fields (the
six `go/request-forgery` importer alerts guarded by `netguard.Guard`,
`guardedImportClient`, and `importfmt.underRoot`, plus the two
`go/bad-redirect-check` `*Server` taint smears in `storage.ValidateKey`
and `importfmt.safeRel`) SHALL be dismissed by the owner in GitHub Code
Scanning UI after merge (PR-only alerts cannot be dismissed before merge)
and documented alongside the CodeQL config in `DEVELOPMENT.md`
(`Security gates`, the active docs location after `fix-repo-layout`)
(`fix-codeql-first-sweep`).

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
  all shipped Go packages scanned, and recording the eight post-merge UI
  dismissals in `DEVELOPMENT.md`
