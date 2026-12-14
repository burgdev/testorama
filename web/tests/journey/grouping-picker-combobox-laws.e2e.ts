/**
 * grouping-picker-combobox-laws (openspec fix-grouping-picker-combobox-laws,
 * design 4: pins 1 to 7 and 9; tasks 1.1, 1.3, 4.1 to 4.8 and 6.7): the
 * GROUPING picker's four combobox laws, read on the BUILT tree against the
 * lane's own server.
 *
 * THE SEARCH NAMES ITS CURSOR (pin 3): while the cursor rests on a row the
 * search's `aria-activedescendant` is the id of the one option reading
 * `aria-selected="true"`, and the arrows and the pointer's hover move the two
 * together; with the cursor nowhere the attribute is ABSENT (a reference to
 * nothing reds axe's `aria-valid-attr-value`, critical). THE CURSOR BELONGS TO
 * A ROW AND A SEARCH RESTS IT ON NO NONE ROW (pins 1, 2, 4): "No grouping" is
 * the cursor's HOME at rest; while a search is typed, every change of the
 * matched rows rests the cursor on its field row while that row is still
 * matched, at its new place, and else on the FIRST field row matched; with no
 * field row matched it rests nowhere and Enter is quiet; the search cleared
 * rests it on its row where the shown group lists it, else on home.
 * `aria-selected` IS THE CURSOR's (pin 6). THE PICKER SPEAKS (pin 5): "No
 * matching field." and "<group label>, <n> fields" through the polite
 * `#tor-live`, its node replaced at each word.
 *
 * THE WORLD is the spec lane's (design, THE MEASURE), stated as this file's
 * own preconditions (journey-battery "A journey states its own preconditions"):
 * the lane's own server on its private port, the demo seed and the journey
 * seed (the registries' rows, read through the public API and from the nav
 * rows' counts), Test runs, the add-level picker opened by KEYBOARD (the add
 * trigger focused, Enter), a chip's picker alike. The registries land AFTER
 * open: every open waits for the nav rows' counts (stable facts, hazard 8),
 * never a fixed sleep.
 *
 * EVERY ROW AND EVERY MATCH IS A FACT READ FROM THE PAGE before a cell acts
 * (design 4, hazard 3): the cursor's row (its name, its key, its id), the rows
 * a search lists and their order, the first field row matched. The reads
 * compare the descendant's VALUE with the selected option's id (a relation,
 * hazard 7), never a literal index. The searches are typed a letter at a time
 * and cleared a letter at a time (hazard 2). After any pointer step the mouse
 * is parked in a corner before a keyboard cell (hazard 4). Each read of
 * `#tor-live` follows its own action and compares the exact string (hazard 5).
 * A pick and an Escape are read after the exit fade (hazard 6).
 *
 * ON THE TIP (task 1.1), RED: after "ver" the selected option is "No grouping"
 * and Enter applies no grouping; at `verdict › env` "life" and Enter lose both
 * levels ("Group by: None"); the first chip's picker removes its level ("Group
 * by: env"); the search names no active descendant; the cursor keeps its
 * position under a search; Enter on a search matching nothing closes the
 * picker (and removes the grouping where one is set); `#tor-live` stays empty
 * through every state. GREEN on the tip and staying green (the guards): the
 * picked row's fill beside the cursor's `aria-selected` (pin 6), the home at
 * open and on a group switch, the engine's focus return after a pick, Escape
 * closing the picker whole.
 *
 * THE PAIRS (pin 9): GPL_PAIRS_DIR=<dir> keeps each cell's card shots (the
 * list at rest, after "ver", the nowhere state) for the BEFORE (the tip's
 * build) and the AFTER (this change's): the cursor's fill is the one
 * difference.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const PROJECT = 'demo'
/** the add-level picker's testid prefix (TorGroupLevels' `${testid}-add`) and a chip's */
const ADD = 'group-by-add'
const CHIP = 'group-by-0'
const PANEL = '.tor-pop'
/** a search no field's key or name holds a letter of (the Run group's three built-ins and the registries alike) */
const NO_MATCH = 'zzzz'
const AXE_IMPACTS = ['minor', 'moderate', 'serious', 'critical']
const SIZES = [
  { width: 1440, height: 900, touch: false },
  { width: 390, height: 844, touch: true },
] as const
const PAIRS = process.env.GPL_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })

// ── the world, read through the public API (this file's own preconditions) ──

/** the registries as the picker classifies them: the nav rows' counts at rest */
const WORLD = { build: 0, executor: 0, env: 0, label: 0 }
/** the registry nav rows after the Run group, in the picker's order, as `[key, count]` */
const registryRows = (): [string, number][] => [['build', WORLD.build], ['executor', WORLD.executor], ['env', WORLD.env], ['label', WORLD.label]]
type LabelKind = { kind: string; hidden?: boolean }
type PropKey = { key: string; hidden?: boolean }

test.beforeAll(async ({ request }) => {
  const labels = (await (await request.get(`/api/v1/projects/${PROJECT}/settings/label-kinds`)).json()) as { data: LabelKind[] }
  const props = (await (await request.get(`/api/v1/projects/${PROJECT}/property-keys`)).json()) as { data: PropKey[] }
  WORLD.label = labels.data.filter((k) => !k.hidden).length
  const keys = props.data.filter((k) => !k.hidden).map((k) => k.key)
  WORLD.build = keys.filter((k) => k.startsWith('build.')).length
  WORLD.executor = keys.filter((k) => k.startsWith('executor.')).length
  WORLD.env = keys.filter((k) => !k.includes('.')).length
  console.log(`world: ${JSON.stringify(WORLD)}`)
})

// ── the reads ─────────────────────────────────────────────────────────────

type RowFact = {
  id: string
  testid: string
  /** the dimension's key (`build.name`), '' on the none row */
  key: string
  name: string
  section: string
  none: boolean
  selected: boolean
  /** the cursor's fill (`.active`) */
  active: boolean
  /** the pick's fill (`.picked`) */
  picked: boolean
}
type NavFact = { key: string; label: string; count: number; current: boolean }
type Facts = {
  open: boolean
  search: { value: string; ad: string | null; expanded: string | null; controls: string | null; focused: boolean } | null
  rows: RowFact[]
  /** the descendant's reference resolves to the selected option (a relation read in the page) */
  adResolvesToSelected: boolean
  note: string | null
  listRole: string | null
  live: { text: string; role: string | null; ariaLive: string | null; marked: boolean } | null
  nav: NavFact[]
  /** the level control: the chips' names (the anatomy's copy law), the None chip at zero levels */
  control: { none: boolean; chips: string[]; label: string | null }
  groupBy: string | null
  focus: string
}

