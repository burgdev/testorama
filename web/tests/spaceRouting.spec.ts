/**
 * spaceRouting spec (add-spaces-first-class — the owner ruling:
 * "spaces should be fixed in the url and each projects needs to belong
 * to a space"): the SPA's space-scoped URL law, pinned end to end.
 *
 *   A. THE ROUTE TABLE: every project-scoped named route resolves under
 *      /spaces/{space}/projects/{project}/… — the segment is ALWAYS in
 *      the URL (the default space's reserved "general" segment
 *      included), and the space-scoped paths resolve DIRECTLY (the
 *      c21ece6 strip-redirect record is gone: /spaces/s/projects/p
 *      answers project-home, never a redirect away from the space).
 *   B. THE REVERSED REDIRECT: flat project paths (/projects/p/…)
 *      redirect TO their space-scoped form (ProjectSpaceRedirect
 *      resolves the project's OWN space from the visibility-scoped
 *      listing; unknown projects degrade to general — the server's URL
 *      grammar heals a wrong segment). The rest, query and hash ride
 *      along verbatim (the tab and selection survive). The redirect
 *      answers EVERY navigation that lands on the flat URL while an
 *      earlier one is still resolving — a same-document hash navigation
 *      right after the first load included (fix-report-deeplink-
 *      selection-race, design §4 P1): the race's pin, two halves. On the
 *      same sequence, the page-view pin (fix-page-view-on-cancelled-
 *      navigation, P1): the cured deep-link sent `testrun-report` TWICE —
 *      the cancelled redirect's target and its landing — and the sequence's
 *      views, in order, are compared whole (one for the report); its two
 *      mutants: the failure check removed reads it twice, inverted reads the
 *      cancelled redirect's alone.
 *   C. spaceSegmentOf: the URL segment law (space id, general for
 *      ungrouped/unknown).
 *   D. THE SELECTOR (App shell): above Dashboards, only when the
 *      listing spans more than one space; switching navigates to the
 *      new space's landing page.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent } from 'vue'
import type { Router } from 'vue-router'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const { routes } = await import('@/router/routes')
const { GENERAL_SPACE, resolveSpaceScope, spaceSegmentOf, spaceSlugOf } = await import('@/lib/spaceNav')
const ProjectSpaceRedirect = (await import('@/views/ProjectSpaceRedirect.vue')).default

/** a projects listing row (spaceId '' = ungrouped; spaceSlug = the
 *  server's own slug when the row carries it) */
function proj(id: string, spaceId = '', spaceName = '', spaceSlug = ''): Record<string, string | number> {
  return { id, name: id, createdAt: 1, testruns: 0, spaceId, spaceName, spaceSlug }
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  sessionStorage.clear()
  apiMock.mockReset()
})
afterEach(() => {
  document.body.innerHTML = ''
})

// ── A. the route table law ────────────────────────────────────────────────────

