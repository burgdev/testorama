/**
 * compare-matrix-contrast (openspec fix-compare-base-row-tint-contrast,
 * task 3.1 — the standing suite's JOURNEY tier, the audit-cells shape).
 *
 * THE CELL: the compare page's matrix mode with the BASE pinned and a
 * target chosen. The base row carries the selected tint
 * `--tor-row-selected` (teal-600 at 20 percent light, the neutral
 * raised-over-text mix dark: outside the muted-on-fill law's fill family
 * by the ruling). Axe's color-contrast rule scans the TINTED ROW's real
 * words in the two placements the tint paints in here — the matrix rail
 * and the open base menu — in both themes.
 *
 * WHAT IS GATED (the spec's delta, its gate scenario):
 *   - the rule fires on NO node of the tinted row;
 *   - the rule READ every real word of the row — the base chip, each
 *     parameter value, the duration — and passed it: a scan that skipped
 *     the row (or a word of it) reds here, never a pass by omission;
 *   - the rule withholds no verdict on the row (no incomplete node).
 * The cell prints what it scanned: the words read, per placement and theme.
 *
 * THE HONEST MUTANT (design 5.4): a LIVE DRIFT of the tint. Its light
 * literal darkened (teal-600 at 40 percent) drops the durations, then the
 * chip, under 4.5:1 and the rule fires. NOT the step-up: the variant
 * labels render on no base row in these two placements today (the rail
 * and the base menu pass no labels-of slot), so dropping the at-rest part
 * `.pvt-row.base .pvt-label` leaves this cell green BY DESIGN — the unit
 * gate (statusContrast.spec.ts, C1 and C3) is where the step-up reds.
 *
 * THE TARGET ROW's WORDS (fix-contrast-sites-3, item 5): the row's differing
 * VALUE — the data mark's ink on its wash over the accent fill — read
 * 4.40:1 light over the rail and 4.42:1 over the base menu (axe 4.37 and
 * 4.40) and reads the PRIMARY tier now, the wash and the radius carrying the
 * mark. The cell, per theme, in both placements: the row's real words (the
 * differing value, the other values, the duration) are read as PASSES by
 * axe's color-contrast — none fired, none withheld, every word read.
 * THE MUTANT (the unit gate names it; this cell reds in the LIGHT theme):
 * the step-up dropped, axe fires on the differing value (about 4.37:1 over
 * the rail).
 *
 * THE TARGET ROW's VERB (fix-contrast-sites-3, item 1): the "Set as base"
 * verb is a muted word under the target row's at-rest fill (the
 * muted-on-fill law's plain case; the scanner misses it through the verb's
 * own `background: none`). The cell, per theme, in the rail and in the open
 * base menu: hidden at rest (no pixel moves there); the row under the
 * pointer (and keyboard-focused) — the verb reads the SECONDARY tier, at
 * least 4.5:1 on the accent fill (about 6.98:1 light and 6.96:1 dark over
 * the rail); the pointer on the verb's OWN box — the PRIMARY tier on its own
 * hover wash over the accent fill (about 11.17:1 light and 6.36:1 dark over
 * the rail). The number is this file's own compositing (the reader below).
 * THE MUTANTS (the unit gate names them; this cell reds on the COLOUR): the
 * at-rest rule dropped, the verb reads the muted tier on the row; the hover
 * twin dropped, the at-rest step outranks the verb's own hover and the box
 * reads the secondary tier (4.10:1 dark over the rail: under AA).
 *
 * THE FIXTURE: self-seeded through the API, idempotent by external ref
 * (the audit-pills shape): a DEDICATED project, never demo (a new run there
 * moves every other journey's seeded surface — helpers.ts). One run of ONE
 * parameterized test, four variants: the table has its columns and its
 * base row. The base is the passed chromium variant, the target the failed
 * firefox one, both found by their parameters whatever order the list
 * answers.
 */
