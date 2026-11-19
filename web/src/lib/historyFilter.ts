/**
 * History-mode client-side filter (openspec add-report-v3, task 2.2):
 * evaluates the SAME token grammar the filter bar uses (lib/rsql — the
 * shared parser) over the LOADED history attempts, no server round trip.
 *
 * Field vocabulary (resolution mirrors internal/query's resolveResult —
 * built-ins first, then the label/property lanes):
 *   status, name, full_name, duration, created, start, stop, seq,
 *   flaky, retry, latest   — the attempt's own columns
 *   run                      — the owning testRun's title/externalRef/id
 *   label.<kind>             — the attempt's label pairs (inner-join
 *                              semantics, same as the server's property
 *                              predicates: an attempt without the label
 *                              matches NEITHER == nor !=)
 *   any other key            — the owning run's property of that name
 *
 * Semantics parity with internal/query (spec 04): ';' ANDs, ',' ORs
 * (expressible through raw tokens), ==/!=/=in=/=out= compare strings
 * exactly; duration/seq compare numerically; created/start/stop accept
 * YYYY-MM-DD (day bounds), RFC3339, or unix ms — =ge=/=le= pin day
 * edges so `created=ge=2026-11-01;created=le=2026-11-05` is a date
 * RANGE. A token the parser does not understand becomes a raw token:
 * here (we ARE the evaluator) it reads as a case-insensitive substring
 * over name/fullName/status/run title — the quick-search path.
 *
 * DIVERGENCE (documented, review follow-up): day literals resolve to LOCAL
 * midnight (matching the displayed absTime); the server parseDateLiteral is
 * UTC — the same filter can differ near day edges.
 */

import { fromRsql, isChip, tokenToRsql, type Chip } from '@/lib/rsql'
import type { HistoryItem } from '@/api/types'

/** parse one date literal to [lo, hi, exact] — mirrors internal/query
 *  parseDateLiteral: YYYY-MM-DD → day bounds; RFC3339 / unix ms → the
 *  exact instant. null when the literal parses as no date at all. */
export function parseDateMs(v: string): [number, number, boolean] | null {
  const t = v.trim()
  if (/^\d{4}-\d{2}-\d{2}$/.test(t)) {
    const d = new Date(t + 'T00:00:00')
    if (Number.isNaN(d.getTime())) return null
    return [d.getTime(), d.getTime() + 86_399_999, false]
  }
  const n = Number(t)
  if (t !== '' && !Number.isNaN(n) && /^\d+$/.test(t)) return [n, n, true]
  const p = new Date(t)
  if (!Number.isNaN(p.getTime())) return [p.getTime(), p.getTime(), true]
  return null
}

type FieldKind = 'vocab' | 'string' | 'number' | 'date' | 'bool'

/** built-in attempt fields; every other key is a label or a run property */
const FIELDS: Record<string, FieldKind> = {
  status: 'vocab',
  name: 'string',
  full_name: 'string',
  duration: 'number',
  created: 'date',
  start: 'date',
  stop: 'date',
  seq: 'number',
  flaky: 'bool',
  retry: 'bool',
  latest: 'bool',
  run: 'string',
}

/** the values a field resolves to for one attempt: a present-value list
 *  (inner-join lanes) or a scalar for column fields. Undefined = the
 *  field has no value on this attempt. */
function valueOf(row: HistoryItem, key: string): { kind: FieldKind; vals?: string[]; scalar?: string | number | boolean } | undefined {
  if (key.startsWith('label.')) {
    const kind = key.slice(6)
    const vals = (row.labels ?? []).filter((l) => l.name === kind).map((l) => l.value)
    return { kind: 'string', vals }
  }
  const f = FIELDS[key]
  if (f) {
    switch (key) {
      case 'status': return { kind: f, vals: [row.status] }
      case 'name': return { kind: f, vals: [row.name ?? ''] }
      case 'full_name': return { kind: f, vals: [row.fullName ?? ''] }
      case 'duration': return { kind: f, scalar: row.duration ?? 0 }
      case 'created': return { kind: f, scalar: row.createdAt ?? 0 }
      case 'start': return { kind: f, scalar: row.startMs ?? 0 }
      case 'stop': return { kind: f, scalar: row.stopMs ?? 0 }
      case 'seq': return { kind: f, scalar: row.seq ?? 0 }
      case 'flaky': return { kind: f, scalar: !!row.flaky }
      case 'retry': return { kind: f, scalar: !!row.retryOf }
      case 'latest': return { kind: f, scalar: !!row.isLatest }
      case 'run': return { kind: f, vals: [row.testrun?.title, row.testrun?.externalRef, row.testrun?.id].filter(Boolean) as string[] }
    }
  }
  // the run-property lane: any other key addresses the run's properties
  const props = row.testrun?.properties ?? {}
  const v = props[key]
  if (v === undefined) return { kind: 'string', vals: [] }
  return { kind: 'string', vals: [v] }
}

