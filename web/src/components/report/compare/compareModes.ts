/**
 * compareModes (openspec fix-compare-unified, opus M1+M8): the shared
 * vocabulary of the UNIFIED compare shell — the mode keys, the URL
 * model (one route, mode as the path segment, base/target as query +
 * hash), and the per-mode rail/subtitle adapter shape the shell
 * renders. Pure data + tiny derivations only; fetching lives in
 * CompareModeView, presentation in CompareShell.
 *
 * THE GRAMMAR THAT UNIFIES THE THREE MODES (opus M1): Base is PINNED
 * (row 1 trigger + picker), Target is the RAIL selection (#key hash,
 * replace-written). Every rail row offers "Set as base" (push — Back
 * restores the old base). Swap trades the two in every mode.
 */

/** the three modes of the one shell */
export type CompareModeKey = 'history' | 'matrix' | 'defect'

export const MODE_KEYS: CompareModeKey[] = ['history', 'matrix', 'defect']

export function isModeKey(v: string): v is CompareModeKey {
  return (MODE_KEYS as string[]).includes(v)
}

/** the mode's display noun (the h1 reads "Compare · {noun}") */
export const MODE_NOUN: Record<CompareModeKey, string> = {
  history: 'history',
  matrix: 'matrix',
  defect: 'defect',
}

/** one segment of the mode switch (M8): count badge when known;
 * unavailable modes stay VISIBLE, disabled, with their reason */
export interface ModeSegment {
  key: CompareModeKey
  label: string
  count?: number
  disabled: boolean
  reason: string
}

/** the shell's URL params (one grammar, three modes):
 *   :mode            the path segment (M8 — it changes the entity)
 *   ?run&result      the ANCHOR result the user came from
 *   ?case            the anchor's case id (skip-the-doc optimization)
 *   ?defect          the defect id (defect mode's entity)
 *   ?base            the pinned base rid ('' = the mode's default)
 *   ?group           matrix group-by param (replace-persisted, S2)
 *   ?tab&nav&show    ride through to the back link (M7's law)
 *   #<rid>           the TARGET selection (replace-written)
 */
export interface CompareModeRoute {
  mode: CompareModeKey
  run: string
  result: string
  caseId: string
  defectId: string
  base: string
  group: string
}

/** the pair pane's title line per mode (M4 — PairHeader's #pairline):
 * history/matrix render their own line 2 (the names are identical on
 * both sides); defect renders BOTH names + the fingerprint. */
export interface PairLineChip {
  text: string
  kind: 'plain' | 'muted' | 'diff'
  title?: string
}
