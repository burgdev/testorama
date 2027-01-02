/**
 * Milestones spec (openspec add-analytics-foundations §4, wave 1):
 * the pure view models (verdict, readiness, transitions, re-derive
 * copy, typed-dimension confidence) + the MilestonesView wiring (list,
 * unassigned bucket via RSQL milestone=isnull=true, create, the 404
 * degraded state) + the census expand + status transitions + rename.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper, RouterLinkStub } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { reactive } from 'vue'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { openLayers, popLayer } from '@/components/ui/layers'
import { routerKey } from 'vue-router'

// read at MODULE scope (the listsScrollTables scrollLaw precedent) —
// and URL-free: this spec's import graph swaps a jsdom-flavored URL
// global in, whose new URL(rel, import.meta.url) mis-resolves '..'-
// relative file bases against the document origin; vitest always runs
// with cwd at the config root (web/), so the resolved path sidesteps
// the constructor entirely
const milestonesTableSrc = readFileSync(
  resolve(process.cwd(), 'src/components/milestones/MilestonesTable.vue'),
  'utf8',
)
// the row menu (both tier forms' ⋮ and its popover) is its own component
// since the List anatomy (task 2.A1b)
const milestoneRowMenuSrc = readFileSync(
  resolve(process.cwd(), 'src/components/milestones/MilestoneRowMenu.vue'),
  'utf8',
)
// the view (the Re-derive placement, P1-1) and the panel's own source
const milestonesViewSrc = readFileSync(resolve(process.cwd(), 'src/views/MilestonesView.vue'), 'utf8')
const reDerivePanelSrc = readFileSync(
  resolve(process.cwd(), 'src/components/milestones/ReDerivePanel.vue'),
  'utf8',
)

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

// the view reads its project from the route; specs mount it without a
// router (a static route object is the whole contract it needs)
const routeMock = reactive({ params: { project: 'demo' }, query: {} as Record<string, string> })
vi.mock('vue-router', async () => {
  const actual = await vi.importActual('vue-router')
  return { ...actual, useRoute: () => routeMock }
})

const {
  confidenceText,
  dayStamp,
  enumSuggestionText,
  groupPropertyKeys,
  readinessOf,
  readinessSummary,
  reDeriveAppliedLine,
  reDeriveLine,
  SEMVER_PRESET,
  transitionsOf,
  TYPE_BADGE,
  verdictBadge,
  PROPERTY_VALUE_TYPES,
} = await import('@/components/milestones/milestones')
const ReDerivePanel = (await import('@/components/milestones/ReDerivePanel.vue')).default
const MilestonesTable = (await import('@/components/milestones/MilestonesTable.vue')).default
const MilestoneRowMenu = (await import('@/components/milestones/MilestoneRowMenu.vue')).default
const MilestonesView = (await import('@/views/MilestonesView.vue')).default
const TorIcon = (await import('@/components/ui/TorIcon.vue')).default
const UnassignedRunsLane = (await import('@/components/milestones/UnassignedRunsLane.vue')).default
import type { MilestoneItem, PropertyKeyItem, TestRunItem } from '@/api/types'
beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// every view reads the one `routeMock`: a wrapper a test leaves mounted would
// ask again at the next test's project switch, and be counted there
enableAutoUnmount(afterEach)

type ApiOpts = { body?: unknown; method?: string }
type RouteHandler = (url: string, opts?: ApiOpts) => unknown

function stubApi(routes: Record<string, RouteHandler | unknown>) {
  apiMock.mockImplementation((url: string, opts?: ApiOpts) => {
    // longest key first: '/property-keys/demo/type' must win over '/property-keys'
    const keys = Object.keys(routes).sort((a, b) => b.length - a.length)
    for (const k of keys) {
      if (url.includes(k)) {
        const out = typeof routes[k] === 'function' ? (routes[k] as RouteHandler)(url, opts) : routes[k]
        return Promise.resolve(out)
      }
    }
    return Promise.resolve({ data: [] })
  })
}

const milestone = (over: Partial<MilestoneItem> = {}): MilestoneItem => ({
  id: 'mst_1',
  projectId: 'demo',
  name: '1.4.0',
  kind: 'milestone',
  status: 'open',
  origin: 'ingest',
  createdAt: 100,
  updatedAt: 200,
  runCount: 3,
  aliasCount: 1,
  openDefects: 2,
  verdict: 'failed',
  verdictAt: 0,
  caseTotal: 10,
  caseFailed: 2,
  caseBroken: 0,
  caseKnown: 1,
  caseUnknown: 1,
  casePassed: 6,
  ...over,
})

// ── pure view models ─────────────────────────────────────────────────────

describe('milestones view models', () => {
  it('maps the ordered verdict rule to status tones (known = amber, not a failed hue)', () => {
    expect(verdictBadge('failed')).toMatchObject({ tone: 'failed', label: 'new failed' })
    expect(verdictBadge('broken')).toMatchObject({ tone: 'broken', label: 'broken' })
    expect(verdictBadge('known')).toMatchObject({ tone: 'skipped', label: 'known fail' })
    expect(verdictBadge('unknown')).toMatchObject({ tone: 'unknown', label: 'unknown / not run' })
    expect(verdictBadge('passed')).toMatchObject({ tone: 'passed', label: 'passed' })
    // nothing measured is no status: the neutral hollow mark, never "unknown"
    expect(verdictBadge('')).toMatchObject({ tone: 'no-results', label: 'no case data', empty: true })
  })

  it('derives the readiness census worst-first and skips empty buckets', () => {
    const buckets = readinessOf(milestone())
    expect(buckets.map((b) => b.cls)).toEqual(['failed', 'skipped', 'unknown', 'passed'])
    expect(buckets[0]).toMatchObject({ n: 2, label: 'new failed' })
    expect(readinessSummary(milestone())).toBe('2 new failed · 1 known fail · 1 unknown / not run · 6 passed')
    expect(readinessOf(milestone({ caseFailed: 0, caseBroken: 0, caseKnown: 0, caseUnknown: 0, casePassed: 0 }))).toEqual([])
  })

  it('carries the consequence-first transition map (release freezes, unrelease resumes)', () => {
    expect(transitionsOf('open').map((t) => t.to)).toEqual(['released', 'archived'])
    expect(transitionsOf('released').map((t) => t.to)).toEqual(['archived', 'open'])
    expect(transitionsOf('archived').map((t) => t.to)).toEqual(['open'])
    expect(transitionsOf('open')[0]!.hint).toMatch(/freezes/i)
    expect(transitionsOf('released').find((t) => t.to === 'open')!.hint).toMatch(/re-enables/i)
  })

  it('states the re-derive preview line with the truncated and cap notes', () => {
    expect(reDeriveLine({ examined: 9, wouldMove: 3, wouldUnassign: 1, capped: 0, skipped: 0, truncated: false })).toBe(
      '3 runs would move, 1 would be unassigned',
    )
    expect(
      reDeriveLine({ examined: 9, wouldMove: 3, wouldUnassign: 2, capped: 4, skipped: 0, truncated: true }),
    ).toBe('3 runs would move, 2 would be unassigned; 4 stayed unassigned (auto-create cap); walk truncated, run again to continue')
  })

  it('states the APPLIED line in past tense with the milestones filled (never "would")', () => {
    expect(
      reDeriveAppliedLine({ examined: 9, wouldMove: 3, wouldUnassign: 2, capped: 0, skipped: 4, truncated: false, milestonesFilled: 5 }),
    ).toBe('3 runs moved, 2 unassigned; 5 milestones filled')
    expect(reDeriveAppliedLine({ examined: 9, wouldMove: 1, wouldUnassign: 0, capped: 0, skipped: 8, truncated: false })).toBe(
      '1 run moved, 0 unassigned; 0 milestones filled',
    )
    expect(
      reDeriveAppliedLine({ examined: 9, wouldMove: 3, wouldUnassign: 2, capped: 4, skipped: 0, truncated: true, milestonesFilled: 5 }),
    ).toBe('3 runs moved, 2 unassigned; 5 milestones filled; 4 stayed unassigned (auto-create cap); walk truncated, run again to continue')
    // the two lines never leak each other's tense
    expect(reDeriveAppliedLine({ examined: 9, wouldMove: 3, wouldUnassign: 2, capped: 0, skipped: 4, truncated: false, milestonesFilled: 5 })).not.toContain('would')
    expect(reDeriveLine({ examined: 9, wouldMove: 3, wouldUnassign: 2, capped: 0, skipped: 0, truncated: false })).not.toContain(' moved')
  })

  it('renders inference confidence from the scan counters and confirmed rows from the actor', () => {
    const row = (over: Partial<PropertyKeyItem> = {}): PropertyKeyItem => ({
      key: 'version',
      type: 'semver',
      status: 'inferred',
      valuesSeen: 47,
      valuesMatching: 47,
      distinctValues: 12,
      enumSuggested: false,
      firstSeenAt: 1,
      updatedAt: 2,
      updatedBy: '',
      ...over,
    })
    expect(confidenceText(row())).toBe('seen 47 values, all match, 12 distinct')
    expect(confidenceText(row({ valuesMatching: 43 }))).toBe('seen 47 values, 43 matching, 12 distinct')
    expect(confidenceText(row({ status: 'confirmed', updatedBy: 'qa@x', updatedAt: 0 }))).toContain('confirmed by qa@x')
  })

  it('never suggests enum on a CONFIRMED row (the override is truth; the stale scan flag stays quiet)', () => {
    const suggest = (over: Partial<PropertyKeyItem> = {}): PropertyKeyItem => ({
      key: 'browser',
      type: 'text',
      status: 'inferred',
      valuesSeen: 9,
      valuesMatching: 9,
      distinctValues: 3,
      enumSuggested: true,
      firstSeenAt: 1,
      updatedAt: 2,
      updatedBy: '',
      ...over,
    })
    expect(enumSuggestionText(suggest())).toBe('3 distinct values so far: suggest enum')
    expect(enumSuggestionText(suggest({ distinctValues: 2, status: 'confirmed' }))).toBe(null)
    expect(enumSuggestionText(suggest({ enumSuggested: false }))).toBe(null)
  })

  it('groups derived fields under their base key', () => {
    const base = { key: 'version', parentKey: '', valuesSeen: 1, valuesMatching: 1, distinctValues: 1, status: 'confirmed' as const }
    const groups = groupPropertyKeys([
      { ...base, type: 'semver', regex: SEMVER_PRESET, enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
      { ...base, key: 'version.major', parentKey: 'version', type: 'int', enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
    ])
    expect(groups).toHaveLength(1)
    expect(groups[0]!.groups.map((g) => g.key)).toEqual(['version.major'])
  })

  it('carries the full shared type enum with badges (text|int|float|semver|date|enum|commit)', () => {
    expect(PROPERTY_VALUE_TYPES).toEqual(['text', 'int', 'float', 'semver', 'date', 'enum', 'commit'])
    for (const t of PROPERTY_VALUE_TYPES) expect(TYPE_BADGE[t]).toBeTruthy()
    expect(SEMVER_PRESET).toContain('(?P<major>')
    expect(SEMVER_PRESET).toContain('(?P<minor>')
    expect(SEMVER_PRESET).toContain('(?P<patch>')
  })

  it('dayStamp is the locale\'s date-only form with a FOUR-DIGIT YEAR (never absTime cut to ten characters: "Nov 16, 20")', () => {
    const nov16 = new Date(2026, 10, 16).getTime()
    expect(dayStamp(nov16)).toBe('Nov 16, 2026')
    expect(dayStamp(nov16)).toMatch(/^\w{3} \d{1,2}, \d{4}$/)
    expect(dayStamp(nov16)).not.toContain(':')
    // across a year boundary the two ends keep their own year
    expect(dayStamp(new Date(2027, 0, 2).getTime())).toBe('Jan 2, 2027')
  })
})

// ── the view + table wiring ──────────────────────────────────────────────

describe('MilestonesView', () => {
  it('renders the list rows with name, verdict, readiness, the frozen stamp on released rows, and the unassigned tab filters by milestone=isnull=true', async () => {
    stubApi({
      '/milestones': { data: [milestone(), milestone({ id: 'mst_2', name: '1.3.0', status: 'released', releasedAt: 900 })] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, {
      props: {},
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    expect(w.find('[data-testid="milestone-row-1.4.0"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-verdict-1.4.0"]').text()).toContain('new failed')
    expect(w.find('.census-total').text()).toBe('10')
    // the frozen verdict stamp rides RELEASED rows only (the §2 freeze)
    expect(w.find('[data-testid="milestone-verdict-1.4.0"]').html()).not.toContain('lock')
    expect(w.find('[data-testid="milestone-verdict-1.3.0"]').html()).toContain('lock')

    await w.find('[data-testid="milestones-tab-unassigned"]').trigger('click')
    await flushPromises()
    const unassignedCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/testruns'))
    expect(String(unassignedCall?.[1]?.params?.filter)).toBe('milestone=isnull=true')
  })

  it('degrades only the milestones LIST on a 404: the tabs + the Unassigned surface stay live and its badge loads independently', async () => {
    const run = (over: Partial<TestRunItem> = {}): TestRunItem => ({
      id: 'run_1',
      projectId: 'demo',
      title: 'dev run on feature branch',
      lifecycle: 'finished',
      createdAt: 5,
      counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0 },
      resultSeq: 1,
      ...over,
    })
    stubApi({
      '/milestones': () => {
        // the server's own 404 (the routes ARE mounted): the client kind keeps its message and guidance
        throw Object.assign(new Error('no such project "demo"'), { status: 404, guidance: 'create it first' })
      },
      '/testruns': () => ({ data: [run()], page: { limit: 1, total: 1 } }),
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    // the LIST tab shows the server's own answer under the host's what (P5,
    // fix-error-copy-by-kind-everywhere: the stale "not mounted" claim is
    // gone) — not the whole body
    const alert = w.find('.state[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.find('.state-title').text()).toBe('Milestones unavailable: no such project "demo"')
    expect(alert.find('.state-hint').text()).toBe('create it first')
    expect(w.text()).not.toContain('not mounted')
    expect(w.text()).not.toContain('lights up without changes')
    expect(w.find('[data-testid="milestones-tab-unassigned"]').exists()).toBe(true)
    // the unassigned badge loaded INDEPENDENTLY of the failed list load
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/testruns'))).toBe(true)
    expect(w.find('[data-testid="milestones-tab-unassigned"]').text()).toContain('1')
    // the Unassigned tab stays navigable and live: the lane renders, no ErrorState swap
    await w.find('[data-testid="milestones-tab-unassigned"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="unassigned-lane"]').exists()).toBe(true)
    expect(w.find('[data-testid="unassigned-run_1"]').exists()).toBe(true)
    // lane rows are KNOWN unassigned (the lane passes explicit null, not the neutral placeholder)
    expect(w.find('[data-testid="milestone-trigger"]').text()).toContain('Unassigned')
    expect(w.find('.state').exists()).toBe(false)
    // back on the list tab the degraded state is still there
    await w.find('[data-testid="milestones-tab-list"]').trigger('click')
    expect(w.find('.state[role="alert"]').find('.state-title').text()).toBe('Milestones unavailable: no such project "demo"')
  })

  it('creates a milestone through the form and reloads the list', async () => {
    const posts: { url: string; body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones': (url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'POST') {
          posts.push({ url, body: (opts?.body ?? {}) as Record<string, unknown> })
          return { data: milestone({ name: (opts?.body as { name: string }).name }) }
        }
        return { data: [milestone()] }
      },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    await w.find('[data-testid="milestone-create-toggle"]').trigger('click')
    await w.find('[data-testid="milestone-create-name"]').setValue('1.5.0')
    await w.find('[data-testid="milestone-create-commit"]').trigger('submit')
    await flushPromises()
    expect(posts).toHaveLength(1)
    expect(posts[0]!.body.name).toBe('1.5.0')
    expect(posts[0]!.url).toContain('/api/v1/projects/demo/milestones')
  })

  it('the create toggle\'s icon follows its label (plus to open, x to close), and the hint spells the property key as code, not as literal backticks (the opus UI review\'s P2s)', async () => {
    stubApi({
      '/milestones': { data: [milestone()] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const toggle = w.find('[data-testid="milestone-create-toggle"]')
    expect(toggle.text()).toBe('New milestone')
    expect(toggle.findComponent(TorIcon).props('name')).toBe('plus')
    await toggle.trigger('click')
    expect(toggle.text()).toBe('Close')
    expect(toggle.findComponent(TorIcon).props('name')).toBe('x')
    // the hint reads the key as code (the old empty state\'s grammar), in
    // the reader\'s words (simplify-ui-words): no ingest, source rule or origin
    const hint = w.find('.create-hint')
    expect(hint.find('code.tor-mono').text()).toBe('milestone')
    expect(hint.text()).not.toContain('`')
    expect(hint.text().replace(/\s+/g, ' ')).toBe(
      'Milestones also appear by themselves when a run names one (in its milestone property by default).',
    )
    await toggle.trigger('click')
    expect(w.find('[data-testid="milestone-create-form"]').exists()).toBe(false)
    expect(toggle.findComponent(TorIcon).props('name')).toBe('plus')
    w.unmount()
  })
})

describe('MilestonesTable', () => {
  it('expands the census: ListMilestoneCases rows + aliases load with the milestone', async () => {
    stubApi({
      'milestones/mst_1/cases': {
        data: [
          { caseId: 'c1', fullName: 'demo#login', status: 'failed', known: true, testrunId: 'run_01M6XG48XXW9SS9FB7G3EWQYHM', updatedAt: 5 },
        ],
      },
      '/milestones/': { data: milestone(), aliases: ['1.4.0-rc1'] },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-expand-1.4.0"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="milestone-census"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-census"]').text()).toContain('demo#login')
    // the case name\'s full key rides the link\'s title (one line, ellipsized: P2)
    expect(w.find('[data-testid="milestone-census"] .casename').attributes('title')).toBe('demo#login')
    expect(w.find('[data-testid="milestone-census"]').text()).toContain('known')
    expect(w.find('[data-testid="milestone-census"]').text()).toContain('1.4.0-rc1')
    // the status chips RE-FILTER the census server-side (the transition
    // of the census view: all → failed → back)
    const chip = (label: string) => w.findAll('.census-filter .chip').find((b) => b.text() === label)!
    await chip('failed').trigger('click')
    await flushPromises()
    const caseCalls = () => apiMock.mock.calls.filter((c) => String(c[0]).includes('/cases'))
    expect(caseCalls().at(-1)?.[1]?.params?.status).toBe('failed')
    await chip('all').trigger('click')
    await flushPromises()
    expect(caseCalls().at(-1)?.[1]?.params?.status).toBeUndefined()
  })

  it('PATCHes the release transition (409-aware toast path included)', async () => {
    const patches: { id: string; body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'PATCH') patches.push({ id: 'mst_1', body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone({ status: 'released', releasedAt: 300 }) }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Release'))!.trigger('click')
    await flushPromises()
    // the T2 inline strip (ux-overhaul F4): the menu item ARMS it, the
    // verb fires the PATCH
    expect(w.find('[data-testid="milestone-confirm-mst_1"]').exists()).toBe(true)
    await w.find('[data-testid="milestone-confirm-verb-mst_1"]').trigger('click')
    await flushPromises()
    expect(patches).toHaveLength(1)
    expect(patches[0]!.body.status).toBe('released')
    expect(w.emitted('changed')).toBeTruthy()
  })

  it('renames inline and PATCHes the name (old name becomes an alias)', async () => {
    const patches: { body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'PATCH') patches.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone({ name: 'v2' }) }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Rename'))!.trigger('click')
    await w.find('input[aria-label="Milestone name"]').setValue('1.4.0-rc2')
    await w.find('input[aria-label="Milestone name"]').trigger('keydown.enter')
    await flushPromises()
    expect(patches[0]?.body.name).toBe('1.4.0-rc2')
  })

  it('Enter commits EXACTLY ONCE — the blur Chrome fires on unmount cannot double-PATCH', async () => {
    const patches: { body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'PATCH') patches.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone({ name: 'v2' }) }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Rename'))!.trigger('click')
    const input = w.find('input[aria-label="Milestone name"]')
    await input.setValue('1.4.0-rc3')
    await input.trigger('keydown.enter')
    // the input unmounted — Chrome still fires blur on the removed node
    await input.trigger('blur')
    await flushPromises()
    expect(patches).toHaveLength(1)
    expect(patches[0]!.body.name).toBe('1.4.0-rc3')
  })

  it('Esc CANCELS the rename — no PATCH, even with the unmount blur following', async () => {
    const patches: { body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'PATCH') patches.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone() }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Rename'))!.trigger('click')
    const input = w.find('input[aria-label="Milestone name"]')
    await input.setValue('renamed-by-mistake')
    await input.trigger('keydown.esc')
    await input.trigger('blur')
    await flushPromises()
    expect(patches).toHaveLength(0)
    expect(w.find('input[aria-label="Milestone name"]').exists()).toBe(false)
    expect(w.text()).toContain('1.4.0')
  })

  it('keeps the merge picker + selection through a CANCELLED confirm, closes only when the merge fires', async () => {
    const merges: { body: Record<string, unknown> }[] = []
    stubApi({
      'milestones/mst_1/merge': (_url: string, opts?: { body?: unknown }) => {
        merges.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone() }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: '1.5.0' })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Merge into'))!.trigger('click')
    expect(w.find('[data-testid="milestone-merge"]').exists()).toBe(true)
    // choose the target, then cancel the confirm: the picker and the
    // chosen target SURVIVE (nothing lost to a closed dialog)
    const select = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'milestone-merge-target')
    select!.vm.$emit('update:value', 'mst_2')
    await flushPromises()
    // the commit button ARMS the T2 strip (ux-overhaul F4: inline
    // confirm, never window.confirm)
    await w.find('[data-testid="milestone-merge-commit"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="milestone-merge-confirm"]').exists()).toBe(true)
    // cancelling the strip keeps the picker and the chosen target
    await w.find('[data-testid="milestone-merge-confirm"]').find('button.ghost').trigger('click')
    await flushPromises()
    expect(merges).toHaveLength(0)
    expect(w.find('[data-testid="milestone-merge"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-merge-commit"]').attributes('disabled')).toBeUndefined()
    // the strip's verb fires the merge and closes the picker
    await w.find('[data-testid="milestone-merge-commit"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="milestone-merge-confirm-verb"]').trigger('click')
    await flushPromises()
    expect(merges).toHaveLength(1)
    expect(merges[0]!.body).toEqual({ into: 'mst_2' })
    expect(w.find('[data-testid="milestone-merge"]').exists()).toBe(false)
  })

  it('disables Delete while runs are assigned (merge is the way out)', async () => {
    stubApi({
      '/milestones/mst_1': { data: milestone() },
      '/milestones/mst_0': { data: milestone({ id: 'mst_0' }) },
    })
    const w = mount(MilestonesTable, {
      props: {
        project: 'demo',
        milestones: [milestone(), milestone({ id: 'mst_0', name: '1.3.0', runCount: 0 }), milestone({ id: 'mst_s', name: 'Sprint 43', runCount: 1 })],
      },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    // 3 runs assigned: refused, with the reason on the button (S5:
    // scoped to the OPEN panel — the previous menu fades out mounted)
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    const withRuns = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((b) => b.text().includes('Delete'))!
    expect(withRuns.attributes('disabled')).toBeDefined()
    expect(withRuns.attributes('title')).toContain('merge it instead')
    // the count is spelled through pluralize (the opus UI review's P2:
    // "1 runs are assigned")
    expect(withRuns.attributes('title')).toBe('3 test runs are assigned: merge it instead')
    await new Promise((r) => setTimeout(r, 140))
    await w.find('[data-testid="milestone-menu-Sprint 43"]').trigger('click')
    const oneRun = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((b) => b.text().includes('Delete'))!
    expect(oneRun.attributes('title')).toBe('1 test run is assigned: merge it instead')
    // runless: allowed
    await new Promise((r) => setTimeout(r, 140))
    await w.find('[data-testid="milestone-menu-1.3.0"]').trigger('click')
    const runless = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((b) => b.text().includes('Delete'))!
    expect(runless.attributes('disabled')).toBeUndefined()
    expect(runless.attributes('title')).toBe('delete the milestone')
  })

  it('the name is ONE line, always (B0R2-11/B0R3-02, fix-ledger-web): names never wrap, ellipsis + the full name on the title; the pin and the fade are retired (R-U6)', async () => {
    stubApi({})
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone({ name: 'Release 1.3' })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    const name = w.find('.namecell .name')
    expect(name.exists()).toBe(true)
    // the full name rides the tooltip (the ellipsis never hides it)
    expect(name.attributes('title')).toBe('Release 1.3')
    // the posture at its source (jsdom lays nothing out — the
    // scrollLaw precedent: pin the style rules that establish it)
    const vue = milestonesTableSrc
    const ruleHas = (selector: string, decl: string) => {
      const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      return new RegExp(`(^|[{};\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{[^}]*${esc(decl)}`).test(vue)
    }
    expect(ruleHas('.name', 'white-space: nowrap')).toBe(true)
    expect(ruleHas('.name', 'text-overflow: ellipsis')).toBe(true)
    expect(ruleHas('.name', 'max-width: 340px')).toBe(true)
    // R-U6 (add-ui-page-anatomy): the pinned identity column and the
    // edge fade are GONE with the sideways scroll they served; the
    // narrow tier is the two-line TorListRow form, never a scroller
    for (const src of [milestonesTableSrc, milestoneRowMenuSrc]) {
      expect(src).not.toMatch(/useScrollFades/)
      expect(src).not.toMatch(/data-fade/)
      expect(src).not.toMatch(/\.pin\b/)
      expect(src).not.toMatch(/position: sticky/)
    }
    // the wide table keeps its overflow guard (a List table may still
    // overflow from 1024 up: the shell spec's letter); the narrow body
    // is no scroller
    expect(milestonesTableSrc).toMatch(/\.tbl-wrap\s*\{[^}]*overflow-x: auto;/)
    expect(milestonesTableSrc).toMatch(/\.tbl-wrap\.narrow\s*\{\s*overflow: visible;/)
  })

  it('offers only the legal census transitions per status and PATCHes the archive freeze', async () => {
    const patches: { id: string; body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        const id = 'mst_1'
        if (opts?.method === 'PATCH') patches.push({ id, body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone() }
      },
      'milestones/mst_rel/cases': { data: [] },
      'milestones/mst_arc/cases': { data: [] },
    })
    const w = mount(MilestonesTable, {
      props: {
        project: 'demo',
        milestones: [
          milestone(),
          milestone({ id: 'mst_rel', name: '1.3.0', status: 'released', releasedAt: 900 }),
          milestone({ id: 'mst_arc', name: '1.2.0', status: 'archived' }),
        ],
      },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    // S5: the row menu rides TorPopover — a second row's menu opening
    // leaves the first panel mounted through its 120ms exit fade, so
    // the verb reads scope to the OPEN panel only, and each switch
    // lets the previous fade settle (a re-click on a still-fading
    // trigger is the engine's re-take, not a fresh open)
    const fade = () => new Promise((r) => setTimeout(r, 140))
    const verbs = async (name: string) => {
      await fade()
      await w.find(`[data-testid="milestone-menu-${name}"]`).trigger('click')
      return w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').map((b) => b.text())
    }
    // open: release + archive (both freeze the census)
    expect(await verbs('1.4.0')).toEqual(expect.arrayContaining(['Release…', 'Archive…']))
    // released: archive + unrelease (resume) — never release again
    const released = await verbs('1.3.0')
    expect(released).toEqual(expect.arrayContaining(['Archive…', 'Unrelease…']))
    expect(released).not.toContain('Release…')
    // archived: unarchive only — merge renders but is refused
    const archived = await verbs('1.2.0')
    expect(archived).toEqual(['Rename…', 'Merge into…', 'Unarchive…', 'Delete…'])
    const mergeOnArchived = w
      .findAll('.tor-pop:not(.tor-pop-closing) .menu-item')
      .find((b) => b.text().includes('Merge into'))!
    expect(mergeOnArchived.attributes('disabled')).toBeDefined()
    // the disabled verb says why (the opus UI review's P2: before it
    // was disabled with no reason)
    expect(mergeOnArchived.attributes('title')).toBe('an archived milestone cannot merge: unarchive it first')
    // the archive transition PATCHes the freeze
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w
      .findAll('.tor-pop:not(.tor-pop-closing) .menu-item')
      .find((b) => b.text().includes('Archive…'))!
      .trigger('click')
    await flushPromises()
    await w.find('[data-testid="milestone-confirm-verb-mst_1"]').trigger('click')
    await flushPromises()
    expect(patches.at(-1)?.body.status).toBe('archived')
    expect(w.emitted('changed')).toBeTruthy()
  })
})

describe('ReDerivePanel', () => {
  it('previews (dry-run) then applies, surfacing the truncated flag both times', async () => {
    let previewCalls = 0
    let applyCalls = 0
    stubApi({
      're-derive/preview': () => {
        previewCalls++
        return { data: { examined: 120, wouldMove: 7, wouldUnassign: 2, capped: 0, skipped: 111, truncated: true } }
      },
      're-derive': (_url: string, opts?: { body?: unknown }) => {
        applyCalls++
        expect((opts?.body as { limit?: number } | undefined)?.limit).toBeUndefined()
        return { data: { examined: 60, wouldMove: 7, wouldUnassign: 2, capped: 0, skipped: 51, truncated: true, milestonesFilled: 3 } }
      },
    })
    // the panel is the BODY (the view owns the trigger, P1-1): mounted open
    const w = mount(ReDerivePanel, { props: { project: 'demo', open: true } })
    await w.find('[data-testid="rederive-preview"]').trigger('click')
    await flushPromises()
    const prev = w.find('[data-testid="rederive-preview-result"]')
    expect(prev.text()).toContain('7 runs would move, 2 would be unassigned')
    expect(prev.text()).toContain('truncated')
    expect(prev.text()).toContain('run again')
    await w.find('[data-testid="rederive-apply"]').trigger('click')
    await flushPromises()
    const applied = w.find('[data-testid="rederive-apply-result"]')
    expect(applied.text()).toContain('Applied')
    expect(applied.text()).toContain('3')
    expect(previewCalls).toBe(1)
    expect(applyCalls).toBe(1)
    expect(w.emitted('applied')).toBeTruthy()
  })

  it('applies with PAST-TENSE copy, an in-flight state, and no stale preview while running', async () => {
    let resolveApply!: (v: unknown) => void
    stubApi({
      're-derive/preview': () => ({ data: { examined: 60, wouldMove: 7, wouldUnassign: 2, capped: 0, skipped: 51, truncated: false } }),
      're-derive': () => new Promise((res) => { resolveApply = res }),
    })
    // the panel is the BODY (the view owns the trigger, P1-1): mounted open
    const w = mount(ReDerivePanel, { props: { project: 'demo', open: true } })
    await w.find('[data-testid="rederive-preview"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="rederive-apply"]').trigger('click')
    await flushPromises()
    // in-flight: the apply is NAMED and the stale dry-run preview is gone
    expect(w.find('[data-testid="rederive-applying"]').exists()).toBe(true)
    expect(w.find('[data-testid="rederive-applying"]').text()).toContain('Applying')
    expect(w.find('[data-testid="rederive-preview-result"]').exists()).toBe(false)
    resolveApply({ data: { examined: 60, wouldMove: 3, wouldUnassign: 1, capped: 0, skipped: 56, truncated: false, milestonesFilled: 4 } })
    await flushPromises()
    const applied = w.find('[data-testid="rederive-apply-result"]')
    // the applied report reads past tense with the milestones filled —
    // never the dry-run "would" line
    expect(applied.text()).toContain('3 runs moved, 1 unassigned; 4 milestones filled')
    expect(applied.text()).not.toContain('would')
    expect(w.find('[data-testid="rederive-applying"]').exists()).toBe(false)
  })

  it('states the not-mounted case when the APPLY 404s and restores the preview for a retry', async () => {
    stubApi({
      're-derive/preview': () => ({ data: { examined: 1, wouldMove: 1, wouldUnassign: 0, capped: 0, skipped: 0, truncated: false } }),
      're-derive': () => {
        throw Object.assign(new Error('not found'), { status: 404 })
      },
    })
    // the panel is the BODY (the view owns the trigger, P1-1): mounted open
    const w = mount(ReDerivePanel, { props: { project: 'demo', open: true } })
    await w.find('[data-testid="rederive-preview"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="rederive-apply"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="rederive-error"]').text()).toContain('not mounted')
    // the preview survives a failed apply: the walk can be retried
    expect(w.find('[data-testid="rederive-preview-result"]').exists()).toBe(true)
    expect(w.emitted('applied')).toBeUndefined()
  })
})

describe('B1B-01/B1B-05 (fix-b1b-musts): the styled verbs + the empty table header', () => {
  it('the show-archived toggle is an aria-pressed button of the button law (design 5: sentence case, one toggle shape), not a raw native checkbox', async () => {
    stubApi({
      '/milestones': { data: [milestone()] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const box = w.find('[data-testid="milestones-show-archived"]')
    expect(box.exists()).toBe(true)
    // the toggle lives in the page header's toolbar (the List's
    // actions), reads sentence case, and carries the pressed state
    expect(box.element.tagName).toBe('BUTTON')
    expect(box.attributes('aria-pressed')).toBe('false')
    expect(box.text()).toBe('Show archived')
    expect(w.find('[role="toolbar"] [data-testid="milestones-show-archived"]').exists()).toBe(true)
    // the ONE shared button vocabulary carries it (the tor-btn carrier;
    // its focus is the global ring)
    expect(box.attributes('class')).toContain('tor-btn')
    w.unmount()
  })

  it('B1B-05: an EMPTY list renders no table at all; the TorEmptyState is the state', async () => {
    stubApi({
      '/milestones': { data: [] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    // no table, so no header row over an empty body (the 6-column
    // overhang at 390)
    expect(w.find('[data-testid="milestones-table"]').exists()).toBe(false)
    expect(w.find('thead').exists()).toBe(false)
    // the empty rung of the state ladder IS the state (L35: one
    // TorEmptyState, its verb opens the create form)
    const empty = w.find('[data-testid="milestones-empty"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('No milestones yet')
    expect(w.findAllComponents({ name: 'TorEmptyState' })).toHaveLength(1)
    await w.find('[data-testid="milestones-empty-create"]').trigger('click')
    expect(w.find('[data-testid="milestone-create-form"]').exists()).toBe(true)
    w.unmount()
  })
})

// ── the List anatomy (add-ui-page-anatomy, task 2.A1b) ─────────────────────

/** steer the viewport tiers (the viewport.spec / listsScrollTables
 *  precedent: one mql per query, so a blanket matches:true never
 *  asserts two tiers at once); lib/viewport defaults wide when
 *  matchMedia is absent, which is every other mount in this file */
