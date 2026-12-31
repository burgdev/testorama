/**
 * THE WHOLE-SET CHIP LAW, LIVE (the owner round 2026-11-10, item 4):
 * every badge reads the envelopes' UNSEARCHED totals, so the counts
 * never narrow when another chip, the search, Category or Override
 * activates.
 *
 * The review round's MUST 1: the law had no LIVE test. The reviewer
 * mutated DefectsView (the open count fetch carried ?q= and openTotal
 * read the searched feed) and ALL 346 defects tests stayed green -
 * countForChip's unit test pins dead code (no production caller) and
 * the mounted quick-filter test never types a search. This spec is the
 * live pin: a MOUNTED view, a real typed search, the 300ms debounce
 * flushed, and the request SHAPES asserted against the mocked api
 * layer (the count fetches carry no narrowing key; the row feeds carry
 * the words as the filter's `title~=` terms).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
/** the address's query, as a cell's link names it */
const routeQuery = vi.hoisted(() => ({ value: {} as Record<string, string> }))
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: routeQuery.value }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

const now = Date.now()

function defect(id: string, title: string, state: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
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
    ...over,
  } as SignatureDefect
}

/** The whole sets: 2 open, 3 closed, 4 suggested, 2 muted - the badge
 *  numbers the law must hold through a search. */
const openDefects = [
  defect('d-new', 'login 500s', 'new'),
  defect('d-known', 'checkout flake', 'known'),
]
const closedDefects = [
  defect('d-fixed', 'old ssl issue', 'fixed'),
  defect('d-verified', 'null deref', 'verified'),
  defect('d-invalid', 'timeout storm', 'invalid'),
]
const suggestions: SignatureSuggestion[] = [
  { id: 'sug-1', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'assert', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  { id: 'sug-2', projectId: 'p1', kind: 'fingerprint', defectId: 'd-new', caseId: 'case-9', resultId: 'r2', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: "expected 'OK' got 'CARD_DECLINED'", occurrences: 2, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  { id: 'sug-3', projectId: 'p1', kind: 'scope', defectId: 'd-known', caseId: 'case-7', resultId: 'r3', category: 'infra', state: 'open', sampleStatus: 'broken', sampleMessage: 'conn refused', occurrences: 5, firstSeenAt: now - 7_200_000, lastSeenAt: now - 30_000 } as SignatureSuggestion,
  { id: 'sug-4', projectId: 'p1', kind: 'verify', defectId: 'd-fixed', caseId: 'case-2', resultId: 'r4', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'login 500s again', occurrences: 1, firstSeenAt: now - 500_000, lastSeenAt: now - 40_000 } as SignatureSuggestion,
]
const mutes: Mute[] = [
  { id: 'mu-1', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-new' },
  { id: 'mu-2', projectId: 'p1', caseId: 'case-3', caseName: 'Flaky search', reason: 'flaky infra', createdBy: 'tester', createdAt: now - 80_000, until: now + 500_000 },
]

/** the SERVER's answer per feed: searched defects feeds answer the
 *  searched set (a DIFFERENT total than the whole set - the number a
 *  mutant reading the searched feed would show), everything else
 *  answers its whole set */
function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

const searchedOpen = [openDefects[0]!] // 'login' matches d-new only
const OPEN_WHOLE = openDefects.length // 2
const OPEN_SEARCHED = searchedOpen.length // 1
const CLOSED_WHOLE = closedDefects.length // 3

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  routeQuery.value = {}
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, unknown> }) => {
    const method = o?.method ?? 'GET'
    const p = o?.params ?? {}
    // the queue endpoint answers state=dismissed with the DISMISSED set
    // only (the S3 second feed)
    if (path.endsWith('/triage/queue') && method === 'GET')
      return Promise.resolve(env(p.state === 'dismissed' ? [] : suggestions))
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(mutes))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (path.endsWith('/defects') && method === 'GET') {
      // the one bar's words ride the feeds as `title~=` terms (the same
      // predicate ?q= applies; add-ui-page-anatomy task 2.B)
      const q = typeof p.filter === 'string' ? /^title~=(.+)$/.exec(p.filter)?.[1] : undefined
      if (p.state === 'open') return Promise.resolve(env(q ? searchedOpen : openDefects, q ? OPEN_SEARCHED : OPEN_WHOLE))
      if (p.state === 'closed') return Promise.resolve(env(q ? [] : closedDefects, q ? 0 : CLOSED_WHOLE))
      return Promise.reject(new Error(`unmocked defects state ${String(p.state)}`))
    }
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
  sessionStorage.clear()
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
  await nextTick()
  return wrapper
}

