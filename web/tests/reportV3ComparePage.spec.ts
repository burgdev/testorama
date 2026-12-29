/**
 * report-v3 C4 spec (openspec add-report-v3, task 5.C4;
 * add-compare-structure S1): the compare PAGE —
 * /projects/:p/testruns/:run/compare over C3's pairing API.
 *
 *   the header    both selectors ARE the item-6 RunSwitcher (role=base
 *                 with the C3 hint: the DEFAULT-resolved base carries
 *                 the compare-base mark; an explicit base carries
 *                 none), the swap, and THE filter row — the delta
 *                 strip (S1: Changed = the four transitions' union,
 *                 pressed by default; each class a chip; All the
 *                 reset — the old list tabs merged into the strip)
 *   the list      groups in the UI grouping law's order with
 *                 Unchanged collapsed, two-status rows (TreeItemIcon
 *                 pair) + name (the opportunistic latest-attempts
 *                 join) + full-ID subtitle + duration delta, the
 *                 cursor walk (pinned base)
 *   the diff pane per selected pair: both sides' docs fetched (base
 *                 rid from the BASE run), identical sections collapse
 *                 to one line, attachments compose the shared
 *                 AttachmentsSection, arrows step the list, #caseId
 *                 is the selection semantic (the #stableKey alias
 *                 resolves too — deep links survive)
 *   recovery      no-eligible-base guidance (the base switcher stays),
 *                 swap re-routes, the honest error/retry path, the
 *                 stale-link miss with its show-all-pairs way back
 *
 * Plus the pure comparePage helpers (transition order, filter counts,
 * signed durations, the name index, the step-name normalization).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob(['base line one\nbase line two\n'])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {
    status: number
    code: string
    guidance?: string
    constructor(status: number, code: string, message: string, guidance?: string) {
      super(message)
      this.status = status
      this.code = code
      this.guidance = guidance
    }
  },
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { CompareEnvelope, ComparePairW } from '@/components/report/compare/comparePage'
import {
  buildNameIndex,
  durationDeltaText,
  filterClasses,
  filterCount,
  nameDiffSegments,
  normalizeStepName,
  pairKey,
  signedDuration,
  volatileNameMatch,
} from '@/components/report/compare/comparePage'
import type { ResultDetail, ResultItem, TestRunDetail } from '@/api/types'
const { ApiError } = await import('@/api/client')
const apiMock = vi.mocked((await import('@/api/client')).api)
const apiBlobMock = vi.mocked((await import('@/api/client')).apiBlob)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const { default: View } = await import('@/views/TestRunCompareView.vue')

const PROJECT = 'demo'
const CUR = 'r-cur'
const BASE = 'r-prev'
const now = Date.now()

// --- fixtures -------------------------------------------------------------------

const mkRun = (id: string, title: string): TestRunDetail => ({
  id,
  projectId: PROJECT,
  lifecycle: 'finished',
  verdict: 'passed',
  title,
  externalRef: 'nightly',
  createdAt: now - 60_000,
  startedAt: now - 60_000,
  resultSeq: 9,
  counters: { passed: 5, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 7, flaky: 0 },
  properties: { branch: 'main' },
})

const side = (rid: string, status: string, duration: number) => ({ rid, status, duration })
const pair = (
  caseId: string,
  transition: ComparePairW['transition'],
  base: ReturnType<typeof side> | undefined,
  current: ReturnType<typeof side> | undefined,
): ComparePairW => ({
  caseId,
  stableKey: `sk-${caseId}`,
  base,
  current,
  transition,
  changed: transition !== 'unchanged',
})

/** the eight-pair fixture: every transition class, ranks in law order */
const PAGE1: ComparePairW[] = [
  pair('case-nf', 'newly-failing', side('b-nf', 'passed', 400), side('c-nf', 'failed', 900)),
  pair('case-fx', 'fixed', side('b-fx', 'failed', 1200), side('c-fx', 'passed', 300)),
  pair('case-sf', 'still-failing', side('b-sf', 'failed', 700), side('c-sf', 'broken', 710)),
  pair('case-cc', 'content-changed', side('b-cc', 'passed', 500), side('c-cc', 'passed', 520)),
  pair('case-add', 'added', undefined, side('c-add', 'passed', 100)),
  pair('case-rem', 'removed', side('b-rem', 'skipped', 80), undefined),
  pair('case-uc1', 'unchanged', side('b-uc1', 'passed', 250), side('c-uc1', 'passed', 250)),
  pair('case-uc2', 'unchanged', side('b-uc2', 'failed', 640), side('c-uc2', 'failed', 640)),
]
const DELTA = { newlyFailing: 1, fixed: 1, stillFailing: 1, contentChanged: 1, unchanged: 2, added: 1, removed: 1 }

const envelope = (over: Partial<CompareEnvelope> = {}): CompareEnvelope => ({
  data: PAGE1,
  page: { limit: 200, total: 8 },
  links: { next: '' },
  delta: DELTA,
  base: { id: BASE, resolved: 'default', policy: 'branch' },
  current: { id: CUR },
  ...over,
})

/** the name join: final attempts per run (the CURRENT side wins) */
const nameRow = (id: string, caseId: string, name: string, fullName: string): ResultItem => ({
  id,
  caseId,
  stableKey: `sk-${caseId}`,
  status: 'passed',
  duration: 10,
  startMs: 1,
  stopMs: 11,
  retryOf: '',
  isLatest: true,
  flaky: false,
  flakyHint: false,
  seq: 1,
  createdAt: 1,
  name,
  fullName,
})

const CUR_NAMES = PAGE1.filter((p) => p.current).map((p) => nameRow(p.current!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))
const BASE_NAMES = PAGE1.filter((p) => p.base).map((p) => nameRow(p.base!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))

const emptyDoc = (over: Partial<ResultDetail> = {}): ResultDetail => ({
  id: 'x',
  name: '',
  fullName: '',
  status: 'unknown',
  start: 0,
  stop: 0,
  duration: 0,
  labels: [],
  groupedLabels: {},
  steps: [],
  error: {},
  history: [],
  retries: [],
  breadcrumbs: [],
  attachments: [],
  ...over,
})

