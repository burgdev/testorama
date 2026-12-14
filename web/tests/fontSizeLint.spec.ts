/**
 * The raw-font-size lint (add-dashboard-refactoring §6.3): after the
 * sweep, every font size in web/src reads a --tor-text-* token. eslint
 * enforces it on .vue <style> blocks (tor/no-raw-font-size, eslint
 * config); THIS spec covers what eslint structurally cannot — plain
 * .css files — using the same regex and the same exported allowlist,
 * so the two gates can never drift apart.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'
import { RAW_FONT_SIZE_ALLOWLIST } from '../eslint.config.js'

const SRC = join(import.meta.dirname, '..', 'src')
const RAW_RE = /font-size:\s*\d+(?:\.\d+)?px/

function walk(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walk(p))
    else if (/\.(vue|css)$/.test(name)) out.push(p)
  }
  return out
}

describe('raw font-size lint (eslint parity, css coverage)', () => {
  it('the allowlist only names files that exist', () => {
    for (const rel of RAW_FONT_SIZE_ALLOWLIST) {
      expect(() => readFileSync(join(SRC, rel.slice('src/'.length)))).not.toThrow()
    }
  })

  it('no raw font-size: Npx anywhere in web/src (outside the allowlist)', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const rel = relative(join(SRC, '..'), file).split(sep).join('/')
      if (RAW_FONT_SIZE_ALLOWLIST.includes(rel)) continue
      const text = readFileSync(file, 'utf8')
      // line-accurate reporting so a regression names its spot
      text.split('\n').forEach((line, i) => {
        if (RAW_RE.test(line)) offenders.push(`${rel}:${i + 1}: ${line.trim()}`)
      })
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})
