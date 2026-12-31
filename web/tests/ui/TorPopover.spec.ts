/**
 * TorPopover's law tests (add-design-system S2, DESIGN.md §3.6 + §7.3):
 * the layer registration (its own non-modal container; a popover in a
 * modal layer teleports INTO that layer), the aria wiring through the
 * trigger slot, Esc + focus return, outside-pointerdown close, the
 * siblings-replace/children-nest rule, the route close (transient),
 * and the hover-click trigger's per-event mouse rule.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import { ensureShellOutlets, layerOf, openLayers, popLayer } from '@/components/ui/layers'

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  // the exit fade pops the layer at its END (120ms) — wait it out,
  // then FORCE-POP any straggler (a fade started under fake timers is
  // abandoned by useRealTimers and would leak into the next test)
  await new Promise((r) => setTimeout(r, 150))
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
  // A CELL RESTORES WHAT IT STUBS (test-strategy's standing law;
  // fix-popover-engine-retake, item 5 — the pin P9): five bare
  // `clientWidth` stubs of the shiftIntoView cells once stood past their
  // cells, and with one standing the engine's `isTabbable` turned its rect
  // check on and found NO tabbable in jsdom (K5's entry red); under three
  // shuffled seeds the file reded 13, 15 and 2 cells. jsdom lays nothing
  // out: the real value is 0, and anything else here is a stub that
  // outlived the cell that made it — red at THAT cell, in every cell order.
  expect(document.documentElement.clientWidth, 'P9: a cell restores what it stubs — a viewport stub outlived its cell').toBe(0)
})

interface Opts {
  props?: Record<string, unknown>
  content?: string
}

/** mount with a v-model host (the open state must loop back — the
 *  consumers' shape; the aria wiring rides the same binding) */
function mountPop({ props = {}, content = 'panel body' }: Opts = {}) {
  const attrs = Object.entries(props)
    .map(([k, v]) => (typeof v === 'string' ? `${k}="${v}"` : `:${k}="${JSON.stringify(v).replace(/"/g, '&quot;')}"`))
    .join(' ')
  const host = mount(
    {
      components: { TorPopover },
      template: `
        <div>
          <TorPopover v-model:open="open" label="Test popover" ${attrs}>
            <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="pop-trigger">trigger</button></template>
            <div data-testid="pop-content">${content}</div>
          </TorPopover>
        </div>`,
      data: () => ({ open: false }),
    },
    { attachTo: document.getElementById('app')! },
  )
  return host
}

/** the mounted TorPopover component (findComponent through the host) */
function pop(w: ReturnType<typeof mountPop>) {
  return w.findComponent(TorPopover)
}

async function settle(ms = 30): Promise<void> {
  await new Promise((r) => setTimeout(r, ms))
}

