/**
 * The stable-fact helper's own contract (openspec fix-web-red-set,
 * design 2; the spec's ADDED requirement, "A vitest spec waits on a
 * fact the component publishes"): the wait reaches a published fact
 * and, when the publication is removed, times out naming the fact and
 * the last value it read; a publication held back behind one
 * macrotask is reached by the wait where the instant read fails naming
 * the fact; the mount's own Pinia is the instance a store is read back
 * through (a push on another instance is never seen); the component's
 * own timer is passed once on the fake clock.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { useToastStore } from '@/stores/toast'
import { FACT_BOUND_MS, pastOwnTimer, piniaOf, toastsOf, waitForFact } from './stableFact'

/**
 * the fixture: a button whose click publishes a toast the way a
 * component does, by mode: `request` behind a request the component
 * resolves (one await), `macrotask` held back behind one macrotask,
 * `debounce` behind its own 250 ms timer, `never` the publication
 * removed (the first mutant)
 */
const Publisher = defineComponent({
  props: { mode: { type: String, default: 'request' } },
  setup(props) {
    const toast = useToastStore()
    async function publish(): Promise<void> {
      if (props.mode === 'never') return
      if (props.mode === 'macrotask') {
        setTimeout(() => toast.success('saved'), 0)
        return
      }
      if (props.mode === 'debounce') {
        setTimeout(() => toast.success('saved'), 250)
        return
      }
      await Promise.resolve() // the request's resolve
      toast.success('saved')
    }
    return () => h('button', { 'data-testid': 'publish', onClick: () => void publish() }, 'publish')
  },
})

function mountPublisher(mode = 'request', withPinia = true) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(Publisher, { props: { mode }, global: { plugins: withPinia ? [pinia] : [] } })
  return { w, pinia }
}

const texts = (w: VueWrapper) => toastsOf(w).map((t) => t.text)
const SAVED = 'the toast store carries "saved"'
const savedProbe = (w: VueWrapper) => (): void => expect(texts(w)).toContain('saved')

afterEach(() => {
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('waitForFact: the wait reaches a published fact', () => {
  it('a fact behind a request the component resolves: the assertion follows the wait', async () => {
    const { w } = mountPublisher('request')
    await w.find('[data-testid="publish"]').trigger('click')
    await waitForFact(SAVED, savedProbe(w))
    expect(texts(w)).toEqual(['saved'])
    w.unmount()
  })

  it('the first mutant, the publication removed: the wait times out naming the fact and the last value it read', async () => {
    const { w } = mountPublisher('never')
    await w.find('[data-testid="publish"]').trigger('click')
    const t0 = performance.now()
    await expect(waitForFact(SAVED, savedProbe(w))).rejects.toThrow(
      new RegExp(`waitForFact timed out after ${FACT_BOUND_MS} ms: ${SAVED}\\. Last read: expected \\[\\] to include 'saved'`),
    )
    // the bound is the clock's: the wait took about the bound, never more
    const waited = performance.now() - t0
    expect(waited).toBeGreaterThanOrEqual(FACT_BOUND_MS - 50)
    expect(waited).toBeLessThan(FACT_BOUND_MS + 1000)
    w.unmount()
  })

  it('the second mutant, the publication held back behind one macrotask: the instant read fails naming the fact and the wait reaches it', async () => {
    const { w } = mountPublisher('macrotask')
    await w.find('[data-testid="publish"]').trigger('click')
    // the early read restored: the click's own flush does not reach the push
    expect(savedProbe(w)).toThrow(/expected \[\] to include 'saved'/)
    await waitForFact(SAVED, savedProbe(w))
    expect(texts(w)).toEqual(['saved'])
    w.unmount()
  })
})

describe('piniaOf and toastsOf: the mount\'s own Pinia instance', () => {
  it('piniaOf returns the instance the mount installed; toastsOf reads the toast store through it', () => {
    const { w, pinia } = mountPublisher()
    expect(piniaOf(w)).toBe(pinia)
    useToastStore(pinia).success('through the mount')
    expect(texts(w)).toEqual(['through the mount'])
    w.unmount()
  })

  it('a push on another instance is never read: the component\'s own push lands on its mount\'s instance, a store activated later is invisible to the reader', async () => {
    const { w } = mountPublisher()
    // another Pinia becomes the active one after the mount (the
    // detectionPolicyForm lesson: under load it was another instance,
    // and no wait could ever see the fact written there)
    setActivePinia(createPinia())
    useToastStore().success('elsewhere')
    expect(texts(w)).toEqual([])
    await w.find('[data-testid="publish"]').trigger('click')
    await waitForFact(SAVED, savedProbe(w))
    expect(texts(w)).toEqual(['saved'])
    w.unmount()
  })

  it('a mount that installed no Pinia is named, never a silent undefined', () => {
    const { w } = mountPublisher('request', false)
    expect(() => piniaOf(w)).toThrow(/piniaOf: the mount installed no Pinia/)
    w.unmount()
  })
})

describe('pastOwnTimer: a fact behind the component\'s own timer', () => {
  it('the fake clock installed before the action, the timer passed once, then ONE read', async () => {
    vi.useFakeTimers()
    const { w } = mountPublisher('debounce')
    await w.find('[data-testid="publish"]').trigger('click')
    // the timer is armed and the fact is not published yet
    expect(texts(w)).toEqual([])
    await pastOwnTimer(250)
    expect(texts(w)).toEqual(['saved'])
    w.unmount()
  })

  it('without the fake clock the helper is named, never a silent no-op', async () => {
    await expect(pastOwnTimer(250)).rejects.toThrow(/pastOwnTimer: install the fake clock \(vi\.useFakeTimers\(\)\) before the action/)
  })
})
