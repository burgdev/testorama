/**
 * filter-picker-combobox-laws (openspec fix-pickers-combobox-laws, design 4:
 * pins 1 to 6 and 8; tasks 1.1, 1.3, 5.1 to 5.7 and 7.6): the filter
 * picker's four combobox laws, read on the BUILT tree against the lane's own
 * server.
 *
 * THE SEARCH NAMES ITS CURSOR (pin 1): while the cursor rests on a row the
 * search's `aria-activedescendant` is the id of the one option reading
 * `aria-selected="true"`, and the arrows and the pointer's hover move the two
 * together; a search that matches nothing leaves the attribute ABSENT and
 * nothing selected (a reference to nothing reds axe's `aria-valid-attr-value`,
 * critical). THE CURSOR BELONGS TO A ROW (pin 2): the cursor rests on its row
 * while that row is listed, at its new place; on the FIRST listed row once its
 * row has left; nowhere, remembered, while the list is empty; a group switch
 * hands it the group's first row. THE VALUE STEP LANDS FOCUS AND SPEAKS ITS
 * FIELD (pins 3, 4, 6): Enter on the cursor's row, a click on a row, land
 * focus on the step's Back button, named "Back to the field list: <field
 * key>", the house ring after the keyboard's entry, `#tor-live` reading
 * "Values for <field name>."; Tab rests on the operator select and the walk
 * reaches "Add filter"; Shift+Tab and Escape close the card and return focus
 * to the bar's input; Enter on the landing returns to the field list. THE
 * PICKER SPEAKS (pin 5): "No matching field." and "<group label>, <n>
 * fields" through the polite region, its node replaced at each word.
 *
 * THE WORLD is the spec lane's (design, THE MEASURE): the lane's own server on
 * its private port, the demo seed, TWO SAVED FILTERS made here through the
 * public API in a beforeAll and removed after (the Saved pane shows at open),
 * Test runs, the picker opened by KEYBOARD (the add action focused, Enter).
 *
 * EVERY ROW AND EVERY MATCH IS A FACT READ FROM THE PAGE before a cell acts
 * (design 4, hazard 4): the cursor's row (its key, its name, its id), the
 * rows a search lists and their order, the first listed row, the group's
 * first row. The reads compare the descendant's VALUE with the selected
 * option's id (a relation), never a literal index (hazard 12). The searches
 * are typed a letter at a time and cleared a letter at a time (hazard 5).
 *
 * ON THE TIP (tasks 1.1), RED: Enter on the cursor's row leaves focus on the
 * body; Shift+Tab from there lands on the page behind the card with the card
 * still open; Escape leaves focus on the body with the overlay collapsed; the
 * search names no active descendant; the cursor keeps its position under a
 * search; `#tor-live` stays empty; the Back button's name lacks its key. GREEN
 * on the tip and staying green (the guards): the picks' landings, Back's
 * return, the walk out of the picker by K3, the condition popover's landing
 * (the engine's panel: the host there asks the step for no landing). RED on
 * the tip alike: the inline picker's landing (the expand dialog's nested bar
 * asks the same call).
 *
 * THE PAIRS (pin 8): PCL_PAIRS_DIR=<dir> keeps each cell's card shots (the
 * list at rest, the list after two arrows, the value step), clipped round the
 * card, for the BEFORE (the tip's build) and the AFTER (this change's): the
 * landing's ring is the one difference.
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { mkdirSync } from 'node:fs'
import { join } from 'node:path'

const PROJECT = 'demo'
const SEARCH_ID = 'filter-picker-search'
const STEP_ID = 'filter-value-step'
const PICKER = '[data-testid="filter-picker"]'
const SEARCH = `[data-testid="${SEARCH_ID}"]`
const OPTIONS = `${PICKER} [role="option"]`
const STEP = `[data-testid="${STEP_ID}"]`
const PANEL = '.tor-pop'
const NO_MATCH = 'zzz-no-such-field'
/** the rules the picker's cells gate (the six ds-runs-narrow's filter cells
 *  gate); any OTHER rule's finding over the panel is reported, never swallowed */
const AXE_GATED = ['color-contrast', 'aria-allowed-role', 'nested-interactive', 'aria-required-children', 'aria-valid-attr-value', 'list']
/** the value step's scan adds the landing's name (WCAG 2.5.3: the visible text in the name) */
const AXE_STEP = [...AXE_GATED, 'label-content-name-mismatch']
const AXE_IMPACTS = ['minor', 'moderate', 'serious', 'critical']
const SIZES = [
  { width: 1440, height: 900, touch: false },
  { width: 390, height: 844, touch: true },
] as const
/** the exit fade of the card's close (the engine), plus a margin (hazard 8) */
const FADE = 450
const PAIRS = process.env.PCL_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })

// ── the world: two saved filters through the public API ───────────────────

const STAMP = Date.now().toString(36)
const SAVED_PREFIX = 'pcl impl '
const SAVED_NAMES = [`${SAVED_PREFIX}short ${STAMP}`, `${SAVED_PREFIX}long expression ${STAMP}`]
const SAVED_FILTERS = ['status==failed', 'branch==b00;branch==b01,branch==b02;branch==b03']
const savedIds: string[] = []
type SavedList = { data: { id: string; name: string }[] }

test.beforeAll(async ({ request }) => {
  // a leftover of an earlier run of this file (its afterAll never ran) goes first
  const list = (await (await request.get(`/api/v1/projects/${PROJECT}/filters`)).json()) as SavedList
  for (const f of list.data) {
    if (f.name.startsWith(SAVED_PREFIX)) await request.delete(`/api/v1/projects/${PROJECT}/filters/${f.id}`)
  }
  for (const [i, name] of SAVED_NAMES.entries()) {
    const res = await request.post(`/api/v1/projects/${PROJECT}/filters`, { data: { name, filter: SAVED_FILTERS[i], favorite: false } })
    expect(res.ok(), `the saved filter "${name}" is created through the public API`).toBe(true)
    savedIds.push(((await res.json()) as { data: { id: string } }).data.id)
  }
})

test.afterAll(async ({ request }) => {
  for (const id of savedIds) await request.delete(`/api/v1/projects/${PROJECT}/filters/${id}`)
  savedIds.length = 0
})

// ── the reads ─────────────────────────────────────────────────────────────

