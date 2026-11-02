/**
 * PreactIsland (openspec add-ui-refactor, D0.3): mounts a Preact
 * functional component from @allurereport/web-components inside a Vue
 * tree.
 *
 * The design system is Preact — components are functions returning DOM
 * with their own reactivity. Vue hosts them imperatively:
 *  - props flow ONE way (Vue -> Preact); events flow back via callback
 *    props (functions pass through untouched)
 *  - re-renders on every prop change (preact diffs internally — cheap
 *    for atom-scale islands; compose PER ATOM, not one giant island)
 *  - full teardown via render(null) on unmount — unlike web-awesome's
 *    boot-once IIFE, the design system supports proper disposal
 *
 * Usage: <PreactIsland :comp="Tag" :props="{ skin: 'gray' }" />
 * (comp may also be a computed wrapping an async component import — the
 * island renders nothing until the component resolves.)
 */
import { defineComponent, h, onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { h as ph, render, type FunctionalComponent } from 'preact'

type IslandProps = Record<string, unknown>

export const PreactIsland = defineComponent({
  name: 'PreactIsland',
  props: {
    /** the Preact functional component (or async-resolved one) */
    comp: {
      type: Function,
      required: true,
    },
    /** plain object of props for the component (reactive) */
    islandProps: {
      type: Object as () => IslandProps,
      default: () => ({}),
    },
  },
  setup(props) {
    const el = ref<HTMLElement | null>(null)
    let alive = false

    const paint = () => {
      const target = el.value
      if (!target || typeof props.comp !== 'function') return
      const vnode = ph(props.comp as FunctionalComponent<IslandProps>, islandPropsClean(props.islandProps))
      render(vnode, target)
      alive = true
    }

    onMounted(paint)
    // islandProps is reactive: re-render the island on every change.
    // preact's diff keeps this cheap for atom-sized components.
    watchEffect(paint)
    onBeforeUnmount(() => {
      if (alive && el.value) render(null, el.value)
      alive = false
    })

    return () => h('div', { class: 'preact-island', ref: el })
  },
})

/** Vue's reactive proxies can confuse preact's shallow prop handling —
 *  hand over plain values (functions pass through so callback props
 *  keep working). */
function islandPropsClean(props: IslandProps): IslandProps {
  const out: IslandProps = {}
  for (const [key, value] of Object.entries(props)) {
    out[key] = typeof value === 'function' ? value : (value as unknown)
  }
  return out
}