/** one chip against one attempt */
function matchesChip(row: HistoryItem, chip: Chip): boolean {
  const field = valueOf(row, chip.key)
  if (!field) return false
  const { kind, vals, scalar } = field
  if (kind === 'number') {
    const n = Number(chip.value)
    if (Number.isNaN(n)) return false
    const v = (scalar as number) ?? 0
    switch (chip.op) {
      case '==': return v === n
      case '!=': return v !== n
      case '=gt=': return v > n
      case '=ge=': return v >= n
      case '=lt=': return v < n
      case '=le=': return v <= n
      default: return false
    }
  }
  if (kind === 'date') {
    const range = parseDateMs(chip.value)
    if (!range) return false
    const [lo, hi, exact] = range
    const v = (scalar as number) ?? 0
    switch (chip.op) {
      // a day literal equals anything inside the day; an exact instant
      // only itself (the server's parseDateLiteral rule)
      case '==': return v >= lo && v <= hi
      case '!=': return !(v >= lo && v <= hi)
      case '=gt=': return exact ? v > lo : v > hi
      case '=ge=': return v >= lo
      case '=lt=': return exact ? v < hi : v < lo
      case '=le=': return v <= hi
      default: return false
    }
  }
  if (kind === 'bool') {
    const want = chip.value === 'true' || chip.value === '1'
    const v = !!scalar
    switch (chip.op) {
      case '==': return v === want
      case '!=': return v !== want
      default: return false
    }
  }
  // string / vocab lanes: inner-join — an absent value matches nothing,
  // whatever the operator (the server's property-predicate rule)
  const list = vals ?? []
  const has = (v: string) => list.includes(v)
  switch (chip.op) {
    case '==': return has(chip.value)
    case '!=': return list.length > 0 && !has(chip.value)
    case '=in=': {
      const set = chip.value.split(',').map((v) => v.trim()).filter(Boolean)
      return list.some((v) => set.includes(v))
    }
    case '=out=': {
      const set = chip.value.split(',').map((v) => v.trim()).filter(Boolean)
      return list.length > 0 && !list.some((v) => set.includes(v))
    }
    default: return false
  }
}

/** a raw token (the parser did not understand it): substring over the
 *  attempt's identity — name, fullName, status, run title/ref */
function matchesRaw(row: HistoryItem, raw: string): boolean {
  const q = raw.toLowerCase()
  const hay = [
    row.name, row.fullName, row.status,
    row.testrun?.title, row.testrun?.externalRef,
  ].filter(Boolean).map((s) => String(s).toLowerCase())
  return hay.some((s) => s.includes(q))
}

/** does the attempt match the whole client-side expression (AND)? An
 *  empty filter matches everything. A bracket group rides verbatim
 *  (the server is the parser of record for its structure). */
export function matchesHistory(row: HistoryItem, filter: string): boolean {
  const tokens = fromRsql(filter)
  if (!tokens.length) return true
  return tokens.every((t) => (isChip(t) ? matchesChip(row, t) : matchesRaw(row, tokenToRsql(t))))
}

/** honest parse feedback: the tokens whose literals cannot compare
 *  (a number/date field with a non-numeric literal) — surfaced by the
 *  input as a quiet hint, mirroring the server's precise 400s */
export function historyFilterHints(filter: string): string[] {
  const hints: string[] = []
  for (const t of fromRsql(filter)) {
    if (!isChip(t)) continue
    const kind = FIELDS[t.key]
    if (kind === 'number' && Number.isNaN(Number(t.value))) {
      hints.push(`${t.key} needs a number, got ${t.value}`)
    } else if (kind === 'date' && !parseDateMs(t.value)) {
      hints.push(`${t.key} needs a date (YYYY-MM-DD, RFC3339, or unix ms), got ${t.value}`)
    }
  }
  return hints
}