describe('TorPopover — open/close + the layer contract', () => {
  it('click opens: content teleports into its OWN [data-tor-layer] container in body', async () => {
    const host = mountPop()
    const w = pop(host)
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const content = document.querySelector('[data-testid="pop-content"]')
    expect(content).not.toBeNull()
    expect(content!.closest('[data-tor-layer]')!.getAttribute('data-tor-modal')).toBe('0')
    expect(w.emitted('update:open')?.at(-1)).toEqual([true])
    expect(openLayers()).toHaveLength(1)
    await host.get('[data-testid="pop-trigger"]').trigger('click') // toggle closed
    await settle(150)
    expect(w.emitted('update:open')?.at(-1)).toEqual([false])
    expect(openLayers()).toHaveLength(0)
  })

  it('the trigger carries the aria wiring: haspopup, expanded, controls', async () => {
    const w = mountPop({ props: { kind: 'menu' } })
    const trig = w.get('[data-testid="pop-trigger"]')
    expect(trig.attributes('aria-haspopup')).toBe('menu')
    expect(trig.attributes('aria-expanded')).toBe('false')
    await trig.trigger('click')
    await settle()
    expect(trig.attributes('aria-expanded')).toBe('true')
    const panelId = trig.attributes('aria-controls')!
    expect(document.getElementById(panelId)).not.toBeNull()
    expect(document.getElementById(panelId)!.getAttribute('role')).toBe('menu')
    expect(document.getElementById(panelId)!.getAttribute('aria-label')).toBe('Test popover')
  })

  it('pinned open moves focus into the panel', async () => {
    const host = mountPop()
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const panelId = host.get('[data-testid="pop-trigger"]').attributes('aria-controls')!
    expect(document.activeElement).toBe(document.getElementById(panelId))
  })

  it('Esc closes through the LAYER STACK (no local listener) and focus returns to the trigger', async () => {
    const host = mountPop()
    const w = pop(host)
    const trig = host.get('[data-testid="pop-trigger"]').element as HTMLButtonElement
    trig.focus()
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    expect(openLayers()).toHaveLength(1)
    const e = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(e)
    expect(e.defaultPrevented).toBe(true) // the stack consumed it
    await settle(150)
    expect(openLayers()).toHaveLength(0)
    expect(w.emitted('update:open')?.at(-1)).toEqual([false])
    expect(document.activeElement).toBe(trig) // focus returned to the opener
  })

  it('outside pointerdown closes; a pointerdown on the trigger or content does not', async () => {
    const host = mountPop()
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    // content: not outside
    document.querySelector('[data-testid="pop-content"]')!.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await settle()
    expect(openLayers()).toHaveLength(1)
    // outside: closes
    document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('the route close: closeTransient() closes it (the afterEach path)', async () => {
    const host = mountPop()
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    expect(openLayers()).toHaveLength(1)
    const { closeTransient } = await import('@/components/ui/layers')
    closeTransient()
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })
})

describe('TorPopover — siblings replace, children nest (§3.4)', () => {
  it('opening a second popover with the same parent closes the first', async () => {
    const host = mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <TorPopover v-model:open="a" label="A">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="ta">A</button></template>
              <div data-testid="ca">A body</div>
            </TorPopover>
            <TorPopover v-model:open="b" label="B">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="tb">B</button></template>
              <div data-testid="cb">B body</div>
            </TorPopover>
          </div>`,
        data: () => ({ a: false, b: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.get('[data-testid="ta"]').trigger('click')
    await settle()
    expect(document.querySelector('[data-testid="ca"]')).not.toBeNull()
    await host.get('[data-testid="tb"]').trigger('click')
    await settle(160) // A's 120ms exit passed
    expect(host.vm.$data as { a: boolean }).toMatchObject({ a: false }) // A closed
    expect(document.querySelector('[data-testid="cb"]')).not.toBeNull() // B open
    expect(openLayers()).toHaveLength(1)
    await host.get('[data-testid="tb"]').trigger('click')
    await settle(150)
  })

  it('a popover opened INSIDE another popover nests above it (parent stays open)', async () => {
    const host = mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <TorPopover v-model:open="outer" label="Outer">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="to">outer</button></template>
              <div data-testid="co">
                <TorPopover v-model:open="inner" label="Inner">
                  <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="ti">inner</button></template>
                  <div data-testid="ci">inner body</div>
                </TorPopover>
              </div>
            </TorPopover>
          </div>`,
        data: () => ({ outer: false, inner: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.get('[data-testid="to"]').trigger('click')
    await settle()
    // the inner trigger lives in the OUTER popover's TELEPORTED content
    // (a body-level layer container), not under the host's root
    ;(document.querySelector('[data-testid="ti"]') as HTMLButtonElement).click()
    await settle()
    expect(document.querySelector('[data-testid="ci"]')).not.toBeNull()
    expect(document.querySelector('[data-testid="co"]')).not.toBeNull()
    expect(openLayers()).toHaveLength(2)
    // the inner popover's parent IS the outer layer
    const innerLayer = openLayers()[1]!
    expect(innerLayer.parent?.id).toBe(openLayers()[0]!.id)
    // Esc closes ONLY the inner (top first, §7.3)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(160)
    expect(openLayers()).toHaveLength(1)
    expect(document.querySelector('[data-testid="co"]')).not.toBeNull()
  })
})

describe('TorPopover — the hover-click trigger (§3.4)', () => {
  it('opens on a MOUSE pointerenter after 300ms, closes 150ms after leaving (not pinned)', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop({ props: { trigger: 'hover-click' } })
      const trig = host.get('[data-testid="pop-trigger"]')
      await trig.trigger('pointerenter', { pointerType: 'mouse' })
      expect(openLayers()).toHaveLength(0) // not yet — the 300ms delay
      await vi.advanceTimersByTimeAsync(310)
      expect(openLayers()).toHaveLength(1)
      await trig.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(300) // 150ms grace + the 120ms exit fade, then the pop
      expect(openLayers()).toHaveLength(0)
    } finally {
      vi.useRealTimers()
    }
  })

  it('a touch pointerenter NEVER previews (per event, not per device)', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop({ props: { trigger: 'hover-click' } })
      await host.get('[data-testid="pop-trigger"]').trigger('pointerenter', { pointerType: 'touch' })
      await vi.advanceTimersByTimeAsync(400)
      expect(openLayers()).toHaveLength(0)
    } finally {
      vi.useRealTimers()
    }
  })

  it('click PINS: the pointerleave grace no longer closes', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop({ props: { trigger: 'hover-click' } })
      const trig = host.get('[data-testid="pop-trigger"]')
      await trig.trigger('click')
      await vi.advanceTimersByTimeAsync(10)
      expect(openLayers()).toHaveLength(1)
      await trig.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(200)
      expect(openLayers()).toHaveLength(1) // pinned stays
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('TorPopover — the visualViewport rule (§3.6)', () => {
  it('a WIDTH change closes; a height-only change repositions (dispatches resize) and stays open', async () => {
    // jsdom has no visualViewport: install a stub the component reads
    const listeners = new Set<() => void>()
    const vv = {
      width: 1280,
      scale: 1,
      addEventListener: (_: string, fn: () => void) => listeners.add(fn),
      removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
    }
    Object.defineProperty(window, 'visualViewport', { value: vv, configurable: true })
    const resizeSpy = vi.spyOn(window, 'dispatchEvent')
    try {
      const w = mountPop()
      await w.get('[data-testid="pop-trigger"]').trigger('click')
      await settle()
      expect(openLayers()).toHaveLength(1)
      // height-only: reposition, stay open
      ;(window.visualViewport as unknown as { width: number }).width = 1280
      for (const fn of listeners) fn()
      await settle()
      expect(openLayers()).toHaveLength(1)
      expect(resizeSpy).toHaveBeenCalledWith(expect.objectContaining({ type: 'resize' }))
      // width change: close
      ;(window.visualViewport as unknown as { width: number }).width = 420
      for (const fn of listeners) fn()
      await settle(150)
      expect(openLayers()).toHaveLength(0)
    } finally {
      resizeSpy.mockRestore()
      delete (window as { visualViewport?: unknown }).visualViewport
    }
  })
})

describe('TorPopover — the review fix round (nested containment, pin, one listener, the exit fade)', () => {
  it('a popover inside a MODAL layer: a pointerdown INSIDE its panel does not close it (the option-click case)', async () => {
    const { pushLayer, popLayer } = await import('@/components/ui/layers')
    const modal = pushLayer({ id: 'm-opt', modal: true, close: () => popLayer(modal) })
    const host = mountPop({ content: '<button data-testid="panel-option">opt 1</button>' })
    modal.root.appendChild(host.element) // the trigger host inside the modal layer
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    // M3a (amended): the panel renders in the popover's OWN container — never the modal's
    const panel = document.querySelector('[data-testid="pop-content"]')!
    const ownLayer = panel.closest('[data-tor-layer]')!
    expect(ownLayer.getAttribute('data-tor-layer')).not.toBe('m-opt')
    expect(openLayers()[1]!.parent?.id).toBe('m-opt') // ...but it IS the modal's child
    // the option click lands: pointerdown INSIDE the panel, then the click
    const opt = document.querySelector('[data-testid="panel-option"]')!
    opt.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await settle()
    expect(document.querySelector('[data-testid="pop-content"]')).not.toBeNull() // still open — the DOM did not die mid-click
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle(150)
    popLayer(modal)
  })

  it('THREE levels nest with the right parents; a click inside level 3 leaves all three open', async () => {
    mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <TorPopover v-model:open="a" label="A">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="ta">A</button></template>
              <div data-testid="ca">
                <TorPopover v-model:open="b" label="B">
                  <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="tb">B</button></template>
                  <div data-testid="cb">
                    <TorPopover v-model:open="c" label="C">
                      <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="tc">C</button></template>
                      <div data-testid="cc"><button data-testid="deep-option">deep option</button></div>
                    </TorPopover>
                  </div>
                </TorPopover>
              </div>
            </TorPopover>
          </div>`,
        data: () => ({ a: false, b: false, c: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    ;(document.querySelector('[data-testid="ta"]') as HTMLButtonElement).click()
    await settle()
    ;(document.querySelector('[data-testid="tb"]') as HTMLButtonElement).click()
    await settle()
    ;(document.querySelector('[data-testid="tc"]') as HTMLButtonElement).click()
    await settle()
    expect(openLayers()).toHaveLength(3)
    // the parents are the LAYER BELOW, not the layer two down (the level-3 mis-parent bug)
    expect(openLayers()[1]!.parent?.id).toBe(openLayers()[0]!.id)
    expect(openLayers()[2]!.parent?.id).toBe(openLayers()[1]!.id)
    // a click inside the deepest panel keeps all three open (the middle is not sibling-closed)
    document.querySelector('[data-testid="deep-option"]')!.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await settle()
    expect(openLayers()).toHaveLength(3)
    expect(document.querySelector('[data-testid="cb"]')).not.toBeNull()
    for (const l of [...openLayers()].reverse()) l.close()
    await settle(150)
  })

  it('Esc on a popover nested in a MODAL returns focus to its trigger, not <body>', async () => {
    const { pushLayer, popLayer } = await import('@/components/ui/layers')
    const modal = pushLayer({ id: 'm-esc', modal: true, close: () => popLayer(modal) })
    const host = mountPop()
    modal.root.appendChild(host.element)
    const trig = host.get('[data-testid="pop-trigger"]').element as HTMLButtonElement
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const panelId = trig.getAttribute('aria-controls')!
    expect(document.activeElement).toBe(document.getElementById(panelId)) // the pin focused the panel
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(160)
    expect(openLayers().map((l) => l.id)).toEqual(['m-esc']) // only the popover closed
    expect(document.activeElement).toBe(trig) // RED before the fix: <body>
    popLayer(modal)
  })

  it('a click during a hover PREVIEW pins it: a pointerleave after the click does not close', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop({ props: { trigger: 'hover-click' } })
      const trig = host.get('[data-testid="pop-trigger"]')
      await trig.trigger('pointerenter', { pointerType: 'mouse' })
      await vi.advanceTimersByTimeAsync(310) // the preview opens
      expect(openLayers()).toHaveLength(1)
      await trig.trigger('click') // the click PINS the preview
      await trig.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(300) // past the 150ms grace
      expect(openLayers()).toHaveLength(1) // RED before the fix: the preview was never pinned, it closed
    } finally {
      vi.useRealTimers()
    }
  })

  it('ONE document pointerdown listener while TWO popovers are open (the §3.6 one-listener law)', async () => {
    const addSpy = vi.spyOn(document, 'addEventListener')
    const removeSpy = vi.spyOn(document, 'removeEventListener')
    try {
      const host = mount(
        {
          components: { TorPopover },
          template: `
            <div>
              <TorPopover v-model:open="outer" label="Outer">
                <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="to">outer</button></template>
                <div data-testid="co">
                  <TorPopover v-model:open="inner" label="Inner">
                    <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="ti">inner</button></template>
                    <div data-testid="ci">inner body</div>
                  </TorPopover>
                </div>
              </TorPopover>
            </div>`,
          data: () => ({ outer: false, inner: false }),
        },
        { attachTo: document.getElementById('app')! },
      )
      await host.get('[data-testid="to"]').trigger('click')
      await settle()
      ;(document.querySelector('[data-testid="ti"]') as HTMLButtonElement).click()
      await settle()
      expect(openLayers()).toHaveLength(2)
      expect(addSpy.mock.calls.filter(([t]) => t === 'pointerdown')).toHaveLength(1) // RED before: one per instance
      for (const l of [...openLayers()].reverse()) l.close()
      await settle(150)
      expect(removeSpy.mock.calls.filter(([t]) => t === 'pointerdown')).toHaveLength(1) // gone again
    } finally {
      addSpy.mockRestore()
      removeSpy.mockRestore()
    }
  })

  it('the exit fade is real: the panel survives the 120ms fade in its container, then goes; a re-click during the fade cancels the close', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop()
      await host.get('[data-testid="pop-trigger"]').trigger('click')
      await vi.advanceTimersByTimeAsync(30)
      expect(openLayers()).toHaveLength(1)
      await host.get('[data-testid="pop-trigger"]').trigger('click') // close — the fade starts
      await vi.advanceTimersByTimeAsync(60) // mid-fade
      expect(document.querySelector('.tor-pop-closing')).not.toBeNull() // the panel is still mounted, fading
      expect(openLayers()).toHaveLength(1) // its layer is still in the stack
      await vi.advanceTimersByTimeAsync(80) // past the 120ms fade
      expect(document.querySelector('[data-testid="pop-content"]')).toBeNull() // gone
      expect(openLayers()).toHaveLength(0)

      // the swallowed re-click: close, re-click DURING the fade → the exit cancels, the popover stays
      await host.get('[data-testid="pop-trigger"]').trigger('click')
      await vi.advanceTimersByTimeAsync(30)
      await host.get('[data-testid="pop-trigger"]').trigger('click') // close
      await vi.advanceTimersByTimeAsync(60) // mid-fade
      await host.get('[data-testid="pop-trigger"]').trigger('click') // re-click — cancel the exit
      await vi.advanceTimersByTimeAsync(300)
      expect(openLayers()).toHaveLength(1) // still open — the re-click was not swallowed
      const w = pop(host)
      expect(w.emitted('update:open')?.at(-1)).toEqual([true])
      for (const l of [...openLayers()].reverse()) l.close()
      await vi.advanceTimersByTimeAsync(150)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('TorPopover — the close\'s start is told (fix-reader-visible-defects, R17)', () => {
  it('C14: `closing` is true when a close begins, false when the close has ended and when it is taken back', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop()
      const w = pop(host)
      const trigger = host.get('[data-testid="pop-trigger"]')
      const told = () => w.emitted('closing')?.map(([v]) => v) ?? []
      await trigger.trigger('click')
      await vi.advanceTimersByTimeAsync(30)
      expect(told(), 'an open tells nothing').toEqual([])
      await trigger.trigger('click') // close: told at once, the fade still to run
      expect(told()).toEqual([true])
      await vi.advanceTimersByTimeAsync(150)
      expect(told(), 'the close has ended').toEqual([true, false])
      await trigger.trigger('click')
      await vi.advanceTimersByTimeAsync(30)
      await trigger.trigger('click') // close
      await vi.advanceTimersByTimeAsync(60) // mid-fade
      await trigger.trigger('click') // taken back
      expect(told()).toEqual([true, false, true, false])
      await vi.advanceTimersByTimeAsync(300)
      expect(told(), 'the fade taken back tells no second end').toEqual([true, false, true, false])
      expect(openLayers()).toHaveLength(1)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('TorPopover — layerOf wiring', () => {
  it('a popover whose trigger sits in an open MODAL layer becomes that layer\'s child — the panel in its OWN container (M3a, amended)', async () => {
    const { pushLayer, popLayer } = await import('@/components/ui/layers')
    const modal = pushLayer({ id: 'modal-1', modal: true, close: () => popLayer(modal) })
    const host = mountPop()
    modal.root.appendChild(host.element) // the trigger host inside the modal layer
    const trig = host.get('[data-testid="pop-trigger"]').element
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const content = document.querySelector('[data-testid="pop-content"]')!
    // the panel renders in the POPOVER'S OWN container — never the
    // modal's (M3a amended: the own container is what the stack keys
    // on; the old same-container rule left it empty)
    const own = content.closest('[data-tor-layer]')!
    expect(own.getAttribute('data-tor-layer')).not.toBe('modal-1')
    expect(own.getAttribute('data-tor-modal')).toBe('0')
    // ...but the popover IS the modal's child, and the trigger sits in the modal's scope
    expect(layerOf(trig)?.id).toBe('modal-1')
    expect(openLayers()[1]!.parent?.id).toBe('modal-1')
    // the own container is NOT inert (the non-modal-above-top-modal exemption, M3b)
    expect(own.hasAttribute('inert')).toBe(false)
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle(150)
    popLayer(modal)
  })
})

// ── fix-web-followups, design 6: THE MERGED-LISTENER WARNING. A host that
// binds the trigger slot props AND its own listener for an event the
// primitive owns gets both merged by Vue into an array; naive-ui calls it
// as a function and the click throws before either handler runs (the dead
// tags menu). Dev builds warn ONCE per instance; production carries no
// check. ────────────────────────────────────────────────────────────────
describe('TorPopover — the merged-listener warning (fix-web-followups 6, dev builds only)', () => {
  let warn: ReturnType<typeof vi.spyOn>
  beforeEach(() => {
    warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
  })
  afterEach(() => {
    vi.unstubAllEnvs()
    warn.mockRestore()
  })

  /** the dead tags menu's shape: `v-bind="props"` AND the host's own
   *  listener for an event the slot props own */
  function mountDoubled({ trigger = 'click', disabled = false, own = 'click' }: { trigger?: 'click' | 'hover-click'; disabled?: boolean; own?: 'click' | 'pointerenter' } = {}) {
    return mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <TorPopover v-model:open="open" label="Test popover" trigger="${trigger}" :disabled="${disabled}">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="pop-trigger" @${own}="own">trigger</button></template>
              <div data-testid="pop-content">panel body</div>
            </TorPopover>
          </div>`,
        data: () => ({ open: false }),
        methods: { own() { /* the host's second handler */ } },
      },
      { attachTo: document.getElementById('app')! },
    )
  }

  it('a trigger that binds the slot props AND its own @click warns ONCE, naming the event; re-renders stay silent', async () => {
    const host = mountDoubled()
    await settle()
    expect(warn).toHaveBeenCalledTimes(1)
    const text = String(warn.mock.calls[0]?.[0])
    expect(text).toContain('"click"')
    // the cause and the fix, named
    expect(text).toContain('merges the two into an array')
    expect(text).toContain('Drop the host listener')
    // the host's trigger re-renders (the open state flips its aria wiring): no second warning
    await host.setData({ open: true })
    await settle()
    await host.setData({ open: false })
    await settle()
    expect(warn).toHaveBeenCalledTimes(1)
  })

  it('the bound props alone stay silent', async () => {
    mountPop()
    await settle()
    expect(warn).not.toHaveBeenCalled()
  })

  it('the dev flag stubbed off stays silent (production builds carry no check)', async () => {
    vi.stubEnv('DEV', false)
    mountDoubled()
    await settle()
    expect(warn).not.toHaveBeenCalled()
  })

  it('a hover-click trigger with its own @pointerenter warns once, naming it', async () => {
    mountDoubled({ trigger: 'hover-click', own: 'pointerenter' })
    await settle()
    expect(warn).toHaveBeenCalledTimes(1)
    expect(String(warn.mock.calls[0]?.[0])).toContain('"pointerenter"')
  })

  it('a disabled popover stays silent (it binds no handler)', async () => {
    mountDoubled({ disabled: true })
    await settle()
    expect(warn).not.toHaveBeenCalled()
  })
})

// ── fix-a11y-floors-and-popovers, design 1: THE TAB CONTRACT (R1 to R3;
// the clauses K1 to K7). A pinned popover is its trigger's next sibling
// for Tab and Shift+Tab: the pins P1 to P6, each with the mutant it
// reds named (design 8). Real focus moves (the elements are attached to
// the document), a real keydown dispatched on the focused element.
// ──────────────────────────────────────────────────────────────────────
describe('TorPopover — THE TAB CONTRACT (fix-a11y-floors-and-popovers, design 1: K1 to K7)', () => {
  const TWO = '<button type="button" data-testid="p1">one</button><button type="button" data-testid="p2">two</button>'

  /** the contract's fixture: a control BEFORE the trigger, the trigger,
   *  a control AFTER it, and a panel of tabbable controls (two by
   *  default). `own` binds the host's own keydown on the trigger (the
   *  MilestoneRowMenu shape); `after: false` removes the control after
   *  the trigger (the trigger is then its layer's last tabbable) */
  function mountContract(opts: { kind?: 'dialog' | 'menu' | 'listbox'; content?: string; after?: boolean; own?: string } = {}) {
    const { kind = 'dialog', content = TWO, after = true, own = '' } = opts
    return mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <button type="button" data-testid="before">before</button>
            <TorPopover v-model:open="open" label="Test popover" kind="${kind}">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="pop-trigger" ${own}>trigger</button></template>
              <div data-testid="pop-content">${content}</div>
            </TorPopover>
            <button v-if="${after}" type="button" data-testid="after">after</button>
          </div>`,
        data: () => ({ open: false }),
        methods: { own() { /* the host's own keydown, beside the slot props */ } },
      },
      { attachTo: document.getElementById('app')! },
    )
  }
  type Host = ReturnType<typeof mountContract>
  const el = (id: string): HTMLElement => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)!
  const panelOf = (host: Host): HTMLElement => document.getElementById(host.get('[data-testid="pop-trigger"]').attributes('aria-controls')!)!
  /** a real keydown on the element (bubbles, cancelable): what the
   *  browser hands the panel and the trigger */
  function key(target: HTMLElement, k: string, shift = false): KeyboardEvent {
    const e = new KeyboardEvent('keydown', { key: k, shiftKey: shift, bubbles: true, cancelable: true })
    target.dispatchEvent(e)
    return e
  }
  /** open by click: the pin moves focus into the panel (K2) */
  async function openByClick(host: Host): Promise<HTMLElement> {
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const panel = panelOf(host)
    expect(document.activeElement, 'K2: opening pinned moves focus into the panel').toBe(panel)
    return panel
  }

  // ── P1, K3: Tab out of the end ────────────────────────────────────────
  it('P1 (K3): Tab from the last control closes the popover and lands on the next tabbable after the trigger, never past the app', async () => {
    const host = mountContract()
    await openByClick(host)
    el('p2').focus()
    const e = key(el('p2'), 'Tab')
    expect(e.defaultPrevented, 'the panel owns this Tab').toBe(true)
    expect(document.activeElement).toBe(el('after'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
    expect(pop(host).emitted('update:open')?.at(-1)).toEqual([false])
  })

  it("P1 (K3): the trigger its layer's last tabbable, Tab out returns to the trigger", async () => {
    const host = mountContract({ after: false })
    await openByClick(host)
    el('p2').focus()
    key(el('p2'), 'Tab')
    expect(document.activeElement).toBe(el('pop-trigger'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('P1 (K3): a panel holding no tabbable: Tab from the panel itself leaves for the trigger\'s next tabbable', async () => {
    const host = mountContract({ content: '<p>just text</p>' })
    const panel = await openByClick(host)
    key(panel, 'Tab')
    expect(document.activeElement).toBe(el('after'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('P1 (K3): Tab from a non-tabbable child (a roving menu\'s item) leaves the menu (the ARIA menu pattern)', async () => {
    const host = mountContract({ kind: 'menu', content: '<button type="button" tabindex="-1" data-testid="m1" class="menu-item">Rename</button><button type="button" tabindex="-1" data-testid="m2" class="menu-item">Merge</button>' })
    await openByClick(host)
    el('m2').focus()
    key(el('m2'), 'Tab')
    expect(document.activeElement).toBe(el('after'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('P1: Tab between two panel controls stays inside (the browser\'s own walk is not intercepted); Tab from the panel itself enters its first control', async () => {
    const host = mountContract()
    const panel = await openByClick(host)
    expect(key(panel, 'Tab').defaultPrevented).toBe(false)
    el('p1').focus()
    expect(key(el('p1'), 'Tab').defaultPrevented).toBe(false)
    expect(document.activeElement).toBe(el('p1'))
    expect(openLayers()).toHaveLength(1)
  })

  // ── P2, K4: Shift+Tab out of the start ────────────────────────────────
  it('P2 (K4): Shift+Tab from the first control closes and returns to the trigger', async () => {
    const host = mountContract()
    await openByClick(host)
    el('p1').focus()
    expect(key(el('p1'), 'Tab', true).defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(el('pop-trigger'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('P2 (K4): Shift+Tab from a panel holding none returns to the trigger', async () => {
    const host = mountContract({ content: '<p>just text</p>' })
    const panel = await openByClick(host)
    key(panel, 'Tab', true)
    expect(document.activeElement).toBe(el('pop-trigger'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('P2: Shift+Tab from the second control stays inside (not intercepted)', async () => {
    const host = mountContract()
    await openByClick(host)
    el('p2').focus()
    expect(key(el('p2'), 'Tab', true).defaultPrevented).toBe(false)
    expect(openLayers()).toHaveLength(1)
  })

  // ── P3, K5: Tab from the trigger ───────────────────────────────────────
  it('P3 (K5): Tab from the trigger of an open dialog enters the panel\'s first control; Shift+Tab from the trigger is never intercepted', async () => {
    const host = mountContract()
    await openByClick(host)
    el('pop-trigger').focus() // a refocused trigger (a host that opened it by v-model)
    expect(key(el('pop-trigger'), 'Tab').defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(el('p1'))
    el('pop-trigger').focus()
    const back = key(el('pop-trigger'), 'Tab', true)
    expect(back.defaultPrevented).toBe(false)
  })

  it('P3 (K5): a menu enters too (its one tabbable, else the panel); a listbox\'s Tab is left to the field', async () => {
    const menu = mountContract({ kind: 'menu', content: '<p>nothing tabbable</p>' })
    const menuPanel = await openByClick(menu)
    el('pop-trigger').focus()
    key(el('pop-trigger'), 'Tab')
    expect(document.activeElement).toBe(menuPanel)
    for (const l of [...openLayers()].reverse()) l.close()
    await settle(150)
    // the menu's host leaves the document: `el('pop-trigger')` below must
    // name the LISTBOX's trigger, never the menu's (a closed one, which
    // never intercepts: the leg would pass vacuously)
    menu.unmount()

    const list = mountContract({ kind: 'listbox' })
    await openByClick(list)
    expect(document.querySelectorAll('[data-testid="pop-trigger"]'), 'one trigger in the document: the listbox\'s').toHaveLength(1)
    el('pop-trigger').focus()
    expect(key(el('pop-trigger'), 'Tab').defaultPrevented).toBe(false) // the browser's own Tab runs
    expect(document.activeElement).toBe(el('pop-trigger')) // jsdom walks nowhere; the point is: not intercepted
    list.unmount()
  })

  it('P3: a CLOSED popover\'s trigger never intercepts Tab', () => {
    mountContract()
    el('pop-trigger').focus()
    expect(key(el('pop-trigger'), 'Tab').defaultPrevented).toBe(false)
  })

  // ── P4, K6: focus leaving closes; a child and nothing keep it ─────────
  it('P4 (K6): focus moved from the panel to an outside control closes the popover and stays there', async () => {
    const host = mountContract()
    await openByClick(host)
    el('p1').focus()
    el('after').focus()
    await settle(150)
    expect(openLayers()).toHaveLength(0)
    expect(document.activeElement, 'the focus return clause never steals it back').toBe(el('after'))
  })

  it("P4 (K6): focus moved from a listbox's trigger elsewhere closes the list", async () => {
    const host = mountContract({ kind: 'listbox' })
    await openByClick(host)
    el('pop-trigger').focus() // a picker's field keeps focus while its list is open
    expect(openLayers()).toHaveLength(1)
    el('before').focus()
    await settle(150)
    expect(openLayers()).toHaveLength(0)
    expect(document.activeElement).toBe(el('before'))
  })

  it('P4 (K6): focus moved into a NESTED popover\'s panel keeps both open; Tab out of the child lands after ITS trigger, inside the parent', async () => {
    const host = mount(
      {
        components: { TorPopover },
        template: `
          <div>
            <button type="button" data-testid="before">before</button>
            <TorPopover v-model:open="outer" label="Outer">
              <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="to">outer</button></template>
              <div data-testid="co">
                <button type="button" data-testid="co-before">an outer control</button>
                <TorPopover v-model:open="inner" label="Inner">
                  <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="ti">inner</button></template>
                  <button type="button" data-testid="ci-btn">an inner control</button>
                </TorPopover>
                <button type="button" data-testid="co-after">the control after the inner trigger</button>
              </div>
            </TorPopover>
            <button type="button" data-testid="after">after</button>
          </div>`,
        data: () => ({ outer: false, inner: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.get('[data-testid="to"]').trigger('click')
    await settle()
    expect(openLayers()).toHaveLength(1)
    ;(document.querySelector('[data-testid="ti"]') as HTMLElement).click()
    await settle()
    expect(openLayers()).toHaveLength(2) // the inner pin moved focus into the child's panel: not a leave for the parent
    el('ci-btn').focus() // a control of the CHILD panel: still not a leave
    expect(openLayers()).toHaveLength(2)
    // K3 out of the child (its one control is its last): closes the child alone,
    // lands on the first tabbable after the child's trigger, inside the parent's panel
    expect(key(el('ci-btn'), 'Tab').defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(el('co-after'))
    await settle(150)
    expect(openLayers()).toHaveLength(1)
    expect(openLayers()[0]!.id).toBe(host.get('[data-testid="to"]').attributes('aria-controls'))
  })

  it("P4 (K6): focus moved inside this layer's container but outside the panel (Naive renders a nested select's menu in the popover body) keeps it open", async () => {
    const host = mountContract()
    await openByClick(host)
    // the shape Naive's useAdjustedTo produces inside a popover body: the menu teleports INTO the popover body element, outside .tor-pop
    const menu = document.createElement('div')
    menu.dataset.testid = 'naive-menu'
    const opt = document.createElement('div')
    opt.tabIndex = 0
    opt.dataset.testid = 'naive-option'
    menu.append(opt)
    openLayers()[0]!.root.append(menu)
    el('naive-option').focus()
    await settle()
    expect(openLayers()).toHaveLength(1)
    expect(document.activeElement).toBe(el('naive-option'))
  })

  it('P4 (K6): focus moving to NOTHING keeps it open (a blur to body, the window losing focus)', async () => {
    const host = mountContract()
    await openByClick(host)
    el('p1').focus()
    el('p1').blur()
    await settle(150)
    expect(openLayers()).toHaveLength(1)
  })

  it('P4: a hover PREVIEW is outside the contract (the preview focus law)', async () => {
    vi.useFakeTimers()
    try {
      const host = mountPop({ props: { trigger: 'hover-click' } })
      await host.get('[data-testid="pop-trigger"]').trigger('pointerenter', { pointerType: 'mouse' })
      await vi.advanceTimersByTimeAsync(310)
      expect(openLayers()).toHaveLength(1) // the preview, not pinned
      const trig = host.get('[data-testid="pop-trigger"]').element as HTMLButtonElement
      trig.focus()
      const panelId = trig.getAttribute('aria-controls')!
      expect(document.activeElement, 'a preview takes no focus').not.toBe(document.getElementById(panelId))
      expect(key(trig, 'Tab').defaultPrevented, 'K5 is the pinned popover\'s').toBe(false)
      trig.dispatchEvent(new FocusEvent('focusout', { relatedTarget: document.body }))
      await vi.advanceTimersByTimeAsync(150)
      expect(openLayers(), 'K6 is the pinned popover\'s').toHaveLength(1)
      for (const l of [...openLayers()].reverse()) l.close()
      await vi.advanceTimersByTimeAsync(150)
    } finally {
      vi.useRealTimers()
    }
  })

  // ── P5: a host's own keydown on the trigger composes ──────────────────
  it('P5: a host trigger with its own @keydown (the MilestoneRowMenu shape) keeps K5, and the dev probe stays silent', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    try {
      const host = mountContract({ own: '@keydown="own"' })
      await settle()
      expect(warn, 'no merged-listener warning: the Tab handler rides the element, never the slot props').not.toHaveBeenCalled()
      await openByClick(host)
      el('pop-trigger').focus()
      expect(key(el('pop-trigger'), 'Tab').defaultPrevented).toBe(true)
      expect(document.activeElement).toBe(el('p1'))
      expect(warn).not.toHaveBeenCalled()
    } finally {
      warn.mockRestore()
    }
  })

  // ── P6, K7: aria-modal belongs to the modal engines only ──────────────
  it('P6 (K7): no popover panel carries aria-modal; the dialog element of TorDialog, TorFullscreen and TorSheet each carries aria-modal="true"', async () => {
    const host = mountContract()
    const panel = await openByClick(host)
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.hasAttribute('aria-modal')).toBe(false)

    const dlg = mount(TorDialog, { props: { open: true, title: 'A dialog' }, slots: { default: 'x' }, attachTo: document.getElementById('app')! })
    await settle()
    const dialogEl = document.querySelector('[data-testid="tor-dialog"]')!
    expect(dialogEl.getAttribute('role')).toBe('dialog')
    expect(dialogEl.getAttribute('aria-modal')).toBe('true')
    dlg.unmount()

    const fs = mount(TorFullscreen, { props: { open: true, title: 'Artifact' }, slots: { default: '<div>chart</div>' }, attachTo: document.getElementById('app')! })
    await settle()
    const fsEl = document.querySelector('[data-testid="tor-fullscreen"]')!
    expect(fsEl.getAttribute('role')).toBe('dialog')
    expect(fsEl.getAttribute('aria-modal')).toBe('true')
    fs.unmount()

    const sheet = mount(
      { components: { TorSheet }, data: () => ({ open: true }), template: '<div><TorSheet :open="open" back-name="Back" label="The sheet" title="Details"><p class="payload">The payload</p></TorSheet></div>' },
      { attachTo: document.getElementById('app')! },
    )
    await settle()
    const sheetDialog = document.querySelector('.tor-sheet-bar')!.closest('[role="dialog"]')!
    expect(sheetDialog.getAttribute('aria-modal')).toBe('true')
    expect(sheetDialog.getAttribute('aria-label')).toBe('The sheet')
    sheet.unmount()
    await settle(150)
  })

  // ── fix-switcher-overflow-tab-trap, design 3 and 4: THE STEP ───────────
  // A scroller the platform focused (no tabindex, scrollable overflow) is a
  // step of the panel's Tab order. jsdom cannot focus a tabindex-less
  // element and lays nothing out: the keydown is dispatched ON the planted
  // scroller (what the platform's own Tab would have targeted) and the
  // scroll geometry is stubbed on it, the overflow declared inline.
  const SC = (attrs = '') => `<div data-testid="sc" style="overflow-y: auto" ${attrs}>rows</div>`
  const INPUT = '<input type="text" data-testid="in" />'
  const B1 = '<button type="button" data-testid="p1">one</button>'
  const B2 = '<button type="button" data-testid="p2">two</button>'
  /** stub the scroll geometry: overflowing by default, fitting on request */
  function geometry(id: string, fits = false): void {
    const sc = el(id)
    Object.defineProperty(sc, 'scrollHeight', { value: fits ? 100 : 400, configurable: true })
    Object.defineProperty(sc, 'clientHeight', { value: 100, configurable: true })
  }

  it('STEP (pin 3): a scroller between two controls is a step: Tab and Shift+Tab on it are not intercepted; the first button\'s Tab is not; the second\'s closes', async () => {
    const host = mountContract({ content: INPUT + SC() + B1 + B2 })
    await openByClick(host)
    geometry('sc')
    expect(key(el('sc'), 'Tab').defaultPrevented, 'Tab on the step: a control follows').toBe(false)
    expect(openLayers()).toHaveLength(1)
    expect(key(el('sc'), 'Tab', true).defaultPrevented, 'Shift+Tab on the step: a control precedes').toBe(false)
    expect(openLayers()).toHaveLength(1)
    el('p1').focus()
    expect(key(el('p1'), 'Tab').defaultPrevented).toBe(false)
    el('p2').focus()
    expect(key(el('p2'), 'Tab').defaultPrevented, 'the last control owns the edge').toBe(true)
    expect(document.activeElement).toBe(el('after'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('STEP (pin 4): a trailing step: Tab on it closes and lands after the trigger (K3); Shift+Tab with the input before is not intercepted', async () => {
    const host = mountContract({ content: INPUT + SC() })
    await openByClick(host)
    geometry('sc')
    expect(key(el('sc'), 'Tab', true).defaultPrevented).toBe(false)
    expect(openLayers()).toHaveLength(1)
    expect(key(el('sc'), 'Tab').defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(el('after'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('STEP (pin 4): a leading step: Tab on it is not intercepted; Shift+Tab closes on the trigger (K4)', async () => {
    const host = mountContract({ content: SC() + B1 + B2 })
    await openByClick(host)
    geometry('sc')
    expect(key(el('sc'), 'Tab').defaultPrevented).toBe(false)
    expect(openLayers()).toHaveLength(1)
    expect(key(el('sc'), 'Tab', true).defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(el('pop-trigger'))
    await settle(150)
    expect(openLayers()).toHaveLength(0)
  })

  it('STEP (pin 5): tabindex="-1" on the scroller, a fitting scroller and a roving menu\'s item all leave; tabindex="0" is a control', async () => {
    const neg = mountContract({ content: INPUT + SC('tabindex="-1"') + B1 })
    await openByClick(neg)
    geometry('sc')
    expect(key(el('sc'), 'Tab').defaultPrevented, 'an explicit -1 keeps the author\'s word: it leaves').toBe(true)
    await settle(150)
    neg.unmount()

    const fit = mountContract({ content: INPUT + SC() + B1 })
    await openByClick(fit)
    geometry('sc', true)
    expect(key(el('sc'), 'Tab').defaultPrevented, 'a fitting scroller is no step: it leaves').toBe(true)
    await settle(150)
    fit.unmount()

    const menu = mountContract({ kind: 'menu', content: '<button type="button" tabindex="-1" data-testid="m1" class="menu-item">Rename</button><button type="button" tabindex="-1" data-testid="m2" class="menu-item">Merge</button>' })
    await openByClick(menu)
    el('m1').focus()
    expect(key(el('m1'), 'Tab').defaultPrevented, 'a menu\'s item is no step').toBe(true)
    await settle(150)
    menu.unmount()

    const zero = mountContract({ content: SC('tabindex="0"') + B1 })
    await openByClick(zero)
    geometry('sc')
    el('sc').focus()
    expect(document.activeElement).toBe(el('sc'))
    expect(key(el('sc'), 'Tab').defaultPrevented, 'a tabindex="0" scroller is a control with a control after it').toBe(false)
    zero.unmount()
  })

  it('STEP (pin 6): a scroller before the first control is not the entry; one after the trigger, outside the panel, is not the landing', async () => {
    const host = mountContract({ content: SC() + B1 + B2 })
    await openByClick(host)
    geometry('sc')
    el('pop-trigger').focus()
    expect(key(el('pop-trigger'), 'Tab').defaultPrevented).toBe(true)
    expect(document.activeElement, 'K5 lands on the first control').toBe(el('p1'))
    // an overflowing scroller outside the panel, between the trigger and the control after it
    const outside = document.createElement('div')
    outside.setAttribute('data-testid', 'outside-sc')
    outside.style.overflowY = 'auto'
    Object.defineProperty(outside, 'scrollHeight', { value: 400, configurable: true })
    Object.defineProperty(outside, 'clientHeight', { value: 100, configurable: true })
    el('after').before(outside)
    el('p2').focus()
    key(el('p2'), 'Tab')
    expect(document.activeElement, 'the landing is the first control, the scroller skipped').toBe(el('after'))
    await settle(150)
    outside.remove()
  })
})

// ── shiftIntoView (improve-dashboards-2 R6.3, fix round 2; fix-popover-
// wrapper-overhang; fix-popover-engine-retake, item 4): the WRAPPER (vueuc's
// `.v-binder-follower-content`) takes the shift and the card rides it — the
// host passes the prop, never reaches for the card by class. The measure
// reads the CARD's box (a zero box retries), so these pins stub the card's
// rect to a placed 390 viewport and read the wrapper's `translate`; the
// card's own reads ''. The journeys pin the page's width on the real hosts.
// The helpers are the file's: both shiftIntoView describes read them.
const wrapperOf = (card: HTMLElement): HTMLElement => card.closest<HTMLElement>('.v-binder-follower-content')!
const rafTick = () => new Promise((r) => requestAnimationFrame(() => r(null)))

/** THE ROOM of a shiftIntoView cell: jsdom lays nothing out (every rect is
 *  0), so the viewport's width is stubbed for the cell's body ALONE and
 *  restored before the cell ends, in a `finally` (test-strategy's standing
 *  law — a cell restores what it stubs; fix-popover-engine-retake, item 5,
 *  the pin P9: the five bare stubs of the first describe's cells once stood
 *  past them, and with one standing the engine's `isTabbable` found no
 *  tabbable in jsdom; the file's afterEach reads the real 0 after every
 *  cell). */
async function withRoom<T>(width: number, body: () => Promise<T>): Promise<T> {
  const room = vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(width)
  try {
    return await body()
  } finally {
    room.mockRestore()
  }
}

function stubBox(card: HTMLElement, left: number, right: number): void {
  // the stub is the card's UN-shifted box: a real box moves with the
  // wrapper's translate (the read parks the wrapper), so the stub does too
  vi.spyOn(card, 'getBoundingClientRect').mockImplementation(() => {
    const t = parseFloat(wrapperOf(card).style.translate) || 0
    return { left: left + t, right: right + t, top: 0, bottom: 40, width: right - left, height: 40, x: left + t, y: 0 } as DOMRect
  })
}

async function openCard(props: Record<string, unknown>): Promise<{ host: ReturnType<typeof mountPop>; card: HTMLElement }> {
  const host = mountPop({ props })
  await host.find('[data-testid="pop-trigger"]').trigger('click')
  await settle()
  const card = document.querySelector<HTMLElement>('.tor-pop')!
  expect(card, 'the card mounts with the open').toBeTruthy()
  return { host, card }
}

describe('TorPopover — shiftIntoView, the wrapper shifts and the card rides it (fix-popover-wrapper-overhang)', () => {
  it('with the prop, a card whose right runs past the viewport takes a negative translate into the 8px gutter', () => withRoom(390, async () => {
    const { host, card } = await openCard({ shiftIntoView: true })
    stubBox(card, 100, 474) // the re-check N1's runs-list card: 84px past 390
    await rafTick()
    await rafTick()
    expect(wrapperOf(card).style.translate, 'the wrapper shifted to its 8px gutter: 474 - (390 - 8) = 92 left, the right edge at 382').toBe('-92px 0')
    expect(card.style.translate, 'the card carries none of its own').toBe('')
    host.unmount()
  }))

  it('without the prop the card never shifts (the mutant: the translate dropped reds this)', () => withRoom(390, async () => {
    const { host, card } = await openCard({})
    stubBox(card, 100, 474)
    await rafTick()
    await rafTick()
    expect(wrapperOf(card).style.translate, 'no translate without the prop').toBe('')
    expect(card.style.translate).toBe('')
    host.unmount()
  }))

  it('a card wider than the room shifts right so its LEFT edge clears the gutter too', () => withRoom(390, async () => {
    const { host, card } = await openCard({ shiftIntoView: true })
    stubBox(card, -20, 354) // right already inside; the left edge hangs out
    await rafTick()
    await rafTick()
    expect(wrapperOf(card).style.translate, 'the left edge lifted to the gutter: 8 - (-20) = 28 right').toBe('28px 0')
    expect(card.style.translate, 'the card carries none of its own').toBe('')
    host.unmount()
  }))

  it('fix round 3 (the final review’s F3): the read binds on the FIRST placed frame and corrects the enter scale — a rect scaled 0.98 about the centre of the [100, 474] layout box reads its LAYOUT right edge (offsetWidth 374): the shift lands the 8px gutter exactly, never short by the scale’s inset', () => withRoom(390, async () => {
    const { host, card } = await openCard({ shiftIntoView: true })
    // tor-pop-in’s first frames: scale(0.98) about the centre (287) → [103.74, 470.26]
    stubBox(card, 103.74, 470.26)
    vi.spyOn(card, 'offsetWidth', 'get').mockReturnValue(374)
    await rafTick()
    await rafTick()
    expect(wrapperOf(card).style.translate, 'the layout right edge 474 - (390 - 8) = 92 left (the scaled rect alone would read 89)').toBe('-92px 0')
    expect(card.style.translate, 'the card carries none of its own').toBe('')
    host.unmount()
  }))

  it('fix round 3 (the final review’s F3): the wrapper’s shift is KEPT through the exit fade — a host closing through v-model fades the card where it stands, and the shift drops only at the unmount (the reset on the persisting wrapper)', () => withRoom(390, async () => {
    const host = mountPop({ props: { shiftIntoView: true } })
    await host.find('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const card = document.querySelector<HTMLElement>('.tor-pop')!
    expect(card, 'the card mounts with the open').toBeTruthy()
    const wrapper = wrapperOf(card) // held: the card's closest() is gone after the unmount
    stubBox(card, 100, 474)
    await rafTick()
    await rafTick()
    expect(wrapper.style.translate).toBe('-92px 0')
    // the host’s own close (v-model open → false, before the primitive’s fade): the exit starts
    ;(host.vm as unknown as { open: boolean }).open = false
    await settle(30) // mid-fade (the 120ms exit)
    const fading = document.querySelector<HTMLElement>('.tor-pop.tor-pop-closing')
    expect(fading, 'the card is still mounted, fading').not.toBeNull()
    expect(wrapperOf(fading!).style.translate, 'the closing wrapper keeps the shift through the exit').toBe('-92px 0')
    expect(fading!.style.translate).toBe('')
    await settle(150) // past the fade
    expect(document.querySelector('.tor-pop'), 'the card is gone').toBeNull()
    expect(wrapper.style.translate, 'the persisting wrapper is cleared at the unmount').toBe('')
    // the next open’s wrapper starts un-shifted, then measures its own
    await host.find('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const again = document.querySelector<HTMLElement>('.tor-pop')!
    expect(wrapperOf(again).style.translate, 'no stale shift on a fresh open').toBe('')
    for (const l of [...openLayers()]) l.close()
    await settle(150)
    host.unmount()
  }))
})

// ── fix-popover-engine-retake, item 4: THE READ IS NEVER SINGLE (design
// 5's pins P6 to P8; design 4). The first read's hazard: vueuc re-syncs the
// follower on fonts ready, on scroll and on resize, never on the CONTENT's
// own size, and the tip read the card's box once — a card that grew after
// the read kept the shift of its old box (measured on the page header's
// description popover with a 700px block appended after the open: the card
// at [824, 1550], the document widened to 1550 at 1440; a 14px growth at
// 390 left the left edge 2.8px past the gutter). THE RULING: while the
// panel is open the shift is read again whenever the card's box changes —
// (a) the card's own size, a size observer on the card; (b) the follower's
// re-placement, the wrapper's `transform` (vueuc's write at every sync) —
// and the engine's OWN writes (the park and the shift, both `translate`)
// never re-trigger the read: unfiltered, each read's two style writes are
// two mutation records and the observer chains in microtasks, never
// yielding a frame (so P8's cell bounds its read count: the mutant reds
// where it would hang). No re-read while closing (the card fades where it
// stands); the observers drop at the unmount; the arithmetic is unchanged.
// P6 and P7 are red on the tip; P8 is green there (0 reads after the
// settle) and red on its mutant. jsdom has no size observer of its own and
// the setup file's stand-in never calls back: a cell that delivers a
// growth installs one that does.
describe('TorPopover — P6/P7/P8 (fix-popover-engine-retake, item 4): the shift is read again while the panel is open', () => {
  /** a size observer the CELL fires: it records what the engine observes
   *  and delivers a notification on demand; restored with the cell */
  function fakeResizeObserver(): { observed: Element[]; fire: () => void; restore: () => void } {
    const prev = window.ResizeObserver
    const observed: Element[] = []
    const callbacks: ResizeObserverCallback[] = []
    class RO {
      constructor(cb: ResizeObserverCallback) {
        callbacks.push(cb)
      }
      observe(el: Element) {
        observed.push(el)
      }
      unobserve() {}
      disconnect() {}
    }
    window.ResizeObserver = RO as unknown as typeof ResizeObserver
    return {
      observed,
      fire: () => {
        for (const cb of [...callbacks]) cb([], {} as ResizeObserver)
      },
      restore: () => {
        window.ResizeObserver = prev
      },
    }
  }
  const box = (left: number, right: number): DOMRect =>
    ({ left, right, top: 0, bottom: 40, width: right - left, height: 40, x: left, y: 0 }) as DOMRect
  /** THE BOUND on the read count, in every cell's rect stub: the legit path
   *  reads the card twice at the open (the v-placement observer, then the
   *  frame fallback) and once per change after; a read past the bound
   *  THROWS, which ends a chain in microtasks where a thrown-away filter
   *  would never yield a frame (unbounded, the worker runs out of memory
   *  before any cell reports) and fails the cell on its count */
  const BOUND = 64
  function stubBounded(card: HTMLElement, boxOf: () => { left: number; right: number }): { reads: () => number } {
    let reads = 0
    vi.spyOn(card, 'getBoundingClientRect').mockImplementation(() => {
      reads += 1
      if (reads > BOUND) throw new Error(`the read chained past its bound of ${BOUND}: the engine's own writes re-triggered the read`)
      // the stub follows the wrapper's translate (the read parks it)
      const t = parseFloat(wrapperOf(card).style.translate) || 0
      const b = boxOf()
      return box(b.left + t, b.right + t)
    })
    return { reads: () => reads }
  }

  it("P6: the shift is read again on the card's growth — the stubbed box [100, 374] reads no shift (inside already); grown to [100, 474] with the size observer's callback fired: -92, inside the gutter (the proof is the CHANGE from none: a box grown past the room reads -92 too, the landed arithmetic running right first, then left)", () => withRoom(390, async () => {
    const ro = fakeResizeObserver()
    try {
      const { host, card } = await openCard({ shiftIntoView: true })
      let grown = false
      const rect = stubBounded(card, () => (grown ? { left: 100, right: 474 } : { left: 100, right: 374 })) // inside already
      await rafTick()
      await rafTick()
      expect(wrapperOf(card).style.translate, 'the first read: inside, no shift').toBe('')
      grown = true // the card grew 100 px AFTER the first read
      ro.fire()
      expect(wrapperOf(card).style.translate, 'read again: 474 - (390 - 8) = 92 left, the right edge at 382 (the mutant, the size observer dropped: no shift stands, the right edge 92 past the gutter)').toBe('-92px 0')
      expect(card.style.translate, 'the card carries none of its own').toBe('')
      expect(ro.observed, 'the engine observes the CARD while the panel is open').toContain(card)
      expect(rect.reads(), 'no chain: the reads stay inside the bound').toBeLessThanOrEqual(BOUND)
      host.unmount()
    } finally {
      ro.restore()
    }
  }))

  it("P7: the shift is read again on the follower's re-placement — the wrapper's transform rewritten (the follower moved the card 50 px right) with the stub following: the shift follows (the mutant, the placement observer dropped: the old shift stands)", () => withRoom(390, async () => {
    const { host, card } = await openCard({ shiftIntoView: true })
    let moved = 0
    const rect = stubBounded(card, () => ({ left: 100 + moved, right: 474 + moved }))
    await rafTick()
    await rafTick()
    const wrapper = wrapperOf(card)
    expect(wrapper.style.translate, 'the first read').toBe('-92px 0')
    // vueuc re-syncs the follower (a scroll, a resize, the fonts landing) and rewrites the wrapper's transform
    moved = 50
    wrapper.style.transform = 'translateX(1250px) translateY(318px) translateX(-100%)'
    await rafTick()
    expect(wrapper.style.translate, "read again on the re-placement: 524 - (390 - 8) = 142 left (the mutant: the old shift -92 stands)").toBe('-142px 0')
    expect(rect.reads(), 'no chain: the reads stay inside the bound').toBeLessThanOrEqual(BOUND)
    host.unmount()
  }))

  it("P8: the engine's own writes never re-trigger the read — after the settled first read, three frames add no rect read (the mutant, the filter dropped: the reads pass the cell's bound — the chain; unbounded, it never yields a frame)", () => withRoom(390, async () => {
    const { host, card } = await openCard({ shiftIntoView: true })
    const rect = stubBounded(card, () => ({ left: 100, right: 474 }))
    await rafTick()
    await rafTick()
    await settle(30)
    const settled = rect.reads()
    expect(wrapperOf(card).style.translate, 'the first read landed').toBe('-92px 0')
    expect(settled, 'the reads at the open stay inside the bound (the mutant: the chain runs to the bound and past it)').toBeLessThanOrEqual(BOUND)
    for (let i = 0; i < 3; i++) await rafTick()
    await settle(30)
    expect(rect.reads() - settled, 'three frames and a settle add no rect read').toBe(0)
    host.unmount()
  }))

  it('O1: no re-read while closing — a size change under the exit fade leaves the shift where it stands (design 4, hazard 4)', () => withRoom(390, async () => {
    const ro = fakeResizeObserver()
    try {
      const host = mountPop({ props: { shiftIntoView: true } })
      await host.get('[data-testid="pop-trigger"]').trigger('click')
      await settle()
      const card = document.querySelector<HTMLElement>('.tor-pop')!
      let grown = false
      const rect = stubBounded(card, () => (grown ? { left: 100, right: 474 } : { left: 100, right: 374 }))
      await rafTick()
      await rafTick()
      expect(wrapperOf(card).style.translate, 'the first read: inside, no shift').toBe('')
      ;(host.vm as unknown as { open: boolean }).open = false // the HOST's own close: the fade runs, the panel stays mounted
      await settle(30)
      expect(document.querySelector('.tor-pop-closing'), 'the fade runs').not.toBeNull()
      const before = rect.reads()
      grown = true // the content changes size UNDER the fade
      ro.fire()
      await rafTick()
      await settle(20)
      expect(wrapperOf(card).style.translate, 'no re-read under the fade: the card fades where it stands (the mutant, the guard dropped: the shift re-read, -92px 0)').toBe('')
      expect(rect.reads() - before, 'no rect read under the fade').toBe(0)
      await settle(150)
      expect(document.querySelector('.tor-pop'), 'the fade ended: the panel unmounted').toBeNull()
      host.unmount()
    } finally {
      ro.restore()
    }
  }))
})

