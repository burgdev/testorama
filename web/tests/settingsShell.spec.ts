/**
 * SettingsView IA spec (openspec simplify-settings-sections, over
 * add-settings-inheritance-ux W1): two scopes, Project then Global, each
 * listing only the sections it can change, in one fixed order (U2); every
 * page mounts its parts with the scope, the project and the paths it had
 * (U3); the page applies the address rule, without a history entry, on
 * every arrival, and the switch keeps the section and the project (U7);
 * legacy ?tab= and retired ?section= keys redirect. The rule itself is
 * settingsAddress.spec's table.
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
  useRoute: () => ({ name: 'settings', params: {}, query: routeQuery }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SettingsView = (await import('@/views/SettingsView.vue')).default
const [
  RepositoryForm, ExportImportCard, ReportDefaultsForm, MetricsSettingsForm, FilterGroupsEditor, CaseVersionLabelForm,
  LabelKindRegistry, PropertyTypeRegistry, ResolutionPolicyForm, DetectionPolicyForm, DetectorsSection,
  RequirementsSourcesSection, MilestoneSourcesCard, SpacesSection, VirtualProjectsSection, GlobalRequirementsSources,
  LinkTypesEditor, TemplateVarsEditor, GlobalSettingsSection,
] = await Promise.all([
  import('@/components/settings/RepositoryForm.vue'),
  import('@/components/settings/ExportImportCard.vue'),
  import('@/components/settings/ReportDefaultsForm.vue'),
  import('@/components/settings/MetricsSettingsForm.vue'),
  import('@/components/settings/FilterGroupsEditor.vue'),
  import('@/components/settings/CaseVersionLabelForm.vue'),
  import('@/components/settings/LabelKindRegistry.vue'),
  import('@/components/settings/PropertyTypeRegistry.vue'),
  import('@/components/settings/ResolutionPolicyForm.vue'),
  import('@/components/settings/DetectionPolicyForm.vue'),
  import('@/components/detectors/DetectorsSection.vue'),
  import('@/components/settings/RequirementsSourcesSection.vue'),
  import('@/components/analytics/MilestoneSourcesCard.vue'),
  import('@/components/settings/SpacesSection.vue'),
  import('@/components/settings/VirtualProjectsSection.vue'),
  import('@/components/settings/GlobalRequirementsSources.vue'),
  import('@/components/settings/LinkTypesEditor.vue'),
  import('@/components/settings/TemplateVarsEditor.vue'),
  import('@/components/settings/GlobalSettingsSection.vue'),
]).then((modules) => modules.map((m) => m.default))

const PROJECT_LABELS = [
  'General', 'Reports', 'Filter groups', 'Labels and properties', 'Defect verification',
  'Detection policy', 'JS detectors', 'Requirement sources', 'Milestone sources',
]
const GLOBAL_LABELS = [
  'Spaces', 'Virtual projects', 'Labels and properties', 'Defect verification',
  'Requirement sources', 'Milestone sources', 'Link types', 'Template variables', 'Server',
]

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

type View = Awaited<ReturnType<typeof mountView>>

const navLabels = (w: View) => w.findAll('[data-testid^="settings-nav-"]').map((l) => l.text())
const current = (w: View) => w.get('.settings-nav [aria-current="page"]').text()
const headings = (w: View) => w.findAll('.settings-body h2, .settings-body h3').map((h) => h.text())
const lastPush = () => (pushMock.mock.calls.at(-1)![0] as { query: Record<string, string> }).query
const lastReplace = () => (replaceMock.mock.calls.at(-1)![0] as { query: Record<string, string> }).query
const reads = (path: string) => apiMock.mock.calls.filter(([p]) => p === path).length

describe('SettingsView — two scopes, each with what it can change', () => {
  it('Project is the default scope, before Global, and there is no third (R5)', async () => {
    const w = await mountView()
    expect(w.findAll('[role="radio"]').map((r) => r.text())).toEqual(['Project', 'Global'])
    expect(w.find('[data-testid="settings-scope-project"]').attributes('aria-checked')).toBe('true')
    expect(w.find('[data-testid="settings-scope-global"]').attributes('aria-checked')).toBe('false')
    expect(w.find('[data-testid="settings-scope-space"]').exists()).toBe(false)
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(true)
    expect(reads('/api/v1/admin/spaces'), 'the switch reads no space list').toBe(0)
  })

  it('U2: the project list, its labels and their order; no caption and no group headings', async () => {
    const w = await mountView()
    expect(navLabels(w)).toEqual(PROJECT_LABELS)
    expect(w.findAll('.nav-group').length).toBe(0)
    expect(w.get('.settings-nav').text()).not.toContain('demo')
  })

  it('U2: the global list, its labels and their order', async () => {
    routeQuery.scope = 'global'
    const w = await mountView()
    expect(navLabels(w)).toEqual(GLOBAL_LABELS)
    expect(current(w), 'the scope\'s first section').toBe('Spaces')
    expect(w.find('[data-testid="settings-project-select"]').exists()).toBe(false)
  })

  it('General holds the repository and the export, Reports holds what General mixed (R4)', async () => {
    const w = await mountView()
    expect(headings(w)).toContain('Repository')
    expect(headings(w)).toContain('Export / import')
    expect(headings(w)).not.toContain('Report defaults')
    expect(headings(w)).not.toContain('Metrics extraction')
    w.unmount()

    routeQuery.section = 'reports'
    const reports = await mountView()
    expect(headings(reports).filter((h) => h === 'Report defaults' || h === 'Metrics extraction')).toEqual(['Report defaults', 'Metrics extraction'])
    expect(headings(reports)).not.toContain('Repository')
  })

  it('Server holds Runtime settings, Export / import and About, and no other section shows About (N7)', async () => {
    routeQuery.scope = 'global'
    routeQuery.section = 'server'
    const w = await mountView()
    expect(headings(w)).toEqual(['Runtime settings', 'Export / import', 'About'])
    const about = w.get('[data-testid="settings-about"]')
    expect(about.text()).toContain('Testorama')
    expect(about.text()).toContain('v1.2.3')
    expect(about.find('[data-testid="about-ui-build"]').exists()).toBe(true)
    expect(about.get('a').attributes('href')).toBe('/api/v1/health')
    w.unmount()

    for (const section of ['spaces', 'labels', 'links', 'variables']) {
      routeQuery.section = section
      const other = await mountView()
      expect(other.find('[data-testid="settings-about"]').exists(), section).toBe(false)
      other.unmount()
    }
  })

  it('?section=labels deep-links; section switches write ?section= and keep the scope context', async () => {
    routeQuery.section = 'labels'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-labels"]').attributes('aria-current')).toBe('page')
    expect(w.text()).toContain('Label kinds')
    expect(w.text()).not.toContain('Report defaults')

    await w.find('[data-testid="settings-nav-filters"]').trigger('click')
    await flushPromises()
    expect(lastPush()).toEqual({ section: 'filters', scope: 'project', project: 'demo' })
  })

  it('R7: the switch keeps the section the new scope has, and the project with it', async () => {
    routeQuery.section = 'requirements'
    routeQuery.project = 'mobile'
    const w = await mountView()
    await w.find('[data-testid="settings-scope-global"]').trigger('click')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledTimes(1)
    expect(lastPush()).toEqual({ section: 'requirements', scope: 'global', project: 'mobile' })
  })

  it('R7: where the new scope lacks the section, its first opens; the edited project is written into the address (N4)', async () => {
    routeQuery.section = 'reports'
    const w = await mountView()
    await w.find('[data-testid="settings-scope-global"]').trigger('click')
    await flushPromises()
    expect(lastPush()).toEqual({ section: 'spaces', scope: 'global', project: 'demo' })

    routeQuery.scope = 'global'
    routeQuery.section = 'server'
    routeQuery.project = 'mobile'
    await nextTick()
    await w.find('[data-testid="settings-nav-links"]').trigger('click')
    await flushPromises()
    expect(lastPush(), 'a section pick at Global keeps it').toEqual({ section: 'links', scope: 'global', project: 'mobile' })
    await w.find('[data-testid="settings-scope-project"]').trigger('click')
    await flushPromises()
    expect(lastPush()).toEqual({ section: 'general', scope: 'project', project: 'mobile' })
  })

  it('U7: an old address is put right on arrival by a replace and no push, and shows the resolved page from the first frame', async () => {
    routeQuery.scope = 'global'
    routeQuery.section = 'general'
    const w = mount(SettingsView, { attachTo: document.body })
    // nothing awaited: the first frame already shows Server
    expect(current(w)).toBe('Server')
    expect(replaceMock).toHaveBeenCalledTimes(1)
    expect(lastReplace()).toEqual({ scope: 'global', section: 'server' })
    await flushPromises()
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('U7: an old address that comes while the page is open is put right too (N5)', async () => {
    routeQuery.section = 'labels'
    await mountView()
    expect(replaceMock).not.toHaveBeenCalled()

    routeQuery.section = 'links'
    await nextTick()
    expect(replaceMock).toHaveBeenCalledTimes(1)
    expect(lastReplace()).toEqual({ section: 'general' })

    routeQuery.scope = 'space'
    routeQuery.space = 'sp1'
    routeQuery.section = 'labels'
    await nextTick()
    expect(lastReplace()).toEqual({ scope: 'global', section: 'spaces' })
    expect(pushMock).not.toHaveBeenCalled()
  })

  it('U7: the two scopes are one tab stop, an arrow key chooses the other and gives it the focus', async () => {
    routeQuery.project = 'demo'
    const w = await mountView()
    const project = w.get('[data-testid="settings-scope-project"]')
    const global = w.get('[data-testid="settings-scope-global"]')
    expect(project.attributes('tabindex')).toBe('0')
    expect(global.attributes('tabindex')).toBe('-1')

    await project.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(lastPush().scope).toBe('global')
    expect(document.activeElement).toBe(global.element)

    routeQuery.scope = 'global'
    await nextTick()
    await global.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(lastPush().scope, 'two options wrap').toBe('project')
    // End is where the reader stands, an unhandled key is nothing
    await global.trigger('keydown', { key: 'End' })
    await global.trigger('keydown', { key: 'x' })
    await flushPromises()
    expect(pushMock).toHaveBeenCalledTimes(2)
    await global.trigger('keydown', { key: 'Home' })
    await flushPromises()
    expect(lastPush().scope).toBe('project')
    expect(pushMock).toHaveBeenCalledTimes(3)
  })

  it('U7: About without the admin right: the product, the build and the health link, and no version line', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/status') return Promise.reject(Object.assign(new Error('refused'), { status: 403 }))
      return Promise.resolve({ data: [] })
    })
    routeQuery.scope = 'global'
    routeQuery.section = 'server'
    const w = await mountView()
    const about = w.get('[data-testid="settings-about"]')
    expect(about.findAll('dt').map((d) => d.text())).toEqual(['Product', 'UI build', 'API'])
  })

  it('legacy ?tab=admin redirects to the global scope\'s Server', async () => {
    routeQuery.tab = 'admin'
    routeQuery.section = 'runtime'
    const w = await mountView()
    expect(lastReplace()).toEqual({ scope: 'global', section: 'server' })
    // the derived state is correct even before the redirect lands
    expect(w.find('[data-testid="settings-scope-global"]').classes()).toContain('on')
    expect(w.text()).toContain('Runtime settings')
  })

  it('legacy ?tab=user REDIRECTS to /preferences (the personal home left Settings); ?section=integrations opens Template variables', async () => {
    routeQuery.tab = 'user'
    const w = await mountView()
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
      const redirect = replaceMock.mock.calls.find(([r]) => (r as { name?: string })?.name === 'preferences')
      expect(redirect, `${section} must redirect to /preferences`).toBeTruthy()
      expect((redirect![0] as { params?: { section?: string } }).params?.section).toBe(target)
      w.unmount()
    }
  })

  it('the description says in which order a value is found (simplify-ui-words)', async () => {
    const w = await mountView()
    expect(w.find('.tor-page-header-desc').text()).toBe("A project uses its own value, then its space's, then the global one.")
  })

  for (const section of ['general', 'reports', 'filters', 'labels', 'defects', 'detection-policy', 'detectors', 'requirements', 'milestones']) {
    it(`project scope without projects, ${section}: the one text, offering global settings, no "testrun"`, async () => {
      apiMock.mockImplementation(() => Promise.resolve({ data: [] }))
      routeQuery.section = section
      const w = await mountView()
      expect(navLabels(w)).toEqual(PROJECT_LABELS)
      const empty = w.find('[data-testid="scope-empty"]')
      expect(empty.find('.t').text()).toBe('No projects yet')
      expect(empty.find('.b').text()).toBe('Upload a first test run to create a project, or change the global settings.')
      expect(empty.find('[data-testid="scope-empty-action"]').text()).toBe('Open global settings')
      expect(w.find('.settings-body').text()).not.toContain('testrun')

      // N10: the action is a scope switch and follows R7
      await empty.find('[data-testid="scope-empty-action"]').trigger('click')
      await flushPromises()
      const shared = ['labels', 'defects', 'requirements', 'milestones'].includes(section)
      expect(lastPush()).toEqual({ section: shared ? section : 'spaces', scope: 'global' })
    })
  }

  it('Requirement sources per scope: the project editor, the global editor (W4)', async () => {
    routeQuery.section = 'requirements'
    const w2 = await mountView()
    expect(headings(w2)[0]).toBe('Requirement sources')
    expect(w2.text()).toContain('Global sources are the shared base')
    w2.unmount()

    routeQuery.scope = 'global'
    const w3 = await mountView()
    expect(headings(w3)[0]).toBe('Requirement sources')
    expect(w3.find('[data-testid="global-req-sources"]').exists()).toBe(true)
    expect(w3.text()).toContain('The base list every project inherits')
  })

  it('Milestone sources per scope: the project source-rules editor + auto-create, the global base list (add-analytics-foundations §4)', async () => {
    routeQuery.section = 'milestones'
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    const w2 = await mountView()
    expect(w2.find('[data-testid="ms-card"]').exists()).toBe(true)
    expect(headings(w2)[0]).toBe('Milestone sources')
    expect(w2.text()).toContain('Where milestone names come from')
    expect(w2.text()).toContain('Auto-create')
    w2.unmount()

    for (const k of Object.keys(routeQuery)) delete routeQuery[k]
    routeQuery.scope = 'global'
    routeQuery.section = 'milestones'
    const w3 = await mountView()
    expect(headings(w3)[0]).toBe('Milestone sources')
    expect(w3.text()).not.toContain('Global milestone sources')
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
    expect(lastPush()).toEqual({ section: 'labels', scope: 'global', project: 'demo' })
    expect(replaceMock).not.toHaveBeenCalled() // Back stays inside Settings

    // simulate the browser Back: the router restores the previous URL
    routeQuery.scope = 'project'
    await nextTick()
    expect(w.find('[data-testid="settings-scope-project"]').classes()).toContain('on')
    expect(w.find('[data-testid="settings-scope-global"]').classes()).not.toContain('on')

    // a section switch pushes too — Back walks the sections, not exits
    pushMock.mockClear()
    await w.find('[data-testid="settings-nav-filters"]').trigger('click')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledTimes(1)
  })

  it('the legacy redirect runs BEFORE the API calls (synchronous, in setup)', async () => {
    routeQuery.tab = 'admin'
    // mount WITHOUT flushing: the redirect must already have fired
    const w = mount(SettingsView, { attachTo: document.body })
    expect(replaceMock).toHaveBeenCalled()
    expect(replaceMock.mock.calls[0][0].query).toEqual({ scope: 'global', section: 'server' })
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
    expect(lastReplace()).toEqual({ section: 'labels' })
  })
})

// ── U3: every page mounts its parts in R1's order, as before the move ────

/** one part of a page: the component (a stub here) and the props it gets */
type Part = [component: unknown, tag: string, props: Record<string, unknown>]

