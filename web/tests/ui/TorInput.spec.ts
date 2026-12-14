/* eslint-disable vue/one-component-per-file -- inline one-off test hosts: each case mounts its own tiny host component, a helper file per host would only hide the case from its assertions */
/**
 * TorInput (the design-system follow-up of 2026-11-26 — the
 * Esc-in-a-filled-text-field law, DESIGN.md §7.3's filter law made
 * true): the house text field against the REAL layer stack and the
 * REAL TorDialog.
 *
 * THE LAW UNDER TEST: a FILLED field clears itself on the first Esc and
 * the layer it sits in stays open; the next Esc is the stack's. An
 * EMPTY field's Esc is the stack's from the first press. The stack's
 * exception keys on the field's opt-in (`data-tor-esc-self`), so the
 * two owners share one key without double-firing (L15): the stack's
 * capture listener passes the opted-in entry's Esc by, the field
 * consumes it (`preventDefault()` — the contract every legacy bubbling
 * handler reads), and no second handler acts on it.
 *
 * Before this primitive the stack granted that first Esc to EVERY
 * filled text entry on the assumption it clears itself — and no house
 * field ever did, so in every filled field of every dialog Esc did
 * nothing at all (measured live: twice from a filled name field —
 * nothing, the name not cleared).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, nextTick, ref } from 'vue'
import TorInput from '@/components/ui/TorInput.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import { ESC_SELF_ATTR, openLayers, popLayer, pushLayer } from '@/components/ui/layers'

/** a REAL Esc from `target` (the stack's capture listener on window
 *  sees it on the way down; the field's own keydown sees it on the way up) */
function escOn(target: EventTarget): KeyboardEvent {
  const e = new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', keyCode: 27, bubbles: true, cancelable: true })
  target.dispatchEvent(e)
  return e
}

const settle = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms))

/** a v-model host — exactly how every caller drives the field */
function mountField(opts: { escClear?: boolean; value?: string } = {}) {
  const onUpdate = vi.fn()
  const onClear = vi.fn()
  const w = mount(
    defineComponent({
      components: { TorInput },
      setup() {
        const name = ref(opts.value ?? '')
        return { name, escClear: opts.escClear ?? true, onUpdate, onClear }
      },
      template: `
        <TorInput
          v-model="name"
          :esc-clear="escClear"
          data-testid="field"
          aria-label="Name"
          name="name"
          @update:model-value="onUpdate"
          @clear="onClear"
        />
        <span data-testid="mirror">{{ name }}</span>`,
    }),
    { attachTo: document.body },
  )
  return { w, onUpdate, onClear, input: () => document.querySelector<HTMLInputElement>('[data-testid="field"]')! }
}

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
  window.history.replaceState({ position: 3, back: '/somewhere' }, '', '/')
})

afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await settle(160)
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

