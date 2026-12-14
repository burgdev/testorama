/**
 * Spaces management table (fix-space-management, the owner report
 * verbatim: "I don't see which projects are in which spaces and I
 * cannot modify it"): every space row shows its member project NAMES
 * inline, each member carries ungroup + move controls in place, and
 * the ungrouped bucket shows which projects have no space.
 *
 * WIRE HONESTY: the mocks mirror the REAL wire — the list rows carry
 * counts only (ListSpaces); members live on the detail rows
 * (GetSpace). The component owns closing that gap. A mock that
 * smuggles members into list rows would hide the exact bug this spec
 * pins (the add-spaces-era mock did, and the owner paid for it).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {}, query: {}, name: 'settings', meta: {}, fullPath: '/settings' }),
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SpacesSection = (await import('@/components/settings/SpacesSection.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

/** exact-path stub: a substring stub cannot tell the list feed from a
 *  space's detail feed (the gap this spec exists for) */
function stubApi(routes: Record<string, unknown>) {
  apiMock.mockImplementation((path: string) => {
    if (path in routes) return Promise.resolve(routes[path])
    return Promise.resolve({ data: [] })
  })
}

// the honest wire: list = counts, detail = members
const LIST = {
  data: [
    { id: 'sp1', name: 'Payments', description: '', position: 0, createdAt: 1, project_count: 2 },
    { id: 'sp2', name: 'Shop', description: '', position: 1, createdAt: 1, project_count: 1 },
  ],
}
const DETAIL_SP1 = {
  data: {
    id: 'sp1', name: 'Payments', description: '', position: 0, createdAt: 1, project_count: 2,
    members: [
      { project_id: 'pay-api', name: 'pay-api' },
      { project_id: 'pay-web', name: 'pay-web' },
    ],
    roles: [],
  },
}
const DETAIL_SP2 = {
  data: {
    id: 'sp2', name: 'Shop', description: '', position: 1, createdAt: 1, project_count: 1,
    members: [{ project_id: 'shop-svc', name: 'shop-svc' }],
    roles: [],
  },
}
const PROJECTS = {
  data: [
    { id: 'pay-api', name: 'pay-api', createdAt: 1, testruns: 3, spaceId: 'sp1' },
    { id: 'pay-web', name: 'pay-web', createdAt: 1, testruns: 1, spaceId: 'sp1' },
    { id: 'shop-svc', name: 'shop-svc', createdAt: 1, testruns: 2, spaceId: 'sp2' },
    { id: 'root-a', name: 'root-a', createdAt: 1, testruns: 1 },
    { id: 'root-b', name: 'root-b', createdAt: 1, testruns: 0 },
    // virtual projects never join the bucket (read-only view entries)
    { id: 'vp_demo', name: 'demo view', createdAt: 1, testruns: 9, kind: 'virtual' },
  ],
}
const WIRE = {
  '/api/v1/projects': PROJECTS,
  '/api/v1/admin/spaces': LIST,
  '/api/v1/admin/spaces/sp1': DETAIL_SP1,
  '/api/v1/admin/spaces/sp2': DETAIL_SP2,
}

async function mountSection() {
  const w = mount(SpacesSection, { attachTo: document.body })
  await flushPromises()
  return w
}

