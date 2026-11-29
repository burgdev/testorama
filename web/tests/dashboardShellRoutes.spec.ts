/**
 * DashboardsShell + the nested routes (add-dashboard-refactoring §2.1,
 * slice B): the IA contract against the REAL route table (memory
 * history, the same routes array the app installs):
 *
 *   /projects/:project/dashboards        '' child, name 'dashboards' —
 *                                        resolves the landing board and
 *                                        replace()s to :id; no boards →
 *                                        the template-picker empty state
 *   /projects/:project/dashboards/:id    name 'board' (UNCHANGED — every
 *                                        existing board link keeps working)
 *   /projects/:project/dashboards/:id/edit   name 'board-edit' (edit is
 *                                        a ROUTE: shareable, Back exits,
 *                                        the leave guard owns drafts)
 *   /projects/:project/dashboards/manage    name 'dashboards-manage'
 *
 * Plus the shell laws: the tab strip stays mounted across board
 * switches, and leaving board-edit with an UNSAVED draft raises the
 * inline confirm bar (never window.confirm) and blocks the navigation.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// real vue-router (createRouter/createMemoryHistory pass through; the
// shell's useRoute/useRouter read the actual instance)
import { defineComponent, nextTick } from 'vue'
const { routes } = await import('@/router/routes')
// WARM the lazy route components up front: the first navigation to a
// child awaits its dynamic import (real module transform, not a
// microtask) — a flush-only boot would assert before it settles
await Promise.all([
  import('@/views/DashboardsShell.vue'),
  import('@/views/DashboardsLanding.vue'),
  import('@/views/DashboardBoardView.vue'),
  import('@/views/DashboardsManage.vue'),
])
import type { Dashboard, Widget } from '@/api/types'

const W: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
]
function board(id: string, scope: 'project' | 'personal', position: number, name = id): Dashboard {
  return { id, name, scope, position, doc: { version: 1, name, widgets: W }, createdAt: 1, updatedAt: 1 }
}
const BOARDS = [board('p1', 'project', 0, 'Health'), board('p2', 'project', 1, 'Mobile'), board('me1', 'personal', 0, 'Nightly')]

function world(opts: { boards?: Dashboard[]; projectDefault?: string } = {}) {
  apiMock.mockImplementation((p: string, o?: { method?: string }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
    if (p.endsWith('/settings'))
      return Promise.resolve({ data: opts.projectDefault ? [{ key: 'default_dashboard', value: opts.projectDefault }] : [] })
    if (p.endsWith('/dashboards') && o?.method !== 'DELETE') return Promise.resolve({ data: opts.boards ?? BOARDS })
    if (p.includes('/dashboards/')) return Promise.resolve({ data: (opts.boards ?? BOARDS)[0] })
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function boot(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  // mount a ROOT router-view harness (the App.vue pattern): depth 0
  // renders the shell record, the shell's nested router-view renders
  // the child — mounting the shell directly would render ITSELF (depth 0).
  // PINIA IS INSTALLED AS A PLUGIN (not just setActivePinia): without the
  // provide/inject path the components' useStore() falls back to the
  // module-level active pinia and the mounted tree can diverge from the
  // test's handle
  const harness = defineComponent({ template: '<router-view />' })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await nextTick()
  await flushPromises()
  // settle the transition swap (out-in drives on requestAnimationFrame,
  // a macrotask flushPromises never reaches) and the strip's re-render
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
  return { router, w }
}

describe('the nested dashboards routes (§2.1)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 72):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected 'dashboards' to be 'board' // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails("'' (name 'dashboards') resolves the DEFAULT board and replace()s to it", async () => {
    world({ projectDefault: 'p2' })
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards')
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params).toMatchObject({ project: 'demo', dashboardId: 'p2' })
    // the strip rendered with the default leading and SELECTED
    const tabs = w.findAll('[role="tab"]')
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(tabs[0].text()).toContain('Mobile')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 73):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected { spaceId: 'general', project: 'demo' } to match object { dashboardId: 'me1' }, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails("a FRESH landing ignores nothing: no session mirror → defaultId; with the session mirror → restored", async () => {
    world({ projectDefault: 'p1' })
    sessionStorage.setItem('testorama.dash.demo.last', 'me1')
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'me1' })
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 74):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a project with NO boards: the landing STAYS and renders the template picker', async () => {
    world({ boards: [] })
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards')
    expect(router.currentRoute.value.name).toBe('dashboards')
    expect(w.find('[data-testid="dashboard-template-picker"]').exists()).toBe(true)
    expect(w.text()).toContain('No dashboards yet')
    w.unmount()
  })

  it('the manage route resolves by NAME (static segment beats :dashboardId)', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/manage')
    expect(router.currentRoute.value.name).toBe('dashboards-manage')
    expect(w.text()).toContain('Project boards are shared')
    w.unmount()
  })

  it('resolve({name}) keeps the nav contract: dashboards, board, board-edit, dashboards-manage', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    for (const name of ['dashboards', 'board', 'board-edit', 'dashboards-manage']) {
      const target = router.resolve({ name, params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' } })
      expect(target.href).not.toBe('')
      await router.push(target.href)
      expect(router.currentRoute.value.name).toBe(name)
      expect(router.currentRoute.value.name).not.toBe('not-found')
    }
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 75):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('board-edit is a ROUTE: the same board under /edit mounts the builder (a PERSONAL board needs no gate)', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    expect(router.currentRoute.value.name).toBe('board-edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    w.unmount()
  })

  it('direct /edit on a PROJECT board without maintain rights lands on the VIEW (the route gate, not just the button)', async () => {
    // this spec's pinia carries no auth profile → canMaintain is false;
    // the URL-visited edit must never mount the builder on someone
    // else's project board (the fork needs explicit Edit-a-copy intent)
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/p1/edit')
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'p1' })
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(false)
    // the view offers the honest door: Edit a copy
    expect(w.find('[data-testid="dashboard-edit"]').text()).toContain('Edit a copy')
    w.unmount()
  })

  it('a maintainer keeps direct /edit on a project board', async () => {
    world({})
    // establish the app (and its pinia) first, patch the maintainer,
    // THEN enter the edit route by URL
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/p2')
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: false }],
      } as never,
    })
    await router.push('/spaces/general/projects/demo/dashboards/p1/edit')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 40))
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    w.unmount()
  })

  it('the tab strip STAYS MOUNTED across board switches (no remount flash)', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/p1')
    const strip = w.find('[data-testid="dashboard-tabs"]')
    expect(strip.exists()).toBe(true)
    await router.push('/spaces/general/projects/demo/dashboards/p2')
    await flushPromises()
    await flushPromises()
    // SAME element instance (attached through both navigations)
    expect(w.find('[data-testid="dashboard-tabs"]').element).toBe(strip.element)
    expect(w.findAll('[role="tab"]')[1].attributes('aria-selected')).toBe('true')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 76):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('leaving board-edit with an UNSAVED draft raises the inline confirm bar and BLOCKS', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    // dirty the draft: add a widget through the palette popover (a real mutation)
    await w.find('[data-testid="add-widget"]').trigger('click')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement).click()
    await flushPromises()
    // try to leave: the guard blocks, the INLINE bar appears (never a modal)
    await router.push('/spaces/general/projects/demo/dashboards/p2')
    await flushPromises()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit') // blocked
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    // Discard leaves to the original target
    await w.find('[data-testid="unsaved-discard"]').trigger('click')
    await flushPromises()
    await flushPromises()
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'p2' })
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 77):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Keep editing stays; Save-and-leave saves the doc and follows the original target', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    await w.find('[data-testid="add-widget"]').trigger('click')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement).click()
    await flushPromises()
    await router.push('/spaces/general/projects/demo/dashboards/p2')
    await flushPromises()
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    await w.find('[data-testid="unsaved-keep"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit') // still here
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    // leave again, this time saving
    await router.push('/spaces/general/projects/demo/dashboards/p2')
    await flushPromises()
    await w.find('[data-testid="unsaved-save"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p.includes('/dashboards/me1') && (o as { method?: string })?.method === 'PUT')
    expect(put).toBeTruthy()
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'p2' })
    w.unmount()
  })

  it('a CLEAN draft leaves board-edit with no confirm bar', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    await router.push('/spaces/general/projects/demo/dashboards/p2')
    await flushPromises()
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'p2' })
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    w.unmount()
  })

  it('the session last-viewed mirror is written while browsing boards; the cross-session localStorage mirror is REMOVED (user ruling 1, add-ux-overhaul)', async () => {
    world({})
    // an older build left the legacy cross-session key behind
    localStorage.setItem('testorama.lastDashboard.demo', 'legacy')
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/p1')
    await router.push('/spaces/general/projects/demo/dashboards/me1')
    await flushPromises()
    expect(sessionStorage.getItem('testorama.dash.demo.last')).toBe('me1')
    // "Go to default view": the localStorage mirror is never written
    // again — and the stale legacy copy is cleaned up on the spot
    expect(localStorage.getItem('testorama.lastDashboard.demo')).toBeNull()
    w.unmount()
  })
})