describe('TorInput — the field', () => {
  it('renders the native input with the opt-in and the ONE control grammar; the host\'s attrs fall through', () => {
    const { w, input } = mountField()
    const el = input()
    expect(el.tagName).toBe('INPUT')
    expect(el.type).toBe('text')
    expect(el.hasAttribute(ESC_SELF_ATTR)).toBe(true) // the filter law keys on this
    expect(el.classList.contains('tor-input')).toBe(true)
    expect(el.getAttribute('data-testid')).toBe('field')
    expect(el.getAttribute('aria-label')).toBe('Name')
    expect(el.getAttribute('name')).toBe('name')
    w.unmount()
  })

  it('v-model round-trips: typing emits update:modelValue and the mirror follows', async () => {
    const { w, onUpdate, input } = mountField()
    input().value = 'nightly'
    input().dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    expect(onUpdate).toHaveBeenCalledWith('nightly')
    expect(document.querySelector('[data-testid="mirror"]')!.textContent).toBe('nightly')
    w.unmount()
  })

  it('focus()/blur() are exposed for hosts that move focus themselves', () => {
    const { w, input } = mountField()
    ;(w.findComponent(TorInput).vm as unknown as { focus: () => void }).focus()
    expect(document.activeElement).toBe(input())
    ;(w.findComponent(TorInput).vm as unknown as { blur: () => void }).blur()
    expect(document.activeElement).not.toBe(input())
    w.unmount()
  })

  it('the LOOK is the one control grammar, declared through tokens (read from the source: jsdom computes no styles)', () => {
    const source = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorInput.vue'), 'utf8')
    // declarations only: the comments NAME the laws ("never opacity") and
    // must not trip the assertions that enforce them
    const css = source.slice(source.indexOf('<style scoped>')).replace(/\/\*[^]*?\*\//g, '')
    for (const token of ['--color-control-bg', '--color-border-default', '--tor-radius-control', '--tor-text-sm', '--color-text-primary']) {
      expect(css, `the field surface paints ${token}`).toContain(token)
    }
    // L14: no focus RING is declared here (the global :focus-visible rule is the ring)
    expect(css).not.toMatch(/outline\s*:/)
    expect(css).not.toMatch(/box-shadow\s*:/)
    expect(css).not.toMatch(/\.tor-input:focus-visible/)
    // L21: quiet text on the control fill is SECONDARY, never muted
    expect(css).toMatch(/\.tor-input::placeholder\s*\{[^}]*color:\s*var\(--color-text-secondary\)/)
    // L22: never opacity
    expect(css).not.toMatch(/opacity\s*:/)
    // no raw values: every color, radius and size is a token (L10/L13 spirit; the token lint runs the real check)
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
  })
})

describe('TorInput — THE LAW (§7.3, the filter law made true)', () => {
  it('Esc on a FILLED field clears it: the model empties, clear fires, the key is marked consumed, the live region says so', async () => {
    const { w, onUpdate, onClear, input } = mountField({ value: 'nightly flaky set' })
    input().focus()
    const e = escOn(input())
    await flushPromises()
    expect(e.defaultPrevented).toBe(true) // CONSUMED: the clear is this Esc\'s whole effect (L15)
    expect(input().value).toBe('') // cleared at once
    expect(onUpdate).toHaveBeenLastCalledWith('')
    expect(onClear).toHaveBeenCalledOnce()
    expect(document.querySelector('[data-testid="mirror"]')!.textContent).toBe('') // the model followed
    expect(document.getElementById('tor-live')!.textContent).toBe('Cleared')
    w.unmount()
  })

  it('Esc on an EMPTY field is left alone — nothing consumed, nothing emitted (the stack\'s close)', async () => {
    const { w, onUpdate, onClear, input } = mountField()
    input().focus()
    const e = escOn(input())
    await flushPromises()
    expect(e.defaultPrevented).toBe(false)
    expect(onUpdate).not.toHaveBeenCalled()
    expect(onClear).not.toHaveBeenCalled()
    w.unmount()
  })

  it('an already-consumed Esc and an IME\'s Esc are never taken', async () => {
    const { w, onClear, input } = mountField({ value: 'text' })
    input().focus()
    const consumed = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumed.preventDefault()
    input().dispatchEvent(consumed)
    input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true }))
    await flushPromises()
    expect(onClear).not.toHaveBeenCalled()
    expect(input().value).toBe('text')
    w.unmount()
  })

  it('the opt-out (:esc-clear="false") drops the opt-in: a filled field\'s Esc is the stack\'s, like any raw field', async () => {
    const { w, onClear, input } = mountField({ escClear: false, value: 'keep me' })
    const closed: string[] = []
    const l = pushLayer({ id: 'opt-out-layer', close: () => { closed.push('x'); popLayer(l) } })
    input().focus()
    const e = escOn(input())
    await flushPromises()
    expect(input().hasAttribute(ESC_SELF_ATTR)).toBe(false)
    expect(e.defaultPrevented).toBe(true) // the stack consumed it...
    expect(closed).toEqual(['x']) // ...and closed the layer
    expect(onClear).not.toHaveBeenCalled()
    expect(input().value).toBe('keep me')
    w.unmount()
  })

  it('a host that DECLINES the clear keeps its value on screen (the model is the source of truth, never a field that reads empty while the form holds text)', async () => {
    const w = mount(
      defineComponent({
        components: { TorInput },
        setup: () => ({ name: ref('readonly value') }),
        // the declining host: the value is bound, the update is NEVER
        // listened for (v-model would accept it — that is not this case)
        template: '<TorInput :model-value="name" data-testid="field" />',
      }),
      { attachTo: document.body },
    )
    const input = document.querySelector<HTMLInputElement>('[data-testid="field"]')!
    input.focus()
    escOn(input)
    await flushPromises()
    await nextTick()
    expect(input.value).toBe('readonly value')
    w.unmount()
  })

  it('L15, the no-double-fire contract: a legacy bubbling handler skips the consumed Esc (the board\'s exitBare class)', async () => {
    const { w, input } = mountField({ value: 'env=prod' })
    const legacy = vi.fn()
    // the board\'s own handler shape: bubbling keydown that checks defaultPrevented
    window.addEventListener('keydown', legacy)
    try {
      input().focus()
      escOn(input())
      await flushPromises()
      expect(legacy).toHaveBeenCalledOnce() // it saw the key...
      expect((legacy.mock.calls[0]![0] as KeyboardEvent).defaultPrevented).toBe(true) // ...marked consumed: it must not act
      expect(input().value).toBe('')
    } finally {
      window.removeEventListener('keydown', legacy)
    }
    w.unmount()
  })

  it('THE PIN (the brief): a real TorDialog + a filled TorInput — the first Esc clears the field and the dialog STAYS; the second closes it', async () => {
    const w = mount(
      defineComponent({
        components: { TorDialog, TorInput },
        setup: () => ({ open: ref(false), name: ref('') }),
        template: `
          <button id="opener" type="button" @click="open = true">New saved filter</button>
          <TorDialog v-model:open="open" title="Create a saved filter" transient data-testid="dlg">
            <TorInput v-model="name" autofocus aria-label="Name" data-testid="dlg-name" />
          </TorDialog>`,
      }),
      { attachTo: document.body },
    )
    const opener = document.querySelector<HTMLElement>('#opener')!
    opener.focus()
    opener.click()
    await flushPromises()
    const input = document.querySelector<HTMLInputElement>('[data-testid="dlg-name"]')!
    expect(input, 'the dialog opened around the field').toBeTruthy()
    expect(openLayers()).toHaveLength(1)

    // the user types a name
    input.value = 'nightly'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    input.focus()

    // ESC #1 from the FILLED field: clears, the dialog stays
    const e1 = escOn(input)
    await flushPromises()
    expect(e1.defaultPrevented).toBe(true)
    expect(input.value).toBe('')
    expect(document.querySelector('[data-testid="dlg"]'), 'one Esc never closes a filled field\'s dialog').toBeTruthy()
    expect(openLayers()).toHaveLength(1)

    // ESC #2 from the now-EMPTY field: the stack closes the TOP layer
    const e2 = escOn(input)
    expect(e2.defaultPrevented).toBe(true)
    await settle(160)
    expect(document.querySelector('[data-testid="dlg"]'), 'two Escapes closed it').toBeNull()
    expect(openLayers()).toHaveLength(0)
    expect(document.activeElement, 'focus returned to the opener').toBe(opener)
    w.unmount()
  })
})

