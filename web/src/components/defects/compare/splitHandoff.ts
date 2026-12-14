/**
 * splitHandoff (openspec add-defect-view-refactoring, redesign B2/D4 +
 * the D4↔D3 seam fix): the SHARED handoff for "Split selected off…" —
 * the compare rail's bulk bar pins the selected MATCH occurrences here,
 * then routes to the defect detail's Pattern tab; the Pattern tab takes
 * the pin on mount (takeSplitHandoff, consume-on-read — the same
 * one-shot law as PatternEditor's `prefill`), shows the pinned set as a
 * strip above the editor, and feeds it to the editor so its preview
 * corpus leads with exactly what would detach.
 *
 * The pin carries FULL occurrence rows, not bare rids: the editor
 * fetches each previewed occurrence's document by (testrunId, resultId)
 * and a pinned occurrence can sit outside the detail's recent-50
 * occurrence window — with only a rid the editor could not fetch (or
 * even place) it. The compare rail already holds every field.
 *
 * The stale-pin rule (the D4 review's seam finding): the pin is
 * one-shot EITHER way — a pin naming THIS defect is returned and
 * cleared by the take, and a pin naming ANOTHER defect is cleared
 * without being returned (once a different defect's pattern tab
 * mounted, its addressee already lost the route; stale pins never
 * linger). No TTL: a pin waits until SOME pattern tab takes it.
 *
 * Why a module and not an emit chain: the compare view and the detail
 * are different ROUTES (the editor unmounts before the rids arrive —
 * no parent ever holds both), and the editor's owner is the D3 lane
 * (zone law: hand off the rids, never edit the editor). The state is
 * a tiny module-level reactive — the app's existing cross-route
 * pattern (`patternPrefill` rides props; this is the same idea with a
 * route boundary in between).
 */
import { reactive } from 'vue'
import type { DefectOccurrence } from '@/api/types'

export interface SplitHandoff {
  defectId: string
  /** the selected MATCH occurrences, oldest first (the editor's sample order) */
  occurrences: DefectOccurrence[]
  pinnedAt: number
}

const state = reactive<{ handoff: SplitHandoff | null }>({ handoff: null })

/** the compare rail pins its selected match occurrences (oldest first) */
export function pinSplitOccurrences(defectId: string, occurrences: DefectOccurrence[]): void {
  state.handoff = occurrences.length
    ? { defectId, occurrences: [...occurrences], pinnedAt: Date.now() }
    : null
}

/** is a pin waiting for this defect? (peek — never consumes) */
export function peekSplitHandoff(defectId?: string): SplitHandoff | null {
  const h = state.handoff
  if (!h) return null
  return defectId && h.defectId !== defectId ? null : h
}

/**
 * The Pattern tab's one-shot take: a pin naming THIS defect is returned
 * and cleared; a pin naming ANOTHER defect is cleared and NOT returned
 * (the stale-pin rule — its addressee can no longer take it).
 */
export function takeSplitHandoff(defectId: string): SplitHandoff | null {
  const h = state.handoff
  if (h) state.handoff = null
  return h && h.defectId === defectId ? h : null
}
