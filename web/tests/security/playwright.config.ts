/**
 * Playwright config — the browser-driven security regressions (openspec
 * add-security-invariants layer 6, the run-6 lift). Chromium-ONLY per
 * the run's CSP analysis (the PoCs are chromium-shaped; firefox adds
 * matrix cost without adding assertion value here).
 *
 * The suite manages its OWN transform server (serve-src.mjs — the real
 * web/src tree, no build needed) per CSP variant; never run this bare
 * without the root justfile recipe (it owns ports + node_modules).
 *
 * Where things live (web/tests/security/):
 *   *.e2e.ts      the regressions (this config's testMatch)
 *   serve-src.mjs the run-6 transform server, lifted
 *   probe-init.js the hostile fixtures + fetch patch
 *   *.spec.ts     NEVER here — vitest owns the spec.ts suffix under
 *                 web/tests (same law as the journey suite)
 */
import { chromium, defineConfig } from '@playwright/test'
import { existsSync } from 'node:fs'

const basePort = Number(process.env.TOR_SEC_PORT ?? 8897)

// Chromium resolution (review fix 6): TOR_SEC_BROWSER overrides the
// executable; otherwise the playwright-bundled chromium is used when
// installed, with /usr/bin/chromium as the offline fallback.
function chromiumExecutable(): string | undefined {
  if (process.env.TOR_SEC_BROWSER) return process.env.TOR_SEC_BROWSER
  try {
    chromium.executablePath() // throws when the bundled browser is absent
    return undefined
  } catch {
    return existsSync('/usr/bin/chromium') ? '/usr/bin/chromium' : undefined
  }
}
const executablePath = chromiumExecutable()

export default defineConfig({
  testDir: '.',
  testMatch: '*.e2e.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  // The FIRST view test pays the transform server's cold module-graph
  // load (~5 000 modules, up to ~90 s on CI runners); every later test
  // rides the warm cache (~10 s). 150 s covers the cold leg with
  // margin (review fix 6).
  timeout: 150_000,
  expect: { timeout: 15_000 },
  reporter: [['list']],
  outputDir: '.artifacts',
  use: {
    baseURL: `http://127.0.0.1:${basePort}`,
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
    launchOptions: executablePath ? { executablePath } : {},
  },
})
