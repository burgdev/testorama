/**
 * comparePicker (openspec add-defect-view-refactoring, V3-D): the pure
 * layer of the defect view's Compare action: the compare TARGET
 * PICKER. The advisor round's reuse law governs: the defect view never
 * embeds a new compare pane; every landing is a LINK into the composed
 * compare surfaces that already exist. Three grammars, one builder:
 *
 *   unified      /testruns/{current}/compare?base={base}: the
 *                run-pairing page's default Diff mode (the change list
 *                + the selected pair's content diff)
 *   side-by-side the same pairing with ?mode=dual: both runs' full
 *                detail in two columns
 *   vs           /compare?left&right&leftRun&rightRun: the defect's
 *                newest occurrence in each picked run as one pair;
 *                CompareEntryView redirects cross-run pairs INTO the
 *                run-pairing page with #caseId pinned to the defect's
 *                case (the direct two-doc diff stays the fallback)
 *
 * The filter levels (all results / failing only / this defect's
 * results) are DROPPED with cause: the run-pairing page's filter is
 * component state (comparePage.ts exposes no filter param grammar; the
 * view never reads one), so a linked level would be a dead control;
 * ledgered in the change's tasks/specs, never rendered.
 *
 * Data: the timeline feed (one tick per run the defect touched,
 * newest first server-side) is the run list; the detail's occurrences
 * feed (newest first) answers "the defect's newest result in run X"
 * for the vs grammar. No fetching, no routing, no DOM.
 */
import type { RouteLocationRaw } from 'vue-router'
import type { DefectOccurrence, DefectTimelineTick } from '@/api/types'

/** one pickable run of the defect (a timeline tick; ids stay full) */
export interface CompareRun {
  testrunId: string
  runTitle: string
  branch: string
  /** epoch ms */
  at: number
  /** the defect's occurrence count in this run (0 = a miss run) */
  occurrences: number
  /** at least one linked case passed in this run (a green miss) */
  evidence: boolean
}

/**
 * The picker's run list: every timeline tick, defensively newest-first
 * (the server orders by created_at DESC, but a hand-built or reordered
 * feed must never silently flip the "latest two" default).
 */
export function compareRuns(ticks: readonly DefectTimelineTick[]): CompareRun[] {
  return ticks
    .map((t) => ({
      testrunId: t.testrunId,
      runTitle: t.runTitle,
      branch: t.branch,
      at: t.at,
      occurrences: t.occurrences,
      evidence: t.evidence,
    }))
    .sort((a, b) => b.at - a.at)
}

/** the hit/miss reading of one run (the header dots' grammar, shared).
 *
 * FX-2 (the sweep's M2): the third state is NOT "unknown" — unknown
 * is a RESULT status, never a defect fact. A tick with no occurrence
 * and no green evidence means: a linked case RAN in that run and none
 * of them passed. The wire cannot say why (failed under another
 * defect's signature, failed unstamped, skipped), so the honest word
 * is what the wire knows: `nopass`. */
export function runOutcome(r: Pick<CompareRun, 'occurrences' | 'evidence'>): {
  kind: 'hit' | 'miss' | 'nopass'
} {
  if (r.occurrences > 0) return { kind: 'hit' }
  if (r.evidence) return { kind: 'miss' }
  return { kind: 'nopass' }
}

/** the plain-language outcome sentence (the dot's accessible name tail).
 * Every sentence states only what the wire carries: `nopass` never
 * claims the case failed or names another signature (that data is not
 * on the timeline wire — the gap is ledgered in the change's tasks). */
export function runOutcomeSentence(r: Pick<CompareRun, 'occurrences' | 'evidence'>): string {
  const o = runOutcome(r)
  if (o.kind === 'hit')
    return `${r.occurrences} failure${r.occurrences === 1 ? '' : 's'} of this defect`
  if (o.kind === 'miss') return 'no failure, a linked case passed'
  return 'no failure of this defect; no linked case passed'
}

