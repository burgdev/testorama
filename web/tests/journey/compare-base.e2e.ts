/**
 * Journeys: "Set as base" in the defect compare walks anew (openspec
 * fix-late-answers-and-order, lot 6: item 7).
 *
 * The defect compare with the NEW walk HELD: the shot on arrival inside the
 * condition (picking a base closes its menu), before the assertions; then the
 * answer. The settled screen (the first open, no base in the address) moves no
 * pixel. With COMPARE_BASE_SHOTS set, every shot lands there with a
 * manifest.json of COMPARE_BASE_COMMIT and each sha256 (the build stamp in the
 * nav masked: it names each side's commit), and axe reads each; unset, no file
 * is written.
 *
 * THE FIXTURE: a project of its own, `zz-compare-base`: one test failing with
 * one message in three runs, its suggestion confirmed into a defect with three
 * matching occurrences. Idempotent by external ref: the pair's two sides read
 * one world.
 *
 * J1, settled: the defect compare as it opens: the oldest occurrence is the
 * base.
 * J2: the newest occurrence set as base, its walk held: the rail loads with no
 * row of the former base, the base trigger and its menu name no base; the
 * answer lands the new base.
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { POSES, axeClean, mkRun, pose } from './falseFactsWorld'

const BASE = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
const SHOTS = process.env.COMPARE_BASE_SHOTS ?? ''
const COMMIT = process.env.COMPARE_BASE_COMMIT ?? 'unnamed'
/** for a pair: one instant (ms) both sides read as "now", after the world's
 *  creation */
const CLOCK = Number(process.env.COMPARE_BASE_CLOCK ?? 0)
const PROJECT = 'zz-compare-base'
const RUNS = 3

interface Row {
  rid: string
  testrunId: string
  at: number
  match: boolean
}
interface World {
  defect: string
  /** the matching rows, oldest first */
  rows: Row[]
}
let world: World

async function seed(api: APIRequestContext): Promise<void> {
  const made = await api.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([201, 409], `project ${PROJECT}`).toContain(made.status())
  const path = `/api/v1/projects/${PROJECT}`
  const start = Date.UTC(2026, 11, 20)
  for (let n = 1; n <= RUNS; n++) {
    await mkRun(api, PROJECT, `${PROJECT}#${n}`, {
      results: [{ name: 'checkout', fullName: 'shop.checkout', historyId: 'h-compare-base', status: 'failed', start: start + n * 1000, message: 'TimeoutError: checkout did not settle' }],
      finish: true,
    })
  }
  const get = async <T>(url: string) => (await (await api.get(url)).json()) as T
  const open = async () => (await get<{ data?: { id: string }[] }>(`${path}/defects?limit=1&state=open`)).data?.[0]?.id
  let defect = await open()
  if (!defect) {
    let suggestion = ''
    await expect
      .poll(async () => {
        suggestion = (await get<{ data?: { id: string }[] }>(`${path}/triage/queue?limit=1`)).data?.[0]?.id ?? ''
        return suggestion
      }, { message: 'the failure is suggested', timeout: 20_000 })
      .not.toBe('')
    const confirmed = await api.post(`${path}/triage/queue/${suggestion}/confirm`, { data: {} })
    expect(confirmed.ok(), 'the suggestion is confirmed').toBe(true)
    defect = ((await confirmed.json()) as { data: { defectId: string } }).data.defectId
  }
  let rows: Row[] = []
  await expect
    .poll(async () => {
      const walk = await get<{ data?: { runs: Row[] }[] }>(`${path}/defects/${defect}/case-runs`)
      rows = (walk.data ?? []).flatMap((g) => g.runs).filter((r) => r.match)
      return rows.length
    }, { message: 'every run is an occurrence', timeout: 20_000 })
    .toBe(RUNS)
  world = { defect, rows: rows.sort((a, b) => a.at - b.at) }
}

test.beforeAll(async ({ playwright }) => {
  test.setTimeout(120_000)
  const api = await playwright.request.newContext({ baseURL: BASE })
  await seed(api)
  await api.dispose()
})

/** the evidence shot with its axe read: nothing unless the recipe asked for
 *  one. Each lands with its sha256 in the log and in the directory's
 *  manifest.json, which names the commit */
