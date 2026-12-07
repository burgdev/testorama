/**
 * THE SHEET LAWS of the DEFECTS compact posture (fable Block 0 R6,
 * §2.3/§2.4 + §4 gate 4): at compact the registry IS the page and the
 * selection — the URL law useDefectsRoute already carries — pushes the
 * detail as the full-screen DetailSheet, replacing the stacked pane
 * (B0-10: one "open a detail" gesture on a phone, the report's).
 *
 *   sheet-open      opening a row PUSHES /defects/:id; the sheet is a
 *                   named dialog carrying the payload + the rightbar's
 *                   cluster (Back · title · pager · prev/next · ↗);
 *                   the pane's OWN right bar drops (the sheet header
 *                   owns the chrome) and no detail stacks below the
 *                   list
 *   overview        RETIRED PIN (openspec unify-defects-runs-anatomy,
 *                   M8): "with NOTHING selected the stacked OVERVIEW
 *                   stays below the list" is replaced by "with NOTHING
 *                   selected the Overview is a verb and its sheet":
 *                   the Overview never stacks under the list, the pane
 *                   head carries the verb, and it opens the Overview in
 *                   a sheet over the list (the URL unchanged)
 *   hardware-back   Back pops the pushed URL → the sheet closes AND
 *                   the list scroll position survives (the registry
 *                   never unmounts — the sheet is an overlay)
 *   escape          Escape closes the same way (the URL law's close)
 *   focus-return    the opener (the registry row) gets focus back
 *   side-rows      ?s= suggestions open the same sheet (every kind)
 *   tiers          compact AND narrow (everything below 1024: openspec
 *                   add-ui-page-anatomy R-U1, the narrow tier's stacked
 *                   detail retired with its m10 scroll-into-view); wide
 *                   keeps the split pane (desktop never regresses)
 *
 * jsdom computes no media queries — the tiers are driven by stubbed
 * MediaQueryLists (the viewport.spec steerable pattern, the R3
 * reportDetailSheet precedent). The live 390 leg (real drawer, real
 * scroll, the scrollWidth gate) is _work/r6-live-gates.mjs.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NDrawer } from 'naive-ui'
import { createMemoryHistory, createRouter } from 'vue-router'
import DefectsView from '@/views/DefectsView.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const now = Date.now()
const D1: Record<string, unknown> = { id: 'd1', projectId: 'p1', title: 'login 500s on firefox', state: 'known', category: 'product', createdBy: 't', createdAt: now - 1e5, updatedAt: now - 1e4, occurrences: 4, lastOccurrenceAt: now - 2e4, caseCount: 2, fingerprint: 'fp_abc', signature: { status: 'failed', message: ['x'], trace: ['a:1 f'] } }
const D9 = { ...D1, id: 'd9', title: 'old defect' }
const SUG: Record<string, unknown> = { id: 'sug-new', projectId: 'p1', kind: 'fingerprint', caseId: 'case-9', resultId: 'rid', category: 'product', state: 'open', sampleMessage: 'boom', occurrences: 14, firstSeenAt: now - 9e4, lastSeenAt: now - 5e3, signature: { status: 'failed', message: ['boom'], trace: ['t'] } }
const detail = { data: { defect: D1, links: [{ caseId: 'c1', fullName: 'Login', createdAt: now }], occurrences: [{ resultId: 'r', caseId: 'c1', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'failed', createdAt: now }], mutes: [] } }

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve({ data: [SUG], page: { limit: 25, offset: 0, total: 1 } })
    if (path.endsWith('/defects') && method === 'GET') return Promise.resolve({ data: [D1, D9], page: { limit: 30, offset: 0, total: 2 } })
    if (path.endsWith('/mutes')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
    if (/\/defects\/d\d+$/.test(path)) return Promise.resolve(detail)
    if (path.endsWith('/issues')) return Promise.resolve({ data: { issues: [] } })
    if (path.endsWith('/timeline')) return Promise.resolve({ data: [] })
    if (path.endsWith('/trackers')) return Promise.resolve({ data: { trackers: [] } })
    if (path.endsWith('/occurrences')) return Promise.resolve({ data: [], links: { next: '' } })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
}

/** steerable MediaQueryLists (the R3 precedent): stubbed BEFORE the
 *  mount, flippable live with fire() */
