/**
 * Journey: the small defects of Settings and Preferences (openspec
 * fix-settings-small-defects, design "Acceptance"): C1 to C11, in three lots.
 * Lot 1, the inks: C1 to C5. Lot 2, the room: C6 to C9. Lot 3, the expiry:
 * C10 and C11.
 *
 * Every cell reads the painted page, as `control-look.e2e.ts` does: an ink's
 * ratio with every translucent fill under it and every opacity above it. The
 * lists are answered on the wire, in the server's own shape (the stage below),
 * so the cells write nothing into the shared world: the journey seed is read
 * alone (the `demo` project, its open triage suggestion for the defect page).
 * Both sides of a pair read one clock.
 *
 * THE EVIDENCE PAIR (A18, the full form) is this file's: the `@pair` cells
 * shoot the lot's surfaces before any assertion, in both themes, and append
 * to <SD_SHOTS>/manifest.jsonl the side (SD_SIDE), the commit the server was
 * built at (SD_COMMIT), each shot's sha256, what axe read (its nodes and
 * their ratios) and the computed ratios. The same file runs twice: against
 * the server built at the lot's base on `main`, then at its tip.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { Locator, Page, Route } from '@playwright/test'
import { test, expect } from './helpers'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.SD_SHOTS ?? ''
const SIDE = process.env.SD_SIDE ?? 'after'
const COMMIT = process.env.SD_COMMIT ?? ''
const PROJECT = 'demo'

const SIZES = [
  { width: 1440, height: 900 },
  { width: 390, height: 844 },
] as const
const THEMES = ['light', 'dark'] as const
type Theme = (typeof THEMES)[number]

// ── the stage: the lists answered on the wire ───────────────────────────

/** both sides read one instant: 28 days and 4 hours after the lists were written */
const WRITTEN = Date.UTC(2026, 11, 1, 8, 0, 0)
const DAY = 86_400_000
const NOW = WRITTEN + 28 * DAY + 4 * 3_600_000

const source = (id: string, name: string, key: string, origin: 'global' | 'project', position: number, enabled = true) => ({
  id,
  name,
  labelName: key,
  linkType: key,
  keyPattern: '^([A-Z]+-[0-9]+)$',
  urlTemplate: 'https://tracker.example.com/{g1}',
  enabled,
  position,
  origin,
  hidden: false,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
})
const rule = (id: string, name: string, origin: 'global' | 'project', position: number, enabled = true) => ({
  id,
  name,
  propertyKey: name.toLowerCase().replaceAll(' ', '-'),
  keyPattern: '^([0-9.]+)$',
  nameTemplate: `${name} {g1}`,
  kind: 'milestone',
  enabled,
  position,
  origin,
  hidden: false,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
})
const kind = (k: string, position: number, o: Record<string, unknown> = {}) => ({
  kind: k,
  displayName: '',
  position,
  useTree: true,
  useMetadata: true,
  useFacet: true,
  useCase: false,
  hidden: false,
  status: 'default',
  type: 'text',
  ...o,
})

const GLOBAL_SOURCES = [source('gs-tickets', 'Global Tickets', 'ticket', 'global', 1), source('gs-specs', 'Global Specs', 'spec', 'global', 2, false)]
/** the project's list: the off row is a project's own source, with Delete */
const PROJECT_SOURCES = [
  source('gs-tickets', 'Global Tickets', 'ticket', 'global', 1),
  source('ps-requests', 'Change requests', 'change', 'project', 2),
  source('ps-stories', 'Stories', 'story', 'project', 3, false),
]
const GLOBAL_RULES = [rule('gr-release', 'Global Release', 'global', 1), rule('gr-sprint', 'Global Sprint', 'global', 2, false)]
const PROJECT_RULES = [
  rule('gr-release', 'Global Release', 'global', 1),
  rule('pr-train', 'Train', 'project', 2, false),
  rule('pr-hotfix', 'Hotfix', 'project', 3),
]
const KINDS = [
  kind('severity', 0, { useCase: true }),
  kind('epic', 1, { useCase: true, displayName: 'Epic' }),
  kind('layer', 2, { status: 'draft', firstSeenAt: WRITTEN - 3 * DAY }),
  kind('component', 3, { status: 'confirmed', displayName: 'Component', hidden: true }),
  kind('squad', 4, { status: 'confirmed', useTree: false }),
]
const SUBS = [
  { id: 'sub-runs', audience: 'self', eventType: 'testrun.finished', channel: 'testorama.mail', projectId: 'payments-nightly', predicate: 'verdict != passed', digest: 'per-run', muted: false, updatedAt: WRITTEN },
  { id: 'sub-defects', audience: 'self', eventType: 'defect.state_changed', channel: 'testorama.chat', digest: 'immediate', muted: true, updatedAt: WRITTEN },
]
const CHANNELS = [
  { id: 'testorama.mail', name: 'Mail', eventTypes: ['testrun.finished'] },
  { id: 'testorama.chat', name: 'Team chat', eventTypes: ['defect.state_changed'] },
]
/** My tokens: a short row and one with three scopes, two projects and three dates */
const TOKENS = [
  { id: 'pat-ci', name: 'ci-laptop', prefix: 'tor_9f3a', scopes: [], projects: [], revoked: false, created_by: 'reader', created_at: WRITTEN, key_version: 1 },
  { id: 'pat-agent', name: 'release agent of the payments team', prefix: 'tor_17bc', scopes: ['read:*', 'defects:write', 'testruns:write'], projects: ['payments', 'checkout'], revoked: false, created_by: 'reader', created_at: WRITTEN - 40 * DAY, last_used_at: WRITTEN, expires_at: WRITTEN + 90 * DAY, key_version: 1 },
]
/** one project detector with a draft: the editor (a dialog) opens on it and its Delete asks in a strip */
const DETECTOR = {
  id: 'det_01MB47D3T3CT0R0000000001',
  displayId: 'DET-7D3C',
  tier: 'project',
  ownerId: PROJECT,
  type: 'js:p.checkout-shapes',
  slug: 'checkout-shapes',
  name: 'Checkout failures by shape',
  description: 'Keys failures by their first line',
  configSchema: '',
  activeGenerationId: 'dgn_a',
  draftGenerationId: 'dgn_d',
  activeCodeHash: '3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  engineVersion: 'goja-20261124180248',
  createdBy: 'user:ada',
  createdAt: WRITTEN - 3 * DAY,
  updatedAt: WRITTEN - 3 * DAY,
}
const DET_CODE = 'function key(result) {\n  const r = JSON.parse(result);\n  return String(r.status);\n}\n'
const TRAIL = ['retired', 'active', 'draft'].map((state, i) => ({
  id: state === 'active' ? 'dgn_a' : state === 'draft' ? 'dgn_d' : 'dgn_r0',
  codeHash: `${i}a1c2b8d4e6f10`,
  codeHashPrefix: `${i}a1c2b8`,
  state,
  createdBy: 'user:ada',
  createdAt: WRITTEN - 3 * DAY + i * 3_600_000,
  code: DET_CODE,
  codeBytes: DET_CODE.length,
}))
const GROUPS = [{ id: 'fg_b', name: 'Browsers', position: 0 }]
const FILTERS = [{ id: 'sf_c', name: 'Chrome only', group: 'Browsers', filter: 'status==failed', scope: 'project', favorite: false, owner: '' }]

