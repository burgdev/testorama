/**
 * TorEmptyState's tests: the title, the hint, the default slot (the
 * centered verb), and the `block` option (add-ui-page-anatomy, lane C's
 * fix round; the master's ruling on the opus UI review's item 4):
 * additive, off by default, so no empty state renders differently until
 * a host passes it; when it is passed, the body and the slot carry the
 * `block` class and the source stretches them to the state's width.
 * jsdom stubs SFC styles, so the geometry is pinned on the source rules
 * (the torSection precedent).
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorEmptyState.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

afterEach(() => {
  document.body.innerHTML = ''
})

function mountState(props: Record<string, unknown> = {}, slot = '<a href="/new">Add one</a>') {
  return mount(TorEmptyState, { props: { title: 'No test runs yet', ...props }, slots: { default: slot }, attachTo: document.body })
}

describe('TorEmptyState: the title, the hint, the slot', () => {
  it('renders the watermark, the title and the slot\'s verb; no hint without the prop', () => {
    const w = mountState()
    expect(w.element.className).toContain('state')
    expect(w.get('img.watermark').attributes('aria-hidden')).toBe('true')
    expect(w.get('.state-title').text()).toBe('No test runs yet')
    expect(w.find('.state-hint').exists()).toBe(false)
    expect(w.get('.state-action a').text()).toBe('Add one')
  })

  it('the hint renders under the title when given', () => {
    const w = mountState({ hint: 'Upload a report to see the first run.' })
    expect(w.get('.state-hint').text()).toBe('Upload a report to see the first run.')
    expect(w.get('.state-title').element.nextElementSibling).toBe(w.get('.state-hint').element)
  })
})

describe('TorEmptyState: the `block` option (additive, off by default)', () => {
  it('off by default: neither the body nor the slot carries the block class (every empty state renders as before)', () => {
    const w = mountState()
    expect(w.get('.state-body').classes()).not.toContain('block')
    expect(w.get('.state-action').classes()).not.toContain('block')
  })

  it('on: the body and the slot both carry the block class; the watermark, the title and the hint are untouched', () => {
    const w = mountState({ block: true, hint: 'Start from a template.' }, '<div data-testid="picker">picker</div>')
    expect(w.get('.state-body').classes()).toContain('block')
    expect(w.get('.state-action').classes()).toContain('block')
    expect(w.get('[data-testid="picker"]').text()).toBe('picker')
    expect(w.get('.state-title').text()).toBe('No test runs yet')
    expect(w.get('.state-hint').text()).toBe('Start from a template.')
    expect(w.get('img.watermark').attributes('aria-hidden')).toBe('true')
  })

  it('the source stretches a block body and a block slot to the state\'s width, and stretches nothing else', () => {
    expect(CSS).toMatch(/\.state-body\.block,\s*\.state-action\.block\s*{[^}]*align-self:\s*stretch;[^}]*width:\s*100%/)
    // the default body and slot keep their centered rules: no stretch on them
    const body = /\.state-body\s*{([^}]*)}/.exec(CSS)?.[1] ?? ''
    const action = /\.state-action\s*{([^}]*)}/.exec(CSS)?.[1] ?? ''
    expect(body).toContain('align-items: center')
    expect(body).not.toContain('align-self')
    expect(action).toContain('justify-content: center')
    expect(action).not.toContain('width')
  })

  it('the prop is an optional boolean', () => {
    const script = SRC.slice(0, SRC.indexOf('</script>'))
    expect(script).toMatch(/defineProps<\{[^}]*block\?: boolean[^}]*\}>/)
  })
})
