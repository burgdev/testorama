/**
 * fix-run-totals-design (the owner round 2026-11-15): the run totals
 * render ONE line. The old TorCounterBar answered every host with TWO
 * lines (a 3px segmented bar + a label/pill row — twice the same
 * information per run and per group) and its compact pills carried
 * glyph shapes that shared no optical baseline ("the icons are off").
 *
 * This spec pins the redesign's laws:
 *   1. ONE line: no `.bar`, no `.seg` — the chip row alone; the
 *      proportion lives in the hosts' pass-rate figure / the overview
 *      donut (the awesome summary widget has no bar either — the
 *      parity call).
 *   2. The chips are the FILLED status capsules (the FABLE-DECIDED
 *      grammar, gated by statusContrast.spec.ts) with the app's SVG
 *      status glyphs — Allure's own TreeItemIcon, the tree's icon set
 *      — inside a FIXED SQUARE icon box so every glyph centers
 *      identically; the low-mass glyphs (broken, unknown) get the
 *      optical nudge their drawn geometry needs.
 *   3. Total leads the row in the NEUTRAL capsule (the report status
 *      row's law: total never takes a status fill).
 *   4. The honest name: the section is "Run totals" — the aria
 *      summary, the runs table column, the overview card heading; the
 *      report's Summary tab no longer duplicates the counts (the
 *      clickable status row below the tree owns them — B1A-07
 *      completed).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'
import type { Counts, TestRunDetail, TestRunItem } from '@/api/types'

vi.mock('@/api/client', async (importOriginal) => {
  return {
    // keep the REAL buildUrl (the report cache mints its key with it
    // — fix-report-overview item 6); only api/apiBlob are mocked
    ...(await importOriginal<object>()),
    api: vi.fn(),
    apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
    storedKey: () => '',
    storeKey: () => {},
    ApiError: class extends Error {},
  }
})
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — VChart (the overview donut) renders as a stub
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: {}, useChartTheme: () => ({ chartTheme: ref('tor-light') }), CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }) }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

const apiMock = vi.mocked((await import('@/api/client')).api)

function counts(over: Partial<Counts> = {}): Counts {
  return { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, ...over }
}

beforeEach(() => {
  setActivePinia(createPinia())
})
afterEach(() => {
  document.body.innerHTML = ''
})

// ── 1 + 2 + 3: the chip row anatomy ─────────────────────────────────────

describe('TorCounterBar: one line of status chips', () => {
  it('renders NO bar and NO segments — the double line is gone', () => {
    const w = mount(TorCounterBar, { props: { counts: counts() } })
    expect(w.find('.bar').exists()).toBe(false)
    expect(w.findAll('.seg')).toHaveLength(0)
    w.unmount()
  })

  it('the row reads Total (neutral) then the outcomes worst-first, each chip with its glyph', () => {
    const w = mount(TorCounterBar, {
      props: { counts: counts({ passed: 6, failed: 2, broken: 1, skipped: 1, unknown: 3, total: 13 }) },
    })
    const pills = w.findAll('.pill')
    // total leads, then failed → unknown (the worst-first law); every
    // status chip carries its glyph class twin on the icon box
    expect(pills.map((p) => p.classes().filter((c) => c !== 'pill'))).toEqual([
      ['total'],
      ['failed'],
      ['broken'],
      ['passed'],
      ['skipped'],
      ['unknown'],
    ])
    for (const p of pills.slice(1)) {
      // the glyph box wears the pill's own status class (the nudge
      // selectors key on it)
      const status = p.classes().find((c) => c !== 'pill')!
      expect(p.find(`.glyph.${status}`).exists()).toBe(true)
    }
    // TOTAL GAINS ITS Σ (fix-report-overview DESIGN §2a): the neutral
    // capsule carries the total glyph — never a status circle
    expect(pills[0]!.find('.glyph.total-glyph').exists()).toBe(true)
    // the counts ride their chips as TWO figures since fix-mobile-parity-2
    // (22769b05, TorStatusCount.vue:116 to :119): the full numeral and
    // the compact alias beside it, the alias hidden from assistive
    // tech (one figure is read); the group's rung CSS owns which one
    // the eye sees (statusCountsRung.spec.ts pins that ladder)
    expect(pills[0]!.find('.tsc-full').text()).toBe('13')
    expect(pills[0]!.find('.tsc-compact').text()).toBe('13')
    expect(pills[0]!.find('.tsc-compact').attributes('aria-hidden')).toBe('true')
    // the counts ride their chips (12px-floor numerals)
    expect(pills[1]!.find('.tsc-full').text()).toBe('2')
    w.unmount()
  })

  it('the section is named "Run totals" and the summary mirrors the visual order', () => {
    const w = mount(TorCounterBar, {
      props: { counts: counts({ passed: 6, failed: 2, broken: 1, skipped: 1, total: 10, flaky: 2 }) },
    })
    expect(w.attributes('role')).toBe('img')
    expect(w.attributes('aria-label')).toBe(
      'Run totals: 10 total, 2 failed, 1 broken, 6 passed, 1 skipped, 2 flaky',
    )
    w.unmount()
  })

  it('an all-zero run renders the honest empty state, not an empty row', () => {
    const w = mount(TorCounterBar, {
      props: { counts: counts({ passed: 0, failed: 0, total: 0 }) },
    })
    expect(w.find('.none').exists()).toBe(true)
    expect(w.findAll('.pill')).toHaveLength(0)
    w.unmount()
  })

  it('the icon box is a FIXED SQUARE (identical centering) with the optical nudge for the low-mass glyphs', () => {
    // the capsule's law moved into the unified TorStatusCount
    // (fix-report-overview §2a — TorCounterBar is the thin wrapper)
    const src = readFileSync(
      join(import.meta.dirname, '..', 'src', 'components', 'ui', 'TorStatusCount.vue'),
      'utf8',
    )
    const rule = (sel: string) =>
      new RegExp(`${sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\s*\\{[^}]*`).exec(src)?.[0] ?? ''
    const glyph = rule('.glyph')
    // the fixed square: identical box for every glyph, flex-centered
    expect(glyph).toContain('width: 14px')
    expect(glyph).toContain('height: 14px')
    expect(glyph).toContain('display: inline-flex')
    // the drawn mass of the bang shapes rides HIGH (the heavy stem
    // dominates the tiny dot — measured at 4x zoom): the nudge walks
    // them DOWN onto the digits' optical midline
    const nudge = /\.glyph\.broken[^{]*\{[^}]*transform:\s*translateY\(0\.8px\)/
    expect(nudge.test(src), 'the broken optical nudge rule exists').toBe(true)
    const nudgeUnknown = /\.glyph\.unknown[^{]*\{[^}]*transform:\s*translateY\(0\.5px\)/
    expect(nudgeUnknown.test(src), 'the unknown optical nudge rule exists').toBe(true)
  })
})

// ── 4: the honest name on every host ────────────────────────────────────

describe('the section is "Run totals" everywhere', () => {
  it('the runs table column header says Run totals (label-in-name kept)', async () => {
    const { default: TestRunTable } = await import('@/components/TestRunTable.vue')
    const now = Date.now()
    const RUN: TestRunItem = {
      id: 'r1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
      createdAt: now, resultSeq: 1, externalRef: 'main#42',
      counters: counts({ failed: 1, passed: 2, total: 3 }),
    }
    const w = mount(TestRunTable, {
      props: { project: 'demo', items: [RUN], order: 'created:desc', total: 1, loadingMore: false },
      global: { stubs: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
    })
    const head = w.findAll('th').map((h) => h.text()).join('|')
    expect(head).toContain('Run totals')
    expect(head).not.toContain('Counters')
    // the sortable header's accessible name contains its visible label
    const sortBtn = w.findAll('th button').find((b) => b.text().includes('Run totals'))
    expect(sortBtn?.attributes('aria-label')).toContain('Run totals')
    w.unmount()
  })

  it('the overview card is headed Run totals and carries the chip row (not the old counts dl)', async () => {
    /** the run the host has read (the overview takes it as a prop) */
    const host: TestRunDetail = {
      id: 'run-1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
      createdAt: 1, startedAt: 1, endedAt: 2, resultSeq: 3,
      counters: counts({ failed: 2, broken: 1, passed: 6, skipped: 1, total: 10 }),
      properties: {},
    }
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', type: 'verdict-trend', data: [] }] } }
      if (u.includes('/testruns/')) {
        return { data: host }
      }
      return { data: {} }
    })
    const { default: RunOverviewView } = await import('@/components/report/RunOverviewView.vue')
    // the card's rows are router links: the overview mounts under a router
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/run-1/report')
    const w = mount(RunOverviewView, { props: { project: 'demo', testrunId: 'run-1', testrun: host, embedded: true }, global: { plugins: [router] } })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const card = w.find('.ov-summary')
    expect(card.exists()).toBe(true)
    // the honest name heads the card; the chip row carries the totals
    // level 3: the cards stand under the pane's "Overview" heading
    expect(card.find('h3').text()).toBe('Run totals')
    // THE STAT NUMBER ROW (fix-report-overview §2b): Allure's anatomy
    // replaces the capsule row on the overview (the stat variant)
    expect(card.find('.tor-status-counts.v-stat').exists()).toBe(true)
    // the old per-status dl is gone — one line, one grammar
    expect(card.find('.counts').exists()).toBe(false)
    w.unmount()
  })

  it('the report Tests tab does NOT duplicate the counts (the overview owns them; the status row filters)', async () => {
    // the runViewAndMarkers mount rig (the report view is heavy in
    // jsdom: pre-load the lazy route targets, mock the run's calls)
    await import('@/views/TestRunsView.vue')
    await import('@/views/ReportExternalView.vue')
    await import('@/components/report/RunOverviewView.vue')
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/results/tree')) return { data: { groupBy: 'suite', levels: ['suite'], node: '', nodeName: '', children: [], truncated: false, totalChildren: 0, results: 0 } }
      if (u.includes('search-index.json')) return []
      if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
      if (u.includes('/defects')) return { data: [], page: { total: 0 } }
      if (u.includes('/results') && u.includes('api')) return { data: [], page: { limit: 500, offset: 0, total: 0 } }
      if (u.includes('/dashboards/data')) return { data: { results: [] } }
      if (u.includes('/testruns/run-1/report')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
      if (u.includes('/testruns/run-1')) {
        return {
          data: {
            id: 'run-1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
            createdAt: 1, startedAt: 1, endedAt: 2, resultSeq: 0,
            counters: counts({ failed: 1, passed: 2, total: 3 }),
            properties: {},
          },
        }
      }
      return { data: {} }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/general/projects/demo/testruns/run-1/report')
    const { default: TestRunReportView } = await import('@/views/TestRunReportView.vue')
    const w = mount(TestRunReportView, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const panel = w.find('[data-testid="pane-panel-tests"]')
    expect(panel.exists()).toBe(true)
    expect(panel.find('.counters').exists()).toBe(false)
    // the Tests panel carries no pass-rate figure either — the retired
    // Summary panel's % moved to the OVERVIEW (the one counters story)
    expect(panel.find('.rp-rate').exists()).toBe(false)
    // the clickable status row (the filter wiring) survived untouched
    expect(w.find('[data-testid="status-total"]').exists()).toBe(true)
    expect(w.find('[data-testid="status-failed"]').exists()).toBe(true)
    w.unmount()
  })
})
