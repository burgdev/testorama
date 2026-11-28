#!/usr/bin/env node
/**
 * scale-floor.mjs: THE SCALE FAMILY'S PRECONDITION, measured by the
 * recipe (openspec add-test-strategy, task 5.6; design 7.5, RULING R6;
 * spec journey-battery "The scale family states its precondition").
 *
 * What it measures: the idle floor of the main thread on THIS box, the
 * number the probe in scale.e2e.ts samples before every scroll: the mean
 * rAF delta of an idle page over about one second of frames, under the
 * CPU throttle the probe uses (1x for the work rung, 4x for the jank
 * rung). The family's bound is the probe's own refusal line, 22 ms: above
 * it the scroll deltas cannot be sampled and every number after it would
 * lie (measured 32.5 to 67.6 ms on this box while a parallel lane's suite
 * ran, against the usual 16.4).
 *
 * How (the probe's protocol, so the numbers mean the same thing): the
 * page is the scratch server's own runs list, waited for as a fact (the
 * table mounted, or the empty state: see THE PAGE'S TWO SHAPES below)
 * and then left idle; each throttle samples up to three times, 2 s apart,
 * and keeps the last sample (a transient spike is not a verdict; a
 * sustained load is).
 *
 * Output: ONE line on stdout, `<floor@1x> <floor@4x> <verdict>`, the
 * floors in milliseconds with two decimals, the verdict `measurable` when
 * both floors are within the bound and `busy` otherwise. The recipe
 * reports it. Exit 0 on a measurement; exit 1 when the floor could not be
 * measured at all (no browser, no scratch server, or a project without
 * runs: the page shows its empty state and there is no list to measure),
 * the reason on stderr: that is a tooling or precondition failure, not a
 * verdict, and the recipe fails. The empty project is named at once, as
 * soon as its empty state mounts, not after the boot bound.
 *
 * Usage (from web/, where @playwright/test resolves):
 *   TOR_JOURNEY_BASE=http://127.0.0.1:8891 node tests/journey/scale-floor.mjs
 */
import { chromium } from '@playwright/test'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
/** the family's bound, the probe's refusal line (scale.e2e.ts, the floor loop) */
const FLOOR_LIMIT_MS = 22
/** the page's boot bound: a settled shape mounted (the table, or the
 *  empty state of a project without runs). 120 s is the journey suite's
 *  own 30 s test bound times four, so a box under the full rig (one hog
 *  per core) still boots the page inside it. */
const BOOT_MS = 120_000

/** THE PAGE'S TWO SHAPES (law L1: a fact, never the clock). A project
 *  with runs mounts the table; a project without runs mounts the empty
 *  state instead (the first-upload on-ramp, TestRunsView.vue:
 *  `testruns-empty-upload`, on the branch that never renders the table).
 *  Waiting for the table ALONE on an empty project waited out the whole
 *  boot bound and threw its raw TimeoutError (the sonnet review's gap:
 *  the script run alone, before any seed). The wait is for either shape,
 *  and the empty one names its cause at once. */
const RUNS_TABLE = '[data-testid="testrun-table"]'
const RUNS_EMPTY = '[data-testid="testruns-empty-upload"]'

/** Waits for one of the two shapes. Returns 'table' or 'empty'; after
 *  BOOT_MS with neither, the error names what was awaited and for how
 *  long, instead of the locator's raw timeout. */
async function settledRunsPage(page) {
  const empty = page.locator(RUNS_EMPTY)
  try {
    await page.locator(RUNS_TABLE).or(empty).first().waitFor({ timeout: BOOT_MS })
  } catch (err) {
    throw new Error(
      `the runs page did not settle within ${BOOT_MS / 1000} s: neither the runs table nor the empty state mounted (${String(err).split('\n')[0]})`,
      { cause: err },
    )
  }
  return (await empty.count()) > 0 ? 'empty' : 'table'
}

/** the probe's floor loop, verbatim in shape: ~60 frames of an idle page */
async function sampleIdle(page) {
  return page.evaluate(async () => {
    const deltas = []
    let last = performance.now()
    const tick = (t) => {
      deltas.push(t - last)
      last = t
      raf = requestAnimationFrame(tick)
    }
    let raf = requestAnimationFrame(tick)
    for (let i = 0; i < 60; i++) await new Promise((r) => setTimeout(r, 16))
    cancelAnimationFrame(raf)
    return deltas.reduce((a, c) => a + c, 0) / deltas.length
  })
}

/** under one throttle: up to three samples, 2 s apart, the last one kept */
async function floorAt(page, rate) {
  const session = await page.context().newCDPSession(page)
  await session.send('Emulation.setCPUThrottlingRate', { rate })
  try {
    let mean = Number.POSITIVE_INFINITY
    for (let attempt = 0; attempt < 3; attempt++) {
      if (attempt > 0) await page.waitForTimeout(2000)
      mean = await sampleIdle(page)
      if (mean <= FLOOR_LIMIT_MS) break
    }
    return mean
  } finally {
    await session.detach()
  }
}

const browser = await chromium.launch()
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
  await page.goto(`${BASE}/projects/demo/testruns`, { waitUntil: 'load', timeout: BOOT_MS })
  if ((await settledRunsPage(page)) === 'empty') {
    console.error(
      `scale-floor: the project has no runs (the runs page shows its empty state), so there is no list to measure. The recipe seeds the project first: run \`just scale\`, or the journey recipe, not this script alone.`,
    )
    process.exitCode = 1
  } else {
    const floor1x = await floorAt(page, 1)
    const floor4x = await floorAt(page, 4)
    const verdict = floor1x <= FLOOR_LIMIT_MS && floor4x <= FLOOR_LIMIT_MS ? 'measurable' : 'busy'
    console.log(`${floor1x.toFixed(2)} ${floor4x.toFixed(2)} ${verdict}`)
  }
} finally {
  await browser.close()
}
