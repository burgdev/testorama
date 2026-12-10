/**
 * THE REPORT'S DEFECTS TAB BELOW 1024 (openspec fix-defects-tab-390-no-detail,
 * design 5 pins 1–4). THE FINDING: at 820 and 390 a pick in the tab REGISTERED
 * (the row banded) and painted NOTHING — the detail had no below-wide posture
 * since 67f66bd7 (the right plane is wide-only since c1ead7b4). The ruling: the
 * pick opens the report's detail SHEET where the test details already are, and
 * the pick is URL state at every tier (`pick=<id>`, the tab hash's segment).
 *
 *   pin 1  at 390 touch, both themes: a defect row and a queue row TAPPED open
 *          the detail sheet over the MOUNTED list ("Defect details", Back
 *          "Defects", no title, the pager cluster, this run's tests above the
 *          row's own defect view) on `#tab=defects&pick=<id>`; browser Back
 *          returns to the list, Forward re-opens the pick; the sheet's Back row
 *          is a dismissal (a replace: the history's length is unchanged and
 *          browser Back never re-opens it)
 *   pin 2  the keyboard: Enter on the row's open verb opens; Escape closes
 *          through the URL; focus returns to that verb
 *   pin 3  the entry state: the Defects tab opens UNBANDED at 390, no sheet
 *   pin 4  a test of the list: the sheet shows the test (Back reading
 *          "Defects") on `#<rid>&tab=defects&pick=<id>`; Back returns to the
 *          pick's sheet with its tests list, a second Back to the list
 *   +      the unshown pick on a phone (design 3's table, the summary row, the
 *          cell jsdom cannot pin: it does not honour `inert`): a pick kept
 *          under another tab opens NO sheet, the head is live, the Overview
 *          verb PUSHES the run-summary sheet and the pick is dropped; browser
 *          Back returns to the tab with the pick standing unshown
 *   floors the cluster's verbs and the tests list's rows hit 44px, MEASURED
 *          with elementFromPoint (never read off a style; jsdom cannot draw
 *          the drawer), and the sheet lies whole inside the viewport
 *
 * THE JOURNEY'S RUN IS ITS OWN (design 5, hazard 1): never a seeded run, whose
 * badges other journeys count. Through the public API: a testrun with two
 * FAILED results of distinct messages (no seeded failure's shape), one of its
 * two run-scoped suggestions CONFIRMED — a defect row beside a queue row.
 * Hidden at the end, its defect closed as invalid, its suggestion dismissed.
 * Both themes by the H1 recipe (ds-defects-floors.e2e.ts). The fetch guard
 * (`clean`) reads at each step.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

// 390 touch: a phone viewport with a coarse pointer (the 44px floors' media
// query answers), reduced motion on (the pins read a settled layout; the
// sheet's slide is the UI pairs' evidence)
test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })

const VW = 390
const VH = 844
const PROJECT = 'demo'

interface OwnRun {
  id: string
  defectId: string
  suggestionId: string
  /** the result whose failure the confirmed defect carries (its tests row) */
  resultId: string
}

/** two failed results, each its own message (a nonce keeps every invocation's
 *  fingerprints fresh: a re-run on a kept server finds its two rows again);
 *  the run is finished so the detector lists its suggestions */
async function createOwnRun(page: Page): Promise<string> {
  const nonce = Date.now().toString(36)
  const now = Date.now()
  const made = await page.request.post(`/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: `journey-defects-sheet#${nonce}`, title: 'Journey defects sheet' },
  })
  expect(made.ok(), 'the journey creates its own testrun').toBe(true)
  const id = ((await made.json()) as { id?: string }).id
  expect(id, 'the created testrun carries its id').toBeTruthy()
  const posted = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
    data: [
      {
        uuid: `journey-defects-sheet-alpha-${nonce}`, name: 'sheet/alpha', fullName: 'com.journey.sheet.SheetTest.alpha',
        status: 'failed', stage: 'finished', start: now, stop: now + 900,
        statusDetails: { message: `journey defects sheet ${nonce}: alpha refused the token at the login door` },
      },
      {
        uuid: `journey-defects-sheet-beta-${nonce}`, name: 'sheet/beta', fullName: 'com.journey.sheet.SheetTest.beta',
        status: 'failed', stage: 'finished', start: now + 1000, stop: now + 1800,
        statusDetails: { message: `journey defects sheet ${nonce}: beta ignored the voucher in the cart total` },
      },
    ],
  })
  expect(posted.ok(), 'the journey posts two failed results of distinct messages').toBe(true)
  const finished = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), 'the journey finishes its run').toBe(true)
  return id!
}

type QueueRow = { id: string; resultId: string; sampleMessage?: string }

/** the detector's two run-scoped suggestions (the queue answers within a beat
 *  or two of the finish), one confirmed: the defect row beside the queue row */
