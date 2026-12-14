/**
 * Chart-def layer tests (add-metric-history slice 2): the sanitize pass
 * (the render-sanitize HARD REQUIREMENT — stored prefs are function-safe,
 * NOT HTML-safe) and the data composition per value type.
 */
import { describe, expect, it } from 'vitest'
import {
  OptionUnsafeError,
  composeOption,
  dataText,
  hardenTooltip,
  normalizeGroups,
  sanitizeOption,
} from '@/lib/metricCharts'
import type { SeriesGroup } from '@/api/types'

const lineBase = {
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'time' },
  yAxis: { type: 'value', name: 'boot_ms' },
  series: [
    { type: 'line', name: 'boot_ms', encode: { x: 'time', y: 'value' }, symbol: 'none' },
  ],
}

function pts(values: [number, number][]): SeriesGroup[] {
  return [{ group: '', points: values.map(([t, v]) => ({
    capturedAt: t, value: v, caseId: 'c1', testrunId: 'r1', resultId: 'res1',
  })) }]
}

describe('sanitizeOption (function-safe subset at load)', () => {
  it('forces tooltip.renderMode richText + confine — the HTML sink closure', () => {
    const out = sanitizeOption(lineBase)
    expect((out.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((out.tooltip as Record<string, unknown>).confine).toBe(true)
  })

  it('forces richText + confine on EVERY tooltip in the tree — per-series and axisPointer (metric-s2 F1)', () => {
    const stored = {
      tooltip: { trigger: 'axis', renderMode: 'html' },
      axisPointer: { tooltip: { renderMode: 'html', confine: false } },
      series: [
        { type: 'line', tooltip: { renderMode: 'html', confine: false, extra: 1 } },
        { type: 'line', tooltip: 'bogus-string' },
      ],
    }
    const out = sanitizeOption(stored)
    expect((out.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    const ap = (out.axisPointer as Record<string, unknown>).tooltip as Record<string, unknown>
    expect(ap.renderMode).toBe('richText')
    expect(ap.confine).toBe(true)
    const series = out.series as Record<string, unknown>[]
    const s0 = series[0].tooltip as Record<string, unknown>
    expect(s0.renderMode).toBe('richText')
    expect(s0.confine).toBe(true)
    expect(s0.extra).toBe(1) // sibling keys preserved, not just replaced
    // a non-object tooltip value is replaced wholesale by the hardened one
    expect(series[1].tooltip).toEqual({ renderMode: 'richText', confine: true })
    // the stored input is not mutated (hardenTooltip returns a rebuilt tree)
    expect(((stored.series as Record<string, unknown>[])[0].tooltip as Record<string, unknown>).renderMode).toBe('html')
  })

  it('hardenTooltip works on an option without a tooltip block', () => {
    const out = hardenTooltip({ series: [] })
    expect((out.tooltip as Record<string, unknown>).renderMode).toBe('richText')
  })

  it('rejects eval-ish strings (server validation may have evolved since the write)', () => {
    expect(() => sanitizeOption({ tooltip: { formatter: 'function x()' } })).toThrow(OptionUnsafeError)
    expect(() => sanitizeOption({ yAxis: { name: 'a => b' } })).toThrow(OptionUnsafeError)
    expect(() => sanitizeOption({ name: 'javascript:alert(1)' })).toThrow(OptionUnsafeError)
  })

  it('rejects prototype-polluting keys (JSON.parse is the realistic wire path — object literals never own __proto__)', () => {
    const viaWire = JSON.parse('{"series": [{"__proto__": {"polluted": 1}}]}')
    expect(() => sanitizeOption(viaWire)).toThrow(OptionUnsafeError)
    expect(() => sanitizeOption({ constructor: 'x' })).toThrow(OptionUnsafeError)
    const parsed = JSON.parse('{}')
    expect(parsed).toEqual({}) // no pollution happened during the walk
  })

  it('rejects non-objects', () => {
    expect(() => sanitizeOption(null)).toThrow(OptionUnsafeError)
    expect(() => sanitizeOption([1, 2])).toThrow(OptionUnsafeError)
  })

  it('accepts ordinary template strings (formatter placeholders are fine)', () => {
    const out = sanitizeOption({ tooltip: { formatter: '{b}: {c} ms' } })
    expect((out.tooltip as Record<string, unknown>).formatter).toBe('{b}: {c} ms')
  })
})

describe('composeOption', () => {
  it('number → line: injects data pairs, strips encode, forces time x / value y', () => {
    const out = composeOption({
      base: lineBase,
      metric: { name: 'boot_ms', type: 'number', scalar: false },
      groups: pts([[1000, 1], [2000, 2]]),
    })
    expect((out.xAxis as Record<string, unknown>).type).toBe('time')
    expect((out.yAxis as Record<string, unknown>).type).toBe('value')
    const series = out.series as Record<string, unknown>[]
    expect(series).toHaveLength(1)
    expect(series[0].encode).toBeUndefined()
    expect(series[0].data).toEqual([[1000, 1], [2000, 2]])
    expect(series[0].symbol).toBe('none') // presentation template preserved
  })

  it('group fan-out: one series per bucket, legend added, names sanitized', () => {
    const groups: SeriesGroup[] = [
      { group: 'staging', points: [{ capturedAt: 1, value: 5, caseId: 'c', testrunId: 'r', resultId: 'x' }] },
      { group: '<img src=x>', points: [{ capturedAt: 2, value: 6, caseId: 'c', testrunId: 'r', resultId: 'x' }] },
    ]
    const out = composeOption({
      base: lineBase,
      metric: { name: 'boot_ms', type: 'number', scalar: false },
      groups,
    })
    const series = out.series as Record<string, unknown>[]
    expect(series).toHaveLength(2)
    expect(series[1].name).toBe('img src=x') // angle brackets stripped
    expect(out.legend).toBeDefined()
  })

  it('scalar number → gauge carries the latest value', () => {
    const gaugeBase = {
      series: [{ type: 'gauge', name: 'boot_ms', detail: { formatter: '{value}' } }],
    }
    const out = composeOption({
      base: gaugeBase,
      metric: { name: 'boot_ms', type: 'number', scalar: true, unit: 'ms' },
      groups: pts([[1000, 900], [2000, 1234]]),
    })
    const series = out.series as Record<string, unknown>[]
    expect(series[0].type).toBe('gauge')
    expect(series[0].data).toEqual([{ value: 1234, name: 'boot_ms' }])
  })

  it('gauge axis scales to the observed magnitude when no max is stored (metric-s2 F3)', () => {
    const out = composeOption({
      base: { series: [{ type: 'gauge', name: 'boot_ms' }] },
      metric: { name: 'boot_ms', type: 'number', scalar: true, unit: 'ms' },
      groups: pts([[1000, 900], [2000, 1234]]),
    })
    // 1234 observed → ceil(1234 * 1.2 / 1000) * 1000 = 2000: the dial spans
    // the value instead of pinning it against a default 0-100 scale
    const series = out.series as Record<string, unknown>[]
    expect(series[0].max).toBe(2000)
    expect(series[0].min).toBeUndefined() // magnitude scaling adds no stored min
  })

  it('gauge with a stored max keeps the user domain (override wins)', () => {
    const out = composeOption({
      base: { series: [{ type: 'gauge', name: 'boot_ms', max: 5000 }] },
      metric: { name: 'boot_ms', type: 'number', scalar: true },
      groups: pts([[1000, 1234]]),
    })
    expect((out.series as Record<string, unknown>[])[0].max).toBe(5000)
  })

  it('state → custom timeline lanes with runtime renderItem', () => {
    const groups: SeriesGroup[] = [{
      group: '',
      points: [
        { capturedAt: 1000, valueStr: 'on', caseId: 'c', testrunId: 'r', resultId: 'x' },
        { capturedAt: 3000, valueStr: 'off', caseId: 'c', testrunId: 'r', resultId: 'x' },
      ],
    }]
    const out = composeOption({
      base: lineBase,
      metric: { name: 'app_state', type: 'state', scalar: true },
      groups,
    })
    const yAxis = out.yAxis as Record<string, unknown>
    expect(yAxis.type).toBe('category')
    expect(yAxis.data).toEqual(['on', 'off'])
    const series = out.series as Record<string, unknown>[]
    expect(series[0].type).toBe('custom')
    expect(typeof series[0].renderItem).toBe('function')
    // segment 1: t=1000, lane 'on'=0, ends at 3000, on-flag 1
    expect(series[0].data).toEqual([[1000, 0, 3000, 1], [3000, 1, 5000, 0]])
  })

  it('state with explicit user chart type override stays lines (override wins)', () => {
    const overrideBase = {
      xAxis: { type: 'time' },
      series: [{ type: 'bar', name: 'app_state' }],
    }
    const out = composeOption({
      base: overrideBase,
      metric: { name: 'app_state', type: 'state', scalar: true },
      groups: pts([[1, 1]]),
    })
    expect((out.series as Record<string, unknown>[])[0].type).toBe('line')
  })

  it('categorical → category y axis over distinct values', () => {
    const groups: SeriesGroup[] = [{
      group: '',
      points: [
        { capturedAt: 1, valueStr: 'lab', caseId: 'c', testrunId: 'r', resultId: 'x' },
        { capturedAt: 2, valueStr: 'staging', caseId: 'c', testrunId: 'r', resultId: 'x' },
        { capturedAt: 3, valueStr: 'lab', caseId: 'c', testrunId: 'r', resultId: 'x' },
      ],
    }]
    const out = composeOption({
      base: lineBase,
      metric: { name: 'region', type: 'categorical', scalar: true },
      groups,
    })
    expect((out.yAxis as Record<string, unknown>).data).toEqual(['lab', 'staging'])
    const series = out.series as Record<string, unknown>[]
    expect(series[0].data).toEqual([[1, 'lab'], [2, 'staging'], [3, 'lab']])
  })

  it('adds dataZoom only beyond 60 points', () => {
    const many = pts(Array.from({ length: 61 }, (_, i) => [i, i] as [number, number]))
    const out = composeOption({
      base: lineBase,
      metric: { name: 'm', type: 'number', scalar: false },
      groups: many,
    })
    expect(out.dataZoom).toBeDefined()
    const few = composeOption({
      base: lineBase,
      metric: { name: 'm', type: 'number', scalar: false },
      groups: pts([[1, 1], [2, 2]]),
    })
    expect(few.dataZoom).toBeUndefined()
  })

  it('composed output is always tooltip-hardened (richText)', () => {
    const out = composeOption({
      base: lineBase,
      metric: { name: 'm', type: 'number', scalar: false },
      groups: pts([[1, 1]]),
    })
    expect((out.tooltip as Record<string, unknown>).renderMode).toBe('richText')
  })

  it('unsafe stored base throws (the panel falls back to the default pref)', () => {
    expect(() =>
      composeOption({
        base: { series: [{ name: 'function boom()' }] },
        metric: { name: 'm', type: 'number', scalar: false },
        groups: pts([[1, 1]]),
      }),
    ).toThrow(OptionUnsafeError)
  })
})

describe('normalizeGroups (API boundary)', () => {
  it('null series / null points (Go nil-slice marshaling) become empty arrays', () => {
    expect(normalizeGroups(null)).toEqual([])
    expect(normalizeGroups(undefined)).toEqual([])
    // live shape seen on an empty case-scoped query: [{group:'', points:null}]
    const out = normalizeGroups([{ group: '', points: null as unknown as [] }])
    expect(out).toEqual([{ group: '', points: [] }])
    // and composition survives it (renders the empty-window state)
    const composed = composeOption({
      base: lineBase,
      metric: { name: 'm', type: 'number', scalar: false },
      groups: out,
    })
    expect((composed.series as unknown[])[0]).toBeTruthy()
  })
})

describe('dataText', () => {
  it('strips HTML-significant chars from injected data strings', () => {
    expect(dataText('<script>alert(1)</script>')).toBe('scriptalert(1)/script')
    expect(dataText('SN-DEMO-42')).toBe('SN-DEMO-42')
  })
})
