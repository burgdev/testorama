# Design — fix-attachment-echarts-sanitize

Security product fix (HIGH) closing stored XSS and beacon exfiltration in
`web/src/components/report/AttachmentChip.vue` when rendering uploaded
ECharts JSON attachments. Code is cited by symbol, not line number; test
mechanics that realize each pin are the implementer's (A4). Because this
change edits `AttachmentChip.vue` (switching attachment tooltips to canvas
`richText` and adding the refusal alert in inline and fullscreen views),
both code review and UI review are owed (A18).

## 0. The measure's rig & red oracle (tip `fd9b39ac`; `~/.tmp-ci/aes-spec-logs/`)

Measured on a fresh clone of `design-testorama-allure-architecture` at
`fd9b39ac` with `bin/testorama` built cleanly from `fd9b39ac` (real
embedded `web/dist`, `web/node_modules` symlinked — zero install), clean
SQLite + filesystem store on `127.0.0.1:8982`, Chromium 156, and hostile
attachments uploaded through the real public API (`POST
/api/v1/projects/demo/testruns/{id}/results` multipart and `POST
/api/v1/projects/demo/testruns/{id}/artifacts`). Each document response
was verified byte-equal to the three CSP postures (`go` = `uiBaseCSP` in
`internal/server/routes_ui.go`; `nginx` = `add_header
Content-Security-Policy` in `docker/nginx-default.conf`; `none` = header
stripped). Record: `measure-tip.log`, `measure-tip.json`.

| Attachment & surface | CSP | Injected `<img>` / `<a>` | HTTP beacons fired | JS probes fired | CSP console errors |
|---|---|---|---|---|---|
| `hostile-run6.echarts.json` (inline, omitted `renderMode`) | `none` | 1 / 1 | 0 | `att-run6-img-ran`: 26, `att-run6-link-ran`: 1 | 0 |
| `hostile-run6.echarts.json` (fullscreen `att-modal`) | `none` | 1 / 1 | 0 | `att-run6-img-ran`: 27, `att-run6-link-ran`: 1 | 0 |
| `hostile-html.echarts.json` (inline, HTML-only, no `EVALISH`) | `none` | 3 / 0 | 52 (26 same + 26 cross) | `att-html-img-ran`: 26 | 0 |
| `hostile-shape.json` (inline, bare `application/json`) | `none` | 1 / 0 | 0 | `att-shape-img-ran`: 31 | 0 |
| `global-hostile.echarts.json` (`#tab=attachments` expanded) | `none` | 2 / 0 | 26 (same) | `att-global-img-ran`: 26 | 0 |
| `hostile-run6.echarts.json` (inline / fullscreen) | `go` | 1 / 1 | 0 | 0 | 27 / 28 |
| `hostile-html.echarts.json` (inline) | `go` | 3 / 0 | 26 (same-origin) | 0 | 52 (26 `img-src` + 26 `script-src`) |
| `hostile-shape.json` / `global-hostile.echarts.json` | `go` | 1 / 0 ; 2 / 0 | 0 ; 26 (same-origin) | 0 | 31 ; 26 |
| `hostile-html.echarts.json` (inline) | `nginx` | 3 / 0 | **52 (26 same + 26 cross-origin)** | 0 | 26 (`script-src`) |
| `hostile-run6` (inline/fs) / `hostile-shape` / `global-hostile` | `nginx` | 1/1 ; 1/0 ; 2/0 | 0 ; 0 ; 26 | 0 | 27/28 ; 31 ; 26 |
| `clean.echarts.json` (benign control, inline) | all 3 | 0 / 0 | 0 | 0 | 0 |

Three findings stand out from the measure:
1. **Default HTML mode:** omitting `tooltip.renderMode` is sufficient to
   exploit; ECharts resolves `renderMode: 'auto'` to `'html'` in DOM.
2. **Real exfiltration under shipped CSP:** `go` (`img-src 'self' data:
   blob:`) still fires same-origin `<img>` requests (26×), and `nginx`
   (`img-src 'self' data: blob: https: http:`) fires **cross-origin
   exfiltration beacons live** (26× to `http://exfil.test/__beacon`).
3. **Every `AttachmentChip` surface is live:** inline step/detail preview,
   `TorFullscreen` modal, shape-probed `application/json`, and expanded
   global Attachments tab all feed the same unsanitized `echartsOption`.

## 1. Ruling: harden-on-accept, refuse-on-unsafe (D11 & attachment nature)