const docOf = (rid: string): ResultDetail => {
  // names follow the PAIR the rid belongs to (the pane titles the case, not the attempt)
  const owner = PAGE1.find((p) => p.base?.rid === rid || p.current?.rid === rid)
  const caseName = owner ? `test ${owner.caseId}` : `test ${rid}`
  const caseFull = owner ? `demo#${owner.caseId}` : `demo#${rid}`
  if (rid === 'b-cc') {
    return emptyDoc({
      id: rid,
      name: caseName,
      fullName: caseFull,
      status: 'passed',
      labels: [
        { name: 'env', value: 'staging' },
        { name: 'severity', value: 'critical' },
      ],
      parameters: [{ name: 'browser', value: 'chromium' }],
      steps: [{ name: 'open the page', status: 'passed' }],
      attachments: [
        { link: { id: 'hash-log-1', name: 'log.txt', contentType: 'text/plain', contentLength: 32 } },
        { link: { id: 'hash-img-1', name: 'shot.png', contentType: 'image/png', contentLength: 64 } },
      ],
    })
  }
  if (rid === 'c-cc') {
    return emptyDoc({
      id: rid,
      name: caseName,
      fullName: caseFull,
      status: 'passed',
      labels: [
        { name: 'env', value: 'staging' },
        { name: 'severity', value: 'blocker' },
      ],
      parameters: [{ name: 'browser', value: 'firefox' }],
      steps: [{ name: 'open the page', status: 'passed' }, { name: 'click submit', status: 'passed' }],
      attachments: [
        { link: { id: 'hash-log-1', name: 'log.txt', contentType: 'text/plain', contentLength: 32 } },
        { link: { id: 'hash-img-2', name: 'shot.png', contentType: 'image/png', contentLength: 64 } },
      ],
    })
  }
  // the unchanged pair: identical content on both sides
  if (rid === 'b-uc1' || rid === 'c-uc1') {
    return emptyDoc({
      id: rid,
      name: caseName,
      fullName: caseFull,
      status: 'passed',
      labels: [{ name: 'env', value: 'staging' }],
      steps: [{ name: 'step one', status: 'passed' }],
      attachments: [{ link: { id: 'hash-same', name: 'log.txt', contentType: 'text/plain', contentLength: 8 } }],
    })
  }
  if (rid === 'c-add') {
    return emptyDoc({
      id: rid,
      name: caseName,
      fullName: caseFull,
      status: 'passed',
      labels: [{ name: 'env', value: 'staging' }],
      steps: [{ name: 'the only side', status: 'passed' }],
      attachments: [{ link: { id: 'hash-add', name: 'log.txt', contentType: 'text/plain', contentLength: 8 } }],
    })
  }
  return emptyDoc({ id: rid, name: caseName, fullName: caseFull })
}

// --- the api mock -----------------------------------------------------------------

let behavior: {
  /** the pairing a cell states (rows + delta); undefined = the fixture */
  pairing?: Pick<CompareEnvelope, 'data' | 'delta'>
  /** the compare read never answers */
  hold?: boolean
  envelope?: CompareEnvelope
  page2?: ComparePairW[]
  failCompare?: false | { code: string; status: number; guidance?: string }
} = {}

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/compare')) {
      if (behavior.failCompare) {
        throw new ApiError(behavior.failCompare.status, behavior.failCompare.code, 'mock failure', behavior.failCompare.guidance)
      }
      if (behavior.hold) return new Promise(() => {})
      if (behavior.pairing) {
        const stated = behavior.pairing
        return envelope({ ...stated, page: { limit: 200, total: stated.data.length }, base: { id: eff.searchParams.get('base') || BASE, resolved: 'default', policy: 'branch' } })
      }
      const cursor = eff.searchParams.get('cursor') ?? ''
      const explicit = eff.searchParams.get('base') ?? ''
      const baseBlock = explicit ? { id: explicit, resolved: 'explicit' } : { id: BASE, resolved: 'default', policy: 'branch' }
      const page2 = behavior.page2
      if (cursor && page2) {
        return envelope({ data: page2, page: { limit: 200, total: 8 + page2.length }, links: { next: '' }, base: baseBlock })
      }
      if (cursor) return envelope({ data: [], links: { next: '' }, base: baseBlock })
      const next = page2 ? `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c1&base=${BASE}` : ''
      return envelope({ links: { next }, base: baseBlock })
    }
    if (u.includes('/document')) {
      const did = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      return docOf(did)
    }
    if (u.includes('/results')) {
      // the name join (latest==true): serve per-run final attempts
      const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? CUR
      const data = rid === BASE ? BASE_NAMES : CUR_NAMES
      return { data, page: { limit: 500, total: data.length } }
    }
    // the RUN LIST (the switchers' source): the current + base rows
    if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) {
      return {
        data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')],
        page: { total: 2 },
        links: {},
      }
    }
    const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? ''
    if (rid) return { data: rid === BASE ? mkRun(BASE, 'Nightly #141') : mkRun(CUR, 'Nightly #142') }
    return { data: {} }
  })
  apiBlobMock.mockReset()
  apiBlobMock.mockImplementation(async () => new Blob(['line one\nline two\n']))
}

const compareCalls = () =>
  apiMock.mock.calls.filter(([u]) => String(u).includes('/compare')) as unknown as [
    string | URL,
    { params?: Record<string, string | number | (string | number)[] | undefined> | undefined } | undefined,
  ][]

