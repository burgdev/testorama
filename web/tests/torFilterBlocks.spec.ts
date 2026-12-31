/**
 * TorFilter block moves (fix-filter-blocks): the bracket groups + the
 * drag/keyboard reordering, red-first against the design contract —
 *
 *   model    a group renders as a bracketed block with an inner lane
 *            (block layout + the editing overlay); the resting bar
 *            shows ONE compact chip (the +N overflow counts it once)
 *   pointer  grip pointerdown arms the drag, drop zones render, a
 *            pointerup ON a zone lands the move (one update:filter)
 *   keyboard Space arms, arrows move (WCAG 2.5.7); the live region
 *            announces; Escape releases
 *   author   Shift+click selects, the wrapbar Groups (title previews
 *            the RSQL), ungroup splits at the top level
 *   motion   reduced-motion suppresses the re-slot animation (source)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorFilter from '@/components/filter/TorFilter.vue'

/** the card rides the popover engine: its panels live in a layer container on the body, read through the document */
const doc = () => new DOMWrapper(document.body)

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

function router() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'root', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/testruns', name: 'testruns', component: { template: '<div />' } },
    ],
  })
}

async function mountFilter(filter = '', props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const r = router()
  r.push('/spaces/general/projects/p1/testruns')
  await r.isReady()
  const wrapper = mount(TorFilter, {
    props: { filter, context: 'testruns', ...props },
    attachTo: document.body,
    global: { plugins: [pinia, r] },
  })
  await flushPromises()
  return wrapper
}

/** open the editing overlay (focus the input) so grips + zones exist */
async function openEdit(w: Awaited<ReturnType<typeof mountFilter>>) {
  await w.get('[data-testid="filter-input"]').trigger('focusin')
  await flushPromises()
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string) => {
    if (path.endsWith('/filters')) return Promise.resolve({ data: [] })
    if (path.includes('/settings')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: { suggestions: [] } })
  })
})

afterEach(() => {
  document.body.innerHTML = ''
})

const GROUP = '(os==linux,os==mac);env==dev'

