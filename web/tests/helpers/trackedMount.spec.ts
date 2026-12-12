/**
 * Tracked mount helper contract (openspec fix-test-mechanics-batch-2 item 5;
 * test-strategy "A cell restores what it stubs"):
 *  - unmounts tracked wrappers whose cell left a layer open;
 *  - skips wrappers the cell already unmounted (never double-unmounts);
 *  - reds naming the cell when an untracked layer remains on the stack, and
 *    drains the stack in a finally so the next cell starts clean.
 */
import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { defineComponent, h, onBeforeUnmount, onMounted } from 'vue'
import { openLayers, popLayer, pushLayer, type LayerHandle } from '@/components/ui/layers'
import { createTrackedMount } from './trackedMount'

const LayerOwner = defineComponent({
  setup() {
    let handle: LayerHandle | null = null
    onMounted(() => {
      handle = pushLayer({ modal: true, close: () => {} })
    })
    onBeforeUnmount(() => {
      if (handle) {
        popLayer(handle)
        handle = null
      }
    })
    return () => h('div', { 'data-testid': 'owner' }, 'open')
  },
})

afterEach(() => {
  document.body.innerHTML = ''
})
const mount = createTrackedMount()

describe('createTrackedMount', () => {
  it('unmounts tracked wrappers bearing an open layer at cell end', () => {
    mount(LayerOwner, { attachTo: document.body })
    expect(openLayers()).toHaveLength(1)
    onTestFinished(() => {
      expect(openLayers()).toHaveLength(0)
    })
  })

  it('skips a wrapper the cell already unmounted (never calls unmount twice)', () => {
    const w = mount(LayerOwner, { attachTo: document.body })
    const unmountSpy = vi.spyOn(w, 'unmount')
    w.unmount()
    expect(openLayers()).toHaveLength(0)
    expect(unmountSpy).toHaveBeenCalledTimes(1)
    // onTestFinished runs strictly after afterEach (vitest runner order):
    // proves createTrackedMount's afterEach skipped the already-unmounted wrapper
    onTestFinished(() => {
      expect(unmountSpy).toHaveBeenCalledTimes(1)
      expect(openLayers()).toHaveLength(0)
    })
  })
})
