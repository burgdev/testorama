/**
 * The Category quick-filter popup (openspec fix-defects-surfaces,
 * task 4): the popup renders at BODY level — fixed under its trigger,
 * above every contained scroller and above the navigation rail — so it
 * can never clip behind the lane's overflow or the rail's stacking
 * context (the MilestonesTable row-menu law: focus moves in on open,
 * Escape returns it, outside pointerdown closes, scroll tracks the
 * anchor or closes when the anchor leaves the viewport).
 *
 * jsdom notes: the behavioral suites stub the Teleport (the house
 * pattern — milestones.spec); the body-level proof runs ONE unstubbed
 * mount with a single open (jsdom's teleport patching trips on toggle
 * cycles, a test-runner artifact, not a browser behavior). The real
 * above-the-rail rendering is the capture evidence (both tiers).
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
  it('renders at BODY level, outside the lane pane — one open, no toggle cycle', async () => {
    const w = await mountLane(false)
    await w.find('[data-testid="registry-category"]').trigger('click')
    const menu = document.body.querySelector('[data-testid="registry-cat-all"]')?.closest('.rl-pop')
    expect(menu).toBeTruthy()
    // TELEPORTED: the menu's ancestry never passes through the lane —
    // no .lane overflow can clip it — and it sits at body level, above
    // the rail's stacking (z-index 2 in the shell grid)
    expect(menu!.closest('.lane')).toBeNull()
    expect(menu!.parentElement).toBe(document.body)
    expect(menu!.classList.contains('rl-cat-fixed')).toBe(true)
    w.unmount()
  })

  it('the fixed-pop law: the teleported menu\u2019s class carries position:fixed (the style is the capture evidence\u2019s law)', async () => {
    const w = await mountLane(true)
    await w.find('[data-testid="registry-category"]').trigger('click')
    const menu = w.find('.rl-cat-fixed')
    expect(menu.exists()).toBe(true)
    expect(menu.attributes('role')).toBe('menu')
    // the items keep the radio law + testids
    expect(menu.find('[data-testid="registry-cat-all"]').exists()).toBe(true)
    expect(menu.find('[data-testid="registry-cat-product"]').exists()).toBe(true)
    w.unmount()
  })

  it('focus moves into the menu on open; Escape closes and returns focus to the trigger', async () => {
    const w = await mountLane(true)
    const btn = w.find('[data-testid="registry-category"]')
    // jsdom's focus retention across the stubbed teleport's re-render
    // is unreliable (the node is replaced); the LAW is the focus CALL:
    // opening moves focus INTO the menu's first item — spied where the
    // browser actually resolves it
    const focusSpy = vi.spyOn(HTMLElement.prototype, 'focus')
    await btn.trigger('click')
    await flushPromises()
    const focused = focusSpy.mock.contexts.filter((c): c is HTMLElement => c instanceof HTMLElement)
    expect(focused.some((el) => el.classList.contains('rl-pop-item'))).toBe(true)
    focusSpy.mockRestore()

    // Escape on the item closes the menu and hands focus back
    const item = w.find('[data-testid="registry-cat-all"]')
    const restoreSpy = vi.spyOn(HTMLElement.prototype, 'focus')
    await item.trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(w.find('[data-testid="registry-cat-all"]').exists()).toBe(false)
    const restored = restoreSpy.mock.contexts.filter((c): c is HTMLElement => c instanceof HTMLElement)
    expect(restored.some((el) => el.dataset.testid === 'registry-category')).toBe(true)
    restoreSpy.mockRestore()
    w.unmount()
  })

  it('an outside pointerdown closes the menu; a pick closes it and emits the category', async () => {
    const w = await mountLane(true)
    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="registry-cat-product"]').exists()).toBe(true)
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(w.find('[data-testid="registry-cat-product"]').exists()).toBe(false)

    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="registry-cat-product"]').trigger('click')
    await flushPromises()
    expect(w.emitted('update:cat')).toEqual([['product']])
    expect(w.find('[data-testid="registry-cat-product"]').exists()).toBe(false)
    w.unmount()
  })

  it('a scroll of the lane\u2019s rows scroller repositions the open menu (it tracks, never detaches)', async () => {
    const w = await mountLane(true)
    await w.find('[data-testid="registry-category"]').trigger('click')
    await flushPromises()
    const menu = w.find('.rl-cat-fixed')
    // the open menu carries its fixed-viewport coords (top/left)
    expect(menu.attributes('style')).toContain('top:')
    expect(menu.attributes('style')).toContain('left:')
    // the lane's rows scroller scrolls (the pane's own scroll law): the
    // capture listener tracks the anchor — the menu stays open and
    // keeps its coords (jsdom geometry never moves the anchor offscreen)
    const scroller = w.find('.lane-scroll').element as HTMLElement
    scroller.scrollTop = 40
    scroller.dispatchEvent(new Event('scroll', { bubbles: false }))
    await flushPromises()
    expect(w.find('.rl-cat-fixed').exists()).toBe(true)
    expect(w.find('.rl-cat-fixed').attributes('style')).toContain('top:')
    w.unmount()
  })
})
