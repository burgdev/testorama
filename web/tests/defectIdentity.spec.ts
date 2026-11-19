/**
 * defectIdentity (fix-defect-surfaces-2, task B): the ULID display
 * law's defect form (AGENTS.md rule 9, the owner's decision verbatim:
 * "yes, use collision-safe DFC- + last-7 like the runs"). DFC- + the
 * last 7 chars of the ULID body, uppercase; the leading body chars are
 * a TIMESTAMP that collides within ~17 minutes, so front-cuts are
 * forbidden; malformed and non-defect ids pass through unchanged.
 */
import { describe, expect, it } from 'vitest'
import { shortDefectId } from '@/lib/defectIdentity'

describe('shortDefectId (the DFC display law, AGENTS.md rule 9)', () => {
  it('renders DFC- + the LAST 7 of the ULID body, uppercase (the timestamp front collides; the entropy is the suffix)', () => {
    // the owner's own example shape: dfc_01M7TM… reads DFC-<last7>
    expect(shortDefectId('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('DFC-HI5JKLM')
    expect(shortDefectId('dfc_01hj5f7x9qk2vb4bp69stv7qt7')).toBe('DFC-STV7QT7')
  })

  it('is case-insensitive on the prefix and uppercases the cut', () => {
    expect(shortDefectId('DFC_01M7TM3S6ABC2DEF4GHI5JKLM')).toBe('DFC-HI5JKLM')
    expect(shortDefectId('dfc_01m7tm3s6abc2def4ghi5jklm')).toBe('DFC-HI5JKLM')
  })

  it('passes malformed (short) bodies and non-defect ids through unchanged, never re-casting them', () => {
    expect(shortDefectId('dfc_123')).toBe('dfc_123') // body < 7: honest passthrough
    expect(shortDefectId('dfc_')).toBe('dfc_')
    expect(shortDefectId('run_01M6VZA2NM02VB4BP69STV7QT7')).toBe('run_01M6VZA2NM02VB4BP69STV7QT7')
    expect(shortDefectId('sug-9')).toBe('sug-9')
    expect(shortDefectId('')).toBe('')
    expect(shortDefectId(null)).toBe('')
    expect(shortDefectId(undefined)).toBe('')
  })
})
