/**
 * Journey: a live control looks live, an off control looks off (openspec
 * refine-control-look; design "What each cell pins", J1 to J13).
 *
 * Every cell reads the painted page: computed styles, and an ink's ratio with
 * every translucent fill under it and every opacity above it. J2 to J8 run at
 * 1440 and 390 in both themes; J1 runs at 1440; J9 at 1440 (the Defects
 * overview is the wide tier's pane); J10 at 1200 (the compare's Base/Current
 * tabs stand from 1024 to 1279 alone).
 *
 * THE WORLD is the journey seed, read only: the `demo` project (the compare of
 * ci-nightly#2 for the chips, the seeded defect for the tabs and the pattern
 * field) and `mobile`, which has no open defect. The reader without the right
 * to edit (J7) is `/api/v1/me` answered for this page alone. The seed has no
 * space record and no virtual project: J1's "Save icon" answers a space for its
 * page, J12 answers two virtual projects and puts `demo` in their space, and
 * J12 and J13 hold the save's request open. Nothing is written.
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
const REPORTS = '/settings?scope=project&project=demo&section=reports'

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

/** a zero chip's digit, every painted copy of it, at 3:1 or more */
async function expectZeroRead(chip: Locator, what: string): Promise<void> {
  await expect(chip, `${what} stands, off`).toBeDisabled()
  let read = 0
  for (const digit of await chip.locator('xpath=descendant-or-self::*[text()[normalize-space()="0"]]').all()) {
    const box = await digit.boundingBox()
    // a screen-reader-only word paints nothing
    if (!(await digit.isVisible()) || !box || box.width < 3 || box.height < 3) continue
    read++
    expect((await look(digit)).ratio, `${what}: its zero reads at least 3:1`).toBeGreaterThanOrEqual(3)
  }
  expect(read, `${what}: a painted zero was read`).toBeGreaterThan(0)
}

/** a bare verb that is off dims whole and gains no box: the fill and the
 *  border it rested with, at the dimmed opacity */
async function expectDimmedVerb(verb: Locator, live: Look, what: string): Promise<void> {
  await expect(verb, `${what} is off`).toBeDisabled()
  await expect.poll(async () => (await look(verb)).opacity, { message: `${what}: dimmed whole` }).toBeCloseTo(0.75, 2)
  const off = await look(verb)
  expect(off.fill, `${what}: gains no fill`).toBe(live.fill)
  expect(off.bordered, `${what}: gains no border`).toBe(live.bordered)
  expect(off.ratio, `${what}: reads at least 3:1`).toBeGreaterThanOrEqual(3)
}

/** whether the reader sees the element: its box shot with it, without it and
 *  with it again (the outer two equal, so nothing else moved). The DOM calls
 *  an element under an opaque ground "visible" */
async function painted(page: Page, el: Locator): Promise<'painted' | 'covered' | 'unsettled'> {
  const clip = (await el.boundingBox())!
  const shoot = () => page.screenshot({ clip, animations: 'disabled', caret: 'hide' })
  const show = (visibility: '' | 'hidden') => el.evaluate((n: HTMLElement, v) => (n.style.visibility = v), visibility)
  // the first hide and restore rasterises the area anew, a shade off its
  // first paint: one round is thrown away before anything is compared
  await show('hidden')
  await shoot()
  await show('')
  const shown = await shoot()
  await show('hidden')
  const gone = await shoot()
  await show('')
  if (!shown.equals(await shoot())) return 'unsettled'
  return shown.equals(gone) ? 'covered' : 'painted'
}

/** a case whose name is plain words (the seed also has markup-named ones) */
async function casePath(): Promise<string> {
  const cases = await data<{ id: string; name: string }[]>('/api/v1/projects/demo/testcases?limit=50')
  const plain = cases.find((c) => !c.name.includes('<'))
  expect(plain, 'the seed has a plainly named case').toBeDefined()
  return `${P}/testcases/${plain!.id}?tab=metadata`
}