/** the api calls since index n, as (path, params) pairs */
function callsSince(n: number) {
  return apiMock.mock.calls.slice(n).map((c: unknown[]) => {
    const o = (c[1] as { params?: Record<string, unknown> } | undefined) ?? {}
    return { path: String(c[0]), params: (o.params ?? {}) as Record<string, unknown> }
  })
}

/** the count fetch of one state: limit 1, whole-set purpose */
function countFetchOf(calls: ReturnType<typeof callsSince>, state: string) {
  return calls.find((c) => c.path.endsWith('/defects') && Number(c.params.limit) === 1 && c.params.state === state)
}

/** a row feed: the searched list carriers (limit 30 open, 60 closed) */
function rowFeedOf(calls: ReturnType<typeof callsSince>, state: string, limit: number) {
  return calls.find((c) => c.path.endsWith('/defects') && Number(c.params.limit) === limit && c.params.state === state)
}

function badgeOf(w: Awaited<ReturnType<typeof mountDefects>>, chip: string) {
  return w.find(`[data-testid="status-${chip}"] .chipbadge`).text()
}

describe('the whole-set chip law, live (MUST 1: the search never moves a badge)', () => {
  it('on mount: the two count fetches carry NO q, and Total is the sum of the four whole-set badges', async () => {
    const w = await mountDefects()
    // the badges read the envelopes' whole-set totals
    expect(badgeOf(w, 'open')).toBe('2')
    expect(badgeOf(w, 'closed')).toBe('3')
    expect(badgeOf(w, 'queue')).toBe('4')
    expect(badgeOf(w, 'muted')).toBe('2')
    // Total == the sum of the four, read off the DOM itself
    const four = ['open', 'closed', 'queue', 'muted'].map((c) => Number(badgeOf(w, c)))
    expect(four).toEqual([2, 3, 4, 2])
    expect(Number(w.find('[data-testid="status-total"] .chipbadge').text())).toBe(
      four.reduce((a, b) => a + b, 0),
    )
    // the count line carries the same whole-set numbers
    // the count line (through the pane header's count and meta, L34):
    // the total first, then the breakdown (design 5)
    // TorMetaLine separates the facts with its own element: the text
    // reads "11 defects·2 open·…", the separator's room is CSS
    // the lane breakdown LEFT the count line (unify-defects-runs-look, H2)
    expect(w.find('[data-testid="tor-pane-header-count"]').text()).toBe('11 defects')
    // the request shapes: the two limit-1 count fetches exist and
    // carry NO q (whole-set truth, never a searched count)
    const mounted = callsSince(0)
    const openCount = countFetchOf(mounted, 'open')
    const closedCount = countFetchOf(mounted, 'closed')
    expect(openCount).toBeTruthy()
    expect(closedCount).toBeTruthy()
    expect(openCount!.params.q).toBeUndefined()
    expect(closedCount!.params.q).toBeUndefined()
    // the queue/mutes feeds take no q either (their endpoints have none)
    const queueFeed = mounted.find((c) => c.path.endsWith('/triage/queue'))
    const mutesFeed = mounted.find((c) => c.path.endsWith('/mutes'))
    expect(queueFeed && queueFeed.params.q).toBeUndefined()
    expect(mutesFeed && mutesFeed.params.q).toBeUndefined()
    w.unmount()
  })

  // openspec fix-reader-visible-defects, item 4: an old link's word is a
  // term of the filter, so the law holds for it as for a typed one
  it('a ?q= link narrows the ROW feeds by the filter alone; every badge stays whole-set', async () => {
    routeQuery.value = { q: 'login' }
    const w = await mountDefects()
    const mounted = callsSince(0)
    expect(rowFeedOf(mounted, 'open', 30)!.params.filter).toBe('title~=login')
    expect(rowFeedOf(mounted, 'closed', 60)!.params.filter).toBe('title~=login')
    expect(mounted.filter((c) => c.params.q !== undefined)).toEqual([])
    expect(countFetchOf(mounted, 'open')!.params.filter).toBeUndefined()
    expect(countFetchOf(mounted, 'closed')!.params.filter).toBeUndefined()
    expect(['open', 'closed', 'queue', 'muted'].map((c) => badgeOf(w, c))).toEqual(['2', '3', '4', '2'])
    expect(routerReplace, 'arriving writes nothing').not.toHaveBeenCalled()
    w.unmount()
  })

  it('a typed search narrows the ROW feeds (they carry the title~= term) but the count fetches and every badge stay whole-set', async () => {
    const w = await mountDefects()
    const before = ['open', 'closed', 'queue', 'muted'].map((c) => badgeOf(w, c))
    expect(before).toEqual(['2', '3', '4', '2'])
    const mountedCalls = apiMock.mock.calls.length

    // type the word into the ONE bar and commit it (Enter: the rawGrammar
    // maps the bare word to its own title~= chip); flush the 300ms debounce
    vi.useFakeTimers()
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('login')
    await input.trigger('keydown', { key: 'Enter' })
    vi.advanceTimersByTime(300)
    await flushPromises()
    vi.useRealTimers()
    await nextTick()

    // the badges NEVER move: whole-set numbers under an active search
    expect(['open', 'closed', 'queue', 'muted'].map((c) => badgeOf(w, c))).toEqual(before)
    expect(Number(w.find('[data-testid="status-total"] .chipbadge').text())).toBe(11)
    // the lane breakdown LEFT the count line (unify-defects-runs-look, H2)
    expect(w.find('[data-testid="tor-pane-header-count"]').text()).toBe('11 defects')

    // the reload really happened and its shapes are the law:
    const reload = callsSince(mountedCalls)
    expect(reload.length).toBeGreaterThan(0)
    // 1. the count fetches STILL carry NO q (the whole-set truth -
    //    a mutant that wires ?q= into them fails HERE)
    const openCount = countFetchOf(reload, 'open')
    const closedCount = countFetchOf(reload, 'closed')
    expect(openCount).toBeTruthy()
    expect(closedCount).toBeTruthy()
    expect(openCount!.params.q).toBeUndefined()
    expect(closedCount!.params.q).toBeUndefined()
    expect(openCount!.params.filter).toBeUndefined()
    expect(closedCount!.params.filter).toBeUndefined()
    // 2. the ROW feeds DO carry the word as a title~= term (the list
    //    narrows server-side by the same predicate ?q= applies)
    expect(rowFeedOf(reload, 'open', 30)!.params.q).toBeUndefined()
    expect(rowFeedOf(reload, 'open', 30)!.params.filter).toBe('title~=login')
    expect(rowFeedOf(reload, 'closed', 60)!.params.filter).toBe('title~=login')
    // 3. the list narrowed to the searched server set (the searched
    //    totals differ from the whole set, so the badges above are not
    //    vacuous): d-new stays, d-known does not return
    expect(w.find('[data-defect="d-new"]').exists()).toBe(true)
    expect(w.find('[data-defect="d-known"]').exists()).toBe(false)
    w.unmount()
  })
})
