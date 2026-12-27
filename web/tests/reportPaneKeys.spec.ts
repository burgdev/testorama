/**
 * THE WIDE PANE's TITLED KEYS ACT FROM THE PANE, AND A STEP NEVER CLOSES THE
 * SHEET (openspec fix-phone-tier-report-and-picker-defects, design 4).
 *
 * THE FINDING (measured on the tip, cont/item4-pane-keys): at 1440 and 1024,
 * both themes, the Defects detail's bar promised "Previous row (←)", "Next
 * row (→)", "Close the detail (Esc)" and "Full size: the whole content area
 * (Shift+F)"; 80 presses (the four keys in two postures: focus on the picked
 * row, focus on the pane's close verb) did nothing — the pane's one keydown
 * guarded on the selected test alone (`if (!selected.value) return`), and
 * DefectView owns no pane keydown in this mount. FOUND ON THE WAY, the same
 * class at the sheet tier: a step applied the image BEFORE its replace while
 * the sheet's gate wants image and URL to agree, so the layer POPPED and
 * RE-PUSHED at every step (two roots, the leave/enter motion re-run, focus
 * fallen to the new root): the arrow after a step was dead until another tap
 * into the body.
 *
 *   the keys   while the defect detail owns the wide plane: ← → step the pick
 *              (replacing), Escape runs the close ladder (full width first,
 *              then the dismissal), Shift+F toggles the full width; the
 *              guard (a field or a tab strip keeps its arrows, a consumed
 *              Escape never reaches the ladder); a test selected keeps the
 *              test pager's law unedited
 *   the gate   below wide, ONE sheet element and ONE layer root across the
 *              steps (the pager's Next and the arrows from the sheet's
 *              frame), the focus kept where the step found it
 *
 * THE WORLD is reportDefectsSheet.spec.ts's: run l1, three results (ra, rb,
 * rc), two defects (dfc_1, dfc_2) and one pending suggestion (sug_1); the
 * unified list is [dfc_1, dfc_2, sug_1], the DISPLAYED list sorts Updated
 * desc: [dfc_1, sug_1, dfc_2] — a step from dfc_1 goes to sug_1, then dfc_2.
 * jsdom computes no media queries (stubbed MediaQueryLists, the
 * reportDetailSheet.spec.ts pattern); RETURNED, the engine's: on a POINTER
 * open the sheet's focus rests on the layer root (layers.ts: "on open the
 * layer's container receives focus") — the journey taps into the body first.
 *
 * THE FOCUS AFTER A KIND-CROSSING STEP IS A FACT THE PANE PUBLISHES BEHIND ITS
 * OWN POLL (fix-test-mechanics-batch-7): on a suggestion → defect step the
 * bar is re-created behind the detail's fetch and the pane puts the focus
 * back on its close verb from `restorePaneFocus`'s poll (TestRunReportView.vue:
 * a failed first attempt, then a 25 ms tick; measured on 2026-12-16: the bar
 * mounts 54 to 57 ms after the key on a loaded box, the tick lands 10 to
 * 11 ms after it, and that was 4 to 11 ms before `settle()` returned).
 * `settle()` (one macrotask hop and two flushes) is a fixed delay, not a
 * wait on that fact: which of the two ends first is decided by how fast the
 * step renders, and on main's push CI the delay ended first (the fifth
 * press read the body). So the cells WAIT for the focus (the shared helper)
 * after each step and never read it behind a fixed number of hops.
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the report's tree and detail reads go through swrApi (lib/reportCache.ts),
// which builds its cache key with the client's own buildUrl: the mock keeps
// the real one
vi.mock('@/api/client', async () => ({
  buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob(['ci log body'])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
// jsdom has no canvas — the overview pane's VChart stubs out
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillRatio: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

vi.spyOn(console, 'error').mockImplementation(() => {})

import { createMemoryHistory, createRouter, type RouterHistory } from 'vue-router'
import { routes } from '@/router/routes'
import { LateDefectView, LateRegistryLane } from '@/components/late/parts'

// these cells read the part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  await LateDefectView.preload()
  await LateRegistryLane.preload()
})
await import('@/views/TestRunsView.vue')
await import('@/views/ReportExternalView.vue')

const TESTRUN = 'l1'
const PROJECT = 'demo'
const RUNS_LIST = `/spaces/general/projects/${PROJECT}/testruns`
const REPORT = `/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`

const run = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'finished', verdict: 'failed',
  externalRef: 'demo-1', title: 'Demo suite',
  createdAt: 100, startedAt: 90, endedAt: 200, resultSeq: 3,
  counters: { passed: 1, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 2 },
  properties: {},
}

const mk = (over: Record<string, unknown>): Record<string, unknown> => ({
  id: 'r0', caseId: 'case-1', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, ...over,
})
const rows = [
  mk({ id: 'ra', caseId: 'case-a', name: 'test_login', status: 'failed' }),
  mk({ id: 'rb', caseId: 'case-b', name: 'test_cart', status: 'passed' }),
  mk({ id: 'rc', caseId: 'case-c', name: 'test_payment', status: 'failed' }),
]

const groupNode = (name: string, failed: number, passed: number) => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = () => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('S', 2, 1)], truncated: false, totalChildren: 1, results: 3,
  },
})
const treeChildren = (node: string) => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: 'S',
    children: rows.map((r) => ({ type: 'result' as const, key: r.id as string, name: r.name as string, path: `${node}/${r.id as string}`, counters: { total: 1, passed: r.status === 'passed' ? 1 : 0, failed: r.status === 'failed' ? 1 : 0, broken: 0, skipped: 0, unknown: 0 }, expandable: false, result: r })),
    truncated: false, totalChildren: rows.length, results: rows.length,
  },
})

interface DefectRow { id: string; title: string; state: string; category: string; updatedAt: number; occurrences: number }
const defect = (id: string, title: string, updatedAt: number, occurrences: number): DefectRow =>
  ({ id, title, state: 'known', category: 'product', updatedAt, occurrences })
const DFC_1 = defect('dfc_1', 'Failed: login matrix', 40, 5)
const DFC_2 = defect('dfc_2', 'Broken: payment rail', 20, 3)
const OCCURRENCES: Record<string, string[]> = { dfc_1: ['ra'], dfc_2: ['rc'] }
const SUG_1 = {
  id: 'sug_1', projectId: PROJECT, kind: 'fingerprint', caseId: 'case-c', resultId: 'rc', category: 'product', state: 'open',
  sampleStatus: 'failed', sampleMessage: 'cart voucher ignored', occurrences: 1, runOccurrences: 1, firstSeenAt: 1, lastSeenAt: 30,
}

/** THE WORLD's globals section (mutable: the re-land probes change it): the
 *  detail envelope carries it, so the attachments reader judges a pick only
 *  once THAT has landed — a gate holds the envelope's answer */
