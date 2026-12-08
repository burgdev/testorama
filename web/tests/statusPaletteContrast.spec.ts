/**
 * THE CHART-STATUS FILLS, PROVEN (improve-dashboards-2 design 4, Q5; the
 * design-system delta's "The chart status fills are proven"): CHART_STATUS_PALETTE
 * is KEYED BY SCHEME (pin 12) and each scheme's map is measured on its own card
 * (--color-bg-primary, read from brand.css through the cascade the badge gate
 * reads) by four laws (pins 13 and 14):
 *
 *   L-A  failed against broken: at least 2.5:1 (WCAG contrast) and 25 L* apart
 *        in each scheme — the named confusion (the old one-map ruled them 1.41:1
 *        and 11 L* apart). The 3:1 non-text floor needs a near-black crimson in
 *        light and a brick at the dark card's own floor: a dead segment.
 *   L-B  worst-first: failed's contrast on its card is the highest of the five.
 *   L-C  the dark silhouette: every dark fill at least 3:1 on the dark card.
 *   L-D  the owner's light call kept: light's broken, passed, skipped and
 *        unknown equal the values of 2026-11-22 by hex.
 *
 * THIS FILE REPLACES the 2026-11-22 pin ("every chart status constant equals
 * the dark binding") that lived in tests/statusContrast.spec.ts; that describe
 * is retired there (e3ecbd45, the agreed patch); the new pin lives HERE, whole.
 *
 * The math is the badge gate's (WCAG relative luminance and contrast,
 * fail-closed on unmeasurable shapes) plus CIE L* from the same luminance:
 * the channel every colour-vision deficiency keeps.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { CHART_STATUS_PALETTE, type StatusPalette } from '@/styles/statusPalette'

const STATUSES = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const
type Status = (typeof STATUSES)[number]
type Scheme = 'light' | 'dark'

/** the owner's values of 2026-11-22 (L-D): light keeps four of five */
const CALLED_2026_11_22: Record<Exclude<Status, 'failed'>, string> = {
  broken: '#e68a80',
  passed: '#8ef2a0',
  skipped: '#c3cbd4',
  unknown: '#efbcff',
}

// ── the card of each scheme: brand.css's --color-bg-primary through a tiny
// cascade resolver (brand theme block → brand :root → the package's) ───────

type Rgba = readonly [number, number, number, number]

const webDir = join(import.meta.dirname, '..')
const brandCss = readFileSync(join(webDir, 'src', 'styles', 'brand.css'), 'utf8')
const pkgCss = readFileSync(join(webDir, 'node_modules', '@allurereport', 'web-components', 'dist', 'index.css'), 'utf8')

function declarations(css: string, selectorRe: RegExp): Map<string, string> {
  const out = new Map<string, string>()
  for (const m of css.matchAll(new RegExp(`${selectorRe.source}\\s*\\{([^{}]*)\\}`, 'g'))) {
    for (const d of m[1]!.matchAll(/(--[a-zA-Z0-9-]+)\s*:\s*([^;{}]+);/g)) out.set(d[1]!, d[2]!.trim())
  }
  return out
}

