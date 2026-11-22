/**
 * THE one state tone map (add-design-system S1, DESIGN.md §2.3/§3.3):
 * defect states and run verdicts → one tone vocabulary, one token per
 * tone. Replaces the three private copies of the defect map
 * (DefectStatusGlyph's SPECS, DefectTooltip's st-* classes,
 * RegistryRow's ACCENT_TONE — §1.4). LAW L7 (fix round): defect state
 * tones BELONG here alone — the law's gate lands in S2 with a KNOWN
 * ratchet seeded by today's raw `--tor-status-unstable-text, #hex`
 * fallback sites (DashboardView, DefectTooltip, DefectStatusGlyph,
 * RegistryRow, base.css); each slice that adopts this map deletes its
 * entries. The claim is the destination: THIS map binds tokens with
 * no fallback — the token is always defined.
 *
 * Tones are NAMES, not colors: consumers bind `var(--…)` through the
 * token names below or STATUS_PALETTE's canvas hexes — never a raw
 * fallback. `neutral` is deliberate: a suppression (muted) or an empty
 * run (no-results) is NEVER a status hue — no fill token exists for
 * it, by law.
 */

export type StateTone =
  | 'failed'
  | 'broken'
  | 'passed'
  | 'skipped'
  | 'unknown'
  | 'unstable'
  | 'neutral'

export interface ToneTokens {
  /** the quiet grammar's ink: status text/icons/dots on surfaces */
  readonly text: string
  /** the capsule (badge) grammar's fill, when the tone has a filled
   *  -bg role. neutral has none (the no-hue law); unstable's pill
   *  fills with its text token over a primary surface instead. */
  readonly fill?: string
  /** the capsule grammar's ink ON that fill (the AA-measured pair) */
  readonly onFill?: string
}

/** tone → the CSS custom-property names (values bound in brand.css;
 *  AA-gated per pair by web/tests/statusContrast.spec.ts §8.1). */
export const TONE_TOKENS: Record<StateTone, ToneTokens> = {
  failed: {
    text: '--color-status-failed-text',
    fill: '--color-status-failed-bg',
    onFill: '--color-status-failed-on-bg',
  },
  broken: {
    text: '--color-status-broken-text',
    fill: '--color-status-broken-bg',
    onFill: '--color-status-broken-on-bg',
  },
  passed: {
    text: '--color-status-passed-text',
    fill: '--color-status-passed-bg',
    onFill: '--color-status-passed-on-bg',
  },
  skipped: {
    text: '--color-status-skipped-text',
    fill: '--color-status-skipped-bg',
    onFill: '--color-status-skipped-on-bg',
  },
  unknown: {
    text: '--color-status-unknown-text',
    fill: '--color-status-unknown-bg',
    onFill: '--color-status-unknown-on-bg',
  },
  unstable: {
    // amber, never a status hue (DESIGN.md §1.4); no filled -bg role
    text: '--tor-status-unstable-text',
  },
  neutral: {
    // a suppression is never a verdict; an empty run is an observation
    text: '--color-text-muted',
  },
}

export type StateKind = 'defect' | 'run'

/**
 * stateTones[kind][state] (DESIGN.md §3.3) — the wire state's tone.
 *  - defect: the workflow states (new/known/fixed/verified/invalid)
 *    plus the registry row kinds (queue = a suggestion waiting, muted
 *    = a suppression, neutral by law).
 *  - run: the derived RunVerdict vocabulary (failed/unstable/passed/
 *    no-results) AND the raw per-result status family — one verdict
 *    tone set for both.
 */
export const stateTones: Record<StateKind, Record<string, StateTone>> = {
  defect: {
    new: 'failed', // found, not yet triaged
    // fix-defect-icon-system §2a: the Open lane is ONE lane with one
    // red (the registry chip, the pill, the nav badge) — salmon broken
    // keeps its single meaning, the Allure result status
    known: 'failed', // acknowledged, still failing
    fixed: 'unstable', // fixed, verifying
    verified: 'passed', // closed: fixed
    invalid: 'skipped', // closed: not a defect
    queue: 'unknown', // suggested, waiting for triage
    dismissed: 'neutral', // the dismissed candidate: quiet, never a hue
    muted: 'neutral', // recorded, but never a status hue
  },
  run: {
    failed: 'failed',
    broken: 'broken',
    unknown: 'unknown',
    passed: 'passed',
    skipped: 'skipped',
    unstable: 'unstable',
    'no-results': 'neutral', // an empty run is an observation, not a green read
  },
}

/** null-safe lookup: the state's tone, or null for an unknown state
 *  (callers fall back to their surface's neutral default). */
export function stateTone(kind: StateKind, state: string): StateTone | null {
  return stateTones[kind]?.[state] ?? null
}
