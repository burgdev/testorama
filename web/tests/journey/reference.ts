/**
 * THE REFERENCE AND THE JUDGE (openspec improve-web-performance, task 5.0,
 * ruling R13; journey-battery "A timed cell measures the box before it
 * judges the page"). A cell that reads a clock first times a fixed piece of
 * work on an empty page of the same browser at the same slow-down, and
 * again after each visit. The page holds none of the product's code, so a
 * slow product cannot pass for a slow box.
 *
 * THE RECORD'S KEY is the processor, the browser and the CLOCK STATE it was
 * taken in (turbo, the governor, the cores the run may use): a duration
 * taken with the clock held says nothing about a run with turbo on. A run in
 * another state has no reference: it is not judged, and says why.
 *
 * Three readers: the timed cells (timedCell.ts), the recipe's own
 * precondition and record (reference-cli.ts), and the unit cells
 * (tests/scaleReference.spec.ts). Nothing here needs a browser to be
 * judged: the judge takes its reference and its visit as functions.
 */
import { readFileSync } from 'node:fs'
import { availableParallelism } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Browser } from '@playwright/test'

/** a reference within this many times its record counts */
export const FACTOR = 1.25
/** visits that spread more than this, over their limit, are not judged on three */
export const SPREAD = 1.5
/** the slow-downs the record holds: full speed, the desktop and phone
 *  profiles, the slow phone */
export const RATES = [1, 4, 6] as const
export type Rate = (typeof RATES)[number]

/** the record, beside this module: written by `just scale record` alone.
 *  A function: the unit world serves this module from no file, and never
 *  reads the record. */
export function recordFile(): string {
  return join(dirname(fileURLToPath(import.meta.url)), 'reference-record.json')
}

/** processor model, then browser version, then clock state, then slow-down:
 *  milliseconds */
export type ReferenceRecord = Record<string, Record<string, Record<string, Record<string, number>>>>

export interface Clock {
  turbo: 'on' | 'off' | 'unknown'
  governor: string
  /** the logical cores the run may use (a pinned run has fewer) */
  cores: number
}

/** where Linux says it, readable without root */
const NO_TURBO = '/sys/devices/system/cpu/intel_pstate/no_turbo'
const BOOST = '/sys/devices/system/cpu/cpufreq/boost'
const governorOf = (cpu: number) => `/sys/devices/system/cpu/cpu${cpu}/cpufreq/scaling_governor`

function readFact(path: string): string | undefined {
  try {
    return readFileSync(path, 'utf8').trim()
  } catch {
    return undefined
  }
}

/** the processor's clock as it stands: Intel's own switch, else the generic
 *  boost switch, and the governor of every processor */
export function readClock(
  read: (path: string) => string | undefined = readFact,
  cores: number = availableParallelism(),
  processors = 1024,
): Clock {
  const noTurbo = read(NO_TURBO)
  const boost = read(BOOST)
  const turbo =
    noTurbo !== undefined ? (noTurbo === '1' ? 'off' : 'on') : boost !== undefined ? (boost === '0' ? 'off' : 'on') : 'unknown'
  const governors = new Set<string>()
  for (let cpu = 0; cpu < processors; cpu++) {
    const governor = read(governorOf(cpu))
    if (governor === undefined) break
    governors.add(governor)
  }
  return { turbo, governor: [...governors].sort().join('+') || 'unknown', cores }
}

/** the state as the record holds it and as a line says it */
export function clockName(clock: Clock): string {
  return `turbo ${clock.turbo}, governor ${clock.governor}, ${clock.cores} cores`
}

export interface Known {
  /** the durations by slow-down, when this box has them in this state */
  durations?: Record<string, number>
  /** why it has none, when it was recorded in another state alone */
  unmatched?: string
}

/** what the record knows of this processor and browser in this state */
export function recordOf(all: ReferenceRecord, cpu: string, browser: string, clock: Clock): Known {
  const states = all[cpu]?.[browser]
  if (!states) return {}
  const now = clockName(clock)
  if (states[now]) return { durations: states[now] }
  return { unmatched: `no reference for this clock state: it is "${now}", the record holds "${Object.keys(states).join('", "')}"` }
}

export function readRecord(file: string = recordFile()): ReferenceRecord {
  return JSON.parse(readFileSync(file, 'utf8')) as ReferenceRecord
}

export function median(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b)
  return sorted[Math.floor(sorted.length / 2)]!
}

