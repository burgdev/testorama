/**
 * RSQL chip model (spec 04 grammar as used by the filter bar).
 *
 * A filter is either an AND (`;`) sequence of predicates (the flat
 * model) or OR-chains: a `,`-joined list of `;`-joined chains (the
 * server grammar: expr := andExpr (',' andExpr)* — AND binds tighter).
 * Each predicate is a structured chip {key, op, value}, a raw string
 * the user typed that we deliberately do not understand (kept
 * verbatim — the server is the parser of record and reports precise
 * errors), or a GROUP: a recursive bracketed block whose body is
 * itself OR-chains (fix-filter-blocks; brackets bind a comma-OR under
 * the surrounding AND). The chained builder (add-query-builder-v2)
 * works on fromRsqlChains/toRsqlChains; the flat fromRsql/toRsql pair
 * stays for AND-only callers.
 *
 * Grammar subset (spec 04): ops == != =gt= =ge= =lt= =le= =in= =out=,
 * values bare or quoted (either quote is read, '…' is written).
 */

export const OPS = ['==', '!=', '=gt=', '=ge=', '=lt=', '=le=', '=in=', '=out=', '~='] as const
export type Op = (typeof OPS)[number]

export interface Chip {
  key: string
  op: Op
  value: string
}

export interface RawChip {
  raw: string
}

/** A bracketed block (fix-filter-blocks): the body is OR-CHAINS — a
 *  bracket's purpose is to bind a comma-OR under the surrounding AND
 *  precedence (`(a,b);c`). An AND-only body (`(a;b)`) is a no-op the
 *  parser unwraps and the serializer splices: the model never keeps
 *  one. "Chains stay flat" holds at the TOP level only; inside a
 *  bracket, nesting recurses. */
export interface GroupChip {
  group: FilterToken[][]
}

export type FilterToken = Chip | RawChip | GroupChip

export function isChip(t: FilterToken | undefined): t is Chip {
  return (t as Chip | undefined)?.key !== undefined
}

export function isGroup(t: FilterToken | undefined): t is GroupChip {
  return Array.isArray((t as GroupChip | undefined)?.group)
}

/** one hop down the model: the (chain, term) coordinates of a token
 *  inside its container (the top chains, or a group's body) */
export interface TermHop {
  ci: number
  ti: number
}

/** serialize ONE token (chip, raw, or group) to its RSQL text */
export function tokenToRsql(t: FilterToken): string {
  if (isChip(t)) return chipToRsql(t)
  if (isGroup(t)) {
    const inner = toRsqlChains(t.group)
    // a bracket around ONE non-empty chain is a no-op: splice it (the
    // parse side never produces one; edits can collapse into one —
    // emptied chains don't count)
    if (t.group.filter((c) => c.length).length <= 1) return inner
    return `(${inner})`
  }
  return t.raw
}

