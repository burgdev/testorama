/**
 * Unit tests for the pattern-editor core (openspec
 * add-defect-view-refactoring, redesign A8): the in-house regex
 * tokenizer (token kinds, bracket pairs, positioned RE2 rejections),
 * generalize-selection, escapeLiteral, and the live preview's span
 * mapping over the halfway form. Pure functions, no mounts.
 */
import { describe, expect, it } from 'vitest'
import { analyzeRegex, bracketAt, re2Rejects } from '@/components/defects/pattern/regexTokens'
import { generalizeLiteral } from '@/components/defects/pattern/generalize'
import { evaluatePreview } from '@/components/defects/pattern/previewMatch'
import { escapeLiteral, halfway } from '@/components/defects/signature'
import type { DefectOccurrence } from '@/api/types'

function kinds(src: string): string {
  return analyzeRegex(src)
    .tokens.map((t) => `${t.kind}:${t.text}`)
    .join(' ')
}

describe('the regex tokenizer (A8 #2)', () => {
  it('colors the seven covered constructs', () => {
    expect(kinds('(?i)ab\\d+[x-z]+(?:y|z){2,3}.*')).toBe(
      [
        'flag:(?i)',
        'text:ab',
        'escape:\\d',
        'quantifier:+',
        'class:[x-z]',
        'quantifier:+',
        'group:(?:',
        'text:y',
        'alt:|',
        'text:z',
        'group:)',
        'quantifier:{2,3}',
        'class:.',
        'quantifier:*',
      ].join(' '),
    )
  })

  it('anchors: ^ $ and the \\b \\A \\z escapes', () => {
    expect(kinds('^a$\\b\\A\\z')).toBe('anchor:^ text:a anchor:$ anchor:\\b anchor:\\A anchor:\\z')
  })

  it('classes: negation, first-char literal ], POSIX brackets, escapes inside', () => {
    expect(kinds('[^\\n]*')).toBe('class:[^\\n] quantifier:*')
    expect(kinds('[]a]+')).toBe('class:[]a] quantifier:+')
    expect(kinds('[[:alpha:]]')).toBe('class:[[:alpha:]]')
    expect(kinds('[\\]]')).toBe('class:[\\]]')
  })

  it('named groups consume their name (both spellings)', () => {
    expect(kinds('(?P<name>x)')).toBe('group:(?P<name> text:x group:)')
    expect(kinds('(?<name>y)')).toBe('group:(?<name> text:y group:)')
  })

  it('a lone { is text, a formed brace quantifier is a quantifier pair', () => {
    expect(kinds('a{b')).toBe('text:a text:{ text:b')
    const a = analyzeRegex('a{2,4}?')
    expect(a.tokens[1]).toMatchObject({ kind: 'quantifier', text: '{2,4}?' })
    // the braces themselves are the pair (a{2,4}?: open 1, close 5)
    expect(a.pairs).toContainEqual({ open: 1, close: 5, kind: 'brace' })
  })

  it('bracket pairs: nested groups match, class brackets never pair with groups', () => {
    const a = analyzeRegex('((a)[b])')
    const closes = a.pairs.map((p) => [p.open, p.close]).sort()
    expect(closes).toContainEqual([0, 7])
    expect(closes).toContainEqual([1, 3])
    expect(closes).toContainEqual([4, 6])
  })

  it('bracketAt finds the pair under the cursor (before or at the caret)', () => {
    const a = analyzeRegex('(?:ab)+[0-9]')
    // caret right after the '(' → the group pair (the ')' sits at 5)
    expect(bracketAt(a, 1)).toMatchObject({ open: 0, close: 5, kind: 'paren' })
    // caret before ')' → same pair
    expect(bracketAt(a, 5)).toMatchObject({ open: 0, close: 5 })
    // caret on the class bracket
    expect(bracketAt(a, 8)).toMatchObject({ open: 7, close: 11, kind: 'bracket' })
    // caret on plain text → no pair
    expect(bracketAt(a, 3)).toBeNull()
  })

  it('unbalanced parens produce a token but no pair (the scanner is forgiving)', () => {
    const a = analyzeRegex('(unclosed')
    expect(a.tokens[0]).toMatchObject({ kind: 'group', text: '(' })
    expect(a.pairs).toHaveLength(0)
  })

  it('re2Rejects positions lookarounds and backreferences, escape runs excepted', () => {
    expect(re2Rejects('a(?=b)')).toEqual([{ start: 1, end: 4, why: 'lookarounds' }])
    expect(re2Rejects('x(?<!y)z')).toEqual([{ start: 1, end: 5, why: 'lookarounds' }])
    // the backref probe swallows the backslash run; the construct is the \1 tail
    expect(re2Rejects('(at)\\1')).toEqual([{ start: 4, end: 6, why: 'backreferences' }])
    // an escaped backslash before a digit is NOT a backreference
    expect(re2Rejects('c:\\\\1x')).toEqual([])
    expect(re2Rejects('')).toEqual([])
    expect(re2Rejects('plain.*[a-z]+')).toEqual([])
  })

  it('re2Rejects: an escaped paren and a class member are legal RE2 (no false block)', () => {
    // \(?=x is an OPTIONAL LITERAL PAREN followed by '=' — not a lookahead
    expect(re2Rejects('\\(?=x')).toEqual([])
    // [(?=] is a three-character class, not a group
    expect(re2Rejects('[(?=]')).toEqual([])
    // an escaped literal paren followed by a REAL lookahead still flags
    // (the review's escaped-paren-then-lookahead shape)
    expect(re2Rejects('a\\((?=b)')).toEqual([{ start: 3, end: 6, why: 'lookarounds' }])
    // a class member is skipped, the real group after it is flagged
    expect(re2Rejects('[(?=](?!x)')).toEqual([{ start: 5, end: 8, why: 'lookarounds' }])
  })

  it('an unclosed class with a trailing backslash never reads past the end', () => {
    // the class scan advances past a trailing \\ by 2 — clamped to src.length
    const a = analyzeRegex('[a\\')
    expect(a.tokens).toEqual([{ kind: 'class', text: '[a\\', start: 0, end: 3 }])
    const b = analyzeRegex('[\\')
    expect(b.tokens).toEqual([{ kind: 'class', text: '[\\', start: 0, end: 2 }])
  })
})