describe('the group block renders (block + overlay; compact at rest)', () => {
  it('block layout: the bracketed block with its own inner lane; the top lane keeps env', async () => {
    const w = await mountFilter(GROUP, { layout: 'block' })
    const grp = w.get('[data-testid="filter-group"]')
    expect(grp.text()).toContain('os')
    // the inner lane renders the group's own chips
    expect(grp.find('.torf-lane').exists()).toBe(true)
    // the bracket affordance: the parens paint
    expect(grp.findAll('.grp-bracket').length).toBe(2)
    // the top lane still carries the sibling term
    expect(w.get('[data-testid="tor-filter-bar"]').text()).toContain('env')
    w.unmount()
  })

  it('the resting bar shows ONE compact chip; the overflow counts the group once', async () => {
    const w = await mountFilter(GROUP)
    expect(w.find('[data-testid="filter-group-compact"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-group"]').exists()).toBe(false)
    // two display items: the group + env (the +N counts it as one)
    expect(w.get('.torf-tokens').attributes('data-count')).toBe('2')
    w.unmount()
  })

  it('the editing overlay swaps compact for the full block', async () => {
    const w = await mountFilter(GROUP)
    await openEdit(w)
    expect(w.find('[data-testid="filter-group"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-group-compact"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('pointer drag: lift on the grip, drop on the zone (one update:filter)', () => {
  it('zones render during the drag and the drop lands the move', async () => {
    const w = await mountFilter(GROUP, { layout: 'block' })
    const grip = w.get('[data-grip="0:0/0:0"]') // os==linux inside the group
    await grip.trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    // the dragged TERM keeps its slot as a ghost (opacity, never display)
    expect(w.get('[data-tok="0:0/0:0"]').classes()).toContain('dragging')
    // drop zones render around every term
    const zones = w.findAll('[data-drop]')
    expect(zones.length).toBeGreaterThanOrEqual(4)
    // drop as a NEW chain after os==mac's branch (the OR swap)
    const target = zones.find((z) => z.attributes('data-drop') === '0:0/1:0|or')!
    expect(target).toBeTruthy()
    await target.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    const emitted = w.emitted('update:filter')
    expect(emitted?.at(-1)).toEqual(['(os==mac,os==linux);env==dev'])
    w.unmount()
  })

  it('the OR zone (a chain boundary) starts a new chain', async () => {
    // one AND row + two OR chains: a real boundary after chain 0
    const w = await mountFilter('os==linux;env==dev,os==mac', { layout: 'block' })
    await w.get('[data-grip="0:0"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    const target = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:1|or')!
    expect(target).toBeTruthy()
    await target.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    // os==linux left its AND row and became its own chain (an OR move)
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['env==dev,os==linux,os==mac'])
    w.unmount()
  })

  it('the live preview line carries the RSQL the drop would produce', async () => {
    const w = await mountFilter('os==linux;env==dev,os==mac', { layout: 'block' })
    await w.get('[data-grip="0:0"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    // pointermove over the or zone (elementFromPoint is null in jsdom;
    // the zone's own pointermove targets it)
    const zone = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:1|or')!
    await zone.trigger('pointermove', { pointerId: 1 })
    await flushPromises()
    expect(w.get('[data-testid="filter-drag-preview"]').text()).toBe('env==dev,os==linux,os==mac')
    // cancel
    await zone.trigger('pointerup', { pointerId: 1 })
    w.unmount()
  })
})

describe('keyboard moves (WCAG 2.5.7): Space arms, arrows move, Escape releases', () => {
  it('arrows move inside the chain and announce the position', async () => {
    // the group's first branch is an AND row: ←/→ walk within it
    const w = await mountFilter('(os==linux;env==dev,os==mac)', { layout: 'block' })
    const grip = w.get('[data-grip="0:0/0:0"]')
    await grip.trigger('keydown', { key: ' ' })
    expect(grip.attributes('aria-pressed')).toBe('true')
    await grip.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['(env==dev;os==linux,os==mac)'])
    // the live region names the term and its position
    expect(w.get('[data-testid="filter-move-live"]').text()).toContain('position')
    // focus follows the moved token's grip
    const moved = w.get('[data-grip][data-rsql="os==linux"]')
    expect(document.activeElement).toBe(moved.element)
    // Escape releases the armed state
    await moved.trigger('keydown', { key: 'Escape' })
    expect(moved.attributes('aria-pressed')).toBe('false')
    w.unmount()
  })

  it('up pops a term out of its bracket (the shrunken body unwraps)', async () => {
    const w = await mountFilter('(browser==chromium,firefox==fast);os==linux', { layout: 'block' })
    // out of the bracket: browser (0:0/0:0) ↑ lands before the group;
    // the one-chain body left behind unwraps at serialize time
    await w.get('[data-grip="0:0/0:0"]').trigger('keydown', { key: ' ' })
    await w.get('[data-grip="0:0/0:0"]').trigger('keydown', { key: 'ArrowUp' })
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['browser==chromium;firefox==fast;os==linux'])
    w.unmount()
  })
})

describe('authoring brackets: select, wrap, ungroup', () => {
  it('Shift+click selects; the wrapbar Groups two same-row terms as an OR block', async () => {
    const w = await mountFilter('os==linux;env==dev', { layout: 'block' })
    await openEdit(w)
    await w.get('[data-tok="0:0"]').trigger('click', { shiftKey: true })
    await w.get('[data-tok="0:1"]').trigger('click', { shiftKey: true })
    await flushPromises()
    const bar = w.get('[data-testid="filter-wrapbar"]')
    expect(bar.text()).toContain('2 selected')
    const wrap = w.get('[data-testid="filter-group-wrap"]')
    // the title previews the resulting RSQL before it lands
    expect(wrap.attributes('title')).toContain('(os==linux,env==dev)')
    await wrap.trigger('click')
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['(os==linux,env==dev)'])
    w.unmount()
  })

  it('an entire-chain selection groups with semantics preserved (the or-run wrap)', async () => {
    const w = await mountFilter('os==linux,os==mac', { layout: 'block' })
    await openEdit(w)
    await w.get('[data-tok="0:0"]').trigger('click', { shiftKey: true })
    await w.get('[data-tok="1:0"]').trigger('click', { shiftKey: true })
    await w.get('[data-testid="filter-group-wrap"]').trigger('click')
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['(os==linux,os==mac)'])
    w.unmount()
  })

  it('ungroup splits the body at the top level (the title previews it)', async () => {
    const w = await mountFilter(GROUP, { layout: 'block' })
    const btn = w.get('[data-testid="filter-ungroup"]')
    expect(btn.attributes('title')).toBe('Ungroup to os==linux,os==mac,env==dev')
    await btn.trigger('click')
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['os==linux,os==mac,env==dev'])
    w.unmount()
  })
})