/** the picker's state as facts, by testid and role (`tid`: the add picker's or a chip's prefix) */
async function readFacts(page: Page, tid: string = ADD): Promise<Facts> {
  return page.evaluate((tid: string) => {
    const text = (e: Element | null): string => (e?.textContent ?? '').replace(/\s+/g, ' ').trim()
    const pop = document.querySelector<HTMLElement>(`[data-testid="${tid}-popover"]`)
    const s = document.querySelector<HTMLInputElement>(`[data-testid="${tid}-search"]`)
    const rows: RowFact[] = []
    let section = ''
    const fieldPrefix = `${tid}-field-`
    for (const li of Array.from(document.querySelectorAll<HTMLElement>('#tgp-list > li'))) {
      if (li.classList.contains('tgp-sec')) section = text(li.querySelector('.tgp-sechead'))
      const b = li.querySelector<HTMLElement>('[role="option"]')
      if (!b) continue
      const testid = b.dataset.testid ?? ''
      rows.push({
        id: b.id,
        testid,
        key: testid.startsWith(fieldPrefix) ? testid.slice(fieldPrefix.length) : '',
        name: text(b.querySelector('.tgp-name')),
        section,
        none: testid === fieldPrefix,
        selected: b.getAttribute('aria-selected') === 'true',
        active: b.classList.contains('active'),
        picked: b.classList.contains('picked'),
      })
    }
    const navPrefix = `${tid}-nav-`
    const nav: NavFact[] = []
    for (const n of Array.from(document.querySelectorAll<HTMLElement>(`[data-testid^="${navPrefix}"]`))) {
      nav.push({
        key: (n.dataset.testid ?? '').slice(navPrefix.length),
        label: text(n.querySelector('.tgp-navlabel')),
        count: Number(text(n.querySelector('.tgp-navcount')) || '0'),
        current: n.getAttribute('aria-current') === 'true',
      })
    }
    const ad = s?.getAttribute('aria-activedescendant') ?? null
    const liveEl = document.querySelector<HTMLElement>('#tor-live')
    const a = document.activeElement as HTMLElement | null
    const u = new URL(location.href)
    return {
      open: !!pop,
      search: s
        ? { value: s.value, ad, expanded: s.getAttribute('aria-expanded'), controls: s.getAttribute('aria-controls'), focused: document.activeElement === s }
        : null,
      rows,
      adResolvesToSelected: !!ad && document.getElementById(ad)?.getAttribute('aria-selected') === 'true' && !!pop?.contains(document.getElementById(ad)),
      note: pop ? (pop.querySelector('.tgp-note') ? text(pop.querySelector('.tgp-note')) : null) : null,
      listRole: document.getElementById('tgp-list')?.getAttribute('role') ?? null,
      live: liveEl
        ? { text: liveEl.textContent ?? '', role: liveEl.getAttribute('role'), ariaLive: liveEl.getAttribute('aria-live'), marked: liveEl.firstElementChild?.hasAttribute('data-gpl-mark') ?? false }
        : null,
      nav,
      control: {
        none: !!document.querySelector('[data-testid="group-levels-none"]'),
        chips: Array.from(document.querySelectorAll('[data-testid^="group-by-chip-"] .tgl-pick-text')).map(text),
        label: document.querySelector('[data-testid="group-by"]')?.getAttribute('aria-label') ?? null,
      },
      groupBy: u.searchParams.get('group_by'),
      focus: a ? ((a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? a.tagName.toLowerCase()) : '',
    }
  }, tid)
}

const selectedOf = (p: Facts): RowFact[] => p.rows.filter((r) => r.selected)
const noneRowOf = (p: Facts): RowFact | undefined => p.rows.find((r) => r.none)
/** the FIRST field row matched: the first option after the none row (a fact of the list) */
const firstFieldOf = (p: Facts): RowFact | undefined => p.rows.find((r) => !r.none)
const desc = (p: Facts): string =>
  `rows [${p.rows.map((r) => `${r.none ? '∅' : r.key}${r.selected ? '*' : ''}${r.picked ? '+' : ''}`).join(' ')}] ad ${JSON.stringify(p.search?.ad)} selected ${JSON.stringify(selectedOf(p).map((r) => r.key))} search ${JSON.stringify(p.search?.value)} live ${JSON.stringify(p.live?.text)} focus ${p.focus}`
/** the control's reading: the chips' names joined by " › ", or "None" at zero levels (the anatomy's copy law) */
const controlReads = (p: Facts): string => (p.control.chips.length ? p.control.chips.join(' › ') : 'None')

/** the cursor rests NOWHERE (design 3.3): no option selected, the search naming nothing */
function expectNowhere(p: Facts, msg: string): void {
  expect.soft(selectedOf(p).map((r) => r.key), `${msg}: no option reads aria-selected="true" (on the tip the none row stays selected under a search that matches nothing)`).toEqual([])
  expect.soft(p.search?.ad, `${msg}: the search carries no aria-activedescendant (left on with the cursor nowhere, it reds axe's aria-valid-attr-value critical)`).toBeNull()
  expect.soft(p.adResolvesToSelected, `${msg}: nothing is named`).toBe(false)
  expect.soft(p.search?.expanded, `${msg}: the search still reads expanded (the listbox stands with its none row)`).toBe('true')
}

/** the cursor rests on `row`: the listbox's ONE `aria-selected` option, the search naming THAT option
 *  (the descendant's VALUE equals its id: a relation, hazard 7), the cursor's fill on the same row */
function expectCursorOn(p: Facts, row: RowFact | undefined, msg: string, reds: string): void {
  expect(row, `${msg}: the row is listed (${desc(p)})`).toBeTruthy()
  const sel = selectedOf(p)
  expect.soft(sel.length, `${msg}: exactly one option reads aria-selected="true" (${desc(p)})`).toBe(1)
  expect.soft(sel[0]?.testid, `${msg}: the selected option is "${row?.name}" (${reds}; ${desc(p)})`).toBe(row?.testid)
  expect.soft(p.search?.ad, `${msg}: the search names it (aria-activedescendant = the SELECTED option's id, wherever the refilter moved the row: the ids are by index; the binding dropped, or bound to one row, reds here)`).toBe(sel[0]?.id ?? null)
  expect.soft(p.adResolvesToSelected, `${msg}: the descendant's reference resolves to the selected option`).toBe(true)
  expect.soft(sel[0]?.active, `${msg}: the cursor's fill sits on the same row`).toBe(true)
  expect.soft(p.search?.expanded, `${msg}: the search reads expanded`).toBe('true')
}

/** the cursor's row alone (the guards: green on the tip and after): the listbox's ONE selected option is `row`, its fill on it */
function expectSelectedIs(p: Facts, row: RowFact | undefined, msg: string): void {
  expect(row, `${msg}: the row is listed (${desc(p)})`).toBeTruthy()
  const sel = selectedOf(p)
  expect.soft(sel.length, `${msg}: exactly one option reads aria-selected="true" (${desc(p)})`).toBe(1)
  expect.soft(sel[0]?.testid, `${msg}: the selected option is "${row?.name}" (${desc(p)})`).toBe(row?.testid)
  expect.soft(sel[0]?.active, `${msg}: the cursor's fill sits on the same row`).toBe(true)
}

/** the pick's result, read after the exit fade: the panel gone, the control's reading, the URL */
async function enterPick(page: Page, cell: string): Promise<{ facts: Facts }> {
  await page.keyboard.press('Enter')
  await expect(page.locator(PANEL), `${cell}: Enter on a row under the cursor closes the picker (after the exit fade)`).toHaveCount(0, { timeout: 4_000 })
  return { facts: await readFacts(page) }
}

/** Enter's URL, waited as a fact (the host writes it after the emit): the value once it has moved
 *  off `before`, else what stands when the wait runs out (never a throw: the cell's soft read reds) */
async function groupByAfter(page: Page, before: string | null): Promise<string | null> {
  await page.waitForURL((u) => u.searchParams.get('group_by') !== before, { timeout: 4_000 }).then(() => undefined, () => undefined)
  return new URL(page.url()).searchParams.get('group_by')
}

/** one animation frame: Vue's flush and the landings' tick are done by then */
async function frame(page: Page): Promise<void> {
  await page.evaluate(() => new Promise<void>((resolve) => requestAnimationFrame(() => resolve())))
}

// ── the world: the page, the opens ────────────────────────────────────────

async function gotoList(page: Page, query = ''): Promise<void> {
  await page.goto(`/projects/${PROJECT}/testruns${query}`)
  await appReady(page)
  await expect(page.getByTestId(ADD).first(), 'the Test runs list carries the grouping control').toBeVisible()
}

/** the registries land after open (hazard 8): wait for the nav rows' counts, facts of the seed read through the API */
async function worldLanded(page: Page, tid: string): Promise<void> {
  const nav = (key: string) => page.getByTestId(`${tid}-nav-${key}`)
  await expect(nav('run').locator('.tgp-navcount'), 'the Run group lists its three built-ins').toHaveText('3')
  for (const [key, n] of registryRows()) {
    // a registry with no field builds no group and no nav row
    if (n === 0) continue
    await expect(nav(key), `the registry's "${key}" nav row (the seed's registries)`).toBeVisible()
    await expect(nav(key).locator('.tgp-navcount'), `the "${key}" nav row's count equals the registry's`).toHaveText(String(n))
  }
  // the gallery's built-ins come with the registries (the add picker alone)
  if (tid === ADD) await expect(page.getByTestId(`${tid}-builtin-by-verdict`), 'the gallery shows its built-ins').toBeVisible()
}

async function openAdd(page: Page): Promise<void> {
  await page.getByTestId(ADD).first().focus()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId(`${ADD}-search`)).toBeVisible()
  await expect(page.getByTestId(`${ADD}-search`), 'the open lands focus on the search').toBeFocused()
  await worldLanded(page, ADD)
  await frame(page)
}

