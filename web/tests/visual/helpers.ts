/**
 * The visual suite's shared prep (add-design-system §8.4, S1b):
 * everything that makes a screenshot reproducible lives HERE, once —
 * the specs (and the before/after capture script for the review
 * pairs) only declare a view and a theme.
 *
 * The recipe (per keyViews.vis.ts):
 *  1. FREEZE THE CLOCK (page.clock) at `frozenNow()` — anchored a
 *     fixed 2 minutes after the newest seeded run, so every relative
 *     stamp on the page reads a small, stable delta ("2m ago") and
 *     every timer-driven label stops moving. The anchor is recomputed
 *     per run from the DB (the seeded data's timestamps are the seed
 *     run's, not calendar constants).
 *  2. SET THE THEME before the app boots: our storage key
 *     (testorama.theme) — useTheme reads it at load, applies it and
 *     mirrors it into the design system's key, so BOTH the shell and
 *     the embedded islands boot in the requested scheme.
 *  3. EMULATE reduced-motion (§8.4 "animations disabled through the
 *     reduced-motion emulation"): the token system re-steps the whole
 *     motion ladder (80ms opacity fades, zero draw) and the ambient
 *     block stops the loops — nothing is mid-animation at capture.
 *  4. SETTLE: wait for the view's own content testid, then for the
 *     bundled fonts (document.fonts.ready) and one paint — NOT
 *     networkidle: the runs/report surfaces hold a live SSE stream
 *     that never idles; charts paint their final state
 *     synchronously once data lands (MOTION is zeroed under reduced
 *     motion).
 */
import type { Page } from '@playwright/test'

export const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

/** the frozen anchor: newest seeded run + 2 minutes (see header).
 *  The wire timestamp is epoch millis (number); ISO strings accepted. */
export async function frozenNow(): Promise<number> {
  const res = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=1`)
  const body = (await res.json()) as { data?: { createdAt?: string | number }[] }
  const raw = body.data?.[0]?.createdAt
  const newest = raw == null ? Date.now() : new Date(raw).getTime()
  return newest + 2 * 60_000
}

/** resolve the mobile project's seeded board — creating it from the
 *  server's `last-test-runs` template when the seed left none (S1b
 *  fix round, review finding 6: the board baseline must survive a
 *  `just journey-clean`; the template doc is server-defined, so the
 *  created board is identical every time — KPI tiles over the newest
 *  run plus the stacked verdict trend) */
export async function ensureMobileBoard(): Promise<string> {
  const list = await fetch(`${BASE}/api/v1/projects/mobile/dashboards`).then((r) => r.json())
  const existing = (list.data ?? [])[0]?.id
  if (existing) return existing
  const templates = await fetch(`${BASE}/api/v1/projects/mobile/dashboards/templates`).then((r) => r.json())
  const doc = (templates.data ?? []).find((t: { key: string }) => t.key === 'last-test-runs')?.doc
  if (!doc) throw new Error('the last-test-runs template is missing — cannot seed the visual board')
  const created = await fetch(`${BASE}/api/v1/projects/mobile/dashboards`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ name: doc.name, doc }),
  }).then((r) => r.json())
  const id = created?.data?.id ?? created?.id
  if (!id) throw new Error(`board create failed: ${JSON.stringify(created).slice(0, 200)}`)
  return id
}

export type Theme = 'light' | 'dark'

/** the shared prep (§8.4): clock, theme, reduced motion, then goto */
export async function prepareView(
  page: Page,
  theme: Theme,
  path: string,
  contentTestid: string,
  now: number,
): Promise<void> {
  await page.clock.install({ time: new Date(now) })
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.addInitScript(
    (t: string) => {
      try {
        localStorage.setItem('testorama.theme', t)
      } catch {
        /* private mode: the app falls back to system — emulated above */
      }
    },
    theme,
  )
  await page.goto(path)
  await page.getByTestId(contentTestid).first().waitFor({ state: 'visible', timeout: 15_000 })
  // NO networkidle: the runs/report surfaces hold a live SSE stream
  // that never idles — settle on the bundled fonts + one paint instead
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(600)
}

/**
 * the volatile-region masks (§8.4): relative-time stamps and live
 * markers. The frozen clock makes most stamps stable RUN-TO-RUN on one
 * seeded DB, but a reseed (another machine, `just journey-clean`)
 * moves every data timestamp — these regions are masked so a fresh
 * seed still diffs clean. Relative-time elements are marked per view
 * by the specs; the shared set lives here.
 *
 * THE BUILD STAMP (fix-micro-2026-12-05, the anatomy closeout's R2):
 * the nav's build line and Settings' UI build stamp read the build's
 * sha and time (`scripts/gen-web-buildinfo.sh`: every build differs),
 * so a baseline carrying them paid a diff on every rebuild that sat
 * under the threshold on some cells and over it on others. Masked by
 * their testids: the rail's tail line (`NavInfoItem.vue`; the bottom
 * sheet's tail row wears the same testid) and the About block's stamp
 * (`SettingsView.vue`). */
export const SHARED_MASKS = [
  // the live-update connection pill and every live dot: the dot's
  // presence/color follows SSE state, not the render under test
  '.tor-live-dot',
  // the build stamp (see above)
  '[data-testid="nav-info-text"]',
  '[data-testid="about-ui-build"]',
]
