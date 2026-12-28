/**
 * SettingsView IA spec (add-settings-inheritance-ux W1 — the scope +
 * topic rework): the SCOPE switchER (Global / Space / Project, URL
 * driven) rides above ONE topic list identical at every scope; My
 * account splits out (preferences, tokens, sessions, notifications);
 * placeholders are gone; topics without a surface at the current scope
 * render the ONE consistent empty state, which can switch scope
 * keeping the section; legacy ?tab= / retired ?section= keys redirect.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// REACTIVE route query: the view's scope/section state derives from
// route.query, so simulating browser Back = mutating the query and
// letting the computeds re-run (the real router does exactly this)
const routeQuery = reactive<Record<string, string>>({})
const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: routeQuery }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SettingsView = (await import('@/views/SettingsView.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  apiMock.mockImplementation((path: string) => {
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (path === '/api/v1/admin/spaces') return Promise.resolve({ data: [{ id: 'sp1', name: 'Payments', position: 0 }] })
    if (path === '/api/v1/status') return Promise.resolve({ data: { version: 'v1.2.3' } })
    return Promise.resolve({ data: [] })
  })
})
// every view is unmounted after its test: the route query above is shared and
// reactive, so a view left mounted would follow the next test's section
enableAutoUnmount(afterEach)
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountView() {
  const w = mount(SettingsView, { attachTo: document.body })
  await flushPromises()
  return w
}

describe('SettingsView — the scope + topic IA', () => {
  it('renders the scope switcher with project as the default scope, and ONE topic list (the personal sections moved to /preferences)', async () => {
    const w = await mountView()
    // the scope switcher: three segments, Project on by default
    expect(w.find('[data-testid="settings-scope-project"]').classes()).toContain('on')
    expect(w.find('[data-testid="settings-scope-global"]').attributes('aria-checked')).toBe('false')
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(true)

    // the nav: the scope caption group + the topic list. The My account
    // group is GONE (add-settings-redesign §4.1: preferences, tokens,
    // sessions and notifications live at /preferences now)
    const groups = w.findAll('.nav-group').map((g) => g.text())
    expect(groups).toEqual(['Project · demo'])
    const topicLabels = w.findAll('[data-testid^="settings-nav-"]').map((l) => l.text())
    expect(topicLabels).toEqual([
      'General', 'Defects', 'Detectors', 'Detection policy', 'Links', 'Labels and properties', 'Filters', 'Requirements', 'Milestones', 'Variables',
      'Spaces', 'Virtual projects',
    ])
    // placeholders are GONE (P5): no soon chips, no dead sections
    expect(w.findAll('.nav-soon').length).toBe(0)
    expect(w.find('[data-testid="settings-soon-members"]').exists()).toBe(false)
  })

  it('General at project scope shows the report + metrics editors and the export card', async () => {
    const w = await mountView()
    expect(w.text()).toContain('Report defaults')
    expect(w.text()).toContain('Metrics extraction')
    expect(w.text()).toContain('Export / import')
  })

  it('the topic list is IDENTICAL at global scope (P1: topics never move when the scope changes)', async () => {
    routeQuery.scope = 'global'
    const w = await mountView()
    const labels = w.findAll('[data-testid^="settings-nav-"]').map((l) => l.text())
    expect(labels).toEqual([
      'General', 'Defects', 'Detectors', 'Detection policy', 'Links', 'Labels and properties', 'Filters', 'Requirements', 'Milestones', 'Variables',
      'Spaces', 'Virtual projects',
    ])
    // General at global scope is the runtime settings surface
    expect(w.text()).toContain('Runtime settings')
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(false)
  })

  it('?section=labels deep-links; section switches write ?section= and keep the scope context', async () => {
    routeQuery.section = 'labels'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-labels"]').attributes('aria-current')).toBe('page')
    expect(w.text()).toContain('Label kinds')
    expect(w.text()).not.toContain('Report defaults')

    await w.find('[data-testid="settings-nav-filters"]').trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    expect(lastCall.query.section).toBe('filters')
    expect(lastCall.query.scope).toBe('project')
    expect(lastCall.query.project).toBe('demo')
  })

  it('switching scope keeps the section (topics stay in place) and writes ?scope=', async () => {
    routeQuery.section = 'requirements'
    const w = await mountView()
    await w.find('[data-testid="settings-scope-global"]').trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    expect(lastCall.query).toEqual({ section: 'requirements', scope: 'global' })
  })

  it('legacy ?tab=admin redirects to the global scope General section', async () => {
    routeQuery.tab = 'admin'
    routeQuery.section = 'runtime'
    const w = await mountView()
    await flushPromises()
    const redirect = replaceMock.mock.calls.find(([q]) => q.query?.scope === 'global')
    expect(redirect).toBeTruthy()
    expect(redirect![0].query.section).toBe('general')
    // the derived state is correct even before the redirect lands
    expect(w.find('[data-testid="settings-scope-global"]').classes()).toContain('on')
    expect(w.text()).toContain('Runtime settings')
  })

  it('legacy ?tab=user REDIRECTS to /preferences (the personal home left Settings); ?section=integrations remaps to Variables', async () => {
    routeQuery.tab = 'user'
    const w = await mountView()
    await flushPromises()
    const redirect = replaceMock.mock.calls.find(([r]) => (r as { name?: string })?.name === 'preferences')
    expect(redirect).toBeTruthy()
    expect((redirect![0] as { params?: { section?: string } }).params?.section).toBe('appearance')
    w.unmount()

    for (const k of Object.keys(routeQuery)) delete routeQuery[k]
    routeQuery.scope = 'global'
    routeQuery.section = 'integrations'
    const w2 = await mountView()
    expect(w2.find('[data-testid="settings-nav-variables"]').attributes('aria-current')).toBe('page')
    expect(w2.text()).toContain('{var')
  })

  it('legacy personal sections redirect to their /preferences home (never a dead settings cell)', async () => {
    for (const [section, target] of [
      ['preferences', 'appearance'],
      ['tokens', 'tokens'],
      ['sessions', 'sessions'],
      ['notifications', 'notifications'],
    ] as const) {
      vi.clearAllMocks()
      for (const k of Object.keys(routeQuery)) delete routeQuery[k]
      routeQuery.section = section
      const w = await mountView()
      await flushPromises()
      const redirect = replaceMock.mock.calls.find(([r]) => (r as { name?: string })?.name === 'preferences')
      expect(redirect, `${section} must redirect to /preferences`).toBeTruthy()
      expect((redirect![0] as { params?: { section?: string } }).params?.section).toBe(target)
      w.unmount()
    }
  })

  it('space scope: the space picker rides the switcher and labels shows the teaching empty state', async () => {
    routeQuery.scope = 'space'
    routeQuery.space = 'sp1'
    routeQuery.section = 'labels'
    const w = await mountView()
    expect(w.find('[data-testid="settings-scope-space"]').classes()).toContain('on')
    expect(w.find('[data-testid="settings-space-select"]').exists()).toBe(true)
    expect(w.find('.nav-group').text()).toBe('Space · Payments')
    // no label registry at space scope: the ONE empty state, with a switch action
    expect(w.find('[data-testid="scope-empty"]').exists()).toBe(true)
    expect(w.text()).toContain('No space-level label settings')
    expect(w.text()).toContain('stack global to project only')
    await w.find('[data-testid="scope-empty-action"]').trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    // the nearest real labels surface from space scope is the GLOBAL plane
    // (the case version label form); the kind registry stays project-scoped
    expect(lastCall.query).toEqual({ section: 'labels', scope: 'global' })
  })

  it('space scope with no spaces visible: the guidance state offers the global Spaces topic', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
      if (path === '/api/v1/admin/spaces') return Promise.reject(new Error('scope beyond your own'))
      return Promise.resolve({ data: [] })
    })
    routeQuery.scope = 'space'
    const w = await mountView()
    expect(w.find('[data-testid="scope-empty"]').text()).toContain('No space selected')
    await w.find('[data-testid="scope-empty-action"]').trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    expect(lastCall.query).toEqual({ section: 'spaces', scope: 'global' })
  })

  it('the description says in which order a value is found (simplify-ui-words)', async () => {
    const w = await mountView()
    expect(w.find('.tor-page-header-desc').text()).toBe("A project uses its own value, then its space's, then the global one.")
  })

  for (const section of ['general', 'detectors', 'detection-policy', 'milestones']) {
    it(`project scope without projects, ${section}: the one text, offering global settings, no "testrun"`, async () => {
      apiMock.mockImplementation(() => Promise.resolve({ data: [] }))
      routeQuery.section = section
      const w = await mountView()
      const empty = w.find('[data-testid="scope-empty"]')
      expect(empty.find('.t').text()).toBe('No projects yet')
      expect(empty.find('.b').text()).toBe('Upload a first test run to create a project, or change the global settings.')
      expect(empty.find('[data-testid="scope-empty-action"]').text()).toBe('Open global settings')
      expect(w.find('.settings-body').text()).not.toContain('testrun')
    })
  }

  it('Requirements routes per scope: project editor, global editor (W4)', async () => {
    routeQuery.section = 'requirements'
    const w2 = await mountView()
    expect(w2.text()).toContain('Traceability sources')
    expect(w2.text()).toContain('Global sources are the shared base')
    w2.unmount()

    for (const k of Object.keys(routeQuery)) delete routeQuery[k]
    routeQuery.scope = 'global'
    routeQuery.section = 'requirements'
    const w3 = await mountView()
    expect(w3.find('[data-testid="global-req-sources"]').exists()).toBe(true)
    expect(w3.text()).toContain('The base list every project inherits')
  })

  it('Milestones routes per scope: the project source-rules editor + auto-create, the global base list (add-analytics-foundations §4)', async () => {
    routeQuery.section = 'milestones'
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    const w2 = await mountView()
    expect(w2.find('[data-testid="ms-card"]').exists()).toBe(true)
    expect(w2.text()).toContain('Where milestone names come from')
    expect(w2.text()).toContain('Auto-create')
    w2.unmount()

    for (const k of Object.keys(routeQuery)) delete routeQuery[k]
    routeQuery.scope = 'global'
    routeQuery.section = 'milestones'
    const w3 = await mountView()
    expect(w3.text()).toContain('Global milestone sources')
    expect(w3.text()).not.toContain('Auto-create')
  })

  it('BACK/FORWARD HONESTY: scope and section switches PUSH history; Back restores the prior scope', async () => {
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    routeQuery.section = 'labels'
    const w = await mountView()
    expect(w.find('[data-testid="settings-scope-project"]').classes()).toContain('on')

    // a scope switch is a PUSH (a history entry), never a replace
    await w.find('[data-testid="settings-scope-global"]').trigger('click')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledTimes(1)
    expect(pushMock.mock.calls[0][0].query).toEqual({ section: 'labels', scope: 'global' })
    expect(replaceMock).not.toHaveBeenCalled() // Back stays inside Settings

    // simulate the browser Back: the router restores the previous URL
    routeQuery.scope = 'project'
    await nextTick()
    expect(w.find('[data-testid="settings-scope-project"]').classes()).toContain('on')
    expect(w.find('[data-testid="settings-scope-global"]').classes()).not.toContain('on')

    // a section switch pushes too — Back walks the sections, not exits
    pushMock.mockClear()
    routeQuery.section = 'labels'
    await nextTick()
    await w.find('[data-testid="settings-nav-filters"]').trigger('click')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledTimes(1)
  })

  it('the legacy redirect runs BEFORE the API calls (synchronous, first in onMounted)', async () => {
    routeQuery.tab = 'admin'
    // mount WITHOUT flushing: the redirect must already have fired
    const w = mount(SettingsView, { attachTo: document.body })
    expect(replaceMock).toHaveBeenCalled()
    expect(replaceMock.mock.calls[0][0].query).toEqual({ scope: 'global', section: 'general' })
    await flushPromises()
    w.unmount()
  })

  it('LEGACY EDGE: a valid ?section= wins over ?tab= (tab=project + section=labels keeps labels)', async () => {
    routeQuery.tab = 'project'
    routeQuery.section = 'labels'
    const w = await mountView()
    // the derived state keeps the VALID section; only the tab is dropped
    expect(w.find('[data-testid="settings-nav-labels"]').attributes('aria-current')).toBe('page')
    expect(w.text()).toContain('Label kinds')
    expect(w.text()).not.toContain('Runtime settings')
    const redirect = replaceMock.mock.calls[replaceMock.mock.calls.length - 1][0]
    expect(redirect.query).toEqual({ section: 'labels' })
  })

  it('RADIO KEYBOARD: the scope switcher roves — arrows cycle with wrap, Home/End jump, selection follows focus', async () => {
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    const w = await mountView()
    // roving tabindex: the checked scope is the tab stop, the rest -1
    expect(w.find('[data-testid="settings-scope-project"]').attributes('tabindex')).toBe('0')
    expect(w.find('[data-testid="settings-scope-global"]').attributes('tabindex')).toBe('-1')

    // ArrowRight from the LAST option wraps to the first (global)
    await w.find('[data-testid="settings-scope-project"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(pushMock.mock.calls[pushMock.mock.calls.length - 1][0].query.scope).toBe('global')

    // ArrowLeft from global wraps to project
    routeQuery.scope = 'global'
    await nextTick()
    await w.find('[data-testid="settings-scope-global"]').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(pushMock.mock.calls[pushMock.mock.calls.length - 1][0].query.scope).toBe('project')

    // Home jumps to the first option (global); an unhandled key does nothing
    routeQuery.scope = 'space'
    await nextTick()
    await w.find('[data-testid="settings-scope-space"]').trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(pushMock.mock.calls[pushMock.mock.calls.length - 1][0].query.scope).toBe('global')
    const before = pushMock.mock.calls.length
    await w.find('[data-testid="settings-scope-global"]').trigger('keydown', { key: 'x' })
    await flushPromises()
    expect(pushMock.mock.calls.length).toBe(before)
  })
})

describe('B1B-07 (fix-b1b-musts): the space-scope empty states carry an action and speak user language', () => {
  it('general at space scope: an action to the global plane, no roadmap jargon', async () => {
    routeQuery.scope = 'space'
    routeQuery.space = 'sp1'
    routeQuery.section = 'general'
    const w = await mountView()
    const empty = w.find('[data-testid="scope-empty"]')
    expect(empty.exists()).toBe(true)
    // the roadmap API name is gone: the body states today's truth
    expect(empty.text()).not.toContain('space-inheritance')
    const action = w.find('[data-testid="scope-empty-action"]')
    expect(action.exists()).toBe(true)
    await action.trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    expect(lastCall.query).toEqual({ section: 'general', scope: 'global' })
    w.unmount()
  })

  it('requirements at space scope: an action to the global sources plane, no roadmap jargon', async () => {
    routeQuery.scope = 'space'
    routeQuery.space = 'sp1'
    routeQuery.section = 'requirements'
    const w = await mountView()
    const empty = w.find('[data-testid="scope-empty"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).not.toContain('space-inheritance')
    const action = w.find('[data-testid="scope-empty-action"]')
    expect(action.exists()).toBe(true)
    await action.trigger('click')
    await flushPromises()
    const lastCall = pushMock.mock.calls[pushMock.mock.calls.length - 1][0]
    expect(lastCall.query).toEqual({ section: 'requirements', scope: 'global' })
    w.unmount()
  })

  it('no empty state anywhere speaks the API name (the defects body rewrites too)', async () => {
    routeQuery.scope = 'space'
    routeQuery.space = 'sp1'
    routeQuery.section = 'defects'
    const w = await mountView()
    expect(w.text()).not.toContain('space-inheritance')
    // the defects empty state keeps its action (the pre-existing one)
    expect(w.find('[data-testid="scope-empty-action"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — SettingsView normalizeLegacyQuery omits prototype-chain keys', () => {
  it('legacy ?tab=admin redirect keeps legitimate query keys verbatim and drops constructor/prototype', async () => {
    routeQuery.tab = 'admin'
    routeQuery.show = 'hidden'
    Object.assign(routeQuery, JSON.parse('{"constructor":"x","prototype":"y"}'))
    const w = await mountView()
    expect(replaceMock).toHaveBeenCalled()
    const q = replaceMock.mock.calls.at(-1)![0].query as Record<string, string>
    expect(q.scope).toBe('global')
    expect(q.show).toBe('hidden')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// ── openspec fix-loading-states R1: nothing is said before it is read ─────

describe('SettingsView — before its lists answer (fix-loading-states)', () => {
  const select = (w: Awaited<ReturnType<typeof mountView>>, kind: 'project' | 'space') =>
    w.get(`[data-testid="settings-${kind}-select"]`)
  const refused = (status: number) => Object.assign(new Error('staged'), { status })

  function lists(projects: () => Promise<unknown>, spaces: () => Promise<unknown>) {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/projects') return projects()
      if (path === '/api/v1/admin/spaces') return spaces()
      return Promise.resolve({ data: [] })
    })
  }
  const none = () => Promise.resolve({ data: [] })
  const never = () => new Promise<never>(() => {})

  for (const kind of ['project', 'space'] as const) {
    it(`the ${kind} list unread: the select and the body say nothing of it`, async () => {
      lists(never, never)
      routeQuery.scope = kind
      const w = await mountView()
      expect(select(w, kind).text()).toBe(`Loading ${kind}s…`)
      expect(select(w, kind).attributes('aria-busy')).toBe('true')
      expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
      expect(w.find('.settings-body .tor-skeleton').attributes('data-shape')).toBe('lines')
    })

    it(`the ${kind} list failed with a 500: the error state, never "none"; its retry reads again`, async () => {
      let reads = 0
      const failOnce = () => (reads++ === 0 ? Promise.reject(refused(500)) : never())
      lists(kind === 'project' ? failOnce : none, kind === 'space' ? failOnce : none)
      routeQuery.scope = kind
      const w = await mountView()
      expect(select(w, kind).text()).toBe(kind === 'project' ? 'Projects unavailable' : 'Spaces unavailable')
      expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
      expect(w.get('.settings-body [role="alert"]').text()).toContain('server error (500)')

      await w.get('.settings-body [role="alert"] button').trigger('click')
      await flushPromises()
      expect(reads).toBe(2)
      expect(w.find('.settings-body [role="alert"]').exists()).toBe(false)
      expect(w.find('.settings-body .tor-skeleton').exists()).toBe(true)
      expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
    })
  }

  it('a refused space list is an answer: none visible, the guidance stands', async () => {
    lists(none, () => Promise.reject(refused(403)))
    routeQuery.scope = 'space'
    const w = await mountView()
    expect(select(w, 'space').text()).toBe('No spaces visible')
    expect(w.get('[data-testid="scope-empty"]').text()).toContain('No space selected')
    expect(w.find('.settings-body [role="alert"]').exists()).toBe(false)
  })
})
