/**
 * TorListRow's tests (add-ui-page-anatomy, task 1.1): the slot container
 * with no fixed order and no fixed line form. The canonical one-line
 * order; the `lines` recipe (two lines, the host's order, a left-out
 * slot following on line 1); selection, dense, separated, the tall
 * variant; the accessible name over the parts in visual order; the tr
 * form (the named slots as cells, the host's own cells verbatim); the
 * link row; and the source pins (both heights, the content floor, the
 * root's classes only the primitive's, no ring, no redeclared token).
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorListRow.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

afterEach(() => {
  document.body.innerHTML = ''
})

/** the six slots as plain text, so a part's content is its slot name */
const ALL: Record<string, string> = {
  status: '<span class="x">status</span>',
  id: '<span class="x">id</span>',
  title: '<span class="x">title</span>',
  meta: '<span class="x">meta</span>',
  counts: '<span class="x">counts</span>',
  actions: '<button type="button" class="x">actions</button>',
}

type Opts = ComponentMountingOptions<typeof TorListRow>

/** all six slots by default */
function mountRow(opts: Opts = {}) {
  return mount(TorListRow, { slots: ALL, ...opts, attachTo: document.body })
}

/** only the named slots (a recipe test mounts what its recipe names) */
function only(...names: string[]) {
  return Object.fromEntries(names.map((n) => [n, ALL[n]!]))
}

/** the slot classes per line, in DOM order */
function lines(w: ReturnType<typeof mountRow>) {
  return w.findAll('.tor-list-row-line').map((line) =>
    line.findAll('.tor-list-row-part').map((p) => p.classes().find((c) => /^tor-list-row-(?:status|id|title|meta|counts|actions)$/.test(c))!.replace('tor-list-row-', '')),
  )
}

describe('TorListRow: the one line', () => {
  it('renders an li with the provided slots in the canonical order, each part its own element', () => {
    const w = mountRow()
    expect(w.element.tagName).toBe('LI')
    expect(lines(w)).toEqual([['status', 'id', 'title', 'meta', 'counts', 'actions']])
    expect(w.findAll('.tor-list-row-part')).toHaveLength(6)
    expect(w.find('.is-two-line').exists()).toBe(false)
  })

  it('renders only the provided slots', () => {
    const w = mountRow({ slots: { status: ALL.status!, title: ALL.title! } })
    expect(lines(w)).toEqual([['status', 'title']])
    expect(w.findAll('.tor-list-row-part')).toHaveLength(2)
  })

  it('the root wears only the primitive\'s classes: no hand row class rides along', () => {
    const w = mountRow()
    const cls = w.element.className.split(/\s+/).filter(Boolean)
    for (const c of cls) expect(['tor-list-row', 'tor-ring-inset', 'tor-row-on', 'is-dense', 'is-two-line', 'tor-list-row-tall', 'tor-list-row-sep', 'tor-list-row-hang']).toContain(c)
    expect(cls).toContain('tor-list-row')
    expect(cls).toContain('tor-ring-inset')
  })
})

describe('TorListRow: the recipe (the host\'s order, the host\'s lines)', () => {
  it('two lines in the host\'s order: the defect row (id, status, meta over title)', () => {
    const w = mountRow({ props: { lines: [['id', 'status', 'meta'], ['title']] }, slots: only('id', 'status', 'meta', 'title') })
    expect(lines(w)).toEqual([['id', 'status', 'meta'], ['title']])
    expect(w.get('li').classes()).toContain('is-two-line')
  })

  it('the case row: status, id, title over meta and counts', () => {
    const w = mountRow({ props: { lines: [['status', 'id', 'title'], ['meta', 'counts']] }, slots: only('status', 'id', 'title', 'meta', 'counts') })
    expect(lines(w)).toEqual([['status', 'id', 'title'], ['meta', 'counts']])
  })

  it('a slot the recipe leaves out but the host provides follows on line 1 (nothing drops)', () => {
    const w = mountRow({ props: { lines: [['id', 'title'], ['meta']] } })
    expect(lines(w)).toEqual([['id', 'title', 'status', 'counts', 'actions'], ['meta']])
  })

  it('an empty or one-line recipe is one line; a recipe of three lines keeps two', () => {
    expect(lines(mountRow({ props: { lines: [] } }))).toEqual([['status', 'id', 'title', 'meta', 'counts', 'actions']])
    expect(lines(mountRow({ props: { lines: [['title']] } }))).toEqual([['title', 'status', 'id', 'meta', 'counts', 'actions']])
    expect(lines(mountRow({ props: { lines: [['id'], ['title'], ['meta']] } }))).toEqual([['id', 'status', 'meta', 'counts', 'actions'], ['title']])
  })

  it('the accessible name separates its parts: the root is labelled by the parts in visual order, the actions left out', () => {
    const w = mountRow({ props: { lines: [['id', 'status', 'meta'], ['title']] }, slots: only('id', 'status', 'meta', 'title') })
    const ids = w.get('li').attributes('aria-labelledby')!.split(' ')
    expect(ids).toHaveLength(4)
    const names = ids.map((id) => w.get(`#${id}`).classes().find((c) => /^tor-list-row-(?:id|status|meta|counts|title)$/.test(c)))
    // the parts in VISUAL order; a verb is never in the name
    expect(names).toEqual(['tor-list-row-id', 'tor-list-row-status', 'tor-list-row-meta', 'tor-list-row-title'])
    const verb = mountRow({ props: { lines: [['id'], ['title']] }, slots: only('id', 'title', 'actions') })
    expect(verb.get('li').attributes('aria-labelledby')!.split(' ')).not.toContain(verb.get('.tor-list-row-actions').attributes('id'))
  })
})

