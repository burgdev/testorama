/**
 * D1 (add-ui-page-anatomy, task 1.3): the Test runs filter is the
 * page's own. The view mounts its ONE TorFilter inside a TorFilterBar
 * as the first row under the header, bound to ?filter= and ?saved=
 * through the view's patchQuery. Pinned here, on the view:
 *
 *   - the bar is the first row under the header: one TorFilter, inside
 *     the named search landmark (L29, one filter per bar)
 *   - a deep link restores the chips: the TorFilter receives
 *     route.query.filter and renders its terms
 *   - a chip edit writes the query through patchQuery (one replace
 *     carrying the new ?filter=, read back from the route)
 *   - ?saved= rides the same binding: the bar receives it and renders
 *     the named chip; a filter edit keeps a still-matching annotation;
 *     an annotation edit keeps the still-active filter (the two
 *     coalescer laws the shell's top bar used to carry)
 *   - a filter edit and a saved-annotation edit emitted together are
 *     ONE navigation
 *   - the annotation is the link's (fix-saved-deep-link-annotation-race,
 *     pin 7): a filterless ?saved= deep link keeps its id while the bar's
 *     saved list is still out (the host's resolver answered, the bar's
 *     own call held), and after it answers
 *
 * TorFilter reads the saved list from the API and, once it has
 * answered, drops an annotation whose filter no longer covers the query:
 * nothing is dropped before the list answers and the annotation watch
 * only subtracts, never adds (fix-saved-deep-link-annotation-race). So
 * every ?saved= case mounts with that list in the mock and settles
 * before it measures (the patch under test is the view's); the one cell
 * that pins the law itself holds the bar's own call.
 *
 * The shell's side (the top bar renders no filter) is a grep in the
 * law spec; the journey ds-runs-filter.e2e.ts walks the same binding
 * on the real stack.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import type { MockInstance } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import TestRunsView from '@/views/TestRunsView.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import type { SavedFilter, TestRunItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  downloadUrl: () => Promise.resolve(),
  storedKey: () => '',
}))

const now = Date.now()
const ITEMS: TestRunItem[] = [1, 2].map((n) => ({
  id: `r${n}`, projectId: 'demo', lifecycle: 'finished', verdict: n === 2 ? 'failed' : 'passed',
  createdAt: now - n * 1000, resultSeq: 1, externalRef: `ci#${n}`, title: `Run ${n}`,
  counters: { passed: n, failed: 0, broken: 0, skipped: 0, unknown: 0, total: n, flaky: 0 },
}))

const saved = (id: string, name: string, filter: string): SavedFilter =>
  ({ id, projectId: 'demo', name, filter, favorite: true, createdAt: 1, updatedAt: 1 })
const SF_FAILED = saved('sf-1', 'Failed runs', 'verdict==failed')
const SF_PASSED = saved('sf-2', 'Passed runs', 'verdict==passed')
/** the same expression as SF_FAILED under another id, LISTED FIRST
 *  (fix-saved-deep-link-annotation-race, pin 7): the filter a dropped
 *  annotation would be replaced by */
const TWIN = saved('twin', 'Failed runs twin', 'verdict==failed')

/** let the view's coalescer (setTimeout 0) and TorFilter's annotation
 *  watcher (which may answer a route change with one more patch) run
 *  themselves out before a test measures */
async function settle() {
  for (let i = 0; i < 3; i++) {
    await flushPromises()
    await new Promise<void>((r) => setTimeout(r, 10))
  }
}

async function mountView(query: Record<string, string> = {}, opts: { keepReplaceLog?: boolean } = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  // the prefs engine syncs only for login sessions: seed a signed-in user
  useAuthStore().$patch({ status: 'user', profile: { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } } as never })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await router.push({ path: '/projects/demo/testruns', query })
  await router.isReady()
  const replace = vi.spyOn(router, 'replace')
  const wrapper = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
  await settle()
  // a cell that measures the mount itself keeps the log of it
  if (!opts.keepReplaceLog) replace.mockClear()
  return { wrapper, router, replace }
}

let savedFilters: SavedFilter[] = []
/** the saved list's calls in order (the view's resolver issues the first
 *  in its setup, the bar its own in its mount, the quick chips the
 *  third); a held second call is the bar's list still out */
let listCalls = 0
let heldSecondList: Promise<unknown> | null = null

/** every replace whose query carries ?filter= but no ?saved= (the
 *  annotation dropped while its expression stays) */
