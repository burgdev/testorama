/* eslint-disable vue/one-component-per-file -- inline one-off test hosts: each case mounts its own tiny host component, a helper file per host would only hide the case from its assertions */
/**
 * The S-N primitives' law tests (add-design-system S-N, DESIGN.md
 * §7.3–§7.5): TorDialog's layer registration + dirty ask + focus
 * contract, the S2 popover-containment test REPEATED through the real
 * TorDialog (task N.1), TorSheet's URL-backed layer + the DetailSheet
 * shim contract, TorFullscreen's fs layer + the dirty-discard replay
 * hook.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { routes } from '@/router/routes'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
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
  askTopDirtyLayer,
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

  it('registers a MODAL URL-BACKED layer; Esc emits close; the testids ride (the sheet contract)', async () => {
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

  it('THE SECOND-OPEN DEFECT (pre-existing, fixed 2026-11-26): a closed sheet never parks Naive\'s container on <body>, so the next open\'s inert recompute cannot mark it', async () => {
    // FOUND by the ds-followups evidence run and A/B'd at HEAD (the clean
    // selection sheet reproduces it there): closing nulled the teleport
    // target, NDrawer fell back to `body` and kept its container mounted
    // there; the NEXT open's `recomputeInert()` (inside pushLayer, before
    // the new target is set) marked that plain body child inert, and the
    // container then moved into the new layer root carrying the attribute
    // — the second open of ANY sheet was unclickable in a real browser.
    // jsdom has no inert EFFECT, so the ATTRIBUTE is the observable here,
    // and it is the whole mechanism.
    const parked = (): Element | null => document.body.querySelector(':scope > .n-drawer-container')
    const settle = (): Promise<void> => new Promise((r) => setTimeout(r, 30))

    // 1. the plain close (Esc → the host writes the URL)
    const clean = mountSheet()
    const openClean = async () => {
      await clean.find('[data-testid="open-btn"]').trigger('click')
      await flushPromises()
    }
    await openClean()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    await settle()
    expect(parked(), 'no drawer container parked on <body> between opens').toBeNull()
    await openClean()
    const container = document.querySelector('[data-tor-layer] .n-drawer-container')
    expect(container, 'the drawer teleported into its layer container').toBeTruthy()
    expect(container!.hasAttribute('inert'), 'the second open must not be inert').toBe(false)
    expect(document.querySelector('#app')!.hasAttribute('inert')).toBe(true) // the page behind still is
    clean.unmount()
    await settle()
    // (the REPLAY-OWED Discard path is pinned in the dirty-guard block below:
    // it parks nothing on <body> either)
  })

  it('a VIEW-STATE sheet is transient (Back closes it through the stack)', async () => {
    const host = mountSheet('view-state')
    await host.find('[data-testid="open-btn"]').trigger('click')
    await flushPromises()
    expect(openLayers().at(-1)!.urlBacked).toBe(false)
    host.unmount()
  })

  it('the direct sheet carries the same contract the DetailSheet shim used to forward (S7 deleted the shim)', async () => {
    const host = mount(
      {
        components: { TorSheet },
        template: `
        <div>
          <button type="button" data-testid="ds-open" @click="open = true">open</button>
          <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: the marker rides the tag line -->
          <TorSheet route-bound :open="open" title="Detail" @close="open = false">
            <template #actions><button type="button" data-testid="ds-act">act</button></template>
            <div data-testid="ds-body">payload</div>
          </TorSheet>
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

/** the dirty sheet's host — exactly how a real caller drives TorSheet:
 *  `close` is the host's URL write (counted), `dirty` is the guard, the
 *  payload holds the field the user was editing (options-API state so
 *  the test can flip it through setData) */
