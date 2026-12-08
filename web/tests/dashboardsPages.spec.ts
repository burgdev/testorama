/**
 * The dashboards pages' anatomy (improve-dashboards-2 R7.3, R7.4;
 * design 10's PINS 27 and 28): Manage spans the page — the 920px
 * column cap is gone from its root, the header's primary action sits
 * at the page's right edge; the template picker keeps its measured
 * 920px frame in BOTH pages (three across at 1440); every template
 * card and chip wears the registered `plus` glyph (TorIcon), never a
 * text "+". The builder's grid names a tile ONCE: the preview cells
 * render no title row (the edit bar is the tile's name and its verbs);
 * view mode renders it.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: 'board-edit' }),
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  onBeforeRouteLeave: () => {},
}))

vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  return {
    VChart: defineComponent({ props: { option: { type: Object, required: false, default: undefined } }, setup: () => () => h('div', { class: 'chart-stub' }) }),
    REGISTERED: [],
    CHART_TEXT_STYLE: {},
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: {},
  }
})

const src = (p: string): string => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

const DashboardTemplatePicker = (await import('@/components/dashboards/DashboardTemplatePicker.vue')).default
const DashboardGridEditor = (await import('@/components/dashboards/DashboardGridEditor.vue')).default
const { useDashboardDraft } = await import('@/composables/useDashboardDraft')
import type { DashboardDoc, DashboardTemplate } from '@/api/types'

const TEMPLATES: DashboardTemplate[] = [
  { key: 'overview', name: 'Overview', description: 'the house default', doc: { version: 2, name: 'Overview', widgets: [{ id: 'a', type: 'kpi', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } }] } },
  { key: 'trend', name: 'Trend', description: 'verdicts over time', doc: { version: 2, name: 'Trend', widgets: [] } },
] as unknown as DashboardTemplate[]

const DOC: DashboardDoc = {
  version: 2,
  name: 'Builder',
  widgets: [
    { id: 'kpi1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
  ],
}

beforeEach(() => {
  setActivePinia(createPinia())
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: [] })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('pin 27 — Manage spans the page; the pickers keep their 920px frame; the glyphs, never a text +', () => {
  it('the 920px cap is gone from Manage\u2019s root; the landing\u2019s .empty keeps its cap; the empty picker takes the frame', () => {
    const manage = src('src/views/DashboardsManage.vue')
    // the ROOT is uncapped: the header's action sits at the page's right edge
    expect(manage).not.toMatch(/\.dashboards\s*\{[^}]*max-width:\s*920px/s)
    // the EMPTY PICKER takes the measured frame (three across at 1440)
    expect(manage).toMatch(/\.empty-picker\s*\{[^}]*max-width:\s*920px/s)
    // the landing's .empty keeps its cap (the dashed frame's measure)
    const landing = src('src/views/DashboardsLanding.vue')
    expect(landing).toMatch(/\.empty\s*\{[^}]*max-width:\s*920px/s)
  })

  it('no template card or chip prints a text "+": the registered plus glyph rides TorIcon', () => {
    const manage = src('src/views/DashboardsManage.vue')
    const picker = src('src/components/dashboards/DashboardTemplatePicker.vue')
    // the chips' and the cards' CTAs carry no "+ " text interpolation
    expect(manage).not.toMatch(/>\s*\+\s*\{\{/)
    expect(picker).not.toMatch(/`\+\s*\$\{/)
    expect(manage).toContain('name="plus"')
    expect(picker).toContain('name="plus"')
  })

  it('the picker\u2019s cards render the plus glyph and the widget count, no text plus (DOM)', async () => {
    const w = mount(DashboardTemplatePicker, { props: { templates: TEMPLATES, creating: '' } })
    await flushPromises()
    const cards = w.findAll('.tpl')
    expect(cards.length).toBe(2)
    expect(cards[0].find('svg').exists()).toBe(true) // the glyph
    expect(cards[0].find('.tpl-cta').text()).not.toContain('+')
    expect(cards[0].find('.tpl-cta').text()).toContain('1 widgets')
    w.unmount()
  })
})

describe('pin 28 — the builder names a tile once: the preview cells render no title row', () => {
  const WIDGET = { id: 'kpi1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } } as const

  it('the builder\u2019s grid renders no .wtitle (the edit bar is the tile\u2019s name); the renderer\u2019s default renders it', async () => {
    const draft = useDashboardDraft(DOC)
    const w = mount(DashboardGridEditor, {
      props: { project: 'demo', draft, results: new Map() },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w.find('.wtitle').exists()).toBe(false)
    w.unmount()
    // THE SAME RENDERER at its default (view mode): the title row renders
    const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default
    const w2 = mount(WidgetRenderer, {
      props: { widget: WIDGET, result: { ref: 'kpi1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.9, unit: 'ratio', testrunId: 'l1', createdAt: 1 } } },
      attachTo: document.body,
    })
    await flushPromises()
    expect(w2.find('.wtitle').exists()).toBe(true)
    expect(w2.find('.wtitle-text').text()).toBe('Pass rate')
    w2.unmount()
  })
})
