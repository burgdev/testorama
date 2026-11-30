/**
 * pluralize (add-ui-page-anatomy, task 1.1): the one count-line helper
 * the headers' `count` reads. The plural follows the magnitude (1 is
 * singular, 0 and every other count plural), the noun is the singular,
 * the figure rides toLocaleString() (the house count law). The expected
 * strings for the grouped figures are built with the same call, so the
 * test holds in any host locale.
 */
import { describe, expect, it } from 'vitest'
import { pluralize } from '@/lib/plural'

describe('pluralize', () => {
  it('spells the count and the plural noun', () => {
    expect(pluralize(7, 'test run')).toBe('7 test runs')
    expect(pluralize(0, 'test run')).toBe('0 test runs')
    expect(pluralize(42, 'test case')).toBe('42 test cases')
    expect(pluralize(4, 'defect')).toBe('4 defects')
  })

  it('keeps the singular for exactly one, and for minus one (the magnitude)', () => {
    expect(pluralize(1, 'milestone')).toBe('1 milestone')
    expect(pluralize(-1, 'test run')).toBe('-1 test run')
    expect(pluralize(2, 'milestone')).toBe('2 milestones')
  })

  it('groups the figure like every count in the app (toLocaleString)', () => {
    expect(pluralize(12345, 'result')).toBe(`${(12345).toLocaleString()} results`)
  })

  it('takes the noun as the singular and never doubles an s by hand', () => {
    // the helper is the ONE speller: a host passing a noun does not
    // pre-pluralize it (the chapter's law); the helper adds the s
    expect(pluralize(3, 'widget')).toBe('3 widgets')
    expect(pluralize(3, 'run')).toBe('3 runs')
  })
})
