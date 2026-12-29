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
 *
 * THE MOUNT (openspec fix-web-red-set task 5; the quarantine rows 72 to
 * 77): two causes. (1) The dashboards store's load() awaits the prefs
 * engine, which parks every waiter while the auth store sits at its
 * cold-boot 'loading': the mount settles a PRINCIPAL (a key without
 * maintain reach) first, so the store settles and canMaintain is false
 * unless a test patches a maintainer. (2) The layer stack's ROUTER
 * BINDING (composables/useLayerRouter.ts, installLayers) lives in
 * main.ts since S6b, so a bare <router-view> harness carries no guard
 * and a router.push never raised the ask: the leave-bar tests raise it
 * the way the binding does, through the stack's own askTopDirtyLayer()
 * (ui/layers.ts), and the traversal block itself stays the binding's
 * spec (tests/ui/useLayerRouter.spec.ts).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useProjectsStore } from '@/stores/projects'
import { askTopDirtyLayer, topDirtyLayer } from '@/components/ui/layers'
import { toastsOf, waitForFact } from './helpers/stableFact'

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
  import('@/components/dashboards/DashboardRuntime.vue'),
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

const Harness = defineComponent({ template: '<router-view />' })

async function boot(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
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
  const w = mount(Harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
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
  it("'' (name 'dashboards') resolves the DEFAULT board and replace()s to it", async () => {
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

  it('a grouped deep link SURVIVES the landing (improve-dashboards design 1, pin 9): the replace carries every query key and the hash', async () => {
    world({ projectDefault: 'p2' })
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards?group_by=external_ref&filter=lifecycle%3D%3Dfinished#frag')
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.query).toEqual({ group_by: 'external_ref', filter: 'lifecycle==finished' })
    expect(router.currentRoute.value.hash).toBe('#frag')
    w.unmount()
  })

  it("a FRESH landing ignores nothing: no session mirror → defaultId; with the session mirror → restored", async () => {
    world({ projectDefault: 'p1' })
    sessionStorage.setItem('testorama.dash.demo.last', 'me1')
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'me1' })
    w.unmount()
  })

  it('a project with NO boards: the landing STAYS and renders the template picker', async () => {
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

  it('board-edit is a ROUTE: the same board under /edit mounts the builder (a PERSONAL board needs no gate)', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    expect(router.currentRoute.value.name).toBe('board-edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    w.unmount()
  })

  it('direct /edit on a PROJECT board without maintain rights lands on the VIEW (the route gate, not just the button)', async () => {
    // this spec's mount settles a key principal without maintain reach
    // (canMaintain false); the URL-visited edit must never mount the
    // builder on someone else's project board (the fork needs explicit
    // Edit-a-copy intent)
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

  // rows 72 to 75 lifted at the landing (the auth cause); rows 76 and 77
  // rewritten to the product's truth: the ask is the STACK's (raised by the
  // router binding on a blocked traversal, ui/layers.ts askTopDirtyLayer),
  // and the bar answers it; the traversal block is the binding's own spec
  it('Esc on a dirty draft raises the inline confirm bar (never a modal); Discard leaves to the view route', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    // dirty the draft: add a widget through the palette popover (a real mutation)
    await w.find('[data-testid="add-widget"]').trigger('click')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement).click()
    await flushPromises()
    // the stack's Esc on the (dirty) layer IS the ask (the view's close
    // hook): the INLINE bar appears (never a modal), the draft stays open
    const layer = topDirtyLayer()
    expect(layer).not.toBeNull()
    layer!.close()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit')
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    // Discard leaves the edit route (no traversal was armed: the view route)
    await w.find('[data-testid="unsaved-discard"]').trigger('click')
    await flushPromises()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'me1' })
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    w.unmount()
  })

  it('Keep editing stays; asked again, Save puts the doc once and returns to the view route', async () => {
    world({})
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/me1/edit')
    await w.find('[data-testid="add-widget"]').trigger('click')
    await flushPromises()
    ;(document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(askTopDirtyLayer()).toBe(true)
    await flushPromises()
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    await w.find('[data-testid="unsaved-keep"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit') // still here
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    // asked again, this time saving
    expect(askTopDirtyLayer()).toBe(true)
    await flushPromises()
    await w.find('[data-testid="unsaved-save"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([p, o]) => p.includes('/dashboards/me1') && (o as { method?: string })?.method === 'PUT')
    expect(puts).toHaveLength(1)
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'me1' })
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

// ── openspec fix-false-facts R1 and R12: the landing says "none" only when
// there are none, and a project with test runs opens on a read-only board ──

const TEMPLATE = {
  key: 'last-test-runs',
  name: 'Last test runs',
  description: 'the shipped default',
  doc: { version: 2, name: 'Last test runs', widgets: W },
}

interface LandingWorld {
  boards?: Dashboard[]
  /** the project listing's row for `demo`; 'held' never answers, 'fail' rejects */
  project?: Record<string, unknown> | 'held' | 'fail'
  templates?: unknown[]
  /** how many board-list GETs fail before one answers */
  failLists?: number
  /** the board list, or the widgets' batch, never answers */
  held?: 'lists' | 'data'
  /** the create is refused */
  refuse?: boolean
}

function landingWorld(o: LandingWorld = {}) {
  let fails = o.failLists ?? 0
  const boards = [...(o.boards ?? [])]
  const posts: unknown[] = []
  apiMock.mockImplementation((p: string, init?: { method?: string; body?: Record<string, unknown> }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p === '/api/v1/projects') {
      if (o.project === 'held') return new Promise(() => {})
      if (o.project === 'fail') return Promise.reject(new Error('listing down'))
      return Promise.resolve({ data: [{ id: 'demo', name: 'demo', testruns: 0, ...(o.project ?? {}) }] })
    }
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: o.templates ?? [TEMPLATE] })
    if (p.endsWith('/settings')) return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards') && init?.method === 'POST') {
      posts.push(init.body)
      if (o.refuse) return Promise.reject(new Error('staged refusal'))
      const made = board('made', 'personal', 0, String(init.body?.name))
      boards.push(made)
      return Promise.resolve({ data: made })
    }
    if (p.endsWith('/dashboards/data')) {
      return o.held === 'data' ? new Promise(() => {}) : Promise.resolve({ data: { results: [] } })
    }
    if (p.endsWith('/dashboards')) {
      if (o.held === 'lists') return new Promise(() => {})
      if (fails > 0) {
        fails--
        return Promise.reject(new Error('staged failure'))
      }
      return Promise.resolve({ data: boards })
    }
    return Promise.resolve({ data: [] })
  })
  return { posts }
}

