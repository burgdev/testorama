/**
 * The client mirror of the triage signature engine (openspec
 * add-defect-pattern-ui): the payload types the triage API already
 * returns, the halfway-form normalizer, the override-matcher semantics,
 * and the GeneratePatterns round-trip ported from internal/triage so the
 * web surface can explain and preview exactly what the server computes.
 *
 * Ported 1:1 from internal/triage (fingerprint.go preNormalize shape,
 * signature.go linePattern/joinPatterns, matcher.go overrideMatcher).
 * The server stays authoritative: the client ports exist for the
 * popover's "what would match" and the editor's split preview, and they
 * degrade honestly (an RE2 pattern the browser cannot compile never
 * blocks a save; the server's 400 does).
 */
import type { Defect, DefectOccurrence, TriageSuggestion } from '@/api/types'

// --- payload types (triage API, add-triage-signature-ux) ------------------------

/** the stored, transparent signature: status + message lines + trace frames */
export interface SignatureInfo {
  status: string
  message: string[]
  /** the API omits/nulls the side when the failure carried no trace —
   *  an absent side is an empty constraint, never a crash */
  trace: string[] | null
  /** the BOTTOM-anchored window (the raise chain) — always computed,
   *  informational only: the root-cause view that groups tests sharing
   *  one chain. Never the matching key unless the anchor knob says
   *  bottom (add-triage-fingerprint-scope). */
  rootCause?: string[] | null
}

/** one concrete regex pair: message regex + ordered-trace regex */
export interface SignaturePattern {
  message: string
  trace: string
}

/** the recorded human edit on a defect (match_source 'override') */
export interface PatternOverrideView {
  message: string
  trace: string
  updatedBy: string
  updatedAt: number
}

/** the signature-bearing fields every defect payload carries */
export interface DefectPatternFields {
  signature?: SignatureInfo
  generatedPattern?: SignaturePattern
  /** 'computed' | 'override' (absent on very old payloads = computed) */
  matchSource?: string
  patternOverride?: PatternOverrideView
}

/** the draft editor's live answer for a confirm site (openspec
 *  add-confirm-with-pattern): what a confirm for THIS suggestion would
 *  carry — pattern stays null until the human edits the generated pair;
 *  invalid is true when the edit cannot ride at all (both sides empty,
 *  or RE2 rejects a construct). Id-scoped: a stale draft from another
 *  suggestion never rides. */
export interface DraftPatternState {
  suggestionId: string
  pattern: SignaturePattern | null
  invalid: boolean
}

export type SignatureDefect = Defect & DefectPatternFields

/** the signature-bearing fields triage suggestions carry */
export interface SuggestionPatternFields {
  signature?: SignatureInfo
  /** 'medium' = message-only tier: a merge candidate, never auto-attached */
  confidence?: string
}

export type SignatureSuggestion = TriageSuggestion & SuggestionPatternFields

// --- the root-cause group (add-triage-fingerprint-scope, addendum 2) ------------

/** one OTHER defect sharing this defect's root-cause signature */
export interface RootCauseMember {
  id: string
  title: string
  state: string
  occurrences: number
  caseCount: number
}

/** the defect detail's root-cause answer: which open defects share
 *  this defect's bottom-anchored raise chain, and how many open
 *  suggestions ride the same chain — the fast-merge feed */
export interface RootCauseGroupView {
  key: string
  defects: RootCauseMember[]
  defectTotal: number
  openSuggestions: number
  openSuggestionOccurrences: number
}

// --- the halfway form (preNormalize port) ----------------------------------------

/**
 * Renders the halfway form override regexes match against: per line
 * trim, lowercase, strip quotes, collapse whitespace. Raw values (uuids,
 * numbers, timestamps) stay, so a regex generated from normalized lines
 * matches the halfway form of the same failure under fresh noise.
 */
