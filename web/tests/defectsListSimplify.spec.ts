/**
 * THE DEFECTS LIST SIMPLIFIED (openspec simplify-defects-list; web-ui-defects
 * "A mixed selection offers both ways out", "A refused filter shows no list
 * and no false number" and the modified requirements beside them). The pins
 * jsdom can hold, by their names in the design's "Acceptance":
 *
 *   P2/P3  no list row says "suggestion"; only a kind that does not create
 *          on confirm wears a chip; the name is the visible parts
 *   P5/P6  a mixed selection: Dismiss carries the suggestions alone, "Keep
 *          only defects" sends nothing; the focus lands on Acknowledge
 *   P7     a selection holds only what a bulk verb can act on, by any way
 *   P8-P11 a refused filter has no list and no false number, and stands
 *          until the next answer
 *   P12/13 Custom patterns leaves the list at zero; a failed read is no zero
 *   P14    a defect without failures says it once
 *
 * The layout halves (the rows' 52px, the bar's three lines, the 44px
 * floors, axe) are journey cells: journey/ds-defects-look.e2e.ts.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { nextTick, reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/client')>()),
  api: (...a: unknown[]) => apiMock(...a),
}))

const routeState = reactive({
  name: 'defects' as string,
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => routeState,
    useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import DefectView from '@/components/defects/DefectView.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import { ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { buildUnifiedRows, type RegistryChip } from '@/components/defects/registryRows'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { drainToasts } from './helpers/stableFact'

const now = Date.now()

function defect(id: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title: `login 500s ${id}`,
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 1,
    ...over,
  } as SignatureDefect
}

function suggestion(id: string, over: Partial<SignatureSuggestion> = {}): SignatureSuggestion {
  return {
    id,
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: `case-${id}`,
    resultId: `r-${id}`,
    category: 'product',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: `expected 200, got 500 at ${id}`,
    occurrences: 1,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
    ...over,
  } as SignatureSuggestion
}

const mute = (id: string): Mute => ({ id, projectId: 'p1', caseId: `case-${id}`, caseName: `Flaky ${id}`, reason: 'flaky', createdBy: 'tester', createdAt: now - 80_000 })

/** the server this spec answers with; a cell rewrites what it needs */
interface World {
  defects: SignatureDefect[]
  queue: SignatureSuggestion[]
  dismissed: SignatureSuggestion[]
  mutes: Mute[]
  patterns: object[]
  optins: object[]
}
let world: World
/** answers a read before the world does; undefined passes it on */
let intercept: (path: string, params: Record<string, string>) => Promise<unknown> | undefined

const eleven = () => Array.from({ length: 11 }, (_, i) => suggestion(`sug-${String(i).padStart(2, '0')}`))
const page = <T,>(data: T[], total = data.length) => ({ data, page: { limit: data.length, offset: 0, total } })
const refusal = () => new ApiError(400, 'bad_filter', 'Invalid value "nope" for field "status" (want one of new|known) near "nope"')
const broken = () => new ApiError(500, 'internal', 'internal error')

function answer(path: string, opts?: { method?: string; params?: Record<string, string> }): Promise<unknown> {
  const method = opts?.method ?? 'GET'
  const params = opts?.params ?? {}
  if (method !== 'GET') return Promise.resolve({ data: { applied: 1, failed: 0 } })
  const early = intercept(path, params)
  if (early) return early
  if (path.endsWith('/triage/queue')) return Promise.resolve(page(params.state === 'dismissed' ? world.dismissed : world.queue))
  if (path.endsWith('/projects/p1/defects')) {
    if (params.filter?.includes('nope')) return Promise.reject(refusal())
    if (params.filter?.includes('invalid')) return Promise.resolve(page([]))
    const closed = params.state === 'closed'
    return Promise.resolve(page(world.defects.filter((d) => ['fixed', 'verified', 'invalid'].includes(d.state) === closed)))
  }
  if (path.endsWith('/mutes')) return Promise.resolve(page(world.mutes))
  if (path.endsWith('/defects/timeline')) return Promise.resolve({ data: {} })
  if (path.endsWith('/custom-patterns')) return Promise.resolve({ data: world.patterns })
  if (path.endsWith('/custom-patterns/plugin-opt-ins')) return Promise.resolve({ data: world.optins })
  if (/\/defects\/[^/]+$/.test(path))
    return Promise.resolve({
      data: {
        defect: world.defects.find((d) => path.endsWith(`/${d.id}`)) ?? world.defects[0],
        links: [],
        occurrences: [],
        mutes: [],
        resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
      },
    })
  return Promise.resolve({ data: [], page: { total: 0 } })
}