const answer = (data: unknown) => (route: Route) => (route.request().method() === 'GET' ? route.fulfill({ json: { data } }) : route.fallback())

/** the stage: every list the lot reads, answered before the page loads */
async function stage(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/config\/requirements-sources(\?|$)/, answer(GLOBAL_SOURCES))
  await page.route(/\/api\/v1\/projects\/[^/]+\/requirements\/sources(\?|$)/, answer(PROJECT_SOURCES))
  await page.route(/\/api\/v1\/config\/milestone-sources(\?|$)/, answer(GLOBAL_RULES))
  await page.route(/\/api\/v1\/projects\/[^/]+\/milestones\/sources(\?|$)/, answer(PROJECT_RULES))
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/label-kinds(\?|$)/, answer(KINDS))
  // the property keys card answers empty: its rows would be the world's, and
  // the cells and the pair read the stage alone (the registry is the table read)
  await page.route(/\/api\/v1\/projects\/[^/]+\/property-keys(\?|$)/, answer([]))
  await page.route(/\/api\/v1\/me\/notifications\/channels(\?|$)/, answer(CHANNELS))
  await page.route(/\/api\/v1\/me\/notifications(\?|$)/, answer(SUBS))
  await page.route(/\/api\/v1\/me\/tokens(\?|$)/, answer(TOKENS))
  await page.route(/\/api\/v1\/projects\/[^/]+\/settings\/filter-groups(\?|$)/, answer(GROUPS))
  await page.route(/\/api\/v1\/projects\/[^/]+\/filters(\?|$)/, answer(FILTERS))
  await page.route(/\/api\/v1\/projects\/[^/]+\/detectors(\/[^?]*)?(\?|$)/, (route) => {
    const request = route.request()
    if (request.method() !== 'GET') return route.fallback()
    const id = /\/detectors\/([^/?]+)(?:\/[^/?]+)?$/.exec(new URL(request.url()).pathname)?.[1]
    if (!id) return route.fulfill({ json: { data: [DETECTOR], capabilities: { org: false, space: true, project: true, runtime: true } } })
    return route.fulfill({ json: { data: { ...DETECTOR, generations: TRAIL } } })
  })
}

// ── the reader ──────────────────────────────────────────────────────────

async function open(page: Page, theme: Theme, path: string, ready: Locator, over?: () => Promise<unknown>): Promise<void> {
  await stage(page)
  // a route registered after the stage's answers before it
  await over?.()
  await page.clock.setFixedTime(NOW)
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
  await page.goto(path)
  await expect(ready.first(), `${path}: the page's first row stands`).toBeVisible({ timeout: 15_000 })
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
  await page.evaluate(() => document.fonts.ready)
  await page.waitForLoadState('networkidle', { timeout: 3_000 }).catch(() => {})
  await page.mouse.move(0, 0)
  await page.waitForTimeout(300)
}

const settings = (section: string, scope: 'global' | 'project') =>
  scope === 'project' ? `/settings?scope=project&project=${PROJECT}&section=${section}` : `/settings?scope=global&section=${section}`

interface Look {
  /** painted ink against painted ground, every opacity counted */
  ratio: number
  /** the element's own computed background colour and its alpha */
  fill: string
  fillAlpha: number
  /** the painted ground under the element's ink */
  ground: string
  color: string
  borderColor: string
  opacity: number
}

/** read one element (or its ::before) as the browser paints it */
async function look(el: Locator, pseudo?: '::before'): Promise<Look> {
  return el.evaluate((node, pseudo) => {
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
    const own = getComputedStyle(node)
    const s = pseudo ? getComputedStyle(node, pseudo) : own
    let ink = over(parse(s.color), ground)
    for (let i = groups.length - 1; i >= 0; i--) {
      const [o, under] = groups[i]!
      const blend = (c: number[]): number[] => c.map((v, k) => under[k]! + o * (v - under[k]!))
      ink = blend(ink)
      ground = blend(ground)
    }
    const [hi, lo] = [luminance(ink), luminance(ground)].sort((a, b) => b - a)
    return {
      ratio: (hi! + 0.05) / (lo! + 0.05),
      fill: s.backgroundColor,
      fillAlpha: parse(s.backgroundColor)[3]!,
      ground: ground.map(Math.round).join(','),
      color: s.color,
      borderColor: s.borderTopColor,
      opacity: Number(own.opacity),
    }
  }, pseudo)
}

const round = (n: number): number => Math.round(n * 100) / 100

