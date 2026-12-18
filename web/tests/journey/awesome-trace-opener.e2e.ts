/**
 * The Awesome mount's trace opener (openspec fix-awesome-trace-popup — the
 * pins P10, P11 and P2; and, since its hardening fix-popup-guard-hardening,
 * P7, P8, P9 and P12 in the cell `guard-reads-what-the-call-names`): the
 * shell's own open guard, read by BEHAVIOUR on the standalone mount against
 * the cell's own journey-trace#1 fixture (made here, idempotent by ref, in a
 * dedicated project).
 *
 * THE LAW: the embedded report SHALL NOT, by an action of its own, hand an
 * attachment's bytes to a page outside the instance's origin. The vendored
 * viewer's trace action (any attachment typed
 * application/vnd.allure.playwright-trace) calls window.open("", "_blank"),
 * writes a loader into the blank window, navigates it to
 * trace.playwright.dev 750 ms later and posts the attachment's blob 1750 ms
 * after that. Under the guard the first call returns null and the viewer
 * shows its OWN popup-blocked dialog; nothing opens, nothing leaves.
 *
 * THE COUNTER is context-wide and counts at initiation (`context.on
 * ('request')`): every request to another http(s) origin than the mount's,
 * whatever its fate. A popup is a new page — a page-scoped listener reads
 * none of its requests (measured on the base: 0 against the host's 15), the
 * blind counter M4 names — so EVERY cell proves the counter live first with
 * a control that must be counted (the standing witness), then resets it.
 * An opaque origin (data:, about:) never leaves the box and is not counted.
 *
 * THE HOST STAYS IN THE BOX: every request to trace.playwright.dev is
 * fulfilled by a stub through the context's route — the counter still
 * counts it at its initiation, so a removed or holed guard reds here
 * exactly as it would live, while no run of this battery (and no mutant run
 * of it) fetches the real host. The stub answers the host AS THE GUARD NAMES
 * IT (after normalization: the case folded, the trailing dots and
 * percent-encoded dots stripped), so a mutant run's request to
 * `trace.playwright.dev.` is stubbed too.
 *
 * THE MUTANTS (the change's §6), each red by its named leg:
 *   M1 the guard removed, M2 empty-destination opens allowed → the trace
 *      click opens a popup (the loader, then the host's requests counted);
 *   M3 every open refused → the positive leg (a same-origin open returns
 *      null and no popup) — the links cell cannot see it, its issue link
 *      being an anchor, which the guard never touches;
 *   M4 the counter moved to page scope → the witnesses read 0 and red first;
 *   M6 the host check dropped → the explicit-host case returns a window;
 *   M2b the about: refusal narrowed to the bare about:blank → the
 *      blank-window case (about:blank?x) returns a window.
 * P11 (the download) is a regression guard: no mutant of the change reds it.
 *
 * THE HARDENING (openspec fix-popup-guard-hardening), the cell
 * `guard-reads-what-the-call-names`: the guard reads what the CALL names.
 * The host after normalization — the URL parser KEEPS a trailing dot
 * (`trace.playwright.dev.`), decodes a percent-encoded dot under https and
 * leaves an opaque host's case alone; the destination's string value, once
 * — a boxed empty string and an empty array are empty, `undefined` and
 * `null` are absent, a conversion that throws THROWS to the caller (the
 * native's own); and document.open BY ARGUMENT COUNT — three or more
 * arguments are the window-open form, read by the same rule, fewer the
 * browser's own classic form (in a window to the mount's own document,
 * where the shell boots again and the guard with it, witnessed first). A
 * same-origin window.open and a three-argument document.open are read LIVE
 * before the nulls: a context that blocked popups would make every
 * `=== null` the browser's, not the guard's. Its mutants, each red by its
 * named leg:
 *   M7 the normalization removed → the dotted and the percent-dotted host
 *      open; M7b the lower-casing removed → the upper-case opaque host
 *      returns a window;
 *   M8 the empty test back on the raw value → the boxed string and the
 *      empty array open, the throw comes back as null; M8b the conversion
 *      inside the try → the throw comes back as null; M8c the absent test
 *      dropped → a blank window and a same-origin page open;
 *   M9 the document.open wrap removed → the window-open form opens; M9b
 *      the wrap keyed on every call → document.open() returns null in the
 *      window to the mount's own document; M9c the wrap keyed on three
 *      exactly → the four-argument call opens.
 */
