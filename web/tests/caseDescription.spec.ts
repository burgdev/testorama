/**
 * Component tests for the case-descriptions web half (openspec
 * add-case-descriptions-versions, tasks 2 + 3):
 * - CaseDescriptionCard: markdown body via the shared foundation, the
 *   synced/pinned state lines, the edit flow (PUT + revision toast +
 *   byte-cap guard), the reset-to-latest inline confirm, write gating,
 *   the promoted label chips, the honest fetch-error state;
 * - CaseChangelogPanel: revision rows render the increment with the
 *   version tag BESIDE it (never replacing), the CREV short id (full
 *   id in the title), and the bounded value excerpt;
 * - LabelKindRegistry: the useCase chip toggles and the full-document
 *   PUT carries it;
 * - CaseVersionLabelForm: the qualified-key editor writes the project
 *   KV plane, the global plane encodes the JSON string, and a bad
 *   label-kind shape is blocked client-side.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount as mountRaw, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  return {
    ...actual,
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob: vi.fn(),
    storedKey: () => '',
  }
})

import CaseDescriptionCard from '@/components/cases/CaseDescriptionCard.vue'
import CaseChangelogPanel from '@/components/cases/CaseChangelogPanel.vue'
import LabelKindRegistry from '@/components/settings/LabelKindRegistry.vue'
import CaseVersionLabelForm from '@/components/settings/CaseVersionLabelForm.vue'
import type { CaseDescription, ChangelogEntry, LabelKind } from '@/api/types'
import { drainToasts, toastsOf } from './helpers/stableFact'

const { routeState } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'p1', caseId: 'c1' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
}))
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (t: unknown) => ({ href: `#${JSON.stringify(t)}` }) }),
}))

const now = Date.now()

function description(over: Partial<CaseDescription> = {}): CaseDescription {
  return {
    caseId: 'c1',
    description: '## What this covers\n\nThe happy path and the retry edge.',
    pinned: false,
    sourceAt: now - 86_400_000,
    labels: [
      { name: 'epic', value: 'Checkout' },
      { name: 'severity', value: 'critical' },
    ],
    revisionCount: 2,
    ...over,
  }
}

function revisionEntry(over: Partial<ChangelogEntry> = {}): ChangelogEntry {
  return {
    id: 'e1',
    actor: 'user:u-1',
    action: 'case.description.edit',
    after: {
      revision: 'crev_01JDM8P5V2KQ4RW67ABCD',
      number: 7,
      kind: 'description',
      tag: '2.4.1',
      value: 'The rewritten description text.',
    },
    createdAt: now - 1000,
    ...over,
  }
}

function kind(over: Partial<LabelKind> & { kind: string }): LabelKind {
  return {
    displayName: '',
    position: 0,
    useTree: false,
    useMetadata: true,
    useFacet: false,
    useCase: false,
    hidden: false,
    status: 'default',
    ...over,
  }
}

type Route = { re: RegExp; resp: unknown; status?: number; method?: string }
const routes: Route[] = []
function routeApi(re: RegExp, resp: unknown, status = 200, method?: string) {
  routes.push({ re, resp, status, method })
}
function installApiRouter() {
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    const r = [...routes].reverse().find((x) => x.re.test(path) && (x.method ?? 'GET') === method)
    if (!r) throw new Error(`unexpected api call: ${method} ${path}`)
    if ((r.status ?? 200) >= 400) {
      const err = new Error('rejected by the server') as Error & { guidance?: string }
      err.guidance = 'fix the payload'
      throw err
    }
    return Promise.resolve(r.resp)
  })
}

// the live consumers need the dead-fetcher arm (no transport in jsdom)
import { useLiveStore } from '@/stores/live'
function armLive() {
  const live = useLiveStore()
  live.subscribe({ topics: [] }, {
    fetcher: () =>
      new Promise<Response>(() => {
        /* never resolves */
      }),
  })()
  return live
}

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
const mount = ((comp: Parameters<typeof mountRaw>[0], opts?: Parameters<typeof mountRaw>[1]) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  const w = mountRaw(comp, { ...opts, global: { ...opts?.global, plugins } })
  mountedWrappers.push(w)
  return w
}) as typeof mountRaw

