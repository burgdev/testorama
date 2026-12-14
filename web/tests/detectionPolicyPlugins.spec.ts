/**
 * The detection policy editor's PLUGIN TYPES (openspec
 * add-detector-plugin-protocol, task 10; specs/web-ui-settings/spec.md,
 * design sections 2.1, 5.4, 6 and 7): every scenario of the web-ui-settings
 * delta, each test named after it, read against the CONTRACT the spec
 * states (the candidates read's `plugins[]` and `tier0`), with the reads
 * mocked the way the policy picker's specs mock them. The journey
 * against the real server is web/tests/journey/settings-detection-policy-plugins.e2e.ts.
 *
 *   Requirement "The policy editor lists registered plugin types with their state":
 *     A running plugin type is selectable · A disabled plugin type is honest ·
 *     A suggest-role plugin type joins the ordered list · A warning is text ·
 *     A type nobody owns
 *   Requirement "The editor states that custom patterns run first":
 *     The note with patterns · The note with none
 *   Requirement "An inherited value states its plugin types' state":
 *     A space policy names a disabled plugin · An inherited running type stays quiet ·
 *     Inherited before the read answers
 *   Requirement "The JS-off note speaks only of JS types" (task 10's item
 *     from the first real-data screenshots): A plugin type is ticked while JS
 *     detectors are off
 *
 * and what the requirement text and the briefs add beyond the named
 * scenarios: every state renders (starting, down, unavailable, conflict),
 * each note says what happens in ITS FIELD'S OWN context, a type several
 * plugins declare is one row, the fallback never offers a plugin type, the
 * typed entry is never called unregistered while the candidates are
 * unknown, the layout and motion laws hold at the source, and the summary
 * sentence names a described plugin type the way the select does, in the
 * matching clause and in the suggestion clause (the opus UI review's P2 on
 * real data, and the master's ruling on the suggestion clause).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import type { VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import type { DetectionPolicyRead, MeProfile, PluginPolicyCandidate, PolicyCandidate, Tier0Descriptor } from '@/api/types'
import {
  COPY,
  PLUGIN_STATE_LABEL,
  PLUGIN_STATE_TONE,
  PLUGIN_TRANSIENT_STATES,
  FALLBACK_WINDOWS,
  optionLabel,
  pluginOwnershipNote,
  pluginRowOf,
  pluginRowsOf,
  pluginStateNote,
  pluginStateOf,
  pluginTypesOfRole,
  pluginValueRows,
  pluginsOf,
  policySentence,
  tier0Facts,
  tier0Of,
  type PolicyDraft,
  type PolicyView,
} from '@/components/settings/detectionPolicy'
import type { InheritLayer } from '@/components/settings/inheritable'

const reads = vi.hoisted(() => ({ get: vi.fn(), candidates: vi.fn() }))
vi.mock('@/api/detectionPolicy', () => ({ getDetectionPolicy: reads.get, listPolicyCandidates: reads.candidates }))
const apiMock = vi.fn()
// the client's ApiError class stays real (the refusals the form renders)
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), api: (...a: unknown[]) => apiMock(...a) }))

const { default: DetectionPolicyActiveTypes } = await import('@/components/settings/DetectionPolicyActiveTypes.vue')
const { default: DetectionPolicyChain } = await import('@/components/settings/DetectionPolicyChain.vue')
const { default: DetectionPolicyForm } = await import('@/components/settings/DetectionPolicyForm.vue')
const { useAuthStore } = await import('@/stores/auth')

// ── fixtures: the candidates read as the spec states it ─────────────────

/** the derived config key of `acme.failing-file/failing-file`: `p-` plus the first 16 hex of its SHA-256 (design section 2.2) */
const digest = (producer: string): string => createHash('sha256').update(producer).digest('hex').slice(0, 16)
const FAILING_FILE_KEY = `p-${digest('acme.failing-file/failing-file')}`

const plugin = (over: Partial<PluginPolicyCandidate> = {}): PluginPolicyCandidate => ({
  type: 'plugin:failing-file',
  pluginId: 'acme.failing-file',
  detectorId: 'failing-file',
  name: 'Failing file',
  description: 'One defect per failing file.',
  role: 'primary',
  confidence: 'high',
  strictness: 'window',
  warning: '',
  generation: '3',
  state: 'running',
  configKey: FAILING_FILE_KEY,
  nameable: true,
  reason: '',
  ...over,
})
const suggestPlugin = (over: Partial<PluginPolicyCandidate> = {}): PluginPolicyCandidate =>
  plugin({ type: 'plugin:suggest-one', pluginId: 'acme.suggest', detectorId: 'one', name: 'Suggest one', description: 'Suggests merges by stack shape.', role: 'suggest', confidence: 'medium', configKey: `p-${digest('acme.suggest/one')}`, ...over })
/** a JS detector the project may name (the candidates read's `data[]`), the policy picker's own fixture */
const jsCand = (over: Partial<PolicyCandidate> = {}): PolicyCandidate => ({
  id: 'det_01M6VZA2NM02VB4BP69JS7K3Y2',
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
  ...over,
})

const customs = (over: Partial<Tier0Descriptor> = {}): Tier0Descriptor => ({ id: 'custom-patterns', kind: 'custom', evaluation: 'host', types: [], active: 3, highestPriority: 5, ...over })

const candidatesRead = (plugins: PluginPolicyCandidate[] = [], tier0?: Tier0Descriptor) => ({ data: [] as PolicyCandidate[], plane: 'project' as const, runtime: true, plugins, tier0 })

// the notes, in each field's context (the fix round, P1-2): the verb is the engine's own
const MATCH = {
  starting: 'Plugin acme.failing-file is starting. Failures wait for it for a while; if it is still not up, they match under the built-in fallback.',
  down: 'Plugin acme.failing-file is down. Failures wait for it for a while; if it stays down, they match under the built-in fallback.',
  unavailable: 'Plugin acme.failing-file is running, but its detectors are not available yet. Failures wait for them for a while; if they stay unavailable, they match under the built-in fallback.',
  disabled: 'Plugin acme.failing-file is disabled. Matching uses the built-in fallback until it is enabled again.',
  conflict: 'Plugin acme.failing-file conflicts with another plugin. Matching does not use this detector until an operator resolves the conflict.',
  unregistered: 'No plugin registers this type on this server yet. Matching uses the built-in fallback until one does.',
}
const SUGGEST = {
  down: 'Plugin acme.suggest is down. Suggestions skip it until it is back.',
  unregistered: 'No plugin registers this type on this server yet. Suggestions skip it until one does.',
}
const ACTIVE = {
  disabled: 'Plugin acme.failing-file is disabled. It adds nothing until it is enabled again.',
  disabledAlsoMatching: 'Plugin acme.failing-file is disabled. It adds nothing meanwhile. Matching uses the built-in fallback until it is enabled again.',
  unregistered: 'No plugin registers this type on this server yet. It adds nothing until one does.',
}

// ── the harness ─────────────────────────────────────────────────────────

let w: VueWrapper | null = null
const body = (sel: string): Element => {
  const el = document.body.querySelector(sel)
  if (!el) throw new Error(`not in the document: ${sel}`)
  return el
}
const exists = (sel: string): boolean => document.body.querySelector(sel) !== null
const text = (sel: string): string => document.body.querySelector(sel)?.textContent?.trim() ?? ''
const row = (type: string): Element => body(`[data-testid="detection-policy-type-${type}"]`)
/** the state chip inside a row or a line: its state and its word */
const chip = (scope: Element): { state: string; word: string; title: string } | null => {
  const el = scope.querySelector('[data-testid="detection-policy-state"]')
  return el ? { state: el.getAttribute('data-state') ?? '', word: el.textContent?.trim() ?? '', title: el.getAttribute('title') ?? '' } : null
}
/** a field's own read-only note for an inherited plugin type (two fields can name the same type) */
const inheritedNote = (field: string, type: string): string =>
  document.body.querySelector(`[data-testid="inheritable-fingerprint_policy.${field}"] [data-testid="detection-policy-inherited-note-${type}"]`)?.textContent?.trim() ?? ''
/** the chips a field's provenance line states (the inherited value) */
const inheritedChips = (field: string): Array<{ type: string; state: string }> =>
  [...document.body.querySelectorAll(`[data-testid="inheritable-fingerprint_policy.${field}"] [data-testid^="detection-policy-inherited-chip-"]`)].map((el) => ({
    type: el.getAttribute('data-testid')!.replace('detection-policy-inherited-chip-', ''),
    state: el.querySelector('[data-testid="detection-policy-state"]')?.getAttribute('data-state') ?? '',
  }))

async function click(sel: string): Promise<void> {
  await w!.find(sel).trigger('click')
  await flushPromises()
}
async function setTick(type: string, checked: boolean): Promise<void> {
  const el = w!.find(`[data-testid="detection-policy-tick-${type}"]`)
  const input = el.element as HTMLInputElement
  input.checked = checked
  await el.trigger('change')
  await flushPromises()
}
const optionsOf = (sel: string): { label: string; value: string }[] => {
  const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)
  if (!select) throw new Error(`no select ${sel}`)
  return select.props('options') as { label: string; value: string }[]
}
const valuesOf = (sel: string): string[] => optionsOf(sel).map((o) => o.value)
async function pick(sel: string, value: string): Promise<void> {
  const select = w!.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === sel)
  if (!select) throw new Error(`no select ${sel}`)
  select.vm.$emit('update:value', value)
  await flushPromises()
}