const filterWithoutSaved = (replace: MockInstance<Router['replace']>) =>
  replace.mock.calls.flatMap(([to]) => {
    const q = to && typeof to === 'object' ? (to as { query?: Record<string, unknown> }).query : undefined
    return q && 'filter' in q && !('saved' in q) ? [q] : []
  })

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  localStorage.clear()
  vi.stubGlobal('fetch', () => Promise.reject(new Error('no transport in tests')))
  window.history.replaceState({}, '', '/')
  apiMock.mockReset()
  // the saved list is read at call time: a test sets it before it mounts
  apiMock.mockImplementation(async (path: string) => {
    const p = String(path)
    if (p === '/api/v1/me/prefs') return { data: [] }
    if (p.includes('/settings/label-kinds')) return { data: [] }
    if (p.includes('/property-keys')) return { data: [] }
    if (p.includes('/settings/filter-groups')) return { data: [] }
    if (p.endsWith('/filters')) {
      listCalls += 1
      return listCalls === 2 && heldSecondList ? heldSecondList : { data: savedFilters }
    }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testruns')) return { data: ITEMS, page: { total: 2 } }
    return { data: [] }
  })
  listCalls = 0
  heldSecondList = null
})

afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
  savedFilters = []
})

describe("the Test runs filter bar (D1: the filter is the page's own)", { timeout: 30_000 }, () => {
  it('the bar is the first row under the header, with one TorFilter in its named search landmark', async () => {
    const { wrapper } = await mountView()
    const root = wrapper.find('section.testruns')
    // the List master's header is the primitive (add-ui-page-anatomy,
    // task 2.A1): TorPageHeader, never the view's own hand header
    const head = root.find('header.tor-page-header')
    expect(head.exists(), 'the view header').toBe(true)
    expect(root.find('header.head').exists(), 'no hand header').toBe(false)
    const children = Array.from(root.element.children)
    const afterHead = children[children.indexOf(head.element) + 1]
    expect(afterHead?.classList.contains('tor-filter-bar'), 'the element after the header is the TorFilterBar').toBe(true)
    // the bar's own contract (design 2): the search landmark is named
    const bar = wrapper.findComponent({ name: 'TorFilterBar' })
    expect(bar.exists()).toBe(true)
    expect(bar.props('label')).toBe('Test runs filters')
    // L29: exactly one filter root, and it sits inside the landmark
    expect(wrapper.findAll('[data-testid="tor-filter"]')).toHaveLength(1)
    expect(wrapper.find('[role="search"][aria-label="Test runs filters"] [data-testid="tor-filter"]').exists()).toBe(true)
    // the List order (design 1): search, then quick. The quick chips are
    // the bar's second row, no longer the header's toolbar
    const quick = wrapper.find('.tor-filter-bar-quick [data-testid="tor-quick-chips"]')
    expect(quick.exists(), 'the quick chips ride the bar\'s quick slot').toBe(true)
    expect(head.find('[data-testid="tor-quick-chips"]').exists(), 'no chips in the header').toBe(false)
    wrapper.unmount()
  })

  it('a deep link restores the chips from ?filter=', async () => {
    const { wrapper } = await mountView({ filter: 'verdict==failed;os==linux' })
    const filter = wrapper.findComponent(TorFilter)
    expect(filter.exists()).toBe(true)
    expect(filter.props('filter')).toBe('verdict==failed;os==linux')
    expect(filter.props('context')).toBe('testruns')
    // the chips rendered from the query: field, value, field, value
    expect(filter.findAll('.tok.field .fieldkey').map((t) => t.text())).toEqual(['verdict', 'os'])
    expect(filter.findAll('.tok.value .tok-text').map((t) => t.text())).toEqual(['failed', 'linux'])
    wrapper.unmount()
  })

  it('a chip edit writes the query through patchQuery (one replace carries the new ?filter=)', async () => {
    const { wrapper, router, replace } = await mountView({ filter: 'verdict==failed' })
    const filter = wrapper.findComponent(TorFilter)
    filter.vm.$emit('update:filter', 'verdict==failed;os==linux')
    await settle()
    expect(replace).toHaveBeenCalledTimes(1)
    expect(replace.mock.calls[0]![0]).toMatchObject({ query: { filter: 'verdict==failed;os==linux' } })
    expect(router.currentRoute.value.query.filter).toBe('verdict==failed;os==linux')
    // and the bar reads it back from the route
    expect(filter.props('filter')).toBe('verdict==failed;os==linux')
    wrapper.unmount()
  })

  it('?saved= is bound: the bar receives it, renders the named chip, and the route keeps it', async () => {
    savedFilters = [SF_FAILED]
    const { wrapper, router } = await mountView({ filter: 'verdict==failed', saved: 'sf-1' })
    const filter = wrapper.findComponent(TorFilter)
    expect(filter.props('saved')).toBe('sf-1')
    // the annotation names the covered terms: one named chip, no bare pair
    expect(filter.findAll('[data-testid="filter-named-token"]')).toHaveLength(1)
    expect(filter.find('[data-testid="filter-named-token"]').text()).toContain('Failed runs')
    expect(filter.findAll('.tok.field')).toHaveLength(0)
    expect(router.currentRoute.value.query).toEqual({ filter: 'verdict==failed', saved: 'sf-1' })
    wrapper.unmount()
  })

  it('a filter edit keeps a still-matching ?saved= annotation', async () => {
    savedFilters = [SF_FAILED]
    const { wrapper, router } = await mountView({ filter: 'verdict==failed', saved: 'sf-1' })
    wrapper.findComponent(TorFilter).vm.$emit('update:filter', 'verdict==failed;os==linux')
    await settle()
    expect(router.currentRoute.value.query).toEqual({ filter: 'verdict==failed;os==linux', saved: 'sf-1' })
    wrapper.unmount()
  })

  it('THE MIRROR LAW: an annotation edit keeps the still-active ?filter=', async () => {
    savedFilters = [SF_FAILED]
    const { wrapper, router, replace } = await mountView({ filter: 'verdict==failed;os==linux', saved: 'sf-1' })
    wrapper.findComponent(TorFilter).vm.$emit('update:saved', '')
    await settle()
    // the patch carried ?saved= alone: the filter rode through untouched
    expect(replace.mock.calls[0]![0]).toMatchObject({ query: { filter: 'verdict==failed;os==linux' } })
    expect(replace.mock.calls[0]![0]).not.toMatchObject({ query: { saved: 'sf-1' } })
    expect(router.currentRoute.value.query.filter).toBe('verdict==failed;os==linux')
    wrapper.unmount()
  })

  it('a filter edit and a saved-annotation edit emitted together are ONE navigation', async () => {
    savedFilters = [SF_FAILED, SF_PASSED]
    const { wrapper, router, replace } = await mountView({ filter: 'verdict==failed', saved: 'sf-1' })
    const filter = wrapper.findComponent(TorFilter)
    filter.vm.$emit('update:filter', 'verdict==passed')
    filter.vm.$emit('update:saved', 'sf-2')
    await settle()
    expect(replace).toHaveBeenCalledTimes(1)
    expect(replace.mock.calls[0]![0]).toMatchObject({ query: { filter: 'verdict==passed', saved: 'sf-2' } })
    expect(router.currentRoute.value.query).toEqual({ filter: 'verdict==passed', saved: 'sf-2' })
    wrapper.unmount()
  })

  it("the annotation is the link's (fix-saved-deep-link-annotation-race, pin 7): a filterless ?saved= deep link keeps its id while the bar's saved list is still out, and after it answers", async () => {
    savedFilters = [TWIN, SF_FAILED]
    let release!: (value: { data: SavedFilter[] }) => void
    heldSecondList = new Promise((r) => {
      release = r
    })
    // the mount is measured too: the log of replace keeps it
    const { wrapper, router, replace } = await mountView({ saved: 'sf-1' }, { keepReplaceLog: true })
    const route = () => router.currentRoute.value.query
    // the host's resolver answered (the first call, issued in the view's
    // setup): its RSQL is in the route; the bar's own call (the second)
    // is still held
    const whileOut = { replaced: filterWithoutSaved(replace), route: route() }
    release({ data: savedFilters })
    await settle()
    const afterAnswer = { replaced: filterWithoutSaved(replace), route: route() }
    // tip: whileOut.replaced [{ filter: 'verdict==failed' }], its route
    // { filter: 'verdict==failed' }; afterAnswer.replaced adds one with
    // saved 'twin', its route { filter, saved: 'twin' }; with the
    // list-answered guard dropped: the first two the same
    expect({ whileOut, afterAnswer }, 'the link keeps its annotation through either landing').toEqual({
      whileOut: { replaced: [], route: { filter: 'verdict==failed', saved: 'sf-1' } },
      afterAnswer: { replaced: [], route: { filter: 'verdict==failed', saved: 'sf-1' } },
    })
    wrapper.unmount()
  })
})

