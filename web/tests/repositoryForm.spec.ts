/**
 * RepositoryForm specs (openspec add-project-git-link, design §6.1,
 * tasks 6.1–6.2): the Settings page's Links topic at the project scope
 * — the heading and help sentence verbatim, the Provider select and
 * the Repository address field, the pair's autosave law, the refused
 * write's verbatim message + aria-invalid control, the read-only
 * fail-closed gate, and the mount AHEAD of the standing guidance.
 *
 * Pins W1–W4 with the red variants W1a–W4b:
 *   W1  the Links topic at project scope mounts repo-form with its
 *       heading, help sentence, provider and address, ahead of the
 *       standing guidance            W1a mounted at the wrong scope/topic
 *   W2  the pair saves together: one PUT with the pair; an incomplete
 *       pair sends nothing; a keystroke sends nothing; the mock's
 *       normalized pair fills the field
 *                                      W2a a half-pair write
 *                                      W2b a per-keystroke write
 *   W3  a refused write: the server's message verbatim in the alert,
 *       aria-invalid on the named control, the typed text kept,
 *       one write                     W3a a generic sentence
 *                                     W3b the field cleared
 *   W4  read-only: a viewer profile and an absent profile disable both
 *       controls, hide the remove and show the caption
 *                                      W4a editable for a viewer
 *                                      W4b fail-open
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { reactive } from 'vue'
import { NSelect } from 'naive-ui'
import RepositoryForm from '@/components/settings/RepositoryForm.vue'
import { useAuthStore } from '@/stores/auth'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// REACTIVE route query (the settingsShell harness's shape): the view's
// scope/section state derives from route.query
const routeQuery = reactive<Record<string, string>>({})
const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: routeQuery }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SettingsView = (await import('@/views/SettingsView.vue')).default

/** the project read: no repository (the fresh pair) */
const PROJECT_BARE = { data: { id: 'demo', name: 'Demo', createdAt: 1, testruns: 0 } }
/** the project read: the stored pair */
const PROJECT_REPO = {
  data: {
    id: 'demo', name: 'Demo', createdAt: 1, testruns: 0,
    repo: { url: 'https://git.example.com/team/tool', provider: 'gitlab' },
  },
}

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []

/** a project maintainer (project-settings:write ON demo), or a plain
 *  viewer (no project rows, no scopes) when viewer is set */
function beProfile(viewer = false): void {
  const auth = useAuthStore()
  auth.$patch({
    status: 'user',
    profile: {
      user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false },
      projects: viewer ? [] : [{ project: 'demo', scopes: ['project-settings:write'] }],
    } as never,
  })
}

function mountForm(project = 'demo'): VueWrapper {
  const w = mount(RepositoryForm, { props: { project }, attachTo: document.body })
  mountedWrappers.push(w)
  return w
}

async function mountView(): Promise<VueWrapper> {
  const w = mount(SettingsView, { attachTo: document.body })
  mountedWrappers.push(w)
  await flushPromises()
  return w
}

const puts = (): { path: string; body: unknown }[] =>
  apiMock.mock.calls
    .filter(([p, o]) => typeof p === 'string' && p.endsWith('/repo') && (o as { method?: string })?.method === 'PUT')
    .map(([p, o]) => ({ path: p as string, body: (o as { body: unknown }).body }))
const dels = (): string[] =>
  apiMock.mock.calls
    .filter(([p, o]) => typeof p === 'string' && p.endsWith('/repo') && (o as { method?: string })?.method === 'DELETE')
    .map(([p]) => p as string)

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  apiMock.mockReset()
  apiMock.mockResolvedValue(PROJECT_BARE)
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  document.body.innerHTML = ''
})

