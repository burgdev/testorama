/**
 * attachmentReadFailure.e2e.ts — the arrival INSIDE the condition (openspec
 * fix-attachment-read-failure-distinction, W2; A18's cheap form, the evidence
 * pair's recipe): the app's attachment chip's line on the composed report, and
 * the Awesome mount's notice, while the server's answer to the attachment's
 * read is a FAILURE — read on arrival, shot before the assertions.
 *
 * THE STAGED ANSWER by one variable, TOR_JOURNEY_ATTACHMENT_ANSWER (the
 * error-copy-by-kind precedent's staging: a routed answer carried VERBATIM,
 * the server's own bytes as the Go cells record them on each tree):
 *   slow         the one error writer's read answer, 503 storage-slow with
 *                Retry-After (C2's bytes, on the tip) — the chip's line names
 *                the storage that did not answer; the mount's notice is the
 *                fetch guard's FAILED copy
 *   placeholder  the placeholder 404 report-attachment-unavailable (the bytes
 *                the hole's run recorded on the base: the base's own answer to
 *                a storage that did not answer) — the line reads "pruned or
 *                missing"; the notice is the guard's refused copy
 *   cold         the one error writer's answer for the cold storage away, 503
 *                storage-cold-unavailable without Retry-After (openspec
 *                fix-cold-read-503, R3; the Go cells' record on the tip) — the
 *                chip's line says the cold storage is not available; the
 *                mount's notice is the failed copy
 *   internal     the opaque 500 the base answered to the same reads before that
 *                cure (the record on the base, task 1.1: one correlation id,
 *                verbatim) — the line reads the server's correlation sentence
 *   unset        slow
 * ONE committed cell shoots both sides of a pair: the client is identical on
 * both trees, so the routed answer differs, never the build. Each run logs the
 * variable's value and the sha256 of the bytes it staged. fix-cold-read-503's
 * pair (lot 1): the before at the base with `internal`, the after at the tip
 * with `cold`.
 *
 * W2 (fix-cold-read-503, the web-ui-reports letter's scenario "The app's
 * attachment view while the cold storage is away"): the third test stages the
 * cold 503 ITSELF, whatever the variable says — the line on arrival, exact, as
 * an alert, Retry visible, shot before the assertions; then the answer is
 * withdrawn and Retry shows the file. Green on the base too (no client code
 * change): its proof is the mutants (the line made a literal; Retry hidden for
 * a 503).
 *
 * W3 (fix-cold-read-503, lot 2: a run file's row in the app): the fourth test
 * stages BOTH answers of the run file's read ITSELF, whatever the variable
 * says, on a run of its own with one global file (created through the public
 * API and hidden at the end): under the route's 404 (the base's recorded
 * bytes: what the base answered with the cold storage away, and what a file
 * that is gone still answers) the row shows the 404's words and no Retry;
 * under the cold 503 it shows the line and Retry, and Retry shows the file.
 * Each arrival is shot before its assertions. Green on the base too (no
 * client code change): its proof is the mutants (the line made a literal;
 * Retry hidden for a 503; Retry offered for a 404). The pair of lot 2 is
 * this one cell on both builds: the before is the base's `run-file-row-gone`
 * arrival, the after the tip's `run-file-row-cold`.
 *
 * THE GUARD: the staged answer is a failure by the guard's law (>= 400), so the
 * cell reads the guard's live list BY NAME (fetchFailures carries the staged
 * status on the attachment's road) and retires it after the read; `clean` is
 * never used for it (the journey-battery letter, "A cell's own staged answer is
 * read by name, never exempted").
 *
 * THE FIXTURE: journey-html#2's log.html (seed-journey.sh; no seed change), a
 * failed result: the composed report opens its chip, the Awesome mount its
 * attachment row. The shots land in the test's output dir, and — when
 * TOR_JOURNEY_SHOTS_DIR is set (the lane's capture script, the pair) — under
 * that directory by a stable name.
 */
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'
import type { Locator, Page } from '@playwright/test'
import { test, expect, appReady, expandGroup } from './helpers'
import { axeClean } from './falseFactsWorld'

