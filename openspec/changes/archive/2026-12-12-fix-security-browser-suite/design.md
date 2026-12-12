# Design — fix-security-browser-suite

Single-surface change repairing the five red cells of the browser-driven
security suite (`web/tests/security/security.e2e.ts`) surfaced by the
first full CI run on `burgdev/testorama#1`. Code is cited by symbol, not
line number; test mechanics that realise each pin are the implementer's
(A4). Diff under `web/src/` is empty: no pixel moves, so code review
alone is owed (A18).

## 0. The measure's rig (tip `3c053465`; `~/.tmp-ci/sbs-spec-logs/`)

Measured on a fresh clone of `design-testorama-allure-architecture` at
`3c053465` (identical to worktree tip `8d61cae4` everywhere outside
`openspec/FOLLOWUPS.md`), with `web/node_modules` symlinked to the
worktree's (no install), Chromium 156.0.8078.4, single worker on port
8981 (`TOR_SEC_PORT=8981`), and `gh run view --job 150599210857 --log`:

- **CI baseline (`gh-job-150599210857.log`):** 5 failed, 3 passed.
  Cells 1–3 (`href-sink` × `{go, nginx, none}`) timed out at 15 s on
  `a[href="https://example.test/report"]`; cells 4–5
  (`tooltip.formatter` × `{none, go}`) timed out at 30 s on
  `[data-testid="widget-w-hostile"]`; cells 6–8 (standing CSP) passed.
- **Unmodified tip on port 8981 (`tip-five-cells.txt`, `tip-csp-cells.log`):**
  reproduced all 5 reds and all 3 greens individually. Against real
  `node_modules`, every one of the 5 red cells threw the same error in
  browser console before mount: `TypeError: Cannot read properties of
  undefined (reading 'DEV')` at `registerKey` (`components/ui/keys.ts`)
  called by `installGlobalKeys` during `App.vue` `setup()` (`#app` HTML
  length 22 bytes, `window.__probeCalls.length === 0`). Against the
  symlinked clone `node_modules`, `/nm/` additionally returned `403
  Forbidden` on every package import before `App.vue` even loaded.
- **Vitest unit baseline (`vitest-sanitize-grammar.log`):**
  `tests/security/sanitize-option-grammar.spec.ts` passed 18/18.
- **Layered probes (`diag-probe-none.txt`, `diag-hover.txt`,
  `diag-canvas.txt`, `diag-zr2.log`, plus in-memory mutant probes):**
  peeled each failure layer behind the `import.meta.env` crash and
  verified both clean passes (zero console errors) and red mutants
  (`drop-safehref`, `drop-sanitize`, `drop-harden`) without editing
  tracked product files.

**Verdict: STALE (harness, world, selectors) — NOT a real security hole
on the two tested surfaces.** Both product guards (`safeHref` in
`TestRunReportView`; `sanitizeOption` + `hardenTooltip` in
`WidgetRenderer` and `metricCharts`) enforce their contracts on tip.

## 1. Transform server: `import.meta.env`, symlink sandbox, public assets

**Finding.** `serve-src.mjs` transpiles `.vue` and `.ts` directly via
`vue/compiler-sfc` and `typescript` without Vite. Five files under
`web/src/components/ui/` (`keys.ts`, `TorPopover.vue`,
`TorEntityId.vue`, `TorFilterBar.vue`, `TorDetailHeader.vue`) now read
`import.meta.env.DEV`; `keys.ts`'s `registerKey` runs unconditionally
inside `App.vue`'s `setup()`, aborting mount on every route. Separately,
`/nm/` checks `realp.startsWith(fs.realpathSync(webdir) + path.sep)`,
returning `403` whenever `web/node_modules` is a symlink (every lane
clone). Static `/logo.svg` from `web/public/` also 404s on every load.

**Ruling.**
- In `serve-src.mjs`'s `/src/` transform path, substitute
  `import.meta.env` with a production literal object
  (`{ DEV: false, PROD: true, MODE: "production", BASE_URL: "/", SSR:
  false }`), aligned with `probe-init.js`'s `NODE_ENV: 'production'`.
- Compute `nmRoot = fs.realpathSync(path.join(webdir, 'node_modules'))`
  and accept `/nm/` paths strictly under `nmRoot + path.sep`. This
  supports symlinked `web/node_modules` AND narrows the `/nm/` sandbox
  from the whole `web/` tree to `node_modules` alone (`/nm/etc/passwd`
  still returns `403`, and files inside `web/` outside `node_modules`
  such as `/nm/<webdir>/package.json` — previously `200` — now return
  `403`).