const artifact = (id: string, kind: 'attachment' | 'stdout' | 'stderr', name: string, body?: string) =>
  ({ id, kind, name, mime: 'text/plain', size: 12, source: 'cli', createdAt: 1, ...(body ? { body } : {}) })
const GLOBALS = [artifact('ga3', 'attachment', 'ci-stdout.log'), artifact('ge2', 'stderr', 'stderr', 'warning'), artifact('gs4', 'stdout', 'stdout', 'running')]
let globalsRows: Record<string, unknown>[]
let gateEnvelope: Promise<void> | null = null

const apiMock = vi.mocked((await import('@/api/client')).api)

function mockApi() {
  apiMock.mockReset()
  globalsRows = [...GLOBALS]
  gateEnvelope = null
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (Array.isArray(v)) for (const item of v) eff.searchParams.append(k, String(item))
      else if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      const rid = decodeURIComponent((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? '')
      const row = rows.find((r) => r.id === rid)
      return { id: rid, name: row?.name ?? '', fullName: `test_demo#${row?.name ?? ''}`, status: row?.status ?? 'passed', start: 100, stop: 105, duration: 5, historyId: 'h1', labels: [], groupedLabels: {}, parameters: [], links: [] }
    }
    if (u.includes('/results/tree') && eff.searchParams.get('node')) return treeChildren(eff.searchParams.get('node')!)
    if (u.includes('/results/tree')) return treeRoot()
    if (u.includes('search-index.json')) return []
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/defects/') && u.includes('/occurrences')) {
      const id = u.split('/defects/')[1]!.split('/')[0]
      return { data: (OCCURRENCES[id] ?? []).map((rid, i) => ({ resultId: rid, caseId: `case-${i}`, testrunId: TESTRUN, status: 'failed', createdAt: 10 + i })) }
    }
    // the DETAIL fetch (the full DefectView): the row reshaped as the envelope
    const dm = /\/defects\/(dfc_\w+)$/.exec(eff.pathname)
    if (dm) {
      const d = [DFC_1, DFC_2].find((x) => x.id === dm[1]) ?? { ...DFC_2, id: dm[1]! }
      return { data: { defect: { ...d, projectId: PROJECT, createdBy: 't', createdAt: 1 }, links: [], occurrences: [], mutes: [] } }
    }
    if (eff.pathname.endsWith('/defects')) return { data: [DFC_1, DFC_2], page: { total: 2 } }
    if (u.includes('/triage/queue')) {
      if (!eff.searchParams.get('testrun')) return { data: [], page: { total: 0 } }
      return { data: [SUG_1], page: { total: 1 } }
    }
    if (u.includes('/testcases/') && u.includes('/results')) return { data: [], page: { total: 0 } }
    if (u.includes(`/testruns/${TESTRUN}/results`) && u.includes('api')) {
      const flt = eff.searchParams.get('filter') ?? ''
      if (flt.startsWith('id==')) {
        const rid = flt.slice(4)
        const hit = rows.filter((r) => r.id === rid)
        return { data: hit, page: { total: hit.length } }
      }
      return { data: rows, page: { limit: 500, offset: 0, total: rows.length } }
    }
    if (eff.pathname.endsWith('/testruns')) return { data: [run], page: { total: 1 } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) {
      // THE DETAIL ENVELOPE (add-run-artifacts): the run row under `data`,
      // the globals section under `globals`; the gate holds the whole answer
      if (gateEnvelope) await gateEnvelope
      return { data: run, globals: { counts: { errors: 0, attachments: 1, stdout: 1, stderr: 1, total: globalsRows.length }, artifacts: globalsRows } }
    }
    if (u.includes('/dashboards/data')) return { data: { results: [{ ref: 't', data: [] }] } }
    return { data: [] }
  })
}