import { test, expect } from './helpers'
import type { Locator, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeNode = AxeResult['violations'][number]['nodes'][number]

const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const RULE = 'color-contrast'
/** the fixture's own project (the first upload auto-creates it) */
const PROJECT = 'cbt-matrix'
const REF = 'cbt-matrix#1'
const FULL_NAME = 'com.cbt.matrix.MatrixTest.login'
/** the rail's container (CompareShell.vue) and the base menu's panel */
const RAIL = '.csh-rail'
const MENU = '.tor-pop'
/** a base row, by placement: the row testid carries the variant's id */
const baseRowIn = (scope: string): string => `${scope} [data-testid^="pvt-row-"].base`
/** the target row, by placement (the row carries the bound `target` class) */
const targetRowIn = (scope: string): string => `${scope} [data-testid^="pvt-row-"].target`

const AA = 4.5

// ── the page's own reader: ONE installer, run on every document ───────────
// (entityIdPrefixOnFill's, trimmed to the pair: every ancestor's background
// colour, then its flat gradient layer, composited root to element in sRGB;
// the ink over the painted surface; WCAG's ratio. A shape it does not know
// FAILS the cell, never a skip.)

interface PageTools {
  pair: (el: Element | null) => { colorRaw: string; ratio: number | null; note: string; chain: string[] }
  tokenColor: (name: string) => string
}

function PAGE_TOOLS(): void {
  const parse = (s: string): number[] | null => {
    if (!s) return null
    let m: RegExpExecArray | null
    if ((m = /^rgba?\(([^)]+)\)$/.exec(s))) {
      const p = m[1]!.split(/[,\s/]+/).filter(Boolean).map(Number)
      return [p[0]!, p[1]!, p[2]!, p.length > 3 ? p[3]! : 1]
    }
    if ((m = /^color\(srgb ([^)]+)\)$/.exec(s))) {
      const p = m[1]!.split(/[\s/]+/).filter(Boolean).map(Number)
      return [p[0]! * 255, p[1]! * 255, p[2]! * 255, p.length > 3 ? p[3]! : 1]
    }
    // Chrome's computed value of a color-mix(in oklab, …): oklab(L a b / alpha)
    if ((m = /^oklab\(\s*([\d.eE+-]+)\s+([\d.eE+-]+)\s+([\d.eE+-]+)\s*(?:\/\s*([\d.eE+-]+))?\)$/.exec(s))) {
      const L = Number(m[1]), a = Number(m[2]), b = Number(m[3]), alpha = m[4] === undefined ? 1 : Number(m[4])
      const l_ = L + 0.3963377774 * a + 0.2158037573 * b
      const m_ = L - 0.1055613458 * a - 0.0638541728 * b
      const s_ = L - 0.0894841775 * a - 1.2914855487 * b
      const l = l_ ** 3, mm = m_ ** 3, ss = s_ ** 3
      const lin = [
        4.0767416621 * l - 3.3077115913 * mm + 0.2309699292 * ss,
        -1.2684380046 * l + 2.6097574011 * mm - 0.3413193965 * ss,
        -0.0041960863 * l - 0.7034186147 * mm + 1.707614701 * ss,
      ]
      const enc = (v: number): number => {
        const x = Math.min(1, Math.max(0, v))
        return 255 * (x <= 0.0031308 ? 12.92 * x : 1.055 * x ** (1 / 2.4) - 0.055)
      }
      return [enc(lin[0]!), enc(lin[1]!), enc(lin[2]!), alpha]
    }
    if (s === 'transparent') return [0, 0, 0, 0]
    return null
  }
  const lum = (c: number[]): number => {
    const f = (v: number): number => {
      const x = v / 255
      return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4
    }
    return 0.2126 * f(c[0]!) + 0.7152 * f(c[1]!) + 0.0722 * f(c[2]!)
  }
  const ratio = (a: number[], b: number[]): number => {
    const la = lum(a), lb = lum(b)
    return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05)
  }
  const over = (top: number[], base: number[]): number[] => [0, 1, 2].map((k) => top[k]! * top[3]! + base[k]! * (1 - top[3]!))
  /** a flat `linear-gradient(c, c)` layer's FIRST stop; null for any other image */
  const flatGradientStop = (image: string): string | null => {
    if (!image.startsWith('linear-gradient(') || !image.endsWith(')')) return null
    const inner = image.slice('linear-gradient('.length, -1)
    let depth = 0
    for (let i = 0; i < inner.length; i++) {
      const ch = inner[i]!
      if (ch === '(') depth++
      else if (ch === ')') depth--
      else if (ch === ',' && depth === 0) return inner.slice(0, i).trim()
    }
    return null
  }
  /** the surface painted UNDER an element: root to element, composited in sRGB over white */
  const painted = (el: Element): number[] | null => {
    const nodes: Element[] = []
    for (let n: Element | null = el; n; n = n.parentElement) nodes.unshift(n)
    let surface: number[] = [255, 255, 255]
    for (const n of nodes) {
      const cs = getComputedStyle(n)
      if (Number(cs.opacity) < 1) return null
      const bg = parse(cs.backgroundColor)
      if (!bg) return null
      surface = over(bg, surface)
      if (cs.backgroundImage && cs.backgroundImage !== 'none') {
        const stop = flatGradientStop(cs.backgroundImage)
        const tint = stop ? parse(stop) : null
        if (!tint) return null
        surface = over(tint, surface)
      }
    }
    return surface
  }
  const pair = (el: Element | null): ReturnType<PageTools['pair']> => {
    if (!el) return { colorRaw: '', ratio: null, note: 'no element', chain: [] }
    const colorRaw = getComputedStyle(el).color
    const ink = parse(colorRaw)
    if (!ink) return { colorRaw, ratio: null, note: `the ink's shape is not read: ${colorRaw}`, chain: [] }
    const under = painted(el)
    if (ink[3] !== 1) return { colorRaw, ratio: null, note: `the ink carries alpha: ${colorRaw}`, chain: [] }
    if (!under) return { colorRaw, ratio: null, note: 'the surface under the element is not read', chain: [] }
    return { colorRaw, ratio: Math.round(ratio(ink, under) * 100) / 100, note: '', chain: [] }
  }
  const tokenColor = (name: string): string => {
    const probe = document.createElement('span')
    probe.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;color:var(${name})`
    document.body.appendChild(probe)
    const color = getComputedStyle(probe).color
    probe.remove()
    return color
  }
  ;(window as unknown as { __cbt: PageTools }).__cbt = { pair, tokenColor }
}

const VARIANTS = [
  { uid: 'cbt-m1-a', status: 'passed', browser: 'chromium', viewport: '1440x900', locale: 'en', ms: 2100 },
  { uid: 'cbt-m1-b', status: 'failed', browser: 'firefox', viewport: '1440x900', locale: 'en', ms: 1900 },
  { uid: 'cbt-m1-c', status: 'broken', browser: 'webkit', viewport: '390x844', locale: 'en', ms: 1700 },
  { uid: 'cbt-m1-d', status: 'passed', browser: 'chromium', viewport: '390x844', locale: 'de', ms: 1500 },
] as const
const BASE = VARIANTS[0]
const TARGET = VARIANTS[1]

interface Fixture {
  run: string
  base: string
  target: string
}

type ResultRow = { id: string; parameters?: { name: string; value: string }[] }

async function api<T>(path: string, init?: RequestInit): Promise<{ ok: boolean; body: T }> {
  const res = await fetch(`${baseURL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  const body = (await res.json().catch(() => null)) as T
  return { ok: res.ok, body }
}

const paramsOf = (v: (typeof VARIANTS)[number]): { name: string; value: string }[] => [
  { name: 'browser', value: v.browser },
  { name: 'viewport', value: v.viewport },
  { name: 'locale', value: v.locale },
]

/** the result id of one variant, by its parameters (whatever order the
 *  list answers) */
const idOf = (rows: ResultRow[] | undefined, v: (typeof VARIANTS)[number]): string | undefined => {
  const want = paramsOf(v)
  return rows?.find((r) => want.every((p) => r.parameters?.some((q) => q.name === p.name && q.value === p.value)))?.id
}

/** THE FIXTURE (idempotent by external ref): the run is created when
 *  absent; a run with no results gets its four variants and its finish (the
 *  first try's half); then the base's and the target's result ids. */
async function fixture(): Promise<Fixture> {
  const runsPath = `/api/v1/projects/${PROJECT}/testruns`
  const runPath = (id: string) => `${runsPath}/${id}`
  const resultsOf = async (id: string): Promise<ResultRow[] | undefined> =>
    (await api<{ data?: ResultRow[] }>(`${runPath(id)}/results?limit=100&fields=parameters`)).body.data
  const run = (await api<{ data?: { id: string; externalRef?: string }[] }>(`${runsPath}?limit=10`)).body.data?.find((r) => r.externalRef === REF)
  let runId = run?.id ?? ''
  if (!runId) {
    const created = await api<{ id?: string; data?: { id: string } }>(runsPath, {
      method: 'POST',
      body: JSON.stringify({ external_ref: REF, title: 'CBT matrix contrast fixture' }),
    })
    expect(created.ok, 'the fixture run creates').toBe(true)
    runId = created.body.data?.id ?? created.body.id ?? ''
    expect(runId, 'the create answers a run id').toBeTruthy()
  }
  let rows = await resultsOf(runId)
  if (!rows?.length) {
    const now = Date.now()
    const variants = VARIANTS.map((v, i) => ({
      uuid: v.uid,
      historyId: `cbt-h-${v.uid}`,
      name: 'cbt/matrix-login',
      fullName: FULL_NAME,
      status: v.status,
      stage: 'finished',
      start: now + i,
      stop: now + i + v.ms,
      parameters: paramsOf(v),
      statusDetails: v.status === 'passed' ? null : { message: 'cbt fixture failure (expected)' },
    }))
    const posted = await api(`${runPath(runId)}/results`, { method: 'POST', body: JSON.stringify(variants) })
    expect(posted.ok, `the fixture's ${variants.length} variants post`).toBe(true)
    const finished = await api(`${runPath(runId)}/finish`, { method: 'POST', body: JSON.stringify({ finish_reason: 'explicit' }) })
    expect(finished.ok, 'the fixture run finishes').toBe(true)
    // polled: the batch's ingest can outlive the POST's answer
    for (let poll = 0; poll < 40 && !idOf(rows, TARGET); poll++) {
      await new Promise((r) => setTimeout(r, 250))
      rows = await resultsOf(runId)
    }
  }
  const base = idOf(rows, BASE)
  const target = idOf(rows, TARGET)
  expect(base, `the base variant's result id (${BASE.browser} ${BASE.viewport} ${BASE.locale})`).toBeTruthy()
  expect(target, `the target variant's result id (${TARGET.browser} ${TARGET.viewport} ${TARGET.locale})`).toBeTruthy()
  expect(rows?.length, 'the fixture run holds its four variants').toBeGreaterThanOrEqual(VARIANTS.length)
  return { run: runId, base: base!, target: target! }
}

/** the tinted row's real words, marked in the DOM for the scan and read
 *  back after it: the base chip, every parameter value, the duration (and
 *  a label, the day one renders in these placements); hidden or empty
 *  nodes are no word. Returns the words in DOM order. */
async function markWords(row: Locator, scope: string): Promise<string[]> {
  return row.evaluate(
    (el, mark) => {
      el.setAttribute('data-cbt-row', mark)
      const texts: string[] = []
      for (const w of el.querySelectorAll<HTMLElement>('.pvt-base, .pvt-c-param .tor-mono, .pvt-c-dur, .pvt-label')) {
        const text = (w.textContent ?? '').trim()
        if (!text || getComputedStyle(w).visibility === 'hidden' || w.getClientRects().length === 0) continue
        w.setAttribute('data-cbt-word', String(texts.length))
        texts.push(text)
      }
      return texts
    },
    scope,
  )
}

async function unmark(row: Locator): Promise<void> {
  await row.evaluate((el) => {
    el.removeAttribute('data-cbt-row')
    for (const w of el.querySelectorAll('[data-cbt-word]')) w.removeAttribute('data-cbt-word')
  })
}

/** one verdict bucket's nodes of the rule, read back to the marked word
 *  they sit on (`word N`), or `no word` when outside every mark */
async function nodesOn(page: Page, results: AxeResult, bucket: 'violations' | 'passes' | 'incomplete'): Promise<string[]> {
  const found: AxeNode[] = []
  for (const r of results[bucket]) if (r.id === RULE) found.push(...r.nodes)
  const out: string[] = []
  for (const n of found) {
    const read = await page.evaluate((target: string[]) => {
      let el: Element | Document | null = document
      for (const part of target) el = el?.querySelector(part) ?? null
      if (!(el instanceof Element)) return null
      const word = el.closest('[data-cbt-word]')
      return `${word ? `word ${word.getAttribute('data-cbt-word')}` : 'no word'} on ${el.tagName.toLowerCase()}${el.getAttribute('class') ? `.${el.getAttribute('class')!.split(/\s+/).join('.')}` : ''}`
    }, n.target as string[])
    out.push(read ?? `unresolved ${n.target.join(' ')}`)
  }
  return out
}

/** THE SCAN: axe's color-contrast over ONE row of the table alone — the
 *  tinted base row, or the target row (fix-contrast-sites-3: whose differing
 *  VALUE, the data mark's ink on its wash over the accent fill, read 4.37:1
 *  in the light theme and now reads the primary tier) */
async function scanRow(page: Page, row: Locator, scope: 'rail' | 'menu', theme: string, which: 'base' | 'target'): Promise<void> {
  const rowName = which === 'base' ? 'the tinted row' : 'the target row'
  const where = `${theme}, the ${scope === 'rail' ? 'matrix rail' : 'open base menu'}`
  const words = await markWords(row, scope)
  // the base row's real words: the chip, at least one value, the duration; the target row's: its values and the duration
  expect(words.length, `${where}: ${rowName} carries its real words`).toBeGreaterThanOrEqual(which === 'base' ? 3 : 2)
  expect(words.some((w) => /^\d+(\.\d+)?(ms|s|m)$/.test(w)), `${where}: a duration among the words (${words.join(' | ')})`).toBe(true)
  if (which === 'target') {
    // the fixture's target differs from its base in ONE parameter (the browser): its value is a word of this row
    const differing = (await row.locator('.pvt-c-param.differs .tor-mono').allTextContents()).map((t) => t.trim())
    expect(differing, `${where}: the target row carries its differing value (the stepped word)`).toContain(TARGET.browser)
  }
  try {
    const results = await new AxeBuilder({ page }).include(`[data-cbt-row="${scope}"]`).withRules([RULE]).analyze()
    // THE GATE: the rule fired on nothing, read every word as a pass, and withheld no verdict
    const fired = await nodesOn(page, results, 'violations')
    expect(fired, `${where}: axe ${RULE} fires on ${rowName} (a word under 4.5:1)`).toEqual([])
    const read = await nodesOn(page, results, 'passes')
    const marks = read.map((l) => /^word (\d+)/.exec(l)?.[1]).filter((m): m is string => m !== undefined)
    expect(marks, `${where}: the rule read every word of ${rowName} (${words.join(' | ')}): ${read.join('; ')}`).toHaveLength(words.length)
    expect(new Set(marks).size, `${where}: one pass per word`).toBe(words.length)
    const withheld = await nodesOn(page, results, 'incomplete')
    expect(withheld, `${where}: axe withheld its ${RULE} verdict on ${rowName}`).toEqual([])
    console.log(`compare-matrix-contrast: ${where}: ${words.length} words read as PASS by ${RULE} on ${rowName} (${words.join(' | ')}); violations 0; incomplete 0`)
  } finally {
    await unmark(row)
  }
}
const scanBaseRow = (page: Page, row: Locator, scope: 'rail' | 'menu', theme: string): Promise<void> => scanRow(page, row, scope, theme, 'base')

for (const theme of ['light', 'dark'] as const) {
  test(`the matrix target row (${theme}): axe color-contrast is green on the target row's real words — its differing value, the other values, the duration — in the rail and in the open base menu`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.addInitScript((t) => {
      try {
        localStorage.setItem('theme', t)
      } catch {
        /* private mode: the emulated scheme stands */
      }
    }, theme)
    const fx = await fixture()

    // THE RAIL: the matrix mode, the base pinned (the result param), the target chosen (the hash)
    await page.goto(`/projects/${PROJECT}/compare/matrix?run=${fx.run}&result=${fx.base}#${fx.target}`)
    const railRow = page.locator(targetRowIn(RAIL))
    await expect(railRow, 'the matrix rail renders its target row').toBeVisible()
    await expect(page.locator(baseRowIn(RAIL)), 'the base is pinned beside it').toBeVisible()
    await expect(page.locator('html'), `${theme}: the theme before the scan`).toHaveAttribute('data-theme', theme)
    await scanRow(page, railRow, 'rail', theme, 'target')

    // THE BASE MENU: the pinned base's popover renders the same table, the same target row
    await page.getByTestId('cmp-base-trigger').click()
    const menuRow = page.locator(targetRowIn(MENU))
    await expect(menuRow, 'the open base menu renders its target row').toBeVisible()
    await expect(page.locator('html'), `${theme}: the theme before the menu's scan`).toHaveAttribute('data-theme', theme)
    await scanRow(page, menuRow, 'menu', theme, 'target')
    await page.keyboard.press('Escape')
    await expect(page.locator(MENU)).toBeHidden()

    clean(`compare matrix target row, ${theme}`)
  })

  test(`the matrix base row on the selected tint (${theme}): axe color-contrast is green on the tinted row's real words, in the rail and in the open base menu`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.addInitScript((t) => {
      try {
        localStorage.setItem('theme', t)
      } catch {
        /* private mode: the emulated scheme stands */
      }
    }, theme)
    const fx = await fixture()

    // THE RAIL: the matrix mode, the base pinned (the result param), the target chosen (the hash)
    await page.goto(`/projects/${PROJECT}/compare/matrix?run=${fx.run}&result=${fx.base}#${fx.target}`)
    const railRow = page.locator(baseRowIn(RAIL))
    await expect(railRow, 'the matrix rail renders its base row').toBeVisible()
    await expect(railRow.getByTestId('pvt-base-mark'), 'the base row carries the base mark').toBeVisible()
    await expect(page.locator(`${RAIL} [data-testid^="pvt-row-"].target`), 'a target is chosen in the rail').toHaveCount(1)
    await expect(page.locator('html'), `${theme}: the theme before the scan`).toHaveAttribute('data-theme', theme)
    await scanBaseRow(page, railRow, 'rail', theme)

    // THE BASE MENU: the pinned base's popover renders the same table, the same base row
    await page.getByTestId('cmp-base-trigger').click()
    const menuRow = page.locator(baseRowIn(MENU))
    await expect(menuRow, 'the open base menu renders its base row').toBeVisible()
    await expect(menuRow.getByTestId('pvt-base-mark'), 'the menu\'s base row carries the base mark').toBeVisible()
    await expect(page.locator('html'), `${theme}: the theme before the menu's scan`).toHaveAttribute('data-theme', theme)
    await scanBaseRow(page, menuRow, 'menu', theme)
    await page.keyboard.press('Escape')
    await expect(page.locator(MENU)).toBeHidden()

    clean(`compare matrix contrast, ${theme}`)
  })
}