async function mountView(path = `/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

const groupLabels = (w: VueWrapper) =>
  w.findAll('[data-testid^="cmp-group-"]').map((g: DOMWrapper<Element>) => ({
    key: (g.attributes('data-testid') ?? '').replace('cmp-group-', ''),
    expanded: g.attributes('aria-expanded') === 'true',
    text: g.text(),
  }))

beforeEach(() => {
  setActivePinia(createPinia())
  behavior = {}
  mockApi()
  try {
    sessionStorage.clear()
    localStorage.removeItem('tor.compare-split')
  } catch {
    /* storage unavailable */
  }
})
afterEach(() => {
  document.body.innerHTML = ''
  window.location.hash = ''
})

// --- the pure helpers --------------------------------------------------------------

describe('comparePage helpers', () => {
  it('the transition order is the grouping law (signal first, unchanged last)', () => {
    expect(filterClasses('changed')).toEqual(['newly-failing', 'fixed', 'still-failing', 'content-changed'])
    expect(filterClasses('all')[6]).toBe('unchanged')
    expect(filterClasses('fixed')).toEqual(['fixed'])
    expect(filterCount('changed', DELTA, 8)).toBe(4)
    expect(filterCount('all', DELTA, 8)).toBe(8)
    expect(filterCount('added', DELTA, 8)).toBe(1)
  })

  it('duration deltas: signed truth, tiny moves hidden (S2: sameness is not a signal)', () => {
    expect(signedDuration(0)).toBe('0ms')
    expect(signedDuration(400)).toBe('+400ms')
    expect(signedDuration(-1500)).toBe('\u22121.5s')
    expect(signedDuration(7200)).toBe('+7.2s')
    // 0ms and tiny moves (<50ms or <10% of base) hide in the UI
    expect(durationDeltaText(400, 400)).toBe('')
    expect(durationDeltaText(500, 520)).toBe('')
    expect(durationDeltaText(1000, 1080)).toBe('')
    expect(durationDeltaText(400, 900)).toBe('+500ms')
    expect(durationDeltaText(undefined, 100)).toBe('')
  })

  it('the name index keeps the FINAL attempt per case (highest seq)', () => {
    const idx = buildNameIndex([
      { ...nameRow('a', 'c1', 'old', 'o'), seq: 1 },
      { ...nameRow('b', 'c1', 'new', 'n'), seq: 2 },
      nameRow('c', 'c2', 'x', 'y'),
    ])
    expect(idx.get('c1')?.id).toBe('b')
    expect(pairKey(pair('case-9', 'added', undefined, side('r', 'passed', 1)))).toBe('case-9')
    expect(pairKey({ ...pair('', 'added', undefined, side('r', 'passed', 1)), stableKey: 'sk-x' })).toBe('sk-x')
  })

  it('volatile step names: hex/number runs mask away, one renamed step remains', () => {
    // the demo pair: sess-10c6 → sess-1edf is ONE rename, not removed+added
    expect(normalizeStepName('allocate dashboard session sess-10c6')).toBe(
      normalizeStepName('allocate dashboard session sess-1edf'),
    )
    expect(volatileNameMatch('allocate session sess-10c6', 'allocate session sess-1edf')).toBe(true)
    expect(volatileNameMatch('attempt 3', 'attempt 7')).toBe(true)
    // identical names are the EXACT pass's job; genuinely different
    // names never fuzzy-pair; an all-volatile name has nothing stable
    // left and stays honest as two one-sided rows
    expect(volatileNameMatch('open cart', 'open cart')).toBe(false)
    expect(volatileNameMatch('open cart', 'close cart')).toBe(false)
    expect(volatileNameMatch('10c6', '1edf')).toBe(false)
    // hex-only LETTER runs (plain words like "added"/"faded") never
    // mask — a bare volatile run requires at least one digit, else
    // every a–f word would false-pair with every other
    expect(normalizeStepName('Added item')).not.toBe(normalizeStepName('Faded item'))
    expect(volatileNameMatch('Added item', 'Faded item')).toBe(false)
    expect(volatileNameMatch('decade of retries', 'facade of retries')).toBe(false)
    expect(volatileNameMatch('feedback loop', 'feedbad loop')).toBe(false)
    // mixed runs with digits still mask (hashes, addresses, session ids)
    expect(normalizeStepName('hash cafebabe42 end')).toBe(normalizeStepName('hash dead10beef end'))
    // 0x-prefixed hex is unambiguous: masks even letter-only bodies
    // (the classic 0xdeadbeef ↔ 0xcafebabe fixture)
    expect(volatileNameMatch('acquire lease 0xdeadbeef', 'acquire lease 0xcafebabe')).toBe(true)
    expect(volatileNameMatch('acquire lease deadbeef', 'acquire lease cafebabe')).toBe(false)
  })

  it('the inline name diff segments the changed middle', () => {
    const seg = nameDiffSegments('allocate session sess-10c6', 'allocate session sess-1edf')
    // the shared 'sess-1' prefix stays quiet; only the moved token diffs
    expect(seg.pre).toBe('allocate session sess-1')
    expect(seg.post).toBe('')
    expect(seg.midLeft).toBe('0c6')
    expect(seg.midRight).toBe('edf')
  })
})

// --- the header --------------------------------------------------------------------

describe('C4 — the page header: selectors, swap, delta strip', () => {
  it('boots on the pairing API (no base param), renders both switchers + the resolved-base chip', async () => {
    const { w, router } = await mountView()
    const calls = compareCalls()
    expect(calls.length).toBeGreaterThanOrEqual(1)
    expect(String(calls[0]![0])).toContain(`/testruns/${CUR}/compare`)
    expect(calls[0]![1]?.params?.base).toBeUndefined()
    // both selectors are the item-6 switcher with their roles
    const switches = w.findAllComponents({ name: 'RunSwitcher' })
    expect(switches.length).toBe(2)
    // D5: the default-base mark lives on the switcher alone (the old
    // duplicate chip beside it is gone)
    expect(w.find('[data-testid="compare-base-resolved"]').exists()).toBe(false)
    // S1: the strip IS the filter — Changed (the union) pressed by
    // default, class chips carry the whole-pairing counts, no hint line
    const changedChip = w.find('[data-testid="cmp-delta-changed"]')
    expect(changedChip.attributes('aria-pressed')).toBe('true')
    expect(changedChip.text()).toContain('4')
    expect(w.find('[data-testid="cmp-delta-newly-failing"]').text()).toContain('1')
    expect(w.find('[data-testid="cmp-delta-unchanged"]').text()).toContain('2')
    expect(w.find('[data-testid="cmp-delta-all"]').text()).toContain('8')
    expect(w.find('[data-testid="compare-strip-hint"]').exists()).toBe(false)
    // the list tabs are GONE (S1: the strip absorbed them)
    expect(w.find('[data-testid="cmp-tab-changed"]').exists()).toBe(false)
    // a zero-count class is disabled, never a dead filter
    expect(w.find('[data-testid="cmp-delta-fixed"]').attributes('disabled')).toBeUndefined()
    // friction 1: the first pair auto-selected (no empty right pane)
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    w.unmount()
  })

  it('fix-one-shell M4: the page carries NO in-pane breadcrumb (the shell topbar owns the trail) and names itself with ONE h1', async () => {
    const { useProjectsStore } = await import('@/stores/projects')
    useProjectsStore().items = [{ id: PROJECT, name: 'Project demo', createdAt: 1, testruns: 1 }] as never
    const { w } = await mountView()
    // the old in-pane crumb is GONE — Projects › project › run › Compare
    // lives in the app shell's top bar (oneShell.spec pins that law);
    // the view also feeds the shell's run segment (runContext store)
    expect(w.find('[data-testid="compare-breadcrumb"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'Breadcrumbs' }).exists()).toBe(false)
    // the page's single h1 names the surface (the h1 law, on
    // TorPaneHeader's title row: add-ui-page-anatomy task 4.D); the two
    // switches above it name the subjects
    const h1 = w.find('h1')
    expect(h1.exists()).toBe(true)
    expect(h1.text()).toBe('Compare')
    expect(h1.classes()).toContain('tor-pane-header-title')
    // the loaded run's detail feeds the shell's trail (id-keyed)
    const { useRunContextStore } = await import('@/stores/runContext')
    expect(useRunContextStore().byId[CUR]?.title).toBeTruthy()
    w.unmount()
  })

  it('the base switcher carries the C3 hint (default resolution) and excludes the current run', async () => {
    const { w } = await mountView()
    const base = w.findAll('[data-testid="run-switcher"]')[0]!
    expect(base.attributes('aria-label')).toContain('Choose the compare base run')
    await base.trigger('click')
    await flushPromises()
    // the panel is TorPopover-teleported (S6) — the options read the
    // document, never the component tree
    const opts = [...document.querySelectorAll('[data-testid^="run-switcher-opt-"]')]
    expect(opts.map((o) => o.getAttribute('data-testid'))).not.toContain(`run-switcher-opt-${CUR}`)
    const marked = document.querySelector(`[data-testid="run-switcher-opt-${BASE}"]`)
    expect(marked).toBeTruthy()
    expect(marked!.textContent).toContain('compare base · branch')
    w.unmount()
  })

  it('an EXPLICIT base rides the API call and carries no resolved mark', async () => {
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?base=${BASE}`)
    expect(compareCalls()[0]![1]?.params?.base).toBe(BASE)
    expect(w.find('[data-testid="compare-base-resolved"]').exists()).toBe(false)
    await w.findAll('[data-testid="run-switcher"]')[0]!.trigger('click')
    await flushPromises()
    const marked = document.querySelector(`[data-testid="run-switcher-opt-${BASE}"]`)
    expect(marked).toBeTruthy()
    expect(marked!.textContent).not.toContain('compare base')
    w.unmount()
  })

  it('swap is ONE navigation: the base becomes the current run and vice versa', async () => {
    const { w, router } = await mountView()
    await w.find('[data-testid="compare-swap"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('testrun-compare')
    expect(router.currentRoute.value.params.testrunId).toBe(BASE)
    expect(router.currentRoute.value.query.base).toBe(CUR)
    w.unmount()
  })
})