/** what the browser computes for a token */
async function token(page: Page, name: string): Promise<string> {
  return page.evaluate((n) => {
    const probe = document.createElement('div')
    probe.style.color = `var(${n})`
    document.body.append(probe)
    const out = getComputedStyle(probe).color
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
    if (ratio < lowest.ratio) lowest = { ratio, word: ((await part.textContent()) ?? '').trim().slice(0, 40) }
  }
  return lowest
}

/** the ink's ratio and colour, for a manifest */
async function reading(el: Locator, pseudo?: '::before'): Promise<Record<string, unknown>> {
  const { ratio, color, fill, fillAlpha, ground } = await look(el, pseudo)
  return { ratio: round(ratio), color, fill, fillAlpha: round(fillAlpha), ground }
}

// ── the views ───────────────────────────────────────────────────────────

const notifications = (p: Page, theme: Theme) => open(p, theme, '/preferences/notifications', p.getByTestId('notif-mute-sub-runs'))
const sources = (p: Page, theme: Theme) => open(p, theme, settings('requirements', 'project'), p.locator('tr.disabled'))
const gsources = (p: Page, theme: Theme) => open(p, theme, settings('requirements', 'global'), p.locator('tr.off'))
const milestones = (p: Page, theme: Theme) => open(p, theme, settings('milestones', 'project'), p.getByTestId('ms-row-pr-train'))
const gmilestones = (p: Page, theme: Theme) => open(p, theme, settings('milestones', 'global'), p.getByTestId('ms-row-gr-sprint'))
const labels = (p: Page, theme: Theme) => open(p, theme, settings('labels', 'project'), p.getByTestId('lk-status-layer'))
const filters = (p: Page, theme: Theme) => open(p, theme, settings('filters', 'project'), p.locator('.member-x'))

/** an off row of one of the four tables: the row's own class as the page writes it,
 *  the verb with a word and the icon verb, both as a live row wears them */
interface OffTable {
  name: string
  open: (p: Page, theme: Theme) => Promise<void>
  off: string
  live: string
  verb: string
  icon: string
  /** a live row that holds the icon verb, when the first live row has none */
  liveIcon?: string
}

const TABLES: OffTable[] = [
  { name: 'notifications', open: notifications, off: 'tr.muted', live: 'tr:not(.muted)', verb: '[data-testid^="notif-mute-"]', icon: '[data-testid^="notif-delete-"]' },
  { name: 'sources', open: sources, off: 'tr.disabled', live: 'tr:not(.disabled)', verb: '[data-testid^="req-source-toggle-"]', icon: '.acts .iconbtn', liveIcon: 'tr:not(.disabled) .acts .iconbtn' },
  { name: 'gsources', open: gsources, off: 'tr.off', live: 'tr:not(.off)', verb: '[data-testid^="greq-source-toggle-"]', icon: '.rm .iconbtn' },
  { name: 'milestones', open: milestones, off: 'tr.disabled', live: 'tr:not(.disabled)', verb: '[data-testid^="ms-toggle-"]', icon: '[data-testid^="ms-delete-"]' },
  { name: 'gmilestones', open: gmilestones, off: 'tr.disabled', live: 'tr:not(.disabled)', verb: '[data-testid^="ms-toggle-"]', icon: '[data-testid^="ms-delete-"]' },
]

/** the strip's sentence: its own or one its host puts in the slot */
async function stripReads(strip: Locator): Promise<Record<string, unknown>> {
  const lowest = await lowestRatio(strip)
  return { lowest: round(lowest.ratio), lowestWord: lowest.word, fill: (await look(strip)).fill, fillAlpha: round((await look(strip)).fillAlpha) }
}

async function expectStrip(strip: Locator, what: string): Promise<void> {
  await expect(strip, `${what}: the strip stands`).toBeVisible()
  const frame = await look(strip)
  expect.soft(frame.fillAlpha, `${what}: the strip's ground is opaque (${frame.fill})`).toBe(1)
  const lowest = await lowestRatio(strip)
  expect.soft(lowest.ratio, `${what}: its sentence reads at least 4.5:1 (lowest "${lowest.word}")`).toBeGreaterThanOrEqual(4.5)
}

// ── lot 1: the inks ─────────────────────────────────────────────────────

/** C1 on one table: R1 and R2 */
async function offRow(page: Page, theme: Theme, t: OffTable, what: string): Promise<void> {
  await t.open(page, theme)
  const off = page.locator(`tbody ${t.off}`).first()
  const live = page.locator(`tbody ${t.live}`).first()
  await expect(off, `${what}: the off row stands`).toBeVisible()
  await expect(live, `${what}: a live row stands`).toBeVisible()
  const muted = await token(page, '--color-text-muted')
  // nothing in the row takes an opacity (M1)
  expect.soft((await look(off)).opacity, `${what}: the row takes no opacity`).toBe(1)
  // the name wears the muted ink, a live row's does not
  const name = off.locator('> .tor-cell-name')
  expect.soft((await look(name)).color, `${what}: the name wears the muted ink`).toBe(muted)
  expect.soft((await look(live.locator('> .tor-cell-name'))).color, `${what}: a live row's name does not wear the muted ink`).not.toBe(muted)
  // every value and the order number wear the muted ink: the marker outranks
  // the cells' own (.meta, .scope) (M3)
  for (const cell of await off.locator('> :is(.tor-cell-fact, .ord)').all()) {
    const word = (await cell.getAttribute('data-word')) ?? 'the order number'
    expect.soft((await look(cell)).color, `${what}: ${word} wears the muted ink`).toBe(muted)
    expect.soft((await look(cell)).opacity, `${what}: ${word} takes no opacity`).toBe(1)
  }
  // every text of the row reads 4.5:1 or more
  const lowest = await lowestRatio(off)
  expect.soft(lowest.ratio, `${what}: every text reads at least 4.5:1 (lowest "${lowest.word}")`).toBeGreaterThanOrEqual(4.5)
  // the column's word, where the table is rows
  if ((await off.evaluate((n) => getComputedStyle(n).display)) === 'flex') {
    for (const cell of await off.locator('> .tor-cell-fact:not(:empty)').all()) {
      const word = (await cell.getAttribute('data-word')) ?? ''
      const before = await look(cell, '::before')
      expect.soft(before.color, `${what}: the word "${word}" wears the muted ink`).toBe(muted)
      expect.soft(before.ratio, `${what}: the word "${word}" reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
    }
  }
  // a verb keeps the ink and the ground it has in a live row (M2)
  const offVerb = await look(off.locator(t.verb).first())
  const liveVerb = await look(live.locator(t.verb).first())
  expect.soft(offVerb.color, `${what}: the verb's ink is a live row's`).toBe(liveVerb.color)
  expect.soft(offVerb.fill, `${what}: the verb's ground is a live row's`).toBe(liveVerb.fill)
  expect.soft(offVerb.opacity, `${what}: the verb takes no opacity`).toBe(1)
  expect.soft(offVerb.ratio, `${what}: the verb reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
  // the icon verb too, where the off row holds one
  const icon = off.locator(t.icon).first()
  if (await icon.count()) {
    const liveIcon = page.locator(t.liveIcon ?? `${t.live} ${t.icon}`).first()
    await expect(liveIcon, `${what}: a live row holds the icon verb`).toBeVisible()
    const offIcon = await look(icon)
    expect.soft(offIcon.color, `${what}: the icon's ink is a live row's`).toBe((await look(liveIcon)).color)
    expect.soft(offIcon.opacity, `${what}: the icon takes no opacity`).toBe(1)
    expect.soft(offIcon.ratio, `${what}: the icon reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
  }
}

/** C1's part in Label kinds: the hidden kind's row (R1) */
async function hiddenKind(page: Page, theme: Theme, what: string): Promise<void> {
  await labels(page, theme)
  const dim = page.locator('tr.dim').first()
  await expect(dim, `${what}: the hidden kind's row stands`).toBeVisible()
  const muted = await token(page, '--color-text-muted')
  expect.soft((await look(dim)).opacity, `${what}: the row takes no opacity`).toBe(1)
  expect.soft((await look(dim.locator('.kind'))).color, `${what}: the kind wears the muted ink`).toBe(muted)
  const displayName = dim.locator('.displayname')
  await expect(displayName, `${what}: the hidden kind has a display name`).toBeVisible()
  expect.soft((await look(displayName)).color, `${what}: the display name wears the muted ink`).toBe(muted)
  expect.soft((await look(page.locator('tr:not(.dim) .kind').first())).color, `${what}: a live kind's key does not wear the muted ink`).not.toBe(muted)
  const lowest = await lowestRatio(dim)
  expect.soft(lowest.ratio, `${what}: every text reads at least 4.5:1 (lowest "${lowest.word}")`).toBeGreaterThanOrEqual(4.5)
}

for (const size of SIZES) {
  test.describe(`settings-defects at ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: size.width < 500, isMobile: size.width < 500, timezoneId: 'UTC', locale: 'en-US' })

    for (const theme of THEMES) {
      test(`C1 settings-defects ${theme} ${size.width}: an off row is quiet by its ink, never by opacity`, async ({ page, clean }) => {
        for (const t of TABLES) await offRow(page, theme, t, `C1 ${t.name} ${theme} ${size.width}`)
        await hiddenKind(page, theme, `C1 labels ${theme} ${size.width}`)
        clean(`C1 ${theme} ${size.width}`)
      })

      test(`C2 settings-defects ${theme} ${size.width}: a hidden kind's display name under the pointer`, async ({ page, clean }) => {
        await labels(page, theme)
        const name = page.locator('tr.dim .displayname').first()
        await expect(name, 'C2: the hidden kind has a display name').toBeVisible()
        await name.hover()
        await page.waitForTimeout(150)
        const hover = await look(name)
        expect.soft(hover.fillAlpha, `C2 ${theme} ${size.width}: the pointer rests on the name's hover fill`).toBeGreaterThan(0)
        expect.soft(hover.color, `C2 ${theme} ${size.width}: under the pointer the name takes the secondary ink`).toBe(await token(page, '--color-text-secondary'))
        expect.soft(hover.ratio, `C2 ${theme} ${size.width}: under the pointer the name reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        await page.mouse.move(0, 0)
        clean(`C2 ${theme} ${size.width}`)
      })

      test(`C3 settings-defects ${theme} ${size.width}: the chip's remove wears the secondary ink`, async ({ page, clean }) => {
        await filters(page, theme)
        const x = page.locator('.member-x').first()
        await expect(x, 'C3: the chip stands with its remove').toBeVisible()
        expect.soft((await look(x)).color, `C3 ${theme} ${size.width}: the remove wears the secondary ink`).toBe(await token(page, '--color-text-secondary'))
        expect.soft((await look(x)).ratio, `C3 ${theme} ${size.width}: the remove reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        clean(`C3 ${theme} ${size.width}`)
      })

      test(`C4 settings-defects ${theme} ${size.width}: the confirm strip carries its own ground`, async ({ page, clean }) => {
        // on the page's ground: a global requirement source
        await gsources(page, theme)
        await page.getByRole('button', { name: 'Delete Global Tickets' }).click()
        await expectStrip(page.locator('tbody .cstrip').first(), `C4 gsources ${theme} ${size.width}`)
        expect.soft((await look(page.locator('.cstrip-copy').first())).ratio, `C4 gsources ${theme} ${size.width}: the sentence reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        // on a card: a project's source
        await sources(page, theme)
        await page.getByRole('button', { name: 'Delete Change requests' }).click()
        await expectStrip(page.locator('tbody .cstrip').first(), `C4 sources ${theme} ${size.width}`)
        expect.soft((await look(page.locator('.cstrip-copy').first())).ratio, `C4 sources ${theme} ${size.width}: the sentence reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        // in a dialog: the detector editor's delete ask
        await expectStrip(await detectorStrip(page, theme), `C4 detectors ${theme} ${size.width}`)
        // on a defect page: a host outside Settings, its sentence in the amber ink
        await defectDismiss(page, theme)
        await expectStrip(page.locator(DISMISS_STRIP).first(), `C4 dismiss ${theme} ${size.width}`)
        clean(`C4 ${theme} ${size.width}`)
      })

      test(`C5 settings-defects ${theme} ${size.width}: the draft chip reads, and its border tells it`, async ({ page, clean }) => {
        await labels(page, theme)
        const draft = page.getByTestId('lk-status-layer')
        const plain = page.getByTestId('lk-status-severity')
        await expect(draft, 'C5: the draft chip stands').toBeVisible()
        await expect(draft, 'C5: it says draft').toHaveText(/^\s*draft · found /)
        expect.soft((await look(draft)).ratio, `C5 ${theme} ${size.width}: the draft chip reads at least 4.5:1`).toBeGreaterThanOrEqual(4.5)
        expect.soft((await look(draft)).borderColor, `C5 ${theme} ${size.width}: its border differs from the default chip's`).not.toBe((await look(plain)).borderColor)
        clean(`C5 ${theme} ${size.width}`)
      })
    }
  })
}

/** the detector editor (a dialog) and its Delete ask: the strip on the overlay's ground */
async function detectorStrip(page: Page, theme: Theme): Promise<Locator> {
  await open(page, theme, settings('detectors', 'project'), page.getByTestId(`detectors-edit-${DETECTOR.id}`))
  await page.getByTestId(`detectors-edit-${DETECTOR.id}`).click()
  await expect(page.locator('[data-testid="detector-editor"] .cm-content'), 'the editor dialog stands on the draft').toBeVisible({ timeout: 15_000 })
  await page.waitForLoadState('networkidle', { timeout: 3_000 }).catch(() => {})
  await page.getByTestId('detector-editor-delete').click()
  const strip = page.getByTestId('detector-editor-delete-confirm')
  await expect(strip, 'the delete ask stands in the dialog').toBeVisible()
  return strip
}

/** the Defects page's dismiss ask: the strip as a host outside Settings writes it */
const DISMISS_STRIP = '.cstrip[role="group"][aria-label^="Dismiss "]'
async function defectDismiss(page: Page, theme: Theme): Promise<void> {
  const queue = await page.request.get(`${BASE}/api/v1/projects/${PROJECT}/triage/queue?limit=5`)
  expect(queue.ok(), 'the seeded triage queue reads').toBe(true)
  const sugs = ((await queue.json()) as { data?: Array<{ id: string }> }).data ?? []
  expect(sugs.length, 'the seed has an open suggestion').toBeGreaterThan(0)
  const dismiss = page.getByRole('button', { name: 'Dismiss', exact: true }).first()
  await open(page, theme, `/spaces/general/projects/${PROJECT}/defects?s=${encodeURIComponent(sugs[0]!.id)}`, dismiss)
  // the list's own resume settles, or a trueUp closes the ask mid-step
  await page.waitForTimeout(700)
  await dismiss.click()
  await expect(page.locator(DISMISS_STRIP).first(), 'the dismiss ask stands').toBeVisible()
}

// ── the evidence pair ───────────────────────────────────────────────────

/** one shot of the pair: the file, its sum, axe and what was read. The
 *  subject is scrolled into view first: at 390 a table stands under its
 *  topic's head and the viewport alone would show the head, not the row */
async function record(page: Page, file: string, reads: Record<string, unknown>): Promise<void> {
  mkdirSync(SHOTS, { recursive: true })
  const bytes = await page.screenshot({
    path: join(SHOTS, file),
    animations: 'disabled',
    caret: 'hide',
    // the build stamp differs on every build; the live dot follows the stream
    style: '[data-testid="nav-info-text"], [data-testid="about-ui-build"], .tor-live-dot { visibility: hidden }',
  })
  const sha256 = createHash('sha256').update(bytes).digest('hex')
  const axe = await new AxeBuilder({ page }).withRules(['color-contrast']).analyze()
  const nodes = axe.violations.flatMap((v) => v.nodes.map((n) => `${n.target.join(' ')} ${n.any[0]?.data?.contrastRatio ?? ''}`))
  appendFileSync(join(SHOTS, 'manifest.jsonl'), `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: file, sha256, axe: nodes, reads })}\n`)
}

/** the off row's reads for a manifest: never asserted (the base holds the old look) */
async function rowReads(page: Page, t: OffTable): Promise<Record<string, unknown>> {
  const off = page.locator(`tbody ${t.off}`).first()
  const live = page.locator(`tbody ${t.live}`).first()
  const out: Record<string, unknown> = {
    name: await reading(off.locator('> .tor-cell-name')),
    liveName: await reading(live.locator('> .tor-cell-name')),
    rowOpacity: (await look(off)).opacity,
    lowest: round((await lowestRatio(off)).ratio),
  }
  const verb = off.locator(t.verb).first()
  if (await verb.count()) out.verb = await reading(verb)
  const icon = off.locator(t.icon).first()
  if (await icon.count()) out.icon = await reading(icon)
  if ((await off.evaluate((n) => getComputedStyle(n).display)) === 'flex') out.word = await reading(off.locator('> .tor-cell-fact').first(), '::before')
  return out
}

/** a shot of the pair: its stage (which opens the page and returns what was
 *  read) and the element the shot is about */
interface PairShot {
  name: string
  stage: (p: Page, theme: Theme) => Promise<Record<string, unknown>>
  subject: (p: Page) => Locator
}

const dimRow = (p: Page) => p.locator('tr.dim').first()
const firstStrip = (sel: string) => (p: Page) => p.locator(sel).first()

const PAIR: readonly PairShot[] = [
  { name: 'notifications', subject: (p) => p.locator('tr.muted').first(), stage: async (p, theme) => {
    await notifications(p, theme)
    return rowReads(p, TABLES[0]!)
  } },
  { name: 'sources', subject: (p) => p.locator('tr.disabled').first(), stage: async (p, theme) => {
    await sources(p, theme)
    return rowReads(p, TABLES[1]!)
  } },
  { name: 'gsources', subject: (p) => p.locator('tr.off').first(), stage: async (p, theme) => {
    await gsources(p, theme)
    return rowReads(p, TABLES[2]!)
  } },
  { name: 'milestones', subject: (p) => p.locator('tr.disabled').first(), stage: async (p, theme) => {
    await milestones(p, theme)
    return rowReads(p, TABLES[3]!)
  } },
  { name: 'labels', subject: dimRow, stage: async (p, theme) => {
    await labels(p, theme)
    const dim = dimRow(p)
    return {
      kind: await reading(dim.locator('.kind')),
      displayname: await reading(dim.locator('.displayname')),
      rowOpacity: (await look(dim)).opacity,
      draft: await reading(p.getByTestId('lk-status-layer')),
      default: await reading(p.getByTestId('lk-status-severity')),
      lowest: round((await lowestRatio(dim)).ratio),
    }
  } },
  { name: 'filters', subject: (p) => p.locator('.member-chip').first(), stage: async (p, theme) => {
    await filters(p, theme)
    return { x: await reading(p.locator('.member-x').first()), chip: await reading(p.locator('.member-chip').first()) }
  } },
  { name: 'gsources-strip', subject: firstStrip('tbody .cstrip'), stage: async (p, theme) => {
    await gsources(p, theme)
    await p.getByRole('button', { name: 'Delete Global Tickets' }).click()
    const strip = p.locator('tbody .cstrip').first()
    await expect(strip).toBeVisible()
    return { strip: await stripReads(strip), copy: await reading(p.locator('.cstrip-copy').first()) }
  } },
  { name: 'sources-strip', subject: firstStrip('tbody .cstrip'), stage: async (p, theme) => {
    await sources(p, theme)
    await p.getByRole('button', { name: 'Delete Change requests' }).click()
    const strip = p.locator('tbody .cstrip').first()
    await expect(strip).toBeVisible()
    return { strip: await stripReads(strip), copy: await reading(p.locator('.cstrip-copy').first()) }
  } },
  { name: 'detectors-strip', subject: firstStrip('[data-testid="detector-editor-delete-confirm"]'), stage: async (p, theme) => {
    const strip = await detectorStrip(p, theme)
    return { strip: await stripReads(strip), copy: await reading(strip.locator('.cstrip-copy')) }
  } },
  { name: 'defect-dismiss', subject: firstStrip(DISMISS_STRIP), stage: async (p, theme) => {
    await defectDismiss(p, theme)
    const strip = p.locator(DISMISS_STRIP).first()
    return { strip: await stripReads(strip) }
  } },
]

for (const size of SIZES) {
  test.describe(`settings-defects @pair ${size.width}`, () => {
    test.use({ viewport: size, hasTouch: size.width < 500, isMobile: size.width < 500, timezoneId: 'UTC', locale: 'en-US' })

    for (const theme of THEMES) {
      for (const { name, stage, subject } of PAIR) {
        test(`@pair settings-defects ${name} ${theme} ${size.width}`, async ({ page, clean }) => {
          test.skip(!SHOTS, 'shoots only for the evidence pair')
          const reads = await stage(page, theme)
          await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
          await subject(page).scrollIntoViewIfNeeded()
          await page.mouse.move(0, 0)
          await page.waitForTimeout(300)
          // where the shot's subject stands in it, for the reviewer
          const box = await subject(page).boundingBox()
          await record(page, `${name}-${size.width}-${theme}.png`, { subject: box, ...reads })
          clean(`@pair ${name} ${theme} ${size.width}`)
        })
      }
    }
  })
}

// ── lot 2: the room ─────────────────────────────────────────────────────

const tokens = (p: Page, theme: Theme) => open(p, theme, '/preferences/tokens', p.getByTestId('pat-revoke-pat-ci'))
const defaults = (p: Page, theme: Theme) => open(p, theme, '/preferences/defaults', p.getByTestId('pref-grouping'))

// the property keys (openspec fix-reader-visible-defects, R14): the stage
// above answers them empty, so the room's cell answers its own, the keys
// touch-floors-settings' K14 stages: their table needs 580 px with a mouse and
// 651 under a finger
const stagedKey = (key: string, over: Record<string, unknown> = {}) => ({
  key,
  type: 'text',
  status: 'inferred',
  valuesSeen: 0,
  valuesMatching: 0,
  distinctValues: 0,
  enumSuggested: false,
  firstSeenAt: WRITTEN,
  updatedAt: WRITTEN,
  updatedBy: 'anonymous',
  ...over,
})
const derived = (key: string, distinctValues: number) => stagedKey(key, { parentKey: 'version', type: 'int', status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues })
const PROPERTY_KEYS = [
  stagedKey('version', { type: 'semver', regex: '^(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)$', status: 'confirmed', valuesSeen: 47, valuesMatching: 47, distinctValues: 12 }),
  derived('version.major', 4),
  derived('version.minor', 9),
  derived('version.patch', 12),
  stagedKey('build', { valuesSeen: 120, valuesMatching: 120, distinctValues: 120 }),
  stagedKey('branch', { status: 'confirmed', hidden: true, valuesSeen: 30, valuesMatching: 30, distinctValues: 6 }),
  stagedKey('platform', { type: 'enum', enumSuggested: true, valuesSeen: 30, valuesMatching: 30, distinctValues: 3 }),
]
const properties = (p: Page, theme: Theme) =>
  open(p, theme, settings('labels', 'project'), p.getByTestId('pt-registry'), () => p.route(/\/api\/v1\/projects\/[^/]+\/property-keys(\?|$)/, answer(PROPERTY_KEYS)))

/** the room under which the five tables are rows (R4) */
const LINE = 664

const POINTERS = [
  { pointer: 'mouse', touch: false },
  { pointer: 'touch', touch: true },
] as const

/** one of the five tables that follow their own room */
interface RoomTable {
  name: string
  open: (p: Page, theme: Theme) => Promise<void>
  table: string
}

const ROOM_TABLES: readonly RoomTable[] = [
  { name: 'notifications', open: notifications, table: '#main table:has([data-testid^="notif-delete-"])' },
  { name: 'tokens', open: tokens, table: '#main table:has([data-testid^="pat-revoke-"])' },
  { name: 'labels', open: labels, table: '#main table:has([data-testid="lk-row"])' },
  { name: 'milestones', open: milestones, table: '#main [data-testid="ms-table"]' },
  { name: 'property-keys', open: properties, table: '#main [data-testid="pt-registry"]' },
]

/** a table against the box that holds it */
async function readRoom(table: Locator) {
  return table.evaluate((t) => {
    const box = t.parentElement!
    const s = getComputedStyle(box)
    const room = box.clientWidth - parseFloat(s.paddingLeft) - parseFloat(s.paddingRight)
    const left = box.getBoundingClientRect().left + box.clientLeft + parseFloat(s.paddingLeft)
    const head = t.querySelector('thead')!
    const rows = [...t.querySelectorAll(':scope > tbody > tr')]
    const wordless: string[] = []
    for (const td of t.querySelectorAll(':scope > tbody > tr > td.tor-cell-fact:not(:empty)')) {
      const word = td.getAttribute('data-word') ?? ''
      const drawn = getComputedStyle(td, '::before').content
      if (!word || !drawn.startsWith(`"${word}"`)) wordless.push(`${word || '(no word)'}: ${drawn}`)
    }
    return {
      room: Math.round(room * 10) / 10,
      wide: Math.round(t.getBoundingClientRect().width * 10) / 10,
      form: `${getComputedStyle(t).display} / ${rows[0] ? getComputedStyle(rows[0]).display : 'no row'}`,
      head: `${getComputedStyle(head).display} ${head.getBoundingClientRect().height > 2 ? 'in view' : 'clipped'}`,
      heads: head.querySelectorAll('th').length,
      rows: rows.length,
      /** the verbs that end outside the box */
      out: [...t.querySelectorAll('button')]
        .filter((b) => b.checkVisibility())
        .filter((b) => {
          const r = b.getBoundingClientRect()
          return r.right > left + room + 0.5 || r.left < left - 0.5
        })
        .map((b) => b.getAttribute('aria-label') ?? b.textContent!.trim()),
      verbs: t.querySelectorAll('button').length,
      wordless,
    }
  })
}

/** the window's new width, the layout settled */
async function widen(page: Page, width: number, height = 1000): Promise<void> {
  await page.setViewportSize({ width, height })
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))))
  await page.waitForTimeout(150)
}

/** no wider than its room, every verb inside; under the line rows with their
 *  words and roles, from the line a table with its head row */
async function fits(table: Locator, what: string): Promise<Awaited<ReturnType<typeof readRoom>>> {
  const read = await readRoom(table)
  expect(read.verbs, `${what}: the table holds its verbs`).toBeGreaterThan(0)
  expect.soft(read.wide, `${what}: the table (${read.wide}) is no wider than its room (${read.room})`).toBeLessThanOrEqual(read.room + 0.5)
  expect.soft(read.out, `${what}: no verb ends outside the room`).toEqual([])
  if (read.room < LINE) {
    expect.soft(read.form, `${what}: under ${LINE} px of room (${read.room}) the table is rows`).toBe('block / flex')
    expect.soft(read.wordless, `${what}: each value has its column's word`).toEqual([])
    await expect.soft(table, `${what}: the table keeps its role`).toHaveAttribute('role', 'table')
    await expect.soft(table.getByRole('columnheader'), `${what}: the column heads by role`).toHaveCount(read.heads, { timeout: 1_000 })
    await expect.soft(table.getByRole('row'), `${what}: the rows by role`).toHaveCount(read.rows + 1, { timeout: 1_000 })
  } else {
    expect.soft(read.form, `${what}: from ${LINE} px of room (${read.room}) a table`).toBe('table / table-row')
    expect.soft(read.head, `${what}: the head row in view`).toBe('table-header-group in view')
  }
  return read
}

/** runs in the page: every date of My tokens' Activity cells, its lines, and
 *  the gap that parts it from the one before it on the same line */
function readDates(): { dates: number; broken: string[]; glued: string[] } {
  const broken: string[] = []
  const glued: string[] = []
  let dates = 0
  for (const cell of document.querySelectorAll('#main td[data-word="Activity"]')) {
    const spans = [...cell.querySelectorAll('span[title], span:not(:has(span))')]
    let before: DOMRect | undefined
    for (const span of spans) {
      dates++
      const range = document.createRange()
      range.selectNodeContents(span)
      const boxes = [...range.getClientRects()].filter((r) => r.width > 1)
      const said = span.textContent!.trim()
      if (new Set(boxes.map((r) => Math.round(r.top))).size > 1) broken.push(said)
      const first = boxes[0]!
      if (before && Math.abs(before.top - first.top) < 2 && first.left - before.right < 3.5) glued.push(`${said}: ${Math.round((first.left - before.right) * 10) / 10}`)
      before = boxes[boxes.length - 1]
    }
  }
  return { dates, broken, glued }
}

/** whether a tap at the control's centre is the control's, the page not
 *  scrolled sideways to bring it into view */
const answersAtCentre = (control: Locator): Promise<boolean> =>
  control.evaluate((el) => {
    el.scrollIntoView({ block: 'center', inline: 'nearest' })
    for (let a: Element | null = el.parentElement; a; a = a.parentElement) a.scrollLeft = 0
    const r = el.getBoundingClientRect()
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)
    return !!hit && (hit === el || el.contains(hit))
  })

