/**
 * THE EARLY REQUEST'S BUILD STEP (openspec improve-web-performance, ruling
 * R9; pins P16 and P24). The addresses and their views are read off the
 * router's own table, the files off the build's own graph.
 *
 * Pins (the mutants they red):
 *  - every address of the real table that renders a view is read, and the
 *    script picks for it the record the router itself matches (a parameter
 *    preferred over a fixed word reds `dashboards/manage`);
 *  - P24 an address the table does not know asks for nothing (a catch-all
 *    taken into the list reds it);
 *  - P16 a small project built through the REAL plugin: every file the list
 *    names is in the build, every static dependency of a view and every
 *    stylesheet of those is in it, nothing the document names and nothing a
 *    view loads late is (one file dropped from the list reds it; a list made
 *    before the stylesheets have their names reds it);
 *  - a form of the table the step cannot read fails the build.
 *
 * The build cells run in Node (no window): Vite's build is Node's.
 *
 * @vitest-environment node
 */
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { afterAll, beforeAll, describe, expect, it } from 'vitest'
import { build, parseAst, transformWithEsbuild } from 'vite'
import { createMemoryHistory, createRouter } from 'vue-router'
import { addTag, earlyRequest, earlyScript, flatForms, routeTable, type Node, type RouteEntry } from '../scripts/early-request'
import { bannerFor } from '../scripts/third-party-notices'
import { routes } from '@/router/routes'

/** the links the script adds at an address: run as the document runs it,
 *  over a location and a document of the cell's own */
function asked(script: string, pathname: string): Array<Record<string, unknown>> {
  const links: Array<Record<string, unknown>> = []
  const document = {
    createElement: () => ({ setAttribute: () => {} }),
    head: { appendChild: (link: Record<string, unknown>) => links.push(link) },
  }
  new Function('location', 'document', script)({ pathname }, document)
  return links
}

const parsed = async (source: string): Promise<Node> =>
  parseAst((await transformWithEsbuild(source, 'routes.ts')).code) as unknown as Node

// ── the real table ─────────────────────────────────────────────────────

/** addresses a pattern matches: the optional part both ways */
function addresses(path: string): string[] {
  const full = path
    .replace(/:\w+\(\.\*\)\*/g, 'one/two')
    .replace(/:\w+\?/g, 'opt')
    .replace(/:(\w+)/g, '$1-1')
  return path.includes('?') ? [full, full.replace(/\/opt$/, '')] : [full]
}

