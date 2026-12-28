/**
 * caseShellParity (openspec fix-case-view-parity, THE A2 GATE): the
 * spec suite the sonnet review demanded — task 6 was ticked with NO
 * vitest covering the new work. This file pins the SHELL LAWS:
 *
 *  - THE SPLIT: the shared useSplitWidth model (bounds 240..560 with
 *    the 280 detail floor, ←/→ ±32px, Home/End, release-persist,
 *    reset-forgets-the-stored-pick) on the shared SplitDivider
 *  - OVERVIEW WHEN NOTHING SELECTED: the right pane is never blank;
 *    the Overview button clears the selection at wide
 *  - THE HONEST WINDOW: "over the first N of M" header, the Total
 *    badge's "N of M" (the stepper's denominator agrees), failing
 *    rows selecting into the split
 *  - THE FILTER COMPOSITION: the status pills AND into the fetch
 *    filter with their OWN parens (the A1 regression: a bare
 *    =in=a,b parses as top-level OR and the server 400s)
 *  - the fix-round UX laws: no half-width names (P0-1's spacers are
 *    gone), the grouping select (P1-4), the right toolbar's ⤢+⧉ in
 *    BOTH states (P1-5), the filtered qualifier (A5)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { usePrefsStore } from '@/stores/prefs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

// the overview's donut is the SHARED StatusDonut (echarts) — the
// canvas is opaque to jsdom; stub the chart core (the runOverviewTrend
// spec's own pattern) and assert on the DOM around it
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup() {
      return () => h('div', { class: 'chart-stub', 'data-testid': 'case-overview-donut' })
    },
  })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' } },
  }
})

const { routeState, replaceMock, pushMock } = await vi.hoisted(async () => {
  const { reactive } = await import('vue')
  const routeState = reactive({
    params: { project: 'p1' } as Record<string, string>,
    query: {} as Record<string, string>,
  })
  // the real router writes the replaced query BACK into route.query —
  // the reactive mock mirrors that so toggle SEQUENCES compose like
  // the app (the computed statusSet re-reads it live)
  const replaceMock = vi.fn((to: { query: Record<string, string | undefined> }) => {
    for (const [k, v] of Object.entries(to.query)) {
      if (v === undefined || v === '') delete routeState.query[k]
      else routeState.query[k] = String(v)
    }
  })
  return { routeState, replaceMock, pushMock: vi.fn() }
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ push: pushMock, replace: replaceMock }),
}))

import CasesView from '@/views/CasesView.vue'
import CaseOverview from '@/components/case/CaseOverview.vue'
import type { CaseItem } from '@/api/types'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

/** CaseOverview's source, for the heading-level pin (the fix round's P2-13) */
const OVERVIEW_SRC = readFileSync(join(import.meta.dirname, '../src/components/case/CaseOverview.vue'), 'utf8')

const now = Date.now()

function caseItem(id: string, name: string, over: Partial<CaseItem> = {}): CaseItem {
  return {
    id,
    stableKey: 'sk-' + id,
    keyKind: 'full-name-hash',
    firstSeen: now - 9999,
    runs: 3,
    flaky: false,
    muted: false,
    lastSeen: now - 1000,
    currentStatus: 'passed',
    name,
    fullName: `com.example.Suite.${name}`,
    ...over,
  } as CaseItem
}

function envelope(data: CaseItem[], total = data.length): { data: CaseItem[]; page: Record<string, number> } {
  return { data, page: { total, stale_after_days: 30 } }
}

function routeApi(match: RegExp, payload: unknown) {
  apiMock.mockImplementation((url: string) => {
    if (match.test(url)) return Promise.resolve(payload)
    return Promise.resolve({ data: [], page: { total: 0 } })
  })
}

/** the Case health ring's accessible sentence: the ring is role=img
 *  inside the overview pane and its aria-label is the caller's
 *  `summary` (CaseOverview's `donutAria`) */
function ringSentence(w: ReturnType<typeof mount>): string {
  const ring = w.find('[data-testid="case-overview-pane"] .donut-wrap[role="img"]')
  expect(ring.exists(), 'the Case health ring inside the overview pane').toBe(true)
  return ring.attributes('aria-label') ?? ''
}

/** the counts the sentence names, by status: a status the sentence does
 *  not name is ABSENT (P7's pins read that absence — never a 0) */
