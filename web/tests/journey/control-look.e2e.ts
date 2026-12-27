/**
 * Journey: a live control looks live, an off control looks off (openspec
 * refine-control-look; design "What each cell pins", J1 to J9).
 *
 * Every cell reads the painted page: computed styles, and an ink's ratio with
 * every translucent fill under it and every opacity above it. J2 to J8 run at
 * 1440 and 390 in both themes; J1 runs at 1440; J9 at 1440 (the Defects
 * overview is the wide tier's pane).
 *
 * THE WORLD is the journey seed, read only: the `demo` project (the compare of
 * ci-nightly#2 for the chips, the seeded defect for the tabs and the pattern
 * field) and `mobile`, which has no open defect. The reader without the right
 * to edit (J7) is `/api/v1/me` answered for this page alone.
 *
 * THE EVIDENCE PAIR (A18, the full form): the `@pair` cells shoot the seven
 * surfaces and read axe. They run under CL_SHOTS=<dir> alone and append to
 * <dir>/manifest.jsonl the side (CL_SIDE), the commit the server was built at
 * (CL_COMMIT), each shot's sha256 and what axe read. The same file runs twice,
 * on ONE database: against the server built at the change's base, then the tip.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.CL_SHOTS ?? ''
const SIDE = process.env.CL_SIDE ?? 'after'
const COMMIT = process.env.CL_COMMIT ?? ''
const P = '/spaces/general/projects/demo'
const SPACES = '/settings?scope=global&section=spaces'
const LABELS = '/settings?scope=project&project=demo&section=labels'
const GENERAL = '/settings?scope=project&project=demo&section=general'

const SIZES = [
  { width: 1440, height: 900 },
  { width: 390, height: 844 },
] as const
const THEMES = ['light', 'dark'] as const
type Theme = (typeof THEMES)[number]

// ── the world ───────────────────────────────────────────────────────────

async function data<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE}${path}`)
  expect(res.ok, `GET ${path}`).toBe(true)
  return ((await res.json()) as { data: T }).data
}

/** the compare with live "Fixed 2" and "Removed 2" chips and a disabled "Newly failing 0" */
async function comparePath(): Promise<string> {
  const runs = await data<{ id: string; externalRef?: string }[]>('/api/v1/projects/demo/testruns?limit=100&show=hidden')
  const run = runs.find((r) => r.externalRef === 'ci-nightly#2')
  expect(run, 'the seed has ci-nightly#2').toBeDefined()
  return `${P}/testruns/${run!.id}/compare`
}

/** the seeded defect with a signature and no retained occurrence in its tabs */
async function defectPath(tab = ''): Promise<string> {
  const defects = await data<{ id: string; title: string }[]>('/api/v1/projects/demo/defects?limit=50&state=all')
  const defect = defects.find((d) => d.title.startsWith('journey-new-defect'))
  expect(defect, "the seed has journey-new-defect's defect").toBeDefined()
  return `${P}/defects/${defect!.id}${tab ? `?tab=${tab}` : ''}`
}

// ── the reader ──────────────────────────────────────────────────────────

async function open(page: Page, theme: Theme, path: string): Promise<void> {
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.goto(path)
  // the routed view, not the shell's nav: below 1024 a detail covers the nav
  await expect(page.locator('main').first()).toBeVisible()
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
  await page.evaluate(() => document.fonts.ready)
}

async function shot(page: Page, name: string): Promise<void> {
  await page.screenshot({ path: test.info().outputPath(`${name}.png`), animations: 'disabled' })
}

interface Look {
  /** painted ink against painted ground, every opacity counted */
  ratio: number
  /** the element's own computed background colour */
  fill: string
  /** the alpha of that background */
  fillAlpha: number
  /** the painted ground under the element's ink, rgb */
  ground: string
  borderColor: string
  /** a border a reader can see: a style, a width and a colour */
  bordered: boolean
  borderStyle: string
  opacity: number
  color: string
}

