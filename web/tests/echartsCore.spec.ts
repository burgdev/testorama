import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, nextTick } from 'vue'
import { registerTheme } from 'echarts/core'
import { useTheme } from '@/composables/useTheme'

vi.mock('echarts/core', async (importOriginal) => {
  const orig = await importOriginal<typeof import('echarts/core')>()
  return { ...orig, registerTheme: vi.fn(orig.registerTheme) }
})

/** the chart-theme seam (add-dashboard-refactoring slice A): the two
 *  registered themes + the composable that keeps them synced with the
 *  scheme flip. A regression here repaints NOTHING (vue-echarts re-inits
 *  on the theme-name change) — the review's finding 1: 754 tests passed
 *  with zero coverage on this seam. */
describe('chart theme flip (echartsCore + useChartTheme)', () => {
  beforeEach(() => {
    // the Pinia shape (openspec fix-web-red-set, design 2): useTheme's
    // first call inside a setup connects the preferences store through the
    // active Pinia; the Host mounts install no plugin, so each test gets its
    // own instance; never a Pinia for every spec file in setup.ts
    setActivePinia(createPinia())
    document.documentElement.removeAttribute('data-theme')
    localStorage.clear()
    vi.mocked(registerTheme).mockClear()
  })
  afterEach(() => {
    document.documentElement.removeAttribute('data-theme')
    document.documentElement.style.removeProperty('--color-text-secondary')
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('useChartTheme registers the themes ON SETUP (not only on flip)', async () => {
    const { useChartTheme } = await import('@/lib/echartsCore')
    const Host = defineComponent({
      setup() {
        const { chartTheme } = useChartTheme()
        return { chartTheme }
      },
      template: '<p data-testid="t">{{ chartTheme }}</p>',
    })
    const w = mount(Host)
    // setup registered the resolved scheme's theme (review fix 2)
    expect(registerTheme).toHaveBeenCalled()
    w.unmount()
  })

  it('the theme name follows the scheme; a flip re-registers and rebinds', async () => {
    const { useChartTheme } = await import('@/lib/echartsCore')
    const theme = useTheme()
    theme.set('light')
    await nextTick()
    vi.mocked(registerTheme).mockClear()

    const Host = defineComponent({
      setup() {
        const { chartTheme } = useChartTheme()
        return { chartTheme }
      },
      template: '<p data-testid="t">{{ chartTheme }}</p>',
    })
    const w = mount(Host)
    expect(w.get('[data-testid="t"]').text()).toBe('tor-light')

    theme.set('dark')
    await nextTick()
    await flushPromises()
    expect(w.get('[data-testid="t"]').text()).toBe('tor-dark')
    // the flip re-registered (fresh resolved values, not stale ones)
    expect(registerTheme).toHaveBeenCalled()
    w.unmount()
  })

  it('chartChrome paints from the RESOLVED vars (never ECharts defaults)', async () => {
    const { chartChrome } = await import('@/lib/echartsCore')
    const chrome = chartChrome('light') as unknown as {
      categoryAxis: { axisLabel: { color: string } }
      tooltip: { textStyle: { color: string } }
    }
    // axis labels never fall back to ECharts' 3.5:1 default #6E7079
    expect(String(chrome.categoryAxis.axisLabel.color)).not.toBe('#6E7079')
    expect(chrome.tooltip.textStyle.color).toBeTruthy()
    // the var seam: a value the active theme resolves flows through to
    // the axis labels (chartVar reads getComputedStyle(documentElement))
    document.documentElement.style.setProperty('--color-text-secondary', '#1a2b3c')
    const chrome2 = chartChrome('light') as unknown as typeof chrome
    expect(String(chrome2.categoryAxis.axisLabel.color)).toBe('#1a2b3c')
  })
})

/**
 * THE FROZEN REGISTRATION SET (improve-dashboards design 3, pin 21):
 * UniversalTransition joins REGISTERED — a chart form switch MORPHS at
 * the update duration — and under reduced motion that duration is 0.
 * Red: it unregistered.
 */
describe('the frozen registration set (improve-dashboards pin 21)', () => {
  it('REGISTERED carries UniversalTransition beside the charts, the components and the canvas renderer', async () => {
    const { REGISTERED } = await import('@/lib/echartsCore')
    const { UniversalTransition } = await import('echarts/features')
    expect(REGISTERED).toContain(UniversalTransition)
    expect(REGISTERED).toHaveLength(12)
    expect(REGISTERED.filter((f) => f === UniversalTransition)).toHaveLength(1)
  })

  it('under reduced motion the chart update duration is 0 (the morph never animates)', async () => {
    const { chartAnim } = await import('@/lib/echartsCore')
    const original = window.matchMedia
    window.matchMedia = ((query: string) => ({
      matches: /prefers-reduced-motion:\s*reduce/.test(query),
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    })) as unknown as typeof window.matchMedia
    try {
      const anim = chartAnim()
      expect(anim.animationDurationUpdate).toBe(0)
      expect(anim.animationDuration).toBe(0)
    } finally {
      window.matchMedia = original
    }
    expect(chartAnim().animationDurationUpdate).toBe(200)
  })
})