describe('editing inside brackets (identical semantics to plain tokens)', () => {
  it('removing the last inner chain unwraps the bracket (the no-op law)', async () => {
    const w = await mountFilter('(browser==chromium,browser==firefox);env==dev', { layout: 'block' })
    // x on the raw inner value firefox (second chain's term)
    const x = w.findAll('[aria-label="Remove filter firefox==fast"], [aria-label="Remove filter browser==firefox"]')
    void x
    // use the model path: the inner chip's remove button
    const innerX = w.findAll('.torf-lane .tok-xbtn').filter((b) => b.attributes('aria-label')?.includes('firefox'))
    expect(innerX.length).toBeGreaterThan(0)
    await innerX[0]!.trigger('click')
    await flushPromises()
    // one chain left in the body: the serializer unwraps it
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['browser==chromium;env==dev'])
    w.unmount()
  })

  it('an inner value opens the condition popover at its own address', async () => {
    const w = await mountFilter('(os==linux,os==mac);env==dev', { layout: 'block' })
    await w.get('[data-tok="0:0/0:0"]').trigger('click')
    await flushPromises()
    expect(doc().find('[data-testid="filter-popover"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('review must-fixes (the sonnet review, fix-first): anchor shifts, self-drops, the armed twin', () => {
  it('fix 1: an anchor inside a LATER SIBLING GROUP keeps its target — the reviewer repro', async () => {
    // one AND row [a, (b,c), (d,e)]: the lift of a shifts the groups
    // down; the anchor's descent hop must follow at EVERY level
    const w = await mountFilter('a==1;(b==2,c==3);(d==4,e==5)', { layout: 'block' })
    await w.get('[data-grip="0:0"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    const zone = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:1/0:0|after')!
    expect(zone).toBeTruthy()
    await zone.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    // a lands right after b INSIDE the bracket — not silently into (d,e)
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['(b==2;a==1,c==3);(d==4,e==5)'])
    w.unmount()
  })

  it('fix 1: the same drop when a plain term follows the group is a legal move, not a refusal', async () => {
    // reviewer repro 2: [a, (b,c), x] — the stale hop resolved to the
    // plain term, containerAt returned null, the drop announced
    // 'Cannot drop there' for a legitimate move
    const w = await mountFilter('a==1;(b==2,c==3);x==9', { layout: 'block' })
    await w.get('[data-grip="0:0"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    const zone = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:1/0:0|after')!
    expect(zone).toBeTruthy()
    await zone.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    expect(w.emitted('update:filter')?.at(-1)).toEqual(['(b==2;a==1,c==3);x==9'])
    w.unmount()
  })

  it('fix 2: a group dropped on its OWN into zone is refused (no sibling swallows it)', async () => {
    // [g1, g2]: g1's own lane renders its into zone during the drag;
    // the drop must be a clean refusal, never (c==3,d==4;(a==1,b==2))
    const w = await mountFilter('(a==1,b==2);(c==3,d==4)', { layout: 'block' })
    await w.get('[data-grip="0:0"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    const zone = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:0|into')!
    expect(zone).toBeTruthy()
    await zone.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    expect(w.emitted('update:filter')).toBeUndefined()
    expect(w.get('[data-testid="filter-move-live"]').text()).toBe('Cannot drop there')
    w.unmount()
  })

  it('fix 2: a term dropped on its own row\'s OR boundary is a clean no-op refusal', async () => {
    // [[x, os], [z]]: os is chain 0\'s last term — the boundary zone
    // anchors at os itself; a self-drop never re-chains the filter
    const w = await mountFilter('x==9;os==linux,z==8', { layout: 'block' })
    await w.get('[data-grip="0:1"]').trigger('pointerdown', { pointerId: 1 })
    await flushPromises()
    const zone = w.findAll('[data-drop]').find((z) => z.attributes('data-drop') === '0:1|or')!
    expect(zone).toBeTruthy()
    await zone.trigger('pointerup', { pointerId: 1 })
    await flushPromises()
    expect(w.emitted('update:filter')).toBeUndefined()
    expect(w.get('[data-testid="filter-move-live"]').text()).toBe('Cannot drop there')
    w.unmount()
  })

  it('fix 3: the armed state FOLLOWS the token — two arrows in a row move twice', async () => {
    // body [[os, env, browser], [x]]: after the first arrow the grip
    // refocuses at the LANDED address; the next arrow must move again
    // (no re-arm demand) and no other token may show pressed. The host
    // applies update:filter SYNCHRONOUSLY (a real v-model parent) —
    // the re-point nextTick must see the landed filter, not the stale one
    const cur = ref('(os==linux;env==dev;browser==chromium,x==9)')
    const updates: string[] = []
    const pinia = createPinia()
    setActivePinia(pinia)
    const r = router()
    r.push('/spaces/general/projects/p1/testruns')
    await r.isReady()
    const Host = defineComponent({
      setup: () => () => h(TorFilter, {
        filter: cur.value,
        context: 'testruns',
        layout: 'block',
        'onUpdate:filter': (v: string) => {
          cur.value = v
          updates.push(v)
        },
      }),
    })
    const w = mount(Host, { attachTo: document.body, global: { plugins: [pinia, r] } })
    await flushPromises()
    await w.get('[data-grip="0:0/0:0"]').trigger('keydown', { key: ' ' })
    // first arrow: os swaps with env
    await w.get('[data-grip="0:0/0:0"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(updates.at(-1)).toBe('(env==dev;os==linux;browser==chromium,x==9)')
    // the token that took os's old address is NOT armed; os still is
    expect(w.get('[data-grip][data-rsql="env==dev"]').attributes('aria-pressed')).toBe('false')
    const moved = w.get('[data-grip][data-rsql="os==linux"]')
    expect(moved.attributes('aria-pressed')).toBe('true')
    // second arrow, NO Space in between: it moves again
    await moved.trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(updates.at(-1)).toBe('(env==dev;browser==chromium;os==linux,x==9)')
    expect(w.get('[data-testid="filter-move-live"]').text()).not.toContain('Press Space')
    w.unmount()
  })
})

describe('motion + a11y guards (source-level laws)', () => {
  const SFC = readFileSync(join(import.meta.dirname, '../src/components/filter/TorFilter.vue'), 'utf-8')
  const LANE = readFileSync(join(import.meta.dirname, '../src/components/filter/TorFilterLane.vue'), 'utf-8')

  it('reduced motion suppresses the re-slot animation and zone transitions', () => {
    for (const css of [SFC, LANE]) {
      const guard = /@media \(prefers-reduced-motion: reduce\)\s*\{[^}]*(torf-reslot|\.tok\.grp)/.exec(css.replace(/\n\s+/g, '\n'))
      expect(guard, 'the reduced-motion guard covers the block-move motion').toBeTruthy()
      expect(css).toMatch(/animation:\s*none/)
    }
  })

  it('grips are real buttons with names, always in the a11y tree on a fine pointer (opacity only); under a finger the bar\'s leave the tree and the block fields\' are drawn without a hover (openspec fix-touch-floors-rest, R6)', () => {
    // opacity never display ON A FINE POINTER: the handle stays exposed to AT at rest-in-edit
    // (the base rule alone: a coarse rule below hides the bar's grips on purpose)
    expect(LANE).toMatch(/^\.tok-grip\s*\{[^}]*opacity:\s*0/m)
    expect(LANE).not.toMatch(/^\.tok-grip\s*\{[^}]*display:\s*none/m)
    expect(LANE).toMatch(/\.tok:hover \.tok-grip/)
    // UNDER A COARSE POINTER, each sheet for its own grips (the lane keeps the bar's
    // vocabulary): none drawn in the bar (display: none leaves the accessibility
    // tree), every one drawn in a block field, 44 wide, with touch-action: none
    // (the browser cancels a finger's drag after one move without it: K8)
    for (const [name, css] of [['TorFilter', SFC], ['TorFilterLane', LANE]] as const) {
      const coarse = [...css.matchAll(/@media \(pointer: coarse\) \{([\s\S]*?)\n\}/g)].map((m) => m[1] ?? '').join('\n')
      expect(coarse, `${name}: its coarse block`).toMatch(/\.torf-bar:not\(\.block\) \.tok-grip\s*\{[^}]*display:\s*none/)
      expect(coarse, `${name}: the block field's grip stands 44 wide, drawn, with touch-action: none`).toMatch(/\.torf-bar\.block \.tok-grip\s*\{[^}]*min-width:\s*44px[^}]*opacity:\s*1[^}]*touch-action:\s*none[^}]*\}/)
    }
  })

  it('every lane grip keydown stops — Escape/arrows never bubble to the host (fix 3)', () => {
    expect(LANE.match(/@keydown="ops\.gripKey/g), 'no bare grip keydown left').toBeNull()
    expect(LANE.match(/@keydown\.stop="ops\.gripKey/g)?.length).toBe(3)
  })
})