async function finishOwnRun(page: Page, id: string): Promise<OwnRun> {
  const queuePath = `/api/v1/projects/${PROJECT}/triage/queue?testrun=${id}&state=open&kind=fingerprint&limit=10`
  let rows: QueueRow[] = []
  await expect.poll(
    async () => {
      rows = ((await (await page.request.get(queuePath)).json()) as { data?: QueueRow[] }).data ?? []
      return rows.length
    },
    { timeout: 20_000, message: 'the detector lists the run\'s two suggestions' },
  ).toBe(2)
  const beta = rows.find((r) => (r.sampleMessage ?? '').includes('beta'))
  const alpha = rows.find((r) => (r.sampleMessage ?? '').includes('alpha'))
  expect(beta, 'the beta failure is a suggestion').toBeTruthy()
  expect(alpha, 'the alpha failure is a suggestion').toBeTruthy()
  const confirmed = await page.request.post(`/api/v1/projects/${PROJECT}/triage/queue/${beta!.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the journey confirms one suggestion: a defect row beside a queue row').toBe(true)
  const defectId = ((await confirmed.json()) as { data?: { defectId?: string } }).data?.defectId
  expect(defectId, 'the confirmation answers the defect id').toBeTruthy()
  // the run's defects feed names the fresh defect before any page reads it
  // (the report fetches the tab's rows once per landing: a read that races
  // the occurrence's indexing would list the queue row alone)
  await expect.poll(
    async () =>
      (((await (await page.request.get(`/api/v1/projects/${PROJECT}/defects?filter=testrun==${id}&state=all&limit=60`)).json()) as { data?: { id: string }[] }).data ?? []).some((d) => d.id === defectId),
    { timeout: 20_000, message: 'the run\'s defects feed lists the confirmed defect' },
  ).toBe(true)
  return { id, defectId: defectId!, suggestionId: alpha!.id, resultId: beta!.resultId }
}

/** leave no trace on the shared server: the run hidden, and the defect
 *  closed as invalid and the suggestion dismissed when the fixture got that
 *  far — each call BOUNDED (5 s), so a cleanup outlives no test (fix round
 *  1, the UI review's F3: the hide POST ran with no time left and its
 *  timeout PRINTED in the place of the first error) */
const CLEANUP_TIMEOUT = 5_000
async function cleanOwnRun(page: Page, runId: string, own: OwnRun | null): Promise<void> {
  await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${runId}/hide`, { data: { reason: 'journey defects sheet: hidden at the end' }, timeout: CLEANUP_TIMEOUT })
  if (!own) return
  await page.request.post(`/api/v1/projects/${PROJECT}/defects/${own.defectId}/transition`, { data: { to: 'invalid' }, timeout: CLEANUP_TIMEOUT })
  await page.request.post(`/api/v1/projects/${PROJECT}/triage/queue/${own.suggestionId}/dismiss`, { data: { mode: 'future' }, timeout: CLEANUP_TIMEOUT })
}

/** NOTHING STORED SHADOWS THE EMULATED MEDIA (fix round 1, the UI review's F3):
 *  the theme is the emulated `prefers-color-scheme` under the mode `system`;
 *  the stored mode is CLEARED before the app's own scripts run, on every
 *  document of the page (an init script: theme-independent, so stacking is
 *  order-free). Measured (the lane's fix1/theme-recipe-probe2.log): the
 *  earlier recipe's stored-mode write was never read — the pref store's
 *  legacy migration is one-time and had already run at the first boot — so
 *  its themes landed by the media alone; a stored mode written BEFORE the
 *  first boot is read, lands in the store and PINS that theme for the
 *  context's life (the second theme then reads the first); with nothing
 *  stored both themes land, in either order, from ONE navigation. */
const clearedTheme = new WeakSet<Page>()
async function clearStoredTheme(page: Page): Promise<void> {
  if (clearedTheme.has(page)) return
  await page.addInitScript(() => {
    localStorage.removeItem('testorama.theme')
    for (const key of Object.keys(localStorage)) {
      if (!key.startsWith('testorama.prefs.v1:')) continue
      try {
        const bucket = JSON.parse(localStorage.getItem(key) ?? 'null') as { values?: Record<string, unknown> } | null
        if (bucket && typeof bucket === 'object' && bucket.values && typeof bucket.values === 'object' && 'theme' in bucket.values) {
          delete bucket.values.theme
          localStorage.setItem(key, JSON.stringify(bucket))
        }
      } catch {
        /* not the store's shape: nothing to clear */
      }
    }
  })
  clearedTheme.add(page)
}

/** both themes by the H1 recipe (ds-defects-floors.e2e.ts): the media
 *  emulated (the resolved scheme follows it under the mode `system`), the
 *  page navigated ONCE, nothing stored left to shadow it */
async function setTheme(page: Page, theme: 'light' | 'dark', url: string): Promise<void> {
  await page.emulateMedia({ colorScheme: theme })
  await clearStoredTheme(page)
  await page.goto(url)
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
}