- Serve static files from `web/public/` strictly inside
  `fs.realpathSync(path.join(webdir, 'public')) + path.sep` (with
  `x-content-type-options: nosniff`) so `/logo.svg` resolves `200` and
  clean runs produce zero HTTP 4xx noise.
- Keep the shipped CSP reader (`shippedCSP`, reading `uiBaseCSP` from
  `internal/server/routes_ui.go` and `add_header Content-Security-Policy`
  from `docker/nginx-default.conf`) and minimal chart-sizing `<style>`
  unchanged.

## 2. Href-sink surface (`TestRunReportView`, cells 1–3)

**Finding.** Once `App.vue` mounts, `/projects/demo/testruns/run-probe/report`
redirects cleanly via `ProjectSpaceRedirect` to
`/spaces/general/projects/demo/testruns/run-probe/report`.
`TestRunReportView` guards every dynamic href through `safeHref`
(`web/src/lib/safeUrl.ts`, replacing the retired `isHttpUrl` name):
`report.url` renders in the header as `[data-testid="report-external-chip"]`
(`<span class="rp-extchip inert">` when rejected), and `report.links`
(`resultLinks`) render inside `[data-testid="run-meta-links"]` on the
`meta` tab (`pane-panel-meta`). Because `paneTab` now defaults to
`tests` for runs with results and `pane-panel-meta` is lazily mounted
behind `paneVisited.has('meta')`, opening the bare report URL never
renders `report.links` into the DOM.

Meanwhile `probe-init.js` drifted from the live API schemas:
- `report.links` entries carry `label` instead of `name`
  (`ReportStatus.links` is `{ name: string; url: string }[]`), leaving
  rendered link labels empty;
- `report.synthesisOK` vs `synthesis_ok`, ISO-string `createdAt` vs
  epoch ms;
- `/dashboards/data` ignores the POST body and returns the pie object to
  `RunOverviewView`'s `verdict-trend` query, throwing
  `trendPoints.value.map is not a function`;
- `/results/tree` returns `{ data: [] }` instead of `TreeResult`
  (`{ groupBy, levels, node, children: [], truncated: false,
  totalChildren: 0, results }`), crashing `ResultsTreeSidebar`.

**Ruling.**
- Update `probe-init.js` fixtures to the current API shapes (`name` on
  `report.links`, `synthesis_ok`, epoch ms timestamps, request-body-aware
  `/dashboards/data` routing by query `type`/`ref`, valid `TreeResult`
  on `/results/tree`). Keep all three run-6 payload URLs (`PROBE_JS_URL`,
  `PROBE_JS_URL_LINKS`, `PROBE_DATA_URL`) and the legitimate control URL
  (`https://example.test/report`) verbatim.
- Re-pin cells 1–3 (`CSP=go`, `nginx`, `none`) so the test opens the
  Meta tab (via `#tab=meta` or clicking `[data-testid="pane-tab-meta"]`)
  and verifies BOTH href-sink surfaces are mounted and non-vacuous:
  1. `[data-testid="report-external-chip"]` is visible and is NOT an
     `<a>` element (carries no `href`, proving `report.url` was
     rendered through `safeHref` as inert text);
  2. `[data-testid="run-meta-links"]` is visible and renders inert
     non-anchor text for `payload-link` and `data-link`, while
     `a[href="https://example.test/report"]` is visible with text
     `ok-link` (proving `safeHref` rejects without over-blocking);
  3. zero `<a>` elements anywhere in the document carry a `javascript:`,
     `data:`, or `vbscript:` `href`;
  4. the click leg still clicks any slipped payload-bearing anchor and
     asserts zero popups and silent `__probeFired` beacons
     (`js-url-ran`, `js-link-ran`);
  5. zero uncaught `pageerror`s and zero unexpected console errors.

## 3. Dashboard stored-widget tooltip PoC (`WidgetRenderer`, cells 4–5)

**Finding.** Once `App.vue` mounts, `/projects/demo/dashboards/dash-probe`
redirects cleanly to `/spaces/general/projects/demo/dashboards/dash-probe`
and renders `[data-testid="widget-w-hostile"]` with its `1440×260`
`<canvas>`. Three harness/proof defects surfaced behind the mount crash:
1. **Viewport & canvas geometry:** unstyled shell chrome pushes
   `widget-w-hostile` to `y ≈ 931 px` (below the 900 px viewport) and
   unstyled widget header controls take ~308 px above `<canvas>`
   (`y ≈ 474..734 px` after scroll). Sweeping `widget.boundingBox()`
   without scrolling and targeting `<canvas>` never hovers a pie slice.
