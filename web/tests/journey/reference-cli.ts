/**
 * THE RECIPE'S REFERENCE (openspec improve-web-performance, task 5.0; the
 * scale family states its precondition):
 *
 *   node tests/journey/reference-cli.ts check    before the first timed cell
 *   node tests/journey/reference-cli.ts record   writes this box's record
 *
 * `check` takes the reference at the slow-downs the family uses and stops at
 * the first busy one: exit 0 the family goes on (measurable, or a box
 * without a record, whose timed cells alone are not judged), exit 3 a busy
 * box, exit 1 when nothing could be measured at all (no browser). `record`
 * takes nine readings at each of 1, 4 and 6 times slower, writes them under
 * the clock state they were taken in (reference.ts), refuses a set that
 * spreads more than the factor and then writes nothing. Run it on a quiet box.
 */
import { writeFileSync } from 'node:fs'
import { cpus, loadavg } from 'node:os'
import { chromium, type Browser } from '@playwright/test'
import {
  FACTOR,
  RATES,
  clockName,
  median,
  precondition,
  readClock,
  readRecord,
  recordFile,
  recordOf,
  takeReference,
  type Rate,
} from './reference.ts'

/** the slow-downs of the cells `just scale` runs */
const FAMILY: Rate[] = [1, 4]
const TAKES = 9

const cpu = cpus()[0]!.model.trim()
const load = () => `load ${loadavg().map((n) => n.toFixed(2)).join(' ')} on ${cpus().length} threads`

async function check(browser: Browser): Promise<number> {
  const clock = clockName(readClock())
  const { durations, unmatched } = recordOf(readRecord(), cpu, browser.version(), readClock())
  console.log(`clock: ${clock}`)
  const { busy, readings } = await precondition(FAMILY, durations, (rate) => takeReference(browser, rate))
  for (const { rate, now, known, busy: slow } of readings) {
    if (known === undefined) {
      console.log(
        `not measured: no reference for this box (${cpu}, ${browser.version()}, ${rate}x` +
          `${unmatched ? `; ${unmatched}` : ''}): ` +
          `it reads ${now.toFixed(1)} ms now; ${load()}. The counted checks run, the timed ones are not judged. ` +
          'Record it on a quiet box: just scale record',
      )
      continue
    }
    const reading = `reference ${now.toFixed(1)} ms at ${rate}x, record ${known.toFixed(1)} ms (${(now / known).toFixed(2)} times)`
    console.log(slow ? `not measured: busy box: ${reading}; ${load()}` : reading)
  }
  return busy ? 3 : 0
}

async function record(browser: Browser): Promise<number> {
  const clock = clockName(readClock())
  console.log(`clock: ${clock}`)
  const taken: Record<string, number> = {}
  for (const rate of RATES) {
    const takes: number[] = []
    for (let i = 0; i < TAKES; i++) takes.push(await takeReference(browser, rate))
    const spread = Math.max(...takes) / Math.min(...takes)
    console.log(
      `${rate}x: ${takes.map((t) => t.toFixed(1)).join(' ')} ms; median ${median(takes).toFixed(1)}, ` +
        `spread ${spread.toFixed(2)} times; ${load()}`,
    )
    if (spread > FACTOR) {
      console.log(`refused: the takes at ${rate}x spread more than ${FACTOR} times. Nothing is written.`)
      return 1
    }
    taken[String(rate)] = Math.round(median(takes) * 10) / 10
  }
  const after = clockName(readClock())
  if (after !== clock) {
    console.log(`refused: the clock state changed during the takes, to "${after}". Nothing is written.`)
    return 1
  }
  const all = readRecord()
  ;((all[cpu] ??= {})[browser.version()] ??= {})[clock] = taken
  writeFileSync(recordFile(), JSON.stringify(all, null, 2) + '\n')
  console.log(`recorded for ${cpu}, ${browser.version()}, ${clock}: ${JSON.stringify(taken)}`)
  return 0
}

const mode = process.argv[2]
if (mode !== 'check' && mode !== 'record') {
  console.error('usage: node tests/journey/reference-cli.ts check|record')
  process.exit(2)
}
const browser = await chromium.launch()
try {
  process.exitCode = await (mode === 'check' ? check(browser) : record(browser))
} finally {
  await browser.close()
}
