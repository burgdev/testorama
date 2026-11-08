/**
 * The defect workflow model (openspec add-defect-view-refactoring §1,
 * slice S2): the client mirror of the wire state machine
 * (internal/triage/service.go allowedTransitions + the manual overrides:
 * verified/invalid from any state), the verb vocabulary (§1.1), the
 * T1/T2 tier rules (§1.2), and the non-atomic merge composition shared
 * by MergeDefects and the registry bulk bar (the S0 atomic endpoint
 * replaces it later; until then BOTH callers run the same ordered PUTs).
 *
 * The 409 law: every transition surface renders only what
 * transitionAllowed permits, so the machine's conflict answer is
 * impossible to trigger from the UI.
 */

import { api } from '@/api/client'
import {
  effectivePattern,
  mergeOutcome,
  NEVER_MATCH,
  type SignatureDefect,
} from '@/components/defects/signature'

export type WireState = 'new' | 'known' | 'fixed' | 'verified' | 'invalid'

/** the machine's non-override edges (verified/invalid are always allowed) */
const MACHINE: Record<string, readonly string[]> = {
  new: ['known'],
  known: ['fixed'],
  fixed: ['verified', 'known'],
  verified: ['known'],
  invalid: ['new'],
}

/** may `from` move to `to`? mirrors transitionAllowed in the service */
export function transitionAllowed(from: string, to: string): boolean {
  if (to === 'verified' || to === 'invalid') return true // manual overrides
  return (MACHINE[from] ?? []).includes(to)
}

/** the five chips in stepper order, grouped into the three bands (§1.1) */
export const BANDS: readonly { label: string; states: readonly WireState[] }[] = [
  { label: 'Open', states: ['new', 'known'] },
  { label: 'Closed, watching', states: ['fixed'] },
  { label: 'Closed', states: ['verified', 'invalid'] },
]

/** the verb for a transition (§1.1's verb map) */
export function verbFor(from: string, to: string): string {
  if (to === 'known') return from === 'new' ? 'Acknowledge' : 'Reopen'
  if (to === 'fixed') return 'Mark fixed'
  if (to === 'verified') return 'Verify'
  if (to === 'invalid') return 'Invalidate'
  if (to === 'new') return 'Restore'
  return to
}

export type ActionTier = 't1' | 't2'

/**
 * The tier of a transition (§1.2/§1.3): T2 (inline consequence strip,
 * no undo) for verify skipping fixed, the human reopen (it pins
 * exemption) and invalidate; T1 (deferred commit + Undo) for
 * acknowledge, mark fixed, verify from fixed and restore.
 */
export function actionTier(from: string, to: string): ActionTier {
  if (to === 'invalid') return 't2'
  if (to === 'verified' && from !== 'fixed') return 't2'
  if (to === 'known' && (from === 'fixed' || from === 'verified')) return 't2'
  return 't1'
}

/** the §2.5 detail-context key bound to an intent ('' = unkeyed) */
export function keyForIntent(to: string, from: string): string {
  if (to === 'known' && from === 'new') return 'a'
  if (to === 'fixed') return 'f'
  if (to === 'verified') return 'v'
  if (to === 'invalid') return 'i'
  return ''
}

/**
 * The canonical forward move from a state (the action bar's one filled
 * button, §2.4): acknowledge from new, mark fixed from known, verify
 * from fixed, reopen from verified, restore from invalid.
 */
export function primaryIntent(state: string): string {
  switch (state) {
    case 'new':
      return 'known'
    case 'known':
      return 'fixed'
    case 'fixed':
      return 'verified'
    case 'verified':
      return 'known'
    case 'invalid':
      return 'new'
    default:
      return ''
  }
}

/** the defect was reopened by a recurrence (not by a human): known
 *  again, once fixed, and the human-reopen pin never landed
 *  (transitionTx: a human reopen pins verifyExempt; the system's does
 *  not) — the §1.3 #7 regressed glyph condition */
export function isRegression(state: string, fixedAt?: number, verifyExempt?: boolean): boolean {
  return state === 'known' && !!fixedAt && !verifyExempt
}

/** the valid defect categories (the server's validCategory set) */
export const DEFECT_CATEGORIES = ['product', 'test', 'env', 'known'] as const

/** the bulk T1/T2 threshold (§1.3): 10 or more rows confirm as T2 */
export const BULK_T2_THRESHOLD = 10

/** the aggregate side-effect sentence for a bulk verb (the T2 strip's
 *  second sentence, §1.3: "<Verb> <n> defects. <aggregate side effects>.") */
export function bulkSideEffects(to: string): string {
  switch (to) {
    case 'known':
      return 'Known defects keep their linked cases muted.'
    case 'fixed':
      return 'Mutes they drove lift and verification starts.'
    case 'verified':
      return 'Mutes they drove lift and the defects close.'
    case 'invalid':
      return 'Mutes lift and their occurrences stay in history.'
    default:
      return ''
  }
}

// --- the non-atomic merge composition (the S1 path, shared) ---------------------
//
// S0's POST /defects/{id}/merge will replace this; until it lands BOTH
// the detail's MergeDefects and the registry bulk bar run the SAME
// ordered composition (target broadened FIRST so the voided source's
// occurrences re-match into an override that already claims them).

export interface ClientMergeResult {
  /** why no single pattern pair could represent the union, or null */
  reason: 'opposite-wildcards' | 'already-covered' | null
  /** occurrences detached from the source (the void's response) */
  detached: number
  /** the target WAS broadened (the caller's failure copy needs this) */
  broadened: boolean
}

/**
 * Runs the ordered client merge: (1) broaden the target's pattern to
 * claim both shapes, (2) void the source (its occurrences re-match; its
 * fingerprint unclaims, no resurrection), (3) optionally retire the
 * source as invalid. Throws after step 1 failures with
 * `{ stage: 'broaden' }`; after step 2 failures with
 * `{ stage: 'void', broadened }` — the caller toasts the exact state
 * left behind (design finding 8).
 */
export async function runClientMerge(
  project: string,
  source: SignatureDefect,
  target: SignatureDefect,
  retire: boolean,
): Promise<ClientMergeResult> {
  const outcome = mergeOutcome(effectivePattern(target), effectivePattern(source))
  const merged = outcome.pattern
  let broadened = false
  if (merged) {
    try {
      await api(`/api/v1/projects/${project}/defects/${target.id}/pattern`, {
        method: 'PUT',
        body: {
          message: merged.message,
          trace: merged.trace,
          note: `merge ${source.id} into ${target.id}: pattern broadened to claim the merged shape`,
        },
      })
      broadened = true
    } catch (err) {
      throw Object.assign(new Error((err as Error).message), { stage: 'broaden' })
    }
  }
  const voidRes = await api<{ data: { detached: number } }>(
    `/api/v1/projects/${project}/defects/${source.id}/pattern`,
    {
      method: 'PUT',
      body: {
        message: NEVER_MATCH,
        trace: '',
        note: `merged into ${target.id}: pattern voided, fingerprint unclaimed (no resurrection)`,
      },
    },
  ).catch((err: Error) => {
    throw Object.assign(new Error(err.message), { stage: 'void', broadened })
  })
  const detached = voidRes.data.detached
  if (retire) {
    try {
      await api(`/api/v1/projects/${project}/defects/${source.id}/transition`, {
        method: 'POST',
        body: { to: 'invalid', note: `merged into ${target.id}` },
      })
    } catch {
      /* the merge itself succeeded; retiring is bookkeeping */
    }
  }
  return { reason: outcome.reason, detached, broadened }
}
