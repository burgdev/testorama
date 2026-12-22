/**
 * DetectionPolicyForm (openspec add-policy-picker, task 12; design.md
 * §4.1, §4.5): the load of both reads, the four rows (pinnable never
 * offered, can-edit by canMaintainProject), Manual seeding from the
 * effective value, the carried line and the read-only facts, the
 * AUTOSAVE write (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave": every change persists at once, no Save button, no
 * "unsaved changes" note, no Discard; a change the client's guard
 * blocks is never written and writes itself once the guard passes),
 * Stop overriding (the DELETE, kept), the inline refusal with focus
 * moved and the row marked, the legacy panel and the rewrite
 * confirmation, the invalid-row state, the load error, the viewer.
 *
 * The help link's destination (fix-in-app-docs-links-origin, P1c): the
 * guide's own section on the DOCS origin, through the registry's resolver
 * (a site path bound as an href answered the app's own 404), in a new tab
 * under the app's off-site convention.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { openLayers, popLayer } from '@/components/ui/layers'
import { flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import { ApiError } from '@/api/client'
import { QUOTE_ID_HINT, REACHABILITY_HINT } from '@/lib/errorText'
import { nextTick } from 'vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import type { DetectionPolicyRead, MeProfile, PolicyCandidate } from '@/api/types'
import type { PolicyDraft } from '@/components/settings/detectionPolicy'
import { drainToasts, toastsOf, waitForFact } from './helpers/stableFact'

const reads = vi.hoisted(() => ({ get: vi.fn(), candidates: vi.fn() }))
vi.mock('@/api/detectionPolicy', () => ({ getDetectionPolicy: reads.get, listPolicyCandidates: reads.candidates }))
const apiMock = vi.fn()
// the client's ApiError class stays real (the refusals the form renders)
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), api: (...a: unknown[]) => apiMock(...a) }))

const { default: DetectionPolicyForm } = await import('@/components/settings/DetectionPolicyForm.vue')

const ID = 'det_01M6VZA2NM02VB4BP69JS7K3Y2' // DET-JS7K3Y2
const CAND: PolicyCandidate = {
  id: ID,
  displayId: 'DET-JS7K3Y2',
  type: 'js:p.checkout-shapes',
  slug: 'checkout-shapes',
  name: 'Checkout shapes',
  description: 'Keys checkout failures by their shape',
  tier: 'project',
  ownerId: 'checkout',
  activeGenerationId: 'dgn_1',
  draftGenerationId: '',
  nameable: true,
  reason: '',
}

const prov = <T>(effective: T, source: DetectionPolicyRead['fields']['primary']['source'] = 'default', inherited: T = effective, inheritedSource = source) => ({
  effective,
  source,
  inherited,
  inheritedSource,
})

function read(over: Partial<DetectionPolicyRead> = {}): DetectionPolicyRead {
  return {
    plane: 'project',
    fields: {
      case_scoped: prov(false),
      signature_anchor: prov('top'),
      primary: prov(''),
      fallback: prov(''),
      suggest: prov(['message']),
      enabled: { ...prov(['top', 'bottom']), windows: prov(['top', 'bottom']), async: prov([] as string[]) },
      detectors: prov({} as Record<string, unknown>),
    },
    layers: [],
    ignored: [],
    vocabulary: {
      types: [
        { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
        { name: 'assertion_strict', role: 'primary', confidence: 'high', strictness: 'assertion', refines: ['top'], warning: 'Line numbers and literal values split groups.' },
        { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
      ],
      fallbacks: ['top', 'bottom', 'case_top', 'case_bottom'],
      jsFamily: { role: 'primary', confidence: 'high' },
    },
    limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 },
    rewrite: null,
    ...over,
  }
}

const MAINTAINER: MeProfile = { kind: 'anonymous', id: 'anonymous', name: 'anonymous', scopes: ['*'], projects: [] }
const VIEWER: MeProfile = { user: { id: 'u1', login: 'ada', display_name: 'Ada', email: '', is_admin: false, created_at: 1 }, projects: [{ project: 'checkout', roles: ['viewer'], scopes: ['project-settings:read'], bypasses_standing_filters: false }] }

let w: VueWrapper | null = null
const body = (sel: string): Element => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return el
}
const exists = (sel: string): boolean => document.body.querySelector(sel) !== null
const text = (sel: string): string => document.body.querySelector(sel)?.textContent?.trim() ?? ''
/** the guard's issue AT A ROW (the UI review of round 1, item 2): the
 *  issue span inside the named InheritableSetting's body, never the foot */
const issueAt = (key: string): string => text(`[data-testid="inheritable-${key}"] [data-testid="detection-policy-issue"]`)
const issueAtExists = (key: string): boolean => exists(`[data-testid="inheritable-${key}"] [data-testid="detection-policy-issue"]`)
const mountedPinias: Pinia[] = []
const toasts = (wrapper: VueWrapper = w!): string[] => toastsOf(wrapper).map((t) => t.text)
type Call = [string, { method: string; body?: unknown }]
const put = (): Call[] => apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PUT') as Call[]
const del = (): Call[] => apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'DELETE') as Call[]

async function click(sel: string): Promise<void> {
  await w!.find(sel).trigger('click')
  await flushPromises()
}
/** a teleported element (the dialog's layer container is outside the form's subtree) */
async function clickBody(sel: string): Promise<void> {
  ;(body(sel) as HTMLButtonElement).click()
  await flushPromises()
}
async function setTick(type: string, checked: boolean): Promise<void> {
  const el = w!.find(`[data-testid="detection-policy-tick-${type}"]`)
  const input = el.element as HTMLInputElement
  input.checked = checked
  await el.trigger('change')
  await flushPromises()
}
async function pick(sel: string, value: string): Promise<void> {
  const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)
  if (!select) throw new Error(`no select ${sel}`)
  select.vm.$emit('update:value', value)
  await flushPromises()
}
/** the form's working copy, read through its children (the chain's draft prop, the checklist's model) */
const draft = (): PolicyDraft => {
  const chain = w!.findComponent({ name: 'DetectionPolicyChain' })
  const d = { ...(chain.props('draft') as PolicyDraft) }
  const types = w!.findAllComponents({ name: 'DetectionPolicyActiveTypes' })[0]
  if (types) d.enabled = types.props('modelValue') as string[]
  else d.enabled = undefined
  return d
}

