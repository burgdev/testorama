/**
 * The Test runs list NESTS ITS GROUPS BY LEVEL (improve-dashboards design
 * 1 and 2, the web-ui-shell delta; pins 11, 12, 19 and 20 of design 8):
 * one collapsible header per level, a leaf's rows fetched with EVERY
 * ancestor predicate, the expand bound of 10 rows and "Show n more" (the
 * walk), the 120 ms hover prefetch and the focus prefetch (one in flight
 * at a time), `top` sent only when the URL carries it, and the header's
 * totals on one line.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import type { Counts, TestRunGroup, TestRunItem } from '@/api/types'
import { clearFieldRegistries } from '@/lib/filterContexts'
import { buildGroupTree, flattenTree, wholeWordCut, EXPAND_PAGE, GROUP_KEY_SEP } from '@/components/runs/testRunGroupedList.model'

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
const SEP = GROUP_KEY_SEP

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

function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}
const groupedVue = src('../src/components/runs/TestRunGroupedList.vue')
function ruleBody(source: string, selector: string): string {
  const esc = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const m = new RegExp(`(^|[{};\\n])[ \\t]*${esc}\\s*(,[^{]*)?\\{([^}]*)\\}`).exec(source)
  return m?.[3] ?? ''
}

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

const FORTY_TWO: TestRunGroup[] = [{ group: { verdict: 'failed' }, testruns: 42, counters: counts(0, 42), successRatio: 0 }]

describe('pin 19 — the list sends top only when the URL carries it; whole truths', () => {
  it('the default URL sends no top; the count line and the group header both read 42', async () => {
    const requests = world({ verdict: FORTY_TWO }, () => 42)
    const w = await mountReal({ group_by: 'verdict' })
    const aggregate = requests.find((r) => r.params.group_by)
    expect(aggregate?.params).not.toHaveProperty('top')
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('42 test runs')
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('in 1 group')
    expect(w.find('.ghead .gcount').text()).toBe('42 test runs')
    w.unmount()
  })

  it('an explicit ?top=10 keeps its meaning (the server tops the counters)', async () => {
    const requests = world({ verdict: [{ group: { verdict: 'failed' }, testruns: 10, counters: counts(0, 10), successRatio: 0 }] }, () => 10)
    const w = await mountReal({ group_by: 'verdict', top: '10' })
    expect(requests.find((r) => r.params.group_by)?.params.top).toBe('10')
    expect(w.find('.ghead .gcount').text()).toBe('10 test runs')
    w.unmount()
  })
})

describe('pin 12 — an expanded group renders 10 rows and "Show n more"; the press reveals loaded rows first, then walks', () => {
  it('a 42-run group: 10 rows, "Show 32 more", then 20, 30, 42 — never a second request while rows are loaded', async () => {
    const requests = world({ verdict: FORTY_TWO }, () => 42)
    const w = await mountReal({ group_by: 'verdict' })
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await flushPromises()
    expect(w.findAll('tbody tr.grow')).toHaveLength(EXPAND_PAGE)
    const more = w.find('[data-testid="group-more-failed"]')
    expect(more.text()).toContain(`Show ${42 - EXPAND_PAGE} more`)
    expect(more.text()).toContain(`${EXPAND_PAGE} of 42`)
    const before = rowRequests(requests).length
    await more.get('button').trigger('click')
    await flushPromises()
    expect(w.findAll('tbody tr.grow')).toHaveLength(20)
    expect(w.find('[data-testid="group-more-failed"]').text()).toContain('Show 22 more')
    for (let i = 0; i < 2; i++) {
      await w.find('[data-testid="group-more-failed"] button').trigger('click')
      await flushPromises()
    }
    expect(w.findAll('tbody tr.grow')).toHaveLength(40)
    await w.find('[data-testid="group-more-failed"] button').trigger('click')
    await flushPromises()
    expect(w.findAll('tbody tr.grow')).toHaveLength(42) // the last two of the loaded 42
    expect(w.find('[data-testid="group-more-failed"]').exists()).toBe(false)
    expect(rowRequests(requests).length).toBe(before) // revealed, never refetched
    w.unmount()
  })

  it('past the loaded page the press WALKS: the next request carries the offset, and a walk that ends short hides the control', async () => {
    const requests = world({ verdict: [{ group: { verdict: 'failed' }, testruns: 120, counters: counts(0, 120), successRatio: 0 }] }, () => 120)
    const w = await mountReal({ group_by: 'verdict' })
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await flushPromises()
    for (let i = 0; i < 4; i++) {
      await w.find('[data-testid="group-more-failed"] button').trigger('click')
      await flushPromises()
    }
    expect(w.findAll('tbody tr.grow')).toHaveLength(50) // the first page (EXPAND_PAGE × 5), all shown
    await w.find('[data-testid="group-more-failed"] button').trigger('click')
    await flushPromises()
    const walk = rowRequests(requests).at(-1)!
    expect(walk.params.offset).toBe(50)
    expect(w.findAll('tbody tr.grow')).toHaveLength(60)
    w.unmount()
  })
})

describe('pin 11 — the list nests by level; a leaf’s fetch composes EVERY ancestor predicate', () => {
  const groups: TestRunGroup[] = [
    { group: { verdict: 'failed', lifecycle: 'finished' }, testruns: 3, counters: counts(0, 3), successRatio: 0 },
    { group: { verdict: 'failed', lifecycle: 'live' }, testruns: 2, counters: counts(0, 2), successRatio: 0 },
    { group: { verdict: 'passed', lifecycle: 'finished' }, testruns: 4, counters: counts(4, 0), successRatio: 1 },
  ]

  it('one collapsible header per level: the band whole, its leaves beneath once it opens, each indented one space-4 step', async () => {
    const requests = world({ 'verdict,lifecycle': groups }, () => 3)
    const w = await mountReal({ group_by: 'verdict,lifecycle' })
    const bands = w.findAll('.ghead[data-level="1"]')
    expect(bands.map((b) => b.find('.gval').text())).toEqual(['failed', 'passed'])
    // the band carries the WHOLE sums of its leaves (3 + 2 failed) and their rate
    expect(bands[0]!.find('.gcount').text()).toBe('5 test runs')
    expect(bands[0]!.find('[data-testid="group-rate"]').text()).toBe('0%')
    expect(w.findAll('.ghead[data-level="2"]')).toHaveLength(0)
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await flushPromises()
    const leaves = w.findAll('.ghead[data-level="2"]')
    expect(leaves.map((l) => l.find('.gval').text())).toEqual(['finished', 'live'])
    const indent = leaves[0]!.find('.gid').attributes('style') ?? ''
    expect(indent).toContain(`1 * var(--tor-space-4)`)
    // opening a leaf fetches with BOTH predicates
    await byTestid(w, `group-toggle-failed${SEP}finished`)!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe('verdict==failed;lifecycle==finished')
    w.unmount()
  })

  it('with an active filter the leaf’s fetch is (active);(level 1;level 2) — level 1 never dropped', async () => {
    const requests = world({ 'verdict,lifecycle': groups }, () => 3)
    const w = await mountReal({ group_by: 'verdict,lifecycle', filter: 'branch==main' })
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await byTestid(w, `group-toggle-failed${SEP}live`)!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe('(branch==main);(verdict==failed;lifecycle==live)')
    w.unmount()
  })

  it('the tree model: first-appearance order, whole sums, leaves at the deepest level', () => {
    const tree = buildGroupTree(groups, ['verdict', 'lifecycle'])
    expect(tree.map((n) => n.value)).toEqual(['failed', 'passed'])
    expect(tree[0]!.children.map((n) => n.value)).toEqual(['finished', 'live'])
    expect(tree[0]!.testruns).toBe(5)
    expect(tree[0]!.counters.total).toBe(5)
    expect(tree[0]!.leaf).toBeNull()
    expect(tree[0]!.children[1]!.leaf?.testruns).toBe(2)
    expect(flattenTree(tree).map((n) => n.key)).toEqual(['failed', `failed${SEP}finished`, `failed${SEP}live`, 'passed', `passed${SEP}finished`])
  })

  it('latest per group is offered at every level count and applies at the leaf', async () => {
    const requests = world({ 'verdict,lifecycle': groups }, () => 3)
    const w = await mountReal({ group_by: 'verdict,lifecycle', latest_per_group: '1' })
    expect(w.find('header.tor-page-header [data-testid="latest-per-group"]').exists()).toBe(true)
    const latest = rowRequests(requests).filter((r) => r.params.limit === 1)
    expect(latest.map((r) => r.params.filter)).toEqual(['verdict==failed;lifecycle==finished', 'verdict==failed;lifecycle==live', 'verdict==passed;lifecycle==finished'])
    w.unmount()
  })
})

describe('the toggles name the rows they show (fix-a11y-leftovers P2: aria-controls, the registry\'s form, the key id-safe)', () => {
  const platform: TestRunGroup[] = [
    { group: { PLATFORM: 'linux' }, testruns: 3, counters: counts(3, 0), successRatio: 1 },
    { group: { PLATFORM: 'mac' }, testruns: 2, counters: counts(2, 0), successRatio: 1 },
  ]
  const nested: TestRunGroup[] = [
    { group: { PLATFORM: 'linux', BRANCH: 'release 1.0' }, testruns: 3, counters: counts(3, 0), successRatio: 1 },
    { group: { PLATFORM: 'linux', BRANCH: 'main' }, testruns: 2, counters: counts(2, 0), successRatio: 1 },
  ]
  const compactStub = () => {
    window.matchMedia = ((query: string) => ({
      matches: query === '(max-width: 640px)', media: query, onchange: null, addListener: () => {}, removeListener: () => {}, addEventListener: () => {}, removeEventListener: () => {}, dispatchEvent: () => false,
    })) as unknown as typeof window.matchMedia
  }
  /** every whitespace token of the toggle's aria-controls resolves to a
   *  rendered row carrying a run of that group; the tokens ARE the rows */
  function expectTokens(toggle: { attributes: (n: string) => string | undefined }, rowIds: string[], tag = 'TR') {
    const raw = toggle.attributes('aria-controls')
    expect(raw, 'aria-controls is present (never empty)').toBeTruthy()
    const tokens = raw!.split(/\s+/)
    expect(tokens).toEqual(rowIds)
    for (const t of tokens) {
      const el = document.getElementById(t)
      expect(el, `the id ${t} resolves to a rendered row`).not.toBeNull()
      expect(el!.tagName, `the id is on the tier's row element`).toBe(tag)
      expect(el!.classList.contains('grow'), 'a run row').toBe(true)
    }
  }

  for (const tier of ['wide', 'compact'] as const) {
    it(`${tier}: an open leaf lists its rendered rows' ids; the closed head lists none`, async () => {
      if (tier === 'compact') compactStub()
      world({ PLATFORM: platform }, (f) => (f.includes('linux') ? 3 : 2))
      const w = await mountReal({ group_by: 'PLATFORM' })
      const linux = byTestid(w, 'group-toggle-linux')!
      expect(linux.attributes('aria-controls'), 'closed: none').toBeUndefined()
      await linux.trigger('click')
      await flushPromises()
      expectTokens(byTestid(w, 'group-toggle-linux')!, ['r0', 'r1', 'r2'].map((r) => `grows-linux-${r}`), tier === 'wide' ? 'TR' : 'LI')
      // the other head stays closed and lists nothing
      expect(byTestid(w, 'group-toggle-mac')!.attributes('aria-controls')).toBeUndefined()
      // collapsing again: the rows stay loaded in the cache, the head lists none
      await byTestid(w, 'group-toggle-linux')!.trigger('click')
      await flushPromises()
      expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-expanded')).toBe('false')
      expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-controls'), 'collapsed with rows cached: none').toBeUndefined()
      w.unmount()
    })

    it(`${tier}: a space-bearing key is ONE token (percent-encoded), the band head lists nothing, the leaf lists its rows`, async () => {
      if (tier === 'compact') compactStub()
      world({ 'PLATFORM,BRANCH': nested }, (f) => (f.includes('release') ? 3 : 2))
      const w = await mountReal({ group_by: 'PLATFORM,BRANCH' })
      await byTestid(w, 'group-toggle-linux')!.trigger('click')
      await flushPromises()
      // the OPEN band head carries none (no leaf)
      expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-expanded')).toBe('true')
      expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-controls')).toBeUndefined()
      await byTestid(w, `group-toggle-linux${SEP}release 1.0`)!.trigger('click')
      await flushPromises()
      const key = `linux${SEP}release 1.0`
      const ids = ['r0', 'r1', 'r2'].map((r) => `grows-${encodeURIComponent(key)}-${r}`)
      expectTokens(byTestid(w, `group-toggle-${key}`)!, ids, tier === 'wide' ? 'TR' : 'LI')
      w.unmount()
    })
  }

  it('the reserved no value key stays verbatim (grows--<run id>)', async () => {
    world({ PLATFORM: [{ group: { PLATFORM: '' }, testruns: 2, counters: counts(2, 0), successRatio: 1 }] }, () => 2)
    const w = await mountReal({ group_by: 'PLATFORM' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expectTokens(byTestid(w, 'group-toggle-')!, ['grows--r0', 'grows--r1'])
    w.unmount()
  })

  it('an answered-empty head carries none (never aria-controls="")', async () => {
    world({ PLATFORM: platform }, () => 0)
    const w = await mountReal({ group_by: 'PLATFORM' })
    await byTestid(w, 'group-toggle-linux')!.trigger('click')
    await flushPromises()
    expect(w.text()).toContain('no test runs match in this group')
    expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-expanded')).toBe('true')
    expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-controls')).toBeUndefined()
    w.unmount()
  })

  it('a not-yet-answered open head carries none', async () => {
    world({ PLATFORM: platform }, () => 3)
    const impl = apiMock.getMockImplementation()!
    let release: () => void = () => {}
    const gate = new Promise<void>((r) => (release = r))
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const res = await impl(path, opts)
      if (String(path).endsWith('/testruns') && !opts?.params?.group_by) await gate
      return res
    })
    const w = await mountReal({ group_by: 'PLATFORM' })
    await byTestid(w, 'group-toggle-linux')!.trigger('click')
    await flushPromises()
    expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-expanded')).toBe('true')
    expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-controls')).toBeUndefined()
    release()
    await flushPromises()
    expect(byTestid(w, 'group-toggle-linux')!.attributes('aria-controls')).toBeTruthy()
    w.unmount()
  })
})

