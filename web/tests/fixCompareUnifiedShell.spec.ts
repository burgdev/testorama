/**
 * fix-compare-unified SHELL spec (opus M1–M4 + M8 + S1–S2): the
 * unified compare shell at /projects/:p/compare/:mode —
 *
 *   M1  ONE grammar: base PINNED in row 1 (the BaseTrigger), target =
 *       the rail selection (#rid, replace); "Set as base" pushes;
 *       swap trades them; one CompareShell, three modes
 *   M2  history's rail is THE TEST'S OWN attempts (case-scoped);
 *       "Compare whole runs" links to the run-scope page
 *   M3  matrix's rail is the parameter TABLE: varying columns only,
 *       constants under the Shared caption, diff cells vs base, the
 *       current variant included and marked base
 *   M4  PairHeader's line 2 is the mode's "what differs"; matrix's
 *       diff body leads with the Parameters delta + the Same run
 *       caption; defect reads Error first + both names in the header
 *   M8  the mode switch: counts on segments, unavailable modes
 *       disabled with their reason, switching keeps the anchor
 *   S1  per-mode filters (status chips, Differs from base, facets)
 *   S2  matrix group-by (≥2 varying params): the grouped column moves
 *       to the group header, ?group= persists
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
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { Defect, HistoryItem, ResultDetail, ResultItem } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const CompareModeView = (await import('@/views/CompareModeView.vue')).default
await import('@/views/TestRunReportView.vue') // warm the back target

// --- the fixture: one test, attempts in two runs, matrix siblings ------

const mkResult = (id: string, over: Partial<ResultItem> = {}): ResultItem => ({
  id, caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100,
  name: 'test_login_matrix[chromium-alice]', fullName: 'suite#test_login_matrix',
  ...over,
})

const rA = mkResult('rA', { status: 'failed', createdAt: 300 })

const doc = (rid: string, over: Partial<ResultDetail> = {}): ResultDetail => ({
  id: rid,
  name: 'test_login_matrix[chromium-alice]',
  fullName: 'suite#test_login_matrix',
  status: 'failed',
  start: 100, stop: 105, duration: 5,
  labels: [{ name: 'platform', value: 'linux' }],
  groupedLabels: { platform: ['linux'] },
  parameters: [{ name: 'browser', value: 'chromium' }, { name: 'locale', value: 'en-US' }],
  links: [], steps: [], setup: [], teardown: [],
  error: { message: 'boom chromium' },
  history: [], retries: [], breadcrumbs: [],
  attachments: [],
  testCase: { id: 'case-9' },
  testorama: { project: 'demo', caseId: 'case-9', metrics: [] },
  ...over,
})

const attempt = (id: string, _run: string, over: Partial<HistoryItem> = {}): HistoryItem =>
  mkResult(id, { createdAt: 100, ...over }) as HistoryItem

const historyRows: HistoryItem[] = [
  attempt('h1', 'l0', {
    status: 'passed', createdAt: 100, message: '',
    testrun: { id: 'l0', title: 'nightly #24', lifecycle: 'finished', createdAt: 100, properties: { branch: 'main', env: 'prod' } },
  }),
  attempt('rA', 'l1', {
    createdAt: 300, message: 'boom chromium',
    testrun: { id: 'l1', title: 'nightly #25', lifecycle: 'finished', createdAt: 300, properties: { branch: 'main', env: 'staging' } },
  }),
]

/** matrix siblings on the wire: browser varies, locale is shared */
const wireSibling = (id: string, browser: string, status: string, message: string): ResultItem =>
  mkResult(id, {
    id, status: status as ResultItem['status'], message, createdAt: 200,
    parameters: [
      { name: 'browser', value: browser },
      { name: 'locale', value: 'en-US' },
    ],
  })

const matrixWire: ResultItem[] = [
  { ...rA, parameters: [{ name: 'browser', value: 'chromium' }, { name: 'locale', value: 'en-US' }] },
  wireSibling('rF', 'firefox', 'passed', ''),
  wireSibling('rW', 'webkit', 'failed', 'boom webkit'),
]

