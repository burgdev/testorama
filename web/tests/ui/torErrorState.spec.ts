/**
 * TorErrorState's tests (fix-alpha3-key-and-error-contract, P8): the
 * optional `correlationId` prop renders ONE line between the title and the
 * hint — "Correlation id" and the id WHOLE as the server sent it, in the
 * id type (`.tor-mono .tor-nums`), the same string in `title`; without the
 * prop the state renders as before (the message, the hint when one is
 * given, Retry). jsdom stubs SFC styles, so the geometry is pinned on the
 * source rules (the torEmptyState precedent).
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorErrorState from '@/components/ui/TorErrorState.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorErrorState.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

afterEach(() => {
  document.body.innerHTML = ''
})

function mountState(props: Record<string, unknown> = {}) {
  return mount(TorErrorState, { props: { message: 'Projects unavailable: server error (500)', ...props }, attachTo: document.body })
}

/** textContent with the template's whitespace collapsed */
const words = (w: { text: () => string }) => w.text().replace(/\s+/g, ' ').trim()

describe('TorErrorState: the correlationId prop', () => {
  it('P8: with an id the alert renders "Correlation id" and the id whole in the id type, its title the same string, between the title and the hint', () => {
    const w = mountState({ correlationId: '4895250ed57b', guidance: 'Quote the correlation id when reporting this.' })
    expect(w.get('[role="alert"]').classes()).toContain('state')
    const ref = w.get('.state-ref')
    expect(words(ref)).toBe('Correlation id 4895250ed57b')
    const id = ref.get('code.state-id')
    expect(id.text()).toBe('4895250ed57b')
    expect(id.classes()).toEqual(expect.arrayContaining(['state-id', 'tor-mono', 'tor-nums']))
    expect(id.attributes('title')).toBe('4895250ed57b')
    // the order: the title, the id line, the hint, then the retry verb
    expect(w.get('.state-title').element.nextElementSibling).toBe(ref.element)
    expect(ref.element.nextElementSibling).toBe(w.get('.state-hint').element)
    expect(w.get('.state-hint').text()).toBe('Quote the correlation id when reporting this.')
    expect(w.get('button.retry').text()).toBe('Retry')
  })

  it('P8: the id is shown as sent — a longer or an upper-cased id is neither cut nor re-cased', () => {
    const w = mountState({ correlationId: '4895250ED57BABCDEF' })
    expect(w.get('code.state-id').text()).toBe('4895250ED57BABCDEF')
    expect(w.get('code.state-id').attributes('title')).toBe('4895250ED57BABCDEF')
  })

  it('P8: without the prop, no id line — the state renders as before', () => {
    const w = mountState({ guidance: 'The server closed the stream. Check the connection and retry.' })
    expect(w.find('.state-ref').exists()).toBe(false)
    expect(w.find('code').exists()).toBe(false)
    expect(w.get('.state-title').element.nextElementSibling).toBe(w.get('.state-hint').element)
    expect(w.get('.state-hint').text()).toBe('The server closed the stream. Check the connection and retry.')
    expect(w.get('button.retry').text()).toBe('Retry')
  })

  it('P8: an empty id renders no line (never the label alone)', () => {
    const w = mountState({ correlationId: '' })
    expect(w.find('.state-ref').exists()).toBe(false)
  })

  it('the source rules: the id is whole on one line in the primary ink, sized by tokens (no raw px)', () => {
    const rule = (/.state-id\s*\{[^}]*\}/.exec(CSS)?.[0] ?? '')
    expect(rule).toMatch(/white-space:\s*nowrap/)
    expect(rule).toMatch(/color:\s*var\(--color-text-primary\)/)
    // the id type's size rides .tor-mono's token (--tor-text-sm, at or above --tor-text-min)
    expect(CSS).not.toMatch(/font-size:\s*\d+(\.\d+)?px/)
    expect(CSS).not.toMatch(/var\(--[a-z0-9-]+,\s*#/)
  })
})