const REF = 'journey-html#2'
const RESULT_NAME = 'html/ansi-log'
const ATTACHMENT_NAME = 'log.html'
const LINE = 'Failed to load attachment: '
const SLOW_MESSAGE = 'the object storage did not answer within its budget (server); the request was not served'
const PLACEHOLDER_MESSAGE = 'the attachment blob is pruned or missing from storage'
/** fix-cold-read-503, R3: the writer's message for the cold storage away */
const COLD_MESSAGE = 'the cold storage that holds older files is not available right now; the request was not served'
/** the base's opaque 500 to the same reads (one correlation id, as recorded) */
const INTERNAL_MESSAGE = 'internal error; quote correlation id 55a6d67bead1 when reporting this'

/** the mount's notice (the fetch guard's two copies, as the shell writes them) */
const NOTICE = 'tor-trace-notice'
const REFUSED_TITLE = 'This attachment is not available right now'
/** the refused copy as the landed shell writes it: over-broad once this change lands (the QUEUED fold narrows it: not this change's) */
const REFUSED_TEXT = "The instance's storage did not give this attachment's file: it was removed, or the storage did not answer. Nothing was saved. Reload the page and try again. If the file was removed, the report then shows it as not found; for a finished test run this can take up to five minutes. To get it back, upload it again, or ask the test run's owner to upload it."
const FAILED_TITLE = 'This attachment could not be loaded'
const FAILED_TEXT = 'Nothing was saved. Try again; if it still fails, ask the test run\'s owner for the file.'
/** the vendored attachment row's download button (the vendored package's test id) */
const ATTACHMENT_ROW = 'test-result-attachment'
const ROW_DOWNLOAD = 'attachment-download-button'
/** the settle a press waits for a `download` event: the guard saves nothing, the wait ends without one */
const DOWNLOAD_SETTLE_MS = 3_000

/** the server's answers, VERBATIM (the Go cells' records: 4-1-c2-green.run1.log on the tip; hole-on-base.log on the base; fix-cold-read-503: coldBody on the tip, the 500 of 1-1-base-s1-s7.log on the base) */
const ANSWERS = {
  slow: {
    status: 503,
    contentType: 'application/json; charset=utf-8',
    headers: { 'cache-control': 'no-store', 'retry-after': '2' },
    body: '{"status":503,"error":"storage-slow","message":"' + SLOW_MESSAGE + '","guidance":"retry shortly with the same request (uploads are idempotent); the testo CLI waits the Retry-After automatically"}\n',
    line: LINE + SLOW_MESSAGE,
    notice: 'failed' as const,
  },
  placeholder: {
    status: 404,
    contentType: 'application/json; charset=utf-8',
    headers: { 'cache-control': 'no-store' },
    body: '{"error":"report-attachment-unavailable","guidance":"report data references it as a placeholder (missed); retention removed the underlying object","message":"' + PLACEHOLDER_MESSAGE + '","status":404}\n',
    line: LINE + PLACEHOLDER_MESSAGE,
    notice: 'refused' as const,
  },
  cold: {
    status: 503,
    contentType: 'application/json; charset=utf-8',
    headers: { 'cache-control': 'no-store' },
    body: '{"status":503,"error":"storage-cold-unavailable","message":"' + COLD_MESSAGE + '","guidance":"try again once it is back; if this lasts, tell whoever runs this Testorama: the cold storage is unset, not mounted or wrong"}\n',
    line: LINE + COLD_MESSAGE,
    notice: 'failed' as const,
  },
  internal: {
    status: 500,
    contentType: 'application/json; charset=utf-8',
    headers: { 'cache-control': 'no-store' },
    body: '{"status":500,"error":"internal","message":"' + INTERNAL_MESSAGE + '"}\n',
    line: LINE + INTERNAL_MESSAGE,
    notice: 'failed' as const,
  },
}

/** the run file's own 404 (fix-cold-read-503, lot 2; the Go cells' record on the base, task 2.1: 182
 * bytes, sha256 da4db821…): the base's answer to a run file with the cold storage away, and the
 * answer of a file that is gone on both trees */
const RUN_GONE_MESSAGE = 'the run attachment blob is pruned or missing from storage'
const RUN_GONE: Answer = {
  status: 404,
  contentType: 'application/json; charset=utf-8',
  headers: { 'cache-control': 'no-store' },
  body: '{"status":404,"error":"run-artifact-unavailable","message":"' + RUN_GONE_MESSAGE + '","guidance":"retention may have removed the underlying object"}\n',
  line: LINE + RUN_GONE_MESSAGE,
  notice: 'refused',
}

