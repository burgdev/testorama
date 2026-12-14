import { describe, expect, it } from 'vitest'
import { allureDuration } from '@/lib/format'

/** fix-report-steps fix round (the review's port gap): allureDuration
 *  must be BYTE-identical to the vendored dist's formatter (the
 *  minified `f` in @allurereport/web-components/dist/time-*.js):
 *  units [d (⌊ms/864e5⌋), h (⌊ms/36e5⌋ % 24), m (%60), s (%60), ms
 *  (round %1e3)], undefined → "unknown", < 0.5ms → "0s", the first
 *  nonzero unit + exactly one more, space-joined. The port had missed
 *  the day unit and the %24 hour wrap ("25h" instead of "1d 1h"). */
describe('allureDuration — the vendored formatter, pinned', () => {
  it('the matched edges: undefined → unknown, sub-0.5ms → 0s', () => {
    expect(allureDuration(undefined)).toBe('unknown')
    expect(allureDuration(0)).toBe('0s')
    expect(allureDuration(0.4)).toBe('0s')
  })

  it('single-unit values render bare', () => {
    expect(allureDuration(500)).toBe('500ms')
    expect(allureDuration(340)).toBe('340ms')
  })

  it('two components: the first nonzero unit + the next smaller one', () => {
    expect(allureDuration(12340)).toBe('12s 340ms')
    expect(allureDuration(90000)).toBe('1m 30s')
    expect(allureDuration(7200000)).toBe('2h 0m')
    expect(allureDuration(60000)).toBe('1m 0s')
  })

  it('days wrap the hours at 24 (the fix: 25h is "1d 1h", never "25h")', () => {
    expect(allureDuration(25 * 36e5)).toBe('1d 1h') // 90_000_000ms
    expect(allureDuration(864e5)).toBe('1d 0h') // exactly one day
    expect(allureDuration(864e5 + 36e5)).toBe('1d 1h')
    // 3d 23h 59m 59s 999ms → the first two components only
    expect(allureDuration(3 * 864e5 + 23 * 36e5 + 59 * 6e4 + 59999)).toBe('3d 23h')
  })
})
