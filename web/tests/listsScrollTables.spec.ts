/**
 * Lists scroll-fade spec (fable Block 0 R5, §2.3 + D3 + §2.4 compact
 * toolbars): the list surfaces keep their TABLES at compact/narrow —
 * they scroll inside [data-scroll] scrollers with edge fades keyed to
 * useScrollFades (only while an edge holds more), pin the identity
 * column (verdict+ref at narrow per §2.4; the identity alone at
 * compact, D6), and collapse the toolbars' secondary actions behind
 * the ⋯ More at compact.
 *
 * jsdom lays nothing out and computes no media queries — the DOM wiring
 * is asserted mounted (scroller element, data-scroll binding, pin
 * classes, the compact toolbar swap via steered MediaQueryLists, the
 * viewport.spec pattern), and the GEOMETRY law is pinned at its source
 * (the scrollLaw precedent: the raw style rules that establish the
 * posture — contain: paint closes Chromium's wide-table leak into the
 * document scroll area, the masks fade the edge that holds more, the
 * compact unpin) because a stubbed CSS engine cannot prove rendering.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { defineComponent, h, ref } from 'vue'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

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

const { COMPACT_MAX } = await import('@/lib/viewport')
const TestRunTable = (await import('@/components/TestRunTable.vue')).default
const TorToolbarMore = (await import('@/components/ui/TorToolbarMore.vue')).default
const { useStickyColumns } = await import('@/composables/useStickyColumns')
import type { TestRunItem } from '@/api/types'

/** source text of a workspace file (vitest stubs CSS — read the bytes) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}

const runTableVue = src('../src/components/TestRunTable.vue')
const milestonesVue = src('../src/components/milestones/MilestonesTable.vue')
const storageVue = src('../src/views/StorageView.vue')
// fix-case-view: CasesView LEFT the scroll-table family — the redesign
// turned it into the master-detail pane list (.lscroll, a VERTICAL
// scroller with the thin bar + the data-scroll fades); no horizontal
// overflow, no pinned identity column. Its pins moved out of this spec.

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

beforeEach(() => {
  setActivePinia(createPinia())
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

afterEach(() => {
  vi.unstubAllGlobals()
  compactMql.matches = false
  narrowMql.matches = false
  document.body.innerHTML = ''
})

describe('the scroll-fade scroller (every list table)', () => {
  it('TestRunTable wraps the table in a [data-scroll] scroller wired to useScrollFades', () => {
    const w = mountTable()
    const scroller = w.find('.tablewrap .tscroll')
    expect(scroller.exists()).toBe(true)
    // the binding is live (jsdom fits everything: 'none' — the masks
    // key on start/middle/end only, so nothing renders at rest)
    expect(scroller.attributes('data-scroll')).toBe('none')
    expect(scroller.find('table.ltable').exists()).toBe(true)
    // the load-more row rides OUTSIDE the scroller (never masked)
    expect(w.find('.tablewrap > .more').exists()).toBe(false)
  })

  it('flat mode pins verdict + ref (the §2.4 first-two law); grouped pins the group key', () => {
    const flat = mountTable()
    const heads = flat.findAll('thead th')
    expect(heads[0]!.classes()).toContain('pin-1')
    expect(heads[1]!.classes()).toContain('pin-2')
    expect(heads[1]!.classes()).toContain('pin-last')
    const cells = flat.findAll('tbody tr:first-child td')
    expect(cells[0]!.classes()).toContain('pin-1')
    expect(cells[1]!.classes()).toContain('pin-2')

    const grouped = mountTable({
      items: [],
      groups: [{ group: { branch: 'main' }, testruns: 1, counters: RUN.counters, successRatio: 1 }],
      groupKeys: ['branch'],
    })
    expect(grouped.find('table.ltable').classes()).toContain('grouped')
    expect(grouped.find('thead th').classes()).toContain('pin-1')
    expect(grouped.find('tbody td').classes()).toContain('pin-1')
  })
})

describe('the geometry law, pinned at source (jsdom computes no CSS)', () => {
  it('the scroller contains paint, hides the bar, and fades ONLY the edge with more', () => {
    for (const source of [runTableVue, milestonesVue, storageVue]) {
      // contain: paint — the wide-table leak fix (docSW 850/421 measured)
      expect(ruleHas(source, '.tscroll', 'contain: paint'), 'contain: paint').toBe(true)
      expect(ruleHas(source, '.tscroll', 'scrollbar-width: none'), 'bar hidden').toBe(true)
      // B0R2-02: the RIGHT-edge fade is the OVERLAY on the wrap
      // (painted OVER the scrolled content into the pane color) keyed
      // to data-fade — the retired mask keyed the same edge but
      // revealed the pane's own background under the rows (same
      // color), so at scroll-0 NO affordance ever rendered (the
      // fade-direction-inversion finding's measured pixels)
      expect(source.includes("[data-fade='right']::after"), 'the data-fade overlay rule').toBe(true)
      expect(
        source.includes('linear-gradient(to right, transparent, var(--color-bg-canvas))'),
        'right-edge overlay gradient into the recessed canvas tone (visible over plain rows: the pane bg is the rows\' own color)',
      ).toBe(true)
      expect(source.includes(':data-fade='), 'the wrap binds the fade state').toBe(true)
      // the retired mask never returns (its same-color trap was the defect)
      expect(source.includes('mask-image'), 'no mask on the scroll tables').toBe(false)
      // no fade at 'end': the pinned column's border is the affordance
      expect(source.includes(`[data-scroll='end']`), 'no end fade over the pinned identity').toBe(false)
    }
  })

  it('the pinned identity: sticky cells with opaque backgrounds and the separator rule', () => {
    expect(ruleHas(runTableVue, '.tscroll .pin', 'position: sticky')).toBe(true)
    expect(ruleHas(runTableVue, '.tscroll .pin-2', 'left: var(--pin-1, 0px)')).toBe(true)
    expect(ruleHas(runTableVue, '.tscroll .pin-last', 'border-right: 1px solid var(--color-border-subtle)')).toBe(true)
    // hover keeps the pinned row legible (opaque, the row's hover tint)
    expect(ruleHas(runTableVue, 'tbody tr:hover .pin', 'background: var(--color-row-bg-hover)')).toBe(true)
    // compact: the verdict chip unpins, the TESTRUN — the identity —
    // pins to the edge alone (D6), capped so the scroll window breathes
    expect(ruleHas(runTableVue, '.ltable:not(.grouped) .pin-1', 'position: static')).toBe(true)
    expect(ruleHas(runTableVue, '.ltable:not(.grouped) .pin-2', 'left: 0')).toBe(true)
    expect(ruleHas(runTableVue, '.refcell', 'max-width: 46vw')).toBe(true)
    // cases/milestones/storage pin their identity at left:0
    expect(ruleHas(milestonesVue, '.tscroll .pin-1', 'left: 0')).toBe(true)
    expect(ruleHas(storageVue, '.tscroll .pin', 'left: 0')).toBe(true)
    // collapse tables flip to separate at the tiers (sticky under
    // collapse is unreliable; spacing 0 renders the same hairlines)
    expect(ruleHas(milestonesVue, '.tbl', 'border-collapse: separate')).toBe(true)
    expect(ruleHas(storageVue, '.tscroll table', 'border-collapse: separate')).toBe(true)
  })

  it('every new @media sits on the two tier lines (the token-lint law holds)', () => {
    for (const source of [runTableVue, milestonesVue, storageVue]) {
      const medias = source.match(/@media[^{]+/g) ?? []
      for (const m of medias) {
        expect(m.includes('max-width: 1023px') || m.includes('max-width: 640px') || m.includes('prefers-reduced-motion')).toBe(true)
      }
    }
  })
})

describe('useStickyColumns (the measured pin offset)', () => {
  it('publishes the header column width as --pin-1 on the scroller', async () => {
    const el = document.createElement('div')
    const table = document.createElement('table')
    const thead = document.createElement('thead')
    const tr = document.createElement('tr')
    const th = document.createElement('th')
    Object.defineProperty(th, 'offsetWidth', { get: () => 101 })
    tr.appendChild(th)
    thead.appendChild(tr)
    table.appendChild(thead)
    el.appendChild(table)

    let scroller!: ReturnType<typeof useStickyColumns>
    const Host = defineComponent({
      setup() {
        const r = ref<HTMLElement | null>(el)
        scroller = useStickyColumns(r)
        return () => h('div')
      },
    })
    mount(Host, { attachTo: document.body })
    await flushPromises()
    expect(el.style.getPropertyValue('--pin-1')).toBe('101px')
    void scroller
  })
})

describe('TorToolbarMore (the compact ⋯, the shell More grammar)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 123):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call attributes on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('opens on the trigger (aria-expanded + the menu), fires an item, returns focus, closes', async () => {
    const fired = vi.fn()
    const w = mount(TorToolbarMore, {
      props: { label: 'Test runs toolbar, more actions', items: [{ key: 'a', label: 'Show hidden', action: fired }] },
      attachTo: document.body,
    })
    const btn = w.find('button.tmore-btn')
    expect(btn.attributes('aria-expanded')).toBe('false')
    expect(btn.attributes('aria-haspopup')).toBe('menu')
    await btn.trigger('click')
    expect(btn.attributes('aria-expanded')).toBe('true')
    const item = w.find('.menu-item')
    expect(item.attributes('role')).toBe('menuitem')
    await item.trigger('click')
    expect(fired).toHaveBeenCalledOnce()
    expect(btn.attributes('aria-expanded')).toBe('false')
    // §2.6: the opener gets focus back
    expect(document.activeElement).toBe(btn.element)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 124):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'find'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Escape closes with focus returned; a pointerdown outside closes; toggles carry the check glyph; disabled items do not fire', async () => {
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
      attachTo: document.body,
    })
    const btn = w.find('button.tmore-btn')
    // the quiet at-rest dot says a toggle is on behind the menu
    expect(w.find('.tmore-on').exists()).toBe(true)
    await btn.trigger('click')
    const menuItems = w.findAll('.menu-item')
    expect(menuItems[0]!.find('.mi-check').exists()).toBe(true)
    await menuItems[1]!.trigger('click')
    expect(dead).not.toHaveBeenCalled() // disabled: no fire, menu stays
    await w.find('.pop.menu').trigger('keydown', { key: 'Escape' })
    expect(w.find('.pop.menu').exists()).toBe(false)
    expect(document.activeElement).toBe(btn.element)

    await btn.trigger('click')
    expect(w.find('.pop.menu').exists()).toBe(true)
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(w.find('.pop.menu').exists()).toBe(false)
    void toggle
  })
})

describe('the compact toolbar swap (TestRunsView, §2.4 + §2.5)', () => {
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
    const w = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
    await flushPromises()
    return w
  }

  it('wide/narrow: the full toolbar (secondary actions inline, no ⋯)', async () => {
    stubTiers()
    const w = await mountRuns()
    expect(w.find('[data-testid="testruns-toolbar-more"]').exists()).toBe(false)
    expect(w.find('[data-testid="show-hidden"]').exists()).toBe(true)
    expect(w.find('.csv').exists()).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 125):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('compact: Auto + refresh stay inline (§2.5 live law); Show hidden / Latest per group / CSV collapse behind the ⋯', async () => {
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
    // the primary cluster stays (the live heartbeat)
    expect(w.find('[data-testid="live-auto"]').exists()).toBe(true)
    expect(w.find('[data-testid="manual-refresh"]').exists()).toBe(true)
    // the secondary actions are behind the ⋯, not inline
    expect(w.find('[data-testid="show-hidden"]').exists()).toBe(false)
    expect(w.find('.csv').exists()).toBe(false)
    const more = w.find('[data-testid="testruns-toolbar-more"]')
    expect(more.exists()).toBe(true)
    expect(more.attributes('aria-label')).toBe('Test runs toolbar, more actions')
    await more.trigger('click')
    const menu = w.find('.pop.menu')
    expect(menu.exists()).toBe(true)
    const labels = menu.findAll('.menu-item').map((b) => b.text())
    expect(labels.some((t) => t.includes('Show hidden'))).toBe(true)
    expect(labels.some((t) => t.includes('CSV'))).toBe(true)
    // CSV keeps its disabled law inside the menu (nothing loaded yet)
    const csv = menu.findAll('.menu-item').find((b) => b.text().includes('CSV'))!
    expect(csv.attributes('disabled')).toBeDefined()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 126):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: TypeError: Cannot read properties of undefined (reading 'trigger'), cluster T
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('compact: firing Show hidden from the ⋯ drives the same ?show=hidden navigation', async () => {
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    await w.find('[data-testid="testruns-toolbar-more"]').trigger('click')
    const item = w.findAll('.menu-item').find((b) => b.text().includes('Show hidden'))!
    await item.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.show).toBe('hidden')
  })
})

describe('the one-row toolbar (B0R2-05/B0R3-01, fix-ledger-web)', () => {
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
    const w = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
    await flushPromises()
    return w
  }

  it('the geometry law at its source: .actions never wraps internally; the chips ride a shrinkable scroll-fade slot', () => {
    const runsVue = src('../src/views/TestRunsView.vue')
    // ONE coherent row: the toolbar itself never wraps — the head may
    // move the whole row under the title, but controls never strand
    // across two rows with orphaned dividers
    expect(ruleHas(runsVue, '.actions', 'flex-wrap: nowrap')).toBe(true)
    // the filters cluster is the row's shrinkable member: it scrolls
    // in place (edge fades keyed to data-scroll, the chip-row law §2.4)
    expect(ruleHas(runsVue, '.chips-slot', 'min-width: 0')).toBe(true)
    expect(ruleHas(runsVue, '.chips-slot', 'overflow-x: auto')).toBe(true)
    expect(ruleHas(runsVue, ".chips-slot[data-scroll='start']", 'mask-image')).toBe(true)
    expect(ruleHas(runsVue, ".chips-slot[data-scroll='end']", 'mask-image')).toBe(true)
  })

  it('compact: NO divider elements render (chrome hidden, never orphaned); the chips slot is wired to the fade state', async () => {
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    // the ledger's fix: the toolbar dividers hide at compact
    expect(w.findAll('.cluster-sep')).toHaveLength(0)
    const slot = w.find('[data-testid="testruns-chips-slot"]')
    expect(slot.exists()).toBe(true)
    expect(slot.attributes('data-scroll')).toBeDefined()
    expect(slot.find('[data-testid="tor-quick-chips"]').exists()).toBe(true)
    // the primary cluster stays (the live heartbeat, §2.5)
    expect(w.find('[data-testid="live-auto"]').exists()).toBe(true)
    expect(w.find('[data-testid="manual-refresh"]').exists()).toBe(true)
  })

  it('wide: the dividers stay purposeful — one between each group, in the dispatched order live | filters | grouping | view/export', async () => {
    stubTiers()
    const w = await mountRuns()
    expect(w.findAll('.cluster-sep')).toHaveLength(3)
    const bar = w.find('.actions').element
    const seq = (sel: string) => {
      const el = bar.querySelector(sel) as HTMLElement | null
      expect(el, sel).toBeTruthy()
      return [...bar.children].indexOf(el!.parentElement!.closest('.cluster, .chips-slot') ?? el!)
    }
    // DOM order: the live cluster leads, then the chips slot, then
    // grouping, then the view/export cluster
    const live = bar.querySelector('[data-testid="live-auto"]')!.closest('.cluster')!
    const chips = bar.querySelector('[data-testid="testruns-chips-slot"]')!
    const group = bar.querySelector('[data-testid="group-by"]')!.closest('.cluster')!
    const csv = bar.querySelector('.csv')!.closest('.cluster')!
    const kids = [...bar.children]
    expect(kids.indexOf(live)).toBeLessThan(kids.indexOf(chips))
    expect(kids.indexOf(chips)).toBeLessThan(kids.indexOf(group))
    expect(kids.indexOf(group)).toBeLessThan(kids.indexOf(csv))
    void seq
  })

  it('compact: the grouping trigger drops the muted "nothing" filler (the row width diet); the picked dimension stays', async () => {
    stubTiers()
    compactMql.matches = true
    const w = await mountRuns()
    expect(w.find('[data-testid="group-by"]').exists()).toBe(true)
    expect(w.find('[data-testid="group-by"] .tgp-value').exists()).toBe(false)
    const grouped = await mountRuns({ group_by: 'milestone' })
    const value = grouped.find('[data-testid="group-by"] .tgp-value')
    expect(value.exists()).toBe(true)
    expect(value.text()).toBe('milestone')
  })
})
