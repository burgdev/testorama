/**
 * pageTitle spec (openspec add-page-titles): every route has its own
 * browser title. Pins U1 to U6 of the change's design table:
 *
 *   U1  one table entry per named route that is not a redirect
 *   U2  the exact title of each row, with names loaded and before
 *   U3  no full id in any title while nothing is loaded
 *   U4  the title follows the navigation and the data, and a name never
 *       crosses to another id
 *   U5  one writer of document.title under web/src
 *   U6  each publishing view writes its name under the right id
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, shallowMount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h, type Component } from 'vue'
import { createMemoryHistory, createRouter, RouterView, type RouteRecordRaw } from 'vue-router'
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'

vi.mock('@/api/client', async () => ({
  buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
  api: vi.fn(),
  apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

import { pageTitle, PAGE_TITLES, type TitleNames } from '@/lib/pageTitle'
import { usePageTitle } from '@/composables/usePageTitle'
import { usePageNamesStore } from '@/stores/pageNames'
import { useRunContextStore } from '@/stores/runContext'
import { useProjectsStore } from '@/stores/projects'
import { useDashboardsStore } from '@/stores/dashboards'
import { routes } from '@/router/routes'
import type { Dashboard, ProjectItem, TestRunDetail } from '@/api/types'

const apiMock = vi.mocked((await import('@/api/client')).api)

// ── ids: the wire forms, each with its short form ────────────────────────────
const RUN_A = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const RUN_B = 'run_01M6VZA2NM02VB4BP69ABCDEF2'
const RES = 'res_01M6VZA2NM02VB4BP69R3S4T5V'
const RES_B = 'res_01M6VZA2NM02VB4BP69Q9W8E7R'
const DFC = 'dfc_01M6VZA2NM02VB4BP69D3F4C5T'
const CASE = '9f86d081884c7d659a2feaa0'
const DASH = 'dsh_01M6VZA2NM02VB4BP69DASH001'
const WID = 'wgt_01M6VZA2NM02VB4BP69WIDG001'
const SPACE = 'spc_01M6VZA2NM02VB4BP69SPACE01'
/** a created project's id is a full id until the listing names it */
const PRJ = 'pro_01M6VZA2NM02VB4BP69PROJ001'

const NO_NAMES: TitleNames = {
  named: () => undefined,
  run: () => undefined,
  project: () => undefined,
  space: () => undefined,
  board: () => undefined,
  widget: () => undefined,
}

const LOADED: TitleNames = {
  named: (id) =>
    ({ [RES]: 'api/login', [CASE]: 'checkout totals', [DFC]: 'Timeout in cart', settings: 'General', preferences: 'Access tokens' })[id],
  run: (id) => (id === RUN_A ? { title: 'Nightly #141', externalRef: 'ci-141' } : undefined),
  project: (id) => (id === PRJ ? 'demo' : undefined),
  space: (segment) => (segment === SPACE ? 'Platform' : undefined),
  board: (project, id) => (project === PRJ && id === DASH ? 'Release health' : undefined),
  widget: (project, board, wid) => (project === PRJ && board === DASH && wid === WID ? 'Pass rate' : undefined),
}

interface Row {
  name: string
  params?: Record<string, string>
  hash?: string
  loaded: string
  bare: string
}

const P = { spaceId: 'general', project: PRJ }
const RUN_P = { ...P, testrunId: RUN_A }

