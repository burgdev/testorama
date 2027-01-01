/**
 * The defects routes + the URL law (openspec add-defect-view-refactoring
 * §2.2, slice S1) against the REAL route table (memory history, the
 * same routes array the app installs):
 *
 *   /projects/:project/defects              the shell (name 'defects')
 *   /projects/:project/defects/:defectId    the SAME shell, detail filled
 *                                           (name 'defect-detail')
 *   /projects/:project/defects/:defectId/compare   D4's grouped compare
 *                                           (the S1 placeholder is gone;
 *                                           the real view renders, query
 *                                           and hash preserved)
 *
 * The URL law (useDefectsRoute): opening a defect from the registry
 * PUSHES (Back closes the detail); tab/lifecycle/filter changes REPLACE
 * (Back skips them, never history spam); nav keeps the Defects section
 * lit on the detail routes.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { defineComponent, nextTick } from 'vue'
const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<object>()), api: (...a: unknown[]) => apiMock(...a) }))

// real vue-router (createRouter/createMemoryHistory pass through; the
// shell's useDefectsRoute reads the actual instance via the plugin)
const { routes } = await import('@/router/routes')
const { ApiError } = await import('@/api/client')
// WARM the lazy route components up front: the first navigation awaits
// the dynamic import (a real module transform, not a microtask)
// fix-compare-unified: the defect compare surface is the unified shell now
await Promise.all([import('@/views/DefectsView.vue'), import('@/views/CompareModeView.vue')])
const { sectionRouteOf } = await import('@/lib/nav')
import type { Defect, Mute, TriageSuggestion } from '@/api/types'

const now = Date.now()

const suggestions: TriageSuggestion[] = [
  {
    id: 'sug-1',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-1',
    resultId: 'res-1',
    category: 'assert',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: 'expected 200, got 500',
    occurrences: 3,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 60_000,
  },
  // a scope suggestion: its candidate is OPEN by the matcher's own
  // state filter, so Open+Queue composes non-empty (the chip law)
  {
    id: 'sug-scope',
    projectId: 'p1',
    kind: 'scope',
    defectId: 'd1',
    caseId: 'case-7',
    resultId: 'res-7',
    category: 'infra',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: 'conn refused',
    occurrences: 2,
    firstSeenAt: now - 3600_000,
    lastSeenAt: now - 50_000,
  },
]

function defect(id: string, title: string, state: string): Defect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
  }
}

const openDefects = [defect('d1', 'login 500s', 'new'), defect('d2', 'checkout flake', 'known')]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

function detailBody(d: Defect) {
  return {
    data: {
      defect: d,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [
        { resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 },
      ],
    },
  }
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env([] as Defect[]))
      return Promise.resolve(env(openDefects))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[]))
    if (path.includes('/testcases/') && path.endsWith('/results')) return Promise.resolve(env([]))
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
      const d = openDefects.find((x) => x.id === path.split('/').pop())!
      return Promise.resolve(detailBody(d))
    }
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
})

/** boot the real router at `at` with the router-view harness (the App.vue
 *  pattern — the route record's component renders at depth 0) */
async function boot(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  const harness = defineComponent({ template: '<router-view />' })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await nextTick()
  await flushPromises()
  return { router, w }
}

