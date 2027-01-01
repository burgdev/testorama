/**
 * Lists scroll-fade spec (fable Block 0 R5, §2.3 + D3 + §2.4 compact
 * toolbars), RE-READ for the page anatomy (openspec add-ui-page-anatomy,
 * task 2.A1; fix-web-red-set task 2): the List tables below 1024 are no
 * longer scroll-fade tables. Test runs, the List master, is on the
 * anatomy (lane A1): below 1024 its table becomes two-line TorListRow
 * rows with no sideways scroll (D4 / R-U6), its pinned identity column,
 * its edge fade and the sticky-column composable RETIRED; from 1024 the
 * semantic table stays, its rows `TorListRow as="tr"`. Milestones left
 * the scroll-fade posture in lane A1b, the same wave (the List anatomy
 * retires the scroller, the pin and the fade on that view too): this
 * spec, A1's by name, takes it out of the scroll-fade loops and pins its
 * retirement by its cause. Storage kept the posture until its own lane
 * (F), which removed it in its commit, wave 4 (the straddler's one owner
 * at a time): no table below 1024 scrolls any more, and the loop that
 * pinned the ones that still did is gone with its last member.
 *
 * THE COMPACT TOOLBAR (§2.4) is the page header's `actions` now
 * (TorPageHeader): Auto + refresh inline, the secondary verbs behind the
 * one TorToolbarMore. The menu is a TorPopover (S6b) that teleports its
 * panel into the shell's layer container under body, so the rows that
 * read it mount with the shell outlets and read the menu in the
 * DOCUMENT, never in the wrapper; the engine's exit fade (120 ms,
 * TorPopover.vue:124) rides the fake clock through pastOwnTimer
 * (helpers/stableFact.ts, design 2 clause 3): the fix-web-red-set rows
 * 123 to 126, each stale by that cause (the old spec read the menu
 * inside the wrapper and mounted no outlets).
 *
 * jsdom lays nothing out and computes no media queries. The DOM wiring
 * is asserted mounted (the tier swap through steered MediaQueryLists,
 * the viewport.spec pattern), the GEOMETRY law is pinned at its source
 * as the absence of any scroller below 1024 (the scrollLaw precedent),
 * and the narrow window is proven by the numbers with a stubbed scrollport.
 */
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { ensureShellOutlets, openLayers, popLayer } from '@/components/ui/layers'
import { pastOwnTimer } from './helpers/stableFact'

const apiMock = vi.fn()
const downloadMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  downloadUrl: (...a: unknown[]) => downloadMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const { COMPACT_MAX, NARROW_MAX } = await import('@/lib/viewport')
const TestRunTable = (await import('@/components/TestRunTable.vue')).default
const RunSortMenu = (await import('@/components/runs/RunSortMenu.vue')).default
const TorToolbarMore = (await import('@/components/ui/TorToolbarMore.vue')).default
import type { TestRunItem } from '@/api/types'

/** source text of a workspace file (vitest stubs CSS — read the bytes) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}

const runTableVue = src('../src/components/TestRunTable.vue')
const runSortVue = src('../src/components/runs/RunSortMenu.vue')
const runListRowVue = src('../src/components/runs/RunListRow.vue')
const runTriageVue = src('../src/components/runs/RunTriage.vue')
const runsVue = src('../src/views/TestRunsView.vue')
const milestonesVue = src('../src/components/milestones/MilestonesTable.vue')
const storageVue = src('../src/views/StorageView.vue')
// fix-case-view: CasesView LEFT the scroll-table family — the redesign
// turned it into the master-detail pane list (.lscroll, a VERTICAL
// scroller with the thin bar + the data-scroll fades); no horizontal
// overflow, no pinned identity column. Its pins moved out of this spec.
// add-ui-page-anatomy (A1): TestRunTable left it too: below 1024 the
// two-line rows; its retirement is pinned in its own describe below.

/** true when a CSS rule `selector { … decl … }` exists in source
 *  (rules may sit indented inside @media blocks — the lookbehind
 *  tolerates the leading whitespace) */
