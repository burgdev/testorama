/**
 * bottomBar spec (fable Block 0 R2, owner decision D1 — CONFIRMED the
 * bottom tab bar over the drawer): the compact tier's primary nav.
 *
 *   1. ONE NAV LAW: the bar carries the rail's main sections with the
 *      same hrefs, the same active grammar (aria-current + the tint
 *      pill class), and the same badge grammar (dot on the icon, the
 *      link's aria-label carrying the meaning).
 *   2. THE MORE SHEET (the drawer laws, §2.6): the sixth tab opens the
 *      bottom sheet holding the rail's TAIL (Storage + Preferences +
 *      Settings, the same ?project=-wired hrefs), the space selector and the build
 *      stamp; the trigger carries aria-expanded, Escape closes, focus
 *      returns to the trigger, a navigation closes it. The sheet is
 *      never URL state.
 *   3. THE TIER LAW: the bar exists ONLY at compact — at narrow the
 *      rail (mini) is the nav, at wide the expanded rail is.
 *
 * jsdom computes no media queries — the tiers are driven by stubbed
 * MediaQueryLists routed per query (a real 390px viewport matches the
 * compact query and NOT the narrow one; a blanket matches:true stub
 * would assert two tiers at once, viewport.ts's own law).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// reactive: the sheet-close watcher flips routeState.name and the
// BottomBar's watch must see it (a plain object would never trigger)
const routeState = reactive({
  name: 'testruns',
  params: { project: 'demo' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/projects/demo/testruns',
  meta: {} as Record<string, unknown>,
})
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    resolve: (r: { name?: string; params?: Record<string, string>; query?: Record<string, string> }) => ({
      href: `/${r.name ?? ''}${r.query ? `?${new URLSearchParams(r.query).toString()}` : ''}`,
    }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const { BUILD_SHA } = await import('@/generated/buildInfo')

/** query-routed MediaQueryList stubs: compact and narrow independently
 *  steerable, exactly like the two queries useViewport wires */
function stubTiers(compact: boolean, narrow: boolean) {
  const mk = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
  const c = mk(compact)
  const n = mk(narrow)
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => (query.includes('max-width: 640px)') ? c : n)),
  )
}

const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : \'\'" :data-to="JSON.stringify(to)"><slot /></a>',
}

