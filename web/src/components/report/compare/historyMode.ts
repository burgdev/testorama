/**
 * historyMode (openspec fix-compare-unified, opus M1+M2+S1): the pure
 * layer of HISTORY mode — the rail is THE TEST'S OWN ATTEMPTS
 * (case-scoped, one row per run), never the whole-run page; the
 * whole-run pairing stays a toolbar link ("Compare whole runs").
 *
 * The owner ruling (proposal, M2 decision): history = "same test,
 * older run". Base defaults to the attempt the user came from; the
 * sensible default target is the PREVIOUS attempt (the one before the
 * base, newest-first). Rail rows carry the HistoryKeyPicker's label
 * chips (the same picker grammar the report's History tab has).
 */
import type { HistoryItem } from '@/api/types'
import type { PairLineChip } from './compareModes'
import { absTime } from '@/lib/format'
import { runNameTail, shortRunId } from '@/lib/runIdentity'

/** the run-identity label of one attempt: `RUN-XXXXXXX · #N` — short
 * id always, the run title's #N tail when it carries one */
export function attemptRunLabel(h: HistoryItem): string {
  const tail = runNameTail(h.testrun?.title)
  const id = shortRunId(h.testrun?.id)
  return tail ? `${id} ${tail}` : id
}

/** the attempt's own line chip: run identity + absolute date */
export function attemptChip(h: HistoryItem): PairLineChip {
  return {
    kind: 'plain',
    text: `${attemptRunLabel(h)} · ${absTime(h.createdAt)}`,
    title: h.testrun?.title || h.testrun?.id,
  }
}

/** M4's history line 2: `RUN-AAA · #24 · Nov 8 → RUN-BBB · #25 ·
 * Nov 9`, then every RUN PROPERTY that changed between the two
 * attempts as a diff chip (branch/env really vary here — the run is
 * the only axis that moves in this mode). */
export function historyPairLine(
  base: HistoryItem | undefined,
  target: HistoryItem | undefined,
): PairLineChip[] {
  const out: PairLineChip[] = []
  if (base) out.push(attemptChip(base))
  out.push({ kind: 'muted', text: '→' })
  if (target) out.push(attemptChip(target))
  if (base && target) {
    const bp = base.testrun?.properties ?? {}
    const tp = target.testrun?.properties ?? {}
    const keys = new Set([...Object.keys(bp), ...Object.keys(tp)])
    for (const k of keys) {
      const a = bp[k] ?? ''
      const b = tp[k] ?? ''
      if (a !== b) out.push({ kind: 'diff', text: `${k} ${a || '∅'} → ${b || '∅'}`, title: `run property ${k} changed between the two attempts` })
    }
  }
  return out
}

/** whether an attempt differs from the base in the ways the rail can
 * see without fetching documents: status or message (the honest
 * proxy for "differs from base" — S1's diff-amber mark) */
export function attemptDiffers(base: HistoryItem | undefined, h: HistoryItem): boolean {
  if (!base) return false
  if (h.id === base.id) return false
  return h.status !== base.status || (h.message ?? '') !== (base.message ?? '')
}

/** M8's default target on mode entry: the attempt IMMEDIATELY BEFORE
 * the base (the previous run of this test); when the base is the
 * oldest, the next newer one; '' when the test has no other attempt */
export function defaultHistoryTarget(rows: HistoryItem[], baseRid: string): string {
  const sorted = [...rows].sort((a, b) => b.createdAt - a.createdAt)
  const idx = sorted.findIndex((r) => r.id === baseRid)
  if (idx < 0) return sorted.find((r) => r.id !== baseRid)?.id ?? ''
  return sorted[idx + 1]?.id ?? sorted[idx - 1]?.id ?? ''
}

// --- S1 filters --------------------------------------------------------------------

export interface HistoryFilterState {
  /** status chips, multi-select (OR) */
  statuses: Set<string>
  /** "Differs from base" (status or message vs the pinned base) */
  differsOnly: boolean
  /** branch/env facets: chosen values per run-property key */
  facets: Record<string, Set<string>>
}

export function emptyHistoryFilter(): HistoryFilterState {
  return { statuses: new Set(), differsOnly: false, facets: {} }
}

/** the union of run-property keys across the attempts, with each
 * key's distinct values (facet sources — branch/env are the two the
 * review names, every property rides the same grammar) */
export function historyFacetSources(rows: HistoryItem[]): { key: string; values: { value: string; count: number }[] }[] {
  const byKey = new Map<string, Map<string, number>>()
  for (const h of rows) {
    for (const [k, v] of Object.entries(h.testrun?.properties ?? {})) {
      const m = byKey.get(k) ?? new Map<string, number>()
      m.set(v, (m.get(v) ?? 0) + 1)
      byKey.set(k, m)
    }
  }
  return [...byKey.entries()]
    .map(([key, values]) => ({
      key,
      values: [...values.entries()].map(([value, count]) => ({ value, count })).sort((a, b) => b.count - a.count),
    }))
    .sort((a, b) => a.key.localeCompare(b.key))
}

/** the filter's predicate over the loaded attempts (text runs in the
 * host — it owns the token grammar; this owns the structured dims) */
export function historyRowPasses(
  f: HistoryFilterState,
  rows: HistoryItem[],
  baseRid: string,
  h: HistoryItem,
): boolean {
  if (f.statuses.size > 0 && !f.statuses.has(h.status)) return false
  if (f.differsOnly && !attemptDiffers(rows.find((r) => r.id === baseRid), h)) return false
  for (const [k, chosen] of Object.entries(f.facets)) {
    if (!chosen.size) continue
    const v = h.testrun?.properties?.[k] ?? ''
    if (!chosen.has(v)) return false
  }
  return true
}