import type { BrowserContext, Locator, Page } from '@playwright/test'
import { test, expect } from './helpers'
import { storedZip } from './storedZip'

/** THE FIXTURE: journey-trace#1 in its own DEDICATED project, made by the
 *  cell itself (idempotent by external_ref — the audit-cells pills
 *  fixture's precedent), never by seed-journey.sh and never in demo. Measured:
 *  a seeded run moves the visual suite's committed key views whichever
 *  project it lives in (in demo: the `runs` list's first row and the demo
 *  card's run count; in a new project: a card on `projects-overview`) and
 *  every other journey's newest-first listing window; a fixture the cell
 *  makes lives outside the clean seed the baselines are taken on. */
const REF = 'journey-trace#1'
const PROJECT = 'journey-trace'
const RESULT_NAME = 'trace/opener'
/** the trace stub: a real (stored) two-entry zip, its bytes stable across
 *  runs — nothing of it may ever leave the box */
const TRACE_ZIP = storedZip({ 'trace.trace': '{"trace":"journey-trace-stub"}\n', 'trace.network': '[]\n' })
/** the loopback port that refuses: nothing leaves the box, and a request to
 *  it is counted at its initiation — the witness's and the links cell's URL */
const REFUSED = 'http://127.0.0.1:1'
/** the issue link's URL: the refusing loopback port — the links cell's popup goes to it */
const ISSUE_URL = `${REFUSED}/issue/TRC-1`
/** the viewer's own tooltip texts (the actions carry no test id and no
 *  accessible name: design §5 — located by the tooltip read on hover, never
 *  by their place in the row) */
const TOOLTIP_TRACE = 'Open Playwright Trace'
const TOOLTIP_DOWNLOAD = 'Download attachment'
/** the opener's own delays: the loader (750 ms), then the host and the
 *  handoff (1750 ms) — the zero-read waits past both, with a margin */
const OPENER_DELAYS_MS = 750 + 1750 + 500

/** the trace opener's hand-off target, as the guard names it: the URL
 *  parser's hostname, lower-cased, its trailing dots and percent-encoded
 *  dots stripped — the stub answers every spelling of the host */
const HOST = 'trace.playwright.dev'

function namesHost(u: string | URL): boolean {
  try {
    return new URL(String(u)).hostname.toLowerCase().replace(/(?:\.|%2e)+$/, '') === HOST
  } catch {
    return false
  }
}

/** the stub every request to the host is answered with (nothing leaves the box) */
const HOST_STUB = '<!doctype html><html><head><meta charset="utf-8"><title>stub host</title></head><body>stub</body></html>'

async function stubHost(context: BrowserContext): Promise<void> {
  await context.route(
    (u) => namesHost(u),
    (route) => route.fulfill({ status: 200, contentType: 'text/html; charset=utf-8', body: HOST_STUB }),
  )
}

/** THE COUNTER: context-wide, at initiation, every request to another
 *  http(s) origin than the mount's — the live list the cells read. The
 *  mount's origin is bound once the mount is open (`bindMount`); before
 *  that every http(s) request counts (the witness's loopback one). */
interface Counter {
  left: string[]
  bindMount: (origin: string) => void
}

function offOriginCounter(context: BrowserContext): Counter {
  const left: string[] = []
  let mountOrigin = ''
  const originOf = (u: string): string => {
    try {
      return new URL(u).origin
    } catch {
      return ''
    }
  }
  context.on('request', (r) => {
    const o = originOf(r.url())
    if (o && o !== 'null' && o !== mountOrigin) left.push(`${r.method()} ${r.url()}`)
  })
  return { left, bindMount: (o) => void (mountOrigin = o) }
}

/** THE STANDING WITNESS (every run, first): a control document with no
 *  guard opens a popup to the loopback port that refuses; the counter MUST
 *  count its request — a blind counter (M4) reds here before the cell reads
 *  the mount — and is reset afterwards. */
