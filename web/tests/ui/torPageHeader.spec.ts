/**
 * TorPageHeader's tests (add-ui-page-anatomy, task 1.1): the one h1 at
 * the page-title rule, the count line through pluralize with the
 * breakdown after it (the separator law), the actions cluster and its
 * toolbar name, the description on one line with its "?" only when the
 * line cuts (measured), the description row AFTER the title row (the
 * count line ends the text block: the actions bottom-align with it),
 * level 2's element, and the source pins (the tokens the rule reads;
 * the 1023 line; no ring, no raw value).
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import { ensureShellOutlets, openLayers, popLayer } from '@/components/ui/layers'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorPageHeader.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, 160))
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

type Opts = ComponentMountingOptions<typeof TorPageHeader>

function mountHeader(opts: Opts = {}) {
  return mount(TorPageHeader, { ...opts, attachTo: document.getElementById('app')! })
}

/** the count line's items and separators (the separator is a span with
 *  CSS space around it, so text() glues the parts: read the parts) */
function lineParts(w: ReturnType<typeof mountHeader>) {
  const line = w.get('[data-testid="tor-page-header-count"]')
  return {
    items: line.findAll('.tor-meta-item').map((i) => i.text()),
    seps: line.findAll('.tor-meta-sep').length,
  }
}

/** a host that composes the header with the primitives a slot brings
 *  (the string-slot form cannot resolve components) */
function mountHost(template: string) {
  const Host = defineComponent({ components: { TorPageHeader, TorToolbarMore }, template })
  return mount(Host, { attachTo: document.getElementById('app')! })
}

/** jsdom reports 0 for both widths: set them on the prototype so the
 *  truncation measure sees a cut (or a fit); the measure is a post-flush
 *  watcher, so the assertion awaits a tick inside the window */
async function withWidths(scrollWidth: number, clientWidth: number, fn: () => Promise<void>) {
  const proto = HTMLElement.prototype as unknown as Record<string, unknown>
  const priorS = Object.getOwnPropertyDescriptor(proto, 'scrollWidth')
  const priorC = Object.getOwnPropertyDescriptor(proto, 'clientWidth')
  Object.defineProperty(proto, 'scrollWidth', { configurable: true, get: () => scrollWidth })
  Object.defineProperty(proto, 'clientWidth', { configurable: true, get: () => clientWidth })
  try {
    await fn()
  } finally {
    if (priorS) Object.defineProperty(proto, 'scrollWidth', priorS)
    else delete proto.scrollWidth
    if (priorC) Object.defineProperty(proto, 'clientWidth', priorC)
    else delete proto.clientWidth
  }
}