async function mountForm(props: Record<string, unknown> = {}, r: DetectionPolicyRead = read(), setup?: () => void): Promise<VueWrapper> {
  // one pinia, created, activated, mounted with and read from by name: no later switch of the
  // active pinia (a sibling's beforeEach, a late setup) can land between the capture and the form's setup
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const auth = useAuthStore(pinia)
  auth.profile = MAINTAINER
  authStore = auth
  apiMock.mockReset()
  apiMock.mockResolvedValue({})
  reads.get.mockReset()
  reads.get.mockResolvedValue(r)
  reads.candidates.mockReset()
  reads.candidates.mockResolvedValue({ data: [CAND], plane: 'project', runtime: true })
  // the test's own refusals land after the defaults (a once-rejection set
  // before the mount would be wiped by the resets above)
  setup?.()
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/settings', name: 'settings', component: { template: '<div />' } },
      // the tier-0 note links to Defects (the customs' home): the route exists in the app router
      { path: '/spaces/:spaceId/projects/:project/defects', name: 'defects', component: { template: '<div />' } },
    ],
  })
  await router.push('/settings?section=detection-policy&scope=project&project=checkout')
  await router.isReady()
  w = mount(DetectionPolicyForm, { props: { project: 'checkout', ...props }, attachTo: document.body, global: { plugins: [router, pinia] } })
  // real readiness: the form is mounted AND its read has settled (the skeleton is gone);
  // two bare flushes raced the mocked read under load
  await vi.waitFor(() => expect(exists('[data-testid="detection-policy-form"]') && !exists('[data-testid="detection-policy-form"] .skel')).toBe(true), { timeout: 5000, interval: 20 })
  await flushPromises()
  return w
}
/** a wait-for-state, never a fixed flush: assertions after a profile change or a trigger poll to a settled DOM */
const settled = (fn: () => void | Promise<void>): Promise<void> => vi.waitFor(fn, { timeout: 5000, interval: 20 })
/** the store the MOUNTED form reads. setProfile writes to this instance, never to useAuthStore()
 *  (whichever pinia is active at that moment: under load it was observed to be another one, and
 *  the write then never reached the form, so no wait could ever see the viewer's hint) */
let authStore: { profile: MeProfile | null } | null = null
async function setProfile(p: MeProfile): Promise<void> {
  if (!authStore) throw new Error('setProfile before mountForm')
  authStore.profile = p
  await nextTick()
  await flushPromises()
  await nextTick()
}

const { useAuthStore } = await import('@/stores/auth')

beforeEach(() => {
  // the layer stack is module state (useLayerRouter, ui/layers): start every test with none open
  for (const l of [...openLayers()]) popLayer(l)
  document.body.dataset.theme = 'light'
})
afterEach(() => {
  w?.unmount()
  w = null
  for (const p of mountedPinias.splice(0).reverse()) drainToasts(p)
  document.body.innerHTML = ''
})