const P = 'demo'
const exportOf = (base: string, fileBase: string, planeLabel: string) => ({
  exportPath: `${base}/export`,
  importPath: `${base}/import`,
  fileBase,
  planeLabel,
})

const PAGES: Array<[scope: 'project' | 'global', section: string, parts: Part[]]> = [
  ['project', 'general', [
    [RepositoryForm, 'repository-form', { project: P }],
    [ExportImportCard, 'export-import-card', exportOf(`/api/v1/projects/${P}/settings`, P, 'Project')],
  ]],
  ['project', 'reports', [
    [ReportDefaultsForm, 'report-defaults-form', { project: P }],
    [MetricsSettingsForm, 'metrics-settings-form', { project: P }],
  ]],
  ['project', 'filters', [[FilterGroupsEditor, 'filter-groups-editor', { project: P }]]],
  ['project', 'labels', [
    [CaseVersionLabelForm, 'case-version-label-form', { scope: 'project', project: P }],
    [LabelKindRegistry, 'label-kind-registry', { project: P }],
    [PropertyTypeRegistry, 'property-type-registry', { project: P }],
  ]],
  ['project', 'defects', [[ResolutionPolicyForm, 'resolution-policy-form', { scope: 'project', project: P }]]],
  ['project', 'detection-policy', [[DetectionPolicyForm, 'detection-policy-form', { project: P, focus: '' }]]],
  ['project', 'detectors', [[DetectorsSection, 'detectors-section', { project: P }]]],
  ['project', 'requirements', [[RequirementsSourcesSection, 'requirements-sources-section', { project: P }]]],
  ['project', 'milestones', [[MilestoneSourcesCard, 'milestone-sources-card', { project: P, scope: 'project' }]]],
  ['global', 'spaces', [[SpacesSection, 'spaces-section', {}]]],
  ['global', 'virtual-projects', [[VirtualProjectsSection, 'virtual-projects-section', {}]]],
  ['global', 'labels', [[CaseVersionLabelForm, 'case-version-label-form', { scope: 'global' }]]],
  ['global', 'defects', [[ResolutionPolicyForm, 'resolution-policy-form', { scope: 'global' }]]],
  ['global', 'requirements', [[GlobalRequirementsSources, 'global-requirements-sources', {}]]],
  ['global', 'milestones', [[MilestoneSourcesCard, 'milestone-sources-card', { project: '', scope: 'global' }]]],
  ['global', 'links', [[LinkTypesEditor, 'link-types-editor', {}]]],
  ['global', 'variables', [[TemplateVarsEditor, 'template-vars-editor', {}]]],
  ['global', 'server', [
    [GlobalSettingsSection, 'global-settings-section', {}],
    [ExportImportCard, 'export-import-card', exportOf('/api/v1/settings', 'global', 'Global')],
  ]],
]

