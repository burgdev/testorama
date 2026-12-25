/**
 * The world and the evidence recipe of openspec fix-false-facts, shared by
 * its journey cells (false-facts.e2e.ts; the default board's cells in
 * dashboards.e2e.ts): a run staged through the public API, idempotent by
 * external ref, and the shot taken INSIDE a condition before the cell
 * asserts (design, section 4). With FALSE_FACTS_SHOTS set every shot lands
 * there and its sha256 is logged beside FALSE_FACTS_COMMIT; unset, no file
 * is written.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { APIRequestContext, Page } from '@playwright/test'
import { expect } from './helpers'

const SHOTS = process.env.FALSE_FACTS_SHOTS ?? ''
const COMMIT = process.env.FALSE_FACTS_COMMIT ?? 'unnamed'

export const DAY = 86_400_000
export const WIDE = { width: 1440, height: 900 }
export const PHONE = { width: 390, height: 844 }

export interface Pose {
  tag: string
  size: { width: number; height: number }
  scheme: 'light' | 'dark'
}
export const POSES: Pose[] = [
  { tag: '1440-light', size: WIDE, scheme: 'light' },
  { tag: '1440-dark', size: WIDE, scheme: 'dark' },
  { tag: '390-light', size: PHONE, scheme: 'light' },
]

export async function pose(page: Page, p: Pose): Promise<void> {
  await page.setViewportSize(p.size)
  await page.emulateMedia({ colorScheme: p.scheme, reducedMotion: 'reduce' })
}

/** the evidence shot: nothing unless the recipe asked for one */
export async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for the paint the assertion would wait for (a base that is
  // wrong stays wrong; a tip that is right has settled)
  await page.waitForTimeout(700)
  const png = await page.screenshot({ animations: 'disabled' })
  writeFileSync(join(SHOTS, `${name}.png`), png)
  console.log(`shot ${name}.png commit=${COMMIT} sha256=${createHash('sha256').update(png).digest('hex')}`)
}

// ── the world ────────────────────────────────────────────────────────────

export interface Result {
  name: string
  status: 'passed' | 'failed'
  start: number
  historyId?: string
  /** set where two runs must hold the SAME test body (compare) */
  fullName?: string
  message?: string
}

function wire(ref: string, r: Result, i: number) {
  return {
    uuid: `${ref}-${r.name}-${i}-${r.start}`,
    historyId: r.historyId ?? `${ref}-${r.name}`,
    name: r.name,
    fullName: r.fullName ?? `ff.${ref}.${r.name}`,
    status: r.status,
    stage: 'finished',
    start: r.start,
    stop: r.start + 400,
    ...(r.status === 'failed' ? { statusDetails: { message: r.message ?? `AssertionError: ${r.name} is wrong` } } : {}),
  }
}

export async function postResults(request: APIRequestContext, project: string, runId: string, ref: string, results: Result[]) {
  const res = await request.post(`/api/v1/projects/${project}/testruns/${runId}/results`, {
    data: results.map((r, i) => wire(ref, r, i)),
  })
  expect(res.ok(), `results of ${ref}`).toBe(true)
}

/** a testrun by external ref: made (and filled) once, found afterwards */
export async function mkRun(
  request: APIRequestContext,
  project: string,
  ref: string,
  opts: { title?: string; results?: Result[]; finish?: boolean } = {},
): Promise<string> {
  const res = await request.post(`/api/v1/projects/${project}/testruns`, {
    data: { external_ref: ref, title: opts.title ?? ref },
  })
  expect(res.ok(), `testrun ${ref}`).toBe(true)
  const body = (await res.json()) as { data?: { id: string }; id?: string }
  const id = (body.data?.id ?? body.id)!
  if (res.status() !== 201) return id
  if (opts.results?.length) await postResults(request, project, id, ref, opts.results)
  if (opts.finish) {
    const done = await request.post(`/api/v1/projects/${project}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
    expect(done.ok(), `finish ${ref}`).toBe(true)
  }
  return id
}

export async function noSidewaysScroll(page: Page): Promise<void> {
  const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(over, 'nothing scrolls sideways').toBeLessThanOrEqual(0)
}

export async function axeClean(page: Page, where: string): Promise<void> {
  const res = await new AxeBuilder({ page }).analyze()
  const serious = res.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')
  expect(serious.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`), `${where}: axe`).toEqual([])
}

/** projects WITH a description (the seeded world has none), each with a
 *  dozen runs and a newest one of four passed tests: the phone row's widest
 *  ordinary case. The ids sort just past `demo`, inside the overview's 20
 *  rows on a grown scratch. */
export const DESCRIBED = [
  { id: 'ff-desc-18', description: 'Nightly API checks' },
  { id: 'ff-desc-30', description: 'Checkout flows on the web shop' },
  { id: 'ff-desc-74', description: 'End to end checkout, payment and refund flows of the web shop, both locales' },
]

export async function describedProjects(request: APIRequestContext): Promise<void> {
  for (const d of DESCRIBED) {
    const made = await request.post('/api/v1/projects', { data: { name: d.id, description: d.description } })
    expect([201, 409], `project ${d.id}`).toContain(made.status())
    const t0 = Date.now() - DAY
    for (let i = 1; i <= 12; i++) {
      const names = i === 12 ? ['one', 'two', 'three', 'four'] : ['one']
      await mkRun(request, d.id, `${d.id}#${i}`, {
        results: names.map((name, n) => ({ name, status: 'passed' as const, start: t0 + i * 60_000 + n * 1000 })),
        finish: true,
      })
    }
  }
}