const mounted: VueWrapper[] = []
const pinias: Pinia[] = []

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  routeState.query = {}
  routeState.name = 'defects'
  world = { defects: [defect('d1')], queue: eleven(), dismissed: [], mutes: [], patterns: [], optins: [] }
  intercept = () => undefined
  apiMock.mockReset()
  apiMock.mockImplementation(answer)
})

afterEach(() => {
  vi.useRealTimers()
  for (const w of mounted.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  for (const p of pinias.splice(0).reverse()) drainToasts(p)
  document.body.innerHTML = ''
  sessionStorage.clear()
})

function options() {
  const pinia = createPinia()
  pinias.push(pinia)
  setActivePinia(pinia)
  useAuthStore().profile = { kind: 'anonymous' } as never
  return {
    plugins: [pinia],
    components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
  }
}

async function settle() {
  await flushPromises()
  await nextTick()
  await flushPromises()
}

async function mountDefects() {
  const w = mount(DefectsView, { global: options(), attachTo: document.body })
  mounted.push(w)
  await settle()
  return w
}

/** apply a filter as the bar does, and wait past the reload's debounce */
async function typeFilter(w: VueWrapper, text: string) {
  w.findComponent(TorFilter).vm.$emit('update:filter', text)
  await nextTick()
  await new Promise((r) => setTimeout(r, 350))
  await settle()
}

const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const rowsOn = () => [...document.querySelectorAll<HTMLElement>('[data-testid="registry-list"] [role="treeitem"][data-row-id]')]
const count = () => q('bulk-count')?.textContent?.trim()
const bulkBodies = (path: string) =>
  apiMock.mock.calls
    .filter(([p, o]) => String(p).endsWith(path) && (o as { method?: string })?.method === 'POST')
    .map(([, o]) => (o as { body: { ids: string[] } }).body)

async function selectAll(w: VueWrapper) {
  await w.find('[data-testid="bulk-all"]').setValue(true)
  await nextTick()
}

async function focusRowOf(id: string) {
  document.querySelector<HTMLButtonElement>(`[data-row-id="${id}"] button.dopen`)!.focus()
  await nextTick()
}

async function key(k: string, shift = false) {
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: k, shiftKey: shift, bubbles: true, cancelable: true }))
  await nextTick()
}

// ══ P2, P3: the row ═══════════════════════════════════════════════════

describe('P2/P3: a suggestion row says "Suggested" once, in two lines', () => {
  it('no list row of the five kinds holds "suggestion"; a plain and a category row wear no chip; the id line leads; the tooltip keeps the kind; the name is the visible parts', async () => {
    world.queue = [
      suggestion('sug-plain'),
      suggestion('sug-merge', { confidence: 'medium', defectId: 'd1' }),
      suggestion('sug-verify', { kind: 'verify', defectId: 'd1' }),
      suggestion('sug-scope', { kind: 'scope', defectId: 'd1' }),
      suggestion('sug-category', { kind: 'category' } as unknown as Partial<SignatureSuggestion>),
    ]
    await mountDefects()
    const chips: Record<string, string | undefined> = {}
    for (const s of world.queue) {
      const row = document.querySelector<HTMLElement>(`[data-row-id="${s.id}"]`)!
      chips[s.id] = row.querySelector('.kind')?.textContent ?? undefined
      expect(row.textContent!.toLowerCase(), `${s.id}: the word is gone`).not.toContain('suggestion at')
      expect(row.textContent!.replace(s.sampleMessage!, '').toLowerCase(), `${s.id}: the word is gone`).not.toContain('suggestion')
      const lines = [...row.querySelectorAll(':scope > .tor-list-row-line')]
      expect(lines, `${s.id}: two lines`).toHaveLength(2)
      expect(lines[0]!.querySelector('.idc'), 'the id on the first').not.toBeNull()
      expect(lines[0]!.querySelector('.facts'), 'the facts beside it').not.toBeNull()
      expect(lines[1]!.querySelector('.dname'), 'the title under them').not.toBeNull()
      const named = row
        .getAttribute('aria-labelledby')!
        .split(' ')
        .map((id) => document.getElementById(id))
      expect(named.every((el) => el && row.contains(el)), `${s.id}: every part of the name is on the row`).toBe(true)
      expect(named.map((el) => el!.className.split(' ')[0]), `${s.id}: the parts in order`).toEqual(
        ['idc', ...(chips[s.id] ? ['kind'] : []), 'facts', 'dname'],
      )
    }
    expect(chips).toEqual({
      'sug-plain': undefined,
      'sug-merge': 'merge candidate',
      'sug-verify': 'verify',
      'sug-scope': 'scope',
      'sug-category': undefined,
    })
    const tip = (id: string) => document.querySelector(`[data-row-id="${id}"] .dopen`)!.getAttribute('title')
    expect(tip('sug-plain')).toContain('fingerprint suggestion')
    expect(tip('sug-category')).toContain('category suggestion')
    expect(tip('sug-verify')).toContain('verify suggestion')
  })
})