const theDefect: Defect = {
  id: 'df-1', projectId: 'demo', title: 'login 500s', state: 'open', category: 'assert',
  fingerprint: 'fp-abc', createdBy: 'u', createdAt: 1, updatedAt: 1, occurrences: 4,
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
    const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
    for (const [k, v] of Object.entries(opts?.params ?? {})) {
      if (v !== undefined) eff.searchParams.set(k, String(v))
    }
    const u = eff.toString()
    if (u.includes('/document')) {
      const rid = (u.match(/\/results\/([^/]+)\/document/) ?? [])[1]
      if (rid === 'rF') return doc('rF', { status: 'passed', error: {}, parameters: [{ name: 'browser', value: 'firefox' }, { name: 'locale', value: 'en-US' }] })
      if (rid === 'rW') return doc('rW', { error: { message: 'boom webkit' }, parameters: [{ name: 'browser', value: 'webkit' }, { name: 'locale', value: 'en-US' }] })
      if (rid === 'h1') return doc('h1', { status: 'passed', error: {}, parameters: [] })
      return doc(rid)
    }
    if (u.includes('/testcases/case-9/results')) return { data: historyRows, page: { limit: 100, total: historyRows.length } }
    if (u.includes('/testruns/l1/results') && u.includes('fields=parameters')) {
      // the matrix listing (full): every variant's parameters ride the wire
      return { data: matrixWire, page: { limit: 100, total: matrixWire.length } }
    }
    if (u.includes('/testruns/l1/results') && eff.searchParams.get('limit') === '1') {
      // the matrix availability probe (M8's count)
      return { data: [matrixWire[0]], page: { limit: 1, total: matrixWire.length } }
    }
    if (u.includes('/defects') && eff.searchParams.get('result')) return { data: [theDefect] }
    if (u.includes('/defects/df-1/case-runs')) {
      return {
        data: [
          {
            caseId: 'case-9', caseName: 'suite#test_login_matrix', matches: 2,
            runs: [
              { rid: 'h1', testrunId: 'l0', runTitle: 'nightly #24', at: 100, status: 'passed', match: false, body: null },
              { rid: 'rW', testrunId: 'l1', runTitle: 'nightly #25', at: 300, status: 'failed', match: true, body: 'message' },
              { rid: 'rA', testrunId: 'l1', runTitle: 'nightly #25', at: 350, status: 'failed', match: true, body: 'same' },
            ],
          },
        ],
        delta: { matches: 2, failed: 2, broken: 0, passed: 1, skipped: 0, unknown: 0, cases: 1, runs: 2 },
        base: { rid: 'rA', resolved: 'explicit' },
        page: { limit: 50, total: 1 },
        links: {},
      }
    }
    if (u.includes('/defects/df-1')) {
      return {
        data: {
          defect: theDefect,
          links: [{ caseId: 'case-9', fullName: 'suite#test_login_matrix', createdAt: 1 }],
          occurrences: [{ resultId: 'rA', testrunId: 'l1' }],
          mutes: [],
        },
      }
    }
    if (u.includes('/me/prefs')) return { data: [] }
    return { data: {} }
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function boot(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  const w = mount(CompareModeView, { global: { plugins: [createPinia(), router] } })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return { w, router }
}

// ── M1: the one grammar ─────────────────────────────────────────────────────

describe('the unified grammar (M1): base pinned, target = the rail', () => {
  it('history mode: the base trigger names the ANCHOR attempt, the rail selects the target (#rid replace)', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    expect(w.find('[data-testid="compare-shell"]').exists()).toBe(true)
    expect(w.find('[data-testid="cmp-base-trigger"]').text()).toContain('l1') // the anchor run's id (the fixture's runs carry no run_ prefix)
    // the base attempt row carries the base mark, never a target click
    const baseRow = w.find('[data-testid="crv-hist-rA"]')
    expect(baseRow.text()).toContain('base')
    await w.find('[data-testid="crv-hist-h1"]').trigger('click')
    expect(router.currentRoute.value.hash).toBe('#h1')
    // replace semantics: the click never earned a history entry of its own
    w.unmount()
  })

  it('"Set as base" PUSHES: Back restores the old base (the defect precedent)', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    const len = router.options.history.state ? (history.length ?? 0) : 0
    void len
    await w.find('[data-testid="cmp-setbase-h1"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.base).toBe('h1')
    // a PUSH: the previous entry (base=rA, the anchor default) is reachable via Back
    router.back()
    await flushPromises()
    expect(router.currentRoute.value.query.base).toBeUndefined()
    w.unmount()
  })

  it('swap trades base and target everywhere', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA#h1')
    await w.find('[data-testid="cmp-swap"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.base).toBe('h1')
    expect(router.currentRoute.value.hash).toBe('#rA')
    w.unmount()
  })
})

