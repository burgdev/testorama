/**
 * fix-label-leaf-expansion LL-L: the grouped list's leaf fetch speaks the
 * field grammar (quoteKey: P6, P8, P9) so a label level's leaves reach the
 * label membership the server now answers. The API is mocked at the wire the
 * grammar speaks; the engine's side is label_leaf_test.go.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import type { Counts, TestRunGroup, TestRunItem } from '@/api/types'
import { clearFieldRegistries } from '@/lib/filterContexts'
import { quoteKey } from '@/lib/rsql'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  downloadUrl: () => Promise.resolve(),
  storedKey: () => '',
}))

const now = Date.now()
const counts = (passed: number, failed: number): Counts => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0 })
const run = (i: number): TestRunItem => ({
  id: `r${i}`, projectId: 'demo', lifecycle: 'finished', verdict: 'passed', createdAt: now - i * 1000, startedAt: now - i * 1000, resultSeq: 1,
  counters: counts(1, 0),
})

/** the rows a leaf's fetch answers: `total` synthetic runs, paged by the
 *  request's offset/limit (the plain list endpoint's contract) */
function pageRows(total: number, offset: number, limit: number): TestRunItem[] {
  const out: TestRunItem[] = []
  for (let i = offset; i < Math.min(total, offset + limit); i++) out.push(run(i))
  return out
}

/** the world: the groups the aggregate answers per group_by, and the run
 *  count a leaf's filter maps to (by a marker in the composed filter) */
function world(groupsBy: Record<string, TestRunGroup[]>, leafSize: (filter: string) => number) {
  const requests: { params: Record<string, string | number | undefined> }[] = []
  apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
    const p = String(path)
    const params = opts?.params ?? {}
    if (p.includes('/settings/label-kinds') || p.includes('/property-keys')) return { data: [] }
    if (p.includes('/settings/filter-groups') || p.endsWith('/filters') || p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/grouping-presets')) return { data: [] }
    if (p.endsWith('/testruns') && params.group_by) {
      requests.push({ params })
      const groups = groupsBy[String(params.group_by)] ?? []
      return { data: groups, groupBy: String(params.group_by).split(','), page: { total: groups.length } }
    }
    if (p.endsWith('/testruns')) {
      requests.push({ params })
      const total = leafSize(String(params.filter ?? ''))
      const offset = Number(params.offset ?? 0)
      const limit = Number(params.limit ?? 50)
      return { data: pageRows(total, offset, limit), page: { total } }
    }
    return { data: [] }
  })
  return requests
}


let router: Router

async function mountReal(query: Record<string, string>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const { default: TestRunsView } = await import('@/views/TestRunsView.vue')
  router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await router.push({ path: '/projects/demo/testruns', query })
  await router.isReady()
  const wrapper = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
  await flushPromises()
  return wrapper
}

/** an element by its exact data-testid (the keys carry a control character) */
function byTestid(wrapper: ReturnType<typeof mount>, id: string) {
  return wrapper.findAll('[data-testid]').find((e) => e.attributes('data-testid') === id)
}
const rowRequests = (requests: { params: Record<string, string | number | undefined> }[]) =>
  requests.filter((r) => !r.params.group_by)


beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  clearFieldRegistries()
  vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
  window.history.replaceState({}, '', '/')
  apiMock.mockReset()
  window.matchMedia = ((query: string) => ({
    matches: false, media: query, onchange: null, addListener: () => {}, removeListener: () => {}, addEventListener: () => {}, removeEventListener: () => {}, dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

const grp = (key: string, value: string, n: number): TestRunGroup =>
  ({ group: { [key]: value }, testruns: n, counters: counts(n, 0), successRatio: 1 })

describe('quoteKey — the server\'s field-name grammar mirrored', () => {
  it('stays bare inside the grammar', () => {
    for (const k of ['label.env', 'env', 'PLATFORM', '_x', '.x', '*', 'a.b_c9']) expect(quoteKey(k)).toBe(k)
  })
  it('quotes outside it: a hyphen, a leading digit, a space, a quote', () => {
    expect(quoteKey('label.build-number')).toBe("'label.build-number'")
    expect(quoteKey('env.build-os')).toBe("'env.build-os'")
    expect(quoteKey('9lives')).toBe("'9lives'")
    expect(quoteKey('a b')).toBe("'a b'")
    expect(quoteKey("a'b")).toBe("'a\\'b'")
  })
})

describe('P6 — a label level\'s leaves reconcile with their headers', () => {
  const env: TestRunGroup[] = [grp('label.env', 'linux', 3), grp('label.env', 'mac', 2), grp('label.env', '', 5)]
  const sizes = (f: string) => (f.includes("label.env=='linux'") || f.includes('label.env==linux') ? 3 : f.includes('label.env==mac') ? 2 : f.includes("label.env==''") ? 5 : 0)

  it('the valued leaf fetches label.env==linux and shows the header\'s runs', async () => {
    const requests = world({ 'label.env': env }, sizes)
    const w = await mountReal({ group_by: 'label.env' })
    await byTestid(w, 'group-toggle-linux')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe('label.env==linux')
    w.unmount()
  })

  it('the no value leaf fetches the empty literal (never unfiltered)', async () => {
    const requests = world({ 'label.env': env }, sizes)
    const w = await mountReal({ group_by: 'label.env' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe("label.env==''")
    w.unmount()
  })

  it('beside an active filter the composed filter ANDs it', async () => {
    const requests = world({ 'label.env': env }, sizes)
    const w = await mountReal({ group_by: 'label.env', filter: 'verdict==failed' })
    await byTestid(w, 'group-toggle-linux')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe('(verdict==failed);label.env==linux')
    w.unmount()
  })
})

describe('P8 — the key quoted on the wire when outside the grammar', () => {
  it('a hyphenated label kind sends \'label.build-number\'==canary', async () => {
    const requests = world({ 'label.build-number': [grp('label.build-number', 'canary', 1)] }, () => 1)
    const w = await mountReal({ group_by: 'label.build-number' })
    await byTestid(w, 'group-toggle-canary')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe("'label.build-number'==canary")
    w.unmount()
  })

  it('a label.env leaf still sends the bare key, byte for byte', async () => {
    const requests = world({ 'label.env': [grp('label.env', 'linux', 1)] }, () => 1)
    const w = await mountReal({ group_by: 'label.env' })
    await byTestid(w, 'group-toggle-linux')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe('label.env==linux')
    w.unmount()
  })
})

describe('P9 — the no value predicate on a hyphenated property key', () => {
  const QUOTED = "('env.build-os'=='','env.build-os'=isnull=true)"

  it('the head\'s link and the leaf fetch share the quoted wire', async () => {
    const requests = world({ 'env.build-os': [grp('env.build-os', 'linux', 1), grp('env.build-os', '', 4)] }, () => 4)
    const w = await mountReal({ group_by: 'env.build-os' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe(QUOTED)
    await byTestid(w, 'group-narrow-')!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.filter).toBe(QUOTED)
    w.unmount()
  })

  it('an unhyphenated key\'s wire is byte for byte today\'s', async () => {
    const requests = world({ env: [grp('env', 'linux', 1), grp('env', '', 4)] }, () => 4)
    const w = await mountReal({ group_by: 'env' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe("(env=='',env=isnull=true)")
    w.unmount()
  })
})