// ══ P4 to P6: the mixed selection ═════════════════════════════════════

describe('P4 to P6: a mixed selection offers both ways out', () => {
  it('the bar: the total with Clear, then a group per kind with its count; the verbs are named with the number; no defect verb', async () => {
    const w = await mountDefects()
    await selectAll(w)
    expect(count()).toBe('12 selected')
    const bar = q('bulk-bar')!
    expect(bar.textContent).not.toContain('mix')
    const suggestions = q('bulk-group-suggestions')!
    const defects = q('bulk-group-defects')!
    expect(suggestions.querySelector('span')!.textContent).toBe('11 suggestions')
    expect([...suggestions.querySelectorAll('button')].map((b) => [b.textContent!.trim(), b.getAttribute('aria-label')])).toEqual([
      ['Confirm', 'Confirm 11 suggestions'],
      ['Dismiss', 'Dismiss 11 suggestions'],
    ])
    expect(defects.querySelector('span')!.textContent).toBe('1 defect')
    expect([...defects.querySelectorAll('button')].map((b) => b.textContent!.trim())).toEqual(['Keep only defects'])
    for (const id of ['bulk-known', 'bulk-fixed', 'bulk-verified', 'bulk-invalid', 'bulk-category', 'bulk-mute', 'bulk-merge', 'queue-bulk-merge'])
      expect(q(id), id).toBeNull()
  })

  it('P5: Dismiss on 11 and 1: the strip says 11, one request holds the 11 ids, the defect stays selected, the focus lands on Acknowledge', async () => {
    const w = await mountDefects()
    await selectAll(w)
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    q('queue-bulk-dismiss')!.click()
    await nextTick()
    expect(q('queue-bulk-strip')!.textContent).toContain('Dismiss 11 suggestions.')
    q('queue-bulk-confirm-verb')!.click()
    await nextTick()
    await nextTick()
    expect(count()).toBe('1 selected')
    expect(document.activeElement, 'Acknowledge holds the focus').toBe(q('bulk-known'))
    await vi.advanceTimersByTimeAsync(7_000)
    expect(bulkBodies('/triage/queue/bulk')).toEqual([{ ids: expect.arrayContaining(eleven().map((s) => s.id)), action: 'dismiss' }])
    expect(bulkBodies('/triage/queue/bulk')[0]!.ids).toHaveLength(11)
  })

  it('P5: under ten the request is held with no strip, and the focus lands the same', async () => {
    world.queue = eleven().slice(0, 3)
    const w = await mountDefects()
    await selectAll(w)
    q('queue-bulk-confirm')!.click()
    await nextTick()
    await nextTick()
    expect(q('queue-bulk-strip')).toBeNull()
    expect(count()).toBe('1 selected')
    expect(document.activeElement).toBe(q('bulk-known'))
  })

  it('P6: "Keep only defects" sends nothing; the bar reads 1 with Acknowledge focused and the suggestions\' boxes clear', async () => {
    const w = await mountDefects()
    await selectAll(w)
    const before = apiMock.mock.calls.length
    // a queue verb is held before it is sent: the wait is run out
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    q('bulk-keep-defects')!.click()
    await nextTick()
    await nextTick()
    expect(count()).toBe('1 selected')
    expect(document.activeElement).toBe(q('bulk-known'))
    expect(document.querySelectorAll('[data-suggestion] input:checked')).toHaveLength(0)
    await vi.advanceTimersByTimeAsync(7_000)
    expect(apiMock.mock.calls.length, 'no request').toBe(before)
  })

  it('a defect strip that was open closes when the selection turns mixed', async () => {
    world.defects = Array.from({ length: 10 }, (_, i) => defect(`d${i}`))
    await mountDefects()
    for (const d of world.defects) document.querySelector<HTMLInputElement>(`[data-row-id="${d.id}"] input`)!.click()
    await nextTick()
    q('bulk-known')!.click()
    await nextTick()
    expect(q('bulk-t2-strip')).not.toBeNull()
    document.querySelector<HTMLInputElement>('[data-row-id="sug-00"] input')!.click()
    await nextTick()
    await nextTick()
    expect(q('bulk-t2-strip')).toBeNull()
  })
})

