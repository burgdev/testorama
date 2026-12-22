/**
 * B1A-14 / B1AR2-03 — the empty testruns page shows the exact upload
 * command (fix-b1a-14): the round-1 should with its own FABLE-DECIDED
 * weight ("the simplicity bar's biggest win for a new user") that the
 * round-2 advisor found silently dropped. The first upload is the
 * journey's hardest step; the empty state must carry its on-ramp:
 *
 *   - the ready-to-run command for THIS project: the testorama binary
 *     (the DESIGN.md naming law — the UI never assumes the testo
 *     alias), --api-url (the server the web client itself talks to),
 *     --project (the route's own segment — the same one this page's
 *     API calls carry), a --testrun-ref and --results-dir mirroring
 *     the quick start's shape;
 *   - a working copy affordance (the clipboard API);
 *   - an honest login note exactly when the server is not auth=none;
 *   - the how-to link — but ONLY on the truly-empty project: a filter
 *     that matches nothing keeps the filter-clearing shape.
 *
 * The how-to link's destination (fix-in-app-docs-links-origin, P1b): it
 * resolves against the DOCS origin through the registry's resolver (the
 * docs live on another origin: a site path bound as an href answered the
 * app's own 404) and opens a new tab under the app's off-site convention.
 * The link is found BY its absolute href, never by the site path again.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  const { apiBlob } = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return {
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob,
    storedKey: () => '',
    storeKey: () => {},
    downloadUrl: vi.fn(),
    ApiError: class extends Error {},
  }
})
vi.spyOn(console, 'error').mockImplementation(() => {})

const { useAuthStore } = await import('@/stores/auth')
const { createRouter, createMemoryHistory } = await import('vue-router')
const { default: TestRunsView } = await import('@/views/TestRunsView.vue')

/** a distinctive segment: proves the command carries THIS project, not
 * a hardcoded demo slug */
const PROJECT = 'acme-api'

/** what /api/v1/me answers this test (drives the login note's law) */
let meProfile: unknown = { kind: 'anonymous' }

function mockEmptyApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (path: string) => {
    const p = String(path)
    if (p.includes('/api/v1/me')) return { data: meProfile }
    if (p.includes('/settings/label-kinds')) return { data: [] }
    if (p.endsWith('/filters')) return { data: [] }
    if (p.endsWith('/properties')) return { data: [] }
    if (p.endsWith('/testruns')) return { data: [], page: { total: 0 } }
    return { data: [] }
  })
}

let activeWrapper: ReturnType<typeof mount> | null = null

async function mountRuns(query: Record<string, string> = {}) {
  mockEmptyApi()
  const pinia = createPinia()
  setActivePinia(pinia)
  // the app shell resolves /me before the views bind (App.vue); the
  // same probe here drives the login-note's two modes through the
  // store's real derivation
  await useAuthStore().load()
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/spaces/general/projects/:project/testruns', name: 'testruns', component: TestRunsView },
      { path: '/spaces/general/projects/:project/testruns/:testrunId', name: 'testrun-detail', component: { template: '<div />' } },
      { path: '/spaces/general/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await router.push({ path: `/spaces/general/projects/${PROJECT}/testruns`, query })
  await router.isReady()
  const w = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
  activeWrapper = w
  await flushPromises()
  return { w }
}

beforeEach(() => {
  meProfile = { kind: 'anonymous' }
})

afterEach(() => {
  activeWrapper?.unmount()
  activeWrapper = null
  document.body.innerHTML = ''
})

describe('the empty testruns state carries the first-upload on-ramp (B1A-14)', () => {
  it('renders the ready-to-run command for THIS project (segment, server URL, the docs shape)', async () => {
    const { w } = await mountRuns()
    const slab = w.find('[data-testid="testruns-empty-upload-command"]')
    expect(slab.exists()).toBe(true)
    const cmd = slab.text()
    // the binary name is the DESIGN.md law: testorama, never the alias
    expect(cmd).toContain('testorama upload')
    // the server the web client itself uses
    expect(cmd).toContain(`--api-url ${window.location.origin}`)
    // THIS project's segment, verbatim
    expect(cmd).toContain(`--project ${PROJECT}`)
    // the quick start's shape: a ref keys the run, a results dir feeds it
    expect(cmd).toMatch(/--testrun-ref \S+/)
    expect(cmd).toMatch(/--results-dir \S+/)
    // the how-to link rides along (B1A-14's ask), through the registry's
    // resolver: found BY its absolute href on the docs origin
    const docs = w.find('a[href="https://burgdev.github.io/testorama/send-results/cli/"]')
    expect(docs.exists()).toBe(true)
    expect(docs.text()).toContain('upload')
    expect(docs.attributes('class')).toBe('tor-verb')
  })

  it('the how-to link resolves against the docs origin and opens a new tab (never a site path on the app\'s origin)', async () => {
    const { w } = await mountRuns()
    const docs = w.find('[data-testid="testruns-empty-upload"] a')
    expect(docs.exists()).toBe(true)
    expect(docs.attributes('href')).toBe('https://burgdev.github.io/testorama/send-results/cli/')
    // the property as the DOM resolves it: absolute on the docs origin
    expect((docs.element as HTMLAnchorElement).href).toBe('https://burgdev.github.io/testorama/send-results/cli/')
    expect(docs.attributes('target')).toBe('_blank')
    expect(docs.attributes('rel')).toBe('noopener noreferrer')
    expect(docs.text()).toBe('See the upload guide')
    // the site path alone is gone: no anchor on the page carries it
    expect(w.find('a[href="/send-results/cli/"]').exists()).toBe(false)
  })

  it('the copy button writes the exact rendered command to the clipboard', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    // S5 (L3): the button routes through lib/clipboard's copyText,
    // which gates on isSecureContext — jsdom defaults it false
    window.isSecureContext = true
    const { w } = await mountRuns()
    const cmd = w.find('[data-testid="testruns-empty-upload-command"]').text()
    const btn = w.find('[data-testid="testruns-empty-copy"]')
    expect(btn.exists()).toBe(true)
    expect(btn.attributes('aria-label')).toBeTruthy()
    await btn.trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText).toHaveBeenCalledWith(cmd)
    expect(btn.text()).toBe('Copied')
    delete (window as unknown as { isSecureContext?: boolean }).isSecureContext
  })

  it('the login note appears exactly on a server with a login (never on auth=none)', async () => {
    // auth=none: the command alone works — no note
    const none = await mountRuns()
    expect(none.w.find('[data-testid="testruns-empty-upload"]').text()).not.toContain('login')
    none.w.unmount()

    // a real-auth server: the bare command would 401 — the note names the step
    meProfile = { kind: 'key', name: 'ci-bot' }
    const authed = await mountRuns()
    const block = authed.w.find('[data-testid="testruns-empty-upload"]')
    expect(block.text()).toContain('testorama login')
    expect(block.text()).toContain('TESTORAMA_API_KEY')
    authed.w.unmount()
  })

  it('a filter that matches nothing keeps the filter shape — no upload command', async () => {
    const { w } = await mountRuns({ filter: 'verdict==failed' })
    expect(w.find('[data-testid="testruns-empty-upload"]').exists()).toBe(false)
    expect(w.text()).toContain('Clear the filter')
  })
})
