/**
 * Component tests for the FilterBuilder (openspec add-ui-nav, task 1.3):
 * - the + popover flow: field → values → chip pair → ONE update:filter
 *   event carrying the RSQL (URL round-trip contract);
 * - the No-value toggle emits key=='' (empty/absent predicate);
 * - multi-select upgrades a scalar op to =in=;
 * - CASE_FIELDS is pinned to the server registry via a shared golden
 *   (fixtures/case-fields.json, exported by the Go suite — drift on
 *   either side fails its suite);
 * - type-in suggestions are debounced 200ms (the field-picker cadence);
 * - cases-context popovers never hit the testrun-driven suggest API
 *   (free-form fields answer locally — no wasted 400);
 * - the operator NSelect teleports its menu to document.body
 *   (.v-binder-follower-container > .n-base-select-menu): a mousedown on
 *   an option is 'outside' the builder root but belongs to the popover —
 *   closing on it killed the pending option click (the FilterBar
 *   regression, ported);
 * - power mode keeps the filter as raw RSQL and re-parses back to chips;
 * - saved-filter suggestions replace the whole filter in one event
 *   (the single-navigation contract).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import FilterBuilder from '@/components/FilterBuilder.vue'
import { CASE_FIELDS } from '@/lib/caseFields'
import type { Suggestion } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

function suggestResponse(items: Suggestion[]) {
  return { data: { q: '', suggestions: items } }
}

/** minimal memory router: the builder reads route.name for its cases
 *  field-context; tests run the default (testruns) context */
function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'root', component: { template: '<div />' } }],
  })
}

async function mountBuilder(filter = '') {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(FilterBuilder, {
    props: { filter },
    attachTo: document.body, // the popover guard + teleported menu live on document
    global: { plugins: [pinia, testRouter()] },
  })
  await flushPromises()
  return wrapper
}

/** open the + field picker and drill into the verdict condition popover */
async function openVerdictCondition(wrapper: Awaited<ReturnType<typeof mountBuilder>>) {
  await wrapper.find('[data-testid="filter-add"]').trigger('click')
  await flushPromises()
  // TYPE-FIRST (add-settings-ux): step 1 = groups; verdict lives in
  // Status & quality → step 2 → the field
  const group = wrapper.findAll('[data-testid="filter-type-list"] .pop-row').find((b) => b.text().includes('Status'))
  if (!group) throw new Error('status group not offered')
  await group.trigger('click')
  await flushPromises()
  const fieldBtn = wrapper.findAll('.pop-row').find((b) => b.text().includes('verdict'))
  if (!fieldBtn) throw new Error('verdict field not offered')
  await fieldBtn.trigger('click')
  await flushPromises()
}