// ══ P7: what a selection holds ═══════════════════════════════════════

describe('P7: a selection holds only what a bulk verb can act on', () => {
  beforeEach(() => {
    world.dismissed = [suggestion('sug-gone', { state: 'dismissed' })]
    world.mutes = [mute('mu1'), mute('mu2')]
  })

  it('select all over 1 defect, 11 suggestions, 1 dismissed and 2 mutes reads 12, checked; neither other row offers a box', async () => {
    const w = await mountDefects()
    expect(rowsOn()).toHaveLength(15)
    await selectAll(w)
    expect(count()).toBe('12 selected')
    expect(q('bulk-group-suggestions')!.querySelector('span')!.textContent).toBe('11 suggestions')
    expect(q('bulk-group-defects')!.querySelector('span')!.textContent).toBe('1 defect')
    expect((q('bulk-all') as HTMLInputElement).checked).toBe(true)
    for (const id of ['sug-gone', 'mu1', 'mu2']) expect(document.querySelector(`[data-row-id="${id}"] input`), id).toBeNull()
  })

  it('`x` on the dismissed row selects nothing; Shift+`x` across it leaves it out', async () => {
    await mountDefects()
    await focusRowOf('sug-gone')
    await key('x')
    expect(q('bulk-bar')).toBeNull()
    const ids = rowsOn().map((r) => r.dataset.rowId!)
    await focusRowOf(ids[0]!)
    await key('x')
    await focusRowOf(ids[ids.length - 1]!)
    await key('X', true)
    expect(count()).toBe('12 selected')
  })

  it('a suggestion somebody else dismisses leaves the selection', async () => {
    await mountDefects()
    document.querySelector<HTMLInputElement>('[data-row-id="sug-00"] input')!.click()
    document.querySelector<HTMLInputElement>('[data-row-id="sug-01"] input')!.click()
    await nextTick()
    expect(count()).toBe('2 selected')
    world.dismissed = [...world.dismissed, { ...world.queue[0]!, state: 'dismissed' }]
    world.queue = world.queue.slice(1)
    q('registry-refresh')!.click()
    await settle()
    expect(count()).toBe('1 selected')
  })

  it('a category over defects and mutes carries the defects\' ids alone', async () => {
    world.queue = []
    world.dismissed = []
    const w = await mountDefects()
    await selectAll(w)
    q('bulk-category')!.click()
    await nextTick()
    q('bulk-cat-env')!.click()
    await settle()
    expect(bulkBodies('/defects/bulk').map((b) => b.ids)).toEqual([['d1']])
  })

  it('only mutes shown: "All shown" is disabled', async () => {
    world.defects = []
    world.queue = []
    world.dismissed = []
    await mountDefects()
    expect(rowsOn()).toHaveLength(2)
    expect((q('bulk-all') as HTMLInputElement).disabled).toBe(true)
  })
})

// ══ P8 to P11: a refused filter ═════════════════════════════════════

const NO_LIST = 'No list for this filter'
const empty = () => q('defect-lane-empty')?.textContent?.replace(/\s+/g, ' ').trim() ?? ''

function expectNoList() {
  expect(empty()).toContain(NO_LIST)
  expect(empty()).toContain('It returns when the filter can be read.')
  expect(document.body.textContent).not.toContain('No defects match this filter')
  expect(document.body.textContent).not.toContain('No defects yet')
  expect(q('registry-clear-filters')).toBeNull()
  expect(rowsOn()).toHaveLength(0)
  expect(q('bulk-bar')).toBeNull()
  expect(q('bulk-all')).toBeNull()
}

