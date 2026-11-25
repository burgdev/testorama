// fix-mobile-report-regressions W6-1 / W7-1: an unclosed `.tor-tree-reveal`
// block in tokens.css once swallowed every root token below it (the live
// dot's pulse, the chart segments → the BLACK fills in light, the whole
// filter geometry). The class keeps exactly its two overrides; the roots
// live in :root.
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const css = readFileSync(join(__dirname, '../src/styles/tokens.css'), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')

describe('tokens.css root tokens stay on :root', () => {
  it('.tor-tree-reveal holds only its two overrides', () => {
    const start = css.indexOf('.tor-tree-reveal {')
    const body = css.slice(start, css.indexOf('}', start))
    expect(body).toContain('--tor-shift: var(--tor-shift-tree)')
    expect(body).toContain('--tor-scale-pop: 0.98')
    expect(body).not.toContain('--tor-live-pulse')
    expect(body).not.toContain('--tor-seg-failed')
    expect(body).not.toContain('--tor-filter-gap')
  })

  it('the live pulse, the chart segments and the filter geometry are root-defined', () => {
    // balanced braces: every block closes, so a later token cannot be nested
    const open = (css.match(/{/g) ?? []).length
    const close = (css.match(/}/g) ?? []).length
    expect(open).toBe(close)
    const rootBlocks = [...css.matchAll(/:root\s*{([^}]*)}/g)].map((m) => m[1]).join('\n')
    for (const t of ['--tor-live-pulse', '--tor-seg-failed', '--tor-seg-broken', '--tor-filter-gap', '--tor-filter-token-h']) {
      expect(rootBlocks, t).toContain(t + ':')
    }
  })
})