const SENTENCE_STATUSES = ['passed', 'failed', 'broken', 'skipped', 'unknown'] as const
function namedCounts(sentence: string): Partial<Record<(typeof SENTENCE_STATUSES)[number], number>> {
  const out: Partial<Record<(typeof SENTENCE_STATUSES)[number], number>> = {}
  for (const m of sentence.matchAll(/(\d+) (passed|failed|broken|skipped|unknown)/g)) out[m[2] as (typeof SENTENCE_STATUSES)[number]] = Number(m[1])
  return out
}

/** the sentence after its head ("N% of the loaded … cases currently
 *  passing: "): the counts list alone, where the unknown clause rides */
function sentenceTail(sentence: string): string {
  const head = 'currently passing: '
  const at = sentence.indexOf(head)
  return at < 0 ? sentence : sentence.slice(at + head.length)
}

/** the filter param of the most recent /testcases fetch (children also
 *  call other endpoints; assert on OUR surface's call) */
function fetchedFilter(): string | undefined {
  const call = [...apiMock.mock.calls]
    .reverse()
    .find((c) => String(c[0]).includes('/testcases?') || String(c[0]).endsWith('/testcases'))
  return (call?.[1] as { params?: { filter?: string } } | undefined)?.params?.filter
}

/** jsdom's window: 1024 wide → the split default is 340, the max 560.
 *  The stored pick is the DEVICE PREF `split.case` in the prefs store's
 *  device bucket (add-settings-redesign R1), no longer the legacy
 *  `tor.case.listWidth` localStorage key: fix-web-red-set rows 68 to 70
 *  seeded and read the legacy key the product stopped reading. The
 *  bucket is read and written the way the product does. */
const SPLIT_PREF = 'split.case'
const DEVICE_BUCKET = 'testorama.prefs.v1:device'

/** the stored pick, as the product stores it (a number), or null */
function storedPick(): number | null {
  const raw = localStorage.getItem(DEVICE_BUCKET)
  if (!raw) return null
  const v = (JSON.parse(raw) as { values?: Record<string, unknown> }).values?.[SPLIT_PREF]
  return typeof v === 'number' ? v : null
}
/** seed the device bucket the way the product writes it, then re-point
 *  the store at it (the boot snapshot froze at import) */
function seedPick(px: number) {
  localStorage.setItem(DEVICE_BUCKET, JSON.stringify({ v: 1, values: { [SPLIT_PREF]: px }, pending: {} }))
  usePrefsStore().reboot()
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  routeState.query = {}
  routeState.params = { project: 'p1' }
  replaceMock.mockClear()
  pushMock.mockClear()
  localStorage.removeItem(DEVICE_BUCKET)
})

afterEach(() => {
  vi.restoreAllMocks()
  localStorage.removeItem(DEVICE_BUCKET)
})

