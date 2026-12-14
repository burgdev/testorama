/**
 * The chart form SWITCH (improve-dashboards design 3; the design-system
 * delta's scenarios; pins 6 and 16 of design 8) — through the mounted
 * WidgetRenderer and DashboardRuntime: the trigger shows exactly where
 * the `...` menu does (never the TV board, the solo embed or the
 * builder), opens a menu with roving focus, a pick autosaves the
 * `chart_forms` preference at once and re-renders; a widget whose form
 * differs from its document's wears "your view: <form>"; the compact
 * law reaches the board's charts (useViewport at setup); and
 * (fix-dashboards-band-row, ruling G) the trigger's glyph is the
 * registered `chart-form` — rendered, registered, no entity's and no
 * widget type's (P7).
 *
 * IMPROVE-DASHBOARDS-2 (design 10's numbering, through the mounted
 * renderer and runtime): pin 1 (the form trigger visible at rest, its
 * title its label), pin 25 (the marks' wrapper and the tile's container
 * query at 480), pin 22's DOM half (the table's verdict cell wears the
 * status anatomy), pin 23's DOM half (the compact key's parent line),
 * pin 24's DOM half (the KPI line and its absent title with no run) and
 * pin 26's unit half (the solo surface prints no card title).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'

const apiMock = vi.fn()

/** THE RULE READER (fix-test-mechanics-batch item 1, the sweep; the
 *  law: test-strategy "The tiers and what each may depend on" — a
 *  web unit pin that reads a style block binds what it asserts to THE
 *  RULE THAT HOLDS IT: the selector, the media prelude when the rule
 *  stands under one, and the declaration in that rule's body), read
 *  by a balanced-brace walk of the comment-stripped style text. NEVER
 *  a window of characters measured from another rule: that pins the
 *  length of whatever stands between the two (or the formatting of
 *  the first line-start brace), and a comment alone flips it. */
function cssRulesOf(src: string): { selector: string; body: string }[] {
  const out: { selector: string; body: string }[] = []
  const style = src.slice(src.indexOf('<style'), src.lastIndexOf('</style>')).replace(/<\/?style\b[^>]*>/g, '').replace(/\/\*[\s\S]*?\*\//g, '')
  const walk = (t: string, prelude: string): void => {
    let i = 0
    while (i < t.length) {
      const open = t.indexOf('{', i)
      if (open === -1) break
      const selector = t.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < t.length && depth > 0) {
        if (t[j] === '{') depth++
        else if (t[j] === '}') depth--
        j++
      }
      const body = t.slice(open + 1, j - 1)
      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
      else out.push({ selector: `${prelude}${selector}`, body })
      i = j
    }
  }
  walk(style, '')
  return out
}

/** THE RULE PIN: the ONE rule of that selector under that prelude
 *  (the walk folds the prelude into the selector string) */
function ruleOf(src: string, sel: string, media = ''): { selector: string; body: string } {
  const norm = (s: string): string => s.replace(/\s+/g, ' ')
  const hit = cssRulesOf(src).filter((r) => {
    const whole = norm(r.selector)
    if (media === '') {
      if (whole.startsWith('@')) return false
      return whole.split(',').some((m) => m.trim() === sel)
    }
    const pre = `${norm(media)} `
    return whole.startsWith(pre) && whole.slice(pre.length).split(',').some((m) => m.trim() === sel)
  })
  expect(hit.map((r) => r.selector), `${sel} under ${media || 'the base rules'}`).toHaveLength(1)
  return hit[0]!
}
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div that RECORDS its option
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const last = { option: undefined as unknown }
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup(props) {
      return () => {
        last.option = props.option
        return h('div', { class: 'chart-stub' })
      }
    },
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    __last: last,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    chartVar: (_n: string, f: string) => f,
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 },
    MOTION: { draw: 600, update: 200, easing: 'quarticOut' },
    chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { spaceId: 'general', project: 'demo' }, query: {}, name: 'board' }),
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default
const DashboardRuntime = (await import('@/components/dashboards/DashboardRuntime.vue')).default
const { clearBoardForms } = await import('@/lib/chartForms')
const { usePref } = await import('@/stores/prefs')
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { DashboardDoc, TrendPoint, Widget, WidgetDataResult } from '@/api/types'
import { runLabels, widgetRunLinks } from '@/lib/dashboardCharts'
import { absTime } from '@/lib/format'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import { shortId } from '@/lib/entityId'

