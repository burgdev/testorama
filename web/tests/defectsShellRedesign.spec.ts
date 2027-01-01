/**
 * The defects SHELL REDESIGN (openspec add-defect-view-refactoring
 * R2/D1): the run-report anatomy on the real DefectsView —
 *
 *   - the two-line LIST rows (A2): clamp law (the selected row never
 *     clamps), the meta line, the 60×14 sparkline from the batched
 *     timeline feed
 *   - the OVERVIEW pane when nothing is selected (the owner's ruling:
 *     an overview like a test run's, NOT the full table): stat strip,
 *     latest defects, the how-often plot, oldest open
 *   - the TABLE behind the "Table view" toggle (A1: all columns,
 *     Category and Age included, header-sortable) and the honest
 *     page-note (first N of total)
 *   - the sort menu (A2: the columns go away in split mode)
 *   - the right pane's pager (n / total + prev/next, ←/→)
 *
 * The ?tab= URL law (the composable's detail-tab key) lives in
 * defectsRoute.spec.ts with the real router; the detail tab bar's own
 * behavior is D2's defectsDetailTabs.spec.ts.
 *
 * The stubbed-router mounts mirror defectsWorkflows.spec (the view must
 * boot without a router plugin); the URL-law block uses the real route
 * table like defectsRoute.spec.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: {} }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import { usePrefsStore } from '@/stores/prefs'
import { T1_HOLD_MS } from '@/composables/useDeferredAction'
import { TIMELINE_IDS_CAP } from '@/components/defects/overview/defectOverview'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const now = Date.now()

function defect(id: string, title: string, state: string, over: Partial<Defect> = {}): SignatureDefect {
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
  }
}

const openDefects = [
  defect('d1', 'login 500s', 'new', { createdAt: now - 12 * 86_400_000 }), // the oldest open
  defect('d2', 'checkout flake', 'known', { lastOccurrenceAt: now - 5_000 }), // seen newest
  defect('d3', 'ssl handshake boom', 'fixed'),
]
const closedDefects = [defect('d9', 'old ssl issue', 'invalid')]

const suggestions: TriageSuggestion[] = []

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

const timelineBody = {
  data: {
    d1: [
      { at: now - 300_000, testrunId: 'run-1', runTitle: 'nightly #21', occurrences: 2, evidence: false },
      { at: now - 200_000, testrunId: 'run-2', runTitle: 'nightly #22', occurrences: 5, evidence: false },
      { at: now - 100_000, testrunId: 'run-3', runTitle: 'nightly #23', occurrences: 1, evidence: true },
    ],
    d2: [
      { at: now - 200_000, testrunId: 'run-2', runTitle: 'nightly #22', occurrences: 3, evidence: false },
    ],
    // d3: absent — no timeline, no sparkline (honest degradation)
  },
}

function mockApi(opts?: {
  openTotal?: number
  closedTotal?: number
  open?: SignatureDefect[]
  closed?: SignatureDefect[]
  mutes?: Mute[]
  timeline?: Record<string, { at: number; testrunId: string; runTitle?: string; occurrences: number; evidence?: boolean }[]>
  occurrences?: unknown
}) {
  const open = opts?.open ?? openDefects
  const closed = opts?.closed ?? closedDefects
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, string>; body?: { ids?: string[] } }) => {
    const method = o?.method ?? 'GET'
    const state = o?.params?.state
    // the one bar's words ride the feeds as `title~=` terms (the same
    // predicate ?q= applies); the mock reads either spelling
    const q = o?.params?.q ?? (/^title~=(.+)$/.exec(String(o?.params?.filter ?? ''))?.[1] ?? undefined)
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions))
    if (path.endsWith('/defects/timeline') && method === 'GET') {
      // the real endpoint answers only for the ids it was fed
      const body = opts?.timeline ? { data: opts.timeline } : timelineBody
      const fed = new Set(String(o?.params?.ids ?? '').split(','))
      const data = Object.fromEntries(
        Object.entries(body.data as Record<string, unknown>).filter(([id]) => fed.has(id)),
      )
      return Promise.resolve({ data })
    }
    if (path.endsWith('/defects') && method === 'GET') {
      // the server narrows EVERY defect feed by the word (title LIKE,
      // the same predicate for ?q= and the title~= filter): the mock
      // reads like it, so the client never has to filter a defect
      const byWord = <T extends { title: string }>(rows: T[]) => (q ? rows.filter((d) => d.title.includes(q)) : rows)
      if (state === 'closed') return Promise.resolve(env(byWord(closed), opts?.closedTotal))
      return Promise.resolve(env(byWord(open), opts?.openTotal))
    }
    if (path.endsWith('/defects/bulk') && method === 'POST')
      return Promise.resolve({ data: { applied: o?.body?.ids?.length ?? 0, failed: 0 } })
    if (path.endsWith('/mutes') && method === 'GET')
      return Promise.resolve(env(opts?.mutes ?? ([] as Mute[])))
    const m = /\/defects\/(d\d+)$/.exec(path)
    if (m && method === 'GET') {
      const d = [...open, ...closed].find((x) => x.id === m![1])
      if (d) return Promise.resolve(opts?.occurrences ?? detailBody(d))
    }
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(o?.params ?? {})}`))
  })
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  mockApi()
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
})

/** S4: the menus ride TorPopover — panels render at body level and
 *  close through a 120ms exit fade; settle before a reopen */
