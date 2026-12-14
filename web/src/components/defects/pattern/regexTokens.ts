/**
 * The in-house regex tokenizer (openspec add-defect-view-refactoring,
 * DESIGN-REDESIGN A8 #2): a ~100-line single-pass scanner covering
 * groups, character classes, quantifiers, anchors, escapes, alternation
 * and inline `(?i)` flags, plus the two editor services the highlighted
 * overlay needs — bracket-pair matching under the cursor and the
 * positioned RE2-rejection ranges (the wavy underline).
 *
 * Why not a library: no editor dependency exists in web/package.json
 * and CodeMirror 6 costs roughly 150 KB for two short fields. This is
 * a coloring grammar, not a parser: it never decides validity (the
 * server's RE2 compile does on save; the browser probe degrades
 * honestly in between).
 */

export type TokenKind =
  | 'group'
  | 'class'
  | 'quantifier'
  | 'anchor'
  | 'escape'
  | 'alt'
  | 'flag'
  | 'text'

export interface RxToken {
  kind: TokenKind
  text: string
  start: number
  end: number
}

/** one matched bracket pair (open/close are string indices) */
export interface BracketPair {
  open: number
  close: number
  kind: 'paren' | 'bracket' | 'brace'
}

export interface RegexAnalysis {
  tokens: RxToken[]
  pairs: BracketPair[]
}

/** inline flags: `(?i)` — but never `(?i:` (scoped group) or `(?<`/`(?=` */
const FLAG_RE = /^\(\?([a-zA-Z]+)\)/
/** quantifier braces: {3} {3,} {3,5} (a lazy `?` suffix rides along) */
const BRACE_RE = /^\{\d+(?:,\d*)?\}\??/
/** POSIX class inside a bracket expression: [:alpha:] et al */
const POSIX_RE = /^\[:[a-z]+:\]/

/**
 * Scans one regex source into colored tokens, recording every balanced
 * bracket pair it walks. Unbalanced brackets simply never close a pair
 * (the scanner is forgiving by design).
 */
export function analyzeRegex(src: string): RegexAnalysis {
  const tokens: RxToken[] = []
  const pairs: BracketPair[] = []
  const stack: { pos: number; kind: BracketPair['kind'] }[] = []
  let i = 0
  const push = (kind: TokenKind, start: number, end: number) => {
    if (end > start) tokens.push({ kind, text: src.slice(start, end), start, end })
  }
  while (i < src.length) {
    const rest = src.slice(i)
    const c = src[i]!
    if (c === '(') {
      const flag = FLAG_RE.exec(rest)
      if (flag) {
        push('flag', i, i + flag[0].length)
        i += flag[0].length
        continue
      }
      // (… (?: (?<name> (?P<name> — lookarounds too; re2Rejects flags them
      let end = i + 1
      if (rest[1] === '?') {
        if (rest[2] === 'P' && rest[3] === '<') {
          // (?P<name> — RE2's named group: consume through '>' (JS cannot
          // compile it; the server accepts — the browser preview degrades)
          end = src.indexOf('>', i + 4)
          end = end < 0 ? i + 4 : end + 1
        } else if (rest[2] === '<' && rest[3] !== '=' && rest[3] !== '!') {
          // (?<name> — the same, JS-compatible spelling
          end = src.indexOf('>', i + 3)
          end = end < 0 ? i + 3 : end + 1
        } else {
          // (?: (?= (?! (?<= (?<! (?i: — two/three chars of punctuation
          end = rest[2] === '<' ? i + 4 : i + 3
        }
      }
      push('group', i, end)
      stack.push({ pos: i, kind: 'paren' })
      i = end
      continue
    }
    if (c === ')') {
      push('group', i, i + 1)
      closePair(stack, pairs, i, 'paren')
      i++
      continue
    }
    if (c === '[') {
      // class body: `]` first (or after ^) is literal, [:posix:] is atomic
      let end = i + 1
      if (src[end] === '^') end++
      if (src[end] === ']') end++
      let closed = false
      while (end < src.length) {
        const posix = POSIX_RE.exec(src.slice(end))
        if (posix) {
          end += posix[0].length
          continue
        }
        if (src[end] === '\\') end = Math.min(end + 2, src.length)
        else if (src[end] === ']') {
          closed = true
          break
        } else end++
      }
      const stop = closed ? end + 1 : end
      push('class', i, stop)
      if (closed) {
        pairs.push({ open: i, close: end, kind: 'bracket' })
      }
      i = stop
      continue
    }
    if (c === '\\' && i + 1 < src.length) {
      const kind = 'bBAzZ'.includes(src[i + 1]!) ? 'anchor' : 'escape'
      push(kind, i, i + 2)
      i += 2
      continue
    }
    if (c === '*' || c === '+') {
      push('quantifier', i, src[i + 1] === '?' ? i + 2 : i + 1)
      i = src[i + 1] === '?' ? i + 2 : i + 1
      continue
    }
    if (c === '?') {
      push('quantifier', i, i + 1)
      i++
      continue
    }
    if (c === '{') {
      const brace = BRACE_RE.exec(rest)
      if (brace) {
        push('quantifier', i, i + brace[0].length)
        // the pair brackets the {…} braces themselves; a lazy ? suffix
        // is part of the token but never a bracket character
        const closeAt = i + brace[0].length - (brace[0].endsWith('?') ? 2 : 1)
        pairs.push({ open: i, close: closeAt, kind: 'brace' })
        i += brace[0].length
        continue
      }
      push('text', i, i + 1)
      i++
      continue
    }
    if (c === '^' || c === '$') {
      push('anchor', i, i + 1)
      i++
      continue
    }
    if (c === '|') {
      push('alt', i, i + 1)
      i++
      continue
    }
    if (c === '.') {
      push('class', i, i + 1)
      i++
      continue
    }
    // literal run up to the next metacharacter
    let end = i
    while (
      end < src.length &&
      !'()[]{}\\*+?^$|.'.includes(src[end]!)
    )
      end++
    push('text', i, end)
    i = end
  }
  return { tokens, pairs }
}