async function testRouter(): Promise<ReturnType<typeof createRouter>> {
  const router = createRouter({
    history: createMemoryHistory(),
    // the tier-0 note links to Defects (the customs' home): that route exists in the app router
    routes: [
      { path: '/settings', name: 'settings', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/defects', name: 'defects', component: { template: '<div />' } },
    ],
  })
  await router.push('/settings?section=detection-policy&scope=project&project=checkout')
  await router.isReady()
  return router
}

/** the Active types editor alone (the row's Manual editor) */
async function mountTypes(props: Record<string, unknown> = {}): Promise<VueWrapper> {
  const router = await testRouter()
  w = mount(DetectionPolicyActiveTypes, {
    props: { modelValue: ['top', 'bottom'], candidates: [], candidatesState: 'ready', runtime: true, limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 }, ...props },
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  return w
}

const LAYERS: Record<'primary' | 'fallback' | 'suggest', InheritLayer[]> = {
  primary: [{ plane: 'default', set: true, value: '', display: 'the built-in rule' }],
  fallback: [{ plane: 'default', set: true, value: '', display: 'the built-in rule' }],
  suggest: [{ plane: 'default', set: true, value: ['message'], display: 'message' }],
}
const VIEW: PolicyView = { enabled: ['top', 'bottom'], primary: 'top', fallback: '', suggest: ['message'] }
/** the chain alone (the three per-role rows); `view` carries the inherited answers */
async function mountChain(draft: Partial<PolicyDraft> = {}, extra: Record<string, unknown> = {}): Promise<VueWrapper> {
  w = mount(DetectionPolicyChain, {
    props: {
      draft: { enabled: undefined, primary: undefined, fallback: undefined, suggest: undefined, ...draft },
      layers: LAYERS,
      view: VIEW,
      candidates: [],
      pluginEntries: [],
      plugins: [],
      vocabulary: [],
      jsFamilyConfidence: '',
      canEdit: true,
      notes: [],
      ...extra,
    },
    attachTo: document.body,
    global: { stubs: { transition: false, 'transition-group': false } },
  })
  await flushPromises()
  return w
}
/** the chain's draft as it was mounted (a controlled list: tests feed emitted values back through it) */
function draft(): PolicyDraft {
  return { enabled: undefined, primary: undefined, fallback: undefined, suggest: undefined }
}

const prov = <T>(effective: T, source: DetectionPolicyRead['fields']['primary']['source'] = 'default', inherited: T = effective, inheritedSource = source) => ({
  effective,
  source,
  inherited,
  inheritedSource,
})
type Inherited = Partial<Record<'enabled' | 'primary' | 'fallback' | 'suggest', string | string[]>>
/** an effective read. A stored project layer makes every field it spells the project's own (inherited values come from readInherited below) */
function read(stored?: Record<string, unknown>): DetectionPolicyRead {
  const s = stored ?? {}
  const own = stored ? 'project' : 'default'
  const en = (Array.isArray(s.enabled) ? s.enabled : ['top', 'bottom']) as string[]
  const prim = typeof s.primary === 'string' ? s.primary : ''
  const fb = typeof s.fallback === 'string' ? s.fallback : ''
  const sug = (Array.isArray(s.suggest) ? s.suggest : ['message']) as string[]
  const isAsync = (t: string): boolean => t.startsWith('plugin:') || t.startsWith('js:')
  const enabledOf = (list: string[], source: DetectionPolicyRead['fields']['primary']['source']) => ({
    ...prov(list, source),
    windows: prov(list.filter((t) => !isAsync(t)), source),
    async: prov(list.filter(isAsync), source),
  })
  return {
    plane: 'project',
    stored: stored ? { dialect: 'detection', layer: stored } : undefined,
    fields: {
      case_scoped: prov(false),
      signature_anchor: prov('top'),
      primary: prov(prim, typeof s.primary === 'string' ? own : 'default'),
      fallback: prov(fb, typeof s.fallback === 'string' ? own : 'default'),
      suggest: prov(sug, Array.isArray(s.suggest) ? own : 'default'),
      enabled: enabledOf(en, Array.isArray(s.enabled) ? 'project' : 'default'),
      detectors: prov({} as Record<string, unknown>),
    },
    layers: [],
    ignored: [],
    vocabulary: {
      types: [
        { name: 'top', role: 'primary', confidence: 'high', strictness: 'window' },
        { name: 'message', role: 'suggest', confidence: 'medium', strictness: 'message' },
      ],
      fallbacks: ['top', 'bottom', 'case_top', 'case_bottom'],
      jsFamily: { role: 'primary', confidence: 'high' },
    },
    limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 },
    rewrite: null,
  }
}
/** an effective read whose fields are INHERITED FROM THE SPACE: each named field's effective and inherited value comes from a space plane that spells it */
function readInherited(inherited: Inherited): DetectionPolicyRead {
  const r = read()
  const f = r.fields
  const space = 'space' as const
  for (const key of ['primary', 'fallback'] as const) {
    const v = inherited[key]
    if (typeof v === 'string') f[key] = prov(v, space)
  }
  if (Array.isArray(inherited.suggest)) f.suggest = prov([...inherited.suggest], space)
  if (Array.isArray(inherited.enabled)) {
    const isAsync = (t: string): boolean => t.startsWith('plugin:') || t.startsWith('js:')
    f.enabled = { ...prov([...inherited.enabled], space), windows: prov(inherited.enabled.filter((t) => !isAsync(t)), space), async: prov(inherited.enabled.filter(isAsync), space) }
  }
  r.layers = [{ plane: 'space', dialect: 'detection', layer: { ...inherited } as Record<string, unknown> }]
  return r
}

const MAINTAINER: MeProfile = { kind: 'anonymous', id: 'anonymous', name: 'anonymous', scopes: ['*'], projects: [] }
type Call = [string, { method: string; body?: unknown }]
const puts = (): Call[] => apiMock.mock.calls.filter(([, o]) => (o as { method?: string })?.method === 'PUT') as Call[]

/** the whole form: both reads mocked; the candidates answer is the test's (a promise that never resolves yet keeps the read pending) */
async function mountForm(r: DetectionPolicyRead = read(), candidates: unknown = candidatesRead()): Promise<VueWrapper> {
  const pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore(pinia).profile = MAINTAINER
  apiMock.mockReset()
  apiMock.mockResolvedValue({})
  reads.get.mockReset()
  reads.get.mockResolvedValue(r)
  reads.candidates.mockReset()
  reads.candidates.mockResolvedValue(candidates)
  w = mount(DetectionPolicyForm, { props: { project: 'checkout' }, attachTo: document.body, global: { plugins: [await testRouter(), pinia] } })
  // real readiness: the form is mounted AND its read has settled (the skeleton is gone)
  await vi.waitFor(() => expect(exists('[data-testid="detection-policy-form"]') && !exists('[data-testid="detection-policy-form"] .skel')).toBe(true), { timeout: 5000, interval: 20 })
  await flushPromises()
  return w
}

beforeEach(() => {
  document.body.dataset.theme = 'light'
})
afterEach(() => {
  w?.unmount()
  w = null
  document.body.innerHTML = ''
})

// ── the contract as rows (the pure model) ────────────────────────────────

describe('the candidates read as rows (the pure model)', () => {
  it('every registered plugin type is one row whatever its state, in the read order; its role is the plugin\'s own word', () => {
    const rows = pluginRowsOf([plugin(), suggestPlugin(), plugin({ type: 'plugin:old-file', pluginId: 'acme.old', detectorId: 'file', name: 'Old file', state: 'down' })], 'ready')
    expect([...rows.keys()]).toEqual(['plugin:failing-file', 'plugin:suggest-one', 'plugin:old-file'])
    expect(rows.get('plugin:old-file')?.state).toBe('down')
    expect(pluginTypesOfRole(rows, 'primary')).toEqual(['plugin:failing-file', 'plugin:old-file'])
    expect(pluginTypesOfRole(rows, 'suggest')).toEqual(['plugin:suggest-one'])
  })

  it('a type two plugins declare is ONE row: the owner\'s (the id that sorts first in BYTE order, the server\'s own rule), and the loser is named in the note', () => {
    const rows = pluginRowsOf(
      [plugin({ pluginId: 'acme.two', state: 'conflict', name: 'Dup two' }), plugin({ pluginId: 'acme.one', state: 'down', name: 'Dup one' })],
      'ready',
    )
    expect(rows.size).toBe(1)
    const r = rows.get('plugin:failing-file')!
    expect(r.entry?.pluginId).toBe('acme.one')
    expect(r.state).toBe('down')
    expect(r.alsoDeclaredBy).toEqual(['acme.two'])
    expect(pluginStateNote(r, 'matching')).toBe(MATCH.down.replace('Plugin acme.failing-file', 'Plugin acme.one'))
    expect(pluginOwnershipNote(r)).toBe('Plugin acme.two declares this type too. Plugin acme.one owns it: its id sorts first.')
    // the owner removed: the former loser owns the type and reads by its own state
    const after = pluginRowsOf([plugin({ pluginId: 'acme.two', state: 'running', name: 'Dup two' })], 'ready').get('plugin:failing-file')!
    expect(after.state).toBe('running')
    expect(after.alsoDeclaredBy).toEqual([])
    expect(pluginOwnershipNote(after)).toBe('')
  })

  it('the ownership order is byte order, never a locale\'s collation: the same two ids rank the same on every machine', () => {
    // THE DISCRIMINATING PAIR: ICU ranks "acme.alpha" before "acme.Zeta" (base letters first, case third);
    // bytes rank "acme.Zeta" first (Z is 0x5A, a is 0x61). A localeCompare in ownerFirst fails exactly here
    const zeta = pluginRowsOf([plugin({ pluginId: 'acme.alpha', state: 'running' }), plugin({ pluginId: 'acme.Zeta', state: 'running' })], 'ready').get('plugin:failing-file')!
    expect(zeta.entry?.pluginId).toBe('acme.Zeta')
    expect(zeta.alsoDeclaredBy).toEqual(['acme.alpha'])
    // the digit, letter and hyphen cases keep the same order (they cannot tell byte order from ICU on their own: both rank them alike)
    const rows = pluginRowsOf([plugin({ pluginId: 'acme.a-1', state: 'running' }), plugin({ pluginId: 'acme.a', state: 'running' }), plugin({ pluginId: 'acme.1', state: 'running' })], 'ready')
    expect(rows.get('plugin:failing-file')?.entry?.pluginId).toBe('acme.1')
    expect(rows.get('plugin:failing-file')?.alsoDeclaredBy).toEqual(['acme.a', 'acme.a-1'])
  })

  it('a conflict entry that is a type\'s only entry (a settings-key collision) is its own row in the conflict state, and names the plugin it collides with when the read carries it', () => {
    // the collision: another entry shares the derived config key
    const other = plugin({ type: 'plugin:by-message', pluginId: 'acme.other', detectorId: 'by-message', name: 'By message', state: 'running', configKey: FAILING_FILE_KEY })
    const r = pluginRowsOf([plugin({ type: 'plugin:colliding', state: 'conflict' }), other], 'ready').get('plugin:colliding')!
    expect(r.state).toBe('conflict')
    expect(r.conflictsWith).toEqual(['acme.other'])
    expect(pluginStateNote(r, 'matching')).toBe('Plugin acme.failing-file conflicts with plugin acme.other. Matching does not use this detector until an operator resolves the conflict.')
    // nothing in the read names the other side: the note says so honestly
    const alone = pluginRowsOf([plugin({ type: 'plugin:colliding', state: 'conflict' })], 'ready').get('plugin:colliding')!
    expect(pluginStateNote(alone, 'matching')).toBe(MATCH.conflict)
    // two others: the plural
    const third = plugin({ type: 'plugin:by-trace', pluginId: 'acme.third', detectorId: 'by-trace', name: '', state: 'running', configKey: FAILING_FILE_KEY })
    const many = pluginRowsOf([plugin({ type: 'plugin:colliding', state: 'conflict' }), other, third], 'ready').get('plugin:colliding')!
    expect(pluginStateNote(many, 'matching')).toContain('Plugin acme.failing-file conflicts with plugins acme.other and acme.third.')
  })

  it('a state this client does not know reads as the conservative transient one: the type is registered, so it is never called unregistered', () => {
    expect(pluginStateOf('running')).toBe('running')
    expect(pluginStateOf('paused-by-operator')).toBe('unavailable')
    expect(pluginStateOf(undefined)).toBe('unavailable')
    expect([...PLUGIN_TRANSIENT_STATES]).toEqual(['starting', 'down', 'unavailable'])
  })

  it('the read is read tolerantly: no plugin entries, a malformed entry, no descriptor', () => {
    expect(pluginsOf(undefined)).toEqual([])
    expect(pluginsOf({ data: [], plane: 'project', runtime: true })).toEqual([])
    expect(pluginsOf({ data: [], plane: 'project', runtime: true, plugins: [plugin(), { type: 'top' }, null, { type: 'js:p.x' }] } as unknown as ReturnType<typeof candidatesRead>)).toEqual([plugin()])
    expect(tier0Of({ data: [], plane: 'project', runtime: true })).toBeNull()
    expect(tier0Of({ data: [], plane: 'project', runtime: true, tier0: { id: 'custom-patterns', active: 'many' } } as unknown as ReturnType<typeof candidatesRead>)).toBeNull()
    expect(tier0Of(candidatesRead([], customs()))).toEqual(customs())
  })

  it('a client reads the config key: the entry carries it (p- and 16 hex), and the editor never recomputes it', () => {
    expect(FAILING_FILE_KEY).toMatch(/^p-[0-9a-f]{16}$/)
    // the rows carry the entry through untouched
    expect(pluginRowsOf([plugin()], 'ready').get('plugin:failing-file')?.entry?.configKey).toBe(FAILING_FILE_KEY)
  })

  it('the typed entry\'s row is unresolved until the candidates are in, unregistered after: never the other way round', () => {
    const ready = pluginRowsOf([], 'ready')
    expect(pluginRowOf('plugin:gone', ready, 'ready').state).toBe('unregistered')
    expect(pluginRowOf('plugin:gone', pluginRowsOf([], 'loading'), 'loading').state).toBe('')
    expect(pluginRowOf('plugin:gone', pluginRowsOf([], 'error'), 'error').state).toBe('')
    // a list from an earlier read is not trusted while a new one is pending
    expect(pluginRowOf('plugin:failing-file', pluginRowsOf([plugin()], 'loading'), 'loading').registered).toBe(false)
    expect(pluginRowOf('plugin:failing-file', pluginRowsOf([plugin()], 'ready'), 'ready').registered).toBe(true)
  })

  it('a plugin option carries its display name once the plugin answered, and the type alone before', () => {
    const rows = pluginRowsOf([plugin(), plugin({ type: 'plugin:undescribed', pluginId: 'acme.mute', detectorId: 'x', name: '', state: 'starting' })], 'ready')
    expect(optionLabel('plugin:failing-file', [], rows)).toBe('plugin:failing-file (Failing file)')
    expect(optionLabel('plugin:undescribed', [], rows)).toBe('plugin:undescribed')
    expect(optionLabel('plugin:gone', [], rows)).toBe('plugin:gone')
  })
})

describe('each note says what happens in its own field (the verb is the engine\'s)', () => {
  const rowOf = (over: Partial<PluginPolicyCandidate>): ReturnType<typeof pluginRowsOf> extends Map<string, infer R> ? R : never => pluginRowsOf([plugin(over)], 'ready').get(over.type ?? 'plugin:failing-file')!

  it('MATCHING: a transient state parks failures for a while, then the fallback (design 5.4, the park rule); a deterministic one is on the fallback at once', () => {
    expect(pluginStateNote(rowOf({ state: 'starting' }), 'matching')).toBe(MATCH.starting)
    expect(pluginStateNote(rowOf({ state: 'down' }), 'matching')).toBe(MATCH.down)
    expect(pluginStateNote(rowOf({ state: 'unavailable' }), 'matching')).toBe(MATCH.unavailable)
    expect(pluginStateNote(rowOf({ state: 'disabled' }), 'matching')).toBe(MATCH.disabled)
    expect(pluginStateNote(rowOf({ state: 'conflict' }), 'matching')).toBe(MATCH.conflict)
    expect(pluginRowOf('plugin:gone', pluginRowsOf([], 'ready'), 'ready') && pluginStateNote(pluginRowOf('plugin:gone', pluginRowsOf([], 'ready'), 'ready'), 'matching')).toBe(MATCH.unregistered)
    // nothing to say while the plugin serves the type
    expect(pluginStateNote(rowOf({ state: 'running' }), 'matching')).toBe('')
    expect(pluginStateNote(rowOf({ state: 'running' }), 'suggestion')).toBe('')
    expect(pluginStateNote(rowOf({ state: 'running' }), 'active')).toBe('')
  })

  it('SUGGESTION: the walk SKIPS an entry whose plugin stored no fact and moves on; it never parks a result for a suggest type (suggestCandidateTx: "no fact under the type: nothing to propose")', () => {
    expect(pluginStateNote(rowOf({ state: 'starting' }), 'suggestion')).toBe('Plugin acme.failing-file is starting. Suggestions skip it until it is up.')
    expect(pluginStateNote(rowOf({ state: 'down' }), 'suggestion')).toBe('Plugin acme.failing-file is down. Suggestions skip it until it is back.')
    expect(pluginStateNote(rowOf({ state: 'unavailable' }), 'suggestion')).toBe('Plugin acme.failing-file is running, but its detectors are not available yet. Suggestions skip it until they are available again.')
    expect(pluginStateNote(rowOf({ state: 'disabled' }), 'suggestion')).toBe('Plugin acme.failing-file is disabled. Suggestions skip it until it is enabled again.')
    expect(pluginStateNote(rowOf({ state: 'conflict' }), 'suggestion')).toBe('Plugin acme.failing-file conflicts with another plugin. Suggestions skip it until an operator resolves the conflict.')
    const gone = pluginRowOf('plugin:gone', pluginRowsOf([], 'ready'), 'ready')
    expect(pluginStateNote(gone, 'suggestion')).toBe(MATCH.unregistered.replace('Matching uses the built-in fallback until one does.', 'Suggestions skip it until one does.'))
  })

  it('ACTIVE: the ticked type says it adds nothing, and adds the matching sentence only when the row is also the matching type (or the suggestion sentence when it is also a suggestion)', () => {
    expect(pluginStateNote(rowOf({ state: 'down' }), 'active')).toBe('Plugin acme.failing-file is down. It adds nothing until it is back.')
    expect(pluginStateNote(rowOf({ state: 'disabled' }), 'active')).toBe(ACTIVE.disabled)
    expect(pluginStateNote(rowOf({ state: 'disabled' }), 'active', { matching: true })).toBe(ACTIVE.disabledAlsoMatching)
    expect(pluginStateNote(rowOf({ state: 'down' }), 'active', { suggestion: true })).toBe('Plugin acme.failing-file is down. It adds nothing meanwhile. Suggestions skip it until it is back.')
    // both hats: the matching sentence wins (it is the stronger statement)
    expect(pluginStateNote(rowOf({ state: 'disabled' }), 'active', { matching: true, suggestion: true })).toBe(ACTIVE.disabledAlsoMatching)
    expect(pluginStateNote(pluginRowOf('plugin:gone', pluginRowsOf([], 'ready'), 'ready'), 'active')).toBe(ACTIVE.unregistered)
  })

  it('the inherited value\'s rows resolve like the Manual rows: unresolved, unregistered, or the registered state', () => {
    const ready = pluginRowsOf([plugin({ state: 'disabled' })], 'ready')
    expect(pluginValueRows(['top', 'plugin:failing-file', 'message'], 'active', ready, 'ready', () => ({ matching: true }))).toEqual([
      { type: 'plugin:failing-file', state: 'disabled', producer: 'acme.failing-file/failing-file', note: ACTIVE.disabledAlsoMatching, warning: '' },
    ])
    expect(pluginValueRows(['plugin:gone'], 'matching', ready, 'loading')).toEqual([{ type: 'plugin:gone', state: '', producer: '', note: 'Checking whether a plugin registers this type…', warning: '' }])
    expect(pluginValueRows(['plugin:gone'], 'matching', ready, 'error')).toEqual([{ type: 'plugin:gone', state: '', producer: '', note: 'Could not be checked: plugin types could not be loaded.', warning: '' }])
    expect(pluginValueRows(['plugin:gone'], 'suggestion', ready, 'ready')[0]).toMatchObject({ state: 'unregistered', note: 'No plugin registers this type on this server yet. Suggestions skip it until one does.' })
  })
})

// ── Requirement: The policy editor lists registered plugin types with their state ──

describe('The policy editor lists registered plugin types with their state', () => {
  it('A running plugin type is selectable', async () => {
    // the whole form: the Active types row lists it with a running state, the matching type select offers it
    await mountForm(read(), candidatesRead([plugin()]))
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    const r = row('plugin:failing-file')
    expect(chip(r)).toEqual({ state: 'running', word: 'Running', title: 'acme.failing-file/failing-file' })
    // running: nothing to say about matching, so no note and no warning
    expect(exists('[data-testid="detection-policy-state-note-plugin:failing-file"]')).toBe(false)
    expect(text('[data-testid="detection-policy-detail-plugin:failing-file"]')).toBe('One defect per failing file.')
    expect((body('[data-testid="detection-policy-tick-plugin:failing-file"]') as HTMLInputElement).disabled).toBe(false)
    // the matching type offers it, by its role, with its display name; it is tickable and choosing it shows the running chip
    expect(valuesOf('detection-policy-primary')).toContain('plugin:failing-file')
    expect(optionsOf('detection-policy-primary').find((o) => o.value === 'plugin:failing-file')?.label).toBe('plugin:failing-file (Failing file)')
    // the tick is held by the matching row's guard (Manual with no type chosen): never written
    await setTick('plugin:failing-file', true)
    expect(puts()).toHaveLength(1)
    await pick('detection-policy-primary', 'plugin:failing-file')
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))).toEqual({ state: 'running', word: 'Running', title: 'acme.failing-file/failing-file' })
    expect(text('[data-testid="detection-policy-sentence"]')).toContain('Failures try Failing file (plugin:failing-file) first.')
    // the pick is the write (autosave, design 10: no Save button): it opens the guard, and the
    // held tick and the pick are written together, the registered type exactly as a JS type is
    expect(puts()).toHaveLength(2)
    expect((puts()[0] as Call)[1].body).toEqual({ values: { fingerprint_policy: { enabled: ['top', 'bottom'] } } })
    expect((puts()[1] as Call)[1].body).toEqual({ values: { fingerprint_policy: { enabled: ['top', 'bottom', 'plugin:failing-file'], primary: 'plugin:failing-file' } } })
  })

  it('A disabled plugin type is honest', async () => {
    // a stored policy enables a plugin type whose plugin is disabled
    await mountForm(read({ enabled: ['top', 'bottom', 'plugin:failing-file'], primary: 'plugin:failing-file' }), candidatesRead([plugin({ state: 'disabled' })]))
    // the row shows the disabled state
    expect(chip(row('plugin:failing-file'))).toEqual({ state: 'disabled', word: 'Disabled', title: 'acme.failing-file/failing-file' })
    // and the note that matching uses the built-in fallback, naming the plugin so the operator can be told
    expect(text('[data-testid="detection-policy-state-note-plugin:failing-file"]')).toBe(ACTIVE.disabledAlsoMatching)
    // the same honest pair under the matching type select
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))?.word).toBe('Disabled')
    expect(text('[data-testid="detection-policy-primary-plugin"]')).toBe(`Disabled${MATCH.disabled}`)
    // the checkbox says what describes it
    expect(body('[data-testid="detection-policy-tick-plugin:failing-file"]').getAttribute('aria-describedby')).toBe('dp-state-note-plugin:failing-file')
  })

  it('A suggest-role plugin type joins the ordered list', async () => {
    // role suggest, confidence medium (the matching type row is on Manual too, to prove the role split)
    const plugins = [suggestPlugin(), plugin()]
    await mountChain({ suggest: ['message'], primary: 'top' }, { plugins })
    // the add select offers it (and never the primary-role type)
    expect(valuesOf('detection-policy-suggest-add')).toEqual(['plugin:suggest-one'])
    expect(optionsOf('detection-policy-suggest-add')[0]?.label).toBe('plugin:suggest-one (Suggest one)')
    expect(valuesOf('detection-policy-primary')).not.toContain('plugin:suggest-one')
    await pick('detection-policy-suggest-add', 'plugin:suggest-one')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message', 'plugin:suggest-one']])
    // a controlled list: the parent feeds it back; the row shows its declared confidence beside its state chip
    await w!.setProps({ draft: { ...draft(), primary: 'top', suggest: ['message', 'plugin:suggest-one'] } })
    await flushPromises()
    const r = body('[data-testid="detection-policy-suggest-plugin:suggest-one"]')
    expect(chip(r)).toEqual({ state: 'running', word: 'Running', title: 'acme.suggest/one' })
    expect(r.textContent).toContain('confidence: medium')
    // moved up, moved down, removed: the same verbs as every suggestion
    await click('[data-testid="detection-policy-suggest-up-plugin:suggest-one"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['plugin:suggest-one', 'message']])
    await w!.setProps({ draft: { ...draft(), primary: 'top', suggest: ['plugin:suggest-one', 'message'] } })
    await flushPromises()
    await click('[data-testid="detection-policy-suggest-down-plugin:suggest-one"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message', 'plugin:suggest-one']])
    await click('[data-testid="detection-policy-suggest-remove-plugin:suggest-one"]')
    expect(w!.emitted('update')?.at(-1)).toEqual(['suggest', ['message']])
    // a type not declared yet reads not declared; the plugin's own word wins over the registry's stand-in
    await w!.setProps({ plugins: [suggestPlugin({ confidence: 'unknown' })], draft: { ...draft(), primary: 'top', suggest: ['plugin:suggest-one'] }, vocabulary: [{ name: 'plugin:suggest-one', role: 'suggest', confidence: 'medium', strictness: 'message' }] })
    await flushPromises()
    expect(body('[data-testid="detection-policy-suggest-plugin:suggest-one"]').textContent).toContain('confidence: not declared')
  })

  it('A warning is text', async () => {
    // a plugin's warning contains angle brackets (and a script payload): it renders literally as text, never as markup
    const warning = '<b>over-merge</b> <img src=x onerror=alert(1)> & "quotes"'
    await mountTypes({ plugins: [plugin({ warning })], modelValue: ['top', 'plugin:failing-file'] })
    const el = body('[data-testid="detection-policy-warning-plugin:failing-file"]')
    expect(el.tagName).toBe('SPAN')
    expect(el.textContent).toBe(`Plugin warning: ${warning}`)
    expect(row('plugin:failing-file').querySelector('b, img')).toBeNull()
    expect(body('[data-testid="detection-policy-tick-plugin:failing-file"]').getAttribute('aria-describedby')).toBe('dp-warning-plugin:failing-file')
    // wherever the type is enabled: not ticked, no warning
    await w!.setProps({ modelValue: ['top'] })
    await flushPromises()
    expect(exists('[data-testid="detection-policy-warning-plugin:failing-file"]')).toBe(false)
    w!.unmount()
    document.body.innerHTML = ''
    // the chosen matching type carries it too
    await mountChain({ primary: 'plugin:failing-file' }, { plugins: [plugin({ warning })] })
    expect(text('[data-testid="detection-policy-primary-warning"]')).toBe(`Plugin warning: ${warning}`)
    expect(body('[data-testid="detection-policy-primary-warning"]').querySelector('b, img')).toBeNull()
    w!.unmount()
    document.body.innerHTML = ''
    // and so does a suggestion row
    await mountChain({ suggest: ['plugin:suggest-one'] }, { plugins: [suggestPlugin({ warning })] })
    expect(text('[data-testid="detection-policy-suggest-warning-plugin:suggest-one"]')).toBe(`Plugin warning: ${warning}`)
    expect(body('[data-testid="detection-policy-suggest-plugin:suggest-one"]').querySelector('b, img')).toBeNull()
    // the plugin's name and description are text as well
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ plugins: [plugin({ name: '<i>Name</i>', description: '<script>x</script>' })] })
    expect(text('[data-testid="detection-policy-type-plugin:failing-file"] .dp-words')).toBe('<i>Name</i>')
    expect(text('[data-testid="detection-policy-detail-plugin:failing-file"]')).toBe('<script>x</script>')
    expect(row('plugin:failing-file').querySelector('i, script')).toBeNull()
  })

  it('A type nobody owns', async () => {
    // the policy names plugin:gone and no loaded plugin owns it
    await mountForm(read({ enabled: ['top', 'plugin:gone'] }), candidatesRead([plugin()]))
    // the row reads unregistered
    expect(chip(row('plugin:gone'))).toEqual({ state: 'unregistered', word: 'Unregistered', title: '' })
    expect(text('[data-testid="detection-policy-state-note-plugin:gone"]')).toBe(ACTIVE.unregistered)
    expect(row('plugin:gone').className).not.toContain('is-forbidden')
    // it stays removable: the checkbox is live and unticking drops it
    const input = body('[data-testid="detection-policy-tick-plugin:gone"]') as HTMLInputElement
    expect(input.disabled).toBe(false)
    await setTick('plugin:gone', false)
    expect(exists('[data-testid="detection-policy-type-plugin:gone"]')).toBe(false)
    // and the untick is the write (nothing blocks it: no issue, no Save button)
    expect(exists('[data-testid="detection-policy-issues"]')).toBe(false)
    expect(exists('[data-testid="detection-policy-save"]')).toBe(false)
    expect(puts()).toHaveLength(1)
    expect((puts()[0] as Call)[1].body).toEqual({ values: { fingerprint_policy: { enabled: ['top'] } } })
    // the typed "Add a plugin type" entry stays for such names: typed, it is the same unregistered row
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ plugins: [plugin()] })
    await w!.find('[data-testid="detection-policy-plugin-id"]').setValue('gone')
    await flushPromises()
    await click('[data-testid="detection-policy-plugin-add"]')
    expect(w!.emitted('update:modelValue')?.at(-1)).toEqual([['top', 'bottom', 'plugin:gone']])
    await w!.setProps({ modelValue: ['top', 'bottom', 'plugin:gone'] })
    await flushPromises()
    expect(chip(row('plugin:gone'))?.word).toBe('Unregistered')
  })
})

