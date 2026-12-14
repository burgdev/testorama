/**
 * TorFilterBar's tests (add-ui-page-anatomy, task 1.1): the rows in the
 * report's order (search, quick, status), the search landmark with its
 * label, an empty slot rendering no row, the L29 dev guard (more than one
 * TorFilter in the search slot warns; one does not), the styleguide
 * fixture (one search control per bar, the order, no warning), and the
 * source pins (the control height, the filter gap, the 1023 line, no
 * filter import: L5).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import Section from '@/views/styleguide/sections/TorFilterBar.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorFilterBar.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

/** a stand-in for the real filter: its root carries the `tor-filter`
 *  testid both of TorFilter's roots carry (the guard counts those) */
const TorFilter = defineComponent({ name: 'TorFilter', setup: () => () => h('div', { class: 'tf-stub', 'data-testid': 'tor-filter' }) })

type Opts = ComponentMountingOptions<typeof TorFilterBar>

function mountBar(opts: Opts = {}) {
  return mount(TorFilterBar, { ...opts, attachTo: document.body })
}

describe('TorFilterBar: the rows', () => {
  it('renders search, quick, status in that order, the search inside a role="search" landmark', () => {
    const w = mountBar({
      slots: {
        search: () => h(TorFilter),
        quick: () => h('button', { class: 'q' }, 'Flaky'),
        status: () => h('span', { class: 's' }, 'Σ 42'),
      },
    })
    const rows = [...w.element.children].map((el) => el.className)
    expect(rows).toEqual(['tor-filter-bar-search', 'tor-filter-bar-quick', 'tor-filter-bar-status'])
    const search = w.get('[role="search"]')
    expect(search.element).toBe(w.element.firstElementChild)
    expect(search.find('.tf-stub').exists()).toBe(true)
    expect(w.get('.q').text()).toBe('Flaky')
    expect(w.get('.s').text()).toBe('Σ 42')
  })

  it('an empty slot renders no row: a List with no counts shows the search row alone', () => {
    const w = mountBar({ slots: { search: () => h(TorFilter) } })
    expect(w.find('.tor-filter-bar-quick').exists()).toBe(false)
    expect(w.find('.tor-filter-bar-status').exists()).toBe(false)
    expect([...w.element.children].map((el) => el.className)).toEqual(['tor-filter-bar-search'])
    const empty = mountBar()
    expect(empty.element.children).toHaveLength(0)
  })

  it('the label names the search landmark', () => {
    const w = mountBar({ slots: { search: () => h(TorFilter) }, props: { label: 'Test cases filters' } })
    expect(w.get('[role="search"]').attributes('aria-label')).toBe('Test cases filters')
    expect(mountBar({ slots: { search: () => h(TorFilter) } }).get('[role="search"]').attributes('aria-label')).toBeUndefined()
  })
})

describe('TorFilterBar: the L29 dev guard', () => {
  it('more than one filter root in the search slot warns naming L29', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mountBar({ slots: { search: () => [h(TorFilter), h(TorFilter)] } })
    expect(warn).toHaveBeenCalledTimes(1)
    expect(String(warn.mock.calls[0]?.[0])).toMatch(/exactly one TorFilter \(L29\).*renders 2/)
  })

  it('one filter does not warn, inside a wrapper or not; the other slots are not its business', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mountBar({ slots: { search: () => h(TorFilter) } })
    mountBar({ slots: { search: () => h('div', { class: 'wrap' }, [h(TorFilter)]) } })
    mountBar({ slots: { search: () => h(TorFilter), quick: () => [h('div', { 'data-testid': 'tor-filter' }), h('div', { 'data-testid': 'tor-filter' })] } })
    expect(warn).not.toHaveBeenCalled()
  })
})

describe('TorFilterBar: the styleguide fixture', () => {
  it('every bar carries exactly one search control, in the report\'s order, and no L29 warning', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const w = mount(Section, { attachTo: document.body })
    const bars = w.findAll('.tor-filter-bar')
    expect(bars.length).toBeGreaterThanOrEqual(3)
    for (const bar of bars) {
      expect(bar.findAll('[role="search"] .sg-filter')).toHaveLength(1)
      expect(bar.findAll('.sg-filter')).toHaveLength(1)
    }
    const first = bars[0]!
    expect([...first.element.children].map((el) => el.className)).toEqual([
      'tor-filter-bar-search',
      'tor-filter-bar-quick',
      'tor-filter-bar-status',
    ])
    expect(first.findAll('.sg-chip').map((c) => c.text())).toEqual(['Failures', 'Retry', 'Flaky'])
    expect(first.find('.tor-status-counts, [class*="tsc"]').exists()).toBe(true)
    expect(warn).not.toHaveBeenCalled()
  })
})

describe('TorFilterBar: the source pins', () => {
  it('the rows sit --tor-space-2 apart, and --tor-space-3 apart under a coarse pointer (unify-defects-runs-anatomy M3: two 44px bands never overlap)', () => {
    const base = /(?:^|\})\s*\.tor-filter-bar\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(base).toMatch(/gap:\s*var\(--tor-space-2\)/)
    const coarse = /@media \(pointer: coarse\)\s*\{\s*\.tor-filter-bar\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(coarse).toMatch(/gap:\s*var\(--tor-space-3\)/)
  })

  it('the search row is the control height at the filter gap; the wrap below 1023 at the filter line; no filter import', () => {
    const search = /\.tor-filter-bar-search\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(search).toMatch(/min-height:\s*var\(--tor-control-h\)/)
    expect(search).toMatch(/gap:\s*var\(--tor-filter-gap\)/)
    const medias = [...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])
    expect(medias).toEqual(['@media (pointer: coarse)', '@media (max-width: 1023px)'])
    expect(CSS).toMatch(/row-gap:\s*var\(--tor-filter-gap\)/)
    // L5: the bar never imports a filter (components/filter/ is no ui/ tier)
    expect(SRC).not.toMatch(/from\s+['"]@\/components\/(?!ui\/)/)
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    // the bar paints no surface of its own: the host's chrome
    expect(CSS).not.toMatch(/(?:^|\s)background(?:-color)?\s*:/)
    expect(CSS).not.toMatch(/border(-top|-bottom)?\s*:/)
  })
})