/** steerable MediaQueryList stubs (the viewport.spec pattern): the tier is
 *  set BEFORE the mount and flips live with fire() */
function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    }),
    removeEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    }),
    fire(matches: boolean) {
      this.matches = matches
      for (const fn of listeners) fn({ matches })
    },
  }
}

function stubTiers(compact: boolean, narrow: boolean) {
  const c = makeMql(compact)
  const n = makeMql(narrow)
  vi.stubGlobal('matchMedia', vi.fn((query: string) => (query.includes('max-width: 640px)') ? c : n)))
  return { compact: c, narrow: n }
}

/** THE HISTORY, READ (reportDefectsSheet.spec.ts's model): vue-router keeps
 *  its memory queue private, so the probe models the stack from the
 *  history's own three verbs. The writers' table is pinned on lengths: a
 *  push adds one, a replace adds none. */
function trackedHistory() {
  const history: RouterHistory = createMemoryHistory()
  const stack: string[] = []
  let at = -1
  let pushes = 0
  let replaces = 0
  const push = history.push.bind(history)
  const replace = history.replace.bind(history)
  const go = history.go.bind(history)
  history.push = (to, state) => {
    at += 1
    stack.splice(at)
    stack.push(to)
    pushes += 1
    push(to, state)
  }
  history.replace = (to, state) => {
    if (at < 0) at = 0
    stack[at] = to
    replaces += 1
    replace(to, state)
  }
  history.go = (delta, shouldTrigger = true) => {
    at = Math.max(0, Math.min(at + delta, stack.length - 1))
    go(delta, shouldTrigger)
  }
  return {
    history,
    len: () => stack.length,
    pushes: () => pushes,
    replaces: () => replaces,
    reset: () => {
      pushes = 0
      replaces = 0
    },
  }
}

