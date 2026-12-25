/**
 * Component tests for the D2 detail tabs (openspec
 * add-defect-view-refactoring, redesign A3-A7):
 * - the tab bar per the ComposedResultDetail rules: five tabs,
 *   role=tab semantics, empty tabs disabled, Counter counts;
 * - `?tab=` replace-writes, deep-link init, and the triager law:
 *   the tab is KEPT across defect selection;
 * - the Closes-when sentence (A5) per policy mode + the Edit popover;
 * - the action bar per state (A4): one primary verb + the
 *   Change-state menu holding the remaining allowed transitions;
 * - the Overview's result links (A6): case name → #rid result link,
 *   RUN- short id → the run, run title tail, full id in title;
 * - the Runs tab (A7): occurrences grouped by run, the
 *   "n of M failed with this defect" sentence degrading without D0's
 *   runTotal, the changed tag, Load more.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { NSelect } from 'naive-ui'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import DefectView from '@/components/defects/DefectView.vue'
import type { Mute } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

/** the Overview tab's source (vitest stubs SFC styles: read the bytes
 *  off disk, the scrollLaw.spec precedent) */
const OverviewTabRaw = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'defects', 'tabs', 'OverviewTab.vue'),
  'utf8',
)

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

// the router stub: a REACTIVE route object tests can pre-seed (deep
// links) and MUTATE mid-test (Back/Forward — the ?tab= watcher must
// answer a dropped key) plus a replace spy for the ?tab= law
const routeState = reactive({
  params: { spaceId: 'general', project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerReplace = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: routerReplace, push: vi.fn() }),
}))

const now = Date.now()

