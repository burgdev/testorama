/* eslint-disable vue/one-component-per-file -- inline one-off test hosts */
/**
 * THE EXIT RACE (fix-esc-sheet-guard, fix round 3, P1 of the opus UI
 * re-review): while a sheet/dialog is LEAVING, its layer is already gone
 * but the mask, the Back row and the × are still on screen. A tap then
 *  - re-showed the dirty ask (and the NEXT open started with it showing),
 *  - or, on a clean sheet, sent `close` twice.
 * Also pinned: the dark Discard's pressed colour steps from its hover.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import { openLayers, popLayer, setDirtyDiscardHook } from '@/components/ui/layers'

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, 160))
  for (const l of [...openLayers()]) popLayer(l)
  setDirtyDiscardHook(null)
  document.body.innerHTML = ''
})

const q = <T extends Element>(s: string): T | null => document.querySelector<T>(s)

function sheetHost(dirty: boolean) {
  const closes = { n: 0 }
  const host = mount(
    defineComponent({
      components: { TorSheet },
      data: () => ({ open: true }),
      methods: {
        isDirty: () => dirty,
        onClose(this: { open: boolean }) {
          closes.n++
          this.open = false
        },
      },
      template: `<div><TorSheet placement="bottom" :open="open" title="Menu" :dirty="isDirty" @close="onClose"><input></TorSheet></div>`,
    }),
    { attachTo: document.getElementById('app')!, global: { stubs: { transition: false, 'transition-group': false } } },
  )
  return { host, closes }
}

describe('the sheet exit race', () => {
  it('a mask tap during the leave shows no second ask, and the next open starts clean', async () => {
    const { host } = sheetHost(true)
    await flushPromises()
    // Esc → the ask → Discard → the sheet leaves
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    q<HTMLElement>('[data-ask-discard]')!.click()
    await flushPromises()
    const mask = q<HTMLElement>('.n-drawer-mask')
    expect(mask, 'the leave keeps the mask for a beat').toBeTruthy()
    mask!.click() // RED before the fix: shows the ask again
    await flushPromises()
    expect(q('[data-testid="tor-sheet-ask"]')).toBeNull()
    // the next open
    await host.setData({ open: false })
    await new Promise((r) => setTimeout(r, 450))
    await host.setData({ open: true })
    await flushPromises()
    expect(q('[data-testid="tor-sheet-ask"]'), 'the next open starts without the ask').toBeNull()
    host.unmount()
  })

  it('a double mask tap on a clean sheet sends ONE close', async () => {
    const { host, closes } = sheetHost(false)
    await flushPromises()
    const mask = q<HTMLElement>('.n-drawer-mask')!
    mask.click()
    await flushPromises() // the host's close landed; the real transition keeps the mask mounted
    q<HTMLElement>('.n-drawer-mask')!.click() // RED before the fix: a second close
    await flushPromises()
    expect(closes.n).toBe(1)
    host.unmount()
  })

  it('the × during the leave is ignored too', async () => {
    const { host, closes } = sheetHost(false)
    await flushPromises()
    const x = q<HTMLElement>('.tor-sheet-x')!
    x.click()
    await flushPromises()
    q<HTMLElement>('.tor-sheet-x')!.click()
    await flushPromises()
    expect(closes.n).toBe(1)
    host.unmount()
  })
})

describe('the dialog exit race', () => {
  it('a mask tap during the 120ms leave shows no ask and the next open is clean', async () => {
    const host = mount(
      defineComponent({
        components: { TorDialog },
        data: () => ({ open: true }),
        template: `<div><TorDialog v-model:open="open" title="Edit" transient :dirty="() => true"><input></TorDialog></div>`,
      }),
      { attachTo: document.getElementById('app')!, global: { stubs: { transition: false, 'transition-group': false } } },
    )
    await flushPromises()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushPromises()
    q<HTMLElement>('[data-ask-discard]')!.click() // the leave begins
    await flushPromises()
    q<HTMLElement>('.n-modal-mask')!.click() // RED before the fix: the ask again
    await flushPromises()
    expect(q('[data-testid="tor-dialog-ask"]')).toBeNull()
    await new Promise((r) => setTimeout(r, 200))
    await host.setData({ open: true })
    await flushPromises()
    expect(q('[data-testid="tor-dialog-ask"]')).toBeNull()
    host.unmount()
  })
})

describe('the dark Discard press', () => {
  it('the dark :active paints its own pressed token, distinct from hover', () => {
    const css = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'styles', 'base.css'), 'utf8').replace(/\/\*[^]*?\*\//g, '')
    expect(css).toMatch(/:root\[data-theme='dark'\]\s+\.tor-btn\.danger:active:not\(:disabled\)\s*\{[^}]*var\(--tor-danger-pressed\)/)
    const tokens = readFileSync(join(import.meta.dirname, '..', '..', 'src', 'styles', 'tokens.css'), 'utf8')
    expect(tokens).toMatch(/--tor-danger-pressed:/)
  })
})
