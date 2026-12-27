/**
 * openspec improve-web-performance, P13 (ruling R6): a part whose code
 * loads late stands in its own box from the first frame, and a fetch that
 * fails shows the section's error with Retry in that box.
 */
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, type Component } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { latePart } from '@/lib/latePart'
import LateFailure from '@/components/late/LateFailure.vue'

type Module = { default: Component }

/** the part's code as a promise the test settles */
function deferredLoad() {
  const asks: { resolve: (m: Module) => void; reject: (e: unknown) => void }[] = []
  const load = vi.fn(
    () =>
      new Promise<Module>((resolve, reject) => {
        asks.push({ resolve, reject })
      }),
  )
  return { load, asks }
}

const Held = defineComponent({ setup: () => () => h('div', { class: 'held' }) })
const Part = defineComponent({
  props: { text: { type: String, required: true } },
  setup: (props) => () => h('div', { class: 'part' }, props.text),
})

/** the part as a host uses it: its class sizes the box */
function host(Late: Component) {
  return mount({ render: () => h(Late, { class: 'box', text: 'drawn' }) })
}

describe('a late part', () => {
  it('stands in its box, then is drawn there with what the host gave it', async () => {
    const { load, asks } = deferredLoad()
    const Late = latePart(load, { held: Held, failed: 'It did not load' })
    expect(load).not.toHaveBeenCalled() // nothing is asked until it is drawn
    const w = host(Late)
    expect(w.find('.held').classes()).toContain('box')
    asks[0]!.resolve({ default: Part })
    await flushPromises()
    expect(w.find('.held').exists()).toBe(false)
    expect(w.find('.part').classes()).toContain('box')
    expect(w.find('.part').text()).toBe('drawn')

    // once here, a later one draws at once, with no held frame
    const again = host(Late)
    expect(again.find('.part').exists()).toBe(true)
    expect(load).toHaveBeenCalledTimes(1)
  })

  it('says so in its box when the fetch fails, and Retry asks again', async () => {
    const { load, asks } = deferredLoad()
    const Late = latePart(load, { held: Held, failed: 'It did not load' })
    const w = host(Late)
    asks[0]!.reject(new Error('offline'))
    await flushPromises()
    expect(w.find('[role="alert"]').text()).toBe('It did not load')
    expect(w.findComponent(LateFailure).classes()).toContain('box')
    await w.find('button').trigger('click')
    expect(w.find('.held').exists()).toBe(true)
    expect(load).toHaveBeenCalledTimes(2)
    asks[1]!.resolve({ default: Part })
    await flushPromises()
    expect(w.find('.part').text()).toBe('drawn')
    expect(w.find('[role="alert"]').exists()).toBe(false)
  })

  it('a preload that fails says nothing and the part asks again', async () => {
    const { load, asks } = deferredLoad()
    const Late = latePart(load, { held: Held, failed: 'It did not load' })
    Late.preload()
    asks[0]!.reject(new Error('offline'))
    await flushPromises()
    const w = host(Late)
    expect(load).toHaveBeenCalledTimes(2)
    asks[1]!.resolve({ default: Part })
    await flushPromises()
    expect(w.find('.part').text()).toBe('drawn')
  })
})