// --- the change list ----------------------------------------------------------------

describe('C4 — the change list: tabs, groups, rows, the cursor walk', () => {
  it('groups render in the law order with Unchanged collapsed by default', async () => {
    const { w } = await mountView()
    const groups = groupLabels(w)
    // default filter Changed: the four signal classes, unchanged not shown
    expect(groups.map((g) => g.key)).toEqual(['newly-failing', 'fixed', 'still-failing', 'content-changed'])
    // the All chip adds added/removed/unchanged, unchanged COLLAPSED
    await w.find('[data-testid="cmp-delta-all"]').trigger('click')
    await flushPromises()
    const all = groupLabels(w)
    expect(all.map((g) => g.key)).toEqual([
      'newly-failing',
      'fixed',
      'still-failing',
      'content-changed',
      'added',
      'removed',
      'unchanged',
    ])
    const unchanged = all[6]!
    expect(unchanged.expanded).toBe(false)
    expect(w.find('[data-testid="cmp-pair-case-uc1"]').exists()).toBe(false)
    await w.find('[data-testid="cmp-group-unchanged"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-uc1"]').exists()).toBe(true)
    w.unmount()
  })

  it('row anatomy: the two-status cell, the joined name, the full-ID subtitle, the duration delta', async () => {
    const { w } = await mountView()
    const row = w.find('[data-testid="cmp-pair-case-nf"]')
    expect(row.attributes('data-transition')).toBe('newly-failing')
    expect(row.find('.clist-status').attributes('aria-label')).toBe('base passed → current failed (Newly failing)')
    expect(row.find('.clist-name').text()).toBe('test case-nf')
    expect(row.find('.clist-sub').text()).toBe('demo#case-nf')
    expect(row.find('.clist-delta').text()).toBe('+500ms')
    // S2: tiny deltas (under 50ms / 10%) hide in rows too — case-cc's
    // +20ms is noise, not a signal
    expect(w.find('[data-testid="cmp-pair-case-cc"]').find('.clist-delta').exists()).toBe(false)
    // one-sided rows keep an honest ABSENT icon, never a fake status
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    const added = w.find('[data-testid="cmp-pair-case-add"]')
    expect(added.exists()).toBe(true)
    expect(added.find('.clist-snone svg').exists()).toBe(true)
    expect(added.find('.clist-delta').exists()).toBe(false)
    w.unmount()
  })

  it('the strip chips carry whole-pairing counts; a class chip narrows to its class', async () => {
    const { w } = await mountView()
    expect(w.find('[data-testid="cmp-delta-changed"]').text()).toContain('4')
    expect(w.find('[data-testid="cmp-delta-all"]').text()).toContain('8')
    await w.find('[data-testid="cmp-delta-removed"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-rem"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-pair-case-nf"]').exists()).toBe(false)
    w.unmount()
  })

  it('S1: the strip is the ONE filter — class chips toggle back to Changed, All resets', async () => {
    const { w } = await mountView()
    const fixed = w.find('[data-testid="cmp-delta-fixed"]')
    await fixed.trigger('click')
    await flushPromises()
    expect(fixed.attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="cmp-delta-changed"]').attributes('aria-pressed')).toBe('false')
    expect(groupLabels(w).map((g) => g.key)).toEqual(['fixed'])
    // the unchanged class is a single chip now (not a tab jump)
    await w.find('[data-testid="cmp-delta-unchanged"]').trigger('click')
    await flushPromises()
    expect(groupLabels(w).map((g) => g.key)).toEqual(['unchanged'])
    // repeat click on a class chip returns to Changed (the default view)
    await w.find('[data-testid="cmp-delta-unchanged"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-delta-unchanged"]').attributes('aria-pressed')).toBe('false')
    expect(w.find('[data-testid="cmp-delta-changed"]').attributes('aria-pressed')).toBe('true')
    expect(groupLabels(w).length).toBe(4)
    // All is the reset: every group, unchanged collapsed
    await w.find('[data-testid="cmp-delta-all"]').trigger('click')
    await flushPromises()
    expect(groupLabels(w).map((g) => g.key)).toEqual([
      'newly-failing',
      'fixed',
      'still-failing',
      'content-changed',
      'added',
      'removed',
      'unchanged',
    ])
    w.unmount()
  })

  it('the cursor walk follows links.next with the PINNED base until the tab is complete', async () => {
    // the whole pairing = 1 newly-failing (page 1) + 1 added (page 2):
    // Changed is complete on page 1; All walks page 2 in
    const walkDelta = { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 1, removed: 0 }
    const ADDED = pair('case-add', 'added', undefined, side('c-add', 'passed', 100))
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/compare')) {
        if (eff.searchParams.get('cursor')) {
          return envelope({ data: [ADDED], delta: walkDelta, page: { limit: 200, total: 2 }, links: { next: '' } })
        }
        return envelope({
          data: [PAGE1[0]!],
          delta: walkDelta,
          page: { limit: 200, total: 2 },
          links: { next: `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c1&base=${BASE}` },
        })
      }
      if (u.includes('/document')) return docOf((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      if (u.includes('/results')) return { data: CUR_NAMES, page: { total: CUR_NAMES.length } }
      if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 } }
      return { data: mkRun(CUR, 'Nightly #142') }
    })
    const { w } = await mountView()
    // page 1 = one newly-failing row; the Changed filter is complete on it
    const calls = compareCalls()
    expect(calls.length).toBe(1)
    expect(w.find('[data-testid="cmp-pair-case-nf"]').exists()).toBe(true)
    // switching to All finds the added class incomplete → walks page 2
    await w.find('[data-testid="cmp-delta-all"]').trigger('click')
    await flushPromises()
    const walked = compareCalls()
    expect(walked.length).toBe(2)
    expect(walked[1]![1]?.params?.cursor).toBe('c1')
    expect(walked[1]![1]?.params?.base).toBe(BASE) // the pinned base
    expect(w.find('[data-testid="cmp-pair-case-add"]').exists()).toBe(true)
    w.unmount()
  })
})

