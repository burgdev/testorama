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
import type { AnatomyLawId, LawId } from './laws'
import type { MigratedView } from './migratedViews'
import { L27_LICENSED_FILES, L28_LICENSED_FILES, L32_LICENSED_FILES, L36_LICENSED_FILES } from './migratedViews'

export type Files = Map<string, string>

/** optional context a law may need from its runner. The icon laws read
 *  the pinned package's REAL icon ids — the set of raw ids L24 bans
 *  outside TorIcon.vue — and scan.ts stays a pure module: the runner
 *  imports `allureIcons` from the package and hands the ids in. */
export interface LawContext {
  allureIconIds?: readonly string[]
  /** the reach's shape, for the anatomy laws (L26 to L36) */
  anatomy?: AnatomyContext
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
 *  BLANKS /* * / comments (G6, fix-l21-scanner-class-fills: every
 *  character but the newline becomes a space, so every line stays the
 *  file’s own — the anatomy’s cssRules shape), then walks balanced
 *  braces. It is NOT a css engine — it sees top-level `selector { body }`
 *  pairs plus their starting line; nested at-rules (media/supports)
 *  descend one level and keep the FULL selector chain (the media wall
 *  rides along). A rule’s line is its selector’s FIRST character, never
 *  the blank line a previous rule closed on: a violation names the
 *  file’s line, and the waiver is read there (L21, L22). */
interface CssBlock {
  selector: string
  body: string
  line: number
}

function cssBlocks(content: string): CssBlock[] {
  const noComments = content.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))
  const out: CssBlock[] = []
  const stack: { selector: string; body: string; line: number }[] = []
  let buf = ''
  let bufLine = 1
  let line = 1
  // the rule’s line is its selector’s first character: set once per
  // buffer, at the first character that is not whitespace
  let started = false
  for (let i = 0; i < noComments.length; i++) {
    const ch = noComments[i]!
    if (ch === '\n') line++
    if (ch === '{') {
      const selector = buf.trim()
      stack.push({ selector, body: '', line: bufLine })
      buf = ''
      started = false
      continue
    }
    if (ch === '}') {
      const b = stack.pop()
      if (!b) continue
      if (stack.length === 0) out.push({ selector: b.selector, body: b.body, line: b.line })
      else stack[stack.length - 1]!.body += `${b.selector}{${b.body}}`
      buf = ''
      started = false
      continue
    }
    buf += ch
    if (!started && !/\s/.test(ch)) {
      started = true
      bufLine = line
    }
    if (stack.length > 0) stack[stack.length - 1]!.body += ch
  }
  return out
}

/** L21 and L22’s rules of a file (G6, fix-l21-scanner-class-fills): a
 *  .css file whole, a .vue’s `<style>` sections ALONE — never the braces
 *  of its template or its script (a `:class` object is no rule, and the
 *  first rule of a section is read by its own selector, never by the
 *  text standing above the style) — each dated in the file’s own lines.
 *  The anatomy’s `styleRules` shape over cssBlocks (which keeps a
 *  nested at-rule’s rules inlined in the wall’s body). */
function styleBlocks(file: string, content: string): CssBlock[] {
  if (activeScanCounts) activeScanCounts.styleBlocks++
  if (isCss(file)) return cssBlocks(content)
  if (!isVue(file)) return []
  const out: CssBlock[] = []
  for (const m of content.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)) {
    const contentStart = m.index! + m[0].indexOf('>') + 1
    const lineOffset = content.slice(0, contentStart).split('\n').length - 1
    for (const b of cssBlocks(m[1]!)) out.push({ selector: b.selector, body: b.body, line: b.line + lineOffset })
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

/** one fill rule as the template arm sees it (G1, fix-web-followups
 *  design 4): the class tokens of its LAST compound (the element that
 *  paints), that whole compound, and whether the rule paints a colour
 *  of its own (never the muted one, never inherit) — a state rule that
 *  fills AND colours its element wins over the muted base rule
 *  whenever its state class is present */
interface FillRule {
  tokens: string[]
  lastCompound: string
  paintsOwnColor: boolean
}

/** one placement of a class under a fill rule — the template arm's map is
 *  per placement: through a fill rule on the element ITSELF (G1's reading)
 *  or through a fill ANCESTOR's rule (G5's, fix-l21-scanner-class-fills) */
interface Placement {
  rule: FillRule
  sameElement: boolean
}

/** G3 (fix-l21-scanner-class-fills, design 1): the class tokens a
 *  `:class` / `v-bind:class` value states LITERALLY — what the binding can
 *  add to its element, so a class the element carries at times. An object
 *  literal's KEYS state (bare, quoted or shorthand); so do the plain string
 *  literals standing as a VALUE: an array's elements, a conditional's
 *  branches, the operands of `||`, `&&`, `??` and of a concatenation, a
 *  parenthesized expression's. Nothing else does: a bare name, a member or
 *  call chain (a call's argument included), a computed key, a comparison's
 *  or an arithmetic operand (it compares, it does not render), a template
 *  literal that interpolates, and — never — a literal inside an object
 *  literal's VALUE (`{ on: view === 'table' }` states `on`, not `table`).
 *  THE READER ALWAYS ADVANCES: a value it cannot parse states nothing and
 *  ends (every loop moves its cursor; the first prototype spun on `===`
 *  inside an array). */
function boundClassTokens(expr: string): string[] {
  const out: string[] = []
  let i = 0
  const n = expr.length
  /** the characters an expression ends on: the caller's (a list's comma, a
   *  closing bracket, a stray colon or semicolon) */
  const DELIMITER = /[,;:)\]}]/
  const ws = (): void => {
    while (i < n && /\s/.test(expr[i]!)) i++
  }
  const add = (text: string | null): void => {
    if (text !== null) out.push(...text.split(/\s+/).filter(Boolean))
  }
  /** an identifier where one is written (after a dot, or a primary) */
  const name = (): void => {
    const m = /^[A-Za-z_$][\w$]*/.exec(expr.slice(i, i + 200))
    if (m) i += m[0]!.length
  }
  /** a '…' or "…" string whole; null when unterminated (the cursor then
   *  sits at the end, and the reader ends) */
  const readQuoted = (): string | null => {
    const q = expr[i]!
    let text = ''
    i++
    while (i < n) {
      const c = expr[i]!
      if (c === '\\') {
        text += expr[i + 1] ?? ''
        i += 2
        continue
      }
      i++
      if (c === q) return text
      text += c
    }
    return null
  }
  /** a `…` template literal whole: its text when it does not interpolate,
   *  null when it does (it states nothing) or is unterminated */
  const readTemplate = (): string | null => {
    let text = ''
    let interpolates = false
    i++
    while (i < n) {
      const c = expr[i]!
      if (c === '\\') {
        text += expr[i + 1] ?? ''
        i += 2
        continue
      }
      if (c === '`') {
        i++
        return interpolates ? null : text
      }
      if (c === '$' && expr[i + 1] === '{') {
        interpolates = true
        i += 2
        skipInterpolation()
        continue
      }
      text += c
      i++
    }
    return null
  }
  /** an interpolation's expression, from after its `${` through its
   *  matching `}` (strings, nested templates and braces taken whole) */
  const skipInterpolation = (): void => {
    let depth = 1
    while (i < n && depth > 0) {
      const c = expr[i]!
      if (c === "'" || c === '"') {
        readQuoted()
        continue
      }
      if (c === '`') {
        readTemplate()
        continue
      }
      if (c === '{') depth++
      else if (c === '}') depth--
      i++
    }
  }
  /** a bracketed construct whole — `(...)`, `[...]`, `{...}` — from its
   *  opener through its matcher (strings and templates inside whole) */
  const skipBracketed = (): void => {
    let depth = 0
    while (i < n) {
      const c = expr[i]!
      if (c === "'" || c === '"') {
        readQuoted()
        continue
      }
      if (c === '`') {
        readTemplate()
        continue
      }
      if (c === '(' || c === '[' || c === '{') depth++
      else if (c === ')' || c === ']' || c === '}') {
        i++
        depth--
        if (depth <= 0) return
        continue
      }
      i++
    }
  }
  /** what follows a primary: `.name`, `?.name`, `[…]`, `(…)` — a member, an
   *  index, a call: all opaque */
  const postfix = (): void => {
    for (;;) {
      ws()
      const c = expr[i]
      if (c === '.') {
        i++
        name()
        continue
      }
      if (c === '?' && expr[i + 1] === '.') {
        i += 2
        name()
        continue
      }
      if (c === '[' || c === '(') {
        skipBracketed()
        continue
      }
      return
    }
  }
  /** an operand skipped whole — it compares, it does not render: a prefix
   *  operator, then a string, a name, a number, a regex or a bracketed
   *  construct, then its chain */
  const skipOperand = (): void => {
    for (;;) {
      ws()
      if (expr[i] === '!' || expr[i] === '~' || expr[i] === '+' || expr[i] === '-') {
        i++
        continue
      }
      break
    }
    const c = expr[i]
    if (c === undefined) return
    if (c === "'" || c === '"') readQuoted()
    else if (c === '`') readTemplate()
    else if (c === '(' || c === '[' || c === '{') skipBracketed()
    else if (/^[A-Za-z_$]/.test(c)) name()
    else if (/^\d/.test(c)) {
      i++
      while (i < n && /[\w.]/.test(expr[i]!)) i++
    } else if (c === '/') {
      i++
      while (i < n && expr[i] !== '/') i += expr[i] === '\\' ? 2 : 1
      if (i < n) i++
      while (i < n && /[a-z]/i.test(expr[i]!)) i++
    } else i++
    postfix()
  }
  /** an object literal's value, from after its colon to the comma or the
   *  closing brace at its own depth: never a class, whatever it holds */
  const skipValue = (): void => {
    let depth = 0
    while (i < n) {
      const c = expr[i]!
      if (c === "'" || c === '"') {
        readQuoted()
        continue
      }
      if (c === '`') {
        readTemplate()
        continue
      }
      if (depth === 0 && (c === ',' || c === '}')) return
      if (c === '(' || c === '[' || c === '{') depth++
      else if (c === ')' || c === ']' || c === '}') depth--
      i++
    }
  }
  /** an object literal (after its `{`): its keys state, bare, quoted or
   *  shorthand; a computed key, a spread and every value are skipped */
  const object = (): void => {
    for (;;) {
      const at = i
      ws()
      const c = expr[i]
      if (c === undefined) return
      if (c === '}') {
        i++
        return
      }
      if (c === ',') {
        i++
        continue
      }
      if (c === "'" || c === '"') add(readQuoted())
      else if (c === '[') skipBracketed()
      else if (c === '`') readTemplate()
      else if (c === '.' && expr.slice(i, i + 3) === '...') {
        i += 3
        skipOperand()
      } else if (/^[A-Za-z_$]/.test(c)) {
        const from = i
        name()
        out.push(expr.slice(from, i))
      } else i++
      ws()
      if (expr[i] === ':') {
        i++
        skipValue()
      }
      if (expr[i] === ',') i++
      if (i === at) i++ // the reader always advances
    }
  }
  /** an array literal (after its `[`): each element is an expression */
  const array = (): void => {
    for (;;) {
      const at = i
      ws()
      const c = expr[i]
      if (c === undefined) return
      if (c === ']') {
        i++
        return
      }
      if (c === ',') {
        i++
        continue
      }
      expression()
      if (i === at) i++ // the reader always advances
    }
  }
  /** one operand: its strings state — a prefix operator, then a string, a
   *  parenthesized expression, an object or an array literal; or an opaque
   *  primary (a name, a number, a regex) with its chain */
  const operand = (): void => {
    for (;;) {
      ws()
      if (expr[i] === '!' || expr[i] === '~' || expr[i] === '+' || expr[i] === '-') {
        i++
        continue
      }
      break
    }
    const c = expr[i]
    if (c === undefined || DELIMITER.test(c)) return
    if (c === "'" || c === '"') {
      add(readQuoted())
      postfix()
    } else if (c === '`') {
      add(readTemplate())
      postfix()
    } else if (c === '(') {
      i++
      expression()
      ws()
      if (expr[i] === ')') i++
      postfix()
    } else if (c === '{') {
      i++
      object()
      postfix()
    } else if (c === '[') {
      i++
      array()
      postfix()
    } else skipOperand()
  }
  /** an expression (the binding's value, an array's element, a
   *  parenthesized or a conditional's branch): operands joined by the VALUE
   *  operators (`||`, `&&`, `??`, `+`), each operand's strings stated; a
   *  conditional's branches are expressions (its condition is the operand
   *  just read); any other operator makes its right operand opaque. Ends
   *  on a delimiter, which stays the caller's. */
  const expression = (): void => {
    operand()
    for (;;) {
      const at = i
      ws()
      const c = expr[i]
      if (c === undefined || DELIMITER.test(c)) return
      if ((c === '|' && expr[i + 1] === '|') || (c === '&' && expr[i + 1] === '&') || (c === '?' && expr[i + 1] === '?')) {
        i += 2
        operand()
      } else if (c === '+') {
        i++
        operand()
      } else if (c === '?') {
        i++
        expression()
        ws()
        if (expr[i] === ':') {
          i++
          expression()
        }
      } else {
        // a comparison, arithmetic or bitwise operator (a run of them): the
        // operand after it compares, it does not render
        while (i < n && /[=<>!+\-*/%&|^~:\\]/.test(expr[i]!)) i++
        skipOperand()
      }
      if (i === at) i++ // the reader always advances
    }
  }
  expression()
  return out
}

