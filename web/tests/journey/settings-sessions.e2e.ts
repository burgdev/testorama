/**
 * Journey: a session's expiry reads forward (openspec
 * fix-settings-small-defects, lot 3, item 4; the cell C11 and the lot's
 * evidence pair).
 *
 * Its own file with its own stage, so the shard that holds the touch
 * floors (`touch-floors-settings.e2e.ts`) does not grow. The server here
 * has no sign-in, so the account and its sessions are answered on the
 * wire in the server's own shape, under one fixed clock; the cells write
 * nothing into the shared world.
 *
 * The `@pair` cells (under TOR_TF_PAIRS alone) shoot My sessions before
 * anything is asserted, light and dark, at 1440, 390 and 320, into the
 * side's manifest (`touchFloors.ts`'s `keep`): each shot's sha256, axe's
 * nodes, and the expiry readings (the words, the titles, the widths, the
 * ink of the Expires word).
 */
import type { Page, Route } from '@playwright/test'
import { test, expect } from './helpers'
import { PAIRS, keep, settle, visit } from './touchFloors'

const WRITTEN = Date.UTC(2026, 11, 1, 8, 0, 0)
const DAY = 86_400_000
/** the one instant the cells read (2026-12-29 12:00 UTC), the touch floors'
 *  own clock: the laptop's session is good for 44 hours (Dec 31 08:00), the
 *  unnamed one ended four hours ago (Dec 29 08:00) */
const CLOCK = WRITTEN + 28 * DAY + 4 * 3_600_000
const LAPTOP_EXPIRES = WRITTEN + 30 * DAY
const UNNAMED_EXPIRES = WRITTEN + 28 * DAY

// ── the stage: the account and its sessions on the wire ─────────────────

const ME = {
  kind: 'user',
  user: { id: 'usr_ss', login: 'reader', display_name: 'Sessions Reader', email: 'reader@example.test', is_admin: false, created_at: 1 },
  global_admin: false,
  groups: [],
  projects: [],
}

const SESSIONS = [
  { id: 'ses-laptop', name: 'Firefox on the build laptop', created_at: WRITTEN - 12 * DAY, last_used_at: WRITTEN, expires_at: LAPTOP_EXPIRES },
  // created 338 days before the clock: "11mo ago", the widest word of today,
  // beside the new ones
  { id: 'ses-unnamed', created_at: WRITTEN - 310 * DAY, expires_at: UNNAMED_EXPIRES },
]

const answer = (data: unknown) => (route: Route) => (route.request().method() === 'GET' ? route.fulfill({ json: { data } }) : route.fallback())

async function stage(page: Page, clock: number = Number(process.env.TOR_TF_CLOCK) || CLOCK): Promise<void> {
  // one instant for every read of a relative time
  await page.clock.setFixedTime(clock)
  await page.route(/\/api\/v1\/me(\?|$)/, answer(ME))
  await page.route(/\/api\/v1\/me\/prefs(\?|$)/, (route) => route.fulfill({ json: { data: [] } }))
  await page.route(/\/api\/v1\/auth\/sessions(\?|$)/, answer(SESSIONS))
}

/** My sessions, its rows answered */
async function sessions(page: Page): Promise<void> {
  await stage(page)
  await visit(page, '/preferences/sessions', page.getByTestId('session-revoke-ses-laptop'))
}

/** My sessions with the laptop's row asked: the confirm strip is open under it */
async function asked(page: Page): Promise<void> {
  await sessions(page)
  await page.getByTestId('session-revoke-ses-laptop').click()
  await expect(page.getByTestId('session-confirm-ses-laptop')).toBeVisible()
  await settle(page, 400)
}

// ── the reads (run in the page) ──────────────────────────────────────────

/** every row at rest: its name and each cell's word and title */
function readRows(): { name: string; cells: { text: string; title: string | null }[] }[] {
  return [...document.querySelectorAll<HTMLElement>('#main table tbody tr:not(.confirm-row)')].map((tr) => ({
    name: tr.querySelector('.namecell')!.textContent!.trim(),
    cells: [...tr.children].map((td) => {
      const span = td.querySelector('[title]')
      return { text: td.textContent!.trim(), title: span ? span.getAttribute('title') : null }
    }),
  }))
}

