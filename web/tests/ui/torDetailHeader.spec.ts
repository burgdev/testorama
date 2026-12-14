/**
 * TorDetailHeader's tests (add-ui-page-anatomy, task 1.1): the back link
 * "‹ Test cases", the id chip (rule 7: the display prefix plus the last
 * seven characters, the FULL id in title) only with `id` and `kind`, the
 * compact status chip inline after the title reading the lowercase
 * palette word, the meta and tabs slots, the actions toolbar, level 2's
 * h2 at the pane rule, and the source pins.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, type ComponentMountingOptions } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorDetailHeader from '@/components/ui/TorDetailHeader.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import { FIXTURE_IDS } from '@/views/styleguide/fixtures'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorDetailHeader.vue'), 'utf8')
/** the style block alone: the CSS pins read it, never a doc comment */
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')
const CASE = FIXTURE_IDS.case

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

type Opts = ComponentMountingOptions<typeof TorDetailHeader>

async function mountHeader(opts: Opts) {
  const r = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/spaces/:spaceId/projects/:project/testcases', name: 'cases', component: { template: '<div />' } }],
  })
  await r.push('/spaces/general/projects/demo/testcases')
  await r.isReady()
  return mount(TorDetailHeader, { ...opts, global: { plugins: [r] }, attachTo: document.body })
}

describe('TorDetailHeader: case detail shows its id', () => {
  it('renders the id chip with the display law and the full id in title', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout', id: CASE, kind: 'case' } })
    const chip = w.get('.tor-detail-header-id')
    expect(chip.text()).toBe(`CASE-${CASE.slice(-7).toUpperCase()}`)
    expect(chip.attributes('title')).toBe(CASE)
    expect(chip.classes()).toContain('tor-eid-chip')
    expect(w.findComponent(TorEntityId).props('variant')).toBe('chip')
    expect(w.findComponent(TorEntityId).props('action')).toBe('none')
  })

  it('renders no id without kind, and warns in dev', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const w = await mountHeader({ props: { title: 'api/login/timeout', id: CASE } })
    expect(w.find('.tor-detail-header-id').exists()).toBe(false)
    expect(w.find('.tor-eid').exists()).toBe(false)
    expect(warn).toHaveBeenCalledTimes(1)
    expect(String(warn.mock.calls[0]?.[0])).toMatch(/without kind/)
  })

  it('renders no id when neither is given', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout' } })
    expect(w.find('.tor-eid').exists()).toBe(false)
  })
})

describe('TorDetailHeader: the chip is inline and lowercase', () => {
  it('a compact chip reading "failed" sits inline after the title', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout', status: { key: 'failed' } } })
    const chip = w.get('.tor-detail-header-status')
    expect(chip.text()).toBe('failed')
    expect(chip.classes()).toContain('failed')
    expect(w.findComponent(TorStatusChip).props('compact')).toBe(true)
    // inline after the title: the chip follows the h1 inside the text block
    expect(w.get('h1').element.nextElementSibling).toBe(chip.element)
  })

  it('no status prop, no chip', async () => {
    expect((await mountHeader({ props: { title: 'api/login/timeout' } })).find('.tor-status-chip').exists()).toBe(false)
  })
})