describe('the split (the shared useSplitWidth model, the report\'s law)', () => {
  // LIFTED (add-ui-page-anatomy task 3.A2, fix-web-red-set row 68): the
  // product was right; the row read the legacy localStorage key
  it('the divider wears the bounds triad; ←/→ step ±32px, Home/End the bounds, keys persist', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    const div = w.find('[data-testid="cases-split"]')
    expect(div.exists()).toBe(true)
    expect(div.attributes('role')).toBe('separator')
    expect(Number(div.attributes('aria-valuemin'))).toBe(240)
    expect(Number(div.attributes('aria-valuemax'))).toBe(560)
    // the default follows the pane: clamp(340, 30% of 1024, 460) = 340
    const start = Number(div.attributes('aria-valuenow'))
    expect(start).toBe(340)
    await div.trigger('keydown', { key: 'ArrowRight' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start + 32)
    await div.trigger('keydown', { key: 'ArrowLeft' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(start)
    // discrete keys are one committed intent each — persisted per press
    expect(storedPick()).toBe(start)
    await div.trigger('keydown', { key: 'Home' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(240)
    await div.trigger('keydown', { key: 'End' })
    expect(Number(div.attributes('aria-valuenow'))).toBe(560)
    w.unmount()
  })

  // LIFTED (add-ui-page-anatomy task 3.A2, fix-web-red-set row 69): the
  // product was right; the row read the legacy localStorage key
  it('a pointer drag persists on RELEASE only; the stored pick survives a remount', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView, { attachTo: document.body })
    await flushPromises()
    const el = w.find('[data-testid="cases-split"]').element
    el.dispatchEvent(new MouseEvent('pointerdown', { clientX: 480, bubbles: true }))
    await Promise.resolve()
    // a drag position lands immediately (grab-anywhere) but NEVER persists
    expect(Number(w.find('[data-testid="cases-split"]').attributes('aria-valuenow'))).toBe(480)
    expect(storedPick()).toBeNull()
    el.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    await Promise.resolve()
    expect(storedPick()).toBe(480)
    w.unmount()

    // the stored pick survives the remount (clamped into today's bounds)
    const w2 = mount(CasesView)
    await flushPromises()
    expect(Number(w2.find('[data-testid="cases-split"]').attributes('aria-valuenow'))).toBe(480)
    w2.unmount()
  })

  // LIFTED (add-ui-page-anatomy task 3.A2, fix-web-red-set row 70): the
  // product was right; the row seeded the legacy localStorage key
  it('double-click resets to the default AND FORGETS the stored pick (it follows the pane again)', async () => {
    seedPick(480)
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    const div = w.find('[data-testid="cases-split"]')
    expect(Number(div.attributes('aria-valuenow'))).toBe(480)
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(340)
    // the pick is GONE — the old behavior persisted the numeric default
    expect(storedPick()).toBeNull()
    // unwritten, the default keeps following the pane: widen the window
    // and the width re-derives (460 at 1600)
    const vw = window.innerWidth
    window.innerWidth = 1600
    window.dispatchEvent(new Event('resize'))
    await div.trigger('dblclick')
    expect(Number(div.attributes('aria-valuenow'))).toBe(460)
    window.innerWidth = vw
    window.dispatchEvent(new Event('resize'))
    w.unmount()
  })
})

describe('overview when nothing selected (the owner\'s ask)', () => {
  it('the right pane wears the overview, never a blank; Overview clears the selection at wide', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    // no ?case= → the overview pane renders, no detail
    expect(w.find('[data-testid="case-overview-pane"]').exists()).toBe(true)
    expect(w.find('[data-testid="cases-fullsize"]').exists()).toBe(true)
    // with a selection the Overview verb clears it (the report's law)
    routeState.query = { case: 'c1' }
    await w.find('[data-testid="cases-overview-btn"]').trigger('click')
    expect(replaceMock).toHaveBeenCalled()
    expect(replaceMock.mock.calls.at(-1)![0].query.case).toBeUndefined()
    w.unmount()
  })

  it('the honest window: the counts row is SERVER-TRUE, the "N of M" ride the meta line (add-web-scale)', async () => {
    // TRUE TOTALS: the counters endpoint answers the whole match set;
    // the list mock stays at 2 loaded of 9,000 (a walk the mock never
    // finishes) — the badges must read the SERVER numbers, not the
    // loaded window's sums
    apiMock.mockImplementation((url: string) => {
      if (/\/testcases\/counters/.test(String(url)))
        return Promise.resolve({ data: { total: 9_000, failed: 900, broken: 100, passed: 7_800, skipped: 200, unknown: 0 } })
      if (/\/testcases(\?|$)/.test(String(url)))
        return Promise.resolve(envelope([caseItem('c1', 'login'), caseItem('c2', 'logout')], 9_000))
      return Promise.resolve({ data: [], page: { total: 0 } })
    })
    const w = mount(CasesView)
    await flushPromises()
    // the overview header names the window honestly (its own law)
    expect(w.find('[data-testid="case-overview-pane"]').text()).toContain('over the first 2 of 9,000')
    // the Total badge is the SERVER total — never "2 of 9,000"
    expect(w.find('[data-testid="case-status-total"]').text()).toContain('9,000')
    expect(w.find('[data-testid="case-status-total"]').text()).not.toContain('2 of')
    // the per-status badges read the histogram, not the loaded rows
    // (2 loaded passed rows ≠ 7,800 server-true passed)
    expect(w.find('[data-testid="case-status-passed"]').text()).toContain('7,800')
    w.unmount()
    // the stepper still walks the LOADED window: 2 rows → "1 / 2"
    routeState.query = { case: 'c1' }
    const w2 = mount(CasesView)
    await flushPromises()
    const pager = w2.find('[data-testid="cases-pager-pos"]')
    expect(pager.exists()).toBe(true)
    expect(pager.text()).toContain('1 / 2')
    w2.unmount()
  })

  // P7 (fix-donut-tie-order design 3; the spec's ADDED requirement, "The
  // ring's accessible sentence names every painted count"): the Case
  // health ring paints the unknown slice (`:unknown` reaches it), so its
  // sentence names the unknown count beside the four, and the counts it
  // names sum to the window. opus's A-2: the landed sentence named four
  // of the five painted (21 of 42 on the demo). A case with no known
  // status is the window's unknown (CaseOverview's `counts` census).
  it('P7: the ring\'s sentence names the unknown count beside the four, and the named counts sum to the window (k > 0)', async () => {
    // k = 2 unknown of 6
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login'),
        caseItem('c2', 'logout', { currentStatus: 'failed' }),
        caseItem('c3', 'checkout', { currentStatus: 'broken' }),
        caseItem('c4', 'refund', { currentStatus: 'skipped' }),
        // never ran, or a status outside the census: no currentStatus
        caseItem('c5', 'fresh case', { currentStatus: undefined }),
        caseItem('c6', 'another fresh case', { currentStatus: undefined }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    // three readings in ONE comparison, so a red names every line the
    // mutant moves: the `k unknown` clause at the sentence's tail, the
    // count it names, and the sum over the five statuses (a dropped clause
    // reads N − k)
    const sentence = ringSentence(w)
    const named = namedCounts(sentence)
    const sum = SENTENCE_STATUSES.reduce((s, status) => s + (named[status] ?? 0), 0)
    expect(
      { tail: sentenceTail(sentence), unknown: named.unknown, sum },
      'the sentence names the unknown count beside the four, and the named counts sum to the window',
    ).toEqual({ tail: '1 passed, 1 failed, 1 broken, 1 skipped, 2 unknown', unknown: 2, sum: 6 })
    w.unmount()
  })

  it('P7: a window with no unknown cases carries no unknown clause (the landed four-count sentence, verbatim)', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login'),
        caseItem('c2', 'logout', { currentStatus: 'failed' }),
        caseItem('c3', 'checkout', { currentStatus: 'skipped' }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    // anchored at the tail: an appended `0 unknown` clause reds the tail AND
    // the named map in one diff
    const sentence = ringSentence(w)
    expect({ tail: sentenceTail(sentence), named: namedCounts(sentence) }, 'the four counts, and nothing after them').toEqual({
      tail: '1 passed, 1 failed, 0 broken, 1 skipped',
      named: { passed: 1, failed: 1, broken: 0, skipped: 1 },
    })
    w.unmount()
  })

  it('the failing rows select into the split (one click from the overview)', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login', { currentStatus: 'failed' }),
        caseItem('c2', 'logout', { currentStatus: 'passed' }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    // A4: the attention list keeps its OWN newest-first order
    const rows = w.findAll('[class*="attn-row"]')
    expect(rows).toHaveLength(1)
    await rows[0].trigger('click')
    expect(replaceMock.mock.calls.at(-1)![0].query.case).toBe('c1')
    w.unmount()
  })

  it('the filtered qualifier rides the overview when any filter narrows the window (A5)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login', { currentStatus: 'failed' })]))
    routeState.query = { failing: '1' }
    const w = mount(CasesView)
    await flushPromises()
    // the pane head is TorPaneHeader level 2 (add-ui-page-anatomy
    // task 3.A2, D2): its meta line carries the window's own facts
    const meta = w.find('[data-testid="case-overview-pane"] [data-testid="tor-pane-header-count"]')
    expect(meta.exists()).toBe(true)
    expect(meta.text()).toContain('matching cases only')
    w.unmount()
  })
})

