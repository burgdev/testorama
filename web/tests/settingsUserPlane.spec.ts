/**
 * UserPlane spec: my preferences are READ-ONLY rows with clear buttons
 * (F1: the dead editor rows are retired; the app-set keys stay
 * visible); My sessions moved to its own My account section; the PAT
 * surface renders its honest 503 login-unavailable state in auth=none
 * (quiet, no mint button) and the full list/mint/reveal/revoke flow
 * when available.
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

describe('UserPlane — my preferences (read + forget, F1)', () => {
  it('renders the app-set keys as raw rows; no dead editors anywhere', async () => {
    stubApi({
      '/me/prefs': {
        data: [
          { key: 'badge_labels', value: ['platform'], updatedAt: 1, updatedBy: 'alice' },
          { key: 'custom_ui_thing', value: { nested: true }, updatedAt: 2, updatedBy: 'alice' },
        ],
      },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('badge_labels')
    expect(w.text()).toContain('alice')
    expect(w.text()).toContain('{"nested":true}')
    // F1: the theme/density/table_columns/default_project editors are
    // GONE (nothing consumed them) — no set-affordances, no selects
    expect(w.findAll('.setbtn').length).toBe(0)
    expect(w.findAllComponents(NSelect).length).toBe(0)
    expect(w.text()).not.toContain('Table density')
  })

  it('clearing a row issues DELETE /me/prefs/{key}', async () => {
    stubApi({
      '/me/prefs': { data: [{ key: 'badge_labels', value: ['platform'], updatedAt: 1, updatedBy: 'alice' }] },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="pref-clear-badge_labels"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith('/api/v1/me/prefs/badge_labels', expect.objectContaining({ method: 'DELETE' }))
  })

  it('no prefs at all: the honest empty line (never a table of ghosts)', async () => {
    stubApi({ '/me/prefs': { data: [] } })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="prefs-empty"]').exists()).toBe(true)
  })

  it('My sessions live in their OWN My account section now (W1 split)', async () => {
    stubApi({
      '/me/prefs': { data: [] },
      '/auth/sessions': { data: [] },
    })
    const w = mount(UserPlane, { props: { themeMode: 'system' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="sessions-unavailable"]').exists()).toBe(false)
    expect(w.text()).not.toContain('login sessions')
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

    // revoke (ux-overhaul F4: the button arms the T2 inline strip, the
    // strip's verb fires the DELETE)
    apiMock.mockResolvedValueOnce({ data: { id: 'k1', revoked: true } })
    await w.find('[data-testid="pat-revoke-k1"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pat-confirm-k1"]').exists()).toBe(true)
    await w.find('[data-testid="pat-confirm-verb-k1"]').trigger('click')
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
