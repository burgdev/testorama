/**
 * Runtime-settings section spec (IA rework, was AdminPlane): list (secret-typed rows render
 * write-only, never their value), upsert + delete via the global API,
 * template vars with locked rows read-only + the env allowlist, the
 * vars-file error notice, and the users-&-groups entry card (M3 fills
 * the surface — M1 shows no dead link).
 *
 * The sonnet code review of round 1, item 3 (fix round 2): the write
 * queue keeps the LAST held write, and `writeRow(name)` carried only its
 * own row's draft, so of rows a, b, c committed within one round trip,
 * b's edit (its held write replaced by c's) never reached the server.
 * The write composes its body from EVERY dirty draft when it runs.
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

  it('a committed var PUTs the full editable set at once (autosave, design 10: no var-save; locked rows ride along server-side)', async () => {
    const w = mount(TemplateVarsEditor, { attachTo: document.body })
    await flushPromises()
    // the pending-state grammar is gone
    expect(w.find('[data-testid="var-save-base_url"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/\bSave\b|unsaved/)
    const valueInputs = w.findAll('input[aria-label^="Value of"]')
    // typing alone never writes: the value commits on its change (blur or Enter)
    ;(valueInputs[0]!.element as HTMLInputElement).value = 'https://qa.'
    await valueInputs[0]!.trigger('input')
    await flushPromises()
    expect(apiMock.mock.calls.find(([p, o]) => p === '/api/v1/config/vars' && (o as { method?: string })?.method === 'PUT')).toBeUndefined()
    // setValue fires input + change: the native commit
    await valueInputs[0]!.setValue('https://qa.example')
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

  it('rows a, b, c committed within one round trip all reach the server (the code review, item 3: the held write composes from every dirty draft)', async () => {
    // the server's list, the read echoing what the last PUT wrote
    let server = [
      { name: 'a', value: '1', description: '', locked: false },
      { name: 'b', value: '2', description: '', locked: false },
      { name: 'c', value: '3', description: '', locked: false },
    ]
    const pending: Array<() => void> = []
    const bodies: Array<{ vars: { name: string; value: string }[] }> = []
    apiMock.mockImplementation((path: string, init?: { method?: string; body?: { vars: typeof server } }) => {
      if (path === '/api/v1/config/vars' && init?.method === 'PUT') {
        bodies.push(init.body!)
        return new Promise((resolve) => pending.push(() => {
          server = init.body!.vars
          resolve({ data: { vars: server, env: [] } })
        }))
      }
      if (path === '/api/v1/config/vars') return Promise.resolve({ data: { vars: server, env: [] } })
      return Promise.resolve({})
    })
    const w = mount(TemplateVarsEditor, { attachTo: document.body })
    await flushPromises()
    const value = (name: string) => w.find(`input[aria-label="Value of ${name}"]`)
    const puts = () => bodies.map((b) => b.vars.map((v) => `${v.name}=${v.value}`).join(','))
    // a commits: PUT 1 in flight
    await value('a').setValue('A')
    await flushPromises()
    expect(puts()).toEqual(['a=A,b=2,c=3'])
    // b commits: held behind PUT 1
    await value('b').setValue('B')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // c commits: the LAST held write wins
    await value('c').setValue('C')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // PUT 1 lands; the held write runs
    pending.shift()?.()
    await flushPromises()
    expect(bodies).toHaveLength(2)
    // every row's edit reached the wire: b's rode the write c's commit held
    expect(puts()[1]).toBe('a=A,b=B,c=C')
    // the editor agrees with the server: no row left dirty, no error
    expect((value('b').element as HTMLInputElement).value).toBe('B')
    expect(w.find('[data-testid^="var-error-"]').exists()).toBe(false)
    w.unmount()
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

describe('Item 4 (fix-product-follow-ups-batch-3): P11 GlobalSettingsSection & P12 TemplateVarsEditor Enter composition guards', () => {
  it('P11: GlobalSettingsSection name & value inputs ignore isComposing, keyCode 229, and defaultPrevented Enter; real Enter upserts once and marks defaultPrevented', async () => {
    for (const label of ['New setting name', 'New setting value'] as const) {
      apiMock.mockClear()
      const w = mount(GlobalSettingsSection, { attachTo: document.body })
      await flushPromises()
      await w.find('input[aria-label="New setting name"]').setValue('ui.ime')
      await w.find('input[aria-label="New setting value"]').setValue('compact')
      const el = w.find(`input[aria-label="${label}"]`).element as HTMLInputElement
      apiMock.mockClear()

      const puts = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PUT')

      const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
      el.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(imeEv.defaultPrevented, `${label}: isComposing Enter stays unprevented`).toBe(false)

      const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
      Object.defineProperty(wkEv, 'keyCode', { value: 229 })
      el.dispatchEvent(wkEv)
      await flushPromises()
      expect.soft(wkEv.defaultPrevented, `${label}: keyCode 229 Enter stays unprevented`).toBe(false)

      const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await flushPromises()
      expect.soft(puts(), `${label}: zero PUTs under guarded Enters`).toHaveLength(0)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      el.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, `${label}: real Enter marks defaultPrevented`).toBe(true)
      expect(puts(), `${label}: real Enter upserts once`).toHaveLength(1)
      w.unmount()
    }
  })

  it('P12: TemplateVarsEditor name, value & note inputs ignore isComposing, keyCode 229, and defaultPrevented Enter; real Enter adds once and marks defaultPrevented', async () => {
    for (const label of ['New variable name', 'New variable value', 'New variable note'] as const) {
      apiMock.mockClear()
      const w = mount(TemplateVarsEditor, { attachTo: document.body })
      await flushPromises()
      await w.find('input[aria-label="New variable name"]').setValue('ci_url')
      await w.find('input[aria-label="New variable value"]').setValue('https://example.test')
      await w.find('input[aria-label="New variable note"]').setValue('note')
      const el = w.find(`input[aria-label="${label}"]`).element as HTMLInputElement
      apiMock.mockClear()

      const puts = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PUT')

      const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
      el.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(imeEv.defaultPrevented, `${label}: isComposing Enter stays unprevented`).toBe(false)

      const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
      Object.defineProperty(wkEv, 'keyCode', { value: 229 })
      el.dispatchEvent(wkEv)
      await flushPromises()
      expect.soft(wkEv.defaultPrevented, `${label}: keyCode 229 Enter stays unprevented`).toBe(false)

      const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await flushPromises()
      expect.soft(puts(), `${label}: zero PUTs under guarded Enters`).toHaveLength(0)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      el.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, `${label}: real Enter marks defaultPrevented`).toBe(true)
      expect(puts(), `${label}: real Enter writes once`).toHaveLength(1)
      w.unmount()
    }
  })
})
