/**
 * caseIdentity (fix-defect-list-ux, the owner's ask 5): the ULID
 * display law's CASE form.
 *
 * WHAT A CASE ID IS: test-case ids are c-hash24 strings (`c` + 24 hex,
 * internal/ingest/helpers.go caseIDFor — a deterministic sha, NOT a
 * ULID; there is no registered `case_` prefix yet). The law's shape
 * still applies verbatim (AGENTS.md 9): an entity prefix + the LAST 7
 * characters, uppercased — a hash's leading characters carry no more
 * order than its tail, so the law's collision-safety reasoning holds
 * symmetric and the surface grammar stays one family with RUN- and
 * DFC- badges. `ce00372f83b629e2cdb29bc54` reads `CASE-B29BC54`.
 *
 * The full id rides the element's title/aria (the badge's twin law);
 * a short id (or a non-id string) returns as-is, never a fake badge.
 */
export function shortCaseId(id: string | undefined | null): string {
  if (!id) return ''
  return id.length < 7 ? id : `CASE-${id.slice(-7).toUpperCase()}`
}