describe('the defects routes (§2.2, S1)', () => {
  it('a deep link to defect-detail mounts the SAME shell with the detail filled', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects/d1')
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(router.currentRoute.value.params).toMatchObject({ project: 'p1', defectId: 'd1' })
    // the registry lane AND the filled detail pane render together
    expect(w.find('[data-testid="defect-list"]').exists()).toBe(true)
    const detail = w.find('[data-testid="defect-view"]')
    expect(detail.exists()).toBe(true)
    expect(detail.text()).toContain('login 500s')
    w.unmount()
  })

  it('opening a defect from the registry PUSHES: Back returns to the bare registry AND CLOSES the detail pane (review fix)', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects')
    await w.find('[data-defect="d2"] .dopen').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects/d2')
    // the pane is open
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(true)
    // the push carried no stray keys (the queue-tab key would have
    // leaked had the URL law not dropped it on open)
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    router.back()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects')
    // the pane CLOSED (review fix): the selection cleared and the
    // right pane shows the OVERVIEW (R2/D1, the owner ruling — the
    // empty state the monolith rendered is gone; the URL is the truth)
    expect(w.find('[data-testid="defects-overview"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(false)
    w.unmount()
  })

  it('switching defects INSIDE the detail REPLACES (Back from d2 lands on the registry, not d1)', async () => {
    // entry1 = the registry (explicit push creates the Back target)
    const { router, w } = await boot('/spaces/general/projects/p1/defects')
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects/d1')
    // now switch INSIDE the detail: d2 must REPLACE the d1 entry
    await w.find('[data-defect="d2"] .dopen').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects/d2')
    router.back()
    await flushPromises()
    // REPLACE semantics: the d2 entry mutated the d1 entry, so Back
    // skips d1 and lands on the registry
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects')
    w.unmount()
  })

  it('chip and filter changes REPLACE (Back skips them, never history spam); the chips are single-select (owner round 3, item 6)', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects/d1')
    // an explicit push creates the entry Back must land on
    await router.push('/spaces/general/projects/p1/defects')
    await flushPromises()
    // chip switch: a filter change — replace, so the entry above stays
    // the return target (open: 2 rows in this mock, so the chip is live)
    await w.find('[data-testid="status-open"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('open')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects')
    // a second chip REPLACES the first (single-select: clicking a chip
    // sets its one status; the comma list is the URL grammar only)
    await w.find('[data-testid="status-queue"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('queue')
    // Back lands on the deep link, skipping BOTH replace changes
    router.back()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/p1/defects/d1')
    w.unmount()
  })

  it('a queue row opens a detail pane (U1): ?s= PUSHES from nothing, Back closes it', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects')
    await w.find('[data-suggestion="sug-1"] .dopen').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.query.s).toBe('sug-1')
    // the detail pane shows the suggestion's context (U2: the ONE
    // view, suggestion kind)
    expect(w.find('[data-testid="defect-view"][data-kind="suggestion"]').exists()).toBe(true)
    // Back closes it — the URL is the truth
    router.back()
    await flushPromises()
    expect(router.currentRoute.value.query.s).toBeUndefined()
    expect(w.find('[data-testid="defects-overview"]').exists()).toBe(true)
    w.unmount()
  })

  it('the legacy defect-compare URL redirects INTO the unified shell (defect mode): query + hash preserved, defect id → ?defect=', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects/d1/compare?base=r1#r2')
    await flushPromises()
    // fix-compare-unified (opus M1/M8): the surface is the unified
    // shell's defect mode; the legacy URL stays a redirect (old links
    // + histories keep working)
    expect(router.currentRoute.value.name).toBe('compare-mode')
    expect(router.currentRoute.value.params).toMatchObject({ project: 'p1', mode: 'defect' })
    expect(router.currentRoute.value.query.defect).toBe('d1')
    expect(router.currentRoute.value.query.base).toBe('r1')
    expect(router.currentRoute.value.hash).toBe('#r2')
    expect(w.find('[data-testid="compare-shell"]').exists()).toBe(true)
    w.unmount()
  })

  it('nav DETAIL_SECTIONS: the detail routes keep the Defects section lit', () => {
    expect(sectionRouteOf('defects')).toBe('defects')
    expect(sectionRouteOf('defect-detail')).toBe('defects')
    expect(sectionRouteOf('defect-compare')).toBe('defects')
  })
})

/** boot a HARNESS that only instantiates useDefectsRoute (the real
 *  router, no app fetches) — the composable-level URL law tests; the
 *  router's push/replace are SPIED so the law is asserted directly,
 * not inferred from history choreography */
async function bootHarness(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes })
  const replaceSpy = vi.spyOn(router, 'replace')
  const pushSpy = vi.spyOn(router, 'push')
  await router.push(at)
  await router.isReady()
  const { useDefectsRoute } = await import('@/composables/useDefectsRoute')
  let r!: ReturnType<typeof useDefectsRoute>
  const harness = defineComponent({
    setup() {
      r = useDefectsRoute()
      return {}
    },
    template: '<div />',
  })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  return { router, w, r, replaceSpy, pushSpy }
}

