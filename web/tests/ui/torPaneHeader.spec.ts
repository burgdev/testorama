/**
 * TorPaneHeader's tests (add-ui-page-anatomy, task 1.1): the two rows at
 * level 1 (the master's form), the top row leading with nothing when
 * there is no back link and no verb, the one title row at level 2 with
 * an h2 never larger than the h1 (the same rule), the count line with the
 * breakdown, the back link, the live dot only when set, the verb class,
 * and the source pins.
 */
import { describe, expect, it } from 'vitest'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorPaneHeader.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

const REPORT = { name: 'testrun-report', params: { spaceId: 'general', project: 'demo', testrunId: 'r1' } }

async function router(): Promise<Router> {
  const r = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/spaces/:spaceId/projects/:project/testruns', name: 'testruns', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
    ],
  })
  await r.push('/spaces/general/projects/demo/testruns')
  await r.isReady()
  return r
}

type Opts = ComponentMountingOptions<typeof TorPaneHeader>

/** every call passes its title (the type requires it) and its level */
async function mountHeader(opts: Opts) {
  const r = await router()
  return mount(TorPaneHeader, { ...opts, global: { plugins: [r] }, attachTo: document.body })
}

function countParts(w: Awaited<ReturnType<typeof mountHeader>>) {
  const line = w.get('[data-testid="tor-pane-header-count"]')
  return { items: line.findAll('.tor-meta-item').map((i) => i.text()), seps: line.findAll('.tor-meta-sep').length }
}

describe('TorPaneHeader: the rows', () => {
  it('level 1 renders two rows: the top row over the title row', async () => {
    const w = await mountHeader({ props: { title: 'Test cases', level: 1, live: true } })
    const top = w.get('.tor-pane-header-top')
    const title = w.get('.tor-pane-header-titlerow')
    expect(top.element.nextElementSibling).toBe(title.element)
    // the live dot at the right of the top row, before the (empty) actions cluster
    expect(top.findComponent(TorLiveDot).exists()).toBe(true)
    expect(top.find('[role="toolbar"]').exists()).toBe(false)
  })

  it('a pane with no back link and no verb leads with nothing (Defects): the spacer is the top row\'s first child, no link, no nav wrapper', async () => {
    const w = await mountHeader({ props: { title: 'Test cases', level: 1, live: true }, slots: { actions: '<button type="button" class="sg">Expand</button>' } })
    const top = w.get('.tor-pane-header-top')
    expect(top.element.firstElementChild?.className).toBe('tor-pane-header-spacer')
    expect(top.find('a').exists()).toBe(false)
    expect(top.find('.tor-pane-header-nav').exists()).toBe(false)
    expect(top.get('.tor-pane-header-actions').text()).toBe('Expand')
  })

  it('an empty nav renders nothing; a nav verb renders in the top row after the back link', async () => {
    const none = await mountHeader({ props: { title: 'Test cases', level: 1, back: { label: 'Run report', to: REPORT } } })
    expect(none.find('.tor-pane-header-nav').exists()).toBe(false)
    const withVerb = await mountHeader({ props: { title: 'Test cases', level: 1, back: { label: 'Run report', to: REPORT } }, slots: { nav: '<button type="button" class="tor-pane-header-verb">Overview</button>' } })
    const top = withVerb.get('.tor-pane-header-top')
    const children = [...top.element.children].map((el) => el.tagName)
    expect(children.slice(0, 2)).toEqual(['A', 'DIV'])
    expect(top.get('a').text()).toBe('‹Run report')
    expect(top.get('a').attributes('aria-label')).toBe('Back to Run report')
    expect(top.get('.tor-pane-header-nav').text()).toBe('Overview')
    expect(top.get('.tor-pane-header-verb:not(a)').classes()).toContain('tor-pane-header-verb')
  })

  it('level 2 is the one title row: an h2, no live dot unless set, no top row without back, verb or actions; a set dot sits in the title row', async () => {
    const w = await mountHeader({ props: { title: 'Test cases', level: 2, meta: ['Every number the list counts'] } })
    expect(w.findAll('h1')).toHaveLength(0)
    const h2 = w.findAll('h2')
    expect(h2).toHaveLength(1)
    expect(h2[0]!.text()).toBe('Test cases')
    expect(w.find('.tor-pane-header-top').exists()).toBe(false)
    expect(w.findComponent(TorLiveDot).exists()).toBe(false)
    expect(countParts(w).items).toEqual(['Every number the list counts'])
    const live = await mountHeader({ props: { title: 'Test cases', level: 2, live: true } })
    expect(live.findComponent(TorLiveDot).exists()).toBe(true)
    // the one row stays one: the dot rides the title row, no top row
    expect(live.find('.tor-pane-header-top').exists()).toBe(false)
    expect(live.get('.tor-pane-header-titlerow').classes()).toContain('has-inline-live')
    expect(live.get('.tor-pane-header-titlerow').findComponent(TorLiveDot).exists()).toBe(true)
    // a level-2 header with a back link and the dot: the dot rides the top row
    const both = await mountHeader({ props: { title: 'Compare', level: 2, live: true, back: { label: 'Run report', to: REPORT } } })
    expect(both.get('.tor-pane-header-top').findComponent(TorLiveDot).exists()).toBe(true)
    expect(both.get('.tor-pane-header-titlerow').classes()).not.toContain('has-inline-live')
  })

  it('the actions hold at most one TorToolbarMore: the slot brings it, the header none', async () => {
    const r = await router()
    const Host = {
      components: { TorPaneHeader, TorToolbarMore },
      template: `<TorPaneHeader title="Defects" :level="1"><template #actions><TorToolbarMore label="Defects toolbar, more actions" :items="[]" /></template></TorPaneHeader>`,
    }
    const w = mount(Host, { global: { plugins: [r] }, attachTo: document.body })
    expect(w.findAllComponents(TorToolbarMore)).toHaveLength(1)
    // the trigger is icon-only: its name is the slot's label, inside the top row
    expect(w.find('.tor-pane-header-top [aria-label="Defects toolbar, more actions"]').exists()).toBe(true)
  })
})