type RowFact = { id: string; testid: string; key: string; name: string; section: string; selected: boolean }
type FocusFact = {
  body: boolean
  tag: string
  type: string | null
  testid: string | null
  label: string | null
  text: string
  inPicker: boolean
  inStep: boolean
  inBar: boolean
  inCard: boolean
  outline: string
}
type Facts = {
  search: { value: string; ad: string | null; expanded: string | null; controls: string | null; focused: boolean } | null
  listRole: string | null
  rows: RowFact[]
  /** the descendant's reference resolves to the selected option (a relation read in the page) */
  adResolvesToSelected: boolean
  live: { text: string; role: string | null; ariaLive: string | null; marked: boolean } | null
  step: boolean
  /** the step sits inside the expand dialog (the inline picker, in flow under the dialog's body) */
  stepInDialog: boolean
  card: boolean
  overlay: boolean
  layers: number
  focus: FocusFact
}

/** the picker's state as facts: the search's combobox attributes, the listed
 *  rows with their section and selection, the live region, the card, and
 *  where focus lies */
async function readFacts(page: Page): Promise<Facts> {
  return page.evaluate(() => {
    const picker = document.querySelector<HTMLElement>('[data-testid="filter-picker"]')
    const s = document.querySelector<HTMLInputElement>('[data-testid="filter-picker-search"]')
    const rows: { id: string; testid: string; key: string; name: string; section: string; selected: boolean }[] = []
    let section = ''
    for (const li of Array.from(document.querySelectorAll<HTMLElement>('#tfp-list > li'))) {
      if (li.classList.contains('tfp-sec')) section = (li.querySelector('.tfp-sechead')?.textContent ?? '').trim()
      const b = li.querySelector<HTMLElement>('[role="option"]')
      if (b) {
        rows.push({
          id: b.id,
          testid: b.dataset.testid ?? '',
          key: (b.querySelector('.tfp-key')?.textContent ?? '').trim(),
          name: (b.querySelector('.tfp-name')?.textContent ?? '').trim(),
          section,
          selected: b.getAttribute('aria-selected') === 'true',
        })
      }
    }
    const a = document.activeElement
    const cs = a ? getComputedStyle(a) : null
    const bar = document.querySelector('[data-testid="tor-filter-bar"]')
    const card = document.querySelector('.tor-pop')
    const focus = a
      ? {
          body: a === document.body,
          tag: a.tagName.toLowerCase(),
          type: a.getAttribute('type'),
          testid: (a.closest('[data-testid]') as HTMLElement | null)?.dataset.testid ?? null,
          label: a.getAttribute('aria-label'),
          text: (a.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 60),
          inPicker: !!picker?.contains(a),
          inStep: !!document.querySelector('[data-testid="filter-value-step"]')?.contains(a),
          inBar: !!bar?.contains(a),
          inCard: !!card?.contains(a),
          outline: cs ? `${cs.outlineStyle} ${cs.outlineWidth} ${cs.outlineColor} offset ${cs.outlineOffset}` : '',
        }
      : { body: true, tag: '', type: null, testid: null, label: null, text: '', inPicker: false, inStep: false, inBar: false, inCard: false, outline: '' }
    const ad = s?.getAttribute('aria-activedescendant') ?? null
    const liveEl = document.querySelector<HTMLElement>('#tor-live')
    return {
      search: s
        ? { value: s.value, ad, expanded: s.getAttribute('aria-expanded'), controls: s.getAttribute('aria-controls'), focused: document.activeElement === s }
        : null,
      listRole: document.getElementById('tfp-list')?.getAttribute('role') ?? null,
      rows,
      adResolvesToSelected: !!ad && document.getElementById(ad)?.getAttribute('aria-selected') === 'true' && !!picker?.contains(document.getElementById(ad)),
      live: liveEl
        ? { text: liveEl.textContent ?? '', role: liveEl.getAttribute('role'), ariaLive: liveEl.getAttribute('aria-live'), marked: liveEl.firstElementChild?.hasAttribute('data-pcl-mark') ?? false }
        : null,
      step: !!document.querySelector('[data-testid="filter-value-step"]'),
      stepInDialog: !!document.querySelector('[data-testid="filter-value-step"]') && !!document.querySelector('[data-testid="filter-dialog"]')?.contains(document.querySelector('[data-testid="filter-value-step"]')!),
      card: !!card,
      overlay: !!document.querySelector('[data-testid="tor-filter-bar"].editing'),
      layers: document.querySelectorAll('[data-tor-layer]').length,
      focus,
    }
  })
}

const selectedOf = (p: Facts): RowFact[] => p.rows.filter((r) => r.selected)
const desc = (p: Facts): string =>
  `rows ${p.rows.length} [${p.rows.map((r) => `${r.section}:${r.key}${r.selected ? '*' : ''}`).join(' ')}] ad ${JSON.stringify(p.search?.ad)} selected ${JSON.stringify(selectedOf(p).map((r) => r.id))} expanded ${p.search?.expanded} live ${JSON.stringify(p.live?.text)}`

/** THE RELATION (hazard 12): with a row listed, exactly one option reads
 *  selected and the search names THAT option; with none, the search names
 *  nothing and nothing reads selected */
function expectNamed(p: Facts, msg: string): void {
  const sel = selectedOf(p)
  if (p.rows.length) {
    expect.soft(sel.length, `${msg}: exactly one option reads aria-selected="true" (${desc(p)})`).toBe(1)
    expect.soft(p.search?.ad, `${msg}: the search's aria-activedescendant is the selected option's id (${desc(p)})`).toBe(sel[0]?.id ?? null)
    expect.soft(p.adResolvesToSelected, `${msg}: the descendant's reference resolves to the selected option`).toBe(true)
    expect.soft(p.search?.expanded, `${msg}: the search reads expanded`).toBe('true')
    expect.soft(p.listRole, `${msg}: the list is the listbox`).toBe('listbox')
  } else {
    expect.soft(sel.length, `${msg}: no option reads selected (${desc(p)})`).toBe(0)
    expect.soft(p.search?.ad, `${msg}: no row listed: the search carries no aria-activedescendant (${desc(p)})`).toBeNull()
    expect.soft(p.search?.expanded, `${msg}: the search reads collapsed`).toBe('false')
  }
}

/** one animation frame: Vue's flush and the landing's tick are done by then */
async function frame(page: Page): Promise<void> {
  await page.evaluate(() => new Promise<void>((resolve) => requestAnimationFrame(() => resolve())))
}

async function openByKeyboard(page: Page): Promise<void> {
  await page.goto(`/projects/${PROJECT}/testruns`)
  await appReady(page)
  await page.getByTestId('filter-add').focus()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId('filter-picker-search')).toBeVisible()
  await page.waitForTimeout(450) // the landings' task and the enter motion (reduced)
}

/** PageDown from wherever the picker opened: a group's list, the cursor on its first row */
async function showList(page: Page): Promise<void> {
  await page.getByTestId('filter-picker-search').focus()
  await page.keyboard.press('PageDown')
  await expect(page.locator('#tfp-list[role="listbox"]')).toBeVisible()
  await page.waitForTimeout(250)
}