function closePair(
  stack: { pos: number; kind: BracketPair['kind'] }[],
  pairs: BracketPair[],
  at: number,
  kind: BracketPair['kind'],
) {
  for (let j = stack.length - 1; j >= 0; j--) {
    if (stack[j]!.kind === kind) {
      pairs.push({ open: stack[j]!.pos, close: at, kind })
      stack.splice(j, 1)
      return
    }
  }
}

/**
 * The bracket pair under the cursor: the character at the caret, or
 * the one just before it, when it is a bracket the tokenizer paired.
 */
export function bracketAt(analysis: RegexAnalysis, caret: number): BracketPair | null {
  for (const pos of [caret - 1, caret]) {
    if (pos < 0) continue
    const p = analysis.pairs.find((x) => x.open === pos || x.close === pos)
    if (p) return p
  }
  return null
}

// --- the RE2 rejections, positioned (signature.ts's textual probe, upgraded) --

export interface Re2Reject {
  start: number
  end: number
  /** the construct name for the underline's title + the alert line */
  why: string
}

/** Constructs the SERVER hard-rejects (probe-verified against Go
 *  regexp): lookarounds and backreferences. Ranges cover only the
 *  construct itself, so the wavy underline lands on the offending
 *  characters, never the whole field. guardParen: the lookaround
 *  probe's '(' must really open a group — an escaped `\(?=` (an
 *  optional LITERAL paren) and a class member `[(?=]` are legal RE2
 *  and must not be flagged (review fix: the bare probe false-flagged
 *  both shapes and disabled Save). */
const REJECT_PROBES: readonly { probe: RegExp; why: string; tailOnly: boolean; guardParen?: boolean }[] = [
  { probe: /\(\?(?:<[=!]|=|!)/g, why: 'lookarounds', tailOnly: false, guardParen: true },
  // a backreference is a backslash-digit whose backslash is NOT itself
  // escaped: the probe swallows the leading backslash run, only the
  // trailing \digit is the construct (c:\\1x is fine — no false block)
  { probe: /(?<!\\)(?:\\\\)*\\[1-9]/g, why: 'backreferences', tailOnly: true },
]

export function re2Rejects(src: string): Re2Reject[] {
  if (!src) return []
  // the scanner has already walked the class spans: a probe hit
  // inside one is a LITERAL member, never a group opener ([(?=] is a
  // three-char class in RE2 — a plain '(' or '?=' inside it is data)
  const classSpans = analyzeRegex(src)
    .tokens.filter((t) => t.kind === 'class')
    .map((t) => [t.start, t.end] as const)
  const inClass = (i: number) => classSpans.some(([s, e]) => i >= s && i < e)
  // an ODD backslash run before a '(' quotes it: `\(?=x` is an
  // optional literal paren followed by a literal '=', not a lookahead
  const escaped = (i: number) => {
    let run = 0
    for (let j = i - 1; j >= 0 && src[j] === '\\'; j--) run++
    return run % 2 === 1
  }
  const out: Re2Reject[] = []
  for (const { probe, why, tailOnly, guardParen } of REJECT_PROBES) {
    probe.lastIndex = 0
    let m: RegExpExecArray | null
    while ((m = probe.exec(src)) !== null) {
      if (guardParen && (escaped(m.index) || inClass(m.index))) continue
      const len = tailOnly ? 2 : m[0].length
      out.push({ start: m.index + m[0].length - len, end: m.index + m[0].length, why })
      if (m[0].length === 0) probe.lastIndex++
    }
  }
  return out.sort((a, b) => a.start - b.start)
}

/** the first rejection's reason, or null when RE2 has nothing against
 *  the pattern — the editor's save gate (escape/class aware, so a
 *  legal `\(?=` never blocks saving) */
export function re2Why(src: string): string | null {
  return re2Rejects(src)[0]?.why ?? null
}