describe('the load', () => {
  it('both reads load; every row starts on Inherit with the inherited preview; the pinned mode is never offered', async () => {
    await mountForm()
    expect(reads.get).toHaveBeenCalledWith('checkout')
    expect(reads.candidates).toHaveBeenCalledWith('checkout', 'project')
    for (const f of ['enabled', 'primary', 'fallback', 'suggest']) {
      expect(exists(`[data-testid="inherit-mode-fingerprint_policy.${f}"]`), f).toBe(true)
      expect(w!.find(`[data-testid="inherit-mode-fingerprint_policy.${f}"]`).classes()).toContain('on')
      expect(exists(`[data-testid="pin-mode-fingerprint_policy.${f}"]`), f).toBe(false)
    }
    // the Inherit preview is the server's walk: the active set and the suggestions from the built-in default
    expect(text('[data-testid="inherit-eff-fingerprint_policy.enabled"]')).toContain('top, bottom')
    expect(text('[data-testid="inherit-eff-fingerprint_policy.enabled"]')).toContain('the built-in default')
    expect(text('[data-testid="inherit-eff-fingerprint_policy.suggest"]')).toContain('message')
    expect(text('[data-testid="inherit-eff-fingerprint_policy.primary"]')).toBe('the built-in defaultall layers')
    // the formula knobs and the help
    // short facts, the source once (TorMetaLine items never wrap inside themselves)
    expect(text('[data-testid="detection-policy-formula"]')).toBe('Case scoping: off·Signature anchor: top (the failing line)·from the built-in default')
    expect(body('[data-testid="detection-policy-help"]').getAttribute('href')).toBe('https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy')
    expect(body('[data-testid="detection-policy-help"]').getAttribute('target')).toBe('_blank')
    expect(body('[data-testid="detection-policy-help"]').getAttribute('rel')).toBe('noopener noreferrer')
    // nothing stored, nothing changed: nothing written, no Stop; and no pending-state grammar at all (autosave)
    expect(put()).toHaveLength(0)
    expect(exists('[data-testid="detection-policy-save"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-discard"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-unsaved"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(false)
  })

  it('the help link resolves against the docs origin, anchored at the guide\'s own section, and opens a new tab', async () => {
    await mountForm()
    const help = w!.find('[data-testid="detection-policy-help"]')
    expect(help.exists()).toBe(true)
    expect(help.attributes('href')).toBe('https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy')
    // the property as the DOM resolves it: absolute on the docs origin, the anchor kept
    expect((help.element as HTMLAnchorElement).href).toBe('https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy')
    expect((help.element as HTMLAnchorElement).hash).toBe('#add-the-detector-to-a-policy')
    expect(help.attributes('target')).toBe('_blank')
    expect(help.attributes('rel')).toBe('noopener noreferrer')
    // the site path alone is gone: no anchor on the page carries it
    expect(w!.find('a[href="/guides/js-detectors/#add-the-detector-to-a-policy"]').exists()).toBe(false)
  })

  it('a failed read renders the error rung with Retry; the retry reloads — P7 (fix-error-copy-by-kind-everywhere): the SERVER\'s unwired answer, 503 `detection_policy_unavailable` with its own guidance and no correlation id, reads "server error (503)" under the what and keeps the guidance as the hint', async () => {
    const guidance = 'the triage service is constructed at service construction (cmd/testorama-srv); a reload or restart re-wires it'
    await mountForm({}, read(), () => reads.get.mockRejectedValueOnce(new ApiError(503, 'detection_policy_unavailable', 'the detection policy resolver is not wired on this server', guidance)))
    expect(text('[data-testid="detection-policy-load-error"] .state-title')).toBe('Detection policy unavailable: server error (503)')
    expect(text('[data-testid="detection-policy-load-error"] .state-hint')).toBe(guidance)
    expect(text('[data-testid="detection-policy-load-error"]')).not.toContain('resolver is not wired')
    expect(exists('[data-testid="detection-policy-load-error"] code.state-id')).toBe(false)
    w!.findComponent(TorErrorState).vm.$emit('retry')
    await flushPromises()
    expect(exists('[data-testid="detection-policy-form"]')).toBe(true)
    expect(exists('[data-testid="detection-policy-load-error"]')).toBe(false)
  })

  // the four kinds under the host's what (the thrown value kept, the copy derived
  // through `useErrorCopy`): M1 (the kind test inverted) and M2 (the hint restored
  // on 5xx) red the 500 cell; M3 (a host flattening its message) reds the id line
  const EC_ID = '4895250ed57b'
  const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
  const KINDS: [string, ApiError, { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', new ApiError(500, 'internal', EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', new ApiError(0, 'network', 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', new ApiError(401, 'unauthorized', 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', new ApiError(404, 'not-found', 'no such project "p"', 'create it first'), { title: 'no such project "p"', hint: 'create it first' }],
  ]
  for (const [kind, thrown, want] of KINDS) {
    it(`the read under ${kind} reads the table's copy under its what (P2)`, async () => {
      await mountForm({}, read(), () => reads.get.mockRejectedValueOnce(thrown))
      const box = '[data-testid="detection-policy-load-error"]'
      expect(text(`${box} .state-title`)).toBe(`Detection policy unavailable: ${want.title}`)
      expect(text(`${box} .state-hint`)).toBe(want.hint)
      if (want.id) {
        expect(text(`${box} code.state-id`)).toBe(want.id)
      } else {
        expect(exists(`${box} code.state-id`)).toBe(false)
      }
      if (want.hint !== REACHABILITY_HINT) expect(text(box)).not.toContain('API key')
      expect(text(box)).not.toContain('internal error;')
    })
  }

  it('a corrupt plane above is stated with its reason, never shown as not set', async () => {
    await mountForm({}, read({ ignored: [{ plane: 'org', reason: 'unknown fields foo' }] }))
    expect(text('[data-testid="detection-policy-ignored-org"]')).toBe('The policy stored at the org is ignored: unknown fields foo')
    // a role-law skip names its field (design.md §3.3 item 3)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({}, read({ ignored: [{ plane: 'org', field: 'primary', reason: 'primary names a suggest-role type, field ignored' }] }))
    expect(text('[data-testid="detection-policy-ignored-org"]')).toBe('The policy stored at the org is ignored: primary names a suggest-role type, field ignored')
  })
})

describe('the loop closes (the spec\'s first scenario), one write per change', () => {
  it('Active types to Manual writes at once, the tick writes, the matching type pick writes: each PUT is what the form composed; silent; the read is not reloaded', async () => {
    await mountForm()
    // Active types: Manual seeds from the EFFECTIVE list (top, bottom ticked) and is a change: written at once
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    expect(draft().enabled).toEqual(['top', 'bottom'])
    expect(w!.find('[data-testid="detection-policy-tick-top"]').element).toHaveProperty('checked', true)
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'bottom'] } } } })
    await setTick('js:p.checkout-shapes', true)
    expect(draft().enabled).toEqual(['top', 'bottom', 'js:p.checkout-shapes'])
    expect(put()).toHaveLength(2)
    expect(put()[1]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'bottom', 'js:p.checkout-shapes'] } } } })
    // Matching type: Manual starts EMPTY (the effective answer is the derivation): the guard blocks the write until a type is chosen
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    expect(draft().primary).toBe('')
    // the issue renders AT THE FIELD (item 2, design 10): inside the Matching type row's body, directly under its
    // select, which is marked invalid; the foot list holds the whole-policy issues only, so it is not there
    expect(issueAt('fingerprint_policy.primary')).toBe('Choose a matching type, or set the row to Inherit.')
    expect(issueAtExists('fingerprint_policy.enabled')).toBe(false)
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    // the control itself is marked invalid (the select's root, the element its testid names)
    expect(w!.find('[data-testid="detection-policy-primary"]').attributes('aria-invalid')).toBe('true')
    expect(put()).toHaveLength(2)
    await pick('detection-policy-primary', 'js:p.checkout-shapes')
    expect(issueAtExists('fingerprint_policy.primary')).toBe(false)
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    // the mark leaves with the issue
    expect(w!.find('[data-testid="detection-policy-primary"]').attributes('aria-invalid')).toBeUndefined()
    // the sentence: the detector first, the built-in rule after, the message identity
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(
      'Failures try Checkout shapes (js:p.checkout-shapes) first. While it is unavailable, matching uses the built-in fallback. When nothing attaches, the message identity proposes a merge.',
    )
    // the pick is the write: no Save click, no unsaved note, no toast (a standing setting's write is silent)
    expect(put()).toHaveLength(3)
    const [path, opts] = put()[2] as [string, { method: string; body: unknown }]
    expect(path).toBe('/api/v1/projects/checkout/settings')
    expect(opts.body).toEqual({
      values: { fingerprint_policy: { enabled: ['top', 'bottom', 'js:p.checkout-shapes'], primary: 'js:p.checkout-shapes' } },
    })
    expect(exists('[data-testid="detection-policy-unsaved"]')).toBe(false)
    expect(toastsOf(w!).map((t) => t.text)).toEqual([])
    // the stored state moves to what was written locally: no reload (the skeleton never flashes on a change)
    expect(reads.get).toHaveBeenCalledTimes(1)
    expect(w!.find('[data-testid="manual-mode-fingerprint_policy.enabled"]').classes()).toContain('on')
  })

  it('the same-layer bound blocks the write, naming the entry; the tick that satisfies it writes', async () => {
    await mountForm()
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    await pick('detection-policy-primary', 'case_top')
    // the same-layer issue names the Matching type row: it renders there (item 2), not in the foot
    expect(issueAt('fingerprint_policy.primary')).toBe('The matching type case_top must be ticked under Active types, or set Active types to Inherit.')
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    expect(put()).toHaveLength(1)
    await setTick('case_top', true)
    expect(issueAtExists('fingerprint_policy.primary')).toBe(false)
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    expect(put()).toHaveLength(2)
    expect(put()[1]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'bottom', 'case_top'], primary: 'case_top' } } } })
    // the inherited fallback's window note never blocks
    expect(text('[data-testid="detection-policy-sentence"]')).toContain('Failures match by the failing line, scoped to the testcase (case_top).')
  })
})

