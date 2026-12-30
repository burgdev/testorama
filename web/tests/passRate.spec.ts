/**
 * A printed pass rate never reads greener than the truth (openspec
 * fix-pass-rate-rounding): every rate is rounded DOWN, so 100 means every
 * test passed. The helpers' cells, then the surfaces that have no spec of
 * their own for it: the test runs table (its flat cell), the narrow row, the
 * cases overview's sentence, the dashboards' tile and table. The projects page
 * and a space's page are pinned beside their own fixtures
 * (projectOverviewOwnerRound, spaceLanding).
 */
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { CaseItem, TestRunItem } from '@/api/types'
import TestRunTable from '@/components/TestRunTable.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import CaseOverview from '@/components/case/CaseOverview.vue'
import CaseRequirementsTab from '@/components/cases/CaseRequirementsTab.vue'
import { passRatePct, ratioPct, ratioPctTenth, rateSentence } from '@/lib/format'
import { groupRatePct } from '@/lib/groupDims'
import { kpiDisplay, widgetTable } from '@/lib/dashboardCharts'

const { apiMock } = vi.hoisted(() => ({ apiMock: vi.fn() }))
vi.mock('@/api/client', () => ({ api: apiMock }))

const counters = (passed: number, total: number) => ({
  passed,
  failed: total - passed,
  broken: 0,
  skipped: 0,
  unknown: 0,
  total,
  flaky: 0,
  knownFails: 0,
  newFails: 0,
})

describe('the pass rate, rounded down', () => {
  it.each([
    [996, 1000, 99],
    [1000, 1000, 100],
    [1999, 2000, 99],
    [999_999, 1_000_000, 99],
    [0, 1000, 0],
    // fewer than one in a hundred: "0%" though four passed (design R1)
    [4, 1000, 0],
    [29, 100, 29],
    [57, 100, 57],
    [2, 3, 66],
  ])('%d of %d reads %d', (passed, total, want) => {
    expect(passRatePct({ passed, total })).toBe(want)
    expect(groupRatePct(counters(passed, total))).toBe(want)
  })

  it('no tests, no rate', () => {
    expect(passRatePct({ passed: 0, total: 0 })).toBeNull()
  })

  it('the sentence reads the same number', () => {
    expect(rateSentence('Latest run', counters(996, 1000))).toBe('Latest run 99% (1,000 tests)')
    expect(rateSentence('Latest runs', counters(1000, 1000))).toBe('Latest runs 100% (1,000 tests)')
  })

  it('a ratio the server computed: rounded down, a binary fraction never a step low', () => {
    expect([0.996, 1, 0, 0.29, 0.57, 0.999999].map(ratioPct)).toEqual([99, 100, 0, 29, 57, 99])
  })

  it('a ratio to one decimal, rounded down', () => {
    expect([0.9999, 1999 / 2000, 1, 0.57, 0.29, 0.9231].map(ratioPctTenth)).toEqual(['99.9', '99.9', '100.0', '57.0', '29.0', '92.3'])
  })
})