/** every OTHER kind's message: a line is told apart by the server's words alone */
const othersOf = (answer: Answer): string[] => (Object.keys(ANSWERS) as AnswerKind[]).filter((k) => ANSWERS[k] !== answer).map((k) => ANSWERS[k].line.slice(LINE.length))

const sha256 = (s: string): string => createHash('sha256').update(s, 'utf8').digest('hex')

type Answer = (typeof ANSWERS)[keyof typeof ANSWERS]
type AnswerKind = keyof typeof ANSWERS

/** the staged answer of this run: the variable's value (slow, placeholder, cold or internal; unset: slow), logged with its bytes' sha256 */
function stagedAnswer(): { which: AnswerKind; answer: Answer } {
  const raw = process.env.TOR_JOURNEY_ATTACHMENT_ANSWER
  const which = (['placeholder', 'cold', 'internal'] as AnswerKind[]).find((k) => k === raw) ?? 'slow'
  const answer = ANSWERS[which]
  console.log(`[attachmentReadFailure] TOR_JOURNEY_ATTACHMENT_ANSWER=${raw ?? '(unset: slow)'} → ${which}: status ${answer.status}, body ${answer.body.length} bytes, sha256 ${sha256(answer.body)}`)
  return { which, answer }
}

/** the run of the fixture by its ref link on the Test runs list, and the attachment's hash through the API */
async function fixture(page: Page): Promise<{ run: string; result: string; hash: string }> {
  await page.goto('/projects/demo/testruns')
  await appReady(page)
  const link = page.locator('a.ref', { hasText: REF })
  await expect(link, `${REF} is seeded`).toBeVisible()
  const href = (await link.getAttribute('href')) ?? ''
  const run = /\/testruns\/([^/?#]+)/.exec(href)?.[1] ?? ''
  if (!run) throw new Error(`the ref link's href names no testrun: ${href}`)
  const results = ((await (await page.request.get(`/api/v1/projects/demo/testruns/${run}/results?limit=50`)).json()) as { data?: Array<{ id: string; status: string }> }).data ?? []
  const result = results.find((r) => r.status === 'failed')
  if (!result) throw new Error(`${REF} holds no failed result`)
  const items = ((await (await page.request.get(`/api/v1/projects/demo/testruns/${run}/results/${result.id}/attachments`)).json()) as { data?: Array<{ name: string; hash: string }> }).data ?? []
  const hash = items.find((it) => it.name === ATTACHMENT_NAME)?.hash
  if (!hash) throw new Error(`${REF}'s failed result carries no ${ATTACHMENT_NAME}`)
  return { run, result: result.id, hash }
}

/** the attachment's road as both readers spell it (the chip's fetch: the per-result mount; the vendored download: `<id><ext>?attachment`) */
const onAttachmentRoad = (hash: string) => (url: URL): boolean => url.pathname.includes(`/data/attachments/${hash}`)

/** the guard's list line for the attachment's road */
const roadLine = (hash: string) => (entry: string): boolean => /^\d{3} [A-Z]+ (\S+)$/.test(entry) && entry.includes(`/data/attachments/${hash}`)

/** stage the answer on the page; retire it after the read */
async function stage(page: Page, hash: string, answer: Answer): Promise<void> {
  await page.route(onAttachmentRoad(hash), (route) =>
    route.fulfill({ status: answer.status, contentType: answer.contentType, headers: answer.headers, body: answer.body }),
  )
}

/** read the guard's live list BY NAME: the staged answer's lines, and nothing else; retire the list
 * (`road`: the report attachment's, unless the cell names another read's) */
function retire(fetchFailures: string[], hash: string, answer: Answer, where: string, road = roadLine(hash)): void {
  const staged = fetchFailures.filter(road)
  expect(fetchFailures.filter((f) => !road(f)), `${where}: nothing else failed`).toEqual([])
  expect(staged.length, `${where}: the guard recorded the staged answer on the attachment's road`).toBeGreaterThan(0)
  for (const entry of staged) expect(entry, `${where}: the record names the staged status`).toMatch(new RegExp(`^${answer.status} GET `))
  fetchFailures.length = 0
}

/** the shot of the arrival, by a stable name when the lane's capture script names its directory;
 * axe after every shot (serious and critical: zero), its result logged with the shot's name */
async function shot(page: Page, name: string): Promise<void> {
  const opts = { path: test.info().outputPath(`${name}.png`), fullPage: true, animations: 'disabled' as const }
  await page.screenshot(opts)
  const dir = process.env.TOR_JOURNEY_SHOTS_DIR
  if (dir) await page.screenshot({ ...opts, path: `${dir}/${name}.png` })
  await axeClean(page, `after the shot ${name}`)
  console.log(`[attachmentReadFailure] axe: clean (serious and critical zero) after ${name}`)
}

/** the computed contrast ratio of a text element's colour over its nearest opaque background,
 * logged with the shot (the data chooses no colour on this surface: the failed state's tokens do;
 * the number is the UI review's to read) */
async function textRatio(locator: Locator, where: string): Promise<void> {
  const ratio = await locator.evaluate((el) => {
    const lum = (c: string): number => {
      const [r, g, b] = c.match(/\d+(\.\d+)?/g)!.slice(0, 3).map(Number)
      const f = (v: number): number => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      }
      return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
    }
    const color = getComputedStyle(el).color
    let bg = 'rgb(255, 255, 255)'
    for (let node: Element | null = el; node; node = node.parentElement) {
      const c = getComputedStyle(node).backgroundColor
      if (c && !c.endsWith('0)') && c !== 'transparent') {
        bg = c
        break
      }
    }
    const [l1, l2] = [lum(color), lum(bg)].sort((a, b) => b - a)
    return { color, bg, ratio: (l1 + 0.05) / (l2 + 0.05) }
  })
  console.log(`[attachmentReadFailure] ${where}: the line's computed ratio ${ratio.ratio.toFixed(2)}:1 (color ${ratio.color} over ${ratio.bg})`)
  expect(ratio.ratio, `${where}: the line's text contrast`).toBeGreaterThanOrEqual(4.5)
}

test.use({ viewport: { width: 1440, height: 900 }, colorScheme: 'light', reducedMotion: 'reduce' })
test.beforeEach(async ({ page }) => {
  // the theme, light; a sandboxed frame (the html preview's, no allow-same-origin) has no storage: the init script runs there too, and must not pageerror
  await page.addInitScript(() => {
    try {
      localStorage.setItem('testorama.theme', 'light')
    } catch {
      /* a sandboxed frame: no storage to set */
    }
  })
})

test('the attachment chip\'s line by kind, on arrival (the composed report; the staged answer by TOR_JOURNEY_ATTACHMENT_ANSWER)', async ({ page, fetchFailures }) => {
  const { which, answer } = stagedAnswer()
  const { hash } = await fixture(page)
  await stage(page, hash, answer)

  // the composed report: the fixture's failed result, its Attachments tab, the chip expanded
  await page.locator('a.ref', { hasText: REF }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()
  await expandGroup(page, 'Journey / Html')
  const leaf = page.locator(`[data-testid="tree-node-${RESULT_NAME}"]`)
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  const chip = page.getByTestId('att-chip-html')
  await expect(chip).toContainText(ATTACHMENT_NAME)
  await chip.click()

  // THE ARRIVAL, inside the condition: the line waited for, shot BEFORE the assertions
  const line = page.getByTestId('att-preview-html').locator('.att-text-err')
  await line.waitFor({ state: 'visible', timeout: 10_000 })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(350)
  await shot(page, `attachment-read-chip-${which}-1440-light`)
  await textRatio(line, `the chip (${which})`)

  // the standing line over the server's message by kind, exact; never the other kind's words
  await expect(line, 'the arrival: the chip\'s line inside the condition').toHaveText(answer.line)
  for (const other of othersOf(answer)) await expect(line, 'the kinds are told apart by the server\'s words alone').not.toContainText(other)
  await expect(line, 'the failed load is an alert').toHaveAttribute('role', 'alert')
  await expect(page.getByTestId('att-preview-html').locator('iframe.att-html-frame'), 'never a blank frame: no render under a failed load').toHaveCount(0)

  // the guard's live list, read by name; the staged answer retired after the read
  retire(fetchFailures, hash, answer, `the chip (${which})`)
  await page.unrouteAll({ behavior: 'ignoreErrors' })
})

// W2 (openspec fix-cold-read-503): the cold 503 staged by the cell ITSELF, whatever
// TOR_JOURNEY_ATTACHMENT_ANSWER says — the composed report's chip: the line on
// arrival, exact, as an alert, Retry visible (the shot before the assertions);
// then the answer withdrawn and Retry shows the file. The guard's live list is
// read by name and the staged answer retired after the read; the retry's own
// read is a 200. Mutants: the line made a literal (reds the exact line); Retry
// hidden for a 503 (reds the Retry legs).
test('the chip\'s line while the cold storage is away (W2): the 503 staged by the cell, the line exact as an alert, Retry visible; the answer withdrawn, Retry shows the file', async ({ page, fetchFailures }) => {
  const answer = ANSWERS.cold
  const { hash } = await fixture(page)
  await stage(page, hash, answer)

  // the composed report: the fixture's failed result, its Attachments tab, the chip expanded
  await page.locator('a.ref', { hasText: REF }).click()
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await page.getByTestId('tree-group-by').click()
  await page.getByTestId('tree-group-suite').click()
  await expandGroup(page, 'Journey / Html')
  const leaf = page.locator(`[data-testid="tree-node-${RESULT_NAME}"]`)
  await expect(leaf).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('composed-result-detail')).toBeVisible()
  const chip = page.getByTestId('att-chip-html')
  await expect(chip).toContainText(ATTACHMENT_NAME)
  await chip.click()

  // THE ARRIVAL, inside the condition: the line waited for, the Retry with it, shot BEFORE the assertions
  const line = page.getByTestId('att-preview-html').locator('.att-text-err')
  await line.waitFor({ state: 'visible', timeout: 10_000 })
  const retry = page.getByTestId('att-retry')
  await expect(retry, 'Retry is visible on arrival').toBeVisible()
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(350)
  await shot(page, 'attachment-read-chip-cold-retry-1440-light')
  await textRatio(line, 'W2 (cold)')

  await expect(line, 'W2: the line on arrival is exact').toHaveText(answer.line)
  await expect(line, 'W2: the failed load is an alert').toHaveAttribute('role', 'alert')
  await expect(page.getByTestId('att-preview-html').locator('iframe.att-html-frame'), 'never a blank frame: no render under the failed load').toHaveCount(0)

  // the guard's live list, read by name; the staged answer retired after the read
  retire(fetchFailures, hash, answer, 'W2 (cold)')
  // THE ANSWER WITHDRAWN: the storage is back; Retry asks again and the file shows
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await retry.click()
  await expect(line, 'the line is gone once the file answered').toHaveCount(0)
  const frame = page.getByTestId('att-preview-html').locator('iframe.att-html-frame')
  await expect(frame, 'Retry shows the file').toBeVisible()
  await page.waitForTimeout(350)
  await shot(page, 'attachment-read-chip-cold-retried-1440-light')
  expect(fetchFailures, 'the retry\'s own read answered 200: nothing else failed').toEqual([])
})

/** W3's own run (never a seeded one, whose badges other journeys count): one passing result (a
 * resultless run synthesizes no report) and one global file, finished; the caller hides it */
async function ownRunWithAFile(page: Page): Promise<{ run: string; file: string; text: string }> {
  const nonce = Date.now().toString(36)
  const now = Date.now()
  const made = await page.request.post('/api/v1/projects/demo/testruns', { data: { external_ref: `journey-run-file-read#${nonce}`, title: 'Journey run file read' } })
  expect(made.ok(), 'the cell creates its own testrun').toBe(true)
  const run = ((await made.json()) as { id?: string }).id ?? ''
  const posted = await page.request.post(`/api/v1/projects/demo/testruns/${run}/results`, {
    data: [{ uuid: `journey-run-file-read-${nonce}`, name: 'runfile/pass', fullName: 'com.journey.runfile.RunFileTest.pass', status: 'passed', stage: 'finished', start: now, stop: now + 400 }],
  })
  expect(posted.ok(), 'the cell posts one passing result').toBe(true)
  const text = `run file log ${nonce}`
  const upload = await page.request.post(`/api/v1/projects/demo/testruns/${run}/artifacts`, {
    multipart: { file: { name: 'ci-log.txt', mimeType: 'text/plain', buffer: Buffer.from(`${text}\n`) } },
  })
  expect(upload.ok(), 'the cell posts a global file').toBe(true)
  const finished = await page.request.post(`/api/v1/projects/demo/testruns/${run}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), 'the cell finishes its run').toBe(true)
  const list = ((await (await page.request.get(`/api/v1/projects/demo/testruns/${run}/artifacts`)).json()) as { data?: { artifacts?: { id: string; kind: string }[] } }).data?.artifacts ?? []
  const file = list.find((a) => a.kind === 'attachment')?.id ?? ''
  expect(file, 'the run lists its file').toBeTruthy()
  return { run, file, text }
}

// W3 (openspec fix-cold-read-503, lot 2): a run file's row on the report under
// each answer of its read, both staged by the cell ITSELF — the route's 404
// (its words, no Retry), then the cold 503 (the line, Retry; the answer
// withdrawn, Retry shows the file). Each arrival shot before the assertions.
// Mutants: the line made a literal; Retry hidden for a 503 (reds the cold
// half); Retry offered for a 404 (reds the gone half).
test('a run file\'s row by the answer of its read (W3): the 404\'s words and no Retry; the cold 503\'s line with Retry, and Retry shows the file', async ({ page, fetchFailures }) => {
  const own = await ownRunWithAFile(page)
  try {
    const onFileRoad = (url: URL): boolean => url.pathname.endsWith(`/artifacts/${own.file}`)
    const road = (entry: string): boolean => /^\d{3} [A-Z]+ (\S+)$/.test(entry) && entry.includes(`/artifacts/${own.file}`)
    const stageFile = async (answer: Answer): Promise<void> => {
      console.log(`[attachmentReadFailure] W3 stages: status ${answer.status}, body ${answer.body.length} bytes, sha256 ${sha256(answer.body)}`)
      await page.route(onFileRoad, (route) => route.fulfill({ status: answer.status, contentType: answer.contentType, headers: answer.headers, body: answer.body }))
    }
    const preview = page.getByTestId('run-attachment-preview')
    const line = preview.locator('.att-text-err')
    const retry = preview.getByTestId('att-retry')
    /** the arrival INSIDE the condition: the line waited for, shot before any assertion */
    const arrive = async (name: string): Promise<void> => {
      await line.waitFor({ state: 'visible', timeout: 10_000 })
      await expect(page.getByTestId(`run-global-row-${own.file}`), 'the row is the picked one').toHaveAttribute('aria-pressed', 'true')
      await page.evaluate(() => document.fonts.ready)
      await page.waitForTimeout(350)
      await shot(page, name)
      await textRatio(line, `W3 (${name})`)
    }

    // THE FILE GONE (and, before the cure, the cold storage away): the 404
    await stageFile(RUN_GONE)
    await page.goto(`/projects/demo/testruns/${own.run}/report#tab=attachments&pick=${own.file}`)
    await appReady(page)
    await arrive('run-file-row-gone-1440-light')
    await expect(line, 'W3: the 404\'s words, exact').toHaveText(RUN_GONE.line)
    await expect(line, 'W3: the failed load is an alert').toHaveAttribute('role', 'alert')
    await expect(retry, 'W3: no Retry under the 404 (asking again cannot help)').toHaveCount(0)
    retire(fetchFailures, own.file, RUN_GONE, 'W3 (the 404)', road)
    await page.unrouteAll({ behavior: 'ignoreErrors' })

    // THE COLD STORAGE AWAY: the 503
    await stageFile(ANSWERS.cold)
    await page.reload()
    await appReady(page)
    await arrive('run-file-row-cold-1440-light')
    await expect(line, 'W3: the cold storage\'s line, exact').toHaveText(ANSWERS.cold.line)
    await expect(line, 'W3: the failed load is an alert').toHaveAttribute('role', 'alert')
    await expect(retry, 'W3: Retry is offered under the 503').toBeVisible()
    retire(fetchFailures, own.file, ANSWERS.cold, 'W3 (the cold 503)', road)

    // THE ANSWER WITHDRAWN: the storage is back; Retry asks again and the file shows
    await page.unrouteAll({ behavior: 'ignoreErrors' })
    await retry.click()
    await expect(line, 'the line is gone once the file answered').toHaveCount(0)
    await expect(preview, 'Retry shows the file').toContainText(own.text)
    await page.waitForTimeout(350)
    await shot(page, 'run-file-row-cold-retried-1440-light')
    expect(fetchFailures, 'the retry\'s own read answered 200: nothing else failed').toEqual([])
  } finally {
    await page.request.post(`/api/v1/projects/demo/testruns/${own.run}/hide`, { data: { reason: 'journey run file read: hidden at the end' }, timeout: 5_000 })
  }
})