/** THE VERB's cell, in one placement: hidden at rest; the row under the
 *  pointer — the secondary tier at AA; the row keyboard-focused — the same;
 *  the verb's own box under the pointer — the primary tier at AA */
async function readVerb(page: Page, scope: string, where: string, theme: string): Promise<void> {
  const row = page.locator(`${scope} [data-testid^="pvt-row-"].target`).first()
  const verb = row.locator('.pvt-setbase')
  await page.mouse.move(2, 2)
  await page.waitForTimeout(300)
  await expect(verb, `${where}: the verb hides at rest (no pixel moves there)`).toBeHidden()
  const read = (label: string) =>
    verb.evaluate((el, l) => {
      const t = (window as unknown as { __cbt: PageTools }).__cbt
      const p = t.pair(el)
      return { label: l, colorRaw: p.colorRaw, ratio: p.ratio, note: p.note, visible: getComputedStyle(el).visibility === 'visible', secondary: t.tokenColor('--color-text-secondary'), primary: t.tokenColor('--color-text-primary') }
    }, label)
  // the pointer onto the row's visible right-hand zone (never its lead cell: the verb sits there; a row wider than its clipping panel has no pixels at its right edge)
  const box = (await row.boundingBox())!
  const y = box.y + box.height / 2
  const x = await row.evaluate((el, [right, yc]) => {
    for (let x = Math.min(right, window.innerWidth) - 8; x > el.getBoundingClientRect().x + 60; x -= 6) {
      const at = document.elementFromPoint(x, yc)
      if (at && el.contains(at)) return x
    }
    return -1
  }, [box.x + box.width, y])
  expect(x, `${where}: a visible point inside the target row`).toBeGreaterThan(0)
  await page.mouse.move(x, y, { steps: 5 })
  await page.waitForTimeout(300)
  const onRow = await read('the row under the pointer')
  console.log(`compare-matrix-contrast: ${theme}, ${where}: the verb ${onRow.label}: ${onRow.colorRaw} ${onRow.ratio}:1 (secondary ${onRow.secondary}; primary ${onRow.primary})`)
  expect(onRow.visible, `${where}: the verb shows on the row under the pointer`).toBe(true)
  expect(onRow.colorRaw, `${where}: the verb reads the SECONDARY tier on the row`).toBe(onRow.secondary)
  expect(onRow.ratio, `${where}: ${onRow.note}`).not.toBeNull()
  expect(onRow.ratio!, `${where}: the verb measures at least 4.5:1 on the accent fill (${onRow.ratio}:1)`).toBeGreaterThanOrEqual(AA)
  await page.mouse.move(2, 2)
  await row.focus()
  await page.waitForTimeout(200)
  const focused = await read('the row keyboard-focused')
  expect(focused.visible, `${where}: the verb shows on the keyboard-focused row`).toBe(true)
  expect(focused.colorRaw, `${where}: the verb reads the SECONDARY tier on the keyboard-focused row`).toBe(focused.secondary)
  expect(focused.ratio!, `${where}: keyboard-focused ${focused.note}`).toBeGreaterThanOrEqual(AA)
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  // the verb's OWN box under the pointer (the pointer reaches it through the
  // row, which shows it): the primary tier on its own hover wash over the
  // accent fill
  await page.mouse.move(x, y, { steps: 4 })
  await expect(verb, `${where}: the verb shows on the row under the pointer`).toBeVisible()
  const vb = (await verb.boundingBox())!
  await page.mouse.move(vb.x + vb.width / 2, vb.y + vb.height / 2, { steps: 4 })
  await page.waitForTimeout(300)
  const onVerb = await read("the verb's own box under the pointer")
  console.log(`compare-matrix-contrast: ${theme}, ${where}: the verb ${onVerb.label}: ${onVerb.colorRaw} ${onVerb.ratio}:1`)
  expect(onVerb.colorRaw, `${where}: the verb reads the PRIMARY tier on its own box`).toBe(onVerb.primary)
  expect(onVerb.ratio, `${where}: ${onVerb.note}`).not.toBeNull()
  expect(onVerb.ratio!, `${where}: the verb's own box measures at least 4.5:1 (${onVerb.ratio}:1)`).toBeGreaterThanOrEqual(AA)
  await page.mouse.move(2, 2)
  await page.waitForTimeout(300)
}