// --- the diff pane -------------------------------------------------------------------

describe('C4 — the diff pane: docs, identical collapse, attachments, arrows', () => {
  it('selecting a pair fetches BOTH docs (each rid from ITS run) and renders the header', async () => {
    const { w } = await mountView()
    await w.find('[data-testid="cmp-pair-case-cc"]').trigger('click')
    await flushPromises()
    const docUrls = apiMock.mock.calls
      .filter(([u]) => String(u).includes('/document'))
      .map(([u]) => String(u))
    expect(docUrls.some((u) => u.includes(`/testruns/${BASE}/results/b-cc/document`))).toBe(true)
    expect(docUrls.some((u) => u.includes(`/testruns/${CUR}/results/c-cc/document`))).toBe(true)
    const head = w.find('[data-testid="pair-header"]')
    expect(head.exists()).toBe(true)
    expect(head.text()).toContain('test case-cc')
    expect(head.text()).toContain('Content changed')
    // S2: the +20ms delta is tiny and hides (the raw numbers ride the tooltip)
    expect(head.text()).not.toContain('+20ms')
    expect(head.find('.ph-dur').exists()).toBe(false)
    w.unmount()
  })

  it('identical sections collapse to the one-line disclosure that EXPANDS (C2: body-first)', async () => {
    const { w } = await mountView()
    await w.find('[data-testid="cmp-delta-all"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="cmp-group-unchanged"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="cmp-pair-case-uc1"]').trigger('click')
    await flushPromises()
    // the identical section renders as the section's own COLLAPSED
    // disclosure (C2 replaced C4's static line): check + "identical",
    // aria-expanded=false, and a real expand reveals both sides
    const toggle = w.find('[data-testid="sec-toggle-properties"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.text()).toContain('identical')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    // the F1 requirement is BOTH sides: the expanded body must carry
    // values in the BASE column AND in the CURRENT column (a single-
    // column render would silently pass a >0 chip count)
    const openSec = w.find('.pdp-body .sec.open')
    expect(openSec.findAll('.prop-val.left .prop-chip').length).toBeGreaterThan(0)
    expect(openSec.findAll('.prop-val.right .prop-chip').length).toBeGreaterThan(0)
    // the differing pair (case-cc) renders the real sections instead
    await w.find('[data-testid="cmp-delta-changed"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="cmp-pair-case-cc"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="sec-toggle-properties"]').attributes('aria-expanded')).toBe('true')
    expect(w.findAll('.pdp-body .sec').length).toBeGreaterThan(0)
    w.unmount()
  })

  it('the pane body never shrinks its children (the flex-collapse fix, source contract)', async () => {
    // jsdom does not lay out, so the P1 fix (a column-flex scroll
    // container whose overflow:hidden children get flex min-size 0 and
    // were squeezed invisible by a tall sibling) cannot be asserted
    // through geometry here. The DOM-measure evidence (2px → 231/224/
    // 347px) lives in the C2 critic file; this pins the RULE so a
    // refactor cannot silently drop it.
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const src = readFileSync(
      resolve(process.cwd(), 'src/components/report/compare/PairDiffPane.vue'),
      'utf8',
    )
    expect(src).toMatch(/\.pdp-body > \*\s*\{[\s\S]*?flex-shrink:\s*0/)
  })

  it('attachments: the section COLLAPSES by default; rows are differences-first with the identical group', async () => {
    const { w } = await mountView()
    await w.find('[data-testid="cmp-pair-case-cc"]').trigger('click')
    await flushPromises()
    await flushPromises()
    // the section is a real disclosure, COLLAPSED per default (the
    // owner's ask): the header carries the changed chip, the fold is
    // inert, the rows still render inside it (hidden, not absent)
    const toggle = w.find('[data-testid="cmp-att-toggle"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.text()).toContain('1 changed')
    expect(w.find('.attsec-fold').element.hasAttribute('inert')).toBe(true)
    const cmp = w.find('[data-testid="attachment-compare"]')
    expect(cmp.exists()).toBe(true)
    // differences first: the differing screenshot row precedes the
    // identical log, which lives in the quiet identical group
    const rows = w.findAll('[data-testid^="att-pair-"]')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.attributes('data-testid')).toBe('att-pair-shot.png#0')
    expect(rows[0]!.text()).toContain('content differs')
    expect(rows[1]!.attributes('data-testid')).toBe('att-pair-log.txt#0')
    expect(rows[1]!.text()).toContain('= identical')
    expect(w.find('[data-testid="att-same-toggle"]').text()).toContain('1 identical attachment')
    // expanding the section opens the fold (one control, C2 grammar)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(w.find('.attsec-fold').element.hasAttribute('inert')).toBe(false)
    w.unmount()
  })

  it('arrows step the visible list (position + the new pair loads)', async () => {
    const { w } = await mountView()
    await w.find('[data-testid="cmp-pair-case-nf"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-pos"]').text()).toBe('1 / 4')
    await w.find('[data-testid="cmp-pair-next"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-pos"]').text()).toBe('2 / 4')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-fx')
    w.unmount()
  })

  it('keyboard walk in Diff mode: j/k on the list, ←/→ in the pair header (friction 3)', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-nf`)
    await flushPromises()
    // j from inside the list steps to the next visible pair
    w.find('[data-testid="compare-change-list"] .clist-body').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'j', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-fx')
    // k steps back
    w.find('[data-testid="compare-change-list"] .clist-body').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'k', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    // ←/→ walk from the shared pair header
    w.find('[data-testid="pair-header"]').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
    )
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-fx')
    w.unmount()
  })

  it('a one-sided pair (Added) shows the counterpart note and renders one-sided sections', async () => {
    const { w } = await mountView()
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="cmp-pair-case-add"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-counterpart"]').text()).toBe('Not in the base run. Everything below is from the current run.')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-add')
    w.unmount()
  })

  it('the #caseId hash is the selection semantic (deep link in, router channel out)', async () => {
    // the hash rides the ROUTE (vue-router owns the history state; a
    // raw replaceState would wipe it — the review's fix 2)
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-fx`)
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-fx"]').classes()).toContain('selected')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-fx')
    // a click mirrors the deep link through the ROUTER (replace, not
    // history spam)
    await w.find('[data-testid="cmp-pair-case-nf"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#case-nf')
    // back/forward through the router's own channel re-selects: pushed
    // entries (external links) walk back onto the previous selection
    await router.push({ hash: '#case-cc' })
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-cc"]').classes()).toContain('selected')
    router.go(-1)
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-nf"]').classes()).toContain('selected')
    w.unmount()
  })
})

