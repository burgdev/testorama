import { describe, expect, it } from 'vitest'
import { relTime, relTimeUntil } from '@/lib/format'

/** C10 (openspec fix-settings-small-defects, design R9): a coming moment
 *  reads "in" and its largest whole unit, cut and never rounded up, in
 *  the units of `relTime` ("in 40s", "in 5m", "in 3h", "in 1d", "in 2mo",
 *  "in 1y"); a moment that has passed reads as `relTime` says it. M15
 *  (the unit rounded up) reds here: 44h is "in 1d", never "in 2d"; 29d
 *  23h is "in 29d", never "in 1mo". One instant, passed in: the cell
 *  reads the function, never the wall clock. */
const NOW = Date.UTC(2026, 11, 29, 12)
const S = 1_000
const M = 60 * S
const H = 60 * M
const D = 24 * H
const MO = 30 * D

describe('relTimeUntil: a coming moment reads forward (C10)', () => {
  it('seconds: cut from the first whole second to the minute', () => {
    expect(relTimeUntil(NOW + 500, NOW)).toBe('in 0s')
    expect(relTimeUntil(NOW + 1_500, NOW)).toBe('in 1s')
    expect(relTimeUntil(NOW + 9 * S, NOW)).toBe('in 9s')
    expect(relTimeUntil(NOW + 40 * S, NOW)).toBe('in 40s')
    expect(relTimeUntil(NOW + 59 * S + 999, NOW)).toBe('in 59s')
  })

  it('each edge is the larger unit, whole: 60s, 60m, 24h, 30d, 12mo', () => {
    expect(relTimeUntil(NOW + 60 * S, NOW)).toBe('in 1m')
    expect(relTimeUntil(NOW + 59 * M + 59 * S + 999, NOW)).toBe('in 59m')
    expect(relTimeUntil(NOW + 60 * M, NOW)).toBe('in 1h')
    expect(relTimeUntil(NOW + 23 * H + 59 * M + 59 * S, NOW)).toBe('in 23h')
    expect(relTimeUntil(NOW + 24 * H, NOW)).toBe('in 1d')
    expect(relTimeUntil(NOW + 29 * D + 23 * H, NOW)).toBe('in 29d')
    expect(relTimeUntil(NOW + 30 * D, NOW)).toBe('in 1mo')
    expect(relTimeUntil(NOW + 11 * MO + 29 * D, NOW)).toBe('in 11mo')
    expect(relTimeUntil(NOW + 12 * MO, NOW)).toBe('in 1y')
    expect(relTimeUntil(NOW + 2 * 12 * MO + 5 * MO, NOW)).toBe('in 2y')
  })

  it('cut, never rounded up: the design\'s words, and the near misses stay below', () => {
    expect(relTimeUntil(NOW + 5 * M + 30 * S, NOW)).toBe('in 5m')
    expect(relTimeUntil(NOW + 3 * H + 59 * M, NOW)).toBe('in 3h')
    // the cell's own session: good for 44 hours
    expect(relTimeUntil(NOW + 44 * H, NOW)).toBe('in 1d')
    expect(relTimeUntil(NOW + 47 * H + 59 * M, NOW)).toBe('in 1d')
    expect(relTimeUntil(NOW + 2 * MO + 29 * D, NOW)).toBe('in 2mo')
    expect(relTimeUntil(NOW + 12 * MO - S, NOW)).toBe('in 11mo')
  })

  it('now and the past read as relTime says: "just now" under 10s, then ago', () => {
    expect(relTimeUntil(NOW, NOW)).toBe('just now')
    expect(relTimeUntil(NOW - 5 * S, NOW)).toBe('just now')
    expect(relTimeUntil(NOW - 40 * S, NOW)).toBe('40s ago')
    // the cell's other session: ended four hours ago
    expect(relTimeUntil(NOW - 4 * H, NOW)).toBe('4h ago')
    expect(relTimeUntil(NOW - 310 * D, NOW)).toBe('10mo ago')
    expect(relTimeUntil(NOW - 44 * H, NOW)).toBe(relTime(NOW - 44 * H, NOW))
  })

  it('no moment reads nothing, as relTime does', () => {
    expect(relTimeUntil(undefined, NOW)).toBe('')
    expect(relTimeUntil(0, NOW)).toBe('')
    expect(relTime(undefined, NOW)).toBe('')
  })

  it('relTime keeps its floor: a clock a second ahead of the reader\'s reads "just now" in a list of runs', () => {
    expect(relTime(NOW + S, NOW)).toBe('just now')
    expect(relTime(NOW + 9 * S, NOW)).toBe('just now')
    expect(relTime(NOW + 44 * H, NOW)).toBe('just now')
  })
})
