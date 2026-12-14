/**
 * groupLevelKind (add-no-value-groups L9, D4): what a grouping level IS,
 * for the no value group's click-through. The server resolves a group key
 * as a builtin COLUMN, a registry LABEL kind (`label.<kind>`) or a run
 * PROPERTY. A label kind is filter-addressable on testruns too
 * (fix-label-leaf-expansion: `label.<kind>==v`, and the empty literal for its
 * no value group), `=isnull=` on it refuses 400, and a label head still
 * carries no link (the deferred label no-value link): only a property level
 * spends the OR below.
 */
export type GroupLevelKind = 'column' | 'label' | 'property'

import { quoteKey } from './rsql'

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
  const k = quoteKey(key)
  return `(${k}=='',${k}=isnull=true)`
}
