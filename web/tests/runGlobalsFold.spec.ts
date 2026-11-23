/**
 * RunGlobalsFold spec (openspec add-run-artifacts, task 5): the web
 * fold over the run detail envelope's globals section.
 *
 *   render     the fold renders FROM THE ENVELOPE'S globals key: two C2
 *              CollapsibleSections (errors FIRST), collapsed by default,
 *              counts on the headers, and NOTHING when the key is absent
 *              (a clean run never sees a fold). No fetch happens on
 *              render: the previews ride the detail response.
 *   errors     each error row carries the capped 4 KiB preview
 *              (ANSI-clean) and the Open full action: the full body is
 *              fetched from /artifacts/{id} ONLY on open, into the C2
 *              expand dialog (role=dialog + aria-modal, focus lands
 *              inside, Esc closes and returns focus to the trigger).
 *   viewer     attachment-kind rows (and the stdout/stderr captures)
 *              render through the EXISTING AttachmentChip: the byte-URL
 *              override points it at the run's /artifacts/{id} endpoint
 *              (the chip's own preview/modal/download do the rest); a
 *              pending attachment honestly says its bytes never landed.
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

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { RunArtifactView, RunGlobalsSection } from '@/api/types'
const { apiBlobMock } = { apiBlobMock: vi.mocked((await import('@/api/client')).apiBlob) }
const RunGlobalsFold = (await import('@/components/report/RunGlobalsFold.vue')).default

const art = (over: Partial<RunArtifactView>): RunArtifactView => ({
  id: 'ga1', kind: 'error', name: 'error', size: 0, source: 'api', createdAt: 100, ...over,
})

/** the fixture mirrors the TUI globals spec's shape: 2 errors, a landed
 *  attachment, a pending one, and one stdout capture */
const globals = (): RunGlobalsSection => ({
  counts: { errors: 2, attachments: 2, stdout: 1, stderr: 0, total: 5 },
  artifacts: [
    art({ id: 'ge1', kind: 'error', name: 'environment bootstrap failed', body: '\u001b[31mRuntimeError\u001b[0m: DB unreachable', environment: 'default', source: 'ingested' }),
    art({ id: 'ge2', kind: 'error', name: 'exit code 139', body: 'runner segfaulted after teardown\nsignal: segmentation fault', truncated: true, source: 'cli' }),
    art({ id: 'ga3', kind: 'attachment', name: 'ci-stdout.log', mime: 'text/plain', size: 2048, hash: 'ab12', source: 'ingested' }),
    art({ id: 'ga4', kind: 'attachment', name: 'late-video.webm', mime: 'video/webm', pending: true, source: 'ingested', environment: 'ci' }),
    art({ id: 'gs5', kind: 'stdout', name: 'stdout', mime: 'text/plain; charset=utf-8', size: 96, body: 'running 3 tests…', source: 'cli' }),
  ],
})

/** S6: the full-body rung rides ?fs=globals:<id> (useOverlayRoute) —
 *  every mount carries a real router (memory history) */
async function makeRouter() {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push('/report')
  return router
}

async function mountFold(g: RunGlobalsSection | null) {
  const router = await makeRouter()
  const w = mount(RunGlobalsFold, {
    props: { project: 'demo', testrunId: 'l1', globals: g },
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  return w
}

/** TorFullscreen's exit shrink runs 320ms before its layer pops */
const settleClose = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 400))
  await flushPromises()
}

/** open a fold by its header testid and return the toggle button */
type FoldWrap = Awaited<ReturnType<typeof mountFold>>
async function openFold(w: FoldWrap, title: string) {
  const btn = w.findAll('button.csec-head').find((b) => b.text().includes(title))
  if (!btn) throw new Error(`fold ${title} not found`)
  await btn.trigger('click')
  return btn
}

/** a resolved blob that answers .text() (jsdom's Blob lacks the
 *  method; the browser contract under test is the resolution, not
 *  the Blob API surface) */
function textBlob(text: string): Blob {
  const b = new Blob([text], { type: 'text/plain' })
  return Object.assign(b, { text: () => Promise.resolve(text) })
}