async function witnessCounterLive(context: BrowserContext, counter: Counter): Promise<void> {
  const control = await context.newPage()
  await control.setContent(`<!doctype html><html><body><a id="ctl" href="${REFUSED}/witness" target="_blank">control</a></body></html>`)
  const opened = context.waitForEvent('page')
  await control.click('#ctl')
  const popup = await opened
  await expect
    .poll(() => counter.left.filter((u) => u.includes(REFUSED)).length, "THE WITNESS: the context-wide counter counts the control popup's request to the refusing loopback port")
    .toBeGreaterThanOrEqual(1)
  await popup.close()
  await control.close()
  counter.left.length = 0
}

/** the fixture's run id, resolved by its external_ref through the list's
 *  filter (never by its place in the newest-first window) */
async function traceRunId(page: Page): Promise<string | undefined> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/testruns?limit=5&filter=${encodeURIComponent(`external_ref=='${REF}'`)}`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  return body.data?.find((r) => r.externalRef === REF)?.id
}

/** make the fixture once (idempotent by ref): the run, ONE failed result
 *  carrying the trace-typed attachment (the multipart *-result.json part is
 *  ONE result object — an array is quarantined on this lane) and two links
 *  to the loopback port that refuses, then the explicit finish. Every
 *  uploaded file must land `stored` — a quarantined one is a red here, never
 *  a fixture that silently renders no trace action. */
async function ensureTraceFixture(page: Page): Promise<string> {
  const existing = await traceRunId(page)
  if (existing) return existing
  const base = `/api/v1/projects/${PROJECT}/testruns`
  const created = await page.request.post(base, { data: { external_ref: REF, title: 'Journey trace opener' } })
  expect(created.ok(), `${REF}: the fixture run creates in project ${PROJECT}`).toBe(true)
  const run = ((await created.json()) as { data?: { id: string }; id?: string }).data?.id ?? ((await created.json()) as { id?: string }).id
  const now = Date.now()
  const result = {
    uuid: `journey-trace-${now}`,
    historyId: `journey-trace-${now}`,
    name: RESULT_NAME,
    fullName: 'com.journey.trace.OpenerTest.refusesTheHostedViewer',
    status: 'failed',
    stage: 'finished',
    start: now,
    stop: now + 900,
    labels: [{ name: 'suite', value: 'Journey / Trace' }],
    statusDetails: { message: 'AssertionError: the journey trace fixture fails on purpose' },
    links: [
      { name: 'TRC-1: the cart drops the last item', url: ISSUE_URL, type: 'issue' },
      { name: 'TRC-9', url: `${REFUSED}/tms/9`, type: 'tms' },
    ],
    attachments: [{ name: 'trace.zip', source: 'trace.zip', type: 'application/vnd.allure.playwright-trace' }],
  }
  const uploaded = await page.request.post(`${base}/${run}/results`, {
    multipart: {
      result: { name: 'journey-trace-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(result)) },
      trace: { name: 'trace.zip', mimeType: 'application/vnd.allure.playwright-trace', buffer: TRACE_ZIP },
    },
  })
  expect(uploaded.ok(), `${REF}: the result uploads`).toBe(true)
  const files = ((await uploaded.json()) as { files?: { filename: string; status: string; detail?: string }[] }).files ?? []
  expect(files.map((f) => `${f.filename}: ${f.status}`), `${REF}: every uploaded file is stored`).toEqual(['journey-trace-result.json: stored', 'trace.zip: stored'])
  const finished = await page.request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), `${REF}: the run finishes`).toBe(true)
  const id = await traceRunId(page)
  expect(id, `${REF}: the fixture run resolves by its ref after its making`).toBeTruthy()
  return id!
}

/** THE MOUNT: the vendored Awesome viewer on the standalone mount, booted
 *  (its tree rendered: a leaf, or a suite's arrow to expand). The counter's
 *  mount origin is bound BEFORE the navigation — from the fixture's
 *  baseURL, the server the journey walks — so the mount's own boot fetches
 *  are the mount's from their first request. */
async function openAwesomeMount(page: Page, run: string, baseURL: string | undefined, counter: Counter): Promise<string> {
  expect(baseURL, "the journey fixture's baseURL (the config's TOR_JOURNEY_BASE)").toBeTruthy()
  const mountOrigin = new URL(baseURL!).origin
  counter.bindMount(mountOrigin)
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(
    page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(),
    'the Awesome viewer boots: its tree renders',
  ).toBeVisible({ timeout: 15_000 })
  expect(new URL(page.url()).origin, 'the mount is served by the journey server').toBe(mountOrigin)
  return mountOrigin
}

/** open a result in the Awesome tree: expand until its leaf is rendered,
 *  then click it (the leaf is located by its name — the fixture's data) */
async function openAwesomeResult(page: Page, name: string): Promise<void> {
  const leaf = page.locator('[data-testid="tree-leaf"]', { hasText: name })
  for (let round = 0; round < 5 && (await leaf.count()) === 0; round++) {
    for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) {
      await arrow.click({ timeout: 1_000 }).catch(() => undefined)
    }
  }
  await expect(leaf, `the result "${name}" is a leaf of the Awesome tree`).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('test-result-tab-attachments'), 'the result opens: its tab bar renders').toBeVisible()
}

/** the attachment's row in the result's attachments tab (the row's actions
 *  render expanded by default; the row is located by its file name) */
async function attachmentRow(page: Page, name: string): Promise<Locator> {
  await page.getByTestId('test-result-tab-attachments').click()
  const row = page.locator('[data-testid="test-result-attachment"]', { hasText: name })
  await expect(row, `the attachment ${name} renders its row`).toBeVisible()
  await row.scrollIntoViewIfNeeded()
  return row
}

/** an action button of the row, located by its TOOLTIP TEXT — each button
 *  is hovered and the tooltip read; the one whose tooltip reads `text` is
 *  it (never by its position: design §5). The tooltip is the text the
 *  hover renders (the vendored build gives it a CSS-module class and no
 *  role — the text is the stable shape); a row without it is a red, never
 *  a skip. */
async function actionByTooltip(page: Page, row: Locator, text: string): Promise<Locator> {
  const buttons = row.locator('button')
  await expect(buttons.first(), 'the attachment row renders its actions').toBeVisible()
  const tip = page.getByText(text, { exact: true })
  expect(await tip.count(), `no tooltip reading "${text}" is on the page before any hover (the lookup must not be satisfied by a stray match)`).toBe(0)
  const n = await buttons.count()
  for (let i = 0; i < n; i++) {
    const button = buttons.nth(i)
    await button.hover()
    const shown = await tip.waitFor({ state: 'visible', timeout: 900 }).then(
      () => true,
      () => false,
    )
    await page.mouse.move(0, 0)
    await tip.waitFor({ state: 'hidden', timeout: 900 }).catch(() => undefined)
    if (shown) return button
  }
  throw new Error(`no action of the row shows the tooltip "${text}" (the row's ${n} buttons were hovered)`)
}

