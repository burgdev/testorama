/**
 * One column head (openspec refine-shell-and-tables, UX24, R6; the delta
 * "A column head has one form"; openspec fix-tables-rest, R2 and R5; the
 * deltas "A column head stands on its cells' side" and "The registry's
 * table row keeps every cell on its line").
 *
 *   J4    at 1440 each head of Test runs, Test runs grouped, the projects
 *         table, Storage, the wide Defects table and a dashboard widget in
 *         its table form computes the size, weight, colour, case and
 *         tracking of the Milestones table's heads, its sort control
 *         included, and the head keeps the height it had before the form
 *         (the base's, pinned below). THE SIDES: each head that shows a word
 *         computes the text alignment of the cell under it (the row's cells
 *         read in order, row headers included; the grouped list read on a
 *         run row and on the group head; a column the row's cells do not
 *         reach is passed over). THE CELL: on the Defects host the Status
 *         cell is a table cell ending on its row's line, its glyph centred
 *         on the row's line (the title's or the verb's).
 *
 * THE ONE API WRITE is the sixth host's: a scratch board (one verdict-trend
 * widget in its table form) that leaves nothing behind (the law of
 * web/tests/visual/dashboardsTooltip.vis.ts): deleted by name before the
 * create, in J4's `finally` and in an `afterEach`. Every other read is a
 * page visit. The projects table's list form and the registry's table view
 * are picked by their own controls, in the context's own browser.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady } from './helpers'
import type { APIRequestContext, Locator, Page } from '@playwright/test'

// ── THE SCRATCH BOARD (the widget host's; dashboardsTooltip.vis.ts's law) ──

const BOARD_NAME = 'j4-table-heads-scratch'
/** the board of this test's own; an `afterEach` and J4's `finally` forget it */
let boardId: string | null = null

/** delete every board of our scratch NAME (by name, then by its id: the
 *  API deletes by id, the leak is known by name) */
async function deleteBoardByName(request: APIRequestContext): Promise<void> {
  boardId = null
  const list = (await (await request.get('/api/v1/projects/demo/dashboards')).json()) as { data?: Array<{ id: string; name: string }> }
  for (const b of list.data ?? []) {
    if (b.name === BOARD_NAME) await request.delete(`/api/v1/projects/demo/dashboards/${b.id}`)
  }
}

/** the scratch board, made once per test: one verdict-trend widget, the
 *  table form, 24 columns wide (the design's measured widget). The board
 *  of our NAME goes FIRST (a crashed predecessor's leak is cleaned before
 *  the create) */
async function ensureBoard(request: APIRequestContext): Promise<string> {
  if (boardId) return boardId
  await deleteBoardByName(request)
  const doc = {
    version: 2,
    name: BOARD_NAME,
    widgets: [
      {
        id: 'w1',
        type: 'verdict-trend',
        title: 'Verdict trend',
        gridPos: { x: 0, y: 0, w: 24, h: 9 },
        query: { source: 'runs' },
        display: { form: 'table' },
      },
    ],
  }
  const res = await request.post('/api/v1/projects/demo/dashboards', { data: { name: BOARD_NAME, doc } })
  expect(res.ok(), 'the scratch board is created').toBeTruthy()
  const created = (await res.json()) as { data?: { id?: string } }
  boardId = created.data?.id ?? null
  expect(boardId, 'the scratch board has an id').toBeTruthy()
  return boardId!
}

test.afterEach(async ({ request }) => {
  // a timed-out test abandons its body: the hook carries the cleanup
  await deleteBoardByName(request)
})

interface Host {
  name: string
  slug: string
  /** opens the host's table form; returns its thead */
  open: (page: Page, request: APIRequestContext) => Promise<Locator>
  /** the head's height at 1440, as it stood before the form */
  height: number
  /** the body rows THE SIDES read, each a selector under the table: the
   *  first row, and a grouped list's run row and group head */
  rows: string[]
  /** THE CELL, where a host owes it: the registry's Status cell */
  cell?: (thead: Locator) => Promise<StatusCell | null>
}

