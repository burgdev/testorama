/**
 * virtualProjectsSpaceBinding spec (openspec add-space-scope, the
 * owner ruling 2026-11-09, verbatim: "We dont need space wide runs and
 * dashboards, but virtual projects are space bound"):
 *
 *   1. the DERIVATION rule (web/src/lib/vpSpace.ts): the wire carries
 *      no space field on a virtual project yet, so the space is derived
 *      from the members honestly (all one space = that space; several
 *      or space+ungrouped = Mixed; no space evidence = No space; an
 *      unknown member id contributes NOTHING)
 *   2. the member picker (VirtualProjectsSection): space FIRST, then
 *      members constrained to exactly that space's real projects, so a
 *      cross-space virtual project cannot be assembled in the UI
 *   3. the write stays wire-honest: create posts name/members/
 *      predicate/position only (no invented space field)
 *   4. the overview (DashboardView): virtual projects carry the
 *      (view) marker + the derived space; without admin reach the
 *      space is simply absent (no fake data); the list view subline
 *      carries the binding + the honest member count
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

const { routerMock } = vi.hoisted(() => ({ routerMock: { replace: vi.fn(), push: vi.fn() } }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {} }),
  useRouter: () => routerMock,
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const { deriveVpSpace, vpSpaceLabel } = await import('@/lib/vpSpace')
const VirtualProjectsSection = (await import('@/components/settings/VirtualProjectsSection.vue')).default
const DashboardView = (await import('@/views/DashboardView.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  localStorage.removeItem('tor-projects-view')
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

// ── 1. the derivation rule (pure) ────────────────────────────────────

describe('deriveVpSpace (members -> space, honest)', () => {
  const index = new Map([
    ['pay-api', { spaceId: 'sp1', spaceName: 'Payments' }],
    ['pay-web', { spaceId: 'sp1', spaceName: 'Payments' }],
    ['shop-api', { spaceId: 'sp2', spaceName: 'Shop' }],
    ['lone', { spaceId: '', spaceName: '' }],
  ])

  it('all members in one space -> that space', () => {
    expect(deriveVpSpace(['pay-api', 'pay-web'], index)).toEqual({ kind: 'space', spaceId: 'sp1', spaceName: 'Payments' })
  })

  it('members across several spaces -> mixed (the grandfathered shape)', () => {
    expect(deriveVpSpace(['pay-api', 'shop-api'], index)).toEqual({ kind: 'mixed' })
  })

  it('a known ungrouped member breaks the binding exactly like a second space', () => {
    expect(deriveVpSpace(['pay-api', 'lone'], index)).toEqual({ kind: 'mixed' })
  })

  it('every known member ungrouped -> none', () => {
    expect(deriveVpSpace(['lone'], index)).toEqual({ kind: 'none' })
  })

  it('unknown member ids contribute nothing (no evidence either way)', () => {
    expect(deriveVpSpace(['deleted-project'], index)).toEqual({ kind: 'none' })
    // unknown + one spaced member: the space still derives
    expect(deriveVpSpace(['deleted-project', 'pay-api'], index)).toEqual({ kind: 'space', spaceId: 'sp1', spaceName: 'Payments' })
  })

  it('the label vocabulary: space name / Mixed / No space', () => {
    expect(vpSpaceLabel({ kind: 'space', spaceId: 'sp1', spaceName: 'Payments' })).toBe('Payments')
    expect(vpSpaceLabel({ kind: 'mixed' })).toBe('Mixed')
    expect(vpSpaceLabel({ kind: 'none' })).toBe('No space')
  })
})

// ── 2 + 3. the space-first member picker (admin section) ─────────────

/** the world: two spaces (Payments: pay-api, pay-web; Shop: shop-api),
 *  one ungrouped project, one EXISTING virtual project per shape */
const projectsListing = {
  data: [
    { id: 'pay-api', name: 'pay-api', createdAt: 1, testruns: 3, spaceId: 'sp1', spaceName: 'Payments' },
    { id: 'pay-web', name: 'pay-web', createdAt: 2, testruns: 1, spaceId: 'sp1', spaceName: 'Payments' },
    { id: 'shop-api', name: 'shop-api', createdAt: 3, testruns: 0, spaceId: 'sp2', spaceName: 'Shop' },
    { id: 'lone', name: 'lone', createdAt: 4, testruns: 0, spaceId: '', spaceName: '' },
    // a virtual project rides the listing too (kind only + count)
    { id: 'vp_clean', name: 'All payments', createdAt: 5, testruns: 4, kind: 'virtual', members: 2, position: 0 },
  ],
}

