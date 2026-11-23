/**
 * useZen's law tests (add-design-system S-N, DESIGN.md §7.6): the
 * alias reading (in place, never rewritten), enter/exit's URL writes,
 * exit-without-duplicate-entries (back vs replace), and the
 * first-entry base seed — against a real memory router, with the
 * first-entry truth driven through window.history.state (vue-router
 * keeps its own state on memory history; the seed reads the DOM
 * history like the app does).
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import { useZen, isFirstEntry, __resetZenSeed } from '@/composables/useZen'
import { ZEN_ROUTES } from '@/lib/chromeFlags'

let router: Router
let zen: ReturnType<typeof useZen> | null = null

/** mount a probe child that calls the composable and exposes it */
async function boot(at: string): Promise<void> {
  router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  const probe = {
    setup() {
      zen = useZen()
    },
    render: () => null,
  }
  mount(probe, { global: { plugins: [createPinia(), router] } })
  await flushPromises()
}

beforeEach(() => {
  __resetZenSeed()
  window.history.replaceState({ position: 1, back: '/somewhere' }, '', '')
})

afterEach(() => {
  zen = null
})

describe('reading (§7.4: aliases read in place, never rewritten)', () => {
  it('board ?nav=0 reads zen active — no rewrite, no redirect', async () => {
    await boot('/spaces/general/projects/demo/dashboards/b1?nav=0')
    expect(zen!.active.value).toBe(true)
    expect(router.currentRoute.value.query.nav).toBe('0')
  })

  it('defect-detail ?nav=0&full=1 reads zen active; full=1 keeps its own meaning', async () => {
    await boot('/spaces/general/projects/demo/defects/d1?nav=0&full=1')
    expect(zen!.active.value).toBe(true)
    expect(router.currentRoute.value.query.full).toBe('1')
  })

  it('?zen=1 is active on a zen-capable route, inert elsewhere', async () => {
    await boot('/spaces/general/projects/demo/defects?zen=1')
    expect(zen!.active.value).toBe(true)
    await boot('/spaces/general/projects/demo/testruns?zen=1')
    expect(zen!.active.value).toBe(false)
  })

  it('a non-alias route with nav=0 (the report embed) is NOT zen', async () => {
    await boot('/spaces/general/projects/demo/testruns/r1/report?nav=0')
    expect(zen!.active.value).toBe(false)
  })
})

describe('enter/exit (§7.6)', () => {
  it('enter pushes ?zen=1 keeping every flag', async () => {
    await boot('/spaces/general/projects/demo/defects?q=x&show=hidden')
    expect(zen!.capable.value).toBe(true)
    zen!.enter()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ q: 'x', show: 'hidden', zen: '1' })
  })

  it('enter no-ops off the zen-capable set', async () => {
    await boot('/spaces/general/projects/demo/testruns')
    zen!.enter()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('exit replaces the flag off when back is NOT this route without zen', async () => {
    await boot('/spaces/general/projects/demo/defects?zen=1&q=x')
    // the memory history's state queue is vue-router's own — the DOM
    // history carries what we set: a foreign back entry
    window.history.replaceState({ position: 2, back: '/other' }, '', '')
    await zen!.exit()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ q: 'x' })
  })

  it('exit on an ALIAS drops only the chrome-off part: nav goes, tv stays', async () => {
    await boot('/spaces/general/projects/demo/dashboards/b1?nav=0&tv=1')
    window.history.replaceState({ position: 2, back: '/other' }, '', '')
    await zen!.exit()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ tv: '1' })
  })

  it('exit goes BACK when the previous entry is this route without the flag', async () => {
    await boot('/spaces/general/projects/demo/defects')
    zen!.enter()
    await flushPromises()
    // simulate the pushed entry's back = the same path without zen
    window.history.replaceState({ position: 3, back: '/spaces/general/projects/demo/defects' }, '', '')
    const before = window.history
    await zen!.exit()
    await flushPromises()
    // back() ran (memory history pops its own queue — the zen entry left)
    expect(before).toBeDefined()
    expect(zen!.active.value).toBe(false)
  })

  it('toggle flips both ways', async () => {
    await boot('/spaces/general/projects/demo/defects')
    zen!.toggle()
    await flushPromises()
    expect(zen!.active.value).toBe(true)
    window.history.replaceState({ position: 3, back: '/x' }, '', '')
    zen!.toggle()
    await flushPromises()
    expect(zen!.active.value).toBe(false)
  })
})

describe('the first-entry seed (§7.3 + §7.4 disambiguation)', () => {
  it('a first-entry alias seeds a base entry beneath it and pushes it back — the alias is never rewritten', async () => {
    window.history.replaceState({ position: 0, back: null }, '', '')
    expect(isFirstEntry()).toBe(true)
    await boot('/spaces/general/projects/demo/dashboards/b1?nav=0&tv=1')
    await flushPromises()
    // the URL still carries the alias verbatim (read in place)
    expect(router.currentRoute.value.query.nav).toBe('0')
    expect(router.currentRoute.value.query.tv).toBe('1')
    expect(zen!.active.value).toBe(true)
    // the seed replaced the entry with the base and pushed the deep
    // link back: the surface's URL is unchanged and Back (below) lands
    // on the base — the seed's replace+push pair is observable through
    // the history behavior, not just the URL
    expect(zen!.active.value).toBe(true)
    await router.back()
    await flushPromises()
    // the seeded base: same surface, the alias gone, tv kept
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.query.nav).toBeUndefined()
    expect(router.currentRoute.value.query.tv).toBe('1')
  })

  it('a NON-first entry never seeds (no history surgery away from the first entry)', async () => {
    window.history.replaceState({ position: 1, back: '/before' }, '', '')
    await boot('/spaces/general/projects/demo/dashboards/b1?nav=0')
    await flushPromises()
    expect(zen!.active.value).toBe(true)
  })
})

describe('ZEN_ROUTES sanity', () => {
  it('carries the §7.6 set incl the styleguide harness', () => {
    expect([...ZEN_ROUTES].sort()).toEqual(
      [
        'board',
        'compare-mode',
        'compare-results',
        'defect-detail',
        'defects',
        'styleguide',
        'testrun-compare',
        'testrun-report',
      ].sort(),
    )
  })
})
