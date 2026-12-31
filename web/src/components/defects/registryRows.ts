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
 *   nonzero chip stays clickable under any filter (an OR set can
 *   still select zero rows when every named set is itself empty; the
 *   list then shows its honest empty state while the badges keep
 *   their whole-set counts).
 *
 * THE COMPOSITION LAW (OWNER ROUND 3, 2026-11-10, item 6 — the set
 *   ORs): a row matches a chip set iff ANY active chip ALONE selects
 *   it — ?status=open,queue shows BOTH sets (open defects ∪ every
 *   suggestion). The per-chip-alone law is exactly countForChip's
 *   predicate, so the badges, the disabled law and the filtered list
 *   read one truth:
 *
 *   - open   → defect rows whose state bucket is open (new|known)
 *   - closed → defect rows whose state bucket is closed
 *              (fixed|verified|invalid)
 *   - queue  → every suggestion row (any kind, any candidate state;
 *              the old candidate-state narrowing rode the retired
 *              AND-composition and is gone with it)
 *   - muted  → every mute row (driven or manual)
 *
 *   The chips are SINGLE-SELECT in the UI (clicking a chip sets its
 *   one status, useDefectsRoute.toggleChip); a multi-chip set is the
 *   URL/deep-link grammar, where every named chip renders pressed.
 *
 * Badge source (U3, one source kept): the SHELL feeds every badge from
 * the server envelopes' whole-set totals — fetched WITHOUT the search
 * — so a badge is honest past the fetch caps and never narrows.
 */
import type { Mute } from '@/api/types'
import { CLOSED_DEFECT_STATES } from '@/components/defects/overview/defectOverview'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'

import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { shortId } from '@/lib/entityId'
import { fromRsqlChains, isChip, isGroup, isListTerm, quoteValue, unquoteValue, walkTerms, type FilterToken } from '@/lib/rsql'

/** the four filter chips; the run view's grammar (Total = the empty set) */
export type RegistryChip = 'open' | 'closed' | 'queue' | 'dismissed' | 'muted'

/** canonical URL order for ?status= */
export const REGISTRY_CHIPS: readonly RegistryChip[] = ['open', 'closed', 'queue', 'dismissed', 'muted']

/** the lanes' words in the head's own grammar ("2 open · 1 suggested":
 *  the count line's and the group rows') */
export const CHIP_WORDS: Record<RegistryChip, string> = {
  open: 'open',
  closed: 'closed',
  queue: 'suggested',
  dismissed: 'dismissed',
  muted: 'muted',
}