/** an element's classes as the template arm reads them (G3,
 *  fix-l21-scanner-class-fills): its static `class` tokens and the tokens
 *  its `:class` / `v-bind:class` binding states (boundClassTokens), each
 *  attribute read by name in either quote — parseAttrs takes a quoted
 *  value whole, so a `class=` inside another attribute's text is no
 *  attribute. A static token that is a brace or a mustache names no class. */
function elementClasses(attrs: string): string[] {
  const a = parseAttrs(attrs)
  const out: string[] = []
  const statik = a.get('class')
  if (statik !== undefined) out.push(...statik.split(/\s+/).filter((c) => c && !c.startsWith('{') && !c.includes('{{')))
  for (const name of [':class', 'v-bind:class']) {
    const bound = a.get(name)
    if (bound !== undefined) out.push(...boundClassTokens(bound))
  }
  return out
}

/** one words-bearing element under at least one fill rule, recorded by the
 *  template arm (7b, fix-contrast-gate-mechanics): its own classes, its
 *  ancestors' class lists in order (outermost first), and the placements
 *  reaching it (same-element fills and ancestor fills). */
interface WordsUnderFill {
  classes: string[]
  ancestorClasses: string[][]
  placements: Placement[]
}

/** L21's template arm: walk a .vue <template> with a tag stack and
 *  collect every words-bearing element matching a fill rule (its own
 *  class set contains one of the fill token sets) or nested inside one
 *  — muted is a TEXT tier; icon-only glyphs (an svg/TorIcon with no
 *  words) sit outside a text law. Text is any non-tag, non-comment run
 *  of word characters inside the element (mustaches `{{ … }}` interpolate
 *  words — they count). Self-closing, void and comment tags handled. An
 *  element's classes (G3, fix-l21-scanner-class-fills) are its static
 *  `class` tokens UNION the tokens its `:class` / `v-bind:class` binding
 *  states literally (elementClasses): a token the binding may add is a
 *  class the element carries at times, read as present exactly as a
 *  static one. THE LIMIT THAT STAYS: a binding whose tokens are computed
 *  in script (a name, a member or call chain, a computed key, an
 *  interpolating template literal) states nothing. Returns BOTH the
 *  per-element records (for 7b's per-part matching of class-only muted
 *  rules) and the coarse first-class map (the fallback for a muted rule
 *  carrying a non-class-only part). */
function templateUnderFill(content: string, fillRules: FillRule[]): {
  byClass: Map<string, Placement[]>
  elements: WordsUnderFill[]
} {
  const tpl = /<template[^>]*>([\s\S]*)<\/template>/.exec(content)?.[1]
  const byClass = new Map<string, Placement[]>()
  const elements: WordsUnderFill[] = []
  if (!tpl) return { byClass, elements }
  const own = (classes: string[]): FillRule[] => fillRules.filter((r) => r.tokens.every((t) => classes.includes(t)))
  const place = (c: string, rules: Placement[]): void => {
    if (rules.length === 0) return
    byClass.set(c, [...(byClass.get(c) ?? []), ...rules])
  }
  // the open-element stack as PARALLEL arrays (classes / paints-a-fill
  // / bears-words / the fill ANCESTORS' rules): element state is read
  // and written through indexes, never through object property access
  const stClasses: string[][] = []
  const stFill: boolean[] = []
  const stWords: boolean[] = []
  const stAncestors: FillRule[][] = []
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
      const ancestors = stAncestors.pop() ?? []
      if (classes) {
        // text bubbles to the parent (an ancestor of words is a
        // words-bearer too)
        if (bearsWords && stWords.length) stWords[stWords.length - 1] = true
        // G1 and G5, PER PLACEMENT: the element's own fill rules and every
        // fill ancestor's each place the element / class
        if (bearsWords && (fill || ancestors.length)) {
          const placements: Placement[] = [
            ...own(classes).map((rule) => ({ rule, sameElement: true })),
            ...ancestors.map((rule) => ({ rule, sameElement: false })),
          ]
          elements.push({ classes, ancestorClasses: stClasses.map((x) => [...x]), placements })
          for (const c of classes) place(c, placements)
        }
      }
      continue
    }
    const attrs = m[2] ?? ''
    const classes = elementClasses(attrs)
    const fill = fillRules.some((r) => r.tokens.every((t) => classes.includes(t)))
    const selfClosing = (m[3] ?? '') === '/' || /^(area|base|br|col|embed|hr|img|input|link|meta|source|track|wbr)$/.test(m[1]!)
    if (selfClosing) {
      // <img>/<input> carry no element children — their alt/value words
      // are exempt from the map (no muted text rule applies to them)
      continue
    }
    stClasses.push(classes)
    stFill.push(fill)
    stWords.push(false)
    // this element's fill ancestors: the parent's, plus the parent's own
    // fill rules when the parent paints a fill
    const parent = stClasses.length > 1
      ? [...(stAncestors[stAncestors.length - 1] ?? []), ...(stFill[stFill.length - 2] ? own(stClasses[stClasses.length - 2]!) : [])]
      : []
    stAncestors.push(parent)
  }
  return { byClass, elements }
}

/** waiver-filter override: `runLaw(law, files, false)` counts EVERY
 *  match (the raw set); the difference against the filtered run is the
 *  EXACT waived count — no duplicated grammars to drift */
let ignoreWaivers = false