// ── the reactive-list wire (task 6): a STATEFUL stub — mutations
// actually move state, so the assertions prove the UI re-renders from
// the fresh feeds WITHOUT a remount. The owner, verbatim: "when I add
// a new or remove it again the list is not directly updated, I need
// to refresh the page" ──
function statefulWire() {
  const wire = {
    projects: JSON.parse(JSON.stringify(PROJECTS)).data as { id: string; name: string; spaceId?: string; kind?: string }[],
    spaces: JSON.parse(JSON.stringify(LIST)).data as { id: string; name: string; project_count: number }[],
    members: {
      sp1: JSON.parse(JSON.stringify(DETAIL_SP1.data.members ?? [])),
      sp2: JSON.parse(JSON.stringify(DETAIL_SP2.data.members ?? [])),
    } as Record<string, { project_id: string; name: string }[]>,
  }
  const detail = (id: string) => ({
    data: { id, name: wire.spaces.find((s) => s.id === id)!.name, description: '', position: 0, createdAt: 1, project_count: wire.spaces.find((s) => s.id === id)!.project_count, members: wire.members[id], roles: [] },
  })
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const m = opts?.method ?? 'GET'
    if (m === 'POST' && /\/admin\/spaces\/(sp\d)\/projects\/(.+)$/.test(path)) {
      const [, sp, pid] = path.match(/\/admin\/spaces\/(sp\d)\/projects\/(.+)$/)!
      // one-space-per-project: assigning MOVES the project (out of any
      // current space, or out of the ungrouped bucket)
      for (const k of Object.keys(wire.members)) wire.members[k] = wire.members[k].filter((x) => x.project_id !== pid)
      wire.members[sp].push({ project_id: pid, name: pid })
      wire.spaces.forEach((s) => { s.project_count = wire.members[s.id].length })
      const p = wire.projects.find((x) => x.id === pid)
      if (p) p.spaceId = sp
      return Promise.resolve({ data: {} })
    }
    if (m === 'DELETE' && /\/admin\/spaces\/(sp\d)\/projects\/(.+)$/.test(path)) {
      const [, sp, pid] = path.match(/\/admin\/spaces\/(sp\d)\/projects\/(.+)$/)!
      wire.members[sp] = wire.members[sp].filter((x) => x.project_id !== pid)
      wire.spaces.forEach((s) => { s.project_count = wire.members[s.id].length })
      const p = wire.projects.find((x) => x.id === pid)
      if (p) p.spaceId = undefined
      return Promise.resolve({})
    }
    if (path === '/api/v1/projects') return Promise.resolve({ data: JSON.parse(JSON.stringify(wire.projects)) })
    if (path === '/api/v1/admin/spaces') return Promise.resolve({ data: JSON.parse(JSON.stringify(wire.spaces)) })
    if (path === '/api/v1/admin/spaces/sp1') return Promise.resolve(detail('sp1'))
    if (path === '/api/v1/admin/spaces/sp2') return Promise.resolve(detail('sp2'))
    return Promise.resolve({ data: [] })
  })
}

function pick(sel: ReturnType<typeof selectUnder>, v: string) {
  sel.vm.$emit('update:value', v)
}

/** the NSelect mounted under one data-testid container */
function selectUnder(w: ReturnType<typeof mount>, testid: string) {
  const sel = w.findAllComponents(NSelect).find((c) => c.element.closest(`[data-testid="${testid}"]`) !== null)
  expect(sel, `the select under ${testid} must mount`).toBeTruthy()
  return sel!
}

describe('the spaces management table — membership visible', () => {
  it('shows member project NAMES inline per space (the owner report, not counts in the dark)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    const sp1 = w.find('[data-testid="space-card-sp1"]')
    expect(sp1.text()).toContain('pay-api')
    expect(sp1.text()).toContain('pay-web')
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('shop-svc')
    // the detail feeds carried them: the list rows honestly did not
    expect(apiMock.mock.calls.some((c) => c[0] === '/api/v1/admin/spaces/sp1')).toBe(true)
    w.unmount()
  })

  it('keeps the count beside the name (the aggregate stays readable)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    expect(w.find('[data-testid="space-card-sp1"]').text()).toContain('2 projects')
    w.unmount()
  })

  it('an empty space keeps its honest hint', async () => {
    stubApi({
      ...WIRE,
      '/api/v1/admin/spaces': { data: [{ id: 'sp1', name: 'Payments', description: '', position: 0, createdAt: 1, project_count: 0 }] },
      '/api/v1/admin/spaces/sp1': { data: { ...DETAIL_SP1.data, project_count: 0, members: [] } },
    })
    const w = await mountSection()
    expect(w.find('[data-testid="space-card-sp1"]').text()).toContain('No member projects')
    w.unmount()
  })
})

