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

/** THE RULE READER (fix-test-mechanics-batch item 1, the sweep; the
 *  law: test-strategy "The tiers and what each may depend on" — a
 *  web unit pin that reads a style block binds what it asserts to THE
 *  RULE THAT HOLDS IT: the selector, the media prelude when the rule
 *  stands under one, and the declaration in that rule's body), read
 *  by a balanced-brace walk of the comment-stripped style text. NEVER
 *  a window of characters measured from another rule or from the
 *  first line-start brace: that pins the file's formatting, and a
 *  comment alone flips it. */
function walkRules(css: string): { selector: string; body: string }[] {
  const out: { selector: string; body: string }[] = []
  const walk = (t: string, prelude: string): void => {
    let i = 0
    while (i < t.length) {
      const open = t.indexOf('{', i)
      if (open === -1) break
      const selector = t.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < t.length && depth > 0) {
        if (t[j] === '{') depth++
        else if (t[j] === '}') depth--
        j++
      }
      const body = t.slice(open + 1, j - 1)
      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
      else out.push({ selector: `${prelude}${selector}`, body })
      i = j
    }
  }
  walk(css, '')
  return out
}

/** THE RULE PIN: the ONE rule of that selector (an exact comma
 *  member of its own selector) under that prelude */
function ruleOf(sel: string, media = ''): { selector: string; body: string } {
  const norm = (s: string): string => s.replace(/\s+/g, ' ')
  const hit = walkRules(CSS).filter((r) => {
    const whole = norm(r.selector)
    if (media === '') {
      if (whole.startsWith('@')) return false
      return whole.split(',').some((m) => m.trim() === sel)
    }
    const pre = `${norm(media)} `
    return whole.startsWith(pre) && whole.slice(pre.length).split(',').some((m) => m.trim() === sel)
  })
  expect(hit.map((r) => r.selector), `${sel} under ${media || 'the base rules'}`).toHaveLength(1)
  return hit[0]!
}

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
    // the two literals of the law (L8): the master's compact block and
    // the one-row rule below 1024 (openspec unify-defects-runs-anatomy, Q3)
    const medias = [...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])
    // (the regex reads a query's first feature: the third is the coarse
    // top room's `(max-width: 1023px) and (pointer: coarse)`)
    // (and, from 1024 up, the actions rule: openspec improve-run-view R2)
    expect(medias).toEqual(['@media (max-width: 640px)', '@media (min-width: 1024px)', '@media (max-width: 1023px)', '@media (max-width: 1023px)'])
    expect(CSS).toContain('@media (max-width: 1023px) and (pointer: coarse)')
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    expect(CSS).not.toMatch(/text-transform/)
  })
})