// --- recovery ------------------------------------------------------------------------

describe('C4 — recovery states', () => {
  it('no-eligible-base: a plain sentence decided by the code, with the base switcher for an explicit pick', async () => {
    behavior.failCompare = {
      code: 'no-eligible-base',
      status: 404,
      guidance: 'upload another run on this branch, widen the policy (report.history = baseline|all), or pass ?base=<runId> explicitly',
    }
    const { w } = await mountView()
    const g = w.find('[data-testid="compare-guidance"]')
    expect(g.exists()).toBe(true)
    expect(g.text()).toContain('No earlier finished run on this branch to compare with. Pick a base run.')
    expect(g.text()).not.toContain('report.history')
    expect(g.text()).not.toContain('?base=')
    expect(g.find('[data-testid="run-switcher"]').exists()).toBe(true)
    w.unmount()
  })

  it('a hard error is honest and Retry recovers', async () => {
    behavior.failCompare = { code: 'boom', status: 500 }
    const { w } = await mountView()
    // fix-one-shell C2: the ONE resource state — error mode (500 is no
    // 404), so the h1 reads "Test run did not load" with the message
    // and BOTH affordances (Retry + the way back)
    const err = w.find('[data-testid="compare-error"]')
    expect(err.text()).toContain('Test run did not load')
    expect(err.text()).toContain('mock failure')
    expect(err.find('h1').exists()).toBe(true)
    behavior.failCompare = false
    await err.find('[data-testid="rstate-retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="compare-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="compare-change-list"]').exists()).toBe(true)
    w.unmount()
  })

  it('a missing run renders the NOT-FOUND mode: no Retry, the way back instead (C2)', async () => {
    behavior.failCompare = { code: 'not-found', status: 404 }
    const { w } = await mountView()
    const err = w.find('[data-testid="compare-error"]')
    expect(err.text()).toContain('Test run not found')
    expect(err.find('[data-testid="rstate-retry"]').exists()).toBe(false)
    expect(err.text()).toContain('Back to test runs')
    w.unmount()
  })
})

// --- the review round: the five regression rails --------------------------------------