**Design basis.** `D11` (`add-security-gates/design.md` §D11, codified in
`openspec/specs/security/spec.md` "Ingested content is untrusted") allows
inline HTML ONLY inside a sandboxed iframe (`sandbox` with no
`allow-same-origin` and no `allow-scripts` by default); every other
ingested artifact MUST render without injecting HTML or script into the
SPA DOM. An ECharts attachment is a JSON chart specification rendered onto
`<canvas>`, NOT an HTML document: `web/src/lib/echartsCore.ts` freezes
`REGISTERED` to `CanvasRenderer` + five chart types + five components
(`TooltipComponent` included; `SVGRenderer`, `ToolboxComponent`, and
`TitleComponent` excluded and pinned out by `echartsCore.spec.ts`). A full
grep of `node_modules/echarts/lib/` confirms `TooltipHTMLContent`
(`innerHTML`) is the ONLY DOM/HTML sink reachable in `REGISTERED`.

**Ruling — two-outcome house grammar (never iframe, never strip-and-guess,
never synthetic fallback):**
Route every parsed ECharts attachment option in `AttachmentChip.vue`
through `sanitizeOption` (imported from `@/lib/metricCharts`, alongside
`OptionUnsafeError`), ONCE at parse time inside `loadText`, for BOTH
explicit `kind === 'echarts'` (`application/vnd.echarts+json`,
`*.echarts.json`) AND shape-probed `kind === 'text'` (`application/json`
matching `looksLikeEchartsOption`), strictly BEFORE `themedEchartsOption`
merges the house's chart theme:

1. **Path A — Accepted by `sanitizeOption` (hardened canvas render):**
   `sanitizeOption` runs `walk` (validating plain JSON-safe object, zero
   `EVALISH` strings, zero `UNSAFE_KEYS`, finite numbers) and then
   `hardenTooltip` (deeply forcing `{ renderMode: 'richText', confine:
   true }` on every `tooltip` object at any depth, replacing non-object
   or array `tooltip` values, and inserting a hardened `tooltip` when
   absent). Under `renderMode: 'richText'`, ECharts routes exclusively to
   `TooltipRichContent` (ZRender `<canvas>` `TSpan` graphics — zero DOM
   `innerHTML`). HTML-only formatters (like `hostile-html.echarts.json`)
   therefore paint as inert literal text on canvas: zero injected DOM,
   zero same-origin or cross-origin image requests, zero script execution,
   zero CSP console errors, and zero regression on legitimate charts.
2. **Path B — Rejected by `sanitizeOption` (`OptionUnsafeError`) or
   stack overflow on adversarial nesting (`RangeError`) (honest refusal):**
   Unlike `WidgetRenderer` (which falls back to a server-queried built-in
   chart) or `MetricHistoryPanel` (which falls back to an auto-proposed
   default pref), **an uploaded chart attachment has no built-in fallback
   chart** — its JSON is the entire artifact. On `OptionUnsafeError` or
   `RangeError`:
   - `echartsOption` MUST remain `null` (`<VChart>` never mounts);
   - `echartsError` MUST be set to a clear, sentence-case, em-dash-free
     named refusal reason (e.g., `Chart attachment cannot be rendered:
     unsafe option (${err.message})` for `OptionUnsafeError`, and `Chart
     attachment cannot be rendered: option nesting exceeds safe
     validation depth` for `RangeError`);
   - `effectiveKind` MUST return `'echarts'` whenever `echartsOption` OR
     `echartsError` is set, and `hasRenderedView` MUST check
     `effectiveKind` (not `kind` alone), so BOTH declared and
     shape-probed unsafe charts surface the same named refusal alert AND
     keep the `Source code` toggle (`CodeViewer`, inert text) and download
     button available;
   - Both the inline preview (`att-preview-echarts`) AND the fullscreen
     modal (`att-modal`) MUST render `<p class="att-text-err" role="alert"
     data-testid="echarts-error">{{ echartsError }}</p>` when
     `effectiveKind === 'echarts' && !sourceMode && echartsError` (before
     any raw `CodeViewer` fallback in the modal), while toggling
     `sourceMode` switches cleanly to inert `CodeViewer` source;
   - Plain `application/json` attachments where `looksLikeEchartsOption`
     returns `false` never enter `sanitizeOption`, keep `effectiveKind ===
     'text'`, and render untouched in `CodeViewer`.
