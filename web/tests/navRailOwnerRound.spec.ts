/**
 * navRailOwnerRound spec (add-ux-overhaul, owner round 2026-11-09): the
 * owner's nav-rail asks, verbatim —
 *
 *   'the logo needs to be centered, move everything to the right'
 *   'increase icons (and text size in normal mode) as well.'
 *   'The server info "tooltip" is vertical (2nd image). Do not use
 *    question mark icon, but (i) info. It also moves (the three icons
 *    on the bottom) … measure both positions, it is not allowed to move
 *    up or down.'
 *
 * What this spec pins:
 *   1. the rail's expanded rows read [icon][label][chip] (the owner's
 *      2026-11-10 word superseded the right anchor) with the icon
 *      at the icon ladder's `l` rung — 20px, --tor-icon-l (fix-icon-
 *      consistency 2.6 moved the rail's 18 onto the ladder) — and the
 *      label at --tor-text-md (the size bump, normal
 *      mode only — mini keeps the ratified 16px)
 *   2. the (i) info concept on the build stamp (never the question mark)
 *   3. the popover's WIDTH LAW (the vertical-text bug: `left` beyond the
 *      containing block + overflow-wrap:anywhere collapsed shrink-to-fit
 *      to ONE CHARACTER) and the PIN LAW (the popover overlays — opening
 *      it may not insert or move anything in the tail's flow)
 *   4. the source contracts the DOM cannot prove in jsdom (SFC styles
 *      are not injected): brand and rows read from the left, the
 *      width/pin CSS — the torIconRegistry spec's source-parsing
 *      precedent
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { readFileSync } from 'node:fs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeState = reactive({
  name: 'dashboard',
  params: { project: 'demo' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/projects/demo',
  meta: {} as Record<string, unknown>,
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const NavInfoItem = (await import('@/components/nav/NavInfoItem.vue')).default
const NavBadgeSource = readFileSync('src/components/nav/NavBadge.vue', 'utf8')
const AppSource = readFileSync('src/App.vue', 'utf8')
const InfoSource = readFileSync('src/components/nav/NavInfoItem.vue', 'utf8')

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
  routeState.name = 'dashboard'
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects')) return Promise.resolve({ data: [{ id: 'demo', createdAt: 1, testruns: 1 }] })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges') return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountApp() {
  const w = mount(App, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

/** the CSS block for one selector in an SFC source (the first rule
 *  whose text starts with the selector, up to its closing brace) —
 *  LINE-ANCHORED: descendant rules like `.sidenav .nav-main .nav-item`
 *  must not shadow the base selector the caller names */
function cssBlock(source: string, selector: string): string {
  const i = source.indexOf('\n' + selector)
  if (i === -1) return ''
  return source.slice(i, source.indexOf('}', i))
}

