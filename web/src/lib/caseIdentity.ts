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

/** The REVISION form (openspec add-case-descriptions-versions): ids
 *  are `crev_` + ULID. The law applies verbatim: entity prefix + the
 *  LAST 7 characters of the ULID (the first 10 ULID chars are a
 *  timestamp and collide within ~17 minutes — front-cuts are
 *  forbidden). `crev_01JDM8P5V2KQ4RW67ABCD` reads `CREV-CD67ABCD`…
 *  no — last SEVEN: `CREV-7ABCD` is five; the helper takes exactly the
 *  tail: `CREV-` + the id's final 7 chars, uppercased. The full id
 *  rides the element's title/aria (the badge's twin law); a short or
 *  non-id string returns as-is, never a fake badge. */
export function shortCaseRevisionId(id: string | undefined | null): string {
  if (!id) return ''
  const body = id.startsWith('crev_') ? id.slice(5) : id
  return body.length < 7 ? id : `CREV-${body.slice(-7).toUpperCase()}`
}
