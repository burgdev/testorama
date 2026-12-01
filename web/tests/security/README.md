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
| `mini-serve-run6.cjs`     | `serve-src.mjs` — the no-build transform server (vue/compiler-sfc + tsc transpile, bare-import rewrites, loopback bind), with paths de-hardcoded and the CSP strings read from the SHIPPED sources at startup. |
| `probe-init.js`           | `probe-init.js` — the pre-app fetch patch carrying the demonstrated payloads (javascript:/data: report links, the stored `tooltip.formatter` PoC), plus in-page execution flags (`__probeFired`) the suite asserts stay false. |
| `probeB-run6.mjs`         | `security.e2e.ts` — the chromium driver is now the Playwright suite itself (popup/beacon/DOM assertions per regression, no ad-hoc driver needed). |
| chromium-only posture     | kept: the config pins chromium (`run-6`'s CSP analysis; the PoCs are chromium-shaped). |

## The regressions

1. **href-sink stays-rejected** (`security.e2e.ts`) — ingestor-controlled
   `report.url` / `report.links` must never bind `javascript:`/`data:`
   URLs to anchors (`TestRunReportView.vue`'s `isHttpUrl` guard), and
   the payload beacons must never fire — under `go`, `nginx`, AND no
   CSP. The legitimate https link still renders (the guard rejects,
   never over-blocks).
2. **ECharts tooltip stored-HTML PoC** — a stored dashboard
   `widget.option.tooltip.formatter` carrying markup + an `onerror`
   handler + a `javascript:` anchor must render richText
   (`WidgetRenderer.vue`'s `sanitizeOption` pass): no injected elements
   in the DOM, no handler firing — proven strongest under no CSP.
3. **Standing CSP assertion** — the served header is byte-equal to the
   SHIPPED strings (`internal/server/routes_ui.go` `uiBaseCSP`, the
   `docker/nginx-default.conf` `add_header`), both variants carry
   `script-src 'self'`, and inline script execution is actually blocked
   under the shipped policy.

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
