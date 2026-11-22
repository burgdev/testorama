import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const src = (...p: string[]) => join(import.meta.dirname, '..', 'src', ...p)
const tokensCss = readFileSync(src('styles', 'tokens.css'), 'utf8')
const baseCss = readFileSync(src('styles', 'base.css'), 'utf8')

/** every .vue/.css under web/src (the sweep scan's corpus) */
function walkSrc(dir = src()): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkSrc(p))
    else if (/\.(vue|css)$/.test(name)) out.push(p)
  }
  return out
}

// ── the 2026-11-22 focus-ring redesign (candidate D) ────────────────────────
// The owner's verdict, verbatim: "Focus ring is not good. Too thick.
// Redesign this, veryfy visually." The opux diagnosis: the shipped
// 2px-transparent-gap box-shadow halo NEVER rendered a gap (a
// transparent shadow layer cannot mask the layer beneath) — a solid
// 4px band shipped. Candidate D: outline 1px / offset 2px; rows and
// tabs inset 1px. The halo moves to OUTLINE (a separate paint layer
// above box-shadow — nothing can erase it); the inset variant stays a
// --tor-ring layer so the .tor-row-on selection bar still composes.

describe('the focus ring law (§5.1.7, candidate D — the 2026-11-22 redesign)', () => {
  it('tokens.css defines the ring geometry: 1px width, 2px offset', () => {
    expect(tokensCss).toContain('--tor-focus-width: 1px;')
    expect(tokensCss).toContain('--tor-focus-offset: 2px;')
  })

  it('the retired halo is GONE: no --tor-focus-gap, no 4px band value', () => {
    expect(tokensCss).not.toContain('--tor-focus-gap')
    expect(tokensCss).not.toContain('0 0 0 4px')
  })

  it('base.css paints the halo as the global outline (the one free-standing ring)', () => {
    expect(baseCss).toContain('outline: var(--tor-focus-width) solid var(--color-focus-ring);')
    expect(baseCss).toContain('outline-offset: var(--tor-focus-offset);')
    // rows and tabs: the outer ring is OFF, the inset layer paints
    expect(baseCss).toMatch(/\.tor-ring-inset:focus-visible,\n\.tor-row-on:focus-visible\s*\{\n\s*outline: none;\n\}/)
  })

  it('the inset ring reads the ring token (one thickness everywhere)', () => {
    expect(tokensCss).toContain(
      '--tor-ring: inset 0 0 0 var(--tor-focus-width) var(--color-focus-ring);',
    )
  })

  it('forced-colors: the INSET fallback covers rows and inset carriers (the high-contrast rows fix)', () => {
    expect(baseCss).toContain('.tor-ring-inset.tor-ring-inset:focus-visible,')
    expect(baseCss).toContain('.tor-row-on.tor-row-on.tor-row-on:focus-visible {')
    expect(baseCss).toContain('outline: 2px solid Highlight;')
    expect(baseCss).toContain('outline-offset: -2px;')
  })

  it('the legacy sweep left ZERO component 2px focus-ring outlines in web/src', () => {
    const offenders: string[] = []
    for (const file of walkSrc()) {
      if (file.endsWith(join('styles', 'base.css'))) continue
      const css = readFileSync(file, 'utf8')
      if (css.includes('outline: 2px solid var(--color-focus-ring)')) {
        offenders.push(file.slice(file.indexOf('src') + 4))
      }
    }
    expect(offenders, `no scoped 2px focus ring may survive: ${offenders.join(', ')}`).toEqual([])
  })
})