describe('the ungrouped bucket — which projects have no space', () => {
  it('lists the spaceless projects by name (NULL space_id = General)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    const bucket = w.find('[data-testid="ungrouped-bucket"]')
    expect(bucket.exists()).toBe(true)
    expect(bucket.text()).toContain('root-a')
    expect(bucket.text()).toContain('root-b')
    expect(bucket.text()).not.toContain('pay-api') // grouped projects never appear
    expect(bucket.text()).not.toContain('demo view') // virtual entries never join
    w.unmount()
  })

  it('assigning from the bucket posts the membership', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    const sel = selectUnder(w, 'ungrouped-assign-select-root-a')
    sel.vm.$emit('update:value', 'sp2')
    await flushPromises()
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'POST' && String(c[0]) === '/api/v1/admin/spaces/sp2/projects/root-a',
    )).toBe(true)
    w.unmount()
  })
})

describe('per-member controls — ungroup and move, in place', () => {
  it('ungrouping CONFIRMS inline first (the house strip, never window.confirm)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    await w.find('[data-testid="space-ungroup-pay-api"]').trigger('click')
    await flushPromises()
    const strip = w.find('[data-testid="space-ungroup-confirm-pay-api"]')
    expect(strip.exists()).toBe(true)
    expect(strip.text()).toContain('pay-api')
    expect(strip.text()).toContain('Payments')
    // not one wire call before the verb
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'DELETE' && String(c[0]).includes('/projects/pay-api'),
    )).toBe(false)
    await w.find('[data-testid="space-ungroup-confirm-verb-pay-api"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'DELETE' && String(c[0]) === '/api/v1/admin/spaces/sp1/projects/pay-api',
    )).toBe(true)
    w.unmount()
  })

  it('move opens the assign picker naming the CURRENT space (the one-space-per-project law)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    await w.find('[data-testid="space-move-pay-api"]').trigger('click')
    await flushPromises()
    const area = w.find('[data-testid="move-area-pay-api"]')
    expect(area.exists()).toBe(true)
    // the honest cross-space wording, verbatim shape
    expect(area.text()).toContain('out of Payments')
    const sel = selectUnder(w, 'space-move-select-pay-api')
    const opts = sel.props('options') as { value: string }[]
    expect(opts.map((o) => o.value)).toEqual(['sp2']) // the current space never offers itself
    w.unmount()
  })

  it('picking the target MOVES the project (the assign POST, cross-space)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    await w.find('[data-testid="space-move-pay-api"]').trigger('click')
    await flushPromises()
    const sel = selectUnder(w, 'space-move-select-pay-api')
    sel.vm.$emit('update:value', 'sp2')
    await flushPromises()
    expect(apiMock.mock.calls.some(
      (c) => c[1]?.method === 'POST' && String(c[0]) === '/api/v1/admin/spaces/sp2/projects/pay-api',
    )).toBe(true)
    w.unmount()
  })

  it('the per-space assign picker stays reachable (ungrouped projects only)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    const sel = selectUnder(w, 'space-assign-select-sp1')
    const opts = sel.props('options') as { value: string }[]
    expect(opts.map((o) => o.value)).toEqual(['root-a', 'root-b'])
    w.unmount()
  })
})