const reportUrl = (id: string) => `/projects/${PROJECT}/testruns/${id}/report`
const rowSel = (id: string) => `[data-testid="run-defects-body"] [data-row-id="${id}"]`

/** the registry's own testids, in the report's sheet */
const sheet = (page: Page) => page.getByTestId('detail-sheet')

async function openTab(page: Page, own: OwnRun, theme: 'light' | 'dark'): Promise<void> {
  await setTheme(page, theme, reportUrl(own.id))
  await page.getByTestId('pane-tab-defects').click()
  await expect(page).toHaveURL(/#tab=defects$/)
  await expect(page.locator(`${rowSel(own.defectId)} .dopen`)).toBeVisible()
  await expect(page.locator(`${rowSel(own.suggestionId)} .dopen`)).toBeVisible()
}

/** the sheet's facts at the pick of `id` */
async function expectPickSheet(page: Page, own: OwnRun, id: string): Promise<void> {
  await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${id}$`))
  const dialog = sheet(page)
  await expect(dialog).toBeVisible()
  await expect(dialog).toHaveAttribute('aria-label', 'Defect details')
  const back = dialog.getByTestId('detail-sheet-back')
  await expect(back).toHaveText('Defects')
  await expect(back).toHaveAttribute('aria-label', 'Back to Defects')
  // M11: no title — the detail's own h2 is the one title
  await expect(dialog.locator('.tor-sheet-title')).toHaveCount(0)
  await expect(dialog.getByTestId('defect-pager-pos')).toHaveText(/^\d+ \/ \d+$/)
  // the row's own defect view, under this run's lens
  const rowTitle = ((await page.locator(`${rowSel(id)} .dname`).textContent()) ?? '').trim()
  expect(rowTitle, 'the row carries its title').not.toBe('')
  await expect(dialog.getByTestId('defect-view')).toBeVisible()
  await expect(dialog.getByTestId('defect-view').getByTestId('defect-title')).toHaveText(rowTitle)
  // the list stays mounted under the overlay (never unmounted, never a swap)
  await expect(page.getByTestId('run-defects-body')).toHaveCount(1)
  await expect(page.locator(`${rowSel(own.defectId)}`)).toHaveCount(1)
  await expect(page.locator(`${rowSel(own.suggestionId)}`)).toHaveCount(1)
  // the picked row is banded, its sibling is not
  await expect(page.locator(rowSel(id))).toHaveAttribute('aria-selected', 'true')
  await expect(page.locator(rowSel(id === own.defectId ? own.suggestionId : own.defectId))).not.toHaveAttribute('aria-selected', 'true')
  // below 1024 there is no right plane; the sheet is the page
  await expect(page.locator('.rp-right')).toHaveCount(0)
}

/** the effective hit box of `sel`'s nth match: from its centre, walk each way
 *  while elementFromPoint stays inside the control — a clipping ancestor or a
 *  later sibling painting over it shrinks the measure, as a finger would
 *  find it (the floors law; never a pseudo-element's computed height) */
async function hitBox(page: Page, sel: string, nth = 0): Promise<{ w: number; h: number; disabled: boolean }> {
  return page.evaluate(
    ([s, i]) => {
      const el = document.querySelectorAll<HTMLButtonElement>(s)[i as number]
      if (!el) return { w: -1, h: -1, disabled: true }
      el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
      const r = el.getBoundingClientRect()
      const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
      const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
      const inside = (x: number, y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && (hit === el || el.contains(hit))
      }
      const walk = (dx: number, dy: number, cx: number, cy: number) => {
        let n = 0
        while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      let w = 0
      let h = 0
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(cx, cy)) continue
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
        }
      }
      return { w, h, disabled: el.disabled }
    },
    [sel, nth] as const,
  )
}

/** the sheet whole inside the viewport, its controls inside the sheet, and
 *  every listed control hitting the 44px floor at the touch tier */
async function expectSheetFloors(page: Page, where: string): Promise<void> {
  const box = await page.evaluate(() => {
    const rect = (el: Element | null) => {
      if (!el) return null
      const r = el.getBoundingClientRect()
      return { x: r.left, y: r.top, right: r.right, bottom: r.bottom }
    }
    const dialog = document.querySelector('[data-testid="detail-sheet"]')
    return {
      sheet: rect(dialog),
      controls: [...(dialog?.querySelectorAll('.tor-sheet-bar button, .tor-sheet-bar [data-testid="defect-pager-pos"]') ?? [])].map(
        (el) => `${el.getAttribute('data-testid') ?? el.className}: ${JSON.stringify(rect(el))}`,
      ),
    }
  })
  expect(box.sheet, `${where}: the sheet is on the page`).toBeTruthy()
  expect(box.sheet!.x, `${where}: the sheet's left edge`).toBeGreaterThanOrEqual(0)
  expect(box.sheet!.y, `${where}: the sheet's top edge`).toBeGreaterThanOrEqual(0)
  expect(box.sheet!.right, `${where}: the sheet's right edge inside ${VW}`).toBeLessThanOrEqual(VW)
  expect(box.sheet!.bottom, `${where}: the sheet's bottom edge inside ${VH}`).toBeLessThanOrEqual(VH)
  expect(box.sheet!.right - box.sheet!.x, `${where}: the sheet spans the phone's width`).toBeGreaterThanOrEqual(VW - 1)
  const measured: Record<string, { w: number; h: number; disabled: boolean }> = {}
  for (const tid of ['defect-prev', 'defect-next', 'defect-standalone']) {
    const b = await hitBox(page, `[data-testid="detail-sheet"] [data-testid="${tid}"]`)
    measured[tid] = b
    if (b.disabled) continue // a disabled verb is no tap target (its 44 square is the registry's own rule)
    expect(b.w, `${where}: ${tid} hits 44 wide`).toBeGreaterThanOrEqual(44)
    expect(b.h, `${where}: ${tid} hits 44 tall`).toBeGreaterThanOrEqual(44)
  }
  const back = await hitBox(page, '[data-testid="detail-sheet"] [data-testid="detail-sheet-back"]')
  measured['detail-sheet-back'] = back
  expect(back.w, `${where}: the Back row hits 44 wide`).toBeGreaterThanOrEqual(44)
  expect(back.h, `${where}: the Back row hits 44 tall`).toBeGreaterThanOrEqual(44)
  const tests = `[data-testid="detail-sheet"] [data-testid="run-defect-tests"] [data-testid^="run-defect-test-"]`
  const n = await page.locator(tests).count()
  for (let i = 0; i < n; i++) {
    const b = await hitBox(page, tests, i)
    measured[`tests[${i}]`] = b
    expect(b.w, `${where}: the test row ${i} hits 44 wide`).toBeGreaterThanOrEqual(44)
    expect(b.h, `${where}: the test row ${i} hits 44 tall`).toBeGreaterThanOrEqual(44)
  }
  console.log(`${where}: floors ${JSON.stringify(measured)}; sheet ${JSON.stringify(box.sheet)}; controls ${box.controls.join(' | ')}`)
}

/** the fixture's scope: the run is CREATED first (so the finally can hide it
 *  even when its suggestions never land), the pin runs on the finished
 *  fixture, and no trace stays on the shared server whatever the pin found */
async function withOwnRun(page: Page, body: (own: OwnRun) => Promise<void>): Promise<void> {
  const runId = await createOwnRun(page)
  let own: OwnRun | null = null
  // the test's OWN error is kept and rethrown; the cleanup runs bounded
  // after it and can neither hide it nor hang (a cleanup must never mask
  // the test's own failure: fix round 1, the UI review's F3)
  let first: unknown
  try {
    own = await finishOwnRun(page, runId)
    await body(own)
  } catch (e) {
    first = e
  }
  try {
    await cleanOwnRun(page, runId, own)
  } catch (e) {
    if (first === undefined) first = e
    else console.log(`the cleanup failed after the test's own error (kept, not printed in its place): ${String(e).slice(0, 160)}`)
  }
  if (first !== undefined) throw first
}

test('pin 1: at 390 touch, both themes, a defect row and a queue row tapped open the detail sheet over the mounted list on #tab=defects&pick=<id>; Back returns, Forward re-opens, the sheet\'s Back is a dismissal', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    clean('the journey\'s own run: two results, two suggestions, one confirmed')
    for (const theme of ['light', 'dark'] as const) {
      await openTab(page, own, theme)

      // ── the DEFECT row tapped. THE BEFORE (the tip, d048ecb4): the tap
      // banded the row and painted NOTHING — no sheet, the hash unmoved; the
      // facts are logged so the red and the green read the same three lines
      await page.locator(`${rowSel(own.defectId)} .dopen`).tap()
      await page.waitForTimeout(500)
      console.log(`${theme}: after the tap -> ${JSON.stringify(await page.evaluate((sel) => ({
        hash: location.hash,
        sheets: document.querySelectorAll('[data-testid="detail-sheet"]').length,
        banded: !!document.querySelector(`${sel}[aria-selected="true"]`),
      }), rowSel(own.defectId)))}`)
      await expectPickSheet(page, own, own.defectId)
      // this run's tests, above the picked row's own defect view
      const tests = sheet(page).getByTestId('run-defect-tests')
      await expect(tests).toBeVisible()
      await expect(tests.getByTestId(`run-defect-test-${own.resultId}`)).toContainText('sheet/beta')
      // the modal law: the page beneath is inert (the strip, the Overview verb)
      await expect(page.locator('#app')).toHaveAttribute('inert', '')
      await expectSheetFloors(page, `${theme}: the defect row's sheet`)
      clean(`${theme}: the defect row's sheet`)

      // browser Back returns to the list where it was; Forward re-opens
      await page.goBack()
      await expect(page).toHaveURL(/#tab=defects$/)
      await expect(sheet(page)).toBeHidden()
      await expect(page.locator(`${rowSel(own.defectId)} .dopen`)).toBeVisible()
      await page.goForward()
      await expectPickSheet(page, own, own.defectId)
      clean(`${theme}: Back to the list, Forward re-opens`)

      // Escape closes through the URL (the primitive's law; pin 2 reads the focus)
      await page.keyboard.press('Escape')
      await expect(page).toHaveURL(/#tab=defects$/)
      await expect(sheet(page)).toBeHidden()

      // ── the QUEUE row tapped
      await page.locator(`${rowSel(own.suggestionId)} .dopen`).tap()
      await expectPickSheet(page, own, own.suggestionId)
      // a suggestion lists no tests of this run: its own view is the payload
      await expect(sheet(page).getByTestId('run-defect-tests')).toHaveCount(0)
      await expectSheetFloors(page, `${theme}: the queue row's sheet`)
      clean(`${theme}: the queue row's sheet`)

      // ── the sheet's Back row is a DISMISSAL, not a navigation: the segment
      // replaces away, the history's length is unchanged, and browser Back
      // lands on the entry BENEATH the tab's (the bare report: the tab click
      // pushed `#tab=defects`) — never on the dismissed pick
      const historyAtPick = await page.evaluate(() => history.length)
      await sheet(page).getByTestId('detail-sheet-back').tap()
      await expect(page).toHaveURL(/#tab=defects$/)
      await expect(sheet(page)).toBeHidden()
      expect(await page.evaluate(() => history.length), `${theme}: the dismissal added no entry`).toBe(historyAtPick)
      await page.goBack()
      await expect(page).toHaveURL(/#tab=defects$/)
      await expect(sheet(page)).toBeHidden()
      await expect(page.locator('[data-testid="run-defects-body"] [data-row-id][aria-selected="true"]')).toHaveCount(0)
      clean(`${theme}: the queue row dismissed`)
    }
  })
})

test('pin 2: the keyboard at 390 — Enter on the row\'s open verb opens the sheet, Escape closes it through the URL, focus returns to that verb', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    await openTab(page, own, 'light')
    await page.locator(`${rowSel(own.suggestionId)} .dopen`).focus()
    await page.keyboard.press('Enter')
    await expectPickSheet(page, own, own.suggestionId)
    clean('Enter on the open verb opens the sheet')
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#tab=defects$/)
    await expect(sheet(page)).toBeHidden()
    // focus is back on the opener: that row's open verb
    await expect.poll(() => page.evaluate((id) => {
      const ae = document.activeElement
      return !!ae && ae.classList.contains('dopen') && !!ae.closest(`[data-row-id="${id}"]`)
    }, own.suggestionId), { message: 'focus returns to the row\'s open verb' }).toBe(true)
    clean('Escape closes the sheet, focus returns')
  })
})

