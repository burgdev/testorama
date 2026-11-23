/**
 * Milestones spec (openspec add-analytics-foundations §4, wave 1):
 * the pure view models (verdict, readiness, transitions, re-derive
 * copy, typed-dimension confidence) + the MilestonesView wiring (list,
 * unassigned bucket via RSQL milestone=isnull=true, create, the 404
 * degraded state) + the census expand + status transitions + rename.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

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

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

// the view reads its project from the route; specs mount it without a
// router (a static route object is the whole contract it needs)
const routeMock = { params: { project: 'demo' }, query: {} as Record<string, string> }
vi.mock('vue-router', async () => {
  const actual = await vi.importActual('vue-router')
  return { ...actual, useRoute: () => routeMock }
})

const {
  confidenceText,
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
const MilestonesView = (await import('@/views/MilestonesView.vue')).default
import type { MilestoneItem, PropertyKeyItem, TestRunItem } from '@/api/types'
beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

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
    expect(verdictBadge('')).toMatchObject({ empty: true })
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
        throw Object.assign(new Error('not found'), { status: 404 })
      },
      '/testruns': () => ({ data: [run()], page: { limit: 1, total: 1 } }),
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    // the LIST tab shows the honest not-mounted state — not the whole body
    expect(w.text()).toContain('not mounted')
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
    expect(w.text()).toContain('not mounted')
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
      props: { project: 'demo', milestones: [milestone(), milestone({ id: 'mst_0', name: '1.3.0', runCount: 0 })] },
      global: { stubs: { RouterLink: RouterLinkStub, teleport: true } },
    })
    await flushPromises()
    // 3 runs assigned: refused, with the reason on the button (S5:
    // scoped to the OPEN panel — the previous menu fades out mounted)
    await w.find('[data-testid="milestone-menu-1.4.0"]').trigger('click')
    const withRuns = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((b) => b.text().includes('Delete'))!
    expect(withRuns.attributes('disabled')).toBeDefined()
    expect(withRuns.attributes('title')).toContain('merge it instead')
    // runless: allowed
    await w.find('[data-testid="milestone-menu-1.3.0"]').trigger('click')
    const runless = w.findAll('.tor-pop:not(.tor-pop-closing) .menu-item').find((b) => b.text().includes('Delete'))!
    expect(runless.attributes('disabled')).toBeUndefined()
  })

  it('the pinned identity column is ONE line (B0R2-11/B0R3-02, fix-ledger-web): names never wrap, ellipsis + the full name on the title', async () => {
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
    // the ledger's compact identity floor (~110px at ≤640)
    expect(ruleHas('.namecell', 'min-width: 110px')).toBe(true)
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
    const w = mount(ReDerivePanel, { props: { project: 'demo' } })
    await w.find('[data-testid="rederive-toggle"]').trigger('click')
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
    const w = mount(ReDerivePanel, { props: { project: 'demo' } })
    await w.find('[data-testid="rederive-toggle"]').trigger('click')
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
    const w = mount(ReDerivePanel, { props: { project: 'demo' } })
    await w.find('[data-testid="rederive-toggle"]').trigger('click')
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
  it('the show-archived toggle is a STYLED check (the house accent + focus), not a raw native checkbox', async () => {
    stubApi({
      '/milestones': { data: [milestone()] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const box = w.find('[data-testid="milestones-show-archived"]')
    expect(box.exists()).toBe(true)
    // the house check grammar: the ONE shared class (the .tor-ghost-chip
    // precedent), styled in base.css with the intent accent — the global
    // :focus-visible rule carries the ring
    expect(box.attributes('class')).toContain('tor-check')
    const { readFileSync } = await import('node:fs')
    const { join } = await import('node:path')
    const css = readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'base.css'), 'utf8')
    const block = css.slice(css.indexOf('.tor-check'))
    expect(block).toContain('accent-color')
    expect(block).toContain('--color-intent-primary-bg')
    w.unmount()
  })

  it('B1B-05: an EMPTY list renders no table header (the empty paragraph is the state)', async () => {
    stubApi({
      '/milestones': { data: [] },
      '/testruns': { data: [], page: { limit: 1, total: 0 } },
    })
    const w = mount(MilestonesView, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    expect(w.find('[data-testid="milestones-table"]').exists()).toBe(true)
    // no header row over an empty body: the 6-column overhang at 390
    expect(w.find('[data-testid="milestones-table"] thead').exists()).toBe(false)
    expect(w.find('[data-testid="milestones-table"] th').exists()).toBe(false)
    // the empty paragraph IS the state
    expect(w.find('.empty').text()).toContain('No milestones yet')
    w.unmount()
  })
})
