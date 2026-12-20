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
import { ApiError } from '@/api/client'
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

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The links read's load error reads its failure by KIND through the landed table
// under its what (the thrown value kept, the copy derived — `useErrorCopy`; R4:
// the inverted literal "The defect links for this failure could not be loaded."
// is gone, the operation rides the title). Mutants: M1 (the kind test inverted)
// and M2 (the hint restored on 5xx) red the 500 leg; M3 (a host flattening its
// message) reds the id line.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`

describe('ResultDefectLinks: the error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  const KINDS: [string, ApiError, { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', new ApiError(500, 'internal', EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', new ApiError(0, 'network', 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', new ApiError(401, 'unauthorized', 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', new ApiError(404, 'result-not-found', 'no such result "r1"', 'open the run again'), { title: 'no such result "r1"', hint: 'open the run again' }],
  ]
  for (const [kind, err, want] of KINDS) {
    it(`the links read under ${kind} reads the table's copy under its what`, async () => {
      useAuthStore().profile = { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } as never
      apiMock.mockRejectedValue(err)
      wrapper = mount(ResultDefectLinks, { props: { project: 'demo', resultId: 'r1' }, attachTo: document.body })
      await flushPromises()
      const alert = wrapper.find('.state[role="alert"]')
      expect(alert.exists(), 'the error state renders').toBe(true)
      expect(alert.find('.state-title').text()).toBe(`Defect links unavailable: ${want.title}`)
      expect(alert.find('.state-hint').text()).toBe(want.hint)
      const id = alert.find('code.state-id')
      if (want.id) {
        expect(id.text()).toBe(want.id)
        expect(id.attributes('title')).toBe(want.id)
        expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
      } else {
        expect(id.exists()).toBe(false)
      }
      expect(alert.text()).not.toContain('could not be loaded')
      if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
      expect(alert.find('button.retry').exists()).toBe(true)
    })
  }
})
