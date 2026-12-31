/**
 * attachmentsSameName.e2e.ts — TWO ATTACHMENTS OF ONE NAME EACH OPEN THEIR OWN
 * FILE (openspec fix-attachments-swapped; A18's cheap form: the server's data
 * moves, no markup, style or control does, and this cell is the evidence
 * pair's ONE recipe). The web-ui-reports letter's scenarios on the screen:
 * "Two files under one name", "A fixture's note and the result's" and "Two
 * steps, one name": a step's chip opens the step's file, the result's own row
 * the result's, the fixture's node the fixture's, and the Attachments tab
 * lists each once under its origin.
 *
 * THE FIXTURE (the cell uploads its own; idempotent by ref; its own project
 * `zz-attachments-same-name`; one passed test): a result with a note of its
 * own (notes.md <- result-notes-attachment.md), a step "write the step note"
 * carrying a note of the SAME name (notes.md <- step-notes-attachment.md), and
 * a paired container whose Set up fixture "seed the note" carries a note of
 * that name too (notes.md <- fixture-notes-attachment.md): three files, three
 * contents. THE CONTENTS ARE CHOSEN BY THEIR sha256 (the first 8 hex of each:
 * the result's 20eaa118, the step's 884cc5b8, the fixture's e0ed0913), so the
 * step's file is NOT the first of its name by hash, nor the fixture's: the
 * base's reader, which answered the first row of the name, opens the result's
 * note under the step's chip and under the fixture's, and lists no attachment
 * in the Test body at all (the skip was by name) — the before shows the
 * defect; the tip opens each its own.
 *
 * EVERY LEG SHOOTS FIRST AND ASSERTS SOFT (the base's cell reds on the
 * assertions and still leaves every picture: a leg that asserted first would
 * leave none): the Test body with the step's chip open, the Test body with
 * the result's own row's chip open, Set up with the fixture's chip open, the
 * Attachments tab — at 1440 light — and the step's chip at 390 light. With
 * ATTACH_SAME_NAME_SHOTS=<dir> every shot lands there too, with a
 * manifest.json naming ATTACH_SAME_NAME_COMMIT, the side
 * (ATTACH_SAME_NAME_SIDE) and every file's sha256, written as the shots are;
 * axe after every shot (serious and critical: zero), its result in the log.
 * The run logs the fixture's three hashes.
 */
import { createHash } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { APIRequestContext, Locator, Page } from '@playwright/test'
import { test, expect, appReady } from './helpers'
import { axeClean } from './falseFactsWorld'

const PROJECT = 'zz-attachments-same-name'
const REF = 'attach-same-name#1'
const RESULT_NAME = 'two notes under one name'
const STEP_NAME = 'write the step note'
const FIXTURE_NAME = 'seed the note'
const ATTACHMENT_NAME = 'notes.md'
/** the three notes; their sha256 order is the fixture's (the header) */
const RESULT_NOTE = "the result's note\n"
const STEP_NOTE = "the step's own note\n"
const FIXTURE_NOTE = 'a note the fixture wrote\n'
const sha256 = (s: string): string => createHash('sha256').update(s, 'utf8').digest('hex')
const sha256Bytes = (b: Buffer): string => createHash('sha256').update(b).digest('hex')

const SHOTS = process.env.ATTACH_SAME_NAME_SHOTS ?? ''
if (SHOTS) mkdirSync(SHOTS, { recursive: true })
/** the side's manifest, written BEFORE the assertions: every shot's sha256,
 *  the commit the server was built at, the side's name and the run's ref */
const manifest = {
  side: process.env.ATTACH_SAME_NAME_SIDE ?? '',
  commit: process.env.ATTACH_SAME_NAME_COMMIT ?? '',
  base: process.env.TOR_JOURNEY_BASE ?? '',
  ref: REF,
  notes: { result: sha256(RESULT_NOTE), step: sha256(STEP_NOTE), fixture: sha256(FIXTURE_NOTE) } as Record<string, string>,
  shots: {} as Record<string, string>,
}

