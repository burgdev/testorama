/**
 * THE JUDGE'S TABLE (openspec improve-web-performance, P25; journey-battery
 * "A timed cell measures the box before it judges the page"). The judge
 * takes its reference and its visit as functions, so every row stages both
 * as sequences: no browser, no clock.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Browser } from '@playwright/test'
import {
  clockName,
  judgeCell,
  precondition,
  problems,
  readClock,
  recordOf,
  skipped,
  takeReference,
  workload,
  type Values,
} from './journey/reference'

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
  it('runs the visit once, says so and judges nothing', async () => {
    const r = await run({ record: undefined, references: [100], visits: [900] })
    expect(r.verdict).toMatchObject({ outcome: 'not measured', reason: 'no reference for this box', values: [900] })
    expect(r.visited, 'what a visit checks on its way is not timing').toBe(1)
    expect(problems(r, false)).toEqual([])
    expect(problems(r, true)).toEqual(['answer: not measured: no reference for this box'])
  })

  it('a visit that fails on its way fails the cell: only the timing is skipped', async () => {
    const cell = judgeCell({
      record: undefined,
      limits: { answer: 200 },
      reference: async () => 100,
      visit: async () => {
        throw new Error('a failed fetch')
      },
    })
    await expect(cell).rejects.toThrow('a failed fetch')
  })

  it('its test is listed as run, its readings not measured; a busy box skips the test', async () => {
    const none = await run({ record: undefined, references: [100], visits: [900] })
    const busy = await run({ references: [130], visits: [900] })
    const judged = await run({ references: [100], visits: [150] })
    expect(skipped([none, none])).toBe(false)
    expect(skipped([busy, busy])).toBe(true)
    expect(skipped([busy, judged])).toBe(false)
  })
})

describe('the record is taken in one clock state', () => {
  const files = (turbo: Record<string, string>, governors: string[]) => (path: string) => {
    const cpu = /cpu(\d+)\/cpufreq/.exec(path)
    if (cpu) return governors[Number(cpu[1])]
    return Object.entries(turbo).find(([name]) => path.endsWith(name))?.[1]
  }
  const held = { turbo: 'off', governor: 'performance', cores: 8 } as const
  const record = { 'a cpu': { '1.0': { [clockName(held)]: { '4': 100 } } } }

  it('reads turbo, the governors and the cores, where Linux says them', () => {
    expect(readClock(files({ no_turbo: '1' }, ['performance', 'performance']), 8)).toEqual(held)
    expect(readClock(files({ no_turbo: '0' }, ['powersave', 'performance']), 20)).toEqual({
      turbo: 'on',
      governor: 'performance+powersave',
      cores: 20,
    })
    expect(readClock(files({ boost: '0' }, ['schedutil']), 4).turbo, 'the generic switch').toBe('off')
    expect(readClock(files({ boost: '1' }, []), 4)).toEqual({ turbo: 'on', governor: 'unknown', cores: 4 })
    expect(readClock(files({}, []), 4).turbo).toBe('unknown')
  })

  it('has the durations in its own state alone', () => {
    expect(recordOf(record, 'a cpu', '1.0', held)).toEqual({ durations: { '4': 100 } })
    expect(recordOf(record, 'another', '1.0', held), 'no record at all').toEqual({})
    expect(recordOf(record, 'a cpu', '2.0', held)).toEqual({})
    for (const other of [{ ...held, turbo: 'on' as const }, { ...held, governor: 'powersave' }, { ...held, cores: 20 }]) {
      const known = recordOf(record, 'a cpu', '1.0', other)
      expect(known.durations, clockName(other)).toBeUndefined()
      expect(known.unmatched).toBe(
        `no reference for this clock state: it is "${clockName(other)}", the record holds "${clockName(held)}"`,
      )
    }
  })

  it('another state judges nothing, over or under, and says why: no false red, no false green', async () => {
    for (const value of [900, 10]) {
      const { verdicts } = await judgeCell({
        record: undefined,
        unmatched: 'no reference for this clock state: turbo on',
        limits: { answer: 200 },
        reference: async () => 100,
        visit: async () => ({ answer: value }),
      })
      expect(verdicts[0]).toMatchObject({
        outcome: 'not measured',
        reason: 'no reference for this box',
        note: 'no reference for this clock state: turbo on',
      })
    }
  })
})

describe('the recipe goes on or stops', () => {
  const read = (record: Record<string, number> | undefined, readings: Record<number, number>) =>
    precondition([1, 4], record, async (rate) => readings[rate]!)

  it('a box without a record goes on: the counted checks need none', async () => {
    const r = await read(undefined, { 1: 900, 4: 900 })
    expect(r.busy).toBe(false)
    expect(r.readings.map((x) => [x.rate, x.known])).toEqual([
      [1, undefined],
      [4, undefined],
    ])
  })

  it('a rate without a record does not hide a busy one', async () => {
    const r = await read({ 4: 100 }, { 1: 900, 4: 130 })
    expect(r.busy).toBe(true)
  })

  it('stops at the first busy reading', async () => {
    const r = await read({ 1: 100, 4: 100 }, { 1: 130, 4: 100 })
    expect(r.busy).toBe(true)
    expect(r.readings).toHaveLength(1)
  })

  it('a box within the factor goes on', async () => {
    const r = await read({ 1: 100, 4: 100 }, { 1: 125, 4: 90 })
    expect(r.busy).toBe(false)
  })
})

describe('the reference itself', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('is always the same computation: 60,000 strings counted, 1,500 rows laid out', () => {
    const maps: Map<string, number>[] = []
    vi.stubGlobal(
      'Map',
      class extends Map<string, number> {
        constructor() {
          super()
          maps.push(this)
        }
      },
    )
    const append = vi.spyOn(document.body, 'append')
    workload()
    const counted = maps[0]!
    expect(counted.size).toBe(20_011)
    // every one of the 60,000 adds its own index: their sum
    expect([...counted.values()].reduce((a, b) => a + b, 0)).toBe((59_999 * 60_000) / 2)
    const root = append.mock.calls[0]![0] as HTMLElement
    expect(root.childElementCount).toBe(1500)
    expect(root.firstElementChild!.childElementCount).toBe(3)
  })

  it('is the median of five takes, never the lowest', async () => {
    // each reading: one run that pays the compile, then five takes; a new
    // browser's first reading is thrown away
    const runs = [1, 1, 1, 1, 1, 1, 999, 50, 10, 30, 90, 40]
    let at = 0
    const page = { setContent: async () => {}, evaluate: async () => runs[at++]! }
    const context = {
      newPage: async () => page,
      newCDPSession: async () => ({ send: async () => {} }),
      close: async () => {},
    }
    const browser = { newContext: async () => context } as unknown as Browser
    expect(await takeReference(browser, 4)).toBe(40)
    expect(at, 'both readings ran whole').toBe(12)
  })
})