describe('TorDetailHeader: the rest of the anatomy', () => {
  it('the back link reads "‹ Test cases" and is named "Back to Test cases"', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout', back: { label: 'Test cases', to: { name: 'cases', params: { spaceId: 'general', project: 'demo' } } } } })
    const a = w.get('a')
    expect(a.text()).toBe('‹Test cases')
    expect(a.attributes('aria-label')).toBe('Back to Test cases')
    expect(a.attributes('href')).toBe('/spaces/general/projects/demo/testcases')
    // the top row renders for the back link alone
    expect(w.find('.tor-detail-header-top').exists()).toBe(true)
    expect(w.find('.tor-detail-header-top').element.firstElementChild).toBe(a.element)
  })

  it('no back and no actions: no top row', async () => {
    expect((await mountHeader({ props: { title: 'api/login/timeout' } })).find('.tor-detail-header-top').exists()).toBe(false)
  })

  it('the meta and tabs slots render under the title row; the actions in a toolbar', async () => {
    const w = await mountHeader({
      props: { title: 'api/login/timeout' },
      slots: {
        meta: '<span data-testid="meta">1 run · 5d ago</span>',
        tabs: '<div role="tablist" data-testid="tabs"><button role="tab">Overview</button></div>',
        actions: '<button type="button" class="tor-btn primary small">Edit</button>',
      },
    })
    expect(w.get('[data-testid="meta"]').text()).toBe('1 run · 5d ago')
    expect(w.get('[role="tablist"]').text()).toBe('Overview')
    const toolbar = w.get('[role="toolbar"]')
    expect(toolbar.attributes('aria-label')).toBe('api/login/timeout actions')
    expect(toolbar.text()).toBe('Edit')
    const order = ['.tor-detail-header-top', '.tor-detail-header-titlerow', '.tor-detail-header-tabs'].map((c) => w.get(c).element)
    expect(order[0]!.compareDocumentPosition(order[1]!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(order[1]!.compareDocumentPosition(order[2]!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('level 2 renders an h2 at the pane rule; level 1 an h1 at the page-title rule', async () => {
    const one = await mountHeader({ props: { title: 'api/login/timeout' } })
    const two = await mountHeader({ props: { title: 'api/login/timeout', level: 2 } })
    expect(one.findAll('h1')).toHaveLength(1)
    expect(two.findAll('h2')).toHaveLength(1)
    expect(two.find('h1').exists()).toBe(false)
    const title = /\.tor-detail-header-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(title).toMatch(/font-size:\s*var\(--tor-text-xl\)/)
    expect(title).toMatch(/letter-spacing:\s*var\(--tor-tracking-tight\)/)
    expect(title).toMatch(/overflow-wrap:\s*anywhere/)
    const l2 = /\.tor-detail-header-l2 \.tor-detail-header-title\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(l2).toMatch(/font-size:\s*var\(--tor-text-md\)/)
    expect(CSS).toMatch(/\.tor-detail-header-id,\s*\.tor-detail-header-status\s*\{[^}]*margin-inline-start:\s*var\(--tor-space-2\)/)
    expect([...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])).toEqual(['@media (max-width: 640px)'])
    expect(CSS).not.toMatch(/(?:^|\s)(?:outline|box-shadow)\s*:/)
    expect(CSS).not.toMatch(/font-size:\s*\d/)
  })
})

describe('TorDetailHeader: the rows (task 5: at level 2 without a back link the actions join the title row)', () => {
  const slots = { actions: '<button type="button" data-testid="menu">⋮</button>', meta: '<span data-testid="meta">1 run</span>' }
  const back = { label: 'Test cases', to: { name: 'cases', params: { spaceId: 'general', project: 'demo' } } }

  it('level 2 without back: no top row; the actions toolbar sits in the title row, after the meta (the menu at the right of the title\'s line, over the meta\'s)', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout', level: 2 }, slots })
    expect(w.find('.tor-detail-header-top').exists()).toBe(false)
    expect(w.get('header').classes()).toContain('tor-detail-header-inline')
    const row = w.get('.tor-detail-header-titlerow')
    const toolbar = w.get('[role="toolbar"]')
    expect(toolbar.attributes('aria-label')).toBe('api/login/timeout actions')
    expect(toolbar.text()).toBe('⋮')
    expect(row.element.contains(toolbar.element)).toBe(true)
    // the text, then the meta, then the actions
    const order = ['.tor-detail-header-text', '.tor-detail-header-meta', '.tor-detail-header-actions'].map((c) => w.get(c).element)
    expect(order[0]!.compareDocumentPosition(order[1]!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(order[1]!.compareDocumentPosition(order[2]!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('a back link at level 2 keeps the top row for the link and the actions; level 2 with no actions has no top row and no inline class', async () => {
    const withBack = await mountHeader({ props: { title: 'api/login/timeout', level: 2, back }, slots })
    expect(withBack.get('.tor-detail-header-top [role="toolbar"]').text()).toBe('⋮')
    expect(withBack.find('.tor-detail-header-titlerow [role="toolbar"]').exists()).toBe(false)
    expect(withBack.get('header').classes()).not.toContain('tor-detail-header-inline')
    const bare = await mountHeader({ props: { title: 'api/login/timeout', level: 2 } })
    expect(bare.find('.tor-detail-header-top').exists()).toBe(false)
    expect(bare.get('header').classes()).not.toContain('tor-detail-header-inline')
  })

  it('level 1 keeps the top row for the actions alone (the page\'s own head is unchanged)', async () => {
    const w = await mountHeader({ props: { title: 'api/login/timeout' }, slots })
    expect(w.get('.tor-detail-header-top [role="toolbar"]').text()).toBe('⋮')
    expect(w.find('.tor-detail-header-titlerow [role="toolbar"]').exists()).toBe(false)
    expect(w.get('header').classes()).not.toContain('tor-detail-header-inline')
  })

  it('the source pins: the inline title row is a grid, the text and the meta in its first column, the actions at the end of its second', () => {
    const row = /\.tor-detail-header-inline \.tor-detail-header-titlerow\s*\{([^}]*)\}/.exec(CSS)?.[1] ?? ''
    expect(row).toMatch(/display:\s*grid/)
    expect(row).toMatch(/grid-template-columns:\s*minmax\(0, 1fr\) auto/)
    expect(row).toMatch(/grid-template-areas:\s*'text actions'\s*'meta actions'/)
    expect(row).toMatch(/align-items:\s*start/)
    expect(CSS).toMatch(/\.tor-detail-header-inline \.tor-detail-header-actions\s*\{[^}]*grid-area:\s*actions/)
    expect(CSS).toMatch(/\.tor-detail-header-inline \.tor-detail-header-actions\s*\{[^}]*justify-self:\s*end/)
    // the compact tier's one rule is unchanged, and the breakpoints stay 640 only
    expect([...CSS.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])).toEqual(['@media (max-width: 640px)'])
  })
})