describe('the route table: spaces in every project URL', () => {
  const CASES: Array<[name: string, params: Record<string, string>]> = [
    ['project-home', { spaceId: 'sp1', project: 'demo' }],
    ['dashboards', { spaceId: 'sp1', project: 'demo' }],
    ['dashboards-manage', { spaceId: 'sp1', project: 'demo' }],
    ['board', { spaceId: 'sp1', project: 'demo', dashboardId: 'b1' }],
    ['board-edit', { spaceId: 'sp1', project: 'demo', dashboardId: 'b1' }],
    ['board-widget', { spaceId: 'sp1', project: 'demo', dashboardId: 'b1', wid: 'w1' }],
    ['cases', { spaceId: 'sp1', project: 'demo' }],
    ['case-detail', { spaceId: 'sp1', project: 'demo', caseId: 'c1' }],
    ['case-metrics', { spaceId: 'sp1', project: 'demo', caseId: 'c1' }],
    ['testruns', { spaceId: 'sp1', project: 'demo' }],
    ['testrun-report', { spaceId: 'sp1', project: 'demo', testrunId: 'r1' }],
    ['testrun-compare', { spaceId: 'sp1', project: 'demo', testrunId: 'r1' }],
    ['report-external', { spaceId: 'sp1', project: 'demo', testrunId: 'r1', resultId: 'x1' }],
    ['compare-mode', { spaceId: 'sp1', project: 'demo', mode: 'history' }],
    ['compare-results', { spaceId: 'sp1', project: 'demo' }],
    ['defects', { spaceId: 'sp1', project: 'demo' }],
    ['defect-detail', { spaceId: 'sp1', project: 'demo', defectId: 'd1' }],
    ['milestones', { spaceId: 'sp1', project: 'demo' }],
  ]

  it('every project-scoped named route resolves under /spaces/{space}/projects/{project}/…', async () => {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    for (const [name, params] of CASES) {
      const target = router.resolve({ name, params })
      expect(target.href, name).toMatch(/^\/spaces\/sp1\/projects\/demo(\/|$)/)
      expect(target.name, name).not.toBe('not-found')
    }
  })

  it('the reserved general segment routes the same table (the default space is in the URL)', async () => {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/')
    await router.isReady()
    const target = router.resolve({ name: 'testruns', params: { spaceId: GENERAL_SPACE, project: 'demo' } })
    expect(target.href).toBe(`/spaces/general/projects/demo/testruns`)
  })

  it('a space-scoped project URL resolves DIRECTLY (the c21ece6 strip-redirect is gone)', async () => {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/spaces/sp1/projects/demo')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('project-home')
    expect(router.currentRoute.value.params).toMatchObject({ spaceId: 'sp1', project: 'demo' })
  })

  it('the bare /projects overview stays flat (no space scope to carry)', async () => {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/projects')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('dashboard')
  })
})

// ── B. the REVERSED redirect (flat → space-scoped) ────────────────────────────

