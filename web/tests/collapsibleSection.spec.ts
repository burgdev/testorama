/**
 * CollapsibleSection fold-a11y (openspec add-collapse-ui-updates, task
 * 3): the generic fold adopts the C2 disclosure grammar CompareSection
 * established. The closed body is unreachable: inert takes it out of
 * the tab order and the a11y tree (the jsdom-assertable half; the
 * visibility:hidden CSS is the other), while the fold stays the
 * always-bound aria-controls target (id + role + label never dangle).
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CollapsibleSection from '@/components/report/CollapsibleSection.vue'

afterEach(() => {
  document.body.innerHTML = ''
})

describe('CollapsibleSection: the C2 disclosure grammar', () => {
  it('a closed fold is unreachable: inert while collapsed, the region never dangles', async () => {
    const w = mount(CollapsibleSection, {
      props: { title: 'Summary' },
      slots: { default: '<p data-testid="fold-body">summary text</p>' },
    })
    const toggle = w.find('button.csec-head')
    const fold = w.find('.csec-fold')
    // the fold is ALWAYS the aria-controls target: id + role + label
    // never unbind while closed (a dangling reference is its own
    // defect; the button keeps aria-expanded and region semantics stay)
    const foldId = fold.attributes('id')
    expect(foldId).toBeTruthy()
    expect(toggle.attributes('aria-controls')).toBe(foldId)
    expect(fold.attributes('role')).toBe('region')
    expect(fold.attributes('aria-labelledby')).toBe(toggle.attributes('id'))
    expect(toggle.attributes('aria-expanded')).toBe('false')
    // CLOSED → inert (0fr + opacity alone left the body in the tab
    // order and the a11y tree; inert takes it out of both. Geometry
    // is kept (no display:none, the page does not jump on open)
    const inertWhileClosed =
      fold.element.hasAttribute('inert') || (fold.element as HTMLElement).inert === true
    expect(inertWhileClosed).toBe(true)
    // OPEN → reachable and labelled, inert gone, content rendered
    await toggle.trigger('click')
    const fold2 = w.find('.csec-fold')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(fold2.attributes('id')).toBe(foldId)
    expect(fold2.attributes('role')).toBe('region')
    expect(fold2.attributes('aria-labelledby')).toBe(toggle.attributes('id'))
    expect(fold2.element.hasAttribute('inert')).toBe(false)
    expect((fold2.element as HTMLElement).inert).not.toBe(true)
    expect(w.find('[data-testid="fold-body"]').text()).toBe('summary text')
    w.unmount()
  })

  it('a default-open section starts reachable and closes back to inert', async () => {
    const w = mount(CollapsibleSection, {
      props: { title: 'History', open: true },
      slots: { default: '<p>history rows</p>' },
    })
    const toggle = w.find('button.csec-head')
    const fold = w.find('.csec-fold')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(fold.element.hasAttribute('inert')).toBe(false)
    await toggle.trigger('click')
    const fold2 = w.find('.csec-fold')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(fold2.element.hasAttribute('inert')).toBe(true)
    expect(fold2.attributes('id')).toBe(fold.attributes('id'))
    w.unmount()
  })
})
