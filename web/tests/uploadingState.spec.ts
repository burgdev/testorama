/**
 * Uploading state in the runs grid (openspec add-upload-lease): a live
 * run under a warm upload lease renders the live grammar's honest word —
 * the pulsing dot + `uploading` — replacing both the bare `live` guess
 * and the `ended?` inconsistency flag on those rows; `ended?` stays
 * reserved for genuinely inconsistent rows (live, NO warm lease, a
 * stale recorded end time); the duration keeps ticking while uploading.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { TestRunItem } from '@/api/types'
import TestRunTable from '@/components/TestRunTable.vue'
import TestRunCard from '@/components/TestRunCard.vue'

const T0 = 1_700_000_000_000

const run = (over: Partial<TestRunItem> = {}): TestRunItem => ({
  id: 'run_1',
  projectId: 'demo',
  lifecycle: 'live',
  createdAt: T0,
  startedAt: T0,
  counters: {
    passed: 8, failed: 1, broken: 0, skipped: 0, unknown: 0,
    total: 9, flaky: 0, knownFails: 0, newFails: 0,
  },
  resultSeq: 1,
  ...over,
})

describe('the mounted run grid (TestRunTable)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.useFakeTimers()
    vi.setSystemTime(T0 + 60_000)
  })
  afterEach(() => {
    vi.useRealTimers()
    document.body.innerHTML = ''
  })

  const mountTable = (items: TestRunItem[]) =>
    mount(TestRunTable, {
      props: { project: 'demo', items, order: 'created:desc', total: items.length, loadingMore: false },
      global: { stubs: { RouterLink: true } },
    })

  it('a warm-leased run renders dot + uploading, not live, not ended?', () => {
    // ended_at sits an HOUR stale (the seeded-bug shape) — but the
    // lease is warm (refreshed seconds ago): the row is exactly what it
    // looks like, an upload in flight
    const w = mountTable([run({
      id: 'up',
      uploading: true,
      leaseRefreshedAt: T0 + 59_000,
      endedAt: T0 - 3_600_000,
    })])
    const badge = w.find('[data-testid="run-uploading"]')
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toContain('uploading')
    expect(badge.text()).not.toContain('live')
    expect(badge.find('.tor-live-dot').exists()).toBe(true) // the live grammar's dot
    expect(w.find('[data-testrun="up"]').text()).not.toContain('ended?')
    w.unmount()
  })

  it('a plain live run keeps the live word; the ended? flag stays for lease-less stale rows', () => {
    const w = mountTable([
      run({ id: 'plain' }),
      run({ id: 'stale', endedAt: T0 - 3_600_001 }), // live, no lease, >1h stale
    ])
    expect(w.find('[data-testid="run-live"]').text()).toContain('live')
    expect(w.find('[data-testid="run-uploading"]').exists()).toBe(false)
    const stale = w.find('[data-testrun="stale"]')
    expect(stale.text()).toContain('ended?') // genuinely inconsistent: kept
    w.unmount()
  })

  it('the duration ticks while uploading (ended_at is the last result so far, not the end)', () => {
    const w = mountTable([run({
      id: 'up',
      uploading: true,
      endedAt: T0 + 10_000, // results landed 50s ago; session still open
    })])
    const row = w.find('[data-testrun="up"]')
    expect(row.text()).toContain('1m') // ~T0+60s − T0, not frozen at 10s
    w.unmount()
  })
})

describe('the live card (TestRunCard)', () => {
  beforeEach(() => setActivePinia(createPinia()))
  afterEach(() => { document.body.innerHTML = '' })

  it('an uploading card says uploading; the plain live card stays live', () => {
    const up = mount(TestRunCard, {
      props: { testrun: run({ id: 'up', uploading: true, leaseRefreshedAt: T0 }) },
    })
    expect(up.find('.livetag').text()).toContain('uploading')
    up.unmount()
    const plain = mount(TestRunCard, { props: { testrun: run({ id: 'p' }) } })
    expect(plain.find('.livetag').text()).toContain('live')
    plain.unmount()
  })

  it('a finished card names only a finish worth reading: "explicit" shows none, a timeout shows its own', () => {
    const finished = (finishReason: string) =>
      mount(TestRunCard, {
        props: { testrun: run({ lifecycle: 'finished', endedAt: T0 + 1000, finishReason }) },
      })
    const byHand = finished('explicit')
    expect(byHand.find('.reason').exists()).toBe(false)
    expect(byHand.text()).not.toContain('explicit')
    byHand.unmount()
    const timedOut = finished('timeout')
    expect(timedOut.find('.reason').text()).toBe('timeout')
    timedOut.unmount()
  })
})