3. **Theme merge AFTER sanitization (`themedEchartsOption`):**
   `themedEchartsOption` reads the already-sanitized `echartsOption` and
   merges ONLY the house's own theme defaults (`textStyle.color` and
   `color: CATEGORICAL_PALETTE[dark ? 'dark' : 'light']`) beneath `opt`
   (user-set `textStyle` / `color` still win key-by-key; guard
   `!Array.isArray(opt.textStyle)` so an array `textStyle` is never
   spread). The theme merge carries zero user data and MUST NOT write or
   overwrite `tooltip`, so every `tooltip` in `themedEchartsOption` keeps
   `renderMode: 'richText'` and `confine: true` across light/dark flips.
4. **Reset on `href` change (`watch(href)`):** clear `echartsOption`,
   `echartsError`, and `sourceMode`, and bump `seq` alongside `urlSeq` so
   reused chips and in-flight fetches never leak state across attachments.
   Keep `JSON.parse` and `sanitizeOption` in separate `try/catch` blocks
   so an unexpected non-sanitizer error is never misreported as malformed
   JSON.

## 2. Exhaustive audit of every `VChart` consumer in `web/src/`

Grep proof (`~/.tmp-ci/aes-spec-logs/grep-vchart.log`: `rg -n
"VChart|vue-echarts|echarts/core|initChart|setOption" web/src/`):

| Component | `<VChart>` mounts | Option source | Sanitized? | Verdict |
|---|---|---|---|---|
| `WidgetRenderer.vue` | 1 | Built-in `dashboardCharts.ts` + stored `widget.option` | Yes (`sanitizeOption`, `OptionUnsafeError` fallback) | Covered (pinned by `fix-security-browser-suite`) |
| `MetricPlot.vue` via `MetricHistoryPanel.vue` | 1 (shared) | Stored metric chart pref + API series | Yes (`composeOption` -> `sanitizeOption`, `dataText`) | Covered |
| `MetricPlot.vue` via `ComposedResultDetail.vue` (`plotOption`) | same 1 | Numeric `[t, v]` points + `mh.ref.unit` (yAxis name) | Not arbitrary option JSON | Safe (LOW `richText` backlog in `fix-security-browser-suite` §8) |
| `RunOverviewView.vue` | 1 | `verdictTrendOption(trendPoints)` (server counts) | Not arbitrary option JSON | Safe (same LOW backlog in `fix-security-browser-suite` §8) |
| `AttachmentChip.vue` | 2 (inline + modal) | Uploaded attachment JSON (`vnd.echarts+json` / `*.echarts.json` / shape-probed `application/json`) | **NO** | **THIS CHANGE (sole gap)** |

## 3. Verification plan & ordering with `fix-security-browser-suite`

1. **Unit pin (`web/tests/attachmentEchartsSanitize.spec.ts`, standalone):**
   zero dependency on `fix-security-browser-suite`; mounts `AttachmentChip`
   with a `VChart` stub recording its `:option` prop and covers every
   attack shape, theme merge order, refusal copy/escape hatch, fullscreen
   modal error, shape-probe path, plain JSON not over-blocked, and `href`
   reset.
2. **Untouched grammar control:** `web/tests/security/sanitize-option-grammar.spec.ts`
   (18/18) runs unmodified before and after.
3. **Security browser e2e cells (`web/tests/security/{probe-init.js,security.e2e.ts}`):**
   **ORDERING RULING:** `fix-security-browser-suite` lands FIRST (it
   repairs `serve-src.mjs`'s `import.meta.env`, symlinked `/nm/` sandbox,
   and `/public/`, aligns `probe-init.js` schemas, and introduces the
   live canvas ZRender `TSpan` check). This change's implementation lane
   rebases onto the landed `fix-security-browser-suite` tip and extends
   `probe-init.js` + `security.e2e.ts` with three attachment ECharts
   fixtures on `run-probe` (`att-echarts-run6`, `att-echarts-html` with
   same-origin + cross-origin `<img>` beacons + `onerror` and per-series
   HTML tooltip, and `att-echarts-shape` bare `application/json`) tested
   across **`CSP=none`, `CSP=go`, and `CSP=nginx`** (all three, because
   `nginx` leaks cross-origin image beacons).
   **Contingency (if urgent security ship precedes `fix-security-browser-suite`):**
   do NOT patch `serve-src.mjs` from this zone; ship the unit pin plus a
   real-server Playwright security cell against the built binary (same
   real-API upload path as `attachments.e2e.ts` / `xss.e2e.ts`), and fold
   the `serve-src.mjs` 3-CSP matrix cell into `security.e2e.ts` once
   `fix-security-browser-suite` lands.
