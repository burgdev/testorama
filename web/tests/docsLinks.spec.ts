/**
 * Docs link registry spec (redo-docs task 13): the build-time check
 * that every registered UI href resolves to a real docs page, and that
 * the registry is the ONLY place in web/src that names a docs URL
 * (a raw href inside a component is exactly how the earlier docs
 * restructure broke the in-app links).
 *
 * THE ORIGIN (fix-in-app-docs-links-origin): the registry's values are
 * site paths of the docs deployment, which lives on ANOTHER origin than
 * the app; a value bound as an href resolves against the app's own origin
 * (the owner's 404 of Dec 22). So the module carries one base
 * (DOCS_BASE_URL, pinned here against the docs deployment's own config,
 * read offline: no pin touches the network) and one resolver (docsHref,
 * the only door: P2 below), and the walk below forbids the identifier
 * DOCS_LINKS outside the registry module (P4) with the module's runtime
 * export list pinned beside it. P5 is the shape cell, renamed: the values
 * STAY site paths (the deep-link contract holds page for page).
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
import ts from 'typescript'
import { DOCS_BASE_URL, DOCS_LINKS, docsHref, type DocsLinkKey } from '@/docs-links'
import * as registry from '@/docs-links'

const REPO = join(import.meta.dirname, '..', '..')
const DOCS = join(REPO, 'docs-site', 'docs')
const WEB_SRC = join(REPO, 'web', 'src')
const REGISTRY = join(WEB_SRC, 'docs-links.ts')
const DOCS_CONFIG = join(REPO, 'docs-site', 'docusaurus.config.ts')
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

/** The docs deployment's `url` and `baseUrl` as its config declares them,
 * read offline through the TypeScript parser: the ONE object literal whose
 * direct properties carry BOTH a string-literal `url` and a string-literal
 * `baseUrl`. That rule picks the deploy config's top-level pair alone: the
 * OpenAPI plugin's `baseUrl` sits under `plugins` with no `url` beside it,
 * and the per-version one `apiVersions()` builds is a template literal. */
function deploymentLiterals(): { found: number; url: string; baseUrl: string } {
  const source = ts.createSourceFile('docusaurus.config.ts', readFileSync(DOCS_CONFIG, 'utf8'), ts.ScriptTarget.Latest, true)
  const picks: { url: string; baseUrl: string }[] = []
  const visit = (node: ts.Node): void => {
    if (ts.isObjectLiteralExpression(node)) {
      const lit: Record<string, string> = {}
      for (const prop of node.properties) {
        if (!ts.isPropertyAssignment(prop) || !ts.isStringLiteral(prop.initializer)) continue
        const name = prop.name.getText(source).replace(/^['"]|['"]$/g, '')
        if (name === 'url' || name === 'baseUrl') lit[name] = prop.initializer.text
      }
      if (lit.url !== undefined && lit.baseUrl !== undefined) picks.push({ url: lit.url, baseUrl: lit.baseUrl })
    }
    ts.forEachChild(node, visit)
  }
  visit(source)
  return { found: picks.length, url: picks[0]?.url ?? '', baseUrl: picks[0]?.baseUrl ?? '' }
}

describe('docs link registry (redo-docs task 13)', () => {
  it('values are site-relative paths under the docs base, with a trailing slash (API route excepted)', () => {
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

  it('one registry entry per guides page (the deep-link contract)', () => {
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

describe('the docs origin (fix-in-app-docs-links-origin)', () => {
  it('the resolver answers an absolute https URL under the docs base for every key, the site path whole', () => {
    const keys = Object.keys(DOCS_LINKS) as DocsLinkKey[]
    expect(keys.length).toBeGreaterThan(0)
    for (const key of keys) {
      const href = docsHref(key)
      expect(href, key).toMatch(/^https:\/\//)
      expect(href.startsWith(DOCS_BASE_URL), `${key}: starts with the base`).toBe(true)
      const u = new URL(href)
      expect(u.protocol, key).toBe('https:')
      // the deployment's own base path (the config's baseUrl)
      expect(u.pathname, key).toMatch(/^\/testorama\//)
      // the site path carried whole, after the base: base + path
      expect(href, `${key}: the base joined to the site path`).toBe(DOCS_BASE_URL + DOCS_LINKS[key].slice(1))
      expect(u.hash, `${key}: no anchor unless one is given`).toBe('')
    }
    // the three surfaces' URLs, by literal (the pin's own words, never the module's)
    expect(docsHref('myTokensMcp')).toBe('https://burgdev.github.io/testorama/developers/mcp/')
    expect(docsHref('sendResultsCli')).toBe('https://burgdev.github.io/testorama/send-results/cli/')
    expect(docsHref('jsDetectors')).toBe('https://burgdev.github.io/testorama/guides/js-detectors/')
  })

  it('the resolver appends the anchor after a # only when one is given', () => {
    expect(docsHref('jsDetectors', 'add-the-detector-to-a-policy')).toBe('https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy')
    expect(docsHref('jsDetectors', 'x')).toMatch(/#x$/)
    expect(docsHref('jsDetectors')).not.toContain('#')
  })

  it('the resolver throws on a key the registry does not carry (never an href ending in undefined)', () => {
    // the resolver's OWN throw: its message names the key (a missing resolver
    // throws a TypeError that names no key: red here too)
    expect(() => docsHref('nope' as DocsLinkKey)).toThrow(/nope/)
    expect(() => docsHref('myTokens MCP' as DocsLinkKey)).toThrow(/myTokens MCP/)
  })

  it('the base equals the docs deployment\'s url joined to its baseUrl, read offline from its config', () => {
    const config = deploymentLiterals()
    expect(config.found, 'exactly one object literal in docs-site/docusaurus.config.ts carries both a url and a baseUrl string literal').toBe(1)
    expect(DOCS_BASE_URL).toBe(`${config.url}${config.baseUrl}`)
    expect(DOCS_BASE_URL).toMatch(/^https:\/\/burgdev\.github\.io\/testorama\/$/)
  })

  it('the identifier DOCS_LINKS appears in no file under web/src outside the registry module', () => {
    // THE WALK IS LEXICAL, and its blind spots are stated in the spec:
    // (i) a value re-exported from the registry module under another name
    // (closed at rest by the export-list pin below); (ii) a dynamic or
    // aliased access (import * as docs, a destructured alias, a string
    // index through import()): each spells the identifier and is caught;
    // (iii) a path built by concatenation in a section the literal walk
    // above does not list. Neither walk reads a template's semantics.
    const offenders: string[] = []
    for (const file of walk(WEB_SRC)) {
      if (file === REGISTRY) continue
      const rel = relative(REPO, file).split(sep).join('/')
      readFileSync(file, 'utf8')
        .split('\n')
        .forEach((line, i) => {
          if (/\bDOCS_LINKS\b/.test(line)) offenders.push(`${rel}:${i + 1}: ${line.trim()}`)
        })
    }
    expect(offenders, `DOCS_LINKS outside web/src/docs-links.ts (a surface names its key to docsHref, never the value):\n${offenders.join('\n')}`).toEqual([])
  })

  it('the registry module exports exactly DOCS_BASE_URL, DOCS_LINKS and docsHref at runtime (a value leaves under no other name)', () => {
    // a type export (DocsLinkKey) is erased: no runtime name
    expect(Object.keys(registry).sort()).toEqual(['DOCS_BASE_URL', 'DOCS_LINKS', 'docsHref'])
  })
})
