/**
 * Tracked mount helper (openspec fix-test-mechanics-batch-2 item 5;
 * test-strategy "A cell restores what it stubs").
 *
 * A wrapper that bears a layer owner (TorDialog, TorPopover, TorSheet)
 * holds an exit timer while closing and a layer entry while open; only
 * unmounting the wrapper clears the timer and pops the layer. Wiping
 * `document.body.innerHTML` alone leaves both alive — an exit timer
 * firing past jsdom teardown throws `document is not defined` outside
 * any cell.
 *
 * `createTrackedMount()` returns a `mount` wrapper that records every
 * mounted instance and registers an `afterEach` hook which:
 *   1. unmounts every tracked wrapper not already unmounted (skipping
 *      wrappers a cell unmounted itself so Vue 3.5 emits no double-
 *      unmount warning);
 *   2. asserts `openLayers()` is empty, naming the leaking cell if an
 *      untracked mount left a layer open or closing;
 *   3. drains any remaining layers in a `finally` block so a leak reds
 *      at its own cell ALONE and never cascades into later cells.
 *
 * Call `createTrackedMount()` AFTER the file's own body-wipe `afterEach`
 * so Vitest's stack hook order unmounts wrappers and checks layers BEFORE
 * the body is wiped.
 */
import { mount as mountRaw } from '@vue/test-utils'
import { afterEach, expect } from 'vitest'
import { openLayers, popLayer } from '@/components/ui/layers'

type Mounted = ReturnType<typeof mountRaw>

function isUnmounted(w: Mounted): boolean {
  const vm = w.vm as { $?: { isUnmounted?: boolean } } | undefined
  if (vm?.$?.isUnmounted) return true
  const app = (w as unknown as { __app?: { _container?: unknown; _instance?: unknown } }).__app
  return app !== undefined && (app._instance == null || app._container == null)
}

export function createTrackedMount(): typeof mountRaw {
  const mounted: Mounted[] = []

  afterEach((ctx) => {
    try {
      for (const w of mounted.splice(0).reverse()) {
        if (isUnmounted(w)) continue
        w.unmount()
      }
      const left = openLayers()
      expect(
        left,
        `cell "${ctx.task.name}" ended with ${left.length} layer(s) still on the stack after unmounting tracked wrappers`,
      ).toHaveLength(0)
    } finally {
      for (const l of [...openLayers()].reverse()) popLayer(l)
    }
  })

  return ((...args: Parameters<typeof mountRaw>) => {
    const w = mountRaw(...args)
    mounted.push(w)
    return w
  }) as typeof mountRaw
}
