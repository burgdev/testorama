/**
 * chartForms (improve-dashboards design 3, the pins of design 8): THE
 * ONE form table per family and axis (pin 1), the resolution law (pin
 * 4), the two account preferences and the server-cap trim (pin 5), and
 * the board's Reset helper (pin 6). Pure functions — no DOM.
 */
import { describe, expect, it } from 'vitest'
import {
  CHART_FORMS,
  GROUPING_RECENT_MAX,
  PREF_VALUE_MAX_BYTES,
  PREF_REGISTRY,
  fitPrefValue,
  prefValueBytes,
} from '@/lib/prefs/registry'
import { rememberGrouping } from '@/composables/useGroupingRecent'
import {
  chartAxisOf,
  chartFormKey,
  clearBoardForms,
  familyOf,
  formLabel,
  formChoices,
  formsFor,
  resolveForm,
  storedChartForm,
  widgetForm,
  withChartForm,
} from '@/lib/chartForms'
import type { ChartForm, Widget } from '@/api/types'
import type { ChartFormsPref } from '@/lib/prefs/registry'

/** a typed literal (contextual typing keeps the form names narrow) */
const pref = (o: Record<string, Record<string, ChartForm>>): ChartFormsPref => o

const TREND_TIME = ['bars', 'lines', 'area', 'steps', 'percent', 'horizontal-bars', 'table']

describe('pin 1 — formsFor returns design 3’s table in order', () => {
  it('a run trend on the time axis offers seven forms, stacked bars first', () => {
    expect(formsFor('run-trend', 'time')).toEqual(TREND_TIME)
  })

  it('the GROUP axis offers no Lines, Steps or Area (categories sorted by size draw no trend)', () => {
    const group = formsFor('run-trend', 'group')
    expect(group).toEqual(['bars', 'horizontal-bars', 'percent', 'table'])
    for (const falseTrend of ['lines', 'steps', 'area']) expect(group).not.toContain(falseTrend)
  })

  it('the counts bar, the verdict pie, the metric line and the KPI', () => {
    expect(formsFor('counts', 'group')).toEqual(['bars', 'horizontal-bars', 'donut', 'table'])
    expect(formsFor('verdict-pie', 'group')).toEqual(['donut', 'horizontal-bars', 'table'])
    expect(formsFor('metric', 'time')).toEqual(['lines', 'steps', 'bars', 'area', 'table'])
    expect(formsFor('kpi', 'time')).toEqual([])
  })

  it('every offered form is the wire vocabulary, and the first is the default', () => {
    for (const family of ['run-trend', 'counts', 'verdict-pie', 'metric', 'kpi'] as const) {
      for (const axis of ['time', 'group'] as const) {
        for (const f of formsFor(family, axis)) expect(CHART_FORMS).toContain(f)
      }
    }
    expect(resolveForm(undefined, undefined, 'verdict-pie', 'group')).toBe('donut')
    expect(resolveForm(undefined, undefined, 'metric', 'time')).toBe('lines')
  })

  it('the labels read the stack where the family stacks', () => {
    expect(formLabel('bars', 'run-trend')).toBe('Stacked bars')
    expect(formLabel('bars', 'counts')).toBe('Bars')
    expect(formLabel('area', 'run-trend')).toBe('Stacked area')
    expect(formLabel('area', 'metric')).toBe('Area')
    expect(formLabel('percent', 'run-trend')).toBe('100% stacked')
    expect(formChoices('verdict-pie', 'group').map((c) => c.label)).toEqual(['Donut', 'Horizontal bars', 'Table'])
  })

  it('the axis follows the answer: a grouped run trend plots buckets', () => {
    const buckets = { source: 'runs', groupBy: 'verdict', buckets: [] }
    expect(chartAxisOf('verdict-trend', buckets)).toBe('group')
    expect(chartAxisOf('verdict-trend', [])).toBe('time')
    expect(chartAxisOf('counts-bar', buckets)).toBe('group')
    expect(chartAxisOf('metric-line', { series: [] })).toBe('time')
    expect(familyOf('quality-stack')).toBe('run-trend')
  })
})