const HOSTS: Host[] = [
  {
    name: 'Test runs',
    slug: 'testruns',
    open: async (page) => {
      await page.goto('/projects/demo/testruns')
      await appReady(page)
      // the table from 1024 up, the two-line list below it (no head)
      await expect(page.locator('[data-testid="testrun-table"] a.ref, [data-testid="testrun-list"] li a').first()).toBeVisible()
      return page.locator('[data-testid="testrun-table"] thead')
    },
    height: 36.5,
    // the window's first data row (the spacer rows carry one spanning cell)
    rows: ['tbody.vwin tr[data-testrun]'],
  },
  {
    name: 'Test runs grouped',
    slug: 'testruns-grouped',
    open: async (page) => {
      await page.goto('/projects/demo/testruns?group_by=verdict')
      await appReady(page)
      const grouped = page.getByTestId('grouped-runs')
      // one group opened, so a shot shows the head over its run rows too
      await grouped.locator('[data-testid^="group-toggle-"]').first().click()
      await expect(grouped.locator('a.ref, [data-testid="grouped-rows"] a').first()).toBeVisible()
      // the grid from 1024 up, two-line rows below it (no head)
      return grouped.locator('thead')
    },
    height: 36.5,
    rows: ['tbody tr.ghead', 'tbody tr.grow'],
  },
  {
    name: 'the projects table',
    slug: 'projects',
    open: async (page) => {
      await page.goto('/projects')
      await appReady(page)
      // the toggle is the wide tiers' own: below 1024 the two-line rows
      // stand, and there is no head
      const toggle = page.getByRole('button', { name: 'List view' })
      if (page.viewportSize()!.width >= 1024) {
        await toggle.click()
        const table = page.locator('table.ptable')
        await expect(table.locator('tbody tr').first()).toBeVisible()
        return table.locator('thead')
      }
      await expect(page.locator('ul.prows li').first()).toBeVisible()
      return page.locator('table.ptable thead')
    },
    height: 36.5,
    rows: ['tbody tr'],
  },
  {
    name: 'Storage',
    slug: 'storage',
    open: async (page) => {
      await page.goto('/storage')
      await appReady(page)
      await expect(page.locator('[data-testid^="storage-row-"]').first()).toBeVisible()
      return page.locator('.table-pane thead')
    },
    height: 36,
    rows: ['tbody tr'],
  },
  {
    name: 'the wide Defects table',
    slug: 'defects',
    open: async (page) => {
      await page.goto('/projects/demo/defects?sort=title:asc')
      await appReady(page)
      await expect(page.locator('.reg-row').first()).toBeVisible()
      // the table is offered from 1024 up (D19): below, the list has no head
      if (page.viewportSize()!.width >= 1024) {
        await page.getByTestId('registry-menu').click()
        await page.getByTestId('view-table').click()
        const table = page.getByTestId('registry-table')
        await expect(table.locator('tbody tr').first()).toBeVisible()
        return table.locator('thead')
      }
      return page.locator('[data-testid="registry-table"] thead')
    },
    height: 35,
    rows: ['tbody tr'],
    cell: (thead) => readStatusCell(thead),
  },
  {
    name: 'a dashboard widget, the table form',
    slug: 'widget',
    open: async (page, request) => {
      const id = await ensureBoard(request)
      await page.goto(`/projects/demo/dashboards/${id}`)
      await appReady(page)
      const wrap = page.locator(`[data-testid="widget-table-w1"]`)
      // the table form at every width: below 640 three columns stay
      await expect(wrap.locator('tbody tr').first()).toBeVisible()
      return wrap.locator('thead')
    },
    height: 23.5,
    rows: ['tbody tr'],
  },
]

interface Form {
  size: string
  weight: string
  color: string
  transform: string
  tracking: string
}
const PROPS: Array<[keyof Form, string]> = [
  ['size', 'size'],
  ['weight', 'weight'],
  ['color', 'colour'],
  ['transform', 'case'],
  ['tracking', 'tracking'],
]

/** every head cell of a thead and every control inside it, with its words and
 *  its computed form; `word` is '' for a cell that shows none */
