/**

 * THE design-system law scanner (add-design-system S2, DESIGN.md
 * §4.3): the shared scan engine behind `designSystemLaw.spec.ts` (the
 * ratchet over the real tree) and `designSystemLaw.fixtures.spec.ts`
 * (the two-sided honesty test — every law flags a violating fixture
 * and passes a clean one, so a scan that over- or under-matches fails
 * before it gates anyone).
 *
 * Pure functions over a `files` map (path → content): no fs in the
 * laws themselves, so the fixtures spec can feed synthetic pairs.
 * THE GRAMMARS ARE THE SPEC (§4.3's table, the round-2/3 widenings):
 * changing one is a spec change, not a refactor.
 *
 * THE WAIVER (review M5): a matching line with `design-law-ok L<n>:
 * <reason of at least 12 chars>` on the SAME or the PREVIOUS line is
 * waived — counted, never listed; the counts live in the owning
 * slice's `known/<slice>.json` "waivers" key and the test sums them.
 */
import type { LawId } from './laws'

export type Files = Map<string, string>

/** optional context a law may need from its runner. The icon laws read
 *  the pinned package's REAL icon ids — the set of raw ids L24 bans
 *  outside TorIcon.vue — and scan.ts stays a pure module: the runner
 *  imports `allureIcons` from the package and hands the ids in. */
export interface LawContext {
  allureIconIds?: readonly string[]
}

/** a violation entry: file (repo-relative, web/-prefixed) + line */
export interface Violation {
  file: string
  line: number
  text: string
}

/** strip the waiver comment forms (// · /* · <!--) and test the
 *  `design-law-ok L<n>: reason(>=12 chars)` marker */
const WAIVER_RE = /design-law-ok\s+L(\d+)\s*:\s*(.{12,})/

/** ── the CSS block reader (L21/L22, audit cluster 2) ────────────────────
 *  A minimal rule-block parser for `<style>` sections and css files:
 *  strips /* * / comments, then walks balanced braces. It is NOT a css
 *  engine — it sees top-level `selector { body }` pairs plus their
 *  starting line; nested at-rules (media/supports) descend one level
 *  and keep the FULL selector chain (the media wall rides along). */
interface CssBlock {
  selector: string
  body: string
  line: number
}