/** type a search ONE LETTER AT A TIME (hazard 5), reading after each letter */
async function typeLetters(page: Page, text: string, after: (typed: string) => Promise<void>): Promise<void> {
  let typed = ''
  for (const ch of text) {
    await page.keyboard.type(ch)
    typed += ch
    await frame(page)
    await after(typed)
  }
}

/** clear a search ONE LETTER AT A TIME, reading after each Backspace */
async function clearLetters(page: Page, value: string, after?: () => Promise<void>): Promise<void> {
  for (let i = 0; i < value.length; i++) {
    await page.keyboard.press('Backspace')
    await frame(page)
    await after?.()
  }
}

/** put the cursor on the list's row `index` by the arrows alone (the row it
 *  rests on is read first: the presses wrap round the list), and return the row */
async function cursorTo(page: Page, index: number, cell: string): Promise<RowFact> {
  let last: Facts | null = null
  for (let attempt = 0; attempt < 3; attempt++) {
    const p = await readFacts(page)
    const n = p.rows.length
    expect(n, `${cell}: rows are listed for the cursor to walk`).toBeGreaterThan(index)
    const cur = p.rows.findIndex((r) => r.selected)
    const presses = cur < 0 ? index + 1 : (index - cur + n) % n
    for (let i = 0; i < presses; i++) await page.keyboard.press('ArrowDown')
    if (presses) {
      await frame(page)
      await page.waitForTimeout(80)
    }
    last = await readFacts(page)
    if (last.rows.findIndex((r) => r.selected) === index) return last.rows[index]!
  }
  throw new Error(`${cell}: the cursor did not reach row ${index} (${desc(last!)})`)
}

/** the query that KEEPS a row listed at every letter: a run of its own key
 *  (every prefix of a substring the key includes is included too) */
function keepQuery(row: RowFact): string {
  const at = row.key.lastIndexOf('_')
  const q = at >= 0 ? row.key.slice(at + 1) : row.key.slice(0, 3)
  expect(q.length, `${row.key}: a query of two letters at least`).toBeGreaterThanOrEqual(2)
  return q
}

async function liveWord(page: Page): Promise<NonNullable<Facts['live']>> {
  const l = (await readFacts(page)).live
  expect(l, '#tor-live exists (the app creates it with its shell outlets)').not.toBeNull()
  return l!
}

/** mark the region's node: the next word must replace it (announce's law) */
async function markLive(page: Page): Promise<void> {
  await page.evaluate(() => {
    const first = document.querySelector('#tor-live')?.firstElementChild
    if (first) first.setAttribute('data-pcl-mark', '1')
  })
}

/** the panel's scan: axe over `.tor-pop`, NO impact filtered; the gated
 *  rules' violations red the cell, any OTHER rule's finding is reported
 *  (a sibling of ds-runs-narrow's `scanPanel`, read and mirrored) */
type AxeResult = Awaited<ReturnType<AxeBuilder['analyze']>>
type AxeFinding = AxeResult['violations'][number]
const axeLine = (v: AxeFinding): string =>
  `${v.impact ?? 'none'} ${v.id} x${v.nodes.length} on ${v.nodes.map((n) => n.target.join(' ')).join('; ')}`

async function scanPanel(page: Page, theme: string, cell: string, gated: string[]): Promise<void> {
  await expect(page.locator('html'), `${cell}: the theme before the scan`).toHaveAttribute('data-theme', theme)
  const results = await new AxeBuilder({ page }).include(PANEL).analyze()
  const line = axeLine
  const ran = new Set<string>()
  for (const bucket of [results.passes, results.violations, results.incomplete, results.inapplicable]) {
    for (const v of bucket) ran.add(v.id)
  }
  const meta = await page.evaluate(
    () => ((window as unknown as { axe?: { _audit?: { rules: { id: string; impact?: string | null }[] } } }).axe?._audit?.rules ?? []).map((r) => ({ id: r.id, impact: r.impact ?? null })),
  )
  const impacts = new Set<string>()
  for (const m of meta) if (ran.has(m.id) && m.impact) impacts.add(m.impact)
  const red = results.violations.filter((v) => gated.includes(v.id)).map(line)
  const other = results.violations.filter((v) => !gated.includes(v.id)).map(line)
  const unverified: string[] = []
  for (const v of results.incomplete.filter((x) => gated.includes(x.id))) {
    for (const n of v.nodes) {
      const d = n.any?.[0]?.data as { contrastRatio?: number | string; expectedContrastRatio?: number | string } | undefined
      const ratio = Number(d?.contrastRatio)
      const need = Number(String(d?.expectedContrastRatio).replace(/:1$/, ''))
      if (Number.isFinite(ratio) && ratio > 0 && Number.isFinite(need)) {
        if (ratio < need) red.push(`measured ${ratio} under ${need} ${v.id} on ${n.target.join(' ')}`)
      } else {
        unverified.push(`${v.id} on ${n.target.join(' ')}: ${n.any?.[0]?.message ?? ''}`)
      }
    }
  }
  const otherIncomplete = results.incomplete.filter((x) => !gated.includes(x.id)).map((v) => `${v.id} x${v.nodes.length}`)
  console.log(`axe ${cell}: ${ran.size} rules ran, impacts ${[...impacts].join(',')}; gated ${JSON.stringify(red)}; other ${JSON.stringify(other)}; incomplete unverified ${JSON.stringify(unverified)}; other incomplete (needs review, reported) ${JSON.stringify(otherIncomplete)}`)
  expect.soft([...impacts], `${cell}: the scan covers every impact level (none filtered)`).toEqual(expect.arrayContaining(AXE_IMPACTS))
  expect.soft(red, `${cell}: ${gated.join(', ')} read zero over the panel`).toEqual([])
}

/** Chromium's own tree: the combobox's properties and the node its active
 *  descendant names (CDP), read once on the built tree and reported */