describe('TorPageHeader: the title and the count line', () => {
  it('renders a header with exactly one h1 at the page-title rule', () => {
    const w = mountHeader({ props: { title: 'Test runs' } })
    expect(w.element.tagName).toBe('HEADER')
    const h1s = w.findAll('h1')
    expect(h1s).toHaveLength(1)
    expect(h1s[0]!.text()).toBe('Test runs')
    expect(w.find('h2').exists()).toBe(false)
  })

  it('level 2 renders an h2 (the element changes; never two headings)', () => {
    const w = mountHeader({ props: { title: 'Projects', level: 2 } })
    expect(w.findAll('h1')).toHaveLength(0)
    expect(w.findAll('h2')).toHaveLength(1)
  })

  it('the count pluralizes: "7 test runs" and "0 test runs" in the count line under the title', () => {
    const seven = mountHeader({ props: { title: 'Test runs', count: { n: 7, noun: 'test run' } } })
    const line = seven.get('[data-testid="tor-page-header-count"]')
    expect(line.text()).toBe('7 test runs')
    expect(line.classes()).toContain('tor-nums')
    // under the title: the count line follows the h1 in the text block
    expect(seven.get('h1').element.nextElementSibling).toBe(line.element)
    expect(mountHeader({ props: { title: 'Test runs', count: { n: 0, noun: 'test run' } } }).get('[data-testid="tor-page-header-count"]').text()).toBe('0 test runs')
    expect(mountHeader({ props: { title: 'Milestones', count: { n: 1, noun: 'milestone' } } }).get('[data-testid="tor-page-header-count"]').text()).toBe('1 milestone')
  })

  it('the breakdown follows the count on the same line, separated only between present items', () => {
    const w = mountHeader({ props: { title: 'Defects', count: { n: 4, noun: 'defect' }, meta: ['2 open', '2 suggested'] } })
    expect(lineParts(w)).toEqual({ items: ['4 defects', '2 open', '2 suggested'], seps: 2 })
    // a dropped fact leaves no dangling separator
    const holes = mountHeader({ props: { title: 'Defects', count: { n: 4, noun: 'defect' }, meta: [null, '', false, '2 open'] } })
    expect(lineParts(holes)).toEqual({ items: ['4 defects', '2 open'], seps: 1 })
  })

  it('the count line wraps BETWEEN facts: the separator rides inside the fact it follows and the wbr comes after (REPLACES lane F\'s wbr-before-the-dot pin; unify-defects-runs-look P15)', () => {
    const w = mountHeader({ props: { title: 'Space', count: { n: 2, noun: 'project' }, meta: ['6 test cases in the newest runs', '100% pass rate'] } })
    const line = w.get('[data-testid="tor-page-header-count"]').get('.tor-meta').element
    const facts = [...line.children].filter((c) => c.classList.contains('tor-meta-fact'))
    expect(facts).toHaveLength(3)
    // the dot sits INSIDE the fact it follows; the last fact carries none
    expect(facts.map((f) => f.querySelectorAll('.tor-meta-sep').length)).toEqual([1, 1, 0])
    for (const f of facts.slice(0, 2)) {
      expect(f.lastElementChild?.classList.contains('tor-meta-sep')).toBe(true)
      expect(f.nextElementSibling?.tagName, 'a wbr follows the fact, after its dot').toBe('WBR')
    }
    expect(line.querySelectorAll('wbr')).toHaveLength(2)
    // the line never opens on a separator, never opens on a break
    expect(line.firstElementChild?.classList.contains('tor-meta-fact')).toBe(true)
  })

  it('no count and no meta: no count line renders', () => {
    const w = mountHeader({ props: { title: 'Login' } })
    expect(w.find('[data-testid="tor-page-header-count"]').exists()).toBe(false)
  })

  it('the meta facts render without a count too', () => {
    const w = mountHeader({ props: { title: 'Board', meta: ['Shared with project'] } })
    expect(lineParts(w).items).toEqual(['Shared with project'])
  })
})