describe('C4 review round — concurrency, staleness, honesty', () => {
  it('page 1 lands, the tab walk and the context loads run CONCURRENTLY: names land and the walk never sticks', async () => {
    // delta claims a second newly-failing on page 2 → the Changed walk
    // fires in the same flush as loadContext (the shared-seq bug's setup)
    const walkDelta = { newlyFailing: 2, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 0, removed: 0 }
    const NF2 = pair('case-nf2', 'newly-failing', side('b-nf2', 'passed', 100), side('c-nf2', 'failed', 150))
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/compare')) {
        if (eff.searchParams.get('cursor')) {
          return envelope({ data: [NF2], delta: walkDelta, page: { limit: 200, total: 2 }, links: { next: '' } })
        }
        return envelope({
          data: [PAGE1[0]!],
          delta: walkDelta,
          page: { limit: 200, total: 2 },
          links: { next: `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c1&base=${BASE}` },
        })
      }
      if (u.includes('/document')) return docOf((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      if (u.includes('/results')) {
        const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? CUR
        const data = [...CUR_NAMES, nameRow('c-nf2', 'case-nf2', 'test case-nf2', 'demo#case-nf2')]
        return { data: rid === BASE ? BASE_NAMES : data, page: { total: data.length } }
      }
      if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 } }
      return { data: mkRun(CUR, 'Nightly #142') }
    })
    const { w } = await mountView()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the walk paged page 2 in AND the concurrent context loads landed:
    // the page-2 row carries its JOINED name, and the walk is not stuck
    expect(compareCalls().length).toBe(2)
    const row = w.find('[data-testid="cmp-pair-case-nf2"]')
    expect(row.find('.clist-name').text()).toBe('test case-nf2')
    expect(w.find('[data-testid="cmp-list-more-row"]').exists()).toBe(false) // loadingMore settled false
    expect(w.find('[data-testid="cmp-delta-changed"]').text()).toContain('2')
    w.unmount()
  })

  it('no stale-doc flash: the previous pair never shows while the next fetch is in flight', async () => {
    const pending: { rid: string; resolve: (d: ResultDetail) => void }[] = []
    const baseImpl = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/document')) {
        const rid = (u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? ''
        return new Promise<ResultDetail>((resolve) => {
          pending.push({ rid, resolve })
        })
      }
      return baseImpl(url as string, opts)
    })
    const release = async () => {
      for (const p of pending.splice(0)) p.resolve(docOf(p.rid))
      await flushPromises()
    }
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-cc`)
    // release pair A's docs (both sides)
    await release()
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-cc')
    // select pair B with its docs HELD: the pane shows the loading
    // state, never pair A's stale title or sections
    await w.find('[data-testid="cmp-pair-case-nf"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-loading"]').exists()).toBe(true)
    expect(w.find('[data-testid="pair-header"]').text()).not.toContain('test case-cc')
    expect(w.findAll('.pdp-body .sec').length).toBe(0)
    await release()
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-nf')
    w.unmount()
  })

  it('a cursor 400 surfaces INLINE next to load-more (rows stay), and retry recovers', async () => {
    behavior.page2 = []
    let failCursor = true
    const baseImpl = apiMock.getMockImplementation()!
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      if (String(url).includes('/compare') && eff.searchParams.get('cursor') && failCursor) {
        throw new ApiError(400, 'bad-cursor', 'cursor payload is malformed')
      }
      return baseImpl(url as string, opts)
    })
    const { w } = await mountView()
    // page 1 complete for every tab → no auto-walk; the manual row shows
    expect(w.find('[data-testid="cmp-list-more"]').exists()).toBe(true)
    await w.find('[data-testid="cmp-list-more"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="cmp-more-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('cursor payload is malformed')
    // the loaded rows were NEVER replaced by a full-page error
    expect(w.find('[data-testid="cmp-pair-case-nf"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-error"]').exists()).toBe(false)
    // retry (same button) recovers
    failCursor = false
    await w.find('[data-testid="cmp-list-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="cmp-more-error"]').exists()).toBe(false)
    w.unmount()
  })

  it('the compare copy is sentence case (CMP-2, fix-micro-2026-12-07): Showing N of M pairs, Load more, Load more pages', async () => {
    // the footer's more-row: the showing line and the button
    behavior.page2 = []
    const { w } = await mountView()
    const row = w.find('[data-testid="cmp-list-more-row"]')
    expect(row.exists()).toBe(true)
    expect(row.text()).toMatch(/Showing \d+ of \d+ pairs/)
    expect(w.find('[data-testid="cmp-list-more"]').text()).toContain('Load more')
    w.unmount()
    // the selection-miss continuation (a deep link past the loaded
    // pages): the same sentence case
    const walkDelta = { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 0, removed: 0 }
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/compare')) {
        const next = `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c2&base=${BASE}`
        if (eff.searchParams.get('cursor')) {
          return envelope({ data: [], delta: walkDelta, page: { limit: 200, total: 1 }, links: { next } })
        }
        return envelope({ data: [PAGE1[0]!], delta: walkDelta, page: { limit: 200, total: 1 }, links: { next } })
      }
      if (u.includes('/document')) return docOf((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      if (u.includes('/results')) return { data: CUR_NAMES, page: { total: CUR_NAMES.length } }
      if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 } }
      return { data: mkRun(CUR, 'Nightly #142') }
    })
    const miss = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-deep`)
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(miss.w.find('[data-testid="cmp-selection-load-more"]').exists()).toBe(true)
    expect(miss.w.find('[data-testid="cmp-selection-load-more"]').text()).toContain('Load more pages')
    miss.w.unmount()
  })

  it('a deep link OUTSIDE the active filter lands visible: the strip switches to All, the group expands, the pager binds', async () => {
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-uc1`)
    await flushPromises()
    // unchanged pairs sit outside the Changed union: the strip flipped
    // to All (the S1 landing law), the collapsed group opened, the row
    // is selected, the pager is bound
    expect(w.find('[data-testid="cmp-delta-all"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="cmp-group-unchanged"]').attributes('aria-expanded')).toBe('true')
    expect(w.find('[data-testid="cmp-pair-case-uc1"]').classes()).toContain('selected')
    expect(w.find('[data-testid="cmp-pair-pos"]').text()).toBe('7 / 8')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-uc1')
    w.unmount()
  })

  it('the hash walk has its OWN budget: at the cap with pages left it says "not in the loaded pages", never "absent"', async () => {
    // page 1 complete for Changed (no tab walk); every cursor page is
    // empty but keeps pointing onward — an endless walk the cap must end
    const walkDelta = { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 0, removed: 0 }
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | (string | number)[] | undefined> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/compare')) {
        const next = `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c2&base=${BASE}`
        if (eff.searchParams.get('cursor')) {
          return envelope({ data: [], delta: walkDelta, page: { limit: 200, total: 1 }, links: { next } })
        }
        return envelope({ data: [PAGE1[0]!], delta: walkDelta, page: { limit: 200, total: 1 }, links: { next } })
      }
      if (u.includes('/document')) return docOf((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      if (u.includes('/results')) return { data: CUR_NAMES, page: { total: CUR_NAMES.length } }
      if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 } }
      return { data: mkRun(CUR, 'Nightly #142') }
    })
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-deep`)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // 1 boot page + exactly MAX_AUTO_WALKS hash walks, then the honest
    // PARTIAL state with a load-more continuation — never "absent"
    expect(compareCalls().length).toBe(13)
    const missing = w.find('[data-testid="cmp-selection-missing"]')
    expect(missing.exists()).toBe(true)
    expect(missing.text()).toContain('not among the loaded pages')
    expect(w.find('[data-testid="cmp-selection-load-more"]').exists()).toBe(true)
    w.unmount()
  })
})

// --- add-compare-structure: readable deep links + the stale-link miss --------------