describe('the prefetch: 120 ms of dwell on a collapsed leaf, at once on focus, one in flight at a time', () => {
  it('119 ms starts nothing, 120 ms starts the fetch; the expand finds the rows on screen and refetches in place', async () => {
    vi.useFakeTimers()
    const requests = world({ verdict: FORTY_TWO }, () => 42)
    const w = await mountReal({ group_by: 'verdict' })
    const head = w.find('tr.ghead')
    await head.trigger('pointerenter')
    await vi.advanceTimersByTimeAsync(119)
    expect(rowRequests(requests)).toHaveLength(0)
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(rowRequests(requests)).toHaveLength(1)
    expect(rowRequests(requests)[0]!.params.filter).toBe('verdict==failed')
    // the expand: the prefetched rows are already there (10 render at
    // once), and the expand refetches in place (blocker #2: a cached set
    // is never trusted as fresh)
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests)).toHaveLength(2)
    expect(w.findAll('tbody tr.grow')).toHaveLength(10)
    w.unmount()
  })

  it('a pointer sweep across the headers starts at most one request; focus starts it at once', async () => {
    vi.useFakeTimers()
    const five: TestRunGroup[] = ['a', 'b', 'c', 'd', 'e'].map((v) => ({ group: { verdict: v }, testruns: 1, counters: counts(0, 1), successRatio: 0 }))
    const requests = world({ verdict: five }, () => 1)
    const w = await mountReal({ group_by: 'verdict' })
    const heads = w.findAll('tr.ghead')
    for (const h of heads) {
      await h.trigger('pointerenter')
      await h.trigger('pointerleave')
    }
    await vi.advanceTimersByTimeAsync(500)
    expect(rowRequests(requests).length).toBeLessThanOrEqual(1)
    expect(rowRequests(requests)).toHaveLength(0) // every leave cancelled its dwell
    await heads[2]!.find('.ghead-toggle').trigger('focusin')
    await flushPromises()
    expect(rowRequests(requests)).toHaveLength(1)
    expect(rowRequests(requests)[0]!.params.filter).toBe('verdict==c')
    w.unmount()
  })

  it('one prefetch in flight at a time: a second header waits for the first to land', async () => {
    vi.useFakeTimers()
    let release: () => void = () => {}
    const gate = new Promise<void>((r) => (release = r))
    const base = world({ verdict: ['a', 'b'].map((v) => ({ group: { verdict: v }, testruns: 1, counters: counts(0, 1), successRatio: 0 })) }, () => 1)
    const impl = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const res = await impl(path, opts)
      if (String(path).endsWith('/testruns') && !opts?.params?.group_by) await gate
      return res
    })
    const w = await mountReal({ group_by: 'verdict' })
    const heads = w.findAll('tr.ghead')
    await heads[0]!.trigger('pointerenter')
    await vi.advanceTimersByTimeAsync(121)
    expect(rowRequests(base)).toHaveLength(1) // in flight (held by the gate)
    await heads[0]!.trigger('pointerleave')
    await heads[1]!.trigger('pointerenter')
    await vi.advanceTimersByTimeAsync(121)
    await flushPromises()
    expect(rowRequests(base)).toHaveLength(1) // the second waited
    release()
    await flushPromises()
    await heads[1]!.trigger('pointerleave')
    await heads[1]!.trigger('pointerenter')
    await vi.advanceTimersByTimeAsync(121)
    await flushPromises()
    expect(rowRequests(base)).toHaveLength(2)
    expect(rowRequests(base)[1]!.params.filter).toBe('verdict==b')
    w.unmount()
  })
})