describe('the router\'s own table', () => {
  let table: RouteEntry[]
  let script: string
  const router = createRouter({ history: createMemoryHistory(), routes })
  /** the records that render a view, the catch-all for no address aside */
  const views = router.getRoutes().filter((r) => r.components && r.path !== '/:pathMatch(.*)*')

  beforeAll(async () => {
    table = routeTable(await parsed(readFileSync(resolve(__dirname, '../src/router/routes.ts'), 'utf8')))
    // each address's one "file" is its own pattern, so a link names the choice
    script = earlyScript(table.map((r) => ({ path: r.path, files: [r.path] })), '')
  })

  it('reads every address that renders a view', () => {
    const read = new Set(table.map((r) => r.path))
    expect(views.length, 'the table has views').toBeGreaterThan(20)
    expect(views.map((r) => r.path).filter((p) => !read.has(p))).toEqual([])
    for (const entry of table) expect(entry.imports.length, entry.path).toBeGreaterThan(0)
  })

  it('a child\'s address needs its parents\' views too', () => {
    const board = table.find((r) => r.path.endsWith('/dashboards/:dashboardId'))
    expect(board?.imports).toEqual(['@/views/DashboardsShell.vue', '@/views/DashboardBoardView.vue'])
  })

  it('picks for every address the record the router matches', () => {
    for (const view of views) {
      for (const address of addresses(view.path)) {
        const matched = router.resolve(address).matched.at(-1)!.path
        expect(asked(script, address).map((l) => l.href), address).toEqual([matched])
      }
    }
  })

  it('a project\'s flat address asks for the view it is replaced with, never for the resolver', () => {
    const forms = earlyScript(
      flatForms(table).map((r) => ({ path: r.path, files: r.imports })),
      '',
    )
    const at = (address: string) => asked(forms, address).map((l) => String(l.href)).sort()
    const resolver = '@/views/ProjectSpaceRedirect.vue'
    for (const view of views) {
      if (!view.path.startsWith('/spaces/:spaceId/projects/:project')) continue
      for (const address of addresses(view.path)) {
        const flat = address.replace('/spaces/spaceId-1', '')
        expect(router.resolve(flat).name, flat).toBe('project-space-redirect')
        expect(at(flat), flat).toEqual(at(address))
      }
    }
    expect(at('/projects/p/testruns/r/report')).toEqual(['@/views/TestRunReportView.vue'])
    // what follows the project is unknown: the resolver alone is owed
    expect(at('/projects/p/nowhere')).toEqual([resolver])
  })

  it('takes an address as the router does: any case, a slash behind it', () => {
    expect(asked(script, '/Settings/').map((l) => l.href)).toEqual(['/settings'])
  })

  it('P24: an address the table does not know asks for nothing', () => {
    for (const address of [
      '/nowhere',
      '/spaces/general/projects/demo/nowhere',
      '/spaces/general/projects/demo/testruns/r/report/more/again',
      '/settings/more',
    ]) {
      expect(router.resolve(address).name, address).toBe('not-found')
      expect(asked(script, address), address).toEqual([])
    }
  })

  it('refuses a form it cannot read, and never drops a view in silence', async () => {
    const forms = {
      'a view not asked for lazily': 'export const routes = [{ path: "/a", component: A }]',
      'several components': 'export const routes = [{ path: "/a", components: { x: () => import("./A.js") } }]',
      'a spread of records': 'export const routes = [...more]',
      'a path that is no string': 'export const routes = [{ path: HOME, component: () => import("./A.js") }]',
      'no table': 'export const other = []',
    }
    for (const [what, source] of Object.entries(forms)) {
      const program = await parsed(source)
      expect(() => routeTable(program), what).toThrow(/testorama-early-request/)
    }
    expect(() => earlyScript([{ path: '/a/:id(\\d+)', files: [] }])).toThrow(/testorama-early-request/)
  })

  it('stands its tag ahead of the shell\'s scripts and stylesheets', () => {
    const html = '<head>\n    <script src="/env.js"></script>\n    <link rel="stylesheet" href="/a.css">\n  </head>'
    expect(addTag(html, '/assets/early-1.js')).toBe(
      '<head>\n    <script src="/env.js"></script>\n    <script src="/assets/early-1.js"></script>\n    <link rel="stylesheet" href="/a.css">\n  </head>',
    )
    expect(() => addTag('<head></head>', '/e.js')).toThrow(/testorama-early-request/)
  })
})

// ── P16: the list follows the build ────────────────────────────────────

/** a shell and two views: `a` with a chain of static dependencies, styles and
 *  a late part; `shared` used by both; `base` used by the shell too */
const PROJECT: Record<string, string> = {
  'index.html':
    '<!doctype html><html><head></head><body><script type="module" src="/src/main.js"></script></body></html>',
  'src/main.js': `import { routes } from './routes.js'
import { base } from './base.js'
window.routes = [base, routes]`,
  'src/routes.js': `export const routes = [
  { path: '/a/:id', component: () => import('./a.js') },
  { path: '/b', component: () => import('./b.js') },
  { path: '/projects/:pathMatch(.*)*', component: () => import('./r.js') },
  { path: '/spaces/:spaceId/projects/:project/b', component: () => import('./b.js') },
]`,
  'src/r.js': 'export default () => "resolver-part"',
  'src/base.js': 'export const base = "base-of-all"',
  'src/a.js': `import './a.css'
import { base } from './base.js'
import { shared } from './shared.js'
export default () => ['view-a', base, shared(), import('./late.js')]`,
  'src/a.css': '.a-own { color: red }',
  'src/b.js': `import { shared } from './shared.js'
export default () => ['view-b', shared()]`,
  'src/shared.js': `import './shared.css'
import { deep } from './deep.js'
export const shared = () => ['shared', deep()]`,
  'src/shared.css': '.shared-own { color: blue }',
  'src/deep.js': 'export const deep = () => "deep-part"',
  'src/late.js': `import './late.css'
export const late = "late-part"`,
  'src/late.css': '.late-own { color: green }',
}

interface Out {
  fileName: string
  code?: string
  source?: string | Uint8Array
}

