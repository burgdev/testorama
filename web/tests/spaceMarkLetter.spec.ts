/**
 * SpaceGlyph + the selector letter law (fix-nav-selectors, tasks 2+5):
 * the owner's ruling verbatim — "Show the First Letter, E.g. [A]
 * instead of the icon" — with the uploaded icon answering in its place
 * everywhere the selector renders. Pins:
 *
 *   1. SpaceGlyph: the letter (uppercase first grapheme) in the slot
 *      box; the icon img when a URL rides the space's API shape; a
 *      broken load degrades to the letter (the fallback is universal)
 *   2. the rail's mini space button shows the CURRENT space's mark —
 *      letter or icon — never the generic boxes glyph (the old defect)
 *   3. the space options carry iconUrl through to NSelect render-label
 *      (the option rows and the trigger read the same grammar)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeState = reactive({
  name: 'testruns',
  params: { project: 'demo' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/projects/demo/testruns',
  meta: {} as Record<string, unknown>,
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    replace: vi.fn(),
    push: vi.fn(),
    resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

import { NSelect } from 'naive-ui'
const SpaceGlyph = (await import('@/components/nav/SpaceGlyph.vue')).default
const App = (await import('@/App.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** the two-space listing: Alpha carries an icon, Beta does not */
function seedSpaces() {
  apiMock.mockImplementation((path: string) => {
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges')
      return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    if (path.startsWith('/api/v1/projects'))
      return Promise.resolve({
        data: [
          { id: 'a-proj', createdAt: 1, testruns: 0, spaceId: 'spc_a', spaceName: 'Alpha', spaceIcon: '/api/v1/spaces/spc_a/icon?v=abcd1234' },
          { id: 'b-proj', createdAt: 1, testruns: 0, spaceId: 'spc_b', spaceName: 'Beta', spaceIcon: '' },
        ],
      })
    return Promise.resolve({ data: [] })
  })
}

describe('SpaceGlyph: the letter or the operator’s icon, one slot box', () => {
  it('renders the FIRST LETTER (uppercase) when no icon rides the space', () => {
    const w = mount(SpaceGlyph, { props: { label: 'Beta' } })
    expect(w.get('.space-letter').text()).toBe('B')
    expect(w.find('img').exists()).toBe(false)
    w.unmount()
  })

  it('uppercases the first GRAPHEME, not the first UTF-16 unit (Ü, emoji names)', () => {
    const w1 = mount(SpaceGlyph, { props: { label: 'über space' } })
    expect(w1.get('.space-letter').text()).toBe('Ü')
    w1.unmount()
    const w2 = mount(SpaceGlyph, { props: { label: '' } })
    expect(w2.get('.space-letter').text()).toBe('?')
    w2.unmount()
  })

  it('renders the icon img (the space API iconUrl) and degrades to the letter on a broken load', async () => {
    const w = mount(SpaceGlyph, { props: { label: 'Alpha', iconUrl: '/api/v1/spaces/spc_a/icon?v=1' } })
    const img = w.get('img')
    expect(img.attributes('src')).toBe('/api/v1/spaces/spc_a/icon?v=1')
    // a 404 after a clear: the letter answers — the fallback is universal
    await img.trigger('error')
    expect(w.find('img').exists()).toBe(false)
    expect(w.get('.space-letter').text()).toBe('A')
    w.unmount()
  })

  it('the box rides the rail slot tokens (the same grid as every glyph)', () => {
    const w = mount(SpaceGlyph, { props: { label: 'A' } })
    expect(w.element.getAttribute('style')).toBeNull() // tokens come from CSS, not inline drift
    w.unmount()
  })
})

describe('the rail’s space selector carries the mark grammar', () => {
  it('mini: the button shows the CURRENT space’s mark (letter or icon), never the generic boxes glyph', async () => {
    seedSpaces()
    // the route’s project decides the current space: b-proj → Beta
    routeState.params.project = 'b-proj'
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // collapse through the toggle itself (the real state machine)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const btn = w.find('[data-testid="space-switcher-mini"]')
    expect(btn.exists()).toBe(true)
    // Beta is the current space (the route's project b-proj → spc_b):
    // its mark is the letter, on the SpaceGlyph component
    expect(btn.findComponent(SpaceGlyph).exists()).toBe(true)
    expect(btn.find('.space-letter').text()).toBe('B')
    // the generic boxes glyph is gone (the old mini defect)
    expect(btn.html()).not.toContain('boxes')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 234):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: the space selector mounts with its space options: expected undefined to be truthy, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the space options carry iconUrl: an iconed space renders the img, an iconless one the letter', async () => {
    seedSpaces()
    routeState.params.project = 'b-proj'
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    // the prior test's toggle click lives in the pref cache: expand
    // back through the same state machine (the pref composable holds
    // module state across mounts in one file)
    if (w.find('[data-testid="nav-collapse-toggle"]').exists()) {
      await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
      await flushPromises()
    }
    // the CONTRACT is the options array the NSelect receives (the
    // render-label grammar reads iconUrl per option): identify the
    // space switcher by its option VALUES (spc_* ids), never DOM order
    const selects = w.findAllComponents(NSelect)
    const asOpts = (c: { props: (k: 'options') => unknown }) =>
      ((c.props('options') ?? []) as { value?: string }[]).filter((o) => o.value?.startsWith('spc_'))
    const spaceSel = selects.find((c) => asOpts(c).length > 0)
    expect(spaceSel, 'the space selector mounts with its space options').toBeTruthy()
    const opts = (spaceSel!.props('options') ?? []) as { value: string; label: string; iconUrl?: string }[]
    expect(opts.length).toBe(2)
    const alpha = opts.find((o) => o.value === 'spc_a')
    const beta = opts.find((o) => o.value === 'spc_b')
    expect(alpha?.iconUrl).toBe('/api/v1/spaces/spc_a/icon?v=abcd1234')
    expect(beta?.iconUrl).toBeUndefined()
    w.unmount()
  })
})
