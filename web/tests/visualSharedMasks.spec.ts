/**
 * THE SHARED MASKS of the visual suite (fix-micro-2026-12-05, the
 * anatomy closeout's R2): the nav's build line and Settings' UI build
 * stamp read the build's sha and time, which change with every build
 * (`scripts/gen-web-buildinfo.sh`), so every baseline that showed the
 * rail's tail paid a diff on each rebuild: under the 0.001 threshold
 * on most cells, a latent red on any. Both regions are masked by their
 * testids in `visual/helpers.ts`, beside the live dots.
 *
 * The pins: the shared list names the two testids; and every testid a
 * mask names is one the source still renders (a renamed testid leaves
 * a mask matching nothing: the stamp would ride unmasked into the
 * baselines again, silently).
 */
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'
import { SHARED_MASKS } from './visual/helpers'

const webRoot = join(import.meta.dirname, '..')

/** every `data-testid="…"` literal under web/src (vue, ts): the testids
 *  the source renders, statically */
function renderedTestids(): Set<string> {
  const out = new Set<string>()
  const walk = (dir: string): void => {
    for (const name of readdirSync(dir)) {
      const full = join(dir, name)
      if (name.endsWith('.vue') || name.endsWith('.ts')) {
        const rel = relative(webRoot, full)
        if (!rel.startsWith('src/')) continue
        for (const m of readFileSync(full, 'utf8').matchAll(/(?:^|\s)(?:data-testid|testid)="([\w-]+)"/g)) out.add(m[1]!)
        continue
      }
      try {
        walk(full)
      } catch {
        /* not a directory */
      }
    }
  }
  walk(join(webRoot, 'src'))
  return out
}

describe('the visual suite masks the build stamp (fix-micro-2026-12-05)', () => {
  it('SHARED_MASKS names the nav build line and Settings’ UI build stamp by their testids, beside the live dots', () => {
    expect(SHARED_MASKS).toContain('.tor-live-dot')
    expect(SHARED_MASKS).toContain('[data-testid="nav-info-text"]')
    expect(SHARED_MASKS).toContain('[data-testid="about-ui-build"]')
  })

  it('every testid a shared mask names is one the source renders (a renamed testid leaves an empty mask: red here, never a silent unmasked stamp)', () => {
    const rendered = renderedTestids()
    expect(rendered.size).toBeGreaterThan(100)
    for (const mask of SHARED_MASKS) {
      const m = /^\[data-testid="([\w-]+)"\]$/.exec(mask)
      if (!m) continue
      expect(rendered, `${mask} names a testid no file under web/src renders`).toContain(m[1]!)
    }
    // the two sites the masks are for, by file
    const nav = readFileSync(join(webRoot, 'src', 'components', 'nav', 'NavInfoItem.vue'), 'utf8')
    const settings = readFileSync(join(webRoot, 'src', 'views', 'SettingsView.vue'), 'utf8')
    expect(nav).toContain('data-testid="nav-info-text"')
    expect(settings).toContain('data-testid="about-ui-build"')
  })
})
