/**
 * Space landing page spec (add-spaces 6.1, delivered by add-review-hygiene
 * task 8): member filtering from the projects listing, the aggregate
 * health derivation (summed counters over the members' newest runs + the
 * per-verdict project rollup — no-runs counts as no-runs, never as
 * passing), honest empty state for unknown/empty spaces, and the
 * drill-in navigation to a member project.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const pushMock = vi.fn()
/** the mutable route the view reads (the spaceSelector pattern): the
 * per-test segment is the case under test — the id form, the slug
 * form (the server's canonical after heal), the reserved general */
const routeState = reactive({ params: { spaceId: 'sp-42' } as Record<string, string>, query: {} })
vi.mock('vue-router', async () => {
  const { defineComponent, h } = await import('vue')
  return {
    useRoute: () => routeState,
    useRouter: () => ({ push: pushMock, replace: vi.fn() }),
    // the row is the link (TorListRow with href): a RouterLink that pushes
    // its `to` on click, the way the real one navigates
    RouterLink: defineComponent({
      name: 'RouterLink',
      props: { to: { type: [Object, String], required: true } },
      setup(props, { slots }) {
        return () =>
          h('a', { class: 'rl', onClick: (e: Event) => { e.preventDefault(); pushMock(props.to) } }, slots.default?.())
      },
    }),
  }
})

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const SpaceView = (await import('@/views/SpaceView.vue')).default
import type { ListEnvelope, ProjectItem, TestRunItem } from '@/api/types'

function proj(id: string, spaceId: string, opts: Partial<ProjectItem> = {}): ProjectItem {
  return { id, name: id, createdAt: 1, testruns: opts.testruns ?? 0, ...opts, spaceId, spaceName: spaceId === 'sp-42' ? 'Platform' : 'Other' }
}

function run(id: string, verdict: string, c: { passed: number; failed: number; broken?: number; skipped?: number; unknown?: number; flaky?: number }): TestRunItem {
  return {
    id, projectId: 'x', lifecycle: 'finished', verdict: verdict as TestRunItem['verdict'], createdAt: 1000, resultSeq: 1,
    counters: {
      passed: c.passed, failed: c.failed, broken: c.broken ?? 0, skipped: c.skipped ?? 0,
      unknown: c.unknown ?? 0, total: c.passed + c.failed + (c.broken ?? 0) + (c.skipped ?? 0) + (c.unknown ?? 0), flaky: c.flaky ?? 0,
    },
  }
}

function stubProjectsApi(items: ProjectItem[], runs: Record<string, TestRunItem>) {
  apiMock.mockImplementation(async (url: string) => {
    if (url === '/api/v1/projects') return { data: items } satisfies ListEnvelope<ProjectItem>
    const m = url.match(/^\/api\/v1\/projects\/([^/]+)\/testruns$/)
    if (m) return { data: runs[m[1]] ? [runs[m[1]]] : [] } satisfies ListEnvelope<TestRunItem>
    throw new Error(`unexpected api call ${url}`)
  })
}

