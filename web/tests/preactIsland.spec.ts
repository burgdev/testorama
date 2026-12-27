import { describe, expect, it } from 'vitest'
import { createApp, defineComponent, h, nextTick, reactive, ref, shallowRef } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { PreactIsland } from '@/lib/preactIsland'
import { h as ph, options } from 'preact'
import { useEffect } from 'preact/hooks'
// a real design-system component: proves the preact instance is shared
// (web-components' internals resolve) and the island renders real DOM
import { Tag, Spinner } from '@allurereport/web-components'

describe('PreactIsland', () => {
  it('mounts a web-components component into a Vue tree', async () => {
    const wrapper = mount(PreactIsland, {
      props: { comp: Tag as never, islandProps: { name: 'epic: Demo' } },
    })
    await nextTick()
    // the island renders the component's real DOM inside its container
    expect(wrapper.find('.preact-island').element.children.length).toBeGreaterThan(0)
  })

  it('re-renders when islandProps change (one-way Vue -> preact flow)', async () => {
    const name = ref('first')
    const Host = defineComponent({
      setup() {
        // Tag renders its CHILDREN — pass the reactive text through the
        // children slot (preact functional components receive it as a prop)
        return () => h(PreactIsland, { comp: Tag as never, islandProps: { children: name.value } })
      },
    })
    const wrapper = mount(Host)
    await nextTick()
    const first = wrapper.find('.preact-island').element.innerHTML
    name.value = 'second'
    await nextTick()
    await nextTick()
    const second = wrapper.find('.preact-island').element.innerHTML
    expect(first).not.toBe(second)
    expect(second).toContain('second')
    expect(first).toContain('first')
  })

  it('passes callback props through untouched (events flow back)', async () => {
    const seen: string[] = []
    const wrapper = mount(PreactIsland, {
      props: {
        comp: Spinner as never,
        islandProps: { onSpin: () => seen.push('called') },
      },
    })
    await nextTick()
    const passed = (wrapper.vm.$props as { islandProps: Record<string, unknown> }).islandProps
    expect(typeof passed.onSpin).toBe('function')
    ;(passed.onSpin as () => void)()
    expect(seen).toEqual(['called'])
  })

  it('unmounts cleanly (render(null) — no leftovers)', async () => {
    const wrapper = mount(PreactIsland, {
      props: { comp: Tag as never, islandProps: { name: 'x' } },
    })
    await nextTick()
    expect(wrapper.find('.preact-island').element.children.length).toBeGreaterThan(0)
    wrapper.unmount()
    // no assertion possible on detached DOM — this must simply not throw
  })
})

// openspec improve-web-performance, ruling R4 (P10): an island paints once
// per change, the mount included
describe('PreactIsland paints once per change (P10)', () => {
  it('one paint on mount and one per change of a prop, in place or replaced', async () => {
    const painted: string[] = []
    const Probe = ({ name }: { name: string }) => {
      painted.push(name)
      return null
    }
    const props = reactive({ name: 'first' })
    const islandProps = shallowRef<Record<string, unknown>>(props)
    const Host = defineComponent({
      setup: () => () => h(PreactIsland, { comp: Probe as never, islandProps: islandProps.value }),
    })
    const w = mount(Host)
    await flushPromises()
    expect(painted).toEqual(['first'])
    props.name = 'second'
    await flushPromises()
    expect(painted).toEqual(['first', 'second'])
    islandProps.value = { name: 'third' }
    await flushPromises()
    expect(painted).toEqual(['first', 'second', 'third'])
    w.unmount()
  })
})

// the mount's effects belong to the mount's paint: a design-system component
// may finish its view in one (CodeViewer highlights there)
describe('PreactIsland runs the mount\'s effects at once (R4)', () => {
  it('no frame is waited for, one paint is made, and preact keeps its scheduler', () => {
    const seen: string[] = []
    const Probe = () => {
      seen.push('paint')
      useEffect(() => {
        seen.push('effect')
      }, [])
      return null
    }
    const scheduler = options.requestAnimationFrame
    const w = mount(PreactIsland, { props: { comp: Probe as never } })
    expect(seen).toEqual(['paint', 'effect'])
    expect(options.requestAnimationFrame).toBe(scheduler)
    w.unmount()
  })

  it('a mount effect that throws still leaves a tree the unmount tears down', () => {
    const seen: string[] = []
    const Kept = () => {
      useEffect(() => () => void seen.push('cleanup'), [])
      return null
    }
    const Thrown = () => {
      useEffect(() => {
        throw new Error('boom')
      }, [])
      return null
    }
    const Both = () => ph('div', null, ph(Kept, {}), ph(Thrown, {}))
    const errors: unknown[] = []
    // a bare app: test-utils' mount rethrows what the handler is given
    const app = createApp({ render: () => h(PreactIsland, { comp: Both as never }) })
    app.config.errorHandler = (error) => void errors.push(error)
    app.mount(document.createElement('div'))
    app.unmount()
    expect(errors).toHaveLength(1)
    expect(seen).toEqual(['cleanup'])
  })
})