/** mount the App shell at a tier (attachTo: NDrawer portals to body) */
async function mountAppAt(compact: boolean, narrow = false) {
  stubTiers(compact, narrow)
  const w = mount(App, { attachTo: document.body, global: { components: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  await flushPromises()
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
  routeState.name = 'testruns'
  routeState.params = { project: 'demo' }
  routeState.fullPath = '/projects/demo/testruns'
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects') && !path.includes('/test'))
      return Promise.resolve({ data: [{ id: 'demo', name: 'Project demo', createdAt: 1, testruns: 3 }] })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges')
      // 3 new runs: the Test runs tab carries a badge dot + meaning
      return Promise.resolve({ data: { new_testruns: 3, new_testcases: 0, open_defects: 0, suggested_defects: 0, storage: null } })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

// ── 1. one nav law: the rail's items, active grammar, badges ────────────────

describe('the bottom tab bar (D1: the compact primary nav)', () => {
  it('renders the FIVE-ITEM bar (B0R2-01): four sections + More, Milestones inside the More sheet', async () => {
    const w = await mountAppAt(true)
    const bar = w.find('[data-testid="bottom-bar"]')
    expect(bar.exists()).toBe(true)
    expect(bar.attributes('aria-label')).toBe('Primary')
    const tabs = bar.findAll('.bar-tab')
    // THE FIVE-ITEM RULE (fix-nav-selectors, the measured defect: six
    // items truncated “Dashboar…” at 390): FOUR section tabs + More
    expect(tabs.length).toBe(5)
    const labels = tabs.map((t) => t.text())
    for (const label of ['Dashboards', 'Test runs', 'Test cases', 'Defects', 'More']) {
      expect(labels.join('|')).toContain(label)
    }
    // Milestones is NOT a tab — it opens from More
    expect(labels.join('|')).not.toContain('Milestones')
    // the ACTIVE grammar is the rail's: aria-current="page" + the pill
    const active = bar.find('a.bar-tab.active')
    expect(active.exists()).toBe(true)
    expect(active.text()).toContain('Test runs')
    expect(active.attributes('aria-current')).toBe('page')
    // the badge rides the icon as a DOT (the mini law), and the LINK's
    // aria-label carries the full meaning
    expect(bar.findAll('[data-testid="nav-badge-dot"]').length).toBe(1)
    const runs = bar.findAll('a.bar-tab').find((t) => t.text().includes('Test runs'))
    expect(runs?.attributes('aria-label')).toBe('Test runs 3: 3 new test runs')
    // the hover tooltip stays words-only (fix round 2, R2-F2)
    expect(runs?.attributes('title')).toBe('Test runs, 3 new test runs')
    w.unmount()
  })

  it('exists ONLY at compact: narrow keeps the mini rail, wide the expanded rail', async () => {
    const narrow = await mountAppAt(false, true)
    expect(narrow.find('[data-testid="bottom-bar"]').exists()).toBe(false)
    expect(narrow.find('nav.sidenav').classes()).toContain('mini')
    narrow.unmount()

    const wide = await mountAppAt(false, false)
    expect(wide.find('[data-testid="bottom-bar"]').exists()).toBe(false)
    expect(wide.find('nav.sidenav').exists()).toBe(true)
    expect(wide.find('nav.sidenav').classes()).not.toContain('mini')
    wide.unmount()
  })
})

// ── 2. the More sheet: the drawer laws on the sixth tab ─────────────────────

describe('the More sheet (the rail tail + space selector + build stamp)', () => {
  async function openMore(w: Awaited<ReturnType<typeof mountAppAt>>) {
    const btn = w.find('[data-testid="bottombar-more"]')
    expect(btn.attributes('aria-expanded')).toBe('false')
    expect(btn.attributes('aria-haspopup')).toBe('dialog')
    // jsdom does not focus a button on click — focus it the way the
    // real browser does, so the layer's opener (focus at push time,
    // §7.3) is the More button and the close path can return to it
    ;(btn.element as HTMLElement).focus()
    await btn.trigger('click')
    await flushPromises()
    await flushPromises()
    return btn
  }
  const sheet = () => document.querySelector<HTMLElement>('[role="dialog"]')

  it('opens the bottom sheet with the tail items (project-wired Settings), the build stamp, and closes on Escape + returns focus', async () => {
    const w = await mountAppAt(true)
    const btn = await openMore(w)
    expect(btn.attributes('aria-expanded')).toBe('true')
    // the sheet teleported to body as a named dialog
    const dialog = sheet()
    expect(dialog).toBeTruthy()
    expect(dialog?.getAttribute('aria-label')).toBe('More navigation')
    const text = dialog?.textContent ?? ''
    expect(text).toContain('Storage')
    expect(text).toContain('Settings')
    expect(text).toContain(BUILD_SHA)
    // blocker #1 rides the tail here too: the Settings href carries ?project=
    const settings = [...(dialog?.querySelectorAll('a') ?? [])].find((a) =>
      a.getAttribute('href')?.startsWith('/settings'),
    )
    expect(settings?.getAttribute('href')).toBe('/settings?project=demo')
    // Escape closes (the drawer law). The event is dispatched from
    // INSIDE the dialog, bubbles: true — exactly the real path (focus
    // is trapped there; vueuc's evtd delegation ignores AT_TARGET
    // document dispatches, so a bare document.dispatchEvent is a
    // false negative in jsdom)
    sheet()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }))
    await flushPromises()
    expect(w.find('[data-testid="bottombar-more"]').attributes('aria-expanded')).toBe('false')
    // the panel leaves with a transition — in jsdom the leave never
    // fires transitionend, so the node lingers display:none; in a real
    // browser it unmounts. Both mean: closed and out of the tab order
    await vi.waitFor(() => {
      const el = sheet()
      expect(el === null || el.style.display === 'none').toBe(true)
    })
    // focus returns to the opener — the layer stack's popLayer owns it
    // now (S6b: TorSheet; the opener is the focused element at push
    // time, §7.3)
    await vi.waitFor(() => expect(document.activeElement?.getAttribute('data-testid')).toBe('bottombar-more'))
    w.unmount()
  })

  // ONE NAV LAW (fix-micro-2026-12-04, the owner's ruling of 2026-12-03):
  // the sheet mirrors the rail's tail, which now carries Preferences
  // above Settings — so the row lists ONCE, in the rail's order (the
  // earlier ruling appended it after the tail: desktop had no rail
  // entry, and a second append would have doubled the row here)
  it("ONE NAV LAW: the More sheet lists the rail's tail in the rail's order — Preferences exactly once, above Settings", async () => {
    const w = await mountAppAt(true)
    await openMore(w)
    const labels = [...(sheet()?.querySelectorAll('a') ?? [])].map((a) => a.textContent ?? '')
    const prefs = labels.filter((t) => t.includes('Preferences'))
    expect(prefs.length).toBe(1)
    expect(labels.findIndex((t) => t.includes('Preferences'))).toBeGreaterThanOrEqual(0)
    expect(labels.findIndex((t) => t.includes('Preferences'))).toBeLessThan(
      labels.findIndex((t) => t.includes('Settings')),
    )
    w.unmount()
  })

  it('a navigation closes the sheet — the bar reflects the move; the sheet is never URL state', async () => {
    const w = await mountAppAt(true)
    await openMore(w)
    expect(sheet()).toBeTruthy()
    routeState.name = 'settings'
    routeState.fullPath = '/settings?project=demo'
    await flushPromises()
    expect(w.find('[data-testid="bottombar-more"]').attributes('aria-expanded')).toBe('false')
    await vi.waitFor(() => {
      const el = sheet()
      expect(el === null || el.style.display === 'none').toBe(true)
    })
    w.unmount()
  })

  it('the More tail keeps the active grammar: on /settings the Settings row is aria-current', async () => {
    routeState.name = 'settings'
    routeState.fullPath = '/settings?project=demo'
    const w = await mountAppAt(true)
    await openMore(w)
    const settings = [...(sheet()?.querySelectorAll('a') ?? [])].find((a) => a.textContent?.includes('Settings'))
    expect(settings?.getAttribute('aria-current')).toBe('page')
    w.unmount()
  })

  // ── R2 review nits (R3 lane, fable-decided: both cheap shell polish) ──────

  it('the MORE tab marks the tail active: on /settings the More tab carries the tint pill + aria-current (the one highlighted tab)', async () => {
    routeState.name = 'settings'
    routeState.fullPath = '/settings?project=demo'
    const w = await mountAppAt(true)
    const more = w.find('[data-testid="bottombar-more"]')
    expect(more.classes()).toContain('active')
    expect(more.attributes('aria-current')).toBe('page')
    // the DIRECT tabs never fake currency: none of them is active on /settings
    const activeLinks = w.findAll('a.bar-tab.active')
    expect(activeLinks.length).toBe(0)
    w.unmount()
  })

  it('a SAME-ROUTE tap on a More row closes the sheet (the route watcher alone never fires — vue-router dedupes identical navigations)', async () => {
    routeState.name = 'settings'
    routeState.fullPath = '/settings?project=demo'
    const w = await mountAppAt(true)
    await openMore(w)
    expect(sheet()).toBeTruthy()
    const settings = [...(sheet()?.querySelectorAll('a') ?? [])].find((a) => a.textContent?.includes('Settings'))
    expect(settings).toBeTruthy()
    // the tapped row targets the CURRENT route: no route.name change,
    // no navigation event — only the row's own click may close it
    settings!.click()
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="bottombar-more"]').attributes('aria-expanded')).toBe('false')
    await vi.waitFor(() => {
      const el = sheet()
      expect(el === null || el.style.display === 'none').toBe(true)
    })
    w.unmount()
  })
})
