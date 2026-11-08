/**
 * shortRunId + runNameTail (add-run-identity-labels): the run short-id
 * form law. Run ids are ULIDs whose body starts with a 10-char timestamp
 * — concurrent runs share it, so the entropy SUFFIX is the identity.
 */
import { describe, expect, it } from 'vitest'
import { runNameTail, shortRunId } from '@/lib/runIdentity'

describe('shortRunId — the format law', () => {
  it('the user example verbatim: RUN- + last 7 chars of the ULID body', () => {
    expect(shortRunId('run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
  })

  it('concurrent runs (shared timestamp prefix) get DISTINCT short ids', () => {
    // same 10-char timestamp prefix, different entropy suffixes — the
    // reported bug: prefix truncation showed both as run_01M6VZ…
    const a = shortRunId('run_01M6VZA2NM02VB4BP69STV7QT7')
    const b = shortRunId('run_01M6VZA2NM02VB4BP69STV7QT8')
    const c = shortRunId('run_01M6VZA2NM02VB4BP69SAAAAAAA')
    expect(a).toBe('RUN-STV7QT7')
    expect(b).toBe('RUN-STV7QT8')
    expect(c).toBe('RUN-AAAAAAA')
    expect(new Set([a, b, c]).size).toBe(3)
  })

  it('a run with a later timestamp still shows its true entropy tail', () => {
    // a much later run: different timestamp AND entropy
    expect(shortRunId('run_01MGHXQ3WFK2ABCDZZZ9Y4R2PQ')).toBe('RUN-9Y4R2PQ')
  })

  it('non-run ids pass through unchanged', () => {
    expect(shortRunId('def_01M6VZA2NM02VB4BP69STV7QT7')).toBe('def_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortRunId('case_01M6VZA2NM02VB4BP69STV7QT7')).toBe('case_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortRunId('plain-string')).toBe('plain-string')
    expect(shortRunId('')).toBe('')
    expect(shortRunId(null)).toBe('')
    expect(shortRunId(undefined)).toBe('')
  })

  it('a malformed (short) body passes through instead of mangling', () => {
    expect(shortRunId('run_01M')).toBe('run_01M')
    expect(shortRunId('run_')).toBe('run_')
  })

  it('case-insensitive prefix; the body normalizes to uppercase', () => {
    expect(shortRunId('run_01m6vza2nm02vb4bp69stv7qt7')).toBe('RUN-STV7QT7')
    expect(shortRunId('RUN_01M6VZA2NM02VB4BP69STV7QT7')).toBe('RUN-STV7QT7')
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