const AT = '/spaces/general/projects/demo/dashboards'
const saysNone = (w: ReturnType<typeof mount>) =>
  w.text().includes('No dashboards yet') || w.text().includes('0 dashboards')
/** the board placeholder's cards on the page */
const cards = (w: ReturnType<typeof mount>) => w.findAll('.tor-skeleton[data-shape="board"] .skel-card').length

async function settle() {
  await flushPromises()
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
}

describe('the landing speaks only from a settled read (fix-false-facts R1)', () => {
  it('boards known and the board page on its way: the placeholder, never "No dashboards yet"', async () => {
    landingWorld({ boards: BOARDS })
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
    const router = createRouter({ history: createMemoryHistory(), routes })
    // the board route held back, as a slow page chunk holds it
    let release!: () => void
    const held = new Promise<void>((resolve) => (release = resolve))
    router.beforeEach(async (to) => {
      if (to.name === 'board') await held
    })
    await router.push(AT)
    const w = mount(Harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
    await settle()
    expect(router.currentRoute.value.name).toBe('dashboards')
    expect(cards(w)).toBe(4)
    expect(saysNone(w)).toBe(false)
    expect(w.find('[data-testid="dashboard-template-picker"]').exists()).toBe(false)
    release()
    await settle()
    expect(router.currentRoute.value.name).toBe('board')
    w.unmount()
  })

  it('a board by its address while the list is read: the placeholder, never "not found"', async () => {
    landingWorld({ boards: BOARDS, held: 'lists' })
    const { w } = await boot(`${AT}/p1`)
    expect(cards(w)).toBe(4)
    expect(w.findAll('.tor-skeleton[data-shape="board"] .skel-title')).toHaveLength(1)
    expect(w.text()).not.toContain('not found')
    w.unmount()
  })

  it('a board by its address, the read failed: the error state with Retry, never "not found"', async () => {
    // the shell's read and the board page's may be two
    landingWorld({ boards: BOARDS, failLists: 2 })
    const { w } = await boot(`${AT}/p1`)
    expect(w.find('.board-area [role="alert"]').text()).toContain('Dashboards failed to load')
    expect(w.text()).not.toContain('not found')
    for (let i = 0; i < 2 && w.find('button.retry').exists(); i++) {
      await w.find('button.retry').trigger('click')
      await settle()
    }
    expect(w.find('[data-testid="board-header"]').exists()).toBe(true)
    w.unmount()
  })

  it('a board the read list does not hold is "not found"', async () => {
    landingWorld({ boards: BOARDS })
    const { w } = await boot(`${AT}/gone`)
    expect(w.text()).toContain('Dashboard not found.')
    expect(cards(w)).toBe(0)
    w.unmount()
  })

  it('the widgets still out: the four cards under the board\'s head, no title\'s place, no sentence', async () => {
    landingWorld({ boards: BOARDS, held: 'data' })
    const { w } = await boot(`${AT}/p1`)
    expect(w.find('[data-testid="board-header"]').exists()).toBe(true)
    expect(cards(w)).toBe(4)
    expect(w.findAll('.tor-skeleton[data-shape="board"] .skel-title')).toHaveLength(0)
    expect(w.text()).not.toContain('Loading widgets')
    w.unmount()
  })

  it('Retry after a failed read opens the board it finds, with the query and hash', async () => {
    landingWorld({ boards: BOARDS, failLists: 2 })
    const { router, w } = await boot(`${AT}?group_by=external_ref#x`)
    expect(w.find('.board-area [role="alert"]').text()).toContain('Dashboards failed to load')
    expect(saysNone(w)).toBe(false)
    // the shell's read and the landing's share one flight or take both failures
    for (let i = 0; i < 2 && router.currentRoute.value.name === 'dashboards'; i++) {
      await w.find('button.retry').trigger('click')
      await settle()
    }
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.query.group_by).toBe('external_ref')
    expect(router.currentRoute.value.hash).toBe('#x')
    w.unmount()
  })

  it('a board created from the landing is opened once, by the verb that created it', async () => {
    const { posts } = landingWorld({})
    const { router, w } = await boot(AT)
    const replace = vi.spyOn(router, 'replace')
    await w.find('[data-testid="dashboard-template-picker"] button').trigger('click')
    await settle()
    expect(posts).toHaveLength(1)
    expect(router.currentRoute.value.params.dashboardId).toBe('made')
    expect(replace).toHaveBeenCalledTimes(1)
    w.unmount()
  })
})

