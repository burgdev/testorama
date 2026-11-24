/**
 * THE RUNG ORACLE (fix-mobile-parity-2, the owner's report 2: "No
 * statis number for example huge on mobile … only the Σ pill keeps
 * its number"): the compact rung may hide the FULL figure, but it may
 * never drop a count to an icon. The exact case from the report:
 * Σ ≥ 10k trips the ladder to rung 2 while a status sits under 10k —
 * that status's figure stays visible through the compact alias
 * (compactCount of a <10k figure IS the full figure).
 *
 * The ladder is driven for REAL: the group's element gets a
 * scrollWidth-by-rung stub (the same shape useNameFit's own unit
 * tests use) and a counts change re-runs the climb — the spec asserts
 * the landed rung, not a hand-set attribute.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorStatusCount from '../src/components/ui/TorStatusCount.vue'
import TorStatusCounts from '../src/components/ui/TorStatusCounts.vue'
import type { Counts } from '../src/api/types'

const SRC = join(import.meta.dirname, '..', 'src')
const countSrc = readFileSync(join(SRC, 'components', 'ui', 'TorStatusCount.vue'), 'utf8')
const groupSrc = readFileSync(join(SRC, 'components', 'ui', 'TorStatusCounts.vue'), 'utf8')

/** Σ 10,400 with failed under 10k — the owner's exact shape */
function hugeCounts(): Counts {
  return { failed: 8, broken: 121, passed: 10131, skipped: 40, unknown: 0, total: 10400, flaky: 0 }
}

/** stub the group element's geometry the way useNameFit measures it:
 * rung 0 and 1 overflow (500/400 vs 320), rung 2 fits (300 vs 320) —
 * the ladder must land on 2 */
function stubLadderTo2(el: HTMLElement) {
  const widths: Record<number, number> = { 0: 500, 1: 400, 2: 300, 3: 300 }
  Object.defineProperty(el, 'clientWidth', { configurable: true, value: 320 })
  Object.defineProperty(el, 'scrollWidth', {
    configurable: true,
    get() {
      return widths[+(el.dataset.rung ?? 0)] ?? 320
    },
  })
}

describe('the compact rung never drops a count (fix-mobile-parity-2)', () => {
  it('THE ORACLE: Σ ≥ 10k, a status < 10k, rung 2 — the status figure stays', async () => {
    const w = mount(TorStatusCounts, { props: { counts: hugeCounts(), variant: 'chip', name: 'hide' } })
    const el = w.element as HTMLElement
    stubLadderTo2(el)
    // a counts change re-keys the ladder — the climb reads the stubs
    await w.setProps({ counts: hugeCounts() })
    expect(el.dataset.rung, 'the ladder landed on rung 2').toBe('2')

    // every status pill carries BOTH figures: the full one (sr-only at
    // rung 2, still read) and the compact alias (shown at rung 2)
    const pills = w.findAll('.pill')
    expect(pills.length).toBe(5)
    for (const pill of pills) {
      expect(pill.find('.tsc-full').exists(), 'the full figure stays in the DOM (sr-only at rung 2)').toBe(true)
      const alias = pill.find('.tsc-compact')
      expect(alias.exists(), 'the compact alias rides every pill').toBe(true)
      expect(alias.text()).not.toBe('')
    }
    // the under-10k status's figure: the alias IS the full figure
    const failed = pills.find((p) => p.classes().includes('failed'))!
    expect(failed.find('.tsc-full').text()).toBe('8')
    expect(failed.find('.tsc-compact').text()).toBe('8')
    // Σ keeps its truncated alias — the case that always worked
    const total = pills.find((p) => p.classes().includes('total'))!
    expect(total.find('.tsc-full').text()).toBe('10,400')
    expect(total.find('.tsc-compact').text()).toBe('10.4k')
    w.unmount()
  })

  it('the alias rides EVERY count, not only ≥10k (the render guard is gone)', () => {
    const w = mount(TorStatusCount, { props: { status: 'failed', count: 4, variant: 'chip', name: 'hide' } })
    const alias = w.find('.tsc-compact')
    expect(alias.exists()).toBe(true)
    expect(alias.text()).toBe('4')
    expect(alias.attributes('aria-hidden')).toBe('true')
    expect(w.find('.tsc-full').text()).toBe('4')
    w.unmount()
    // the big figure keeps its distinct truncated alias
    const big = mount(TorStatusCount, { props: { status: 'failed', count: 12480, variant: 'chip', name: 'hide' } })
    expect(big.find('.tsc-full').text()).toBe('12,480')
    expect(big.find('.tsc-compact').text()).toBe('12.4k')
    big.unmount()
  })

  it('standalone chips never double-render: the alias is display:none by default', () => {
    // the component hides the alias itself; ONLY the group's rung-2
    // rule (higher specificity, :deep) shows it — the styleguide and
    // slotted hosts without a rung keep one figure per pill
    expect(countSrc).toMatch(/\.tsc-compact\s*\{\s*\n?\s*display:\s*none/m)
    expect(countSrc).not.toMatch(/v-if="compact/)
  })

  it('the cascade: rung 2 shows the alias and sr-onlys the full figure', () => {
    const show = groupSrc.match(/\[data-rung='2'\] :deep\(\.tsc-compact\)\s*\{[^}]*display:\s*inline/)
    expect(show, "rung 2 shows the compact alias").not.toBeNull()
    const hide = groupSrc.match(/\[data-rung='2'\] :deep\(\.tsc-full\)\s*\{/)
    expect(hide, 'rung 2 sr-onlys the full figure (never display:none — it stays readable)').not.toBeNull()
    // and the non-2 rungs keep the alias hidden (the group side)
    expect(groupSrc).toMatch(/:not\(\[data-rung='2'\]\) :deep\(\.tsc-compact\)\s*\{\s*\n?\s*display:\s*none/)
  })
})