const settle = (ms = 170) => new Promise((r) => setTimeout(r, ms))

async function mountDefects(opts: { rebootPrefs?: boolean } = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  // the prefs engine's boot snapshot froze at import; a test that seeds
  // a stored pick in localStorage re-points the store at its prepared
  // world before the mount (the FrameV3 precedent)
  if (opts.rebootPrefs) usePrefsStore().reboot()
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

describe('the 36px list rows (V3-A R5, the TreeNodeRow anatomy)', () => {
  it('renders TWO-LINE li rows (fix-defect-surfaces-2: the owner: "better to use two lines for defects"); nothing is a table', async () => {
    const w = await mountDefects()
    // U1: the default is TOTAL — the merged list shows every loaded row
    // (3 defects + the closed page's d9 in this mock's universe)
    const rows = w.findAll('[data-testid="registry-list"] li[data-defect]')
    expect(rows).toHaveLength(4)
    expect(w.find('[data-testid="registry-list"] table').exists()).toBe(false)
    const first = w.find('[data-defect="d1"]')
    // LINE 1 the identity: the DFC short id chip (the ULID display law)
    // + the title
    expect(first.find('.idc').exists()).toBe(true)
    expect(first.find('.dname').text()).toContain('login 500s')
    // LINE 2 the facts: state · occurrences · last-seen · cases ·
    // category — the summary made VISIBLE (the owner's own list)
    const facts = first.find('.facts').text()
    expect(facts).toContain('4×')
    expect(facts).toContain('last seen')
    expect(facts).toContain('2 cases')
    expect(facts).toContain('assert')
    w.unmount()
  })

  it('one-line law: titles ellipsize on EVERY row (the selected row is no longer unclamped — the detail h1 carries the full title)', async () => {
    const w = await mountDefects()
    // no clamp class exists anywhere: single-line ellipsis is the law
    expect(w.find('[data-testid="registry-list"] .clamp').exists()).toBe(false)
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    // selected: still one line, still ellipsized (R13's band + ring
    // mark the selection; the full title always lives in the detail)
    expect(w.find('[data-defect="d1"] .dname').classes()).not.toContain('clamp')
    // fix-defect-list-ux: the two-lane order is the owner's ask 1 — the
    // badge + facts lane, then the title lane (still one ellipsized
    // line, never a clamp)
    // the row is TorListRow's (add-ui-page-anatomy task 2.B): the
    // parts are the primitive's lines, the open verb is stretched
    // over the row from the title slot
    const row = w.find('[data-defect="d1"]')
    const lines = row.findAll('.tor-list-row-line')
    expect(lines).toHaveLength(2)
    expect(lines[0]!.find('.idc').exists()).toBe(true)
    expect(lines[0]!.find('.facts').exists()).toBe(true)
    expect(lines[1]!.find('.dname').exists()).toBe(true)
    expect(row.find('.dopen').exists()).toBe(true)
    w.unmount()
  })

  it('sparklines ride the rows from the batched timeline feed; absent feed degrades to none', async () => {
    const w = await mountDefects()
    // one batched call, 30-run window, ids joined
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/defects/timeline'))
    expect(call).toBeTruthy()
    expect(call![1]?.params).toMatchObject({ runs: '30' })
    expect(String(call![1]?.params?.ids)).toContain('d1')
    expect(w.find('[data-defect="d1"]').find('[data-testid="defect-bars"]').exists()).toBe(true)
    expect(w.find('[data-defect="d2"]').find('[data-testid="defect-bars"]').exists()).toBe(true)
    // d3 has no timeline entry: no sparkline, no crash
    expect(w.find('[data-defect="d3"]').find('[data-testid="defect-bars"]').exists()).toBe(false)
    w.unmount()
  })

  it('the sort menu replaces the columns: item clicks sort, the active key is checked', async () => {
    const w = await mountDefects()
    // list mode: no column headers exist to sort by
    expect(w.find('.th-sort').exists()).toBe(false)
    expect(w.find('[data-testid="registry-sort"]').exists()).toBe(true)
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await nextTick()
    const sortItem = () => document.querySelector<HTMLElement>('[data-testid="registry-sort-occurrences"]')
    expect(sortItem()!.getAttribute('aria-checked')).toBe('false')
    sortItem()!.click()
    await flushPromises()
    // replace-written into the URL (not a push), and the rows follow
    expect(routerReplace).toHaveBeenCalled()
    const sortCall = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(sortCall.query.sort).toBe('occurrences:desc')
    expect(w.find('[data-testid="registry-sort"]').attributes('aria-label')).toBe('Sort: Occurrences, descending')
    // clicking the SAME key flips the direction (settle the exit fade
    // before the reopen)
    await settle()
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await nextTick()
    sortItem()!.click()
    await flushPromises()
    const flip = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(flip.query.sort).toBe('occurrences:asc')
    w.unmount()
  })
})

describe('the OVERVIEW pane (the owner ruling: overview, not the full table)', () => {
  it('renders when nothing is selected, with the clickable stat strip', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="defects-overview"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(false)
    expect(w.find('[data-testid="ov-open"]').text()).toContain('3')
    expect(w.find('[data-testid="ov-closed"]').text()).toContain('1')
    expect(w.find('[data-testid="ov-queue"]').text()).toContain('0')
    expect(w.find('[data-testid="ov-mutes"]').text()).toContain('0')
    // oldest open: d1, 12 days old, opens the defect
    expect(w.find('[data-testid="ov-oldest"]').text()).toContain('12d')
    await w.find('[data-testid="ov-oldest"]').trigger('click')
    await flushPromises()
    expect(routerPush).toHaveBeenCalled()
    const to = routerPush.mock.calls.at(-1)![0] as { params: Record<string, string> }
    expect(to.params.defectId).toBe('d1')
    w.unmount()
  })

  it('latest open defects: newest-seen first, two-line rows, click opens the defect', async () => {
    const w = await mountDefects()
    const latest = w.findAll('[data-testid^="ov-defect-"]')
    expect(latest.length).toBeGreaterThan(0)
    expect(latest[0]!.attributes('data-testid')).toBe('ov-defect-d2') // seen 20s ago, newest
    await latest[0]!.trigger('click')
    await flushPromises()
    const to = routerPush.mock.calls.at(-1)![0] as { params: Record<string, string> }
    expect(to.params.defectId).toBe('d2')
    w.unmount()
  })

  it('the how-often plot aggregates per run and a bar opens its run report', async () => {
    const w = await mountDefects()
    const plot = w.find('[data-testid="defect-bars-plot"]')
    expect(plot.exists()).toBe(true)
    // three firing runs in time order: run-1 (2×), run-2 (5× from d1 + 3×
    // from d2 = one aggregate bar of 8), run-3 (1×)
    const bars = plot.findAll('rect[data-testid="defect-bar"]')
    expect(bars).toHaveLength(3)
    const title = bars[1]!.find('title').text()
    expect(title).toContain('nightly #22')
    expect(title).toContain('8×')
    // the caption is ONE short sentence (m1, the sweep's polish wave):
    // "runs that fired" carries the evidence exclusion
    expect(w.find('[data-testid="ov-plot-cap"]').text()).toContain('most recent runs that fired')
    await bars[1]!.trigger('click')
    await flushPromises()
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'testrun-report', params: expect.objectContaining({ testrunId: 'run-2' }) }),
    )
    w.unmount()
  })

  it('stat targets: every number selects its chip and opens the full table (U3)', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="ov-closed"]').trigger('click')
    await flushPromises()
    // chip selected AND the full-width table shows
    expect(routerReplace).toHaveBeenCalled()
    expect(w.find('[data-testid="status-closed"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(true)
    expect(w.text()).toContain('old ssl issue')
    // back to the list: the toggle lives in the ⋯ menu since R8 (the
    // TorPopover panel renders at body level)
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await nextTick()
    ;(document.querySelector('[data-testid="view-list"]') as HTMLElement).click()
    await nextTick()
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(false)
    // the Suggested stat selects the suggested chip — this mock's queue
    // is empty, so the honest empty state names the composition (the
    // suggestions live in defectsUnifiedRegistry.spec's fixtures)
    await w.find('[data-testid="ov-queue"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-queue"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="defect-lane-empty"] .state-title').text()).toBe('No defects match this filter') // D20: one title for every filtered miss
    w.unmount()
  })

  it('the Mutes stat selects the muted chip; the mute detail carries the Demute verb (U2)', async () => {
    mockApi({
      mutes: [{ id: 'mu1', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'policy', createdBy: 'tester', createdAt: now, defectId: 'd1' }],
    })
    const w = await mountDefects()
    await w.find('[data-testid="ov-mutes"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="status-muted"]').attributes('aria-pressed')).toBe('true')
    // the merged registry lists the mute row; selecting it opens the
    // mute's detail, which carries Demute (the row itself is quiet
    // since R5: the report's rows carry no per-row verbs)
    expect(w.find('[data-mute="mu1"]').exists()).toBe(true)
    await w.find('[data-mute="mu1"] .dopen').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-view"][data-kind="mute"]').exists()).toBe(true)
    expect(w.find('[data-testid="mute-demute"]').text()).toBe('Demute')
    w.unmount()
  })

  it('honesty: the overview counts what it RENDERS; the registry lists them all (the first-page note retired, openspec unify-defects-runs-anatomy D18)', async () => {
    // 57 on the server: the old caption counted the fetched page (9) and
    // claimed "the table lists them all"
    const all = Array.from({ length: 57 }, (_, i) =>
      defect(`g${i + 1}`, `grief ${i + 1}`, 'new', { lastOccurrenceAt: now - i * 1000 }),
    )
    mockApi({ open: all, openTotal: 57 })
    const w = await mountDefects()
    expect(w.find('[data-testid="ov-open"]').text()).toContain('57')
    // the pane renders 8 of them — the caption counts those 8
    expect(w.findAll('[data-testid^="ov-defect-"]')).toHaveLength(8)
    const ovNote = w.find('[data-testid="ov-page-note"]')
    expect(ovNote.exists()).toBe(true)
    expect(ovNote.text()).toBe('showing the 8 most recent of 57 open defects.')
    expect(w.find('[data-testid="defects-overview"]').text()).not.toContain('lists them all')
    // the registry walks its pages and lists every one of the 57: no
    // "showing the first page" note on the Defects page any more (the
    // report's Defects tab, which passes no `walked`, keeps it)
    const listed = w.findAll('[data-testid="registry-list"] > [data-row-id]').map((r) => r.attributes('data-row-id'))
    for (let i = 1; i <= 57; i++) expect(listed).toContain(`g${i}`)
    expect(w.find('[data-testid="registry-page-note"]').exists()).toBe(false)
    expect(w.find('[data-testid="registry-walk-note"]').exists()).toBe(false)
    w.unmount()
  })

  it('the closed chip gets its own honest caption', async () => {
    mockApi({
      closed: [
        defect('c1', 'dead ssl', 'fixed'),
        defect('c2', 'stale flake', 'invalid', { updatedAt: now - 5_000 }),
      ],
      closedTotal: 12,
    })
    const w = await mountDefects()
    await w.find('[data-testid="status-closed"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defects-overview"]').text()).toContain('Recently closed defects')
    // 3 render: c1, c2, and d3 — the open page carries a fixed-state
    // defect and the state buckets apply client-side now (honest)
    expect(w.find('[data-testid="ov-page-note"]').text()).toBe('showing the 3 most recent of 12 closed defects.')
    w.unmount()
  })

  it('a selection from the OVERVIEW forces the list|detail split', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="ov-defect-d2"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('the table behind the ⋯ menu (A1 + R8: the full sortable table)', () => {
  it('Table view: all columns (Category, Age included) with sortable headers', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await nextTick()
    ;(document.querySelector('[data-testid="view-table"]') as HTMLElement).click()
    await nextTick()
    const table = w.find('[data-testid="registry-table"]')
    expect(table.exists()).toBe(true)
    expect(table.find('th[aria-sort]').exists()).toBe(true)
    expect(table.text()).toContain('Category')
    expect(table.text()).toContain('Age')
    // Age sorts oldest-first by default (the debt view)
    await table.findAll('th').find((th) => th.text().includes('Age'))!.find('button').trigger('click')
    await flushPromises()
    const sortCall = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(sortCall.query.sort).toBe('age:asc')
    // the first row is now the oldest defect
    expect(w.find('[data-testid="registry-table"] tbody tr').attributes('data-defect')).toBe('d1')
    // and the SAME header flips the direction (not the key)
    await table.findAll('th').find((th) => th.text().includes('Age'))!.find('button').trigger('click')
    await flushPromises()
    const flip = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(flip.query.sort).toBe('age:desc')
    w.unmount()
  })

  it('a selection from the table forces the split with the LIST anatomy; Back-sized toggle persists', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await nextTick()
    ;(document.querySelector('[data-testid="view-table"]') as HTMLElement).click()
    await nextTick()
    await w.find('[data-defect="d2"] .dopen').trigger('click')
    await flushPromises()
    // the split: right pane carries the detail + pager; the lane is the list
    expect(w.find('[data-testid="defect-right"]').exists()).toBe(true)
    expect(w.find('[data-testid="defect-view"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-list"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('the right pane pager (A1: prev/next + n / total over the filtered list)', () => {
  it('shows position, walks with buttons and ←/→, and the close button closes', async () => {
    const w = await mountDefects()
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    // the merged list: 4 rows in this mock (d1..d3 + the closed d9)
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('1 / 4')
    expect(w.find('[data-testid="defect-prev"]').attributes('disabled')).toBeDefined()
    await w.find('[data-testid="defect-next"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('2 / 4')
    // ←/→ inside the right pane walk the filtered list
    await w.find('[data-testid="defect-right"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('3 / 4')
    expect(w.find('[data-testid="defect-next"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-testid="defect-right"]').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('2 / 4')
    // close = Back semantics (the stubbed router keeps route.params
    // static; the real-router spec pins the pane closing on Back)
    await w.find('[data-testid="defect-close"]').trigger('click')
    await flushPromises()
    expect(routerPush).toHaveBeenCalledWith(expect.objectContaining({ name: 'defects' }))
    w.unmount()
  })

  it('the pager follows the FILTERED list (search narrows the total)', async () => {
    const w = await mountDefects()
    // the word goes into the ONE bar and commits as a title~= chip
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('login')
    await input.trigger('keydown', { key: 'Enter' })
    // the debounced reload lands the filtered page
    await vi.waitFor(async () => {
      await flushPromises()
      expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects') && c[1]?.params?.filter === 'title~=login')).toBe(true)
    })
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-pager-pos"]').text()).toBe('1 / 1')
    expect(w.find('[data-testid="defect-next"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })
})

describe('the batched timeline feed (S0): the 50-id cap + the memoized refetch', () => {
  it('feeds only the first 50 ids in the current sort; the caption counts the FED set, never the page', async () => {
    const many = Array.from({ length: 55 }, (_, i) =>
      defect(`t${i}`, `cap grief ${i}`, 'new', { lastOccurrenceAt: now - i * 1000 }),
    )
    // t0 is fed (first 50 in the default updated:desc + id-asc tiebreak),
    // t54 is beyond the cap: only t0's run may aggregate into the plot
    mockApi({
      open: many,
      closed: [],
      timeline: {
        t0: [{ at: now - 1000, testrunId: 'run-1', runTitle: 'nightly #21', occurrences: 2 }],
        t54: [{ at: now - 2000, testrunId: 'run-2', runTitle: 'nightly #22', occurrences: 7 }],
      },
    })
    const w = await mountDefects()
    const call = apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/defects/timeline')).at(-1)!
    const fed = String(call![1]?.params?.ids).split(',')
    expect(fed).toHaveLength(TIMELINE_IDS_CAP)
    expect(fed).toContain('t0')
    expect(fed).not.toContain('t54')
    // the caption says the counted set beside the whole: the ids the read
    // asked for, not the keys of its answer (openspec
    // fix-false-claims-rest, R2)
    const cap = w.find('[data-testid="ov-plot-cap"]')
    expect(cap.text()).toContain(`across ${TIMELINE_IDS_CAP} of 55 open defects.`)
    // and the plot aggregates only the fed ids (t54's run-2 never lands)
    const bars = w.find('[data-testid="defect-bars-plot"]').findAll('rect[data-testid="defect-bar"]')
    expect(bars).toHaveLength(1)
    w.unmount()
  })

  it('a re-sort with the same id set does NOT refire the fetch (memoized by set)', async () => {
    const w = await mountDefects()
    const count = () => apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/defects/timeline')).length
    expect(count()).toBe(1) // the initial feed
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await nextTick()
    ;(document.querySelector('[data-testid="registry-sort-occurrences"]') as HTMLElement).click()
    await flushPromises()
    // same 3 ids, merely reordered: the endpoint stays quiet
    expect(count()).toBe(1)
    w.unmount()
  })
})

describe('the sort menu keyboard law (A2: role=menu means arrows + focus return)', () => {
  it('opens focused on the checked item; ArrowDown/ArrowUp rove with wrap; Escape closes AND returns focus', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await nextTick()
    await nextTick() // the open watcher focuses via nextTick
    const item = (id: string) => document.querySelector<HTMLElement>(`[data-testid="registry-sort-${id}"]`)
    // focus entered the menu on the checked item (the default sort: updated)
    expect(document.activeElement).toBe(item('updated'))
    // updated is the LAST key: ArrowDown walks into the direction pair,
    // then wraps to the first key (lastFound); a further one walks to
    // occurrences
    item('updated')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    expect(document.activeElement).toBe(item('dir-desc'))
    item('dir-desc')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    expect(document.activeElement).toBe(item('dir-asc'))
    item('dir-asc')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    expect(document.activeElement).toBe(item('lastFound'))
    item('lastFound')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    expect(document.activeElement).toBe(item('occurrences'))
    // Escape (the stack's one owner) closes the menu and hands focus
    // back to the sort button; the panel rides its exit fade
    item('occurrences')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(document.querySelector('[data-testid="registry-sort-updated"]')).toBeNull()
    expect(document.activeElement).toBe(w.find('[data-testid="registry-sort"]').element)
    w.unmount()
  })
})

describe('the bulk bar from select-all (§1.3: T1 below the threshold)', () => {
  it('select-all arms the bar; Acknowledge applies optimistically, holds, then sends once with every id', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="bulk-all"]').setValue(true)
    await nextTick()
    expect(w.find('[data-testid="bulk-bar"]').text()).toContain('4 selected')
    // fake timers BEFORE the click: the T1 hold is a setTimeout created
    // at defer() time — it must be armed on the fake clock
    vi.useFakeTimers()
    await w.find('[data-testid="bulk-known"]').trigger('click')
    await flushPromises()
    // T1: optimistic state move on every row, nothing on the wire yet
    // (the status glyph carries the state: icon + color + label, U1)
    const glyphs = w.findAll('[data-testid="registry-list"] [data-glyph]')
    expect(glyphs).toHaveLength(4)
    expect(glyphs.every((c) => c.attributes('data-glyph') === 'known')).toBe(true)
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/defects/bulk'))).toBe(false)
    // the 6 s hold elapses: exactly one send, every id
    vi.advanceTimersByTime(T1_HOLD_MS)
    await flushPromises()
    vi.useRealTimers()
    const bulk = apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/defects/bulk'))
    expect(bulk).toHaveLength(1)
    expect(bulk[0]![1]).toMatchObject({
      method: 'POST',
      body: { ids: ['d1', 'd2', 'd3', 'd9'], action: 'transition', to: 'known' },
    })
    w.unmount()
  })
})

describe('the split width on load (V3-A R3: the report px model, key tor.defects.listWidth)', () => {
  // live-only states noted for the record: the 240px/560px list bounds
  // and the container-query sparkline drop (<420px pane) need a real
  // layout engine — jsdom can only pin the clamp math itself
  it('clamps a saved out-of-bounds width on mount, exactly as a resize would', async () => {
    // 900px was savable at a wider window; in jsdom clientWidth is 0,
    // so the bounds fall back to the innerWidth model: max = 560.
    // The divider's aria-valuenow carries the clamped PX width (the
    // v-bind CSS var itself needs a real style engine; live-only).
    // The stored pick is the DEVICE PREF `split.defects` in the prefs
    // store's bucket (fix-web-red-set row 99's cause: the row seeded the
    // legacy `tor.defects.listWidth` key, which the product no longer
    // reads; the way the product stores it, as defectsFrameV3 does)
    localStorage.setItem(
      'testorama.prefs.v1:device',
      JSON.stringify({ v: 1, values: { 'split.defects': 900 }, pending: {} }),
    )
    const w = await mountDefects({ rebootPrefs: true })
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('560')
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuemin')).toBe('240')
    w.unmount()
  })

  it('the default is the report law: clamp(340px, 30% of the pane, 460px)', async () => {
    const w = await mountDefects()
    // fix-case-view-parity P0-3: the shared useSplitWidth model — the
    // jsdom fallback is the WINDOW (1024): 30% = 307, lifted to 340
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('340')
    w.unmount()
  })
})