// ── fix-popover-engine-retake, item 1: THE OPEN NEVER SCROLLS THE DOCUMENT
// (design 5's pins P1 and P2). THE CAUSE, read at the call: the engine queues
// its focus in `openNow` BEFORE the flush (its callback rides the flush
// promise) and vueuc's follower queues its own placement from a watcher
// INSIDE the flush, so the focus ran FIRST, on the UNPLACED panel (no
// `v-placement`; its rect at the end of the body), and a PLAIN focus scrolls
// a document that can scroll to it — measured before this change on the
// Settings General section: 467px at 390 with the panel off-screen above, at
// every width up to 1024. THE RULING: the engine's own focus on its panel
// carries `{ preventScroll: true }` at its three sites (the fresh open, a
// pin, a retake): the panel's room is the follower's (L38) and a scroll is
// never the engine's intent. K5's entry (`focusPanelStart`) keeps the plain
// focus: its panel is placed, and revealing a control below the fold of a
// tall panel is the browser's own Tab semantics. jsdom ignores the option (a
// cell that asserts the landing after nextTick is untouched), so these pins
// read the CALLS: a spy on `HTMLElement.prototype.focus` records every
// call's context and argument. Each pin's mutant is named (design 5).
describe("TorPopover — P1/P2 (fix-popover-engine-retake, item 1): the engine's own focus never scrolls the document", () => {
  type FocusCall = { el: HTMLElement; arg: unknown }
  /** the focus spy: every call's context and argument, the real call through */
  function spyFocus(): { calls: FocusCall[]; restore: () => void } {
    const calls: FocusCall[] = []
    const orig = HTMLElement.prototype.focus
    const spy = vi.spyOn(HTMLElement.prototype, 'focus').mockImplementation(function (this: HTMLElement, opts?: FocusOptions) {
      calls.push({ el: this, arg: opts })
      return orig.call(this, opts)
    })
    return { calls, restore: () => spy.mockRestore() }
  }
  const panelOf = (host: ReturnType<typeof mountPop>): HTMLElement =>
    document.getElementById(host.get('[data-testid="pop-trigger"]').attributes('aria-controls')!)!
  const onPanel = (calls: FocusCall[], panel: HTMLElement): FocusCall[] => calls.filter((c) => c.el === panel)

  it("P1: the engine's focus on its panel carries { preventScroll: true } at the fresh open, at a pin and at a retake", async () => {
    const focus = spyFocus()
    try {
      // (a) THE FRESH OPEN
      const host = mountPop()
      await host.get('[data-testid="pop-trigger"]').trigger('click')
      await settle()
      const panel = panelOf(host)
      const open = onPanel(focus.calls, panel)
      expect(open, 'K2: the open focused the panel').toHaveLength(1)
      expect(open[0]!.arg, 'the fresh open: the follower has not placed the panel yet').toEqual({ preventScroll: true })
      focus.calls.length = 0

      // (c) THE RETAKE: a close the ENGINE began (Escape), 30 ms into the fade, a trigger click
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
      await settle(30)
      expect(document.querySelector('.tor-pop-closing'), 'the fade runs').not.toBeNull()
      await host.get('[data-testid="pop-trigger"]').trigger('click') // the retake
      await settle()
      const retake = onPanel(focus.calls, panel)
      expect(retake, 'K2: the retake focused the panel again').toHaveLength(1)
      expect(retake[0]!.arg, 'the retake').toEqual({ preventScroll: true })
      for (const l of [...openLayers()].reverse()) l.close()
      await settle(150)
      host.unmount()
      focus.calls.length = 0

      // (b) THE PIN: a hover preview takes no focus; the click that pins it focuses the panel
      vi.useFakeTimers()
      try {
        const hover = mountPop({ props: { trigger: 'hover-click' } })
        await hover.get('[data-testid="pop-trigger"]').trigger('pointerenter', { pointerType: 'mouse' })
        await vi.advanceTimersByTimeAsync(310) // the preview opens
        const preview = panelOf(hover)
        expect(openLayers()).toHaveLength(1)
        expect(onPanel(focus.calls, preview), 'a preview takes no focus').toHaveLength(0)
        await hover.get('[data-testid="pop-trigger"]').trigger('click') // the click PINS the preview
        await vi.advanceTimersByTimeAsync(10)
        const pin = onPanel(focus.calls, preview)
        expect(pin, 'the pin focuses the panel').toHaveLength(1)
        expect(pin[0]!.arg, 'the pin').toEqual({ preventScroll: true })
        for (const l of [...openLayers()].reverse()) l.close()
        await vi.advanceTimersByTimeAsync(150)
        hover.unmount()
      } finally {
        vi.useRealTimers()
      }
    } finally {
      focus.restore()
    }
  })

  it("P2: K5's entry keeps the plain focus — the call whose context is the panel's first control carries no options", async () => {
    const focus = spyFocus()
    try {
      const host = mountPop({ content: '<button type="button" data-testid="first">first</button>' })
      await host.get('[data-testid="pop-trigger"]').trigger('click')
      await settle()
      const trig = host.get('[data-testid="pop-trigger"]').element as HTMLElement
      trig.focus() // a refocused trigger (a host that opened it by v-model)
      focus.calls.length = 0
      trig.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
      const first = document.querySelector<HTMLElement>('[data-testid="first"]')!
      expect(document.activeElement, 'K5: Tab from the trigger enters the first control').toBe(first)
      const entry = focus.calls.filter((c) => c.el === first)
      expect(entry, 'the entry focused the control once').toHaveLength(1)
      expect(entry[0]!.arg, "the browser's own Tab semantics on a placed panel: no options (the mutant: preventScroll added here)").toBeUndefined()
      for (const l of [...openLayers()].reverse()) l.close()
      await settle(150)
      host.unmount()
    } finally {
      focus.restore()
    }
  })
})

