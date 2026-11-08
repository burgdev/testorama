/**
 * MilestoneCombobox spec (add-analytics-foundations §4 item 3): the
 * combobox semantics on the run detail —
 *
 *   lazy       ZERO milestone fetches until the dropdown opens (the
 *              report page fires no extra request on mount)
 *   pick       POSTs the manual assignment (manual always wins)
 *   create     creates + assigns in one flow; a create that lands but
 *              fails to assign leaves the created milestone PICKABLE
 *              (cache updated) — retry never re-creates (409)
 *   clear      assigns '' — the server re-derives from the rules
 *   source     the badge shows manual | source; ABSENT milestone block
 *              (server detail without the field) renders the NEUTRAL
 *              "Milestone" placeholder — never "Unassigned" (the run
 *              may have a milestone we cannot see); explicit null is
 *              the only Unassigned
 *   409        an archived/iteration target keeps the dropdown open and
 *              shows the server's guidance
 *   degraded   a 404 (routes not mounted) states that plainly
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

const MilestoneCombobox = (await import('@/components/milestones/MilestoneCombobox.vue')).default
import type { MilestoneItem } from '@/api/types'

const mst = (over: Partial<MilestoneItem> = {}): MilestoneItem => ({
  id: 'mst_open',
  projectId: 'demo',
  name: '1.4.0',
  kind: 'milestone',
  status: 'open',
  origin: 'manual',
  createdAt: 1,
  updatedAt: 1,
  runCount: 0,
  aliasCount: 0,
  openDefects: 0,
  verdict: '',
  verdictAt: 0,
  caseTotal: 0,
  caseFailed: 0,
  caseBroken: 0,
  caseKnown: 0,
  caseUnknown: 0,
  casePassed: 0,
  ...over,
})

function stubList(extra: MilestoneItem[] = []) {
  apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
    if (String(url).endsWith('/milestones') && (!opts?.method || opts.method === 'GET')) {
      return {
        data: [
          mst(),
          mst({ id: 'mst_arch', name: '1.0.0', status: 'archived' }),
          mst({ id: 'mst_iter', name: 'Sprint 12', kind: 'iteration' }),
          ...extra,
        ],
      }
    }
    return {}
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  Element.prototype.scrollIntoView = () => {}
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function openBox(w: ReturnType<typeof mount>) {
  await w.find('[data-testid="milestone-trigger"]').trigger('click')
  await flushPromises()
}

describe('MilestoneCombobox', () => {
  it('fires ZERO milestone fetches on mount (lazy: the report page stays quiet)', async () => {
    stubList()
    mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await flushPromises()
    expect(apiMock).not.toHaveBeenCalled()
  })

  it('shows the current name + source badge; the neutral unknown vs the explicit null', () => {
    const manual = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'manual' } },
    })
    expect(manual.find('[data-testid="milestone-trigger"]').text()).toContain('1.4.0')
    expect(manual.find('.mst-src').text()).toBe('manual')
    const derived = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'source' } },
    })
    expect(derived.find('.mst-src').text()).toBe('source')

    // ABSENT block (undefined: the server detail does not carry the
    // field) = UNKNOWN — never "Unassigned": a run that HAS a milestone
    // must not look unassignable-and-reassignable
    const bare = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' } })
    expect(bare.find('[data-testid="milestone-trigger"]').text()).toContain('Milestone')
    expect(bare.find('[data-testid="milestone-trigger"]').text()).not.toContain('Unassigned')
    expect(bare.find('.mst-src').exists()).toBe(false)

    // explicit null = known unassigned
    const none = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: null } })
    expect(none.find('[data-testid="milestone-trigger"]').text()).toContain('Unassigned')
    expect(none.find('.mst-src').exists()).toBe(false)
  })

  it('lists only assignable milestones (no iterations, no archived)', async () => {
    stubList()
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const opts = w.findAll('[data-testid="mst-opt-milestone"]')
    expect(opts).toHaveLength(1)
    expect(opts[0]!.text()).toContain('1.4.0')
  })

  it('picks a milestone: POSTs the manual assignment and emits', async () => {
    stubList()
    const posts: { url: string; body: Record<string, unknown> }[] = []
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && (!opts?.method || opts.method === 'GET')) {
        return { data: [mst()] }
      }
      if (opts?.method === 'POST') {
        posts.push({ url, body: (opts?.body ?? {}) as Record<string, unknown> })
        return {}
      }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await w.find('[data-testid="mst-opt-milestone"]').trigger('click')
    await flushPromises()
    expect(posts).toHaveLength(1)
    expect(posts[0]!.url).toContain('/testruns/l1/milestone')
    expect(posts[0]!.body).toEqual({ milestoneId: 'mst_open' })
    expect(w.emitted('assigned')).toEqual([['mst_open']])
    expect(w.find('[data-testid="milestone-pop"]').exists()).toBe(false)
  })

  it('creates a new milestone and assigns it (one flow)', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && opts?.method === 'POST') {
        return { data: mst({ id: 'mst_new', name: (opts?.body as { name: string }).name }) }
      }
      if (String(url).endsWith('/milestones')) return { data: [] }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await w.find('[data-testid="milestone-search"]').setValue('1.6.0')
    await flushPromises()
    const create = w.find('[data-testid="mst-opt-create"]')
    expect(create.text()).toContain('1.6.0')
    await create.trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find((c) => (c[1] as { method?: string })?.method === 'POST')
    expect(String(post?.[0])).toContain('/milestones')
    expect(w.emitted('assigned')).toEqual([['mst_new']])
  })

  it('keeps a created-but-unassigned milestone pickable: the retry assigns, it never re-creates (no duplicate 409)', async () => {
    let created = 0
    let assignAttempts = 0
    let assignFails = true
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && opts?.method === 'POST' && !String(url).includes('/testruns/')) {
        created++
        return { data: mst({ id: 'mst_new', name: '1.6.0' }) }
      }
      if (String(url).includes('/testruns/l1/milestone')) {
        assignAttempts++
        if (assignFails) {
          throw Object.assign(new Error('write conflict, retry'), { status: 409, guidance: 'the assignment did not land; pick the milestone again' })
        }
        return {}
      }
      if (String(url).endsWith('/milestones')) return { data: [] } // the list cache starts EMPTY
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await w.find('[data-testid="milestone-search"]').setValue('1.6.0')
    await flushPromises()
    await w.find('[data-testid="mst-opt-create"]').trigger('click')
    await flushPromises()
    // create landed, assign failed: dropdown open, guidance visible
    expect(created).toBe(1)
    expect(w.find('[data-testid="milestone-pop"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-action-error"]').text()).toContain('pick the milestone again')
    // the created milestone is now cached and pickable under its name
    await w.find('[data-testid="milestone-search"]').setValue('1.6.0')
    await flushPromises()
    expect(w.find('[data-testid="mst-opt-create"]').exists()).toBe(false)
    const opt = w.find('[data-testid="mst-opt-milestone"]')
    expect(opt.text()).toContain('1.6.0')
    // the retry ASSIGNS the created id — no second create POST
    assignFails = false
    await opt.trigger('click')
    await flushPromises()
    expect(created).toBe(1)
    expect(assignAttempts).toBe(2)
    expect(w.emitted('assigned')).toEqual([['mst_new']])
  })

  it('clears: assigns "" (the server re-derives) and emits the empty id', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') return {}
      return {}
    })
    const w = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'manual' } },
      attachTo: document.body,
    })
    await openBox(w)
    await w.find('[data-testid="mst-opt-clear"]').trigger('click')
    await flushPromises()
    const assign = apiMock.mock.calls.find((c) => String(c[0]).includes('/testruns/l1/milestone'))
    expect(assign?.[1]?.body).toEqual({ milestoneId: '' })
    expect(w.emitted('assigned')).toEqual([['']])
  })

  it('keeps the dropdown open with the guidance on a 409 (archived target)', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') {
        throw Object.assign(new Error('milestone mst_open is archived'), {
          status: 409,
          guidance: 'archived milestones take no new assignments; merge runs into an open/released milestone instead',
        })
      }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await w.find('[data-testid="mst-opt-milestone"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="milestone-pop"]').exists()).toBe(true)
    expect(w.find('[data-testid="milestone-action-error"]').text()).toContain('merge runs into')
    expect(w.emitted('assigned')).toBeUndefined()
  })

  it('states the unmounted-API case plainly on a 404 (degraded, never a dead spinner)', async () => {
    apiMock.mockRejectedValue(Object.assign(new Error('not found'), { status: 404 }))
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(w.find('[data-testid="milestone-load-error"]').text()).toContain('not mounted')
  })

  it('navigates by keyboard and commits on Enter', async () => {
    stubList()
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') return {}
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const search = w.find('[data-testid="milestone-search"]')
    await search.trigger('keydown', { key: 'ArrowDown' })
    await search.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(w.emitted('assigned')).toEqual([['mst_open']])
  })
})
