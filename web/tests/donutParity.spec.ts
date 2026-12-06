/**
 * Donut parity pins (fix-report-overview DESIGN §5.5): StatusDonut is
 * a PORT of the vendored oracle's own d3pie math — this spec pins the
 * port against the oracle BUNDLE (the attachments-conformance
 * pattern: the vendored file is read and its geometry asserted, so a
 * re-vendoring that drifts the geometry fails HERE first), plus the
 * center figure's floor rule (formatPassShare) and the compact
 * numerals' truncate law (compactCount).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { formatPassShare, compactCount } from '../src/lib/format'

const ORACLE = join(import.meta.dirname, '..', '..', 'internal', 'reports', 'vendor', 'awesome')
const bundleFile = 'app-4b6bc06b227d316516c2.js'
const bundle = readFileSync(join(ORACLE, bundleFile), 'utf8')
const donutSrc = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'report', 'StatusDonut.vue'), 'utf8')

describe('the oracle bundle carries Allure\'s exact ring geometry', () => {
  it('arc(): innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(.03)', () => {
    expect(bundle).toContain('innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(.03)')
  })
  it('pie(): padAngle(.03) + ASCENDING sortValues (smallest slice first)', () => {
    expect(bundle).toContain('.padAngle(.03).sortValues(((e,t)=>e-t))')
  })
  it('the center figure floors to two decimals (the 3.16 success rate)', () => {
    expect(bundle).toContain('((e,t)=>Math.floor(e/t*1e4)/100)(e.passed??0,e.total)')
  })
})

describe('our port uses the same four numbers (the conformance law)', () => {
  it('inner 40 / outer 50 / corner 2 / pad 0.03', () => {
    expect(donutSrc).toContain('inner: 40')
    expect(donutSrc).toContain('outer: 50')
    expect(donutSrc).toContain('corner: 2')
    expect(donutSrc).toContain('pad: 0.03')
  })
  it('slices sort ascending, from 12 o\'clock (d3\'s own convention)', () => {
    expect(donutSrc).toContain('.sortValues((a, b) => a - b)')
  })
  it('paints the theme chart-fill tokens (the designer\'s recommendation)', () => {
    expect(donutSrc).toContain('--color-status-${d.data.status}-chart-fill')
  })
})

/** one rule's declarations out of the scoped style block (the rule's own
 *  selector at line start, so `.sweep` is the rest rule and never the
 *  `.donut-wrap:not(.mounted) .sweep` dash-out that ends with the same
 *  word) */
function styleRule(selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const body = new RegExp(`(?:^|\\n)${escaped}\\s*\\{([^}]*)\\}`).exec(donutSrc)?.[1]
  expect(body, `the ${selector} rule exists in StatusDonut.vue`).toBeDefined()
  return body ?? ''
}

describe('the reveal mask is complete at rest (fix-overview-donut-ring design 3, P3)', () => {
  it('the .sweep rule rests at offset 0, and the dash-out sits only under .donut-wrap:not(.mounted)', () => {
    expect(styleRule('.sweep')).toMatch(/stroke-dashoffset:\s*0\s*;/)
    const dashed = [...donutSrc.matchAll(/([^{}]+)\{[^}]*stroke-dashoffset:\s*v-bind\(['"]SWEEP_LEN['"]\)[^}]*\}/g)].map((m) =>
      m[1].trim(),
    )
    expect(dashed, 'the rules that dash the sweep out').toEqual(['.donut-wrap:not(.mounted) .sweep'])
  })
})

describe('reduced motion lands the ring complete (fix-overview-donut-ring design 3, P4)', () => {
  it('the .sweep transition names the draw token and the ease, carries no literal duration, and the file has no keyframes', () => {
    const transition = /transition:\s*([^;]+);/.exec(styleRule('.sweep'))?.[1] ?? ''
    expect(transition, 'the transition names the draw token').toContain('var(--tor-motion-draw)')
    expect(transition, 'the transition names the ease').toContain('var(--tor-ease-out)')
    // scoped to the transition: the head doc may spell the token\'s value out
    expect(transition, 'no literal duration in the sweep transition').not.toMatch(/\d(\.\d+)?m?s\b/)
    expect(donutSrc, 'a transition over the token, never a private keyframe').not.toContain('@keyframes')
  })
})

describe('formatPassShare — the floor rule (996/1000 is never "100%")', () => {
  it.each([
    [{ passed: 996, total: 1000 }, '99.6%'],
    [{ passed: 999, total: 1000 }, '99.9%'],
    [{ passed: 6, total: 10 }, '60%'],
    [{ passed: 36, total: 42 }, '85.71%'],
    [{ passed: 10, total: 10 }, '100%'],
    [{ passed: 0, total: 5 }, '0'],
  ])('%j → %s', (counts, want) => {
    expect(formatPassShare(counts)).toBe(want)
  })
  it('0 total reads the EMPTY_VALUE dash (our empty law)', () => {
    expect(formatPassShare({ passed: 0, total: 0 })).toBe('—')
  })
})

describe('compactCount — truncate, never round', () => {
  it.each([
    [11980, '11.9k'],
    [12480, '12.4k'],
    [99999, '99.9k'],
    [100000, '100k'],
    [9480, '9,480'], // 4 digits never compact
  ])('%d → %s', (n, want) => {
    expect(compactCount(n)).toBe(want)
  })
  it('passed < total NEVER reads equal after compaction (the probe\'s honesty case)', () => {
    expect(compactCount(12480)).not.toBe(compactCount(11980))
    expect(compactCount(99999)).not.toBe(compactCount(100000))
  })
})