function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    }),
    removeEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    }),
    fire(matches: boolean) {
      this.matches = matches
      for (const fn of listeners) fn({ matches })
    },
  }
}

type Tiers = { compact: ReturnType<typeof makeMql>; narrow: ReturnType<typeof makeMql> }
function stubTiers(compact: boolean, narrow: boolean): Tiers {
  const c = makeMql(compact)
  const n = makeMql(narrow)
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => (query.includes('max-width: 640px)') ? c : n)),
  )
  return { compact: c, narrow: n }
}

let wrapper: ReturnType<typeof mount> | null = null
const DEFECTS = '/projects/p1/defects'

async function boot(url: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'dashboard', component: { template: '<i />' } },
      { path: '/projects/:project/testruns', name: 'testruns', component: { template: '<i />' } },
      { path: '/projects/:project/defects', name: 'defects', component: DefectsView },
      { path: '/projects/:project/defects/:defectId', name: 'defect-detail', component: DefectsView },
      { path: '/projects/:project/defects/:defectId/compare', name: 'defect-compare', component: { template: '<i/>' } },
      { path: '/projects/:project/testcases/:caseId', name: 'case-detail', component: { template: '<i/>' } },
    ],
  })
  router.push(url)
  await router.isReady()
  wrapper = mount({ template: '<RouterView />' }, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await settle()
  return { w: wrapper, router }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** the compact sheet, portaled to body */
const sheet = () => document.querySelector<HTMLElement>('[data-testid="detail-sheet"]')
const closed = () => {
  const el = sheet()
  return el === null || el.style.display === 'none'
}

async function openFirstDefect(w: ReturnType<typeof mount>, focus = false) {
  const row = w.find('[data-defect="d1"] .dopen')
  expect(row.exists()).toBe(true)
  if (focus) (row.element as HTMLElement).focus()
  await row.trigger('click')
  await settle()
}

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  sessionStorage.clear()
  vi.unstubAllGlobals()
})

