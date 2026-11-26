/**
 * fix-icon-consistency task 8 (B1): the dropdown caret's open rotation
 * must live on a REAL box. chevron-down is an Allure icon, so TorIcon
 * renders a `.tor-icon-allure` island root that is `display: contents`;
 * a class that falls through onto it generates no box, so
 * `transform: rotate(180deg)` and its transition do nothing. The
 * element carrying `.open` must therefore be a wrapper, never the icon
 * root.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  return {
    VChart: defineComponent({ setup: () => () => h('div') }),
    REGISTERED: [],
    CHART_TEXT_STYLE: {},
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: {}, MOTION: {}, chartAnim: () => ({}), SERIES_EMPHASIS: {},
  }
})
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'p1' }, query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
const CasesView = (await import('@/views/CasesView.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation((url: string) => {
    if (String(url).includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
    return Promise.resolve({ data: [], page: { total: 0 } })
  })
  Element.prototype.scrollTo = () => {}
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

function expectRealBox(el: Element | null, open: boolean) {
  expect(el, 'the caret element exists').not.toBeNull()
  expect(el!.classList.contains('open'), `open class ${open ? 'present' : 'absent'}`).toBe(open)
  expect(el!.classList.contains('tor-icon-allure'), 'the .open carrier is not the display:contents icon root').toBe(false)
  expect(getComputedStyle(el!).display, 'the .open carrier generates a box').not.toBe('contents')
  expect(el!.querySelector('svg, .tor-icon-allure, [class*="tor-icon"]'), 'the chevron lives inside the box').not.toBeNull()
}

describe('the caret rotation box (B1)', () => {
  it('the report tree menu caret: closed and open', async () => {
    const w = mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1' }, attachTo: document.body })
    await flushPromises()
    const btn = w.find('[data-testid="tree-group-by"]')
    expectRealBox(btn.find('.tree-menu-caret').element, false)
    await btn.trigger('click')
    await flushPromises()
    expectRealBox(btn.find('.tree-menu-caret').element, true)
    w.unmount()
  })

  it('the cases grouping caret: closed and open', async () => {
    const w = mount(CasesView, { attachTo: document.body })
    await flushPromises()
    const btn = w.find('[data-testid="cases-grouping"]')
    expectRealBox(btn.find('.groupsel-caret').element, false)
    await btn.trigger('click')
    await flushPromises()
    expectRealBox(btn.find('.groupsel-caret').element, true)
    w.unmount()
  })
})
