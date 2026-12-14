/**
 * The filter context table (fix-filter-unification design §5): ONE
 * module owns which field groups every filterable surface offers.
 * Components never infer context from route names (the old onCases
 * hack) — the HOST declares the context and this table answers.
 *
 * Laws baked in:
 *  - Settings-defined fields only (owner ruling): Env / Build /
 *    Executor / Label fields come from the project REGISTRIES
 *    (property_keys, label_kinds), never from free-form enumeration.
 *    A key seen at ingest but unregistered is not offered; typed raw
 *    it still renders (the server is the parser of record) with the
 *    unknown-key mark.
 *  - Real prefixes only (design §0.3): a group is a picker grouping;
 *    the token always shows the true RSQL key. A dotted prefix that
 *    exists in the key (label., build., executor., milestone.,
 *    testrun.) is DIMMED in the picker row, never invented.
 *  - Labels are not a testrun-list dimension (design §0.4): until the
 *    server grows an "any result with label" predicate, the testruns
 *    and dashboard contexts hide the Label group instead of offering a
 *    silent-empty trap.
 */
import { api } from '@/api/client'
import type { LabelKind, PropertyKeyItem, PropertyValueType, SavedFilter } from '@/api/types'
import { CASE_FIELDS } from '@/lib/caseFields'

// ─── the field model ─────────────────────────────────────────────────────

export type FieldKind = 'text' | 'number' | 'date' | 'enum' | 'bool'

export interface PickerField {
  /** the TRUE RSQL key (never a virtual prefix) */
  key: string
  /** display name (registry displayName / humanized built-in) */
  name: string
  kind: FieldKind
  /** label-kind drafts carry the draft tag (registry rows only) */
  draft?: boolean
  /** a real dotted prefix inside key, dimmed in the picker row */
  prefix?: string
  /** closed vocabulary (case fields): the value step answers locally */
  values?: string[]
}

export type GroupKey =
  | 'saved' | 'status' | 'run' | 'milestone' | 'build' | 'executor'
  | 'env' | 'label' | 'result' | 'text' | 'case' | 'people'
  | 'title' | 'defect-status' | 'defect-category' | 'testcase' | 'testrun'

export interface PickerGroup {
  key: GroupKey
  label: string
  fields: PickerField[]
}

export type FilterContext =
  | 'testruns' | 'dashboard' | 'dashboard-results' | 'cases'
  | 'case-history' | 'run-results' | 'run-history' | 'compare' | 'defects'

/** the context table (design §5.2) — the 12 groups x the surfaces.
 * The defects context (fix-defects-surfaces) speaks the DEFECT
 * grammar (the /defects list's RSQL registry): status, category,
 * test case, test run — the registry's status pills stay the quick
 * shape, the builder carries the full dimensions. add-ui-page-anatomy
 * task 2.B adds `title`, the one bar's own words: each bare word
 * commits as a `title~=` chip through the lane's rawGrammar hook, and
 * offered here that chip reads as a known field, never as a key "not
 * defined in project settings". */
const CONTEXT_GROUPS: Record<FilterContext, GroupKey[]> = {
  testruns: ['saved', 'status', 'run', 'milestone', 'build', 'executor', 'env'],
  dashboard: ['saved', 'status', 'run', 'milestone', 'build', 'executor', 'env'],
  'dashboard-results': ['saved', 'milestone', 'build', 'executor', 'env', 'label', 'result', 'text'],
  cases: ['saved', 'milestone', 'case', 'people'],
  'case-history': ['saved', 'milestone', 'build', 'executor', 'env', 'result', 'text'],
  'run-results': ['saved', 'label', 'result', 'text'],
  'run-history': ['milestone', 'build', 'executor', 'env', 'result'],
  compare: ['label', 'result'],
  defects: ['saved', 'title', 'defect-status', 'defect-category', 'testcase', 'testrun'],
}

/** the context noun for copy ("Filter test runs") — fragments, no em dashes */
const CONTEXT_NOUN: Record<FilterContext, string> = {
  testruns: 'test runs',
  dashboard: 'test runs',
  'dashboard-results': 'results',
  cases: 'test cases',
  'case-history': 'this case',
  'run-results': 'results',
  'run-history': 'history',
  compare: 'the pair',
  defects: 'defects',
}

export function contextNoun(context: FilterContext): string {
  return CONTEXT_NOUN[context] ?? 'the list'
}

/** true when the context's queries run against the testrun grammar
 *  (the /query/suggest API answers values for these keys) */
