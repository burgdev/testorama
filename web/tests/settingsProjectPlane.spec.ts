/**
 * Project-plane section specs (M1): ProjectDefaults renders the five
 * overlapping keys with per-key SOURCE provenance from /settings/effective
 * and commits typed writes; ReportDefaultsForm feeds its select from the
 * server's group-by options; MetricsSettingsForm saves mode+dims;
 * RequirementsConfigForm blocks an invalid regex client-side;
 * FilterGroupsEditor creates/renames/reorders/deletes.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const ProjectDefaults = (await import('@/components/settings/ProjectDefaults.vue')).default
const ReportDefaultsForm = (await import('@/components/settings/ReportDefaultsForm.vue')).default
const MetricsSettingsForm = (await import('@/components/settings/MetricsSettingsForm.vue')).default
const RequirementsSourcesSection = (await import('@/components/settings/RequirementsSourcesSection.vue')).default
const FilterGroupsEditor = (await import('@/components/settings/FilterGroupsEditor.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  // jsdom lacks scrollTo — naive-ui's virtualized menus call it on open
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
    return Promise.resolve({})
  })
}

describe('ProjectDefaults — the plane made visible', () => {
  it('renders the four KV keys (P1-8: default_group_by moved to Report defaults) with source badges', async () => {
    stubApi({
      '/settings/effective': {
        data: [
          { key: 'theme', value: 'dark', source: 'user' },
          { key: 'density', value: 'compact', source: 'project' },
          { key: 'default_group_by', value: 'behaviors', source: 'global' },
          { key: 'table_columns', value: null, source: 'default' },
          { key: 'default_project', value: null, source: 'default' },
        ],
      },
      '/settings': { data: [{ key: 'density', value: 'compact', updatedAt: 1, updatedBy: 'ci' }] },
    })
    const w = mount(ProjectDefaults, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    const badges = w.findAll('[data-testid="source-badge"]')
    // ONE SOURCE (ux-overhaul P1-8): default_group_by no longer rows here
    // (Report defaults owns it) — four keys, four badges
    expect(bedges(badges)).toEqual(['user', 'project', 'default', 'default'])
    expect(w.text()).toContain('dark')
    expect(w.text()).not.toContain('default_group_by')
    // unset typed rows render their visible set-affordance (the
    // runtime-compiler KvEditors regression pin — render functions only);
    // table_columns is the one dashed set-affordance left (its default
    // placeholder reads 'not set')
    expect(w.findAll('.setbtn').length).toBe(1)
    expect(w.findAll('.setbtn').map((b) => b.text())).toContain('not set')
  })

  it('a theme write goes through PUT values and refreshes the effective provenance', async () => {
    const eff = { data: [{ key: 'theme', value: 'light', source: 'project' }] }
    stubApi({
      '/settings/effective': eff,
      '/settings': { data: [] },
    })
    const w = mount(ProjectDefaults, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // naive-ui's virtualized menu renders nondeterministically in jsdom —
    // drive update:value through the component (this spec pins OUR wiring:
    // the handler → PUT body → provenance refresh)
    const themeSelect = w.findAllComponents(NSelect)[0] // ROWS[0] = theme
    expect(themeSelect.props('value')).toBeNull() // no project row set — inherit placeholder
    await themeSelect.vm.$emit('update:value', 'dark')
    await flushPromises()
    const put = apiMock.mock.calls.find(
      ([p, o]) => p.endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    )
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { theme: 'dark' } } }))
  })

  it('the OVERRIDE PATTERN: a global-sourced key shows LOCKED until Override; a set project row never locks (add-settings-ux P2)', async () => {
    stubApi({
      '/settings/effective': {
        data: [
          { key: 'theme', value: 'dark', source: 'project' },
          { key: 'density', value: 'compact', source: 'global' },
          { key: 'table_columns', value: null, source: 'default' },
        ],
      },
      '/settings': { data: [{ key: 'theme', value: 'dark', updatedAt: 1, updatedBy: 'ci' }] },
    })
    const w = mount(ProjectDefaults, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // density: no project row + global source → LOCKED with the inherited value + Override
    expect(w.find('[data-testid="pd-override-density"]').exists()).toBe(true)
    expect(w.find('[data-testid="pd-override-density"]').text()).toContain('Override')
    // default-sourced keys are NOT locked (nothing above project to inherit)
    expect(w.find('[data-testid="pd-override-table_columns"]').exists()).toBe(false)
    // a SET project row (theme) never locks — the editor is live
    expect(w.find('[data-testid="pd-override-theme"]').exists()).toBe(false)
    // Override reveals the editor
    await w.find('[data-testid="pd-override-density"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pd-override-density"]').exists()).toBe(false)
    const selects = w.findAllComponents(NSelect)
    expect(selects.length).toBeGreaterThanOrEqual(2) // theme + density editors now
    w.unmount()
  })

  it('reset (inherit) issues DELETE for the set key', async () => {
    stubApi({
      '/settings/effective': { data: [{ key: 'density', value: 'compact', source: 'project' }] },
      '/settings': { data: [{ key: 'density', value: 'compact', updatedAt: 1, updatedBy: 'ci' }] },
    })
    const w = mount(ProjectDefaults, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="pd-reset-density"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/density',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })
})

function bedges(badges: { text: () => string }[]): string[] {
  return badges.map((b) => b.text())
}

describe('ReportDefaultsForm', () => {
  it('feeds defaultGroupBy from the server\u2019s group-by options (constrained to the active grouping tabs) and PUTs on change', async () => {
    stubApi({
      '/report/settings': { data: { defaultGroupBy: 'behaviors' } },
      // grouping_options (add-grouping-settings): behaviors + suites on
      '/settings': { data: [{ key: 'grouping_options', value: ['behaviors', 'suites'], updatedAt: 1, updatedBy: 'ci' }] },
      'group-by': { data: [
        { key: 'behaviors', label: 'Behaviors (epic / feature / story)', source: 'builtin' },
        { key: 'suite', label: 'Suites', source: 'builtin' },
        { key: 'epic', label: 'Epics', source: 'builtin' },
      ] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    const select = w.findComponent(NSelect)
    // options feed from the server's group-by endpoint, FILTERED to the
    // active tabs (epic is a registry kind outside the tab list)
    expect((select.props('options') as { label: string; value: string }[]).map((o) => o.value)).toEqual(['behaviors', 'suite'])
    expect((select.props('options') as { label: string; value: string }[]).find((o) => o.value === 'behaviors')?.label).toContain('Behaviors')
    await select.vm.$emit('update:value', 'suite')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/report/settings',
      expect.objectContaining({ method: 'PUT', body: { defaultGroupBy: 'suite' } }),
    )
  })
})

describe('MetricsSettingsForm', () => {
  it('loads mode+dims, adds a dim row, and PUTs the whole config', async () => {
    stubApi({
      '/metrics/settings': { data: { mode: 'auto', dims: [{ key: 'branch', class: 'identity' }] } },
    })
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="mx-mode-auto"]').element.getAttribute('type')).toBe('radio')

    await w.find('[data-testid="mx-add-dim"]').trigger('click')
    const inputs = w.findAll('input[placeholder^="dim key"]')
    expect(inputs).toHaveLength(2)
    await inputs[1].setValue('arch')
    await w.find('[data-testid="mx-save"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/metrics/settings',
      expect.objectContaining({
        method: 'PUT',
        body: { mode: 'auto', dims: [{ key: 'branch', class: 'identity' }, { key: 'arch', class: 'identity' }] },
      }),
    )
  })

  it('refuses to save a dim with an empty key', async () => {
    stubApi({ '/metrics/settings': { data: { mode: 'off' } } })
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="mx-add-dim"]').trigger('click')
    await w.find('[data-testid="mx-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(([, o]) => (o as { method?: string })?.method === 'PUT')
    expect(put).toBeUndefined()
  })
})

describe('RequirementsSourcesSection (LIVE against the sources API)', () => {
  const SOURCES = {
    data: [
      { id: 's1', name: 'Requirements', labelName: 'requirement', linkType: '', keyPattern: 'REQ-\\d+', urlTemplate: '', enabled: true, position: 0, origin: 'global', updatedAt: 1, updatedBy: 'admin' },
      { id: 's2', name: 'PRs', labelName: 'pr', linkType: 'issue', keyPattern: '#\\d+', urlTemplate: 'https://git/pr/{g0}', enabled: true, position: 1, origin: 'project', updatedAt: 2, updatedBy: 'me' },
    ],
  }

  it('loads the effective source list (global + project) with origin chips', async () => {
    stubApi({ '/requirements/sources': SOURCES })
    const w = mount(RequirementsSourcesSection, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('Requirements')
    expect(w.text()).toContain('PRs')
    expect(w.text()).toContain('REQ-')
    // origin chips distinguish global from project
    const chips = w.findAll('.origin-chip')
    expect(chips.length).toBe(2)
    expect(chips.some((c) => c.classes().includes('project'))).toBe(true)
    w.unmount()
  })

  it('Add source opens the form and POSTs the new source', async () => {
    stubApi({ '/requirements/sources': SOURCES })
    const w = mount(RequirementsSourcesSection, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="req-source-add"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="req-source-form"]').exists()).toBe(true)
    await w.find('[data-testid="req-source-name"]').setValue('Change requests')
    await w.find('[data-testid="req-source-create"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => p.includes('/requirements/sources') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({
      body: expect.objectContaining({ name: 'Change requests', labelName: 'requirement' }),
    }))
    w.unmount()
  })

  it('empty state: no sources — the honest guidance', async () => {
    stubApi({ '/requirements/sources': { data: [] } })
    const w = mount(RequirementsSourcesSection, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('No sources')
    expect(w.text()).toContain('extracts nothing')
    w.unmount()
  })
})

describe('FilterGroupsEditor', () => {
  it('creates a group (POST with next position), reorders via two PATCHes, deletes with the honest hint', async () => {
    stubApi({
      '/settings/filter-groups': {
        data: [
          { id: 'g1', projectId: 'demo', name: 'Regression', position: 0, createdAt: 1, updatedAt: 1 },
          { id: 'g2', projectId: 'demo', name: 'Nightly', position: 1, createdAt: 2, updatedAt: 2 },
        ],
      },
    })
    const w = mount(FilterGroupsEditor, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('keeps its filters: they become ungrouped')

    // create rides the next position
    await w.find('input[placeholder="New group name"]').setValue('Flaky')
    await w.find('[data-testid="fg-create"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/filter-groups',
      expect.objectContaining({ method: 'POST', body: { name: 'Flaky', position: 2 } }),
    )

    // reorder swaps positions
    await w.findAll('[aria-label="Move up"]')[1].trigger('click')
    await flushPromises()
    const patches = apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PATCH')
    expect(patches).toHaveLength(2)
    expect(patches[0][1]).toEqual(expect.objectContaining({ body: { position: 0 } }))

    // delete rides DELETE
    await w.findAll('[aria-label="Delete group"]')[0].trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/filter-groups/g1',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })
})

describe('ReportDefaultsForm — custom label hierarchies (report-v3)', () => {
  const REGISTRY = {
    data: [
      { kind: 'platform' }, { kind: 'subplatform' }, { kind: 'severity' }, { kind: 'suite' },
    ],
  }

  /** the form's full API surface in one stub: the label registry (the
   *  autocomplete source) + the settings KV rows + report defaults */
  function stubForm(kv: { key: string; value: unknown }[]) {
    apiMock.mockImplementation((path: string) => {
      if (path.includes('/settings/label-kinds')) return Promise.resolve(REGISTRY)
      if (path.includes('/report/settings')) return Promise.resolve({ data: { defaultGroupBy: 'suite' } })
      if (path.includes('/settings')) return Promise.resolve({ data: kv })
      if (path.includes('group-by')) {
        return Promise.resolve({ data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] })
      }
      return Promise.resolve({})
    })
  }

  it('loads stored hierarchies; a stored custom token renders by NAME in the tab chips', async () => {
    stubForm([
      { key: 'grouping_options', value: ['suites', 'custom:plat'] },
      { key: 'custom_groupings', value: [
        { id: 'plat', name: 'Platform tree', icon: 'layers', levels: ['platform', 'subplatform'] },
      ] },
    ])
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // the stored hierarchy renders as an editable row (icon + name + levels)
    const row = w.find('[data-testid="custom-grouping-plat"]')
    expect(row.exists()).toBe(true)
    expect((row.find('[data-testid="custom-grouping-plat-name"]').element as HTMLInputElement).value).toBe('Platform tree')
    expect(row.findAll('.clevel')).toHaveLength(2)
    // the tab chip carries the hierarchy NAME, not the raw token
    expect(w.find('[data-testid="report-tab-custom:plat"] .tabname').text()).toBe('Platform tree')
    w.unmount()
  })

  it('the editor round-trip: add → name → autocomplete levels from the registry → save PUTs definitions + tokens together', async () => {
    stubForm([{ key: 'grouping_options', value: ['suites'] }])
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()

    // add a hierarchy: two empty levels by default (the 2-level law)
    await w.find('[data-testid="custom-grouping-add"]').trigger('click')
    await flushPromises()
    const row = w.find('[data-testid="custom-grouping-hierarchy"]')
    expect(row.exists()).toBe(true)
    expect(row.findAll('.clevel')).toHaveLength(2)

    // name it (the id follows the name's slug at save)
    await row.find('[data-testid="custom-grouping-hierarchy-name"]').setValue('Platform tree')

    // the AUTOCOMPLETE SOURCE: typing 'plat' offers the registry's
    // matching keys (platform AND subplatform — both contain 'plat'),
    // never the unrelated ones
    const { NAutoComplete } = await import('naive-ui')
    const acs = row.findAllComponents(NAutoComplete)
    expect(acs).toHaveLength(2)
    await acs[0]!.vm.$emit('update:value', 'plat')
    await flushPromises()
    const offered = (acs[0]!.props('options') as { label: string; value: string }[]).map((o) => o.value)
    expect(offered).toContain('platform')
    expect(offered).toContain('subplatform')
    expect(offered).not.toContain('severity')
    expect(offered).not.toContain('suite')
    await acs[0]!.vm.$emit('update:value', 'platform')
    await acs[1]!.vm.$emit('update:value', 'subplatform')
    await flushPromises()

    // save: ONE PUT carrying the definitions AND the tab tokens — the
    // new hierarchy's token appended (visible by default)
    await w.find('[data-testid="custom-grouping-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(
      ([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    )
    expect(put).toBeTruthy()
    const body = (put![1] as { body: { values: Record<string, unknown> } }).body.values
    expect(body.custom_groupings).toEqual([
      { id: 'platform-tree', name: 'Platform tree', icon: undefined, levels: ['platform', 'subplatform'] },
    ])
    expect(body.grouping_options).toEqual(['suites', 'custom:platform-tree'])
    w.unmount()
  })

  it('deleting a hierarchy drops its definition AND its tab token in the same save', async () => {
    stubForm([
      { key: 'grouping_options', value: ['suites', 'custom:plat'] },
      { key: 'custom_groupings', value: [
        { id: 'plat', name: 'Platform tree', levels: ['platform', 'subplatform'] },
      ] },
    ])
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="custom-grouping-plat-rm"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="custom-grouping-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(
      ([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    )
    const body = (put![1] as { body: { values: Record<string, unknown> } }).body.values
    expect(body.custom_groupings).toEqual([])
    expect(body.grouping_options).toEqual(['suites']) // no stale token left behind
    w.unmount()
  })
})