describe('the filter composition (the A1 regression + the pill law)', () => {
  it('TWO statuses compose with their own parens — the bare list 400s (A1)', async () => {
    routeApi(/\/testcases$/, envelope([]))
    routeState.query = { status: 'failed,skipped' }
    const w = mount(CasesView)
    await flushPromises()
    // the parens make the comma a list separator; WITHOUT them the
    // grammar reads top-level OR and the second word is no value
    expect(fetchedFilter()).toBe('current_status=in=(failed,skipped)')
    w.unmount()
  })

  it('toggling two status buttons writes one structured ?status= key', async () => {
    routeApi(
      /\/testcases$/,
      envelope([
        caseItem('c1', 'login', { currentStatus: 'failed' }),
        caseItem('c2', 'logout', { currentStatus: 'broken' }),
      ]),
    )
    const w = mount(CasesView)
    await flushPromises()
    await w.find('[data-testid="case-status-failed"]').trigger('click')
    let q = replaceMock.mock.calls.at(-1)![0].query
    expect(q.status).toBe('failed')
    // the query key composes with the second toggle
    routeState.query = { status: 'failed' }
    await w.find('[data-testid="case-status-broken"]').trigger('click')
    q = replaceMock.mock.calls.at(-1)![0].query
    expect(q.status).toBe('failed,broken')
    w.unmount()
  })

  it('a typed base filter keeps its parens under the status AND', async () => {
    routeApi(/\/testcases$/, envelope([]))
    routeState.query = { filter: 'name==Login', status: 'failed,broken' }
    const w = mount(CasesView)
    await flushPromises()
    expect(fetchedFilter()).toBe('(name==Login);current_status=in=(failed,broken)')
    w.unmount()
  })
})

