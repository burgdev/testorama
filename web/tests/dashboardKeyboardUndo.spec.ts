/**
 * dashboardKeyboardUndo spec (add-dashboard-refactoring §3.3, slice C):
 * the keyboard move/resize/delete/config contract on the grid editor,
 * the live-region announcements, and the undo/redo draft history
 * (50-op cap) — including the global Ctrl+S / Ctrl+Z / Shift+Z keys the
 * builder owns.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount as mountRaw, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { useToastStore } from '@/stores/toast'
import { drainToasts, piniaOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div (the builder mount)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: 'board-edit' }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  onBeforeRouteLeave: () => {},
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const DashboardGridEditor = (await import('@/components/dashboards/DashboardGridEditor.vue')).default
const DashboardBoardViewRaw = (await import('@/views/DashboardBoardView.vue?raw')).default
const { GridItem } = await import('grid-layout-plus')
const DashboardBuilder = (await import('@/components/dashboards/DashboardBuilder.vue')).default
const { useDashboardDraft, HISTORY_CAP } = await import('@/composables/useDashboardDraft')
import type { DashboardDoc } from '@/api/types'

const DOC: DashboardDoc = {
  version: 2,
  name: 'Keyboard',
  widgets: [
    { id: 'kpi1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
    { id: 'trend1', type: 'verdict-trend', title: 'Nightly trend', gridPos: { x: 8, y: 0, w: 8, h: 5 }, query: { source: 'runs' } },
  ],
}

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
const mount = ((comp: Parameters<typeof mountRaw>[0], opts?: Parameters<typeof mountRaw>[1]) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  const w = mountRaw(comp, { ...opts, global: { ...opts?.global, plugins } })
  mountedWrappers.push(w)
  return w
}) as typeof mountRaw

function mountEditor(doc: DashboardDoc = DOC) {
  const draft = useDashboardDraft(doc)
  const w = mount(DashboardGridEditor, {
    props: { project: 'demo', draft, results: new Map() },
    attachTo: document.body,
  })
  return { w, draft }
}

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  document.body.innerHTML = ''
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  document.body.innerHTML = ''
})

const key = (el: Element, k: string, opts: KeyboardEventInit = {}) =>
  el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true, ...opts }))

describe('the keyboard contract (§3.3, the a11y law)', () => {
  it('P10 (fix-a11y-floors-and-popovers, design 4 R5): Tab reaches a widget — a NAMED GROUP (role=group, aria-roledescription=widget) whose name holds the title and the geometry; the selected item ALONE carries aria-current; no gridcell, no aria-selected', async () => {
    const { w } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')
    expect(item.attributes('tabindex')).toBe('0')
    // a `gridcell` without a `grid` and a `row` was a false structure (axe
    // aria-required-parent, critical): the item is a named widget group
    expect(item.attributes('role')).toBe('group')
    expect(item.attributes('aria-roledescription')).toBe('widget')
    expect(item.attributes('aria-label')).toBe('Pass rate, column 1, row 1, size 4 × 2')
    expect(item.attributes('aria-selected')).toBeUndefined()
    expect(w.find('[role="gridcell"]').exists()).toBe(false)
    // nothing selected at mount: no aria-current anywhere
    expect(w.findAll('[aria-current]').length).toBe(0)
    // select it (the config verb selects): aria-current="true" on that item alone
    await w.find('[data-testid="builder-config-kpi1"]').trigger('click')
    expect(item.attributes('aria-current')).toBe('true')
    expect(w.findAll('[aria-current="true"]').length).toBe(1)
    // Escape deselects: the attribute leaves
    key(item.element, 'Escape')
    await flushPromises()
    expect(item.attributes('aria-current')).toBeUndefined()
    w.unmount()
  })

  it('P2b (fix-product-follow-ups-batch-3, item 2): consumed Escape keeps aria-current and emits no select(null); unconsumed Escape deselects and marks defaultPrevented; nothing selected leaves defaultPrevented false', async () => {
    const { w } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')

    // Nothing selected: Escape leaves defaultPrevented false
    const idleEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    item.element.dispatchEvent(idleEv)
    await flushPromises()
    expect(idleEv.defaultPrevented, 'nothing selected leaves Escape unprevented').toBe(false)

    // Select widget
    await w.find('[data-testid="builder-config-kpi1"]').trigger('click')
    expect(item.attributes('aria-current')).toBe('true')
    const selectCountBefore = (w.emitted('select') ?? []).length

    // Consumed Escape (defaultPrevented already true): keeps selection, emits no select(null) (RED on tip)
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    item.element.dispatchEvent(consumedEv)
    await flushPromises()
    expect(item.attributes('aria-current'), 'consumed Escape must keep aria-current="true"').toBe('true')
    expect((w.emitted('select') ?? []).length, 'consumed Escape must not emit select(null)').toBe(selectCountBefore)

    // Unconsumed Escape while selected: deselects, emits select(null), and marks defaultPrevented
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    item.element.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'unconsumed Escape that deselects must mark defaultPrevented').toBe(true)
    expect(item.attributes('aria-current')).toBeUndefined()
    const selectEvents = w.emitted('select') ?? []
    expect(selectEvents[selectEvents.length - 1]).toEqual([null])

    // DashboardBoardView's board-draft layer must opt into escOnlyWhenDirty: true
    // so clean Escape reaches DashboardGridEditor unconsumed (J2 proves it live too)
    expect(DashboardBoardViewRaw).toMatch(/id:\s*['"]board-draft['"][\s\S]{0,250}escOnlyWhenDirty:\s*true/)
    w.unmount()
  })

  it('arrows move one cell; the move is announced through the live region', async () => {
    const { w, draft } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')
    key(item.element, 'ArrowRight')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(1)
    key(item.element, 'ArrowDown')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.y).toBe(1)
    const live = w.find('[data-testid="grid-live-region"]')
    expect(live.text()).toBe('Pass rate moved to column 2, row 2') // 1-based
    w.unmount()
  })

  it('a blocked move denies and announces; the grid edge clamps', async () => {
    const { w, draft } = mountEditor()
    // kpi1 sits left of trend1 at x=0..3; trend1 at x=8 — moving kpi1
    // right four times is free until it hits trend1's left edge
    const item = w.find('[data-testid="grid-item-kpi1"]')
    for (let i = 0; i < 4; i++) key(item.element, 'ArrowRight')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(4)
    key(item.element, 'ArrowRight') // would reach x=5..8 → collides trend1
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(4)
    expect(w.find('[data-testid="grid-live-region"]').text()).toBe('Pass rate is blocked')
    // the edge: ArrowUp at y=0 clamps to no-op
    key(item.element, 'ArrowUp')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.y).toBe(0)
    w.unmount()
  })

  it('Shift+arrows resize one cell: Right/Down GROW, Left/Up SHRINK, min sizes held', async () => {
    const { w, draft } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')
    key(item.element, 'ArrowRight', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.w).toBe(5)
    key(item.element, 'ArrowDown', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.h).toBe(3)
    expect(w.find('[data-testid="grid-live-region"]').text()).toBe('Pass rate resized to 5 × 3')
    // SHRINK (review must-fix 2): Shift+Left/Up shrink the right/bottom
    // edges, floored at the type minimum — x/y NEVER move on shrink
    key(item.element, 'ArrowLeft', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.w).toBe(4)
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(0)
    key(item.element, 'ArrowUp', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.h).toBe(2)
    expect(draft.draft.value.widgets[0].gridPos.y).toBe(0)
    // at the minimum: further shrink is a no-op with the announcement
    key(item.element, 'ArrowLeft', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.w).toBe(4) // kpi min width
    expect(w.find('[data-testid="grid-live-region"]').text()).toContain('minimum')
    w.unmount()
  })

  it('the right EDGE clamps: a wide widget never lands past column 24 (must-fix 1)', async () => {
    const doc: DashboardDoc = {
      version: 2,
      name: 'Edge',
      widgets: [
        { id: 'wide', type: 'verdict-trend', title: 'Wide', gridPos: { x: 12, y: 0, w: 12, h: 5 }, query: { source: 'runs' } },
      ],
    }
    const draft = useDashboardDraft(doc)
    const w = mount(DashboardGridEditor, {
      props: { project: 'demo', draft, results: new Map() },
      attachTo: document.body,
    })
    const item = w.find('[data-testid="grid-item-wide"]')
    // x=12, w=12 → already at the right edge: ArrowRight is a no-op
    // (x + w ≤ 24 — the old clamp let it land at x=13, right edge 25,
    // and the save then failed server validGrid)
    key(item.element, 'ArrowRight')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(12)
    expect(draft.draft.value.widgets[0].gridPos.w).toBe(12)
    // growth past the edge clamps too: Shift+Right cannot exceed 24-x
    key(item.element, 'ArrowRight', { shiftKey: true })
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x + draft.draft.value.widgets[0].gridPos.w).toBeLessThanOrEqual(24)
    // moving LEFT works and then moving right clamps at the new edge
    key(item.element, 'ArrowLeft')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(11)
    key(item.element, 'ArrowRight')
    key(item.element, 'ArrowRight')
    await flushPromises()
    expect(draft.draft.value.widgets[0].gridPos.x).toBe(12) // 24 - w = 12
    w.unmount()
  })

  it('inner buttons keep their keys (must-fix 3): Enter clicks, Delete never nukes the widget', async () => {
    const { w, draft } = mountEditor()
    const rm = w.find('[data-testid="builder-rm-kpi1"]')
    await rm.trigger('focus')
    // Enter on the focused REMOVE button: the item handler must NOT
    // hijack it into config-open
    key(rm.element, 'Enter')
    await flushPromises()
    expect(w.emitted('select')?.at(-1)).toBeUndefined()
    // Delete on the focused button: the widget must survive (the button
    // keeps its own key semantics — nothing removes the widget)
    key(rm.element, 'Delete')
    await flushPromises()
    expect(draft.draft.value.widgets.some((x) => x.id === 'kpi1')).toBe(true)
    w.unmount()
  })

  it('U2: ALL FOUR resize handles render (left/top edges join right/bottom)', () => {
    const { w } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')
    for (const h of ['.tor-rz-l', '.tor-rz-r', '.tor-rz-t', '.tor-rz-b', '.tor-rz-c']) {
      expect(item.find(h).exists()).toBe(true)
    }
    w.unmount()
  })

  it('Delete removes (with the UNDO-ACTION toast) and Enter opens config; Esc deselects, never discards', async () => {
    const { w, draft } = mountEditor()
    const item = w.find('[data-testid="grid-item-kpi1"]')
    key(item.element, 'Delete')
    await flushPromises()
    expect(draft.draft.value.widgets.map((x) => x.id)).toEqual(['trend1'])
    // the undo toast fired — WITH the action (must-fix 4), and the
    // action's run() restores the widget
    const store = useToastStore(piniaOf(w))
    const toast = store.toasts.find((t: { text: string }) => t.text.includes('Removed Pass rate'))
    expect(toast).toBeTruthy()
    expect(toast!.action?.label).toBe('Undo')
    store.runAction(toast!.id)
    await flushPromises()
    expect(draft.draft.value.widgets.map((x) => x.id)).toEqual(['kpi1', 'trend1']) // restored

    const trend = w.find('[data-testid="grid-item-trend1"]')
    await trend.trigger('click')
    expect(w.emitted('select')?.at(-1)).toEqual(['trend1'])
    key(trend.element, 'Enter')
    await flushPromises()
    expect(w.emitted('select')?.at(-1)).toEqual(['trend1'])
    key(trend.element, 'Escape')
    await flushPromises()
    expect(w.emitted('select')?.at(-1)).toEqual([null])
    // Esc NEVER discards — and the full delete→undo round trip lands
    // back at the ORIGINAL doc (dirty false: the history is honest)
    expect(draft.dirty.value).toBe(false)
    w.unmount()
  })

  it('a DRAG is undoable (the checkpoint lands BEFORE the gesture applies, smaller-fix)', async () => {
    const { w, draft } = mountEditor()
    const trendItem = w.findAllComponents(GridItem).find((gi) => gi.props('i') === 'trend1')!
    const before = draft.draft.value.widgets[1].gridPos.y
    // simulate the glp gesture event sequence: 'move' fires FIRST (the
    // pre-gesture checkpoint lands there), glp then writes the new
    // geometry into the draft through the layout sync, 'moved' ends it
    trendItem.vm.$emit('move', 'trend1', 8, 3)
    await flushPromises()
    // glp's write-back (the glpLayout watcher path):
    draft.draft.value.widgets[1].gridPos = { ...draft.draft.value.widgets[1].gridPos, y: 3 }
    trendItem.vm.$emit('moved', 'trend1', 8, 3)
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(3)
    // undo restores the PRE-drag geometry (the old @moved checkpoint
    // snapshotted the POST-drag state — a no-op undo)
    draft.undo()
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(before)
    w.unmount()
  })
})

describe('undo / redo (§3.3: the 50-op draft history)', () => {
  it('arrow moves are undoable one by one; Shift+Z redoes', async () => {
    const { w, draft } = mountEditor()
    const item = w.find('[data-testid="grid-item-trend1"]')
    key(item.element, 'ArrowDown')
    key(item.element, 'ArrowDown')
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(2)
    draft.undo()
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(1)
    draft.undo()
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(0)
    draft.redo()
    await flushPromises()
    expect(draft.draft.value.widgets[1].gridPos.y).toBe(1)
    expect(draft.dirty.value).toBe(true) // history is not the dirty flag
    w.unmount()
  })

  it('the history caps at 50 ops (the oldest fall off)', () => {
    const draft = useDashboardDraft(DOC)
    for (let i = 0; i < HISTORY_CAP + 5; i++) {
      draft.checkpoint()
      draft.draft.value.widgets[0].gridPos = { ...draft.draft.value.widgets[0].gridPos, y: i }
    }
    let undos = 0
    while (draft.undo()) undos++
    expect(undos).toBe(HISTORY_CAP)
  })

  it('Ctrl/Cmd+Z and Shift+Z drive the history from anywhere in edit mode; Ctrl+S saves', async () => {
    // the BUILDER owns the global keys (they must work with focus on the
    // edit bar, not only on a grid item); geometry reads back through
    // the item's aria-label (script-setup bindings are closed on vm)
    apiMock.mockResolvedValue({ data: { results: [] } })
    const w = mount(DashboardBuilder, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    const aria = () => {
      const label = w.find('[data-testid="grid-item-trend1"]').attributes('aria-label') ?? ''
      return /row (\d+)/.exec(label)![1]
    }
    // a keyboard move on the item, then undo via the GLOBAL listener
    const item = w.find('[data-testid="grid-item-trend1"]')
    key(item.element, 'ArrowDown')
    await flushPromises()
    expect(aria()).toBe('2')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, bubbles: true, cancelable: true }))
    await flushPromises()
    expect(aria()).toBe('1')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Z', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }))
    await flushPromises()
    expect(aria()).toBe('2')
    // Ctrl+S emits save with the normalized v2 doc
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true, bubbles: true, cancelable: true }))
    await flushPromises()
    const emitted = w.emitted('save')
    expect(emitted).toBeTruthy()
    expect((emitted![0][0] as DashboardDoc).version).toBe(2)
    w.unmount()
  })
})