/** the manifest's extra, and C11's fit read: the table against the box
 *  that holds it, how far the page, the pane and the topic reach past
 *  themselves (a table wider than its section scrolls the topic), every
 *  row with each dated cell's word, title, painted width and ink ratio (the
 *  colours painted into one pixel as the browser mixes them, every ground
 *  from the page up to the word), and the open strip's test ids. One
 *  function: the page sees its source alone */
function readEvidence(): unknown {
  const r = (e: Element) => e.getBoundingClientRect()
  const past = (e: Element) => e.scrollWidth - e.clientWidth
  const table = document.querySelector('#main table')!
  const body = table.closest('.tor-section')!.querySelector('.tor-section-body')!
  const fit = {
    table: Math.round(r(table).width),
    section: Math.round(r(body).width),
    over: Math.max(0, Math.round(r(table).right - r(body).right)),
    document: Math.max(0, document.documentElement.scrollWidth - innerWidth),
    // a phone's layout viewport widens past the device when the page does
    // not fit, and the document reads 0 then: the device's own width is asked
    viewport: Math.max(0, innerWidth - Math.round(visualViewport?.width ?? innerWidth)),
    main: past(document.getElementById('main')!),
    pane: past(document.querySelector('.prefs-pane')!),
    topic: past(document.querySelector('.topic-body')!),
  }
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const g = canvas.getContext('2d', { willReadFrequently: true })!
  const paint = (layers: [string, number][]): number[] => {
    g.clearRect(0, 0, 1, 1)
    for (const [colour, alpha] of layers) {
      g.globalAlpha = alpha
      g.fillStyle = colour
      g.fillRect(0, 0, 1, 1)
    }
    return [...g.getImageData(0, 0, 1, 1).data].slice(0, 3)
  }
  const light = (rgb: number[]): number => {
    const [cr, cg, cb] = rgb.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * cr! + 0.7152 * cg! + 0.0722 * cb!
  }
  const ratio = (el: Element, ink: string): number => {
    const ground: [string, number][] = [[getComputedStyle(document.documentElement).backgroundColor, 1], [getComputedStyle(document.body).backgroundColor, 1]]
    const chain: Element[] = []
    for (let a: Element | null = el; a && a !== document.body; a = a.parentElement) chain.unshift(a)
    let opacity = 1
    for (const a of chain) {
      const s = getComputedStyle(a)
      opacity *= Number(s.opacity)
      ground.push([s.backgroundColor, 1])
    }
    const back = light(paint(ground))
    const fore = light(paint([...ground, [ink, opacity]]))
    return Math.round(((Math.max(back, fore) + 0.05) / (Math.min(back, fore) + 0.05)) * 100) / 100
  }
  const rows = [...table.querySelectorAll<HTMLElement>('tbody tr:not(.confirm-row)')].map((tr) => ({
    name: tr.querySelector('.namecell')!.textContent!.trim(),
    h: Math.round(r(tr).height),
    cells: [...tr.children].map((td) => {
      const span = td.querySelector('[title]')
      const ink = span ? getComputedStyle(span).color : null
      return {
        text: td.textContent!.trim(),
        title: span ? span.getAttribute('title') : null,
        w: Math.round(r(td).width),
        ...(span ? { wordW: Math.round(r(span).width), ink, ratio: ratio(span, ink!) } : {}),
      }
    }),
  }))
  const strip = document.querySelector('.cstrip')
  return {
    ...fit,
    rows,
    strip: strip
      ? {
          testid: strip.getAttribute('data-testid'),
          verbTestid: strip.querySelector('.cstrip-actions .btn')?.getAttribute('data-testid') ?? null,
          verb: strip.querySelector('.cstrip-actions .btn')?.textContent?.trim() ?? null,
        }
      : null,
  }
}

/** the house's absolute time as the page writes it (`absTime`'s own
 *  options, in the page's locale and zone): the title a full date rides */
