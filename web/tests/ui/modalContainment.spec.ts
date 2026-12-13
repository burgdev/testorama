/**
 * The bare-modal-layer containment fixture (add-design-system task
 * 2.15, round-2 review M2): a modal layer opened DIRECTLY through
 * `ui/layers.ts` (TorDialog does not exist until S-N — that slice
 * repeats this test through the real wrapper):
 *  - a TorPopover whose trigger sits inside the modal layer renders
 *    INSIDE that layer's container, is focusable and NOT inert;
 *  - the background (#app) IS inert; the shell outlets are not;
 *  - a toast fired from inside the modal is rendered in #tor-toasts,
 *    announced by the polite region, and its action button carries
 *    tabindex="-1" while the modal is open (and loses it on close);
 *  - a copy from inside the modal announces into #tor-live (never
 *    inert) using the modal's layer as the fallback anchor root.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount as mountRaw, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import ToastStack from '@/components/ToastStack.vue'
import { ensureShellOutlets, openLayers, popLayer, pushLayer } from '@/components/ui/layers'
import { useToastStore } from '@/stores/toast'
import { drainToasts, piniaOf } from '../helpers/stableFact'

const copyMock = vi.fn(async (_t: string, _a: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({ copyText: (text: string, anchor: Element | null) => copyMock(text, anchor) }))

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
const mount = ((comp: Parameters<typeof mountRaw>[0], opts?: Parameters<typeof mountRaw>[1]) => {
  const existing = opts?.global?.plugins ?? []
  const plugins = existing.includes(pinia) ? existing : [...existing, pinia]
  const w = mountRaw(comp, { ...opts, global: { ...opts?.global, plugins } })
  mountedWrappers.push(w)
  return w
}) as typeof mountRaw

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  document.body.innerHTML = '<div id="app">app surface</div>'
  ensureShellOutlets()
  copyMock.mockClear()
})
afterEach(async () => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  for (const l of [...openLayers()]) l.close()
  // wait out the popover exit fade (the layer pops at its end), then
  // force-pop any straggler a fake-timer switch abandoned
  await settle(150)
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

async function settle(ms = 30): Promise<void> {
  await new Promise((r) => setTimeout(r, ms))
}

/** THE bare modal layer: the exact shape S-N's TorDialog will wrap —
 *  a body container from pushLayer({modal: true}) with a heading, a
 *  field, a popover trigger and a copyable id inside it */
function openBareModalLayer() {
  const modal = pushLayer({ id: 'bare-modal', modal: true, close: () => popLayer(modal) })
  modal.root.innerHTML = `
    <h2 tabindex="-1">Create token</h2>
    <input aria-label="Token name" />
  `
  return modal
}

describe('the bare modal layer (round-2 M2 fixture)', () => {
  it('inerts the background; a popover opened inside is IN the layer, focusable, not inert', async () => {
    const modal = openBareModalLayer()
    const app = document.getElementById('app')!

    // a TorPopover whose trigger lives inside the modal layer
    const host = mount(
      {
        components: { TorPopover },
        template: `
          <TorPopover v-model:open="open" label="Scope picker">
            <template #trigger="{ props }"><button v-bind="props" type="button" data-testid="m-trig">Scope…</button></template>
            <div data-testid="m-panel"><button type="button" data-testid="m-panel-btn">Full access</button></div>
          </TorPopover>`,
        data: () => ({ open: false }),
      },
      { attachTo: modal.root as HTMLElement },
    )
    await host.get('[data-testid="m-trig"]').trigger('click')
    await settle()

    const panel = document.querySelector('[data-testid="m-panel"]')!
    // in its OWN container (M3a amended: every popover gets its own —
    // the modal's child, but never teleported into the modal's
    // container), NOT inert, and focusable content is reachable
    const panelLayer = panel.closest('[data-tor-layer]')!
    expect(panelLayer.getAttribute('data-tor-layer')).not.toBe('bare-modal')
    expect(panelLayer.getAttribute('data-tor-modal')).toBe('0')
    // NOT inert, and focusable content is reachable
    expect(panelLayer.hasAttribute('inert')).toBe(false)
    const panelBtn = document.querySelector('[data-testid="m-panel-btn"]') as HTMLButtonElement
    panelBtn.focus()
    expect(document.activeElement).toBe(panelBtn)
    // the BACKGROUND is inert
    expect(app.hasAttribute('inert')).toBe(true)
    // the modal itself is not
    expect(modal.root.hasAttribute('inert')).toBe(false)

    await host.get('[data-testid="m-trig"]').trigger('click')
    await settle(150)
    popLayer(modal)
    expect(app.hasAttribute('inert')).toBe(false)
  })

  it('ToastStack ensures its own outlets at SETUP scope — a mount with NO pre-existing #tor-toasts works', async () => {
    document.body.innerHTML = '' // no outlets, no installLayers — the raw unit-test mount
    const stack = mount(ToastStack, { attachTo: document.body })
    await settle()
    const region = document.getElementById('tor-toasts')
    expect(region).not.toBeNull() // created during setup, BEFORE the Teleport resolved its target
    expect(document.getElementById('tor-live')).not.toBeNull()
    stack.unmount()
  })

  it('a toast fired from inside the modal: rendered in #tor-toasts, announced, action out of the tab order', async () => {
    const modal = openBareModalLayer()
    const stack = mount(ToastStack, { attachTo: document.body })
    const toasts = useToastStore(piniaOf(stack))
    toasts.success('Token created', { label: 'Copy', run: () => {} })
    await settle()

    const region = document.getElementById('tor-toasts')!
    const toast = region.querySelector('[data-testid="toast"]') as HTMLElement
    expect(toast).not.toBeNull()
    expect(region.hasAttribute('inert')).toBe(false) // outside the inert set
    const action = toast.querySelector('[data-testid="toast-action-copy"]') as HTMLButtonElement
    expect(action.getAttribute('tabindex')).toBe('-1') // while the modal is open
    const close = toast.querySelector('.toast-close') as HTMLButtonElement
    expect(close.getAttribute('tabindex')).toBe('-1')

    popLayer(modal)
    await settle()
    // the modal is gone: the flip is gone with it (the actionable toast
    // lives 8s — it is still rendered, back in the tab order)
    expect(action.isConnected).toBe(true)
    expect(action.getAttribute('tabindex')).toBeNull()
    stack.unmount()
  })

  it('a copy from inside the modal announces into #tor-live (never inert) and anchors in the layer', async () => {
    const modal = openBareModalLayer()
    const id = 'run_01M6VZA2NM02VB4BP69STV7QT7'
    const eid = mount(TorEntityId, {
      props: { kind: 'run', id, action: 'copy' },
      attachTo: modal.root as HTMLElement,
    })
    await eid.find('button').trigger('click')
    await settle()
    const [, anchor] = copyMock.mock.calls[0]!
    expect((anchor as HTMLElement).closest('[data-tor-layer]')!.getAttribute('data-tor-layer')).toBe('bare-modal')
    const live = document.getElementById('tor-live')!
    expect(live.textContent).toBe('Copied')
    expect(live.hasAttribute('inert')).toBe(false)
    popLayer(modal)
  })
})
