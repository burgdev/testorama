/**
 * TorSplitDivider (add-report-ux-refinements item 1): the ONE shared
 * separator for every resizable split — compare's obvious hover
 * treatment (the user's pick), a thinner resting line, a centered grip
 * handle on hover; the full WAI-ARIA separator pattern preserved.
 *
 * This spec pins the COMPONENT contract (events + a11y), the token
 * source (brand.css owns every value), and the two consumers' wiring
 * (the report + compare views render it with their own width models).
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'

function mountDivider(over: Record<string, unknown> = {}) {
  return mount(TorSplitDivider, {
    props: { label: 'Resize the tree pane', min: 240, max: 560, now: 340, testid: 'report-split', ...over },
    attachTo: document.body,
  })
}

describe('the component contract', () => {
  it('renders the WAI-ARIA focusable separator with the view-units triad', () => {
    const w = mountDivider()
    const el = w.find('[data-testid="report-split"]')
    expect(el.exists()).toBe(true)
    expect(el.attributes('role')).toBe('separator')
    expect(el.attributes('aria-orientation')).toBe('vertical')
    expect(el.attributes('aria-label')).toBe('Resize the tree pane')
    expect(el.attributes('tabindex')).toBe('0')
    expect(el.attributes('aria-valuemin')).toBe('240')
    expect(el.attributes('aria-valuemax')).toBe('560')
    expect(el.attributes('aria-valuenow')).toBe('340')
    // the grip handle is decorative chrome — never in the a11y tree
    expect(el.find('.tor-split-handle').attributes('aria-hidden')).toBe('true')
    w.unmount()
  })

  it('a drag: pointerdown emits resize(clientX) immediately, moves follow, dragend persists', async () => {
    const w = mountDivider()
    const el = w.find('[data-testid="report-split"]')
    el.element.dispatchEvent(new MouseEvent('pointerdown', { clientX: 340, bubbles: true }))
    await Promise.resolve()
    expect(w.emitted('resize')).toEqual([[340]]) // grab-anywhere: the line meets the pointer
    expect(el.attributes('data-dragging')).toBeDefined()
    expect(document.documentElement.classList.contains('tor-split-dragging')).toBe(true)

    el.element.dispatchEvent(new MouseEvent('pointermove', { clientX: 500, bubbles: true }))
    await Promise.resolve()
    expect(w.emitted('resize')).toEqual([[340], [500]])

    el.element.dispatchEvent(new MouseEvent('pointerup', { bubbles: true }))
    await Promise.resolve()
    expect(el.attributes('data-dragging')).toBeUndefined()
    expect(w.emitted('dragend')).toHaveLength(1) // the view persists HERE, never per move
    expect(document.documentElement.classList.contains('tor-split-dragging')).toBe(false)
    w.unmount()
  })

  it('keyboard: ←/→ emit key(±1), Home/End the bounds, Enter joins double-click on reset', async () => {
    const w = mountDivider()
    const el = w.find('[data-testid="report-split"]')
    await el.trigger('keydown', { key: 'ArrowRight' })
    await el.trigger('keydown', { key: 'ArrowLeft' })
    expect(w.emitted('key')).toEqual([[1], [-1]]) // the view applies ITS OWN step units
    await el.trigger('keydown', { key: 'Home' })
    await el.trigger('keydown', { key: 'End' })
    expect(w.emitted('bound')).toEqual([['min'], ['max']])
    await el.trigger('keydown', { key: 'Enter' })
    await el.trigger('dblclick')
    expect(w.emitted('reset')).toHaveLength(2)
    w.unmount()
  })

  it('unmount during a drag clears the shared cursor class', async () => {
    const w = mountDivider()
    w.find('[data-testid="report-split"]').element.dispatchEvent(
      new MouseEvent('pointerdown', { clientX: 340, bubbles: true }),
    )
    await Promise.resolve()
    expect(document.documentElement.classList.contains('tor-split-dragging')).toBe(true)
    w.unmount()
    expect(document.documentElement.classList.contains('tor-split-dragging')).toBe(false)
  })
})

describe('the token source + the consumers (one separator everywhere)', () => {
  const brand = readFileSync(resolve(process.cwd(), 'src/styles/brand.css'), 'utf8')
  const report = readFileSync(resolve(process.cwd(), 'src/views/TestRunReportView.vue'), 'utf8')
  const compare = readFileSync(resolve(process.cwd(), 'src/views/TestRunCompareView.vue'), 'utf8')
  const splitModel = readFileSync(resolve(process.cwd(), 'src/composables/useSplitWidth.ts'), 'utf8')

  it('brand.css owns the separator values under the item-1 comment block', () => {
    expect(brand).toContain('SPLIT SEPARATOR TOKENS (add-report-ux-refinements item 1)')
    for (const token of [
      '--tor-split-track',
      '--tor-split-line-w',
      '--tor-split-line-hover-w',
      '--tor-split-line',
      '--tor-split-line-hover',
      '--tor-split-handle-w',
      '--tor-split-handle-h',
    ]) {
      expect(brand).toContain(`${token}:`)
    }
  })

  it('the component reads ONLY tokens — no hand-rolled separator colors', () => {
    const comp = readFileSync(resolve(process.cwd(), 'src/components/ui/TorSplitDivider.vue'), 'utf8')
    expect(comp).toContain('var(--tor-split-line)')
    expect(comp).toContain('var(--tor-split-line-hover)')
    // the thinner resting line + the hover width step are token-driven
    expect(brand).toMatch(/--tor-split-line-w:\s*2px/)
    expect(brand).toMatch(/--tor-split-line-hover-w:\s*3px/)
  })

  it('BOTH split views consume the shared component and no longer define their own separator CSS', () => {
    expect(report).toContain('<TorSplitDivider')
    expect(compare).toContain('<TorSplitDivider')
    // the retired hand-rolled treatments are gone
    expect(report).not.toContain('.rp-divider {')
    expect(compare).not.toContain('.cv-split {')
    // both grids carry the token track width
    expect(report).toContain('var(--tor-split-track) minmax(0, 1fr)')
    expect(compare).toContain('var(--tor-split-track) minmax(280px, 1fr)')
  })

  it('the width bounds law (item 1.2): min 240 both panes, left pane capped 560', () => {
    // fix-case-view-parity P0-3: the px bounds live ONCE in the shared
    // useSplitWidth composable (the report + the case view + the
    // defects registry consume it; compare keeps its ratio model)
    expect(splitModel).toContain('SPLIT_MIN_PX = 240')
    expect(splitModel).toContain('SPLIT_MAX_PX = 560')
    expect(splitModel).toContain('SPLIT_DETAIL_MIN_PX = 280')
    expect(report).toContain("useSplitWidth('tor.report.treeWidth'")
    // compare: the same bounds in px, expressed as ratios
    expect(compare).toContain('const LIST_MIN_PX = 240')
    expect(compare).toContain('const LIST_MAX_PX = 560')
    expect(compare).toContain('const RIGHT_MIN_PX = 280')
  })
})