describe('the reactive list (owner follow-up: "when I add a new or remove it again the list is not directly updated, I need to refresh the page")', () => {
  it('assigning from the bucket moves the row into the space card, no remount', async () => {
    statefulWire()
    const w = await mountSection()
    // root-a starts in the bucket
    expect(w.find('[data-testid="ungrouped-bucket"]').text()).toContain('root-a')
    pick(selectUnder(w, 'ungrouped-assign-select-root-a'), 'sp2')
    await flushPromises()
    // THE REACTIVE ASSERTION: the same mounted wrapper now carries the
    // member row in the space card AND the bucket dropped it
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('root-a')
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('2 projects')
    expect(w.find('[data-testid="ungrouped-bucket"]').text()).not.toContain('root-a')
    w.unmount()
  })

  it('ungrouping removes the row from the card and returns it to the bucket, no remount', async () => {
    statefulWire()
    const w = await mountSection()
    await w.find('[data-testid="space-ungroup-pay-api"]').trigger('click')
    await flushPromises()
    await w.find('[data-testid="space-ungroup-confirm-verb-pay-api"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="space-card-sp1"]').text()).not.toContain('pay-api')
    expect(w.find('[data-testid="space-card-sp1"]').text()).toContain('1 project')
    expect(w.find('[data-testid="ungrouped-bucket"]').text()).toContain('pay-api')
    w.unmount()
  })

  it('moving changes BOTH cards in place, no remount', async () => {
    statefulWire()
    const w = await mountSection()
    await w.find('[data-testid="space-move-pay-api"]').trigger('click')
    await flushPromises()
    pick(selectUnder(w, 'space-move-select-pay-api'), 'sp2')
    await flushPromises()
    expect(w.find('[data-testid="space-card-sp1"]').text()).not.toContain('pay-api')
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('pay-api')
    w.unmount()
  })
})

