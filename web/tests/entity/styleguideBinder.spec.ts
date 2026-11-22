/**
 * The styleguide binder's §4.1 contract (the opus-review fix round):
 * the fixture registry renders the REAL cards on fixture data (the
 * card contract's `data` short-circuit — never a fetch) and the REAL
 * frame's owned states under the toggles — no second copy of the
 * frame's markup can drift (the stub FixtureCard stays with the
 * Motion/TorPopover demos).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router/routes'
import { fixtureCardCfg, fixtureCardRegistry } from '@/views/styleguide/cardRegistry'
import { resetEntityFetchCacheForTests } from '@/components/entity/useEntityFetch'
import { ensureShellOutlets } from '@/components/ui/layers'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...(a as [string, unknown?])),
}))

const router = createRouter({ history: createMemoryHistory(), routes })
beforeEach(async () => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  apiMock.mockReset()
  resetEntityFetchCacheForTests()
  fixtureCardCfg.latencyMs = 0
  fixtureCardCfg.fail = false
  await router.push('/')
  await router.isReady()
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** mount the binder's component for a kind, the TorEntityId way:
 *  through the registry the styleguide provides */
function mountBinder(kind: 'defect' | 'run' | 'case' | 'suggestion' | 'link') {
  const comp = fixtureCardRegistry().component(kind)
  expect(comp).toBeTruthy()
  return mount(comp as never, { attachTo: document.getElementById('app')!, global: { plugins: [router] } })
}

describe('the fixture binder (§4.1: the REAL cards, fed by fixtures)', () => {
  it('defect: the real DefectCard renders the fixture wire entity; NO fetch ever runs', async () => {
    const w = mountBinder('defect')
    // the real card is a defineAsyncComponent — wait for the content
    await vi.waitFor(() => expect(w.find('[data-testid="defect-tooltip"]').exists()).toBe(true))
    expect(w.find('[data-testid="state-pill"]').exists()).toBe(true) // the real card's pill
    expect(w.text()).toContain('AssertionError: expected 200, got 502 on /api/v1/login')
    expect(w.text()).toContain('12 occurrences')
    expect(w.text()).toContain('DFC-9DFC39A') // the fixture id, short form
    expect(apiMock).not.toHaveBeenCalled() // the `data` short-circuit, never a fetch
    w.unmount()
  })

  it('run: the real RunCard (fixture counters, the open footer)', async () => {
    const w = mountBinder('run')
    await vi.waitFor(() => expect(w.text()).toContain('Python demo suite #25'))
    expect(w.get('[data-testid="entity-card-open"]').text()).toBe('Open in Report')
    expect(apiMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('every card kind resolves to a binder; result/caseRevision resolve null (no card)', () => {
    const reg = fixtureCardRegistry()
    for (const k of ['defect', 'run', 'case', 'suggestion', 'link'] as const) expect(reg.component(k)).toBeTruthy()
    expect(reg.component('result')).toBeNull()
    expect(reg.component('caseRevision')).toBeNull()
  })

  it('the latency toggle drives the REAL frame skeleton, then the real card', async () => {
    vi.useFakeTimers()
    try {
      fixtureCardCfg.latencyMs = 400
      const w = mountBinder('defect')
      await flushPromises()
      const skel = w.find('[data-testid="entity-card-loading"]')
      expect(skel.exists()).toBe(true) // the frame's skeleton
      expect(skel.attributes('aria-busy')).toBe('true')
      await vi.advanceTimersByTimeAsync(410)
      await vi.waitFor(() => expect(w.find('[data-testid="state-pill"]').exists()).toBe(true))
      expect(w.find('[data-testid="entity-card-loading"]').exists()).toBe(false)
      w.unmount()
    } finally {
      vi.useRealTimers()
      fixtureCardCfg.latencyMs = 0
    }
  })

  it('the failure toggle drives the REAL frame failed state, the defect wire state on the line', async () => {
    fixtureCardCfg.fail = true
    const w = mountBinder('defect')
    await flushPromises()
    const fail = w.find('[data-testid="entity-card-error"]')
    expect(fail.exists()).toBe(true)
    expect(fail.text()).toContain('Defect unavailable (pruned or hidden)')
    expect(fail.text()).toContain('new') // the fixture defect's state rides the failed line
    expect(w.find('[data-testid="defect-tooltip-open"]').exists()).toBe(false)
    w.unmount()
  })
})