test('pin 3: the Defects tab opens UNBANDED at 390 with no pick in the URL — the list is the page, no sheet, the back reads the runs list', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    for (const theme of ['light', 'dark'] as const) {
      await setTheme(page, theme, `${reportUrl(own.id)}#tab=defects`)
      await expect(page.locator(`${rowSel(own.defectId)} .dopen`)).toBeVisible()
      await expect(page.locator(`${rowSel(own.suggestionId)} .dopen`)).toBeVisible()
      await expect(page.locator('[data-testid="run-defects-body"] [data-row-id][aria-selected="true"]')).toHaveCount(0)
      await expect(page.locator('[data-testid="run-defects-body"] li.on')).toHaveCount(0)
      await expect(sheet(page)).toHaveCount(0)
      await expect(page.locator('.rp-right')).toHaveCount(0)
      await expect(page).toHaveURL(/#tab=defects$/)
      // the ladder's bottom level: no pick is shown, so the header back names
      // the runs list (the tip banded the first row at every tier and read
      // "Back to the defects list" over a list that showed no detail)
      await expect(page.getByTestId('report-back-btn')).toHaveAttribute('title', 'Back to test runs')
      clean(`${theme}: the tab opens unbanded`)
    }
  })
})

test('pin 4: a test of the list at 390 — the sheet shows the test (Back "Defects") on #<rid>&tab=defects&pick=<id>; Back returns to the pick\'s sheet, a second Back to the list', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    await openTab(page, own, 'light')
    await page.locator(`${rowSel(own.defectId)} .dopen`).tap()
    await expectPickSheet(page, own, own.defectId)
    clean('the picked defect row\'s sheet')
    // the test of the list: its open pushes, the pick KEPT beside the rid
    await sheet(page).getByTestId(`run-defect-test-${own.resultId}`).tap()
    await expect(page).toHaveURL(new RegExp(`#${own.resultId}&tab=defects&pick=${own.defectId}$`))
    const dialog = sheet(page)
    await expect(dialog).toHaveAttribute('aria-label', 'Test details')
    await expect(dialog.getByTestId('detail-sheet-back')).toHaveText('Defects')
    await expect(dialog.getByTestId('composed-result-detail')).toBeVisible()
    await expect(dialog.getByTestId('run-defect-detail')).toHaveCount(0)
    clean('the test\'s sheet over the pick')
    // Back: the pick's sheet with its tests list
    await page.goBack()
    await expectPickSheet(page, own, own.defectId)
    await expect(sheet(page).getByTestId(`run-defect-test-${own.resultId}`)).toBeVisible()
    clean('Back returns to the pick\'s sheet')
    // a second Back: the list, the sheet closed
    await page.goBack()
    await expect(page).toHaveURL(/#tab=defects$/)
    await expect(sheet(page)).toBeHidden()
    await expect(page.locator(rowSel(own.defectId))).not.toHaveAttribute('aria-selected', 'true')
    clean('a second Back lands on the list')
    // and Forward twice walks back to the test
    await page.goForward()
    await expectPickSheet(page, own, own.defectId)
    await page.goForward()
    await expect(page).toHaveURL(new RegExp(`#${own.resultId}&tab=defects&pick=${own.defectId}$`))
    clean('Forward twice re-opens the test')
  })
})