describe('P8 to P11: a refused filter shows no list and no false number', () => {
  it('P8: in the address: R4\'s words; 12, 1 and 11 in the head, the chips and the Overview, with no oldest open, plot or latest list', async () => {
    routeState.query = { filter: 'status==nope' }
    await mountDefects()
    expectNoList()
    expect(q('filter-error')).not.toBeNull()
    expect(q('tor-pane-header-count')!.textContent).toContain('12 defects')
    expect(q('status-total')!.textContent).toContain('12')
    expect(q('status-open')!.textContent).toContain('1')
    expect(q('status-queue')!.textContent).toContain('11')
    expect(q('ov-open')!.textContent).toContain('1')
    expect(q('ov-queue')!.textContent).toContain('11')
    expect(q('ov-oldest')).toBeNull()
    expect(document.querySelector('.ov-latest')).toBeNull()
    expect(document.querySelector('.ov-plot')).toBeNull()
    expect(document.body.textContent).not.toContain('No open defects')
  })

  it('P9: typed over the list with a row selected: nothing that reads the rows stays, no key reaches one, an open detail stays with no pager number', async () => {
    routeState.query = { group_by: 'status' }
    const w = await mountDefects()
    expect(q('tor-pane-header-count')!.textContent).toContain('group')
    document.querySelector<HTMLInputElement>('[data-row-id="d1"] input')!.click()
    document.querySelector<HTMLButtonElement>('[data-row-id="d1"] button.dopen')!.click()
    await settle()
    expect(q('defect-pager-pos')!.textContent!.trim()).toContain('/')
    await typeFilter(w, 'status==nope')
    expectNoList()
    expect(q('tor-pane-header-count')!.textContent).not.toContain('group')
    expect(q('registry-page-note')).toBeNull()
    await key('j')
    await key('x')
    expect(q('bulk-bar')).toBeNull()
    expect(q('defect-pager-pos'), 'the open detail stays').not.toBeNull()
    expect(q('defect-pager-pos')!.textContent!.trim()).toBe('')
    // the rows are none, not hidden: what `x` had picked would stand
    // selected once the list is back
    await typeFilter(w, '')
    expect(rowsOn()).toHaveLength(12)
    expect(count()).toBeUndefined()
  })

  it('P9: no key reaches an old row while Clear filter\'s read is out: `x` selects nothing, `c` sends nothing', async () => {
    const w = await mountDefects()
    await typeFilter(w, 'status==nope')
    expectNoList()
    // the filter is gone and the refusal still stands: the suggestions the
    // page holds would be rows again, were they only hidden
    let release: () => void = () => {}
    const gate = new Promise<void>((r) => (release = r))
    intercept = (path, params) =>
      path.endsWith('/projects/p1/defects') && String(params.limit) === '30'
        ? gate.then(() => {
            intercept = () => undefined
            return answer(path, { params })
          })
        : undefined
    await typeFilter(w, '')
    expectNoList()
    const before = apiMock.mock.calls.length
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    await key('x')
    await key('c')
    await vi.advanceTimersByTimeAsync(7_000)
    expect(apiMock.mock.calls.length, 'nothing asked, nothing sent').toBe(before)
    release()
    await settle()
    expect(rowsOn()).toHaveLength(12)
    expect(count(), 'nothing was picked unseen').toBeUndefined()
  })

  it('P9: the refusal stands until the next read has answered: a second refused text, then Clear filter', async () => {
    const w = await mountDefects()
    document.querySelector<HTMLInputElement>('[data-row-id="d1"] input')!.click()
    await typeFilter(w, 'status==nope')
    expectNoList()
    let release: () => void = () => {}
    const held = () => {
      const gate = new Promise<void>((r) => (release = r))
      intercept = (path, params) =>
        path.endsWith('/projects/p1/defects') && params.limit !== undefined && String(params.limit) === '30'
          ? gate.then(() => {
              intercept = () => undefined
              return answer(path, { params })
            })
          : undefined
    }
    held()
    await typeFilter(w, 'status==alsonope')
    expectNoList()
    release()
    await settle()
    expectNoList()
    held()
    await typeFilter(w, '')
    expectNoList()
    release()
    await settle()
    expect(rowsOn()).toHaveLength(12)
    expect(count(), 'the selection emptied at the refusal').toBeUndefined()
  })

  it('P9: the refused read is an input change to the next: the rows paint at once over a walk', async () => {
    const w = await mountDefects()
    await typeFilter(w, 'status==nope')
    await typeFilter(w, '')
    expect(rowsOn()).toHaveLength(12)
  })

  it('P10: the lane itself decides on filterError, whatever rows its host kept (the report\'s Defects tab)', async () => {
    const rows = buildUnifiedRows([defect('d1')], [suggestion('sug-00')], [])
    const w = mount(RegistryLane, {
      props: {
        project: 'p1',
        rows,
        chips: new Set<RegistryChip>(),
        chipCounts: { open: 1, closed: 0, queue: 1, dismissed: 0, muted: 0 },
        totalCount: 2,
        pageTotals: { open: 9, closed: 0, queue: 1, muted: 0, shownOpen: 1, shownClosed: 0, shownQueue: 1, shownMuted: 0 },
        search: '',
        filter: 'status==nope',
        filterError: 'Invalid value',
        cat: '',
        override: false,
        sortKey: 'updated',
        sortDir: 'desc',
        selectedIds: new Set(['d1']),
        selectedRowId: '',
        cursorId: '',
        acting: '',
        allShownSelected: false,
        bulkMuteCases: null,
        bulkMuteLoading: false,
        view: 'list',
        groupBy: 'status',
        timelines: {},
      },
      global: options(),
      attachTo: document.body,
    })
    mounted.push(w)
    await settle()
    expectNoList()
    expect(q('registry-page-note')).toBeNull()
    expect(q('tor-pane-header-count')?.textContent ?? '').not.toContain('group')
  })

  it('P11: a filter that is read and matches nothing reads as before', async () => {
    world.queue = []
    const w = await mountDefects()
    await typeFilter(w, 'status==invalid')
    expect(empty()).toContain('No defects match this filter')
    expect(empty()).not.toContain(NO_LIST)
    expect(q('registry-clear-filters')).not.toBeNull()
  })

  it('P11: a 500 on a count read under a refusal is the page\'s error', async () => {
    routeState.query = { filter: 'status==nope' }
    intercept = (path, params) =>
      path.endsWith('/projects/p1/defects') && String(params.limit) === '1' ? Promise.reject(broken()) : undefined
    await mountDefects()
    expect(document.body.textContent).toContain('Defects unavailable')
    expect(document.body.textContent).not.toContain(NO_LIST)
  })
})

