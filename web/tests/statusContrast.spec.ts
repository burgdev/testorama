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
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import {
  TONE_TOKENS,
  stateTones,
  type StateKind,
  type StateTone,
  type ToneTokens,
} from '@/lib/stateTones'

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

// ── a tiny CSS var cascade resolver (tokens + brand + package) ────────────
// fix-contrast-gate-mechanics (design 1): ONE chain in the cascade's own
// order (specificity first, then sheet load order — main.ts loads package,
// fonts, brand, tokens, base): theme blocks of tokens.css, brand.css and
// the package for the theme, then top-level `:root` blocks of the same
// three sheets (the package's `:root` blocks alone, never merged with its
// theme blocks). A declaration ends on its semicolon OR on its block's
// close (minified blocks omit the trailing semicolon), and the root reader
// takes top-level `:root` blocks alone (never `@media`-nested root blocks,
// never theme blocks).

type Vars = Map<string, string>

/** comments blanked to whitespace, every newline kept (a line number read
 *  on the result still names the file's line; a declaration quoted in a
 *  comment is never read as one) */
function blankComments(css: string): string {
  return css.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))
}

/** a rule's selector list: its parts, split on the commas OUTSIDE every
 *  bracket and quote (a comma inside `:is(…)` or an attribute's value is
 *  no separator), each trimmed — a part is asked for WHOLE (`.a .y` is not
 *  `.a .y-x`) */
function selectorList(selector: string): string[] {
  const parts: string[] = []
  let part = ''
  let depth = 0
  let quote: string | null = null
  for (let i = 0; i < selector.length; i++) {
    const ch = selector[i]!
    if (quote) {
      part += ch
      if (ch === '\\') part += selector[++i] ?? ''
      else if (ch === quote) quote = null
      continue
    }
    if (ch === "'" || ch === '"') quote = ch
    else if (ch === '(' || ch === '[') depth++
    else if (ch === ')' || ch === ']') depth--
    if (ch === ',' && depth === 0) {
      parts.push(part.trim())
      part = ''
      continue
    }
    part += ch
  }
  parts.push(part.trim())
  return parts
}

/** custom-property declaration ending on a semicolon OR on its block's close */
const DECL_RE = /(--[a-zA-Z0-9-]+)\s*:\s*([^;{}]+)(?:;|$)/g

/** declarations of every block whose selector matches, merged in source
 *  order (later blocks win, mirroring the cascade for equal specificity) */
function declarations(css: string, selectorRe: RegExp): Vars {
  const out: Vars = new Map()
  // \s*: brand.css spaces its braces, the package css is minified
  const blockRe = new RegExp(`${selectorRe.source}\\s*\\{([^{}]*)\\}`, 'g')
  for (const m of css.matchAll(blockRe)) {
    for (const d of m[1]!.matchAll(DECL_RE)) {
      out.set(d[1]!, d[2]!.trim())
    }
  }
  return out
}

/** declarations of a sheet's TOP-LEVEL `:root` blocks alone, merged in source
 *  order: a `:root` block nested inside an at-rule (`@media`, `@supports`) is
 *  not read (its declarations hold under a condition the gate does not
 *  evaluate), and a theme block (`:root:not([data-theme=…])`,
 *  `:root[data-theme=…]`) or attribute-qualified `:root[…]` is no `:root`
 *  block. */
function rootDeclarations(css: string): Vars {
  const out: Vars = new Map()
  const text = blankComments(css)
  let depth = 0
  let buf = ''
  let body = ''
  let quote: string | null = null
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]!
    if (quote) {
      if (depth === 0) buf += ch
      else body += ch
      if (ch === '\\' && i + 1 < text.length) {
        const next = text[++i]!
        if (depth === 0) buf += next
        else body += next
      } else if (ch === quote) quote = null
      continue
    }
    if (ch === "'" || ch === '"') {
      quote = ch
      if (depth === 0) buf += ch
      else body += ch
      continue
    }
    if (ch === '{') {
      if (depth === 0) body = ''
      else body += ch
      depth++
      continue
    }
    if (ch === '}') {
      depth--
      if (depth === 0) {
        const selector = buf.trim()
        if (!selector.startsWith('@') && selectorList(selector).some((s) => s === ':root')) {
          for (const d of body.matchAll(DECL_RE)) out.set(d[1]!, d[2]!.trim())
        }
        buf = ''
        body = ''
      } else if (depth > 0) {
        body += ch
      } else {
        depth = 0
        buf = ''
      }
      continue
    }
    if (ch === ';' && depth === 0) {
      buf = ''
      continue
    }
    if (depth === 0) buf += ch
    else body += ch
  }
  return out
}

interface CascadeBlocks {
  tokensLight: Vars
  tokensDark: Vars
  brandLight: Vars
  brandDark: Vars
  pkgLight: Vars
  pkgDark: Vars
  tokensRoot: Vars
  brandRoot: Vars
  pkgRoot: Vars
}

/** build ONE custom-property resolver over the six cascade tiers, highest
 *  first: theme blocks (tokens -> brand -> package) for the theme, then
 *  top-level `:root` blocks (tokens -> brand -> package). var() chains
 *  resolve recursively through the same chain; an unresolved name throws. */
function makeResolver(blocks: CascadeBlocks): (name: string, theme: Theme, seen?: Set<string>) => string {
  const resolveVar = (name: string, theme: Theme, seen = new Set<string>()): string => {
    if (seen.has(name)) throw new Error(`circular var: ${name}`)
    seen.add(name)
    const chain: (string | undefined)[] =
      theme === 'light'
        ? [
            blocks.tokensLight.get(name),
            blocks.brandLight.get(name),
            blocks.pkgLight.get(name),
            blocks.tokensRoot.get(name),
            blocks.brandRoot.get(name),
            blocks.pkgRoot.get(name),
          ]
        : [
            blocks.tokensDark.get(name),
            blocks.brandDark.get(name),
            blocks.pkgDark.get(name),
            blocks.tokensRoot.get(name),
            blocks.brandRoot.get(name),
            blocks.pkgRoot.get(name),
          ]
    const raw = chain.find((v) => v !== undefined)
    if (raw === undefined) throw new Error(`unresolved var in ${theme}: ${name}`)
    const ref = raw.match(/^var\((--[a-zA-Z0-9-]+)\)$/)
    return ref ? resolveVar(ref[1]!, theme, seen) : raw
  }
  return resolveVar
}