describe('TorPaneHeader: the count line and the source pins', () => {
  it('the count pluralizes with the breakdown after it', async () => {
    const w = await mountHeader({ props: { title: 'Test cases', level: 1, count: { n: 4, noun: 'defect' }, meta: ['2 open', '2 suggested'] } })
    expect(countParts(w)).toEqual({ items: ['4 defects', '2 open', '2 suggested'], seps: 2 })
    expect(w.find('[data-testid="tor-pane-header-count"]').exists()).toBe(true)
    const bare = await mountHeader({ props: { title: 'Test cases', level: 1 } })
    expect(bare.find('[data-testid="tor-pane-header-count"]').exists()).toBe(false)
  })

  it('both levels read one rule: md/600/1.3; the count line sm on secondary; the masters\' geometry', async () => {
    const wide = await mountHeader({ props: { title: 'Test cases', level: 1, count: { n: 42, noun: 'test case' } } })
    const narrow = await mountHeader({ props: { title: 'Test cases', level: 2 } })
    // the same class on both levels' headings: one rule
    expect(wide.get('h1').classes()).toEqual(['tor-pane-header-title', 'has-count'])
    expect(narrow.get('h2').classes()).toEqual(['tor-pane-header-title'])
    const title = /\.tor-pane-header-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(title).toMatch(/font-size:\s*var\(--tor-text-md\)/)
    expect(title).toMatch(/font-weight:\s*600/)
    expect(title).toMatch(/line-height:\s*1\.3/)
    expect(title).toMatch(/-webkit-line-clamp:\s*2/)
    expect(CSS).toMatch(/\.tor-pane-header-top\s*\{[^}]*min-height:\s*44px/)
    expect(CSS).toMatch(/\.tor-pane-header-titlerow\s*\{[^}]*padding:\s*var\(--tor-space-1\) var\(--tor-space-3\) var\(--tor-space-2\)/)
    const medias = [...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])
    expect(medias).toEqual(['@media (max-width: 640px)'])
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    expect(CSS).not.toMatch(/text-transform/)
  })
})

describe('TorPaneHeader: the inset (task 5: the three postures the tree holds, each host keeping its pixels)', () => {
  it('`pane` by default: no inset class (the masters\' 4/12/8 stays on the title row)', async () => {
    const w = await mountHeader({ props: { title: 'Test cases', level: 2 } })
    expect(w.get('header').classes()).not.toContain('tor-pane-header-inset-edge')
    expect(w.get('header').classes()).not.toContain('tor-pane-header-inset-none')
    const pane = await mountHeader({ props: { title: 'Test cases', level: 2, inset: 'pane' } })
    expect(pane.get('header').classes()).not.toContain('tor-pane-header-inset-edge')
    expect(pane.get('header').classes()).not.toContain('tor-pane-header-inset-none')
  })

  it('`edge` wears its class alone (the sides dropped, the block rhythm kept); `none` wears its own (no inset at all)', async () => {
    const edge = await mountHeader({ props: { title: 'Overview', level: 2, inset: 'edge' } })
    expect(edge.get('header').classes()).toContain('tor-pane-header-inset-edge')
    expect(edge.get('header').classes()).not.toContain('tor-pane-header-inset-none')
    const none = await mountHeader({ props: { title: 'Appearance', level: 2, inset: 'none' } })
    expect(none.get('header').classes()).toContain('tor-pane-header-inset-none')
    expect(none.get('header').classes()).not.toContain('tor-pane-header-inset-edge')
  })

  it('the source pins: edge drops the sides of both rows, none drops all of both, and both follow the compact block so they hold at 640 and below', () => {
    const edge = /\.tor-pane-header\.tor-pane-header-inset-edge \.tor-pane-header-top,\s*\.tor-pane-header\.tor-pane-header-inset-edge \.tor-pane-header-titlerow\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(edge).toMatch(/padding-inline:\s*0/)
    const none = /\.tor-pane-header\.tor-pane-header-inset-none \.tor-pane-header-top,\s*\.tor-pane-header\.tor-pane-header-inset-none \.tor-pane-header-titlerow\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(none).toMatch(/padding:\s*0/)
    const compact = CSS.indexOf('@media (max-width: 640px)')
    expect(compact).toBeGreaterThan(0)
    expect(CSS.indexOf('.tor-pane-header-inset-edge .tor-pane-header-top')).toBeGreaterThan(compact)
    expect(CSS.indexOf('.tor-pane-header-inset-none .tor-pane-header-top')).toBeGreaterThan(compact)
  })
})