4. **Standing journey controls:** `web/tests/journey/attachments.e2e.ts`
   (`chart.echarts.json` renders live canvas in chip + fullscreen) and
   `web/tests/journey/report-attachments-sheet.e2e.ts` (Attachments tab
   expanded chip, touch floors, axe `button-name`) MUST stay green.

## 4. Visual & copy posture (A18)

- **UI review owed:** edits `AttachmentChip.vue`, changes attachment
  tooltips from HTML DOM to canvas `richText` (`confine: true`), and
  renders refusal alerts in inline + fullscreen views.
- **Tokens & copy (`testorama-design`):** refusal alert reuses existing
  `.att-text-err` (`--color-intent-danger-text`, `--tor-text-xs`,
  `role="alert"`), sentence case, zero em-dashes, no new CSS tokens or
  breakpoints. Visual pairs: before/after (benign chart tooltip in
  light/dark + refused attachment inline/fullscreen + source-view toggle,
  desktop 1440 and phone 390).

## 5. The pins and their mutants (A4)

| # | Surface / file | What the cell pins | Mutant that reds |
|---|---|---|---|
| U1 | `attachmentEchartsSanitize.spec.ts` | Declared `vnd.echarts+json` carrying run-6 `EVALISH` formatter, `=>`, `eval(`, or `__proto__`/`constructor`/`prototype` key is refused: `echarts-error` visible (`role="alert"`), `<VChart>` absent in inline AND fullscreen, `Source code` toggle renders raw JSON via `CodeViewer` | bypass `sanitizeOption` in `AttachmentChip.loadText` -> `<VChart>` mounts with raw hostile option, `echarts-error` absent (red) |
| U2 | `attachmentEchartsSanitize.spec.ts` | HTML-only formatter (no `EVALISH`) with omitted `renderMode`, explicit `renderMode: 'html'`, per-series `series[].tooltip`, and `axisPointer.tooltip` passes `sanitizeOption` -> `<VChart>` receives `renderMode: 'richText'` and `confine: true` at EVERY tooltip depth | bypass `hardenTooltip` (pass `walk`-only or raw `json`) -> `renderMode` stays `'html'` / `undefined` (red) |
| U3 | `attachmentEchartsSanitize.spec.ts` | Shape-probed `application/json` (`looksLikeEchartsOption` true): HTML-only hardens to `richText`; `EVALISH` / `__proto__` refuses with `echarts-error` + `Source code` toggle visible (`hasRenderedView` tracks `effectiveKind`); plain non-chart JSON (`{ name: "fn", note: "function x" }`) stays `text` with no refusal | skip `sanitizeOption` on the `kind === 'text'` branch -> raw option reaches `<VChart>` (red); drop `effectiveKind` on `hasRenderedView` -> source switch missing on refused shape-probed JSON (red) |
| U4 | `attachmentEchartsSanitize.spec.ts` | Theme merge runs AFTER sanitization: `themedEchartsOption` carries `textStyle.color` and `CATEGORICAL_PALETTE` for light AND reactive dark flip, user `textStyle` wins key-by-key, non-array `textStyle` guarded, and `tooltip.renderMode === 'richText'` + `confine === true` survive flips | merge theme BEFORE or drop theme defaults -> missing palette/color or stale scheme on dark flip (red) |
| U5 | `attachmentEchartsSanitize.spec.ts` | Deep nesting (`RangeError`) fails closed to `echarts-error` with no `<VChart>` mount and no stuck `echarts-loading`; non-object JSON (`[1,2]`) fails closed to `echarts-error` | remove `RangeError` handling -> unhandled rejection / stuck `echarts-loading` (red) |
| U6 | `attachmentEchartsSanitize.spec.ts` | Changing `href` resets `echartsOption`, `echartsError`, and `sourceMode` (switching from hostile to clean chart renders clean chart, and vice versa) | drop `echartsOption`/`echartsError` reset in `watch(href)` -> stale refusal or stale chart persists (red) |
| E1 | `security.e2e.ts` (post-`fix-security-browser-suite`) | `att-echarts-run6` under `CSP={none,go,nginx}`: `echarts-error` (`role="alert"`) visible, zero `<canvas>` mounted, zero injected `<img>`/`<a>`, zero beacons, zero JS fired, zero CSP console errors | bypass `sanitizeOption` in `AttachmentChip.vue` -> `<canvas>` mounts, `<img>` + `javascript:` `<a>` injected, `att-run6-img-ran` fires under `none` and CSP errors fire under `go`/`nginx` (red) |
| E2 | `security.e2e.ts` (post-`fix-security-browser-suite`) | `att-echarts-html` (HTML-only + same/cross-origin `<img>` beacons + `onerror` + per-series HTML tooltip) under `CSP={none,go,nginx}`: `<canvas>` renders, hover paints visible ZRender `TSpan` (`z >= 60`), `renderMode === 'richText'`, `confine === true`, zero injected `<img>`, zero same-origin AND zero cross-origin `/__beacon` requests, zero JS fired, zero CSP errors | bypass `hardenTooltip` (keeping `walk()`) -> `renderMode: 'html'`, 3 `<img>` injected, 52 beacons fired under `none` and `nginx`, 26 same-origin beacons under `go`, JS fires under `none` (red) |
| E3 | `security.e2e.ts` (post-`fix-security-browser-suite`) | `att-echarts-shape` (`application/json` shape-probed) under `CSP={none,go,nginx}`: HTML-only hardens on canvas with zero DOM/beacons/CSP errors; `EVALISH` refuses with `echarts-error` | skip sanitization on shape-probed `kind === 'text'` path -> DOM injection + JS/CSP failure (red) |
| G1 | `sanitize-option-grammar.spec.ts` | 18/18 standing grammar cells untouched and green | none (untouched control) |
| J1 | `attachments.e2e.ts` | `chart.echarts.json` opens and renders non-zero `<canvas>` in chip + fullscreen | breaking benign chart render or theme merge reds journey |
| J2 | `report-attachments-sheet.e2e.ts` | Global Attachments tab sheet/plane, axe `button-name` = 0, touch floors | breaking chip verbs or expanded posture reds journey |
| L1 | Web gates (`token-lint.sh`, `glyphLaw`, `designSystemLaw`, `reportTypeFloor`, `attachmentChipVerbs`) | Zero token/law/verb-name regressions | introducing raw color/font/verb regression reds gate |

