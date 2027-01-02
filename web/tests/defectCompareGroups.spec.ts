/**
 * The D4 grouped compare (openspec add-defect-view-refactoring,
 * redesign B1–B3, task R5): the defect compare view + CaseRunGroups —
 * the owner's sketch as a component spec.
 *
 *   the sketch     one case, four runs (pass / fail-match / broken /
 *                  fail-match-base): group row (tri-state checkbox,
 *                  chevron, worst-status icon, ellipsized name, the
 *                  (n) = matches pill), run rows (RUN- short id + #N
 *                  tail + status word + the [match] tag as text+glyph,
 *                  the amber changed tag, the base mark, rel time)
 *   B1 chips       Only matches default-on, statuses OR together AND
 *                  with it, zero counts disable, Passed/Skipped appear
 *                  only when present, counts over the WHOLE set
 *   B1 filter      case name + run title / short id, `/` focuses
 *   selection      a run row click → #rid replace + PairDiffPane of
 *                  base vs selected; non-matching rows compare too
 *   base selector  ?base= pushes; the resolved base comes from the
 *                  envelope (the endpoint stays authoritative)
 *   paging         keyset load-more; chip counts never change per page
 *   bulk bar       Compare selected · Split selected off… (the rids
 *                  land in the shared handoff D3 consumes) · Mute
 *                  selected cases… · Link cases (T1)
 *   a11y           role=tree, arrows expand/move, x checks, Enter
 *                  selects
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { createTrackedMount } from './helpers/trackedMount'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { drainToasts, toastsOf } from './helpers/stableFact'
import { reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const routerPush = vi.fn()
const routerReplace = vi.fn()
// fix-compare-unified: the defect compare surface is the unified
// shell's defect mode (/projects/:p/compare/defect?defect=d1) — the
// legacy /defects/d1/compare URL redirects there
const route = reactive({
  name: 'compare-mode',
  params: { project: 'p1', mode: 'defect' },
  query: { defect: 'd1' } as Record<string, string>,
  hash: '',
  meta: {},
  fullPath: '/projects/p1/compare/defect?defect=d1',
})
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => route,
    useRouter: () => ({ push: routerPush, replace: routerReplace, beforeEach: undefined }),
    // RouterLink: TorPaneHeader's back link imports it DIRECTLY from
    // vue-router (add-ui-page-anatomy task 4.D), so the mounts' global
    // stub below never reaches it; the mock hands the same stub to the
    // direct import
    RouterLink: { props: ['to'], template: '<a><slot /></a>' },
  }
})

import CompareModeView from '@/views/CompareModeView.vue'
import CaseRunGroups from '@/components/defects/compare/CaseRunGroups.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import CompareFilterBar from '@/components/defects/compare/CompareFilterBar.vue'
import { takeSplitHandoff, peekSplitHandoff, pinSplitOccurrences } from '@/components/defects/compare/splitHandoff'
import type { CaseRunGroup, CaseRunRow, CaseRunsEnvelope, ResultDetail } from '@/api/types'
import type { ViewGroup } from '@/components/defects/compare/caseRunsView'

const now = Date.now()
const H = 3_600_000

// --- the sketch's own fixture: one case, four runs ------------------------------

const runId = (tail: string) => `run_01M6VZA2NM02VB4BP69STV7${tail}`

function sketchRuns(): CaseRunRow[] {
  return [
    {
      rid: 'cr-pass', testrunId: runId('AAAAAAA'), runTitle: 'Python demo suite #21', at: now - 48 * H,
      status: 'passed', match: false, body: null,
    },
    {
      rid: 'cr-fail2', testrunId: runId('BBBBBBB'), runTitle: 'Python demo suite #22', at: now - 47 * H,
      status: 'failed', match: true, body: 'message',
    },
    {
      rid: 'cr-broken', testrunId: runId('CCCCCCC'), runTitle: 'Python demo suite #23', at: now - 26 * H,
      status: 'broken', match: false, body: null,
    },
    {
      rid: 'cr-base', testrunId: runId('DDDDDDD'), runTitle: 'Python demo suite #24', at: now - 3 * H,
      status: 'failed', match: true, body: 'same',
    },
  ]
}

function sketchGroup(): CaseRunGroup {
  return { caseId: 'case-1', caseName: 'test_issue_1', matches: 2, runs: sketchRuns() }
}

/** the walk's own naming of its base (openspec fix-false-claims-rest, R7):
 *  the row's run, status and time, and its test */
function baseOf(
  row: Pick<CaseRunRow, 'rid' | 'testrunId' | 'runTitle' | 'at' | 'status'>,
  resolved: 'oldest' | 'explicit',
  caseId = 'case-1',
  caseName = 'test_issue_1',
): CaseRunsEnvelope['base'] {
  const { rid, testrunId, runTitle, at, status } = row
  return { rid, resolved, testrunId, runTitle, at, status, caseId, caseName }
}

function envelope(groups: CaseRunGroup[], over: Partial<CaseRunsEnvelope> = {}): CaseRunsEnvelope {
  const delta = { matches: 0, failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0, cases: groups.length, runs: 0 }
  const runSet = new Set<string>()
  for (const g of groups)
    for (const r of g.runs) {
      if (r.match) delta.matches++
      delta[r.status as 'failed']++
      runSet.add(r.testrunId)
    }
  delta.runs = runSet.size
  return {
    data: groups,
    delta,
    base: baseOf(sketchRuns()[3]!, 'explicit'),
    page: { limit: 50, total: groups.length },
    links: {},
    ...over,
  }
}

const detailBody = {
  data: {
    defect: { id: 'd1', title: 'login 500s', state: 'known' },
    links: [{ caseId: 'case-1', fullName: 'test_issue_1', createdAt: now }],
    occurrences: [
      { resultId: 'cr-base', caseId: 'case-1', testrunId: runId('DDDDDDD'), status: 'failed', createdAt: now - 3 * H },
    ],
    mutes: [],
  },
}

function doc(rid: string, status: string): ResultDetail {
  return {
    id: rid,
    name: 'test_issue_1',
    status: status as ResultDetail['status'],
    start: 0,
    stop: 100,
    duration: 100,
    labels: [],
    groupedLabels: {},
    steps: [],
    error: status === 'failed' ? { message: `boom ${rid}` } : {},
    history: [],
    retries: [],
    breadcrumbs: [],
    attachments: [],
  }
}

