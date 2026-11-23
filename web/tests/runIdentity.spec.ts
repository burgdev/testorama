/**
 * shortRunId + runNameTail (add-run-identity-labels): the run short-id
 * form law. Run ids are ULIDs whose body starts with a 10-char timestamp
 * — concurrent runs share it, so the entropy SUFFIX is the identity.
 */
import { describe, expect, it } from 'vitest'
import { shortId } from '@/lib/entityId'
import { runNameTail } from '@/lib/format'

describe('shortRunId — the format law', () => {
  it('the user example verbatim: RUN- + last 7 chars of the ULID body', () => {
    expect(shortId('run', 'run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
  })

  it('concurrent runs (shared timestamp prefix) get DISTINCT short ids', () => {
    // same 10-char timestamp prefix, different entropy suffixes — the
    // reported bug: prefix truncation showed both as run_01M6VZ…
    const a = shortId('run', 'run_01M6VZA2NM02VB4BP69STV7QT7')
    const b = shortId('run', 'run_01M6VZA2NM02VB4BP69STV7QT8')
    const c = shortId('run', 'run_01M6VZA2NM02VB4BP69SAAAAAAA')
    expect(a).toBe('RUN-STV7QT7')
    expect(b).toBe('RUN-STV7QT8')
    expect(c).toBe('RUN-AAAAAAA')
    expect(new Set([a, b, c]).size).toBe(3)
  })

  it('a run with a later timestamp still shows its true entropy tail', () => {
    // a much later run: different timestamp AND entropy
    expect(shortId('run', 'run_01MGHXQ3WFK2ABCDZZZ9Y4R2PQ')).toBe('RUN-9Y4R2PQ')
  })

  it('non-run ids pass through unchanged', () => {
    expect(shortId('run', 'def_01M6VZA2NM02VB4BP69STV7QT7')).toBe('def_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('run', 'case_01M6VZA2NM02VB4BP69STV7QT7')).toBe('case_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortId('run', 'plain-string')).toBe('plain-string')
    expect(shortId('run', '')).toBe('')
    expect(shortId('run', null)).toBe('')
    expect(shortId('run', undefined)).toBe('')
  })

  it('a malformed (short) body passes through instead of mangling', () => {
    expect(shortId('run', 'run_01M')).toBe('run_01M')
    expect(shortId('run', 'run_')).toBe('run_')
  })

  it('case-insensitive prefix; the body normalizes to uppercase', () => {
    expect(shortId('run', 'run_01m6vza2nm02vb4bp69stv7qt7')).toBe('RUN-STV7QT7')
    expect(shortId('run', 'RUN_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
  })
})

describe('runNameTail — the distinguishing #N tail', () => {
  it('extracts a trailing #N', () => {
    expect(runNameTail('Python demo suite #25')).toBe('#25')
    expect(runNameTail('#7')).toBe('#7')
    expect(runNameTail('nightly build #1042 ')).toBe('#1042') // trailing space tolerated
  })

  it('no tail → undefined (callers fall back to the short id)', () => {
    expect(runNameTail('Python demo suite')).toBeUndefined()
    expect(runNameTail('suite #25 final')).toBeUndefined() // #N must be the tail
    expect(runNameTail('')).toBeUndefined()
    expect(runNameTail(null)).toBeUndefined()
  })
})
