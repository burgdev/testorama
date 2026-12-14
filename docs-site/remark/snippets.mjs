/**
 * remark-snippets — the Zensical → Docusaurus migration compat layer.
 *
 * The docs pages embed content from real repo files through pymdownx
 * snippet syntax (`--8<-- "path"` / `--8<-- "path:section"`) and the
 * include-markdown tag (`{% include "path" %}`), both resolved by the
 * old Zensical build. Docusaurus has no equivalent, so this remark
 * plugin implements the same contract inside the MDX pipeline and the
 * pages keep their snippet lines verbatim (no content rewrites).
 *
 * Three carriers, one contract:
 *
 *   1. FENCED (the examples embeds): a code fence whose entire value is
 *      one snippet line — the author's fence language wins, the file
 *      (or its `[start:id]`…`[end:id]` section) provides the content:
 *
 *        ```yaml
 *        --8<-- "examples/ci/github-actions.yml:upload"
 *        ```
 *
 *   2. MDX-COMMENT (bare markdown includes): MDX parses a raw `<--` as
 *      JSX during parse — before any remark plugin runs — so a bare
 *      snippet line rides an MDX comment expression instead:
 *
 *        {/* --8<-- ".generated/docs-cli/cli.md" *\/}
 *
 *   3. Plain paragraph (legacy forms that survive MDX parse, kept for
 *      included markdown that itself carries snippet lines):
 *      `--8<-- "path"` and `{% include "path" %}` paragraphs.
 *
 * Path resolution order (the zensical.toml `base_path = ["..", "."]`
 * equivalent): the including file's directory, the site directory
 * (docs-site/), then the repository root — so repo-root references
 * like examples/… and changelogs/… work from any page depth.
 *
 * Strictness mirrors the old build: a missing file or an unknown
 * section marker FAILS the build (zensical's check_paths equivalent),
 * never silently drops the include.
 */
import fs from 'node:fs'
import path from 'node:path'
import { unified } from 'unified'
import remarkParse from 'remark-parse'

const SNIPPET_RE = /^--8<-- "(.+?)"$/
const INCLUDE_RE = /^\{%\s*include(?:-markdown)?\s+"(.+?)"\s*%\}$/
// the MDX-comment carrier: a raw --8<-- line outside a code fence can
// never reach a remark plugin (MDX parses `<--` as JSX during parse),
// so bare includes ride {/* ... */}
const SNIPPET_COMMENT_RE = /^\/\*\s*--8<-- "(.+?)"\s*\*\/$/
const SECTION_START_RE = /--8<--\s*\[start:([^\]]+)\]/
const SECTION_END_RE = /--8<--\s*\[end:([^\]]+)\]/

const LANG_BY_EXT = {
  '.go': 'go',
  '.py': 'python',
  '.sh': 'bash',
  '.bash': 'bash',
  '.zsh': 'bash',
  '.toml': 'toml',
  '.yaml': 'yaml',
  '.yml': 'yaml',
  '.json': 'json',
  '.xml': 'xml',
  '.sql': 'sql',
  '.ts': 'ts',
  '.tsx': 'tsx',
  '.js': 'js',
  '.mjs': 'js',
  '.cjs': 'js',
  '.md': 'markdown',
  '.mdx': 'mdx',
  '.cfg': 'ini',
  '.ini': 'ini',
  '.env': 'ini',
  '.conf': 'nginx',
  '.dockerfile': 'docker',
  '.jenkinsfile': 'groovy',
  '.gradle': 'groovy',
}

/** Extract one named section (the `--8<-- [start:id]` … `[end:id]` window). */
function extractSection(text, section) {
  const lines = text.split(/\r?\n/)
  const start = lines.findIndex((l) => SECTION_START_RE.test(l) && l.match(SECTION_START_RE)[1] === section)
  if (start === -1) return null
  const endRel = lines
    .slice(start + 1)
    .findIndex((l) => SECTION_END_RE.test(l) && l.match(SECTION_END_RE)[1] === section)
  const end = endRel === -1 ? lines.length : start + 1 + endRel
  return lines.slice(start + 1, end).join('\n').replace(/\n+$/, '')
}

function langFor(file) {
  const ext = path.extname(file).toLowerCase()
  if (LANG_BY_EXT[ext]) return LANG_BY_EXT[ext]
  const base = path.basename(file).toLowerCase()
  if (base === 'jenkinsfile') return 'groovy'
  if (base.startsWith('dockerfile')) return 'docker'
  return 'text'
}

function isMarkdown(file) {
  return /\.(md|mdx|markdown)$/i.test(file)
}