function mockApi(pages: CaseRunsEnvelope[], opts?: { detail?: unknown }) {
  let page = 0
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, string> }) => {
    const method = o?.method ?? 'GET'
    if (/\/defects\/d1\/case-runs$/.test(path) && method === 'GET') {
      if (o?.params?.cursor) page++
      else page = 0
      return Promise.resolve(pages[Math.min(page, pages.length - 1)])
    }
    if (/\/defects\/d1$/.test(path) && method === 'GET') return Promise.resolve(opts?.detail ?? detailBody)
    if (/\/defects\/d1\/occurrences/.test(path) && method === 'GET')
      return Promise.resolve({ data: detailBody.data.occurrences })
    if (/\/results\/[^/]+\/document$/.test(path) && method === 'GET') {
      const rid = path.split('/').at(-2) ?? ''
      return Promise.resolve(doc(rid, rid.includes('base') ? 'failed' : 'failed'))
    }
    if (/\/defects\/d1\/links$/.test(path) && method === 'POST') return Promise.resolve({ data: { ok: true } })
    if (/\/me\/prefs$/.test(path)) return Promise.resolve({ data: [] })
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(o?.params ?? {})}`))
  })
}

function viewGroup(rows: CaseRunRow[]): ViewGroup {
  return { group: { caseId: 'case-1', caseName: 'test_issue_1', matches: 2, runs: rows }, rows }
}

let pinia: Pinia

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  route.query = { defect: 'd1' }
  route.hash = ''
  routerPush.mockClear()
  routerReplace.mockClear()
})
afterEach(() => {
  drainToasts(pinia)
  document.body.innerHTML = ''
  takeSplitHandoff('d1')
})
const trackedMount = createTrackedMount()
// @vue/test-utils 2.6.0 derives mount's options from the component itself
// (`ComponentMountingOptions<C, P> & { props?: P | null }`), so an erased
// `Parameters<typeof trackedMount>[1]` (props?: {} | null) no longer
// assigns. The wrapper carries the library's own signature: no cast, and
// every call's options are checked against the component it mounts.
const mount: typeof trackedMount = (comp, opts) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  return trackedMount(comp, { ...opts, global: { ...opts?.global, plugins } })
}

async function mountView(pages: CaseRunsEnvelope[]) {
  mockApi(pages)
  const w = mount(CompareModeView, {
    attachTo: document.body,
    global: {
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
  })
  await flushPromises()
  await flushPromises()
  return w
}

/** the toast gate's copy assertion (typed by the store's own Toast) */
function expectInfoToast(w: VueWrapper, text: string) {
  expect(toastsOf(w).some((t) => t.kind === 'info' && t.text === text)).toBe(true)
}

// ── the sketch renders as specced ───────────────────────────────────────────────

describe('B2 — the sketch scenario (1 case, 4 runs)', () => {
  it('renders the group row: checkbox, chevron, worst status, name, the (n) pill', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    const g = w.find('[data-testid="crg-group-case-1"]')
    expect(g.exists()).toBe(true)
    expect(g.attributes('role')).toBe('treeitem')
    expect(g.attributes('aria-expanded')).toBe('true') // matched groups expand by default
    expect(g.find('input[type="checkbox"]').exists()).toBe(true)
    expect(g.text()).toContain('test_issue_1')
    const pill = w.find('[data-testid="crg-matches-case-1"]')
    expect(pill.text()).toBe('(2)')
    // the worst status icon island mounts (TreeItemIcon over the group's failed runs)
    expect(g.find('.crg-sicon .preact-island').exists()).toBe(true)
  })

  it('renders the run rows: RUN- short id + #N tail + status word + tags + time', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    // Only matches is ON by default: the two match rows, not the pass/broken
    expect(w.find('[data-testid="crg-run-cr-pass"]').exists()).toBe(false)
    expect(w.find('[data-testid="crg-run-cr-broken"]').exists()).toBe(false)

    const row = w.find('[data-testid="crg-run-cr-fail2"]')
    expect(row.text()).toContain('RUN-BBBBBBB')
    expect(row.text()).toContain('#22')
    expect(row.text()).toContain('failed')
    expect(row.text()).toContain('match')
    expect(row.text()).toContain('changed') // body=message → the amber diff mark

    const base = w.find('[data-testid="crg-run-cr-base"]')
    expect(base.find('[data-testid="crg-base-mark"]').exists()).toBe(true)
    expect(base.text()).toContain('base')
    expect(base.text()).toContain('3h ago')
    // the run id's title carries the FULL run id (the short-id law)
    expect(base.find('.crg-runid').attributes('title')).toBe(runId('DDDDDDD'))
  })

  it('shows the empty-group honesty note when a linked case never ran', async () => {
    const empty: CaseRunGroup = { caseId: 'case-9', caseName: 'never_ran', matches: 0, runs: [] }
    const w = await mountView([envelope([sketchGroup(), empty])])
    // Only matches OFF → no filter active → the empty group renders honestly
    await w.find('[data-testid="crg-chip-matches"]').trigger('click')
    const g = w.find('[data-testid="crg-group-case-9"]')
    expect(g.exists()).toBe(true)
    expect(g.attributes('aria-expanded')).toBeUndefined() // nothing to expand
    expect(w.text()).toContain('No runs in the current filter')
  })
})

// ── B1: the chips ───────────────────────────────────────────────────────────────

describe('B1 — the toggle chips', () => {
  it('counts over the WHOLE set, Passed only when present, zero counts disable', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    const bar = w.findComponent(CompareFilterBar)
    expect(bar.exists()).toBe(true)
    const byTid = (tid: string) => w.find(`[data-testid="${tid}"]`)
    expect(byTid('crg-chip-matches').text()).toContain('2')
    expect(byTid('crg-chip-failed').text()).toContain('2')
    expect(byTid('crg-chip-broken').text()).toContain('1')
    expect(byTid('crg-chip-passed').text()).toContain('1') // present → shown
    expect(byTid('crg-chip-skipped').exists()).toBe(false) // absent
    // a zero-count status chip (broken=0) renders DISABLED
    const noBroken = envelope([sketchGroup()])
    noBroken.delta.broken = 0
    mockApi([noBroken])
    const w2 = mount(CompareModeView, {
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    expect(w2.find('[data-testid="crg-chip-broken"]').attributes('disabled')).toBeDefined()
    w2.unmount()
  })

  it('statuses OR together and AND with Only matches', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    // Only matches on + Failed → the two failed matches
    await w.find('[data-testid="crg-chip-failed"]').trigger('click')
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-base"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-pass"]').exists()).toBe(false)
    expect(w.find('[data-testid="crg-run-cr-broken"]').exists()).toBe(false)

    // + Broken ORs in — but the broken row is NOT a match: AND with Only
    // matches keeps it hidden while Only matches is on
    await w.find('[data-testid="crg-chip-broken"]').trigger('click')
    expect(w.find('[data-testid="crg-run-cr-broken"]').exists()).toBe(false)

    // Only matches OFF: the same OR now shows the failed matches AND the
    // broken non-match
    await w.find('[data-testid="crg-chip-matches"]').trigger('click')
    expect(w.find('[data-testid="crg-run-cr-broken"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)

    // statuses still narrow: Passed alone (matches off) → the passed row
    await w.find('[data-testid="crg-chip-failed"]').trigger('click')
    await w.find('[data-testid="crg-chip-broken"]').trigger('click')
    await w.find('[data-testid="crg-chip-passed"]').trigger('click')
    expect(w.find('[data-testid="crg-run-cr-pass"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(false)
  })

  it('the text filter hits case name (whole group) and run title / short id (rows)', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    const input = w.find('[data-testid="compare-filter-input"]')
    // case name: the whole group's (chip-passing) rows stay
    await input.setValue('issue')
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    // run title: only rows whose title hits
    await input.setValue('#22')
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-base"]').exists()).toBe(false)
    // short id (lowercase input, uppercase form)
    await input.setValue('run-ddddddd')
    expect(w.find('[data-testid="crg-run-cr-base"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(false)
    // `/` focuses the field from anywhere
    ;(input.element as HTMLElement).blur()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '/', bubbles: true }))
    expect(document.activeElement).toBe(input.element)
  })
})

// ── selection + the right pane ─────────────────────────────────────────────────

describe('selection + the right pane', () => {
  it('clicking a run row selects it: #rid replace + PairDiffPane of base vs selected', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-run-cr-fail2"]').trigger('click')
    expect(routerReplace).toHaveBeenCalledWith(expect.objectContaining({ hash: '#cr-fail2' }))
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="pair-diff-pane"]').exists()).toBe(true)
    // both docs fetched: the base's and the target's
    const docCalls = apiMock.mock.calls.filter((c) => /\/document$/.test(String(c[0])))
    expect(docCalls.map((c) => String(c[0]))).toEqual(
      expect.arrayContaining([expect.stringContaining('cr-base'), expect.stringContaining('cr-fail2')]),
    )
  })

  it('non-matching rows compare too (the passed-run answer)', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-chip-matches"]').trigger('click') // Only matches off
    await w.find('[data-testid="crg-chip-passed"]').trigger('click')
    await w.find('[data-testid="crg-run-cr-pass"]').trigger('click')
    expect(routerReplace).toHaveBeenCalledWith(expect.objectContaining({ hash: '#cr-pass' }))
  })

  it('the base row is marked and not a compare target', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-run-cr-base"]').trigger('click')
    await flushPromises()
    // the base never becomes the TARGET: CaseRunGroups refuses the
    // select, and the URL's hash never pins the base rid (the unified
    // shell may auto-pin the default target — never a base-vs-base pair)
    expect(route.hash).not.toBe('#cr-base')
    expect(w.find('[data-testid="crg-run-cr-base"]').attributes('aria-disabled')).toBe('true')
  })

  it('a landing with no hash auto-picks the sensible default target (the oldest match) — never an empty pane', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await flushPromises()
    await flushPromises()
    // the oldest MATCH occurrence (cr-fail2, 47h old — the defect's own
    // signal) becomes the pinned target: the hash is written through
    // the router's replace channel and the pair pane renders
    expect(routerReplace).toHaveBeenCalledWith(expect.objectContaining({ hash: '#cr-fail2' }))
    expect(w.find('[data-testid="pair-header"]').exists()).toBe(true)
  })

  it('a defect with ONLY its base occurrence keeps the honest empty pane', async () => {
    const solo: CaseRunGroup = { caseId: 'case-1', caseName: 'test_issue_1', matches: 1, runs: [sketchRuns()[3]] }
    const w = await mountView([envelope([solo])])
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="cmp-selection-empty"]').exists()).toBe(true)
  })
})

// ── the base selector ──────────────────────────────────────────────────────────

describe('the base selector (B3/S3: the endpoint stays authoritative, the trigger is the ONE anatomy)', () => {
  it('lists the loaded matches, marks the resolved base, pushes ?base=', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    const btn = w.find('[data-testid="cmp-base-trigger"]')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('RUN-DDDDDDD') // the resolved base, short-id form
    await btn.trigger('click') // open the unified popover
    // the panel is TorPopover's: teleported into the layer's own
    // container under body, OUTSIDE the wrapper (fix-web-red-set rows 92
    // and 93's cause: the spec read the options inside the wrapper).
    // The document is the document, as defectsFrameV3 reads its menus
    const opt = document.querySelector<HTMLElement>('[data-testid="cmp-base-cr-fail2"]')
    expect(opt).not.toBeNull()
    opt!.click()
    await flushPromises()
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({ query: expect.objectContaining({ base: 'cr-fail2' }) }),
    )
  })

  it('the Oldest default entry clears ?base', async () => {
    route.query = { defect: 'd1', base: 'cr-base' }
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    await flushPromises()
    // the panel teleports into the layer's container under body (see
    // the row above): the document reads it
    const oldest = document.querySelector<HTMLElement>('[data-testid="cmp-base-oldest"]')
    expect(oldest).not.toBeNull()
    oldest!.click()
    await flushPromises()
    const call = routerPush.mock.calls.at(-1)?.[0] as { query: Record<string, string> }
    expect(call.query.base).toBeUndefined()
  })
})

// ── cursor paging ──────────────────────────────────────────────────────────────

describe('cursor paging', () => {
  const g2match: CaseRunGroup = {
    caseId: 'case-2',
    caseName: 'test_issue_2',
    matches: 1,
    runs: [
      { rid: 'cr-x2', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #25', at: now - H, status: 'failed', match: true, body: 'same' },
    ],
  }
  const g2pass: CaseRunGroup = {
    caseId: 'case-2',
    caseName: 'test_issue_2',
    matches: 0,
    runs: [
      { rid: 'cr-x2', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #25', at: now - H, status: 'passed', match: false, body: null },
    ],
  }

  it('the filter auto-walk loads page 2 when Only matches is incomplete', async () => {
    const page1 = envelope([sketchGroup()], {
      links: { next: `/api/v1/projects/p1/defects/d1/case-runs?cursor=CUR&base=cr-base` },
      page: { limit: 50, total: 2 },
    })
    // the whole-set truth rides EVERY page's delta (the server's law)
    page1.delta = { matches: 3, failed: 3, broken: 1, passed: 1, skipped: 0, unknown: 0, cases: 2, runs: 5 }
    const page2 = envelope([g2match])
    page2.delta = { ...page1.delta }
    const w = await mountView([page1, page2])
    // page 2 landed WITHOUT a click (the bounded auto-walk)
    expect(w.find('[data-testid="crg-group-case-2"]').exists()).toBe(true)
    // whole-set counts, never the page's
    expect(w.find('[data-testid="crg-chip-failed"]').text()).toContain('3')
    // the walk pinned the base (the compare law)
    const moreCall = apiMock.mock.calls.find((c) => String(c[0]).includes('case-runs') && (c[1] as { params?: { cursor?: string } })?.params?.cursor)
    expect(moreCall).toBeTruthy()
  })

  it('a complete filter leaves paging manual; load-more appends page 2', async () => {
    const page1 = envelope([sketchGroup()], {
      links: { next: `/api/v1/projects/p1/defects/d1/case-runs?cursor=CUR&base=cr-base` },
      page: { limit: 50, total: 2 },
    })
    page1.delta = { matches: 2, failed: 2, broken: 1, passed: 1, skipped: 0, unknown: 0, cases: 2, runs: 5 }
    const page2 = envelope([g2pass])
    page2.delta = { ...page1.delta }
    const w = await mountView([page1, page2])
    // matches complete on page 1 → no auto-walk
    expect(w.find('[data-testid="crg-group-case-2"]').exists()).toBe(false)
    // the honest pager with a total (the S4 fix round): TorLoadMore —
    // §5.2's one copy, the shared bare "x of y" counter (the 'cases'
    // noun stays on the completion line; a no-total walk gets the
    // ghost form, covered in the describe below)
    expect(w.find('[data-testid="crg-more-row"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-more-row"]').text()).toContain('1 of 2')
    // Only matches off so the passed page-2 group renders once loaded
    await w.find('[data-testid="crg-chip-matches"]').trigger('click')
    await w.find('[data-testid="tor-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="crg-group-case-2"]').exists()).toBe(true)
  })
})

// ── the pager without an honest total (the S4 fix round's ghost form) ─────────

describe("the pager with no honest total (RunsSurface's ghost ruling)", () => {
  function mountPager(
    props: { hasMore?: boolean; loadingMore?: boolean; moreError?: string; total?: number } = {},
  ) {
    return mount(CaseRunGroups, {
      props: {
        viewGroups: [viewGroup(sketchRuns())],
        selectedRid: '',
        baseRid: 'cr-base',
        selectedRids: [],
        resetKey: 'd1:cr-base',
        hasMore: props.hasMore ?? true,
        loadingMore: props.loadingMore ?? false,
        moreError: props.moreError ?? '',
        ...(props.total !== undefined ? { total: props.total } : {}),
      },
      attachTo: document.body,
    })
  }

  it('no total: the ghost Load more keeps the row alive (the vanishing-pager regression)', async () => {
    const w = mountPager({ hasMore: true })
    // THE REGRESSION: `total ?? viewGroups.length` made shown equal
    // total, so the pager silently vanished while pages remained —
    // the ghost-button form (§5.2 minus the impossible count) can
    // never hide
    expect(w.find('[data-testid="crg-more-row"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-more"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-more"]').text()).toContain('Load more')
    // no honest count exists to show — no counter anywhere in the row
    expect(w.find('[data-testid="crg-more-row"]').text()).not.toContain(' of ')
    await w.find('[data-testid="crg-more"]').trigger('click')
    expect(w.emitted('more')).toBeTruthy()
    w.unmount()
  })

  it('no total: a failed walk surfaces inline with the lane retry testid', async () => {
    const w = mountPager({ hasMore: true, moreError: 'cursor expired' })
    expect(w.find('[data-testid="crg-more-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="crg-more-error"]').text()).toContain('cursor expired')
    await w.find('[data-testid="crg-more"]').trigger('click')
    expect(w.emitted('more')).toBeTruthy()
    w.unmount()
  })

  it('loading state: the label stays and the button disables (§5.2, no text swap)', async () => {
    const w = mountPager({ hasMore: true, loadingMore: true })
    expect(w.find('[data-testid="crg-more"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="crg-more"]').text()).toContain('Load more')
    w.unmount()
  })

  it('a total present: the shared TorLoadMore answers instead (the honest counter)', async () => {
    const w = mountPager({ hasMore: true, total: 4 })
    expect(w.find('[data-testid="crg-more"]').exists()).toBe(false)
    expect(w.find('[data-testid="tor-more"]').exists()).toBe(true)
    expect(w.find('[data-testid="tor-more-count"]').text()).toContain('1 of 4')
    w.unmount()
  })

  it('no more pages: the completion line keeps the cases noun', async () => {
    const w = mountPager({ hasMore: false })
    expect(w.find('[data-testid="crg-more-row"]').exists()).toBe(false)
    expect(w.text()).toContain('1 of 1 cases shown')
    w.unmount()
  })
})

// ── the bulk bar + the split handoff ───────────────────────────────────────────

describe('the bulk bar (B2: the existing tiers)', () => {
  it('checking a group opens the bar with all four verbs', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    expect(w.find('[data-testid="dcv-bulk-bar"]').exists()).toBe(false)
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    expect(w.find('[data-testid="dcv-bulk-bar"]').exists()).toBe(true)
    expect(w.find('[data-testid="dcv-bulk-compare"]').exists()).toBe(true)
    expect(w.find('[data-testid="dcv-bulk-split"]').exists()).toBe(true)
    expect(w.find('[data-testid="dcv-bulk-mute"]').exists()).toBe(true)
    expect(w.find('[data-testid="dcv-bulk-link"]').exists()).toBe(true)
  })

  it('Split selected off… pins the MATCH occurrences (oldest first, full rows) and opens the Signature tab', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-chip-matches"]').trigger('click') // all four rows visible
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    // all four rows are selected, but only the two MATCHES may split off
    await w.find('[data-testid="dcv-bulk-split"]').trigger('click')
    const h = peekSplitHandoff('d1')
    expect(h?.occurrences.map((o) => o.resultId)).toEqual(['cr-fail2', 'cr-base']) // oldest first
    // full occurrence rows ride the pin: the editor fetches each doc by
    // (testrunId, resultId) and a pinned rid can sit outside the
    // detail's recent-50 window
    expect(h?.occurrences[0]).toMatchObject({
      testrunId: runId('BBBBBBB'),
      caseId: 'case-1',
      status: 'failed',
    })
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({
        name: 'defect-detail',
        query: expect.objectContaining({ tab: 'signature' }),
      }),
    )
    // the toast no longer lies: it says WHERE the rids went
    expectInfoToast(w, '2 occurrences pinned for the pattern editor: opening the Signature tab.')
    // D3's one-shot take: present for d1, null afterwards
    expect(takeSplitHandoff('d1')?.defectId).toBe('d1')
    expect(takeSplitHandoff('d1')).toBeNull()
  })

  it('a take by ANOTHER defect drops the pin (the stale-pin rule: its addressee lost the route)', () => {
    pinSplitOccurrences('d2', [
      { resultId: 'cr-fail2', caseId: 'case-1', testrunId: runId('BBBBBBB'), status: 'failed', createdAt: now - 47 * H },
    ])
    // a different defect's pattern tab mounts: the pin is cleared, not returned
    expect(takeSplitHandoff('d1')).toBeNull()
    expect(peekSplitHandoff()).toBeNull()
  })

  it('Mute selected cases… opens the shared dialog', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    await w.find('[data-testid="dcv-bulk-mute"]').trigger('click')
    expect(w.find('[data-testid="mute-reason"]').exists()).toBe(true)
  })

  it('Link cases is disabled when every selected case is already linked', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    expect(w.find('[data-testid="dcv-bulk-link"]').attributes('disabled')).toBeDefined()
  })

  it('Link cases posts after the T1 hold (a true Undo window)', async () => {
    vi.useFakeTimers()
    try {
      const unlinked = {
        data: {
          ...detailBody.data,
          links: [], // nothing linked yet
        },
      }
      mockApi([envelope([sketchGroup()])], { detail: unlinked })
      const w = mount(CompareModeView, {
        global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
      })
      await vi.advanceTimersByTimeAsync(0)
      await flushPromises()
      await w.find('[data-testid="crg-check-case-1"]').trigger('click')
      await w.find('[data-testid="dcv-bulk-link"]').trigger('click')
      const posted = () => apiMock.mock.calls.some((c) => String(c[0]).endsWith('/links') && (c[1] as { method?: string })?.method === 'POST')
      expect(posted()).toBe(false) // held
      await vi.advanceTimersByTimeAsync(6100)
      expect(posted()).toBe(true)
      w.unmount()
      drainToasts(pinia)
    } finally {
      vi.useRealTimers()
    }
  })

  it('Compare selected: oldest match becomes the base, newest other row the target', async () => {
    const w = await mountView([envelope([sketchGroup()])])
    await w.find('[data-testid="crg-chip-matches"]').trigger('click')
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    await w.find('[data-testid="dcv-bulk-compare"]').trigger('click')
    // selected matches: cr-fail2 (47h) + cr-base (3h) → base = cr-fail2;
    // the newest OTHER selected row is cr-base (3h)
    expect(routerPush).toHaveBeenCalledWith(
      expect.objectContaining({
        query: expect.objectContaining({ base: 'cr-fail2' }),
        hash: '#cr-base',
      }),
    )
  })
})

// ── a11y: the tree walk ────────────────────────────────────────────────────────

describe('a11y — role=tree + the keyboard walk', () => {
  function mountTree(vgroups: ViewGroup[], props: { selectedRids?: string[]; selectedRid?: string } = {}) {
    return mount(CaseRunGroups, {
      props: {
        viewGroups: vgroups,
        selectedRid: props.selectedRid ?? '',
        baseRid: 'cr-base',
        selectedRids: props.selectedRids ?? [],
        resetKey: 'd1:cr-base',
      },
      attachTo: document.body,
    })
  }

  it('role=tree with treeitems at two levels', async () => {
    const w = mountTree([viewGroup(sketchRuns())])
    const tree = w.find('[data-testid="case-run-groups"]')
    expect(tree.attributes('role')).toBe('tree')
    expect(tree.findAll('[role="treeitem"]').length).toBe(5) // 1 group + 4 rows
    w.unmount()
  })

  it('arrows move and expand, x toggles the checkbox, Enter selects', async () => {
    const w = mountTree([viewGroup(sketchRuns())])
    const group = w.find('[data-testid="crg-group-case-1"]')
    group.trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    const firstRow = w.find('[data-testid="crg-run-cr-pass"]')
    expect(document.activeElement).toBe(firstRow.element)

    // x toggles the parent group's checkbox
    firstRow.trigger('keydown', { key: 'x' })
    await flushPromises()
    expect(w.emitted('update:selectedRids')?.[0]?.[0]).toHaveLength(4)

    // Enter selects the focused row
    firstRow.trigger('keydown', { key: 'Enter' })
    const sel = w.emitted('select')?.[0]?.[0] as { rid: string }
    expect(sel.rid).toBe('cr-pass')

    // ArrowLeft from a row returns to the group; ArrowLeft collapses it
    // (the 200 ms height-free fade, then the rows leave the layout)
    firstRow.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(document.activeElement).toBe(group.element)
    group.trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 240))
    expect(w.find('[data-testid="crg-run-cr-pass"]').isVisible()).toBe(false)
    // ArrowRight expands again (immediate rows + the fade-in)
    group.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(w.find('[data-testid="crg-run-cr-pass"]').isVisible()).toBe(true)
    w.unmount()
  })

  it('the tri-state checkbox: mixed when some rows are selected', async () => {
    const w = mountTree([viewGroup(sketchRuns())], { selectedRids: ['cr-pass'] })
    const group = w.find('[data-testid="crg-group-case-1"]')
    expect(group.attributes('aria-checked')).toBe('mixed')
    // clicking a mixed group selects ALL visible rows
    await w.find('[data-testid="crg-check-case-1"]').trigger('click')
    expect(w.emitted('update:selectedRids')?.at(-1)?.[0]).toHaveLength(4)
    w.unmount()
  })

  it('groups with matches expand by default, up to the first 5', async () => {
    const many: ViewGroup[] = Array.from({ length: 7 }, (_, i) => ({
      group: {
        caseId: `case-${i}`,
        caseName: `case_${i}`,
        matches: 1,
        runs: [{ rid: `r-${i}`, testrunId: runId(String(i).padStart(7, '0')), runTitle: `t #${i}`, at: now, status: 'failed', match: true, body: 'same' }],
      },
      rows: [{ rid: `r-${i}`, testrunId: runId(String(i).padStart(7, '0')), runTitle: `t #${i}`, at: now, status: 'failed', match: true, body: 'same' }],
    }))
    const w = mountTree(many)
    for (let i = 0; i < 7; i++) {
      const expanded = w.find(`[data-testid="crg-group-case-${i}"]`).attributes('aria-expanded')
      expect(expanded).toBe(i < 5 ? 'true' : 'false')
    }
    w.unmount()
  })
})