describe('P16: the list follows the build', () => {
  let root: string
  let out: Map<string, string>
  let script: string
  let html: string

  beforeAll(async () => {
    root = mkdtempSync(join(tmpdir(), 'early-request-'))
    for (const [name, text] of Object.entries(PROJECT)) {
      mkdirSync(dirname(join(root, name)), { recursive: true })
      writeFileSync(join(root, name), text)
    }
    const built = await build({
      root,
      configFile: false,
      logLevel: 'silent',
      plugins: [earlyRequest({ routes: join(root, 'src/routes.js') })],
      // a chunk for each module that two others share
      build: { write: false, minify: false },
    })
    const files = (Array.isArray(built) ? built[0]! : built) as unknown as { output: Out[] }
    out = new Map(files.output.map((f) => [f.fileName, String(f.code ?? f.source)]))
    html = out.get('index.html')!
    const src = /<script src="\/(assets\/early-[\w-]+\.js)"><\/script>/.exec(html)?.[1]
    script = out.get(src!)!
  }, 60_000)

  afterAll(() => rmSync(root, { recursive: true, force: true }))

  const listed = (address: string) => asked(script, address).map((l) => String(l.href).slice(1))
  /** the files a chunk's own code imports statically */
  const staticOf = (file: string) =>
    [...out.get(file)!.matchAll(/(?:^|\n)\s*import\s*(?:[^'"()]*?from\s*)?["']\.\/([^"']+)["']/g)].map(
      (m) => `assets/${m[1]}`,
    )
  /** what the document names, and all it imports */
  function shell(): Set<string> {
    const seen = new Set<string>()
    const stack = [...html.matchAll(/(?:src|href)="\/(assets\/[^"]+\.(?:js|css))"/g)]
      .map((m) => m[1]!)
      .filter((f) => !f.startsWith('assets/early-'))
    while (stack.length > 0) {
      const file = stack.pop()!
      if (seen.has(file)) continue
      seen.add(file)
      if (file.endsWith('.js')) stack.push(...staticOf(file))
    }
    return seen
  }
  const holding = (marker: string) => [...out].filter(([name, text]) => !name.startsWith('assets/early-') && text.includes(marker)).map(([name]) => name)

  it('the document names the script, ahead of the shell\'s own', () => {
    expect(script).toContain(bannerFor())
    expect(html.indexOf('assets/early-')).toBeLessThan(html.indexOf('type="module"'))
  })

  it.each(['/a/1', '/b'])('%s: every file named exists, and every static dependency is named', (address) => {
    const files = listed(address)
    expect(files.length).toBeGreaterThan(0)
    expect(files.filter((f) => !out.has(f)), 'named and not built').toEqual([])
    const named = shell()
    const needed = files.filter((f) => f.endsWith('.js')).flatMap(staticOf)
    expect(needed.filter((f) => !files.includes(f) && !named.has(f)), 'needed and not named').toEqual([])
    expect(files.filter((f) => named.has(f)), 'the document names it already').toEqual([])
  })

  it('a view\'s own code, its shared parts and their styles; no late part', () => {
    const files = listed('/a/1')
    for (const marker of ['view-a', 'view-b', 'base-of-all', 'deep-part', '.a-own', '.shared-own', '"late-part"', '.late-own']) {
      expect(holding(marker), marker).toHaveLength(1)
    }
    for (const marker of ['view-a', 'deep-part', '.a-own', '.shared-own']) expect(files, marker).toContain(holding(marker)[0])
    expect(listed('/b'), 'view-b').toContain(holding('view-b')[0])
    for (const marker of ['base-of-all', '"late-part"', '.late-own']) expect(files, marker).not.toContain(holding(marker)[0])
    expect(listed('/b'), 'the other view takes the shared parts, never the first one\'s own').not.toContain(holding('.a-own')[0])
  })

  it('a flat project address is built with the view\'s files, the resolver left to the shell', () => {
    expect(listed('/projects/p/b')).toEqual(listed('/spaces/general/projects/p/b'))
    expect(listed('/projects/p/b')).not.toContain(holding('resolver-part')[0])
    expect(listed('/projects/p/elsewhere')).toContain(holding('resolver-part')[0])
  })

  it('a link says what it is: a module ahead of time, a stylesheet held, both behind the shell\'s', () => {
    for (const link of asked(script, '/a/1')) {
      const style = String(link.href).endsWith('.css')
      expect(link).toMatchObject({ rel: style ? 'preload' : 'modulepreload', fetchPriority: 'low', crossOrigin: '' })
      expect(link.as).toBe(style ? 'style' : undefined)
    }
  })
})