// ══ P12, P13: Custom patterns ════════════════════════════════════════

const pattern = (over: object = {}) => ({
  id: 'pat_1', projectId: 'p1', scope: 'project', standalone: true, defectId: 'd1', mode: 'all', autoMerge: false,
  messageRe: 'boom', traceRe: '', priority: 0, active: true, matchCount: 1, createdBy: 'me', createdAt: now, updatedAt: now,
  origin: 'human', lifecycle: 'authored', ...over,
})

describe('P12/P13: Custom patterns leaves the list at zero', () => {
  it('P12: at zero no section; the menu holds it, opens it with the focus on the toggle, and closing it lands on the menu', async () => {
    await mountDefects()
    expect(q('custom-patterns-section')).toBeNull()
    q('registry-menu')!.click()
    await settle()
    q('registry-patterns')!.click()
    await settle()
    await settle()
    const toggle = q('custom-patterns-toggle')!
    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    expect(document.activeElement).toBe(toggle)
    expect(q('custom-patterns-new')).not.toBeNull()
    q('registry-menu')!.click()
    await settle()
    expect(q('registry-patterns'), 'no item while the section renders').toBeNull()
    q('registry-menu')!.click()
    await settle()
    toggle.click()
    await settle()
    expect(q('custom-patterns-section')).toBeNull()
    expect(document.activeElement).toBe(q('registry-menu'))
  })

  it.each([
    ['one pattern', () => (world.patterns = [pattern()])],
    ['one proposal', () => (world.patterns = [pattern({ lifecycle: 'proposed', origin: 'plugin', proposedBy: 'rules.demo', ruleKey: 'k' })])],
    ['one switch', () => (world.optins = [{ pluginId: 'rules.demo', autoMerge: false, waiting: 0, merged: 0 }])],
  ])('P12: %s: the section, no item', async (_name, seed) => {
    seed()
    await mountDefects()
    expect(q('custom-patterns-section')).not.toBeNull()
    q('registry-menu')!.click()
    await settle()
    expect(q('registry-patterns')).toBeNull()
  })

  it('P12: the patterns\' read is sent before the page\'s rows have answered, and once', async () => {
    let release: () => void = () => {}
    const gate = new Promise<void>((r) => (release = r))
    intercept = (path, params) =>
      path.endsWith('/projects/p1/defects') && String(params.limit) === '30'
        ? gate.then(() => {
            intercept = () => undefined
            return answer(path, { params })
          })
        : undefined
    const reads = () => apiMock.mock.calls.filter(([p]) => String(p).endsWith('/custom-patterns')).length
    await mountDefects()
    expect(rowsOn(), 'the rows have not answered').toHaveLength(0)
    expect(reads()).toBe(1)
    release()
    await settle()
    expect(rowsOn().length).toBeGreaterThan(0)
    expect(reads()).toBe(1)
  })

  it('P13: a failed patterns read renders the section, names the failure and counts nothing', async () => {
    intercept = (path) => (path.endsWith('/custom-patterns') ? Promise.reject(broken()) : undefined)
    await mountDefects()
    const section = q('custom-patterns-section')!
    expect(section.textContent).toContain('could not be loaded')
    expect(section.textContent).not.toContain('0 patterns')
    q('custom-patterns-toggle')!.click()
    await settle()
    expect(section.textContent).toContain('Custom patterns unavailable')
    expect(section.textContent).not.toContain('0 patterns')
    expect([...section.querySelectorAll('button')].some((b) => b.textContent!.trim() === 'Retry')).toBe(true)
  })
})