const brandRoot = declarations(brandCss, /:root(?!\[)/)
const brandLight = declarations(brandCss, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
const brandDark = declarations(brandCss, /:root\[data-theme=['"]?dark['"]?\]/)
const pkgLight = declarations(pkgCss, /:root(?::not\(\[data-theme=dark\]\))?/)
const pkgDark = declarations(pkgCss, /:root\[data-theme=dark\]/)

function resolve(name: string, scheme: Scheme, seen = new Set<string>()): string {
  if (seen.has(name)) throw new Error(`circular var: ${name}`)
  seen.add(name)
  const chain = scheme === 'light'
    ? [brandLight.get(name), brandRoot.get(name), pkgLight.get(name)]
    : [brandDark.get(name), brandRoot.get(name), pkgDark.get(name)]
  const raw = chain.find((v) => v !== undefined)
  if (raw === undefined) throw new Error(`unresolved var in ${scheme}: ${name}`)
  const ref = raw.match(/^var\((--[a-zA-Z0-9-]+)\)$/)
  return ref ? resolve(ref[1]!, scheme, seen) : raw
}

// ── the measure: fail-closed color math (the badge gate's) + CIE L* ────────

function parseHex(v: string): Rgba | null {
  const m = v.match(/^#([0-9a-f]{6})$/i)
  if (!m) return null
  const h = m[1]!
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16), 1]
}

function luminance(c: Rgba): number {
  const lin = [c[0], c[1], c[2]].map((v) => {
    const s = v / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * lin[0]! + 0.7152 * lin[1]! + 0.0722 * lin[2]!
}

/** WCAG contrast ratio of two opaque colors */
function contrast(a: Rgba, b: Rgba): number {
  const x = luminance(a)
  const y = luminance(b)
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05)
}

/** CIE L* (0 black … 100 white) of an opaque color, from its relative luminance */
function lstar(c: Rgba): number {
  const y = luminance(c)
  const d = 6 / 29
  const f = y > d ** 3 ? Math.cbrt(y) : y / (3 * d * d) + 4 / 29
  return 116 * f - 16
}

/** a palette entry as an opaque color; null (UNMEASURABLE, never a silent pass) for any other shape */
function fill(hex: string): Rgba | null {
  return parseHex(hex.trim().toLowerCase())
}

const cardOf = (scheme: Scheme): Rgba => {
  const raw = resolve('--color-bg-primary', scheme)
  const c = fill(raw)
  if (!c) throw new Error(`the ${scheme} card is unmeasurable: ${raw}`)
  return c
}

describe('pin 12 — the chart-status palette is keyed by scheme', () => {
  it('CHART_STATUS_PALETTE is a Record<Scheme, StatusPalette>: one full map for light and one for dark; unstable the same amber in both', () => {
    expect(Object.keys(CHART_STATUS_PALETTE).sort()).toEqual(['dark', 'light'])
    for (const scheme of ['light', 'dark'] as const) {
      const map = CHART_STATUS_PALETTE[scheme] as unknown as Record<string, unknown>
      expect(Object.keys(map).sort(), scheme).toEqual([...STATUSES, 'unstable'].sort())
      for (const s of [...STATUSES, 'unstable'] as const) expect(map[s], `${scheme} ${s}`).toMatch(/^#[0-9a-f]{6}$/i)
    }
    expect(CHART_STATUS_PALETTE.light.unstable).toBe('#f59e0b')
    expect(CHART_STATUS_PALETTE.dark.unstable).toBe('#f59e0b')
    // one map for both themes is refused: the two schemes DIFFER on failed, broken, passed, skipped and unknown
    for (const s of STATUSES) expect(CHART_STATUS_PALETTE.dark[s], s).not.toBe(CHART_STATUS_PALETTE.light[s])
  })
})

describe('pins 13 — L-A, L-B and L-C, measured on each scheme\u2019s own card', () => {
  const schemes: Scheme[] = ['light', 'dark']

  it('the cards are the measured ones (light #f6f8f8, dark #141b1b): a moved card moves every number below', () => {
    expect(resolve('--color-bg-primary', 'light')).toBe('#f6f8f8')
    expect(resolve('--color-bg-primary', 'dark')).toBe('#141b1b')
  })

  for (const scheme of schemes) {
    const pal: StatusPalette = CHART_STATUS_PALETTE[scheme]
    const onCard = (s: Status): number => contrast(fill(pal[s])!, cardOf(scheme))

    it(`${scheme}: L-A — failed against broken at least 2.5:1 and 25 L* apart (measured ${scheme === 'light' ? '2.72 and 28.6' : '2.66 and 29.9'})`, () => {
      const failed = fill(pal.failed)!
      const broken = fill(pal.broken)!
      const ratio = contrast(failed, broken)
      const gap = Math.abs(lstar(failed) - lstar(broken))
      expect(ratio).toBeGreaterThanOrEqual(2.5)
      expect(gap).toBeGreaterThanOrEqual(25)
      expect(ratio).toBeCloseTo(scheme === 'light' ? 2.72 : 2.66, 2)
      expect(gap).toBeCloseTo(scheme === 'light' ? 28.6 : 29.9, 1)
    })

    it(`${scheme}: L-B — failed is the most contrasted fill on its card (${scheme === 'light' ? '6.45' : '9.73'}:1), ahead of every quiet status`, () => {
      for (const s of STATUSES) {
        if (s !== 'failed') expect(onCard('failed'), `failed against ${s}`).toBeGreaterThan(onCard(s))
      }
      expect(onCard('failed')).toBeCloseTo(scheme === 'light' ? 6.45 : 9.73, 2)
    })

    it(`${scheme}: the five fills on the card, the design\u2019s table (light 6.45 / 2.37 / 1.28 / 1.54 / 1.48; dark 9.73 / 3.66 / 7.11 / 3.58 / 4.81)`, () => {
      const table = scheme === 'light' ? [6.45, 2.37, 1.28, 1.54, 1.48] : [9.73, 3.66, 7.11, 3.58, 4.81]
      STATUSES.forEach((s, i) => expect(onCard(s), `${scheme} ${s} on the card`).toBeCloseTo(table[i]!, 2))
    })
  }

  it('dark: L-C — the dark silhouette: every fill at least 3:1 on the dark card (the old dark map put broken at 1.41:1 from failed)', () => {
    const card = cardOf('dark')
    for (const s of STATUSES) expect(contrast(fill(CHART_STATUS_PALETTE.dark[s])!, card), `dark ${s}`).toBeGreaterThanOrEqual(3)
  })

  it('the defect, kept as the red: the 2026-11-22 one-map fails L-A in both schemes (failed #ffaca5 against broken #e68a80: 1.41:1, 11.2 L*)', () => {
    const failed = fill('#ffaca5')!
    const broken = fill('#e68a80')!
    expect(contrast(failed, broken)).toBeCloseTo(1.41, 2)
    expect(Math.abs(lstar(failed) - lstar(broken))).toBeCloseTo(11.2, 1)
    // ... and on the dark card its passed outshone its failed: the pastel mass
    const card = cardOf('dark')
    expect(contrast(fill('#8ef2a0')!, card)).toBeCloseTo(12.77, 2)
    expect(contrast(fill('#8ef2a0')!, card)).toBeGreaterThan(contrast(failed, card))
  })
})

describe('pin 14 — L-D: light keeps the owner\u2019s call of 2026-11-22', () => {
  it("light's broken, passed, skipped and unknown equal the 2026-11-22 values by hex; only failed deepens", () => {
    for (const [s, hex] of Object.entries(CALLED_2026_11_22) as [Exclude<Status, 'failed'>, string][]) {
      expect(CHART_STATUS_PALETTE.light[s], `light ${s}`).toBe(hex)
    }
    expect(CHART_STATUS_PALETTE.light.failed).toBe('#b50f21') // red-day-darken-5: the dialect's own deep red, the AA text step
  })
})
