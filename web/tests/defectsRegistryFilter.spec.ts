/**
 * The registry's STRUCTURED filter (openspec fix-defects-surfaces,
 * task 2): the defects context rides the TorFilter BESIDE the search —
 * one ?filter= URL state, the defect feeds narrow server-side, the
 * badges keep their whole-set counts (the owner round law), and the
 * non-defect kinds leave the list under an active filter (the filter
 * speaks the DEFECT grammar — a suggestion or a mute cannot match it;
 * the empty state names the filter honestly).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
const routeQuery: Record<string, string> = {}
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: routeQuery }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import { pickerGroups, contextNoun, type FieldRegistries } from '@/lib/filterContexts'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

const now = Date.now()

function defect(id: string, title: string, state: string): SignatureDefect {
  return {
    id, projectId: 'p1', title, state, category: 'product', createdBy: 'tester',
    createdAt: now - 100_000, updatedAt: now - 10_000, occurrences: 4,
    lastOccurrenceAt: now - 20_000, caseCount: 2,
  } as SignatureDefect
}

const openDefects = [defect('d-new', 'login 500s', 'new'), defect('d-known', 'checkout flake', 'known')]
const closedDefects = [defect('d-fixed', 'old ssl issue', 'fixed')]
const suggestions: SignatureSuggestion[] = [
  { id: 'sug-plain', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
]
const mutes: Mute[] = [
  { id: 'mu-1', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-new' },
]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

/** every /defects fetch this mount made (state, params) */
let defectFetches: { state?: string; params: Record<string, string> }[] = []

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  defectFetches = []
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  apiMock.mockImplementation((path: string, opts?: { params?: Record<string, string> }) => {
    const params = (opts?.params ?? {}) as Record<string, string>
    // the server's queue endpoint answers state=dismissed with the
    // DISMISSED set only (the S3 second feed); answering the full queue
    // here double-counted every suggestion in the unified registry
    if (path.endsWith('/triage/queue'))
      return Promise.resolve(env(params.state === 'dismissed' ? [] : suggestions))
    if (path.endsWith('/defects')) {
      defectFetches.push({ state: params.state, params })
      if (params.state === 'closed') return Promise.resolve(env(closedDefects))
      return Promise.resolve(env(openDefects))
    }
    if (path.endsWith('/mutes')) return Promise.resolve(env(mutes))
    if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
    return Promise.reject(new Error(`unmocked ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountDefects() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

// ── the defects context (lib/filterContexts) ────────────────────────────────

describe('the defects filter context', () => {
  const emptyRegistries: FieldRegistries = { labelKinds: [], propertyKeys: [] }

  it('offers the defect grammar: status, category, test case, test run', () => {
    const groups = pickerGroups('defects', emptyRegistries)
    expect(groups.map((g) => g.label)).toEqual(['Status', 'Category', 'Test case', 'Test run'])
    const keys = groups.flatMap((g) => g.fields.map((f) => f.key))
    expect(keys).toEqual(['status', 'category', 'testcase', 'testrun'])
    expect(contextNoun('defects')).toBe('defects')
  })

  it('the closed vocabularies carry the server registry\u2019s law', () => {
    const groups = pickerGroups('defects', emptyRegistries)
    const status = groups[0]!.fields[0]!
    const category = groups[1]!.fields[0]!
    expect(status.values).toEqual(['new', 'known', 'fixed', 'verified', 'invalid'])
    expect(category.values).toEqual(['product', 'test', 'env', 'known'])
    expect(groups[2]!.fields[0]!.kind).toBe('text')
    expect(groups[3]!.fields[0]!.kind).toBe('text')
  })
})

// ── the lane + the feeds ────────────────────────────────────────────────────

describe('the registry filter beside the search', () => {
  it('the lane renders BOTH bars: the search and the structured filter', async () => {
    const w = await mountDefects()
    const lane = w.findComponent(RegistryLane)
    expect(lane.find('[data-testid="defect-search-input"]').exists()).toBe(true)
    // two TorFilter shells ride the cluster: the text search + the
    // structured defects filter (the RSQL bar's own testid)
    expect(lane.findAllComponents(TorFilter)).toHaveLength(2)
    expect(lane.find('[data-testid="tor-filter-bar"]').exists()).toBe(true)
    w.unmount()
  })

  it('a deep link ?filter= narrows the defect feeds server-side; the badge counts stay whole-set', async () => {
    routeQuery.filter = 'testrun==run-1'
    const w = await mountDefects()
    // the row feeds carry the filter; the whole-set count fetches (limit 1) never do
    const rowFeeds = defectFetches.filter((f) => String(f.params.limit) !== '1')
    expect(rowFeeds.length).toBeGreaterThan(0)
    for (const f of rowFeeds) expect(f.params.filter).toBe('testrun==run-1')
    const countFeeds = defectFetches.filter((f) => String(f.params.limit) === '1')
    expect(countFeeds.length).toBe(2)
    for (const f of countFeeds) expect(f.params.filter).toBeUndefined()
    // the badges keep the whole-set numbers under the filter
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    w.unmount()
  })

  it('under an active filter only defect rows list (the filter speaks the defect grammar)', async () => {
    routeQuery.filter = 'testrun==run-1'
    const w = await mountDefects()
    expect(w.findAll('li[data-defect]').length).toBeGreaterThan(0)
    expect(w.findAll('li[data-suggestion]')).toHaveLength(0)
    expect(w.findAll('li[data-mute]')).toHaveLength(0)
    w.unmount()
  })

  it('without a filter every kind lists (the registry stays unified)', async () => {
    const w = await mountDefects()
    expect(w.findAll('li[data-defect]').length).toBeGreaterThan(0)
    expect(w.findAll('li[data-suggestion]')).toHaveLength(1)
    expect(w.findAll('li[data-mute]')).toHaveLength(1)
    w.unmount()
  })

  it('a filter change from the lane rides the URL (?filter=, replace)', async () => {
    const w = await mountDefects()
    const lane = w.findComponent(RegistryLane)
    lane.vm.$emit('update:filter', 'status==known')
    await flushPromises()
    expect(routerReplace).toHaveBeenCalled()
    const last = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(last.query.filter).toBe('status==known')
    w.unmount()
  })
})