2. **ECharts `richText` renders on canvas, not a DOM `<div>`:**
   `verdictPieOption` (`dashboardCharts.ts`) upgraded from
   `tooltip: { trigger: 'item' }` (default `renderMode: 'html'`) to
   `pieTooltip('result')` (`renderMode: 'richText'`). ECharts'
   `TooltipRichContent` draws ZRender `TSpan` graphics at `z = 60`
   directly onto `<canvas>` — zero `pointer-events: none` `<div>`s
   exist. Measured live: hovering the donut ring increases opaque canvas
   pixels by +10,044 (right slice) and +5,162 (left slice) and paints
   visible ZRender `TSpan` elements `"failed"` and `"1 result · 50%"` at
   `z = 60`, returning to the exact baseline on mouse-out.
3. **Mutant blind spot on `verdict-pie`:** because `verdictPieOption`
   now defaults to `renderMode: 'richText'`, a stored option that omits
   `renderMode: 'html'` stays `richText` even if `sanitizeOption` is
   removed from `WidgetRenderer`. Moreover, because the run-6 payload
   contains `javascript:`, `sanitizeOption`'s `walk()` throws
   `OptionUnsafeError` before `hardenTooltip()` ever runs — leaving
   `hardenTooltip()` unexercised in the browser!

**Ruling.**
- Seed `dash-probe` (`doc.version: 2`) with TWO stored `verdict-pie`
  widgets in `probe-init.js`:
  - `w-hostile`: carries the exact run-6 PoC `formatter` string PLUS
    `renderMode: 'html'`. Exercises `sanitizeOption` -> `walk()`
    (`OptionUnsafeError`) -> `WidgetRenderer` fallback to safe
    `pieTooltip` (`renderMode: 'richText'`).
  - `w-hostile-html`: carries an HTML-only `formatter` with no `EVALISH`
    token (`<img src=x onerror="window.__probeMark('tooltip-html-img-ran')"
    id="tooltipHtmlImg">`) PLUS `renderMode: 'html'`. Exercises
    `sanitizeOption` -> `walk()` accepts -> `hardenTooltip()` forces
    `renderMode: 'richText'` + `confine: true` -> ECharts renders the
    literal markup string as inert canvas `TSpan` pixels.
- In cells 4–5 (`CSP=none`, `CSP=go`), for EACH widget (`w-hostile` and
  `w-hostile-html`):
  1. Wait for `[data-testid="widget-<id>"]` and its `<canvas>` to be
     visible, scroll `<canvas>` into view, and hover points on the
     donut ring (`radius` 45%–72%, center `(50%, 44%)`) inside
     `<canvas>`'s own bounding box.
  2. Prove the `richText` tooltip actually rendered (non-vacuous leg):
     obtain the live ECharts instance via `getInstanceByDom` from the
     loaded `echarts/core` module and assert `tooltip.renderMode ===
     'richText'`, `tooltip.confine === true`, and at least one visible
     ZRender `TSpan` on the tooltip layer (`z >= 60`) with non-empty
     text (`w-hostile` shows safe slice text with no `<img` or `<a `;
     `w-hostile-html` shows the literal formatter string drawn on
     canvas, never in DOM).
  3. Assert ZERO injected DOM elements (`#tooltipPayloadLink`,
     `#tooltipHtmlImg`, `img[src="x"]`, or any HTML tooltip `<div>`
     carrying `img[onerror]` / `a[href^="javascript:"]`).
  4. Assert silent `__probeFired` beacons (`tooltip-img-ran`,
     `tooltip-link-ran`, `tooltip-html-img-ran`) and zero unexpected
     `pageerror`s or console errors (including zero CSP violation
     errors under `CSP=go`).

## 4. Standing CSP cells (cells 6–8)

**Finding.** Cells 6–8 already pass on tip `3c053465` (3 passed in
2.6 s). They pin byte-equality between served `Content-Security-Policy`
and `uiBaseCSP` (`internal/server/routes_ui.go`) / `add_header`
(`docker/nginx-default.conf`), `script-src 'self'`, absence of
`unsafe-eval`, and real inline `<script>` blocking under `CSP=go`.