function lineIsWaived(lines: string[], idx: number, law: LawId | AnatomyLawId): boolean {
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
  if (activeScanCounts) activeScanCounts.blankComments++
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

// ── L21 shared grammar constants & helpers (per-file + cross-file G7) ──────
const L21_FILL_BG = /background(?:-color)?\s*:\s*[^;]*var\(--color-(?:control-bg[a-z-]*|accent-bg-subtle|nav-item-bg-active[a-z-]*|status-[a-z]+-bg-subtle)\s*\)/
/** 7a (fix-compare-shell-contrast): own `background` / `background-color`
 *  declarations on a muted block (the last such declaration in the block wins,
 *  ending on `;` or the block's close). Withdraws an ancestor fill placement
 *  in arms 2 and 3 ONLY when the value paints a SURFACE: one
 *  `var(--color-bg-…)` token, an opaque 3- or 6-digit hex, or a named CSS
 *  colour that is no keyword. `none`, `transparent`, CSS keywords, 4-/8-digit
 *  alpha hexes, functions (`linear-gradient()`, `color-mix()`, `rgb()`,
 *  `oklch()`), multi-token shorthands and non-surface tokens keep the ancestor
 *  placement (withdrawn only by G5). Same-element placements in arm 3 stay
 *  withdrawn by any own `background` / `background-color` without hiding a
 *  companion ancestor placement. G7 keeps its pinned limit. */
const L21_OWN_BG_PROP = /(?:^|[;{])\s*background(?:-color)?\s*:/i
const L21_OWN_BG_DECL = /(?:^|[;{])\s*background(?:-color)?\s*:\s*([^;}]+)/gi
const L21_BG_NON_SURFACE_KEYWORDS = new Set([
  'none',
  'transparent',
  'inherit',
  'initial',
  'unset',
  'revert',
  'revert-layer',
  'currentcolor',
])
function l21OwnBgIsSurface(body: string): boolean {
  let last: string | null = null
  for (const m of body.matchAll(L21_OWN_BG_DECL)) last = m[1]!.trim()
  if (last === null) return false
  if (/^var\(\s*--color-bg-[a-z0-9-]+\s*\)$/i.test(last)) return true
  if (/^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i.test(last)) return true
  if (/^[a-z]+$/i.test(last) && !L21_BG_NON_SURFACE_KEYWORDS.has(last.toLowerCase())) return true
  return false
}
const L21_MUTED_COLOR = /(?:^|[;{])\s*color\s*:\s*var\(--color-text-muted\)\s*;/
/** G1 (fix-web-followups, design 4): a fill rule that paints a colour
 *  of its own — never the muted one, never inherit. The lookahead
 *  skips the leading whitespace itself: without it its own `\s*` gave
 *  the space back and `color: inherit;` read as a colour of its own
 *  (fix-l21-scanner-class-fills, P5's inherit pin) */
const L21_OWN_COLOR = /(?:^|[;{])\s*color\s*:\s*(?!\s*(?:var\(--color-text-muted\)|inherit)\s*;)[^;]+;/
/** a fill is a fill AT REST: hover/focus/active-conditional fills
 *  are transient states (outside the audit's measured class — a
 *  quarter-second hover wash is a different question than text
 *  LIVING on a fill; recorded as the grammar's line). G4
 *  (fix-l21-scanner-class-fills, design 2): the test runs per COMMA
 *  PART of a fill rule's selector, wherever one is collected — `.row:hover,
 *  .row.on` keeps `.row.on` a fill at rest — never per list */
const L21_CONDITIONAL = /:(?:hover|focus|focus-within|active|visited)\b/
const l21AtRestParts = (selector: string): string[] => selector.split(',').filter((one) => !L21_CONDITIONAL.test(one))
/** a compound's class tokens (`.row.active[data-x]` → ['row', 'active'];
 *  an attribute's brackets are dropped first, so its value never reads
 *  as a class) */
const l21ClassTokens = (compound: string): string[] => [...compound.replace(/\[[^\]]*\]/g, '').matchAll(/\.([a-zA-Z0-9_-]+)/g)].map((m) => m[1]!)
/** a compound of class tokens ALONE (`.row.active`): no type, id,
 *  attribute or pseudo-class */
const l21ClassOnly = (compound: string): boolean => /^(?:\.[A-Za-z0-9_-]+)+$/.test(compound)
/** two class lists as sets: the same length, every token on both sides */
const l21SameClasses = (a: string[], b: string[]): boolean => a.length === b.length && a.every((c) => b.includes(c))
/** one fill rule selector-part → the template arm's FillRule (G1): its
 *  LAST compound's class tokens, that whole compound, and whether the
 *  rule paints a colour of its own (`.tor-btn.ghost:hover` →
 *  ['tor-btn','ghost']); a conditional part states no fill rule */
const l21FillRulesOf = (selector: string, body: string): FillRule[] =>
  l21AtRestParts(selector)
    .map((one) => selectorCompounds(one)[selectorCompounds(one).length - 1] ?? '')
    .map((last) => ({
      tokens: [...last.replace(/\[[^\]]*\]/g, '').matchAll(/\.([a-zA-Z0-9_-]+)/g)].map((m) => m[1]!),
      lastCompound: last,
      paintsOwnColor: L21_OWN_COLOR.test(body),
    }))
    .filter((r) => r.tokens.length > 0)

function l21GlobalFillRules(files: Files): FillRule[] {
  const out: FillRule[] = []
  for (const g of ['web/src/styles/base.css', 'web/src/styles/tokens.css', 'web/src/styles/detail-chrome.css']) {
    const content = files.get(g)
    if (!content) continue
    for (const b of styleBlocks(g, content)) if (L21_FILL_BG.test(b.body)) out.push(...l21FillRulesOf(b.selector, b.body))
  }
  return out
}

const L21_BUILTIN_WRAPPERS = new Set([
  'template',
  'transition',
  'transitiongroup',
  'teleport',
  'suspense',
  'keepalive',
  'component',
  'slot',
])

/** the `.vue` component imports declared in a `.vue` file's `<script>`
 *  blocks (default, named, or combined; `import type` ignored), keyed by
 *  `keyOf(localName)` so PascalCase and kebab-case mounts share one key. */
function vueComponentImports(file: string, content: string, preBlanked?: string): Map<string, string> {
  if (activeScanCounts) activeScanCounts.vueComponentImports++
  const out = new Map<string, string>()
  const view = preBlanked ?? blankComments(file, content)
  if (!view.includes('.vue')) return out
  const resolveSpec = (spec: string): string | null => {
    if (spec.startsWith('@/')) return `web/src/${spec.slice(2)}`
    if (spec.startsWith('.')) {
      const dir = file.slice(0, file.lastIndexOf('/'))
      const stack: string[] = []
      for (const seg of `${dir}/${spec}`.split('/')) {
        if (seg === '..') stack.pop()
        else if (seg && seg !== '.') stack.push(seg)
      }
      return stack.join('/')
    }
    return null
  }
  const addNamed = (namedList: string, resolved: string): void => {
    for (const raw of namedList.split(',')) {
      const entry = raw.trim()
      if (!entry || /^type\s+/.test(entry)) continue
      const local = entry.split(/\s+as\s+/).pop()!.trim()
      if (local) out.set(keyOf(local), resolved)
    }
  }
  for (const sm of view.matchAll(/<script\b[^>]*>([\s\S]*?)<\/script>/g)) {
    const script = sm[1]!
    // default import, optionally followed by named imports: `import Foo from '...'` or `import Foo, { Bar } from '...'`
    for (const m of script.matchAll(/\bimport\s+(?!type\b)([A-Za-z_$][\w$]*)(?:\s*,\s*\{([^}]*)\})?\s+from\s+['"]([^'"]+\.vue)['"]/g)) {
      const resolved = resolveSpec(m[3]!)
      if (!resolved) continue
      out.set(keyOf(m[1]!), resolved)
      if (m[2]) addNamed(m[2], resolved)
    }
    // named imports: `import { Foo, Bar as Baz } from '...'`
    for (const m of script.matchAll(/\bimport\s+(?!type\b)\{([^}]*)\}\s+from\s+['"]([^'"]+\.vue)['"]/g)) {
      const resolved = resolveSpec(m[2]!)
      if (!resolved) continue
      addNamed(m[1]!, resolved)
    }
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
   *  from weight and size. Four arms, weakest to strongest:
   *    1. same-block: the fill and the muted color in ONE rule;
   *    2. compound-descendant: `.trigger .label` under a `.trigger`
   *       fill rule (the fill selector's LAST compound is the element
   *       that paints);
   *    3. the TEMPLATE arm: a .vue template knows what nests inside
   *       what — a muted rule whose parts match a words-bearing element
   *       nested inside (or on) an element matching a fill rule (the
   *       file's own rules + the three global sheets) is the ruling's
   *       flat-child case (`.bt-label` under `.bt-trigger`). An
   *       element's classes are its static `class` tokens UNION the
   *       tokens its `:class` / `v-bind:class` binding states literally
   *       (G3, fix-l21-scanner-class-fills: elementClasses); a binding
   *       whose tokens are computed in script states nothing and stays
   *       invisible (the documented limit). A fill is a fill AT REST
   *       per comma part (G4, the same change: a conditional
   *       pseudo-class excludes its own part alone). 7b
   *       (fix-contrast-gate-mechanics): a class-only muted rule reads
   *       every comma part's matched elements and checks G1/G5 against
   *       the part that found each placement; a rule with a non-class-only
   *       part keeps the landed first-class key. Two narrow lines
   *       withdraw a placement, each read per placement and needing
   *       every placement: G1 (fix-web-followups design 4), a state fill
   *       ON the muted element itself that paints its own colour; G5
   *       (fix-l21-scanner-class-fills), a fill ANCESTOR's rule the file
   *       steps the word up on (exactly the fill's compound, then the
   *       word's, more classes, a colour of its own, no contender, no
   *       muted id);
   *    4. G7 (fix-contrast-gate-mechanics), the CROSS-FILE arm: a
   *       mounted component's own muted root rule (resolved via the
   *       parent's own import, root classes shared across all root
   *       branches through built-in wrappers or component mounts alone,
   *       bearing words, no own background) under the mount's placements
   *       at rest, withdrawn by G1 on the mount or G5 in the parent's
   *       file (with no parent or child-side contender >= step-up class
   *       count). --color-row-bg-* is NOT in the ruling's fill list and
   *       stays outside the grammar. */
  L21: (files) => {
    const FILL_BG = L21_FILL_BG
    const MUTED_COLOR = L21_MUTED_COLOR
    const OWN_COLOR = L21_OWN_COLOR
    const CONDITIONAL = L21_CONDITIONAL
    const atRestParts = l21AtRestParts
    const classTokens = l21ClassTokens
    const classOnly = l21ClassOnly
    const sameClasses = l21SameClasses
    const fillRulesOf = l21FillRulesOf
    const out: Violation[] = []
    // the GLOBAL sheets' fill rules (base/tokens/detail-chrome)
    const globalFillRules = l21GlobalFillRules(files)
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isCss(file))) continue
      // the file's style rules, at their own lines (G6)
      const blocks = styleBlocks(file, content)
      if (!blocks.length) continue
      const lines = content.split('\n')
      // arm 1: same-block
      const ownFillRules: FillRule[] = []
      for (const b of blocks) {
        if (FILL_BG.test(b.body) && MUTED_COLOR.test(b.body) && !/:disabled|aria-disabled|\.disabled\b/.test(b.selector)) {
          if (!lineIsWaived(lines, b.line - 1, 'L21')) out.push({ file, line: b.line, text: b.selector.trim() })
        }
        if (FILL_BG.test(b.body)) ownFillRules.push(...fillRulesOf(b.selector, b.body))
      }
      // arm 2: compound-descendant (G4: the fill compounds of the parts at rest)
      const fillCompounds = new Set<string>()
      for (const b of blocks) {
        if (!FILL_BG.test(b.body)) continue
        for (const sel of atRestParts(b.selector)) {
          const compounds = selectorCompounds(sel)
          const last = compounds[compounds.length - 1]
          if (last) fillCompounds.add(last)
        }
      }
      // arm 3: the template map (vue only) — words-bearing elements under any
      // fill rule (per-element records for 7b's per-part reading, plus the
      // coarse first-class fallback for non-class-only muted rules)
      const tplFill = isVue(file) ? templateUnderFill(content, [...ownFillRules, ...globalFillRules]) : { byClass: new Map<string, Placement[]>(), elements: [] as WordsUnderFill[] }
      const classesUnderFill = tplFill.byClass
      const elementsUnderFill = tplFill.elements
      // an id selector in any spelling (a compound after a class or a type, behind a comma); an attribute's value is no id
      const mutedId = blocks.some((o) => MUTED_COLOR.test(o.body) && /#[A-Za-z_]/.test(o.selector.replace(/\[[^\]]*\]/g, '')))
      /** 7b (fix-contrast-gate-mechanics): does a class-only descendant-chain
       *  comma part match a words-bearing element (every class of the part's
       *  last compound on the element, its earlier compounds on ancestors in
       *  order)? */
      const partMatchesElement = (part: string, el: WordsUnderFill): boolean => {
        const cs = part.split(/\s+/)
        const last = classTokens(cs[cs.length - 1] ?? '')
        if (!last.length || !last.every((c) => el.classes.includes(c))) return false
        let ai = el.ancestorClasses.length - 1
        for (let k = cs.length - 2; k >= 0; k--) {
          const need = classTokens(cs[k]!)
          while (ai >= 0 && !need.every((c) => el.ancestorClasses[ai]!.includes(c))) ai--
          if (ai < 0) return false
          ai--
        }
        return true
      }
      for (const b of blocks) {
        if (!MUTED_COLOR.test(b.body)) continue
        if (lineIsWaived(lines, b.line - 1, 'L21')) continue
        // WCAG-exempt: disabled controls (1.4.3's exception — the
        // disabled grammar stays a zone's own choice)
        if (/:disabled|aria-disabled|\.disabled\b/.test(b.selector)) continue
        if (FILL_BG.test(b.body)) continue // arm 1 already flagged this block
        // 7a (fix-compare-shell-contrast): an own background withdraws an
        // ancestor fill placement (arms 2 and 3) ONLY when its last
        // declaration paints a surface (var(--color-bg-*), 3-/6-digit opaque
        // hex, or non-keyword named colour); any own background still
        // withdraws a same-element placement in arm 3 without hiding a
        // companion ancestor placement.
        const ownBg = L21_OWN_BG_PROP.test(b.body)
        const ownBgSurface = ownBg && l21OwnBgIsSurface(b.body)
        const under = selectorCompounds(b.selector)
        if (!ownBgSurface && under.length >= 2 && under.slice(0, -1).some((a) => fillCompounds.has(a))) {
          out.push({ file, line: b.line, text: `${b.selector.trim()} (muted under a fill rule)` })
          continue
        }
        if (ownBgSurface) continue
        const mutedParts = b.selector.split(',').map((one) => one.trim()).filter(Boolean)
        const classesAlone = mutedParts.length > 0 && mutedParts.every((part) => part.split(/\s+/).every(classOnly))
        // G1 (fix-web-followups, design 4), read against a given primary class:
        // a placement through a fill rule ON THE SAME ELEMENT — its last
        // compound carries that primary class plus at least one more class —
        // that paints a colour of its own is withdrawn, unless another muted
        // rule of the file paints muted text on that same compound.
        const g1ForPrimary = (p: Placement, primaryClass: string): boolean => {
          if (!p.sameElement) return false
          const r = p.rule
          if (!r.tokens.includes(primaryClass) || r.tokens.length < 2 || !r.paintsOwnColor) return false
          return !blocks.some((o) =>
            o !== b && MUTED_COLOR.test(o.body) &&
            o.selector.split(',').some((one) => {
              const own = classTokens(selectorCompounds(one).pop() ?? '')
              return r.tokens.every((c) => own.includes(c))
            }),
          )
        }
        // G5 (fix-l21-scanner-class-fills, design 3) & 7b (fix-contrast-gate-mechanics),
        // read against THE COMMA PART that found the placement: a step-up rule
        // at rest, painting OWN_COLOR, on exactly two class-only compounds
        // (the fill's last compound then that part's last compound, counting
        // more classes than that part), with no contender among the file's
        // other muted rules and no muted id in the file.
        const stepPart = (part: string, r: FillRule, mutedPart: string): boolean => {
          if (CONDITIONAL.test(part)) return false
          const cs = part.trim().split(/\s+/)
          if (cs.length !== 2 || !cs.every(classOnly)) return false
          const mp = mutedPart.split(/\s+/)
          const head = classTokens(cs[0]!)
          const tail = classTokens(cs[1]!)
          return sameClasses(head, r.tokens) && sameClasses(tail, classTokens(mp[mp.length - 1]!)) && head.length + tail.length > mp.reduce((n, c) => n + classTokens(c).length, 0)
        }
        const contenderPart = (part: string, r: FillRule, mutedPart: string): boolean => {
          const cs = selectorCompounds(part)
          const head = cs.slice(0, -1).flatMap(classTokens)
          const tail = classTokens(cs[cs.length - 1] ?? '')
          const mutedLast = classTokens(mutedPart.split(/\s+/).pop() ?? '')
          return r.tokens.length > 0 && mutedLast.length > 0 && r.tokens.every((t) => head.includes(t)) && mutedLast.every((t) => tail.includes(t))
        }
        const g5ForPart = (r: FillRule, mutedPart: string): boolean =>
          !mutedId &&
          blocks.some((o) => OWN_COLOR.test(o.body) && o.selector.split(',').some((one) => stepPart(one, r, mutedPart))) &&
          !blocks.some((o) => o !== b && MUTED_COLOR.test(o.body) && o.selector.split(',').some((one) => contenderPart(one, r, mutedPart)))

        if (classesAlone) {
          // 7b (fix-contrast-gate-mechanics): read EVERY comma part's matched
          // elements, and withdraw each placement ONLY by G1 (as it stands:
          // first class of that part's last compound) or G5 against THAT part
          const partPlacements: { p: Placement; part: string }[] = []
          for (const part of mutedParts) {
            for (const el of elementsUnderFill) {
              if (!partMatchesElement(part, el)) continue
              for (const p of el.placements) partPlacements.push({ p, part })
            }
          }
          const withdrawn = (p: Placement, part: string): boolean => {
            if (p.sameElement) {
              if (ownBg) return true
              const partPrimary = classTokens(part.split(/\s+/).pop() ?? '')[0] ?? ''
              return g1ForPrimary(p, partPrimary)
            }
            return g5ForPart(p.rule, part)
          }
          if (partPlacements.length && !partPlacements.every(({ p, part }) => withdrawn(p, part))) {
            out.push({ file, line: b.line, text: `${b.selector.trim()} (muted inside a fill element)` })
          }
        } else {
          // fallback for a rule with a non-class-only part: the landed key
          // (first class token of the last part's last compound, over every
          // element carrying it); G5 stays false since `!classesAlone`
          const primary = under[under.length - 1]?.match(/\.([a-zA-Z0-9_-]+)/)?.[1]
          const placements = primary ? classesUnderFill.get(primary) ?? [] : []
          if (placements.length && !placements.every((p) => (p.sameElement ? (ownBg || g1ForPrimary(p, primary ?? '')) : false))) {
            out.push({ file, line: b.line, text: `${b.selector.trim()} (muted inside a fill element)` })
          }
        }
      }
    }
    // arm 4 (G7, fix-contrast-gate-mechanics): cross-file muted root rules
    for (const entry of l21CrossFilePlacements(files)) {
      if (!entry.violates) continue
      const parentContent = files.get(entry.parent)
      if (parentContent && lineIsWaived(parentContent.split('\n'), entry.mountLine - 1, 'L21')) continue
      const shortChild = entry.child.replace(/^web\/src\/components\//, '').replace(/^web\/src\//, '')
      out.push({ file: entry.parent, line: entry.mountLine, text: `${entry.rule} (${shortChild}'s muted root inside a fill element)` })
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
      for (const b of styleBlocks(file, content)) {
        if (!OPACITY.test(b.body)) continue
        if (/opacity\s*:\s*0\s*;/.test(b.body)) continue // fully hidden: presence, not quietness
        if (!FONTISH.test(b.body)) continue
        if (/:disabled|aria-disabled|\.disabled/.test(b.selector)) continue
        // G2 (fix-web-followups, design 4): a pseudo-element whose content
        // is a quoted string with no letter and no digit — of ANY script, so
        // prose in a non-Latin script never reads as a glyph — draws a
        // GLYPH, not text: outside the text law. A word still flags.
        if (/::?(?:before|after)\b/.test(b.selector)) {
          const quoted = /(?:^|[;{])\s*content\s*:\s*(['"])(.*?)\1\s*;/.exec(b.body)
          if (quoted && !/[\p{L}\p{N}]/u.test(quoted[2]!)) continue
        }
        if (!lineIsWaived(lines, b.line - 1, 'L22')) out.push({ file, line: b.line, text: b.selector.trim() })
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

  /** L37 — A FILLED PRIMARY NEVER WEARS THE INSET RING (openspec
   *  fix-micro-2026-12-05; the plugin rules' UI review of record, round
   *  6, Q1): `.tor-ring-inset` turns the global halo OFF and paints the
   *  ring INSIDE the border box in --color-focus-ring, and the primary
   *  button's fill is that token (brand.css: --color-intent-primary-bg
   *  and the ring are teal-600 in light), so a focused
   *  `tor-btn primary tor-ring-inset` showed nothing at all: eight
   *  verbs shipped so. A static class attribute (class or
   *  v-bind:class, any order, a multi-line value included) holding all
   *  three tokens is the violation; the halo is a filled verb's ring. A
   *  ghost or danger verb keeps its inset ring (its fill is not the
   *  ring's colour). `:class` bindings are invisible here (L37's own
   *  limit: the pairing is read on a static `class` or `v-bind:class`
   *  attribute, never on a binding's value). Comments are blanked (L25's
   *  reader): a commented-out example is not a pairing. */
  L37: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !(isVue(file) || isTs(file))) continue
      const raw = content.split('\n')
      const view = blankComments(file, content)
      for (const m of view.matchAll(/(?<=^|\s)(v-bind:)?class\s*=\s*"([^"]*)"/g)) {
        const tokens = m[2]!.split(/\s+/).filter(Boolean)
        if (!tokens.includes('tor-btn') || !tokens.includes('primary') || !tokens.includes('tor-ring-inset')) continue
        const line = view.slice(0, m.index).split('\n').length
        if (!lineIsWaived(raw, line - 1, 'L37')) {
          out.push({ file, line, text: `${m[1] ?? ''}class="${tokens.join(' ')}" — a filled primary never wears the inset ring` })
        }
      }
    }
    return out
  },

  /** L38 — ONE POPOVER ENGINE (fix-a11y-floors-and-popovers, design 2;
   *  R4): a `<NPopover` (or `<n-popover`) tag in a `.vue` file under
   *  `web/src` OUTSIDE `components/ui/` is a violation, one per tag,
   *  named by file and line. `ui/TorPopover` owns the popover keyboard
   *  contract (K1 to K7) and every popover in the app renders through
   *  it; a raw Naive popover sits outside the layer stack (no Escape,
   *  no Tab contract, two popovers at once). `NDropdown` is NOT in this
   *  law (Naive's dropdown carries its own menu keyboard); the engine
   *  itself — `TorPopover.vue`, the one file with an `<NPopover` tag —
   *  sits inside `components/ui/` and passes. Known lists empty, no
   *  waiver (a law, not an entry). Comments are blanked (L25's reader):
   *  a commented-out popover is not a tag. */
  L38: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !isVue(file) || file.startsWith('web/src/components/ui/')) continue
      const raw = content.split('\n')
      const view = blankComments(file, content)
      const lines = view.split('\n')
      lines.forEach((text, i) => {
        if (!/<(?:NPopover|n-popover)\b/.test(text)) return
        if (!lineIsWaived(raw, i, 'L38')) out.push({ file, line: i + 1, text: `${raw[i]!.trim()} — a raw Naive popover outside ui/ (one popover engine: ui/TorPopover)` })
      })
    }
    return out
  },

  /** L39 — NO RULE OUTSIDE A STYLE BLOCK (openspec fix-phone-tier-report-
   *  and-picker-defects, design 7; the grammar's line G8): every `.vue`
   *  file under `web/src` read at its TOP LEVEL — any non-whitespace
   *  text outside every block (a comment is not text), a closing tag with
   *  no block open, a `<style` opened inside an open style block and a
   *  block left open at the end of the file, one violation per shape,
   *  named by file and the text's first line (`textOutsideBlocks` above
   *  is the reader, exported for the computed-style and fixture cells).
   *  The SFC compiler drops top-level text in silence: a rule after the
   *  last `</style>` never reaches the built CSS (the measure at the
   *  spec's tip: `ComposedResultDetail.vue`'s `.tags-below` base rule,
   *  dead since 2026-11-04, and `FilterGroupsEditor.vue`'s nine). Known
   *  lists empty, no waiver (the remedy is the move, never a listing). */
  L39: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (!src(file) || !isVue(file)) continue
      out.push(...textOutsideBlocks(file, content))
    }
    return out
  },
}

