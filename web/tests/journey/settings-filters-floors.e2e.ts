/**
 * THE SETTINGS' FILTERS ROWS KEEP THE 44px COARSE FLOOR (openspec
 * fix-phone-tier-report-and-picker-defects, fix round 1, the UI review's F2;
 * the master's ruling on the one value the revival adds).
 *
 * THE FINDING (the UI review, measured on the landing by `elementFromPoint`
 * at 390 touch): the nine rules item 7 moved back inside
 * `FilterGroupsEditor.vue`'s style block revive `.ung-row { padding: 3px 0 }`,
 * which packs the three "Choose a group…" selects (a 28px face) at a 34px
 * pitch; base.css's coarse band (`.n-base-selection::before { inset: calc(50%
 * - 22px) 0 }`, 44px tall, "reaches into the row's gaps above and below,
 * never sideways into a neighbour") is then eaten by the LATER row's band —
 * the hit boxes 34, 34, 44 against the parent's 44, 44, 44 (the STYLEGUIDE's
 * own warning: never `.tor-hit`, a later sibling's band eats the inset).
 * THE FIX: beside the moved values, `@media (pointer: coarse) { .ung-row {
 * min-height: 44px } }` — the BOX floor on the row, the stacked-row law's
 * shape; a pointer query, not a width line (the component's breakpoint law
 * untouched).
 *
 * THE PIN: at 390 with touch, both themes, the three ungrouped rows' selects
 * each hit 44 tall (MEASURED: from each control's centre, the walk outwards
 * while `elementFromPoint` stays inside that control — never read off a
 * style); at 1440 with a mouse the rows keep the written pitch (34px boxes,
 * the floor gated to the coarse pointer). THE WORLD is the cell's own,
 * through the public API, idempotent and removed after: one filter group and
 * three saved filters left ungrouped. The theme by the ONE-navigation recipe
 * (fix round 1, UI-F3: the media emulated, the stored mode cleared before the
 * app's scripts, the page navigated once). ON THE LANDING: RED at 390 (34, 34, 44).
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const PROJECT = 'demo'
const STAMP = Date.now().toString(36)
const PREFIX = `sff ${STAMP}`
const FILTER = 'status==passed'
const groupIds: string[] = []
const filterIds: string[] = []

type IdBody = { data?: { id?: string }; id?: string }
const idOf = (body: IdBody): string => body.data?.id ?? body.id ?? ''

/** a leftover of an earlier run of this file (its afterAll never ran) goes first */
async function sweepLeftovers(request: import('@playwright/test').APIRequestContext, prefix: string): Promise<void> {
  const filters = ((await (await request.get(`/api/v1/projects/${PROJECT}/filters`)).json()) as { data?: { id: string; name?: string }[] }).data ?? []
  for (const f of filters) if ((f.name ?? '').startsWith(prefix)) await request.delete(`/api/v1/projects/${PROJECT}/filters/${f.id}`)
  const groups = ((await (await request.get(`/api/v1/projects/${PROJECT}/settings/filter-groups`)).json()) as { data?: { id: string; name?: string }[] }).data ?? []
  for (const g of groups) if ((g.name ?? '').startsWith(prefix)) await request.delete(`/api/v1/projects/${PROJECT}/settings/filter-groups/${g.id}`)
}

test.beforeAll(async ({ request }) => {
  await sweepLeftovers(request, 'sff ')
  const group = await request.post(`/api/v1/projects/${PROJECT}/settings/filter-groups`, { data: { name: `${PREFIX} group`, position: 0 } })
  expect(group.ok(), 'the cell creates its filter group').toBe(true)
  groupIds.push(idOf((await group.json()) as IdBody))
  for (const name of ['alpha', 'beta', 'gamma']) {
    const made = await request.post(`/api/v1/projects/${PROJECT}/filters`, { data: { name: `${PREFIX} ${name}`, filter: FILTER, favorite: false } })
    expect(made.ok(), 'the cell creates an ungrouped saved filter').toBe(true)
    filterIds.push(idOf((await made.json()) as IdBody))
  }
})

test.afterAll(async ({ request }) => {
  for (const id of filterIds) await request.delete(`/api/v1/projects/${PROJECT}/filters/${id}`)
  for (const id of groupIds) await request.delete(`/api/v1/projects/${PROJECT}/settings/filter-groups/${id}`)
  filterIds.length = 0
  groupIds.length = 0
})