test('the unshown pick on a phone: a pick kept under another tab opens no sheet, the Overview verb pushes the run-summary sheet and drops the pick, Back returns to the tab with the pick standing', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    // the shared link's shape: the pick beside another tab (a tab click at
    // the wide tier writes exactly this; the sheet's inert set makes the
    // strip unreachable below 1024 while the pick is shown)
    await page.goto(`${reportUrl(own.id)}#tab=meta&pick=${own.defectId}`)
    await appReady(page)
    await expect(page.getByTestId('pane-tab-meta')).toHaveAttribute('aria-selected', 'true')
    await expect(page.locator('[data-testid="run-meta-body"]')).toBeVisible()
    await expect(sheet(page)).toHaveCount(0)
    await expect(page.locator('.rp-right')).toHaveCount(0)
    clean('the unshown pick under the Meta tab')
    // the head is live: the Overview verb fires, PUSHES the summary sheet's
    // own entry, and the pick is dropped with it
    const historyBefore = await page.evaluate(() => history.length)
    await page.getByTestId('report-overview-btn').tap()
    await expect(page).toHaveURL(/#tab=meta&summary$/)
    await expect(sheet(page)).toHaveAttribute('aria-label', 'Run overview')
    expect(await page.evaluate(() => history.length), 'the summary push added its entry').toBe(historyBefore + 1)
    clean('the Overview push over the unshown pick')
    // Back: the tab with the pick standing unshown — nothing opens
    await page.goBack()
    await expect(page).toHaveURL(new RegExp(`#tab=meta&pick=${own.defectId}$`))
    await expect(sheet(page)).toBeHidden()
    await expect(page.getByTestId('pane-tab-meta')).toHaveAttribute('aria-selected', 'true')
    clean('Back returns to the tab with the pick unshown')
  })
})

