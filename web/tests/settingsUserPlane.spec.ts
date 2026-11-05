/**
 * UserPlane spec (M1): my preferences render server-side and commit via
 * PUT /me/prefs (typed editors), clear via DELETE; the PAT surface
 * renders its honest 503 login-unavailable state in auth=none (quiet,
 * no mint button) and the full list/mint/reveal/revoke flow when
 * available.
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

const UserPlane = (await import('@/components/settings/UserPlane.vue')).default
const MyTokens = (await import('@/components/settings/MyTokens.vue')).default
const { useToastStore } = await import('@/stores/toast')

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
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

describe('UserPlane — my preferences', () => {
  it('renders the known pref keys + extra keys raw, with updated-by provenance', async () => {
    stubApi({
      '/me/prefs': {
        data: [
          { key: 'theme', value: 'dark', updatedAt: 1, updatedBy: 'alice' },
          { key: 'custom_ui_thing', value: { nested: true }, updatedAt: 2, updatedBy: 'alice' },
        ],
      },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('theme')
    expect(w.text()).toContain('Dark')
    expect(w.text()).toContain('alice')
    expect(w.text()).toContain('custom_ui_thing')
    expect(w.text()).toContain('{"nested":true}')
    // set VALUE EDITORS must actually render for unset keys — the
    // runtime-compiler KvEditors bug shipped invisible editors (critic
    // round 1, BLOCKER 3): pin the visible affordances, not just the keys.
    // P1-8 (one source): default_group_by is gone from the KV plane and
    // enum keys are selects — the one dashed set-affordance left is
    // table_columns (the list editor)
    const setbtns = w.findAll('.setbtn')
    expect(setbtns.length).toBe(1) // table_columns (default_project is a select now)
    expect(setbtns.map((b) => b.text())).toContain('unset: click to set')
    // the enum keys render SELECTS (one control per column)
    expect(w.findAll('.n-select').length).toBeGreaterThanOrEqual(2) // density, default_project (theme pref retired: local-only, P2)
  })

  it('choosing a density value commits PUT /me/prefs with the picked value (P1-8: select, not cycle)', async () => {
    stubApi({
      '/me/prefs': { data: [{ key: 'density', value: 'comfortable', updatedAt: 1, updatedBy: 'alice' }] },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    const density = w.findAllComponents(NSelect).find((s) => s.attributes('data-testid') === 'pref-density')!
    density.vm.$emit('update:value', 'compact')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/me/prefs', {
      method: 'PUT',
      body: { values: { density: 'compact' } },
    })
  })

  it('clearing a select (null) issues DELETE /me/prefs/{key} — unset is a first-class direction', async () => {
    stubApi({
      '/me/prefs': { data: [{ key: 'density', value: 'comfortable', createdAt: 1 }] },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    const density = w.findAllComponents(NSelect).find((s) => s.attributes('data-testid') === 'pref-density')!
    density.vm.$emit('update:value', null)
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/me/prefs/density', expect.objectContaining({ method: 'DELETE' }))
  })

  it('clearing a pref issues DELETE /me/prefs/{key}', async () => {
    stubApi({
      '/me/prefs': { data: [{ key: 'density', value: 'compact', updatedAt: 1, updatedBy: 'alice' }] },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="pref-clear-density"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/me/prefs/density', expect.objectContaining({ method: 'DELETE' }))
  })
})

describe('MyTokens — PAT surface', () => {
  it('auth=none 503 renders the quiet guidance state, no mint button', async () => {
    const err = Object.assign(new Error('login is not active in auth mode none'), {
      status: 503,
      code: 'login-unavailable',
    })
    apiMock.mockRejectedValue(err)
    const w = mount(MyTokens, { attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="pat-unavailable"]').exists()).toBe(true)
    expect(w.text()).toContain('need a login session')
    expect(w.find('[data-testid="pat-mint-open"]').exists()).toBe(false)
  })

  it('lists tokens (never key material), mints → one-time reveal → revoke', async () => {
    stubApi({
      '/me/tokens': {
        data: [
          { id: 'k1', name: 'ci-laptop', prefix: 'tor_ab12', scopes: ['read:*'], projects: ['demo'], created_at: 1, revoked: false },
        ],
      },
    })
    const w = mount(MyTokens, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('ci-laptop')
    expect(w.text()).toContain('tor_ab12')
    expect(w.text()).not.toContain('tor_full_secret') // never key material

    // mint: name + scope refusal honesty lives server-side; happy path here
    apiMock.mockResolvedValueOnce({
      data: { id: 'k2', name: 'testo-mcp', prefix: 'tor_cd34', scopes: ['read:*'], projects: [], created_at: 2, revoked: false },
      token: 'tor_full_secret_never_shown_again',
    })
    await w.find('[data-testid="pat-mint-open"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement).value = 'testo-mcp'
    ;(document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement).dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="pat-mint-submit"]') as HTMLButtonElement).click()
    await flushPromises()
    // the one-time reveal shows the plaintext exactly once
    expect(document.querySelector('[data-testid="pat-reveal"]')?.textContent).toContain('tor_full_secret')

    // revoke
    apiMock.mockResolvedValueOnce({ data: { id: 'k1', revoked: true } })
    await w.find('[data-testid="pat-revoke-k1"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/me/tokens/k1', expect.objectContaining({ method: 'DELETE' }))
  })

  it('a mint refusal (scope beyond your own) surfaces the server message verbatim', async () => {
    stubApi({ '/me/tokens': { data: [] } })
    const w = mount(MyTokens, { attachTo: document.body })
    await flushPromises()
    apiMock.mockRejectedValueOnce(new Error('scope beyond your own: settings:write'))
    await w.find('[data-testid="pat-mint-open"]').trigger('click')
    await flushPromises()
    ;(document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement).value = 'x'
    ;(document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement).dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="pat-mint-submit"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(document.querySelector('[data-testid="pat-reveal"]')).toBeNull()
    // the toast bus carries the server's refusal verbatim (ToastStack lives
    // in the app shell, not under this mount — assert the store state)
    const toast = useToastStore()
    expect(toast.toasts.some((t) => t.kind === 'error' && t.text.includes('scope beyond your own'))).toBe(true)
  })
})