/** THE WORKLOAD, run inside the page: a map of 60,000 counted strings filled
 *  and sorted, then 1,500 small elements built and laid out. Always the same
 *  computation; it closes over nothing. */
export function workload(): number {
  const from = performance.now()
  const counted = new Map<string, number>()
  for (let i = 0; i < 60_000; i++) {
    const key = 'k' + ((i * 7919) % 20_011)
    counted.set(key, (counted.get(key) ?? 0) + i)
  }
  const sorted = [...counted.entries()].sort((a, b) => (a[0] < b[0] ? -1 : 1))
  const root = document.createElement('div')
  for (let i = 0; i < 1500; i++) {
    const row = document.createElement('div')
    row.innerHTML = `<span>${i}</span><b>row ${sorted[i]![0]}</b><i>x</i>`
    root.append(row)
  }
  document.body.append(root)
  // the layout is forced by reading it
  const height = root.offsetHeight
  root.remove()
  return performance.now() - from + (height < 0 ? 1 : 0)
}

async function reading(browser: Browser, rate: Rate): Promise<number> {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  try {
    const page = await context.newPage()
    await page.setContent('<!doctype html><body></body>')
    const session = await context.newCDPSession(page)
    await session.send('Emulation.setCPUThrottlingRate', { rate })
    await page.evaluate(workload) // the page's first run pays the compile
    const takes: number[] = []
    for (let i = 0; i < 5; i++) takes.push(await page.evaluate(workload))
    return median(takes)
  } finally {
    await context.close()
  }
}

const warm = new WeakSet<Browser>()

/** one reference reading: the median of five, on an empty page of its own in
 *  the same browser at the same slow-down. A browser that has just started
 *  reads slow once (84 ms against 54), which is no busy box: its first
 *  reading is thrown away */
export async function takeReference(browser: Browser, rate: Rate): Promise<number> {
  if (!warm.has(browser)) {
    await reading(browser, rate)
    warm.add(browser)
  }
  return reading(browser, rate)
}

export interface Reading {
  rate: Rate
  now: number
  /** the quiet box's duration, if this box has one */
  known: number | undefined
  busy: boolean
}

/** THE RECIPE'S PRECONDITION: whether the family goes on. A busy box stops
 *  it, at the first reading that says so. A box without a record goes on:
 *  only the timed judgements need one, and each cell says so itself. */
export async function precondition(
  rates: readonly Rate[],
  record: Record<string, number> | undefined,
  reference: (rate: Rate) => Promise<number>,
): Promise<{ busy: boolean; readings: Reading[] }> {
  const readings: Reading[] = []
  for (const rate of rates) {
    const known = record?.[String(rate)]
    const now = await reference(rate)
    const busy = known !== undefined && now > known * FACTOR
    readings.push({ rate, now, known, busy })
    if (busy) return { busy, readings }
  }
  return { busy: false, readings }
}

export type Values = Record<string, number>
export type Reason = 'busy box' | 'unsteady' | 'no reference for this box'

export interface Verdict {
  metric: string
  outcome: 'pass' | 'fail' | 'not measured'
  reason?: Reason
  /** the median visit, its limit after the ratio, and the ratio */
  value?: number
  limit: number
  ratio?: number
  /** the values of the visits that counted */
  values: number[]
  note?: string
}

export interface CellResult {
  verdicts: Verdict[]
  /** every reference reading, in order */
  references: number[]
  /** a reading ran more than the factor faster than the record: the record
   *  was taken on a busy box (the quiet-box run fails on it) */
  fast: boolean
}

export interface Cell {
  /** the quiet box's duration, if this box has one */
  record: number | undefined
  /** why there is none, when the box was recorded in another clock state */
  unmatched?: string
  /** the limit of each metric a visit reads */
  limits: Values
  reference: () => Promise<number>
  visit: () => Promise<Values>
}

/** three visits count; six may be taken for them, four for the two more */
const COUNTED = 3
const TRIES = 6
const MORE = 5
const MORE_TRIES = 4

interface Counted {
  values: Values
  ratio: number
}

function spread(values: number[]): number {
  const low = Math.min(...values)
  const high = Math.max(...values)
  if (low > 0) return high / low
  return high > low ? Number.POSITIVE_INFINITY : 1
}

/** the median visit against its own limit: the limit times the ratio */
function middle(visits: Counted[], metric: string): { value: number; ratio: number } {
  const read = visits.map((v) => ({ value: v.values[metric]!, ratio: v.ratio }))
  read.sort((a, b) => a.value / a.ratio - b.value / b.ratio)
  return read[Math.floor(read.length / 2)]!
}

