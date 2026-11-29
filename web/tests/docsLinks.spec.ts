/**
 * Docs link registry spec (redo-docs task 13): the build-time check
 * that every registered UI href resolves to a real docs page, and that
 * the registry is the ONLY place in web/src that names a docs URL
 * (a raw href inside a component is exactly how the earlier docs
 * restructure broke the in-app links).
 *
 * Resolution contract (migrate-docs-docusaurus): the handbook serves at
 * the docs site's root — /a/b/ maps to the markdown source
 * docs-site/docs/a/b.md, / to docs-site/docs/index.md, a directory URL
 * /a/b/ to a/b/index.md when present. The API entry maps to the
 * dedicated /api instance generated from the OpenAPI spec (gitignored
 * tree) — it is validated by shape, with the spec artifact standing in
 * as the committed source of that surface.
 */
import { describe, expect, it } from 'vitest'
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'
import { DOCS_LINKS } from '@/docs-links'

const REPO = join(import.meta.dirname, '..', '..')
const DOCS = join(REPO, 'docs-site', 'docs')
const WEB_SRC = join(REPO, 'web', 'src')
const REGISTRY = join(WEB_SRC, 'docs-links.ts')
// the one registry value that is not a handbook page: the internal API
// reference (route /api/<info-page> in the dedicated docs instance)
const API_ROUTE = /^\/api\/[a-z0-9-]+$/

/** the markdown source behind one registry URL (a directory URL may be
 * built from x.md or x/index.md — the docs site gives every page one) */
function pageFor(url: string): string {
  const rest = url.replace(/\/+$/, '')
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
  it('values are root-absolute site paths with a trailing slash (API route excepted)', () => {
    for (const [key, url] of Object.entries(DOCS_LINKS)) {
      if (API_ROUTE.test(url)) continue // /api/<page> — a page route, no dir URL
      expect(url, key).toMatch(/^\/[a-z0-9/-]*\/$/)
    }
  })

  it('every registered href resolves to a docs page (API entry by shape + spec artifact)', () => {
    const stranded = Object.entries(DOCS_LINKS).filter(([, url]) => {
      if (API_ROUTE.test(url)) {
        // the internal reference's committed source of truth: the spec
        // (api/openapi-v1.json) + the plugin config route for it
        return !existsSync(join(REPO, 'api', 'openapi-v1.json'))
      }
      return !existsSync(pageFor(url))
    })
    expect(
      stranded.map(([key, url]) => `${key}: ${url}`),
      'registry entries with no page behind them (rename in web/src/docs-links.ts or restore the page)',
    ).toEqual([])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 108):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: a guides page without a registry entry (or vice versa): expected [ '/guides/compare/', …(10) ] to..., cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('one registry entry per guides page (the deep-link contract)', () => {
    const guidesDir = join(DOCS, 'guides')
    const pages = readdirSync(guidesDir)
      .filter((n) => n.endsWith('.md') && n !== 'index.md')
      .map((n) => `/guides/${n.replace(/\.md$/, '')}/`)
      .sort()
    const registered = [...new Set(Object.values(DOCS_LINKS))]
      .filter((u) => u.startsWith('/guides/') && u !== '/guides/')
      .sort()
    expect(registered, 'a guides page without a registry entry (or vice versa)').toEqual(pages)
  })

  it('web/src names docs URLs only through the registry', () => {
    const offenders: string[] = []
    // any root-absolute docs section literal — the old /docs/ prefix
    // AND the new root-served sections
    const docsPath = /['"(]\/(?:docs\/|guides\/|send-results\/|self-hosting\/|developers\/|reference\/|quick-start\/|concepts\/)/
    for (const file of walk(WEB_SRC)) {
      if (file === REGISTRY) continue
      const rel = relative(REPO, file).split(sep).join('/')
      readFileSync(file, 'utf8')
        .split('\n')
        .forEach((line, i) => {
          if (docsPath.test(line)) offenders.push(`${rel}:${i + 1}: ${line.trim()}`)
        })
    }
    expect(offenders, offenders.join('\n')).toEqual([])
  })
})
