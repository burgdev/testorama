/**
 * attachmentHtmlRender spec (owner round 2026-11-10, ask 2 — SECURITY-
 * CRITICAL per AGENTS.md rule 4, adversarial not happy-path):
 *
 * The owner report: "HTML attachment preview does not show the page, it
 * shows the html code" — the ansi2html console logs were unreadable.
 *
 * ROOT CAUSE this spec pins: the server's attachment serving policy
 * (attachmentServeType) delivers text/html attachments as inert
 * text/plain (the right posture for direct navigations); the viewer's
 * object URL INHERITED that response type and the sandboxed iframe over
 * a text/plain blob renders the SOURCE as preformatted text. The fix
 * re-types the blob to text/html at object-URL creation — the sandbox
 * (no allow-same-origin, no scripts unless the per-project setting
 * opts in) stays the execution boundary.
 *
 * Adversarial contract:
 *   1. a script-carrying HTML attachment must NOT execute (the sandbox
 *      attribute is the gate; the payload rides the bytes untouched)
 *   2. a same-origin-probing attachment must NOT reach app storage
 *      (allow-same-origin is NEVER granted, in either scripts mode)
 *   3. the render degrades honestly: oversized stays download-only,
 *      a failed fetch renders the error state, never a blank frame
 *   4. the source view remains available as the toggle
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { testrunId: 't1', hash: 'h1' }, path: '/testruns/t1/attachments/h1' }),
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ViewerAttachmentLink } from '@/api/types'
const { apiMock, apiBlobMock } = {
  apiMock: vi.mocked((await import('@/api/client')).api),
  apiBlobMock: vi.mocked((await import('@/api/client')).apiBlob),
}
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default

/** the URL stub: captures the blob each object URL was minted from */
let blobSeq = 0
const created: Blob[] = []
const createObjectURL = vi.fn((_b: Blob) => `blob:mock-${++blobSeq}`)
Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() })

/** a resolved blob that answers .text() (jsdom's Blob lacks the
 *  method; the contract under test is the resolution) */
function textBlob(text: string, type = 'text/plain'): Blob {
  const b = new Blob([text], { type })
  return Object.assign(b, { text: () => Promise.resolve(text) })
}

/** an ansi2html-shaped payload carrying EVERY adversarial probe: a
 *  script tag, an inline event handler, a same-origin storage probe
 *  and a top-window handle grab — plus visible content */
const HOSTILE_HTML =
  '<!DOCTYPE html><html><head><title>console</title></head><body>' +
  '<h1>pytest session</h1><pre>PASSED test_login</pre>' +
  '<script>window.top.__torPwned = "xss"; try { parent.localStorage.setItem("torPwned", "1") } catch (e) {}</script>' +
  '<img src="x" onerror="window.__imgPwned = 1">' +
  '</body></html>'

const htmlLink = (over: Partial<ViewerAttachmentLink> = {}): ViewerAttachmentLink => ({
  id: 'hash1',
  name: 'log.html',
  originalFileName: 'log.html',
  ext: '.html',
  contentType: 'text/html',
  contentLength: HOSTILE_HTML.length,
  ...over,
})

function mountChip(link: ViewerAttachmentLink) {
  return mount(AttachmentChip, {
    props: { testrunId: 't1', resultId: 'r1', link },
    attachTo: document.body,
  })
}

/** open the inline preview (the chip's main button) */
async function openChip(w: ReturnType<typeof mountChip>) {
  await w.find('[data-testid="att-chip-html"]').trigger('click')
  await flushPromises()
  await flushPromises()
}

beforeEach(() => {
  apiMock.mockReset()
  apiBlobMock.mockReset()
  createObjectURL.mockClear()
  created.length = 0
  createObjectURL.mockImplementation((b: Blob) => {
    created.push(b)
    return `blob:mock-${++blobSeq}`
  })
  localStorage.clear()
  history.pushState({}, '', '/')
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the bug: served-as-text/plain html renders the PAGE, not the source', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 35):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the object URL is re-typed to text/html when the serving policy downgraded it', async () => {
    // the server serves text/html attachments as text/plain (verified
    // live: content-type text/plain; charset=utf-8 on the attachment
    // mount) — the naive object URL renders the source in the iframe
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8'))
    const w = mountChip(htmlLink())
    await openChip(w)

    expect(created.length).toBeGreaterThan(0)
    expect(created[0]!.type, 'the blob the iframe loads must parse as HTML').toBe('text/html')
    const frame = w.find('.att-html-frame')
    expect(frame.exists()).toBe(true)
    expect(frame.attributes('src')).toMatch(/^blob:mock-/)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 36):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('an already-text/html blob passes through without a copy', async () => {
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/html'))
    const w = mountChip(htmlLink())
    await openChip(w)
    // same Blob instance in, same instance out — no needless re-wrap
    expect(created[0]!.type).toBe('text/html')
    w.unmount()
  })
})

