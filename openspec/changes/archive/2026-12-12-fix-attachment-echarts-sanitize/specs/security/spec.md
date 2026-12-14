# security Specification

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
