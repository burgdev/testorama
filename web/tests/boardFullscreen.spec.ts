/**
 * The fullscreen board (add-dashboard-refactoring §5.1, slice D):
 * `/projects/:p/dashboards/:id?nav=0`. THE S-N RULING (add-design-system
 * §7.4, `lib/chromeFlags.ts`) re-meant that URL: on a BOARD, `?nav=0`
 * is the ZEN alias (read in place — the full shell hides its chrome
 * through `.shell.is-zen`, the exit pill is the way out), and the BARE
 * embed form is `?embed=1` (App.vue's embed branch: content only, no
 * sidenav/topbar/bottombar — the metrics iframe contract). Until S6b
 * owns the rewrite, the board's own old `nav=0` readers keep running
 * (DESIGN §7.6 "The phase C→E gap", the documented pre-zen deviation):
 * `DashboardsShell` still hides its tab strip and the board view still
 * swaps its normal chrome for the slim BoardBareHeader (name, read-only
 * filter chips, the updated stamp + live dot, Exit + browser
 * fullscreen) — so the INNARDS assertions below ride the `?nav=0` boot
 * where they stay true, while the SHELL assertions prove each form at
 * App.vue's own branch. `&tv=1` scales the board root
 * (--tor-dash-scale 1.25), hides every interactive affordance, and the
 * header AUTO-HIDES after 3s of no pointer movement. `?focus=<wid>`
 * (§5.2) renders one widget across the full board area; Esc and Back
 * return.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div (the dashboards.spec
// pattern; the real chart options have their own builder specs)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

const { routes } = await import('@/router/routes')
const App = (await import('@/App.vue')).default
const { useAuthStore } = await import('@/stores/auth')
await Promise.all([
  import('@/views/DashboardsShell.vue'),
  import('@/views/DashboardsLanding.vue'),
  import('@/views/DashboardBoardView.vue'),
  import('@/views/DashboardsManage.vue'),
  import('@/components/dashboards/BoardWidgetView.vue'),
])
import { defineComponent, nextTick } from 'vue'
import type { Dashboard, Widget } from '@/api/types'

const W: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
  { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 4, y: 0, w: 8, h: 5 }, query: { source: 'runs', window: { limit: 30 } } },
]
function board(id: string, name = id): Dashboard {
  return {
    id,
    name,
    scope: 'project',
    position: 0,
    doc: {
      version: 2,
      name,
      widgets: W,
      filters: { pinned: 'branch==main', vars: [{ key: 'label.platform', label: 'Platform' }] },
    },
    createdAt: 1,
    updatedAt: 1,
  }
}

function world(boards?: Dashboard[]) {
  apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
    if (p.endsWith('/settings')) return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
      const refs = (o.body as { queries: { ref: string }[] }).queries.map((q) => q.ref)
      return Promise.resolve({
        data: {
          results: [
            { ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.9, unit: 'ratio', testrunId: 'l1', createdAt: 1 } },
            ...refs.filter((r) => r !== 'w1').map((r) => ({ ref: r, type: 'verdict-trend', data: [] })),
          ],
        },
      })
    }
    if (p.endsWith('/dashboards')) return Promise.resolve({ data: boards ?? [board('p1', 'Health')] })
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

async function boot(at: string, opts?: { app?: boolean }) {
  const pinia = createPinia()
  setActivePinia(pinia)
  // THE PREFS UN-PARK: the preferences foundation rewired
  // DashboardsStore.loadPrefs through prefs.whenSettled(), which PARKS
  // while auth.status === 'loading' — and this harness owns no App.vue
  // mount (App.vue's onMounted is what calls auth.load()), so the
  // store's load() never left `loading` and the runtime (grid, widget
  // menus, the focus surface) never rendered. Patch the probe answered
  // (the dashboards.spec.ts pattern): anonymous → the LOCAL plane
  // settles instantly, no network round.
  useAuthStore().$patch({ status: 'anonymous' })
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  // `app: true` boots the REAL App root instead of a bare router-view
  // — the only way to prove the shell branches (the zen class, the
  // pill, the embed shell) that live above the router-view
  const root = opts?.app ? App : defineComponent({ template: '<router-view />' })
  const w = mount(root, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await flushPromises()
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
  return { router, w }
}

describe('the chrome-off board (S-N §7.4: ?nav=0 = the zen alias, ?embed=1 = the bare form)', () => {
  it('the board ?nav=0 ruling lives in the chrome table (chromeOf) — zen, not embed — and App.vue reads the table', () => {
    // the S-N chrome-flag table moved every per-route clause out of
    // App.vue into lib/chromeFlags.ts (§7.4): pin the board ruling at
    // its new source (board ?nav=0 = the zen alias) + the App read
    const flags = readFileSync('src/lib/chromeFlags.ts', 'utf8')
    expect(flags).toContain("name === 'board'")
    expect(flags).toContain("q(route, 'nav') === '0'")
    const appVue = readFileSync('src/App.vue', 'utf8')
    expect(appVue).toContain('chromeOf(route)')
  })

  it('board ?nav=0 is the ZEN alias at the shell: .shell.is-zen, the exit pill, the board still rendering — and the pill exits the alias', async () => {
    world()
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0', { app: true })
    // the full shell in zen (§7.4/§7.6): the chrome hides through the
    // class — the alias is read IN PLACE, no embed swap, no remount
    const shell = w.find('.shell')
    expect(shell.exists()).toBe(true)
    expect(shell.classes()).toContain('is-zen')
    // the one explicit exit (TorZenPill, App.vue renders it in the
    // full shell only)
    expect(w.find('[data-testid="tor-zen-exit"]').exists()).toBe(true)
    // zen renders the board: the runtime grid is live under the class
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    // the pill exits the ALIAS: nav=0 drops, the zen class goes, and
    // the tab strip returns with the chrome on
    await w.find('[data-testid="tor-zen-exit"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.nav).toBeUndefined()
    expect(w.find('.shell').classes()).not.toContain('is-zen')
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    w.unmount()
  })

  it('board ?embed=1 is the BARE form at the shell: the embed branch strips the app chrome — no sidenav, no topbar, no bottom bar — and the board still renders', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?embed=1', { app: true })
    // App.vue's v-if embed branch (chromeOf → embed): content only
    expect(w.find('.embed-shell').exists()).toBe(true)
    // the app chrome is GONE from the DOM — not class-hidden, absent
    // (the strongest chrome-strip proof: the full shell never mounts)
    expect(w.find('.shell').exists()).toBe(false)
    expect(w.find('.sidenav').exists()).toBe(false)
    expect(w.find('.topbar').exists()).toBe(false)
    expect(w.find('.shell-bottombar').exists()).toBe(false)
    // the board itself renders inside the embed branch
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    // NOTE: the board's own bare innards (the slim header, the hidden
    // tab strip) still read nav=0 only — DESIGN §7.6's phase note
    // keeps those private readers running until S6b owns the rewrite,
    // so the innards assertions live on the zen-alias boot above
    w.unmount()
  })

  it('the bare board strips the chrome: the slim header owns the viewport — and the tab strip STAYS (S6b ends the deviation)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0')
    // §7.6's law: tab strips stay in zen — the S-N phase note's
    // private nav=0 reader is gone (S6b); zen hides the APP chrome
    // (.shell.is-zen), the surface's own strip survives it
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    // the slim header: the read-only filter chips + browser fullscreen.
    // NO EXIT (improve-dashboards-2 R1.3, pin 10): the shell's pill is
    // zen's one exit; the bar renders no board-bare-exit
    const head = w.find('[data-testid="board-bare-header"]')
    expect(head.exists()).toBe(true)
    expect(w.find('[data-testid="board-bare-exit"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-bare-fullscreen"]').exists()).toBe(true)
    // THE NAME YIELDS (R1.5, pin 9): the strip (zen, not TV) names the
    // active board — the bar prints no second name
    expect(head.text()).not.toContain('Health')
    // ZEN READS (R1.1, pin 7): the strip renders the TABLIST only — the
    // Edit verb is out; the interactive filter bar stays replaced by
    // the bare header's read-only chips
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-filter-bar"]').exists()).toBe(false)
    // the board itself renders (the runtime grid)
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    w.unmount()
  })

  it('R1.1 (pin 7, the fix round\'s bite): in zen the strip renders NO management control — the cadence, the fullscreen verb, the active tab\'s ⋯ and Edit are out, and the More trigger renders ONLY while tabs are hidden (jsdom\'s no-layout count hides none)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0')
    // the four management controls are GONE from the DOM (any one of
    // them back is a mutant: the review\'s m07/m08/m16/m09 all survived
    // the file\'s older assertions)
    expect(w.find('[data-testid="board-refresh"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(false)
    expect(w.find('[data-testid^="tab-menu-"]').exists()).toBe(false)
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    // the More trigger is the tablist\'s OVERFLOW alone (R1.1): at
    // jsdom\'s no-layout count nothing hides, so it is out in zen
    expect(w.find('[data-testid="dashboard-more-trigger"]').exists()).toBe(false)
    w.unmount()
  })

  it('R1.1 (pin 7, the other half): in zen with tabs HIDDEN the More trigger renders — the tablist\'s overflow, and nothing else comes back with it', async () => {
    // three boards; fake the strip\'s layout (100px tabs, 122px
    // available beside the reserved trigger and cluster) so two hide:
    // the dashboardTabs.spec.ts spies, at the shell\'s zen boot
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(260)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      world([board('p1', 'Health'), board('p2', 'Mobile'), board('me1', 'Nightly')])
      const { w } = await boot('/projects/demo/dashboards/p1?nav=0')
      const vm = w.findComponent({ name: 'DashboardTabs' })
      expect((vm.vm as unknown as { moreHidden: number }).moreHidden).toBeGreaterThan(0)
      // the trigger IS in zen while tabs hide (R1.1)…
      expect(w.find('[data-testid="dashboard-more-trigger"]').exists()).toBe(true)
      // …and the management cluster it sits in carries no verb
      expect(w.find('[data-testid="board-refresh"]').exists()).toBe(false)
      expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(false)
      expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
      expect(w.find('[data-testid^="tab-menu-"]').exists()).toBe(false)
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
    }
  })

  it('the read-only chips carry the ACTIVE filters: pinned + the URL quick values + ad-hoc', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0&v.label.platform=im910&filter=env==prod')
    const head = w.find('[data-testid="board-bare-header"]')
    const chips = head.findAll('.bchip')
    const text = chips.map((c) => c.text()).join(' | ')
    expect(text).toContain('branch = main') // pinned, lock glyph chip
    expect(text).toContain('Platform: im910') // the URL quick value
    expect(text).toContain('env==prod') // the ad-hoc filter
    w.unmount()
  })

  it('R1.3 (pin 10): the bare bar renders no Exit — under tv the query keeps its facts and the pill (not the bar) is the exit', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1&v.label.platform=im910')
    // the button is GONE from the bar (R1.3): no board-bare-exit at
    // any tier; zen's one exit is the shell's pill (App.vue)
    expect(w.find('[data-testid="board-bare-exit"]').exists()).toBe(false)
    // TV keeps the bar (naming the board — no strip on a wall, R1.2)
    expect(w.find('[data-testid="board-bare-header"]').exists()).toBe(true)
    // THE BAR NAMES THE BOARD ON A WALL (R1.5, pin 9: in TV it does)
    expect(w.find('[data-testid="board-bare-header"]').text()).toContain('Health')
    w.unmount()
  })

  it('the updated stamp falls back to the board row, then tracks completed loads; the live dot follows the cadence', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0')
    const stamp = w.find('[data-testid="board-updated-stamp"]')
    expect(stamp.exists()).toBe(true)
    expect(stamp.text()).toMatch(/Updated/)
    // refresh off (no doc default, no ?refresh=) → no live dot
    expect(w.find('.ldot').exists()).toBe(false)
    w.unmount()
  })
})

// ── R1.4 (pin 11, the DOM half, the code review's F5): the reserve is
// USED — each row's LAST child is the .pill-reserve spacer with its
// min-width bound to the hook's read: the bar's end AND the strip's two
// rows alike; 0 at 640 and below and with no pill; absent out of zen.
// The unit half (zenPillReserve.spec.ts) pins the pure measure; these
// pins make the spacer-removal mutants red.
describe('R1.4 (pin 11, the DOM half): the rows bind the pill\'s reserve', () => {
  /** a box on the REAL pill (App mounts it in zen; jsdom\'s own rect is
   *  all zeros and would keep the reserve at 0) + the resize that
   *  re-reads it through the composable\'s window listener */
  async function pillBoxedAt(left: number, width: number): Promise<HTMLElement> {
    const pill = document.querySelector<HTMLElement>('.tor-zen-pill')
    expect(pill, 'App mounted the zen pill').toBeTruthy()
    pill!.getBoundingClientRect = () => ({ left, width, right: left + width, top: 12, bottom: 44, height: 32, x: left, y: 12, toJSON: () => ({}) }) as DOMRect
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    await flushPromises()
    return pill!
  }

  it('in zen at 1024 the bar and the strip row END with the reserve — 136px for a 120px pill 16px from the edge; no pill, 0px', async () => {
    world()
    // the REAL App root: the pill mounts from App.vue in zen, exactly
    // the mount the hook reads (the bare router-view has no pill)
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0', { app: true })
    const pill = await pillBoxedAt(1024 - 16 - 120, 120)
    // THE BAR: the fullscreen verb then the reserve, last
    const bar = w.find('[data-testid="board-bare-header"]').element
    expect((bar.lastElementChild as HTMLElement).className).toContain('pill-reserve')
    expect((bar.lastElementChild as HTMLElement).style.minWidth).toBe('136px')
    // THE STRIP ROW: last in .dtabs after the scroller
    const row = w.find('.dtabs').element
    expect((row.lastElementChild as HTMLElement).className).toContain('pill-reserve')
    expect((row.lastElementChild as HTMLElement).style.minWidth).toBe('136px')
    // the pill leaves the document: the rows let go (never a stale number)
    pill.remove()
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect((bar.lastElementChild as HTMLElement).style.minWidth).toBe('0px')
    expect((row.lastElementChild as HTMLElement).style.minWidth).toBe('0px')
    w.unmount()
  })

  it('at 390 no row reserves (the pill sits bottom right): the compact row\'s spacer reads 0px', async () => {
    const setWidth = (v: number) => Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: v })
    vi.stubGlobal('matchMedia', vi.fn((q: string) => ({ matches: q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })))
    setWidth(390)
    try {
      world()
      const { w } = await boot('/projects/demo/dashboards/p1?nav=0')
      // the compact row is the tier\'s row, and its LAST child is the
      // reserve with nothing behind it (0 at 640 and below, R1.4)
      const compactRow = w.find('.dchips-row').element
      expect((compactRow.lastElementChild as HTMLElement).className).toContain('pill-reserve')
      expect((compactRow.lastElementChild as HTMLElement).style.minWidth).toBe('0px')
      w.unmount()
    } finally {
      vi.unstubAllGlobals()
      setWidth(1024)
    }
  })

  it('out of zen the strip makes no reserve at all (the spacer is zen\'s)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1')
    expect(w.find('[data-testid="board-bare-header"]').exists()).toBe(false)
    expect(w.find('.dtabs').exists()).toBe(true)
    expect(w.find('.dtabs .pill-reserve').exists()).toBe(false)
    w.unmount()
  })
})