function defect(id: string, state: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title: 'login 500s',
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

/** the mutable detail response the mock serves (tests override) */
let detailOver: Record<string, unknown> = {}
/** fields merged into the served defect (state, occurrences, …) */
let defectOver: Partial<SignatureDefect> = {}

function detailBody(d: SignatureDefect) {
  return {
    data: {
      defect: d,
      links: [
        { caseId: 'case-1', fullName: 'Login flow', createdAt: now },
        { caseId: 'case-2', fullName: 'Payments flow', createdAt: now },
      ],
      occurrences: [
        { resultId: 'rid-old', caseId: 'case-1', testrunId: 'run_01M6VZA2NM02VB4BP69AAAAAAA', status: 'failed', createdAt: now - 50_000 },
        { resultId: 'rid-new', caseId: 'case-1', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', status: 'failed', createdAt: now - 10_000 },
      ],
      mutes: [] as Mute[],
      resolutionPolicy: {
        policy: { mode: 'occurrence', n: 3, withinDays: 0 },
        source: 'project',
        fields: {},
      },
      ...detailOver,
    },
  }
}

/** the enriched A6 rows (asc = created-from, desc = last-found) */
const END_ROWS = {
  asc: {
    resultId: 'rid-old',
    testrunId: 'run_01M6VZA2NM02VB4BP69AAAAAAA',
    caseId: 'case-1',
    caseName: 'test_login_fails',
    runTitle: 'Python demo suite #25',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 1200,
    createdAt: now - 300_000,
  },
  desc: {
    resultId: 'rid-new',
    testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7',
    caseId: 'case-1',
    caseName: 'test_login_fails',
    runTitle: 'Python demo suite #31',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: true,
    durationMs: 900,
    createdAt: now - 10_000,
  },
}

const RESULT_DOC = { error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } }

const OCCURRENCE_PAGE = {
  data: [
    { ...END_ROWS.desc, runTotal: null },
    {
      resultId: 'rid-mid',
      testrunId: 'run_01M6VZA2NM02VB4BP69AAAAAAA',
      caseId: 'case-1',
      caseName: 'test_login_fails',
      runTitle: 'Python demo suite #25',
      branch: 'main',
      status: 'failed',
      messageFirstLine: 'expected 200, got 500',
      bodyDiffers: false,
      durationMs: 1100,
      createdAt: now - 300_000,
      runTotal: null,
    },
  ],
  links: { next: '' },
  page: { limit: 50, offset: 0, total: 2 },
}

const ACTIVITY = {
  data: [
    { id: 'a1', actor: 'user:u1', note: '"login 500s" acknowledged.', createdAt: now - 5_000 },
    { id: 'a2', actor: 'system', note: 'occurrence attached from RUN-…', resultId: 'rid-new', createdAt: now - 60_000 },
  ],
  page: { limit: 50, offset: 0, total: 2 },
}
const ACTIVITY_EMPTY = { data: [], page: { limit: 50, offset: 0, total: 0 } }

/** defects whose activity feed is empty (the staleness tests) */
let emptyActivityIds = new Set<string>()

beforeEach(() => {
  apiMock.mockReset()
  routerReplace.mockReset()
  routeState.query = {}
  detailOver = {}
  defectOver = {}
  emptyActivityIds = new Set()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
      const id = path.split('/').pop()!
      return Promise.resolve(detailBody({ ...defect(id, detailState(id)), ...defectOver }))
    }
    if (path.endsWith('/occurrences') && method === 'GET') {
      // the enriched A6 rows (limit-1 asc/desc) and the Runs tab page
      const order = opts?.params?.order
      if (Number(opts?.params?.limit) === 1)
        return Promise.resolve({ data: [order === 'asc' ? END_ROWS.asc : END_ROWS.desc] })
      return Promise.resolve(OCCURRENCE_PAGE)
    }
    if (path.endsWith('/timeline') && method === 'GET')
      return Promise.resolve({
        data: [
          { testrunId: 'run_01M6VZA2NM02VB4BP69AAAAAAA', runTitle: 'Python demo suite #25', branch: 'main', at: now - 300_000, occurrences: 1, evidence: false },
          { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', runTitle: 'Python demo suite #31', branch: 'main', at: now - 10_000, occurrences: 1, evidence: true },
        ],
      })
    if (/\/results\/[^/]+\/document$/.test(path)) return Promise.resolve(RESULT_DOC)
    if (path.endsWith('/activity') && method === 'GET') {
      const id = path.split('/').at(-2)!
      return Promise.resolve(emptyActivityIds.has(id) ? ACTIVITY_EMPTY : ACTIVITY)
    }
    if (/\/resolution-policy$/.test(path) && (method === 'DELETE' || method === 'PUT'))
      return Promise.resolve({ data: {} })
    if (/\/defects\/d\d+$/.test(path) && method === 'PATCH') return Promise.resolve({ data: {} })
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(opts?.params ?? {})}`))
  })
})

/** which state the mock serves per defect id */
function detailState(id: string): string {
  if (id === 'd2') return 'known'
  if (id === 'd3') return 'fixed'
  if (id === 'd4') return 'verified'
  if (id === 'd5') return 'invalid'
  return 'new'
}

afterEach(() => {
  document.body.innerHTML = ''
})

async function selectDefect(wrapper: Awaited<ReturnType<typeof mountDetail>>, id: string) {
  await wrapper.setProps({ defectId: id } as never)
}

async function mountDetail(defectId = 'd1', extra: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(DefectView, {
    props: {
      project: 'p1',
      defectId,
      rows: [],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
      ...extra,
    },
    global: {
      plugins: [pinia],
      components: {
        RouterLink: {
          props: ['to'],
          // string tos render as href; object tos carry their truth in
          // data-to for assertions
          template:
            '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
        },
        NSelect,
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

describe('the tab bar (ComposedResultDetail rules + the triager law)', () => {
  it('six tabs; Overview default; switching replaces ?tab= and the panel', async () => {
    const wrapper = await mountDetail()
    for (const t of ['overview', 'testruns', 'testcases', 'links', 'signature', 'activity']) {
      const el = wrapper.find(`[data-testid="detail-tab-${t}"]`)
      expect(el.exists()).toBe(true)
      expect(el.attributes('role')).toBe('tab')
      // R11: every tab carries its icon — the report's strip grammar
      expect(el.find('.tab-icon').exists(), t).toBe(true)
    }
    // R12: the body wears the SHARED tabpanel class (the chrome both
    // surfaces compile from one sheet)
    expect(wrapper.find('[data-testid="detail-tab-panel-overview"]').classes()).toContain('tabpanel')
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="detail-tab-panel-overview"]').exists()).toBe(true)
    // switch to Runs: replace-written, panel swaps
    routerReplace.mockClear()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="detail-tab-panel-testruns"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="runs-tab"]').exists()).toBe(true)
    expect(routerReplace).toHaveBeenCalledWith({ query: { tab: 'testruns' } })
    // back to Overview: the key drops (never ?tab=overview)
    await wrapper.find('[data-testid="detail-tab-overview"]').trigger('click')
    expect(routerReplace).toHaveBeenLastCalledWith({ query: {} })
    wrapper.unmount()
  })

  it('the tab is KEPT across defect selection (the triager law)', async () => {
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    expect(wrapper.find('[data-testid="detail-tab-panel-testcases"]').exists()).toBe(true)
    routerReplace.mockClear()
    await selectDefect(wrapper, 'd2')
    await flushPromises()
    await flushPromises()
    // still Cases, on the new defect — no rewrite needed
    expect(wrapper.find('[data-testid="detail-tab-testcases"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="cases-tab"]').exists()).toBe(true)
    expect(routerReplace).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('a ?tab= deep link opens on that tab', async () => {
    routeState.query = { tab: 'activity' }
    const wrapper = await mountDetail()
    expect(wrapper.find('[data-testid="detail-tab-activity"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="activity-row-a1"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('Back/Forward drives the tab: a MISSING ?tab= means Overview; a v1 name migrates', async () => {
    // a v1 deep link (?tab=runs) migrates to its v2 home (Test runs)
    routeState.query = { tab: 'runs' }
    const wrapper = await mountDetail()
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('aria-selected')).toBe('true')
    // Back to the no-tab URL: Overview must activate (never the stale
    // old tab while the URL says Overview)
    routeState.query = {}
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="detail-tab-panel-overview"]').exists()).toBe(true)
    // Forward: the v2 key returns and re-activates Test runs
    routeState.query = { tab: 'testruns' }
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('aria-selected')).toBe('true')
    // an unknown key degrades to Overview the same way
    routeState.query = { tab: 'garbage' }
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })

  it('empty tabs are disabled (occurrences 0, no cases); Overview never', async () => {
    defectOver = { occurrences: 0 }
    detailOver = { occurrences: [], links: [] }
    const wrapper = await mountDetail('d1')
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="detail-tab-testcases"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('an active tab that empties on SELECT falls back to Overview (cases AND runs)', async () => {
    const wrapper = await mountDetail('d1')
    // cases: switch to a defect whose detail carries zero links — the
    // tab empties while active and must not stay selected
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    expect(wrapper.find('[data-testid="detail-tab-panel-testcases"]').exists()).toBe(true)
    detailOver = { links: [], occurrences: [] }
    defectOver = { occurrences: 0 }
    await selectDefect(wrapper, 'd2')
    await flushPromises()
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-testcases"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    // runs: same law on the occurrence count — select onto a defect
    // with zero occurrences while Runs is the kept tab
    defectOver = {}
    detailOver = {}
    await selectDefect(wrapper, 'd1')
    await flushPromises()
    await flushPromises()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    expect(wrapper.find('[data-testid="detail-tab-panel-testruns"]').exists()).toBe(true)
    detailOver = { links: [], occurrences: [] }
    defectOver = { occurrences: 0 }
    await selectDefect(wrapper, 'd2')
    await flushPromises()
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })
})

describe('the tablist keyboard (the audit\'s tabs pattern: arrows select)', () => {
  it('Left/Right move focus AND select, wrapping at the ends; the selected tab is the tab stop', async () => {
    const wrapper = await mountDetail()
    const overview = wrapper.find('[data-testid="detail-tab-overview"]')
    // roving tabindex: the selected tab is the one Tab stop
    expect(overview.attributes('tabindex')).toBe('0')
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('tabindex')).toBe('-1')
    await overview.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('tabindex')).toBe('0')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('detail-tab-testruns')
    expect(routerReplace).toHaveBeenLastCalledWith({ query: { tab: 'testruns' } })
    // Left returns to Overview
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('detail-tab-overview')
    // wrap: Left from Overview lands on the LAST tab, Right from it back
    await wrapper.find('[data-testid="detail-tab-overview"]').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-activity"]').attributes('aria-selected')).toBe('true')
    await wrapper.find('[data-testid="detail-tab-activity"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })

  it('Home/End jump to the first/last tab', async () => {
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-overview"]').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('detail-tab-overview')
    await wrapper.find('[data-testid="detail-tab-overview"]').trigger('keydown', { key: 'End' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-activity"]').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('detail-tab-activity')
    wrapper.unmount()
  })

  it('arrow keys skip disabled tabs (never select, never focus them)', async () => {
    defectOver = { occurrences: 0 }
    detailOver = { occurrences: [], links: [] }
    const wrapper = await mountDetail('d1')
    expect(wrapper.find('[data-testid="detail-tab-testruns"]').attributes('disabled')).toBeDefined()
    await wrapper.find('[data-testid="detail-tab-overview"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    // Test runs + Test cases are empty: Right lands on Links (always
    // enabled for defects: the teaching empty state is its content)
    expect(wrapper.find('[data-testid="detail-tab-links"]').attributes('aria-selected')).toBe('true')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('detail-tab-links')
    // End still reaches the LAST tab (activity: always enabled, Q8)
    await wrapper.find('[data-testid="detail-tab-links"]').trigger('keydown', { key: 'End' })
    await flushPromises()
    expect(wrapper.find('[data-testid="detail-tab-activity"]').attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })
})

describe('Activity availability is per defect (no stale totals across selection)', () => {
  it("empty-activity A → B (has activity): A shows the honest empty state (never a disabled tab), B opens its feed", async () => {
    emptyActivityIds = new Set(['d1'])
    const wrapper = await mountDetail('d1')
    // open Activity on A: the empty feed loads and the tab SHOWS the
    // honest empty state — Q8 ruling: NEVER a disabled tab, never a
    // fallback off the selected tab
    await wrapper.find('[data-testid="detail-tab-activity"]').trigger('click')
    await flushPromises()
    const tabA = wrapper.find('[data-testid="detail-tab-activity"]')
    expect(tabA.attributes('disabled')).toBeUndefined()
    expect(tabA.attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="activity-tab"]').text()).toContain('No triage actions recorded yet')
    // switch to B: availability must reset with the selection (a stale
    // 0 would keep B's Activity empty forever)
    await selectDefect(wrapper, 'd2')
    await flushPromises()
    await flushPromises()
    const tab = wrapper.find('[data-testid="detail-tab-activity"]')
    expect(tab.attributes('disabled')).toBeUndefined()
    await tab.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="activity-row-a1"]').exists()).toBe(true)
    // the badge carries B's own total (the Counter island's text; the
    // tab's icon island renders no numerals)
    expect(tab.findAll('.preact-island').some((i) => i.text().includes('2'))).toBe(true)
    wrapper.unmount()
  })

  it('has-activity A → empty B (tab not mounted): no stale badge survives the switch', async () => {
    emptyActivityIds = new Set(['d3'])
    const wrapper = await mountDetail('d1')
    // load A's Activity total, then leave the tab (unmounted = the
    // stale-badge path)
    await wrapper.find('[data-testid="detail-tab-activity"]').trigger('click')
    await flushPromises()
    expect(
      wrapper.find('[data-testid="detail-tab-activity"]').findAll('.preact-island').some((i) => i.text().includes('2')),
    ).toBe(true)
    await wrapper.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await flushPromises()
    // switch to the empty defect: no stale non-zero badge may render,
    // and unknown is not empty (the tab stays openable)
    await selectDefect(wrapper, 'd3')
    await flushPromises()
    await flushPromises()
    const tab = wrapper.find('[data-testid="detail-tab-activity"]')
    // no stale non-zero COUNTER may render (the icon island always
    // renders; only the Counter carries numerals)
    expect(tab.findAll('.preact-island').some((i) => /\d/.test(i.text()))).toBe(false)
    expect(tab.attributes('disabled')).toBeUndefined()
    // opening it loads B's own empty feed: the honest empty state, the
    // tab STAYS selected (Q8: never a disabled tab)
    await tab.trigger('click')
    await flushPromises()
    expect(tab.attributes('disabled')).toBeUndefined()
    expect(tab.attributes('aria-selected')).toBe('true')
    expect(wrapper.find('[data-testid="activity-tab"]').text()).toContain('No triage actions recorded yet')
    wrapper.unmount()
  })
})

describe('the Closes-when sentence (A5: plain sentences, renamed from Verification)', () => {
  // [name, policy, the design's exact sentence, the exact source tail
  // (null = none renders)]
  const CASES: [string, unknown, string, string | null][] = [
    [
      'occurrence, project default',
      { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'project', fields: {} },
      'Closes after 3 green runs in a row of its cases.',
      'Project default.',
    ],
    [
      'occurrence with a bound (the bound joins the sentence)',
      { policy: { mode: 'occurrence', n: 3, withinDays: 14 }, source: 'default', fields: {} },
      'Closes after 3 green runs in a row of its cases within 14 days.',
      'Built-in default.',
    ],
    [
      'quiet window',
      { policy: { mode: 'quietWindow', n: null, withinDays: 7 }, source: 'global', fields: {} },
      'Closes after 7 days without this failure.',
      'Global default.',
    ],
    [
      'quiet window, 0 days (honest number, never "several")',
      { policy: { mode: 'quietWindow', n: null, withinDays: 0 }, source: 'project', fields: {} },
      'Closes after 0 days without this failure.',
      'Project default.',
    ],
    [
      'manual',
      { policy: { mode: 'manual', n: null, withinDays: 0 }, source: 'override', fields: {} },
      'Closes only when someone verifies it.',
      'This defect.',
    ],
    [
      'exempt (a human reopen is no plane\'s default: the sentence stands alone)',
      { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'project', fields: {}, exempt: true },
      'Auto-close is off: a person reopened it. Verify or invalidate to end this.',
      null,
    ],
  ]
  for (const [name, policy, sentence, tail] of CASES) {
    it(`${name}`, async () => {
      detailOver = { resolutionPolicy: policy }
      const wrapper = await mountDetail()
      const section = wrapper.find('[data-testid="overview-closes-when"]')
      expect(section.exists()).toBe(true)
      // the old mechanism name is gone from the label
      expect(section.find('h3').text()).toBe('Closes when')
      // the design's exact sentence per mode (copy snapshot)
      const text = section.find('.ov-sentence').text()
      expect(text).toBe(tail ? `${sentence} ${tail}` : sentence)
      expect(text).not.toContain('Within ') // the bound is never its own sentence
      expect(text).not.toContain('several') // 0 days is honest
      if (!tail) expect(text).not.toContain('default') // exempt carries no source
      wrapper.unmount()
    })
  }

  it('the Edit popover holds the override fields with "Use project default" (not "Inherit")', async () => {
    defectOver = { resolutionOverride: { mode: 'occurrence', n: 5 } }
    detailOver = {
      resolutionPolicy: { policy: { mode: 'occurrence', n: 5, withinDays: 0 }, source: 'override', fields: {} },
    }
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="closes-when-edit"]').trigger('click')
    const pop = wrapper.find('.ov-pop')
    expect(pop.exists()).toBe(true)
    expect(pop.text()).toContain('This defect')
    // the reset verb is the select's explicit first option (A5: "Use
    // project default" replaces "Inherit") and Save carries it (below)
    const sel = pop.findComponent(NSelect)
    expect(sel.exists()).toBe(true)
    const labels = (sel.props('options') as { label: string }[]).map((o) => o.label)
    expect(labels).toContain('Use project default')
    expect(labels).not.toContain('Inherit')
    // the select renders the CURRENT override, not the default
    expect(sel.props('value')).toBe('occurrence')
    expect(pop.find('[data-testid="resolution-override-save"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('Save with "Use project default" selected issues the DELETE (the API\'s one clear)', async () => {
    defectOver = { resolutionOverride: { mode: 'occurrence', n: 5 } }
    detailOver = {
      resolutionPolicy: { policy: { mode: 'occurrence', n: 5, withinDays: 0 }, source: 'override', fields: {} },
    }
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="closes-when-edit"]').trigger('click')
    wrapper.findComponent(NSelect).vm.$emit('update:value', '')
    await flushPromises()
    const save = wrapper.find('[data-testid="resolution-override-save"]')
    // an explicit change: Save is armed (a leftover-fields PUT is the
    // bug this replaces)
    expect(save.attributes('disabled')).toBeUndefined()
    apiMock.mockClear()
    await save.trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).endsWith('/resolution-policy'))
    expect(call).toBeDefined()
    expect(call![1]).toMatchObject({ method: 'DELETE' })
    expect(apiMock.mock.calls.some((c) => String(c[0]).endsWith('/resolution-policy') && (c[1] as { method?: string }).method === 'PUT')).toBe(false)
    wrapper.unmount()
  })

  it('Save with a mode sends only that mode\'s fields (no leftovers from the old override)', async () => {
    defectOver = { resolutionOverride: { mode: 'occurrence', n: 5 } }
    detailOver = {
      resolutionPolicy: { policy: { mode: 'occurrence', n: 5, withinDays: 0 }, source: 'override', fields: {} },
    }
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="closes-when-edit"]').trigger('click')
    wrapper.findComponent(NSelect).vm.$emit('update:value', 'quietWindow')
    await flushPromises()
    await wrapper.find('input[aria-label="Quiet window days for this defect"]').setValue('7')
    await wrapper.find('[data-testid="resolution-override-save"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => String(c[0]).endsWith('/resolution-policy') && (c[1] as { method?: string }).method === 'PUT',
    )
    expect(call).toBeDefined()
    expect(call![1]).toMatchObject({ method: 'PUT', body: { mode: 'quietWindow', withinDays: 7 } })
    expect((call![1] as { body?: Record<string, unknown> }).body?.n).toBeUndefined()
    wrapper.unmount()
  })
})

describe('the action row per state (V3 §3.2/§3.3: one primary + the path popover)', () => {
  // [state, id, primary verb, menu verbs, the full rendered action set]
  const CASES: [string, string, string, string[], string[]][] = [
    ['new', 'd1', 'Acknowledge', ['Close as fixed now', 'Close as not a defect'], ['known', 'verified', 'invalid']],
    ['known', 'd2', 'Mark fixed', ['Close as fixed now', 'Close as not a defect'], ['fixed', 'verified', 'invalid']],
    ['fixed', 'd3', 'Close as fixed', ['Reopen', 'Close as not a defect'], ['verified', 'known', 'invalid']],
    ['verified', 'd4', 'Reopen', ['Close as not a defect'], ['known', 'invalid']],
    ['invalid', 'd5', 'Reopen', ['Close as fixed now'], ['new', 'verified']],
  ]
  for (const [state, id, primary, menu, rendered] of CASES) {
    it(`${state}: primary "${primary}" + menu [${menu.join(', ')}]; unreachable moves absent`, async () => {
      const wrapper = await mountDetail(id)
      const bar = wrapper.find('[data-testid="defect-view"]')
      const primaryBtn = bar.find('button[data-testid^="action-"].primary')
      expect(primaryBtn.text()).toBe(primary)
      const items = bar.findAll('[data-testid="change-state-menu"] button[data-testid^="action-"]')
      // the popover items carry their consequence line too: the VERB is
      // the head (a menuitem reads verb + consequence via describedby)
      expect(items.map((x) => x.find('.state-item-verb').text())).toEqual(menu)
      // every T2 destination carries its confirming tag (§3.4)
      expect(items.every((x) => x.attributes('role') === 'menuitem')).toBe(true)
      expect(
        items.every((x) => x.find('.state-item-why').text().length > 0),
      ).toBe(true)
      // the old stepper honesty law, relocated to the bar: every
      // UNREACHABLE move is absent everywhere (never greyed) — the
      // rendered set is exactly primary ∪ menu
      const all = bar
        .findAll('button[data-testid^="action-"]')
        .map((b) => b.attributes('data-testid')!.slice('action-'.length))
        .filter((s) => ['new', 'known', 'fixed', 'verified', 'invalid'].includes(s))
      expect([...new Set(all)].sort()).toEqual([...rendered].sort())
      wrapper.unmount()
    })
  }

  it('Compare occurrences links to the full-view compare route', async () => {
    const wrapper = await mountDetail()
    const link = wrapper.find('[data-testid="action-compare"]')
    expect(link.exists()).toBe(true)
    expect(JSON.parse(link.attributes('data-to') ?? '')).toEqual({
      name: 'defect-compare',
      params: { spaceId: 'general', project: 'p1', defectId: 'd1' },
    })
    wrapper.unmount()
  })
})

describe('the Overview (A6 result links + the latest failure)', () => {
  it('Created from / Last found: case → #rid, RUN- short id → run, title tail', async () => {
    const wrapper = await mountDetail()
    const prov = wrapper.find('[data-testid="overview-provenance"]')
    // the case name is the primary link, to the exact result
    const caseLinks = prov.findAll('.ov-case')
    expect(caseLinks).toHaveLength(2)
    expect(caseLinks[0]!.text()).toBe('test_login_fails')
    expect(caseLinks[0]!.attributes('href')).toBe('/spaces/general/projects/p1/testruns/run_01M6VZA2NM02VB4BP69AAAAAAA/report#rid-old')
    expect(caseLinks[1]!.attributes('href')).toBe('/spaces/general/projects/p1/testruns/run_01M6VZA2NM02VB4BP69STV7QT7/report#rid-new')
    // the RUN- short id is the secondary link, to the run, full id in title
    const runLinks = prov.findAll('.ov-mono.ov-link')
    expect(runLinks[0]!.text()).toBe('RUN-AAAAAAA')
    expect(runLinks[0]!.attributes('href')).toBe('/spaces/general/projects/p1/testruns/run_01M6VZA2NM02VB4BP69AAAAAAA/report')
    expect(runLinks[0]!.attributes('title')).toBe('open the test run (run_01M6VZA2NM02VB4BP69AAAAAAA)')
    // the run title tail rides along (A6's example shape)
    expect(prov.text()).toContain('Python demo suite #25')
    expect(prov.text()).toContain('Python demo suite #31')
    wrapper.unmount()
  })

  it('the latest failure renders through the report error block (the ONE renderer, V3 §2)', async () => {
    const wrapper = await mountDetail()
    const failure = wrapper.find('[data-testid="overview-latest-failure"]')
    expect(failure.exists()).toBe(true)
    expect(failure.text()).toContain('expected 200, got 500')
    // the report's own anatomy by construction — never a bare
    // TracebackView again (the single-renderer gate)
    expect(failure.find('[data-testid="composed-error-block"]').exists()).toBe(true)
    expect(failure.find('[data-testid="err"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('the mutes summary counts defect-driven mutes as until-fixed', async () => {
    detailOver = {
      mutes: [
        { id: 'mu1', projectId: 'p1', caseId: 'case-1', reason: 'Known defect', createdBy: 'system', createdAt: now, defectId: 'd1' },
        { id: 'mu2', projectId: 'p1', caseId: 'case-2', reason: 'Known defect', createdBy: 'system', createdAt: now, defectId: 'd1' },
      ],
    }
    const wrapper = await mountDetail()
    expect(wrapper.find('[data-testid="overview-mutes-summary"]').text()).toBe('2 test cases muted until fixed')
    wrapper.unmount()
  })

  it('D7 (the fix round, P1-1): every Overview section is a TorSection, one heading case, named by its heading', async () => {
    const wrapper = await mountDetail()
    const tab = wrapper.find('[data-testid="detail-tab-panel-overview"]')
    const titles = tab.findAll('h3.tor-section-title').map((h) => h.find('.tor-section-label').text())
    expect(titles.slice(0, 2)).toEqual(['Lifecycle', 'Latest failure'])
    expect(titles.slice(3)).toEqual(['Provenance', 'Closes when', 'Signature', 'Links'])
    // the timeline's title is its own two-number sentence (M3's law)
    expect(titles[2]).toMatch(/^Last \d+ runs?, \d+ with this defect$/)
    // no host heading survives: no h2, no h3 outside the primitive
    expect(tab.findAll('h2')).toHaveLength(0)
    expect(tab.findAll('h3:not(.tor-section-title)')).toHaveLength(0)
    expect(tab.findAll('.ov-h')).toHaveLength(0)
    // each section is named for assistive tech by its heading
    const sections = tab.findAll('section.tor-section')
    expect(sections).toHaveLength(7)
    for (const s of sections) expect(s.attributes('aria-labelledby')).toBe(s.find('h3').attributes('id'))
    // the section rhythm is the primitive's: no host gap rule on the grid
    const css = OverviewTabRaw.slice(OverviewTabRaw.indexOf('<style scoped>'))
    expect(css).toMatch(/\.ov \{[^}]*gap: 0;/)
    wrapper.unmount()
  })

  it('P1-2 (the fix round): the Provenance no-ends note stands OUTSIDE the dl, as its sibling', async () => {
    // no enriched ends: both limit-1 fetches answer empty, no embedded
    // occurrences either (the defect carries none)
    detailOver = { occurrences: [] }
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
      if (path.endsWith('/occurrences') && Number(opts?.params?.limit) === 1) return Promise.resolve({ data: [] })
      return healthy(path, opts)
    })
    const wrapper = await mountDetail()
    const prov = wrapper.find('[data-testid="overview-provenance"]')
    expect(prov.find('dl.ov-ends').exists()).toBe(true)
    // invalid HTML retired: a p inside a dl is gone (it also landed in
    // the 140px label column and wrapped onto three lines)
    expect(prov.find('dl p').exists()).toBe(false)
    expect(prov.find('dl.ov-ends + p.ov-note').text()).toBe('No retained occurrences for this defect.')
    wrapper.unmount()
  })

  it('P1-1 (the fix round): the Links count is the section\u2019s own count badge, nothing at 0, no Counter island', async () => {
    /** the old head counter was a PreactIsland rendering a bare figure;
     *  TorIcon rides an island too (the package's SvgIcon), so the
     *  read is "an island whose text is a bare number" */
    const counters = (scope: ReturnType<typeof none.find>) =>
      scope.findAll('.preact-island').filter((i) => /^\d+$/.test(i.text().trim()))
    const none = await mountDetail()
    const linksSection = () => none.find('[data-testid="overview-links"]')
    expect(linksSection().find('h3.tor-section-title').text()).toBe('Links')
    expect(linksSection().find('[data-testid="tor-section-count"]').exists()).toBe(false)
    expect(counters(linksSection())).toHaveLength(0)
    none.unmount()
    // the typed links ride the view's own /extlinks feed (one open and
    // one closed issue: the count law counts open issue-type only)
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
      if (path.endsWith('/extlinks') && (opts?.method ?? 'GET') === 'GET')
        return Promise.resolve({
          data: {
            links: [
              { id: 'lnk_open', typeKey: 'issue', state: 'open', url: 'https://github.com/a/b/issues/1', ref: 'a/b#1' },
              { id: 'lnk_closed', typeKey: 'issue', state: 'closed', url: 'https://github.com/a/b/issues/2', ref: 'a/b#2' },
            ],
            types: [{ key: 'issue', label: 'Issue', icon: 'link', hasState: true }],
          },
        })
      return healthy(path, opts)
    })
    const some = await mountDetail()
    const sec = some.find('[data-testid="overview-links"]')
    expect(sec.find('[data-testid="tor-section-count"]').text()).toBe('1')
    expect(counters(sec)).toHaveLength(0)
    some.unmount()
  })
})

describe('the Runs tab (A7: grouped by run, graceful without runTotal)', () => {
  it('groups by run with RUN- ids, the count sentence, the changed tag', async () => {
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    const groups = wrapper.findAll('[data-testid^="runs-group-"]')
    expect(groups).toHaveLength(2)
    // newest run first; no runTotal (D0 pending) → the visible tail
    // degrades to 'failures' and the FULL sentence rides the count's
    // title (opus 1.6, fix-defect-runs-parity)
    expect(groups[0]!.text()).toContain('RUN-STV7QT7')
    expect(groups[0]!.find('[data-testid^="runs-count-"]').attributes('title')).toBe('1 failed with this defect')
    expect(groups[0]!.text()).not.toContain('of 412')
    // child rows are visible (first 3 groups expand by default): the
    // newest row carries the message first line + the changed tag, and
    // links to the exact result
    const row = wrapper.find('[data-testid="runs-row-rid-new"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toContain('test_login_fails')
    expect(row.text()).toContain('expected 200, got 500')
    expect(row.find('.r-changed').exists()).toBe(true)
    // the row keeps its 36px anatomy: the expand chevron sits OUTSIDE
    // the result link (never a nested control inside the anchor)
    expect(row.find('[data-testid="runs-expand-rid-new"]').exists()).toBe(true)
    expect(row.find('a.r-main').attributes('href')).toBe(
      '/spaces/general/projects/p1/testruns/run_01M6VZA2NM02VB4BP69STV7QT7/report#rid-new',
    )
    wrapper.unmount()
  })

  it('an EXPANDED occurrence renders its failure through the report error block (V3 §2)', async () => {
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    const row = wrapper.find('[data-testid="runs-row-rid-new"]')
    // closed by default: the row stays 36px, no error block
    expect(row.find('[data-testid="composed-error-block"]').exists()).toBe(false)
    // count from a clean slate: the Overview tab also fetches this
    // document for the latest failure — only THIS expand counts
    apiMock.mockClear()
    await row.find('[data-testid="runs-expand-rid-new"]').trigger('click')
    await flushPromises()
    // the document is fetched ONCE for the expanded row
    expect(
      apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/results/rid-new/document')),
    ).toHaveLength(1)
    const block = row.find('[data-testid="composed-error-block"]')
    expect(block.exists()).toBe(true)
    expect(block.text()).toContain('expected 200, got 500')
    // the trace opens on the message click (the report's own TrError
    // interaction — collapsed first)
    await block.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    expect(block.find('[data-testid="err-body"]').text()).toContain('at app.ts:42')
    // collapse hides it again; a re-expand does NOT re-fetch
    await row.find('[data-testid="runs-expand-rid-new"]').trigger('click')
    expect(row.find('[data-testid="composed-error-block"]').exists()).toBe(false)
    await row.find('[data-testid="runs-expand-rid-new"]').trigger('click')
    await flushPromises()
    expect(
      apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/results/rid-new/document')),
    ).toHaveLength(1)
    wrapper.unmount()
  })

  it('with D0\'s runTotal the sentence reads "n of M failed with this defect"', async () => {
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      if (path.endsWith('/defects/d1') && method === 'GET')
        return Promise.resolve(detailBody(defect('d1', 'new')))
      if (path.endsWith('/occurrences') && method === 'GET') {
        const order = opts?.params?.order
        if (Number(opts?.params?.limit) === 1)
          return Promise.resolve({ data: [order === 'asc' ? END_ROWS.asc : END_ROWS.desc] })
        return Promise.resolve({
          data: [{ ...END_ROWS.desc, runTotal: 412 }],
          links: { next: '' },
          page: { limit: 50, offset: 0, total: 1 },
        })
      }
      if (path.endsWith('/timeline')) return Promise.resolve({ data: [] })
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid^="runs-count-"]').attributes('title')).toBe('1 of 412 failed with this defect')
    wrapper.unmount()
  })

  it('Load more dedupes a page overlap by resultId (no duplicate rows or keys)', async () => {
    // page 2 repeats rid-mid (a keyset overlap the feed shift
    // manufactured) and adds rid-x, both in run A
    const PAGE2 = {
      data: [
        { ...OCCURRENCE_PAGE.data[1]!, resultId: 'rid-mid' },
        { ...OCCURRENCE_PAGE.data[1]!, resultId: 'rid-x' },
      ],
      links: { next: '' },
      page: { limit: 50, offset: 50, total: 3 },
    }
    apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
      const method = opts?.method ?? 'GET'
      if (/\/defects\/d\d+$/.test(path) && method === 'GET') {
        const id = path.split('/').pop()!
        return Promise.resolve(detailBody(defect(id, detailState(id))))
      }
      if (path.endsWith('/occurrences') && method === 'GET') {
        const order = opts?.params?.order
        if (Number(opts?.params?.limit) === 1)
          return Promise.resolve({ data: [order === 'asc' ? END_ROWS.asc : END_ROWS.desc] })
        return Promise.resolve(opts?.params?.cursor ? PAGE2 : { ...OCCURRENCE_PAGE, links: { next: 'c1' } })
      }
      if (path.endsWith('/timeline')) return Promise.resolve({ data: [] })
      if (/\/results\/[^/]+\/document$/.test(path)) return Promise.resolve(RESULT_DOC)
      return Promise.reject(new Error(`unmocked ${method} ${path}`))
    })
    const wrapper = await mountDetail()
    await wrapper.find('[data-testid="detail-tab-testruns"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="runs-load-more"]').exists()).toBe(true)
    await wrapper.find('[data-testid="runs-load-more"]').trigger('click')
    await flushPromises()
    // the overlap landed once: no duplicate row, no duplicate key
    expect(wrapper.findAll('[data-testid="runs-row-rid-mid"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="runs-row-rid-x"]').exists()).toBe(true)
    // and the group count counts DISTINCT results, not raw rows
    const groupA = wrapper.find('[data-testid="runs-group-run_01M6VZA2NM02VB4BP69AAAAAAA"]')
    expect(groupA.find('[data-testid^="runs-count-"]').attributes('title')).toBe('2 failed with this defect')
    expect(groupA.find('[data-testid^="runs-count-"]').attributes('title')).not.toContain('3 failed')
    // the last page: Load more retires
    expect(wrapper.find('[data-testid="runs-load-more"]').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('the tabs on a phone: THE TABS LAW, a More menu (unify-defects-runs-anatomy Q4, P10\'s tab clause)', () => {
  const ALL = ['overview', 'testruns', 'testcases', 'links', 'signature', 'activity']

  /** below 1024: the compact query matches (useViewport reads matchMedia) */
  function stubPhone() {
    vi.stubGlobal('matchMedia', (q: string) => ({
      matches: q.includes('max-width: 640px') && !q.includes('min-width'),
      media: q,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }))
  }
  /** a 360px row of 100px tabs and a 90px More trigger: two tabs fit */
  function stubLayout() {
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (this: HTMLElement) {
      return this.classList.contains('dtabs-row') ? 360 : 0
    })
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('tabs-more')) return 90
      return 0
    })
    return () => {
      cw.mockRestore()
      ow.mockRestore()
    }
  }

  it('fitTabs: every tab fitting needs no reserve; else the leading tabs that fit beside the More trigger, at least one', async () => {
    const { fitTabs } = await import('@/composables/useTabOverflow')
    expect(fitTabs([100, 100, 100], 304, 2, 90)).toBe(3)
    expect(fitTabs([100, 100, 100, 100, 100, 100], 360, 2, 96)).toBe(2)
    expect(fitTabs([300, 100], 200, 2, 96)).toBe(1)
  })

  it('below 1024 the tabs that fit render in TABS order, the rest are items of ONE More menu; every tab is reachable and the trigger reads the active tab\'s label', async () => {
    stubPhone()
    const restore = stubLayout()
    try {
      const wrapper = await mountDetail()
      await flushPromises()
      const strip = wrapper.findAll('[role="tablist"] [role="tab"]').map((t) => t.attributes('data-testid')!.replace('detail-tab-', ''))
      expect(strip).toEqual(['overview', 'testruns'])
      // the trigger is a SIBLING of the tablist (a tablist owns tabs only)
      const trigger = wrapper.find('[data-testid="detail-tabs-more"]')
      expect(trigger.exists()).toBe(true)
      expect(trigger.element.closest('[role="tablist"]')).toBeNull()
      expect(trigger.text()).toContain('More')
      await trigger.trigger('click')
      await flushPromises()
      const items = [...document.querySelectorAll<HTMLElement>('[data-testid^="detail-tab-more-"]')]
      const inMenu = items.map((b) => b.getAttribute('data-testid')!.replace('detail-tab-more-', ''))
      expect(inMenu).toEqual(['testcases', 'links', 'signature', 'activity'])
      expect(items.every((b) => b.getAttribute('role') === 'menuitemradio')).toBe(true)
      // every tab in TABS is reachable: in the strip, or an item of the menu
      expect([...strip, ...inMenu].sort()).toEqual([...ALL].sort())
      // an item carries its tab's label and count, and activates it
      const cases = items.find((b) => b.getAttribute('data-testid') === 'detail-tab-more-testcases')!
      expect(cases.textContent).toContain('Test cases')
      expect(cases.querySelector('.preact-island')).not.toBeNull() // the tab's Counter, as in the strip
      routerReplace.mockClear()
      items.find((b) => b.getAttribute('data-testid') === 'detail-tab-more-signature')!.click()
      await flushPromises()
      expect(routerReplace).toHaveBeenCalledWith({ query: { tab: 'signature' } })
      expect(wrapper.find('[data-testid="detail-tab-panel-signature"]').exists()).toBe(true)
      // the active tab sits in the menu: the trigger reads its label
      const t2 = wrapper.find('[data-testid="detail-tabs-more"]')
      expect(t2.text()).toContain('Signature')
      expect(t2.classes()).toContain('is-active')
      // the strip keeps one tab stop
      expect(wrapper.findAll('[role="tab"][tabindex="0"]')).toHaveLength(1)
      wrapper.unmount()
    } finally {
      restore()
      vi.unstubAllGlobals()
    }
  })

  it('F4 (the code review\u2019s fix round): in the More menu a disabled item EXPOSES its reason, aria-describedby naming an sr-only span inside the item, as the strip\u2019s tab does', async () => {
    stubPhone()
    const restore = stubLayout()
    try {
      // a SUGGESTION: Links is disabled ("Links attach to defects. Confirm
      // first.") and, below 1024, it rides the More menu
      const wrapper = await mountDetail(undefined as never, {
        defectId: undefined,
        suggestion: {
          id: 'sug-1', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r-1', category: 'assert', state: 'open',
          sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1,
        } as never,
      })
      await wrapper.find('[data-testid="detail-tabs-more"]').trigger('click')
      await flushPromises()
      const items = [...document.querySelectorAll<HTMLElement>('[data-testid^="detail-tab-more-"]')]
      const disabled = items.filter((b) => b.hasAttribute('disabled'))
      expect(disabled.map((b) => b.getAttribute('data-testid'))).toContain('detail-tab-more-links')
      for (const b of disabled) {
        const id = b.getAttribute('aria-describedby')
        expect(id).toMatch(/^tab-reason-/)
        const reason = b.querySelector<HTMLElement>(`[id="${id}"]`)
        expect(reason, 'the reason lives inside the item, screen-reader only').not.toBeNull()
        expect(reason!.classList.contains('sr-only')).toBe(true)
        expect(reason!.textContent!.trim().length).toBeGreaterThan(0)
        // a tab is in exactly one of the two: the id is unique in the document
        expect(document.querySelectorAll(`[id="${id}"]`)).toHaveLength(1)
      }
      wrapper.unmount()
    } finally {
      restore()
      vi.unstubAllGlobals()
    }
  })

  it('from 1024 every tab renders in the strip and no More menu exists', async () => {
    const restore = stubLayout()
    try {
      const wrapper = await mountDetail()
      await flushPromises()
      const strip = wrapper.findAll('[role="tablist"] [role="tab"]').map((t) => t.attributes('data-testid')!.replace('detail-tab-', ''))
      expect(strip).toEqual(ALL)
      expect(wrapper.find('[data-testid="detail-tabs-more"]').exists()).toBe(false)
      wrapper.unmount()
    } finally {
      restore()
    }
  })
})

// ── openspec fix-false-facts R7: none only after the answer ────────────────

describe('the Overview says none only after the answer (fix-false-facts)', () => {
  type Opts = { method?: string; params?: Record<string, string | number> }
  const failureSec = (w: Awaited<ReturnType<typeof mountDetail>>) => w.find('[data-testid="overview-latest-failure"]')
  const provSec = (w: Awaited<ReturnType<typeof mountDetail>>) => w.find('[data-testid="overview-provenance"]')

  /** hold the two end reads (limit 1) and / or the timeline until released */
  function holding(what: { ends?: boolean; timeline?: boolean }) {
    const healthy = apiMock.getMockImplementation()!
    const waiting: (() => void)[] = []
    const state = { ...what }
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      const end = path.endsWith('/occurrences') && Number(opts?.params?.limit) === 1
      if ((end && state.ends) || (path.endsWith('/timeline') && state.timeline))
        return new Promise((resolve) => waiting.push(() => resolve(healthy(path, opts))))
      return healthy(path, opts)
    })
    return {
      hold: () => (state.ends = true),
      async release() {
        state.ends = false
        state.timeline = false
        waiting.splice(0).forEach((go) => go())
        await flushPromises()
        await flushPromises()
      },
    }
  }

  it('held occurrences, timeline answered: two loading lines and no "No retained"', async () => {
    const held = holding({ ends: true })
    const wrapper = await mountDetail()
    expect(failureSec(wrapper).text()).toContain('loading the latest failure…')
    expect(provSec(wrapper).text()).toContain('loading the occurrences…')
    expect(wrapper.text()).not.toContain('No retained')
    await held.release()
    expect(provSec(wrapper).text()).toContain('Created from')
    expect(provSec(wrapper).text()).toContain('Last found')
    expect(wrapper.text()).not.toContain('loading the occurrences…')
    wrapper.unmount()
  })

  it('Provenance names both ends while the timeline still loads', async () => {
    holding({ timeline: true })
    const wrapper = await mountDetail()
    expect(wrapper.find('[data-testid="overview-timeline"]').text()).toContain('loading the run timeline…')
    expect(provSec(wrapper).text()).toContain('Created from')
    expect(provSec(wrapper).text()).not.toContain('loading')
    wrapper.unmount()
  })

  it('a later read of the same defect leaves what stands, with no loading line', async () => {
    const held = holding({})
    const wrapper = await mountDetail()
    expect(provSec(wrapper).text()).toContain('Created from')
    held.hold()
    defectOver = { updatedAt: now }
    wrapper.findComponent({ name: 'OverviewTab' }).vm.$emit('policy-saved')
    await flushPromises()
    await flushPromises()
    expect(provSec(wrapper).text()).toContain('Created from')
    expect(provSec(wrapper).text()).toContain('Last found')
    expect(provSec(wrapper).text()).not.toContain('loading')
    expect(failureSec(wrapper).text()).not.toContain('loading')
    expect(failureSec(wrapper).text()).toContain('expected 200, got 500')
    // the held reads did begin: the refetched defect moved updatedAt
    expect(apiMock.mock.calls.filter(([p]) => String(p).endsWith('/occurrences')).length).toBeGreaterThan(2)
    await held.release()
    wrapper.unmount()
  })

  it('a failed read with nothing to fall back on says the occurrences could not be loaded', async () => {
    detailOver = { occurrences: [] }
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      if (path.endsWith('/occurrences') && Number(opts?.params?.limit) === 1) return Promise.reject(new Error('down'))
      return healthy(path, opts)
    })
    const wrapper = await mountDetail()
    expect(failureSec(wrapper).text()).toContain('could not be loaded')
    expect(provSec(wrapper).text()).toContain('could not be loaded')
    expect(wrapper.text()).not.toContain('No retained')
    wrapper.unmount()
  })

  it('a failed read falls back on the detail’s own occurrences', async () => {
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, opts?: Opts) => {
      if (path.endsWith('/occurrences') && Number(opts?.params?.limit) === 1) return Promise.reject(new Error('down'))
      return healthy(path, opts)
    })
    const wrapper = await mountDetail()
    expect(provSec(wrapper).text()).toContain('Created from')
    expect(wrapper.text()).not.toContain('could not be loaded')
    wrapper.unmount()
  })

  it('another defect: nothing of the previous one stands while its occurrences are read', async () => {
    const held = holding({})
    const wrapper = await mountDetail()
    held.hold()
    await selectDefect(wrapper, 'd2')
    await flushPromises()
    await flushPromises()
    expect(provSec(wrapper).text()).not.toContain('Created from')
    await held.release()
    expect(provSec(wrapper).text()).toContain('Created from')
    wrapper.unmount()
  })
})