/** runs in the page: the grouping switch and the rows of Defaults */
function readDefaults() {
  const seg = document.querySelector<HTMLElement>('[data-testid="pref-grouping"]')!
  return {
    section: Math.round(document.querySelector('.defaults')!.getBoundingClientRect().width * 10) / 10,
    switchWide: Math.round(seg.getBoundingClientRect().width),
    labels: [...seg.querySelectorAll('button')].map((b) => {
      const range = document.createRange()
      range.selectNodeContents(b)
      const lines = new Set([...range.getClientRects()].filter((r) => r.width > 1 && r.height > 1).map((r) => Math.round(r.top))).size
      return `${b.textContent!.trim()}: ${lines === 1 && b.scrollWidth <= b.clientWidth ? 'whole' : 'cut'}`
    }),
    rows: [...document.querySelectorAll('.defaults .setting-row')].map((row) => {
      const label = row.querySelector('.setting-label')!.getBoundingClientRect()
      const control = row.querySelector('.setting-control')!.getBoundingClientRect()
      return control.left >= label.right - 1 ? 'beside' : control.top >= label.bottom - 1 ? 'stacked' : 'neither'
    }),
  }
}

for (const { pointer, touch } of POINTERS) {
  test.describe(`settings-defects lot 2 with ${pointer}`, () => {
    test.use({ viewport: { width: 1024, height: 1000 }, hasTouch: touch, isMobile: touch, timezoneId: 'UTC', locale: 'en-US' })

    for (const t of ROOM_TABLES) {
      test(`C6 settings-defects ${t.name} ${pointer}: the table follows its own room`, async ({ page, clean }) => {
        await t.open(page, 'light')
        const table = page.locator(t.table)
        // the window grows px for px with the box from 1024 to past every line
        const first = await readRoom(table)
        const line = 1024 + LINE - Math.round(first.room)
        for (const width of [1024, line - 1, line, 1180, 1280, 1440]) {
          await widen(page, width)
          const read = await fits(table, `C6 ${t.name} ${pointer} ${width}`)
          if (width === line - 1 || width === line) expect.soft(Math.round(read.room), `C6 ${t.name} ${width}: 1 px ${width === line ? 'at' : 'under'} the line`).toBe(width === line ? LINE : LINE - 1)
          if (t.name !== 'property-keys') continue
          const beside = await page.evaluate(() => {
            const main = document.getElementById('main')!
            return { over: main.scrollWidth - main.clientWidth, labels: getComputedStyle(document.querySelector('[data-testid="pt-labels"]')!).display }
          })
          // the label value types share the card and fit: they stay a table
          expect.soft(beside, `C6 ${t.name} ${pointer} ${width}: the page does not scroll sideways, the label value types a table`).toEqual({ over: 0, labels: 'table' })
        }
        clean(`C6 ${t.name} ${pointer}`)
      })
    }

    test(`C6 settings-defects gmilestones ${pointer}: the global Milestone sources stays a table`, async ({ page, clean }) => {
      await gmilestones(page, 'light')
      const table = page.locator('#main [data-testid="ms-table"]')
      for (const width of [1024, 1180]) {
        await widen(page, width)
        const read = await readRoom(table)
        const what = `C6 gmilestones ${pointer} ${width}`
        expect.soft(read.form, `${what}: a table`).toBe('table / table-row')
        expect.soft(read.wide, `${what}: no wider than its room (${read.room})`).toBeLessThanOrEqual(read.room + 0.5)
        expect.soft(read.out, `${what}: no verb ends outside the room`).toEqual([])
      }
      clean(`C6 gmilestones ${pointer}`)
    })

    test(`C7 settings-defects ${pointer}: My tokens at 1280, Revoke answers and no date is broken`, async ({ page, clean }) => {
      await tokens(page, 'light')
      await widen(page, 1280)
      for (const id of ['pat-ci', 'pat-agent']) {
        expect.soft(await answersAtCentre(page.getByTestId(`pat-revoke-${id}`)), `C7 ${pointer} 1280: ${id}'s Revoke answers at its centre`).toBe(true)
      }
      const read = await page.evaluate(readDates)
      expect(read.dates, 'C7: the two tokens have their four dates').toBe(4)
      expect.soft(read.broken, `C7 ${pointer} 1280: no date is broken`).toEqual([])
      expect.soft(read.glued, `C7 ${pointer} 1280: a gap parts each date from the one before it`).toEqual([])
      clean(`C7 ${pointer} 1280`)
    })

    test(`C9 settings-defects ${pointer}: Defaults follows its section's room`, async ({ page, clean }) => {
      await defaults(page, 'light')
      for (const width of [820, 915, 916, 1023, 1024, 1095, 1096, 1440]) {
        await widen(page, width)
        const read = await page.evaluate(readDefaults)
        const what = `C9 ${pointer} ${width} (section ${read.section})`
        const beside = [916, 1023, 1096, 1440].includes(width)
        expect.soft(read.switchWide, `${what}: the grouping switch is 300 wide`).toBe(300)
        expect.soft(read.labels, `${what}: both its labels are whole`).toEqual(['Project default: whole', 'Remember my choice: whole'])
        expect.soft(read.rows, `${what}: every row ${beside ? 'beside' : 'over'} its control`).toEqual(read.rows.map(() => (beside ? 'beside' : 'stacked')))
        expect(read.rows.length, 'C9: the rows of Defaults').toBe(7)
      }
      clean(`C9 ${pointer}`)
    })
  })
}

