/**
 * The toast pipeline spec (add-design-system S-L, §8.5 off-screen row
 * + §7.6 zen): LIVE toasts coalesce to at most one per source per 5s
 * (counts tick, text pluralizes, TTL re-arms from the last bump), and
 * they QUEUE while zen is active, replaying batch-coalesced on exit.
 * Plain push() keeps its immediate, never-coalesced contract.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useToastStore } from '@/stores/toast'

describe('toast coalescing (one per source per 5s)', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('one push creates one toast; a same-source push inside 5s MERGES (count ticks, text pluralizes)', () => {
    const s = useToastStore()
    const textFor = (n: number) => (n === 1 ? 'Testrun finished' : `${n} testruns finished`)
    s.pushLive('testrun.finished', textFor)
    expect(s.toasts).toHaveLength(1)
    expect(s.toasts[0]!.text).toBe('Testrun finished')
    vi.advanceTimersByTime(1000)
    s.pushLive('testrun.finished', textFor)
    s.pushLive('testrun.finished', textFor)
    expect(s.toasts).toHaveLength(1) // ONE per source per 5s
    expect(s.toasts[0]!.text).toBe('3 testruns finished')
    expect(s.toasts[0]!.count).toBe(3)
  })

  it('a merged toast lives its full TTL from the LAST bump', () => {
    const s = useToastStore()
    s.pushLive('src', (n) => `x${n}`)
    vi.advanceTimersByTime(3000) // 3.5s TTL would die at 3.5s
    s.pushLive('src', (n) => `x${n}`) // bump at 3s: TTL re-arms
    vi.advanceTimersByTime(3000) // 6s total, 3s past the bump — still alive
    expect(s.toasts).toHaveLength(1)
    vi.advanceTimersByTime(1000) // 4s past the bump: expired (3.5s ttl)
    expect(s.toasts).toHaveLength(0)
  })

  it('after the 5s window a NEW toast for the source appears (an error-kind toast outlives the window)', () => {
    const s = useToastStore()
    // error toasts live 6s — LONGER than the 5s window, so the merge
    // check is what must refuse the bump, not the expiry
    s.pushLive('src', (n) => `x${n}`, 'error')
    vi.advanceTimersByTime(5500) // window expired, toast still alive
    s.pushLive('src', (n) => `x${n}`, 'error')
    expect(s.toasts).toHaveLength(2)
    expect(s.toasts[1]!.count).toBe(1) // the second window counts fresh
    // and inside the window the pair MERGES again
    s.pushLive('src', (n) => `x${n}`, 'error')
    expect(s.toasts).toHaveLength(2)
    expect(s.toasts[1]!.count).toBe(2)
  })

  it('different sources never merge', () => {
    const s = useToastStore()
    s.pushLive('testrun.finished', () => 'run')
    s.pushLive('mention', () => 'mention')
    expect(s.toasts).toHaveLength(2)
  })

  it('plain push() stays immediate and never coalesces (the ~20 existing call sites)', () => {
    const s = useToastStore()
    s.error('boom one')
    s.error('boom two')
    expect(s.toasts).toHaveLength(2)
    expect(s.toasts.map((t) => t.text)).toEqual(['boom one', 'boom two'])
  })

  it('dismiss clears the toast (the timer dies with it)', () => {
    const s = useToastStore()
    s.pushLive('src', () => 'x')
    const id = s.toasts[0]!.id
    s.dismiss(id)
    expect(s.toasts).toHaveLength(0)
    vi.advanceTimersByTime(10_000)
    expect(s.toasts).toHaveLength(0) // no zombie resurrection
  })
})

describe('THE ZEN QUEUE (queue during zen, replay on exit)', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('live pushes queue while zen is active — nothing shows', () => {
    const s = useToastStore()
    s.setZen(true)
    s.pushLive('testrun.finished', (n) => `${n} finished`)
    s.pushLive('mention', () => 'mentioned')
    expect(s.toasts).toHaveLength(0)
    expect(s.queue).toHaveLength(2)
  })

  it('exit replays the queue — batch-coalesced per source, freshest text', () => {
    const s = useToastStore()
    s.setZen(true)
    s.pushLive('testrun.finished', (n) => (n === 1 ? 'Testrun finished' : `${n} testruns finished`))
    s.pushLive('testrun.finished', (n) => (n === 1 ? 'Testrun finished' : `${n} testruns finished`))
    s.pushLive('testrun.finished', (n) => (n === 1 ? 'Testrun finished' : `${n} testruns finished`))
    s.pushLive('mention', () => 'mentioned')
    expect(s.queue).toHaveLength(2) // merged per source while queued
    s.setZen(false)
    expect(s.toasts).toHaveLength(2) // replay: one per source
    const run = s.toasts.find((t) => t.source === 'testrun.finished')!
    expect(run.text).toBe('3 testruns finished')
    expect(run.count).toBe(3)
    expect(s.queue).toHaveLength(0)
  })

  it('replayed toasts carry their TTL (they expire, not linger)', () => {
    const s = useToastStore()
    s.setZen(true)
    s.pushLive('src', () => 'x')
    s.setZen(false)
    expect(s.toasts).toHaveLength(1)
    vi.advanceTimersByTime(3500)
    expect(s.toasts).toHaveLength(0)
  })

  it('a second zen session queues again after a replay', () => {
    const s = useToastStore()
    s.setZen(true)
    s.pushLive('src', () => 'x')
    s.setZen(false)
    expect(s.toasts).toHaveLength(1)
    s.setZen(true)
    s.pushLive('other', () => 'y')
    expect(s.toasts).toHaveLength(1) // the replayed one stays, the new one queues
    expect(s.queue).toHaveLength(1)
  })

  it('the queue is capped: the OLDEST whole sources drop', () => {
    const s = useToastStore()
    s.setZen(true)
    for (let i = 0; i < 45; i++) s.pushLive(`src-${i}`, () => `x${i}`)
    expect(s.queue).toHaveLength(40)
    expect(s.queue[0]!.source).toBe('src-5') // the five oldest dropped
    expect(s.queue.at(-1)!.source).toBe('src-44')
  })

  it('setZen(false) with an empty queue is a no-op (idempotent exits)', () => {
    const s = useToastStore()
    s.setZen(false)
    expect(s.toasts).toHaveLength(0)
  })
})
