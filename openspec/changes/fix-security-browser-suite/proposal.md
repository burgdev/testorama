# Fix the security browser suite's transform server, mock world and non-vacuous proofs without weakening any assertion

## Why

THE FINDING (release PR `burgdev/testorama#1`, CI job `web-security`,
`gh run view --job 150599210857 --log`): the browser-driven security
regression suite (`web/tests/security/security.e2e.ts`, lifted from
audit run-6 under `add-security-invariants` layer 6) ran for the first
time on `design-testorama-allure-architecture` and returned **5 failed,
3 passed**:

- RED (3 cells): `href-sink stays-rejected under CSP={go,nginx,none}
  (run-6 payload)` — timed out (15 s) waiting for the legitimate anchor
  `a[href="https://example.test/report"]` to be visible.
- RED (2 cells): `stored widget tooltip.formatter renders richText under
  CSP={none,go} (run-6 PoC)` — timed out (30 s) waiting for
  `[data-testid="widget-w-hostile"]` to be visible.
- GREEN (3 cells): the standing CSP byte-equality checks (`go`, `nginx`)
  and the inline-script blocking proof.

THE VERDICT OF THE MEASURE (on tip `3c053465`, measured individually
against the unmodified tree and verified under live mutants; design 0):
**STALE HARNESS, WORLD AND SELECTORS — NO PRODUCT SECURITY HOLE ON THE
TWO TESTED SURFACES.** Both product defenses (`safeHref` on every report
href sink in `TestRunReportView`, and `sanitizeOption` / `hardenTooltip`
on stored widget options in `WidgetRenderer` + `metricCharts`) hold
intact under every CSP posture including `CSP=none`. In fact, the
dashboard pie fallback became MORE secure since the suite was written:
`verdictPieOption` upgraded from ECharts' default HTML tooltip to
canvas `renderMode: 'richText'` via `pieTooltip`.

Four compounding harness defects explain the five reds and one hidden
mutant blind spot:

1. **Immediate fatal CI crash (kills all 5 cells):** `serve-src.mjs`
   serves transpiled `/src/` ESM directly without Vite and does not
   define `import.meta.env`. Five `web/src/components/ui/` modules now
   read `import.meta.env.DEV`, beginning with `registerKey` in
   `components/ui/keys.ts` during `App.vue`'s `setup()` via
   `installGlobalKeys`. Native browser ESM leaves `import.meta.env`
   `undefined`, throwing `TypeError: Cannot read properties of undefined
   (reading 'DEV')` before `#app` mounts (22 bytes in `#app`, zero API
   calls, zero anchors, zero widgets).
