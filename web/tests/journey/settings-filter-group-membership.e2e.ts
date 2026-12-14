/**
 * THE MEMBERSHIP PERSISTS THROUGH THE SETTINGS' FILTERS SECTION, AND THE CHIP's REMOVE TAKES THE
 * FLOOR (openspec fix-filter-group-membership-persist; J1 and the floor's journey leg).
 *
 * THE FINDING (measured on the tip through the public API and in the browser): the section
 * assigned a saved filter to a filter group by PUTting `groupId` (the SCOPE group's field, which
 * the server cleared outside scope=group): the pick toasted "assigned" and painted a chip, and
 * after the reload the chip was gone and the filter back under Ungrouped. A false success end to
 * end; the chip, never stored, had never rendered from a server row: its remove was 12 by 15 at
 * the floor of 44.
 *
 * THE WORLD is the cell's own, through the public API, idempotent and removed after: two filter
 * groups (one for J1, one holding five members seeded by the LAWFUL wire, the create's `group`),
 * and two ungrouped saved filters. Every test resets its rows first (J1's filter under
 * Ungrouped, the five members in their group), so the four tiers and a re-run see one world.
 *
 * J1: at 1440 and at 390, both themes by the H1 recipe (the media emulated, the stored mode
 * cleared before the app's scripts, the page navigated once): pick the group for the first
 * filter: the chip lists under the group; RELOAD: still there, the second filter under
 * Ungrouped (ON THE TIP: gone after the reload); the chip's remove: back under Ungrouped after
 * a reload; zero failed fetches.
 *
 * THE FLOOR: at 390 with touch, both themes, the five-member group's chips WRAP: every remove
 * hits at least 44 by 44 walked from its centre while the hit stays inside it (the wrapped
 * lines' too), every group row stands at least 44 tall, and a REAL tap 3 px inside the right
 * edge of a second line's remove removes the chip. ON THE TIP no chip renders (the read saw the
 * scope group alone); under the floor without the chip lines' pitch the wrapped lines' removes
 * hit 44 by 24 (design 2, F1's measure). At 1440 with a mouse every remove hits at least 24 by
 * 24 and the remove's PAINTED box is as written (the transparent inset moves nothing).
 *
 * fix-narrow-tier-overflow (item 1, design 1.1 and design 5, P1.2) ADDS THE ROW VERBS' CELLS over
 * the four member counts the wrap shows: groups of 1, 2, 3 and 5 members (TWO and THREE are the
 * cells' own, made through the API inside each and removed after — the standing cells count the
 * page's removes; ONE takes its one member, a wide chip, for the cells alone). THE FINDING on the tip at 390 touch: the three row verbs (Move up, Move
 * down, Delete group) hit 24 by 24 on every row, and the one-member row with a wide chip SPLIT
 * them (Move up and Move down on the chips' line, Delete alone under): `.grow` wraps and each
 * verb was a flex item of its own beside a spacer. THE RULING: the three verbs are ONE unit
 * (`.grow-verbs`, its own auto margin right-aligning it), and under a coarse pointer each takes
 * the BOX floor (44 by 44), never a band. GATED at 390 touch, both themes: every verb hits at
 * least 44 by 44; the three stand on ONE line (their tops within 1 px); the unit is
 * right-aligned (the last verb's right edge at the row's content edge, 1 px); a REAL tap 1 px
 * inside Move down's edge on the first row moves the group; at 1440 with a mouse every verb
 * hits at least 24 by 24, its painted box 24 square (the fine pointer's floor stands: the
 * control), the three on one line and right-aligned, inline on the name's line where the row's
 * chips sit on one line. THE MUTANTS: m1-a the auto margin dropped (left-aligned under); m1-b
 * the coarse block dropped (24 by 24); m1-c the container unwrapped (the wide-chip row
 * splits); m1-d a band on a verb.
 */