describe('owner round (a): rows read from the LEFT; the rail holds ONE glyph grid (2026-11-10 + fix-nav-selectors 2026-11-16)', () => {
  it('source: the expanded rail LEFT-ALIGNS the wordmark on the grid; mini keeps the same anchor (fix-nav-polish)', () => {
    // fix-nav-selectors (owner 2026-11-16, verbatim: "Testorama should
    // be left aligned in normal mode") SUPERSEDES the 2026-11-09
    // centered-group grammar: the mark hangs in the slot column
    // [16..40] like every glyph, the wordmark reads at the label column
    expect(cssBlock(AppSource, '.nav-head')).toContain('justify-content: flex-start')
    expect(cssBlock(AppSource, '.brand {')).toContain('justify-content: flex-start')
    // the mark + the wordmark keep the row grid's gap (12) and inset
    expect(cssBlock(AppSource, '.brand {')).toContain('padding: 6px 8px')
    // mini keeps the SAME left anchor (fix-nav-polish's one-line law
    // supersedes the mini re-centering: the slot column [16..40] is
    // built by the same paddings in both states, so nothing jumps
    // mid-transition — live-measured cx16/cx22.5/cx27.5 were the defect)
    expect(AppSource).not.toContain('.sidenav.mini .brand {')
    // the expanded rows read from the LEFT (owner 2026-11-10: "Why is
    // normal left navbar text right oriented? Should be left." —
    // supersedes the 2026-11-09 right-anchor grammar)
    const navItem = cssBlock(AppSource, '.nav-item {')
    expect(navItem).toContain('justify-content: flex-start')
    expect(cssBlock(AppSource, '.nav-label')).toContain('text-align: left')
    // …with the size bump (owner: "increase icons (and text size in
    // normal mode)"): label 15 → 16 via the token scale
    expect(navItem).toContain('font-size: var(--tor-text-md)')
    // mini keeps the same left-reading anchor (fix-nav-polish's
    // one-line law supersedes lane G's centered grammar)
    expect(AppSource).not.toContain('.sidenav.mini .nav-item {')
    // the chip no longer self-anchors (its auto margin would strand the
    // label at the far right of a left-reading row)
    expect(NavBadgeSource).not.toContain('margin-left: auto')
  })

  it('the row anatomy is icon-first: [icon][label][chip] (the glyph column leads, the label reads left)', async () => {
    const w = await mountApp()
    const rows = w.findAll('ul li .nav-item')
    expect(rows.length).toBeGreaterThan(3)
    for (const row of rows) {
      const kids = row.element.children
      expect(kids[0]?.classList.contains('nav-icon'), 'the icon slot leads the row').toBe(true)
      expect(kids[1]?.classList.contains('nav-label'), 'the label follows the icon').toBe(true)
    }
    w.unmount()
  })

  it('source: the toggle is a SQUARE with the control radius, offset off the line in mini view', () => {
    const tog = cssBlock(AppSource, '.collapse-toggle {')
    // owner 2026-11-10: "Use a square with small radius for the
    // mini/normal toggle" — the control token, never the 50% circle
    expect(tog).toContain('border-radius: var(--tor-radius-control)')
    expect(tog).not.toContain('border-radius: 50%')
    // "In mini view you can then use a small offset from the line, so
    // it is not as close to the logo": the square steps 6px right of
    // the divider center in the mini rail
    expect(cssBlock(AppSource, '.sidenav.mini .collapse-toggle')).toContain('left: calc(100% - 8px)')
  })

  it('ONE glyph grid: icons render at the ladder’s `l` rung in BOTH states (fix-nav-selectors — the owner 2026-11-16: "the icons are not the same size"; 20px — fix-icon-consistency 2.6)', async () => {
    const w = await mountApp()
    const first = w.findAll('ul li .nav-item .nav-icon svg')[0]
    // sized THROUGH the ladder token (TorIcon): one rung, 20px
    expect(first?.attributes('style')).toContain('width: var(--tor-icon-l)')
    // collapse to mini: the SAME rung — a state toggle must never
    // resize (or move) a glyph; the slot geometry pins the position
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const miniIcon = w.findAll('ul li .nav-item .nav-icon svg')[0]
    expect(miniIcon?.attributes('style')).toContain('width: var(--tor-icon-l)')
    w.unmount()
  })

  it('source: the icon slot is ONE fixed square — the glyph grid both states share', () => {
    const slot = cssBlock(AppSource, '.nav-icon {')
    expect(slot).toContain('width: var(--tor-nav-slot)')
    expect(slot).toContain('height: var(--tor-nav-slot)')
    // the centerline law: the expanded row's inline-start padding puts
    // the slot at the mini rail's true centerline
    const navItem = cssBlock(AppSource, '.nav-item {')
    expect(navItem).toContain('padding: 8px 10px 8px 8px')
  })

  it('source: ONE gap token governs the rail rhythm (the measured 20/31/40 ad-hoc gaps are gone)', () => {
    const sidenav = cssBlock(AppSource, '.sidenav {')
    expect(sidenav).toContain('gap: var(--tor-nav-gap)')
    const ul = cssBlock(AppSource, '.sidenav ul {')
    expect(ul).toContain('gap: var(--tor-nav-gap)')
    expect(ul).not.toContain('margin: var(--tor-space-2)')
    expect(cssBlock(AppSource, '.nav-sep {')).toContain('margin: var(--tor-nav-gap)')
  })
})