const STUBS = Object.fromEntries(
  [
    'RepositoryForm', 'ExportImportCard', 'ReportDefaultsForm', 'MetricsSettingsForm', 'FilterGroupsEditor',
    'CaseVersionLabelForm', 'LabelKindRegistry', 'PropertyTypeRegistry', 'ResolutionPolicyForm', 'DetectionPolicyForm',
    'DetectorsSection', 'RequirementsSourcesSection', 'MilestoneSourcesCard', 'SpacesSection', 'VirtualProjectsSection',
    'GlobalRequirementsSources', 'LinkTypesEditor', 'TemplateVarsEditor', 'GlobalSettingsSection',
  ].map((name) => [name, true]),
)

describe('U3: the 18 pages mount their parts in order, with the scope, project and paths they had', () => {
  it('there are 18 pages', () => {
    expect(PAGES).toHaveLength(PROJECT_LABELS.length + GLOBAL_LABELS.length)
  })

  for (const [scope, section, parts] of PAGES) {
    it(`${scope} ${section}`, async () => {
      routeQuery.scope = scope
      routeQuery.section = section
      routeQuery.project = P
      const w = mount(SettingsView, { attachTo: document.body, global: { stubs: STUBS } })
      await flushPromises()
      const mounted = [...w.get('.settings-body').element.children].map((e) => e.tagName.toLowerCase())
      const expected = parts.map(([, tag]) => `${tag}-stub`)
      // About is Server's own block, markup of the view
      if (section === 'server') expected.push('section')
      expect(mounted).toEqual(expected)
      for (const [component, tag, props] of parts) {
        const given = (w.findComponent(component as never) as unknown as { props: () => Record<string, unknown> }).props()
        expect(Object.fromEntries(Object.entries(given).filter(([, v]) => v !== undefined)), tag).toEqual(props)
      }
    })
  }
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
    expect(q.section).toBe('server')
    expect(q.show).toBe('hidden')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// ── openspec fix-loading-states R1: nothing is said before it is read ─────

describe('SettingsView — before the project list answers (fix-loading-states)', () => {
  const select = (w: View) => w.get('[data-testid="settings-project-select"]')
  const refused = (status: number) => Object.assign(new Error('staged'), { status })

  function projects(answer: () => Promise<unknown>) {
    apiMock.mockImplementation((path: string) => (path === '/api/v1/projects' ? answer() : Promise.resolve({ data: [] })))
  }
  const never = () => new Promise<never>(() => {})

  it('the project list unread: the select and the body say nothing of it', async () => {
    projects(never)
    const w = await mountView()
    expect(select(w).text()).toBe('Loading projects…')
    expect(select(w).attributes('aria-busy')).toBe('true')
    expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
    expect(w.find('.settings-body .tor-skeleton').attributes('data-shape')).toBe('lines')
  })

  it('the project list failed with a 500: the error state, never "none"; its retry reads again', async () => {
    let tries = 0
    projects(() => (tries++ === 0 ? Promise.reject(refused(500)) : never()))
    const w = await mountView()
    expect(select(w).text()).toBe('Projects unavailable')
    expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
    expect(w.get('.settings-body [role="alert"]').text()).toContain('server error (500)')

    await w.get('.settings-body [role="alert"] button').trigger('click')
    await flushPromises()
    expect(tries).toBe(2)
    expect(w.find('.settings-body [role="alert"]').exists()).toBe(false)
    expect(w.find('.settings-body .tor-skeleton').exists()).toBe(true)
    expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
  })
})