/** Resolve a snippet path against the base list; returns absolute or null. */
function resolvePath(ref, bases) {
  if (path.isAbsolute(ref)) return fs.existsSync(ref) ? ref : null
  for (const base of bases) {
    const candidate = path.resolve(base, ref)
    if (fs.existsSync(candidate)) return candidate
  }
  return null
}

/** Split a snippet ref into [path, section] (sections only for non-markdown). */
function splitRef(ref) {
  return ref.includes(':') && !isMarkdown(ref) ? ref.split(/:(?=[^/]+$)/) : [ref]
}

function missingError(rawPath, file) {
  return new Error(
    `remark-snippets: "${rawPath}" (from ${file?.path ?? '<markdown>'}) does not exist — snippet paths resolve against the page dir, docs-site/, and the repo root`,
  )
}

/** The snippet's code content: whole file or one named section. */
function snippetBody(resolvedPath, rawPath, section, file) {
  const content = fs.readFileSync(resolvedPath, 'utf8')
  if (!section) return content.replace(/\n+$/, '')
  const extracted = extractSection(content, section)
  if (extracted === null) {
    throw new Error(
      `remark-snippets: section "${section}" not found in ${rawPath} (from ${file?.path ?? '<markdown>'})`,
    )
  }
  return extracted
}

/**
 * @param {{baseDirs?: string[]}} [options]
 */
function snippetPlugin(options = {}) {
  const bases = options.baseDirs ?? []
  const parser = unified().use(remarkParse)

  const transform = (node, file) => {
    if (!node || !Array.isArray(node.children)) return
    const pageBases = file?.path ? [path.dirname(file.path), ...bases] : bases
    for (let i = 0; i < node.children.length; i++) {
      const child = node.children[i]
      // recurse first so nested containers (lists, quotes) also convert
      transform(child, file)

      // (1) fenced: the whole fence value is one snippet line — keep the
      // author's fence language, swap in the file/section content
      if (child.type === 'code' && typeof child.value === 'string') {
        const fenced = child.value.trim().match(SNIPPET_RE)
        if (fenced) {
          const [rawPath, section] = splitRef(fenced[1])
          const resolved = resolvePath(rawPath, pageBases)
          if (!resolved) throw missingError(rawPath, file)
          if (isMarkdown(resolved)) throw new Error(
            `remark-snippets: fenced snippet "${rawPath}" (from ${file?.path ?? '<markdown>'}) is Markdown — embed it with the {/* --8<-- ... */} carrier instead`,
          )
          child.value = snippetBody(resolved, rawPath, section, file)
          continue
        }
      }

      // the snippet ref, from the MDX-comment carrier or a legacy paragraph
      let ref = null
      if (child.type === 'mdxFlowExpression' && typeof child.value === 'string') {
        const commented = child.value.trim().match(SNIPPET_COMMENT_RE)
        if (commented) ref = commented[1]
      }
      if (ref === null) {
        if (child.type !== 'paragraph' || child.children?.length !== 1) continue
        const text = child.children[0]
        if (!text || text.type !== 'text') continue
        const value = text.value.trim()
        const snippetMatch = value.match(SNIPPET_RE)
        const includeMatch = value.match(INCLUDE_RE)
        if (!snippetMatch && !includeMatch) continue
        ref = (snippetMatch ?? includeMatch)[1]
      }

      const [rawPath, section] = splitRef(ref)
      const resolved = resolvePath(rawPath, pageBases)
      if (!resolved) throw missingError(rawPath, file)
      const content = fs.readFileSync(resolved, 'utf8')
      if (isMarkdown(resolved)) {
        // markdown include: re-parse and splice (recursing into nested
        // snippet lines of the included tree). MDX has no raw html
        // nodes: comment nodes drop (provenance noise), any other raw
        // html degrades to literal text so the splice stays MDX-safe.
        const subTree = parser.parse(content === '' ? '\n' : content)
        const sanitize = (nodes) =>
          nodes.flatMap((n) => {
            if (n.type === 'html') {
              if (n.value.trim().startsWith('<!--')) return []
              return [{ type: 'paragraph', children: [{ type: 'text', value: n.value }] }]
            }
            if (Array.isArray(n.children)) n.children = sanitize(n.children)
            return [n]
          })
        subTree.children = sanitize(subTree.children)
        transform(subTree, file)
        node.children.splice(i, 1, ...subTree.children.filter((n) => n.type !== 'yaml'))
      } else {
        node.children[i] = {
          type: 'code',
          lang: langFor(resolved),
          value: snippetBody(resolved, rawPath, section, file),
        }
      }
    }
  }

  return transform
}

export default snippetPlugin