async function comboboxInTree(page: Page): Promise<{ props: string[]; descendant: number | null }> {
  const cdp = await page.context().newCDPSession(page)
  type AxNode = { ignored?: boolean; backendDOMNodeId?: number; properties?: { name: string; value?: { value?: unknown; relatedNodes?: { backendDOMNodeId?: number }[] } }[] }
  try {
    await cdp.send('DOM.enable')
    await cdp.send('Accessibility.enable')
    const { root } = (await cdp.send('DOM.getDocument', { depth: 0 })) as { root: { nodeId: number } }
    const { nodeId } = (await cdp.send('DOM.querySelector', { nodeId: root.nodeId, selector: SEARCH })) as { nodeId: number }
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

// ── the landing ───────────────────────────────────────────────────────────

type Landing = { count: number; focused: boolean; text: string | null; facts: Facts }
/** where the step must be up: the engine's card on a page surface, the picker's own popover inline */
type Place = 'card' | 'inline'

/** the value step just opened for `row`: the Back button FOUND BY ITS
 *  ACCESSIBLE NAME (hazard 3), the focus, the ring, the card, the word. Read
 *  after a frame: the landing is the tick after the step mounts (hazard 2) */
async function readLanding(page: Page, row: RowFact): Promise<Landing> {
  await frame(page)
  await page.waitForTimeout(120)
  const byName = page.getByRole('button', { name: `Back to the field list: ${row.key}`, exact: true })
  const count = await byName.count()
  const focused = count === 1 ? await byName.evaluate((el) => el === document.activeElement) : false
  /** the button's own text (its visible text: the key), read from the button its name found */
  const text = count === 1 ? ((await byName.textContent()) ?? '').trim() : null
  return { count, focused, text, facts: await readFacts(page) }
}

/** the landing's reads (soft: one run records every leg's reading on the tip) */
function expectLanding(l: Landing, row: RowFact, cell: string, opts: { ring: boolean; where: string; place?: Place }): void {
  const place = opts.place ?? 'card'
  const at = `${cell}: ${opts.where}`
  console.log(`landing ${at}: button by name x${l.count}, focused ${l.focused}, its text ${JSON.stringify(l.text)}; focus ${JSON.stringify(l.facts.focus)}; card ${l.facts.card} layers ${l.facts.layers} overlay ${l.facts.overlay}; live ${JSON.stringify(l.facts.live?.text)}`)
  expect.soft(l.count, `${at}: the Back button is found by its name "Back to the field list: ${row.key}" (the visible text in the name)`).toBe(1)
  expect.soft(l.focused, `${at}: focus lands on the value step's Back button (focus reads ${l.facts.focus.body ? 'BODY' : `${l.facts.focus.tag}${l.facts.focus.testid ? `[${l.facts.focus.testid}]` : ''} "${l.facts.focus.label ?? l.facts.focus.text}"`})`).toBe(true)
  // its visible text (the key) is in its name (WCAG 2.5.3, Label in Name): the button's own text,
  // read from the button its name found, is the row's key
  expect.soft(l.text, `${at}: its visible text is the key, which its name carries`).toBe(row.key)
  expect.soft(place === 'card' ? l.facts.card : l.facts.stepInDialog, `${at}: the value step is up inside the open ${place === 'card' ? 'card (the engine\'s panel, one layer)' : 'expand dialog (in flow)'}`).toBe(true)
  expect.soft(l.facts.live?.text, `${at}: #tor-live reads "Values for ${row.name}."`).toBe(`Values for ${row.name}.`)
  if (opts.ring) {
    // the global :focus-visible rule's outline (base.css): style, width, colour and offset read for the record
    expect.soft(l.facts.focus.outline, `${at}: the house ring is painted on the landing after the keyboard's entry`).not.toMatch(/^none/)
    expect.soft(l.facts.focus.outline, `${at}: a ring 1px wide or more`).toMatch(/solid [1-9]/)
  }
}

/** a fresh value step: the picker opened by keyboard, a group's list, Enter on the cursor's row */
async function enterRow(page: Page, cell: string): Promise<{ row: RowFact; landing: Landing }> {
  await openByKeyboard(page)
  await showList(page)
  const p = await readFacts(page)
  const row = selectedOf(p)[0]!
  expect(row, `${cell}: the cursor rests on a row before Enter`).toBeTruthy()
  await page.keyboard.press('Enter')
  await expect(page.getByTestId(STEP_ID)).toBeVisible()
  return { row, landing: await readLanding(page, row) }
}

/** the card closed through the engine: gone after the fade, focus on the bar's input, the overlay open.
 *  Escape has two askers (design 4, hazard 8): TorFilter.vue's wrapper binding and the stack's capture
 *  listener; the host rules their race, so the outcome alone is read, after the fade */
async function expectClosedToInput(page: Page, at: string): Promise<void> {
  // soft throughout: one run on the tip records every leg's reading
  await expect.soft(page.locator(PANEL), `${at}: the card is gone after the fade`).toHaveCount(0, { timeout: FADE + 2_000 })
  await page.waitForTimeout(120)
  const p = await readFacts(page)
  console.log(`closed ${at}: focus ${JSON.stringify(p.focus)} card ${p.card} layers ${p.layers} overlay ${p.overlay}`)
  expect.soft(p.focus.testid, `${at}: focus is on the bar's input`).toBe('filter-input')
  expect.soft(p.overlay, `${at}: the editing overlay stays open`).toBe(true)
  expect.soft(p.card || p.layers > 0, `${at}: the card and its layer are gone`).toBe(false)
}

/** the pair shot (pin 8): the card and a 12 px margin, the same clip on the tip and on the fix */
async function pair(page: Page, name: string): Promise<void> {
  if (!PAIRS) return
  const card = page.locator(PANEL)
  const b = (await card.boundingBox())!
  const vw = page.viewportSize()!.width
  const x = Math.max(0, b.x - 12)
  const y = Math.max(0, b.y - 12)
  const path = join(PAIRS, `${name}.png`)
  await page.screenshot({ path, clip: { x, y, width: Math.min(vw - x, b.width + 24), height: b.height + 24 } })
  console.log(`pair ${name}: ${path} (card at ${Math.round(b.x)},${Math.round(b.y)} ${Math.round(b.width)}x${Math.round(b.height)})`)
}

// ── the cells ─────────────────────────────────────────────────────────────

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

      // PIN 1 (1440, the fine pointer) and PIN 6's first read (390): the search names its cursor
      test(`pin 1${size.touch ? ' (pin 6: its first read)' : ''}: the search names its cursor`, async ({ page, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} pin 1`
        await openByKeyboard(page)
        await expect(page.locator('html'), `${cell}: the theme`).toHaveAttribute('data-theme', theme)
        // at open the Saved pane owns no row of the walk: the cursor rests nowhere
        await expect(page.getByTestId('filter-picker-saved'), `${cell}: the Saved pane shows at open (the two saved filters)`).toBeVisible()
        let p = await readFacts(page)
        expect(p.step, `${cell}: the picker is up`).toBe(false)
        expectNamed(p, `${cell}: at open (the Saved pane)`)
        expect.soft(p.search?.focused, `${cell}: the search holds focus at open`).toBe(true)

        await showList(page)
        p = await readFacts(page)
        console.log(`${cell}: after PageDown ${desc(p)}`)
        expect(p.rows.length, `${cell}: a group's list shows`).toBeGreaterThan(3)
        expectNamed(p, `${cell}: after PageDown`)
        expect.soft(selectedOf(p)[0]?.id, `${cell}: PageDown hands the cursor the group's first row`).toBe(p.rows[0]?.id)
        if (!size.touch) await scanPanel(page, theme, `${cell}: at rest`, AXE_GATED)

        // Chromium's tree, read once on the built tree and reported (the dark 1440 cell)
        if (tier === 'dark@1440') {
          const tree = await comboboxInTree(page)
          const sel = selectedOf(p)[0]
          const selNode = sel ? await backendIdOf(page, `#${sel.id}`) : null
          console.log(`tree ${cell}: combobox ${JSON.stringify(tree.props)}; the selected option's node ${selNode}`)
          expect.soft(tree.descendant, `${cell}: Chromium's tree carries the combobox's active descendant`).not.toBeNull()
          expect.soft(tree.descendant, `${cell}: ... on the selected option`).toBe(selNode)
        }
        await pair(page, `${tier}-1-list`)

        if (!size.touch) {
          // ArrowDown twice: the two together on the third row
          await page.keyboard.press('ArrowDown')
          await page.keyboard.press('ArrowDown')
          await frame(page)
          p = await readFacts(page)
          console.log(`${cell}: after ArrowDown twice ${desc(p)}`)
          expectNamed(p, `${cell}: after ArrowDown twice`)
          expect.soft(p.rows.findIndex((r) => r.selected), `${cell}: the cursor is on the third row`).toBe(2)
          await pair(page, `${tier}-2-list-arrows`)

          // the pointer hovers a fourth row: the two together
          await page.locator(OPTIONS).nth(3).hover()
          await frame(page)
          await page.mouse.move(2, 2)
          await frame(page)
          p = await readFacts(page)
          console.log(`${cell}: after a hover over the fourth row ${desc(p)}`)
          expectNamed(p, `${cell}: after the hover`)
          expect.soft(p.rows.findIndex((r) => r.selected), `${cell}: the hover moved the cursor to the fourth row`).toBe(3)
          await scanPanel(page, theme, `${cell}: after the arrows and the hover`, AXE_GATED)
        }

        // a search that matches nothing: the attribute ABSENT, nothing selected, axe's aria-valid-attr-value zero
        await page.getByTestId('filter-picker-search').focus()
        await typeLetters(page, NO_MATCH, () => Promise.resolve())
        p = await readFacts(page)
        console.log(`${cell}: a search that matches nothing ${desc(p)}`)
        expectNamed(p, `${cell}: a search that matches nothing`)
        if (!size.touch) await scanPanel(page, theme, `${cell}: a search that matches nothing`, AXE_GATED)

        // cleared: the two agree on a row again
        await clearLetters(page, NO_MATCH, async () => expectNamed(await readFacts(page), `${cell}: clearing, letter by letter`))
        p = await readFacts(page)
        console.log(`${cell}: cleared ${desc(p)}`)
        expectNamed(p, `${cell}: cleared`)
        if (!size.touch) await scanPanel(page, theme, `${cell}: cleared`, AXE_GATED)
        clean(cell)
      })

      if (size.touch) {
        // PIN 6: 390 with touch: pin 3's landing (the ring after the keyboard's entry, the word)
        test('pin 6: the value step lands focus, the ring painted, the word spoken', async ({ page, clean }) => {
          test.setTimeout(120_000)
          const cell = `${tier} pin 6`
          const { row, landing } = await enterRow(page, cell)
          expectLanding(landing, row, cell, { ring: true, where: 'Enter on the cursor\'s row' })
          await pair(page, `${tier}-3-valuestep`)
          clean(cell)
        })
        return
      }

      // PIN 2: the cursor belongs to a row across a search. Every leg opens the picker afresh and puts the
      // cursor on the list's third row (its text read as a fact); the law's reads are soft, so one run on the
      // tip records every leg's reading
      test('pin 2: the cursor belongs to a row across a search', async ({ page, clean }) => {
        test.setTimeout(240_000)
        const cell = `${tier} pin 2`
        /** a fresh picker, a group's list, the cursor on the third row: the row read as a fact */
        const fresh = async (leg: string): Promise<RowFact> => {
          await openByKeyboard(page)
          await showList(page)
          const r = await cursorTo(page, 2, `${cell}: ${leg}`)
          expect(r.testid, `${cell}: ${leg}: the cursor rests on a row that is not the first`).not.toBe('')
          expect((await readFacts(page)).rows[2]?.id, `${cell}: ${leg}: ... the list's third option`).toBe(r.id)
          return r
        }
        // the row every leg reads: a stable fact of the seed
        const row = await fresh('(a)')
        console.log(`${cell}: the cursor's row ${JSON.stringify(row)}`)

        // (a) KEPT: a search that keeps the row, typed letter by letter: the cursor rests on it at its new place
        const keep = keepQuery(row)
        await typeLetters(page, keep, async (typed) => {
          const q = await readFacts(page)
          console.log(`${cell}: (a) "${typed}" ${desc(q)}`)
          expect(q.rows.some((r) => r.testid === row.testid), `${cell}: (a) "${typed}" keeps the row listed`).toBe(true)
          expectNamed(q, `${cell}: (a) "${typed}"`)
          expect.soft(selectedOf(q)[0]?.testid, `${cell}: (a) "${typed}": the cursor rests on its row at its new place (read ${JSON.stringify(selectedOf(q).map((r) => r.key))})`).toBe(row.testid)
        })
        // cleared: the same row, at its old place
        await clearLetters(page, keep, async () => {
          const q = await readFacts(page)
          if (q.rows.some((r) => r.testid === row.testid)) expect.soft(selectedOf(q)[0]?.testid, `${cell}: (a) clearing: the cursor stays on its row`).toBe(row.testid)
        })
        let p = await readFacts(page)
        console.log(`${cell}: (a) cleared ${desc(p)}`)
        expectNamed(p, `${cell}: (a) cleared`)
        expect.soft(selectedOf(p)[0]?.testid, `${cell}: (a) cleared: the cursor rests on the row it rested on before the search`).toBe(row.testid)
        expect.soft(selectedOf(p)[0]?.id, `${cell}: (a) cleared: at its old place`).toBe(row.id)

        // (b) LEFT OUT: a search that leaves the row out: the FIRST listed row (read), and Enter opens that row's step
        expect((await fresh('(b)')).testid, `${cell}: (b) the same row as (a)`).toBe(row.testid)
        await typeLetters(page, 'r', async (typed) => {
          const q = await readFacts(page)
          console.log(`${cell}: (b) "${typed}" ${desc(q)}`)
          expectNamed(q, `${cell}: (b) "${typed}"`)
        })
        p = await readFacts(page)
        expect(p.rows.some((r) => r.testid === row.testid), `${cell}: (b) "r" leaves the cursor's row out`).toBe(false)
        expect(p.rows.length, `${cell}: (b) "r" lists more rows than the cursor's old place: a kept position would not be the first`).toBeGreaterThan(2)
        const first = p.rows[0]!
        expect.soft(selectedOf(p)[0]?.testid, `${cell}: (b) its row gone, the cursor rests on the FIRST listed row, ${first.key} (read ${JSON.stringify(selectedOf(p).map((r) => r.key))})`).toBe(first.testid)
        await page.keyboard.press('Enter')
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        const landing = await readLanding(page, first)
        const stepKey = (await page.getByTestId(STEP_ID).locator('.vstep-key').textContent())?.trim()
        console.log(`${cell}: (b) Enter opened the step of "${stepKey}" (the first listed row: ${first.key}); ${JSON.stringify(landing.facts.focus)}`)
        expect.soft(stepKey, `${cell}: (b) Enter opens the FIRST listed row's value step`).toBe(first.key)
        expect.soft(landing.count, `${cell}: (b) ... whose Back button is found by its name "Back to the field list: ${first.key}"`).toBe(1)

        // (c) REMEMBERED: a search that matches nothing, then cleared: the row first read
        expect((await fresh('(c)')).testid, `${cell}: (c) the same row as (a)`).toBe(row.testid)
        await typeLetters(page, 'zzz', async (typed) => {
          const q = await readFacts(page)
          console.log(`${cell}: (c) "${typed}" ${desc(q)}`)
          expectNamed(q, `${cell}: (c) "${typed}"`)
          expect(q.rows.length, `${cell}: (c) "${typed}" matches nothing from its first letter (the fold f2043ee9: no prefix lists a row)`).toBe(0)
        })
        p = await readFacts(page)
        expect(p.rows.length, `${cell}: (c) "zzz" matches nothing`).toBe(0)
        await clearLetters(page, 'zzz', async () => {
          const q = await readFacts(page)
          if (q.rows.length) expect.soft(selectedOf(q)[0]?.testid, `${cell}: (c) clearing "zzz": the cursor returns to the row it rested on`).toBe(row.testid)
        })
        p = await readFacts(page)
        console.log(`${cell}: (c) cleared ${desc(p)}`)
        expectNamed(p, `${cell}: (c) cleared`)
        expect.soft(selectedOf(p)[0]?.testid, `${cell}: (c) the list emptied and refilled: the cursor rests on the row first read`).toBe(row.testid)

        // (d) THE HAND: a search listing more than one group's rows, the cursor on a row that is not its
        //     group's first, that group's nav row clicked: the group's first row
        expect((await fresh('(d)')).testid, `${cell}: (d) the same row as (a)`).toBe(row.testid)
        await typeLetters(page, 'a', async () => expectNamed(await readFacts(page), `${cell}: (d) "a"`))
        p = await readFacts(page)
        const sections = [...new Set(p.rows.map((r) => r.section))]
        console.log(`${cell}: (d) "a" ${desc(p)}; sections ${JSON.stringify(sections)}`)
        expect(sections.length, `${cell}: (d) "a" lists more than one group's rows`).toBeGreaterThan(1)
        // the group with the most listed rows; the cursor on its LAST listed row (never that group's first listed one)
        const bySection = new Map<string, RowFact[]>()
        for (const r of p.rows) bySection.set(r.section, [...(bySection.get(r.section) ?? []), r])
        const [sectionLabel, sectionRows] = [...bySection.entries()].sort((x, y) => y[1].length - x[1].length)[0]!
        expect(sectionRows.length, `${cell}: (d) the group "${sectionLabel}" lists two rows at least`).toBeGreaterThan(1)
        const target = sectionRows.at(-1)!
        const on = await cursorTo(page, p.rows.indexOf(target), cell)
        expect(on.testid, `${cell}: (d) the cursor on "${target.key}"`).toBe(target.testid)
        expect(target.testid, `${cell}: (d) ... a row that is not the group's first listed one`).not.toBe(sectionRows[0]!.testid)
        const navKey = await page.evaluate((label) => {
          for (const n of Array.from(document.querySelectorAll<HTMLElement>('[data-testid="filter-picker"] .tfp-navrow'))) {
            if ((n.querySelector('.tfp-navlabel')?.textContent ?? '').trim() === label) return n.dataset.testid ?? ''
          }
          return ''
        }, sectionLabel)
        expect(navKey, `${cell}: (d) the nav row of "${sectionLabel}"`).toMatch(/^filter-picker-nav-/)
        await page.getByTestId(navKey).click()
        await frame(page)
        await page.waitForTimeout(120)
        p = await readFacts(page)
        console.log(`${cell}: (d) "${sectionLabel}"'s nav row clicked ${desc(p)}`)
        expect(p.search?.value, `${cell}: (d) the switch cleared the search`).toBe('')
        expectNamed(p, `${cell}: (d) the group switch`)
        expect.soft(selectedOf(p)[0]?.testid, `${cell}: (d) the group's first row, ${p.rows[0]?.key} (read ${JSON.stringify(selectedOf(p).map((r) => r.key))})`).toBe(p.rows[0]?.testid)
        expect(p.rows[0]!.testid, `${cell}: (d) the group's first row is not the searched row (a fact: the cell can tell the hand from a kept row)`).not.toBe(target.testid)
        clean(cell)
      })

      // PIN 3: the value step lands focus and speaks its field
      test('pin 3: the value step lands focus and speaks its field', async ({ page, clean }) => {
        test.setTimeout(180_000)
        const cell = `${tier} pin 3`

        // (1) Enter on the cursor's row: the landing, the name, the ring, the word; Tab, the walk
        const { row, landing } = await enterRow(page, cell)
        expectLanding(landing, row, cell, { ring: true, where: 'Enter on the cursor\'s row' })
        await pair(page, `${tier}-3-valuestep`)
        await scanPanel(page, theme, `${cell}: the value step`, AXE_STEP)
        const live = await liveWord(page)
        expect.soft([live.role, live.ariaLive], `${cell}: the region is polite role=status`).toEqual(['status', 'polite'])
        await page.keyboard.press('Tab')
        await page.waitForTimeout(120)
        let f = (await readFacts(page)).focus
        console.log(`${cell}: Tab from the landing -> ${JSON.stringify(f)}`)
        expect.soft(f.testid, `${cell}: Tab rests on the operator select`).toBe('filter-value-op')
        let reached = false
        let ticked = false
        for (let i = 0; i < 14 && !reached; i++) {
          await page.keyboard.press('Tab')
          await page.waitForTimeout(90)
          f = (await readFacts(page)).focus
          expect.soft(f.inPicker, `${cell}: the walk's stop ${i + 1} stays inside the picker (${f.tag}[${f.testid ?? ''}] "${f.text}")`).toBe(true)
          if (f.testid === 'filter-value-commit') {
            reached = true
            break
          }
          if (f.type === 'checkbox' && !ticked) {
            await page.keyboard.press('Space')
            ticked = true
          }
        }
        console.log(`${cell}: the walk ${reached ? 'reached' : 'did NOT reach'} "Add filter" (ticked ${ticked})`)
        expect.soft(reached, `${cell}: the walk reaches "Add filter"`).toBe(true)

        // (2) Shift+Tab from the landing: the card gone after the fade, the input, the overlay open
        const two = await enterRow(page, cell)
        expect.soft(two.landing.focused, `${cell}: (2) the landing before Shift+Tab`).toBe(true)
        await page.keyboard.press('Shift+Tab')
        await expectClosedToInput(page, `${cell}: Shift+Tab from the landing`)

        // (3) Escape from the landing: the same
        const three = await enterRow(page, cell)
        expect.soft(three.landing.focused, `${cell}: (3) the landing before Escape`).toBe(true)
        await page.keyboard.press('Escape')
        await expectClosedToInput(page, `${cell}: Escape from the landing`)

        // (4) Enter on the landing: the field list, the search focused, the cursor's row kept
        const four = await enterRow(page, cell)
        expect.soft(four.landing.focused, `${cell}: (4) the landing before Enter`).toBe(true)
        await page.keyboard.press('Enter')
        await expect.soft(page.getByTestId(SEARCH_ID), `${cell}: Enter on the landing returns to the field list`).toBeVisible({ timeout: 2_000 })
        await page.waitForTimeout(120)
        const p = await readFacts(page)
        console.log(`${cell}: Enter on the landing -> ${JSON.stringify(p.focus)} ${desc(p)}`)
        expectNamed(p, `${cell}: Enter on the landing`)
        expect.soft(p.focus.testid, `${cell}: the search is focused`).toBe('filter-picker-search')
        expect.soft(selectedOf(p)[0]?.testid, `${cell}: the cursor rests on the row it rested on`).toBe(four.row.testid)
        clean(cell)
      })

      // PIN 4: a click on a row: the landing's focus and word (never the ring: a pointer entry lights none)
      test('pin 4: a click on a row lands focus alike', async ({ page, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} pin 4`
        await openByKeyboard(page)
        await showList(page)
        const p = await readFacts(page)
        const row = p.rows[0]!
        await page.getByTestId(row.testid).click()
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        const landing = await readLanding(page, row)
        expectLanding(landing, row, cell, { ring: false, where: 'a click on the row' })
        clean(cell)
      })

      // PIN 5: the picker speaks its empty search and its group switches
      test('pin 5: the picker speaks its empty search and its group switches', async ({ page, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} pin 5`
        await openByKeyboard(page)
        await showList(page)
        let live = await liveWord(page)
        expect.soft(live.role ?? '', `${cell}: the region's role`).toBe('status')
        expect.soft(live.ariaLive ?? '', `${cell}: the region is polite`).toBe('polite')
        // a search that matches nothing: "No matching field."
        await markLive(page)
        await typeLetters(page, 'zzz', () => Promise.resolve())
        live = await liveWord(page)
        console.log(`${cell}: "zzz" -> live ${JSON.stringify(live)}`)
        expect(live.text, `${cell}: a search that matches nothing speaks "No matching field."`).toBe('No matching field.')
        expect.soft(live.marked, `${cell}: the region's node was replaced at the word`).toBe(false)
        // cleared: no other word
        await page.getByTestId('filter-picker-search').fill('')
        await frame(page)
        live = await liveWord(page)
        expect(live.text, `${cell}: cleared: no other word`).toBe('No matching field.')
        // PageDown and PageUp: "<group label>, <n> fields", the label and the count read from the shown group's nav row
        const navFacts = () =>
          page.evaluate(() => {
            const n = document.querySelector<HTMLElement>('[data-testid="filter-picker"] .tfp-navrow[aria-current="true"]')
            return { label: (n?.querySelector('.tfp-navlabel')?.textContent ?? '').trim(), count: Number(n?.querySelector('.tfp-navcount')?.textContent ?? '0'), testid: n?.dataset.testid ?? '' }
          })
        for (const key of ['PageDown', 'PageUp'] as const) {
          await markLive(page)
          const from = await navFacts()
          await page.getByTestId('filter-picker-search').focus()
          await page.keyboard.press(key)
          await frame(page)
          await page.waitForTimeout(120)
          const shown = await navFacts()
          live = await liveWord(page)
          console.log(`${cell}: ${key} from ${JSON.stringify(from)} -> shown ${JSON.stringify(shown)}; live ${JSON.stringify(live)}`)
          expect(shown.testid, `${cell}: ${key} switched the group`).not.toBe(from.testid)
          expect(shown.label, `${cell}: ${key}: the shown group's label is read`).not.toBe('')
          expect(live.text, `${cell}: ${key} speaks the shown group's label and its count`).toBe(`${shown.label}, ${shown.count} field${shown.count === 1 ? '' : 's'}`)
          expect.soft(live.marked, `${cell}: ${key}: the region's node was replaced at the word`).toBe(false)
          expectNamed(await readFacts(page), `${cell}: ${key}`)
        }
        clean(cell)
      })

      // THE GUARDS (design 4): green on the tip and after
      test('the guards: the pick lands on the input, Back returns to the list, the walk leaves by K3, the condition popover lands as before', async ({ page, clean }) => {
        test.setTimeout(180_000)
        const cell = `${tier} guards`
        // the pick by pointer: the card closes, focus on the input, the overlay open
        await openByKeyboard(page)
        await showList(page)
        const row = (await readFacts(page)).rows[0]!
        await page.getByTestId(row.testid).click()
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        const boxes = page.locator(`${STEP} .vstep-check`)
        expect(await boxes.count(), `${cell}: the row's values list`).toBeGreaterThan(0)
        await boxes.first().click()
        await expect(page.getByTestId('filter-value-commit')).toBeEnabled()
        await page.getByTestId('filter-value-commit').click()
        await expectClosedToInput(page, `${cell}: the pick by pointer`)

        // Back by pointer: the field list, the search focused, the cursor kept
        await openByKeyboard(page)
        await showList(page)
        const kept = await cursorTo(page, 1, cell)
        await page.keyboard.press('Enter')
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        await page.getByRole('button', { name: /^Back to the field list/ }).click()
        await expect(page.getByTestId(SEARCH_ID)).toBeFocused()
        const p = await readFacts(page)
        console.log(`${cell}: Back -> ${JSON.stringify(p.focus)} ${desc(p)}`)
        expect(p.step, `${cell}: Back returns to the field list`).toBe(false)
        expect(selectedOf(p), `${cell}: Back: one option reads selected`).toHaveLength(1)
        expect(selectedOf(p)[0]?.testid, `${cell}: Back keeps the cursor's row`).toBe(kept.testid)

        // the walk out of the picker by K3: Tab from the search through the nav and saved rows, then the card closes
        await openByKeyboard(page)
        const walk: string[] = []
        let out = false
        for (let i = 0; i < 12; i++) {
          await page.keyboard.press('Tab')
          await page.waitForTimeout(90)
          const f = (await readFacts(page)).focus
          walk.push(f.inPicker ? `${f.tag}[${f.testid ?? f.text}]` : `OUT ${f.tag}[${f.testid ?? f.text}]`)
          if (!f.inPicker) {
            out = true
            break
          }
        }
        console.log(`${cell}: the walk ${JSON.stringify(walk)}`)
        expect(out, `${cell}: the walk leaves the picker`).toBe(true)
        await expect(page.locator(PANEL), `${cell}: K3 closes the card`).toHaveCount(0, { timeout: FADE + 2_000 })

        // the condition popover's landing is unmoved: a field chip's value step lands wherever it did, never its Back button
        await page.goto(`/projects/${PROJECT}/testruns?filter=verdict==failed`)
        await appReady(page)
        const bar = page.getByTestId('tor-filter-bar')
        await expect(bar.locator('.tok.field .fieldkey')).toHaveText(['verdict'])
        await bar.locator('.tok.field').first().click()
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        await page.waitForTimeout(450)
        const c = await readFacts(page)
        console.log(`${cell}: the condition popover's landing ${JSON.stringify(c.focus)}`)
        expect(c.focus.label, `${cell}: the condition popover does not land on the step's Back button`).not.toBe('Back to the field list: verdict')
        clean(cell)
      })

      // the inline picker (the expand dialog's nested bar) lands alike
      test('the inline picker lands alike', async ({ page, clean }) => {
        test.setTimeout(120_000)
        const cell = `${tier} inline`
        await page.goto(`/projects/${PROJECT}/testruns`)
        await appReady(page)
        // an empty filter has no Expand verb (openspec simplify-filter-field, R7): the shortcut opens the dialog
        await page.getByTestId('filter-input').focus()
        await page.keyboard.press('Control+Shift+F')
        await page.getByTestId('filter-dialog').waitFor()
        const add = page.locator('[data-testid="filter-dialog"] [data-testid="filter-add"]')
        await add.focus()
        await page.keyboard.press('Enter')
        await expect(page.getByTestId(SEARCH_ID)).toBeVisible()
        await page.waitForTimeout(450)
        await showList(page)
        const row = selectedOf(await readFacts(page))[0]!
        expect(row, `${cell}: the cursor rests on a row`).toBeTruthy()
        await page.keyboard.press('Enter')
        await expect(page.getByTestId(STEP_ID)).toBeVisible()
        expectLanding(await readLanding(page, row), row, cell, { ring: true, where: 'the inline picker', place: 'inline' })
        clean(cell)
      })
    })
  }
}