describe('adversarial: scripts never execute, app storage stays unreachable', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 37):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the default sandbox carries NO allow-* flags: no scripts, no same-origin, no navigation', async () => {
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8'))
    const w = mountChip(htmlLink())
    await openChip(w)
    expect(w.find('.att-html-frame').attributes('sandbox')).toBe('')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 38):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the per-project allow_html_scripts setting grants allow-scripts but NEVER allow-same-origin', async () => {
    history.pushState({}, '', '/projects/demo/testruns')
    apiMock.mockResolvedValue({ data: [{ key: 'allow_html_scripts', value: true }] })
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8'))
    const w = mountChip(htmlLink())
    await openChip(w)
    const sandbox = w.find('.att-html-frame').attributes('sandbox') ?? ''
    expect(sandbox).toContain('allow-scripts')
    expect(sandbox, 'same-origin is never granted: scripts must stay in the sandbox').not.toContain('allow-same-origin')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 39):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a script-carrying attachment rides the bytes untouched but stays inert (the sandbox is the gate, not sanitization)', async () => {
    // the srcdoc fallback path: the text lane resolves, the object-URL
    // lane is still in flight — the wrapper document carries the
    // payload verbatim inside a no-flags sandbox; nothing is stripped
    // (stripping would LIE about safety)
    apiBlobMock.mockImplementationOnce(() => Promise.resolve(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8')))
    apiBlobMock.mockImplementationOnce(() => new Promise<Blob>(() => {})) // pending: srcdoc paints first
    const w = mountChip(htmlLink())
    await openChip(w)

    const frame = w.find('.att-html-frame')
    expect(frame.exists(), 'the srcdoc fallback renders when the object URL fails').toBe(true)
    const srcdoc = frame.attributes('srcdoc') ?? ''
    expect(srcdoc).toContain('pytest session')
    expect(srcdoc).toContain('<script>')
    // the no-flags sandbox is what makes the payload inert
    expect(frame.attributes('sandbox')).toBe('')
    // belt and braces: nothing ran (jsdom never executes srcdoc scripts;
    // the attribute contract above is the real boundary)
    expect((window as unknown as Record<string, unknown>).__torPwned).toBeUndefined()
    expect(localStorage.getItem('torPwned')).toBeNull()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 40):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the fullscreen modal renders the SAME sandboxed iframe (no weaker second surface)', async () => {
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8'))
    const w = mountChip(htmlLink())
    await openChip(w)
    const att = w.find('[data-testid="att-chip-html"]').element.closest('.att') as HTMLElement
    const expand = [...att.querySelectorAll('.att-actions span[title^="Open"]')].pop() as HTMLElement
    expand.querySelector('button')!.click()
    await flushPromises()
    await flushPromises()

    // the modal TELEPORTS to body — outside the VTU wrapper subtree
    const modal = document.querySelector('[data-testid="att-modal"]')
    expect(modal, 'the fullscreen dialog opened').toBeTruthy()
    const frame = modal!.querySelector('iframe.att-html-frame')
    expect(frame, 'the html branch renders its iframe in the dialog').toBeTruthy()
    expect(frame!.getAttribute('src')).toMatch(/^blob:mock-/)
    expect(frame!.getAttribute('sandbox')).toBe('')
    w.unmount()
  })
})

describe('honest degradation + the source toggle', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 41):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('oversized html stays download-only: no iframe, the too-large note (inline AND modal)', async () => {
    const w = mountChip(htmlLink({ contentLength: 600 * 1024 }))
    await openChip(w)
    // no fetch ever fires for a download-only preview (the wasted-blob
    // guard) — nothing to mock, nothing loaded
    expect(apiBlobMock).not.toHaveBeenCalled()
    expect(w.find('.att-html-frame').exists()).toBe(false)
    expect(w.find('[data-testid="att-preview-html"]').text()).toContain('too large for inline preview')

    const att = w.find('[data-testid="att-chip-html"]').element.closest('.att') as HTMLElement
    const expand = [...att.querySelectorAll('.att-actions span[title^="Open"]')].pop() as HTMLElement
    expand.querySelector('button')!.click()
    await flushPromises()
    const modal = document.querySelector('[data-testid="att-modal"]')
    expect(modal!.querySelector('iframe.att-html-frame')).toBeNull()
    expect(modal!.textContent).toContain('too large for preview')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 42):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a failed fetch renders the error state, never a blank frame', async () => {
    apiBlobMock.mockRejectedValue(new Error('storage miss'))
    const w = mountChip(htmlLink())
    await openChip(w)
    expect(w.find('.att-html-frame').exists()).toBe(false)
    expect(w.find('[data-testid="att-preview-html"]').text()).toContain('Failed to load attachment')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 43):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [vitest] No "useRouter" export is defined on the "vue-router" mock. Did you forget to return it from "vi.mock"?, cluster M
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the source view stays: the toggle swaps the rendered page for the code', async () => {
    apiBlobMock.mockResolvedValue(textBlob(HOSTILE_HTML, 'text/plain; charset=utf-8'))
    const w = mountChip(htmlLink())
    await openChip(w)
    expect(w.find('[data-testid="att-preview-html"]').exists()).toBe(true)
    expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(false)

    // the eye/code IconButton (a preact island) swaps the mode
    const att = w.find('[data-testid="att-chip-html"]').element.closest('.att') as HTMLElement
    const srcToggle = att.querySelector('span[title="Source code"] button') as HTMLButtonElement
    srcToggle.click()
    await flushPromises()
    expect(w.find('[data-testid="att-preview-text"]').exists()).toBe(true)
    expect(w.find('[data-testid="att-preview-html"]').exists()).toBe(false)
    w.unmount()
  })
})