// openspec fix-late-answers-and-order, item 6: the switcher pushes the
// registry with an empty query (App.vue's switchProject) and the view keeps
// its instance, so every list key is read from the address again
describe('a project switch: the list keys follow the address', () => {
  const rowReads = (project: string) =>
    apiMock.mock.calls
      .filter(([path, opts]) => path === `/api/v1/projects/${project}/defects` && opts?.params?.limit !== 1)
      .map(([, opts]) => opts!.params as Record<string, unknown>)
  const pressed = (w: Awaited<ReturnType<typeof boot>>['w']) =>
    w.findAll('[data-testid^="status-"][aria-pressed="true"]').map((c) => c.attributes('data-testid'))
  const toProject = async (
    router: Awaited<ReturnType<typeof boot>>['router'],
    project: string,
    query: Record<string, string> = {},
  ) => {
    await router.push({ name: 'defects', params: { spaceId: 'general', project }, query })
    await flushPromises()
    await nextTick()
    await flushPromises()
  }

  it('the registry at ?status=open&q=pay, switched: no chip pressed, the search empty, the new project read under neither key', async () => {
    const { router, w } = await boot('/spaces/general/projects/p1/defects?status=open&q=pay')
    expect(pressed(w)).toEqual(['status-open'])
    // the link's word is read as a term of the filter (openspec
    // fix-reader-visible-defects, R10): the reads carry no ?q=
    expect(rowReads('p1').map((p) => [p.q, p.filter])).toEqual([
      [undefined, 'title~=pay'],
      [undefined, 'title~=pay'],
    ])
    await toProject(router, 'p2')
    expect(pressed(w), 'no chip stays pressed: Total alone').toEqual(['status-total'])
    expect(rowReads('p2').length).toBeGreaterThan(0)
    for (const params of rowReads('p2')) {
      expect(params).not.toHaveProperty('q')
      expect(params).not.toHaveProperty('filter')
    }
    expect(router.currentRoute.value.query, 'the switch writes nothing').toEqual({})
    // past the filter's debounce: the re-seeded keys ask no second read
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(rowReads('p2'), 'the open and the closed rows, once each').toHaveLength(2)
    w.unmount()
  })

  it('every list key follows the new address, and Back reads the former address again', async () => {
    const at =
      '/spaces/general/projects/p1/defects?status=open&q=pay&filter=status%3D%3Dnew&cat=assert&match=override&sort=title:asc&group_by=category'
    const { router, r, w } = await bootHarness(at)
    const keys = () => ({
      chips: [...r.chips.value],
      filter: r.filter.value,
      cat: r.cat.value,
      match: r.match.value,
      sort: `${r.sortKey.value}:${r.sortDir.value}`,
      groupBy: r.groupBy.value,
    })
    const named = {
      chips: ['open'],
      filter: 'status==new;title~=pay',
      cat: 'assert',
      match: 'override',
      sort: 'title:asc',
      groupBy: 'category',
    }
    const bare = { chips: [], filter: '', cat: '', match: '', sort: 'updated:desc', groupBy: '' }
    expect(keys()).toEqual(named)
    await toProject(router, 'p2')
    expect(keys()).toEqual(bare)
    router.back()
    await flushPromises()
    expect(keys(), 'the address is the truth').toEqual(named)
    w.unmount()
  })

  it('a switch to an address that carries keys reads those', async () => {
    const { router, r, w } = await bootHarness('/spaces/general/projects/p1/defects?status=open&q=pay')
    await toProject(router, 'p2', { status: 'queue', q: 'timeout' })
    expect([...r.chips.value]).toEqual(['queue'])
    expect(r.filter.value).toBe('title~=timeout')
    w.unmount()
  })

  it('a filter refused here says nothing after the switch, while the new project is read', async () => {
    const answer = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      if (path.startsWith('/api/v1/projects/p2/')) return new Promise(() => {})
      if (path.endsWith('/defects') && opts?.params?.filter)
        return Promise.reject(new ApiError(400, 'bad_filter', 'Invalid value "nope" for field "status"'))
      return answer(path, opts)
    })
    const { router, w } = await boot('/spaces/general/projects/p1/defects?filter=status%3D%3Dnope')
    expect(w.find('[data-testid="filter-error"]').text()).toContain('nope')
    await toProject(router, 'p2')
    expect(rowReads('p2').length, 'the new project is being read').toBeGreaterThan(0)
    expect(w.find('[data-testid="filter-error"]').exists()).toBe(false)
    w.unmount()
  })
})