2. **Report surface & fixture drift (behind #1, cells 1–3):** Since
   `add-report-v3` and `fix-report-tab-hash`, `TestRunReportView` opens
   on the `tests` tab for runs with results; `report.links`
   (`resultLinks`, `data-testid="run-meta-links"`) live in the `meta`
   tab (`pane-panel-meta`), lazily mounted behind `paneVisited.has('meta')`.
   Opening the bare report URL never mounts `report.links` (leaving
   `badAnchors` vacuous for `report.links` and hiding the legitimate
   https anchor). In addition, `probe-init.js` seeds `label` instead of
   `name` on `report.links` (`ReportStatus.links` is `{ name, url }[]`),
   camelCase `synthesisOK`, an ISO-string `createdAt`, a one-shape
   `/dashboards/data` handler that breaks `RunOverviewView`'s trend
   array, and an array instead of a `TreeResult` object on
   `/results/tree`.
3. **Dashboard canvas geometry, ECharts `richText` rendering & mutant
   gap (behind #1, cells 4–5):** Unstyled shell chrome in `serve-src.mjs`
   pushes `[data-testid="widget-w-hostile"]` below the 900 px viewport
   and puts ~308 px of unstyled header above the 260 px `<canvas>`, so
   sweeping `widget`'s box without scrolling into view and targeting
   `<canvas>` never hits a pie slice. Worse, `verdictPieOption` now sets
   `renderMode: 'richText'` (`pieTooltip`), which in ECharts
   (`TooltipRichContent`) draws a ZRender `TSpan` directly on `<canvas>`
   with zero DOM `<div>`s — the old check (`div` with
   `style.pointerEvents === 'none'`) was actually matching the old
   HTML-mode fallback and can never match a true `richText` tooltip.
   And because `verdictPieOption` now defaults to `richText`, the old
   hostile option (which omitted `renderMode: 'html'`) would stay in
   `richText` even if `sanitizeOption` were deleted from
   `WidgetRenderer`, blinding the mutant!
4. **Symlinked `node_modules` sandbox refusal (local lane clones):**
   `serve-src.mjs`'s `/nm/` check compares `realpathSync` against
   `realpathSync(webdir)`, refusing every `/nm/` import with `403`
   whenever `web/node_modules` is symlinked (the rule for every lane
   clone).

## What Changes

One lane, one zone (`web/tests/security/`), zero product edits under
`web/src/`, one code review, no UI review owed (A18: empty diff under
`web/src/`, no pixel moves):

- **`web/tests/security/serve-src.mjs`:**
  - Replace Vite's `import.meta.env` in transpiled `/src/` modules with
    a production env object (`DEV: false, PROD: true, MODE:
    "production", BASE_URL: "/", SSR: false`), matching `probe-init.js`'s
    `NODE_ENV: 'production'`.
  - Sandbox `/nm/` against `fs.realpathSync(path.join(webdir,
    'node_modules'))` so symlinked lane checkouts work while tightening
    the boundary strictly to `node_modules` (`/nm/etc/passwd` still
    answers `403`, and paths inside `web/` outside `node_modules` such
    as `/nm/<webdir>/package.json` — previously `200` — now answer
    `403`).
  - Serve static assets from `web/public/` (sandboxed strictly to
    `realpathSync(path.join(webdir, 'public'))`) so `/logo.svg` answers
    `200` with zero spurious 404 console noise.
- **`web/tests/security/probe-init.js`:**
  - Align mock fixtures to current API schemas: `report.links` uses
    `name` (matching `ReportStatus.links`), `synthesis_ok: 'ok'`, epoch
    ms timestamps on `run` and `dashboards`, `doc.version: 2`, a
    query-aware `/dashboards/data` mock answering `verdict-pie` vs
    `verdict-trend` (`[]`) by request body, and a `TreeResult` envelope
    on `/results/tree`.
  - Strengthen the stored-widget PoC world so BOTH sanitizer legs are
    proven and mutant-killable:
    - `w-hostile`: keeps the exact run-6 PoC `formatter` string
      (`<img src=x onerror=...><a href="javascript:..."
      id="tooltipPayloadLink">click</a>`) AND adds `renderMode: 'html'`
      so deleting `sanitizeOption` flips ECharts into HTML mode and
      reds the cell.
    - `w-hostile-html`: adds a second stored `verdict-pie` widget on the
      same board carrying an HTML-only `formatter` (`<img src=x
      onerror="window.__probeMark('tooltip-html-img-ran')"
      id="tooltipHtmlImg">`, no `EVALISH` keywords) with
      `renderMode: 'html'`, proving `hardenTooltip` forces `richText`
      even when `walk()` accepts the option.
- **`web/tests/security/security.e2e.ts`:**
  - Re-pin cells 1–3 (`href-sink stays-rejected` × `{go, nginx, none}`)
    to visit the Meta tab (`#tab=meta` or clicking `pane-tab-meta`) and
    assert BOTH surfaces are mounted and guarded:
    `[data-testid="report-external-chip"]` is visible as a non-anchor
    inert element (proving `report.url` was rejected, not absent);
    `[data-testid="run-meta-links"]` renders `payload-link` and
    `data-link` as inert text while `a[href="https://example.test/report"]`
    renders visible with text `ok-link`; zero `<a>` elements anywhere
    carry `javascript:`, `data:`, or `vbscript:` hrefs; the click leg
    and silent-beacon check stay intact; zero unexpected `pageerror`s.
  - Re-pin cells 4–5 (`stored widget tooltip.formatter renders richText`
    × `{none, go}`) to check BOTH `w-hostile` and `w-hostile-html`:
    scroll each widget's `<canvas>` into view, sweep over the donut
    ring inside `<canvas>`, prove a real canvas `richText` tooltip
    rendered (live ECharts instance reports `tooltip.renderMode ===
    'richText'`, `confine === true`, and visible ZRender `TSpan` text
    on the tooltip layer — `failed` / `1 result · 50%` for `w-hostile`,
    the literal inert `<img ...>` string for `w-hostile-html`), assert
    zero HTML tooltip DOM injection, zero PoC elements
    (`#tooltipPayloadLink`, `#tooltipHtmlImg`, `img[src="x"]`), and
    silent `__probeFired` beacons.
  - Keep cells 6–8 (standing CSP byte-equality and inline-script block)
    unchanged and green.
  - Replace hardcoded `waitForTimeout` boot sleeps in `openReportView`
    and `openDashboard` with event-driven locator waits while keeping
    bounded hover/click settle margins commented per `test-strategy`.
- **`web/tests/security/README.md`:** Update harness notes (`safeHref`
  replacing retired `isHttpUrl` comment, `import.meta.env` + symlinked
  `node_modules` boundary in `serve-src.mjs`, dual-widget `richText`
  canvas proof).

## What does NOT change

- **Zero edits under `web/src/`, `internal/`, `docker/`, or
  `justfile`.** No product behavior, token, CSP string, or pixel moves.
- **No assertion weakened:** every run-6 payload stays verbatim, every
  CSP variant (`go`, `nginx`, `none`) stays covered, and the tooltip
  proof becomes strictly stronger (adds `renderMode: 'html'` and
  `w-hostile-html` so both `walk()` and `hardenTooltip()` are pinned).
- **Returned findings stay out of scope (design 8):** the unsanitized
  ECharts attachment preview discovered in `AttachmentChip.vue` during
  measurement is returned for its own security change, never absorbed
  here.

## Impact

- **Zone:** `web/tests/security/` (`serve-src.mjs`, `probe-init.js`,
  `security.e2e.ts`, `README.md`). Disjoint from every other lane.
- **Specs affected:** `security` MODIFIED once (`Browser-driven
  security regressions run in CI`, pure addition, 0 lost words, +3
  scenarios pinning non-vacuous href-sink, dual-leg canvas `richText`
  tooltip, and transform-server ESM/sandbox behaviour).
- **Gates:** all 8 cells of `security.e2e.ts` green under Playwright
  Chromium (0 failed, 8 passed); `sanitize-option-grammar.spec.ts`
  green (18 passed); all named mutants red at their cells; `openspec
  validate fix-security-browser-suite --strict`; vocabulary grep = 0;
  `dev lint` clean once at end.
