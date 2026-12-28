// THE EARLY REQUEST (openspec improve-web-performance, ruling R9;
// web-ui-shell "A view's own files are asked for with the document").
//
// A view's files are otherwise asked for only after the shell has run and
// the router has read the address. This build step writes, from the build's
// own graph, which files each address needs, into a small script the
// document loads in its head: it reads the path and adds one link per file,
// at low priority, so the shell's own files go first. The links are the ones
// Vite's preload helper looks for, so a file is asked for once.
//
// Nothing is listed by hand. The addresses and their views are read off the
// router's own table (the `routes` array of src/router/routes.ts); each
// view's files are its chunk's static closure and their stylesheets, less
// what the document already names. A part a view loads late (ruling R6) is a
// dynamic import and stays out. An address the table does not know gets no
// request. A project's flat address asks for the files of the view it is
// replaced with.
//
// A form of the table this step cannot read fails the build: it never drops
// a view in silence. The pins are web/tests/earlyRequest.spec.ts and the
// early-request cells of web-performance.e2e.ts.
import { resolve } from 'node:path'
import type { Plugin, Rollup } from 'vite'
import { bannerFor } from './third-party-notices'

/** an ESTree node, as far as this step reads one */
export interface Node {
  type: string
  [key: string]: unknown
}

export interface RouteEntry {
  /** the full path pattern, as the router composes it */
  path: string
  /** the import specifiers of the views the address renders, parents first */
  imports: string[]
}

const PLUGIN_NAME = 'testorama-early-request'

function refuse(what: string): never {
  throw new Error(`[${PLUGIN_NAME}] ${what}. Teach web/scripts/early-request.ts this form of the route table.`)
}

/** the properties of one route record, by name */
function properties(record: Node): Map<string, Node> {
  if (record.type !== 'ObjectExpression') refuse(`a route record is a ${record.type}, not an object`)
  const found = new Map<string, Node>()
  for (const property of record.properties as Node[]) {
    if (property.type !== 'Property' || property.computed) refuse(`a route record holds a ${property.type}`)
    const key = property.key as Node
    found.set(String(key.type === 'Identifier' ? key.name : key.value), property.value as Node)
  }
  return found
}

function text(node: Node | undefined, what: string): string {
  if (node?.type !== 'Literal' || typeof node.value !== 'string') refuse(`${what} is not a plain string`)
  return node.value
}

/** `() => import('x')` → 'x' */
function imported(component: Node, path: string): string {
  const body = component.type === 'ArrowFunctionExpression' ? (component.body as Node) : undefined
  if (body?.type !== 'ImportExpression') refuse(`the component of ${path} is not () => import('…')`)
  return text(body.source as Node, `the import of ${path}'s component`)
}

function walk(records: Node, parent: string, above: string[], out: RouteEntry[]): void {
  if (records.type !== 'ArrayExpression') refuse(`a route list is a ${records.type}, not an array`)
  for (const record of records.elements as Node[]) {
    const props = properties(record)
    const own = text(props.get('path'), 'a route path')
    const path = own.startsWith('/') ? own : own ? `${parent}/${own}` : parent
    if (props.has('components')) refuse(`${path} names several components`)
    const component = props.get('component')
    const imports = component ? [...above, imported(component, path)] : above
    const children = props.get('children')
    if (!children) {
      // a redirect record renders nothing of its own
      if (component) out.push({ path, imports })
      continue
    }
    walk(children, path, imports, out)
    // a parent is its own address only when no child stands at it
    const taken = (children.elements as Node[]).some((c) => text(properties(c).get('path'), 'a route path') === '')
    if (component && !taken) out.push({ path, imports })
  }
}

/** the router's table, from the parsed module that declares `routes` */
export function routeTable(program: Node): RouteEntry[] {
  for (const statement of program.body as Node[]) {
    const declaration = (statement.type === 'ExportNamedDeclaration' ? statement.declaration : statement) as Node | null
    if (declaration?.type !== 'VariableDeclaration') continue
    for (const declarator of declaration.declarations as Node[]) {
      if ((declarator.id as Node).name !== 'routes') continue
      const out: RouteEntry[] = []
      walk(declarator.init as Node, '', [], out)
      return out
    }
  }
  return refuse('no `routes` array is declared')
}

