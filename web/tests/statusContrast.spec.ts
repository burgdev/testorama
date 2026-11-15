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
 * Also gated here (B2-04): the nav badge chip's intent pair
 * (info-text on info-bg-subtle, composited over the canvas) and the
 * CAPSULE GRAMMAR check — every rule in the package css or our own
 * seams that paints a `--color-status-<s>-bg` fill must read its text
 * color from the SAME status's `-on-bg` slot (never a hard-coded
 * white, never the shared near-white on a fill that rebound its ink).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const webDir = join(import.meta.dirname, '..')
const brandCss = readFileSync(join(webDir, 'src', 'styles', 'brand.css'), 'utf8')
const baseCss = readFileSync(join(webDir, 'src', 'styles', 'base.css'), 'utf8')
const detailChrome = readFileSync(join(webDir, 'src', 'styles', 'detail-chrome.css'), 'utf8')
const counterBar = readFileSync(join(webDir, 'src', 'components', 'CounterBar.vue'), 'utf8')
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

// ── WCAG 2.x contrast (sRGB), 8-digit hex composited over a base ──────────

function hexToRgb(hex: string): [number, number, number, number] {
  const h = hex.replace('#', '')
  const a = h.length === 8 ? parseInt(h.slice(6, 8), 16) / 255 : 1
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16), a]
}

function luminance(hex: string): number {
  const [r, g, b] = hexToRgb(hex)
  const lin = [r, g, b].map((c) => {
    const s = c / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2]
}

function contrast(fg: string, bg: string): number {
  const l1 = luminance(fg)
  const l2 = luminance(bg)
  const [hi, lo] = l1 > l2 ? [l1, l2] : [l2, l1]
  return (hi + 0.05) / (lo + 0.05)
}

/** alpha compositing (source-over) for 8-digit hex backgrounds */
function composite(fgHex: string, baseHex: string): string {
  const [r, g, b, a] = hexToRgb(fgHex)
  const [br, bg, bb] = hexToRgb(baseHex)
  const mix = (f: number, base: number) => Math.round(f * a + base * (1 - a))
  return (
    '#' +
    [mix(r, br), mix(g, bg), mix(b, bb)]
      .map((c) => c.toString(16).padStart(2, '0'))
      .join('')
  )
}

// ── the gate ───────────────────────────────────────────────────────────────

describe('status contrast gate (B2-01): every fill/on-bg pair >= 4.5:1, both themes', () => {
  for (const theme of ['light', 'dark'] as const) {
    it(`${theme}: all ${STATUSES.length} status pairs clear AA`, () => {
      const lines: string[] = []
      for (const s of STATUSES) {
        const bg = resolve(`--color-status-${s}-bg`, theme)
        const ink = resolve(`--color-status-${s}-on-bg`, theme)
        const ratio = contrast(ink, bg)
        if (ratio < 4.5) {
          lines.push(`${theme}/${s}: ${ratio.toFixed(2)}:1 (ink ${ink} on fill ${bg})`)
        }
      }
      // the report names every failing pair with its measured ratio
      expect(lines, lines.join('\n')).toEqual([])
    })
  }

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

describe('nav badge chip gate (B2-04): intent text on its subtle bg clears AA', () => {
  for (const theme of ['light', 'dark'] as const) {
    it(`${theme}: info-text on info-bg-subtle over the canvas >= 4.5:1`, () => {
      const text = resolve('--color-intent-info-text', theme)
      const subtle = resolve('--color-intent-info-bg-subtle', theme)
      const canvas = resolve('--color-bg-canvas', theme)
      const bg = subtle.startsWith('#') && subtle.length === 9 ? composite(subtle, canvas) : subtle
      const ratio = contrast(text, bg)
      expect(ratio, `info ${text} on composited ${bg}`).toBeGreaterThanOrEqual(4.5)
    })
  }
})

describe('capsule grammar gate: every status-fill rule reads the per-status on-bg ink', () => {
  /** every declaration block that paints an opaque status -bg fill */
  const statusBgRules = (css: string): string[] =>
    [...css.matchAll(/[^{}]*\{[^}]*\}/g)]
      .map((m) => m[0])
      .filter((rule) => /var\(--color-status-(failed|broken|passed|skipped|unknown)-bg\)/.test(rule))

  const pkgRules = statusBgRules(pkgCss)
  const seamSources: [string, string][] = [
    ['src/styles/base.css', baseCss],
    ['src/styles/detail-chrome.css', detailChrome],
    ['src/components/CounterBar.vue', counterBar],
    ['src/components/report/RunOverviewView.vue', runOverview],
  ]

  it('the package components read the -on-bg slots (never hard-coded white)', () => {
    expect(pkgRules.length).toBeGreaterThanOrEqual(10) // 5 statuses x 2+ component families
    const bad: string[] = []
    for (const rule of pkgRules) {
      const status = rule.match(/var\(--color-status-(\w+)-bg\)/)?.[1]
      const color = rule.match(/(?:^|[;{\s])color\s*:\s*([^;}]+)/)?.[1]?.trim()
      if (!status) continue
      if (/#\f{3,6}|#fff\b|white/i.test(color ?? '')) bad.push(`hard-coded white: ${rule}`)
      else if (color && color !== `var(--color-status-${status}-on-bg)`) {
        // the label seam indirection is legal: the rule's OWN custom
        // property must bind the matching -on-bg (--status-label-fg)
        const fg = rule.match(/--status-label-fg\s*:\s*([^;}]+)/)?.[1]?.trim()
        if (fg !== `var(--color-status-${status}-on-bg)`) {
          bad.push(`ink not the ${status} -on-bg slot: ${color} — ${rule}`)
        }
      }
    }
    expect(bad, bad.join('\n')).toEqual([])
  })

  for (const [name, css] of seamSources) {
    it(`${name}: every status-fill rule carries its per-status on-bg color`, () => {
      const rules = statusBgRules(css)
      expect(rules.length, `no status capsule rules found in ${name}`).toBeGreaterThan(0)
      const bad: string[] = []
      for (const rule of rules) {
        const status = rule.match(/var\(--color-status-(\w+)-bg\)/)?.[1]
        if (!status) continue
        if (!rule.includes(`var(--color-status-${status}-on-bg)`)) {
          bad.push(`rule paints ${status}-bg without the ${status} -on-bg ink: ${rule}`)
        }
      }
      expect(bad, bad.join('\n')).toEqual([])
    })
  }
})