describe('owner round (d): the (i) info concept, never the question mark', () => {
  it('the build stamp uses the info concept in both forms', () => {
    expect(InfoSource).toContain('name="info"')
    expect(InfoSource).not.toContain('name="help"')
  })

  it('the mini button names its meaning (Build info) and expands the popover state', async () => {
    const w = mount(NavInfoItem, { props: { mini: true }, attachTo: document.body })
    try {
      const btn = w.find('[data-testid="nav-info-btn"]')
      expect(btn.attributes('aria-label')).toMatch(/^Build info: /)
      expect(btn.attributes('aria-expanded')).toBe('false')
      await btn.trigger('click')
      const open = w.find('[data-testid="nav-info-btn"]')
      expect(open.attributes('aria-expanded')).toBe('true')
      // S6b (635e4877): the tip is TorPopover's panel, rendered in the
      // layer's OWN container at body level (NavInfoItem.vue:79 to :86;
      // layers.ts:28: every layer gets its own [data-tor-layer] div
      // appended to body), so it is not in the wrapper's tree and the
      // old hand-rolled `.shown` class is gone. The trigger's
      // aria-controls names that panel (TorPopover.vue:177)
      const panel = document.getElementById(open.attributes('aria-controls') ?? '')
      expect(panel, 'the panel the trigger controls').not.toBeNull()
      expect(panel!.getAttribute('role')).toBe('dialog')
      expect(panel!.getAttribute('aria-label')).toBe('Build info')
      expect(panel!.querySelector('[data-testid="nav-build-tip"]')).not.toBeNull()
      expect(panel!.closest('[data-tor-layer]')).not.toBeNull()
    } finally {
      // a red mid-test must not leave the layer (and its outside
      // pointerdown registration) alive for the next test
      w.unmount()
    }
  })
})

describe('owner round (c)+(e): the popover overlays — vertical text fixed, tail pinned', () => {
  it('source: the width law (max-content beats the one-character shrink-to-fit collapse)', () => {
    const tip = cssBlock(InfoSource, '.nav-info-tip')
    // S6b (635e4877): the tip no longer positions ITSELF. The old
    // hand-rolled popover was `position: absolute` inside the li (the
    // vertical-text bug's `left` beyond the containing block came with
    // it); TorPopover owns the surface and the placement now
    // (NavInfoItem.vue:79, :85 placement="right-end": the engine opens
    // to the RIGHT of the icon, outside the 56px rail), so the tip is
    // flow content and the width law is its own (:182)
    expect(InfoSource).toContain('<TorPopover')
    expect(InfoSource).toContain('placement="right-end"')
    expect(tip).not.toContain('position:')
    expect(tip).toContain('width: max-content')
    // the cap that makes long stamps wrap (not spill) stays — 400
    // (fix-nav-round3, owner: "Info tooltip is two lines (increase
    // width) in mini view"): the standard stamp "sha built … UTC"
    // needs ~295px at mono 12px; the old 280 cap wrapped it mid-stamp
    expect(tip).toContain('max-width: min(400px, calc(100vw - 80px))')
  })

  it('opening the popover inserts NOTHING into the tail row (the three bottom icons cannot move)', async () => {
    const w = mount(NavInfoItem, { props: { mini: true }, attachTo: document.body })
    try {
      const li = w.find('li.nav-info')
      /** the flow fingerprint: the li's children (tag names, in order):
       *  opening the popover may never insert, remove or reorder a node */
      const fingerprint = () => [...li.element.children].map((c) => c.tagName)
      const before = fingerprint()
      await w.find('[data-testid="nav-info-btn"]').trigger('click')
      expect(fingerprint()).toEqual(before)
      // S6b (635e4877): the tip is not the li's child at all any more;
      // it renders in the layer's OWN container at body level
      // (layers.ts:28), outside the rail's flow entirely: the strongest
      // form of "it overlays from the anchor, it does not push". The
      // old law named it the li's LAST child (the hand-rolled popover)
      const tip = document.querySelector('[data-testid="nav-build-tip"]')
      expect(tip, 'the tip is open').not.toBeNull()
      expect(li.element.contains(tip)).toBe(false)
      expect(tip!.closest('[data-tor-layer]')).not.toBeNull()
      // hover preview + pin round trips change nothing structural either
      await w.find('[data-testid="nav-info-btn"]').trigger('pointerenter')
      await w.find('[data-testid="nav-info-btn"]').trigger('pointerleave')
      expect(fingerprint()).toEqual(before)
    } finally {
      w.unmount()
    }
  })
})