describe('generalize-selection (A8 #3)', () => {
  it('numbers, decimals, durations', () => {
    expect(generalizeLiteral('42')).toMatchObject({ pattern: '\\b\\d+(?:\\.\\d+)?\\b', label: 'n' })
    expect(generalizeLiteral('3.14')).toMatchObject({ label: 'n' })
    expect(generalizeLiteral('120ms')).toMatchObject({ pattern: '\\b\\d+(?:\\.\\d+)?\\s*(?:ms|µs|us|ns|s)\\b', label: 'dur' })
  })

  it('uuids (the full generator pattern, parity with the server)', () => {
    const uuid = '6f8a2c31-9e4d-4b7a-a1c2-5d3e8f9a0b1c'
    expect(generalizeLiteral(uuid)?.pattern).toBe(
      '\\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\\b',
    )
    // uuid before hex: a dashed uuid must not classify as hex
    expect(generalizeLiteral(uuid)?.label).toBe('uuid')
  })

  it('hex strings, timestamps (epoch + ISO)', () => {
    expect(generalizeLiteral('0xdeadbeef')?.label).toBe('hex')
    expect(generalizeLiteral('a1b2c3d4e5f6a7b8')?.label).toBe('hex')
    expect(generalizeLiteral('1731020400')?.label).toBe('ts')
    expect(generalizeLiteral('2026-11-08T14:02:09Z')?.label).toBe('ts')
  })

  it('anything else is not generalizable (the chip disables)', () => {
    expect(generalizeLiteral('card_declined')).toBeNull()
    expect(generalizeLiteral('')).toBeNull()
    expect(generalizeLiteral('  ')).toBeNull()
  })

  it('mid-word selections drop the boundaries that could never match', () => {
    // \b between two word characters is unsatisfiable: generalizing
    // '12' inside 'abc12def' must not yield abc\b\d+…\bdef (it would
    // never match its own sample, with no warning)
    expect(generalizeLiteral('12', { before: 'c', after: 'd' })?.pattern).toBe('\\d+(?:\\.\\d+)?')
    // one-sided: only the impossible boundary goes
    expect(generalizeLiteral('120ms', { before: 'x' })?.pattern).toBe(
      '\\d+(?:\\.\\d+)?\\s*(?:ms|µs|us|ns|s)\\b',
    )
    expect(generalizeLiteral('12', { before: '', after: 'd' })?.pattern).toBe('\\b\\d+(?:\\.\\d+)?')
    // a real boundary (space, field edge, no context) keeps the \b pair
    expect(generalizeLiteral('12', { before: ' ', after: ' ' })?.pattern).toBe('\\b\\d+(?:\\.\\d+)?\\b')
    expect(generalizeLiteral('12')?.pattern).toBe('\\b\\d+(?:\\.\\d+)?\\b')
  })
})