/** Quote a value when it contains filter-special characters. */
export function quoteValue(v: string): string {
  if (v === '') return "''"
  if (/^[A-Za-z0-9_.:@#/-]+$/.test(v)) return v
  return `'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

/** Quote a FIELD key for the wire (fix-label-leaf-expansion D5): bare when it
 *  fits the server's field-name grammar (`validFieldName`: a letter, `_`, `.`
 *  or `*` first, never a digit; letters, digits, `_`, `.`, `*` after), single-
 *  quoted otherwise (a quoted field skips the name check) with quoteValue's
 *  escape. `label.env` stays bare; `label.build-number` becomes quoted. */
export function quoteKey(k: string): string {
  if (/^[A-Za-z_.*][A-Za-z0-9_.*]*$/.test(k)) return k
  return `'${k.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

/** Serialize tokens to an RSQL expression (AND).
 *
 * Deprecated for builder flows that need connectors: use
 * toRsqlChains (the OR-aware serializer). Kept for the AND-only
 * callers (historyFilter) and the flat-token contract tests. */
export function toRsql(tokens: FilterToken[]): string {
  return toRsqlChains([tokens])
}

/** Serialize one chip predicate. */
function chipToRsql(t: Chip): string {
  if (t.op === '=in=' || t.op === '=out=') {
    // list syntax: comma-separated, each item quoted only when needed
    const items = t.value.split(',').map((v) => quoteValue(v.trim()))
    return `${t.key}${t.op}(${items.join(',')})`
  }
  return `${t.key}${t.op}${quoteValue(t.value)}`
}

/** Serialize OR-chains: each chain is an AND sequence; chains join
 *  with `,` (top-level OR — the server grammar: expr := andExpr (',' andExpr)*).
 *  Empty chains are dropped. */
export function toRsqlChains(chains: FilterToken[][]): string {
  return chains
    .map((chain) => chain.map(tokenToRsql).filter((s) => s.length > 0).join(';'))
    .filter((s) => s.length > 0)
    .join(',')
}

/** Parse a filter into OR-chains (the chained builder's model):
 *  split top-level `,` first (OR binds loosest), then `;` within each
 *  or-part. Each piece chip-parses, becomes a recursive GROUP when it
 *  is a balanced parenthesized span (the body re-parsed by this same
 *  rule), or stays raw, exactly like fromRsql. */
export function fromRsqlChains(filter: string): FilterToken[][] {
  const trimmed = filter.trim()
  if (!trimmed) return []
  return splitTopLevel(trimmed, ',').map((orPart) =>
    splitTopLevel(orPart, ';').flatMap((part) => parseTerm(part.trim())),
  )
}

/** Parse one `;`-separated part into term token(s): a chip, a group
 *  (recursively parsed), or a raw fallback. A balanced parenthesized
 *  span with a NON-EMPTY body becomes a GroupChip; a body that parses
 *  to a single chain splices inline (the AND-only bracket no-op);
 *  anything unbalanced or empty stays raw (kept verbatim). */
function parseTerm(part: string): FilterToken[] {
  const span = groupSpan(part)
  if (span !== null) {
    const body = fromRsqlChains(span)
    if (body.length >= 2) return [{ group: body }]
    if (body.length === 1) return body[0]! // (a;b) ≡ a;b
    return [{ raw: part }] // '()' and friends: degenerate, ride verbatim
  }
  const parsed = findOp(part)
  return parsed && KEY_RE.test(parsed.key) ? [parsed] : [{ raw: part }]
}

/** the inner span when the WHOLE part is one balanced parenthesized
 *  expression (`(a,b)` → `a,b`); null otherwise */
function groupSpan(part: string): string | null {
  if (!part.startsWith('(') || !part.endsWith(')') || part.length < 3) return null
  let depth = 0
  let quote: string | null = null
  for (let i = 0; i < part.length; i++) {
    const c = part[i]!
    if (quote) {
      if (c === '\\') i++
      else if (c === quote) quote = null
      continue
    }
    if (c === "'" || c === '"') quote = c
    else if (c === '(') depth++
    else if (c === ')') {
      depth--
      if (depth === 0 && i !== part.length - 1) return null // closes early: not one span
      if (depth < 0) return null
    }
  }
  return depth === 0 ? part.slice(1, -1) : null
}

/** deep-clone a chains model (group bodies included) — the edit paths
 *  mutate freely without touching a shared parse */
export function cloneChains(chains: FilterToken[][]): FilterToken[][] {
  return chains.map((chain) =>
    chain.map((t) => (isGroup(t) ? { group: cloneChains(t.group) } : t)),
  )
}

/** walk every term in render order, descending into group bodies;
 *  the address carries the hops down (the last hop is the term) */
export function walkTerms(chains: FilterToken[][], visit: (t: FilterToken, addr: TermHop[]) => void, hops: TermHop[] = []) {
  chains.forEach((chain, ci) => {
    chain.forEach((t, ti) => {
      const addr = [...hops, { ci, ti }]
      visit(t, addr)
      if (isGroup(t)) walkTerms(t.group, visit, addr)
    })
  })
}

/** Split an RSQL string on top-level `sep` (respecting quotes and parens).
 *  Blank parts are dropped, unless `blanks` is set: the list reader keeps
 *  them, an empty item being a value the chip cannot hold. */
export function splitTopLevel(s: string, sep: string, blanks = false): string[] {
  const out: string[] = []
  let depth = 0
  let quote: string | null = null
  let start = 0
  for (let i = 0; i < s.length; i++) {
    const c = s[i]
    if (quote) {
      if (c === '\\') i++
      else if (c === quote) quote = null
      continue
    }
    if (c === "'" || c === '"') quote = c
    else if (c === '(') depth++
    else if (c === ')') depth--
    else if (c === sep && depth === 0) {
      out.push(s.slice(start, i))
      start = i + 1
    }
  }
  const tail = s.slice(start)
  if (blanks || tail !== '' || out.length > 0) out.push(tail)
  return blanks ? out : out.filter((p) => p.trim() !== '')
}

/** Unquote a value: strips one level of matching quotes, unescapes \ ' */
export function unquoteValue(v: string): string {
  const t = v.trim()
  if (t.length >= 2 && (t.startsWith("'") && t.endsWith("'") && t.length > 1)) {
    return t.slice(1, -1).replace(/\\'/g, "'").replace(/\\\\/g, '\\')
  }
  return t
}

/** Identifier-ish key: built-in fields and property keys (no spaces,
 *  operators, or parens — anything else stays a raw token). */
const KEY_RE = /^[A-Za-z0-9_.]+$/

/** Unquote a list value for =in=/=out=: strips the wrapping parens. */
function unquoteList(v: string): string {
  const t = v.trim()
  if (t.startsWith('(') && t.endsWith(')')) return t.slice(1, -1)
  return t
}

/** one whole quoted string, either quote (the server's `tokenize`) */
const QUOTED_RE = /^(?:'((?:\\.|[^'\\])*)'|"((?:\\.|[^"\\])*)")$/s

/** Read a typed value as the server does: in one quoted string the quotes
 *  are syntax and a backslash takes the next character. Any other text is
 *  the value as typed. The parser is the one reader: a chip's value holds
 *  no quoting of its own. */
function readValue(v: string): string {
  const t = v.trim()
  const m = QUOTED_RE.exec(t)
  return m ? (m[1] ?? m[2]!).replace(/\\(.)/gs, '$1') : t
}

/** Read an =in=/=out= list into the chip's comma-joined value; null when an
 *  item would not survive that join (a comma, edge spaces, empty — quoted
 *  or bare: the split keeps the blank parts for this guard to see) */
function readList(v: string): string | null {
  const items = splitTopLevel(unquoteList(v), ',', true).map(readValue)
  if (items.some((x) => x === '' || x !== x.trim() || x.includes(','))) return null
  return items.join(',')
}

/** one whole typed `key=in=(…)` or `key=out=(…)` term: the shape of a list
 *  the chip could not hold (`findOp` answered null, the term stayed raw).
 *  A bar with a word grammar reads such a term as the explicit RSQL it
 *  is, never as words (fix-filter-and-tree-addresses, R3). */
export function isListTerm(raw: string): boolean {
  return /^[A-Za-z0-9_.]+=(?:in|out)=\(.*\)$/s.test(raw)
}

/** Find the operator inside one predicate (longest match first); null when
 *  there is none, or the chip cannot hold the value (it stays raw). */
export function findOp(pred: string): { key: string; op: Op; value: string } | null {
  for (const op of OPS) {
    const i = pred.indexOf(op)
    if (i > 0) {
      const key = pred.slice(0, i).trim()
      const raw = pred.slice(i + op.length)
      const value = op === '=in=' || op === '=out=' ? readList(raw) : readValue(raw)
      return value === null ? null : { key, op, value }
    }
  }
  return null
}

/** Parse an RSQL string into tokens; unknown shapes stay raw. */
export function fromRsql(filter: string): FilterToken[] {
  if (!filter.trim()) return []
  return splitTopLevel(filter, ';').flatMap((part) => parseTerm(part.trim()))
}

/**
 * Complete a partial predicate the user typed: given text after the last
 * boundary (`;` ` `), classify it as key / key+op / key+op+valueprefix so
 * the filter bar can drive /query/suggest with the right q.
 * Mirrors the server's splitTail/cutOp behavior (client-side only for UX;
 * the server remains the authority).
 */
export function partialToSuggestQuery(text: string): string {
  const tail = tailToken(text)
  return tail
}

/** Text after the last top-level boundary (same rules as splitTopLevel). */
export function tailToken(text: string): string {
  const parts = splitTopLevel(text, ';')
  return parts.length ? parts[parts.length - 1].trim() : ''
}

/** Remove the trailing token from a filter string (chip delete). */
export function dropToken(filter: string, index: number): string {
  const parts = splitTopLevel(filter, ';')
  parts.splice(index, 1)
  return parts.join(';')
}

// ─── the expert lane's syntax highlighter (fix-filter-round-2, task 3) ────

/** one highlighted span of an RSQL expression */
export interface RsqlSpan {
  text: string
  kind: 'key' | 'op' | 'val' | 'sep' | 'grp'
}

/** Escape regular-expression metacharacters so operator literals compile
 *  safely into `HL_RE` (fix-codeql-spa-sweep: replaces the dead identity
 *  `.replace(/=/g, '=')`). */
export function escapeRegExp(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

const HL_RE = new RegExp(
  [
    "('(?:\\\\.|[^'\\\\])*'|\"(?:\\\\.|[^\"\\\\])*\")", // quoted strings
    `(${OPS.map(escapeRegExp).join('|')})`, // operators
    '([(),;])', // parens + separators
    '([A-Za-z0-9_.:@#/\\-]+)', // identifiers / bare values
    '(\\s+)',
  ].join('|'),
  'g',
)

/** Tokenize an RSQL expression into key/op/value spans for the
 *  expert lane's coloring. A small state machine: words before an
 *  operator are keys, words after it are values; `;` `,` `(` return to
 *  key position. Anything unmatched falls through as a value span so
 *  the highlight layer always paints EXACTLY the source text (the
 *  overlay law: the lane's textarea and its highlight never diverge). */
export function highlightRsql(src: string): RsqlSpan[] {
  const out: RsqlSpan[] = []
  let mode: 'key' | 'val' = 'key'
  let last = 0
  for (const m of src.matchAll(HL_RE)) {
    const idx = m.index ?? 0
    if (idx > last) out.push({ text: src.slice(last, idx), kind: 'val' })
    last = idx + m[0].length
    const [full, quoted, op, grp, word, space] = m
    if (quoted) out.push({ text: full, kind: mode })
    else if (op) {
      out.push({ text: full, kind: 'op' })
      mode = 'val'
    } else if (grp) {
      out.push({ text: full, kind: 'grp' })
      if (grp !== ')') mode = 'key'
    } else if (word) out.push({ text: full, kind: mode })
    else if (space) out.push({ text: full, kind: 'sep' })
  }
  if (last < src.length) out.push({ text: src.slice(last), kind: 'val' })
  return out
}
