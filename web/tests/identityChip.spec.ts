/**
 * Identity chip spec (M2): the app-shell chip renders whoami-driven —
 * login session (the display name alone, and the menu: who, Preferences,
 * Settings, Sign out; fix-user-menu-name-only),
 * key bearer (keyed chip → Settings), auth=none anonymous (neutral chip,
 * NO sign-in door), and signed-out (the Sign in door).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {}, name: 'testruns', meta: {}, fullPath: '/projects/demo/testruns' }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/views/../App.vue')).default

const USER = { id: 'u1', login: 'alice', display_name: 'Alice Doe', email: 'a@x', is_admin: false, created_at: 1 }
const VIEWER = [{ project: 'demo', roles: ['viewer'], scopes: ['read:*'], bypasses_standing_filters: false }]

/** a signed-in profile: a viewer unless the case says otherwise */
const session = (user: Partial<typeof USER> = {}, admin = false) => ({
  data: { user: { ...USER, ...user }, global_admin: admin, groups: [], projects: VIEWER },
})

const mounted: Array<{ unmount: () => void }> = []

async function mountApp(me: unknown = session()) {
  apiMock.mockImplementation((p: string) => {
    if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (p === '/api/v1/me') return Promise.resolve(me)
    return Promise.resolve({ data: [] })
  })
  const w = mount(App, { attachTo: document.body })
  mounted.push(w)
  await flushPromises()
  return w
}

/** a viewport at or under 640: the bottom bar, and the cluster in its sheet */
function stubCompact() {
  const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
  const compact = mk(true)
  const narrow = mk(false)
  vi.stubGlobal('matchMedia', vi.fn((query: string) => (query.includes('max-width: 640px)') ? compact : narrow)))
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
  while (mounted.length) mounted.pop()!.unmount()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

// ── the menu, read from the document (the panel lives outside the app root) ──

const menu = () => document.querySelector<HTMLElement>('[role="menu"]')
const items = () => Array.from(menu()?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])
const item = (label: string) => items().find((e) => e.textContent?.trim() === label)!
/** the items and the separators, in document order */
const rows = () =>
  Array.from(menu()?.querySelectorAll<HTMLElement>('[role="menuitem"], [role="separator"]') ?? [])
    .map((e) => (e.getAttribute('role') === 'separator' ? '---' : e.textContent?.trim()))
const chipEl = () => document.querySelector<HTMLElement>('[data-testid="identity-chip"]')!

const focused = (what: string, el: () => Element | null | undefined) =>
  waitForFact(what, () => {
    expect(el()).toBeTruthy()
    expect(document.activeElement).toBe(el())
  })
const closed = (what: string) => waitForFact(what, () => expect(menu()).toBeNull())

function press(key: string): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })
  ;(document.activeElement ?? document.body).dispatchEvent(event)
  return event
}

describe('the identity trigger', () => {
  it('a login session: the trigger is the display name and nothing else', async () => {
    const w = await mountApp()
    const chip = w.find('[data-testid="identity-chip"]')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('Alice Doe')
    expect(chip.find('svg').exists()).toBe(false)
    expect(chip.attributes('title')).toBe('Alice Doe')
    expect(chip.attributes('aria-label')).toBeUndefined()
    expect(chip.attributes('aria-haspopup')).toBe('menu')
    expect(chip.attributes('aria-expanded')).toBe('false')
    expect(chip.classes()).toContain('tor-hit')
  })

  it('an empty display name gives the login handle, never the email or the id', async () => {
    const w = await mountApp(session({ login: 'ada', display_name: '', email: 'ada.l@example.test' }))
    expect(w.find('[data-testid="identity-chip"]').text()).toBe('ada')
  })
})

describe('the identity menu', () => {
  it('the head: the name, the email and the roles summary, none of them an item', async () => {
    await mountApp(session({}, true))
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    const line = (cls: string) => menu()!.querySelector(cls)?.textContent?.trim()
    expect(line('.idmenu-name')).toBe('Alice Doe')
    expect(line('.idmenu-email')).toBe('a@x')
    expect(line('.idmenu-roles')).toBe('Admin · all projects')
    expect(chipEl().getAttribute('aria-expanded')).toBe('true')
    expect(menu()!.getAttribute('aria-label')).toBe('Signed in as Alice Doe, a@x')
  })

  it('an account without an email: no email line, and the label ends with the name', async () => {
    await mountApp(session({ email: '' }))
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    expect(menu()!.querySelector('.idmenu-email')).toBeNull()
    expect(menu()!.getAttribute('aria-label')).toBe('Signed in as Alice Doe')
    expect(menu()!.querySelector('.idmenu-roles')?.textContent?.trim()).toBe('Viewer on 1 project')
  })

  it('with the settings capability: Preferences, Settings, one separator, Sign out', async () => {
    await mountApp(session({}, true))
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    expect(rows()).toEqual(['Preferences', 'Settings', '---', 'Sign out'])
    expect(items().map((e) => e.getAttribute('tabindex'))).toEqual(['-1', '-1', '-1'])
  })

  it('a viewer: Preferences, one separator, Sign out', async () => {
    await mountApp()
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    expect(rows()).toEqual(['Preferences', '---', 'Sign out'])
  })

  it('an item runs its verb and closes the menu', async () => {
    await mountApp()
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    item('Preferences').click()
    expect(pushMock).toHaveBeenCalledWith({ name: 'preferences' })
    await closed('the menu closes on a pick')
  })
})

