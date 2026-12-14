/**
 * Per-pane scroll law spec (add-ui-refactor → add-report-redesign): the
 * report surfaces must never grow a document-level scrollbar — the
 * document and the shell never scroll, each pane scrolls itself. jsdom
 * does not apply SFC styles to getComputedStyle (vitest stubs CSS), so
 * the regression pin asserts the overflow MODEL at its source: the raw
 * style rules that establish it (base.css, App.vue, the two-panel
 * report view, the external view) plus the DOM structure that carries
 * it (the report's grid, its own scrolling columns).
 *
 * The screenshot regression this pins: a global scrollbar appearing
 * beside a pane's own — any of these rules going missing reproduces it.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the report's tree and detail reads go through swrApi (lib/reportCache.ts:98),
// which builds its cache key with the client's own buildUrl: the mock keeps the real one
vi.mock('@/api/client', async () => {
  return {
    buildUrl: (await vi.importActual<typeof import('@/api/client')>('@/api/client')).buildUrl,
    api: vi.fn(),
    apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
    storedKey: () => '',
    storeKey: () => {},
    ApiError: class extends Error {},
  }
})
vi.spyOn(console, 'error').mockImplementation(() => {})

/** source text of a workspace file (vitest stubs CSS and `?raw` returns
 *  empty — read the bytes straight off disk instead). */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}

const baseCss = src('../src/styles/base.css')
const appVue = src('../src/App.vue')
const reportVue = src('../src/views/TestRunReportView.vue')
// R3 (Block 0): the detail payload — and its .rp-detail scroll rule —
// moved into ReportDetailBody.vue (the wide pane and the compact
// sheet render the same body); the scroll law follows the rule
const detailBodyVue = src('../src/components/report/ReportDetailBody.vue')
const externalVue = src('../src/views/ReportExternalView.vue')
const viewerVue = src('../src/components/report/ReportViewer.vue')
const fullscreenVue = src('../src/components/ui/TorFullscreen.vue')

/** true when a CSS rule `selector { … decl … }` exists in source (the
 *  selector must start a rule — plain indexOf would match prose in
 *  comments, e.g. "body" in the file header). */
function ruleHas(source: string, selector: string, decl: string): boolean {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const re = new RegExp(`(^|[{};\n])${esc(selector)}\\s*\\{[^}]*${esc(decl)}`)
  return re.test(source)
}

describe('per-pane scroll law — the document never scrolls', () => {
  it('base.css: body is overflow:hidden and #app fills the viewport', () => {
    expect(ruleHas(baseCss, 'body', 'overflow: hidden')).toBe(true)
    expect(ruleHas(baseCss, '#app', 'height: 100%')).toBe(true)
  })

  it('App.vue: the shell is a fixed 100dvh grid with overflow hidden; ONLY the content pane scrolls', () => {
    expect(ruleHas(appVue, '.shell', 'height: 100dvh')).toBe(true)
    expect(ruleHas(appVue, '.shell', 'overflow: hidden')).toBe(true)
    expect(ruleHas(appVue, '.content', 'overflow-y: auto')).toBe(true)
    // fix round (height overflow): the uncapped report column is the
    // pane's own world — flush edges and NO scroll of its own
    expect(ruleHas(appVue, '.content.uncapped', 'padding: 0')).toBe(true)
    expect(ruleHas(appVue, '.content.uncapped', 'overflow: hidden')).toBe(true)
  })

  it('the report: the two-panel grid fills its pane box (100% under the shell, 100dvh bare) — the columns scroll themselves', () => {
    // fix round (height overflow): under the app shell .rp is 100% of
    // .content.uncapped (100dvh overflowed by the topbar and scrolled
    // the whole report); bare (?nav=0) owns the viewport — dvh there
    expect(ruleHas(reportVue, '.rp', 'height: 100%')).toBe(true)
    expect(ruleHas(reportVue, '.rp-bare', 'height: 100dvh')).toBe(true)
    expect(ruleHas(reportVue, '.rp-tabpane', 'overflow-y: auto')).toBe(true)
    expect(ruleHas(detailBodyVue, '.rp-detail', 'overflow-y: auto')).toBe(true)
  })

  it('the full-size dialog scrolls inside its own body, never the page', () => {
    // the dialog is a TorFullscreen artifact since the S6 migration: the panel's
    // body is the flex child that owns the shrink (`.tor-fs-body`, TorFullscreen.vue
    // `min-height: 0` + `overflow-y: auto`), and the report's own column keeps its
    // scroll (TestRunReportView.vue `.rp-fullsize-body`, the centered reading column)
    expect(ruleHas(reportVue, '.rp-fullsize-body', 'overflow-y: auto')).toBe(true)
    expect(ruleHas(fullscreenVue, '.tor-fs-body', 'min-height: 0')).toBe(true)
    expect(ruleHas(fullscreenVue, '.tor-fs-body', 'overflow-y: auto')).toBe(true)
  })

  it('the external view is a plain document surface (chrome-free page — it scrolls itself)', () => {
    expect(ruleHas(externalVue, '.ext', 'min-height: 100dvh')).toBe(true)
  })

  it('the wrapped viewer: the frame scrolls INSIDE itself, the pane box does not', () => {
    expect(ruleHas(viewerVue, '.viewer', 'min-height: 0')).toBe(true)
    expect(ruleHas(viewerVue, '.viewer-frame', 'border: 0')).toBe(true)
  })
})

