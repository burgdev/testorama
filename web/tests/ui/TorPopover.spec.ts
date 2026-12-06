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
