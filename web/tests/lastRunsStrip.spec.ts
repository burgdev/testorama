/**
 * LastRunsStrip spec (openspec add-analytics-foundations §4 item 7):
 * the pure view models (per-run collapse with the start-time retry
 * rule, the composed identity labels with honest thin-data
 * degradation, the count line) + the component in both data modes
 * (data-in: zero fetches; fetch: the routed case-history endpoint),
 * the "this run" mark, and the never-color-alone contract.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { HistoryItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

const { lastRunCells, lastRunCountLine, lastRunLabels, lastRunTitle, lastRunWindow, fittedCount, runAttempts, runIdentityOf, latestAttempt, newerAttempt, newestFirst } = await import('@/lib/lastRuns')
const LastRunsStrip = (await import('@/components/analytics/LastRunsStrip.vue')).default

// the strip's cells are ROUTER-LINKS whose targets carry route.query
// (the 85a3f48 query-keep law — backContract.spec.ts pins the flags);
// the component reads useRoute(), so every mount installs a real
// memory router parked at a report-shaped path
const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
async function stripRouter(path = '/spaces/general/projects/demo/testruns/run_A/report') {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  return router
}

beforeEach(() => {
  vi.clearAllMocks()
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

// ── fixtures ─────────────────────────────────────────────────────────────────

const historyItem = (over: Partial<HistoryItem> = {}): HistoryItem =>
  ({
    id: 'res_1',
    caseId: 'case_1',
    name: 'cart export',
    fullName: 'tests/test_cart.py::test_export',
    stableKey: 'k1',
    status: 'passed',
    duration: 1200,
    createdAt: 1700000000000,
    startMs: 1700000000000,
    seq: 1,
    flaky: false,
    flakyHint: false,
    testrun: { id: 'run_01AAA', title: 'suite #1', lifecycle: 'finished', createdAt: 1700000000000 },
    ...over,
  }) as HistoryItem

const run = (id: string, title: string) => ({ id, title, lifecycle: 'finished' as const, createdAt: 0 })

// ── pure view models ─────────────────────────────────────────────────────────

describe('pure: lastRunCells (one cell per RUN, the start-time retry rule)', () => {
  it('collapses retries to the latest attempt by startMs, ties by seq', () => {
    const cells = lastRunCells([
      historyItem({ id: 'a1', startMs: 5, seq: 2, status: 'failed', testrun: run('run_A', 'A') }),
      historyItem({ id: 'a0', startMs: 1, seq: 1, status: 'passed', testrun: run('run_A', 'A') }),
      historyItem({ id: 'a2', startMs: 5, seq: 3, status: 'passed', testrun: run('run_A', 'A') }),
    ])
    expect(cells).toHaveLength(1)
    expect(cells[0]!.entry.id).toBe('a2')
    expect(cells[0]!.retries).toBe(2)
  })

  it('orders oldest to newest and keeps only the last N runs', () => {
    const mk = (i: number) => historyItem({ id: `r${i}`, createdAt: i, startMs: i, testrun: run(`run_${i}`, `#${i}`) })
    const cells = lastRunCells([mk(9), mk(1), mk(5), mk(3)], { max: 3 })
    expect(cells.map((c) => c.entry.testrun.id)).toEqual(['run_3', 'run_5', 'run_9'])
  })

  it('marks the viewed run and nothing else', () => {
    const cells = lastRunCells(
      [
        historyItem({ testrun: run('run_A', 'A') }),
        historyItem({ testrun: run('run_B', 'B') }),
      ],
      { currentRunId: 'run_B' },
    )
    expect(cells.map((c) => c.isCurrent)).toEqual([false, true])
  })
})

describe('pure: the B1A-03 fit law — the strip fits its pane, the current run always visible', () => {
  const mk = (i: number) => historyItem({ id: `r${i}`, createdAt: i, startMs: i, testrun: run(`run_${i}`, `suite #1`) })

  it('fittedCount: floor((w+gap)/(cell+gap)) clamped to [1, max] — 750px fits 9 of 10', () => {
    expect(fittedCount(750)).toBe(9)
    expect(fittedCount(832)).toBe(10)
    expect(fittedCount(400)).toBe(4) // 4 cells: 4·76+3·8=328 ≤ 400 < 5·76+4·8=412
    expect(fittedCount(40)).toBe(1) // never zero: one cell always renders
    expect(fittedCount(9999)).toBe(10) // never more than the limit
  })

  it('lastRunWindow keeps the NEWEST n cells (the oldest drops first, never the current)', () => {
    const cells = lastRunCells([mk(0), mk(1), mk(2), mk(3), mk(4), mk(5), mk(6), mk(7), mk(8), mk(9)], { currentRunId: 'run_9' })
    const w = lastRunWindow(cells, 9)
    expect(w).toHaveLength(9)
    expect(w.map((c) => c.entry.testrun.id)).toEqual(['run_1', 'run_2', 'run_3', 'run_4', 'run_5', 'run_6', 'run_7', 'run_8', 'run_9'])
    expect(w.at(-1)?.isCurrent).toBe(true) // the current run survived the fit
  })

  it('lastRunWindow ENDS AT the current run when the current is older than the newest n (an old viewed run keeps its you-are-here cell)', () => {
    const cells = lastRunCells([mk(0), mk(1), mk(2), mk(3), mk(4), mk(5), mk(6), mk(7), mk(8), mk(9)], { currentRunId: 'run_2' })
    const w = lastRunWindow(cells, 4)
    expect(w.map((c) => c.entry.testrun.id)).toEqual(['run_0', 'run_1', 'run_2'])
    expect(w.some((c) => c.isCurrent)).toBe(true)
  })

  it('lastRunWindow with no current run keeps the newest n', () => {
    const cells = lastRunCells([mk(0), mk(1), mk(2), mk(3)])
    expect(lastRunWindow(cells, 2).map((c) => c.entry.testrun.id)).toEqual(['run_2', 'run_3'])
  })

  it('labels are the day or the time, never the repeated identity tail (B1A-03: eight cells reading "#1 · Nov 9" carry no signal)', () => {
    const day = (n: number, h = 10) => new Date(2026, 10, n, h, 0).getTime()
    const spansDays = lastRunCells([
      historyItem({ createdAt: day(1), testrun: run('run_A', 'suite #1') }),
      historyItem({ createdAt: day(2), testrun: run('run_B', 'suite #1') }),
    ])
    const [a, b] = lastRunLabels(spansDays)
    expect(a).toMatch(/^[A-Za-z]{3} \d{1,2}$/) // "Nov 1": the day alone, no "#1 ·" prefix
    expect(b).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    expect(a).not.toContain('#1')
    const sameDay = lastRunCells([
      historyItem({ createdAt: day(1, 9), testrun: run('run_A', 'suite #1') }),
      historyItem({ createdAt: day(1, 11), testrun: run('run_B', 'suite #1') }),
    ])
    // the uniform law (the review fix): the FIRST cell of each day
    // carries the date; same-day neighbours keep the short form
    expect(lastRunLabels(sameDay)[0]).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    expect(lastRunLabels(sameDay)[1]).toMatch(/^\d{1,2}:\d{2}$/)
  })
})

describe('pure: labels degrade honestly (the chart-label model)', () => {
  const day = (n: number, h = 10) => new Date(2026, 10, n, h, 0).getTime()
  it('labels are the day alone (B1A-03); the identity rides the tooltip, not the cell', () => {
    const cells = lastRunCells([
      historyItem({ createdAt: day(1), testrun: { ...run('run_01M6VZA2NM02VB4BP69STV7QT7', 'suite #25') } }),
      historyItem({ createdAt: day(2), testrun: { ...run('run_01M6VZA2NM02VB4BP69STV7Q77', undefined as unknown as string) } }),
    ])
    const [a, b] = lastRunLabels(cells)
    expect(a).toMatch(/^[A-Za-z]{3} \d{1,2}$/) // spans days: the day
    expect(b).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    expect(a).not.toContain('#25')
    expect(b).not.toContain('RUN-')
  })
  it('the first cell of each day carries the date; same-day neighbours keep the time (the review fix)', () => {
    const sameDay = lastRunCells([
      historyItem({ createdAt: day(1, 9), testrun: run('run_A', '#1') }),
      historyItem({ createdAt: day(1, 11), testrun: run('run_B', '#2') }),
    ])
    expect(lastRunLabels(sameDay)[0]).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    expect(lastRunLabels(sameDay)[1]).toMatch(/^\d{1,2}:\d{2}$/)
    const spansDays = lastRunCells([
      historyItem({ createdAt: day(1), testrun: run('run_A', '#1') }),
      historyItem({ createdAt: day(2), testrun: run('run_B', '#2') }),
    ])
    expect(lastRunLabels(spansDays)[0]).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
  })
  it('B1AR2-02: same-day neighbours drop the day — no label truncates into its twin', () => {
    // the capture's shape: three runs on Nov 9 at 21:0x + one on Nov 10.
    // At 390 the day+time form truncated all three to an identical
    // "Nov 9, 21:…". The day rides only the day-CHANGE cell; the
    // same-day cells keep the short time-only form (it fits the 76px
    // cell, so the minutes never fall off the edge).
    const t = (n: number, h: number, min: number) => new Date(2026, 10, n, h, min).getTime()
    const cells = lastRunCells([
      historyItem({ createdAt: t(9, 21, 4), testrun: run('run_A', '#5') }),
      historyItem({ createdAt: t(9, 21, 37), testrun: run('run_B', '#6') }),
      historyItem({ createdAt: t(9, 21, 52), testrun: run('run_C', '#7') }),
      historyItem({ createdAt: t(10, 9, 15), testrun: run('run_D', '#8') }),
    ])
    const labels = lastRunLabels(cells)
    // the day rides the FIRST cell of its day (the review fix): the
    // first Nov-9 cell reads "Nov 9"; its same-day neighbours read the
    // time (both fit the 76px cell, so nothing falls off the edge)
    expect(labels[0]).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    expect(labels[1]).toMatch(/^\d{1,2}:\d{2}$/)
    expect(labels[2]).toMatch(/^\d{1,2}:\d{2}$/)
    expect(labels[3]).toMatch(/^[A-Za-z]{3} \d{1,2}$/)
    // and no two visible cells read identical
    expect(new Set(labels).size).toBe(labels.length)
  })
  it('two runs a day at the same times: the second day\u2019s time stays the time', () => {
    const at = (day: number, hour: number) => new Date(2026, 10, day, hour, 0).getTime()
    const labels = lastRunLabels(
      lastRunCells([8, 9].flatMap((d) => [2, 14].map((h) => historyItem({ createdAt: at(d, h), testrun: run(`run_${d}_${h}`, `suite #${d}${h}`) })))),
    )
    expect(labels).toHaveLength(4)
    expect(labels[1]).toBe('14:00')
    expect(labels[3]).toBe('14:00')
  })

  it('B1AR2-02: colliding time-only labels disambiguate by the identity tail', () => {
    const t = (min: number) => new Date(2026, 10, 9, 21, min).getTime()
    // the first-of-day cell carries the date; two SAME-MINUTE
    // neighbours collide in the time-only form — the later gets the tail
    const labels = lastRunLabels(
      lastRunCells([
        historyItem({ createdAt: t(4), testrun: run('run_01AAA', 'suite #7') }),
        historyItem({ createdAt: t(4), testrun: run('run_01BBB', 'suite #8') }),
        historyItem({ createdAt: t(4), testrun: run('run_01CCC', 'suite #9') }),
      ]),
    )
    expect(new Set(labels).size).toBe(3)
    // the first same-minute neighbour is plain; the SECOND collides with
    // it and takes the identity tail
    expect(labels[1]).toBe('21:04')
    expect(labels[2]).toContain('#9')
  })
  it('the count line says what exists: full vs so-far, singular vs plural', () => {
    const cell = () => ({ entry: historyItem(), isCurrent: false, retries: 0 })
    expect(lastRunCountLine(Array.from({ length: 10 }, cell), 10, 10)).toBe(
      '10 runs · oldest to newest',
    )
    expect(lastRunCountLine([cell()], 1, 10)).toBe('1 run so far · oldest to newest')
  })
  it('B1AR2-01: a CLIPPED pane never says "so far" — the count names the true history', () => {
    // the capture's exact shapes: History 12 under a 9-cell desktop pane
    // and a 4-cell compact pane. "So far" would claim 9 (or 4) is all
    // there is; the true count line names the history depth instead.
    const cell = () => ({ entry: historyItem(), isCurrent: false, retries: 0 })
    const nine = Array.from({ length: 9 }, cell)
    const four = Array.from({ length: 4 }, cell)
    expect(lastRunCountLine(nine, 12, 10)).toBe('9 of 12 runs · oldest to newest')
    expect(lastRunCountLine(four, 12, 10)).toBe('4 of 12 runs · oldest to newest')
    // the full-history forms stay: "so far" ONLY when the whole history
    // is thinner than the limit, the bare count when the strip is full
    const seven = Array.from({ length: 7 }, cell)
    const ten = Array.from({ length: 10 }, cell)
    expect(lastRunCountLine(seven, 7, 10)).toBe('7 runs so far · oldest to newest')
    expect(lastRunCountLine(ten, 10, 10)).toBe('10 runs · oldest to newest')
  })
  it('the title carries ref, status, duration, retries and the this-run mark (never color alone)', () => {
    const cell = { entry: historyItem({ status: 'failed', duration: 2500, testrun: run('run_A', 'suite #7') }), isCurrent: true, retries: 1 }
    const t = lastRunTitle(cell, (ms) => `T${ms}`, (ms) => `${ms}ms`)
    expect(t).toContain('suite #7')
    expect(t).toContain('failed')
    expect(t).toContain('2500ms')
    expect(t).toContain('1 retry before')
    expect(t).toContain('this run')
  })
  it('runIdentityOf prefers the #N tail, falls back to the short id', () => {
    expect(runIdentityOf(historyItem({ testrun: run('run_01AAA', 'suite #12') }))).toBe('#12')
    expect(runIdentityOf(historyItem({ testrun: run('run_01M6VZA2NM02VB4BP69STV7QT7', 'suite') }))).toBe('RUN-STV7QT7')
  })
})

// ── the component ────────────────────────────────────────────────────────────

async function mountStrip(props: Record<string, unknown>, path?: string) {
  const w = mount(LastRunsStrip, {
    props: { project: 'demo', ...props },
    global: { plugins: [await stripRouter(path)], stubs: { RouterLink: RouterLinkStub } },
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

describe('LastRunsStrip: data-in mode (zero fetches)', () => {
  it('renders one linked cell per run with status + label, the viewed run marked', async () => {
    const w = await mountStrip({
      history: [
        historyItem({ id: 'old', status: 'passed', createdAt: 1, startMs: 1, testrun: run('run_A', '#1') }),
        historyItem({ id: 'now', status: 'failed', createdAt: 2, startMs: 2, testrun: run('run_B', '#2') }),
      ],
      currentRunId: 'run_B',
    })
    expect(apiMock).not.toHaveBeenCalled()
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells).toHaveLength(2)
    expect(cells[0]!.attributes('data-status')).toBe('passed')
    expect(w.findAll('.cell')[1]!.attributes('data-current')).toBe('true')
    const links = w.findAllComponents(RouterLinkStub)
    expect(links[0]!.props('to')).toMatchObject({ name: 'testrun-report', params: { testrunId: 'run_A' }, hash: '#old' })
    expect(w.find('[data-testid="lrs-count"]').text()).toContain('2 runs so far')
    expect(cells[1]!.text()).toContain('this run')
  })

  it('says first run plainly for a single-cell history', async () => {
    const w = await mountStrip({ history: [historyItem({ testrun: run('run_A', '#1') })], currentRunId: 'run_A' })
    expect(w.find('[data-testid="lrs-count"]').text()).toContain('first run: this one')
  })

  it('B1AR2-01: a history deeper than the limit counts the TRUE depth ("10 of 12", never "so far")', async () => {
    // jsdom has no ResizeObserver, so the pane fits the limit: 12 runs
    // render 10 cells, and the count line names the history, not the fit
    const runs = Array.from({ length: 12 }, (_, i) =>
      historyItem({ id: `r${i}`, createdAt: i + 1, startMs: i + 1, testrun: run(`run_${i}`, `#${i}`) }),
    )
    const w = await mountStrip({ history: runs })
    const count = w.find('[data-testid="lrs-count"]').text()
    expect(count).toContain('10 of 12 runs')
    expect(count).not.toContain('so far')
    // the heading keeps its fitted-N meaning
    expect(w.find('h3.tor-eyebrow').text()).toBe('Last 10 runs')
    expect(w.findAll('[data-testid^="lrs-cell-"]')).toHaveLength(10)
    w.unmount()
  })
})

describe('LastRunsStrip: fetch mode (the routed case-history endpoint)', () => {
  it('fetches once with the window + order and renders the cells', async () => {
    apiMock.mockResolvedValue({
      data: [
        historyItem({ id: 'n1', createdAt: 2, startMs: 2, testrun: run('run_B', '#2') }),
        historyItem({ id: 'n0', createdAt: 1, startMs: 1, testrun: run('run_A', '#1') }),
      ],
    })
    const w = await mountStrip({ caseId: 'case_1', currentRunId: 'run_B' })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/testcases/case_1/results',
      expect.objectContaining({ params: expect.objectContaining({ order: 'created:desc' }) }),
    )
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells).toHaveLength(2)
    expect(cells[0]!.attributes('data-testid')).toBe('lrs-cell-0') // oldest first
  })

  it('shows the honest error and empty states, never a dead spinner', async () => {
    apiMock.mockRejectedValue(new Error('route gone'))
    const w = await mountStrip({ caseId: 'case_1' })
    await flushPromises()
    expect(w.find('[data-testid="lrs-error"]').text()).toContain('route gone')

    apiMock.mockResolvedValue({ data: [] })
    const w2 = await mountStrip({ caseId: 'case_1' })
    await flushPromises()
    expect(w2.find('[data-testid="lrs-empty"]').text()).toContain('No history yet')
  })

  it('clears the previous case\u2019s cells when the caseId changes or empties (review fix 7)', async () => {
    apiMock.mockResolvedValue({ data: [historyItem({ id: 'a', createdAt: 1, startMs: 1, testrun: run('run_A', '#1') })] })
    const w = await mountStrip({ caseId: 'case_1' })
    await flushPromises()
    expect(w.findAll('[data-testid^="lrs-cell-"]')).toHaveLength(1)

    // the refetch hangs: the old case\u2019s cells must not linger meanwhile
    apiMock.mockImplementation(() => new Promise(() => {}))
    // setProps' Partial<> typing cannot see SFC prop names (the repo's
    // standing workaround, caseCollab.spec)
    await w.setProps({ caseId: 'case_2' } as never)
    await flushPromises()
    expect(w.findAll('[data-testid^="lrs-cell-"]')).toHaveLength(0)
    expect(w.find('[data-testid="lrs-loading"]').exists()).toBe(true)

    await w.setProps({ caseId: '' } as never)
    await flushPromises()
    expect(w.find('[data-testid="lrs-loading"]').exists()).toBe(false)
    expect(w.find('[data-testid="lrs-empty"]').text()).toContain('No history yet')
  })

  it('surfaces the endpoint\u2019s purged state, never "never ran" (review fix 8)', async () => {
    apiMock.mockResolvedValue({ data: [], page: { state: 'purged' } })
    const w = await mountStrip({ caseId: 'case_1' })
    await flushPromises()
    expect(w.find('[data-testid="lrs-empty"]').exists()).toBe(false)
    const p = w.find('[data-testid="lrs-purged"]')
    expect(p.text()).toContain('purged')
    expect(p.text()).toContain('ran before')
  })
})

describe('LastRunsStrip: fetch-mode races and partial data (review fix 11)', () => {
  it('drops an out-of-order resolve when the case changes mid-flight', async () => {
    let resolveFirst!: (v: unknown) => void
    apiMock.mockImplementationOnce(() => new Promise((r) => { resolveFirst = r }))
    apiMock.mockResolvedValueOnce({ data: [historyItem({ id: 'b', createdAt: 2, startMs: 2, testrun: run('run_B', '#2') })] })
    const w = await mountStrip({ caseId: 'case_a' })
    await flushPromises()
    await w.setProps({ caseId: 'case_b' } as never)
    await flushPromises()
    // the FIRST case\u2019s answer lands late: it must be dropped
    resolveFirst({ data: [historyItem({ id: 'a', createdAt: 1, startMs: 1, testrun: run('run_A', '#1') })] })
    await flushPromises()
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells).toHaveLength(1)
    // the identity rides the tooltip (B1A-03), the label the date-time
    expect(cells[0]!.attributes('title')).toContain('#2')
    expect(cells[0]!.attributes('title')).not.toContain('#1')
  })

  it('aborts the in-flight fetch on unmount', async () => {
    apiMock.mockImplementation(() => new Promise(() => {}))
    const w = await mountStrip({ caseId: 'case_1' })
    await flushPromises()
    const signal = (apiMock.mock.calls.at(-1)?.[1] as { signal?: AbortSignal } | undefined)?.signal
    expect(signal?.aborted).toBe(false)
    w.unmount()
    expect(signal?.aborted).toBe(true)
  })

  it('renders partial rows without a crash: no createdAt/startMs, or no testrun at all', async () => {
    const w = await mountStrip({
      history: [
        historyItem({ id: 'no-dates', createdAt: undefined, startMs: undefined, testrun: run('run_A', '#1') }),
        historyItem({ id: 'no-run', testrun: undefined }),
      ],
    })
    // a row without a run cannot link anywhere: skipped, never a crash
    const cells = w.findAll('[data-testid^="lrs-cell-"]')
    expect(cells).toHaveLength(1)
    expect(cells[0]!.text()).toContain('unknown run')
    expect(w.find('[data-testid="lrs-cell-0"]').attributes('title')).toContain('time unknown')
    expect(w.find('[data-testid="lrs-cell-0"]').attributes('title')).toContain('#1')
    expect(w.find('[data-testid="lrs-count"]').text()).toContain('1 run so far')
  })
})

describe('LastRunsStrip: never color alone (review fix 6)', () => {
  it('pairs every cell\u2019s hue with the report\u2019s per-status glyph (TreeItemIcon)', async () => {
    const w = await mountStrip({
      history: [
        historyItem({ status: 'passed', createdAt: 1, startMs: 1, testrun: run('run_A', '#1') }),
        historyItem({ status: 'failed', createdAt: 2, startMs: 2, testrun: run('run_B', '#2') }),
        historyItem({ status: 'broken', createdAt: 3, startMs: 3, testrun: run('run_C', '#3') }),
      ],
    })
    await nextTick()
    for (const s of ['passed', 'failed', 'broken']) {
      expect(w.find(`[data-testid="tree-leaf-status-${s}"]`).exists()).toBe(true)
    }
    // the word still rides the accessible name and the hover title
    const link = w.find('[data-testid="lrs-cell-0"]')
    expect(link.attributes('aria-label')).toContain('passed')
    expect(link.attributes('title')).toContain('passed')
  })
})

// ── openspec simplify-testcase-page: R3's grouping, R4's prop ─────────

describe('pure: runAttempts (the one grouping the strip and the case page\u2019s list share)', () => {
  const at = (id: string, runId: string, startMs: number, seq: number, createdAt = startMs) =>
    historyItem({ id, startMs, seq, createdAt, testrun: run(runId, runId) })

  it('splits each run into its latest attempt (the start time, ties by seq) and the earlier ones, newest first', () => {
    const groups = runAttempts([at('a_mid', 'run_A', 5, 2), at('a_last', 'run_A', 5, 3), at('a_first', 'run_A', 1, 1), at('b', 'run_B', 9, 1)])
    expect(groups.map((g) => g.latest.id)).toEqual(['a_last', 'b'])
    expect(groups[0]!.earlier.map((h) => h.id)).toEqual(['a_mid', 'a_first'])
    expect(groups[1]!.earlier).toEqual([])
  })

  it('the strip\u2019s cells are the same pick, the same order and the same retry count', () => {
    const history = [at('a1', 'run_A', 1, 1), at('a2', 'run_A', 2, 2), at('b', 'run_B', 9, 1)]
    expect(lastRunCells(history).map((c) => [c.entry.id, c.retries])).toEqual(runAttempts(history).map((g) => [g.latest.id, g.earlier.length]))
  })
})

// ══ openspec fix-late-answers-and-order item 1, lot 3: THE RULE ══════════

describe('pure: the start-time rule, exported beside runAttempts (fix-late-answers-and-order item 1)', () => {
  const at = (id: string, startMs: number, seq: number) => historyItem({ id, startMs, seq, testrun: run('run_A', 'A') })

  it('latestAttempt picks the attempt that started last, whatever order the rows arrive in; one instant ties by the greater seq', () => {
    const older = at('older', 1, 1)
    const newer = at('newer', 5, 2)
    // the wire older first (the server's old default): the newer is still the latest
    expect(latestAttempt([older, newer])?.id).toBe('newer')
    expect(latestAttempt([newer, older])?.id).toBe('newer')
    // the start decides over the seq: a later start with a smaller seq is the later attempt
    expect(latestAttempt([at('late', 9, 1), at('early', 1, 7)])?.id).toBe('late')
    // one instant: the greater ingest seq is the later attempt
    expect(latestAttempt([at('a', 5, 2), at('b', 5, 3)])?.id).toBe('b')
    // a tie on both keys: the rule decides nothing, the wire's first stands
    expect(latestAttempt([at('a', 5, 3), at('b', 5, 3)])?.id).toBe('a')
    expect(latestAttempt([])).toBeUndefined()
    expect(newerAttempt(newer, older)).toBe(true)
    expect(newerAttempt(older, newer)).toBe(false)
    expect(newerAttempt(older, older)).toBe(false)
  })

  it('newestFirst orders a run\u2019s attempts newest first by the rule, so [0] is the latestAttempt', () => {
    const sorted = [at('older', 1, 1), at('newest', 9, 3), at('tie', 5, 4), at('middle', 5, 2)].sort(newestFirst)
    expect(sorted.map((h) => h.id)).toEqual(['newest', 'tie', 'middle', 'older'])
    expect(sorted[0]).toBe(latestAttempt(sorted))
    // the rule, not the input: the same list in the other order sorts the same
    expect([...sorted].reverse().sort(newestFirst).map((h) => h.id)).toEqual(['newest', 'tie', 'middle', 'older'])
  })
})

describe('LastRunsStrip under a counted heading (orderOnly)', () => {
  const twelve = () =>
    Array.from({ length: 12 }, (_, i) =>
      historyItem({ id: `r${i}`, createdAt: i + 1, startMs: i + 1, testrun: run(`run_${i}`, `#${i}`) }),
    )

  it('reads "oldest to newest" alone: the count is the heading\u2019s', async () => {
    const w = await mountStrip({ history: twelve(), orderOnly: true })
    expect(w.find('h3.tor-eyebrow').text()).toBe('Last 10 runs')
    expect(w.find('[data-testid="lrs-count"]').text()).toBe('oldest to newest')
    w.unmount()
  })

  it('without the prop (the result view) the count line stands', async () => {
    const w = await mountStrip({ history: twelve() })
    expect(w.find('[data-testid="lrs-count"]').text()).toBe('10 of 12 runs \u00b7 oldest to newest')
    w.unmount()
  })
})