/** the add-level picker, opened by KEYBOARD on the Test runs list */
async function openByKeyboard(page: Page, query = ''): Promise<void> {
  await gotoList(page, query)
  await openAdd(page)
}

/** a chip's picker (replace mode), opened by KEYBOARD on its pick button */
async function openChip(page: Page, query: string): Promise<void> {
  await gotoList(page, query)
  await expect(page.getByTestId(CHIP), 'the first chip stands').toBeVisible()
  await page.getByTestId(CHIP).first().focus()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId(`${CHIP}-search`)).toBeVisible()
  await expect(page.getByTestId(`${CHIP}-search`), 'the open lands focus on the chip picker\'s search').toBeFocused()
  await worldLanded(page, CHIP)
  await frame(page)
}

/** type a search ONE LETTER AT A TIME (hazard 2), reading after each letter (`tid`: the picker read) */
async function typeLetters(page: Page, text: string, after?: (typed: string, p: Facts) => Promise<void>, tid: string = ADD): Promise<void> {
  let typed = ''
  for (const ch of text) {
    await page.keyboard.type(ch)
    typed += ch
    await frame(page)
    await after?.(typed, await readFacts(page, tid))
  }
}

/** clear a search ONE LETTER AT A TIME, reading after each Backspace */
async function clearLetters(page: Page, value: string, after?: (typed: string, p: Facts) => Promise<void>, tid: string = ADD): Promise<void> {
  let typed = value
  for (let i = 0; i < value.length; i++) {
    await page.keyboard.press('Backspace')
    typed = typed.slice(0, -1)
    await frame(page)
    await after?.(typed, await readFacts(page, tid))
  }
}

/** put the cursor on the list's row `index` by the arrows alone, from home at open; the row is read as a fact */
async function cursorTo(page: Page, index: number, cell: string): Promise<RowFact> {
  const at = await readFacts(page)
  expect(selectedOf(at)[0]?.none, `${cell}: the cursor rests on the none row at open (home)`).toBe(true)
  for (let i = 0; i < index; i++) await page.keyboard.press('ArrowDown')
  await frame(page)
  const p = await readFacts(page)
  const row = p.rows[index]
  expect(row, `${cell}: the list's row ${index} exists (${desc(p)})`).toBeTruthy()
  const sel = selectedOf(p)
  expect(sel.length, `${cell}: ${index} arrows rest the cursor on one option (${desc(p)})`).toBe(1)
  expect(sel[0]?.testid, `${cell}: ${index} arrows from home rest the cursor on the list's row ${index} (its text read: "${row?.name}")`).toBe(row?.testid)
  return row
}

/** mark the region's node: the next word must replace it (announce's law) */
async function markLive(page: Page): Promise<void> {
  await page.evaluate(() => {
    const first = document.querySelector('#tor-live')?.firstElementChild
    if (first) first.setAttribute('data-gpl-mark', '1')
  })
}

/** the shown group's label and its nav row's count, read as facts */
async function shownNav(page: Page, tid: string = ADD): Promise<NavFact | undefined> {
  const p = await readFacts(page, tid)
  return p.nav.find((n) => n.current)
}

/** the panel's scan: axe over the picker's popover at every impact level; any violation reds the
 *  cell (the tip measured zero violations over the panel in every cell and state) */
type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeFinding = AxeResult['violations'][number]
const axeLine = (v: AxeFinding): string =>
  `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`

async function scanPanel(page: Page, theme: string, tid: string, cell: string): Promise<void> {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(`[data-testid="${tid}-popover"]`).analyze()
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) {
    for (const v of bucket) ran.add(v.id)
  }
  const meta = await page.evaluate(
    () => ((window as unknown as { axe?: { _audit?: { rules: { id: string; impact?: string | null }[] } } }).axe?._audit?.rules ?? []).map((r) => ({ id: r.id, impact: r.impact ?? null })),
  )
  const impacts = new Set<string>()
  for (const m of meta) if (ran.has(m.id) && m.impact) impacts.add(m.impact)
  const violations = results.violations.map(axeLine)
  const incomplete = results.incomplete.map((v) => `${v.id} x${v.nodes.length}`)
  console.log(`axe ${cell}: ${ran.size} rules ran, impacts ${[...impacts].join(',')}; violations ${JSON.stringify(violations)}; incomplete (reported) ${JSON.stringify(incomplete)}`)
  expect.soft([...impacts], `${cell}: the scan covers every impact level (none filtered)`).toEqual(expect.arrayContaining(AXE_IMPACTS))
  expect.soft(ran.has('aria-valid-attr-value'), `${cell}: axe's aria-valid-attr-value ran over the panel`).toBe(true)
  expect.soft(violations, `${cell}: the panel scans clean (a descendant left on with the cursor nowhere reds aria-valid-attr-value CRITICAL)`).toEqual([])
}

/** Chromium's own tree: the combobox's properties and the node its active descendant names (CDP),
 *  read once on the built tree and reported */