function mountDirtySheet(extra = '') {
  const onClose = vi.fn()
  const onDiscard = vi.fn()
  const host = mount(
    defineComponent({
      components: { TorSheet },
      data: () => ({ open: false, isDirty: false }),
      methods: {
        dirty(): boolean {
          return this.isDirty
        },
        closed(): void {
          onClose()
          this.open = false
        },
        discarded(): void {
          onDiscard()
        },
      },
      template: `
        <div>
          <button type="button" data-testid="open-btn" @click="open = true">open</button>
          <TorSheet url-key="sel" :open="open" title="Detail" :dirty="dirty" ${extra} @close="closed" @discard="discarded">
            <input data-testid="sheet-field">
          </TorSheet>
        </div>`,
    }),
    { attachTo: document.getElementById('app')! },
  )
  return { host, onClose, onDiscard }
}

describe('TorSheet — the dirty guard (the TorDialog contract ported, the ds follow-up)', () => {
  const escNow = (): KeyboardEvent => {
    const e = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(e)
    return e
  }
  const settle = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms))
  const ask = (): Element | null => document.querySelector('[data-testid="tor-sheet-ask"]')
  const isOpen = (host: ReturnType<typeof mountDirtySheet>['host']): boolean =>
    (host.vm as unknown as { open: boolean }).open
  async function openSheet(host: ReturnType<typeof mountDirtySheet>['host']): Promise<void> {
    await host.find('[data-testid="open-btn"]').trigger('click')
    await flushPromises()
  }
  async function goDirty(host: ReturnType<typeof mountDirtySheet>['host']): Promise<void> {
    host.setData({ isDirty: true })
    await flushPromises()
  }

  it('THE PIN: a real TorSheet with dirty content — Esc ASKS, never closes; Keep editing keeps it and gives focus back to the field; Discard closes through the host', async () => {
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    const field = document.querySelector<HTMLInputElement>('[data-testid="sheet-field"]')!
    field.focus()
    await goDirty(host)

    const e = escNow()
    await flushPromises()
    expect(e.defaultPrevented).toBe(true) // the ask IS the consumption of that Esc (L15)
    expect(ask()).toBeTruthy()
    expect(isOpen(host)).toBe(true) // never silently closed
    expect(onClose).not.toHaveBeenCalled()
    // focus lands on the SAFE action
    expect(document.activeElement).toBe(ask()!.querySelector('[data-ask-keep]'))

    // KEEP EDITING: the ask declines, the sheet stays, the user is back in their field
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    await nextTick()
    expect(ask()).toBeNull()
    expect(isOpen(host)).toBe(true)
    expect(onClose).not.toHaveBeenCalled()
    expect(document.activeElement).toBe(field)

    // ESC again re-shows the ask; DISCARD closes through the host (nothing
    // is owed: an Esc never blocked a traversal) and emits discard
    escNow()
    await flushPromises()
    expect(ask()).toBeTruthy()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(onDiscard).toHaveBeenCalledOnce()
    expect(onClose).toHaveBeenCalledOnce()
    expect(isOpen(host)).toBe(false)
    expect(openLayers()).toHaveLength(0) // the host's close popped the layer
    host.unmount()
  })

  it('a CLEAN sheet closes on the first Esc: no ask, the host\'s close at once', async () => {
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    escNow()
    await flushPromises()
    expect(ask()).toBeNull()
    expect(onClose).toHaveBeenCalledOnce()
    expect(onDiscard).not.toHaveBeenCalled()
    await settle()
    expect(openLayers()).toHaveLength(0)
    host.unmount()
  })

  it('the mask tap, the ← Back row and the bottom sheet\'s × all interpose the ask on a dirty sheet', async () => {
    const side = mountDirtySheet()
    await openSheet(side.host)
    await goDirty(side.host)
    // the MASK, first and ALONE (the fix round: the old order asked from the
    // Back row first, so a swallowed mask tap passed unnoticed): a genuine
    // tap is a click on the mask node — NDrawer's `mask-click` is the mask's
    // own click handler
    const mask = document.querySelector<HTMLElement>('.n-drawer-container .n-drawer-mask')!
    expect(mask).toBeTruthy()
    mask.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(ask()).toBeTruthy() // RED before the fix round: the tap was swallowed — a sheet's mask tap did nothing at all
    expect(side.onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    expect(ask()).toBeNull()
    // the ← Back row (the right placement)
    ;(document.querySelector<HTMLElement>('[data-testid="detail-sheet-back"]')!).click()
    await flushPromises()
    expect(ask()).toBeTruthy()
    expect(side.onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    side.host.unmount()
    await settle()

    // the bottom menu sheet's ×
    const bottom = mountDirtySheet('view-state placement="bottom"')
    await openSheet(bottom.host)
    await goDirty(bottom.host)
    ;(document.querySelector<HTMLElement>('.tor-sheet-x')!).click()
    await flushPromises()
    expect(ask()).toBeTruthy()
    expect(bottom.onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    bottom.host.unmount()
    await settle()
  })

  it('hardware BACK over a dirty URL-backed sheet: the Discard is closed BY THE REPLAY — no close emitted, the layer pops and the stack\'s discard hook fires', async () => {
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    // what the router binding does on Back: ask first, cancel the traversal
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    await flushPromises() // the ask renders on the next tick
    expect(ask()).toBeTruthy()
    expect(onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    expect(onDiscard).toHaveBeenCalledOnce()
    // §7.3: the traversal itself is what closes it — a host URL write here
    // would race the replay (never a push)
    expect(onClose).not.toHaveBeenCalled()
    expect(openLayers()).toHaveLength(0) // popped: popLayer fired...
    expect(hook).toHaveBeenCalledOnce() // ...the replay hook (settle, then go(delta))
    host.unmount()
    await settle()
  })

  it('hardware BACK over a dirty VIEW-STATE sheet owes nothing: the Discard IS the close — the host is told', async () => {
    const { host, onClose, onDiscard } = mountDirtySheet('view-state')
    await openSheet(host)
    await goDirty(host)
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: false })
    await flushPromises()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(onDiscard).toHaveBeenCalledOnce()
    expect(onClose).toHaveBeenCalledOnce() // the non-URL Discard is the close
    expect(openLayers()).toHaveLength(0)
    host.unmount()
  })

  it('a blocked FORWARD (the binding\'s askTopDirtyLayer(true)) is replay-owed exactly like a Back over the URL-backed sheet', async () => {
    // the hook is WIRED here: the owed pop path needs it (the fix round\'s
    // fallback turns an owed Discard with no hook into the host\'s close —
    // pinned in the fix-round block below)
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    expect(askTopDirtyLayer(true)).toBe(true)
    await flushPromises()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    expect(onDiscard).toHaveBeenCalledOnce()
    expect(onClose).not.toHaveBeenCalled()
    expect(openLayers()).toHaveLength(0)
    expect(hook).toHaveBeenCalledOnce() // the replay is what closes it
    host.unmount()
    await settle()
  })

  it('the replay-owed Discard parks nothing on <body>: the NEXT open is not inert (the second-open defect, part 2)', async () => {
    // the owed Discard pops the layer itself; the teleport target must
    // STILL stay on the popped root, or Naive's container parks on <body>
    // and the next open's recomputeInert() marks it (see the URL-backed
    // block's pin for the mechanism)
    const parked = (): Element | null => document.body.querySelector(':scope > .n-drawer-container')
    setDirtyDiscardHook(vi.fn()) // wired: the owed Discard pops the layer itself
    const { host } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    await flushPromises()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    expect(openLayers()).toHaveLength(0) // popped by the Discard (the hook fired) — not by a host close
    expect(parked()).toBeNull()
    // the replayed traversal lands: the URL drops the key, the host closes
    host.setData({ open: false, isDirty: false })
    await flushPromises()
    await settle()
    await openSheet(host) // the next open
    const container = document.querySelector('[data-tor-layer] .n-drawer-container')
    expect(container, 'the drawer teleported into its new layer container').toBeTruthy()
    expect(container!.hasAttribute('inert'), 'the next open must not be inert').toBe(false)
    host.unmount()
    await settle()
  })
})