**Ruling.** Keep cells 6–8 intact. Verify in mutation testing that
dropping the served CSP header (or removing `script-src 'self'`) reds
cells 6, 7, and 8.

## 5. The pins and their mutants (A4)

| # | Cell / surface | What the cell pins | The mutant that reds (verified on tip) |
|---|---|---|---|
| S1 | `serve-src.mjs` (`/src/`, `/nm/`, `/public/`) | `import.meta.env` production object in `/src/`; `/nm/` works through symlinked `node_modules` and returns `403` for traversal outside `node_modules`; `/logo.svg` serves `200` | drop `import.meta.env` rewrite -> all 5 app cells red with `Cannot read properties of undefined (reading 'DEV')`; restore `webdir` `/nm/` check -> symlinked clone gets `403`; remove `/nm/` prefix guard -> traversal probe to `/nm/etc/passwd` answers `200` instead of `403` |
| H1 | `href-sink` × `{go, nginx, none}` (cells 1–3) | Meta tab mounted; `report-external-chip` visible as non-`<a>` (`report.url` rejected); `run-meta-links` shows inert `payload-link` & `data-link` and visible `a[href="https://example.test/report"]` (`ok-link`); 0 `javascript:`/`data:`/`vbscript:` anchors; click leg 0 popups & 0 beacons (`js-url-ran`, `js-link-ran`) | bypass `safeHref` (`safeUrl.ts` returns raw string) -> `report-external-chip` becomes `<a>`, `badAnchors` jumps 0 -> 3, `inertSpans` drops 2 -> 0, click leg opens 2 popups (red in all 3 CSP modes); drop `ok-link` or over-block `https:` in `safeHref` -> `a[href="https://example.test/report"]` absent (red) |
| T1 | `tooltip.formatter` × `{none, go}` — `w-hostile` (cells 4–5) | Run-6 PoC with `renderMode: 'html'` falls back via `OptionUnsafeError` to `pieTooltip`; live canvas hover paints visible ZRender `TSpan` (`z >= 60`, `"failed"` / `"1 result · 50%"`), `renderMode === 'richText'`, `confine === true`, 0 injected DOM elements, 0 beacons (`tooltip-img-ran`, `tooltip-link-ran`), 0 console errors | drop `sanitizeOption` in `WidgetRenderer.vue` -> `renderMode` flips `'html'`, `TSpan` drops to `[]`, `injectedImgs` jumps 0 -> 2; under `CSP=none` `tooltip-img-ran` fires `true`; under `CSP=go` DOM injection + CSP console violation red the cell |
| T2 | `tooltip.formatter` × `{none, go}` — `w-hostile-html` (cells 4–5) | HTML-only formatter (no `EVALISH` token) with `renderMode: 'html'` passes `walk()` and is forced to `renderMode: 'richText'` by `hardenTooltip()`; live canvas hover paints literal `<img ...>` string as inert ZRender `TSpan` (`z >= 60`), 0 injected DOM (`#tooltipHtmlImg`, `img[src="x"]`), 0 beacons (`tooltip-html-img-ran`) | drop `hardenTooltip` in `metricCharts.ts` (keeping `walk()` intact) -> `w-hostile` alone stays blind, while `w-hostile-html` flips `renderMode` to `'html'`, injects `<img id="tooltipHtmlImg">`, and fires `tooltip-html-img-ran` under `CSP=none` (and DOM injection under `CSP=go`): instant red |
| C1 | Standing CSP (cells 6–8) | Served header byte-equal to shipped `go` and `nginx` policies, carries `script-src 'self'`, no `unsafe-eval`, inline `<script>` blocked (`inlineRan === false`) | drop `content-security-policy` header in `serve-src.mjs` -> cells 6 & 7 fail header equality and cell 8 flips `inlineRan` to `true`; mutate `uiBaseCSP` or `nginx-default.conf` -> drift check fails |
| G1 | `sanitize-option-grammar.spec.ts` (standing control) | 18/18 unit grammar tests green before and after | none (untouched control) |

## 6. The hazards — the proof must NOT be weakened to pass

- **Never weaken assertions to chase green.** Dropping the non-vacuous
  tooltip-rendered check, removing `CSP=none`, removing the `ok-link`
  anti-overblock check, or dropping the `report.url` inert-chip check
  would allow a broken or blank page to pass silently.
