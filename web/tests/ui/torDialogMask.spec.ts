/* eslint-disable vue/one-component-per-file -- inline one-off test hosts (pre-existing at HEAD; the rule is new) */
/**
 * The TorDialog mask-tap oracle (fix-tordialog-mask, the ledgered S6b
 * finding): `onMaskClick`'s `layerOf(ev.target)` guard read the mask
 * as INSIDE the dialog's own layer container (the mask is part of the
 * layer's chrome), so genuine mask taps never closed anything. The
 * guard now tests the event TARGET against the mask node itself:
 *  - a closable dialog closes on a genuine mask tap — through the
 *    layer stack's pop, focus returning to the opener;
 *  - a dirty-guarded dialog interposes the inline ask (the reveal
 *    test's contract: the mask ASKS first, "Keep editing" declines);
 *  - an opted-out dialog (`:mask-closable="false"`) stays open;
 *  - a press inside a surface stacked ABOVE (the ds-nav-back-race
 *    lesson, the guard's other job) is not this dialog's mask tap —
 *    only the top dialog closes.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import { openLayers, popLayer } from '@/components/ui/layers'

/** the dialog's own mask node — scoped through the panel's modal
 *  container so a stacked dialog's mask can never be mistaken for
 *  this one's (the guard's own scoping, mirrored here) */
function maskOf(panel: Element | null): HTMLElement {
  const mask = panel?.closest('.n-modal-container')?.querySelector<HTMLElement>('.n-modal-mask')
  expect(mask, 'the mask renders inside the layer container').toBeTruthy()
  return mask!
}

/** a GENUINE mask tap: the evtd clickoutside trap fires on the
 *  document's mousedown→mouseup PAIR outside the panel (a bare
 *  `click()` never reaches it — Naive wires `on-mask-click` through
 *  the trap, not a click handler on the mask) */
function tapMask(mask: Element): void {
  mask.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
  mask.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }))
}

async function settle(ms = 30): Promise<void> {
  await new Promise((r) => setTimeout(r, ms))
}

/** the host: exactly how every real caller drives TorDialog — the
 *  v-model owns the close, the opener button is the focus-return
 *  target (the layer's `opener`) */
function hostWith(opts: { dirty?: () => boolean; maskClosable?: boolean } = {}) {
  return defineComponent({
    components: { TorDialog },
    setup() {
      const open = ref(false)
      return { open, ...opts }
    },
    template: `
      <button id="opener" type="button" @click="open = true">open</button>
      <TorDialog
        :open="open"
        title="Create token"
        :dirty="dirty"
        :mask-closable="maskClosable"
        data-testid="dlg"
        @update:open="(v) => (open = v)"
      >
        <input data-testid="dlg-field" autofocus />
      </TorDialog>
    `,
  })
}

async function openDialog() {
  const opener = document.querySelector<HTMLElement>('#opener')!
  opener.focus()
  opener.click()
  await flushPromises()
  const panel = document.querySelector<HTMLElement>('[data-testid="dlg"]')!
  expect(panel).toBeTruthy()
  expect(openLayers(), 'the modal layer registered').toHaveLength(1)
  return { opener, panel }
}