// ── the page anatomy's laws (L26 to L36; add-ui-page-anatomy, design 3) ──
//
// These laws read no corpus of their own. The gate hands them the REACH
// of the views listed in migratedViews.ts (the view's file plus its
// zone's components in zones.md, ui/ and KEPT_FILES excepted), already
// filtered, and an AnatomyContext saying which view a file is in the
// reach of and which files are a view's rows. Pure functions over that
// map, like the ratchet's laws; the waiver filter and the exact waived
// count are the same machinery (runLaw / waivedCountOf above). The
// licensed sites by file are migratedViews.ts's data; the grammars here
// follow design 3's table, and the fixtures pin both.

/** the reach's shape, handed to the anatomy laws by the runner */
export interface AnatomyContext {
  /** the listed views, in list order */
  views: readonly MigratedView[]
  /** is `file` in the reach of `view`? */
  inReachOf(view: MigratedView, file: string): boolean
}

type AnatomyLaw = (files: Files, reach: AnatomyContext) => Violation[]

/** no views listed: the per-view arms read nothing, the reach-wide arms
 *  still read the files handed in */
const NO_VIEWS: AnatomyContext = { views: [], inReachOf: () => false }

/** L21's CSS block reader, descended: EVERY rule at its own line, a rule
 *  inside an at-rule included (cssBlocks inlines an at-rule's rules into
 *  its body and so loses their selectors and lines, and a phone's
 *  `.title` sits inside a media wall). An at-rule's own block is emitted
 *  too, with its `@` selector: a container whose body is its rules' text,
 *  which the arms skip. Comments are blanked, never cut, so the lines
 *  stay true. */
interface CssRule {
  selector: string
  body: string
  line: number
}

function cssRules(css: string, lineOffset = 0): CssRule[] {
  const text = css.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '))
  const out: CssRule[] = []
  const stack: { selector: string; body: string; line: number }[] = []
  let buf = ''
  let bufLine = 1
  let line = 1
  let started = false
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]!
    if (ch === '\n') line++
    if (ch === '{') {
      stack.push({ selector: buf.trim(), body: '', line: bufLine })
      buf = ''
      started = false
      continue
    }
    if (ch === '}') {
      const b = stack.pop()
      if (!b) continue
      out.push({ selector: b.selector, body: b.body, line: lineOffset + b.line })
      buf = ''
      started = false
      continue
    }
    buf += ch
    // the rule's line is its selector's first character, never the blank
    // line a previous rule closed on
    if (!started && !/\s/.test(ch)) {
      started = true
      bufLine = line
    }
    if (stack.length > 0) stack[stack.length - 1]!.body += ch
  }
  return out
}

/** a file's style rules: a .vue's `<style>` sections alone (never the
 *  braces of its template or script), a .css file whole */
function styleRules(file: string, content: string): CssRule[] {
  if (isCss(file)) return cssRules(content)
  if (!isVue(file)) return []
  const out: CssRule[] = []
  for (const m of content.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)) {
    const contentStart = m.index! + m[0].indexOf('>') + 1
    const lineOffset = content.slice(0, contentStart).split('\n').length - 1
    out.push(...cssRules(m[1]!, lineOffset))
  }
  return out
}

/** an at-rule's own block: a container, not a rule (its rules are emitted
 *  on their own) */
const isContainer = (r: CssRule): boolean => r.selector.startsWith('@')

/** a compound's type selector and its class tokens (`h1.title:hover`
 *  -> `h1`, [`title`]); attribute brackets are dropped first, so an
 *  attribute's value never reads as a class */
const typeOf = (compound: string): string => /^([a-zA-Z][\w-]*)/.exec(compound)?.[1]?.toLowerCase() ?? ''
const classesOf = (compound: string): string[] => [...compound.replace(/\[[^\]]*\]/g, '').matchAll(/\.([a-zA-Z0-9_-]+)/g)].map((m) => m[1]!)

/** does a rule body declare `prop: <value>` as a whole declaration?
 *  (`value` is a regex source) */
const declares = (body: string, prop: string, value: string): boolean =>
  new RegExp(`(?:^|[;{])\\s*${prop}\\s*:\\s*${value}\\s*(?:;|$)`, 'm').test(body)

/** ── the template tree ───────────────────────────────────────────────────
 *  A .vue's root template as elements: tag, attribute text, line,
 *  children, parent. Comments and mustaches are blanked before the
 *  walk (blankComments keeps every index and line; a `<` inside a
 *  mustache is text, never a tag). The tags are read by a sequential
 *  scanner, not by a tag regex: a quote is a quote only INSIDE a tag,
 *  so an apostrophe in prose ("don't") never opens a value and swallows
 *  the tags after it (the line a law names must be the line in the
 *  file). Self-closing and void elements carry no children; a close
 *  tag pops to its own open tag. */
interface TplNode {
  tag: string
  /** the tag as a comparison key: lower case, no dashes, so
   *  `<TorPaneHeader>` and `<tor-pane-header>` are one */
  key: string
  attrs: string
  line: number
  /** true when any non-comment word character (including mustaches `{{ … }}`)
   *  appears inside this element or any of its descendants */
  bearsWords: boolean
  children: TplNode[]
  parent: TplNode | null
}

const VOID_TAGS = new Set(['area', 'base', 'br', 'col', 'embed', 'hr', 'img', 'input', 'link', 'meta', 'source', 'track', 'wbr'])
const keyOf = (tag: string): string => tag.toLowerCase().replace(/-/g, '')
const TAG_NAME = /^[a-zA-Z][\w-]*/

function templateTree(file: string, content: string, preBlanked?: string): TplNode | null {
  if (activeScanCounts) activeScanCounts.templateTree++
  if (!isVue(file)) return null
  const view = preBlanked ?? blankComments(file, content)
  const open = /(^|\n)<template\b/.exec(view)
  if (!open) return null
  const from = open.index + open[0].length
  const to = view.lastIndexOf('</template>')
  if (to <= from) return null
  const rawTpl = view.slice(from, to)
  const tpl = rawTpl.replace(/\{\{[\s\S]*?\}\}/g, (s) => s.replace(/[^\n]/g, ' '))
  const root: TplNode = { tag: '#root', key: '#root', attrs: '', line: 1, bearsWords: false, children: [], parent: null }
  const stack: TplNode[] = [root]
  // the line counter: newlines are counted once, as the cursor moves forward
  let line = view.slice(0, from).split('\n').length
  let cursor = 0
  const at = (pos: number): number => {
    line += (tpl.slice(cursor, pos).match(/\n/g) ?? []).length
    cursor = pos
    return line
  }
  const openGt = tpl.indexOf('>')
  let prevEnd = openGt === -1 ? 0 : openGt + 1
  let i = 0
  while (i < tpl.length) {
    const lt = tpl.indexOf('<', i)
    if (lt === -1) break
    if (lt > prevEnd && stack.length > 1 && /\w/.test(rawTpl.slice(prevEnd, lt))) {
      stack[stack.length - 1]!.bearsWords = true
    }
    const closing = tpl[lt + 1] === '/'
    const name = TAG_NAME.exec(tpl.slice(lt + (closing ? 2 : 1), lt + 202))?.[0]
    if (closing) {
      at(lt)
      const gt = name ? tpl.indexOf('>', lt + 2 + name.length) : -1
      if (!name || gt === -1) {
        at(tpl.length)
        break
      }
      at(gt + 1)
      const key = keyOf(name)
      for (let k = stack.length - 1; k > 0; k--) {
        if (stack[k]!.key === key) {
          for (let m = stack.length - 1; m >= k; m--) {
            if (stack[m]!.bearsWords && stack[m - 1]) stack[m - 1]!.bearsWords = true
          }
          stack.length = k
          break
        }
      }
      prevEnd = gt + 1
      i = gt + 1
      continue
    }
    if (!name) {
      i = lt + 1
      continue
    }
    const tagLine = at(lt)
    // the attributes: up to `>` or `/>`, a quoted value taken whole
    let j = lt + 1 + name.length
    let selfClosing = false
    let closed = false
    while (j < tpl.length) {
      const ch = tpl[j]!
      if (ch === '"' || ch === "'") {
        const e = tpl.indexOf(ch, j + 1)
        j = e === -1 ? tpl.length : e + 1
        continue
      }
      if (ch === '>') {
        j++
        closed = true
        break
      }
      if (ch === '/' && tpl[j + 1] === '>') {
        selfClosing = true
        j += 2
        closed = true
        break
      }
      j++
    }
    at(j)
    i = j
    if (!closed) break
    prevEnd = j
    const key = keyOf(name)
    const attrsEnd = j - (selfClosing ? 2 : 1)
    const node: TplNode = { tag: name, key, attrs: tpl.slice(lt + 1 + name.length, attrsEnd), line: tagLine, bearsWords: false, children: [], parent: stack[stack.length - 1]! }
    node.parent!.children.push(node)
    if (!selfClosing && !VOID_TAGS.has(key)) stack.push(node)
  }
  return root
}

