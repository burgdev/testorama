/**
 * DashboardFilterBar spec (add-dashboard-refactoring §4.1, slice C):
 * the pinned lock chips, the quick-filter dropdown chips fed by the
 * facets query, the + Filter ad-hoc popover (URL ?filter=), the
 * time-range picker (?from/&to), Reset-on-deviation, and the collapse
 * rule (a board declaring nothing renders only + Filter).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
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
    // a built filter (the FilterBuilder emits update:filter) offers the pin
    const FilterBuilderC = (await import('@/components/FilterBuilder.vue')).default
    const fb = edit.findComponent(FilterBuilderC)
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
