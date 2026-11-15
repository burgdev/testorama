/**
 * spaceSelector spec (add-spaces-first-class, the owner ruling:
 * "Above dashboards (on the left menu) I want to select my space (if
 * more than one). Per default there is one default space (not needed
 * to show this selector, but still in the url)."): the rail's space
 * selector over the App shell.
 *
 *   1. the selector renders ABOVE the Dashboards group, exactly when
 *      the visibility-scoped projects listing spans more than one
 *      space (a real space or the reserved "general" segment each
 *      count as one)
 *   2. one space: NO selector (the space still rides every URL — the
 *      routing law lives in spaceRouting.spec.ts)
 *   3. the CURRENT space is selected — the route's own segment
 *   4. switching navigates to the NEW space's landing page (the
 *      `space` route)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

/** the mutable route the App reads (the shellNavOverhaul pattern) */
const routeState: {
  name: string
  params: Record<string, string>
  query: Record<string, unknown>
  fullPath: string
  meta: Record<string, unknown>
} = {
  name: 'testruns',
  params: { spaceId: 'sp1', project: 'demo' },
  query: {},
  fullPath: '/spaces/sp1/projects/demo/testruns',
  meta: {},
}
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    resolve: (r: { name?: string; query?: Record<string, string> }) => ({
      href: `/${r.name ?? ''}${r.query ? `?${new URLSearchParams(r.query).toString()}` : ''}`,
    }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default

const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : \'\'"><slot /></a>',
}

/** the projects listing (per case); spaceId '' = ungrouped */
let projectRows: Array<{ id: string; name: string; createdAt: number; testruns: number; spaceId?: string; spaceName?: string }> = []

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  sessionStorage.clear()
  pushMock.mockReset()
  routeState.name = 'testruns'
  routeState.params = { spaceId: 'sp1', project: 'demo' }
  routeState.fullPath = '/spaces/sp1/projects/demo/testruns'
  projectRows = [
    { id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3, spaceId: 'sp1', spaceName: 'Platform' },
    { id: 'pay', name: 'Payments', createdAt: 1, testruns: 1, spaceId: 'sp2', spaceName: 'Payments' },
  ]
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects') && !path.includes('/test')) return Promise.resolve({ data: projectRows })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges') return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountApp() {
  const w = mount(App, { attachTo: document.body, global: { components: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  await flushPromises()
  return w
}

describe('the space selector (above Dashboards)', () => {
  it('renders when the listing spans more than one space, ABOVE the Dashboards group', async () => {
    const w = await mountApp()
    const selector = w.find('[data-testid="space-selector"]')
    expect(selector.exists()).toBe(true)
    const rail = w.find('nav.sidenav')
    const selectorPos = rail.element.innerHTML.indexOf('space-selector')
    const mainPos = rail.element.innerHTML.indexOf('nav-main')
    expect(mainPos).toBeGreaterThan(-1)
    expect(selectorPos).toBeGreaterThan(-1)
    expect(selectorPos).toBeLessThan(mainPos)
    w.unmount()
  })

  it('no selector when the user has ONE space', async () => {
    projectRows = [
      { id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3, spaceId: 'sp1', spaceName: 'Platform' },
      { id: 'solo', name: 'Solo', createdAt: 1, testruns: 0, spaceId: 'sp1', spaceName: 'Platform' },
    ]
    const w = await mountApp()
    expect(w.find('[data-testid="space-selector"]').exists()).toBe(false)
    w.unmount()
  })

  it('ungrouped projects count as the general space (a space + general = two)', async () => {
    projectRows = [
      { id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3, spaceId: 'sp1', spaceName: 'Platform' },
      { id: 'solo', name: 'Solo', createdAt: 1, testruns: 0, spaceId: '', spaceName: '' },
    ]
    const w = await mountApp()
    expect(w.find('[data-testid="space-selector"]').exists()).toBe(true)
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'space-switcher')
    expect(sel).toBeTruthy()
    // general is an option, labeled like a space
    expect((sel!.props('options') as Array<{ value: string; label: string }>).map((o) => `${o.value}:${o.label}`)).toEqual([
      'sp1:Platform',
      'general:General',
    ])
    w.unmount()
  })

  it('the CURRENT space (the route segment) is selected', async () => {
    const w = await mountApp()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'space-switcher')
    expect(sel).toBeTruthy()
    expect(sel!.props('value')).toBe('sp1')
    w.unmount()
  })

  it("a SLUG-form space landing URL (the server's canonical) still highlights the space", async () => {
    // fix-space-slug audit finding: currentSpace compared the raw
    // segment to option VALUES (ids) — the slug landing selected
    // nothing; the segment must resolve through the listing first
    routeState.name = 'space'
    routeState.params = { spaceId: 'platform' } // Slugify('Platform')
    routeState.fullPath = '/spaces/platform'
    const w = await mountApp()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'space-switcher')
    expect(sel).toBeTruthy()
    expect(sel!.props('value')).toBe('sp1')
    w.unmount()
  })

  it('switching navigates to the new space landing (the space route)', async () => {
    const w = await mountApp()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'space-switcher')
    expect(sel).toBeTruthy()
    ;(sel!.vm as unknown as { $emit: (e: string, v: unknown) => void }).$emit('update:value', 'sp2')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith({ name: 'space', params: { spaceId: 'sp2' } })
    w.unmount()
  })
})