let wrapper: VueWrapper | null = null
async function mountReport(path = REPORT, tracked = trackedHistory()) {
  const router = createRouter({ history: tracked.history, routes })
  await router.push(RUNS_LIST)
  await router.push(path)
  tracked.reset()
  const View = (await import('@/views/TestRunReportView.vue')).default
  wrapper = mount(View, { global: { plugins: [router] }, attachTo: document.body })
  await settle()
  return { w: wrapper, router, tracked }
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** the Defects tab's rows land behind a trailing debounce after run+results
 *  (or at once on the tab click): wait for the WORLD, never a fixed clock */
const waitRows = (w: VueWrapper) =>
  vi.waitFor(
    () => {
      expect(w.find('[data-row-id="dfc_1"]').exists(), 'the defect feed landed').toBe(true)
      expect(w.find('[data-row-id="sug_1"]').exists(), 'the queue feed landed').toBe(true)
    },
    { timeout: 4000, interval: 20 },
  )

/** the compact/narrow sheet, portaled to body; the layer root behind it */
const sheet = () => document.querySelector<HTMLElement>('[data-testid="detail-sheet"]')
const roots = () => document.querySelectorAll('[data-tor-layer]').length
const q = (sel: string) => sheet()?.querySelector(sel) ?? null
/** a key pressed on `el` (inside the pane, or inside the sheet): the event bubbles to the host's keydown */
const press = async (el: Element | null, key: string, opts: KeyboardEventInit = {}) => {
  expect(el, `an element to press ${key} on`).toBeTruthy()
  el!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...opts }))
  await settle()
}
const paneClose = (w: VueWrapper) => w.find('.rp-right [data-testid="defect-close"]').element as HTMLElement | null
const leftAside = (w: VueWrapper) => w.find('.rp-left').element as HTMLElement | null

/** the fact a step leaves: the focus sits inside the wide pane (never fallen
 *  to the body, never on a verb an unmount detached) */
const focusInPane = (w: VueWrapper) => {
  const t = document.activeElement
  return !!t && t !== document.body && w.find('.rp-right').element.contains(t)
}
/** the focus after a step, WAITED (fix-test-mechanics-batch-7; the stable-fact
 *  law): the pane publishes it from its own 25 ms poll once the re-created bar
 *  mounts, so the cell awaits the fact through the shared helper and reads it
 *  after; the clock bounds the wait and is never the oracle */
const awaitPaneFocus = (w: VueWrapper, what: string) => waitForFact(what, () => expect(focusInPane(w)).toBe(true))

beforeEach(() => {
  setActivePinia(createPinia())
  mockApi()
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  sessionStorage.clear()
  vi.unstubAllGlobals()
})