const POINTS: TrendPoint[] = Array.from({ length: 3 }, (_, i) => ({
  testrunId: `run_01M8YRG0X4TY4E9GTN1077W9A${i}`,
  title: `Nightly #${i + 1}`,
  createdAt: new Date(2026, 10, 1 + i).getTime(),
  counts: { passed: 5 - i, failed: i, broken: 0, skipped: 0, unknown: 0, total: 5, flaky: 0, knownFails: 0, newFails: i },
}))
const RESULT: WidgetDataResult = { ref: 't1', type: 'verdict-trend', data: POINTS }
const WIDGET = (over: Partial<Widget> = {}): Widget =>
  ({ id: 't1', type: 'verdict-trend', title: 'Trend', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs' }, ...over }) as Widget
const DOC = (over: Partial<Widget> = {}): DashboardDoc => ({ version: 2, name: 'Board', widgets: [WIDGET(over)] })

/** the stub chart's last option (one widget per mount here) */
const lastOption = async () => {
  const core = await import('@/lib/echartsCore')
  await nextTick()
  return (core as unknown as { __last: { option: { series: { type: string }[]; xAxis: { axisLabel: { rotate: number; width?: number } } } } }).__last.option
}
const bucket = (): Record<string, unknown> =>
  (JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{"values":{}}').values as Record<string, unknown>) ?? {}
const rows = () => [...document.body.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]')]

let wrappers: VueWrapper[] = []
const track = <T extends VueWrapper>(w: T): T => {
  wrappers.push(w)
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: { results: [RESULT] } }))
})
afterEach(() => {
  for (const w of wrappers.reverse()) w.unmount()
  wrappers = []
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('the trigger shows exactly where the ⋯ menu does', () => {
  it('view mode on a board: the trigger beside the menu, labelled with the current form', () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    const trigger = w.get('[data-testid="widget-form-t1"]')
    expect(trigger.attributes('aria-label')).toBe('Chart form: Stacked bars')
    expect(trigger.attributes('aria-haspopup')).toBe('menu')
    expect(w.get('[data-testid="widget-menu-t1"]').text()).toBe('') // the ⋯ menu sits beside it, same parent
    expect(trigger.element.parentElement).toBe(w.get('[data-testid="widget-menu-t1"]').element.parentElement)
  })

  it('the TV board, the solo embed and the builder render no trigger (no interactive chrome)', () => {
    for (const props of [
      { interactive: false },
      { interactive: false, dashboardId: 'b1' },
      { interactive: false, project: 'demo', dashboardId: 'b1' },
    ]) {
      const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, project: 'demo', ...props } }))
      expect(w.find('[data-testid="widget-form-t1"]').exists(), JSON.stringify(props)).toBe(false)
      expect(w.find('[data-testid="widget-menu-t1"]').exists()).toBe(false)
    }
  })

  it('a family with one form (the KPI) offers no switch even in view mode', () => {
    const w = track(
      mount(WidgetRenderer, {
        props: { widget: WIDGET({ type: 'kpi', query: { source: 'runs', metric: 'pass_rate' } }), result: { ref: 't1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.5, unit: 'ratio', testrunId: 'r', createdAt: 1 } }, interactive: true, project: 'demo', dashboardId: 'b1' },
        attachTo: document.body,
      }),
    )
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    expect(w.find('[data-testid="widget-menu-t1"]').exists()).toBe(true)
  })
})

describe('switching by keyboard alone (the design-system scenario)', () => {
  it('opens on the trigger, lands on the current row, the arrows move, a pick saves without a Save button and re-renders', async () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect((await lastOption()).series.map((s) => s.type)).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])

    await w.get('[data-testid="widget-form-t1"]').trigger('click')
    await flushPromises()
    await nextTick()
    const menu = rows()
    expect(menu.map((b) => b.textContent?.trim())).toEqual(['Stacked bars', 'Lines', 'Stacked area', 'Steps', '100% stacked', 'Horizontal bars', 'Table'])
    expect(menu[0]!.getAttribute('aria-checked')).toBe('true')
    // F12: the current row wears its rule and the registered check glyph
    expect(menu[0]!.classList.contains('current')).toBe(true)
    expect(menu[1]!.classList.contains('current')).toBe(false)
    expect(menu[0]!.querySelector('svg')?.closest('[class*="icon"]'), 'the check is an icon, never a literal tick').toBeTruthy()
    expect(menu[0]!.textContent).not.toContain('✓')
    expect(menu[1]!.getAttribute('aria-checked')).toBe('false')
    // roving focus: the current row holds focus
    expect(document.activeElement).toBe(menu[0])

    // ArrowDown moves to Lines, ArrowUp wraps back
    menu[0]!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    expect(document.activeElement).toBe(menu[1])
    menu[1]!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }))
    expect(document.activeElement).toBe(menu[0])
    menu[0]!.dispatchEvent(new KeyboardEvent('keydown', { key: 'End', bubbles: true }))
    expect(document.activeElement).toBe(rows().at(-1))
    rows().at(-1)!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }))
    expect(document.activeElement).toBe(rows()[0])

    // the pick (what Enter/Space produce on the row): autosaved at once
    const lines = rows().find((b) => b.dataset.form === 'lines')!
    lines.focus()
    lines.click()
    await flushPromises()
    expect(bucket().chart_forms).toEqual({ demo: { 'b1/t1': 'lines' } })
    const option = await lastOption()
    expect(option.series.map((s) => s.type)).toEqual(['line', 'line', 'line', 'line', 'line'])
    expect(w.get('[data-testid="widget-form-t1"]').attributes('aria-label')).toBe('Chart form: Lines')
    // the popover closed (after its 120ms exit the rows leave the DOM)
    await new Promise((r) => setTimeout(r, 200))
    expect(rows()).toHaveLength(0)
  })

  it('the table form prints a real table in the body, with status headers and linked run cells', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    const table = w.get('[data-testid="widget-table-t1"]')
    expect(table.findAll('th').map((th) => th.text())).toEqual(['Run', 'failed', 'broken', 'passed', 'skipped', 'unknown', 'Total', 'Pass rate'])
    expect(table.findAll('th').filter((th) => th.classes('keep')).map((th) => th.text())).toEqual(['Run', 'Total', 'Pass rate'])
    const first = table.get('tbody tr td a')
    expect(first.text()).toBe('Nightly #1')
    expect(first.attributes('title')).toBe(POINTS[0]!.testrunId)
    expect(first.attributes('href')).toContain(POINTS[0]!.testrunId)
    expect(w.find('.chart-stub').exists()).toBe(false)
    expect(w.get('[data-testid="widget-form-t1"]').attributes('aria-label')).toBe('Chart form: Table')
  })

  it('the document’s form renders when the viewer stored none; an unoffered stored form falls to the default', async () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET({ display: { form: 'steps' } }), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect((await lastOption()).series.every((s) => (s as { step?: string }).step === 'end')).toBe(true)
    // the viewer stored Lines; the board is grouped (buckets): Lines is unoffered → Stacked bars
    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    const grouped: WidgetDataResult = { ref: 't1', type: 'verdict-trend', data: { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', testRuns: 3, counts: { passed: 0, failed: 3, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, knownFails: 0, newFails: 3 } }] } }
    await w.setProps({ result: grouped })
    await flushPromises()
    const option = await lastOption()
    expect(option.series.map((s) => s.type)).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(w.get('[data-testid="widget-form-t1"]').attributes('aria-label')).toBe('Chart form: Stacked bars')
    // ... and Lines again when the grouping clears
    await w.setProps({ result: RESULT })
    await flushPromises()
    expect((await lastOption()).series.map((s) => s.type)).toEqual(['line', 'line', 'line', 'line', 'line'])
  })
})