// openspec fix-reader-visible-defects, item 4 (R10, R11): an old link's ?q=
// is one title~= term of the bar's filter; the first write drops the key
describe('the link\u2019s ?q= is read as a term of the filter', () => {
  const at = (query: Record<string, string>) =>
    `/spaces/general/projects/p1/defects?${new URLSearchParams(query).toString().replace(/\+/g, '%20')}`

  async function read(query: Record<string, string>) {
    const h = await bootHarness(at(query))
    return { ...h, filter: h.r.filter.value }
  }

  it('a phrase stays one phrase', async () => {
    const { filter, w } = await read({ q: 'card form' })
    expect(filter).toBe("title~='card form'")
    w.unmount()
  })

  it('a quote in it is escaped, and the client pass reads the word back', async () => {
    const { filter, w } = await read({ q: "can't pay" })
    expect(filter).toBe("title~='can\\'t pay'")
    const { titleOnlyChains, matchesTitleChains } = await import('@/components/defects/registryRows')
    expect(matchesTitleChains("we can't pay here", titleOnlyChains(filter)!)).toBe(true)
    w.unmount()
  })

  it('a blank adds no term', async () => {
    const bare = await read({ q: '   ' })
    expect(bare.filter).toBe('')
    bare.w.unmount()
    const beside = await read({ q: ' ', filter: 'status==new' })
    expect(beside.filter).toBe('status==new')
    beside.w.unmount()
  })

  it('it joins the address\u2019s filter with and', async () => {
    const { filter, w } = await read({ q: 'card', filter: 'status==new' })
    expect(filter).toBe('status==new;title~=card')
    w.unmount()
  })

  it('a filter with a top-level or is bracketed, so the word binds both sides', async () => {
    const { filter, w } = await read({ q: 'card', filter: 'status==new,status==known' })
    expect(filter).toBe('(status==new,status==known);title~=card')
    w.unmount()
  })

  it('arriving writes nothing; the first change of the filter writes ?filter= and drops ?q=', async () => {
    const { router, r, w, replaceSpy } = await read({ q: 'card', filter: 'status==new' })
    expect(replaceSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.query).toEqual({ q: 'card', filter: 'status==new' })
    r.setFilter('status==new')
    await flushPromises()
    expect(router.currentRoute.value.query, 'the term taken off').toEqual({ filter: 'status==new' })
    w.unmount()
  })

  it('the term alone, taken off, leaves a clean address', async () => {
    const { router, r, w } = await read({ q: 'card' })
    r.setFilter('')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({})
    w.unmount()
  })
})

// openspec fix-reader-visible-defects, R7: the rows on screen were read
// under a term until a read without one has painted
describe('the Overview after the term is taken off', () => {
  it('reads as narrowed until the new read has painted its rows', async () => {
    const answer = apiMock.getMockImplementation()!
    let release!: () => void
    const gate = new Promise<void>((r) => (release = r))
    let held = 0
    let removed = false
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const rows = path.endsWith('/defects') && String((opts?.params as { limit?: number } | undefined)?.limit) !== '1'
      if (rows && opts?.params?.filter) return Promise.resolve(env([] as Defect[]))
      if (rows && removed) {
        held++
        return gate.then(() => answer(path, opts))
      }
      return answer(path, opts)
    })
    const { router, w } = await boot('/spaces/general/projects/p1/defects?filter=title~%3Dzzz')
    const overview = () => w.find('[data-testid="defects-overview"]')
    const facts = () => ({
      empty: overview().find('[data-testid="ov-latest-empty"]').exists()
        ? overview().find('[data-testid="ov-latest-empty"]').text()
        : null,
      note: overview().find('[data-testid="ov-page-note"]').exists(),
      oldest: overview().find('[data-testid="ov-oldest"]').exists(),
    })
    const underTerm = { empty: 'No open defect matches.', note: false, oldest: false }
    expect(facts()).toEqual(underTerm)

    removed = true
    await w.find('[aria-label="Remove value zzz from title"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.filter).toBeUndefined()
    expect(facts(), 'the term is gone, the re-read has not started').toEqual(underTerm)
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(held, 'the re-read is out').toBeGreaterThan(0)
    expect(facts(), 'the re-read has not answered').toEqual(underTerm)

    release()
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(facts()).toEqual({ empty: null, note: false, oldest: true })
    w.unmount()
  })
})

