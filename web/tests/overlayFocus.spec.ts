/**
 * Overlay focus spec (fix-round MUST 2/3 + minor #4/#7): the two
 * hand-rolled overlays run the full useFocusTrap contract — focus
 * lands inside on open, Tab wraps, Esc closes AND returns focus to the
 * trigger (FilterHelpDialog's Esc used to emit close without the
 * restore) — and the ConsequenceStrip cancel class is locked: a strip
 * whose row trigger v-ifs away hands focus BACK on cancel (MyTokens'
 * revoke), and the one-time token reveal focuses Done on entry with
 * Esc and the mask inert.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createTrackedMount } from './helpers/trackedMount'
import { createPinia, setActivePinia } from 'pinia'

import { defineComponent, nextTick, ref } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const FilterHelpDialog = (await import('@/components/FilterHelpDialog.vue')).default
const MyTokens = (await import('@/components/preferences/MyTokens.vue')).default
const ConsequenceStrip = (await import('@/components/defects/ConsequenceStrip.vue')).default
const TorPopover = (await import('@/components/ui/TorPopover.vue')).default
const { openLayers, popLayer } = await import('@/components/ui/layers')

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
  ;(document.activeElement as HTMLElement | null)?.blur()
})
const mount = createTrackedMount()

function esc() {
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
}

/** the help dialog's host: the dialog is v-model-driven — exactly
 *  how the filter bar uses it (S6b: the TorDialog engine) */
const HelpHost = defineComponent({
  components: { FilterHelpDialog },
  setup() {
    const open = ref(false)
    return { open }
  },
  template: `
    <button id="help-trigger" type="button" @click="open = true">syntax</button>
    <FilterHelpDialog :open="open" @update:open="(v) => (open = v)" />
  `,
})

async function mountHelp() {
  const w = mount(HelpHost, { attachTo: document.body })
  await flushPromises()
  return w
}

async function openHelp() {
  const trigger = document.querySelector<HTMLElement>('#help-trigger')!
  trigger.focus()
  trigger.click()
  await flushPromises()
  return trigger
}

describe('FilterHelpDialog — the TorDialog engine contract (S6b)', () => {
  it('focus lands inside the dialog the moment it opens', async () => {
    await mountHelp()
    await openHelp()
    const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
    expect(panel).toBeTruthy()
    expect(document.activeElement).toBe(panel)
  })

  it('MUST 2: Esc closes AND returns focus to the trigger', async () => {
    await mountHelp()
    const trigger = await openHelp()
    expect(document.querySelector('[role="dialog"]')).toBeTruthy()

    esc()
    await flushPromises()
    // closed… (the TorDialog exit fade is 120ms — the panel unmounts
    // when it ends, S6b's engine contract)
    await new Promise((r) => setTimeout(r, 180))
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    // …and focus came back to the help trigger (the layer's opener)
    expect(document.activeElement).toBe(trigger)
  })

  it('the mask tap and the × close the same way: focus returns to the trigger (the S6b fix)', async () => {
    await mountHelp()
    const trigger = await openHelp()

    // the MASK TAP closes a closable dialog now (fix-tordialog-mask:
    // the guard reads the target against the mask node, never layer
    // membership). A genuine tap is the document's mousedown→mouseup
    // PAIR on the mask — Naive wires `on-mask-click` through the
    // clickoutside trap, so a bare `click()` never reaches it
    const panel = document.querySelector<HTMLElement>('[role="dialog"]')!
    const mask = panel.closest('.n-modal-container')!.querySelector<HTMLElement>('.n-modal-mask')!
    mask.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    mask.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }))
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(trigger)

    // the × goes through the same close path
    await openHelp()
    ;(document.querySelector('[data-testid="tor-dialog-close"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(trigger)
  })
})