// ── openspec fix-loading-states, R1: nothing is said before it is read ──────────

describe('the walk not yet read (fix-loading-states R1)', () => {
  /** the healthy world with the case-runs read answered by `answer` */
  function caseRuns(answer: () => Promise<unknown>) {
    mockApi([envelope([sketchGroup()])])
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: unknown) =>
      path.endsWith('/defects/d1/case-runs') ? answer() : healthy(path, o),
    )
  }
  async function open() {
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    await flushPromises()
    return w
  }
  const chips = (w: VueWrapper) => w.findAll('[data-testid="compare-filter-bar"] .cfb-chip')

  it('held: no chip states a number, each says it is loading, the pairs\' rows stand', async () => {
    caseRuns(() => new Promise(() => {}))
    const w = await open()
    expect(chips(w).length).toBeGreaterThan(1)
    for (const c of chips(w)) {
      expect(`${c.text()} ${c.attributes('aria-label')} ${c.attributes('title')}`).not.toMatch(/\d/)
      expect(c.attributes('aria-label')).toMatch(/, loading$/)
      expect(c.attributes('disabled')).toBeDefined()
      expect(c.find('.cfb-wait.tor-shimmer').exists()).toBe(true)
    }
    const rail = w.find('[data-testid="cmp-rail-defect"]')
    expect(rail.find('.tor-skeleton[data-shape="rows"]').exists()).toBe(true)
    expect(rail.find('[data-testid="dcv-loading"]').text()).toBe('Gathering the case runs…')
    expect(rail.find('.tor-live-dot').exists()).toBe(false)
    w.unmount()
  })

  it('failed: no chip states a number or claims a wait', async () => {
    caseRuns(() => Promise.reject(new Error('down')))
    const w = await open()
    expect(chips(w).length).toBeGreaterThan(1)
    for (const c of chips(w)) {
      expect(`${c.text()} ${c.attributes('aria-label')} ${c.attributes('title')}`).not.toMatch(/\d|loading/)
      expect(c.attributes('disabled')).toBeDefined()
      // the number's place stays held, empty: no fill, no motion (R2)
      expect(c.find('.cfb-wait').exists()).toBe(true)
      expect(c.find('.tor-shimmer').exists()).toBe(false)
    }
    w.unmount()
  })

  it('a second read of the same walk keeps what stands', async () => {
    let held = false
    apiMock.mockClear()
    caseRuns(() => (held ? new Promise(() => {}) : Promise.resolve(envelope([sketchGroup()]))))
    const w = await open()
    w.findComponent(CaseRunGroups).vm.$emit('update:selectedRids', ['cr-fail2'])
    await flushPromises()
    await w.find('[data-testid="dcv-bulk-mute"]').trigger('click')
    held = true
    w.findComponent(MuteDefectCases).vm.$emit('done')
    await flushPromises()
    expect(apiMock.mock.calls.filter(([p]) => String(p).endsWith('/case-runs')).length).toBe(2)
    expect(w.find('[data-testid="crg-chip-failed"]').text()).toContain('2')
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    expect(w.find('[data-testid="dcv-loading"]').exists()).toBe(false)
    w.unmount()
  })
})