// openspec fix-false-claims-rest, items 1 and 2: the Overview holds the
// lifecycle its title names, and its plot names the set it counted
describe('the Overview holds the lifecycle it names, and counts what its bars were read for', () => {
  type Opts = { method?: string; params?: Record<string, string> }
  const tick = (occurrences: number) => [
    { testrunId: 'run-1', runTitle: 'nightly #1', at: now - 1000, occurrences, evidence: false },
  ]
  /** the timeline answers for the ids it is asked, as the server does */
  const timelineOf = (ticks: Record<string, ReturnType<typeof tick>>, opts?: Opts) => {
    const asked = String(opts?.params?.ids ?? '').split(',')
    return { data: Object.fromEntries(Object.entries(ticks).filter(([id]) => asked.includes(id))) }
  }
  const overview = (w: Awaited<ReturnType<typeof boot>>['w']) => w.find('[data-testid="defects-overview"]')
  const said = (w: Awaited<ReturnType<typeof boot>>['w']) => ({
    title: overview(w).find('.ov-latest').text().includes('Recently closed defects') ? 'closed' : 'open',
    listed: overview(w).findAll('.ov-rows .dname').map((n) => n.text()),
    caption: overview(w).find('[data-testid="ov-plot-cap"]').text(),
    bars: overview(w).findAll('[data-testid="defect-bars-plot"] [data-testid="defect-bar"]').map((b) => b.find('title').text()),
  })

  it.each([
    ['no chip', '', 'open'],
    ['Open', '?status=open', 'open'],
    ['Open and Closed', '?status=open,closed', 'open'],
    ['Closed alone', '?status=closed', 'closed'],
  ] as const)('%s: one value for the title, the rows, the bars and the caption', async (_chips, query, lifecycle) => {
    const answer = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      if (path.endsWith('/defects/timeline'))
        return Promise.resolve(timelineOf({ d1: tick(2), d9: tick(5) }, opts))
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve(
          env(opts?.params?.state === 'closed' ? [defect('d9', 'old ssl', 'fixed')] : [defect('d1', 'login 500s', 'new')]),
        )
      return answer(path, opts)
    })
    const { w } = await boot(`/spaces/general/projects/p1/defects${query}`)
    const times = lifecycle === 'open' ? 2 : 5
    expect(said(w)).toEqual({
      title: lifecycle,
      listed: [lifecycle === 'open' ? 'login 500s' : 'old ssl'],
      caption: `Occurrences in the 1 most recent runs that fired, across 1 ${lifecycle} defect.`,
      bars: [`nightly #1: ${times}×`],
    })
    w.unmount()
  })

  it('a category holds 1 of 3; taken off, the caption moves with the bars, never before them', async () => {
    const answer = apiMock.getMockImplementation()!
    const open = [
      defect('d1', 'login 500s', 'new'),
      { ...defect('d2', 'checkout flake', 'known'), category: 'infra' },
      defect('d3', 'export stalls', 'known'),
    ]
    let release!: () => void
    const gate = new Promise<void>((r) => (release = r))
    let hold = false
    let held = 0
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      if (path.endsWith('/defects/timeline')) {
        const body = timelineOf({ d1: tick(1), d2: tick(2), d3: tick(4) }, opts)
        if (!hold) return Promise.resolve(body)
        held++
        return gate.then(() => body)
      }
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve(env(opts?.params?.state === 'closed' ? [] : open))
      return answer(path, opts)
    })
    const { router, w } = await boot('/spaces/general/projects/p1/defects?cat=infra')
    const oneOfThree = {
      title: 'open',
      listed: expect.any(Array),
      caption: 'Occurrences in the 1 most recent runs that fired, across 1 of 3 open defects.',
      bars: ['nightly #1: 2×'],
    }
    expect(said(w)).toEqual(oneOfThree)
    expect(said(w).listed, 'the latest list is not narrowed by the category').toHaveLength(3)

    hold = true
    await w.find('[data-testid="registry-category"]').trigger('click')
    await nextTick()
    document.querySelector<HTMLElement>('[data-testid="registry-cat-all"]')!.click()
    await flushPromises()
    expect(router.currentRoute.value.query.cat).toBeUndefined()
    expect(held, 'the new timeline read is out').toBe(1)
    expect(said(w), 'it has not answered').toEqual(oneOfThree)

    release()
    await flushPromises()
    await nextTick()
    expect(said(w)).toMatchObject({
      caption: 'Occurrences in the 1 most recent runs that fired, across 3 open defects.',
      bars: ['nightly #1: 7×'],
    })
    w.unmount()
  })

  it('a term committed: "matching" waits for the rows read under it', async () => {
    const answer = apiMock.getMockImplementation()!
    const open = [defect('d1', 'login 500s', 'new'), defect('d2', 'checkout flake', 'known')]
    let release!: () => void
    const gate = new Promise<void>((r) => (release = r))
    let held = 0
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      if (path.endsWith('/defects/timeline')) return Promise.resolve(timelineOf({ d1: tick(1), d2: tick(2) }, opts))
      if (path.endsWith('/defects') && (opts?.method ?? 'GET') === 'GET') {
        const closed = opts?.params?.state === 'closed'
        if (opts?.params?.filter) {
          held++
          return gate.then(() => env(closed ? [] : open.slice(0, 1)))
        }
        return Promise.resolve(env(closed ? [] : open))
      }
      return answer(path, opts)
    })
    const { router, w } = await boot('/spaces/general/projects/p1/defects')
    const label = () => overview(w).find('[data-testid="defect-bars-plot"]').attributes('aria-label')
    const before = { caption: 'Occurrences in the 1 most recent runs that fired, across 2 open defects.', bars: ['nightly #1: 3×'] }
    expect(said(w)).toMatchObject(before)
    // the word goes into the one bar: the view reads ?filter= at its mount only
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('login')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(router.currentRoute.value.query.filter, 'the term is committed').toBe('title~=login')
    expect(said(w), 'nothing is read under the term').toMatchObject(before)
    expect(label()).not.toContain('matching')
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(held, 'the read is out').toBeGreaterThan(0)
    expect(said(w), 'the read has not answered').toMatchObject(before)
    expect(label()).not.toContain('matching')
    release()
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(said(w)).toMatchObject({ caption: 'Occurrences in the 1 most recent runs that fired, across 1 matching open defect.', bars: ['nightly #1: 1×'] })
    expect(label()).toContain('across 1 matching open defect')
    w.unmount()
  })
})