const vpRows = {
  data: [
    { id: 'vp_clean', name: 'All payments', predicate: '', position: 0, members: ['pay-api', 'pay-web'], createdAt: 1, updatedAt: 1 },
    { id: 'vp_mixed', name: 'Cross space', predicate: '', position: 1, members: ['pay-api', 'shop-api'], createdAt: 2, updatedAt: 2 },
    { id: 'vp_loose', name: 'Loose', predicate: 'verdict != passed', position: 2, members: ['lone'], createdAt: 3, updatedAt: 3 },
  ],
}

const spaceRows = {
  data: [
    { id: 'sp1', name: 'Payments', description: '', position: 0, createdAt: 1, project_count: 2 },
    { id: 'sp2', name: 'Shop', description: '', position: 1, createdAt: 1, project_count: 1 },
  ],
}

function stubSectionApi(opts: { vps?: unknown } = {}) {
  apiMock.mockImplementation((path: string) => {
    if (path.includes('/admin/virtual-projects')) return Promise.resolve(opts.vps ?? vpRows)
    if (path.includes('/admin/spaces')) return Promise.resolve(spaceRows)
    if (path === '/api/v1/projects') return Promise.resolve(projectsListing)
    return Promise.resolve({ data: [] })
  })
}

/** the editor's two selects in template order: [space, members] */
function editorSelects(w: ReturnType<typeof mount>) {
  const all = w.findAllComponents(NSelect)
  expect(all.length).toBeGreaterThanOrEqual(2)
  return { space: all[0]!, members: all[1]! }
}

describe('VirtualProjectsSection: the space-first member picker', () => {
  it('lists the virtual projects with their derived space chips', async () => {
    stubSectionApi()
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="vp-space-vp_clean"]').text()).toBe('Payments')
    expect(w.find('[data-testid="vp-space-vp_mixed"]').text()).toBe('Mixed')
    expect(w.find('[data-testid="vp-space-vp_loose"]').text()).toBe('No space')
    w.unmount()
  })

  it('waits for the space before offering members; a space gates the picker', async () => {
    stubSectionApi({ vps: { data: [] } })
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-new"]').trigger('click')
    const { space, members } = editorSelects(w)
    // no space picked yet: the member picker is disabled and offers nothing
    expect(members.props('disabled')).toBe(true)
    expect(members.props('options')).toEqual([])
    // pick the space: the options are EXACTLY that space's real projects
    space.vm.$emit('update:value', 'sp1')
    await flushPromises()
    expect(members.props('disabled')).toBe(false)
    expect((members.props('options') as { value: string }[]).map((o) => o.value)).toEqual(['pay-api', 'pay-web'])
    w.unmount()
  })

  it('cross-space selection is impossible: no other space, no ungrouped, no virtual is ever an option', async () => {
    stubSectionApi({ vps: { data: [] } })
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-new"]').trigger('click')
    const { space } = editorSelects(w)
    space.vm.$emit('update:value', 'sp2')
    await flushPromises()
    const members = w.findAllComponents(NSelect)[1]!
    const values = (members.props('options') as { value: string }[]).map((o) => o.value)
    expect(values).toEqual(['shop-api']) // not pay-api, not lone, not vp_clean
    w.unmount()
  })

  it('switching the space prunes members the new space cannot hold', async () => {
    stubSectionApi({ vps: { data: [] } })
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-new"]').trigger('click')
    let { space } = editorSelects(w)
    space.vm.$emit('update:value', 'sp1')
    await flushPromises()
    let members = w.findAllComponents(NSelect)[1]!
    members.vm.$emit('update:value', ['pay-api', 'pay-web'])
    await flushPromises()
    // switch to Shop: the pay members cannot ride along
    space = w.findAllComponents(NSelect)[0]!
    space.vm.$emit('update:value', 'sp2')
    await flushPromises()
    members = w.findAllComponents(NSelect)[1]!
    expect(members.props('value')).toEqual([])
    w.unmount()
  })

  it('create posts the constrained members and NO invented space field', async () => {
    stubSectionApi({ vps: { data: [] } })
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-new"]').trigger('click')
    const { space } = editorSelects(w)
    space.vm.$emit('update:value', 'sp1')
    await flushPromises()
    const members = w.findAllComponents(NSelect)[1]!
    members.vm.$emit('update:value', ['pay-api', 'pay-web'])
    await w.find('[data-testid="vp-form-name"]').setValue('Payments view')
    await w.find('[data-testid="vp-form-predicate"]').setValue('verdict != passed')
    await w.find('[data-testid="vp-form"]').trigger('submit')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => c[1]?.method === 'POST' && String(c[0]).includes('/admin/virtual-projects'))
    expect(call).toBeTruthy()
    expect(call![1].body).toEqual({
      name: 'Payments view',
      members: ['pay-api', 'pay-web'],
      predicate: 'verdict != passed',
      position: 0,
    })
    w.unmount()
  })

  it('client-side honesty: no space or no member refuses the save before any write', async () => {
    stubSectionApi({ vps: { data: [] } })
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-new"]').trigger('click')
    await w.find('[data-testid="vp-form-name"]').setValue('X')
    await w.find('[data-testid="vp-form"]').trigger('submit')
    await flushPromises()
    expect(w.find('[data-testid="vp-form-error"]').text()).toContain('Pick the space first')
    expect(apiMock.mock.calls.some((c) => c[1]?.method === 'POST')).toBe(false)
    w.unmount()
  })

  it('editing a MIXED virtual project starts with no space and names the members that fall outside', async () => {
    stubSectionApi()
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-edit-vp_mixed"]').trigger('click')
    const { space } = editorSelects(w)
    // mixed: no space preselected (the admin re-picks under the ruling)
    expect(space.props('value')).toBe(null)
    // pick Payments: shop-api is outside and named honestly
    space.vm.$emit('update:value', 'sp1')
    await flushPromises()
    const outside = w.find('[data-testid="vp-outside"]')
    expect(outside.exists()).toBe(true)
    expect(outside.text()).toContain('shop-api')
    w.unmount()
  })

  it('editing a ONE-space virtual project preselects that space and its members', async () => {
    stubSectionApi()
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-edit-vp_clean"]').trigger('click')
    const { space, members } = editorSelects(w)
    expect(space.props('value')).toBe('sp1')
    expect(members.props('value')).toEqual(['pay-api', 'pay-web'])
    w.unmount()
  })

  it('delete confirms inline then DELETEs', async () => {
    stubSectionApi()
    const w = mount(VirtualProjectsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="vp-delete-vp_clean"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="vp-confirm-verb-vp_clean"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => c[1]?.method === 'DELETE' && String(c[0]).includes('vp_clean'))
    expect(call).toBeTruthy()
    w.unmount()
  })
})