describe('TorListRow: the hang (line 2 starts under the title; off by default)', () => {
  const CASE: readonly (readonly TorListRowSlot[])[] = [['status', 'id', 'title'], ['meta', 'counts']]
  const CASE_SLOTS = only('status', 'id', 'title', 'meta', 'counts')

  it('hang: the parts before the title form a lead column over both lines; line 1 is the title alone, line 2 the recipe\'s', () => {
    const w = mountRow({ props: { lines: CASE, hang: true }, slots: CASE_SLOTS })
    const lead = w.get('.tor-list-row-lead')
    expect(lead.findAll('.tor-list-row-part').map((p) => p.classes().find((c) => /^tor-list-row-(?:status|id)$/.test(c)))).toEqual(['tor-list-row-status', 'tor-list-row-id'])
    expect(lines(w)).toEqual([['title'], ['meta', 'counts']])
    expect(w.get('li').classes()).toContain('tor-list-row-hang')
    expect(w.get('li').classes()).toContain('is-two-line')
    // every part is still its own element with its own id: the name and the host's :deep rules hold
    expect(w.findAll('.tor-list-row-part')).toHaveLength(5)
  })

  it('off by default: no lead, the plain two-line form exactly as before', () => {
    const w = mountRow({ props: { lines: CASE }, slots: CASE_SLOTS })
    expect(w.find('.tor-list-row-lead').exists()).toBe(false)
    expect(w.get('li').classes()).not.toContain('tor-list-row-hang')
    expect(lines(w)).toEqual([['status', 'id', 'title'], ['meta', 'counts']])
  })

  it('a recipe whose title leads line 1 has nothing to hang, `hang` or not (the List table\'s narrow form)', () => {
    const w = mountRow({ props: { lines: [['title', 'status', 'meta'], ['counts']], hang: true }, slots: only('title', 'status', 'meta', 'counts') })
    expect(w.find('.tor-list-row-lead').exists()).toBe(false)
    expect(w.get('li').classes()).not.toContain('tor-list-row-hang')
    expect(lines(w)).toEqual([['title', 'status', 'meta'], ['counts']])
  })

  it('the title on line 2 (the run row), or a one-line recipe (the tree\'s branch): nothing hangs', () => {
    const run = mountRow({ props: { lines: [['status', 'id', 'meta'], ['title', 'counts']], hang: true }, slots: only('status', 'id', 'meta', 'title', 'counts') })
    expect(run.find('.tor-list-row-lead').exists()).toBe(false)
    expect(lines(run)).toEqual([['status', 'id', 'meta'], ['title', 'counts']])
    const branch = mountRow({ props: { lines: [['title']], hang: true }, slots: only('title') })
    expect(branch.find('.tor-list-row-lead').exists()).toBe(false)
    expect(branch.get('li').classes()).not.toContain('is-two-line')
  })

  it('a slot the recipe leaves out still follows on line 1, after the title', () => {
    const w = mountRow({ props: { lines: [['status', 'title'], ['meta']], hang: true } })
    expect(lines(w)).toEqual([['title', 'id', 'counts', 'actions'], ['meta']])
    expect(w.get('.tor-list-row-lead').findAll('.tor-list-row-part')).toHaveLength(1)
  })

  it('the accessible name is unchanged by the hang: the parts in visual order, the lead\'s first', () => {
    const w = mountRow({ props: { lines: CASE, hang: true }, slots: CASE_SLOTS })
    const ids = w.get('li').attributes('aria-labelledby')!.split(' ')
    expect(ids).toHaveLength(5)
    expect(ids.map((id) => w.get(`#${id}`).classes().find((c) => /^tor-list-row-(?:status|id|title|meta|counts)$/.test(c)))).toEqual([
      'tor-list-row-status', 'tor-list-row-id', 'tor-list-row-title', 'tor-list-row-meta', 'tor-list-row-counts',
    ])
    // the lead's parts are the named ones, not copies
    expect(w.get('.tor-list-row-lead .tor-list-row-status').attributes('id')).toBe(ids[0])
  })

  it('task 5 (the A2 code review, item 1): a lead slot the host does not provide hangs nothing: no empty part, no stray gap; the lead is the provided parts only', () => {
    // the Cases tree leaf has no index: status, title, meta, counts
    const w = mountRow({ props: { lines: CASE, hang: true }, slots: only('status', 'title', 'meta', 'counts') })
    expect(w.find('.tor-list-row-id').exists()).toBe(false)
    expect(w.get('.tor-list-row-lead').findAll('.tor-list-row-part')).toHaveLength(1)
    expect(w.find('.tor-list-row-lead .tor-list-row-status').exists()).toBe(true)
    expect(lines(w)).toEqual([['title'], ['meta', 'counts']])
    expect(w.findAll('.tor-list-row-part')).toHaveLength(4)
    // a left-out slot still follows on line 1 after the title, never back in the lead
    const tail = mountRow({ props: { lines: [['status', 'id', 'title'], ['meta']], hang: true }, slots: only('status', 'title', 'meta', 'actions') })
    expect(lines(tail)).toEqual([['title', 'actions'], ['meta']])
    expect(tail.get('.tor-list-row-lead').findAll('.tor-list-row-part')).toHaveLength(1)
  })

  it('task 5 (the A2 code review, item 1): a lead of no provided part is no lead: the row hangs nothing and renders the plain form', () => {
    const w = mountRow({ props: { lines: CASE, hang: true }, slots: only('title', 'meta', 'counts') })
    expect(w.find('.tor-list-row-lead').exists()).toBe(false)
    expect(w.get('li').classes()).not.toContain('tor-list-row-hang')
    expect(lines(w)).toEqual([['title'], ['meta', 'counts']])
  })

  it('task 5 (the A2 code review, item 2): the tall rules follow the hang\'s, so a tall hanging row reads the tall floor with its lead and inset; the compact tall rule touches the inline inset only', () => {
    const plain = CSS.indexOf('.tor-list-row.is-two-line {')
    const hang = CSS.indexOf('.tor-list-row-hang.is-two-line {')
    const tall = CSS.indexOf('.tor-list-row.tor-list-row-tall {')
    expect(plain).toBeGreaterThan(0)
    expect(hang).toBeGreaterThan(plain)
    expect(tall).toBeGreaterThan(hang)
    // the hang's floor and inset are declared once, in its own rule
    const hangRule = /\.tor-list-row-hang\.is-two-line\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(hangRule).toMatch(/min-height:\s*38px/)
    const compact = /@media \(max-width: 640px\)\s*\{([\s\S]*?)\n\}/.exec(CSS)?.[1] ?? ''
    expect(compact).toMatch(/\.tor-list-row\.tor-list-row-tall\s*\{[^}]*min-height:\s*44px/)
    expect(compact).toMatch(/\.tor-list-row\.tor-list-row-tall\s*\{[^}]*padding-inline:\s*var\(--tor-space-2\)/)
    // not the shorthand: a hanging row keeps its air above and below at the compact tier
    expect(compact).not.toMatch(/\.tor-list-row\.tor-list-row-tall\s*\{[^}]*\spadding:\s/)
  })

  it('the source pins: the hanging form is a two-column grid, the lead spans both rows, the 38px floor and the inset are the primitive\'s', () => {
    const hang = /\.tor-list-row-hang\.is-two-line\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(hang).toMatch(/display:\s*grid/)
    expect(hang).toMatch(/grid-template-columns:\s*auto minmax\(0, 1fr\)/)
    expect(hang).toMatch(/min-height:\s*38px/)
    expect(hang).toMatch(/padding-top:\s*var\(--tor-space-1\)/)
    expect(hang).toMatch(/padding-bottom:\s*var\(--tor-space-1\)/)
    expect(CSS).toMatch(/\.tor-list-row-lead\s*\{[^}]*grid-row:\s*1 \/ span 2/)
    // the plain form\'s floor is untouched by the hang (every other row renders as it did)
    expect(CSS).toMatch(/\.tor-list-row\.is-two-line\s*\{\s*min-height:\s*36px;\s*\}/)
  })
})