// ══ P14: a defect without failures ═══════════════════════════════════

const END = { resultId: 'r1', testrunId: 'run-1', caseName: 'login', createdAt: now - 50_000 }
const TICK = { testrunId: 'run-1', runTitle: 'nightly', branch: 'main', at: now - 10_000, occurrences: 0, evidence: true }
const gated = () => {
  let release: (v: unknown) => void = () => {}
  const promise = new Promise((r) => (release = r))
  return { promise, release }
}

async function mountDetail() {
  const w = mount(DefectView, {
    props: { project: 'p1', defectId: 'd1', rows: [defect('d1')], full: false, pagerText: '1 / 1', pagerIndex: 0, rowCount: 1 },
    global: options(),
    attachTo: document.body,
  })
  mounted.push(w)
  await settle()
  return w
}

/** the detail's two occurrence reads and its run timeline */
function reads(timeline: () => Promise<unknown> | undefined, ends: (order: string) => Promise<unknown> | undefined = () => undefined) {
  intercept = (path, params) => {
    if (path.endsWith('/defects/d1/timeline')) return timeline() ?? Promise.resolve({ data: [] })
    if (path.endsWith('/defects/d1/occurrences')) return ends(params.order!) ?? Promise.resolve({ data: [] })
    return undefined
  }
}

const titles = () => [...document.querySelectorAll('.tor-section-title')].map((e) => e.textContent!.trim())
function expectOneLine() {
  expect(q('overview-failures')!.textContent).toContain('No failures kept for this defect yet.')
  expect(q('overview-latest-failure')).toBeNull()
  expect(q('overview-timeline')).toBeNull()
  expect(q('overview-provenance')).toBeNull()
  const overview = q('detail-tab-panel-overview')!.textContent!
  expect(overview).not.toContain('No retained')
  expect(overview).not.toContain('No recent runs')
}
function expectThree() {
  expect(q('overview-failures')).toBeNull()
  expect(q('overview-latest-failure')).not.toBeNull()
  expect(q('overview-timeline')).not.toBeNull()
  expect(q('overview-provenance')).not.toBeNull()
}

