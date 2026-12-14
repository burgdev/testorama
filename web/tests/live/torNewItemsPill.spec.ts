/**
 * TorNewItemsPill spec (add-design-system S-L, §8.5 row 2): the
 * affordance itself — count copy (plural/singular), hidden at zero,
 * the reveal emit, and the polite announcement of count changes.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('TorNewItemsPill', () => {
  it('renders nothing at count 0 (no arrivals, no affordance)', () => {
    const w = mount(TorNewItemsPill, { props: { count: 0, noun: 'testruns' } })
    expect(w.find('[data-testid="tor-new-items-pill"]').exists()).toBe(false)
  })

  it('the copy: "3 new testruns · Show" (plural)', async () => {
    const w = mount(TorNewItemsPill, { props: { count: 3, noun: 'testruns' } })
    expect(w.get('[data-testid="tor-new-items-pill"]').text()).toBe('3 new testruns · Show')
    expect(w.get('[data-testid="tor-new-items-pill"]').attributes('data-count')).toBe('3')
  })

  it('the copy: "1 new testrun · Show" (singular)', () => {
    const w = mount(TorNewItemsPill, {
      props: { count: 1, noun: 'testruns', nounSingular: 'testrun' },
    })
    expect(w.get('[data-testid="tor-new-items-pill"]').text()).toBe('1 new testrun · Show')
  })

  it('falls back to the plural noun when no singular is given', () => {
    const w = mount(TorNewItemsPill, { props: { count: 1, noun: 'defects' } })
    expect(w.get('[data-testid="tor-new-items-pill"]').text()).toBe('1 new defects · Show')
  })

  it('the click emits reveal — the ONLY reveal path', async () => {
    const w = mount(TorNewItemsPill, { props: { count: 2, noun: 'testruns' } })
    await w.get('[data-testid="tor-new-items-pill"]').trigger('click')
    expect(w.emitted('reveal')).toHaveLength(1)
  })

  it('the pill is a BUTTON in the tab order (reachable without a pointer)', () => {
    const w = mount(TorNewItemsPill, { props: { count: 2, noun: 'testruns' } })
    expect(w.get('[data-testid="tor-new-items-pill"]').element.tagName).toBe('BUTTON')
  })

  it('count changes announce politely into #tor-live (the ONE region)', async () => {
    const w = mount(TorNewItemsPill, {
      props: { count: 1, noun: 'testruns', nounSingular: 'testrun' },
      attachTo: document.body,
    })
    expect(document.getElementById('tor-live')?.textContent).toContain('1 new testrun')
    await w.setProps({ count: 4 } as never)
    expect(document.getElementById('tor-live')?.textContent).toContain('4 new testruns')
    w.unmount()
  })

  it('dropping back to 0 renders nothing again (the reveal consumed the buffer)', async () => {
    const w = mount(TorNewItemsPill, { props: { count: 2, noun: 'testruns' } })
    await w.setProps({ count: 0 } as never)
    expect(w.find('[data-testid="tor-new-items-pill"]').exists()).toBe(false)
    await nextTick()
  })
})
