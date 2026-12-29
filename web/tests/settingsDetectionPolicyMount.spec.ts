/**
 * The settings shell's Detection policy topic (openspec add-policy-picker,
 * task 13; design.md D7, D8, §7): the nav entry exists before JS detectors
 * at the project scope alone, the project scope mounts the form, the
 * global scope's address opens it there (openspec simplify-settings-sections,
 * R2, R6), and the `focus` passthrough: a malformed focus is removed by a
 * replace, a well-formed one reaches the form.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeQuery = reactive<Record<string, string>>({})
const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', async () => {
  const { defineComponent, h } = await import('vue')
  const resolve = (r: { name?: string }) => ({ href: `/${r.name ?? ''}` })
  return {
    useRoute: () => ({ params: {}, query: routeQuery, name: 'settings' }),
    useRouter: () => ({ replace: replaceMock, push: pushMock, resolve }),
    // the form's tier-0 note links to Defects through RouterLink: this stub
    // resolves with the same mocked resolver (no real router is mounted here)
    RouterLink: defineComponent({
      name: 'RouterLink',
      props: { to: { type: [String, Object] as never, required: true } },
      setup(props, { slots }) {
        return () => h('a', { href: resolve(props.to as { name?: string }).href }, slots.default?.())
      },
    }),
  }
})

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const reads = vi.hoisted(() => ({ get: vi.fn(), candidates: vi.fn() }))
vi.mock('@/api/detectionPolicy', () => ({ getDetectionPolicy: reads.get, listPolicyCandidates: reads.candidates }))

const SettingsView = (await import('@/views/SettingsView.vue')).default
const DetectionPolicyForm = (await import('@/components/settings/DetectionPolicyForm.vue')).default

const READ = {
  plane: 'project',
  fields: {
    case_scoped: { effective: false, source: 'default', inherited: false, inheritedSource: 'default' },
    signature_anchor: { effective: 'top', source: 'default', inherited: 'top', inheritedSource: 'default' },
    primary: { effective: '', source: 'default', inherited: '', inheritedSource: 'default' },
    fallback: { effective: '', source: 'default', inherited: '', inheritedSource: 'default' },
    suggest: { effective: ['message'], source: 'default', inherited: ['message'], inheritedSource: 'default' },
    enabled: {
      effective: ['top', 'bottom'],
      source: 'default',
      inherited: ['top', 'bottom'],
      inheritedSource: 'default',
      windows: { effective: ['top', 'bottom'], source: 'default', inherited: ['top', 'bottom'], inheritedSource: 'default' },
      async: { effective: [], source: 'default', inherited: [], inheritedSource: 'default' },
    },
    detectors: { effective: {}, source: 'default', inherited: {}, inheritedSource: 'default' },
  },
  layers: [],
  ignored: [],
  vocabulary: { types: [], fallbacks: ['top', 'bottom', 'case_top', 'case_bottom'], jsFamily: { role: 'primary', confidence: 'high' } },
  limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 },
  rewrite: null,
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  for (const k of Object.keys(routeQuery)) delete routeQuery[k]
  apiMock.mockImplementation((path: string) => {
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (path === '/api/v1/admin/spaces') return Promise.resolve({ data: [{ id: 'sp1', name: 'Payments', position: 0 }] })
    if (path === '/api/v1/status') return Promise.resolve({ data: { version: 'v1.2.3' } })
    return Promise.resolve({ data: [] })
  })
  reads.get.mockResolvedValue(READ)
  reads.candidates.mockResolvedValue({ data: [], plane: 'project', runtime: true })
})
afterEach(() => {
  document.body.innerHTML = ''
})
// every view is unmounted after its test: the mocked route is one reactive
// object, so a view left mounted answers the NEXT test's route, and its store
// writes make its own pinia the active one again
enableAutoUnmount(afterEach)

async function mountView() {
  const w = mount(SettingsView, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

describe('the Detection policy topic', () => {
  it('the nav entry sits before JS detectors, at the project scope alone', async () => {
    const w = await mountView()
    const labels = w.findAll('[data-testid^="settings-nav-"]').map((l) => l.text())
    expect(labels.indexOf('JS detectors')).toBe(labels.indexOf('Detection policy') + 1)
    w.unmount()
    routeQuery.scope = 'global'
    const global = await mountView()
    expect(global.find('[data-testid="settings-nav-detection-policy"]').exists()).toBe(false)
  })

  it('the project scope mounts the form for the selected project', async () => {
    routeQuery.section = 'detection-policy'
    const w = await mountView()
    expect(w.find('[data-testid="settings-nav-detection-policy"]').attributes('aria-current')).toBe('page')
    const form = w.findComponent(DetectionPolicyForm)
    expect(form.exists()).toBe(true)
    expect((form.props() as { project: string }).project).toBe('demo')
    expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
    expect(w.find('[data-testid="detection-policy-form"]').exists()).toBe(true)
  })

  for (const scope of ['global', 'space']) {
    it(`an address at the ${scope} scope opens ${scope === 'global' ? 'the form at the project' : 'Global, Spaces'}`, async () => {
      routeQuery.section = 'detection-policy'
      routeQuery.scope = scope
      const w = await mountView()
      expect(w.findComponent(DetectionPolicyForm).exists()).toBe(scope === 'global')
      expect(w.find('[data-testid="scope-empty"]').exists()).toBe(false)
      const replaced = replaceMock.mock.calls.at(-1)![0].query
      expect(replaced).toEqual(scope === 'global' ? { scope: 'project', section: 'detection-policy' } : { scope: 'global', section: 'spaces' })
    })
  }

  it('the project scope without a project: the honest empty state, no form', async () => {
    routeQuery.section = 'detection-policy'
    apiMock.mockImplementation((path: string) => (path === '/api/v1/admin/spaces' ? Promise.resolve({ data: [] }) : Promise.resolve({ data: [] })))
    const w = await mountView()
    expect(w.findComponent(DetectionPolicyForm).exists()).toBe(false)
    expect(w.find('[data-testid="scope-empty"] h2').text()).toBe('No projects yet')
  })
})

describe('the focus passthrough', () => {
  it('a well-formed focus reaches the form keyed on the TYPE; the URL is not rewritten', async () => {
    routeQuery.section = 'detection-policy'
    routeQuery.focus = 'js:p.checkout-shapes'
    const w = await mountView()
    const focusOf = (): string => (w.findComponent(DetectionPolicyForm).props() as { focus: string }).focus
    expect(focusOf()).toBe('js:p.checkout-shapes')
    expect(replaceMock).not.toHaveBeenCalled()
    routeQuery.focus = 'case_top'
    await flushPromises()
    expect(focusOf()).toBe('case_top')
  })

  it('a malformed focus is dropped from the URL by a replace and never reaches the form', async () => {
    routeQuery.section = 'detection-policy'
    routeQuery.focus = 'DET-2S4RW67'
    const w = await mountView()
    await flushPromises()
    const replaced = replaceMock.mock.calls.find(([r]) => r.query?.section === 'detection-policy')
    expect(replaced).toBeTruthy()
    expect(replaced![0].query).toEqual({ section: 'detection-policy' })
    expect((w.findComponent(DetectionPolicyForm).props() as { focus: string }).focus).toBe('')
  })

  it('a focus on another topic is not this topic\'s business (no replace)', async () => {
    routeQuery.section = 'detectors'
    routeQuery.focus = 'nonsense'
    await mountView()
    expect(replaceMock).not.toHaveBeenCalled()
  })
})