/** THE TABLE, row by row: the exact title loaded and before the names */
const ROWS: Row[] = [
  { name: 'landing', loaded: 'Opening · Testorama', bare: 'Opening · Testorama' },
  { name: 'project-space-redirect', params: { pathMatch: PRJ }, loaded: 'Opening · Testorama', bare: 'Opening · Testorama' },
  { name: 'project-home', params: P, loaded: 'Opening · Testorama', bare: 'Opening · Testorama' },
  { name: 'report-legacy', params: { testrunId: RUN_A }, loaded: 'Report link · Testorama', bare: 'Report link · Testorama' },
  { name: 'report-legacy-testorama', params: { testrunId: RUN_A }, loaded: 'Report link · Testorama', bare: 'Report link · Testorama' },
  { name: 'dashboard', loaded: 'Projects · Testorama', bare: 'Projects · Testorama' },
  { name: 'space', params: { spaceId: SPACE }, loaded: 'Platform · Testorama', bare: 'Space · Testorama' },
  { name: 'dashboards', params: P, loaded: 'Dashboards · demo · Testorama', bare: 'Dashboards · Testorama' },
  { name: 'dashboards-manage', params: P, loaded: 'All dashboards · demo · Testorama', bare: 'All dashboards · Testorama' },
  { name: 'board', params: { ...P, dashboardId: DASH }, loaded: 'Release health · demo · Testorama', bare: 'Dashboard · Testorama' },
  { name: 'board-edit', params: { ...P, dashboardId: DASH }, loaded: 'Edit · Release health · demo · Testorama', bare: 'Edit · Dashboard · Testorama' },
  {
    name: 'board-widget',
    params: { ...P, dashboardId: DASH, wid: WID },
    loaded: 'Pass rate · Release health · demo · Testorama',
    bare: 'Widget · Dashboard · Testorama',
  },
  { name: 'testruns', params: P, loaded: 'Test runs · demo · Testorama', bare: 'Test runs · Testorama' },
  { name: 'testrun-report', params: RUN_P, loaded: 'Nightly #141 · demo · Testorama', bare: 'RUN-STV7QT7 · Testorama' },
  {
    name: 'testrun-report',
    params: RUN_P,
    hash: `#${RES}&tab=meta`,
    loaded: 'api/login · Nightly #141 · demo · Testorama',
    bare: 'RES-R3S4T5V · RUN-STV7QT7 · Testorama',
  },
  {
    name: 'report-external',
    params: { ...RUN_P, resultId: RES },
    loaded: 'api/login · Nightly #141 · demo · Testorama',
    bare: 'RES-R3S4T5V · RUN-STV7QT7 · Testorama',
  },
  { name: 'testrun-compare', params: RUN_P, loaded: 'Compare · Nightly #141 · demo · Testorama', bare: 'Compare · RUN-STV7QT7 · Testorama' },
  { name: 'compare-mode', params: { ...P, mode: 'matrix' }, loaded: 'Compare · demo · Testorama', bare: 'Compare · Testorama' },
  { name: 'compare-results', params: P, loaded: 'Compare · demo · Testorama', bare: 'Compare · Testorama' },
  {
    name: 'report-compare',
    params: { testrunId: RUN_A },
    loaded: 'Report comparison · Nightly #141 · Testorama',
    bare: 'Report comparison · RUN-STV7QT7 · Testorama',
  },
  {
    name: 'bare-attachment',
    params: { testrunId: RUN_A, hash: 'abc' },
    loaded: 'Attachment · Nightly #141 · Testorama',
    bare: 'Attachment · RUN-STV7QT7 · Testorama',
  },
  { name: 'cases', params: P, loaded: 'Test cases · demo · Testorama', bare: 'Test cases · Testorama' },
  { name: 'case-detail', params: { ...P, caseId: CASE }, loaded: 'checkout totals · demo · Testorama', bare: 'CASE-A2FEAA0 · Testorama' },
  {
    name: 'case-metrics',
    params: { ...P, caseId: CASE },
    loaded: 'Metrics · checkout totals · demo · Testorama',
    bare: 'Metrics · CASE-A2FEAA0 · Testorama',
  },
  { name: 'defects', params: P, loaded: 'Defects · demo · Testorama', bare: 'Defects · Testorama' },
  { name: 'defect-detail', params: { ...P, defectId: DFC }, loaded: 'Timeout in cart · demo · Testorama', bare: 'DFC-D3F4C5T · Testorama' },
  { name: 'milestones', params: P, loaded: 'Milestones · demo · Testorama', bare: 'Milestones · Testorama' },
  { name: 'settings', loaded: 'General · Settings · Testorama', bare: 'Settings · Testorama' },
  { name: 'preferences', params: { section: 'tokens' }, loaded: 'Access tokens · Preferences · Testorama', bare: 'Preferences · Testorama' },
  { name: 'storage', loaded: 'Storage · Testorama', bare: 'Storage · Testorama' },
  { name: 'login', loaded: 'Sign in · Testorama', bare: 'Sign in · Testorama' },
  { name: 'styleguide', loaded: 'Style guide · Testorama', bare: 'Style guide · Testorama' },
  { name: 'not-found', params: { pathMatch: 'nope' }, loaded: 'Nothing at this address · Testorama', bare: 'Nothing at this address · Testorama' },
]

const routeOf = (r: Row) => ({ name: r.name, params: r.params ?? {}, hash: r.hash ?? '' })

/** every named record that is not a redirect, nested ones included */
function namedRoutes(records: RouteRecordRaw[]): string[] {
  return records.flatMap((r) => [
    ...(r.name && !r.redirect ? [String(r.name)] : []),
    ...namedRoutes(r.children ?? []),
  ])
}