describe('opus\'s G2 — the preference is read only where the form trigger renders', () => {
  const REFS: TrendPoint[] = POINTS.map((p, i) => ({ ...p, externalRef: `ci#${i + 1}` }))

  it('a non-interactive renderer with a board id (the builder\'s cell, the wall) shows the DOCUMENT\'s form, whatever the viewer stored', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET({ display: { form: 'steps' } }), result: RESULT, interactive: false, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect((await lastOption()).series.every((s) => (s as { step?: string }).step === 'end')).toBe(true)
    // no document form: the family default, never the stored Lines
    await w.setProps({ widget: WIDGET() })
    expect((await lastOption()).series.map((s) => s.type)).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
  })

  it('the TV board and the solo surface show the document\'s form and wear no "your view" mark', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    const tv = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC({ display: { form: 'steps' } }), dashboardId: 'b1', tv: true }, attachTo: document.body }))
    await flushPromises()
    expect((await lastOption()).series.every((s) => (s as { step?: string }).step === 'end')).toBe(true)
    expect(tv.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual([])
    expect(tv.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    const solo = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1', solo: 't1' }, attachTo: document.body }))
    await flushPromises()
    expect((await lastOption()).series.map((s) => s.type)).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(solo.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual([])
    // ... and view mode on the same board does read it: Lines, with the mark
    const view = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    expect((await lastOption()).series.map((s) => s.type)).toEqual(['line', 'line', 'line', 'line', 'line'])
    expect(view.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual(['your view: Lines'])
  })

  it('opus\'s G3 — the table\'s run cell and the run-link strip read the list row\'s run reference: external ref, else title, else the RUN- short id', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    const mixed: TrendPoint[] = [REFS[0]!, { ...POINTS[1]!, externalRef: undefined }, { ...POINTS[2]!, title: undefined, externalRef: undefined }]
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: { ref: 't1', type: 'verdict-trend', data: mixed }, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    expect(w.findAll('[data-testid="widget-table-t1"] tbody tr td:first-child').map((td) => td.text())).toEqual(['ci#1', 'Nightly #2', shortId('run', POINTS[2]!.testrunId)])
    const links = widgetRunLinks('verdict-trend', mixed)
    expect(links.map((l) => l.label)).toEqual(['ci#1', 'Nightly #2', shortId('run', POINTS[2]!.testrunId)])
    expect(links.map((l) => l.testrunId)).toEqual(mixed.map((p) => p.testrunId))
  })

  it('opus\'s G4 — the trigger and the ⋯ menu wear .tor-hit (the 44px coarse floor)', () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect(w.get('[data-testid="widget-form-t1"]').classes()).toContain('tor-hit')
    expect(w.get('[data-testid="widget-menu-t1"]').classes()).toContain('tor-hit')
  })
})

describe('the code review’s round 1 (F2, F3, F4, F7)', () => {
  const types = async () => (await lastOption()).series.map((s) => s.type)
  const marks = (w: ReturnType<typeof mount>) => w.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())

  it('F2 — a GROUPED verdict trend resolved to Table prints the table (no blank widget)', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    const grouped: WidgetDataResult = { ref: 't1', type: 'verdict-trend', data: { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', parts: undefined, testRuns: 3, counts: { passed: 0, failed: 3, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0 } }] } }
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: grouped, interactive: true, project: 'demo', dashboardId: 'b1', levelLabels: ['Verdict'] }, attachTo: document.body }))
    await flushPromises()
    const table = w.find('[data-testid="widget-table-t1"]')
    expect(table.exists()).toBe(true)
    expect(table.findAll('th').map((th) => th.text()).slice(0, 2)).toEqual(['Verdict', 'failed'])
    expect(table.get('tbody tr td:first-child').text()).toBe('failed')
    expect(w.find('.chart-stub').exists()).toBe(false)
    w.unmount()
  })

  it('F3 — the gate is LIVE on the renderer: leaving the wall (interactive → true) applies the stored form and saves a pick; entering it (→ false) returns to the document’s', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: false, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    // mounted as the wall (tv kept in the URL by zen's exit): the author's form
    expect(await types()).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    await w.setProps({ interactive: true })
    await flushPromises()
    expect(await types()).toEqual(['line', 'line', 'line', 'line', 'line']) // the viewer's Lines apply the moment the trigger renders
    expect(w.find('[data-testid="widget-form-t1"]').attributes('aria-label')).toBe('Chart form: Lines')
    // and a pick saves (before the fix it was a dead trigger)
    await w.find('[data-testid="widget-form-t1"]').trigger('click')
    await flushPromises()
    await nextTick()
    rows()
      .find((b) => b.dataset.form === 'steps')!
      .click()
    await flushPromises()
    expect(bucket().chart_forms).toEqual({ demo: { 'b1/t1': 'steps' } })
    expect((await lastOption()).series.every((s) => (s as { step?: string }).step === 'end')).toBe(true)
    // entering zen at tv=1 on the same instances: the wall keeps the author's form
    await w.setProps({ interactive: false })
    await flushPromises()
    expect(await types()).toEqual(['bar', 'bar', 'bar', 'bar', 'bar'])
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    w.unmount()
  })

  it('F3 — the runtime: the mark and the stored form follow the tv toggle both ways', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    const w = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    expect(marks(w)).toEqual(['your view: Lines'])
    expect(await types()).toEqual(['line', 'line', 'line', 'line', 'line'])
    await w.setProps({ tv: true })
    await flushPromises()
    expect(marks(w)).toEqual([])
    expect(await types()).toEqual(['bar', 'bar', 'bar', 'bar', 'bar']) // the wall keeps the author's forms
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    await w.setProps({ tv: false })
    await flushPromises()
    expect(marks(w)).toEqual(['your view: Lines'])
    expect(await types()).toEqual(['line', 'line', 'line', 'line', 'line'])
    w.unmount()
  })

  it('F4 — the table’s run links respect run-links=false (a kiosk never navigates); on, every run cell is an anchor', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    const off = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1', runLinks: false }, attachTo: document.body }))
    await flushPromises()
    const table = off.get('[data-testid="widget-table-t1"]')
    expect(table.findAll('a')).toHaveLength(0)
    expect(table.get('tbody tr td:first-child').text()).toBe('Nightly #1') // the plain reference prints
    expect(off.find('[data-testid="widget-runlinks-t1"]').exists()).toBe(false)
    off.unmount()
    const on = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    expect(on.get('[data-testid="widget-table-t1"]').findAll('a')).toHaveLength(3)
    on.unmount()
  })

  it('F7 — the header’s marks shrink before the title and never push the tools out', () => {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'WidgetRenderer.vue'), 'utf8')
    // (a plain string, never a template literal: `\s` and `\{` lose their backslashes there)
    const rule = (sel: string): string => new RegExp('\\n' + sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\s*\\{([^}]*)\\}').exec(src)?.[1] ?? ''
    const mark = rule('.wmark')
    expect(mark).toMatch(/flex:\s*0\s+(\d+)\s+auto/) // a shrink budget, never flex: none
    expect(Number(/flex:\s*0\s+(\d+)\s+auto/.exec(mark)![1])).toBeGreaterThanOrEqual(5)
    expect(mark).toContain('min-width: 0')
    expect(mark).toContain('overflow: hidden')
    expect(mark).toContain('text-overflow: ellipsis')
    expect(rule('.wtitle-text')).toMatch(/min-width:\s*\d+ch/) // the title's floor
    expect(rule('.wtools')).toContain('flex: none') // the tools never shrink nor clip away
    // in the DOM: the marks sit in ONE wrapper (improve-dashboards-2 R3.2)
    // between the title and the tools; the tools end the header
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, mark: ['Ignores time range', 'grouped by PLATFORM › run ref', 'your view: Lines'], interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    const header = w.get('header.wtitle').element
    const kids = [...header.children]
    expect(kids.map((k) => k.className)).toEqual(['wtitle-text', 'wmarks', 'wtools'])
    expect(kids.at(-1)?.classList.contains('wtools')).toBe(true)
    const marks = w.get('[data-testid="widget-marks"]').findAll('.wmark')
    expect(marks.map((m) => m.text())).toEqual(['Ignores time range', 'grouped by PLATFORM › run ref', 'your view: Lines'])
    expect(w.findAll('.wmark')).toHaveLength(3) // none outside the wrapper
    // the full text rides each mark's title at every size
    for (const m of marks) expect(m.attributes('title')).toBe(m.text())
    expect(kids.every((k) => k.textContent?.includes('Nightly') ? k.classList.contains('wtitle-text') : true)).toBe(true)
    w.unmount()
  })
})