for (const theme of ['light', 'dark'] as const) {
  test(`the target row's "Set as base" verb (${theme}): hidden at rest, the secondary tier on the row under the pointer and on keyboard focus, the primary tier on its own box, each at least 4.5:1 (the compositing)`, async ({ page, clean }) => {
    test.setTimeout(90_000)
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.addInitScript((t) => {
      try {
        localStorage.setItem('theme', t)
      } catch {
        /* private mode: the emulated scheme stands */
      }
    }, theme)
    await page.addInitScript(PAGE_TOOLS)
    const fx = await fixture()
    await page.goto(`/projects/${PROJECT}/compare/matrix?run=${fx.run}&result=${fx.base}#${fx.target}`)
    await expect(page.locator(`${RAIL} [data-testid^="pvt-row-"].target`), 'a target is chosen in the rail').toHaveCount(1)
    await expect(page.locator('html'), `${theme}: the theme before the cell`).toHaveAttribute('data-theme', theme)
    await readVerb(page, RAIL, 'the matrix rail', theme)
    await page.getByTestId('cmp-base-trigger').click()
    await expect(page.locator(`${MENU} [data-testid^="pvt-row-"].target`), 'the open base menu renders the target row').toBeVisible()
    await readVerb(page, MENU, 'the open base menu', theme)
    await page.keyboard.press('Escape')
    await expect(page.locator(MENU)).toBeHidden()
    clean(`compare matrix target row's verb, ${theme}`)
  })
}