export const CHIP_LABELS: Record<RegistryChip, string> = {
  open: 'Open',
  closed: 'Closed',
  /** X2 (DESIGN-DETAIL-V3 §7): "Suggested" names what the triager acts
   *  on, not the mechanism (matching the glyph's own title
   *  "Suggestion"); the URL key stays `queue` */
  queue: 'Suggested',
  /** fix-suggestion-lifecycle S3: the sticky dismiss's way back — the
   *  dismissed rows (their quiet counters live here, the reopen verb
   *  one click away in the detail) */
  dismissed: 'Dismissed',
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

/** THE ROW'S LANE (openspec unify-defects-runs-anatomy, D15): the one
 *  chip that alone selects the row — the registry's lanes are the chips
 *  (open and closed by the defect's state bucket; a live suggestion is
 *  the Suggested lane, a dismissed one the Dismissed lane; a mute is
 *  the Muted lane). The group rows' breakdown reads it ("2 open · 1
 *  suggested"), and it IS the OR unit below: one truth for the badges,
 *  the disabled law, the filtered list and the group meta */
export function rowLane(row: UnifiedRow): RegistryChip {
  if (row.kind === 'mute') return 'muted'
  if (row.kind === 'queue') return row.suggestion!.state === 'dismissed' ? 'dismissed' : 'queue'
  return defectBucket(row.defect!.state)
}

/** ONE chip ALONE (the OR unit, owner round 3 item 6 — the same
 *  predicate countForChip answers its whole-set count with): open and
 *  closed select their state-bucket DEFECT rows; queue and muted scope
 *  the list to their row KIND, unconditionally (the candidate-state
 *  narrowing of the retired AND-composition is gone: a URL list ORs,
 *  it never narrows a kind by a state) */
function matchesChipAlone(row: UnifiedRow, chip: RegistryChip): boolean {
  return rowLane(row) === chip
}

/** the honest match law (see the module doc): the set ORs — a row
 *  matches iff any active chip alone selects it; Total = the empty
 *  set matches everything */
export function matchesChips(row: UnifiedRow, active: ReadonlySet<RegistryChip>): boolean {
  if (active.size === 0) return true // Total: the empty set
  for (const c of active) if (matchesChipAlone(row, c)) return true
  return false
}

/** the quick filters (R6's row: Category ▾ · Override · Sort) — pure
 *  client-side passes over the LOADED rows, exactly the search's law
 *  (defects also narrow server-side via ?filter=; these ride the URL as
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
 *  grouping is the ROOT (flat leaves above/below the groups).
 *
 *  THE LEVELS (openspec unify-defects-runs-look, design 5, Q2): the
 *  grouping is up to THREE ordered levels of the registry's own
 *  dimensions (the `?group_by=` levels grammar, comma-joined, level 1
 *  the outer group), a TREE: a group holds its subgroups and the rows
 *  whose next level key is absent. */
export type RegistryDim = 'status' | 'category' | 'case'
/** the single-dimension keys plus the legacy 'none' (no levels) */
export type RegistryGroupBy = 'none' | RegistryDim

/** the registry's dimension vocabulary, in the control's order */
export const GROUP_DIMS: readonly { value: RegistryDim; label: string }[] = [
  { value: 'status', label: 'Status' },
  { value: 'category', label: 'Category' },
  { value: 'case', label: 'Test case' },
]
/** compat: the single-pick option list the retired hand popover read */
export const GROUP_BY_OPTIONS: readonly { value: RegistryGroupBy; label: string }[] = [
  { value: 'none', label: 'None' },
  ...GROUP_DIMS,
]
/** the registry's ceiling: three nested levels */
export const REGISTRY_MAX_LEVELS = 3

/** the grammar to its levels: known keys only, in order, a repeat keeps
 *  its first place, at most the ceiling; an unknown key (or 'none') drops,
 *  empty reads None (never an error state) */
export function parseRegistryLevels(raw: unknown): RegistryDim[] {
  if (typeof raw !== 'string') return []
  const known = new Set<string>(GROUP_DIMS.map((d) => d.value))
  const out: RegistryDim[] = []
  for (const k of raw.split(',').map((x) => x.trim())) {
    if (known.has(k) && !out.includes(k as RegistryDim)) out.push(k as RegistryDim)
  }
  return out.slice(0, REGISTRY_MAX_LEVELS)
}

export interface RegistryGroup {
  /** unique across the tree: a level-1 group's own key, a deeper group's
   *  path (`parent/own`) */
  key: string
  label: string
  /** the dimension this group's level groups by */
  dim: RegistryDim
  /** the plain-language state word when this level groups by status ('' else) */
  status?: string
  /** the nesting depth (0 = a level-1 group) */
  depth: number
  /** the subgroups (the next level) */
  groups: RegistryGroup[]
  /** the rows directly under this group: those whose next level key is
   *  absent (the R7 law), or every row at the last level */
  rows: UnifiedRow[]
}

export interface GroupedRegistry {
  groups: RegistryGroup[]
  /** rows with no level-1 key on the wire: root leaves (never "Unknown") */
  rootRows: UnifiedRow[]
}

/** every row under a group, subgroups first then its direct rows (the
 *  render order): the header's count and the j/k walk read it */
export function groupRowsDeep(g: RegistryGroup): UnifiedRow[] {
  return [...g.groups.flatMap(groupRowsDeep), ...g.rows]
}

/** status grouping: the wire states mapped to the plain-language group
 *  words (§3.2's vocabulary; empty groups are hidden by construction —
 *  only keys with rows are returned) */
function statusGroupOf(row: UnifiedRow): string {
  if (row.kind === 'queue') return row.suggestion!.state === 'dismissed' ? 'dismissed' : 'suggested'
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
  { key: 'dismissed', label: 'Dismissed' },
  { key: 'new', label: 'New' },
  { key: 'open', label: 'Open' },
  { key: 'verifying', label: 'Verifying' },
  { key: 'closed', label: 'Closed' },
  { key: 'muted', label: 'Muted' },
]

/** one row's group entry under one dimension: null = no key on the wire
 *  (the row stays under its nearest ancestor — the parity law, never
 *  "Unknown") */
function groupEntryOf(
  r: UnifiedRow,
  by: RegistryDim,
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
  // carry just a caseCount (never which) and stay under their ancestor
  const caseId = r.suggestion?.caseId ?? r.mute?.caseId
  if (!caseId) return null
  return { key: caseId, label: r.mute?.caseName || caseId }
}

/** the groups one level forms over a row set, recursing into the next
 *  level. Category and Test case sort their groups by label
 *  (deterministic); Status keeps the lifecycle order above, at EVERY
 *  level. Rows inside a group keep the incoming order (the sort menu
 *  already ordered them). Rows with no key at this level are returned
 *  apart: the caller attaches them to the nearest ancestor */
function groupLevel(
  rows: UnifiedRow[],
  levels: readonly RegistryDim[],
  depth: number,
  parentKey: string,
): { groups: RegistryGroup[]; unkeyed: UnifiedRow[] } {
  const by = levels[depth]!
  const buckets = new Map<string, { entry: { key: string; label: string; status?: string }; rows: UnifiedRow[] }>()
  const unkeyed: UnifiedRow[] = []
  for (const r of rows) {
    const entry = groupEntryOf(r, by)
    if (!entry) {
      unkeyed.push(r)
      continue
    }
    let b = buckets.get(entry.key)
    if (!b) {
      b = { entry, rows: [] }
      buckets.set(entry.key, b)
    }
    b.rows.push(r)
  }
  const groups: RegistryGroup[] = [...buckets.values()].map(({ entry, rows: inner }) => {
    const key = parentKey ? `${parentKey}/${entry.key}` : entry.key
    const g: RegistryGroup = { key, label: entry.label, dim: by, status: entry.status, depth, groups: [], rows: inner }
    if (depth + 1 < levels.length) {
      const next = groupLevel(inner, levels, depth + 1, key)
      g.groups = next.groups
      g.rows = next.unkeyed // the rows the next level has no key for sit under THIS group
    }
    return g
  })
  if (by === 'status') {
    const order = new Map(STATUS_GROUP_ORDER.map((g, i) => [g.key, i]))
    groups.sort((a, b) => order.get(a.status!)! - order.get(b.status!)!)
  } else {
    groups.sort((a, b) => a.label.localeCompare(b.label))
  }
  return { groups, unkeyed }
}

/** the tree a row set forms under the levels (the grammar's string, a
 *  parsed list, or the legacy single key; none = no groups) */
export function groupRegistryRows(rows: UnifiedRow[], by: RegistryGroupBy | string | readonly RegistryDim[]): GroupedRegistry {
  const levels = typeof by === 'string' ? parseRegistryLevels(by) : by.slice(0, REGISTRY_MAX_LEVELS)
  if (!levels.length) return { groups: [], rootRows: rows }
  const top = groupLevel(rows, levels, 0, '')
  return { groups: top.groups, rootRows: top.unkeyed }
}

/** every group of the tree, parents before children */
export function walkGroups(groups: readonly RegistryGroup[]): RegistryGroup[] {
  return groups.flatMap((g) => [g, ...walkGroups(g.groups)])
}

/** which groups start EXPANDED (R7): a Status group starts expanded for
 *  Suggested and Open alone (the triage-inbox groups), AT EVERY LEVEL;
 *  every other group starts expanded */
export function defaultExpandedKeys(
  _by: RegistryGroupBy | string | readonly RegistryDim[],
  groups: RegistryGroup[],
): Set<string> {
  const want = new Set(['suggested', 'open'])
  return new Set(
    walkGroups(groups)
      .filter((g) => g.dim !== 'status' || want.has(g.status!))
      .map((g) => g.key),
  )
}

/** the whole-set count of one chip (the badge law, owner round
 *  2026-11-10): the rows the chip ALONE would select over the given
 *  population — the active set never enters (counts do not move when
 *  another chip, the search, Category or Override activates; 0 = the
 *  chip's honest empty and its disable). Since owner round 3 this is
 *  literally the OR unit: matchesChips({a,b}) selects the union these
 *  counts measure */
export function countForChip(
  rows: UnifiedRow[],
  chip: RegistryChip,
): number {
  return rows.filter((r) => matchesChipAlone(r, chip)).length
}

/** the search's client-side pass (defects filter server-side via ?filter=;
 *  queue/mutes take no filter — the loaded pages filter here). The
 *  queue text includes the TRACE head: a messageless suggestion's
 *  title derives from it, so its searchable text must too */
export function rowSearchText(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.title
  if (row.kind === 'queue')
    return `${row.suggestion!.sampleMessage ?? ''} ${row.suggestion!.sampleTrace ?? ''} ${row.suggestion!.caseId}`
  return `${row.mute!.caseName ?? ''} ${row.mute!.caseId} ${row.mute!.reason}`
}

/** the registry's search field: the one bar's rawGrammar maps each bare
 *  word to a `title~=` term (the report's searchGrammar hook shape) */
export const TITLE_FIELD = 'title'

/** THE TITLE-ONLY READING of a structured filter (openspec
 *  add-ui-page-anatomy, task 2.B; the opus review of record, item 1):
 *  the filter's chains back when EVERY term is a `title~=` chip (a bare
 *  word's mapping through the bar's rawGrammar, or a typed `title~=`),
 *  and null when any term sits on another field, is raw, or sits in a
 *  group with either. The host reads the committed chips' FIELDS, never
 *  the raw text: the bar has already turned the words into chips before
 *  the host sees them, so the rule is the term's field, not the word's
 *  origin (the re-review 6, F1). An empty filter reads as the empty
 *  chain list. */
export function titleOnlyChains(filter: string): FilterToken[][] | null {
  const trimmed = filter.trim()
  if (!trimmed) return []
  const chains = fromRsqlChains(trimmed)
  let other = false
  walkTerms(chains, (t) => {
    if (isGroup(t)) return // the bracket is visited before its leaves: only a term decides
    if (!isChip(t) || t.key !== TITLE_FIELD || t.op !== '~=') other = true
  })
  return other ? null : chains
}

/** the client text pass over the title-only chains: each term's value is
 *  its own word (unquoted, case-insensitive), so `card form` keeps a
 *  suggestion whose message holds "form card" and never demands the
 *  phrase (the old pass matched the whole string as one). The chain
 *  grammar is the server's: `;` ANDs inside a chain, `,` ORs the
 *  chains, a bracket recurses. */
export function matchesTitleChains(text: string, chains: FilterToken[][]): boolean {
  const hay = text.toLowerCase()
  const term = (t: FilterToken): boolean => {
    if (isChip(t)) return hay.includes(unquoteValue(t.value).toLowerCase())
    if (isGroup(t)) return t.group.some((chain) => chain.every(term))
    return false // raw never reaches here: titleOnlyChains refused it
  }
  return chains.some((chain) => chain.every(term))
}

/** does the text parse STRUCTURALLY as RSQL (every term a chip, a group,
 *  or a list term the chip cannot hold)? An operator or a bracket inside
 *  an ordinary name (`foo(bar)`, `testFoo()`) is not a predicate and must
 *  reach the wire as a word; such a list term is explicit RSQL
 *  (fix-filter-and-tree-addresses, R3) and rides verbatim */
function parsesAsRsql(text: string): boolean {
  let raw = false
  walkTerms(fromRsqlChains(text), (t) => {
    if (!raw && !isChip(t) && !isGroup(t) && !isListTerm(t.raw)) raw = true
  })
  return !raw
}

/** THE ONE BAR'S GRAMMAR HOOK (TorFilter's rawGrammar; the report's
 *  searchGrammar shape, TestRunReportView.vue): maps the free-typed
 *  text onto RSQL BEFORE the commit, so the tokens land as real,
 *  individually removable chips. Each bare word is its own `title~=`
 *  term joined with the grammar's AND: `card form` reads
 *  `title~=card;title~=form` and narrows to the titles holding both
 *  words in any position, never the phrase (the web-ui-defects delta's
 *  scenario "Free words match titles"). Explicit RSQL rides through
 *  verbatim only when it parses structurally. The words keep the
 *  search's promise: on the server they narrow the defect feeds'
 *  titles (the SAME predicate ?q= applies); on the client the pass
 *  above keeps the suggestions (by message, trace, case) and the mutes
 *  (by case, reason) the words match. */
export function defectsSearchGrammar(text: string): string {
  const trimmed = text.trim()
  if (!trimmed) return ''
  if (/(==|!=|=gt=|=ge=|=lt=|=le=|=in=|=out=|~=|[()])/.test(trimmed) && parsesAsRsql(trimmed)) return trimmed
  return trimmed
    .split(/\s+/)
    .filter(Boolean)
    .map((word) => `${TITLE_FIELD}~=${quoteValue(word)}`)
    .join(';')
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

/** THE SUGGESTION TITLE (fix-defect-list-ux, the owner's ask 4, the
 *  merge-stray): the occurrence's MESSAGE HEAD, never a bare id hash.
 *  A post-merge suggestion minted from an empty-message failure used
 *  to title itself `6922e4af09851e6435cf5b12` — the raw suggestion id
 *  cut to 24 hex chars (registryRows' old front-cut fallback, retired
 *  by the ULID display law).
 *  The head is the first NON-EMPTY line (a leading blank line is not
 *  a title), the TRACE's head stands in when the message carries
 *  nothing, and the honest floor names the shape in the demo's own
 *  vocabulary: "Failed result with no message" reads as what it is,
 *  a hash never does. Review fix round 2 (P3): the floor is
 *  sentence-cased and carries the CASE badge form — two empty-message
 *  strays in one list would otherwise collide on the same title with
 *  nothing to tell them apart */
export function suggestionTitle(s: {
  /** the row's editable title (fix-suggestion-lifecycle S4): when a
   *  human titled the row it wins over the derived message head */
  title?: string
  sampleMessage?: string
  sampleTrace?: string
  sampleStatus?: string
  caseId?: string
}): string {
  if (s.title) return s.title
  const head = (t?: string) => {
    for (const line of (t ?? '').split('\n')) {
      const v = line.trim()
      if (v) return v.slice(0, 200)
    }
    return ''
  }
  const status = (s.sampleStatus ?? 'failed').toLowerCase()
  const label = `${status.charAt(0).toUpperCase()}${status.slice(1)} result with no message`
  return head(s.sampleMessage) || head(s.sampleTrace) || (s.caseId ? `${label} · ${shortId('case', s.caseId)}` : label)
}

/** the row's line-1 name (defect title / suggestion title / case
 * badge + name); the suggestion branch is suggestionTitle (never a
 * hash), the mute branch is the ULID display law's case form */
export function rowTitle(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.title
  if (row.kind === 'queue') return suggestionTitle(row.suggestion!)
  return row.mute!.caseName || shortId('case', row.mute!.caseId)
}

/** the status the glyph renders: the defect's state, or the row kind.
 *  A DISMISSED suggestion passes `dismissed` (fix-defect-icon-system
 *  §2a.3): the broken ring reads on the row, never the live queue's
 *  dashed ring — a dismissed candidate no longer looks like a live one */
export function rowStatus(row: UnifiedRow): string {
  if (row.kind === 'defect') return row.defect!.state
  if (row.kind === 'queue') return row.suggestion!.state === 'dismissed' ? 'dismissed' : 'queue'
  return 'muted'
}

/** A SELECTION HOLDS WHAT CAN BE ACTED ON (openspec
 *  simplify-defects-list, R3): defects and open suggestions. A mute's
 *  only action is its own Demute and a dismissed suggestion's is Reopen
 *  in its detail: no bulk verb takes either. Every way of selecting and
 *  the pruning of a selection read this one rule */
export function rowSelectable(row: UnifiedRow): boolean {
  if (row.kind === 'mute') return false
  return !(row.kind === 'queue' && row.suggestion?.state === 'dismissed')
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