// ── fix-popover-engine-retake, item 2: THE RETAKE AFTER A HOST-BEGUN CLOSE
// REPORTS TO THE HOST (design 5's pins P3, P4, P5, P5b, P5c; design 2). A
// v-model host that closes its popover itself (a pick: `open.value = false`)
// and a trigger click inside the 120 ms exit: BEFORE, the retake restored
// the layer and never told the host — the host's `open` read false, the
// panel UNMOUNTED under the live layer, focus fell to the body, and the
// trigger's next click opened nothing (the ghost: measured before this
// change, five of five on the runs list's grouping picker). THE RULING: a
// retake after a close the HOST began reports `update:open` true ONCE, read
// from the prop at the retake (`if (!props.open) emit(...)`, however it came
// to read true); after a close the ENGINE began (Escape, Back, a route
// change, the trigger's own second click) it reports nothing — the host's
// `open` never left true, and a second true would run every listener again
// for no state change. The two roads the tip already served (P5, P5b) and
// the programmatic mid-fade open (P5c) are green on the tip and red on
// their mutants; P3 and P4 are red on the tip.
describe('TorPopover — P3/P4/P5/P5b/P5c (fix-popover-engine-retake, item 2): the retake after a host-begun close reports to the host', () => {
  const hostOpen = (host: ReturnType<typeof mountPop>) => (host.vm as unknown as { open: boolean })
  const panel = () => document.querySelector<HTMLElement>('.tor-pop')
  const content = () => document.querySelector('[data-testid="pop-content"]')
  const fading = () => document.querySelector('.tor-pop-closing')

  /** open by a click, settle: the panel up, the open's ONE true report */
  async function openOnce(host: ReturnType<typeof mountPop>): Promise<{ w: ReturnType<typeof pop>; trues: () => number }> {
    const w = pop(host)
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    expect(content(), 'the panel is up').not.toBeNull()
    expect(openLayers()).toHaveLength(1)
    const trues = () => (w.emitted('update:open') ?? []).filter((e) => e[0] === true).length
    expect(trues(), 'the open reports true once').toBe(1)
    return { w, trues }
  }
  /** the popover's posture after a retake that the host was told of */
  function expectRetaken(host: ReturnType<typeof mountPop>, where: string): void {
    expect(content(), `${where}: the panel is shown`).not.toBeNull()
    expect(fading(), `${where}: not closing`).toBeNull()
    expect(openLayers(), `${where}: one layer`).toHaveLength(1)
    expect(hostOpen(host).open, `${where}: the host's open reads true`).toBe(true)
    expect(document.activeElement, `${where}: K2 lands on the panel`).toBe(panel()!)
  }
  async function closeAll(host: ReturnType<typeof mountPop>): Promise<void> {
    for (const l of [...openLayers()].reverse()) l.close()
    await settle(150)
    host.unmount()
  }

  it("P3: the host closed itself (a pick), the trigger is re-clicked 30 ms into the fade, 200 ms on: the panel mounted, one layer, the host's open true, focus on the panel, update:open true reported once more", async () => {
    const host = mountPop()
    const { trues } = await openOnce(host)
    hostOpen(host).open = false // THE HOST's OWN CLOSE
    await settle(30)
    expect(fading(), 'the fade runs').not.toBeNull()
    await host.get('[data-testid="pop-trigger"]').trigger('click') // THE RETAKE
    await settle(200) // past the fade's span
    expectRetaken(host, 'after the retake')
    expect(trues(), "update:open true reported once more: the retake's report").toBe(2)
    await closeAll(host)
  })

  it("P4: the ghost never forms — after P3's retake the trigger's next click CLOSES (the fade ends: no panel, no layer), and the click after opens fresh on a NEW layer", async () => {
    const host = mountPop()
    const { w, trues } = await openOnce(host)
    hostOpen(host).open = false
    await settle(30)
    await host.get('[data-testid="pop-trigger"]').trigger('click') // the retake
    await settle(200)
    expectRetaken(host, 'after the retake')
    const retaken = openLayers()[0]!
    await host.get('[data-testid="pop-trigger"]').trigger('click') // THE NEXT CLICK closes
    await settle(150)
    expect(content(), 'the next click closed it: the panel is gone').toBeNull()
    expect(openLayers(), 'no layer stands').toHaveLength(0)
    expect(hostOpen(host).open, 'the host is told false').toBe(false)
    expect(w.emitted('update:open')?.at(-1)).toEqual([false])
    await host.get('[data-testid="pop-trigger"]').trigger('click') // the click after opens fresh
    await settle(30)
    expect(content(), 'the fresh open shows the panel').not.toBeNull()
    expect(openLayers()).toHaveLength(1)
    expect(openLayers()[0], 'a NEW layer').not.toBe(retaken)
    expect(retaken.closed, 'the retaken layer is gone').toBe(true)
    expect(trues()).toBe(3)
    await closeAll(host)
  })

  it("P5: a retake after an ENGINE-begun close (Escape, 30 ms, a trigger click) reports nothing: the count of true reports is the open's one", async () => {
    const host = mountPop()
    const { trues } = await openOnce(host)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(30)
    expect(fading(), 'the fade runs').not.toBeNull()
    expect(hostOpen(host).open, "the host's open never left true").toBe(true)
    await host.get('[data-testid="pop-trigger"]').trigger('click') // the retake
    await settle(200)
    expectRetaken(host, 'after the retake')
    expect(trues(), "the retake reports nothing: the host's open never left true (the mutant: always report — a second true)").toBe(1)
    await closeAll(host)
  })

  it("P5b: the trigger-begun road alike — the trigger's second click, 30 ms, a click: the panel stays and the count of true reports is one", async () => {
    const host = mountPop()
    const { trues } = await openOnce(host)
    await host.get('[data-testid="pop-trigger"]').trigger('click') // close through the trigger
    await settle(30)
    expect(fading(), 'the fade runs').not.toBeNull()
    await host.get('[data-testid="pop-trigger"]').trigger('click') // the retake
    await settle(200)
    expectRetaken(host, 'after the retake')
    expect(trues(), 'the retake reports nothing (the mutant: always report — a second true)').toBe(1)
    await closeAll(host)
  })

  it("P5c: a host that opens ITSELF inside the fade is told nothing — the host's open false, 30 ms, the host's own open true (no click), 200 ms: the panel mounted, one layer, the host's open true, and the count of true reports is the open's one", async () => {
    const host = mountPop()
    const { trues } = await openOnce(host)
    hostOpen(host).open = false // the host's own close
    await settle(30)
    expect(fading(), 'the fade runs').not.toBeNull()
    hostOpen(host).open = true // the host's OWN open inside the fade: reaches the retake through the watcher
    await settle(200)
    expectRetaken(host, 'after the programmatic retake')
    expect(trues(), 'told nothing new: its open already reads true (the mutant: a flag for who began the close, read instead of the prop — a second true)').toBe(1)
    await closeAll(host)
  })
})