// ── THE PANE's TITLED KEYS ACT FROM THE PANE, AND A STEP NEVER CLOSES THE
//    SHEET (openspec fix-phone-tier-report-and-picker-defects, item 4 / design 4) ──
//
// THE FINDING (measured on the tip, cont/item4-pane-keys): at 1440 and 1024
// the Defects detail's bar promised "Previous row (←)", "Next row (→)", "Close
// the detail (Esc)" and "Full size: the whole content area (Shift+F)" — 80
// presses did nothing (the pane's one keydown guarded on the selected test
// alone). FOUND ON THE WAY, the same class at the sheet tier: a step popped
// and re-pushed the sheet's layer (two roots, the motion re-run, focus fallen
// to the new root), so the arrow after a step was dead until another tap into
// the body. RETURNED, the engine's: on a POINTER open the focus rests on the
// layer root, one level above the frame carrying the arrows (the step cell
// taps into the body first).

/** the displayed row order of the run's Defects tab (a fact read from the page) */
async function displayedRows(page: Page): Promise<string[]> {
  return page.evaluate(() => [...document.querySelectorAll('[data-testid="run-defects-body"] [data-row-id]')].map((el) => el.getAttribute('data-row-id')!))
}

/** mark `el` so a later read can tell it from a look-alike (a re-pushed layer rebuilds its nodes) */
async function markActive(page: Page): Promise<string> {
  return page.evaluate(() => {
    const a = document.activeElement as (HTMLElement & { __phnMark?: string }) | null
    if (!a) return 'none'
    if (!a.__phnMark) a.__phnMark = Math.random().toString(36).slice(2, 8)
    return `${a.tagName.toLowerCase()}[${a.getAttribute('data-testid') ?? String(a.className).split(' ')[0]}]#${a.__phnMark}`
  })
}
const activeMark = (page: Page) => page.evaluate(() => {
  const a = document.activeElement as (HTMLElement & { __phnMark?: string }) | null
  return a?.__phnMark ? `${a.tagName.toLowerCase()}[${a.getAttribute('data-testid') ?? String(a.className).split(' ')[0]}]#${a.__phnMark}` : `unmarked:${a?.tagName.toLowerCase() ?? 'none'}`
})

