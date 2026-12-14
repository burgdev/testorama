/**
 * TorSheet's title is the host's to give (openspec
 * unify-defects-runs-anatomy, design 1 / M11; the design-system delta's
 * scenario "A sheet without a title").
 *
 * THE MOUNT (the askLook / exitRace precedent): a host template around the
 * real primitive; the layer stack's wiring is App.vue's and never ran
 * here, so the sheet's own fallback paths answer (the header's "THE
 * FALLBACK WINS"). jsdom cannot lay out: the bar's geometry is a source
 * pin; the rendered DOM pins what renders.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { h, onMounted, ref } from 'vue'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorSheet from '@/components/ui/TorSheet.vue'
import { openLayers, popLayer } from '@/components/ui/layers'
import { waitForFact } from '../helpers/stableFact'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorSheet.vue'), 'utf8')

async function mountSheet(props: Record<string, unknown>, actions = '') {
  const host = mount(
    {
      components: { TorSheet },
      data: () => ({ open: true }),
      template: `<div><TorSheet :open="open" back-name="Defects" label="Defects overview" v-bind="sheetProps">${actions}<p class="payload">The overview</p></TorSheet></div>`,
      setup: () => ({ sheetProps: props }),
    },
    { attachTo: document.body },
  )
  await flushPromises()
  return host
}
const bar = () => document.querySelector('.tor-sheet-bar')

describe('TorSheet: the title is the host\'s to give', () => {
  it('given, the bar carries it as today', async () => {
    const host = await mountSheet({ title: 'Defect details' })
    expect(bar()!.querySelector('.tor-sheet-title')?.textContent).toBe('Defect details')
    expect(bar()!.classList).not.toContain('no-title')
    host.unmount()
  })

  it('withheld: no .tor-sheet-title renders, the bar reads "‹ Defects" and the slotted actions, and the dialog keeps the label as its accessible name', async () => {
    const host = await mountSheet({}, '<template #actions><button type="button" class="tor-btn ghost small">Next</button></template>')
    const b = bar()!
    expect(b.querySelector('.tor-sheet-title')).toBeNull()
    expect(b.classList).toContain('no-title')
    expect(b.querySelector('[data-testid="detail-sheet-back"]')!.textContent!.trim()).toBe('Defects')
    expect(b.querySelector('.tor-sheet-actions')!.textContent).toContain('Next')
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
    expect(dialog!.getAttribute('aria-label')).toBe('Defects overview')
    host.unmount()
  })

  it("the source pins: title is optional and the actions keep the bar's right without it (margin-left: auto)", () => {
    expect(SRC).toMatch(/title\?: string/)
    expect(SRC).toMatch(/v-if="title"\s+class="tor-sheet-title"/)
    const rule = /\.tor-sheet-bar\.no-title \.tor-sheet-actions\s*\{([^}]*)\}/.exec(SRC)?.[1] ?? ''
    expect(rule).toContain('margin-left: auto')
  })
})

// ── fix-popover-engine-retake, item 3: THE SHEET LANDS ITS FRAME (design
// 5's pins S1 to S3; design 3). THE FINDING: at 390 with touch the report's
// Defects sheet, opened by a tap AND by Enter, rested the focus on
// `[data-tor-layer]` (tabindex -1), one level above `.tor-sheet-frame`
// (tabindex -1, the `pane-keydown` binding), and ArrowRight and ArrowLeft
// were DEAD from the open until a tap into the body (the browser's mousedown
// lands the nearest focusable ancestor: the frame). WHY THE STACK DOES NOT
// LAND FOR THE OWNER: at the push the container is EMPTY (the content
// teleports into it after `teleportTarget` is set) and a modal push must
// move focus off `#app` in the push itself (the push makes `#app` inert; a
// focus left there would fall to the body, outside every layer). THE RULING:
// THE LANDING IS TWO STEPS — the stack lands the container in the push, and
// an owner whose keys ride an element below the container lands its own on
// its first tick: TorSheet focuses its FRAME one tick after the open
// (`preventScroll`: a landing never scrolls), only while the focus still
// rests on the container (a payload that lands its own field on its mount
// keeps it: S3), and never NDrawer's `role="dialog"` panel (the frame
// carries the keydown binding inside that panel, and a keydown on the
// parent never passes through the child). S1 and S2 are red on the tip (the
// root holds focus; a keydown on it unheard); S3 is green there by
// construction (no landing ran). The mutants: the landing dropped (S1, S2),
// the guard dropped (S3: the frame overrides the payload's field).
describe('TorSheet: the landing is two steps — the frame, one tick after the open (fix-popover-engine-retake, item 3)', () => {
  afterEach(() => {
    for (const l of [...openLayers()].reverse()) popLayer(l)
    document.body.innerHTML = ''
  })

  /** a payload that lands its OWN field on its mount (the two-step law one level down) */
  const LandingPayload = {
    setup() {
      const input = ref<HTMLInputElement | null>(null)
      onMounted(() => input.value?.focus())
      return () => h('input', { ref: input, 'data-testid': 'own-field' })
    },
  }

  /** mounted CLOSED (the stack lands nothing until the open flips) */
  async function mountClosed(payload: 'plain' | 'landing' = 'plain') {
    const host = mount(
      {
        components: { TorSheet, LandingPayload },
        data: () => ({ open: false, heard: [] as string[] }),
        template: `<div><button id="opener" type="button">open</button><TorSheet :open="open" back-name="Defects" label="Defects overview" @pane-keydown="heard.push('frame:' + $event.key)"><template #actions><button type="button" class="tor-btn ghost small" data-testid="next">Next</button></template><p class="payload">The overview</p><LandingPayload v-if="${payload === 'landing'}" /></TorSheet></div>`,
      },
      { attachTo: document.body },
    )
    await flushPromises()
    return host
  }
  const open = async (host: Awaited<ReturnType<typeof mountClosed>>) => {
    ;(host.vm as unknown as { open: boolean }).open = true
    await flushPromises()
    await flushPromises()
  }
  const frame = () => document.querySelector<HTMLElement>('.tor-sheet-frame')
  const root = () => document.querySelector<HTMLElement>('[data-tor-layer]')
  const focusIs = (el: Element | null) => document.activeElement === el

  it("S1: mounted closed, open true, two flushes: .tor-sheet-frame exists and holds focus; the layer root does not", async () => {
    const host = await mountClosed()
    expect(frame(), 'closed: no frame renders (display-directive if)').toBeNull()
    expect(openLayers()).toHaveLength(0)
    await open(host)
    expect(root(), 'the sheet pushed its modal layer').not.toBeNull()
    expect(frame(), 'the frame mounts with the open').toBeTruthy()
    expect(focusIs(frame()), 'the frame holds focus after the open').toBe(true)
    expect(focusIs(root()), 'the layer root does not (the tip: DIV|layer-root)').toBe(false)
    host.unmount()
  })

  it('S2: the arrows are heard from the landing: a keydown on whatever holds focus after the open reaches pane-keydown (ArrowRight heard once)', async () => {
    const host = await mountClosed()
    await open(host)
    const heard = (host.vm as unknown as { heard: string[] }).heard
    const active = document.activeElement as HTMLElement | null
    expect(active, 'something holds focus').toBeTruthy()
    active!.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }))
    expect(heard, 'the arrow is heard from wherever the open left focus (the tip: nothing heard)').toEqual(['frame:ArrowRight'])
    host.unmount()
  })

  it("S3: a payload's own landing stands: a payload that focuses its input on mount keeps it — the frame never overrides it", async () => {
    const host = await mountClosed('landing')
    await open(host)
    const input = document.querySelector<HTMLInputElement>('[data-testid="own-field"]')
    expect(input, 'the payload rendered its field').toBeTruthy()
    expect(focusIs(input!), 'the payload owns its landing: its field holds focus (the mutant: the frame overrides it)').toBe(true)
    expect(focusIs(frame()), 'the frame took no focus').toBe(false)
    host.unmount()
  })

  it('O2: mounted open (the immediate watcher road) — layer pushed, frame holds focus, close pops the layer at once and the leave removes the frame', async () => {
    const host = mount(
      {
        components: { TorSheet },
        data: () => ({ open: true, heard: [] as string[] }),
        template: `<div><TorSheet :open="open" back-name="Defects" label="Defects overview" @pane-keydown="heard.push('frame:' + $event.key)"><template #actions><button type="button" class="tor-btn ghost small" data-testid="next">Next</button></template><p class="payload">The overview</p></TorSheet></div>`,
      },
      { attachTo: document.body },
    )
    await flushPromises()
    await flushPromises()
    expect(openLayers(), 'the mount-open road pushed its modal layer').toHaveLength(1)
    expect(root(), 'the layer root exists').not.toBeNull()
    expect(frame(), 'the frame mounted with the open').toBeTruthy()
    expect(focusIs(frame()), 'the frame holds focus on mount-open (the mutant, immediate or landing dropped: frame lacks focus)').toBe(true)
    expect(focusIs(root()), 'the layer root does not hold focus').toBe(false)

    ;(host.vm as unknown as { open: boolean }).open = false
    await flushPromises()
    expect(openLayers(), 'closing pops the layer at once').toHaveLength(0)
    await waitForFact('the sheet leave ends and the frame unmounts', () => {
      expect(frame()).toBeNull()
    })
    host.unmount()
  })
})
