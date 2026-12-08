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
  runLabelSelection,
  runLabels,
  verdictTrendOption,
  type RunLabelMode,
} from '@/lib/dashboardCharts'
import { CHART_STATUS_PALETTE } from '@/styles/statusPalette'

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

describe('runLabels — the identity modes (add-run-identity-labels)', () => {
  // full ULID ids: shared timestamp prefix, distinct entropy suffixes
  const IDS = [
    'run_01M6VZA2NM02VB4BP69STV7QT7',
    'run_01M6VZA2NM02VB4BP69SAAAAAAA',
    'run_01M6VZA2NM02VB4BP69SZZZZZZZ',
  ]
  const seeded = (titles: (string | undefined)[]) =>
    titles.map((title, i) => ({
      testrunId: IDS[i],
      title,
      createdAt: new Date(2026, 10, 1 + i).getTime(),
    }))

  it('legacy title/date values still resolve (stored dashboards)', () => {
    const pts = seeded(['Nightly 1', 'Nightly 2'])
    expect(runLabels(pts, 'title').data).toEqual(['Nightly 1', 'Nightly 2'])
    expect(runLabels(pts, 'title+date').formatter).toBeTypeOf('function')
    expect(runLabels(pts, 'date').data[0]).toMatch(/Nov/)
  })

  it('short-name: the trailing #N tail is the label', () => {
    const pts = seeded(['Python demo suite #25', 'Python demo suite #26'])
    expect(runLabels(pts, 'short-name').data).toEqual(['#25', '#26'])
  })

  it('short-name without a #N tail falls back to the short id', () => {
    const pts = seeded(['Python demo suite', 'ad hoc upload'])
    expect(runLabels(pts, 'short-name').data).toEqual(['RUN-STV7QT7', 'RUN-AAAAAAA'])
  })

  it('short-id: the entropy suffix, never the shared timestamp prefix', () => {
    const pts = seeded(['a', 'b', 'c'])
    expect(runLabels(pts, 'short-id').data).toEqual(['RUN-STV7QT7', 'RUN-AAAAAAA', 'RUN-ZZZZZZZ'])
  })

  it('sequence prefers the executor buildOrder', () => {
    const pts = seeded(['run A', 'run B']).map((p, i) => ({ ...p, buildOrder: 25 + i }))
    expect(runLabels(pts, 'sequence').data).toEqual(['#25', '#26'])
  })

  it('sequence falls back to the #N tail, then the short id', () => {
    expect(runLabels(seeded(['suite #7', 'suite #8']), 'sequence').data).toEqual(['#7', '#8'])
    expect(runLabels(seeded(['one', 'two']), 'sequence').data).toEqual(['RUN-STV7QT7', 'RUN-AAAAAAA'])
  })

  it('short identity + date composes ONE line with the “ · ” join', () => {
    const pts = seeded(['suite #25', 'suite #26']) // spans Nov 1–2
    expect(runLabels(pts, { identity: 'short-name', withDate: true }).data).toEqual([
      `#25 · ${new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' }).format(new Date(2026, 10, 1))}`,
      `#26 · ${new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' }).format(new Date(2026, 10, 2))}`,
    ])
  })

  it('a one-day window composes with the time only (RUN-… · 14:02)', () => {
    const pts = [
      { testrunId: IDS[0], createdAt: new Date(2026, 10, 8, 14, 2).getTime() },
      { testrunId: IDS[1], createdAt: new Date(2026, 10, 8, 15, 40).getTime() },
    ]
    const out = runLabels(pts, { identity: 'short-id', withDate: true })
    // the time part is locale-shaped (14:02 or 02:02 PM) — build the
    // expectation with the same formatter the pipeline uses
    const fmtTime = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' })
    expect(out.data[0]).toBe(`RUN-STV7QT7 · ${fmtTime.format(new Date(pts[0]!.createdAt))}`)
    expect(out.data[1]).toBe(`RUN-AAAAAAA · ${fmtTime.format(new Date(pts[1]!.createdAt))}`)
  })

  it('name + date keeps the two-line rich treatment (full titles are long)', () => {
    const out = runLabels(seeded(['Nightly 1', 'Nightly 2']), { identity: 'name', withDate: true })
    expect(out.data).toEqual(['Nightly 1', 'Nightly 2'])
    expect(out.formatter!('Nightly 1')).toBe('{t|Nightly 1}\n{d|Nov 1}')
  })

  it('withDate on the date identity is a no-op', () => {
    const out = runLabels(seeded(['a', 'b']), { identity: 'date', withDate: true })
    expect(out.data[0]).toMatch(/Nov/)
    expect(out.formatter).toBeUndefined()
  })
})