/** one space for this page alone, without members or an icon */
async function oneSpace(page: Page): Promise<void> {
  const space = { id: 'general', name: 'General', description: '', position: 0, createdAt: 0, project_count: 0, members: [] }
  await page.route('**/api/v1/admin/spaces', (route) => route.fulfill({ json: { data: [space] } }))
}

/** choose a mark in the first space's icon editor: the button turns live,
 *  nothing is sent */
async function pickIcon(page: Page): Promise<Locator> {
  await page.locator('[data-testid^="space-icon-toggle-"]').first().click()
  await page.locator('[data-testid^="space-icon-file-"]').first().setInputFiles({
    name: 'mark.svg',
    mimeType: 'image/svg+xml',
    buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8" fill="teal"/></svg>'),
  })
  const save = page.getByTestId('space-icon-apply')
  await expect(save).toBeEnabled()
  await save.scrollIntoViewIfNeeded()
  await page.mouse.move(0, 0)
  return save
}

/** two virtual projects for this page alone; `demo` sits in `general` */
async function twoVirtualProjects(page: Page): Promise<void> {
  const vp = (id: string, name: string) => ({ id, name, members: ['demo'], predicate: '', position: 0, spaceId: 'general', spaceName: 'General' })
  await page.route('**/api/v1/admin/virtual-projects', (route) => route.fulfill({ json: { data: [vp('vp_one', 'First view'), vp('vp_two', 'Second view')] } }))
  await page.route(/\/api\/v1\/projects(\?.*)?$/, async (route) => {
    const response = await route.fetch()
    const body = (await response.json()) as { data: { id: string }[] }
    const data = body.data.map((p) => (p.id === 'demo' ? { ...p, spaceId: 'general', spaceName: 'General' } : p))
    await route.fulfill({ response, json: { ...body, data } })
  })
}

/** the request never answers: the page stays saving */
async function holdWrites(page: Page, url: string): Promise<void> {
  await page.route(url, (route) => (route.request().method() === 'GET' ? route.fallback() : undefined))
}

/** the four addresses that draw the compare's filter bar */
const FILTER_HOSTS: readonly (readonly [string, () => string | Promise<string>])[] = [
  ['run-compare', comparePath],
  ['defect-compare', async () => `${await defectPath()}/compare`],
  ['compare-cases', () => `${P}/compare/cases`],
  ['compare-runs', () => `${P}/compare/runs`],
]

// ── J1 ──────────────────────────────────────────────────────────────────

