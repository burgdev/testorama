/**
 * TorSection's tests (add-ui-page-anatomy, task 1.1): the one heading
 * case (an h3 at sm/600, sentence case, no text-transform in the
 * source), the count badge after the label (a figure, "n noun" through
 * pluralize, 0 rendering nothing: D14), the aside and the body, the card
 * frame, the rule between plain sections, the section named by its
 * heading, and the source pins.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorSection from '@/components/ui/TorSection.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorSection.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

afterEach(() => {
  document.body.innerHTML = ''
})

function mountSection(props: Record<string, unknown> = {}, slots: Record<string, string> = {}) {
  return mount(TorSection, { props: { title: 'Description', ...props }, slots, attachTo: document.body })
}

describe('TorSection: the heading and the count', () => {
  it('renders a section named by its h3, in sentence case, with the body', () => {
    const w = mountSection({}, { default: '<p>the body</p>' })
    expect(w.element.tagName).toBe('SECTION')
    const h3 = w.get('h3')
    expect(h3.text()).toBe('Description')
    expect(w.element.getAttribute('aria-labelledby')).toBe(h3.element.id)
    expect(w.get('.tor-section-body').text()).toBe('the body')
    expect(w.find('.tor-section-count').exists()).toBe(false)
  })

  it('the count badge after the label: a figure, or "n noun" through the one helper', () => {
    expect(mountSection({ count: 3 }).get('.tor-section-count').text()).toBe('3')
    expect(mountSection({ count: { n: 4, noun: 'defect' } }).get('.tor-section-count').text()).toBe('4 defects')
    expect(mountSection({ count: { n: 1, noun: 'run' } }).get('.tor-section-count').text()).toBe('1 run')
    // after the label: the badge follows the label inside the heading
    const w = mountSection({ count: 3 })
    expect(w.get('.tor-section-label').element.nextElementSibling).toBe(w.get('.tor-section-count').element)
  })

  it('0 renders nothing (the stray "0" of D14 retires), in either form', () => {
    expect(mountSection({ title: 'Latest failure in ci-nightly#1', count: 0 }).find('.tor-section-count').exists()).toBe(false)
    expect(mountSection({ count: { n: 0, noun: 'defect' } }).find('.tor-section-count').exists()).toBe(false)
    expect(mountSection({ count: undefined }).find('.tor-section-count').exists()).toBe(false)
  })

  it('the aside action renders at the heading\'s right; no aside, no slot', () => {
    const w = mountSection({}, { aside: '<button type="button">Show all</button>', default: '<p>body</p>' })
    expect(w.get('.tor-section-aside').text()).toBe('Show all')
    expect(w.get('.tor-section-head').element.lastElementChild).toBe(w.get('.tor-section-aside').element)
    expect(mountSection().find('.tor-section-aside').exists()).toBe(false)
  })

  it('task 5: the head\'s 28px floor is the aside\'s: the head wears has-aside only with an aside (a plain heading\'s head is its line alone)', () => {
    expect(mountSection({}, { aside: '<button type="button">Show all</button>' }).get('.tor-section-head').classes()).toContain('has-aside')
    expect(mountSection().get('.tor-section-head').classes()).not.toContain('has-aside')
    // the count badge is no aside: a heading with a count alone keeps the line
    expect(mountSection({ count: 3 }).get('.tor-section-head').classes()).not.toContain('has-aside')
  })

  it('the card frame is opt-in', () => {
    expect(mountSection({ card: true }).get('section').classes()).toContain('tor-section-card')
    expect(mountSection().get('section').classes()).not.toContain('tor-section-card')
  })

  it('two plain sections side by side: the second wears the rule class chain; two cards stack', () => {
    const Host = {
      components: { TorSection },
      template: `
        <div>
          <TorSection title="Description"><p>a</p></TorSection>
          <TorSection title="History" :count="2"><p>b</p></TorSection>
          <TorSection title="Case health" card><p>c</p></TorSection>
        </div>`,
    }
    const w = mount(Host, { attachTo: document.body })
    expect(w.findAll('section')).toHaveLength(3)
    // the rule is a CSS adjacency (source pin below); the classes make it addressable
    expect(w.findAll('.tor-section:not(.tor-section-card)')).toHaveLength(2)
    expect(w.findAll('.tor-section-card')).toHaveLength(1)
  })
})

describe('TorSection: the source pins', () => {
  it('one heading case: sm/600, never uppercased; the badge in the tabs\' grammar with no fill; the rule between sections', () => {
    const title = /\.tor-section-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(title).toMatch(/font-size:\s*var\(--tor-text-sm\)/)
    expect(title).toMatch(/font-weight:\s*600/)
    expect(CSS).not.toMatch(/text-transform/)
    const badge = /\.tor-section-count\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(badge).toMatch(/font-size:\s*var\(--tor-text-min\)/)
    expect(badge).toMatch(/color:\s*var\(--color-text-muted\)/)
    expect(badge).toMatch(/border:\s*1px solid var\(--tor-chip-border\)/)
    expect(badge).not.toMatch(/background/)
    expect(CSS).toMatch(/\.tor-section:not\(\.tor-section-card\) \+ \.tor-section:not\(\.tor-section-card\)\s*\{[^}]*border-top:\s*1px solid var\(--color-border-subtle\)/)
    expect(CSS).toMatch(/\.tor-section-card\s*\{[^}]*border-radius:\s*var\(--tor-radius-card\)/)
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    expect(CSS).not.toMatch(/@media/)
  })

  it('the head wraps (a long heading never loses to its own badge and aside) and every section after another carries the space-4 above it', () => {
    const head = /\.tor-section-head\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(head).toMatch(/flex-wrap:\s*wrap/)
    expect(head).toMatch(/row-gap:\s*var\(--tor-space-1\)/)
    expect(head).toMatch(/align-items:\s*center/)
    // the aside keeps the right edge on the wrapped line
    const aside = /\.tor-section-aside\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(aside).toMatch(/margin-left:\s*auto/)
    expect(aside).toMatch(/flex:\s*none/)
    // the title ellipsizes only when its line alone is too narrow
    const title = /\.tor-section-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(title).toMatch(/min-width:\s*0/)
    // the rule between two plain sections sits centred: the space-4 above every following section, the same again under the rule
    expect(CSS).toMatch(/\.tor-section \+ \.tor-section\s*\{[^}]*margin-top:\s*var\(--tor-space-4\)/)
    expect(CSS).toMatch(/\.tor-section:not\(\.tor-section-card\) \+ \.tor-section:not\(\.tor-section-card\)\s*\{[^}]*padding-top:\s*var\(--tor-space-4\)/)
  })

  it('task 5: the source pins: the floor (28px) is declared on the head WITH an aside only, never on the head itself', () => {
    const head = /\.tor-section-head\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(head).not.toMatch(/min-height/)
    const withAside = /\.tor-section-head\.has-aside\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(withAside).toMatch(/min-height:\s*28px/)
  })
})