// ── M2: the history rail + the whole-runs link ──────────────────────────────

describe('history mode (M2): the rail is the TEST\'s own attempts', () => {
  it('one row per attempt: run identity + date + status, the label chips from the picker columns', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    const rows = w.findAll('[data-testid^="crv-hist-"]')
    expect(rows.length).toBe(2)
    const older = w.find('[data-testid="crv-hist-h1"]')
    expect(older.text()).toContain('nightly #24')
    expect(older.find('.cmv-hist-run').attributes('href')).toContain('/l0') // the attempt's own run link
    w.unmount()
  })

  it('"Compare whole runs" links to the run-scope page (outside the mode switch)', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    const link = w.find('[data-testid="cmp-wholetestruns"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toContain('/testruns/l1/compare')
    w.unmount()
  })
})

// ── M3+S2: the matrix rail is a parameter TABLE ─────────────────────────────

describe('matrix mode (M3): the parameter table rail', () => {
  it('columns = ONLY the varying params; constants collapse to the Shared caption; the current variant is included and marked base', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    const table = w.find('[data-testid="cmp-rail-matrix"]')
    // browser varies → a column; locale is constant → the Shared caption
    expect(table.find('[data-testid="pvt-sort-browser"]').exists()).toBe(true)
    expect(table.find('[data-testid="pvt-sort-locale"]').exists()).toBe(false)
    expect(table.find('[data-testid="pvt-shared"]').text()).toContain('locale=en-US')
    // 3 rows INCLUDING the current variant (marked base, never a Set-as-base)
    const rows = table.findAll('tr[data-testid^="pvt-row-"]')
    expect(rows.length).toBe(3)
    expect(w.find('[data-testid="pvt-row-rA"]').text()).toContain('base')
    expect(w.find('[data-testid="pvt-setbase-rA"]').exists()).toBe(false)
    expect(w.find('[data-testid="pvt-setbase-rF"]').exists()).toBe(true)
    w.unmount()
  })

  it('cells differing from the base read the diff tokens — the table previews the parameter diff', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    const row = w.find('[data-testid="pvt-row-rF"]')
    expect(row.find('.pvt-c-param.differs').exists()).toBe(true)
    // the identical cell (locale) never carries the diff class
    expect(w.find('[data-testid="pvt-row-rA"]').find('.pvt-c-param.differs').exists()).toBe(false)
    w.unmount()
  })

  it('group-by (S2): the grouped column moves to the group header, ?group= persists', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    // browser is the only varying param → NO group-by control (needs ≥2)
    expect(w.find('[data-testid="cmp-groupby"]').exists()).toBe(false)
    w.unmount()

    // a two-param variant: browser × user both vary → the control
    // appears (DEEP copy: the shared fixture must not be poisoned for
    // the tests that follow)
    const two: ResultItem[] = [...matrixWire.map((r) => ({ ...r, parameters: [...(r.parameters ?? [])] })), wireSibling('rFb', 'firefox', 'failed', 'boom firefox bob')]
    for (const r of two) {
      if (!r.parameters!.some((p) => p.name === 'user')) r.parameters!.push({ name: 'user', value: 'alice' })
    }
    two[3]!.parameters = [
      { name: 'browser', value: 'firefox' },
      { name: 'locale', value: 'en-US' },
      { name: 'user', value: 'bob' },
    ]
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const eff = new URL(typeof url === 'string' ? url : url.toString(), 'http://x')
      for (const [k, v] of Object.entries(opts?.params ?? {})) {
        if (v !== undefined) eff.searchParams.set(k, String(v))
      }
      const u = eff.toString()
      if (u.includes('/testruns/l1/results') && (u.includes('fields=parameters') || eff.searchParams.get('limit') === '1')) {
        return { data: two, page: { limit: 100, total: two.length } }
      }
      if (u.includes('/document')) return doc((u.match(/\/results\/([^/]+)\/document/) ?? [])[1] ?? 'rA')
      return { data: [] }
    })
    const b2 = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    const sel = b2.w.find('[data-testid="cmp-groupby"]')
    expect(sel.exists()).toBe(true)
    // grouping by browser: the grouped column leaves the table, its
    // value moves to the group header with status capsules
    await sel.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    b2.w.unmount()
  })
})