describe('runs and no board: the read-only default board (fix-false-facts R12)', () => {
  const RUNS = { testruns: 18 }

  it('renders the template from the project’s data, says it is not saved, and writes nothing', async () => {
    const { posts } = landingWorld({ project: RUNS })
    const { router, w } = await boot(`${AT}?group_by=external_ref`)
    expect(router.currentRoute.value.name).toBe('dashboards')
    expect(w.find('h1').text()).toBe('Last test runs')
    expect(w.text()).toContain('default view, not saved')
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    expect(saysNone(w)).toBe(false)
    expect(w.find('[data-testid="dashboard-template-picker"]').exists()).toBe(false)
    const save = w.find('[data-testid="default-board-save"]')
    expect(save.text()).toBe('Save as my dashboard')
    expect(save.classes()).toContain('primary')
    const plain = w.find('[data-testid="new-dashboard"]')
    expect(plain.classes()).toContain('ghost')
    expect(posts).toHaveLength(0)
    w.unmount()
  })

  it('reads the number of runs afresh: the listing the app booted with may predate the first upload', async () => {
    landingWorld({ project: RUNS })
    const pinia = createPinia()
    setActivePinia(pinia)
    useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
    useProjectsStore().$patch({ items: [{ id: 'demo', name: 'demo', testruns: 0 } as never], loaded: true })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(AT)
    const w = mount(Harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
    await settle()
    expect(w.text()).toContain('default view, not saved')
    w.unmount()
  })

  it('"Save as my dashboard" creates the personal copy of the template and opens it', async () => {
    const { posts } = landingWorld({ project: RUNS })
    const { router, w } = await boot(AT)
    await w.find('[data-testid="default-board-save"]').trigger('click')
    await settle()
    expect(posts).toHaveLength(1)
    expect(posts[0]).toMatchObject({ name: 'Last test runs', scope: 'personal' })
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params.dashboardId).toBe('made')
    w.unmount()
  })

  it('a refused save says so and the read-only board stays', async () => {
    landingWorld({ project: RUNS, refuse: true })
    const { router, w } = await boot(AT)
    await w.find('[data-testid="default-board-save"]').trigger('click')
    await waitForFact('the toast store says "Not created"', () => expect(toastsOf(w).map((t) => t.text).join(' ')).toContain('Not created'))
    await settle()
    expect(router.currentRoute.value.name).toBe('dashboards')
    expect(w.text()).toContain('default view, not saved')
    expect(toastsOf(w).map((t) => t.text).join(' ')).toContain('Not created')
    w.unmount()
  })

  it('while the number of runs is being read: the placeholder', async () => {
    landingWorld({ project: 'held' })
    const { w } = await boot(AT)
    expect(cards(w)).toBe(4)
    expect(saysNone(w)).toBe(false)
    expect(w.find('[data-testid="dashboard-template-picker"]').exists()).toBe(false)
    w.unmount()
  })

  it.each([
    ['no test run', { project: { testruns: 0 } }],
    ['the count not read', { project: 'fail' as const }],
    ['a virtual project', { project: { kind: 'virtual', testruns: 0 } }],
    ['a virtual project whose row counts', { project: { kind: 'virtual', testruns: 4 } }],
    ['no such template', { project: RUNS, templates: [{ ...TEMPLATE, key: 'other' }] }],
  ])('%s: the template picker stays', async (_name, world) => {
    landingWorld(world)
    const { w } = await boot(AT)
    expect(w.text()).toContain('No dashboards yet')
    expect(w.text()).not.toContain('default view, not saved')
    expect(w.find('[data-testid="dashboard-template-picker"]').exists()).toBe(true)
    w.unmount()
  })
})