let consoleWarn: ReturnType<typeof vi.spyOn> | null = null

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  apiMock.mockReset()
  installApiRouter()
  routes.length = 0
  routeState.params = { project: 'p1', caseId: 'c1' }
  routeState.query = {}
  consoleWarn = vi.spyOn(console, 'warn').mockImplementation(() => {})
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  consoleWarn?.mockRestore()
})

function lastToast(w: VueWrapper): string {
  return toastsOf(w).at(-1)?.text ?? ''
}

// ── CaseDescriptionCard ────────────────────────────────────────────────────

describe('CaseDescriptionCard', () => {
  it('renders the markdown body through the shared foundation and the synced line with the short date', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description() })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: false } })
    await flushPromises()
    expect(w.find('[data-testid="tor-markdown"]').exists()).toBe(true)
    expect(w.find('[data-testid="tor-markdown"]').text()).toContain('What this covers')
    const synced = w.find('[data-testid="case-description-synced"]')
    expect(synced.exists()).toBe(true)
    expect(synced.text()).toContain('synced from the latest result')
    expect(synced.text()).toMatch(/· [A-Z][a-z]{2} \d{1,2}$/) // the short date
    expect(w.find('[data-testid="case-description-pinned"]').exists()).toBe(false)
  })

  it('renders the promoted label chips (kind asc, value asc) with kind titles', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description() })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: false } })
    await flushPromises()
    const chips = w.findAll('[data-testid="case-labels"] .lchip')
    expect(chips).toHaveLength(2)
    expect(chips[0]!.attributes('data-kind')).toBe('epic')
    expect(chips[0]!.attributes('title')).toBe('epic: Checkout')
    expect(chips[1]!.attributes('data-kind')).toBe('severity')
    expect(chips[1]!.text()).toContain('critical')
  })

  it('shows the pinned state and gates every verb on write standing', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description({ pinned: true, sourceAt: 0 }) })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: false } })
    await flushPromises()
    expect(w.find('[data-testid="case-description-pinned"]').text()).toContain('manual edit')
    expect(w.find('[data-testid="case-description-edit"]').exists()).toBe(false)
    expect(w.find('[data-testid="case-description-reset"]').exists()).toBe(false)
  })

  it('edits: PUT with the body, revision toast carries number + tag, reload answers pinned', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description() })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: true } })
    await flushPromises()
    await w.find('[data-testid="case-description-edit"]').trigger('click')
    await flushPromises()
    const input = w.find('[data-testid="case-description-md-input"]')
    expect(input.exists()).toBe(true)
    ;(input.element as HTMLTextAreaElement).value = 'The edited body'
    await input.trigger('input')
    routeApi(/\/testcases\/c1\/description$/, { data: { id: 'crev_01JDABC', number: 3, kind: 'description', tag: '2.4.1', author: 'user:u-1', value: 'The edited body', createdAt: now } }, 200, 'PUT')
    routeApi(/\/testcases\/c1\/description$/, { data: description({ description: 'The edited body', pinned: true, sourceAt: 0 }) })
    await w.find('[data-testid="case-description-save"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/description',
      expect.objectContaining({ method: 'PUT', body: { description: 'The edited body' } }),
    )
    expect(lastToast(w)).toContain('revision 3')
    expect(lastToast(w)).toContain('2.4.1')
    expect(w.find('[data-testid="case-description-pinned"]').exists()).toBe(true)
    expect(w.find('[data-testid="case-description-editor"]').exists()).toBe(false)
  })

  it('blocks an over-cap draft (bytes, not code units) before the trip', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description() })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: true } })
    await flushPromises()
    await w.find('[data-testid="case-description-edit"]').trigger('click')
    await flushPromises()
    const input = w.find('[data-testid="case-description-md-input"]')
    // 4-byte emoji: 33k chars = 132k bytes > 64 KiB while < 64k code units
    ;(input.element as HTMLTextAreaElement).value = '😀'.repeat(33_000)
    await input.trigger('input')
    await flushPromises()
    expect(w.find('[data-testid="case-description-cap"]').exists()).toBe(true)
    expect(w.find('[data-testid="case-description-save"]').attributes('disabled')).toBeDefined()
    expect(apiMock).not.toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/description',
      expect.objectContaining({ method: 'PUT' }),
    )
  })

  it('reset to latest: the inline confirm precedes the POST, then the state re-syncs', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description({ pinned: true, sourceAt: 0 }) })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: true } })
    await flushPromises()
    const reset = w.find('[data-testid="case-description-reset"]')
    expect(reset.exists()).toBe(true)
    await reset.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="case-description-reset-confirm"]').exists()).toBe(true)
    routeApi(/\/description\/reset$/, { data: description() }, 200, 'POST')
    routeApi(/\/testcases\/c1\/description$/, { data: description() })
    await w.find('[data-testid="case-description-reset-confirm-verb"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/testcases/c1/description/reset',
      expect.objectContaining({ method: 'POST' }),
    )
    expect(lastToast(w)).toContain('reset')
    expect(w.find('[data-testid="case-description-pinned"]').exists()).toBe(false)
  })

  it('degrades alone on a fetch error: the compact retry note, never a crash', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: null }, 500)
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: true } })
    await flushPromises()
    const err = w.find('[data-testid="case-description-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('did not load')
    expect(w.find('[data-testid="case-description-edit"]').exists()).toBe(false)
  })

  it('renders NOTHING on a 404 (the seam\'s interim state: an absent surface, never an error wall)', async () => {
    armLive()
    const { ApiError } = await import('@/api/client')
    apiMock.mockImplementation(() => Promise.reject(new ApiError(404, 'not-found', 'no such case')))
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: true } })
    await flushPromises()
    expect(w.find('[data-testid="case-description"]').exists()).toBe(false)
    expect(w.find('[data-testid="case-description-error"]').exists()).toBe(false)
  })

  it('renders the quiet empty state when the newest result carries no description', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/description$/, { data: description({ description: '', sourceAt: 0, labels: [] }) })
    const w = mount(CaseDescriptionCard, { props: { project: 'p1', caseId: 'c1', canWrite: false } })
    await flushPromises()
    expect(w.find('[data-testid="case-description-empty"]').text()).toContain('newest result carries none')
    expect(w.find('[data-testid="case-labels"]').exists()).toBe(false)
  })
})

