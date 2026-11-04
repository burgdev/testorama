/**
 * Per-pane scroll law spec (openspec add-ui-refactor): the run-detail
 * page must never grow a document-level scrollbar — the document and the
 * shell never scroll, each pane scrolls itself, and the wrapped viewer
 * scrolls inside its own frame. jsdom does not apply SFC styles to
 * getComputedStyle (vitest stubs CSS), so the regression pin asserts the
 * overflow MODEL at its source: the raw style rules that establish it
 * (base.css, App.vue, TestRunDetailView.vue, ReportDialog.vue) plus the
 * DOM structure that carries it (body-level fixed dialog, in-pane frame).
 *
 * The screenshot regression this pins: a global scrollbar appearing
 * beside the pane's own — any of these rules going missing reproduces it.
 */
import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// the composed pane body fetches its doc through the api client — stub
// it (scroll law only pins structure; resultViewerPane.spec pins data)
vi.mock('@/api/client', async () => {
  return {
    api: vi.fn().mockResolvedValue({ data: { series: [] } }),
    apiBlob: vi.fn().mockResolvedValue(new Blob([''])),
    storedKey: () => '',
    storeKey: () => {},
    ApiError: class extends Error {},
  }
})

/** source text of a workspace file (vitest stubs CSS and `?raw` returns
 *  empty — read the bytes straight off disk instead). */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}

const baseCss = src('../src/styles/base.css')
const appVue = src('../src/App.vue')
const detailVue = src('../src/views/TestRunDetailView.vue')
const dialogVue = src('../src/components/report/ReportDialog.vue')
const viewerVue = src('../src/components/report/ReportViewer.vue')
const paneVue = src('../src/components/report/ResultViewerPane.vue')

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
  })

  it('run detail: the result pane is a FIXED-HEIGHT box that itself never overflows', () => {
    // sticky top 16 + topbar 48 + content bottom padding 24 = 88 — the
    // pane exactly fits the scrollport, so only .content (a pane) can
    // ever scroll, never the document
    expect(ruleHas(detailVue, '.result-pane', 'height: calc(100dvh - 88px)')).toBe(true)
    expect(ruleHas(detailVue, '.result-pane', 'overflow: hidden')).toBe(true)
  })

  it('the composed pane body is the pane\'s OWN scrolling surface (no frame needed)', () => {
    // web slice 2 (D0.3): the single-test pane is composed, not an
    // iframe — .pane stays overflow:hidden; the BODY carries the scroll
    expect(ruleHas(paneVue, '.pane', 'overflow: hidden')).toBe(true)
    expect(ruleHas(paneVue, '.pane-body', 'overflow-y: auto')).toBe(true)
    expect(ruleHas(paneVue, '.pane-body', 'min-height: 0')).toBe(true)
  })

  it('the wrapped viewer: the frame scrolls INSIDE itself, the pane box does not', () => {
    expect(ruleHas(viewerVue, '.viewer', 'min-height: 0')).toBe(true)
    expect(ruleHas(viewerVue, '.viewer-frame', 'border: 0')).toBe(true)
  })

  it('the report dialog lives OUTSIDE the shell flow: body-level fixed overlay', () => {
    expect(ruleHas(dialogVue, '.rd-backdrop', 'position: fixed')).toBe(true)
    expect(ruleHas(dialogVue, '.rd-backdrop', 'inset: 0')).toBe(true)
    expect(ruleHas(dialogVue, '.rd-body', 'min-height: 0')).toBe(true)
  })
})

describe('per-pane scroll law — DOM structure', () => {
  // this mount pulls the full allure viewer chain (ReportStyleView →
  // @allurereport/web-components) — on a shared box with parallel Go
  // race suites, that init alone can exceed the 20s default (verified
  // failing with HEAD App.vue AND without the node:crypto alias — pure
  // contention, not a regression). 90s keeps the pin intact.
  it('the dialog mounts at body level (never inside a scrolling pane)', { timeout: 90_000 }, async () => {
    const ReportDialog = (await import('@/components/report/ReportDialog.vue')).default
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const { routes } = await import('@/router/routes')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects/demo/testruns/l')
    document.body.innerHTML = ''
    const w = mount(ReportDialog, {
      props: { testrunId: 'l', title: 'R', externalHref: '/testruns/l/report/' },
      global: { plugins: [router] },
      attachTo: document.body,
    })
    // body-level in BOTH modes: split dock (default) and fullscreen
    // overlay — the testid depends on the mode
    const bodyLevel = document.body.querySelector(
      ':scope > [data-testid="report-dialog-split"], :scope > [data-testid="report-dialog"]')
    expect(bodyLevel).not.toBeNull() // direct child of body, outside #app
    // D0.4: the body is the composed style view (no iframe in the dialog —
    // the style view scrolls inside .rd-body)
    expect(bodyLevel?.querySelector('[data-testid="report-style-view"]')).not.toBeNull()
    expect(bodyLevel?.querySelector('iframe')).toBeNull()
    w.unmount()
    document.body.innerHTML = ''
  })

  it('the pane renders its scrolling body: the composed detail inside .pane-body', async () => {
    const ResultViewerPane = (await import('@/components/report/ResultViewerPane.vue')).default
    const result = {
      id: 'r1', caseId: 'c', stableKey: 'sk', status: 'passed' as const, duration: 1,
      startMs: 1, stopMs: 2, retryOf: '', isLatest: true, flaky: false,
      flakyHint: false, seq: 1, createdAt: 1, name: 't',
    }
    const w = mount(ResultViewerPane, {
      props: { project: 'p', testrunId: 'l', result, reportMode: 'embedded' },
    })
    expect(w.find('.pane > .pane-body').exists()).toBe(true)
    expect(w.find('.pane-body > [data-testid="composed-result-detail"]').exists()).toBe(true)
    // no iframe anymore: the pane is composed, not wrapped
    expect(w.find('iframe').exists()).toBe(false)
    w.unmount()
  })
})