describe('the UI review’s round 1 (F2; its F8 is improve-dashboards-2’s pin 25 now)', () => {

  it('F2 — a scaled render never mutates the shared label render: ten TV renders and a resize leave the rich styles at 12, and a normal board after Exit reads them whole', async () => {
    const multiDay: TrendPoint[] = Array.from({ length: 10 }, (_, i) => ({ testrunId: `r${i}`, title: `Synthetic scale fixture (4000 results), run ${i + 1}/10 (series daily)`, createdAt: new Date(2026, 10, 1 + i).getTime(), counts: { passed: 5, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 6, flaky: 0 } }))
    const result = (over: Record<string, unknown> = {}): WidgetDataResult => ({ ref: 't1', type: 'verdict-trend', data: multiDay.map((p, i) => ({ ...p, ...over, createdAt: p.createdAt + i })) })
    const cached = runLabels(multiDay)
    expect(cached.rich!.t.fontSize).toBe(12)
    const tv = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, scale: 1.25, project: 'demo' }, attachTo: document.body }))
    // ten renders (each a new result), then a resize at the same size
    for (let i = 0; i < 10; i++) {
      await tv.setProps({ result: result({ createdAt: Date.now() + i }) })
      await flushPromises()
    }
    await tv.setProps({ result: result({ createdAt: Date.now() + 99 }) })
    await flushPromises()
    expect((await lastOption()).xAxis.axisLabel).toBeTruthy()
    const scaled = ((await lastOption()) as unknown as { xAxis: { axisLabel: { rich: { t: { fontSize: number } } } } }).xAxis.axisLabel.rich.t.fontSize
    expect(scaled).toBe(15) // 12 × 1.25, ONCE — never compounding
    expect(cached.rich!.t.fontSize).toBe(12) // the shared render untouched
    tv.unmount()
    // a normal board after Exit: the same input, the cached render, whole
    const normal = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: result(), project: 'demo' }, attachTo: document.body }))
    const plain = ((await lastOption()) as unknown as { xAxis: { axisLabel: { rich: { t: { fontSize: number } } } } }).xAxis.axisLabel.rich.t.fontSize
    expect(plain).toBe(12)
    normal.unmount()
  })

  it('F2 — a widget with an author option override scales a COPY too: the merge never hands the TV walk the shared label render', async () => {
    const multiDay: TrendPoint[] = Array.from({ length: 10 }, (_, i) => ({ testrunId: `o${i}`, title: `Override fixture (4000 results), run ${i + 1}/10 (series daily)`, createdAt: new Date(2026, 10, 1 + i).getTime(), counts: { passed: 5, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 6, flaky: 0 } }))
    const result = (): WidgetDataResult => ({ ref: 't1', type: 'verdict-trend', data: multiDay.map((p) => ({ ...p })) })
    const widget = WIDGET({ option: { grid: { top: 40 } } } as Partial<Widget>)
    const tv = track(mount(WidgetRenderer, { props: { widget, result: result(), scale: 1.25, project: 'demo' }, attachTo: document.body }))
    for (let i = 0; i < 6; i++) {
      await tv.setProps({ result: result() })
      await flushPromises()
    }
    const opt = (await lastOption()) as unknown as { grid: { top: number }; xAxis: { axisLabel: { rich: { t: { fontSize: number } } } } }
    expect(opt.grid.top).toBe(40) // the override applied
    expect(opt.xAxis.axisLabel.rich.t.fontSize).toBe(15) // 12 × 1.25 once
    expect(runLabels(multiDay).rich!.t.fontSize).toBe(12) // the shared render untouched
    tv.unmount()
  })

  it('pin 25 (R3.2) — the marks’ wrapper takes its own row under the title BY THE TILE’S WIDTH: the tile is a named size container, the switch a container query at 480 (never a media breakpoint), the marks whole there', async () => {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'WidgetRenderer.vue'), 'utf8')
    const rule = (sel: string): string => new RegExp('\\n' + sel.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\s*\\{([^}]*)\\}').exec(src)?.[1] ?? ''
    // the tile is the named size container (the KPI tile's precedent)
    expect(rule('.widget')).toContain('container-type: inline-size')
    expect(rule('.widget')).toContain('container-name: widget-tile')
    // at 480 px of tile and up the wrapper IS the title row: display: contents, and the marks keep their shrink budget (F7)
    expect(rule('.wmarks')).toContain('display: contents')
    // under 480: the tile's container query gives the header a second row for the wrapper, and the marks are whole there — they wrap, never ellipsize
    // (the sweep: the pins name their rules under the container's
    // prelude — the old window ran from the prelude anchor to the
    // first line-start brace, pinned to the file's formatting)
    const container = '@container widget-tile (width < 480px)'
    expect(ruleOf(src, '.wtitle', container).body).toMatch(/display:\s*grid/) // the header: the title and the tools on line 1
    expect(ruleOf(src, '.wmarks', container).body).toMatch(/display:\s*flex;[\s\S]*grid-row:\s*2/) // the wrapper: its own row, line 2
    expect(ruleOf(src, '.wmarks .wmark', container).body).toMatch(/flex:\s*0 0 auto;[\s\S]*overflow:\s*visible/) // the marks whole
    // a container query, never a media breakpoint: no @media names 480 (L8's two tier lines are the only ones)
    expect(src).not.toMatch(/@media[^{]*480/)
    // in the DOM there is ONE branch at every tier: the marks in the wrapper inside the header, before the tools; no viewport switch
    for (const compact of [false, true]) {
      window.matchMedia = ((query: string) => ({
        matches: compact && /max-width:\s*640px/.test(query),
        media: query,
        onchange: null,
        addListener: () => {},
        removeListener: () => {},
        addEventListener: () => {},
        removeEventListener: () => {},
        dispatchEvent: () => false,
      })) as unknown as typeof window.matchMedia
      const marks = ['grouped by PLATFORM', 'your view: Table']
      const w = track(mount(WidgetRenderer, { props: { widget: WIDGET({ title: 'Verdict trend' }), result: RESULT, mark: marks, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
      await flushPromises() // the tier lands in the mount hook
      expect(w.find('header.wtitle .wtitle-text').text()).toBe('Verdict trend')
      const row = w.get('header.wtitle [data-testid="widget-marks"]')
      expect(row.findAll('.wmark').map((m) => m.text())).toEqual(marks)
      expect(row.element.closest('.wbody')).toBeNull()
      expect(w.find('header.wtitle [data-testid="widget-form-t1"]').exists()).toBe(true) // the tools keep the title's header
      const kids = [...w.get('header.wtitle').element.children]
      expect(kids.indexOf(row.element)).toBeLessThan(kids.findIndex((k) => k.classList.contains('wtools')))
      w.unmount()
    }
  })
})

describe('the board runtime: the board id, the your-view mark, the per-level grouping mark', () => {
  it('a viewer whose form differs from the document’s wears "your view: <form>"; equal forms say nothing', async () => {
    const w = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
    expect(w.find('[data-testid="widget-form-t1"]').exists()).toBe(true)
    expect(w.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual([])

    usePref('chart_forms').set({ demo: { 'b1/t1': 'lines' } })
    await flushPromises()
    expect(w.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual(['your view: Lines'])

    // the document agrees (lines): no mark
    await w.setProps({ doc: DOC({ display: { form: 'lines' } }) })
    await flushPromises()
    expect(w.findAll('[data-testid="widget-filter-mark"]')).toHaveLength(0)

    // Reset's helper (pin 6): the board's entries go, and the mark with them
    const forms = usePref('chart_forms')
    forms.set(clearBoardForms(forms.value.value, 'demo', 'b1'))
    await w.setProps({ doc: DOC() })
    await flushPromises()
    expect(w.findAll('[data-testid="widget-filter-mark"]')).toHaveLength(0)
    expect(bucket().chart_forms).toEqual({})
  })

  it('the grouped-by mark names every level', async () => {
    apiMock.mockImplementation(async () => ({ data: { results: [{ ref: 't1', type: 'verdict-trend', data: { source: 'runs', groupBy: 'verdict,external_ref', buckets: [] } }] } }))
    const w = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1', selection: { vars: {}, adhoc: '', groupBy: 'verdict,external_ref' } }, attachTo: document.body }))
    await flushPromises()
    await flushPromises()
    const marks = w.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())
    expect(marks).toHaveLength(1)
    expect(marks[0]).toMatch(/^grouped by .+ › .+$/)
  })
})

describe('pin 16 — the compact law reaches the board’s charts (R4.1)', () => {
  const at640 = () => {
    window.matchMedia = ((query: string) => ({
      matches: /max-width:\s*640px/.test(query),
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    })) as unknown as typeof window.matchMedia
  }

  it('at a 640 viewport a trend’s category axis carries rotate 0 under a display mode that would rotate', async () => {
    at640()
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET({ display: { xLabels: 'vertical' } }), result: RESULT, project: 'demo' }, attachTo: document.body }))
    const option = await lastOption()
    expect(option.xAxis.axisLabel.rotate).toBe(0)
    // the same widget on a wide viewport obeys the forced mode
    window.matchMedia = ((query: string) => ({ matches: false, media: query, addEventListener: () => {}, removeEventListener: () => {} })) as unknown as typeof window.matchMedia
    track(mount(WidgetRenderer, { props: { widget: WIDGET({ display: { xLabels: 'vertical' } }), result: RESULT, project: 'demo' }, attachTo: document.body }))
    expect((await lastOption()).xAxis.axisLabel.rotate).toBe(90)
    expect(w.exists()).toBe(true)
  })

  it('at 640 a measured width that would rotate stays flat', async () => {
    at640()
    // a 120px body: ten labels could never lie flat outside the compact law
    class RO {
      constructor(private cb: (entries: { target: Element; contentRect: { width: number; height: number } }[]) => void) {}
      observe(target: Element) {
        this.cb([{ target, contentRect: { width: 120, height: 400 } }])
      }
      disconnect() {}
    }
    vi.stubGlobal('ResizeObserver', RO)
    const many: TrendPoint[] = Array.from({ length: 10 }, (_, i) => ({ ...POINTS[0]!, testrunId: `r${i}`, title: `A rather long run title number ${i}` }))
    track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: { ref: 't1', type: 'verdict-trend', data: many }, project: 'demo' }, attachTo: document.body }))
    const option = await lastOption()
    expect(option.xAxis.axisLabel.rotate).toBe(0)
    expect(option.xAxis.axisLabel.width).toBeLessThanOrEqual(120)
  })
})


