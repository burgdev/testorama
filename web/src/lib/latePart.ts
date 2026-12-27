/**
 * A PART THAT LOADS LATE (openspec improve-web-performance, ruling R6). The
 * component's code is asked for when the part is first needed, never with the
 * route. Until it lands the caller's `held` component stands in the box the
 * part will fill, so the landing moves nothing; a fetch that fails shows the
 * section's own error with Retry in that same box. `held` and the error get
 * the attributes the part was given (its class sizes the box for both).
 *
 * Once the code is here every later part draws it at once, with no held frame.
 */
import { defineComponent, h, markRaw, ref, shallowRef, type Component } from 'vue'
import LateFailure from '@/components/late/LateFailure.vue'

export interface LatePartOptions {
  /** stands in the part's box while its code is on the way */
  held: Component
  /** what the error says */
  failed: string
  /** the error of a whole pane (the house error state), not of a box in a row */
  pane?: boolean
}

/** the late component, with `preload` for a caller that knows the part is
 *  about to be needed (or must have it: a test); a preload that fails says
 *  nothing, the part itself asks again */
export function latePart(load: () => Promise<{ default: Component }>, options: LatePartOptions) {
  let landed: Component | null = null
  let pending: Promise<Component> | null = null
  const ask = () =>
    (pending ??= load().then(
      (module) => (landed = markRaw(module.default)),
      (error: unknown) => {
        pending = null
        throw error
      },
    ))

  const part = defineComponent({
    name: 'LatePart',
    inheritAttrs: false,
    setup(_props, { attrs, slots }) {
      const component = shallowRef<Component | null>(landed)
      const failed = ref(false)
      function draw() {
        failed.value = false
        ask().then(
          (c) => (component.value = c),
          () => (failed.value = true),
        )
      }
      if (!component.value) draw()
      return () => {
        if (component.value) return h(component.value, attrs, slots)
        if (failed.value) {
          return h(LateFailure, {
            class: attrs.class,
            style: attrs.style,
            message: options.failed,
            pane: options.pane,
            onRetry: draw,
          })
        }
        return h(options.held, attrs)
      }
    },
  })
  return Object.assign(part, {
    preload: (): Promise<void> =>
      ask().then(
        () => {},
        () => {},
      ),
  })
}