function readHeads(thead: Locator) {
  return thead.evaluate((el) => {
    // the ground the words stand on: the nearest painted ancestor
    const groundOf = (el: Element): string => {
      let ground: Element | null = el
      let bg = 'rgba(0, 0, 0, 0)'
      while (ground && /^rgba\(.*, 0\)$|^transparent$/.test(bg)) {
        bg = getComputedStyle(ground).backgroundColor
        ground = ground.parentElement
      }
      return bg
    }
    const out: Array<{ word: string; control: boolean; form: Record<string, string>; fg: string; bg: string }> = []
    for (const th of Array.from(el.querySelectorAll('th'))) {
      const parts: Element[] = [th, ...Array.from(th.querySelectorAll('button'))]
      for (const part of parts) {
        const s = getComputedStyle(part)
        const seen = Array.from(part.childNodes)
          .filter((n) => !(n instanceof Element && /(^|\s)(visually-hidden|tor-sr)(\s|$)/.test(n.getAttribute('class') ?? '')))
          .map((n) => n.textContent ?? '')
          .join('')
          .trim()
        out.push({
          word: seen,
          control: part !== th,
          form: {
            size: s.fontSize,
            weight: s.fontWeight,
            color: s.color,
            transform: s.textTransform,
            tracking: s.letterSpacing,
          },
          fg: s.color,
          bg: groundOf(part),
        })
      }
    }
    return out
  })
}

interface Side {
  /** the head's word, '' when it shows none */
  word: string
  /** the head's computed text alignment (start reads as left, end as right) */
  head: string
  /** the cell's, or null when the row's cells do not reach that column */
  cell: string | null
}

/** THE SIDES (fix-tables-rest, R2): every head of a thead against the side of
 *  the cell under it on one body row. The row's cells are read in order, row
 *  headers included; a cell that spans columns is its first column's alone,
 *  so a column it covers is passed over (null). `start` reads as `left` and
 *  `end` as `right`: the interface is ltr. null when the row is not there */
function readSides(thead: Locator, rowSelector: string) {
  return thead.evaluate(
    (el, sel) => {
      const side = (s: string) => (s === 'start' ? 'left' : s === 'end' ? 'right' : s)
      const table = el.closest('table')
      const row = table?.querySelector(sel)
      if (!row) return null
      const byCol = new Map<number, Element>()
      let col = 0
      for (const cell of Array.from(row.children)) {
        if (!/^(TD|TH)$/.test(cell.tagName)) continue
        const span = (cell as HTMLTableCellElement).colSpan
        if (span === 1) byCol.set(col, cell)
        col += span
      }
      const shown = (el: Element) =>
        Array.from(el.childNodes)
          .filter((n) => !(n instanceof Element && /(^|\s)(visually-hidden|tor-sr)(\s|$)/.test(n.getAttribute('class') ?? '')))
          .map((n) => n.textContent ?? '')
          .join('')
          .trim()
      return Array.from(el.querySelectorAll('th')).map((th, i) => {
        const cell = byCol.get(i)
        return { word: shown(th), head: side(getComputedStyle(th).textAlign), cell: cell ? side(getComputedStyle(cell).textAlign) : null }
      })
    },
    rowSelector,
  )
}

interface StatusCell {
  display: string
  /** the Status cell's bottom edge against its row's other cells': the
   *  greatest gap, px */
  bottomGap: number | null
  /** the glyph's centre against the row's line: the title's, and the verb's
   *  where the row carries one (null); px */
  glyphTitle: number | null
  glyphVerb: number | null
}

/** THE CELL (fix-tables-rest, R1; web-ui-defects "The registry's table row
 *  keeps every cell on its line"): on the registry's first body row, the
 *  Status cell's display, its bottom edge against every other cell's, and its
 *  glyph's centre against the title's line and the verb's. null when the
 *  table stands not (the narrow tiers) */
function readStatusCell(thead: Locator): Promise<StatusCell | null> {
  return thead.evaluate((el) => {
    const table = el.closest('table')
    const row = table?.querySelector('tbody tr')
    const cell = row?.querySelector(':scope > td.dstate') as HTMLElement | null
    if (!row || !cell) return null
    const others = Array.from(row.querySelectorAll(':scope > td')).filter((c) => c !== cell)
    const box = (e: Element) => e.getBoundingClientRect()
    const centre = (e: Element) => {
      const r = box(e)
      return r.top + r.height / 2
    }
    const glyph = cell.querySelector('.glyph')
    const title = row.querySelector('.dname')
    const verb = row.querySelector('.dact .verb')
    return {
      display: getComputedStyle(cell).display,
      bottomGap: others.length ? Math.max(...others.map((c) => Math.abs(box(c).bottom - box(cell).bottom))) : null,
      glyphTitle: glyph && title ? Math.abs(centre(glyph) - centre(title)) : null,
      glyphVerb: glyph && verb ? Math.abs(centre(glyph) - centre(verb)) : null,
    }
  })
}

/** the data-chosen inks of a table: every glyph and status label it shows,
 *  with their computed colour, their ground and the WCAG ratio between them
 *  (a tone or a verdict picks the colour; the ratio is the handoff's) */
