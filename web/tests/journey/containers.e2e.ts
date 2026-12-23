/**
 * Journey: the container fixtures of a pytest test (openspec
 * add-allure2-container-ingest, design §11 P18 and §16).
 *
 * THE CELL IS THE EVIDENCE PAIR (Q2: no capture script — the vocabulary
 * gate's allowlist stays as it is): it takes its own shots of the composed
 * detail and the vendored Awesome mount of the same test, light and dark,
 * at 1440 and at 390, BEFORE it asserts (the base's cell reds on the
 * assertions: a cell that asserts first leaves no picture). Under
 * CONTAINER_PAIRS_DIR=<dir> each shot is kept there too and the run's log
 * names every file's sha256 (the trace-opener cell's clip law). The recipe
 * runs twice: the before against a server built at the change's base on
 * main (empty groups), the after against the reviewed tip (the fixtures).
 *
 * The fixture is seed-journey.sh's `journey-container#1`: the committed
 * directory internal/ingest/testdata/allure2-container posted in one
 * batch (the result, its container, the two attachments and the three
 * pairing decoys). The cell asserts the composed detail's Set up and Tear
 * down groups (composed-setup, composed-teardown), the vendored mount's
 * data/test-results/<id>.json (both groups present, `attachments[]` without
 * the fixture attachments) and the decoys' empty groups. M1 again (the
 * parse arm removed), end to end: every group stays empty on the base.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Locator, Page } from '@playwright/test'
import { test, expect, appReady, selectResultByName } from './helpers'

const PROJECT = 'demo'
const REF = 'journey-container#1'
const TEST = 'test_container_fixtures'
const DECOYS = [
  'test_decoy_named_like_the_child',
  'test_decoy_uuid_like_the_container',
  'test_decoy_uuid_like_the_container_filename',
]
const PAIRS = process.env.CONTAINER_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')
/** the side's manifest, written BEFORE the assertions (the base's cell
 *  reds on them): every shot's name, size and sha256, the commit the
 *  server was built at (CONTAINER_PAIRS_COMMIT), the side's name and the
 *  run's ref — the pair's reader (A18) opens every shot that differs. */
const manifest = {
  side: process.env.CONTAINER_PAIRS_SIDE ?? '',
  commit: process.env.CONTAINER_PAIRS_COMMIT ?? '',
  base: process.env.TOR_JOURNEY_BASE ?? '',
  ref: REF,
  shots: [] as Array<{ name: string; bytes: number; sha256: string }>,
}

/** ONE capture, two copies: the test's own output and, under
 *  CONTAINER_PAIRS_DIR, the pair's directory; the log names the sha256. */
