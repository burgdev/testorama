/**
 * The S-N primitives' law tests (add-design-system S-N, DESIGN.md
 * §7.3–§7.5): TorDialog's layer registration + dirty ask + focus
 * contract, the S2 popover-containment test REPEATED through the real
 * TorDialog (task N.1), TorSheet's URL-backed layer + the DetailSheet
 * shim contract, TorFullscreen's fs layer + the dirty-discard replay
 * hook.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import DetailSheet from '@/components/DetailSheet.vue'
import {
  ensureShellOutlets,
  hasModalLayer,
  layerOf,
  openLayers,
  popLayer,
  pushLayer,
  retakeLayer,
  setDirtyDiscardHook,
  setDirtyKeepHook,
  closeTopForTraversal,
} from '@/components/ui/layers'

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, 160))
  for (const l of [...openLayers()]) popLayer(l)
  setDirtyDiscardHook(null)
  setDirtyKeepHook(null)
  document.body.innerHTML = ''
})

/** a v-model host around TorDialog (the consumers' shape) */
function mountDialog(extra: Record<string, unknown> = {}) {
  const attrs = Object.entries(extra)
    .map(([k, v]) => (typeof v === 'string' ? `${k}="${v}"` : `:${k}="${JSON.stringify(v).replace(/"/g, '&quot;')}"`))
    .join(' ')
  const host = mount(
    {
      components: { TorDialog },
      template: `
        <div>
          <button type="button" data-testid="opener" @click="open = true">open</button>
          <TorDialog v-model:open="open" title="Test dialog" transient ${attrs}>
            <input data-testid="dlg-input" autofocus>
            <template #footer><button type="button" data-testid="dlg-cancel" @click="open = false">Cancel</button></template>
          </TorDialog>
        </div>`,
      data: () => ({ open: false }),
    },
    { attachTo: document.getElementById('app')! },
  )
  return host
}

async function openDialog(host: ReturnType<typeof mountDialog>) {
  await host.find('[data-testid="opener"]').trigger('click')
  await flushPromises()
}