describe('pin 4 — resolution: the preference, then display.form, then the default', () => {
  it('the preference wins over the document, the document over the default', () => {
    expect(resolveForm('lines', 'area', 'run-trend', 'time')).toBe('lines')
    expect(resolveForm(undefined, 'area', 'run-trend', 'time')).toBe('area')
    expect(resolveForm(undefined, undefined, 'run-trend', 'time')).toBe('bars')
  })

  it('a stored form the family does not offer on the current axis falls to the default', () => {
    // the viewer stored Lines, then grouped the board: Lines is unoffered there
    expect(resolveForm('lines', undefined, 'run-trend', 'group')).toBe('bars')
    // ... the document's offered form still applies
    expect(resolveForm('lines', 'percent', 'run-trend', 'group')).toBe('percent')
    // ... and an unoffered document form falls to the default as well
    expect(resolveForm('steps', 'lines', 'run-trend', 'group')).toBe('bars')
    // Lines again when the grouping clears
    expect(resolveForm('lines', 'area', 'run-trend', 'time')).toBe('lines')
  })

  it('widgetForm composes type, answer and the stored switch', () => {
    const w = { id: 't1', type: 'verdict-trend', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' } } as Widget
    expect(widgetForm(w, [], undefined)).toBe('bars')
    expect(widgetForm(w, [], 'steps')).toBe('steps')
    expect(widgetForm(w, { buckets: [] }, 'steps')).toBe('bars')
  })
})

describe('pin 5 — chart_forms and grouping_recent: account, projectMap, trimmed under the server cap', () => {
  it('both are account-synced project maps', () => {
    for (const key of ['chart_forms', 'grouping_recent'] as const) {
      expect(PREF_REGISTRY[key].sync, `${key} must be account-synced`).toBe('account')
      expect(PREF_REGISTRY[key].projectMap, `${key} is a project map`).toBe(true)
    }
  })

  it('the validators take the shapes and refuse the rest (never throw)', () => {
    const forms = PREF_REGISTRY.chart_forms
    expect(forms.validate({ p: { 'b/w': 'lines' } })).toBe(true)
    expect(forms.validate({ p: { 'b/w': 'sparkline' } })).toBe(false)
    expect(forms.validate([])).toBe(false)
    const recent = PREF_REGISTRY.grouping_recent
    expect(recent.validate({ p: ['env.os', 'verdict,lifecycle'] })).toBe(true)
    expect(recent.validate({ p: Array.from({ length: GROUPING_RECENT_MAX + 1 }, (_, i) => `k${i}`) })).toBe(false)
    expect(recent.validate({ p: [''] })).toBe(false)
  })

  it('a value grown past 3,800 bytes is trimmed UNDER it before the write, the coldest board first', () => {
    // 60 boards × 10 widgets, well past the cap
    const big: Record<string, Record<string, 'horizontal-bars'>> = { p: {} }
    for (let b = 0; b < 60; b++) for (let w = 0; w < 10; w++) big.p[`b${b}/w${w}`] = 'horizontal-bars'
    expect(prefValueBytes(big)).toBeGreaterThan(PREF_VALUE_MAX_BYTES)

    const out = withChartForm(big, 'p', 'b59/w9', 'lines')
    expect(prefValueBytes(out)).toBeLessThanOrEqual(PREF_VALUE_MAX_BYTES)
    // the entry just written survives
    expect(out.p['b59/w9']).toBe('lines')
    // the coldest board's entries dropped first — and WHOLE: every
    // surviving board keeps all ten of its widgets, and the survivors
    // are the hottest suffix (b0 is gone, the last boards remain)
    const boards = new Set(Object.keys(out.p).map((k) => k.split('/')[0]))
    expect(boards.has('b0')).toBe(false)
    expect(boards.has('b59')).toBe(true)
    for (const b of boards) {
      expect(Object.keys(out.p).filter((k) => k.startsWith(`${b}/`)).length, `${b} kept whole`).toBe(10)
    }
    const min = Math.min(...[...boards].map((b) => Number(b.slice(1))))
    for (let i = min; i < 60; i++) expect(boards.has(`b${i}`), `b${i} is in the hottest suffix`).toBe(true)
    // the caller's value is never mutated
    expect(big.p['b0/w0']).toBe('horizontal-bars')
  })

  it('a value under the cap is returned as is; the generic fitter drops what its evict names', () => {
    const small = pref({ p: { 'b/w': 'bars' } })
    expect(withChartForm(small, 'p', 'b/w', 'lines')).toEqual({ p: { 'b/w': 'lines' } })
    const many = Object.fromEntries(Array.from({ length: 200 }, (_, i) => [`k${i}`, 'x'.repeat(40)]))
    const fitted = fitPrefValue(many, (d: Record<string, string>) => {
      const first = Object.keys(d)[0]
      if (!first) return false
      delete d[first]
      return true
    })
    expect(prefValueBytes(fitted)).toBeLessThanOrEqual(PREF_VALUE_MAX_BYTES)
    expect(Object.keys(fitted).length).toBeGreaterThan(0)
  })

  it('a switch touches its whole board (the board becomes the hottest)', () => {
    const v = pref({ p: { 'A/w1': 'lines', 'B/w1': 'lines', 'A/w2': 'area' } })
    const out = withChartForm(v, 'p', 'A/w1', 'steps')
    expect(Object.keys(out.p)).toEqual(['B/w1', 'A/w2', 'A/w1'])
    expect(storedChartForm(out, 'p', chartFormKey('A', 'w1'))).toBe('steps')
    expect(storedChartForm(out, 'p', 'A/w9')).toBeUndefined()
    expect(storedChartForm(out, 'other', 'A/w1')).toBeUndefined()
  })
})

describe('the code review’s round 1 — F9: the trim’s order is project-major, said as it is', () => {
  it('the coldest PROJECT’s coldest board drops first (the value is a project map: projects in write order, a project’s boards in write order)', () => {
    // P holds board A (written first); Q holds B, written later; then C
    // joins P and the value crosses the cap. The law, folded: the coldest
    // project (Q, touched before P's last write) loses its coldest board
    // first — even past A, which is older but sits in the hotter project.
    let v = pref({ P: {} })
    const key = (board: string, w: number) => `${board}/widget-${String(w).padStart(2, '0')}`
    for (let w = 0; w < 10; w++) v = withChartForm(v, 'P', key('board-A', w), 'horizontal-bars')
    for (let w = 0; w < 60; w++) v = withChartForm(v, 'Q', key('board-B', w), 'horizontal-bars')
    expect(Object.keys(v.Q ?? {})).toHaveLength(60) // B intact before the cap
    for (let w = 0; w < 50; w++) v = withChartForm(v, 'P', key('board-C', w), 'horizontal-bars')
    expect(prefValueBytes(v)).toBeLessThanOrEqual(PREF_VALUE_MAX_BYTES)
    expect(Object.keys(v.P ?? {}).filter((k) => k.startsWith('board-A/'))).toHaveLength(10) // A, the older board, survives
    expect(Object.keys(v.P ?? {}).filter((k) => k.startsWith('board-C/'))).toHaveLength(50) // the entry just written, with its whole board
    expect(Object.keys(v.Q ?? {}).filter((k) => k.startsWith('board-B/'))).toHaveLength(0) // B, the warmer board, went first
  })
})

describe('the code review’s round 1 — F14: a recent entry is bounded by its grammar, never by one key', () => {
  it('the validator takes three keys of 128 chars (386) and refuses one char more; the writer never stores what the validator would refuse', () => {
    const legal = ['a'.repeat(128), 'b'.repeat(128), 'c'.repeat(128)].join(',')
    expect(legal).toHaveLength(386)
    expect(PREF_REGISTRY.grouping_recent.validate({ p: [legal] })).toBe(true)
    expect(PREF_REGISTRY.grouping_recent.validate({ p: [`${legal}x`] })).toBe(false)
    expect(rememberGrouping(undefined, 'demo', legal)).toEqual({ demo: [legal] })
    expect(rememberGrouping(undefined, 'demo', `${legal}x`)).toEqual({}) // skipped: one such entry would void the whole value
    expect(rememberGrouping({ demo: ['verdict'] }, 'demo', 'x'.repeat(500))).toEqual({ demo: ['verdict'] })
  })
})

describe('pin 6 — Reset clears that board’s chart_forms entries and no other board’s', () => {
  it('clears the one board in the one project', () => {
    const v = pref({
      P: { 'A/w1': 'lines', 'A/w2': 'area', 'B/w1': 'steps' },
      Q: { 'C/w1': 'donut' },
    })
    const out = clearBoardForms(v, 'P', 'A')
    expect(out).toEqual({ P: { 'B/w1': 'steps' }, Q: { 'C/w1': 'donut' } })
    // the caller's value is never mutated
    expect(v.P['A/w1']).toBe('lines')
  })

  it('an emptied project goes with its last board; an empty value stays empty', () => {
    expect(clearBoardForms(pref({ P: { 'A/w1': 'lines' } }), 'P', 'A')).toEqual({})
    expect(clearBoardForms(undefined, 'P', 'A')).toEqual({})
  })
})