test('the Awesome mount\'s notice under the routed answer (by TOR_JOURNEY_ATTACHMENT_ANSWER): the failed copy under the 503, the refused copy under the placeholder; no file saved', async ({ page, fetchFailures }) => {
  const { which, answer } = stagedAnswer()
  const { run, hash } = await fixture(page)
  await stage(page, hash, answer)

  // the Awesome mount: the fixture's result, its attachments tab, the row's download
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(), 'the Awesome viewer boots').toBeVisible({ timeout: 15_000 })
  const leafOf = page.locator('[data-testid="tree-leaf"]', { hasText: RESULT_NAME })
  for (let round = 0; round < 5 && (await leafOf.count()) === 0; round++) {
    for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) await arrow.click({ timeout: 1_000 }).catch(() => undefined)
  }
  await leafOf.click()
  await page.getByTestId('test-result-tab-attachments').click()
  const row: Locator = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: ATTACHMENT_NAME })
  await expect(row).toBeVisible()
  await row.scrollIntoViewIfNeeded()
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))
  const started = page.waitForEvent('download', { timeout: DOWNLOAD_SETTLE_MS }).catch(() => null)
  await row.getByTestId(ROW_DOWNLOAD).click()

  // THE ARRIVAL, inside the condition: the notice waited for, shot BEFORE the assertions
  const notice = page.getByTestId(NOTICE)
  await notice.waitFor({ state: 'visible', timeout: 5_000 })
  await page.waitForTimeout(350)
  await shot(page, `attachment-read-mount-notice-${which}-1440-light`)

  // the fetch guard's copy by kind: the 503 is the FAILED copy, the placeholder the refused one
  await expect(notice, 'the notice is a modal alert dialog').toHaveAttribute('role', 'alertdialog')
  await expect(notice, 'the refused state').toHaveClass(/(?:^|\s)is-refused(?:\s|$)/)
  const [variant, title, text] = answer.notice === 'failed' ? ['failed', FAILED_TITLE, FAILED_TEXT] : ['refused', REFUSED_TITLE, REFUSED_TEXT]
  if (answer.notice === 'failed') await expect(notice, 'the failed variant carries its class').toHaveClass(/is-refused-failed/)
  else await expect(notice, 'the placeholder is the refused copy, never the failed one').not.toHaveClass(/is-refused-failed/)
  await expect(notice.locator(`[data-notice-copy="${variant}-title"]`), `the ${variant} title shows, verbatim`).toHaveText(title)
  await expect(notice.locator(`[data-notice-copy="${variant}-text"]`), `the ${variant} text shows, verbatim`).toHaveText(text)
  const other = answer.notice === 'failed' ? 'refused' : 'failed'
  await expect(notice.locator(`[data-notice-copy="${other}-title"]`), `the ${other} copy is hidden`).toBeHidden()

  // no file saved (the base without the guard saved the error's body as the file)
  const d = await started
  if (d) {
    const p = await d.path()
    const bytes = p ? readFileSync(p) : Buffer.alloc(0)
    console.log(`THE HARM'S RECORD — a file was saved: ${JSON.stringify({ name: d.suggestedFilename(), bytes: bytes.length, sha256: sha256(bytes.toString('utf8')) })}`)
  }
  expect(downloads, 'NO download: the guard refused the answer, nothing was saved').toEqual([])

  // the guard's live list, read by name; the staged answer retired after the read
  retire(fetchFailures, hash, answer, `the mount (${which})`)
  await page.unrouteAll({ behavior: 'ignoreErrors' })
})
