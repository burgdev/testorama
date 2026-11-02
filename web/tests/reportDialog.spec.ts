/**
 * ReportDialog spec (openspec add-ui-refactor): the viewer opens IN-PLACE
 * — near-full-viewport overlay, fullscreen toggle, external-link button
 * (target=_blank to the canonical report URL), close on button/Esc/
 * backdrop. Opening and closing never touches the route: the runs context
 * (filters, selection, scroll) is unchanged by construction — the dialog
 * owns no navigation surface, and this spec pins that.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const ReportDialog = (await import('@/components/report/ReportDialog.vue')).default

interface DialogProps {
  src: string
  title: string
  externalHref: string
}

function mountDialog(props: Partial<DialogProps> = {}) {
  return mount(ReportDialog, {
    props: {
      src: '/testruns/l1/report/',
      title: 'demo run',
      externalHref: '/testruns/l1/report/',
      ...props,
    } as DialogProps,
    attachTo: document.body,
  })
}

function q(sel: string): HTMLElement | null {
  return document.querySelector(sel)
}

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('ReportDialog', () => {
  it('renders the wrapped viewer near-full-viewport, above the app (body-level)', () => {
    const w = mountDialog()
    const backdrop = q('[data-testid="report-dialog"]')
    expect(backdrop).not.toBeNull()
    expect(backdrop?.querySelector('iframe')?.getAttribute('src')).toBe('/testruns/l1/report/')
    expect(q('.rd-card')).not.toBeNull()
    w.unmount()
  })

  it('is a dialog: role, aria-modal, labelled by the report title', () => {
    const w = mountDialog({ title: 'nightly #42' })
    const card = q('.rd-card')
    expect(card?.getAttribute('role')).toBe('dialog')
    expect(card?.getAttribute('aria-modal')).toBe('true')
    expect(card?.getAttribute('aria-label')).toBe('nightly #42')
    w.unmount()
  })

  it('external-link button opens the canonical report URL in a new tab', () => {
    const w = mountDialog({ externalHref: '/testruns/l9/report/' })
    const a = q('[data-testid="report-dialog-external"]') as HTMLAnchorElement
    expect(a.getAttribute('href')).toBe('/testruns/l9/report/')
    expect(a.getAttribute('target')).toBe('_blank')
    expect(a.getAttribute('rel')).toContain('noopener')
    w.unmount()
  })

  it('fullscreen toggle expands the card to the whole viewport', async () => {
    const w = mountDialog()
    const btn = q('[data-testid="report-dialog-fullscreen"]') as HTMLButtonElement
    expect(q('.rd-card')?.classList.contains('fullscreen')).toBe(false)
    btn.click()
    await vi.waitFor(() => expect(q('.rd-card')?.classList.contains('fullscreen')).toBe(true))
    expect(btn.getAttribute('aria-pressed')).toBe('true')
    btn.click()
    await vi.waitFor(() => expect(q('.rd-card')?.classList.contains('fullscreen')).toBe(false))
    w.unmount()
  })

  it('closes from the close button, Esc, and backdrop — and nothing navigates', async () => {
    // the context-preservation contract: the dialog must not touch the
    // address bar while open (no pushState/replaceState/hash writes)
    const push = vi.fn()
    const replace = vi.fn()
    vi.spyOn(window.history, 'pushState').mockImplementation(push)
    vi.spyOn(window.history, 'replaceState').mockImplementation(replace)

    // one mounted dialog per close path — q() must not hit a stale frame
    const w = mountDialog()
    ;(q('[data-testid="report-dialog-close"]') as HTMLButtonElement).click()
    expect(w.emitted('close')).toHaveLength(1)
    w.unmount()

    const w2 = mountDialog()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(w2.emitted('close')).toHaveLength(1)
    w2.unmount()

    const w3 = mountDialog()
    ;(q('[data-testid="report-dialog"]') as HTMLElement).dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true }),
    )
    expect(w3.emitted('close')).toHaveLength(1)
    w3.unmount()

    expect(push).not.toHaveBeenCalled()
    expect(replace).not.toHaveBeenCalled()
  })

  it('focus moves into the dialog on open and returns to the opener on close', async () => {
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    const w = mountDialog()
    await vi.waitFor(() =>
      expect(document.activeElement).toBe(q('[data-testid="report-dialog-close"]')),
    )
    w.unmount()
    expect(document.activeElement).toBe(opener)
    opener.remove()
  })
})
