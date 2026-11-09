/**
 * useFocusTrap spec (ux-overhaul lane F, the overlay half of major #10):
 * the composable extracted from RunGlobalsFold carries the whole
 * contract — focus lands inside on open, Tab wraps over the panel's
 * focusables, Esc closes only while active, and focus returns to the
 * trigger on close.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import { useFocusTrap } from '@/composables/useFocusTrap'

/** a dialog harness with the consumer's exact wiring: a tabindex=-1
 *  landing pad, @keydown.tab wraps, Esc closes, trigger + restore */
const Harness = defineComponent({
  setup(_, { expose }) {
    const open = ref(false)
    const panel = ref<HTMLElement | null>(null)
    const { rememberTrigger, focusPanel, restoreTrigger, trapTab } = useFocusTrap({
      panel,
      active: () => open.value,
      onEscape: () => {
        open.value = false
        restoreTrigger()
      },
    })
    function openDialog() {
      rememberTrigger()
      open.value = true
      void focusPanel()
    }
    expose({ openDialog, open })
    return { open, panel, trapTab, openDialog }
  },
  template: `
    <div>
      <button id="trigger" type="button" @click="openDialog">Open</button>
      <div v-if="open" ref="panel" id="panel" role="dialog" aria-modal="true" tabindex="-1" @keydown.tab="trapTab">
        <button id="first" type="button">First</button>
        <a id="mid" href="#mid">Middle</a>
        <button id="last" type="button">Last</button>
      </div>
    </div>
  `,
})

function key(el: Element, key: string, shift = false) {
  el.dispatchEvent(
    new KeyboardEvent('keydown', { key, shiftKey: shift, bubbles: true, cancelable: true }),
  )
}

async function mountAttached() {
  const w = mount(Harness, { attachTo: document.body })
  await flushPromises()
  return w
}

afterEach(() => {
  document.body.innerHTML = ''
  ;(document.activeElement as HTMLElement | null)?.blur()
})

describe('useFocusTrap (the RunGlobalsFold contract)', () => {
  it('focus lands INSIDE the panel the moment it opens', async () => {
    const w = await mountAttached()
    await w.find('#trigger').trigger('click')
    await flushPromises()
    expect(document.activeElement?.id).toBe('panel')
  })

  it('Tab on the LAST focusable wraps to the first; Shift+Tab on the first wraps to the last', async () => {
    const w = await mountAttached()
    await w.find('#trigger').trigger('click')
    await flushPromises()

    const last = document.querySelector<HTMLElement>('#last')!
    last.focus()
    expect(document.activeElement?.id).toBe('last')
    key(last, 'Tab')
    expect(document.activeElement?.id).toBe('first')

    const first = document.querySelector<HTMLElement>('#first')!
    key(first, 'Tab', true)
    expect(document.activeElement?.id).toBe('last')
  })

  it('Tab wraps even when focus sits OUTSIDE the focusables (the landing pad itself)', async () => {
    const w = await mountAttached()
    await w.find('#trigger').trigger('click')
    await flushPromises()
    const panel = document.querySelector<HTMLElement>('#panel')!
    key(panel, 'Tab')
    expect(document.activeElement?.id).toBe('first')
  })

  it('Esc closes while active and returns focus to the trigger', async () => {
    const w = await mountAttached()
    document.querySelector<HTMLElement>('#trigger')!.focus()
    await w.find('#trigger').trigger('click')
    await flushPromises()
    expect(w.find('#panel').exists()).toBe(true)

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(w.find('#panel').exists()).toBe(false)
    expect(document.activeElement?.id).toBe('trigger')
  })

  it('Esc is inert while the overlay is closed (the guarded window listener)', async () => {
    const w = await mountAttached()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    // still closed, nothing threw, focus untouched
    expect(w.find('#panel').exists()).toBe(false)
  })

  it('fix-round minor #7: onEscape is NOT CALLED while closed — the active() guard survives mutations', async () => {
    // a stay-mounted consumer whose onEscape would mutate state even
    // when closed: the guard must keep the callback silent, not merely
    // keep the panel looking the same
    const onEscape = vi.fn()
    const Guarded = defineComponent({
      setup() {
        const open = ref(false)
        const panel = ref<HTMLElement | null>(null)
        useFocusTrap({ panel, active: () => open.value, onEscape })
        return { open, panel }
      },
      template: `<button id="g-trigger" type="button" @click="open = true">Open</button>
        <div v-if="open" ref="panel" tabindex="-1">x</div>`,
    })
    mount(Guarded, { attachTo: document.body })
    await flushPromises()

    // closed: Esc fires the window listener, the guard eats it
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(onEscape).not.toHaveBeenCalled()

    // open: exactly one call
    document.querySelector<HTMLElement>('#g-trigger')!.click()
    await flushPromises()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(onEscape).toHaveBeenCalledTimes(1)
  })

  it('a panel with NO focusables: Tab does nothing (no crash, no focus theft)', async () => {
    const Bare = defineComponent({
      setup() {
        const open = ref(true)
        const panel = ref<HTMLElement | null>(null)
        const { trapTab } = useFocusTrap({ panel, active: () => open.value })
        return { open, panel, trapTab }
      },
      template: `<div v-if="open" ref="panel" tabindex="-1" @keydown.tab="trapTab">text only</div>`,
    })
    const w = mount(Bare, { attachTo: document.body })
    await flushPromises()
    const panel = w.element as HTMLElement
    const before = document.activeElement
    panel.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(before)
  })
})
