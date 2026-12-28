/**
 * A TIMED CELL IN A BROWSER (openspec improve-web-performance, task 5.0;
 * ruling R13). reference.ts judges; this file hands it a real reference and
 * real visits, prints each cell's line and holds the verdicts against the
 * test.
 *
 * A cell that could not be measured fails nothing in a plain run (the test
 * is skipped when none of its cells was measured) and fails the quiet-box
 * run (`just scale quiet-box`, TOR_SCALE_STRICT=1), naming itself. On a box
 * without a record every visit still runs once and the test is not skipped:
 * only the timed judgements need the record.
 */
import { cpus, loadavg } from 'node:os'
import { test, expect, type Browser, type Page } from '@playwright/test'
import { collectFetchFailures } from './helpers'
import {
  judgeCell,
  problems,
  readClock,
  readRecord,
  recordOf,
  skipped,
  takeReference,
  type CellResult,
  type Known,
  type Rate,
  type Values,
  type Verdict,
} from './reference'

export const STRICT = process.env.TOR_SCALE_STRICT === '1'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

/** what the record knows of this box, in the clock state it is in now */
function recordFor(browser: Browser): Known {
  return recordOf(readRecord(), cpus()[0]!.model.trim(), browser.version(), readClock())
}

export interface TimedCell {
  name: string
  rate: Rate
  /** the limit of each metric a visit reads, on a quiet box */
  limits: Values
  /** one visit, on a page and a context of its own that are closed before
   *  the reference after it. `slow` sets the cell's slow-down, when the
   *  visit reaches what it measures */
  visit: (page: Page, slow: () => Promise<void>) => Promise<Values>
  /** a visit takes a fresh context at this size */
  viewport?: { width: number; height: number }
  /** a phone: the context has a touch screen */
  touch?: boolean
}

export interface CellReport {
  name: string
  result: CellResult
  lines: string[]
}

const num = (n: number) => n.toFixed(2)

function line(cell: TimedCell, record: number | undefined, references: number[], v: Verdict): string {
  // the readings of the whole cell: their lowest and highest, and how many
  const read = `${Math.min(...references).toFixed(1)}..${Math.max(...references).toFixed(1)} ms in ${references.length}`
  const against = `reference ${read}, record ${record === undefined ? 'none' : record.toFixed(1)} at ${cell.rate}x`
  const value =
    v.value === undefined
      ? `values ${v.values.map(num).join(' ') || 'none'}, limit ${num(v.limit)}`
      : `${num(v.value)} (limit ${num(v.limit)} = ${num(v.limit / v.ratio!)} × ${num(v.ratio!)}; visits ${v.values.map(num).join(' ')})`
  const outcome =
    v.outcome === 'not measured' ? `not measured: ${v.reason}; load ${loadavg().map(num).join(' ')}` : v.outcome
  return `timed · ${cell.name} · ${v.metric}: ${value} · ${against} · ${outcome}${v.note ? ` · ${v.note}` : ''}`
}

export async function timedCell(browser: Browser, cell: TimedCell): Promise<CellReport> {
  const known = recordFor(browser)
  const record = known.durations?.[String(cell.rate)]
  const result = await judgeCell({
    record,
    unmatched: known.unmatched,
    limits: cell.limits,
    reference: () => takeReference(browser, cell.rate),
    visit: async () => {
      const context = await browser.newContext({
        baseURL: BASE,
        viewport: cell.viewport ?? { width: 1440, height: 900 },
        hasTouch: cell.touch,
        isMobile: cell.touch,
      })
      try {
        const page = await context.newPage()
        const failures = collectFetchFailures(page)
        const slow = async () => {
          const session = await context.newCDPSession(page)
          await session.send('Emulation.setCPUThrottlingRate', { rate: cell.rate })
        }
        const values = await cell.visit(page, slow)
        expect(failures, `${cell.name}: zero failed fetches`).toEqual([])
        return values
      } finally {
        await context.close()
      }
    },
  })
  const lines = result.verdicts.map((v) => line(cell, record, result.references, v))
  for (const text of lines) {
    console.log(text)
    test.info().annotations.push({ type: 'timed', description: text })
  }
  return { name: cell.name, result, lines }
}

/** the test's verdict over its cells: red on a cell over its limit; in the
 *  quiet-box run red on one not measured too; skipped as `skipped` says */
export function settle(reports: CellReport[]): void {
  const found = reports.flatMap((r) => problems(r.result, STRICT).map((p) => `${r.name} · ${p}`))
  const lines = reports.flatMap((r) => r.lines).join('\n')
  expect(found, `the timed cells:\n${lines}`).toEqual([])
  if (skipped(reports.map((r) => r.result))) test.skip(true, lines)
}