describe('TorInput — the UI review of e9188f38 (fix round 1)', () => {
  /** the P0's own repro: a v-model host whose field cannot be edited */
  function mountGuarded(opts: { readonly?: boolean; disabled?: boolean }) {
    const onUpdate = vi.fn()
    const onClear = vi.fn()
    const w = mount(
      defineComponent({
        components: { TorInput },
        setup: () => ({ name: ref('RUN-2S4RW67'), guarded: opts, onUpdate, onClear }),
        template: `
        <TorInput
          v-model="name"
          v-bind="guarded"
          data-testid="field"
          aria-label="Run"
          @update:model-value="onUpdate"
          @clear="onClear"
        />
        <span data-testid="mirror">{{ name }}</span>`,
      }),
      { attachTo: document.body },
    )
    return { w, onUpdate, onClear, input: () => document.querySelector<HTMLInputElement>('[data-testid="field"]')! }
  }

  it.each([
    ['READ-ONLY', { readonly: true }],
    ['DISABLED', { disabled: true }],
  ])('THE P0: a %s field is never wiped by Esc — the value and the model stand, nothing is cleared, nothing announced; the key is the layer stack\'s', async (_name, guarded) => {
    // the review's measurement: `sg-input-readonly` (v-model, readonly)
    // went from "RUN-2S4RW67" to "" on Esc. onKeydown never checked
    // `readonly`, and the field still wore data-tor-esc-self — so the
    // stack yielded the key and the field "cleared" a model it may not
    // edit (read-only means "selectable, not editable": the props table)
    const { w, onUpdate, onClear, input } = mountGuarded(guarded)
    const closed: string[] = []
    const l = pushLayer({ id: 'readonly-layer', close: () => { closed.push('x'); popLayer(l) } })
    input().focus()
    const e = escOn(input())
    await flushPromises()
    expect(input().value).toBe('RUN-2S4RW67') // RED at e9188f38: "" — Esc wiped a field that cannot be edited
    expect(document.querySelector('[data-testid="mirror"]')!.textContent).toBe('RUN-2S4RW67') // the model, too
    expect(onUpdate).not.toHaveBeenCalled()
    expect(onClear).not.toHaveBeenCalled()
    expect(document.getElementById('tor-live')?.textContent ?? '').not.toBe('Cleared')
    expect(input().hasAttribute(ESC_SELF_ATTR), 'a field that cannot clear itself never claims the first Esc').toBe(false)
    expect(e.defaultPrevented).toBe(true) // the STACK consumed it...
    expect(closed).toEqual(['x']) // ...and closed the layer: a read-only field's Esc is the stack's
    w.unmount()
  })

  it('a field that BECOMES read-only drops the opt-in with the prop (and picks it back up)', async () => {
    const w = mount(
      defineComponent({
        components: { TorInput },
        setup: () => ({ name: ref('a token'), locked: ref(false) }),
        template: '<TorInput v-model="name" :readonly="locked" data-testid="field" />',
      }),
      { attachTo: document.body },
    )
    const input = document.querySelector<HTMLInputElement>('[data-testid="field"]')!
    expect(input.hasAttribute(ESC_SELF_ATTR)).toBe(true)
    const vm = w.vm as unknown as { locked: boolean }
    vm.locked = true
    await nextTick()
    expect(input.hasAttribute(ESC_SELF_ATTR)).toBe(false)
    expect(input.readOnly).toBe(true)
    vm.locked = false
    await nextTick()
    expect(input.hasAttribute(ESC_SELF_ATTR)).toBe(true)
    w.unmount()
  })

  it('THE P2-1: a host\'s class reaches the font — the UA font reset sits at ZERO specificity, so the global .tor-mono applies', () => {
    // the review measured the "Monospace (a host class)" field in IBM
    // Plex Sans: the scoped `.tor-input { font: inherit }` (0,2,0) outranked
    // the global `.tor-mono` (0,1,0). jsdom computes no styles, so the
    // cascade is read from the source; the browser evidence measures it
    const source = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'components', 'ui', 'TorInput.vue'), 'utf8')
    const css = source.slice(source.indexOf('<style scoped>')).replace(/\/\*[^]*?\*\//g, '')
    expect(css).toMatch(/:where\(\.tor-input\)\s*\{[^}]*\bfont:\s*inherit/) // RED at e9188f38: no zero-specificity reset
    const own = css.match(/\n\.tor-input\s*\{[^}]*\}/)?.[0] ?? ''
    expect(own, 'the field\'s own block names sizes, never the family (a host class owns that)').not.toMatch(/\bfont(-family)?\s*:/)
  })
})