const absInPage = (page: Page, ms: number): Promise<string> =>
  page.evaluate((ms) => new Date(ms).toLocaleString(undefined, { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' }), ms)

const maskStamp = (page: Page) =>
  page.evaluate(() => document.querySelectorAll('.about dd.tor-mono, .nav-info-stamp').forEach((e) => (e.textContent = 'edge-pair')))

// ── C11: the expiry reads forward ────────────────────────────────────────

/** the design's widths for the lot: a laptop, a phone, the narrowest phone */
const SIZES = [
  { tag: '1440', width: 1440, height: 1000, touch: false },
  { tag: '390', width: 390, height: 1600, touch: true },
  { tag: '320', width: 320, height: 1400, touch: true },
] as const

for (const size of SIZES) {
  test.describe(`C11 My sessions at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })
    test.beforeEach(async ({ page }) => {
      await page.emulateMedia({ reducedMotion: 'reduce' })
    })

    test(`C11 ${size.tag}: a session good for 44 hours reads "in 1d", one ended "4h ago", the full dates in the titles`, async ({ page, clean }) => {
      await sessions(page)
      const rows = await page.evaluate(readRows)
      clean('the sessions list')
      // the past columns keep relTime's words; Expires reads forward for a
      // session still good (it read "just now") and back for one ended
      expect(rows).toEqual([
        {
          name: 'Firefox on the build laptop',
          cells: [
            { text: 'Firefox on the build laptop', title: null },
            { text: '1mo ago', title: await absInPage(page, WRITTEN - 12 * DAY) },
            { text: '28d ago', title: await absInPage(page, WRITTEN) },
            { text: 'in 1d', title: await absInPage(page, LAPTOP_EXPIRES) },
            { text: '', title: null },
          ],
        },
        {
          name: 'unnamed device',
          cells: [
            { text: 'unnamed device', title: null },
            { text: '11mo ago', title: await absInPage(page, WRITTEN - 310 * DAY) },
            { text: 'never', title: null },
            { text: '4h ago', title: await absInPage(page, UNNAMED_EXPIRES) },
            { text: '', title: null },
          ],
        },
      ])
    })

    test(`C11 ${size.tag}: the table is no wider than its section, and nothing scrolls sideways`, async ({ page, clean }) => {
      await sessions(page)
      const read = (await page.evaluate(readEvidence)) as { table: number; section: number; over: number; document: number; viewport: number; main: number; pane: number; topic: number }
      clean('the sessions list')
      expect(read.over, 'the table ends inside its section').toBe(0)
      expect(read.table).toBeLessThanOrEqual(read.section)
      expect({ document: read.document, viewport: read.viewport, main: read.main, pane: read.pane, topic: read.topic }, 'nothing scrolls sideways').toEqual({ document: 0, viewport: 0, main: 0, pane: 0, topic: 0 })
    })

    test(`C11 ${size.tag}: the strip's verb is found by session-confirm-verb-<id>`, async ({ page, clean }) => {
      await sessions(page)
      await page.getByTestId('session-revoke-ses-laptop').click()
      const verb = page.getByTestId('session-confirm-verb-ses-laptop')
      await expect(verb, 'the strip\'s verb by its bound test id').toBeVisible()
      await expect(verb).toHaveText('Revoke')
      // the page held the template string as its test id (unbound)
      await expect(page.locator('[data-testid="`session-confirm-verb-${s.id}`"]')).toHaveCount(0)
      clean('the strip')
    })
  })
}

// ── E: the lot's evidence pair (under TOR_TF_PAIRS alone) ────────────────

const VIEWS: { name: string; open: (page: Page) => Promise<void> }[] = [
  { name: 'pref-sessions', open: sessions },
  { name: 'pref-sessions-asked', open: asked },
]

for (const size of PAIRS ? SIZES : []) {
  test.describe(`sessions evidence at ${size.tag}`, () => {
    test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch })

    for (const theme of ['light', 'dark'] as const) {
      for (const view of VIEWS) {
        test(`E @pair sessions-lot3 ${view.name} ${theme} ${size.tag}`, async ({ page }) => {
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          await view.open(page)
          await maskStamp(page)
          const axe: { axe?: string[] } = {}
          const table = await keep(page, `${view.name}-${theme}-${size.tag}`, axe)
          table([], await page.evaluate(readEvidence))
        })
      }
    }
  })
}