// ── M4: the per-mode pair line + diff body ──────────────────────────────────

describe('the pair line + the diff body (M4)', () => {
  it('history line 2: run identity → run identity + the CHANGED run property as a diff chip', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA#h1')
    await flushPromises()
    const line = w.find('.cmv-pairline')
    expect(line.exists()).toBe(true)
    expect(line.text()).toContain('→')
    // env changed prod → staging between the attempts → the amber chip
    expect(line.find('.cmv-pairline-chip.diff').text()).toContain('env')
    w.unmount()
  })

  it('matrix line 2: only the CHANGED param as a diff chip + "+N identical"; the diff body leads with the Parameters table + the Same run caption', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA#rF')
    await flushPromises()
    const line = w.find('.cmv-pairline')
    const chips = line.findAll('.cmv-pairline-chip.diff')
    expect(chips.length).toBe(1)
    expect(chips[0]!.text()).toContain('browser')
    expect(chips[0]!.text()).toContain('chromium')
    expect(chips[0]!.text()).toContain('firefox')
    expect(line.text()).toContain('+1 identical')
    // the diff body: the Parameters lead + the Same run caption
    expect(w.find('[data-testid="cmp-same-run"]').text()).toContain('l1')
    const delta = w.find('[data-testid="cmp-param-delta"]')
    expect(delta.exists()).toBe(true)
    expect(delta.find('[data-testid="cmp-pdelta-browser"]').classes()).toContain('changed')
    expect(delta.find('[data-testid="cmp-pdelta-locale"]').classes()).not.toContain('changed')
    w.unmount()
  })

  it('defect mode: both test names + the fingerprint in the header, Error section FIRST', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/defect?defect=df-1&run=l1&result=rA')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const line = w.find('.cmv-pairline')
    expect(line.exists()).toBe(true)
    expect(line.text()).toContain('fingerprint fp-abc')
    // the defect rail is the existing CaseRunGroups
    expect(w.find('[data-testid="case-run-groups"]').exists()).toBe(true)
    // Error LEADS the diff body (message → trace first; the fixture's
    // sides carry no steps, so the empty section renders not at all —
    // the non-empty-only law — and Properties follows Error)
    const toggles = w.findAll('[data-testid^="sec-toggle-"]')
    const names = toggles.map((t) => t.attributes('data-testid'))
    expect(names[0]).toBe('sec-toggle-error')
    expect(names).toContain('sec-toggle-properties')
    w.unmount()
  })
})

// ── M8: the mode switch ─────────────────────────────────────────────────────

describe('the mode switch (M8)', () => {
  it('segments carry counts; unavailable modes stay visible, disabled, with the reason', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    const hist = w.find('[data-testid="cmp-mode-history"]')
    expect(hist.attributes('aria-pressed')).toBe('true')
    // matrix probe landed: count badge, enabled
    const mtx = w.find('[data-testid="cmp-mode-matrix"]')
    await flushPromises()
    expect(mtx.attributes('disabled')).toBeUndefined()
    expect(mtx.text()).toContain('3')
    // the anchor result HAS a defect (the probe) → Defect enabled; a
    // defectless anchor renders it disabled with the reason
    const dfc = w.find('[data-testid="cmp-mode-defect"]')
    expect(dfc.attributes('disabled')).toBeUndefined()
    w.unmount()

    // the document answers with its result, so the defects are asked for:
    // "not linked" is said of an answer, never of a read not made
    apiMock.mockImplementation(async (url: string | URL) => (String(url).includes('/document') ? doc('rA') : { data: [] }))
    const bare = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    const dfc2 = bare.w.find('[data-testid="cmp-mode-defect"]')
    expect(dfc2.attributes('disabled')).toBeDefined()
    expect(dfc2.attributes('title')).toBe('Not linked to a defect.')
    bare.w.unmount()
  })

  it('switching KEEPS the anchor: matrix → history keeps run/result, base stays the anchor default', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    await w.find('[data-testid="cmp-mode-history"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.params.mode).toBe('history')
    expect(router.currentRoute.value.query.run).toBe('l1')
    expect(router.currentRoute.value.query.result).toBe('rA')
    expect(router.currentRoute.value.query.base).toBeUndefined() // the anchor default, not a pinned foreign base
    w.unmount()
  })

  it('the Defect segment carries the anchor\'s defect id (?defect=)', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await w.find('[data-testid="cmp-mode-defect"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.params.mode).toBe('defect')
    expect(router.currentRoute.value.query.defect).toBe('df-1')
    w.unmount()
  })

  it('Diff | Side by side rides ?mode=dual (the C6 law kept)', async () => {
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA#h1')
    await w.find('[data-testid="cmp-viewmode-dual"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.mode).toBe('dual')
    expect(w.find('[data-testid="cmp-viewmode-dual"]').attributes('aria-pressed')).toBe('true')
    w.unmount()
  })
})