// ── what the requirement text adds: every state, the kept entry, the fallback ban ──

describe('every state renders, with the note on what its own field does meanwhile', () => {
  it('the three transient states (starting, down, unavailable) say failures wait for the plugin for a while when the type is the matching type', async () => {
    await mountTypes({
      plugins: [
        plugin({ type: 'plugin:starting', pluginId: 'acme.starting', detectorId: 's', name: 'Starting', state: 'starting' }),
        plugin({ type: 'plugin:down', pluginId: 'acme.down', detectorId: 'd', name: 'Down', state: 'down' }),
        plugin({ type: 'plugin:unavailable', pluginId: 'acme.mute', detectorId: 'u', name: '', state: 'unavailable' }),
      ],
      matchingType: 'plugin:starting',
    })
    expect(chip(row('plugin:starting'))).toEqual({ state: 'starting', word: 'Starting', title: 'acme.starting/s' })
    expect(text('[data-testid="detection-policy-state-note-plugin:starting"]')).toBe('Plugin acme.starting is starting. It adds nothing meanwhile. Failures wait for it for a while; if it is still not up, they match under the built-in fallback.')
    expect(chip(row('plugin:down'))).toEqual({ state: 'down', word: 'Down', title: 'acme.down/d' })
    // active only (not the matching type, not a suggestion): the type itself adds nothing
    expect(text('[data-testid="detection-policy-state-note-plugin:down"]')).toBe('Plugin acme.down is down. It adds nothing until it is back.')
    expect(chip(row('plugin:unavailable'))).toEqual({ state: 'unavailable', word: 'Unavailable', title: 'acme.mute/u' })
    expect(text('[data-testid="detection-policy-state-note-plugin:unavailable"]')).toBe('Plugin acme.mute is running, but its detectors are not available yet. It adds nothing until they are available again.')
    // whatever its state, a registered type is tickable (the policy names intent and the fallback is declared)
    for (const t of ['plugin:starting', 'plugin:down', 'plugin:unavailable']) expect((body(`[data-testid="detection-policy-tick-${t}"]`) as HTMLInputElement).disabled, t).toBe(false)
  })

  it('a suggestion row in each state says the walk skips the entry, never that matching waits', async () => {
    const states = ['starting', 'down', 'unavailable', 'disabled', 'conflict'] as const
    const tails: Record<string, string> = {
      starting: 'Suggestions skip it until it is up.',
      down: 'Suggestions skip it until it is back.',
      unavailable: 'Suggestions skip it until they are available again.',
      disabled: 'Suggestions skip it until it is enabled again.',
      conflict: 'Suggestions skip it until an operator resolves the conflict.',
    }
    for (const state of states) {
      await mountChain({ suggest: ['message', 'plugin:suggest-one'] }, { plugins: [suggestPlugin({ state })] })
      expect(chip(body('[data-testid="detection-policy-suggest-plugin:suggest-one"]'))?.state, state).toBe(state)
      const note = text('[data-testid="detection-policy-suggest-note-plugin:suggest-one"]')
      expect(note, state).toContain(`Plugin acme.suggest `)
      expect(note.endsWith(tails[state]!), `${state}: ${note}`).toBe(true)
      expect(note, state).not.toMatch(/matching|failures/i)
      w!.unmount()
      document.body.innerHTML = ''
    }
    // the suggestion's own warning rides under the note
    await mountChain({ suggest: ['plugin:suggest-one'] }, { plugins: [suggestPlugin({ state: 'down', warning: 'Read it before accepting.' })] })
    expect(text('[data-testid="detection-policy-suggest-note-plugin:suggest-one"]')).toBe(SUGGEST.down)
    expect(text('[data-testid="detection-policy-suggest-warning-plugin:suggest-one"]')).toBe('Plugin warning: Read it before accepting.')
  })

  it('conflict: a type two plugins declare is one row in its owner\'s state, and the note names the other plugin', async () => {
    await mountTypes({ plugins: [plugin({ pluginId: 'acme.two', state: 'conflict', name: 'Dup two' }), plugin({ pluginId: 'acme.one', state: 'running', name: 'Dup one' })] })
    expect(document.body.querySelectorAll('[data-testid="detection-policy-type-plugin:failing-file"]')).toHaveLength(1)
    expect(chip(row('plugin:failing-file'))).toEqual({ state: 'running', word: 'Running', title: 'acme.one/failing-file' })
    expect(text('[data-testid="detection-policy-ownership-plugin:failing-file"]')).toBe('Plugin acme.two declares this type too. Plugin acme.one owns it: its id sorts first.')
    // the ownership note is part of what the checkbox says about itself
    expect(body('[data-testid="detection-policy-tick-plugin:failing-file"]').getAttribute('aria-describedby')).toBe('dp-ownership-plugin:failing-file')
    // a conflict entry that is a type's only entry wears the conflict chip and the danger words
    w!.unmount()
    document.body.innerHTML = ''
    await mountTypes({ plugins: [plugin({ type: 'plugin:colliding', state: 'conflict' })] })
    expect(chip(row('plugin:colliding'))).toEqual({ state: 'conflict', word: 'Conflict', title: 'acme.failing-file/failing-file' })
    expect(text('[data-testid="detection-policy-state-note-plugin:colliding"]')).toBe('Plugin acme.failing-file conflicts with another plugin. It adds nothing until an operator resolves the conflict.')
  })

  it('the fallback never offers a plugin type', async () => {
    await mountChain({ fallback: 'bottom' }, { plugins: [plugin(), suggestPlugin()], pluginEntries: ['plugin:typed'] })
    expect(valuesOf('detection-policy-fallback')).toEqual([...FALLBACK_WINDOWS])
  })

  it('an entry the candidates read has not resolved is never called unregistered (kept while the read is pending or failed)', async () => {
    await mountTypes({ modelValue: ['top', 'plugin:there'], candidatesState: 'loading' })
    let r = row('plugin:there')
    expect(chip(r)).toBeNull()
    expect(r.className).toContain('is-unresolved')
    expect(r.textContent).toContain('Checking whether a plugin registers this type…')
    expect(r.textContent).not.toContain('No plugin registers')
    expect((body('[data-testid="detection-policy-tick-plugin:there"]') as HTMLInputElement).checked).toBe(true)
    // the read fails: still kept, honestly unchecked
    await w!.setProps({ candidatesState: 'error' })
    await flushPromises()
    r = row('plugin:there')
    expect(chip(r)).toBeNull()
    expect(r.textContent).toContain('Could not be checked: plugin types could not be loaded.')
    expect(r.textContent).not.toContain('No plugin registers')
    // the read lands without it: now, and only now, it is unregistered
    await w!.setProps({ candidatesState: 'ready' })
    await flushPromises()
    expect(chip(row('plugin:there'))?.word).toBe('Unregistered')
    // the read lands WITH it: the registered row replaces the guess
    await w!.setProps({ plugins: [plugin({ type: 'plugin:there', pluginId: 'acme.there', detectorId: 'there' })] })
    await flushPromises()
    expect(chip(row('plugin:there'))?.word).toBe('Running')
    expect(exists('[data-testid="detection-policy-state-note-plugin:there"]')).toBe(false)
    // under the matching type select the same entry says it is being checked
    w!.unmount()
    document.body.innerHTML = ''
    await mountChain({ primary: 'plugin:there' }, { candidatesState: 'loading' })
    expect(text('[data-testid="detection-policy-primary-plugin"]')).toBe('Checking whether a plugin registers this type…')
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))).toBeNull()
    await w!.setProps({ candidatesState: 'error' })
    await flushPromises()
    expect(text('[data-testid="detection-policy-primary-plugin"]')).toBe('Could not be checked: plugin types could not be loaded.')
    await w!.setProps({ candidatesState: 'ready' })
    await flushPromises()
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))?.word).toBe('Unregistered')
    expect(text('[data-testid="detection-policy-primary-plugin"]')).toBe(`Unregistered${MATCH.unregistered}`)
  })

  it('a viewer sees every state and no verb changes anything', async () => {
    await mountTypes({ plugins: [plugin({ state: 'down' })], modelValue: ['top', 'plugin:failing-file'], canEdit: false })
    expect(chip(row('plugin:failing-file'))?.word).toBe('Down')
    expect((body('[data-testid="detection-policy-tick-plugin:failing-file"]') as HTMLInputElement).disabled).toBe(true)
    await setTick('plugin:failing-file', false)
    expect(w!.emitted('update:modelValue')).toBeUndefined()
  })

  it('a row the read forbids is disabled with the read\'s reason (the generic row law), whatever its state', async () => {
    await mountTypes({ plugins: [plugin({ nameable: false, reason: 'The org plane lists org plugins only.' })] })
    expect((body('[data-testid="detection-policy-tick-plugin:failing-file"]') as HTMLInputElement).disabled).toBe(true)
    expect(text('[data-testid="detection-policy-reason-plugin:failing-file"]')).toBe('The org plane lists org plugins only.')
  })
})

