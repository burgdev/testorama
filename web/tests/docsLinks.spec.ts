/**
 * Docs link registry spec (redo-docs task 13): the build-time check
 * that every registered UI href resolves to a real docs page, and that
 * the registry is the ONLY place in web/src that names a /docs/ URL
 * (a raw href inside a component is exactly how the earlier docs
 * restructure broke the in-app links).
 *
 * Resolution contract: /docs/a/b/ maps to the markdown source
 * docs/a/b.md, /docs/ to docs/index.md. The committed include wrappers
 * stand in for the gitignored generated pages (reference/api/*), so a
 * clean checkout resolves the full registry without a docs build.
 */
import { describe, expect, it } from 'vitest'
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'
import { DOCS_LINKS } from '@/docs-links'

const REPO = join(import.meta.dirname, '..', '..')
const DOCS = join(REPO, 'docs')
const WEB_SRC = join(REPO, 'web', 'src')
const REGISTRY = join(WEB_SRC, 'docs-links.ts')

/** the markdown source behind one registry URL (a directory URL may be
 * built from x.md or x/index.md — zensical gives every page one) */
function pageFor(url: string): string {
  const rest = url.slice('/docs'.length).replace(/\/+$/, '')
  if (rest === '') return join(DOCS, 'index.md')
  const asIndex = join(DOCS, rest, 'index.md')
  return existsSync(asIndex) ? asIndex : join(DOCS, rest + '.md')
}

function walk(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walk(p))
    else out.push(p)
  }
  return out
}

describe('docs link registry (redo-docs task 13)', () => {
  it('values are root-absolute /docs/ paths, trailing slash, no query or hash', () => {
    for (const [key, url] of Object.entries(DOCS_LINKS)) {
      expect(url, key).toMatch(/^\/docs\/[a-z0-9/-]*\/$/)
    }
  })

  it('every registered href resolves to a docs page', () => {
    const stranded = Object.entries(DOCS_LINKS).filter(
      ([, url]) => !existsSync(pageFor(url)),
    )
    expect(
      stranded.map(([key, url]) => `${key}: ${url}`),
      'registry entries with no page behind them (rename in web/src/docs-links.ts or restore the page)',
    ).toEqual([])
  })

  it('one registry entry per guides page (the deep-link contract)', () => {
    const guidesDir = join(DOCS, 'guides')
    const pages = readdirSync(guidesDir)
      .filter((n) => n.endsWith('.md') && n !== 'index.md')
      .map((n) => `/docs/guides/${n.replace(/\.md$/, '')}/`)
      .sort()
    const registered = [...new Set(Object.values(DOCS_LINKS))]
      .filter((u) => u.startsWith('/docs/guides/') && u !== '/docs/guides/')
      .sort()
    expect(registered, 'a guides page without a registry entry (or vice versa)').toEqual(pages)
  })

  it('web/src names /docs/ URLs only through the registry', () => {
    const offenders: string[] = []
    for (const file of walk(WEB_SRC)) {
      if (file === REGISTRY) continue
      const rel = relative(REPO, file).split(sep).join('/')
      readFileSync(file, 'utf8')
        .split('\n')
        .forEach((line, i) => {
          if (line.includes('/docs/')) offenders.push(`${rel}:${i + 1}: ${line.trim()}`)
        })
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})
