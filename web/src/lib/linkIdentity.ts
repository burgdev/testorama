/**
 * Link identity display (add-defect-typed-links): the display short
 * form for external-link ids, the same ULID display law the runs,
 * defects and suggestions follow (AGENTS.md rule 9): ids are ULIDs
 * (`lnk_` + 26 chars) whose first 10 body chars are a TIMESTAMP —
 * links minted in the same moment share that prefix, so a prefix cut
 * is ambiguous exactly when a batch of links lands together. The
 * random entropy is the SUFFIX; the short form keeps it.
 *
 * Format law: `LNK-` + the last 7 chars of the ULID body, uppercase —
 * `lnk_01M7TM3S6ABC2DEF4GHI5JKLM` reads `LNK-I5JKLM`… wait, precisely:
 * `LNK-` + last 7 (`LNK-HI5JKLM` for the defect-law example shape).
 * Non-link ids and malformed (short) bodies pass through unchanged;
 * the full id always rides the element's title attribute. Display-only:
 * there is no lookup by short id (ids stay full ULIDs server-side).
 */

/** the display short form of an external-link id (caller puts the full id in title) */
export function shortLinkId(id: string | undefined | null): string {
  if (!id) return ''
  const m = /^lnk_(.+)$/i.exec(id)
  if (!m || !m[1]) return id
  const body = m[1]
  return body.length < 7 ? id : `LNK-${body.slice(-7).toUpperCase()}`
}
