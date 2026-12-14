/**
 * groupDims (overhaul-grouping task 1): the groupable-dimension
 * vocabulary + THE RECONCILIATION HELPERS.
 *
 *  - the vocabulary: categorical built-ins only (verdict, lifecycle,
 *    external_ref — counters/dates never bucket), the settings-defined
 *    registries (env bare keys, build.*, executor.*), and the LABEL
 *    group built directly from the label-kind registry even where the
 *    FILTER picker hides it (the owner's "easy access to env and
 *    labels"; grouping is a different server path than label filtering)
 *  - groupRatePct: passed/total of the SUMMED counters — the number
 *    that reconciles with the rows shown (the wire's successRatio is a
 *    per-run AVERAGE, the 2nd image's 92%-beside-its-own-counts defect)
 *  - groupSummary: under latest-per-group the summary describes the
 *    SELECTED (newest) run — its counters, rate, and start
 */
import { describe, expect, it } from 'vitest'
import type { TestRunGroup } from '@/api/types'
import { dimLabel, groupDims, groupRatePct, groupSummary, groupValueStatus, sumCounters } from '@/lib/groupDims'
import type { FieldRegistries } from '@/lib/filterContexts'

const prop = (key: string, type: string): FieldRegistries['propertyKeys'][number] => ({
  key,
  type,
  status: 'confirmed',
  valuesSeen: 1,
  valuesMatching: 0,
  distinctValues: 1,
  enumSuggested: false,
  firstSeenAt: 0,
  updatedAt: 0,
  updatedBy: 'test',
})

const registries: FieldRegistries = {
  labelKinds: [
    { kind: 'serial', displayName: 'Serial', hidden: false, status: 'confirmed', position: 0, useTree: false, useMetadata: false, useFacet: false, useCase: false },
    { kind: 'story', hidden: false, status: 'draft', position: 1, useTree: false, useMetadata: false, useFacet: false, useCase: false },
  ],
  propertyKeys: [
    prop('os', 'enum'),
    prop('build.name', 'text'),
    prop('executor.name', 'text'),
    prop('ci.exit_code', 'int'),
  ],
}

describe('the groupable-dimension vocabulary', () => {
  it('offers the categorical built-ins under Run (no counters, no dates)', () => {
    const groups = groupDims('testruns', registries)
    const run = groups.find((g) => g.key === 'run')!
    expect(run.fields.map((f) => f.key)).toEqual(['verdict', 'lifecycle', 'external_ref'])
  })

  it('offers the registry property keys under their own groups (env bare, build.*, executor.*)', () => {
    const groups = groupDims('testruns', registries)
    const env = groups.find((g) => g.key === 'env')!
    expect(env.fields.map((f) => f.key)).toContain('os')
    const build = groups.find((g) => g.key === 'build')!
    expect(build.fields.map((f) => f.key)).toContain('build.name')
    const executor = groups.find((g) => g.key === 'executor')!
    expect(executor.fields.map((f) => f.key)).toContain('executor.name')
  })

  it('offers the LABEL group even where the filter picker hides it (testruns), with the draft mark', () => {
    const groups = groupDims('testruns', registries)
    const label = groups.find((g) => g.key === 'label')
    expect(label).toBeTruthy()
    const serial = label!.fields.find((f) => f.key === 'label.serial')!
    expect(serial.name).toBe('Serial')
    expect(serial.prefix).toBe('label.')
    expect(label!.fields.find((f) => f.key === 'label.story')!.draft).toBe(true)
  })

  it('the dashboard context carries the same vocabulary (the same picker)', () => {
    const dash = groupDims('dashboard', registries)
    expect(dash.map((g) => g.key)).toEqual(groupDims('testruns', registries).map((g) => g.key))
  })

  it('dimLabel resolves the display name, falling back to the raw key', () => {
    const groups = groupDims('testruns', registries)
    expect(dimLabel(groups, 'label.serial')).toBe('Serial')
    expect(dimLabel(groups, 'an.unregistered.key')).toBe('an.unregistered.key')
    expect(dimLabel(groups, '')).toBe('')
  })

  it('pin 19 (R6.1) — the built-ins read in sentence case: Verdict, Lifecycle, Run ref; a registry name stays its own', () => {
    const groups = groupDims('testruns', registries)
    expect(dimLabel(groups, 'verdict')).toBe('Verdict')
    expect(dimLabel(groups, 'lifecycle')).toBe('Lifecycle')
    expect(dimLabel(groups, 'external_ref')).toBe('Run ref')
    const run = groups.find((g) => g.key === 'run')!
    expect(run.fields.map((f) => f.name)).toEqual(['Verdict', 'Lifecycle', 'Run ref'])
    expect(dimLabel(groups, 'label.serial')).toBe('Serial') // the registry's own name, untouched
  })
})