describe('the compact posture: the registry is the page, the detail is the sheet', () => {
  it('with NOTHING selected the Overview is a VERB and its sheet: nothing stacks under the list, no sheet exists until the verb is tapped (M8)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    expect(w.find('[data-testid="defect-list"]').exists()).toBe(true)
    // the page column holds the list alone: no right pane, no Overview block
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    expect(sheet()).toBeNull()
    // the pane head carries the Overview verb (the Workspace's form)
    const verb = w.find('.tor-pane-header-nav [data-testid="registry-overview-btn"]')
    expect(verb.exists()).toBe(true)
    expect(verb.text()).toBe('Overview')
    await verb.trigger('click')
    await settle()
    // it opens the Overview in a sheet over the list, holding the
    // Overview's own heading; the URL is unchanged (a view-state layer)
    const dialog = document.querySelector<HTMLElement>('[data-testid="defects-overview-sheet"]')
    expect(dialog).toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('Defects overview')
    expect(dialog?.textContent).toContain('Overview')
    expect(dialog?.querySelector('[data-testid="ov-show-table"]')).toBeNull() // no table below 1024
    expect(router.currentRoute.value.fullPath).toBe(DEFECTS)
    // "‹ Defects" closes it
    dialog?.querySelector<HTMLElement>('[data-testid="detail-sheet-back"]')?.click()
    await vi.waitFor(() => expect(document.querySelector('[data-testid="defects-overview-sheet"]')).toBeNull())
    expect(router.currentRoute.value.fullPath).toBe(DEFECTS)
    w.unmount()
  })

  it('the sheet\'s bar and header at 390 (M11): no title in the bar, "Defects" once above the tabs, no crumb, and Change state + Compare ride the one more menu', async () => {
    stubTiers(true, false)
    const { w } = await boot(DEFECTS)
    await openFirstDefect(w)
    const dialog = sheet()!
    // the bar carries no title: the detail's own h2 is the one title
    expect(dialog.querySelector('.tor-sheet-title')).toBeNull()
    expect(dialog.querySelector('[data-testid="detail-sheet-back"]')!.textContent!.trim()).toBe('Defects')
    // the crumb does not render in the sheet
    expect(dialog.querySelector('.dhead-crumb')).toBeNull()
    expect(dialog.querySelector('[data-testid="crumb-defects"]')).toBeNull()
    // "Defects" reads ONCE above the tabs
    const tabs = dialog.querySelector('[role="tablist"]')!
    const above: string[] = []
    const walk = (node: Element): void => {
      if (node === tabs) return
      for (const c of node.childNodes) {
        if (c.nodeType === 3 && c.textContent!.trim() === 'Defects') above.push(c.textContent!.trim())
        else if (c instanceof Element) walk(c)
      }
    }
    walk(dialog)
    expect(above).toHaveLength(1)
    // the action row: the primary verb and the one more menu (no wide
    // Change state popover, no Compare split)
    const actions = dialog.querySelector('.dactions')!
    expect(actions.querySelector('details.state-menu')).toBeNull()
    expect(actions.querySelector('.compare-split')).toBeNull()
    expect(actions.querySelectorAll(':scope > *').length).toBeLessThanOrEqual(2)
    // the more menu carries Change state (a sub-toggle of the allowed
    // moves) and Compare
    const more = dialog.querySelector<HTMLDetailsElement>('details[data-testid="defect-more-menu"]')!
    more.querySelector('summary')!.click()
    await settle()
    const stateToggle = more.querySelector<HTMLElement>('[data-testid="change-state-menu"]')
    expect(stateToggle).not.toBeNull()
    expect(stateToggle!.tagName).toBe('BUTTON')
    stateToggle!.click()
    await settle()
    const moves = [...more.querySelectorAll<HTMLElement>('.sub-item[data-testid^="action-"]')]
    expect(moves.length).toBeGreaterThan(0)
    expect(moves.some((m) => m.getAttribute('data-testid') === 'action-verified')).toBe(true) // d1 is known: Verify is a move
    const compare = more.querySelector<HTMLElement>('[data-testid="action-compare"]')
    expect(compare).not.toBeNull()
    expect(compare!.getAttribute('href')).toContain('/compare')
    expect(compare!.textContent).toContain('Compare')
    // the title reads once, in the header
    expect(dialog.querySelector('h2.dtitle-main')!.textContent).toContain('login 500s on firefox')
    // a move fires the same intent as the wide popover's: Verify from
    // known is a T2 move, so its strip arms with its consequence
    moves.find((m) => m.getAttribute('data-testid') === 'action-verified')!.click()
    await settle()
    expect(dialog.querySelector('[data-testid="verify-skip-strip"]')).not.toBeNull()
    w.unmount()
  })

  it('in the Overview sheet a number sets its chip and closes the sheet; a latest row opens that defect\'s own sheet (M8)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    await w.find('[data-testid="registry-overview-btn"]').trigger('click')
    await settle()
    const dialog = () => document.querySelector<HTMLElement>('[data-testid="defects-overview-sheet"]')
    expect(dialog()).toBeTruthy()
    // the open number: the chip is set, the sheet closes, the URL gains ?status=
    dialog()!.querySelector<HTMLElement>('[data-testid="ov-open"]')!.click()
    await settle()
    expect(w.find('[data-testid="status-open"]').attributes('aria-pressed')).toBe('true')
    await vi.waitFor(() => expect(dialog()).toBeNull()) // the sheet's exit
    expect(router.currentRoute.value.query.status).toBe('open')
    // a latest row opens the defect's own sheet in the Overview's place
    await w.find('[data-testid="registry-overview-btn"]').trigger('click')
    await settle()
    const latest = dialog()!.querySelector<HTMLElement>('[data-testid^="ov-defect-"]')
    expect(latest).toBeTruthy()
    latest!.click()
    await settle()
    expect(router.currentRoute.value.name).toBe('defect-detail')
    await vi.waitFor(() => expect(sheet()?.querySelector('[data-testid="defect-view"]')).toBeTruthy())
    expect(document.querySelectorAll('[data-testid="defects-overview-sheet"]').length).toBeLessThan(2)
    w.unmount()
  })

  it('opening a defect PUSHES the URL and the sheet carries the payload + the rightbar cluster; the pane bar drops', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    await openFirstDefect(w)
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(router.currentRoute.value.params.defectId).toBe('d1')
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('Defect details')
    // the header grammar: Back · title · the pager cluster
    expect(dialog?.querySelector('[data-testid="detail-sheet-back"]')).toBeTruthy()
    expect(dialog?.textContent).toContain('login 500s on firefox')
    expect(dialog?.querySelector('[data-testid="defect-pager-pos"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="defect-prev"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="defect-next"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="defect-standalone"]')).toBeTruthy()
    // the payload is the ONE DefectView (the pane's own bar dropped)
    expect(dialog?.querySelector('[data-testid="defect-view"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="defect-view"]')?.getAttribute('data-kind')).toBe('defect')
    expect(dialog?.querySelector('.rp-rightbar')).toBeNull()
    // the page column under the overlay holds the list alone (an
    // overlay, not a swap: its layout is identical open and closed —
    // that is what keeps the list scroll alive, §2.3); the detail never
    // renders twice, and nothing stacks under the list (M8)
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    // the registry (the page under the overlay) never unmounted
    expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
    w.unmount()
  })

  it('a ?s= side row opens the same sheet (every row kind, one gesture)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(`${DEFECTS}?s=sug-new`)
    await settle()
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="defect-view"]')?.getAttribute('data-kind')).toBe('suggestion')
    // the standalone link is defect-only (the registry route is the
    // suggestion's only home) — present but disabled, like the pane's
    const standalone = dialog?.querySelector<HTMLButtonElement>('[data-testid="defect-standalone"]')
    expect(standalone?.disabled).toBe(true)
    expect(router.currentRoute.value.query.s).toBe('sug-new')
    w.unmount()
  })
})

