/**
 * The unified status badge pins (fix-report-overview DESIGN §2a):
 * TorStatusCount/TorStatusCounts — the two anatomies (chip = the
 * CounterBar capsule verbatim; stat = Allure's stats row with the
 * icon as the swatch), the TOTAL glyph law (Σ, never a status
 * circle), the measured name ladder (all names hide together into
 * the sr-only recipe; compact figures truncate; the wrap rung), and
 * useNameFit's rung order under shrinking width.
 */
import { describe, expect, it } from 'vitest'
import { ref } from 'vue'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorStatusCount from '../src/components/ui/TorStatusCount.vue'
import TorStatusCounts from '../src/components/ui/TorStatusCounts.vue'
import TorIcon from '../src/components/ui/TorIcon.vue'
import { useNameFit } from '../src/components/ui/useNameFit'
import type { Counts } from '../src/api/types'

const SRC = join(import.meta.dirname, '..', 'src')
const countSrc = readFileSync(join(SRC, 'components', 'ui', 'TorStatusCount.vue'), 'utf8')
const groupSrc = readFileSync(join(SRC, 'components', 'ui', 'TorStatusCounts.vue'), 'utf8')

function counts(over: Partial<Counts> = {}): Counts {
  return { passed: 6, failed: 2, broken: 1, skipped: 1, unknown: 0, total: 10, flaky: 0, ...over }
}

describe('the total glyph: Σ, never a status shape', () => {
  it('TorIcon name="total" renders the Sigma glyph (the Lucide side)', () => {
    const w = mount(TorIcon, { props: { name: 'total', size: 14 } })
    expect(w.find('svg').exists()).toBe(true)
    w.unmount()
  })
  it('the registry carries total: Sigma (no allure sum glyph exists)', () => {
    const iconSrc = readFileSync(join(SRC, 'components', 'ui', 'TorIcon.vue'), 'utf8')
    expect(iconSrc).toMatch(/total:\s*Sigma/)
  })
  it('the chip Total = the NEUTRAL capsule + Σ, not a status circle', () => {
    const w = mount(TorStatusCount, { props: { status: 'total', count: 10, variant: 'chip', name: 'hide' } })
    const pill = w.find('.pill')
    expect(pill.classes()).toContain('total')
    expect(pill.find('.total-glyph').exists()).toBe(true)
    // no status circle rides the total pill
    expect(pill.find('.glyph.failed').exists()).toBe(false)
    w.unmount()
  })
})