test.describe('settings-defects lot 2 on a phone', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, timezoneId: 'UTC', locale: 'en-US' })

  test('C7 settings-defects touch: My tokens at 390, no date is broken', async ({ page, clean }) => {
    await tokens(page, 'light')
    const read = await page.evaluate(readDates)
    expect(read.dates, 'C7: the two tokens have their four dates').toBe(4)
    expect.soft(read.broken, 'C7 touch 390: no date is broken').toEqual([])
    expect.soft(read.glued, 'C7 touch 390: a gap parts each date from the one before it').toEqual([])
    clean('C7 390')
  })
})

// ── the evidence pair, lot 2 ────────────────────────────────────────────

interface RoomShot {
  name: string
  open: (p: Page, theme: Theme) => Promise<void>
  subject: string
  widths: readonly number[]
  pointers: readonly ('mouse' | 'touch')[]
  reads: (p: Page, subject: Locator) => Promise<Record<string, unknown>>
}

const tableReads = async (_: Page, subject: Locator): Promise<Record<string, unknown>> => {
  const { room, wide, form, out } = await readRoom(subject)
  const rows = await subject.locator(':scope > tbody > tr').evaluateAll((trs) => trs.map((tr) => Math.round(tr.getBoundingClientRect().height)))
  return { room, table: wide, form, out, rows }
}