describe('Stop overriding and the per-field removal', () => {
  it('a stored row: the last set field moved to Inherit leaves nothing to write; Stop overriding is the DELETE', async () => {
    await mountForm({}, read({ stored: { dialect: 'detection', layer: { primary: 'top' } }, fields: { ...read().fields, primary: prov('top', 'project', '') } }))
    expect(w!.find(`[data-testid="manual-mode-fingerprint_policy.primary"]`).classes()).toContain('on')
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(false)
    await click('[data-testid="inherit-mode-fingerprint_policy.primary"]')
    expect(draft().primary).toBeUndefined()
    expect(exists('[data-testid="detection-policy-unsaved"]')).toBe(false)
    // nothing set, nothing carried: there is no PUT to make (the whole key goes through Stop overriding)
    expect(put()).toHaveLength(0)
    await click('[data-testid="detection-policy-stop"]')
    expect(del()).toHaveLength(1)
    expect(del()[0]![0]).toBe('/api/v1/projects/checkout/settings/fingerprint_policy')
    await settled(() => expect(toasts()).toContain('This project inherits the detection policy again'))
    expect(reads.get).toHaveBeenCalledTimes(2)
  })

  it('one of two stored fields moved to Inherit is a PUT without it, at once (per field, never the whole key)', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'top', fallback: 'bottom' } } })
    r.fields.primary = prov('top', 'project', '')
    r.fields.fallback = prov('bottom', 'project', '')
    await mountForm({}, r)
    await click('[data-testid="inherit-mode-fingerprint_policy.fallback"]')
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { primary: 'top' } } } })
    expect(del()).toHaveLength(0)
  })

  it('the carried detectors map rides the write unchanged and is stated', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'top', detectors: { fingerprint: { lines: 3 } } } } })
    r.fields.primary = prov('top', 'project', '')
    await mountForm({}, r)
    expect(text('[data-testid="detection-policy-carried"]')).toBe('Per-detector settings: 1 entry, carried unchanged')
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { primary: 'top', enabled: ['top', 'bottom'], detectors: { fingerprint: { lines: 3 } } } } } })
  })
})

describe('the carried map and Stop overriding (design.md §10 item 3)', () => {
  /** a stored layer with a field AND a per-detector map the form never edits */
  const withMap = (): DetectionPolicyRead => {
    const r = read({ stored: { dialect: 'detection', layer: { enabled: ['top'], detectors: { fingerprint: { lines: 3 }, message: {} } } } })
    r.fields.enabled = { ...prov(['top'], 'project', ['top', 'bottom']), windows: prov(['top'], 'project'), async: prov([], 'project') }
    return r
  }

  it('the last field set to Inherit PUTs the carried map alone at once (never a silent drop), and Stop overriding stays a separate action', async () => {
    await mountForm({}, withMap())
    expect(text('[data-testid="detection-policy-carried"]')).toBe('Per-detector settings: 2 entries, carried unchanged')
    await click('[data-testid="inherit-mode-fingerprint_policy.enabled"]')
    expect(draft().enabled).toBeUndefined()
    expect(exists('[data-testid="detection-policy-unsaved"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(true)
    // the Inherit pick is the write: the map alone, silent
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { detectors: { fingerprint: { lines: 3 }, message: {} } } } } })
    expect(del()).toHaveLength(0)
    expect(toasts()).toEqual([])
  })

  it('Stop overriding with a carried map asks first, naming the per-detector settings it drops: Cancel keeps the written state, the confirm DELETEs the whole key', async () => {
    await mountForm({}, withMap())
    await click('[data-testid="inherit-mode-fingerprint_policy.enabled"]')
    await click('[data-testid="detection-policy-stop"]')
    expect(del()).toHaveLength(0)
    const dialog = body('[data-testid="detection-policy-stop-dialog"]')
    expect(dialog.textContent).toContain('This project stops setting a detection policy of its own and inherits the one from the planes above.')
    expect(dialog.textContent).toContain("This also drops this project's per-detector settings: 2 entries (fingerprint, message). To keep them and inherit everything else, cancel and set the rows to Inherit instead.")
    await clickBody('[data-testid="detection-policy-stop-cancel"]')
    await settled(() => expect(exists('[data-testid="detection-policy-stop-dialog"]')).toBe(false))
    expect(del()).toHaveLength(0)
    // the state is kept: the map alone is what was written
    expect(put()).toHaveLength(1)
    await click('[data-testid="detection-policy-stop"]')
    await clickBody('[data-testid="detection-policy-stop-ok"]')
    // the stable-fact wait (openspec fix-web-red-set, design 2): the toast
    // is read through the mount's own Pinia, never through whatever Pinia
    // is active at the moment
    await waitForFact('the toast "This project inherits the detection policy again"', () => {
      expect(toastsOf(w!).map((t) => t.text)).toContain('This project inherits the detection policy again')
    })
    expect(del()).toHaveLength(1)
    expect(del()[0]![0]).toBe('/api/v1/projects/checkout/settings/fingerprint_policy')
    expect(put()).toHaveLength(1)
    expect(reads.get).toHaveBeenCalledTimes(2)
  })

  it('without a carried map Stop overriding asks nothing: nothing untouched is dropped', async () => {
    await mountForm({}, read({ stored: { dialect: 'detection', layer: { primary: 'top' } }, fields: { ...read().fields, primary: prov('top', 'project', '') } }))
    await click('[data-testid="inherit-mode-fingerprint_policy.primary"]')
    await click('[data-testid="detection-policy-stop"]')
    expect(exists('[data-testid="detection-policy-stop-dialog"]')).toBe(false)
    expect(del()).toHaveLength(1)
  })

  it('a legacy layer with nothing mapped: Stop overriding is the direct DELETE (no map can ride a legacy layer)', async () => {
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { case_scoped: true } }, rewrite: null }))
    await click('[data-testid="detection-policy-stop"]')
    expect(exists('[data-testid="detection-policy-stop-dialog"]')).toBe(false)
    expect(del()).toHaveLength(1)
  })
})