// ── THE PICKER OPENS BY POINTER (openspec fix-phone-tier-report-and-picker-
//    defects, item 3 / design 3) ─────────────────────────────────────────────
//
// THE FINDING (measured on the tip, cont/item3-filter-plus-verb, four tiers
// in both themes): a POINTER click on the plus verb targeted the BAR
// (`DIV.torf-bar`, editing) and the picker never mounted (8 of 8); Enter
// opened (8 of 8). THE CAUSE: the root's @focusin sets `inputFocused`, so the
// press's focus move on the verb flipped the bar into its absolute editing
// overlay under the cursor mid-click, and the click landed on the bar. THE
// GUARD: `@pointerdown.prevent` on the verb (the +N overflow counter's own
// landed class). THE PIN: at 390 with touch a real TAP, at 1440 a click, both
// themes: the click's target is the verb, the picker mounts, its search is
// focused. ON THE TIP: RED (no picker within the wait; the target the bar).
test.describe('the plus verb opens the picker by pointer (the pointerdown focus guard)', () => {
  for (const size of SIZES) {
    test.describe(`${size.width}${size.touch ? ' touch' : ''}`, () => {
      test.use({ viewport: { width: size.width, height: size.height }, hasTouch: size.touch, isMobile: size.touch, reducedMotion: 'reduce' })
      for (const theme of ['light', 'dark'] as const) {
        test(`a ${size.touch ? 'real tap' : 'click'} on the plus verb mounts the picker with its search focused (${theme})`, async ({ page, clean }) => {
          // the theme by the H1 recipe: the media emulated, the page navigated
          // ONCE, nothing stored to shadow it (fix round 1, the UI review's
          // F3: two navigations ~30 ms apart strand the app's redirect; a
          // stored mode written before the first boot pins that theme)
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
          await page.goto(`/projects/${PROJECT}/testruns`)
          await appReady(page)
          await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
          const add = page.getByTestId('filter-add').first()
          await expect(add).toBeVisible()
          // a capture-phase click listener reads the event's target (the tip's measure read the bar)
          await page.evaluate(() => {
            const w = window as unknown as { __phnClicks: string[] }
            w.__phnClicks = []
            document.addEventListener('click', (e) => {
              const t = e.target as HTMLElement
              // the target names its VERB (the icon's path inside the plus is the verb's; at 390 the tap reads the button itself)
              const verb = t.closest('[data-testid]')
              w.__phnClicks.push(`${verb?.tagName ?? t.tagName}[${verb?.getAttribute('data-testid') ?? String(t.className).split(' ')[0]}]`)
            }, { capture: true })
          })
          const input = size.touch ? 'a real tap' : 'a click'
          if (size.touch) await add.tap()
          else await add.click()
          await expect(page.getByTestId(SEARCH_ID), `${input} on the plus verb mounts the picker`).toBeVisible()
          await expect.poll(() => page.evaluate(() => document.activeElement?.getAttribute('data-testid') ?? ''), { message: 'the picker\'s search is focused' }).toBe(SEARCH_ID)
          const target = await page.evaluate(() => (window as unknown as { __phnClicks: string[] }).__phnClicks.at(-1) ?? '')
          console.log(`${size.width} ${theme}: ${input} -> target ${target}`)
          expect(target, `${size.width} ${theme}: the click lands on the verb`).toBe('BUTTON[filter-add]')
          await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
          clean(`${size.width} ${theme}: the plus verb by pointer`)
        })
      }
    })
  }
})

