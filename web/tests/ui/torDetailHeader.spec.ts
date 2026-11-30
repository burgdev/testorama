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