describe('P14: a defect without failures says it once', () => {
  it('all three reads answered with none: one section', async () => {
    reads(() => undefined)
    await mountDetail()
    expectOneLine()
    expect(titles()).toContain('Failures')
  })

  it('one run in the timeline keeps the three', async () => {
    reads(() => Promise.resolve({ data: [TICK] }))
    await mountDetail()
    expectThree()
  })

  it.each(['asc', 'desc'])('an occurrence at the %s end alone keeps the three', async (holding) => {
    reads(() => undefined, (order) => (order === holding ? Promise.resolve({ data: [END] }) : undefined))
    await mountDetail()
    expectThree()
  })

  it.each(['asc', 'desc'])('a failed %s occurrence read keeps the three', async (failing) => {
    reads(() => undefined, (order) => (order === failing ? Promise.reject(broken()) : undefined))
    await mountDetail()
    expectThree()
  })

  it('a failed timeline read is no empty one: the three stand', async () => {
    reads(() => Promise.reject(broken()))
    await mountDetail()
    expectThree()
  })

  it('a first timeline read held back keeps the three', async () => {
    const gate = gated()
    reads(() => gate.promise)
    await mountDetail()
    expectThree()
    gate.release({ data: [] })
    await settle()
    expectOneLine()
  })

  it('a first occurrence read held back keeps the three', async () => {
    const gate = gated()
    reads(() => undefined, (order) => (order === 'desc' ? gate.promise : undefined))
    await mountDetail()
    expectThree()
    gate.release({ data: [] })
    await settle()
    expectOneLine()
  })

  it('a later timeline read of the same defect, held back, leaves the one line', async () => {
    reads(() => undefined)
    const w = await mountDetail()
    expectOneLine()
    const gate = gated()
    reads(() => gate.promise)
    const before = apiMock.mock.calls.filter(([p]) => String(p).endsWith('/defects/d1/timeline')).length
    w.findComponent({ name: 'OverviewTab' }).vm.$emit('policy-saved')
    await settle()
    expect(apiMock.mock.calls.filter(([p]) => String(p).endsWith('/defects/d1/timeline')).length).toBe(before + 1)
    expectOneLine()
    gate.release({ data: [] })
    await settle()
    expectOneLine()
  })
})

// ══ the code review's two cells ══════════════════════════════════════

describe('P7/P12: the table\'s head box and the full-width load', () => {
  it('P7: in the table, with only mutes shown, "All shown" is disabled', async () => {
    world = { ...world, defects: [], queue: [], mutes: [mute('m1'), mute('m2')] }
    const w = await mountDefects()
    w.findComponent(RegistryLane).vm.$emit('view', 'table')
    await settle()
    expect(q('registry-table')!.querySelector<HTMLInputElement>('[data-testid="bulk-all"]')!.disabled).toBe(true)
  })

  it('P12: opened in full width, a pattern made before the list mounts is read when it does', async () => {
    routeState.name = 'defect-detail'
    routeState.params = { project: 'p1', defectId: 'd1' }
    routeState.query = { full: '1' }
    await mountDefects()
    expect(q('registry-list'), 'no lane in full width').toBeNull()
    world.patterns = [pattern()]
    routeState.query = {}
    await settle()
    await settle()
    expect(q('custom-patterns-section')).not.toBeNull()
    routeState.params = { project: 'p1' }
  })
})

// ══ the UI review's D1 ═══════════════════════════════════════════════

describe('P8: Select under a refused filter', () => {
  const tiers = [
    ['below 1024', '(max-width: 640px)'],
    ['on touch', '(pointer: coarse)'],
  ] as const
  it.each(tiers)('%s the verb is disabled and takes no pressed state; after Clear filter it is enabled and shows the bar', async (_, query) => {
    const original = window.matchMedia
    window.matchMedia = ((asked: string) => ({
      matches: asked === query,
      media: asked,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    })) as unknown as typeof window.matchMedia
    try {
      const w = await mountDefects()
      await typeFilter(w, 'status==nope')
      const verb = q('registry-select') as HTMLButtonElement
      expect(verb.disabled).toBe(true)
      verb.click()
      await settle()
      expect(verb.getAttribute('aria-pressed')).toBe('false')
      // what the line's Clear filter emits
      await typeFilter(w, '')
      expect(verb.disabled).toBe(false)
      expect(q('bulk-bar'), 'the refused press picked nothing up').toBeNull()
      verb.click()
      await settle()
      expect(verb.getAttribute('aria-pressed')).toBe('true')
      expect(q('bulk-bar')).not.toBeNull()
    } finally {
      window.matchMedia = original
    }
  })
})
