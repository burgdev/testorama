/**
 * Run identity display (add-run-identity-labels): run ids are ULIDs
 * (`run_` + 26 chars) whose first 10 body chars are a TIMESTAMP — runs
 * that land at the same moment share that prefix, so prefix truncation
 * (`run_01M6VZ…`) is ambiguous exactly when many tests run concurrently.
 * The random entropy is the SUFFIX; the short form keeps it.
 *
 * Format law (user report 2026-11-08, DESIGN.md): `RUN-` + the last 7
 * chars of the ULID body, uppercase —
 * `run_01M6VZA2NM02VB4BP69STV7QT7` reads `RUN-STV7QT7`. Non-run ids and
 * malformed (short) bodies pass through unchanged; the full id always
 * rides the element's title attribute. Display-only: there is no lookup
 * by short id (ids stay full ULIDs everywhere server-side).
 */

/** the display short form of a run id (caller puts the full id in title) */
export function shortRunId(id: string | undefined | null): string {
  if (!id) return ''
  const m = /^run_(.+)$/i.exec(id)
  if (!m || !m[1]) return id
  const body = m[1]
  return body.length < 7 ? id : `RUN-${body.slice(-7).toUpperCase()}`
}

/**
 * The distinguishing tail of a run title: a trailing `#N` ("Python demo
 * suite #25" → "#25"). The chart label modes render just this tail;
 * undefined when the title carries none.
 */
export function runNameTail(title: string | undefined | null): string | undefined {
  const m = /(?:^|\s)#(\d{1,7})$/.exec((title ?? '').trimEnd())
  return m ? `#${m[1]}` : undefined
}
