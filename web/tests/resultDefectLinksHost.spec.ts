/**
 * THE ATTACH PICKER's HOST PASSES THE POPOVER ENGINE's SHIFT (openspec
 * fix-phone-tier-report-and-picker-defects, item 2 / design 2; RULED THE
 * HOST's).
 *
 * THE FINDING (measured on the tip, cont/item2-attach-picker-panel): the
 * panel read [-25, 349] at 390 on the report detail's Defects tab (374 wide,
 * 25 px past the left edge) and [-9, 365] on the case view's Test runs tab
 * (the host's second mount), both themes, at open and with a search
 * answered; inside at 640, 820, 1024 and 1440. THE SOURCE: `TorPopover`'s
 * `shiftIntoView` defaults false; its doc: "Hosts pass the prop, never reach
 * for the card or the wrapper"; this host passes `placement="bottom-end"`
 * `:width="420"` and no shift, where RunSwitcher and TorGroupByPicker pass
 * it. THE FIX: `shift-into-view` on the host's TorPopover, both mounts by the
 * one edit (the engine untouched). The journey (attach-picker-popover-390
 * e2e.ts) reads the panel's box; this cell reads the prop the host passes.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  const actual = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return { ...actual, api: (...a: unknown[]) => apiMock(...a) }
})

import TorPopover from '@/components/ui/TorPopover.vue'
import { useAuthStore } from '@/stores/auth'
const ResultDefectLinks = (await import('@/components/defects/ResultDefectLinks.vue')).default

let wrapper: VueWrapper | null = null

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: [], page: { total: 0 } }))
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
})

describe('ResultDefectLinks passes the popover engine\'s shiftIntoView (Law L38\'s edge clause: the prop is the host\'s to pass)', () => {
  it('the attach picker\'s TorPopover reads shiftIntoView true', async () => {
    useAuthStore().profile = { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } as never
    wrapper = mount(ResultDefectLinks, { props: { project: 'demo', resultId: 'r1' }, attachTo: document.body })
    await flushPromises()
    const pop = wrapper.findComponent(TorPopover)
    expect(pop.exists(), 'the attach picker rides TorPopover').toBe(true)
    expect(pop.props('shiftIntoView'), 'the host passes the shift').toBe(true)
    expect(pop.props('placement'), 'the placement as it was').toBe('bottom-end')
    expect(pop.props('width'), 'the width as it was').toBe(420)
  })
})