async function comboboxInTree(page: Page, selector: string): Promise<{ props: string[]; descendant: number | null }> {
  const cdp = await page.context().newCDPSession(page)
  type AxNode = { ignored?: boolean; backendDOMNodeId?: number; properties?: { name: string; value?: { value?: unknown; relatedNodes?: { backendDOMNodeId?: number }[] } }[] }
  try {
    await cdp.send('DOM.enable')
    await cdp.send('Accessibility.enable')
    const { root } = (await cdp.send('DOM.getDocument', { depth: 0 })) as { root: { nodeId: number } }
    const { nodeId } = (await cdp.send('DOM.querySelector', { nodeId: root.nodeId, selector })) as { nodeId: number }
    const { nodes } = (await cdp.send('Accessibility.queryAXTree', { nodeId })) as { nodes: AxNode[] }
    const n = nodes.find((x) => !x.ignored)
    if (!n) return { props: [], descendant: null }
    const props = (n.properties ?? []).map((q) => {
      const rel = q.value?.relatedNodes?.[0]?.backendDOMNodeId
      return `${q.name}=${rel !== undefined ? `<node ${rel}>` : String(q.value?.value ?? '')}`
    })
    return { props, descendant: n.properties?.find((q) => /activedescendant/i.test(q.name))?.value?.relatedNodes?.[0]?.backendDOMNodeId ?? null }
  } finally {
    await cdp.detach()
  }
}

async function backendIdOf(page: Page, selector: string): Promise<number | null> {
  const cdp = await page.context().newCDPSession(page)
  type AxNode = { ignored?: boolean; backendDOMNodeId?: number }
  try {
    await cdp.send('DOM.enable')
    await cdp.send('Accessibility.enable')
    const { root } = (await cdp.send('DOM.getDocument', { depth: 0 })) as { root: { nodeId: number } }
    const { nodeId } = (await cdp.send('DOM.querySelector', { nodeId: root.nodeId, selector })) as { nodeId: number }
    const { nodes } = (await cdp.send('Accessibility.queryAXTree', { nodeId })) as { nodes: AxNode[] }
    return nodes.find((x) => !x.ignored)?.backendDOMNodeId ?? null
  } finally {
    await cdp.detach()
  }
}

/** the pair shot (pin 9): the picker's popover and a 12 px margin, the spec lane's clip, the same on the tip and on the fix */
async function pairShot(page: Page, name: string): Promise<void> {
  if (!PAIRS) return
  await page.evaluate(() => document.fonts.ready.then(() => undefined))
  await frame(page)
  const card = page.locator(`[data-testid="${ADD}-popover"]`)
  const b = (await card.boundingBox())!
  const vw = page.viewportSize()!.width
  const x = Math.max(0, b.x - 12)
  const y = Math.max(0, b.y - 12)
  const path = join(PAIRS, `${name}.png`)
  await page.screenshot({ path, clip: { x, y, width: Math.min(vw - x, b.width + 24), height: b.height + 24 } })
  console.log(`pair ${name}: ${path} (popover at ${Math.round(b.x)},${Math.round(b.y)} ${Math.round(b.width)}x${Math.round(b.height)})`)
}

// ── the cells ─────────────────────────────────────────────────────────────

/** PIN 1 (pin 7's first at 390): THE FINDING. RED on the tip (the none row selected; no grouping applied); RED with
 *  the settle leaving the cursor on the none row; RED with the hand to the LAST field row matched */
async function pin1(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 1`
  await openByKeyboard(page)
  await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', tier.split('@')[0]!)
  let p = await readFacts(page)
  console.log(`${cell}: at open ${desc(p)}`)
  expect(p.rows.map((r) => r.name), `${cell}: the Run view at open lists the none row and the three built-ins (facts)`).toEqual(['No grouping', 'Verdict', 'Lifecycle', 'Run ref'])
  await pairShot(page, `${tier}-A-open`)

  // "ver" typed a letter at a time: the listed rows are facts; the one selected option is the FIRST field row matched
  await typeLetters(page, 'ver', async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    const first = firstFieldOf(q)
    expect(first, `${cell}: "${typed}" matches a field row`).toBeTruthy()
    expect.soft(selectedOf(q)[0]?.testid, `${cell}: "${typed}": the one selected option is the FIRST field row matched, "${first?.name}" (on the tip the none row stays selected; the settle leaving the cursor on the none row, or the hand to the LAST field row matched, reds here)`).toBe(first?.testid)
    expect.soft(q.search?.ad, `${cell}: "${typed}": the search names it`).toBe(selectedOf(q)[0]?.id ?? null)
  })
  p = await readFacts(page)
  expect(p.rows.map((r) => r.key), `${cell}: "ver" lists the built-in and the registry row holding the letters (facts)`).toEqual(['', 'verdict', 'label.severity'])
  await pairShot(page, `${tier}-B-search`)

  // Enter: "Group by: Verdict", the URL group_by=verdict
  const picked = await enterPick(page, cell)
  console.log(`${cell}: Enter -> control ${JSON.stringify(picked.facts.control)} url ${JSON.stringify(picked.facts.groupBy)} focus ${picked.facts.focus}`)
  expect.soft(controlReads(picked.facts), `${cell}: Enter reads the control "Group by: Verdict" (on the tip: "Group by: None")`).toBe('Verdict')
  expect.soft(await groupByAfter(page, null), `${cell}: the URL carries group_by=verdict (on the tip: no group_by)`).toBe('verdict')
  expect.soft(picked.facts.focus, `${cell}: the engine returns focus to the add trigger after the pick`).toBe(ADD)
  clean(cell)
}

/** PIN 2: the harm. RED on the tip (both levels lost from the add picker: "Group by: None"; the chip's level removed: "Group by: env");
 *  RED with the settle leaving the cursor on the none row */
async function pin2(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 2`
  // (a) the add picker at verdict › env: "life" then Enter appends the third
  await openByKeyboard(page, '?group_by=verdict,env')
  let p = await readFacts(page)
  expect(p.groupBy, `${cell}: the world is verdict › env (the URL's fact)`).toBe('verdict,env')
  expect(p.control.chips.length, `${cell}: two chips stand before the cell acts (${JSON.stringify(p.control)})`).toBe(2)
  /** the chips' names as the page prints them (facts): the anatomy's copy law is the host's, not this cell's */
  const namesBefore = p.control.chips
  await typeLetters(page, 'life', async (typed, q) => {
    console.log(`${cell}: (a) "${typed}" ${desc(q)}`)
    const first = firstFieldOf(q)
    expect(first, `${cell}: (a) "${typed}" matches a field row`).toBeTruthy()
    expect.soft(selectedOf(q)[0]?.testid, `${cell}: (a) "${typed}": the selected option is the first field row matched, "${first?.name}" (on the tip the none row stays selected)`).toBe(first?.testid)
  })
  p = await readFacts(page)
  expect(p.rows.map((r) => r.key), `${cell}: (a) "life" lists Lifecycle alone (a fact)`).toEqual(['', 'lifecycle'])
  const a = await enterPick(page, `${cell}: (a)`)
  console.log(`${cell}: (a) Enter -> control ${JSON.stringify(a.facts.control)} url ${JSON.stringify(a.facts.groupBy)}`)
  expect.soft(controlReads(a.facts), `${cell}: (a) Enter keeps both levels and appends the third: "${[...namesBefore, 'Lifecycle'].join(' › ')}" (on the tip: "Group by: None")`).toBe([...namesBefore, 'Lifecycle'].join(' › '))
  expect.soft(await groupByAfter(page, 'verdict,env'), `${cell}: (a) the URL carries verdict,env,lifecycle (on the tip: no group_by)`).toBe('verdict,env,lifecycle')

  // (b) the first chip's picker at verdict › env: "life" then Enter replaces the slot
  await openChip(page, '?group_by=verdict,env')
  p = await readFacts(page, CHIP)
  console.log(`${cell}: (b) the chip's picker at open ${desc(p)}`)
  expect(p.rows.map((r) => r.key), `${cell}: (b) the chip's picker lists the none row and the three built-ins (facts)`).toEqual(['', 'verdict', 'lifecycle', 'external_ref'])
  await typeLetters(page, 'life', async (typed, q) => {
    console.log(`${cell}: (b) "${typed}" ${desc(q)}`)
    const first = firstFieldOf(q)
    expect(first, `${cell}: (b) "${typed}" matches a field row`).toBeTruthy()
    expect.soft(selectedOf(q)[0]?.testid, `${cell}: (b) "${typed}": the selected option is the first field row matched, "${first?.name}" (on the tip the none row stays selected)`).toBe(first?.testid)
  }, CHIP)
  const b = await enterPick(page, `${cell}: (b)`)
  console.log(`${cell}: (b) Enter -> control ${JSON.stringify(b.facts.control)} url ${JSON.stringify(b.facts.groupBy)}`)
  expect.soft(controlReads(b.facts), `${cell}: (b) Enter replaces the chip's slot: "Lifecycle › ${namesBefore[1]}" (on the tip: the level is removed, "Group by: ${namesBefore[1]}")`).toBe(`Lifecycle › ${namesBefore[1]}`)
  expect.soft(await groupByAfter(page, 'verdict,env'), `${cell}: (b) the URL carries lifecycle,env (on the tip: env)`).toBe('lifecycle,env')
  clean(cell)
}

