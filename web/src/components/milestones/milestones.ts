/**
 * Milestones view-model (openspec add-analytics-foundations §4, wave 1):
 * the pure derivations every milestone surface shares — verdict tones,
 * the readiness census shape, transition maps, confidence copy, and the
 * typed-dimension type vocabulary. PURE by law: no fetches, no stores;
 * the specs import these directly (the view models + combobox semantics
 * deliverable).
 *
 * Backend contract note: the §1/§2 service methods (internal/query/
 * milestones.go, internal/query/analytics.go) are committed, but their
 * HTTP routes are NOT mounted yet (the D0 server lane owns mounting);
 * these helpers stay contract-shaped so the routes light the UI up
 * without a web-side rewrite.
 */
import type {
  MilestoneItem,
  MilestoneStatus,
  PropertyKeyItem,
  PropertyValueType,
  ReDeriveReport,
} from '@/api/types'

// ── vocabulary ───────────────────────────────────────────────────────────────

export const MILESTONE_STATUSES: MilestoneStatus[] = ['open', 'released', 'archived']

export const MILESTONE_KINDS = ['milestone', 'iteration'] as const

/** run-assignment sources; 'manual' always wins over derivation (the
 *  engine law — DeriveTestRunMilestone never rewrites a manual row) */
export const ASSIGNMENT_SOURCES = ['manual', 'source'] as const

export const PROPERTY_VALUE_TYPES: PropertyValueType[] = [
  'text',
  'int',
  'float',
  'semver',
  'date',
  'enum',
  'commit',
]

/** the semver preset (model.SemverPresetPattern): the named-group regex
 *  whose major/minor/patch groups register as int derived fields */
export const SEMVER_PRESET =
  '^(?P<major>0|[1-9]\\d*)\\.(?P<minor>0|[1-9]\\d*)\\.(?P<patch>0|[1-9]\\d*)(?:-(?P<prerelease>[0-9a-zA-Z-]+(?:\\.[0-9a-zA-Z-]+)*))?(?:\\+[0-9a-zA-Z-]+)?$'

// ── verdict ──────────────────────────────────────────────────────────────────

export interface VerdictBadge {
  /** the status the row's TorStatusLabel wears (its vocabulary) */
  tone: string
  label: string
  /** '' = no case stamps yet: no data, no verdict */
  empty: boolean
}

/** The §2 verdict vocabulary: failed > broken > known > unknown > passed
 *  (worst class wins), '' when no case stamps. 'known' is NOT a result
 *  status: it maps to the skipped/amber tone deliberately — a known-fail
 *  verdict is "failing, but owned by an open defect". No case stamps is
 *  nothing measured, so no status colour: the neutral hollow mark. */
export function verdictBadge(verdict: string): VerdictBadge {
  switch (verdict) {
    case 'failed':
      return { tone: 'failed', label: 'new failed', empty: false }
    case 'broken':
      return { tone: 'broken', label: 'broken', empty: false }
    case 'known':
      return { tone: 'skipped', label: 'known fail', empty: false }
    case 'unknown':
      return { tone: 'unknown', label: 'unknown / not run', empty: false }
    case 'passed':
      return { tone: 'passed', label: 'passed', empty: false }
    default:
      return { tone: 'no-results', label: 'no case data', empty: true }
  }
}

/** a released/archived milestone's verdict is FROZEN (the §2 freeze
 *  law: entering the frozen set force-stamps the final pair; runs
 *  assigned after release never move it) */
export function verdictFrozen(m: Pick<MilestoneItem, 'status'>): boolean {
  return m.status === 'released' || m.status === 'archived'
}

// ── readiness census ─────────────────────────────────────────────────────────

export interface ReadinessBucket {
  /** status-tone class + label for the census bar + summary */
  cls: string
  label: string
  n: number
  title: string
}

/** the readiness summary = the case census (the same counters the
 *  verdict rule orders by; ListMilestoneCases is the row-level source,
 *  the list row carries the aggregates). Ordered worst-first. */