describe('TorSheet — fix round 1 (the e9188f38 code review)', () => {
  const escNow = (): KeyboardEvent => {
    const e = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    window.dispatchEvent(e)
    return e
  }
  const settle = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms))
  const ask = (): Element | null => document.querySelector('[data-testid="tor-sheet-ask"]')
  const isOpen = (host: ReturnType<typeof mountDirtySheet>['host']): boolean =>
    (host.vm as unknown as { open: boolean }).open
  async function openSheet(host: ReturnType<typeof mountDirtySheet>['host']): Promise<void> {
    await host.find('[data-testid="open-btn"]').trigger('click')
    await flushPromises()
  }
  async function goDirty(host: ReturnType<typeof mountDirtySheet>['host']): Promise<void> {
    host.setData({ isDirty: true })
    await flushPromises()
  }

  it('THE P1 (the review\'s scenario, through the real TorSheet): hardware Back asks, ESC over the ask keeps the replay owed, Discard closes ONCE — by the replay, never a host close beside it', async () => {
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    // hardware Back: the stack asks and cancels the traversal (the binding records −1)
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    await flushPromises()
    expect(ask()).toBeTruthy()
    expect(document.activeElement).toBe(ask()!.querySelector('[data-ask-keep]'))
    // the natural way to dismiss an ask: Esc
    const e = escNow()
    await flushPromises()
    expect(e.defaultPrevented).toBe(true)
    expect(ask()).toBeTruthy() // still the same ask...
    expect(document.activeElement).toBe(ask()!.querySelector('[data-ask-keep]')) // ...still holding the focus contract
    expect(onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(onDiscard).toHaveBeenCalledOnce()
    // RED at e9188f38: the Esc had un-owed the ask, so the Discard emitted
    // `close` — the host\'s URL write — AND popLayer fired the replay hook:
    // two navigations for one Discard
    expect(onClose).not.toHaveBeenCalled()
    expect(hook).toHaveBeenCalledOnce() // exactly one replay
    expect(openLayers()).toHaveLength(0)
    host.unmount()
    await settle()
  })

  it('THE P1, the FORWARD branch, through the real TorSheet: askTopDirtyLayer(true), Esc, Discard — no host close, one replay', async () => {
    const hook = vi.fn()
    setDirtyDiscardHook(hook)
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    expect(askTopDirtyLayer(true)).toBe(true) // the binding\'s Forward branch
    await flushPromises()
    escNow()
    await flushPromises()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(onDiscard).toHaveBeenCalledOnce()
    expect(onClose).not.toHaveBeenCalled() // RED at e9188f38: emitted once
    expect(hook).toHaveBeenCalledOnce()
    expect(openLayers()).toHaveLength(0)
    host.unmount()
    await settle()
  })

  it('THE P2: `dirty` is read LIVE — a host that swaps its dirty function while the sheet is open is obeyed, by the ask and by the Back guard alike', async () => {
    // at e9188f38 the layer captured `props.dirty` ONCE at push: the host\'s
    // later function was ignored by the stack (the ask kept showing for a
    // sheet the host no longer called dirty; Back was still blocked)
    /** a host whose `dirty` is a swappable data property (`dirtyFn`) */
    const mountLive = (told: () => void) => {
      const live = mount(
        defineComponent({
          components: { TorSheet },
          data: () => ({ open: false, dirtyFn: null as (() => boolean) | null }),
          methods: {
            closed(): void {
              told()
              this.open = false
            },
          },
          template: `
        <div>
          <button type="button" data-testid="open-btn" @click="open = true">open</button>
          <TorSheet url-key="sel" :open="open" title="Detail" :dirty="dirtyFn" @close="closed">
            <input data-testid="sheet-field">
          </TorSheet>
        </div>`,
        }),
        { attachTo: document.getElementById('app')! },
      )
      return {
        host: live,
        vm: live.vm as unknown as { dirtyFn: (() => boolean) | null },
        openIt: async (): Promise<void> => {
          await live.find('[data-testid="open-btn"]').trigger('click')
          await flushPromises()
        },
      }
    }

    // dirty-capable at push, the host then stops calling it dirty
    const onClose = vi.fn()
    const a = mountLive(() => onClose())
    a.vm.dirtyFn = () => true
    await a.openIt()
    escNow()
    await flushPromises()
    expect(ask()).toBeTruthy() // the ask, as ever
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    // the host swaps the function: the sheet is no longer dirty by its word
    a.vm.dirtyFn = () => false
    await flushPromises()
    escNow()
    await flushPromises()
    expect(ask()).toBeNull()
    expect(onClose).toHaveBeenCalledOnce() // RED at e9188f38: the stale function still asked
    await settle()
    expect(openLayers()).toHaveLength(0)

    // the other direction, and the binding\'s Back guard: opened with NO
    // dirty declaration, the host then names one — Back must be blocked
    const b = mountLive(() => {})
    await b.openIt()
    b.vm.dirtyFn = () => true
    await flushPromises()
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true }) // RED at e9188f38: { handled: false } — the snapshot said "not dirty-capable"
    await flushPromises()
    expect(ask()).toBeTruthy()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    b.vm.dirtyFn = null
    b.host.unmount()
    await settle()
  })

  it('THE P2-3 RESTORE (normal motion): a closed sheet\'s popped root OUTLIVES the drawer\'s leave — the exit is on screen again, the LAYER gone at once', async () => {
    // Measured before the landing (d2ca8b2a): a closed sheet slid out
    // over ~200ms. At e9188f38 the root went with the pop (the second-open
    // fix parks the container on the popped root) and the sheet vanished
    // 22ms after the click: the exit played in a detached tree.
    const { host, onClose } = mountDirtySheet()
    await openSheet(host)
    const root = document.querySelector<HTMLElement>('[data-tor-layer="tor-sheet-right"]')!
    expect(root).toBeTruthy()
    const container = root.querySelector('.n-drawer-container')
    expect(container).toBeTruthy()
    escNow()
    await flushPromises()
    expect(onClose).toHaveBeenCalledOnce()
    expect(openLayers()).toHaveLength(0) // the LAYER is gone at once: Esc is free
    expect(root.isConnected).toBe(true) // RED at e9188f38: removed with the pop
    expect(root.querySelector('.n-drawer-container')).toBe(container) // the exit has somewhere to play
    expect(document.querySelector('#app')!.hasAttribute('inert')).toBe(false) // the page behind is interactive at once
    // the leave reports (jsdom at once; the cap is the backstop) → the root goes
    await vi.waitFor(() => expect(root.isConnected).toBe(false), { timeout: 900, interval: 20 })
    expect(document.querySelector('[data-tor-layer]')).toBeNull() // nothing lingers
    host.unmount()
    await settle()
  })

  it('THE P2-3 RESTORE (reduced motion): nothing plays — the root goes WITH the pop', async () => {
    // Not red at e9188f38 by construction (it never deferred); red without
    // the reduced-motion gate in closeLayer
    const real = window.matchMedia
    window.matchMedia = ((query: string) => ({ matches: /reduce/.test(query), media: query, onchange: null })) as unknown as typeof window.matchMedia
    try {
      const { host, onClose } = mountDirtySheet()
      await openSheet(host)
      const root = document.querySelector<HTMLElement>('[data-tor-layer="tor-sheet-right"]')!
      escNow()
      await flushPromises()
      expect(onClose).toHaveBeenCalledOnce()
      expect(openLayers()).toHaveLength(0)
      expect(root.isConnected).toBe(false) // at once: no exit under reduced motion
      host.unmount()
      await settle()
    } finally {
      window.matchMedia = real
    }
  })

  it('THE PATHS THE UI REVIEW COULD NOT DRIVE, through the ask: a mask tap and the bottom sheet\'s × each interpose the ask, and the Discard then closes through the host', async () => {
    // (the demo sheet is full-width, so no mask area; the bottom demo
    // has no guard) — both funnel through requestClose(), pinned here to
    // the end: the ask, then the Discard, then the host\'s close, once
    const side = mountDirtySheet()
    await openSheet(side.host)
    await goDirty(side.host)
    const mask = document.querySelector<HTMLElement>('.n-drawer-container .n-drawer-mask')!
    expect(mask).toBeTruthy()
    mask.dispatchEvent(new MouseEvent('click', { bubbles: true })) // the mask's own click handler is NDrawer's `mask-click`
    await flushPromises()
    expect(ask()).toBeTruthy() // the mask tap asked
    expect(side.onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(side.onDiscard).toHaveBeenCalledOnce()
    expect(side.onClose).toHaveBeenCalledOnce() // nothing owed: the Discard IS the close
    expect(openLayers()).toHaveLength(0)
    side.host.unmount()
    await settle()

    const bottom = mountDirtySheet('view-state placement="bottom"')
    await openSheet(bottom.host)
    await goDirty(bottom.host)
    ;(document.querySelector<HTMLElement>('.tor-sheet-x')!).click()
    await flushPromises()
    expect(ask()).toBeTruthy() // the × asked
    expect(bottom.onClose).not.toHaveBeenCalled()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(bottom.onDiscard).toHaveBeenCalledOnce()
    expect(bottom.onClose).toHaveBeenCalledOnce() // a view-state sheet owes nothing: the Discard IS the close
    expect(openLayers()).toHaveLength(0)
    bottom.host.unmount()
    await settle()
  })

  it('ONE FOCUS CONTRACT for both asks (found by the fix round\'s evidence run): a dialog the STACK asks — Esc — lands focus on Keep editing, and Keep editing returns it to the field', async () => {
    // measured live: the sheet moves focus to the safe action on every
    // path; the dialog did so only for its own × and mask (requestClose)
    // — the stack's onDirtyAsk showed the bar and left focus in the
    // field, and Keep editing then dropped focus to the panel
    const host = mount(
      defineComponent({
        components: { TorDialog },
        data: () => ({ open: false, isDirty: true }),
        methods: {
          dirty(): boolean {
            return this.isDirty
          },
        },
        template: `
        <div>
          <button type="button" data-testid="opener" @click="open = true">open</button>
          <TorDialog v-model:open="open" title="Edit" transient :dirty="dirty" data-testid="dlg">
            <input data-testid="dlg-field">
          </TorDialog>
        </div>`,
      }),
      { attachTo: document.getElementById('app')! },
    )
    await host.find('[data-testid="opener"]').trigger('click')
    await flushPromises()
    const field = document.querySelector<HTMLInputElement>('[data-testid="dlg-field"]')!
    field.focus()
    escNow() // the STACK asks (Esc), not the owner's ×
    await flushPromises()
    await nextTick()
    const dlgAsk = document.querySelector<HTMLElement>('[data-testid="tor-dialog-ask"]')
    expect(dlgAsk).toBeTruthy()
    expect(document.activeElement).toBe(dlgAsk!.querySelector('[data-ask-keep]')) // RED at e9188f38: focus stayed in the field
    ;(dlgAsk!.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    await nextTick()
    expect(document.activeElement).toBe(field) // RED at e9188f38: focus fell to the panel, not back to the field
    host.unmount()
    await settle()
  })

  it('THE P2 — the fallback wins (the master\'s ruling): an owed Discard with NO discard hook wired tells the host through `close` — never an on-screen sheet without a layer', async () => {
    // no setDirtyDiscardHook here: a standalone host. At e9188f38 the owed
    // Discard popped the layer and emitted nothing: nothing would ever
    // replay (no hook), so the host kept `open` true over a sheet that had
    // no layer — no Esc, no inert
    const { host, onClose, onDiscard } = mountDirtySheet()
    await openSheet(host)
    await goDirty(host)
    expect(closeTopForTraversal()).toEqual({ handled: true, replay: true })
    await flushPromises()
    ;(ask()!.querySelector<HTMLElement>('[data-ask-discard]')!).click()
    await flushPromises()
    await settle()
    expect(onDiscard).toHaveBeenCalledOnce()
    expect(onClose).toHaveBeenCalledOnce() // RED at e9188f38: the host was never told
    expect(isOpen(host)).toBe(false)
    expect(openLayers()).toHaveLength(0)
    // nothing on screen once the exit reported (the restored leave may
    // still be finishing in the lingering root — see the P2-3 pin)
    await vi.waitFor(() => expect(document.querySelector('[data-testid="detail-sheet"]')).toBeNull(), { timeout: 900, interval: 20 })
    expect(document.querySelector('[data-tor-layer]')).toBeNull()
    host.unmount()
    await settle()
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
