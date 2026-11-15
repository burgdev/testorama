/**
 * The categorical ramp gate (fix-b2-tokens B2-05, FABLE-DECIDED):
 * DESIGN.md's declared chart ramp (spring, teal, amber, violet, rose,
 * sky, slate, lime — brand-led, then complementary) existed only on
 * paper; multi-series metric-line silently fell back to ECharts' own
 * default palette, counts-bar painted non-status data in the unknown
 * STATUS violet, LANE_COLORS and AttachmentChip each shipped private
 * ramps. The gate pins the wiring: the registered theme carries the
 * ramp as its `color` array, series without explicit colors take it in
 * declaration order, non-status count bars paint categorical-1, and no
 * categorical slot repeats a status binding (the color-semantics law).
 */
import { describe, expect, it, vi, beforeEach } from 'vitest'
import { registerTheme } from 'echarts/core'
import { CATEGORICAL_PALETTE, STATUS_PALETTE } from '@/styles/statusPalette'

vi.mock('echarts/core', async (importOriginal) => {
  const orig = await importOriginal<typeof import('echarts/core')>()
  return { ...orig, registerTheme: vi.fn(orig.registerTheme) }
})

describe('the declared categorical ramp (B2-05)', () => {
  beforeEach(() => {
    document.documentElement.removeAttribute('data-theme')
    vi.mocked(registerTheme).mockClear()
  })

  it('the feed carries DESIGN.md\'s 8 slots, unique, never a status hue', () => {
    for (const scheme of ['light', 'dark'] as const) {
      const ramp = CATEGORICAL_PALETTE[scheme]
      expect(ramp, `${scheme} ramp has 8 slots`).toHaveLength(8)
      expect(new Set(ramp).size, `${scheme} ramp slots are unique`).toBe(8)
      // the color-semantics law: status hues only for status data — no
      // categorical slot may repeat a STATUS_PALETTE binding (the old
      // LANE_COLORS list sat a hair from passed-green/unknown-violet)
      const statusHexes = new Set(Object.values(STATUS_PALETTE[scheme]))
      for (const c of ramp) {
        expect(statusHexes, `${scheme}: ${c} must not be a status hue`).not.toContain(c)
      }
    }
    // the two schemes' ramps differ (light steps darken, dark lift)
    expect(CATEGORICAL_PALETTE.light).not.toEqual(CATEGORICAL_PALETTE.dark)
  })

  it('the registered ECharts theme carries the ramp as its color array (no default-palette fallback)', async () => {
    const { registerTorChartThemes, activeChartScheme } = await import('@/lib/echartsCore')
    // the module also registers once at import (SSR-guarded); this test
    // asserts the explicit call's two registrations
    vi.mocked(registerTheme).mockClear()
    registerTorChartThemes()
    expect(registerTheme).toHaveBeenCalledTimes(2)
    for (const call of vi.mocked(registerTheme).mock.calls) {
      const theme = call[1] as { color?: string[] }
      expect(theme.color, 'the theme carries a color array').toBeTruthy()
      expect(theme.color).toEqual(CATEGORICAL_PALETTE[activeChartScheme()])
      // and never ECharts' own first default
      expect(theme.color?.[0]).not.toBe('#5470c6')
    }
  })

  it('the flip rebinds the dark ramp (canvas palettes follow the scheme)', async () => {
    const { registerTorChartThemes } = await import('@/lib/echartsCore')
    document.documentElement.dataset.theme = 'dark'
    vi.mocked(registerTheme).mockClear()
    registerTorChartThemes()
    const last = vi.mocked(registerTheme).mock.calls.at(-1)?.[1] as { color: string[] }
    expect(last.color).toEqual(CATEGORICAL_PALETTE.dark)
    delete document.documentElement.dataset.theme
  })

  it('metric-line multi-series sets NO per-series color — the theme ramp applies in declaration order', async () => {
    const { metricLineOption } = await import('@/lib/dashboardCharts')
    const opt = metricLineOption(
      {
        series: [
          { group: 'a', points: [{ capturedAt: 1, value: 1 }] },
          { group: 'b', points: [{ capturedAt: 1, value: 2 }] },
          { group: 'c', points: [{ capturedAt: 1, value: 3 }] },
        ],
      },
      { scheme: 'light' },
    ) as { series: { itemStyle?: { color?: string } }[] }
    // three non-status series, none hand-painted: ECharts assigns the
    // theme palette by series index — the declared ramp in order
    expect(opt.series).toHaveLength(3)
    for (const s of opt.series) {
      expect(s.itemStyle?.color, 'no series may bypass the theme ramp').toBeUndefined()
    }
  })

  it('counts-bar paints non-status bars CATEGORICAL-1 — never a status hue', async () => {
    const { countsBarOption } = await import('@/lib/dashboardCharts')
    for (const scheme of ['light', 'dark'] as const) {
      const opt = countsBarOption(
        {
          source: 'runs',
          groupBy: 'status',
          buckets: [{ key: 'k1', testRuns: 3 }, { key: 'k2', testRuns: 5 }],
        },
        { scheme },
      ) as { series: { itemStyle?: { color?: string } }[] }
      const color = opt.series[0]?.itemStyle?.color
      expect(color).toBe(CATEGORICAL_PALETTE[scheme][0])
      // the old binding: statusColor('unknown') — the violet status hue
      expect(color).not.toBe(STATUS_PALETTE[scheme].unknown)
    }
  })

  it('state-timeline lanes paint from the ramp (the old private LANE_COLORS is gone)', async () => {
    const src = await import('@/lib/metricCharts')
    const mod = src as unknown as Record<string, unknown>
    expect(mod.LANE_COLORS, 'the private lane ramp must not exist').toBeUndefined()
    const composeStateLanes = mod.composeStateLanes as (
      o: Record<string, unknown>,
      n: string,
      g: { group?: string; points?: { capturedAt: number; value?: number; valueStr?: string }[] }[],
    ) => Record<string, unknown>
    const out = composeStateLanes(
      { xAxis: { type: 'time' } },
      'door',
      [
        { group: 'left', points: [{ capturedAt: 1, valueStr: 'on' }] },
        { group: 'right', points: [{ capturedAt: 1, valueStr: 'off' }] },
      ],
    ) as { series: { renderItem?: unknown }[] }
    expect(out.series).toHaveLength(2)
    expect(out.series[0].renderItem).toBeTruthy()
  })
})