## 6. The hazards

- **Sanitizer cost on large options (measured at `TEXT_CAP_BYTES = 512 KiB`,
  `~/.tmp-ci/aes-spec-logs/bench-sanitize.log`):**
  - 469.6 KiB numeric series (23,000 `[ts, val]` points): median **20.66 ms**.
  - 490.0 KiB string-heavy chart (12,000 category labels): median **4.06 ms**.
  - Calling `sanitizeOption` ONCE in `loadText` (never inside the
    `themedEchartsOption` computed) keeps theme flips at **0 ms** and
    avoids mutating `echartsError` inside a computed property.
  - Adversarial deep nesting inside 512 KiB: depth 5,000 (30 KiB) took
    **117.84 ms** and depth 6,000 (36 KiB) threw **`RangeError: Maximum
    call stack size exceeded`** in `walk()`. Catching `RangeError` in
    `loadText` fails closed locally; fixing `walk()`'s depth bound in
    `metricCharts.ts` is returned in §8.
- **False positives on English `"function"` & reader escape hatch:**
  `EVALISH` matches `\bfunction\b` anywhere in strings (measured:
  `{"title":{"text":"Latency as a function of load"}}` throws
  `OptionUnsafeError`). The refusal copy MUST explain plainly why the
  chart was refused (`role="alert"`, `data-testid="echarts-error"`,
  sentence case, no em-dash, interpolated via `{{ }}` never `v-html`), and
  `Source code` (`CodeViewer`) + `Download` MUST stay reachable on both
  declared and shape-probed attachments so the reader is never locked out
  of legitimate JSON bytes.
- **Separate `try/catch` blocks:** keep `JSON.parse` and `sanitizeOption`
  in distinct `try/catch` blocks so unexpected errors are never masked as
  `"Invalid JSON"`.
- **Fullscreen modal parity:** without an explicit `echartsError` branch
  in `TorFullscreen` before `v-else-if="text"`, opening fullscreen on a
  refused chart silently skips the refusal alert.
- **Never weaken `web/tests/security/` coordination:** never edit
  `serve-src.mjs` from this change; rebase onto `fix-security-browser-suite`
  before adding E1–E3 to `probe-init.js` and `security.e2e.ts`.

## 7. The zones (disjoint)

