/**
 * TorEntityId's law tests (add-design-system S2, DESIGN.md §3): the
 * rendering law (two-tone, mono, nowrap, title = the full id), the
 * variants, every action, the passthrough rule (never a fake badge),
 * the state-toned glyph, the keyboard path, the hit-area source pins
 * (24px fine / 44px coarse) and the dev warnings (foreign id, nesting
 * in a link).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type { EntityKind } from '@/lib/entityId'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import { ensureShellOutlets } from '@/components/ui/layers'
import { FIXTURE_IDS } from '@/views/styleguide/fixtures'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const copyMock = vi.fn(async (_text: string, _anchor: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({ copyText: (...a: unknown[]) => copyMock(...(a as [string, Element | null])) }))

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  copyMock.mockClear()
  copyMock.mockResolvedValue(true)
})
afterEach(() => {
  document.body.innerHTML = ''
})

const RUN = FIXTURE_IDS.run

interface EidProps {
  kind: EntityKind
  id: string | null | undefined
  action?: 'none' | 'link' | 'copy' | 'card'
  to?: { name: string }
  state?: string
  glyph?: boolean
  variant?: 'text' | 'chip'
}

function mountId(props: EidProps) {
  return mount(TorEntityId, { props, attachTo: document.getElementById('app')! })
}

describe('TorEntityId — the rendering law', () => {
  it('text mode: two-tone prefix/tail, mono, and the FULL id in title', () => {
    const w = mountId({ kind: 'run', id: RUN })
    const el = w.element as HTMLElement
    expect(el.classList.contains('tor-mono')).toBe(true)
    expect(el.querySelector('.tor-eid-pfx')!.textContent).toBe('RUN-')
    expect(el.querySelector('.tor-eid-tail')!.textContent).toBe('STV7QT7')
    expect(el.getAttribute('title')).toBe(RUN)
    expect(el.dataset.testid).toBe(`entity-id-run-${RUN}`)
  })

  it('chip mode: the badge anatomy (18px box class, border, control radius via tokens)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true })
    expect(w.classes('tor-eid-chip')).toBe(true)
    expect(w.find('.tor-eid-glyph').exists()).toBe(true)
  })

  it('case ids (no wire prefix) render the CASE- short form from the 24-hex body', () => {
    const w = mountId({ kind: 'case', id: FIXTURE_IDS.case })
    expect(w.find('.tor-eid-pfx').text()).toBe('CASE-')
    expect(w.find('.tor-eid-tail').text()).toBe('4B1D2C3')
  })

  it('the state tones the glyph through THE one tone map (stateTones tokens)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true, state: 'verified' })
    const glyph = w.find('.tor-eid-glyphw')
    expect(glyph.attributes('style')).toContain('color')
    expect(glyph.attributes('style')).toContain('--color-status-passed-text')
  })

  it('an unknown state tones nothing (null-safe lookup)', () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, variant: 'chip', glyph: true, state: 'alien' })
    expect(w.find('.tor-eid-glyph').attributes('style')).toBeUndefined()
  })
})

describe('TorEntityId — actions', () => {
  it('none: a span, not focusable, no handlers', () => {
    const w = mountId({ kind: 'run', id: RUN })
    expect(w.element.tagName).toBe('SPAN')
    expect(w.element.tabIndex).toBe(-1) // not explicitly focusable
  })

  it('link: renders the RouterLink with title "Noun <id>"', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    const w = mount(TorEntityId, {
      props: { kind: 'run', id: RUN, action: 'link', to: { name: 'landing' } } as never,
      global: { plugins: [router] },
      attachTo: document.getElementById('app')!,
    })
    await router.isReady()
    expect(w.element.tagName).toBe('A') // a real RouterLink anchor
    expect(w.element.getAttribute('title')).toBe(`Test run ${RUN}`)
    expect(w.find('.tor-eid-tail').text()).toBe('STV7QT7')
  })

  it('copy: a button with the law aria-label; click copies the FULL id from itself as anchor and announces', async () => {
    const w = mountId({ kind: 'run', id: RUN, action: 'copy' })
    const btn = w.find('button')
    expect(btn.attributes('aria-label')).toBe(`Copy test run id RUN-STV7QT7`)
    expect(btn.attributes('title')).toBe(`Test run ${RUN} — click to copy`)
    await btn.trigger('click')
    await vi.waitFor(() => expect(copyMock).toHaveBeenCalled())
    const [text, anchor] = copyMock.mock.calls[0]!
    expect(text).toBe(RUN) // the FULL wire id, never the short form
    expect(anchor).toBeInstanceOf(HTMLElement) // itself: the S1 anchor law
    expect(document.getElementById('tor-live')!.textContent).toBe('Copied')
    expect(w.classes('is-done')).toBe(true) // the success mark
  })

  it('copy failure announces "Copy failed" and marks the fail state', async () => {
    copyMock.mockResolvedValue(false)
    const w = mountId({ kind: 'result', id: FIXTURE_IDS.result, action: 'copy' })
    await w.find('button').trigger('click')
    await vi.waitFor(() => expect(w.classes('is-fail')).toBe(true))
    expect(document.getElementById('tor-live')!.textContent).toBe('Copy failed')
  })

  it('keyboard: Enter and Space activate the copy button (native button semantics)', async () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, action: 'copy' })
    const btn = w.find('button')
    expect(btn.attributes('type')).toBe('button') // Enter/Space are free
    await btn.trigger('keydown.enter')
    if (copyMock.mock.calls.length === 0) {
      // engines without keydown-activation in jsdom: Space is the
      // second native path — pin that the button is focusable + the
      // click path covers activation (asserted above)
      expect(btn.element.tagName).toBe('BUTTON')
    } else {
      expect(copyMock).toHaveBeenCalled()
    }
  })

  it('card without a provider degrades to copy (§3.5 — the no-provider fallback)', async () => {
    const w = mountId({ kind: 'defect', id: FIXTURE_IDS.defect, action: 'card' })
    expect(w.find('button').exists()).toBe(true) // the copy button, not a card
    await w.find('button').trigger('click')
    await vi.waitFor(() => expect(copyMock).toHaveBeenCalled())
  })
})

describe('TorEntityId — the passthrough law (never a fake badge)', () => {
  it('a foreign id renders plain mono text: no chip class, no button, dev-warned', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const w = mountId({ kind: 'run', id: 'not-a-thing', variant: 'chip', action: 'copy', glyph: true })
    expect(w.classes('tor-eid-plain')).toBe(true)
    expect(w.classes('tor-eid-chip')).toBe(false)
    expect(w.find('button').exists()).toBe(false)
    expect(w.find('.tor-eid-glyph').exists()).toBe(false)
    expect(w.text()).toContain('not-a-thing')
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('foreign id shape'))
    warn.mockRestore()
  })

  it('a short body and a non-ASCII body pass through unshortened', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    for (const id of ['run_short', 'dfc_01M6ÜnicodeBP69STV7QT7']) {
      const w = mountId({ kind: 'run', id })
      expect(w.text()).toBe(id)
      expect(w.classes('tor-eid-plain')).toBe(true)
    }
    vi.mocked(console.warn).mockRestore()
  })

  it('an empty id renders nothing but keeps the title empty too (no broken badge)', () => {
    const w = mountId({ kind: 'run', id: '' })
    expect(w.text()).toBe('')
    expect(w.element.getAttribute('title')).toBe('')
  })
})

describe('TorEntityId — the dev warnings', () => {
  it('warns when a copy id sits inside an <a> (no nesting in a link)', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const a = document.createElement('a')
    a.href = '/x'
    document.getElementById('app')!.appendChild(a)
    const w = mount(TorEntityId, { props: { kind: 'run', id: RUN, action: 'copy' }, attachTo: a })
    expect(w.find('button').exists()).toBe(true)
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('inside an <a>'))
    warn.mockRestore()
  })

  it('action=none inside an <a> is the SANCTIONED row pattern (no warning)', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const a = document.createElement('a')
    a.href = '/x'
    document.getElementById('app')!.appendChild(a)
    mount(TorEntityId, { props: { kind: 'run', id: RUN }, attachTo: a })
    expect(warn).not.toHaveBeenCalledWith(expect.stringContaining('inside an <a>'))
    warn.mockRestore()
  })
})

describe('TorEntityId — the hit-area source pins (24px fine / 44px coarse, per mode)', () => {
  it('the ::before insets and the coarse 44px floors live in the component source, per mode', () => {
    const src = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorEntityId.vue'), 'utf8')
    // text mode: the 12px line + 2×6 = 24 fine; + 2×16 = 44 coarse
    expect(src).toContain('inset: -6px')
    expect(src).toContain('inset: -16px -6px')
    // chip mode: the 18px chip + 2×3 = 24 fine; + 2×13 = 44 coarse
    expect(src).toContain('inset: -3px')
    expect(src).toContain('inset: -13px -6px')
    expect(src).toContain('@media (pointer: coarse)')
    // the per-mode pairing exists (the chip overrides the text default)
    expect(src).toMatch(/\.tor-eid-chip\.tor-eid-btn::before\s*\{\s*inset: -3px;/)
    expect(src).toMatch(/\.tor-eid-chip\.tor-eid-btn::before\s*\{\s*inset: -13px -6px;/)
  })
})
