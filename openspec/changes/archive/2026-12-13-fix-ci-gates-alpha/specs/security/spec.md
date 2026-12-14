# security Specification (delta)

## MODIFIED Requirements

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
  authenticated with a PAT, Trivy image scan of the Dockerfile build,
  and Trivy config scan of the Dockerfiles and compose examples.
- **Weekly + PR** (reporting to code scanning): CodeQL for `go` and
  `javascript-typescript` with the `security-extended` suite, and
  OpenSSF Scorecard (weekly only).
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

### Requirement: Mechanical dependency gates
`just security` SHALL include a license gate: `go-licenses` over the
Go modules, and `pnpm licenses list` checked against the allowlist.
PRs SHALL run GitHub's dependency-review action, which fails when a PR
adds a dependency with a HIGH+ advisory or a disallowed license, and
comments with the list of added dependencies. The `licenses/` +
`NOTICE` attribution SHALL be regenerated or checked whenever the
dependency set changes.
Before invoking `actions/dependency-review-action`, the
`dependency-review` job SHALL probe
`GET /repos/{owner}/{repo}/dependency-graph/compare/{base}...{head}`
using the job's `GITHUB_TOKEN`: when GitHub answers HTTP 403 or 404
(Dependency graph with GitHub Advanced Security not enabled on a private
repository), the job SHALL emit a named `::notice::` and skip
gracefully (report-only until the repository owner enables the
setting); on HTTP 200 or any unexpected status, the action SHALL run
and gate normally (`openspec fix-ci-gates-alpha`).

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
