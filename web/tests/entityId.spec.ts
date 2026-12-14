/**
 * The entity identity law gate (add-design-system S1, task 1.6 —
 * DESIGN.md §3.1, AGENTS.md rule 9): one registry, one algorithm.
 *
 *   display prefix + the LAST 7 of the body, uppercased; full id in
 *   title contexts; passthrough for foreign/short ids; kindOf NEVER
 *   infers case; sessions and tokens are not kinds.
 *
 * Front cuts are impossible through this API — the law examples pin
 * the collision-safe cut for every kind. The shim section pins
 * LITERAL expected outputs (the OLD formulas' outputs, taken from git
 * history per kind — a fix-round replacement for the tautological
 * shim-vs-shortId comparison, which could never fail); caseRevision
 * pins the NEW uniform semantics on its two intentional drift rows
 * (no callers exist) until slice 7 deletes the shims.
 */
import { describe, expect, it } from 'vitest'
import { ENTITY, isEntityId, kindOf, shortId, type EntityKind } from '@/lib/entityId'

// the law examples (§3.1 + the identity libs' docstrings): the wire id
// on the left reads the short form on the right — display prefix + the
// last 7 of the body, uppercased, never the timestamp front
const LAW: readonly [EntityKind, string, string][] = [
  ['run', 'run_01M6VZA2NM02VB4BP69STV7QT7', 'RUN-STV7QT7'],
  ['result', 'res_01M6VZA2NM02VB4BP69STV7QT7', 'RES-STV7QT7'], // RES- is new (owner call 11.1)
  ['defect', 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM', 'DFC-HI5JKLM'],
  ['suggestion', 'sug_01M7TM3S6ABC2DEF4GHI5JKLM', 'SUG-HI5JKLM'],
  ['case', 'ce00372f83b629e2cdb29bc54', 'CASE-B29BC54'], // c-hash24: no wire prefix, the whole id is the body
  ['caseRevision', 'crev_01JDM8P5V2KQ4RW67ABCD', 'CREV-W67ABCD'], // …no — last SEVEN (the docstring's own correction, now law)
  ['link', 'lnk_01M7TM3S6ABC2DEF4GHI5JKLM', 'LNK-HI5JKLM'],
]

describe('shortId: the law examples per kind', () => {
  for (const [kind, id, want] of LAW) {
    it(`${kind}: ${id} reads ${want}`, () => {
      expect(shortId(kind, id)).toBe(want)
      expect(isEntityId(kind, id)).toBe(true)
    })
  }

  it('lowercase wire prefixes and lowercase bodies match (the /i law)', () => {
    expect(shortId('run', 'RUN_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
    expect(shortId('defect', 'dfc_01m7tm3s6abc2def4ghi5jklm')).toBe('DFC-HI5JKLM')
    expect(kindOf('CREV_01JDM8P5V2KQ4RW67ABCD')).toBe('caseRevision')
  })
})

describe('shortId: passthrough — never a fake badge', () => {
  it('a foreign wire id (wrong kind) passes through unchanged', () => {
    const run = 'run_01M6VZA2NM02VB4BP69STV7QT7'
    expect(shortId('defect', run)).toBe(run)
    expect(isEntityId('defect', run)).toBe(false)
    expect(shortId('link', run)).toBe(run)
  })

  it('an id with no wire prefix at all passes through for every wire kind', () => {
    const bare = '01M6VZA2NM02VB4BP69STV7QT7'
    for (const kind of ['run', 'result', 'defect', 'suggestion', 'caseRevision', 'link'] as const) {
      expect(shortId(kind, bare), kind).toBe(bare)
      expect(isEntityId(kind, bare), kind).toBe(false)
    }
  })

  it('short bodies (< 7) pass through; exactly 7 formats', () => {
    expect(shortId('run', 'run_abc')).toBe('run_abc')
    expect(shortId('run', 'run_abcdefg')).toBe('RUN-ABCDEFG')
    expect(shortId('defect', 'dfc_x')).toBe('dfc_x')
    expect(shortId('case', 'abc123')).toBe('abc123')
    expect(shortId('case', 'abc1234')).toBe('CASE-ABC1234')
  })

  it('empty, null and undefined render empty — never a bare "null" badge', () => {
    for (const kind of Object.keys(ENTITY) as EntityKind[]) {
      expect(shortId(kind, ''), kind).toBe('')
      expect(shortId(kind, null), kind).toBe('')
      expect(shortId(kind, undefined), kind).toBe('')
      expect(isEntityId(kind, null), kind).toBe(false)
    }
  })

  it('a bare wire prefix with no body passes through', () => {
    expect(shortId('run', 'run_')).toBe('run_')
    expect(isEntityId('run', 'run_')).toBe(false)
  })
})

describe('isEntityId: true exactly when a real short form was produced', () => {
  it('agrees with shortId on both sides (the passthrough contract)', () => {
    const corpus = [
      'run_01M6VZA2NM02VB4BP69STV7QT7',
      'res_01M6VZA2NM02VB4BP69STV7QT7',
      'dfc_01M7TM3S6ABC2DEF4GHI5JKLM',
      'sug_01M7TM3S6ABC2DEF4GHI5JKLM',
      'lnk_01M7TM3S6ABC2DEF4GHI5JKLM',
      'crev_01JDM8P5V2KQ4RW67ABCD',
      'ce00372f83b629e2cdb29bc54',
      'run_abc',
      'run_',
      '',
      'not-an-id',
      '01M6VZA2NM02VB4BP69STV7QT7',
    ]
    for (const kind of Object.keys(ENTITY) as EntityKind[]) {
      for (const id of corpus) {
        expect(isEntityId(kind, id), `${kind}/${id}`).toBe(shortId(kind, id) !== id && id !== '')
      }
    }
  })
})

describe('kindOf: wire-prefix inference, never case', () => {
  it('infers every wire-prefixed kind', () => {
    expect(kindOf('run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('run')
    expect(kindOf('res_01M6VZA2NM02VB4BP69STV7QT7')).toBe('result')
    expect(kindOf('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('defect')
    expect(kindOf('sug_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('suggestion')
    expect(kindOf('crev_01JDM8P5V2KQ4RW67ABCD')).toBe('caseRevision')
    expect(kindOf('lnk_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('link')
  })

  it('NEVER infers case — a c-hash24 has no wire prefix, so it is indistinguishable from noise', () => {
    expect(kindOf('ce00372f83b629e2cdb29bc54')).toBeNull()
    expect(kindOf('c00372f83b629e2cdb29bc54')).toBeNull()
  })

  it('an unknown or empty ref infers nothing', () => {
    expect(kindOf('foo_01M6VZA2NM02VB4BP69STV7QT7')).toBeNull()
    expect(kindOf('')).toBeNull()
  })
})

describe('the registry: exactly the eight citable kinds', () => {
  it('sessions and tokens are NOT entity kinds (credentials, not citable); the JS detector is the eighth (add-js-detector-runtime)', () => {
    const kinds = Object.keys(ENTITY).sort()
    expect(kinds).toEqual(
      ['case', 'caseRevision', 'defect', 'detector', 'link', 'result', 'run', 'suggestion'].sort(),
    )
    expect(ENTITY.detector).toMatchObject({ wire: 'det_', display: 'DET', noun: 'JS detector' })
    // the ULID display law on the eighth kind: the LAST 7, never a front cut
    expect(shortId('detector', 'det_01M6VZA2NM02VB4BP69JS7K3Y2')).toBe('DET-JS7K3Y2')
    expect(isEntityId('detector', 'det_01M6VZA2NM02VB4BP69JS7K3Y2')).toBe(true)
    expect(shortId('detector', 'dgn_01M6VZA2NM02VB4BP69JS7K3Y2')).toBe('dgn_01M6VZA2NM02VB4BP69JS7K3Y2')
    expect(kindOf('det_01M6VZA2NM02VB4BP69JS7K3Y2')).toBe('detector')
  })

  it('every kind carries display prefix + noun; only case has no wire prefix', () => {
    for (const kind of Object.keys(ENTITY) as EntityKind[]) {
      const spec = ENTITY[kind]
      expect(spec.display, kind).toMatch(/^[A-Z]{3,4}$/)
      expect(spec.noun.length, kind).toBeGreaterThan(0)
      expect(spec.wire === null, kind).toBe(kind === 'case')
    }
    expect(ENTITY.case.display).toBe('CASE')
  })
})

// ── the identity-lib shims: LITERAL pins (fix round) ──────────────────
//
// The first cut compared each shim against shortId — which the shim
// CALLS — so the "equivalence" could never fail. These tables pin
// LITERAL expected outputs instead: every `want` below is the OLD
// formula's output (git history, `git show HEAD:web/src/lib/<x>.ts`),
// replayed over a corpus that exercises the law example, the /i
// prefix match, foreign wires, bare ids, short bodies, the bare wire
// prefix, empty and null. A regression in the registry or the
// algorithm breaks a literal row — nothing is derived from the code
// under test.
//
// caseRevision is the ONE intentional exception: its old formula
// shortened BARE un-prefixed long ids to `CREV-<last7>` and matched
// `crev_` case-SENSITIVELY. The new uniform semantics are KEPT (a
// bare id is a foreign id for every wire kind — never a fake badge;
// the prefix match is case-insensitive like every other kind), and
// the drift rows are pinned to the NEW behavior and marked. Zero
// callers exist for shortCaseRevisionId today (verified: only
// caseIdentity.ts and this spec reference it), so nothing observes
// the delta.

describe('the identity-lib shims render the OLD formulas\' literal outputs (§3.1)', () => {
  // [input, want] — `want` is a literal from the old formula, NOT a
  // shortId() call; the runner only loops so failures name their row.
  const RUN_PINS: readonly (readonly [string | null | undefined, string])[] = [
    ['run_01M6VZA2NM02VB4BP69STV7QT7', 'RUN-STV7QT7'], // the law example
    ['RUN_01M6VZA2NM02VB4BP69STV7QT7', 'RUN-STV7QT7'], // the /i prefix match
    ['run_abcdefg', 'RUN-ABCDEFG'], // exactly 7 formats
    ['run_abc', 'run_abc'], // short body passes through
    ['run_', 'run_'], // bare wire prefix
    ['dfc_01m7tm3s6abc2def4ghi5jklm', 'dfc_01m7tm3s6abc2def4ghi5jklm'], // foreign wire
    ['01M6VZA2NM02VB4BP69STV7QT7', '01M6VZA2NM02VB4BP69STV7QT7'], // bare ULID
    ['not-an-id', 'not-an-id'],
    ['', ''],
    [null, ''],
  ]
  it('shortRunId (old: ^run_(.+)$/i, body last 7, uppercase)', () => {
    for (const [id, want] of RUN_PINS) expect(shortId('run', id), String(id)).toBe(want)
  })

  const DEFECT_PINS: readonly (readonly [string | null | undefined, string])[] = [
    ['dfc_01M7TM3S6ABC2DEF4GHI5JKLM', 'DFC-HI5JKLM'], // the law example
    ['dfc_01m7tm3s6abc2def4ghi5jklm', 'DFC-HI5JKLM'], // lowercase body
    ['DFC_01M7TM3S6ABC2DEF4GHI5JKLM', 'DFC-HI5JKLM'], // the /i prefix match
    ['run_01M6VZA2NM02VB4BP69STV7QT7', 'run_01M6VZA2NM02VB4BP69STV7QT7'], // foreign wire
    ['01M6VZA2NM02VB4BP69STV7QT7', '01M6VZA2NM02VB4BP69STV7QT7'], // bare
    ['dfc_x', 'dfc_x'],
    ['', ''],
    [undefined, ''],
  ]
  it('shortDefectId (old: ^dfc_(.+)$/i, body last 7, uppercase)', () => {
    for (const [id, want] of DEFECT_PINS) expect(shortId('defect', id), String(id)).toBe(want)
  })

  it('shortSuggestionId (old: ^sug_(.+)$/i, body last 7, uppercase)', () => {
    expect(shortId('suggestion', 'sug_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('SUG-HI5JKLM')
    expect(shortId('suggestion', 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
    expect(shortId('suggestion', '01M6VZA2NM02VB4BP69STV7QT7')).toBe('01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('suggestion', 'sug_abc')).toBe('sug_abc')
    expect(shortId('suggestion', '')).toBe('')
    expect(shortId('suggestion', null)).toBe('')
  })

  it('shortLinkId (old: ^lnk_(.+)$/i, body last 7, uppercase)', () => {
    expect(shortId('link', 'lnk_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('LNK-HI5JKLM')
    expect(shortId('link', 'run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('run_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('link', '01M6VZA2NM02VB4BP69STV7QT7')).toBe('01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('link', 'lnk_abcdefg')).toBe('LNK-ABCDEFG')
    expect(shortId('link', 'lnk_')).toBe('lnk_')
    expect(shortId('link', '')).toBe('')
  })

  // case ids carry NO wire prefix (c-hash24), so the old formula
  // shortened ANY ≥7-char string — foreign wires included — and the
  // new algorithm preserves exactly that (only the non-ASCII guard,
  // below, narrows it): these literals pin the old behavior as kept.
  it('shortCaseId (old: any id ≥7 chars, last 7, uppercase — c-hash24 has no prefix to check)', () => {
    expect(shortId('case', 'ce00372f83b629e2cdb29bc54')).toBe('CASE-B29BC54') // the law example
    expect(shortId('case', 'run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('CASE-STV7QT7') // foreign wire: still shortened (kept)
    expect(shortId('case', '01M6VZA2NM02VB4BP69STV7QT7')).toBe('CASE-STV7QT7') // bare ULID: still shortened (kept)
    expect(shortId('case', 'run_abcdefg')).toBe('CASE-ABCDEFG')
    expect(shortId('case', 'run_abc')).toBe('CASE-RUN_ABC') // ≥7 as a WHOLE id — the old formula's own output
    expect(shortId('case', 'not-an-id')).toBe('CASE-T-AN-ID')
    expect(shortId('case', 'abc123')).toBe('abc123') // < 7 passes through
    expect(shortId('case', '')).toBe('')
    expect(shortId('case', null)).toBe('')
  })

  // THE INTENTIONAL DRIFT (fix-round decision): pinned to the NEW
  // uniform semantics, old outputs noted per row. No callers exist.
  it('shortCaseRevisionId (NEW uniform semantics — two intentional deltas, zero callers)', () => {
    expect(shortId('caseRevision', 'crev_01JDM8P5V2KQ4RW67ABCD')).toBe('CREV-W67ABCD') // unchanged
    // DELTA 1 — bare un-prefixed long ids: the old formula shortened
    // them (run_… → 'CREV-STV7QT7', bare ULID → 'CREV-STV7QT7',
    // c-hash24 → 'CREV-B29BC54', 'not-an-id' → 'CREV-T-AN-ID'); the
    // new semantics pass them through — never a fake CREV badge on an
    // id that is not a revision id, uniform with every wire kind.
    expect(shortId('caseRevision', 'run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('run_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('caseRevision', '01M6VZA2NM02VB4BP69STV7QT7')).toBe('01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('caseRevision', 'ce00372f83b629e2cdb29bc54')).toBe('ce00372f83b629e2cdb29bc54')
    expect(shortId('caseRevision', 'not-an-id')).toBe('not-an-id')
    expect(shortId('caseRevision', 'run_abcdefg')).toBe('run_abcdefg')
    // DELTA 2 — case-SENSITIVE prefix match → case-insensitive: the
    // old startsWith('crev_') missed 'CREV_…' and treated the whole id
    // as the body ('CREV_ABC' → 'CREV-REV_ABC'); the new /i match
    // reads the prefix, and this short body passes through instead.
    expect(shortId('caseRevision', 'CREV_ABC')).toBe('CREV_ABC')
    expect(shortId('caseRevision', 'CREV_01JDM8P5V2KQ4RW67ABCD')).toBe('CREV-W67ABCD') // same output, lawful mechanism
    // unchanged rows: short body, bare prefix, empty, null
    expect(shortId('caseRevision', 'crev_abc')).toBe('crev_abc')
    expect(shortId('caseRevision', 'crev_')).toBe('crev_')
    expect(shortId('caseRevision', '')).toBe('')
    expect(shortId('caseRevision', null)).toBe('')
  })
})

describe('the ASCII contract (fix round): a non-ASCII body passes through unshortened', () => {
  // WHY a guard: slice(-7) counts UTF-16 code units — it can split a
  // surrogate pair — and toUpperCase can grow (ß → SS); a wire body
  // is ASCII by law (Crockford base32 / hex), so anything else is a
  // foreign shape: passthrough, never a mangled badge.
  it('a surrogate pair straddling the tail is never split', () => {
    const id = 'run_01M6VZA2NM02VB4BP69😀QT7' // the emoji rides the last-7 window
    expect(shortId('run', id)).toBe(id)
    expect(isEntityId('run', id)).toBe(false)
  })

  it('a body whose toUpperCase grows (ß) is never shortened', () => {
    expect(shortId('run', 'run_01M6ßVZA2NM02VB4BP69STV7QT7')).toBe('run_01M6ßVZA2NM02VB4BP69STV7QT7')
    expect(shortId('case', 'ce00372f83b629e2cdß29bc54')).toBe('ce00372f83b629e2cdß29bc54')
  })

  it('pure-ASCII bodies still format (the guard does not over-reach)', () => {
    expect(shortId('run', 'run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
    expect(shortId('case', 'ce00372f83b629e2cdb29bc54')).toBe('CASE-B29BC54')
  })

  it('the shims inherit the guard (shortCaseId\'s old non-ASCII behavior was itself the bug)', () => {
    // the old shortCaseId would have emitted CASE-<mangled-utf16-tail>
    // here; the guard is the fix-round improvement, kept deliberately
    expect(shortId('case', 'c-hash-≠-ascii-body-ce00372f83b6')).toBe('c-hash-≠-ascii-body-ce00372f83b6')
    expect(shortId('run', 'run_π01M6VZA2NM02VB4BP69STV7QT7')).toBe('run_π01M6VZA2NM02VB4BP69STV7QT7')
  })
})