/** close every page of the context but the cell's own */
async function closeOtherPages(page: Page, context: BrowserContext): Promise<void> {
  for (const p of context.pages()) {
    if (p !== page) await p.close().catch(() => undefined)
  }
}

test("trace-opener-never-leaves: the Awesome trace action opens no popup, no request leaves the instance, the viewer shows its own dialog; the host and the blank window by name are refused; a same-origin open still opens; the download starts", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  const mountOrigin = await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')

  // THE ACTION, by its tooltip ("Open Playwright Trace", read on hover)
  const trace = await actionByTooltip(page, row, TOOLTIP_TRACE)
  const popups: Page[] = []
  page.on('popup', (p) => popups.push(p))
  const pagesBefore = context.pages().length
  await trace.click()

  // THE ZERO-READ, after the opener's own delays (750 + 1750 ms): no popup
  // ever opened, the context's page count is unchanged, no request left —
  // ONE reading of the three observables (the base's own reading, recorded
  // once in the change's handoff, was a popup and the host's requests)
  await page.waitForTimeout(OPENER_DELAYS_MS)
  const reading = { popups: popups.length, pages: context.pages().length - pagesBefore, offOriginRequests: [...counter.left] }
  expect(reading, "the trace click left no popup, no page, no request off the instance's origin (context-wide, at initiation, whatever its fate)").toEqual({ popups: 0, pages: 0, offOriginRequests: [] })
  await closeOtherPages(page, context)

  // THE DIALOG: the viewer's own popup-blocked dialog, rendered in the click handler
  const dialog = page.getByTestId('pw-trace-popup-blocked')
  await expect(dialog, "the refused opener shows the viewer's own popup-blocked dialog").toBeVisible()
  await expect(dialog).toContainText('Browser blocked opening Playwright Trace Viewer.')

  // THE EXPLICIT-HOST CASE (M6): an open naming the host, from the mount's
  // own document, returns null and opens no popup
  const hostOpen = await page.evaluate(() => window.open('https://trace.playwright.dev/', '_blank') === null)
  expect(hostOpen, 'window.open naming trace.playwright.dev returns null in the mount').toBe(true)
  // THE BLANK-WINDOW CASE (M2b): about:blank?x is a blank document by PROTOCOL — refused
  const blankOpen = await page.evaluate(() => window.open('about:blank?x', '_blank') === null)
  expect(blankOpen, 'window.open("about:blank?x") returns null in the mount (the about: protocol, not the bare href)').toBe(true)
  await page.waitForTimeout(400)
  expect(popups, 'the refused opens opened no popup').toEqual([])
  expect(context.pages().length, "the context's page count is unchanged after the refused opens").toBe(pagesBefore)
  expect(counter.left, 'the refused opens left no request').toEqual([])
  await closeOtherPages(page, context)

  // THE POSITIVE LEG (M3): a same-origin open from the mount's own document
  // returns a window and a popup OPENS (the links cell cannot see this
  // mutant: its issue link is an anchor)
  await page.keyboard.press('Escape')
  await expect(dialog, 'the dialog closes on Escape').toHaveCount(0)
  const sameOriginOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const sameOriginOpen = await page.evaluate(() => window.open('#tor-open-guard-leg', '_blank') !== null)
  expect(sameOriginOpen, 'a same-origin window.open returns a window in the mount (a guard refusing EVERY open reds here — M3)').toBe(true)
  const sameOriginPage = await sameOriginOpened
  expect(sameOriginPage, 'the same-origin open opened a popup on the mount').toBeTruthy()
  await expect(sameOriginPage!, 'the same-origin popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await sameOriginPage!.close()
  expect(counter.left, 'a same-origin popup leaves no request off the origin').toEqual([])

  // THE DOWNLOAD (P11): the attachment row's download starts
  const download = page.waitForEvent('download')
  const downloadButton = await actionByTooltip(page, row, TOOLTIP_DOWNLOAD)
  await downloadButton.click()
  expect(await download, "the attachment's download starts").toBeTruthy()
  await closeOtherPages(page, context)
  clean('the Awesome mount under the guard: the trace action refused, the dialog, the download')
})