// THE URL LAW'S TWO FORMS. A project's address stands flat as
// /projects/{p}/… or under its space as /spaces/{space}/projects/{p}/…, and
// with no spaces in the organization the server's own form is the flat one.
// The router answers a flat address with its resolver record first, which
// replaces it with the spaced form, so a flat address is asked for as the
// spaced one. The resolver's own file is left to the shell: asked for early
// it runs while the shell's read of the projects list is under way and reads
// it a second time.
const SPACED = '/spaces/:spaceId/projects/:project'
const FLAT = '/projects/:project'
const RESOLVER = '/projects/:pathMatch(.*)*'

/** the table with each spaced address's flat form beside it */
export function flatForms(table: RouteEntry[]): RouteEntry[] {
  if (!table.some((r) => r.path === RESOLVER)) return table
  const flat = table
    .filter((r) => r.path === SPACED || r.path.startsWith(`${SPACED}/`))
    .map((r) => ({ path: FLAT + r.path.slice(SPACED.length), imports: r.imports }))
  return [...table, ...flat]
}

// a segment's rank, the router's order of preference: a fixed word, then a
// parameter, then an optional one, then the rest of the path. A pattern that
// has ended ranks above an optional tail.
const WORD = 3
const PARAMETER = 2
const ENDED = 1.5
const OPTIONAL = 1
const REST = 0

/** one path pattern as a regular expression's source and its rank, or null
 *  for the catch-all that names no address */
export function pattern(path: string): { source: string; rank: number[] } | null {
  const rank: number[] = []
  let source = ''
  const segments = path.split('/').filter(Boolean)
  for (const [at, segment] of segments.entries()) {
    if (!segment.startsWith(':')) {
      source += '/' + segment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      rank.push(WORD)
      continue
    }
    const parameter = /^:\w+(\(\.\*\)\*|\?)?$/.exec(segment) ?? refuse(`the segment ${segment} of ${path}`)
    if (parameter[1] === '?') {
      source += '(?:/[^/]+)?'
      rank.push(OPTIONAL)
    } else if (parameter[1]) {
      if (at !== segments.length - 1) refuse(`${path} goes on behind its catch-all`)
      if (at === 0) return null
      source += '(?:/.*)?'
      rank.push(REST)
    } else {
      source += '/[^/]+'
      rank.push(PARAMETER)
    }
  }
  return { source: `^${source}/?$`, rank }
}

function preferred(a: number[], b: number[]): number {
  for (let i = 0; i < Math.max(a.length, b.length); i++) {
    const by = (b[i] ?? ENDED) - (a[i] ?? ENDED)
    if (by) return by
  }
  return 0
}

/** the chunks a set of chunks needs before any of them runs */
function closure(start: Rollup.OutputChunk[], chunks: Map<string, Rollup.OutputChunk>): Rollup.OutputChunk[] {
  const seen = new Set<Rollup.OutputChunk>()
  const stack = [...start]
  while (stack.length > 0) {
    const chunk = stack.pop()!
    if (seen.has(chunk)) continue
    seen.add(chunk)
    for (const name of chunk.imports) {
      const next = chunks.get(name)
      if (next) stack.push(next)
    }
  }
  return [...seen]
}

/** the scripts and then the stylesheets of chunks */
function filesOf(chunks: Rollup.OutputChunk[]): string[] {
  const scripts = chunks.map((c) => c.fileName).sort()
  const styles = chunks.flatMap((c) => [...(c.viteMetadata?.importedCss ?? [])]).sort()
  return [...new Set([...scripts, ...styles])]
}