describe('the surfaces', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => {
    document.body.innerHTML = ''
  })

  const run: TestRunItem = {
    id: 'run_1',
    projectId: 'demo',
    lifecycle: 'finished',
    verdict: 'failed',
    createdAt: 1_700_000_000_000,
    startedAt: 1_700_000_000_000,
    endedAt: 1_700_000_060_000,
    counters: counters(996, 1000),
    resultSeq: 1,
  }
  const stubs = { stubs: { RouterLink: true } }

  it('the test runs table: the run’s own cell', () => {
    const w = mount(TestRunTable, {
      props: { project: 'demo', items: [run], order: 'created:desc', total: 1, loadingMore: false },
      global: stubs,
    })
    const row = w.find('table tbody [data-testrun="run_1"]')
    expect(row.text()).toContain('99%')
    expect(row.text()).not.toContain('100%')
    w.unmount()
  })

  it('the flat table takes no groups (fix-tables-rest, U1): TestRunTable declares no groups or groupKeys prop and imports no TestRunGroup; TestRunsView passes neither', () => {
    const read = (rel: string) => readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
    const table = read('../src/components/TestRunTable.vue')
    const props = table.match(/defineProps<\{([\s\S]*?)\}>\(\)/)?.[1]
    expect(props, 'TestRunTable declares its props').toBeDefined()
    expect.soft(props, 'no groups prop').not.toMatch(/\bgroups\b/)
    expect.soft(props, 'no groupKeys prop').not.toMatch(/\bgroupKeys\b/)
    expect.soft(table, 'no TestRunGroup import').not.toMatch(/\bTestRunGroup\b/)
    const view = read('../src/views/TestRunsView.vue')
    const mount = view.match(/<TestRunTable\b([\s\S]*?)\/>/)?.[1]
    expect(mount, 'TestRunsView mounts TestRunTable').toBeDefined()
    expect.soft(mount, 'the view passes no groups').not.toMatch(/:groups=/)
    expect.soft(mount, 'the view passes no group-keys').not.toMatch(/:group-keys=/)
  })

  it('the narrow row', () => {
    const w = mount(RunListRow, { props: { run, project: 'demo' }, global: stubs })
    expect(w.text()).toContain('99%')
    expect(w.text()).not.toContain('100%')
    w.unmount()
  })

  it('the cases overview’s sentence', () => {
    const cases = Array.from({ length: 200 }, (_, i) => ({
      id: `case_${i}`,
      name: `case ${i}`,
      currentStatus: i === 0 ? 'failed' : 'passed',
    })) as unknown as CaseItem[]
    const w = mount(CaseOverview, { props: { cases, total: cases.length, staleDays: 30 }, global: stubs })
    expect(w.html()).toContain('99% of the loaded cases currently passing')
    w.unmount()
  })

  it('the case’s requirements tab: the share of a requirement’s cases that pass', async () => {
    const req = (id: string, passed: number, cases: number) => ({
      id, key: id, title: id, description: '', status: 'active', source: 'manual', externalUrl: '',
      cases, passed, coveragePct: cases ? (passed / cases) * 100 : null, updatedAt: 1,
    })
    apiMock.mockResolvedValue({ data: [req('A', 199, 200), req('B', 200, 200), req('C', 0, 0)], page: { total: 3 } })
    const w = mount(CaseRequirementsTab, { props: { project: 'demo', caseId: 'case_1' }, global: stubs })
    await flushPromises()
    const metas = w.findAll('.rt-meta').map((m) => m.text())
    expect(metas[0]).toContain('99% passing under this requirement')
    expect(metas[1]).toContain('100% passing under this requirement')
    expect(metas[2]).not.toContain('%')
    w.unmount()
  })

  it('the dashboards’ pass rate tile', () => {
    const tile = (value: number) => kpiDisplay({ kpi: 'pass_rate', value, unit: 'ratio', testrunId: 'r', createdAt: 1 }).text
    expect(tile(1999 / 2000)).toBe('99.9%')
    expect(tile(1)).toBe('100.0%')
  })

  it('the dashboards’ table: the pass rate column; the new fail share still rounds to the nearest', () => {
    const c = counters(1999, 2000)
    const trend = widgetTable('verdict-trend', [{ testrunId: 'r', title: 'R', createdAt: 1, counts: c }])!
    expect(trend.rows[0]!.cells.at(-1)).toBe('99.9%')
    const pie = widgetTable('verdict-pie', { testrunId: 'r', title: 'R', createdAt: 1, counts: c })!
    expect(pie.rows[0]!.cells.at(-1)).toBe('99.9%')
    const grouped = widgetTable('verdict-trend', { source: 'runs', groupBy: 'branch', buckets: [{ key: 'main', testRuns: 1, counts: c }] })!
    expect(grouped.rows[0]!.cells.at(-1)).toBe('99.9%')
    const quality = widgetTable('quality-stack', [{ testrunId: 'r', title: 'R', createdAt: 1, knownFails: 1, newFails: 1999, flaky: 0 }])!
    expect(quality.rows[0]!.cells.at(-1)).toBe('100.0%')
  })
})