// ── Requirement: The editor states that custom patterns run first ──────

describe('The editor states that custom patterns run first', () => {
  it('The note with patterns', async () => {
    // the project has three active custom patterns
    await mountForm(read(), candidatesRead([plugin()], customs({ active: 3, highestPriority: 5 })))
    expect(text('[data-testid="detection-policy-tier0"] .dp-t0-lead')).toBe('Custom patterns run before this policy and outrank it. They are managed under Defects, not here.')
    // "Defects" is the note's one link, to the same project's Defects view (where the customs are managed)
    const link = body('[data-testid="detection-policy-customs-link"]') as HTMLAnchorElement
    expect(link.tagName).toBe('A')
    expect(link.textContent).toBe('Defects')
    expect(link.getAttribute('href')).toContain('/projects/checkout/defects')
    // the note names the count three
    expect(text('[data-testid="detection-policy-tier0-facts"]')).toBe('3 active on this project·highest priority 5')
    // a custom pattern is offered as a policy type nowhere
    await click('[data-testid="manual-mode-fingerprint_policy.enabled"]')
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    await click('[data-testid="manual-mode-fingerprint_policy.suggest"]')
    expect(exists('[data-testid="detection-policy-suggest-add"]')).toBe(true)
    expect(valuesOf('detection-policy-primary').some((v) => v.includes('custom'))).toBe(false)
    expect(valuesOf('detection-policy-suggest-add').some((v) => v.includes('custom'))).toBe(false)
    expect([...document.body.querySelectorAll('[data-testid^="detection-policy-tick-"]')].some((n) => (n.getAttribute('data-testid') ?? '').includes('custom'))).toBe(false)
  })

  it('The note with none', async () => {
    // the read is still pending at first paint: the note is already there, holding its line
    let answer!: (v: unknown) => void
    await mountForm(read(), new Promise((resolve) => { answer = resolve }))
    const before = body('[data-testid="detection-policy-tier0"]')
    expect(text('[data-testid="detection-policy-tier0"] .dp-t0-lead')).toBe('Custom patterns run before this policy and outrank it. They are managed under Defects, not here.')
    expect(text('[data-testid="detection-policy-tier0-facts"]')).toBe('Loading…')
    // the project has no active custom patterns: the note reads so (it is never removed, so nothing below it moves)
    answer(candidatesRead([], customs({ active: 0, highestPriority: 0 })))
    await flushPromises()
    expect(body('[data-testid="detection-policy-tier0"]')).toBe(before)
    expect(text('[data-testid="detection-policy-tier0-facts"]')).toBe('None active on this project')
  })

  it('the fact line stays one line when the read fails or the server reports no count', async () => {
    await mountForm(read(), Promise.reject(new Error('Testorama is unreachable.')))
    expect(text('[data-testid="detection-policy-tier0-facts"]')).toBe('The count could not be loaded.')
    expect(exists('[data-testid="detection-policy-tier0"]')).toBe(true)
    // the error line names both halves of the read
    expect(text('[data-testid="detection-policy-candidates-error"]')).toBe(`${COPY.candidatesFailed} Testorama is unreachable.`)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(), { data: [], plane: 'project', runtime: true })
    expect(text('[data-testid="detection-policy-tier0-facts"]')).toBe('This server does not report the count.')
    expect(tier0Facts(customs({ active: 2, highestPriority: 0 }), 'ready')).toEqual(['2 active on this project', 'highest priority 0'])
    expect(tier0Facts({ ...customs(), highestPriority: undefined } as unknown as Tier0Descriptor, 'ready')).toEqual(['3 active on this project', ''])
    expect(tier0Facts(customs({ active: 0 }), 'ready')).toEqual(['None active on this project', ''])
    expect(tier0Facts(null, 'loading')).toEqual(['Loading…'])
  })
})