export function isTestrunGrammar(context: FilterContext): boolean {
  return context === 'testruns' || context === 'dashboard' || context === 'run-history'
}

/** static vocabulary for one built-in enum key (verdict, lifecycle,
 *  milestone.status, result status): the value step's local source.
 *  The suggest endpoint answers DATA-DRIVEN vocabularies (labels,
 *  properties); built-in enums are schema knowledge. */
export function builtinEnumValues(key: string): { value: string }[] | null {
  for (const defs of Object.values(BUILTINS)) {
    for (const d of defs ?? []) {
      if (d.key === key) return d.values ?? null
    }
  }
  return null
}

// ─── built-in fields (the schema — always offered) ────────────────────────

interface BuiltinDef {
  key: string
  name: string
  kind: FieldKind
  /** static enum vocabulary (built-in enums carry their values; the
   *  value step renders them as the checkbox list) */
  values?: { value: string }[]
}

const BUILTINS: Partial<Record<GroupKey, BuiltinDef[]>> = {
  status: [
    { key: 'verdict', name: 'verdict', kind: 'enum', values: [{ value: 'failed' }, { value: 'passed' }, { value: 'broken' }, { value: 'skipped' }, { value: 'unknown' }] },
    { key: 'flaky', name: 'flaky count', kind: 'number' },
    { key: 'known_fails', name: 'known fails', kind: 'number' },
    { key: 'new_fails', name: 'new fails', kind: 'number' },
    { key: 'passed', name: 'passed', kind: 'number' },
    { key: 'failed', name: 'failed', kind: 'number' },
    { key: 'broken', name: 'broken', kind: 'number' },
    { key: 'skipped', name: 'skipped', kind: 'number' },
    { key: 'unknown', name: 'unknown', kind: 'number' },
    { key: 'total', name: 'total results', kind: 'number' },
    { key: 'success_ratio', name: 'success ratio', kind: 'number' },
  ],
  run: [
    { key: 'lifecycle', name: 'lifecycle', kind: 'enum', values: [{ value: 'live' }, { value: 'finished' }, { value: 'closed' }] },
    { key: 'created', name: 'created', kind: 'date' },
    { key: 'start', name: 'start', kind: 'date' },
    { key: 'finished', name: 'finished', kind: 'date' },
    { key: 'title', name: 'run title', kind: 'text' },
    { key: 'group', name: 'run group', kind: 'text' },
    { key: 'external_ref', name: 'external ref', kind: 'text' },
    { key: 'id', name: 'run id', kind: 'text' },
  ],
  milestone: [
    { key: 'milestone', name: 'milestone (name or alias)', kind: 'text' },
    { key: 'milestone.status', name: 'milestone status', kind: 'enum', values: [{ value: 'open' }, { value: 'released' }, { value: 'archived' }] },
    { key: 'milestone.isnull', name: 'has no milestone', kind: 'bool' },
  ],
  result: [
    { key: 'status', name: 'result status', kind: 'enum', values: [{ value: 'failed' }, { value: 'passed' }, { value: 'broken' }, { value: 'skipped' }, { value: 'unknown' }] },
    { key: 'name', name: 'test name', kind: 'text' },
    { key: 'full_name', name: 'full name', kind: 'text' },
    { key: 'duration', name: 'duration', kind: 'number' },
    { key: 'start', name: 'start', kind: 'date' },
    { key: 'stop', name: 'stop', kind: 'date' },
    { key: 'retry', name: 'retry', kind: 'bool' },
    { key: 'flaky', name: 'flaky', kind: 'bool' },
    { key: 'flaky_hint', name: 'flaky hint', kind: 'bool' },
    { key: 'latest', name: 'latest attempt', kind: 'bool' },
  ],
  text: [
    { key: 'message', name: 'failure message (full text)', kind: 'text' },
    { key: 'trace', name: 'stack trace (full text)', kind: 'text' },
  ],
  // The DEFECT grammar (fix-defects-surfaces): the /defects list's own
  // RSQL registry — the five defect states and the four categories are
  // the schema's closed vocabularies (the server 400s on anything
  // else); testcase/testrun are free refs (ids a triager pastes or a
  // link prefills, never a suggestion list); title is the words' own
  // field (add-ui-page-anatomy task 2.B: `title~=word`, the search's
  // ?q= predicate as a term, ~= only on the server).
  title: [
    { key: 'title', name: 'title', kind: 'text' },
  ],
  'defect-status': [
    { key: 'status', name: 'defect status', kind: 'enum', values: [{ value: 'new' }, { value: 'known' }, { value: 'fixed' }, { value: 'verified' }, { value: 'invalid' }] },
  ],
  'defect-category': [
    { key: 'category', name: 'category', kind: 'enum', values: [{ value: 'product' }, { value: 'test' }, { value: 'env' }, { value: 'known' }] },
  ],
  testcase: [
    { key: 'testcase', name: 'test case (id or stable key)', kind: 'text' },
  ],
  testrun: [
    { key: 'testrun', name: 'test run (id)', kind: 'text' },
  ],
}