describe('runLabelSelection — stored display prefs → the label choice', () => {
  it('unset and legacy values normalize (title+date → name+date)', () => {
    expect(runLabelSelection(undefined)).toBe('auto')
    expect(runLabelSelection({ runLabel: 'title' })).toEqual({ identity: 'name' })
    expect(runLabelSelection({ runLabel: 'title+date' })).toEqual({ identity: 'name', withDate: true })
  })

  it('the runLabelDate checkbox composes the identity with its date', () => {
    expect(runLabelSelection({ runLabel: 'short-id' })).toEqual({ identity: 'short-id' })
    expect(runLabelSelection({ runLabel: 'short-id', runLabelDate: true })).toEqual({ identity: 'short-id', withDate: true })
    // an already-composed legacy value keeps its date even without the checkbox
    expect(runLabelSelection({ runLabel: 'title+date', runLabelDate: false })).toEqual({ identity: 'name', withDate: true })
  })
})

describe('rotation applies AFTER the label choice', () => {
  const counts = { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 }
  const wide = [
    { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7', title: 'Python demo suite #25', createdAt: 1, counts },
    { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT8', title: 'Python demo suite #26', createdAt: 2, counts },
    { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT9', title: 'Python demo suite #27', createdAt: 3, counts },
    { testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT0', title: 'Python demo suite #28', createdAt: 4, counts },
  ]

  it('full names rotate at a width where short labels stay flat', () => {
    const nameOpt = verdictTrendOption(wide, { scheme: 'light', widthPx: 240, display: { runLabel: 'name' } })
    const shortOpt = verdictTrendOption(wide, { scheme: 'light', widthPx: 360, display: { runLabel: 'short-name' } })
    const nameAxis = nameOpt.xAxis as { axisLabel: { rotate: number } }
    const shortAxis = shortOpt.xAxis as { axisLabel: { rotate: number } }
    expect([45, 90]).toContain(nameAxis.axisLabel.rotate)
    expect(shortAxis.axisLabel.rotate).toBe(0)
  })

  it('short labels keep the SAME escalation ladder when crowded', () => {
    const many = Array.from({ length: 12 }, (_, i) => ({
      testrunId: `run_01M6VZA2NM02VB4BP69STV7QT${i}`,
      createdAt: i,
      counts,
    }))
    const opt = verdictTrendOption(many, { scheme: 'light', widthPx: 150, display: { runLabel: 'short-id' } })
    const axis = opt.xAxis as { axisLabel: { rotate: number } }
    expect([45, 90]).toContain(axis.axisLabel.rotate)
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

  // row 71's old body expected the dark scheme to paint the status marks
  // differently from the light one, then the chart-status ruling of
  // 2026-11-22 (one fixed map, the dark entries in both schemes) made
  // them equal; IMPROVE-DASHBOARDS-2 design 4 re-opened that ruling: the
  // fills are SCHEME-KEYED again, each map proven as marks on its own card
  // (styles/statusPalette.ts; tests/statusPaletteContrast.spec.ts).
  it('verdictTrendOption: the status fills are the scheme’s own map (light failed #b50f21, dark failed #ffaca5)', () => {
    const light = verdictTrendOption(points(2), { scheme: 'light' })
    const dark = verdictTrendOption(points(2), { scheme: 'dark' })
    const colorOf = (opt: { series: { name?: string; itemStyle?: { color?: string } }[] }, status: string) => opt.series.find((s) => s.name === status)?.itemStyle?.color
    expect(colorOf(light as never, 'failed')).toBe(CHART_STATUS_PALETTE.light.failed)
    expect(colorOf(dark as never, 'failed')).toBe(CHART_STATUS_PALETTE.dark.failed)
    expect(colorOf(light as never, 'failed')).not.toBe(colorOf(dark as never, 'failed'))
    // the whole stack follows its scheme, status by status
    for (const status of ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const) {
      expect(colorOf(light as never, status), `light ${status}`).toBe(CHART_STATUS_PALETTE.light[status])
      expect(colorOf(dark as never, status), `dark ${status}`).toBe(CHART_STATUS_PALETTE.dark[status])
    }
  })
})
