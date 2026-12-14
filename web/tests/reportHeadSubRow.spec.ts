/**
 * The report head's sub row (openspec fix-report-anatomy, tasks 2.1 to
 * 2.3; the owner's words of 2026-12-04: "58px", then "Then use 88").
 *
 *   the lifecycle item   "live now" with its dot for a live run,
 *                        "closed" for a closed run, NOTHING for a
 *                        finished run; "finished by <reason>" for a
 *                        non-explicit finish (once), the hidden tag as
 *                        before (design 3, C1: the resting word is the
 *                        measured source of the id's room)
 *   the id               the row's LAST item, through TorEntityId:
 *                        RUN- plus the last seven characters, the full
 *                        id in `title` (hard rule 7; never a hand-built
 *                        string, never the tail alone)
 *   the head             the pane head is the primitive's (one
 *                        TorPaneHeader level 1: the h1 is its title)
 *
 * The fixture's id is `run_`-shaped: a foreign id renders raw through
 * the primitive's passthrough and would pin nothing.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  buildUrl: (p: string) => new URL(`http://test${p}`),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))
vi.spyOn(console, 'error').mockImplementation(() => {})
vi.spyOn(console, 'warn').mockImplementation(() => {})

import type { TestRunDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)
const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
await import('@/views/TestRunsView.vue')

const PROJECT = 'demo'
/** run_ + a 26-character ULID body: the last seven are 'PPMHGTJ4S'-shaped on purpose */
const RUN_ID = 'run_01M8XJFZ462J28W79PPMHGTJ4S'
const TAIL = RUN_ID.slice(-7)