// ── fix-compare-shell-contrast (J1): THE HISTORY RAIL's "SET AS BASE" VERB
// AND ROW HOVER (items 1 & 2, design 5).
//
// Dedicated self-seeded project `csc-hist` (three testruns of one testcase:
// oldest = plain, middle = target, latest = base; idempotent by external_ref).
// Both themes (light, dark) at both widths (1440, 390):
//   - target row: `.cmv-setbase` hidden at rest; secondary & >= 4.5:1 on row
//     hover and keyboard focus; primary & >= 4.5:1 on verb box hover; axe
//     color-contrast 0 violations / 0 incomplete across all three states;
//   - plain row: `.cmv-setbase` hidden at rest; on row hover `.cmv-setbase`
//     muted & >= 4.5:1, `.cmv-hist-run` link & >= 4.5:1; on verb box hover
//     `.cmv-setbase` primary & >= 4.5:1; axe 0 violations / 0 incomplete;
//   - base row: on row hover axe 0 violations / 0 incomplete (at 1440
//     `.cmv-hist-run` is read and >= 4.5:1; at 390 `.cmv-hist-run` clips to
//     zero width beside `.cmv-hist-current`).

const HIST_PROJECT = 'csc-hist'
const HIST_RUNS = [
  { ref: 'csc-hist#1', title: 'CSC history run 1 oldest', status: 'passed', ms: 1200, env: 'prod', region: 'eu-west' },
  { ref: 'csc-hist#2', title: 'CSC history run 2 middle', status: 'failed', ms: 1850, env: 'staging', region: 'us-east' },
  { ref: 'csc-hist#3', title: 'CSC history run 3 latest', status: 'passed', ms: 940, env: 'prod', region: 'eu-west' },
] as const

