/**
 * registryRows (openspec add-defect-view-refactoring, OWNER RULING 2 /
 * U1): the unified registry's pure model — the ONE list that merges the
 * former Defects / Queue / Mutes lanes. "Are this not all the same with
 * different status? Just show the status and add a toggle to filter
 * them fast (like a test run status)."
 *
 * Everything here is jsdom-testable by design (no DOM, no fetch): the
 * row model, the honest chip-composition law, the merged sort, and the
 * primary-verb derivation. The SHELL owns the fetches and the actions.
 *
 * THE CHIP LAW (OWNER ROUND 2026-11-10, item 4 — whole-set counts):
 *   the status chips' badges are WHOLE-SET numbers, always. A badge
 *   never answers "what would this chip add to the active filter"
 *   (the facet-of-the-filter reading the owner rejected: selecting
 *   Open made Closed read 1 and Suggested read 0). It answers "how
 *   many rows does this chip ALONE select" over the unfiltered
 *   population, so the counts do not change when another chip, the
 *   search, Category or Override activates, and a chip disables only
 *   at whole-set zero — an honest empty, never a filter artifact. A
 *   nonzero chip stays clickable under any filter (a composition can
 *   still select zero rows; the list then shows its honest empty
 *   state, e.g. Muted+Closed: a driven mute lifts when its defect
 *   closes, so the composition is provably empty while both badges
 *   keep their whole-set counts).
 *
 * THE COMPOSITION LAW (which rows a chip set selects — unchanged):
 *   Open / Closed are DEFECT-STATE filters; Queue / Muted are row-KIND
 *   filters. The run-view grammar is a multi-select set where Total IS
 *   the empty set. Composition:
 *
 *   - a DEFECT row matches iff its state's bucket chip (open: new|
 *     known; closed: fixed|verified|invalid) is active.
 *   - a SUGGESTION row matches iff Queue is active, and when a state
 *     chip is also active, only through its CANDIDATE's state — which
 *     the wire honestly carries only for the kinds whose candidate is
 *     pinned by construction:
 *       kind 'verify'  → the candidate is FIXED (the row surfaces only
 *                        after fixed_at passed without N greens) → closed
 *       kind 'scope'   → scopedDefectsTx only loads state IN
 *                        ('new','known') → open
 *       fingerprint+medium (merge candidate) → the candidate's state is
 *                        NOT on the wire (new/known/fixed/verified are
 *                        all possible server-side) → matches no state
 *       fingerprint plain → creates a defect, there is no candidate →
 *                        matches no state
 *   - a MUTE row matches iff Muted is active, and when a state chip is
 *     also active, only when defect-driven: a mute carrying defectId
 *     lifts automatically when its defect closes (fixed|verified|
 *     invalid all lift it), so a live driven mute's defect is OPEN by
 *     construction. Manual mutes (no defectId) carry no defect state.
 *     => Muted+Closed is provably EMPTY: the list shows its honest
 *        empty state, but the Closed badge keeps its whole-set count
 *        and stays clickable (the owner's law; the old count-0 disable
 *        was the filter artifact the owner rejected).
 *
 * Badge source (U3, one source kept): the SHELL feeds every badge from
 * the server envelopes' whole-set totals — fetched WITHOUT the search
 * — so a badge is honest past the fetch caps and never narrows.
 */
import type { Mute } from '@/api/types'
import { CLOSED_DEFECT_STATES } from '@/components/defects/overview/defectOverview'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

/** the four filter chips; the run view's grammar (Total = the empty set) */
export type RegistryChip = 'open' | 'closed' | 'queue' | 'muted'

/** canonical URL order for ?status= */
export const REGISTRY_CHIPS: readonly RegistryChip[] = ['open', 'closed', 'queue', 'muted']

export const CHIP_LABELS: Record<RegistryChip, string> = {
  open: 'Open',
  closed: 'Closed',
  /** X2 (DESIGN-DETAIL-V3 §7): "Suggested" names what the triager acts
   *  on, not the mechanism (matching the glyph's own title
   *  "Suggestion"); the URL key stays `queue` */
  queue: 'Suggested',
  muted: 'Muted',
}