/** read one element as the browser paints it */
async function look(el: Locator): Promise<Look> {
  return el.evaluate((node) => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const cx = canvas.getContext('2d', { willReadFrequently: true })!
    /** any computed colour as [r, g, b, a] */
    const parse = (c: string): number[] => {
      let alpha = 1
      let base = c
      const rgba = /^rgba\((.*)\)$/.exec(c)
      const slash = /^(\w+)\((.*?)\s*\/\s*([\d.e-]+)\)$/.exec(c)
      if (c === 'transparent') alpha = 0
      else if (rgba) {
        const p = rgba[1]!.split(',').map(Number)
        alpha = p[3]!
        base = `rgb(${p.slice(0, 3).join(',')})`
      } else if (slash) {
        alpha = Number(slash[3])
        base = `${slash[1]}(${slash[2]})`
      }
      cx.fillStyle = '#000'
      cx.fillStyle = base
      cx.fillRect(0, 0, 1, 1)
      const d = cx.getImageData(0, 0, 1, 1).data
      return [d[0]!, d[1]!, d[2]!, alpha]
    }
    const over = (top: number[], under: number[]): number[] => [0, 1, 2].map((i) => top[i]! * top[3]! + under[i]! * (1 - top[3]!))
    const luminance = (c: number[]): number => {
      const [r, g, b] = c.map((v) => {
        const s = v / 255
        return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    const chain: Element[] = []
    for (let e: Element | null = node; e; e = e.parentElement) chain.unshift(e)
    let ground = [255, 255, 255]
    const groups: [number, number[]][] = []
    for (const e of chain) {
      const s = getComputedStyle(e)
      if (Number(s.opacity) < 1) groups.push([Number(s.opacity), ground])
      ground = over(parse(s.backgroundColor), ground)
    }
    const s = getComputedStyle(node)
    let ink = over(parse(s.color), ground)
    for (let i = groups.length - 1; i >= 0; i--) {
      const [o, under] = groups[i]!
      const blend = (c: number[]) => c.map((v, k) => under[k]! + o * (v - under[k]!))
      ink = blend(ink)
      ground = blend(ground)
    }
    const [hi, lo] = [luminance(ink), luminance(ground)].sort((a, b) => b - a)
    return {
      ratio: (hi! + 0.05) / (lo! + 0.05),
      fill: s.backgroundColor,
      fillAlpha: parse(s.backgroundColor)[3]!,
      ground: ground.map(Math.round).join(','),
      borderColor: s.borderTopColor,
      bordered: s.borderTopStyle !== 'none' && s.borderTopWidth !== '0px' && parse(s.borderTopColor)[3]! > 0,
      borderStyle: s.borderTopStyle,
      opacity: Number(s.opacity),
      color: s.color,
    }
  })
}

/** what the browser computes for a token, read on the body */
async function token(page: Page, name: string): Promise<string> {
  return page.evaluate((n) => {
    const probe = document.createElement('div')
    probe.style.backgroundColor = `var(${n})`
    document.body.append(probe)
    const out = getComputedStyle(probe).backgroundColor
    probe.remove()
    return out
  }, name)
}

/** the lowest ratio over the element and every descendant that prints words */
async function lowestRatio(el: Locator): Promise<{ ratio: number; word: string }> {
  const parts = el.locator('xpath=descendant-or-self::*[text()[normalize-space()]]')
  let lowest = { ratio: Number.POSITIVE_INFINITY, word: '' }
  for (const part of await parts.all()) {
    if (!(await part.isVisible())) continue
    const box = await part.boundingBox()
    // a screen-reader-only word paints nothing
    if (!box || box.width < 3 || box.height < 3) continue
    const { ratio } = await look(part)
    if (ratio < lowest.ratio) lowest = { ratio, word: ((await part.textContent()) ?? '').trim() }
  }
  return lowest
}

/** J2's pair: the raised surface with the default border */
async function expectLive(page: Page, box: Locator, what: string, edge: Locator = box): Promise<void> {
  await expect(box, `${what} stands`).toBeVisible()
  const raised = await token(page, '--color-bg-raised')
  const border = await token(page, '--color-border-default')
  // polled: Naive's own colour transition runs .3s after a mount
  await expect.poll(async () => (await look(box)).fill, { message: `${what}: rests on --color-bg-raised` }).toBe(raised)
  await expect.poll(async () => (await look(edge)).borderColor, { message: `${what}: border in --color-border-default` }).toBe(border)
  expect((await look(edge)).bordered, `${what}: the border is drawn`).toBe(true)
}

/** J3's form: grey, no visible border, no opacity, ink at 4.5:1 or more */
async function expectSolidOff(page: Page, box: Locator, what: string, ink: Locator = box, edge: Locator = box): Promise<void> {
  const grey = await token(page, '--color-control-bg')
  await expect.poll(async () => (await look(box)).fill, { message: `${what}: rests on the grey control fill` }).toBe(grey)
  await expect.poll(async () => (await look(edge)).bordered, { message: `${what}: no visible border` }).toBe(false)
  expect((await look(box)).opacity, `${what}: no opacity`).toBe(1)
  await expect.poll(async () => (await look(ink)).ratio, { message: `${what}: its ink reads at least 4.5:1` }).toBeGreaterThanOrEqual(4.5)
}

// ── J1 ──────────────────────────────────────────────────────────────────

const SECTIONS_PREFS = ['appearance', 'defaults', 'notifications', 'connection']
const SECTIONS_PROJECT = ['general', 'defects', 'detectors', 'detection-policy', 'links', 'labels', 'filters', 'requirements', 'milestones', 'variables']
const SECTIONS_GLOBAL = ['spaces', 'virtual-projects']
const SECTIONS_STYLEGUIDE = readdirSync(join(import.meta.dirname, '../../src/views/styleguide/sections'))
  .filter((f) => f.endsWith('.vue'))
  .map((f) => f.slice(0, -4))

test.describe('control look J1: no visible native control keeps the browser\'s font or outset border', () => {
  for (const theme of THEMES) {
    test(`J1 ${theme}: every Settings, Preferences and styleguide section at 1440`, async ({ page }) => {
      test.setTimeout(240_000)
      const urls = [
        ...SECTIONS_PREFS.map((s) => `/preferences/${s}`),
        ...SECTIONS_PROJECT.map((s) => `/settings?scope=project&project=demo&section=${s}`),
        ...SECTIONS_GLOBAL.map((s) => `/settings?scope=global&section=${s}`),
        ...SECTIONS_STYLEGUIDE.map((s) => `/_styleguide?s=${s}`),
      ]
      const offenders: string[] = []
      let read = 0
      for (const url of urls) {
        await open(page, theme, url)
        await page.waitForLoadState('networkidle', { timeout: 1500 }).catch(() => {})
        await page.waitForTimeout(150)
        const found = await page.evaluate(() => {
          const root = getComputedStyle(document.documentElement)
          const bare = (stack: string) => stack.replace(/["']/g, '').replace(/\s*,\s*/g, ',').trim()
          const stacks = [bare(root.getPropertyValue('--tor-font-ui')), bare(root.getPropertyValue('--tor-font-mono'))]
          const out: string[] = []
          let count = 0
          for (const el of document.querySelectorAll('button,input,select,textarea')) {
            const box = el.getBoundingClientRect()
            const s = getComputedStyle(el)
            if (box.width < 2 || box.height < 2 || s.visibility === 'hidden') continue
            count++
            const name = `${el.tagName.toLowerCase()}.${[...el.classList].join('.')} "${(el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 30)}"`
            if (!stacks.includes(bare(s.fontFamily))) out.push(`${name}: font ${s.fontFamily}`)
            if (s.borderTopStyle === 'outset' && s.borderTopWidth !== '0px') out.push(`${name}: outset border`)
          }
          return { out, count }
        })
        read += found.count
        offenders.push(...found.out.map((o) => `${url} ${o}`))
      }
      await shot(page, `j1-${theme}`)
      expect(read, 'the sections were read').toBeGreaterThan(300)
      expect([...new Set(offenders)], `${offenders.length} reading(s) outside the two stacks or outset`).toEqual([])
    })

    test(`J1 ${theme}: the Labels buttons are the house button, the reload one named`, async ({ page, clean }) => {
      await open(page, theme, LABELS)
      const confirm = page.getByTestId('lk-confirm-platform')
      const reload = page.locator('.registry .card-head button')
      await expect(confirm, 'the seed leaves a draft label kind').toBeVisible()
      await shot(page, `j1-labels-${theme}`)
      for (const button of [confirm, reload]) {
        await expect(button).toHaveClass(/(^| )tor-btn( |$)/)
        await expect(button).toHaveClass(/(^| )ghost( |$)/)
        await expect(button).toHaveClass(/(^| )small( |$)/)
      }
      await expect(reload, "the reload button's accessible name").toHaveAccessibleName('Reload the registry')
      clean(`J1 labels ${theme}`)
    })
  }
})

// ── J2 to J9 ────────────────────────────────────────────────────────────

for (const size of SIZES) {
  for (const theme of THEMES) {
    const cell = `${theme} ${size.width}`
    const wide = size.width === 1440

    test.describe(`control look ${cell}`, () => {
      test.use({ viewport: size, hasTouch: !wide, isMobile: !wide })

      test(`J2 ${cell}: live buttons, the project select and the text fields are raised and bordered`, async ({ page, clean }) => {
        await open(page, theme, `${P}/testruns`)
        const select = page.locator('.n-base-selection').first()
        await expect(select).toBeVisible()
        await shot(page, `j2-testruns-${cell}`)
        // the head's live buttons: the wide toolbar's, or what stands below 1024
        const buttons = wide
          ? [page.getByTestId('show-hidden'), page.getByTestId('export-csv')]
          : [page.getByTestId('testrun-sort-trigger'), page.getByTestId('manual-refresh')]
        for (const [i, button] of buttons.entries()) await expectLive(page, button, `${cell}: the head's button ${i + 1}`)
        await expectLive(page, select.locator('.n-base-selection-label'), `${cell}: the project select`, select.locator('.n-base-selection__border'))
        const chevron = select.locator('.n-base-suffix__arrow')
        await expect.poll(async () => (await look(chevron)).ratio, { message: `${cell}: the chevron reads at least 3:1` }).toBeGreaterThanOrEqual(3)
        expect((await look(chevron)).ratio, `${cell}: the chevron reads the secondary ink on the raised surface`).toBeCloseTo(theme === 'dark' ? 8.7 : 8.08, 1)

        await open(page, theme, await comparePath())
        const field = page.locator('.torf-text').first()
        await expect(field).toBeVisible()
        await shot(page, `j2-compare-${cell}`)
        await expectLive(page, field, `${cell}: the compare's filter field`)

        // the one Naive text field (design Q2): an unnamed custom grouping is
        // never written, so the world stays as seeded
        await open(page, theme, GENERAL)
        await page.getByTestId('custom-grouping-add').click()
        const label = page.locator('.clevel-ac .n-input').first()
        await label.locator('input').fill('platform')
        await label.locator('input').blur()
        await shot(page, `j2-grouping-${cell}`)
        await expectLive(page, label, `${cell}: a grouping level's text field`, label.locator('.n-input__border'))
        clean(`J2 ${cell}`)
      })

      test(`J3 ${cell}: a button that waits, Reset at its default and a disabled select are grey, borderless and readable`, async ({ page, clean }) => {
        await open(page, theme, SPACES)
        const create = page.getByTestId('space-create')
        const select = page.locator('.n-base-selection--disabled').first()
        await expect(create).toBeDisabled()
        await expect(select).toBeVisible()
        await shot(page, `j3-spaces-${cell}`)
        await expectSolidOff(page, create, `${cell}: "Create space"`)
        await expectSolidOff(
          page,
          select.locator('.n-base-selection-label'),
          `${cell}: the disabled select`,
          select.locator('.n-base-selection-overlay__wrapper, .n-base-selection-placeholder__inner').first(),
          select.locator('.n-base-selection__border'),
        )
        // once a name is typed the button takes its live look
        await page.getByTestId('space-new-name').fill('a name')
        await expect(create).toBeEnabled()
        await expect.poll(async () => (await look(create)).opacity).toBe(1)
        expect((await look(create)).fill, `${cell}: "Create space" with a name leaves the grey fill`).not.toBe(await token(page, '--color-control-bg'))

        await open(page, theme, '/preferences/defaults')
        const reset = page.getByTestId('pref-history-reset')
        await expect(reset).toBeDisabled()
        await shot(page, `j3-defaults-${cell}`)
        await expectSolidOff(page, reset, `${cell}: "Reset" in Defaults`)
        clean(`J3 ${cell}`)
      })

      test(`J4 ${cell}: an off icon button, a tab without content and a zero chip dim whole and gain no box`, async ({ page, clean }) => {
        await open(page, theme, LABELS)
        const up = page.getByRole('button', { name: 'Move up' }).first()
        const down = page.getByRole('button', { name: 'Move down' }).first()
        await expect(up).toBeDisabled()
        await shot(page, `j4-labels-${cell}`)
        const off = await look(up)
        expect(off.ratio, `${cell}: "Move up" reads at least 3:1`).toBeGreaterThanOrEqual(3)
        expect(off.opacity, `${cell}: "Move up" is dimmed whole`).toBeCloseTo(0.7, 2)
        expect(off.fillAlpha, `${cell}: "Move up" gains no box`).toBe(0)
        expect(off.bordered, `${cell}: "Move up" gains no border`).toBe(false)
        expect((await look(down)).ratio, `${cell}: "Move up" is dimmer than "Move down"`).toBeGreaterThan(off.ratio)

        await open(page, theme, await defectPath())
        const empty = page.getByTestId('detail-tab-testruns')
        await expect(empty).toBeDisabled()
        await shot(page, `j4-tab-${cell}`)
        const tabLowest = await lowestRatio(empty)
        expect(tabLowest.ratio, `${cell}: the empty tab's "${tabLowest.word}" reads at least 3:1`).toBeGreaterThanOrEqual(3)
        const tab = await look(empty)
        expect(tab.opacity, `${cell}: the empty tab is dimmed whole`).toBeCloseTo(0.7, 2)
        expect(tab.fillAlpha, `${cell}: the empty tab gains no box`).toBe(0)
        expect((await lowestRatio(page.getByTestId('detail-tab-overview'))).ratio, `${cell}: the empty tab is dimmer than a live one`).toBeGreaterThan(tabLowest.ratio)

        // below 1024 the zero chips drop out of the compare's strip
        if (wide) {
          await open(page, theme, await comparePath())
          const zero = page.getByTestId('cmp-delta-newly-failing')
          const live = page.getByTestId('cmp-delta-fixed')
          await expect(zero).toBeDisabled()
          await shot(page, `j4-compare-${cell}`)
          const label = await look(zero.locator('.cfb-chip-label'))
          expect(label.ratio, `${cell}: "Newly failing" reads at least 3:1`).toBeGreaterThanOrEqual(3)
          expect((await look(zero)).opacity, `${cell}: the zero chip is dimmed whole, its badge with it`).toBeCloseTo(0.7, 2)
          expect((await look(live.locator('.cfb-chip-label'))).ratio, `${cell}: the zero chip is dimmer than a live one`).toBeGreaterThan(label.ratio)
        }
        clean(`J4 ${cell}`)
      })

      test(`J5 ${cell}: a count inside a live chip keeps a capsule of its own`, async ({ page, clean }) => {
        await open(page, theme, await comparePath())
        const chip = page.getByTestId('cmp-delta-unchanged')
        const count = chip.locator('.cfb-count').getByText(/^\d+$/).last()
        await expect(count).toBeVisible()
        await shot(page, `j5-${cell}`)
        await expect
          .poll(async () => (await look(count)).ground, { message: `${cell}: the count's ground differs from its chip's` })
          .not.toBe((await look(chip.locator('.cfb-chip-label'))).ground)
        expect((await look(count)).ratio, `${cell}: the number reads at least 4.5:1 on its capsule`).toBeGreaterThanOrEqual(4.5)
        clean(`J5 ${cell}`)
      })

      test(`J6 ${cell}: a bare button keeps its hover wash`, async ({ page, clean }) => {
        await open(page, theme, await defectPath('signature'))
        const toggle = page.getByTestId('pattern-disclosure-toggle')
        await expect(toggle).toBeVisible()
        await toggle.scrollIntoViewIfNeeded()
        await page.mouse.move(0, 0)
        expect((await look(toggle)).fillAlpha, `${cell}: at rest the toggle paints nothing`).toBe(0)
        const grey = await token(page, '--color-control-bg')
        // hovered again on each try: the tab's sections load and move the row
        await expect(async () => {
          await toggle.hover()
          expect((await look(toggle)).fill, `${cell}: under the pointer the toggle shows the grey control fill`).toBe(grey)
        }).toPass({ timeout: 8_000 })
        await shot(page, `j6-${cell}`)
        clean(`J6 ${cell}`)
      })

      test(`J7 ${cell}: a reader without the right to edit sees the chosen segment`, async ({ page, clean }) => {
        await page.route('**/api/v1/me', (route) =>
          route.fulfill({
            json: { data: { id: 'usr_reader', kind: 'user', name: 'reader', scopes: [], projects: [{ project: 'demo', role: 'viewer', scopes: ['project:read'] }] } },
          }),
        )
        await open(page, theme, '/settings?scope=project&project=demo&section=detection-policy')
        const segments = page.locator('.seg')
        const chosen = page.locator('.seg.on').first()
        const other = page.locator('.seg:not(.on)').first()
        await expect(chosen).toBeVisible()
        await chosen.scrollIntoViewIfNeeded()
        await shot(page, `j7-${cell}`)
        for (const segment of await segments.all()) await expect(segment).toBeDisabled()
        const accent = await token(page, '--color-nav-item-bg-active')
        await expect.poll(async () => (await look(chosen)).fill, { message: `${cell}: the chosen segment keeps its accent fill` }).toBe(accent)
        expect((await look(other)).fillAlpha, `${cell}: the others have no fill`).toBe(0)
        expect((await look(chosen)).opacity, `${cell}: the chosen segment is not dimmed`).toBe(1)
        expect((await lowestRatio(chosen)).ratio, `${cell}: its label reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        clean(`J7 ${cell}`)
      })

      test(`J8 ${cell}: the pattern field and "Continue as anonymous" are raised and bordered`, async ({ page, clean }) => {
        await open(page, theme, await defectPath('signature'))
        const toggle = page.getByTestId('pattern-disclosure-toggle')
        await expect(toggle).toBeVisible()
        if ((await toggle.getAttribute('aria-expanded')) !== 'true') await toggle.click()
        const backdrop = page.locator('.rxf-hl').first()
        await backdrop.scrollIntoViewIfNeeded()
        await shot(page, `j8-pattern-${cell}`)
        await expectLive(page, backdrop, `${cell}: the pattern field's ground`)

        await open(page, theme, '/login')
        const anonymous = page.getByRole('link', { name: 'Continue as anonymous' })
        await expect(anonymous).toBeVisible()
        await shot(page, `j8-login-${cell}`)
        await expectLive(page, anonymous, `${cell}: "Continue as anonymous"`)
        clean(`J8 ${cell}`)
      })

      if (wide) {
        test(`J9 ${cell}: a disabled fact on the Defects overview is read, its word and its number`, async ({ page, clean }) => {
          await open(page, theme, '/spaces/general/projects/mobile/defects')
          const fact = page.getByTestId('ov-oldest')
          await expect(fact).toBeDisabled()
          await shot(page, `j9-${cell}`)
          for (const part of ['.fk', '.fv']) {
            expect((await look(fact.locator(part))).ratio, `${cell}: ${part} reads at least 3:1`).toBeGreaterThanOrEqual(3)
          }
          clean(`J9 ${cell}`)
        })
      }
    })
  }
}

// ── the evidence pair ───────────────────────────────────────────────────

/** the clock both sides read: 2 minutes after the newest seeded run */
async function frozenNow(): Promise<Date> {
  const [newest] = await data<{ createdAt: number }[]>('/api/v1/projects/demo/testruns?limit=1')
  return new Date(newest!.createdAt + 2 * 60_000)
}

const SURFACES: readonly (readonly [string, () => string | Promise<string>])[] = [
  ['testruns', () => `${P}/testruns`],
  ['settings-general', () => '/settings?scope=project&project=demo&section=general'],
  ['settings-labels', () => LABELS],
  ['settings-spaces', () => SPACES],
  ['run-compare', comparePath],
  ['defect', () => defectPath()],
  ['prefs-appearance', () => '/preferences/appearance'],
]

for (const size of SIZES) {
  for (const theme of THEMES) {
    test.describe(`control look @pair ${theme} ${size.width}`, () => {
      test.use({ viewport: size, hasTouch: size.width < 500, isMobile: size.width < 500, timezoneId: 'UTC', locale: 'en-US' })

      for (const [name, path] of SURFACES) {
        test(`@pair ${name} ${theme} ${size.width}`, async ({ page }) => {
          test.skip(!SHOTS, 'shoots only for the evidence pair')
          await page.clock.setFixedTime(await frozenNow())
          await open(page, theme, await path())
          await page.waitForLoadState('networkidle', { timeout: 1500 }).catch(() => {})
          await page.waitForTimeout(800)
          mkdirSync(SHOTS, { recursive: true })
          const file = `${name}-${size.width}-${theme}.png`
          const bytes = await page.screenshot({
            path: join(SHOTS, file),
            animations: 'disabled',
            caret: 'hide',
            // the build stamp differs on every build; the live dot follows the stream
            style: '[data-testid="nav-info-text"], [data-testid="about-ui-build"], .tor-live-dot { visibility: hidden }',
          })
          const sha256 = createHash('sha256').update(bytes).digest('hex')
          const axe = await new AxeBuilder({ page }).withRules(['color-contrast', 'button-name']).analyze()
          const violations = axe.violations.flatMap((v) => v.nodes.map((n) => `${v.id} ${n.target.join(' ')}`))
          appendFileSync(join(SHOTS, 'manifest.jsonl'), `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: file, sha256, axe: violations })}\n`)
        })
      }
    })
  }
}