// ── fix-popover-engine-retake, item 5: A CELL RESTORES WHAT IT STUBS (the
// pin P9). The five `clientWidth` stubs of the shiftIntoView cells above
// are restored in their own cells (`withRoom`'s `finally`) and the file's
// `afterEach` reads the real width after every cell. These two cells sit
// AFTER them, in the file's order, where the leak used to show: the first
// read 390 here, and under it the engine's `isTabbable` found no tabbable
// in jsdom (its rect check turned on), so K5's "Tab from the trigger enters
// the panel" landed on the panel, never on its control. The mutant — one
// restore dropped — reds at that cell through the afterEach, in every
// cell order (the shuffled-seed runs are the lane's own check, logged).
describe('TorPopover — P9 (fix-popover-engine-retake, item 5): a cell restores what it stubs', () => {
  it('P9: after the shiftIntoView cells the viewport reads its real jsdom width, 0 (their stubs died with them)', () => {
    expect(document.documentElement.clientWidth, 'the leaked 390 stub outlived its cell').toBe(0)
  })

  it("P9: the engine's isTabbable finds a tabbable after the shiftIntoView cells: Tab from the trigger enters the panel's first control (K5)", async () => {
    const host = mountPop()
    await host.get('[data-testid="pop-trigger"]').trigger('click')
    await settle()
    const panel = document.querySelector<HTMLElement>('.tor-pop')!
    const btn = document.createElement('button')
    btn.textContent = 'in panel'
    panel.append(btn)
    const trig = host.get('[data-testid="pop-trigger"]').element as HTMLElement
    trig.focus()
    const e = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    trig.dispatchEvent(e)
    expect(e.defaultPrevented, 'K5 owns this Tab').toBe(true)
    expect(document.activeElement, "Tab from the trigger enters the panel's control").toBe(btn)
    for (const l of [...openLayers()].reverse()) l.close()
    await settle(150)
    host.unmount()
  })
})