/** ONE list, three row kinds (the ruling: "the detail content is for
 *  all almost the same" — the kind rides the glyph + a line-2 token) */
export interface UnifiedRow {
  kind: 'defect' | 'queue' | 'mute'
  /** the row's selection-channel id (defect id / suggestion id / mute id) */
  id: string
  defect?: SignatureDefect
  suggestion?: SignatureSuggestion
  mute?: Mute
}

/** the loaded sources in one array (defect rows first-open-then-closed
 *  is irrelevant: the shell sorts the merged list) */
export function buildUnifiedRows(
  defects: SignatureDefect[],
  queue: SignatureSuggestion[],
  mutes: Mute[],
): UnifiedRow[] {
  return [
    ...defects.map((d) => ({ kind: 'defect' as const, id: d.id, defect: d })),
    ...queue.map((s) => ({ kind: 'queue' as const, id: s.id, suggestion: s })),
    ...mutes.map((m) => ({ kind: 'mute' as const, id: m.id, mute: m })),
  ]
}

/** defect state → chip bucket (open: new|known; closed: fixed|verified|invalid) */
export function defectBucket(state: string): 'open' | 'closed' {
  return CLOSED_DEFECT_STATES.includes(state) ? 'closed' : 'open'
}

/** a suggestion's candidate-defect state, when the wire pins it by
 *  construction (verify suggestions mint only after fixed_at, scope
 *  candidates load as new|known). MINT-TIME truth, not live: a
 *  suggestion can outlive its defect closing (or moving on) — the
 *  bucket then reflects where the candidate WAS, never a guess about
 *  where it is now (else unknown/absent) */
export function suggestionCandidateState(s: SignatureSuggestion): 'open' | 'closed' | null {
  if (s.kind === 'verify') return 'closed'
  if (s.kind === 'scope') return 'open'
  return null
}

/** a mute's driving-defect state: driven mutes lift when the defect
 *  closes (fixed/verified/invalid) and a mute against a closed defect
 *  is refused (409), so a live driven mute's defect is open by
 *  construction — unlike suggestions above, this one holds live */
export function muteDefectState(m: Mute): 'open' | null {
  return m.defectId ? 'open' : null
}

/** the honest match law (see the module doc): a kind chip scopes the
 *  list to that kind (state chips then narrow through the candidate
 *  relation); with no kind chip the state chips select defect rows */
export function matchesChips(row: UnifiedRow, active: ReadonlySet<RegistryChip>): boolean {
  if (active.size === 0) return true // Total: the empty set
  const states = (['open', 'closed'] as const).filter((c) => active.has(c))
  const kindScoped = active.has('queue') || active.has('muted')
  if (row.kind === 'defect') {
    // defect rows live in the PURE state views: a kind chip on means
    // the triager asked for suggestions/mutes, narrowed by candidate
    return !kindScoped && states.includes(defectBucket(row.defect!.state))
  }
  if (row.kind === 'queue') {
    if (!active.has('queue')) return false
    if (!states.length) return true
    const cs = suggestionCandidateState(row.suggestion!)
    return cs !== null && states.includes(cs)
  }
  // mute
  if (!active.has('muted')) return false
  if (!states.length) return true
  return states.includes('open') && muteDefectState(row.mute!) === 'open'
}

/** the quick filters (R6's row: Category ▾ · Override · Sort) — pure
 *  client-side passes over the LOADED rows, exactly the search's law
 *  (defects also narrow server-side via ?q=; these ride the URL as
 *  ?cat= and ?match=override so links reproduce the view) */
export interface QuickFilter {
  /** '' = all categories */
  cat: string
  /** true = only rows matching through a human pattern override */
  override: boolean
}

/** the honest quick-filter law: a category or override filter scopes
 *  the list to the rows that CARRY the dimension — mutes have no
 *  category and never match an override; suggestions have a category
 *  but no match source; defects carry both */
export function matchesQuick(row: UnifiedRow, f: QuickFilter): boolean {
  if (f.cat) {
    const cat = row.defect?.category ?? row.suggestion?.category
    if (cat !== f.cat) return false
  }
  if (f.override && row.defect?.matchSource !== 'override') return false
  return true
}