import { expect, type Locator, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const PROJECT = 'demo'
const STAMP = Date.now().toString(36)
const PREFIX = `fgm ${STAMP}`
const FILTER = 'status==passed'
const ONE = `${PREFIX} one`
const FIVE = `${PREFIX} five`
const ALPHA = `${PREFIX} alpha`
const BETA = `${PREFIX} beta`
const MEMBERS = ['member one', 'member two', 'member three', 'member four', 'member five'].map((m) => `${PREFIX} ${m}`)
const groupIds: string[] = []
const filterIds: string[] = []
let alphaId = ''
const memberIds: string[] = []
// fix-narrow-tier-overflow: the verbs' cells' OWN two groups (2 and 3 members), made inside the cell and
// removed after — the standing cells count the page's removes (five: FIVE's), so the world stays theirs
const TWO = `${PREFIX} two`
const THREE = `${PREFIX} three`
const PAIR = ['pair one', 'pair two'].map((m) => `${PREFIX} ${m}`)
const TRIO = ['trio one', 'trio two', 'trio three'].map((m) => `${PREFIX} ${m}`)

type IdBody = { data?: { id?: string }; id?: string }
const idOf = (body: IdBody): string => body.data?.id ?? body.id ?? ''
const escapeRe = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

/** a leftover of an earlier run of this file (its afterAll never ran) goes first */
async function sweepLeftovers(request: import('@playwright/test').APIRequestContext): Promise<void> {
  const filters = ((await (await request.get(`/api/v1/projects/${PROJECT}/filters`)).json()) as { data?: { id: string; name?: string }[] }).data ?? []
  for (const f of filters) if ((f.name ?? '').startsWith('fgm ')) await request.delete(`/api/v1/projects/${PROJECT}/filters/${f.id}`)
  const groups = ((await (await request.get(`/api/v1/projects/${PROJECT}/settings/filter-groups`)).json()) as { data?: { id: string; name?: string }[] }).data ?? []
  for (const g of groups) if ((g.name ?? '').startsWith('fgm ')) await request.delete(`/api/v1/projects/${PROJECT}/settings/filter-groups/${g.id}`)
}

test.beforeAll(async ({ request }) => {
  await sweepLeftovers(request)
  for (const [name, position] of [[ONE, 900], [FIVE, 901]] as const) {
    const made = await request.post(`/api/v1/projects/${PROJECT}/settings/filter-groups`, { data: { name, position } })
    expect(made.ok(), `the cell creates its filter group ${name}`).toBe(true)
    groupIds.push(idOf((await made.json()) as IdBody))
  }
  for (const name of [ALPHA, BETA]) {
    const made = await request.post(`/api/v1/projects/${PROJECT}/filters`, { data: { name, filter: FILTER, favorite: false } })
    expect(made.ok(), 'the cell creates an ungrouped saved filter').toBe(true)
    const id = idOf((await made.json()) as IdBody)
    filterIds.push(id)
    if (name === ALPHA) alphaId = id
  }
  for (const name of MEMBERS) {
    // the lawful wire: the create carries the group's NAME
    const made = await request.post(`/api/v1/projects/${PROJECT}/filters`, { data: { name, filter: FILTER, favorite: false, group: FIVE } })
    expect(made.ok(), `the cell creates the member ${name} in its group`).toBe(true)
    const id = idOf((await made.json()) as IdBody)
    filterIds.push(id)
    memberIds.push(id)
  }
})

test.afterAll(async ({ request }) => {
  for (const id of filterIds) await request.delete(`/api/v1/projects/${PROJECT}/filters/${id}`)
  for (const id of groupIds) await request.delete(`/api/v1/projects/${PROJECT}/settings/filter-groups/${id}`)
  filterIds.length = 0
  groupIds.length = 0
})

/** every test starts from the one world: J1's filter under Ungrouped, the five members in their group (the lawful wire) */
test.beforeEach(async ({ request }) => {
  expect((await request.put(`/api/v1/projects/${PROJECT}/filters/${alphaId}`, { data: { group: '' } })).ok()).toBe(true)
  for (const id of memberIds) expect((await request.put(`/api/v1/projects/${PROJECT}/filters/${id}`, { data: { group: FIVE } })).ok()).toBe(true)
})

/** the theme by the H1 recipe (fix round 1, the UI review's F3): the media emulated, the page navigated ONCE,
 *  the stored mode cleared before the app's scripts so nothing shadows the emulated media (a stored mode
 *  written before the first boot pins that theme: the lane's fix1/theme-recipe-probe2.log) */
async function setTheme(page: Page, theme: 'light' | 'dark'): Promise<void> {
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
  await page.goto(SETTINGS)
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
}

const SETTINGS = `/settings?project=${PROJECT}&scope=project&section=filters`
const UNGROUPED = '.ungrouped .ung-name'

const groupRow = (page: Page, name: string) =>
  page.locator('[data-testid="fg-row"]').filter({ has: page.locator('.gname', { hasText: new RegExp(`^${escapeRe(name)}$`) }) })
const chipsOf = async (page: Page, name: string) => (await groupRow(page, name).locator('.member-chip').allTextContents()).map((t) => t.trim())
/** the ungrouped rows of THIS cell's world (the demo's own ungrouped filters are not its world) */
const ungroupedNames = async (page: Page) => (await page.locator(UNGROUPED).allTextContents()).map((t) => t.trim()).filter((t) => t.startsWith(PREFIX))

/** the zero-failed-fetches guard on the page this cell walks (it makes its own context, so the helpers'
 *  fixture page is not the one walked): HTTP >= 400 except the login door's designed 503 on auth=none, network
 *  failures except the events stream's designed client-close, and page errors */
function fetchGuard(page: Page): () => string[] {
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() >= 400 && !(r.request().method() === 'GET' && /\/api\/v1\/auth\/sessions$/.test(r.url()) && r.status() === 503)) {
      failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
    }
  })
  page.on('requestfailed', (r) => {
    if (r.method() === 'GET' && /\/api\/v1\/events/.test(r.url()) && (r.failure()?.errorText ?? '').includes('ERR_ABORTED')) return
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`)
  })
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  return () => failures
}

/** the section, loaded: its rows render and the filter list has answered */
async function sectionReady(page: Page): Promise<void> {
  await groupRow(page, ONE).waitFor({ state: 'visible', timeout: 15000 })
  await expect(groupRow(page, FIVE)).toBeVisible()
}

/** pick a filter group for an ungrouped filter: the row's select, then the option (the name, anchored) */
async function pick(page: Page, filterId: string, groupName: string): Promise<void> {
  await page.getByTestId(`assign-${filterId}`).click()
  await page.locator('.n-base-select-option').filter({ hasText: new RegExp(`^${escapeRe(groupName)}$`) }).first().click()
}

/** reload and wait for the section's own filter list to answer */
async function reload(page: Page): Promise<void> {
  const listed = page.waitForResponse((r) => r.url().includes(`/projects/${PROJECT}/filters`) && r.request().method() === 'GET')
  await page.reload()
  await listed
  await appReady(page)
  await sectionReady(page)
}

for (const tier of [{ name: '1440 with a mouse', viewport: { width: 1440, height: 900 }, touch: false }, { name: '390 with touch', viewport: { width: 390, height: 844 }, touch: true }] as const) {
  for (const theme of ['light', 'dark'] as const) {
    test(`J1 the membership persists through the Filters section at ${tier.name} (${theme}): the chip stays after the reload, its remove returns the filter to Ungrouped`, async ({ browser }) => {
      const context = await browser.newContext({ viewport: tier.viewport, hasTouch: tier.touch, isMobile: tier.touch, reducedMotion: 'reduce', colorScheme: theme })
      const page = await context.newPage()
      const failures = fetchGuard(page)
      try {
        await setTheme(page, theme)
        await sectionReady(page)
        // the world: the two filters are under Ungrouped (what else lists there is the read's own business:
        // ON THE TIP the five members list there too, no row carrying a scope group)
        expect(await ungroupedNames(page), 'the world: the two filters are under Ungrouped').toEqual(expect.arrayContaining([ALPHA, BETA]))
        expect(await chipsOf(page, ONE)).toEqual([])

        await pick(page, alphaId, ONE)
        await expect.poll(() => chipsOf(page, ONE), 'the pick lists the chip under the group').toEqual([ALPHA])

        await reload(page)
        expect(await chipsOf(page, ONE), 'after the reload the chip is still under its group').toEqual([ALPHA])
        expect(await ungroupedNames(page), 'after the reload the second filter is under Ungrouped').toContain(BETA)
        expect(await ungroupedNames(page), 'after the reload the first filter has left the ungrouped list').not.toContain(ALPHA)

        await groupRow(page, ONE).locator('.member-chip .member-x').click()
        await expect.poll(() => chipsOf(page, ONE), 'the remove takes the chip away').toEqual([])
        await reload(page)
        expect(await chipsOf(page, ONE), 'after the reload the chip is gone').toEqual([])
        expect(await ungroupedNames(page), 'after the reload the filter is back under Ungrouped').toEqual(expect.arrayContaining([ALPHA, BETA]))
        expect(failures(), 'zero failed fetches (no >= 400, no network failures, no page errors)').toEqual([])
      } finally {
        await context.close()
      }
    })
  }
}

type Measure = {
  rowHeights: number[]
  removes: { chip: string; group: string; painted: [number, number]; hit: [number, number] | null }[]
}

/** every remove's effective hit box: from its centre, walk each way while elementFromPoint stays inside THAT
 *  remove (a later line's remove eating the inset shrinks the measure, as a finger would find it); the group
 *  rows' heights beside them. Never read off a style. */
const measure = (page: Page): Promise<Measure> =>
  page.evaluate(() => {
    const inside = (el: Element, x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    const rows = [...document.querySelectorAll<HTMLElement>('[data-testid="fg-row"]')]
    rows.forEach((r) => r.scrollIntoView({ block: 'nearest' }))
    const rowHeights = rows.map((r) => Math.round(r.getBoundingClientRect().height))
    const removes = [...document.querySelectorAll<HTMLElement>('.member-x')].map((el) => {
      el.scrollIntoView({ block: 'center', inline: 'nearest' }) // clear of the phone tier's fixed bottom bar
      const r = el.getBoundingClientRect()
      const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
      const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
      const walk = (dx: number, dy: number, cx: number, cy: number) => {
        let n = 0
        while (n < 120 && inside(el, cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      let w = 0
      let h = 0
      let on: [number, number] | null = null
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(el, cx, cy)) continue
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
          on = [w, h]
        }
      }
      const row = el.closest('[data-testid="fg-row"]')
      return {
        chip: el.closest('.member-chip')?.textContent?.trim() ?? '?',
        group: row?.querySelector('.gname')?.textContent?.trim() ?? '?',
        painted: [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10] as [number, number],
        hit: on,
      }
    })
    return { rowHeights, removes }
  })

/** the chip lines of one group at ONE scroll position: how many chips sit on each line */
const chipLines = async (page: Page, name: string) =>
  groupRow(page, name).evaluate((row) => {
    row.scrollIntoView({ block: 'center' })
    const tops = [...row.querySelectorAll('.member-chip')].map((c) => Math.round(c.getBoundingClientRect().top))
    const lines = [...new Set(tops)].sort((a, b) => a - b)
    return lines.map((t) => tops.filter((x) => x === t).length)
  })

/** a remove of the group's SECOND chip line (null when the chips do not wrap) */
async function secondLineRemove(page: Page, name: string): Promise<Locator | null> {
  const row = groupRow(page, name)
  await row.evaluate((r) => r.scrollIntoView({ block: 'center' }))
  const removes = row.locator('.member-x')
  const n = await removes.count()
  const firstTop = (await removes.first().boundingBox())?.y ?? 0
  for (let i = 1; i < n; i++) {
    const b = await removes.nth(i).boundingBox()
    if (b && Math.abs(b.y - firstTop) > 4) return removes.nth(i)
  }
  return null
}

for (const theme of ['light', 'dark'] as const) {
  test(`the chip's remove at 390 with touch (${theme}): every remove hits at least 44 by 44 on the wrapped lines too, every group row stands 44 tall, and a real tap just inside the edge removes the chip`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    const failures = fetchGuard(page)
    try {
      await setTheme(page, theme)
      await sectionReady(page)
      expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the coarse pointer is the media').toBe(true)
      expect(await chipsOf(page, FIVE), 'the five members render as chips from the server\'s rows').toEqual(MEMBERS)
      const lines = await chipLines(page, FIVE)
      console.log(`${theme} 390 touch: the five-member group's chip lines ${JSON.stringify(lines)}`)
      expect(lines.length, 'the five-member group\'s chips wrap onto a second line').toBeGreaterThanOrEqual(2)

      const m = await measure(page)
      console.log(`${theme} 390 touch: row heights ${JSON.stringify(m.rowHeights)}; removes ${JSON.stringify(m.removes.map((r) => ({ chip: r.chip.replace(PREFIX, ''), painted: r.painted, hit: r.hit })))}`)
      expect(m.removes.length).toBe(MEMBERS.length)
      for (const r of m.removes) {
        expect(r.hit, `${theme}: the remove of ${r.chip} is on the page, hit from its centre`).not.toBeNull()
        expect(r.hit![0], `${theme}: the remove of ${r.chip} hits 44 wide`).toBeGreaterThanOrEqual(44)
        expect(r.hit![1], `${theme}: the remove of ${r.chip} hits 44 tall`).toBeGreaterThanOrEqual(44)
      }
      for (const [i, h] of m.rowHeights.entries()) expect(h, `${theme}: the group row ${i + 1} stands 44 tall`).toBeGreaterThanOrEqual(44)

      // a REAL tap 3 px inside a second line's remove's right edge
      const target = await secondLineRemove(page, FIVE)
      expect(target, 'a remove on the second chip line').not.toBeNull()
      const box = (await target!.boundingBox())!
      await page.touchscreen.tap(box.x + box.width - 3, box.y + box.height / 2)
      await expect.poll(async () => (await chipsOf(page, FIVE)).length, 'the tap removes the chip').toBe(MEMBERS.length - 1)
      await reload(page)
      expect((await chipsOf(page, FIVE)).length, 'after the reload the membership is gone').toBe(MEMBERS.length - 1)
      expect((await ungroupedNames(page)).length, 'after the reload the member is back under Ungrouped').toBe(3)
      expect(failures(), 'zero failed fetches (no >= 400, no network failures, no page errors)').toEqual([])
    } finally {
      await context.close()
    }
  })

  test(`the chip's remove at 1440 with a mouse (${theme}): every remove hits at least 24 by 24 and the painted box is as written`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    const failures = fetchGuard(page)
    try {
      await setTheme(page, theme)
      await sectionReady(page)
      expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the fine pointer is the media').toBe(true)
      expect(await chipsOf(page, FIVE)).toEqual(MEMBERS)
      const m = await measure(page)
      console.log(`${theme} 1440 mouse: row heights ${JSON.stringify(m.rowHeights)}; removes ${JSON.stringify(m.removes.map((r) => ({ painted: r.painted, hit: r.hit })))}`)
      expect(m.removes.length).toBe(MEMBERS.length)
      for (const r of m.removes) {
        expect(r.hit![0], `${theme}: the remove hits 24 wide`).toBeGreaterThanOrEqual(24)
        expect(r.hit![1], `${theme}: the remove hits 24 tall`).toBeGreaterThanOrEqual(24)
        // as written: the glyph's 12 by 15, no box widened (the inset is transparent)
        expect(r.painted[0], `${theme}: the remove's painted width is the glyph's`).toBeLessThanOrEqual(14)
        expect(r.painted[1], `${theme}: the remove's painted height is as written`).toBeLessThanOrEqual(17)
      }
      const chipBox = await groupRow(page, FIVE).locator('.member-chip').first().evaluate((c) => Math.round(c.getBoundingClientRect().height * 10) / 10)
      expect(chipBox, `${theme}: the chip's painted box is 20 tall, as written`).toBe(20)
      expect(failures(), 'zero failed fetches (no >= 400, no network failures, no page errors)').toEqual([])
    } finally {
      await context.close()
    }
  })
}