const base: TestRunDetail = {
  id: RUN_ID, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed', finishReason: 'explicit',
  externalRef: 'ci-nightly#1', title: 'Nightly',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 0,
  counters: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0, newFails: 0 },
  properties: {},
  milestone: { id: 'mst_1', name: 'Release 1.3', source: 'manual' },
}
let run: TestRunDetail = base

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = new URL(typeof url === 'string' ? url : url.toString(), 'http://x').toString()
    if (u.includes('/results/tree')) {
      return { data: { groupBy: 'suite', levels: [], node: '', nodeName: '', children: [], truncated: false, totalChildren: 0, results: 0 } }
    }
    if (u.includes(`/testruns/${RUN_ID}/results`)) return { data: [], page: { limit: 500, offset: 0, total: 0 } }
    if (u.includes(`/testruns/${RUN_ID}/report`)) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${RUN_ID}`)) return { data: run }
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    return { data: {} }
  })
}

async function mountReport() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(`/spaces/general/projects/${PROJECT}/testruns/${RUN_ID}/report`)
  const View = (await import('@/views/TestRunReportView.vue')).default
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

/** the sub row's words, whitespace-joined (the id's two tones included) */
const subWords = (w: ReturnType<typeof mount>) =>
  (w.find('.rp-sub').text() ?? '').replace(/\s+/g, ' ').trim()

beforeEach(() => {
  setActivePinia(createPinia())
  run = base
  mockApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

describe('the sub row: the resting lifecycle word is dropped (design 3, C1)', () => {
  it('a finished, explicitly finished run carries no lifecycle word', async () => {
    const w = await mountReport()
    expect(w.find('.rp-sub').exists()).toBe(true)
    expect(subWords(w)).not.toMatch(/finished/i)
    expect(subWords(w)).toContain('failed')
    w.unmount()
  })

  it('a live run reads "live now" with its dot', async () => {
    run = { ...base, lifecycle: 'live', finishReason: undefined }
    const w = await mountReport()
    expect(subWords(w)).toContain('live now')
    expect(w.find('.rp-sub .tor-live-dot').exists()).toBe(true)
    w.unmount()
  })

  it('a closed run reads "closed"', async () => {
    run = { ...base, lifecycle: 'closed' }
    const w = await mountReport()
    expect(subWords(w)).toContain('closed')
    w.unmount()
  })

  it('a timeout finish reads "finished by timeout" once', async () => {
    run = { ...base, finishReason: 'timeout' }
    const w = await mountReport()
    const words = subWords(w)
    expect(words).toContain('finished by timeout')
    expect(words.match(/finished/g)?.length).toBe(1)
    w.unmount()
  })

  it('the hidden tag is unchanged: "hidden", and "deleted: purge pending" for a purge', async () => {
    run = { ...base, hidden: { hidden: true }, hiddenBy: 'ana', hiddenReason: 'noise' }
    let w = await mountReport()
    expect(w.find('.rp-sub .rp-hidden-tag').text()).toBe('hidden')
    w.unmount()
    document.body.innerHTML = ''
    run = { ...base, hidden: { hidden: true }, purge: true, hiddenBy: 'ana' }
    w = await mountReport()
    expect(w.find('.rp-sub .rp-hidden-tag').text()).toBe('deleted: purge pending')
    w.unmount()
  })
})

describe('the sub row: the run id, last, in its full display form (rule 7)', () => {
  it('reads RUN- plus the last seven characters, the full id in title, as the last child', async () => {
    const w = await mountReport()
    const row = w.find('.rp-sub').element as HTMLElement
    const last = row.lastElementChild as HTMLElement
    expect(last).not.toBeNull()
    expect((last.textContent ?? '').replace(/\s+/g, '')).toBe(`RUN-${TAIL}`)
    expect(last.getAttribute('title')).toBe(RUN_ID)
    expect(last.className).toContain('tor-eid')
    w.unmount()
  })

  it('the id is the primitive\'s (the prefix is not optional: the tail alone is not the id)', async () => {
    const w = await mountReport()
    const id = w.find('.rp-sub .tor-eid')
    expect(id.exists()).toBe(true)
    expect(id.text().startsWith('RUN-')).toBe(true)
    w.unmount()
  })

  it('the h1 stays the run\'s name, the primitive\'s title', async () => {
    const w = await mountReport()
    expect(w.findAll('h1').length).toBe(1)
    expect(w.find('h1').text()).toContain('Nightly')
    expect(w.find('h1').classes()).toContain('tor-pane-header-title')
    w.unmount()
  })
})

describe('the compact milestone control (design 5 RULING E1, the master\'s zone grant)', () => {
  it('only the report\'s sub row passes `compact`: the report\'s control wears the class, the unassigned lane\'s does not', async () => {
    const w = await mountReport()
    expect(w.find('.rp-sub [data-testid="milestone-combobox"]').classes()).toContain('compact')
    w.unmount()
    const lane = (await import('@/components/milestones/UnassignedRunsLane.vue?raw')).default as string
    const usage = lane.slice(lane.indexOf('<MilestoneCombobox'), lane.indexOf('/>', lane.indexOf('<MilestoneCombobox')))
    expect(usage).not.toMatch(/\bcompact\b/)
  })

  it('the full name stays in the trigger\'s title (the ellipsized name is read whole there)', async () => {
    run = { ...base, milestone: { id: 'mst_2', name: 'Release 2026.12.1b', source: 'manual' } }
    const w = await mountReport()
    expect(w.find('.rp-sub [data-testid="milestone-trigger"]').attributes('title')).toContain('Release 2026.12.1b')
    w.unmount()
  })
})

describe('the compact floor follows the WIDEST verdict chip (fix round 1, design 5); the frame is a token (fix-web-followups, design 2)', () => {
  /** the status chip's width follows its word (measured live: failed 52,
   *  passed and broken 60, skipped 64, unknown 72, no results 76 measured,
   *  78 by the code review: the constant keeps the larger) */
  const WIDEST_CHIP = 78
  const ID = 80
  const GAPS = 16
  const ROW_1440 = 342

  /** tokens.css as text: vitest empties every stylesheet import, `?raw`
   *  included, so the registry is read from disk (the design-law gate's
   *  own pattern) */
  const tokensCss = () => readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'tokens.css'), 'utf8')

  /** resolve a px token from tokens.css: a px literal, or ONE calc()
   *  whose terms are each `Xpx`, `N * Xpx`, `N * var(--x)` or `var(--x)`,
   *  every reference resolved from its OWN declaration (the first in
   *  the file: the ladders live in :root alone) — the frame is read
   *  through the registry, never as a literal out of the component */
  function resolvePx(tokens: string, name: string): number {
    const decl = new RegExp(`^\\s*--${name}\\s*:\\s*([^;]+);`, 'm').exec(tokens)
    expect(decl, `tokens.css declares --${name}`).toBeTruthy()
    const value = decl![1]!.replace(/\s+/g, ' ').trim()
    const literal = /^([\d.]+)px$/.exec(value)
    if (literal) return Number(literal[1])
    const calc = /^calc\((.+)\)$/.exec(value)
    expect(calc, `--${name} is a px literal or one calc() of them (got "${value}")`).toBeTruthy()
    return calc![1]!.split('+').reduce((sum, raw) => {
      const term = raw.trim()
      const scaled = /^(\d+(?:\.\d+)?)\s*\*\s*var\(--([\w-]+)\)$/.exec(term)
      const ref = /^var\(--([\w-]+)\)$/.exec(term)
      // `2 * 1px` (the borders) scales a literal by an optional factor
      const px = /^(?:(\d+(?:\.\d+)?)\s*\*\s*)?(\d+(?:\.\d+)?)px$/.exec(term)
      if (scaled) return sum + Number(scaled[1]) * resolvePx(tokens, scaled[2]!)
      if (ref) return sum + resolvePx(tokens, ref[1]!)
      if (px) return sum + Number(px[1] ?? 1) * Number(px[2])
      throw new Error(`--${name}: an unresolvable calc() term "${term}"`)
    }, 0)
  }

  it('the floor leaves the widest chip, the id and the FRAME TOKEN their room in the 342 px row at 1440', async () => {
    const css = (await import('@/components/milestones/MilestoneCombobox.vue?raw')).default as string
    const tokens = tokensCss()
    const floor = Number(/--mst-compact-floor:\s*([\d.]+)px/.exec(css)?.[1])
    // the frame is RESOLVED from tokens.css (the calc's terms from their
    // own declarations), never read as a literal out of the component
    const frame = resolvePx(tokens, 'tor-milestone-compact-frame')
    expect(Number.isFinite(floor) && Number.isFinite(frame)).toBe(true)
    // the id never adds a line (E1) for ANY verdict word: the basis of the
    // control (frame + floor) plus the widest chip, the id and the gaps fits
    expect(WIDEST_CHIP + GAPS + ID + frame + floor).toBeLessThanOrEqual(ROW_1440)
  })

  it('the frame is composed of the ladders and the badge token, and the component carries no px literal for it', async () => {
    const css = (await import('@/components/milestones/MilestoneCombobox.vue?raw')).default as string
    const tokens = tokensCss()
    // the frame's parts, each through its own ladder declaration: two
    // 1px borders, two --tor-space-2 paddings, two --tor-icon-xs glyphs,
    // three --tor-space-1-5 gaps and the badge token
    expect(resolvePx(tokens, 'tor-milestone-compact-frame')).toBe(
      2 * 1 + 2 * resolvePx(tokens, 'tor-space-2') + 2 * resolvePx(tokens, 'tor-icon-xs')
        + 3 * resolvePx(tokens, 'tor-space-1-5') + resolvePx(tokens, 'tor-milestone-badge-w'),
    )
    // the component declares no frame of its own and its basis reads the token
    expect(css).not.toMatch(/--mst-compact-frame\s*:/)
    expect(css).toMatch(/flex:\s*1 1 calc\(var\(--tor-milestone-compact-frame\) \+ var\(--mst-compact-floor\)\)/)
    // the badge IS the token's width: border-box, centred, no padding of its own
    const badge = /\.mst-src\s*\{([^}]*)\}/.exec(css)?.[1] ?? ''
    expect(badge).toMatch(/width:\s*var\(--tor-milestone-badge-w\)/)
    expect(badge).toMatch(/box-sizing:\s*border-box/)
    expect(badge).toMatch(/text-align:\s*center/)
    expect(badge).not.toMatch(/padding:\s*0\s+[\d.]+px/)
    // the trigger's gap and inline padding read the same tokens
    const trigger = /\.mst-trigger\s*\{([^}]*)\}/.exec(css)?.[1] ?? ''
    expect(trigger).toMatch(/gap:\s*var\(--tor-space-1-5\)/)
    expect(trigger).toMatch(/padding:\s*1px var\(--tor-space-2\)/)
  })
})