beforeEach(() => {
  // naive-ui's scrollbar calls container.scrollTo on menu open; jsdom
  // doesn't implement it and the throw surfaces as an unhandled rejection
  Element.prototype.scrollTo = () => {}
  window.history.replaceState({}, '', '/')
  apiMock.mockReset()
  // q='' → fields; q='verdict…==' → value suggestions
  apiMock.mockImplementation((_path: string, opts?: { params?: { q?: string } }) => {
    const q = opts?.params?.q ?? ''
    if (q === '') return Promise.resolve(suggestResponse([{ kind: 'key', value: 'verdict' }]))
    if (q.startsWith('verdict'))
      return Promise.resolve(suggestResponse([
        { kind: 'value', value: 'failed', count: 3 },
        { kind: 'value', value: 'broken', count: 2 },
      ]))
    return Promise.resolve(suggestResponse([]))
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('FilterBuilder chip flows', () => {
  it('TYPE-FIRST: label kinds (from the registry) and env properties are selectable (user report: cannot select label.platform / env.*)', async () => {
    // the label-kind registry scopes to the URL's project
    window.history.replaceState({}, '', '/projects/p1/testruns')
    // registry offers platform as a facet kind; suggest offers the env.branch property
    apiMock.mockImplementation((_path: string, opts?: { params?: { q?: string } }) => {
      const q = opts?.params?.q ?? ''
      if (_path.includes('label-kinds'))
        return Promise.resolve({ data: [
          { kind: 'platform', displayName: 'Platform', useFacet: true, hidden: false, status: 'confirmed' },
          { kind: 'hidden_kind', useFacet: true, hidden: true },
          { kind: 'nofacet_kind', useFacet: false, hidden: false },
        ] })
      if (q === '')
        return Promise.resolve(suggestResponse([
          { kind: 'key', value: 'verdict' },
          { kind: 'key', value: 'env.branch', label: 'env.branch (property)' },
        ]))
      return Promise.resolve(suggestResponse([]))
    })
    const wrapper = await mountBuilder()
    await wrapper.find('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    // step 1: the groups — Labels AND Properties & env both present
    const groups = wrapper.findAll('[data-testid="filter-type-list"] .pop-row').map((r) => r.text())
    expect(groups.join(' ')).toContain('Labels')
    expect(groups.join(' ')).toContain('Properties & env')
    // step 2 (Labels): every non-hidden kind (drafts marked; useFacet no
    // longer gates — the user's platform kind is a fresh draft)
    const labelsGroup = wrapper.findAll('[data-testid="filter-type-list"] .pop-row').find((r) => r.text().includes('Labels'))!
    await labelsGroup.trigger('click')
    await flushPromises()
    const labelFields = wrapper.findAll('.pop-row').map((r) => r.text())
    expect(labelFields.join(' ')).toContain('label.platform')
    expect(labelFields.join(' ')).toContain('Platform')
    expect(labelFields.join(' ')).not.toContain('label.hidden_kind')
    expect(labelFields.join(' ')).toContain('label.nofacet_kind')
    // back → Properties & env group shows the env property
    await wrapper.find('[data-testid="filter-type-back"]').trigger('click')
    await flushPromises()
    const propsGroup = wrapper.findAll('[data-testid="filter-type-list"] .pop-row').find((r) => r.text().includes('Properties'))!
    await propsGroup.trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.pop-row').map((r) => r.text()).join(' ')).toContain('env.branch')
    // flat search still jumps straight across ALL fields (the old speedrun)
    await wrapper.find('#filter-field-search').setValue('platform')
    await new Promise((r) => setTimeout(r, 300))
    await flushPromises()
    expect(wrapper.findAll('.pop-row').map((r) => r.text()).join(' ')).toContain('label.platform')
  })

  it('+ → field → value emits ONE update:filter with the RSQL and renders the chip pair', async () => {
    const wrapper = await mountBuilder()
    await openVerdictCondition(wrapper)
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)

    const checks = wrapper.findAll('.pop-check input[type="checkbox"]')
    expect(checks.length).toBeGreaterThanOrEqual(2)
    await checks[0].setValue(true) // verdict==failed
    await flushPromises()

    const events = wrapper.emitted('update:filter')
    expect(events).toBeTruthy()
    expect(events!.at(-1)).toEqual(['verdict==failed'])
    wrapper.unmount()
    // chips render from the URL state: mount at the emitted filter
    const withChip = await mountBuilder('verdict==failed')
    // chip pair: quiet field chip + bright value chip
    expect(withChip.find('.chip.field').text()).toContain('verdict')
    expect(withChip.find('.chip.value').text()).toContain('failed')
    withChip.unmount()
  })

  it('checking a second value upgrades the condition to =in=', async () => {
    const wrapper = await mountBuilder('verdict==failed')
    // chips parsed from the URL: click the field chip to edit
    await wrapper.find('.chip.field').trigger('click')
    await flushPromises()
    const checks = wrapper.findAll('.pop-check input[type="checkbox"]')
    await checks[1].setValue(true) // + broken
    await flushPromises()
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['verdict=in=(failed,broken)'])
    wrapper.unmount()
  })

  it('the No-value toggle emits the key==\'\' predicate', async () => {
    const wrapper = await mountBuilder()
    await openVerdictCondition(wrapper)
    await wrapper.find('[data-testid="filter-no-value"]').setValue(true)
    await flushPromises()
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(["verdict==''"])
    wrapper.unmount()
    const nv = await mountBuilder("verdict==''")
    expect(nv.find('.chip.value').text()).toContain('no value')
    nv.unmount()
  })

  it('removing the last value chip drops the whole condition', async () => {
    const wrapper = await mountBuilder('verdict=in=(failed,broken)')
    expect(wrapper.findAll('.chip.value')).toHaveLength(2)
    const x = wrapper.findAll('.chip.value .chip-x')[1]
    await x.trigger('click')
    // single remaining value keeps the list form (the chip survives
    // re-parse as a list — PoC behavior)
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['verdict=in=(failed)'])
    // re-mount at the serialized state and drop the last value: the
    // condition goes with it (empty filter, not a dangling key)
    const second = await mountBuilder('verdict=in=(broken)')
    await second.findAll('.chip.value .chip-x')[0].trigger('click')
    expect(second.emitted('update:filter')?.at(-1)).toEqual([''])
    second.unmount()
    wrapper.unmount()
  })
})

describe('FilterBuilder operator menu (teleported) guard', () => {
  it('operator menu mousedown does NOT close the popover and the option commits (regression)', async () => {
    const wrapper = await mountBuilder('verdict==failed')
    await wrapper.find('.chip.field').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)

    // open the operator NSelect — the menu teleports to document.body
    await wrapper.find('.n-base-selection').trigger('click')
    await flushPromises()
    const menu = document.querySelector('.n-base-select-menu')
    expect(menu).toBeTruthy() // real naive-ui menu, outside the builder root
    expect(wrapper.find('.n-base-selection').element.contains(menu)).toBe(false)

    // THE BUG: this mousedown is outside the root (menu is on body) but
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
    // …and the committed operator lands in the serialized filter
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['verdict!=failed'])
    wrapper.unmount()
  })

  it('closes the popover on mousedown outside (the document body)', async () => {
    const wrapper = await mountBuilder()
    await openVerdictCondition(wrapper)
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(false)
    wrapper.unmount()
  })
  it('offers the static CASE field set on the cases route (the suggest API is testrun-driven)', async () => {
    // route the memory router to the cases view before mounting
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = testRouter()
    router.addRoute({ path: '/projects/:project/testcases', name: 'cases', component: { template: '<div />' } })
    await router.push('/projects/p1/testcases')
    await router.isReady()
    const wrapper = mount(FilterBuilder, {
      props: { filter: '' },
      attachTo: document.body,
      global: { plugins: [pinia, router] },
    })
    await flushPromises()
    await wrapper.find('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    // cases context is type-first too: groups → Status → the fields
    const fields0 = wrapper.findAll('.pop-row').map((r) => r.text())
    expect(fields0.join(' ')).toContain('Status')
    const statusGroup = wrapper.findAll('.pop-row').find((r) => r.text().includes('Status'))!
    await statusGroup.trigger('click')
    await flushPromises()
    const fields = wrapper.findAll('.pop-row').map((r) => r.text())
    expect(fields.join(' ')).toContain('current_status')
    expect(fields.join(' ')).not.toContain('verdict') // not a case field
    // closed vocab answers locally: no suggest round-trip for values
    const row = wrapper.findAll('.pop-row').find((r) => r.text().includes('current_status'))!
    await row.trigger('click')
    await flushPromises()
    const checks = wrapper.findAll('.pop-list .pop-check input[type="checkbox"]')
    expect(checks.length).toBe(5) // passed|failed|broken|skipped|unknown
    await checks[1].setValue(true)
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['current_status==failed'])
    wrapper.unmount()
  })

  it('cases-route FREE-FORM fields (no static values) never hit the suggest API — no wasted 400', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = testRouter()
    router.addRoute({ path: '/projects/:project/testcases', name: 'cases', component: { template: '<div />' } })
    await router.push('/projects/p1/testcases')
    await router.isReady()
    const wrapper = mount(FilterBuilder, {
      props: { filter: '' },
      attachTo: document.body,
      global: { plugins: [pinia, router] },
    })
    await flushPromises()
    apiMock.mockClear() // picker + popover must make ZERO suggest calls
    await wrapper.find('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    // type-first: runs lives in the Activity group
    const activity = wrapper.findAll('.pop-row').find((r) => r.text().includes('Activity'))!
    await activity.trigger('click')
    await flushPromises()
    const row = wrapper.findAll('.pop-row').find((r) => r.text().includes('runs'))!
    await row.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="filter-popover"]').exists()).toBe(true)
    // the popover opened without asking the (testrun-driven) endpoint:
    // q='runs==' would 400 on a case field
    expect(apiMock.mock.calls.filter((c) => String(c[0]).includes('/query/suggest'))).toHaveLength(0)
    // no closed vocabulary → no checkboxes in the list (the No-value
    // switch outside .pop-list is not a value), free-form input only
    expect(wrapper.findAll('.pop-list .pop-check input[type="checkbox"]')).toHaveLength(0)
    // typed text becomes a value: runs==12
    const vsearch = wrapper.find('[data-testid="filter-value-search"]')
    await vsearch.setValue('12')
    await vsearch.trigger('keydown.enter')
    await flushPromises()
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['runs==12'])
    wrapper.unmount()
  })
})