export function readinessOf(m: Pick<MilestoneItem, 'caseFailed' | 'caseBroken' | 'caseKnown' | 'caseUnknown' | 'casePassed'>): ReadinessBucket[] {
  return [
    { cls: 'failed', label: 'new failed', n: m.caseFailed, title: 'failed cases no open defect owns' },
    { cls: 'broken', label: 'broken', n: m.caseBroken, title: 'broken (infrastructure) cases' },
    { cls: 'skipped', label: 'known fail', n: m.caseKnown, title: 'failed cases an open defect owns (known at stamp time)' },
    { cls: 'unknown', label: 'unknown / not run', n: m.caseUnknown, title: 'unknown and skipped (not-run) cases' },
    { cls: 'passed', label: 'passed', n: m.casePassed, title: 'passed cases' },
  ].filter((b) => b.n > 0)
}

/** one-line readiness summary, e.g. "2 new failed · 1 known fail · 41
 *  passed" ("" when no stamps) */
export function readinessSummary(m: MilestoneItem): string {
  const buckets = readinessOf(m)
  if (!buckets.length) return ''
  return buckets.map((b) => `${b.n} ${b.label}`).join(' · ')
}

/** the readiness bar widths (percent of caseTotal, ordered like the
 *  buckets) — the CSS flex renders them by ratio; a zero-total returns
 *  [] (no bar, no fake 0%) */
export function readinessWidths(m: MilestoneItem): number[] {
  if (!m.caseTotal) return []
  return readinessOf(m).map((b) => (b.n / m.caseTotal) * 100)
}

/** the named groups a regex declares (`(?P<major>…` → major): the
 *  derived-field names the registry registers under the key. Pure —
 *  the settings editor previews groups live with it. */