// ── Requirement: An inherited value states its plugin types' state ─────

describe("An inherited value states its plugin types' state", () => {
  it('A space policy names a disabled plugin', async () => {
    // the project inherits a matching type from its space, and that plugin is disabled
    await mountForm(readInherited({ primary: 'plugin:failing-file', enabled: ['top', 'bottom', 'plugin:failing-file'] }), candidatesRead([plugin({ state: 'disabled' })]))
    // the row is on Inherit, and the inherited value shows the Disabled chip in its provenance line
    expect(body('[data-testid="inherit-mode-fingerprint_policy.primary"]').getAttribute('aria-checked')).toBe('true')
    expect(inheritedChips('primary')).toEqual([{ type: 'plugin:failing-file', state: 'disabled' }])
    expect(text('[data-testid="inheritable-fingerprint_policy.primary"] [data-testid="detection-policy-inherited-value"]')).toBe('plugin:failing-fileDisabled')
    // the chip is spliced in after its own name: the line's text is the row's, with no second copy of a name
    expect(text('[data-testid="inherit-eff-fingerprint_policy.enabled"]').replace(/Disabled/g, '')).toBe('top, bottom, plugin:failing-filefrom the spaceall layers')
    expect(text('[data-testid="inheritable-fingerprint_policy.primary"] [data-testid="detection-policy-state"]')).toBe('Disabled')
    expect(text('[data-testid="inherit-eff-fingerprint_policy.primary"]')).toContain('from the space')
    // with the note that matching uses the built-in fallback
    expect(inheritedNote('primary', 'plugin:failing-file')).toBe(MATCH.disabled)
    // and no control to change it: no select, no tick, no reorder or remove, the Manual switch alone
    const primary = body('[data-testid="inheritable-fingerprint_policy.primary"]')
    expect(primary.querySelector('[data-testid="detection-policy-primary"]')).toBeNull()
    expect(primary.querySelector('input[type="checkbox"]')).toBeNull()
    expect(primary.querySelector('[data-testid^="detection-policy-suggest-"]')).toBeNull()
    // the same type in the inherited active set: that row states it too, with the matching sentence (the type is also the matching type)
    expect(inheritedChips('enabled')).toEqual([{ type: 'plugin:failing-file', state: 'disabled' }])
    expect(body('[data-testid="detection-policy-inherited-note-plugin:failing-file"]')).toBeTruthy()
    expect([...document.body.querySelectorAll('[data-testid^="detection-policy-inherited-note-"]')].map((n) => n.textContent?.trim())).toEqual([ACTIVE.disabledAlsoMatching, MATCH.disabled])
    // flipping the row to Manual mounts the editor, which states the same state its own way
    await click('[data-testid="manual-mode-fingerprint_policy.primary"]')
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))?.state).toBe('disabled')
    expect(inheritedChips('primary')).toEqual([])
  })

  it('An inherited running type stays quiet', async () => {
    // the project inherits an active types list naming a running plugin type with no warning
    await mountForm(readInherited({ enabled: ['top', 'bottom', 'plugin:failing-file'] }), candidatesRead([plugin()]))
    expect(inheritedChips('enabled')).toEqual([{ type: 'plugin:failing-file', state: 'running' }])
    expect(text('[data-testid="inheritable-fingerprint_policy.enabled"] [data-testid="detection-policy-state"]')).toBe('Running')
    // no note under the line (the chip stays: the state is stated)
    expect(exists('[data-testid="detection-policy-inherited-notes"]')).toBe(false)
    // a warning, though, is stated: the type is enabled
    await w!.setProps({})
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(readInherited({ enabled: ['top', 'bottom', 'plugin:failing-file'] }), candidatesRead([plugin({ warning: 'Groups by file only.' })]))
    expect(inheritedChips('enabled')[0]?.state).toBe('running')
    expect(text('[data-testid="detection-policy-inherited-warning-plugin:failing-file"]')).toBe('Plugin warning: Groups by file only.')
    expect(exists('[data-testid="detection-policy-inherited-note-plugin:failing-file"]')).toBe(false)
  })

  it('Inherited before the read answers', async () => {
    // pending
    let answer!: (v: unknown) => void
    await mountForm(readInherited({ enabled: ['top', 'bottom', 'plugin:gone'], suggest: ['message', 'plugin:also-gone'] }), new Promise((resolve) => { answer = resolve }))
    expect(inheritedChips('enabled')).toEqual([])
    expect(exists('[data-testid="detection-policy-inherited-chip-plugin:gone"]')).toBe(false)
    expect(text('[data-testid="detection-policy-inherited-note-plugin:gone"]')).toBe('Checking whether a plugin registers this type…')
    expect(text('[data-testid="detection-policy-inherited-note-plugin:also-gone"]')).toBe('Checking whether a plugin registers this type…')
    expect(document.body.querySelector('[data-testid="detection-policy-form"]')?.textContent).not.toContain('Unregistered')
    expect(document.body.querySelector('[data-testid="detection-policy-form"]')?.textContent).not.toContain('No plugin registers')
    // the read lands without them: unregistered now, in each field's own words
    answer(candidatesRead([]))
    await flushPromises()
    expect(inheritedChips('enabled')).toEqual([{ type: 'plugin:gone', state: 'unregistered' }])
    expect(text('[data-testid="detection-policy-inherited-note-plugin:gone"]')).toBe(ACTIVE.unregistered)
    expect(inheritedChips('suggest')).toEqual([{ type: 'plugin:also-gone', state: 'unregistered' }])
    expect(text('[data-testid="detection-policy-inherited-note-plugin:also-gone"]')).toBe(SUGGEST.unregistered)
    // failed
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(readInherited({ primary: 'plugin:gone' }), Promise.reject(new Error('Testorama is unreachable.')))
    expect(inheritedChips('primary')).toEqual([])
    expect(text('[data-testid="detection-policy-inherited-note-plugin:gone"]')).toBe('Could not be checked: plugin types could not be loaded.')
    expect(document.body.querySelector('[data-testid="detection-policy-form"]')?.textContent).not.toContain('Unregistered')
    expect(document.body.querySelector('[data-testid="detection-policy-form"]')?.textContent).not.toContain('No plugin registers')
  })
})