test("awesome-links-still-open: the result's issue link opens a popup from the Awesome mount and the counter counts its request (the guard refuses only what it must)", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)

  // THE ISSUE LINK: an <a target="_blank"> — the guard wraps window.open
  // alone, so the browser's own opens it; its popup's request is the
  // counter's positive leg
  const link = page.locator('[data-testid="test-result-meta-link"] a', { hasText: 'TRC-1' })
  await expect(link, "the result's issue link renders in the Awesome mount").toBeVisible()
  await expect(link).toHaveAttribute('href', ISSUE_URL)
  await expect(link).toHaveAttribute('target', '_blank')
  const opened = context.waitForEvent('page')
  await link.click()
  const popup = await opened
  await expect
    .poll(() => counter.left.filter((u) => u.includes(ISSUE_URL)).length, "the issue link's popup request is COUNTED by the context-wide counter (the blind counter M4 reds here)")
    .toBeGreaterThanOrEqual(1)
  await popup.close().catch(() => undefined)
  await closeOtherPages(page, context)
  clean("the Awesome mount under the guard: the result's issue link opens")
})

/** THE HARDENING's cell (openspec fix-popup-guard-hardening — P7, P8, P9,
 *  P12 and the live open): the guard reads what the CALL names. Every
 *  refused call is read by its RETURN (`=== null`), each on its own line so
 *  a mutant reds on ITS leg; the throwing conversion by its throw. After
 *  each pin the three observables are read together: the context's page
 *  count unchanged, no page event, the counter at zero. */
