/**
 * Spaces spec (add-spaces): the Space-plane settings section (CRUD +
 * project membership over the admin API) and the project picker's
 * grouping — space buckets first (server order), ungrouped LAST; a
 * spaceless install keeps the flat list.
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

const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { spaceId: 'general', project: 'pay-api' }, query: {}, name: 'testruns', meta: {}, fullPath: '/spaces/general/projects/pay-api/testruns' }),
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SpacesSection = (await import('@/components/settings/SpacesSection.vue')).default
const App = (await import('@/App.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function stubApi(routes: Record<string, unknown>) {
  apiMock.mockImplementation((path: string) => {
    for (const [k, v] of Object.entries(routes)) {
      if (path.includes(k)) return Promise.resolve(v)
    }
    return Promise.resolve({ data: [] })
  })
}

// THE WIRE (fix-space-management): list rows carry COUNTS only;
// members live on the detail rows. The old mock smuggled members into
// the list rows and hid the exact payload gap the owner reported.
const spaceList = {
  data: [
    { id: 'sp1', name: 'Payments', description: '', position: 0, createdAt: 1, project_count: 2 },
    { id: 'sp2', name: 'Shop', description: '', position: 1, createdAt: 1, project_count: 0 },
  ],
}
const spaceDetail = (id: string, name: string, members: { project_id: string; name: string }[], count: number) => ({
  data: { id, name, description: '', position: 0, createdAt: 1, project_count: count, members, roles: [] },
})
const spacesWire = {
  '/api/v1/admin/spaces': spaceList,
  '/api/v1/admin/spaces/sp1': spaceDetail('sp1', 'Payments', [
    { project_id: 'pay-api', name: 'pay-api' },
    { project_id: 'pay-web', name: 'pay-web' },
  ], 2),
  '/api/v1/admin/spaces/sp2': spaceDetail('sp2', 'Shop', [], 0),
}
// detail routes FIRST: stubApi matches by substring in order, and
// '/admin/spaces' would swallow every detail read
const spaceRoutes = { '/admin/spaces/sp1': spacesWire['/api/v1/admin/spaces/sp1'], '/admin/spaces/sp2': spacesWire['/api/v1/admin/spaces/sp2'], '/admin/spaces': spaceList }

describe('SpacesSection — the space-plane admin surface', () => {
  it('renders the spaces with member names inline and counts', async () => {
    stubApi(spaceRoutes)
    const w = mount(SpacesSection, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('Payments')
    expect(w.text()).toContain('2 projects')
    expect(w.text()).toContain('pay-api') // the member NAME, inline
    expect(w.find('[data-testid="space-ungroup-pay-api"]').exists()).toBe(true)
    expect(w.text()).toContain('No member projects') // sp2's honest empty hint
    w.unmount()
  })

  it('renders the empty state when no spaces exist', async () => {
    stubApi({ '/admin/spaces': { data: [] } })
    const w = mount(SpacesSection, { attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="spaces-empty"]').exists()).toBe(true)
    w.unmount()
  })

  it('creates a space through the admin API', async () => {
    stubApi({ '/admin/spaces': { data: [] } })
    const w = mount(SpacesSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="space-new-name"]').setValue('Platform')
    await w.find('[data-testid="space-create"]').trigger('submit')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => c[1]?.method === 'POST' && String(c[0]).endsWith('/admin/spaces'))
    expect(call).toBeTruthy()
    expect(call![1].body).toMatchObject({ name: 'Platform' })
    w.unmount()
  })

  it('renames through PUT and deletes through DELETE', async () => {
    stubApi(spaceRoutes)
    const w = mount(SpacesSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="space-rename"]').trigger('click')
    await w.find('input[aria-label="Rename Payments"]').setValue('Payments Two')
    await w.find('[data-testid="space-rename-save"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => c[1]?.method === 'PUT' && String(c[0]).includes('/admin/spaces/sp1'))).toBe(true)
    await w.find('[data-testid="space-delete-sp2"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="space-confirm-verb-sp2"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => c[1]?.method === 'DELETE' && String(c[0]).includes('/admin/spaces/sp2'))).toBe(true)
    w.unmount()
  })

  it('ungroups a member through the membership DELETE (confirm first: the house strip)', async () => {
    stubApi(spaceRoutes)
    const w = mount(SpacesSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="space-ungroup-pay-api"]').trigger('click')
    await flushPromises()
    // the strip gates the destructive call
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'DELETE' && String(c[0]).includes('/admin/spaces/sp1/projects/pay-api'),
    )).toBe(false)
    await w.find('[data-testid="space-ungroup-confirm-verb-pay-api"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'DELETE' && String(c[0]).includes('/admin/spaces/sp1/projects/pay-api'),
    )).toBe(true)
    w.unmount()
  })
})

describe('the project picker groups by space (ungrouped last)', () => {
  const projectsWithSpaces = {
    data: [
      { id: 'pay-api', name: 'pay-api', createdAt: 1, testruns: 1, spaceId: 'sp1', spaceName: 'Payments' },
      { id: 'pay-web', name: 'pay-web', createdAt: 1, testruns: 1, spaceId: 'sp1', spaceName: 'Payments' },
      { id: 'shop', name: 'shop', createdAt: 1, testruns: 1, spaceId: 'sp2', spaceName: 'Shop' },
      { id: 'root-a', name: 'root-a', createdAt: 1, testruns: 0 },
    ],
  }

  it('builds space groups with the ungrouped bucket last', async () => {
    stubApi({
      '/api/v1/projects': projectsWithSpaces,
      'label-kinds': { data: [] },
    })
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    // the SPACE selector (add-spaces-first-class) may render its own
    // NSelect first in the DOM — target the project switcher by its
    // testid, not by component order
    const sel = w
      .findAllComponents(NSelect)
      .find((c) => c.element.closest('[data-testid="project-switcher"]') !== null)
    expect(sel).toBeTruthy()
    if (!sel) throw new Error('the project switcher select was not found')
    const options = sel.props('options') as Array<{ type?: string; label?: string; key?: string }>
    const groups = options.filter((o) => o.type === 'group') as Array<{
      type: 'group'; label: string; key: string; children: { label: string; value: string }[]
    }>
    expect(groups.map((g) => g.label)).toEqual(['Payments', 'Shop', 'Ungrouped'])
    expect(groups[2].children).toHaveLength(1)
    w.unmount()
  })

  it('keeps the flat list when no project is grouped', async () => {
    stubApi({
      '/api/v1/projects': {
        data: [
          { id: 'alpha', name: 'alpha', createdAt: 1, testruns: 1 },
          { id: 'beta', name: 'beta', createdAt: 1, testruns: 1 },
        ],
      },
      'label-kinds': { data: [] },
    })
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    const sel = w.findComponent(NSelect)
    const options = sel.props('options') as Array<{ type?: string; label: string; value: string }>
    expect(options.some((o) => o.type === 'group')).toBe(false)
    expect(options.map((o) => o.value)).toEqual(['alpha', 'beta'])
    w.unmount()
  })
})