// ── the JS-off note (task 10's item from the first real-data screenshots) ──

describe('The JS-off note speaks only of JS types', () => {
  const NOTE = 'JS detectors are off on this server (triage.js_detectors). Ticked JS detector types are saved, but they do not run until an operator turns them on.'
  /** every word the form shows, whitespace folded */
  const formText = (): string => (body('[data-testid="detection-policy-form"]').textContent ?? '').replace(/\s+/g, ' ')
  /** the words that would claim a ticked type is idle; the note's own (JS) sentence is left out of the walk */
  const IDLE = /nothing runs|Ticked types are saved|adds nothing|\bidle\b/
  const formTextOutsideNote = (): string => formText().replace(NOTE, '')

  it('A plugin type is ticked while JS detectors are off', async () => {
    // JS detectors are off on the server, and the policy ticks a running plugin type under Active types
    await mountForm(read({ enabled: ['top', 'bottom', 'plugin:failing-file'] }), { ...candidatesRead([plugin()]), runtime: false })
    // the note says that ticked JS detector types are saved but do not run until an operator turns them on
    expect(document.body.querySelectorAll('[data-testid="detection-policy-runtime-off"]')).toHaveLength(1)
    expect(text('[data-testid="detection-policy-runtime-off"]')).toBe(NOTE)
    // it speaks of JS detector types only: it makes no claim about plugin types at all, and keeps the setting key
    expect(NOTE).toContain('Ticked JS detector types')
    expect(NOTE).toContain('(triage.js_detectors)')
    expect(NOTE).not.toMatch(/plugin/i)
    expect(NOTE).not.toContain('Ticked types are saved')
    // the copy laws: full stops between full sentences (a setting key's own dot is no boundary), sentence case, no em dash
    const sentences = NOTE.split(/(?<=\.)\s+/)
    expect(sentences).toHaveLength(2)
    for (const s of sentences) {
      expect(s.endsWith('.'), s).toBe(true)
      expect(s[0], s).toBe(s[0]!.toUpperCase())
    }
    expect(NOTE).not.toContain('—')
    // and it says nothing that denies the plugin type runs: the row is the running one, ticked and live, and carries no note at all
    expect(chip(row('plugin:failing-file'))).toEqual({ state: 'running', word: 'Running', title: 'acme.failing-file/failing-file' })
    const input = body('[data-testid="detection-policy-tick-plugin:failing-file"]') as HTMLInputElement
    expect(input.checked).toBe(true)
    expect(input.disabled).toBe(false)
    expect(exists('[data-testid="detection-policy-state-note-plugin:failing-file"]')).toBe(false)
    expect(row('plugin:failing-file').textContent).not.toMatch(IDLE)
    // nowhere else in the form either: the switch's old claim ("nothing runs") is gone for good
    expect(formTextOutsideNote()).not.toMatch(IDLE)
    // unticking the plugin type is the user's own act: the row stays live and the note does not change
    await setTick('plugin:failing-file', false)
    expect(text('[data-testid="detection-policy-runtime-off"]')).toBe(NOTE)
    w!.unmount()
    document.body.innerHTML = ''
    // a ticked JS detector type beside it is the type the note speaks of: still one note, the same words, and the plugin row untouched
    await mountForm(read({ enabled: ['top', 'bottom', 'js:p.checkout-shapes', 'plugin:failing-file'] }), { ...candidatesRead([plugin()]), data: [jsCand()], runtime: false })
    expect(document.body.querySelectorAll('[data-testid="detection-policy-runtime-off"]')).toHaveLength(1)
    expect(text('[data-testid="detection-policy-runtime-off"]')).toBe(NOTE)
    expect((body('[data-testid="detection-policy-tick-js:p.checkout-shapes"]') as HTMLInputElement).checked).toBe(true)
    expect((body('[data-testid="detection-policy-tick-plugin:failing-file"]') as HTMLInputElement).checked).toBe(true)
    expect(chip(row('plugin:failing-file'))?.word).toBe('Running')
    expect(row('plugin:failing-file').textContent).not.toMatch(IDLE)
    expect(formTextOutsideNote()).not.toMatch(IDLE)
    // the switch on: the note is gone
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read({ enabled: ['top', 'bottom', 'plugin:failing-file'] }), candidatesRead([plugin()]))
    expect(exists('[data-testid="detection-policy-runtime-off"]')).toBe(false)
    expect(formText()).not.toMatch(IDLE)
  })
})

