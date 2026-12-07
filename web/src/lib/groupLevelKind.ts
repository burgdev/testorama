/**
 * groupLevelKind (add-no-value-groups L9, D4): what a grouping level IS,
 * for the no value group's click-through. The server resolves a group key
 * as a builtin COLUMN, a registry LABEL kind (`label.<kind>`) or a run
 * PROPERTY. Only a property level is filter-addressable on testruns: a
 * label kind is not (`label.<kind>=isnull=true` would match every run), so
 * a label head carries no link and its leaf fetch stays today's (the
 * deferred label leaf gap, never side-fixed here).
 */
export type GroupLevelKind = 'column' | 'label' | 'property'

/** the builtin columns the server groups without a CTE (compile.go's
 *  testRunFields: every kind but the two property kinds) */
const COLUMN_KEYS = new Set([
  'group', 'external_ref', 'lifecycle', 'verdict', 'start', 'finished', 'created', 'passed', 'failed',
  'broken', 'skipped', 'unknown', 'total', 'flaky', 'known_fails', 'new_fails', 'success_ratio', 'id',
])

export function groupLevelKind(key: string): GroupLevelKind {
  if (COLUMN_KEYS.has(key)) return 'column'
  if (/^label\.[^.]+$/.test(key)) return 'label'
  return 'property'
}

/** the no value group's membership on a PROPERTY level: the empty compare
 *  OR the key-absent compare (a missing and a stored empty value are ONE
 *  group), parenthesized so it composes under the `;` AND */
export function noValuePredicate(key: string): string {
  return `(${key}=='',${key}=isnull=true)`
}