describe('MyTokens — the ConsequenceStrip cancel class (MUST 3) + the reveal (minor #4)', () => {
  function stubTokens() {
    apiMock.mockImplementation((path: string) => {
      if (String(path).includes('/me/tokens')) {
        return Promise.resolve({
          data: [
            { id: 'k1', name: 'ci-laptop', prefix: 'tor_ab12', scopes: ['read:*'], projects: ['demo'], created_at: 1, revoked: false },
          ],
        })
      }
      return Promise.resolve({ data: [] })
    })
  }

  async function mountTokens() {
    stubTokens()
    const w = mount(MyTokens, { attachTo: document.body })
    await flushPromises()
    return w
  }

  it('revoke cancel returns focus to the row trigger (the v-if class)', async () => {
    await mountTokens()
    // a real click focuses the trash button first (mousedown focus)
    const trash = document.querySelector<HTMLElement>('[data-testid="pat-revoke-k1"]')!
    trash.focus()
    trash.click()
    await flushPromises()

    // the strip opened and took focus (its verb)
    expect(document.querySelector('[data-testid="pat-confirm-k1"]')).toBeTruthy()
    expect(document.activeElement?.getAttribute('data-testid')).toBe('pat-confirm-verb-k1')

    // Esc cancels (the strip's own Esc): the trigger remounts and takes
    // focus back — before the fix it dropped to <body>
    const strip = document.querySelector<HTMLElement>('[data-testid="pat-confirm-k1"]')!
    strip.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    await nextTick()
    expect(document.querySelector('[data-testid="pat-confirm-k1"]')).toBeNull()
    expect(document.activeElement?.getAttribute('data-testid')).toBe('pat-revoke-k1')
  })

  it('the one-time reveal: Done takes focus on entry; Esc and the mask are inert; Done closes', async () => {
    await mountTokens()
    apiMock.mockResolvedValueOnce({
      data: { id: 'k2', name: 'testo', prefix: 'tor_cd34', scopes: [], projects: [], created_at: 2, revoked: false },
      token: 'tor_one_time_secret',
    })
    ;(document.querySelector('[data-testid="pat-mint-open"]') as HTMLElement).click()
    await flushPromises()
    const name = document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement
    name.value = 'testo'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    // minor #4: Done TAKES FOCUS on entry. naive-ui's focus-trap
    // sentinel re-steals programmatic focus in jsdom (a test-env
    // artifact — real browsers accept in-trap focus), so the assertion
    // rides the focusin EVIDENCE: the recorder is armed BEFORE the
    // mint lands, and the reveal's opening pass focuses Done
    const focusTargets: string[] = []
    document.addEventListener('focusin', (e) =>
      focusTargets.push((e.target as HTMLElement).getAttribute('data-testid') ?? ''),
    )
    ;(document.querySelector('[data-testid="pat-mint-submit"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 80))
    await flushPromises()

    const reveal = () => document.querySelector<HTMLElement>('[data-testid="pat-reveal"]')
    expect(reveal()).toBeTruthy()
    expect(reveal()!.textContent).toContain('tor_one_time_secret')
    expect(focusTargets).toContain('pat-reveal-done')

    // Esc interposes the dirty ask (S7: the reveal rides TorDialog's
    // dirty guard — Done stays the CLEAN way out, Esc/mask ask first)
    const ask = () => document.querySelector('[data-testid="tor-dialog-ask"]')
    esc()
    await flushPromises()
    expect(reveal()).toBeTruthy() // still open — the ask is showing
    expect(ask()).toBeTruthy()

    // Keep editing: the secret stays, the ask resolves, nothing closes
    ;(ask()!.querySelector('[data-ask-keep]') as HTMLElement)?.click()
    await flushPromises()
    expect(reveal()).toBeTruthy()
    expect(ask()).toBeNull()

    // the mask tap interposes the SAME ask (the S6b fix — the guard
    // tests the target against the mask node now): the reveal ASKS
    // first, still open, and Keep editing declines
    const maskEl = reveal()!.closest('.n-modal-container')!.querySelector<HTMLElement>('.n-modal-mask')!
    maskEl.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    maskEl.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }))
    await flushPromises()
    expect(reveal()).toBeTruthy() // still open — the ask is showing
    expect(ask()).toBeTruthy()
    ;(ask()!.querySelector('[data-ask-keep]') as HTMLElement)?.click()
    await flushPromises()
    expect(reveal()).toBeTruthy()
    expect(ask()).toBeNull()

    // Done closes CLEAN — TorDialog keeps the panel mounted through
    // its 120ms exit fade (focus return + container removal land
    // then), so "closed" reads as gone after the fade
    ;(document.querySelector('[data-testid="pat-reveal-done"]') as HTMLElement).click()
    await new Promise((r) => setTimeout(r, 200))
    await flushPromises()
    const closed = reveal()
    expect(closed === null || closed!.style.display === 'none').toBe(true)
  })

  it('the one-time reveal: Discard on the dirty ask closes it', async () => {
    await mountTokens()
    apiMock.mockResolvedValueOnce({
      data: { id: 'k3', name: 'testo', prefix: 'tor_cd34', scopes: [], projects: [], created_at: 3, revoked: false },
      token: 'tor_one_time_secret_2',
    })
    ;(document.querySelector('[data-testid="pat-mint-open"]') as HTMLElement).click()
    await flushPromises()
    const name = document.querySelector('[data-testid="pat-mint-name"]') as HTMLInputElement
    name.value = 'testo'
    name.dispatchEvent(new Event('input'))
    await flushPromises()
    ;(document.querySelector('[data-testid="pat-mint-submit"]') as HTMLElement).click()
    await flushPromises()
    const reveal = () => document.querySelector<HTMLElement>('[data-testid="pat-reveal"]')
    expect(reveal()).toBeTruthy()
    esc()
    await flushPromises()
    const discard = document.querySelector('[data-testid="tor-dialog-ask"] [data-ask-discard]') as HTMLElement | null
    expect(discard).toBeTruthy()
    discard!.click()
    await new Promise((r) => setTimeout(r, 200))
    await flushPromises()
    const closed = reveal()
    expect(closed === null || closed!.style.display === 'none').toBe(true)
  })
})