beforeEach(() => {
  apiBlobMock.mockReset()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the render law (from the envelope, nothing fetched)', () => {
  it('renders NOTHING when the globals key is absent (a clean run never sees a fold)', async () => {
    const w = await mountFold(null)
    expect(w.find('[data-testid="run-globals-fold"]').exists()).toBe(false)
    expect(w.text()).toBe('')
    w.unmount()
  })

  it('renders NOTHING for an empty section (every count zero)', async () => {
    const w = await mountFold({ counts: { errors: 0, attachments: 0, stdout: 0, stderr: 0, total: 0 }, artifacts: [] })
    expect(w.find('[data-testid="run-globals-fold"]').exists()).toBe(false)
    w.unmount()
  })

  it('two C2 folds, ERRORS FIRST, collapsed by default, counts on the headers, no fetch on render', async () => {
    const w = await mountFold(globals())
    const heads = w.findAll('button.csec-head')
    expect(heads.length).toBe(2)
    // errors lead (the TUI's order)
    expect(heads[0]!.text()).toContain('Global errors')
    expect(heads[0]!.text()).toContain('2')
    expect(heads[1]!.text()).toContain('Global attachments')
    // 2 attachments + the stdout capture ride the attachments fold
    expect(heads[1]!.text()).toContain('3')
    // collapsed by default (the C2 disclosure grammar)
    expect(heads[0]!.attributes('aria-expanded')).toBe('false')
    expect(heads[1]!.attributes('aria-expanded')).toBe('false')
    // the previews ride the detail response: NOTHING is fetched
    expect(apiBlobMock).not.toHaveBeenCalled()
    w.unmount()
  })
})

describe('error rows: the capped preview + the open-full expand', () => {
  it('each error carries name, environment, source and the ANSI-clean capped preview', async () => {
    const w = await mountFold(globals())
    await openFold(w, 'Global errors')
    const rows = w.findAll('[data-testid="global-error"]')
    expect(rows.length).toBe(2)
    const first = rows[0]!.text()
    expect(first).toContain('environment bootstrap failed')
    expect(first).toContain('default')
    expect(first).toContain('ingested')
    // the preview renders with escapes stripped (the no-leak law)
    const pre = rows[0]!.find('[data-testid="global-error-preview"]')
    expect(pre.text()).toBe('RuntimeError: DB unreachable')
    // the truncated row says so honestly
    expect(rows[1]!.text()).toContain('preview cut at 4 KiB')
    w.unmount()
  })

  it('Open full fetches the body endpoint ONLY on click, into the ?fs=globals rung; Esc closes and returns focus', async () => {
    apiBlobMock.mockResolvedValue(textBlob('RuntimeError: DB unreachable\n' + 'frame line\n'.repeat(900)))
    const w = await mountFold(globals())
    await openFold(w, 'Global errors')
    // still nothing fetched: only the click opens the body plane
    expect(apiBlobMock).not.toHaveBeenCalled()
    const btn = w.findAll('[data-testid="global-error-open-full"]')[0]!
    // jsdom does not focus on synthetic clicks: focus the trigger the
    // way a real click would (the layer stack captures the opener for
    // the return)
    ;(btn.element as HTMLButtonElement).focus()
    await btn.trigger('click')
    await flushPromises()
    // the run-scoped body endpoint, project + testrun + id encoded
    expect(apiBlobMock).toHaveBeenCalledTimes(1)
    expect(apiBlobMock.mock.calls[0]![0]).toBe('/api/v1/projects/demo/testruns/l1/artifacts/ge1')
    // S6: the rung is ?fs=globals:<id> on the TorFullscreen engine —
    // modal semantics, focus lands on the panel, the title names it
    const dialog = document.body.querySelector('[data-testid="tor-fullscreen"]')!
    expect(dialog).toBeTruthy()
    expect(dialog.getAttribute('role')).toBe('dialog')
    expect(dialog.getAttribute('aria-modal')).toBe('true')
    const labelledBy = dialog.getAttribute('aria-labelledby')
    expect(labelledBy).toBeTruthy()
    expect(document.getElementById(labelledBy!)?.textContent).toContain('environment bootstrap failed')
    expect(document.activeElement).toBe(dialog)
    // the FULL body (beyond the 4 KiB preview) renders
    const body = dialog.querySelector('[data-testid="global-error-full-body"]')
    expect(body!.textContent).toContain('frame line')
    expect(body!.textContent!.length).toBeGreaterThan(4096)
    // Esc closes the fullscreen and returns focus to the trigger
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await settleClose()
    expect(document.body.querySelector('[data-testid="global-error-full-body"]')).toBeNull()
    expect(document.activeElement).toBe(btn.element)
    w.unmount()
  })

  it('focus lands on the panel BEFORE the body resolves (the fetch window never leaves focus behind)', async () => {
    let release!: (b: Blob) => void
    apiBlobMock.mockImplementation(
      async () => new Promise<Blob>((res) => (release = res)),
    )
    const w = await mountFold(globals())
    await openFold(w, 'Global errors')
    const btn = w.findAll('[data-testid="global-error-open-full"]')[0]!
    ;(btn.element as HTMLButtonElement).focus()
    await btn.trigger('click')
    // the rung's route write settles (one microtask batch): the panel
    // opens and the fetch FIRES — then stays pending
    await flushPromises()
    // the fetch is STILL PENDING, yet the fullscreen panel already
    // holds focus (the layer takes focus on open, before any load)
    expect(apiBlobMock).toHaveBeenCalledTimes(1)
    const dialog = document.body.querySelector('[data-testid="tor-fullscreen"]')!
    expect(document.activeElement).toBe(dialog)
    release(textBlob('the late body'))
    await flushPromises()
    expect(document.body.querySelector('[data-testid="global-error-full-body"]')!.textContent).toContain('the late body')
    w.unmount()
  })

  it('CONTAINMENT (S6): while the fullscreen is open every body child outside its layer is inert (§7.3 M3b — the stack owns it, no Tab handler)', async () => {
    apiBlobMock.mockResolvedValue(textBlob('body'))
    const w = await mountFold(globals())
    await openFold(w, 'Global errors')
    await w.findAll('[data-testid="global-error-open-full"]')[0]!.trigger('click')
    await flushPromises()
    const layer = document.body.querySelector('[data-tor-layer]')
    expect(layer).toBeTruthy()
    // the fold's mount sits OUTSIDE the layer container: its
    // body-level ancestor is inert — the page behind the modal is
    // unreachable by Tab by construction
    const foldRoot = w.element as HTMLElement
    const bodyChild = foldRoot.closest('body > *')
    expect(bodyChild && bodyChild !== layer).toBeTruthy()
    expect(bodyChild!.hasAttribute('inert')).toBe(true)
    // the layer container itself (the fullscreen) is NOT inert
    expect(layer!.hasAttribute('inert')).toBe(false)
    w.unmount()
  })

  it('a failed full-body fetch renders the honest error state, never a stuck dialog', async () => {
    apiBlobMock.mockRejectedValue(new Error('artifact pruned'))
    const w = await mountFold(globals())
    await openFold(w, 'Global errors')
    await w.findAll('[data-testid="global-error-open-full"]')[0]!.trigger('click')
    await flushPromises()
    const dialog = document.body.querySelector('[data-testid="tor-fullscreen"]')!
    expect(dialog.querySelector('[role="alert"]')!.textContent).toContain('artifact pruned')
    w.unmount()
  })
})