/** THE FRAME SAMPLER: per animation frame, the layer root's identity (a mark on the element), the drawers' count and where the focus rests — for `ms` */
async function sampleLayers(page: Page, ms = 2600): Promise<() => Promise<{ roots: string[]; noRoot: number; maxDrawers: number; actives: string[]; frames: number }>> {
  await page.evaluate((duration) => {
    const w = window as unknown as { __phnLayers: unknown[]; __phnT0: number }
    w.__phnLayers = []
    w.__phnT0 = performance.now()
    const tick = () => {
      requestAnimationFrame(() => {
        setTimeout(() => {
          const root = document.querySelector<HTMLElement & { __phnMark?: string }>('[data-tor-layer]')
          if (root && !root.__phnMark) root.__phnMark = Math.random().toString(36).slice(2, 8)
          const a = document.activeElement as (HTMLElement & { __phnMark?: string }) | null
          w.__phnLayers.push({
            root: root?.__phnMark ?? null,
            drawers: document.querySelectorAll('.n-drawer').length,
            active: a?.__phnMark ?? (a?.hasAttribute('data-tor-layer') ? `root-unmarked` : (a?.tagName.toLowerCase() ?? 'none')),
          })
          if (performance.now() - w.__phnT0 < duration) tick()
        }, 0)
      })
    }
    tick()
  }, ms)
  return async () => {
    const s = (await page.evaluate(() => (window as unknown as { __phnLayers: { root: string | null; drawers: number; active: string }[] }).__phnLayers)) as { root: string | null; drawers: number; active: string }[]
    return {
      roots: [...new Set(s.map((x) => x.root).filter((x): x is string => !!x))],
      noRoot: s.filter((x) => x.root === null).length,
      maxDrawers: Math.max(...s.map((x) => x.drawers)),
      actives: [...new Set(s.map((x) => x.active))],
      frames: s.length,
    }
  }
}

