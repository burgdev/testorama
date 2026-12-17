/**
 * Donut parity pins (fix-report-overview DESIGN §5.5): StatusDonut is
 * a PORT of the vendored oracle's own d3pie math — this spec pins the
 * port against the oracle BUNDLE (the attachments-conformance
 * pattern: the vendored file is read and its geometry asserted, so a
 * re-vendoring that drifts the geometry fails HERE first), plus the
 * center figure's floor rule (formatPassShare) and the compact
 * numerals' truncate law (compactCount).
 *
 * RE-PINNED AT 3.34.1 (openspec update-vendored-allure-report, task
 * 6.2): the bundle is read through manifest.json's main.js (no hashed
 * name in this source); the ring geometry literal survives verbatim; the
 * ascending sort lost one parenthesis (re-pinned). TWO FACTS MOVED, and
 * each is a RULING in the change's design (§10) with a queue entry —
 * never only a header here: (1) THE SUCCESS RATE: the 3.34.1 oracle's is
 * passed over passed + failed + broken with no floor (allure3#937),
 * computed by the release's GENERATOR (web-commons@3.34.1's
 * getPieChartValues: Math.floor(rate*10000+1e-7)/100) and carried in
 * widgets/pie_chart.json's `percentage`, which the viewer's ring reads
 * and prints; OURS STAYS passed over total, floored to two decimals
 * (formatPassShare) — a recorded difference, the queue entry "revisit
 * the success-rate rule" holding the adoption. (2) THE RING'S DATA
 * CONSTRUCTION moved into that generator too: `statusesList.filter(status
 * => !!stats[status]).map(status => ({status,count:stats[status]}))` over
 * d3Pie (value count, padAngle .03, ascending sortValues — d3's stable
 * sort keeps the statusesList order among equal counts), the arcs
 * rendered to `d` paths the viewer reads as `slices`; at 3.16.0 the
 * viewer built the data itself (`bA.filter(...).map(...)`). The raw-order
 * law (fix-donut-tie-order design 3) is the generator's now; the
 * statusesList it reads is still this bundle's (the bA getter).
 *
 * fix-donut-tie-order design 3, P6: the ring's RAW order is read here
 * too — the oracle's `statusesList` out of the bundle (`bA`, the
 * core-api constants export, and the ring's `bA.filter(...).map(...)`),
 * ours out of the `status:` entries of `parts` — because d3's sort is
 * stable and equal counts keep the raw order. statusDonut.spec.ts's P2
 * computes its strings over its OWN literal: reorder that literal with
 * the component and P2 stays green; THIS pin reads the bundle, so the
 * pair cannot both drift.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { formatPassShare, compactCount } from '../src/lib/format'

const ORACLE = join(import.meta.dirname, '..', '..', 'internal', 'reports', 'vendor', 'awesome')
// the entry bundle as the build's manifest names it — never a hashed name here
const bundleFile = JSON.parse(readFileSync(join(ORACLE, 'manifest.json'), 'utf8'))['main.js'] as string
const bundle = readFileSync(join(ORACLE, bundleFile), 'utf8')
const donutSrc = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'report', 'StatusDonut.vue'), 'utf8')

describe('the oracle bundle carries Allure\'s exact ring geometry', () => {
  it('arc(): innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(.03)', () => {
    expect(bundle).toContain('innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(.03)')
  })
  it('pie(): padAngle(.03) + ASCENDING sortValues (smallest slice first)', () => {
    // 3.34.1's spelling lost one parenthesis (3.16.0: sortValues(((e,t)=>e-t)))
    expect(bundle).toContain('.padAngle(.03).sortValues((e,t)=>e-t)')
  })
  it('the center figure is the GENERATOR\'s at 3.34.1 (a RULING — ours stays): the ring reads `percentage`; the 3.16 floor literal is gone', () => {
    // the viewer's ring component takes the generator's precomputed slices
    // and percentage (design §10: the oracle's success rate moved to passed
    // over passed + failed + broken, no floor — a recorded difference)
    expect(bundle).toContain('{slices:e,percentage:t')
    expect(bundle).not.toContain('((e,t)=>Math.floor(e/t*1e4)/100)(e.passed??0,e.total)')
    expect(donutSrc).toContain('formatPassShare')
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

/** the oracle's `statusesList`, read from the bundle: webpack's export
 *  getter binds the minified export name to the module's local
 *  (`bA:function(){return r}`), and that local is the array literal the
 *  module declares (`const r=["failed",...]`). Bound through the getter,
 *  never by the literal alone: the bundle spells the five statuses three
 *  times, and only this one is the export the ring reads. */
function oracleStatusesList(): string[] {
  const getter = /bA:function\(\)\{return (\w+)\}/.exec(bundle)
  const local = getter?.[1]
  expect(local, 'the bundle binds its statusesList export (bA) to a local').toBeDefined()
  // the local's declaration is read INSIDE the getter's own webpack module:
  // a one-letter minified name recurs across the bundle (3.34.1 spells
  // `const n=[…]` in many modules), and only the module's own is the export's
  const at = getter?.index ?? 0
  const moduleStart = bundle.lastIndexOf(':function(e,t,r){"use strict";', at)
  const moduleEnd = bundle.indexOf(':function(e,t,r){"use strict";', at)
  const literal = new RegExp(`const ${local}=\\[([^\\]]+)\\]`).exec(bundle.slice(moduleStart, moduleEnd < 0 ? undefined : moduleEnd))?.[1]
  expect(literal, `the getter's own module declares the statusesList local (const ${local}=[...])`).toBeDefined()
  return (literal ?? '').split(',').map((s) => s.replaceAll('"', ''))
}

/** the ring's anatomy at 3.34.1: the component takes the generator's
 *  precomputed `slices` and `percentage` (its destructured props, the
 *  minifier's names read) — the data construction (`statusesList.filter
 *  (...).map(...)`, then d3Pie) lives in web-commons@3.34.1's generator
 *  now; at 3.16.0 the bundle carried it over `bA` */
const ORACLE_RING_READS_SLICES = /\{slices:\w+,percentage:\w+,className:\w+,i18n:\w+=\w+\.d\}/

/** the `status:` entries of our `parts` raw list, in source order (the
 *  list d3's stable sort keeps among equal counts) */
function ourRawOrder(): string[] {
  const body = /const parts = computed\(\(\) => \{([\s\S]*?)\n\}\)/.exec(donutSrc)?.[1]
  expect(body, 'StatusDonut.vue declares `parts` as a computed').toBeDefined()
  return [...(body ?? '').matchAll(/\{\s*status:\s*'([a-z]+)',\s*count:\s*props\.\w+\s*\}/g)].map((m) => m[1])
}

describe('the raw order is the oracle\'s statusesList (fix-donut-tie-order design 3, P6)', () => {
  it('the bundle: bA is the five statuses in statusesList order, and the ring reads the generator\'s precomputed slices', () => {
    expect(oracleStatusesList(), 'statusesList, the oracle\'s order').toEqual(['failed', 'broken', 'passed', 'skipped', 'unknown'])
    expect(bundle, 'the ring\'s precomputed anatomy: {slices, percentage, …}').toMatch(ORACLE_RING_READS_SLICES)
  })
  it('ours: the parts raw list\'s status entries read in that order (the stable sort keeps it among equal counts)', () => {
    const ours = ourRawOrder()
    expect(ours, 'the parts raw list, by status, in source order').toEqual(oracleStatusesList())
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
