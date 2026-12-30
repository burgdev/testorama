/**
 * The case view's defect-links section (openspec fix-caseview-verb,
 * the owner's ruling): the case-level attach acts on the case's
 * LATEST FAILING result — the newest failed/broken row of the
 * created:desc history feed (a superseded retry still counts: a
 * flake's failure is the failure), never the newest result outright.
 * The section names the target run in its header, and stays ABSENT
 * when the case has no failing result — no target, no guess (the
 * verb is result-scoped; attaching to a pass would be wrong).
 *
 * The view's unit pins of openspec simplify-testcase-page stand here
 * too (design "Acceptance": P3 to P8, P10, P11, P13, P16, and P12's
 * unit half): one history under "Runs", one count of runs, one row per
 * run, the name at the first paint.
 */
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

import CaseDetailView from '@/views/CaseDetailView.vue'
import ResultDefectLinks from '@/components/defects/ResultDefectLinks.vue'
import type { CaseItem, HistoryItem } from '@/api/types'
import { shortId } from '@/lib/entityId'
import { absTime } from '@/lib/format'

const { routeState, replaceMock } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'p1', caseId: 'c1' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
  replaceMock: vi.fn(),
}))
// RouterLink: the mock's stub for the ui/ primitives that render a link
// (TorDetailHeader's back link, add-ui-page-anatomy task 3.A2)
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: replaceMock, push: vi.fn() }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

import { useLiveStore } from '@/stores/live'

const now = Date.now()

function caseItem(): CaseItem {
  return {
    id: 'c1',
    stableKey: 'sk-c1',
    keyKind: 'full-name-hash',
    firstSeen: now - 9999,
    runs: 3,
    flaky: false,
    muted: false,
    name: 'Case one',
  } as CaseItem
}

/** one history row: created:desc order is the CALLER's job (newest first) */
function hrow(id: string, status: HistoryItem['status'], runId: string, ref: string, over: Partial<HistoryItem> = {}): HistoryItem {
  return {
    id,
    caseId: 'c1',
    stableKey: 'sk-c1',
    status,
    name: 'Case one',
    fullName: 'pkg / Case one',
    duration: 1200,
    startMs: now - 10_000,
    stopMs: now - 9000,
    isLatest: true,
    flaky: false,
    flakyHint: false,
    seq: 1,
    createdAt: now - 10_000,
    testrun: { id: runId, externalRef: ref, title: ref, lifecycle: 'finished', createdAt: now - 20_000 },
    ...over,
  } as HistoryItem
}

function envelope<T>(data: T[], total = data.length): { data: T[]; page: { total: number } } {
  return { data, page: { total } }
}

type Route = { re: RegExp; resp: unknown; method?: string }
const routes: Route[] = []
function routeApi(re: RegExp, resp: unknown, method?: string) {
  routes.push({ re, resp, method })
}
function installApiRouter() {
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    const r = [...routes].reverse().find((x) => x.re.test(path) && (x.method ?? 'GET') === method)
    if (!r) throw new Error(`unexpected api call: ${method} ${path}`)
    // a function answers per call: a failed or a held read
    return Promise.resolve(typeof r.resp === 'function' ? (r.resp as () => unknown)() : r.resp)
  })
}