describe('the attachment viewer reuse (never re-invented)', () => {
  it('attachment + capture rows render through AttachmentChip, pointed at the run-artifact body endpoint', async () => {
    const w = await mountFold(globals())
    await openFold(w, 'Global attachments')
    // the landed text attachment + the stdout capture: text-plane chips
    expect(w.find('[data-att-kind="text"]').exists()).toBe(true)
    const chips = w.findAllComponents({ name: 'AttachmentChip' })
    expect(chips.length).toBe(2)
    // name + size ride the chip row (the viewer's own anatomy)
    const rows = w.find('.rgf').element.textContent ?? ''
    expect(rows).toContain('ci-stdout.log')
    expect(rows).toContain('2.0 KiB')
    expect(rows).toContain('stdout')
    // the pending attachment: an honest muted row, never a viewer
    const pending = w.find('[data-testid="global-attachment-pending"]')
    expect(pending.exists()).toBe(true)
    expect(pending.text()).toContain('late-video.webm')
    expect(pending.text()).toContain('bytes never landed')
    w.unmount()
  })

  it('opening a chip fetches the RUN-PLANE body URL (the override), never the per-result attachment mount', async () => {
    apiBlobMock.mockResolvedValue(textBlob('captured stdout tail'))
    const w = await mountFold(globals())
    await openFold(w, 'Global attachments')
    const chipBtn = w.findAll('[data-testid="att-chip-text"]').at(-1)!
    await chipBtn.trigger('click')
    await flushPromises()
    const urls = apiBlobMock.mock.calls.map((c) => c[0])
    expect(urls).toContain('/api/v1/projects/demo/testruns/l1/artifacts/gs5')
    expect(urls.join(' ')).not.toContain('/results/')
    w.unmount()
  })
})
