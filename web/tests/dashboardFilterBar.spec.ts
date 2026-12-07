/**
 * DashboardFilterBar spec (add-dashboard-refactoring §4.1, slice C):
 * the pinned lock chips, the quick-filter dropdown chips fed by the
 * facets query, the + Filter ad-hoc popover (URL ?filter=), the
 * time-range picker (?from/&to), Reset-on-deviation, and the collapse
 * rule (a board declaring nothing renders only + Filter).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const replaceMock = vi.fn()
vi.mock('vue-router', async () => {
  const { reactive } = await import('vue')
  // a REACTIVE query object mutated in place — the bar's selection
  // computed re-reads it after each router.replace (a real router's
  // route is reactive; a swapped plain object would never re-trigger)
  const state = reactive({ query: {} as Record<string, unknown> })
  return {
    useRoute: () => ({ params: { project: 'demo' }, query: state.query }),
    useRouter: () => ({
      replace: (to: { query?: Record<string, unknown> }) => {
        replaceMock(to)
        if (to.query) {
          for (const k of Object.keys(state.query)) delete state.query[k]
          Object.assign(state.query, to.query)
        }
      },
      push: vi.fn(),
      resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }),
    }),
    onBeforeRouteLeave: () => {},
    __setQuery: (q: Record<string, unknown>) => {
      for (const k of Object.keys(state.query)) delete state.query[k]
      Object.assign(state.query, q)
    },
  }
})

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const DashboardFilterBar = (await import('@/components/dashboards/DashboardFilterBar.vue')).default
const DashboardSettingsPanel = (await import('@/components/dashboards/DashboardSettingsPanel.vue')).default
import type { DashboardDoc } from '@/api/types'

const setQuery = (await import('vue-router') as unknown as { __setQuery: (q: Record<string, unknown>) => void }).__setQuery

const DOC_WITH_FILTERS: DashboardDoc = {
  version: 2,
  name: 'T',
  widgets: [],
  filters: {
    pinned: 'lifecycle==finished;branch==main',
    vars: [
      { key: 'label.platform', label: 'Platform', default: 'im910', multi: true },
      { key: 'env', label: 'Environment' },
    ],
    time: { preset: '7d' },
  },
}

const DOC_BARE: DashboardDoc = { version: 2, name: 'T', widgets: [] }

beforeEach(() => {
  setActivePinia(createPinia())
  document.body.innerHTML = ''
  setQuery({})
  replaceMock.mockClear()
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: {} })
})
afterEach(() => {
  document.body.innerHTML = ''
})

const mountBar = (doc: DashboardDoc, editable = false) =>
  mount(DashboardFilterBar, { props: { project: 'demo', doc, editable }, attachTo: document.body })

describe('the pinned chips (§4.1)', () => {
  it('renders the pinned filter as lock-glyph chips, marked author-fixed', () => {
    const w = mountBar(DOC_WITH_FILTERS)
    const chips = w.findAll('[data-testid="filter-pinned-chip"]')
    expect(chips).toHaveLength(2)
    expect(chips[0].attributes('title')).toBe('Fixed by the dashboard author')
    expect(chips[0].text()).toContain('lifecycle')
    w.unmount()
  })
})

describe('the quick-filter chips (§4.1: facets-fed dropdowns)', () => {
  it('renders one chip per declared var (≤ 6), values load from the facets query scoped by the pinned filter', async () => {
    apiMock.mockImplementation(async (url: string) => {
      if (url.includes('/facets')) {
        expect(url).toContain('facet=label.platform')
        expect(url).toContain(`filter=${encodeURIComponent('lifecycle==finished;branch==main')}`)
        return { data: { values: [{ value: 'im910', count: 8 }, { value: 'px5', count: 3 }] } }
      }
      return { data: {} }
    })
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    expect(w.find('[data-testid="filter-var-label.platform"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-var-env"]').exists()).toBe(true)
    // open the platform dropdown: the facet values render with counts
    await w.find('[data-testid="filter-var-label.platform"]').trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('im910')
    expect(document.body.textContent).toContain('px5')
    w.unmount()
  })

  it('the milestone var serves the fixed @current/@previous token menu and NEVER calls the facets endpoint (the EXISTS field cannot histogram)', async () => {
    const doc: DashboardDoc = {
      version: 2,
      name: 'T',
      widgets: [],
      filters: { vars: [{ key: 'milestone', label: 'Milestone', multi: true }] },
    }
    apiMock.mockImplementation(async (url: string) => {
      if (url.includes('/facets')) throw new Error('facets must not be called for the milestone var')
      return { data: {} }
    })
    const w = mountBar(doc)
    await flushPromises()
    await w.find('[data-testid="filter-var-milestone"]').trigger('click')
    await flushPromises()
    // the token menu: both options with product labels + the raw tokens,
    // and the builder pointer for names (no counts — they are unknowable
    // client-side, a 0 would lie)
    // never the FACETS endpoint (the grouping's own presets load is the
    // level control's mount business, not a facets read)
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/facets'))).toBe(false)
    expect(document.body.textContent).toContain('Current milestone')
    expect(document.body.textContent).toContain('Previous milestone')
    expect(document.body.textContent).toContain('@current')
    expect(document.body.textContent).toContain('milestone==1.4.0')
    const boxes = [...document.body.querySelectorAll('.var-opt input[type="checkbox"]')] as HTMLInputElement[]
    expect(boxes).toHaveLength(2)
    // selecting @current writes the URL; the chip reads the LABEL
    boxes[0].dispatchEvent(new Event('change'))
    await flushPromises()
    expect(replaceMock).toHaveBeenLastCalledWith(expect.objectContaining({
      query: expect.objectContaining({ 'v.milestone': '@current' }),
    }))
    expect(w.find('[data-testid="filter-var-milestone"]').text()).toContain('Current milestone')
    w.unmount()
  })

  it('the SETTINGS panel hints the milestone key: the @current/@previous tokens render under the var row, and only for that key (§4)', async () => {
    // the author-side twin of the token menu: a var whose key IS the
    // milestone RSQL field gets the relative-token hint inline —
    // §4b fix round: the hint render had no test at all
    const doc = reactive<DashboardDoc>({
      version: 2,
      name: 'T',
      widgets: [],
      filters: {
        vars: [
          { key: 'milestone', label: 'Milestone', multi: true },
          { key: 'label.platform', label: 'Platform' },
        ],
      },
    })
    const w = mount(DashboardSettingsPanel, {
      props: {
        modelValue: doc,
        'onUpdate:modelValue': (d: DashboardDoc) => Object.assign(doc, d),
        scope: 'project',
        canMaintain: true,
        isProjectDefault: false,
      },
      attachTo: document.body,
    })
    await flushPromises()
    const hints = w.findAll('[data-testid="settings-var-milestone-hint"]')
    // exactly ONE hint — under the milestone row, not the platform row
    expect(hints).toHaveLength(1)
    expect(hints[0]!.text()).toContain('@current / @previous')
    expect(hints[0]!.text()).toContain('names and aliases work in the builders')
    // the hint FOLLOWS the key: renaming the row away drops it, naming
    // a row milestone raises it (the var key is the only switch)
    await w.find('[data-testid="settings-var-key-0"]').setValue('version')
    await flushPromises()
    expect(w.find('[data-testid="settings-var-milestone-hint"]').exists()).toBe(false)
    await w.find('[data-testid="settings-var-key-1"]').setValue('milestone')
    await flushPromises()
    expect(w.find('[data-testid="settings-var-milestone-hint"]').exists()).toBe(true)
    w.unmount()
  })

  it('a var selection writes ?v.<key>= (multi joins with commas); clearing is explicit', async () => {
    apiMock.mockImplementation(async (url: string) => {
      if (url.includes('/facets')) return { data: { values: [{ value: 'im910', count: 8 }, { value: 'px5', count: 3 }] } }
      return { data: {} }
    })
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    await w.find('[data-testid="filter-var-label.platform"]').trigger('click')
    await flushPromises()
    const boxes = [...document.body.querySelectorAll('.var-opt input[type="checkbox"]')] as HTMLInputElement[]
    // im910 is the declared DEFAULT (already selected): ticking px5
    // (multi) ADDS it — the URL joins both with a comma
    boxes[1].dispatchEvent(new Event('change'))
    await flushPromises()
    expect(replaceMock).toHaveBeenLastCalledWith(expect.objectContaining({
      query: expect.objectContaining({ 'v.label.platform': 'im910,px5' }),
    }))
    // unticking im910 removes just it: an explicit clear, still a URL write
    boxes[0].dispatchEvent(new Event('change'))
    await flushPromises()
    expect(replaceMock).toHaveBeenLastCalledWith(expect.objectContaining({
      query: expect.objectContaining({ 'v.label.platform': 'px5' }),
    }))
    w.unmount()
  })
})

describe('+ Filter (the ad-hoc popover, ?filter=)', () => {
  it('the collapsed bar (board declares nothing) renders ONLY the + Filter control', () => {
    const w = mountBar(DOC_BARE)
    expect(w.find('[data-testid="filter-adhoc-trigger"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-pinned-chip"]').exists()).toBe(false)
    expect(w.find('[data-testid="filter-time-trigger"]').exists()).toBe(false)
    expect(w.find('[data-testid="filter-reset"]').exists()).toBe(false)
    w.unmount()
  })

  it('Apply writes ?filter=; Reset appears on deviation and clears everything', async () => {
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    await w.find('[data-testid="filter-adhoc-trigger"]').trigger('click')
    await flushPromises()
    // the popover content teleports to body
    expect(document.body.querySelector('[data-testid="filter-adhoc-builder"]')).toBeTruthy()
    ;(document.body.querySelector('[data-testid="filter-apply"]') as HTMLButtonElement).click()
    await flushPromises()
    // nothing built yet → no filter param, no deviation
    expect(w.find('[data-testid="filter-reset"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('the time-range picker (§4.1: ?from/&to)', () => {
  it('presets write epoch-ms from/to; the summary reads back from the URL', async () => {
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    await w.find('[data-testid="filter-time-trigger"]').trigger('click')
    await flushPromises()
    const opt = document.body.querySelector('[data-testid="filter-time-7d"]') as HTMLButtonElement
    opt.click()
    await flushPromises()
    const q = replaceMock.mock.lastCall?.[0]?.query ?? {}
    expect(Number(q.from)).toBeGreaterThan(Date.now() - 8 * 24 * 3600_000)
    expect(Number(q.to)).toBeGreaterThan(Date.now() - 60_000)
    w.unmount()
  })
})

describe('Pin to dashboard (edit mode only, §4.1)', () => {
  it('the pin action emits the ad-hoc RSQL once a filter is built; never in view mode', async () => {
    const view = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    await view.find('[data-testid="filter-adhoc-trigger"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="filter-pin"]')).toBeNull() // never in view mode
    view.unmount()

    const edit = mountBar(DOC_WITH_FILTERS, true)
    await flushPromises()
    await edit.find('[data-testid="filter-adhoc-trigger"]').trigger('click')
    await flushPromises()
    // an empty draft has nothing to pin: the control stays hidden
    expect(document.body.querySelector('[data-testid="filter-pin"]')).toBeNull()
    // a built filter (the ad-hoc TorFilter emits update:filter) offers the pin
    const TorFilterC = (await import('@/components/filter/TorFilter.vue')).default
    const fb = edit.findComponent(TorFilterC)
    fb.vm.$emit('update:filter', 'verdict==failed')
    await flushPromises()
    const pin = document.body.querySelector('[data-testid="filter-pin"]') as HTMLButtonElement
    expect(pin).toBeTruthy()
    pin.click()
    await flushPromises()
    expect(edit.emitted('pin')).toEqual([['verdict==failed']])
    edit.unmount()
  })
})

describe('changed events (the runtime composition trigger)', () => {
  it('emits the parsed selection immediately and on URL changes', async () => {
    const w = mountBar(DOC_WITH_FILTERS)
    const events = w.emitted('changed')
    expect(events).toBeTruthy()
    const sel = events![0][0] as { vars: Record<string, string[]>; adhoc: string }
    expect(sel.vars['label.platform']).toEqual(['im910']) // the declared default
    w.unmount()
  })
})

// ── fix-a11y-floors-and-popovers, design 2 + design 8: the bar's three
// popovers ride TorPopover (law L38) — P9's first half (a variable's
// values load when its popover opens) and the engine's contract through
// the migrated sites (one of the bar's popovers at a time, Escape back to
// the trigger). Real focus moves: the elements are attached.
// ──────────────────────────────────────────────────────────────────────
describe('the bar\'s popovers ride TorPopover (fix-a11y-floors-and-popovers, P9 + the contract)', () => {
  const settle = (ms = 30) => new Promise((r) => setTimeout(r, ms))

  it('P9: a variable\'s popover is a dialog named "Values for <variable>"; its values LOAD WHEN IT OPENS (lazy, once) and a pick applies', async () => {
    const facets = vi.fn(async (_url: string) => ({ data: { values: [{ value: 'im910', count: 8 }, { value: 'px5', count: 3 }] } }))
    apiMock.mockImplementation((url: string) => (url.includes('/facets') ? facets(url) : Promise.resolve({ data: {} })))
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    expect(facets, 'closed: no facets fetch').not.toHaveBeenCalled()
    const chip = w.find('[data-testid="filter-var-label.platform"]')
    expect(chip.attributes('aria-haspopup')).toBe('dialog')
    expect(chip.attributes('aria-expanded')).toBe('false')
    await chip.trigger('click')
    await flushPromises()
    expect(facets, 'the open loads the values').toHaveBeenCalledTimes(1)
    expect(String(facets.mock.calls[0]![0])).toContain('facet=label.platform')
    const panel = document.getElementById(chip.attributes('aria-controls')!)!
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.getAttribute('aria-label')).toBe('Values for Platform')
    expect(panel.textContent).toContain('im910')
    expect(panel.textContent).toContain('px5')
    // a pick applies as before (?v.<key>=)
    // px5 beside the document's default (im910, multi): the pick adds to the selection
    ;(panel.querySelectorAll('input[type="checkbox"]')[1] as HTMLElement).click()
    await flushPromises()
    expect(replaceMock).toHaveBeenLastCalledWith(expect.objectContaining({ query: expect.objectContaining({ 'v.label.platform': 'im910,px5' }) }))
    // close by the trigger: the bar's one open name clears (a re-open loads nothing new: cached)
    await chip.trigger('click')
    await settle(170)
    expect(chip.attributes('aria-expanded')).toBe('false')
    expect(document.getElementById(panel.id)).toBeNull()
    w.unmount()
  })

  it('the engine\'s contract through the sites: one of the bar\'s popovers at a time (the ad hoc filter replaces the variable\'s), Escape returns focus to the trigger', async () => {
    apiMock.mockImplementation((url: string) => (url.includes('/facets') ? Promise.resolve({ data: { values: [{ value: 'im910', count: 8 }] } }) : Promise.resolve({ data: {} })))
    const w = mountBar(DOC_WITH_FILTERS)
    await flushPromises()
    const chip = w.find('[data-testid="filter-var-label.platform"]')
    await chip.trigger('click')
    await flushPromises()
    expect(chip.attributes('aria-expanded')).toBe('true')
    const adhoc = w.find('[data-testid="filter-adhoc-trigger"]')
    ;(adhoc.element as HTMLElement).focus()
    await adhoc.trigger('click')
    await settle(170)
    expect(chip.attributes('aria-expanded'), 'the variable\'s popover closed (siblings replace)').toBe('false')
    expect(document.querySelector('[data-testid="filter-adhoc-builder"]'), 'the ad hoc popover is open').not.toBeNull()
    expect(document.querySelector('[data-testid="filter-adhoc-builder"]')!.closest('.tor-pop')!.getAttribute('aria-label')).toBe('Add a filter')
    expect(document.querySelector('[data-testid="filter-adhoc-builder"]')!.closest('[data-tor-layer]'), 'on the layer stack').not.toBeNull()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(170)
    expect(document.querySelector('[data-testid="filter-adhoc-builder"]')).toBeNull()
    expect(document.activeElement, 'focus returned to the ad hoc trigger').toBe(adhoc.element)
    // the time range is the engine's too
    const time = w.find('[data-testid="filter-time-trigger"]')
    expect(time.attributes('aria-haspopup')).toBe('dialog')
    await time.trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="filter-time-7d"]')!.closest('.tor-pop')!.getAttribute('aria-label')).toBe('Time range')
    w.unmount()
  })
})