/** the newest-failing pick: newest failed/broken row of the feed */
function mountCase(history: HistoryItem[]) {
  routeApi(/\/testcases$/, envelope([caseItem()]))
  routeApi(/\/testcases\/c1\/results$/, envelope(history))
  routeApi(/\/mutes/, envelope([]))
  routeApi(/\/testcases\/c1\/description$/, {
    data: { caseId: 'c1', description: '', pinned: false, revisionCount: 0 },
  })
  return mount(CaseDetailView, {
    global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, routerLink: { template: '<a><slot /></a>' } } },
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  installApiRouter()
  routes.length = 0
  routeState.query = {}
  routeState.params = { project: 'p1', caseId: 'c1' }
  // the live store's transport would spin in jsdom: a dead fetcher
  useLiveStore().subscribe({ topics: [] }, {
    fetcher: () => new Promise<Response>(() => { /* never resolves */ }),
  })()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the case view defect-links section (fix-caseview-verb)', () => {
  it("targets the case's LATEST FAILING result — not the newest result — and names its run in the header", async () => {
    const history = [
      hrow('res_pass', 'passed', 'run_900', 'build-900'), // newest: green
      hrow('res_fail', 'failed', 'run_850', 'nightly-2026-11-24'), // the newest FAILURE
      hrow('res_broken', 'broken', 'run_800', 'nightly-2026-11-17'), // older failure
    ]
    // pushed AFTER the history route so the section's feed wins its path
    routeApi(/\/results\/res_fail\/defects$/, envelope([
      { defectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', title: 'Checkout declines', state: 'known', kind: 'match', createdAt: now - 90_000 },
    ]))
    const w = mountCase(history)
    await flushPromises()
    const section = w.find('[data-testid="case-defect-links"]')
    expect(section.exists()).toBe(true)
    // the header names the target run (the scope is visible before any verb)
    expect(section.text()).toContain('Latest failure in')
    expect(section.text()).toContain('nightly-2026-11-24')
    // the links feed was asked for THE FAILED result's links, no other
    const feed = apiMock.mock.calls.map((c) => String(c[0])).filter((p) => p.endsWith('/defects'))
    expect(feed).toContain('/api/v1/projects/p1/results/res_fail/defects')
    expect(feed).not.toContain('/api/v1/projects/p1/results/res_pass/defects')
    expect(feed).not.toContain('/api/v1/projects/p1/results/res_broken/defects')
    // the match row renders (the section works: THE defect is visible)
    expect(section.find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]').exists()).toBe(true)
    w.unmount()
  })

  it('a superseded failed retry IS the latest failure (a flake\u2019s failure is the failure)', async () => {
    const history = [
      hrow('res_retry_pass', 'passed', 'run_900', 'build-900', { retryOf: 'res_fail', isLatest: true }),
      hrow('res_fail', 'failed', 'run_900', 'build-900', { isLatest: false }),
    ]
    routeApi(/\/results\/res_fail\/defects$/, envelope([]))
    const w = mountCase(history)
    await flushPromises()
    const section = w.find('[data-testid="case-defect-links"]')
    expect(section.exists()).toBe(true)
    expect(section.text()).toContain('build-900')
    expect(section.find('[data-testid="result-defect-links-empty"]').text()).toBe('No defect linked yet.')
    w.unmount()
  })

  it('stays absent when the case has no failing result (no target, no guess)', async () => {
    const w = mountCase([
      hrow('res_pass', 'passed', 'run_900', 'build-900'),
      hrow('res_skip', 'skipped', 'run_850', 'nightly-2026-11-24'),
    ])
    await flushPromises()
    expect(w.find('[data-testid="case-defect-links"]').exists()).toBe(false)
    // and nothing asked for any result's links
    expect(apiMock.mock.calls.map((c) => String(c[0])).some((p) => p.endsWith('/defects'))).toBe(false)
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — CaseDetailView setTab omits prototype-chain keys', () => {
  it('a tab switch keeps the sibling query keys verbatim and drops constructor/prototype', async () => {
    replaceMock.mockReset()
    const history = [hrow('res_pass', 'passed', 'run_900', 'build-900')]
    routeState.query = JSON.parse('{"case":"c1","constructor":"x","prototype":"y","tab":"runs"}')
    const w = mountCase(history)
    await flushPromises()
    const strip = w.findComponent({ name: 'PaneTabStrip' })
    expect(strip.exists()).toBe(true)
    strip.vm.$emit('update:modelValue', 'description')
    await flushPromises()
    expect(replaceMock).toHaveBeenCalled()
    const q = replaceMock.mock.calls.at(-1)![0].query as Record<string, string>
    expect(q.case).toBe('c1')
    expect(q.tab).toBe('description')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// ══ openspec simplify-testcase-page: the view's unit pins ══════════════

const DEFECT = { defectId: 'dfc_01M7XRVC02DRKHN6N2J471Q0NB', title: 'Checkout declines', state: 'known', kind: 'match', createdAt: now - 90_000 }
const held = () => new Promise<never>(() => {})
const failed = () => Promise.reject(new Error('the read failed'))

/** `n` runs with one passing attempt each, newest first as the wire */
function runsOf(n: number): HistoryItem[] {
  return Array.from({ length: n }, (_, i) => {
    const k = n - i
    const at = now - i * 60_000 - 60_000
    return hrow(`res_${k}`, 'passed', `run_${k}`, `build-${k}`, { createdAt: at, startMs: at })
  })
}

/** an earlier attempt of the run of `row`, standing under it on the wire */
function earlierAttempt(row: HistoryItem, id: string, over: Partial<HistoryItem> = {}): HistoryItem {
  return { ...row, id, status: 'failed', startMs: row.startMs - 5000, createdAt: row.createdAt - 5, isLatest: false, message: 'first attempt fell over', ...over }
}

/** 14 runs, 16 attempts: the newest run and run_10 were retried */
function deepHistory(): HistoryItem[] {
  const rows = runsOf(14)
  return rows.flatMap((r) =>
    r.testrun.id === 'run_14' || r.testrun.id === 'run_10' ? [r, earlierAttempt(r, `${r.id}_first`)] : [r],
  )
}

interface World {
  history: HistoryItem[]
  /** the history's page.total; absent: every attempt was read */
  total?: number
  item?: Partial<CaseItem>
  caseRead?: () => unknown
  muteRead?: () => unknown
  commentRead?: () => unknown
  links?: unknown
}

function open(o: World) {
  routeApi(/\/testcases$/, o.caseRead ?? envelope([{ ...caseItem(), ...o.item }]))
  routeApi(/\/results$/, envelope(o.history, o.total ?? o.history.length))
  routeApi(/\/mutes/, o.muteRead ?? envelope([]))
  routeApi(/\/comments$/, o.commentRead ?? envelope([], 0))
  routeApi(/\/results\/[^/]+\/defects$/, o.links ?? envelope([]))
  return mount(CaseDetailView, { global: { stubs: { RouterLink: RouterLinkStub } }, attachTo: document.body })
}

async function view(o: World) {
  const w = open(o)
  await flushPromises()
  return w
}
type Wrapper = ReturnType<typeof open>

const rows = (w: Wrapper) => w.findAll('[data-testid="case-history"] > li:not(.sub)')
const subRows = (w: Wrapper) => w.findAll('[data-testid="case-history"] > li.sub')
const headingCount = (w: Wrapper) => w.find('[data-testid="case-runs"] [data-testid="tor-section-count"]')
const tabText = (w: Wrapper) => w.find('[data-testid="case-tab-runs"]').text().replace(/\s+/g, ' ')
const cut = (w: Wrapper) => w.find('[data-testid="case-runs-cut"]')

describe('simplify-testcase-page: one count, of runs (R2)', () => {
  it('P3: 14 runs and 16 attempts read 14 on the tab and on the heading, and the facts hold no count', async () => {
    const w = await view({ history: deepHistory(), item: { runs: 14 } })
    expect(headingCount(w).text()).toBe('14')
    expect(tabText(w)).toContain('14')
    expect(tabText(w)).not.toContain('16')
    expect(w.find('[data-testid="tor-meta"]').text()).not.toMatch(/\d+ runs?\b/)
    // no attempt count anywhere else; the clock's and the calendar's digits are
    // read out first (a run at 04:16, or on the 16th, is not a count)
    expect(w.text().replace(/\d{1,2}:\d{2}|[A-Z][a-z]{2} \d{1,2}(, \d{4})?/g, '')).not.toContain('16')
    expect(cut(w).exists()).toBe(false)
    w.unmount()
  })

  it('P3: one run of one reads 1', async () => {
    const w = await view({ history: runsOf(1), item: { runs: 1 } })
    expect(headingCount(w).text()).toBe('1')
    expect(tabText(w)).toContain('1')
    w.unmount()
  })

  it('P4: a history deeper than the page reads takes the case\u2019s own count, and says the list is cut', async () => {
    const w = await view({ history: runsOf(80), total: 300, item: { runs: 240 } })
    expect(headingCount(w).text()).toBe('240')
    expect(tabText(w)).toContain('240')
    expect(cut(w).text()).toBe('The newest 80 of 240 runs.')
    w.unmount()
  })

  it('P4: the case\u2019s read failed: the grouped number, and no line', async () => {
    const w = await view({ history: runsOf(80), total: 300, caseRead: failed })
    expect(headingCount(w).text()).toBe('80')
    expect(cut(w).exists()).toBe(false)
    w.unmount()
  })

  it('P4: the runs read are the larger number where the aggregate trails a live run', async () => {
    const w = await view({ history: runsOf(3), total: 300, item: { runs: 2 } })
    expect(headingCount(w).text()).toBe('3')
    expect(cut(w).exists()).toBe(false)
    w.unmount()
  })

  it('P4: every attempt read, 3 runs and an aggregate of 14 (retention): 3 twice, and no line', async () => {
    const w = await view({ history: runsOf(3), item: { runs: 14 } })
    expect(headingCount(w).text()).toBe('3')
    expect(tabText(w)).not.toContain('14')
    expect(cut(w).exists()).toBe(false)
    w.unmount()
  })
})

describe('simplify-testcase-page: one row per run (R3)', () => {
  it('P5: one row per run, and the row takes the strip\u2019s own pick (the start time, not the wire order)', async () => {
    const newer = runsOf(2)
    // run_2 on the wire: the passed attempt first, the one that STARTED last second
    const history = [
      { ...newer[0]!, id: 'res_wire_first', status: 'passed', startMs: now - 500_000 } as HistoryItem,
      { ...newer[0]!, id: 'res_started_last', status: 'failed', startMs: now - 100 } as HistoryItem,
      newer[1]!,
    ]
    const w = await view({ history })
    expect(rows(w)).toHaveLength(2)
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells.at(-1)!.attributes('data-status')).toBe('failed')
    expect(rows(w)[0]!.find('[data-status]').attributes('data-status')).toBe('failed')
    expect(rows(w)[0]!.attributes('data-result')).toBe('res_started_last')
    w.unmount()
  })

  it('P5: 14 runs are 14 rows, newest first', async () => {
    const w = await view({ history: deepHistory() })
    expect(rows(w)).toHaveLength(14)
    expect(rows(w)[0]!.find('.ttestrun').text()).toBe('build-14')
    expect(rows(w)[13]!.find('.ttestrun').text()).toBe('build-1')
    w.unmount()
  })

  it('P6: the earlier attempt is closed at first; "\u00d72" opens it under its row, and closes it', async () => {
    const w = await view({ history: deepHistory() })
    expect(subRows(w)).toHaveLength(0)
    const toggles = w.findAll('[data-testid="case-run-toggle"]')
    expect(toggles).toHaveLength(2)
    const toggle = toggles[0]!
    expect(toggle.text()).toBe('\u00d72')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.attributes('aria-label')).toBe('\u00d72: Show 1 earlier attempt')
    expect(toggle.attributes('title')).toBe('Show 1 earlier attempt')

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(toggle.attributes('aria-label')).toBe('\u00d72: Hide 1 earlier attempt')
    expect(subRows(w)).toHaveLength(1)
    const sub = subRows(w)[0]!
    // under its own run's row, not at the list's end
    const all = w.findAll('[data-testid="case-history"] > li')
    expect(all[1]!.attributes('data-result')).toBe('res_14_first')
    expect(sub.text()).toContain('first attempt fell over')
    expect(sub.text()).toContain('attempt 1')
    expect(sub.find('[data-status]').attributes('data-status')).toBe('failed')
    expect(sub.findComponent(RouterLinkStub).props('to')).toMatchObject({ params: { testrunId: 'run_14' }, hash: '#res_14_first' })

    await toggle.trigger('click')
    expect(subRows(w)).toHaveLength(0)
    w.unmount()
  })

  it('P6: two earlier attempts read a plural, newest first', async () => {
    const [run] = runsOf(1)
    const w = await view({
      history: [run!, earlierAttempt(run!, 'res_second'), earlierAttempt(run!, 'res_first', { startMs: run!.startMs - 9000 })],
    })
    const toggle = w.find('[data-testid="case-run-toggle"]')
    expect(toggle.attributes('aria-label')).toBe('\u00d73: Show 2 earlier attempts')
    await toggle.trigger('click')
    expect(subRows(w).map((r) => r.attributes('data-result'))).toEqual(['res_second', 'res_first'])
    expect(subRows(w)[0]!.text()).toContain('attempt 2')
    w.unmount()
  })

  it('the message is the failure\u2019s first line; the whole of it stands in the title; no retry or superseded badge', async () => {
    const [run] = runsOf(1)
    const w = await view({ history: [{ ...run!, status: 'failed', message: 'expected 1\nat Cart.total', retryOf: 'x', isLatest: false }] })
    const msg = rows(w)[0]!.find('.tmsg')
    expect(msg.text()).toBe('expected 1')
    expect(msg.attributes('title')).toBe('expected 1\nat Cart.total')
    expect(rows(w)[0]!.text()).not.toMatch(/retry|superseded/)
    w.unmount()
  })

  it('a row and an opened attempt keep their date: the absolute time is the title and is read with the time', async () => {
    const [run] = runsOf(1)
    const first = earlierAttempt(run!, 'res_first', { createdAt: run!.createdAt - 86_400_000 })
    const w = await view({ history: [run!, first] })
    await w.find('[data-testid="case-run-toggle"]').trigger('click')
    expect(rows(w)[0]!.find('.tmeta').attributes('title')).toBe(absTime(run!.createdAt))
    expect(subRows(w)[0]!.find('.tmeta').attributes('title')).toBe(absTime(first.createdAt))
    // a title on a plain span names nothing: the date is also in its text
    expect(rows(w)[0]!.find('.tmeta').text()).toContain(absTime(run!.createdAt))
    expect(subRows(w)[0]!.find('.tmeta').text()).toContain(absTime(first.createdAt))
    w.unmount()
  })

  it('P16: the session flags ride every row\u2019s link and every opened attempt\u2019s', async () => {
    routeState.query = { show: 'hidden' }
    const w = await view({ history: deepHistory() })
    for (const t of w.findAll('[data-testid="case-run-toggle"]')) await t.trigger('click')
    expect(subRows(w), 'both retried runs opened').toHaveLength(2)
    const links = w.find('[data-testid="case-history"]').findAllComponents(RouterLinkStub)
    expect(links).toHaveLength(16)
    for (const a of links) expect((a.props('to') as { query: unknown }).query).toEqual({ show: 'hidden' })
    w.unmount()
  })
})

describe('simplify-testcase-page: the strip in the one section (R1, R4)', () => {
  it('P1: one section named Runs, the strip before the list', async () => {
    const w = await view({ history: deepHistory() })
    const section = w.find('[data-testid="case-runs"]')
    expect(section.find('h3').text()).toContain('Runs')
    expect(w.findAll('h3').map((h) => h.text())).not.toContain('History')
    expect(w.text()).not.toContain('Runs over time')
    const order = section.findAll('[data-testid="case-lastruns"], [data-testid="case-history"]').map((n) => n.attributes('data-testid'))
    expect(order).toEqual(['case-lastruns', 'case-history'])
    w.unmount()
  })

  it('P7: one run is a row and no strip; two runs have the strip', async () => {
    const one = await view({ history: runsOf(1) })
    expect(rows(one)).toHaveLength(1)
    expect(one.find('[data-testid="case-lastruns"]').exists()).toBe(false)
    one.unmount()
    routes.length = 0
    const two = await view({ history: runsOf(2) })
    expect(two.find('[data-testid="case-lastruns"]').exists()).toBe(true)
    two.unmount()
  })

  it('P8: the strip here reads "Last 10 runs" and "oldest to newest" alone', async () => {
    const w = await view({ history: deepHistory() })
    const strip = w.find('[data-testid="case-lastruns"]')
    expect(strip.find('h3').text()).toBe('Last 10 runs')
    expect(strip.find('[data-testid="lrs-count"]').text()).toBe('oldest to newest')
    w.unmount()
  })
})

describe('simplify-testcase-page: the defect line at zero (R5)', () => {
  const verb = (w: Wrapper) => w.find('[data-testid="result-defect-links-attach"]')
  const sentence = (w: Wrapper) => w.find('[data-testid="result-defect-links-empty"]')
  const failing = () => [hrow('res_fail', 'failed', 'run_1', 'err-lane#1')]
  beforeEach(async () => {
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().profile = { kind: 'anonymous' } as never
  })

  it('P10: the heading names the run, one sentence, "Attach a defect"', async () => {
    const w = await view({ history: failing() })
    const section = w.find('[data-testid="case-defect-links"]')
    expect(section.find('h3').text()).toBe('Latest failure in err-lane#1')
    expect(sentence(w).text()).toBe('No defect linked yet.')
    expect(verb(w).text()).toBe('Attach a defect')
    expect(verb(w).attributes('title')).toMatch(/^Attach a defect by hand: /)
    expect(section.text()).not.toContain('Automatic matching')
    w.unmount()
  })

  it('P10: the last result\u2019s links never word the verb of the next one', async () => {
    routeApi(/\/results\/res_a\/defects$/, envelope([DEFECT]))
    routeApi(/\/results\/res_b\/defects$/, held)
    const w = mount(ResultDefectLinks, {
      props: { project: 'p1', resultId: 'res_a', runRef: 'build-1' },
      global: { stubs: { RouterLink: RouterLinkStub } },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.find('[data-testid="result-defect-links-attach"]').text()).toBe('Attach another defect')
    await w.setProps({ resultId: 'res_b' })
    expect(w.find('[data-testid="result-defect-links-attach"]').text()).toBe('Attach a defect')
    w.unmount()
  })

  it('P10: with one defect the verb reads "Attach another defect"', async () => {
    const w = await view({ history: failing(), links: envelope([DEFECT]) })
    expect(verb(w).text()).toBe('Attach another defect')
    expect(verb(w).attributes('title')).toMatch(/^Attach another defect by hand: /)
    w.unmount()
  })

  it('P10: while the links are asked, and where their read failed, the verb claims none and no sentence stands', async () => {
    const asked = await view({ history: failing(), links: held })
    expect(verb(asked).text()).toBe('Attach a defect')
    expect(sentence(asked).exists()).toBe(false)
    asked.unmount()
    routes.length = 0
    const lost = await view({ history: failing(), links: failed })
    expect(verb(lost).text()).toBe('Attach a defect')
    expect(sentence(lost).exists()).toBe(false)
    lost.unmount()
  })
})

describe('simplify-testcase-page: no runs, once (R6)', () => {
  it('P11: one empty state, no strip, no count, no duration, though the aggregate still says 14', async () => {
    const w = await view({ history: [], item: { runs: 14, durationP50: 0, durationP95: 0 } })
    expect(w.findAllComponents({ name: 'TorEmptyState' })).toHaveLength(1)
    expect(w.text()).toContain('No runs to show')
    expect(w.text()).toContain('Its runs were removed or are hidden. A new result brings the history back.')
    expect(w.find('[data-testid="case-lastruns"]').exists()).toBe(false)
    expect(headingCount(w).exists()).toBe(false)
    expect(tabText(w)).not.toMatch(/\d/)
    const meta = w.find('[data-testid="tor-meta"]').text()
    expect(meta).not.toMatch(/p50|p95/)
    expect(meta).toContain('first seen')
    for (const nothing of ['No history', 'No retained results', 'Last 0 runs']) expect(w.text()).not.toContain(nothing)
    w.unmount()
  })

  it('a case with runs keeps its durations', async () => {
    const w = await view({ history: runsOf(1), item: { durationP50: 1200, durationP95: 2000 } })
    expect(w.find('[data-testid="tor-meta"]').text()).toMatch(/p50 .*p95/)
    w.unmount()
  })
})

describe('simplify-testcase-page: the name first (R7)', () => {
  const head = (w: Wrapper) => w.find('[data-testid="case-head"]')
  const title = (w: Wrapper) => w.find('h1').text()

  it('P12: no header and no title while the case is asked, though the history and the mutes answered', async () => {
    const w = await view({ history: runsOf(2), caseRead: held })
    expect(head(w).exists()).toBe(false)
    expect(w.find('h1').exists()).toBe(false)
    expect(w.find('[data-testid="case-history"]').exists()).toBe(false)
    w.unmount()
  })

  it('P12: the case is asked beside the history and the mutes, not after them', async () => {
    const w = open({ history: [], caseRead: held, muteRead: held })
    const asked = apiMock.mock.calls.map((c) => String(c[0]))
    expect(asked.some((p) => p.endsWith('/testcases'))).toBe(true)
    expect(asked.some((p) => p.endsWith('/comments'))).toBe(true)
    w.unmount()
  })

  it('P12: a second read of the same case keeps the page drawn (a case without runs too)', async () => {
    const w = await view({ history: [] })
    routeApi(/\/hide$/, {}, 'POST')
    routeApi(/\/testcases$/, held)
    const menu = w.findComponent({ name: 'TorToolbarMore' })
    const items = menu.props('items') as { key: string; action: () => void }[]
    items.find((i) => i.key === 'hide')!.action()
    await flushPromises()
    // the read is out and the header, the title and the tab stand
    expect(apiMock.mock.calls.filter((c) => String(c[0]).endsWith('/testcases'))).toHaveLength(2)
    expect(head(w).exists()).toBe(true)
    expect(title(w)).toBe('Case one')
    expect(w.find('[data-testid="case-runs"]').exists()).toBe(true)
    w.unmount()
  })

  it('P13: the case\u2019s read fails: the newest result\u2019s name, and the runs are listed', async () => {
    const history = runsOf(2)
    history[0]!.name = 'the newest name'
    history[1]!.name = 'an older name'
    const w = await view({ history, caseRead: failed })
    expect(title(w)).toBe('the newest name')
    expect(rows(w)).toHaveLength(2)
    w.unmount()
  })

  it('P13: the case\u2019s read fails on a muted case: the newest result\u2019s full name is the last fact, not the reason', async () => {
    const history = runsOf(2)
    history[0]!.fullName = 'shop.cart.newest'
    history[1]!.fullName = 'shop.cart.older'
    const mute = { id: 'm1', projectId: 'p1', caseId: 'c1', reason: 'waiting on the vendor', createdBy: 'u1', createdAt: now }
    const w = await view({ history, caseRead: failed, muteRead: () => envelope([mute]) })
    const facts = w.findAll('[data-testid="tor-meta"] .tor-meta-item').map((f) => f.text().replace(/\u200B/g, ''))
    expect(facts).toContain('muted: waiting on the vendor')
    expect(facts.at(-1)).toBe('shop.cart.newest')
    w.unmount()
  })

  it('P13: with no name anywhere the title is the short id, never the full one', async () => {
    const id = 'cd4ac5d81db6e2439bf708f99'
    routeState.params = { project: 'p1', caseId: id }
    const w = await view({ history: [], caseRead: failed })
    expect(title(w)).toBe(shortId('case', id))
    expect(head(w).text()).not.toContain(id)
    w.unmount()
  })

  it('the full name is the title of a case without a name, and no id stands among the facts', async () => {
    const id = 'cd4ac5d81db6e2439bf708f99'
    routeState.params = { project: 'p1', caseId: id }
    const w = await view({ history: runsOf(1), item: { id, name: '', fullName: 'shop.cart.keeps' } })
    expect(title(w)).toBe('shop.cart.keeps')
    expect(w.find('[data-testid="tor-meta"]').text()).not.toContain(id)
    w.unmount()
  })

  it('P13: the mutes\u2019 read fails: the note, and the page stands', async () => {
    const w = await view({ history: runsOf(2), muteRead: failed })
    expect(w.find('[data-testid="mutes-error"]').text()).toContain('Mute state did not load')
    expect(title(w)).toBe('Case one')
    w.unmount()
  })

  it('P12: a move to a case whose own read fails keeps nothing of the last case', async () => {
    const params = reactive({ project: 'p1', caseId: 'c1' })
    routeState.params = params
    const w = await view({ history: runsOf(2) })
    expect(title(w)).toBe('Case one')
    routeApi(/\/testcases$/, failed)
    routeApi(/\/results$/, envelope(runsOf(1).map((r) => ({ ...r, name: 'the next case' }))))
    params.caseId = 'c2'
    await flushPromises()
    expect(title(w)).toBe('the next case')
    w.unmount()
  })

  it('P13: the comment count holds nothing back', async () => {
    const w = await view({ history: runsOf(2), commentRead: held })
    expect(title(w)).toBe('Case one')
    expect(rows(w)).toHaveLength(2)
    w.unmount()
  })
})

// ══ openspec fix-late-answers-and-order item 1, lot 3: the case page names a
// run's latest attempt by ONE rule, the start-time rule its strip already
// uses; the wire's order never decides it ═════════════════════════════════

describe('fix-late-answers-and-order item 1: the case page names a run’s latest attempt by one rule (lot 3)', () => {
  const head = (w: Wrapper) => w.find('[data-testid="case-head"]')
  const title = (w: Wrapper) => w.find('h1').text()
  const chip = (w: Wrapper) => head(w).find('.tor-status-chip')
  const facts = (w: Wrapper) => w.findAll('[data-testid="tor-meta"] .tor-meta-item').map((f) => f.text().replace(/\u200B/g, ''))
  const section = (w: Wrapper) => w.find('[data-testid="case-defect-links"]')
  const feedsAsked = () => apiMock.mock.calls.map((c) => String(c[0])).filter((p) => p.endsWith('/defects'))

  /** one run, two failing attempts, the wire answering the OLDER first (the
   *  server's old default order; a feed may answer either way). The first
   *  attempt broke on a fixture, the retry failed on an assertion: both are
   *  failing (a target each for the defect line) and their statuses differ,
   *  so the chip's pin can red the reader that takes the wire's first row */
  function retriedRun(): { older: HistoryItem; newer: HistoryItem } {
    const at = now - 60_000
    const older = hrow('res_older', 'broken', 'run_retry', 'nightly-2026-12-30', {
      startMs: at, seq: 1, createdAt: at, isLatest: false,
      name: 'the older name', fullName: 'pkg / the older name',
      message: 'fixture error: the page never loaded',
    })
    const newer = hrow('res_newer', 'failed', 'run_retry', 'nightly-2026-12-30', {
      startMs: at + 5000, seq: 2, createdAt: at, isLatest: true,
      name: 'the newer name', fullName: 'pkg / the newer name',
      message: 'AssertionError: 5898 != 6797',
    })
    return { older, newer }
  }

  it('the wire answers the older attempt first: the chip is the newer attempt’s status, the defect line names the newer attempt’s defect and its testrun, and its verb targets the newer attempt’s result, never "No defect linked yet"', async () => {
    const { older, newer } = retriedRun()
    routeApi(/\/testcases$/, envelope([caseItem()]))
    routeApi(/\/results$/, envelope([older, newer]))
    routeApi(/\/mutes/, envelope([]))
    routeApi(/\/comments$/, envelope([], 0))
    // the defect sits on the NEWER attempt alone (the specific route stands
    // after the generic one: the router reads the last match first)
    routeApi(/\/results\/[^/]+\/defects$/, envelope([]))
    routeApi(/\/results\/res_newer\/defects$/, envelope([DEFECT]))
    const w = mount(CaseDetailView, { attachTo: document.body, global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    // the header's chip: the newer attempt's status
    expect(chip(w).attributes('data-status')).toBe('failed')
    // the defect line: the run, and the NEWER attempt's defect
    expect(section(w).exists()).toBe(true)
    expect(section(w).text()).toContain('Latest failure in')
    expect(section(w).text()).toContain('nightly-2026-12-30')
    expect(section(w).find('[data-testid="result-defect-links-primary-dfc_01M7XRVC02DRKHN6N2J471Q0NB"]').exists()).toBe(true)
    expect(section(w).text()).not.toContain('No defect linked yet')
    // the verb's target: the newer attempt's result (the scope the attach
    // writes under), and the links feed asked for it alone
    expect(w.findComponent(ResultDefectLinks).props('resultId')).toBe('res_newer')
    expect(feedsAsked()).toContain('/api/v1/projects/p1/results/res_newer/defects')
    expect(feedsAsked()).not.toContain('/api/v1/projects/p1/results/res_older/defects')
    w.unmount()
  })

  it('the case’s own read failed: the title and the identity fall back to the newer attempt’s name, and the chip to its status', async () => {
    const { older, newer } = retriedRun()
    const w = await view({ history: [older, newer], caseRead: failed })
    expect(title(w)).toBe('the newer name')
    expect(facts(w).at(-1)).toBe('pkg / the newer name')
    expect(chip(w).attributes('data-status')).toBe('failed')
    w.unmount()
  })
})