function cssBlocks(content: string): CssBlock[] {
  const noComments = content.replace(/\/\*[\s\S]*?\*\//g, '')
  const out: CssBlock[] = []
  const stack: { selector: string; body: string; line: number }[] = []
  let buf = ''
  let bufLine = 1
  let line = 1
  for (let i = 0; i < noComments.length; i++) {
    const ch = noComments[i]!
    if (ch === '\n') line++
    if (ch === '{') {
      const selector = buf.trim()
      stack.push({ selector, body: '', line: bufLine })
      buf = ''
      bufLine = line + 1
      continue
    }
    if (ch === '}') {
      const b = stack.pop()
      if (!b) continue
      if (stack.length === 0) out.push({ selector: b.selector, body: b.body, line: b.line })
      else stack[stack.length - 1]!.body += `${b.selector}{${b.body}}`
      buf = ''
      bufLine = line + 1
      continue
    }
    buf += ch
    if (stack.length > 0) stack[stack.length - 1]!.body += ch
  }
  return out
}

/** a selector's compound classes (`.bt-trigger .bt-label:hover` →
 *  ['.bt-trigger', '.bt-label']) — compound containment for L21's
 *  descendant arm; ids/attrs/elements ride along inside their compound */
function selectorCompounds(selector: string): string[] {
  return selector
    .split(',')
    .flatMap((one) => one.split(/\s*[>+~]\s*|\s+/))
    .map((c) => c.trim())
    .filter((c) => c.length > 0 && !c.startsWith('@'))
}

/** L21's template arm: walk a .vue <template> with a tag stack and
 *  collect every STATIC class that sits on a TEXT-BEARING element
 *  matching a fill rule (its own class set contains one of the fill
 *  token sets) or nested inside one — muted is a TEXT tier; icon-only
 *  glyphs (an svg/TorIcon with no words) sit outside a text law. Text
 *  is any non-tag, non-comment run of word characters inside the
 *  element (mustaches `{{ … }}` interpolate words — they count).
 *  Self-closing, void and comment tags handled; :class bindings are
 *  invisible (documented limit — the static class is the mapping
 *  key). */
function templateClassesUnderFill(content: string, fillSets: string[][]): Set<string> {
  const tpl = /<template[^>]*>([\s\S]*)<\/template>/.exec(content)?.[1]
  const under = new Set<string>()
  if (!tpl) return under
  // the open-element stack as PARALLEL arrays (classes / paints-a-fill
  // / bears-words): element state is read and written through indexes,
  // never through object property access
  const stClasses: string[][] = []
  const stFill: boolean[] = []
  const stWords: boolean[] = []
  const tagRe = /<\/?([a-zA-Z][\w-]*)((?:"[^"]*"|'[^']*'|[^>"'])*?)(\/?)>/g
  let last = 0
  for (const m of tpl.matchAll(tagRe)) {
    // the words between the previous tag's close and this tag's open:
    // TEXT content of the current innermost open element
    const between = tpl.slice(last, m.index)
    last = m.index! + m[0]!.length
    if (/\w/.test(between) && stWords.length) stWords[stWords.length - 1] = true
    const raw = m[0]!
    if (raw.startsWith('</')) {
      const classes = stClasses.pop()
      const fill = stFill.pop() ?? false
      const bearsWords = stWords.pop() ?? false
      if (classes) {
        // text bubbles to the parent (an ancestor of words is a
        // words-bearer too)
        if (bearsWords && stWords.length) stWords[stWords.length - 1] = true
        if ((fill || stFill.some(Boolean)) && bearsWords) for (const c of classes) under.add(c)
      }
      continue
    }
    const attrs = m[2] ?? ''
    const classes = [...attrs.matchAll(/(?:^|\s)(?:v-bind:)?class\s*=\s*"([^"]*)"/g)]
      .flatMap((c) => c[1]!.split(/\s+/))
      .filter((c) => c && !c.startsWith('{') && !c.includes('{{'))
    const fill = fillSets.some((tokens) => tokens.every((t) => classes.includes(t)))
    const selfClosing = (m[3] ?? '') === '/' || /^(area|base|br|col|embed|hr|img|input|link|meta|source|track|wbr)$/.test(m[1]!)
    if (selfClosing) {
      // <img>/<input> carry no element children — their alt/value words
      // are exempt from the map (no muted text rule applies to them)
      continue
    }
    stClasses.push(classes)
    stFill.push(fill)
    stWords.push(false)
  }
  return under
}

/** waiver-filter override: `runLaw(law, files, false)` counts EVERY
 *  match (the raw set); the difference against the filtered run is the
 *  EXACT waived count — no duplicated grammars to drift */
let ignoreWaivers = false

function lineIsWaived(lines: string[], idx: number, law: LawId): boolean {
  if (ignoreWaivers) return false
  const lawN = Number(law.slice(1))
  for (const i of [idx, idx - 1]) {
    if (i < 0) continue
    const m = WAIVER_RE.exec(lines[i]!)
    if (m && Number(m[1]) === lawN) return true
  }
  return false
}

/** scan one file's lines with a per-line matcher; returns violations
 *  (waivers filtered by the caller through `withoutWaived`) */
function scanLines(file: string, content: string, law: LawId, match: (line: string) => boolean): Violation[] {
  const out: Violation[] = []
  const lines = content.split('\n')
  lines.forEach((text, i) => {
    if (match(text) && !lineIsWaived(lines, i, law)) out.push({ file, line: i + 1, text: text.trim() })
  })
  return out
}

/** map a law's regex over the whole corpus (per-line) */
function scanRegex(files: Files, law: LawId, re: RegExp, include: (file: string) => boolean): Violation[] {
  const out: Violation[] = []
  for (const [file, content] of files) {
    if (!include(file)) continue
    out.push(...scanLines(file, content, law, (line) => re.test(line)))
  }
  return out
}

/** the web/src-relative path kinds */
const isVue = (f: string) => f.endsWith('.vue')
const isTs = (f: string) => f.endsWith('.ts')
const isCss = (f: string) => f.endsWith('.css')
const src = (f: string) => f.startsWith('web/src/')

// ── the grammars (§4.3's table — the law text, verbatim intent) ──────

/** L2's id-like receiver: `id`, `ids`, `\w+Id`, `\w+_id`, `\w+Ids`,
 *  with an optional `?`/`!` marker before or after an optional
 *  `.value` (a Vue ref unwrap) */
const ID_LIKE = String.raw`(?:id|ids|\w+Id|\w+_id|\w+Ids)`
const VALUE = String.raw`[?!]?(?:(?:\.value)[?!]?)?`
const CUT = String.raw`\.(?:slice|substring|substr)\(\s*0\s*,`

/** L2 direct: `resultId.slice(0, 8)` · `row.caseId?.slice(0,10)` ·
 *  `caseId.value.slice(0, 10)` · `s.defectId!.slice(0, 10)` */
export const L2_DIRECT = new RegExp(String.raw`\b${ID_LIKE}${VALUE}${CUT}`)
/** L2 paren: `(suggestion.defectId || '').slice(0, 10)` ·
 *  `(row?.caseId ?? '').slice(0, 8)` — a dotted path whose segments
 *  may end in optional chaining (`(?:\w+\??\.)*`, round-3 review) */
export const L2_PAREN = new RegExp(
  String.raw`\(\s*(?:\w+\??\.)*${ID_LIKE}${VALUE}\s*(?:\|\||\?\?)\s*['"]{2}\s*\)\s*${CUT}`,
)

// ── the icon laws' readers (L24 / L25) ────────────────────────────────

/** the one file allowed to import the icon packages */
const TOR_ICON_PATH = 'web/src/components/ui/TorIcon.vue'

/** the icon ladder (DESIGN.md §Iconography, the --tor-icon-* tokens) */
const ICON_LADDER = new Set([12, 14, 16, 20, 24])

/** A comment-insensitive view of a source file for the icon laws: the
 *  SAME length as the input (every index and line survives), with the
 *  comments replaced by spaces. `//` and `/* *\/` in script, style and
 *  TypeScript — string- and template-literal-aware, so a URL or an
 *  apostrophe inside a literal never opens a comment — and `<!-- -->`
 *  in a .vue template, where quotes are NOT tracked (an apostrophe in
 *  prose is not a string delimiter). */
export function blankComments(file: string, content: string): string {
  if (!/\.(vue|ts|css)$/.test(file)) return content
  const out = content.split('')
  const blank = (from: number, to: number): void => {
    for (let k = from; k < to && k < out.length; k++) if (out[k] !== '\n') out[k] = ' '
  }
  // a .vue's template block (the first line-start <template> to the last
  // </template>) is HTML; everything else — a .ts / .css file wholly —
  // is script
  let htmlFrom = -1
  let htmlTo = -1
  if (isVue(file)) {
    const m = /(^|\n)<template\b/.exec(content)
    if (m) {
      htmlFrom = m.index + m[0].length - m[1]!.length
      htmlTo = content.lastIndexOf('</template>')
    }
  }
  const scanHtml = (from: number, to: number): void => {
    let i = from
    while (i < to) {
      if (content.startsWith('<!--', i)) {
        const e = content.indexOf('-->', i + 4)
        const end = e === -1 ? to : Math.min(e + 3, to)
        blank(i, end)
        i = end
        continue
      }
      i++
    }
  }
  const scanScript = (from: number, to: number): void => {
    // template literals nest: one brace counter per open literal; the
    // counter at 0 means "inside the literal's text", above 0 "inside
    // one of its ${ } expressions" (where strings and literals nest again)
    const braces: number[] = []
    let i = from
    while (i < to) {
      const c = content[i]
      const d = content[i + 1]
      if (braces.length > 0 && braces[braces.length - 1] === 0) {
        if (c === '\\') i += 2
        else if (c === '`') {
          braces.pop()
          i++
        } else if (c === '$' && d === '{') {
          braces[braces.length - 1] = 1
          i += 2
        } else i++
        continue
      }
      if (c === '/' && d === '/') {
        let e = content.indexOf('\n', i)
        if (e === -1 || e >= to) e = to
        blank(i, e)
        i = e
        continue
      }
      if (c === '/' && d === '*') {
        const e = content.indexOf('*/', i + 2)
        const end = e === -1 ? to : Math.min(e + 2, to)
        blank(i, end)
        i = end
        continue
      }
      if (c === "'" || c === '"') {
        i++
        while (i < to && content[i] !== c && content[i] !== '\n') {
          if (content[i] === '\\') i++
          i++
        }
        i++
        continue
      }
      if (c === '`') {
        braces.push(0)
        i++
        continue
      }
      if (braces.length > 0 && c === '{') {
        braces[braces.length - 1] = braces[braces.length - 1]! + 1
        i++
        continue
      }
      if (braces.length > 0 && c === '}') {
        if (braces[braces.length - 1]! > 0) braces[braces.length - 1] = braces[braces.length - 1]! - 1
        i++
        continue
      }
      i++
    }
  }
  if (htmlFrom >= 0 && htmlTo > htmlFrom) {
    scanScript(0, htmlFrom)
    scanHtml(htmlFrom, htmlTo)
    scanScript(htmlTo, content.length)
  } else {
    scanScript(0, content.length)
  }
  return out.join('')
}

/** the registry's names, read from TorIcon's SOURCE — the component is
 *  the contract, the source is the law; the same two entry regexes
 *  torIconRegistry.spec and glyphLaw.spec pin (the Allure block runs
 *  from `const ALLURE` to `const LUCIDE`, the Lucide block from there
 *  to `const REGISTRY`) */
export function torIconRegistry(files: Files): { names: Set<string>; allure: Set<string> } {
  const source = files.get(TOR_ICON_PATH) ?? ''
  const a = source.indexOf('const ALLURE: Record')
  const l = source.indexOf('const LUCIDE')
  const r = source.indexOf('const REGISTRY')
  const names = new Set<string>()
  const allure = new Set<string>()
  if (a >= 0 && l > a) {
    for (const m of source.slice(a, l).matchAll(/'?(\w[\w-]*)'?:\s*allureIcons\.\w+/g)) {
      names.add(m[1]!)
      allure.add(m[1]!)
    }
  }
  if (l >= 0 && r > l) {
    for (const m of source.slice(l, r).matchAll(/^\s+'?(\w[\w-]*)'?:\s*[A-Z]\w*,?\s*$/gm)) names.add(m[1]!)
  }
  return { names, allure }
}

/** every <TorIcon …> start tag in a comment-free view: the tag's text
 *  and its start index (attribute offsets are relative to it) */
function torIconTags(view: string): { tag: string; at: number }[] {
  const out: { tag: string; at: number }[] = []
  for (const m of view.matchAll(/<TorIcon\b/g)) {
    let i = m.index + m[0].length
    let q: string | null = null
    while (i < view.length) {
      const c = view[i]
      if (q) {
        if (c === q) q = null
      } else if (c === '"' || c === "'") q = c
      else if (c === '>') break
      i++
    }
    out.push({ tag: view.slice(m.index, i + 1), at: m.index })
  }
  return out
}

// ── the laws ─────────────────────────────────────────────────────────

type Law = (files: Files, ctx?: LawContext) => Violation[]

export const LAW_SCANS: Record<LawId, Law> = {
  /** L1 — the id format lives in one file (the citable display prefixes,
   *  the eighth kind DET included: add-js-detector-runtime) */
  L1: (files) =>
    scanRegex(files, 'L1', /\((?:RUN|DFC|CASE|SUG|LNK|CREV|RES|DET)-\$\{/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/entityId.ts'),

  /** L2 — no front cuts (the widened receiver grammar) */
  L2: (files) => {
    const include = (f: string) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/entityId.ts'
    return [...scanRegex(files, 'L2', L2_DIRECT, include), ...scanRegex(files, 'L2', L2_PAREN, include)]
  },

  /** L3 — one clipboard */
  L3: (files) =>
    scanRegex(files, 'L3', /navigator\.clipboard|execCommand\(\s*['"]copy/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/clipboard.ts'),

  /** L4 — one outside-click engine (document AND window, review S-fix) */
  L4: (files) =>
    scanRegex(
      files,
      'L4',
      /(?:document|window)\.addEventListener\(\s*['"](?:click|pointerdown|mousedown|touchstart)['"]/,
      (f) => src(f) && (isVue(f) || isTs(f)) && !f.startsWith('web/src/components/ui/'),
    ),

  /** L5 — the tier law: ui/ imports only from the §2.1 allowlist.
   *  S7's collapse: the §2.4 transitional shelves (the root generics
   *  and the three report generics) are GONE — they relocated into
   *  ui/ — so ANY `@/components/<non-ui>` import is a violation
   *  ("ui/ imports ui/", DESIGN.md §2.1). */
  L5: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!file.startsWith('web/src/components/ui/') || !(isVue(file) || isTs(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        // BOTH import forms: named (`import { X } from …`) and default
        // (`import X from …` — a default import of a banned module is
        // the same tier violation)
        const named = /^\s*import\s+(?:type\s+)?\{([^}]*)\}\s+from\s+['"]([^'"]+)['"]/.exec(text)
        const def = /^\s*import\s+(?:type\s+)?(\w+)\s+from\s+['"]([^'"]+)['"]/.exec(text)
        const m = named ?? def
        if (!m) return
        const names = named ? named[1]!.split(',').map((s) => s.trim().replace(/^type\s+/, '')).filter(Boolean) : [def![1]!]
        const from = m[2]!
        let bad: string | null = null
        if (from === 'vue' || from === 'naive-ui') {
          bad = null
        } else if (from === 'vue-router') {
          const ok = names.every((n) => n === 'RouterLink' || n === 'RouteLocationRaw')
          if (!ok) bad = `vue-router import outside RouterLink/RouteLocationRaw: ${names.join(', ')}`
        } else if (from.startsWith('@/lib/') || from.startsWith('@/styles/')) {
          bad = null
        } else if (from.startsWith('@/components/ui/')) {
          bad = null
        } else if (from.startsWith('@/components/')) {
          bad = `ui/ imports ui/ only (S7 collapse): ${from}`
        } else if (from.startsWith('@/api/') || from.startsWith('@/stores') || from.startsWith('@/views') || from.startsWith('@/router')) {
          bad = `tier violation: ${from}`
        } else if (from.startsWith('@/') || from.startsWith('.') || from.startsWith('../')) {
          bad = `unlisted import: ${from}`
        }
        if (bad && !lineIsWaived(lines, i, 'L5')) out.push({ file, line: i + 1, text: bad })
      })
    }
    return out
  },

  /** L6 — one null mark */
  L6: (files) =>
    scanRegex(files, 'L6', /['"]—['"]/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/format.ts'),

  /** L7 — one tone map (the dead hex fallback form) */
  L7: (files) =>
    scanRegex(files, 'L7', /--tor-status-unstable-text,\s*#/, (f) => src(f) && (isVue(f) || isTs(f) || isCss(f))),

  /** L8 — breakpoints 640 / 1023 only */
  L8: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const m = /@media\s*\(\s*(min-|max-)?width\s*:\s*(\d+(?:\.\d+)?)px/.exec(text)
        if (!m) return
        const n = Number(m[2])
        // 640 and 1023 are the house set; the min-width equivalents of
        // the SAME breakpoints (641, 1024) are the same walls spelled
        // from the other side — allowed
        if (![640, 641, 1023, 1024].includes(n) && !lineIsWaived(lines, i, 'L8')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L9 — the inventory: every ui/<Name>.vue has a section AND a
   *  chapter, STYLEGUIDE.md links it; sections import no api/stores */
  L9: (files) => {
    const out: Violation[] = []
    const styleguide = files.get('web/STYLEGUIDE.md') ?? ''
    for (const file of files.keys()) {
      const m = /^web\/src\/components\/ui\/(\w+)\.vue$/.exec(file)
      if (!m) continue
      const name = m[1]!
      const section = `web/src/views/styleguide/sections/${name}.vue`
      const chapter = `web/styleguide/${name}.md`
      if (!files.has(section)) out.push({ file, line: 1, text: `missing section ${section}` })
      if (!files.has(chapter)) out.push({ file, line: 1, text: `missing chapter ${chapter}` })
      if (!styleguide.includes(`styleguide/${name}.md`)) out.push({ file, line: 1, text: `STYLEGUIDE.md does not link ${chapter}` })
    }
    for (const [file, content] of files) {
      if (!file.startsWith('web/src/views/styleguide/sections/')) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        if (/from\s+['"]@\/(?:api|stores)\//.test(text) && !lineIsWaived(lines, i, 'L9')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L10 — motion through tokens (raw cubic-bezier / raw durations in
   *  transition/animation, outside tokens.css/base.css) */
  L10: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/tokens.css' || file === 'web/src/styles/base.css') continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        if (!/\b(?:transition|animation)\s*:/.test(text)) return
        // strip var(...) tokens: what remains is raw
        const stripped = text.replace(/var\(--[a-z0-9-]+\)/g, 'TOKEN')
        if (/cubic-bezier\(/.test(stripped) || /(?:^|[\s,])(-?\d+(?:\.\d+)?)(ms|s)\b/.test(stripped)) {
          if (!lineIsWaived(lines, i, 'L10')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L11 — no layout animation (`all` included: it silently animates
   *  layout properties added later) */
  L11: (files) => {
    const out: Violation[] = []
    const BANNED = /(?:^|[\s,])(all|width|height|max-height|top|left|right|bottom|inset|margin|padding|grid-template)(?:\s|,|;|$|\))/ 
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const m = /^\s*(?:transition|transition-property|animation)\s*:\s*([^;]+)/.exec(text)
        if (!m) return
        const value = m[1]!.trim()
        // a bare duration means `all`
        if (/^-?\d+(?:\.\d+)?m?s\b/.test(value) || BANNED.test(value.replace(/var\(--[a-z0-9-]+\)/g, 'T'))) {
          if (!lineIsWaived(lines, i, 'L11')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L12 — one keyframe set (base.css) */
  L12: (files) =>
    scanRegex(files, 'L12', /@keyframes\b/, (f) => src(f) && (isVue(f) || isCss(f)) && f !== 'web/src/styles/base.css'),

  /** L13 — the type ladder (weights 400/500/600; tracking tokens or 0) */
  L13: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/tokens.css') continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const w = /font-weight\s*:\s*(\d{3})/.exec(text)
        if (w && !['400', '500', '600'].includes(w[1]!) && !lineIsWaived(lines, i, 'L13')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
        const ls = /letter-spacing\s*:\s*([^;]+)/.exec(text)
        if (ls) {
          const v = ls[1]!.trim()
          const ok = /^var\(--tor-tracking-(?:caps|tight)\)$/.test(v) || /^-?0(?:\.0+)?(?:px|em|rem)?$/.test(v) || v === 'normal'
          if (!ok && !lineIsWaived(lines, i, 'L13')) out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L14 — one focus ring (no focus outline/box-shadow outside
   *  base.css; no .tor-row-on box-shadow outside base.css) */
  L14: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      if (file === 'web/src/styles/base.css') continue
      const lines = content.split('\n')
      let inFocusRule = false
      let inRowOnRule = false
      lines.forEach((text, i) => {
        if (/\{[^}]*$/.test(text) || /\{$/.test(text)) {
          inFocusRule = /:focus(-visible)?\b/.test(text)
          inRowOnRule = /\.tor-row-on/.test(text)
        }
        if (text.includes('}')) {
          inFocusRule = false
          inRowOnRule = false
        }
        const declares = /(?:^|\s)(outline|outline-offset|box-shadow)\s*:/.test(text)
        if (declares && (inFocusRule || (inRowOnRule && /box-shadow\s*:/.test(text))) && !lineIsWaived(lines, i, 'L14')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L15 — one Esc/key owner */
  L15: (files) =>
    scanRegex(
      files,
      'L15',
      /(?:window|document)\.addEventListener\(\s*['"]keydown['"]/,
      (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/components/ui/layers.ts' && f !== 'web/src/components/ui/keys.ts',
    ),

  /** L16 — one modal engine */
  L16: (files) =>
    scanRegex(files, 'L16', /<(?:NModal|NDrawer)\b/, (f) => src(f) && isVue(f) && !f.startsWith('web/src/components/ui/')),

  /** L17 — one containment */
  L17: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isTs(file))) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const trap = /import\s+\{[^}]*useFocusTrap/.test(text)
        const dialog =
          /role="dialog"/.test(text) &&
          !file.startsWith('web/src/components/ui/') &&
          !file.startsWith('web/src/components/entity/')
        if ((trap || dialog) && !lineIsWaived(lines, i, 'L17')) out.push({ file, line: i + 1, text: text.trim() })
      })
    }
    return out
  },

  /** L18 — no native dialogs */
  L18: (files) =>
    scanRegex(files, 'L18', /window\.confirm|\balert\s*\(|\bprompt\s*\(/, (f) => src(f) && (isVue(f) || isTs(f))),

  /** L19 — open state declared (TorSheet/TorFullscreen bind the URL;
   *  TorDialog is transient by type). The attribute may sit on the
   *  tag's own line OR anywhere in its multi-line attribute block —
   *  eslint's first-attribute-linebreak legitimately splits long
   *  tags, and the law's intent (the state is DECLARED on the tag)
   *  never depended on the line layout (audit cluster 2's grammar
   *  clarification; same law, same pin, wider reading). */
  L19: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !isVue(file)) continue
      const lines = content.split('\n')
      lines.forEach((text, i) => {
        const sheet = /^\s*<(TorSheet|TorFullscreen)\b/.exec(text)
        const dialog = /^\s*<TorDialog\b/.test(text)
        if (!sheet && !dialog) return
        // the attribute block: from the tag's line to the closing '>'
        const block = [text]
        for (let j = i + 1; j < lines.length && j <= i + 8; j++) {
          block.push(lines[j]!)
          if (lines[j]!.includes('>')) break
        }
        const attr = block.join('\n')
        if (sheet && !/url-key|route-bound/.test(attr) && !lineIsWaived(lines, i, 'L19')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
        if (dialog && !/transient/.test(attr) && !lineIsWaived(lines, i, 'L19')) {
          out.push({ file, line: i + 1, text: text.trim() })
        }
      })
    }
    return out
  },

  /** L20 — one chrome-off spelling (the flag builder owns the writes) */
  L20: (files) =>
    scanRegex(files, 'L20', /(?:nav|full|zen)\s*:\s*['"](?:0|1)['"]/, (f) => src(f) && (isVue(f) || isTs(f)) && f !== 'web/src/lib/chromeFlags.ts'),

  /** L21 — R0-a THE MUTED-ON-FILL LAW (audit cluster 2, the ruling):
   *  `--color-text-muted` is licensed only on the four-step surface
   *  ramp; a rule that paints a FILL (control-bg*, accent-bg-subtle,
   *  nav-item-bg-active*, status -bg-subtle) and muted text — its own
   *  color in the same block, or a child's color — is a violation. On
   *  a fill, text steps to --color-text-secondary; quietness comes
   *  from weight and size. Three arms, weakest to strongest:
   *    1. same-block: the fill and the muted color in ONE rule;
   *    2. compound-descendant: `.trigger .label` under a `.trigger`
   *       fill rule (the fill selector's LAST compound is the element
   *       that paints);
   *    3. the TEMPLATE arm: a .vue template knows what nests inside
   *       what — a muted rule whose primary class sits on an element
   *       nested inside (or on) an element matching a fill rule (the
   *       file's own rules + the three global sheets) is the ruling's
   *       flat-child case (`.bt-label` under `.bt-trigger`). Static
   *       class attributes only (:class bindings are dynamic — the
   *       first class token of the muted selector's last compound is
   *       the mapping key; documented limit). --color-row-bg-* is NOT
   *       in the ruling's fill list and stays outside the grammar. */
  L21: (files) => {
    const FILL_BG = /background(?:-color)?\s*:\s*[^;]*var\(--color-(?:control-bg[a-z-]*|accent-bg-subtle|nav-item-bg-active[a-z-]*|status-[a-z]+-bg-subtle)\s*\)/
    const MUTED_COLOR = /(?:^|[;{])\s*color\s*:\s*var\(--color-text-muted\)\s*;/
    /** a fill is a fill AT REST: hover/focus/active-conditional fills
     *  are transient states (outside the audit's measured class — a
     *  quarter-second hover wash is a different question than text
     *  LIVING on a fill; recorded as the grammar's line) */
    const CONDITIONAL = /:(?:hover|focus|focus-within|active|visited)\b/    /** one fill rule selector-part → its last compound's class tokens
     *  (`.tor-btn.ghost:hover` → ['tor-btn','ghost']) */
    const fillTokenSets = (selector: string): string[][] =>
      selector
        .split(',')
        .map((one) => {
          const compounds = selectorCompounds(one)
          const last = compounds[compounds.length - 1] ?? ''
          return [...last.matchAll(/\.([a-zA-Z0-9_-]+)/g)].map((m) => m[1]!)
        })
        .filter((tokens) => tokens.length > 0)
    const out: Violation[] = []
    // the GLOBAL sheets' fill classes (base/tokens/detail-chrome)
    const globalFillSets: string[][] = []
      for (const g of ['web/src/styles/base.css', 'web/src/styles/tokens.css', 'web/src/styles/detail-chrome.css']) {
      const content = files.get(g)
      if (!content) continue
      for (const b of cssBlocks(content)) if (FILL_BG.test(b.body) && !CONDITIONAL.test(b.selector)) globalFillSets.push(...fillTokenSets(b.selector))
    }
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const blocks = cssBlocks(content)
      if (!blocks.length) continue
      const lines = content.split('\n')
      // arm 1: same-block
      const ownFillSets: string[][] = []
      for (const b of blocks) {
        if (FILL_BG.test(b.body) && MUTED_COLOR.test(b.body) && !/:disabled|aria-disabled|\.disabled\b/.test(b.selector)) {
          if (!lineIsWaived(lines, b.line, 'L21')) out.push({ file, line: b.line, text: b.selector.trim() })
        }
        if (FILL_BG.test(b.body) && !CONDITIONAL.test(b.selector)) ownFillSets.push(...fillTokenSets(b.selector))
      }
      // arm 2: compound-descendant
      const fillCompounds = new Set<string>()
      for (const b of blocks) {
        if (!FILL_BG.test(b.body) || CONDITIONAL.test(b.selector)) continue
        for (const sel of b.selector.split(',')) {
          const compounds = selectorCompounds(sel)
          const last = compounds[compounds.length - 1]
          if (last) fillCompounds.add(last)
        }
      }
      // arm 3: the template map (vue only) — classes that sit inside
      // (or on) an element matching ANY fill rule
      const classesUnderFill = isVue(file) ? templateClassesUnderFill(content, [...ownFillSets, ...globalFillSets]) : new Set<string>()
      for (const b of blocks) {
        if (!MUTED_COLOR.test(b.body)) continue
        if (lineIsWaived(lines, b.line, 'L21')) continue
        // WCAG-exempt: disabled controls (1.4.3's exception — the
        // disabled grammar stays a zone's own choice)
        if (/:disabled|aria-disabled|\.disabled\b/.test(b.selector)) continue
        if (FILL_BG.test(b.body)) continue // arm 1 already flagged this block
        // the muted block declares its OWN background — the element's
        // fill comes from this block (none/transparent/surface: exempt;
        // a fill: arm 1 already caught it), never from the ancestor's
        if (/(?:^|[;{])\s*background(?:-color)?\s*:/.test(b.body)) continue
        const under = selectorCompounds(b.selector)
        if (under.length >= 2 && under.slice(0, -1).some((a) => fillCompounds.has(a))) {
          out.push({ file, line: b.line, text: `${b.selector.trim()} (muted under a fill rule)` })
          continue
        }
        const primary = under[under.length - 1]?.match(/\.([a-zA-Z0-9_-]+)/)?.[1]
        if (primary && classesUnderFill.has(primary)) {
          out.push({ file, line: b.line, text: `${b.selector.trim()} (muted inside a fill element)` })
        }
      }
    }
    return out
  },

  /** L22 — R0-b THE TEXT-OPACITY BAN (audit cluster 2, the ruling): no
   *  `0 < opacity < 1` on text to make it quieter — quieter text picks
   *  a lower TOKEN. The grammar is text-bearing blocks: the rule must
   *  declare a font-ish property (the `.f em { font-style: normal;
   *  opacity: 0.7 }` pattern class); fully-hidden `opacity: 0` is
   *  presence toggling (motion/hover reveal), not quieter text, and
   *  stays legal; disabled states are WCAG-exempt (selector-level).
   *  Icons and decorative glyphs (no font property in the block) are
   *  outside the text law. */
  L22: (files) => {
    const OPACITY = /(?:^|[;{])\s*opacity\s*:\s*0(?:\.\d+)?\s*;/
    const FONTISH = /(?:^|[;{])\s*(?:font|font-family|font-size|font-weight|font-style|font-variant|line-height|letter-spacing|text-transform)\s*:/
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      const lines = content.split('\n')
      for (const b of cssBlocks(content)) {
        if (!OPACITY.test(b.body)) continue
        if (/opacity\s*:\s*0\s*;/.test(b.body)) continue // fully hidden: presence, not quietness
        if (!FONTISH.test(b.body)) continue
        if (/:disabled|aria-disabled|\.disabled/.test(b.selector)) continue
        if (!lineIsWaived(lines, b.line, 'L22')) out.push({ file, line: b.line, text: b.selector.trim() })
      }
    }
    return out
  },

  /** L23 — the var() hex-fallback ban (audit cluster 2, S-C3 #7): no
   *  `var(--token, #hex)` outside `web/src/styles/` — a fallback hex
   *  HIDES an unbound token (the three `var(--color-status-failed,
   *  #c0392b)` sites rendered raw hex in both themes). styles/ is the
   *  token-definition seam (its fallbacks are the deliberate
   *  cascade-escape hatch, L7's unstable-text shape included). */
  L23: (files) =>
    scanRegex(
      files,
      'L23',
      /var\(\s*--[a-zA-Z0-9-]+\s*,\s*#/,
      (f) => src(f) && !f.startsWith('web/src/styles/') && (isVue(f) || isTs(f) || isCss(f)),
    ),

  /** L24 — ONE ICON PATH (fix-icon-consistency 3.1; the audit's F2:
   *  ~128 `allureIcons.*` references in 28 files rendered through a raw
   *  SvgIcon island and never touched the registry — they skipped the
   *  viewBox repair (three surfaces drew cut off), the pixel sizing and
   *  the stroke rule). The icon packages are imported in
   *  ui/TorIcon.vue ALONE: no `allureIcons.` member, no
   *  `lucide-vue-next` import, and — the same bypass by other spellings,
   *  both found in the wild — no raw Allure icon-id string literal (the
   *  severity table fed `'line-arrows-chevron-up-double'` straight to an
   *  island) and no `SvgIcon` import or island outside the registry.
   *  Allure's COMPONENTS that take an icon id (IconButton, ArrowButton)
   *  stay where they are (allure-parity rule 2) and receive
   *  `torAllureId(name)` from the registry export. The scan runs over a
   *  comment-insensitive view (blankComments): prose may mention any of
   *  these freely, a commented-out bypass is not a bypass. The raw-id
   *  arm reads the `line-*` / `solid-*` ids from the context (the brand
   *  ids — `github`, `draggable` — are plain words and stay outside the
   *  grammar). A template-string arm catches an id ASSEMBLED in a
   *  template literal (`line-${x}` / `solid-${x}`, context-free: the
   *  static head is the tell). What no static scan can catch: an id
   *  FED from data (a variable, a table value, an API field) — only
   *  its literal spelling or its template head is visible here. */
  L24: (files, ctx) => {
    const ids = (ctx?.allureIconIds ?? []).filter((id) => /^(?:line|solid)-/.test(id))
    const RAW_ID = ids.length
      ? new RegExp(`['"\`](?:${ids.map((id) => id.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})['"\`]`)
      : null
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isTs(file)) || file === TOR_ICON_PATH) continue
      const raw = content.split('\n')
      blankComments(file, content)
        .split('\n')
        .forEach((text, i) => {
          if (lineIsWaived(raw, i, 'L24')) return
          const m =
            /\ballureIcons\s*\./.exec(text) ??
            /lucide-vue-next/.exec(text) ??
            /\bSvgIcon\b/.exec(text) ??
            /`(?:line|solid)-[^`]*\$\{/.exec(text) ??
            (RAW_ID ? RAW_ID.exec(text) : null)
          if (m) {
            out.push({
              file,
              line: i + 1,
              text: `${m[0]} — the icon packages are imported in ui/TorIcon.vue alone (render through TorIcon, or torAllureId for an Allure component)`,
            })
          }
        })
    }
    return out
  },

  /** L25 — NAMES RESOLVE, SIZES SIT ON THE LADDER (fix-icon-
   *  consistency 3.2): every literal TorIcon name resolves in the
   *  registry — a static `name="…"`, a string literal in a `:name`
   *  expression (ternary results; comparison operands compare, they do
   *  not render), an `icon:` / `torIcon:` config literal, and every
   *  `torAllureId(…)` literal (which must sit on the ALLURE side — a
   *  Lucide name has no Allure id and would render an empty button).
   *  An unresolved name ships the silent missing-glyph sentinel: that is
   *  exactly how `maximize` drew a dot in two compare headers while
   *  every other gate was green. And every static `:size` is one of the
   *  ladder rungs 12 / 14 / 16 / 20 / 24 (the prop is typed to the
   *  union; the scan names the SITE at the gate). The :size check sees
   *  only a bare static digit (`:size="13"`): a ternary or any other
   *  expression is NOT parsed here (no ternary parser) — vue-tsc
   *  catches an off-union result at the build. The registry is read
   *  from TorIcon's source — the component is the contract, the source
   *  is the law. lib/dashboardCharts.ts is exempt from the `icon:` arm:
   *  its `icon: 'circle'` is an ECharts legend marker shape. */
  L25: (files) => {
    const { names, allure } = torIconRegistry(files)
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isTs(file)) || file === TOR_ICON_PATH) continue
      const raw = content.split('\n')
      const view = blankComments(file, content)
      const lineOf = (idx: number): number => view.slice(0, idx).split('\n').length - 1
      const push = (idx: number, text: string): void => {
        const i = lineOf(idx)
        if (!lineIsWaived(raw, i, 'L25')) out.push({ file, line: i + 1, text })
      }
      const missing = (name: string): boolean => !names.has(name)
      if (isVue(file)) {
        for (const { tag, at } of torIconTags(view)) {
          for (const m of tag.matchAll(/(?<![:\w])name="([^"]*)"/g)) {
            if (missing(m[1]!)) push(at + m.index!, `name="${m[1]}" — not a registry name`)
          }
          const expr = /:name="([^"]*)"/.exec(tag)
          if (expr) {
            // comparison operands are stripped first: `=== 'error'` compares
            const results = expr[1]!.replace(/[=!]==\s*'[^']*'/g, '')
            for (const m of results.matchAll(/'([a-z0-9-]+)'/g)) {
              if (missing(m[1]!)) push(at + expr.index!, `:name="…${m[1]}…" — not a registry name`)
            }
          }
          const size = /:?size="\s*(\d+)\s*"/.exec(tag)
          if (size && !ICON_LADDER.has(Number(size[1]))) {
            push(at + size.index!, `:size="${size[1]}" — off the icon ladder (12 / 14 / 16 / 20 / 24)`)
          }
        }
      }
      for (const m of view.matchAll(/\btorAllureId\(([^()]*)\)/g)) {
        for (const l of m[1]!.matchAll(/'([a-z0-9-]+)'/g)) {
          if (missing(l[1]!)) push(m.index! + l.index!, `torAllureId(…'${l[1]}'…) — not a registry name`)
          else if (!allure.has(l[1]!))
            push(m.index! + l.index!, `torAllureId(…'${l[1]}'…) — a Lucide-side name has no Allure id`)
        }
      }
      if (file !== 'web/src/lib/dashboardCharts.ts') {
        for (const m of view.matchAll(/\b(?:icon|torIcon):\s*["']([a-z0-9-]+)["']/g)) {
          if (missing(m[1]!)) push(m.index!, `${m[0]} — not a registry name`)
        }
      }
    }
    return out
  },
}

/** every law id, in order */
export { LAW_IDS } from './laws'

/** run one law; group violations per file */
export function violationsOf(law: LawId, files: Files, ctx?: LawContext): Map<string, Violation[]> {
  const map = new Map<string, Violation[]>()
  for (const v of LAW_SCANS[law]!(files, ctx)) {
    const list = map.get(v.file) ?? []
    list.push(v)
    map.set(v.file, list)
  }
  return map
}

/** run a law with the waiver filter on (violations) or off (every
 *  raw match) — the exactness mechanism behind the counts */
export function runLaw(law: LawId, files: Files, waiveFilter = true, ctx?: LawContext): Violation[] {
  const prev = ignoreWaivers
  ignoreWaivers = !waiveFilter
  try {
    return LAW_SCANS[law]!(files, ctx)
  } finally {
    ignoreWaivers = prev
  }
}

/** THE exact waived count: every raw match minus the surviving
 *  violations (the same matchers, the same lines — no second grammar) */
export function waivedCountOf(law: LawId, files: Files, ctx?: LawContext): number {
  return runLaw(law, files, false, ctx).length - runLaw(law, files, true, ctx).length
}