describe('TorListRow: the marks', () => {
  it('selected wears the shared band class; dense, separated and tall wear theirs', () => {
    expect(mountRow({ props: { selected: true } }).get('li').classes()).toContain('tor-row-on')
    expect(mountRow().get('li').classes()).not.toContain('tor-row-on')
    expect(mountRow({ props: { dense: true } }).get('li').classes()).toContain('is-dense')
    expect(mountRow({ props: { separated: true } }).get('li').classes()).toContain('tor-list-row-sep')
    expect(mountRow({ props: { variant: 'tall' } }).get('li').classes()).toContain('tor-list-row-tall')
  })

  it('the host\'s attributes land on the root', () => {
    const w = mount(TorListRow, { attrs: { 'data-testid': 'run-row', 'aria-label': 'Run 1' }, slots: { title: ALL.title! }, attachTo: document.body })
    expect(w.get('li').attributes('data-testid')).toBe('run-row')
    expect(w.get('li').attributes('aria-label')).toBe('Run 1')
  })
})

describe('TorListRow: the table form', () => {
  it('as="tr" renders the named slots as td cells in the recipe order, one row, no inset-ring class', () => {
    const w = mountRow({ props: { as: 'tr', lines: [['status', 'title'], ['meta', 'counts']] }, slots: only('status', 'title', 'meta', 'counts') })
    expect(w.element.tagName).toBe('TR')
    const cells = w.findAll('td')
    expect(cells.map((c) => c.classes().find((x) => /^tor-list-row-(?:status|title|meta|counts)$/.test(x)))).toEqual([
      'tor-list-row-status',
      'tor-list-row-title',
      'tor-list-row-meta',
      'tor-list-row-counts',
    ])
    expect(w.find('.tor-list-row-line').exists()).toBe(false)
    expect(w.get('tr').classes()).toContain('tor-list-row-tr')
    expect(w.get('tr').classes()).not.toContain('tor-ring-inset')
  })

  it('as="tr" with the default slot renders the host\'s own cells verbatim', () => {
    const w = mount(TorListRow, {
      props: { as: 'tr' },
      slots: { default: '<td>a</td><td>b</td><td>c</td>' },
      attachTo: document.body,
    })
    expect(w.findAll('td').map((td) => td.text())).toEqual(['a', 'b', 'c'])
    expect(w.findAll('td').map((td) => td.classes())).toEqual([[], [], []])
    expect(w.find('.tor-list-row-cell').exists()).toBe(false)
  })
})

