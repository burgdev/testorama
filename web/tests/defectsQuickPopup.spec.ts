/**
 * The Category quick-filter menu (openspec fix-defects-surfaces task
 * 4 → add-design-system S4): the hand-rolled body-level fixed popup is
 * retired — the menu rides TorPopover (the ONE popover engine, §3.6).
 * The clipping fix's OUTCOME is unchanged (the panel renders in its
 * OWN layer container at body level, above every contained scroller
 * and the navigation rail); the MECHANICS are the engine's: Esc +
 * focus return through the layer stack (§7.3), outside pointerdown
 * through the ONE document listener (§3.6), viewport-width closes /
 * height repositions (§3.6's resize rule).
 *
 * jsdom notes: the behavioral suites stub the Teleport (the house
 * pattern); the body-level proof runs ONE unstubbed mount. Naive's
 * real geometry is the capture evidence (both tiers).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: {} }),
    useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  }
})

import RegistryLane from '@/components/defects/RegistryLane.vue'
import type { RegistryChip, UnifiedRow } from '@/components/defects/registryRows'

const rows: UnifiedRow[] = [
  {
    id: 'd-1',
    kind: 'defect',
    defect: {
      id: 'd-1', projectId: 'p1', title: 'login 500s', state: 'new', category: 'product',
      createdBy: 't', createdAt: 1, updatedAt: 2, occurrences: 3, lastOccurrenceAt: 2, caseCount: 1,
    },
  } as unknown as UnifiedRow,
]

function laneProps() {
  return {
    project: 'p1',
    rows,
    chips: new Set<RegistryChip>(),
    chipCounts: { open: 1, closed: 0, queue: 0, dismissed: 0, muted: 0 },
    totalCount: 1,
    pageTotals: { open: 1, closed: 0, queue: 0, dismissed: 0, muted: 0, shownOpen: 1, shownClosed: 0, shownQueue: 0, shownMuted: 0 },
    search: '',
    filter: '',
    filterError: '',
    cat: '',
    override: false,
    sortKey: 'updated' as const,
    sortDir: 'desc' as const,
    selectedIds: new Set<string>(),
    selectedRowId: '',
    cursorId: '',
    acting: '',
    allShownSelected: false,
    bulkMuteCases: null,
    bulkMuteLoading: false,
    view: 'list' as const,
    timelines: {},
  }
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve({ data: [], page: { total: 0 } }))
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountLane(stubTeleport = true) {
  setActivePinia(createPinia())
  const wrapper = mount(RegistryLane, {
    props: laneProps(),
    global: {
      stubs: stubTeleport ? { teleport: true } : {},
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

describe('the Category quick-filter popup (the clipping fix)', () => {
  it('renders at BODY level, in its OWN layer container — one open, no toggle cycle', async () => {
    const w = await mountLane(false)
    await w.find('[data-testid="registry-category"]').trigger('click')
    const item = document.body.querySelector('[data-testid="registry-cat-all"]')
    expect(item).toBeTruthy()
    // the panel rides TorPopover's layer container (data-tor-layer), a
    // DIRECT body child — the menu's ancestry never passes through the
    // lane (no .lane overflow can clip it) and sits above the rail's
    // stacking (§3.6 M3a amended: every popover gets its own container)
    const container = item!.closest('[data-tor-layer]')
    expect(container).toBeTruthy()
    expect(container!.closest('.lane')).toBeNull()
    expect(container!.parentElement).toBe(document.body)
    w.unmount()
  })

  it('the engine\u2019s panel law: role=menu (TorPopover kind=menu) + the items keep the radio law', async () => {
    const w = await mountLane(false)
    await w.find('[data-testid="registry-category"]').trigger('click')
    const menu = document.body.querySelector('[role="menu"]')
    expect(menu).toBeTruthy()
    expect(menu!.getAttribute('aria-label')).toBe('Filter by category')
    // the items keep the radio law + testids
    expect(menu!.querySelector('[data-testid="registry-cat-all"]')).toBeTruthy()
    expect(menu!.querySelector('[data-testid="registry-cat-product"]')).toBeTruthy()
    // the trigger carries the engine's aria pair
    const btn = w.find('[data-testid="registry-category"]')
    expect(btn.attributes('aria-expanded')).toBe('true')
    expect(btn.attributes('aria-haspopup')).toBe('menu')
    w.unmount()
  })

  it('focus moves into the menu on open; Escape closes and returns focus to the trigger', async () => {
    const w = await mountLane(false)
    const btn = w.find('[data-testid="registry-category"]')
    // opening moves focus INTO the menu's first item (the popover law;
    // TorPopover focuses the panel, the roving watcher takes the item)
    const focusSpy = vi.spyOn(HTMLElement.prototype, 'focus')
    await btn.trigger('click')
    await flushPromises()
    const focused = focusSpy.mock.contexts.filter((c): c is HTMLElement => c instanceof HTMLElement)
    expect(focused.some((el) => el.classList.contains('rl-pop-item'))).toBe(true)
    focusSpy.mockRestore()

    // Escape (the STACK's one capture-phase owner, §7.3) closes the
    // top layer and hands focus back to the opener; the panel rides
    // its 120ms exit fade
    const item = document.querySelector<HTMLElement>('[data-testid="registry-cat-all"]')
    expect(item).toBeTruthy()
    const restoreSpy = vi.spyOn(HTMLElement.prototype, 'focus')
    item!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await new Promise((r) => setTimeout(r, 170))
    expect(document.querySelector('[data-testid="registry-cat-all"]')).toBeNull()
    const restored = restoreSpy.mock.contexts.filter((c): c is HTMLElement => c instanceof HTMLElement)
    expect(restored.some((el) => el.dataset.testid === 'registry-category')).toBe(true)
    restoreSpy.mockRestore()
    w.unmount()
  })

  it('an outside pointerdown closes the menu; a pick closes it and emits the category', async () => {
    const w = await mountLane(false)
    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="registry-cat-product"]')).toBeTruthy()
    // the ONE document listener (§3.6) closes on outside pointerdown;
    // the panel rides its exit fade
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await new Promise((r) => setTimeout(r, 170))
    expect(document.querySelector('[data-testid="registry-cat-product"]')).toBeNull()

    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="registry-cat-product"]') as HTMLElement).click()
    await flushPromises()
    expect(w.emitted('update:cat')).toEqual([['product']])
    await new Promise((r) => setTimeout(r, 170))
    expect(document.querySelector('[data-testid="registry-cat-product"]')).toBeNull()
    w.unmount()
  })

  it('a scroll of the lane\u2019s rows scroller keeps the menu open (the engine tracks, never detaches)', async () => {
    const w = await mountLane(false)
    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    // the panel lives in its layer container (the engine's positioning
    // owns the geometry; Naive tracks the anchor on scroll)
    expect(document.querySelector('[data-testid="registry-cat-all"]')).toBeTruthy()
    const scroller = w.find('.lane-scroll').element as HTMLElement
    scroller.scrollTop = 40
    scroller.dispatchEvent(new Event('scroll', { bubbles: false }))
    await flushPromises()
    // a lane scroll (no viewport WIDTH change) never closes the menu —
    // §3.6's resize rule closes only on width changes
    expect(document.querySelector('[data-testid="registry-cat-all"]')).toBeTruthy()
    w.unmount()
  })
})