interface HistoryFixture {
  plain: { runId: string; resultId: string }
  target: { runId: string; resultId: string }
  base: { runId: string; resultId: string }
}

async function historyFixture(): Promise<HistoryFixture> {
  const runsPath = `/api/v1/projects/${HIST_PROJECT}/testruns`
  const seeded: { runId: string; resultId: string }[] = []
  for (let i = 0; i < HIST_RUNS.length; i++) {
    const sp = HIST_RUNS[i]!
    const listed = await api<{ data?: { id: string; externalRef?: string }[] }>(`${runsPath}?limit=20`)
    let runId = listed.body?.data?.find((r) => r.externalRef === sp.ref)?.id ?? ''
    if (!runId) {
      const created = await api<{ id?: string; data?: { id: string } }>(runsPath, {
        method: 'POST',
        body: JSON.stringify({
          external_ref: sp.ref,
          title: sp.title,
          properties: { region: sp.region },
        }),
      })
      expect(created.ok, `create history fixture run ${sp.ref}`).toBe(true)
      runId = created.body?.data?.id ?? created.body?.id ?? ''
      expect(runId, `run id for ${sp.ref}`).toBeTruthy()
    }
    const readResults = async (): Promise<{ id: string }[]> =>
      (await api<{ data?: { id: string }[] }>(`${runsPath}/${runId}/results?limit=10`)).body?.data ?? []
    let rows = await readResults()
    if (!rows.length) {
      const now = Date.now() - (HIST_RUNS.length - i) * 3600_000
      const posted = await api(`${runsPath}/${runId}/results`, {
        method: 'POST',
        body: JSON.stringify([
          {
            uuid: `csc-hist-u-${i + 1}`,
            historyId: 'csc-hist-shared-case',
            name: 'Checkout calculates tax',
            fullName: 'com.csc.CheckoutTest.calculatesTax',
            status: sp.status,
            stage: 'finished',
            start: now,
            stop: now + sp.ms,
            labels: [{ name: 'env', value: sp.env }],
            statusDetails: sp.status === 'failed' ? { message: 'expected 19.00 got 18.50' } : null,
          },
        ]),
      })
      expect(posted.ok, `post result for ${sp.ref}`).toBe(true)
      const finished = await api(`${runsPath}/${runId}/finish`, {
        method: 'POST',
        body: JSON.stringify({ finish_reason: 'explicit' }),
      })
      expect(finished.ok, `finish ${sp.ref}`).toBe(true)
      await expect
        .poll(async () => {
          rows = await readResults()
          return rows.length
        }, { timeout: 10_000, intervals: [100, 200, 250] })
        .toBeGreaterThan(0)
    }
    seeded.push({ runId, resultId: rows[0]!.id })
  }
  return { plain: seeded[0]!, target: seeded[1]!, base: seeded[2]! }
}

async function hoverHistoryRow(page: Page, row: Locator, where: string): Promise<{ x: number; y: number }> {
  const box = (await row.boundingBox())!
  expect(box, `${where}: row has a bounding box`).toBeTruthy()
  const y = box.y + box.height / 2
  const x = await row.evaluate((el, [right, yc]) => {
    const left = el.getBoundingClientRect().x
    for (let xx = Math.min(right, window.innerWidth) - 8; xx > left + 4; xx -= 6) {
      const at = document.elementFromPoint(xx, yc)
      if (at && el.contains(at) && !at.closest('.cmv-setbase')) return xx
    }
    return -1
  }, [box.x + box.width, y])
  expect(x, `${where}: a visible non-verb point inside the history row`).toBeGreaterThan(0)
  await page.mouse.move(x, y, { steps: 4 })
  await expect
    .poll(() => row.evaluate((el) => el.matches(':hover')), { message: `${where}: row enters :hover` })
    .toBe(true)
  return { x, y }
}

async function unhoverHistoryRow(page: Page, row: Locator, where: string): Promise<void> {
  await page.mouse.move(2, 2)
  await expect
    .poll(() => row.evaluate((el) => el.matches(':hover')), { message: `${where}: row leaves :hover` })
    .toBe(false)
}