// ── CaseChangelogPanel: the revision timeline rides the ONE changelog ─────

describe('CaseChangelogPanel revision rows', () => {
  function mountPanel() {
    return mount(CaseChangelogPanel, { props: { project: 'p1', caseId: 'c1' } })
  }

  it('renders the increment with the tag BESIDE it, the CREV short id, and the value excerpt', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/changelog$/, {
      data: [revisionEntry()],
      page: { total: 1 },
    })
    const w = mountPanel()
    await flushPromises()
    expect(w.text()).toContain('description edited')
    const rev = w.find('[data-testid="rev-7"]')
    expect(rev.exists()).toBe(true)
    expect(rev.text()).toContain('rev 7')
    expect(rev.text()).toContain('2.4.1') // the tag beside the increment
    // the ULID display law: CREV- + last 7, full id in the title
    expect(rev.text()).toContain('CREV-W67ABCD')
    expect(w.find('.rev-id').attributes('title')).toBe('crev_01JDM8P5V2KQ4RW67ABCD')
    // the capture date reads the DESIGN.md short date (in the tag title)
    expect(w.find('.rev-tag').attributes('title')).toMatch(/captured [A-Z][a-z]{2} \d{1,2}/)
    expect(w.find('[data-testid="rev-value"]').text()).toContain('rewritten description')
  })

  it('renders an untagged revision without the tag chip (a legal state)', async () => {
    armLive()
    const entry = revisionEntry()
    ;(entry.after as Record<string, unknown>).tag = ''
    routeApi(/\/testcases\/c1\/changelog$/, { data: [entry], page: { total: 1 } })
    const w = mountPanel()
    await flushPromises()
    expect(w.find('[data-testid="rev-7"]').exists()).toBe(true)
    expect(w.find('.rev-tag').exists()).toBe(false)
  })

  it('labels the reset action and keeps ordinary rows on the snapshot grammar', async () => {
    armLive()
    routeApi(/\/testcases\/c1\/changelog$/, {
      data: [
        revisionEntry({ id: 'e0', action: 'case.description.reset', after: { revision: 'crev_01JDM8P5V2KQ4RW67XYZ', number: 8, kind: 'pin', value: '' } }),
        { id: 'e2', actor: 'anonymous', action: 'case.comment.create', after: { commentId: 'k1' }, createdAt: now },
      ],
      page: { total: 2 },
    })
    const w = mountPanel()
    await flushPromises()
    expect(w.text()).toContain('description reset')
    // the generic row keeps its before→after snapshot pair
    const snap = w.find('[data-action="case.comment.create"] .lsnap')
    expect(snap.exists()).toBe(true)
    expect(snap.text()).toContain('commentId')
    // revision rows do NOT duplicate their meta as snapshot pairs
    expect(w.find('[data-action="case.description.reset"] .lsnap').exists()).toBe(false)
  })
})