describe('useDefectsRoute: the ?tab= detail-tab key (R2/D1; U1: detail-only)', () => {
  it('a deep link initializes it (v1 names migrate); setDetailTab REPLACE-writes; the default drops the key', async () => {
    const { router, w, r, replaceSpy, pushSpy } = await bootHarness('/spaces/general/projects/p1/defects/d1?tab=runs')
    // a v1 tab name migrates to its v2 home (Runs -> Test runs)
    expect(r.detailTab.value).toBe('testruns')
    replaceSpy.mockClear()
    pushSpy.mockClear()
    r.setDetailTab('testcases')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('testcases')
    // REPLACE, never a push: a tab pick is no place in history
    expect(replaceSpy).toHaveBeenCalledTimes(1)
    expect(pushSpy).not.toHaveBeenCalled()
    // back to the default: the key is dropped, not written 'overview'
    r.setDetailTab('overview')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })

  it('switching defects INSIDE the detail keeps the detail tab (A3); closing drops it', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects/d1?tab=pattern')
    r.openDefect('d2') // inside the detail: replace, and ?tab= travels
    await flushPromises()
    expect(router.currentRoute.value.params.defectId).toBe('d2')
    // a v1 tab name migrated at BOOT (the composable reads signature);
    // the URL keeps its raw value until the next write migrates it
    expect(r.detailTab.value).toBe('signature')
    r.closeDetail()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })

  it('the full-width key (F2): setFull replace-writes ?full=1; it survives selection changes and drops on close', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects/d1')
    expect(r.full.value).toBe(false)
    r.setFull(true)
    await flushPromises()
    expect(router.currentRoute.value.query.full).toBe('1')
    // switching defects inside the detail: the width travels (replace)
    r.openDefect('d2')
    await flushPromises()
    expect(router.currentRoute.value.params.defectId).toBe('d2')
    expect(router.currentRoute.value.query.full).toBe('1')
    // close: the width dies with the detail, like the tab
    r.closeDetail()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.query.full).toBeUndefined()
    // the session remembered the choice (Q2): a fresh open adopts it
    r.openDefect('d3')
    await flushPromises()
    expect(router.currentRoute.value.query.full).toBe('1')
    expect(r.full.value).toBe(true)
    // an explicit exit re-remembers the pane for the session
    r.setFull(false)
    await flushPromises()
    expect(router.currentRoute.value.query.full).toBeUndefined()
    w.unmount()
  })

  it('a deep link with ?full=1 answers it (reload/Back parity); Back out of full lands in the split', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects/d1?full=1&tab=signature')
    expect(r.full.value).toBe(true)
    expect(r.detailTab.value).toBe('signature')
    // an explicit key wins over the session memory, whatever it says
    sessionStorage.setItem('tor.defects-full', '0')
    r.openDefect('d2')
    await flushPromises()
    expect(r.full.value).toBe(true)
    expect(router.currentRoute.value.query.full).toBe('1')
    w.unmount()
  })

  it('U1: ?tab= holds ONLY the detail tab now — legacy lane values migrate into ?status=', async () => {
    // a detail value on the bare registry route is not a filter: it
    // stays a detail-tab value the next detail open carries
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects?tab=activity')
    expect(r.detailTab.value).toBe('activity')
    expect(r.chips.value.size).toBe(0) // Total: no filter
    r.setDetailTab('overview')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })
})

