/**
 * The compare side-by-side spec (openspec add-report-v3 C6, rebuilt by
 * add-compare-refinements S3 — the Opus review):
 *
 *   DualReport  the SIDE BY SIDE presentation: two DETAIL columns
 *              (ComposedResultDetail x2, base left, current right),
 *              counterpart empty states for one-sided pairs, the
 *              Base/Current tabs below 1280px. The former embedded
 *              pane lists (and the chain / shared browser states /
 *              scroll sync / rail that served them) are GONE — the
 *              page's change list is the ONE list.
 *   the page   ?mode= switch, the list dedup (the change list stays
 *              mounted in BOTH modes; no pane list anywhere), the
 *              shared PairHeader with the pager in both modes, the
 *              strip filtering in place (no jump to Diff), the
 *              #caseId selection through the list, the missing-link
 *              state, and the ←/→ walk from the pair header.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob(['x'])),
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

// the detail's document machinery is covered by its own specs — here
// it is a boundary (and it keeps the dual columns' fetches out of the
// page's api mock)
vi.mock('@/components/report/ComposedResultDetail.vue', () => ({
  default: {
    name: 'ComposedResultDetail',
    props: { project: String, testrunId: String, result: Object, offerFilterTags: Boolean, neighbors: Object },
    template: '<div data-testid="detail-stub" class="detail-stub">{{ result ? result.id : "?" }}</div>',
  },
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { CompareEnvelope, ComparePairW } from '@/components/report/compare/comparePage'
import DualReport from '@/components/report/compare/DualReport.vue'
import type { ResultItem, TestRunDetail } from '@/api/types'
const { api: apiFn } = await import('@/api/client')
const apiMock = vi.mocked(apiFn)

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
  counters: { passed: 3, failed: 2, broken: 1, skipped: 0, unknown: 0, total: 6, flaky: 0 },
  properties: { branch: 'main' },
})

const side = (rid: string, status: string, duration: number) => ({ rid, status, duration })
const pair = (
  caseId: string,
  transition: ComparePairW['transition'],
  base: ReturnType<typeof side> | undefined,
  current: ReturnType<typeof side> | undefined,
): ComparePairW => ({ caseId, stableKey: `sk-${caseId}`, base, current, transition, changed: transition !== 'unchanged' })

const PAIRS: ComparePairW[] = [
  pair('case-nf', 'newly-failing', side('b-nf', 'passed', 400), side('c-nf', 'failed', 900)),
  pair('case-cc', 'content-changed', side('b-cc', 'passed', 500), side('c-cc', 'passed', 520)),
  pair('case-add', 'added', undefined, side('c-add', 'passed', 100)),
  pair('case-rem', 'removed', side('b-rem', 'skipped', 80), undefined),
  pair('case-uc1', 'unchanged', side('b-uc1', 'passed', 250), side('c-uc1', 'passed', 250)),
]
const DELTA = { newlyFailing: 1, fixed: 0, stillFailing: 0, contentChanged: 1, unchanged: 1, added: 1, removed: 1 }

const nameRow = (id: string, caseId: string, name: string, fullName: string, over: Partial<ResultItem> = {}): ResultItem => ({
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
  ...over,
})

const CUR_NAMES = PAIRS.filter((p) => p.current).map((p) => nameRow(p.current!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))
const BASE_NAMES = PAIRS.filter((p) => p.base).map((p) => nameRow(p.base!.rid, p.caseId, `test ${p.caseId}`, `demo#${p.caseId}`))

// --- the api mock -----------------------------------------------------------------

function mockApi() {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL): Promise<unknown> => {
    const u = String(url)
    if (u.includes('/compare')) {
      const env: CompareEnvelope = {
        data: PAIRS,
        page: { limit: 200, total: PAIRS.length },
        links: { next: '' },
        delta: DELTA,
        base: { id: BASE, resolved: 'default', policy: 'branch' },
        current: { id: CUR },
      }
      return env
    }
    if (u.includes('/document')) {
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      return { id: rid, name: `test ${rid}`, status: 'passed', start: 0, stop: 0, duration: 1, labels: [], steps: [], error: {}, attachments: [] }
    }
    if (u.includes('/results')) {
      const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? CUR
      const data = rid === BASE ? BASE_NAMES : CUR_NAMES
      return { data, page: { limit: 500, total: data.length } }
    }
    if (/\/testruns(\?|$)/.test(u.replace('http://x', ''))) {
      return { data: [mkRun(CUR, 'Nightly #142'), mkRun(BASE, 'Nightly #141')], page: { total: 2 }, links: {} }
    }
    const rid = (u.match(/\/testruns\/([^/?]+)/) ?? [])[1] ?? ''
    if (rid) return { data: rid === BASE ? mkRun(BASE, 'Nightly #141') : mkRun(CUR, 'Nightly #142') }
    return { data: {} }
  })
}

async function mountView(path = `/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare`) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

const propOf = (w: VueWrapper, prop: string) =>
  (w.findComponent({ name: 'ComposedResultDetail' }).props() as unknown as Record<string, unknown>)[prop]

beforeEach(() => {
  setActivePinia(createPinia())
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

// --- DualReport (S3): the two detail columns --------------------------------------------

describe('DualReport (S3)', () => {
  const mountDual = (over: { pair?: ComparePairW | null; baseResult?: ResultItem | null; currentResult?: ResultItem | null } = {}): VueWrapper =>
    mount(DualReport, {
      props: {
        project: PROJECT,
        baseRunId: BASE,
        currentRunId: CUR,
        pair: over.pair ?? null,
        baseResult: over.baseResult ?? null,
        currentResult: over.currentResult ?? null,
      },
      attachTo: document.body,
    })

  it('renders two DETAIL columns with side labels and NO list anywhere', () => {
    const w = mountDual({
      pair: PAIRS[0],
      baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
    })
    const details = w.findAllComponents({ name: 'ComposedResultDetail' })
    expect(details).toHaveLength(2)
    expect(propOf(w, 'testrunId')).toBe(BASE)
    expect(w.find('[data-testid="dual-col-base"]').text()).toContain('Base')
    expect(w.find('[data-testid="dual-col-current"]').text()).toContain('Current')
    expect(w.find('[data-testid="dual-col-base"] .detail-stub').text()).toBe('b-nf')
    expect(w.find('[data-testid="dual-col-current"] .detail-stub').text()).toBe('c-nf')
    // the list machinery is gone: no pane list, no filter cluster, no rail
    expect(w.find('[data-testid="pane-list"]').exists()).toBe(false)
    expect(w.find('.rpn-controls').exists()).toBe(false)
    expect(w.find('.dr-rail').exists()).toBe(false)
    expect(w.find('[data-testid="dual-chain"]').exists()).toBe(false)
    w.unmount()
  })

  it('one-sided pairs carry the counterpart note on the missing side only', () => {
    const w = mountDual({
      pair: pair('case-add', 'added', undefined, side('c-add', 'passed', 100)),
      currentResult: nameRow('c-add', 'case-add', 'test case-add', 'demo#case-add'),
    })
    expect(w.find('[data-testid="pane-counterpart-base"]').exists()).toBe(true)
    expect(w.find('[data-testid="pane-counterpart-base"]').text()).toContain('Not in this run')
    expect(w.find('[data-testid="pane-counterpart-current"]').exists()).toBe(false)
    w.unmount()
  })

  it('the wide fit band (1024–1279): Base/Current tabs show one column at a time', async () => {
    // Block 0 R6: below 1023 the tabs are GONE (the stacked dual —
    // §2.4); the fit rule lives only in the wide band that cannot fit
    // both columns. The stub matches ONLY the 1279 query — a blanket
    // matches:true would assert compact+narrow at once (useViewport's
    // queries) and land in the stack instead
    const real = window.matchMedia
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query.includes('1279'),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }))
    try {
      const w = mountDual({
        pair: PAIRS[0],
        baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
        currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      })
      await flushPromises()
      expect(w.find('[data-testid="dual-tabs"]').exists()).toBe(true)
      expect(w.find('[data-testid="dual-col-base"]').classes()).not.toContain('dr-col-hidden')
      expect(w.find('[data-testid="dual-col-current"]').classes()).toContain('dr-col-hidden')
      await w.find('[data-testid="dual-tab-current"]').trigger('click')
      expect(w.find('[data-testid="dual-col-base"]').classes()).toContain('dr-col-hidden')
      expect(w.find('[data-testid="dual-col-current"]').classes()).not.toContain('dr-col-hidden')
      w.unmount()
    } finally {
      window.matchMedia = real
    }
  })

  it('THE STACKED DUAL (Block 0 R6, §2.4 compare row): at compact BOTH panes render base-over-target — no tabs, no hidden column', async () => {
    const real = window.matchMedia
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query.includes('max-width: 640px)'),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }))
    try {
      const w = mountDual({
        pair: PAIRS[0],
        baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
        currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      })
      await flushPromises()
      // the stack replaces the tabs: both sides visible at once
      expect(w.find('[data-testid="dual-tabs"]').exists()).toBe(false)
      expect(w.find('.dr-panes').classes()).toContain('dr-panes-stacked')
      expect(w.find('.dr-panes').attributes('data-stacked')).toBe('true')
      expect(w.find('[data-testid="dual-col-base"]').classes()).not.toContain('dr-col-hidden')
      expect(w.find('[data-testid="dual-col-current"]').classes()).not.toContain('dr-col-hidden')
      // each pane keeps its pinned side label (the sticky mode chip)
      expect(w.find('[data-testid="dual-col-base"]').text()).toContain('Base')
      expect(w.find('[data-testid="dual-col-current"]').text()).toContain('Current')
      expect(w.findAllComponents({ name: 'ComposedResultDetail' })).toHaveLength(2)
      w.unmount()
    } finally {
      window.matchMedia = real
    }
  })

  it('NARROW (641–1023) gets the same stacked dual (§2.4: the compare row calls narrow "stack")', async () => {
    const real = window.matchMedia
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query.includes('max-width: 1023px)'),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }))
    try {
      const w = mountDual({
        pair: PAIRS[0],
        baseResult: nameRow('b-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
        currentResult: nameRow('c-nf', 'case-nf', 'test case-nf', 'demo#case-nf'),
      })
      await flushPromises()
      expect(w.find('[data-testid="dual-tabs"]').exists()).toBe(false)
      expect(w.find('.dr-panes').classes()).toContain('dr-panes-stacked')
      expect(w.find('[data-testid="dual-col-current"]').classes()).not.toContain('dr-col-hidden')
      w.unmount()
    } finally {
      window.matchMedia = real
    }
  })
})

// --- the page wiring -------------------------------------------------------------------

describe('the compare page side by side (S3 wiring)', () => {
  it('diff stays the default; Side by side is one ?mode= switch away — the list NEVER unmounts', async () => {
    const { w, router } = await mountView()
    expect(w.find('[data-testid="compare-split"]').exists()).toBe(true)
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(false)
    await w.find('[data-testid="compare-mode-dual"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBe('dual')
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(true)
    // the list dedup (the owner's ask): ONE change list, in BOTH modes
    expect(w.find('[data-testid="compare-change-list"]').exists()).toBe(true)
    expect(w.find('[data-testid="compare-split"]').exists()).toBe(true)
    await w.find('[data-testid="compare-mode-diff"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBeUndefined()
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(false)
    expect(w.find('[data-testid="compare-change-list"]').exists()).toBe(true)
    w.unmount()
  })

  it('side by side mounts NO embedded test list (details only)', async () => {
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    expect(w.findAllComponents({ name: 'ComposedResultDetail' })).toHaveLength(2)
    expect(w.find('[data-testid="pane-list"]').exists()).toBe(false)
    expect(w.find('[data-testid="tree-stub"]').exists()).toBe(false)
    // the ONE list is the compare change list
    expect(w.find('[data-testid="compare-change-list"]').exists()).toBe(true)
    w.unmount()
  })

  it('landing with no hash auto-selects the first changed pair (friction 1)', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-nf')
    expect(w.find('[data-testid="cmp-pair-case-nf"]').classes()).toContain('selected')
    expect(w.find('[data-testid="pair-header"]').text()).toContain('test case-nf')
    w.unmount()
  })

  it('a list pick in dual mode lands through the #caseId channel: both columns show the case', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    await w.find('[data-testid="cmp-pair-case-cc"]').trigger('click')
    await settle()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-cc')
    expect(w.find('[data-testid="dual-col-base"] .detail-stub').text()).toBe('b-cc')
    expect(w.find('[data-testid="dual-col-current"] .detail-stub').text()).toBe('c-cc')
    // dual mode never fetches the diff pane's pair docs (the columns'
    // details own their fetches)
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/document') && String(u).includes('b-cc'))).toBe(false)
    // back to Diff mode: the same pair's docs load for the diff pane
    await w.find('[data-testid="compare-mode-diff"]').trigger('click')
    await settle()
    expect(apiMock.mock.calls.some(([u]) => String(u).includes('/document') && String(u).includes('c-cc'))).toBe(true)
    w.unmount()
  })

  it('a one-sided pair renders the counterpart empty state on the missing side', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual#case-add`)
    await settle()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-add')
    expect(w.find('[data-testid="pane-counterpart-base"]').exists()).toBe(true)
    expect(w.find('[data-testid="dual-col-current"] .detail-stub').text()).toBe('c-add')
    w.unmount()
  })

  it('the delta strip filters IN dual mode (no jump to Diff: the list is right there)', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual`)
    await w.find('[data-testid="cmp-delta-added"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBe('dual')
    expect(w.find('[data-testid="dual-report"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-delta-added"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="cmp-pair-case-add"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-pair-case-nf"]').exists()).toBe(false)
    w.unmount()
  })

  it('the shared PairHeader carries the pager in BOTH modes; ←/→ walk from it', async () => {
    const { w, router } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual#case-nf`)
    await settle()
    expect(w.find('[data-testid="cmp-pair-pos"]').text()).toBe('1 / 2')
    w.find('[data-testid="pair-header"]').element.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
    )
    await settle()
    expect(decodeURIComponent(router.currentRoute.value.hash)).toBe('#case-cc')
    // the same header carries the Diff mode pager too
    await w.find('[data-testid="compare-mode-diff"]').trigger('click')
    await settle()
    expect(w.find('[data-testid="pair-header"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-pair-pos"]').text()).toBe('2 / 2')
    w.unmount()
  })

  it('a stale deep link shows the honest missing state in dual mode too', async () => {
    const { w } = await mountView(`/spaces/general/projects/${PROJECT}/testruns/${CUR}/compare?mode=dual#case-deep`)
    await settle()
    const missing = w.find('[data-testid="cmp-selection-missing"]')
    expect(missing.exists()).toBe(true)
    expect(missing.text()).toContain('not in this pairing')
    w.unmount()
  })
})
