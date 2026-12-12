# Sanitize uploaded ECharts attachment options in AttachmentChip before VChart

## Why

THE FINDING (HIGH — product security finding returned by
`openspec/changes/fix-security-browser-suite/design.md` §8; record
`~/.tmp-ci/sbs-spec-logs/`): in `web/src/components/report/AttachmentChip.vue`,
`loadText` parses uploaded `application/vnd.echarts+json` / `*.echarts.json`
attachments AND shape-probed `application/json` attachments
(`looksLikeEchartsOption`) with `JSON.parse` and feeds the raw object
through `themedEchartsOption` straight into both `<VChart>` mounts (inline
preview and fullscreen `TorFullscreen` modal) with neither `sanitizeOption`
nor `hardenTooltip`. The house's chart sanitizer (`web/src/lib/metricCharts.ts`:
`sanitizeOption`, `hardenTooltip`, `OptionUnsafeError`; 18-cell grammar
spec `web/tests/security/sanitize-option-grammar.spec.ts`) is wired today
only on dashboards (`WidgetRenderer.vue`) and metric history
(`MetricHistoryPanel.vue` via `composeOption`).

An uploader's token is semi-trusted (a CI job or ingestor): a stored
ECharts attachment option carrying an HTML `tooltip.formatter` renders for
every viewer who opens that attachment — inline in a step row, inside the
Attachments tab of a test detail, in the fullscreen modal, or in the
expanded global Attachments tab — and because ECharts defaults
`tooltip.renderMode` to `'html'` in browser DOM environments, the option
reaches `TooltipHTMLContent`'s `innerHTML` sink even when `renderMode` is
omitted.

THE LIVE MEASURE ON TIP `fd9b39ac` (`bin/testorama` built with real
embedded `web/dist`, clean SQLite+FS store on port `8982`, hostile ECharts
attachments uploaded through the real public API `POST .../results`
multipart and `POST .../artifacts`, opened in Chromium 156 under all three
shipped CSP postures; record `~/.tmp-ci/aes-spec-logs/measure-tip.{log,json}`):

- **`CSP=none` (code-level stored XSS proof):**
  - `hostile-run6.echarts.json` (inline, omitted `renderMode`, run-6
    `<img src=x onerror=...><a href="javascript:...">` formatter): **1
    injected `<img>`, 1 injected `javascript:` `<a>`, `att-run6-img-ran`
    JS executed 26× on hover, `att-run6-link-ran` JS executed 1× on click**.
  - `hostile-run6.echarts.json` (fullscreen `att-modal`): **1 injected
    `<img>`, 1 injected `javascript:` `<a>`, `att-run6-img-ran` executed
    27×, `att-run6-link-ran` executed 1×**.
  - `hostile-html.echarts.json` (inline, HTML-only formatter with no
    `EVALISH` keywords, carrying same-origin `/__beacon`, cross-origin
    `http://exfil.test/__beacon`, and `onerror` `<img>`): **3 injected
    `<img>`, 52 HTTP beacon requests fired (26 same-origin + 26
    cross-origin), `att-html-img-ran` executed 26×**.
  - `hostile-shape.json` (inline, bare `application/json` upgraded via
    `looksLikeEchartsOption`): **1 injected `<img>`, `att-shape-img-ran`
    executed 31×**.
  - `global-hostile.echarts.json` (global artifact on `#tab=attachments`
    expanded posture): **2 injected `<img>`, 26 HTTP beacons fired,
    `att-global-img-ran` executed 26×**.
- **`CSP=go` (byte-equal to shipped `uiBaseCSP`):** `script-src 'self'`
  blocks inline JS (emitting **26–52 CSP console errors** per hostile
  surface), **yet DOM injection (1–3 `<img>`, 1 `javascript:` `<a>`) and
  26 real same-origin HTTP beacon requests STILL FIRE** on
  `hostile-html.echarts.json` and `global-hostile.echarts.json` because
  `uiBaseCSP` allows `img-src 'self' data: blob:`.
- **`CSP=nginx` (byte-equal to `docker/nginx-default.conf`):** **52 HTTP
  beacon requests FIRE LIVE (26 same-origin AND 26 cross-origin to
  `http://exfil.test/__beacon`)** on `hostile-html.echarts.json` because
  split-mode nginx permits `img-src 'self' data: blob: https: http:`,
  alongside DOM injection and **26–31 CSP console errors** per hostile
  surface.
- **Benign control (`clean.echarts.json`):** `0` injected elements, `0`
  beacons, `0` JS fired, `0` console errors in all three CSP modes.

EXHAUSTIVE `VChart` AUDIT (`~/.tmp-ci/aes-spec-logs/grep-vchart.log`):
across the entire `web/src/` tree, exactly four components (five `<VChart>`
mounts) render charts — `WidgetRenderer.vue` (sanitized via
`sanitizeOption`), `MetricPlot.vue` (called by `MetricHistoryPanel.vue`,
sanitized via `composeOption` -> `sanitizeOption`, and
`ComposedResultDetail.vue`'s `plotOption`, built from numeric `[t, v]`
points only), `RunOverviewView.vue` (built from server-aggregated
`TrendPoint[]` counts), and `AttachmentChip.vue` (inline + fullscreen
mounts). **`AttachmentChip.vue` is the only `VChart` in the codebase fed
by uploader-controlled option JSON without `sanitizeOption` /
`hardenTooltip`.**