/** the theme by the H1 recipe (fix round 1, the UI review's F3): the media emulated,
 *  the page navigated ONCE, the stored mode cleared before the app's scripts so nothing
 *  shadows the emulated media (a stored mode written before the first boot pins that
 *  theme: the lane's fix1/theme-recipe-probe2.log) */
async function setTheme(page: Page, theme: 'light' | 'dark', url: string): Promise<void> {
  await page.emulateMedia({ colorScheme: theme })
  await page.addInitScript(() => {
    localStorage.removeItem('testorama.theme')
    for (const key of Object.keys(localStorage)) {
      if (!key.startsWith('testorama.prefs.v1:')) continue
      try {
        const bucket = JSON.parse(localStorage.getItem(key) ?? 'null') as { values?: Record<string, unknown> } | null
        if (bucket && typeof bucket === 'object' && bucket.values && typeof bucket.values === 'object' && 'theme' in bucket.values) {
          delete bucket.values.theme
          localStorage.setItem(key, JSON.stringify(bucket))
        }
      } catch {
        /* not the store's shape: nothing to clear */
      }
    }
  })
  await page.goto(url)
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
}

const SETTINGS = `/settings?project=${PROJECT}&scope=project&section=filters`
const ROWS = '.ungrouped .ung-row'

/** the effective hit box of each row's select: from its centre, walk each way while elementFromPoint stays inside THAT control (a later sibling's band eating the inset shrinks the measure, as a finger would find it) */
const hitBoxes = (page: Page) =>
  page.evaluate((sel) => {
    const inside = (el: Element, x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    return [...document.querySelectorAll<HTMLElement>(sel)].map((row) => {
      const el = row.querySelector<HTMLElement>('[data-testid^="assign-"]')
      if (!el) return { w: -1, h: -1, rowH: -1 }
      el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
      const r = el.getBoundingClientRect()
      const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
      const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
      const walk = (dx: number, dy: number, cx: number, cy: number) => {
        let n = 0
        while (n < 80 && inside(el, cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      let w = 0
      let h = 0
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(el, cx, cy)) continue
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
        }
      }
      return { w, h, rowH: Math.round(row.getBoundingClientRect().height * 10) / 10 }
    })
  }, ROWS)

for (const theme of ['light', 'dark'] as const) {
  test(`the Filters rows at 390 touch (${theme}): the three ungrouped selects each hit 44 tall (the box floor on the row)`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    const failures: string[] = []
    page.on('response', (r) => { if (r.status() >= 400 && !/\/api\/v1\/auth\/sessions$/.test(r.url())) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`) })
    page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 160)}`))
    try {
      await setTheme(page, theme, SETTINGS)
      await page.locator(ROWS).first().waitFor({ state: 'visible', timeout: 15000 })
      expect(await page.locator(ROWS).count(), 'the three ungrouped rows render').toBe(3)
      const boxes = await hitBoxes(page)
      console.log(`${theme} 390 touch: hit boxes ${JSON.stringify(boxes)}; (pointer: coarse)=${await page.evaluate(() => matchMedia('(pointer: coarse)').matches)}`)
      expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches)).toBe(true)
      for (const [i, b] of boxes.entries()) {
        expect(b.w, `${theme}: the select ${i + 1} is on the page, hit from its centre`).toBeGreaterThan(100)
        // the floor by the walk's own count (a 44px band reads 44 or 45 by pixel alignment; an eaten one reads the row's pitch)
        expect(b.h, `${theme}: the select ${i + 1} hits 44 tall (the coarse floor)`).toBeGreaterThanOrEqual(44)
      }
      expect(failures, 'zero failed fetches').toEqual([])
    } finally {
      await context.close()
    }
  })

  test(`the Filters rows at 1440 with a mouse (${theme}): the rows keep the written pitch (the floor is the coarse pointer's alone)`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    try {
      await setTheme(page, theme, SETTINGS)
      await page.locator(ROWS).first().waitFor({ state: 'visible', timeout: 15000 })
      const boxes = await hitBoxes(page)
      console.log(`${theme} 1440 mouse: row heights ${JSON.stringify(boxes.map((b) => b.rowH))}; hit heights ${JSON.stringify(boxes.map((b) => b.h))}`)
      expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches)).toBe(false)
      for (const b of boxes) expect(b.rowH, `${theme}: a row's box keeps the written 34px pitch`).toBe(34)
    } finally {
      await context.close()
    }
  })
}