- **Never omit `renderMode: 'html'` from the hostile widget options.**
  Because `verdictPieOption` now defaults to `richText`, omitting
  `renderMode: 'html'` makes the `drop-sanitize` mutant pass on
  `verdict-pie`! Both `w-hostile` and `w-hostile-html` MUST request
  `renderMode: 'html'` so any sanitizer bypass actively flips ECharts
  into HTML mode.
- **Never rely solely on `w-hostile` for `hardenTooltip`.** Because
  run-6's formatter contains `javascript:`, `walk()` rejects it before
  `hardenTooltip()` runs; `w-hostile-html` (no `EVALISH` keywords) is
  load-bearing to prove `hardenTooltip()` live in the browser.
- **Keep the `/nm/` and `/public/` sandboxes strict.** Fixing symlinked
  `node_modules` MUST resolve `realpathSync` against `web/node_modules`
  (not disable the prefix check); paths outside `node_modules` entering
  `/nm/` (`/nm/etc/passwd`, `/nm/<webdir>/package.json`) MUST answer
  `403` (relative `/nm/../package.json` normalizes in WHATWG `URL` to
  `/package.json` and answers `404`).
- **Keep cold-load margin explicit (`test-strategy`).** First load of a
  CSP variant compiles the module graph (~30–90 s on CI). Event-driven
  locator waits replace arbitrary boot sleeps, with bounded hover/click
  settle margins documented by comment.
- **Never edit `web/src/` here.** Product guards are verified intact;
  any product touch violates the zone map and triggers A18 UI review.

## 7. The zones (disjoint; empty diff under `web/src/`)

- **Z1 (`web/tests/security/`):** `serve-src.mjs`, `probe-init.js`,
  `security.e2e.ts`, `README.md`.
- **Not touched:** `web/src/**`, `web/tests/security/playwright.config.ts`,
  `web/tests/security/sanitize-option-grammar.spec.ts`, `justfile`,
  `internal/**`, `docker/**`.

## 8. Returned, never absorbed (each with its owner)

1. **`AttachmentChip.vue` unsanitized ECharts attachment render (HIGH —
   product security finding, out of scope here).** In
   `web/src/components/report/AttachmentChip.vue`, `loadText` parses
   uploaded `vnd.echarts+json` (or shape-probed `application/json`)
   attachments via `JSON.parse` and passes `themedEchartsOption` to
   `<VChart>` WITHOUT calling `sanitizeOption` / `hardenTooltip`. An
   ingested attachment carrying `tooltip: { renderMode: 'html',
   formatter: '<img src=x onerror=...>' }` reaches ECharts' HTML sink
   unsanitized (code-level XSS under `CSP=none`, HTML injection and
   prototype-pollution keys under shipped CSP). **Owner:** dedicated
   security product change `fix-attachment-echarts-sanitize`; never
   absorbed into this test-harness change.
2. **Built-in cartesian charts without explicit `renderMode: 'richText'`
   (LOW — defense-in-depth hardening).** `renderPlot` (when
   `opts.measure` is absent: `verdictTrendOption`, `qualityStackOption`)
   and `metricLineOption` in `web/src/lib/dashboardCharts.ts`, plus
   `plotOption` in `ComposedResultDetail.vue`, emit `tooltip: { trigger:
   'axis' }` without `renderMode: 'richText'`. ECharts encodes built-in
   default axis markup (no active XSS found), but unifying every chart
   onto `renderMode: 'richText'` closes HTML tooltips uniformly.
   **Owner:** future dashboard/security hardening backlog.
3. **`StyleguideView.vue` Vite-only transforms (`import.meta.glob`,
   `TorIcon.vue?raw`).** Lazy-loaded only on `/_styleguide`, off the
   module graph of every security cell; noted as a known boundary of
   `serve-src.mjs` if a future security cell ever visits `/_styleguide`.
4. **`just security-browser` on symlinked clones.** The recipe runs
   `pnpm install --frozen-lockfile` behind `_web-guard-modules`, which
   intentionally refuses symlinked `node_modules` (CI uses a fresh
   checkout; lanes invoke Playwright directly with `TOR_SEC_PORT`).

## 9. The delta basis

`openspec/changes/fix-security-browser-suite/specs/security/spec.md`
modifies ONE requirement in `openspec/specs/security/spec.md`:
`Browser-driven security regressions run in CI` — a pure addition
preserving 100% of existing requirement and scenario wording (**0 lost
words**) and adding three concrete scenarios pinning the non-vacuous
report href-sink proof, the dual-leg canvas `richText` tooltip proof,
and `serve-src.mjs`'s ESM env and sandbox contract.