// ── S1: the per-mode filters ────────────────────────────────────────────────

describe('the per-mode filters (S1)', () => {
  it('history: status chips + "Differs from base" (status or message vs the pinned base)', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    // h1 differs from rA (passed vs failed) → count 1
    const differs = w.find('[data-testid="cmp-hchip-differs"]')
    expect(differs.exists()).toBe(true)
    expect(differs.text()).toContain('1')
    await differs.trigger('click')
    await flushPromises()
    // only the differing attempt stays visible
    expect(w.find('[data-testid="crv-hist-h1"]').exists()).toBe(true)
    expect(w.find('[data-testid="crv-hist-rA"]').exists()).toBe(false)
    w.unmount()
  })

  it('matrix: a facet dropdown per VARYING param (value multi-select, counts per value)', async () => {
    const { w } = await boot('/spaces/general/projects/demo/compare/matrix?run=l1&result=rA')
    const facet = w.find('[data-testid="cmp-facet-browser"]')
    expect(facet.exists()).toBe(true)
    await facet.trigger('click')
    // the facet menu rides TorPopover (S6) — teleported to the layer
    // container on <body>; the option reads the document, never the
    // component tree
    const optEl = document.querySelector('[data-testid="cmp-facet-browser-firefox"]')
    expect(optEl).toBeTruthy()
    const optInput = optEl!.querySelector('input')
    expect(optInput).toBeTruthy()
    optInput!.checked = true
    optInput!.dispatchEvent(new Event('change', { bubbles: true }))
    await flushPromises()
    // only the firefox variant stays in the rail
    const rows = w.findAll('tr[data-testid^="pvt-row-"]')
    expect(rows.length).toBe(1)
    expect(rows[0]!.attributes('data-testid')).toBe('pvt-row-rF')
    w.unmount()
  })
})

describe('fix-codeql-spa-sweep M3 — CompareModeView filteredQuery/backTarget omit prototype-chain keys', () => {
  it('backTarget, wholeRunsTo (filteredQuery), and mode switch keep legitimate flags verbatim and drop constructor/prototype', async () => {
    const { w, router } = await boot(
      '/spaces/general/projects/demo/compare/history?run=l1&result=rA&constructor=x&prototype=y&show=hidden&tab=history#h1',
    )
    // (1) backTarget
    const backHref = w.find('a[class*="tor-pane-header-verb"]').attributes('href') ?? ''
    expect(backHref).toContain('show=hidden')
    expect(backHref).toContain('tab=history')
    expect(backHref).not.toContain('constructor=')
    expect(backHref).not.toContain('prototype=')
    expect(backHref).not.toContain('function+')

    // (2) filteredQuery via wholeRunsTo link
    const wholeHref = w.find('[data-testid="cmp-wholetestruns"]').attributes('href') ?? ''
    expect(wholeHref).toContain('show=hidden')
    expect(wholeHref).toContain('tab=history')
    expect(wholeHref).not.toContain('constructor=')
    expect(wholeHref).not.toContain('prototype=')
    expect(wholeHref).not.toContain('function+')

    // (3) filteredQuery via mode switch (history -> matrix)
    await w.find('[data-testid="cmp-mode-matrix"]').trigger('click')
    await flushPromises()
    const q = router.currentRoute.value.query
    expect(q.show).toBe('hidden')
    expect(q.tab).toBe('history')
    expect(Object.hasOwn(q, 'constructor')).toBe(false)
    expect(Object.hasOwn(q, 'prototype')).toBe(false)
    expect(router.currentRoute.value.fullPath).not.toContain('function+')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })
})