const { useProjectsStore } = await import('@/stores/projects')

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  pushMock.mockReset()
  routeState.params = { spaceId: 'sp-42' }
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('SpaceView (space landing page)', () => {
  it('renders only the space\'s members with the space name from the listing', async () => {
    stubProjectsApi(
      [proj('alpha', 'sp-42'), proj('beta', 'sp-42'), proj('gamma', 'sp-9'), proj('solo', '')],
      {},
    )
    const w = mount(SpaceView)
    await flushPromises()
    expect(w.find('h1').text()).toBe('Platform')
    const members = w.findAll('[data-testid="space-member"]')
    expect(members.map((m) => m.find('.tor-mono').text())).toEqual(['alpha', 'beta'])
  })

  it('an empty figure is said in words (the UI review of anatomy lane F, round 1, item 4): a space with no runs has no rate item in the header and the member reads "no runs yet", never "—"', async () => {
    stubProjectsApi([proj('alpha', 'sp-42'), proj('beta', 'sp-42')], {})
    const w = mount(SpaceView)
    await flushPromises()
    const count = w.find('[data-testid="tor-page-header-count"]').text()
    expect(count).toContain('2 projects')
    expect(count).not.toContain('Latest runs')
    expect(count).not.toContain('—')
    for (const m of w.findAll('[data-testid="space-member"]')) expect(m.text()).toContain('no runs yet')
    expect(w.text()).not.toMatch(/—\s*pass/)
  })

  it('derives aggregate health from the members\' newest runs only', async () => {
    stubProjectsApi(
      [proj('alpha', 'sp-42'), proj('beta', 'sp-42'), proj('gamma', 'sp-9')],
      {
        alpha: run('r1', 'passed', { passed: 8, failed: 2, flaky: 1 }),
        gamma: run('rX', 'failed', { passed: 0, failed: 5 }), // NOT a member: never counted
      },
    )
    const w = mount(SpaceView)
    await flushPromises()
    // beta has no runs: the aggregate is alpha's alone, beta is the
    // no-runs rollup entry (never counted as passing)
    // the count line is the header's (TorPageHeader's count + meta: D9)
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('2 projects')
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('Latest runs 80% (10 tests)')
    const roll = w.findAll('.roll').map((r) => r.text())
    expect(roll.some((t) => t.includes('passed') && t.includes('1'))).toBe(true)
    expect(roll.some((t) => t.includes('no runs') && t.includes('1'))).toBe(true)
  })

  it("the SLUG form of the space URL (the server's canonical after 301/F5) renders the members", async () => {
    // fix-space-slug P1: the server heals /spaces/{id} to /spaces/{slug};
    // the landing must resolve the slug segment to the space id through
    // the listing (slug derives from spaceName, orgs.Slugify) — not
    // compare the raw segment to ids (the empty state was the bug)
    routeState.params = { spaceId: 'platform' } // Slugify('Platform')
    stubProjectsApi(
      [proj('alpha', 'sp-42'), proj('beta', 'sp-42'), proj('gamma', 'sp-9'), proj('solo', '')],
      {},
    )
    const w = mount(SpaceView)
    await flushPromises()
    expect(w.find('h1').text()).toBe('Platform')
    expect(w.findAll('[data-testid="space-member"]').map((m) => m.find('.tor-mono').text())).toEqual(['alpha', 'beta'])
  })

  it('the reserved general segment renders the ungrouped projects, labeled General', async () => {
    routeState.params = { spaceId: 'general' }
    stubProjectsApi([proj('alpha', 'sp-42'), proj('solo', ''), proj('solo2', '')], {})
    const w = mount(SpaceView)
    await flushPromises()
    expect(w.find('h1').text()).toBe('General')
    expect(w.findAll('[data-testid="space-member"]').map((m) => m.find('.tor-mono').text())).toEqual(['solo', 'solo2'])
  })

  it('empty/unknown space: the honest empty state, no error', async () => {
    stubProjectsApi([proj('gamma', 'sp-9')], {})
    const w = mount(SpaceView)
    await flushPromises()
    expect(w.find('[data-testid="space-members"]').exists()).toBe(false)
    expect(w.text()).toContain('No projects in this space')
  })

  it('a member row navigates to that project\'s test runs', async () => {
    stubProjectsApi([proj('alpha', 'sp-42', { testruns: 3 })], {})
    const w = mount(SpaceView)
    await flushPromises()
    // the row is the link: a click on it navigates through the row's own route
    await w.find('[data-testid="space-member"] a').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'testruns', params: { spaceId: 'sp-42', project: 'alpha' } })
  })

  it('the back affordance returns to the projects overview', async () => {
    stubProjectsApi([proj('alpha', 'sp-42')], {})
    const w = mount(SpaceView)
    await flushPromises()
    await w.find('[data-testid="space-back"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'dashboard' })
  })
})

// --- the error state's copy by failure kind (fix-alpha3-key-and-error-contract, P9) ---
// The space landing wore the same literal hint as the projects list; the
// copy is derived from the thrown value now (`useProjectsStore.errorCopy`
// through `loadFailureCopy`). The api module is this spec's stub, so the
// thrown values are duck-typed ({ status, code, message, guidance }).
import TorErrorState from '@/components/ui/TorErrorState.vue'

const REACHABILITY_HINT = 'Check the server is reachable and your API key is valid (Settings).'
const SENTENCE = 'internal error; quote correlation id 4895250ed57b when reporting this'

function apiError(status: number, code: string, message: string, guidance?: string): Error {
  return Object.assign(new Error(message), { status, code, guidance })
}