describe('the reversed redirect: /projects/{p}/… redirects TO the space-scoped URL', () => {
  /** the mount's shell: the router-view alone (the resolver chain's views render into it) */
  const shell = defineComponent({ template: '<router-view />' })

  async function boot(at: string, rows: Record<string, string | number>[]) {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    apiMock.mockImplementation(async (p: string) => {
      if (p === '/api/v1/projects') return { data: rows }
      return { data: [] }
    })
    // WARM the lazy route components up front (the dashboardShellRoutes
    // law): the resolver chain lands on REAL views whose dynamic
    // imports (the report's echarts/preact graph) are real module
    // loads — a flush-only boot asserts before they settle. The
    // project-home resolver replaces onto the dashboards shell (M5,
    // add-dashboard-refactoring §2.1; design.md "Landing and
    // project-home redirect onto the default board"), so that shell
    // is warmed too: left cold, the replace is still in flight at the
    // assertion and the test reads the mid-navigation path by timing
    await Promise.all([
      import('@/views/ProjectSpaceRedirect.vue'),
      import('@/views/ProjectHomeRedirect.vue'),
      import('@/views/DashboardsShell.vue'),
      import('@/views/DashboardsLanding.vue'),
      import('@/views/TestRunsView.vue'),
      import('@/views/TestRunReportView.vue'),
    ])
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(at)
    await router.isReady()
    const w = mount(shell, { global: { plugins: [pinia, router] }, attachTo: document.body })
    // settle the resolver's async chain: mount → load() → replace →
    // the target view (the 40ms window reaches the macrotask hops
    // flushPromises cannot — the dashboardShellRoutes settle)
    await flushPromises()
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 40))
    await flushPromises()
    return { router, w }
  }

  it("lands on the project's OWN space with path, query and hash preserved", async () => {
    const { router, w } = await boot('/projects/demo/testruns/r1/report?show=hidden#rb', [
      proj('other', 'sp9', 'Elsewhere'),
      proj('demo', 'sp1', 'Platform'),
    ])
    expect(router.currentRoute.value.name).toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe('/spaces/sp1/projects/demo/testruns/r1/report')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    expect(router.currentRoute.value.hash).toBe('#rb')
    w.unmount()
  })

  it('an ungrouped project lands on the reserved general segment', async () => {
    const { router, w } = await boot('/projects/demo/testruns', [proj('demo', '', '')])
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/demo/testruns')
    w.unmount()
  })

  it('an unknown project degrades to general (the server grammar heals or misses honestly)', async () => {
    const { router, w } = await boot('/projects/ghost/testruns', [proj('demo', 'sp1', 'Platform')])
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(router.currentRoute.value.path).toBe('/spaces/general/projects/ghost/testruns')
    w.unmount()
  })

  it('the bare project landing redirects through to the dashboards shell path', async () => {
    const { router, w } = await boot('/projects/demo', [proj('demo', 'sp1', 'Platform')])
    // project-home is a resolver: it replaces onto the dashboards shell
    // INSIDE the same space-scoped URL (the space segment is the law;
    // the path's move onto /dashboards is the letter's, design.md)
    expect(router.currentRoute.value.path).toBe('/spaces/sp1/projects/demo/dashboards')
    expect(router.currentRoute.value.name).toBe('dashboards')
    w.unmount()
  })

  // THE RACE's PIN (openspec fix-report-deeplink-selection-race, design §4
  // P1): the redirect is ASYNCHRONOUS (vue-router awaits the entering
  // record's lazy component), and a navigation that lands on the flat URL
  // while it is still resolving supersedes it (NAVIGATION_CANCELLED). Fired
  // once per mount, the resolver stayed spent on "Opening…" with the hash in
  // the route and the report never mounted (M1, that change's own tip).
  // The mechanics: the real route table, a memory history, the listing
  // answered by the probe (a promise the test resolves late where the
  // listing is held) and the router's own beforeEach as the hold on the
  // report record's navigation (the lazy chunk); router.replace is spied
  // from before the mount, so the count is the redirects issued. Each half
  // names its mutants (design §5): M2 — the re-fired redirect carrying a
  // capture from setup — reds the first alone; M3 (no record guard) and M4
  // (the guard before the await only) red the second.
  type Row = Record<string, string | number>
  const FLAT_REPORT = '/projects/demo/testruns/r1/report'
  function deferred<T = void>() {
    let resolve!: (v: T) => void
    const promise = new Promise<T>((r) => { resolve = r })
    return { promise, resolve }
  }
  const settle = async () => {
    await flushPromises()
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 40))
    await flushPromises()
  }
  async function bootPending(opts: {
    listing: () => Promise<Row[]>
    beforeEach?: (router: Router) => void
    /** installed on the router BEFORE the first landing (the page-view pin's order: the first landing's view counts) */
    subscribe?: (router: Router) => void
  }) {
    const { createRouter, createMemoryHistory } = await import('vue-router')
    apiMock.mockImplementation(async (p: string) => {
      if (p === '/api/v1/projects') return { data: await opts.listing() }
      return { data: [] }
    })
    // the lazy views warmed up front (boot's law): the resolver chain
    // lands on REAL views whose dynamic imports are real module loads
    await Promise.all([
      import('@/views/ProjectSpaceRedirect.vue'),
      import('@/views/ProjectHomeRedirect.vue'),
      import('@/views/DashboardsShell.vue'),
      import('@/views/DashboardsLanding.vue'),
      import('@/views/TestRunsView.vue'),
      import('@/views/TestRunReportView.vue'),
    ])
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({ history: createMemoryHistory(), routes })
    opts.beforeEach?.(router)
    opts.subscribe?.(router)
    const replaceSpy = vi.spyOn(router, 'replace')
    await router.push(FLAT_REPORT)
    await router.isReady()
    const w = mount(shell, { global: { plugins: [pinia, router] }, attachTo: document.body })
    return { router, w, replaceSpy }
  }

  it('answers a hash navigation that lands on the flat URL while its redirect is still pending: the report opens at its space-scoped URL WITH the hash', async () => {
    // the hold: the report record's navigation (the lazy chunk) awaits a deferred promise
    const chunk = deferred()
    const { router, w, replaceSpy } = await bootPending({
      listing: async () => [proj('demo', 'sp1', 'Platform')],
      beforeEach: (r) => {
        r.beforeEach(async (to) => {
          if (to.name === 'testrun-report') await chunk.promise
          return true
        })
      },
    })
    await settle()
    // the resolver is mounted at the flat report URL, its first redirect issued and pending
    expect(router.currentRoute.value.name).toBe('project-space-redirect')
    expect(w.findComponent(ProjectSpaceRedirect).exists()).toBe(true)
    expect(replaceSpy).toHaveBeenCalledTimes(1)
    // a same-document fragment navigation onto the SAME flat URL lands (the
    // pipeline vue-router's popstate listener runs)
    await router.push(`${FLAT_REPORT}#rid`)
    await settle()
    // the hold is released: the chunk lands
    chunk.resolve()
    await settle()
    expect(router.currentRoute.value.name, 'the report record is the route — not the flat record, spent on "Opening…"').toBe('testrun-report')
    expect(router.currentRoute.value.path).toBe('/spaces/sp1/projects/demo/testruns/r1/report')
    expect(router.currentRoute.value.hash, 'the hash of THAT navigation rode the redirect').toBe('#rid')
    expect(w.findComponent(ProjectSpaceRedirect).exists(), 'the resolver is no longer the matched component').toBe(false)
    w.unmount()
  })

  it('a navigation AWAY from the flat URL that lands while a fire still awaits the projects listing is not answered: its own record stays the route', async () => {
    // the hold: the listing awaits a deferred promise
    const listing = deferred<Row[]>()
    const { router, w, replaceSpy } = await bootPending({ listing: () => listing.promise })
    await settle()
    expect(router.currentRoute.value.name).toBe('project-space-redirect')
    expect(w.findComponent(ProjectSpaceRedirect).exists(), 'the resolver is mounted, its fire awaiting the listing').toBe(true)
    expect(replaceSpy).toHaveBeenCalledTimes(0)
    // a navigation AWAY (another record) lands during the await
    await router.push('/spaces/sp1/projects/demo/testruns')
    await settle()
    expect(router.currentRoute.value.name).toBe('testruns')
    expect(w.findComponent(ProjectSpaceRedirect).exists(), 'the resolver unmounts with the leaving route').toBe(false)
    // the listing then answers
    listing.resolve([proj('demo', 'sp1', 'Platform')])
    await settle()
    expect(router.currentRoute.value.name, 'the away record is still the route: the late fire answered nothing (the record guard after the await)').toBe('testruns')
    expect(replaceSpy, 'no redirect was issued for the away navigation').toHaveBeenCalledTimes(0)
    w.unmount()
  })

  // THE PAGE-VIEW PIN (openspec fix-page-view-on-cancelled-navigation, design
  // §4, the spec's P1): the cured sequence read through the PRODUCTION
  // subscription — `router.afterEach(pageViewRoute)`, the shim loaded fresh
  // with `window.umami` recording — installed BEFORE the first landing, the
  // order that puts the flat landing's view in the list (main.ts's own slot
  // is not this change's: the ruling kept its line). The resolver's first
  // replace settles as CANCELLED when the #rid navigation lands, and its
  // afterEach used to hand the shim a page the reader never reached:
  // `testrun-report` twice. The views sent, IN ORDER, are compared whole — the
  // cancelled redirect's target and its landing share the route name, so a
  // bare count of one passes the inverted mutant. The mutants: the failure
  // check removed → the list is four long, `testrun-report` twice; inverted →
  // the cancelled redirect's `testrun-report` alone, the landing uncounted;
  // duplicated-only excluded → four long. LAST in the describe:
  // `vi.resetModules()` makes the later import()s fresh copies, so the race
  // cells' ProjectSpaceRedirect must be found before this cell runs.
  it('counts ONE page view for the report on that sequence — the cancelled redirect\'s target never (the views, in order: the flat landing, the fragment navigation, the report)', async () => {
    const sent: string[] = []
    ;(window as { umami?: unknown }).umami = {
      track: (x: unknown) => {
        sent.push(typeof x === 'object' && x && 'url' in x ? String(x.url) : String(x))
      },
    }
    vi.resetModules()
    const { pageViewRoute } = await import('@/lib/analytics')
    // the hold: the race cell's own — the report record's navigation awaits a deferred promise
    const chunk = deferred()
    const { router, w } = await bootPending({
      listing: async () => [proj('demo', 'sp1', 'Platform')],
      beforeEach: (r) => {
        r.beforeEach(async (to) => {
          if (to.name === 'testrun-report') await chunk.promise
          return true
        })
      },
      subscribe: (r) => {
        r.afterEach(pageViewRoute) // main.ts's line, verbatim
      },
    })
    await settle()
    await router.push(`${FLAT_REPORT}#rid`)
    await settle()
    chunk.resolve()
    await settle()
    // the sequence is the race's own: the report landed with the hash (its first redirect was cancelled)
    expect(router.currentRoute.value.name, 'the report record is the route').toBe('testrun-report')
    expect(router.currentRoute.value.hash, 'the hash of THAT navigation rode the redirect').toBe('#rid')
    expect(sent).toEqual(['project-space-redirect', 'project-space-redirect', 'testrun-report'])
    w.unmount()
    delete (window as { umami?: unknown }).umami
  })
})

