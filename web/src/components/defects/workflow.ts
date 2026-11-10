/**
 * The defect workflow model (openspec add-defect-view-refactoring §1,
 * slice S2 → the V3 state presentation, DESIGN-DETAIL-V3 §3): the
 * client mirror of the wire state machine (internal/triage/service.go
 * allowedTransitions + the manual overrides: verified/invalid from any
 * state), the verb vocabulary (§3.2), the T1/T2 tier rules (§1.2), the
 * plain-language state presentation (stateLabel, nextStepSentence,
 * pathFor) and the non-atomic merge composition shared by MergeDefects
 * and the registry bulk bar.
 *
 * The 409 law: every transition surface renders only what
 * transitionAllowed permits, so the machine's conflict answer is
 * impossible to trigger from the UI.
 */

import { api } from '@/api/client'
import { relTime } from '@/lib/format'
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

/** the verb for a transition (§3.2's verb map: the plain words; the
 *  wire words never render). Reopen is honest for invalid -> new
 *  because BOTH machines permit the edge (advisor round 3); a
 *  merge-voided invalid never offers it (DefectHeader's Merged-into) */
export function verbFor(from: string, to: string): string {
  if (to === 'known') return from === 'new' ? 'Acknowledge' : 'Reopen'
  if (to === 'fixed') return 'Mark fixed'
  if (to === 'verified') return from === 'fixed' ? 'Close as fixed' : 'Close as fixed now'
  if (to === 'invalid') return 'Close as not a defect'
  if (to === 'new') return 'Reopen'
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

// --- the V3 state presentation (DESIGN-DETAIL-V3 §3) ---------------------------
//
// The wire stays new|known|fixed|verified|invalid. ONLY the UI words
// change (Q1): one plain-language vocabulary for the pill, the rows,
// the group headers and every aria name, all from stateLabel() (X1).
// "Watching" never appears; "Closed" is only ever said of verified
// and invalid (§3.2's rules).

/** the plain-language state words (§3.2's pill column) */
export function stateLabel(state: string): string {
  switch (state) {
    case 'new':
      return 'New'
    case 'known':
      return 'Open'
    case 'fixed':
      return 'Fixed, verifying'
    case 'verified':
      return 'Closed: fixed'
    case 'invalid':
      return 'Closed: not a defect'
    case 'queue':
      return 'Suggested'
    case 'muted':
      return 'Muted'
    default:
      return state
  }
}

/** the registry group a state belongs to (R7's groups; the crumb tail) */
export function stateGroup(state: string): string {
  switch (state) {
    case 'new':
      return 'New'
    case 'known':
      return 'Open'
    case 'fixed':
      return 'Verifying'
    case 'verified':
    case 'invalid':
      return 'Closed'
    case 'queue':
      return 'Suggested'
    case 'muted':
      return 'Muted'
    default:
      return state
  }
}

/** the lifecycle path (§3.4): four sequential nodes; the not-a-defect
 *  exit is a branch from any state, never a fifth step */
export const PATH_STATES: readonly WireState[] = ['new', 'known', 'fixed', 'verified']

/** one node of the rendered track */
export interface PathNode {
  state: WireState
  label: string
  current: boolean
}

/** the track with the current node marked (the popover + the Overview
 *  Lifecycle rail render this read-only; the path is never a ladder of
 *  buttons, StateStepper retired) */
export function pathFor(state: string): readonly PathNode[] {
  return PATH_STATES.map((s) => ({ state: s, label: stateLabel(s), current: s === state }))
}

/** the verification policy shape nextStepSentence/moveConsequence read
 *  (EffectiveResolution['policy']); mode is a string so partial mocks
 *  stay honest */
export interface VerificationPolicy {
  mode: string
  n?: number | null
  withinDays?: number | null
}

/** the policy in half a sentence: "3 green runs in a row" and friends */
export function policyWords(policy?: VerificationPolicy | null): string {
  if (!policy) return 'the verification policy'
  if (policy.mode === 'occurrence') return `${policy.n ?? 3} green runs in a row`
  if (policy.mode === 'quietWindow')
    return `${policy.withinDays ?? '?'} days without a failure`
  return 'a manual close'
}

/** the consequence line under a Change-state destination (§3.4): the
 *  move's effect in one sentence, the aria-describedby target */
export function moveConsequence(from: string, to: string, policy?: VerificationPolicy | null): string {
  switch (to) {
    case 'known':
      return from === 'new'
        ? 'Acknowledges the defect. It stays open until a fix ships.'
        : 'Reopens the defect. Automatic verification turns off until someone closes it as fixed or not a defect.'
    case 'fixed':
      return `Lifts the mutes it drove. Closes after ${policyWords(policy)}.`
    case 'verified':
      return from === 'fixed'
        ? 'Closes the defect and lifts the mutes it drove.'
        : 'Skips verification: closes now. Mutes lift.'
    case 'invalid':
      return 'Stops matching failures. Mutes lift; history stays.'
    case 'new':
      return 'Restores it as new. It starts matching failures again.'
    default:
      return ''
  }
}

/** the fields nextStepSentence reads off a defect (SignatureDefect
 *  satisfies it; tests can pass the minimum) */
export interface NextStepDefect {
  state: string
  createdAt: number
  updatedAt: number
  fixedAt?: number | null
  verifiedAt?: number | null
}

export interface NextStepContext {
  /** the effective verification policy (the detail's resolutionPolicy) */
  policy?: VerificationPolicy | null
  /** consecutive green runs since the fix (greenRunProgress's answer) */
  greenRuns?: number | null
  /** the surviving defect when a merge retired this invalid (the
   *  advisor round 3 presentation; null = a plain hand close) */
  mergedInto?: { id: string; title: string } | null
}

/** the sentence under the info line (§3.2): the current state in plain
 *  words plus what happens next, keyed off the policy */
export function nextStepSentence(defect: NextStepDefect, ctx: NextStepContext = {}): string {
  switch (defect.state) {
    case 'new':
      return `Found ${relTime(defect.createdAt)}. Nobody has triaged it yet.`
    case 'known':
      return `Open since ${relTime(defect.createdAt)}. Mark it fixed when a fix ships.`
    case 'fixed': {
      const tail = 'A new failure reopens it.'
      const policy = ctx.policy ?? null
      if (policy?.mode === 'quietWindow')
        return `Closes within ${policy.withinDays ?? '?'} days without a failure. ${tail}`
      if (policy && policy.mode !== 'occurrence') return `Closes when someone verifies the fix. ${tail}`
      const n = policy?.n ?? 3
      const green =
        ctx.greenRuns !== undefined && ctx.greenRuns !== null && ctx.greenRuns >= 0
          ? `: ${Math.min(ctx.greenRuns, n)} of ${n} so far`
          : ''
      return `Closes after ${n} green runs in a row${green}. ${tail}`
    }
    case 'verified':
      return `Closed ${relTime(defect.verifiedAt ?? defect.updatedAt)}. A new failure reopens it.`
    case 'invalid': {
      if (ctx.mergedInto)
        return `Merged into "${ctx.mergedInto.title}". Its occurrences moved to the surviving defect.`
      return `Closed as not a defect ${relTime(defect.updatedAt)}. Its failures no longer match it.`
    }
    default:
      return ''
  }
}

/** the consecutive green runs since the fix (the Fixed sentence's
 *  "1 of 3" progress): walks the timeline newest to oldest; a run
 *  counts when it postdates the fix, hit nothing and passed a linked
 *  case; any hit ends the streak. The server stays authoritative at
 *  verify time; this is the honest display count */
export function greenRunProgress(
  timeline: readonly { at: number; occurrences: number; evidence: boolean }[],
  fixedAt?: number | null,
): number {
  if (!fixedAt) return 0
  let green = 0
  for (const t of timeline) {
    if (t.at < fixedAt) break // before this fix: not its evidence
    if (t.occurrences > 0) break // a failure ends the streak
    if (t.evidence) green++
  }
  return green
}

/** the aria-live announcement for a fired state change (§3.4): the
 *  past-tense verb, the consequence, and the Undo window in words for
 *  T1 holds (X5: deferred commits are never silent to screen readers) */
export function announcementFor(
  to: string,
  tier: ActionTier,
  from = '',
  policy?: VerificationPolicy | null,
): string {
  const undo = tier === 't1' ? ' Undo available for 6 seconds.' : ''
  switch (to) {
    case 'known':
      return from === 'new'
        ? `Acknowledged. Open until a fix ships.${undo}`
        : `Reopened. Automatic verification turns off until someone closes it as fixed or not a defect.${undo}`
    case 'fixed':
      return `Marked fixed. Closes after ${policyWords(policy)}.${undo}`
    case 'verified':
      return from === 'fixed'
        ? `Closed as fixed. Mutes lift.${undo}`
        : `Closed as fixed now, skipping verification. Mutes lift.${undo}`
    case 'invalid':
      return `Closed as not a defect. It stops matching failures. Mutes lift.${undo}`
    case 'new':
      return `Reopened as new. It starts matching failures again.${undo}`
    default:
      return ''
  }
}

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