/** ONE capture, two copies: the test's own output and, under
 *  ATTACH_SAME_NAME_SHOTS, the pair's directory; the log names the sha256;
 *  axe after the shot (serious and critical: zero) */
async function shot(page: Page, name: string): Promise<void> {
  const out = test.info().outputPath(`${name}.png`)
  const bytes = await page.screenshot({ path: out, fullPage: false, animations: 'disabled' })
  let kept = ''
  if (SHOTS) {
    kept = join(SHOTS, `${name}.png`)
    writeFileSync(kept, bytes)
    manifest.shots[`${name}.png`] = sha256Bytes(bytes)
    writeFileSync(join(SHOTS, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n')
  }
  await axeClean(page, `after the shot ${name}`)
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256Bytes(bytes)}${kept ? `, kept at ${kept}` : ''}; axe clean (serious and critical zero)`)
}

const noteRef = (source: string) => ({ name: ATTACHMENT_NAME, source, type: 'text/markdown' })

/** THE FIXTURE: the project, the run, one passed result whose own note, one
 *  step's note and one fixture's note share a name; every uploaded file must
 *  land `stored` (a quarantined one is a red here, never a fixture that
 *  silently renders no chip). Idempotent by ref. */
async function seed(request: APIRequestContext): Promise<{ run: string; result: string }> {
  const made = await request.post('/api/v1/projects', { data: { name: PROJECT } })
  expect([201, 409], `project ${PROJECT}`).toContain(made.status())
  const base = `/api/v1/projects/${PROJECT}/testruns`
  const runs = ((await (await request.get(`${base}?limit=50`)).json()) as { data?: { id: string; externalRef?: string }[] }).data ?? []
  let run = runs.find((r) => r.externalRef === REF)?.id ?? ''
  if (!run) {
    const created = await request.post(base, { data: { external_ref: REF, title: 'Same-named attachments' } })
    expect(created.status(), `testrun ${REF}`).toBe(201)
    const body = (await created.json()) as { data?: { id: string }; id?: string }
    run = body.data?.id ?? body.id ?? ''
  }
  const resultUUID = 'attach-same-name-result'
  const listed = async () => ((await (await request.get(`${base}/${run}/results?limit=50`)).json()) as { data?: { id: string; name?: string }[] }).data ?? []
  if ((await listed()).length === 0) {
    const t0 = Date.now() - 60_000 // a minute ago: a run of today, not of a fixed date
    const result = {
      uuid: resultUUID,
      historyId: `${PROJECT}:two-notes`,
      name: RESULT_NAME,
      fullName: 'Journey / Same name / two notes',
      status: 'passed',
      stage: 'finished',
      start: t0 + 1000,
      stop: t0 + 2000,
      attachments: [noteRef('result-notes-attachment.md')],
      steps: [{ name: STEP_NAME, status: 'passed', start: t0 + 1000, stop: t0 + 1500, attachments: [noteRef('step-notes-attachment.md')] }],
    }
    const container = {
      uuid: 'attach-same-name-container',
      name: 'note fixtures',
      children: [resultUUID],
      befores: [{ name: FIXTURE_NAME, status: 'passed', start: t0 + 900, stop: t0 + 950, attachments: [noteRef('fixture-notes-attachment.md')] }],
      afters: [],
    }
    const uploaded = await request.post(`${base}/${run}/results`, {
      multipart: {
        result: { name: 'attach-same-name-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(result)) },
        container: { name: 'attach-same-name-container.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(container)) },
        own: { name: 'result-notes-attachment.md', mimeType: 'text/markdown', buffer: Buffer.from(RESULT_NOTE) },
        step: { name: 'step-notes-attachment.md', mimeType: 'text/markdown', buffer: Buffer.from(STEP_NOTE) },
        fixture: { name: 'fixture-notes-attachment.md', mimeType: 'text/markdown', buffer: Buffer.from(FIXTURE_NOTE) },
      },
    })
    expect(uploaded.ok(), `${REF}: the batch uploads`).toBe(true)
    const files = ((await uploaded.json()) as { files?: { filename: string; status: string; detail?: string }[] }).files ?? []
    expect(files.map((f) => `${f.filename}: ${f.status}`).sort(), `${REF}: every uploaded file is stored`).toEqual([
      'attach-same-name-container.json: stored',
      'attach-same-name-result.json: stored',
      'fixture-notes-attachment.md: stored',
      'result-notes-attachment.md: stored',
      'step-notes-attachment.md: stored',
    ])
    const finished = await request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
    expect(finished.ok(), `${REF}: the run finishes`).toBe(true)
  }
  let rows: { id: string; name?: string }[] = []
  await expect
    .poll(async () => (rows = await listed()).length, { message: `${REF}: the run lists its result`, timeout: 20_000 })
    .toBe(1)
  const result = rows.find((r) => r.name === RESULT_NAME)?.id
  expect(result, `${REF}: the result is listed by name`).toBeTruthy()
  console.log(`[attachmentsSameName] ${REF}: run ${run}, result ${result}; the notes' sha256: result ${manifest.notes.result!.slice(0, 8)}, step ${manifest.notes.step!.slice(0, 8)}, fixture ${manifest.notes.fixture!.slice(0, 8)} (the step's is not the first of the name by hash)`)
  return { run, result: result! }
}

let world: { run: string; result: string }

/** the composed report of the fixture's result, the result selected */
async function openReport(page: Page): Promise<Locator> {
  await page.goto(`/projects/${PROJECT}/testruns/${world.run}/report#${world.result}`)
  await appReady(page)
  const detail = page.getByTestId('composed-result-detail')
  await expect(detail).toBeVisible()
  return detail
}

