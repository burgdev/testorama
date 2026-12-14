# Tasks — fix-security-browser-suite

Single zone (`web/tests/security/`), zero edits under `web/src/`,
`internal/`, `docker/`, or `justfile`. Lane law (AGENTS.md): NEVER run
`pnpm install` while `web/node_modules` is a symlink (invoke Playwright
directly with `TOR_SEC_PORT=<port> pnpm exec playwright test -c
tests/security/playwright.config.ts`); `dev lint` ONCE at the end;
never commit (the master lands by strict pathspec). Code cited by
symbol; test mechanics are the implementer's (A4). Every task's
evidence lands under `$HOME/.tmp-ci/<lane>-logs/`.

## 0. Baseline (before any edit)

- [x] 0.1 Confirm `web/tests/security/sanitize-option-grammar.spec.ts`
      passes (`pnpm exec vitest run --maxWorkers=1
      tests/security/sanitize-option-grammar.spec.ts`: 18 passed).
- [x] 0.2 Run the 3 standing CSP cells on the lane port (`TOR_SEC_PORT`
      set, `-g "standing CSP"`): 3 passed. Record one failing cell on
      the unmodified tip to confirm the before-red baseline.

## 1. Z1: `web/tests/security/serve-src.mjs` (design 1)

- [x] 1.1 Substitute Vite's `import.meta.env` in `/src/` transpiled
      modules with the production object (`DEV: false`, `PROD: true`,
      `MODE: "production"`, `BASE_URL: "/"`, `SSR: false`).
- [x] 1.2 Sandbox `/nm/` against `fs.realpathSync(path.join(webdir,
      'node_modules'))` so symlinked `web/node_modules` loads cleanly
      while refusing any resolved path outside `node_modules` (`403`).
- [x] 1.3 Serve static assets under `web/public/` strictly inside
      `fs.realpathSync(path.join(webdir, 'public'))` with
      `x-content-type-options: nosniff` (eliminates `/logo.svg` 404).
- [x] 1.4 Verify `/nm/` traversal refusal (`/nm/etc/passwd` and
      `/nm/<webdir>/package.json` answer `403`) against a backgrounded
      `serve-src.mjs` (pid recorded, streams closed, exe/cwd-checked
      stop).

## 2. Z1: `web/tests/security/probe-init.js` (design 2 & 3)

- [x] 2.1 Update `report` and `run` fixtures to live API shapes:
      `report.links` uses `name` (not `label`), `synthesis_ok: 'ok'`,
      epoch ms `createdAt` / `startedAt` / `endedAt` on `run` and
      `dashboards`, `doc.version: 2`. Keep `PROBE_JS_URL`,
      `PROBE_JS_URL_LINKS`, `PROBE_DATA_URL` and
      `https://example.test/report` verbatim.
- [x] 2.2 Make the `/dashboards/data` mock inspect `init.body` queries
      by `type`/`ref` (returning pie data for `verdict-pie` widgets and
      `[]` for `verdict-trend` so `RunOverviewView` throws no error),
      and return a valid `TreeResult` object on `/results/tree`.
- [x] 2.3 Add `renderMode: 'html'` to `w-hostile`'s stored tooltip
      option (keeping the exact run-6 PoC `formatter` string) and add
      `w-hostile-html` (a second `verdict-pie` widget on `dash-probe`
      with `renderMode: 'html'` and HTML-only `formatter` carrying no
      `EVALISH` keywords: `<img src=x
      onerror="window.__probeMark('tooltip-html-img-ran')"
      id="tooltipHtmlImg">`).

## 3. Z1: `web/tests/security/security.e2e.ts` (design 2, 3 & 4)

- [x] 3.1 Re-pin cells 1–3 (`href-sink stays-rejected` × `{go, nginx,
      none}`): navigate to the report's Meta tab (`#tab=meta` or click
      `pane-tab-meta`) with event-driven waits; assert
      `[data-testid="report-external-chip"]` is visible and not an
      `<a>`, `[data-testid="run-meta-links"]` renders `payload-link`
      and `data-link` as inert non-anchor elements and renders
      `a[href="https://example.test/report"]` visible with text
      `ok-link`, zero `<a>` elements carry `javascript:`/`data:`/
      `vbscript:` hrefs, the click leg opens zero popups and fires zero
      beacons, and zero `pageerror`s / console errors occur.
