/**
 * The static case-field set for the filter builder (cases context).
 *
 * The suggest API is testrun-driven — offering `verdict` on Test cases
 * filters nothing, the endpoint 400s on unknown fields. The builder knows
 * its route and offers the real filterable set (internal/query/fields.go
 * caseFields), with static value lists where the vocab is closed.
 *
 * PINNED to the server registry by a golden contract:
 * web/tests/fixtures/case-fields.json is exported from the Go side
 * (internal/query case_fields_golden_test.go) and checked against
 * CASE_FIELDS by web/tests/filterbuilder.spec.ts. Change either side →
 * regenerate the golden and update both in one commit.
 */
export interface CaseFieldDef {
  value: string
  label: string
  /** closed vocabulary: the condition popover answers locally (no
 *  suggest round-trip); undefined = free-form input */
  values?: string[]
}

export const CASE_FIELDS: CaseFieldDef[] = [
  { value: 'comment', label: 'comment body mentions (substring)' },
  { value: 'current_status', label: 'latest result status', values: ['passed', 'failed', 'broken', 'skipped', 'unknown'] },
  { value: 'first_seen', label: 'first appearance' },
  { value: 'flaky', label: 'retries ever disagreed', values: ['true', 'false'] },
  { value: 'full_name', label: 'full case name' },
  { value: 'id', label: 'case id' },
  { value: 'key_kind', label: 'stable-key kind', values: ['testcase-id', 'history-id', 'full-name-hash'] },
  { value: 'last_seen', label: 'last appearance' },
  { value: 'member', label: 'case carries a member (user id)' },
  { value: 'milestone', label: 'milestone (name | alias) of any run carrying this case' },
  { value: 'muted', label: 'case is muted', values: ['true', 'false'] },
  { value: 'name', label: 'case name (substring-free match)' },
  { value: 'owner', label: 'case owner (user id)' },
  { value: 'reviewer', label: 'case reviewer (user id)' },
  { value: 'runs', label: 'runs seen' },
  { value: 'stable_key', label: 'stable key' },
  { value: 'watcher', label: 'case watcher (user id)' },
]

// --- comparator gating (add-query-builder-v2) ---------------------------------
//
// Spec 4: scalar-only comparators (>, <, ranges) are disabled for
// non-numeric kinds. Classification mirrors the server registry kinds
// (internal/query/fields.go: kNumber/kDateMs are scalar; kVocab/kBool and
// label values are categorical; kProp discovers numeric-ness per literal,
// so UNKNOWN keys stay scalar-eligible). `flaky` is context-dependent:
// a count on testruns, a boolean on cases.

export type FieldContext = 'testruns' | 'cases'

/** testrun fields whose values order numerically or by date */
const SCALAR_TESTRUN = new Set([
  'build_order', 'created', 'start', 'finished',
  'passed', 'failed', 'broken', 'skipped', 'unknown', 'total',
  'flaky', 'known_fails', 'new_fails', 'success_ratio',
])

/** case fields whose values order numerically or by date */
const SCALAR_CASE = new Set(['runs', 'first_seen', 'last_seen'])

/** categorical kinds: equality and list comparisons only */
const CATEGORICAL = new Set([
  'verdict', 'lifecycle', 'current_status', 'key_kind', 'flaky', 'muted',
])

/** known free-text kinds where a range never reads as one */
const PLAIN_TEXT = new Set([
  'id', 'external_ref', 'build_name', 'group', 'title',
  'name', 'full_name', 'stable_key', 'comment',
  'owner', 'reviewer', 'watcher', 'member',
])

/** May this kind take scalar comparators (=gt= =ge= =lt= =le=)? */
export function scalarComparable(key: string, context: FieldContext): boolean {
  if (key.startsWith('label.')) return false // label values are categorical strings
  if (context === 'cases') return SCALAR_CASE.has(key)
  if (SCALAR_TESTRUN.has(key)) return true
  return !(CATEGORICAL.has(key) || PLAIN_TEXT.has(key))
}
