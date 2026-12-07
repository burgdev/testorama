/**
 * The status contrast gate (fix-b2-tokens B2-01): every status
 * fill/on-bg pair, computed from the BOUND hexes (brand.css + the
 * package palette it references), measures >= 4.5:1 in BOTH themes —
 * the same drift-proofing move as the font-size gate. The capsule
 * numeral is content text at 12-13px (not large text, no other channel
 * carries the count), so WCAG 1.4.3 applies at 4.5:1; DESIGN.md's
 * Accessibility law binds the same number.
 *
 * THE INK RULING (block-2 judgment, FABLE-DECIDED): the passed fill
 * KEEPS Allure's original green (the owner's a47085c/cdc1fdf
 * Allure-parity call) and the numeral takes a DARK tinted ink —
 * the near-white measured 2.08:1 light / 2.01:1 dark, the dark ink
 * 7.71:1 / 7.97:1. The grammar law: an opaque status fill; the
 * numeral takes whichever ink (near-white or dark) clears 4.5 on
 * that fill. Failed keeps its AA step + near-white. Allure's own
 * awesome report prints dark ink (gray-950) on the same green —
 * the oracle itself carries this grammar.
 *
 * FAIL-CLOSED COLOR MATH (fix-review-shoulds B2R2-01): the round-2
 * review proved the old gate failed OPEN on non-hex values —
 * rgb()/color-mix()/oklch() parsed to NaN channels, and `NaN < 4.5`
 * is false, so a drifted token silently counted as passing (live
 * red: binding failed's ink to oklch() left the old gate 10/10
 * green). Now every measured value goes through parseCssColor():
 * hex (3/4/6/8-digit) and rgb()/rgba() resolve; EVERY other shape is
 * UNMEASURABLE and must be pinned in UNMEASURABLE_ALLOWLIST — the
 * count assertions below fail the moment a new shape arrives, so a
 * skip is always a conscious decision, never a silent pass. Alpha
 * fills composite over the canvas (an 8-digit hex's alpha is never
 * silently dropped, as the B2-04 badge pair already demands).
 *
 * Also gated here (B2-04): the nav badge chip's intent pair
 * (info-text on info-bg-subtle, composited over the canvas) and the
 * CAPSULE GRAMMAR check — SAME-RULE PAIRING everywhere (fix-review-
 * shoulds, the round-2 package blind spots): every rule that paints a
 * `--color-status-<s>-bg` fill must carry the SAME status's `-on-bg`
 * ink in the SAME declaration block (directly or through the rule's
 * own -fg custom property). A fill rule with no color declaration,
 * or a fill and its ink split across two selectors, is an OFFENDER —
 * the old per-block scan passed both silently.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import {
  TONE_TOKENS,
  stateTones,
  type StateKind,
  type StateTone,
  type ToneTokens,
} from '@/lib/stateTones'
import { CHART_STATUS_PALETTE, STATUS_PALETTE } from '@/styles/statusPalette'

const webDir = join(import.meta.dirname, '..')
const brandCss = readFileSync(join(webDir, 'src', 'styles', 'brand.css'), 'utf8')
const baseCss = readFileSync(join(webDir, 'src', 'styles', 'base.css'), 'utf8')
const detailChrome = readFileSync(join(webDir, 'src', 'styles', 'detail-chrome.css'), 'utf8')
// the capsule law's home since fix-report-overview §2a: the unified
// TorStatusCount carries the filled capsule (CounterBar is the thin
// wrapper); the ink gate follows the law
const torStatusCount = readFileSync(join(webDir, 'src', 'components', 'ui', 'TorStatusCount.vue'), 'utf8')
// the nav badge's defect-lane chips (fix-a11y-floors-and-popovers, R9):
// the gate reads the badge rule for its opaque canvas ground
const navBadge = readFileSync(join(webDir, 'src', 'components', 'nav', 'NavBadge.vue'), 'utf8')
const runOverview = readFileSync(
  join(webDir, 'src', 'components', 'report', 'RunOverviewView.vue'),
  'utf8',
)
const pkgCssPath = join(
  webDir,
  'node_modules',
  '@allurereport',
  'web-components',
  'dist',
  'index.css',
)
const pkgCss = readFileSync(pkgCssPath, 'utf8')

const STATUSES = ['failed', 'broken', 'passed', 'skipped', 'unknown'] as const
type Theme = 'light' | 'dark'

// ── a tiny CSS var cascade resolver (brand blocks + package palette) ──────

type Vars = Map<string, string>

/** declarations of every block whose selector matches, merged in source
 *  order (later blocks win, mirroring the cascade for equal specificity) */
function declarations(css: string, selectorRe: RegExp): Vars {
  const out: Vars = new Map()
  // \s*: brand.css spaces its braces, the package css is minified
  const blockRe = new RegExp(`${selectorRe.source}\\s*\\{([^{}]*)\\}`, 'g')
  for (const m of css.matchAll(blockRe)) {
    for (const d of m[1].matchAll(/(--[a-zA-Z0-9-]+)\s*:\s*([^;{}]+);/g)) {
      out.set(d[1], d[2].trim())
    }
  }
  return out
}