describe('U1 one table, one entry per route', () => {
  it('every named route that is not a redirect has an entry, and no entry lacks a route', () => {
    const want = namedRoutes(routes)
    const have = Object.keys(PAGE_TITLES)
    expect(want.filter((n) => !have.includes(n)), 'routes without a title').toEqual([])
    expect(have.filter((n) => !want.includes(n)), 'titles without a route').toEqual([])
  })
  it('the rows below cover every entry', () => {
    const covered = new Set(ROWS.map((r) => r.name))
    expect(Object.keys(PAGE_TITLES).filter((n) => !covered.has(n))).toEqual([])
  })
})

describe('U2 the exact title of each row', () => {
  for (const r of ROWS) {
    it(`${r.name}${r.hash ? ' with a test selected' : ''}`, () => {
      expect(pageTitle(routeOf(r), LOADED)).toBe(r.loaded)
      expect(pageTitle(routeOf(r), NO_NAMES)).toBe(r.bare)
    })
  }
  it('a run without a title is named by its external reference', () => {
    const names = { ...NO_NAMES, run: () => ({ title: '', externalRef: 'ci-141' }) }
    expect(pageTitle(routeOf({ name: 'testrun-report', params: RUN_P, loaded: '', bare: '' }), names)).toBe('ci-141 · Testorama')
  })
  it('before the first navigation settles, and on a redirect record, the title is the product name', () => {
    expect(pageTitle({ name: undefined, params: {}, hash: '' }, LOADED)).toBe('Testorama')
    expect(pageTitle({ name: 'testrun-detail', params: RUN_P, hash: '' }, LOADED)).toBe('Testorama')
  })
})

describe('U3 the id law', () => {
  const full = [RUN_A, RES, DFC, CASE, DASH, WID, SPACE, PRJ]
  it('with full ids and nothing loaded, no title holds a full id', () => {
    for (const r of ROWS) {
      const title = pageTitle(routeOf(r), NO_NAMES)
      for (const id of full) expect(title, `${r.name}: ${title}`).not.toContain(id)
    }
  })
  it('a foreign id reads as the registry noun, never as itself', () => {
    const foreign = 'legacy-import-0000000000000001'
    const at = (name: string, params: Record<string, string>, hash = '') => pageTitle({ name, params, hash }, NO_NAMES)
    expect(at('testrun-report', { testrunId: foreign })).toBe('Test run · Testorama')
    expect(at('testrun-report', { testrunId: foreign }, `#${foreign}`)).toBe('Test result · Test run · Testorama')
    expect(at('defect-detail', { defectId: foreign })).toBe('Defect · Testorama')
    // a case id carries no wire prefix: only its ASCII form is its grammar
    expect(at('case-detail', { caseId: 'ünicode-case-id' })).toBe('Test case · Testorama')
  })
  it('a project the listing does not name is left out', () => {
    expect(pageTitle({ name: 'testruns', params: { project: `vp_${PRJ}` }, hash: '' }, LOADED)).toBe('Test runs · Testorama')
  })
})

// ── U4: the live title, through the real route table and the composable ─────

const Stub = defineComponent({ setup: () => () => h('div') })
/** the real table with every component swapped for a stub: the titles
 *  read the route alone */
function stubbed(records: RouteRecordRaw[]): RouteRecordRaw[] {
  return records.map((r) => {
    if (r.redirect) return r
    const out = { ...r, component: Stub } as RouteRecordRaw
    if (r.children) out.children = stubbed(r.children)
    return out
  })
}

let wrapper: VueWrapper | null = null
beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: [] })
  document.title = 'Testorama'
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
})

async function mountTitle() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: stubbed(routes) })
  const Host = defineComponent({
    setup() {
      usePageTitle()
      return () => h(RouterView)
    },
  })
  wrapper = mount(Host, { global: { plugins: [pinia, router] } })
  return router
}

const project = (id: string, name: string, extra: Partial<ProjectItem> = {}): ProjectItem => ({ id, name, createdAt: 1, testruns: 1, ...extra })
const detail = (id: string, title: string): TestRunDetail => ({ id, title, externalRef: '' }) as TestRunDetail
const reportOf = (run: string) => `/spaces/general/projects/demo/testruns/${run}/report`

