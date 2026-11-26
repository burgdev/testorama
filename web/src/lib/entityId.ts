/**
 * THE entity identity formatter (add-design-system S1, DESIGN.md §3.1):
 * one registry, one algorithm, for every citable entity id.
 *
 * THE LAW (AGENTS.md rule 9): ids shown to readers are the display
 * prefix + the LAST 7 characters of the id body, uppercased —
 * `run_01M6VZA2NM02VB4BP69STV7QT7` reads `RUN-STV7QT7`. The first 10
 * ULID body chars are a timestamp and collide within ~17 minutes, so
 * front cuts are FORBIDDEN; this API makes them impossible. The full
 * id always rides the element's title/aria (TorEntityId's job). Display
 * only: there is no lookup by short id (ids stay full server-side).
 *
 * Passthrough: a foreign id (wrong wire prefix), a short body (< 7)
 * or a NON-ASCII body returns the input unchanged — never a fake
 * badge. Sessions and tokens are NOT entity kinds (owner ruling,
 * DESIGN.md §3.1): they are credentials, not things readers cite; the
 * registry stays the citable kinds only.
 *
 * THE ASCII CONTRACT (fix round): wire ids are ASCII by law — ULID
 * bodies are Crockford base32, case bodies are hex — so a body with
 * any non-ASCII character is a foreign shape and passes through
 * unshortened. This is a guard, not normalization: `slice(-7)` counts
 * UTF-16 code units (it can split a surrogate pair in half) and
 * `toUpperCase` can change length (ß → SS), so shortening a non-ASCII
 * body risks a mangled badge — passthrough is the safe answer.
 *
 * THE EIGHTH KIND (openspec add-js-detector-runtime, Zone F): the JS
 * detector — wire `det_` + ULID, display `DET-<last7>` (the server's
 * jsdetector.DisplayID renders the same tail on its DET- badges). Code
 * generations (`dgn_`) are internal rows, never a citable kind.
 */

export type EntityKind =
  | 'run'
  | 'result'
  | 'defect'
  | 'suggestion'
  | 'case'
  | 'caseRevision'
  | 'link'
  | 'detector'

export interface EntitySpec {
  /** wire prefix ('run_'…); null for case — c-hash24 ids carry none */
  readonly wire: string | null
  /** display prefix: RUN, RES, DFC, SUG, CASE, CREV, LNK, DET */
  readonly display: string
  /** the noun a title/aria reads: "Test run 01M6…" (rule 9's full id) */
  readonly noun: string
}

/** the registry: exactly the citable kinds (§3.1). `case` ids are
 *  c-hash24 (a deterministic sha, no `case_` prefix — caseIdentity);
 *  `result` ids are `res_` + ULID and read `RES-` (owner call 11.1 —
 *  today they are front-cut or raw, never lawfully shortened);
 *  `detector` is the JS detector (add-js-detector-runtime). */
export const ENTITY: Record<EntityKind, EntitySpec> = {
  run: { wire: 'run_', display: 'RUN', noun: 'Test run' },
  result: { wire: 'res_', display: 'RES', noun: 'Test result' },
  defect: { wire: 'dfc_', display: 'DFC', noun: 'Defect' },
  suggestion: { wire: 'sug_', display: 'SUG', noun: 'Suggestion' },
  case: { wire: null, display: 'CASE', noun: 'Test case' },
  caseRevision: { wire: 'crev_', display: 'CREV', noun: 'Revision' },
  link: { wire: 'lnk_', display: 'LNK', noun: 'Link' },
  detector: { wire: 'det_', display: 'DET', noun: 'JS detector' },
}

/** the wire grammar is printable ASCII (Crockford base32 / hex) —
 *  anything else is a foreign shape: passthrough, never a mangled
 *  badge (a surrogate pair must not be split by slice(-7), and
 *  toUpperCase must not be allowed to grow ß → SS). */
const ASCII_BODY = /^[\x20-\x7E]*$/

/** the display short form: `DISPLAY-` + the last 7 of the body,
 *  uppercase. Passthrough (input unchanged) for a foreign id, a body
 *  shorter than 7, or a non-ASCII body — never a fake badge.
 *  Empty/null/undefined → ''. */
export function shortId(kind: EntityKind, id: string | null | undefined): string {
  if (!id) return ''
  const spec = ENTITY[kind]
  let body = id
  if (spec.wire !== null) {
    const m = new RegExp(`^${spec.wire}(.+)$`, 'i').exec(id)
    if (!m || !m[1]) return id // foreign id: not this kind's wire shape
    body = m[1]
  }
  if (!ASCII_BODY.test(body)) return id // non-ASCII: foreign shape (the ASCII contract)
  return body.length < 7 ? id : `${spec.display}-${body.slice(-7).toUpperCase()}`
}

/** true when shortId produced a real short form (not a passthrough) —
 *  the "never a fake badge" gate for chip/card renderers. */
export function isEntityId(kind: EntityKind, id: string | null | undefined): boolean {
  if (!id) return false
  return shortId(kind, id) !== id
}

/** wire-prefix inference for refs whose kind is unknown (markdown refs
 *  and free-text mentions). NEVER infers 'case': a c-hash24 has no wire
 *  prefix, so any bare 24-hex string is indistinguishable from noise —
 *  only the caller's `kind` can claim it. Null when no prefix matches. */
export function kindOf(id: string): EntityKind | null {
  const lower = id.toLowerCase()
  for (const kind of Object.keys(ENTITY) as EntityKind[]) {
    const wire = ENTITY[kind].wire
    if (wire !== null && lower.startsWith(wire)) return kind
  }
  return null
}