export function groupsOf(regex: string): string[] {
  const out: string[] = []
  const re = /\(\?P<([A-Za-z_][A-Za-z0-9_]*)>/g
  let m: RegExpExecArray | null
  while ((m = re.exec(regex))) out.push(m[1] as string)
  return out
}

// ── transitions ──────────────────────────────────────────────────────────────

export interface StatusTransition {
  to: MilestoneStatus
  label: string
  /** the consequence the UI states BEFORE the action fires (the
   *  DefectsView law: every action states its consequence first) */
  hint: string
}

/** the allowed status transitions from a milestone's current status.
 *  release/archive freeze the verdict + census (§2); unrelease
 *  re-enables the live fill. */
export function transitionsOf(status: MilestoneStatus): StatusTransition[] {
  switch (status) {
    case 'open':
      return [
        { to: 'released', label: 'Release', hint: 'Freezes the case census and verdict as the release snapshot; runs assigned after this stay out of it until unrelease.' },
        { to: 'archived', label: 'Archive', hint: 'Retires the milestone from new assignments and freezes its census and verdict.' },
      ]
    case 'released':
      return [
        { to: 'archived', label: 'Archive', hint: 'Retires the milestone from new assignments; the release snapshot stays as is.' },
        { to: 'open', label: 'Unrelease', hint: 'Re-enables the live case fill and verdict: the census tracks current truth again.' },
      ]
    default:
      return [{ to: 'open', label: 'Unarchive', hint: 'Re-opens the milestone; the live case fill and verdict resume.' }]
  }
}

// ── error surface (409-aware) ────────────────────────────────────────────────

/** milestone API errors carry guidance (the ingest.APIError law); a 409
 *  is a REFUSAL with a way out (merge/unassign/alias), not a bug — the
 *  copy says what happened + what to do next. ux-overhaul lane F
 *  (major #6): the implementation moved to the ONE shared helper
 *  (lib/errorText) so every surface composes message + guidance the
 *  same way; re-exported here so the milestone modules' existing
 *  imports keep working. */
export { errorText } from '@/lib/errorText'

// ── re-derive copy ───────────────────────────────────────────────────────────

/** the dry-run preview line: "3 runs would move, 2 would be unassigned"
 *  (+ the truncated note when the walk stopped at a bound) */
export function reDeriveLine(r: ReDeriveReport): string {
  const parts = [`${r.wouldMove} run${r.wouldMove === 1 ? '' : 's'} would move`, `${r.wouldUnassign} would be unassigned`]
  let line = parts.join(', ')
  if (r.capped) line += `; ${r.capped} stayed unassigned (auto-create cap)`
  if (r.truncated) line += '; walk truncated, run again to continue'
  return line
}

/** the APPLIED line — past tense, distinct from the dry-run copy (the
 *  report happened; it must never read "would"): "3 runs moved, 2
 *  unassigned; 3 milestones filled" */
export function reDeriveAppliedLine(r: ReDeriveReport): string {
  const filled = r.milestonesFilled ?? 0
  let line = `${r.wouldMove} run${r.wouldMove === 1 ? '' : 's'} moved, ${r.wouldUnassign} unassigned; ${filled} milestone${filled === 1 ? '' : 's'} filled`
  if (r.capped) line += `; ${r.capped} stayed unassigned (auto-create cap)`
  if (r.truncated) line += '; walk truncated, run again to continue'
  return line
}

// ── dates ────────────────────────────────────────────────────────────────────

/** a day for the Dates column: the locale's DATE-ONLY form with a
 *  four-digit year ("Nov 16, 2026"). Before the anatomy's fix round the
 *  column cut `absTime()` to its first ten characters, and en-US reads
 *  "Nov 16, 20" there: a two-digit year that reads as 2020 (the opus UI
 *  review's P1-3). lib/format's shortDate is DESIGN.md's "Nov 28"
 *  (no year); a milestone's window spans years, so the year stays. */
export function dayStamp(ms: number): string {
  return new Date(ms).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

// ── typed dimensions ─────────────────────────────────────────────────────────

/** the per-type badge glyph (text|#|dec|sem|date|enum|cmt) — badges are
 *  label+glyph, never hue-only */
export const TYPE_BADGE: Record<string, { glyph: string; label: string }> = {
  text: { glyph: 'abc', label: 'text' },
  int: { glyph: '123', label: 'integer' },
  float: { glyph: '1.5', label: 'float' },
  semver: { glyph: 'sem', label: 'semver' },
  date: { glyph: 'dat', label: 'date' },
  enum: { glyph: 'enm', label: 'enum' },
  commit: { glyph: 'cmt', label: 'commit hash' },
}

/** the inference confidence line: "seen 47 values, all match" /
 *  "seen 51, 43 matching" + the distinct count. Confirmed rows read
 *  "confirmed by <who>" (the override is truth; counters stop moving). */
export function confidenceText(row: PropertyKeyItem): string {
  if (row.status === 'confirmed') {
    const who = row.updatedBy || 'operator'
    return `confirmed by ${who}${row.updatedAt ? ` · ${new Date(row.updatedAt).toLocaleDateString()}` : ''}`
  }
  const seen = row.valuesSeen
  const matching = row.valuesMatching
  const all = seen > 0 && matching === seen
  const match = all ? 'all match' : `${matching} matching`
  const distinct = row.distinctValues > 0 ? `, ${row.distinctValues} distinct` : ''
  return `seen ${seen} value${seen === 1 ? '' : 's'}, ${match}${distinct}`
}

/** the enum suggestion the scan surfaces when a key has few distinct
 *  values (a suggestion, never auto-committed — the operator confirms).
 *  A CONFIRMED row never suggests: the override is truth, and the stale
 *  scan flag must not nag beside it. */
export function enumSuggestionText(row: PropertyKeyItem): string | null {
  if (!row.enumSuggested || row.status === 'confirmed') return null
  return `${row.distinctValues} distinct values so far: suggest enum`
}

/** derived-group rows group under their base key (version.major under
 *  version); the registry lists base keys first then groups by parent */
export function groupPropertyKeys(rows: PropertyKeyItem[]): { base: PropertyKeyItem; groups: PropertyKeyItem[] }[] {
  const bases = rows.filter((r) => !r.parentKey).map((base) => ({ base, groups: [] as PropertyKeyItem[] }))
  const byKey = new Map(bases.map((b) => [b.base.key, b]))
  for (const r of rows) {
    if (!r.parentKey) continue
    const host = byKey.get(r.parentKey)
    if (host) host.groups.push(r)
    else bases.push({ base: { ...r, parentKey: '' }, groups: [r] })
  }
  return bases
}