describe('RepositoryForm: the pair saves together (W2)', () => {
  beforeEach(() => {
    // a maintainer: the write gate (canMaintainProject) must be OPEN
    beProfile(false)
  })

  it('a fresh pair: both controls filled and one commit sends one PUT with the pair; the normalized answer fills the field', async () => {
    apiMock.mockImplementation(async (_path: string, init?: { method?: string; body?: { url: string; provider: string } }) => {
      if (init?.method === 'PUT') {
        // the server answers the NORMALIZED pair (trailing slash gone)
        return { data: { url: (init.body?.url ?? '').replace(/\/+$/, ''), provider: init.body?.provider ?? '' } }
      }
      return PROJECT_BARE
    })
    const w = mountForm()
    await flushPromises()
    expect(w.find('[data-testid="repo-form"]').exists()).toBe(true)

    // the provider pick IS a commit, but alone it is half a pair: no write
    w.findComponent(NSelect).vm.$emit('update:value', 'gitlab')
    await flushPromises()
    expect(puts()).toHaveLength(0)

    // typing alone sends nothing: a RAW input event (no change) never writes
    const input = w.find('input[data-testid="repo-url"]')
    ;(input.element as HTMLInputElement).value = 'https://git.example.com/team/tool/'
    ;(input.element as HTMLInputElement).dispatchEvent(new Event('input'))
    await flushPromises()
    expect(puts()).toHaveLength(0)

    // the commit (the native change: blur or Enter — VTU's setValue
    // dispatches it): ONE put with the whole pair
    await input.trigger('change')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    expect(puts()[0]!.path).toBe('/api/v1/projects/demo/repo')
    expect(puts()[0]!.body).toEqual({ url: 'https://git.example.com/team/tool/', provider: 'gitlab' })

    // the mock's normalized pair fills the field
    expect((w.find('input[data-testid="repo-url"]').element as HTMLInputElement).value).toBe('https://git.example.com/team/tool')
    w.unmount()
  })

  it('a stored pair: either control alone re-commits the pair (the address keeps its stored text)', async () => {
    apiMock.mockResolvedValue(PROJECT_REPO)
    const w = mountForm()
    await flushPromises()
    expect((w.find('input[data-testid="repo-url"]').element as HTMLInputElement).value).toBe('https://git.example.com/team/tool')

    // the provider changes to github: one PUT carries url + provider
    apiMock.mockImplementation(async (_path: string, init?: { method?: string }) =>
      init?.method === 'PUT' ? { data: { url: 'https://git.example.com/team/tool', provider: 'github' } } : PROJECT_REPO)
    w.findComponent(NSelect).vm.$emit('update:value', 'github')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    expect(puts()[0]!.body).toEqual({ url: 'https://git.example.com/team/tool', provider: 'github' })
    w.unmount()
  })

  it('an emptied address restores the stored value on commit and sends nothing (removal is the button)', async () => {
    apiMock.mockResolvedValue(PROJECT_REPO)
    const w = mountForm()
    await flushPromises()
    const input = w.find('input[data-testid="repo-url"]')
    // the browser renders between the input and the change of one
    // commit (VTU's setValue coalesces both into one tick, which a
    // controlled input's patch then skips); the events go one by one
    const el = input.element as HTMLInputElement
    el.value = ''
    el.dispatchEvent(new Event('input'))
    await flushPromises()
    el.dispatchEvent(new Event('change'))
    await flushPromises()
    expect(puts()).toHaveLength(0)
    expect((w.find('input[data-testid="repo-url"]').element as HTMLInputElement).value).toBe('https://git.example.com/team/tool')

    // the labelled act: Remove repository sends the DELETE and clears
    await w.find('[data-testid="repo-remove"]').trigger('click')
    await flushPromises()
    expect(dels()).toHaveLength(1)
    expect(dels()[0]).toBe('/api/v1/projects/demo/repo')
    expect((w.find('input[data-testid="repo-url"]').element as HTMLInputElement).value).toBe('')
    expect(w.find('[data-testid="repo-remove"]').exists()).toBe(false)
    w.unmount()
  })

  it('W2a: a half pair never writes (address typed, provider empty; provider picked, address empty)', async () => {
    beProfile(false)
    const w = mountForm()
    await flushPromises()
    const input = w.find('input[data-testid="repo-url"]')
    await input.setValue('https://git.example.com/team/tool') // the setValue commits
    await flushPromises()
    expect(puts()).toHaveLength(0)
    w.unmount()
  })

  it('W2b: a keystroke sends nothing (input events only, no commit)', async () => {
    beProfile(false)
    apiMock.mockResolvedValue(PROJECT_BARE)
    const w = mountForm()
    await flushPromises()
    w.findComponent(NSelect).vm.$emit('update:value', 'gitlab')
    await flushPromises()
    const input = w.find('input[data-testid="repo-url"]')
    ;(input.element as HTMLInputElement).value = 'h'
    ;(input.element as HTMLInputElement).dispatchEvent(new Event('input'))
    ;(input.element as HTMLInputElement).value = 'ht'
    ;(input.element as HTMLInputElement).dispatchEvent(new Event('input'))
    ;(input.element as HTMLInputElement).value = 'htt'
    ;(input.element as HTMLInputElement).dispatchEvent(new Event('input'))
    await flushPromises()
    expect(puts()).toHaveLength(0)
    w.unmount()
  })
})