/** PIN 3 (pin 7 at 390: its first read and the nowhere road): the named cursor. RED on the tip (no active descendant in any state);
 *  RED with the binding dropped; bound to one row; left on with the cursor nowhere (axe critical); the arrow from nowhere dropped */
async function pin3(page: Page, tier: string, theme: string, touch: boolean, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 3`
  await openByKeyboard(page)
  await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
  let p = await readFacts(page)
  console.log(`${cell}: at open ${desc(p)}`)
  expect(p.rows.map((r) => r.name), `${cell}: the Run view at open (facts)`).toEqual(['No grouping', 'Verdict', 'Lifecycle', 'Run ref'])
  // at open the descendant is the none row's id, the one selected option's
  expectCursorOn(p, noneRowOf(p), `${cell}: at open`, 'on the tip the combobox names no active descendant; the binding dropped reds here')
  expect.soft(p.search?.focused, `${cell}: the search holds focus at open`).toBe(true)
  expect.soft(p.search?.controls, `${cell}: the search controls the listbox`).toBe('tgp-list')
  expect.soft(p.listRole, `${cell}: the list is the listbox`).toBe('listbox')
  await scanPanel(page, theme, ADD, `${cell}: at open`)

  // Chromium's tree, read once on the built tree and reported (the dark 1440 cell)
  if (tier === 'dark@1440') {
    const tree = await comboboxInTree(page, `[data-testid="${ADD}-search"]`)
    const sel = selectedOf(p)[0]
    const selNode = sel ? await backendIdOf(page, `#${sel.id}`) : null
    console.log(`tree ${cell}: combobox ${JSON.stringify(tree.props)}; the selected option's node ${selNode}`)
    expect.soft(tree.descendant, `${cell}: Chromium's tree carries the combobox's active descendant`).not.toBeNull()
    expect.soft(tree.descendant, `${cell}: ... on the selected option`).toBe(selNode)
  }
  await pairShot(page, `${tier}-A-open`)

  if (!touch) {
    // ArrowDown twice: the two together on the third row
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('ArrowDown')
    await frame(page)
    p = await readFacts(page)
    console.log(`${cell}: after ArrowDown twice ${desc(p)}`)
    expectCursorOn(p, p.rows[2], `${cell}: after ArrowDown twice (the third row)`, 'bound to one row reds here')

    // the pointer hovers a fourth row (hazard 4: parked away again): the two together
    await page.locator('#tgp-list [role="option"]').nth(3).hover()
    await frame(page)
    await page.mouse.move(2, 2)
    await frame(page)
    p = await readFacts(page)
    console.log(`${cell}: after a hover over the fourth row ${desc(p)}`)
    expectCursorOn(p, p.rows[3], `${cell}: after the hover (the fourth row)`, 'bound to one row reds here')
    expect.soft(p.search?.focused, `${cell}: the hover keeps focus on the search`).toBe(true)
    await scanPanel(page, theme, ADD, `${cell}: after the arrows and the hover`)
  }

  // a search that matches nothing (from a field row: its row has left): the attribute ABSENT, nothing selected
  await page.getByTestId(`${ADD}-search`).focus()
  await typeLetters(page, NO_MATCH, async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    if (!firstFieldOf(q)) expectNowhere(q, `${cell}: "${typed}" (a search that matches nothing)`)
  })
  p = await readFacts(page)
  expect(p.rows.length, `${cell}: the none row alone is listed under a search that matches nothing (the listbox never empties)`).toBe(1)
  expect(p.note, `${cell}: the note reads "No matching field."`).toBe('No matching field.')
  await pairShot(page, `${tier}-E-nomatch`)
  await scanPanel(page, theme, ADD, `${cell}: a search that matches nothing`)

  // an arrow from nowhere rests the cursor on the list's first row (the none row: the deliberate road to it) and names it
  await page.keyboard.press('ArrowDown')
  await frame(page)
  p = await readFacts(page)
  console.log(`${cell}: ArrowDown from nowhere ${desc(p)}`)
  expectCursorOn(p, noneRowOf(p), `${cell}: the arrow from nowhere`, 'the arrow from nowhere dropped reds here')

  // cleared: the two agree on a row again (home at rest)
  await clearLetters(page, NO_MATCH, async (typed, q) => {
    if (typed === '') {
      console.log(`${cell}: cleared ${desc(q)}`)
      expectCursorOn(q, noneRowOf(q), `${cell}: cleared`, 'the binding dropped reds here')
    }
  })
  await scanPanel(page, theme, ADD, `${cell}: cleared`)
  clean(cell)
}

/** PIN 4: the cursor belongs to a row across a search. Each leg opens the picker afresh and is its own cell. RED on the tip
 *  (the cursor keeps its position number; Enter on a search that matched nothing closes the picker and removes the
 *  grouping); RED with the tip's clamp (the kept legs); every change to the first row (the kept leg whose row is not the
 *  first match); the memory dropped (the return cell (e2)); the home dropped (the home cell (f)); the tip's Enter taken
 *  with the cursor nowhere (the quiet cell (e1)); a walk kept across the search's next letter (the walk cell (h)) */
const PIN4 = 'the cursor keeps its position under a search (the tip; the tip\'s clamp)'