// ── the summary sentence's name for a plugin type (the opus UI review's P2 on real data) ──

describe('The sentence names a described plugin type the way the select does', () => {
  const DESCRIBED = 'Failures try Failing file (plugin:failing-file) first. While it is unavailable, matching uses the built-in fallback. When nothing attaches, the message identity proposes a merge.'
  const BARE = 'Failures try the plugin type plugin:failing-file first. While it is unavailable, matching uses the built-in fallback. When nothing attaches, the message identity proposes a merge.'
  /** a stored policy whose matching type is the plugin type */
  const POLICY = { enabled: ['top', 'bottom', 'plugin:failing-file'], primary: 'plugin:failing-file' }

  it('the pure sentence: the registered rows name a described type; no rows (the read not in) or a never-described type keep the bare words', () => {
    const v: PolicyView = { enabled: POLICY.enabled, primary: 'plugin:failing-file', fallback: '', suggest: ['message'] }
    expect(policySentence(v, [], pluginRowsOf([plugin()], 'ready'))).toBe(DESCRIBED)
    expect(policySentence(v, [], pluginRowsOf([plugin({ name: '' })], 'ready'))).toBe(BARE)
    expect(policySentence(v, [], pluginRowsOf([plugin()], 'loading'))).toBe(BARE)
    expect(policySentence(v, [], pluginRowsOf([plugin()], 'error'))).toBe(BARE)
    // no rows given at all (the callers that predate the plugin types)
    expect(policySentence(v, [])).toBe(BARE)
  })

  it('the pure sentence, the suggestion clause: the same lookup names a described plugin there; no rows or a never-described one keep the bare words, and a JS type\'s naming is unchanged', () => {
    // THE RULING: the suggestion clause gets the same naming as the matching type (one described plugin reads by its name in both)
    const TAIL = 'When nothing attaches, the message identity proposes a merge, then '
    const s: PolicyView = { enabled: ['top', 'bottom'], primary: 'top', fallback: '', suggest: ['message', 'plugin:suggest-one'] }
    expect(policySentence(s, [], pluginRowsOf([suggestPlugin()], 'ready'))).toBe(`Failures match by the failing line (top). ${TAIL}Suggest one (plugin:suggest-one).`)
    // never described (no display name in the candidates), or the read not in: the bare words
    expect(policySentence(s, [], pluginRowsOf([suggestPlugin({ name: '' })], 'ready'))).toBe(`Failures match by the failing line (top). ${TAIL}the plugin type plugin:suggest-one.`)
    expect(policySentence(s, [], pluginRowsOf([suggestPlugin()], 'loading'))).toBe(`Failures match by the failing line (top). ${TAIL}the plugin type plugin:suggest-one.`)
    expect(policySentence(s, [], pluginRowsOf([suggestPlugin()], 'error'))).toBe(`Failures match by the failing line (top). ${TAIL}the plugin type plugin:suggest-one.`)
    expect(policySentence(s, [])).toBe(`Failures match by the failing line (top). ${TAIL}the plugin type plugin:suggest-one.`)
    // three in order: message first, a described plugin, a never-described one
    const three: PolicyView = { ...s, suggest: ['message', 'plugin:suggest-one', 'plugin:gone'] }
    expect(policySentence(three, [], pluginRowsOf([suggestPlugin()], 'ready'))).toBe(
      `Failures match by the failing line (top). ${TAIL}Suggest one (plugin:suggest-one), then the plugin type plugin:gone.`,
    )
    // a JS type's naming in this clause is unchanged: a JS detector never suggests, and it keeps the words it had (never its candidate name)
    const j: PolicyView = { ...s, suggest: ['js:p.checkout-shapes'] }
    expect(policySentence(j, [jsCand()], pluginRowsOf([suggestPlugin()], 'ready'))).toBe('Failures match by the failing line (top). When nothing attaches, the plugin type js:p.checkout-shapes proposes a merge.')
    // the matching type's own JS naming is the one it had
    const m: PolicyView = { ...s, primary: 'js:p.checkout-shapes' }
    expect(policySentence(m, [jsCand()], pluginRowsOf([suggestPlugin()], 'ready'))).toBe(
      `Failures try Checkout shapes (js:p.checkout-shapes) first. While it is unavailable, matching uses the built-in fallback. ${TAIL}Suggest one (plugin:suggest-one).`,
    )
  })

  it('a described plugin type reads Name (type) in the summary, running or disabled (a kept name is used: the candidates carry it)', async () => {
    await mountForm(read(POLICY), candidatesRead([plugin()]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(DESCRIBED)
    // the form the select labels it in
    expect(optionsOf('detection-policy-primary').find((o) => o.value === 'plugin:failing-file')?.label).toBe('plugin:failing-file (Failing file)')
    // the clause the review ruled stays: the sentence states the policy's rule, whatever the live state (the row's chip states that)
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))?.word).toBe('Running')
    // a window as the fallback keeps its own clause
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read({ ...POLICY, fallback: 'case_top' }), candidatesRead([plugin()]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe('Failures try Failing file (plugin:failing-file) first. While it is unavailable, matching falls back to the failing line, scoped to the testcase (case_top). When nothing attaches, the message identity proposes a merge.')
    // a disabled plugin keeps its last valid describe: the name is used, and the clause is the same
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(POLICY), candidatesRead([plugin({ state: 'disabled' })]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(DESCRIBED)
    expect(chip(body('[data-testid="detection-policy-primary-plugin"]'))?.word).toBe('Disabled')
  })

  it('a type that was never described keeps "the plugin type X"', async () => {
    // never described: the candidates carry no display name (design 2.1)
    await mountForm(read(POLICY), candidatesRead([plugin({ name: '' })]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(BARE)
    // the select says the type alone too
    expect(optionsOf('detection-policy-primary').find((o) => o.value === 'plugin:failing-file')?.label).toBe('plugin:failing-file')
    // while the candidates read is not in, no row exists to name the type: the bare words, never a stale name; the name arrives with the read
    let answer!: (v: unknown) => void
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(POLICY), new Promise((resolve) => { answer = resolve }))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(BARE)
    answer(candidatesRead([plugin()]))
    await flushPromises()
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(DESCRIBED)
    // a failed read: the bare words
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(POLICY), Promise.reject(new Error('Testorama is unreachable.')))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(BARE)
    // the plugin never named it at all (the unregistered typed entry): the bare words, as before
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read({ ...POLICY, primary: 'plugin:gone', enabled: ['top', 'bottom', 'plugin:gone'] }), candidatesRead([plugin()]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(BARE.replace('plugin:failing-file', 'plugin:gone'))
  })

  it('a described plugin on the suggestion list reads Name (type) too, the way the add select labels it; a never-described one keeps "the plugin type X"', async () => {
    // THE RULING: the suggestion clause gets the same naming. A stored policy whose list names a described plugin type after the message identity (a window as the matching type)
    const LIST = { enabled: ['top', 'bottom'], primary: 'top', suggest: ['message', 'plugin:suggest-one'] }
    const HEAD = 'Failures match by the failing line (top). '
    const TAIL = 'When nothing attaches, the message identity proposes a merge, then '
    await mountForm(read(LIST), candidatesRead([suggestPlugin()]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}Suggest one (plugin:suggest-one).`)
    // the name is the one the add select labels the type with (the select offers the types not on the list yet, so it is read with the list holding the message identity alone)
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read({ ...LIST, suggest: ['message'] }), candidatesRead([suggestPlugin()]))
    expect(optionsOf('detection-policy-suggest-add').find((o) => o.value === 'plugin:suggest-one')?.label).toBe('plugin:suggest-one (Suggest one)')
    // choosing it there names it at once
    await pick('detection-policy-suggest-add', 'plugin:suggest-one')
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}Suggest one (plugin:suggest-one).`)
    // the type alone on the list
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read({ ...LIST, suggest: ['plugin:suggest-one'] }), candidatesRead([suggestPlugin()]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}When nothing attaches, Suggest one (plugin:suggest-one) proposes a merge.`)
    // never described: the bare words
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(LIST), candidatesRead([suggestPlugin({ name: '' })]))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}the plugin type plugin:suggest-one.`)
    // while the candidates read is not in: the bare words, never a stale name; the name arrives with the read
    let answer!: (v: unknown) => void
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(LIST), new Promise((resolve) => { answer = resolve }))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}the plugin type plugin:suggest-one.`)
    answer(candidatesRead([suggestPlugin()]))
    await flushPromises()
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}Suggest one (plugin:suggest-one).`)
    // a failed read: the bare words
    w!.unmount()
    document.body.innerHTML = ''
    await mountForm(read(LIST), Promise.reject(new Error('Testorama is unreachable.')))
    expect(text('[data-testid="detection-policy-sentence"]')).toBe(`${HEAD}${TAIL}the plugin type plugin:suggest-one.`)
  })
})