async function readInks(thead: Locator) {
  const inks = await thead.evaluate((el) => {
    const table = el.closest('table')!
    const groundOf = (el: Element): string => {
      let ground: Element | null = el
      let bg = 'rgba(0, 0, 0, 0)'
      while (ground && /^rgba\(.*, 0\)$|^transparent$/.test(bg)) {
        bg = getComputedStyle(ground).backgroundColor
        ground = ground.parentElement
      }
      return bg
    }
    const out: Array<{ el: string; fg: string; bg: string }> = []
    for (const n of Array.from(table.querySelectorAll('.glyph, .statepill, .tor-status-label'))) {
      const r = n.getBoundingClientRect()
      if (r.width === 0 || r.height === 0) continue
      const s = getComputedStyle(n)
      out.push({ el: `${n.tagName.toLowerCase()}.${(n.getAttribute('class') ?? '').trim().split(/\s+/).join('.')}`, fg: s.color, bg: groundOf(n) })
    }
    return out
  })
  return inks.map((i) => ({ ...i, contrast: contrast(i.fg, i.bg) }))
}

async function milestonesHead(page: Page): Promise<Form> {
  await page.goto('/projects/demo/milestones')
  await appReady(page)
  const head = page.locator('[data-testid="milestones-table"] thead th', { hasText: 'Milestone' }).first()
  await expect(head).toBeVisible()
  return head.evaluate((el) => {
    const s = getComputedStyle(el)
    return { size: s.fontSize, weight: s.fontWeight, color: s.color, transform: s.textTransform, tracking: s.letterSpacing }
  })
}

test('J4: at 1440 the heads of the six tables read the Milestones head, keep their height and stand on their cells’ side; the registry’s Status cell sits on its row’s line', async ({ page, request, clean }) => {
  const reference = await milestonesHead(page)
  expect(reference, 'the reference head is the sentence case, unspaced one').toMatchObject({
    weight: '500',
    transform: 'none',
    tracking: 'normal',
  })
  try {
    for (const host of HOSTS) {
      const thead = await host.open(page, request)
      await expect(thead).toBeVisible()
      const heads = await readHeads(thead)
      expect(heads.filter((h) => h.word).length, `${host.name}: heads with words`).toBeGreaterThan(3)
      for (const head of heads) {
        const where = `${host.name}, ${head.control ? 'the control of ' : ''}"${head.word}"`
        for (const [key, label] of PROPS) {
          expect.soft(head.form[key], `${where}: ${label}`).toBe(reference[key])
        }
      }
      const box = await thead.boundingBox()
      expect.soft(box!.height, `${host.name}: the head's height`).toBeCloseTo(host.height, 1)
      for (const rowSelector of host.rows) {
        const sides = await readSides(thead, rowSelector)
        expect(sides, `${host.name}: the row "${rowSelector}" is read`).not.toBeNull()
        expect(sides!.some((s) => s.cell !== null), `${host.name}: the row "${rowSelector}" reaches a column`).toBeTruthy()
        for (const s of sides!) {
          if (!s.word || s.cell === null) continue
          expect.soft(s.head, `${host.name}, "${s.word}" over the row "${rowSelector}": the head stands on its cells' side`).toBe(s.cell)
        }
      }
      if (host.cell) {
        const cell = await host.cell(thead)
        expect(cell, `${host.name}: the Status cell is read`).not.toBeNull()
        expect.soft(cell!.display, `${host.name}: the Status cell is a table cell`).toBe('table-cell')
        expect.soft(cell!.bottomGap, `${host.name}: the Status cell's bottom edge stands on its row's line`).toBeLessThanOrEqual(0.5)
        expect
          .soft(Math.min(cell!.glyphTitle ?? Infinity, cell!.glyphVerb ?? Infinity), `${host.name}: the Status glyph's centre stands on the row's line (the title's or the verb's)`)
          .toBeLessThanOrEqual(0.5)
      }
    }
  } finally {
    await deleteBoardByName(request)
  }
  clean('one column head on six tables, their sides and the registry\'s Status cell')
})

// ── THE EVIDENCE PAIR (A18): the six hosts and the reference shot on the
// base's build and on the tip's, over one world. Run on request only:
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "heads pair"
// It asserts nothing: the base answers it too. Four widths (fix-tables-rest
// R6): 1024 is the narrowest tier where the registry's and the runs' heads
// stand; the manifest carries each head's form and ratio, the sides, the
// Status cell, the data-chosen inks and axe, per shot.

