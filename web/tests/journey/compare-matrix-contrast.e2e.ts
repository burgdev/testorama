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

/** THE SCAN: axe's color-contrast over the tinted row alone */
async function scanBaseRow(page: Page, row: Locator, scope: 'rail' | 'menu', theme: string): Promise<void> {
  const where = `${theme}, the ${scope === 'rail' ? 'matrix rail' : 'open base menu'}`
  const words = await markWords(row, scope)
  // the row's real words: the chip, at least one value, the duration
  expect(words.length, `${where}: the tinted row carries its real words`).toBeGreaterThanOrEqual(3)
  expect(words.some((w) => /^\d+(\.\d+)?(ms|s|m)$/.test(w)), `${where}: a duration among the words (${words.join(' | ')})`).toBe(true)
  try {
    const results = await new AxeBuilder({ page }).include(`[data-cbt-row="${scope}"]`).withRules([RULE]).analyze()
    // THE GATE: the rule fired on nothing, read every word as a pass, and withheld no verdict
    const fired = await nodesOn(page, results, 'violations')
    expect(fired, `${where}: axe ${RULE} fires on the tinted row (a word under 4.5:1)`).toEqual([])
    const read = await nodesOn(page, results, 'passes')
    const marks = read.map((l) => /^word (\d+)/.exec(l)?.[1]).filter((m): m is string => m !== undefined)
    expect(marks, `${where}: the rule read every word of the tinted row (${words.join(' | ')}): ${read.join('; ')}`).toHaveLength(words.length)
    expect(new Set(marks).size, `${where}: one pass per word`).toBe(words.length)
    const withheld = await nodesOn(page, results, 'incomplete')
    expect(withheld, `${where}: axe withheld its ${RULE} verdict on the tinted row`).toEqual([])
    console.log(`compare-matrix-contrast: ${where}: ${words.length} words read as PASS by ${RULE} (${words.join(' | ')}); violations 0; incomplete 0`)
  } finally {
    await unmark(row)
  }
}

for (const theme of ['light', 'dark'] as const) {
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

    await clean(`compare matrix contrast, ${theme}`)
  })
}
