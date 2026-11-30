/**
 * sidebarChrome spec (owner: add-ux-overhaul lane G): the rail's chrome
 * laws — the tail group pinned at the bottom (Storage + Settings + the
 * build-info row), the info item's two forms (expanded = INLINE text,
 * never a button; mini = tap-toggle popover with tap-away close), and
 * THE CENTERED-MINI LAW (G1, user ruling 2026-11-08: the mini rail is
 * 56px of centered icon with tight padding — the icon-lock law is
 * retired by the same ruling), plus the STRADDLE contract for the
 * collapse toggle (bordered circle ON the rail/content divider).
 * jsdom lays nothing out, so the geometry assertions pin the DOM +
 * stylesheet CONTRACT in the component source (deterministic).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeState: { name: string; params: Record<string, string>; query: Record<string, unknown>; fullPath: string; meta: Record<string, unknown> } = {
  name: 'testruns',
  params: { project: 'demo' },
  query: {},
  fullPath: '/projects/demo/testruns',
  meta: {},
}
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: vi.fn(),
    replace: vi.fn(),
    resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }),
  }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const { BUILD_SHA } = await import('@/generated/buildInfo')

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  sessionStorage.clear()
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects')) {
      return Promise.resolve({ data: [{ id: 'demo', name: 'Project demo', createdAt: 1, testruns: 1 }] })
    }
    if (path === '/api/v1/me') {
      return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    }
    if (path === '/api/v1/me/nav-badges') {
      return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    }
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the tail group (lane G2: settings and info on the bottom)', () => {
  it('Storage + Settings + the info row render AFTER the separator, pinned under the main items', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const main = w.findAll('ul')[0]
    const tail = w.find('[data-testid="nav-tail"]')
    expect(tail.exists()).toBe(true)
    expect(tail.find('li.nav-sep').exists()).toBe(true)
    const tailText = tail.text()
    expect(tailText).toContain('Storage')
    expect(tailText).toContain('Settings')
    // the MAIN list carries neither (and keeps the four sections)
    expect(main.text()).not.toContain('Storage')
    expect(main.text()).not.toContain('Settings')
    for (const label of ['Dashboards', 'Test runs', 'Test cases', 'Defects']) {
      expect(main.text()).toContain(label)
    }
    // the info row is the tail's LAST child — the footer slot is gone
    const tailChildren = [...tail.element.children]
    const last = tailChildren[tailChildren.length - 1]
    expect(last.classList.contains('nav-info')).toBe(true)
    expect(w.find('.sidenav-footer').exists()).toBe(false)
    // document order: main list, then tail (the bottom pin)
    expect(
      main.element.compareDocumentPosition(tail.element) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    w.unmount()
  })
})

describe('the info item (lane G3: expanded shows the text, not a button)', () => {
  it('expanded: inline mono text carries the build stamp — no button, no tooltip round trip', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    const text = w.find('[data-testid="nav-info-text"]')
    expect(text.exists()).toBe(true)
    expect(text.text()).toContain(BUILD_SHA)
    // NOT a button: the expanded form is static text (the user ruling)
    expect(w.find('[data-testid="nav-info-btn"]').exists()).toBe(false)
    // and NO tooltip span rides along (fix round): with no button to
    // describe, an always-rendered tip sat in the a11y tree as an
    // orphan at opacity 0 — the tip is a MINI-only element
    expect(w.find('[data-testid="nav-build-tip"]').exists()).toBe(false)
    // the full string rides the title for hover reveal, still no click
    expect(text.attributes('title')).toContain(BUILD_SHA)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 232):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call classes on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('one gesture never opens-then-closes (fix round): touch taps, mouse clicks, and Enter all pin', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const btn = w.find('[data-testid="nav-info-btn"]')
    const tip = w.find('[data-testid="nav-build-tip"]')

    // THE TOUCH REPRO: a tap arrives as pointerenter → focus → click;
    // the old handlers showed on the first two and the click "toggle"
    // closed what the same gesture opened
    await btn.trigger('pointerdown', { pointerType: 'touch' })
    await btn.trigger('pointerenter', { pointerType: 'touch' })
    await btn.trigger('focus')
    await btn.trigger('click')
    expect(tip.classes()).toContain('shown') // the tap OPENS, stays open
    // the touch lift's pointerleave must not close a pinned popover
    await btn.trigger('pointerleave', { pointerType: 'touch' })
    expect(tip.classes()).toContain('shown')
    // a second tap closes it (the toggle)
    await btn.trigger('pointerdown', { pointerType: 'touch' })
    await btn.trigger('click')
    expect(tip.classes()).not.toContain('shown')

    // THE MOUSE PATH: hover previews, the click PINS (never closes)
    await btn.trigger('pointerenter', { pointerType: 'mouse' })
    expect(tip.classes()).toContain('shown')
    await btn.trigger('pointerdown', { pointerType: 'mouse' })
    await btn.trigger('focus')
    await btn.trigger('click')
    expect(tip.classes()).toContain('shown') // pinned: still shown
    await btn.trigger('pointerleave', { pointerType: 'mouse' })
    expect(tip.classes()).toContain('shown') // pinned survives the leave

    // THE KEYBOARD PATH: Tab previews on focus, Enter PINS (the click
    // stands in for the button's Enter activation, which jsdom does
    // not synthesize)
    await btn.trigger('click') // close the pinned popover first
    expect(tip.classes()).not.toContain('shown')
    await btn.trigger('focus')
    expect(tip.classes()).toContain('shown') // focus preview
    await btn.trigger('click') // Enter
    expect(tip.classes()).toContain('shown') // pinned
    await btn.trigger('blur')
    expect(tip.classes()).toContain('shown') // pinned survives blur

    // ESCAPE WITHOUT FOCUS (fix round): a hover-opened popover has no
    // focused element — the document-level capture listener answers
    await btn.trigger('click') // close, then hover-open without focus
    expect(tip.classes()).not.toContain('shown')
    await btn.trigger('pointerenter', { pointerType: 'mouse' })
    expect(tip.classes()).toContain('shown')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(tip.classes()).not.toContain('shown')

    // round-trip the rail back to expanded (the pref cache leaks across
    // tests in this file — later mounts must start open)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 233):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('mini: tap toggles the popover, tap-away closes, Escape closes (no hover-only path)', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    const btn = w.find('[data-testid="nav-info-btn"]')
    expect(btn.exists()).toBe(true)
    // always rendered for the aria-describedby contract, hidden until shown
    const tip = w.find('[data-testid="nav-build-tip"]')
    expect(tip.exists()).toBe(true)
    expect(tip.classes()).not.toContain('shown')
    expect(btn.attributes('aria-describedby')).toBe('nav-build-tip')
    // TAP toggles open (the touch-first path)
    await btn.trigger('click')
    expect(tip.classes()).toContain('shown')
    expect(btn.attributes('aria-expanded')).toBe('true')
    expect(tip.text()).toContain(BUILD_SHA)
    // tap toggles CLOSED again
    await btn.trigger('click')
    expect(tip.classes()).not.toContain('shown')
    // tap-away closes: a pointerdown outside the item
    await btn.trigger('click')
    expect(tip.classes()).toContain('shown')
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await flushPromises()
    expect(tip.classes()).not.toContain('shown')
    // Escape dismisses (keyboard access), keeping focus on the button
    await btn.trigger('click')
    await btn.trigger('keydown', { key: 'Escape' })
    expect(tip.classes()).not.toContain('shown')
    // round-trip the rail back to expanded (the pref cache leaks across
    // tests in this file — later mounts must start open)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    w.unmount()
  })
})

describe('THE COMPACT TIER (Block 0 R2, owner decision D1: the bottom bar owns the nav)', () => {
  it('the stylesheet contract: the rail unmounts at ≤640 and the shell is one column with a bottom-bar row', async () => {
    // jsdom lays nothing out — the CONTRACT lives in the component
    // source (the file's own precedent below): the compact block HIDES
    // the rail (one primary nav per tier — the bottom tab bar is it),
    // the grid becomes one column × three rows, and the topbar is ONE
    // row (the filter is the page's own since add-ui-page-anatomy D1:
    // nothing rides a second row)
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const src = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8')
    // the one compact literal the token lint pins (viewport.ts's law)
    expect(src).toMatch(/@media \(max-width: 640px\)/)
    const compact = src.slice(src.indexOf('@media (max-width: 640px)'))
    // the rail leaves the grid
    expect(compact).toMatch(/\.sidenav\s*\{[^}]*display:\s*none/)
    // one column, three rows: topbar / content / bottombar
    expect(compact).toMatch(/grid-template-areas:\s*'topbar' 'content' 'bottombar'/)
    // the crumbs shrink before the identity cluster wraps (§2.2)
    expect(compact).toMatch(/\.crumbs\s*\{[^}]*flex:\s*1 1 auto/)
    // one row: the compact block carries no filter rule at all (D1
    // moved the filter into the page's TorFilterBar; the shell's top
    // bar renders none on any route)
    expect(compact).not.toMatch(/\.torf/)
    expect(src).not.toMatch(/<TorFilter/)
  })
})

describe('THE CENTERED-MINI LAW (lane G1: icons center in a tight 56px rail)', () => {
  it('mini DOM keeps icon-first rows (owner round 2026-11-10: reading from the left) while the labels clip; the head stays [brand, toggle]', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const before = w.findAll('ul li .nav-item')
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    expect(w.find('nav.sidenav').classes()).toContain('mini')
    const after = w.findAll('ul li .nav-item')
    // every row keeps the icon slot FIRST with the label following
    // (the owner-round left-reading anchor: [icon][label][chip] — the
    // badge dot anchors inside the icon slot; the chip unmounts in
    // mini, so the clipped label is the row's last child)
    expect(before.length).toBe(after.length)
    for (const it of after) {
      expect(it.element.firstElementChild?.classList.contains('nav-icon')).toBe(true)
      expect(it.element.lastElementChild?.classList.contains('nav-label')).toBe(true)
    }
    // the head row keeps [brand, toggle] — the toggle is the straddle
    const headOrder = [...w.find('.nav-head').element.children].map((c) => c.className.split(' ')[0])
    expect(headOrder[0]).toContain('brand')
    expect(headOrder[1]).toContain('collapse-toggle')
    // round-trip back to expanded (the pref cache leaks across tests)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    w.unmount()
  })

  it('the stylesheet contract: mini keeps the ONE anchor (fix-nav-polish), the rail never scrolls horizontally', async () => {
    // vitest does not inject SFC styles into jsdom — the CONTRACT lives
    // in the component source; assert it there
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const src = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8')
    // the mini rail: NO re-anchoring overrides (fix-nav-polish's
    // one-line law supersedes G1's centered grammar — the live capture
    // measured the logo at cx16, the mark at cx22.5, the rows at cx27.5
    // while the expanded rows sat at cx28: three lines, and every
    // re-center slid through the width animation. The slot column
    // [16..40] is built by the SAME paddings in both states now)
    for (const gone of [
      '.sidenav.mini .nav-item {',
      '.sidenav.mini .brand {',
      '.sidenav.mini .space-select {',
      '.sidenav.mini .nav-info {',
    ]) {
      expect(src, `${gone} removed`).not.toContain(gone)
    }
    expect(src).not.toContain('padding: var(--tor-space-3) var(--tor-space-1)')
    // the 32px targets anchor on the centerline instead
    expect(src).toMatch(/\.space-mini-btn\s*\{[^}]*margin-inline-start:\s*2px/)
    // the rail widths: 220 expanded, 56 mini (pref AND breakpoint — one
    // rail law, two triggers)
    expect(src).toMatch(/grid-template-columns:\s*220px\s+1fr/)
    const cols = src.match(/grid-template-columns:\s*(\d+)px\s+1fr/g) ?? []
    expect(cols.filter((c) => !c.includes('220px')).every((c) => c.includes('56px'))).toBe(true)
    // the rail itself NEVER scrolls (G5: the scrollbar killer) — the
    // MAIN LIST is the scroll pane, and it scrolls vertically only
    const sidenavRule = src.match(/\.sidenav\s*\{[^}]*\}/g) ?? []
    for (const rule of sidenavRule) {
      expect(rule).not.toMatch(/overflow[^;]*auto/)
    }
    expect(src).toMatch(/\.sidenav\s+\.nav-main\s*\{[^}]*overflow-y:\s*auto/)
    // the toggle rides the divider: absolutely positioned, centered on
    // the border in EXPANDED view; a SQUARE with the control radius
    // (owner round 2026-11-10), stepping off the line in mini view
    const toggle = src.match(/\.collapse-toggle\s*\{[^}]*\}/)?.[0] ?? ''
    expect(toggle).toMatch(/position:\s*absolute/)
    expect(toggle).toMatch(/left:\s*calc\(100%\s*-\s*14px\)/)
    expect(toggle).toMatch(/border-radius:\s*var\(--tor-radius-control\)/)
    expect(toggle).toMatch(/border:\s*1px solid/)
    const miniToggle = src.match(/\.sidenav\.mini\s+\.collapse-toggle\s*\{[^}]*\}/)?.[0] ?? ''
    expect(miniToggle, 'the mini-view offset exists (off the line, clear of the logo)').toMatch(/left:\s*calc\(100%\s*-\s*8px\)/)
  })
})
