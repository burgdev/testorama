/**
 * Runtime-settings section spec (IA rework, was AdminPlane): list (secret-typed rows render
 * write-only, never their value), upsert + delete via the global API,
 * template vars with locked rows read-only + the env allowlist, the
 * vars-file error notice, and the users-&-groups entry card (M3 fills
 * the surface — M1 shows no dead link).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const GlobalSettingsSection = (await import('@/components/settings/GlobalSettingsSection.vue')).default
const GlobalRequirementsSources = (await import('@/components/settings/GlobalRequirementsSources.vue')).default
const TemplateVarsEditor = (await import('@/components/settings/TemplateVarsEditor.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

const SETTINGS_LIST = {
  data: [
    { name: 'ui.theme', secret: false, has_value: true, value: 'dark', updated_at: 1, updated_by: 'ci' },
    { name: 'notify.smtp.token', secret: true, has_value: true, updated_at: 2, updated_by: 'ci' },
  ],
}

// NOTE: the real wire envelops this doc: {"data": {vars, env}} — the
// mock mirrors the wire, not the component's wish (the envelope bug
// shipped because an early mock skipped it).
const VARS_DOC = {
  data: {
    vars: [
      { name: 'base_url', value: 'https://ci.example', description: 'link base', locked: false },
      { name: 'pinned', value: 'from-env', locked: true },
    ],
    env: ['HOME', 'CI'],
  },
}

beforeEach(() => {
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/settings') return Promise.resolve(SETTINGS_LIST)
    if (path === '/api/v1/config/vars') return Promise.resolve(VARS_DOC)
    return Promise.resolve({})
  })
})

describe('GlobalSettingsSection — runtime settings', () => {
  it('lists settings; secret rows show write-only, never the value', async () => {
    const w = mount(GlobalSettingsSection, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('ui.theme')
    expect(w.text()).toContain('dark')
    expect(w.text()).toContain('notify.smtp.token')
    expect(w.text()).toContain('write-only')
    expect(w.text()).not.toContain('the-secret-value')
  })

  it('upserts through PUT /api/v1/settings and reloads', async () => {
    const w = mount(GlobalSettingsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('input[aria-label="New setting name"]').setValue('ui.density')
    await w.find('input[aria-label="New setting value"]').setValue('compact')
    await w.find('[data-testid="global-upsert"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/settings', {
      method: 'PUT',
      body: { name: 'ui.density', value: 'compact', secret: false },
    })
  })

  it('a secret-shaped name forces the write-only checkbox', async () => {
    const w = mount(GlobalSettingsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('input[aria-label="New setting name"]').setValue('notify.token')
    expect(w.text()).toContain('forced: the name looks secret-shaped')
    await w.find('input[aria-label="New setting value"]').setValue('x')
    await w.find('[data-testid="global-upsert"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/settings' && (o as { method?: string })?.method === 'PUT')
    expect(call?.[1]).toEqual(expect.objectContaining({ body: { name: 'notify.token', value: 'x', secret: true } }))
  })

  it('deletes a setting after confirm', async () => {
    const w = mount(GlobalSettingsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="global-del-ui.theme"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="global-confirm-verb-ui.theme"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/settings/ui.theme', expect.objectContaining({ method: 'DELETE' }))
  })
})

describe('Integrations — template variables (TemplateVarsEditor, mounted directly)', () => {
  it('renders editable + locked rows, the env allowlist chips', async () => {
    const w = mount(TemplateVarsEditor, { attachTo: document.body })
    await flushPromises()
    // locked row is visible, read-only, badged
    expect(w.find('[data-testid="var-locked-pinned"]').text()).toBe('locked')
    expect(w.text()).toContain('from-env')
    // the env allowlist renders as {env.*} chips
    expect(w.text()).toContain('{env.HOME}')
  })

  it('saving a var PUTs the full editable set (locked rows ride along server-side)', async () => {
    const w = mount(TemplateVarsEditor, { attachTo: document.body })
    await flushPromises()
    const valueInputs = w.findAll('input[aria-label^="Value of"]')
    await valueInputs[0].setValue('https://qa.example')
    await w.find('[data-testid="var-save-base_url"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/config/vars' && (o as { method?: string })?.method === 'PUT')
    expect(call?.[1]).toEqual(
      expect.objectContaining({
        body: {
          vars: [
            { name: 'base_url', value: 'https://qa.example', description: 'link base' },
            { name: 'pinned', value: 'from-env', description: '' },
          ],
        },
      }),
    )
  })

  it('shows the vars-file error notice when present (visible, not fatal)', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/config/vars')
        return Promise.resolve({ data: { vars: [], env: [], vars_file_error: 'TESTORAMA_VARS_FILE: permission denied' } })
      return Promise.resolve(SETTINGS_LIST)
    })
    const w = mount(TemplateVarsEditor, { attachTo: document.body })
    await flushPromises()
    expect(w.find('.fileerr').text()).toContain('permission denied')
  })
})

describe('GlobalRequirementsSources — the global base list (W4)', () => {
  const LIST = {
    data: [
      { id: 'g1', name: 'Requirements', labelName: 'requirement', linkType: '', keyPattern: 'REQ-\\d+', urlTemplate: '', enabled: true, position: 0, updatedAt: 1, updatedBy: 'admin' },
      { id: 'g2', name: 'PRs', labelName: 'pr', linkType: 'issue', keyPattern: '#\\d+', urlTemplate: 'https://git/pr/{g0}', enabled: false, position: 1, updatedAt: 2, updatedBy: 'admin' },
    ],
  }

  it('lists the base list; disabled rows dim with the count note (projects never edit these)', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/config/requirements-sources') return Promise.resolve(LIST)
      return Promise.resolve({})
    })
    const w = mount(GlobalRequirementsSources, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('Requirements')
    expect(w.text()).toContain('PRs')
    expect(w.text()).toContain('1 disabled source hides from every project')
    expect(w.text()).toContain('they never edit these rows')
    w.unmount()
  })

  it('creates a global source through POST /config/requirements-sources', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/config/requirements-sources') return Promise.resolve(LIST)
      return Promise.resolve({})
    })
    const w = mount(GlobalRequirementsSources, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="greq-source-add"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="greq-source-name"]').setValue('Change requests')
    await w.find('[data-testid="greq-source-create"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/config/requirements-sources', expect.objectContaining({
      method: 'POST',
      body: expect.objectContaining({ name: 'Change requests', labelName: 'requirement' }),
    }))
    w.unmount()
  })

  it('the empty state names the inheritance model (projects start from their own adds)', async () => {
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/config/requirements-sources') return Promise.resolve({ data: [] })
      return Promise.resolve({})
    })
    const w = mount(GlobalRequirementsSources, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('No global sources')
    w.unmount()
  })
})