async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  // a beat for the paint the assertion would wait for (a base that is
  // wrong stays wrong; a tip that is right has settled)
  await page.waitForTimeout(700)
  const png = await page.screenshot({
    path: join(SHOTS, `${name}.png`),
    animations: 'disabled',
    mask: [page.getByTestId('nav-info-text')],
  })
  const sha256 = createHash('sha256').update(png).digest('hex')
  console.log(`shot ${name}.png commit=${COMMIT} sha256=${sha256}`)
  const file = join(SHOTS, 'manifest.json')
  const manifest = existsSync(file)
    ? (JSON.parse(readFileSync(file, 'utf8')) as { commit: string; shots: Record<string, string> })
    : { commit: COMMIT, shots: {} as Record<string, string> }
  manifest.commit = COMMIT
  manifest.shots[`${name}.png`] = sha256
  writeFileSync(file, JSON.stringify(manifest, null, 2) + '\n')
  // soft: a side of a pair takes every shot before it reds
  await axeClean(page, name).catch((e: Error) => expect.soft(e.message, `${name}: axe`).toBe(''))
}

/** J2 past its arrival: soft, so that a side of a pair takes every shot
 *  before it reds */
const soft = expect.configure({ soft: true, timeout: 4_000 })

const shortRun = (id: string) => `RUN-${id.slice(-7).toUpperCase()}`

/** the defect compare as it opens, its pair drawn */
async function openCompare(page: Page): Promise<void> {
  await page.goto(`/projects/${PROJECT}/compare/defect?defect=${world.defect}`)
  await appReady(page)
  await expect(page.getByTestId(`crg-run-${world.rows[1]!.rid}`)).toBeVisible()
  await expect(page.getByTestId('cmp-base-trigger')).toContainText(shortRun(world.rows[0]!.testrunId))
  // the default target's two documents have answered
  await expect(page).toHaveURL(new RegExp(`#${world.rows[1]!.rid}$`))
  await expect(page.getByTestId('pair-diff-pane')).toContainText('TimeoutError')
}

/** the walk of a NAMED base, held until release() */
async function holdNewWalk(page: Page) {
  let release!: () => void
  const gate = new Promise<void>((r) => (release = r))
  let seen = 0
  await page.route(
    (url) => url.pathname.endsWith('/case-runs') && url.searchParams.has('base'),
    async (route) => {
      seen++
      await gate
      await route.continue().catch(() => {})
    },
  )
  return { release, seen: () => seen }
}

for (const p of POSES) {
  test.describe(`lot 6 at ${p.tag}`, () => {
    test.use({ viewport: p.size })
    test.beforeEach(async ({ page }) => {
      await pose(page, p)
      if (CLOCK) await page.clock.setFixedTime(CLOCK)
    })

    test('J1, settled: the defect compare opens over its oldest occurrence', async ({ page, clean }) => {
      await openCompare(page)
      await shot(page, `settled-${p.tag}`)
      clean(`J1 ${p.tag}`)
    })

    test('J2: Set as base with the new walk held: no former row, no base named; the answer lands the new base', async ({ page, clean }) => {
      test.setTimeout(90_000)
      const where = `J2 ${p.tag}`
      const target = world.rows[RUNS - 1]!
      await openCompare(page)
      const held = await holdNewWalk(page)
      const trigger = page.getByTestId('cmp-base-trigger')
      await trigger.click()
      await page.getByTestId(`cmp-base-${target.rid}`).click()
      await expect(page, `${where}: the address names the new base`).toHaveURL(new RegExp(`base=${target.rid}`))
      await expect(page.getByTestId('cmp-base-menu')).toBeHidden()
      // the arrival shot, inside the condition, before any assertion of it
      await shot(page, `arrival-${p.tag}`)

      await soft.poll(held.seen, { message: `${where}: the new base asks a new walk` }).toBe(1)
      await soft(page.getByTestId('dcv-loading'), `${where}: the rail waits`).toBeVisible()
      await soft(page.locator('[data-testid^="crg-run-"]'), `${where}: no row of the former base`).toHaveCount(0)
      await soft(trigger.locator('.bt-value'), `${where}: the trigger names no base`).toHaveText('')
      await soft(trigger.locator('.bt-meta'), `${where}: nor a default`).toHaveCount(0)
      await trigger.click()
      await soft(page.getByTestId('cmp-base-oldest'), `${where}: the menu marks none`).not.toHaveClass(/\bon\b/)
      await shot(page, `arrival-menu-${p.tag}`)
      await page.keyboard.press('Escape')
      await soft(page.getByTestId('cmp-base-menu')).toBeHidden()

      held.release()
      await soft(page.getByTestId('dcv-loading')).toHaveCount(0)
      await soft(page.getByTestId(`crg-run-${target.rid}`).getByTestId('crg-base-mark'), `${where}: the new base is marked`).toBeVisible()
      await soft(trigger.locator('.bt-value')).toHaveText(shortRun(target.testrunId))
      await soft(page.getByTestId('pair-diff-pane'), `${where}: the pair stands`).toContainText('TimeoutError')
      await shot(page, `answered-${p.tag}`)
      clean(where)
    })
  })
}