describe('found by eyes on the evidence sheets', () => {
  it('the top-N note counts LEAF groups against the page total: whole groups show none, a topped page shows it', async () => {
    const groups = [
      { group: { verdict: 'failed', lifecycle: 'finished' }, testruns: 3, counters: counts(0, 3), successRatio: 0 },
      { group: { verdict: 'failed', lifecycle: 'live' }, testruns: 2, counters: counts(0, 2), successRatio: 0 },
      { group: { verdict: 'passed', lifecycle: 'finished' }, testruns: 4, counters: counts(4, 0), successRatio: 1 },
    ]
    world({ 'verdict,lifecycle': groups }, () => 3)
    const w = await mountReal({ group_by: 'verdict,lifecycle' })
    expect(w.find('.topnote').exists()).toBe(false) // 3 leaves of 3 groups: whole, no note
    w.unmount()
    // a topped page: the server answers fewer leaf groups than the page's
    // group total (the aggregate's page.total says 3; one leaf is shown)
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const params = opts?.params ?? {}
      if (String(path).endsWith('/testruns') && params.group_by) return { data: groups.slice(0, 1), groupBy: ['verdict', 'lifecycle'], page: { total: 3 } }
      if (String(path).endsWith('/testruns')) return { data: pageRows(3, 0, 50), page: { total: 3 } }
      return { data: [] }
    })
    const topped = await mountReal({ group_by: 'verdict,lifecycle', top: '1' })
    expect(topped.find('.topnote').text()).toContain('Showing the top 1 of 3 groups')
    topped.unmount()
  })

  it('the grouping row always renders: the empty-chips rule hides only the hairline, never the quick row', async () => {
    const view = src('../src/views/TestRunsView.vue')
    // the :deep(...) inner selector may itself hold parens (:has(> .tqc:empty))
    const rules = [...view.matchAll(/\.testruns > \.tor-filter-bar > :deep\(((?:[^()]|\([^()]*\))*)\)([^{]*)\{([^}]*)\}/g)]
    expect(rules.length).toBeGreaterThan(0)
    for (const [, inner, suffix, body] of rules) {
      // a rule keyed on the empty chips root may hide the hairline alone
      if (inner!.includes('.tqc:empty')) {
        expect(suffix!.trim()).toBe('> .quick-sep')
        expect(body).toContain('display: none')
      } else {
        expect(body).not.toContain('display: none')
      }
    }
  })
})