/** case + people fields share CASE_FIELDS (pinned to the server
 *  registry by the golden contract); closed vocabularies ride along */
function caseFieldsOf(keys: string[]): PickerField[] {
  const set = new Set(keys)
  return CASE_FIELDS
    .filter((f) => set.has(f.value))
    .map((f) => ({
      key: f.value,
      name: f.label,
      kind: f.values ? 'enum' : fieldKindOf(f.value),
      ...(f.values ? { values: f.values } : {}),
    }))
}

function fieldKindOf(key: string): FieldKind {
  if (/^(runs|duration)$/.test(key)) return 'number'
  if (/^(first_seen|last_seen|created|start|stop)$/.test(key)) return 'date'
  if (/^(muted|flaky)$/.test(key)) return 'bool'
  return 'text'
}

// ─── the registries (settings-defined fields only) ────────────────────────

export interface FieldRegistries {
  labelKinds: LabelKind[]
  propertyKeys: PropertyKeyItem[]
}

let registryCache: { project: string; data: FieldRegistries } | null = null
let registryInflight: Promise<FieldRegistries> | null = null

/** load the two settings registries once per project (label kinds:
 *  non-hidden rows; property keys: the typed-dimension registry MINUS
 *  hidden rows — picker visibility only, fix-dashboards-grouping: the
 *  data stays, queries on hidden keys still answer). */
export async function loadFieldRegistries(project: string): Promise<FieldRegistries> {
  if (registryCache && registryCache.project === project) return registryCache.data
  if (registryInflight) return registryInflight
  registryInflight = (async () => {
    const [labels, props] = await Promise.all([
      api<{ data: LabelKind[] }>(`/api/v1/projects/${encodeURIComponent(project)}/settings/label-kinds`)
        .then((r) => (Array.isArray(r.data) ? r.data : []))
        .catch(() => []),
      api<{ data: PropertyKeyItem[] }>(`/api/v1/projects/${encodeURIComponent(project)}/property-keys`)
        .then((r) => (Array.isArray(r.data) ? r.data : []))
        .catch(() => []),
    ])
    const data: FieldRegistries = {
      labelKinds: labels.filter((k) => !k.hidden),
      propertyKeys: props.filter((k) => !k.hidden),
    }
    registryCache = { project, data }
    return data
  })()
  try {
    return await registryInflight
  } finally {
    registryInflight = null
  }
}

/** test hook: drop the cached registries */
export function clearFieldRegistries(): void {
  registryCache = null
}

const TYPE_TO_KIND: Record<string, FieldKind> = {
  text: 'text', '': 'text',
  int: 'number', float: 'number', semver: 'number',
  date: 'date', enum: 'enum', commit: 'text',
}

function registryKind(type?: string): FieldKind {
  return TYPE_TO_KIND[type ?? ''] ?? 'text'
}

/** one registry property key as a picker field, classified by its real
 *  prefix (build.* → Build, executor.* → Executor, bare → Env) */
function propField(row: PropertyKeyItem): PickerField {
  const key = row.key
  const prefix = key.includes('.') ? key.slice(0, key.indexOf('.') + 1) : undefined
  const name = prefix ? key.slice(prefix.length) : key
  return {
    key,
    name,
    kind: registryKind(row.type),
    ...(row.status === 'inferred' || row.enumSuggested ? {} : {}),
    ...(prefix ? { prefix } : {}),
  }
}

// ─── the group builder ────────────────────────────────────────────────────

const GROUP_LABELS: Record<GroupKey, string> = {
  saved: 'Saved',
  status: 'Status',
  run: 'Run',
  milestone: 'Milestone',
  build: 'Build',
  executor: 'Executor',
  env: 'Env',
  label: 'Label',
  result: 'Result',
  text: 'Text',
  case: 'Case',
  people: 'People',
  title: 'Title',
  'defect-status': 'Status',
  'defect-category': 'Category',
  testcase: 'Test case',
  testrun: 'Test run',
}