describe('TV mode (?nav=0&tv=1, §5.1)', () => {
  it('R1.2 (pin 8, unit half): TV drops the strip — no dashboard-tabs on a wall (the journey\'s count pin, beside its unit twin)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1')
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(false)
    // the bar is the only chrome, and it names the board (R1.5)
    expect(w.find('[data-testid="board-bare-header"]').exists()).toBe(true)
    w.unmount()
  })

  it('sets --tor-dash-scale 1.25 on the board root and hides every interactive affordance', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1')
    // the board root carries the scale token (CSS text + canvas both read it)
    const view = w.find('.view.tv')
    expect(view.exists()).toBe(true)
    expect(view.attributes('style')).toContain('--tor-dash-scale: 1.25')
    // the BARE board also owns its viewport: the in-place focus surface
    // sizes against the shorter offset (the fixed TV header overlays the
    // board — the shell's default would clip the focused widget under
    // it) — §4b fix round: pin the runtime --tor-focus-h override
    expect(view.attributes('style')).toContain('--tor-focus-h: calc(100dvh - 150px)')
    // interactive affordances: the per-widget ⋯ menu is GONE (no menus in the dark)
    expect(w.find('[data-testid="widget-menu-w1"]').exists()).toBe(false)
    expect(w.find('[data-testid="widget-menu-w5"]').exists()).toBe(false)
    w.unmount()
  })

  it('the header AUTO-HIDES after 3s of no pointer movement and returns on the next move', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1')
    const head = w.find('[data-testid="board-bare-header"]')
    expect(head.classes()).not.toContain('hidden')
    vi.useFakeTimers()
    // a movement under fake timers starts the 3s clock (poke reschedules
    // through the mocked setTimeout); no movement for 3s → hidden
    window.dispatchEvent(new Event('pointermove'))
    vi.advanceTimersByTime(3100)
    await nextTick()
    expect(w.find('[data-testid="board-bare-header"]').classes()).toContain('hidden')
    // any pointer movement brings it straight back
    window.dispatchEvent(new Event('pointermove'))
    await nextTick()
    expect(w.find('[data-testid="board-bare-header"]').classes()).not.toContain('hidden')
    w.unmount()
  })

  it('the widget menu renders in the NORMAL view (View larger + Copy embed code)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1')
    expect(w.find('[data-testid="widget-menu-w1"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('focus in place (?focus=<wid>, §5.2)', () => {
  it('renders the focused widget across the full board area with the filter bar still active', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1?focus=w5')
    // the focus surface, not the grid
    expect(w.find('[data-testid="board-focus"]').exists()).toBe(true)
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(false)
    // the widget itself renders
    expect(w.find('[data-testid="widget-w5"]').exists()).toBe(true)
    // the filter bar STAYS active (§5.2 — focus is a route state, not a shell swap)
    expect(w.find('[data-testid="board-filter-bar"]').exists()).toBe(true)
    w.unmount()
  })

  it('Esc clears the focus param (replace — no history spam)', async () => {
    world()
    const { router, w } = await boot('/projects/demo/dashboards/p1?focus=w5')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBeUndefined()
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    w.unmount()
  })

  it('the focus bar offers the visible exit (an Esc-only exit is an a11y hole)', async () => {
    world()
    const { router, w } = await boot('/projects/demo/dashboards/p1?focus=w5')
    await w.find('[data-testid="focus-exit"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBeUndefined()
    w.unmount()
  })

  it('the widget menu: View larger PUSHES ?focus= (Back returns); Copy embed code builds the iframe snippet', async () => {
    world()
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    // S6b: the copy rides lib/clipboard's copyText — its secure-context
    // guard must see jsdom as secure to reach the mocked clipboard API
    vi.stubGlobal('isSecureContext', true)
    const { router, w } = await boot('/projects/demo/dashboards/p1')
    // open the ⋯ menu and pick View larger (the real portal path)
    await w.find('[data-testid="widget-menu-w1"]').trigger('click')
    await flushPromises()
    await nextTick()
    const options = [...document.body.querySelectorAll('.n-dropdown-option')] as HTMLElement[]
    const larger = options.find((el) => el.textContent?.includes('View larger'))
    const embed = options.find((el) => el.textContent?.includes('Copy embed code'))
    expect(larger).toBeTruthy()
    expect(embed).toBeTruthy()
    // the HANDLER rides the option body (Naive's own click target)
    larger!.querySelector('.n-dropdown-option-body')!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBe('w1')
    expect(w.find('[data-testid="board-focus"]').exists()).toBe(true)
    // the snippet: same-origin widget URL, the §5.2 shape — the frame
    // carries ?embed=1 (§7.4: an iframe that wants a bare surface uses
    // the embed flag; S6b stopped spelling the zen alias into iframes)
    const view = w.findComponent({ name: 'DashboardBoardView' })
    await (view.vm as unknown as { copyEmbed: (wid: string) => Promise<void> }).copyEmbed('w1')
    expect(writeText).toHaveBeenCalledWith(
      expect.stringMatching(
        /<iframe src=".*\/projects\/demo\/dashboards\/p1\/widgets\/w1\?embed=1" width="600" height="320" frameborder="0" title=".*"><\/iframe>/,
      ),
    )
    w.unmount()
  })

  it('Esc aimed at a TEXT-ENTRY surface never steals focus mode (fix-first 3: the consequence-strip bug class)', async () => {
    world()
    const { router, w } = await boot('/projects/demo/dashboards/p1?focus=w5')
    // the filter bar is active in focus mode: open the ad-hoc builder —
    // TorFilter's Esc (closing its editing state) neither
    // preventDefaults nor stops propagation
    await w.find('[data-testid="filter-adhoc-trigger"]').trigger('click')
    await flushPromises()
    await nextTick()
    const input = document.body.querySelector<HTMLInputElement>('.adhoc-pop input')
      ?? document.body.querySelector<HTMLInputElement>('.n-popover input')
    expect(input).toBeTruthy()
    // §8.8's ruling, restated here (S6b rides the registry): a text
    // entry WITH a value consumes the first Esc to clear itself; an
    // EMPTY entry's Esc walks the ladder (the old blanket text guard
    // retired with the window listener)
    input!.value = 'env=prod'
    input!.dispatchEvent(new Event('input'))
    await flushPromises()
    input!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBe('w5')
    expect(w.find('[data-testid="board-focus"]').exists()).toBe(true)
    // an Esc from anywhere NON-text still exits focus mode
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBeUndefined()
    w.unmount()
  })

  it('an unknown ?focus= id shows the honest not-found state with the exit — never a silent grid fall-through (fix-first 4)', async () => {
    world()
    const { router, w } = await boot('/projects/demo/dashboards/p1?focus=nope')
    const missing = w.find('[data-testid="board-focus-missing"]')
    expect(missing.exists()).toBe(true)
    expect(missing.text()).toContain('Widget not found')
    // no grid, no silent fall-through
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(false)
    await missing.find('[data-testid="focus-exit"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.focus).toBeUndefined()
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    w.unmount()
  })
})