describe('the fix-round UX laws', () => {
  it('P0-1: no half-width names — the spacer is GONE, the main takes the free space', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    expect(w.find('.flex-spacer').exists()).toBe(false)
    // the row's title is the flexible member of its line (TorListRow's
    // title part, add-ui-page-anatomy task 3.A2: flex 1 1 auto)
    const main = w.find('[data-case-row="c1"] .tor-list-row-title')
    expect(main.exists()).toBe(true)
    w.unmount()
  })

  it("P9: the ONE Group by control — TorGroupLevels on the surface's own dimension, the grammar mapped onto ?view=tree (unify-defects-runs-look, 3.3)", async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    const sel = w.find('[data-testid="cases-grouping"]')
    expect(sel.exists(), 'the quick slot holds the one control').toBe(true)
    expect(sel.attributes('role')).toBe('group')
    expect(sel.attributes('aria-label'), 'zero levels read the flat list').toBe('Group by: None')
    expect(w.find('[data-testid="cases-tree"]').exists()).toBe(false)
    // the pick: the add picker lists Package and No grouping alone
    await w.find('[data-testid="cases-grouping-add"]').trigger('click')
    await flushPromises()
    const labels = [...document.querySelectorAll('[data-testid="cases-grouping-add-list"] .tgp-name')].map((n) => n.textContent)
    expect(labels).toEqual(['No grouping', 'Package'])
    ;(document.querySelector('[data-testid="cases-grouping-add-field-package"]') as HTMLElement).click()
    await flushPromises()
    // one navigation writes the structured view key (the host's own law)
    expect(replaceMock.mock.calls.at(-1)![0].query.view).toBe('tree')
    w.unmount()
    // and the tree view renders under ?view=tree: the chip reads the
    // pick, the ceiling of one leaves no add button, and removing the
    // level returns the flat list
    routeState.query = { view: 'tree' }
    const w2 = mount(CasesView)
    await flushPromises()
    expect(w2.find('[data-testid="cases-tree"]').exists()).toBe(true)
    expect(w2.find('[data-testid="cases-grouping"]').attributes('aria-label')).toBe('Group by: Package')
    expect(w2.find('[data-testid="cases-grouping-0"]').exists()).toBe(true)
    expect(w2.find('[data-testid="cases-grouping-add"]').exists(), 'no add button at one level (the ceiling)').toBe(false)
    await w2.find('[data-testid="cases-grouping-remove-0"]').trigger('click')
    await flushPromises()
    expect(replaceMock.mock.calls.at(-1)![0].query.view).toBeUndefined()
    w2.unmount()
  })

  it('P1-5: the right toolbar keeps ⤢ + ⧉ in BOTH states (disabled over the overview)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    // empty state: never an empty strip — both verbs visible, disabled
    const full = w.find('[data-testid="cases-fullsize"]')
    const ext = w.find('[data-testid="cases-external"]')
    expect(full.exists()).toBe(true)
    expect(ext.exists()).toBe(true)
    expect(full.attributes('disabled')).toBeDefined()
    expect(ext.attributes('disabled')).toBeDefined()
    w.unmount()
    // selected: enabled, and ⤢ opens the FULLSCREEN rung (S5, §7.8
    // rung 5): a TorFullscreen artifact whose open state IS ?fs=case:
    // <id> — open PUSHES, Back or the ✕ closes it staying on the split
    routeState.query = { case: 'c1' }
    const w2 = mount(CasesView, { attachTo: document.body })
    await flushPromises()
    expect(w2.find('[data-testid="cases-fullsize"]').attributes('disabled')).toBeUndefined()
    await w2.find('[data-testid="cases-fullsize"]').trigger('click')
    await flushPromises()
    const pushed = pushMock.mock.calls.at(-1)?.[0]
    expect(pushed?.query?.fs).toBe(`case:c1`)
    w2.unmount()
    document.body.innerHTML = ''
    w2.unmount()
  })
})