describe('the handoff arrives on Inherit (design.md §10 item 1)', () => {
  const manualOf = (): Element => body('[data-testid="manual-mode-fingerprint_policy.enabled"]')

  it('a well-formed focus with Active types on Inherit: the honest line, focus on the row\'s Manual control, the row never flipped', async () => {
    await mountForm({ focus: 'js:p.checkout-shapes' })
    expect(text('[data-testid="detection-policy-focus-inherit"]')).toBe('js:p.checkout-shapes is not ticked. This project inherits its active types. Set this row to Manual to tick it.')
    // the row is on Inherit (the default), the checklist is not mounted: the link ticked and flipped nothing (R6)
    expect(w!.find('[data-testid="inherit-mode-fingerprint_policy.enabled"]').classes()).toContain('on')
    expect(draft().enabled).toBeUndefined()
    expect(exists('[data-testid="detection-policy-active-types"]')).toBe(false)
    expect(put()).toHaveLength(0)
    // focus moved to the row's control
    expect(document.activeElement).toBe(manualOf())
    // the user sets the row: the checklist mounts and the focused row arrives (K1: focus on the checkbox, the one flash)
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    expect(exists('[data-testid="detection-policy-focus-inherit"]')).toBe(false)
    expect(document.activeElement).toBe(body('[data-testid="detection-policy-tick-js:p.checkout-shapes"]'))
    expect(body('[data-testid="detection-policy-type-js:p.checkout-shapes"]').className).toContain('is-flash')
    expect(draft().enabled).toEqual(['top', 'bottom'])
    // the Manual switch is a change: the effective list is written at once
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'bottom'] } } } })
  })

  it('a window focus lands the same way; back on Inherit the line returns without stealing focus again', async () => {
    await mountForm({ focus: 'case_top' })
    expect(text('[data-testid="detection-policy-focus-inherit"]')).toBe('case_top is not ticked. This project inherits its active types. Set this row to Manual to tick it.')
    expect(document.activeElement).toBe(manualOf())
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    expect(document.activeElement).toBe(body('[data-testid="detection-policy-tick-case_top"]'))
    // a real click focuses the button first (jsdom's does not)
    ;(w!.find('[data-testid="inherit-mode-fingerprint_policy.enabled"]').element as HTMLElement).focus()
    await click('[data-testid="inherit-mode-fingerprint_policy.enabled"]')
    expect(text('[data-testid="detection-policy-focus-inherit"]')).toContain('case_top is not ticked')
    expect(document.activeElement).toBe(body('[data-testid="inherit-mode-fingerprint_policy.enabled"]'))
  })

  it('a type that is active through inheritance: said with the plane', async () => {
    const r = read()
    r.fields.enabled = { ...prov(['top', 'bottom', 'js:p.checkout-shapes'], 'space', ['top', 'bottom', 'js:p.checkout-shapes'], 'space'), windows: prov(['top', 'bottom'], 'space'), async: prov(['js:p.checkout-shapes'], 'space') }
    await mountForm({ focus: 'js:p.checkout-shapes' }, r)
    expect(text('[data-testid="detection-policy-focus-inherit"]')).toBe('js:p.checkout-shapes is not ticked here. It is active through inheritance: this project inherits its active types from the space. Set this row to Manual to tick it here.')
  })

  it('a focus on a type no detector of this project answers is the honest miss on Inherit too, once the list is in', async () => {
    await mountForm({ focus: 'js:p.elsewhere' })
    expect(text('[data-testid="detection-policy-focus-miss"]')).toBe(
      'The link points at js:p.elsewhere. No detector with that type can be named on this project. It may have been deleted, or it belongs to another project or space.',
    )
    expect(exists('[data-testid="detection-policy-focus-inherit"]')).toBe(false)
    expect(draft().enabled).toBeUndefined()
  })

  it('a viewer reads the state and is never told to set the row; no focus moves to a disabled control', async () => {
    await mountForm({ focus: 'js:p.checkout-shapes' }, read(), () => reads.candidates.mockResolvedValue({ data: [], plane: 'project', runtime: true }))
    await setProfile(VIEWER)
    await settled(() => expect(text('[data-testid="detection-policy-focus-inherit"]')).toBe('js:p.checkout-shapes is not ticked. This project inherits its active types.'))
    expect(text('[data-testid="detection-policy-focus-inherit"]')).not.toContain('Set this row')
    expect(document.activeElement).not.toBe(manualOf())
    expect(draft().enabled).toBeUndefined()
  })

  it('no focus, a malformed focus, or a focus on the older spelling: no line', async () => {
    await mountForm()
    expect(exists('[data-testid="detection-policy-focus-inherit"]')).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({ focus: 'nonsense' })
    expect(exists('[data-testid="detection-policy-focus-inherit"]')).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({ focus: 'js:p.checkout-shapes' }, read({ stored: { dialect: 'legacy', layer: { match_type: 'top' } }, rewrite: { layer: { primary: 'top' }, drops: [], pins: [] } }))
    expect(exists('[data-testid="detection-policy-focus-inherit"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-legacy"]')).toBe(true)
  })
})