function ruleHas(source: string, selector: string, decl: string): boolean {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  // the selector may lead a comma group (`sel,\n  sel2 { … }`)
  const re = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{[^}]*${esc(decl)}`)
  return re.test(source)
}

const now = Date.now()
const RUN: TestRunItem = {
  id: 'r1',
  projectId: 'demo',
  lifecycle: 'finished',
  verdict: 'passed',
  createdAt: now,
  resultSeq: 1,
  externalRef: 'main#42',
  counters: { passed: 2, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 },
}

function mountTable(extra: Record<string, unknown> = {}) {
  return mount(TestRunTable, {
    props: { project: 'demo', items: [RUN], order: 'created:desc', total: 1, loadingMore: false, ...extra },
    global: { stubs: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
  })
}

// ── the steerable tiers (the viewport.spec pattern: one mql per query,
// a blanket matches:true would assert two tiers at once) ──────────────
function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: (_k: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    },
    removeEventListener: (_k: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    },
  }
}
const compactMql = makeMql(false)
const narrowMql = makeMql(false)
function stubTiers() {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => (query.includes(`max-width: ${COMPACT_MAX}px)`) ? compactMql : narrowMql)),
  )
}

/** TorPopover's exit fade, the product's constant cited by line */
const EXIT_MS = 120 // TorPopover.vue:124
/** the fake clock for a row that passes the engine's timers: installed
 *  before the mount (the mount's own macrotask yield is answered by the
 *  auto-tick) and dead with the test */
function fakeClock() {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  onTestFinished(() => {
    vi.useRealTimers()
  })
}
/** the teleported menu: the engine's panel in the DOCUMENT (its own
 *  layer container under body), never in the wrapper */
const tmoreMenu = () => document.querySelector<HTMLElement>('[data-testid="tmore-menu"]')
const menuItem = (label: string) =>
  [...(tmoreMenu()?.querySelectorAll<HTMLButtonElement>('.menu-item') ?? [])].find((b) => b.textContent?.includes(label))

beforeEach(() => {
  setActivePinia(createPinia())
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  Element.prototype.scrollTo = () => {}
  vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
  apiMock.mockReset()
  apiMock.mockImplementation(async (path: string) => {
    const p = String(path)
    if (p.includes('/settings/label-kinds')) return { data: [] }
    if (p.endsWith('/filters')) return { data: [] }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testcases')) return { data: [], page: { total: 0 } }
    if (p.endsWith('/testruns')) return { data: [RUN], page: { total: 1 } }
    return { data: [] }
  })
  downloadMock.mockReset()
  downloadMock.mockResolvedValue(undefined)
})

afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, EXIT_MS + 40))
  for (const l of [...openLayers()]) popLayer(l)
  vi.unstubAllGlobals()
  compactMql.matches = false
  narrowMql.matches = false
  document.body.innerHTML = ''
})

describe('TestRunTable, the window\'s estimate follows the pointer (fix-touch-floors-rest, lot 5)', () => {
  /** jsdom lays nothing out: a viewport of 720 lets the window bound the
   *  rows, and each row stays unmeasured (its offsetHeight reads 0) */
  function layViewport() {
    Object.defineProperty(document.documentElement, 'clientHeight', { value: 720, configurable: true })
    onTestFinished(() => {
      delete (document.documentElement as { clientHeight?: number }).clientHeight
    })
  }
  const ROWS = 100
  const items = Array.from({ length: ROWS }, (_, i) => ({ ...RUN, id: `r${i}` }))

  it.each([
    { pointer: 'coarse', row: 45 },
    { pointer: 'fine', row: 35 },
  ])('a $pointer pointer: the spacer counts each unmeasured row at $row', async ({ pointer, row }) => {
    layViewport()
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => (query === '(pointer: coarse)' ? makeMql(pointer === 'coarse') : makeMql(false))),
    )
    const w = mountTable({ items, total: ROWS })
    await flushPromises()
    const end = Number(w.find('[data-testid="testrun-table"]').attributes('data-vend'))
    expect(end, 'more rows than the window').toBeGreaterThan(0)
    expect(end, 'more rows than the window').toBeLessThan(ROWS)
    const spacers = w.findAll('tbody[aria-hidden="true"] > tr')
    expect(spacers, 'the list\'s top: one spacer, below the window').toHaveLength(1)
    expect((spacers[0]!.element as HTMLElement).style.height).toBe(`${(ROWS - end) * row}px`)
    w.unmount()
  })

  // openspec fix-touch-rest, R7 (C8): the two-line list asks the pointer too
  it.each([
    { pointer: 'coarse', row: 45 },
    { pointer: 'fine', row: 42 },
  ])('below 1024, a $pointer pointer: the list\'s spacer counts each unmeasured row at $row', async ({ pointer, row }) => {
    layViewport()
    const narrowTier = `(min-width: ${COMPACT_MAX + 1}px) and (max-width: ${NARROW_MAX}px)`
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => (query === '(pointer: coarse)' ? makeMql(pointer === 'coarse') : makeMql(query === narrowTier))),
    )
    const w = mountTable({ items, total: ROWS })
    await flushPromises()
    const list = w.find('[data-testid="testrun-list"]')
    const end = Number(list.attributes('data-vend'))
    expect(end, 'more rows than the window').toBeGreaterThan(0)
    expect(end, 'more rows than the window').toBeLessThan(ROWS)
    const spacers = list.findAll(':scope > div[aria-hidden="true"]')
    expect(spacers, 'the list\'s top: one spacer, below the window').toHaveLength(1)
    expect((spacers[0]!.element as HTMLElement).style.height).toBe(`${(ROWS - end) * row}px`)
    w.unmount()
  })
})

describe('TestRunTable, the List master (add-ui-page-anatomy task 2.A1): no scroll-fade table below 1024', () => {
  it('wide (1024 and up): the semantic table stays, its rows TorListRow as="tr" (L30), no pin and no fade', () => {
    stubTiers()
    const w = mountTable()
    const table = w.find('table.ltable[data-testid="testrun-table"]')
    expect(table.exists()).toBe(true)
    // the window rows are the primitive's tr form, the cells the host's
    const row = w.find('tbody.vwin tr.tor-list-row[data-testrun="r1"]')
    expect(row.exists()).toBe(true)
    expect(row.element.tagName).toBe('TR')
    expect(row.findAll('td')).toHaveLength(7)
    // the retired posture: no [data-scroll] scroller, no pinned cell,
    // no fade state on the wrap
    expect(w.find('[data-scroll]').exists()).toBe(false)
    expect(w.find('.pin').exists()).toBe(false)
    expect(w.find('[data-fade]').exists()).toBe(false)
    w.unmount()
  })

  it('below 1024: the tier switch renders the <ul> of two-line TorListRow rows, never a table', async () => {
    stubTiers()
    narrowMql.matches = true
    const w = mountTable({ items: [RUN, { ...RUN, id: 'r2' }], total: 2 })
    // the tier is read on mount (useViewport's matchMedia wiring), one
    // tick after the first render
    await flushPromises()
    expect(w.find('table').exists()).toBe(false)
    const list = w.find('[data-testid="testrun-list"]')
    expect(list.exists()).toBe(true)
    const rows = w.findAll('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')
    expect(rows).toHaveLength(2)
    // the two-line form (the recipe's two lines), the hairline between
    expect(rows[0]!.classes()).toContain('is-two-line')
    expect(rows[0]!.classes()).toContain('tor-list-row-sep')
    expect(rows[0]!.findAll('.tor-list-row-line')).toHaveLength(2)
    // THE RECIPE (the fix round's P1-1): line 1 reads status, id (the
    // ref, the identity) and meta; line 2 the title (the human title, the
    // name) with the counts at its trailing edge. The ref is no longer
    // stacked over its title on line 1 (the three-line row the opus UI
    // review rejected)
    const line1 = rows[0]!.findAll('.tor-list-row-line')[0]!
    expect(line1.find('.tor-list-row-status .tor-status-label:not(.rl-status-fit)').exists()).toBe(true)
    expect(line1.find('.tor-list-row-id a.ref').text()).toBe('main#42')
    expect(line1.find('.tor-list-row-title').exists(), 'the ref is not stacked over its title on line 1').toBe(false)
    expect(line1.find('.tor-list-row-meta').text()).toMatch(/just now|ago/)
    const line2 = rows[0]!.findAll('.tor-list-row-line')[1]!
    expect(line2.find('.tor-list-row-counts .counters').exists()).toBe(true)
    // a run whose human title differs carries it on line 2 (the title
    // part, the one that shrinks), after the ref in the visual order
    const titled = mountTable({ items: [{ ...RUN, id: 'r9', title: 'Nightly battery' }], total: 1 })
    await flushPromises()
    const row = titled.find('li.tor-list-row[data-testrun="r9"]')
    expect(row.findAll('.tor-list-row-line')[0]!.find('.tor-list-row-title').exists()).toBe(false)
    expect(row.findAll('.tor-list-row-line')[1]!.find('.tor-list-row-title').text()).toBe('Nightly battery')
    expect(row.findAll('.tor-list-row-line')[1]!.find('.tor-list-row-counts .counters').exists()).toBe(true)
    expect(row.element.getAttribute('aria-labelledby')!.split(' ').length, 'the name: every part in visual order').toBe(5)
    // THE TITLE KEEPS A MINIMUM (the second fix round's P1-1): a row
    // WITHOUT a distinct title has no title part at all (the recipe
    // leaves the slot out, so an empty part never claims the minimum and
    // pushes the chips under nothing); its name lists four parts
    const untitled = rows.find((r) => r.attributes('data-testrun') === 'r1')!
    expect(untitled.find('.tor-list-row-title').exists(), 'no title part without a distinct title').toBe(false)
    expect(untitled.element.getAttribute('aria-labelledby')!.split(' ').length).toBe(4)
    expect(untitled.findAll('.tor-list-row-line')[1]!.find('.tor-list-row-counts .counters').exists(), 'the counts group alone on line 2').toBe(true)
    // at source (jsdom lays nothing out): the minimum is built from
    // tokens (eight of the title's own size), the wrap decision on line 2
    // is made against it (flex-basis, no shrink), and line 2 wraps. The
    // counts are no block (simplify-phone-lists R4): the chips and the
    // bar-and-rate pair are each an item of the line, so the chips stand
    // beside the title while the pair alone takes the next line
    expect(ruleHas(runListRowVue, '.run-list-row', '--rl-title-min: calc(var(--tor-text-xs) * 8)'), 'the minimum: the xs token times eight, never a raw number').toBe(true)
    expect(ruleHas(runListRowVue, '.run-list-row :deep(.tor-list-row-title)', 'flex: 1 0 var(--rl-title-min)'), 'the title part: grow, never shrink below the minimum').toBe(true)
    expect(ruleHas(runListRowVue, '.run-list-row :deep(.tor-list-row-line + .tor-list-row-line)', 'flex-wrap: wrap'), 'line 2 wraps: what does not fit moves under the title').toBe(true)
    expect(ruleHas(runListRowVue, '.rl-counts', 'display: contents'), 'the chips and the pair are line 2\'s own items').toBe(true)
    expect(runListRowVue.includes(':lines="lines"'), 'the recipe follows the title\'s presence').toBe(true)
    expect(runListRowVue.includes('v-if="hasDistinctTitle"'), 'the title slot is provided only for a distinct title').toBe(true)
    expect(/min-width:\s*\d+px/.test(runListRowVue), 'no raw pixel minimum in the row file').toBe(false)
    // the rate rides the bar's pair (never a line of its own)
    expect(row.find('.tor-list-row-counts .rl-pair > .counters').exists(), 'the bar inside the pair').toBe(true)
    expect(row.find('.tor-list-row-counts .rl-pair > .rl-rate').exists(), 'the rate inside the pair').toBe(true)
    titled.unmount()
    // ONE TITLE X (P1-2): the status part is a fixed size, the palette's
    // widest verdict word laid invisibly under the row's own (the sizer
    // is aria-hidden; the row's verdict is the visible label)
    const status = rows[0]!.find('.tor-list-row-status .rl-status')
    expect(status.exists()).toBe(true)
    expect(status.find('.rl-status-fit').attributes('aria-hidden')).toBe('true')
    expect(status.find('.rl-status-fit').text()).toBe('no results')
    expect(status.find('.tor-status-label:not(.rl-status-fit)').text()).toBe('passed')
    expect(ruleHas(runListRowVue, '.rl-status', 'display: inline-grid'), 'the two labels share one grid cell (the width is the widest word\'s)').toBe(true)
    expect(ruleHas(runListRowVue, '.rl-status-fit', 'visibility: hidden'), 'the sizer is invisible, its width kept').toBe(true)
    // the ref shrinks and ellipsizes on line 1 (the primitive's id part
    // does not: the host's interim rule, routed to P)
    expect(ruleHas(runListRowVue, '.run-list-row :deep(.tor-list-row-id)', 'flex: 1 1 auto'), 'the identity takes the rest of its line').toBe(true)
    expect(ruleHas(runListRowVue, '.run-list-row :deep(.tor-list-row-id)', 'text-overflow: ellipsis'), 'a long ref ellipsizes').toBe(true)
    // the gap rides the token (the review's P2), never a raw 6px
    expect(ruleHas(runListRowVue, '.rl-pair', 'gap: var(--tor-space-1-5)'), 'the pair\'s gap is the 6px token').toBe(true)
    expect(runListRowVue.includes('gap: 6px'), 'no raw 6px gap').toBe(false)
    w.unmount()
  })

  it('below 1024: ONE sort control at the control height, sentence case, naming the current sort; its TorPopover menu carries the keys (menuitemradio) and the direction; no aria-sort on the button (the fix round\'s P1-3, code item 2)', async () => {
    fakeClock()
    stubTiers()
    narrowMql.matches = true
    // the list's card holds no control of its own (simplify-phone-lists R2:
    // the page's quick row holds it, so it stands where the card does not)
    const table = mountTable({ items: [RUN, { ...RUN, id: 'r2' }], total: 2 })
    await flushPromises()
    expect(table.find('[data-testid="testrun-sort"]').exists()).toBe(false)
    table.unmount()
    const w = mount(RunSortMenu, { attachTo: document.getElementById('app')!, props: { order: 'created:desc' } })
    await flushPromises()
    // the strip is gone; the control is one button
    expect(w.find('.sortstrip').exists()).toBe(false)
    expect(w.find('button.sortbtn').exists()).toBe(false)
    const trigger = w.find('[data-testid="testrun-sort-trigger"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.text()).toBe('Sort: Created')
    // the attribute belongs to a column header: never on the button
    expect(trigger.attributes('aria-sort')).toBeUndefined()
    expect(trigger.attributes('aria-haspopup')).toBe('menu')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(runTableVue.includes(':aria-sort="sortOf(col.key)"'), 'the strip\'s aria-sort on a button is gone at source').toBe(false)
    // the control height and sentence case, pinned at source (jsdom
    // computes no CSS)
    expect(ruleHas(runSortVue, '.sortctl', 'height: var(--tor-control-h)'), 'the control sits at --tor-control-h').toBe(true)
    expect(runSortVue.includes('class="sortctl tor-hit"'), 'the coarse-pointer hit extension').toBe(true)
    const sortctlBlock = runSortVue.slice(runSortVue.indexOf('.sortctl {'), runSortVue.indexOf('.sortctl:hover'))
    expect(sortctlBlock.includes('text-transform: uppercase'), 'sentence case, no uppercase').toBe(false)
    // the gap is the space token (the second fix round's P2), never a raw 7px
    expect(ruleHas(runSortVue, '.sortctl', 'gap: var(--tor-space-2)'), 'the control\'s gap rides the space token').toBe(true)
    expect(runSortVue.includes('gap: 7px'), 'no raw 7px gap left in the control').toBe(false)
    // THE DIRECTION IS AN ARROW (the second fix round's P2): the registry\'s
    // `back` glyph turned by the direction, never a chevron (the chevrons
    // read as carets: the Group by trigger\'s dropdown, the open menu); the
    // DOM carries the class the turn hangs on, `asc` by the order
    const dirIcon = trigger.find('.sortctl-dir')
    expect(dirIcon.exists(), 'the direction glyph on the control').toBe(true)
    expect(dirIcon.classes(), 'descending by the default: no asc').not.toContain('asc')
    expect(runSortVue.includes("'chevron-up' : 'chevron-down'"), 'no chevron pair for the direction').toBe(false)
    expect(runSortVue.includes('class="sortctl-dir"'), 'the glyph wears the class the turn hangs on').toBe(true)
    expect(ruleHas(runSortVue, '.sortctl-dir :deep(svg)', 'transform: rotate(-90deg)'), 'the registry\'s left arrow turned down: descending').toBe(true)
    expect(ruleHas(runSortVue, '.sortctl-dir.asc :deep(svg)', 'transform: rotate(90deg)'), 'turned up: ascending').toBe(true)
    expect(ruleHas(runSortVue, '.dir-ico :deep(svg)', 'transform: rotate(-90deg)'), 'the menu\'s direction pair wears the same arrow').toBe(true)
    // the menu is the engine\'s (teleported into the shell\'s layer container)
    await trigger.trigger('click')
    const menu = document.querySelector<HTMLElement>('[data-testid="testrun-sort-menu"]')
    expect(menu, 'the menu renders in the document, not the wrapper').toBeTruthy()
    expect(menu!.closest('.tor-pop')?.getAttribute('role')).toBe('menu')
    // the keys, read apart from the direction pair (its two are menu choices too)
    const keys = [...(menu!.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]:not([data-testid^="sort-dir-"])') ?? [])]
    expect(keys.map((b) => b.querySelector('.mi-label')?.textContent?.trim())).toEqual(['Created', 'Verdict', 'Test run', 'Started', 'Run totals', 'Pass rate'])
    expect(keys.map((b) => b.getAttribute('aria-checked'))).toEqual(['true', 'false', 'false', 'false', 'false', 'false'])
    expect(keys.map((b) => b.getAttribute('data-testid'))).toEqual(['sort-created', 'sort-verdict', 'sort-external_ref', 'sort-start', 'sort-total', 'sort-success_ratio'])
    const dirDesc = menu!.querySelector<HTMLButtonElement>('[data-testid="sort-dir-desc"]')!
    const dirAsc = menu!.querySelector<HTMLButtonElement>('[data-testid="sort-dir-asc"]')!
    expect(dirDesc.getAttribute('aria-checked')).toBe('true')
    expect(dirAsc.getAttribute('aria-checked')).toBe('false')
    // the pick: a new key opens descending, the menu closes (the exit
    // fade on the fake clock)
    keys[3]!.click()
    await pastOwnTimer(EXIT_MS)
    expect(w.emitted('update:order')?.[0]).toEqual(['start:desc'])
    expect(document.querySelector('[data-testid="testrun-sort-menu"]')).toBeNull()
    // the control names the picked key and its direction
    await w.setProps({ order: 'start:desc' })
    expect(w.find('[data-testid="testrun-sort-trigger"]').text()).toBe('Sort: Started')
    // the direction pair: the current key the other way
    await w.find('[data-testid="testrun-sort-trigger"]').trigger('click')
    document.querySelector<HTMLButtonElement>('[data-testid="sort-dir-asc"]')!.click()
    expect(document.querySelector('[data-testid="sort-dir-asc"] .dir-ico')!.classList.contains('asc'), 'the menu\'s ascending row wears it too').toBe(true)
    expect(document.querySelector('[data-testid="sort-dir-desc"] .dir-ico')!.classList.contains('asc'), 'the menu\'s descending row does not').toBe(false)
    await pastOwnTimer(EXIT_MS)
    expect(w.emitted('update:order')?.[1]).toEqual(['start:asc'])
    // ascending: the arrow turns up (the class flips with the order)
    await w.setProps({ order: 'start:asc' })
    expect(w.find('[data-testid="testrun-sort-trigger"] .sortctl-dir').classes(), 'ascending wears asc').toContain('asc')
    // the current key, picked again, flips (the th\'s toggle)
    await w.setProps({ order: 'start:asc' })
    await w.find('[data-testid="testrun-sort-trigger"]').trigger('click')
    expect(document.querySelector('[data-testid="sort-start"]')?.getAttribute('aria-checked')).toBe('true')
    document.querySelector<HTMLButtonElement>('[data-testid="sort-start"]')!.click()
    await pastOwnTimer(EXIT_MS)
    expect(w.emitted('update:order')?.[2]).toEqual(['start:desc'])
    // the wide table\'s th keeps ITS aria-sort (valid on a columnheader)
    expect(runTableVue.includes(':aria-sort="sortOf(\'verdict\')"')).toBe(true)
    w.unmount()
  })

  it('THE WINDOW STAYS: below 1024 the mounted rows stay near the viewport (the list is never un-virtualized)', async () => {
    stubTiers()
    narrowMql.matches = true
    // a scrollport jsdom can measure: the host div scrolls (clientHeight
    // 400, scrollHeight far larger), so useVirtualList windows the list
    const host = document.createElement('div')
    Object.defineProperty(host, 'clientHeight', { get: () => 400, configurable: true })
    Object.defineProperty(host, 'scrollHeight', { get: () => 380_000, configurable: true })
    document.body.append(host)
    // the list mounts empty first (the page's own order: the body, then
    // the walk lands), so the window binds its scrollport before the
    // rows arrive, as in the app
    const w = mount(TestRunTable, {
      props: { project: 'demo', items: [], order: 'created:desc', total: 0 },
      attachTo: host,
      global: { stubs: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    const items = Array.from({ length: 10_000 }, (_, i) => ({ ...RUN, id: `r${i}` }))
    await w.setProps({ items, total: items.length })
    await flushPromises()
    const mounted = w.findAll('li.tor-list-row[data-testrun]').length
    // the viewport's ~10 rows (400 / 42: the measured two-line pitch,
    // 41.89) plus the overscan on both sides: tens of rows mount for ten
    // thousand, never the whole list
    expect(mounted).toBeGreaterThan(0)
    expect(mounted).toBeLessThan(60)
    const list = w.find('[data-testid="testrun-list"]')
    expect(Number(list.attributes('data-vstart'))).toBe(0)
    expect(Number(list.attributes('data-vend'))).toBe(mounted)
    w.unmount()
    host.remove()
    // the estimate under a fine pointer is the MEASURED two-line pitch (the
    // fix round's P1-1: 41.89 on the journey server at 390 and 820), pinned
    // at source beside the coarse pointer's 45 (openspec fix-touch-rest, R7:
    // the cells above); never the primitive's floor and never a host height
    // (L30's CSS arm)
    expect(runTableVue.match(/nlist = useVirtualList\(\{[\s\S]*?estimate: rowEstimate\((\d+)\)/)?.[1]).toBe('42')
    expect(ruleHas(runListRowVue, '.run-list-row', 'min-height'), 'no host height on the row').toBe(false)
    expect(runListRowVue.includes('min-height'), 'no min-height anywhere in the row file').toBe(false)
  })

  it('the new-items pill reads "test runs" in two words (the copy ruling, design 5; the view\'s own pill the same)', () => {
    stubTiers()
    const w = mountTable({ pendingCount: 3 })
    const pill = w.find('[data-testid="runs-new-items"]')
    expect(pill.exists()).toBe(true)
    expect(pill.text()).toBe('3 new test runs · Show')
    w.unmount()
    const one = mountTable({ pendingCount: 1 })
    expect(one.find('[data-testid="runs-new-items"]').text()).toBe('1 new test run · Show')
    one.unmount()
  })

  it('the triage chips are one family (runs/RunTriage.vue), and the live word rides the accent text pair (AA on the pane: the A1 sweep\'s axe cell)', () => {
    expect(runTableVue.includes('<RunTriage'), 'the table mounts RunTriage').toBe(true)
    expect(ruleHas(runTriageVue, '.lifecycle.live', 'color: var(--color-intent-primary-text)'), 'the live word: the accent text pair, not the pulse').toBe(true)
    expect(ruleHas(runTriageVue, '.lifecycle.live', 'color: var(--tor-live-pulse)'), 'the pulse colour never paints the word').toBe(false)
  })

  it('the retirement, pinned at source: no sticky pin, no fade overlay, no scroll-fade composable, the sticky-column composable deleted', () => {
    expect(ruleHas(runTableVue, '.tscroll', 'contain: paint'), 'contain: paint keeps a wide table\'s overflow out of the document (the Block-0 leak)').toBe(true)
    expect(runTableVue.includes(':data-scroll='), 'no scroll-fade state on the table').toBe(false)
    expect(runTableVue.includes('[data-fade='), 'no edge fade on the wrap').toBe(false)
    expect(ruleHas(runTableVue, '.pin', 'position: sticky'), 'no pinned identity column').toBe(false)
    expect(runTableVue.includes('--pin-1'), 'no measured pin offset').toBe(false)
    expect(runTableVue.includes('mask-image'), 'no mask').toBe(false)
    expect(runTableVue.includes('useScrollFades'), 'no scroll-fade composable').toBe(false)
    // the sticky-column composable is deleted with its only reader
    expect(runTableVue.includes('useStickyColumns'), 'the table no longer pins a column').toBe(false)
    let exists = true
    try {
      readFileSync(fileURLToPath(new URL('../src/composables/useStickyColumns.ts', import.meta.url)), 'utf8')
    } catch {
      exists = false
    }
    expect(exists, 'web/src/composables/useStickyColumns.ts is deleted (the web-ui-shell delta: "the sticky columns retire")').toBe(false)
    // the wide tier keeps its wrap scroller (seven nowrap columns may
    // still overflow a 1024px pane: the law holds from 1024 up)
    expect(ruleHas(runTableVue, '.tablewrap', 'overflow-x: auto')).toBe(true)
  })
})

describe('the geometry law, pinned at source (jsdom computes no CSS): no table below 1024 scrolls', () => {
  // Test runs left the family in lane A1 (this spec's first describe),
  // Milestones in lane A1b and Storage in lane F (wave 4): the List
  // anatomy retires the scroller, the pin and the fade on every view,
  // and the retirement is pinned below. The straddler's one owner at a
  // time: A1b's lane edited no line here; A1 took the views out by their
  // causes, F took Storage out in its own commit (the UI review of
  // anatomy lane F, ruling R3), and the two "still scroll" tests went
  // with the last table they read
  it('the List master, Milestones and Storage LEFT the family (lanes A1, A1b and F, the List anatomy): no scroller, no fade, no pin at source', () => {
    for (const source of [runTableVue, milestonesVue, storageVue]) {
      expect(source.includes(':data-scroll='), 'no scroll-fade state bound').toBe(false)
      expect(source.includes('[data-fade='), 'no edge fade on the wrap').toBe(false)
      expect(ruleHas(source, '.pin', 'position: sticky'), 'no pinned identity column').toBe(false)
      expect(source.includes('useScrollFades'), 'no scroll-fade composable').toBe(false)
      expect(source.includes('mask-image'), 'no mask').toBe(false)
    }
  })

  it('every new @media sits on the two tier lines (the token-lint law holds)', () => {
    for (const source of [runTableVue, milestonesVue, storageVue]) {
      const medias = source.match(/@media[^{]+/g) ?? []
      for (const m of medias) {
        // the pointer query alone names no width, so it is on no tier line:
        // the floor for a finger (openspec fix-touch-floors-rest, lot 5: the
        // wide table's sorting heads stand 46 under a coarse pointer)
        const pointerOnly = m.trim() === '@media (pointer: coarse)'
        expect(pointerOnly || m.includes('max-width: 1023px') || m.includes('max-width: 640px') || m.includes('prefers-reduced-motion'), m).toBe(true)
      }
    }
  })
})

describe('TorToolbarMore (the compact ⋯, the shell More grammar): the menu is the engine\'s teleported panel', () => {
  // fix-web-red-set rows 123 and 124, stale specs: the menu left the
  // wrapper when TorToolbarMore became a TorPopover (S6b); the rows
  // mount with the shell outlets, read the panel in the document, and
  // pass the engine's exit fade on the fake clock
  it('opens on the trigger (aria-expanded + the menu), fires an item, returns focus, closes', async () => {
    fakeClock()
    const fired = vi.fn()
    const w = mount(TorToolbarMore, {
      props: { label: 'Test runs toolbar, more actions', items: [{ key: 'a', label: 'Show hidden', action: fired }] },
      attachTo: document.getElementById('app')!,
    })
    const btn = w.find('button.tmore-btn')
    expect(btn.attributes('aria-expanded')).toBe('false')
    expect(btn.attributes('aria-haspopup')).toBe('menu')
    await btn.trigger('click')
    expect(btn.attributes('aria-expanded')).toBe('true')
    const item = menuItem('Show hidden')
    expect(item, 'the menu renders in the engine\'s layer container').toBeTruthy()
    expect(item!.getAttribute('role')).toBe('menuitem')
    item!.click()
    expect(fired).toHaveBeenCalledOnce()
    // the close is the exit fade: 120 ms, then the layer pops and the
    // stack returns focus to the trigger (§2.6)
    await flushPromises()
    // the fade class rides the engine's panel (the .tor-pop wrapper of
    // the menu), sidebarChrome's reading
    expect(tmoreMenu()?.closest('.tor-pop')?.classList.contains('tor-pop-closing'), 'the 120 ms exit fade').toBe(true)
    await pastOwnTimer(EXIT_MS)
    expect(btn.attributes('aria-expanded')).toBe('false')
    expect(tmoreMenu()).toBeNull()
    expect(document.activeElement).toBe(btn.element)
  })

  it('Escape closes with focus returned; a pointerdown outside closes; toggles carry the check glyph; disabled items do not fire', async () => {
    fakeClock()
    const toggle = vi.fn()
    const dead = vi.fn()
    const w = mount(TorToolbarMore, {
      props: {
        label: 'more',
        items: [
          { key: 'a', label: 'Show hidden', on: true, action: toggle },
          { key: 'b', label: 'CSV', disabled: true, action: dead },
        ],
      },
      attachTo: document.getElementById('app')!,
    })
    const btn = w.find('button.tmore-btn')
    // the quiet at-rest dot says a toggle is on behind the menu
    expect(w.find('.tmore-on').exists()).toBe(true)
    await btn.trigger('click')
    const menuItems = [...(tmoreMenu()?.querySelectorAll<HTMLButtonElement>('.menu-item') ?? [])]
    expect(menuItems).toHaveLength(2)
    expect(menuItems[0]!.querySelector('.mi-check'), 'the toggle\'s check glyph').not.toBeNull()
    menuItems[1]!.click()
    expect(dead).not.toHaveBeenCalled() // disabled: no fire, menu stays
    expect(tmoreMenu()).not.toBeNull()
    tmoreMenu()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await pastOwnTimer(EXIT_MS)
    expect(tmoreMenu()).toBeNull()
    expect(document.activeElement).toBe(btn.element)

    await btn.trigger('click')
    expect(tmoreMenu()).not.toBeNull()
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await pastOwnTimer(EXIT_MS)
    expect(tmoreMenu()).toBeNull()
  })
})

describe('the compact toolbar swap (TestRunsView, §2.4 + §2.5): the header is TorPageHeader', () => {
  let router: Router

  async function mountRuns() {
    const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
    const pinia = createPinia()
    setActivePinia(pinia)
    router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
        { path: '/projects/:project/testruns/:testrunId', name: 'testrun-detail', component: { template: '<div />' } },
        { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
        { path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report-space', component: { template: '<div />' } },
      ],
    })
    await router.push({ path: '/projects/demo/testruns' })
    await router.isReady()
    const w = mount(TestRunsView, { attachTo: document.getElementById('app')!, global: { plugins: [pinia, router] } })
    await flushPromises()
    return w
  }

  /** the page header's toolbar (TorPageHeader's actions slot) */
  const toolbar = (w: Awaited<ReturnType<typeof mountRuns>>) => w.find('header.tor-page-header [role="toolbar"][aria-label="Test runs toolbar"]')

  it('wide/narrow: the full toolbar (secondary actions inline, no ⋯)', async () => {
    stubTiers()
    const w = await mountRuns()
    expect(w.find('[data-testid="testruns-toolbar-more"]').exists()).toBe(false)
    expect(toolbar(w).find('[data-testid="show-hidden"]').exists()).toBe(true)
    expect(toolbar(w).find('[data-testid="export-csv"]').exists()).toBe(true)
    w.unmount()
  })

  // fix-web-red-set row 125 (stale: the menu read inside the wrapper)
  it('compact: Auto + refresh stay inline (§2.5 live law); Show hidden / Latest per group / CSV collapse behind the ⋯', async () => {
    fakeClock()
    stubTiers()
    compactMql.matches = true
    // nothing loaded: the CSV disabled law must ride INTO the menu
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testruns')) return { data: [], page: { total: 0 } }
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      return { data: [] }
    })
    const w = await mountRuns()
    const bar = toolbar(w)
    // the primary cluster stays (the live heartbeat)
    expect(bar.find('[data-testid="live-auto"]').exists()).toBe(true)
    expect(bar.find('[data-testid="manual-refresh"]').exists()).toBe(true)
    // the secondary actions are behind the ⋯, not inline
    expect(bar.find('[data-testid="show-hidden"]').exists()).toBe(false)
    expect(bar.find('[data-testid="export-csv"]').exists()).toBe(false)
    const more = bar.find('[data-testid="testruns-toolbar-more"]')
    expect(more.exists()).toBe(true)
    expect(more.attributes('aria-label')).toBe('Test runs toolbar, more actions')
    await more.trigger('click')
    const labels = [...(tmoreMenu()?.querySelectorAll('.menu-item') ?? [])].map((b) => b.textContent ?? '')
    expect(labels.some((t) => t.includes('Show hidden'))).toBe(true)
    expect(labels.some((t) => t.includes('CSV'))).toBe(true)
    // CSV keeps its disabled law inside the menu (nothing loaded yet)
    expect(menuItem('CSV')!.disabled).toBe(true)
    // the ONE TorToolbarMore of the header (L33)
    expect(w.findAll('header.tor-page-header [data-testid="testruns-toolbar-more"]')).toHaveLength(1)
    w.unmount()
  })

  // fix-web-red-set row 126 (stale: the menu item read inside the wrapper)
  it('compact: firing Show hidden from the ⋯ drives the same ?show=hidden navigation, and the label stays "Show hidden" (design 5: the state is the toggle\'s)', async () => {
    fakeClock()
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    await toolbar(w).find('[data-testid="testruns-toolbar-more"]').trigger('click')
    expect(menuItem('Show hidden')!.querySelector('.mi-check'), 'off before: no check glyph').toBeNull()
    menuItem('Show hidden')!.click()
    await pastOwnTimer(EXIT_MS)
    await flushPromises()
    expect(router.currentRoute.value.query.show).toBe('hidden')
    // the copy ruling: the verb never changes; `on` carries the state
    await toolbar(w).find('[data-testid="testruns-toolbar-more"]').trigger('click')
    expect(menuItem('Showing hidden'), 'no "Showing hidden" label').toBeUndefined()
    expect(menuItem('Show hidden')!.querySelector('.mi-check'), 'on after: the check glyph').not.toBeNull()
    w.unmount()
  })
})

describe('the List master\'s header and filter bar (design 1 and 5; the one-row toolbar\'s successor)', () => {
  let router: Router

  async function mountRuns(query: Record<string, string> = {}) {
    const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
    const pinia = createPinia()
    setActivePinia(pinia)
    router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
        { path: '/projects/:project/testruns/:testrunId', name: 'testrun-detail', component: { template: '<div />' } },
        { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
        { path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report-space', component: { template: '<div />' } },
      ],
    })
    await router.push({ path: '/projects/demo/testruns', query })
    // a grouped query fetches the GROUPS envelope on the same endpoint
    // (singleKeyGroup → TestRunGroupedList) — the default mock answers
    // with a runs envelope and the group header would read .group off a
    // run; feed the grouped mount one honest group instead
    if (query.group_by) {
      apiMock.mockImplementation(async (path: string) => {
        const p = String(path)
        if (p.endsWith('/testruns')) {
          return {
            data: [{ group: { [query.group_by!]: 'M1' }, testruns: 1, counters: RUN.counters, successRatio: 1 }],
            page: { total: 1 },
          }
        }
        if (p.includes('/settings/label-kinds')) return { data: [] }
        if (p.endsWith('/filters')) return { data: [] }
        if (p.endsWith('/properties')) return { data: [] }
        return { data: [] }
      })
    }
    await router.isReady()
    const w = mount(TestRunsView, { attachTo: document.getElementById('app')!, global: { plugins: [pinia, router] } })
    await flushPromises()
    return w
  }

  it('the geometry law at its source: no hand header rule (L27, L34), no chips scroller in the header; the chips are the filter bar\'s quick row', async () => {
    // the view's own hand header and count line are gone (TorPageHeader
    // owns the title rule and the count line)
    expect(ruleHas(runsVue, '.title', 'font-size: var(--tor-text-xl)'), 'no hand page-title rule').toBe(false)
    expect(ruleHas(runsVue, '.subtitle', 'color'), 'no hand count line').toBe(false)
    expect(ruleHas(runsVue, '.actions', 'flex-wrap'), 'no hand actions cluster: the header primitive owns it').toBe(false)
    expect(ruleHas(runsVue, '.chips-slot', 'overflow-x'), 'no chips scroller in the header').toBe(false)
    // the view's one scroller is the quick row below 1024
    // (simplify-phone-lists R2): its fades and no other mask, keyed on the
    // live position
    expect([...runsVue.matchAll(/^\s*([^\n{]+?)\s*\{\s*\n\s*mask-image/gm)].map((m) => m[1])).toEqual([
      ".quick-row[data-scroll='start']",
      ".quick-row[data-scroll='end']",
      ".quick-row[data-scroll='middle']",
    ])
    expect(runsVue.includes('useScrollFades(quickRowEl)'), 'the fades follow the row').toBe(true)
    // the chips are the filter bar's second row
    const w = await mountRuns()
    const bar = w.find('.tor-filter-bar')
    expect(bar.find('.tor-filter-bar-search [data-testid="tor-filter"]').exists()).toBe(true)
    expect(bar.find('.tor-filter-bar-quick [data-testid="tor-quick-chips"]').exists()).toBe(true)
    // the DOM order: search, then quick (the List order)
    const kids = Array.from(bar.element.children)
    expect(kids[0]!.classList.contains('tor-filter-bar-search')).toBe(true)
    expect(kids[1]!.classList.contains('tor-filter-bar-quick')).toBe(true)
    w.unmount()
  })

  // simplify-phone-lists R2, R3 (the journey's P6 and P9 read the layout;
  // this reads the DOM's order, which is what Tab follows)
  it('the quick row by tier: from 1024 up the chips, the hairline, the grouping; below it Sort leads, then the grouping, the hairline, the chips; Sort leaves under a grouping', async () => {
    stubTiers()
    const parts = (w: Awaited<ReturnType<typeof mountRuns>>) =>
      Array.from(w.find('[data-testid="list-quick-row"]').element.children).map((el) =>
        el.getAttribute('data-testid') ?? el.className,
      )
    const wide = await mountRuns()
    expect(parts(wide)).toEqual(['tor-quick-chips', 'quick-sep', 'group-by'])
    wide.unmount()

    narrowMql.matches = true
    const narrow = await mountRuns()
    expect(parts(narrow)).toEqual(['testrun-sort', 'group-by', 'quick-sep', 'tor-quick-chips'])
    // a grouped answer: no groups is enough, the row's parts are the point
    apiMock.mockImplementation(async (path: string) =>
      String(path).endsWith('/testruns') ? { data: [], groupBy: ['verdict'], page: { total: 0 } } : { data: [] },
    )
    await router.push({ path: '/projects/demo/testruns', query: { group_by: 'verdict' } })
    await flushPromises()
    expect(parts(narrow)).toEqual(['group-by', 'quick-sep', 'tor-quick-chips'])
    narrow.unmount()
  })

  it('compact: NO divider elements render (chrome hidden, never orphaned); the live heartbeat stays inline', async () => {
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    // the ledger's fix: the toolbar dividers hide at compact
    expect(w.findAll('.cluster-sep')).toHaveLength(0)
    // the primary cluster stays (the live heartbeat, §2.5)
    expect(w.find('[data-testid="live-auto"]').exists()).toBe(true)
    expect(w.find('[data-testid="manual-refresh"]').exists()).toBe(true)
    w.unmount()
  })

  it('wide: the dividers stay purposeful, one between each cluster, in the order live | view/export; the grouping sits in the filter bar\'s quick slot (improve-dashboards design 1)', async () => {
    stubTiers()
    const w = await mountRuns()
    // no grouping: live, one hairline, the view/export cluster
    expect(w.findAll('.cluster-sep')).toHaveLength(1)
    const bar = w.find('header.tor-page-header [role="toolbar"]').element
    const live = bar.querySelector('[data-testid="live-auto"]')!.closest('.cluster')!
    const csv = bar.querySelector('[data-testid="export-csv"]')!.closest('.cluster')!
    const kids = Array.from(bar.children)
    expect(kids.indexOf(live)).toBeLessThan(kids.indexOf(csv))
    // THE GROUPING LEFT THE TOOLBAR for the quick slot (the web-ui-shell
    // delta: the list's grouping control sits in its TorFilterBar quick
    // slot, not in the page header's action row)
    expect(bar.querySelector('[data-testid="group-by"]')).toBeNull()
    expect(w.find('.tor-filter-bar-quick [data-testid="group-by"]').exists()).toBe(true)
    w.unmount()
  })

  it('wide, grouped: the latest-per-group pill is its own cluster between the two hairlines (offered at every level count)', async () => {
    stubTiers()
    const w = await mountRuns({ group_by: 'milestone' })
    expect(w.findAll('.cluster-sep')).toHaveLength(2)
    expect(w.find('header.tor-page-header [data-testid="latest-per-group"]').exists()).toBe(true)
    const two = await mountRuns({ group_by: 'verdict,lifecycle' })
    expect(two.find('header.tor-page-header [data-testid="latest-per-group"]').exists()).toBe(true)
    w.unmount()
    two.unmount()
  })

  it('compact: the grouping control drops the muted "None" chip (the row width diet); the picked dimension stays on its chip', async () => {
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    const control = w.find('[data-testid="group-by"]')
    expect(control.exists()).toBe(true)
    expect(w.find('[data-testid="group-levels-none"]').exists()).toBe(false)
    const grouped = await mountRuns({ group_by: 'milestone' })
    const chip = grouped.find('[data-testid="group-by"] [data-testid="group-by-0"]')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('milestone')
    w.unmount()
    grouped.unmount()
  })

  it('the copy rulings (design 5): the count line through the header\'s count, "Show hidden" one toggle shape, "No test runs yet" in two words', async () => {
    stubTiers()
    const w = await mountRuns()
    // L34: the count line is the header's (pluralized by the one helper)
    const line = w.find('[data-testid="tor-page-header-count"]')
    expect(line.exists()).toBe(true)
    expect(line.text()).toContain('1 test run')
    expect(w.find('[data-testid="testruns-subtitle"]').exists(), 'no hand count line').toBe(false)
    // the two-word copy in the wide header too (the fix round\'s P1-4):
    // the column reads "Test run", never "TestRun"
    const heads = w.findAll('th.sortable button').map((b) => b.text().trim())
    expect(heads).toContain('Test run')
    expect(heads.some((h) => /testrun/i.test(h)), 'no "TestRun" in a header').toBe(false)
    // "Show hidden": sentence case, aria-pressed, the label constant
    const toggle = w.find('[data-testid="show-hidden"]')
    expect(toggle.text()).toBe('Show hidden')
    expect(toggle.attributes('aria-pressed')).toBe('false')
    await toggle.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.show).toBe('hidden')
    const on = w.find('[data-testid="show-hidden"]')
    expect(on.text()).toBe('Show hidden')
    expect(on.attributes('aria-pressed')).toBe('true')
    w.unmount()
  })

  it('the count line waits for the first load (the fix round\'s P1-5): no count while the first fetch is in flight or failed; "0 test runs" is the empty state\'s alone', async () => {
    stubTiers()
    // the first load held: the skeleton\'s header carries no count line
    let release!: (v: unknown) => void
    const held = new Promise((r) => { release = r })
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testruns')) return held
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      return { data: [] }
    })
    const w = await mountRuns()
    expect(w.findComponent({ name: 'TorSkeleton' }).exists(), 'the skeleton while the first load is in flight').toBe(true)
    expect(w.find('[data-testid="tor-page-header-count"]').exists(), 'no count line before the first load resolves').toBe(false)
    // the list lands: the count line arrives with it
    release({ data: [RUN], page: { total: 1 } })
    await flushPromises()
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toBe('1 test run')
    // a refresh over the loaded list keeps its count while in flight
    let release2!: (v: unknown) => void
    const held2 = new Promise((r) => { release2 = r })
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testruns')) return held2
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      return { data: [] }
    })
    w.find('[data-testid="manual-refresh"]').element.dispatchEvent(new Event('click'))
    await flushPromises()
    expect(w.find('[data-testid="tor-page-header-count"]').text(), 'a refresh keeps the loaded count').toBe('1 test run')
    release2({ data: [RUN], page: { total: 1 } })
    await flushPromises()
    w.unmount()
  })

  it('a failed first load carries no count either (the error state\'s header): "0 test runs" is the empty state\'s sentence alone', async () => {
    stubTiers()
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testruns')) throw new Error('the server is away')
      if (p.includes('/settings/label-kinds')) return { data: [] }
      if (p.endsWith('/filters')) return { data: [] }
      if (p.endsWith('/properties')) return { data: [] }
      return { data: [] }
    })
    const w = await mountRuns()
    expect(w.findComponent({ name: 'TorErrorState' }).exists(), 'the error state').toBe(true)
    expect(w.find('[data-testid="tor-page-header-count"]').exists(), 'no count after a failed first load').toBe(false)
    w.unmount()
  })

  it('the empty state reads "No test runs yet" (two words, sentence case)', async () => {
    stubTiers()
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testruns')) return { data: [], page: { total: 0 } }
      return { data: [] }
    })
    const w = await mountRuns()
    const empty = w.findComponent({ name: 'TorEmptyState' })
    expect(empty.exists()).toBe(true)
    expect(empty.props('title')).toBe('No test runs yet')
    expect(empty.props('hint')).toBe('Upload results for this project and test runs appear here.')
    // the count line stays and reads "0 test runs" (design 1: the
    // List's state ladder; TorPageHeader's count through the helper)
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toBe('0 test runs')
    w.unmount()
  })
})