async function shot(page: Page, name: string): Promise<void> {
  const out = test.info().outputPath(`${name}.png`)
  const bytes = await page.screenshot({ path: out })
  let kept = ''
  if (PAIRS) {
    kept = join(PAIRS, `${name}.png`)
    writeFileSync(kept, bytes)
    manifest.shots.push({ name, bytes: bytes.length, sha256: sha256(bytes) })
    writeFileSync(join(PAIRS, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n')
  }
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256(bytes)}${kept ? `, kept at ${kept}` : ''}`)
}

async function runByRef(page: Page, ref: string): Promise<string | undefined> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=200`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  return (body.data ?? []).find((r) => r.externalRef === ref)?.id
}

/** the run's results by name → id (the tree's leaves and the mount's
 *  data/test-results/<id>.json address the same ids) */
async function resultIds(page: Page, run: string): Promise<Record<string, string>> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/testruns/${run}/results?limit=200`)
  const body = (await res.json()) as { data?: { id: string; name?: string }[] }
  const out: Record<string, string> = {}
  for (const r of body.data ?? []) if (r.name) out[r.name] = r.id
  return out
}

interface StageNode {
  name: string
  status: string
  duration?: number
  steps: Array<{ type?: string; name?: string; link?: { name?: string } }>
}
interface ResultDoc {
  setup?: StageNode[]
  teardown?: StageNode[]
  attachments?: unknown[]
  status?: string
  duration?: number
}

async function openGroup(page: Page, testid: string): Promise<Locator> {
  const group = page.getByTestId(testid)
  const head = group.locator('.steps-head')
  if ((await head.getAttribute('aria-expanded')) !== 'true') await head.click()
  return group
}

test('containers: a pytest test\'s set-up and tear-down reach the composed detail and the vendored mount (P18)', async ({ page, clean }) => {
  test.setTimeout(120_000)
  const run = (await runByRef(page, REF)) ?? ''
  expect(run, `${REF} is seeded (seed-journey.sh posts the committed directory)`).toBeTruthy()
  const ids = await resultIds(page, run)
  expect(ids[TEST], `${TEST} is a result of the run`).toBeTruthy()
  for (const d of DECOYS) expect(ids[d], `${d} is a result of the run`).toBeTruthy()

  // ── THE SHOTS FIRST ──────────────────────────────────────────────────────
  // the composed detail: 1440 light, 1440 dark, 390 light
  await page.emulateMedia({ colorScheme: 'light' })
  await page.goto(`/projects/${PROJECT}/testruns/${run}/report/`)
  await appReady(page)
  await selectResultByName(page, TEST)
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  // Set up and Tear down start COLLAPSED (the owner's ruling; a failure
  // opens its stage — these fixtures pass): open both so the picture shows
  // what a reader can reach; a group that does not exist (the base) is
  // skipped — the empty screen IS the before.
  for (const tid of ['composed-setup', 'composed-teardown']) {
    const group = page.getByTestId(tid)
    if (await group.count()) await openGroup(page, tid)
  }
  await page.waitForTimeout(400)
  await shot(page, 'composed-1440-light')
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.waitForTimeout(300)
  await shot(page, 'composed-1440-dark')
  await page.emulateMedia({ colorScheme: 'light' })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.waitForTimeout(500)
  await shot(page, 'composed-390-light')
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.waitForTimeout(300)

  // the vendored Awesome mount of the same test: 1440 light, 390 light
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(), 'the Awesome viewer boots').toBeVisible({ timeout: 15_000 })
  const leaf = page.locator('[data-testid="tree-leaf"]', { hasText: TEST })
  for (let round = 0; round < 5 && (await leaf.count()) === 0; round++) {
    for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) {
      await arrow.click({ timeout: 1_000 }).catch(() => undefined)
    }
    await page.waitForTimeout(300)
  }
  await leaf.first().click()
  await page.waitForTimeout(600)
  await shot(page, 'awesome-1440-light')
  await page.setViewportSize({ width: 390, height: 844 })
  await page.waitForTimeout(500)
  await shot(page, 'awesome-390-light')
  await page.setViewportSize({ width: 1440, height: 900 })
  await clean('the container fixtures: every fetch answered on both mounts')

  // ── THE DATA: the vendored mount's file of the test ──────────────────────
  const docOf = async (name: string): Promise<ResultDoc> =>
    (await (await page.request.get(`/testruns/${run}/report/awesome/data/test-results/${ids[name]}.json`)).json()) as ResultDoc
  const doc = await docOf(TEST)
  expect(doc.status, 'the test\'s own status').toBe('passed')
  expect(doc.duration, 'the test\'s own duration (the fixtures excluded)').toBe(500)
  expect((doc.setup ?? []).map((n) => n.name), 'Set up lists the container\'s before').toEqual(['login session'])
  expect((doc.teardown ?? []).map((n) => n.name), 'Tear down lists the container\'s after').toEqual(['logout session'])
  expect(doc.setup?.[0]?.status).toBe('passed')
  expect(doc.setup?.[0]?.duration, 'the before\'s own duration').toBe(90)
  expect(doc.teardown?.[0]?.duration, 'the after\'s own duration').toBe(85)
  const kinds = (n: StageNode) => (n.steps ?? []).map((s) => `${s.type}:${s.name ?? s.link?.name}`)
  expect(kinds(doc.setup![0]!), 'the before\'s step and its attachment child').toEqual(['step:open browser', 'attachment:session.log'])
  expect(kinds(doc.teardown![0]!), 'the after\'s step and its attachment child').toEqual(['step:close browser', 'attachment:teardown.log'])
  expect(doc.attachments, 'the top-level attachments array carries no fixture attachment (design §7)').toEqual([])
  for (const d of DECOYS) {
    const decoy = await docOf(d)
    expect(decoy.setup ?? [], `${d}: Set up stays empty (no pairing by name, by the container's uuid or by its file name)`).toEqual([])
    expect(decoy.teardown ?? [], `${d}: Tear down stays empty`).toEqual([])
  }

  // ── THE COMPOSED DETAIL ──────────────────────────────────────────────────
  await page.goto(`/projects/${PROJECT}/testruns/${run}/report/`)
  await appReady(page)
  await selectResultByName(page, TEST)
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  // both groups start COLLAPSED (their fixtures passed): the header alone
  // is in the DOM until opened — open, then read the rows
  const setup = await openGroup(page, 'composed-setup')
  await expect(setup, 'Set up lists the container\'s before').toContainText('login session')
  await expect(setup).toContainText('open browser')
  await expect(setup).toContainText('session.log')
  const teardown = await openGroup(page, 'composed-teardown')
  await expect(teardown, 'Tear down lists the container\'s after').toContainText('logout session')
  await expect(teardown).toContainText('close browser')
  await expect(teardown).toContainText('teardown.log')
  // the decoys' groups stay empty (the sections render nothing)
  for (const d of DECOYS) {
    await selectResultByName(page, d)
    await expect(page.getByTestId('composed-setup'), `${d}: no Set up section`).toHaveCount(0)
    await expect(page.getByTestId('composed-teardown'), `${d}: no Tear down section`).toHaveCount(0)
  }
  await clean('the container fixtures: the composed detail and the decoys')
})