describe('the chip anatomy (CounterBar\'s capsule, verbatim + the name)', () => {
  it('name=hide renders NO name span — pixel for pixel the old pill', () => {
    const w = mount(TorStatusCount, { props: { status: 'failed', count: 4, variant: 'chip', name: 'hide' } })
    expect(w.find('.tsc-name').exists()).toBe(false)
    const pill = w.find('.pill')
    expect(pill.classes()).toContain('failed')
    expect(pill.find('.glyph.failed').exists()).toBe(true)
    // fix-mobile-parity-2: the compact alias rides every pill (hidden
    // outside rung 2), so the count figure is read off .tsc-full
    expect(pill.find('.tsc-full').text()).toBe('4')
    w.unmount()
  })
  it('the count carries the title sentence; the icon box is the fixed square with the optical nudges', () => {
    const w = mount(TorStatusCount, { props: { status: 'failed', count: 4, variant: 'chip', name: 'auto' } })
    expect(w.attributes('title')).toBe('4 failed')
    w.unmount()
    // the fixed square + the measured nudges moved with the capsule
    expect(countSrc).toContain('width: 14px')
    expect(countSrc).toContain('height: 14px')
    expect(countSrc).toMatch(/\.glyph\.broken[^{]*\{[^}]*translateY\(0\.8px\)/)
    expect(countSrc).toMatch(/\.glyph\.unknown[^{]*\{[^}]*translateY\(0\.5px\)/)
  })
  it('the compact alias always rides the count, aria-hidden (fix-mobile-parity-2: the count never drops)', () => {
    const w = mount(TorStatusCount, { props: { status: 'total', count: 12480, variant: 'chip', name: 'hide' } })
    expect(w.find('.tsc-compact').attributes('aria-hidden')).toBe('true')
    expect(w.find('.tsc-full').text()).toBe('12,480')
    expect(w.find('.tsc-compact').text()).toBe('12.4k')
    w.unmount()
    // a <10k count keeps its alias too — the OLD render guard (only
    // when the alias differs) dropped the figure to an icon at rung 2;
    // the alias now always exists (hidden by default, shown at rung 2
    // by the group — statusCountsRung.spec.ts is the oracle)
    const small = mount(TorStatusCount, { props: { status: 'failed', count: 4, variant: 'chip', name: 'hide' } })
    expect(small.find('.tsc-compact').exists()).toBe(true)
    expect(small.find('.tsc-compact').text()).toBe('4')
    small.unmount()
  })
})

describe('the group: order, zero law, the ladder CSS', () => {
  it('Total leads, worst-first after; unknown only when > 0; zero omitted', () => {
    const w = mount(TorStatusCounts, { props: { counts: counts(), variant: 'chip', name: 'hide' } })
    const order = w.findAll('.pill').map((p) => p.classes().filter((c) => c !== 'pill')[0])
    expect(order).toEqual(['total', 'failed', 'broken', 'passed', 'skipped'])
    expect(w.attributes('role')).toBe('img')
    expect(w.attributes('aria-label')).toBe('Run totals: 10 total, 2 failed, 1 broken, 6 passed, 1 skipped')
    w.unmount()
    // zero=show keeps the zero statuses (the filter rows); unknown
    // STILL rides only when > 0
    const w2 = mount(TorStatusCounts, { props: { counts: counts(), variant: 'chip', name: 'hide', zero: 'show' } })
    expect(w2.findAll('.pill').length).toBe(5)
    w2.unmount()
  })
  it('the stat variant: the divider after Total, Allure\'s anatomy tokens', () => {
    const w = mount(TorStatusCounts, { props: { counts: counts(), variant: 'stat', name: 'auto' } })
    expect(w.find('.tsc-divider').exists()).toBe(true)
    const stat = w.findAll('.tsc-stat')
    expect(stat.length).toBe(5)
    // name above the line
    expect(stat[1]!.find('.tsc-name').text()).toBe('Failed')
    w.unmount()
    expect(groupSrc).toContain('gap: 16px')
    expect(groupSrc).toContain("grid-template-columns: repeat(3, max-content)")
    expect(groupSrc).toContain('column-gap: 20px')
    expect(groupSrc).toContain('row-gap: 12px')
  })
  it('ALL names hide together (the ladder law) — into sr-only, never display:none', () => {
    // the rung CSS hides every .tsc-name at rung 1 and 2 (a row with
    // some names shown and others hidden reads broken); the recipe is
    // the clip, so hidden names stay in the a11y tree
    for (const rung of ['1', '2']) {
      const re = new RegExp(`\\[data-rung='${rung}'\\][^\\{]*:deep\\(\\.tsc-name\\)`)
      expect(re.test(groupSrc), `rung ${rung} hides the names`).toBe(true)
    }
    expect(groupSrc).not.toMatch(/display:\s*none[^}]*\/\* names/)
  })
  it('the compact rung: the FULL figure goes sr-only, the alias shows', () => {
    expect(groupSrc).toContain("[data-rung='2'] :deep(.tsc-full)")
    const m = groupSrc.match(/\[data-rung='2'\] :deep\(.tsc-compact\)\s*\{[^}]*display:\s*inline/)
    expect(m, 'rung 2 shows the compact alias').not.toBeNull()
  })
  it('the ladder walks every rung for auto (0→1→2→3; the live-pane probe law)', () => {
    // the component builds the array (the ruling's exact order); the
    // [0,2] shortcut once landed the 350px report pane on COMPACT while
    // names-off alone fit — pinned so it cannot return
    expect(groupSrc).toMatch(/if \(props\.name !== 'hide'\) r\.push\(0\)\n\s*if \(props\.name !== 'show'\) r\.push\(1\)\n\s*r\.push\(2\)/)
  })
  it('the wrap rung: the stat grid + the divider hides; chips wrap', () => {
    expect(groupSrc).toMatch(/v-stat\[data-rung='3'\][^{}]*\{[^}]*display:\s*grid/)
    expect(groupSrc).toMatch(/v-stat\[data-rung='3'\][^{}]*\.tsc-divider[^{}]*\{[^}]*display:\s*none/)
  })
})

describe('useNameFit: the rung ladder under shrinking width', () => {
  interface ElStub {
    dataset: Record<string, string>
    clientWidth: number
    scrollWidth: number
  }
  function stubEl(widthByRung: Record<number, number>, client: number): ElStub {
    const el: ElStub = {
      dataset: {},
      clientWidth: client,
      scrollWidth: client,
    }
    Object.defineProperty(el, 'scrollWidth', {
      get() {
        const rung = +(el.dataset.rung ?? 0)
        return widthByRung[rung] ?? widthByRung[0] ?? client
      },
    })
    return el
  }

  it('steps 0→1→2→3 only as far as needed (all-or-nothing per step)', () => {
    const cases: { widths: Record<number, number>; client: number; rungs: number[]; want: number }[] = [
      // everything fits with names on
      { widths: { 0: 300, 1: 260, 2: 240, 3: 240 }, client: 320, rungs: [0, 1, 2, 3], want: 0 },
      // only the names-off rung fits
      { widths: { 0: 400, 1: 300, 2: 280, 3: 280 }, client: 320, rungs: [0, 1, 2, 3], want: 1 },
      // compact needed
      { widths: { 0: 500, 1: 400, 2: 300, 3: 300 }, client: 320, rungs: [0, 1, 2, 3], want: 2 },
      // nothing fits: the wrap rung always fits by construction
      { widths: { 0: 500, 1: 400, 2: 350, 3: 300 }, client: 320, rungs: [0, 1, 2, 3], want: 3 },
      // the scroll hosts never wrap (fix-mobile-report): max rung 2
      { widths: { 0: 500, 1: 400, 2: 350, 3: 300 }, client: 320, rungs: [0, 1, 2], want: 2 },
      // name=hide starts past the names
      { widths: { 0: 500, 1: 300, 2: 280, 3: 280 }, client: 320, rungs: [1, 2, 3], want: 1 },
    ]
    for (const c of cases) {
      const el = ref<HTMLElement | null>(stubEl(c.widths, c.client) as unknown as HTMLElement)
      const key = ref('k0')
      const rung = useNameFit(el, { rungs: c.rungs as 0[], key: () => key.value })
      expect(rung.value, `widths ${JSON.stringify(c.widths)} client ${c.client} rungs ${c.rungs}`).toBe(c.want)
      // a content change re-climbs from the top
      key.value = 'k1'
      expect(rung.value).toBe(c.want)
    }
  })
})