describe('TorDialog — the layer contract', () => {
  it("opens a MODAL layer in its own container; NModal's trap/auto-focus are off", async () => {
    const host = mountDialog()
    await openDialog(host)
    expect(hasModalLayer()).toBe(true)
    const top = openLayers().at(-1)!
    expect(top.modal).toBe(true)
    expect(top.urlBacked).toBe(false) // dialogs are never URL-backed
    expect(document.querySelector(`[data-tor-layer="${top.id}"]`)).toBeTruthy()
    expect(document.querySelector('[data-testid="tor-dialog"]')).toBeTruthy()
    host.unmount()
  })

  it('Esc closes through the STACK (one owner), focus returns to the opener', async () => {
    const host = mountDialog()
    const openerEl = host.find<HTMLButtonElement>('[data-testid="opener"]').element as HTMLButtonElement
    openerEl.focus() // the browser reality: activating a control focuses it
    await host.find('[data-testid="opener"]').trigger('click')
    await flushPromises()
    const ev = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(ev)
    expect(ev.defaultPrevented).toBe(true) // the consumption contract
    await new Promise((r) => setTimeout(r, 150))
    await flushPromises()
    expect(openLayers()).toHaveLength(0)
    expect(document.activeElement).toBe(openerEl)
    host.unmount()
  })

  it('a dirty dialog asks INLINE on Esc — Keep editing stays, Discard closes and emits', async () => {
    const onDiscard = vi.fn()
    const host = mount(
      defineComponent({
        components: { TorDialog },
        data() {
          return { open: false, isDirty: false }
        },
        methods: {
          dirty(): boolean {
            return this.isDirty
          },
          discarded(): void {
            onDiscard()
          },
        },
        template: `
        <div>
          <button type="button" data-testid="opener" @click="open = true">open</button>
          <TorDialog v-model:open="open" title="Test dialog" transient :dirty="dirty" @discard="discarded">
            <input data-testid="dlg-input">
          </TorDialog>
        </div>`,
      }),
      { attachTo: document.getElementById('app')! },
    )
    await host.find('[data-testid="opener"]').trigger('click')
    await flushPromises()
    host.setData({ isDirty: true })
    await flushPromises()
    const ev = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(ev)
    await flushPromises()
    expect(document.querySelector('[data-testid="tor-dialog-ask"]')).toBeTruthy()
    expect(openLayers()).toHaveLength(1) // still open — never silently closed
    // KEEP EDITING: the ask declines, the dialog stays
    ;(document.querySelector('[data-ask-keep]') as HTMLElement).click()
    await flushPromises()
    expect(document.querySelector('[data-testid="tor-dialog-ask"]')).toBeNull()
    expect(openLayers()).toHaveLength(1)
    // ESC again (ask re-shows), then DISCARD: closes, emits discard
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    ;(document.querySelector('[data-ask-discard]') as HTMLElement).click()
    await new Promise((r) => setTimeout(r, 150))
    await flushPromises()
    expect(openLayers()).toHaveLength(0)
    expect(onDiscard).toHaveBeenCalledTimes(1)
    host.unmount()
  })

  it('THE S2 CONTAINMENT TEST through the real wrapper (task N.1): a popover inside the dialog is focusable, not inert', async () => {
    const host = mount(
      {
        components: { TorDialog, TorPopover },
        template: `
        <div>
          <button type="button" data-testid="opener" @click="open = true">open</button>
          <TorDialog v-model:open="open" title="Dialog with picker" transient>
            <div>
              <TorPopover v-model:open="pop" label="Picker">
                <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="pick-trigger">pick</button></template>
                <div data-testid="pick-panel"><button type="button" data-testid="pick-option">option 1</button></div>
              </TorPopover>
            </div>
          </TorDialog>
        </div>`,
        data: () => ({ open: false, pop: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.find('[data-testid="opener"]').trigger('click')
    await flushPromises()
    // the dialog teleports into its layer container — act through the DOM
    const pickTrigger = document.querySelector('[data-testid="pick-trigger"]') as HTMLElement
    expect(pickTrigger).toBeTruthy()
    pickTrigger.click()
    await flushPromises()
    const panel = document.querySelector('[data-testid="pick-panel"]') as HTMLElement
    expect(panel).toBeTruthy()
    // NOT inert: the picker's own container sits above the modal
    expect(panel.closest('[inert]')).toBeNull()
    // focusable and inside the dialog's layer scope (a CHILD of it)
    const btn = panel.querySelector('[data-testid="pick-option"]') as HTMLElement
    btn.focus()
    expect(document.activeElement).toBe(btn)
    expect(layerOf(btn)?.id).toBeTruthy()
    // the page behind IS inert (the modal containment, M3b)
    const app = document.getElementById('app')!
    expect(app.hasAttribute('inert')).toBe(true)
    host.unmount()
  })
})

describe('TorSheet — the URL-backed layer', () => {
  function mountSheet(extra = '') {
    return mount(
      {
        components: { TorSheet },
        template: `
        <div>
          <button type="button" data-testid="open-btn" @click="open = true">open</button>
          <TorSheet url-key="sel" :open="open" title="Detail" ${extra} @close="open = false">
            <div data-testid="sheet-body">payload</div>
          </TorSheet>
        </div>`,
        data: () => ({ open: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
  }

  it('registers a MODAL URL-BACKED layer; Esc emits close; the testids ride (the DetailSheet contract)', async () => {
    const host = mountSheet()
    await host.find('[data-testid="open-btn"]').trigger('click')
    await flushPromises()
    const top = openLayers().at(-1)!
    expect(top.modal).toBe(true)
    expect(top.urlBacked).toBe(true)
    expect(document.querySelector('[data-testid="detail-sheet"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="detail-sheet-back"]')).toBeTruthy()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    expect((host.vm as unknown as { open: boolean }).open).toBe(false)
    await new Promise((r) => setTimeout(r, 30))
    expect(openLayers()).toHaveLength(0)
    host.unmount()
  })

  it('a VIEW-STATE sheet is transient (Back closes it through the stack)', async () => {
    const host = mountSheet('view-state')
    await host.find('[data-testid="open-btn"]').trigger('click')
    await flushPromises()
    expect(openLayers().at(-1)!.urlBacked).toBe(false)
    host.unmount()
  })

  it('DetailSheet is the thin-wrapper shim over TorSheet (own HMR id; same contract)', async () => {
    expect(DetailSheet).not.toBe(TorSheet) // a REAL wrapper component, never a re-export
    const host = mount(
      {
        components: { DetailSheet },
        template: `
        <div>
          <button type="button" data-testid="ds-open" @click="open = true">open</button>
          <DetailSheet :open="open" title="Detail" @close="open = false">
            <template #actions><button type="button" data-testid="ds-act">act</button></template>
            <div data-testid="ds-body">payload</div>
          </DetailSheet>
        </div>`,
        data: () => ({ open: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.find('[data-testid="ds-open"]').trigger('click')
    await flushPromises()
    // the contract rides along: the testids, the actions slot, close
    expect(document.querySelector('[data-testid="detail-sheet"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="detail-sheet-back"]')).toBeTruthy()
    expect(document.querySelector('[data-testid="ds-act"]')).toBeTruthy()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    expect((host.vm as unknown as { open: boolean }).open).toBe(false)
    host.unmount()
  })
})

describe('TorFullscreen — the fs layer', () => {
  it('registers a MODAL URL-BACKED layer; the × emits close; focus lands on the panel', async () => {
    const host = mount(
      {
        components: { TorFullscreen },
        template: `
        <div>
          <button type="button" data-testid="fs-open" @click="open = true">open</button>
          <TorFullscreen url-key="fs" :open="open" title="Artifact" @close="open = false">
            <div data-testid="fs-body">the artifact</div>
          </TorFullscreen>
        </div>`,
        data: () => ({ open: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    await host.find('[data-testid="fs-open"]').trigger('click')
    await flushPromises()
    const top = openLayers().at(-1)!
    expect(top.modal).toBe(true)
    expect(top.urlBacked).toBe(true)
    const panel = document.querySelector('[data-testid="tor-fullscreen"]') as HTMLElement
    expect(panel).toBeTruthy()
    expect(document.activeElement).toBe(panel) // focus on open: the heading's panel
    ;(document.querySelector('[data-testid="tor-fullscreen-close"]') as HTMLElement).click()
    // the exit runs its FULL shrink (320ms — the slow motion token)
    // before the layer pops (the fix-round ruling: the pop waited
    // only the fast 120ms and cut the shrink to its first third)
    await new Promise((r) => setTimeout(r, 400))
    expect(openLayers()).toHaveLength(0)
    host.unmount()
  })

  it('THE GROW MATH (the fix round): the panel grows FROM THE ANCHOR — translate carries the anchor\'s own top-left corner', async () => {
    // capture an anchor rect off-centre (the review's mirror-point
    // repro: a bottom-right opener must grow from the bottom-right,
    // never from the mirrored top-left)
    const host = mount(
      {
        components: { TorFullscreen },
        template: `
        <div>
          <button type="button" data-testid="fs-open2" @click="open = true">open</button>
          <TorFullscreen url-key="fs" :open="open" title="Artifact" @close="open = false">
            <div>the artifact</div>
          </TorFullscreen>
        </div>`,
        data: () => ({ open: false }),
      },
      { attachTo: document.getElementById('app')! },
    )
    const { setPendingRect } = await import('@/components/ui/layers')
    const anchorRect = {
      left: 600,
      top: 400,
      width: 320,
      height: 200,
      right: 920,
      bottom: 600,
      x: 600,
      y: 400,
      toJSON: () => ({}),
    } as DOMRect
    setPendingRect(anchorRect)
    await host.find('[data-testid="fs-open2"]').trigger('click')
    await flushPromises()
    const panel = document.querySelector('[data-testid="tor-fullscreen"]') as HTMLElement
    expect(panel).toBeTruthy()
    // the from-style is the anchor's top-left + its scale (NOT the
    // negated centre delta — the mirror point)
    expect(panel.style.transform).toContain('translate(600px, 400px)')
    expect(panel.style.transformOrigin).toBe('top left')
    host.unmount()
  })
})

describe('the dirty-discard replay hook (§7.3, the S-N layers extension)', () => {
  it('a layer that closes after its ask fires the hook; a declined ask never does', async () => {
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    const dirty = () => true
    const l = pushLayer({
      id: 'asked',
      dirty,
      onDirtyAsk: () => {},
      close: () => popLayer(l),
    })
    // the stack asks (Esc path)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    expect(hook).not.toHaveBeenCalled() // the ask alone never replays
    // DECLINE: no replay is owed
    const { resolveDirtyAsk } = await import('@/components/ui/layers')
    resolveDirtyAsk(l, 'keep')
    popLayer(l)
    expect(hook).not.toHaveBeenCalled()
    // ASK then DISCARD: the close fires the hook
    const l2 = pushLayer({
      id: 'asked2',
      dirty: () => true,
      onDirtyAsk: () => {},
      close: () => popLayer(l2),
    })
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    resolveDirtyAsk(l2, 'discard')
    popLayer(l2)
    expect(hook).toHaveBeenCalledTimes(1)
  })

  it('THE FIX-ROUND CROSS-CONTEXT RULE: Keep clears the blocked traversal; a ✕-initiated Discard never arms a replay', async () => {
    // the review's repro: dirty → Forward (blocked, ask) → Keep →
    // ✕ (its own ask) → Discard — the old adoption replayed the dead
    // go(+1) on close. Keep must clear the binding's blocked delta,
    // and a Discard whose ask was never armed by a traversal must
    // fire nothing.
    const discard = vi.fn()
    const keep = vi.fn()
    setDirtyDiscardHook(discard)
    setDirtyKeepHook(keep)
    const { resolveDirtyAsk } = await import('@/components/ui/layers')
    const l = pushLayer({
      id: 'keep-then-x',
      dirty: () => true,
      onDirtyAsk: () => {},
      close: () => popLayer(l),
    })
    // the traversal asks (the marked path — a blocked Forward)
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    resolveDirtyAsk(l, 'keep') // "Keep editing" — the traversal is declined
    expect(keep).toHaveBeenCalledTimes(1)
    // the owner's ✕ shows the same ask WITHOUT arming it; its Discard
    // adopts nothing — no replay hook fires on close
    resolveDirtyAsk(l, 'discard')
    popLayer(l)
    expect(discard).not.toHaveBeenCalled()
  })
})

describe('the stale-closeRequested retake (§7.3, the fix round)', () => {
  it('a cancelled exit un-arms the flag: a later Back closes the retaken layer', () => {
    let popped = false
    const l = pushLayer({
      id: 'retaken',
      close: () => {
        popped = true
        popLayer(l)
      },
    })
    // a traversal initiates the close, the owner's fade runs — then
    // the owner CANCELS and retakes the entry (TorPopover's re-click)
    expect(closeTopForTraversal().handled).toBe(true)
    expect(popped).toBe(true)
    // simulate the cancel: a stack-initiated close armed the flag and
    // the owner kept the entry — the stale-flag state (written the
    // same deliberate way TorPopover writes `opener`)
    const kept = pushLayer({
      id: 'kept',
      close: () => popLayer(kept),
    })
    ;(kept as unknown as { closeRequested?: boolean }).closeRequested = true
    // WITHOUT the retake a traversal skips the entry forever
    const probe = { ...closeTopForTraversal() }
    expect(probe.handled).toBe(false)
    retakeLayer(kept)
    expect(closeTopForTraversal().handled).toBe(true) // closable again
  })
})

describe('a real router ride (App-integration sanity)', () => {
  it('the styleguide route resolves (the harness the journeys walk)', async () => {
    const router: Router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/_styleguide?zen=1')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('styleguide')
  })
})