/** an element's attributes by name: `name="v"`, `name='v'` and a bare
 *  `name` (value `''`); a bound `:id` / `v-bind:id` is its own name */
function parseAttrs(attrs: string): Map<string, string> {
  const out = new Map<string, string>()
  const re = /([^\s"'=<>/]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g
  for (const m of attrs.matchAll(re)) out.set(m[1]!, m[2] ?? m[3] ?? m[4] ?? '')
  return out
}

function walkTree(root: TplNode, fn: (n: TplNode) => void): void {
  for (const c of root.children) {
    fn(c)
    walkTree(c, fn)
  }
}

/** the element's real ancestors, nearest first (the synthetic root is
 *  not an element) */
function hasAncestor(n: TplNode, pred: (a: TplNode) => boolean): boolean {
  for (let a = n.parent; a && a.parent; a = a.parent) if (pred(a)) return true
  return false
}

const licensedFor = (set: readonly { path: string }[], file: string): boolean => set.some((x) => x.path === file)

/** the three headers and the resource state, by comparison key */
const HEADER_KEYS = new Set(['TorPageHeader', 'TorPaneHeader', 'TorDetailHeader'].map(keyOf))
const RESOURCE_STATE = keyOf('TorResourceState')
const FILTER = keyOf('TorFilter')
const FILTER_BAR = keyOf('TorFilterBar')
const TOOLBAR_MORE = keyOf('TorToolbarMore')
const LIST_ROW = keyOf('TorListRow')

/** `level="2"` or `:level="2"` on the tag: a level-2 header, which
 *  L26 never counts (any other value, a dynamic one included, is read
 *  at level 1) */
function isLevel2(n: TplNode): boolean {
  const a = parseAttrs(n.attrs)
  for (const name of ['level', ':level', 'v-bind:level']) {
    const v = a.get(name)
    if (v !== undefined && v.trim() === '2') return true
  }
  return false
}

/** L27's title-named compounds of a selector: an `h1`, or a class that
 *  starts with `title` or ends in `-title` */
function titleCompounds(selector: string): string[] {
  const out: string[] = []
  for (const part of selector.split(',')) {
    for (const c of selectorCompounds(part)) {
      if (typeOf(c) === 'h1' || classesOf(c).some((cls) => /^title/.test(cls) || /-title$/.test(cls))) out.push(c)
    }
  }
  return out
}

/** a selector that names a column head, wherever it names it: the `th`
 *  tag (`.grid th`, `th button`, `:deep(th)`) or the columnheader role */
const COLUMN_HEAD = /(?:^|[\s>+~(,])th(?![\w-])|\[\s*role\s*=\s*["']?columnheader["']?\s*\]/i

/** L32's by-form license: `.tor-eyebrow`, or a label at 2xs/xs with the
 *  caps tracking (keyed on SIZE and TRACKING, never on the text colour).
 *  A column head is licensed by no form (openspec refine-shell-and-tables,
 *  R7), so it is refused before either is read */
function uppercaseLicensedByForm(rule: CssRule): boolean {
  if (COLUMN_HEAD.test(rule.selector)) return false
  const compounds = rule.selector.split(',').flatMap(selectorCompounds)
  if (compounds.some((c) => classesOf(c).includes('tor-eyebrow'))) return true
  return (
    declares(rule.body, 'font-size', String.raw`var\(--tor-text-(?:2xs|xs)\)`) &&
    declares(rule.body, 'letter-spacing', String.raw`var\(--tor-tracking-caps\)`)
  )
}

/** L36's two parity sites, named by the law: Allure's capitalized word
 *  in the counts row (TorStatusCount) and in the report's result-status
 *  line (ComposedResultDetail) */
const L36_PARITY_FILES = ['web/src/components/ui/TorStatusCount.vue', 'web/src/components/report/ComposedResultDetail.vue']

/** L30's structural arm: the row tags and the list containers */
const ROW_KEYS = new Set(['tr', 'li', 'a', 'routerlink'])
const LIST_TAGS = new Set(['tbody', 'ul', 'ol'])
const LIST_ROLES = new Set(['list', 'tree', 'treegrid', 'table'])
const isListContainer = (n: TplNode): boolean => {
  if (LIST_TAGS.has(n.key)) return true
  const role = parseAttrs(n.attrs).get('role')
  return role !== undefined && LIST_ROLES.has(role)
}

/** a hand row root's two arms (L30's structural grammar): a native row
 *  tag carrying `v-for` itself, or a TREE ROW — a native row tag
 *  carrying `role="treeitem"` whose repetition rides an ancestor
 *  `<template v-for>` (the ancestor arm openspec
 *  unify-defects-runs-anatomy adds: the registry's hand group row sat
 *  under `<template v-for="g in groups">`, so the `v-for` arm never
 *  read it). A plain note or an auxiliary item under the same template
 *  carries no treeitem role and is no tree row. */
const isHandRowRoot = (n: TplNode): boolean => {
  if (!ROW_KEYS.has(n.key)) return false
  const attrs = parseAttrs(n.attrs)
  if (attrs.has('v-for')) return true
  return attrs.get('role') === 'treeitem' && hasAncestor(n, (a) => a.key === 'template' && parseAttrs(a.attrs).has('v-for'))
}
/** the hand row the message names: the tag and how it repeats */
const handRowName = (n: TplNode): string =>
  parseAttrs(n.attrs).has('v-for') ? `<${n.tag} v-for>` : `<${n.tag} role="treeitem"> under a <template v-for>`

/** L35: the branch an element takes in a v-if chain */
function branchOf(n: TplNode): 'if' | 'else-if' | 'else' | null {
  const a = parseAttrs(n.attrs)
  if (a.has('v-if')) return 'if'
  if (a.has('v-else-if')) return 'else-if'
  if (a.has('v-else')) return 'else'
  return null
}

const EMPTY_STATE = keyOf('TorEmptyState')

/** a pane root: the element carries the pane's `role="region"` or
 *  `role="group"`, or its `data-testid` */
function isPaneRoot(n: TplNode): boolean {
  const a = parseAttrs(n.attrs)
  if (a.has('data-testid')) return true
  const role = a.get('role')
  return role === 'region' || role === 'group'
}

/** the pane root of an element: its nearest ancestor that is one, else
 *  the file's root template */
function paneRootOf(root: TplNode, n: TplNode): TplNode {
  for (let a = n.parent; a && a !== root; a = a.parent) if (isPaneRoot(a)) return a
  return root
}

/** a node's children in their v-if chains: one group per chain, one per
 *  child outside any chain */
function chainGroups(node: TplNode): TplNode[][] {
  const groups: TplNode[][] = []
  let chain: TplNode[] | null = null
  for (const child of node.children) {
    const b = branchOf(child)
    if (b === 'if') {
      chain = [child]
      groups.push(chain)
    } else if (chain && b !== null) {
      chain.push(child)
      if (b === 'else') chain = null
    } else {
      groups.push([child])
      chain = null
    }
  }
  return groups
}

const contains = (node: TplNode, s: TplNode): boolean => {
  for (let a: TplNode | null = s; a; a = a.parent) if (a === node) return true
  return false
}

/** the most `belongs` elements that can RENDER together inside `node`:
 *  the node itself, plus per child either the child's own count or the
 *  MAXIMUM over a v-if chain's branches (L35's ruling: tags in mutually
 *  exclusive branches count once, so a pane whose states alternate on
 *  one root holds one) */
function renderedCount(node: TplNode, belongs: (n: TplNode) => boolean): number {
  const groups = chainGroups(node)
  let total = belongs(node) ? 1 : 0
  for (const g of groups) total += Math.max(...g.map((c) => renderedCount(c, belongs)))
  return total
}

/** the most `belongs` elements that render together WITH `s` rendered:
 *  every chain on the path down to `s` takes the branch that holds `s`,
 *  every other chain its maximum. A state is reported only when this is
 *  above one, so a pane's legitimate alternating state (on the root's own
 *  chain) is never named beside a planted second in another branch. */
function renderedWith(node: TplNode, belongs: (n: TplNode) => boolean, s: TplNode): number {
  if (!contains(node, s)) return renderedCount(node, belongs)
  let total = belongs(node) ? 1 : 0
  for (const g of chainGroups(node)) {
    const onPath = g.find((c) => contains(c, s))
    total += onPath ? renderedWith(onPath, belongs, s) : Math.max(...g.map((c) => renderedCount(c, belongs)))
  }
  return total
}

/** the overlays: a paragraph inside one is a menu's, a picker's or a
 *  preview's "nothing here", not a pane's empty state (L35) */
const OVERLAY_KEYS = new Set(['TorPopover', 'TorSheet', 'TorDialog', 'NPopover', 'NDropdown', 'NDrawer', 'NModal', 'NDialog', 'NTooltip'].map(keyOf))
const OVERLAY_ROLES = new Set(['dialog', 'menu', 'listbox', 'tooltip'])

/** L35's prose empty paragraph, the PINNED reading: a `<p>` with a
 *  static `class` attribute naming empty, none or nothing (a `<p>` with
 *  no class attribute is not read; a `:class` binding is not read here:
 *  L35 reads the static attribute alone), carrying no `aria-busy`,
 *  outside every overlay */
function isEmptyProse(n: TplNode): boolean {
  if (n.key !== 'p') return false
  const a = parseAttrs(n.attrs)
  const cls = a.get('class')
  if (cls === undefined || a.has('aria-busy')) return false
  if (!cls.split(/\s+/).some((t) => /(?:empty|none|nothing)/i.test(t))) return false
  return !hasAncestor(n, (x) => OVERLAY_KEYS.has(x.key) || OVERLAY_ROLES.has(parseAttrs(x.attrs).get('role') ?? ''))
}

/** the anatomy laws, by id: each takes the reach (already filtered by
 *  the runner) and the context saying which view a file belongs to */
export const ANATOMY_SCANS: Record<AnatomyLawId, AnatomyLaw> = {
  /** L26: every migrated routed view renders exactly one page header at
   *  level 1 over its whole reach (the view AND its zone's components:
   *  a Workspace's h1 lives in a lane component), or none when the view
   *  is a resource-state page: it renders `TorResourceState` ALONE (its
   *  template holds no element outside the state's own wrapper chain,
   *  and one state renders at a time; an error branch beside a page's
   *  content is no page header). A level-2 header never counts.
   *  Anything else is the violation, every site named. */
  L26: (files, reach) => {
    const out: Violation[] = []
    for (const view of reach.views) {
      const sites: Violation[] = []
      let alone = false
      for (const [file, content] of files) {
        if (!reach.inReachOf(view, file)) continue
        const root = templateTree(file, content)
        if (!root) continue
        walkTree(root, (n) => {
          if (HEADER_KEYS.has(n.key) && !isLevel2(n)) sites.push({ file, line: n.line, text: '' })
        })
        if (file === view.path) {
          const all: TplNode[] = []
          walkTree(root, (n) => all.push(n))
          const states = all.filter((n) => n.key === RESOURCE_STATE)
          const wraps = (n: TplNode): boolean => states.some((s) => hasAncestor(s, (a) => a === n))
          alone =
            states.length > 0 &&
            renderedCount(root, (n) => n.key === RESOURCE_STATE) === 1 &&
            all.every((n) => n.key === RESOURCE_STATE || wraps(n))
        }
      }
      if (sites.length === 1 || (sites.length === 0 && alone)) continue
      if (sites.length === 0) {
        out.push({
          file: view.path,
          line: 1,
          text: `L26: ${view.path} renders no page header at level 1 in its reach (exactly one of TorPageHeader, TorPaneHeader or TorDetailHeader at level 1, or TorResourceState alone)`,
        })
        continue
      }
      for (const s of sites) {
        out.push({ ...s, text: `L26: a page header at level 1 in the reach of ${view.path}, ${sites.length} in all (exactly one)` })
      }
    }
    return out
  },

  /** L27: no hand page-title rule outside ui/: an `h1` or a title-named
   *  class at `--tor-text-xl` or `--tor-text-md` with weight 600. The
   *  bare `h2` is not in the grammar (Preferences' row-group headings).
   *  Licensed by file: DashboardRuntime.vue's `.focus-title`. */
  L27: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (licensedFor(L27_LICENSED_FILES, file)) continue
      const lines = content.split('\n')
      for (const r of styleRules(file, content)) {
        if (isContainer(r)) continue
        const named = titleCompounds(r.selector)
        if (!named.length) continue
        if (!declares(r.body, 'font-size', String.raw`var\(--tor-text-(?:xl|md)\)`)) continue
        if (!declares(r.body, 'font-weight', '600')) continue
        if (lineIsWaived(lines, r.line - 1, 'L27')) continue
        out.push({ file, line: r.line, text: `L27: ${named.join(', ')} is a hand page-title rule at the xl/md size with weight 600 (the header primitives own the page title)` })
      }
    }
    return out
  },

  /** L28: a TorFilter in the reach sits inside a TorFilterBar (a
   *  `<TorFilter` with no `<TorFilterBar` ancestor is the violation).
   *  Licensed by file: the dashboards edit surface's pickers, and (until
   *  lane C's wrapper) the board's own filter. */
  L28: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (licensedFor(L28_LICENSED_FILES, file)) continue
      const root = templateTree(file, content)
      if (!root) continue
      const lines = content.split('\n')
      walkTree(root, (n) => {
        if (n.key !== FILTER || hasAncestor(n, (a) => a.key === FILTER_BAR)) return
        if (lineIsWaived(lines, n.line - 1, 'L28')) return
        out.push({ file, line: n.line, text: 'L28: a TorFilter outside every TorFilterBar (a filter sits inside its surface\'s bar)' })
      })
    }
    return out
  },

  /** L29: at most one TorFilter per TorFilterBar (the same walk, a count
   *  per bar: the violation names the bar) */
  L29: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      const root = templateTree(file, content)
      if (!root) continue
      walkTree(root, (bar) => {
        if (bar.key !== FILTER_BAR) return
        let filters = 0
        walkTree(bar, (n) => {
          // the nearest bar owns the count: a nested bar's filters are its own
          if (n.key === FILTER && !hasAncestor(n, (a) => a !== bar && a.key === FILTER_BAR)) filters++
        })
        if (filters > 1) out.push({ file, line: bar.line, text: `L29: a TorFilterBar holding ${filters} TorFilter (at most one per bar)` })
      })
    }
    return out
  },

  /** L30: list rows are TorListRow. The STRUCTURAL arm reads only the
   *  files a view's entry names (`rows`): a native tr, li, a or
   *  RouterLink carrying `v-for`, OR a tree row (the same tags with
   * `role="treeitem"`, repeated by an ancestor `<template v-for>`;
   *  openspec unify-defects-runs-anatomy, design 3 row L30), whose
   *  nearest list container is a tbody, ul, ol or a list/tree/treegrid/
   *  table role, with no TorListRow between, is a hand row root. The
   *  same element anywhere else in the reach is a combobox option, a
   *  tab, a chip or a sub-nav item and passes; so does a note or an
   *  auxiliary item under a repeating template (none is a tree row).
   *  The CSS arm stays reach-wide: no file outside ui/ redeclares
   *  `--tor-row-height` or declares `.tor-row-on`. */
  L30: (files, reach) => {
    const out: Violation[] = []
    for (const view of reach.views) {
      for (const rows of view.rows) {
        if (!files.has(rows) || !reach.inReachOf(view, rows)) continue
        const root = templateTree(rows, files.get(rows)!)
        if (!root) continue
        walkTree(root, (n) => {
          if (!isHandRowRoot(n)) return
          for (let a = n.parent; a && a.parent; a = a.parent) {
            if (a.key === LIST_ROW) return
            if (!isListContainer(a)) continue
            out.push({ file: rows, line: n.line, text: `L30: a hand row root (${handRowName(n)}) in ${rows}, a rows file of ${view.path} (rows are TorListRow)` })
            return
          }
        })
      }
    }
    for (const [file, content] of files) {
      const lines = content.split('\n')
      for (const r of styleRules(file, content)) {
        if (isContainer(r)) continue
        const redeclared = declares(r.body, '--tor-row-height', '[^;{}]+')
        const rowOn = r.selector.split(',').some((part) => selectorCompounds(part).some((c) => classesOf(c).includes('tor-row-on')))
        if (!redeclared && !rowOn) continue
        if (lineIsWaived(lines, r.line - 1, 'L30')) continue
        const what = redeclared ? 'redeclares --tor-row-height' : 'declares .tor-row-on'
        out.push({ file, line: r.line, text: `L30: ${r.selector.trim()} ${what} outside ui/ (TorListRow owns the row height and its on state)` })
      }
    }
    return out
  },

  /** L31: a TorDetailHeader passes its entity id (`id=` or `:id=` on
   *  the tag; the chip renders the short form with the full id in its
   *  title) */
  L31: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      const root = templateTree(file, content)
      if (!root) continue
      const lines = content.split('\n')
      walkTree(root, (n) => {
        if (n.key !== 'tordetailheader') return
        const a = parseAttrs(n.attrs)
        if (a.has('id') || a.has(':id') || a.has('v-bind:id')) return
        if (lineIsWaived(lines, n.line - 1, 'L31')) return
        out.push({ file, line: n.line, text: 'L31: a TorDetailHeader without id (its subject has an entity id: pass id and kind, so the chip renders)' })
      })
    }
    return out
  },

  /** L32: no `text-transform: uppercase` outside ui/, except the
   *  licensed set: by form (the grammar) or by file (the list); no form
   *  licenses a column head */
  L32: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (licensedFor(L32_LICENSED_FILES, file)) continue
      const lines = content.split('\n')
      for (const r of styleRules(file, content)) {
        if (isContainer(r)) continue
        if (!declares(r.body, 'text-transform', 'uppercase')) continue
        if (uppercaseLicensedByForm(r)) continue
        if (lineIsWaived(lines, r.line - 1, 'L32')) continue
        const why = COLUMN_HEAD.test(r.selector)
          ? 'on a column head (a column head is sentence case)'
          : 'outside the licensed set (a section heading is TorSection; the one licensed uppercase style is .tor-eyebrow)'
        out.push({ file, line: r.line, text: `L32: ${r.selector.trim()} declares text-transform: uppercase ${why}` })
      }
    }
    return out
  },

  /** L33: at most one TorToolbarMore per header (TorPageHeader,
   *  TorPaneHeader, TorDetailHeader), and none beside a header in the
   *  same row (a second page menu) */
  L33: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      const root = templateTree(file, content)
      if (!root) continue
      walkTree(root, (n) => {
        if (n.key !== TOOLBAR_MORE) return
        const header = (() => {
          for (let a = n.parent; a && a.parent; a = a.parent) if (HEADER_KEYS.has(a.key)) return a
          return null
        })()
        if (header) {
          // inside a header: the first is the header's own, each further one is a second menu
          const more = [] as TplNode[]
          walkTree(header, (x) => {
            if (x.key === TOOLBAR_MORE && !hasAncestor(x, (a) => a !== header && HEADER_KEYS.has(a.key))) more.push(x)
          })
          if (more.indexOf(n) > 0) out.push({ file, line: n.line, text: `L33: a second TorToolbarMore inside <${header.tag}> (at most one per header)` })
          return
        }
        const beside = !!n.parent && n.parent.children.some((c) => c !== n && HEADER_KEYS.has(c.key))
        if (beside) out.push({ file, line: n.line, text: 'L33: a TorToolbarMore beside a header in the same row (a second page menu; the header holds the one)' })
      })
    }
    return out
  },

  /** L34: the count line comes from the header's `count` prop. A hand
   *  count line is a `.subtitle`, `.page-subtitle` or `.page-count` RULE
   *  in the VIEW file's style blocks (never a template element, and
   *  never a zone component's: a badge count and a row's meta line are
   *  not count lines) */
  L34: (files, reach) => {
    const out: Violation[] = []
    const COUNT_CLASSES = new Set(['subtitle', 'page-subtitle', 'page-count'])
    for (const view of reach.views) {
      const content = files.get(view.path)
      if (content === undefined) continue
      const lines = content.split('\n')
      for (const r of styleRules(view.path, content)) {
        if (isContainer(r)) continue
        const named = r.selector.split(',').flatMap(selectorCompounds).flatMap((c) => classesOf(c)).filter((cls) => COUNT_CLASSES.has(cls))
        if (!named.length) continue
        if (lineIsWaived(lines, r.line - 1, 'L34')) continue
        out.push({ file: view.path, line: r.line, text: `L34: .${named[0]} is a hand count line in the view (the header's count prop renders it)` })
      }
    }
    return out
  },

  /** L35: at most one TorEmptyState RENDERS per pane root (the nearest
   *  ancestor carrying the pane's role or its data-testid, else the
   *  file's root; exclusive branches count once), and no prose empty
   *  paragraph stands as a pane's empty state: by file, in the rows
   *  files the entry names; by sole content, anywhere in the reach. */
  L35: (files, reach) => {
    const out: Violation[] = []
    const treeOf = (file: string, content: string): TplNode | null => templateTree(file, content)
    // the states, per pane root
    for (const [file, content] of files) {
      const root = treeOf(file, content)
      if (!root) continue
      const states: TplNode[] = []
      walkTree(root, (n) => {
        if (n.key === EMPTY_STATE) states.push(n)
      })
      for (const r of new Set(states.map((s) => paneRootOf(root, s)))) {
        const belongs = (n: TplNode): boolean => n.key === EMPTY_STATE && paneRootOf(root, n) === r
        // the states that render beside another: each is named with how many can render at once
        for (const s of states.filter((x) => paneRootOf(root, x) === r)) {
          const count = renderedWith(r, belongs, s)
          if (count <= 1) continue
          const where = r === root ? 'the file\'s root template' : `<${r.tag}> at line ${r.line}`
          out.push({ file, line: s.line, text: `L35: TorEmptyState under one pane root (${where}) with ${count} rendered at once (one per pane)` })
        }
      }
    }
    // the prose: prong 1 reads the rows files whole, prong 2 every other
    // file of the reach (a rows file is never read twice)
    const rowsFiles = new Set<string>()
    for (const view of reach.views) {
      for (const rows of view.rows) {
        if (!files.has(rows) || !reach.inReachOf(view, rows)) continue
        rowsFiles.add(rows)
        const root = treeOf(rows, files.get(rows)!)
        if (!root) continue
        walkTree(root, (n) => {
          if (!isEmptyProse(n)) return
          out.push({ file: rows, line: n.line, text: `L35: a prose empty paragraph (<p class="${parseAttrs(n.attrs).get('class')}">) in ${rows}, a rows file of ${view.path} (the empty state is TorEmptyState)` })
        })
      }
    }
    for (const [file, content] of files) {
      if (rowsFiles.has(file)) continue
      const root = treeOf(file, content)
      if (!root) continue
      walkTree(root, (n) => {
        if (!isEmptyProse(n)) return
        const r = paneRootOf(root, n)
        if (r.children.length !== 1 || r.children[0] !== n) return
        const where = r === root ? 'the file\'s root template' : `<${r.tag}> at line ${r.line}`
        out.push({ file, line: n.line, text: `L35: a prose empty paragraph (<p class="${parseAttrs(n.attrs).get('class')}">) as the only child element of a pane root (${where}) (the empty state is TorEmptyState)` })
      })
    }
    return out
  },

  /** L36: the status word's case, the CSS arm alone: any
   *  `text-transform: capitalize` in the reach, outside the two parity
   *  files the law names and the licensed plane chip. No JavaScript
   *  arm: a capitalizing call cannot tell a status from a category
   *  label, a sentence-case title or an id. */
  L36: (files) => {
    const out: Violation[] = []
    for (const [file, content] of files) {
      if (L36_PARITY_FILES.includes(file) || licensedFor(L36_LICENSED_FILES, file)) continue
      const lines = content.split('\n')
      for (const r of styleRules(file, content)) {
        if (isContainer(r)) continue
        if (!declares(r.body, 'text-transform', 'capitalize')) continue
        if (lineIsWaived(lines, r.line - 1, 'L36')) continue
        out.push({ file, line: r.line, text: `L36: ${r.selector.trim()} declares text-transform: capitalize (a status word is the palette's lowercase word; TorStatusChip owns it)` })
      }
    }
    return out
  },
}