// ── fix-dashboards-band-row, ruling G: the trigger's glyph ──────────────
describe('the trigger wears the registered chart-form glyph (fix-dashboards-band-row, ruling G)', () => {
  const read = (rel: string) => readFileSync(join(import.meta.dirname, '..', 'src', rel), 'utf8')

  it('P7 — the trigger\u2019s TorIcon is name="chart-form": no audited entity literal stands on it', () => {
    const renderer = read('components/dashboards/WidgetRenderer.vue')
    // the trigger's own glyph: the TorIcon inside the form trigger's button
    const m = /<button[^>]*:data-testid="`widget-form-\$\{widget\.id\}`"[\s\S]*?<TorIcon\s+name="([\w-]+)"/.exec(renderer)
    expect(m, 'the form trigger carries a TorIcon with a static name').toBeTruthy()
    const name = m![1]!
    // the entity clause: the name is none of the entity glyphs (the Dashboards entity wears `charts`)
    expect(Object.values(ENTITY_GLYPH), `the trigger\u2019s "${name}" is no entity\u2019s`).not.toContain(name)
    // the palette clause: no widget type's mark (the builder palette's TYPE_ICON names them:
    // `pie` is the verdict pie\u2019s, `activity` the metric line\u2019s)
    const palette = read('components/dashboards/WidgetPalette.vue')
    const typeIcons = [...palette.matchAll(/^\s*'?[\w-]+'?:\s*'([\w-]+)',?\s*$/gm)].map((x) => x[1])
    expect(typeIcons.length, 'the palette\u2019s TYPE_ICON literal is read').toBeGreaterThan(4)
    expect(typeIcons, `the trigger\u2019s "${name}" is no widget type\u2019s`).not.toContain(name)
    // and it is the ruled name
    expect(name).toBe('chart-form')
    // the glyph law's own allowlist carries no entry for the renderer (path 2, REJECTED:
    // it would weaken the law's scan); the law itself stays green untouched
    const law = readFileSync(join(import.meta.dirname, 'glyphLaw.spec.ts'), 'utf8')
    const allowlist = /const ALLOWLIST: Record<string, string> = \{([\s\S]*?)\n {2}\}/.exec(law)?.[1] ?? ''
    expect(allowlist).not.toContain('WidgetRenderer')
  })

  it('P7 — the name is REGISTERED: TorIcon\u2019s LUCIDE map maps it to the Lucide component (a package glyph by name; no SVG path written)', () => {
    const tor = read('components/ui/TorIcon.vue')
    const lucide = tor.slice(tor.indexOf('const LUCIDE'), tor.indexOf('const REGISTRY'))
    expect(lucide).toMatch(/^\s*'chart-form':\s*ChartNoAxesCombined,\s*$/m)
    // the component is the pinned package\u2019s (imported by name, in the one import)
    expect(tor).toMatch(/import \{[^}]*\bChartNoAxesCombined\b[^}]*\} from 'lucide-vue-next'/)
    // no map of lib/glyphs.ts takes it: the concept maps are the entities\u2019 and the defect states\u2019 alone
    const glyphs = read('lib/glyphs.ts')
    expect(glyphs).not.toContain('chart-form')
    expect(glyphs).not.toContain('lucide')
  })

  it('P7 — RENDERED: the trigger\u2019s glyph is Lucide\u2019s combined chart at 14 px on the ladder, the chevron beside it', () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    const trigger = w.get('[data-testid="widget-form-t1"]')
    const svgs = trigger.findAll('svg')
    expect(svgs.length).toBe(2)
    const [glyph, chevron] = svgs
    // Lucide\u2019s own class names the icon; Allure\u2019s path (the `charts` square) wears the island class instead
    expect(glyph!.classes()).toContain('lucide-chart-no-axes-combined')
    expect(glyph!.attributes('width')).toBe('14')
    expect(glyph!.attributes('height')).toBe('14')
    expect(glyph!.attributes('aria-hidden')).toBe('true')
    expect(glyph!.element.closest('.tor-icon-allure')).toBeNull()
    expect(glyph!.element.querySelector('.tor-icon-missing, [role="img"]')).toBeNull()
    // the stroke law by the branch: 1.5px at the rung, non-scaling (Lucide's absolute stroke)
    expect(Number(glyph!.attributes('stroke-width'))).toBeCloseTo((1.5 * 24) / 14, 2)
    // the trigger's box, label and hit area are untouched: 24px tall, the menu beside it
    expect(trigger.attributes('aria-label')).toBe('Chart form: Stacked bars')
    expect(trigger.classes()).toContain('tor-hit')
    // the chevron beside it is Allure's, as before, sized through the ladder (the stroke law holds by the branch)
    expect(chevron!.element.closest('.tor-icon-allure')).not.toBeNull()
    expect((chevron!.element as SVGElement).style.width).toBe('var(--tor-icon-xs)')
    // the head comment, the template comment and the style comment name the glyph
    const renderer = read('components/dashboards/WidgetRenderer.vue')
    expect(renderer).not.toMatch(/charts. (glyph|icon)/)
    expect(renderer.match(/chart-form/g)?.length ?? 0).toBeGreaterThanOrEqual(4) // the name, the three comments
  })
})

