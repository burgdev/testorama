/**
 * sidebarChrome spec (owner UX batch 2 + 3): the tail group (Storage +
 * Settings at the separated bottom), the build-info tooltip (hover,
 * focus, Escape, aria-describedby), and THE ICON-LOCK LAW — normal →
 * mini must not move the nav icons (fixed left inset; only the labels
 * clip). jsdom lays nothing out, so the geometry assertion pins the
 * DOM + stylesheet CONTRACT that guarantees the lock: the icon stays
 * the first child at the same inset (state-invariant paddings, no
 * mini centering rule), the label stays second and clips.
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
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** the DOM geometry contract of one nav item: icon FIRST at the fixed
 *  inset, label SECOND — captured as a comparable snapshot */
function itemGeometry(w: ReturnType<typeof mount>) {
  const items = w.findAll('ul li .nav-item')
  const head = w.find('.nav-head')
  return {
    items: items.map((it) => {
      const icon = it.element.firstElementChild as HTMLElement
      const label = it.element.children[1] as HTMLElement
      return {
        iconTag: icon?.tagName,
        // the icon's DOM offset inside the item (the layout x driver:
        // padding + order — invariant iff nothing reorders/recenters)
        iconIsFirst: it.element.firstElementChild?.tagName === 'svg' || it.element.firstElementChild?.classList.contains('lucide') || !!icon?.querySelector('svg') || icon?.tagName === 'svg',
        labelIsSecond: !!label && label.tagName === 'SPAN',
        text: it.text(),
      }
    }),
    headOrder: [...head.element.children].map((c) => c.className.split(' ')[0]),
  }
}

describe('the tail group (UX batch 2)', () => {
  it('Storage + Settings render AFTER the separator at the rail bottom, under the main items', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const main = w.findAll('ul')[0]
    const tail = w.find('[data-testid="nav-tail"]')
    expect(tail.exists()).toBe(true)
    // the tail leads with the separator, then Storage + Settings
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
    // the tail sits BELOW the main list and ABOVE the build stamp
    const sidenav = w.find('nav.sidenav')
    const order = [...sidenav.element.children].map((c) => c.className.split(' ')[0] || c.tagName)
    expect(order.indexOf('nav-tail')).toBeGreaterThan(order.findIndex((c) => c === 'ul' || c === 'UL'))
    expect(w.find('.sidenav-footer [data-testid="build-badge"]').exists()).toBe(true)
    // document order: main list, tail, footer
    const mainEl = main.element
    const tailEl = tail.element
    const footEl = w.find('.sidenav-footer').element
    expect(mainEl.compareDocumentPosition(tailEl) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(tailEl.compareDocumentPosition(footEl) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    w.unmount()
  })
})

describe('the build-info tooltip (UX batch 2)', () => {
  it('an info-icon button: hover shows the tip with the build info; Escape dismisses', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    const btn = w.find('[data-testid="build-badge"]')
    expect(btn.exists()).toBe(true)
    expect(btn.attributes('aria-describedby')).toBe('build-tip')
    // always rendered for the aria contract, hidden until shown
    const tip = w.find('[data-testid="build-tip"]')
    expect(tip.exists()).toBe(true)
    expect(tip.classes()).not.toContain('shown')
    await btn.trigger('mouseenter')
    expect(tip.classes()).toContain('shown')
    expect(tip.text()).toContain(BUILD_SHA)
    // Escape dismisses (keyboard access)
    await btn.trigger('keydown', { key: 'Escape' })
    expect(tip.classes()).not.toContain('shown')
    // focus opens too
    await btn.trigger('focus')
    expect(tip.classes()).toContain('shown')
    await btn.trigger('blur')
    expect(tip.classes()).not.toContain('shown')
    w.unmount()
  })
})

describe('THE ICON-LOCK LAW (UX batch 3: normal → mini never moves an icon)', () => {
  it('the nav item icons keep their DOM geometry contract across the collapse; only the labels clip', async () => {
    const w = mount(App, { attachTo: document.body })
    await flushPromises()
    await flushPromises()
    const before = itemGeometry(w)
    // collapse (mini): [logo][toggle] stay a row; items keep icon-first
    const toggle = w.find('[data-testid="nav-collapse-toggle"]')
    expect(toggle.find('svg').exists()).toBe(true)
    await toggle.trigger('click')
    await flushPromises()
    expect(w.find('nav.sidenav').classes()).toContain('mini')
    const after = itemGeometry(w)
    // every item: icon first, label second, same order — UNCHANGED
    expect(after.items.map((i) => i.iconIsFirst && i.labelIsSecond)).toEqual(before.items.map(() => true))
    expect(after.items.map((i) => i.text)).toEqual(before.items.map((i) => i.text))
    expect(after.headOrder).toEqual(before.headOrder) // brand, then toggle — never stacked
    // the head row keeps [brand][toggle] side by side (the DOM order is
    // the collapsed sketch; the CSS never switches to a column)
    expect(after.headOrder[0]).toContain('brand')
    expect(after.headOrder[1]).toContain('collapse-toggle')
    w.unmount()
  })

  it('the stylesheet contract: NO mini rule recenters items or re-pads the rail (the icon-inset killers)', async () => {
    // vitest does not inject SFC styles into jsdom — the CONTRACT lives
    // in the component source; assert it there (deterministic, and it is
    // exactly the class of rule that used to move the icons)
    const { readFileSync } = await import('node:fs')
    const { resolve } = await import('node:path')
    const src = readFileSync(resolve(process.cwd(), 'src/App.vue'), 'utf8')
    // every .sidenav.mini rule: no centering, no column head, no padding
    const miniRules = src.match(/\.sidenav\.mini[^{]*\{[^}]*\}/g) ?? []
    expect(miniRules.length).toBeGreaterThan(0)
    for (const rule of miniRules) {
      expect(rule).not.toMatch(/justify-content:\s*center/)
      expect(rule).not.toMatch(/flex-direction:\s*column/)
      expect(rule).not.toMatch(/padding:/)
    }
    // the collapsed rail is the [logo][toggle] width (76px, both states:
    // the mini pref AND the narrow breakpoint)
    expect(src).toMatch(/grid-template-columns:\s*76px\s+1fr/)
    const cols = src.match(/grid-template-columns:\s*(\d+)px\s+1fr/g) ?? []
    // every COLLAPSED width is 76px (the base 240px aside) — one rail
    // width for the mini pref and the narrow breakpoint alike
    expect(cols.filter((c) => !c.includes('240px')).every((c) => c.includes('76px'))).toBe(true)
    // the rail resize rides the grid transition (never the icons)
    expect(src).toMatch(/transition:\s*grid-template-columns/)
  })
})
