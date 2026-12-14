/**
 * AppLanding (add-dashboard-refactoring §1.3): the `/` resolver — the
 * app opens on DASHBOARDS and the project resolves start_page pref →
 * last visited → first known → the projects overview. This spec drives
 * the four resolution steps against the tiny real component.
 *
 * THE WORLD (openspec fix-web-red-set, lane U: the six rows brought to
 * the component's truth, the move landed in 01082288, the preferences
 * foundation): the resolver reads the start page and the per-browser
 * last-project record through the preferences store (AppLanding.vue:47
 * `prefs.get('start_page')`, :53 `prefs.lastProject`), and waits out
 * the pref plane first (:41 `prefs.whenSettled()`), which parks on the
 * auth probe until it answers (prefs.ts:391). In the product App.vue
 * kicks that probe right after this view mounts (App.vue:695); mounted
 * alone, the view parks forever unless the spec kicks it the same way.
 * So each test writes its world through the mount's own stores BEFORE
 * the mount, mounts, kicks the probe as App.vue does, and waits for the
 * fact (the replace) through waitForFact (helpers/stableFact.ts: no
 * oracle reads an instant behind a fixed number of flushes). The route
 * names are routes.ts's: `dashboard` is the Projects overview (:96) and
 * `dashboards` the project's shell (:161).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {}, name: 'landing', meta: {}, fullPath: '/' }),
  useRouter: () => ({ replace: replaceMock, push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

const projectsStore = { items: [{ id: 'first-project' }], load: vi.fn(async () => {}) }
vi.mock('@/stores/projects', () => ({
  useProjectsStore: () => projectsStore,
}))

const AppLanding = (await import('@/views/AppLanding.vue')).default

/** the anonymous probe answer (auth=none installs): who /api/v1/me
 *  resolves as, swapped per test */
const ANONYMOUS = { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] }
let meProfile: unknown = ANONYMOUS
/** what the server's pref rows answer (the account hydration's GET) */
let prefsAnswer: () => Promise<unknown> = () => Promise.resolve({ data: [] })
/** the mount's own Pinia: the stores the resolver reads are written
 *  through THIS instance (design 2's second clause) */
let pinia: Pinia

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  meProfile = ANONYMOUS
  prefsAnswer = () => Promise.resolve({ data: [] })
  apiMock.mockReset()
  replaceMock.mockReset()
  projectsStore.items = [{ id: 'first-project' }]
  projectsStore.load.mockClear()
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** mount the resolver and kick the auth probe the way App.vue does once
 *  the view is mounted (App.vue:695 `Promise.all([projects.load(),
 *  auth.load()])`); the fact awaited is the replace */
async function mountLanding() {
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/me') return Promise.resolve({ data: meProfile })
    if (path === '/api/v1/me/prefs') return prefsAnswer()
    return Promise.resolve({ data: [] })
  })
  const w = mount(AppLanding, { attachTo: document.body, global: { plugins: [pinia] } })
  void useAuthStore(pinia).load()
  await waitForFact('the landing replaced onto its route', () => expect(replaceMock).toHaveBeenCalled())
  return w
}

describe('AppLanding — the opening route (§1.3)', () => {
  it('step 1: the start_page pref pins the project (validated against the known list)', async () => {
    // the pin is NOT the first known project: it must win on its own
    projectsStore.items = [{ id: 'other' }, { id: 'pinned' }]
    usePrefsStore(pinia).set('start_page', 'pinned')
    const w = await mountLanding()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'pinned' } })
    w.unmount()
  })

  it('step 1b: a STALE pref (deleted project / revoked grant) falls through, never a dead route', async () => {
    // a pin the known list no longer holds: the next step (the first
    // known project) answers, never a replace onto a dead route
    usePrefsStore(pinia).set('start_page', 'ghost')
    const w = await mountLanding()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'first-project' } })
    w.unmount()
  })

  it('step 2: no pref → the remembered last project (validated)', async () => {
    // the record is NOT the first known project: it must win on its own
    projectsStore.items = [{ id: 'first-project' }, { id: 'recent' }]
    // the navigation memory is the device bucket record (prefs.ts
    // LAST_PROJECT_KEY), written the way App.vue writes it on every
    // project entry: setLastProject
    usePrefsStore(pinia).setLastProject('recent')
    const w = await mountLanding()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'recent' } })
    w.unmount()
  })

  it('step 3: no pref, no history → the first known project', async () => {
    const w = await mountLanding()
    expect(projectsStore.load).toHaveBeenCalled()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'first-project' } })
    w.unmount()
  })

  it('step 4: an empty install lands on the projects overview', async () => {
    projectsStore.items = []
    const w = await mountLanding()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboard' })
    w.unmount()
  })

  it('unreadable prefs fall through to the local steps (never a dead end)', async () => {
    projectsStore.items = [{ id: 'first-project' }, { id: 'recent' }]
    usePrefsStore(pinia).setLastProject('recent')
    // a signed-in user whose pref plane cannot be read (offline, a 5xx):
    // the hydration keeps the bucket and answers offline (prefs.ts
    // hydrate's catch), the plane settles all the same, and the
    // resolver's local guesses stand (AppLanding.vue:39: a blip keeps
    // the local guesses, never blocks)
    meProfile = { kind: 'user', user: { id: 'u1', login: 'tobias', display_name: 'Tobias Q' } }
    prefsAnswer = () => Promise.reject(new Error('503'))
    const w = await mountLanding()
    expect(usePrefsStore(pinia).status).toBe('offline')
    expect(replaceMock).toHaveBeenCalledWith({ name: 'dashboards', params: { spaceId: 'general', project: 'recent' } })
    w.unmount()
  })
})