describe('the pane\'s titled keys act FROM THE PANE (wide: the Defects detail owning the plane)', () => {
  it('→ steps to the next row by a REPLACE and ← back (the history\'s length unchanged): the titles\' promise, dead on the tip (80 presses)', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(true))
    // the titles the cell holds the keys to
    expect(w.find('.rp-right [data-testid="defect-prev"]').attributes('title')).toBe('Previous row (←)')
    expect(w.find('.rp-right [data-testid="defect-next"]').attributes('title')).toBe('Next row (→)')
    expect(w.find('.rp-right [data-testid="defect-close"]').attributes('title')).toBe('Close the detail (Esc)')
    expect(w.find('.rp-right [data-testid="defect-fullsize"]').attributes('title')).toBe('Full size: the whole content area (Shift+F)')
    expect(w.find('.rp-right [data-testid="defect-pager-pos"]').text()).toBe('1 / 3')
    const len0 = tracked.len()
    // the keys come from ONE focus on the bar: each press dispatches on the element that holds the focus (no re-aiming), so the cell holds the focus through the steps too
    paneClose(w)!.focus()
    const key = async (k: string) => {
      const target = document.activeElement as HTMLElement | null
      expect(target && w.find('.rp-right').element.contains(target), `the focus is inside the pane before ${k}`).toBe(true)
      await press(target, k)
      await awaitPaneFocus(w, `the focus is back inside the pane after ${k} (a kind-crossing step re-creates the bar behind its detail's fetch; the pane's restore lands on its next poll)`)
    }
    await key('ArrowRight')
    expect(router.currentRoute.value.hash, '→ steps the pick (the displayed list: dfc_1, sug_1, dfc_2)').toBe('#tab=defects&pick=sug_1')
    expect(w.find('.rp-right [data-testid="defect-pager-pos"]').text()).toBe('2 / 3')
    expect(tracked.len(), 'a step replaces: no entry per step').toBe(len0)
    expect(document.activeElement?.getAttribute('data-testid'), 'the focus stays on the bar (a defect → suggestion step keeps the bar)').toBe('defect-close')
    await key('ArrowRight')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_2')
    expect(tracked.len()).toBe(len0)
    expect(document.activeElement?.getAttribute('data-testid'), 'the focus stays on the bar (a suggestion → defect step RE-CREATES it: the pane puts the focus back)').toBe('defect-close')
    await key('ArrowLeft')
    expect(router.currentRoute.value.hash, '← steps back').toBe('#tab=defects&pick=sug_1')
    expect(w.find('.rp-right [data-testid="defect-pager-pos"]').text()).toBe('2 / 3')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('defect-close')
    // at the list\'s ends the verbs are disabled and the keys do nothing (the focus stays on the bar)
    await key('ArrowLeft')
    await key('ArrowLeft')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    await key('ArrowLeft')
    expect(router.currentRoute.value.hash, 'no row before the first').toBe('#tab=defects&pick=dfc_1')
    expect(document.activeElement?.getAttribute('data-testid')).toBe('defect-close')
  })

  it('THE FOCUS SURVIVES A KIND-CROSSING STEP: with the focus on the bar, ← from a suggestion onto a defect keeps it on the bar (the tip of this item: the bar\'s re-creation dropped it to the body)', async () => {
    const { w, router } = await mountReport(`${REPORT}#tab=defects&pick=sug_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(paneClose(w)).toBeTruthy())
    paneClose(w)!.focus()
    const before = document.activeElement
    await press(before, 'ArrowLeft')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    await awaitPaneFocus(w, 'the focus back on the bar after the kind-crossing step (the pane\'s restore, landed)')
    // the bar was re-created (another element) and the pane's restore put the focus on the new close verb
    expect(document.activeElement).not.toBe(before)
    expect(document.activeElement?.getAttribute('data-testid')).toBe('defect-close')
    expect(document.activeElement && w.find('.rp-right').element.contains(document.activeElement)).toBe(true)
    // and the next key still acts from the bar
    await press(document.activeElement as HTMLElement, 'F', { shiftKey: true })
    expect(leftAside(w)!.style.display).toBe('none')
  })

  it('Shift+F toggles the detail\'s full width (the tree column hides and returns); the URL and the history untouched', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(paneClose(w)).toBeTruthy())
    expect(leftAside(w)!.style.display).not.toBe('none')
    const len0 = tracked.len()
    await press(paneClose(w), 'F', { shiftKey: true })
    expect(leftAside(w)!.style.display, 'full width: the tree column hides').toBe('none')
    expect(w.find('.rp-right [data-testid="defect-fullsize"]').classes()).toContain('on')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len()).toBe(len0)
    await press(paneClose(w), 'F', { shiftKey: true })
    expect(leftAside(w)!.style.display, 'the tree column returns').not.toBe('none')
  })

  it('Escape runs the close LADDER the close verb runs: the full-width state first (the detail stays), then the pick\'s dismissal by a replace', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(paneClose(w)).toBeTruthy())
    await press(paneClose(w), 'F', { shiftKey: true })
    expect(leftAside(w)!.style.display).toBe('none')
    const len0 = tracked.len()
    await press(paneClose(w), 'Escape')
    expect(leftAside(w)!.style.display, 'the first Escape leaves full width').not.toBe('none')
    expect(router.currentRoute.value.hash, 'the pick stands').toBe('#tab=defects&pick=dfc_1')
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists(), 'the detail stays').toBe(true)
    expect(tracked.len()).toBe(len0)
    await press(paneClose(w), 'Escape')
    expect(router.currentRoute.value.hash, 'the second Escape dismisses the pick').toBe('#tab=defects')
    expect(tracked.len(), 'a replace, never a push').toBe(len0)
    expect(w.find('.rp-right [data-testid="run-defect-detail"]').exists()).toBe(false)
    expect(w.find('[data-testid="report-overview-pane"]').exists()).toBe(true)
  })

  it('THE GUARD (the registry\'s): an arrow inside a field or a tab strip of the pane moves no pick; an Escape a layer consumed never reaches the ladder; an unshifted F is no toggle', async () => {
    const { w, router } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(paneClose(w)).toBeTruthy())
    const pane = w.find('.rp-right').element
    // stand-ins of the guarded roles, appended to the pane (the detail's REAL
    // strip owns its arrows by its own handler, which roves and ACTIVATES a
    // tab: its activation is the detail's own navigation, no step of the
    // pick — the stand-ins isolate the pane's handler from that law)
    const field = Object.assign(document.createElement('input'), { className: 'probe-field' })
    const tab = Object.assign(document.createElement('button'), { className: 'probe-tab' })
    tab.setAttribute('role', 'tab')
    const strip = Object.assign(document.createElement('div'), { className: 'probe-tablist' })
    strip.setAttribute('role', 'tablist')
    strip.append(tab)
    pane.append(field, strip)
    for (const [el, name] of [[field, 'a field'], [tab, 'a tab'], [strip, 'a tab strip']] as const) {
      await press(el, 'ArrowRight')
      expect(router.currentRoute.value.hash, `an arrow on ${name} moves nothing`).toBe('#tab=defects&pick=dfc_1')
      await press(el, 'ArrowLeft')
      expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    }
    // an Escape consumed above (a layer marked it): the ladder never runs
    const consumed = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumed.preventDefault()
    paneClose(w)!.dispatchEvent(consumed)
    await settle()
    expect(router.currentRoute.value.hash, 'a consumed Escape is no dismissal').toBe('#tab=defects&pick=dfc_1')
    // a field keeps its Escape too
    await press(field, 'Escape')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    // an F without Shift is no toggle
    await press(paneClose(w), 'f')
    expect(leftAside(w)!.style.display).not.toBe('none')
    await press(paneClose(w), 'F')
    expect(leftAside(w)!.style.display).not.toBe('none')
    // Shift+F from a tab strip is the pane's (the strip owns its arrows alone)
    await press(tab, 'F', { shiftKey: true })
    expect(leftAside(w)!.style.display, 'Shift+F acts from the strip').toBe('none')
  })

  it('with a test selected the pane keeps the TEST pager\'s law, unedited: ←/→ step the test (replacing, the pick kept) and Escape is no dismissal', async () => {
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(w.find('[data-testid="run-defect-test-ra"]').exists()).toBe(true))
    await w.find('[data-testid="run-defect-test-ra"]').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#ra&tab=defects&pick=dfc_1')
    const close = w.find('.rp-right [data-testid="report-close-selection"]').element as HTMLElement
    const len0 = tracked.len()
    await press(close, 'ArrowRight')
    expect(router.currentRoute.value.hash, '→ steps the test (ra → rb), the pick kept').toBe('#rb&tab=defects&pick=dfc_1')
    expect(tracked.len(), 'a step replaces').toBe(len0)
    await press(close, 'ArrowLeft')
    expect(router.currentRoute.value.hash).toBe('#ra&tab=defects&pick=dfc_1')
    await press(close, 'Escape')
    expect(router.currentRoute.value.hash, 'Escape is no dismissal in the test pane').toBe('#ra&tab=defects&pick=dfc_1')
  })
})

describe('A STEP NEVER CLOSES THE SHEET (below wide): the gate holds through the step', () => {
  it('the pager\'s Next and the arrows from the sheet\'s frame each step by a replace with ONE sheet element and ONE layer root across them, the focus kept where the step found it', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects&pick=dfc_1`)
    await waitRows(w)
    await vi.waitFor(() => expect(q('[data-testid="run-defect-detail"]'), 'the pick\'s sheet is open').toBeTruthy())
    const sheetEl = sheet()
    const root0 = document.querySelector('[data-tor-layer]')
    expect(roots(), 'one layer behind the open sheet').toBe(1)
    const len0 = tracked.len()
    // the focus rests where a tap into the body would leave it: on the cluster\'s Next verb
    const next = q('[data-testid="defect-next"]') as HTMLButtonElement
    next.focus()
    expect(document.activeElement).toBe(next)
    ;(next as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash, 'the pager\'s Next steps').toBe('#tab=defects&pick=sug_1')
    expect(tracked.len(), 'a replace').toBe(len0)
    expect(sheet(), 'the SAME sheet element across the step (no pop and re-push)').toBe(sheetEl)
    expect(roots(), 'ONE layer root across the step').toBe(1)
    expect(document.querySelector('[data-tor-layer]')).toBe(root0)
    expect(document.activeElement, 'the focus stays where the step found it').toBe(next)
    // the arrows from the sheet\'s frame (the focus inside the body)
    await press(next, 'ArrowRight')
    expect(router.currentRoute.value.hash, '→ from the sheet steps').toBe('#tab=defects&pick=dfc_2')
    expect(tracked.len()).toBe(len0)
    expect(sheet()).toBe(sheetEl)
    expect(roots()).toBe(1)
    expect(document.querySelector('[data-tor-layer]')).toBe(root0)
    expect(document.activeElement).toBe(next)
    await press(next, 'ArrowLeft')
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=sug_1')
    expect(sheet()).toBe(sheetEl)
    expect(roots()).toBe(1)
    // the payload is the stepped row\'s
    expect(q('[data-testid="defect-view"]')?.textContent).toContain('cart voucher ignored')
  })

  it('a FRESH pick and a dismissal keep their own laws: the pick opens the sheet (a push), the sheet\'s Back closes it by a replace (the gate is the step\'s alone)', async () => {
    stubTiers(true, false)
    const { w, router, tracked } = await mountReport(`${REPORT}#tab=defects`)
    await waitRows(w)
    const len0 = tracked.len()
    await w.find('[data-row-id="dfc_1"] .dopen').trigger('click')
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects&pick=dfc_1')
    expect(tracked.len(), 'a fresh pick pushes').toBe(len0 + 1)
    expect(q('[data-testid="run-defect-detail"]')).toBeTruthy()
    ;(q('[data-testid="detail-sheet-back"]') as HTMLButtonElement).click()
    await settle()
    expect(router.currentRoute.value.hash).toBe('#tab=defects')
    expect(tracked.len(), 'the dismissal replaces').toBe(len0 + 1)
    expect(sheet()?.style.display ?? 'none', 'the sheet closed').toBe('none')
  })
})