// ── LabelKindRegistry: the useCase chip ────────────────────────────────────

describe('LabelKindRegistry useCase toggle', () => {
  it('renders the case label chip and carries useCase in the full-document PUT', async () => {
    routeApi(/\/settings\/label-kinds$/, { data: [kind({ kind: 'severity', useCase: false })] })
    const w = mount(LabelKindRegistry, { props: { project: 'p1' } })
    await flushPromises()
    const chip = w.find('[data-testid="lk-severity-useCase"]')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('case label')
    expect(chip.attributes('aria-pressed')).toBe('false')
    routeApi(/\/settings\/label-kinds\/severity$/, { data: kind({ kind: 'severity', useCase: true }) }, 200, 'PUT')
    await chip.trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/settings/label-kinds/severity',
      expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ useCase: true }) }),
    )
    expect(w.find('[data-testid="lk-severity-useCase"]').attributes('aria-pressed')).toBe('true')
  })
})

// ── CaseVersionLabelForm ───────────────────────────────────────────────────

describe('CaseVersionLabelForm', () => {
  it('project scope: inherit mode first; a manual save writes the KV plane with the qualified key', async () => {
    // the project's effective read answers the label (openspec effective-version-label): no row on either plane
    const effective = (value: string, source: 'project' | 'global' | 'default') =>
      routeApi(/\/projects\/p1\/settings\/effective$/, { data: [], caseVersionLabel: { value, source } })
    effective('', 'default')
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    // no Save button at all: the form autosaves (add-ui-page-anatomy task 4.F, design 10)
    expect(w.find('[data-testid="cvl-save"]').exists()).toBe(false)
    // the Manual switch writes its own act at once (the UI review of round 1, item 3: with no stored
    // row it PUTs the seeded value, here Off, so the row persists on the switch; F's edit to A2's
    // test, red by that change: its "typing alone never writes" counted ANY PUT)
    const puts = () => apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method === 'PUT').length
    routeApi(/\/projects\/p1\/settings$/, { data: null }, 200, 'PUT')
    effective('', 'project') // the read after the switch's write finds the row it wrote
    await w.find('[data-testid="manual-mode-cases.version_label"]').trigger('click')
    await flushPromises()
    expect(puts(), 'the switch wrote its own act').toBe(1)
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/settings',
      expect.objectContaining({ method: 'PUT', body: { values: { 'cases.version_label': '' } } }),
    )
    await w.find('[data-testid="cvl-qual-property"]').trigger('click')
    const key = w.find('[data-testid="cvl-key"]')
    ;(key.element as HTMLInputElement).value = 'build.version'
    await key.trigger('input')
    // typing alone never writes: the key commits on its change (blur or Enter); the one PUT so far is the switch's own
    expect(puts(), 'typing alone never writes').toBe(1)
    effective('property:build.version', 'project') // the read after the key's write
    await key.trigger('change')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/settings',
      expect.objectContaining({ method: 'PUT', body: { values: { 'cases.version_label': 'property:build.version' } } }),
    )
    // silent on success: the per-write toast went with the Save button
    expect(w.text()).not.toContain('unsaved')
  })

  it('project scope: reset drops the project row (inherit again)', async () => {
    const effective = (value: string, source: 'project' | 'global' | 'default') =>
      routeApi(/\/projects\/p1\/settings\/effective$/, { data: [], caseVersionLabel: { value, source } })
    effective('property:v', 'project')
    // under an override the instance read is still asked (the chain's global row)
    routeApi(/^\/api\/v1\/settings$/, { data: [{ name: 'cases.version_label', value: '"label:version"' }] })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'project', project: 'p1' } })
    await flushPromises()
    expect(w.text()).toContain('property:v') // the chain display names the project layer
    routeApi(/\/projects\/p1\/settings\/cases.version_label$/, { data: null }, 200, 'DELETE')
    effective('label:version', 'global') // the read after the reset answers the inherited value
    await w.find('[data-testid="inherit-mode-cases.version_label"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/p1/settings/cases.version_label',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })

  it('global scope: the write JSON-encodes the string (the Go reader unmarshals it)', async () => {
    routeApi(/^\/api\/v1\/settings$/, { data: [{ name: 'cases.version_label', value: '"label:version"' }] })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    // the stored value unwraps into the editor
    expect((w.find('[data-testid="cvl-key"]').element as HTMLInputElement).value).toBe('version')
    expect(w.find('[data-testid="cvl-qual-label"]').attributes('aria-checked')).toBe('true')
    const key = w.find('[data-testid="cvl-key"]')
    ;(key.element as HTMLInputElement).value = 'release'
    await key.trigger('input')
    routeApi(/^\/api\/v1\/settings$/, { data: [{ name: 'cases.version_label', value: '"label:release"' }] }, 200, 'PUT')
    // the key's commit (blur or Enter) writes at once: no Save click
    await key.trigger('change')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/settings',
      expect.objectContaining({ method: 'PUT', body: { name: 'cases.version_label', value: '"label:release"', secret: false } }),
    )
  })

  it('blocks a bad label-kind shape client-side (the server 400 never happens)', async () => {
    routeApi(/^\/api\/v1\/settings$/, { data: [] })
    const w = mount(CaseVersionLabelForm, { props: { scope: 'global' } })
    await flushPromises()
    // Off is selected: the key input waits for a qualifier
    await w.find('[data-testid="cvl-qual-label"]').trigger('click')
    await flushPromises()
    const key = w.find('[data-testid="cvl-key"]')
    expect((key.element as HTMLInputElement).disabled).toBe(false)
    ;(key.element as HTMLInputElement).value = 'bad kind!'
    await key.trigger('input')
    await flushPromises()
    // the inline law note renders at the field, the field is marked invalid, and the commit never writes
    expect(w.find('.key-err').text()).toContain('1-128 chars')
    expect(w.find('[data-testid="cvl-key"]').attributes('aria-invalid')).toBe('true')
    await key.trigger('change')
    await flushPromises()
    expect(apiMock).not.toHaveBeenCalledWith('/api/v1/settings', expect.objectContaining({ method: 'PUT' }))
  })
})
