/**
 * The dashboard chart label surfaces (add-dashboard-refactoring §6.4):
 * the category-axis rotation escalation (0 → 45 → 90) and the run-label
 * modes (title / date / title+date rich text). Pure builders — no chart
 * runtime.
 */
import { describe, expect, it } from 'vitest'
import {
  axisLabelRotation,
  categoryAxisLabel,
  runLabels,
  verdictTrendOption,
  type RunLabelMode,
} from '@/lib/dashboardCharts'

const points = (n: number, opts: { title?: (i: number) => string; day?: (i: number) => number } = {}) =>
  Array.from({ length: n }, (_, i) => ({
    testrunId: `r${i}`,
    title: opts.title?.(i),
    createdAt: new Date(2026, 10, 1 + (opts.day?.(i) ?? i)).getTime(),
    counts: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 },
  }))

describe('axisLabelRotation — the 0/45/90 escalation', () => {
  it('flat when the labels fit the measured width', () => {
    // 3 labels × (4 chars × 7 + 8) = 108px — fits 200px
    expect(axisLabelRotation(['aaa', 'bbb', 'ccc'], 200)).toBe(0)
  })

  it('angled 45 is the default escalation (need ≤ 2.2× width)', () => {
    // 4 labels × (12 chars × 7 + 8) = 384px; 384 > 200 but ≤ 440
    expect(axisLabelRotation(['aaaaaaaaaaaa', 'bbbbbbbbbbbb', 'cccccccccccc', 'dddddddddddd'], 200)).toBe(45)
  })

  it('vertical 90 only when even angled cannot fit', () => {
    // 10 labels × (18 chars × 7 + 8) = 1340px; > 2.2 × 300 = 660
    expect(axisLabelRotation(Array.from({ length: 10 }, (_, i) => `label-${i}-xxxxxxxx`), 300)).toBe(90)
  })

  it('no measured width → flat (the caller has not measured yet)', () => {
    expect(axisLabelRotation(['a', 'b'], undefined)).toBe(0)
  })
})

describe('categoryAxisLabel — the axisLabel block', () => {
  it('carries truncation + overlap rules at every rotation', () => {
    for (const width of [200, 100, 30]) {
      const block = categoryAxisLabel(['aaaaaaaaaaaa', 'bbbbbbbbbbbb'], width)
      expect(block).toMatchObject({ width: 120, overflow: 'truncate', hideOverlap: true, interval: 'auto' })
      expect([0, 45, 90]).toContain(block.rotate)
    }
  })
})

describe('runLabels — title / date / title+date (§6.4)', () => {
  const titled = (n = 3) => points(n, { title: (i) => `Nightly ${i + 1}` })
  const labels = (mode: RunLabelMode, pts = titled()) => runLabels(pts, mode)

  it('explicit title mode renders titles', () => {
    expect(labels('title').data).toEqual(['Nightly 1', 'Nightly 2', 'Nightly 3'])
  })

  it('date mode renders short dates (no year noise)', () => {
    const out = labels('date', points(2))
    expect(out.data.length).toBe(2)
    expect(out.data[0]).toBe(new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' }).format(new Date(2026, 10, 1)))
  })

  it('title+date mode builds rich markup: plain axis data, two-line formatter', () => {
    const out = labels('title+date')
    // the AXIS data stays plain (tooltips never show rich markup)
    expect(out.data).toEqual(['Nightly 1', 'Nightly 2', 'Nightly 3'])
    expect(out.formatter).toBeTypeOf('function')
    expect(out.formatter!('Nightly 1')).toBe('{t|Nightly 1}\n{d|Nov 1}')
    // the date row rides a muted rich style; both rows sit AT the 12px
    // floor (design 6.3: nothing below 12 — review fix lifted 11 → 12)
    expect(out.rich?.d).toMatchObject({ fontSize: 12 })
    expect(out.rich?.t).toMatchObject({ fontSize: 12 })
  })

  it('strips braces from titles — rich markup cannot be injected', () => {
    const out = runLabels(points(2, { title: () => 'N{i}{bad|style}' }), 'title+date')
    const rendered = out.formatter!('N{i}{bad|style}')
    // the formatter's OWN wrappers are the only braces: the payload
    // segments between them carry none, so no nested style can open
    expect(rendered).toMatch(/^\{t\|[^{}]*\}\n\{d\|[^{}]*\}$/)
  })

  it('auto: no titles → date', () => {
    expect(labels('auto', points(3, {})).data[0]).toMatch(/Nov/)
  })

  it('auto: all-identical titles → date (the title carries no signal)', () => {
    const out = labels('auto', points(3, { title: () => 'Nightly' }))
    expect(out.formatter).toBeUndefined()
    expect(out.data[0]).toMatch(/Nov/)
  })

  it('auto: titles spanning days → title+date', () => {
    const out = labels('auto')
    expect(out.formatter).toBeTypeOf('function')
  })

  it('auto: titles within one day → title alone (no redundant date row)', () => {
    const out = labels('auto', points(3, { title: (i) => `Run ${i}`, day: () => 5 }))
    expect(out.data).toEqual(['Run 0', 'Run 1', 'Run 2'])
    expect(out.formatter).toBeUndefined()
  })

  it('two points on one day add HH:mm precision (intraday trends)', () => {
    const intraday = [
      { testrunId: 'a', createdAt: new Date(2026, 10, 1, 9, 0).getTime() },
      { testrunId: 'b', createdAt: new Date(2026, 10, 1, 21, 0).getTime() },
    ]
    const out = runLabels(intraday, 'date')
    expect(out.data[0]).toMatch(/:\d\d/)
  })
})

describe('the builders carry the context (§6.2/§6.4)', () => {
  it('verdictTrendOption: rotated axis + softened blur on every series', () => {
    const opt = verdictTrendOption(points(3), { scheme: 'light', widthPx: 40 })
    const xAxis = opt.xAxis as { axisLabel: { rotate: number } }
    expect([45, 90]).toContain(xAxis.axisLabel.rotate)
    for (const s of opt.series as { blur?: { itemStyle?: { opacity: number } } }[]) {
      expect(s.blur?.itemStyle?.opacity).toBe(0.55)
    }
  })

  it('verdictTrendOption: the dark scheme drives the status palette', () => {
    const light = verdictTrendOption(points(2), { scheme: 'light' })
    const dark = verdictTrendOption(points(2), { scheme: 'dark' })
    const failedLight = (light.series as { itemStyle: { color: string } }[]).find((s) => (s as unknown as { name: string }).name === 'failed')
    const failedDark = (dark.series as { itemStyle: { color: string } }[]).find((s) => (s as unknown as { name: string }).name === 'failed')
    expect(failedLight?.itemStyle.color).not.toBe(failedDark?.itemStyle.color)
  })
})
