/**
 * Stability tags spec (openspec add-analytics-foundations §4, task:
 * "stability badges + smart tags in the run grid — flaky/slow/new-
 * failure; the duration-deviation chip").
 *
 * The PURE helpers (exported from the run-grid home, TestRunTable.vue's
 * plain script block, shared with TestRunsView's grouped rows):
 *   - new fails / flaky read the run's OWN counters (server snapshots)
 *   - the duration-deviation chip is a WINDOW derivation: the median of
 *     the FINISHED runs in view, ≥2× AND ≥1min over it, never below 5
 *     samples — and the title states the window (honest, never a
 *     server claim)
 * The mounted grid: glyph + label chips in the lifecycle cell (never
 * hue-only), live rows excluded from the median but flaggable.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { TestRunItem } from '@/api/types'
import TestRunTable from '@/components/TestRunTable.vue'
// the pure helpers moved to @/lib/runStability (fix-honest-verdicts):
// a real TS module — the SFC-only named exports were invisible to
// tsserver (`typeof import("*.vue")`), vue-tsc alone resolved them.
import {
  currentDurationMs,
  finishedDurationMs,
  MEDIAN_MIN_SAMPLES,
  SLOW_FACTOR,
  SLOW_MIN_GAP_MS,
  stabilityTags,
  windowMedianMs,
} from '@/lib/runStability'

const T0 = 1_700_000_000_000

const run = (over: Partial<TestRunItem> = {}): TestRunItem => ({
  id: 'run_1',
  projectId: 'demo',
  lifecycle: 'finished',
  verdict: 'failed',
  createdAt: T0,
  startedAt: T0,
  endedAt: T0 + 300_000,
  counters: {
    passed: 8, failed: 1, broken: 0, skipped: 0, unknown: 0,
    total: 9, flaky: 0, knownFails: 0, newFails: 0,
  },
  resultSeq: 1,
  ...over,
})

describe('duration windows (the slow chip basis)', () => {
  it('finishedDurationMs: finished runs with both stamps; live/missing/negative never enter', () => {
    expect(finishedDurationMs(run())).toBe(300_000)
    expect(finishedDurationMs(run({ lifecycle: 'live' }))).toBe(300_000) // has both stamps: usable
    expect(finishedDurationMs(run({ endedAt: undefined }))).toBeNull()
    expect(finishedDurationMs(run({ startedAt: undefined }))).toBeNull()
    expect(finishedDurationMs(run({ endedAt: T0 - 1 }))).toBeNull()
  })

  it('currentDurationMs: a live run elapsed counts (now = the caller clock)', () => {
    const now = T0 + 120_000
    expect(currentDurationMs(run({ lifecycle: 'live', endedAt: undefined }), now)).toBe(120_000)
    expect(currentDurationMs(run(), now)).toBe(300_000) // ended: fixed
    expect(currentDurationMs(run({ startedAt: undefined }), now)).toBeNull()
  })

  it('windowMedianMs: below the 5-sample floor there is NO median (the slow chip honestly stays away)', () => {
    expect(windowMedianMs([])).toBeNull()
    expect(windowMedianMs([run()])).toBeNull()
    expect(windowMedianMs(Array.from({ length: MEDIAN_MIN_SAMPLES - 1 }, (_, i) => run({ id: `r${i}` })))).toBeNull()
    // exactly the floor: a median exists, odd count = the middle value
    const five = Array.from({ length: 5 }, (_, i) =>
      run({ id: `r${i}`, endedAt: T0 + (i + 1) * 60_000 }),
    )
    expect(windowMedianMs(five)).toEqual({ median: 180_000, samples: 5 })
    // even count: the mean of the middle pair; runs WITHOUT durations
    // are skipped, not counted as zero
    const six = [...five, run({ id: 'rx', endedAt: undefined }), run({ id: 'ry', endedAt: T0 + 240_000 })]
    expect(windowMedianMs(six)).toEqual({ median: 210_000, samples: 6 })
  })
})

describe('stabilityTags (one run smart tags)', () => {
  it('new fails and flaky read the run OWN counters, ordered new → flaky → slow', () => {
    const tags = stabilityTags(run({ counters: { passed: 6, failed: 2, broken: 1, skipped: 0, unknown: 0, total: 9, flaky: 3, knownFails: 1, newFails: 2 } }))
    expect(tags.map((t) => t.kind)).toEqual(['new-fails', 'flaky'])
    expect(tags[0].label).toBe('untriaged 2')
    expect(tags[1].label).toBe('flaky 3')
    // every tag carries its full story (the title is the a11y path)
    for (const t of tags) expect(t.title.length).toBeGreaterThan(10)
  })

  it('a clean run carries no tags (the resting state stays quiet)', () => {
    expect(stabilityTags(run({ verdict: 'passed', counters: { ...run().counters, failed: 0, passed: 9 } }))).toEqual([])
  })

  it('the duration-deviation chip: ≥2× the median AND ≥1min over it, with the window stated in the title', () => {
    const win = { median: 120_000, samples: 7 }
    // 300s vs 120s median: 2.5× and +3min → flagged
    const slow = stabilityTags(run(), win)
    expect(slow.map((t) => t.kind)).toEqual(['slow'])
    expect(slow[0].label).toBe('×2.5')
    expect(slow[0].title).toContain('2.5×')
    expect(slow[0].title).toContain('7 finished runs in view')
    // 1.9×: under the factor → no chip even though it is 108s over
    expect(stabilityTags(run({ endedAt: T0 + 228_000 }), win)).toEqual([])
    // the GAP floor kills jitter on fast suites: 2.4× a 5s median but
    // only 7s over it — noise, not a signal (the floor exists for this)
    const fast = { median: 5_000, samples: 9 }
    expect(stabilityTags(run({ endedAt: T0 + 12_000 }), fast)).toEqual([])
    // a small median still flags when the absolute gap is real (2.17×
    // and +70s over a 60s median)
    expect(stabilityTags(run({ endedAt: T0 + 130_000 }), { median: 60_000, samples: 9 }).map((t) => t.kind)).toEqual(['slow'])
    expect(SLOW_FACTOR).toBe(2)
    expect(SLOW_MIN_GAP_MS).toBe(60_000)
  })

  it('a LIVE run already past the threshold flags too (still running at ×N)', () => {
    const tags = stabilityTags(run({ lifecycle: 'live', endedAt: undefined, counters: { ...run().counters, newFails: 0 } }), { median: 120_000, samples: 7 }, )
    expect(tags.map((t) => t.kind)).toEqual(['slow'])
    expect(tags[0].title).toContain('still running at')
  })
})

describe('the mounted run grid (TestRunTable)', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => { document.body.innerHTML = '' })

  const mountTable = (items: TestRunItem[]) =>
    mount(TestRunTable, {
      props: { project: 'demo', items, order: 'created:desc', total: items.length, loadingMore: false },
      global: { stubs: { RouterLink: true } },
    })

  it('renders glyph+label chips in the lifecycle cell — new fails in the failed family, flaky in the unstable family, slow neutral', async () => {
    // a window of 6 finished runs (median 300s) + the tagged outlier
    const items = [
      ...Array.from({ length: 5 }, (_, i) =>
        run({ id: `norm${i}`, endedAt: T0 + 300_000, startedAt: T0 + i * 1000 })),
      run({
        id: 'hot',
        endedAt: T0 + 900_000,
        counters: { passed: 6, failed: 2, broken: 1, skipped: 0, unknown: 0, total: 9, flaky: 2, knownFails: 1, newFails: 2 },
      }),
    ]
    const w = mountTable(items)
    const hot = w.find('[data-testrun="hot"]')
    // all three tags on the outlier: untriaged 2, flaky 2, ×3.0 — each with
    // its glyph (never hue-only) and its full title
    expect(hot.find('[data-testid="stag-new-fails-hot"]').text()).toBe('untriaged 2')
    expect(hot.find('[data-testid="stag-flaky-hot"]').text()).toBe('flaky 2')
    expect(hot.find('[data-testid="stag-slow-hot"]').text()).toContain('×3.0')
    expect(hot.find('[data-testid="stag-slow-hot"]').attributes('title')).toContain('median')
    expect(hot.find('[data-testid="stag-flaky-hot"]').attributes('class')).toContain('flaky')
    // the normal rows stay quiet (resting state)
    expect(w.find('[data-testid="stag-new-fails-norm0"]').exists()).toBe(false)
    w.unmount()
  })

  it('below the sample floor the slow chip never renders (counters chips still do)', () => {
    const w = mountTable([
      run({ id: 'only', endedAt: T0 + 900_000, counters: { ...run().counters, flaky: 1 } }),
    ])
    expect(w.find('[data-testid="stag-flaky-only"]').exists()).toBe(true)
    expect(w.find('[data-testid="stag-slow-only"]').exists()).toBe(false)
    w.unmount()
  })

  // fix-honest-verdicts (audit C1 + M6): a finished run that uploaded
  // nothing reads the NEUTRAL no-results word in the verdict column —
  // never passed (a CI job that uploaded nothing must not read green) —
  // and the exceptions-first column is named honestly: Triage.
  it('a finished empty run reads no results, never passed; the exceptions column is named Triage', () => {
    const w = mountTable([
      run({
        id: 'empty',
        verdict: 'no-results',
        counters: { passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0, knownFails: 0, newFails: 0 },
      }),
    ])
    const label = w.find('[data-testrun="empty"] .tor-status-label')
    expect(label.text()).toBe('no results')
    expect(label.attributes('data-status')).toBe('no-results')
    expect(w.find('thead').text()).toContain('Triage')
    expect(w.find('thead').text()).not.toContain('Lifecycle')
    w.unmount()
  })
})