describe('add-compare-structure — deep links and the stale-link miss', () => {
  it('a #stableKey hash resolves as an alias and NORMALIZES the URL to the canonical caseId', async () => {
    // case-uc1's pair carries stableKey sk-case-uc1: a hand-written or
    // copied link with the stable key lands the same pair
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#sk-case-uc1`)
    await flushPromises()
    expect(w.find('[data-testid="cmp-pair-case-uc1"]').classes()).toContain('selected')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-uc1')
    // the landing heals the URL to the canonical pairKey
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-uc1')
    w.unmount()
  })

  it('the stale-link miss offers Show all pairs: the strip flips to All and the first pair lands', async () => {
    // no auto-walk, no more pages: the miss is the honest stale state
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-gone`)
    await flushPromises()
    const missing = w.find('[data-testid="cmp-selection-missing"]')
    expect(missing.exists()).toBe(true)
    expect(missing.text()).toContain('not in this pairing')
    const showAll = w.find('[data-testid="cmp-selection-show-all"]')
    expect(showAll.exists()).toBe(true)
    await showAll.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the whole pairing is visible and the first pair is selected —
    // never a dead end
    expect(w.find('[data-testid="cmp-delta-all"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="cmp-selection-missing"]').exists()).toBe(false)
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-nf')
    w.unmount()
  })
})

// ── openspec fix-false-facts R5 and R6 ──────────────────────────────────────

describe('compare opens on what there is (fix-false-facts)', () => {
  const NOTHING_CHANGED = {
    data: [
      PAGE1[4]!,
      PAGE1[5]!,
      pair('case-rem2', 'removed', side('b-rem2', 'passed', 80), undefined),
      pair('case-rem3', 'removed', side('b-rem3', 'passed', 80), undefined),
    ],
    delta: { newlyFailing: 0, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 0, added: 1, removed: 3 },
  }
  const pressed = (w: VueWrapper) =>
    w
      .findAll('[data-testid^="cmp-delta-"]')
      .filter((c) => c.attributes('aria-pressed') === 'true')
      .map((c) => c.attributes('data-testid'))
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }

  it('with nothing changed "All" is pressed, the list shows the pairs and the open pair’s row is among them', async () => {
    behavior = { pairing: NOTHING_CHANGED }
    const { w } = await mountView()
    expect(pressed(w)).toEqual(['cmp-delta-all'])
    expect(w.findAll('[data-testid^="cmp-pair-case-"]')).toHaveLength(4)
    expect(w.find('.selected[data-testid^="cmp-pair-case-"]').exists()).toBe(true)
    w.unmount()
  })

  it('two runs with nothing but unchanged pairs: the open pair’s row is on the list', async () => {
    behavior = {
      pairing: { data: [PAGE1[6]!, PAGE1[7]!], delta: { newlyFailing: 0, fixed: 0, stillFailing: 0, contentChanged: 0, unchanged: 2, added: 0, removed: 0 } },
    }
    const { w } = await mountView()
    expect(pressed(w)).toEqual(['cmp-delta-all'])
    expect(w.find('.selected[data-testid^="cmp-pair-case-"]').exists()).toBe(true)
    w.unmount()
  })

  it('a class chip pressed again returns to the pairing’s default', async () => {
    behavior = { pairing: NOTHING_CHANGED }
    const { w } = await mountView()
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    expect(pressed(w)).toEqual(['cmp-delta-added'])
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    expect(pressed(w)).toEqual(['cmp-delta-all'])
    w.unmount()
  })

  it('no chip is pressed before the first answer', async () => {
    behavior = { hold: true }
    const { w } = await mountView()
    expect(pressed(w)).toEqual([])
    w.unmount()
  })

  it('a refresh of the same pairing that brings a changed pair does not move the press', async () => {
    behavior = { pairing: NOTHING_CHANGED }
    const { w, router } = await mountView()
    behavior = {
      pairing: {
        data: [PAGE1[0]!, ...NOTHING_CHANGED.data],
        delta: { ...NOTHING_CHANGED.delta, newlyFailing: 1 },
      },
    }
    await router.push({ query: { show: 'hidden' } })
    await settle()
    expect(w.findAll('[data-testid^="cmp-pair-case-"]').length).toBeGreaterThan(4)
    expect(pressed(w)).toEqual(['cmp-delta-all'])
    w.unmount()
  })

  it('a chip the reader pressed survives a change of base', async () => {
    const { w, router } = await mountView()
    await w.find('[data-testid="cmp-delta-unchanged"]').trigger('click')
    await flushPromises()
    await router.push({ query: { base: 'r-other' } })
    await settle()
    expect(pressed(w)).toEqual(['cmp-delta-unchanged'])
    w.unmount()
  })

  it('an untouched default follows a change of base: the new pairing sets its own', async () => {
    const { w, router } = await mountView()
    expect(pressed(w)).toEqual(['cmp-delta-changed'])
    behavior = { pairing: NOTHING_CHANGED }
    await router.push({ query: { base: 'r-other' } })
    await settle()
    expect(pressed(w)).toEqual(['cmp-delta-all'])
    w.unmount()
  })

  it('a removed pair says everything is from the base run', async () => {
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare#case-rem`)
    expect(w.find('[data-testid="cmp-pair-counterpart"]').text()).toBe('Not in the current run. Everything below is from the base run.')
    w.unmount()
  })
})

// openspec fix-loading-states, R1: a former pairing's late page is nobody's
describe('a former pairing’s late page lands in nothing (fix-loading-states R1)', () => {
  /** page 1 names a next page and one class short, so the walk asks for it;
   *  that page and the other base's first page wait until released */
  function heldPages() {
    let releaseLate!: () => void
    let releaseNext!: () => void
    const late = new Promise<CompareEnvelope>((resolve) => {
      releaseLate = () => resolve(envelope({ data: [pair('case-late', 'newly-failing', side('b-late', 'passed', 1), side('c-late', 'failed', 2))], delta: { ...DELTA, newlyFailing: 9 } }))
    })
    const next = new Promise<CompareEnvelope>((resolve) => {
      releaseNext = () => resolve(envelope({ data: [PAGE1[1]!], delta: { ...DELTA, newlyFailing: 0 }, page: { limit: 200, total: 1 }, base: { id: 'r-other', resolved: 'explicit' } }))
    })
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) => {
      const params = (opts as { params?: Record<string, string> } | undefined)?.params ?? {}
      if (!String(url).endsWith('/compare')) return healthy(url, opts)
      if (params.cursor) return late
      if (params.base === 'r-other') return next
      return Promise.resolve(envelope({ delta: { ...DELTA, newlyFailing: 2 }, links: { next: `/api/v1/projects/${PROJECT}/testruns/${CUR}/compare?cursor=c1&base=${BASE}` } }))
    })
    return { releaseLate, releaseNext }
  }
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }
  const strip = (w: VueWrapper) => w.find('[data-testid="compare-filter-bar"] .cfb-chips').text()
  const row = (w: VueWrapper, id: string) => w.find(`[data-testid="cmp-pair-${id}"]`).exists()
  const askedMore = () => compareCalls().filter(([, o]) => o?.params?.cursor).length

  it('released while the new pairing is held: no number, no former row', async () => {
    const pages = heldPages()
    const { w, router } = await mountView()
    expect(askedMore(), 'the next page is out').toBe(1)
    await router.push({ query: { base: 'r-other' } })
    await settle()
    pages.releaseLate()
    await settle()
    expect(strip(w)).not.toMatch(/\d/)
    expect(row(w, 'case-late')).toBe(false)
    w.unmount()
  })

  it('released after the new pairing answered: the new rows and numbers alone', async () => {
    const pages = heldPages()
    const { w, router } = await mountView()
    await router.push({ query: { base: 'r-other' } })
    await settle()
    pages.releaseNext()
    await settle()
    const settled = strip(w)
    expect(settled).toMatch(/\d/)
    pages.releaseLate()
    await settle()
    expect(strip(w)).toBe(settled)
    expect(row(w, 'case-late')).toBe(false)
    expect(row(w, 'case-fx')).toBe(true)
    w.unmount()
  })
})