async function pin4Kept(page: Page, tier: string, leg: string, index: number, letter: string, place: number, clean: (where: string) => void, enterKey?: string): Promise<void> {
  const cell = `${tier} pin 4 ${leg}`
  await openByKeyboard(page)
  const row = await cursorTo(page, index, cell)
  expect(row.none, `${cell}: the cursor's row is a field row`).toBe(false)
  await typeLetters(page, letter, async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    expect(q.rows.some((r) => r.testid === row.testid), `${cell}: "${typed}" keeps the row listed (a fact)`).toBe(true)
    expectCursorOn(q, row, `${cell}: "${typed}"`, `${PIN4}; every change to the first row reds here`)
  })
  const p = await readFacts(page)
  expect.soft(p.rows.findIndex((r) => r.selected), `${cell}: the cursor rests on its row at its new place (row ${place})`).toBe(place)
  if (enterKey) {
    const picked = await enterPick(page, cell)
    expect.soft(await groupByAfter(page, null), `${cell}: Enter applies the cursor's row (${row.key})`).toBe(enterKey)
    expect(controlReads(picked.facts), `${cell}: the control reads the pick`).toBeTruthy()
  }
  clean(cell)
}

async function pin4Gone(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 4 (b) the row gone`
  await openByKeyboard(page)
  const row = await cursorTo(page, 3, cell)
  expect(row.name, `${cell}: the cursor's row read as a fact`).toBe('Run ref')
  await typeLetters(page, 'v', async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    expect(q.rows.some((r) => r.testid === row.testid), `${cell}: "v" leaves the cursor's row out (a fact)`).toBe(false)
    const first = firstFieldOf(q)
    expect(first, `${cell}: "v" matches a field row`).toBeTruthy()
    expectCursorOn(q, first, `${cell}: "v"`, `${PIN4}`)
  })
  const p = await readFacts(page)
  expect(p.rows.map((r) => r.key), `${cell}: "v" lists Verdict first (a fact)`).toEqual(['', 'verdict', 'env', 'label.severity'])
  const picked = await enterPick(page, cell)
  console.log(`${cell}: Enter -> control ${JSON.stringify(picked.facts.control)} url ${JSON.stringify(picked.facts.groupBy)}`)
  expect.soft(controlReads(picked.facts), `${cell}: Enter applies "Verdict", the first field row matched (on the tip: "severity")`).toBe('Verdict')
  expect.soft(await groupByAfter(page, null), `${cell}: the URL carries group_by=verdict`).toBe('verdict')
  clean(cell)
}

/** (e1) the quiet leg. RED with the tip's Enter taken with the cursor nowhere (the picker closes) */
async function pin4Quiet(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 4 (e1) nowhere and quiet`
  await openByKeyboard(page)
  const row = await cursorTo(page, 2, cell)
  expect(row.name, `${cell}: the cursor's row read as a fact`).toBe('Lifecycle')
  await typeLetters(page, NO_MATCH, async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    if (!firstFieldOf(q)) expectNowhere(q, `${cell}: "${typed}"`)
  })
  const before = new URL(page.url()).searchParams.get('group_by')
  // Enter is QUIET: no emit, the picker open, the URL unchanged (read after the fade's window: a pick would have closed it)
  await page.keyboard.press('Enter')
  const closed = await page.locator(PANEL).waitFor({ state: 'detached', timeout: 1_200 }).then(() => true, () => false)
  const p = await readFacts(page)
  console.log(`${cell}: Enter with the cursor nowhere -> open ${p.open} url ${JSON.stringify(p.groupBy)} focus ${p.focus}`)
  expect.soft(closed, `${cell}: Enter is quiet: the picker stays open (the tip's Enter taken with the cursor nowhere closes it)`).toBe(false)
  expect.soft(p.groupBy, `${cell}: Enter is quiet: the URL is unchanged`).toBe(before)
  if (p.open) expectNowhere(p, `${cell}: after the quiet Enter`)
  clean(cell)
}

/** (e2) the return leg: the search cleared returns the cursor to the row it rested on. RED with the memory dropped (home instead) */
async function pin4Return(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 4 (e2) returned`
  await openByKeyboard(page)
  const row = await cursorTo(page, 2, cell)
  expect(row.name, `${cell}: the cursor's row read as a fact`).toBe('Lifecycle')
  await typeLetters(page, NO_MATCH, async (typed, q) => {
    if (!firstFieldOf(q)) expectNowhere(q, `${cell}: "${typed}"`)
  })
  expectNowhere(await readFacts(page), `${cell}: "${NO_MATCH}"`)
  // cleared: the row first read returns, where the shown group lists it
  await clearLetters(page, NO_MATCH, async (typed, q) => {
    if (typed === '') {
      console.log(`${cell}: cleared ${desc(q)}`)
      expectCursorOn(q, row, `${cell}: cleared`, 'the memory dropped reds here')
    }
  })
  clean(cell)
}

async function pin4Home(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 4 (f) home`
  await openByKeyboard(page)
  // a row the shown group (Run) does not list: the Build group's first row, the first match of "build" (a fact)
  await typeLetters(page, 'build', async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    const first = firstFieldOf(q)
    expect(first, `${cell}: "${typed}" matches a field row`).toBeTruthy()
    expect.soft(selectedOf(q)[0]?.testid, `${cell}: "${typed}": the selected option is the first field row matched (on the tip the none row stays selected)`).toBe(first?.testid)
  })
  let p = await readFacts(page)
  const row = selectedOf(p)[0]
  expect(row && !row.none && row.key.startsWith('build.'), `${cell}: the cursor rests on the Build group's row (a fact: ${desc(p)})`).toBe(true)
  expect(p.rows.slice(1).map((r) => r.key).includes(row.key), `${cell}: ... a row the Run view does not list (a fact)`).toBe(true)
  // cleared: the Run view is shown again and does not list the row: the none row
  await clearLetters(page, 'build', async (typed, q) => {
    if (typed === '') {
      console.log(`${cell}: cleared ${desc(q)}`)
      expectCursorOn(q, noneRowOf(q), `${cell}: cleared, the shown group does not list the row`, 'every change to the first row reds here (the row was listed under the search)')
    }
  })
  p = await readFacts(page)
  expect(p.nav.find((n) => n.current)?.key, `${cell}: the shown group is Run at rest (a fact)`).toBe('run')

  // (g) a group switch homes the cursor: PageDown mid-search, and the shown group's nav row clicked with the cursor on a field row
  await typeLetters(page, 'e', () => Promise.resolve())
  p = await readFacts(page)
  expect(selectedOf(p)[0]?.none, `${cell}: "e" rests the cursor on a field row (a fact: ${desc(p)})`).toBe(false)
  await page.keyboard.press('PageDown')
  await frame(page)
  p = await readFacts(page)
  console.log(`${cell}: PageDown mid-search ${desc(p)}`)
  expect(p.search?.value, `${cell}: the switch cleared the search`).toBe('')
  expect(p.nav.find((n) => n.current)?.key, `${cell}: PageDown switched the group (a fact)`).not.toBe('run')
  expectCursorOn(p, noneRowOf(p), `${cell}: PageDown mid-search`, 'the home dropped reds here')
  await cursorTo(page, 1, `${cell}: after PageDown`)
  const shown = p.nav.find((n) => n.current)?.key
  await page.getByTestId(`${ADD}-nav-${shown}`).click()
  await frame(page)
  p = await readFacts(page)
  console.log(`${cell}: the shown group's nav row clicked ${desc(p)} focus ${p.focus}`)
  expectCursorOn(p, noneRowOf(p), `${cell}: the shown group's nav row clicked`, 'the home dropped reds here')
  clean(cell)
}

