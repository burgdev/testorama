/**
 * AF-2 (fix-mobile-report-regressions): the prefs boot flip-flop. On a
 * sign-in the owner swap empties the mirror (mirrorBucket(user:…)); the
 * theme composable ADOPTED the registry default (`system`) and its
 * local→store watcher wrote that adoption back as a PENDING pref, so
 * hydration's rule 1 (pending wins) pushed `system` over the account's
 * server `dark`. The law: a value adopted from the store is never a pick —
 * sign in with a server `dark` → the theme is dark, no PUT carries theme.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { flushPromises } from '@vue/test-utils'

const apiMock = vi.fn()
vi.mock('@/api/client', () => {
  class ApiError extends Error {
    status: number
    constructor(status: number, message: string) {
      super(message)
      this.status = status
    }
  }
  return { api: (...a: unknown[]) => apiMock(...a), ApiError, storedKey: () => '', storeKey: () => {} }
})

const USER = { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } }

function themePuts(): unknown[] {
  return apiMock.mock.calls
    .filter(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    .map(([, o]) => (o as { body: { values: Record<string, unknown> } }).body.values)
    .filter((v) => 'theme' in v)
}

beforeEach(() => {
  localStorage.clear()
  apiMock.mockReset()
  vi.resetModules()
})

describe('AF-2 — sign-in with a server theme never pushes the default over it', () => {
  it('the account dark survives the owner swap: theme is dark, no PUT carries theme', async () => {
    setActivePinia(createPinia())
    const auth = (await import('@/stores/auth')).useAuthStore()
    auth.status = 'unknown' as never
    const { usePrefsStore } = await import('@/stores/prefs')
    const prefs = usePrefsStore()
    prefs.reboot()
    // the theme composable is connected BEFORE the sign-in lands (the
    // app shell calls useTheme() at boot)
    const { useTheme } = await import('@/composables/useTheme')
    const theme = useTheme()
    await flushPromises()
    expect(theme.mode.value).toBe('system')

    apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
      if (path === '/api/v1/me/prefs' && !opts?.method) return Promise.resolve({ data: [{ key: 'theme', value: 'dark' }] })
      return Promise.resolve({ data: {} })
    })
    prefs.ensureStarted()
    auth.status = 'user' as never
    auth.profile = USER as never
    await flushPromises()
    await prefs.whenSettled()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 500)) // past the 400ms coalesce window

    expect(prefs.get('theme')).toBe('dark')
    expect(theme.mode.value).toBe('dark')
    expect(themePuts(), 'no PUT may carry the adopted default').toEqual([])
  })

  it('a real user pick still writes (the echo guard swallows adoptions only)', async () => {
    setActivePinia(createPinia())
    const { usePrefsStore } = await import('@/stores/prefs')
    const prefs = usePrefsStore()
    prefs.reboot()
    const { useTheme } = await import('@/composables/useTheme')
    const theme = useTheme()
    theme.set('dark')
    await flushPromises()
    expect(prefs.get('theme')).toBe('dark')
  })
})
