/**
 * The preferences' account sections under auth none (fix-micro-2026-12-07,
 * the full UI review's item 45): the /preferences/tokens deep link
 * renders the tokens section with a one-line sign-in note instead of
 * silently swapping to Appearance, and the note is absent under any
 * other auth mode.
 *
 * The tokens section's agent guide link (fix-in-app-docs-links-origin,
 * P1a): signed in with the tokens read answered (the MCP hint renders
 * only then), the "agent guide" anchor resolves against the DOCS origin
 * through the registry's resolver (a site path bound as an href answered
 * the app's own 404) and opens a new tab under the app's off-site
 * convention; its words do not change.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'
import { routes } from '@/router/routes'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const PreferencesView = (await import('@/views/PreferencesView.vue')).default
const { useAuthStore } = await import('@/stores/auth')

const ANON = { data: { kind: 'anonymous', id: 'anon', name: 'anonymous', scopes: ['*'], projects: [] } }
const USER = {
  data: {
    user: { id: 'u1', login: 'alice', display_name: 'Alice', email: 'a@x', is_admin: false, created_at: 1 },
    global_admin: false,
    groups: [],
    projects: [],
  },
}

let router: Router

beforeEach(async () => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
  router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/preferences/tokens')
  await router.isReady()
})

async function mountPrefs(): Promise<VueWrapper> {
  // the auth probe runs at app boot in the real shell — the view only
  // reads its answer; drive it here (the store maps /me kind=anonymous
  // to status "anonymous", the auth-none signal the note keys on)
  const auth = useAuthStore()
  await auth.load()
  await flushPromises()
  const w = mount(PreferencesView, {
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

describe('/preferences/tokens and the sign-in note (item 45)', () => {
  it('under auth none the section renders with the note — no silent swap to Appearance', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(ANON)
      if (p.includes('/me/tokens')) {
        return Promise.reject(Object.assign(new Error('login is not active in auth mode none'), { status: 503, code: 'login-unavailable' }))
      }
      return Promise.resolve({ data: {} })
    })
    const w = await mountPrefs()
    const note = w.find('[data-testid="prefs-signin-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toBe('Sign in to use this section.')
    // the tokens section itself renders (its controls untouched — the
    // quiet guidance state under auth none), never Appearance instead
    expect(w.find('.prefs-pane').text()).toContain('Access tokens')
    // the URL keeps the reader's deep link
    expect(router.currentRoute.value.fullPath).toBe('/preferences/tokens')
    w.unmount()
  })

  it('the note is absent under any other auth mode (signed in: the plain section)', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(USER)
      if (p.includes('/me/tokens')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: {} })
    })
    const w = await mountPrefs()
    expect(w.find('[data-testid="prefs-signin-note"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('the tokens section\'s agent guide link (fix-in-app-docs-links-origin)', () => {
  it('signed in with the tokens read answered: the agent guide resolves against the docs origin and opens a new tab, its words unchanged', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p === '/api/v1/me') return Promise.resolve(USER)
      if (p.includes('/me/tokens')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: {} })
    })
    const w = await mountPrefs()
    // the hint renders only when the tokens read answered (never under auth none)
    const hint = w.find('.mcp-hint')
    expect(hint.exists()).toBe(true)
    const guide = hint.find('a')
    expect(guide.exists()).toBe(true)
    expect(guide.text()).toBe('agent guide')
    expect(guide.attributes('href')).toBe('https://burgdev.github.io/testorama/developers/mcp/')
    // the property as the DOM resolves it: absolute on the docs origin
    expect((guide.element as HTMLAnchorElement).href).toBe('https://burgdev.github.io/testorama/developers/mcp/')
    expect(guide.attributes('target')).toBe('_blank')
    expect(guide.attributes('rel')).toBe('noopener noreferrer')
    // the sentence's words are unchanged
    expect(hint.text()).toContain('See the agent guide.')
    // the site path alone is gone: no anchor on the page carries it
    expect(w.find('a[href="/developers/mcp/"]').exists()).toBe(false)
    w.unmount()
  })
})
