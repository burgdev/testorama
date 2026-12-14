/**
 * breadcrumbsComponent spec (owner: add-ux-overhaul lane A, major #7):
 * the ONE crumb component (components/nav/Breadcrumbs) — segments
 * render as quiet links, the leaf carries aria-current, separators are
 * aria-hidden, the interactive tail (#tail slot, the report's run
 * switcher) renders as a peer with an automatic separator, and the
 * case-metrics page carries its subject as a page title instead of a
 * second stacked crumb.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeState: {
  name: string
  params: Record<string, string>
  query: Record<string, unknown>
  fullPath: string
  meta: Record<string, unknown>
} = {
  name: 'case-metrics',
  params: { project: 'demo', caseId: 'c1' },
  query: {},
  fullPath: '/projects/demo/testcases/c1/metrics',
  meta: {},
}
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

const Breadcrumbs = (await import('@/components/nav/Breadcrumbs.vue')).default
const CaseMetrics = (await import('@/views/CaseMetricsView.vue')).default

const RouterLinkStub = {
  props: ['to'],
  template: '<a :data-to="JSON.stringify(to)"><slot /></a>',
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation((path: string) => {
    // the case NAME fetch (best effort — the panel works without it)
    if (path.includes('/testcases')) return Promise.resolve({ data: [{ id: 'c1', name: 'Login works', fullName: 'suite#Login works' }] })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the ONE crumb component (Breadcrumbs)', () => {
  it('renders link segments + the aria-current leaf with aria-hidden separators', () => {
    const w = mount(Breadcrumbs, {
      props: {
        testid: 'x-breadcrumb',
        segments: [
          { label: 'Projects', to: { name: 'dashboard' }, icon: 'projects', title: 'All projects' },
          { label: 'Project demo', to: { name: 'testruns', params: { project: 'demo' } }, testid: 'x-project' },
          { label: 'Compare' },
        ],
      },
      global: { components: { RouterLink: RouterLinkStub } },
    })
    const nav = w.find('[data-testid="x-breadcrumb"]')
    expect(nav.exists()).toBe(true)
    expect(nav.attributes('aria-label')).toBe('Breadcrumb')
    const links = nav.findAll('a')
    expect(links).toHaveLength(2)
    expect(links[0]!.classes()).toContain('root') // the icon-led root never shrinks
    expect(links[0]!.attributes('title')).toBe('All projects')
    expect(links[0]!.findComponent({ name: 'TorIcon' }).exists()).toBe(true)
    expect(links[1]!.attributes('data-testid')).toBe('x-project')
    expect(JSON.parse(links[1]!.attributes('data-to') ?? '{}')).toMatchObject({ name: 'testruns' })
    const leaf = nav.find('[aria-current="page"]')
    expect(leaf.text()).toBe('Compare')
    const seps = nav.findAll('.bc-sep')
    expect(seps).toHaveLength(2)
    for (const s of seps) expect(s.attributes('aria-hidden')).toBe('true')
    w.unmount()
  })

  it('the interactive tail renders as a peer with an automatic separator before it', () => {
    const w = mount(Breadcrumbs, {
      props: {
        segments: [
          { label: 'Projects', to: { name: 'dashboard' }, icon: 'projects' },
          { label: 'Project demo', to: { name: 'testruns', params: { project: 'demo' } } },
        ],
      },
      slots: { tail: '<button data-testid="tail-switcher">RUN-ABC1234</button>' },
      global: { components: { RouterLink: RouterLinkStub } },
    })
    const tail = w.find('[data-testid="tail-switcher"]')
    expect(tail.exists()).toBe(true)
    // one separator before the tail, after the two link separators
    expect(w.findAll('.bc-sep')).toHaveLength(2)
    expect(tail.element.previousElementSibling?.className).toContain('bc-sep')
    w.unmount()
  })

  it('empty segments render nothing but the nav (no leading separator)', () => {
    const w = mount(Breadcrumbs, { props: { segments: [] }, global: { components: { RouterLink: RouterLinkStub } } })
    expect(w.findAll('.bc-sep')).toHaveLength(0)
    expect(w.find('a').exists()).toBe(false)
    w.unmount()
  })
})

describe('case-metrics — the page title replaces the stacked view crumb', () => {
  it('carries the case NAME as its h1 (the id chip inline, the back link), and NO second breadcrumb nav', async () => {
    // add-ui-page-anatomy task 3.A2 (D13): the head is TorDetailHeader's;
    // the kicker "Case metrics" and the hand .cm-title are retired
    const w = mount(CaseMetrics, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(w.find('nav[aria-label="Breadcrumb"]').exists()).toBe(false)
    const head = w.find('[data-testid="case-metrics-head"]')
    expect(head.exists()).toBe(true)
    expect(head.find('h1.tor-detail-header-title').text()).toBe('Login works')
    expect(head.find('.cm-kicker').exists()).toBe(false)
    // the id chip (TorEntityId's passthrough for a foreign-shaped test id)
    expect(head.find('.tor-detail-header-id').text()).toBe('c1')
    // "‹ Test case": the back link to the case page
    expect(head.find('a.tor-detail-header-verb').text()).toBe('‹Test case')
    w.unmount()
  })

  it('?embed=1 stays chrome-free: no header, no crumb', async () => {
    routeState.query = { embed: '1' }
    const w = mount(CaseMetrics, { attachTo: document.body })
    await flushPromises()
    expect(w.find('.cm-head').exists()).toBe(false)
    expect(w.find('nav[aria-label="Breadcrumb"]').exists()).toBe(false)
    routeState.query = {}
    w.unmount()
  })

  it('the name fetch failing degrades to the id as the title (no sub row)', async () => {
    apiMock.mockImplementation(() => Promise.resolve({ data: [] }))
    const w = mount(CaseMetrics, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="case-metrics-head"] h1.tor-detail-header-title').text()).toBe('c1')
    expect(w.find('.cm-sub').exists()).toBe(false)
    w.unmount()
  })
})