async function readHistoryNode(node: Locator): Promise<{
  colorRaw: string
  ratio: number | null
  note: string
  visible: boolean
  muted: string
  secondary: string
  primary: string
  link: string
}> {
  return node.evaluate((el) => {
    const t = (window as unknown as { __cbt: PageTools }).__cbt
    const p = t.pair(el)
    return {
      colorRaw: p.colorRaw,
      ratio: p.ratio,
      note: p.note,
      visible: getComputedStyle(el).visibility === 'visible',
      muted: t.tokenColor('--color-text-muted'),
      secondary: t.tokenColor('--color-text-secondary'),
      primary: t.tokenColor('--color-text-primary'),
      link: t.tokenColor('--color-link-text'),
    }
  })
}

async function axeHistoryRow(
  page: Page,
  rowTestId: string,
  where: string,
  mustPassSelectors: readonly string[],
): Promise<void> {
  const results = await new AxeBuilder({ page })
    .include(`[data-testid="${rowTestId}"]`)
    .withRules([RULE])
    .analyze()
  const fmt = (bucket: 'violations' | 'passes' | 'incomplete'): string[] =>
    results[bucket]
      .filter((r) => r.id === RULE)
      .flatMap((r) =>
        r.nodes.map((n) => {
          const data = n.any?.[0]?.data as { contrastRatio?: number } | undefined
          return `${n.target.join(' ')}${data?.contrastRatio !== undefined ? ` (${data.contrastRatio}:1)` : ''}`
        }),
      )
  const violations = fmt('violations')
  const incomplete = fmt('incomplete')
  const passes = fmt('passes')
  expect(violations, `${where}: axe ${RULE} violations`).toEqual([])
  expect(incomplete, `${where}: axe ${RULE} incomplete`).toEqual([])
  expect(passes.length, `${where}: axe ${RULE} read visible words on row`).toBeGreaterThan(0)
  for (const sel of mustPassSelectors) {
    expect(
      passes.some((p) => p.includes(sel)),
      `${where}: axe ${RULE} passes include ${sel} (got: ${passes.join('; ')})`,
    ).toBe(true)
  }
}

