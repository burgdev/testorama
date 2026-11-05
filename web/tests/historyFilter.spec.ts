/**
 * historyFilter lib spec (openspec add-report-v3, task 2.2): the
 * CLIENT-SIDE evaluator over loaded history attempts — same token
 * grammar as the filter bar (lib/rsql), evaluated locally. Pins the
 * field vocabulary (attempt columns, label.<kind>, run properties),
 * the comparison semantics (exact strings, numeric ranges, date
 * literals incl. day bounds), the inner-join rule for absent values,
 * and the raw-token substring fallback.
 */
import { describe, expect, it } from 'vitest'
import { historyFilterHints, matchesHistory, parseDateMs } from '@/lib/historyFilter'
import type { HistoryItem } from '@/api/types'

function row(over: Partial<HistoryItem> = {}): HistoryItem {
  return {
    id: 'r1', caseId: 'c1', stableKey: 'sk', status: 'passed',
    duration: 1200, startMs: 100, stopMs: 1300, retryOf: '', isLatest: true,
    flaky: false, flakyHint: false, seq: 3, createdAt: 1793590000000, name: 'test_checkout',
    fullName: 'com.demo.CheckoutTest.testCheckout',
    testrun: {
      id: 'l1', title: 'nightly #41', lifecycle: 'finished', createdAt: 1793590000000,
      properties: { 'build.name': 'nightly #41', env: 'staging' },
    },
    labels: [{ name: 'platform', value: 'Elara' }],
    ...over,
  } as HistoryItem
}

describe('matchesHistory — attempt columns', () => {
  it('status/name/full_name compare exactly; AND across tokens', () => {
    expect(matchesHistory(row(), 'status==passed')).toBe(true)
    expect(matchesHistory(row(), 'status==failed')).toBe(false)
    expect(matchesHistory(row(), 'status==passed;name==test_checkout')).toBe(true)
    expect(matchesHistory(row(), 'status==passed;name==other')).toBe(false)
    expect(matchesHistory(row(), 'full_name==com.demo.CheckoutTest.testCheckout')).toBe(true)
  })

  it('duration/seq compare numerically (ranges)', () => {
    expect(matchesHistory(row(), 'duration=gt=1000')).toBe(true)
    expect(matchesHistory(row(), 'duration=le=1000')).toBe(false)
    expect(matchesHistory(row(), 'duration==1200')).toBe(true)
    expect(matchesHistory(row(), 'seq=lt=5')).toBe(true)
  })

  it('flaky/retry/latest are boolean', () => {
    expect(matchesHistory(row(), 'latest==true;retry==false')).toBe(true)
    expect(matchesHistory(row(), 'flaky==true')).toBe(false)
    expect(matchesHistory(row(row({ retryOf: 'r0' })), 'retry==true')).toBe(true)
  })
})

describe('matchesHistory — dates', () => {
  it('created/start/stop accept unix ms exactly', () => {
    expect(matchesHistory(row(), 'created==1793590000000')).toBe(true)
    expect(matchesHistory(row(), 'created==1793590000001')).toBe(false)
    expect(matchesHistory(row(), 'stop=ge=1300')).toBe(true)
  })

  it('a YYYY-MM-DD literal spans the whole day (==, =ge=, =le=)', () => {
    // 1793590000000 ms = 2026-11-02T… (UTC-agnostic: day literal of that
    // date in local time still contains the instant)
    const day = new Date(1793590000000)
    const ymd = `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, '0')}-${String(day.getDate()).padStart(2, '0')}`
    expect(matchesHistory(row(), `created==${ymd}`)).toBe(true)
    expect(matchesHistory(row(), `created=ge=${ymd}`)).toBe(true)
    expect(matchesHistory(row(), `created=le=${ymd}`)).toBe(true)
    const past = `${day.getFullYear() - 1}-01-01`
    expect(matchesHistory(row(), `created=ge=${past}`)).toBe(true)
    expect(matchesHistory(row(), `created=le=${past}`)).toBe(false)
  })

  it('RFC3339 literals parse to the instant', () => {
    expect(matchesHistory(row(), 'created=le=2030-01-01T00:00:00Z')).toBe(true)
    expect(matchesHistory(row(), 'created=gt=2030-01-01T00:00:00Z')).toBe(false)
  })

  it('a date RANGE is two tokens ANDed', () => {
    const day = new Date(1793590000000)
    const iso = day.toISOString().slice(0, 10)
    expect(matchesHistory(row(), `created=ge=${iso};created=le=${iso}`)).toBe(true)
    expect(matchesHistory(row(), 'created=ge=2030-01-01;created=le=2031-01-01')).toBe(false)
  })
})

describe('matchesHistory — labels and run properties (inner-join)', () => {
  it('label.<kind> matches present values; absent matches NOTHING (server parity)', () => {
    expect(matchesHistory(row(), 'label.platform==Elara')).toBe(true)
    expect(matchesHistory(row(), 'label.platform==im910')).toBe(false)
    // the kind this attempt lacks: excluded for == AND != (inner join)
    expect(matchesHistory(row(), 'label.suite==checkout')).toBe(false)
    expect(matchesHistory(row(), 'label.suite!=checkout')).toBe(false)
  })

  it("bare keys address the run's properties", () => {
    expect(matchesHistory(row(), 'build.name==nightly #41')).toBe(true)
    expect(matchesHistory(row(), 'env==staging')).toBe(true)
    expect(matchesHistory(row(), 'env!=staging')).toBe(false)
    expect(matchesHistory(row(), 'env=in=(staging,prod)')).toBe(true)
    expect(matchesHistory(row(), 'env=out=(staging,prod)')).toBe(false)
    expect(matchesHistory(row(), 'unknown.key==x')).toBe(false)
  })

  it('run matches the testRun title/externalRef/id', () => {
    expect(matchesHistory(row(), 'run==nightly #41')).toBe(true)
    expect(matchesHistory(row(), 'run==l1')).toBe(true)
    expect(matchesHistory(row(), 'run==other')).toBe(false)
  })
})

describe('matchesHistory — raw tokens', () => {
  it('unparseable tokens read as case-insensitive substring over the identity', () => {
    expect(matchesHistory(row(), 'checkout')).toBe(true)
    expect(matchesHistory(row(), 'CHECKOUT')).toBe(true)
    expect(matchesHistory(row(), 'nightly')).toBe(true) // run title
    expect(matchesHistory(row(), 'zzz')).toBe(false)
  })

  it('empty filter matches everything', () => {
    expect(matchesHistory(row(), '')).toBe(true)
    expect(matchesHistory(row(), '   ')).toBe(true)
  })
})

describe('historyFilterHints', () => {
  it('flags bad number and date literals', () => {
    expect(historyFilterHints('duration==soon')).toEqual(['duration needs a number, got soon'])
    expect(historyFilterHints('created==yesterday')).toEqual([
      'created needs a date (YYYY-MM-DD, RFC3339, or unix ms), got yesterday',
    ])
    expect(historyFilterHints('status==passed;duration=ge=10')).toEqual([])
  })
})

describe('parseDateMs', () => {
  it('day literals expand to bounds; exact literals stay exact', () => {
    const [lo, hi, exact] = parseDateMs('2026-11-02')!
    expect(exact).toBe(false)
    expect(hi - lo).toBe(86_399_999)
    const [a, b, e] = parseDateMs('1793590000000')!
    expect(a).toBe(1793590000000)
    expect(b).toBe(1793590000000)
    expect(e).toBe(true)
    expect(parseDateMs('not a date')).toBeNull()
  })
})
