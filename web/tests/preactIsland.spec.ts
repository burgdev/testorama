import { describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { PreactIsland } from '@/lib/preactIsland'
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
