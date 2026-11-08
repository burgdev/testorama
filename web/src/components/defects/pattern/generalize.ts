/**
 * Generalize-selection (openspec add-defect-view-refactoring, A8 #3):
 * turns a selected literal in a regex field into the value class the
 * SERVER's own generator would write — a number becomes `\d+`, a uuid
 * the uuid pattern, hex and timestamps likewise. The patterns come
 * from VALUE_TOKENS (signature.ts's TOKEN_TABLE), so a generalized
 * selection is exactly what GeneratePatterns round-trips: no second
 * vocabulary, no drift.
 */
import { VALUE_TOKENS } from '../signature'

export interface GeneralizeResult {
  pattern: string
  label: string
}

/** the selection's immediate surroundings in the field ('' at a field
 *  edge): a value class's leading/trailing \b can only match at a real
 *  word boundary, so mid-word selections need it dropped (review fix) */
export interface GeneralizeContext {
  /** the source character immediately before the selection */
  before?: string
  /** the source character immediately after the selection */
  after?: string
}

const byToken = (name: string) => VALUE_TOKENS.find((t) => t.token === name)

/** whole-selection classifiers, most-specific first (12ms is a duration
 *  before it is a number; 0x1f is hex before it is a literal) */
const CLASSIFIERS: readonly { token: string; test: RegExp }[] = [
  { token: '<dur>', test: /^\d+(?:\.\d+)?\s*(?:ms|µs|us|ns|s)$/ },
  { token: '<uuid>', test: /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i },
  { token: '<ts>', test: /^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2})?(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?$/ },
  { token: '<ts>', test: /^1[6-9]\d{8,13}$/ },
  { token: '<hex>', test: /^(?:0x[0-9a-f]+|[0-9a-f]{12,})$/i },
  { token: '<n>', test: /^\d+(?:\.\d+)?$/ },
]

/**
 * Classifies a selected literal into the generator's value pattern, or
 * null when it is none of the value classes (the chip disables; the
 * human can still Escape-selection instead). The optional context is
 * the selection's immediate surroundings: a \b between two word
 * characters can NEVER match, so selecting '12' inside 'abc12def'
 * drops the boundaries the surroundings make impossible — the emitted
 * pattern must match the very sample it was generalized from.
 */
export function generalizeLiteral(sel: string, ctx?: GeneralizeContext): GeneralizeResult | null {
  const s = sel.trim()
  if (!s) return null
  for (const c of CLASSIFIERS) {
    if (c.test.test(s)) {
      const t = byToken(c.token)
      if (!t) continue
      let pattern = t.pattern
      if (ctx) {
        // every value class starts and ends on a word character, so a
        // word char adjacent to the selection kills that side's \b
        if (ctx.before && /\w/.test(ctx.before) && /\w/.test(s[0]!) && pattern.startsWith('\\b'))
          pattern = pattern.slice(2)
        if (ctx.after && /\w/.test(ctx.after) && /\w/.test(s[s.length - 1]!) && pattern.endsWith('\\b'))
          pattern = pattern.slice(0, -2)
      }
      return { pattern, label: t.label }
    }
  }
  return null
}