describe('RepositoryForm: a refused write (W3)', () => {
  it('the server\'s message verbatim in the alert, aria-invalid on the ADDRESS, the typed text kept, one write', async () => {
    const MESSAGE = 'Repository address refused: the address must be an absolute http(s) web address.'
    apiMock.mockImplementation(async (_path: string, init?: { method?: string }) => {
      if (init?.method === 'PUT') throw new Error(MESSAGE)
      return PROJECT_BARE
    })
    beProfile(false)
    const w = mountForm()
    await flushPromises()
    const input = w.find('input[data-testid="repo-url"]')
    await input.setValue('notaurl')
    // the provider pick IS the commit (both controls now hold a value)
    w.findComponent(NSelect).vm.$emit('update:value', 'gitlab')
    await flushPromises()

    // W3a: the message verbatim, never a generic sentence
    const alert = w.find('[data-testid="repo-save-error"]')
    expect(alert.exists()).toBe(true)
    expect(alert.attributes('role')).toBe('alert')
    expect(alert.text()).toBe(MESSAGE)
    // the refused control is the ADDRESS (an address refusal)
    expect(input.attributes('aria-invalid')).toBe('true')
    expect(w.find('[data-testid="repo-provider"]').attributes('aria-invalid')).toBeUndefined()
    // W3b: the typed text stays
    expect((input.element as HTMLInputElement).value).toBe('notaurl')
    // one write: no second attempt leaves
    expect(puts()).toHaveLength(1)
    w.unmount()
  })

  it('a provider refusal marks the PROVIDER control, not the address', async () => {
    const MESSAGE = 'The provider must be "gitlab" or "github".'
    apiMock.mockImplementation(async (_path: string, init?: { method?: string }) => {
      if (init?.method === 'PUT') throw new Error(MESSAGE)
      return PROJECT_BARE
    })
    beProfile(false)
    const w = mountForm()
    await flushPromises()
    const input = w.find('input[data-testid="repo-url"]')
    await input.setValue('https://git.example.com/team/tool')
    w.findComponent(NSelect).vm.$emit('update:value', 'gitlab')
    await input.trigger('change')
    await flushPromises()
    expect(w.find('[data-testid="repo-save-error"]').text()).toBe(MESSAGE)
    expect(w.find('[data-testid="repo-provider"]').attributes('aria-invalid')).toBe('true')
    expect(input.attributes('aria-invalid')).toBeUndefined()
    w.unmount()
  })
})

