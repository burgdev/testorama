/**
 * The raw-radius lint twin (fix-b2-tokens B2-10): eslint enforces
 * tor/no-raw-radius on .vue <style> blocks (eslint.config.js); THIS
 * spec covers what eslint structurally cannot — plain .css files —
 * using the same exported regex + allowlist, so the two gates can
 * never drift apart (the fontSizeLint pattern).
 *
 * The scale is law (tokens.css, DESIGN.md "ONE radius scale"):
 * control 6 / popover 8 / card 10 / pane 12 / pill 999 (dots, toggles
 * and status capsules only — never chips). Allowed literals: 0 (square
 * edges) and 50% (true circles). The fix-b2-tokens sweep migrated all
 * ~60 raw declarations onto the tokens; this gate keeps them from
 * coming back.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'

const SRC = join(import.meta.dirname, '..', 'src')
// NOTE: the allowlist is parsed from eslint.config.js SOURCE rather than
// imported — the eslint config sits outside some tooling's tsconfig
// project graph, and a text parse keeps the two gates in check just as
// hard (the parse THROWS if the export disappears, and the drift test
// below fails if either side changes alone)
const RAW_RADIUS_ALLOWLIST = radiusAllowlistFromEslintConfig()
function radiusAllowlistFromEslintConfig(): string[] {
  const src = readFileSync(join(import.meta.dirname, '..', 'eslint.config.js'), 'utf8')
  const m = src.match(/export const RAW_RADIUS_ALLOWLIST = \[([^\]]*)\]/)
  if (!m) throw new Error('RAW_RADIUS_ALLOWLIST missing from eslint.config.js — the lint and its twin drifted')
  return m[1].split(',').map((e) => e.trim().replace(/^['"]|['"]$/g, ''))
}
const RAW_RE = /border-radius:\s*([^;]+);/
const ATOM_OK = /^(?:0|50%|var\(--tor-radius-[a-z-]+\))$/
const VALUE_OK = (v: string) => v.split(/\s+/).every((a) => ATOM_OK.test(a))

function walk(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walk(p))
    else if (/\.(vue|css)$/.test(name)) out.push(p)
  }
  return out
}

describe('raw radius lint (eslint parity, css coverage)', () => {
  it('the vitest twin and the eslint rule share ONE allowlist (drift-proof)', () => {
    // parsed live from eslint.config.js — a unilateral change on either
    // side trips this test or the parse above
    expect(RAW_RADIUS_ALLOWLIST).toEqual(['src/styles/tokens.css'])
  })

  it('the allowlist only names files that exist', () => {
    for (const rel of RAW_RADIUS_ALLOWLIST) {
      expect(() => readFileSync(join(SRC, rel.slice('src/'.length)))).not.toThrow()
    }
  })

  it('no raw border-radius anywhere in web/src (outside the allowlist; 0/50%/tokens allowed)', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const rel = relative(join(SRC, '..'), file).split(sep).join('/')
      if (RAW_RADIUS_ALLOWLIST.includes(rel)) continue
      const text = readFileSync(file, 'utf8')
      // line-accurate reporting so a regression names its spot
      text.split('\n').forEach((line, i) => {
        const m = line.match(RAW_RE)
        if (m && !VALUE_OK(m[1].trim())) {
          offenders.push(`${rel}:${i + 1}: ${line.trim()}`)
        }
      })
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })

  it('the pill token stays reserved: tokens.css declares the 5-value scale', () => {
    const tokens = readFileSync(join(SRC, 'styles', 'tokens.css'), 'utf8')
    for (const tok of ['control', 'popover', 'card', 'pane', 'pill']) {
      expect(tokens, `--tor-radius-${tok} must exist`).toContain(`--tor-radius-${tok}:`)
    }
  })
})