describe('the identity menu by keyboard', () => {
  it('Down on the trigger opens with focus on the first item; the arrows, End and Home walk', async () => {
    await mountApp(session({}, true))
    chipEl().focus()
    press('ArrowDown')
    await focused('Down opens on the first item', () => item('Preferences'))
    press('ArrowDown')
    expect(document.activeElement).toBe(item('Settings'))
    press('End')
    expect(document.activeElement).toBe(item('Sign out'))
    press('ArrowDown')
    expect(document.activeElement).toBe(item('Sign out'))
    press('ArrowUp')
    expect(document.activeElement).toBe(item('Settings'))
    press('Home')
    expect(document.activeElement).toBe(item('Preferences'))
  })

  it('Up on the trigger opens with focus on the last item', async () => {
    await mountApp(session({}, true))
    chipEl().focus()
    press('ArrowUp')
    await focused('Up opens on the last item', () => item('Sign out'))
    press('Home')
    expect(document.activeElement).toBe(item('Preferences'))
  })

  it.each(['Preferences', 'Settings', 'Sign out'])('Tab from %s closes the menu and lands on the theme toggle', async (from) => {
    await mountApp(session({}, true))
    chipEl().click()
    await focused('the first item holds focus', () => item('Preferences'))
    item(from).focus()
    press('Tab')
    expect(document.activeElement).toBe(document.querySelector('.theme-toggle'))
    await closed('Tab closes the menu')
  })

  it('Escape closes the menu and returns focus to the trigger', async () => {
    await mountApp()
    chipEl().focus()
    press('ArrowDown')
    await focused('Down opens on the first item', () => item('Preferences'))
    press('Escape')
    await closed('Escape closes the menu')
    await focused('focus returns to the trigger', chipEl)
  })

  it('inside the More sheet one Escape closes one layer: the menu, then the sheet', async () => {
    stubCompact()
    await mountApp()
    document.querySelector<HTMLElement>('[data-testid="bottombar-more"]')!.click()
    const sheetChip = () => document.querySelector<HTMLElement>('.more-extra [data-testid="identity-chip"]')
    await waitForFact('the sheet carries the trigger', () => expect(sheetChip()).toBeTruthy())
    const expanded = () => document.querySelector('[data-testid="bottombar-more"]')!.getAttribute('aria-expanded')
    sheetChip()!.focus()
    press('ArrowDown')
    await focused('Down opens on the first item', () => item('Preferences'))
    press('Escape')
    await closed('the first Escape closes the menu')
    expect(expanded(), 'the sheet stays open').toBe('true')
    await focused('focus returns to the trigger in the sheet', sheetChip)
    press('Escape')
    await waitForFact('the second Escape closes the sheet', () => expect(expanded()).toBe('false'))
  })
})

describe('the other identity chips (App shell)', () => {
  it('a key bearer renders the keyed chip (identity → Settings)', async () => {
    const w = await mountApp()
    // swap the whoami answer to the flat principal, reload
    const { useAuthStore } = await import('@/stores/auth')
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.resolve({ data: { kind: 'key', id: 'k1', name: 'ci-laptop', scopes: ['read:*'], projects: ['demo'] } })
      return Promise.resolve({ data: [] })
    })
    const auth = useAuthStore()
    await auth.load()
    await flushPromises()
    expect(auth.status).toBe('principal')
    const keyed = w.find('[data-testid="user-chip"]')
    expect(keyed.exists()).toBe(true)
    expect(w.find('[data-testid="identity-chip"]').exists()).toBe(false)
  })

  it('auth=none renders the neutral anonymous chip — and NO sign-in door', async () => {
    const w = await mountApp()
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
      return Promise.resolve({ data: [] })
    })
    const { useAuthStore } = await import('@/stores/auth')
    await useAuthStore().load()
    await flushPromises()
    expect(w.find('[data-testid="user-chip"]').exists()).toBe(true)
    expect(w.find('[data-testid="signin-chip"]').exists()).toBe(false)
    expect(w.text()).not.toContain('Sign in')
  })

  it('signed out (401 whoami) renders the Sign in door → /login', async () => {
    const w = await mountApp()
    apiMock.mockImplementation((p: string) => {
      if (p.startsWith('/api/v1/projects')) return Promise.resolve({ data: [] })
      if (p === '/api/v1/me') return Promise.reject(Object.assign(new Error('login required'), { status: 401 }))
      return Promise.resolve({ data: [] })
    })
    const { useAuthStore } = await import('@/stores/auth')
    await useAuthStore().load()
    await flushPromises()
    const signin = w.find('[data-testid="signin-chip"]')
    expect(signin.exists()).toBe(true)
    await signin.trigger('click')
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'login' }))
  })
})
