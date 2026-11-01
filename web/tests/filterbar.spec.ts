/**
 * Component tests for the + Filter popover's outside-click guard.
 *
 * The regression (review): naive-ui's NSelect teleports its option menu to
 * document.body (.v-binder-follower-container > .n-base-select-menu), so a
 * mousedown on an operator option was 'outside' the popover root and the
 * popover closed before the option's click could commit — changing = to ≠
 * silently failed. The guard must treat those mousedowns as inside.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import FilterBar from '@/components/FilterBar.vue'
import type FilterBarType from '@/components/FilterBar.vue'
import type { Suggestion } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

function suggestResponse(items: Suggestion[]) {
  return { data: { q: '', suggestions: items } }
}

async function mountFilterBar() {
  const wrapper = mount(FilterBar, {
    props: { filter: '' },
    attachTo: document.body, // the popover guard + teleported menu live on document
  })
  await flushPromises()
  return wrapper as typeof wrapper & { vm: InstanceType<typeof FilterBarType> }
}

/** open the popover and drill into the compose step (field chosen) */
async function openCompose(wrapper: Awaited<ReturnType<typeof mountFilterBar>>) {
  await wrapper.find('[data-testid="filter-add"]').trigger('click')
  await flushPromises()
  const fieldBtn = wrapper.findAll('.pop-field').find((b) => b.text().includes('verdict'))
  if (!fieldBtn) throw new Error('verdict field not offered')
  await fieldBtn.trigger('click')
  await flushPromises()
}

beforeEach(() => {
  // naive-ui's scrollbar calls container.scrollTo on menu open; jsdom
  // doesn't implement it and the throw surfaces as an unhandled rejection
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  // q='' → fields; q='verdict==' → value suggestions
  apiMock.mockImplementation((_path: string, opts?: { params?: { q?: string } }) => {
    const q = opts?.params?.q ?? ''
    if (q === '') return Promise.resolve(suggestResponse([{ kind: 'key', value: 'verdict' }]))
    if (q.startsWith('verdict=='))
      return Promise.resolve(suggestResponse([{ kind: 'value', value: 'failed' }]))
    return Promise.resolve(suggestResponse([]))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('FilterBar + Filter popover outside-click guard', () => {
  it('keeps the popover open for mousedown inside the popover root', async () => {
    const wrapper = await mountFilterBar()
    await openCompose(wrapper)
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)

    // mousedown on the popover's own value input: inside popRoot → stays open
    wrapper.find('#filter-popover-value').element.dispatchEvent(new MouseEvent('mousedown'))
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('closes the popover on mousedown outside (the document body)', async () => {
    const wrapper = await mountFilterBar()
    await openCompose(wrapper)

    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('operator menu mousedown does NOT close the popover and the option commits (regression)', async () => {
    const wrapper = await mountFilterBar()
    await openCompose(wrapper)

    // open the operator NSelect — the menu teleports to document.body
    await wrapper.find('.n-base-selection').trigger('click')
    await flushPromises()
    const menu = document.querySelector('.n-base-select-menu')
    expect(menu).toBeTruthy() // real naive-ui menu, outside popRoot
    expect(wrapper.find('.n-base-selection').element.contains(menu)).toBe(false)

    // THE BUG: this mousedown is outside popRoot (menu is on body) but
    // belongs to the popover — it must not close it
    menu!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)

    // and the option click commits: pick ≠ …
    const options = Array.from(menu!.querySelectorAll<HTMLElement>('.n-base-select-option'))
    const neq = options.find((o) => (o.textContent ?? '').includes('≠'))
    expect(neq).toBeTruthy()
    neq!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    neq!.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }))
    neq!.click()
    await flushPromises()
    // …the popover survives the full interaction…
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)
    // …and the committed operator shows up in the composed filter
    await wrapper.find('#filter-popover-value').setValue('failed')
    await wrapper.find('.pop-add').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['verdict!=failed'])
    wrapper.unmount()
  })
})