describe('TorListRow: the link row', () => {
  it('href renders a stretched link over the row, named by the parts', async () => {
    const r = createRouter({ history: createMemoryHistory(), routes: [{ path: '/runs', name: 'testruns', component: { template: '<div />' } }] })
    await r.push('/runs')
    await r.isReady()
    const w = mount(TorListRow, {
      props: { href: { name: 'testruns' }, lines: [['status', 'title'], ['meta']] },
      slots: { status: ALL.status!, title: ALL.title!, meta: ALL.meta! },
      global: { plugins: [r] },
      attachTo: document.body,
    })
    const a = w.get('a.tor-list-row-link')
    expect(a.attributes('href')).toBe('/runs')
    expect(a.element).toBe(w.get('li').element.firstElementChild)
    expect(a.attributes('aria-labelledby')!.split(' ')).toHaveLength(3)
  })
})

describe('TorListRow: the source pins (both heights, the floor, the arm)', () => {
  it('the one-line height reads --tor-row-height on the tr; the two-line floor is 36; the tall variant 52 and 44 at 640', () => {
    expect(CSS).toMatch(/\.tor-list-row-tr,\s*\.tor-list-row-tr\.is-dense\s*\{[^}]*height:\s*var\(--tor-row-height\)/)
    expect(CSS).toMatch(/\.tor-list-row\.is-two-line\s*\{[^}]*min-height:\s*36px/)
    expect(CSS).toMatch(/\.tor-list-row\.tor-list-row-tall\s*\{[^}]*min-height:\s*52px/)
    const compact = /@media \(max-width: 640px\)\s*\{([\s\S]*?)\n\}/.exec(CSS)?.[1] ?? ''
    expect(compact).toMatch(/\.tor-list-row\.tor-list-row-tall\s*\{[^}]*min-height:\s*44px/)
    expect(CSS).toMatch(/\.tor-list-row\s*\{[^}]*min-height:\s*var\(--tor-row-height\)/)
  })

  it('meta and id read the content floor; hover is background only', () => {
    const pair = /\.tor-list-row-id,\s*\.tor-list-row-meta\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(pair).toMatch(/font-size:\s*var\(--tor-text-min\)/)
    expect(CSS).toMatch(/\.tor-list-row:hover\s*\{\s*background:\s*var\(--color-row-bg-hover\)/)
  })

  it('declares no row token, no band class, no ring, no raw size, no breakpoint outside 640', () => {
    // L30's CSS arm: the token is read, never redeclared; .tor-row-on is worn, never declared
    expect(CSS).not.toMatch(/--tor-row-height\s*:/)
    expect(CSS).not.toMatch(/\.tor-row-on[^-]?\s*\{/)
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
    expect([...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])).toEqual(['@media (max-width: 640px)', '@media (pointer: coarse)'])
    expect(SRC).not.toMatch(/from\s+['"]@\/(?!lib\/|components\/ui\/|styles\/)/)
  })
})
