/**
 * TracebackView spec (report-UX slice 5): the ONE traceback renderer —
 * highlighted message + trace with the language strip, syntax↔text
 * toggle, inline clamp + auto-scroll-to-end, fullscreen dialog, and the
 * client-side Blob download. assertOnly messages stay highlighted with
 * NO toggle. Assert-message highlighting rides the same CodeViewer
 * language-class path (pinned via the strip's presence + class wiring).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const TracebackView = (await import('@/components/report/TracebackView.vue')).default

const PY_TRACE = [
  'Traceback (most recent call last):',
  '  File "test_demo.py", line 42, in test_demo',
  '    assert total == 6797',
  'AssertionError: 5898 != 6797',
].join('\n')

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

// S6: the fullscreen rides the ?fs= query rung (useOverlayRoute) —
// every mount carries a real router; the dialog tests push the rung
const makeRouter = async () => {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/')
  return router
}

async function mountTb(props: Record<string, unknown> = {}) {
  const router = await makeRouter()
  const w = mount(TracebackView, {
    props: { message: 'AssertionError: 5898 != 6797', trace: PY_TRACE, testid: 'err', ...props },
    attachTo: document.body,
    global: { plugins: [router] },
  })
  await flushPromises()
  return w
}

describe('TracebackView', () => {
  it('renders the highlighted message (the title line) and the language strip', async () => {
    const w = await mountTb()
    expect(w.find('[data-testid="err-message"]').exists()).toBe(true)
    expect(w.text()).toContain('5898 != 6797')
    expect(w.text()).toContain('Stack trace · python') // detected language
    expect(w.find('[data-testid="err-body"]').exists()).toBe(false) // block: collapsed until toggled
    w.unmount()
  })

  it('block variant: the message toggles the trace open (the pinned interaction)', async () => {
    const w = await mountTb()
    await w.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="err-body"]').exists()).toBe(true)
    await w.find('[data-testid="err-message"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="err-body"]').exists()).toBe(false)
    w.unmount()
  })

  it('no message: the trace stands open', async () => {
    const w = await mountTb({ message: '' })
    expect(w.find('[data-testid="err-body"]').exists()).toBe(true)
    w.unmount()
  })

  it('inline variant: body clamped, Show more unclamps; fullscreen dialog opens', async () => {
    const longTrace = PY_TRACE + '\n' + Array.from({ length: 60 }, (_, i) => `  frame ${i} filler line`).join('\n')
    const w = await mountTb({ variant: 'inline', trace: longTrace, testid: 'step-error-0' })
    const body = w.find('[data-testid="step-error-0-body"]')
    expect(body.classes()).toContain('clamped')
    await w.find('[data-testid="step-error-0-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="step-error-0-body"]').classes()).not.toContain('clamped')
    // S6: the inline variant carries NO fullscreen affordance (the
    // rung needs a result-scoped key; the clamp's Show more is the
    // inline expansion) — nothing mounts, nothing navigates
    expect(document.querySelector('[data-testid="step-error-0-dialog"]')).toBeNull()
    expect(w.find('[title="Open fullscreen"]').exists()).toBe(false)
    w.unmount()
  })

  it('assertOnly: highlighted message, NO strip/toggle/trace chrome', async () => {
    const w = await mountTb({ assertOnly: true, trace: '' })
    expect(w.find('[data-testid="err-message"]').exists()).toBe(true)
    expect(w.find('.tbv-strip').exists()).toBe(false)
    expect(w.find('[data-testid="err-body"]').exists()).toBe(false)
    w.unmount()
  })

  it('download fires a client-side Blob download (no server roundtrip)', async () => {
    const clicks: string[] = []
    const revokeObjectURL = vi.fn()
    const createObjectURL = vi.fn(() => 'blob:mock')
    Object.assign(URL, { createObjectURL, revokeObjectURL })
    HTMLAnchorElement.prototype.click = function () {
      clicks.push((this as HTMLAnchorElement).download)
    }
    const w = await mountTb({ testid: 'tb' })
    const vm = w.vm as unknown as { download: () => void }
    vm.download()
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(clicks).toHaveLength(1)
    expect(clicks[0]).toMatch(/^assertionerror.*\.txt$/)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock')
    w.unmount()
  })
})

describe('TracebackView — report-v3 item 3 (clip, wrap, moved actions)', () => {
  const LONG_TRACE = [
    'Traceback (most recent call last):',
    ...Array.from({ length: 30 }, (_, i) => `  File "mod_${i}.py", line ${i + 1}, in step_${i}`),
    'AssertionError: the tail line',
  ].join('\n')

  it('block variant: bodies over the clip render the head + the "…" row; expanding reveals the tail, the dialog shows all', async () => {
    const w = await mountTb({ trace: LONG_TRACE, testid: 'clip' })
    // the message toggle reveals the trace
    await w.find('[data-testid="clip-message"]').trigger('click')
    await flushPromises()
    const body = w.find('[data-testid="clip-body"]')
    expect(body.exists()).toBe(true)
    const clipRow = body.find('[data-testid="clip-clip"]')
    expect(clipRow.exists()).toBe(true)
    expect(clipRow.attributes('aria-expanded')).toBe('false')
    expect(clipRow.text()).toMatch(/^… \d+ more lines$/)
    // clipped: the tail frames are absent, the head present
    expect(body.text()).not.toContain('mod_29')
    expect(body.text()).toContain('mod_0')
    // expand → the tail lands (and the row flips to show-less)
    await clipRow.trigger('click')
    await flushPromises()
    const body2 = w.find('[data-testid="clip-body"]')
    expect(body2.text()).toContain('mod_29')
    expect(body2.text()).toContain('the tail line')
    expect(body2.find('[data-testid="clip-clip"]').attributes('aria-expanded')).toBe('true')
    expect(body2.find('[data-testid="clip-clip"]').text()).toContain('show less')
    // the exposed openFullscreen → the ?fs=trace: rung opens the
    // TorFullscreen artifact carrying the FULL trace (every line)
    const w2 = await mountTb({ trace: LONG_TRACE, testid: 'clip', fsKey: 'r1' })
    await w2.find('[data-testid="clip-message"]').trigger('click')
    const vm = w2.vm as unknown as { openFullscreen: () => void }
    vm.openFullscreen()
    await flushPromises()
    await flushPromises()
    // TorFullscreen's own testid (attrs never fall through Teleport)
    const dlg = document.querySelector('[data-testid="tor-fullscreen"]')
    expect(dlg?.textContent).toContain('mod_29')
    w.unmount()
    w2.unmount()
  })

  it('block variant: at or under the clip there is NO "…" row (the clip is a long-trace affordance only)', async () => {
    const w = await mountTb({ trace: PY_TRACE, testid: 'short' })
    await w.find('[data-testid="short-message"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="short-clip"]').exists()).toBe(false)
    w.unmount()
  })

  it('inline variant: the LINE clip does not apply (the max-height clamp is the inline mechanism)', async () => {
    const w = await mountTb({ variant: 'inline', trace: LONG_TRACE, testid: 'inl' })
    // the inline body renders the full text behind its height clamp
    expect(w.find('[data-testid="inl-body"]').text()).toContain('mod_29')
    expect(w.find('[data-testid="inl-clip"]').exists()).toBe(false)
    w.unmount()
  })

  it('the wrap toggle: aria-pressed + the wrap class on message and body; the pressed look tints the control', async () => {
    const w = await mountTb({ testid: 'wrp' })
    const btn = w.find('[data-testid="wrp-wrap"]')
    expect(btn.attributes('aria-pressed')).toBe('false')
    expect(btn.text()).toContain('Wrap') // a labeled control, not icon-only
    await w.find('[data-testid="wrp-message"]').trigger('click')
    await flushPromises()
    await btn.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="wrp-wrap"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="wrp-body"]').classes()).toContain('tbv-wrap')
    expect(w.find('[data-testid="wrp-message"]').classes()).toContain('tbv-wrap')
    w.unmount()
  })

  it('stripActions=false: the strip keeps wrap + syntax only — download/fullscreen are the HOST\u2019s (exposed methods)', async () => {
    const w = await mountTb({ testid: 'host', stripActions: false, fsKey: 'rh' })
    const strip = w.find('.tbv-strip-actions')
    expect(strip.exists()).toBe(true)
    expect(strip.find('[data-testid="host-wrap"]').exists()).toBe(true)
    expect(strip.html()).not.toContain('Download traceback')
    expect(strip.html()).not.toContain('Open traceback fullscreen')
    // the exposed methods stay the wiring surface for the host title
    const vm = w.vm as unknown as { download: () => void; openFullscreen: () => void }
    expect(typeof vm.download).toBe('function')
    expect(typeof vm.openFullscreen).toBe('function')
    vm.openFullscreen()
    await flushPromises()
    expect(document.querySelector('[data-testid="tor-fullscreen"]')).toBeTruthy()
    w.unmount()
  })
})