describe('CASE_FIELDS ↔ server registry golden pin', () => {
  it('the static case-field set equals internal/query caseFields (fixtures/case-fields.json)', () => {
    const golden = JSON.parse(
      readFileSync(`${import.meta.dirname}/fixtures/case-fields.json`, 'utf8'),
    ) as { name: string; values: string[] | null }[]
    const byName = new Map(CASE_FIELDS.map((f) => [f.value, f.values ?? null]))
    // no duplicate names (a map would silently collapse them)
    expect(byName.size).toBe(CASE_FIELDS.length)
    // exact set equality, both directions
    expect([...byName.keys()].sort()).toEqual(golden.map((g) => g.name).sort())
    // closed vocabularies match the server's (kVocab/kBool ↔ values)
    for (const g of golden) {
      expect(byName.get(g.name), `vocab for ${g.name}`).toEqual(g.values)
    }
  })
})

describe('FilterBuilder type-in suggestions debounce', () => {
  it('a keystroke burst fires ONE suggest request after 200ms; empty input hides immediately', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = await mountBuilder()
      apiMock.mockClear()
      const input = wrapper.find('[data-testid="filter-input"]')
      await input.setValue('ver')
      await input.setValue('verd') // second keystroke inside the window
      await flushPromises()
      expect(apiMock).not.toHaveBeenCalled() // still debouncing
      await vi.advanceTimersByTimeAsync(200)
      await flushPromises()
      const suggestCalls = apiMock.mock.calls.filter((c) => String(c[0]).includes('/query/suggest'))
      expect(suggestCalls).toHaveLength(1)
      expect((suggestCalls[0][1] as { params?: { q?: string } }).params?.q).toBe('verd')

      // clearing hides NOW — no timer wait, no request
      await input.setValue('')
      await flushPromises()
      expect(wrapper.findAll('.suggest-item')).toHaveLength(0)
      await vi.advanceTimersByTimeAsync(400)
      expect(apiMock.mock.calls.filter((c) => String(c[0]).includes('/query/suggest'))).toHaveLength(1)
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('FilterBuilder power mode + saved filters', () => {
  it('power mode commits raw RSQL verbatim; toggling back parses to chips', async () => {
    const wrapper = await mountBuilder('verdict==failed')
    await wrapper.find('[data-testid="filter-power"]').trigger('click')
    await flushPromises()
    const input = wrapper.find('.power-input')
    expect((input.element as HTMLInputElement).value).toBe('verdict==failed')
    await input.setValue('(verdict==failed,verdict==broken);branch==main')
    await input.trigger('keydown.enter')
    await flushPromises()
    // raw grouping rides through verbatim — the builder does not guess
    expect(wrapper.emitted('update:filter')?.at(-1)).toEqual(['(verdict==failed,verdict==broken);branch==main'])
    wrapper.unmount()
  })

  it('a saved-filter suggestion replaces the whole filter in ONE event', async () => {
    window.history.replaceState({}, '', '/projects/p1/testruns')
    apiMock.mockImplementation((path: string, opts?: { params?: { q?: string } }) => {
      if (String(path).endsWith('/filters'))
        return Promise.resolve({ data: [{ id: 'f1', projectId: 'p1', name: 'broken tonight', filter: 'verdict==broken', favorite: false, createdAt: 0, updatedAt: 0 }] })
      const q = opts?.params?.q ?? ''
      if (q === 'brok') return Promise.resolve(suggestResponse([{ kind: 'key', value: 'broken_where' }]))
      return Promise.resolve(suggestResponse([]))
    })
    const wrapper = await mountBuilder('verdict==failed')
    await wrapper.find('[data-testid="filter-input"]').setValue('brok')
    // the 200ms debounce (real timers): waitFor rides it out
    await vi.waitFor(() => {
      if (!wrapper.findAll('.suggest-item').length) throw new Error('suggestions not up yet')
    })
    const saved = wrapper.findAll('.suggest-item').find((li) => li.text().includes('broken tonight'))
    expect(saved).toBeTruthy()
    await saved!.trigger('mousedown')
    await flushPromises()
    const events = wrapper.emitted('update:filter')
    expect(events).toBeTruthy()
    expect(events!.length).toBe(1) // single navigation: no intermediate states
    expect(events![0]).toEqual(['verdict==broken'])
    wrapper.unmount()
  })
})