const SECTIONS_PREFS = ['appearance', 'defaults', 'notifications', 'connection']
const SECTIONS_PROJECT = ['general', 'reports', 'filters', 'labels', 'defects', 'detection-policy', 'detectors', 'requirements', 'milestones']
const SECTIONS_GLOBAL = ['spaces', 'virtual-projects', 'labels', 'defects', 'requirements', 'milestones', 'links', 'variables', 'server']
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

    test(`J1 ${theme}: "Save icon" is the house primary button`, async ({ page, clean }) => {
      await oneSpace(page)
      await open(page, theme, SPACES)
      const save = await pickIcon(page)
      await shot(page, `j1-save-icon-${theme}`)
      expect((await look(save)).borderStyle, `${theme}: "Save icon" has no outset border`).not.toBe('outset')
      await expect(save).toHaveClass(/(^| )primary( |$)/)
      const picker = await page.locator('[data-testid^="space-icon-file-"]').first().evaluate((el) => {
        const s = getComputedStyle(el, '::file-selector-button')
        return { border: s.borderTopStyle, own: s.fontFamily, around: getComputedStyle(el).fontFamily }
      })
      expect(picker.border, `${theme}: the file picker's button has no outset border`).toBe('solid')
      expect(picker.own, `${theme}: the file picker's button takes the app's font`).toBe(picker.around)
      clean(`J1 save icon ${theme}`)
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
        await open(page, theme, REPORTS)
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
        await expectLive(page, create, `${cell}: "Create space" with a name`)

        await open(page, theme, '/preferences/defaults')
        const reset = page.getByTestId('pref-history-reset')
        await expect(reset).toBeDisabled()
        await shot(page, `j3-defaults-${cell}`)
        await expectSolidOff(page, reset, `${cell}: "Reset" in Defaults`)
        clean(`J3 ${cell}`)
      })

      test(`J4 ${cell}: an off icon button, a tab without content and a zero chip dim whole and gain no box`, async ({ page, clean }) => {
        // the three zeros nearest the floor: the digit, not the label alone
        for (const [path, testid, name] of [
          [`${P}/defects`, 'status-closed', 'Closed 0'],
          [`${P}/testcases`, 'case-status-skipped', 'Skipped 0'],
          [`${P}/compare/cases`, 'cmp-hchip-skipped', "the case compare's Skipped 0"],
        ] as const) {
          await open(page, theme, path)
          const chip = page.getByTestId(testid)
          await expect(chip).toBeVisible()
          await shot(page, `j4-${testid}-${cell}`)
          await expectZeroRead(chip, `${cell}: "${name}"`)
        }

        await open(page, theme, LABELS)
        const up = page.getByRole('button', { name: 'Move up' }).first()
        const down = page.getByRole('button', { name: 'Move down' }).first()
        await expect(up).toBeDisabled()
        await shot(page, `j4-labels-${cell}`)
        const off = await look(up)
        expect(off.ratio, `${cell}: "Move up" reads at least 3:1`).toBeGreaterThanOrEqual(3)
        expect(off.opacity, `${cell}: "Move up" is dimmed whole`).toBeCloseTo(0.75, 2)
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
        expect(tab.opacity, `${cell}: the empty tab is dimmed whole`).toBeCloseTo(0.75, 2)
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
          expect((await look(zero)).opacity, `${cell}: the zero chip is dimmed whole, its badge with it`).toBeCloseTo(0.75, 2)
          expect((await look(live.locator('.cfb-chip-label'))).ratio, `${cell}: the zero chip is dimmer than a live one`).toBeGreaterThan(label.ratio)
          await expectZeroRead(zero, `${cell}: "Newly failing 0"`)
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

      test(`J11 ${cell}: the "/" hint of the compare's filter is painted, at its four addresses`, async ({ page, clean }) => {
        // soft: a red names every address that lost its hint
        const each = expect.configure({ soft: true })
        for (const [host, path] of FILTER_HOSTS) {
          await open(page, theme, await path())
          const key = page.getByTestId('compare-filter-bar').locator('.cfb-slash')
          await expect(key, `${cell}: ${host} has the hint`).toBeVisible()
          await page.mouse.move(0, 0)
          await shot(page, `j11-${host}-${cell}`)
          await each.poll(() => painted(page, key), { message: `${cell}: ${host}: the "/" hint is painted` }).toBe('painted')
        }
        clean(`J11 ${cell}`)
      })

      test(`J12 ${cell}: a virtual project's Edit and Cancel dim when off and gain no box`, async ({ page, clean }) => {
        await twoVirtualProjects(page)
        await holdWrites(page, '**/api/v1/admin/virtual-projects/*')
        await open(page, theme, '/settings?scope=global&section=virtual-projects')
        const other = page.getByTestId('vp-edit-vp_two')
        await expect(other).toBeEnabled()
        await page.mouse.move(0, 0)
        const live = await look(other)
        await page.getByTestId('vp-edit-vp_one').click()
        await page.mouse.move(0, 0)
        await shot(page, `j12-editing-${cell}`)
        await expectDimmedVerb(other, live, `${cell}: the other row's "Edit"`)

        const cancel = page.getByTestId('vp-form-cancel')
        await expect(cancel).toBeEnabled()
        const liveCancel = await look(cancel)
        await page.getByTestId('vp-form-save').click()
        await page.mouse.move(0, 0)
        await shot(page, `j12-saving-${cell}`)
        await expectDimmedVerb(cancel, liveCancel, `${cell}: "Cancel" while saving`)
        clean(`J12 ${cell}`)
      })

      test(`J13 ${cell}: the description editor's Cancel dims while it saves and gains no box`, async ({ page, clean }) => {
        await holdWrites(page, '**/api/v1/projects/demo/testcases/*/description')
        await open(page, theme, await casePath())
        await page.getByTestId('case-description-edit').click()
        const cancel = page.getByTestId('case-description-cancel')
        await page.getByTestId('case-description-editor').locator('textarea').fill('a description that is never written')
        await page.mouse.move(0, 0)
        const live = await look(cancel)
        await page.getByTestId('case-description-save').click()
        await page.mouse.move(0, 0)
        await cancel.scrollIntoViewIfNeeded()
        await shot(page, `j13-${cell}`)
        await expectDimmedVerb(cancel, live, `${cell}: "Cancel" while saving`)
        clean(`J13 ${cell}`)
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

// ── J10 ─────────────────────────────────────────────────────────────────

for (const theme of THEMES) {
  test.describe(`control look ${theme} 1200`, () => {
    test.use({ viewport: { width: 1200, height: 800 } })

    test(`J10 ${theme} 1200: the chosen side of the compare keeps a fill of its own`, async ({ page, clean }) => {
      await open(page, theme, await comparePath())
      await page.getByTestId('compare-mode-dual').click()
      const chosen = page.getByTestId('dual-tab-base')
      await expect(chosen).toHaveAttribute('aria-pressed', 'true')
      await page.mouse.move(0, 0)
      await shot(page, `j10-${theme}`)
      const accent = await token(page, '--color-nav-item-bg-active')
      await expect.poll(async () => (await look(chosen)).fill, { message: `${theme}: the chosen side has the accent fill` }).toBe(accent)
      expect((await look(page.getByTestId('dual-tab-current'))).fill, `${theme}: the other side is raised`).toBe(await token(page, '--color-bg-raised'))
      expect((await look(chosen)).ratio, `${theme}: its word reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
      clean(`J10 ${theme}`)
    })
  })
}

// ── the evidence pair ───────────────────────────────────────────────────

/** the clock both sides read: 2 minutes after the newest seeded run */
async function frozenNow(): Promise<Date> {
  const [newest] = await data<{ createdAt: number }[]>('/api/v1/projects/demo/testruns?limit=1')
  return new Date(newest!.createdAt + 2 * 60_000)
}

/** one shot of the evidence pair: the file, its sum, axe and what was read */
async function record(page: Page, file: string, reads?: Record<string, unknown>): Promise<void> {
  mkdirSync(SHOTS, { recursive: true })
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
  appendFileSync(join(SHOTS, 'manifest.jsonl'), `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: file, sha256, axe: violations, ...(reads ? { reads } : {}) })}\n`)
}

/** what a pair's manifest says of one element: read, never asserted (the
 *  before side holds the old look) */
async function reading(el: Locator): Promise<Record<string, unknown>> {
  const { ratio, fill, opacity, bordered, borderStyle } = await look(el)
  return { ratio: Math.round(ratio * 100) / 100, fill, opacity, bordered, borderStyle }
}

/** the states the fix round's cures change, each staged and read */
const FIXES: readonly (readonly [string, (page: Page) => Promise<Record<string, unknown>>])[] = [
  ['create-off', async (page) => {
    await page.goto(SPACES)
    return { create: await reading(page.getByTestId('space-create')) }
  }],
  ['create-live', async (page) => {
    await page.goto(SPACES)
    await page.getByTestId('space-new-name').fill('a name')
    await page.mouse.move(0, 0)
    await page.waitForTimeout(400)
    return { create: await reading(page.getByTestId('space-create')) }
  }],
  ['save-icon', async (page) => {
    await oneSpace(page)
    await page.goto(SPACES)
    return { save: await reading(await pickIcon(page)) }
  }],
  ...FILTER_HOSTS.map(([host, path]): readonly [string, (page: Page) => Promise<Record<string, unknown>>] => [
    `keycap-${host}`,
    async (page) => {
      await page.goto(await path())
      const key = page.getByTestId('compare-filter-bar').locator('.cfb-slash')
      await expect(key).toBeVisible()
      await page.waitForTimeout(800)
      return { keycap: await painted(page, key) }
    },
  ]),
  ...([
    ['zero-defects', `${P}/defects`, 'status-closed'],
    ['zero-cases', `${P}/testcases`, 'case-status-skipped'],
    ['zero-compare-cases', `${P}/compare/cases`, 'cmp-hchip-skipped'],
  ] as const).map(([name, path, testid]): readonly [string, (page: Page) => Promise<Record<string, unknown>>] => [
    name,
    async (page) => {
      await page.goto(path)
      const chip = page.getByTestId(testid)
      await expect(chip).toBeVisible()
      await page.waitForTimeout(800)
      const digit = chip.locator('xpath=descendant-or-self::*[text()[normalize-space()="0"]]').filter({ visible: true }).last()
      return { chip: await reading(chip), zero: await reading(digit) }
    },
  ]),
  ['cancel-saving', async (page) => {
    await holdWrites(page, '**/api/v1/projects/demo/testcases/*/description')
    await page.goto(await casePath())
    await page.getByTestId('case-description-edit').click()
    await page.getByTestId('case-description-editor').locator('textarea').fill('a description that is never written')
    await page.getByTestId('case-description-save').click()
    const cancel = page.getByTestId('case-description-cancel')
    await cancel.scrollIntoViewIfNeeded()
    await page.mouse.move(0, 0)
    await page.waitForTimeout(400)
    return { cancel: await reading(cancel), save: await reading(page.getByTestId('case-description-save')) }
  }],
  ['vp-editing', async (page) => {
    await twoVirtualProjects(page)
    await page.goto('/settings?scope=global&section=virtual-projects')
    await page.getByTestId('vp-edit-vp_one').click()
    await page.mouse.move(0, 0)
    await page.waitForTimeout(400)
    return { edit: await reading(page.getByTestId('vp-edit-vp_two')), cancel: await reading(page.getByTestId('vp-form-cancel')) }
  }],
  ['vp-saving', async (page) => {
    await twoVirtualProjects(page)
    await holdWrites(page, '**/api/v1/admin/virtual-projects/*')
    await page.goto('/settings?scope=global&section=virtual-projects')
    await page.getByTestId('vp-edit-vp_one').click()
    await page.getByTestId('vp-form-save').click()
    const cancel = page.getByTestId('vp-form-cancel')
    await cancel.scrollIntoViewIfNeeded()
    await page.mouse.move(0, 0)
    await page.waitForTimeout(400)
    return { cancel: await reading(cancel) }
  }],
]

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
          await record(page, `${name}-${size.width}-${theme}.png`)
        })
      }
    })
  }
}

// the fix round's states, by the same recipe: `-g @pair-fix`. The chosen
// side of the compare stands from 1024 to 1279 alone, so it is shot at 1200
for (const size of [...SIZES, { width: 1200, height: 800 }] as const) {
  for (const theme of THEMES) {
    test.describe(`control look @pair-fix ${theme} ${size.width}`, () => {
      test.use({ viewport: size, hasTouch: size.width < 500, isMobile: size.width < 500, timezoneId: 'UTC', locale: 'en-US' })

      const states: typeof FIXES = size.width === 1200
        ? [['chosen-tab', async (page) => {
            await page.goto(await comparePath())
            await page.getByTestId('compare-mode-dual').click()
            await page.mouse.move(0, 0)
            await page.waitForTimeout(800)
            return { chosen: await reading(page.getByTestId('dual-tab-base')), other: await reading(page.getByTestId('dual-tab-current')) }
          }]]
        : FIXES
      for (const [name, stage] of states) {
        test(`@pair-fix ${name} ${theme} ${size.width}`, async ({ page }) => {
          test.skip(!SHOTS, 'shoots only for the evidence pair')
          await page.clock.setFixedTime(await frozenNow())
          await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
          const reads = await stage(page)
          await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
          await page.evaluate(() => document.fonts.ready)
          await page.waitForLoadState('networkidle', { timeout: 1500 }).catch(() => {})
          await page.waitForTimeout(800)
          await record(page, `${name}-${size.width}-${theme}.png`, reads)
        })
      }
    })
  }
}