describe('pin 20 — the header’s totals on one line; the RUN TOTALS column sizes to the pills', () => {
  it('a header’s pills never wrap (1024 and up), and no max-width caps them', () => {
    const rule = ruleBody(groupedVue, '.gtotals :deep(.counters)')
    expect(rule).toContain('flex-wrap: nowrap')
    expect(rule).not.toContain('max-width: 320px')
    expect(rule).not.toMatch(/max-width:\s*\d/)
    expect(ruleBody(groupedVue, '.gtotals')).toContain('white-space: nowrap')
  })
})

describe('the label’s whole-word cut', () => {
  it('cuts after the last whole word that fits; a lone long word cuts hard; short text stays', () => {
    expect(wholeWordCut('short label', 48)).toBe('short label')
    const words = 'Synthetic scale fixture results for the nightly battery of the platform team'
    expect(wholeWordCut(words, 24)).toBe('Synthetic scale fixture…')
    expect(wholeWordCut('a'.repeat(60), 24)).toBe(`${'a'.repeat(24)}…`)
    // the boundary at 15 is past half the budget (10): the cut lands there
    expect(wholeWordCut('abcdefghijklmno pqrstuvwxyz', 20)).toBe('abcdefghijklmno…')
    // a boundary in the first half only is too far back: a hard cut
    expect(wholeWordCut('ab cd efghijklmnopqrstuvwxyz', 20)).toBe('ab cd efghijklmnopqr…')
  })

  it('a long group label renders cut at a word, the full label in its title; a row’s long title likewise', async () => {
    const label = 'the very long synthetic scale fixture label that goes on and on and on'
    const requests = world({ branch: [{ group: { branch: label }, testruns: 1, counters: counts(1, 0), successRatio: 1 }] }, () => 1)
    const w = await mountReal({ group_by: 'branch' })
    const val = w.find('.ghead .gval')
    expect(val.text().endsWith('…')).toBe(true)
    expect(val.text()).toContain(' ')
    expect(val.attributes('title')).toBe(label)
    expect(requests.length).toBeGreaterThan(0)
    w.unmount()
  })
})