const palette = declarations(
  pkgCss,
  /:root(?::not\(\[data-theme=dark\]\)|\[data-theme=dark\])?/,
)
const pkgLight = declarations(pkgCss, /:root:not\(\[data-theme=dark\]\)/)
const pkgDark = declarations(pkgCss, /:root\[data-theme=dark\]/)
// brand.css's :root blocks (theme switch + brand ramp + split tokens)
const brandRoot = declarations(brandCss, /:root(?!\[)/)
// NOTE: brand.css writes [data-theme=dark] unquoted; the embedded copy
// quotes it — the quote is optional so the same regex reads both
const brandLight = declarations(brandCss, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
const brandDark = declarations(brandCss, /:root\[data-theme=['"]?dark['"]?\]/)

/** resolve one custom property to a concrete value for a theme, walking
 *  the seam cascade: brand theme block -> brand :root -> package theme
 *  block -> package :root/palette. var() chains resolve recursively. */
function resolve(name: string, theme: Theme, seen = new Set<string>()): string {
  if (seen.has(name)) throw new Error(`circular var: ${name}`)
  seen.add(name)
  const chain: (string | undefined)[] =
    theme === 'light'
      ? [brandLight.get(name), brandRoot.get(name), pkgLight.get(name), palette.get(name)]
      : [brandDark.get(name), brandRoot.get(name), pkgDark.get(name), palette.get(name)]
  const raw = chain.find((v) => v !== undefined)
  if (raw === undefined) throw new Error(`unresolved var in ${theme}: ${name}`)
  const ref = raw.match(/^var\((--[a-zA-Z0-9-]+)\)$/)
  return ref ? resolve(ref[1], theme, seen) : raw
}

// ── fail-closed CSS color math (B2R2-01) ─────────────────────────────────
//
// The old hexToRgb parseInt'ed ANY string into NaN channels and the
// gate counted NaN as a pass. parseCssColor resolves exactly the
// shapes the token cascade can produce today (hex 3/4/6/8-digit,
// rgb()/rgba() in comma or space form, alpha as number or percent);
// everything else returns null — UNMEASURABLE, never silently passing.

type Rgba = readonly [number, number, number, number] // r,g,b 0-255; a 0-1

function parseHexColor(v: string): Rgba | null {
  const m = v.match(/^#([0-9a-f]{3,8})$/i)
  if (!m) return null
  const h = m[1]!
  if (h.length === 3 || h.length === 4) {
    const r = parseInt(h[0]! + h[0], 16)
    const g = parseInt(h[1]! + h[1], 16)
    const b = parseInt(h[2]! + h[2], 16)
    const a = h.length === 4 ? parseInt(h[3]! + h[3], 16) / 255 : 1
    return [r, g, b, a]
  }
  if (h.length === 6 || h.length === 8) {
    const a = h.length === 8 ? parseInt(h.slice(6, 8), 16) / 255 : 1
    return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16), a]
  }
  return null
}

/** hex + rgb()/rgba() resolve; color-mix()/oklch()/named colors are
 *  null — the gate pins them in UNMEASURABLE_ALLOWLIST instead of
 *  measuring garbage. */
export function parseCssColor(v: string): Rgba | null {
  const s = v.trim()
  const hex = parseHexColor(s)
  if (hex) return hex
  const m = s.match(
    /^rgba?\(\s*([\d.]+%?)\s*[, ]\s*([\d.]+%?)\s*[, ]\s*([\d.]+%?)\s*(?:[,/]\s*([\d.]+%?)\s*)?\)$/i,
  )
  if (!m) return null
  const chan = (c: string): number =>
    c.endsWith('%') ? (parseFloat(c) / 100) * 255 : parseFloat(c)
  const alphaRaw = m[4]
  const a =
    alphaRaw === undefined
      ? 1
      : alphaRaw.endsWith('%')
        ? parseFloat(alphaRaw) / 100
        : parseFloat(alphaRaw)
  if ([chan(m[1]!), chan(m[2]!), chan(m[3]!), a].some((n) => !Number.isFinite(n))) return null
  return [chan(m[1]!), chan(m[2]!), chan(m[3]!), Math.min(1, Math.max(0, a))]
}

function luminance(c: Rgba): number {
  const lin = [c[0], c[1], c[2]].map((v) => {
    const s = v / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * lin[0]! + 0.7152 * lin[1]! + 0.0722 * lin[2]!
}

function contrast(fg: Rgba, bg: Rgba): number {
  const l1 = luminance(fg)
  const l2 = luminance(bg)
  const [hi, lo] = l1 > l2 ? [l1, l2] : [l2, l1]
  return (hi + 0.05) / (lo + 0.05)
}

/** source-over compositing; the base must be opaque (an alpha canvas
 *  under an alpha fill is unmeasurable here — the allowlist catches it) */
function composite(fg: Rgba, baseOpaque: Rgba): Rgba | null {
  if (baseOpaque[3] !== 1) return null
  const a = fg[3]
  const mix = (f: number, b: number) => f * a + b * (1 - a)
  return [mix(fg[0], baseOpaque[0]), mix(fg[1], baseOpaque[1]), mix(fg[2], baseOpaque[2]), 1]
}

/** measure an ink-on-fill pair over a canvas: an alpha fill composites
 *  over the canvas, an alpha ink over the (possibly composited) fill.
 *  null when any value is unmeasurable — never NaN, never a silent pass. */
export function measurePair(inkRaw: string, fillRaw: string, canvasRaw: string): number | null {
  const ink = parseCssColor(inkRaw)
  const fill = parseCssColor(fillRaw)
  const canvas = parseCssColor(canvasRaw)
  if (!ink || !fill || !canvas) return null
  let fillEff = fill
  if (fill[3] < 1) {
    const c = composite(fill, canvas)
    if (!c) return null
    fillEff = c
  }
  let inkEff = ink
  if (ink[3] < 1) {
    const c = composite(ink, fillEff)
    if (!c) return null
    inkEff = c
  }
  return contrast(inkEff, fillEff)
}

// ── the gate ───────────────────────────────────────────────────────────────

interface PairReport {
  /** measured pairs below 4.5:1, one line each */
  lines: string[]
  /** pairs the math could not measure, pinned by the count assertions */
  skipped: string[]
  /** how many pairs were measured — asserted, so skips cannot hide */
  measured: number
}

/** walk every status pair x both themes through the fail-closed math */
function statusPairReport(resolveFn: (name: string, theme: Theme) => string = resolve): PairReport {
  const lines: string[] = []
  const skipped: string[] = []
  let measured = 0
  for (const theme of ['light', 'dark'] as const) {
    for (const s of STATUSES) {
      const ink = resolveFn(`--color-status-${s}-on-bg`, theme)
      const fill = resolveFn(`--color-status-${s}-bg`, theme)
      const canvas = resolveFn('--color-bg-canvas', theme)
      const ratio = measurePair(ink, fill, canvas)
      if (ratio === null) {
        skipped.push(`${theme}/${s}: ink ${ink} on fill ${fill} (over canvas ${canvas})`)
        continue
      }
      measured++
      if (ratio < 4.5) lines.push(`${theme}/${s}: ${ratio.toFixed(2)}:1 (ink ${ink} on fill ${fill})`)
    }
  }
  return { lines, skipped, measured }
}

/** pairs the gate may not measure, pinned EXPLICITLY — empty today:
 *  every status pair resolves to a measurable hex/rgb shape. A new
 *  entry is a conscious decision (a color-mix/oklch resolver, or a
 *  browser-measured successor), never a drift that slid through as a
 *  silent NaN pass. */
const UNMEASURABLE_ALLOWLIST: string[] = []

describe('status contrast gate (B2-01): every fill/on-bg pair >= 4.5:1, both themes', () => {
  it('all 5 status pairs x both themes clear AA — and every pair is MEASURED', () => {
    const r = statusPairReport()
    // the report names every failing pair with its measured ratio
    expect(r.lines, r.lines.join('\n')).toEqual([])
    // THE COUNT ASSERTIONS (B2R2-01): nothing skipped, nothing NaN —
    // a drifted value shape fails here instead of silently passing
    expect(r.measured).toBe(STATUSES.length * 2)
    expect(r.skipped).toEqual(UNMEASURABLE_ALLOWLIST)
  })

  it('the passed ink is the DARK token in BOTH themes (the dark theme never inherits the light near-white)', () => {
    expect(resolve('--color-status-passed-on-bg', 'light')).toBe(
      resolve('--tor-status-on-fill-dark', 'light'),
    )
    expect(resolve('--color-status-passed-on-bg', 'dark')).toBe(
      resolve('--tor-status-on-fill-dark', 'dark'),
    )
    // and every other status keeps the near-white ink
    for (const s of ['failed', 'broken', 'skipped', 'unknown'] as const) {
      expect(resolve(`--color-status-${s}-on-bg`, 'dark')).toBe(
        resolve('--tor-status-on-fill', 'dark'),
      )
    }
  })
})

describe('B2R2-01 — the gate fails CLOSED on non-hex values (the NaN hole)', () => {
  it('parseCssColor resolves the shapes the cascade can produce', () => {
    expect(parseCssColor('#3bc95d')).toEqual([59, 201, 93, 1])
    expect(parseCssColor('#FFF')).toEqual([255, 255, 255, 1])
    expect(parseCssColor('#54a8ed14')).toEqual([0x54, 0xa8, 0xed, 0x14 / 255])
    expect(parseCssColor('rgb(59, 201, 93)')).toEqual([59, 201, 93, 1])
    expect(parseCssColor('rgb(59 201 93)')).toEqual([59, 201, 93, 1])
    expect(parseCssColor('rgba(59, 201, 93, 0.5)')).toEqual([59, 201, 93, 0.5])
    expect(parseCssColor('rgb(59 201 93 / 40%)')).toEqual([59, 201, 93, 0.4])
  })

  it('every other shape is UNMEASURABLE — null, never NaN', () => {
    expect(parseCssColor('color-mix(in oklab, var(--tor-teal-600) 10%, transparent)')).toBeNull()
    expect(parseCssColor('oklch(0.45 0.18 25)')).toBeNull()
    expect(parseCssColor('white')).toBeNull()
    expect(parseCssColor('var(--unresolved)')).toBeNull()
    // the OLD math measured these as NaN and NaN < 4.5 was false — a
    // silent pass. The new math refuses them (null) or measures them
    // FOR REAL: rgb() resolves and reports its honest ratio, the
    // color-mix()/oklch() shapes are unmeasurable
    for (const v of ['color-mix(in oklab, #fff 10%, transparent)', 'oklch(0.7 0.1 150)', 'white', 'var(--unresolved)']) {
      const ratio = measurePair(v, '#15201f', '#ffffff')
      expect(ratio, `${v} must be unmeasurable, not a number`).toBeNull()
    }
    // rgb() MEASURES — the round-2 hole's headline shape: near-black on
    // near-black reports its true ~1.2:1, so the AA check fails loudly
    // instead of silently passing on NaN
    expect(measurePair('rgb(1, 2, 3)', '#15201f', '#ffffff')).toBeLessThan(4.5)
  })

  it('a token drifted to oklch() is REFUSED, not silently passed (the round-2 red, replayed)', () => {
    // the exact drift that disarmed the old gate (verified live: the
    // injected oklch ink left the old spec 10/10 green)
    const drifted = (name: string, theme: Theme): string =>
      name === '--color-status-failed-on-bg' ? 'oklch(0.45 0.18 25)' : resolve(name, theme)
    const r = statusPairReport(drifted)
    expect(r.skipped.map((s) => s.split(':')[0])).toEqual(['light/failed', 'dark/failed'])
    // 8 of 10 measured, 2 refused — the count assertions in the gate
    // above then FAIL (measured !== 10, skipped !== allowlist), which
    // is the loud failure the old NaN math never produced
    expect(r.measured).toBe(8)
    expect(r.lines).toEqual([])
  })

  it('an alpha fill composites over the canvas — the alpha is never silently dropped', () => {
    // white on #3bc95d80 (the passed green at ~50% alpha) over the dark
    // canvas: compositing changes the measured pair (the old math
    // ignored the alpha entirely and measured 7.71 against a solid fill)
    const measured = measurePair('#ffffff', '#3bc95d80', '#2c343f')
    expect(measured).not.toBeNull()
    // independent recomputation: composite explicitly, then measure
    const a = 0x80 / 255
    const mix = (f: number, b: number) => f * a + b * (1 - a)
    const over: Rgba = [mix(0x3b, 0x2c), mix(0xc9, 0x34), mix(0x5d, 0x3f), 1]
    expect(measured).toBeCloseTo(contrast([255, 255, 255, 1], over), 8)
    // and it is NOT the alpha-ignoring number
    expect(measured).not.toBeCloseTo(contrast([255, 255, 255, 1], [0x3b, 0xc9, 0x5d, 1]), 2)
  })
})

describe('nav badge chip gate (B2-04): intent text on its subtle bg clears AA', () => {
  for (const theme of ['light', 'dark'] as const) {
    it(`${theme}: info-text on info-bg-subtle over the canvas >= 4.5:1`, () => {
      const text = resolve('--color-intent-info-text', theme)
      const subtle = resolve('--color-intent-info-bg-subtle', theme)
      const canvas = resolve('--color-bg-canvas', theme)
      const ratio = measurePair(text, subtle, canvas)
      // unmeasurable is a FAILURE here too (B2R2-01's law)
      expect(ratio, `info ${text} on ${subtle} over ${canvas} — unmeasurable shape`).not.toBeNull()
      expect(ratio!, `info ${text} on composited ${subtle}`).toBeGreaterThanOrEqual(4.5)
    })
  }
})

// ── the defect-lane nav badges (fix-defect-icon-system §2c) ───────────────
//
// The owner's 2026-11-22 ruling: the Defects rail badge carries the
// defect view's OWN lane colors (the written exception to NavBadge's
// intent-only law). These are the ruled pairs, measured through the
// same fail-closed math: the two stadium chips (text on its tinted
// fill over the canvas) and the two dots' GRAPHICAL minimum (the
// tone's -text fill on the canvas — the ruling's numbers: light 5.82
// red / 5.91 violet, dark 10.36 / 11.79; the -bg fill measured 2.83:1
// dark and was rejected).
//
// THE COLOR-MIX PAIRS are computed through the premultiplied-with-
// transparent equivalence (mixing a color with transparent in oklab
// yields the same color at reduced alpha — an 8-digit-hex shape the
// fail-closed parser already accepts): the chips on the ACTIVE RAIL
// BAND (a 16% teal color-mix) and the unstable pill's tinted fill
// (a 10-12% amber color-mix). The probe (the change's evidence/)
// measured the band pair on the real tokens at dark 6.95 (open) /
// 8.40 (suggested) — the computed math below must agree with those,
// which is exactly what makes it a gate and not a guess.

describe('the defect-lane nav badges (§2c): the ruled pairs clear AA, both themes', () => {
  it('chip text on its tinted lane fill over the canvas >= 4.5:1 (measured)', () => {
    for (const theme of ['light', 'dark'] as const) {
      const canvas = resolve('--color-bg-canvas', theme)
      const lanes = [
        ['defect-open', 'failed'],
        ['defect-suggested', 'unknown'],
      ] as const
      for (const [lane, tone] of lanes) {
        const ink = resolve(`--color-status-${tone}-text`, theme)
        const fill = resolve(`--color-status-${tone}-bg-subtle`, theme)
        const ratio = measurePair(ink, fill, canvas)
        expect(ratio, `${theme}/${lane}: ${ink} on ${fill} — unmeasurable shape (B2R2-01)`).not.toBeNull()
        expect(ratio!, `${theme}/${lane} chip pair`).toBeGreaterThanOrEqual(4.5)
      }
    }
  })

  it('the lane DOTS carry the graphical minimum: the tone text fill on the canvas >= 3:1, both themes (the -bg fill was rejected at 2.83:1 dark)', () => {
    for (const theme of ['light', 'dark'] as const) {
      const canvas = resolve('--color-bg-canvas', theme)
      for (const tone of ['failed', 'unknown'] as const) {
        const dot = resolve(`--color-status-${tone}-text`, theme)
        const ratio = measurePair(dot, canvas, canvas)
        expect(ratio, `${theme}/${tone} dot — unmeasurable shape`).not.toBeNull()
        expect(ratio!, `${theme}/${tone} dot on canvas (WCAG 1.4.11)`).toBeGreaterThanOrEqual(3)
      }
    }
  })

  it('P14 (fix-a11y-floors-and-popovers, R9 / SHELL-2): each lane chip paints its OWN opaque ground — the canvas token — under its tint; the gate reads the chip rule, then measures both lanes\' text over the tint-on-canvas pair, both themes, at or above 4.5, with no pin under that floor', () => {
    // THE CHIP RULE (NavBadge.vue): the shared lane block lays the ground,
    // each lane block lays its tint as a background-image layer over it
    const blockOf = (selectorRe: RegExp): string => {
      const m = new RegExp(`${selectorRe.source}\\s*\\{([^{}]*)\\}`).exec(navBadge)
      return m?.[1] ?? ''
    }
    const shared = blockOf(/\.nav-badge-chip\.defect-badge/)
    expect(shared, 'the defect badge lays the opaque canvas ground (background-color)').toMatch(/background-color:\s*var\(--color-bg-canvas\)/)
    expect(shared, 'the ground is the only background of the badge: no number repaints it').not.toMatch(/(?<!-)background\s*:/)
    const LANES = [
      ['defect-open', 'failed'],
      ['defect-suggested', 'unknown'],
    ] as const
    for (const [lane, tone] of LANES) {
      // the lane's OWN number block
      const body = blockOf(new RegExp(`\\.nav-badge-num\\.${lane}`))
      expect(body, `${lane}: the tint rides a background-image layer over the ground`).toMatch(
        new RegExp(`background-image:\\s*linear-gradient\\(var\\(--color-status-${tone}-bg-subtle\\), \\s*var\\(--color-status-${tone}-bg-subtle\\)\\)`),
      )
      expect(body, `${lane}: the number sets no background of its own (the ground shows through)`).not.toMatch(/(?<!-)background\s*:/)
      expect(body, `${lane}: the status text token is unstepped (Allure's dialect)`).toMatch(new RegExp(`color:\\s*var\\(--color-status-${tone}-text\\)`))
    }
    // THE MEASURE: ink over the tint composited on the canvas, both lanes,
    // both themes — the pair the chip now shows on EVERY surface
    for (const theme of ['light', 'dark'] as const) {
      const canvas = resolve('--color-bg-canvas', theme)
      for (const [lane, tone] of LANES) {
        const ink = resolve(`--color-status-${tone}-text`, theme)
        const fill = resolve(`--color-status-${tone}-bg-subtle`, theme)
        const ratio = measurePair(ink, fill, canvas)
        expect(ratio, `${theme}/${lane} on its own ground — unmeasurable (B2R2-01)`).not.toBeNull()
        expect(ratio!, `${theme}/${lane} chip pair on its own ground`).toBeGreaterThanOrEqual(4.5)
      }
    }
    // WHY THE GROUND: the same ink over the tint composited straight on
    // the ACTIVE RAIL BAND (today's chip before the change — its ground
    // gone) is the pair that measured under the light floor (4.45 / 4.32
    // by this math; the retired pins read 4.47 / 4.33). The band is a
    // color-mix over the canvas, written as a mix with transparent:
    // premultiplied interpolation yields the SAME color at reduced
    // alpha, so the computed equivalent is the mix's color at its own %
    // over the canvas. With the ground, the chip's fill no longer
    // depends on the band at all: the pair measured over the band equals
    // the pair measured over the canvas, to the digit.
    const bandOf = (theme: Theme): string | null => {
      const raw = resolve('--color-nav-item-bg-active', theme)
      const mix = raw.match(/var\((--[a-zA-Z0-9-]+)\)\s+([\d.]+)%/)
      if (!mix) return null
      const color = parseCssColor(resolve(mix[1]!, theme))
      const canvas = parseCssColor(resolve('--color-bg-canvas', theme))
      if (!color || !canvas) return null
      const band = composite([color[0], color[1], color[2], parseFloat(mix[2]!) / 100], canvas)
      if (!band) return null
      return `rgb(${band.map((v) => Math.round(v)).join(', ')})`
    }
    for (const theme of ['light', 'dark'] as const) {
      const band = bandOf(theme)
      expect(band, `${theme}: the band equivalent computed (the mix % parsed from the token)`).toBeTruthy()
      const canvas = resolve('--color-bg-canvas', theme)
      for (const [lane, tone] of LANES) {
        const ink = resolve(`--color-status-${tone}-text`, theme)
        const fill = resolve(`--color-status-${tone}-bg-subtle`, theme)
        const grounded = composite(parseCssColor(fill)!, parseCssColor(canvas)!) // the chip's own ground under the tint
        expect(grounded, `${theme}/${lane}: the grounded fill is opaque`).not.toBeNull()
        expect(grounded![3]).toBe(1)
        const onCanvas = measurePair(ink, `rgb(${grounded!.slice(0, 3).join(', ')})`, canvas)
        const onBand = measurePair(ink, `rgb(${grounded!.slice(0, 3).join(', ')})`, band!)
        expect(onCanvas).not.toBeNull()
        expect(onBand, `${theme}/${lane}: with the ground the band changes nothing`).toBe(onCanvas)
        // and the ground is what the light band needed: WITHOUT it the
        // light pair sat under the floor (the retired pins: 4.47 / 4.33)
        const bare = measurePair(ink, fill, band!)
        expect(bare).not.toBeNull()
        if (theme === 'light') expect(bare!, `${theme}/${lane} bare on the band — the fact the ground fixes`).toBeLessThan(4.5)
      }
    }
  })

  it('the unstable pill pair (§2a.2): amber text on its own tint over the surfaces the pill renders on', () => {
    // --tor-status-unstable-bg-subtle = color-mix(in oklab, <amber> 10%
    // light / 12% dark, transparent) — the premultiplied-with-transparent
    // equivalence again: the amber hex at that alpha. The pill renders
    // on RAISED surfaces only (the detail header pane, the defect
    // tooltip's popover): bg-primary and bg-overlay are its real
    // backdrops, both measured here. On the raw canvas (a surface the
    // pill never sits on) the light pair would read 4.44 — recorded
    // here so nobody mistakes the floor for the fact.
    const pillPairs: string[] = []
    for (const [theme, alphaPct] of [
      ['light', 10],
      ['dark', 12],
    ] as const) {
      const amberRaw = resolve('--tor-status-unstable-text', theme)
      const amber = parseCssColor(amberRaw)
      expect(amber, `${theme}: amber resolves to a hex`).toBeTruthy()
      for (const surface of ['--color-bg-primary', '--color-bg-overlay'] as const) {
        const base = parseCssColor(resolve(surface, theme))
        if (!base) {
          pillPairs.push(`${theme}: ${surface} unmeasurable — pin it consciously`)
          continue
        }
        const tint = composite(
          [amber![0], amber![1], amber![2], alphaPct / 100],
          base,
        )
        const ratio = contrast(amber!, tint!)
        expect(
          ratio,
          `${theme}: unstable pill on ${surface} (${ratio?.toFixed(2)}:1)`,
        ).toBeGreaterThanOrEqual(4.5)
      }
    }
    expect(pillPairs, pillPairs.join('\n')).toEqual([])
  })
})

// ── the capsule grammar gate: SAME-RULE pairing everywhere ────────────────
//
// The round-2 package blind spots: a fill rule with NO color
// declaration passed (the numeral inherits whatever the parent sets),
// and a fill/ink pair split across two selectors was never seen
// together. Same-rule pairing — what the package actually ships and
// the seam files already follow — closes both: EVERY status fill
// carries its own status's -on-bg ink in the SAME declaration block.

/** every rule that paints a status fill without the same status's
 *  -on-bg ink in the same block */
function capsuleOffenders(css: string): string[] {
  const bad: string[] = []
  for (const m of css.matchAll(/[^{}]*\{[^}]*\}/g)) {
    const rule = m[0]
    const statuses = new Set(
      [...rule.matchAll(/var\(--color-status-(failed|broken|passed|skipped|unknown)-bg\)/g)].map(
        (x) => x[1] as string,
      ),
    )
    if (!statuses.size) continue
    for (const s of statuses) {
      if (!rule.includes(`var(--color-status-${s}-on-bg)`)) {
        bad.push(`paints ${s}-bg without the ${s} -on-bg ink in the same rule: ${rule.trim().slice(0, 100)}`)
      }
    }
  }
  return bad
}

/** how many rules paint a status fill (the corpus liveness check) */
function statusFillRuleCount(css: string): number {
  return [...css.matchAll(/[^{}]*\{[^}]*var\(--color-status-(?:failed|broken|passed|skipped|unknown)-bg\)[^}]*\}/g)]
    .length
}

describe('capsule grammar gate: every status-fill rule pairs its fill with its ink IN ONE RULE', () => {
  it('the package components pair fill and ink in the same rule (the round-2 blind spots closed)', () => {
    const offenders = capsuleOffenders(pkgCss)
    expect(offenders, offenders.join('\n')).toEqual([])
    // the corpus is alive: the package carries 5 statuses x 2+
    // component families — an empty corpus would make this gate vacuous
    expect(statusFillRuleCount(pkgCss)).toBeGreaterThanOrEqual(10)
  })

  const seamSources: [string, string][] = [
    ['src/styles/base.css', baseCss],
    ['src/styles/detail-chrome.css', detailChrome],
    // the capsule moved home (fix-report-overview §2a): the thin
    // wrapper carries no capsule rules; the gate reads the unified chip
    ['src/components/ui/TorStatusCount.vue', torStatusCount],
    ['src/components/report/RunOverviewView.vue', runOverview],
  ]
  for (const [name, css] of seamSources) {
    it(`${name}: every status-fill rule carries its per-status on-bg color`, () => {
      const rules = statusFillRuleCount(css)
      expect(rules, `no status capsule rules found in ${name}`).toBeGreaterThan(0)
      const offenders = capsuleOffenders(css)
      expect(offenders, offenders.join('\n')).toEqual([])
    })
  }
})

describe('the same-rule pairing closes the round-2 package blind spots (the synthetic red)', () => {
  it('a fill rule with NO color declaration is flagged (the numeral would inherit)', () => {
    expect(capsuleOffenders('.pill{background:var(--color-status-failed-bg)}')).toHaveLength(1)
  })

  it('a fill and its ink split across two selectors is flagged', () => {
    expect(
      capsuleOffenders(
        '.pill{background:var(--color-status-failed-bg)}.pill .num{color:var(--color-status-failed-on-bg)}',
      ),
    ).toHaveLength(1)
  })

  it('a hard-coded white ink inside the rule is flagged (the \\f regex typo made the old white branch cosmetic)', () => {
    expect(
      capsuleOffenders('.pill{background:var(--color-status-failed-bg);color:#ffffff}'),
    ).toHaveLength(1)
  })

  it('the real pairings pass: the direct color and the -fg custom-property seam', () => {
    expect(
      capsuleOffenders('.a{background:var(--color-status-failed-bg);color:var(--color-status-failed-on-bg)}'),
    ).toEqual([])
    expect(
      capsuleOffenders(
        '.a{--status-label-bg:var(--color-status-unknown-bg);--status-label-fg:var(--color-status-unknown-on-bg);color:var(--status-label-fg)}',
      ),
    ).toEqual([])
  })

  it('a rule painting TWO statuses needs both inks in the same block', () => {
    expect(
      capsuleOffenders(
        '.a{background:var(--color-status-failed-bg),var(--color-status-passed-bg);color:var(--color-status-failed-on-bg)}',
      ),
    ).toHaveLength(1)
  })
})

// ── the stateTones gate (add-design-system S1 §8.1) ───────────────────────
//
// S1 extends the contrast gate to the ONE tone map (lib/stateTones.ts):
// every token NAME it declares RESOLVES in both themes (the round-1
// gap: only fill/onFill pairs and unstable's text were ever resolved,
// so a typo'd `text` token would have passed the gate and failed
// silently at runtime — now it fails HERE); every defect state and
// every verdict resolves to a tone whose measured pair clears AA in
// both themes — the capsule pairs through the same fail-closed
// measurePair above, every `text` ink on the quiet grammar's two
// surfaces (bg-primary, bg-canvas), unstable through its
// primary-surface pill grammar (it has no filled -bg role by design),
// neutral through the no-hue law (no fill to measure — asserted
// instead). And the id chip's signature (DESIGN.md §5.1 micro-detail
// 7: the display prefix renders muted, the 7-char tail primary —
// `RUN-`**`STV7QT7`**) clears AA on all four steps of the surface
// ramp.

describe('stateTones gate (S1, §8.1): every state tone pair clears AA, both themes', () => {
  it('the map covers the full defect-state and verdict vocabularies (the walk is not vacuous)', () => {
    expect(Object.keys(stateTones.defect).sort()).toEqual(
      ['dismissed', 'fixed', 'invalid', 'known', 'muted', 'new', 'queue', 'verified'].sort(),
    )
    expect(Object.keys(stateTones.run).sort()).toEqual(
      ['broken', 'failed', 'no-results', 'passed', 'skipped', 'unknown', 'unstable'].sort(),
    )
    // every tone the registry declares is used by the map — no orphan tone
    const used = new Set<StateTone>([
      ...Object.values(stateTones.defect),
      ...Object.values(stateTones.run),
    ])
    expect([...used].sort()).toEqual(Object.keys(TONE_TOKENS).sort() as StateTone[])
  })

  it('every tone with a capsule pair measures >= 4.5:1 over the canvas, both themes (fail-closed)', () => {
    const lines: string[] = []
    for (const theme of ['light', 'dark'] as const) {
      for (const kind of Object.keys(stateTones) as StateKind[]) {
        for (const [state, tone] of Object.entries(stateTones[kind])) {
          const tokens = TONE_TOKENS[tone]
          if (!tokens.fill || !tokens.onFill) continue
          const ratio = measurePair(
            resolve(tokens.onFill, theme),
            resolve(tokens.fill, theme),
            resolve('--color-bg-canvas', theme),
          )
          if (ratio === null) {
            lines.push(`${theme}/${kind}/${state}: tone ${tone} pair is UNMEASURABLE (B2R2-01) — pin or resolve it`)
          } else if (ratio < 4.5) {
            lines.push(`${theme}/${kind}/${state}: tone ${tone} measures ${ratio.toFixed(2)}:1`)
          }
        }
      }
    }
    expect(lines, lines.join('\n')).toEqual([])
  })

  it('unstable (no filled -bg role): the text token clears AA on the primary surface of its pill grammar, both themes', () => {
    // DESIGN.md §1.4 / DefectStatusGlyph's pill: no filled -bg role
    // exists for unstable, so the pill fills with the tone's text token
    // over a primary-surface word — THAT pair is the AA floor here.
    // (The same ink on the LIGHT canvas measures 4.25:1, below AA —
    // pinned, not silently skipped, by the text-token test below;
    // brand.css is S1b's zone, so the re-step belongs to S1b.)
    expect(TONE_TOKENS.unstable.fill).toBeUndefined()
    expect(TONE_TOKENS.unstable.onFill).toBeUndefined()
    for (const theme of ['light', 'dark'] as const) {
      const ratio = measurePair(
        resolve(TONE_TOKENS.unstable.text, theme),
        resolve('--color-bg-primary', theme),
        resolve('--color-bg-canvas', theme),
      )
      expect(ratio, `${theme}: unstable ink on bg-primary — unmeasurable shape`).not.toBeNull()
      expect(ratio!, `${theme}: unstable ink on bg-primary`).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('every TONE_TOKENS name RESOLVES in both themes (the typo gap: a name that does not resolve fails HERE, not at runtime)', () => {
    // the round-1 gate only resolved fill/onFill pairs (and unstable's
    // text): a typo'd `text` token name — `--color-status-failed-txt`
    // — would have passed the gate and failed silently in the browser.
    // resolve() throws on an unresolved name, so walking EVERY
    // declared token closes the gap.
    for (const theme of ['light', 'dark'] as const) {
      for (const [tone, tokens] of Object.entries(TONE_TOKENS) as [StateTone, ToneTokens][]) {
        for (const name of [tokens.text, tokens.fill, tokens.onFill]) {
          if (name === undefined) continue
          expect(() => resolve(name, theme), `${theme}/${tone}: ${name}`).not.toThrow()
        }
      }
    }
  })

  it('every tone TEXT token measures >= 4.5:1 on bg-primary AND bg-canvas, both themes (one pinned S1b exception)', () => {
    // the quiet grammar's ink renders on the pane surface (bg-primary)
    // and on the page behind the panes (bg-canvas) — every text token
    // is measured on both, fail-closed through measurePair.
    const lines: string[] = []
    for (const theme of ['light', 'dark'] as const) {
      for (const [tone, tokens] of Object.entries(TONE_TOKENS) as [StateTone, ToneTokens][]) {
        for (const surface of ['--color-bg-primary', '--color-bg-canvas'] as const) {
          const ratio = measurePair(
            resolve(tokens.text, theme),
            resolve(surface, theme),
            resolve('--color-bg-canvas', theme),
          )
          if (ratio === null) {
            lines.push(`${theme}/${tone} text on ${surface}: UNMEASURABLE — pin or resolve it`)
            continue
          }
          if (ratio >= 4.5) continue
          const pin = BELOW_AA_TEXT_PINS.find(
            (p) => p.theme === theme && p.tone === tone && p.surface === surface,
          )
          if (!pin) {
            lines.push(`${theme}/${tone} text on ${surface} measures ${ratio.toFixed(2)}:1 — below AA, unpinned`)
          } else if (Math.abs(ratio - pin.ratio) > 0.005) {
            lines.push(
              `${theme}/${tone} on ${surface}: measured ${ratio.toFixed(2)} but pinned ${pin.ratio.toFixed(2)} — the token moved; update the pin`,
            )
          }
        }
      }
    }
    expect(lines, lines.join('\n')).toEqual([])
  })

  it('neutral tones carry NO status fill (the no-hue law: a suppression is never a verdict)', () => {
    expect(TONE_TOKENS.neutral.fill).toBeUndefined()
    expect(TONE_TOKENS.neutral.onFill).toBeUndefined()
    // and the neutral ink IS the muted text token, not a status hue
    expect(TONE_TOKENS.neutral.text).toBe('--color-text-muted')
  })
})

/** below-AA text pairs, pinned EXACTLY (the same
 *  conscious-decision rule as UNMEASURABLE_ALLOWLIST: a skip is never
 *  a silent pass) — EMPTY since S1b: the light unstable amber was
 *  re-stepped (#b45309 → #a04a06, brand.css) so every pair clears AA;
 *  the old light/unstable/canvas @ 4.25 pin broke on the token change
 *  exactly as designed and was deleted with it. */
const BELOW_AA_TEXT_PINS: readonly {
  theme: Theme
  tone: StateTone
  surface: string
  ratio: number
}[] = []

describe("the id chip's muted prefix (S1, §5.1/§8.1): AA on all four surfaces, both themes", () => {
  // DESIGN.md §5.1: the display prefix renders --color-text-muted, the
  // 7-char tail --color-text-primary. The TEXT variant rides the
  // ambient surface — every step of the 4-step surface ramp (§5.1
  // ruling 1; brand.css defines exactly these four bg tokens:
  // canvas, primary, raised, overlay) — and the chip variant carries
  // its own --color-bg-primary fill (§3.3), which the walk covers too.
  const SURFACES = [
    '--color-bg-canvas',
    '--color-bg-primary',
    '--color-bg-raised',
    '--color-bg-overlay',
  ] as const
  const INKS = {
    'muted prefix (RUN-)': '--color-text-muted',
    'primary tail (STV7QT7)': '--color-text-primary',
  } as const

  for (const [inkName, inkToken] of Object.entries(INKS)) {
    for (const theme of ['light', 'dark'] as const) {
      for (const surface of SURFACES) {
        it(`${theme}: ${inkName} on ${surface} >= 4.5:1`, () => {
          const ratio = measurePair(
            resolve(inkToken, theme),
            resolve(surface, theme),
            resolve('--color-bg-canvas', theme),
          )
          expect(ratio, `${inkToken} on ${surface} — unmeasurable shape`).not.toBeNull()
          expect(ratio!, `${theme} ${inkToken} on ${surface}`).toBeGreaterThanOrEqual(4.5)
        })
      }
    }
  }
})

describe('the chart-status ruling (2026-11-22): chart marks are scheme-invariant', () => {
  // The owner's ruling: "In the light theme the color of the echart
  // donut and bars for status is wrong (mainly passed) … Use for both
  // the one we have in the dark theme." The chart marks (status donut,
  // status count bars, every status series in a chart) paint the DARK
  // entries in BOTH schemes — one fixed chart-status palette. The
  // per-scheme STATUS_PALETTE (the AA text steps) stays the seam for
  // TEXT consumers only; this pin is the drift-proof: the chart
  // constants can never re-couple to the scheme.
  it('every chart status constant equals the DARK binding (light === dark for chart marks)', () => {
    const dark = STATUS_PALETTE.dark
    for (const key of Object.keys(dark) as (keyof typeof dark)[]) {
      expect(CHART_STATUS_PALETTE[key], `chart ${key}`).toBe(dark[key])
    }
    // CHART_STATUS_PALETTE is scheme-free by construction — it is a
    // single map, not a Record<Scheme, …>: assert the shape so a
    // re-keying per scheme fails HERE, not at a screenshot review.
    expect(
      Object.values(CHART_STATUS_PALETTE).every((v) => typeof v === 'string'),
      'the chart palette is a flat status→hex map',
    ).toBe(true)
  })
})

// ── THE AUDIT CLUSTER-2 PINS (fix-audit-cluster-2: R0-c + I1) ──────────
//
// R0-c (the muted nudge): --color-text-muted moves one step (light
// #5f6b6a → #596463, dark #94a09f → #a2afae) — the pin: muted clears
// AA on ALL FOUR surfaces in both themes AND on the viewer's
// primary+control composite (the audit's S-C3 #1, the vendored
// viewer's tree-row pair), with the EXACT stepped hexes pinned so a
// further nudge is a conscious change.
//
// I1 (the control-fill rebind): --color-control-bg/-hover become
// color-mix(in oklab, text-primary N%, transparent) — parseCssColor
// refuses color-mix (fail-closed), so the pin composites EXPLICITLY:
// it parses the literal percentage, resolves text-primary, and
// composites over the surface in sRGB (oklab≈sRGB for near-neutral
// mixes, the documented tolerance). The ruled luminance match is
// pinned at 0.708 light / 0.049 dark.
describe('audit cluster-2 (R0-c): muted clears AA on every surface + the viewer composite', () => {
  const SURFACES = ['--color-bg-canvas', '--color-bg-primary', '--color-bg-raised', '--color-bg-overlay'] as const

  it('the muted hexes are the ruled steps (a further nudge is a conscious change)', () => {
    expect(resolve('--color-text-muted', 'light')).toBe('#596463')
    expect(resolve('--color-text-muted', 'dark')).toBe('#a2afae')
  })

  for (const theme of ['light', 'dark'] as const) {
    it(`${theme}: muted on all four surfaces >= 4.5:1`, () => {
      const muted = parseCssColor(resolve('--color-text-muted', theme))!
      for (const s of SURFACES) {
        const surface = parseCssColor(resolve(s, theme))!
        const ratio = contrast(muted, surface)
        expect(ratio!, `${theme} muted on ${s}`).toBeGreaterThanOrEqual(4.5)
      }
    })
  }

  it('the viewer tree-row pair (muted on primary+control) clears AA in BOTH themes — S-C3 #1', () => {
    for (const theme of ['light', 'dark'] as const) {
      const muted = parseCssColor(resolve('--color-text-muted', theme))!
      const primary = parseCssColor(resolve('--color-bg-primary', theme))!
      const control = compositeControl(theme, primary)!
      const ratio = contrast(muted, control)
      // measured: light 4.88, dark 5.23 (the audit's 4.40/4.41 before)
      expect(ratio!, `${theme} muted on primary+control`).toBeGreaterThanOrEqual(4.5)
    }
  })
})

describe('audit cluster-2 (I1): the control-fill rebind is the ruled luminance match', () => {
  it('control-bg/-hover read the ruled text-primary mixes (8.3/12.1 light, 14/18.6 dark)', () => {
    const light = declarations(brandCss, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
    expect(light.get('--color-control-bg')).toBe('color-mix(in oklab, var(--color-text-primary) 8.3%, transparent)')
    expect(light.get('--color-control-bg-hover')).toBe('color-mix(in oklab, var(--color-text-primary) 12.1%, transparent)')
    const dark = declarations(brandCss, /:root\[data-theme=['"]?dark['"]?\]/)
    expect(dark.get('--color-control-bg')).toBe('color-mix(in oklab, var(--color-text-primary) 14%, transparent)')
    expect(dark.get('--color-control-bg-hover')).toBe('color-mix(in oklab, var(--color-text-primary) 18.6%, transparent)')
  })

  it('the composites hold the ruled luminance (light canvas 0.708, dark raised 0.049) — no contrast number moves', () => {
    // light: the control composite over the canvas
    const lightCanvas = parseCssColor(resolve('--color-bg-canvas', 'light'))!
    const lightControl = compositeControl('light', lightCanvas)!
    expect(toHex(lightControl)).toBe('#d6dcdd')
    expect(luminance(lightControl)).toBeCloseTo(0.708, 2)
    // dark: the control composite over raised
    const darkRaised = parseCssColor(resolve('--color-bg-raised', 'dark'))!
    const darkControl = compositeControl('dark', darkRaised)!
    expect(toHex(darkControl)).toBe('#384040')
    expect(luminance(darkControl)).toBeCloseTo(0.049, 2)
  })

  it('secondary text clears AA on every control composite, both themes, every surface (the R0-a step)', () => {
    for (const theme of ['light', 'dark'] as const) {
      const secondary = parseCssColor(resolve('--color-text-secondary', theme))!
      for (const s of SURFACES_LOCAL) {
        const surface = parseCssColor(resolve(s, theme))!
        for (const fill of [compositeControl(theme, surface)!, compositeControlHover(theme, surface)!]) {
          const ratio = contrast(secondary, fill)
          expect(ratio!, `${theme} secondary on ${s} + control`).toBeGreaterThanOrEqual(4.5)
        }
      }
    }
  })
})

// the I1 helpers: parse the color-mix literal, resolve text-primary,
// composite over an opaque base in sRGB (fail-closed: a changed
// percentage string fails the parse, never a NaN pass)
const SURFACES_LOCAL = ['--color-bg-canvas', '--color-bg-primary', '--color-bg-raised', '--color-bg-overlay'] as const

function controlMix(theme: Theme, slot: '--color-control-bg' | '--color-control-bg-hover'): { primary: Rgba; pct: number } | null {
  const raw = resolve(slot, theme)
  const m = /color-mix\(in oklab,\s*var\(--color-text-primary\)\s*([\d.]+)%,\s*transparent\)/.exec(raw)
  if (!m) return null
  const primary = parseCssColor(resolve('--color-text-primary', theme))
  if (!primary) return null
  return { primary, pct: parseFloat(m[1]!) / 100 }
}

function compositeControl(theme: Theme, base: Rgba): Rgba | null {
  const mix = controlMix(theme, '--color-control-bg')
  if (!mix || base[3] !== 1) return null
  const blend = (p: number, b: number) => p * mix.pct + b * (1 - mix.pct)
  return [blend(mix.primary[0], base[0]), blend(mix.primary[1], base[1]), blend(mix.primary[2], base[2]), 1]
}

function compositeControlHover(theme: Theme, base: Rgba): Rgba | null {
  const mix = controlMix(theme, '--color-control-bg-hover')
  if (!mix || base[3] !== 1) return null
  const blend = (p: number, b: number) => p * mix.pct + b * (1 - mix.pct)
  return [blend(mix.primary[0], base[0]), blend(mix.primary[1], base[1]), blend(mix.primary[2], base[2]), 1]
}

function toHex(c: Rgba): string {
  return `#${[c[0], c[1], c[2]].map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')}`
}