describe('escapeLiteral (the Escape-selection chip)', () => {
  it('quotes every metacharacter, keeps literals intact', () => {
    expect(escapeLiteral('a.b*c')).toBe('a\\.b\\*c')
    expect(escapeLiteral('[x](y)|z')).toBe('\\[x\\]\\(y\\)\\|z')
    expect(escapeLiteral('plain')).toBe('plain')
    expect(escapeLiteral('a\\b')).toBe('a\\\\b')
  })
})

describe('the live preview evaluation (A8 #4, browser layer)', () => {
  const occ = (rid: string): DefectOccurrence => ({
    resultId: rid,
    caseId: 'case-1',
    testrunId: 'run-1',
    status: 'failed',
    createdAt: 0,
  })
  const row = (rid: string, message: string, trace = '', loaded = true) => ({
    occ: occ(rid),
    message,
    trace,
    loaded,
  })

  it('match/no-match per row, with the matched span mapped onto the raw first line', () => {
    const raw = "Expected 'OK' got 'CARD_DECLINED'" // halfway strips quotes, lowercases
    const rows = [row('r1', raw), row('r2', 'totally different failure')]
    const out = evaluatePreview(rows, "(?i)got\\s+card_declined", '')
    expect(out[0]).toMatchObject({ match: true, side: 'message' })
    expect(out[0]!.span).toEqual([14, 32]) // indices in the RAW line above
    expect(raw.slice(14, 32)).toBe("got 'CARD_DECLINED") // spans the quote chars too
    expect(out[1]).toMatchObject({ match: false, span: null })
  })

  it('a trace-only draft highlights the span on the first trace line', () => {
    const rows = [row('r1', 'AssertionError', "at Shop.checkout (shop.spec.ts:42)\nat run (runner.js:1)")]
    const out = evaluatePreview(rows, '', '(?i)shop\\.spec\\.ts')
    expect(out[0]).toMatchObject({ match: true, side: 'trace' })
    expect(out[0]!.line).toBe('at Shop.checkout (shop.spec.ts:42)')
    expect(out[0]!.span).toEqual([18, 30])
  })

  it('a match beyond the first line still matches, without a span', () => {
    const rows = [row('r1', 'line one\nsecond line boom')]
    const out = evaluatePreview(rows, 'boom', '')
    expect(out[0]!.match).toBe(true)
    expect(out[0]!.span).toBeNull()
  })

  it('wildcard sides: empty message regex matches everything set on trace', () => {
    const rows = [row('r1', 'anything', 'at netdial')]
    expect(evaluatePreview(rows, '', 'netdial')[0]!.match).toBe(true)
    expect(evaluatePreview(rows, '', 'nomatch')[0]!.match).toBe(false)
    // both empty never matches (patternMatches semantics)
    expect(evaluatePreview(rows, '', '')[0]!.match).toBe(false)
  })

  it('unloaded rows stay visible as not-previewable', () => {
    const rows = [row('r1', 'x', '', false)]
    const out = evaluatePreview(rows, 'x', '')
    expect(out[0]).toMatchObject({ loaded: false, match: false })
  })

  it('the halfway form the spans map through is the matcher form', () => {
    expect(halfway('  Expected   "OK"  ')).toBe('expected ok')
  })
})