describe('the sheet close laws (§4 gate 4)', () => {
  it('hardware Back closes the sheet and the LIST SCROLL POSITION SURVIVES (the registry never unmounts)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    // park the registry mid-scroll (the lane's rows area)
    const scroller = w.find('.lane-scroll').element as HTMLElement
    scroller.scrollTop = 90
    await openFirstDefect(w)
    expect(sheet()).toBeTruthy()
    router.back()
    await settle()
    expect(router.currentRoute.value.name).toBe('defects')
    await vi.waitFor(() => expect(closed()).toBe(true))
    // the same element, the same offset — the sheet was an overlay, not a swap
    const after = w.find('.lane-scroll').element as HTMLElement
    expect(after).toBe(scroller)
    expect(after.scrollTop).toBe(90)
    w.unmount()
  })

  it('Escape closes the sheet the same way (the URL law: dismissal clears the selection)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    await openFirstDefect(w)
    expect(router.currentRoute.value.params.defectId).toBe('d1')
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await settle()
    expect(router.currentRoute.value.name).toBe('defects')
    await vi.waitFor(() => expect(closed()).toBe(true))
    w.unmount()
  })

  it('focus returns to the OPENER (the registry row) when the sheet closes', async () => {
    stubTiers(true, false)
    const { w } = await boot(DEFECTS)
    await openFirstDefect(w, true)
    expect(sheet()).toBeTruthy()
    // jsdom never fires the leave transition's end — after-leave is the
    // transition end's stand-in (the R3 precedent: the REAL close runs
    // first, then the focus return)
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await settle()
    const drawer = w.findComponent(NDrawer)
    expect(drawer.exists()).toBe(true)
    drawer.vm.$emit('after-leave')
    await vi.waitFor(() =>
      expect((document.activeElement as HTMLElement | null)?.className).toContain('dopen'),
    )
    w.unmount()
  })

  it('the sheet\'s Back button reads "\u2039 Defects" (design 5: "\u2039 <Parent page name>", the fix round\u2019s P1-5) and dismisses via the URL law (the in-app back, never a dead button)', async () => {
    stubTiers(true, false)
    const { w, router } = await boot(DEFECTS)
    await openFirstDefect(w)
    const back = sheet()?.querySelector<HTMLButtonElement>('[data-testid="detail-sheet-back"]')
    expect(back).toBeTruthy()
    // the copy ruling: the parent page\u2019s name after the chevron, never the bare "Back"
    expect(back!.textContent?.trim()).toBe('Defects')
    expect(back!.querySelector('span')?.textContent?.trim()).toBe('Defects')
    expect(back!.getAttribute('aria-label')).toBe('Back to Defects')
    expect(back!.getAttribute('title')).toBe('Back to Defects')
    back!.click()
    await settle()
    expect(router.currentRoute.value.name).toBe('defects')
    await vi.waitFor(() => expect(closed()).toBe(true))
    w.unmount()
  })
})