describe('U4 the title follows the navigation and the data', () => {
  it('changes on navigation and again when the name arrives; run A never names run B', async () => {
    const router = await mountTitle()
    await router.push('/spaces/general/projects/demo/testruns')
    await flushPromises()
    expect(document.title).toBe('Test runs · Testorama')

    useProjectsStore().items = [project('demo', 'demo')]
    await flushPromises()
    expect(document.title).toBe('Test runs · demo · Testorama')

    await router.push(reportOf(RUN_A))
    await flushPromises()
    expect(document.title).toBe('RUN-STV7QT7 · demo · Testorama')

    useRunContextStore().setRun(detail(RUN_A, 'Nightly #141'))
    await flushPromises()
    expect(document.title).toBe('Nightly #141 · demo · Testorama')

    await router.push(`${reportOf(RUN_A)}#${RES}`)
    await flushPromises()
    expect(document.title).toBe('RES-R3S4T5V · Nightly #141 · demo · Testorama')
    usePageNamesStore().set(RES, 'api/login')
    await flushPromises()
    expect(document.title).toBe('api/login · Nightly #141 · demo · Testorama')

    // another test, its name not loaded: never the first test's name
    await router.push(`${reportOf(RUN_A)}#${RES_B}`)
    await flushPromises()
    expect(document.title).toBe('RES-Q9W8E7R · Nightly #141 · demo · Testorama')

    await router.push(reportOf(RUN_B))
    await flushPromises()
    expect(document.title).toBe('RUN-ABCDEF2 · demo · Testorama')

    router.go(-2)
    await flushPromises()
    await flushPromises()
    expect(document.title).toBe('api/login · Nightly #141 · demo · Testorama')
  })

  it('a created project reads by its listed name, never by its id (U3, the live binding)', async () => {
    const router = await mountTitle()
    await router.push(`/spaces/general/projects/${PRJ}/testruns`)
    await flushPromises()
    expect(document.title).toBe('Test runs · Testorama')
    useProjectsStore().items = [project(PRJ, 'Payments')]
    await flushPromises()
    expect(document.title).toBe('Test runs · Payments · Testorama')
  })

  it('a board, its widget and a space are named from their stores', async () => {
    const router = await mountTitle()
    useProjectsStore().items = [project('demo', 'demo', { spaceId: SPACE, spaceName: 'Platform' })]
    const board: Dashboard = {
      id: DASH,
      name: 'row name',
      scope: 'project',
      position: 0,
      doc: { version: 2, name: 'Release health', widgets: [{ id: WID, title: 'Pass rate' }] },
      createdAt: 1,
      updatedAt: 1,
    } as unknown as Dashboard
    useDashboardsStore().upsert('demo', board)

    await router.push(`/spaces/${SPACE}/projects/demo/dashboards/${DASH}/widgets/${WID}`)
    await flushPromises()
    expect(document.title).toBe('Pass rate · Release health · demo · Testorama')

    await router.push(`/spaces/${SPACE}`)
    await flushPromises()
    expect(document.title).toBe('Platform · Testorama')

    await router.push('/spaces/general')
    await flushPromises()
    expect(document.title).toBe('General · Testorama')
  })
})

// ── U5: one writer ──────────────────────────────────────────────────────────