export const GROUP_ORDER: GroupKey[] = [
  'saved', 'status', 'run', 'milestone', 'build', 'executor',
  'env', 'label', 'result', 'text', 'case', 'people',
  'title', 'defect-status', 'defect-category', 'testcase', 'testrun',
]

/** In result contexts (case-history, run-history, dashboard-results)
 *  testrun fields carry their REAL testrun. prefix (design §5.1). */
function withResultPrefix(groups: PickerGroup[], context: FilterContext): PickerGroup[] {
  if (context !== 'case-history' && context !== 'run-history' && context !== 'dashboard-results') return groups
  const prefixed = new Set<GroupKey>(['status', 'run', 'milestone', 'build', 'executor', 'env'])
  return groups.map((g) =>
    prefixed.has(g.key)
      ? {
          ...g,
          fields: g.fields.map((f) =>
            f.key.startsWith('testrun.') || f.key === 'milestone'
              ? f
              : { ...f, key: `testrun.${f.key}`, prefix: 'testrun.', name: f.name },
          ),
        }
      : g,
  )
}

/** The picker groups for a context: built-ins in table order, the
 *  registries driving Build / Executor / Env / Label, case fields for
 *  the case surfaces. `saved` renders from the caller's saved-filter
 *  list (this builder leaves it to the picker). */
export function pickerGroups(
  context: FilterContext,
  registries: FieldRegistries,
): PickerGroup[] {
  const enabled = CONTEXT_GROUPS[context] ?? []
  const out: PickerGroup[] = []
  for (const gk of GROUP_ORDER) {
    if (!enabled.includes(gk) || gk === 'saved') continue
    let fields: PickerField[]
    if (gk === 'label') {
      fields = registries.labelKinds.filter((k) => !k.hidden).map((k) => ({
        key: `label.${k.kind}`,
        name: k.displayName || k.kind,
        kind: registryKind(k.type),
        ...(k.status === 'draft' ? { draft: true } : {}),
        prefix: 'label.',
      }))
    } else if (gk === 'build' || gk === 'executor' || gk === 'env') {
      const want = gk === 'env' ? (k: string) => !k.includes('.') : (k: string) => k.startsWith(`${gk}.`)
      // hidden keys never reach a picker row (fix-dashboards-grouping:
      // picker visibility only — defense in depth on top of the
      // loadFieldRegistries filter; the data stays queryable)
      fields = registries.propertyKeys.filter((r) => !r.hidden && want(r.key)).map(propField)
    } else if (gk === 'case') {
      fields = caseFieldsOf(['current_status', 'muted', 'flaky', 'runs', 'first_seen', 'last_seen', 'id', 'stable_key', 'key_kind', 'name', 'full_name'])
    } else if (gk === 'people') {
      fields = caseFieldsOf(['owner', 'reviewer', 'watcher', 'member', 'comment'])
    } else {
      fields = (BUILTINS[gk] ?? []).map((f) => ({
        key: f.key,
        name: f.name,
        kind: f.kind,
        // builtin enums self-describe ON THE FIELD (caseFieldsOf's
        // law): the value step answers from the context's own field
        // first — one context's `status` is never another context's
        // (the defect states are not the result statuses)
        ...(f.key.includes('.') && !f.key.startsWith('milestone') ? { prefix: f.key.slice(0, f.key.indexOf('.') + 1) } : {}),
        ...(f.values ? { values: f.values.map((v) => v.value) } : {}),
      }))
    }
    if (fields.length) out.push({ key: gk, label: GROUP_LABELS[gk], fields })
  }
  return withResultPrefix(out, context)
}

/** every field key a context offers (unknown-key detection) */
export function offeredKeys(groups: PickerGroup[]): Set<string> {
  const keys = new Set<string>()
  for (const g of groups) for (const f of g.fields) keys.add(f.key)
  return keys
}

/** display lookup for a key (field chips show the true key; the
 *  condition editor shows the display name) */
export function fieldOf(groups: PickerGroup[], key: string): PickerField | undefined {
  for (const g of groups) {
    const f = g.fields.find((x) => x.key === key)
    if (f) return f
  }
  return undefined
}

/** group label for a key (the picker's nav answers where a key lives) */
export function groupOfKey(groups: PickerGroup[], key: string): PickerGroup | undefined {
  return groups.find((g) => g.fields.some((f) => f.key === key))
}

// ─── key-set extraction (the quick-chip connector rule, design §4.3) ──────