const tokensCss = blankComments(readFileSync(join(webDir, 'src', 'styles', 'tokens.css'), 'utf8'))
const pkgRoot = rootDeclarations(pkgCss)
const pkgLight = declarations(pkgCss, /:root:not\(\[data-theme=dark\]\)/)
const pkgDark = declarations(pkgCss, /:root\[data-theme=dark\]/)
// brand.css's :root blocks (theme switch + brand ramp + split tokens)
const brandRoot = rootDeclarations(brandCss)
// NOTE: brand.css writes [data-theme=dark] unquoted; the embedded copy
// quotes it — the quote is optional so the same regex reads both
const brandLight = declarations(brandCss, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
const brandDark = declarations(brandCss, /:root\[data-theme=['"]?dark['"]?\]/)
const tokensRoot = rootDeclarations(tokensCss)
const tokensLight = declarations(tokensCss, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
const tokensDark = declarations(tokensCss, /:root\[data-theme=['"]?dark['"]?\]/)

const resolve = makeResolver({
  tokensLight,
  tokensDark,
  brandLight,
  brandDark,
  pkgLight,
  pkgDark,
  tokensRoot,
  brandRoot,
  pkgRoot,
})
const resolveWithTokens = resolve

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

// The chart-status ruling of 2026-11-22 (chart marks scheme-invariant) was
// RE-OPENED by the owner's word of 2026-12-07 (improve-dashboards-2 design
// 4): CHART_STATUS_PALETTE is a Record<Scheme, StatusPalette>, and its four
// laws (L-A to L-D) are pinned in tests/statusPaletteContrast.spec.ts.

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

/** a percentage's NUMBER as the gate reads a fill literal, captured WHOLE:
 *  digits with an optional fraction, or a bare fraction (the UNSIGNED,
 *  EXPONENT-FREE core of CSS's number token: 20, 8.3, .5. A sign or an
 *  exponent, `+20%` or `1e1%`, paints in the browser and is REFUSED here:
 *  a red through the skipped list, never a green), then the percent sign.
 *  fix-compare-base-row-tint-
 *  contrast's code review, item 1: both parsers once captured `[\d.]+` and
 *  parsed it with parseFloat, so a LONE DOT was NaN — and a NaN share was
 *  blended and measured (the walk printed `NaN:1` on `#NaNNaNNaN` and stayed
 *  green); parseFloat reads a PREFIX, so a finite check alone would still
 *  take `20.` as 20 and `1.2.3` as 1.2, two strings the browser drops as no
 *  number (no tint painted) while the gate measured a well-formed wash. The
 *  grammar refuses them by shape; both parsers share it, so they cannot
 *  drift apart */
const PCT = String.raw`((?:\d+(?:\.\d+)?|\.\d+)%)`
/** CSS's own whitespace inside a literal — space, tab, CR, LF, FF — where the
 *  browser allows it (round 2's item 3, one shared constant as PCT is). JS
 *  `\s` also matches a NO-BREAK SPACE, a character the browser DROPS the
 *  declaration for: the gate read the same wash off a literal that never
 *  painted, and the file stayed green. `WS1` requires one or more, used
 *  between a six-digit hash token and its percentage (fix-contrast-gate-mechanics,
 *  item 4): Chromium drops `#8a5a0610%` as an eight-digit hash plus stray `%`. */
const WS = String.raw`[ \t\r\n\f]*`
const WS1 = String.raw`[ \t\r\n\f]+`
/** both literals ANCHORED to the whole declared value (round 2's item 2; the
 *  declaration reader trims). The four slots are consumed through
 *  `background`, where a second layer is legal: a gradient BENEATH the wash
 *  paints (the words sit on the wash over that layer), `!important` makes the
 *  value invalid at computed-value time — and the unanchored exec read the
 *  wash alone and measured it over the site's surface, green. A value
 *  carrying more than the literal is not the literal: null, the pair skips,
 *  counted. A comment written INSIDE the declared value (before its
 *  semicolon; brand.css is read raw, tokens.css comment-blanked) makes it not
 *  whole the same way — a loud red, never a green: this change's ruling */
const WASH_LITERAL = new RegExp(
  String.raw`^color-mix\(in oklab,${WS}var\((--[a-zA-Z0-9-]+)\)${WS}${PCT},${WS}transparent\)$`,
)
const TWO_TOKEN_LITERAL = new RegExp(
  String.raw`^color-mix\(in oklab,${WS}var\((--[a-zA-Z0-9-]+)\)${WS}${PCT},${WS}var\((--[a-zA-Z0-9-]+)\)${WS}${PCT}\)$`,
)

/** the captured percentage (its percent sign included) as a finite number of
 *  percents INSIDE 0..100, both bounds included (`100%` paints an opaque
 *  band, `0%` a transparent one), or null. The grammar lets no NaN through;
 *  this is the law's floor under it (B2R2-01: no NaN ever reaches the blend).
 *  THE RANGE (round 2's item 1): color-mix's percentages run 0 to 100 (CSS
 *  Color 5) and the browser DROPS a declaration above it; the parsers once
 *  blended at an alpha above one — channels left 0..255, and from 195 to 250
 *  percent the walk PASSED on a garbage measure of a tint never painted */
function pctOf(text: string): number | null {
  const n = parseFloat(text)
  return Number.isFinite(n) && n >= 0 && n <= 100 ? n : null
}

/** a fill's literal, `color-mix(in oklab, var(<hue>) <pct>%, transparent)`:
 *  the hue TOKEN and the percentage as a fraction (PCT, captured whole).
 *  controlMix's parse generalised to any slot (the hue is the literal's own
 *  token, never text-primary's by assumption). null on ANY other shape — a
 *  percentage that is not a number or out of range, a whitespace the browser
 *  does not read, a value carrying more than the literal (a second layer,
 *  `!important`: the literal is matched WHOLE, see WASH_LITERAL): fail-closed,
 *  a changed string fails the parse and the pair is skipped, never a NaN
 *  pass */
function mixLiteral(raw: string): { hue: string; pct: number } | null {
  const m = WASH_LITERAL.exec(raw)
  if (!m) return null
  const pct = pctOf(m[2]!)
  return pct === null ? null : { hue: m[1]!, pct: pct / 100 }
}

/** a fill slot's mix for a theme (the hue-percent-transparent literal): the
 *  hue resolved and its percentage; null when the slot is not the ruled
 *  literal or the hue does not resolve to a measurable OPAQUE colour (a hue
 *  carrying alpha is not the shape this blend paints: fail-closed) */
function fillMix(
  theme: Theme,
  slot: string,
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
): { hue: Rgba; pct: number } | null {
  const mix = mixLiteral(resolveFn(slot, theme))
  if (!mix) return null
  const hue = parseCssColor(resolveFn(mix.hue, theme))
  return hue && hue[3] === 1 ? { hue, pct: mix.pct } : null
}

/** a fill's OPAQUE literal, `color-mix(in oklab, var(<first>) <pct>%,
 *  var(<second>) <rest>%)`: two tokens, no transparent, the percentages
 *  (PCT, captured whole) summing to 100 (off that sum the mix would carry
 *  alpha: refused) — the mix paints opaque and IGNORES its surface (the
 *  selected tint's dark shape, fix-compare-base-row-tint-contrast). null on
 *  ANY other shape: a percentage that is not a number, a colour written as a
 *  literal, a third colour; and, as for the wash (WASH_LITERAL), a whitespace
 *  the browser does not read or a value carrying more than the literal */
function mixTwoLiteral(raw: string): { first: string; pct: number; second: string } | null {
  const m = TWO_TOKEN_LITERAL.exec(raw)
  if (!m) return null
  const first = pctOf(m[2]!)
  const second = pctOf(m[4]!)
  // the sum check written as what PASSES, so a NaN difference fails it: the
  // old `> 1e-9` form was false for NaN and let a dot-alone percentage through
  if (first === null || second === null || !(Math.abs(first + second - 100) <= 1e-9)) return null
  return { first: m[1]!, pct: first / 100, second: m[3]! }
}

/** a fill slot's OPAQUE mix for a theme (the two-token literal): both tokens
 *  resolved; null when the slot is not that literal or a token does not
 *  resolve to a measurable OPAQUE colour */
function fillTwoMix(
  theme: Theme,
  slot: string,
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
): { first: Rgba; pct: number; second: Rgba } | null {
  const mix = mixTwoLiteral(resolveFn(slot, theme))
  if (!mix) return null
  const first = parseCssColor(resolveFn(mix.first, theme))
  const second = parseCssColor(resolveFn(mix.second, theme))
  return first && second && first[3] === 1 && second[3] === 1 ? { first, pct: mix.pct, second } : null
}

/** a fill slot's literal that is an EIGHT-DIGIT HEX: a colour at its own
 *  alpha (the package's pressed fill, `#0b305629` light and `#bfd6fd42` dark).
 *  The third ruled shape (fix-entity-id-prefix-on-fill), read off the
 *  literal's own text: null on any other spelling — a six-digit hex (an
 *  OPAQUE fill is no wash), an `ff` alpha, rgb(), oklab(), a var() still to
 *  walk — so a drifted slot skips its pair instead of painting a guess */
function alphaHexLiteral(raw: string): Rgba | null {
  const s = raw.trim()
  if (!/^#[0-9a-fA-F]{8}$/.test(s)) return null
  const rgba = parseCssColor(s)
  return rgba && rgba[3] < 1 ? rgba : null
}

/** a fill's literal, `color-mix(in oklab, #rrggbb <pct>%, transparent)`: a
 *  wash whose hue is a SIX-DIGIT HEX literal — the FOURTH ruled shape
 *  (fix-contrast-sites-3: the diff mark's wash, `#8a5a06` at 10 percent light
 *  and `#facc15` at 12 dark). The hue opaque and spelled in six digits (CSS
 *  colour literals are case-insensitive: `#8A5A06` paints the same), the
 *  percentage as PCT captured whole — the token-hued wash's grammar, range
 *  and whitespace laws (WASH_LITERAL). null on ANY other spelling: a 3-, 4-
 *  or 8-digit hex, rgb(), oklch(), a var() hue (the token-hued wash's
 *  shape), a second colour that is not transparent, a second layer,
 *  `!important`, a comment inside the value, a NO-BREAK SPACE, a percentage
 *  out of range or not a number: fail-closed, the pair skips */
const HEX_HUE_WASH_LITERAL = new RegExp(
  String.raw`^color-mix\(in oklab,${WS}(#[0-9a-fA-F]{6})${WS1}${PCT},${WS}transparent\)$`,
)
function hexHueWashLiteral(raw: string): { hue: Rgba; pct: number } | null {
  const m = HEX_HUE_WASH_LITERAL.exec(raw)
  if (!m) return null
  const pct = pctOf(m[2]!)
  if (pct === null) return null
  const hue = parseCssColor(m[1]!)
  return hue && hue[3] === 1 ? { hue, pct: pct / 100 } : null
}

/** a fill kind composited over an OPAQUE surface in sRGB, by the SHAPE of
 *  the slot's literal for the theme (never by the kind's or the theme's
 *  assumption — the resolver's hole of fix-compare-base-row-tint-contrast:
 *  a dark theme once handed the light wash would have been measured on it,
 *  green). The hue-percent-transparent wash blends over the surface (the I1
 *  helpers' blend: `color-mix(in oklab, C p%, transparent)` paints C at
 *  alpha p, so the pixel is p*C + (1-p)*surface per channel); the opaque
 *  two-token mix blends its own two tokens and ignores the surface; the
 *  eight-digit hex (the pressed fill) is its colour at its own alpha over
 *  the surface. null — the pair skips, counted, and the walk reds — when the
 *  literal is none of the three ruled shapes, a named token does not resolve
 *  to a measurable opaque colour, or the surface does not resolve.
 *  fix-contrast-sites-3: the fourth shape, the hex-hued wash, is read by its
 *  kind ALONE — the `diff-subtle` slot is pinned as that literal (C4), so a
 *  drifted slot (a var() hue the token-hued wash would parse, an eight-digit
 *  hex the pressed reader would take) skips the pair instead of measuring on
 *  another shape's licence.
 *  fix-compare-shell-contrast: `row-hover` (`--color-row-bg-hover`) likewise
 *  carries a per-kind guard reading `alphaHexLiteral` ALONE (mirroring
 *  `diff-subtle`, never falling through `fillMix` or `fillTwoMix`; `pressed`
 *  stays untouched), so a token-hued or two-token `color-mix()` drift on the
 *  row-hover slot skips the pair instead of measuring */
function compositeFill(
  theme: Theme,
  kind: FillKind,
  base: Rgba,
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
): Rgba | null {
  if (base[3] !== 1) return null
  if (kind === 'diff-subtle') {
    const wash = hexHueWashLiteral(resolveFn(FILL_SLOT[kind], theme))
    if (!wash) return null
    const blend = (h: number, b: number) => h * wash.pct + b * (1 - wash.pct)
    return [blend(wash.hue[0], base[0]), blend(wash.hue[1], base[1]), blend(wash.hue[2], base[2]), 1]
  }
  if (kind === 'row-hover') {
    const alphaHex = alphaHexLiteral(resolveFn(FILL_SLOT[kind], theme))
    return alphaHex ? composite(alphaHex, base) : null
  }
  const wash = fillMix(theme, FILL_SLOT[kind], resolveFn)
  if (wash) {
    const blend = (h: number, b: number) => h * wash.pct + b * (1 - wash.pct)
    return [blend(wash.hue[0], base[0]), blend(wash.hue[1], base[1]), blend(wash.hue[2], base[2]), 1]
  }
  const opaque = fillTwoMix(theme, FILL_SLOT[kind], resolveFn)
  if (opaque) {
    const blend = (x: number, y: number) => x * opaque.pct + y * (1 - opaque.pct)
    return [blend(opaque.first[0], opaque.second[0]), blend(opaque.first[1], opaque.second[1]), blend(opaque.first[2], opaque.second[2]), 1]
  }
  const alphaHex = alphaHexLiteral(resolveFn(FILL_SLOT[kind], theme))
  return alphaHex ? composite(alphaHex, base) : null
}

// ── THE LIVE WORDS (fix-live-label-contrast, P1 + P2) ─────────────────────
//
// THE RULING (the master's, 2026-12-08): every live WORD reads the accent
// text pair (--color-intent-primary-text); the DOT keeps the pulse
// (--tor-live-pulse). Three words painted themselves with the pulse
// colour, each at --tor-text-xs (normal-size content text: 12 px inside
// the report's type scope, 13 px at the root) with nothing else carrying
// the state for a reader who cannot see the dot, none clearing 4.5:1 in
// the light theme (2.09 / 2.10 / 2.00): the report head's "live now", the run
// switcher's "live", the test run card's "live" or "uploading". The runs
// table's live word and the toolbar's live toggle already read the
// token (the two precedents the ruling stands on).
//
// P1, THE MEASURED WALK, reads the RULES, never a list of colours: each
// word rule's colour token and the surface token of the element the
// word sits on are read from the site's own file (TorPopover.vue for
// the switcher's panel), resolved per theme through the gate's
// resolver, and measured with measurePair (fail-closed: null fails,
// never a silent pass). So the pin follows a moved surface (red when
// the new pair is under 4.5:1 or unmeasurable), refuses a literal (a
// rule carrying no token has nothing to resolve) and reds by
// MEASUREMENT when the pulse token returns to a rule.
//
// P2, THE SOURCE LAW: (a) each of the three rules carries the accent
// token by name (the `ruleHas` reading of listsScrollTables.spec.ts);
// (b) corpus-wide, no style block under web/src declares the pulse
// token as its `color` property (the backgrounds and shadows of the
// dots and the pulse ring keep it), so a fourth live word cannot arrive
// on the pulse unnoticed.

const LIVE_PULSE = '--tor-live-pulse'
const ACCENT_TEXT = '--color-intent-primary-text'
const AA_TEXT = 4.5

interface LiveWordSite {
  /** the word, for the report lines */
  word: string
  /** the file carrying the word rule, web-relative */
  file: string
  /** the word rule's selector */
  rule: string
  /** the rule painting the surface the word sits on */
  surfaceRule: string
  /** the file carrying the surface rule when it is not the word's own
   *  (the popover panel is the primitive's: read, never edited) */
  surfaceIn?: string
  /** refine-control-look: the surface rule's property that names the ground
   *  (`background` unless the ground arrives through a custom property: the
   *  live control's `--color-control-bg`) */
  surfaceProp?: string
  /** fix-run-switcher-popover-390: the rules that win over `rule` on this
   *  site, most specific first (the cascade's sense: the one that
   *  REACHES the word is the first of them declaring a colour, else
   *  `rule`) */
  winners?: readonly string[]
  /** the fill the surface carries on this site (the active row's hover
   *  fill; fix-l21-muted-words-on-class-fills: the accent and nav-active
   *  fills of the rows whose fill arrives through a :class binding),
   *  composited over the surface token */
  fill?: FillKind
  /** fix-contrast-sites-3: the site's fill STACK, outermost first (the
   *  ancestor's fill, then each descendant's own), each composited over the
   *  last, the first over the surface token; fail-closed per layer (a drifted
   *  layer skips the pair, counted). A single `fill` reads as before */
  fills?: readonly FillKind[]
  /** fix-l21-muted-words-on-class-fills: the step-up rule's EVERY selector
   *  in the rule's order (the hover parts, the keyboard-focus twins, then
   *  the at-rest winner, the last of them): the source law reads each of
   *  them by name */
  parts?: readonly string[]
}

/** the measured fill kinds, each bound to ONE token (FILL_SLOT). Three are a
 *  `color-mix(in oklab, <hue> p%, transparent)` literal: the control hover
 *  (text-primary's mix), the accent subtle fill and the nav item's active
 *  fill (teal's light, spring's dark). The fourth, the selected tint
 *  (fix-compare-base-row-tint-contrast), is ONE token of TWO shapes by theme:
 *  light the hue-percent-transparent mix (teal-600 at 20 percent, over the
 *  site's surface); dark an OPAQUE two-token mix (`color-mix(in oklab,
 *  var(--color-bg-raised) 85%, var(--color-text-primary) 15%)`) that ignores
 *  its surface. compositeFill reads the literal's own SHAPE, never the
 *  theme's or the kind's assumption; any other literal is null (fail-closed).
 *  fix-entity-id-prefix-on-fill adds two, both for the id's prefix: the
 *  control fill at rest (`control`, `--color-control-bg`: text-primary's own
 *  wash, 8.3 percent light and 14 dark) and the pressed fill (`pressed`,
 *  `--color-control-bg-active`: the package's EIGHT-DIGIT HEX, `#0b305629`
 *  light and `#bfd6fd42` dark — the one control slot brand.css never
 *  rebinds), a THIRD shape, a colour at its own alpha that blends over the
 *  surface. fix-contrast-sites-3 adds the diff mark's wash (`diff-subtle`,
 *  `--tor-diff-bg-subtle`): a hue-percent-transparent mix whose hue is a
 *  SIX-DIGIT HEX literal, a FOURTH shape that its kind reads ALONE (see
 *  compositeFill). fix-compare-shell-contrast adds the package's row-hover
 *  wash (`row-hover`, `--color-row-bg-hover`: `#1658790f` light and
 *  `#9ebff012` dark), guarded per-kind in `compositeFill` to read
 *  `alphaHexLiteral` ALONE (never falling through `fillMix` / `fillTwoMix`) */
type FillKind = 'control-hover' | 'accent-subtle' | 'nav-active' | 'row-selected' | 'control' | 'pressed' | 'diff-subtle' | 'row-hover'
const FILL_SLOT: Record<FillKind, string> = {
  'control-hover': '--color-control-bg-hover',
  'accent-subtle': '--color-accent-bg-subtle',
  'nav-active': '--color-nav-item-bg-active',
  'row-selected': '--tor-row-selected',
  control: '--color-control-bg',
  pressed: '--color-control-bg-active',
  'diff-subtle': '--tor-diff-bg-subtle',
  'row-hover': '--color-row-bg-hover',
}

const LIVE_WORD_SITES: readonly LiveWordSite[] = [
  {
    word: 'the report head\'s "live now"',
    file: 'src/views/TestRunReportView.vue',
    rule: '.rp-live',
    surfaceRule: '.rp-head',
  },
  {
    word: 'the run switcher\'s "live"',
    file: 'src/components/report/RunSwitcher.vue',
    rule: '.rs-live',
    surfaceRule: '.tor-pop',
    surfaceIn: 'src/components/ui/TorPopover.vue',
  },
  {
    word: 'the run switcher\'s "live" on the active row',
    file: 'src/components/report/RunSwitcher.vue',
    rule: '.rs-live',
    winners: ['.rs-opt.active .rs-live'],
    surfaceRule: '.tor-pop',
    surfaceIn: 'src/components/ui/TorPopover.vue',
    fill: 'control-hover',
  },
  {
    word: 'the test run card\'s "live" or "uploading"',
    file: 'src/components/TestRunCard.vue',
    rule: '.livetag',
    surfaceRule: '.card',
  },
]

/** one rule of a comment-blanked sheet: its selector text and its body
 *  (fix-l21-scanner-class-fills, U5). The walk is quote-aware (a brace
 *  inside a string is none) and descends through at-rules: every rule is
 *  its own entry, nested ones included, in document order; an at-rule's
 *  own entry carries its `@` selector, which no site asks for. */
interface RuleText {
  selector: string
  body: string
}

function ruleTexts(source: string): RuleText[] {
  const text = blankComments(source)
  const out: RuleText[] = []
  const stack: { selector: string; body: string }[] = []
  let buf = ''
  let quote: string | null = null
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]!
    if (quote) {
      buf += ch
      if (stack.length > 0) stack[stack.length - 1]!.body += ch
      if (ch === '\\' && i + 1 < text.length) {
        buf += text[i + 1]!
        if (stack.length > 0) stack[stack.length - 1]!.body += text[i + 1]!
        i++
      } else if (ch === quote) quote = null
      continue
    }
    if (ch === "'" || ch === '"') {
      quote = ch
      buf += ch
      if (stack.length > 0) stack[stack.length - 1]!.body += ch
      continue
    }
    if (ch === '{') {
      stack.push({ selector: buf, body: '' })
      buf = ''
      continue
    }
    if (ch === '}') {
      const b = stack.pop()
      if (b) out.push({ selector: b.selector, body: b.body })
      buf = ''
      continue
    }
    if (ch === ';' && stack.length === 0) {
      // a block-less at-rule (`@import`, `@charset`) ends at its semicolon: no rule's selector text
      buf = ''
      continue
    }
    buf += ch
    if (stack.length > 0) stack[stack.length - 1]!.body += ch
  }
  return out
}

const ruleHolds = (rule: RuleText, selector: string): boolean => selectorList(rule.selector).includes(selector.trim())

/** true when a CSS rule `selector { … decl … }` exists in source: the
 *  selector stands in ANY position of the rule's selector list (the
 *  `ruleHas` reading of listsScrollTables.spec.ts led a line or a comma
 *  group; fix-l21-scanner-class-fills reads it wherever it stands), inside
 *  an at-rule included; the body holds `decl` */
function ruleHas(source: string, selector: string, decl: string): boolean {
  return ruleTexts(source).some((rule) => ruleHolds(rule, selector) && rule.body.includes(decl))
}

/** the LAST declaration of `prop` in the rule `selector { … }`: a later
 *  rule of the same selector wins, as in the cascade. null when no rule
 *  of that selector declares the property. The rule is read wherever its
 *  selector stands in the rule's list (fix-l21-scanner-class-fills: the
 *  leading-only reading missed a selector behind another on one line — a
 *  format-only change red a true pin, and a later one-line group that
 *  re-painted a winner left the gate green on the stale value). */
function ruleDecl(source: string, selector: string, prop: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const declRe = new RegExp(`(?:^|[;\\n])\\s*${esc(prop)}\\s*:\\s*([^;\\n]+)`, 'g')
  let value: string | null = null
  for (const rule of ruleTexts(source)) {
    if (!ruleHolds(rule, selector)) continue
    for (const d of rule.body.matchAll(declRe)) value = d[1]!.trim()
  }
  return value
}

/** the one token a declaration names, when it names exactly one:
 *  `var(--x)`. A literal, a list, or a var() carrying a fallback names
 *  none (the gate reads tokens, never a page's literal). */
function soleToken(decl: string | null): string | null {
  const m = decl && /^var\(\s*(--[a-zA-Z0-9-]+)\s*\)$/.exec(decl)
  return m ? m[1]! : null
}

/** the style blocks of one web-relative file, comments blanked, each
 *  with the line it starts on: the whole sheet for .css, every <style>
 *  block for .vue (a template or a script never reads as a rule) */
function styleBlocks(rel: string): { css: string; line: number }[] {
  const text = readFileSync(join(webDir, rel), 'utf8')
  if (rel.endsWith('.css')) return [{ css: blankComments(text), line: 1 }]
  const out: { css: string; line: number }[] = []
  for (const m of text.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)) {
    out.push({ css: blankComments(m[1]!), line: text.slice(0, m.index).split('\n').length })
  }
  return out
}

/** the style text of one file: its blocks, joined */
function styleOf(rel: string): string {
  return styleBlocks(rel)
    .map((b) => b.css)
    .join('\n')
}

// fix-l21-scanner-class-fills (U5): the readers above read a selector in ANY
// position of its rule's selector list, so a comma group's layout is no
// pin's precondition and a later one-line group that re-paints a winner is
// read (the last rule wins). The pins run over synthetic sheets and over the
// tree's own switcher, as written and collapsed onto one line.
describe('the rule readers (fix-l21-scanner-class-fills, U5): a selector is read wherever it stands in its rule, the last rule wins, nothing over-reads', () => {
  it('P7: a selector behind another on one line is read (the value, and true); a selector on its own line and inside an at-rule as before', () => {
    const css = '.a .x, .a .y { color: var(--t); }'
    expect(ruleDecl(css, '.a .y', 'color')).toBe('var(--t)')
    expect(ruleHas(css, '.a .y', 'color: var(--t)')).toBe(true)
    expect(ruleDecl(css, '.a .x', 'color')).toBe('var(--t)')
    expect(ruleHas(css, '.a .x', 'color: var(--t)')).toBe(true)
    // three selectors on one line, the asked one in the middle and the last
    expect(ruleDecl('.p .q, .p .r, .p .s { color: var(--u); }', '.p .r', 'color')).toBe('var(--u)')
    expect(ruleDecl('.p .q, .p .r, .p .s { color: var(--u); }', '.p .s', 'color')).toBe('var(--u)')
    // inside an at-rule, indented, a multi-line body: as the old reader took it
    const nested = '@media (max-width: 640px) {\n  .p .x,\n  .p .y {\n    margin: 0;\n    color: var(--m);\n  }\n}'
    expect(ruleDecl(nested, '.p .y', 'color')).toBe('var(--m)')
    expect(ruleHas(nested, '.p .y', 'color: var(--m)')).toBe(true)
    // a block-less at-rule before the first rule is no selector text (the landed regex read past its `;`)
    expect(ruleDecl('@import url("./x.css");\n.a .y { color: var(--t); }', '.a .y', 'color')).toBe('var(--t)')
  })

  it('P7: a later comma group wins, as the cascade does (the leading-only reader returned the stale earlier value: the false green)', () => {
    const css = ['.rs-opt.active .rs-when { color: var(--one); }', '.q .r, .rs-opt.active .rs-when { color: var(--two); }'].join('\n')
    expect(ruleDecl(css, '.rs-opt.active .rs-when', 'color')).toBe('var(--two)')
    // the last declaration of the last rule: a later declaration inside one rule wins too
    expect(ruleDecl('.a .y { color: var(--one); color: var(--two); }', '.a .y', 'color')).toBe('var(--two)')
    // ruleHas is existential over the rules: the later group is read beside the earlier
    expect(ruleHas(css, '.rs-opt.active .rs-when', 'color: var(--two)')).toBe(true)
    // a property the rule never declares reads null; a declaration no rule holds reads false
    expect(ruleDecl(css, '.rs-opt.active .rs-when', 'font-size')).toBeNull()
    expect(ruleHas(css, '.rs-opt.active .rs-when', 'color: var(--three)')).toBe(false)
  })

  it('P7: nothing over-reads — a longer class is another selector, a selector inside :is() is not the compound’s, an absent selector reads null and false; a comma inside :is() or an attribute’s value is no separator', () => {
    expect(ruleDecl('.a .y-x { color: var(--t); }', '.a .y', 'color')).toBeNull()
    expect(ruleHas('.a .y-x { color: var(--t); }', '.a .y', 'color: var(--t)')).toBe(false)
    expect(ruleDecl('.a:is(.y, .z) { color: var(--t); }', '.y', 'color')).toBeNull()
    expect(ruleHas('.a:is(.y, .z) { color: var(--t); }', '.y', 'color: var(--t)')).toBe(false)
    expect(ruleDecl('.b .y { color: var(--t); }', '.a .y', 'color')).toBeNull()
    expect(ruleHas('.b .y { color: var(--t); }', '.a .y', 'color: var(--t)')).toBe(false)
    // the two whole selectors read their rule's value: a reader split on every comma finds neither
    expect(ruleDecl('.a:is(.y, .z) { color: var(--t); }', '.a:is(.y, .z)', 'color')).toBe('var(--t)')
    expect(ruleDecl(".y[data-x='a,b'] { color: var(--t); }", ".y[data-x='a,b']", 'color')).toBe('var(--t)')
    const both = ".a:is(.y, .z), .y[data-x='a,b'] { color: var(--t); }"
    expect(ruleHas(both, '.a:is(.y, .z)', 'color: var(--t)')).toBe(true)
    expect(ruleHas(both, ".y[data-x='a,b']", 'color: var(--t)')).toBe(true)
    expect(ruleHas(both, '.y[data-x=', 'color: var(--t)')).toBe(false) // a part matches whole
    // a declaration quoted in a comment is none; a brace inside a string breaks no rule
    expect(ruleDecl('.a .y { /* color: var(--t); */ }', '.a .y', 'color')).toBeNull()
    expect(ruleDecl(".a .y { content: '{'; color: var(--t); }", '.a .y', 'color')).toBe('var(--t)')
    expect(ruleDecl(".a .y { content: '}'; }\n.a .y { color: var(--t); }", '.a .y', 'color')).toBe('var(--t)')
  })

  it('P7: the switcher’s three quiet-word selectors read the same value as written (each on its own line) and collapsed onto one line; the fail-open shape, a later one-line group re-painting the active row’s live word, is read', () => {
    const css = styleOf('src/components/report/RunSwitcher.vue')
    const selectors = ['.rs-opt.active .rs-when', '.rs-opt.active .rs-mark-base', '.rs-opt.active .rs-mark-hidden']
    const secondary = 'color: var(--color-text-secondary)'
    for (const sel of selectors) {
      expect(ruleDecl(css, sel, 'color'), sel).toBe('var(--color-text-secondary)')
      expect(ruleHas(css, sel, secondary), sel).toBe(true)
    }
    // THE SAME RULE collapsed onto one line (a prettier pass, a hand edit): read alike
    const collapsed = css.replace(/\.rs-opt\.active \.rs-when,\s*\.rs-opt\.active \.rs-mark-base,\s*\.rs-opt\.active \.rs-mark-hidden \{/, '.rs-opt.active .rs-when, .rs-opt.active .rs-mark-base, .rs-opt.active .rs-mark-hidden {')
    expect(collapsed).not.toBe(css)
    for (const sel of selectors) {
      expect(ruleDecl(collapsed, sel, 'color'), sel).toBe('var(--color-text-secondary)')
      expect(ruleHas(collapsed, sel, secondary), sel).toBe(true)
    }
    // THE FAIL-OPEN SHAPE: a later one-line comma group re-paints the active row's live word with the pulse
    const repainted = `${collapsed}\n.z .q, .rs-opt.active .rs-live { color: var(--tor-live-pulse); }`
    expect(ruleDecl(repainted, '.rs-opt.active .rs-live', 'color')).toBe('var(--tor-live-pulse)')
    expect(ruleHas(repainted, '.rs-opt.active .rs-live', 'color: var(--tor-live-pulse)')).toBe(true)
    expect(ruleHas(repainted, '.z .q', 'color: var(--tor-live-pulse)')).toBe(true) // the group's first selector too
    // the tree's own sheet holds no such rule: the pulse paints no word (P2 (b)'s law)
    expect(ruleHas(css, '.rs-opt.active .rs-live', `color: var(${LIVE_PULSE})`)).toBe(false)
  })
})

// resolve and resolveWithTokens are ONE unified cascade resolver (built at
// the top of this file: fix-contrast-gate-mechanics, design 1).

/** one word on its surface: the rule's colour token and the surface
 *  rule's token, resolved per theme, measured. ratio null (with the
 *  reason in `note`) when a rule carries no token, a name resolves
 *  nowhere, or the shape is unmeasurable: never a silent pass. */
function measureLiveWord(
  site: LiveWordSite,
  theme: Theme,
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
): { label: string; ratio: number | null; note: string } {
  const label = `${theme}: ${site.word} on ${site.surfaceRule} (${site.surfaceIn ?? site.file})`
  let inkDecl: string | null = null
  for (const sel of [...(site.winners ?? []), site.rule]) {
    inkDecl = ruleDecl(styleOf(site.file), sel, 'color')
    if (inkDecl !== null) break
  }
  const inkToken = soleToken(inkDecl)
  if (!inkToken) {
    return { label, ratio: null, note: `the rule ${site.rule} carries no colour token (its color reads: ${inkDecl ?? 'nothing'})` }
  }
  const surfaceDecl = ruleDecl(styleOf(site.surfaceIn ?? site.file), site.surfaceRule, site.surfaceProp ?? 'background')
  const surfaceToken = soleToken(surfaceDecl)
  if (!surfaceToken) {
    return { label, ratio: null, note: `the rule ${site.surfaceRule} paints no surface token (its background reads: ${surfaceDecl ?? 'nothing'})` }
  }
  try {
    const ink = resolveFn(inkToken, theme)
    let surface = resolveFn(surfaceToken, theme)
    const stack = site.fills ?? (site.fill ? [site.fill] : [])
    if (stack.length) {
      // the fill(s) over the surface (the I1 helpers' sRGB composite,
      // unrounded), each layer through the slot of its own fill kind, a
      // stack's layer over the one before it (fix-contrast-sites-3); a layer
      // that does not composite skips the pair, naming itself
      let fill = parseCssColor(surface)
      if (!fill) return { label, ratio: null, note: `${surfaceToken} (${surface}): the ${stack[0]} fill does not composite` }
      for (const kind of stack) {
        const over = compositeFill(theme, kind, fill, resolveFn)
        if (!over) return { label, ratio: null, note: `${surfaceToken} (${surface}): the ${kind} fill does not composite` }
        fill = over
      }
      surface = toHex(fill)
      const inkRgba = parseCssColor(ink)
      const ratio = inkRgba ? contrast(inkRgba, fill) : null
      const named = `the ${stack.join(' then ')} ${stack.length === 1 ? 'fill' : 'fills'}`
      const pair = `${inkToken} (${ink}) on ${named} over ${surfaceToken} (${surface})`
      return { label, ratio, note: ratio === null ? `${pair}: an unmeasurable shape` : pair }
    }
    const ratio = measurePair(ink, surface, resolveFn('--color-bg-canvas', theme))
    const pair = `${inkToken} (${ink}) on ${surfaceToken} (${surface})`
    return { label, ratio, note: ratio === null ? `${pair}: an unmeasurable shape` : pair }
  } catch (e) {
    return { label, ratio: null, note: `unresolved: ${(e as Error).message}` }
  }
}

interface LiveWordReport {
  /** every pair the walk measured, in walk order, with its ratio */
  measured: string[]
  /** the measured pairs under 4.5:1, one line each */
  below: string[]
  /** the pairs the walk could not measure: a rule with no token, a name
   *  that resolves nowhere, an unmeasurable shape */
  skipped: string[]
}

/** walk the three live words x both themes through the fail-closed math */
function liveWordReport(resolveFn: (name: string, theme: Theme) => string = resolveWithTokens): LiveWordReport {
  const measured: string[] = []
  const below: string[] = []
  const skipped: string[] = []
  for (const theme of ['light', 'dark'] as const) {
    for (const site of LIVE_WORD_SITES) {
      const p = measureLiveWord(site, theme, resolveFn)
      if (p.ratio === null) {
        skipped.push(`${p.label}: ${p.note}`)
        continue
      }
      const line = `${p.label}: ${p.ratio.toFixed(2)}:1 (${p.note})`
      measured.push(line)
      if (p.ratio < AA_TEXT) below.push(line)
    }
  }
  return { measured, below, skipped }
}

/** every `color:` declaration under web/src that names the pulse token:
 *  file:line and the declaration, sorted by path (the dots, the pulse
 *  ring and the switcher trigger's dot read it as background and shadow,
 *  which this walk never reads) */
function pulseWordOffenders(): string[] {
  const offenders: string[] = []
  const root = join(webDir, 'src')
  const files = readdirSync(root, { recursive: true, encoding: 'utf8' })
    .filter((rel) => /\.(vue|css)$/.test(rel))
    .sort()
  // the match opens at the boundary character (the declaration above
  // ends on the line before): the line is read where the property starts
  const declRe = /(^|[;{}])(\s*)color\s*:\s*([^;{}\n]+)/g
  for (const rel of files) {
    for (const { css, line } of styleBlocks(`src/${rel}`)) {
      for (const m of css.matchAll(declRe)) {
        if (!m[3]!.includes(LIVE_PULSE)) continue
        const propAt = m.index! + m[1]!.length + m[2]!.length
        const at = `web/src/${rel}:${line - 1 + css.slice(0, propAt).split('\n').length}`
        offenders.push(`${at}: color: ${m[3]!.trim()}`)
      }
    }
  }
  return offenders
}

describe('the live words (fix-live-label-contrast): the accent text pair on each word\'s own surface, both themes; the pulse never paints a word', () => {
  it('P1: the three live words x both themes clear AA, and every pair is MEASURED (six: no rule without a token, no unresolved name, no unmeasurable surface)', () => {
    const r = liveWordReport()
    // the report names every pair with its measured ratio, the failing
    // ones first, then the pairs the walk could not measure
    expect(
      r.below,
      [...r.below, ...r.skipped, ...r.measured.filter((l) => !r.below.includes(l))].join('\n'),
    ).toEqual([])
    // THE COUNT ASSERTIONS: nothing skipped, nothing unresolved: six
    // pairs measured, three words by two themes
    expect(r.skipped, r.skipped.join('\n')).toEqual([])
    expect(r.measured).toHaveLength(LIVE_WORD_SITES.length * 2)
  })

  for (const theme of ['light', 'dark'] as const) {
    for (const site of LIVE_WORD_SITES) {
      it(`P1: ${theme}: ${site.word} on ${site.surfaceRule}'s surface >= 4.5:1 (measured on the rules' own tokens)`, () => {
        const p = measureLiveWord(site, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('P2 (a): each of the three word rules carries the accent text token by name, and the pulse token never', () => {
    const offenders: string[] = []
    for (const site of LIVE_WORD_SITES) {
      const css = styleOf(site.file)
      if (!ruleHas(css, site.rule, `color: var(${ACCENT_TEXT})`)) {
        offenders.push(`${site.file}: ${site.rule} does not carry color: var(${ACCENT_TEXT})`)
      }
      if (ruleHas(css, site.rule, `color: var(${LIVE_PULSE})`)) {
        offenders.push(`${site.file}: ${site.rule}: the pulse colour paints the word`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('P2 (c) (fix-run-switcher-popover-390): the active row\'s word rule names the nav active text token, never the pulse token nor a literal; .rs-live still names the accent token', () => {
    const css = styleOf('src/components/report/RunSwitcher.vue')
    expect(ruleHas(css, '.rs-opt.active .rs-live', 'color: var(--color-nav-item-text-active)'), 'the active row rule names --color-nav-item-text-active').toBe(true)
    expect(ruleHas(css, '.rs-opt.active .rs-live', `color: var(${LIVE_PULSE})`)).toBe(false)
    expect(ruleHas(css, '.rs-live', `color: var(${ACCENT_TEXT})`), '.rs-live keeps the accent token').toBe(true)
  })

  it('P1 (active row): the pair is measured on the hover fill over the overlay, never skipped: dark about 4.61, light about 6.53', () => {
    const active = LIVE_WORD_SITES.find((x) => x.fill)!
    const dark = measureLiveWord(active, 'dark')
    const light = measureLiveWord(active, 'light')
    expect(dark.ratio, dark.note).not.toBeNull()
    expect(light.ratio, light.note).not.toBeNull()
    expect(dark.ratio!, dark.note).toBeCloseTo(4.61, 1)
    expect(light.ratio!, light.note).toBeCloseTo(6.53, 1)
  })

  it('P2 (b): no style block under web/src declares the pulse token as its color property (the dots, the pulse ring and the trigger\'s dot keep it as background and shadow)', () => {
    const offenders = pulseWordOffenders()
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})

// fix-run-switcher-row-semantics (U1): the active row's three quiet words
// read the secondary text tier on the hover fill over the panel's overlay.
// A sibling list through the same measurer: the live-word laws above keep
// their own count and the accent-token law.
const ACTIVE_ROW_QUIET_WORDS: readonly LiveWordSite[] = [
  { word: 'the active row\'s time text', rule: '.rs-when', winners: ['.rs-opt.active .rs-when'] },
  { word: 'the active row\'s compare base mark', rule: '.rs-mark-base', winners: ['.rs-opt.active .rs-mark-base'] },
  { word: 'the active row\'s hidden mark', rule: '.rs-mark-hidden', winners: ['.rs-opt.active .rs-mark-hidden'] },
].map((s) => ({
  ...s,
  file: 'src/components/report/RunSwitcher.vue',
  surfaceRule: '.tor-pop',
  surfaceIn: 'src/components/ui/TorPopover.vue',
  fill: 'control-hover' as const,
}))

describe('the active row\'s quiet words (fix-run-switcher-row-semantics, U1)', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const site of ACTIVE_ROW_QUIET_WORDS) {
      it(`U1: ${theme}: ${site.word} on the hover fill over the overlay >= 4.5:1`, () => {
        const p = measureLiveWord(site, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('U1: the pairs read dark about 4.56 and light about 6.37 (the secondary tier, on the gate\'s unrounded composite)', () => {
    for (const site of ACTIVE_ROW_QUIET_WORDS) {
      const dark = measureLiveWord(site, 'dark')
      const light = measureLiveWord(site, 'light')
      expect(dark.ratio, dark.note).not.toBeNull()
      expect(dark.ratio!, dark.note).toBeCloseTo(4.56, 1)
      expect(light.ratio!, light.note).toBeCloseTo(6.37, 1)
    }
  })

  it('U1 (source law): each active-row selector names --color-text-secondary; the base rules keep the muted token', () => {
    const css = styleOf('src/components/report/RunSwitcher.vue')
    for (const site of ACTIVE_ROW_QUIET_WORDS) {
      expect(ruleDecl(css, site.winners![0]!, 'color'), `${site.winners![0]} names the secondary token`).toBe('var(--color-text-secondary)')
      expect(ruleDecl(css, site.rule, 'color'), `${site.rule} keeps the muted token`).toBe('var(--color-text-muted)')
    }
  })
})

// fix-l21-muted-words-on-class-fills: the quiet words on fills that arrive
// through a :class binding ({ on: … }, { active: … }, { sel: … }, { hi: … },
// { target: … }): the muted-on-fill law (L21) at eleven words the scanner
// of the day could not see (fix-l21-scanner-class-fills reads them now).
// A sibling list through the same measurer: the rule that
// REACHES each word on its filled row (the step-up), its ink on the fill
// composited over the surface the row paints on, per theme; one site per word
// AND placement (a word under one fill by several placements shares its rule).
// The defect picker's linked mark is NOT here: the disabled grammar exempts it
// (design 3 of the change), and no step reaches AA inside a row faded to 0.7.
const CLASS_FILL_POPOVER = { surfaceRule: '.tor-pop', surfaceIn: 'src/components/ui/TorPopover.vue' } as const
const CLASS_FILL_RAIL = { surfaceRule: '.csh-rail', surfaceIn: 'src/components/report/compare/CompareShell.vue' } as const
/** a stepped-word site of this list: `step` is the step-up rule's every
 *  selector in the rule's order; the LAST one is the at-rest winner, the
 *  rule that reaches the word on its filled row at rest */
function stepSite(site: Omit<LiveWordSite, 'winners' | 'parts'>, step: readonly string[]): LiveWordSite {
  return { ...site, winners: [step[step.length - 1]!], parts: step }
}
const CLASS_FILL_HISTORY: readonly LiveWordSite[] = ([
  ['the history rail\'s target-row base mark', '.cmv-basemark'],
  ['the history rail\'s target-row "this attempt" mark', '.cmv-hist-current'],
  ['the history rail\'s target-row duration', '.cmv-hist-meta'],
  ['the history rail\'s target-row run-property chips', '.cmv-dimchip'],
] as const).map(([word, rule]) =>
  stepSite({ word, file: 'src/views/CompareModeView.vue', rule, ...CLASS_FILL_RAIL, fill: 'accent-subtle' }, [
    `.cmv-hist-row:hover ${rule}`,
    `.cmv-hist-row.target ${rule}`,
  ]),
)
const CLASS_FILL_QUIET_WORDS: readonly LiveWordSite[] = [
  stepSite(
    { word: 'the chosen auto-create row\'s hint', file: 'src/components/analytics/MilestoneSourcesCard.vue', rule: '.auto-hint', surfaceRule: '.card', fill: 'accent-subtle' },
    ['.auto-row:hover .auto-hint', '.auto-row.on .auto-hint'],
  ),
  // one rule for both placements (the popover's rows and the compact sheet's)
  stepSite(
    { word: 'the More browser\'s widget count on the active board\'s row (the popover)', file: 'src/components/dashboards/DashboardTabs.vue', rule: '.more-count', ...CLASS_FILL_POPOVER, fill: 'nav-active' },
    ['.more-open:hover .more-count', '.more-row.active .more-count'],
  ),
  stepSite(
    { word: 'the More browser\'s widget count on the active board\'s row (the compact sheet)', file: 'src/components/dashboards/DashboardTabs.vue', rule: '.more-count', surfaceRule: '.tor-sheet-frame', surfaceIn: 'src/components/ui/TorSheet.vue', fill: 'nav-active' },
    ['.more-open:hover .more-count', '.more-row.active .more-count'],
  ),
  // the one pair under AA at the tip: 3.67:1 dark under the muted tier (no
  // hover part: the cursor's row IS the hovered row)
  stepSite(
    { word: 'the milestone picker\'s option meta on the cursor\'s row', file: 'src/components/milestones/MilestoneCombobox.vue', rule: '.mst-opt-meta', ...CLASS_FILL_POPOVER, fill: 'control-hover' },
    ['.mst-opt.hi .mst-opt-meta'],
  ),
  stepSite(
    { word: 'the expanded defect\'s fact line', file: 'src/components/report/ResultDefectsTab.vue', rule: '.rdt-line2', surfaceRule: '.rp-right', surfaceIn: 'src/views/TestRunReportView.vue', fill: 'accent-subtle' },
    ['.rdt-row:hover .rdt-line2', '.rdt-row:focus-visible .rdt-line2', '.rdt-row.sel .rdt-line2'],
  ),
  stepSite(
    { word: 'the matrix rail\'s target-row labels', file: 'src/components/report/compare/ParamVariantTable.vue', rule: '.pvt-label', ...CLASS_FILL_RAIL, fill: 'accent-subtle' },
    ['.pvt-row:hover .pvt-label', '.pvt-row.target .pvt-label'],
  ),
  stepSite(
    { word: 'the base menu\'s target-row labels', file: 'src/components/report/compare/ParamVariantTable.vue', rule: '.pvt-label', ...CLASS_FILL_POPOVER, fill: 'accent-subtle' },
    ['.pvt-row:hover .pvt-label', '.pvt-row.target .pvt-label'],
  ),
  // fix-compare-base-row-tint-contrast: the BASE row's labels, on the SELECTED
  // tint (--tor-row-selected: a non-activation emphasis band, OUTSIDE the
  // law's fill family by the ruling — the walk measures it all the same). The
  // muted tier read UNDER AA in the light theme at every placement (4.46:1
  // over the rail, 4.48:1 over the base menu, 4.28:1 over the report pane,
  // which this list does not measure: its base row renders no label today).
  // The at-rest part is the base row's own; the hover part is the target
  // row's, shared (the tint survives the pointer)
  stepSite(
    { word: 'the matrix rail\'s base-row labels', file: 'src/components/report/compare/ParamVariantTable.vue', rule: '.pvt-label', ...CLASS_FILL_RAIL, fill: 'row-selected' },
    ['.pvt-row:hover .pvt-label', '.pvt-row.base .pvt-label'],
  ),
  stepSite(
    { word: 'the base menu\'s base-row labels', file: 'src/components/report/compare/ParamVariantTable.vue', rule: '.pvt-label', ...CLASS_FILL_POPOVER, fill: 'row-selected' },
    ['.pvt-row:hover .pvt-label', '.pvt-row.base .pvt-label'],
  ),
  stepSite(
    { word: 'the base menu\'s chosen-row meta', file: 'src/views/CompareModeView.vue', rule: '.cmv-baseopt-meta', ...CLASS_FILL_POPOVER, fill: 'accent-subtle' },
    ['.cmv-baseopt:hover .cmv-baseopt-meta', '.cmv-baseopt.on .cmv-baseopt-meta'],
  ),
  ...CLASS_FILL_HISTORY,
  stepSite(
    { word: 'the Tags and messages menus\' count on the active item', file: 'src/views/TestRunReportView.vue', rule: '.rp-dim', ...CLASS_FILL_POPOVER, fill: 'accent-subtle' },
    ['.rp-pop-item:hover .rp-dim', '.rp-pop-item.active .rp-dim'],
  ),
  stepSite(
    { word: 'the Attachments tab\'s size on the selected row', file: 'src/views/TestRunReportView.vue', rule: '.rp-dim', surfaceRule: '.rp-left', fill: 'accent-subtle' },
    ['.rp-global-row:hover .rp-dim', '.rp-global-row:focus-visible .rp-dim', '.rp-global-row.sel .rp-dim'],
  ),
  stepSite(
    { word: 'the Defects tab\'s tests list time on the open test\'s row', file: 'src/views/TestRunReportView.vue', rule: '.rp-dim', surfaceRule: '.rp-right', fill: 'accent-subtle' },
    ['.rp-dt-row:hover .rp-dim', '.rp-dt-row:focus-visible .rp-dim', '.rp-dt-row.sel .rp-dim'],
  ),
]

/** the keyboard-focus twins (the master's ruling of 2026-12-09): three of
 *  the hover fills paint on keyboard focus by the same rule (the row's
 *  `:hover, :focus-visible` fill rule), so their step-up carries that second
 *  part too: the word steps where the fill is */
const CLASS_FILL_FOCUS_TWINS: readonly (readonly [string, string])[] = [
  ['src/components/report/ResultDefectsTab.vue', '.rdt-row:focus-visible .rdt-line2'],
  ['src/views/TestRunReportView.vue', '.rp-global-row:focus-visible .rp-dim'],
  ['src/views/TestRunReportView.vue', '.rp-dt-row:focus-visible .rp-dim'],
]

/** the walk over a list of stepped-word sites x both themes (liveWordReport's
 *  shape): the class-fill words by default (fix-l21-muted-words-on-class-fills);
 *  a sibling list passes its own (fix-entity-id-prefix-on-fill) — the
 *  standing lists keep their own counts */
function classFillWordReport(
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
  sites: readonly LiveWordSite[] = CLASS_FILL_QUIET_WORDS,
): LiveWordReport {
  const measured: string[] = []
  const below: string[] = []
  const skipped: string[] = []
  for (const theme of ['light', 'dark'] as const) {
    for (const site of sites) {
      const p = measureLiveWord(site, theme, resolveFn)
      if (p.ratio === null) {
        skipped.push(`${p.label}: ${p.note}`)
        continue
      }
      const line = `${p.label}: ${p.ratio.toFixed(2)}:1 (${p.note})`
      measured.push(line)
      if (p.ratio < AA_TEXT) below.push(line)
    }
  }
  return { measured, below, skipped }
}

describe('the quiet words on class-bound fills (fix-l21-muted-words-on-class-fills): each stepped word measures at least 4.5:1 on its fill in both themes, and the source law holds', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const site of CLASS_FILL_QUIET_WORDS) {
      it(`C1: ${theme}: ${site.word} on its fill over ${site.surfaceRule}'s surface >= 4.5:1 (measured on the rules' own tokens)`, () => {
        const p = measureLiveWord(site, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('C1 (the walk): every pair is MEASURED, none skipped, none under 4.5:1 (the count: the sites by two themes)', () => {
    const r = classFillWordReport()
    expect(
      r.below,
      [...r.below, ...r.skipped, ...r.measured.filter((l) => !r.below.includes(l))].join('\n'),
    ).toEqual([])
    expect(r.skipped, r.skipped.join('\n')).toEqual([])
    expect(r.measured).toHaveLength(CLASS_FILL_QUIET_WORDS.length * 2)
  })

  it('C2 (the one pair under AA at the tip): the milestone picker\'s meta reads dark about 4.56 and light about 6.37 on the cursor\'s hover fill over the overlay (the muted tier read 3.67:1 dark)', () => {
    const site = CLASS_FILL_QUIET_WORDS.find((x) => x.file.endsWith('MilestoneCombobox.vue'))!
    const dark = measureLiveWord(site, 'dark')
    const light = measureLiveWord(site, 'light')
    expect(dark.ratio, dark.note).not.toBeNull()
    expect(light.ratio, light.note).not.toBeNull()
    expect(dark.ratio!, dark.note).toBeCloseTo(4.56, 1)
    expect(light.ratio!, light.note).toBeCloseTo(6.37, 1)
  })

  it('C3 (source law): each step-up selector names --color-text-secondary and never a literal (the at-rest part, the hover part, the keyboard-focus twin); each plain rule keeps --color-text-muted', () => {
    for (const site of CLASS_FILL_QUIET_WORDS) {
      const css = styleOf(site.file)
      for (const sel of site.parts ?? site.winners!) {
        expect(ruleDecl(css, sel, 'color'), `${site.file}: ${sel} names the secondary token`).toBe('var(--color-text-secondary)')
      }
      expect(ruleDecl(css, site.rule, 'color'), `${site.file}: ${site.rule} keeps the muted token`).toBe('var(--color-text-muted)')
    }
  })

  it('C3 (the keyboard-focus twins): the three rows that paint their hover fill on keyboard focus step their word there too', () => {
    for (const [file, sel] of CLASS_FILL_FOCUS_TWINS) {
      expect(ruleDecl(styleOf(file), sel, 'color'), `${file}: ${sel} names the secondary token`).toBe('var(--color-text-secondary)')
    }
  })

  it('C4 (the compositors): the accent fill is teal-600 at 10 percent light and spring-500 at 12 dark; the nav-active fill teal-500 at 16 light and spring-500 at 14 dark; each hue resolves to its hex', () => {
    expect(mixLiteral(resolveWithTokens('--color-accent-bg-subtle', 'light'))).toEqual({ hue: '--tor-teal-600', pct: 0.1 })
    expect(mixLiteral(resolveWithTokens('--color-accent-bg-subtle', 'dark'))).toEqual({ hue: '--tor-spring-500', pct: 0.12 })
    expect(mixLiteral(resolveWithTokens('--color-nav-item-bg-active', 'light'))).toEqual({ hue: '--tor-teal-500', pct: 0.16 })
    expect(mixLiteral(resolveWithTokens('--color-nav-item-bg-active', 'dark'))).toEqual({ hue: '--tor-spring-500', pct: 0.14 })
    expect(resolveWithTokens('--tor-teal-600', 'light')).toBe('#046c73')
    expect(resolveWithTokens('--tor-spring-500', 'dark')).toBe('#27ca85')
    expect(resolveWithTokens('--tor-teal-500', 'light')).toBe('#0a7f86')
  })

  it('C4 (fail-closed): a changed fill literal fails the parse (never a NaN pass): the pair is skipped, counted, and the walk reds', () => {
    // the parse itself refuses every other shape
    for (const raw of [
      'color-mix(in oklab, var(--tor-teal-600) ten%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 10 %, transparent)',
      // a percentage that only LOOKS numeric (fix-compare-base-row-tint-contrast's
      // code review, item 1): the dot-alone shape parseFloat made NaN (and the
      // walk measured), a dot and a letter, an empty value; and the two a
      // prefix read would take as numbers though the browser drops them as
      // no number at all
      'color-mix(in oklab, var(--tor-teal-600) .%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) .x%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) %, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 20.%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 1.2.3%, transparent)',
      // THE RANGE (round 2's item 1): above 100 the browser drops the declaration; from 195
      // to 250 percent the walk passed on a garbage blend of a tint never painted
      'color-mix(in oklab, var(--tor-teal-600) 120%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 100.0001%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 195%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 250%, transparent)',
      // THE WHOLE VALUE (round 2's item 2): a layer beneath the wash, a layer after it,
      // !important, a comment inside the value — the literal is matched whole
      'linear-gradient(var(--color-text-primary), var(--color-text-primary)), color-mix(in oklab, var(--tor-teal-600) 20%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 20%, transparent), linear-gradient(var(--color-text-primary), var(--color-text-primary))',
      'color-mix(in oklab, var(--tor-teal-600) 20%, transparent) !important',
      'color-mix(in oklab, var(--tor-teal-600) 20%, transparent) /* a note */',
      // THE WHITESPACE (round 2's item 3): a NO-BREAK SPACE where the browser allows a
      // space — it drops the declaration
      'color-mix(in oklab, var(--tor-teal-600)\u00a020%, transparent)',
      'color-mix(in oklab,\u00a0var(--tor-teal-600) 20%, transparent)',
      'color-mix(in oklab, #046c73 10%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 10%, var(--color-bg-canvas))',
      'oklab(0.5 0.1 200 / 0.1)',
      '#046c73',
    ]) {
      expect(mixLiteral(raw), raw).toBeNull()
    }
    // and what the browser PAINTS stays accepted (round 2, items 1 and 3): the range's two
    // bounds, a tab and a newline in the gaps where a space is allowed
    expect(mixLiteral('color-mix(in oklab, var(--tor-teal-600) 100%, transparent)')).toEqual({ hue: '--tor-teal-600', pct: 1 })
    expect(mixLiteral('color-mix(in oklab, var(--tor-teal-600) 0%, transparent)')).toEqual({ hue: '--tor-teal-600', pct: 0 })
    expect(mixLiteral('color-mix(in oklab, var(--tor-teal-600)\t20%, transparent)')).toEqual({ hue: '--tor-teal-600', pct: 0.2 })
    expect(mixLiteral('color-mix(in oklab,\nvar(--tor-teal-600) 20%,\ntransparent)')).toEqual({ hue: '--tor-teal-600', pct: 0.2 })
    // and the measurer skips the pair instead of passing it: a resolver that
    // drifts the accent slot's percentage string
    const drifted = (name: string, theme: Theme): string =>
      name === '--color-accent-bg-subtle' ? 'color-mix(in oklab, var(--tor-teal-600) ten%, transparent)' : resolveWithTokens(name, theme)
    const site = CLASS_FILL_QUIET_WORDS.find((x) => x.rule === '.auto-hint')!
    for (const theme of ['light', 'dark'] as const) {
      const p = measureLiveWord(site, theme, drifted)
      expect(p.ratio, `${theme}: ${p.note}`).toBeNull()
      expect(p.note).toContain('does not composite')
    }
    const r = classFillWordReport(drifted)
    expect(r.skipped.length, 'every accent-fill pair is skipped, counted').toBeGreaterThan(0)
    expect(r.measured).toHaveLength(CLASS_FILL_QUIET_WORDS.length * 2 - r.skipped.length)
  })

  // fix-compare-base-row-tint-contrast: the selected tint (--tor-row-selected),
  // ONE token of two shapes by theme — light the wash (teal-600 at 20 percent
  // over the site's surface), dark the OPAQUE two-token mix (raised at 85 over
  // text-primary at 15: it ignores its surface).
  it('C4 (the compositors, the selected tint): teal-600 at 20 percent light; dark the opaque mix of raised at 85 and text-primary at 15, both tokens resolved — read through the walk\'s OWN resolver, so THE RESOLVER\'S HOLE is this pin\'s red: the dark theme never reads the light wash', () => {
    expect(mixLiteral(resolveWithTokens('--tor-row-selected', 'light'))).toEqual({ hue: '--tor-teal-600', pct: 0.2 })
    const dark = resolveWithTokens('--tor-row-selected', 'dark')
    // the unmended chain handed the dark theme tokens.css's LIGHT literal, which mixLiteral parses: nothing failed closed on it
    expect(mixLiteral(dark), `the dark theme reads no wash (got: ${dark})`).toBeNull()
    expect(dark).toBe('color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) 15%)')
    expect(mixTwoLiteral(dark)).toEqual({ first: '--color-bg-raised', pct: 0.85, second: '--color-text-primary' })
    // the dark mix resolves BOTH tokens
    expect(resolveWithTokens('--color-bg-raised', 'dark')).toBe('#1b2424')
    expect(resolveWithTokens('--color-text-primary', 'dark')).toBe('#e8eeed')
    // light: the wash over each surface the base row paints on
    expect(toHex(compositeFill('light', 'row-selected', parseCssColor(resolveWithTokens('--color-bg-raised', 'light'))!)!)).toBe('#cae0e1')
    expect(toHex(compositeFill('light', 'row-selected', parseCssColor(resolveWithTokens('--color-bg-overlay', 'light'))!)!)).toBe('#cae1e2')
    // dark: the neutral blend, 58, 66, 66, over ANY surface (opaque, it ignores it; the browser's oklab paint is 53, 62, 62)
    expect(toHex(compositeFill('dark', 'row-selected', parseCssColor(resolveWithTokens('--color-bg-raised', 'dark'))!)!)).toBe('#3a4242')
    expect(toHex(compositeFill('dark', 'row-selected', parseCssColor(resolveWithTokens('--color-bg-overlay', 'dark'))!)!)).toBe('#3a4242')
    // the mend is the CHAIN\'s, not the slot\'s: a sibling of the same record (tokens.css: "dark overrides live in brand.css") reads brand\'s dark block too
    expect(resolveWithTokens('--tor-rail-border', 'dark')).toBe(resolveWithTokens('--color-border-strong', 'dark'))
  })

  it('C4 (the walk\'s base-row lines): the two dark ones print the neutral blend #3a4242 — never the teal wash the unmended resolver measured (#163234 over the rail, #1b393a over the base menu) — at 5.64:1; the two light ones the wash over each surface at 5.99:1 and 6.02:1', () => {
    const r = classFillWordReport()
    const baseRow = (theme: Theme): string[] => r.measured.filter((l) => l.startsWith(`${theme}:`) && l.includes('base-row labels'))
    // a site dropped from the list reds here, by a count of its own
    expect(baseRow('dark')).toHaveLength(2)
    expect(baseRow('light')).toHaveLength(2)
    const [darkRail, darkMenu] = baseRow('dark') as [string, string]
    expect(darkRail).toContain('on the row-selected fill over --color-bg-raised (#3a4242)')
    expect(darkMenu).toContain('on the row-selected fill over --color-bg-overlay (#3a4242)')
    for (const l of [darkRail, darkMenu]) expect(l, l).toContain(': 5.64:1 (--color-text-secondary (#b8c2c1)')
    const [lightRail, lightMenu] = baseRow('light') as [string, string]
    expect(lightRail).toContain('on the row-selected fill over --color-bg-raised (#cae0e1)')
    expect(lightRail).toContain(': 5.99:1 (--color-text-secondary (#46514f)')
    expect(lightMenu).toContain('on the row-selected fill over --color-bg-overlay (#cae1e2)')
    expect(lightMenu).toContain(': 6.02:1 (--color-text-secondary (#46514f)')
  })

  it('C4 (fail-closed, the selected tint): a drifted literal of EITHER shape fails the parse — the dark mix\'s percentage that is not a number (a word, a LONE DOT on either percentage, a dot and a letter, an empty value), a sum off 100, a colour written as a literal, a token resolving to no measurable colour; a percentage OUT OF RANGE (round 2\'s item 1), a value carrying a second LAYER (item 2), a NO-BREAK SPACE (item 3); the light wash\'s drifted strings, the same families — so the pair skips, is counted, and the walk reds; a token that resolves nowhere skips it too', () => {
    // the review's r2 and r3 (fix-compare-base-row-tint-contrast's code review, item 1): a LONE DOT on the
    // dark mix's first, then its second, percentage — parseFloat made it NaN, the sum check let NaN through
    const DOT_ALONE_FIRST = 'color-mix(in oklab, var(--color-bg-raised) .%, var(--color-text-primary) 15%)'
    const DOT_ALONE_SECOND = 'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) .%)'
    const DARK_DRIFTS = [
      'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) fifteen%)',
      DOT_ALONE_FIRST,
      DOT_ALONE_SECOND,
      // the rest of the family: a dot and a letter, an empty value, a prefix read's number the browser drops
      'color-mix(in oklab, var(--color-bg-raised) .x%, var(--color-text-primary) 15%)',
      'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) %)',
      'color-mix(in oklab, var(--color-bg-raised) 85.%, var(--color-text-primary) 15%)',
      // round 2, the two-token twins: a layer beneath the mix, a no-break space before its
      // first percentage; and a SIGNED share — this entry pins the SIGN (the grammar is
      // unsigned): an unsigned share summing to 100 is at most 100, so the RANGE owes the
      // two-token literal no entry
      'linear-gradient(var(--color-text-primary), var(--color-text-primary)), color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) 15%)',
      'color-mix(in oklab, var(--color-bg-raised)\u00a085%, var(--color-text-primary) 15%)',
      'color-mix(in oklab, var(--color-bg-raised) 120%, var(--color-text-primary) -20%)',
      'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) 10%)',
      'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) 15%, transparent)',
      'color-mix(in oklab, #1b2424 85%, var(--color-text-primary) 15%)',
      'color-mix(in srgb, var(--color-bg-raised) 85%, var(--color-text-primary) 15%)',
      'color-mix(in oklab, var(--color-bg-raised) 85%)',
      '#3a4242',
    ]
    for (const raw of DARK_DRIFTS) expect(mixTwoLiteral(raw), raw).toBeNull()
    const site = CLASS_FILL_QUIET_WORDS.find((x) => x.fill === 'row-selected')!
    const drift =
      (theme: Theme, raw: string) =>
      (name: string, t: Theme): string =>
        name === '--tor-row-selected' && t === theme ? raw : resolveWithTokens(name, t)
    // the parse itself refused; the measurer skips the pair instead of passing it
    for (const raw of [...DARK_DRIFTS, 'color-mix(in oklab, var(--color-control-bg-hover) 85%, var(--color-text-primary) 15%)']) {
      const p = measureLiveWord(site, 'dark', drift('dark', raw))
      expect(p.ratio, `${raw}: ${p.note}`).toBeNull()
      expect(p.note, raw).toContain('does not composite')
    }
    // the light wash beside it: the landed pin's ten%, and the review's r1 (a LONE DOT) with its family
    const LIGHT_DRIFTS = [
      'color-mix(in oklab, var(--tor-teal-600) ten%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) .%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) .x%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) %, transparent)',
      // round 2: the range (120, a hair over 100, the green band's two ends), a layer beneath
      // the wash, a no-break space before the number
      'color-mix(in oklab, var(--tor-teal-600) 120%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 100.0001%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 195%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600) 250%, transparent)',
      'linear-gradient(var(--color-text-primary), var(--color-text-primary)), color-mix(in oklab, var(--tor-teal-600) 20%, transparent)',
      'color-mix(in oklab, var(--tor-teal-600)\u00a020%, transparent)',
    ]
    for (const raw of LIGHT_DRIFTS) {
      const light = measureLiveWord(site, 'light', drift('light', raw))
      expect(light.ratio, `${raw}: ${light.note}`).toBeNull()
      expect(light.note, raw).toContain('does not composite')
    }
    const nowhere = measureLiveWord(site, 'dark', drift('dark', 'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-bg-nowhere) 15%)'))
    expect(nowhere.ratio, nowhere.note).toBeNull()
    expect(nowhere.note).toContain('unresolved')
    // THE WALK: on the word, on each lone dot (r1, r2, r3 of the review) — the drifted theme's base-row pairs sit
    // in `skipped`, counted, named "does not composite", and are never measured: no NaN line, none under AA
    const skippedPairs = (r: LiveWordReport, theme: Theme, raw: string): void => {
      const own = r.skipped.filter((l) => l.startsWith(`${theme}:`))
      expect(own.map((l) => l.split(':')[0]), raw).toEqual([theme, theme])
      for (const l of own) {
        expect(l, raw).toContain('base-row labels')
        expect(l, raw).toContain('does not composite')
      }
      expect(r.measured.filter((l) => l.startsWith(`${theme}:`) && l.includes('base-row labels')), `${raw}: the drifted pairs are not measured`).toEqual([])
      expect(r.measured.filter((l) => l.includes('NaN')), `${raw}: a NaN share is never measured`).toEqual([])
      expect(r.below, raw).toEqual([])
    }
    for (const raw of [DARK_DRIFTS[0]!, DOT_ALONE_FIRST, DOT_ALONE_SECOND]) {
      const r = classFillWordReport(drift('dark', raw))
      skippedPairs(r, 'dark', raw)
      // and every other pair is measured — the stylesheet's own light wash among them
      expect(r.measured, raw).toHaveLength(CLASS_FILL_QUIET_WORDS.length * 2 - 2)
    }
    for (const raw of LIGHT_DRIFTS) skippedPairs(classFillWordReport(drift('light', raw)), 'light', raw)
  })
})

// ── THE ENTITY ID'S PREFIX ON THE FILLS THAT REACH IT ─────────────────────
// (fix-entity-id-prefix-on-fill: the design-system requirement "An entity
// id's prefix steps on every fill that reaches it")
//
// THE BLIND SET'S FIRST TRUE FINDING. L21's scanner is per file: a child
// component's own muted word under a parent's fill is invisible to it
// (fix-l21-scanner-class-fills design 9) — the muted rule lives in
// ui/TorEntityId.vue, the fills in three hosts' files. On the tip the prefix
// read muted on five fills in three hosts and in the primitive itself, two of
// them under AA: the Defects picker's cursor row 3.67:1 dark, the match row (a
// fill AT REST: text LIVING on a fill) 4.42:1 light at rest and 4.09:1 under
// the pointer. The standing journey that scans this very panel REPORTS
// color-contrast without gating it (listbox-hosts-kind.e2e.ts).
//
// THE SHAPE: the id's ROOT (`.tor-eid`) carries the prefix's ink — muted at
// rest, the prefix span declaring no colour of its own — and each host's fill
// steps the id THROUGH ITS ROOT, in the fill's own file, the G5 step-up's
// shape (`.the-fill .tor-eid`: two class-only compounds; no `:deep()`, and
// the primitive names no host's class — DESIGN.md §2.1, one direction of
// dependency). The primitive's own two fills (the interactive chip's :hover
// and :active) pair their ink in the same rule and KEEP THE CHIP'S GROUND
// (R5): the tint a background-image layer over the rest rule's
// --color-bg-primary, so the pair is the same on every surface, the History
// list's banded base row included (the translucent fill over that band read
// 3.86:1 dark hovered and 3.46:1 pressed).
//
// A SIBLING LIST through the same measurer (the live-word and class-fill laws
// keep their own counts): nine sites, eighteen measured pairs. The step-up
// rule in the FILL'S OWN FILE is the winner, its ink measured on the fill
// composited over the surface the row paints on, per theme. `rule` is the id's
// root IN ITS HOST (the class the mount carries): it declares no colour at
// rest (the root's tier is the primitive's alone), so a site whose step-up is
// gone from its file has NO ink licensed on its fill — the pair is skipped,
// counted, and the walk reds: never the root's muted ink measured as a pass
// (at four of the sites the muted tier sits over AA by a hair).
const EID_PRIMITIVE = 'src/components/ui/TorEntityId.vue'
const EID_LINKS = 'src/components/defects/ResultDefectLinks.vue'
const EID_TAB = 'src/components/report/ResultDefectsTab.vue'
/** the Defects tab's one step-up rule, its three parts in the rule's order */
const EID_TAB_STEP = ['.rdt-row:hover .tor-eid', '.rdt-row:focus-visible .tor-eid', '.rdt-row.sel .tor-eid'] as const
const EID_MATCH_ROW = { file: EID_LINKS, rule: '.rdl-id', surfaceRule: '.rdl' } as const
const EID_TAB_ROW = { file: EID_TAB, rule: '.rdt-idc', surfaceRule: '.rp-right', surfaceIn: 'src/views/TestRunReportView.vue' } as const
const EID_CHIP = { file: EID_PRIMITIVE, rule: '.tor-eid-chip.tor-eid-btn', surfaceRule: '.tor-eid-chip.tor-eid-btn' } as const

/** an entity-id prefix site: a stepped-word site whose winner is always named */
type EidPrefixSite = LiveWordSite & { winners: readonly string[] }

const ENTITY_ID_PREFIX_SITES: readonly EidPrefixSite[] = [
  // E1: the Defects picker's cursor row — the keyboard's cursor and the
  // pointer's are ONE state (`.active`; `aria-selected` names that same row):
  // the one pair under AA at the tip, 3.67:1 dark under the muted tier
  {
    word: 'the Defects picker\'s id prefix on the cursor\'s row',
    file: EID_LINKS,
    rule: '.rdl-cand-id',
    winners: ['.rdl-cand.active .tor-eid'],
    surfaceRule: '.tor-pop',
    surfaceIn: 'src/components/ui/TorPopover.vue',
    fill: 'control-hover',
  },
  // E2: the match row, a fill AT REST (the `control` kind)
  { word: 'the match row\'s id prefix at rest', ...EID_MATCH_ROW, winners: ['.rdl-primary .tor-eid'], fill: 'control' },
  // E3: the same row under the pointer — the same at-rest step-up covers its
  // :hover by specificity
  { word: 'the match row\'s id prefix under the pointer', ...EID_MATCH_ROW, winners: ['.rdl-primary .tor-eid'], fill: 'control-hover' },
  // E4, E5: the Defects tab's row, hovered, then keyboard-focused (the one
  // rule's hover part and focus twin)
  { word: 'the Defects tab\'s id prefix on the hovered row', ...EID_TAB_ROW, winners: [EID_TAB_STEP[0]], fill: 'control-hover' },
  { word: 'the Defects tab\'s id prefix on the keyboard-focused row', ...EID_TAB_ROW, winners: [EID_TAB_STEP[1]], fill: 'control-hover' },
  // E6: the selected (expanded) row, on the accent fill
  { word: 'the Defects tab\'s id prefix on the selected row', ...EID_TAB_ROW, winners: [EID_TAB_STEP[2]], fill: 'accent-subtle' },
  // E7: the detection policy row under the pointer (a hover-only fill)
  {
    word: 'the detection policy row\'s id prefix under the pointer',
    file: 'src/components/settings/DetectionPolicyActiveTypes.vue',
    rule: '.dp-id',
    winners: ['.dp-row:hover .tor-eid'],
    surfaceRule: '.card',
    surfaceIn: 'src/components/settings/DetectionPolicyForm.vue',
    fill: 'accent-subtle',
  },
  // E8, E9: the primitive's own interactive chip, under the pointer, then
  // pressed — over the chip's OWN ground (the rest rule's surface, in the
  // primitive's file: the pair the chip shows on EVERY surface)
  { word: 'the interactive chip\'s id prefix under the pointer', ...EID_CHIP, winners: ['.tor-eid-chip.tor-eid-btn:hover'], fill: 'control-hover' },
  { word: 'the interactive chip\'s id prefix pressed', ...EID_CHIP, winners: ['.tor-eid-chip.tor-eid-btn:active'], fill: 'pressed' },
]

/** the site of number n (E1 … E9, the design's table) */
const eidSite = (n: number): EidPrefixSite => ENTITY_ID_PREFIX_SITES[n - 1]!

/** a template's text: from its first `<template` to its last `</template>`
 *  ('' for a file without one — a script never reads as a mount) */
function templateOf(text: string): string {
  const a = text.indexOf('<template')
  const b = text.lastIndexOf('</template>')
  return a === -1 || b === -1 ? '' : text.slice(a, b)
}

/** every .vue file under web/src, web-relative: its path and text */
function vueSources(): { rel: string; text: string }[] {
  const root = join(webDir, 'src')
  return readdirSync(root, { recursive: true, encoding: 'utf8' })
    .filter((rel) => rel.endsWith('.vue'))
    .sort()
    .map((rel) => ({ rel: `src/${rel}`, text: readFileSync(join(root, rel), 'utf8') }))
}

describe('the entity id\'s prefix on the fills that reach it (fix-entity-id-prefix-on-fill): each stepped prefix measures at least 4.5:1 on its fill in both themes, and the source law holds', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const [n, site] of ENTITY_ID_PREFIX_SITES.entries()) {
      it(`C1: ${theme}: E${n + 1} ${site.word} on its fill over ${site.surfaceRule}'s surface >= 4.5:1 (measured on the rules' own tokens)`, () => {
        const p = measureLiveWord(site, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('C1 (the walk): every pair is MEASURED, none skipped, none under 4.5:1 (the count: nine sites by two themes, eighteen)', () => {
    expect(ENTITY_ID_PREFIX_SITES).toHaveLength(9)
    const r = classFillWordReport(resolveWithTokens, ENTITY_ID_PREFIX_SITES)
    // the report names every pair with its measured ratio, the failing
    // ones first, then the pairs the walk could not measure
    expect(
      r.below,
      [...r.below, ...r.skipped, ...r.measured.filter((l) => !r.below.includes(l))].join('\n'),
    ).toEqual([])
    // THE COUNT ASSERTIONS: nothing skipped (a step-up gone from its file
    // leaves its site no ink), eighteen pairs measured
    expect(r.skipped, r.skipped.join('\n')).toEqual([])
    expect(r.measured).toHaveLength(ENTITY_ID_PREFIX_SITES.length * 2)
  })

  it('C2 (the numbers): E1 dark about 4.56 and light about 6.37 (the muted tier read 3.67 dark); E2 light about 5.94 (it read 4.42); E8 light about 6.07 and dark about 5.62; E9 light about 5.70 and dark about 4.86 (the muted tier read 4.24 and 3.92 over that ground)', () => {
    const near = (n: number, theme: Theme, ratio: number) => {
      const p = measureLiveWord(eidSite(n), theme)
      expect(p.ratio, p.note).not.toBeNull()
      expect(p.ratio!, `${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeCloseTo(ratio, 1)
    }
    near(1, 'dark', 4.56)
    near(1, 'light', 6.37)
    near(2, 'light', 5.94)
    near(8, 'light', 6.07)
    near(8, 'dark', 5.62)
    near(9, 'light', 5.70)
    near(9, 'dark', 4.86)
  })

  it('C3 (source law): each step-up names --color-text-secondary and never a literal; the id\'s root in each host (the class its mount carries) declares no colour — the root\'s tier is the primitive\'s alone', () => {
    for (const site of ENTITY_ID_PREFIX_SITES) {
      const css = styleOf(site.file)
      for (const sel of site.winners) {
        expect(ruleDecl(css, sel, 'color'), `${site.file}: ${sel} names the secondary token`).toBe('var(--color-text-secondary)')
      }
      expect(ruleDecl(css, site.rule, 'color'), `${site.file}: ${site.rule} (the id's root) declares no colour`).toBeNull()
    }
  })

  it('C3 (the primitive\'s own law): the ROOT carries the prefix\'s ink — .tor-eid muted, .tor-eid-pfx NO colour, the tail primary, the passthrough muted; the chip\'s two state rules pair the secondary ink and KEEP THE GROUND (no background shorthand, the tint a background-image layer naming its fill token)', () => {
    const css = styleOf(EID_PRIMITIVE)
    expect(ruleDecl(css, '.tor-eid', 'color'), '.tor-eid (the root) reads the muted token').toBe('var(--color-text-muted)')
    expect(ruleDecl(css, '.tor-eid-pfx', 'color'), '.tor-eid-pfx declares no colour: the prefix inherits the root\'s ink').toBeNull()
    expect(ruleDecl(css, '.tor-eid-tail', 'color')).toBe('var(--color-text-primary)')
    expect(ruleDecl(css, '.tor-eid-plain', 'color')).toBe('var(--color-text-muted)')
    // THE GROUND (R5): the rest rule paints it; a state rule never repaints it
    expect(ruleDecl(css, '.tor-eid-chip.tor-eid-btn', 'background'), 'the rest rule lays the chip\'s own ground').toBe('var(--color-bg-primary)')
    for (const [state, fill] of [
      [':hover', '--color-control-bg-hover'],
      [':active', '--color-control-bg-active'],
    ] as const) {
      const sel = `.tor-eid-chip.tor-eid-btn${state}`
      expect(ruleDecl(css, sel, 'color'), `${sel} names the secondary token`).toBe('var(--color-text-secondary)')
      expect(ruleDecl(css, sel, 'background'), `${sel}: no background shorthand (it would repaint the ground)`).toBeNull()
      expect(ruleDecl(css, sel, 'background-color'), `${sel}: no background-color (the same repaint, in longhand)`).toBeNull()
      expect(ruleDecl(css, sel, 'background-image'), `${sel} lays its tint as a background-image layer over the ground`).toBe(
        `linear-gradient(var(${fill}), var(${fill}))`,
      )
    }
  })

  /** the scanner's fill family (designLaw/scan.ts, L21's FILL_BG — mirrored
   *  here, never imported: that directory is another zone's): a rule painting
   *  one of these slots is a fill rule */
  const FILL_BG = /background(?:-color)?\s*:\s*[^;]*var\(--color-(?:control-bg[a-z-]*|accent-bg-subtle|nav-item-bg-active[a-z-]*|status-[a-z]+-bg-subtle)\s*\)/
  /** a comma part that paints AT REST (carrying neither :hover nor :focus-visible) */
  const atRestPart = (part: string): boolean => !/:(?:hover|focus-visible)\b/.test(part)

  it('C3 (the shape): every comma part of each host step-up is exactly two compounds — the fill rule\'s whole comma part (its :hover or :focus-visible included), then .tor-eid — and that fill rule stands in the SAME file, painting the scanner\'s fill family, BEFORE the step-up; every hover and keyboard-focus part before every at-rest part', () => {
    const offenders: string[] = []
    for (const site of ENTITY_ID_PREFIX_SITES) {
      if (site.file === EID_PRIMITIVE) continue // the chip's own state rules are no host step-up
      const rules = ruleTexts(styleOf(site.file))
      for (const sel of site.winners) {
        const holds = rules.map((r, i) => ({ r, i })).filter(({ r }) => ruleHolds(r, sel))
        if (holds.length !== 1) {
          offenders.push(`${site.file}: ${sel} stands in ${holds.length} rules of its file (exactly one step-up rule)`)
          continue
        }
        const at = holds[0]!.i
        const parts = selectorList(holds[0]!.r.selector)
        // the order law (one rule may carry an at-rest part per fill): every
        // hover and keyboard-focus part BEFORE every at-rest part
        const firstRest = parts.findIndex(atRestPart)
        if (firstRest !== -1 && parts.slice(firstRest + 1).some((p) => !atRestPart(p))) {
          offenders.push(`${site.file}: ${sel}: a hover or keyboard-focus part follows the at-rest part (${parts.join(', ')})`)
        }
        for (const part of parts) {
          const compounds = part.split(/\s+/)
          if (compounds.length !== 2 || compounds[1] !== '.tor-eid') {
            offenders.push(`${site.file}: "${part}" is not exactly two compounds, the fill's then .tor-eid`)
            continue
          }
          const head = compounds[0]!
          const fill = rules.findIndex((r, i) => i < at && selectorList(r.selector).includes(head) && FILL_BG.test(r.body))
          if (fill === -1) offenders.push(`${site.file}: "${head}" is no comma part of a fill rule of the same file declared before the step-up`)
        }
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('C3 (the tier law): the primitive\'s style names no class but its own — every class its selectors name is one its own template writes (its static class tokens and :class keys), beside its copy mark\'s two state classes', () => {
    const template = templateOf(readFileSync(join(webDir, EID_PRIMITIVE), 'utf8'))
    const own = new Set<string>()
    for (const m of template.matchAll(/\sclass\s*=\s*"([^"]*)"/g)) for (const tok of m[1]!.split(/\s+/)) if (tok) own.add(tok)
    for (const m of template.matchAll(/\s:class\s*=\s*"([^"]*)"/g)) for (const tok of m[1]!.matchAll(/'([A-Za-z_][\w-]*)'/g)) own.add(tok[1]!)
    // the copy mark's `` `is-${copied}` `` binding (the script's `copied`:
    // 'idle' | 'done' | 'fail'): the two states a hovered or finished chip wears
    own.add('is-done')
    own.add('is-fail')
    expect(own.has('tor-eid') && own.has('tor-eid-chip'), 'the primitive\'s own classes are read off its template').toBe(true)
    const named = new Set([...styleOf(EID_PRIMITIVE).matchAll(/\.([A-Za-z_][\w-]*)/g)].map((m) => m[1]!))
    const foreign = [...named].filter((c) => !own.has(c))
    expect(foreign, `the primitive's style names a class its own template never writes: ${foreign.join(', ')}`).toEqual([])
  })

  /** the static `class` tokens of every <TorEntityId …> mount in a template:
   *  each tag read whole to its own `>`, quote-aware (a `>` inside an
   *  attribute's value closes nothing); a :class binding states no static
   *  class and reads none */
  function entityIdMountClasses(template: string): string[] {
    const out: string[] = []
    for (const m of template.matchAll(/<TorEntityId\b/g)) {
      let quote: string | null = null
      let i = m.index! + m[0].length
      for (; i < template.length; i++) {
        const ch = template[i]!
        if (quote) {
          if (ch === quote) quote = null
        } else if (ch === '"' || ch === "'") quote = ch
        else if (ch === '>') break
      }
      const cls = /\sclass\s*=\s*(?:"([^"]*)"|'([^']*)')/.exec(template.slice(m.index!, i + 1))
      if (cls) out.push(...(cls[1] ?? cls[2] ?? '').split(/\s+/).filter(Boolean))
    }
    return out
  }

  it('C5 (the root-colour law): outside the primitive\'s own file, no style rule under web/src whose every comma part is ONE class-only compound — a class a <TorEntityId> mount of that file carries — declares a color (a host colour on the root ties the primitive\'s rule and wins by injection order)', () => {
    const offenders: string[] = []
    const mounted = new Set<string>()
    let files = 0
    for (const { rel, text } of vueSources()) {
      const template = templateOf(text)
      if (!/<TorEntityId\b/.test(template)) continue
      files++
      const classes = new Set(entityIdMountClasses(template))
      for (const c of classes) mounted.add(c)
      if (rel === EID_PRIMITIVE) continue // the primitive's own rules are its
      for (const rule of ruleTexts(styleOf(rel))) {
        const parts = selectorList(rule.selector)
        if (!parts.length) continue
        if (!parts.every((p) => /^\.([A-Za-z_][\w-]*)$/.test(p) && classes.has(p.slice(1)))) continue
        if (!/(?:^|[;\n])\s*color\s*:\s*[^;\n]+/.test(rule.body)) continue
        offenders.push(`${rel}: ${rule.selector.trim()} declares a colour on an id's root`)
      }
    }
    // the corpus is alive: the mounts are read (fifteen product files and the
    // styleguide's; many carry no class), the classes whose dead colours
    // dropped among the classed ones
    expect(files).toBeGreaterThanOrEqual(20)
    expect([...mounted]).toEqual(expect.arrayContaining(['rdl-cand-id', 'rdt-idc', 'dp-id', 'rdl-id']))
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('C4 (the compositors): the control fill at rest is text-primary\'s wash at 8.3 percent light and 14 dark — the I1 blend itself, on all four surfaces; the pressed fill is the package\'s eight-digit hex, #0b305629 light and #bfd6fd42 dark, a colour at its own alpha over the surface', () => {
    expect(mixLiteral(resolveWithTokens('--color-control-bg', 'light'))).toEqual({ hue: '--color-text-primary', pct: 0.083 })
    expect(mixLiteral(resolveWithTokens('--color-control-bg', 'dark'))).toEqual({ hue: '--color-text-primary', pct: 0.14 })
    expect(resolveWithTokens('--color-control-bg-active', 'light')).toBe('#0b305629')
    expect(resolveWithTokens('--color-control-bg-active', 'dark')).toBe('#bfd6fd42')
    expect(alphaHexLiteral('#0b305629')).toEqual([0x0b, 0x30, 0x56, 0x29 / 255])
    // THE CONTROL COMPOSITOR IS THE I1 BLEND'S: on every surface of the ramp
    // the `control` kind composites what compositeControl does
    for (const theme of ['light', 'dark'] as const) {
      for (const slot of ['--color-bg-canvas', '--color-bg-primary', '--color-bg-raised', '--color-bg-overlay'] as const) {
        const base = parseCssColor(resolveWithTokens(slot, theme))!
        expect(compositeFill(theme, 'control', base), `${theme}: control over ${slot}`).toEqual(compositeControl(theme, base))
      }
    }
    expect(toHex(compositeFill('light', 'control', parseCssColor(resolveWithTokens('--color-bg-canvas', 'light'))!)!)).toBe('#d6dcdd')
    expect(toHex(compositeFill('dark', 'control', parseCssColor(resolveWithTokens('--color-bg-raised', 'dark'))!)!)).toBe('#384040')
    // the pressed fill over the chip's own ground: its alpha is never dropped
    const ground = parseCssColor(resolveWithTokens('--color-bg-primary', 'light'))!
    const pressed = compositeFill('light', 'pressed', ground)!
    expect(pressed[3]).toBe(1)
    expect(pressed).not.toEqual(ground)
    expect(pressed).toEqual(composite([0x0b, 0x30, 0x56, 0x29 / 255], ground))
  })

  it('C4 (fail-closed): a drifted literal of either new slot fails the parse — the pair skips, is counted, and the walk reds; the eight-digit-hex reader refuses every other spelling', () => {
    for (const raw of [
      '#0b3056',
      '#0b305629ff',
      '#0b3056290',
      'rgb(11 48 86 / 16%)',
      'oklab(0.4 0.05 250 / 0.16)',
      'color-mix(in oklab, var(--palette-gray-neutral-alpha-day-250) 100%, transparent)',
      'var(--palette-gray-neutral-alpha-day-250)',
    ]) {
      expect(alphaHexLiteral(raw), raw).toBeNull()
    }
    const drift =
      (slot: string, raw: string) =>
      (name: string, theme: Theme): string =>
        name === slot ? raw : resolveWithTokens(name, theme)
    // the control slot's literal drifted: E2, the one `control` site, skips in both themes
    const controlDrift = drift('--color-control-bg', 'oklch(0.5 0.1 200 / 8.3%)')
    for (const theme of ['light', 'dark'] as const) {
      const p = measureLiveWord(eidSite(2), theme, controlDrift)
      expect(p.ratio, `${theme}: ${p.note}`).toBeNull()
      expect(p.note, `${theme}: ${p.note}`).toContain('does not composite')
    }
    const control = classFillWordReport(controlDrift, ENTITY_ID_PREFIX_SITES)
    expect(control.skipped.map((l) => l.split(':')[0])).toEqual(['light', 'dark'])
    for (const l of control.skipped) expect(l, l).toContain('the match row\'s id prefix at rest')
    expect(control.below).toEqual([])
    expect(control.measured).toHaveLength(ENTITY_ID_PREFIX_SITES.length * 2 - 2)
    // the pressed slot's literal drifted to no ruled shape: E9, the one
    // `pressed` site, skips in both themes (a drift to a RULED shape — the
    // text-primary wash — still measures, by the literal's own shape: the
    // C4 literal pin and the C2 number are what red there)
    const pressedDrift = drift('--color-control-bg-active', 'oklab(0.4 0.05 250 / 0.16)')
    for (const theme of ['light', 'dark'] as const) {
      const p = measureLiveWord(eidSite(9), theme, pressedDrift)
      expect(p.ratio, `${theme}: ${p.note}`).toBeNull()
      expect(p.note, `${theme}: ${p.note}`).toContain('does not composite')
    }
    const pressed = classFillWordReport(pressedDrift, ENTITY_ID_PREFIX_SITES)
    expect(pressed.skipped.map((l) => l.split(':')[0])).toEqual(['light', 'dark'])
    for (const l of pressed.skipped) expect(l, l).toContain('the interactive chip\'s id prefix pressed')
    expect(pressed.below).toEqual([])
    expect(pressed.measured).toHaveLength(ENTITY_ID_PREFIX_SITES.length * 2 - 2)
  })
})

// ── THE THIRD CONTRAST BATCH (fix-contrast-sites-3): SITES ON FILL STACKS ──
//
// Words and controls that read under AA on stacked washes, and one muted word
// under an at-rest fill of the law's family. A SIBLING list through the same
// measurer (the live-word, class-fill and entity-id laws keep their own
// counts). THE STACK: a site's `fills`, outermost first (the ancestor's fill,
// then each descendant's own), each composited over the last, the first over
// the surface token the site stands on — a state rule's `background` REPLACES
// the rest ground (the drag wash replaces the editor's), so a stack's base is
// the HOST's surface, never the filled element's own.
//
// THE REACHING RULE: `winner` is the step-up that reaches the word on its fill
// (C3 reads its token); `fallbacks` are the rules that would reach the word
// instead, most specific first, when the step-up is gone — the cascade's own
// order, which the "Set as base" verb makes matter: its at-rest step outranks
// the verb's own `:hover`, so with the hover twin dropped the AT-REST rule
// reaches the verb's own box and reads the secondary ink on the hover wash
// (5.51:1 light and 4.10:1 dark: under AA in dark — the one-rule trap).
//
// THE LAWS: C1 every pair measured, none skipped, none under 4.5:1 (twelve
// sites by two themes: twenty-four); C2 the ruled numbers; C3 each winner
// names its token, each plain rule keeps its own, and each step-up's head
// compound is a comma part of a fill rule of the same file declared before it
// (S3's second compound is the verb's own state, the one such twin); C4 each
// composite pinned by its hex, the fourth fill shape (the hex-hued wash) and
// the fail-closed skips.

interface StackedWordSite {
  /** the design's id (T1 … S3): the record's and the mutants' name */
  id: string
  word: string
  file: string
  /** the step-up rule's selector: the one that reaches the word on its fill */
  winner: string
  /** the ink token the winner names */
  token: string
  /** the rule the step-up governs at rest — `[selector, token]`; null where
   *  it declares no colour of its own (the host's class on a base family) */
  rest: readonly [string, string | null]
  /** the rules that reach the word instead when the step-up is gone, most
   *  specific first (the cascade's order); the last is the plain rule */
  fallbacks: readonly string[]
  surfaceRule: string
  surfaceIn?: string
  surfaceProp?: string
  fills: readonly FillKind[]
}

const PVT = 'src/components/report/compare/ParamVariantTable.vue'
const MARKDOWN_EDITOR = 'src/components/markdown/TorMarkdownEditor.vue'
const PRIMARY = '--color-text-primary'
const SECONDARY = '--color-text-secondary'
/** the pill's stack: the drag wash, the segment control's, the pill's band */
const PILL_STACK = ['accent-subtle', 'control', 'nav-active'] as const
/** the two surfaces the editor stands on in the drag state (the drag wash
 *  REPLACES `.tme`'s rest ground, so a stack's base is the HOST's surface):
 *  the comments composer's canvas (`body`'s rule in base.css) and the
 *  description card's section card (TorSection.vue; bg-primary) */
const CANVAS = { surfaceRule: 'body', surfaceIn: 'src/styles/base.css' } as const
const CARD = { surfaceRule: '.tor-section-card', surfaceIn: 'src/components/ui/TorSection.vue' } as const
/** refine-control-look: the live-control rule of brand.css (R2) and the
 *  ground it gives a `.tor-btn` through the control fill's name */
const LIVE_CONTROL = ":is(button, input, select, textarea, .tor-btn, a.ghost, .n-base-selection, .n-input, .torf-text, .rs-search, .rxf-hl, label.mode):not(:disabled, [aria-disabled='true'], .n-base-selection--disabled, .n-input--disabled)"
const LIVE_GROUND = { surfaceRule: LIVE_CONTROL, surfaceIn: 'src/styles/brand.css', surfaceProp: '--color-control-bg' } as const

const SITES_3: readonly StackedWordSite[] = [
  // S1, S2: the target row's "Set as base" verb — the accent fill over the
  // rail's raised surface and over the base menu's overlay (the muted-on-fill
  // law's at-rest case, which the scanner misses through the verb's own
  // `background: none`)
  {
    id: 'S1', word: 'the target row\'s "Set as base" verb over the matrix rail', file: PVT,
    winner: '.pvt-row.target .pvt-setbase', token: SECONDARY,
    rest: ['.pvt-setbase', '--color-text-muted'], fallbacks: ['.pvt-setbase'],
    ...CLASS_FILL_RAIL, fills: ['accent-subtle'],
  },
  {
    id: 'S2', word: 'the target row\'s "Set as base" verb over the base menu\'s overlay', file: PVT,
    winner: '.pvt-row.target .pvt-setbase', token: SECONDARY,
    rest: ['.pvt-setbase', '--color-text-muted'], fallbacks: ['.pvt-setbase'],
    ...CLASS_FILL_POPOVER, fills: ['accent-subtle'],
  },
  // S3: the verb's own box hovered, in the rail — the accent fill, then the
  // verb's own hover wash. With the hover twin dropped, the AT-REST step
  // (more specific than the verb's own hover) reaches the box first: the trap
  {
    id: 'S3', word: 'the verb\'s own box hovered on the target row (the matrix rail)', file: PVT,
    winner: '.pvt-row.target .pvt-setbase:hover', token: PRIMARY,
    rest: ['.pvt-setbase', '--color-text-muted'], fallbacks: ['.pvt-row.target .pvt-setbase', '.pvt-setbase:hover'],
    ...CLASS_FILL_RAIL, fills: ['accent-subtle', 'control-hover'],
  },
  // T1, T2: the interactive chip's tail on the chip's own two fills, over the
  // chip's rest rule's ground (the pair the chip shows on every surface). The
  // step-up outranks the hover affordance, whose link colour read 4.56:1
  // light and 4.81:1 dark under the pointer and 4.29:1 and 4.15:1 pressed
  // (under AA pressed); with the step-up gone the affordance rule reaches
  // the tail again (C1 alone would pass it: the link colour reads 4.56:1
  // light, over AA by a hair; the pinned number and the source law are the
  // gate)
  {
    id: 'T1', word: "the interactive chip's tail under the pointer", file: EID_PRIMITIVE,
    winner: '.tor-eid-chip.tor-eid-btn:hover .tor-eid-tail', token: PRIMARY,
    rest: ['.tor-eid-tail', PRIMARY], fallbacks: ['.tor-eid-btn:hover .tor-eid-tail'],
    surfaceRule: '.tor-eid-chip.tor-eid-btn', fills: ['control-hover'],
  },
  {
    id: 'T2', word: "the interactive chip's tail pressed", file: EID_PRIMITIVE,
    winner: '.tor-eid-chip.tor-eid-btn:active .tor-eid-tail', token: PRIMARY,
    rest: ['.tor-eid-tail', PRIMARY], fallbacks: ['.tor-eid-btn:hover .tor-eid-tail'],
    surfaceRule: '.tor-eid-chip.tor-eid-btn', fills: ['pressed'],
  },
  // V1: the Attach verb's label on the picker's cursor row. The verb is a
  // live control and rests on its own opaque ground, the raised surface
  // (refine-control-look R2), so the row's hover wash does not reach its
  // label: no fill stack. The host's class declares no colour of its own (the
  // base family paints the label), so with the step-up gone the pair SKIPS,
  // counted, and the walk reds; so it does with the live rule's binding gone
  {
    id: 'V1', word: "the Attach verb's label on the picker's cursor row", file: EID_LINKS,
    winner: '.rdl-cand.active .rdl-cand-btn', token: PRIMARY,
    rest: ['.rdl-cand-btn', null], fallbacks: ['.rdl-cand-btn'],
    ...LIVE_GROUND, fills: [],
  },
  // P1, P1b: the active mode pill's label on the drag fill — the drag wash,
  // the segment control's, the pill's band — over each mount's OWN surface:
  // the drag wash REPLACES the editor's rest ground (a `background`
  // shorthand, not a layer), so the stack stands on the host's. The comments
  // composer's canvas (body's rule in base.css: the paint axe reads 4.49:1
  // light and 4.47:1 dark) and the description card's section card
  // (bg-primary: 4.90:1 light and 4.18:1 dark). With the step-up dropped the
  // canvas site's light blend reads 4.5047 — five thousandths over the floor
  // where the page paints 4.49: C1 alone is green there, and the pinned
  // number, the source law and the journey's axe cell are the gate
  {
    id: 'P1', word: "the active mode pill's label on the drag fill (the comments composer's canvas)", file: MARKDOWN_EDITOR,
    winner: '.tme.dragging .tme-mode-btn.on', token: PRIMARY,
    rest: ['.tme-mode-btn.on', '--color-nav-item-text-active'], fallbacks: ['.tme-mode-btn.on'],
    ...CANVAS, fills: PILL_STACK,
  },
  {
    id: 'P1b', word: "the active mode pill's label on the drag fill (the description card's card surface)", file: MARKDOWN_EDITOR,
    winner: '.tme.dragging .tme-mode-btn.on', token: PRIMARY,
    rest: ['.tme-mode-btn.on', '--color-nav-item-text-active'], fallbacks: ['.tme-mode-btn.on'],
    ...CARD, fills: PILL_STACK,
  },
  // D1, D2: the target row's differing VALUE — the accent fill, then the diff
  // mark's wash (the hex-hued kind) — over the rail's raised surface and over
  // the base menu's overlay. The mark's ink read 4.40:1 and 4.42:1 in the
  // light theme (dark 6.32:1 and 5.76:1 stood); with the step-up dropped C1
  // reds in light, and C2 and the source law in both themes
  {
    id: 'D1', word: "the target row's differing value over the matrix rail's raised surface", file: PVT,
    winner: '.pvt-row.target .pvt-c-param.differs', token: PRIMARY,
    rest: ['.pvt-c-param.differs', '--tor-diff-text'], fallbacks: ['.pvt-c-param.differs'],
    ...CLASS_FILL_RAIL, fills: ['accent-subtle', 'diff-subtle'],
  },
  {
    id: 'D2', word: "the target row's differing value over the base menu's overlay", file: PVT,
    winner: '.pvt-row.target .pvt-c-param.differs', token: PRIMARY,
    rest: ['.pvt-c-param.differs', '--tor-diff-text'], fallbacks: ['.pvt-c-param.differs'],
    ...CLASS_FILL_POPOVER, fills: ['accent-subtle', 'diff-subtle'],
  },
  // K1, K2: the match row's kind badge — its accent wash over the row's
  // hover wash (K1) and over the row's rest fill (K2) — over the section's
  // canvas. The accent ink read 4.97:1 light under the pointer (the nav
  // active ink is the same teal-700 there: no pixel moves) and 4.27:1 dark;
  // the R0-d step reads 5.04:1 dark. K2's reaching rule is the plain one:
  // its token is the accent ink, at rest
  {
    id: 'K1', word: "the match row's kind badge under the pointer", file: EID_LINKS,
    winner: '.rdl-primary:hover .rdl-kind', token: '--color-nav-item-text-active',
    rest: ['.rdl-kind', '--color-intent-primary-text'], fallbacks: ['.rdl-kind'],
    surfaceRule: '.rdl', fills: ['control-hover', 'accent-subtle'],
  },
  {
    id: 'K2', word: "the match row's kind badge at rest", file: EID_LINKS,
    winner: '.rdl-kind', token: '--color-intent-primary-text',
    rest: ['.rdl-kind', '--color-intent-primary-text'], fallbacks: [],
    surfaceRule: '.rdl', fills: ['control', 'accent-subtle'],
  },
]

/** a stacked site as the measurer reads it: the reaching rule first, then the
 *  cascade's fallbacks, the plain rule last (K2's plain rule IS its winner) */
const stackedSite = (s: StackedWordSite): LiveWordSite => ({
  word: `${s.id} ${s.word}`,
  file: s.file,
  rule: s.fallbacks[s.fallbacks.length - 1] ?? s.winner,
  winners: s.fallbacks.length ? [s.winner, ...s.fallbacks] : undefined,
  surfaceRule: s.surfaceRule,
  surfaceIn: s.surfaceIn,
  surfaceProp: s.surfaceProp,
  fills: s.fills,
})
const SITES_3_MEASURED: readonly LiveWordSite[] = SITES_3.map(stackedSite)
const site3 = (id: string): LiveWordSite => SITES_3_MEASURED[SITES_3.findIndex((s) => s.id === id)]!

/** C2: each site's ruled ratio per theme, `[light, dark]` (the gate's own unrounded blend, printed to the hundredth) */
const NUMBERS_3: Record<string, readonly [number, number]> = {
  T1: [12.31, 8.71],
  T2: [11.56, 7.55],
  V1: [16.38, 13.5],
  P1: [8.91, 6.87],
  P1b: [9.69, 6.42],
  D1: [12.4, 8.24],
  D2: [12.46, 7.51],
  K1: [4.97, 5.04],
  K2: [5.35, 4.9],
  S1: [6.98, 6.96],
  S2: [7.02, 6.29],
  S3: [11.17, 6.36],
}

/** C4: each site's composite per theme, `[light, dark]` (the stack over its surface, `toHex`) */
const STACK_HEX_3: Record<string, readonly [string, string]> = {
  T1: ['#dbdede', '#3b4242'],
  T2: ['#d0d8de', '#404b55'],
  V1: ['#fcfdfd', '#1b2424'],
  P1: ['#a4c3c5', '#2e5848'],
  P1b: ['#aecbcc', '#325c4d'],
  D1: ['#dae0d8', '#374a2c'],
  D2: ['#d9e0d9', '#3c5033'],
  K1: ['#bacacb', '#354e45'],
  K2: ['#c1d1d2', '#2c453c'],
  S1: ['#e3efef', '#1c3830'],
  S2: ['#e2eff0', '#223f37'],
  S3: ['#cad6d6', '#425a53'],
}

/** the walk over this batch's sites x both themes (classFillWordReport's shape) */
const sites3Report = (resolveFn: (name: string, theme: Theme) => string = resolveWithTokens): LiveWordReport =>
  classFillWordReport(resolveFn, SITES_3_MEASURED)

/** a resolver that drifts ONE slot's literal for one theme (every other name resolves as the tree's) */
const driftSlot = (slot: string, raw: string, theme?: Theme) => (name: string, t: Theme): string =>
  name === slot && (theme === undefined || t === theme) ? raw : resolveWithTokens(name, t)

describe('the third contrast batch (fix-contrast-sites-3): each site measures at least 4.5:1 on its fill stack in both themes, and the source, shape and fail-closed laws hold', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const site of SITES_3_MEASURED) {
      it(`C1: ${theme}: ${site.word} on its fill over ${site.surfaceRule}'s surface >= 4.5:1 (measured on the rules' own tokens)`, () => {
        const p = measureLiveWord(site, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('C1 (the walk): every pair is MEASURED, none skipped, none under 4.5:1 (the count: twelve sites by two themes, twenty-four)', () => {
    // the batch's own count (design 7: T1, T2, V1, P1, P1b, D1, D2, K1, K2, S1, S2, S3); every site carries its ruled number and its composite: a site added to the list without them reds here
    expect(SITES_3.map((s) => s.id)).toEqual(['S1', 'S2', 'S3', 'T1', 'T2', 'V1', 'P1', 'P1b', 'D1', 'D2', 'K1', 'K2'])
    expect(Object.keys(NUMBERS_3).sort()).toEqual(SITES_3.map((s) => s.id).sort())
    expect(Object.keys(STACK_HEX_3).sort()).toEqual(SITES_3.map((s) => s.id).sort())
    const r = sites3Report()
    expect(
      r.below,
      [...r.below, ...r.skipped, ...r.measured.filter((l) => !r.below.includes(l))].join('\n'),
    ).toEqual([])
    expect(r.skipped, r.skipped.join('\n')).toEqual([])
    expect(r.measured).toHaveLength(24)
  })

  it(`C2 (the numbers): each site reads its ruled ratio in each theme (the gate's unrounded blend, about the hundredth): ${Object.entries(NUMBERS_3).map(([id, [l, d]]) => `${id} ${l} light and ${d} dark`).join('; ')}`, () => {
    for (const s of SITES_3) {
      for (const [ti, theme] of (['light', 'dark'] as const).entries()) {
        const p = measureLiveWord(site3(s.id), theme)
        expect(p.ratio, `${s.id} ${theme}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${s.id} ${theme}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeCloseTo(NUMBERS_3[s.id]![ti]!, 1)
      }
    }
  })

  it('C3 (source law): each winner names its token and never a literal; each plain rule keeps its own token (a host\'s class on a base family declares none)', () => {
    for (const s of SITES_3) {
      const css = styleOf(s.file)
      expect(soleToken(ruleDecl(css, s.winner, 'color')), `${s.id}: ${s.winner} names ${s.token}`).toBe(s.token)
      const [restSel, restToken] = s.rest
      expect(soleToken(ruleDecl(css, restSel, 'color')), `${s.id}: ${restSel} keeps ${restToken}`).toBe(restToken)
    }
  })

  it('C3 (the shape): each step-up\'s head compound is a comma part of a fill rule of the same file declared before it; S3\'s second compound is the verb\'s own state (.pvt-setbase:hover), the one such twin', () => {
    /** the scanner's fill family (designLaw/scan.ts L21's FILL_BG, mirrored as the entity id's shape law mirrors it), beside the chip's R5 layer: a control tint laid as a background-image over the kept ground */
    const paintsFill = (body: string): boolean =>
      /background(?:-color)?\s*:\s*[^;]*var\(--color-(?:control-bg[a-z-]*|accent-bg-subtle|nav-item-bg-active[a-z-]*|status-[a-z]+-bg-subtle)\s*\)/.test(body) ||
      /background-image\s*:\s*[^;]*var\(--color-control-bg[a-z-]*\s*\)/.test(body)
    const offenders: string[] = []
    const twins: string[] = []
    for (const s of SITES_3) {
      // a site with no fallback is no step-up: its plain rule reaches the word at rest (K2), and the shape law reads no step-up there
      if (s.fallbacks.length === 0) {
        expect(s.winner, `${s.id}: a site with no fallback reaches its word by its plain rule`).toBe(s.rest[0])
        continue
      }
      const rules = ruleTexts(styleOf(s.file))
      const holds = rules.map((r, i) => ({ r, i })).filter(({ r }) => ruleHolds(r, s.winner))
      if (holds.length !== 1) {
        offenders.push(`${s.id}: ${s.winner} stands in ${holds.length} rules of its file (exactly one step-up rule)`)
        continue
      }
      const at = holds[0]!.i
      const compounds = s.winner.split(/\s+/)
      if (compounds.length !== 2) {
        offenders.push(`${s.id}: "${s.winner}" is not exactly two compounds, the fill's then the word's`)
        continue
      }
      const [head, own] = compounds
      const fillBefore = (compound: string): boolean =>
        rules.some((r, i) => i < at && selectorList(r.selector).includes(compound) && paintsFill(r.body))
      // the HEAD compound is the fill's rule (a comma part of it, declared before)
      if (!head || !fillBefore(head)) offenders.push(`${s.id}: "${head}" is no comma part of a fill rule of ${s.file} declared before the step-up`)
      // the second compound is the word's own selector; a STATE on it (S3 alone: the verb's own hover) must itself paint a fill — a fill rule of the same file, declared before
      if (own && /:(?:hover|active|focus-visible)\b/.test(own)) {
        twins.push(s.id)
        if (!fillBefore(own)) offenders.push(`${s.id}: "${own}" carries a state but paints no fill rule of ${s.file} declared before the step-up (the twin's own state)`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
    expect(twins, 'S3 alone carries a state on its second compound').toEqual(['S3'])
  })

  it(`C4 (the stacks): each composite pinned by its hex per theme — ${Object.entries(STACK_HEX_3).map(([id, [l, d]]) => `${id} ${l} light, ${d} dark`).join('; ')} — the landed compositors' way, the walk's lines beside`, () => {
    for (const s of SITES_3) {
      for (const [ti, theme] of (['light', 'dark'] as const).entries()) {
        const surfaceDecl = ruleDecl(styleOf(s.surfaceIn ?? s.file), s.surfaceRule, s.surfaceProp ?? 'background')
        const surfaceToken = soleToken(surfaceDecl)
        expect(surfaceToken, `${s.id}: ${s.surfaceRule} paints a surface token`).not.toBeNull()
        const base = parseCssColor(resolveWithTokens(surfaceToken!, theme))!
        let fill: Rgba | null = base
        for (const kind of s.fills) {
          fill = fill ? compositeFill(theme, kind, fill) : null
          expect(fill, `${s.id} ${theme}: the ${kind} layer composites over the last`).not.toBeNull()
        }
        expect(toHex(fill!), `${s.id} ${theme}: the stack ${s.fills.join(' then ')} over ${surfaceToken}`).toBe(STACK_HEX_3[s.id]![ti]!)
      }
    }
    // THE WALK prints the same composites: each site's line names its stack and its hex
    const r = sites3Report()
    expect(r.measured).toHaveLength(SITES_3.length * 2)
    expect(r.below).toEqual([])
    for (const s of SITES_3) {
      for (const [ti, theme] of (['light', 'dark'] as const).entries()) {
        const line = r.measured.find((l) => l.startsWith(`${theme}: ${s.id} `))!
        // a site on an opaque ground of its own names no fill (V1)
        if (s.fills.length) {
          const noun = s.fills.length === 1 ? 'fill' : 'fills'
          expect(line, `${s.id} ${theme}`).toContain(`on the ${s.fills.join(' then ')} ${noun} over`)
        }
        expect(line, `${s.id} ${theme}`).toContain(`(${STACK_HEX_3[s.id]![ti]!})`)
      }
    }
  })

  it('C4 (fail-closed, a stack): a drifted LAYER of a stack skips the pair, counted, naming the layer (never the stack measured without it); a drifted surface token likewise', () => {
    const s = SITES_3.find((x) => x.fills.length > 1)!
    for (const kind of s.fills) {
      for (const theme of ['light', 'dark'] as const) {
        const p = measureLiveWord(site3(s.id), theme, driftSlot(FILL_SLOT[kind], 'oklch(0.5 0.1 200 / 12%)'))
        expect(p.ratio, `${s.id} ${theme}, the ${kind} layer drifted: ${p.note}`).toBeNull()
        expect(p.note, `${s.id} ${theme}, the ${kind} layer drifted`).toContain(`the ${kind} fill does not composite`)
      }
    }
    // THE WALK: the pair sits in `skipped`, counted, and is never measured
    const [first] = s.fills
    const r = sites3Report(driftSlot(FILL_SLOT[first!], 'oklch(0.5 0.1 200 / 12%)'))
    expect(r.below).toEqual([])
    expect(r.skipped.filter((l) => l.includes(`${s.id} `)).map((l) => l.split(':')[0])).toEqual(['light', 'dark'])
    for (const l of r.skipped.filter((l) => l.includes(`${s.id} `))) expect(l).toContain(`the ${first} fill does not composite`)
    expect(r.measured.filter((l) => l.includes(`${s.id} `))).toEqual([])
    // a drifted surface: the first layer has nothing to composite over
    const surfaceToken = soleToken(ruleDecl(styleOf(s.surfaceIn ?? s.file), s.surfaceRule, 'background'))!
    for (const theme of ['light', 'dark'] as const) {
      const p = measureLiveWord(site3(s.id), theme, driftSlot(surfaceToken, 'oklch(0.9 0.01 200)'))
      expect(p.ratio, `${s.id} ${theme}, the surface drifted: ${p.note}`).toBeNull()
      expect(p.note, `${s.id} ${theme}, the surface drifted`).toContain(`the ${first} fill does not composite`)
    }
  })

  it("C4 (the compositors, the diff mark's wash): its hue is a SIX-DIGIT HEX literal — #8a5a06 at 10 percent light, #facc15 at 12 dark — the fourth ruled shape, blended as a wash over its surface; the token-hued reader takes it not, and this reader takes no token hue", () => {
    expect(hexHueWashLiteral(resolveWithTokens('--tor-diff-bg-subtle', 'light'))).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral(resolveWithTokens('--tor-diff-bg-subtle', 'dark'))).toEqual({ hue: [0xfa, 0xcc, 0x15, 1], pct: 0.12 })
    expect(mixLiteral(resolveWithTokens('--tor-diff-bg-subtle', 'light')), 'the token-hued reader does not take a hex hue').toBeNull()
    expect(mixLiteral(resolveWithTokens('--tor-diff-bg-subtle', 'dark'))).toBeNull()
    expect(hexHueWashLiteral('color-mix(in oklab, var(--tor-teal-600) 10%, transparent)'), 'this reader does not take a token hue').toBeNull()
    // the wash over a surface: the same per-channel sRGB blend as the token-hued wash's (the mark on its own ground)
    expect(toHex(compositeFill('light', 'diff-subtle', parseCssColor(resolveWithTokens('--color-bg-raised', 'light'))!)!)).toBe('#f1ede4')
    expect(toHex(compositeFill('dark', 'diff-subtle', parseCssColor(resolveWithTokens('--color-bg-raised', 'dark'))!)!)).toBe('#363822')
    expect(resolveWithTokens('--tor-diff-text', 'light'), 'the mark\'s ink is the wash\'s own hue').toBe('#8a5a06')
    expect(resolveWithTokens('--tor-diff-text', 'dark')).toBe('#facc15')
  })

  it("C4 (fail-closed, the hex-hued wash): every other spelling is refused — a 3-, 4- or 8-digit hex, rgb(), oklch(), a var() hue, a second colour that is not transparent, a second layer, !important, a comment inside the value, a NO-BREAK SPACE, a percentage out of range or not a number, another colour space — so both sites' pairs skip, are counted, and the walk reds; and the kind reads that shape ALONE: a slot drifted to another kind's RULED shape (the token-hued wash, the eight-digit hex) skips too", () => {
    const REFUSED = [
      'color-mix(in oklab, #8a5 10%, transparent)',
      'color-mix(in oklab, #8a5a 10%, transparent)',
      'color-mix(in oklab, #8a5a06ff 10%, transparent)',
      'color-mix(in oklab, rgb(138 90 6) 10%, transparent)',
      'color-mix(in oklab, oklch(0.5 0.1 80) 10%, transparent)',
      // a var() hue: the token-hued wash's ruled shape — refused HERE, where the kind reads its own shape alone
      'color-mix(in oklab, var(--tor-diff-text) 10%, transparent)',
      'color-mix(in oklab, #8a5a06 10%, var(--color-bg-canvas))',
      'linear-gradient(#fff, #fff), color-mix(in oklab, #8a5a06 10%, transparent)',
      'color-mix(in oklab, #8a5a06 10%, transparent) !important',
      'color-mix(in oklab, #8a5a06 10%, transparent) /* a note */',
      'color-mix(in oklab, #8a5a06\u00a010%, transparent)',
      'color-mix(in oklab, #8a5a06\u00a0 10%, transparent)',
      'color-mix(in oklab, #8a5a0610%, transparent)',
      'color-mix(in oklab, #facc1512%, transparent)',
      'color-mix(in oklab, #8a5a06 120%, transparent)',
      'color-mix(in oklab, #8a5a06 100.0001%, transparent)',
      'color-mix(in oklab, #8a5a06 .%, transparent)',
      'color-mix(in oklab, #8a5a06 20.%, transparent)',
      'color-mix(in oklab, #8a5a06 1.2.3%, transparent)',
      'color-mix(in oklab, #8a5a06 ten%, transparent)',
      'color-mix(in srgb, #8a5a06 10%, transparent)',
      'oklab(0.5 0.1 80 / 0.1)',
      '#f1ede4',
    ]
    for (const raw of REFUSED) expect(hexHueWashLiteral(raw), raw).toBeNull()
    // and what the browser PAINTS stays accepted (the landed pins' bounds and gaps): the range's two bounds, a tab
    // and a newline where a space is allowed, uppercase digits
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 100%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 0%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06\t10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab,\n#8a5a06 10%,\ntransparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8A5A06 10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    // ANOTHER KIND's ruled shape, on this slot: skipped the same (never measured on that shape's licence)
    const OTHER_KINDS_SHAPES = [
      'color-mix(in oklab, var(--tor-diff-text) 10%, transparent)',
      'color-mix(in oklab, var(--color-text-primary) 8.3%, transparent)',
      '#8a5a0629',
      '#bfd6fd42',
    ]
    // THE MEASURER skips the pair instead of passing it: both sites, both themes, every refused spelling
    for (const raw of [...REFUSED, ...OTHER_KINDS_SHAPES]) {
      for (const id of ['D1', 'D2']) {
        for (const theme of ['light', 'dark'] as const) {
          const p = measureLiveWord(site3(id), theme, driftSlot('--tor-diff-bg-subtle', raw))
          expect(p.ratio, `${id} ${theme}: ${raw}: ${p.note}`).toBeNull()
          expect(p.note, `${id} ${theme}: ${raw}`).toContain('the diff-subtle fill does not composite')
        }
      }
    }
    // THE WALK: the two sites skip in both themes — four pairs, counted, named — and every other pair is measured
    for (const raw of ['color-mix(in oklab, var(--tor-diff-text) 10%, transparent)', '#8a5a0629', 'color-mix(in oklab, #8a5a06 120%, transparent)']) {
      const r = sites3Report(driftSlot('--tor-diff-bg-subtle', raw))
      expect(r.below, raw).toEqual([])
      expect(r.skipped.map((l) => l.split(':')[0]), raw).toEqual(['light', 'light', 'dark', 'dark'])
      for (const l of r.skipped) {
        expect(l, raw).toMatch(/^(light|dark): D[12] /)
        expect(l, raw).toContain('the diff-subtle fill does not composite')
      }
      expect(r.measured.filter((l) => /^\w+: D[12] /.test(l)), `${raw}: the drifted pairs are not measured`).toEqual([])
      expect(r.measured.filter((l) => l.includes('NaN')), `${raw}: a NaN share is never measured`).toEqual([])
      expect(r.measured, raw).toHaveLength(SITES_3.length * 2 - 4)
    }
  })
})

// ── fix-narrow-tier-overflow, item 7 (design 4): A GHOST VERB's HOVER KEEPS
// THE FAMILY'S MARGIN ON ANY GROUND. THE FINDING (design 0, item 7): with the
// pointer on a ghost verb that sits on a hovered row, the row's hover wash and
// the verb's own stack (18.6 per cent of the ink each, dark) and the label
// read 4.5028:1 dark (`#e8eeed` on `#646d6d`), a hair over the gate's floor and
// under the family's thinnest legitimate pair (the overlay's hovered pair in
// dark, 7.0801: the margin, at least 7:1 wherever a ghost verb sits). THE
// RULING: in the dark theme the family's hover paints its wash over
// `--color-bg-overlay` (a `background-color` under a flat `background-image`
// layer, the entity-id chip's shape; the danger family's dark-only rule is
// the precedent): the hovered verb's ground is its own, the doubled wash is
// hidden under it. The light theme is untouched (its doubled pair, 10.2345,
// has no finding). THE SPECIFICITY (0,6,0) outranks every scoped hover rule on
// a `.tor-btn.ghost` in dark (hazard 8). THE MUTANTS: m7-a the rule dropped;
// m7-b the token swapped to `--color-bg-primary`; m7-c the dark scope dropped
// (the light theme's box moves too). The page is entityIdPrefixOnFill.e2e.ts
// (P7.2); this pin reads base.css and measures the site on the rules' tokens.
// ──────────────────────────────────────────────────────────────────────
describe("a ghost verb's hover keeps the family's margin on any ground (fix-narrow-tier-overflow, item 7; P7.1): the dark rule's shape, the base hover rule kept, the site measured", () => {
  const DARK_SCOPE = ":root[data-theme='dark']"
  const GHOST_BASE = '.tor-btn.ghost:hover:not(:disabled)'
  const GHOST_DARK = `${DARK_SCOPE} ${GHOST_BASE}`
  const WASH_FLAT = 'linear-gradient(var(--color-control-bg-hover), var(--color-control-bg-hover))'
  const MARGIN = 7

  /** the dark rule's two tokens: its ground (background-color) and its wash (the flat layer's stop) */
  const darkTokens = (): { ground: string | null; wash: string | null } => {
    const ground = soleToken(ruleDecl(baseCss, GHOST_DARK, 'background-color'))
    const image = ruleDecl(baseCss, GHOST_DARK, 'background-image')
    const wash = (image && /^linear-gradient\(var\((--[a-zA-Z0-9-]+)\), var\(\1\)\)$/.exec(image)?.[1]) ?? null
    return { ground, wash }
  }

  it('P7.1 (the shape): base.css holds ONE dark-scoped ghost hover rule, declaring background-color: var(--color-bg-overlay) under a flat background-image layer of --color-control-bg-hover, and no background shorthand', () => {
    const rules = ruleTexts(baseCss)
    const holds = rules.filter((r) => ruleHolds(r, GHOST_DARK))
    expect(holds, 'exactly one rule carries the dark-scoped selector (m7-c drops the scope; m7-a the rule)').toHaveLength(1)
    expect(soleToken(ruleDecl(baseCss, GHOST_DARK, 'background-color')), 'the ground is the overlay token (m7-b swaps it)').toBe('--color-bg-overlay')
    expect(ruleDecl(baseCss, GHOST_DARK, 'background-image'), 'the wash rides a flat background-image layer of the control hover token').toBe(WASH_FLAT)
    expect(ruleDecl(baseCss, GHOST_DARK, 'background'), 'no background shorthand (it would repaint the ground as one declaration: the entity-id chip\'s shape is two layers)').toBeNull()
    // the danger family's dark-only rule is the precedent and stands beside it, untouched
    expect(rules.some((r) => ruleHolds(r, `${DARK_SCOPE} .tor-btn.danger:active:not(:disabled)`)), 'the danger family\'s dark-only rule stands').toBe(true)
    // the base hover rule stands BEFORE it (the cascade's order at equal specificity never decides here: the dark rule outranks by scope)
    const baseAt = rules.findIndex((r) => ruleHolds(r, GHOST_BASE) && /background\s*:/.test(r.body))
    const darkAt = rules.findIndex((r) => ruleHolds(r, GHOST_DARK))
    expect(baseAt, 'the base hover rule exists').toBeGreaterThanOrEqual(0)
    expect(darkAt, 'the dark rule is declared after the base hover rule').toBeGreaterThan(baseAt)
  })

  it('P7.1 (the base rule kept): the family\'s base hover rule keeps its wash and its ink — background: var(--color-control-bg-hover), color: var(--color-text-primary) — and the dark rule declares no color of its own', () => {
    expect(ruleDecl(baseCss, GHOST_BASE, 'background'), 'the base hover wash').toBe('var(--color-control-bg-hover)')
    expect(soleToken(ruleDecl(baseCss, GHOST_BASE, 'color')), 'the base hover ink').toBe('--color-text-primary')
    expect(ruleDecl(baseCss, GHOST_DARK, 'color'), 'the dark rule moves the ground alone: the ink stays the base rule\'s').toBeNull()
    // the light theme: no rule of the family keys on the light scope
    expect(ruleTexts(baseCss).some((r) => selectorList(r.selector).some((s) => s.startsWith(":root:not([data-theme='dark'])") && s.includes('.tor-btn.ghost'))), 'no light-scoped rule of the ghost family (the light theme is untouched)').toBe(false)
  })

  it('P7.1 (the site): in dark the label over [the overlay, the verb\'s ground, its wash] measures at least 4.5 and at the family\'s margin of 7 (about 7.08: the overlay\'s own hovered pair); in light the base wash over the overlay reads about 12.92, unchanged', () => {
    const { ground, wash } = darkTokens()
    expect(ground, 'the dark rule names a ground token').not.toBeNull()
    expect(wash, 'the dark rule names a wash token').not.toBeNull()
    const overlay = parseCssColor(resolveWithTokens('--color-bg-overlay', 'dark'))
    const groundColor = parseCssColor(resolveWithTokens(ground!, 'dark'))
    const ink = parseCssColor(resolveWithTokens(soleToken(ruleDecl(baseCss, GHOST_BASE, 'color'))!, 'dark'))
    expect(overlay && groundColor && ink, 'every token resolves to a measurable colour').toBeTruthy()
    // THE GROUND IS OPAQUE and hides the doubled wash under it: the stack stands on the verb's own ground
    expect(groundColor![3], 'the ground is opaque').toBe(1)
    expect(ground, 'the hovered verb\'s ground is the overlay token itself (the planes that paint it keep the tip\'s box pixel for pixel)').toBe('--color-bg-overlay')
    const stack = compositeFill('dark', 'control-hover', groundColor!)
    expect(stack, 'the wash composites over the ground').not.toBeNull()
    expect(toHex(stack!), 'the dark hovered box is #465050 (the canvas #373d3c, a card #3b4242, a raised card #414a49 move to it)').toBe('#465050')
    const dark = contrast(ink!, stack!)
    console.log(`ghost hover: dark ${dark.toFixed(4)}:1 (the ink ${toHex(ink!)} on ${toHex(stack!)})`)
    expect(dark, `dark: the label over [the overlay, its ground, its wash] measures at least ${MARGIN}:1 (${dark.toFixed(2)})`).toBeGreaterThanOrEqual(MARGIN)
    expect(dark, 'dark about 7.08').toBeCloseTo(7.08, 1)
    // THE TIP's doubled wash, for the record: two hover washes over the overlay read about 4.50 (the finding)
    const doubled = compositeFill('dark', 'control-hover', compositeFill('dark', 'control-hover', overlay!)!)
    expect(contrast(ink!, doubled!), 'the tip\'s doubled wash reads about 4.50 in dark').toBeCloseTo(4.5, 1)
    // LIGHT: untouched — the base rule's wash over the overlay (no dark ground, no dark rule)
    const overlayL = parseCssColor(resolveWithTokens('--color-bg-overlay', 'light'))
    const inkL = parseCssColor(resolveWithTokens('--color-text-primary', 'light'))
    const washL = compositeFill('light', 'control-hover', overlayL!)
    const light = contrast(inkL!, washL!)
    console.log(`ghost hover: light ${light.toFixed(4)}:1 (the ink ${toHex(inkL!)} on ${toHex(washL!)})`)
    expect(light, 'light: the base wash over the overlay reads about 12.92').toBeCloseTo(12.92, 1)
    // FAIL-CLOSED: a drifted wash literal skips the stack (never a NaN pass)
    const drifted = compositeFill('dark', 'control-hover', groundColor!, driftSlot('--color-control-bg-hover', 'oklch(0.5 0.1 200 / 18.6%)', 'dark'))
    expect(drifted, 'a drifted wash literal does not composite').toBeNull()
  })
})

// ── fix-contrast-gate-mechanics (items 1 to 5; design 1 to 3, 5) ─────────
//
// R1 to R3: ONE resolver chain in the cascade's own order (theme blocks of
// tokens.css, brand.css and the package for the theme, then the three sheets'
// top-level `:root` blocks in the same order, the package's its `:root`
// blocks alone); `declarations()` ending on its semicolon OR its block's
// close; `rootDeclarations()` taking top-level `:root` blocks alone (never a
// nested `@media` wall, never a theme block).
// S1: `HEX_HUE_WASH_LITERAL` requiring one CSS whitespace or more between the
// six-digit hash token and the percentage (Chromium drops `#8a5a0610%`); the
// two `var()` shapes keeping their legal zero-width reading.
// W1: the walk naming a one-layer stack in the singular and a multi-layer
// stack in the plural.
describe('contrast gate mechanics (fix-contrast-gate-mechanics, items 1 to 5): one cascade resolver, top-level roots, hex-hued whitespace seam, singular walk line', () => {
  it('R1: the resolver factory walks ONE chain in the cascade\'s order over synthetic maps (theme blocks tokens > brand > pkg, then roots tokens > brand > pkg, pkg root unmerged, var() chains and cycle detection)', () => {
    const mapOf = (entries: Record<string, string>): Vars => new Map(Object.entries(entries))
    const r = makeResolver({
      tokensLight: mapOf({ '--t-all': 'tl', '--t-tb': 'tl', '--ref-theme': 'tl-target' }),
      tokensDark: mapOf({ '--t-all': 'td', '--t-tb': 'td', '--ref-theme': 'td-target' }),
      brandLight: mapOf({ '--t-all': 'bl', '--t-tb': 'bl', '--t-bp': 'bl' }),
      brandDark: mapOf({ '--t-all': 'bd', '--t-tb': 'bd', '--t-bp': 'bd' }),
      pkgLight: mapOf({ '--t-all': 'pl', '--t-bp': 'pl', '--z': 'pkg-light-only' }),
      pkgDark: mapOf({ '--t-all': 'pd', '--t-bp': 'pd', '--x': 'pkg-dark-x', '--w': 'pkg-dark-w' }),
      tokensRoot: mapOf({ '--w': 'tokens-root-w', '--y-all': 'tr', '--target': '120ms', '--cyc-a': 'var(--cyc-b)' }),
      brandRoot: mapOf({ '--x': 'brand-root-x', '--y-all': 'br', '--y-bp': 'br', '--ref': 'var(--target)', '--ref-t': 'var(--ref-theme)', '--cyc-b': 'var(--cyc-a)' }),
      pkgRoot: mapOf({ '--y-all': 'pr', '--y-bp': 'pr' }),
    })
    // root vs theme block across sheets: the theme block wins in its theme whatever the sheet
    expect(r('--x', 'dark'), 'pkgDark outranks brandRoot in dark').toBe('pkg-dark-x')
    expect(r('--x', 'light'), 'brandRoot stands in light where pkgLight omits --x').toBe('brand-root-x')
    expect(r('--w', 'dark'), 'pkgDark outranks tokensRoot in dark').toBe('pkg-dark-w')
    expect(r('--w', 'light'), 'tokensRoot stands in light where pkgLight omits --w').toBe('tokens-root-w')
    // theme blocks: tokens > brand > pkg
    for (const [theme, suffix] of [['light', 'l'], ['dark', 'd']] as const) {
      expect(r('--t-all', theme), `${theme}: tokens theme wins over brand and pkg`).toBe(`t${suffix}`)
      expect(r('--t-tb', theme), `${theme}: tokens theme wins over brand`).toBe(`t${suffix}`)
      expect(r('--t-bp', theme), `${theme}: brand theme wins over pkg`).toBe(`b${suffix}`)
    }
    // root blocks: tokens > brand > pkg
    for (const theme of ['light', 'dark'] as const) {
      expect(r('--y-all', theme), `${theme}: tokens root wins over brand and pkg`).toBe('tr')
      expect(r('--y-bp', theme), `${theme}: brand root wins over pkg`).toBe('br')
    }
    // package root unmerged: a name only in pkgLight reads in light and THROWS in dark
    expect(r('--z', 'light'), 'pkgLight reads --z in light').toBe('pkg-light-only')
    expect(() => r('--z', 'dark'), 'pkgLight never leaks into dark through pkgRoot').toThrow(/unresolved var in dark: --z/)
    // var() references resolve through the same chain (across sheets and tiers)
    expect(r('--ref', 'light')).toBe('120ms')
    expect(r('--ref', 'dark')).toBe('120ms')
    expect(r('--ref-t', 'light')).toBe('tl-target')
    expect(r('--ref-t', 'dark')).toBe('td-target')
    // circular var() throws
    expect(() => r('--cyc-a', 'light')).toThrow(/circular var: --cyc-a/)
  })

  it('R2: the root reader takes top-level :root blocks alone (no @media-nested root, no theme block) and declarations() reads properties ending on a block close without a semicolon', () => {
    const synthetic = ":root { --a: 1 } :root:not([data-theme='dark']) { --c: 4 } @media (x) { :root { --a: 2; --b: 3 } }"
    const roots = rootDeclarations(synthetic)
    expect(roots.get('--a'), 'top-level :root property without trailing semicolon reads').toBe('1')
    expect(roots.has('--b'), '@media-nested :root declaration is not read').toBe(false)
    expect(roots.has('--c'), 'a theme block (:root:not([data-theme=...])) is no :root block').toBe(false)
    expect(roots.size, 'only the one top-level :root declaration').toBe(1)
    // declarations() itself reads a semicolon-less trailing property on a theme block too
    const themeLight = declarations(synthetic, /:root:not\(\[data-theme=['"]?dark['"]?\]\)/)
    expect(themeLight.get('--c'), 'theme block property without trailing semicolon reads').toBe('4')
    // the tree's real root maps: top-level counts and the package's three regained trailing properties
    const pkgRootMap = rootDeclarations(pkgCss)
    expect(pkgRootMap.get('--font-size-xs'), 'pkg root block 1 trailing property').toBe('11px')
    expect(pkgRootMap.get('--palette-slate-night-darken-5-28'), 'pkg root block 2 trailing property').toBe('#6a7c9347')
    expect(pkgRootMap.get('--color-change-transition-duration'), 'pkg root block 3 trailing property').toBe('var(--motion-duration-150)')
    expect(pkgRootMap.size, 'pkg top-level :root count').toBe(460)
    expect(pkgRootMap.has('--color-bg-canvas'), 'pkg root holds no theme-block token').toBe(false)
    expect(rootDeclarations(tokensCss).size, 'tokens.css top-level :root count (97, excluding theme blocks and media walls)').toBe(97)
    expect(rootDeclarations(brandCss).size, 'brand.css top-level :root count').toBe(26)
  })

  it('R3: on the tree, the ten swallowed tokens read their at-rest values (eight moved, one equal, --tor-scale-pop nowhere) and --color-change-transition-duration resolves to 120ms in both themes', () => {
    const AT_REST: readonly [string, string][] = [
      ['--tor-motion-fast', '120ms'],
      ['--tor-motion-base', '200ms'],
      ['--tor-motion-slow', '320ms'],
      ['--tor-motion-draw', '600ms'],
      ['--tor-motion-ambient', '1600ms'],
      ['--tor-shift', '4px'],
      ['--tor-shift-pane', '8px'],
      ['--tor-tree-indent', '24px'],
      ['--tor-step-guide-x', '18px'],
    ]
    for (const theme of ['light', 'dark'] as const) {
      for (const [name, expected] of AT_REST) {
        expect(resolve(name, theme), `resolve(${name}, ${theme})`).toBe(expected)
        expect(resolveWithTokens(name, theme), `resolveWithTokens(${name}, ${theme})`).toBe(expected)
      }
      expect(() => resolve('--tor-scale-pop', theme), `${theme}: --tor-scale-pop has no top-level :root value`).toThrow(/unresolved var/)
      expect(() => resolveWithTokens('--tor-scale-pop', theme), `${theme}: --tor-scale-pop has no top-level :root value`).toThrow(/unresolved var/)
      expect(resolve('--color-change-transition-duration', theme), `${theme}: transition token resolves through tokens.css`).toBe('120ms')
      expect(resolveWithTokens('--color-change-transition-duration', theme), `${theme}: transition token resolves through tokens.css`).toBe('120ms')
    }
  })

  it('S1: HEX_HUE_WASH_LITERAL requires one CSS whitespace or more between the hash token and the percentage; the two var() shapes keep their legal zero-width reading', () => {
    const GLUED = [
      'color-mix(in oklab, #8a5a0610%, transparent)',
      'color-mix(in oklab, #facc1512%, transparent)',
    ] as const
    for (const raw of GLUED) {
      expect(hexHueWashLiteral(raw), `${raw} must be refused (Chromium drops an 8-digit hash + stray %)`).toBeNull()
      for (const id of ['D1', 'D2']) {
        for (const theme of ['light', 'dark'] as const) {
          const p = measureLiveWord(site3(id), theme, driftSlot('--tor-diff-bg-subtle', raw))
          expect(p.ratio, `${id} ${theme}: ${raw}`).toBeNull()
          expect(p.note, `${id} ${theme}: ${raw}`).toContain('the diff-subtle fill does not composite')
        }
      }
      const r = sites3Report(driftSlot('--tor-diff-bg-subtle', raw))
      expect(r.skipped.map((l) => l.split(':')[0]), raw).toEqual(['light', 'light', 'dark', 'dark'])
      expect(r.measured, raw).toHaveLength(SITES_3.length * 2 - 4)
    }
    // legal spellings still read
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06\t10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06\n10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8A5A06 10%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 100%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 1 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 0%, transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0 })
    expect(hexHueWashLiteral('color-mix(in oklab, #8a5a06 10%,transparent)')).toEqual({ hue: [0x8a, 0x5a, 0x06, 1], pct: 0.1 })
    // the two var() shapes keep their legal zero-width reading (Chromium accepts var(--x)10% and var(--a)85%,var(--b)15%)
    expect(mixLiteral('color-mix(in oklab, var(--tor-teal-600)10%, transparent)')).toEqual({ hue: '--tor-teal-600', pct: 0.1 })
    expect(mixTwoLiteral('color-mix(in oklab, var(--color-bg-raised)85%,var(--color-text-primary)15%)')).toEqual({
      first: '--color-bg-raised',
      pct: 0.85,
      second: '--color-text-primary',
    })
  })

  it('V1 (the opaque ground, refine-control-look): the Attach verb is measured on the live rule\'s ground, and with that binding dropped or unreadable the pair skips, is counted, and the walk reds', () => {
    const v1 = site3('V1')
    for (const raw of ['oklch(0.9 0.01 200)', 'none']) {
      const r = sites3Report(driftSlot('--color-bg-raised', raw))
      expect(r.skipped.filter((l) => l.includes(' V1 ')), `--color-bg-raised reads ${raw}`).toHaveLength(2)
      expect(r.measured.filter((l) => l.includes(' V1 '))).toEqual([])
    }
    const unbound = { ...v1, surfaceRule: `${v1.surfaceRule}.gone` }
    for (const theme of ['light', 'dark'] as const) {
      expect(measureLiveWord(unbound, theme).ratio, `${theme}: a rule that is not there measures nothing`).toBeNull()
    }
  })

  it('W1: the walk names a one-layer stack in the singular (eight lines: S1, S2, T1, T2 in both themes) and a multi-layer stack in the plural (fourteen lines; three layers for P1 and P1b)', () => {
    const r = sites3Report()
    expect(r.measured).toHaveLength(24)
    const oneLayer = SITES_3.filter((s) => s.fills.length === 1)
    const multiLayer = SITES_3.filter((s) => s.fills.length > 1)
    expect(oneLayer.map((s) => s.id)).toEqual(['S1', 'S2', 'T1', 'T2'])
    expect(multiLayer.map((s) => s.id)).toEqual(['S3', 'P1', 'P1b', 'D1', 'D2', 'K1', 'K2'])
    for (const theme of ['light', 'dark'] as const) {
      for (const s of oneLayer) {
        const line = r.measured.find((l) => l.startsWith(`${theme}: ${s.id} `))!
        expect(line, `${s.id} ${theme}`).toContain(`on the ${s.fills[0]} fill over`)
        expect(line, `${s.id} ${theme}`).not.toContain(' fills over')
      }
      for (const s of multiLayer) {
        const line = r.measured.find((l) => l.startsWith(`${theme}: ${s.id} `))!
        expect(line, `${s.id} ${theme}`).toContain(`on the ${s.fills.join(' then ')} fills over`)
      }
    }
  })
})

// ── fix-compare-shell-contrast (items 1 & 2; design 1, 2, 5: H1–H5, H-shape,
// H-fill): THE HISTORY RAIL's "SET AS BASE" VERB AND ROW HOVER.
//
// Standing lists (`CLASS_FILL_QUIET_WORDS`, `SITES_3`) stay untouched; this
// batch's five sites ride a sibling list through `measureLiveWord`:
//   H1: `.cmv-setbase` on `.cmv-hist-row.target` (`accent-subtle` over `.csh-rail`)
//   H2: `.cmv-setbase:hover` on `.cmv-hist-row.target` (`accent-subtle` then
//       `control-hover` — the second rule kills the one-rule specificity trap
//       that otherwise drops the hovered verb box to 4.10:1 dark)
//   H3: `.cmv-setbase` on plain `.cmv-hist-row:hover` (declared row-hover fill)
//   H4: `.cmv-hist-run` on plain/base `.cmv-hist-row:hover` (same declared fill)
//   H5: `.cmv-setbase:hover` on plain `.cmv-hist-row:hover` (same declared fill,
//       then `control-hover`)
// All three hover sites (`H3`–`H5`) derive their row-hover layer directly from
// `.cmv-hist-row:hover`'s own `background` declaration and fail-closed (skip,
// counted, walk reds) on any unknown token or literal.
// ──────────────────────────────────────────────────────────────────────────

interface HistoryContrastSite {
  id: 'H1' | 'H2' | 'H3' | 'H4' | 'H5'
  word: string
  winner: string
  token: string
  rest: readonly [string, string]
  fallbacks: readonly string[]
  /** static fill layers when not reading from `.cmv-hist-row:hover` */
  fixedFills?: readonly FillKind[]
  /** additional fill layers stacked after `.cmv-hist-row:hover`'s declared fill */
  afterHoverFills?: readonly FillKind[]
}

const CMV_FILE = 'src/views/CompareModeView.vue'
const LINK_TEXT = '--color-link-text'
const MUTED = '--color-text-muted'

const SLOT_TO_FILL_KIND: Record<string, FillKind> = Object.fromEntries(
  (Object.entries(FILL_SLOT) as [FillKind, string][]).map(([kind, slot]) => [slot, kind]),
)

const HISTORY_CONTRAST_SITES: readonly HistoryContrastSite[] = [
  {
    id: 'H1',
    word: 'the history target row\'s "Set as base" verb over .csh-rail',
    winner: '.cmv-hist-row.target .cmv-setbase',
    token: SECONDARY,
    rest: ['.cmv-setbase', MUTED],
    fallbacks: ['.cmv-setbase'],
    fixedFills: ['accent-subtle'],
  },
  {
    id: 'H2',
    word: 'the history target row\'s "Set as base" verb box hovered over .csh-rail',
    winner: '.cmv-hist-row.target .cmv-setbase:hover',
    token: PRIMARY,
    rest: ['.cmv-setbase', MUTED],
    fallbacks: ['.cmv-hist-row.target .cmv-setbase', '.cmv-setbase:hover'],
    fixedFills: ['accent-subtle', 'control-hover'],
  },
  {
    id: 'H3',
    word: 'the plain history row\'s "Set as base" verb on row hover over .csh-rail',
    winner: '.cmv-setbase',
    token: MUTED,
    rest: ['.cmv-setbase', MUTED],
    fallbacks: [],
    afterHoverFills: [],
  },
  {
    id: 'H4',
    word: 'the plain/base history row\'s run link on row hover over .csh-rail',
    winner: '.cmv-hist-run',
    token: LINK_TEXT,
    rest: ['.cmv-hist-run', LINK_TEXT],
    fallbacks: [],
    afterHoverFills: [],
  },
  {
    id: 'H5',
    word: 'the plain history row\'s "Set as base" verb box hovered on row hover over .csh-rail',
    winner: '.cmv-setbase:hover',
    token: PRIMARY,
    rest: ['.cmv-setbase', MUTED],
    fallbacks: [],
    afterHoverFills: ['control-hover'],
  },
]

/** ruled ratios per theme `[light, dark]` (gate's unrounded blend) */
const HISTORY_NUMBERS: Record<HistoryContrastSite['id'], readonly [number, number]> = {
  H1: [6.98, 6.96],
  H2: [11.17, 6.36],
  H3: [5.49, 6.07],
  H4: [5.54, 6.46],
  H5: [11.79, 6.79],
}

/** ruled composites per theme `[light, dark]` over `.csh-rail` (`--color-bg-raised`) */
const HISTORY_HEX: Record<HistoryContrastSite['id'], readonly [string, string]> = {
  H1: ['#e3efef', '#1c3830'],
  H2: ['#cad6d6', '#425a53'],
  H3: ['#eef3f5', '#242f32'],
  H4: ['#eef3f5', '#242f32'],
  H5: ['#d4dadb', '#495255'],
}

/** read `.cmv-hist-row:hover`'s declared `background` token and map it to its
 *  `FillKind`; returns `{ kind: null, raw }` on any unknown token or literal
 *  so H3–H5 fail closed (skip, counted, walk reds) */
function declaredHistoryHoverFill(css: string = styleOf(CMV_FILE)): { kind: FillKind | null; raw: string | null } {
  const raw = ruleDecl(css, '.cmv-hist-row:hover', 'background')
  const tok = soleToken(raw)
  return { kind: tok ? (SLOT_TO_FILL_KIND[tok] ?? null) : null, raw }
}

function measureHistorySite(
  s: HistoryContrastSite,
  theme: Theme,
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
  cssOverride?: string,
): { label: string; ratio: number | null; note: string } {
  let fills: readonly FillKind[]
  if (s.fixedFills) {
    fills = s.fixedFills
  } else {
    const { kind, raw } = declaredHistoryHoverFill(cssOverride)
    if (!kind) {
      const label = `${theme}: ${s.id} ${s.word} on ${CLASS_FILL_RAIL.surfaceRule} (${CLASS_FILL_RAIL.surfaceIn})`
      return {
        label,
        ratio: null,
        note: `.cmv-hist-row:hover declares no known fill token (its background reads: ${raw ?? 'nothing'})`,
      }
    }
    fills = [kind, ...(s.afterHoverFills ?? [])]
  }
  const liveSite: LiveWordSite = {
    word: `${s.id} ${s.word}`,
    file: CMV_FILE,
    rule: s.fallbacks[s.fallbacks.length - 1] ?? s.winner,
    winners: s.fallbacks.length ? [s.winner, ...s.fallbacks] : undefined,
    ...CLASS_FILL_RAIL,
    fills,
  }
  return measureLiveWord(liveSite, theme, resolveFn)
}

function historyContrastReport(
  resolveFn: (name: string, theme: Theme) => string = resolveWithTokens,
  cssOverride?: string,
): LiveWordReport {
  const measured: string[] = []
  const below: string[] = []
  const skipped: string[] = []
  for (const theme of ['light', 'dark'] as const) {
    for (const s of HISTORY_CONTRAST_SITES) {
      const p = measureHistorySite(s, theme, resolveFn, cssOverride)
      if (p.ratio === null) {
        skipped.push(`${p.label}: ${p.note}`)
        continue
      }
      const line = `${p.label}: ${p.ratio.toFixed(2)}:1 (${p.note})`
      measured.push(line)
      if (p.ratio < AA_TEXT) below.push(line)
    }
  }
  return { measured, below, skipped }
}

describe('the compare shell history contrast batch (fix-compare-shell-contrast; H1–H5, H-shape, H-fill): target-row Set-as-base step-up and row-hover wash', () => {
  const siteH = (id: HistoryContrastSite['id']): HistoryContrastSite =>
    HISTORY_CONTRAST_SITES.find((s) => s.id === id)!

  for (const theme of ['light', 'dark'] as const) {
    for (const s of HISTORY_CONTRAST_SITES) {
      it(`${s.id} (${theme}): ${s.word} >= 4.5:1 (measured on the rules' own tokens)`, () => {
        const p = measureHistorySite(s, theme)
        expect(p.ratio, `${p.label}: ${p.note}`).not.toBeNull()
        expect(p.ratio!, `${p.label}: ${p.note} measures ${p.ratio!.toFixed(2)}:1`).toBeGreaterThanOrEqual(AA_TEXT)
      })
    }
  }

  it('H1–H5 (the walk): 10 measured, 0 skipped, 0 below', () => {
    expect(HISTORY_CONTRAST_SITES.map((s) => s.id)).toEqual(['H1', 'H2', 'H3', 'H4', 'H5'])
    const r = historyContrastReport()
    expect(
      r.below,
      [...r.below, ...r.skipped, ...r.measured.filter((l) => !r.below.includes(l))].join('\n'),
    ).toEqual([])
    expect(r.skipped, r.skipped.join('\n')).toEqual([])
    expect(r.measured).toHaveLength(10)
  })

  it(`H1–H5 (the numbers & composites): each site reads its ruled ratio and composite hex (${Object.entries(HISTORY_NUMBERS).map(([id, [l, d]]) => `${id} ${l}/${d}`).join('; ')})`, () => {
    const r = historyContrastReport()
    const mismatches: string[] = []
    for (const s of HISTORY_CONTRAST_SITES) {
      const expectedFills = s.fixedFills ?? ['row-hover', ...(s.afterHoverFills ?? [])]
      const noun = expectedFills.length === 1 ? 'fill' : 'fills'
      for (const [ti, theme] of (['light', 'dark'] as const).entries()) {
        const p = measureHistorySite(s, theme)
        const wantRatio = HISTORY_NUMBERS[s.id][ti]!
        const wantHex = HISTORY_HEX[s.id][ti]!
        if (p.ratio === null || Math.abs(p.ratio - wantRatio) >= 0.005) {
          mismatches.push(`${s.id} ${theme}: ratio ${p.ratio?.toFixed(2) ?? 'null'} !== ${wantRatio.toFixed(2)} (${p.note})`)
        }
        const line = r.measured.find((l) => l.startsWith(`${theme}: ${s.id} `)) ?? ''
        if (!line.includes(`on the ${expectedFills.join(' then ')} ${noun} over`) || !line.includes(`(${wantHex})`)) {
          mismatches.push(`${s.id} ${theme}: line "${line}" missing stack "${expectedFills.join(' then ')} ${noun}" or hex (${wantHex})`)
        }
      }
    }
    expect(mismatches, mismatches.join('\n')).toEqual([])
  })

  it('H-shape (source law & rule placement): H1 and H2 each stand in one rule after .cmv-setbase:hover; head .cmv-hist-row.target and H2\'s .cmv-setbase:hover are FILL_BG rules declared before them; plain .cmv-setbase keeps muted and background: none', () => {
    const css = styleOf(CMV_FILE)
    const rules = ruleTexts(css)
    const paintsFill = (body: string): boolean =>
      /background(?:-color)?\s*:\s*[^;]*var\(--color-(?:control-bg[a-z-]*|accent-bg-subtle|nav-item-bg-active[a-z-]*|status-[a-z]+-bg-subtle)\s*\)/.test(body)

    const offenders: string[] = []
    // source law: every winner names its token (never a literal) and rest rules keep theirs
    for (const s of HISTORY_CONTRAST_SITES) {
      const winTok = soleToken(ruleDecl(css, s.winner, 'color'))
      if (winTok !== s.token) offenders.push(`${s.id}: ${s.winner} names ${String(winTok)}, expected ${s.token}`)
      const [restSel, restTok] = s.rest
      const gotRest = soleToken(ruleDecl(css, restSel, 'color'))
      if (gotRest !== restTok) offenders.push(`${s.id}: ${restSel} keeps ${String(gotRest)}, expected ${restTok}`)
    }
    const baseBg = ruleDecl(css, '.cmv-setbase', 'background')
    if (baseBg !== 'none') offenders.push(`plain .cmv-setbase background is ${String(baseBg)}, expected none`)

    // placement: H1 and H2 each stand in one rule, after .cmv-setbase:hover, with exactly two compounds
    const verbHoverAt = rules.findIndex((r) => ruleHolds(r, '.cmv-setbase:hover'))
    if (verbHoverAt < 0 || !paintsFill(rules[verbHoverAt]!.body)) {
      offenders.push('.cmv-setbase:hover is missing or not a FILL_BG rule')
    }
    const targetFillAt = rules.findIndex((r) => selectorList(r.selector).includes('.cmv-hist-row.target') && paintsFill(r.body))
    if (targetFillAt < 0) offenders.push('.cmv-hist-row.target is not a FILL_BG rule')

    for (const id of ['H1', 'H2'] as const) {
      const s = siteH(id)
      const holds = rules.map((r, i) => ({ r, i })).filter(({ r }) => ruleHolds(r, s.winner))
      if (holds.length !== 1) {
        offenders.push(`${id}: ${s.winner} stands in ${holds.length} rules (expected 1)`)
        continue
      }
      const at = holds[0]!.i
      if (at <= verbHoverAt) offenders.push(`${id}: ${s.winner} must be declared after .cmv-setbase:hover`)
      if (at <= targetFillAt) offenders.push(`${id}: ${s.winner} must be declared after .cmv-hist-row.target`)
      const compounds = s.winner.split(/\s+/)
      if (compounds.length !== 2 || compounds[0] !== '.cmv-hist-row.target') {
        offenders.push(`${id}: "${s.winner}" must be exactly two compounds headed by .cmv-hist-row.target`)
      }
      if (id === 'H2' && compounds[1] !== '.cmv-setbase:hover') {
        offenders.push(`H2: second compound must be .cmv-setbase:hover, got ${String(compounds[1])}`)
      }
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('H-fill (row-hover fill kind, per-kind alphaHexLiteral-only guard, rule order & fail-closed skips): --color-row-bg-hover composites #eef3f5/#242f32 over raised (#d4dadb/#495255 under control-hover); non-8-digit spellings and color-mix drifts skip H3–H5; .cmv-hist-row:hover declares var(--color-row-bg-hover) BEFORE .cmv-hist-row.target', () => {
    // 1. package token values and composites
    expect(resolveWithTokens('--color-row-bg-hover', 'light')).toBe('#1658790f')
    expect(resolveWithTokens('--color-row-bg-hover', 'dark')).toBe('#9ebff012')
    const raisedLight = parseCssColor(resolveWithTokens('--color-bg-raised', 'light'))!
    const raisedDark = parseCssColor(resolveWithTokens('--color-bg-raised', 'dark'))!
    const rowLight = compositeFill('light', 'row-hover', raisedLight)
    const rowDark = compositeFill('dark', 'row-hover', raisedDark)
    expect(rowLight && toHex(rowLight), 'light row-hover over --color-bg-raised').toBe('#eef3f5')
    expect(rowDark && toHex(rowDark), 'dark row-hover over --color-bg-raised').toBe('#242f32')
    const stackLight = compositeFill('light', 'control-hover', rowLight!)
    const stackDark = compositeFill('dark', 'control-hover', rowDark!)
    expect(stackLight && toHex(stackLight), 'light row-hover then control-hover over raised').toBe('#d4dadb')
    expect(stackDark && toHex(stackDark), 'dark row-hover then control-hover over raised').toBe('#495255')

    // 2. .cmv-hist-row:hover declares var(--color-row-bg-hover) BEFORE .cmv-hist-row.target (m-H3, m-order)
    const css = styleOf(CMV_FILE)
    expect(soleToken(ruleDecl(css, '.cmv-hist-row:hover', 'background')), '.cmv-hist-row:hover paints --color-row-bg-hover').toBe('--color-row-bg-hover')
    const rules = ruleTexts(css)
    const hoverIdx = rules.findIndex((r) => ruleHolds(r, '.cmv-hist-row:hover') && /background\s*:/.test(r.body))
    const targetIdx = rules.findIndex((r) => ruleHolds(r, '.cmv-hist-row.target') && /background\s*:/.test(r.body))
    expect(hoverIdx, '.cmv-hist-row:hover background rule exists').toBeGreaterThanOrEqual(0)
    expect(targetIdx, '.cmv-hist-row.target background rule exists').toBeGreaterThanOrEqual(0)
    expect(hoverIdx, '.cmv-hist-row:hover must be declared BEFORE .cmv-hist-row.target so hovered target rows keep --color-accent-bg-subtle').toBeLessThan(targetIdx)

    // 3. per-kind alphaHexLiteral-only guard (m-row-hover): token-hued and two-token color-mix() drifts MUST skip, not fall through fillMix/fillTwoMix
    const REFUSED_ROW_HOVER = [
      '#eef3f5', // 6-digit opaque hex
      '#165879ff', // ff-alpha hex
      'color-mix(in oklab, var(--color-text-primary) 12.1%, transparent)', // token-hued color-mix drift
      'color-mix(in oklab, var(--tor-teal-600) 10%, transparent)', // token-hued color-mix drift
      'color-mix(in oklab, var(--color-bg-raised) 85%, var(--color-text-primary) 15%)', // two-token color-mix drift
      'color-mix(in oklab, #8a5a06 10%, transparent)', // hex-hued color-mix drift
      'rgb(22 88 121 / 0.06)',
      'oklch(0.5 0.1 200 / 12%)',
    ] as const
    for (const raw of REFUSED_ROW_HOVER) {
      for (const [theme, base] of [['light', raisedLight], ['dark', raisedDark]] as const) {
        expect(
          compositeFill(theme, 'row-hover', base, driftSlot('--color-row-bg-hover', raw)),
          `compositeFill(${theme}, 'row-hover') must refuse ${raw}`,
        ).toBeNull()
        for (const id of ['H3', 'H4', 'H5'] as const) {
          const p = measureHistorySite(siteH(id), theme, driftSlot('--color-row-bg-hover', raw))
          expect(p.ratio, `${id} ${theme} drifted to ${raw}: ${p.note}`).toBeNull()
          expect(p.note, `${id} ${theme} drifted to ${raw}`).toContain('the row-hover fill does not composite')
        }
      }
      const r = historyContrastReport(driftSlot('--color-row-bg-hover', raw))
      expect(r.below, raw).toEqual([])
      expect(r.skipped, `${raw}: H3–H5 skip in both themes (6 pairs)`).toHaveLength(6)
      for (const l of r.skipped) {
        expect(l, raw).toMatch(/^(light|dark): H[345] /)
        expect(l, raw).toContain('the row-hover fill does not composite')
      }
      expect(r.measured, `${raw}: only H1 and H2 remain measured (4 pairs)`).toHaveLength(4)
    }

    // 4. fail-closed on unknown token or literal on .cmv-hist-row:hover
    for (const badCss of [
      css.replace('background: var(--color-row-bg-hover);', 'background: var(--color-unknown-row-hover);'),
      css.replace('background: var(--color-row-bg-hover);', 'background: #eef3f5;'),
    ]) {
      const r = historyContrastReport(resolveWithTokens, badCss)
      expect(r.skipped, 'unknown token/literal skips H3–H5 in both themes (6 pairs)').toHaveLength(6)
      for (const l of r.skipped) expect(l).toContain('.cmv-hist-row:hover declares no known fill token')
      expect(r.measured, 'only H1 and H2 remain measured (4 pairs)').toHaveLength(4)
    }
  })
})

// ── refine-control-look, U3: THE TOKEN PAIRS OF THE CONTROL LOOKS. Each
// pair is read from the shared rules of brand.css (ink, fill, opacity), so a
// rule that names another token moves the number here; the four surfaces in
// both themes. The off floors are the house's own: 4.5:1 for a solid off
// control, 3:1 for a dimmed one. THE MUTANT M12: muted ink in the solid rule.
describe('the control looks\' token pairs (refine-control-look, U3): live, off solid, off dimmed, off chosen, on the four surfaces in both themes', () => {
  const SURFACES = ['--color-bg-canvas', '--color-bg-primary', '--color-bg-raised', '--color-bg-overlay'] as const
  const THEMES = ['light', 'dark'] as const
  const brand = styleOf('src/styles/brand.css')
  const shared = (): RuleText[] => ruleTexts(brand).filter((r) => r.selector.includes(':disabled:disabled'))
  const ruleOf = (what: string, test: (r: RuleText) => boolean): RuleText => {
    const found = shared().filter(test)
    expect(found.length, `one shared ${what} rule in brand.css`).toBe(1)
    return found[0]!
  }
  const solid = (): RuleText => ruleOf('solid', (r) => /background\s*:/.test(r.body))
  const dimmed = (): RuleText => ruleOf('dimmed', (r) => /opacity\s*:\s*0\.7/.test(r.body))
  const chosen = (): RuleText => ruleOf('chosen', (r) => r.selector.includes("[aria-pressed='true']") && /opacity\s*:\s*1\b/.test(r.body) && !/background\s*:/.test(r.body))
  const token = (rule: RuleText, prop: string): string => {
    const found = soleToken(ruleDecl(rule.body.length ? `.x {${rule.body}}` : '', '.x', prop))
    expect(found, `${prop} of ${rule.selector.slice(0, 60)}… names one token`).not.toBeNull()
    return found!
  }
  const colour = (name: string, theme: Theme): Rgba => {
    const c = parseCssColor(resolveWithTokens(name, theme))
    expect(c, `${name} resolves in ${theme}`).not.toBeNull()
    return c!
  }
  /** a wash token over an opaque surface */
  const washed = (slot: string, surface: string, theme: Theme): Rgba => {
    const kind = (Object.keys(FILL_SLOT) as FillKind[]).find((k) => FILL_SLOT[k] === slot)
    expect(kind, `${slot} is a measured fill`).toBeDefined()
    const out = compositeFill(theme, kind!, colour(surface, theme))
    expect(out, `${slot} composites over ${surface} in ${theme}`).not.toBeNull()
    return out!
  }
  const near = (got: number, want: number, what: string) => expect(got, `${what}: ${got.toFixed(2)}`).toBeCloseTo(want, 1)

  it('live: secondary ink on the raised surface reads 8.08 light and 8.70 dark, and the live rule names that surface for both fill names', () => {
    const live = ruleTexts(brand).find((r) => ruleHolds(r, LIVE_CONTROL))
    expect(live, 'the live-control rule stands in brand.css').toBeDefined()
    expect(token(live!, '--color-control-bg')).toBe('--color-bg-raised')
    expect(token(live!, '--tor-chip-bg')).toBe('--color-bg-raised')
    for (const [ti, theme] of THEMES.entries()) {
      near(contrast(colour(SECONDARY, theme), colour('--color-bg-raised', theme)), [8.08, 8.7][ti]!, `${theme}: live`)
    }
  })

  it('off, solid: the ink on the grey fill reads at least 4.5:1 on every surface (about 5.94 to 6.91 light, 5.26 to 7.07 dark)', () => {
    const want = { light: [5.94, 6.56, 6.88, 6.91], dark: [7.07, 6.48, 5.83, 5.26] }
    const rule = solid()
    const ink = token(rule, 'color')
    const fill = token(rule, 'background')
    for (const theme of THEMES) {
      SURFACES.forEach((surface, i) => {
        const got = contrast(colour(ink, theme), washed(fill, surface, theme))
        expect(got, `${theme}: ${ink} on ${fill} over ${surface} reads ${got.toFixed(2)}`).toBeGreaterThanOrEqual(AA_TEXT)
        near(got, want[theme][i]!, `${theme}: off solid over ${surface}`)
      })
    }
  })

  it('off, dimmed: the ink at the rule\'s opacity reads at least 3:1 on every surface, bare and on the grey fill', () => {
    const rule = dimmed()
    const ink = token(rule, 'color')
    const opacity = Number(ruleDecl(`.x {${rule.body}}`, '.x', 'opacity'))
    expect(opacity).toBe(0.75)
    const blend = (top: Rgba, under: Rgba): Rgba => [0, 1, 2].map((k) => under[k]! + opacity * (top[k]! - under[k]!)).concat(1) as unknown as Rgba
    for (const theme of THEMES) {
      for (const surface of SURFACES) {
        const under = colour(surface, theme)
        const grey = washed('--color-control-bg', surface, theme)
        for (const [what, ground] of [['bare', under], ['grey', grey]] as const) {
          // the whole control dims: its ink and its ground both blend with the surface under it
          const got = contrast(blend(colour(ink, theme), under), blend(ground, under))
          expect(got, `${theme}: dimmed, ${what}, over ${surface} reads ${got.toFixed(2)}`).toBeGreaterThanOrEqual(3)
        }
      }
    }
  })

  it('off and chosen: the ink on the chosen fills reads at least 4.5:1 on every surface', () => {
    const ink = token(chosen(), 'color')
    for (const theme of THEMES) {
      for (const fill of ['--color-nav-item-bg-active', '--color-accent-bg-subtle']) {
        for (const surface of SURFACES) {
          const got = contrast(colour(ink, theme), washed(fill, surface, theme))
          expect(got, `${theme}: ${ink} on ${fill} over ${surface} reads ${got.toFixed(2)}`).toBeGreaterThanOrEqual(AA_TEXT)
        }
      }
    }
  })

  it('a count inside a live control: secondary on its grey capsule reads 6.33 light and 5.01 dark', () => {
    for (const [ti, theme] of THEMES.entries()) {
      near(contrast(colour(SECONDARY, theme), washed('--color-control-bg-hover', '--color-bg-raised', theme)), [6.33, 5.01][ti]!, `${theme}: the count`)
    }
  })
})