/** a step's branch (the <details> of the step named name) under a scope */
const branch = (scope: Locator, name: string): Locator => scope.locator('[data-testid="step-branch"]', { hasText: name })

/** open a passed step's branch: it starts closed (the expand_failed_only policy) */
async function openBranch(locator: Locator): Promise<void> {
  if ((await locator.getAttribute('open')) === null) await locator.locator('summary.step-head').click()
}

/** the fonts in, the island's frame sized, the paint settled: the shot's own wait */
async function settle(row: Locator): Promise<void> {
  const page = row.page()
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(350)
}

/** the chip's markdown preview, read: the frame's text once the island drew
 *  (a NEUTRAL wait — some text in the frame — never the assertion's) and the
 *  paint settled. A STRING, so the soft assertion after the shot is judged
 *  at once: a soft expect on a locator retries in the background while the
 *  cell goes on, and the next leg's navigation ends it */
async function previewText(row: Locator): Promise<string> {
  const body = row.getByTestId('att-preview-md').frameLocator('iframe').locator('body')
  await expect(body, 'the markdown preview drew').toHaveText(/\S/, { timeout: 15_000 })
  await settle(row)
  return (await body.textContent()) ?? ''
}

/** open the chip and answer its preview's text */
async function openChip(row: Locator, chip: Locator): Promise<string> {
  await chip.click()
  await expect(row.getByTestId('att-preview-md'), 'the chip opens its preview').toBeVisible()
  return previewText(row)
}

test.use({ viewport: { width: 1440, height: 900 }, colorScheme: 'light', reducedMotion: 'reduce' })
test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      localStorage.setItem('testorama.theme', 'light')
    } catch {
      /* a sandboxed frame: no storage to set */
    }
  })
})
test.beforeAll(async ({ request }) => {
  world = await seed(request)
})