/** the files each view's modules need that the document does not name */
export function viewFiles(bundle: Rollup.OutputBundle, views: string[][]): string[][] {
  const chunks = new Map<string, Rollup.OutputChunk>()
  for (const file of Object.values(bundle)) if (file.type === 'chunk') chunks.set(file.fileName, file)
  const all = [...chunks.values()]
  const shell = new Set(filesOf(closure(all.filter((c) => c.isEntry), chunks)))
  return views.map((ids) => {
    const own = ids.map(
      (id) =>
        all.find((c) => c.facadeModuleId === id) ??
        all.find((c) => c.moduleIds.includes(id)) ??
        refuse(`no chunk holds the view ${id}`),
    )
    return filesOf(closure(own, chunks)).filter((file) => !shell.has(file))
  })
}

/** THE SCRIPT IN THE HEAD: each file once, each address as its pattern and
 *  the numbers of its files, the preferred pattern first */
export function earlyScript(routes: Array<{ path: string; files: string[] }>, base = '/'): string {
  const files = [...new Set(routes.flatMap((r) => r.files))].sort()
  const table = routes
    .flatMap((route) => {
      const read = pattern(route.path)
      return read ? [{ ...read, files: route.files }] : []
    })
    .sort((a, b) => preferred(a.rank, b.rank))
    .map((r) => [r.source, r.files.map((f) => files.indexOf(f))])
  return `;(function (files, routes) {
  for (var i = 0; i < routes.length; i++) {
    if (!new RegExp(routes[i][0], 'i').test(location.pathname)) continue
    routes[i][1].forEach(function (n) {
      var link = document.createElement('link')
      var style = files[n].slice(-4) === '.css'
      link.rel = style ? 'preload' : 'modulepreload'
      if (style) link.as = 'style'
      link.crossOrigin = ''
      link.fetchPriority = 'low'
      link.href = files[n]
      link.setAttribute('data-early', '')
      document.head.appendChild(link)
    })
    return
  }
})(${JSON.stringify(files.map((f) => base + f))}, ${JSON.stringify(table)})
`
}

/** the script's tag, ahead of the shell's own scripts and stylesheets: a
 *  script that stands behind a stylesheet waits for it */
export function addTag(html: string, src: string): string {
  const at = html.search(/<script type="module"|<link rel="(?:modulepreload|stylesheet)"/)
  if (at < 0) refuse('the document names no script of the shell to stand ahead of')
  return `${html.slice(0, at)}<script src="${src}"></script>\n    ${html.slice(at)}`
}

export function earlyRequest(options: { routes: string }): Plugin {
  const table = resolve(options.routes)
  let base = '/'
  let routes: Array<{ path: string; ids: string[] }> = []
  return {
    name: PLUGIN_NAME,
    apply: 'build',
    configResolved(config) {
      base = config.base
      // the patterns are rooted at / and read the whole pathname: under
      // another base no address would match, and every view would go
      // unasked in silence
      if (base !== '/') refuse(`a base other than / (${base}): the patterns read the whole pathname`)
    },
    async transform(code, id) {
      if (resolve(id) !== table) return null
      routes = await Promise.all(
        flatForms(routeTable(this.parse(code) as unknown as Node)).map(async ({ path, imports }) => ({
          path,
          ids: await Promise.all(
            imports.map(async (from) => (await this.resolve(from, id))?.id ?? refuse(`${from} resolves to nothing`)),
          ),
        })),
      )
      return null
    },
    // after every other step: the stylesheets carry their final names, the
    // chunks that held nothing but styles are gone, the document is written
    generateBundle: {
      order: 'post',
      handler(_options, bundle) {
        if (routes.length === 0) refuse(`${options.routes} was not part of the build`)
        const files = viewFiles(
          bundle,
          routes.map((r) => r.ids),
        )
        const source =
          bannerFor() + '\n' + earlyScript(routes.map((r, i) => ({ path: r.path, files: files[i]! })), base)
        const name = this.getFileName(this.emitFile({ type: 'asset', name: 'early.js', source }))
        const html = bundle['index.html']
        if (html?.type !== 'asset') refuse('the build has no index.html')
        html.source = addTag(String(html.source), base + name)
      },
    },
  }
}
