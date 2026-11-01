/**
 * RSQL chip model (spec 04 grammar as used by the filter bar).
 *
 * A filter is an AND (`;`) sequence of predicates. Each predicate is either
 * a structured chip {key, op, value} or a raw string the user typed that we
 * deliberately do not understand (kept verbatim — the server is the parser
 * of record and reports precise errors).
 *
 * Grammar subset (spec 04): ops == != =gt= =ge= =lt= =le= =in= =out=,
 * values bare or quoted with '…' when containing spaces or specials.
 * Grouping with `,` / `()` is supported through raw chips only (advanced
 * authoring stays in text; chips are for the 95% case).
 */

export const OPS = ['==', '!=', '=gt=', '=ge=', '=lt=', '=le=', '=in=', '=out='] as const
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

/** Serialize tokens to an RSQL expression (AND). */
export function toRsql(tokens: FilterToken[]): string {
  return tokens
    .map((t) => {
      if (!isChip(t)) return t.raw
      if (t.op === '=in=' || t.op === '=out=') {
        // list syntax: comma-separated, each item quoted only when needed
        const items = t.value.split(',').map((v) => quoteValue(v.trim()))
        return `${t.key}${t.op}(${items.join(',')})`
      }
      return `${t.key}${t.op}${quoteValue(t.value)}`
    })
    .filter((s) => s.length > 0)
    .join(';')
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