beforeEach(() => {
  document.body.innerHTML = '<div id="app">app surface</div>'
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await settle(150)
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

describe('TorDialog — the mask tap (the S6b fix)', () => {
  it('a closable dialog closes on a genuine mask tap: the layer pops, focus returns to the opener', async () => {
    const w = mount(hostWith(), { attachTo: document.body })
    await flushPromises()
    const { opener, panel } = await openDialog()

    // open moved focus inside (the autofocus field — the engine's
    // open contract, the thing the pop has to hand back from)
    expect(document.activeElement).toBe(document.querySelector('[data-testid="dlg-field"]'))

    tapMask(maskOf(panel))
    await flushPromises()
    // no ask interposed — this dialog is clean, the close is direct
    expect(document.querySelector('[data-testid="tor-dialog-ask"]')).toBeNull()

    // the 120ms exit fade owns the unmount + the pop (S6b's engine
    // contract: focus return and container removal land at its end)
    await settle(200)
    expect(document.querySelector('[data-testid="dlg"]')).toBeNull()
    expect(openLayers(), 'the layer popped').toHaveLength(0)
    expect(document.activeElement).toBe(opener)
    w.unmount()
  })

  it('a dirty-guarded dialog interposes the inline ask on the mask tap — Keep editing declines', async () => {
    const w = mount(hostWith({ dirty: () => true }), { attachTo: document.body })
    await flushPromises()
    const { panel } = await openDialog()

    tapMask(maskOf(panel))
    await flushPromises()

    // the reveal test's contract, mask edition: the ask shows, the
    // dialog does NOT close behind it, and focus moves onto the ask's
    // decline (the safest of the two verbs)
    const ask = document.querySelector<HTMLElement>('[data-testid="tor-dialog-ask"]')!
    expect(ask).toBeTruthy()
    expect(document.querySelector('[data-testid="dlg"]')).toBeTruthy()
    expect(document.activeElement).toBe(ask.querySelector('[data-ask-keep]'))

    ;(ask.querySelector<HTMLElement>('[data-ask-keep]')!).click()
    await flushPromises()
    expect(document.querySelector('[data-testid="tor-dialog-ask"]')).toBeNull()
    expect(document.querySelector('[data-testid="dlg"]'), 'declined — still open').toBeTruthy()
    expect(openLayers()).toHaveLength(1)

    await settle(200)
    expect(document.querySelector('[data-testid="dlg"]'), 'nothing closes late').toBeTruthy()
    w.unmount()
  })

  it('an opted-out dialog (:mask-closable="false") stays open on the mask tap', async () => {
    const w = mount(hostWith({ maskClosable: false }), { attachTo: document.body })
    await flushPromises()
    const { panel } = await openDialog()

    tapMask(maskOf(panel))
    await flushPromises()
    await settle(200)

    expect(document.querySelector('[data-testid="dlg"]'), 'inert — still open').toBeTruthy()
    expect(document.querySelector('[data-testid="tor-dialog-ask"]')).toBeNull()
    expect(openLayers()).toHaveLength(1)
    w.unmount()
  })

  it('a press on a STACKED dialog\'s mask is not the lower dialog\'s mask tap — only the top closes (ds-nav-back-race)', async () => {
    const TwoDialogs = defineComponent({
      components: { TorDialog },
      setup() {
        const one = ref(false)
        const two = ref(false)
        return { one, two }
      },
      template: `
        <button id="opener" type="button" @click="one = true">open one</button>
        <TorDialog :open="one" title="One" data-testid="dlg-one" @update:open="(v) => (one = v)">
          <button id="open-two" type="button" @click="two = true">open two</button>
        </TorDialog>
        <TorDialog :open="two" title="Two" data-testid="dlg-two" @update:open="(v) => (two = v)">
          <p data-testid="dlg-two-body">two</p>
        </TorDialog>
      `,
    })
    const w = mount(TwoDialogs, { attachTo: document.body })
    await flushPromises()
    const opener = document.querySelector<HTMLElement>('#opener')!
    opener.focus()
    opener.click()
    await flushPromises()
    // a real click focuses the button first (mousedown focus — jsdom's
    // click() does not), so two's layer records IT as the opener
    const openTwo = document.querySelector<HTMLElement>('#open-two')!
    openTwo.focus()
    openTwo.click()
    await flushPromises()
    expect(openLayers()).toHaveLength(2)

    // the tap lands on TWO's mask — which is outside one's panel, so
    // one's clickoutside ALSO fires: the target-vs-mask guard must
    // keep one open while two's own mask closes it
    tapMask(maskOf(document.querySelector('[data-testid="dlg-two"]')))
    await settle(200)

    expect(document.querySelector('[data-testid="dlg-two"]'), 'the top dialog closed').toBeNull()
    expect(document.querySelector('[data-testid="dlg-one"]'), 'the lower dialog stays').toBeTruthy()
    expect(openLayers()).toHaveLength(1)
    // two's pop returned focus to its opener — inside one
    expect(document.activeElement).toBe(openTwo)
    w.unmount()
  })
})