// ── openspec fix-loading-states, R1: a former walk's late page is nobody's ──────

describe('a former walk’s late page lands in nothing (fix-loading-states R1)', () => {
  const late: CaseRunRow = {
    rid: 'cr-late', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #9', at: now - 90 * H,
    status: 'failed', match: true, body: 'message',
  }
  const fresh: CaseRunRow = { ...late, rid: 'cr-new', testrunId: runId('FFFFFFF') }
  const nextPage = { next: '/api/v1/projects/p1/defects/d1/case-runs?cursor=c1&base=cr-base' }
  const groupOf = (runs: CaseRunRow[]): CaseRunGroup => ({ caseId: 'case-1', caseName: 'test_issue_1', matches: runs.length, runs })

  /** d1's page 1 names a next page; that page, and the other defect's first
   *  page, wait until released */
  async function heldPages() {
    let releaseLate!: () => void
    let releaseNext!: () => void
    const lateRead = new Promise<CaseRunsEnvelope>((resolve) => {
      releaseLate = () => resolve(envelope([groupOf([late, { ...late, rid: 'cr-late2' }, { ...late, rid: 'cr-late3' }])]))
    })
    const nextRead = new Promise<CaseRunsEnvelope>((resolve) => {
      releaseNext = () => resolve(envelope([groupOf([fresh])], { base: { rid: 'cr-new', resolved: 'explicit' } }))
    })
    mockApi([envelope([sketchGroup()], { links: nextPage })])
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: { params?: Record<string, string> }) => {
      if (path.endsWith('/defects/d2/case-runs')) return nextRead
      if (path.endsWith('/defects/d2')) return Promise.resolve(detailBody)
      if (path.endsWith('/defects/d1/case-runs') && o?.params?.cursor) return lateRead
      return healthy(path, o)
    })
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    await flushPromises()
    w.findComponent(CaseRunGroups).vm.$emit('more')
    await flushPromises()
    expect(apiMock.mock.calls.filter(([, o]) => (o as { params?: { cursor?: string } })?.params?.cursor).length, 'the next page is out').toBeGreaterThan(0)
    return { w, releaseLate, releaseNext }
  }
  const strip = (w: VueWrapper) => w.find('[data-testid="compare-filter-bar"] .cfb-chips').text()
  const settle = async () => {
    await flushPromises()
    await flushPromises()
  }

  it('released while the other defect’s walk is held: no number, no former row', async () => {
    const { w, releaseLate } = await heldPages()
    route.query = { defect: 'd2' }
    await settle()
    releaseLate()
    await settle()
    expect(strip(w)).not.toMatch(/\d/)
    expect(w.find('[data-testid="crg-run-cr-late"]').exists()).toBe(false)
    w.unmount()
  })

  it('released after the other defect’s walk answered: its rows and numbers alone', async () => {
    const { w, releaseLate, releaseNext } = await heldPages()
    route.query = { defect: 'd2' }
    await settle()
    releaseNext()
    await settle()
    const settled = strip(w)
    expect(settled).toMatch(/\d/)
    releaseLate()
    await settle()
    expect(strip(w)).toBe(settled)
    expect(w.find('[data-testid="crg-run-cr-late"]').exists()).toBe(false)
    expect(w.find('[data-testid="crg-run-cr-new"]').exists()).toBe(true)
    w.unmount()
  })

  it('a second read of the same walk answers page 1: the page asked before it is not appended', async () => {
    const { w, releaseLate } = await heldPages()
    w.findComponent(CaseRunGroups).vm.$emit('update:selectedRids', ['cr-fail2'])
    await flushPromises()
    await w.find('[data-testid="dcv-bulk-mute"]').trigger('click')
    w.findComponent(MuteDefectCases).vm.$emit('done')
    await settle()
    releaseLate()
    await settle()
    expect(w.find('[data-testid="crg-run-cr-late"]').exists()).toBe(false)
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    w.unmount()
  })
})