describe('the fix round of the anatomy lane (the opus UI review of record, round 1)', () => {
  it('P1-1: the case row HANGS: the status and the index are the lead over both lines, the name and the fn: line share one x, the row is the primitive\'s', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    const row = w.get('[data-case-row="c1"]')
    expect(row.classes()).toContain('tor-list-row-hang')
    const lead = row.get('.tor-list-row-lead')
    expect(lead.find('.tor-list-row-status').exists()).toBe(true)
    expect(lead.find('.tor-list-row-id').exists()).toBe(true)
    expect(lead.find('.tor-list-row-title').exists()).toBe(false)
    // line 1 is the name alone; line 2 the fn: line and the counts
    const lines = row.findAll('.tor-list-row-line').map((l) => l.findAll('.tor-list-row-part').map((p) => p.classes().find((c) => /^tor-list-row-(?:title|meta|counts)$/.test(c))))
    expect(lines).toEqual([['tor-list-row-title'], ['tor-list-row-meta', 'tor-list-row-counts']])
    w.unmount()
  })

  it('P2-9: the index is out of the row\'s accessible name (a hidden descendant is skipped when the part is walked)', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    expect(w.get('[data-case-row="c1"] .tor-list-row-id [aria-hidden="true"]').text()).toBe('1')
    w.unmount()
  })

  it('P2-13: the Overview\'s card headings are h3 under the pane\'s h2, and BOTH heading rules moved with them (the summary card centres its children: its heading keeps its start alignment)', () => {
    const template = OVERVIEW_SRC.slice(OVERVIEW_SRC.indexOf('<template>'), OVERVIEW_SRC.indexOf('</template>\n\n<style') > 0 ? OVERVIEW_SRC.indexOf('</template>\n\n<style') : undefined)
    expect(template).not.toMatch(/<h2[\s>]/)
    expect(template).toMatch(/<h3>Case health<\/h3>/)
    expect(template).toMatch(/<h3>Needs attention<\/h3>/)
    // the two rules: the card's heading typography, and the summary's start alignment
    expect(OVERVIEW_SRC).toMatch(/\.ov-card h3\s*\{[^}]*font-size:\s*var\(--tor-text-base\)/)
    expect(OVERVIEW_SRC).toMatch(/\.ov-summary h3\s*\{\s*align-self:\s*flex-start;/)
    expect(OVERVIEW_SRC).not.toMatch(/\.ov-(?:card|summary) h2/)
  })

  it('the tree\'s fold caret turns on a REAL box: a folded branch\'s wrapper carries the class, never the icon root (B1\'s law; found in the fix round\'s tree pair)', async () => {
    // two cases under one package: a lone case's chain collapses to one leaf
    routeApi(/\/testcases$/, envelope([
      caseItem('c1', 'login', { fullName: 'com.journey.v3.ListTest.login' }),
      caseItem('c2', 'logout', { fullName: 'com.journey.v3.ListTest.logout' }),
    ]))
    routeState.query = { view: 'tree' }
    const w = mount(CasesView)
    await flushPromises()
    const first = w.get('[data-testid="cases-tree"] .tor-list-row.group')
    const caret = first.get('.row-caret')
    // a wrapper of its own around the icon, so the rotation has a box
    expect(caret.element.tagName).toBe('SPAN')
    expect(caret.find('.tor-icon-allure, svg').exists()).toBe(true)
    expect(caret.classes()).not.toContain('folded')
    expect(first.get('.crow-open').attributes('aria-expanded')).toBe('true')
    await first.get('.crow-open').trigger('click')
    await flushPromises()
    expect(w.get('[data-testid="cases-tree"] .tor-list-row.group .row-caret').classes()).toContain('folded')
    expect(w.get('[data-testid="cases-tree"] .tor-list-row.group .crow-open').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('P1-2: the copy rulings (design 5): the quick filters are button labels in sentence case, the report\'s word where the concept is shared', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    expect(w.get('[data-testid="pill-failing"]').text()).toBe('Failures')
    expect(w.get('[data-testid="pill-flaky"]').text()).toBe('Flaky')
    expect(w.get('[data-testid="pill-muted"]').text()).toBe('Muted')
    w.unmount()
  })

  it('P1-2: "Show hidden" is one toggle shape: the label never flips, the state rides aria-pressed', async () => {
    routeApi(/\/testcases$/, envelope([caseItem('c1', 'login')]))
    const w = mount(CasesView)
    await flushPromises()
    const toggle = w.get('[data-testid="cases-show-hidden"]')
    expect(toggle.text()).toBe('Show hidden')
    expect(toggle.attributes('aria-pressed')).toBe('false')
    await toggle.trigger('click')
    await flushPromises()
    expect(routeState.query.show).toBe('hidden')
    const on = w.get('[data-testid="cases-show-hidden"]')
    expect(on.text()).toBe('Show hidden')
    expect(on.attributes('aria-pressed')).toBe('true')
    w.unmount()
  })

  it('P1-2: the empty titles write "test cases" in two words ("No test cases yet"; the filtered variant likewise)', async () => {
    routeApi(/\/testcases$/, envelope([]))
    const w = mount(CasesView)
    await flushPromises()
    expect(w.get('.state-title').text()).toBe('No test cases yet')
    w.unmount()
    routeState.query = { failing: '1' }
    const w2 = mount(CasesView)
    await flushPromises()
    expect(w2.get('.state-title').text()).toBe('No test cases match these filters')
    w2.unmount()
  })
})

describe('the second fix round of the anatomy lane (the opus UI review of record, round 2)', () => {
  it('P1: the flaky glyph rides the COUNTS, never the lead (Allure\'s TreeItemInfo order: the trailing info, first beside the duration), in both windows: a flaky row\'s lead is the status and the index alone, so its name column is its neighbours\'', async () => {
    routeApi(/\/testcases$/, envelope([
      caseItem('c1', 'login', { fullName: 'com.journey.v3.ListTest.login' }),
      caseItem('c2', 'retried', { fullName: 'com.journey.v3.ListTest.retried', flaky: true }),
    ]))
    // the flat window
    const w = mount(CasesView)
    await flushPromises()
    const flat = w.get('[data-case-row="c2"]')
    expect(flat.find('.tor-list-row-lead .leaf-marker').exists()).toBe(false)
    const flatCounts = flat.get('.tor-list-row-counts')
    const flatMarker = flatCounts.get('.leaf-marker.flaky')
    // the FIRST child of the counts, ahead of "N runs · ago" (TreeItemInfo's order)
    expect(flatCounts.element.firstElementChild).toBe(flatMarker.element)
    expect(flatCounts.text()).toMatch(/^\d+ runs? · /)
    expect(flatMarker.attributes('title')).toMatch(/^Flaky/)
    // the 12px icon kept: Allure's mark (lineIconBomb2), aria-hidden
    expect(flatMarker.find('svg[aria-hidden="true"]').exists()).toBe(true)
    w.unmount()
    // the tree window: the leaf (no index) likewise
    routeState.query = { view: 'tree' }
    const w2 = mount(CasesView)
    await flushPromises()
    const leaf = w2.get('[data-testid="cases-tree"] [data-case-row="c2"]')
    expect(leaf.find('.tor-list-row-lead .leaf-marker').exists()).toBe(false)
    const leafCounts = leaf.get('.tor-list-row-counts')
    expect(leafCounts.element.firstElementChild).toBe(leafCounts.get('.leaf-marker.flaky').element)
    expect(leafCounts.get('.leaf-marker.flaky').attributes('title')).toMatch(/^Flaky/)
    w2.unmount()
  })
})

// openspec fix-loading-states R1: a pending overview states nothing, whatever
// its host still holds (a project switch keeps the former project's rows)
describe('the overview while its list is unread', () => {
  it('pending: the head carries no filtered qualifier, no window and no age', () => {
    const props = { cases: [caseItem('c1', 'login', { lastSeen: now })], total: 37, staleDays: 30, filtered: true }
    const read = mount(CaseOverview, { props })
    expect(read.get('.ov-head').text()).toContain('matching cases only')
    read.unmount()
    const w = mount(CaseOverview, { props: { ...props, pending: true } })
    expect(w.get('.ov-head').text()).toBe('Overview')
    w.unmount()
  })
})