/** zones.md's fenced `zone` blocks, as matchers (the glob grammar of the
 *  file's rule 5 and of scripts/check-design-zones.sh: `**` any depth
 *  including none, `*` within one segment, a leading `!` removes from
 *  its own block, `#` starts a comment) */
export interface ZoneBlock {
  name: string
  matches(path: string): boolean
}

function globToRe(glob: string): RegExp {
  const DS = '\u0001' // the ** sentinel: never a path character
  let g = glob.replace(/[\\.[\]^$(){}?+|]/g, '\\$&')
  g = g.replace(/\*\*/g, DS).replace(/\*/g, '[^/]*').split(DS).join('.*')
  return new RegExp(`^${g}$`)
}

export function parseZones(zonesMd: string): ZoneBlock[] {
  const out: ZoneBlock[] = []
  let pos: RegExp[] = []
  let neg: RegExp[] = []
  let open = false
  const close = (): void => {
    if (!open) return
    const p = pos
    const n = neg
    out.push({ name, matches: (path) => p.some((re) => re.test(path)) && !n.some((re) => re.test(path)) })
    open = false
  }
  let name = ''
  for (const raw of zonesMd.split('\n')) {
    if (raw.startsWith('```zone')) {
      close()
      name = raw.replace(/^```zone[ \t]+/, '').split(/[ \t]/)[0] || 'UNNAMED'
      pos = []
      neg = []
      open = true
      continue
    }
    if (raw.startsWith('```')) {
      close()
      continue
    }
    if (!open) continue
    const line = raw.replace(/[ \t]*#.*$/, '').trim()
    if (!line) continue
    if (line.startsWith('!')) neg.push(globToRe(line.slice(1).trim()))
    else pos.push(globToRe(line))
  }
  close()
  return out
}

/** the reach of the anatomy laws, as predicates: a listed view's own
 *  file, plus every web/src/components/** file its zone's block in
 *  zones.md names (ui/ excepted: the primitives are the law's source),
 *  minus the kept files. A view's zone is the LAST block naming it
 *  (zones.md rule 4: a later bucket is the current owner, the earlier
 *  one its hand-over); a view no block names has its file alone, which
 *  the gate reports (the orphan rule: a zones.md update, never a silent
 *  narrow reach). */
export interface Reach {
  /** the zones.md block a listed view resolves to, or null */
  zoneOf(view: MigratedView): string | null
  inReachOf(view: MigratedView, file: string): boolean
  inReach(file: string): boolean
}

export function reachOf(views: readonly MigratedView[], zonesMd: string, kept: readonly { path: string }[] = []): Reach {
  const blocks = parseZones(zonesMd)
  const keptSet = new Set(kept.map((k) => k.path))
  const zoneable = (f: string): boolean => f.startsWith('web/src/components/') && !f.startsWith('web/src/components/ui/') && !keptSet.has(f)
  const blockOf = new Map<string, ZoneBlock | null>()
  for (const v of views) {
    const naming = blocks.filter((b) => b.matches(v.path))
    blockOf.set(v.path, naming.length ? naming[naming.length - 1]! : null)
  }
  const inReachOf = (view: MigratedView, file: string): boolean =>
    file === view.path || (zoneable(file) && (blockOf.get(view.path)?.matches(file) ?? false))
  return {
    zoneOf: (view) => blockOf.get(view.path)?.name ?? null,
    inReachOf,
    inReach: (file) => views.some((v) => inReachOf(v, file)),
  }
}

/** the MIGRATED_VIEWS list as a migratedViews.ts text declares it: the
 *  entries' `path` strings in order (strings and comments skipped, the
 *  brackets walked), or null when the text declares no list */
export function migratedPaths(text: string): string[] | null {
  const open = /(?:export\s+)?const\s+MIGRATED_VIEWS\b[^=]*=\s*\[/.exec(text)
  if (!open) return null
  const from = open.index + open[0].length
  let depth = 1
  let i = from
  let quote: string | null = null
  // the list's text with its comments blanked: a `path:` in prose inside
  // a comment is no entry
  let clean = ''
  for (; i < text.length; i++) {
    const c = text[i]!
    const d = text[i + 1]
    if (quote) {
      clean += c
      if (c === '\\') {
        clean += d ?? ''
        i++
      } else if (c === quote) quote = null
      continue
    }
    if (c === "'" || c === '"' || c === '`') {
      quote = c
      clean += c
      continue
    }
    if (c === '/' && d === '/') {
      const e = text.indexOf('\n', i)
      if (e === -1) break
      clean += ' '
      i = e
      continue
    }
    if (c === '/' && d === '*') {
      const e = text.indexOf('*/', i + 2)
      if (e === -1) break
      clean += ' '
      i = e + 1
      continue
    }
    clean += c
    if (c === '[' || c === '{') depth++
    else if (c === ']' || c === '}') {
      depth--
      if (depth === 0) break
    }
  }
  return [...clean.matchAll(/\bpath\s*:\s*(['"])(.*?)\1/g)].map((m) => m[2]!)
}

/** THE GROWTH CHECK'S PURE COMPARISON (the list only grows): both texts
 *  parsed as the list, returning the base paths the working list lacks.
 *  A path that left with nothing added is named. ONE path gone and ONE
 *  path added is a RENAME only when the gone path's FILE is gone too (a
 *  removal and an addition in one commit, whose reason belongs in the
 *  commit message, which no scan reads): a gone path whose file still
 *  exists beside one added is a SWAP, never a rename, and is named. The
 *  `exists` reader answers for the working tree (injected; by default
 *  nothing exists, so the one-gone-one-added pair reads as a rename).
 *  The unit tests pin every reading. Null when the base text declares
 *  no list (the gate skips there, never green). No git read is involved. */
export function missingSince(baseText: string, workingText: string, exists: (path: string) => boolean = () => false): string[] | null {
  const base = migratedPaths(baseText)
  if (!base) return null
  const working = migratedPaths(workingText) ?? []
  const gone = base.filter((p) => !working.includes(p))
  const added = working.filter((p) => !base.includes(p))
  // a rename: the one gone path's FILE is gone too; a gone path whose
  // file still exists beside one added is a swap, never a rename
  if (gone.length === 1 && added.length === 1 && !exists(gone[0]!)) return []
  return gone
}

/** THE CLOSEOUT'S PURE COMPARISON (add-ui-page-anatomy task 5, 2026-12-04:
 *  the assertion is ON): the page views in neither list (`missing`) and
 *  the listed paths that are no page view (`unknown`), both sorted.
 *  Until task 5 the gate printed the missing set and skipped; a gap in
 *  either direction fails the gate now. The unit tests pin both. */
export function closeoutGaps(
  pages: readonly string[],
  migrated: readonly string[],
  exempt: readonly string[],
): { missing: string[]; unknown: string[] } {
  const listed = new Set([...migrated, ...exempt])
  const pageSet = new Set(pages)
  return {
    missing: [...pageSet].filter((p) => !listed.has(p)).sort(),
    unknown: [...listed].filter((p) => !pageSet.has(p)).sort(),
  }
}

/** ── the SFC top-level reader (L39, the grammar's line G8; openspec
 *  fix-phone-tier-report-and-picker-defects, design 7) ────────────────────
 *  A `.vue` file's TOP LEVEL: a block opens at a top-level `<template`,
 *  `<script`, `<style` or custom block and closes at its matching closing
 *  tag — a template's nested templates by depth (a self-closing tag closes
 *  itself), a style block at its `</style>`, a script or custom block at
 *  its own closer. A COMMENT is not text, outside every block (HTML
 *  `<!--` … `-->` or a block comment `/*` … `*` `/`: three files under
 *  web/src open with one before their first block, and eight carry one
 *  between blocks). Any other non-whitespace text outside every block is a
 *  violation — one per text run, a run ending at the next `<` or comment
 *  opener — named by the file and the text's FIRST line. Three shapes red
 *  each besides: a closing tag with no block open (`</style>` after the
 *  last block is the lived shape), a `<style` opened INSIDE AN OPEN STYLE
 *  BLOCK (a `<style>` element a template renders is HTML the component
 *  draws, no style block: the nested opener reads a style block alone),
 *  and a block left open at the end of the file. An unclosed comment
 *  reads as text from its opener (nothing can say where it meant to end).
 *  WHY: the SFC compiler drops top-level text in silence — a rule after
 *  the last `</style>` never reaches the built CSS, and no style reader
 *  that reads the blocks sees it. THE REMEDY IS THE MOVE (the rule inside
 *  a style block, its values unchanged), so the law takes no waiver: the
 *  ratchet's generic marker is never consulted. */
export function textOutsideBlocks(file: string, content: string): Violation[] {
  const out: Violation[] = []
  const n = content.length
  const line = (pos: number): number => content.slice(0, pos).split('\n').length
  const push = (shape: string, pos: number, detail: string): void => {
    out.push({ file, line: line(pos), text: `${detail} — ${shape} (L39: no rule outside a style block; the remedy is the move)` })
  }
  const BLOCK = /<([A-Za-z][\w.-]*)(?=[\s/>])/
  const CLOSER = /<\/([A-Za-z][\w.-]*)\s*>/
  const TEMPLATE_TAG = /<template(?=[\s/>])|<\/template>/g
  const STYLE_OPENER = /<style(?=[\s/>])/
  let i = 0
  while (i < n) {
    const ch = content[i]!
    if (/\s/.test(ch)) {
      i += 1
      continue
    }
    if (content.startsWith('<!--', i)) {
      const end = content.indexOf('-->', i + 4)
      if (end === -1) {
        push('an unclosed HTML comment', i, '<!--')
        i = n
      } else i = end + 3
      continue
    }
    if (content.startsWith('/*', i)) {
      const end = content.indexOf('*/', i + 2)
      if (end === -1) {
        push('an unclosed block comment', i, '/*')
        i = n
      } else i = end + 2
      continue
    }
    if (content.startsWith('</', i)) {
      const m = CLOSER.exec(content.slice(i, i + 200))
      push('a closing tag with no block open', i, m ? `</${m[1]}>` : content.slice(i, i + 12))
      i += m ? m[0].length : 2
      continue
    }
    if (ch !== '<') {
      let j = i
      while (j < n && content[j] !== '<' && !content.startsWith('/*', j) && !content.startsWith('<!--', j)) j += 1
      // the text's FIRST line names the run (a rule's selector line, a
      // stray word): never the whole run, never its comment lines
      push('text outside every block', i, (content.slice(i, j).match(/^\s*([^\n]*)/)![1] ?? '').trim().slice(0, 60))
      i = j
      continue
    }
    const m = BLOCK.exec(content.slice(i, i + 200))
    if (!m) {
      push('text outside every block', i, content.slice(i, i + 12))
      i += 1
      continue
    }
    const name = m[1]!
    const gt = content.indexOf('>', i + m[0].length)
    if (gt === -1) {
      push(`the <${name}> block left open at the end of the file`, i, `<${name}`)
      i = n
      continue
    }
    if (content[gt - 1] === '/') {
      i = gt + 1
      continue
    }
    if (name === 'template') {
      let depth = 1
      let j = gt + 1
      TEMPLATE_TAG.lastIndex = j
      while (depth && j < n) {
        const mm = TEMPLATE_TAG.exec(content)
        if (!mm) {
          j = n
          break
        }
        if (mm[0] === '</template>') {
          depth -= 1
          j = mm.index + mm[0].length
        } else {
          const innerGt = content.indexOf('>', mm.index + mm[0].length)
          j = mm.index + mm[0].length
          if (!(innerGt !== -1 && content[innerGt - 1] === '/')) depth += 1
        }
      }
      if (depth) push('the <template> block left open at the end of the file', i, '<template')
      i = j
    } else if (name === 'style') {
      // THE SFC TOKENIZER's LAW (RAWTEXT): the FIRST closing tag ends the
      // block — a comment hides no closer (verified against
      // vue/compiler-sfc: `/* … </style> … */` truncates the block there,
      // and the rest of the block reads as top-level text) — while a
      // `<style` inside a comment opens nothing (the same compiler keeps
      // the block whole): the nested opener is read outside comments alone
      let j = gt + 1
      for (;;) {
        const close = content.indexOf('</style>', j)
        const end = close === -1 ? n : close
        let nestedAt = -1
        let nestedLen = 0
        for (let k = j; k < end;) {
          // the nearer of a comment's opener and a tag's bracket decides the next step
          const commentAt = content.indexOf('/*', k)
          const bracketAt = content.indexOf('<', k)
          if (commentAt !== -1 && commentAt < end && (bracketAt === -1 || commentAt < bracketAt)) {
            const commentEnd = content.indexOf('*/', commentAt + 2)
            k = commentEnd === -1 || commentEnd + 2 > end ? end : commentEnd + 2
            continue
          }
          if (bracketAt === -1 || bracketAt >= end) break
          const opener = STYLE_OPENER.exec(content.slice(bracketAt, Math.min(end, bracketAt + 200)))
          if (opener) {
            nestedAt = bracketAt
            nestedLen = opener[0].length
            break
          }
          k = bracketAt + 1
        }
        if (nestedAt !== -1) {
          push('a <style opened inside an open style block', nestedAt, '<style')
          j = nestedAt + nestedLen
          continue
        }
        if (close === -1) {
          push('the <style> block left open at the end of the file', i, '<style')
          j = n
        } else j = close + '</style>'.length
        break
      }
      i = j
    } else {
      const closer = `</${name}>`
      const close = content.indexOf(closer, gt + 1)
      if (close === -1) {
        push(`the <${name}> block left open at the end of the file`, i, `<${name}`)
        i = n
      } else i = close + closer.length
    }
  }
  return out
}

/** one at-rest fill placement reaching a mounted component's muted root (G7) */
export interface CrossFilePlacement {
  /** the fill rule's last compound (e.g. `.rdl-cand.active`, `.rdl-primary`) */
  fill: string
  /** true when the fill sits on the mount element itself (G1), false for an ancestor (G5) */
  sameElement: boolean
  /** true when withdrawn by G1 (same element) or G5 (ancestor) */
  withdrawn: boolean
}

/** one mounted component's muted root rule sitting under at least one at-rest fill (G7) */
export interface CrossFileEntry {
  /** parent file (repo-relative, web/-prefixed) */
  parent: string
  /** 1-based line of the mount tag in the parent's template */
  mountLine: number
  /** mount tag name as written */
  mountTag: string
  /** resolved child component file (repo-relative, web/-prefixed) */
  child: string
  /** child's muted root rule selector (trimmed) */
  rule: string
  /** 1-based line of the rule in the child's file */
  ruleLine: number
  /** at-rest fill placements reaching this mount */
  placements: CrossFilePlacement[]
  /** true when at least one placement is not withdrawn */
  violates: boolean
}

/** per-call helper-invocation counts for `l21CrossFilePlacementsWithCounts`
 *  (F1 cost pin: bounds blanking and parsing to at most once per .vue file) */
export interface CrossFileScanCounts {
  blankComments: number
  templateTree: number
  vueComponentImports: number
  styleBlocks: number
}

let activeScanCounts: CrossFileScanCounts | null = null

/** run `l21CrossFilePlacements` while counting invocations of `blankComments`,
 *  `templateTree`, `vueComponentImports` and `styleBlocks` (the cost pin's
 *  pure oracle — zero module-level cache, identical entries). */
export function l21CrossFilePlacementsWithCounts(files: Files): {
  entries: CrossFileEntry[]
  counts: CrossFileScanCounts
} {
  const counts: CrossFileScanCounts = { blankComments: 0, templateTree: 0, vueComponentImports: 0, styleBlocks: 0 }
  const prev = activeScanCounts
  activeScanCounts = counts
  try {
    return { entries: l21CrossFilePlacements(files), counts }
  } finally {
    activeScanCounts = prev
  }
}

/** G7 (L21, the cross-file arm; fix-contrast-gate-mechanics, design 4):
 *  pure helper exposing every at-rest cross-file placement on a file set
 *  (parent, mount line, child file, child muted root rule, each placement
 *  withdrawn or not). `LAW_SCANS.L21` consumes this same result directly. */
export function l21CrossFilePlacements(files: Files): CrossFileEntry[] {
  const staticClassesOf = (n: TplNode): string[] => {
    const statik = parseAttrs(n.attrs).get('class')
    return (statik ?? '').split(/\s+/).filter((c) => c && !c.startsWith('{') && !c.includes('{{'))
  }
  /** root branches: the template's first top-level element and every
   *  top-level element continuing its conditional chain (`v-else-if`, `v-else`) */
  const rootBranches = (tree: TplNode): TplNode[] => {
    const first = tree.children[0]
    if (!first) return []
    const out: TplNode[] = [first]
    for (const c of tree.children.slice(1)) {
      const a = parseAttrs(c.attrs)
      if (a.has('v-else-if') || a.has('v-else')) out.push(c)
      else break
    }
    return out
  }
  /** a branch's rendered root: the branch itself when it carries a static
   *  class, else the first element along its first-child chain that does —
   *  traversing ONLY through built-in wrappers or another component's mount,
   *  never through a plain HTML element */
  const renderedRoot = (n: TplNode, childImports: Map<string, string>): TplNode | null => {
    let x: TplNode | undefined = n
    while (x) {
      if (staticClassesOf(x).length > 0) return x
      if (!L21_BUILTIN_WRAPPERS.has(x.key) && !/^[A-Z]/.test(x.tag) && !childImports.has(x.key)) return null
      x = x.children[0]
    }
    return null
  }

  interface ChildMutedRootRule {
    block: CssBlock
    selector: string
    line: number
    parts: string[][]
  }
  interface ChildMutedComponent {
    rootClasses: string[]
    mutedRootRules: ChildMutedRootRule[]
    contenders: { block: CssBlock; maxClasses: number }[]
  }

  // Pass 1: blank, parse template, and read imports ONCE per .vue file
  // (stored in a per-call local map — 100% pure, no module-level cache);
  // index every component's root classes and its G7 muted root rules +
  // child-side contenders (skipping styleBlocks when rootClasses is empty,
  // no branch bears words, or the file does not mention
  // `--color-text-muted`).
  const parsed = new Map<string, { tree: TplNode; imports: Map<string, string> }>()
  const componentRoots = new Map<string, string[]>()
  const mutedComponents = new Map<string, ChildMutedComponent>()
  for (const [file, content] of files) {
    if (!src(file) || !isVue(file)) continue
    const view = blankComments(file, content)
    const tree = templateTree(file, content, view)
    if (!tree) continue
    const branches = rootBranches(tree)
    if (!branches.length) continue
    const childImports = vueComponentImports(file, content, view)
    parsed.set(file, { tree, imports: childImports })
    const rendered = branches.map((b) => renderedRoot(b, childImports))
    const perBranchStatic = rendered.map((r) => (r ? staticClassesOf(r) : []))
    const rootClasses = new Set<string>(perBranchStatic[0] ?? [])
    for (const bc of perBranchStatic.slice(1)) {
      for (const c of [...rootClasses]) if (!bc.includes(c)) rootClasses.delete(c)
    }
    if (rootClasses.size) componentRoots.set(file, [...rootClasses])
    const anyBranchBearsWords = rendered.some((r) => r !== null && r.bearsWords)
    if (!rootClasses.size || !anyBranchBearsWords || !content.includes('--color-text-muted')) continue
    const blocks = styleBlocks(file, content)
    if (!blocks.length) continue
    const branchUnion = new Set<string>(rendered.flatMap((r) => (r ? elementClasses(r.attrs) : [])))
    const childLines = content.split('\n')
    const contenders: { block: CssBlock; maxClasses: number }[] = []
    const mutedRootRules: ChildMutedRootRule[] = []
    for (const b of blocks) {
      if (!L21_MUTED_COLOR.test(b.body)) continue
      const parts = b.selector.split(',').map((s) => s.trim()).filter(Boolean)
      if (!parts.length || !parts.every((p) => l21ClassOnly(p))) continue
      const partTokens = parts.map(l21ClassTokens)
      if (partTokens.every((toks) => toks.every((c) => branchUnion.has(c)))) {
        contenders.push({ block: b, maxClasses: Math.max(...partTokens.map((t) => t.length)) })
      }
      if (!partTokens.every((toks) => toks.every((c) => rootClasses.has(c)))) continue
      if (/:disabled|aria-disabled|\.disabled\b/.test(b.selector)) continue
      if (lineIsWaived(childLines, b.line - 1, 'L21')) continue
      if (/(?:^|[;{])\s*background(?:-color)?\s*:/.test(b.body)) continue
      mutedRootRules.push({ block: b, selector: b.selector.trim(), line: b.line, parts: partTokens })
    }
    if (mutedRootRules.length) {
      mutedComponents.set(file, { rootClasses: [...rootClasses], mutedRootRules, contenders })
    }
  }
  if (!mutedComponents.size) return []

  // Pass 2: reuse Pass 1's parsed { tree, imports } and evaluate ONLY parents
  // that actually import a component in `mutedComponents`
  const globalFillRules = l21GlobalFillRules(files)
  const entries: CrossFileEntry[] = []
  for (const [file, { tree, imports }] of parsed) {
    if (!imports.size) continue
    let importsMuted = false
    for (const target of imports.values()) {
      if (mutedComponents.has(target)) {
        importsMuted = true
        break
      }
    }
    if (!importsMuted) continue
    const content = files.get(file)!
    const parentBlocks = styleBlocks(file, content)
    const ownFillRules: FillRule[] = []
    for (const b of parentBlocks) {
      if (L21_FILL_BG.test(b.body)) ownFillRules.push(...l21FillRulesOf(b.selector, b.body))
    }
    const allFills = [...ownFillRules, ...globalFillRules]
    if (!allFills.length) continue
    const mutedIdParent = parentBlocks.some(
      (o) => L21_MUTED_COLOR.test(o.body) && /#[A-Za-z_]/.test(o.selector.replace(/\[[^\]]*\]/g, '')),
    )
    const classesOfNode = (x: TplNode): string[] => {
      const own = elementClasses(x.attrs)
      const childPath = imports.get(x.key)
      const inner = childPath ? componentRoots.get(childPath) : undefined
      return inner && inner.length ? [...own, ...inner] : own
    }
    walkTree(tree, (n) => {
      const childPath = imports.get(n.key)
      const comp = childPath ? mutedComponents.get(childPath) : undefined
      if (!childPath || !comp) return
      const mountClasses = classesOfNode(n)
      const own = allFills.filter((r) => r.tokens.every((t) => mountClasses.includes(t)))
      const ancestors: FillRule[] = []
      for (let a = n.parent; a && a.parent; a = a.parent) {
        const ac = classesOfNode(a)
        ancestors.push(...allFills.filter((r) => r.tokens.every((t) => ac.includes(t))))
      }
      const rawPlacements: Placement[] = [
        ...own.map((rule) => ({ rule, sameElement: true })),
        ...ancestors.map((rule) => ({ rule, sameElement: false })),
      ]
      if (!rawPlacements.length) return
      for (const rule of comp.mutedRootRules) {
        const g1Part = (partClasses: string[], r: FillRule): boolean => {
          const primary = partClasses[0] ?? ''
          if (!r.tokens.includes(primary) || r.tokens.length < 2 || !r.paintsOwnColor) return false
          return !parentBlocks.some(
            (o) =>
              L21_MUTED_COLOR.test(o.body) &&
              o.selector.split(',').some((one) => {
                const ownC = l21ClassTokens(selectorCompounds(one).pop() ?? '')
                return r.tokens.every((c) => ownC.includes(c))
              }),
          )
        }
        const g5Part = (partClasses: string[], r: FillRule): boolean => {
          if (mutedIdParent) return false
          const stepClasses = r.tokens.length + partClasses.length
          if (comp.contenders.some((c) => c.block !== rule.block && c.maxClasses >= stepClasses)) return false
          const hasStep = parentBlocks.some(
            (o) =>
              L21_OWN_COLOR.test(o.body) &&
              o.selector.split(',').some((one) => {
                if (L21_CONDITIONAL.test(one)) return false
                const cs = one.trim().split(/\s+/)
                if (cs.length !== 2 || !cs.every(l21ClassOnly)) return false
                const head = l21ClassTokens(cs[0]!)
                const tail = l21ClassTokens(cs[1]!)
                return l21SameClasses(head, r.tokens) && l21SameClasses(tail, partClasses) && head.length + tail.length > partClasses.length
              }),
          )
          if (!hasStep) return false
          const hasParentContender = parentBlocks.some(
            (o) =>
              L21_MUTED_COLOR.test(o.body) &&
              o.selector.split(',').some((one) => {
                const cs = selectorCompounds(one)
                const head = cs.slice(0, -1).flatMap(l21ClassTokens)
                const tail = l21ClassTokens(cs[cs.length - 1] ?? '')
                return r.tokens.length > 0 && partClasses.length > 0 && r.tokens.every((t) => head.includes(t)) && partClasses.every((t) => tail.includes(t))
              }),
          )
          return !hasParentContender
        }
        const placements: CrossFilePlacement[] = rawPlacements.map((p) => ({
          fill: p.rule.lastCompound,
          sameElement: p.sameElement,
          withdrawn: rule.parts.every((partClasses) => (p.sameElement ? g1Part(partClasses, p.rule) : g5Part(partClasses, p.rule))),
        }))
        entries.push({
          parent: file,
          mountLine: n.line,
          mountTag: n.tag,
          child: childPath,
          rule: rule.selector,
          ruleLine: rule.line,
          placements,
          violates: placements.some((p) => !p.withdrawn),
        })
      }
    })
  }
  return entries
}

/** every law id, in order: the ratchet's (L1 to L25, L37 to L39) and,
 *  beside them, the page anatomy's (L26 to L36, never inside the
 *  ratchet loop) */
export { ANATOMY_LAW_IDS, LAW_IDS } from './laws'

/** the id of any law the runner can run */
export type AnyLawId = LawId | AnatomyLawId

/** the law behind an id: the anatomy registry's for L26 to L36, the
 *  ratchet's for the rest */
function lawScan(law: AnyLawId, files: Files, ctx?: LawContext): Violation[] {
  const anatomy = (ANATOMY_SCANS as Partial<Record<string, AnatomyLaw>>)[law]
  if (anatomy) return anatomy(files, ctx?.anatomy ?? NO_VIEWS)
  return LAW_SCANS[law as LawId]!(files, ctx)
}

/** run one law; group violations per file */
export function violationsOf(law: AnyLawId, files: Files, ctx?: LawContext): Map<string, Violation[]> {
  const map = new Map<string, Violation[]>()
  for (const v of lawScan(law, files, ctx)) {
    const list = map.get(v.file) ?? []
    list.push(v)
    map.set(v.file, list)
  }
  return map
}

/** run a law with the waiver filter on (violations) or off (every
 *  raw match) — the exactness mechanism behind the counts */
export function runLaw(law: AnyLawId, files: Files, waiveFilter = true, ctx?: LawContext): Violation[] {
  const prev = ignoreWaivers
  ignoreWaivers = !waiveFilter
  try {
    return lawScan(law, files, ctx)
  } finally {
    ignoreWaivers = prev
  }
}

/** THE exact waived count: every raw match minus the surviving
 *  violations (the same matchers, the same lines — no second grammar) */
export function waivedCountOf(law: AnyLawId, files: Files, ctx?: LawContext): number {
  return runLaw(law, files, false, ctx).length - runLaw(law, files, true, ctx).length
}