- [x] 3.2 Re-pin cells 4–5 (`stored widget tooltip.formatter renders
      richText` × `{none, go}`): exercise BOTH `w-hostile` and
      `w-hostile-html`; scroll each widget's `<canvas>` into view and
      hover over the donut ring inside `<canvas>`; assert via the live
      ECharts instance (`getInstanceByDom`) that `tooltip.renderMode ===
      'richText'`, `tooltip.confine === true`, and visible ZRender
      `TSpan` tooltip text (`z >= 60`) actually rendered (`w-hostile`:
      safe slice text, no `<img`/`<a `; `w-hostile-html`: literal
      formatter text on canvas); assert zero injected DOM elements
      (`#tooltipPayloadLink`, `#tooltipHtmlImg`, `img[src="x"]`, no
      scripty HTML tooltip `<div>`), zero fired beacons
      (`tooltip-img-ran`, `tooltip-link-ran`, `tooltip-html-img-ran`),
      and zero `pageerror`s / console errors.
- [x] 3.3 Keep cells 6–8 (standing CSP byte-equality and inline-script
      block) passing unchanged. Document any remaining bounded settle
      waits per `test-strategy`.
- [x] 3.4 Run the entire 8-cell suite (`TOR_SEC_PORT=<port> pnpm exec
      playwright test -c tests/security/playwright.config.ts`): confirm
      **8 passed, 0 failed**.

## 4. Mutants logged (A9: reviewer re-runs them; design 5)

- [x] 4.1 Mutant `drop-safehref` (temporarily bypass `safeHref` in
      `web/src/lib/safeUrl.ts`): confirm `href-sink` cells red (bad
      anchors > 0, `report-external-chip` becomes `<a>`, click leg
      opens popups); restore and confirm green.
- [x] 4.2 Mutant `drop-sanitize` (temporarily bypass `sanitizeOption`
      in `WidgetRenderer.vue`): confirm `tooltip.formatter` cells red
      under BOTH `CSP=none` (`tooltip-img-ran` fires + DOM injection +
      `renderMode: 'html'`) and `CSP=go` (DOM injection + CSP error +
      `renderMode: 'html'`); restore and confirm green.
- [x] 4.3 Mutant `drop-harden` (temporarily return `walked` without
      `hardenTooltip` in `metricCharts.ts`): confirm `w-hostile-html`
      reds under BOTH `CSP=none` (`tooltip-html-img-ran` fires + DOM
      injection) and `CSP=go` (DOM injection); restore and confirm
      green.
- [x] 4.4 Mutant `drop-csp` (temporarily omit the
      `content-security-policy` header in `serve-src.mjs`): confirm
      cells 6, 7 and 8 red (`inlineRan === true`); restore and confirm
      green.
- [x] 4.5 Mutant `drop-import-meta-env` (temporarily remove the
      `import.meta.env` rewrite in `serve-src.mjs`): confirm cells 1–5
      reproduce the `reading 'DEV'` crash; restore and confirm green.

## 5. Docs & final gates

- [x] 5.1 Update `web/tests/security/README.md` (`safeHref` name,
      `import.meta.env` + symlink-safe `/nm/` sandbox, dual-widget
      canvas `richText` proof).
- [x] 5.2 Confirm `git diff --name-only` touches ONLY
      `web/tests/security/` (empty diff under `web/src/`).
- [x] 5.3 Run gates: full 8-cell Playwright security suite (8 passed),
      `tests/security/sanitize-option-grammar.spec.ts` (18 passed),
      `bash scripts/token-lint.sh`, the LAW specs
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`), `openspec validate
      fix-security-browser-suite --strict`, vocabulary grep = 0, and
      `dev lint` ONCE at the end.