describe('a stored JS entry while the candidates are unknown (design.md §10 item 2)', () => {
  /** a stored active set naming a JS detector of this project */
  const storedJs = (): DetectionPolicyRead => {
    const r = read({ stored: { dialect: 'detection', layer: { enabled: ['top', 'js:p.checkout-shapes'] } } })
    r.fields.enabled = { ...prov(['top', 'js:p.checkout-shapes'], 'project', ['top', 'bottom']), windows: prov(['top'], 'project'), async: prov(['js:p.checkout-shapes'], 'project', []) }
    return r
  }

  it('pending: the entry reads as checking, with no Remove, and one issue blocks the write until the list is in (then the held change writes)', async () => {
    let release!: (v: unknown) => void
    await mountForm({}, storedJs(), () => reads.candidates.mockReturnValue(new Promise((res) => { release = res })))
    const row = body('[data-testid="detection-policy-type-js:p.checkout-shapes"]')
    expect(row.className).not.toContain('is-forbidden')
    expect(row.className).toContain('is-unresolved')
    expect(row.textContent).toContain('Stored on this project. Checking whether a live detector still answers this name…')
    expect(row.textContent).not.toContain('deleted')
    expect(exists('[data-testid="detection-policy-remove-js:p.checkout-shapes"]')).toBe(false)
    expect((row.querySelector('input') as HTMLInputElement).disabled).toBe(true)
    expect(text('[data-testid="detection-policy-issues"]')).toBe('JS detectors are still loading, so js:p.checkout-shapes cannot be checked yet. Changes are saved once the list is in.')
    expect(exists('[data-testid="detection-policy-issues-retry"]')).toBe(false)
    // the write is blocked while the entry is unresolved: the tick is held, never written
    await setTick('case_top', true)
    expect(put()).toHaveLength(0)
    // the list arrives: the entry is a candidate, the issue is gone, and the held tick writes itself
    release({ data: [CAND], plane: 'project', runtime: true })
    await flushPromises()
    await flushPromises()
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    expect(body('[data-testid="detection-policy-type-js:p.checkout-shapes"]').className).not.toContain('is-unresolved')
    expect(put()).toHaveLength(1)
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'case_top', 'js:p.checkout-shapes'] } } } })
  })

  it('failed: the entry reads as could not be checked, with no Remove; one issue names the cause and carries Retry', async () => {
    await mountForm({}, storedJs(), () => reads.candidates.mockRejectedValue(new ApiError(503, 'detector_registry_unavailable', 'The JS detector registry is not wired on this server.', 'Start the server with the JS detector runtime configured.')))
    const row = body('[data-testid="detection-policy-type-js:p.checkout-shapes"]')
    expect(row.className).not.toContain('is-forbidden')
    expect(row.textContent).toContain('Stored on this project, but it could not be checked: JS detectors and plugin types could not be loaded.')
    expect(row.textContent).not.toContain('deleted')
    expect(exists('[data-testid="detection-policy-remove-js:p.checkout-shapes"]')).toBe(false)
    // exactly one guard issue, its Retry on the issue itself
    const items = document.body.querySelectorAll('[data-testid="detection-policy-issues"] li')
    expect(items).toHaveLength(1)
    expect(text('[data-testid="detection-policy-issue"]')).toBe('JS detectors and plugin types could not be loaded, so js:p.checkout-shapes cannot be checked. Retry, then the change is saved.')
    reads.candidates.mockResolvedValue({ data: [CAND], plane: 'project', runtime: true })
    await clickBody('[data-testid="detection-policy-issues-retry"]')
    expect(reads.candidates).toHaveBeenCalledTimes(2)
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
  })

  it('failed with the row on Inherit and a stored JS matching type: the same one issue, the Retry beside the form\'s error line', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'js:p.checkout-shapes' } } })
    r.fields.primary = prov('js:p.checkout-shapes', 'project', '')
    await mountForm({}, r, () => reads.candidates.mockRejectedValue(new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')))
    expect(draft().enabled).toBeUndefined()
    expect(exists('[data-testid="detection-policy-active-types"]')).toBe(false)
    expect(text('[data-testid="detection-policy-issue"]')).toBe('JS detectors and plugin types could not be loaded, so js:p.checkout-shapes cannot be checked. Retry, then the change is saved.')
    expect(exists('[data-testid="detection-policy-issues-retry"]')).toBe(true)
    expect(exists('[data-testid="detection-policy-candidates-error"]')).toBe(true)
    // one failed read, one Retry: the one beside the blocking issue
    expect(document.body.querySelectorAll('button[data-testid$="retry"]')).toHaveLength(1)
    expect(exists('[data-testid="detection-policy-candidates-retry"]')).toBe(false)
  })

  it('failed with the row on Manual: still one Retry, never the group\'s beside the issue\'s', async () => {
    await mountForm({}, storedJs(), () => reads.candidates.mockRejectedValue(new ApiError(503, 'detector_registry_unavailable', 'x', 'y')))
    expect(document.body.querySelectorAll('button[data-testid$="retry"]')).toHaveLength(1)
    expect(exists('[data-testid="detection-policy-issues-retry"]')).toBe(true)
  })
})