// ── openspec fix-loading-states, R1 and the shell delta: the other words ────────

describe('the defect walk’s failure (fix-loading-states)', () => {
  it('a failed first read is the error state with Retry, and Retry lands the rows', async () => {
    let fail = true
    mockApi([envelope([sketchGroup()])])
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: unknown) =>
      path.endsWith('/defects/d1/case-runs') && fail ? Promise.reject(new Error('down')) : healthy(path, o),
    )
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    await flushPromises()
    const failed = w.find('[data-testid="dcv-error"]')
    expect(failed.attributes('role')).toBe('alert')
    expect(failed.text()).toContain('The case runs failed to load: down')
    expect(w.find('[data-testid="cmp-selection-empty"]').exists()).toBe(false)
    fail = false
    await failed.find('button.retry').trigger('click')
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="crg-run-cr-fail2"]').exists()).toBe(true)
    w.unmount()
  })
})

// ── openspec fix-late-answers-and-order, item 7: a new base is a new walk ──────

describe('Set as base walks anew (fix-late-answers-and-order, item 7)', () => {
  const late: CaseRunRow = {
    rid: 'cr-late', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #9', at: now - 90 * H,
    status: 'failed', match: true, body: 'message',
  }
  const groupOf = (runs: CaseRunRow[]): CaseRunGroup => ({ caseId: 'case-1', caseName: 'test_issue_1', matches: runs.length, runs })
  const nextPage = { next: '/api/v1/projects/p1/defects/d1/case-runs?cursor=c1&base=cr-base' }

  async function settle() {
    await flushPromises()
    await flushPromises()
  }
  /** the view over `caseRuns`, the case-runs read; the router's push moves
   *  the address, as the real one does */
  async function open(caseRuns: (params: Record<string, string>) => Promise<CaseRunsEnvelope>) {
    mockApi([envelope([sketchGroup()])])
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: { params?: Record<string, string> }) =>
      path.endsWith('/defects/d1/case-runs') ? caseRuns(o?.params ?? {}) : healthy(path, o),
    )
    routerPush.mockImplementation((to: { query: Record<string, string>; hash: string }) => {
      route.query = to.query
      route.hash = to.hash
    })
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await settle()
    return w
  }
  afterEach(() => {
    routerPush.mockReset()
  })
  const value = (w: VueWrapper) => w.find('[data-testid="cmp-base-trigger"] .bt-value').text()
  const meta = (w: VueWrapper) => w.find('[data-testid="cmp-base-trigger"] .bt-meta')
  const option = (tid: string) => document.querySelector<HTMLElement>(`[data-testid="${tid}"]`)!
  const rows = (w: VueWrapper) => w.findAll('[data-testid^="crg-run-"]')
  /** the base menu's entries, top to bottom */
  const listed = () => [...document.querySelectorAll('.cmv-basemenu button')].map((b) => b.getAttribute('data-testid'))
  const strip = (w: VueWrapper) => w.find('[data-testid="compare-filter-bar"] .cfb-chips').text()

  it('a page out under the former base: the new walk is asked, the former rows go, the late page lands nowhere', async () => {
    let releaseLate!: () => void
    let releaseNew!: () => void
    const lateRead = new Promise<CaseRunsEnvelope>((resolve) => {
      releaseLate = () => resolve(envelope([groupOf([late])]))
    })
    const newRead = new Promise<CaseRunsEnvelope>((resolve) => {
      releaseNew = () => resolve(envelope([sketchGroup()], { base: baseOf(sketchRuns()[1]!, 'explicit') }))
    })
    const asked: Record<string, string>[] = []
    const w = await open((params) => {
      asked.push({ ...params })
      if (params.cursor) return lateRead
      if (params.base === 'cr-fail2') return newRead
      return Promise.resolve(envelope([sketchGroup()], { links: nextPage, base: baseOf(sketchRuns()[3]!, 'oldest') }))
    })
    expect(value(w)).toBe('RUN-DDDDDDD')
    w.findComponent(CaseRunGroups).vm.$emit('more')
    await settle()
    expect(asked.filter((p) => p.cursor).length, 'the next page is out').toBe(1)

    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    option('cmp-base-cr-fail2').click()
    await settle()
    expect(asked.filter((p) => p.base === 'cr-fail2' && !p.cursor).length, 'the new base asks a new walk').toBe(1)
    const unread = () => {
      expect(w.find('[data-testid="dcv-loading"]').exists(), 'the rail waits').toBe(true)
      expect(rows(w), 'no row of the former base').toHaveLength(0)
      expect(strip(w), 'no number').not.toMatch(/\d/)
      expect(value(w), 'the trigger names no base').toBe('')
      expect(meta(w).exists(), 'nor a default').toBe(false)
      expect(option('cmp-base-oldest').classList, 'the menu marks none').not.toContain('on')
      expect(listed(), 'the menu lists no run of the former walk').toEqual(['cmp-base-oldest'])
    }
    unread()
    releaseLate()
    await settle()
    unread()

    releaseNew()
    await settle()
    expect(w.find('[data-testid="crg-run-cr-late"]').exists()).toBe(false)
    expect(w.find('[data-testid="dcv-loading"]').exists()).toBe(false)
    expect(w.find('[data-testid="crg-run-cr-fail2"] [data-testid="crg-base-mark"]').exists(), 'the new resolved base is marked').toBe(true)
    expect(value(w)).toBe('RUN-BBBBBBB')
    w.unmount()
  })

  it('a named base not yet read is never "oldest", and Oldest still takes the reader back', async () => {
    route.query = { defect: 'd1', base: 'cr-fail2' }
    let fail!: () => void
    const named = new Promise<CaseRunsEnvelope>((_, reject) => {
      fail = () => reject(new Error('down'))
    })
    const w = await open((params) =>
      params.base ? named : Promise.resolve(envelope([sketchGroup()], { base: baseOf(sketchRuns()[3]!, 'oldest') })),
    )
    expect(value(w), 'held').toBe('')
    expect(meta(w).exists(), 'held').toBe(false)
    fail()
    await settle()
    expect(w.find('[data-testid="dcv-error"]').exists()).toBe(true)
    expect(value(w), 'failed').toBe('')

    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    option('cmp-base-oldest').click()
    await settle()
    expect(route.query.base, 'the address drops the base').toBeUndefined()
    expect(value(w)).toBe('RUN-DDDDDDD')
    expect(meta(w).text()).toBe('default')
    expect(option('cmp-base-oldest').classList).toContain('on')
    w.unmount()
  })

  it('a base picked from a later page: the new walk has not loaded its row, the pair still stands', async () => {
    const later: CaseRunRow = {
      rid: 'cr-late', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #9', at: now - H,
      status: 'broken', match: true, body: 'message',
    }
    const laterGroup: CaseRunGroup = { caseId: 'case-2', caseName: 'test_issue_2', matches: 1, runs: [later] }
    const asked: Record<string, string>[] = []
    const w = await open((params) => {
      asked.push({ ...params })
      if (params.base === 'cr-late') {
        return params.cursor
          ? new Promise<CaseRunsEnvelope>(() => {})
          : Promise.resolve(envelope([sketchGroup()], { base: baseOf(later, 'explicit', 'case-2', 'test_issue_2'), links: nextPage }))
      }
      return Promise.resolve(params.cursor
        ? envelope([laterGroup])
        : envelope([sketchGroup()], { links: nextPage, base: baseOf(sketchRuns()[3]!, 'oldest') }))
    })
    // the server has no document under an empty run
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: unknown) =>
      path.includes('/testruns//') ? Promise.reject(new Error('404 not found')) : healthy(path, o),
    )
    w.findComponent(CaseRunGroups).vm.$emit('more')
    await settle()
    expect(w.find('[data-testid="crg-run-cr-late"]').exists(), 'page 2 is in').toBe(true)

    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    const before = apiMock.mock.calls.length
    option('cmp-base-cr-late').click()
    await settle()
    expect(asked.filter((p) => p.base === 'cr-late' && !p.cursor).length, 'the new walk answered').toBe(1)
    expect(w.find('[data-testid="crg-run-cr-late"]').exists(), 'its page 1 lacks the base').toBe(false)
    const paths = apiMock.mock.calls.slice(before).map((c) => String(c[0])).filter((p) => p.endsWith('/document'))
    expect(paths, 'the base document is asked under its own run')
      .toContain(`/api/v1/projects/p1/testruns/${runId('EEEEEEE')}/results/cr-late/document`)
    expect(paths.filter((p) => p.includes('/testruns//')), 'never under no run').toEqual([])
    expect(w.find('[data-testid="cmp-pair-error"]').exists()).toBe(false)
    expect(value(w)).toBe('RUN-EEEEEEE')
    expect(w.find('[data-testid="pair-header"] .ph-statuses [title^="Base:"]').attributes('title')).toBe('Base: broken')
    expect(w.find('.cmv-pairline-chip.muted').text(), 'the base test is named').toBe('test_issue_2')
    w.unmount()
  })

  // openspec fix-reader-visible-defects, R4 and R6: the menu lists what was
  // read for THIS defect
  it('the menu keeps what an earlier walk of the defect read, and lists none of it under another defect', async () => {
    const other: CaseRunGroup = groupOf([{ ...late, rid: 'cr-other', testrunId: runId('FFFFFFF') }])
    const w = await open((params) =>
      // the new base's walk answers with one row the first walk did not hold
      Promise.resolve(params.base
        ? envelope([groupOf([late])], { base: baseOf(sketchRuns()[1]!, 'explicit') })
        : envelope([sketchGroup()], { base: baseOf(sketchRuns()[3]!, 'oldest') })),
    )
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: unknown) => {
      if (path.endsWith('/defects/d2/case-runs')) return Promise.resolve(envelope([other], { base: baseOf(other.runs[0]!, 'oldest') }))
      if (path.endsWith('/defects/d2')) return Promise.resolve(detailBody)
      return healthy(path, o)
    })
    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    option('cmp-base-cr-fail2').click()
    await settle()
    expect(listed(), 'both walks, newest first').toEqual(['cmp-base-oldest', 'cmp-base-cr-base', 'cmp-base-cr-fail2', 'cmp-base-cr-late'])

    route.query = { defect: 'd2' }
    await settle()
    expect(listed(), 'the other defect alone').toEqual(['cmp-base-oldest', 'cmp-base-cr-other'])
    w.unmount()
  })

  it('the auto-walk budget is each walk’s own: a new base walks as far as the first', async () => {
    let page = 0
    const asked: Record<string, string>[] = []
    const w = await open((params) => {
      asked.push({ ...params })
      page = params.cursor ? page + 1 : 0
      const rid = page ? `cr-p${page}` : 'cr-base'
      const env = envelope(
        [{ caseId: `case-p${page}`, caseName: `test_page_${page}`, matches: 1, runs: [{ ...sketchRuns()[3]!, rid }] }],
        { links: nextPage, base: baseOf({ ...sketchRuns()[3]!, rid: params.base ?? 'cr-base' }, params.base ? 'explicit' : 'oldest') },
      )
      env.delta = { ...env.delta, matches: 100 }
      return Promise.resolve(env)
    })
    const cursors = () => asked.filter((p) => p.cursor).length
    expect(cursors(), 'the first walk spends its budget').toBe(12)

    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    option('cmp-base-cr-p1').click()
    await settle()
    expect(asked.filter((p) => p.base === 'cr-p1' && !p.cursor).length, 'the new walk').toBe(1)
    expect(cursors(), 'and the new walk has its own').toBe(24)
    w.unmount()
  })

  it('Swap takes only an occurrence as the new base', async () => {
    const hint = 'Only an occurrence of the defect can be the base'
    const swapOver = async (rid: string) => {
      route.query = { defect: 'd1' }
      route.hash = `#${rid}`
      routerPush.mockClear()
      const w = await open(() => Promise.resolve(envelope([sketchGroup()], { base: baseOf(sketchRuns()[3]!, 'oldest') })))
      await w.find('[data-testid="crg-chip-matches"]').trigger('click') // Only matches off
      expect(w.find('[data-testid="pair-header"]').exists(), 'the pair stands').toBe(true)
      return { w, swap: w.find('[data-testid="cmp-swap"]') }
    }

    const passed = await swapOver('cr-pass')
    expect(passed.swap.attributes('disabled'), 'a run that is no occurrence').toBeDefined()
    expect(passed.swap.attributes('title')).toBe(hint)
    await passed.swap.trigger('click')
    expect(routerPush).not.toHaveBeenCalled()
    passed.w.unmount()

    const match = await swapOver('cr-fail2')
    expect(match.swap.attributes('disabled'), 'an occurrence').toBeUndefined()
    expect(match.swap.attributes('title')).toBe('Swap base and target')
    await match.swap.trigger('click')
    expect(routerPush).toHaveBeenCalledWith({ query: { defect: 'd1', base: 'cr-fail2' }, hash: '#cr-base' })
    match.w.unmount()
  })

  // openspec fix-false-claims-rest (R9 to R12): the base is the walk's to name
  /** a base no page of the walk holds: a broken result of another test */
  const unpaged = {
    rid: 'cr-elsewhere', testrunId: runId('EEEEEEE'), runTitle: 'Python demo suite #9', at: now - 30 * H,
    status: 'broken',
  }
  const header = (w: VueWrapper) => w.find('[data-testid="pair-header"] .ph-statuses [title^="Base:"]').attributes('title')
  const current = () => [...document.querySelectorAll('.cmv-basemenu button[aria-current="true"]')].map((b) => b.getAttribute('data-testid'))
  const asks = (tail: string) => apiMock.mock.calls.map((c) => String(c[0])).filter((p) => p.endsWith(tail))

  it('a named base whose row the walk has not loaded: the trigger names its run, never "oldest"', async () => {
    route.query = { defect: 'd1', base: 'cr-elsewhere' }
    const w = await open(() => Promise.resolve(envelope([sketchGroup()], { base: baseOf(unpaged, 'explicit', 'case-2', 'test_issue_2'), links: nextPage })))
    expect(rows(w).length, 'the walk answered').toBeGreaterThan(0)
    expect(value(w)).toBe('RUN-EEEEEEE')
    expect(meta(w).exists()).toBe(false)
    w.unmount()
  })

  it('C14: a broken base on no page reads broken, its test and run from the walk alone', async () => {
    route.query = { defect: 'd1', base: 'cr-elsewhere' }
    const w = await open(() => Promise.resolve(envelope([sketchGroup()], { base: baseOf(unpaged, 'explicit', 'case-2', 'test_issue_2') })))
    expect(header(w)).toBe('Base: broken')
    expect(w.find('.cmv-pairline-chip.muted').text(), 'the base test is named').toBe('test_issue_2')
    expect(asks('/document')).toContain(`/api/v1/projects/p1/testruns/${runId('EEEEEEE')}/results/cr-elsewhere/document`)
    expect(asks('/occurrences'), 'nothing else is asked for its run').toEqual([])
    w.unmount()
  })

  it('C15: page 2 answers the pinned base as explicit: "default" stays and Oldest stays marked', async () => {
    const w = await open((params) => Promise.resolve(params.cursor
      ? envelope([groupOf([late])], { base: baseOf(sketchRuns()[3]!, 'explicit') })
      : envelope([sketchGroup()], { links: nextPage, base: baseOf(sketchRuns()[3]!, 'oldest') })))
    w.findComponent(CaseRunGroups).vm.$emit('more')
    await settle()
    expect(w.find('[data-testid="crg-run-cr-late"]').exists(), 'page 2 is in').toBe(true)
    expect(meta(w).exists() && meta(w).text()).toBe('default')
    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    expect(option('cmp-base-oldest').classList).toContain('on')
    w.unmount()
  })

  it('C16: the menu lists a base on no page, marked, in its place by date', async () => {
    route.query = { defect: 'd1', base: 'cr-elsewhere' }
    const w = await open(() => Promise.resolve(envelope([sketchGroup()], { base: baseOf(unpaged, 'explicit', 'case-2', 'test_issue_2') })))
    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    await flushPromises()
    expect(listed()).toEqual(['cmp-base-oldest', 'cmp-base-cr-base', 'cmp-base-cr-elsewhere', 'cmp-base-cr-fail2'])
    expect(current(), 'it alone is marked').toEqual(['cmp-base-cr-elsewhere'])
    expect(option('cmp-base-cr-elsewhere').textContent).toContain('test_issue_2')
    expect(option('cmp-base-cr-elsewhere').textContent).toContain('RUN-EEEEEEE')
    w.unmount()
  })

  it('C16: a base that is an earlier attempt of a listed run adds no entry: that entry is marked', async () => {
    const attempt = { ...sketchRuns()[1]!, rid: 'cr-first-try', status: 'broken' }
    const w = await open(() => Promise.resolve(envelope([sketchGroup()], { base: baseOf(attempt, 'oldest') })))
    await w.find('[data-testid="cmp-base-trigger"]').trigger('click')
    await flushPromises()
    expect(listed()).toEqual(['cmp-base-oldest', 'cmp-base-cr-base', 'cmp-base-cr-fail2'])
    expect(current()).toEqual(['cmp-base-cr-fail2'])
    w.unmount()
  })
})