export function halfway(text: string): string {
  return text
    .split('\n')
    .map((line) => line.trim().toLowerCase().replace(/["'`]/g, '').replace(/\s+/g, ' '))
    .join('\n')
}

// --- client regex compilation (honest degradation) -------------------------------

export interface ClientRegex {
  /** compiled JS regex; null when wildcard or not browser-compilable */
  re: RegExp | null
  /** empty pattern: matches everything (the wildcard side) */
  wildcard: boolean
  /** the browser cannot compile it (RE2-only syntax is possible) */
  invalid: boolean
}

/** Compiles a stored/generated regex for client-side evaluation. A
 *  leading inline-flag group maps to JS flags when every flag is
 *  JS-expressible (i, m, s); anything else (Go's `(?U)` ungreedy, `(?u)`)
 *  marks the pattern invalid for the browser, never for the server
 *  (probe-verified: `(?U)a+` and `(?P<n>x)` compile in RE2, not in JS).
 *  Flags elsewhere or RE2-only syntax also mark it invalid. */
export function compileClient(pattern: string): ClientRegex {
  if (pattern === '') return { re: null, wildcard: true, invalid: false }
  let flags = ''
  let body = pattern
  const lead = /^\(\?([a-z]+)\)/.exec(body)
  if (lead) {
    if (!/^[ims]+$/.test(lead[1])) return { re: null, wildcard: false, invalid: true }
    flags = lead[1]
    body = body.slice(lead[0].length)
  }
  try {
    return { re: new RegExp(body, flags), wildcard: false, invalid: false }
  } catch {
    return { re: null, wildcard: false, invalid: true }
  }
}

// --- the RE2 pre-flight (probe-verified against Go regexp) -----------------------

/** Constructs the server WILL reject: lookarounds and backreferences
 *  compile in JavaScript but are hard errors in RE2 (Go: "invalid or
 *  unsupported Perl syntax" / "invalid escape sequence") — the save PUT
 *  would 400, so the editor flags them live and blocks save. */
const RE2_REJECTS: readonly { probe: RegExp; why: string }[] = [
  { probe: /\(\?(?:<[=!]|=|!)/, why: 'lookarounds' },
  // a backreference is a backslash-digit where the backslash is NOT
  // itself escaped: count only a backslash after an EVEN run of
  // backslashes (review re-ver: c:\\1x is an escaped backslash + a
  // digit - RE2 accepts it; the naive /\\[1-9]/ probe blocked save)
  {
    probe: /(?<!\\)(?:\\\\)*\\[1-9]/,
    why: 'backreferences',
  },
]

/** Returns the reason RE2 rejects this pattern, or null when it may
 *  compile. A cheap textual probe (not a parser): it is NOT escape- or
 *  class-aware — a `(?=`-shaped hit behind an escaped paren (`\\(?=x`)
 *  or inside a character class (`[(?=]`) is a legal-RE2 false positive.
 *  The pattern editor therefore gates on the positioned, escape- and
 *  class-aware re2Why() (pattern/regexTokens.ts, review fix); this
 *  cheap probe remains for callers that only need a hint. */
export function re2Unsupported(pattern: string): string | null {
  if (pattern === '') return null
  for (const { probe, why } of RE2_REJECTS) {
    if (probe.test(pattern)) return why
  }
  return null
}

/** Valid in both engines but with different meanings in the browser
 *  (JS reads \A/\z as literal letters, [[:alpha:]] as a plain class):
 *  the preview may silently mis-evaluate these; the server re-validates
 *  on save. Surfaced in the editor's preview note. */
export const RE2_DIVERGENT = '\\A, \\z, POSIX classes like [[:alpha:]]'

// --- the override matcher port (matcher.go overrideMatcher) ----------------------

/**
 * Evaluates a regex pair exactly like the server's override matcher:
 * an empty side is a wildcard, both empty never matches, each side must
 * match the halfway form (unanchored, like Go's MatchString).
 */
export function patternMatches(messageRe: string, traceRe: string, message: string, trace: string): boolean {
  const hasMsg = messageRe !== ''
  const hasTrace = traceRe !== ''
  if (!hasMsg && !hasTrace) return false
  if (hasMsg) {
    const c = compileClient(messageRe)
    if (c.invalid || !c.re || !c.re.test(halfway(message))) return false
  }
  if (hasTrace) {
    const c = compileClient(traceRe)
    if (c.invalid || !c.re || !c.re.test(halfway(trace))) return false
  }
  return true
}

// --- GeneratePatterns port (signature.go) ----------------------------------------

const TOKEN_TABLE: readonly { token: string; pattern: string }[] = [
  { token: '<n>', pattern: String.raw`\b\d+(?:\.\d+)?\b` },
  {
    token: '<uuid>',
    pattern: String.raw`\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`,
  },
  {
    token: '<ts>',
    pattern: String.raw`\b(?:1[6-9]\d{13}|1[6-9]\d{11}|1[6-9]\d{9}|1[6-9]\d{8}|\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2})?(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?)\b`,
  },
  { token: '<hex>', pattern: String.raw`\b(?:0x[0-9a-f]+|[0-9a-f]{12,})\b` },
  { token: '<dur>', pattern: String.raw`\b\d+(?:\.\d+)?\s*(?:ms|µs|us|ns|s)\b` },
]

/** the value-class table GeneratePatterns expands (redesign A8 #3): the
 *  editor's Generalize-selection action reuses the SAME patterns so a
 *  generalized selection matches what the server's own generator writes */
export const VALUE_TOKENS: readonly { token: string; pattern: string; label: string }[] = [
  ...TOKEN_TABLE.map((t) => ({ ...t, label: t.token.slice(1, -1) })),
]

function escapeLiteral(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

/** quotes regex metacharacters in a literal (redesign A8 #3: the
 *  helper's Escape-selection chip) */
export { escapeLiteral }

/** one normalized signature line → a concrete regex fragment (embedded
 *  tokens expand to value patterns, whitespace runs become \s+) */
function linePattern(normLine: string): string {
  let out = ''
  let rest = normLine
  while (rest.length > 0) {
    if (rest[0] === ' ') {
      out += String.raw`\s+`
      rest = rest.slice(1)
      continue
    }
    let matched = false
    for (const tp of TOKEN_TABLE) {
      if (rest.startsWith(tp.token)) {
        out += tp.pattern
        rest = rest.slice(tp.token.length)
        matched = true
        break
      }
    }
    if (matched) continue
    // quote the literal gap up to the next token or whitespace run
    let gapEnd = rest.length
    const sp = rest.indexOf(' ')
    if (sp >= 0 && sp < gapEnd) gapEnd = sp
    for (const tp of TOKEN_TABLE) {
      const idx = rest.indexOf(tp.token)
      if (idx > 0 && idx < gapEnd) gapEnd = idx
    }
    out += escapeLiteral(rest.slice(0, gapEnd))
    rest = rest.slice(gapEnd)
  }
  return out
}

function joinPatterns(frags: string[], sep: string): string {
  const keep = frags.filter((f) => f !== '')
  if (keep.length === 0) return ''
  return '(?i)' + keep.join(sep)
}

/** Round-trips a stored signature into the concrete regex pair (the
 *  popover's "what would match" and the editor's prefill). An empty
 *  side (no lines) yields '': no constraint. */
export function generatePatterns(sig: SignatureInfo): SignaturePattern {
  return {
    message: joinPatterns((sig.message ?? []).map(linePattern), String.raw`\s+`),
    trace: joinPatterns((sig.trace ?? []).map(linePattern), String.raw`[\s\S]*?`),
  }
}

// --- helpers for the defect surface ----------------------------------------------

/** The defect's current effective pattern: the override when set (the
 *  human edit is authoritative), else the generated pair. */
export function effectivePattern(d: DefectPatternFields): SignaturePattern {
  if (d.matchSource === 'override' && d.patternOverride) {
    return { message: d.patternOverride.message, trace: d.patternOverride.trace }
  }
  return d.generatedPattern ?? { message: '', trace: '' }
}

/**
 * A regex that compiles in RE2 and matches nothing (an empty negated
 * class): the void pattern for merge-two-defects. While a defect carries
 * it, nothing attaches to the defect and its computed fingerprint stays
 * unclaimed (the no-resurrection rule).
 */
export const NEVER_MATCH = '[^\\s\\S]'

/** per-side merge of two regex sides under OVERRIDE SEMANTICS, where an
 *  empty side is a WILDCARD (matches anything), not a gap:
 *  - either side empty → the merged side stays EMPTY (wildcard): the
 *    union with a wildcard is a wildcard; narrowing it to the other
 *    side's specific pattern would detach the target's own occurrences
 *    (the fix-first bug: a trace-only target merged with a
 *    message-bearing source must not gain a message constraint);
 *  - identical sides stay as-is (no pointless alternation);
 *  - otherwise a non-capturing alternation, lifting a shared leading
 *    `(?i)` so the merged pattern stays browser-evaluable.
 *
 *  Consequence (stated in the merge plan copy): alternation is per side,
 *  so the merged pair also claims cross combinations of the two
 *  shapes' message and trace parts that neither defect had on its own. */
function altSide(a: string, b: string): string {
  if (!a || !b) return '' // a wildcard side stays a wildcard
  if (a === b) return a
  const ai = a.startsWith('(?i)') ? a.slice(4) : null
  const bi = b.startsWith('(?i)') ? b.slice(4) : null
  if (ai !== null && bi !== null) return `(?i)(?:${ai}|${bi})`
  return `(?:${a}|${b})`
}

/**
 * The broadened pattern for the merge target: claims both shapes under
 * override semantics, or null when no single pair can represent the
 * union:
 *  - the wildcards sit on OPPOSITE sides (e.g. a trace-only target and
 *    a message-only source): the union is a disjunction of conjunctions
 *    that RE2 cannot express as one message+trace pair, and the sound
 *    approximation (both wildcard) would claim every failure in the
 *    project. The merge then proceeds WITHOUT broadening the target:
 *    the source's occurrences re-enter triage instead of re-linking
 *    (the plan copy says so);
 *  - the combination equals the target's current pair (nothing to
 *    transfer, including identical shapes).
 */
/** why a merge cannot produce a single pattern pair:
 *  opposite-wildcards = the union would be match-everything (no honest
 *  single RE2 pair); already-covered = the target's pair is unchanged */
export type MergeBlockReason = 'opposite-wildcards' | 'already-covered'

export interface MergeOutcome {
  pattern: SignaturePattern | null
  reason: MergeBlockReason | null
}

/** the merge decision WITH its reason (MergeDefects branches the toast
 *  and the pre-confirm plan on it — one string cannot be honest for
 *  both null cases, review re-ver) */
export function mergeOutcome(
  target: SignaturePattern,
  source: SignaturePattern,
): MergeOutcome {
  const message = altSide(target.message, source.message)
  const trace = altSide(target.trace, source.trace)
  if (!message && !trace) {
    // the union would be match-everything; that is honest ONLY when
    // the target already claims everything
    const targetCoversAll = target.message === '' && target.trace === ''
    return { pattern: null, reason: targetCoversAll ? 'already-covered' : 'opposite-wildcards' }
  }
  if (message === target.message && trace === target.trace)
    return { pattern: null, reason: 'already-covered' }
  return { pattern: { message, trace }, reason: null }
}

export function mergePatterns(
  target: SignaturePattern,
  source: SignaturePattern,
): SignaturePattern | null {
  return mergeOutcome(target, source).pattern
}

/** a preview row: one occurrence plus its fetched failure text */
export interface OccurrenceRow {
  occ: DefectOccurrence
  message: string
  trace: string
  /** false when the document could not be loaded (pruned/retention) */
  loaded: boolean
}