describe('per-pane scroll law — DOM structure', () => {
  // the report mount pulls the allure viewer chain
  // (@allurereport/web-components) — on a shared box with parallel Go
  // race suites that init can exceed the default timeout (pure
  // contention, not a regression). 90s keeps the pin intact.
  it('the report renders the two-panel grid with its own scrolling columns', { timeout: 90_000 }, async () => {
    const apiMock = vi.mocked((await import('@/api/client')).api)
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined | (string | number)[]> }) => {
      const u = String(url)
      const node = opts?.params?.node
      if (u.includes('/results/tree')) {
        // root: one group; its level: nothing more (a sane acyclic tree)
        return {
          data: node
            ? { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: node, children: [], truncated: false, totalChildren: 0, results: 0 }
            : {
              groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
              children: [
                { type: 'group', key: 'Demo', name: 'Demo', path: 'g:Demo', counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true },
              ],
              truncated: false, totalChildren: 1, results: 1,
            },
        }
      }
      if (u.includes('/testruns/') && u.includes('/results') && u.includes('api')) {
        return { data: [], page: { total: 0 } }
      }
      if (u.includes('/report/awesome/')) return []
      if (u.includes('/report') && !u.includes('/report/')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
      return { data: {} }
    })
    const TestRunReportView = (await import('@/views/TestRunReportView.vue')).default
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const router = createRouter({ history: createMemoryHistory(), routes })
    // the routes are space-scoped (router/routes.ts:255, `/spaces/:spaceId/projects/:project/testruns/:testrunId/report`):
    // a child RouterLink resolving a route that needs spaceId threw 'Missing required param "spaceId"' on the legacy path
    await router.push('/spaces/general/projects/demo/testruns/l1/report')
    document.body.innerHTML = ''
    setActivePinia(createPinia()) // the report uses the toast store
    const w = mount(TestRunReportView, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="testrun-report"]').exists()).toBe(true)
    expect(w.find('.rp-left').exists()).toBe(true)
    expect(w.find('.rp-right').exists()).toBe(true)
    // sticky filter cluster + the scrolling tree column + the scrolling detail
    expect(w.find('.rp-controls').exists()).toBe(true)
    expect(w.find('[data-testid="results-tree-sidebar"]').exists()).toBe(true)
    w.unmount()
    document.body.innerHTML = ''
  })
})

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => {
  document.body.innerHTML = ''
})
