/**
 * Project-plane section specs: ReportDefaultsForm (the grouping row is
 * an InheritableSetting: inherit = no row, manual = the chips editor;
 * F1 retired the ProjectDefaults KV card with its four dead keys),
 * MetricsSettingsForm and ReportDefaultsForm AUTOSAVE (add-ui-page-anatomy
 * task 4.F, design 10: the owner's "Autosave": every change persists at
 * once, no Save button, no pending state); RequirementsSourcesSection lists
 * the effective sources; FilterGroupsEditor creates/renames/reorders/
 * deletes.
 *
 * The sonnet code review of round 1, fix round 2: ReportDefaultsForm's
 * item 2 (a held write composed its body when it ran, so an incomplete
 * hierarchy committed meanwhile was written: the write re-checks the gate
 * inside the callback) and item 3 (a held hierarchies write replaced by a
 * later tab act lost the hierarchies edit: one write now sends both keys,
 * composed when it runs); MetricsSettingsForm's item 4 (a write's answer
 * replaced the editor's rows, dropping a row Add dim opened meanwhile:
 * the answer moves only the snapshot). Each with the held round trip.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount as mountRaw, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const ReportDefaultsForm = (await import('@/components/settings/ReportDefaultsForm.vue')).default
const MetricsSettingsForm = (await import('@/components/settings/MetricsSettingsForm.vue')).default
const RequirementsSourcesSection = (await import('@/components/settings/RequirementsSourcesSection.vue')).default
const FilterGroupsEditor = (await import('@/components/settings/FilterGroupsEditor.vue')).default

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
const mount = ((comp: Parameters<typeof mountRaw>[0], opts?: Parameters<typeof mountRaw>[1]) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  const w = mountRaw(comp, { ...opts, global: { ...opts?.global, plugins } })
  mountedWrappers.push(w)
  return w
}) as typeof mountRaw

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  // jsdom lacks scrollTo — naive-ui's virtualized menus call it on open
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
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
    select.vm.$emit('update:value', 'suite')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/report/settings',
      expect.objectContaining({ method: 'PUT', body: { defaultGroupBy: 'suite' } }),
    )
  })
})

describe('ReportDefaultsForm — the grouping row inherits (W2)', () => {
  it('no stored row: inherit mode, the editor hidden, the preview names the built-in winner', async () => {
    stubApi({
      '/report/settings': { data: {} },
      '/settings': { data: [] }, // no grouping_options row
      'group-by': { data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="inheritable-grouping_options"]').exists()).toBe(true)
    expect(w.find('[data-testid="inherit-mode-grouping_options"]').classes()).toContain('on')
    // inherit = no editor (the inherited value is the truth), preview honest
    expect(w.find('[data-testid="report-grouping-tabs"]').exists()).toBe(false)
    const eff = w.find('[data-testid="inherit-eff-grouping_options"]').text()
    expect(eff).toContain('Suites')
    expect(eff).toContain('the built-in default')
  })

  it('Manual opens the editor (no unlock step) and the switch itself PUTs the row at once; no Save tabs, no pending state', async () => {
    stubApi({
      '/report/settings': { data: {} },
      '/settings': { data: [] },
      'group-by': { data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // the pending-state grammar is gone
    expect(w.find('[data-testid="report-grouping-tabs-save"]').exists()).toBe(false)
    expect(w.find('[data-testid="custom-grouping-save"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/Save tabs|Save hierarchies|unsaved|\bSave\b/)
    const puts = () => apiMock.mock.calls.filter(
      ([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    ) as unknown as Array<[string, { body: { values: Record<string, unknown> } }]>
    await w.find('[data-testid="manual-mode-grouping_options"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="report-grouping-tabs"]').exists()).toBe(true)
    // the switch is a change: the built-in default list (the seed) is written at once, never a draft
    expect(w.find('[data-testid="report-tab-suites"]').exists()).toBe(true)
    expect(puts()).toHaveLength(1)
    expect(puts()[0]![1]).toEqual(expect.objectContaining({ body: { values: { grouping_options: ['suites'] } } }))
    // the mode stays Manual: the row is stored
    expect(w.find('[data-testid="manual-mode-grouping_options"]').classes()).toContain('on')
    // a tab add is a change: written at once
    await w.find('[data-testid="report-tab-add-behaviors"]').trigger('click')
    await flushPromises()
    expect(puts()).toHaveLength(2)
    expect(puts()[1]![1]).toEqual({ method: 'PUT', body: { values: { grouping_options: ['suites', 'behaviors'] } } })
    // silent on success
    expect(toastsOf(w).map((t) => t.text)).toEqual([])
  })

  it('the Manual switch wrote the row, so Inherit DELETEs it (never the dead DELETE of a draft: there is no draft any more)', async () => {
    stubApi({
      '/report/settings': { data: {} },
      '/settings': { data: [] }, // nothing stored before the switch
      'group-by': { data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="manual-mode-grouping_options"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="report-tab-add-behaviors"]').trigger('click')
    await flushPromises()
    // back on Inherit: the row the switch wrote is deleted (the server 404s a missing key, so the DELETE is issued only because a row WAS written)
    await w.find('[data-testid="inherit-mode-grouping_options"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/grouping_options',
      expect.objectContaining({ method: 'DELETE' }),
    )
    // the editor folds, the preview states the inherited truth again
    expect(w.find('[data-testid="report-grouping-tabs"]').exists()).toBe(false)
    expect(w.find('[data-testid="inherit-eff-grouping_options"]').text()).toContain('the built-in default')
  })

  it('a stored row renders manual; picking Inherit DELETEs the override (the audit\u2019s two-step and wrong-tooltip fixes)', async () => {
    stubApi({
      '/report/settings': { data: {} },
      '/settings': { data: [{ key: 'grouping_options', value: ['behaviors', 'suites'], updatedAt: 1, updatedBy: 'ci' }] },
      'group-by': { data: [
        { key: 'behaviors', label: 'Behaviors', source: 'builtin' },
        { key: 'suite', label: 'Suites', source: 'builtin' },
      ] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="manual-mode-grouping_options"]').classes()).toContain('on')
    expect(w.find('[data-testid="report-grouping-tabs"]').exists()).toBe(true)
    const eff = w.find('[data-testid="inherit-eff-grouping_options"]').text()
    expect(eff).toContain('Behaviors') // tab labels, not raw tokens
    expect(eff).toContain('this project')

    await w.find('[data-testid="inherit-mode-grouping_options"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings/grouping_options',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })
})

describe('the General page explains each section in one line (simplify-ui-words)', () => {
  const flat = (t: string) => t.replace(/\s+/g, ' ').trim()

  it('Report defaults: what the reader gets; the tabs and the hierarchies in the reader\'s words, the key in a tooltip', async () => {
    stubApi({
      '/report/settings': { data: {} },
      '/settings': { data: [] },
      'group-by': { data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(flat(w.find('.head .hint').text())).toBe('How reports group test results. The flat list is always there.')
    const row = w.find('[data-testid="inheritable-grouping_options"]')
    expect(row.find('.inh-name').text()).toBe('Grouping tabs')
    expect(row.find('.inh-name').attributes('title')).toBe('grouping_options')
    expect(row.find('.inh-hint').text()).toBe('The tabs a report shows, in this order.')
    expect(w.text()).not.toContain('grouping_options')
    expect(flat(w.find('.customs-note').text())).toBe("Each level suggests this project's labels. A finished hierarchy becomes a tab above.")
    expect(w.text()).not.toMatch(/hide-able|saves at once|autocomplete|label registry/i)
    w.unmount()
  })

  it('Metrics extraction: the three choices say what the server does, and the table speaks of columns', async () => {
    stubApi({ '/metrics/settings': { data: { mode: 'auto', dims: [{ key: 'branch', class: 'identity' }] } } })
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(flat(w.find('.hint').text())).toBe('Which metrics Testorama reads from the files your tests attach.')
    expect(w.findAll('.mode-hint').map((h) => h.text())).toEqual([
      'Reads no metrics.',
      'Finds metrics in CSV and JSON attachments.',
      'Like Auto, but skips JSON that is not marked as metrics.',
    ])
    expect(w.findAll('thead th').map((h) => h.text())).toEqual(['Column', 'Use', 'Remove'])
    const field = w.find('input[placeholder="Column name"]')
    expect(field.attributes('aria-label')).toBe('Column 1')
    const use = w.findComponent(NSelect)
    expect((use.props('options') as { label: string }[]).map((o) => o.label)).toEqual([
      'Identity: a line per value',
      'Breakdown: a note per point',
    ])
    expect(w.find('[data-testid="metric-dim-class-0"]').attributes('aria-label')).toBe('Use of column 1')
    expect(w.find('button[aria-label="Remove column"]').exists()).toBe(true)
    expect(w.find('[data-testid="mx-add-dim"]').text()).toBe('Add column')
    await field.setValue('')
    expect(w.find('[data-testid="mx-dim-error-0"]').text()).toBe('Enter a column name to save this row.')
    expect(w.text()).not.toMatch(/\bdims?\b|ingest|allowlist|saves at once/i)
    w.unmount()
  })
})

describe('MetricsSettingsForm autosaves (no mx-save)', () => {
  const puts = () => apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PUT') as unknown as Array<[string, { body: unknown }]>

  it('a committed dim key PUTs the whole config at once; a mode pick writes on its change; silent on success', async () => {
    // the read answers the stored config; a PUT echoes what it was sent (the server's own answer)
    apiMock.mockImplementation((_path: string, init?: { method?: string; body?: unknown }) =>
      Promise.resolve({ data: init?.method === 'PUT' ? init.body : { mode: 'auto', dims: [{ key: 'branch', class: 'identity' }] } }))
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="mx-mode-auto"]').element.getAttribute('type')).toBe('radio')
    // the pending-state grammar is gone
    expect(w.find('[data-testid="mx-save"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/\bSave\b|unsaved/)

    // Add dim opens an empty row: nothing valid to write yet
    await w.find('[data-testid="mx-add-dim"]').trigger('click')
    await flushPromises()
    const inputs = w.findAll('input[placeholder="Column name"]')
    expect(inputs).toHaveLength(2)
    expect(puts()).toHaveLength(0)
    // the key's commit (setValue fires input + change: the native commit) writes the whole config
    await inputs[1].setValue('arch')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    expect(puts()[0]).toEqual([
      '/api/v1/projects/demo/metrics/settings',
      { method: 'PUT', body: { mode: 'auto', dims: [{ key: 'branch', class: 'identity' }, { key: 'arch', class: 'identity' }] } },
    ])
    // a mode pick is a change: written at once
    await w.find('[data-testid="mx-mode-strict"]').setValue(true)
    await flushPromises()
    expect(puts()).toHaveLength(2)
    expect(puts()[1]![1]).toEqual(expect.objectContaining({ body: { mode: 'strict', dims: [{ key: 'branch', class: 'identity' }, { key: 'arch', class: 'identity' }] } }))
    expect(toastsOf(w).map((t) => t.text)).toEqual([])
    w.unmount()
  })

  it('a row Add dim opens while a write is in flight stays when the write lands; the snapshot alone moves (the code review, item 4)', async () => {
    const STORED = { mode: 'off', dims: [{ key: 'branch', class: 'identity' }] }
    const pending: Array<() => void> = []
    apiMock.mockImplementation((_path: string, init?: { method?: string; body?: unknown }) =>
      init?.method === 'PUT'
        ? new Promise((resolve) => pending.push(() => resolve({ data: init.body })))
        : Promise.resolve({ data: STORED }))
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    const inputs = () => w.findAll('input[placeholder="Column name"]')
    // the stored row's key commits: PUT 1 in flight
    await inputs()[0]!.setValue('br')
    await flushPromises()
    expect(pending).toHaveLength(1)
    // Add dim while the write is in flight: an empty row opens
    await w.find('[data-testid="mx-add-dim"]').trigger('click')
    expect(inputs()).toHaveLength(2)
    // the write lands: the editor's rows stay the user's (the empty row is
    // still there, its note at the field); the response moves only the snapshot
    pending.shift()?.()
    await flushPromises()
    expect(inputs(), 'the row Add dim opened stays').toHaveLength(2)
    expect((inputs()[0]!.element as HTMLInputElement).value).toBe('br')
    expect(w.find('[data-testid="mx-dim-error-1"]').text()).toBe('Enter a column name to save this row.')
    // the snapshot is what was sent: the committed row alone is not dirty; the filled key's commit writes the list
    apiMock.mockImplementation((_path: string, init?: { method?: string; body?: unknown }) =>
      Promise.resolve({ data: init?.method === 'PUT' ? init.body : STORED }))
    await inputs()[1]!.setValue('arch')
    await flushPromises()
    const put = apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method === 'PUT').at(-1)
    expect((put![1] as { body: { mode: string; dims: unknown[] } }).body).toEqual({ mode: 'off', dims: [{ key: 'br', class: 'identity' }, { key: 'arch', class: 'identity' }] })
    w.unmount()
  })

  it('a dim with an empty key is never written: the error at the field, the last saved value standing; the filled key writes', async () => {
    stubApi({ '/metrics/settings': { data: { mode: 'off' } } })
    const w = mount(MetricsSettingsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="mx-add-dim"]').trigger('click')
    const empty = w.findAll('input[placeholder="Column name"]')[0]!
    // committing the empty key writes nothing; the field says so
    await empty.setValue('')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    expect(empty.attributes('aria-invalid')).toBe('true')
    expect(w.find('[data-testid="mx-dim-error-0"]').text()).toBe('Enter a column name to save this row.')
    // a mode pick while a row is invalid writes nothing either (the gate)
    await w.find('[data-testid="mx-mode-auto"]').setValue(true)
    await flushPromises()
    expect(puts()).toHaveLength(0)
    // the row removed: the gate opens and the held mode change writes
    await w.findAll('button[aria-label="Remove column"]')[0]!.trigger('click')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    expect(puts()[0]![1]).toEqual(expect.objectContaining({ body: { mode: 'auto', dims: [] } }))
    expect(w.find('[data-testid="mx-dim-error-0"]').exists()).toBe(false)
    w.unmount()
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

    // delete rides DELETE (ux-overhaul F4: the trash button arms the
    // T2 inline strip; its verb fires the DELETE)
    await w.findAll('[aria-label="Delete group"]')[0].trigger('click')
    await flushPromises()
    await w.find('[data-testid="fg-confirm-verb-g1"]').trigger('click')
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

    // Add hierarchy opens an empty one: nothing valid to write yet, and the
    // name field says so at the field (never a toast)
    expect(row.find('[data-testid="custom-grouping-hierarchy-name"]').attributes('aria-invalid')).toBe('true')
    expect(row.find('[data-testid="custom-grouping-hierarchy-error"]').text()).toContain('needs a name')
    const puts = () => apiMock.mock.calls.filter(
      ([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    ) as unknown as Array<[string, { body: { values: Record<string, unknown> } }]>
    expect(puts()).toHaveLength(0)
    // name it: the commit (setValue fires input + change) writes nothing yet: the levels are empty (the error moves to them)
    await row.find('[data-testid="custom-grouping-hierarchy-name"]').setValue('Platform tree')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    expect(row.find('[data-testid="custom-grouping-hierarchy-name"]').attributes('aria-invalid')).toBe('false')
    expect(row.find('[data-testid="custom-grouping-hierarchy-error"]').text()).toContain('filled levels')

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
    await flushPromises()
    // typing a level alone writes nothing (one level filled of two: still gated)
    expect(puts()).toHaveLength(0)
    // the level's commit (the field's blur) with the second level still empty writes nothing
    await acs[1]!.vm.$emit('update:value', 'subplatform')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    await acs[1]!.vm.$emit('blur')
    await flushPromises()
    // the commit of the last level writes: ONE PUT carrying the definitions AND the tab tokens — the
    // new hierarchy's token appended (visible by default); no Save hierarchies
    expect(w.find('[data-testid="custom-grouping-save"]').exists()).toBe(false)
    expect(puts()).toHaveLength(1)
    const body = puts()[0]![1].body.values
    expect(body.custom_groupings).toEqual([
      { id: 'platform-tree', name: 'Platform tree', icon: undefined, levels: ['platform', 'subplatform'] },
    ])
    expect(body.grouping_options).toEqual(['suites', 'custom:platform-tree'])
    expect(row.find('[data-testid="custom-grouping-hierarchy-error"]').exists()).toBe(false)
    w.unmount()
  })

  it('deleting a hierarchy writes at once: its definition AND its tab token drop in the same write', async () => {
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
    const put = apiMock.mock.calls.find(
      ([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT',
    )
    const body = (put![1] as { body: { values: Record<string, unknown> } }).body.values
    expect(body.custom_groupings).toEqual([])
    expect(body.grouping_options).toEqual(['suites']) // no stale token left behind
    w.unmount()
  })

  /** the form's surface with the round trip the test HOLDS: each PUT
   *  resolves when released (a change made while a write is in flight is
   *  held); `bodies` is what reached the wire, in order */
  function stubFormHeld(kv: { key: string; value: unknown }[]): { bodies: Array<{ values: Record<string, unknown> }>; release: () => void } {
    const pending: Array<() => void> = []
    const bodies: Array<{ values: Record<string, unknown> }> = []
    apiMock.mockImplementation((path: string, init?: { method?: string; body?: { values: Record<string, unknown> } }) => {
      if (path.includes('/settings/label-kinds')) return Promise.resolve(REGISTRY)
      if (path.includes('/report/settings')) return Promise.resolve({ data: { defaultGroupBy: 'suite' } })
      if (path.includes('/settings') && init?.method === 'PUT') {
        bodies.push(init.body!)
        return new Promise((resolve) => pending.push(() => resolve({ data: null })))
      }
      if (path.includes('/settings')) return Promise.resolve({ data: kv })
      if (path.includes('group-by')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] })
      return Promise.resolve({})
    })
    return { bodies, release: () => pending.shift()?.() }
  }
  const STORED_PLAT = [
    { key: 'grouping_options', value: ['suites', 'custom:plat'] },
    { key: 'custom_groupings', value: [
      { id: 'plat', name: 'Platform tree', levels: ['platform', 'subplatform'] },
    ] },
  ]

  it('an incomplete hierarchy committed while its rename is held behind a write in flight never reaches the wire (the code review, item 2)', async () => {
    const { bodies, release } = stubFormHeld(STORED_PLAT)
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // a tab move: PUT 1 in flight
    await w.find('[data-testid="report-tab-suites-down"]').trigger('click')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // the hierarchy is renamed: its write is held behind PUT 1
    const name = w.find('[data-testid="custom-grouping-plat-name"]')
    await name.setValue('Plat')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // the name is cleared and blurred: incomplete, the gate refuses it, nothing is enqueued
    await name.setValue('')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    expect(name.attributes('aria-invalid')).toBe('true')
    expect(w.find('[data-testid="custom-grouping-plat-error"]').text()).toContain('needs a name')
    // PUT 1 lands; the held write runs: the hierarchies are incomplete and
    // the tabs are already written, so it finds nothing to write
    release()
    await flushPromises()
    expect(bodies, 'the held write wrote nothing').toHaveLength(1)
    const written = bodies.map((b) => JSON.stringify(b.values.custom_groupings ?? []))
    for (const c of written) expect(c, 'the incomplete hierarchy never reaches the wire').not.toContain('"name":""')
    // the field keeps the user's text; the last saved value stands
    expect((name.element as HTMLInputElement).value).toBe('')
    w.unmount()
  })

  it('a hierarchies edit held behind a write in flight reaches the server when a later tab act replaces it as the held write (the code review, item 3)', async () => {
    const { bodies, release } = stubFormHeld(STORED_PLAT)
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // a tab move: PUT 1 in flight
    await w.find('[data-testid="report-tab-suites-down"]').trigger('click')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // the hierarchy is renamed: its write is held behind PUT 1
    await w.find('[data-testid="custom-grouping-plat-name"]').setValue('Plat')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // a tab add: the LAST held write wins, and it is the tab act's
    await w.find('[data-testid="report-tab-add-behaviors"]').trigger('click')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // PUT 1 lands; the held write runs: one PUT carrying BOTH edits
    release()
    await flushPromises()
    expect(bodies).toHaveLength(2)
    expect(bodies[1]!.values.custom_groupings, 'the rename reached the wire').toEqual([
      { id: 'plat', name: 'Plat', icon: undefined, levels: ['platform', 'subplatform'] },
    ])
    expect(bodies[1]!.values.grouping_options).toEqual(['custom:plat', 'suites', 'behaviors'])
    // the editor agrees with the server: nothing left dirty
    expect((w.find('[data-testid="custom-grouping-plat-name"]').element as HTMLInputElement).value).toBe('Plat')
    expect(w.find('[data-testid="custom-groupings-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-grouping-tabs-error"]').exists()).toBe(false)
    w.unmount()
  })
})