describe('a stored JS matching type that is not a candidate (design.md §10 item 6)', () => {
  const optionsOf = (): Array<{ label: string; value: string; disabled?: boolean }> => {
    const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-primary')!
    return select.props('options') as Array<{ label: string; value: string; disabled?: boolean }>
  }

  it('the select never shows a raw value, one issue names the type, the write is blocked', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'js:p.gone' } } })
    r.fields.primary = prov('js:p.gone', 'project', '')
    await mountForm({}, r)
    expect(optionsOf().find((o) => o.value === 'js:p.gone')?.label).toBe('js:p.gone (no live detector answers this name)')
    expect(optionsOf().filter((o) => o.value === 'js:p.gone')).toHaveLength(1)
    expect(issueAt('fingerprint_policy.primary')).toBe('js:p.gone is the matching type stored on this project, but no live detector answers this name. Choose another matching type, or set the row to Inherit.')
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    expect(put()).toHaveLength(0)
    // the way out the issue names
    await click('[data-testid="inherit-mode-fingerprint_policy.primary"]')
    expect(issueAtExists('fingerprint_policy.primary')).toBe(false)
  })

  it('while the candidates are unknown the option says so and the issue is the unresolved one, never a verdict', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'js:p.gone' } } })
    r.fields.primary = prov('js:p.gone', 'project', '')
    await mountForm({}, r, () => reads.candidates.mockReturnValue(new Promise(() => {})))
    expect(optionsOf().find((o) => o.value === 'js:p.gone')?.label).toBe('js:p.gone (checking…)')
    expect(text('[data-testid="detection-policy-issue"]')).toBe('JS detectors are still loading, so js:p.gone cannot be checked yet. Changes are saved once the list is in.')
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({}, r, () => reads.candidates.mockRejectedValue(new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')))
    expect(optionsOf().find((o) => o.value === 'js:p.gone')?.label).toBe('js:p.gone (could not be checked)')
  })
})

describe('a refusal after the read', () => {
  it('the hook\'s 400 renders as the alert with focus moved to it, the row it names marked, the draft kept', async () => {
    await mountForm()
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    apiMock.mockRejectedValueOnce(new ApiError(400, 'bad-settings-value', 'enabled entry "js:p.checkout-shapes" resolves to no live detector', 'The detector may have been deleted. Remove the entry and make another change.'))
    // the tick is the write: the refusal answers it
    await setTick('js:p.checkout-shapes', true)
    expect(put()).toHaveLength(2)
    const alert = body('[data-testid="detection-policy-alert"]')
    expect(alert.getAttribute('role')).toBe('alert')
    expect(alert.textContent).toBe('enabled entry "js:p.checkout-shapes" resolves to no live detector. The detector may have been deleted. Remove the entry and make another change.')
    expect(document.activeElement).toBe(alert)
    expect(body('[data-testid="detection-policy-type-js:p.checkout-shapes"]').getAttribute('data-refused')).toBe('true')
    expect(draft().enabled).toEqual(['top', 'bottom', 'js:p.checkout-shapes'])
  })
})

describe('the older spelling', () => {
  const legacy = read({
    stored: { dialect: 'legacy', layer: { match_type: 'top', plugin_types: ['plugin:x'], case_scoped: true, signature_anchor: 'bottom' } },
    // the minimal rewrite with a forced active set: `drops` and `pins` are always arrays (design.md §3.1 at HEAD)
    rewrite: {
      layer: { primary: 'top', enabled: ['top', 'bottom', 'plugin:x'] },
      drops: [{ field: 'case_scoped', before: true, after: false, afterSource: 'boot' }],
      pins: [{ field: 'enabled', before: ['top', 'bottom'], after: ['top', 'bottom', 'plugin:x'], beforeSource: 'instance' }],
    },
  })

  it('read-only in product words until the dialog\'s confirm PUTs the server\'s recipe', async () => {
    await mountForm({}, legacy)
    const panel = body('[data-testid="detection-policy-legacy"]')
    expect(panel.textContent).toContain('Older spelling')
    expect(panel.textContent).toContain('Matching type: top (the failing line)')
    expect(panel.textContent).toContain('JS and plugin types: plugin:x')
    expect(panel.textContent).toContain('Case scoping: on')
    expect(panel.textContent).toContain('Signature anchor: bottom (the raise chain)')
    // no editor rows while the layer speaks the older spelling
    expect(exists('[data-testid="inherit-mode-fingerprint_policy.enabled"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-save"]')).toBe(false)
    await click('[data-testid="detection-policy-rewrite"]')
    await settled(() => { body('[data-testid="detection-policy-rewrite-dialog"]') })
    const dialog = body('[data-testid="detection-policy-rewrite-dialog"]')
    expect(dialog.textContent).toContain('New results may match under a different type.')
    expect(dialog.textContent).toContain('Carries over: the matching type top (the failing line); the active types top, bottom, plugin:x')
    expect(dialog.textContent).toContain('Case scoping today: on, set on this project. After the rewrite: off, from the deployment defaults.')
    // the pin is named fully (design.md §10 item 5): what is inherited today and from where, what will be set here
    const pins = [...document.body.querySelectorAll('[data-testid="detection-policy-rewrite-pin"]')].map((n) => n.textContent?.trim())
    expect(pins).toEqual([
      'This project stops inheriting its active types.',
      'Today it inherits top, bottom from global.',
      'After the rewrite this project sets top, bottom, plugin:x itself.',
    ])
    await clickBody('[data-testid="detection-policy-rewrite-ok"]')
    await settled(() => expect(put()).toHaveLength(1))
    expect(put()[0]![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { primary: 'top', enabled: ['top', 'bottom', 'plugin:x'] } } } })
    await waitForFact('the toast "Policy rewritten to the current spelling"', () => { expect(toastsOf(w!).map((t) => t.text)).toContain('Policy rewritten to the current spelling') })
  })

  it('the minimal rewrite: a legacy matching type alone carries no active types and pins nothing, so inheritance continues', async () => {
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { match_type: 'case_top' } }, rewrite: { layer: { primary: 'case_top' }, drops: [], pins: [] } }))
    await click('[data-testid="detection-policy-rewrite"]')
    await settled(() => expect(text('[data-testid="detection-policy-rewrite-dialog"]')).toContain('Carries over: the matching type case_top (the failing line, scoped to the testcase)'))
    expect(exists('[data-testid="detection-policy-rewrite-pin"]')).toBe(false)
    expect(document.body.querySelector('[data-testid="detection-policy-rewrite-dialog"]')!.textContent).not.toContain('stops setting')
  })

  it('a viewer with a recipe is told a maintainer can rewrite it, never that nothing maps (design.md §10 item 4)', async () => {
    await mountForm({}, legacy)
    await setProfile(VIEWER)
    await settled(() => expect(text('[data-testid="detection-policy-rewrite-viewer"]')).toBe('A maintainer can rewrite this.'))
    expect(exists('[data-testid="detection-policy-rewrite-nothing"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-rewrite-blocked"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-rewrite"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(false)
    // the panel itself still reads in product words
    expect(body('[data-testid="detection-policy-legacy"]').textContent).toContain('Older spelling')
    // a viewer with a blocked recipe still reads the server's reason; with nothing mapped, that nothing maps
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { match_type: 'top' } }, rewrite: { blocked: 'the plugin type plugin:x resolves to nothing', drops: [], pins: [] } }))
    await setProfile(VIEWER)
    await settled(() => expect(text('[data-testid="detection-policy-rewrite-blocked"]')).toBe('The server cannot rewrite this layer: the plugin type plugin:x resolves to nothing'))
    expect(exists('[data-testid="detection-policy-rewrite-viewer"]')).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { case_scoped: true } }, rewrite: null }))
    await setProfile(VIEWER)
    await settled(() => expect(text('[data-testid="detection-policy-rewrite-nothing"]')).toBe('Nothing in this layer maps to the current spelling. Stop overriding remains available.'))
  })

  it('no rewrite when nothing maps, or the server\'s reason when the recipe would not save; Stop overriding stays', async () => {
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { case_scoped: true } }, rewrite: null }))
    expect(text('[data-testid="detection-policy-rewrite-nothing"]')).toBe('Nothing in this layer maps to the current spelling. Stop overriding remains available.')
    expect(exists('[data-testid="detection-policy-rewrite"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(true)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm({}, read({ stored: { dialect: 'legacy', layer: { match_type: 'top' } }, rewrite: { blocked: 'the plugin type plugin:x resolves to nothing', drops: [], pins: [] } }))
    expect(text('[data-testid="detection-policy-rewrite-blocked"]')).toBe('The server cannot rewrite this layer: the plugin type plugin:x resolves to nothing')
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(true)
    await click('[data-testid="detection-policy-stop"]')
    await settled(() => expect(del()).toHaveLength(1))
  })
})