// ── the base menu at its mark (openspec fix-touch-rest, R5, R6: C6) ─────────────

describe('the base menu opens at its mark (fix-touch-rest)', () => {
  /** every write of a scroll offset: which box, how far */
  let writes: [string, number][] = []
  /** where the mark stands on the stubbed screen: far under its box, unless a
   *  row says otherwise */
  let markTop = 1000
  let markHeight = 30
  /** the menu's rect height: under its layout height while the card scales in */
  let menuHeight = 420
  const undo: (() => void)[] = []

  const rect = (top: number, height: number) => ({ top, bottom: top + height, height, left: 0, right: 0, width: 0, x: 0, y: top, toJSON: () => ({}) }) as DOMRect
  const table = (el: Element) => el.classList.contains('cmv-baseopt-table')
  const isMark = (el: Element) => el.getAttribute('aria-current') === 'true' || (el.tagName === 'TR' && !!el.querySelector('[data-testid="pvt-base-mark"]'))
  function stub(name: 'scrollTop' | 'scrollHeight' | 'clientHeight', desc: PropertyDescriptor) {
    const was = Object.getOwnPropertyDescriptor(Element.prototype, name)!
    Object.defineProperty(Element.prototype, name, { configurable: true, ...desc })
    undo.push(() => Object.defineProperty(Element.prototype, name, was))
  }

  beforeEach(() => {
    writes = []
    markTop = 1000
    markHeight = 30
    menuHeight = 420
    // the boxes: the menu 420 tall; the matrix table's own box 360 tall and
    // scrolling inside it
    const boxes = vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
      if (isMark(this)) return rect(markTop, markHeight)
      if (table(this)) return rect(20, 360)
      return this.classList.contains('bt-menu') ? rect(0, menuHeight) : rect(0, 0)
    })
    const real = window.getComputedStyle.bind(window)
    const styles = vi.spyOn(window, 'getComputedStyle').mockImplementation((el, pseudo) => {
      const s = real(el, pseudo)
      return table(el) ? new Proxy(s, { get: (t, k) => (k === 'overflowY' ? 'auto' : Reflect.get(t, k)) }) : s
    })
    undo.push(() => boxes.mockRestore(), () => styles.mockRestore())
    stub('scrollHeight', { get(this: Element) { return table(this) ? 900 : 0 } })
    stub('clientHeight', { get(this: Element) { return table(this) ? 360 : 0 } })
    stub('scrollTop', {
      get: () => 0,
      set(this: Element, v: number) {
        writes.push([this.className, v])
      },
    })
  })
  afterEach(() => {
    while (undo.length) undo.pop()!()
    route.params.mode = 'defect'
  })

  const trigger = '[data-testid="cmp-base-trigger"]'
  async function openMenu(w: VueWrapper) {
    await w.find(trigger).trigger('click')
    await flushPromises()
  }
  /** what the open menu marks, by test id */
  const current = () => [...document.querySelectorAll('[data-testid="cmp-base-menu"] [aria-current]')].map((e) => `${e.getAttribute('data-testid')} ${e.getAttribute('aria-current')}`)

  /** the History and Matrix modes' reads: one test, two attempts, two variants */
  async function openAnchored(mode: 'history' | 'matrix', base = '') {
    route.params.mode = mode
    route.query = { run: 'run-a', result: 'h-2', ...(base ? { base } : {}) }
    mockApi([])
    const healthy = apiMock.getMockImplementation()!
    const variant = (id: string, browser: string) => ({ id, status: 'failed', duration: 1, seq: 0, createdAt: now, parameters: [{ name: 'browser', value: browser }] })
    apiMock.mockImplementation((path: string, o?: unknown) => {
      if (path.endsWith('/document')) return Promise.resolve({ ...doc(path.split('/').at(-2)!, 'failed'), fullName: 'test_issue_1', testorama: { caseId: 'case-1' } })
      if (path.endsWith('/testcases/case-1/results'))
        return Promise.resolve({ data: ['h-2', 'h-1'].map((id, i) => ({ id, status: 'failed', duration: 1, createdAt: now - i * H, testrun: { id: runId('AAAAAAA'), title: `x #${i}` } })) })
      if (path.endsWith('/testruns/run-a/results')) return Promise.resolve({ data: [variant('h-2', 'chrome'), variant('m-1', 'firefox')], page: { total: 2 } })
      if (path.endsWith('/projects/p1/defects')) return Promise.resolve({ data: [] })
      return healthy(path, o)
    })
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    for (let i = 0; i < 4; i++) await flushPromises()
    return w
  }

  it('defect: the run’s own entry alone says it is the base, never "Oldest occurrence", and the menu scrolls to it', async () => {
    const w = await mountView([envelope([sketchGroup()], { base: { rid: 'cr-base', resolved: 'oldest' } })])
    await openMenu(w)
    expect(current()).toEqual(['cmp-base-cr-base true'])
    expect(document.querySelector('[data-testid="cmp-base-oldest"]')!.classList, 'the default keeps its paint').toContain('on')
    expect(writes, 'the list, centred on the mark').toEqual([['bt-menu', 805]])
    w.unmount()
  })

  it('a box still scaling in: the scroll is in layout pixels, not in the scaled rects’', async () => {
    // tor-pop's 0.98: the menu is 420 tall in layout, 411.6 on the screen
    menuHeight = 411.6
    markTop = 980
    markHeight = 29.4
    const was = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, get(this: HTMLElement) { return this.classList.contains('bt-menu') ? 420 : 0 } })
    undo.push(() => (was ? Object.defineProperty(HTMLElement.prototype, 'offsetHeight', was) : Reflect.deleteProperty(HTMLElement.prototype, 'offsetHeight')))
    const w = await mountView([envelope([sketchGroup()])])
    await openMenu(w)
    expect(writes).toEqual([['bt-menu', expect.any(Number)]])
    expect(writes[0][1]).toBeCloseTo(805)
    w.unmount()
  })

  it('a mark already in view does not move', async () => {
    markTop = 100
    const w = await mountView([envelope([sketchGroup()])])
    await openMenu(w)
    expect(current()).toHaveLength(1)
    expect(writes).toEqual([])
    w.unmount()
  })

  it('a base on no entry marks nothing and the menu stays at its top', async () => {
    // a defect with no visible occurrence: the walk names no base
    const none = { rid: '', testrunId: '', runTitle: '', at: 0, status: '' }
    const w = await mountView([envelope([sketchGroup()], { base: baseOf(none, 'oldest', '', '') })])
    await openMenu(w)
    expect(current()).toEqual([])
    expect(writes).toEqual([])
    w.unmount()
  })

  it('rows arriving in an open menu do not scroll it', async () => {
    const page1 = envelope([sketchGroup()], { links: { next: '/api/v1/projects/p1/defects/d1/case-runs?cursor=CUR&base=cr-base' }, page: { limit: 50, total: 2 } })
    page1.delta = { matches: 3, failed: 3, broken: 1, passed: 1, skipped: 0, unknown: 0, cases: 2, runs: 5 }
    const page2 = envelope([{ caseId: 'case-2', caseName: 'test_issue_2', matches: 1, runs: [{ rid: 'cr-x2', testrunId: runId('EEEEEEE'), runTitle: 'x #25', at: now - H, status: 'failed', match: true, body: 'same' }] }])
    let release!: () => void
    mockApi([page1])
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: { params?: Record<string, string> }) =>
      o?.params?.cursor ? new Promise((r) => (release = () => r(page2))) : healthy(path, o),
    )
    const w = mount(CompareModeView, {
      attachTo: document.body,
      global: { components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    await flushPromises()
    await flushPromises()
    await openMenu(w)
    expect(writes).toHaveLength(1)
    release()
    await flushPromises()
    expect(document.querySelector('[data-testid="cmp-base-cr-x2"]'), 'the rows arrived').not.toBeNull()
    expect(writes).toHaveLength(1)
    w.unmount()
  })

  it('history: the attempt that is the base says so, and the menu scrolls to it', async () => {
    const w = await openAnchored('history')
    await openMenu(w)
    expect(current()).toEqual(['cmp-base-h-2 true'])
    expect(writes).toEqual([['bt-menu', 805]])
    w.unmount()
  })

  it('matrix: the base’s row reads "base", takes no attribute, and the table’s own box scrolls to it', async () => {
    const w = await openAnchored('matrix')
    await openMenu(w)
    const menu = document.querySelector('[data-testid="cmp-base-menu"]')!
    expect(menu.querySelector('[data-testid="pvt-base-mark"]')!.textContent!.trim()).toBe('base')
    expect(current()).toEqual([])
    expect(writes).toEqual([['cmv-baseopt-table', 815]])
    w.unmount()
  })
})