describe('useDefectsRoute: the ?status= chip law (U1; owner round 3 item 6: single-select chips, OR-set URL)', () => {
  it('a deep link initializes the set (a comma list is the OR grammar); chips REPLACE-write one status; Total drops the key', async () => {
    const { router, w, r, replaceSpy } = await bootHarness('/spaces/general/projects/p1/defects?status=closed')
    expect([...r.chips.value]).toEqual(['closed'])
    replaceSpy.mockClear()
    // the chips are SINGLE-SELECT: clicking queue SETS queue (the
    // multi-chip set stays reachable only as a deep link)
    r.toggleChip('queue')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('queue')
    // clicking the SOLE active chip untoggles back to Total
    r.toggleChip('queue')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBeUndefined()
    // a deep-link LIST holds both (the OR grammar parses at setup —
    // the composable is state-first, initialized from the URL once)
    const b = await bootHarness('/spaces/general/projects/p1/defects?status=open,queue')
    expect([...b.r.chips.value]).toEqual(['open', 'queue'])
    expect(b.router.currentRoute.value.query.life).toBeUndefined()
    b.w.unmount()
    w.unmount()
  })

  it('legacy deep links land honestly: life=closed and tab=queue|mutes read as chips', async () => {
    const a = await bootHarness('/spaces/general/projects/p1/defects?life=closed')
    expect([...a.r.chips.value]).toEqual(['closed'])
    a.w.unmount()
    const b = await bootHarness('/spaces/general/projects/p1/defects?tab=queue')
    expect([...b.r.chips.value]).toEqual(['queue'])
    // the lane value never selects a DETAIL tab
    expect(b.r.detailTab.value).toBe('overview')
    b.w.unmount()
    const c = await bootHarness('/spaces/general/projects/p1/defects?tab=mutes')
    expect([...c.r.chips.value]).toEqual(['muted'])
    c.w.unmount()
  })

  it('side rows share the defect law: openSideRow pushes from nothing, replaces inside; closeDetail drops s/m', async () => {
    const { router, w, r, pushSpy } = await bootHarness('/spaces/general/projects/p1/defects')
    pushSpy.mockClear() // the boot's own push is not the law under test
    r.openSideRow('s', 'sug-1')
    await flushPromises()
    expect(router.currentRoute.value.query.s).toBe('sug-1')
    expect(pushSpy).toHaveBeenCalledTimes(1) // PUSH: a new place
    pushSpy.mockClear()
    // switching to another queue row REPLACES (a selection change)
    r.openSideRow('s', 'sug-2')
    await flushPromises()
    expect(router.currentRoute.value.query.s).toBe('sug-2')
    // switching to a MUTE row replaces and keeps the channels exclusive
    r.openSideRow('m', 'mu-1')
    await flushPromises()
    expect(router.currentRoute.value.query.m).toBe('mu-1')
    expect(router.currentRoute.value.query.s).toBeUndefined()
    r.closeDetail()
    await flushPromises()
    expect(router.currentRoute.value.query.m).toBeUndefined()
    w.unmount()
  })

  it('review: the selection channels stay exclusive across a defect detour (queue -> defect -> mute)', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects?s=sug-1')
    // a defect opened from a queue detail must not drag ?s= along
    r.openDefect('d1')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defect-detail')
    expect(router.currentRoute.value.query.s).toBeUndefined()
    // and the mute opened from that defect detail owns the pane alone
    r.openSideRow('m', 'mu-1')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('defects')
    expect(router.currentRoute.value.query.m).toBe('mu-1')
    expect(router.currentRoute.value.query.s).toBeUndefined()
    expect(r.s.value).toBe('')
    expect(r.selectionId.value).toBe('mu-1')
    w.unmount()
  })

  it('review: a chip toggle inside a defect detail keeps the detail ?tab= (state and URL agree)', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects/d1?tab=activity')
    expect(r.detailTab.value).toBe('activity')
    r.toggleChip('open')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('open')
    expect(router.currentRoute.value.query.tab).toBe('activity')
    w.unmount()
  })

  it('review: a legacy ?life= / lane ?tab= link is rewritten to ?status= by the first chip write', async () => {
    const { router, w, r } = await bootHarness('/spaces/general/projects/p1/defects?life=closed&tab=queue')
    expect([...r.chips.value]).toEqual(['closed'])
    r.toggleChip('open')
    await flushPromises()
    expect(router.currentRoute.value.query.status).toBe('open')
    expect(router.currentRoute.value.query.life).toBeUndefined()
    expect(router.currentRoute.value.query.tab).toBeUndefined()
    w.unmount()
  })
})

