/**
 * Defect identity display (fix-defect-surfaces-2): the display short
 * form for defect ids, the same ULID display law the runs follow
 * (AGENTS.md rule 9, from add-run-identity-labels): ids are ULIDs
 * (`dfc_` + 26 chars) whose first 10 body chars are a TIMESTAMP —
 * defects minted in the same moment share that prefix, so a prefix cut
 * (`dfc_01M7TM…`) is ambiguous exactly when triage confirms in a
 * batch. The random entropy is the SUFFIX; the short form keeps it.
 *
 * Format law (owner decision 2026-11-19, verbatim: "yes, use
 * collision-safe DFC- + last-7 like the runs"): `DFC-` + the last 7
 * chars of the ULID body, uppercase —
 * `dfc_01M7TM3S6ABC2DEF4GHI5JKLM` reads `DFC-HI5JKLM`. Non-defect ids
 * and malformed (short) bodies pass through unchanged; the full id
 * always rides the element's title attribute. Display-only: there is
 * no lookup by short id (ids stay full ULIDs everywhere server-side).
 */

/** the display short form of a defect id (caller puts the full id in title) */
export function shortDefectId(id: string | undefined | null): string {
  if (!id) return ''
  const m = /^dfc_(.+)$/i.exec(id)
  if (!m || !m[1]) return id
  const body = m[1]
  return body.length < 7 ? id : `DFC-${body.slice(-7).toUpperCase()}`
}

/**
 * The suggestion twin (fix-suggestion-lifecycle, the same ULID display
 * law): triage queue rows mint `sug_` + 26 chars and read `SUG-` + the
 * last 7 (entropy suffix — the collision-safe cut, never the shared
 * timestamp prefix). Non-suggestion ids pass through unchanged; the
 * full id rides the element's title attribute.
 */
export function shortSuggestionId(id: string | undefined | null): string {
  if (!id) return ''
  const m = /^sug_(.+)$/i.exec(id)
  if (!m || !m[1]) return id
  const body = m[1]
  return body.length < 7 ? id : `SUG-${body.slice(-7).toUpperCase()}`
}
