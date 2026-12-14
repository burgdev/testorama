/**
 * Playwright config — the visual regression suite (openspec
 * add-design-system §8.4; the skeleton lands in S1b).
 *
 * NOT part of vitest: this directory is collected only by this config
 * (testMatch '*.vis.ts' — vitest owns *.spec.ts, the journey suite
 * owns *.e2e.ts; a fourth runner never picks up another's specs).
 *
 * Runs against the SAME seeded journey server as the journeys (the
 * root justfile's `visual` recipe owns the port, the scratch DB and
 * the seed — never `pnpm exec playwright` bare).
 *
 * Determinism contract (§8.4): the six key views, frozen clock
 * (page.clock, anchored just after the newest seeded run so relative
 * stamps read "2m ago"), volatile regions masked (relative times,
 * live dots, absolute seed stamps), animations disabled through the
 * REDUCED-MOTION emulation (the token system re-steps everything to
 * 80ms fades and the ambient block stops the loops), Linux + Chromium
 * with the bundled Plex/JetBrains fonts, pixel threshold 0.001, and
 * timezoneId UTC + locale en-US PINNED (S1b fix round, review finding
 * 6: Date.toLocale* otherwise renders in the HOST's timezone/locale,
 * so a baseline shot on one machine fails on another — and the KPI
 * stamps' absolute datetimes move with it). The styleguide sections
 * join in S2 (deterministic fixtures, desktop + 390px).
 */
import { defineConfig } from '@playwright/test'

const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

export default defineConfig({
  testDir: '.',
  testMatch: '*.vis.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 60_000,
  expect: {
    timeout: 15_000,
    // §8.4: the pixel threshold — 0.1% of pixels may differ
    toHaveScreenshot: { maxDiffPixelRatio: 0.001 },
  },
  reporter: [['list']],
  // run artifacts (traces, failure shots) go under the repo's ignored
  // _work/ — committed state stays to the baselines only
  outputDir: '../../../_work/visual-artifacts',
  // baselines live committed under web/tests/visual/__screenshots__/
  // (owner call 11.9, default answer; §8.4) — never refreshed in CI
  snapshotDir: '__screenshots__',
  use: {
    baseURL,
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    // §8.4 determinism (S1b fix round): pin the zone and locale the
    // HOST would otherwise lend — every Date.toLocale* call (KPI
    // stamps, headers) renders identically on every machine
    timezoneId: 'UTC',
    locale: 'en-US',
    // the suite's own emulation: the shared prep (helpers.ts) sets the
    // color scheme per theme and reduced motion on every test
  },
})
