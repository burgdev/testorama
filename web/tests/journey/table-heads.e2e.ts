/**
 * One column head (openspec refine-shell-and-tables, UX24, R6; the delta
 * "A column head has one form").
 *
 *   J4    at 1440 each head of Test runs, Test runs grouped, the projects
 *         table, Storage and the wide Defects table computes the size, weight,
 *         colour, case and tracking of the Milestones table's heads, its sort
 *         control included, and the head keeps the height it had before the
 *         form (the base's, pinned below)
 *
 * Reads only: no API write. The projects table's list form and the registry's
 * table view are picked by their own controls, in the context's own browser.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, appReady } from './helpers'
import type { Locator, Page } from '@playwright/test'

interface Host {
  name: string
  slug: string
  /** opens the host's table form; returns its thead */
  open: (page: Page) => Promise<Locator>
  /** the head's height at 1440, as it stood before the form */
  height: number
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
    const out: Array<{ word: string; control: boolean; form: Record<string, string>; fg: string; bg: string }> = []
    for (const th of Array.from(el.querySelectorAll('th'))) {
      const parts: Element[] = [th, ...Array.from(th.querySelectorAll('button'))]
      for (const part of parts) {
        const s = getComputedStyle(part)
        // the ground the words stand on: the nearest painted ancestor
        let ground: Element | null = part
        let bg = 'rgba(0, 0, 0, 0)'
        while (ground && /^rgba\(.*, 0\)$|^transparent$/.test(bg)) {
          bg = getComputedStyle(ground).backgroundColor
          ground = ground.parentElement
        }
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
          bg,
        })
      }
    }
    return out
  })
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

test('J4: at 1440 the heads of the five tables read the Milestones head, and keep their height', async ({ page, clean }) => {
  const reference = await milestonesHead(page)
  expect(reference, 'the reference head is the sentence case, unspaced one').toMatchObject({
    weight: '500',
    transform: 'none',
    tracking: 'normal',
  })
  for (const host of HOSTS) {
    const thead = await host.open(page)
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
  }
  clean('one column head on five tables')
})

// ── THE EVIDENCE PAIR (A18): the five hosts and the reference shot on the
// base's build and on the tip's, over one world. Run on request only:
//   TOR_SHOTS_DIR=<dir> TOR_SHOTS_SIDE=before|after TOR_SHOTS_COMMIT=<sha>
//   TOR_SHOTS_NOW=<epoch ms> ... --grep "heads pair"
// It asserts nothing: the base answers it too.

test('table heads pair (evidence): the five hosts and Milestones, at three widths in two themes', async ({ page }) => {
  const dir = process.env.TOR_SHOTS_DIR
  test.skip(!dir, 'the evidence pair is shot on request (TOR_SHOTS_DIR)')
  test.setTimeout(600_000)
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
  }
  for (const width of [1440, 820, 390]) {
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
        const thead = await host.open(page)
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
        shots.push({
          file: `${side}/${file}`,
          sha256: createHash('sha256').update(png).digest('hex'),
          axe: axe.violations.map((v) => ({ id: v.id, impact: v.impact, targets: v.nodes.map((n) => n.target.join(' ')) })),
          headHeight: shown ? (await thead.boundingBox())!.height : null,
          heads: heads
            .filter((h) => h.word)
            .map((h) => ({ word: h.word, control: h.control, ...h.form, bg: h.bg, contrast: contrast(h.fg, h.bg) })),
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
