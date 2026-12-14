/**
 * Playwright config — the journey suite (openspec add-test-strategy,
 * layer 1: the hard gate over user reachability).
 *
 * Runs against a REAL server (embedded dist, seeded demo data) managed
 * by the root justfile's `journey` recipe — never `pnpm exec playwright`
 * bare: the recipe owns the scratch port, the scratch DB and the seed.
 *
 * Where things live (all under web/tests/journey/):
 *   *.e2e.ts   the journeys (this config's testMatch)
 *   *.spec.ts  NEVER here — vitest owns the spec.ts suffix under
 *              web/tests; journey files deliberately use a different
 *              suffix so the two runners never pick up each other's specs
 *   helpers.ts the zero-failed-fetches guard every journey asserts
 *
 * Serial on purpose: journeys walk ONE seeded server and some of them
 * mutate state (hide/unhide, create/delete a dashboard) — parallel
 * workers would race each other, not the app.
 */
import { defineConfig } from '@playwright/test'

const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

export default defineConfig({
  testDir: '.',
  testMatch: '*.e2e.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 30_000,
  expect: { timeout: 8_000 },
  reporter: [['list']],
  outputDir: '.artifacts',
  use: {
    baseURL,
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
})