for (const width of [1440, 390] as const) {
  for (const theme of ['light', 'dark'] as const) {
    test(`the history rail's Set-as-base verb and row hover (${theme}, ${width}px): target verb steps secondary/primary, plain & base rows ride row-hover with axe 0 violations`, async ({ page, clean }) => {
      test.setTimeout(90_000)
      await page.setViewportSize({ width, height: width === 390 ? 844 : 900 })
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await page.addInitScript((t) => {
        try {
          localStorage.setItem('theme', t)
        } catch {
          /* private mode: emulated scheme stands */
        }
      }, theme)
      await page.addInitScript(PAGE_TOOLS)

      const fx = await historyFixture()
      await page.goto(`/projects/${HIST_PROJECT}/compare/history?run=${fx.base.runId}&result=${fx.base.resultId}#${fx.target.resultId}`)

      const plainTid = `crv-hist-${fx.plain.resultId}`
      const targetTid = `crv-hist-${fx.target.resultId}`
      const baseTid = `crv-hist-${fx.base.resultId}`
      const plainRow = page.getByTestId(plainTid)
      const targetRow = page.getByTestId(targetTid)
      const baseRow = page.getByTestId(baseTid)

      await expect(plainRow, `${theme} ${width}: plain row visible`).toBeVisible()
      await expect(page.locator(`${RAIL} [data-testid="${targetTid}"].target`), `${theme} ${width}: target row active`).toBeVisible()
      await expect(page.locator(`${RAIL} [data-testid="${baseTid}"].base`), `${theme} ${width}: base row active`).toBeVisible()
      await expect(page.locator('html'), `${theme} ${width}: theme active`).toHaveAttribute('data-theme', theme)

      const ctx = `${theme} ${width}px`
      const targetVerb = targetRow.locator('.cmv-setbase')
      const plainVerb = plainRow.locator('.cmv-setbase')

      // 1. Target row: hidden at rest
      await page.mouse.move(2, 2)
      await expect(targetVerb, `${ctx} target at rest: .cmv-setbase hidden`).toBeHidden()
      await expect(plainVerb, `${ctx} plain at rest: .cmv-setbase hidden`).toBeHidden()

      // 2. Target row hovered: .cmv-setbase secondary & >= 4.5:1, axe 0 violations/0 incomplete
      const ptTarget = await hoverHistoryRow(page, targetRow, `${ctx} target row hover`)
      await expect(targetVerb, `${ctx} target row hover: .cmv-setbase visible`).toBeVisible()
      const tHover = await readHistoryNode(targetVerb)
      console.log(`compare-history-contrast: ${ctx} target row hover .cmv-setbase: ${tHover.colorRaw} ${tHover.ratio}:1`)
      expect(tHover.visible, `${ctx} target row hover: visible`).toBe(true)
      expect(tHover.colorRaw, `${ctx} target row hover: secondary tier`).toBe(tHover.secondary)
      expect(tHover.ratio, `${ctx} target row hover: ${tHover.note}`).not.toBeNull()
      expect(tHover.ratio!, `${ctx} target row hover >= AA`).toBeGreaterThanOrEqual(AA)
      await axeHistoryRow(page, targetTid, `${ctx} target row hover`, ['.cmv-setbase'])

      // 3. Target row keyboard-focused: .cmv-setbase secondary & >= 4.5:1, axe 0 violations/0 incomplete
      await unhoverHistoryRow(page, targetRow, `${ctx} before target focus`)
      await expect(targetVerb, `${ctx} target unhovered: hidden`).toBeHidden()
      await targetRow.focus()
      await expect(targetVerb, `${ctx} target row focus: .cmv-setbase visible`).toBeVisible()
      const tFocus = await readHistoryNode(targetVerb)
      console.log(`compare-history-contrast: ${ctx} target row focus .cmv-setbase: ${tFocus.colorRaw} ${tFocus.ratio}:1`)
      expect(tFocus.colorRaw, `${ctx} target row focus: secondary tier`).toBe(tFocus.secondary)
      expect(tFocus.ratio, `${ctx} target row focus: ${tFocus.note}`).not.toBeNull()
      expect(tFocus.ratio!, `${ctx} target row focus >= AA`).toBeGreaterThanOrEqual(AA)
      await axeHistoryRow(page, targetTid, `${ctx} target row focus`, ['.cmv-setbase'])
      await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
      await expect(targetVerb, `${ctx} target blurred: hidden`).toBeHidden()

      // 4. Target row verb box hovered: .cmv-setbase primary & >= 4.5:1 (kills one-rule trap), axe 0 violations/0 incomplete
      await page.mouse.move(ptTarget.x, ptTarget.y, { steps: 4 })
      await expect(targetVerb, `${ctx} target verb hover setup: visible`).toBeVisible()
      const tb = (await targetVerb.boundingBox())!
      await page.mouse.move(tb.x + tb.width / 2, tb.y + tb.height / 2, { steps: 4 })
      await expect
        .poll(() => targetVerb.evaluate((el) => el.matches(':hover')), { message: `${ctx} target .cmv-setbase enters :hover` })
        .toBe(true)
      const tVerb = await readHistoryNode(targetVerb)
      console.log(`compare-history-contrast: ${ctx} target verb hover .cmv-setbase: ${tVerb.colorRaw} ${tVerb.ratio}:1`)
      expect(tVerb.colorRaw, `${ctx} target verb hover: primary tier`).toBe(tVerb.primary)
      expect(tVerb.ratio, `${ctx} target verb hover: ${tVerb.note}`).not.toBeNull()
      expect(tVerb.ratio!, `${ctx} target verb hover >= AA`).toBeGreaterThanOrEqual(AA)
      await axeHistoryRow(page, targetTid, `${ctx} target verb hover`, ['.cmv-setbase'])

      // 5. Plain row hovered: .cmv-setbase muted & >= 4.5:1, .cmv-hist-run >= 4.5:1, axe 0 violations/0 incomplete
      await hoverHistoryRow(page, plainRow, `${ctx} plain row hover`)
      await expect(plainVerb, `${ctx} plain row hover: .cmv-setbase visible`).toBeVisible()
      const pHover = await readHistoryNode(plainVerb)
      const pLink = await readHistoryNode(plainRow.locator('.cmv-hist-run'))
      console.log(`compare-history-contrast: ${ctx} plain row hover: .cmv-setbase ${pHover.ratio}:1, .cmv-hist-run ${pLink.ratio}:1`)
      expect(pHover.colorRaw, `${ctx} plain row hover: muted tier`).toBe(pHover.muted)
      expect(pHover.ratio, `${ctx} plain row hover .cmv-setbase: ${pHover.note}`).not.toBeNull()
      expect(pHover.ratio!, `${ctx} plain row hover .cmv-setbase >= AA`).toBeGreaterThanOrEqual(AA)
      expect(pLink.colorRaw, `${ctx} plain row hover: link tier`).toBe(pLink.link)
      expect(pLink.ratio, `${ctx} plain row hover .cmv-hist-run: ${pLink.note}`).not.toBeNull()
      expect(pLink.ratio!, `${ctx} plain row hover .cmv-hist-run >= AA`).toBeGreaterThanOrEqual(AA)
      await axeHistoryRow(page, plainTid, `${ctx} plain row hover`, ['.cmv-setbase', '.cmv-hist-run'])

      // 6. Plain row verb box hovered: .cmv-setbase primary & >= 4.5:1, axe 0 violations/0 incomplete
      const pb = (await plainVerb.boundingBox())!
      await page.mouse.move(pb.x + pb.width / 2, pb.y + pb.height / 2, { steps: 4 })
      await expect
        .poll(() => plainVerb.evaluate((el) => el.matches(':hover')), { message: `${ctx} plain .cmv-setbase enters :hover` })
        .toBe(true)
      const pVerb = await readHistoryNode(plainVerb)
      console.log(`compare-history-contrast: ${ctx} plain verb hover .cmv-setbase: ${pVerb.colorRaw} ${pVerb.ratio}:1`)
      expect(pVerb.colorRaw, `${ctx} plain verb hover: primary tier`).toBe(pVerb.primary)
      expect(pVerb.ratio, `${ctx} plain verb hover: ${pVerb.note}`).not.toBeNull()
      expect(pVerb.ratio!, `${ctx} plain verb hover >= AA`).toBeGreaterThanOrEqual(AA)
      await axeHistoryRow(page, plainTid, `${ctx} plain verb hover`, ['.cmv-setbase'])

      // 7. Base row hovered: axe 0 violations/0 incomplete (1440 reads .cmv-hist-run; at 390 it clips beside .cmv-hist-current)
      await hoverHistoryRow(page, baseRow, `${ctx} base row hover`)
      if (width === 1440) {
        const bLink = await readHistoryNode(baseRow.locator('.cmv-hist-run'))
        console.log(`compare-history-contrast: ${ctx} base row hover .cmv-hist-run: ${bLink.ratio}:1`)
        expect(bLink.colorRaw, `${ctx} base row hover: link tier`).toBe(bLink.link)
        expect(bLink.ratio, `${ctx} base row hover .cmv-hist-run: ${bLink.note}`).not.toBeNull()
        expect(bLink.ratio!, `${ctx} base row hover .cmv-hist-run >= AA`).toBeGreaterThanOrEqual(AA)
        await axeHistoryRow(page, baseTid, `${ctx} base row hover`, ['.cmv-hist-run'])
      } else {
        await axeHistoryRow(page, baseTid, `${ctx} base row hover`, ['.cmv-basemark', '.cmv-hist-current'])
      }

      await unhoverHistoryRow(page, baseRow, `${ctx} teardown`)
      clean(`compare history contrast, ${ctx}`)
    })
  }
}
