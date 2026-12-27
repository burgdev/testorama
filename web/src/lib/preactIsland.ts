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
import { h as ph, options, render, type ComponentChild, type FunctionalComponent } from 'preact'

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
      const mounting = !alive
      // alive first: a mount effect that throws still leaves a tree to tear down
      alive = true
      if (mounting) renderThenEffects(vnode, target)
      else render(vnode, target)
    }

    // ONE PAINT PER CHANGE (openspec improve-web-performance, ruling R4):
    // the effect starts once the container is there, so its first run is
    // the mount's paint; islandProps is reactive, so every change re-runs
    // it. preact's diff keeps this cheap for atom-sized components.
    onMounted(() => watchEffect(paint))
    onBeforeUnmount(() => {
      if (alive && el.value) render(null, el.value)
      alive = false
    })

    return () => h('div', { class: 'preact-island', ref: el })
  },
})

/** A first paint whose effects run now. preact holds an effect to the
 *  next frame unless the component renders again, and a design-system
 *  component may finish its view in one (CodeViewer highlights there):
 *  held, the reader sees a frame of the unfinished view. The scheduler
 *  preact asks for that frame is borrowed for this one render, so the
 *  effects run without a second paint. */
function renderThenEffects(vnode: ComponentChild, target: HTMLElement) {
  const scheduler = options.requestAnimationFrame
  let runEffects: (() => void) | undefined
  options.requestAnimationFrame = (run) => {
    runEffects = run
  }
  try {
    render(vnode, target)
  } finally {
    options.requestAnimationFrame = scheduler
  }
  runEffects?.()
}

/** Shallow-copy the props object so the island never holds a Vue
 *  reactive proxy (functions and all — copying entries verbatim is the
 *  whole point; values stay live because paint() re-runs on changes). */
function islandPropsClean(props: IslandProps): IslandProps {
  return { ...props }
}