/** ── R7: the Group by model (client-side over the loaded rows) ──────────
 *
 *  The allure-parity tree law applies verbatim: levels a row does not
 *  carry are SKIPPED, never synthesized as an "Unknown" group — such
 *  rows attach to the nearest known ancestor, which for a one-level
 *  grouping is the ROOT (flat leaves above/below the groups). */
export type RegistryGroupBy = 'none' | 'status' | 'category' | 'case'

export const GROUP_BY_OPTIONS: readonly { value: RegistryGroupBy; label: string }[] = [
  { value: 'none', label: 'None' },
  { value: 'status', label: 'Status' },
  { value: 'category', label: 'Category' },
  { value: 'case', label: 'Test case' },
]

export interface RegistryGroup {
  key: string
  label: string
  /** the plain-language state word when grouping by status ('' else) */
  status?: string
  rows: UnifiedRow[]
}

export interface GroupedRegistry {
  groups: RegistryGroup[]
  /** rows with no group key on the wire: root leaves (never "Unknown") */
  rootRows: UnifiedRow[]
}

/** status grouping: the wire states mapped to the plain-language group
 *  words (§3.2's vocabulary; empty groups are hidden by construction —
 *  only keys with rows are returned) */
function statusGroupOf(row: UnifiedRow): string {
  if (row.kind === 'queue') return 'suggested'
  if (row.kind === 'mute') return 'muted'
  switch (row.defect!.state) {
    case 'new':
      return 'new'
    case 'known':
      return 'open'
    case 'fixed':
      return 'verifying'
    default:
      return 'closed' // verified | invalid
  }
}

const STATUS_GROUP_ORDER: readonly { key: string; label: string }[] = [
  { key: 'suggested', label: 'Suggested' },
  { key: 'new', label: 'New' },
  { key: 'open', label: 'Open' },
  { key: 'verifying', label: 'Verifying' },
  { key: 'closed', label: 'Closed' },
  { key: 'muted', label: 'Muted' },
]

/** one row's group entry under a grouping: null = no key on the wire
 *  (the row stays a root leaf — the parity law, never "Unknown") */
function groupEntryOf(
  r: UnifiedRow,
  by: RegistryGroupBy,
): { key: string; label: string; status?: string } | null {
  if (by === 'status') {
    const key = statusGroupOf(r)
    return { key, label: STATUS_GROUP_ORDER.find((g) => g.key === key)!.label, status: key }
  }
  if (by === 'category') {
    const cat = r.defect?.category ?? r.suggestion?.category
    if (!cat) return null // mutes carry no category
    return { key: cat, label: cat.charAt(0).toUpperCase() + cat.slice(1) }
  }
  // 'case': only rows that NAME a case on the wire group; defects
  // carry just a caseCount (never which) and stay root leaves
  const caseId = r.suggestion?.caseId ?? r.mute?.caseId
  if (!caseId) return null
  return { key: caseId, label: r.mute?.caseName || caseId }
}

/** the groups a row set forms under one Group by choice. Category and
 *  Test case sort their groups by label (deterministic); Status keeps
 *  the lifecycle order above. Rows inside a group keep the incoming
 *  order (the sort menu already ordered them). */
export function groupRegistryRows(rows: UnifiedRow[], by: RegistryGroupBy): GroupedRegistry {
  if (by === 'none') return { groups: [], rootRows: rows }
  const buckets = new Map<string, RegistryGroup>()
  const rootRows: UnifiedRow[] = []
  for (const r of rows) {
    const entry = groupEntryOf(r, by)
    if (!entry) {
      rootRows.push(r)
      continue
    }
    let g = buckets.get(entry.key)
    if (!g) {
      g = { ...entry, rows: [] }
      buckets.set(entry.key, g)
    }
    g.rows.push(r)
  }
  const groups = [...buckets.values()]
  if (by === 'status') {
    const order = new Map(STATUS_GROUP_ORDER.map((g, i) => [g.key, i]))
    groups.sort((a, b) => order.get(a.key)! - order.get(b.key)!)
  } else {
    groups.sort((a, b) => a.label.localeCompare(b.label))
  }
  return { groups, rootRows }
}