async function pin4Walk(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 4 (h) the walk`
  await openByKeyboard(page)
  await typeLetters(page, 'ver', async (typed, q) => {
    const first = firstFieldOf(q)
    expect(first, `${cell}: "${typed}" matches a field row`).toBeTruthy()
    expect.soft(selectedOf(q)[0]?.testid, `${cell}: "${typed}": the selected option is the first field row matched (on the tip the none row stays selected)`).toBe(first?.testid)
  })
  // a walk to the none row mid-search rests the cursor there while the search stands
  await page.keyboard.press('ArrowUp')
  await frame(page)
  const p = await readFacts(page)
  console.log(`${cell}: "ver", ArrowUp ${desc(p)}`)
  expectCursorOn(p, noneRowOf(p), `${cell}: ArrowUp from the first match`, 'the binding dropped reds here')
  // ... until the search's next letter, which rests it on the first field row matched again
  await typeLetters(page, 'd', async (typed, q) => {
    console.log(`${cell}: "${typed}" ${desc(q)}`)
    const first = firstFieldOf(q)
    expect(first, `${cell}: "${typed}" matches a field row`).toBeTruthy()
    expectCursorOn(q, first, `${cell}: "${typed}" after the walk`, 'a walk kept across the search\'s next letter reds here')
  })
  const picked = await enterPick(page, cell)
  console.log(`${cell}: Enter -> control ${JSON.stringify(picked.facts.control)} url ${JSON.stringify(picked.facts.groupBy)}`)
  expect.soft(controlReads(picked.facts), `${cell}: Enter applies "Verdict"`).toBe('Verdict')
  expect.soft(await groupByAfter(page, null), `${cell}: the URL carries group_by=verdict`).toBe('verdict')
  clean(cell)
}

/** PIN 5 (pin 7 at 390): the words. RED on the tip (the region stays empty through every state); RED with each word dropped */
async function pin5(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 5`
  await openByKeyboard(page)
  let live = (await readFacts(page)).live
  expect(live, `${cell}: #tor-live exists (the app creates it with its shell outlets)`).toBeTruthy()
  expect.soft([live!.role, live!.ariaLive], `${cell}: the region is polite role=status`).toEqual(['status', 'polite'])

  // a search that matches nothing: "No matching field.", its node replaced at the word; the letters typed on inside the state repeat nothing
  await markLive(page)
  await typeLetters(page, NO_MATCH, async (typed, q) => {
    if (typed === 'z') {
      console.log(`${cell}: "z" -> live ${JSON.stringify(q.live)}`)
      expect(q.live?.text, `${cell}: a search that comes to match nothing speaks "No matching field." (the word dropped reds here)`).toBe('No matching field.')
      expect.soft(q.live?.marked, `${cell}: the region's node was replaced at the word`).toBe(false)
    }
  })
  await markLive(page)
  await page.keyboard.type('q')
  await frame(page)
  live = (await readFacts(page)).live
  expect.soft(live?.text, `${cell}: a further letter inside the state`).toBe('No matching field.')
  expect.soft(live?.marked, `${cell}: a further letter inside the state repeats nothing (the node stands)`).toBe(true)

  // cleared: no other word
  await clearLetters(page, `${NO_MATCH}q`)
  live = (await readFacts(page)).live
  console.log(`${cell}: cleared -> live ${JSON.stringify(live)}`)
  expect(live?.text, `${cell}: cleared: no other word`).toBe('No matching field.')

  // PageDown and PageUp: "<group label>, <n> fields", the label and the count read from the shown group's nav row
  for (const key of ['PageDown', 'PageUp'] as const) {
    await markLive(page)
    await page.getByTestId(`${ADD}-search`).focus()
    await page.keyboard.press(key)
    await frame(page)
    const shown = await shownNav(page)
    live = (await readFacts(page)).live
    console.log(`${cell}: ${key} -> shown ${JSON.stringify(shown)}; live ${JSON.stringify(live)}`)
    expect(shown?.label, `${cell}: ${key}: the shown group's label is read`).not.toBe('')
    expect(shown?.count, `${cell}: ${key}: the shown group's count is read`).toBeGreaterThan(0)
    expect(live?.text, `${cell}: ${key} speaks the shown group's label and its count (the word dropped reds here)`).toBe(`${shown?.label}, ${shown?.count} field${shown?.count === 1 ? '' : 's'}`)
    expect.soft(live?.marked, `${cell}: ${key}: the region's node was replaced at the word`).toBe(false)
  }
  clean(cell)
}

/** PIN 6: `aria-selected` is the cursor's beside the picked fill, on both hosts. GREEN on the tip and staying green;
 *  RED with `aria-selected` bound to the pick */
async function pin6(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} pin 6`
  // a chip's picker at verdict: the Verdict row reads picked and aria-selected="false"; the none row aria-selected="true"
  await openChip(page, '?group_by=verdict')
  let p = await readFacts(page, CHIP)
  const verdict = p.rows.find((r) => r.key === 'verdict')
  const none = noneRowOf(p)
  console.log(`${cell}: the chip's picker at verdict ${desc(p)}`)
  expect(verdict && none, `${cell}: the chip's picker lists the none row and the Verdict row (facts)`).toBeTruthy()
  expect.soft(verdict?.picked, `${cell}: the Verdict row reads picked (its fill)`).toBe(true)
  expect.soft(verdict?.selected, `${cell}: the Verdict row reads aria-selected="false" (aria-selected bound to the pick reds here)`).toBe(false)
  expect.soft(none?.selected, `${cell}: the none row reads aria-selected="true" (the cursor's home at open)`).toBe(true)
  expect.soft(none?.picked, `${cell}: the none row reads unpicked at one level`).toBe(false)
  await page.keyboard.press('ArrowDown')
  await frame(page)
  p = await readFacts(page, CHIP)
  console.log(`${cell}: ArrowDown ${desc(p)}`)
  expectSelectedIs(p, p.rows.find((r) => r.key === 'verdict'), `${cell}: ArrowDown selects Verdict (aria-selected bound to the pick reds here)`)
  await page.keyboard.press('Escape')
  await expect(page.locator(PANEL), `${cell}: Escape closes the chip's picker (after the exit fade)`).toHaveCount(0, { timeout: 4_000 })

  // the add picker at verdict: no field row picked, the none row selected at open
  await openAdd(page)
  p = await readFacts(page)
  console.log(`${cell}: the add picker at verdict ${desc(p)}`)
  expect(p.rows.some((r) => !r.none && r.picked), `${cell}: the add picker at one level picks no field row`).toBe(false)
  expectSelectedIs(p, noneRowOf(p), `${cell}: the add picker at open (aria-selected bound to the pick reds here)`)
  expect.soft(noneRowOf(p)?.picked, `${cell}: the none row reads unpicked at one level`).toBe(false)
  clean(cell)
}