test("guard-reads-what-the-call-names: a same-origin window.open and a three-argument document.open are live first; then the guard reads what the call names — the host after normalization (a trailing dot, a percent-encoded dot, the case folded), the string value once (a boxed empty string, an empty array, an absent destination; a throwing conversion throws), document.open by argument count (three or more refused, fewer the browser's own in a window to the mount's own document, the guard witnessed there first)", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  const mountOrigin = await openAwesomeMount(page, run, baseURL, counter)
  const mountPath = new URL(page.url()).pathname
  const pagesBefore = context.pages().length
  /** every page the context gains once the live opens are done: none until P12 opens its own */
  const openedWhileRefusing: Page[] = []
  /** the three observables of a refused pin, read together after a settle */
  const readNothingOpened = async (where: string): Promise<void> => {
    await page.waitForTimeout(400)
    expect(context.pages().length, `${where}: the context's page count is unchanged`).toBe(pagesBefore)
    expect(openedWhileRefusing, `${where}: no window opened`).toEqual([])
    expect(counter.left, `${where}: no request left the instance's origin`).toEqual([])
  }

  // THE LIVE OPEN, FIRST (the nulls' proof): from the mount's own document,
  // BEFORE any refusal — a same-origin window.open (the standing cell's M3
  // leg) and a three-argument document.open to a same-origin URL each
  // return a window and OPEN A POPUP. A context that blocked popups would
  // make every `=== null` below the browser's, not the guard's.
  const liveWindowOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const liveWindow = await page.evaluate(() => window.open('#', '_blank') !== null)
  const liveWindowPage = await liveWindowOpened
  expect(liveWindow, 'THE LIVE OPEN: a same-origin window.open returns a window in the mount').toBe(true)
  expect(liveWindowPage, 'THE LIVE OPEN: the same-origin window.open opened a popup').toBeTruthy()
  await expect(liveWindowPage!, 'the live window.open popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await liveWindowPage!.close()
  const liveDocumentOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const liveDocument = await page.evaluate(() => document.open('#', '_blank', '') !== null)
  const liveDocumentPage = await liveDocumentOpened
  expect(liveDocument, 'THE LIVE OPEN: a three-argument document.open to a same-origin URL returns a window in the mount').toBe(true)
  expect(liveDocumentPage, 'THE LIVE OPEN: the three-argument document.open opened a popup').toBeTruthy()
  await expect(liveDocumentPage!, 'the live document.open popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await liveDocumentPage!.close()
  expect(counter.left, 'the live popups, same-origin, left no request off the origin').toEqual([])
  context.on('page', (p) => openedWhileRefusing.push(p))

  // P7 — THE HOST AFTER NORMALIZATION (M7 the normalization removed; M7b
  // the lower-casing removed): the URL parser keeps a trailing dot, decodes
  // a percent-encoded dot under https, and leaves an opaque host's case
  // alone — each names the host
  const dotted = await page.evaluate(() => window.open('https://trace.playwright.dev./', '_blank') === null)
  expect(dotted, 'P7: window.open naming trace.playwright.dev. (a trailing dot) returns null').toBe(true)
  const percentDotted = await page.evaluate(() => window.open('https://trace.playwright.dev%2e/', '_blank') === null)
  expect(percentDotted, 'P7: window.open naming trace.playwright.dev%2e (a percent-encoded dot) returns null').toBe(true)
  const upperCase = await page.evaluate(() => window.open('foo://TRACE.PLAYWRIGHT.DEV./', '_blank') === null)
  expect(upperCase, 'P7: window.open naming foo://TRACE.PLAYWRIGHT.DEV. (an opaque host, its case kept) returns null').toBe(true)
  await readNothingOpened('P7')

  // P8 — THE STRING VALUE, ONCE (M8 the empty test back on the raw value;
  // M8b the conversion inside the try; M8c the absent test dropped): a
  // boxed empty string and an empty array are the EMPTY destination;
  // undefined and null are the ABSENT destination; a conversion that
  // throws THROWS to the caller, as the browser's own open does. The DOM's
  // types forbid each of these arguments on purpose; the page's own open
  // is read with its arguments widened to `unknown`, so what is passed is
  // the runtime value the guard must read — never a value the types let by.
  const boxed = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open(new String(''), '_blank') === null
  })
  expect(boxed, 'P8: window.open(new String("")) returns null (a boxed empty string is empty)').toBe(true)
  const emptyArray = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open([], '_blank') === null
  })
  expect(emptyArray, 'P8: window.open([]) returns null (an empty array is empty)').toBe(true)
  const absentUndefined = await page.evaluate(() => window.open(undefined, '_blank') === null)
  expect(absentUndefined, 'P8: window.open(undefined) returns null (the absent destination)').toBe(true)
  const absentNull = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open(null, '_blank') === null
  })
  expect(absentNull, 'P8: window.open(null) returns null (the absent destination)').toBe(true)
  const thrown = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    try {
      const w = open(
        {
          toString() {
            throw new RangeError('tor-p8')
          },
        },
        '_blank',
      )
      return w === null ? 'null' : 'window'
    } catch (e) {
      return `throws ${(e as Error).name}`
    }
  })
  expect(thrown, 'P8: a destination whose toString throws THROWS to the caller (never null)').toBe('throws RangeError')
  await readNothingOpened('P8')

  // P9 — document.open BY ARGUMENT COUNT (M9 the wrap removed; M9c the wrap
  // keyed on three exactly): three arguments are the window-open form — the
  // host, then an empty string, each with a window name and the features —
  // and a fourth argument changes nothing
  const documentHost = await page.evaluate(() => document.open('https://trace.playwright.dev/', '_blank', '') === null)
  expect(documentHost, 'P9: document.open naming trace.playwright.dev with three arguments returns null').toBe(true)
  const documentEmpty = await page.evaluate(() => document.open('', '_blank', '') === null)
  expect(documentEmpty, 'P9: document.open("", "_blank", "") with three arguments returns null').toBe(true)
  const documentFour = await page.evaluate(() => {
    // a fourth argument: the DOM's type stops at three, the browser does not
    const open = document.open as (...args: unknown[]) => Document | Window | null
    return open('', '_blank', '', 'x') === null
  })
  expect(documentFour, 'P9: document.open("", "_blank", "", "x") with four arguments returns null').toBe(true)
  await readNothingOpened('P9')

  // P12 — THE CLASSIC FORM, UNTOUCHED (M9b the wrap keyed on every call):
  // a same-origin window the cell opens FROM the mount TO THE MOUNT'S OWN
  // DOCUMENT — `#`, the mount's URL with an empty fragment: the viewer
  // reads a named fragment as a result id and fetches it (never the mount
  // itself: the classic form replaces the document) — where the shell
  // boots again and the guard with it. THE WITNESS FIRST — a three-argument
  // document.open to the host returns null THERE (a window without the wrap
  // would pass the classic form vacuously under M9b); then, in it,
  // document.open() hands the document back and a write lands. The RETURN
  // is read: a write alone proves nothing — document.write after load opens
  // the document natively by itself.
  const mountOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const mountWindow = await page.evaluate(() => window.open('#', '_blank') !== null)
  const mountPage = await mountOpened
  expect(mountWindow, 'P12: the cell opens a window from the mount').toBe(true)
  expect(mountPage, 'P12: the window opened').toBeTruthy()
  await expect(mountPage!, 'P12: the window is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin && u.pathname === mountPath)
  // the shell boots in the window as it boots in the mount: its tree renders
  await expect(
    mountPage!.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(),
    'P12: the shell boots in the window (its tree renders)',
  ).toBeVisible({ timeout: 15_000 })
  const witnessed = await mountPage!.evaluate(() => document.open('https://trace.playwright.dev/', '_blank', '') === null)
  expect(witnessed, 'P12: THE WITNESS — a three-argument document.open to the host returns null in the window (the guard boots there)').toBe(true)
  const classic = await mountPage!.evaluate(() => {
    const handed = document.open()
    const isDocument = handed !== null && typeof handed === 'object' && handed === document
    document.write('<i id="tor-p12-written">written</i>')
    document.close()
    return { isDocument, wrote: document.getElementById('tor-p12-written') !== null }
  })
  expect(classic, "P12: document.open() with no argument hands the document back and a write lands (the browser's own classic form)").toEqual({ isDocument: true, wrote: true })
  await mountPage!.close()
  expect(counter.left, "P12: no request left the instance's origin").toEqual([])
  clean('the Awesome mount under the hardened guard: the guard reads what the call names')
})