/** which groups start EXPANDED (R7): Suggested and Open when present
 *  (the triage-inbox groups); every group for the other groupings */
export function defaultExpandedKeys(by: RegistryGroupBy, groups: RegistryGroup[]): Set<string> {
  if (by === 'status') {
    const want = new Set(['suggested', 'open'])
    return new Set(groups.filter((g) => want.has(g.key)).map((g) => g.key))
  }
  return new Set(groups.map((g) => g.key))
}

/** the whole-set count of one chip (the badge law, owner round
 *  2026-11-10): the rows the chip ALONE would select over the given
 *  population — the active set never enters (counts do not move when
 *  another chip, the search, Category or Override activates; 0 = the
 *  chip's honest empty and its disable) */
export function countForChip(
  rows: UnifiedRow[],
  chip: RegistryChip,
): number {
  return rows.filter((r) => matchesChips(r, new Set([chip]))).length
}

/** the search's client-side pass (defects filter server-side via ?q=;
 *  queue/mutes have no server q — the loaded pages filter here) */
export function rowSearchText(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.title
  if (row.kind === 'queue')
    return `${row.suggestion!.sampleMessage ?? ''} ${row.suggestion!.caseId}`
  return `${row.mute!.caseName ?? ''} ${row.mute!.caseId} ${row.mute!.reason}`
}

/** the merged sort: one menu, every kind answers every key (absent
 *  values sink honestly — a mute has no occurrence count) */
export function sortValueOf(row: UnifiedRow, k: RegistrySortKey): string | number {
  const d = row.defect
  const s = row.suggestion
  const m = row.mute
  switch (k) {
    case 'title':
      return rowTitle(row).toLowerCase()
    case 'category':
      return d?.category ?? s?.category ?? ''
    case 'occurrences':
      return d?.occurrences ?? s?.occurrences ?? 0
    case 'cases':
      return d?.caseCount ?? 0
    case 'age':
      return d?.createdAt ?? s?.firstSeenAt ?? m?.createdAt ?? 0
    case 'lastFound':
      return d?.lastOccurrenceAt ?? d?.updatedAt ?? s?.lastSeenAt ?? m?.createdAt ?? 0
    case 'updated':
      return d?.updatedAt ?? s?.lastSeenAt ?? m?.createdAt ?? 0
  }
}

/** the row's line-1 name (defect title / sample message / case name) */
export function rowTitle(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.title
  if (row.kind === 'queue')
    return row.suggestion!.sampleMessage?.split('\n')[0]?.slice(0, 200) || row.suggestion!.id.slice(0, 24)
  return row.mute!.caseName || row.mute!.caseId.slice(0, 14)
}

/** the status the glyph renders: the defect's state, or the row kind */
export function rowStatus(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.state
  return row.kind === 'queue' ? 'queue' : 'muted'
}

/** bulk checkboxes ride defect + queue rows only (a mute's only action
 *  is its own Demute — no bulk verb exists for it) */
export function rowSelectable(row: UnifiedRow): boolean {
  return row.kind !== 'mute'
}

/** U2: the primary verb a queue row carries (the tier logic's label) */
export function queueVerb(s: SignatureSuggestion): 'Verify' | 'Merge' | 'Confirm' {
  if (s.kind === 'verify') return 'Verify'
  if (s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId) return 'Merge'
  return 'Confirm'
}

/** U2: does confirming need the T2 strip? (§1.3 #1: >1 occurrence when
 *  creating; #2: every merge) — T0 rows confirm straight from the row */
export function queueConfirmNeedsStrip(s: SignatureSuggestion): boolean {
  if (queueVerb(s) === 'Merge') return true
  return s.kind === 'fingerprint' && s.confidence !== 'medium' && !s.defectId && s.occurrences > 1
}

/** the honest one-line summary of WHAT a chip filter currently means —
 *  the lane's empty state explains the composition, never "nothing" */
export function describeChips(active: ReadonlySet<RegistryChip>): string {
  if (!active.size) return 'all rows'
  const names: string[] = []
  for (const c of REGISTRY_CHIPS) if (active.has(c)) names.push(CHIP_LABELS[c].toLowerCase())
  return names.join(' + ')
}
