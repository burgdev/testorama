/**
 * The registry's ONE FILTER (openspec fix-defects-surfaces task 2, then
 * add-ui-page-anatomy task 2.B, R-U3): the defects context rides the
 * ONE TorFilter inside its TorFilterBar (the text-mode search bar is
 * retired: words and tokens share the bar, the rawGrammar maps each
 * bare word to its own title~= chip): one ?filter= URL state, the
 * defect feeds narrow server-side, the badges keep their whole-set
 * counts (the owner round law), and the non-defect kinds leave the list
 * under a filter holding a term on another field (a suggestion or a
 * mute cannot match the grammar; the title-only words keep them: the
 * client text pass, defectsTitlePass.spec.ts).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useFilterEditStore } from '@/stores/filterEdit'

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

  it('offers the defect grammar: title, status, category, test case, test run', () => {
    const groups = pickerGroups('defects', emptyRegistries)
    expect(groups.map((g) => g.label)).toEqual(['Title', 'Status', 'Category', 'Test case', 'Test run'])
    const keys = groups.flatMap((g) => g.fields.map((f) => f.key))
    expect(keys).toEqual(['title', 'status', 'category', 'testcase', 'testrun'])
    expect(contextNoun('defects')).toBe('defects')
  })

  it('the closed vocabularies carry the server registry\u2019s law; title is a plain text field', () => {
    const groups = pickerGroups('defects', emptyRegistries)
    expect(groups[0]!.fields[0]).toEqual({ key: 'title', name: 'title', kind: 'text' })
    const status = groups[1]!.fields[0]!
    const category = groups[2]!.fields[0]!
    expect(status.values).toEqual(['new', 'known', 'fixed', 'verified', 'invalid'])
    expect(category.values).toEqual(['product', 'test', 'env', 'known'])
    expect(groups[3]!.fields[0]!.kind).toBe('text')
    expect(groups[4]!.fields[0]!.kind).toBe('text')
  })

  it('the Title group is the defects context\u2019s alone: no other context carries that group (the testrun grammar\u2019s own `title` is the Run group\u2019s run title)', () => {
    const registries: FieldRegistries = { labelKinds: [], propertyKeys: [] }
    for (const ctx of ['testruns', 'dashboard', 'dashboard-results', 'cases', 'case-history', 'run-results', 'run-history', 'compare'] as const) {
      expect(pickerGroups(ctx, registries).map((g) => g.key), ctx).not.toContain('title')
    }
    expect(pickerGroups('defects', registries).map((g) => g.key)).toEqual(['title', 'defect-status', 'defect-category', 'testcase', 'testrun'])
  })
})

// ── the lane + the feeds ────────────────────────────────────────────────────

describe('the registry filter beside the search', () => {
  it('the lane renders ONE bar: the structured filter IS the search (L28, L29)', async () => {
    const w = await mountDefects()
    const lane = w.findComponent(RegistryLane)
    // the text-mode shell is gone; ONE TorFilter rides the TorFilterBar
    expect(lane.find('[data-testid="defect-search-input"]').exists()).toBe(false)
    expect(lane.findAllComponents(TorFilter)).toHaveLength(1)
    expect(lane.find('[data-testid="tor-filter-bar"]').exists()).toBe(true)
    // its root carries the search slot's law: inside the bar's search row
    // (the `tor-filter-bar` testid is TorFilter's own inner bar; the
    // TorFilterBar primitive carries no testid: the lane's class finds it)
    const bar = lane.find('.rl-filterbar')
    expect(bar.find('[role="search"] [data-testid="tor-filter"]').exists()).toBe(true)
    // the bar's grammar hook: a bare word maps to its own title~= chip
    const input = bar.find('[data-testid="filter-input"]')
    await input.setValue('card form')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(routerReplace).toHaveBeenCalled()
    const last = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(last.query.filter).toBe('title~=card;title~=form')
    w.unmount()
  })

  it('a bare word\u2019s title~= chip is a KNOWN field: never the unknown-key mark (the S6b widening: filterContexts gains `title`)', async () => {
    // before the widening the defects context offered no `title`, so
    // every word the bar committed rendered `tok field unknown` with
    // the help icon and "Not defined in project settings" (the live
    // effect the first lane\u2019s report saw)
    routeQuery.filter = 'title~=card;title~=form'
    const w = await mountDefects()
    const chips = w.findAll('button.tok.field')
    expect(chips.map((c) => c.find('.fieldkey').text())).toEqual(['title', 'title'])
    for (const c of chips) {
      expect(c.classes()).not.toContain('unknown')
      expect(c.find('.tok-unknown').exists()).toBe(false)
      expect(c.attributes('title')).toBe('title. Shift-click to select for grouping')
    }
    expect(w.text()).not.toContain('Not defined in project settings')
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

  it('under a filter on another field only defect rows list (the filter speaks the defect grammar)', async () => {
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

  it('fix-registry-key-race: in the bar\u2019s 160 ms grace the letters are live — Escape, then j at once, moves the walk', async () => {
    const w = await mountDefects()
    const lane = w.findComponent(RegistryLane)
    const input = lane.get('[data-testid="filter-input"]')
    const rows = lane.findAll('[data-row-id]')
    expect(rows.length).toBeGreaterThan(1)
    // the walk stands on the first row (its open verb heard the focus)
    await rows[0]!.get('.dopen').trigger('focus')
    const store = useFilterEditStore()
    ;(input.element as HTMLInputElement).focus()
    await input.trigger('focusin')
    expect(store.editing, 'the focused bar is editing').toBe(true)
    expect(lane.vm.overlayOpen(), 'and has the keys').toBe(true)
    // Escape's road: the input blurs and the focus falls to the page (the
    // browser reports it as a focusout with no destination). The editing
    // state lingers its grace; the keys go with the focus
    await input.trigger('keydown', { key: 'Escape' })
    await input.trigger('focusout')
    expect(document.activeElement).not.toBe(input.element)
    expect(store.editing, 'the editing state lingers the grace').toBe(true)
    expect(lane.vm.overlayOpen(), 'the grace is no overlay').toBe(false)
    // j at once, as the page hears it: the surface binding is live
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j', bubbles: true }))
    await flushPromises()
    const held = document.activeElement?.closest('[data-row-id]')?.getAttribute('data-row-id') ?? null
    expect(held, 'j lands on the row after the cursor\u2019s').toBe(rows[1]!.attributes('data-row-id'))
    w.unmount()
  })
})