describe('the reconciliation helpers', () => {
  it('groupRatePct: passed/total of the sums — never the wire average', () => {
    // the red fixture: sums say 1 passed of 2 (50%); the wire average is 0.92
    expect(groupRatePct({ passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 })).toBe(50)
    expect(groupRatePct({ passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 0, flaky: 0 })).toBe(null)
  })

  it('sumCounters reconciles the rows a header shows', () => {
    const sums = sumCounters([
      { counters: { passed: 3, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 4, flaky: 0 } },
      { counters: { passed: 2, failed: 0, broken: 1, skipped: 0, unknown: 0, total: 3, flaky: 2 } },
    ])
    expect(sums).toEqual({ passed: 5, failed: 1, broken: 1, skipped: 0, unknown: 0, total: 7, flaky: 2 })
    expect(groupRatePct(sums)).toBe(71)
  })
})

describe('a status-valued level answers its palette word (improve-dashboards-2 R6.4)', () => {
  it("pin 22 — groupValueStatus('verdict', 'failed') is failed; a lifecycle, a registry field and an empty value are null", () => {
    // a verdict level's value IS the palette word the status anatomy prints
    for (const v of ['failed', 'unstable', 'passed', 'no-results']) expect(groupValueStatus('verdict', v)).toBe(v)
    // every other level's value is plain text, whatever it looks like (a dot for lifecycle would lie)
    expect(groupValueStatus('lifecycle', 'live')).toBeNull()
    expect(groupValueStatus('lifecycle', 'failed')).toBeNull()
    expect(groupValueStatus('env.os', 'linux')).toBeNull()
    expect(groupValueStatus('external_ref', 'passed')).toBeNull()
    // no level, or no value (the "no value" group): no status
    expect(groupValueStatus(undefined, 'failed')).toBeNull()
    expect(groupValueStatus('verdict', undefined)).toBeNull()
    expect(groupValueStatus('verdict', '')).toBeNull()
  })
})

describe('groupSummary (the latest-per-group statistics)', () => {
  const g: TestRunGroup = {
    group: { branch: 'main' },
    testruns: 4,
    counters: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 2, flaky: 0 },
    successRatio: 0.92,
  }
  const rows = [
    { counters: { passed: 9, failed: 0, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 }, startedAt: 100 },
    { counters: { passed: 5, failed: 5, broken: 0, skipped: 0, unknown: 0, total: 10, flaky: 0 }, startedAt: 900 },
  ]

  it('all-runs mode: the SUMS and their reconciled rate', () => {
    const s = groupSummary(g, rows, false)
    expect(s.scope).toBe('')
    expect(s.counters.total).toBe(2)
    expect(s.rate).toBe(50)
  })

  it('latest mode: the NEWEST run describes the group (counters, rate, recency)', () => {
    const s = groupSummary(g, rows, true)
    expect(s.scope).toBe('latest')
    expect(s.counters.total).toBe(10)
    expect(s.rate).toBe(50)
    expect(s.lastStart).toBe(900)
  })

  it('latest mode with rows not yet loaded: the honest aggregate stands in', () => {
    const s = groupSummary(g, null, true)
    expect(s.scope).toBe('')
    expect(s.counters.total).toBe(2)
  })
})