describe('the invalid row', () => {
  it('read-only with the server\'s reason and the two ways out (said once: the row is under `ignored` too)', async () => {
    await mountForm({}, read({ stored: { dialect: 'invalid', layer: { nope: 1 }, error: 'unknown fields nope' }, ignored: [{ plane: 'project', reason: 'unknown fields nope' }] }))
    expect(text('[data-testid="detection-policy-invalid"]')).toContain('The stored policy cannot be read')
    expect(text('[data-testid="detection-policy-invalid-reason"]')).toBe('unknown fields nope')
    expect(exists('[data-testid="detection-policy-ignored-project"]')).toBe(false)
    expect(text('[data-testid="detection-policy-invalid"]')).toContain('Fix the stored value through the API, or stop overriding below.')
    expect(exists('[data-testid="inherit-mode-fingerprint_policy.enabled"]')).toBe(false)
    await click('[data-testid="detection-policy-stop"]')
    await settled(() => expect(del()).toHaveLength(1))
  })
})

describe('a viewer reads, a maintainer edits', () => {
  it('without project-settings:write every selector is disabled, no action is offered, the previews still render', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'top' } } })
    r.fields.primary = prov('top', 'project', '')
    await mountForm({}, r)
    await setProfile(VIEWER)
    await settled(() => expect(text('[data-testid="detection-policy-readonly"]')).toContain('not change it on this project'))
    for (const f of ['enabled', 'primary', 'fallback', 'suggest']) {
      expect((body(`[data-testid="manual-mode-fingerprint_policy.${f}"]`) as HTMLButtonElement).disabled, f).toBe(true)
      expect((body(`[data-testid="inherit-mode-fingerprint_policy.${f}"]`) as HTMLButtonElement).disabled, f).toBe(true)
    }
    expect(w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'detection-policy-primary')!.props('disabled')).toBe(true)
    expect(exists('[data-testid="detection-policy-save"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-stop"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-discard"]')).toBe(false)
    expect(text('[data-testid="detection-policy-sentence"]')).toContain('Failures match by the failing line (top).')
  })
})

describe('the guard notes ride the live form (the wiring, not only the component)', () => {
  it('a fallback window inherited from the org and unticked here: its row says it stays active', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { enabled: ['top', 'bottom'] } } })
    r.fields.enabled = { ...prov(['top', 'bottom'], 'project', ['top', 'bottom']), windows: prov(['top', 'bottom']), async: prov([] as string[]) }
    r.fields.fallback = prov('case_top', 'org', 'case_top', 'org')
    await mountForm({}, r)
    await settled(() => expect(text('[data-testid="detection-policy-guard-case_top"]')).toBe('case_top stays active because it is the fallback.'))
  })

  it('a window that is both the matching type and the fallback reads ONE merged note', async () => {
    const r = read({ stored: { dialect: 'detection', layer: { primary: 'bottom', fallback: 'bottom', enabled: ['top'] } } })
    r.fields.primary = prov('bottom', 'project', '')
    r.fields.fallback = prov('bottom', 'project', '')
    r.fields.enabled = { ...prov(['top'], 'project', ['top', 'bottom']), windows: prov(['top', 'bottom']), async: prov([] as string[]) }
    await mountForm({}, r)
    await settled(() =>
      expect(text('[data-testid="detection-policy-guard-bottom"]')).toBe(
        'bottom is the matching type and the fallback. It stays active even though it is not ticked here.',
      ),
    )
  })
})

describe('the candidates read failed', () => {
  it('the windows still work and a write goes through', async () => {
    await mountForm({}, read(), () => reads.candidates.mockRejectedValue(new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')))
    expect(exists('[data-testid="detection-policy-candidates-error"]')).toBe(true)
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    await setTick('case_top', true)
    expect(put().at(-1)![1]).toEqual({ method: 'PUT', body: { values: { fingerprint_policy: { enabled: ['top', 'bottom', 'case_top'] } } } })
  })
})
