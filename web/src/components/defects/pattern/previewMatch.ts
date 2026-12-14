/**
 * The live browser preview's evaluation core (redesign A8 #4): the
 * client JS twin of the server's override walk, over the defect's own
 * occurrences, plus the index mapping that highlights the matched span
 * on the ORIGINAL first line. The halfway form (per line trim,
 * lowercase, quote-strip, whitespace collapse) is what regexes match
 * against; the display shows the raw failure text, so every transformed
 * character keeps a map entry back to its source index.
 */
import type { DefectOccurrence } from '@/api/types'
import { compileClient, patternMatches, type OccurrenceRow } from '../signature'

/** one line's halfway transform with the source index per output char */
interface MappedLine {
  out: string
  map: number[]
}

interface HalfwayIndexing {
  /** the full halfway form (lines joined with \n) — what regexes see */
  joined: string
  lines: MappedLine[]
  /** true when a line's lowercase changed its length (rare Unicode):
   *  indices are untrustworthy, spans degrade to plain rows */
  exact: boolean
}

function mapLine(line: string): MappedLine | null {
  let start = 0
  let end = line.length
  while (start < end && /\s/.test(line[start]!)) start++
  while (end > start && /\s/.test(line[end - 1]!)) end--
  let out = ''
  const map: number[] = []
  let i = start
  while (i < end) {
    const c = line[i]!
    if (/\s/.test(c)) {
      // collapse the whole run into one space pointing at its first char
      out += ' '
      map.push(i)
      while (i < end && /\s/.test(line[i]!)) i++
      continue
    }
    if (c === '"' || c === "'" || c === '`') {
      i++
      continue
    }
    out += c
    map.push(i)
    i++
  }
  const lower = out.toLowerCase()
  if (lower.length !== out.length) return null
  return { out: lower, map }
}

function halfwayIndexed(text: string): HalfwayIndexing {
  const lines: MappedLine[] = []
  let exact = true
  const outLines: string[] = []
  for (const raw of text.split('\n')) {
    const m = mapLine(raw)
    if (!m) {
      exact = false
      lines.push({ out: raw.toLowerCase(), map: [] })
    } else {
      lines.push(m)
    }
    outLines.push(lines[lines.length - 1]!.out)
  }
  return { joined: outLines.join('\n'), lines, exact }
}

export interface PreviewRow {
  occ: DefectOccurrence
  message: string
  trace: string
  loaded: boolean
  /** the draft claims this occurrence (patternMatches over halfway) */
  match: boolean
  /** the first line shown, with the matched span in SOURCE indices */
  line: string
  span: [number, number] | null
  /** which side produced the span ('message' | 'trace' | null) */
  side: 'message' | 'trace' | null
}

/** per-side first match: exec over the joined halfway form, span kept
 *  only when the match lands on the FIRST line (the row's display) */
function spanOnFirstLine(re: string, text: string): { line: string; span: [number, number] | null } {
  const h = halfwayIndexed(text)
  const rawFirst = text.split('\n')[0] ?? ''
  const line = rawFirst.length > 120 ? rawFirst.slice(0, 120) + '…' : rawFirst
  if (!h.exact) return { line, span: null }
  const c = compileClient(re)
  if (!c.re || c.invalid) return { line, span: null }
  const firstLen = h.lines[0]?.out.length ?? 0
  const m = c.re.exec(h.joined)
  if (!m || m.index > firstLen) return { line, span: null }
  const end = Math.min(m.index + m[0].length, firstLen)
  const map = h.lines[0]!.map
  // raw line was sliced for display: clamp the span into what shows
  const s = map[m.index] ?? null
  const e = end > 0 && end - 1 < map.length ? map[end - 1]! + 1 : null
  if (s === null || e === null || s >= e) return { line, span: null }
  return { line, span: [s, Math.min(e, line.length)] }
}

const MAX_LINE = 120

/** Evaluates the draft over the loaded occurrence rows exactly like
 *  patternMatches (empty side = wildcard, halfway form, unanchored). */
export function evaluatePreview(
  rows: OccurrenceRow[],
  msgRe: string,
  traceRe: string,
): PreviewRow[] {
  const hasMsg = msgRe !== ''
  const hasTrace = traceRe !== ''
  return rows.map((r) => {
    if (!r.loaded) {
      return { occ: r.occ, message: r.message, trace: r.trace, loaded: false, match: false, line: r.message.split('\n')[0] ?? '', span: null, side: null }
    }
    const match =
      (hasMsg || hasTrace) &&
      patternMatches(msgRe, traceRe, r.message, r.trace)
    let line = (r.message.split('\n')[0] ?? '').slice(0, MAX_LINE)
    let span: [number, number] | null = null
    let side: 'message' | 'trace' | null = null
    if (match) {
      if (hasMsg) {
        const s = spanOnFirstLine(msgRe, r.message)
        line = s.line
        span = s.span
        side = 'message'
      } else {
        const s = spanOnFirstLine(traceRe, r.trace)
        line = s.line || (r.message.split('\n')[0] ?? '').slice(0, MAX_LINE)
        span = s.span
        side = 'trace'
      }
    }
    return { occ: r.occ, message: r.message, trace: r.trace, loaded: true, match, line, span, side }
  })
}