describe('SpaceView: the error state\'s copy by failure kind', () => {
  it('P9: a 500 on the listing reads "server error (500)" with the correlation id whole and the quote hint, and no API key hint', async () => {
    apiMock.mockImplementation(async (url: string) => {
      if (url === '/api/v1/projects') throw apiError(500, 'internal', SENTENCE)
      throw new Error(`unexpected api call ${url}`)
    })
    const w = mount(SpaceView)
    await flushPromises()
    const state = w.findComponent(TorErrorState)
    expect(state.exists(), 'the error state').toBe(true)
    expect(state.props('message')).toBe('Projects unavailable: server error (500)')
    expect(state.props('correlationId')).toBe('4895250ed57b')
    expect(state.props('guidance')).toBe('Quote the correlation id when reporting this.')
    const alert = w.get('[role="alert"]')
    expect(alert.text()).not.toContain('API key')
    expect(alert.get('code.state-id').text()).toBe('4895250ed57b')
  })

  it('P9: a 403 and a network failure keep the reachability hint; no id line', async () => {
    for (const err of [apiError(403, 'forbidden', 'missing scope read:*'), apiError(0, 'network', 'Testorama is unreachable')]) {
      apiMock.mockImplementation(async (url: string) => {
        if (url === '/api/v1/projects') throw err
        throw new Error(`unexpected api call ${url}`)
      })
      const w = mount(SpaceView)
      await flushPromises()
      const state = w.findComponent(TorErrorState)
      expect(state.exists(), `${err.message}: the error state`).toBe(true)
      expect(state.props('guidance'), err.message).toBe(REACHABILITY_HINT)
      expect(state.props('correlationId'), err.message).toBeUndefined()
      expect(w.find('code.state-id').exists()).toBe(false)
      w.unmount()
    }
  })
})

// ── openspec fix-false-facts R10 and R11 on the space's page ───────────────

describe('the space says only what it can sum whole (fix-false-facts)', () => {
  const head = (w: ReturnType<typeof mount>) => w.find('[data-testid="tor-page-header-count"]').text()
  const member = (w: ReturnType<typeof mount>, id: string) =>
    w.findAll('[data-testid="space-member"]').find((m) => m.find('.tor-mono').text() === id)!
  const noRunsRolled = (w: ReturnType<typeof mount>) =>
    w.findAll('.roll').find((r) => r.text().includes('no runs'))!.find('.roll-n').text()
  const rolled = (w: ReturnType<typeof mount>) => w.findAll('.roll-n').reduce((n, r) => n + Number(r.text()), 0)

  async function mountSpace(items: ProjectItem[], runs: Record<string, TestRunItem>, opts: { held?: string; failed?: string } = {}) {
    stubProjectsApi(items, runs)
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((url: string, o?: unknown) => {
      if (opts.held && url === `/api/v1/projects/${opts.held}/testruns`) return new Promise(() => {})
      if (opts.failed && url === `/api/v1/projects/${opts.failed}/testruns`) return Promise.reject(new Error('down'))
      return healthy(url, o)
    })
    const w = mount(SpaceView)
    await flushPromises()
    return w
  }

  it('the line sums the members’ latest runs and says so; each row names its own', async () => {
    const w = await mountSpace(
      [proj('alpha', 'sp-42', { testruns: 18 }), proj('beta', 'sp-42', { testruns: 2 })],
      { alpha: run('r1', 'passed', { passed: 4, failed: 0 }), beta: run('r2', 'failed', { passed: 4, failed: 2 }) },
    )
    expect(head(w)).toContain('Latest runs 80% (10 tests)')
    expect(member(w, 'alpha').text()).toContain('Latest run 100% (4 tests)')
    expect(member(w, 'alpha').text()).not.toContain('% pass')
  })

  it('a few failures in a thousand read 99 on the line and the row, never 100 (openspec fix-pass-rate-rounding)', async () => {
    const w = await mountSpace(
      [proj('alpha', 'sp-42', { testruns: 1 }), proj('beta', 'sp-42', { testruns: 1 })],
      { alpha: run('r1', 'failed', { passed: 996, failed: 4 }), beta: run('r2', 'passed', { passed: 1000, failed: 0 }) },
    )
    // summed: 1,996 of 2,000
    expect(head(w)).toContain('Latest runs 99% (2,000 tests)')
    expect(member(w, 'alpha').text()).toContain('Latest run 99% (1,000 tests)')
    expect(member(w, 'beta').text()).toContain('Latest run 100% (1,000 tests)')
  })

  it.each([['held'], ['failed']] as const)('a member’s latest run %s: no rate on the line, nothing said of it, in no roll-up row', async (how) => {
    const w = await mountSpace(
      [proj('alpha', 'sp-42', { testruns: 18 }), proj('beta', 'sp-42', { testruns: 19 })],
      { alpha: run('r1', 'passed', { passed: 4, failed: 0 }) },
      { [how]: 'beta' },
    )
    expect(head(w)).not.toContain('%')
    expect(head(w)).not.toContain('test case')
    const beta = member(w, 'beta').text()
    expect(beta).toContain('19 test runs')
    expect(beta).not.toContain('no runs')
    expect(beta).not.toContain('unknown')
    expect(beta).not.toContain('Latest run')
    expect(noRunsRolled(w)).toBe('0')
    expect(rolled(w)).toBe(1)
    // no sum over the members can stand (openspec fix-loading-states, R1)
    expect(w.find('.counters').exists()).toBe(false)
  })

  it('runs all hidden: counted in no roll-up row, and the line sums the rest', async () => {
    const w = await mountSpace(
      [proj('alpha', 'sp-42', { testruns: 18 }), proj('beta', 'sp-42', { testruns: 3 })],
      { alpha: run('r1', 'passed', { passed: 4, failed: 0 }) },
    )
    expect(head(w)).toContain('Latest runs 100% (4 tests)')
    expect(member(w, 'beta').text()).toContain('3 test runs')
    expect(member(w, 'beta').text()).not.toContain('no runs')
    expect(noRunsRolled(w)).toBe('0')
    expect(rolled(w)).toBe(1)
  })

  it('a virtual member with runs: its sentence, and never "0 test runs" or "no runs"', async () => {
    const w = await mountSpace(
      [proj('view', 'sp-42', { kind: 'virtual' })],
      { view: run('r1', 'failed', { passed: 9, failed: 1 }) },
    )
    const row = member(w, 'view').text()
    expect(row).toContain('Latest run 90% (10 tests)')
    expect(row).not.toContain('0 test runs')
    expect(row).not.toContain('no runs')
    expect(noRunsRolled(w)).toBe('0')
  })

  it('a member without runs reads "no runs yet" and counts in the "no runs" row', async () => {
    const w = await mountSpace([proj('alpha', 'sp-42'), proj('view', 'sp-42', { kind: 'virtual' })], {})
    for (const id of ['alpha', 'view']) {
      expect(member(w, id).text()).toContain('no runs yet')
      expect(member(w, id).text()).not.toContain('%')
    }
    expect(noRunsRolled(w)).toBe('2')
  })
})

