/**
 * filter-and-tree-addresses (openspec fix-filter-and-tree-addresses): the
 * address a reader asks for is the address that is asked.
 *
 * THE EVIDENCE PAIR (A18): the typed-filter cell shoots the list on arrival,
 * BEFORE it asserts (on the base it reds and still leaves its picture), when
 * the runner names a directory:
 *   ADDR_SHOTS=<dir> ADDR_SHOTS_SIDE=before|after ADDR_SHOTS_COMMIT=<sha>
 *
 * WRITES: the tree cell seeds one run of two suites and purges it again.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import { test, expect, appReady } from './helpers'

const PROJECT = 'demo'
const RUNS_API = `/api/v1/projects/${PROJECT}/testruns`

const SHOTS = process.env.ADDR_SHOTS ?? ''

test('a double-quoted filter typed into the field lists what it names', async ({ page, clean }) => {
  await page.goto(`/projects/${PROJECT}/testcases`)
  await appReady(page)
  const rows = page.locator('[data-testid="cases-list"] ul.rows .crow-open')
  await expect(rows.nth(1)).toBeVisible()

  const answered = page.waitForResponse((r) => {
    const u = new URL(r.url())
    return u.pathname.endsWith('/testcases') && (u.searchParams.get('filter') ?? '').includes('checkout')
  })
  await page.getByTestId('filter-input').fill('name=="checkout"')
  await page.getByTestId('filter-input').press('Enter')
  const listed = ((await (await answered).json()) as { data: unknown[] }).data.length
  await page.getByTestId('filter-input').blur()
  await expect(page.getByTestId('tor-filter-bar')).not.toHaveClass(/\bediting\b/)
  await expect(rows).toHaveCount(listed)

  if (SHOTS) {
    mkdirSync(SHOTS, { recursive: true })
    const file = `${SHOTS}/typed-double-quote.png`
    await page.screenshot({ path: file, animations: 'disabled', caret: 'hide' })
    const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
    const line = { side: process.env.ADDR_SHOTS_SIDE ?? '', commit: process.env.ADDR_SHOTS_COMMIT ?? '', shot: 'typed-double-quote.png', sha256, listed }
    appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify(line)}\n`)
    console.log(`shot ${JSON.stringify(line)}`)
  }

  expect.soft(new URL(page.url()).searchParams.get('filter'), 'the address carries the value, not its quote marks').toBe('name==checkout')
  await expect(rows, 'the named test case is listed').toHaveCount(1)
  clean('a typed double-quoted filter')
})

test('Failures over an open tree asks for no suite it dropped', async ({ page, clean }) => {
  const now = Date.now()
  const FAILING = 'Addresses failing'
  const CLEAN = 'Addresses clean'
  const create = await page.request.post(RUNS_API, {
    data: { external_ref: `addresses-journey-${now}`, title: 'Addresses journey' },
  })
  expect(create.status()).toBe(201)
  const runId = ((await create.json()) as { id: string }).id
  const results = [[FAILING, 'failed'], [FAILING, 'passed'], [CLEAN, 'passed']].map(([suite, status], i) => ({
    uuid: `addresses-${now}-${i}`,
    name: `address_case_${i}`,
    fullName: `demo.addresses.address_case_${i}`,
    status,
    stage: 'finished',
    start: now + i * 1000,
    stop: now + i * 1000 + 400,
    labels: [{ name: 'suite', value: suite }],
  }))
  const upload = await page.request.post(`${RUNS_API}/${runId}/results`, { data: results })
  expect(upload.status()).toBeLessThan(300)

  try {
    await page.goto(`/projects/${PROJECT}/testruns/${runId}/report`)
    await appReady(page)
    const failing = page.locator(`[data-testid="tree-node-${FAILING}"]`)
    const passing = page.locator(`[data-testid="tree-node-${CLEAN}"]`)
    await expect(failing).toHaveAttribute('aria-expanded', 'true')
    await expect(passing).toHaveAttribute('aria-expanded', 'true')

    // every level the filtered re-read asks for, and each one's answer
    const asked: string[] = []
    page.on('response', (r) => {
      const u = new URL(r.url())
      if (u.pathname.endsWith('/results/tree') && u.searchParams.has('filter')) {
        asked.push(`${r.status()} ${u.searchParams.get('node') ?? '(root)'}`)
      }
    })
    await page.getByTestId('quick-failures').click()
    await expect.poll(() => asked.some((a) => a.endsWith(FAILING))).toBe(true)
    // the dropped suite's row leaves the (hidden) tree once the re-read lands
    await expect(passing).toHaveCount(0)
    await page.waitForTimeout(500) // a stray request has no other signal

    expect.soft(asked.filter((a) => a.includes(CLEAN)), 'the dropped suite is not asked for').toEqual([])
    // which nodes, not how often: a live wave on the fresh run re-reads whole
    expect([...new Set(asked)].sort(), 'the root and the kept suite, nothing else').toEqual([`200 (root)`, `200 ${FAILING}`])
    clean('Failures over an open tree')
  } finally {
    await page.request.delete(`${RUNS_API}/${runId}`)
  }
})