import { fromRsqlChains, isChip, isGroup, tokenToRsql } from '@/lib/rsql'

/** the set of field keys a filter expression references (raw parens
 *  and bracket groups recursed; raw text contributes nothing) */
export function filterKeySet(filter: string): Set<string> {
  const keys = new Set<string>()
  const walk = (expr: string) => {
    for (const chain of fromRsqlChains(expr)) {
      for (const t of chain) {
        if (isChip(t)) keys.add(t.key)
        else if (isGroup(t)) walk(tokenToRsql(t))
        else if (t.raw.startsWith('(') && t.raw.endsWith(')')) walk(t.raw.slice(1, -1))
      }
    }
  }
  walk(filter)
  return keys
}

/** the connector rule: two expressions referencing EXACTLY the same
 *  key set join with or, everything else with and */
export function joinConnector(currentFilter: string, addedFilter: string): 'and' | 'or' {
  const a = filterKeySet(currentFilter)
  const b = filterKeySet(addedFilter)
  if (!a.size || !b.size) return 'and'
  if (a.size !== b.size) return 'and'
  for (const k of a) if (!b.has(k)) return 'and'
  return 'or'
}

/** normalize an RSQL expression for saved-filter matching (the named
 *  token collapses on normalized equality, not string identity) */
export function normalizeRsql(filter: string): string {
  const inner = (filter ?? '').trim()
  if (!inner) return ''
  if (inner.startsWith('(') && inner.endsWith(')')) return normalizeRsql(inner.slice(1, -1))
  return fromRsqlChains(inner)
    .map((chain) => chain.map((t) => (isChip(t) ? `${t.key}${t.op}${t.value}` : tokenToRsql(t))).join(';'))
    .join(',')
}

/** does `current` already carry `expr` as one of its top-level terms?
 *  (fix-filter-round-2, task 5 — the combine law's dedupe + the URL
 *  resolver's guard). TRUE when expr covers the whole query, one whole
 *  OR-chain, one bracket group (raw or structured), or one
 *  single-predicate term of a chain (a bare chip). Normalized equality,
 *  never string identity — quoting/order drift must not duplicate a
 *  template. */
export function filterContains(current: string, expr: string): boolean {
  const target = normalizeRsql(expr)
  if (!expr.trim() || !target) return false
  if (normalizeRsql(current) === target) return true
  for (const chain of fromRsqlChains(current)) {
    if (normalizeRsql(chain.map((t) => (isChip(t) ? `${t.key}${t.op}${t.value}` : tokenToRsql(t))).join(';')) === target) return true
    for (const t of chain) {
      if (isChip(t) && normalizeRsql(`${t.key}${t.op}${t.value}`) === target) return true
      if (
        (isGroup(t) || (!isChip(t) && t.raw.startsWith('(') && t.raw.endsWith(')'))) &&
        normalizeRsql(tokenToRsql(t)) === target
      ) return true
    }
  }
  return false
}

// ─── saved-filter helpers ────────────────────────────────────────────────

export type FilterScope = 'personal' | 'group' | 'project'

/** the scope glyph name (TorIcon): marks are glyphs, never hue */
export function scopeIcon(scope?: string): string {
  if (scope === 'personal') return 'user'
  if (scope === 'group') return 'users'
  return '' // project = no glyph (the shared default reads plain)
}

export function scopeWords(scope?: string): string {
  if (scope === 'personal') return 'personal filter'
  if (scope === 'group') return 'group filter'
  return 'project filter'
}

/** quick-chip candidates (design §4.2): the project quick list first,
 *  then the viewer's favorites, de-duplicated by id */
export function quickChipFilters(
  all: SavedFilter[],
  projectQuickIds: string[],
): SavedFilter[] {
  const byId = new Map(all.map((f) => [f.id, f]))
  const out: SavedFilter[] = []
  const seen = new Set<string>()
  for (const id of projectQuickIds) {
    const f = byId.get(id)
    if (f && !seen.has(f.id)) {
      seen.add(f.id)
      out.push(f)
    }
  }
  for (const f of all) {
    if (f.favorite && !seen.has(f.id)) {
      seen.add(f.id)
      out.push(f)
    }
  }
  return out
}

/** the project setting key for a context's quick list (≤ 6 ids,
 *  maintainers only — the dashboard_tabs KV pattern) */
export function quickFiltersSettingKey(context: FilterContext): string {
  return `quick_filters.${context}`
}

export type { PropertyValueType }