// ── fix-narrow-tier-overflow, item 1: the row verbs (design 1.1, P1.2) ─────

type VerbRead = {
  row: string
  members: number
  verbs: { label: string; painted: [number, number]; hit: [number, number] | null; top: number; right: number; centreY: number }[]
  /** the row's content right edge (its box minus its right padding) */
  rowRight: number
  rowHeight: number
  nameCentreY: number
}

/** every group row's three verbs: their painted boxes, their hit boxes walked from their centres (the house's
 *  sweep: the wider read over the centre's floor and ceil), their tops and right edges, beside the row's
 *  content edge and the name's centre line. Never read off a style. */
const measureVerbs = (page: Page): Promise<VerbRead[]> =>
  page.evaluate(() => {
    const inside = (el: Element, x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    return [...document.querySelectorAll<HTMLElement>('[data-testid="fg-row"]')].map((row) => {
      row.scrollIntoView({ block: 'center' })
      const rr = row.getBoundingClientRect()
      const rs = getComputedStyle(row)
      const name = row.querySelector<HTMLElement>('.gname')
      const nr = name?.getBoundingClientRect() ?? null
      const verbs = [...row.querySelectorAll<HTMLElement>('.iconbtn')].map((el) => {
        const r = el.getBoundingClientRect()
        const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
        const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
        const walk = (dx: number, dy: number, cx: number, cy: number) => {
          let n = 0
          while (n < 120 && inside(el, cx + dx * (n + 1), cy + dy * (n + 1))) n++
          return n
        }
        let w = 0
        let h = 0
        let on: [number, number] | null = null
        for (const cx of cxs) {
          for (const cy of cys) {
            if (!inside(el, cx, cy)) continue
            w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
            h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
            on = [w, h]
          }
        }
        return { label: el.getAttribute('aria-label') ?? '', painted: [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10] as [number, number], hit: on, top: Math.round(r.top * 10) / 10, right: Math.round(r.right * 10) / 10, centreY: r.top + r.height / 2 }
      })
      return {
        row: name?.textContent?.trim() ?? '?',
        members: row.querySelectorAll('.member-chip').length,
        verbs,
        rowRight: Math.round((rr.right - parseFloat(rs.paddingRight)) * 10) / 10,
        rowHeight: Math.round(rr.height * 10) / 10,
        nameCentreY: nr ? nr.top + nr.height / 2 : -1,
      }
    })
  })

/** how many lines each row's chips sit on */
const chipLineCounts = (page: Page): Promise<number[]> =>
  page.evaluate(() => [...document.querySelectorAll<HTMLElement>('[data-testid="fg-row"]')].map((row) => new Set([...row.querySelectorAll('.member-chip')].map((c) => Math.round(c.getBoundingClientRect().top))).size))

const groupPositions = (page: Page): Promise<string[]> => page.locator('[data-testid="fg-row"] .gname').allTextContents()

/** THE VERBS' CELLS' OWN WORLD, made through the public API inside the cell and undone after: TWO (two
 *  members) and THREE (three) beside the standing ONE and FIVE (the four member counts the wrap shows),
 *  and ONE taking its one member (a wide chip: the tip's split row). The standing cells count the page's
 *  removes, so none of this outlives the cell; the position swap the tap makes is undone through the API. */
async function withVerbWorld(page: Page, body: () => Promise<void>): Promise<void> {
  const base = `/api/v1/projects/${PROJECT}`
  const groups = ((await (await page.request.get(`${base}/settings/filter-groups`)).json()) as { data?: { id: string; name: string }[] }).data ?? []
  const one = groups.find((g) => g.name === ONE)?.id ?? ''
  const five = groups.find((g) => g.name === FIVE)?.id ?? ''
  expect(Boolean(one && five), "the cell's groups ONE and FIVE are listed").toBe(true)
  const made: { filters: string[]; groups: string[] } = { filters: [], groups: [] }
  const makeGroup = async (name: string, position: number): Promise<string> => {
    const res = await page.request.post(`${base}/settings/filter-groups`, { data: { name, position } })
    expect(res.ok(), `the cell creates its group ${name} (${res.status()})`).toBe(true)
    const id = idOf((await res.json()) as IdBody)
    made.groups.push(id)
    return id
  }
  const makeMember = async (name: string, group: string): Promise<void> => {
    const res = await page.request.post(`${base}/filters`, { data: { name, filter: FILTER, favorite: false, group } })
    expect(res.ok(), `the cell creates the member ${name} in its group (${res.status()})`).toBe(true)
    made.filters.push(idOf((await res.json()) as IdBody))
  }
  try {
    await makeGroup(TWO, 902)
    await makeGroup(THREE, 903)
    for (const name of PAIR) await makeMember(name, TWO)
    for (const name of TRIO) await makeMember(name, THREE)
    expect((await page.request.put(`${base}/filters/${alphaId}`, { data: { group: ONE } })).ok(), 'ONE takes its one member').toBe(true)
    await body()
  } finally {
    // the world goes: the members, the two groups; the swap undone (a Move down on the first row exchanges
    // ONE's position with FIVE's); ONE's member released
    for (const id of made.filters) await page.request.delete(`${base}/filters/${id}`)
    for (const id of made.groups) await page.request.delete(`${base}/settings/filter-groups/${id}`)
    for (const [id, position] of [[one, 900], [five, 901]] as const) await page.request.patch(`${base}/settings/filter-groups/${id}`, { data: { position } })
    await page.request.put(`${base}/filters/${alphaId}`, { data: { group: '' } })
  }
}

for (const theme of ['light', 'dark'] as const) {
  test(`fix-narrow-tier-overflow P1.2: the row verbs at 390 with touch (${theme}): on rows of 1, 2, 3 and 5 members every verb hits at least 44 by 44, the three stand on ONE line, right-aligned at the row's content edge, and a real tap 1 px inside Move down's edge on the first row moves the group`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    const failures = fetchGuard(page)
    try {
      await setTheme(page, theme)
      await sectionReady(page)
      await withVerbWorld(page, async () => {
        await reload(page)
        expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the coarse pointer is the media').toBe(true)
        const before = await groupPositions(page)
        expect(before, 'the world in the position order: ONE first (its one member, a wide chip), then FIVE, TWO, THREE').toEqual([ONE, FIVE, TWO, THREE])
        expect(await chipsOf(page, ONE), 'ONE carries its one wide chip').toEqual([ALPHA])
        const m = await measureVerbs(page)
        expect(m.map((r) => r.members), 'the member counts of the four rows').toEqual([1, 5, 2, 3])
        // every row's line is logged BEFORE the first assertion (the oracle reads all four rows on the tip)
        for (const r of m) {
          console.log(`${theme} 390 touch: "${r.row.replace(PREFIX, '')}" (${r.members} member(s)), the row ${r.rowHeight} tall: ${r.verbs.map((v) => `${v.label} painted ${v.painted.join(' by ')} hit ${v.hit ? v.hit.join(' by ') : 'none'} top ${v.top} right ${v.right}`).join(' | ')}; the row's content right ${r.rowRight}`)
        }
        for (const r of m) {
          expect(r.verbs.map((v) => v.label), `${theme}: the row's three verbs`).toEqual(['Move up', 'Move down', 'Delete group'])
          for (const v of r.verbs) {
            expect(v.hit, `${theme}: ${v.label} is on the page, hit from its centre`).not.toBeNull()
            expect(v.hit![0], `${theme}: ${v.label} hits 44 wide (m1-b: 24 by 24)`).toBeGreaterThanOrEqual(44)
            expect(v.hit![1], `${theme}: ${v.label} hits 44 tall (m1-b; m1-d: a band on a verb)`).toBeGreaterThanOrEqual(44)
          }
          // ONE LINE (m1-c: the wide-chip row splits on the tip) and RIGHT-ALIGNED (m1-a: the auto margin dropped)
          const tops = r.verbs.map((v) => v.top)
          expect(Math.max(...tops) - Math.min(...tops), `${theme}: the three verbs of "${r.row.replace(PREFIX, '')}" stand on ONE line (their tops within 1 px: ${tops.join(', ')})`).toBeLessThanOrEqual(1)
          const last = r.verbs[2]!
          expect(Math.abs(last.right - r.rowRight), `${theme}: the last verb's right edge (${last.right}) is the row's content edge (${r.rowRight})`).toBeLessThanOrEqual(1)
          expect(r.rowHeight, `${theme}: the row stands 44 tall`).toBeGreaterThanOrEqual(44)
        }
        // A REAL TAP 1 px inside Move down's RIGHT edge on the FIRST row moves the group (ONE and FIVE exchange positions)
        const first = groupRow(page, ONE)
        await first.evaluate((row) => row.scrollIntoView({ block: 'center' }))
        const moveDown = (await first.locator('.iconbtn[aria-label="Move down"]').boundingBox())!
        await page.touchscreen.tap(moveDown.x + moveDown.width - 1, moveDown.y + moveDown.height / 2)
        await expect.poll(() => groupPositions(page), 'the tap moved the first group down one place').toEqual([FIVE, ONE, TWO, THREE])
        await reload(page)
        expect(await groupPositions(page), 'after the reload the order stands').toEqual([FIVE, ONE, TWO, THREE])
      })
      // the world is the standing one again: the two groups gone, the order restored, ONE without its member
      await reload(page)
      expect(await groupPositions(page), "the order and the world are restored by the cell").toEqual([ONE, FIVE])
      expect(await chipsOf(page, ONE), 'ONE carries no member again').toEqual([])
      expect(await ungroupedNames(page), 'the ungrouped filters are the standing two again').toEqual([ALPHA, BETA])
      expect(failures(), 'zero failed fetches (no >= 400, no network failures, no page errors)').toEqual([])
    } finally {
      await context.close()
    }
  })

  test(`fix-narrow-tier-overflow P1.2: the row verbs at 1440 with a mouse (${theme}): every verb hits at least 24 by 24, its painted box 24 square, the three on one line and right-aligned, inline on the name's line where the chips sit on one line`, async ({ browser }) => {
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce', colorScheme: theme })
    const page = await context.newPage()
    const failures = fetchGuard(page)
    try {
      await setTheme(page, theme)
      await sectionReady(page)
      await withVerbWorld(page, async () => {
        await reload(page)
        expect(await page.evaluate(() => matchMedia('(pointer: fine)').matches), 'the fine pointer is the media').toBe(true)
        const m = await measureVerbs(page)
        const lines = await chipLineCounts(page)
        expect(m.map((r) => r.members), 'the member counts of the four rows').toEqual([1, 5, 2, 3])
        for (const r of m) {
          console.log(`${theme} 1440 mouse: "${r.row.replace(PREFIX, '')}" (${r.members} member(s)), the row ${r.rowHeight} tall, the name's centre y ${Math.round(r.nameCentreY)}: ${r.verbs.map((v) => `${v.label} painted ${v.painted.join(' by ')} hit ${v.hit ? v.hit.join(' by ') : 'none'} centre y ${Math.round(v.centreY * 10) / 10} top ${v.top} right ${v.right}`).join(' | ')}; the row's content right ${r.rowRight}`)
        }
        console.log(`${theme} 1440 mouse: the rows' chip lines ${JSON.stringify(lines)}`)
        // THE FINE POINTER's FLOOR STANDS (the control, tip-green): a row whose chips sit on ONE line carries its
        // verbs inline on the name's line; a row whose chips wrap (the journey's long stamped names at five
        // members) carries them on its last chip line — the tip's own reading, byte-identical after
        for (const [i, r] of m.entries()) {
          for (const v of r.verbs) {
            expect(v.hit, `${theme}: ${v.label} is on the page`).not.toBeNull()
            expect(v.hit![0], `${theme}: ${v.label} hits 24 wide`).toBeGreaterThanOrEqual(24)
            expect(v.hit![1], `${theme}: ${v.label} hits 24 tall`).toBeGreaterThanOrEqual(24)
            expect(v.painted, `${theme}: ${v.label}'s painted box stays 24 square with a mouse`).toEqual([24, 24])
          }
          const tops = r.verbs.map((v) => v.top)
          expect(Math.max(...tops) - Math.min(...tops), `${theme}: the three verbs share one line`).toBeLessThanOrEqual(1)
          const last = r.verbs[2]!
          expect(Math.abs(last.right - r.rowRight), `${theme}: the unit is right-aligned at the row's content edge (${last.right} vs ${r.rowRight})`).toBeLessThanOrEqual(1)
          if (lines[i] === 1) {
            for (const v of r.verbs) expect(Math.abs(v.centreY - r.nameCentreY), `${theme}: ${v.label} stands inline on the name's line (${v.centreY} vs ${r.nameCentreY})`).toBeLessThanOrEqual(3)
          }
        }
        expect(lines.filter((n) => n === 1).length, `${theme}: at least one row keeps its chips on one line at 1440 (the inline leg is read)`).toBeGreaterThanOrEqual(1)
      })
      await reload(page)
      expect(await groupPositions(page), `${theme}: the order and the world are restored by the cell`).toEqual([ONE, FIVE])
      expect(await ungroupedNames(page), `${theme}: the ungrouped filters are the standing two again`).toEqual([ALPHA, BETA])
      expect(failures(), 'zero failed fetches (no >= 400, no network failures, no page errors)').toEqual([])
    } finally {
      await context.close()
    }
  })
}