// ── P13 (unify-defects-runs-anatomy, zone R): the reference's own gaps ──────
//
// The survey named four: an unknown ?group_by= answered `data: null` and
// threw the page into TorErrorState (R1); the picker read "Group by nothing"
// against the anatomy's copy law (R2, improve-dashboards' before this
// change opened zone R); the wide single-key group head was a hand `tr` (R3);
// the header controls were 32px with no hit pseudo on a coarse pointer (R4,
// whose live pin is the journey ds-runs-floors.e2e.ts).

describe("P13 (unify-defects-runs-anatomy, zone R): the reference's own gaps", () => {
  const counts = { passed: 0, failed: 42, broken: 0, skipped: 0, unknown: 0, total: 42, flaky: 0 }
  const GROUP = { group: { verdict: 'failed' }, testruns: 42, counters: counts, successRatio: 0 }

  function world(groups: unknown | ((key: string) => unknown)) {
    apiMock.mockImplementation(async (path: string, opts?: { params?: Record<string, string | number | undefined> }) => {
      const p = String(path)
      const params = opts?.params ?? {}
      if (p === '/api/v1/me/prefs') return { data: [] }
      if (p.includes('/settings/label-kinds') || p.includes('/property-keys')) return { data: [] }
      if (p.includes('/settings/filter-groups') || p.endsWith('/filters') || p.endsWith('/properties')) return { data: [] }
      if (p.endsWith('/grouping-presets')) return { data: [] }
      if (p.endsWith('/testruns') && params.group_by) {
        const answer = typeof groups === 'function' ? groups(String(params.group_by)) : groups
        return { data: answer, groupBy: String(params.group_by).split(','), page: { total: 1 } }
      }
      if (p.endsWith('/testruns')) return { data: ITEMS, page: { total: 2 } }
      return { data: [] }
    })
  }

  it('R1: an unknown ?group_by= answers `data: null`: the ungrouped list renders, never TorErrorState, and the key leaves the URL', async () => {
    world((key: string) => (key === 'branch' ? null : [GROUP]))
    const { wrapper, router } = await mountView({ group_by: 'branch' })
    expect(wrapper.findComponent(TorErrorState).exists(), 'never the error state').toBe(false)
    expect(router.currentRoute.value.query.group_by, 'the key leaves the URL').toBeUndefined()
    expect(wrapper.text(), 'the ungrouped list renders').toContain('Run 1')
    expect(wrapper.text()).toContain('Run 2')
    wrapper.unmount()
  })

  it('R2: the grouping control reads "Group by: None" from 1024 up; the compact diet drops the None chip and keeps the word and the name', async () => {
    const { wrapper } = await mountView({})
    const control = wrapper.find('[data-testid="group-by"]')
    expect(control.exists()).toBe(true)
    expect(control.text()).toContain('Group by:')
    expect(control.text()).toContain('None')
    expect(control.attributes('aria-label')).toBe('Group by: None')
    wrapper.unmount()
    // the phone: the muted None filler drops, the word and the name stay
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: /\(\s*max-width\s*:\s*640px\s*\)/.test(query),
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    }))
    // (the file's afterEach lifts the stub: a mid-test unstubAllGlobals
    // would take the harness's own globals with it)
    const phone = await mountView({})
    const c = phone.wrapper.find('[data-testid="group-by"]')
    expect(c.text()).toContain('Group by:')
    expect(c.text(), 'the compact diet').not.toContain('None')
    expect(c.attributes('aria-label')).toBe('Group by: None')
    phone.wrapper.unmount()
  })

  it("R3: the wide single-key group head is a TorListRow as=\"tr\" (no hand tr.ghead): rendered and in the source", async () => {
    world([GROUP])
    const { wrapper } = await mountView({ group_by: 'verdict' })
    const heads = wrapper.findAll('tr.ghead')
    expect(heads.length, 'the grouped list renders its head').toBeGreaterThan(0)
    for (const h of heads) expect(h.classes()).toContain('tor-list-row')
    const vue = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'runs', 'TestRunGroupedList.vue'), 'utf8')
    expect(vue).not.toMatch(/<tr\b[^>]*class="ghead"/)
    expect(vue).toMatch(/<TorListRow\s(?:[^>]*?)as="tr"\s(?:[^>]*?)class="ghead"/)
    wrapper.unmount()
  })

  it('R4: the live pill, the refresh and the Group by trigger wear the hit pseudo (source; the live pin is ds-runs-floors.e2e.ts)', () => {
    const view = readFileSync(join(import.meta.dirname, '..', 'src', 'views', 'TestRunsView.vue'), 'utf8')
    expect(view.split('class="live-pill tor-hit"').length - 1, 'the live pill and its two sibling pills').toBe(3)
    expect(view).toContain('class="refresh tor-hit"')
    // and the 32px square stands 44 wide on a coarse pointer (P13's live pin measured it 32 by 44)
    expect(view).toMatch(/@media \(pointer: coarse\) \{\s*\.refresh \{\s*min-width: 44px;/)
    // the Group by control (TorGroupLevels): every trigger wears it
    const levels = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorGroupLevels.vue'), 'utf8')
    expect(levels).toContain('class="tgl-add tor-hit"')
    expect(levels).toContain('class="tgl-pick tor-mono tor-hit"')
    // and the compact add trigger stands 44 wide on a coarse pointer (P13's live pin measured it 30)
    expect(levels).toMatch(/@media \(pointer: coarse\) \{\s*\.tgl-add \{\s*min-width: 44px;/)
  })
})