describe('improve-dashboards-2: the renderer’s own pins (design 10)', () => {
  const rendererSrc = (): string => readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'WidgetRenderer.vue'), 'utf8')
  /** every style rule of the SFC whose selector list names `sel`: [selector, body] (comments stripped first) */
  const rulesNaming = (src: string, sel: string): [string, string][] =>
    [...src.slice(src.indexOf('<style scoped>')).replace(/\/\*[^]*?\*\//g, '').matchAll(/([^{}]+)\{([^}]*)\}/g)]
      .map((m) => [m[1]!.trim(), m[2]!] as [string, string])
      .filter(([selector]) => selector.split(',').some((s) => s.trim() === sel))
  const counts = (passed: number, failed: number) => ({ passed, failed, broken: 0, skipped: 0, unknown: 0, total: passed + failed, flaky: 0 })

  it('pin 1 (R3.1) — the form trigger is visible at rest: its rule reads opacity 1, no reveal selector names it, its title is its label; the ⋯ menu alone keeps the reveal', () => {
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    const trigger = w.get('[data-testid="widget-form-t1"]')
    expect(trigger.attributes('title')).toBe('Chart form: Stacked bars')
    expect(trigger.attributes('title')).toBe(trigger.attributes('aria-label'))
    w.unmount()
    const src = rendererSrc()
    const form = rulesNaming(src, '.wform')
    expect(form.length).toBe(2) // the shared box and the trigger's own rule
    expect(form.filter(([, body]) => /opacity:\s*1/.test(body))).toHaveLength(1)
    for (const [selector, body] of form) expect(body, selector).not.toMatch(/opacity:\s*0/)
    // its hover and focus rules paint the background and the ink, never an opacity
    for (const [selector, body] of rulesNaming(src, '.wform:hover').concat(rulesNaming(src, '.wform:focus-visible'))) {
      expect(body, selector).not.toMatch(/opacity/)
    }
    // the reveal belongs to the ⋯ menu alone: hidden at rest, shown on hover and focus-within, always visible below 1024
    expect(rulesNaming(src, '.wmenu').some(([, body]) => /opacity:\s*0/.test(body))).toBe(true)
    expect(src).toMatch(/\.widget:hover \.wmenu,\n\.widget:focus-within \.wmenu,\n\.wmenu:focus-visible \{\s*opacity: 1;/)
    expect(src).toMatch(/@media \(max-width: 1023px\) \{\s*\.wmenu \{\s*opacity: 1;/)
  })

  it('pin 24 (the DOM half) — the KPI line reads the scope and the relative time with the absolute in its title; the count through toLocaleString() under .tor-nums; with no run the line is empty and carries NO title attribute', () => {
    vi.useFakeTimers()
    try {
      vi.setSystemTime(new Date(2026, 11, 4, 7, 10, 53).getTime())
      const createdAt = new Date(2026, 11, 3, 21, 10, 53).getTime()
      const kpiWidget = WIDGET({ type: 'kpi', query: { source: 'runs', metric: 'total' } as Widget['query'] })
      const withRun = track(mount(WidgetRenderer, { props: { widget: kpiWidget, result: { ref: 't1', type: 'kpi', data: { kpi: 'total', value: 4000, unit: 'count', testrunId: 'r', createdAt } } }, attachTo: document.body }))
      expect(withRun.get('.kpi-value').text()).toBe((4000).toLocaleString())
      if (Intl.NumberFormat().resolvedOptions().locale === 'en-US') expect(withRun.get('.kpi-value').text()).toBe('4,000')
      expect(withRun.get('.kpi-value').classes()).toContain('tor-nums')
      expect(withRun.get('.kpi-sub').text()).toBe('Latest run · 10h ago')
      expect(withRun.get('.kpi-sub').attributes('title')).toBe(absTime(createdAt))
      withRun.unmount()
      const noRun = track(mount(WidgetRenderer, { props: { widget: kpiWidget, result: { ref: 't1', type: 'kpi', data: { kpi: 'total', value: 7, unit: 'count', testrunId: '', createdAt: 0 } } }, attachTo: document.body }))
      const sub = noRun.get('.kpi-sub')
      expect(sub.text()).toBe('')
      expect(sub.element.hasAttribute('title')).toBe(false) // never title="" on an empty line
      noRun.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('pin 22 (the DOM half) — the table’s verdict cell wears the status anatomy, the dot and the word; a lifecycle level’s cell is plain text', () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    const verdict: WidgetDataResult = { ref: 't1', type: 'verdict-trend', data: { source: 'runs', groupBy: 'verdict', buckets: [{ key: 'failed', parts: undefined, testRuns: 3, counts: counts(0, 3) }, { key: 'passed', parts: undefined, testRuns: 5, counts: counts(5, 0) }] } }
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: verdict, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    const cells = w.findAll('[data-testid="widget-table-t1"] tbody tr td:first-child')
    expect(cells.map((c) => c.text())).toEqual(['failed', 'passed'])
    const labels = w.findAll('[data-testid="widget-table-status-t1"]')
    expect(labels.map((l) => l.classes())).toEqual([expect.arrayContaining(['tor-status-label', 'failed']), expect.arrayContaining(['tor-status-label', 'passed'])])
    expect(labels.every((l) => l.find('.tor-status-dot').exists())).toBe(true) // the dot, in the status's own class
    expect(labels[0]!.get('.tor-status-dot').classes()).toContain('failed')
    expect(w.find('[data-testid="widget-table-t1"] .tor-mono').exists()).toBe(false) // never the mono key
    w.unmount()
    const lifecycle: WidgetDataResult = { ...verdict, data: { source: 'runs', groupBy: 'lifecycle', buckets: [{ key: 'live', parts: undefined, testRuns: 1, counts: counts(1, 0) }] } }
    const plain = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: lifecycle, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect(plain.get('[data-testid="widget-table-t1"] tbody tr td:first-child').text()).toBe('live')
    expect(plain.find('[data-testid="widget-table-t1"] .tor-status-label').exists()).toBe(false)
    plain.unmount()
  })

  it('pin 23 (the DOM half) — on the compact table a repeating last-level key carries its parents on a second, muted line; a unique one none; the cell’s title keeps the path', async () => {
    usePref('chart_forms').set({ demo: { 'b1/t1': 'table' } })
    window.matchMedia = ((query: string) => ({
      matches: /max-width:\s*640px/.test(query),
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    })) as unknown as typeof window.matchMedia
    const data = { source: 'runs' as const, groupBy: 'platform,verdict', buckets: [
      { key: 'darwin · failed', parts: ['darwin', 'failed'], testRuns: 3, counts: counts(0, 3) },
      { key: 'darwin · passed', parts: ['darwin', 'passed'], testRuns: 5, counts: counts(5, 0) },
      { key: 'linux · failed', parts: ['linux', 'failed'], testRuns: 2, counts: counts(0, 2) },
    ] }
    const w = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: { ref: 't1', type: 'verdict-trend', data }, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    await flushPromises()
    const cells = w.findAll('[data-testid="widget-table-t1"] tbody tr td:first-child')
    expect(cells.map((c) => c.attributes('title'))).toEqual(['darwin › failed', 'darwin › passed', 'linux › failed'])
    expect(w.findAll('[data-testid="widget-table-key-parents"]').map((e) => e.text())).toEqual(['darwin', 'linux'])
    expect(cells[0]!.get('.wcell-sub').text()).toBe('darwin')
    expect(cells[1]!.find('.wcell-sub').exists()).toBe(false)
    // the key itself is the verdict: the status anatomy above the parent line
    expect(cells[0]!.get('.tor-status-label').classes()).toContain('failed')
    const src = rendererSrc()
    expect(src).toMatch(/\n\.wcell-sub \{[^}]*display: block;[^}]*color: var\(--color-text-muted\);/)
    w.unmount()
    window.matchMedia = ((query: string) => ({ matches: false, media: query, addEventListener: () => {}, removeEventListener: () => {} })) as unknown as typeof window.matchMedia
  })

  it('pin 26 (the unit half, R7.2) — on the solo surface the card’s title yields (the page’s bar names the widget) and the marks stay; the in-place focus surface keeps both', async () => {
    const doc = DOC({ query: { source: 'runs', ignoreDashboardFilters: ['time'] } as Widget['query'] })
    const solo = track(mount(DashboardRuntime, { props: { project: 'demo', doc, dashboardId: 'b1', solo: 't1' }, attachTo: document.body }))
    await flushPromises()
    expect(solo.find('[data-testid="widget-t1"] .wtitle-text').exists()).toBe(false)
    expect(solo.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual(['Ignores time range']) // nothing is silent (§4.2)
    expect(solo.find('[data-testid="widget-t1"] .wtitle-text').exists()).toBe(false)
    expect(solo.find('.focus-bar').exists()).toBe(false)
    expect(solo.find('[data-testid="widget-form-t1"]').exists()).toBe(false)
    solo.unmount()
    // a solo widget without marks prints no header at all
    const bare = track(mount(DashboardRuntime, { props: { project: 'demo', doc: DOC(), dashboardId: 'b1', solo: 't1' }, attachTo: document.body }))
    await flushPromises()
    expect(bare.find('[data-testid="widget-t1"] header.wtitle').exists()).toBe(false)
    bare.unmount()
    // the in-place focus surface keeps both: its bar's title and the card's own row (which carries the marks)
    const focus = track(mount(DashboardRuntime, { props: { project: 'demo', doc, dashboardId: 'b1', focus: 't1' }, attachTo: document.body }))
    await flushPromises()
    expect(focus.find('.focus-bar .focus-title').text()).toBe('Trend')
    expect(focus.get('[data-testid="widget-t1"] .wtitle-text').text()).toBe('Trend')
    expect(focus.findAll('[data-testid="widget-filter-mark"]').map((m) => m.text())).toEqual(['Ignores time range'])
    focus.unmount()
  })

  it('pin 31 (the final review’s F4) — the coarse-pointer header rule is SCOPED to the headers that carry the tools: `.wtitle.tools` alone gives up its 8px; a tool-less header (the TV board’s, the solo page’s) wears no `tools` and keeps its landed padding', () => {
    // the class rides the tools' own condition (`.wtools` renders by it): a board in view mode carries it
    const view = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: true, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect(view.get('header.wtitle').classes()).toContain('tools')
    expect(view.find('header.wtitle .wtools').exists()).toBe(true)
    view.unmount()
    // the wall (interactive false: the TV board, the builder's cell) carries neither
    const wall = track(mount(WidgetRenderer, { props: { widget: WIDGET(), result: RESULT, interactive: false, project: 'demo', dashboardId: 'b1' }, attachTo: document.body }))
    expect(wall.get('header.wtitle').classes()).not.toContain('tools')
    expect(wall.find('header.wtitle .wtools').exists()).toBe(false)
    wall.unmount()
    // THE RULE: under a coarse pointer the padding yields on `.wtitle.tools` alone, never on the bare header
    const src = rendererSrc()
    // (the sweep: the pins name their rules under the coarse prelude —
    // the old zone window ran from the media anchor to the container
    // query's anchor, pinned to the rules' order)
    const coarse = '@media (pointer: coarse)'
    const tools = ruleOf(src, '.wtitle.tools', coarse)
    expect(tools.body).toMatch(/padding-top:\s*0/)
    expect(tools.body).toMatch(/align-items:\s*center/)
    const bare = cssRulesOf(src).filter((r) => {
      const whole = r.selector.replace(/\s+/g, ' ')
      const pre = `${coarse} `
      return whole.startsWith(pre) && whole.slice(pre.length).split(',').some((s) => s.trim() === '.wtitle')
    })
    expect(bare.filter((r) => /padding-top:\s*0/.test(r.body)), 'the bare header never loses its 8px (the mutant: the scope removed)').toHaveLength(0)
  })
})