describe('the T1 route-leave flush (S2, real router)', () => {
  it('leaving the defects route sends the pending T1 action exactly once', async () => {
    let transitions = 0
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      const state = opts?.params?.state
      if (path.endsWith('/transition') && method === 'POST') {
        transitions++
        return Promise.resolve({ data: openDefects[0] })
      }
      if (path.endsWith('/defects/d1/links') && method === 'POST')
        return Promise.resolve({ data: openDefects[0] })
      if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions))
      if (path.endsWith('/defects') && method === 'GET') {
        if (state === 'closed') return Promise.resolve(env([] as Defect[]))
        return Promise.resolve(env(openDefects))
      }
      if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env([] as Mute[]))
      if (/\/defects\/d\d+$/.test(path) && method === 'GET')
        return Promise.resolve(detailBody(openDefects[0]!))
      if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
        return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
      if (path.endsWith('/testcases') && method === 'GET') return Promise.resolve(env([]))
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const { router, w } = await boot('/spaces/general/projects/p1/defects/d1')
    await flushPromises()
    // Acknowledge (T1): optimistic, held, nothing on the wire yet (the
    // action bar's action-<to> buttons, moved out of the stepper in R3)
    const ack = w.findAll('[data-testid="action-known"]').filter((x) => x.attributes('type') === 'button')[0]
    expect(ack).toBeTruthy()
    await ack!.trigger('click')
    await flushPromises()
    expect(transitions).toBe(0)
    // leaving the defects view flushes BEFORE the navigation completes
    await router.push('/spaces/general/projects/p1/testcases')
    await flushPromises()
    expect(transitions).toBe(1)
    // and exactly once (a second navigation does not resend)
    await router.push('/spaces/general/projects/p1/defects')
    await flushPromises()
    expect(transitions).toBe(1)
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — useDefectsRoute carriedQuery omits prototype-chain keys', () => {
  it('openDefect omits constructor and prototype while carrying legitimate query keys verbatim', async () => {
    const { router, w, r } = await bootHarness(
      '/spaces/general/projects/p1/defects?constructor=x&prototype=y&q=timeout&show=hidden',
    )
    r.openDefect('d1')
    await flushPromises()
    const path = router.currentRoute.value.fullPath
    expect(path).toContain('q=timeout')
    expect(path).toContain('show=hidden')
    expect(path).not.toContain('constructor=')
    expect(path).not.toContain('prototype=')
    expect(path).not.toContain('function+Object')
    expect(path).not.toContain('function+Array')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})