test('table heads pair (evidence): the six hosts and Milestones, at four widths in two themes', async ({ page, request }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(900_000)
  const side = process.env.TOR_SHOTS_SIDE ?? 'after'
  mkdirSync(join(dir!, side), { recursive: true })
  await page.clock.setFixedTime(Number(process.env.TOR_SHOTS_NOW ?? Date.now()))
  // no "new" badge on either side: the visit stamps stand far ahead
  await page.addInitScript(() => {
    localStorage.setItem('testorama.navbadges.visits.anon', JSON.stringify({ testruns: 4102444800000, cases: 4102444800000 }))
  })
  const shots: Array<Record<string, unknown>> = []
  const milestones: Host = {
    name: 'Milestones (the reference)',
    slug: 'milestones',
    open: async (p) => {
      await p.goto('/projects/demo/milestones')
      await appReady(p)
      await expect(p.locator('[data-testid^="milestone-row-"]').first()).toBeVisible()
      return p.locator('[data-testid="milestones-table"] thead')
    },
    height: 0,
    rows: ['tbody tr'],
  }
  for (const width of [1440, 1024, 820, 390]) {
    await page.setViewportSize({ width, height: width === 390 ? 844 : 900 })
    for (const theme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      for (const host of [...HOSTS, milestones]) {
        // each shot starts from the host's own default form: the two picks
        // (the projects table, the registry's table) are made again by hand
        await page.goto('/projects/demo/testruns')
        await page.evaluate(() => {
          for (const k of Object.keys(localStorage)) if (/projects_view|prefs/i.test(k)) localStorage.removeItem(k)
        })
        const thead = await host.open(page, request)
        await page.evaluate(() => document.fonts.ready)
        await page.mouse.move(0, 0)
        await page.waitForTimeout(1500)
        const file = `${host.slug}-${width}-${theme}.png`
        const png = await page.screenshot({
          path: join(dir!, side, file),
          animations: 'disabled',
          caret: 'hide',
          // the build stamps differ between any two builds, and Storage's
          // "as of" stamp between any two server starts
          mask: ['[data-testid="nav-info-text"]', '[data-testid="about-ui-build"]', '.tor-live-dot', 'header .stamp'].map((s) =>
            page.locator(s),
          ),
        })
        const axe = await new AxeBuilder({ page }).analyze()
        const shown = await thead.isVisible()
        const heads = shown ? await readHeads(thead) : []
        const sides: Array<{ row: string; sides: Side[] | null }> = []
        for (const rowSelector of host.rows) sides.push({ row: rowSelector, sides: shown ? await readSides(thead, rowSelector) : null })
        shots.push({
          file: `${side}/${file}`,
          sha256: createHash('sha256').update(png).digest('hex'),
          axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
          headHeight: shown ? (await thead.boundingBox())!.height : null,
          heads: heads
            .filter((h) => h.word)
            .map((h) => ({ word: h.word, control: h.control, ...h.form, bg: h.bg, contrast: contrast(h.fg, h.bg) })),
          sides,
          cell: shown && host.cell ? await host.cell(thead) : null,
          inks: shown ? await readInks(thead) : [],
        })
      }
    }
  }
  writeFileSync(
    join(dir!, `manifest.${side}.json`),
    `${JSON.stringify({ side, commit: process.env.TOR_SHOTS_COMMIT ?? '', now: process.env.TOR_SHOTS_NOW ?? '', shots }, null, 2)}\n`,
  )
})

/** the WCAG ratio of two computed colours (rgb or rgba as Chromium prints
 *  an sRGB value, or `color(srgb r g b)` for a mixed one) */
function contrast(fg: string, bg: string): number | null {
  const lum = (c: string) => {
    const nums = c.match(/-?[\d.]+(e-?\d+)?/g)
    if (!nums || !/^(rgb|color\(srgb)/.test(c)) return null
    const scale = c.startsWith('color(') ? 1 : 255
    const [r, g, b] = nums.slice(0, 3).map((v) => {
      const n = Number(v) / scale
      return n <= 0.03928 ? n / 12.92 : ((n + 0.055) / 1.055) ** 2.4
    })
    return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
  }
  const a = lum(fg)
  const b = lum(bg)
  if (a === null || b === null) return null
  return Math.round(((Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)) * 100) / 100
}