## What Changes

One product fix in `AttachmentChip.vue`'s ECharts option path, its unit
pin, and its browser security regression cells (ordered after
`fix-security-browser-suite`):

- **Ruling (`AttachmentChip.vue`, design 1):** apply the house's
  two-outcome chart grammar (`sanitizeOption`, which executes `walk` AND
  deep `hardenTooltip`) ONCE at parse time inside `loadText` for BOTH
  explicit `kind === 'echarts'` and shape-probed `looksLikeEchartsOption`
  JSON attachments, BEFORE the house's theme tokens (`textStyle`,
  `CATEGORICAL_PALETTE`) merge in `themedEchartsOption`:
  - **Accepted by grammar:** every `tooltip` object at any depth is forced
    to `{ renderMode: 'richText', confine: true }`. An attachment is a
    rendered chart specification painted onto `<canvas>` (`CanvasRenderer`
    frozen in `echartsCore.ts`), not an HTML document for a D11 sandboxed
    iframe; `renderMode: 'richText'` closes ECharts' sole registered DOM
    sink (`TooltipHTMLContent`) so HTML-only formatters render as inert
    canvas text with zero DOM injection, zero beacons, and zero CSP errors.
  - **Rejected by grammar (`OptionUnsafeError`) or adversarial nesting
    (`RangeError`):** unlike dashboard widgets or metric prefs, an
    attachment has no built-in fallback chart. The option is refused with
    a named `role="alert"` message (`data-testid="echarts-error"`,
    sentence case, no em-dash) in BOTH the inline preview and the
    fullscreen `TorFullscreen` modal; `echartsOption` stays `null`;
    `<VChart>` never mounts; `effectiveKind` and `hasRenderedView` keep
    the `Source code` toggle (`CodeViewer`, inert text) and download
    action available so the reader can safely inspect the raw JSON.
  - **Theme merge & `href` reset:** `themedEchartsOption` merges only the
    house's own theme defaults (`textStyle.color`, `CATEGORICAL_PALETTE`)
    after sanitization (with a non-array guard on `opt.textStyle` and no
    `tooltip` override). `watch(href)` resets `echartsOption`,
    `echartsError`, `sourceMode`, and bumps `seq` so reused chips and
    racing loads never leak option or error state across attachments.
- **Unit pin (`web/tests/attachmentEchartsSanitize.spec.ts`):** mounts
  `AttachmentChip` against hostile `EVALISH`, prototype-pollution,
  deep-nesting, HTML-only (top-level, per-series, `axisPointer`, omitted
  and explicit `renderMode: 'html'`), shape-probed `application/json`,
  fullscreen modal, `href`-switch, and benign control fixtures; proves
  theme tokens still apply after sanitization and plain non-chart JSON
  is untouched.
- **Browser security cells (`web/tests/security/{probe-init.js,security.e2e.ts}`):**
  ordered after `fix-security-browser-suite` lands (implementation lane
  rebases on its repaired harness). Pins both sanitizer legs (`EVALISH`
  refusal and HTML-only `hardenTooltip` canvas `richText` closure, plus
  shape-probed `application/json`) across `CSP=none`, `CSP=go`, and
  `CSP=nginx` with zero DOM injection, zero beacons (same-origin and
  cross-origin), zero JS execution, and zero CSP console errors.
- **Standing controls:** `web/tests/security/sanitize-option-grammar.spec.ts`
  (18/18) stays untouched; `web/tests/journey/attachments.e2e.ts` and
  `web/tests/journey/report-attachments-sheet.e2e.ts` stay green.

## What does NOT change

- **Dashboards & metric history:** `WidgetRenderer.vue`, `dashboardCharts.ts`,
  `MetricHistoryPanel.vue`, `MetricPlot.vue`, `RunOverviewView.vue`, and
  `echartsCore.ts` are not edited.
- **Shared sanitizer library (`web/src/lib/metricCharts.ts`) & grammar
  spec (`sanitize-option-grammar.spec.ts`):** untouched here. Three
  measured sanitizer-library hardening gaps (deep-nesting stack cap /
  quadratic path copy, non-recursive `hardenedTooltip`, and canvas
  `image://` offscreen image URLs) are returned in design §8 with proof
  and owner.
- **HTML/SVG attachment sandboxing, server serving policy, and CSP
  strings:** untouched.

## Impact

- **Zones:** `web/src/components/report/AttachmentChip.vue` (option path
  only), `web/tests/attachmentEchartsSanitize.spec.ts` (new),
  `web/tests/security/{probe-init.js,security.e2e.ts,README.md}` (rebased
  after `fix-security-browser-suite`), and
  `openspec/changes/fix-attachment-echarts-sanitize/specs/security/spec.md`.
- **Specs affected:** `security` MODIFIED once (`Ingested content is
  untrusted`, assembled via `build-deltas.py --root`, **0 lost words**,
  disjoint from `fix-security-browser-suite`'s delta on `Browser-driven
  security regressions run in CI`). `web-ui-reports` owes no delta (the
  Attachments tab delegates to the shared `AttachmentChip` viewer and its
  letter does not move).
- **Reviews owed:** fresh-context code review AND UI review (A18: edits
  `AttachmentChip.vue`, moving attachment tooltips to canvas `richText`
  and adding the refusal alert state in inline and fullscreen views).
