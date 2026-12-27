/**
 * attachmentEchartsSanitize.spec.ts (openspec fix-attachment-echarts-sanitize;
 * design §5 pins U1–U7):
 *
 * Pins every guard on AttachmentChip.vue's uploaded ECharts JSON option path:
 *   U1  EVALISH & prototype-pollution keys refused inline + fullscreen;
 *       <VChart> never mounts; Source code toggle renders inert CodeViewer
 *   U2  HTML-only formatters (omitted/explicit renderMode:'html', per-series,
 *       axisPointer, missing tooltip) hardened to richText + confine at every depth
 *   U3  shape-probed application/json hardened or refused with Source code
 *       available; plain non-chart JSON untouched as text
 *   U4  single-call pre-theme sanitization in loadText + reactive light/dark
 *       theme merge with zero extra sanitizeOption calls, user textStyle
 *       precedence, non-array textStyle guard, and null on refusal
 *   U5  deep nesting (RangeError) and non-object JSON root ([1, 2]) fail closed
 *       to echarts-error with no <VChart> and no stuck echarts-loading
 *   U6  href change resets echartsOption/echartsError/sourceMode; stale
 *       blob.text() resolving after href change cannot overwrite newer state
 *   U7  all 7 R1 canvas/richText image-URL classes + all 6 R2 emptyimage:// /
 *       emptyImage:// bypass surfaces (declared + shape-probed) refused via
 *       OptionUnsafeError; vector path:// symbols stay allowed
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref, watch } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { CATEGORICAL_PALETTE } from '@/styles/statusPalette'

const resolvedTheme = ref<'light' | 'dark'>('light')

vi.mock('@/composables/useTheme', () => ({
  reapplyTheme: vi.fn(),
  useTheme: () => ({
    mode: ref('system'),
    resolved: resolvedTheme,
    set: vi.fn(),
    cycle: vi.fn(),
  }),
}))

vi.mock('@/api/client', () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

vi.mock('vue-router', async () => {
  const { reactive } = await import('vue')
  const route = reactive({
    params: { testrunId: 't1', hash: 'h1' },
    path: '/projects/demo/testruns/t1/report',
    query: {} as Record<string, string>,
    hash: '',
  })
  const go = (to: { query?: Record<string, string>; hash?: string }) => {
    route.query = { ...(to.query ?? {}) }
    route.hash = to.hash ?? ''
    return Promise.resolve()
  }
  const router = { push: go, replace: go, back: () => { route.query = {} } }
  return { useRoute: () => route, useRouter: () => router, stubRoute: route }
})

const renderedVChartOptions: Array<Record<string, unknown> | undefined> = []

vi.mock('@/lib/echartsCore', () => {
  const VChartStub = defineComponent({
    name: 'VChart',
    props: {
      option: { type: Object, default: undefined },
      theme: { type: String, default: undefined },
      autoresize: { type: Boolean, default: false },
    },
    setup(props) {
      renderedVChartOptions.push(props.option as Record<string, unknown> | undefined)
      watch(
        () => props.option,
        (next) => {
          renderedVChartOptions.push(next as Record<string, unknown> | undefined)
        },
      )
      return () => h('div', { 'data-testid': 'vchart-stub' })
    },
  })
  return {
    VChart: VChartStub,
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
  }
})

// the option check the chip runs (chartOption: the part without the engine)
vi.mock('@/lib/chartOption', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/chartOption')>()
  return {
    ...actual,
    sanitizeOption: vi.fn(actual.sanitizeOption),
  }
})

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ViewerAttachmentLink } from '@/api/types'
import { sanitizeOption } from '@/lib/chartOption'
import { LateAttachmentChart } from '@/components/late/parts'

// these cells read the part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  await LateAttachmentChart.preload()
})

const sanitizeSpy = vi.mocked(sanitizeOption)
const apiBlobMock = vi.mocked((await import('@/api/client')).apiBlob)
const { stubRoute } = (await import('vue-router')) as unknown as {
  stubRoute: { query: Record<string, string>; hash: string }
}
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default

Object.assign(URL, {
  createObjectURL: vi.fn(() => 'blob:mock-url'),
  revokeObjectURL: vi.fn(),
})

function textBlob(body: string, type = 'application/json'): Blob {
  const b = new Blob([body], { type })
  return Object.assign(b, { text: () => Promise.resolve(body) })
}

function echartsLink(over: Partial<ViewerAttachmentLink> = {}): ViewerAttachmentLink {
  return {
    id: 'att-ec-1',
    name: 'chart.echarts.json',
    originalFileName: 'chart.echarts.json',
    ext: '.json',
    contentType: 'application/vnd.echarts+json',
    contentLength: 512,
    ...over,
  }
}

function jsonLink(over: Partial<ViewerAttachmentLink> = {}): ViewerAttachmentLink {
  return {
    id: 'att-json-1',
    name: 'payload.json',
    originalFileName: 'payload.json',
    ext: '.json',
    contentType: 'application/json',
    contentLength: 512,
    ...over,
  }
}

function mountChip(link: ViewerAttachmentLink, extraProps: Record<string, unknown> = {}) {
  return mount(AttachmentChip, {
    props: { testrunId: 't1', resultId: 'r1', link, ...extraProps },
    attachTo: document.body,
  })
}

async function openChip(w: ReturnType<typeof mountChip>, kind: 'echarts' | 'text' = 'echarts') {
  await w.find(`[data-testid="att-chip-${kind}"]`).trigger('click')
  await flushPromises()
  await flushPromises()
}

async function openFullscreen(w: ReturnType<typeof mountChip>) {
  const att = w.find('.att').element as HTMLElement
  const expand = att.querySelector('.att-actions button[title^="Open"]') as HTMLButtonElement
  expect(expand, 'fullscreen button must exist').toBeTruthy()
  expand.click()
  await flushPromises()
  await flushPromises()
}

async function clickSourceToggle(w: ReturnType<typeof mountChip>, wantTitle: 'Source code' | 'Rendered view') {
  const att = w.find('.att').element as HTMLElement
  const btn = att.querySelector(`.att-actions button[title="${wantTitle}"]`) as HTMLButtonElement | null
  expect(btn, `row toggle button "${wantTitle}" must exist`).toBeTruthy()
  btn!.click()
  await flushPromises()
  await flushPromises()
}

function expectValidRefusalCopy(text: string) {
  expect(text).toMatch(/^Chart attachment cannot be rendered:/)
  expect(text, 'refusal UI copy must carry no em-dash').not.toContain('\u2014')
}

const BENIGN_CHART = {
  xAxis: { type: 'category', data: ['A', 'B'] },
  yAxis: { type: 'value' },
  series: [{ type: 'bar', data: [10, 20] }],
}

beforeEach(() => {
  resolvedTheme.value = 'light'
  stubRoute.query = {}
  stubRoute.hash = ''
  apiBlobMock.mockReset()
  sanitizeSpy.mockClear()
  renderedVChartOptions.length = 0
  history.pushState({}, '', '/projects/demo/testruns/t1/report')
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('U1: EVALISH strings and prototype-pollution keys are refused inline + fullscreen', () => {
  const hostileCases: Array<{ label: string; rawJson: string }> = [
    {
      label: 'run-6 javascript: + img onerror formatter',
      rawJson: JSON.stringify({
        tooltip: {
          trigger: 'item',
          formatter:
            '<img src=x onerror="window.__probeMark(\'img\')"><a href="javascript:window.__probeMark(\'link\')">click</a>',
        },
        series: [{ type: 'pie', data: [{ name: 'a', value: 1 }] }],
      }),
    },
    {
      label: 'arrow function (=>) string',
      rawJson: JSON.stringify({
        tooltip: { formatter: '(p) => p.name' },
        series: [{ type: 'bar', data: [1, 2] }],
        xAxis: { type: 'category', data: ['a', 'b'] },
      }),
    },
    {
      label: 'eval( string',
      rawJson: JSON.stringify({
        tooltip: { formatter: 'eval("alert(1)")' },
        series: [{ type: 'bar', data: [1, 2] }],
        xAxis: { type: 'category', data: ['a', 'b'] },
      }),
    },
    {
      label: 'function keyword string',
      rawJson: JSON.stringify({
        tooltip: { formatter: 'function (p) { return p.name }' },
        series: [{ type: 'bar', data: [1, 2] }],
        xAxis: { type: 'category', data: ['a', 'b'] },
      }),
    },
    {
      label: 'top-level __proto__ key',
      rawJson:
        '{"__proto__":{"polluted":true},"xAxis":{"type":"category","data":["a"]},"yAxis":{"type":"value"},"series":[{"type":"bar","data":[1]}]}',
    },
    {
      label: 'nested constructor key',
      rawJson:
        '{"xAxis":{"type":"category","data":["a"]},"series":[{"type":"bar","data":[1],"itemStyle":{"constructor":{"prototype":{"x":1}}}}]}',
    },
    {
      label: 'nested prototype key',
      rawJson:
        '{"xAxis":{"type":"category","data":["a"]},"series":[{"type":"bar","data":[1],"prototype":{"bad":1}}]}',
    },
  ]

  for (const tc of hostileCases) {
    it(`refuses ${tc.label} inline + fullscreen and preserves Source code escape hatch`, async () => {
      apiBlobMock.mockResolvedValue(textBlob(tc.rawJson, 'application/vnd.echarts+json'))
      const w = mountChip(echartsLink({ id: `u1-${tc.label.slice(0, 8)}` }))
      await openChip(w, 'echarts')

      // Inline refusal: role="alert", data-testid="echarts-error", zero <VChart>
      const err = w.find('[data-testid="att-preview-echarts"] [data-testid="echarts-error"]')
      expect(err.exists(), `${tc.label}: inline refusal alert must render`).toBe(true)
      expect(err.attributes('role')).toBe('alert')
      expectValidRefusalCopy(err.text().trim())
      expect(w.find('[data-testid="vchart-stub"]').exists(), `${tc.label}: <VChart> must not mount inline`).toBe(false)
      expect(renderedVChartOptions).toHaveLength(0)

      // Fullscreen refusal: same alert, zero <VChart> in modal
      await openFullscreen(w)
      const modal = document.querySelector('[data-testid="att-modal"]')
      expect(modal, `${tc.label}: fullscreen modal must open`).toBeTruthy()
      const modalErr = modal!.querySelector('[data-testid="echarts-error"]')
      expect(modalErr, `${tc.label}: fullscreen modal must render echarts-error (mutant 4.4)`).toBeTruthy()
      expect(modalErr!.getAttribute('role')).toBe('alert')
      expectValidRefusalCopy((modalErr!.textContent ?? '').trim())
      expect(modal!.querySelector('[data-testid="vchart-stub"]'), `${tc.label}: <VChart> must not mount in fullscreen`).toBeNull()

      // Close fullscreen via query reset and verify inline Source code toggle renders inert CodeViewer
      stubRoute.query = {}
      await flushPromises()
      await clickSourceToggle(w, 'Source code')
      expect(w.find('[data-testid="att-preview-text"]').exists(), `${tc.label}: Source code must open CodeViewer`).toBe(true)
      expect(w.find('[data-testid="att-preview-text"]').text()).toContain('series')
      expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)

      await clickSourceToggle(w, 'Rendered view')
      expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)

      w.unmount()
    })
  }
})

describe('U2: HTML-only formatters harden every tooltip to richText + confine', () => {
  it('forces renderMode=richText and confine=true on omitted, explicit html, per-series, and axisPointer tooltips', async () => {
    const htmlOption = {
      tooltip: {
        trigger: 'axis',
        renderMode: 'html',
        confine: false,
        formatter: '<img src="/__beacon"><img src=x onerror="1">',
      },
      axisPointer: {
        tooltip: {
          renderMode: 'html',
          confine: false,
          formatter: '<b>axis</b>',
        },
      },
      xAxis: {
        type: 'category',
        data: ['a', 'b'],
        axisPointer: {
          tooltip: {
            renderMode: 'html',
            formatter: '<i>x-axis</i>',
          },
        },
      },
      yAxis: { type: 'value' },
      series: [
        {
          type: 'bar',
          data: [1, 2],
          tooltip: {
            renderMode: 'html',
            confine: false,
            formatter: '<img src="http://exfil.test/__beacon">',
          },
        },
      ],
    }
    apiBlobMock.mockResolvedValue(textBlob(JSON.stringify(htmlOption), 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u2-explicit' }))
    await openChip(w, 'echarts')

    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)
    const opt = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect(opt).toBeTruthy()
    expect((opt.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((opt.tooltip as Record<string, unknown>).confine).toBe(true)

    const apTip = (opt.axisPointer as Record<string, unknown>).tooltip as Record<string, unknown>
    expect(apTip.renderMode).toBe('richText')
    expect(apTip.confine).toBe(true)

    const xApTip = ((opt.xAxis as Record<string, unknown>).axisPointer as Record<string, unknown>)
      .tooltip as Record<string, unknown>
    expect(xApTip.renderMode).toBe('richText')
    expect(xApTip.confine).toBe(true)

    const seriesTip = ((opt.series as Array<Record<string, unknown>>)[0]!).tooltip as Record<string, unknown>
    expect(seriesTip.renderMode).toBe('richText')
    expect(seriesTip.confine).toBe(true)

    w.unmount()
  })

  it('hardens omitted renderMode and inserts hardened tooltip when absent', async () => {
    const omittedMode = {
      tooltip: {
        trigger: 'item',
        formatter: '<img src="/__beacon">',
      },
      series: [{ type: 'pie', data: [{ name: 'ok', value: 1 }] }],
    }
    apiBlobMock.mockResolvedValueOnce(textBlob(JSON.stringify(omittedMode), 'application/vnd.echarts+json'))
    const w1 = mountChip(echartsLink({ id: 'u2-omitted' }))
    await openChip(w1, 'echarts')
    const opt1 = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect((opt1.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((opt1.tooltip as Record<string, unknown>).confine).toBe(true)
    w1.unmount()

    renderedVChartOptions.length = 0
    apiBlobMock.mockResolvedValueOnce(textBlob(JSON.stringify(BENIGN_CHART), 'application/vnd.echarts+json'))
    const w2 = mountChip(echartsLink({ id: 'u2-missing' }))
    await openChip(w2, 'echarts')
    const opt2 = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect(opt2.tooltip).toEqual({ renderMode: 'richText', confine: true })
    w2.unmount()
  })
})

describe('U3: shape-probed application/json and plain non-chart JSON', () => {
  it('hardens HTML-only shape-probed application/json to richText and exposes Source code toggle', async () => {
    const shapeHtml = {
      xAxis: { type: 'category', data: ['s1', 's2'] },
      yAxis: { type: 'value' },
      tooltip: { trigger: 'axis', renderMode: 'html', formatter: '<img src="/__beacon">' },
      series: [{ type: 'bar', data: [10, 20] }],
    }
    apiBlobMock.mockResolvedValue(textBlob(JSON.stringify(shapeHtml)))
    const w = mountChip(jsonLink({ id: 'u3-shape-html', name: 'shape-html.json' }))
    await openChip(w, 'text')

    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)
    const opt = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect((opt.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((opt.tooltip as Record<string, unknown>).confine).toBe(true)
    await clickSourceToggle(w, 'Source code')
    expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)
    w.unmount()
  })

  it('refuses EVALISH and __proto__ shape-probed application/json with Source code toggle visible (hasRenderedView tracks effectiveKind)', async () => {
    const cases = [
      JSON.stringify({
        xAxis: { type: 'category', data: ['s1'] },
        yAxis: { type: 'value' },
        tooltip: { formatter: '<a href="javascript:alert(1)">x</a>' },
        series: [{ type: 'bar', data: [1] }],
      }),
      '{"__proto__":{"x":1},"xAxis":{"type":"category","data":["s1"]},"series":[{"type":"bar","data":[1]}]}',
    ]
    for (const [idx, raw] of cases.entries()) {
      apiBlobMock.mockResolvedValueOnce(textBlob(raw))
      const w = mountChip(jsonLink({ id: `u3-shape-bad-${idx}`, name: `shape-bad-${idx}.json` }))
      await openChip(w, 'text')

      const err = w.find('[data-testid="att-preview-echarts"] [data-testid="echarts-error"]')
      expect(err.exists(), `case ${idx}: refused shape-probed JSON must render echarts-error`).toBe(true)
      expect(err.attributes('role')).toBe('alert')
      expectValidRefusalCopy(err.text().trim())
      expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)

      // Source code switch MUST exist on refused shape-probed JSON (hasRenderedView tracks effectiveKind)
      await clickSourceToggle(w, 'Source code')
      expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)
      w.unmount()
    }
  })

  it('leaves plain non-chart application/json as text, formatted, without calling sanitizeOption', async () => {
    const plain = JSON.stringify({ name: 'fn', note: 'function x() { return 1 }' })
    apiBlobMock.mockResolvedValue(textBlob(plain))
    const w = mountChip(jsonLink({ id: 'u3-plain', name: 'plain.json' }))
    await openChip(w, 'text')

    expect(sanitizeSpy).not.toHaveBeenCalled()
    expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)
    // not a chart: the switch is the formatted JSON's (openspec
    // fix-attachment-viewer-ux, R5), and it shows the file's own text
    expect(w.find('[data-testid="att-preview-text"] code').text()).toContain('\n  "note"')
    await clickSourceToggle(w, 'Source code')
    expect(w.find('[data-testid="att-preview-text"] code').text()).toBe(plain)
    w.unmount()
  })
})

describe('U4: single-call pre-theme sanitization + reactive theme merge', () => {
  it('calls sanitizeOption exactly once on raw unmerged JSON and flips theme with zero extra calls', async () => {
    apiBlobMock.mockResolvedValue(textBlob(JSON.stringify(BENIGN_CHART), 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u4-theme' }))
    await openChip(w, 'echarts')

    // Mutant 4.6 (theme-before-sanitize): input to sanitizeOption MUST NOT carry theme defaults
    expect(sanitizeSpy).toHaveBeenCalledTimes(1)
    const rawArg = sanitizeSpy.mock.calls[0]![0] as Record<string, unknown>
    expect(rawArg).not.toHaveProperty('textStyle')
    expect(rawArg).not.toHaveProperty('color')

    const lightOpt = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect((lightOpt.textStyle as Record<string, unknown>).color).toBe('#15201f')
    expect(lightOpt.color).toEqual(CATEGORICAL_PALETTE.light)
    expect((lightOpt.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((lightOpt.tooltip as Record<string, unknown>).confine).toBe(true)

    // Flip light -> dark -> light: VChart option updates reactively, sanitizeOption stays at 1 call
    resolvedTheme.value = 'dark'
    await nextTick()
    const darkOpt = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect((darkOpt.textStyle as Record<string, unknown>).color).toBe('#e8eeed')
    expect(darkOpt.color).toEqual(CATEGORICAL_PALETTE.dark)
    expect((darkOpt.tooltip as Record<string, unknown>).renderMode).toBe('richText')
    expect((darkOpt.tooltip as Record<string, unknown>).confine).toBe(true)
    expect(sanitizeSpy, 'theme flip must trigger zero extra sanitizeOption calls (mutant 4.6)').toHaveBeenCalledTimes(1)

    resolvedTheme.value = 'light'
    await nextTick()
    const lightAgain = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect((lightAgain.textStyle as Record<string, unknown>).color).toBe('#15201f')
    expect(lightAgain.color).toEqual(CATEGORICAL_PALETTE.light)
    expect(sanitizeSpy).toHaveBeenCalledTimes(1)

    w.unmount()
  })

  it('preserves user textStyle precedence and guards against array textStyle', async () => {
    const userStyled = {
      ...BENIGN_CHART,
      textStyle: { fontSize: 13, color: '#112233' },
      color: ['#abcdef'],
    }
    apiBlobMock.mockResolvedValueOnce(textBlob(JSON.stringify(userStyled), 'application/vnd.echarts+json'))
    const w1 = mountChip(echartsLink({ id: 'u4-user-style' }))
    await openChip(w1, 'echarts')
    const opt1 = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect(opt1.textStyle).toEqual({ color: '#112233', fontSize: 13 })
    expect(opt1.color).toEqual(['#abcdef'])
    w1.unmount()

    renderedVChartOptions.length = 0
    const arrayTextStyle = { ...BENIGN_CHART, textStyle: ['keep-array'] }
    apiBlobMock.mockResolvedValueOnce(textBlob(JSON.stringify(arrayTextStyle), 'application/vnd.echarts+json'))
    const w2 = mountChip(echartsLink({ id: 'u4-array-style' }))
    await openChip(w2, 'echarts')
    const opt2 = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect(Array.isArray(opt2.textStyle), 'array textStyle must not be spread into a plain object').toBe(true)
    expect(opt2.textStyle).toEqual(['keep-array'])
    w2.unmount()
  })

  it('keeps themedEchartsOption null across theme flips when option is refused', async () => {
    const bad = {
      ...BENIGN_CHART,
      tooltip: { formatter: 'javascript:alert(1)' },
    }
    apiBlobMock.mockResolvedValue(textBlob(JSON.stringify(bad), 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u4-refused' }))
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)
    expect(renderedVChartOptions).toHaveLength(0)

    resolvedTheme.value = 'dark'
    await nextTick()
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)
    expect(renderedVChartOptions).toHaveLength(0)
    expect(sanitizeSpy).toHaveBeenCalledTimes(1)
    w.unmount()
  })
})

describe('U5: adversarial deep nesting (RangeError) and non-object JSON fail closed', () => {
  it('fails closed on RangeError deep nesting with no <VChart> and no stuck loading state', async () => {
    // Depth 6,000 inside an option triggers RangeError in walk() (measured in design §6)
    const deepNest = '{"xAxis":{},"series":[{"type":"bar","data":' + '['.repeat(6000) + '1' + ']'.repeat(6000) + '}]}'
    apiBlobMock.mockResolvedValue(textBlob(deepNest, 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u5-deep' }))
    await openChip(w, 'echarts')

    const err = w.find('[data-testid="echarts-error"]')
    expect(err.exists(), 'deep nesting must render echarts-error').toBe(true)
    expect(err.attributes('role')).toBe('alert')
    expectValidRefusalCopy(err.text().trim())
    expect(err.text()).toContain('validation depth')
    expect(w.find('[data-testid="echarts-loading"]').exists(), 'must not stick on loading').toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)
    w.unmount()
  })

  it('fails closed on non-object JSON root [1, 2]', async () => {
    apiBlobMock.mockResolvedValue(textBlob('[1, 2]', 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u5-array' }))
    await openChip(w, 'echarts')

    const err = w.find('[data-testid="echarts-error"]')
    expect(err.exists()).toBe(true)
    expect(err.attributes('role')).toBe('alert')
    expectValidRefusalCopy(err.text().trim())
    expect(w.find('[data-testid="echarts-loading"]').exists()).toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('U6: href change resets option/error/sourceMode and guards stale blob.text()', () => {
  it('resets echartsOption, echartsError, and sourceMode when link href changes', async () => {
    const hostile = JSON.stringify({
      ...BENIGN_CHART,
      tooltip: { formatter: 'javascript:alert(1)' },
    })
    const clean = JSON.stringify(BENIGN_CHART)

    apiBlobMock.mockResolvedValueOnce(textBlob(hostile, 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u6-bad' }))
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)
    await clickSourceToggle(w, 'Source code')
    expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)

    // Switch href to a benign attachment: error + sourceMode must reset
    apiBlobMock.mockResolvedValueOnce(textBlob(clean, 'application/vnd.echarts+json'))
    await w.setProps({ link: echartsLink({ id: 'u6-good', name: 'good.echarts.json' }) })
    await flushPromises()
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="echarts-error"]').exists(), 'stale echartsError must not leak across href').toBe(false)
    expect(w.find('[data-testid="att-preview-text"]').exists(), 'sourceMode must reset across href').toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)

    // Switch back to a hostile attachment: old benign echartsOption must not leak
    apiBlobMock.mockResolvedValueOnce(textBlob(hostile, 'application/vnd.echarts+json'))
    await w.setProps({ link: echartsLink({ id: 'u6-bad-2', name: 'bad2.echarts.json' }) })
    await flushPromises()
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="vchart-stub"]').exists(), 'stale echartsOption must not leak across href').toBe(false)
    w.unmount()
  })

  it('ignores stale blob.text() resolving after href changed', async () => {
    let resolveStaleText!: (s: string) => void
    const staleBlob = Object.assign(new Blob([''], { type: 'application/vnd.echarts+json' }), {
      text: () => new Promise<string>((r) => { resolveStaleText = r }),
    })
    const cleanText = JSON.stringify({
      ...BENIGN_CHART,
      title: { text: 'Fresh Chart' },
    })
    const hostileText = JSON.stringify({
      ...BENIGN_CHART,
      tooltip: { formatter: 'javascript:alert(1)' },
    })

    // First load stalls on blob.text()
    apiBlobMock.mockResolvedValueOnce(staleBlob)
    const w = mountChip(echartsLink({ id: 'u6-slow' }))
    await openChip(w, 'echarts')
    expect(resolveStaleText).toBeTypeOf('function')

    // Switch href and load the fresh clean chart
    apiBlobMock.mockResolvedValueOnce(textBlob(cleanText, 'application/vnd.echarts+json'))
    await w.setProps({ link: echartsLink({ id: 'u6-fast', name: 'fast.echarts.json' }) })
    await flushPromises()
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)
    expect((renderedVChartOptions.at(-1)?.title as Record<string, unknown>)?.text).toBe('Fresh Chart')

    // Now the stale hostile blob.text() resolves: must NOT overwrite the fresh chart or set echartsError
    resolveStaleText(hostileText)
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="echarts-error"]').exists(), 'stale blob.text() must not overwrite new attachment').toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)
    expect((renderedVChartOptions.at(-1)?.title as Record<string, unknown>)?.text).toBe('Fresh Chart')

    // Reverse race: stale clean blob.text() must not overwrite a fresh refused attachment
    let resolveStaleClean!: (s: string) => void
    const staleCleanBlob = Object.assign(new Blob([''], { type: 'application/vnd.echarts+json' }), {
      text: () => new Promise<string>((r) => { resolveStaleClean = r }),
    })
    apiBlobMock.mockResolvedValueOnce(staleCleanBlob)
    await w.setProps({ link: echartsLink({ id: 'u6-slow-clean', name: 'slow-clean.echarts.json' }) })
    await flushPromises()
    await openChip(w, 'echarts')

    apiBlobMock.mockResolvedValueOnce(textBlob(hostileText, 'application/vnd.echarts+json'))
    await w.setProps({ link: echartsLink({ id: 'u6-fast-bad', name: 'fast-bad.echarts.json' }) })
    await flushPromises()
    await openChip(w, 'echarts')
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(false)

    resolveStaleClean(cleanText)
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="vchart-stub"]').exists(), 'stale clean blob.text() must not mount VChart over refusal').toBe(false)

    w.unmount()
  })
})

describe('U7: all 7 R1 canvas/richText image-URL classes + all 6 R2 emptyimage:// bypass surfaces refused; path:// allowed', () => {
  const imageUrlVectors: Array<{ label: string; linkKind?: 'echarts' | 'json'; option: Record<string, unknown> }> = [
    // R1 class 1: series[].symbol image:// (+ whitespace/case + protocol-relative)
    {
      label: 'series[].symbol image:// same-origin',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: 'image:///__beacon', data: [1] }],
      },
    },
    {
      label: 'series[].symbol leading whitespace + uppercase IMAGE://',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: '  IMAGE://http://exfil.test/__beacon', data: [1] }],
      },
    },
    {
      label: 'series[].symbol protocol-relative image:////',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: 'image:////exfil.test/__beacon', data: [1] }],
      },
    },
    // R2 bypass surface 1a + 1b: series[].symbol emptyimage:// and emptyImage://
    {
      label: 'R2 bypass series[].symbol emptyimage:///__beacon',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: 'emptyimage:///__beacon', data: [1] }],
      },
    },
    {
      label: 'R2 bypass series[].symbol emptyImage://http://exfil.test/__beacon',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: 'emptyImage://http://exfil.test/__beacon', data: [1] }],
      },
    },
    // R1 class 6 + R2 bypass surface 2: legend.icon
    {
      label: 'legend.icon image://',
      option: {
        legend: { icon: 'image:///__beacon' },
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', name: 's', data: [1] }],
      },
    },
    {
      label: 'R2 bypass legend.icon emptyImage://',
      option: {
        legend: { icon: 'emptyImage://http://exfil.test/__beacon' },
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', name: 's', data: [1] }],
      },
    },
    // R1 class 6 + R2 bypass surface 3: dataZoom[].handleIcon
    {
      label: 'dataZoom[].handleIcon image://',
      option: {
        dataZoom: [{ type: 'slider', handleIcon: 'image://http://exfil.test/__beacon' }],
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: [1] }],
      },
    },
    {
      label: 'R2 bypass dataZoom[].handleIcon emptyimage://',
      option: {
        dataZoom: [{ type: 'slider', handleIcon: 'emptyimage:///__beacon' }],
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: [1] }],
      },
    },
    // R2 bypass surface 4: gauge pointer.icon
    {
      label: 'R2 bypass gauge pointer.icon emptyImage://',
      option: {
        series: [{ type: 'gauge', pointer: { icon: 'emptyImage://http://exfil.test/__beacon' }, data: [{ value: 50 }] }],
      },
    },
    // R2 bypass surface 5: xAxis.axisLine.symbol array
    {
      label: 'R2 bypass xAxis.axisLine.symbol array emptyimage://',
      option: {
        xAxis: { type: 'category', data: ['a'], axisLine: { symbol: ['none', 'emptyimage:///__beacon'] } },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: [1] }],
      },
    },
    // R2 bypass surface 6: series[].itemStyle.decal.symbol
    {
      label: 'R2 bypass series[].itemStyle.decal.symbol emptyImage://',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [
          {
            type: 'bar',
            itemStyle: { decal: { symbol: 'emptyImage://http://exfil.test/__beacon' } },
            data: [1],
          },
        ],
      },
    },
    // R1 class 2 + 7: root backgroundColor { image } (same-origin, bare-relative, protocol-relative)
    {
      label: 'root backgroundColor { image } bare-relative',
      option: {
        backgroundColor: { image: '__beacon_rel', repeat: 'repeat' },
        ...BENIGN_CHART,
      },
    },
    {
      label: 'root backgroundColor { image } protocol-relative',
      option: {
        backgroundColor: { image: '//exfil.test/__beacon' },
        ...BENIGN_CHART,
      },
    },
    // R1 class 3: tooltip.backgroundColor { image }
    {
      label: 'tooltip.backgroundColor { image }',
      option: {
        tooltip: { trigger: 'item', backgroundColor: { image: '/__beacon' } },
        ...BENIGN_CHART,
      },
    },
    // R1 class 4: axisLabel & label rich.*.backgroundColor { image }
    {
      label: 'xAxis.axisLabel.rich.*.backgroundColor { image }',
      option: {
        xAxis: {
          type: 'category',
          data: ['{tag|A}'],
          axisLabel: { rich: { tag: { backgroundColor: { image: 'http://exfil.test/__beacon' } } } },
        },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: [1] }],
      },
    },
    {
      label: 'series[].label.rich.*.backgroundColor { image }',
      option: {
        ...BENIGN_CHART,
        series: [
          {
            type: 'bar',
            data: [1],
            label: { show: true, formatter: '{tag|{c}}', rich: { tag: { backgroundColor: { image: '/__beacon' } } } },
          },
        ],
      },
    },
    // R1 class 5: series[].itemStyle.color and root color[] { image }
    {
      label: 'series[].itemStyle.color { image }',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'bar', data: [1], itemStyle: { color: { image: '/__beacon' } } }],
      },
    },
    {
      label: 'root color[] { image }',
      option: {
        color: [{ image: 'http://exfil.test/__beacon' }],
        ...BENIGN_CHART,
      },
    },
    // Shape-probed application/json { image } & emptyimage://
    {
      label: 'shape-probed application/json tooltip.backgroundColor { image }',
      linkKind: 'json',
      option: {
        tooltip: { backgroundColor: { image: '/__beacon' } },
        ...BENIGN_CHART,
      },
    },
    {
      label: 'shape-probed application/json series[].symbol emptyimage://',
      linkKind: 'json',
      option: {
        xAxis: { type: 'category', data: ['a'] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', symbol: 'emptyimage:///__beacon', data: [1] }],
      },
    },
  ]

  for (const [idx, tc] of imageUrlVectors.entries()) {
    it(`refuses ${tc.label} inline + fullscreen and preserves Source code`, async () => {
      const raw = JSON.stringify(tc.option)
      const isJson = tc.linkKind === 'json'
      apiBlobMock.mockResolvedValue(textBlob(raw, isJson ? 'application/json' : 'application/vnd.echarts+json'))
      const w = mountChip(
        isJson
          ? jsonLink({ id: `u7-${idx}`, name: `u7-${idx}.json` })
          : echartsLink({ id: `u7-${idx}`, name: `u7-${idx}.echarts.json` }),
      )
      await openChip(w, isJson ? 'text' : 'echarts')

      const err = w.find('[data-testid="att-preview-echarts"] [data-testid="echarts-error"]')
      expect(err.exists(), `${tc.label}: must refuse via OptionUnsafeError`).toBe(true)
      expect(err.attributes('role')).toBe('alert')
      expectValidRefusalCopy(err.text().trim())
      expect(w.find('[data-testid="vchart-stub"]').exists(), `${tc.label}: <VChart> must not mount inline`).toBe(false)

      await openFullscreen(w)
      const modal = document.querySelector('[data-testid="att-modal"]')
      expect(modal?.querySelector('[data-testid="echarts-error"]'), `${tc.label}: fullscreen must render echarts-error`).toBeTruthy()
      expect(modal?.querySelector('[data-testid="vchart-stub"]'), `${tc.label}: <VChart> must not mount in fullscreen`).toBeNull()

      stubRoute.query = {}
      await flushPromises()
      await clickSourceToggle(w, 'Source code')
      expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)
      w.unmount()
    })
  }

  it('continues accepting vector path:// symbols and benign non-string image fields', async () => {
    const pathChart = {
      xAxis: { type: 'category', data: ['a', 'b'] },
      yAxis: { type: 'value' },
      series: [
        {
          type: 'line',
          symbol: 'path://M0,0 L10,10 L0,10 Z',
          itemStyle: { decal: { symbol: 'path://M0,0 L4,4' } },
          data: [1, 2],
        },
      ],
      meta: { image: null },
    }
    apiBlobMock.mockResolvedValue(textBlob(JSON.stringify(pathChart), 'application/vnd.echarts+json'))
    const w = mountChip(echartsLink({ id: 'u7-path-ok' }))
    await openChip(w, 'echarts')

    expect(w.find('[data-testid="echarts-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="vchart-stub"]').exists()).toBe(true)
    const opt = renderedVChartOptions.at(-1) as Record<string, unknown>
    expect(((opt.series as Array<Record<string, unknown>>)[0]!).symbol).toBe('path://M0,0 L10,10 L0,10 Z')
    w.unmount()
  })
})