/** THE GUARDS (task 1.1; design 4): green on the tip and after */
async function guards(page: Page, tier: string, clean: (where: string) => void): Promise<void> {
  const cell = `${tier} guards`
  // the engine's focus return after a pick; the home at open
  await openByKeyboard(page)
  let p = await readFacts(page)
  expectSelectedIs(p, noneRowOf(p), `${cell}: at open`)
  await page.keyboard.press('ArrowDown')
  await frame(page)
  p = await readFacts(page)
  expectSelectedIs(p, p.rows[1], `${cell}: one arrow`)
  await enterPick(page, cell)
  p = await readFacts(page)
  expect(p.focus, `${cell}: the engine returns focus to the add trigger after the pick`).toBe(ADD)
  expect(controlReads(p), `${cell}: the pick reads on the control`).toBe('Verdict')

  // Escape with a typed search closes the picker whole; focus returns to the trigger; the URL unchanged
  await openByKeyboard(page, '?group_by=verdict')
  await typeLetters(page, 'life', () => Promise.resolve())
  await page.keyboard.press('Escape')
  await expect(page.locator(PANEL), `${cell}: Escape closes the picker whole (after the exit fade)`).toHaveCount(0, { timeout: 4_000 })
  p = await readFacts(page)
  expect(p.focus, `${cell}: focus returns to the add trigger`).toBe(ADD)
  expect(p.groupBy, `${cell}: the URL is unchanged`).toBe('verdict')

  // the home on a group switch by keyboard
  await openAdd(page)
  await page.keyboard.press('PageDown')
  await frame(page)
  p = await readFacts(page)
  console.log(`${cell}: PageDown ${desc(p)}`)
  expect(p.nav.find((n) => n.current)?.key, `${cell}: PageDown switched the group`).not.toBe('run')
  expectSelectedIs(p, noneRowOf(p), `${cell}: PageDown`)
  clean(cell)
}

/** PIN 9: the pairs (evidence) */
async function pairs(page: Page, tier: string): Promise<void> {
  test.skip(!PAIRS, 'GPL_PAIRS_DIR keeps the shots')
  await openByKeyboard(page)
  await pairShot(page, `${tier}-A-open`)
  await typeLetters(page, 'ver', () => Promise.resolve())
  await pairShot(page, `${tier}-B-search`)
  await clearLetters(page, 'ver')
  await typeLetters(page, NO_MATCH, () => Promise.resolve())
  await pairShot(page, `${tier}-E-nomatch`)
  // the nowhere state at two levels: the none row is no pick here, so the cursor's fill is seen to go
  // (at zero levels the none row wears the picked fill, the same paint with or without the cursor)
  await openByKeyboard(page, '?group_by=verdict,env')
  await typeLetters(page, NO_MATCH, () => Promise.resolve())
  await pairShot(page, `${tier}-E2-nomatch-levels`)
}

for (const theme of ['light', 'dark'] as const) {
  for (const size of SIZES) {
    const tier = `${theme}@${size.width}${size.touch ? ' touch' : ''}`
    test.describe(`${theme} at ${size.width}${size.touch ? ' touch' : ''}`, () => {
      test.use({
        viewport: { width: size.width, height: size.height },
        hasTouch: size.touch,
        isMobile: size.touch,
        colorScheme: theme,
        reducedMotion: 'reduce',
      })
      test.beforeEach(async ({ page }) => {
        await page.emulateMedia({ colorScheme: theme })
        await page.addInitScript((t) => {
          localStorage.clear()
          localStorage.setItem('theme', t)
        }, theme)
      })

      test('the world: the journey seed\'s registries and the Run group\'s three built-ins, stated and read', async ({ page, clean }) => {
        await openByKeyboard(page)
        const p = await readFacts(page)
        console.log(`world ${tier}: nav ${JSON.stringify(p.nav)} rows ${JSON.stringify(p.rows.map((r) => r.key))}`)
        expect(p.nav.map((n) => [n.key, n.count]), `${tier}: the nav rows read the registries' counts`).toEqual([['run', 3], ...registryRows().filter(([, n]) => n > 0)])
        expect(p.nav.find((n) => n.current)?.key, `${tier}: the Run group is shown at open`).toBe('run')
        expect(p.rows.map((r) => r.key), `${tier}: the Run view at open`).toEqual(['', 'verdict', 'lifecycle', 'external_ref'])
        clean(`${tier} world`)
      })

      test(`pin 1${size.touch ? ' (pin 7)' : ''}: a search rests the cursor on no none row (the finding)`, async ({ page, clean }) => {
        test.setTimeout(120_000)
        await pin1(page, tier, clean)
      })

      test(`pin 3${size.touch ? ' (pin 7: its first read and the nowhere road)' : ''}: the search names its cursor`, async ({ page, clean }) => {
        test.setTimeout(180_000)
        await pin3(page, tier, theme, size.touch, clean)
      })

      test(`pin 5${size.touch ? ' (pin 7)' : ''}: the picker speaks its empty search and its group switches`, async ({ page, clean }) => {
        test.setTimeout(120_000)
        await pin5(page, tier, clean)
      })

      test('pin 9: the pairs (evidence)', async ({ page }) => {
        test.setTimeout(120_000)
        await pairs(page, tier)
      })

      if (size.touch) return

      test('pin 2: the harm kept off: the add picker keeps both levels, the chip\'s picker replaces its slot', async ({ page, clean }) => {
        test.setTimeout(120_000)
        await pin2(page, tier, clean)
      })

      test.describe('pin 4: the cursor belongs to a row across a search', () => {
        test('(a) the kept row: "Run ref", the fourth row, under "e" is still "Run ref", second; Enter applies it', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Kept(page, tier, '(a)', 3, 'e', 1, clean, 'external_ref')
        })
        test('(b) the row gone: under "v" the cursor rests on "Verdict", the first field row matched, and Enter applies it', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Gone(page, tier, clean)
        })
        test('(c) the kept row not first: "Lifecycle", the third row, under "e" is still "Lifecycle", fourth', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Kept(page, tier, '(c)', 2, 'e', 3, clean)
        })
        test('(d) the fourth row under "r" is still "Run ref", second', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Kept(page, tier, '(d)', 3, 'r', 1, clean, 'external_ref')
        })
        test('(e1) "zzzz" from a field row: nothing selected, nothing named, Enter quiet (the picker open, the URL unchanged)', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Quiet(page, tier, clean)
        })
        test('(e2) "zzzz" from a field row, then cleared: the row first read returns', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Return(page, tier, clean)
        })
        test('(f) cleared: the row first read where the shown group lists it, else the none row; a group switch homes the cursor', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Home(page, tier, clean)
        })
        test('(h) the walk: "ver", ArrowUp (the none row selected), "d": the first field row matched again', async ({ page, clean }) => {
          test.setTimeout(120_000)
          await pin4Walk(page, tier, clean)
        })
      })

      test('pin 6: aria-selected is the cursor\'s, beside the picked fill, on both hosts', async ({ page, clean }) => {
        test.setTimeout(120_000)
        await pin6(page, tier, clean)
      })

      test('the guards: the engine returns focus after a pick, Escape closes the picker whole, the home at open and on a group switch', async ({ page, clean }) => {
        test.setTimeout(120_000)
        await guards(page, tier, clean)
      })
    })
  }
}