// ── C. the segment law ────────────────────────────────────────────────────────

describe('spaceSegmentOf', () => {
  const items = [proj('grouped', 'sp1', 'Platform'), proj('solo', '', '')]
  it("answers the project's space id", () => {
    expect(spaceSegmentOf('grouped', items as never)).toBe('sp1')
  })
  it('answers general for ungrouped and unknown projects', () => {
    expect(spaceSegmentOf('solo', items as never)).toBe(GENERAL_SPACE)
    expect(spaceSegmentOf('nope', items as never)).toBe(GENERAL_SPACE)
    expect(spaceSegmentOf('', items as never)).toBe(GENERAL_SPACE)
  })
})

// ── C2. the segment RESOLUTION law (fix-space-slug, the opaque-segment
 //       law's consumer half): a segment may be the id or the slug ────

describe('resolveSpaceScope', () => {
  const items = [
    proj('grouped', 'sp1', 'Platform'),
    proj('other', 'sp2', 'My Space!'),
    proj('solo', '', ''),
  ]
  it('passes an id segment through (the SPA-written form)', () => {
    expect(resolveSpaceScope('sp1', items as never)).toBe('sp1')
  })
  it("resolves a slug segment (the server's canonical after heal) to the space id", () => {
    expect(resolveSpaceScope('platform', items as never)).toBe('sp1')
    expect(resolveSpaceScope('my-space', items as never)).toBe('sp2')
  })
  it('the reserved general segment (and an empty one) answers the NULL space', () => {
    expect(resolveSpaceScope(GENERAL_SPACE, items as never)).toBe('')
    expect(resolveSpaceScope('', items as never)).toBe('')
  })
  it('a segment matching nothing answers itself (the honest-unknown path)', () => {
    expect(resolveSpaceScope('ghost', items as never)).toBe('ghost')
  })
  // The İ edge (fix-ledger-go): the listing carries the SERVER's slug
  // and resolution prefers it — the divergence class dies at the
  // source instead of being patched one rune at a time.
  it("the server's spaceSlug wins where any client re-derivation drifts (the İ edge)", () => {
    // JS "İ".toLowerCase() = "i̇" (i + U+0307) → the mirrored grammar
    // derives "i-zmir-qa"; Go's Slugify (the value every URL heal
    // answers) derives "izmir-qa" — the row carries the server's own.
    const izmir = [proj('tr-api', 'sp-iz', 'İzmir QA', 'izmir-qa')]
    expect(resolveSpaceScope('izmir-qa', izmir as never)).toBe('sp-iz')
    // and the client-mirror's divergent form is NOT a second key into
    // the space: it answers the honest unknown, not a silent match
    expect(resolveSpaceScope('i-zmir-qa', izmir as never)).toBe('i-zmir-qa')
    // the derivation fallback stays for rows the server has not
    // stamped (cold store): same name, no spaceSlug on the row
    const cold = [proj('tr-api', 'sp-iz', 'İzmir QA')]
    expect(resolveSpaceScope('i-zmir-qa', cold as never)).toBe('sp-iz')
  })
})

describe('spaceSlugOf (the orgs.Slugify grammar, mirrored)', () => {
  it.each([
    ['Platform', 'platform'],
    ['My Space!', 'my-space'],
    ['  QA--Lab  ', 'qa-lab'],
    ['Тесты', ''],
  ])('Slugify(%j) = %j', (name, want) => {
    expect(spaceSlugOf(name)).toBe(want)
  })
})

// ── D. the selector lives in spaceSelector.spec.ts (its mocked-router
 //    App mount is a different world from the REAL router this spec
 //    builds — one mounting world per spec file) ─────────────────────────