describe('TorPageHeader: the slots', () => {
  it('the actions render inside a toolbar named after the page, after the text block', () => {
    const w = mountHost(`
      <TorPageHeader title="Test runs">
        <template #actions>
          <button type="button" class="tor-btn ghost small">Show hidden</button>
          <TorToolbarMore label="Test runs toolbar, more actions" :items="[]" />
        </template>
      </TorPageHeader>`)
    const toolbar = w.get('[role="toolbar"]')
    expect(toolbar.attributes('aria-label')).toBe('Test runs toolbar')
    expect(toolbar.text()).toContain('Show hidden')
    // right of the title: the actions cluster follows the text block
    expect(w.get('.tor-page-header-text').element.nextElementSibling).toBe(toolbar.element)
    // the header renders no more menu of its own: only the slot's
    expect(w.findAllComponents(TorToolbarMore)).toHaveLength(1)
  })

  it('no actions slot: no toolbar renders (the Board)', () => {
    expect(mountHeader({ props: { title: 'Board' } }).find('[role="toolbar"]').exists()).toBe(false)
  })

  it('the nav renders above the title row', () => {
    const w = mountHeader({ props: { title: 'Board' }, slots: { nav: '<div data-testid="strip">tabs</div>' } })
    expect(w.get('.tor-page-header-nav').element.nextElementSibling?.className).toContain('tor-page-header-row')
    expect(w.get('[data-testid="strip"]').text()).toBe('tabs')
  })

  it('the description renders one line, and no "?" while it fits', () => {
    const w = mountHeader({ props: { title: 'Milestones' }, slots: { description: 'Every test run of this project.' } })
    expect(w.get('.tor-page-header-desc').text()).toBe('Every test run of this project.')
    expect(w.find('[data-testid="tor-page-header-desc-more"]').exists()).toBe(false)
  })

  it('the description row follows the title row as its sibling inside the header: the count line ends the text block, so the actions bottom-align with it', () => {
    const w = mountHost(`
      <TorPageHeader title="Milestones" :count="{ n: 2, noun: 'milestone' }">
        <template #actions>
          <button type="button" class="tor-btn primary small">New milestone</button>
        </template>
        <template #description>Every milestone of this project.</template>
      </TorPageHeader>`)
    const header = w.get('header').element
    const row = w.get('.tor-page-header-row').element
    const text = w.get('.tor-page-header-text').element
    const count = w.get('[data-testid="tor-page-header-count"]').element
    const toolbar = w.get('[role="toolbar"]').element
    const descrow = w.get('.tor-page-header-descrow').element
    // the text block ends on the COUNT line: the line the flex-end row hangs the actions from
    expect(text.lastElementChild).toBe(count)
    expect(count.nextElementSibling).toBeNull()
    expect(count.textContent?.trim()).toBe('2 milestones')
    // the actions end the row; the description row follows the row, inside the header
    expect(row.lastElementChild).toBe(toolbar)
    expect(row.nextElementSibling).toBe(descrow)
    expect(descrow.parentElement).toBe(header)
    expect(header.lastElementChild).toBe(descrow)
    // never a line of the text block (the old order dropped the actions onto the description line)
    expect(text.contains(descrow)).toBe(false)
    expect(w.get('.tor-page-header-desc').text()).toBe('Every milestone of this project.')
  })

  it('a cut description shows the "?" trigger (measured); activating it opens the whole sentence', async () => {
    const LONG = 'Release entities run group into verdicts and readiness from the case census, frozen at release.'
    await withWidths(600, 200, async () => {
      const w = mountHeader({ props: { title: 'Milestones' }, slots: { description: LONG } })
      await nextTick()
      const more = w.get('[data-testid="tor-page-header-desc-more"]')
      expect(more.attributes('aria-label')).toBe('Show the full description')
      expect(more.attributes('aria-expanded')).toBe('false')
      // the panel is lazy: it opens into the layer outlet with the whole sentence
      await more.trigger('click')
      await nextTick()
      expect(more.attributes('aria-expanded')).toBe('true')
      const full = document.body.querySelector('.tor-page-header-desc-full')
      expect(full?.textContent?.trim()).toBe(LONG)
    })
  })

  it('a cut title carries its full text in title; a fitting one does not', async () => {
    await withWidths(600, 200, async () => {
      const w = mountHeader({ props: { title: 'A very long page name that cuts' } })
      await nextTick()
      expect(w.get('h1').attributes('title')).toBe('A very long page name that cuts')
    })
    expect(mountHeader({ props: { title: 'Test runs' } }).get('h1').attributes('title')).toBeUndefined()
  })
})

describe('TorPageHeader: the source pins', () => {
  // simplify-phone-lists R1 (the journey's P1 to P4 read the layout): the
  // form is opt-in and lives below 1024 alone
  it('oneRow is off by default, marks the header when passed, and every rule of the form sits in the 1023 block', () => {
    const plain = mountHeader({ props: { title: 'Projects' } })
    expect(plain.find('header').classes()).not.toContain('is-one-row')
    plain.unmount()
    const one = mountHeader({ props: { title: 'Test runs', oneRow: true } })
    expect(one.find('header').classes()).toContain('is-one-row')
    one.unmount()
    const below = CSS.slice(CSS.indexOf('@media (max-width: 1023px)'))
    const count = (css: string) => [...css.matchAll(/\.is-one-row\b/g)].length
    expect(count(below), 'the form has its rules').toBeGreaterThan(0)
    expect(count(CSS), 'and none outside the block').toBe(count(below))
  })

  it('reads the tokens: xl/600/tight on the title, sm on secondary for the count, the space below', () => {
    const title = /\.tor-page-header-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(title).toMatch(/font-size:\s*var\(--tor-text-xl\)/)
    expect(title).toMatch(/font-weight:\s*600/)
    expect(title).toMatch(/letter-spacing:\s*var\(--tor-tracking-tight\)/)
    const count = /\.tor-page-header-count\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(count).toMatch(/font-size:\s*var\(--tor-text-sm\)/)
    expect(count).toMatch(/color:\s*var\(--color-text-secondary\)/)
    expect(CSS).toMatch(/\.tor-page-header\s*\{[^}]*margin-block-end:\s*var\(--tor-space-4\)/)
    // the actions bottom-align with the count line: the row is flex-end
    expect(CSS).toMatch(/\.tor-page-header-row\s*\{[^}]*align-items:\s*flex-end/)
  })

  it('wraps below 1024 on the house line only, and writes no ring, raw size or keyframe of its own', () => {
    const medias = [...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])
    expect(medias).toEqual(['@media (max-width: 1023px)'])
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    expect(CSS).not.toMatch(/@keyframes/)
  })
})