- **Z1 (`AttachmentChip` option path + unit pin):**
  `web/src/components/report/AttachmentChip.vue` (`loadText`,
  `themedEchartsOption`, `effectiveKind`, `hasRenderedView`,
  `watch(href)`, fullscreen `echartsError` branch),
  `web/tests/attachmentEchartsSanitize.spec.ts` (new).
- **Z2 (`web/tests/security/`, ordered AFTER `fix-security-browser-suite`
  lands):** `web/tests/security/probe-init.js`,
  `web/tests/security/security.e2e.ts`, `web/tests/security/README.md`.
- **Z3 (delta):**
  `openspec/changes/fix-attachment-echarts-sanitize/specs/security/spec.md`.
- **Not touched:** `web/src/components/dashboards/**`,
  `web/src/lib/metricCharts.ts`, `web/src/lib/echartsCore.ts`,
  `web/tests/security/sanitize-option-grammar.spec.ts`,
  `web/tests/security/serve-src.mjs`, `internal/**`, `docker/**`.

## 8. Returned, never absorbed (each with proof and owner)

1. **`web/src/lib/metricCharts.ts` `walk()` missing depth cap & quadratic
   path copies (MEDIUM — shared sanitizer DoS hardening).** Proof
   (`~/.tmp-ci/aes-spec-logs/bench-sanitize.log`): depth 5,000 (30 KiB)
   spends 117.84 ms copying `[...path, k]`; depth 6,000 (36 KiB, well
   below 512 KiB `TEXT_CAP_BYTES`) throws `RangeError: Maximum call stack
   size exceeded`. `AttachmentChip` catches `RangeError` locally, while
   `WidgetRenderer` and `MetricHistoryPanel` rethrow non-`OptionUnsafeError`
   exceptions. **Owner:** new dedicated change
   `harden-metric-charts-sanitizer` (add explicit depth cap throwing
   `OptionUnsafeError`, mutable push/pop path array, unit pins).
2. **`web/src/lib/metricCharts.ts` `hardenedTooltip()` non-recursive
   spread & canvas `image://` / external-image-URL loads (LOW–MEDIUM —
   shared sanitizer defense-in-depth).** Proof
   (`~/.tmp-ci/aes-spec-logs/bench-sanitize.log` & `node_modules/echarts/lib/`
   audit): (a) `hardenedTooltip` performs `{ ...v }` without recursing
   `hardenAll`, leaving nested `{ tooltip: { axisPointer: { tooltip: {
   renderMode: 'html' } } } }` unhardened; (b) `CanvasRenderer` (`ZRImage`)
   loads `symbol: 'image://http://...'`, `legend.icon: 'image://...'`,
   `dataZoom.handleIcon: 'image://...'`, and `backgroundColor: { image:
   'http://...' }` via offscreen `Image` fetches (zero DOM injection and
   zero JS execution; blocked cross-origin under `go` `uiBaseCSP`, but
   allowed under `nginx` split-mode `img-src ... http: https:`).
   **Owner:** same `harden-metric-charts-sanitizer` change (recurse
   `hardenAll` inside `hardenedTooltip`; rule on external `image://` /
   `backgroundColor.image` URLs against legitimate `data:`/`path://`
   usage).
3. **Built-in cartesian charts without explicit `renderMode: 'richText'`**
   (`dashboardCharts.ts` `renderPlot` without `opts.measure`,
   `ComposedResultDetail.vue` `plotOption`) — already returned in
   `fix-security-browser-suite` §8 item 2; same owner (future
   dashboard/security hardening backlog).

## 9. The delta basis

- `openspec/changes/fix-attachment-echarts-sanitize/specs/security/spec.md`
  modifies ONE requirement in `openspec/specs/security/spec.md`:
  `Ingested content is untrusted` — assembled via `build-deltas.py --root`
  as a pure addition preserving 100% of existing requirement and scenario
  wording (**0 lost words**, 0 lost runs; +3 scenarios covering hostile
  `EVALISH`/prototype-pollution refusal, HTML-only `hardenTooltip` canvas
  `richText` closure across `CSP={none,go,nginx}`, and benign control
  preservation). Modifying `Ingested content is untrusted` (D11's own
  requirement) avoids any conflict with `fix-security-browser-suite`'s
  concurrent delta on `Browser-driven security regressions run in CI`.
- `openspec/specs/web-ui-reports/spec.md`: **no delta owed.** Its
  Attachments tab requirement already specifies that global attachments
  render via the shared `AttachmentChip` viewer, and its pick, sheet,
  verb-name, and touch-floor laws do not move.