// ── the laws, pinned at the source ──────────────────────────────────────

const dir = join(import.meta.dirname, '..', 'src', 'components', 'settings')
const src = (f: string): string => readFileSync(join(dir, f), 'utf8')
const FAMILY = ['DetectionPolicyStateChip.vue', 'DetectionPolicyInheritedPlugins.vue', 'DetectionPolicyActiveTypes.vue', 'DetectionPolicyChain.vue', 'DetectionPolicyForm.vue', 'InheritableSetting.vue']

describe('the laws the plugin rows are held to', () => {
  it('every string the plugin rows can show passes the product-words law (no em dash, no tier jargon, no generation; sentences in sentence case)', () => {
    // labels and sentences: sentence case, no em dash, no jargon
    const states = ['running', 'starting', 'down', 'unavailable', 'disabled', 'conflict', 'unregistered'] as const
    const strings: string[] = [
      COPY.pluginRowWords,
      COPY.pluginCheckingRow,
      COPY.pluginUncheckedRow,
      COPY.pluginActiveMeanwhile,
      COPY.tier0Lead,
      COPY.tier0Where,
      COPY.tier0NotHere,
      COPY.tier0Loading,
      COPY.tier0Failed,
      COPY.tier0Absent,
      COPY.candidatesFailed,
      COPY.uncheckedRow,
      ...states.flatMap((s) => [COPY.pluginLead(s, 'Plugin acme.one', ''), COPY.pluginLead(s, 'Plugin acme.one', 'plugins acme.two and acme.three'), ...(['matching', 'suggestion', 'active'] as const).map((c) => COPY.pluginTail(s, c))]),
      COPY.pluginAlsoDeclared(['acme.two', 'acme.three'], 'Plugin acme.one'),
      COPY.pluginAlsoDeclared(['acme.two'], 'This plugin'),
      ...Object.values(PLUGIN_STATE_LABEL),
    ]
    // the fact line's items are facts: lowercase by design, like `confidence: medium` (the jargon law only)
    const facts = [COPY.tier0Count(0), COPY.tier0Count(1200), COPY.tier0Priority(5), COPY.pluginWarningLead]
    for (const s of [...strings, ...facts]) {
      expect(s, s).not.toContain('—')
      expect(s, s).not.toMatch(/tier-0/i)
      expect(s, s).not.toMatch(/\bgenerations?\b/i)
      expect(s.trim(), s).toBe(s)
      // one word for the fallback: the spec's
      expect(s, s).not.toContain('built-in rule')
    }
    for (const s of strings.filter((x) => x !== '')) expect(s[0], s).toBe(s[0]!.toUpperCase())
  })

  it('status is never color alone: every state has its word, and the tones follow what the reader must do', () => {
    const states = ['running', 'starting', 'down', 'disabled', 'conflict', 'unavailable', 'unregistered'] as const
    for (const s of states) {
      expect(PLUGIN_STATE_LABEL[s], s).toBeTruthy()
      expect(PLUGIN_STATE_TONE[s], s).toBeTruthy()
    }
    // starting: wait (info); down, unavailable, disabled: wait, and tell an operator if it persists or change the policy (warning); conflict: an operator must fix it (danger); unregistered: nothing yet (neutral)
    expect(PLUGIN_STATE_TONE).toEqual({ running: 'success', starting: 'info', down: 'warning', unavailable: 'warning', disabled: 'warning', conflict: 'danger', unregistered: 'neutral' })
    // the chip's own source paints every toned state, and disabled sits in the WARNING group with down and unavailable
    const chipSrc = src('DetectionPolicyStateChip.vue')
    for (const s of ['running', 'starting', 'down', 'conflict', 'unavailable'] as const) expect(chipSrc, s).toContain(`.dps.is-${s}`)
    expect(chipSrc).toMatch(/\.dps\.is-down,\s*\.dps\.is-unavailable,\s*\.dps\.is-disabled\s*{[^}]*--color-intent-warning-text/s)
    expect(chipSrc).not.toMatch(/\.dps\.is-disabled\s*\{[^}]*--color-intent-(?:success|info|danger)/)
    expect(chipSrc).toMatch(/\.dps\.is-unregistered\s*{[^}]*border-style:\s*dashed;/s)
    expect(chipSrc).not.toMatch(/--color-status-/)
  })
})

describe('SOURCE PINS (a scan of the style text, not behaviour): the layouts and the motion declarations', () => {
  it('SOURCE PIN: the 390 and 1440 layouts: the house breakpoints only, the first-line cells of a suggestion row are placed by name, the plugin lines fold under the type, the note is the note recipe', () => {
    const chain = src('DetectionPolicyChain.vue')
    for (const f of FAMILY) {
      for (const m of src(f).matchAll(/@media\s*\(\s*(?:min-|max-)?width\s*:\s*(\d+)px/g)) expect([640, 641, 1023, 1024], `${f} ${m[0]}`).toContain(Number(m[1]))
    }
    for (const cls of ['dpc-order', 'dpc-type', 'dpc-conf', 'dpc-actions']) expect(chain, cls).toMatch(new RegExp(`\\.${cls}\\s*{[^}]*grid-row:\\s*1;`, 's'))
    expect(chain).toMatch(/\.dpc-plugin-note,\s*\.dpc-row \.dpc-warning\s*{[^}]*grid-column:\s*2\s*\/\s*-1;/s)
    // the actions keep their room at 640 and below (the pinned touch-target rule)
    // (the sweep (fix-test-mechanics-batch item 1): the pins name their
    // rules under the tier's media — the old zone window read from the
    // media anchor to EOF and matched the declarations in ANY later
    // rule, inside the media or out)
    const walkRules = (text: string, prelude: string): { selector: string; body: string }[] => {
      const out: { selector: string; body: string }[] = []
      const t = text.replace(/\/\*[\s\S]*?\*\//g, '')
      let i = 0
      while (i < t.length) {
        const open = t.indexOf('{', i)
        if (open === -1) break
        const selector = t.slice(i, open).trim()
        let depth = 1
        let j = open + 1
        while (j < t.length && depth > 0) {
          if (t[j] === '{') depth++
          else if (t[j] === '}') depth--
          j++
        }
        const body = t.slice(open + 1, j - 1)
        if (selector.startsWith('@')) out.push(...walkRules(body, `${prelude}${selector} `))
        else out.push({ selector: `${prelude}${selector}`, body })
        i = j
      }
      return out
    }
    const mobile = walkRules(chain.slice(chain.indexOf('<style'), chain.lastIndexOf('</style>')).replace(/<\/?style\b[^>]*>/g, ''), '')
    const norm = (s: string): string => s.replace(/\s+/g, ' ')
    const mediaActions = mobile.filter(
      (r) => norm(r.selector).startsWith('@media (max-width: 640px) ') && norm(r.selector).endsWith('.dpc-actions'),
    )
    expect(mediaActions, 'the .dpc-actions rule under the 640 media').toHaveLength(1)
    expect(mediaActions[0]!.body).toMatch(/padding-block:\s*10px/)
    expect(mediaActions[0]!.body).toMatch(/margin-bottom:\s*var\(--tor-space-2\)/)
    // the state notes are the form's note recipe, and drop their indent at 640 and below
    expect(chain).toMatch(/\.dpc-note,\s*\.dpc-plugin,\s*\.dpc-plugin-note,\s*\.dpc-warning\s*{[^}]*font-size:\s*var\(--tor-text-xs\);[^}]*color:\s*var\(--color-text-secondary\);/s)
    const mediaNotes = mobile.filter(
      (r) => norm(r.selector).startsWith('@media (max-width: 640px) ') && norm(r.selector).endsWith('.dpc-warning'),
    )
    expect(mediaNotes, 'the .dpc-plugin-note/.dpc-warning rule under the 640 media').toHaveLength(1)
    expect(mediaNotes[0]!.body).toMatch(/padding-left:\s*0/)
  })

  it('SOURCE PIN: reduced motion is respected by construction: the family declares no motion of its own', () => {
    for (const f of FAMILY) {
      const s = src(f)
      const style = s.slice(s.indexOf('<style'))
      // the only motion in the family is the row hover wash and the arrival flash, both through the tokens
      for (const m of style.matchAll(/^\s*(?:transition|animation)\s*:\s*([^;]+)/gm)) {
        const value = m[1]!
        const stripped = value.replace(/var\(--tor-[a-z0-9-]+\)/g, 'TOKEN').replace(/tor-flash/g, 'KEYFRAME')
        expect(stripped, `${f}: ${value.trim()}`).not.toMatch(/\d/)
        expect(stripped, `${f}: ${value.trim()}`).not.toMatch(/cubic-bezier/)
      }
      expect(s).not.toMatch(/@media\s*\(\s*prefers-reduced-motion/) // the one reduce block lives in base.css and tokens.css
    }
    // the chip alone declares nothing that moves
    expect(src('DetectionPolicyStateChip.vue')).not.toMatch(/\b(?:transition|animation)\s*:/)
  })

  it('SOURCE PIN: every glyph is a TorIcon name and no raw SVG or typed arrow ships in the family', () => {
    for (const f of FAMILY) {
      const s = src(f)
      expect(s, f).not.toMatch(/<svg\b/)
      expect(s, f).not.toMatch(/allureIcons\.|lucide-vue-next/)
      expect(s, f).not.toMatch(/[→←↑↓▲▼]\s*<\/(?:span|button)>/) // a typed arrow standing in for a glyph
    }
  })
})