// ── openspec fix-loading-states R1 and R2 on the space's page ──────────────

describe('the space says nothing before it is read (fix-loading-states)', () => {
  const held = (w: ReturnType<typeof mount>) => w.find('[data-testid="tor-page-header-counting"]')

  it('a retry of a failed first read claims no empty space, and reads the members when it answers', async () => {
    let reads = 0
    let answer!: (v: ListEnvelope<ProjectItem>) => void
    apiMock.mockImplementation((url: string) => {
      if (url === '/api/v1/projects') {
        if (reads++ === 0) return Promise.reject(new Error('down'))
        return new Promise((r) => (answer = r))
      }
      return Promise.resolve({ data: [run('r1', 'passed', { passed: 4, failed: 0 })] })
    })
    const w = mount(SpaceView)
    await flushPromises()
    // failed: the count line's place stays, empty
    expect(held(w).exists()).toBe(true)
    expect(held(w).find('.tor-shimmer').exists()).toBe(false)

    await w.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(w.text()).not.toContain('No projects')
    expect(w.find('.tor-skeleton').attributes('data-shape')).toBe('rows')
    expect(held(w).find('.tor-shimmer').exists()).toBe(true)

    answer({ data: [proj('alpha', 'sp-42', { testruns: 1 })] })
    await flushPromises()
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('Latest runs 100% (4 tests)')
    expect(w.find('.counters').exists()).toBe(true)
  })

  it('another space under the same view: its members are read', async () => {
    stubProjectsApi(
      [proj('alpha', 'sp-42'), proj('gamma', 'sp-9')],
      { alpha: run('r1', 'passed', { passed: 4, failed: 0 }), gamma: run('r2', 'failed', { passed: 0, failed: 5 }) },
    )
    const w = mount(SpaceView)
    await flushPromises()
    routeState.params = { spaceId: 'sp-9' }
    await flushPromises()
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toContain('Latest runs 0% (5 tests)')
    expect(w.find('.counters').exists()).toBe(true)
  })

  it('a cached listing: a retry after the line failed reads the unread members too', async () => {
    let down = true
    apiMock.mockImplementation((url: string) => {
      if (down) return Promise.reject(new Error('down'))
      if (url === '/api/v1/projects') return Promise.resolve({ data: [proj('alpha', 'sp-42', { testruns: 1 })] })
      return Promise.resolve({ data: [run('r1', 'passed', { passed: 4, failed: 0 })] })
    })
    const store = useProjectsStore()
    store.items = [proj('alpha', 'sp-42', { testruns: 1 })]
    store.loaded = true
    const w = mount(SpaceView)
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(true)

    down = false
    await w.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="space-member"]').exists()).toBe(true)
    expect(w.find('[data-testid="tor-page-header-count"]').text(), 'the members were read again').toContain('Latest runs 100% (4 tests)')
    expect(w.find('.counters').exists()).toBe(true)
  })
})