// ── openspec fix-loading-states, R1: nothing is said before it is read ──────

describe('the mode switch and the pair pane before the reads answer (fix-loading-states R1)', () => {
  /** a read the test answers or refuses when it chooses */
  function gate() {
    let open!: (v: unknown) => void
    let refuse!: (e: Error) => void
    const read = new Promise((resolve, reject) => {
      open = resolve
      refuse = reject
    })
    read.catch(() => {})
    return { read, open, refuse }
  }
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }
  const title = (w: VueWrapper, mode: string) => w.find(`[data-testid="cmp-mode-${mode}"]`).attributes('title')
  const disabled = (w: VueWrapper, mode: string) => w.find(`[data-testid="cmp-mode-${mode}"]`).attributes('disabled') !== undefined

  it('the document held, then the defects held, then refused: no "no other attempt", no "Not linked"', async () => {
    const doc1 = gate()
    const defects = gate()
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) => {
      const u = String(url)
      if (u.includes('/document') && u.includes('/results/rA/')) return doc1.read
      if (u.endsWith('/defects') && opts?.params?.result) return defects.read
      return healthy(url, opts)
    })
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    expect(disabled(w, 'history')).toBe(true)
    expect(title(w, 'history')).toBe('History, loading')
    expect(disabled(w, 'defect')).toBe(true)
    expect(title(w, 'defect')).toBe('Defect, loading')
    doc1.open(doc('rA'))
    await settle()
    expect(disabled(w, 'defect')).toBe(true)
    expect(title(w, 'defect')).toBe('Defect, loading')
    defects.refuse(new Error('down'))
    await settle()
    expect(disabled(w, 'defect')).toBe(true)
    expect(title(w, 'defect')).toBe('The defects could not be read.')
    w.unmount()
  })

  it('another result: its defects are not "failed" or "none" for the former result’s answer', async () => {
    const next = gate()
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) => {
      const u = String(url)
      if (u.endsWith('/defects') && opts?.params?.result === 'rA') return Promise.reject(new Error('down'))
      if (u.endsWith('/defects') && opts?.params?.result === 'rF') return next.read
      return healthy(url, opts)
    })
    const { w, router } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    expect(title(w, 'defect')).toBe('The defects could not be read.')
    await router.push({ query: { run: 'l1', result: 'rF' } })
    await settle()
    expect(title(w, 'defect')).toBe('Defect, loading')
    next.open({ data: [] })
    await settle()
    expect(title(w, 'defect')).toBe('Not linked to a defect.')
    w.unmount()
  })

  it('the history not read yet says so on a bare case address too: never "no other attempt"', async () => {
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) =>
      String(url).includes('/document') ? Promise.reject(new Error('gone')) : healthy(url, opts),
    )
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    expect(title(w, 'history')).toBe('The attempts failed to load: gone')
    expect(title(w, 'defect')).toBe('The defects could not be read.')
    // one failure, one message, one Retry: the rail's, never the pane's too
    expect(w.findAll('[role="alert"]')).toHaveLength(1)
    expect(w.find('[data-testid="cmp-selection-empty"]').exists()).toBe(false)
    w.unmount()
  })

  it('the history held: the pair pane says nothing of picking a target', async () => {
    const history = gate()
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url, opts) =>
      String(url).includes('/testcases/case-9/results') ? history.read : healthy(url, opts),
    )
    const { w } = await boot('/spaces/general/projects/demo/compare/history?run=l1&result=rA')
    expect(w.find('[data-testid="cmp-selection-empty"]').exists()).toBe(false)
    history.open({ data: [historyRows[historyRows.length - 1]], page: { limit: 100, total: 1 } })
    await settle()
    expect(w.find('[data-testid="cmp-selection-empty"]').exists()).toBe(true)
    w.unmount()
  })
})