/** one judgement, from the start */
async function judge(cell: Cell, record: number, references: number[]): Promise<Verdict[]> {
  const visits: Counted[] = []
  const reference = async () => {
    const ms = await cell.reference()
    references.push(ms)
    return ms
  }
  const gather = async (want: number, tries: number): Promise<boolean> => {
    for (let i = 0; i < tries && visits.length < want; i++) {
      const before = await reference()
      // a visit behind a slow reference cannot count: it is not taken
      if (before > record * FACTOR) continue
      const values = await cell.visit()
      const after = await reference()
      if (after > record * FACTOR) continue
      // the slower of the two readings; never tighter than the record
      visits.push({ values, ratio: Math.max(1, before / record, after / record) })
    }
    return visits.length >= want
  }

  const metrics = Object.keys(cell.limits)
  if (!(await gather(COUNTED, TRIES))) {
    return metrics.map((metric) => ({
      metric,
      outcome: 'not measured',
      reason: 'busy box',
      limit: cell.limits[metric]!,
      values: visits.map((v) => v.values[metric]!),
    }))
  }
  const over = (metric: string) => {
    const mid = middle(visits, metric)
    return mid.value > cell.limits[metric]! * mid.ratio
  }
  const noisy = (metric: string) => over(metric) && spread(visits.map((v) => v.values[metric]!)) > SPREAD
  const unsure = metrics.filter(noisy)
  const five = unsure.length > 0 ? await gather(MORE, MORE_TRIES) : true

  return metrics.map((metric) => {
    const mid = middle(visits, metric)
    const verdict: Verdict = {
      metric,
      outcome: over(metric) ? 'fail' : 'pass',
      value: mid.value,
      limit: cell.limits[metric]! * mid.ratio,
      ratio: mid.ratio,
      values: visits.map((v) => v.values[metric]!),
    }
    if (unsure.includes(metric) && !five) return { ...verdict, outcome: 'not measured', reason: 'busy box' }
    if (noisy(metric)) return { ...verdict, outcome: 'not measured', reason: 'unsteady' }
    return verdict
  })
}

/** A timed cell's verdicts. A red is judged a second time from the start and
 *  fails only when both judgements are over: a burst that falls inside the
 *  visits and between the references is seen by neither reference. A box
 *  without a record judges no timing, but takes the visit once: what a visit
 *  checks on its way needs no record. */
export async function judgeCell(cell: Cell): Promise<CellResult> {
  const references: number[] = []
  const record = cell.record
  if (record === undefined) {
    references.push(await cell.reference())
    const values = await cell.visit()
    const verdicts = Object.entries(cell.limits).map(
      ([metric, limit]): Verdict => ({
        metric,
        outcome: 'not measured',
        reason: 'no reference for this box',
        limit,
        values: [values[metric]!],
        note: cell.unmatched,
      }),
    )
    return { verdicts, references, fast: false }
  }
  let verdicts = await judge(cell, record, references)
  if (verdicts.some((v) => v.outcome === 'fail')) {
    const again = await judge(cell, record, references)
    verdicts = verdicts.map((first) => {
      if (first.outcome !== 'fail') return first
      const second = again.find((v) => v.metric === first.metric)!
      const red = `over once (${first.value!.toFixed(2)} of ${first.limit.toFixed(2)})`
      if (second.outcome === 'fail') return { ...second, note: `${red}, and again` }
      return { ...second, note: `${red}; the second judgement did not repeat it` }
    })
  }
  return { verdicts, references, fast: references.some((ms) => ms < record / FACTOR) }
}

/** whether a test is listed as skipped: none of its cells was measured. A
 *  box without a record is no reason to: the test's counted checks and its
 *  visits ran, so it is listed as run, its readings "not measured". */
export function skipped(results: CellResult[]): boolean {
  return results
    .flatMap((r) => r.verdicts)
    .every((v) => v.outcome === 'not measured' && v.reason !== 'no reference for this box')
}

/** what the quiet-box run, or the plain one, holds against a cell */
export function problems(result: CellResult, strict: boolean): string[] {
  const found = result.verdicts
    .filter((v) => v.outcome === 'fail' || (strict && v.outcome === 'not measured'))
    .map((v) => (v.outcome === 'fail' ? `${v.metric}: over its limit` : `${v.metric}: not measured: ${v.reason}`))
  if (strict && result.fast) {
    found.push(`the reference ran more than ${FACTOR} times faster than its record: record it again`)
  }
  return found
}