function stubTier(tier: 'compact' | 'narrow' | 'wide') {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => {
      const compact = tier === 'compact'
      const narrow = tier === 'narrow'
      const matches = query.includes('max-width: 640px') ? compact : narrow
      return { matches, addEventListener: () => {}, removeEventListener: () => {} }
    }),
  )
}

describe('MilestonesView on the List anatomy', () => {
  it('the header is TorPageHeader: the page name, the count with the status breakdown, the actions on the count line, the description on one line; the tabs sit under it', async () => {
    stubApi({
      '/milestones': {
        data: [
          milestone(),
          milestone({ id: 'mst_2', name: '1.3.0', status: 'released', releasedAt: 900 }),
          milestone({ id: 'mst_3', name: '1.2.0', status: 'archived' }),
        ],
      },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    // ONE page header (L26): exactly one h1, the primitive's, and no
    // hand title rule or hand count line in the view (L27, L34)
    const header = w.find('[data-testid="milestones-view"] > header.tor-page-header')
    expect(header.exists()).toBe(true)
    expect(w.findAll('h1')).toHaveLength(1)
    expect(w.find('h1').text()).toBe('Milestones')
    // the count: the total first, then the breakdown (design 5)
    expect(w.find('[data-testid="tor-page-header-count"]').findAll('.tor-meta-item').map((i) => i.text())).toEqual([
      '3 milestones',
      '1 open',
      '1 released',
      '1 archived',
    ])
    // the description, one sentence, in its slot; the hand subtitle is gone
    const desc = header.find('.tor-page-header-desc').text().trim()
    expect(desc).toBe('Group test runs into releases and iterations; verdicts freeze at release.')
    // the copy FITS the primitive's 72ch measure whole (the opus UI review's
    // P1-4: before it the 130-character text was cut at every width, the
    // guard the clamp is became the normal state): one sentence, at most
    // 74 characters ("about 70 to 74": 72ch of the digit glyph holds the
    // narrower lowercase), "test runs", no em dash. jsdom measures no
    // width; the ds-milestones-list journey asserts the trigger's ABSENCE
    // at 820 and 1440 for real
    expect(desc.length).toBeLessThanOrEqual(74)
    expect(desc).toContain('test runs')
    expect(desc).not.toContain('\u2014')
    expect(desc.match(/[.!?]/g)).toHaveLength(1)
    expect(w.find('[data-testid="tor-page-header-desc-more"]').exists()).toBe(false)
    expect(w.find('.subtitle').exists()).toBe(false)
    // the actions, in the header's toolbar: Re-derive, the toggle, the
    // one primary last
    const toolbar = header.find('[role="toolbar"]')
    expect(toolbar.exists()).toBe(true)
    expect(toolbar.find('[data-testid="rederive-toggle"]').exists()).toBe(true)
    expect(toolbar.find('[data-testid="milestones-show-archived"]').exists()).toBe(true)
    const actions = toolbar.findAll('button').map((b) => b.text().trim())
    expect(actions.indexOf('New milestone')).toBe(actions.length - 1)
    // the tabs are the header's next sibling, under it (D9)
    expect(header.element.nextElementSibling?.getAttribute('role')).toBe('tablist')
    expect(w.find('[role="tablist"] [data-testid="milestones-tab-list"]').text()).toContain('Milestones')
    w.unmount()
  })

  it('the Re-derive trigger is the toolbar\'s alone (aria-expanded); its panel sits in the page flow under the tabs, never inside the toolbar (the opus UI review\'s P1-1)', async () => {
    stubApi({
      '/milestones': { data: [milestone(), milestone({ id: 'mst_2', name: '1.3.0' })] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const toolbar = w.find('[role="toolbar"]')
    const trigger = toolbar.find('[data-testid="rederive-toggle"]')
    expect(trigger.exists()).toBe(true)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.attributes('aria-controls')).toBeUndefined()
    expect(w.find('[data-testid="rederive-body"]').exists()).toBe(false)
    // the toolbar holds the three triggers and nothing else (the panel
    // inside it grew the cluster and pushed the title down 75px at 1440)
    expect(toolbar.element.children).toHaveLength(3)
    await trigger.trigger('click')
    const body = w.find('[data-testid="rederive-body"]')
    expect(body.exists()).toBe(true)
    expect(body.element.closest('[role="toolbar"]')).toBeNull()
    expect(body.element.closest('header')).toBeNull()
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(trigger.attributes('aria-controls')).toBe('rederive-body')
    expect(body.attributes('id')).toBe('rederive-body')
    // in the page flow under the tabs: the tablist's next sibling, the
    // rows after it (where the create form sits: inline, never a modal)
    expect(body.element.previousElementSibling?.getAttribute('role')).toBe('tablist')
    expect(body.element.compareDocumentPosition(w.find('[data-testid="milestones-table"]').element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // closing: the body leaves, the trigger says so
    await trigger.trigger('click')
    expect(w.find('[data-testid="rederive-body"]').exists()).toBe(false)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(trigger.attributes('aria-controls')).toBeUndefined()
    // closing RESETS the walk\'s state: a dry run seen before is not
    // the truth on reopen (the old toggle\'s reset, now the open watch)
    stubApi({
      '/milestones': { data: [milestone()] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
      're-derive/preview': () => ({ data: { examined: 9, wouldMove: 3, wouldUnassign: 1, capped: 0, skipped: 5, truncated: false } }),
    })
    await trigger.trigger('click')
    await w.find('[data-testid="rederive-preview"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="rederive-preview-result"]').text()).toContain('3 runs would move')
    await trigger.trigger('click')
    await trigger.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="rederive-preview-result"]').exists()).toBe(false)
    await trigger.trigger('click')
    // at source: the view's actions slot holds no panel, and the panel
    // component carries no trigger of its own
    const actions = milestonesViewSrc.slice(milestonesViewSrc.indexOf('<template #actions>'), milestonesViewSrc.indexOf('</template>'))
    expect(actions).not.toContain('ReDerivePanel')
    const panelTemplate = reDerivePanelSrc.slice(reDerivePanelSrc.indexOf('<template>'))
    expect(panelTemplate).not.toContain('rederive-toggle')
    expect(panelTemplate).not.toMatch(/aria-expanded/)
    w.unmount()
  })

  it('the singular count reads "1 milestone" and the empty page keeps "0 milestones" (the count line stays)', async () => {
    stubApi({
      '/milestones': { data: [milestone()] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    expect(w.find('[data-testid="tor-page-header-count"]').findAll('.tor-meta-item').map((i) => i.text())).toEqual(['1 milestone', '1 open'])
    w.unmount()

    stubApi({
      '/milestones': { data: [] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const e = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    expect(e.find('[data-testid="tor-page-header-count"]').text()).toBe('0 milestones')
    e.unmount()
  })

  it('the empty list says that milestones appear by themselves, and no more (simplify-ui-words)', async () => {
    stubApi({
      '/milestones': { data: [] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const empty = w.find('[data-testid="milestones-empty"]')
    expect(empty.text()).toContain('They appear by themselves when a run names one. You can also create one here.')
    expect(empty.text()).not.toMatch(/source rule|source-rule|ingest|origin/i)
    w.unmount()
  })

  it('a milestone no finished run belongs to says "no case data" once in its row; Readiness is the empty mark, read as "none"', async () => {
    const { EMPTY_VALUE } = await import('@/lib/format')
    stubApi({
      '/milestones': { data: [milestone({ verdict: '', caseTotal: 0, caseFailed: 0, caseKnown: 0, caseUnknown: 0, casePassed: 0 })] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const row = w.find('[data-testid="milestone-row-1.4.0"]')
    expect(row.text().match(/no case data/g)).toHaveLength(1)
    expect(row.find('[data-testid="milestone-verdict-1.4.0"]').text()).toContain('no case data')
    const cell = row.find('.nocases')
    expect(cell.attributes('title')).toBe('no run assigned to this milestone has finished yet')
    // the glyph is seen, the word is heard: each span carries its half
    const [mark, word] = cell.findAll('span')
    expect(mark!.text()).toBe(EMPTY_VALUE)
    expect(mark!.attributes('aria-hidden')).toBe('true')
    expect(word!.text()).toBe('none')
    expect(word!.classes()).toContain('tor-sr')
    w.unmount()
  })

  it('"Show archived" is an aria-pressed toggle that lets the archived rows into the list; the all-archived page has its own empty state with the toggle as its verb', async () => {
    stubApi({
      '/milestones': { data: [milestone(), milestone({ id: 'mst_3', name: '1.2.0', status: 'archived' })] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    // archived rows stay out by default; the tab badge counts the visible
    expect(w.find('[data-testid="milestone-row-1.4.0"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-row-1.2.0"]').exists()).toBe(false)
    expect(w.find('[data-testid="milestones-tab-list"]').text()).toContain('1')
    const toggle = w.find('[data-testid="milestones-show-archived"]')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="milestone-row-1.2.0"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestones-tab-list"]').text()).toContain('2')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-pressed')).toBe('false')
    w.unmount()

    // only archived milestones: the list is empty while the toggle is
    // off, and the empty state's verb turns the toggle on
    stubApi({
      '/milestones': { data: [milestone({ id: 'mst_3', name: '1.2.0', status: 'archived' })] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const e = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const archived = e.find('[data-testid="milestones-empty-archived"]')
    expect(archived.exists()).toBe(true)
    expect(archived.text()).toContain('No milestones to show')
    expect(e.find('[data-testid="milestones-empty"]').exists()).toBe(false)
    expect(e.find('[data-testid="milestones-table"]').exists()).toBe(false)
    await e.find('[data-testid="milestones-empty-show-archived"]').trigger('click')
    expect(e.find('[data-testid="milestones-show-archived"]').attributes('aria-pressed')).toBe('true')
    expect(e.find('[data-testid="milestone-row-1.2.0"]').exists()).toBe(true)
    expect(e.find('[data-testid="milestones-empty-archived"]').exists()).toBe(false)
    e.unmount()
  })
})

describe('MilestonesTable on the List anatomy: the tier switch', () => {
  it('the wide tier (the default in jsdom) is the table: TorListRow as="tr" per milestone with the nine cells, and the head returns with the first row', async () => {
    stubApi({})
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: '1.3.0' })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    const table = w.find('[data-testid="milestones-table"] table.tbl')
    expect(table.exists()).toBe(true)
    // never both tiers (v-if alone on useViewport().wide): no list body beside the table
    expect(w.find('[data-testid="milestones-table"] ul').exists()).toBe(false)
    expect(table.findAll('thead th')).toHaveLength(9)
    const rows = table.findAll('tbody tr.tor-list-row')
    expect(rows).toHaveLength(2)
    // each row is TorListRow's tr form: the host's nine cells through
    // the default slot (a table whose columns exceed the six names)
    expect(rows[0]!.findAll('td')).toHaveLength(9)
    expect(rows[0]!.find('.namecell .name').text()).toBe('1.4.0')
    expect(rows[0]!.find('[data-testid="milestone-menu-1.4.0"]').exists()).toBe(true)
    // no hand row root (L30): no native tr or li carries v-for in the
    // table or the row (the census's case rows are TorListRow as="tr")
    for (const src of [milestonesTableSrc, milestoneRowMenuSrc]) {
      expect(src).not.toMatch(/<tr[^>]*v-for/)
      expect(src).not.toMatch(/<li[^>]*v-for/)
    }
    // the census's case rows: TorListRow as="tr" in both bodies
    expect(milestonesTableSrc.match(/<TorListRow[\s\S]*?v-for="c in cases"[\s\S]*?as="tr"/g)).toHaveLength(2)
    w.unmount()
  })

  it('below 1024 (the narrow tier) the same rows are two-line TorListRow as="li": the name is the title and leads line 1 (every name at one x), the verdict follows as the status, the lifecycle word the meta, the counts on line 2; no table, no head', async () => {
    stubTier('narrow')
    stubApi({})
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: '1.3.0', status: 'released', releasedAt: 900 })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    // the body is a <ul>, never a table
    expect(w.find('[data-testid="milestones-table"] table').exists()).toBe(false)
    expect(w.find('[data-testid="milestones-table"] thead').exists()).toBe(false)
    const rows = w.findAll('[data-testid="milestones-table"] ul > li.tor-list-row')
    expect(rows).toHaveLength(2)
    const first = rows[0]!
    // the recipe: the List table's narrow form, two lines, hairlines
    expect(first.classes()).toContain('is-two-line')
    expect(first.classes()).toContain('tor-list-row-sep')
    expect(first.findAll(':scope > .tor-list-row-line')).toHaveLength(2)
    // line 1: title (the chevron and the name), status (the
    // verdict), meta (the lifecycle word), then the actions slot. The NAME
    // leads (the opus UI review's P1-2): the verdict led before, a pill
    // of varying width before the name read as a breadcrumb and the
    // names started at different x
    expect(first.find('.tor-list-row-title [data-testid="milestone-expand-1.4.0"]').exists()).toBe(true)
    expect(first.find('.tor-list-row-title .name').attributes('title')).toBe('1.4.0')
    expect(first.find('.tor-list-row-status [data-testid="milestone-verdict-1.4.0"]').text()).toContain('new failed')
    expect(first.find('.tor-list-row-meta .statusword').text()).toBe('open')
    expect(first.find('.tor-list-row-actions [data-testid="milestone-menu-1.4.0"]').exists()).toBe(true)
    // the visual order, pinned: title, status, meta, actions on line 1
    expect(first.findAll(':scope > .tor-list-row-line')[0]!.findAll(':scope > .tor-list-row-part').map((p) => p.classes().find((c) => c.startsWith('tor-list-row-') && c !== 'tor-list-row-part'))).toEqual([
      'tor-list-row-title',
      'tor-list-row-status',
      'tor-list-row-meta',
      'tor-list-row-actions',
    ])
    // the recipe at source: from 641 up the word on line 1, at 640 and below on line 2
    expect(milestonesTableSrc).toMatch(/compact\.value \? \[\['title', 'status'\], \['meta', 'counts'\]\] : \[\['title', 'status', 'meta'\], \['counts'\]\]/)
    // line 2: the counts with their nouns (a bare figure means nothing
    // without a column head), and the date line at this tier
    const counts = first.find('.tor-list-row-counts').text()
    expect(counts).toContain('10')
    expect(counts).toContain('3 runs')
    expect(counts).toContain('2 open defects')
    expect(counts).toContain('created')
    // the released row: the lifecycle word in meta, the relative stamp
    expect(rows[1]!.find('.tor-list-row-meta .statusword').text()).toBe('released')
    expect(rows[1]!.find('.tor-list-row-counts .datestamp').text()).toContain('released')
    w.unmount()
  })

  it('at 640 and below the lifecycle word, and while renaming the hint, stand on line 2 before the counts; line 1 keeps the name, the verdict and the menu (fix-filter-card-and-chrome-rest R11)', async () => {
    stubTier('compact')
    stubApi({})
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    const lines = () => w.find('[data-testid="milestone-row-1.4.0"]').findAll(':scope > .tor-list-row-line')
      .map((l) => l.findAll(':scope > .tor-list-row-part').map((p) => p.classes().find((c) => c.startsWith('tor-list-row-') && c !== 'tor-list-row-part')))
    expect(lines()).toEqual([
      ['tor-list-row-title', 'tor-list-row-status', 'tor-list-row-actions'],
      ['tor-list-row-meta', 'tor-list-row-counts'],
    ])
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await flushPromises()
    await w.findAll('[role="menuitem"]').find((i) => i.text().startsWith('Rename'))!.trigger('click')
    await flushPromises()
    expect(w.findAll(':scope .tor-list-row-line')[1]!.find('.rename-hint').exists()).toBe(true)
    w.unmount()
  })

  it('the narrow rows keep every verb: the row menu arms the release strip in place under the row', async () => {
    stubTier('narrow')
    const patches: { body: Record<string, unknown> }[] = []
    stubApi({
      '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
        if (opts?.method === 'PATCH') patches.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
        return { data: milestone({ status: 'released', releasedAt: 300 }) }
      },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone()] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    await w.findAll('.menu-item').find((b) => b.text().includes('Release'))!.trigger('click')
    await flushPromises()
    // the strip is the NEXT list item, in place under its row
    const strip = w.find('[data-testid="milestone-confirm-mst_1"]')
    expect(strip.exists()).toBe(true)
    expect(strip.element.closest('li')?.previousElementSibling).toBe(w.find('[data-testid="milestone-row-1.4.0"]').element)
    await w.find('[data-testid="milestone-confirm-verb-mst_1"]').trigger('click')
    await flushPromises()
    expect(patches[0]?.body.status).toBe('released')
    expect(w.emitted('changed')).toBeTruthy()
    w.unmount()
  })

  it('the row menu\'s focus law, in both tiers: opening moves focus INTO the menu, one menu is open at a time, a cancelled strip returns focus to its ⋮, and the popover\'s close (update:open false) clears the host (Esc and outside-click)', async () => {
    // the exit fade lingers a closing panel 120ms: the open panel is
    // read scoped (the file's idiom), and each switch lets the fade settle
    const fade = () => new Promise((r) => setTimeout(r, 140))
    for (const tier of ['wide', 'narrow'] as const) {
      stubTier(tier)
      stubApi({})
      const w = mount(MilestonesTable, {
        attachTo: document.body,
        props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: '1.3.0' })] },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
      })
      await flushPromises()
      const a = w.find('[data-testid="milestone-menu-1.4.0"]')
      const b = w.find('[data-testid="milestone-menu-1.3.0"]')
      const openPanels = () => w.findAll('.tor-pop:not(.tor-pop-closing)')
      // opening A: one panel, and focus moved into it (the popover law:
      // the panel lives far from the trigger in tab order)
      await a.trigger('click')
      await flushPromises()
      expect(openPanels()).toHaveLength(1)
      expect((document.activeElement as HTMLElement)?.classList.contains('menu-item')).toBe(true)
      expect(a.attributes('aria-expanded')).toBe('true')
      // opening B closes A (the one-open grammar: one menuFor ref)
      await b.trigger('click')
      await flushPromises()
      expect(a.attributes('aria-expanded')).toBe('false')
      expect(b.attributes('aria-expanded')).toBe('true')
      expect(openPanels()).toHaveLength(1)
      // A's exit fade ends 120ms after B opened, and TorPopover emits its
      // update:open(false) THEN: the stale close must not take B's menu
      // down with it (the host honors a close only from the open row)
      await fade()
      expect(b.attributes('aria-expanded')).toBe('true')
      expect(a.attributes('aria-expanded')).toBe('false')
      expect(openPanels()).toHaveLength(1)
      // the popover's close (Esc, an outside pointerdown, the stack) arrives
      // as update:open(false): the host clears menuFor, so the trigger
      // says closed (the `if (v) menuFor = id` form would leave it stuck)
      const menuB = w.findAllComponents(MilestoneRowMenu).find((c) => c.props('milestone').id === 'mst_2')!
      menuB.vm.$emit('update:open', false)
      await flushPromises()
      expect(b.attributes('aria-expanded')).toBe('false')
      expect(openPanels()).toHaveLength(0)
      // reopen B, arm Release on it, cancel: focus returns to B\'s ⋮
      await fade()
      await b.trigger('click')
      await flushPromises()
      const release = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((x) => x.text().includes('Release'))!
      await release.trigger('click')
      await flushPromises()
      const strip = w.find('[data-testid="milestone-confirm-mst_2"]')
      expect(strip.exists()).toBe(true)
      const cancel = strip.findAll('button').find((x) => /cancel/i.test(x.text()))!
      ;(document.activeElement as HTMLElement | null)?.blur()
      await cancel.trigger('click')
      await flushPromises()
      expect(document.activeElement).toBe(b.element)
      w.unmount()
      await fade()
    }
  })

  it('the narrow form\'s second line keeps the "manual" origin chip (the wide meta names every origin; before this the chip silently dropped below 1024), and the census case name is one line with its full key on the title', async () => {
    stubTier('narrow')
    stubApi({
      'milestones/mst_1/cases': {
        data: [{ caseId: 'demo#tests#login#with-a-long-key', fullName: 'demo#tests#login#with-a-long-key', status: 'failed', known: false, testrunId: 'run_01M6XG48XXW9SS9FB7G3EWQYHM', updatedAt: 5 }],
      },
      '/milestones/': { data: milestone() },
    })
    const w = mount(MilestonesTable, {
      props: { project: 'demo', milestones: [milestone({ origin: 'manual' }), milestone({ id: 'mst_2', name: '1.3.0', origin: 'ingest' })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    const rows = w.findAll('[data-testid="milestones-table"] ul > li.tor-list-row')
    expect(rows[0]!.find('.tor-list-row-counts .origin').text()).toBe('manual')
    expect(rows[0]!.find('.tor-list-row-counts .origin').attributes('title')).toContain('Re-derive never touches')
    // the derived origin is the wide meta\'s fact, not repeated here
    expect(rows[1]!.find('.tor-list-row-counts .origin').exists()).toBe(false)
    // the census case name: one line, the full key on the title (the opus
    // UI review\'s P2: a 25-character key broke over two lines at 390)
    await w.find('[data-testid="milestone-expand-1.4.0"]').trigger('click')
    await flushPromises()
    const caseLink = w.find('[data-testid="milestone-census"] .casename')
    expect(caseLink.attributes('title')).toBe('demo#tests#login#with-a-long-key')
    const firstChild = milestonesTableSrc.slice(milestonesTableSrc.indexOf('.narrow .census-table td:first-child {'))
    const rule = firstChild.slice(0, firstChild.indexOf('}'))
    expect(rule).not.toContain('white-space: normal')
    expect(rule).not.toContain('overflow-wrap')
    w.unmount()
  })

  it('the Dates column is a date-only stamp with a FOUR-DIGIT YEAR in all three branches (the opus UI review\'s P1-3: "Nov 16, 20" read as 2020)', async () => {
    stubApi({})
    const starts = new Date(2026, 10, 16).getTime()
    const ends = new Date(2026, 11, 14).getTime()
    const w = mount(MilestonesTable, {
      props: {
        project: 'demo',
        milestones: [
          milestone({ startsAt: starts, endsAt: ends }),
          milestone({ id: 'mst_2', name: '1.3.0', startsAt: starts }),
          milestone({ id: 'mst_3', name: '1.2.0', endsAt: ends }),
        ],
      },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    const dates = w.findAll('td.dates').map((d) => d.text())
    expect(dates).toHaveLength(3)
    expect(dates[0]).toBe('Nov 16, 2026 → Dec 14, 2026')
    expect(dates[1]).toBe('from Nov 16, 2026')
    expect(dates[2]).toBe('until Dec 14, 2026')
    for (const line of dates) {
      expect(line).toMatch(/\b2026\b/)
      expect(line).not.toMatch(/\b20\b/)
      expect(line).not.toContain(':')
    }
    w.unmount()
  })

  it('the compact tier (390) drops the date stamp from the counts line by CSS (the line\'s budget: D6, mobile shows less)', () => {
    const media = milestonesTableSrc.slice(milestonesTableSrc.indexOf('@media (max-width: 640px)'))
    expect(media).toMatch(/\.datestamp\s*\{\s*display: none;/)
    // and the tiers are the two house lines only (the token-lint law; listsScrollTables.spec.ts's geometry law
    // over the table sources). The fix round restored this pin's strict letter: the milestones triggers' coarse
    // floor stands in base.css now (keyed on the wide table's marker class), so no pointer media remains in
    // either sheet — round 0 had admitted a pointer query here while the floor sat in the table's own sheet
    for (const src of [milestonesTableSrc, milestoneRowMenuSrc])
      for (const m of src.match(/@media[^{]+/g) ?? []) {
      expect(m.includes('max-width: 1023px') || m.includes('max-width: 640px') || m.includes('prefers-reduced-motion'), `the media prelude "${m.trim()}" is a house line or reduced motion`).toBe(true)
    }
  })
})

describe('MilestoneRowMenu: TorPopover is the ONE surface', () => {
  /** the content rule's block, pinned at source (jsdom computes no CSS:
   *  the listsScrollTables precedent) */
  function contentRule(): string {
    const i = milestoneRowMenuSrc.indexOf('.pop.menu {')
    expect(i, 'the content rule exists').toBeGreaterThanOrEqual(0)
    return milestoneRowMenuSrc.slice(i, milestoneRowMenuSrc.indexOf('}', i))
  }

  it('the menu content carries the house menu grammar and NO placement or surface of its own (the primitive places and paints the panel)', () => {
    const rule = contentRule()
    // the house grammar (TorToolbarMore's .pop.menu, S6b): a column of
    // rows, the negative margin eating the panel's padding
    expect(rule).toMatch(/display: flex;/)
    expect(rule).toMatch(/flex-direction: column;/)
    expect(rule).toMatch(/min-width: 180px;/)
    expect(rule).toMatch(/margin: calc\(var\(--tor-space-3\) \* -1\);/)
    // NOT the hand-rolled teleport's placement and surface: inside the
    // primitive those emptied the panel (26px) and floated the rows
    // below it as a second surface (the ix-menu cells of 2.A1b)
    for (const decl of ['position:', 'top:', 'right:', 'z-index', 'background', 'border', 'box-shadow']) {
      expect(rule, `.pop.menu re-declares "${decl}"`).not.toContain(decl)
    }
  })

  it('the open menu is one panel: role="menu" is TorPopover\'s .tor-pop and the rows sit inside it', async () => {
    stubApi({})
    const w = mount(MilestoneRowMenu, {
      props: { milestone: milestone(), open: true },
      global: { stubs: { teleport: true } },
    })
    await flushPromises()
    const panel = w.find('.tor-pop[role="menu"]')
    expect(panel.exists()).toBe(true)
    expect(panel.attributes('aria-label')).toBe('Milestone actions')
    expect(panel.find('.pop.menu').exists()).toBe(true)
    expect(panel.findAll('.pop.menu .menu-item').length).toBeGreaterThan(0)
    // the rows are the panel's own flow: nothing between the panel and
    // the rows places itself (the content is a plain child)
    expect(panel.find('.pop.menu').element.parentElement).toBe(panel.element)
    w.unmount()
  })
})

// ── fix-a11y-floors-and-popovers, design 4 + design 8: A11Y-1's first
// critical — the row menu's icon-only trigger carried no name (axe
// `button-name`, 6 of 6 Milestones cells in the review). P13.
// ──────────────────────────────────────────────────────────────────────
describe('the row menu\'s trigger is named (fix-a11y-floors-and-popovers, P13)', () => {
  it('P13: every row menu trigger is announced "Actions for <milestone name>", in both tiers; the name is the trigger\'s alone (the panel keeps "Milestone actions")', async () => {
    for (const tier of ['wide', 'narrow'] as const) {
      stubTier(tier)
      stubApi({})
      const w = mount(MilestonesTable, {
        attachTo: document.body,
        props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: 'Sprint 43' })] },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
      })
      await flushPromises()
      const a = w.find('[data-testid="milestone-menu-1.4.0"]')
      const b = w.find('[data-testid="milestone-menu-Sprint 43"]')
      expect(a.attributes('aria-label'), tier).toBe('Actions for 1.4.0')
      expect(b.attributes('aria-label'), tier).toBe('Actions for Sprint 43')
      expect(a.attributes('aria-haspopup')).toBe('menu')
      expect(a.text().trim(), 'icon-only: the name is not visible text').toBe('')
      w.unmount()
      await new Promise((r) => setTimeout(r, 140))
    }
  })
})

// ── fix-narrow-tier-overflow, item 4 (design 2, P4.1): THE MILESTONES TABLE AT
// 1024. (a) THE DOCUMENT's OVERFLOW: the wrap is a scroll container
// (`overflow-x: auto`) and stood `position: static`; the Actions head's
// screen-reader text (`span.tor-sr`, absolutely positioned) had for containing
// block the document's, so its static position rode the overflowing table to
// its right edge (x 1080 with the demo's two names, 1228 with a 97-character
// name) and extended the document's scrollable area; on a touch tablet the
// mobile viewport took that width for its layout width. THE FIX:
// `position: relative` on `.tbl-wrap` (one declaration): the wrap becomes the
// containing block, its guard clips the span with the table, the document
// reads 1024. (b) THE FLOOR UNDER A FINGER: at both tiers the two triggers
// wear the house's band (`tor-hit`) and stand 44 wide under `(pointer:
// coarse)` (fix-touch-floors lot 3 floored the narrow rows, whose title
// part now lets its clip go). HAZARD 5: the positioned descendants inside
// the wrap are enumerated before and after (the two head spans alone had
// the document's; every part inside a row keeps the row, which is
// `position: relative`; `td.acts` keeps its own). THE MUTANTS: m4-a the
// position dropped; m4-e tor-hit off the trigger. jsdom computes no CSS:
// the DOM classes and the style are read here; the
// page is ds-milestones-list.e2e.ts (P4.2).
// ──────────────────────────────────────────────────────────────────────
describe('the wide table\'s wrap contains its positioned parts and its two triggers take the touch floor (fix-narrow-tier-overflow, item 4; P4.1): the source and DOM pins', () => {
  const styleOf = (sfc: string): string => {
    const blocks = [...sfc.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!)
    return blocks.join('\n').replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))
  }
  /** every `@media (<query>) { … }` body of a sheet, the query verbatim */
  const mediaBodies = (css: string): { query: string; body: string }[] => {
    const out: { query: string; body: string }[] = []
    for (const m of css.matchAll(/@media([^{]+)\{/g)) {
      const open = m.index! + m[0].length - 1
      let depth = 0
      for (let i = open; i < css.length; i++) {
        if (css[i] === '{') depth++
        else if (css[i] === '}' && --depth === 0) {
          out.push({ query: m[1]!.trim(), body: css.slice(open + 1, i) })
          break
        }
      }
    }
    return out
  }
  const rulesOf = (text: string): Record<string, Set<string>> => {
    const out: Record<string, Set<string>> = {}
    for (const m of text.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
      const sel = m[1]!.trim().replace(/\s+/g, ' ')
      out[sel] = new Set([...(out[sel] ?? []), ...m[2]!.split(';').map((d) => d.trim().replace(/\s+/g, ' ')).filter(Boolean)])
    }
    return out
  }
  const tableCss = styleOf(milestonesTableSrc)
  const menuCss = styleOf(milestoneRowMenuSrc)
  const has = (decls: Set<string> | undefined, declaration: string): boolean => !!decls && decls.has(declaration)
  const mountTable = async (tier: 'wide' | 'narrow') => {
    stubTier(tier)
    stubApi({})
    const w = mount(MilestonesTable, {
      attachTo: document.body,
      props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_2', name: 'Sprint 43' })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    return w
  }

  it('P4.1 (a): .tbl-wrap declares position: relative beside its overflow guard; td.acts keeps position: relative; the wrap\'s own positioned descendants are the two head spans and the empty Readiness\'s spoken word (all clipped by the guard)', () => {
    const bare = rulesOf(tableCss.replace(/@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}/g, ''))
    expect(bare['.tbl-wrap']?.has('position: relative'), '.tbl-wrap is the containing block of its rows\' positioned parts (m4-a drops it: the document read 1080 and 1228 at 1024)').toBe(true)
    expect(bare['.tbl-wrap']?.has('overflow-x: auto'), 'the overflow guard stands').toBe(true)
    expect(bare['.tbl-wrap.narrow']?.has('overflow: visible'), 'the narrow wrap is no scroller').toBe(true)
    expect(bare['.acts']?.has('position: relative'), 'td.acts keeps its own position (the menus anchor to the cell)').toBe(true)
    // the enumeration (hazard 5): no rule of the table\'s own sheet places a descendant absolutely; the two
    // head spans and the Readiness cell\'s "none" are the house\'s screen-reader text (base.css: .tor-sr,
    // position: absolute): the guard is their containing block, so none of them widens the document
    expect(Object.values(bare).some((decls) => [...decls].some((d) => /^position:\s*absolute/.test(d))), 'the table\'s own sheet places nothing absolutely').toBe(false)
    expect(milestonesTableSrc.match(/<span class="tor-sr">/g), 'the screen-reader texts: the Expand and Actions heads, the empty Readiness').toHaveLength(3)
    expect(milestonesTableSrc).toContain('<th><span class="tor-sr">Actions</span></th>')
    expect(milestonesTableSrc).toContain('<span class="tor-sr">none</span>')
    // every part inside a row keeps the row for containing block (TorListRow is position: relative; its actions part too)
    const rowCss = readFileSync(resolve(process.cwd(), 'src/components/ui/TorListRow.vue'), 'utf8')
    expect(rulesOf(styleOf(rowCss))['.tor-list-row']?.has('position: relative'), 'the row is positioned: its parts\' containing block is the row, before and after').toBe(true)
  })

  // fix-touch-floors, lot 3: BOTH TIERS' TRIGGERS ANSWER A FINGER. The narrow rows' two triggers hit 24 by 24
  // until the title part's clip let their bands through; now they wear the band and stand 44 wide as the wide
  // table's two do.
  it('P4.1 (b): both tiers\' expand verb and row menu trigger carry tor-hit; they stand 44 wide under a coarse pointer (base.css for the wide verb and the menu\'s trigger, the table\'s narrow coarse block for the narrow verb, whose title part lets its clip go); the sheets hold every media on the tier lines', async () => {
    const wide = await mountTable('wide')
    expect(wide.find('table.tbl').exists(), 'the wide tier is the table').toBe(true)
    const wideVerb = wide.find('[data-testid="milestone-expand-1.4.0"]')
    const wideMenu = wide.find('[data-testid="milestone-menu-1.4.0"]')
    expect(wideVerb.classes(), 'the wide tier\'s expand verb wears the house\'s band').toContain('tor-hit')
    expect(wideMenu.classes(), 'the wide tier\'s trigger wears the house\'s band').toContain('tor-hit')
    expect(wideVerb.element.closest('.tbl'), 'the expand verb sits in the wide table').toBeTruthy()
    const wideTableClasses = wide.find('table.tbl').classes()
    wide.unmount()
    await new Promise((r) => setTimeout(r, 140))

    const narrow = await mountTable('narrow')
    expect(narrow.find('table.tbl').exists(), 'the narrow tier is no table').toBe(false)
    expect(narrow.find('[data-testid="milestone-expand-1.4.0"]').classes(), 'the narrow expand verb wears the band').toEqual(['iconbtn', 'exp', 'tor-hit'])
    const narrowMenu = narrow.find('[data-testid="milestone-menu-1.4.0"]')
    expect(narrowMenu.classes(), 'the narrow row\'s trigger wears the band').toEqual(['menu-trigger', 'tor-hit'])
    expect(narrowMenu.element.closest('.rowmenu'), 'the trigger sits in the menu\'s own root, the floor\'s key').toBeTruthy()
    const narrowMarkers = narrow.findAll('.milestones-wide-table').length
    narrow.unmount()
    await new Promise((r) => setTimeout(r, 140))

    // THE MARKER (the wide verb's key in base.css: the wide table alone wears it)
    expect(wideTableClasses, 'the wide table wears the marker class its coarse rule in base.css is keyed on').toContain('milestones-wide-table')
    expect(narrowMarkers, 'the narrow tier wears no marker').toBe(0)

    const baseCss = readFileSync(resolve(process.cwd(), 'src/styles/base.css'), 'utf8')
    const coarseBase = mediaBodies(baseCss).filter((m) => m.query === '(pointer: coarse)')
    const baseRules = rulesOf(coarseBase.map((m) => m.body).join('\n'))
    const declOf = (part: string): Set<string> | undefined => Object.entries(baseRules).find(([sel]) => sel.split(',').map((x) => x.trim()).includes(part))?.[1]
    expect(has(declOf('.milestones-wide-table .iconbtn'), 'min-width: 44px'), 'the wide expand verb stands 44 wide under a coarse pointer, by base.css').toBe(true)
    expect(has(declOf('.rowmenu .menu-trigger'), 'min-width: 44px'), 'the row menu\'s trigger stands 44 wide under a coarse pointer, on both tiers').toBe(true)
    expect(declOf('.iconbtn'), 'no bare floor on every icon button (it would reach ten other tables)').toBeUndefined()
    expect(declOf('.menu-trigger'), 'no bare floor on every menu trigger').toBeUndefined()
    expect(Object.keys(baseRules).some((sel) => sel.split(',').some((x) => x.trim() === '.tbl .iconbtn' || x.trim() === '.tbl .menu-trigger')), 'the floor never keys on the common table class').toBe(false)

    // the narrow tier's own block: the verb's width and the clip that lets go
    const narrowRules = rulesOf(
      mediaBodies(tableCss)
        .filter((m) => m.query === '(pointer: coarse) and (max-width: 1023px)')
        .map((m) => m.body)
        .join('\n'),
    )
    expect(has(narrowRules['.narrow .exp'], 'min-width: 44px'), 'the narrow expand verb stands 44 wide').toBe(true)
    expect(has(narrowRules['.narrow :deep(.tor-list-row-title)'], 'overflow: visible'), 'the title part\'s clip lets the two bands through').toBe(true)

    // every media of the two sheets sits on a tier line or reduced motion (listsScrollTables.spec.ts's law)
    for (const source of [milestonesTableSrc, milestoneRowMenuSrc]) {
      for (const m of source.match(/@media[^{]+/g) ?? []) {
        expect(m.includes('max-width: 1023px') || m.includes('max-width: 640px') || m.includes('prefers-reduced-motion'), `the media prelude "${m.trim()}" sits on a tier line or reduced motion`).toBe(true)
      }
    }
    expect(menuCss, 'the menu\'s own sheet declares no width floor').not.toMatch(/min-width:\s*44px/)
  })
})

describe('inline rename composition & consumed-key guards (fix-inline-cancels-composition-guard, P3 & P11)', () => {
  for (const tier of ['wide', 'narrow'] as const) {
    it(`P3 (${tier}): rename input ignores isComposing and defaultPrevented Escape; real unconsumed Escape cancels, marks defaultPrevented, and sends no PATCH on blur`, async () => {
      stubTier(tier)
      const patches: { body: Record<string, unknown> }[] = []
      stubApi({
        '/milestones/mst_1': (_url: string, opts?: { body?: unknown; method?: string }) => {
          if (opts?.method === 'PATCH') patches.push({ body: (opts?.body ?? {}) as Record<string, unknown> })
          return { data: milestone() }
        },
      })
      const w = mount(MilestonesTable, {
        attachTo: document.body,
        props: { project: 'demo', milestones: [milestone()] },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
      })
      await flushPromises()
      expect(w.find('table.tbl').exists(), `mounted in ${tier} tier`).toBe(tier === 'wide')

      await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
      await w.findAll('.menu-item').find((b) => b.text().includes('Rename'))!.trigger('click')
      // let the row menu TorPopover finish its 120ms exit fade so no stale layer
      // sits on layers.ts when the real unconsumed Escape fires
      await new Promise((r) => setTimeout(r, 200))
      await flushPromises()
      expect(openLayers().length, `${tier}: row menu layer closed before rename Escape`).toBe(0)

      const input = w.find('input[aria-label="Milestone name"]')
      expect(input.exists(), `${tier} rename input mounts`).toBe(true)
      await input.setValue('1.4.0-ime')
      const el = input.element as HTMLInputElement

      const readDraft = () => {
        const f = w.find('input[aria-label="Milestone name"]')
        return f.exists() ? (f.element as HTMLInputElement).value : undefined
      }

      // 1. IME Escape: stays mounted, draft intact, event left unprevented for IME
      const imeEv = new KeyboardEvent('keydown', {
        key: 'Escape',
        isComposing: true,
        bubbles: true,
        cancelable: true,
      })
      el.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(imeEv.defaultPrevented, `${tier}: isComposing Escape is not prevented`).toBe(false)
      expect.soft(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: stays open under isComposing Escape`).toBe(true)
      expect.soft(readDraft(), `${tier}: draft intact after isComposing Escape`).toBe('1.4.0-ime')

      // 2. Consumed Escape (defaultPrevented already true): stays mounted, draft intact
      const consumedEv = new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await flushPromises()
      expect.soft(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: stays open under defaultPrevented Escape`).toBe(true)
      expect.soft(readDraft(), `${tier}: draft intact after defaultPrevented Escape`).toBe('1.4.0-ime')
      expect.soft(patches, `${tier}: zero PATCHes under guarded Escapes`).toHaveLength(0)

      // 3. Guard: real unconsumed Escape cancels, marks defaultPrevented, and blur sends no PATCH
      const realEv = new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      })
      el.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, `${tier}: real Escape marks defaultPrevented`).toBe(true)
      expect(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: real Escape cancels rename`).toBe(false)
      el.dispatchEvent(new FocusEvent('blur'))
      await flushPromises()
      expect(patches, `${tier}: no PATCH on unmount blur after cancel`).toHaveLength(0)
      w.unmount()
    })
  }

  it('P11: source law — none of the five house inline-rename components binds @keydown.esc.prevent or @keyup.esc outside comments', () => {
    const renameFiles = [
      'src/components/milestones/MilestonesTable.vue',
      'src/components/defects/DefectHeader.vue',
      'src/components/settings/FilterGroupsEditor.vue',
      'src/components/settings/LabelKindRegistry.vue',
      'src/components/settings/SpacesSection.vue',
    ]
    const forbidden = /@(?:keydown(?:\.[a-z]+)*\.esc(?:\.[a-z]+)*\.prevent|keydown(?:\.[a-z]+)*\.prevent(?:\.[a-z]+)*\.esc|keyup(?:\.[a-z]+)*\.esc)\b/g
    const violations: string[] = []
    for (const rel of renameFiles) {
      const raw = readFileSync(resolve(process.cwd(), rel), 'utf8')
      const tmplStart = raw.indexOf('<template>')
      const tmplEnd = raw.lastIndexOf('</template>')
      const templateNoComments = raw.slice(tmplStart, tmplEnd).replace(/<!--[\s\S]*?-->/g, '')
      for (const m of templateNoComments.matchAll(forbidden)) {
        violations.push(`${rel}: ${m[0]}`)
      }
    }
    expect(violations, 'no inline rename binds @keydown.esc.prevent or @keyup.esc outside comments').toEqual([])
  })

  for (const tier of ['wide', 'narrow'] as const) {
    it(`P6 (fix-product-follow-ups-batch-3, ${tier}): rename input ignores isComposing, keyCode 229, and defaultPrevented Enter; real Enter commits and marks defaultPrevented`, async () => {
      stubTier(tier)
      const patches: unknown[] = []
      stubApi({
        'milestones/mst_1': (_url: string, opts?: { method?: string; body?: unknown }) => {
          if (opts?.method === 'PATCH') patches.push(opts.body)
          return { data: milestone({ name: '1.4.0-real' }) }
        },
      })
      const w = mount(MilestonesTable, {
        props: { project: 'demo', milestones: [milestone()] },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
        attachTo: document.body,
      })
      await flushPromises()
      await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
      await w
        .findAll('.tor-pop:not(.tor-pop-closing) .menu-item')
        .find((b) => b.text().includes('Rename'))!
        .trigger('click')
      await flushPromises()
      const input = w.find('input[aria-label="Milestone name"]')
      expect(input.exists()).toBe(true)
      await input.setValue('1.4.0-ime')
      const el = input.element as HTMLInputElement

      // 1. isComposing: true
      const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
      el.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(imeEv.defaultPrevented, `${tier}: isComposing Enter stays unprevented`).toBe(false)
      expect.soft(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: stays open under isComposing Enter`).toBe(true)

      // 2. Safari/WebKit keyCode === 229 with isComposing === false
      const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
      Object.defineProperty(wkEv, 'keyCode', { value: 229 })
      el.dispatchEvent(wkEv)
      await flushPromises()
      expect.soft(wkEv.defaultPrevented, `${tier}: keyCode 229 Enter stays unprevented`).toBe(false)
      expect.soft(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: stays open under keyCode 229 Enter`).toBe(true)

      // 3. defaultPrevented: true
      const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await flushPromises()
      expect.soft(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: stays open under consumed Enter`).toBe(true)
      expect.soft(patches, `${tier}: zero PATCHes under guarded Enters`).toHaveLength(0)

      // 4. Real uncomposed Enter commits once and marks defaultPrevented
      await input.setValue('1.4.0-real')
      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      el.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, `${tier}: real Enter marks defaultPrevented`).toBe(true)
      expect(patches, `${tier}: real Enter commits once`).toHaveLength(1)
      expect(w.find('input[aria-label="Milestone name"]').exists(), `${tier}: input closes on commit`).toBe(false)
      w.unmount()
    })
  }

  it('P16 (fix-product-follow-ups-batch-3): source law — none of the 11 governed text-input Enter hosts binds @keydown.enter.prevent or @keyup.enter outside comments', () => {
    const enterFiles = [
      'src/components/milestones/MilestonesTable.vue',
      'src/components/defects/DefectHeader.vue',
      'src/components/settings/FilterGroupsEditor.vue',
      'src/components/settings/LabelKindRegistry.vue',
      'src/components/settings/SpacesSection.vue',
      'src/components/settings/GlobalSettingsSection.vue',
      'src/components/settings/TemplateVarsEditor.vue',
      'src/components/report/ResultsTreeSidebar.vue',
      'src/views/LoginView.vue',
      'src/components/filter/TorFilter.vue',
      'src/components/filter/TorFilterLane.vue',
    ]
    const forbidden = /@(?:keydown\.enter\.prevent|keydown\.prevent\.enter|keyup(?:\.[a-z]+)*\.enter)\b/g
    const violations: string[] = []
    for (const rel of enterFiles) {
      const raw = readFileSync(resolve(process.cwd(), rel), 'utf8')
      const tmplStart = raw.indexOf('<template>')
      const tmplEnd = raw.lastIndexOf('</template>')
      const templateNoComments = raw.slice(tmplStart, tmplEnd).replace(/<!--[\s\S]*?-->/g, '')
      for (const m of templateNoComments.matchAll(forbidden)) {
        violations.push(`${rel}: ${m[0]}`)
      }
    }
    expect(violations, 'no governed text-input Enter host binds @keydown.enter.prevent or @keyup.enter outside comments').toEqual([])
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The milestones list's and the Unassigned lane's load errors read their failure
// by KIND through the landed table (the thrown value kept, the copy derived —
// `useErrorCopy`): a 500 with the shared sentence reads "<what>: server error
// (500)", shows the id whole, never the opaque sentence nor the API key hint; a
// network failure and a 401 keep the reachability hint; a 404 keeps the server's
// message and guidance. The developer notes both wore as their hint are gone
// (R1), and the mounting claim with them (R2). Mutants: M1 (the kind test
// inverted) and M2 (the hint restored on 5xx) red the 500 legs; M3 (a host
// flattening its message) reds the id line; M7 (a note or the claim back) reds
// P4 and the source reads below.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
/** a thrown value the kind table reads: the status duck-typed on an Error */
const ecThrown = (status: number, message: string, guidance?: string) =>
  Object.assign(new Error(message), { status, code: 'x', ...(guidance ? { guidance } : {}) })
const EC_KINDS: [string, unknown, { title: string; hint: string; id?: string }][] = [
  ['a 500 with the shared sentence', ecThrown(500, EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
  ['a network failure', ecThrown(0, 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
  ['a 401', ecThrown(401, 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
  ['a 404', ecThrown(404, 'no such project "x"', 'create it first'), { title: 'no such project "x"', hint: 'create it first' }],
]
/** the alert's copy under the host's `what` (the first alert on the page: the active tab's) */
function ecExpectByKind(w: VueWrapper, what: string, want: { title: string; hint: string; id?: string }) {
  const alert = w.find('.state[role="alert"]')
  expect(alert.exists(), 'the error state renders').toBe(true)
  expect(alert.find('.state-title').text()).toBe(`${what}: ${want.title}`)
  expect(alert.find('.state-hint').text()).toBe(want.hint)
  const id = alert.find('code.state-id')
  if (want.id) {
    expect(id.exists(), 'the id line').toBe(true)
    expect(id.text()).toBe(want.id)
    expect(id.attributes('title')).toBe(want.id)
    expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
  } else {
    expect(id.exists(), 'no id line under this kind').toBe(false)
  }
  if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
  expect(alert.text()).not.toContain('internal error;')
  expect(alert.find('button.retry').exists()).toBe(true)
  // R1: no developer note under any kind
  expect(alert.text()).not.toContain('lights up without changes')
  expect(alert.text()).not.toContain('query-plane')
}
const ecRun = (over: Partial<TestRunItem> = {}): TestRunItem => ({
  id: 'run_1', projectId: 'demo', title: 'dev run on feature branch', lifecycle: 'finished', createdAt: 5,
  counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0 }, resultSeq: 1, ...over,
})

describe('MilestonesView + UnassignedRunsLane: the error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  for (const [kind, err, want] of EC_KINDS) {
    it(`the list under ${kind} reads the table's copy under its what`, async () => {
      stubApi({
        '/milestones': () => {
          throw err
        },
        '/testruns': () => ({ data: [ecRun()], page: { limit: 1, total: 1 } }),
      })
      const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
      await flushPromises()
      ecExpectByKind(w, 'Milestones unavailable', want)
      w.unmount()
    })
    it(`the Unassigned lane under ${kind} reads the table's copy under its what`, async () => {
      stubApi({
        '/milestones': () => ({ data: [] }),
        '/testruns': () => {
          throw err
        },
      })
      const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
      await flushPromises()
      await w.find('[data-testid="milestones-tab-unassigned"]').trigger('click')
      await flushPromises()
      // the lane's own alert, inside the lane (the list tab's state is not rendered on this tab)
      const lane = w.find('[data-testid="unassigned-lane"]')
      expect(lane.exists()).toBe(true)
      expect(lane.find('.state[role="alert"]').exists()).toBe(true)
      ecExpectByKind(w, 'Unassigned runs unavailable', want)
      w.unmount()
    })
  }

  it('P4 (source): the view and the lane carry neither developer note nor the mounting claim', () => {
    for (const src of [milestonesViewSrc, readFileSync(resolve(process.cwd(), 'src/components/milestones/UnassignedRunsLane.vue'), 'utf8')]) {
      expect(src).not.toContain('lights up without changes')
      expect(src).not.toContain('query-plane')
      expect(src).not.toContain('not mounted on this server yet')
    }
  })
})

// A journey cannot stage a press with no click without leaning on the
// engine's own gesture rules, so the pair of events is sent here by hand
describe('UnassignedRunsLane: the tap beside an open picker (simplify-phone-lists, P14)', () => {
  it('a press that never becomes a click leaves nothing armed: the next press and its click open the run', async () => {
    // the phone tier: run rows, not the table
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query === '(max-width: 640px)',
      addEventListener: () => {},
      removeEventListener: () => {},
    }))
    stubApi({ '/testruns': () => ({ data: [ecRun()], page: { limit: 50, total: 1 } }) })
    const push = vi.fn()
    const w = mount(UnassignedRunsLane, {
      props: { project: 'demo' },
      attachTo: document.body,
      global: {
        provide: { [routerKey as symbol]: { push } },
        stubs: {
          RouterLink: RouterLinkStub,
          MilestoneCombobox: { template: '<button type="button" data-testid="control" aria-expanded="false" />' },
        },
      },
    })
    await flushPromises()
    const row = w.get('[data-testid="unassigned-run_1"]').element
    const control = w.get('[data-testid="control"]').element
    const press = () => row.dispatchEvent(new Event('pointerdown', { bubbles: true }))
    const click = () => row.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail: 1 }))

    // the guard is live in this mount: a whole tap beside an open picker is eaten
    control.setAttribute('aria-expanded', 'true')
    press()
    click()
    expect(push).not.toHaveBeenCalled()

    // armed by a press that ends in no click (a scroll, a drag off the row)
    press()
    control.setAttribute('aria-expanded', 'false')
    press()
    click()
    expect(push).toHaveBeenCalledTimes(1)
    w.unmount()
  })
})

// ── a project switch (openspec fix-small-2026-12-28-late-answers-and-rows,
// items 1 and 3): the view keeps its instance, so an answer and a row are
// their own project's alone
describe('MilestonesView: a project switch', () => {
  afterEach(() => {
    routeMock.params.project = 'demo'
  })

  const run = (id: string, title: string): TestRunItem => ({
    id,
    projectId: 'demo',
    title,
    lifecycle: 'finished',
    createdAt: 5,
    counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
    resultSeq: 1,
  })
  const mountView = () =>
    mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
  /** an answer the test lands, or fails, when it chooses */
  function held() {
    let land!: (v: unknown) => void
    let fail!: (e: unknown) => void
    const answer = new Promise((res, rej) => {
      land = res
      fail = rej
    })
    return { answer, land, fail }
  }

  it('the former project\'s list and badge, landing after the new one\'s, are dropped', async () => {
    const list = held()
    const badge = held()
    stubApi({
      '/projects/demo/milestones': () => list.answer,
      '/projects/demo/testruns': () => badge.answer,
      '/projects/other/milestones': { data: [milestone({ id: 'mst_9', name: 'other-1' })] },
      '/projects/other/testruns': { data: [], page: { limit: 1, total: 4 } },
    })
    const w = mountView()
    await flushPromises()
    routeMock.params.project = 'other'
    await flushPromises()
    list.land({ data: [milestone({ name: 'demo-1' })] })
    badge.land({ data: [], page: { limit: 1, total: 7 } })
    await flushPromises()
    expect(w.find('[data-testid="milestone-row-other-1"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-row-demo-1"]').exists()).toBe(false)
    expect(w.find('[data-testid="milestones-tab-unassigned"]').text()).toContain('4')
    w.unmount()
  })

  it('the former project\'s failure, landing while the new one is read, is dropped', async () => {
    const former = held()
    const next = held()
    stubApi({
      '/projects/demo/milestones': () => former.answer,
      '/projects/other/milestones': () => next.answer,
    })
    const w = mountView()
    await flushPromises()
    routeMock.params.project = 'other'
    await flushPromises()
    former.fail(Object.assign(new Error('boom'), { status: 500 }))
    await flushPromises()
    expect(w.find('.state[role="alert"]').exists()).toBe(false)
    expect(w.find('.skel').exists(), 'the placeholder still stands').toBe(true)
    next.land({ data: [milestone({ id: 'mst_9', name: 'other-1' })] })
    await flushPromises()
    expect(w.find('[data-testid="milestone-row-other-1"]').exists()).toBe(true)
    w.unmount()
  })

  /** demo, other, demo again (openspec fix-late-answers-and-order, item 2):
   *  each read is held, so the two visits' answers land in any order. `asks`
   *  keeps demo's in the order they were made: [0] the first visit's, [1] the
   *  second's */
  async function awayAndBack() {
    const lists: ReturnType<typeof held>[] = []
    const badges: ReturnType<typeof held>[] = []
    const ask = (into: ReturnType<typeof held>[]) => () => {
      const next = held()
      into.push(next)
      return next.answer
    }
    const list = ask(lists)
    stubApi({
      '/projects/demo/milestones': list,
      '/projects/demo/testruns': ask(badges),
      '/projects/other/milestones': { data: [milestone({ id: 'mst_9', name: 'other-1' })] },
      '/projects/other/testruns': { data: [], page: { limit: 1, total: 4 } },
    })
    const w = mountView()
    await flushPromises()
    routeMock.params.project = 'other'
    await flushPromises()
    routeMock.params.project = 'demo'
    await flushPromises()
    expect(lists).toHaveLength(2)
    expect(badges).toHaveLength(2)
    return { w, lists, badges }
  }
  const demoRows = (name: string) => ({ data: [milestone({ name })] })
  const count = (total: number) => ({ data: [], page: { limit: 1, total } })
  const badgeText = (w: VueWrapper) => w.get('[data-testid="milestones-tab-unassigned"] .tab-count').text()
  const rowShown = (w: VueWrapper, name: string) => w.find(`[data-testid="milestone-row-${name}"]`).exists()

  for (const outcome of ['lands', 'fails'] as const) {
    const settle = (h: ReturnType<typeof held>, value: unknown) =>
      outcome === 'lands' ? h.land(value) : h.fail(Object.assign(new Error('boom'), { status: 500 }))

    it(`away and back: the first visit's list and badge, when each ${outcome} before the second's, say nothing`, async () => {
      const { w, lists, badges } = await awayAndBack()
      settle(lists[0]!, demoRows('demo-old'))
      settle(badges[0]!, count(7))
      await flushPromises()
      expect(rowShown(w, 'demo-old'), 'no row of the first visit').toBe(false)
      expect(w.find('.state[role="alert"]').exists(), 'no error of the first visit').toBe(false)
      expect(w.find('.skel').exists(), 'the placeholder stands').toBe(true)
      expect(badgeText(w), 'no number of the first visit').toBe('·')
      lists[1]!.land(demoRows('demo-new'))
      badges[1]!.land(count(2))
      await flushPromises()
      expect(rowShown(w, 'demo-new')).toBe(true)
      expect(badgeText(w)).toBe('2')
      w.unmount()
    })

    it(`away and back: the first visit's list and badge, when each ${outcome} after the second's, change nothing`, async () => {
      const { w, lists, badges } = await awayAndBack()
      lists[1]!.land(demoRows('demo-new'))
      badges[1]!.land(count(2))
      await flushPromises()
      settle(lists[0]!, demoRows('demo-old'))
      settle(badges[0]!, count(7))
      await flushPromises()
      expect(rowShown(w, 'demo-new'), 'the second visit\'s rows stand').toBe(true)
      expect(rowShown(w, 'demo-old')).toBe(false)
      expect(w.find('.state[role="alert"]').exists()).toBe(false)
      expect(badgeText(w)).toBe('2')
      w.unmount()
    })
  }

  it('away and back: a former ask that finishes does not end the read still out', async () => {
    // demo's first visit answers empty, so a read ended early would say
    // "No milestones yet" while demo's second is still out
    const other = held()
    const again = held()
    let demoAsks = 0
    stubApi({
      '/projects/demo/milestones': () => (++demoAsks === 1 ? { data: [] } : again.answer),
      '/projects/other/milestones': () => other.answer,
    })
    const w = mountView()
    await flushPromises()
    expect(w.find('[data-testid="milestones-empty"]').exists()).toBe(true)
    routeMock.params.project = 'other'
    await flushPromises()
    routeMock.params.project = 'demo'
    await flushPromises()
    other.land({ data: [] })
    await flushPromises()
    expect(w.find('[data-testid="milestones-empty"]').exists(), 'the read is still out').toBe(false)
    expect(w.find('.skel').exists()).toBe(true)
    again.land(demoRows('demo-new'))
    await flushPromises()
    expect(rowShown(w, 'demo-new')).toBe(true)
    w.unmount()
  })

  it('the Unassigned lane holds no run of the former project while the new one is read', async () => {
    const next = held()
    stubApi({
      '/milestones': { data: [] },
      '/projects/demo/testruns': { data: [run('run_demo', 'a demo run')], page: { limit: 50, total: 1 } },
      '/projects/other/testruns': () => next.answer,
    })
    const w = mountView()
    await flushPromises()
    await w.find('[data-testid="milestones-tab-unassigned"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="unassigned-run_demo"]').exists()).toBe(true)
    routeMock.params.project = 'other'
    await flushPromises()
    const lane = w.find('[data-testid="unassigned-lane"]')
    expect(lane.exists(), 'the tab stays').toBe(true)
    expect(lane.find('[data-testid="unassigned-run_demo"]').exists()).toBe(false)
    expect(lane.find('.skel').exists(), 'the placeholder stands').toBe(true)
    next.land({ data: [run('run_other', 'an other run')], page: { limit: 50, total: 1 } })
    await flushPromises()
    expect(w.find('[data-testid="unassigned-run_other"]').exists()).toBe(true)
    w.unmount()
  })

  it('a dry run is its own project\'s: none after a switch, and Apply writes to the project shown', async () => {
    const posts: string[] = []
    const report = (url: string) => {
      posts.push(url.replace('/api/v1/projects/', ''))
      return { data: { examined: 9, wouldMove: 7, wouldUnassign: 0, capped: 0, skipped: 2, truncated: false } }
    }
    stubApi({
      '/milestones': { data: [] },
      '/milestones/re-derive': report,
    })
    const w = mountView()
    await flushPromises()
    const click = async (id: string) => {
      await w.get(`[data-testid="${id}"]`).trigger('click')
      await flushPromises()
    }
    await click('rederive-toggle')
    await click('rederive-preview')
    expect(w.find('[data-testid="rederive-preview-result"]').exists()).toBe(true)
    routeMock.params.project = 'other'
    await flushPromises()
    expect(w.find('[data-testid="rederive-body"]').exists(), 'the panel stays open').toBe(true)
    expect(w.find('[data-testid="rederive-preview-result"]').exists(), 'no dry run of the former project').toBe(false)
    expect(w.find('[data-testid="rederive-apply"]').exists()).toBe(false)
    await click('rederive-preview')
    await click('rederive-apply')
    expect(posts).toEqual([
      'demo/milestones/re-derive/preview',
      'other/milestones/re-derive/preview',
      'other/milestones/re-derive',
    ])
    w.unmount()
  })
})

// ── the status form in a row (openspec refine-shell-and-tables, U5) ──────

describe('a status in a row is the dot and the word (U5)', () => {
  const VERDICTS = [
    ['failed', 'failed', 'new failed'],
    ['broken', 'broken', 'broken'],
    ['known', 'skipped', 'known fail'],
    ['unknown', 'unknown', 'unknown / not run'],
    ['passed', 'passed', 'passed'],
    ['', 'no-results', 'no case data'],
  ] as const

  const rows = () =>
    VERDICTS.flatMap(([verdict], i) => [
      milestone({ id: `mst_o${i}`, name: `open-${i}`, verdict }),
      milestone({ id: `mst_r${i}`, name: `released-${i}`, verdict, status: 'released', releasedAt: 900, verdictAt: 900 }),
    ])

  const run = (id: string, title: string): TestRunItem => ({
    id,
    projectId: 'demo',
    title,
    lifecycle: 'finished',
    createdAt: 5,
    counters: { passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 1, flaky: 0 },
    resultSeq: 1,
  })

  for (const tier of ['wide', 'narrow'] as const) {
    it(`each milestone verdict, ${tier}: its word, its tone, the lock when frozen, its title and test id; "no case data" wears the neutral mark`, async () => {
      stubTier(tier)
      stubApi({})
      const w = mount(MilestonesTable, {
        props: { project: 'demo', milestones: rows() },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
      })
      await flushPromises()
      VERDICTS.forEach(([, tone, word], i) => {
        for (const frozen of [false, true]) {
          const name = `${frozen ? 'released' : 'open'}-${i}`
          const cell = w.find(`[data-testid="milestone-verdict-${name}"]`)
          expect(cell.exists(), `${name}: the test id`).toBe(true)
          const label = cell.find('.tor-status-label')
          expect(label.exists(), `${name}: the dot and the word`).toBe(true)
          expect(label.text(), `${name}: the word`).toBe(word)
          expect(label.attributes('data-status'), `${name}: the tone`).toBe(tone)
          expect(label.classes(), `${name}: the tone's class`).toContain(tone)
          expect(label.find('.tor-status-dot').classes(), `${name}: the dot's tone`).toContain(tone)
          // nothing measured is not frozen: no lock beside "no case data"
          const locked = cell.findAllComponents(TorIcon).some((icon: VueWrapper) => (icon.props() as { name?: string }).name === 'lock')
          expect(locked, `${name}: the lock`).toBe(frozen && tone !== 'no-results')
          expect(cell.attributes('title'), `${name}: the title`).toMatch(frozen ? /^frozen at release \(.+\)$/ : /^recomputed as runs finish$/)
        }
      })
      expect(w.find('.tor-status-chip').exists(), 'no filled pill').toBe(false)
      w.unmount()
    })

    it(`the census rows, ${tier}: each case status is the dot and the word, the known mark beside it`, async () => {
      stubTier(tier)
      stubApi({
        '/milestones/mst_1/cases': {
          data: [
            { caseId: 'case_1', fullName: 'checkout pays', status: 'failed', known: true, testrunId: 'run_1', updatedAt: 1 },
            { caseId: 'case_2', fullName: 'checkout ships', status: 'passed', known: false, testrunId: 'run_1', updatedAt: 1 },
          ],
        },
        '/milestones/mst_1': { data: milestone() },
      })
      const w = mount(MilestonesTable, {
        props: { project: 'demo', milestones: [milestone()] },
        global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
      })
      await w.find('[data-testid="milestone-expand-1.4.0"]').trigger('click')
      await flushPromises()
      const census = w.find('[data-testid="milestone-census"] .census-table')
      expect(census.findAll('tbody .tor-status-label').map((l) => [l.attributes('data-status'), l.text()])).toEqual([
        ['failed', 'failed'],
        ['passed', 'passed'],
      ])
      expect(census.find('.known').text()).toBe('known')
      expect(census.find('.tor-status-chip').exists(), 'no filled pill').toBe(false)
      w.unmount()
    })
  }

  it('the Unassigned runs table: each run verdict is the dot and the word; a run without one keeps its lifecycle word', async () => {
    stubTier('wide')
    stubApi({
      '/testruns': {
        data: [
          { ...run('run_1', 'a failed run'), verdict: 'failed' },
          { ...run('run_2', 'an empty run'), verdict: 'no-results' },
          { ...run('run_3', 'a live run'), verdict: '', lifecycle: 'running' },
        ],
        page: { limit: 50, total: 3 },
      },
    })
    const w = mount(UnassignedRunsLane, {
      props: { project: 'demo' },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true, MilestoneCombobox: true } },
    })
    await flushPromises()
    const cell = (id: string) => w.find(`[data-testid="unassigned-${id}"] td:nth-child(2)`)
    expect(cell('run_1').find('.tor-status-label').attributes('data-status')).toBe('failed')
    expect(cell('run_1').text()).toBe('failed')
    expect(cell('run_2').find('.tor-status-label .tor-status-dot').classes()).toContain('no-results')
    expect(cell('run_3').find('.tor-status-label').exists()).toBe(false)
    expect(cell('run_3').text()).toBe('running')
    expect(w.find('.tor-status-chip').exists(), 'no filled pill').toBe(false)
    w.unmount()
  })
})
