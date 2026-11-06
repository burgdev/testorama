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
  { value: 'muted', label: 'case is muted', values: ['true', 'false'] },
  { value: 'name', label: 'case name (substring-free match)' },
  { value: 'owner', label: 'case owner (user id)' },
  { value: 'reviewer', label: 'case reviewer (user id)' },
  { value: 'runs', label: 'runs seen' },
  { value: 'stable_key', label: 'stable key' },
  { value: 'watcher', label: 'case watcher (user id)' },
]
