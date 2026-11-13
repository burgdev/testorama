/**
 * RSQL chip model (spec 04 grammar as used by the filter bar).
 *
 * A filter is either an AND (`;`) sequence of predicates (the flat
 * model) or OR-chains: a `,`-joined list of `;`-joined chains (the
 * server grammar: expr := andExpr (',' andExpr)* — AND binds tighter).
 * Each predicate is either a structured chip {key, op, value} or a raw
 * string the user typed that we deliberately do not understand (kept
 * verbatim — the server is the parser of record and reports precise
 * errors). The chained builder (add-query-builder-v2) works on
 * fromRsqlChains/toRsqlChains; the flat fromRsql/toRsql pair stays for
 * AND-only callers.
 *
 * Grammar subset (spec 04): ops == != =gt= =ge= =lt= =le= =in= =out=,
 * values bare or quoted with '…' when containing spaces or specials.
 * Grouping with `()` is supported through raw chips only (advanced
 * authoring stays in text; chips are for the 95% case).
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

export type FilterToken = Chip | RawChip

export function isChip(t: FilterToken): t is Chip {
  return (t as Chip).key !== undefined
}

/** Quote a value when it contains filter-special characters. */
export function quoteValue(v: string): string {
  if (v === '') return "''"
  if (/^[A-Za-z0-9_.:@#/-]+$/.test(v)) return v
  return `'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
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
    .map((chain) => chain.map((t) => (isChip(t) ? chipToRsql(t) : t.raw)).filter((s) => s.length > 0).join(';'))
    .filter((s) => s.length > 0)
    .join(',')
}

/** Parse a filter into OR-chains (the chained builder's model):
 *  split top-level `,` first (OR binds loosest), then `;` within each
 *  or-part. Each piece chip-parses or stays raw, exactly like fromRsql. */
export function fromRsqlChains(filter: string): FilterToken[][] {
  const trimmed = filter.trim()
  if (!trimmed) return []
  return splitTopLevel(trimmed, ',').map((orPart) =>
    splitTopLevel(orPart, ';').map((part) => {
      const parsed = findOp(part.trim())
      return parsed && KEY_RE.test(parsed.key) ? parsed : { raw: part.trim() }
    }),
  )
}

/** Split an RSQL string on top-level `;` (respecting quotes and parens). */
export function splitTopLevel(s: string, sep: string): string[] {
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
  if (tail !== '' || out.length > 0) out.push(tail)
  return out.filter((p) => p.trim() !== '')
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

/** Find the operator inside one predicate (longest match first). */
export function findOp(pred: string): { key: string; op: Op; value: string } | null {
  for (const op of OPS) {
    const i = pred.indexOf(op)
    if (i > 0) {
      const key = pred.slice(0, i).trim()
      const raw = pred.slice(i + op.length)
      const value = op === '=in=' || op === '=out=' ? unquoteList(raw) : unquoteValue(raw)
      return { key, op, value }
    }
  }
  return null
}

/** Parse an RSQL string into tokens; unknown shapes stay raw. */
export function fromRsql(filter: string): FilterToken[] {
  if (!filter.trim()) return []
  return splitTopLevel(filter, ';').map((part) => {
    const parsed = findOp(part.trim())
    return parsed && KEY_RE.test(parsed.key) ? parsed : { raw: part.trim() }
  })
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

const HL_RE = new RegExp(
  [
    "('(?:\\\\.|[^'\\\\])*'|\"(?:\\\\.|[^\"\\\\])*\")", // quoted strings
    `(${OPS.map((o) => o.replace(/=/g, '=')).join('|')})`, // operators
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
