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
    await w.setProps({ counts: hugeCounts() } as never) // the Partial<> cast: the analyzer's known gap (the caseCollab precedent)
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

  // ── the audit additions (add-frontend-audit task 4 — the standing
  // suite's unit tier): the NEVER-DROPS law beyond the original rung-2
  // oracle — the count follows the data through re-keys, and the wrap
  // rung keeps readable figures too (the sweep's matrix found the
  // class at every rung; the law is rung-independent) ─────────────────
  it('AUDIT T4: a counts change re-keys the ladder and the alias follows the NEW figure (never stale, never dropped)', async () => {
    const w = mount(TorStatusCounts, { props: { counts: hugeCounts(), variant: 'chip', name: 'hide' } })
    const el = w.element as HTMLElement
    stubLadderTo2(el)
    await w.setProps({ counts: hugeCounts() } as never) // the Partial<> cast: the analyzer's known gap (the caseCollab precedent)
    expect(el.dataset.rung).toBe('2')
    const failed = () => w.findAll('.pill').find((p) => p.classes().includes('failed'))!
    expect(failed().find('.tsc-compact').text()).toBe('8')
    // the data changes under the same rung: 8 → 12 failed
    await w.setProps({ counts: { ...hugeCounts(), failed: 12, total: 10404 } } as never)
    expect(el.dataset.rung, 'the ladder re-climbed on the re-key').toBe('2')
    expect(failed().find('.tsc-full').text()).toBe('12')
    expect(failed().find('.tsc-compact').text()).toBe('12')
    // and a drop back under the 10k boundary the other way (total
    // 1120 — NOTHING crosses 10k in this step): every alias is the
    // full figure again; the figure still never drops
    await w.setProps({ counts: { failed: 9, broken: 121, passed: 950, skipped: 40, unknown: 0, total: 1120, flaky: 0 } } as never)
    expect(failed().find('.tsc-compact').text()).toBe('9')
    w.unmount()
  })

  it('AUDIT T4: the WRAP rung (3) keeps every readable figure — no rung lands a pill without a number', async () => {
    const w = mount(TorStatusCounts, { props: { counts: hugeCounts(), variant: 'chip', name: 'hide' } })
    const el = w.element as HTMLElement
    // rungs 0-2 all overflow; only 3 (wrap) fits — the ladder must land on 3
    const widths: Record<number, number> = { 0: 500, 1: 500, 2: 500, 3: 300 }
    Object.defineProperty(el, 'clientWidth', { configurable: true, value: 320 })
    Object.defineProperty(el, 'scrollWidth', {
      configurable: true,
      get() {
        return widths[+(el.dataset.rung ?? 0)] ?? 320
      },
    })
    await w.setProps({ counts: hugeCounts() } as never) // the Partial<> cast: the analyzer's known gap (the caseCollab precedent)
    expect(el.dataset.rung, 'the ladder landed on the wrap rung').toBe('3')
    for (const pill of w.findAll('.pill')) {
      expect(pill.find('.tsc-full').exists(), 'the full figure stays in the DOM (shown again past rung 2)').toBe(true)
      expect(pill.find('.tsc-full').text()).not.toBe('')
      expect(pill.find('.tsc-compact').exists(), 'the alias still rides every pill').toBe(true)
    }
    // THE CASCADE-SOURCE PIN (the opus fix round): jsdom never applies
    // the scoped CSS, so "the full figure is SHOWN at rung 3" is
    // proven against the SOURCE — the ONLY rule anywhere that hides
    // .tsc-full is the rung-2 sr-only rule (never display:none, never
    // any other rung): at rung 3 nothing can be hiding it
    const fullRules = [...groupSrc.matchAll(/[^{}]*\.tsc-full[^{}]*\{[^}]*\}/g)].map((m) => m[0])
    expect(fullRules.length, 'exactly ONE group rule touches the full figure').toBe(1)
    expect(fullRules[0], 'that rule is the rung-2 sr-only clip').toMatch(/\[data-rung='2'\]/)
    expect(fullRules[0], 'it sr-onlys (never display:none — the figure stays readable)').toMatch(/clip-path:/)
    expect(fullRules[0]).not.toMatch(/display:\s*none/)
    // the child side: NO style rule targets .tsc-full at all (only the
    // group's :deep cascade may — scanning the style block, never the
    // template, so the .tsc-compact display:none can't false-match)
    const countStyles = countSrc.slice(countSrc.indexOf('<style'))
    expect([...countStyles.matchAll(/[^{}]*\.tsc-full[^{}]*\{[^}]*\}/g)], 'the child component styles its full figure NOT AT ALL').toHaveLength(0)
    w.unmount()
  })
})

/** U4 (openspec fix-loading-states, R1 and R4): a number that is not
 *  read is never a zero */
describe('TorStatusCount without a number (U4)', () => {
  it.each(['chip', 'stat'] as const)('%s: the icon, a block, and the name "Failed, loading"', (variant) => {
    const w = mount(TorStatusCount, { props: { status: 'failed', variant } })
    expect(w.find(variant === 'chip' ? '.glyph' : '.disc').exists(), 'the icon').toBe(true)
    expect(w.find('.tsc-wait.tor-shimmer').exists(), 'the block').toBe(true)
    expect(w.find('.tsc-count').exists(), 'no figure').toBe(false)
    expect(w.find('.tor-sr').text()).toBe('Failed, loading')
    expect(w.find('.tsc').attributes('title')).toBe('Failed, loading')
    expect(w.find('.tsc-name').attributes('aria-hidden'), 'the name is said once').toBe('true')
    expect(w.text()).not.toMatch(/\d/)
  })

  it.each(['chip', 'stat'] as const)('%s: with 0 it says "0"', (variant) => {
    const w = mount(TorStatusCount, { props: { status: 'failed', count: 0, variant } })
    expect(w.find('.tsc-full').text()).toBe('0')
    expect(w.find('.tsc-wait').exists()).toBe(false)
    expect(w.find('.tsc').attributes('title')).toBe('0 failed')
    expect(w.find('.tor-sr').exists()).toBe(false)
  })

  it.each(['chip', 'stat'] as const)('%s: a failed read draws no block and says no "loading"', (variant) => {
    const w = mount(TorStatusCount, { props: { status: 'failed', variant, unread: true } })
    expect(w.find('.tsc-wait').exists()).toBe(false)
    expect(w.find('.tsc-count').exists()).toBe(false)
    expect(w.find('.tor-sr').text()).toBe('Failed')
    expect(w.find('.tsc').attributes('title')).toBe('Failed')
  })
})
