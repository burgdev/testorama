# Browser-driven security regressions (the run-6 lift)

The systemic browser layer of
[openspec `add-security-invariants`](../../../openspec/changes/add-security-invariants/)
(layer 6): the href-sink stays-rejected regression, the ECharts
stored-HTML tooltip PoC regression, and the standing CSP assertion —
run in **real chromium** against the **real `web/src` tree**, under the
exact shipped CSP variants (`go`, `nginx`) and without any CSP (the
code-level proof).

## Lineage (audit-runner run-6)

This harness lifts run-6's preserved toolchain
(`out/run-6/parent-tmp/`):

| run-6 artifact            | in-tree successor                    |
| ------------------------- | ------------------------------------ |
| `store-import.cjs`        | **superseded** — it materialized `node_modules` from the read-only pnpm file store of the offline audit sandbox (`/opt/pnpm-store`); in-tree, `pnpm install` (the `just web install` lane) provides the same tree. Not lifted; nothing here depends on it. |
| `mini-serve-run6.cjs`     | `serve-src.mjs` — the no-build transform server (vue/compiler-sfc + tsc transpile, bare-import rewrites, production `import.meta.env` substitution for `/src/`, `realpathSync`-sandboxed `/nm/` strictly under `web/node_modules` for real and symlinked checkouts, `web/public/` static assets, minimal inline chart-sizing `<style>` for `.wbody`, `.att-echarts-frame`, and `.att-modal-echarts-frame`, loopback bind), with paths de-hardcoded and the CSP strings read from the SHIPPED sources at startup. |
| `probe-init.js`           | `probe-init.js` — the pre-app fetch patch carrying the demonstrated payloads (javascript:/data: report links, both stored `tooltip.formatter` PoCs — `w-hostile` and `w-hostile-html`, and the uploaded ECharts attachment PoCs on `run-probe`/`r-fail` — `att-echarts-run6`, `att-echarts-html`, `att-echarts-shape`, `att-echarts-shape-evalish`, `att-echarts-imgurl*`), plus in-page execution flags (`__probeFired`) the suite asserts stay false. |
| `probeB-run6.mjs`         | `security.e2e.ts` — the chromium driver is now the Playwright suite itself (popup/beacon/DOM and ZRender canvas `richText` assertions per regression, no ad-hoc driver needed). |
| chromium-only posture     | kept: the config pins chromium (`run-6`'s CSP analysis; the PoCs are chromium-shaped). |

## The regressions

1. **href-sink stays-rejected** (`security.e2e.ts`) — ingestor-controlled
   `report.url` (header external-report chip) and `report.links` (the
   lazily-mounted Meta tab's links section) must never bind
   `javascript:`/`data:`/`vbscript:` URLs to anchors (`TestRunReportView.vue`'s
   `safeHref` guard in `web/src/lib/safeUrl.ts`), and the payload beacons
   must never fire — under `go`, `nginx`, AND no CSP. Both surfaces render
   hostile URLs as visible inert non-anchor elements while the legitimate
   `https:` control link (`ok-link`) still renders as a visible anchor (the
   guard rejects, never over-blocks).
2. **ECharts tooltip stored-HTML PoC** — exercises BOTH sanitizer legs on
   two stored `verdict-pie` widgets carrying `renderMode: 'html'`:
   - `w-hostile` carries the run-6 `javascript:` + HTML `formatter`,
     proving `sanitizeOption` (`walk()`) rejects `EVALISH` payloads and
     `WidgetRenderer.vue` falls back to the safe `pieTooltip`
     (`renderMode: 'richText'`).
   - `w-hostile-html` carries an HTML-only `formatter` with no `EVALISH`
     keywords, proving `hardenTooltip()` (`web/src/lib/metricCharts.ts`)
     forces `renderMode: 'richText'` + `confine: true` on accepted options.
   For each widget, the suite scrolls `<canvas>` into view, sweeps the
   donut ring, and verifies via the live ECharts instance (`getInstanceByDom`)
   that `renderMode === 'richText'`, `confine === true`, and visible
   ZRender `TSpan` tooltip text (`z >= 60`) rendered on canvas with zero
   injected DOM elements and zero payload beacons — proven strongest under
   `CSP=none` and also under `CSP=go`.
3. **Standing CSP assertion** — the served header is byte-equal to the
   SHIPPED strings (`internal/server/routes_ui.go` `uiBaseCSP`, the
   `docker/nginx-default.conf` `add_header`), both variants carry
   `script-src 'self'`, and inline script execution is actually blocked
   under the shipped policy.
4. **Uploaded ECharts attachment sanitization & image-URL refusal**
   (`openspec fix-attachment-echarts-sanitize`, E1–E4) — exercises
   `AttachmentChip.vue` across `CSP=none`, `CSP=go`, and `CSP=nginx` on
   `run-probe` / `r-fail` with `page.route` intercepting `**/__beacon*`
   and `http://exfil.test/**`:
   - `att-echarts-run6` (E1, `EVALISH` `javascript:` + `onerror`): refused
     with `role="alert"` (`data-testid="echarts-error"`) inline and in
     fullscreen, zero `<canvas>`, zero DOM injection, zero beacons, zero
     JS, zero CSP errors.
   - `att-echarts-html` (E2, HTML-only top-level + per-series `renderMode:
     'html'` with same-origin and cross-origin `<img>` beacons): hardened
     by `hardenTooltip` onto a non-zero `<canvas>` (sized via
     `serve-src.mjs`'s `.att-echarts-frame` rule) with live ZRender
     `TSpan` text (`z >= 60`), `renderMode === 'richText'`, `confine ===
     true` at every depth, zero injected DOM, zero beacons, zero JS, zero
     CSP errors.
   - `att-echarts-shape` & `att-echarts-shape-evalish` (E3, bare
     `application/json` upgraded via `looksLikeEchartsOption`): HTML-only
     hardens to canvas `richText`; `EVALISH` refuses with `echarts-error`
     and keeps the `Source code` toggle visible.
   - `att-echarts-imgurl`, `att-echarts-imgurl-empty`, and
     `att-echarts-imgurl-bg` (E4, canvas/richText image-URL refusal):
     `image://`, protocol-relative `image:////`, `emptyimage://`
     (`series[].symbol`), `emptyImage://` (`series[].itemStyle.decal.symbol`),
     root bare-relative `{ image }`, `tooltip.backgroundColor: { image }`,
     and `axisLabel.rich.*.backgroundColor: { image }` are all refused via
     `OptionUnsafeError` (`echarts-error`, zero `<canvas>`, zero same-origin
     and zero cross-origin beacons on open or hover, zero CSP errors).

## Running

Always through the root justfile (it owns ports, node_modules and the
browser):

```sh
just security-browser        # the whole suite (all CSP variants)
```

Requirements: `just web install` (node_modules) and a chromium for
Playwright (`cd web && pnpm exec playwright install chromium` once).
Chromium resolution (the playwright config): `TOR_SEC_BROWSER` overrides
the executable; otherwise the playwright-bundled chromium is used when
installed, with `/usr/bin/chromium` as the automatic offline fallback.

The first view test pays the transform server's cold module-graph load
(~5 000 modules; the config's 150 s timeout covers it) — every later
test rides the warm cache.

**CSP coverage note:** the standing assertion pins the two SHIPPED
STATIC variants (the go shell `uiBaseCSP` and the docker nginx
`add_header`). The analytics-CONFIGURED variant (`uiCSPWith`,
script-src/connect-src widened by a configured provider) is pinned
Go-side (`it_security_usercontent_test.go`'s `uiCSP("'self'", "'self'")
== uiBaseCSP` equality test, which renders through the identical
`uiCSPWith` call); the browser harness deliberately needs no
analytics fixture.

File-suffix law: this directory's Playwright config matches `*.e2e.ts`
ONLY. `*.spec.ts` files here are VITEST specs (vitest picks up
`tests/**/*.spec.ts` across web/tests — `sanitize-option-grammar.spec.ts`
is one deliberately); they never collide with the Playwright runner.
The journey suite's stricter "no spec.ts in this dir" rule exists
because its docs predate the vitest include pattern; here both suffixes
coexist by configuration.