test('item 4, the pane\'s titled keys at wide: with focus on the pane\'s bar, → steps to 2 / 2 by a replace, ← back, Shift+F toggles the full width, Escape runs the close ladder (both themes)', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    for (const theme of ['light', 'dark'] as const) {
      await setTheme(page, theme, reportUrl(own.id))
      await page.getByTestId('pane-tab-defects').click()
      await expect(page.locator(`${rowSel(own.defectId)} .dopen`)).toBeVisible()
      const rows = await displayedRows(page)
      expect(rows.length, 'the run lists its two rows').toBe(2)
      // a pointer pick of the FIRST displayed row (focus stays on the row's verb)
      await page.locator(`${rowSel(rows[0]!)} .dopen`).click()
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[0]!}$`))
      await expect(page.locator('.rp-right [data-testid="run-defect-detail"]')).toBeVisible()
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('1 / 2')
      // THE BAR's TITLES promise the keys (read, then held to them)
      await expect(page.getByTestId('defect-prev')).toHaveAttribute('title', 'Previous row (←)')
      await expect(page.getByTestId('defect-next')).toHaveAttribute('title', 'Next row (→)')
      await expect(page.getByTestId('defect-close')).toHaveAttribute('title', 'Close the detail (Esc)')
      await expect(page.getByTestId('defect-fullsize')).toHaveAttribute('title', 'Full size: the whole content area (Shift+F)')
      // focus on the pane's bar (the registry's posture)
      // focus on the pane's bar (the registry's posture) — ONCE: the keys chain from it (a step that crosses kinds re-creates the bar; the pane puts the focus back)
      await page.getByTestId('defect-close').focus()
      const onBar = async (where: string) => { expect(await page.evaluate(() => document.activeElement?.getAttribute('data-testid') ?? ''), `${theme}: ${where}: the focus is on the pane's bar`).toBe('defect-close') }
      const historyAtPick = await page.evaluate(() => history.length)
      await page.keyboard.press('ArrowRight')
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[1]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('2 / 2')
      expect(await page.evaluate(() => history.length), `${theme}: → replaced`).toBe(historyAtPick)
      await expect.poll(() => page.evaluate(() => document.activeElement?.getAttribute('data-testid') ?? ''), { message: `${theme}: the focus stays on the bar after →` }).toBe('defect-close')
      await page.keyboard.press('ArrowLeft')
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[0]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('1 / 2')
      // the step back crosses kinds (a suggestion's view to a defect's: the bar is re-created): the pane puts the focus back, so the chain continues
      await expect.poll(() => page.evaluate(() => document.activeElement?.getAttribute('data-testid') ?? ''), { message: `${theme}: the focus is back on the bar after ←` }).toBe('defect-close')
      clean(`${theme}: → steps, ← back`)
      // Shift+F: the tree column hides and returns; the URL and the history untouched
      await onBar('before Shift+F')
      await page.keyboard.press('Shift+F')
      await expect(page.locator('.rp-left')).toBeHidden()
      await expect(page.getByTestId('defect-fullsize')).toHaveClass(/\bon\b/)
      expect(await page.evaluate(() => history.length)).toBe(historyAtPick)
      await page.keyboard.press('Shift+F')
      await expect(page.locator('.rp-left')).toBeVisible()
      clean(`${theme}: Shift+F toggles the full width`)
      // THE LADDER: full width first, then the pick's dismissal (a replace)
      await page.keyboard.press('Shift+F')
      await expect(page.locator('.rp-left')).toBeHidden()
      await onBar('before the first Escape')
      await page.keyboard.press('Escape')
      await expect(page.locator('.rp-left')).toBeVisible()
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[0]!}$`))
      await expect(page.locator('.rp-right [data-testid="run-defect-detail"]')).toBeVisible()
      await onBar('before the second Escape')
      await page.keyboard.press('Escape')
      await expect(page).toHaveURL(/#tab=defects$/)
      await expect(page.locator('.rp-right [data-testid="run-defect-detail"]')).toHaveCount(0)
      expect(await page.evaluate(() => history.length), `${theme}: the dismissal replaced`).toBe(historyAtPick)
      clean(`${theme}: Escape runs the ladder`)
    }
  })
})

test('item 4, a step keeps the sheet open at 390 touch: after a tap into the body, ← → each step with ONE layer root across them and the focus kept; the pager\'s Next likewise (both themes)', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    for (const theme of ['light', 'dark'] as const) {
      await openTab(page, own, theme)
      const rows = await displayedRows(page)
      expect(rows.length).toBe(2)
      await page.locator(`${rowSel(rows[0]!)} .dopen`).tap()
      await expectPickSheet(page, own, rows[0]!)
      // a tap into the body, on a NEUTRAL spot (the section heading's text: a
      // control would take the focus for its own law) — the engine's open law
      // puts the focus on the layer root, one level above the frame: RETURNED
      const neutral = sheet(page).locator('.rp-rtests-h, .tor-sheet-body h2').first()
      await neutral.tap()
      await page.waitForTimeout(300)
      const focus0 = await markActive(page)
      console.log(`${theme}: after the tap into the body focus rests on ${focus0}`)
      const historyAtPick = await page.evaluate(() => history.length)
      const read = await sampleLayers(page, 3200)
      await page.keyboard.press('ArrowRight')
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[1]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('2 / 2')
      expect(await activeMark(page), `${theme}: the focus stays where → found it`).toBe(focus0)
      await page.keyboard.press('ArrowLeft')
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[0]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('1 / 2')
      expect(await activeMark(page), `${theme}: the focus stays where ← found it`).toBe(focus0)
      // the pager's Next verb: the tap's own focus move is the gesture's (under
      // mobile emulation a tap focuses no button: the focus stays on the
      // frame); the step itself moves it nowhere — to the frame or the verb, never away
      const next = sheet(page).getByTestId('defect-next')
      await next.tap()
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[1]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('2 / 2')
      // (the tap's own focus move is the browser's gesture law — the verb, the frame or the body: RETURNED with the pointer-open law; the STEP moves it nowhere, which the sampler's one layer shows)
      const afterNext = await activeMark(page)
      console.log(`${theme}: after the Next tap focus rests on ${afterNext}`)
      await page.waitForTimeout(600)
      const s = await read()
      console.log(`${theme}: ${s.frames} frames; layer roots seen across the three steps: ${s.roots.length} (${s.roots.join(', ')}); frames without a root: ${s.noRoot}; max concurrent drawers: ${s.maxDrawers}; activeElement marks: ${s.actives.join(' → ')}`)
      expect(s.frames, `${theme}: the sampler ran`).toBeGreaterThan(30)
      expect(s.roots.length, `${theme}: ONE layer root across the three steps (no pop and re-push)`).toBe(1)
      expect(s.noRoot, `${theme}: no frame without the sheet's layer`).toBe(0)
      expect(s.maxDrawers, `${theme}: one drawer at a time (no leave and enter motion)`).toBe(1)
      expect(await page.evaluate(() => history.length), `${theme}: the steps replaced`).toBe(historyAtPick)
      expect(await activeMark(page), `${theme}: the focus after the sampler is where the Next tap left it (the step moved it nowhere)`).toBe(afterNext)
      // the arrows act again after a tap back into the body (the gesture the engine's open law asks for), on the same layer: still one root, still stepping
      await neutral.tap()
      await page.waitForTimeout(300)
      await page.keyboard.press('ArrowLeft')
      await expect(page).toHaveURL(new RegExp(`#tab=defects&pick=${rows[0]!}$`))
      await expect(page.getByTestId('defect-pager-pos')).toHaveText('1 / 2')
      await expect(sheet(page)).toBeVisible()
      expect(await page.evaluate(() => document.querySelectorAll('[data-tor-layer]').length), `${theme}: still ONE layer root after the fourth step`).toBe(1)
      clean(`${theme}: the three steps, one layer, the focus kept`)
    }
  })
})

