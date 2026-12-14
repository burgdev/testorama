/**
 * caseHealth (add-ui-complete review D3/D6): the health default-sort rank,
 * the run-strip points (run order, domain clamped to the data — never
 * padded into the future), and the always-a-value flaky share.
 */
import { describe, expect, it } from 'vitest'
import { flakyShare, healthRank, runStripPoints } from '../src/lib/caseHealth'

describe('healthRank', () => {
  it('ranks failing before flaky before indeterminate before clean', () => {
    const failing = healthRank({ currentStatus: 'failed', flaky: false })
    const broken = healthRank({ currentStatus: 'broken', flaky: false })
    const flaky = healthRank({ currentStatus: 'passed', flaky: true })
    const flakyByPct = healthRank({ currentStatus: 'passed', flaky: false, flakyPct: 0.25 })
    const skipped = healthRank({ currentStatus: 'skipped', flaky: false })
    const unknown = healthRank({ flaky: false })
    const clean = healthRank({ currentStatus: 'passed', flaky: false })
    expect(failing).toBe(0)
    expect(broken).toBe(0)
    expect(flaky).toBe(1)
    expect(flakyByPct).toBe(1)
    expect(skipped).toBe(2)
    expect(unknown).toBe(2)
    expect(clean).toBe(3)
    expect(failing).toBeLessThan(flaky)
    expect(flaky).toBeLessThan(skipped)
    expect(skipped).toBeLessThan(clean)
  })
})

describe('runStripPoints', () => {
  it('orders dots by run time (input may be newest-first)', () => {
    const pts = runStripPoints([
      { status: 'passed', createdAt: 300 },
      { status: 'failed', createdAt: 100 },
      { status: 'passed', createdAt: 200 },
    ])
    expect(pts.map((p) => p.run.createdAt)).toEqual([100, 200, 300])
    expect(pts.map((p) => p.run.status)).toEqual(['failed', 'passed', 'passed'])
  })

  it('clamps the domain to the data: first run 0, last run 1 — no future padding', () => {
    const pts = runStripPoints([
      { status: 'passed', createdAt: 1000 },
      { status: 'failed', createdAt: 1500 },
      { status: 'passed', createdAt: 3000 },
    ])
    expect(pts[0].frac).toBe(0)
    expect(pts[1].frac).toBeCloseTo(0.25)
    expect(pts.at(-1)?.frac).toBe(1)
    // every fraction stays inside the data's own domain
    for (const p of pts) {
      expect(p.frac).toBeGreaterThanOrEqual(0)
      expect(p.frac).toBeLessThanOrEqual(1)
    }
  })

  it('single run sits centered; simultaneous runs collapse to 0', () => {
    expect(runStripPoints([{ status: 'passed', createdAt: 5 }])[0].frac).toBe(0.5)
    const two = runStripPoints([
      { status: 'passed', createdAt: 5 },
      { status: 'failed', createdAt: 5 },
    ])
    expect(two.map((p) => p.frac)).toEqual([0, 0])
  })

  it('empty input is empty', () => {
    expect(runStripPoints([])).toEqual([])
  })
})

describe('flakyShare', () => {
  it('always yields a value: maintained pct, flaky flag fallback, else 0', () => {
    expect(flakyShare({ flaky: false, flakyPct: 0.37 })).toBe(0.37)
    expect(flakyShare({ flaky: true })).toBe(1)
    expect(flakyShare({ flaky: false })).toBe(0)
  })

  it('clamps out-of-range pct into 0..1', () => {
    expect(flakyShare({ flaky: false, flakyPct: 1.4 })).toBe(1)
    expect(flakyShare({ flaky: false, flakyPct: -0.2 })).toBe(0)
  })
})