describe('ConsequenceStrip composition & consumed-key guards (fix-inline-cancels-composition-guard, P5 & P6)', () => {
  it('P5: inside a #fields input and on the root, isComposing and defaultPrevented Escape emit no cancel and leave defaultPrevented untouched; real unconsumed Escape emits cancel once, sets defaultPrevented, and stops propagation', async () => {
    const cancels: number[] = []
    const parentEsc = vi.fn()
    const Host = defineComponent({
      components: { ConsequenceStrip },
      setup() {
        const note = ref('reason ')
        return { note, onCancel: () => cancels.push(Date.now()), onParentKeydown: (e: KeyboardEvent) => { if (e.key === 'Escape') parentEsc() } }
      },
      template: `
        <div @keydown="onParentKeydown">
          <ConsequenceStrip label="Dismiss suggestion" verb="Dismiss" testid="p5-strip" @cancel="onCancel">
            <template #fields>
              <input v-model="note" type="text" data-testid="p5-note" />
            </template>
          </ConsequenceStrip>
        </div>
      `,
    })
    const w = mount(Host, { attachTo: document.body })
    await flushPromises()
    const input = document.querySelector<HTMLInputElement>('[data-testid="p5-note"]')!
    const root = document.querySelector<HTMLElement>('[data-testid="p5-strip"]')!
    expect(input).toBeTruthy()
    expect(root).toBeTruthy()

    for (const [label, target] of [['#fields input', input], ['strip root', root]] as const) {
      const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
      target.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(cancels, `${label}: isComposing emits no cancel`).toHaveLength(0)
      expect.soft(imeEv.defaultPrevented, `${label}: isComposing leaves defaultPrevented false`).toBe(false)

      const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      target.dispatchEvent(consumedEv)
      await flushPromises()
      expect.soft(cancels, `${label}: defaultPrevented emits no cancel`).toHaveLength(0)
    }

    // guard: real unconsumed Escape emits cancel once, sets defaultPrevented, and stops propagation
    parentEsc.mockClear()
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    input.dispatchEvent(realEv)
    await flushPromises()
    expect(cancels, 'real Escape emits cancel once').toHaveLength(1)
    expect(realEv.defaultPrevented, 'real Escape marks defaultPrevented').toBe(true)
    expect(parentEsc, 'real Escape stops propagation before parent').not.toHaveBeenCalled()
    w.unmount()
  })

  it('P6: inside an open TorPopover, real cancelable Escape is consumed by capture-phase layers.ts and ConsequenceStrip does NOT also emit cancel', async () => {
    const cancels = vi.fn()
    const Host = defineComponent({
      components: { TorPopover, ConsequenceStrip },
      setup() {
        const open = ref(false)
        return { open, cancels }
      },
      template: `
        <TorPopover :open="open" kind="dialog" label="Detach defect" @update:open="(v) => (open = v)">
          <template #trigger="{ props: tp }">
            <button type="button" data-testid="p6-trigger" v-bind="tp">Open</button>
          </template>
          <ConsequenceStrip label="Detach?" verb="Detach" testid="p6-strip" @cancel="cancels">
            <template #fields>
              <input type="text" data-testid="p6-field" />
            </template>
          </ConsequenceStrip>
        </TorPopover>
      `,
    })
    const w = mount(Host, { attachTo: document.body })
    await flushPromises()
    const trigger = document.querySelector<HTMLButtonElement>('[data-testid="p6-trigger"]')!
    trigger.focus()
    trigger.click()
    await flushPromises()

    const field = document.querySelector<HTMLInputElement>('[data-testid="p6-field"]')!
    expect(field, 'ConsequenceStrip mounted inside open TorPopover').toBeTruthy()
    field.focus()

    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    field.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'capture-phase layers.ts consumed Escape for TorPopover').toBe(true)
    expect(cancels, 'ConsequenceStrip stands down on defaultPrevented and does not double-emit cancel').not.toHaveBeenCalled()
    await new Promise((r) => setTimeout(r, 200))
    await flushPromises()
    expect(document.querySelector('[data-testid="p6-strip"]'), 'TorPopover closed').toBeNull()
    w.unmount()
  })
})