describe('the spaces review shoulds: the load sequence + the honest detail degradation', () => {
  it('a STALE load never overwrites a newer one (the monotonic sequence guard)', async () => {
    // load#1 (onMounted) hangs on its list fetch; a mutation-triggered
    // load#2 commits the fresh feed first; THEN load#1 resolves with a
    // feed the fresh one does not carry — its commit must be dropped
    let resolveStale!: (v: unknown) => void
    let first = true
    const STALE = {
      data: [{ id: 'spX', name: 'Stale Space', description: '', position: 9, createdAt: 1, project_count: 0 }],
    }
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/projects') return Promise.resolve(PROJECTS)
      if (path === '/api/v1/admin/spaces') {
        if (first) {
          first = false
          return new Promise((r) => { resolveStale = r })
        }
        return Promise.resolve(LIST)
      }
      if (path === '/api/v1/admin/spaces/sp1') return Promise.resolve(DETAIL_SP1)
      if (path === '/api/v1/admin/spaces/sp2') return Promise.resolve(DETAIL_SP2)
      return Promise.resolve({ data: {} }) // the assign POST lands here
    })
    const w = await mountSection()
    // the mutation flow (assign from the bucket) drives load#2, which
    // resolves against the FRESH list while load#1 still hangs
    pick(selectUnder(w, 'ungrouped-assign-select-root-a'), 'sp2')
    await flushPromises()
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('shop-svc')
    // the stale feed resolves LAST: its space must never appear
    resolveStale(STALE)
    await flushPromises()
    expect(w.find('[data-testid="space-card-spX"]').exists()).toBe(false)
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('shop-svc')
    expect(w.find('[data-testid="spaces-error"]').exists()).toBe(false)
    w.unmount()
  })

  it('a failed detail fetch surfaces honestly — never the silent count-without-list', async () => {
    stubApi(WIRE)
    apiMock.mockImplementation((path: string) => {
      if (path === '/api/v1/admin/spaces/sp1') return Promise.reject(new Error('detail route gone'))
      if (path in WIRE) return Promise.resolve((WIRE as Record<string, unknown>)[path])
      return Promise.resolve({ data: [] })
    })
    const w = await mountSection()
    // the row keeps its count AND says the members did not load
    const sp1 = w.find('[data-testid="space-card-sp1"]')
    expect(sp1.text()).toContain('2 projects')
    expect(w.find('[data-testid="space-members-error-sp1"]').text()).toContain('Members did not load')
    // the lying copy (a count with "no member projects" under it) is gone
    expect(sp1.text()).not.toContain('No member projects')
    // one unreadable detail never blanks the table: the other row loaded
    expect(w.find('[data-testid="space-card-sp2"]').text()).toContain('shop-svc')
    expect(w.find('[data-testid="space-members-error-sp2"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('the autocomplete picker (owner follow-up: "maybe add a autocomplete select")', () => {
  it('every project/space picker is a typed autocomplete select (the house filterable NSelect)', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    // the assign picker (per space row): typed filtering by name
    expect(selectUnder(w, 'space-assign-select-sp1').props('filterable')).toBe(true)
    // the bucket picker: same pattern
    expect(selectUnder(w, 'ungrouped-assign-select-root-a').props('filterable')).toBe(true)
    // the move picker: same pattern
    await w.find('[data-testid="space-move-pay-api"]').trigger('click')
    await flushPromises()
    expect(selectUnder(w, 'space-move-select-pay-api').props('filterable')).toBe(true)
    w.unmount()
  })
})

describe('SpacesSection inline rename guards (fix-inline-cancels-composition-guard, P10)', () => {
  it('P10: space rename input ignores isComposing and defaultPrevented Escape on keydown AND ignores keyup Escape; real unconsumed keydown Escape cancels and marks defaultPrevented', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    await w.find('[data-testid="space-card-sp1"] [data-testid="space-rename"]').trigger('click')
    await flushPromises()
    const input = w.find('input[aria-label="Rename Payments"]')
    expect(input.exists(), 'space rename input mounts').toBe(true)
    await input.setValue('Payments-ime')
    const el = input.element as HTMLInputElement

    const readDraft = () => {
      const f = w.find('input[aria-label="Rename Payments"]')
      return f.exists() ? (f.element as HTMLInputElement).value : undefined
    }

    // 1. IME Escape on keydown: stays open, draft intact, unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    el.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing keydown Escape stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under isComposing keydown Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after isComposing keydown Escape').toBe('Payments-ime')

    // 2. Consumed Escape (defaultPrevented already true) on keydown: stays open, draft intact
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    el.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under defaultPrevented keydown Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after defaultPrevented keydown Escape').toBe('Payments-ime')

    // 3. keyup Escape (the old @keyup.esc road): ignored completely
    const keyupEv = new KeyboardEvent('keyup', { key: 'Escape', bubbles: true, cancelable: true })
    el.dispatchEvent(keyupEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under keyup Escape (no @keyup.esc handler)').toBe(true)
    expect.soft(readDraft(), 'draft intact after keyup Escape').toBe('Payments-ime')

    // 4. Guard: real unconsumed keydown Escape cancels and marks defaultPrevented
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    el.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real keydown Escape marks defaultPrevented').toBe(true)
    expect(w.find('input[aria-label="Rename Payments"]').exists(), 'real keydown Escape cancels rename').toBe(false)
    w.unmount()
  })

  it('P10 (fix-product-follow-ups-batch-3, item 4): space rename ignores isComposing, keyCode 229, defaultPrevented keydown Enter, and keyup Enter; real keydown Enter commits and marks defaultPrevented', async () => {
    stubApi(WIRE)
    const w = await mountSection()
    await w.find('[data-testid="space-card-sp1"] [data-testid="space-rename"]').trigger('click')
    await flushPromises()
    const input = w.find('input[aria-label="Rename Payments"]')
    expect(input.exists()).toBe(true)
    await input.setValue('Payments-new')
    const el = input.element as HTMLInputElement
    apiMock.mockClear()

    const puts = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PUT')

    const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
    el.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing keydown Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under isComposing Enter').toBe(true)

    const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
    Object.defineProperty(wkEv, 'keyCode', { value: 229 })
    el.dispatchEvent(wkEv)
    await flushPromises()
    expect.soft(wkEv.defaultPrevented, 'keyCode 229 keydown Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under keyCode 229 Enter').toBe(true)

    const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    el.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under consumed Enter').toBe(true)

    // Old @keyup.enter road must be ignored completely
    const keyupEv = new KeyboardEvent('keyup', { key: 'Enter', bubbles: true, cancelable: true })
    el.dispatchEvent(keyupEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Rename Payments"]').exists(), 'stays open under keyup Enter').toBe(true)
    expect.soft(puts(), 'zero PUTs under guarded/keyup Enters').toHaveLength(0)

    const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    el.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real keydown Enter marks defaultPrevented').toBe(true)
    expect(puts(), 'real keydown Enter commits once').toHaveLength(1)
    expect(w.find('input[aria-label="Rename Payments"]').exists()).toBe(false)
    w.unmount()
  })
})