/**
 * The default pick: the latest two runs (current = the newest, base =
 * the one before), mirroring the run-pairing page's own default base
 * resolution (the previous run). null when there is no pair to pick.
 */
export function defaultPick(runs: readonly CompareRun[]): { baseId: string; currentId: string } | null {
  const [current, base] = runs
  if (!current || !base) return null
  return { currentId: current.testrunId, baseId: base.testrunId }
}

/** how a dot quick-pick moves the pair: picking the base run swaps the
 *  two sides (a pick is always a "look FROM here"); otherwise only the
 *  current side moves. The two sides can never collapse onto one run. */
export function applyDotPick(
  pick: { baseId: string; currentId: string },
  runId: string,
): { baseId: string; currentId: string } {
  if (runId === pick.baseId)
    return { baseId: pick.currentId, currentId: runId }
  return { baseId: pick.baseId, currentId: runId }
}

/** the vs pair's sides: the defect's newest retained occurrence in
 *  each picked run (the occurrences feed is newest-first), or null for
 *  a side whose run has no occurrence in the loaded feed */
export function vsSides(
  occurrences: readonly DefectOccurrence[],
  baseId: string,
  currentId: string,
): { base: DefectOccurrence | null; current: DefectOccurrence | null } {
  const newest = (runId: string) =>
    occurrences.find((o) => o.testrunId === runId) ?? null
  return { base: newest(baseId), current: newest(currentId) }
}

/**
 * The Test runs tab's per-row pairing (M8, the next wave): one
 * occurrence (the left side, its run is the run being viewed) paired
 * with the SAME CASE's newest occurrence in the base run (the right
 * side). The host resolves the base run per row as the run's
 * predecessor in the defect's timeline: the same previous-run default
 * the run-pairing page and defaultPick resolve to, so every delta
 * reads forward. A null base means no pair (the case has no
 * occurrence of the defect in the base run's loaded feed) and the
 * HOST degrades its verb with the reason, never here.
 */
export function rowVsSides(
  row: DefectOccurrence,
  baseRunOccurrences: readonly DefectOccurrence[],
): { base: DefectOccurrence | null; current: DefectOccurrence | null } {
  let base: DefectOccurrence | null = null
  for (const o of baseRunOccurrences) {
    if (o.caseId !== row.caseId) continue
    if (!base || o.createdAt > base.createdAt) base = o
  }
  return { base, current: row }
}

// --- the three grammar targets (vue-router locations; the view navigates) --------

/**
 * Grammars 1 and 2: the run-pairing compare page (the composed
 * surface): current hosts the page, base rides ?base=. mode 'dual'
 * adds ?mode=dual (the two detail columns); the default Diff mode
 * carries no param (the page's URL law: absent = diff).
 */
export function runCompareTarget(
  project: string,
  baseId: string,
  currentId: string,
  mode: 'diff' | 'dual' = 'diff',
  spaceId = '',
): RouteLocationRaw {
  return {
    name: 'testrun-compare',
    params: spaceId ? { spaceId, project, testrunId: currentId } : { project, testrunId: currentId },
    query: mode === 'dual' ? { base: baseId, mode: 'dual' } : { base: baseId },
  }
}

/**
 * Grammar 3: the vs deep link: left = the CURRENT (newer) occurrence,
 * right = the BASE occurrence. CompareEntryView reads exactly this
 * shape (left = the run being viewed) and redirects into the
 * run-pairing page with #caseId on the defect's case; a pair it cannot
 * host falls back to the direct two-doc compare. null when a side has
 * no known occurrence.
 */
export function vsCompareTarget(
  project: string,
  sides: { base: DefectOccurrence | null; current: DefectOccurrence | null },
  spaceId = '',
): RouteLocationRaw | null {
  if (!sides.base || !sides.current) return null
  return {
    name: 'compare-results',
    params: spaceId ? { spaceId, project } : { project },
    query: {
      left: sides.current.resultId,
      leftRun: sides.current.testrunId,
      right: sides.base.resultId,
      rightRun: sides.base.testrunId,
    },
  }
}