// ── 4. the projects overview shows the binding ───────────────────────

function stubOverviewApi(opts: { adminVps?: unknown; reject?: boolean } = {}) {
  const projects = {
    data: [
      ...projectsListing.data.filter((p) => !('kind' in p)),
      { id: 'vp_all', name: 'All payments', createdAt: 6, testruns: 4, kind: 'virtual', members: 2, position: 0 },
    ],
  }
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/projects') return Promise.resolve(projects)
    if (path.includes('/admin/virtual-projects')) {
      if (opts.reject) return Promise.reject(Object.assign(new Error('forbidden'), { status: 403 }))
      return Promise.resolve(opts.adminVps ?? { data: [{ id: 'vp_all', name: 'All payments', position: 0, members: ['pay-api', 'pay-web'], createdAt: 1, updatedAt: 1 }] })
    }
    if (path.includes('/testruns')) return Promise.resolve({ data: [] })
    return Promise.reject(new Error(`unmocked ${path}`))
  })
}

async function mountOverview() {
  const w = mount(DashboardView, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

describe('DashboardView: virtual projects carry the (view) marker + derived space', () => {
  it('cards: the marker stays and the derived space shows beside the name', async () => {
    stubOverviewApi()
    const w = await mountOverview()
    expect(w.find('[data-testid="project-card-viewmark"]').text()).toBe('(view)')
    expect(w.find('[data-testid="project-card-space"]').text()).toBe('Payments')
    w.unmount()
  })

  it('cards: mixed members show the Mixed chip', async () => {
    stubOverviewApi({ adminVps: { data: [{ id: 'vp_all', name: 'All payments', position: 0, members: ['pay-api', 'shop-api'], createdAt: 1, updatedAt: 1 }] } })
    const w = await mountOverview()
    expect(w.find('[data-testid="project-card-space"]').text()).toBe('Mixed')
    w.unmount()
  })

  it('cards: without admin reach the space is ABSENT (no fake data), the marker stays', async () => {
    stubOverviewApi({ reject: true })
    const w = await mountOverview()
    expect(w.find('[data-testid="project-card-viewmark"]').exists()).toBe(true)
    expect(w.find('[data-testid="project-card-space"]').exists()).toBe(false)
    w.unmount()
  })

  it('list rows: the subline carries the binding and the honest member count', async () => {
    stubOverviewApi()
    localStorage.setItem('tor-projects-view', 'list')
    const w = await mountOverview()
    expect(w.find('[data-testid="project-list-viewmark"]').text()).toBe('(view)')
    expect(w.find('[data-testid="project-list-space"]').text()).toBe('Space: Payments · 2 members')
    w.unmount()
  })
})