// add-no-value-groups: the no value group rides the engine's order and the
// reserved key (the empty string) — the head reads "no value", the key stays
// raw on data-group and the test ids, the group stays LAST at every level.
describe('the no value group — the reserved key, last at every level', () => {
  const platform: TestRunGroup[] = [
    { group: { PLATFORM: 'linux' }, testruns: 2, counters: counts(2, 0), successRatio: 1 },
    { group: { PLATFORM: 'mac' }, testruns: 1, counters: counts(1, 0), successRatio: 1 },
    { group: { PLATFORM: '' }, testruns: 4, counters: counts(4, 0), successRatio: 1 },
  ]
  const levels: TestRunGroup[] = [
    { group: { PLATFORM: 'linux', verdict: 'passed' }, testruns: 2, counters: counts(2, 0), successRatio: 1 },
    { group: { PLATFORM: 'linux', verdict: '' }, testruns: 5, counters: counts(5, 0), successRatio: 1 },
    { group: { PLATFORM: '', verdict: 'passed' }, testruns: 4, counters: counts(4, 0), successRatio: 1 },
  ]

  it('the head reads "no value", sits last whatever its count, and the key stays raw', async () => {
    world({ PLATFORM: platform }, () => 4)
    const w = await mountReal({ group_by: 'PLATFORM' })
    const heads = w.findAll('.ghead[data-level="1"]')
    expect(heads.map((h) => h.find('.gval').text())).toEqual(['linux', 'mac', 'no value'])
    expect(heads.map((h) => h.attributes('data-group'))).toEqual(['linux', 'mac', ''])
    w.unmount()
  })

  it('under levels the no value leaf is the last child of its band, and its band is last', () => {
    const tree = buildGroupTree(levels, ['PLATFORM', 'verdict'])
    expect(tree.map((n) => n.value)).toEqual(['linux', ''])
    expect(tree[0]!.children.map((n) => n.value)).toEqual(['passed', ''])
    expect(tree[0]!.testruns).toBe(7)
  })

  // ── NVG-L: the head's muted mark, its link on property levels, the leaf fetch ──
  const ONLY = '(PLATFORM==\'\',PLATFORM=isnull=true)'

  it('P12 the no value head wears the muted mark, a valued head does not (wide and compact)', async () => {
    world({ PLATFORM: platform }, () => 4)
    const w = await mountReal({ group_by: 'PLATFORM' })
    const vals = w.findAll('.ghead[data-level="1"] .gval')
    expect(vals.map((v) => v.classes().includes('novalue'))).toEqual([false, false, true])
    w.unmount()
  })

  it('P13 a property level\'s no value head carries the link; applying it narrows the filter to the OR', async () => {
    world({ PLATFORM: platform }, () => 4)
    const w = await mountReal({ group_by: 'PLATFORM' })
    expect(w.findAll('.gnarrow')).toHaveLength(1) // the valued heads carry none
    await byTestid(w, 'group-narrow-')!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.filter).toBe(ONLY)
    w.unmount()
  })

  it('P13 a label level\'s head carries no link, and the column level\'s neither', async () => {
    world({ 'label.env': [{ group: { 'label.env': 'prod' }, testruns: 1, counters: counts(1, 0), successRatio: 1 }, { group: { 'label.env': '' }, testruns: 2, counters: counts(2, 0), successRatio: 1 }], external_ref: [{ group: { external_ref: '' }, testruns: 2, counters: counts(2, 0), successRatio: 1 }] }, () => 2)
    for (const gb of ['label.env', 'external_ref']) {
      const w = await mountReal({ group_by: gb })
      expect(w.findAll('.gnarrow')).toHaveLength(0)
      expect(w.find('.gval.novalue').exists()).toBe(true) // still muted and last
      w.unmount()
    }
  })

  it('P14 expanding a property no value group fetches the OR predicate (the header\'s 4)', async () => {
    const requests = world({ PLATFORM: platform }, () => 4)
    const w = await mountReal({ group_by: 'PLATFORM' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe(ONLY)
    w.unmount()
  })

  it('P14 the OR joins the other levels\' compares under the AND', async () => {
    const requests = world({ 'verdict,PLATFORM': [{ group: { verdict: 'passed', PLATFORM: '' }, testruns: 3, counters: counts(3, 0), successRatio: 1 }] }, () => 3)
    const w = await mountReal({ group_by: 'verdict,PLATFORM' })
    await byTestid(w, 'group-toggle-passed')!.trigger('click')
    await byTestid(w, `group-toggle-passed${SEP}`)!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe(`verdict==passed;${ONLY}`)
    w.unmount()
  })

  it('P14 expanding a label no value group fetches the empty literal (fix-label-leaf-expansion)', async () => {
    const requests = world({ 'label.env': [{ group: { 'label.env': '' }, testruns: 2, counters: counts(2, 0), successRatio: 1 }] }, () => 2)
    const w = await mountReal({ group_by: 'label.env' })
    await byTestid(w, 'group-toggle-')!.trigger('click')
    await flushPromises()
    expect(rowRequests(requests).at(-1)?.params.filter).toBe("label.env==''")
    w.unmount()
  })
})

describe('pin 29 — a verdict level’s group head wears the status anatomy at both sites (improve-dashboards-2 R6.4)', () => {
  const groups: TestRunGroup[] = [
    { group: { verdict: 'failed', lifecycle: 'finished' }, testruns: 3, counters: counts(0, 3), successRatio: 0 },
    { group: { verdict: 'no-results', lifecycle: 'live' }, testruns: 1, counters: counts(0, 0), successRatio: 0 },
  ]

  it('wide: the .gid cell prints TorStatusLabel (the dot and the lowercase word), the title keeps the word, the KEY stays raw; a lifecycle level keeps its mono value', async () => {
    world({ 'verdict,lifecycle': groups }, () => 2)
    const w = await mountReal({ group_by: 'verdict,lifecycle' })
    const bands = w.findAll('.ghead[data-level="1"]')
    expect(bands).toHaveLength(2)
    const failed = bands[0]!.find('.gid .gval')
    expect(failed.classes()).toContain('tor-status-label')
    expect(failed.attributes('data-status')).toBe('failed')
    expect(failed.find('.tor-status-dot').exists()).toBe(true)
    expect(failed.text()).toBe('failed')
    const none = bands[1]!.find('.gid .gval')
    expect(none.attributes('data-status')).toBe('no-results')
    expect(none.text()).toBe('no results') // the palette's word, never the raw key
    expect(none.attributes('title')).toBe('no results')
    expect(bands[1]!.attributes('data-group')).toBe('no-results')
    await byTestid(w, 'group-toggle-failed')!.trigger('click')
    await flushPromises()
    const leaf = w.find('.ghead[data-level="2"] .gid .gval')
    expect(leaf.classes()).toContain('tor-mono') // a lifecycle value is plain text: a dot would lie
    expect(leaf.classes()).not.toContain('tor-status-label')
    expect(leaf.find('.tor-status-dot').exists()).toBe(false)
    expect(leaf.text()).toBe('finished')
    w.unmount()
  })

  it('compact: the row’s title slot prints the same anatomy', async () => {
    const mql = (matches: boolean) => ({ matches, addEventListener: () => {}, removeEventListener: () => {} })
    vi.stubGlobal('matchMedia', vi.fn((query: string) => (query.includes('max-width: 640px)') ? mql(false) : mql(true))))
    world({ 'verdict,lifecycle': groups }, () => 2)
    const w = await mountReal({ group_by: 'verdict,lifecycle' })
    const heads = w.findAll('li.ghead-li')
    expect(heads).toHaveLength(2)
    const failed = heads[0]!.find('.gval')
    expect(failed.classes()).toContain('tor-status-label')
    expect(failed.attributes('data-status')).toBe('failed')
    expect(failed.find('.tor-status-dot').exists()).toBe(true)
    expect(failed.text()).toBe('failed')
    expect(heads[1]!.find('.gval').text()).toBe('no results')
    w.unmount()
  })

  it('the status ink is the label’s own: the plain value’s primary ink is scoped off the status variant (a rule that painted both would flatten the hue); the no value group stays muted (both intents)', () => {
    expect(ruleBody(groupedVue, '.gval:not(.gval-status):not(.novalue)')).toContain('color: var(--color-text-primary)')
    expect(ruleBody(groupedVue, '.gval.novalue')).toContain('color: var(--color-text-muted)')
    expect(ruleBody(groupedVue, '.gval')).not.toContain('color:')
    expect(ruleBody(groupedVue, '.ghead-li .gval')).not.toContain('color:')
  })
})

// ── THE HOVER GUARD (openspec fix-phone-tier-report-and-picker-defects, item 6
//    / design 6; fix-touch-hover-stick) ─────────────────────────────────────
//
// THE FINDING (measured on the tip, cont/item6-touch-hover): at 390 and 820
// touch, both themes, a real tap on a group head's toggle painted the hover
// fill (`--color-control-bg-hover`) and it STUCK until a tap elsewhere (23 of
// 24 fresh contexts). THE RULING: the head controls' two hover rules gain the
// `@media (hover: hover)` guard (the markdown editor's landed class); the
// desktop's paint is unchanged (the query matches wherever a pointer can
// hover); the two BASE rules stay outside it (the controls keep their resting
// shape on every device); the row's hover rules stay (a tapped row navigates).
// jsdom paints no `:hover` and reads no media query: this cell reads the
// SOURCE through a brace walk in the house reader's shape (a media wall is one
// top-level block with its rules inlined in its body); the journey
// (ds-runs-narrow.e2e.ts) reads the paint.
describe('the group head\'s hover rules ride (hover: hover): a tap keeps the resting paint, the desktop\'s hover unchanged (a source cell)', () => {
  /** the style blocks' top-level blocks, media walls apart from base rules (the house reader's shape) */
  function walk(css: string): { walls: { selector: string; rules: { selector: string; body: string }[] }[]; base: { selector: string; body: string }[] } {
    const walls: { selector: string; rules: { selector: string; body: string }[] }[] = []
    const base: { selector: string; body: string }[] = []
    const text = css.replace(/\/\*[\s\S]*?\*\//g, '')
    const flat = (t: string): { selector: string; body: string }[] => {
      const out: { selector: string; body: string }[] = []
      let i = 0
      while (i < t.length) {
        const open = t.indexOf('{', i)
        if (open === -1) break
        const selector = t.slice(i, open).trim()
        let depth = 1
        let j = open + 1
        while (j < t.length && depth > 0) {
          if (t[j] === '{') depth++
          else if (t[j] === '}') depth--
          j++
        }
        const body = t.slice(open + 1, j - 1)
        if (selector.startsWith('@')) out.push(...flat(body))
        else out.push({ selector, body })
        i = j
      }
      return out
    }
    let i = 0
    while (i < text.length) {
      const open = text.indexOf('{', i)
      if (open === -1) break
      const selector = text.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < text.length && depth > 0) {
        if (text[j] === '{') depth++
        else if (text[j] === '}') depth--
        j++
      }
      const body = text.slice(open + 1, j - 1)
      if (selector.startsWith('@media')) walls.push({ selector, rules: flat(body) })
      else base.push({ selector, body })
      i = j
    }
    return { walls, base }
  }
  const css = [...groupedVue.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!).join('\n')
  const { walls, base } = walk(css)
  const hoverWalls = walls.filter((w) => /@media\s*\(hover:\s*hover\)/.test(w.selector))
  const hoverRules = hoverWalls.flatMap((w) => w.rules)

  it('the two head controls\' hover rules stand INSIDE a (hover: hover) media block (one wall or two), each carrying the hover fill', () => {
    expect(hoverWalls.length, 'the (hover: hover) guard exists').toBeGreaterThan(0)
    const inside = hoverRules.map((r) => r.selector).sort()
    expect(inside).toEqual(['.ghead-toggle:hover', '.gnarrow:hover'])
    for (const r of hoverRules) {
      expect(r.body, `${r.selector} keeps its paint`).toContain('background: var(--color-control-bg-hover)')
      expect(r.body).toContain('color: var(--color-text-primary)')
    }
  })

  it('the two BASE rules and the row\'s hover rules stand OUTSIDE the guard (the controls keep their resting shape on a touch device; a tapped row navigates)', () => {
    const outside = base.map((r) => r.selector)
    for (const sel of ['.ghead-toggle', '.gnarrow', '.grow:hover', '.grow .ref:hover']) {
      expect(outside, `${sel} is a base rule, outside the hover guard`).toContain(sel)
    }
    expect(base.find((r) => r.selector === '.ghead-toggle')?.body).toContain('width: 26px')
    expect(base.find((r) => r.selector === '.gnarrow')?.body).toContain('text-decoration: underline')
    // the coarse floor keeps its own wall, another query, untouched
    const coarse = walls.find((w) => /@media\s*\(pointer:\s*coarse\)/.test(w.selector))
    expect(coarse?.rules.map((r) => r.selector.replace(/\s+/g, ' '))).toEqual(['.ghead-toggle, .gnarrow'])
    // and the guard wraps the hover rules alone: every base rule of the head controls stays a rule at rest
    expect(base.filter((r) => ['.ghead-toggle', '.gnarrow'].includes(r.selector)).length).toBe(2)
  })
})