describe('TorPaneHeader: one row below 1024 (openspec unify-defects-runs-anatomy, Q3)', () => {
  // the sweep: every pin names its rule under the tier's media (the
  // old window ran from the media anchor to the first line-start
  // brace — pinned to the file's formatting)
  const TIER = '@media (max-width: 1023px)'
  const L1 = '.tor-pane-header:not(.tor-pane-header-l2)'

  it('level 1 is ONE wrapping row there: the header a flex row, the wrappers display: contents, the h1 first, the top row one cluster at the right (wrapping under the title), the count line spanning; level 2 is untouched', () => {
    const header = ruleOf(L1, TIER)
    expect(header.body).toMatch(/display:\s*flex/)
    expect(header.body).toMatch(/flex-wrap:\s*wrap/)
    expect(ruleOf(`${L1} .tor-pane-header-text`, TIER).body).toMatch(/display:\s*contents/)
    expect(ruleOf(`${L1} .tor-pane-header-title`, TIER).body).toMatch(/order:\s*0/)
    const top = ruleOf(`${L1} .tor-pane-header-top`, TIER)
    expect(top.body).toMatch(/order:\s*1/)
    expect(top.body).toMatch(/margin-left:\s*auto/)
    expect(top.body).toMatch(/justify-content:\s*flex-end/)
    const count = ruleOf(`${L1} .tor-pane-header-count`, TIER)
    expect(count.body).toMatch(/order:\s*2/)
    expect(count.body).toMatch(/flex:\s*0 0 100%/)
    // every rule of the tier's media carries the level-1 :not guard:
    // level 2 never folds
    for (const r of walkRules(CSS).filter((x) => x.selector.startsWith(TIER)))
      expect(r.selector, 'a rule under the tier without the level-1 guard').toContain(':not(.tor-pane-header-l2)')
    // after the compact block, before the inset rules (which stay last)
    expect(CSS.indexOf('@media (max-width: 1023px)')).toBeGreaterThan(CSS.indexOf('@media (max-width: 640px)'))
    expect(CSS.indexOf('.tor-pane-header-inset-edge .tor-pane-header-top')).toBeGreaterThan(CSS.indexOf('@media (max-width: 1023px)'))
  })

  it('the DOM is one for both tiers: the same top row, title row and count line render at every width (the rule is CSS, so every level-1 host moves together)', async () => {
    const w = await mountHeader({
      props: { title: 'Error panel showcase', level: 1, count: { n: 52, noun: 'test case' }, back: { label: 'Run report', to: REPORT }, live: true },
      slots: { nav: '<button type="button" class="tor-pane-header-verb">Overview</button>', actions: '<button type="button">Expand</button>' },
    })
    const header = w.get('header')
    expect(header.element.children).toHaveLength(2)
    expect(w.get('.tor-pane-header-top').element.parentElement).toBe(header.element)
    expect(w.get('.tor-pane-header-titlerow').element.parentElement).toBe(header.element)
    expect(w.find('h1').exists()).toBe(true)
    expect(w.find('[data-testid="tor-pane-header-count"]').exists()).toBe(true)
    expect(w.get('.tor-pane-header-top').text()).toContain('Run report')
    expect(w.get('.tor-pane-header-top').text()).toContain('Overview')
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

describe('TorPaneHeader: the coarse top room (unify-defects-runs-anatomy P6)', () => {
  it('below 1024 on a coarse pointer a level-1 head takes a 6px top padding (the 44px bands of its top row clear the shell bar); level 2 and the none inset keep theirs', () => {
    // the sweep: the pin names the rule under the coarse-or-narrow
    // prelude (the old window spanned the prelude's brace to the first
    // inner rule's close — a two-brace guess at the block's shape)
    const at = CSS.indexOf('@media (max-width: 1023px) and (pointer: coarse)')
    expect(at).toBeGreaterThan(CSS.indexOf('@media (max-width: 1023px) {'))
    const pad = ruleOf('.tor-pane-header:not(.tor-pane-header-l2):not(.tor-pane-header-inset-none)', '@media (max-width: 1023px) and (pointer: coarse)')
    expect(pad.body).toMatch(/padding-top:\s*var\(--tor-space-1-5\)/)
  })
})

describe('TorPaneHeader: the size (unify-defects-runs-look, Q1 (a), RULED 2026-12-07; the primitive half of pin P3)', () => {
  it('`size="xl"` at level 1 wears the page h1\'s class; the default and level 2 do not', async () => {
    const xl = await mountHeader({ props: { title: 'Defects', level: 1, size: 'xl' } })
    expect(xl.get('h1').classes()).toContain('tor-pane-header-title-xl')
    const md = await mountHeader({ props: { title: 'Defects', level: 1 } })
    expect(md.get('h1').classes()).not.toContain('tor-pane-header-title-xl')
    const l2 = await mountHeader({ props: { title: 'Topic', level: 2, size: 'xl' } })
    expect(l2.get('h2').classes(), 'an h2 is never larger than the level-1 title').not.toContain('tor-pane-header-title-xl')
  })

  it('the xl rule reads the page h1\'s tokens, one line with an ellipsis', () => {
    const body = /\.tor-pane-header-title\.tor-pane-header-title-xl\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(body).toContain('font-size: var(--tor-text-xl)')
    expect(body).toContain('letter-spacing: var(--tor-tracking-tight)')
    expect(body).toContain('white-space: nowrap')
    expect(body).toContain('text-overflow: ellipsis')
  })

  it('an empty title renders no title element: the count line still renders', async () => {
    const w = await mountHeader({ props: { title: '', level: 1, size: 'xl', count: { n: 2, noun: 'defect' } } })
    expect(w.find('h1').exists()).toBe(false)
    expect(w.get('[data-testid="tor-pane-header-count"]').text()).toBe('2 defects')
  })
})
