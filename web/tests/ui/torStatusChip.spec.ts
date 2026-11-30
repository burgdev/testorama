/**
 * TorStatusChip's one test (add-ui-page-anatomy, task 1.2): L36's pin.
 * A status word follows its anatomy: Allure's capitalized word lives in
 * the counts row (TorStatusCount's labels) and the report's
 * result-status line alone; every other chip, pill and row reads the
 * palette's lowercase word, whatever it receives (design 3, row L36).
 * No scan reads a JavaScript string, so this test is the law's one
 * mechanical pin: a capitalized input must come out as the palette's
 * lowercase word.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorStatusChip from '@/components/ui/TorStatusChip.vue'
import { STATUS_LABEL, statusLabel } from '@/styles/statusPalette'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorStatusChip.vue'), 'utf8')

afterEach(() => {
  document.body.innerHTML = ''
})

/** the word the chip renders for a status */
const word = (status: string): string => mount(TorStatusChip, { props: { status }, attachTo: document.body }).text()

describe("TorStatusChip: the palette's word, whatever it receives (L36)", () => {
  it("the palette's keys read their own words: every STATUS_LABEL entry, unstable and no results included", () => {
    for (const [key, label] of Object.entries(STATUS_LABEL)) expect(word(key), key).toBe(label)
    expect(word('no-results')).toBe('no results')
  })

  it('a capitalized input maps to the palette\'s lowercase word', () => {
    expect(word('Failed')).toBe('failed')
    expect(word('Passed')).toBe('passed')
    expect(word('Broken')).toBe('broken')
    expect(word('Skipped')).toBe('skipped')
    expect(word('Unknown')).toBe('unknown')
    expect(word('Unstable')).toBe('unstable')
  })

  it('the fill class and data-status follow the same lowercase key', () => {
    const w = mount(TorStatusChip, { props: { status: 'Failed' }, attachTo: document.body })
    expect(w.classes()).toContain('failed')
    expect(w.classes()).not.toContain('Failed')
    expect(w.attributes('data-status')).toBe('failed')
  })

  it('an unknown status keeps its raw string, never a blank label', () => {
    expect(word('flaky')).toBe('flaky')
    expect(word('Queued')).toBe(statusLabel('Queued'))
    expect(word('Queued')).not.toBe('')
  })

  it('the one label map is the source: the chip reads statusLabel and declares no vocabulary of its own', () => {
    expect(SRC).toContain('statusLabel(')
    expect(SRC).not.toMatch(/\b(?:const|let)\s+\w*(?:LABELS?|WORDS?)\b/)
  })
})