const BOTH = ['mouse', 'touch'] as const
const ROOM_SHOTS: readonly RoomShot[] = [
  ...ROOM_TABLES.map((t) => ({ name: t.name, open: t.open, subject: t.table, widths: t.name === 'property-keys' ? [1023, 1024, 1175, 1176, 1440] : [1024, 1180, 1280, 1440], pointers: BOTH, reads: tableReads })),
  // My tokens besides on phones and tablets, with touch (1023 must not move)
  { name: 'tokens', open: tokens, subject: ROOM_TABLES[1]!.table, widths: [320, 360, 390, 820, 1023], pointers: ['touch'], reads: tableReads },
  // the global Milestone sources must not move
  { name: 'gmilestones', open: gmilestones, subject: '#main [data-testid="ms-table"]', widths: [1024, 1180], pointers: BOTH, reads: tableReads },
  { name: 'defaults', open: defaults, subject: '#main .defaults', widths: [820, 1023, 1024, 1440], pointers: BOTH, reads: (p) => p.evaluate(readDefaults) },
]

for (const shot of ROOM_SHOTS) {
  for (const width of shot.widths) {
    for (const pointer of shot.pointers) {
      test.describe(`settings-defects @pair lot2 ${shot.name} ${pointer} ${width}`, () => {
        test.use({ viewport: { width, height: 1400 }, hasTouch: pointer === 'touch', isMobile: pointer === 'touch', timezoneId: 'UTC', locale: 'en-US' })

        for (const theme of THEMES) {
          test(`@pair lot2 ${shot.name} ${theme} ${pointer} ${width}`, async ({ page, clean }) => {
            test.skip(!SHOTS, 'shoots only for the evidence pair')
            await shot.open(page, theme)
            const subject = page.locator(shot.subject)
            // centred in the main region, whole on both sides (a tall table kept
            // its last row under the foot with `nearest`; `scrollIntoView`
            // scrolled the DOCUMENT too where the page is taller than the
            // window, and moved the shell), never scrolled sideways: a cut verb
            // stays cut
            await page.evaluate((selector) => {
              const el = document.querySelector(selector)!
              const main = document.getElementById('main')!
              const r = el.getBoundingClientRect()
              const m = main.getBoundingClientRect()
              main.scrollTop += r.top - m.top - Math.max(0, (main.clientHeight - r.height) / 2)
              for (let a: Element | null = el.parentElement; a; a = a.parentElement) a.scrollLeft = 0
              window.scrollTo(0, 0)
            }, shot.subject)
            await page.waitForTimeout(300)
            const reads = await shot.reads(page, subject)
            await record(page, `lot2-${shot.name}-${width}-${pointer}-${theme}.png`, reads)
            clean(`@pair lot2 ${shot.name} ${theme} ${pointer} ${width}`)
          })
        }
      })
    }
  }
}