describe('U5 one writer', () => {
  it('document.title is assigned in one file under web/src', () => {
    const root = join(__dirname, '../src')
    const files = (dir: string): string[] =>
      readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
        e.isDirectory() ? files(join(dir, e.name)) : /\.(ts|vue)$/.test(e.name) ? [join(dir, e.name)] : [],
      )
    const writes = files(root).flatMap((f) =>
      (readFileSync(f, 'utf8').match(/document\s*(\.\s*title|\[\s*['"]title['"]\s*\])\s*=(?!=)/g) ?? []).map(() => relative(root, f)),
    )
    expect(writes).toEqual(['composables/usePageTitle.ts'])
  })
})

// ── U6: the views publish the names only they have ──────────────────────────

let viewRouter: ReturnType<typeof createRouter>

async function mountView(view: Component, path: string, props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: stubbed(routes) })
  await router.push(path)
  await router.isReady()
  viewRouter = router
  wrapper = shallowMount(view, { props, global: { plugins: [pinia, router] } })
  await flushPromises()
  await flushPromises()
  return usePageNamesStore()
}

const BASE = '/spaces/general/projects/demo'
const ROW = { id: RES, caseId: CASE, name: 'api/login', stableKey: 'sk', status: 'passed', duration: 5, startMs: 1, stopMs: 6, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1 }

describe('U6 each publishing view writes its name under the right id', () => {
  it('the report: the selected test', async () => {
    apiMock.mockImplementation(async (url: unknown, opts?: unknown) => {
      const filter = String((opts as { params?: { filter?: string } } | undefined)?.params?.filter ?? '')
      if (filter.startsWith('id==')) return { data: [ROW], page: { total: 1 } }
      if (String(url).endsWith(`/testruns/${RUN_A}`)) return { data: detail(RUN_A, 'Nightly #141') }
      return { data: [], page: { total: 0 } }
    })
    const view = (await import('@/views/TestRunReportView.vue')).default
    const names = await mountView(view, `${BASE}/testruns/${RUN_A}/report#${RES}`)
    expect(names.byId[RES]).toBe('api/login')
  })

  it('the standalone test page', async () => {
    apiMock.mockResolvedValue({ data: [ROW] })
    const view = (await import('@/views/ReportExternalView.vue')).default
    const names = await mountView(view, `${BASE}/testruns/${RUN_A}/report/external/${RES}`)
    expect(names.byId[RES]).toBe('api/login')
  })

  it('the test case page, by name and else by full name', async () => {
    apiMock.mockImplementation(async (url: unknown) =>
      String(url).endsWith('/testcases') ? { data: [{ id: CASE, fullName: 'suite.checkout totals' }] } : { data: [], page: { total: 0 } },
    )
    const view = (await import('@/views/CaseDetailView.vue')).default
    const names = await mountView(view, `${BASE}/testcases/${CASE}`)
    expect(names.byId[CASE]).toBe('suite.checkout totals')
  })

  it('the metrics page', async () => {
    apiMock.mockResolvedValue({ data: [{ id: CASE, name: 'checkout totals' }] })
    const view = (await import('@/views/CaseMetricsView.vue')).default
    const names = await mountView(view, `${BASE}/testcases/${CASE}/metrics`)
    expect(names.byId[CASE]).toBe('checkout totals')
  })

  it('the defect view', async () => {
    apiMock.mockImplementation(async (url: unknown) =>
      String(url).endsWith(`/defects/${DFC}`)
        ? { data: { defect: { id: DFC, title: 'Timeout in cart', state: 'new' }, links: [], occurrences: [] } }
        : { data: [] },
    )
    const view = (await import('@/components/defects/DefectView.vue')).default
    const names = await mountView(view, `${BASE}/defects/${DFC}`, {
      project: 'demo',
      defectId: DFC,
      rows: [],
      full: false,
      pagerText: '',
      pagerIndex: 0,
      rowCount: 0,
    })
    expect(names.byId[DFC]).toBe('Timeout in cart')
  })

  it('Settings: the open section, legacy links included', async () => {
    const view = (await import('@/views/SettingsView.vue')).default
    let names = await mountView(view, '/settings?section=labels')
    expect(names.byId.settings).toBe('Labels and properties')
    wrapper?.unmount()
    names = await mountView(view, '/settings?section=integrations')
    expect(names.byId.settings).toBe('Template variables')
    wrapper?.unmount()
    names = await mountView(view, '/settings?section=reports')
    expect(names.byId.settings).toBe('Reports')
    wrapper?.unmount()
    names = await mountView(view, '/settings?section=filters')
    expect(names.byId.settings).toBe('Filter groups')
    wrapper?.unmount()
    names = await mountView(view, '/settings?scope=global&section=general')
    expect(names.byId.settings).toBe('Server')
  })

  it('Preferences: the open section', async () => {
    const view = (await import('@/views/PreferencesView.vue')).default
    const names = await mountView(view, '/preferences/defaults')
    expect(names.byId.preferences).toBe('Defaults')
  })
})

// a view files a name under the id it LOADED, never under the address's
describe('U6 the next address never takes the last name', () => {
  const NEXT = '1b4f0e9851971998e732078544c96b36'
  const held = () => new Promise<never>(() => {})

  it('the test case page, while the next case is held', async () => {
    apiMock.mockResolvedValue({ data: [{ id: CASE, name: 'checkout totals' }], page: { total: 1 } })
    const view = (await import('@/views/CaseDetailView.vue')).default
    const names = await mountView(view, `${BASE}/testcases/${CASE}`)
    apiMock.mockImplementation(held)
    await viewRouter.push(`${BASE}/testcases/${NEXT}`)
    await flushPromises()
    expect(names.byId[NEXT]).toBeUndefined()
  })

  it('the metrics page, when the last answer lands late', async () => {
    let answer: (v: unknown) => void = () => {}
    apiMock.mockImplementationOnce(() => new Promise((resolve) => { answer = resolve }))
    apiMock.mockImplementation(held)
    const view = (await import('@/views/CaseMetricsView.vue')).default
    const names = await mountView(view, `${BASE}/testcases/${CASE}/metrics`)
    await viewRouter.push(`${BASE}/testcases/${NEXT}/metrics`)
    answer({ data: [{ id: CASE, name: 'checkout totals' }] })
    await flushPromises()
    expect(names.byId[NEXT]).toBeUndefined()
    expect(names.byId[CASE]).toBe('checkout totals')
  })
})
