/**
 * The styleguide sections' own laws (fix-micro-2026-12-07):
 *
 *   - item 14 (the full UI review's N1): the TorEntityId section's
 *     "Inside a navigating row" example resolves its route — the row
 *     mounts as a link and the section never throws "Missing required
 *     param spaceId" at mount.
 *   - item 44: the TorEntityIdCard note is prose without em dashes.
 */
import { beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import TorEntityIdSection from '@/views/styleguide/sections/TorEntityId.vue'
import TorEntityIdCardSection from '@/views/styleguide/sections/TorEntityIdCard.vue'

let router: Router

beforeEach(async () => {
  document.body.innerHTML = ''
  router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/')
  await router.isReady()
})

function mountSection(component: unknown): VueWrapper {
  return mount(component as never, {
    attachTo: document.body,
    global: { plugins: [router] },
  })
}

describe('the TorEntityId styleguide section', () => {
  it('the navigating row mounts with a resolved link — no thrown param error (item 14)', async () => {
    // the mutant (a bare { name: "testruns" } route) throws
    // "Missing required param spaceId" during render and the section
    // renders nothing at any size
    const w = mountSection(TorEntityIdSection)
    await flushPromises()
    const link = w.find('a.row-link')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/spaces/general/projects/demo/testruns')
    // the section renders its rows (the Actions row's link id rides the
    // same resolved route)
    expect(w.find('[data-testid="sg-section-tor-entity-id"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('the TorEntityIdCard styleguide section', () => {
  it('the note is prose without em dashes (item 44)', () => {
    const w = mountSection(TorEntityIdCardSection)
    const note = w.find('.sec-note')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('One action contains the others')
    expect(note.text()).not.toContain('—')
    w.unmount()
  })
})
