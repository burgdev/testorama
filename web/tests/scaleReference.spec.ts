/**
 * THE JUDGE'S TABLE (openspec improve-web-performance, P25; journey-battery
 * "A timed cell measures the box before it judges the page"). The judge
 * takes its reference and its visit as functions, so every row stages both
 * as sequences: no browser, no clock.
 */
import { describe, expect, it } from 'vitest'
import { judgeCell, problems, type Values } from './journey/reference'

const RECORD = 100

/** a sequence that gives its last value for ever after */
function sequence<T>(values: T[]) {
  let at = 0
  const next = () => values[Math.min(at++, values.length - 1)]!
  return Object.assign(next, { calls: () => at })
}

interface Row {
  record?: number | undefined
  references: number[]
  visits: number[]
  limit?: number
}

async function run(row: Row) {
  const reference = sequence(row.references)
  const visit = sequence(row.visits)
  const result = await judgeCell({
    record: 'record' in row ? row.record : RECORD,
    limits: { answer: row.limit ?? 200 },
    reference: async () => reference(),
    visit: async (): Promise<Values> => ({ answer: visit() }),
  })
  return { ...result, verdict: result.verdicts[0]!, visited: visit.calls() }
}

describe('a reference within the factor', () => {
  it('counts three visits and passes the median within its limit', async () => {
    const r = await run({ references: [100], visits: [190, 150, 170] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', value: 170, limit: 200, ratio: 1 })
    expect(r.visited).toBe(3)
    expect(r.references).toHaveLength(6)
  })

  it('a slower product fails: the reference holds none of its code', async () => {
    const r = await run({ references: [100], visits: [300, 310, 290, 300, 310, 290] })
    expect(r.verdict).toMatchObject({ outcome: 'fail', value: 300 })
    expect(problems(r, false)).toEqual(['answer: over its limit'])
  })
})

describe('a busy box', () => {
  it('a reference 1.3 times slower before every visit: not measured, nothing judged', async () => {
    const r = await run({ references: [130], visits: [900] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'busy box' })
    expect(r.visited, 'no visit is taken behind a slow reference').toBe(0)
    expect(r.references).toHaveLength(6)
    expect(problems(r, false), 'the plain run fails nothing').toEqual([])
    expect(problems(r, true), 'the quiet-box run fails on it').toEqual(['answer: not measured: busy box'])
  })

  it('a reference 1.3 times slower after every visit: not measured', async () => {
    const r = await run({ references: [100, 130, 100, 130, 100, 130, 100, 130, 100, 130, 100, 130], visits: [900] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'busy box' })
    expect(r.visited).toBe(6)
  })

  it('a box that turns busy during a visit: that visit does not count and is taken again', async () => {
    // the first visit's after-reference is slow: its 900 is never judged
    const r = await run({ references: [100, 130, 100], visits: [900, 150, 160, 170] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', values: [150, 160, 170] })
    expect(r.visited).toBe(4)
  })
})

describe('the ratio', () => {
  it('a box 1.2 times slower: the limit follows, 230 of 200 passes against 240', async () => {
    const r = await run({ references: [120], visits: [230] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', value: 230, limit: 240, ratio: 1.2 })
  })

  it('takes the slower of the two readings', async () => {
    const r = await run({ references: [100, 120, 100, 120, 100, 120], visits: [230] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', ratio: 1.2 })
  })

  it('a faster box never tightens a limit', async () => {
    const r = await run({ references: [90], visits: [195] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', limit: 200, ratio: 1 })
    expect(r.fast).toBe(false)
  })

  it('a reference more than the factor faster than its record: the quiet-box run says so', async () => {
    const r = await run({ references: [70], visits: [150] })
    expect(r.fast).toBe(true)
    expect(problems(r, false)).toEqual([])
    expect(problems(r, true)).toEqual([expect.stringContaining('faster than its record')])
  })
})

describe('unsteady visits', () => {
  it('over the limit and spread past 1.5 times: two more are taken and the five judged', async () => {
    const r = await run({ references: [100], visits: [150, 250, 260, 160, 170] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', value: 170 })
    expect(r.visited).toBe(5)
  })

  it('five that still spread past 1.5 times over the limit: not measured, unsteady', async () => {
    const r = await run({ references: [100], visits: [150, 250, 400, 160, 420] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'unsteady' })
    expect(r.visited).toBe(5)
    expect(problems(r, false)).toEqual([])
    expect(problems(r, true)).toEqual(['answer: not measured: unsteady'])
  })

  it('a median within its limit is judged on three, whatever the spread', async () => {
    const r = await run({ references: [100], visits: [50, 100, 190] })
    expect(r.verdict.outcome).toBe('pass')
    expect(r.visited).toBe(3)
  })
})

describe('a red is judged twice', () => {
  it('over once and within on the second judgement: no red', async () => {
    const r = await run({ references: [100], visits: [300, 300, 300, 150, 150, 150] })
    expect(r.verdict).toMatchObject({ outcome: 'pass', value: 150 })
    expect(r.verdict.note).toContain('did not repeat')
    expect(r.visited).toBe(6)
  })

  it('over twice: red', async () => {
    const r = await run({ references: [100], visits: [300] })
    expect(r.verdict.outcome).toBe('fail')
    expect(r.visited).toBe(6)
  })

  it('over once and then a busy box: not measured, never a red', async () => {
    const references = [...Array<number>(6).fill(100), 130]
    const r = await run({ references, visits: [300] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'busy box' })
  })
})

describe('a box without a record', () => {
  it('says so and judges nothing', async () => {
    const r = await run({ record: undefined, references: [100], visits: [900] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'no reference for this box' })
    expect(r.visited).toBe(0)
    expect(problems(r, false)).toEqual([])
    expect(problems(r, true)).toEqual(['answer: not measured: no reference for this box'])
  })
})