describe('the tier law (§2.1: compact ≤640 · narrow 641–1023 · wide ≥1024)', () => {
  it('NARROW opens the SHEET over the list (R-U1): the detail never stacks, no scroll-into-view fires', async () => {
    // add-ui-page-anatomy R-U1: the narrow tier (641 to 1023) adopts
    // the compact posture; the one-column stack of the DETAIL is gone
    Element.prototype.scrollIntoView = vi.fn()
    stubTiers(false, true)
    const { w, router } = await boot(DEFECTS)
    // M8: the page column holds the list alone at the narrow tier too
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
    await openFirstDefect(w)
    expect(router.currentRoute.value.params.defectId).toBe('d1')
    // the sheet is the detail (an overlay over the list)...
    expect(sheet()).toBeTruthy()
    expect(closed()).toBe(false)
    // ...and nothing stacks under the list: no pane, no Overview block
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    // the m10 scroll-into-view of a stacked detail is RETIRED
    expect(Element.prototype.scrollIntoView).not.toHaveBeenCalled()
    w.unmount()
  })

  it('WIDE keeps the split pane: no sheet exists, the rightbar is the pane\'s own (desktop never regresses)', async () => {
    // jsdom without matchMedia defaults WIDE (the tier law's own default)
    const { w } = await boot(DEFECTS)
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(true)
    expect(w.findComponent(NDrawer).exists()).toBe(false)
    await openFirstDefect(w)
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-right"] .rp-rightbar').exists()).toBe(true)
    expect(sheet()).toBeNull()
    w.unmount()
  })

  it('a live tier flip hands the selection between the pane and the sheet (resize phone ↔ desktop)', async () => {
    const tiers = stubTiers(true, false)
    const { w } = await boot(DEFECTS)
    await openFirstDefect(w)
    expect(sheet()?.querySelector('[data-testid="defect-view"]')).toBeTruthy()
    // phone → desktop: the pane takes the selection, the sheet folds
    tiers.compact.fire(false)
    tiers.narrow.fire(false)
    await settle()
    await vi.waitFor(() => expect(closed()).toBe(true))
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(true)
    // desktop → phone: the sheet takes the selection back, the pane
    // folds (the page column holds the list alone: M8)
    tiers.compact.fire(true)
    await settle()
    expect(sheet()?.querySelector('[data-testid="defect-view"]')).toBeTruthy()
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    w.unmount()
  })

  it('a live flip into NARROW keeps the sheet (R-U1: the sheet posture holds below 1024)', async () => {
    const tiers = stubTiers(true, false)
    const { w } = await boot(DEFECTS)
    await openFirstDefect(w)
    expect(sheet()).toBeTruthy()
    tiers.compact.fire(false)
    tiers.narrow.fire(true)
    await settle()
    // still the sheet, never the stacked pane
    expect(closed()).toBe(false)
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(false)
    w.unmount()
  })
})