// EVERY LEG SHOOTS FIRST AND ASSERTS SOFT: on the base the cell reds on the
// assertions and still leaves every picture (the missing row and the missing
// origin ARE the before's), and reports each defect by name.
test('two attachments of one name each open their own file: the step\'s chip, the result\'s own row, the fixture\'s node and the Attachments tab', async ({ page, clean }) => {
  test.setTimeout(120_000)
  await openReport(page)

  // ── THE STEP'S CHIP, opened ──────────────────────────────────────────────
  const body = page.getByTestId('composed-steps')
  const step = branch(body, STEP_NAME)
  await openBranch(step)
  const stepChip = step.getByTestId('att-chip-markdown')
  await expect(stepChip, 'the step carries its chip').toBeVisible()
  let text = await openChip(step, stepChip)
  await shot(page, 'step-chip-1440-light')
  expect.soft(text, 'the step\'s chip opens the step\'s file').toContain(STEP_NOTE.trim())
  for (const other of [RESULT_NOTE, FIXTURE_NOTE]) expect.soft(text, 'never another file of the same name under the step').not.toContain(other.trim())
  await stepChip.click()

  // ── THE RESULT'S OWN ROW, opened (a row of the Test body after the last step) ──
  const ownRow = body.locator('.steps-body > ul.rows > li.row')
    .filter({ has: page.locator('[data-testid="att-chip-markdown"]') })
    .filter({ hasNot: page.locator('[data-testid="step-branch"]') })
  const own = (await ownRow.count()) === 1 ? await openChip(ownRow, ownRow.getByTestId('att-chip-markdown')) : ''
  await shot(page, 'result-row-chip-1440-light')
  expect.soft(await ownRow.count(), 'the Test body has one row of the result\'s own').toBe(1)
  expect.soft(own, 'the result\'s own row opens the result\'s file').toContain(RESULT_NOTE.trim())
  for (const other of [STEP_NOTE, FIXTURE_NOTE]) expect.soft(own, 'never another file of the same name in the result\'s row').not.toContain(other.trim())
  if ((await ownRow.count()) === 1) await ownRow.getByTestId('att-chip-markdown').click()
  clean('the Test body\'s chips')

  // ── THE FIXTURE'S NODE under Set up, opened ──────────────────────────────
  const setup = page.getByTestId('composed-setup')
  const setupHead = setup.locator('.steps-head')
  if ((await setupHead.getAttribute('aria-expanded')) !== 'true') await setupHead.click()
  const fixture = branch(setup, FIXTURE_NAME)
  await openBranch(fixture)
  const fixtureChip = fixture.getByTestId('att-chip-markdown')
  await expect(fixtureChip, 'the fixture carries its chip').toBeVisible()
  text = await openChip(fixture, fixtureChip)
  await shot(page, 'fixture-chip-1440-light')
  expect.soft(text, 'the fixture\'s node opens the fixture\'s file').toContain(FIXTURE_NOTE.trim())
  for (const other of [RESULT_NOTE, STEP_NOTE]) expect.soft(text, 'never another file of the same name under the fixture').not.toContain(other.trim())
  await fixtureChip.click()
  clean('Set up\'s chip')

  // ── THE ATTACHMENTS TAB: each once, under its origin ─────────────────────
  await page.getByTestId('detail-tab-attachments').click()
  const tab = page.getByTestId('composed-attachments')
  await expect(tab).toBeVisible()
  await expect(tab.locator('[data-testid="att-chip-markdown"]').first(), 'the tab lists its chips').toBeVisible()
  await page.waitForTimeout(350)
  await shot(page, 'attachments-tab-1440-light')
  expect.soft(await tab.locator('[data-testid="att-origin"]').allTextContents(), 'the list has three origins, in run order').toEqual(['Set up', 'Test body', 'Test result'])
  const tabChips = tab.locator('[data-testid="att-chip-markdown"]')
  expect.soft(await tabChips.count(), 'three chips, one per place').toBe(3)
  if ((await tabChips.count()) === 3) {
    text = await openChip(tab, tabChips.nth(2))
    expect.soft(text, 'the Test result\'s chip opens the result\'s file').toContain(RESULT_NOTE.trim())
  }
  clean('the Attachments tab')

  // ── 390: the step's chip, opened ─────────────────────────────────────────
  await page.setViewportSize({ width: 390, height: 844 })
  await openReport(page)
  const narrowStep = branch(page.getByTestId('composed-steps'), STEP_NAME)
  await openBranch(narrowStep)
  text = await openChip(narrowStep, narrowStep.getByTestId('att-chip-markdown'))
  await shot(page, 'step-chip-390-light')
  expect.soft(text, 'at 390 the step\'s chip opens the step\'s file').toContain(STEP_NOTE.trim())
  clean('the step\'s chip at 390')
})