describe('RepositoryForm: read-only without the maintain scope (W4)', () => {
  it('a viewer profile: both controls disabled, no remove, the caption', async () => {
    apiMock.mockResolvedValue(PROJECT_REPO)
    beProfile(true)
    const w = mountForm()
    await flushPromises()
    expect(w.find('input[data-testid="repo-url"]').attributes('disabled')).toBeDefined()
    expect(w.findComponent(NSelect).props('disabled')).toBe(true)
    expect(w.find('[data-testid="repo-remove"]').exists()).toBe(false)
    expect(w.find('[data-testid="repo-readonly"]').text()).toBe('Maintainer role required')
    w.unmount()
  })

  it('W4b: an ABSENT auth profile fails closed (the caption, nothing editable)', async () => {
    apiMock.mockResolvedValue(PROJECT_REPO)
    const w = mountForm()
    await flushPromises()
    expect(w.find('input[data-testid="repo-url"]').attributes('disabled')).toBeDefined()
    expect(w.findComponent(NSelect).props('disabled')).toBe(true)
    expect(w.find('[data-testid="repo-readonly"]').text()).toBe('Maintainer role required')
    expect(w.find('[data-testid="repo-remove"]').exists()).toBe(false)
    // no write leaves a read-only form
    await w.find('input[data-testid="repo-url"]').setValue('https://x.example/r')
    await w.find('input[data-testid="repo-url"]').trigger('change')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    w.unmount()
  })

  it('W4a: a maintainer profile edits (no caption, controls live)', async () => {
    apiMock.mockResolvedValue(PROJECT_REPO)
    beProfile(false)
    const w = mountForm()
    await flushPromises()
    expect(w.find('[data-testid="repo-readonly"]').exists()).toBe(false)
    expect(w.find('input[data-testid="repo-url"]').attributes('disabled')).toBeUndefined()
    expect(w.find('[data-testid="repo-remove"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('SettingsView: the Links topic at the project scope (W1)', () => {
  it('the Repository section mounts ahead of the standing guidance, with heading, help, provider and address', async () => {
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    routeQuery.section = 'links'
    apiMock.mockImplementation(async (path: string) => {
      if (typeof path === 'string' && path === '/api/v1/projects/demo') return PROJECT_BARE
      if (typeof path === 'string' && path.startsWith('/api/v1/projects')) return { data: [{ id: 'demo', createdAt: 1, testruns: 1 }] }
      if (path === '/api/v1/admin/spaces') return { data: [{ id: 'sp1', name: 'Payments', position: 0 }] }
      if (path === '/api/v1/status') return { data: { version: 'v1.2.3' } }
      return { data: [] }
    })
    const w = await mountView()
    const form = w.find('[data-testid="repo-form"]')
    expect(form.exists()).toBe(true)
    expect(form.find('h2').text()).toBe('Repository')
    expect(form.text()).toContain(
      'Link every test run\'s commit, branch and merge request to this project\'s repository. Paste the repository\'s web address and pick its provider; each change saves at once.',
    )
    expect(form.find('[data-testid="repo-provider"]').exists()).toBe(true)
    expect(form.find('input[data-testid="repo-url"]').exists()).toBe(true)

    // AHEAD of the standing guidance: the org-wide note follows the form
    const html = w.html()
    expect(html.indexOf('data-testid="repo-form"')).toBeGreaterThan(-1)
    expect(html.indexOf('Link types are org-wide')).toBeGreaterThan(html.indexOf('data-testid="repo-form"'))
    w.unmount()
  })

  it('W1a: the GLOBAL scope keeps its editor and mounts NO repository form', async () => {
    routeQuery.scope = 'global'
    routeQuery.section = 'links'
    apiMock.mockImplementation(async (path: string) => {
      if (path === '/api/v1/admin/spaces') return { data: [{ id: 'sp1', name: 'Payments', position: 0 }] }
      if (path === '/api/v1/status') return { data: { version: 'v1.2.3' } }
      return { data: [] }
    })
    const w = await mountView()
    await flushPromises()
    expect(w.find('[data-testid="repo-form"]').exists()).toBe(false)
    w.unmount()
  })

  it('W1a: the project scope at ANOTHER topic mounts no repository form', async () => {
    routeQuery.scope = 'project'
    routeQuery.project = 'demo'
    routeQuery.section = 'labels'
    apiMock.mockImplementation(async (path: string) => {
      if (typeof path === 'string' && path.startsWith('/api/v1/projects')) return { data: [{ id: 'demo', createdAt: 1, testruns: 1 }] }
      if (path === '/api/v1/admin/spaces') return { data: [{ id: 'sp1', name: 'Payments', position: 0 }] }
      if (path === '/api/v1/status') return { data: { version: 'v1.2.3' } }
      return { data: [] }
    })
    const w = await mountView()
    await flushPromises()
    expect(w.find('[data-testid="repo-form"]').exists()).toBe(false)
    w.unmount()
  })
})
