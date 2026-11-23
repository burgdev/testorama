/**
 * useLiveEntity spec (add-design-system S-L, §8.5 row 3): the OPEN
 * entity under live change — update in place with the quiet
 * "Updated just now" line (6s), and the DIRTY LAW'S COUSIN: a live
 * update arriving while the user edits NEVER overwrites; the
 * Reload · Keep editing banner owns the choice.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
// pi-lens-ignore: @typescript-eslint/no-unused-vars
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { useLiveEntity, type UseLiveEntity } from '@/composables/useLiveEntity'

function mountEntity(dirty: () => boolean, quietMs = 6000) {
  let live!: UseLiveEntity
  const Host = defineComponent({
    setup() {
      live = useLiveEntity({ dirty, quietMs })
      return () => h('div')
    },
  })
  const w = mount(Host, { attachTo: document.body })
  return { w, live }
}

describe('useLiveEntity (§8.5 row 3: the open entity)', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('clean hands: the update applies in place, the quiet line arms for 6s', () => {
    const applied: number[] = []
    const { live } = mountEntity(() => false)
    live.apply(() => applied.push(1))
    expect(applied).toEqual([1])
    expect(live.updateSeq.value).toBe(1)
    expect(live.updatedJustNow.value).toBe(true)
    expect(live.conflict.value).toBe(false)
    vi.advanceTimersByTime(6000)
    expect(live.updatedJustNow.value).toBe(false)
  })

  it('a later update re-arms the quiet line', () => {
    const { live } = mountEntity(() => false)
    live.apply(() => {})
    vi.advanceTimersByTime(4000)
    live.apply(() => {})
    vi.advanceTimersByTime(4000) // 8s after the FIRST, 4s after the second
    expect(live.updatedJustNow.value).toBe(true)
    vi.advanceTimersByTime(2000)
    expect(live.updatedJustNow.value).toBe(false)
  })

  it('showChanges() dismisses the quiet line early', () => {
    const { live } = mountEntity(() => false)
    live.apply(() => {})
    live.showChanges()
    expect(live.updatedJustNow.value).toBe(false)
  })

  it('THE CONFLICT LAW: dirty hands — the update NEVER applies; the banner arms', () => {
    const applied: number[] = []
    const { live } = mountEntity(() => true)
    live.apply(() => applied.push(1))
    expect(applied).toEqual([]) // never overwritten
    expect(live.conflict.value).toBe(true)
    expect(live.updatedJustNow.value).toBe(false)
  })

  it('reload(): the banner clears and the LATEST pending truth applies', () => {
    const applied: string[] = []
    const { live } = mountEntity(() => true)
    live.apply(() => applied.push('v1'))
    live.apply(() => applied.push('v2'))
    expect(applied).toEqual([]) // both held while dirty
    live.reload()
    expect(applied).toEqual(['v2']) // the freshest, never the stale v1
    expect(live.conflict.value).toBe(false)
    expect(live.updatedJustNow.value).toBe(true) // the reload is an update too
  })

  it('keepEditing(): the edits win — the banner clears, the pending truth drops', () => {
    const applied: string[] = []
    const { live } = mountEntity(() => true)
    live.apply(() => applied.push('v1'))
    live.keepEditing()
    expect(live.conflict.value).toBe(false)
    expect(applied).toEqual([])
    // reload after Keep editing is a no-op: nothing is pending
    live.reload()
    expect(applied).toEqual([])
  })

  it('a LATER arrival re-arms the banner after Keep editing (new change, new news)', () => {
    const applied: string[] = []
    const { live } = mountEntity(() => true)
    live.apply(() => applied.push('v1'))
    live.keepEditing()
    expect(live.conflict.value).toBe(false)
    live.apply(() => applied.push('v2'))
    expect(live.conflict.value).toBe(true)
    expect(applied).toEqual([])
    live.reload()
    expect(applied).toEqual(['v2'])
  })

  it('the hands go clean later: the next arrival applies directly (no banner)', () => {
    const applied: string[] = []
    let dirty = true
    const { live } = mountEntity(() => dirty)
    live.apply(() => applied.push('v1'))
    expect(live.conflict.value).toBe(true)
    dirty = false // the user saved / discarded
    live.apply(() => applied.push('v2'))
    expect(applied).toEqual(['v2'])
    expect(live.conflict.value).toBe(false)
    expect(live.updatedJustNow.value).toBe(true)
  })

  it('a custom quietMs is honored', () => {
    const { live } = mountEntity(() => false, 1000)
    live.apply(() => {})
    vi.advanceTimersByTime(999)
    expect(live.updatedJustNow.value).toBe(true)
    vi.advanceTimersByTime(1)
    expect(live.updatedJustNow.value).toBe(false)
  })
})
