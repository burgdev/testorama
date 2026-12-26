/**
 * THE REPORT'S ATTACHMENTS TAB BELOW 1024 (openspec fix-phone-tier-report-and-
 * picker-defects, design 1). THE FINDING (measured on the tip,
 * phn-spec-logs/cont/item1-attachments-preview): at 820 and 390 touch, in
 * both themes, 9 of 9 inputs on the tab's three rows (a click, Enter, a real
 * tap) opened NOTHING — the row banded, the hash stayed `#tab=attachments`,
 * no sheet mounted; the pick was view state whose one reader was the wide
 * plane's block. THE RULING: the Defects tab's landed shape on the sibling —
 * the pick is URL state at every tier (`pick=<id>`, the artifact's bare id:
 * its kind is the id's own grammar), and below 1024 a picked row opens the
 * report's ONE detail sheet carrying the wide plane's payload whole.
 *
 *   pin 1  at 390 touch, both themes: the file row and the two captures TAPPED
 *          open the sheet over the MOUNTED list ("Attachment preview", Back
 *          "Attachments", no title, the expanded chip inside, no pager
 *          cluster) on `#tab=attachments&pick=<id>`; browser Back returns to
 *          the list, Forward re-opens; the sheet's Back row is a dismissal (a
 *          replace: the history's length is unchanged)
 *   pin 2  the keyboard: Enter on the row opens; Escape closes through the
 *          URL; focus returns to the row
 *   pin 3  the entry state: the tab opens UNBANDED at 390, no sheet, the
 *          header back reads the runs list
 *   pin 4  the share link at every tier: `#tab=attachments&pick=<id>` opens
 *          the sheet at 390 and 820; a reload at 1440 opens the plane — and
 *          it is fix-report-deeplink-selection-race's journey pin (design §4
 *          P2): the share link lands as a same-document fragment navigation
 *          right after the bare report's first load, with the report view's
 *          chunk HELD (`holdReportChunk`) so the flat URL's resolver answers
 *          it while its first redirect is still pending — every run, not by
 *          the box's lottery; on that change's tip RED on every run (the
 *          report never opened), on its cure this pin's assertions unchanged
 *          and green
 *   pin 5  the kept pick: at wide a tab click keeps it unshown and its
 *          preview returns with the tab; on a phone, over the unshown pick,
 *          the Overview verb pushes the run-summary sheet and drops the pick,
 *          Back returns to the tab with the pick standing
 *   pin 6  the toggle: the picked row's second click drops the pick by a
 *          replace (the history's length unchanged)
 *   floors the sheet's Back row and the sheet's own box inside the viewport,
 *          MEASURED with elementFromPoint (never read off a style)
 *
 * THE JOURNEY'S RUN IS ITS OWN (design 8, hazard 1: never a seeded run,
 * whose badges other journeys count). Through the public API: a testrun
 * carrying GLOBAL artifacts — a stdout capture, a stderr capture and one
 * file attachment — finished, and hidden at the end. Both themes by the H1
 * recipe (ds-defects-floors.e2e.ts). The fetch guard (`clean`) reads at each
 * step.
 *
 * fix-narrow-tier-overflow (item 3, design 1.3 and design 5, P3.3) ADDS THE
 * CHIP VERBS' CELLS and a CSV file to the journey's run (a cell renders
 * three verbs at once: the rendered or source switch, the syntax toggle in
 * source mode, fullscreen, download; two for a plain text file). THE FINDING
 * on the tip: every island verb passed no `title` and no `aria-label` (the
 * wrapper span carried the text), so axe's `button-name` fired critical on
 * every mount (2 for a text file, 3 for CSV) at 390 touch, 820 touch, 1024
 * touch and 1440; and the chip's floor stood on a width line (max-width
 * 640), so at 820 touch (the sheet) and 1024 touch (the plane) the verbs hit
 * 24 by 24. THE RULING: every island verb passes `title` and `'aria-label'`
 * through its island-props (the wrapper's own title goes), and the four
 * floor declarations stand under (pointer: coarse). GATED, both themes, at
 * 390 touch (the sheet), 820 touch (the sheet), 1024 touch (the plane) and
 * 1440 with a mouse: axe `button-name` ZERO over the sheet or the plane's
 * chip; every verb's accessible name non-empty; under touch each verb hits
 * 44 by 44 and the main verb 44 tall; with a mouse the verbs stay 24 by 24
 * and the row 32; the FULLSCREEN header (opened by its verb; task 0.2's
 * reading) reads the same: axe zero over the fullscreen panel (its TESTID
 * `tor-fullscreen`; its id is `tor-fs-<uid>`: the spec lane's probe waited
 * for `#tor-fullscreen` and read a headless click that never opened — the
 * click opens it), its verbs named (openspec fix-attachment-viewer-ux: from
 * 1024 up Maximize joins them, the primitive's own, read apart). THE MUTANTS: m3-a one verb's two
 * keys dropped (axe 1); m3-b the
 * floor moved back to the width line (820 and 1024 touch); m3-c the floor
 * ungated (1440).
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'

// 390 touch: a phone viewport with a coarse pointer (the 44px floors' media
// query answers), reduced motion on (the pins read a settled layout; the
// sheet's slide is the UI pairs' evidence)
test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })

const VW = 390
const VH = 844
const PROJECT = 'demo'

interface OwnRun {
  id: string
  file: string
  stderr: string
  stdout: string
  /** fix-narrow-tier-overflow: a CSV file (three island verbs at once: the switch, the syntax toggle, fullscreen, download) */
  csv: string
}

/** one testrun with three global artifacts (the Attachments tab lists
 *  globals only: the file attachment and the two captures) and ONE passing
 *  result: a resultless run synthesizes no report, and the page's search-index
 *  fetch then 404s (the fetch guard's zero-failed-fetches law); a result also
 *  keeps the run off the fresh-run Meta default, so the Attachments tab's
 *  facts are the tab's own at every tier */
async function createOwnRun(page: Page): Promise<OwnRun> {
  const nonce = Date.now().toString(36)
  const now = Date.now()
  const made = await page.request.post(`/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: `journey-attachments-sheet#${nonce}`, title: 'Journey attachments sheet' },
  })
  expect(made.ok(), 'the journey creates its own testrun').toBe(true)
  const id = ((await made.json()) as { id?: string }).id
  expect(id, 'the created testrun carries its id').toBeTruthy()
  const posted = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
    data: [
      {
        uuid: `journey-attachments-sheet-pass-${nonce}`, name: 'artifacts/pass', fullName: 'com.journey.attachments.AttachmentsTest.pass',
        status: 'passed', stage: 'finished', start: now, stop: now + 400,
      },
    ],
  })
  expect(posted.ok(), 'the journey posts one passing result').toBe(true)
  const base = `/api/v1/projects/${PROJECT}/testruns/${id}/artifacts`
  const out = await page.request.post(base, { data: { kind: 'stdout', content: 'suite boot\nran 3 tests\n' } })
  expect(out.ok(), 'the journey posts a stdout capture').toBe(true)
  const err = await page.request.post(base, { data: { kind: 'stderr', content: 'warning: deprecated flag\n' } })
  expect(err.ok(), 'the journey posts a stderr capture').toBe(true)
  const file = await page.request.post(base, {
    multipart: { file: { name: 'ci-log.txt', mimeType: 'text/plain', buffer: Buffer.from(`CI log ${nonce}\nline two\n`) } },
  })
  expect(file.ok(), 'the journey posts a file attachment').toBe(true)
  const csv = await page.request.post(base, {
    multipart: { file: { name: 'rows.csv', mimeType: 'text/csv', buffer: Buffer.from('name,status,ms\nlogin,passed,120\ncheckout,failed,480\n') } },
  })
  expect(csv.ok(), 'the journey posts a CSV file attachment').toBe(true)
  const finished = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), 'the journey finishes its run').toBe(true)
  // the ids the tab's rows carry: the run's own artifact list, the tab's
  // source (the POST answers' shapes differ by kind: the list is the truth)
  const list = ((await (await page.request.get(base)).json()) as { data?: { artifacts?: { id: string; kind: string; name: string }[] } }).data?.artifacts ?? []
  const byKind = (kind: string) => {
    const hit = list.find((a) => a.kind === kind)
    expect(hit?.id, `the run lists its ${kind} artifact`).toBeTruthy()
    return hit!.id
  }
  // the two files by NAME (the list is newest first: the CSV posted last leads it)
  const byName = (name: string): string => {
    const hit = list.find((a) => a.kind === 'attachment' && a.name === name)
    expect(hit?.id, `the run lists its file ${name}`).toBeTruthy()
    return hit!.id
  }
  return { id: id!, file: byName('ci-log.txt'), stderr: byKind('stderr'), stdout: byKind('stdout'), csv: byName('rows.csv') }
}

/** leave no trace on the shared server: the run hidden — the call BOUNDED
 *  (5 s), so a cleanup outlives no test (fix round 1, the UI review's F3) */
const CLEANUP_TIMEOUT = 5_000
async function cleanOwnRun(page: Page, runId: string): Promise<void> {
  await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${runId}/hide`, { data: { reason: 'journey attachments sheet: hidden at the end' }, timeout: CLEANUP_TIMEOUT })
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

/** THE WINDOW, MADE DETERMINISTIC (fix-report-deeplink-selection-race, design
 *  §4 P2): the flat report URL's resolver (ProjectSpaceRedirect) redirects
 *  through a router.replace that awaits the report view's lazy chunk. Fired
 *  once per mount (that change's tip), a same-document fragment navigation
 *  landing while that chunk loads superseded it, and the page stayed on
 *  "Opening…" with the hash in the URL and nothing selected; the resolver
 *  answers that navigation too now. The hold keeps the report view's chunk
 *  requests pending from the page's first load: `reached` resolves once the
 *  resolver's redirect has ASKED for the chunk (its first replace is in
 *  flight), `release` lets the chunk land. Install before the bare report's
 *  goto; the fragment navigation goes between `reached` and `release`, so
 *  every run walks the race's own sequence. */
async function holdReportChunk(page: Page): Promise<{ reached: Promise<void>; release: () => Promise<void> }> {
  const CHUNK = /\/TestRunReportView-[^/]+\.(?:js|css)(?:\?.*)?$/
  let asked!: () => void
  const askedP = new Promise<void>((r) => { asked = r })
  let release!: () => void
  const held = new Promise<void>((r) => { release = r })
  await page.route(CHUNK, async (route) => {
    asked()
    await held
    await route.continue()
  })
  return {
    reached: Promise.race([
      askedP,
      new Promise<never>((_, reject) => setTimeout(() => reject(new Error('the resolver\'s redirect never asked for the report view\'s chunk: the window is not this cell\'s')), 15_000)),
    ]),
    release: async () => {
      release()
      await page.unrouteAll({ behavior: 'wait' })
    },
  }
}

const reportUrl = (id: string) => `/projects/${PROJECT}/testruns/${id}/report`
const rowSel = (id: string) => `[data-testid="run-global-row-${id}"]`

/** the sheet, portaled to body (the report/defects/cases contract's testid) */
const sheet = (page: Page) => page.getByTestId('detail-sheet')

async function openTab(page: Page, own: OwnRun, theme: 'light' | 'dark'): Promise<void> {
  await setTheme(page, theme, reportUrl(own.id))
  await page.getByTestId('pane-tab-attachments').click()
  await expect(page).toHaveURL(/#tab=attachments$/)
  await expect(page.locator(rowSel(own.file))).toBeVisible()
  await expect(page.locator(rowSel(own.stderr))).toBeVisible()
  await expect(page.locator(rowSel(own.stdout))).toBeVisible()
}

/** the sheet's facts at the pick of `id` (the expanded chip, its name) */
async function expectAttachmentSheet(page: Page, own: OwnRun, id: string, name: string): Promise<void> {
  await expect(page).toHaveURL(new RegExp(`#tab=attachments&pick=${id}$`))
  const dialog = sheet(page)
  await expect(dialog).toBeVisible()
  await expect(dialog).toHaveAttribute('aria-label', 'Attachment preview')
  const back = dialog.getByTestId('detail-sheet-back')
  await expect(back).toHaveText('Attachments')
  await expect(back).toHaveAttribute('aria-label', 'Back to Attachments')
  // M11: no title — the chip's summary row is the one heading
  await expect(dialog.locator('.tor-sheet-title')).toHaveCount(0)
  // no pager cluster: the tab has no step
  await expect(dialog.getByTestId('defect-pager-pos')).toHaveCount(0)
  await expect(dialog.getByTestId('defect-prev')).toHaveCount(0)
  await expect(dialog.getByTestId('report-pager-pos')).toHaveCount(0)
  // the wide plane's payload whole: the shared AttachmentChip expanded
  const preview = dialog.getByTestId('run-attachment-preview')
  await expect(preview).toBeVisible()
  await expect(preview.locator('.att').first()).toBeVisible()
  await expect(preview).toContainText(name)
  // the list stays mounted under the overlay (never unmounted, never a swap)
  await expect(page.getByTestId('run-attachments-body')).toHaveCount(1)
  for (const other of [own.file, own.stderr, own.stdout]) await expect(page.locator(rowSel(other))).toHaveCount(1)
  // the picked row is banded, its siblings are not
  await expect(page.locator(rowSel(id))).toHaveAttribute('aria-pressed', 'true')
  for (const other of [own.file, own.stderr, own.stdout].filter((x) => x !== id)) {
    await expect(page.locator(rowSel(other))).not.toHaveAttribute('aria-pressed', 'true')
  }
  // below 1024 there is no right plane; the sheet is the page
  await expect(page.locator('.rp-right')).toHaveCount(0)
}

/** the effective hit box of `sel`'s first match: from its centre, walk each
 *  way while elementFromPoint stays inside the control — a clipping ancestor
 *  or a later sibling painting over it shrinks the measure, as a finger
 *  would find it (the floors law; never a pseudo-element's computed height) */
async function hitBox(page: Page, sel: string): Promise<{ w: number; h: number }> {
  return page.evaluate(
    (s) => {
      const el = document.querySelector<HTMLButtonElement>(s)
      if (!el) return { w: -1, h: -1 }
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
      return { w, h }
    },
    sel,
  )
}

/** the sheet whole inside the viewport, its Back row hitting the 44px floor */
async function expectSheetFloors(page: Page, where: string): Promise<void> {
  const box = await page.evaluate(() => {
    const dialog = document.querySelector('[data-testid="detail-sheet"]')
    if (!dialog) return null
    const r = dialog.getBoundingClientRect()
    return { x: r.left, y: r.top, right: r.right, bottom: r.bottom }
  })
  expect(box, `${where}: the sheet is on the page`).toBeTruthy()
  expect(box!.x, `${where}: the sheet's left edge`).toBeGreaterThanOrEqual(0)
  expect(box!.y, `${where}: the sheet's top edge`).toBeGreaterThanOrEqual(0)
  expect(box!.right, `${where}: the sheet's right edge inside ${VW}`).toBeLessThanOrEqual(VW)
  expect(box!.bottom, `${where}: the sheet's bottom edge inside ${VH}`).toBeLessThanOrEqual(VH)
  expect(box!.right - box!.x, `${where}: the sheet spans the phone's width`).toBeGreaterThanOrEqual(VW - 1)
  const back = await hitBox(page, '[data-testid="detail-sheet"] [data-testid="detail-sheet-back"]')
  expect(back.w, `${where}: the Back row hits 44 wide`).toBeGreaterThanOrEqual(44)
  expect(back.h, `${where}: the Back row hits 44 tall`).toBeGreaterThanOrEqual(44)
  console.log(`${where}: floors ${JSON.stringify({ back })}; sheet ${JSON.stringify(box)}`)
}

/** the fixture's scope: the run is CREATED first (so the cleanup can hide
 *  it whatever the pin found), the pin runs on the finished fixture; the
 *  test's OWN error is kept and rethrown, and the cleanup runs bounded after
 *  it — it can neither hide it nor hang (fix round 1, the UI review's F3:
 *  the hide POST ran with no time left and its timeout PRINTED in the place
 *  of the first error) */
async function withOwnRun(page: Page, body: (own: OwnRun) => Promise<void>): Promise<void> {
  const own = await createOwnRun(page)
  let first: unknown
  try {
    await body(own)
  } catch (e) {
    first = e
  }
  try {
    await cleanOwnRun(page, own.id)
  } catch (e) {
    if (first === undefined) first = e
    else console.log(`the cleanup failed after the test's own error (kept, not printed in its place): ${String(e).slice(0, 160)}`)
  }
  if (first !== undefined) throw first
}

test('pin 1: at 390 touch, both themes, the file row and the two captures tapped open the sheet over the mounted list on #tab=attachments&pick=<id>; Back returns, Forward re-opens, the sheet\'s Back is a dismissal', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    clean('the journey\'s own run: a stdout capture, a stderr capture, a file attachment')
    for (const theme of ['light', 'dark'] as const) {
      await openTab(page, own, theme)

      // ── THE FILE row tapped. THE BEFORE (the tip): the tap banded the row
      // and painted NOTHING — no sheet, the hash unmoved; the facts are
      // logged so the red and the green read the same three lines
      await page.locator(rowSel(own.file)).tap()
      await page.waitForTimeout(500)
      console.log(`${theme}: after the tap -> ${JSON.stringify(await page.evaluate((sel) => ({
        hash: location.hash,
        sheets: document.querySelectorAll('[data-testid="detail-sheet"]').length,
        banded: !!document.querySelector(`${sel}[aria-pressed="true"]`),
      }), rowSel(own.file)))}`)
      await expectAttachmentSheet(page, own, own.file, 'ci-log.txt')
      // the modal law: the page beneath is inert (the strip, the Overview verb)
      await expect(page.locator('#app')).toHaveAttribute('inert', '')
      await expectSheetFloors(page, `${theme}: the file row's sheet`)
      clean(`${theme}: the file row's sheet`)

      // browser Back returns to the list where it was; Forward re-opens
      await page.goBack()
      await expect(page).toHaveURL(/#tab=attachments$/)
      await expect(sheet(page)).toBeHidden()
      await expect(page.locator(rowSel(own.file))).toBeVisible()
      await expect(page.locator(`${rowSel(own.file)}[aria-pressed="true"]`)).toHaveCount(0)
      await page.goForward()
      await expectAttachmentSheet(page, own, own.file, 'ci-log.txt')
      clean(`${theme}: Back to the list, Forward re-opens`)

      // Escape closes through the URL (the primitive's law; pin 2 reads the focus)
      await page.keyboard.press('Escape')
      await expect(page).toHaveURL(/#tab=attachments$/)
      await expect(sheet(page)).toBeHidden()

      // ── THE TWO CAPTURES tapped, each its own pick
      await page.locator(rowSel(own.stderr)).tap()
      await expectAttachmentSheet(page, own, own.stderr, 'stderr')
      await expectSheetFloors(page, `${theme}: the stderr capture's sheet`)
      clean(`${theme}: the stderr capture's sheet`)
      await sheet(page).getByTestId('detail-sheet-back').tap()
      await expect(page).toHaveURL(/#tab=attachments$/)
      await expect(sheet(page)).toBeHidden()
      await page.locator(rowSel(own.stdout)).tap()
      await expectAttachmentSheet(page, own, own.stdout, 'stdout')
      clean(`${theme}: the stdout capture's sheet`)

      // ── the sheet's Back row is a DISMISSAL, not a navigation: the segment
      // replaces away, the history's length is unchanged, and browser Back
      // lands on the entry BENEATH the tab's — never on the dismissed pick
      const historyAtPick = await page.evaluate(() => history.length)
      await sheet(page).getByTestId('detail-sheet-back').tap()
      await expect(page).toHaveURL(/#tab=attachments$/)
      await expect(sheet(page)).toBeHidden()
      expect(await page.evaluate(() => history.length), `${theme}: the dismissal added no entry`).toBe(historyAtPick)
      await page.goBack()
      await expect(page).toHaveURL((u) => !u.hash.includes('pick='))
      await expect(sheet(page)).toBeHidden()
      await expect(page.locator('[data-testid="run-attachments-body"] [aria-pressed="true"]')).toHaveCount(0)
      clean(`${theme}: the capture's sheet dismissed`)
    }
  })
})

test('pin 2: the keyboard at 390 — Enter on the row opens the sheet, Escape closes it through the URL, focus returns to that row', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    await openTab(page, own, 'light')
    await page.locator(rowSel(own.stderr)).focus()
    await page.keyboard.press('Enter')
    await expectAttachmentSheet(page, own, own.stderr, 'stderr')
    clean('Enter on the row opens the sheet')
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/#tab=attachments$/)
    await expect(sheet(page)).toBeHidden()
    // focus is back on the opener: that row
    await expect.poll(() => page.evaluate((sel) => document.activeElement?.matches(sel) ?? false, rowSel(own.stderr)), { message: 'focus returns to the row' }).toBe(true)
    clean('Escape closes the sheet, focus returns')
  })
})

test('pin 3: the Attachments tab opens UNBANDED at 390 with no pick in the URL — the list is the page, no sheet, no preview, the back reads the runs list', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    for (const theme of ['light', 'dark'] as const) {
      await setTheme(page, theme, `${reportUrl(own.id)}#tab=attachments`)
      await expect(page.locator(rowSel(own.file))).toBeVisible()
      await expect(page.locator('[data-testid="run-attachments-body"] [aria-pressed="true"]')).toHaveCount(0)
      await expect(page.locator('[data-testid="run-attachments-body"] .sel')).toHaveCount(0)
      await expect(sheet(page)).toHaveCount(0)
      await expect(page.locator('.rp-right')).toHaveCount(0)
      await expect(page).toHaveURL(/#tab=attachments$/)
      await expect(page.getByTestId('report-back-btn')).toHaveAttribute('title', 'Back to test runs')
      clean(`${theme}: the tab opens unbanded`)
    }
  })
})

test('pin 4: the share link at every tier — #tab=attachments&pick=<id> opens the sheet at 390 and 820; a reload at 1440 opens the plane, the row banded', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    const link = `${reportUrl(own.id)}#tab=attachments&pick=${own.file}`
    // the theme is set from a page that opens no sheet (appReady reads the
    // nav, which the open sheet's inert set hides); the link then lands as a
    // same-document fragment navigation, the report view's chunk held so the
    // flat URL's redirect is still pending (fix-report-deeplink-selection-race)
    const chunk = await holdReportChunk(page)
    await setTheme(page, 'light', reportUrl(own.id))
    await chunk.reached
    // 390 (this file's viewport): the sheet
    await page.goto(link)
    await chunk.release()
    await expectAttachmentSheet(page, own, own.file, 'ci-log.txt')
    clean('390: the share link opens the sheet')
    // 820: the sheet below wide
    await page.setViewportSize({ width: 820, height: 900 })
    await page.goto(link)
    await expectAttachmentSheet(page, own, own.file, 'ci-log.txt')
    clean('820: the share link opens the sheet')
    // 1440: a reload opens the right PLANE, the row banded, no sheet
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(link)
    await appReady(page)
    await expect(page.locator(rowSel(own.file))).toHaveAttribute('aria-pressed', 'true')
    const plane = page.locator('.rp-right [data-testid="run-attachment-preview"]')
    await expect(plane).toBeVisible()
    await expect(plane).toContainText('ci-log.txt')
    await expect(sheet(page)).toHaveCount(0)
    await expect(page).toHaveURL(new RegExp(`#tab=attachments&pick=${own.file}$`))
    await expect(page.locator('.rp-right [data-testid="run-defect-detail"]')).toHaveCount(0)
    await expect(page.getByTestId('report-back-btn')).toHaveAttribute('title', 'Back to the attachments list')
    clean('1440: the reload opens the plane')
  })
})

test('pin 5: the kept pick — at wide a tab click keeps it unshown and its preview returns with the tab; on a phone, over the unshown pick, the Overview verb pushes the run-summary sheet and drops the pick, Back returns', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    // WIDE: the strip is live over the preview's plane
    await page.setViewportSize({ width: 1440, height: 900 })
    await setTheme(page, 'light', `${reportUrl(own.id)}#tab=attachments`)
    await page.locator(rowSel(own.stdout)).click()
    await expect(page).toHaveURL(new RegExp(`#tab=attachments&pick=${own.stdout}$`))
    await expect(page.locator('.rp-right [data-testid="run-attachment-preview"]')).toBeVisible()
    clean('wide: the stdout capture picked')
    await page.getByTestId('pane-tab-meta').click()
    await expect(page).toHaveURL(new RegExp(`#tab=meta&pick=${own.stdout}$`))
    await expect(page.locator('[data-testid="run-attachment-preview"]')).toHaveCount(0)
    await expect(page.getByTestId('report-back-btn')).toHaveAttribute('title', 'Back to test runs')
    await page.getByTestId('pane-tab-attachments').click()
    await expect(page).toHaveURL(new RegExp(`#tab=attachments&pick=${own.stdout}$`))
    await expect(page.locator('.rp-right [data-testid="run-attachment-preview"]')).toBeVisible()
    await expect(page.locator(rowSel(own.stdout))).toHaveAttribute('aria-pressed', 'true')
    clean('wide: the preview returns with the tab')
    // THE PHONE: the shared link's shape — the pick beside another tab (the
    // sheet's inert set makes the strip unreachable below 1024 while the
    // pick is shown)
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto(`${reportUrl(own.id)}#tab=meta&pick=${own.stdout}`)
    await appReady(page)
    await expect(page.getByTestId('pane-tab-meta')).toHaveAttribute('aria-selected', 'true')
    await expect(sheet(page)).toHaveCount(0)
    clean('phone: the unshown pick under the Meta tab')
    const historyBefore = await page.evaluate(() => history.length)
    await page.getByTestId('report-overview-btn').tap()
    await expect(page).toHaveURL(/#tab=meta&summary$/)
    await expect(sheet(page)).toHaveAttribute('aria-label', 'Run overview')
    expect(await page.evaluate(() => history.length), 'the summary push added its entry').toBe(historyBefore + 1)
    clean('phone: the Overview push over the unshown pick')
    await page.goBack()
    await expect(page).toHaveURL(new RegExp(`#tab=meta&pick=${own.stdout}$`))
    await expect(sheet(page)).toBeHidden()
    await expect(page.getByTestId('pane-tab-meta')).toHaveAttribute('aria-selected', 'true')
    clean('phone: Back returns to the tab with the pick unshown')
  })
})

test('pin 6: the toggle at wide — the picked row\'s second click drops the pick by a replace (the history\'s length unchanged), the preview folds', async ({ page, clean }) => {
  await withOwnRun(page, async (own) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await setTheme(page, 'light', `${reportUrl(own.id)}#tab=attachments`)
    await page.locator(rowSel(own.file)).click()
    await expect(page).toHaveURL(new RegExp(`#tab=attachments&pick=${own.file}$`))
    await expect(page.locator('.rp-right [data-testid="run-attachment-preview"]')).toBeVisible()
    clean('wide: the file picked')
    const historyAtPick = await page.evaluate(() => history.length)
    await page.locator(rowSel(own.file)).click()
    await expect(page).toHaveURL(/#tab=attachments$/)
    await expect(page.locator('.rp-right [data-testid="run-attachment-preview"]')).toHaveCount(0)
    await expect(page.locator(`${rowSel(own.file)}[aria-pressed="true"]`)).toHaveCount(0)
    expect(await page.evaluate(() => history.length), 'the toggle replaced: no new entry').toBe(historyAtPick)
    // browser Back never re-opens the toggled-off pick
    await page.goBack()
    await expect(page).toHaveURL((u) => !u.hash.includes('pick='))
    clean('wide: the toggle dropped the pick')
  })
})

// ── fix-narrow-tier-overflow, item 3: the chip's verbs (design 1.3, P3.3) ───

/** every match of `sel`: its effective hit box (the sweep from its centre) and its painted box */
async function hitBoxes(page: Page, sel: string): Promise<{ hit: [number, number] | null; painted: [number, number]; name: string }[]> {
  return page.evaluate((s) => {
    const inside = (el: Element, x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    return [...document.querySelectorAll<HTMLElement>(s)].map((el) => {
      el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
      const r = el.getBoundingClientRect()
      const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
      const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
      const walk = (dx: number, dy: number, cx: number, cy: number) => {
        let n = 0
        while (n < 80 && inside(el, cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      let w = 0
      let h = 0
      let on: [number, number] | null = null
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(el, cx, cy)) continue
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
          on = [w, h]
        }
      }
      return { hit: on, painted: [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10], name: el.getAttribute('aria-label') ?? '' }
    })
  }, sel)
}

/** axe's `button-name` over `sel`: the violations, read back to their elements */
async function buttonNameFires(page: Page, sel: string): Promise<string[]> {
  const results = await new AxeBuilder({ page }).include(sel).withRules(['button-name']).analyze()
  return results.violations.flatMap((v) => v.nodes.map((n) => `${n.target.join(' ')} "${(n.html ?? '').slice(0, 80)}"`))
}

const CHIP_TIERS = [
  { name: '390 with touch', width: 390, height: 844, touch: true },
  { name: '820 with touch', width: 820, height: 1180, touch: true },
  { name: '1024 with touch', width: 1024, height: 768, touch: true },
  { name: '1440 with a mouse', width: 1440, height: 900, touch: false },
] as const

for (const tier of CHIP_TIERS) {
  test.describe(`fix-narrow-tier-overflow P3.3: the Attachments chip's verbs at ${tier.name}`, () => {
    test.use({ viewport: { width: tier.width, height: tier.height }, hasTouch: tier.touch, isMobile: tier.touch })

    for (const theme of ['light', 'dark'] as const) {
      test(`(${theme}): axe's button-name fires on nothing over the ${tier.width < 1024 ? 'sheet' : 'plane'} and the fullscreen; every verb is named; under touch each verb hits 44 by 44 and the main verb 44 tall; with a mouse the verbs stay 24 by 24 and the row 32`, async ({ page, clean }) => {
        test.setTimeout(120_000)
        const where = `${theme} ${tier.name}`
        await withOwnRun(page, async (own) => {
          // the CSV picked: the sheet below 1024, the plane from 1024
          await setTheme(page, theme, `${reportUrl(own.id)}#tab=attachments&pick=${own.csv}`)
          const hostSel = tier.width < 1024 ? '[data-testid="detail-sheet"]' : '.rp-right [data-testid="run-attachment-preview"]'
          const host = page.locator(hostSel).first()
          await expect(host, `${where}: the picked CSV's ${tier.width < 1024 ? 'sheet' : 'plane'}`).toBeVisible()
          const chip = host.locator('.att').first()
          await expect(chip, `${where}: the chip`).toBeVisible()
          await expect(chip.locator('.att-name'), `${where}: the CSV's chip`).toHaveText('rows.csv')
          expect(await page.evaluate((pointer) => matchMedia(`(pointer: ${pointer})`).matches, tier.touch ? 'coarse' : 'fine'), `${where}: the pointer is the media`).toBe(true)
          await page.waitForTimeout(300)

          // SOFT THROUGHOUT: every phase reads and logs its facts before the cell fails (the oracle reads axe, the hit
          // boxes and the fullscreen on the tip too); the cell is red when any fact is false
          // THE NAMES: every island verb's accessible name is non-empty (aria-label, its title beside it)
          const verbs = chip.locator('.att-actions button')
          const names = await verbs.evaluateAll((els) => els.map((b) => ({ aria: b.getAttribute('aria-label'), title: b.getAttribute('title'), wrapper: b.parentElement?.closest('span[title]')?.getAttribute('title') ?? null })))
          console.log(`${where}: the chip's ${names.length} verbs: ${JSON.stringify(names)}`)
          expect.soft(names.length, `${where}: the CSV renders its verbs`).toBeGreaterThanOrEqual(3)
          for (const [i, n] of names.entries()) {
            expect.soft(n.aria?.trim() ?? '', `${where}: verb ${i + 1} carries an accessible name (m3-a drops a verb's two keys)`).not.toBe('')
            expect.soft(n.title?.trim() ?? '', `${where}: verb ${i + 1} carries its title`).not.toBe('')
            expect.soft(n.wrapper, `${where}: verb ${i + 1}'s wrapper carries no title of its own (one tooltip: the verb's)`).toBeNull()
          }
          // AXE's button-name over the host: ZERO (the tip: 3 for a CSV)
          const fired = await buttonNameFires(page, hostSel)
          console.log(`${where}: axe button-name over the ${tier.width < 1024 ? 'sheet' : 'plane'}: ${fired.length} fired on ${JSON.stringify(fired.map((f) => f.split(' ')[0]))}`)
          expect.soft(fired, `${where}: axe's button-name fires on nothing over the chip's host (m3-a: one verb's keys dropped reads 1)`).toEqual([])

          // THE FLOOR by the pointer: under touch each verb 44 by 44 and the main verb 44 tall; with a mouse 24 by 24 and the row 32
          const rowBox = (await chip.locator('.att-row').first().boundingBox())!
          const verbSel = `${hostSel} .att:first-of-type .att-actions button`
          const boxes = await hitBoxes(page, verbSel)
          const mainBox = await chip.locator('.att-main').first().evaluate((el) => {
            const r = el.getBoundingClientRect()
            return [Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10]
          })
          console.log(`${where}: the row ${Math.round(rowBox.height * 10) / 10} tall; the main verb ${mainBox.join(' by ')}; the verbs ${JSON.stringify(boxes.map((b) => ({ name: b.name, hit: b.hit, painted: b.painted })))}`)
          expect.soft(boxes.length, `${where}: the verbs are on the page`).toBe(names.length)
          if (tier.touch) {
            for (const b of boxes) {
              expect.soft(b.hit, `${where}: "${b.name}" is on the page, hit from its centre`).not.toBeNull()
              expect.soft(b.hit![0], `${where}: "${b.name}" hits 44 wide (m3-b: the width line's floor never fired at 820 and 1024 touch)`).toBeGreaterThanOrEqual(44)
              expect.soft(b.hit![1], `${where}: "${b.name}" hits 44 tall`).toBeGreaterThanOrEqual(44)
            }
            expect.soft(mainBox[1], `${where}: the main verb stands 44 tall`).toBeGreaterThanOrEqual(44)
            expect.soft(Math.round(rowBox.height), `${where}: the row stands 48 tall`).toBe(48)
          } else {
            for (const b of boxes) {
              expect.soft(b.painted, `${where}: "${b.name}"'s painted box stays 24 square with a mouse (m3-c: the floor ungated)`).toEqual([24, 24])
              expect.soft(b.hit![0], `${where}: "${b.name}" hits 24 wide`).toBeGreaterThanOrEqual(24)
              expect.soft(b.hit![1], `${where}: "${b.name}" hits 24 tall`).toBeGreaterThanOrEqual(24)
            }
            expect.soft(Math.round(rowBox.height), `${where}: the row stays 32 tall with a mouse`).toBe(32)
          }

          // THE FULLSCREEN (task 0.2's reading): opened by its verb (the chip's fullscreen icon), its three verbs named
          const fsVerb = page.locator(`${hostSel} .att .att-actions button[aria-label^="Open "], ${hostSel} .att .att-actions span[title^="Open "] button`).first()
          await expect.soft(fsVerb, `${where}: the chip's fullscreen verb`).toBeVisible()
          if (await fsVerb.isVisible().catch(() => false)) {
            if (tier.touch) await fsVerb.tap()
            else await fsVerb.click()
          }
          const modal = page.locator('[data-testid="tor-fullscreen"]')
          await expect.soft(modal, `${where}: the fullscreen opens by its verb`).toBeVisible()
          await expect.soft(modal.locator('[data-testid="att-modal"]'), `${where}: the fullscreen carries the attachment's body`).toBeVisible()
          await page.waitForTimeout(400)
          // the chip's verbs: Close and, from 1024 up, Maximize are the primitive's own (openspec
          // fix-attachment-viewer-ux: the dialog form offers Maximize, the whole screen does not)
          const headVerbSel = '.tor-fs-actions button:not([data-testid="tor-fullscreen-close"]):not([data-testid="tor-fullscreen-max"])'
          const headVerbs = modal.locator(headVerbSel)
          const maximize = modal.getByTestId('tor-fullscreen-max')
          await expect.soft(maximize, `${where}: Maximize stands where the dialog does`).toHaveCount(tier.width >= 1024 ? 1 : 0)
          if (tier.width >= 1024) {
            const [box] = await hitBoxes(page, '[data-testid="tor-fullscreen-max"]')
            expect.soft(box?.name, `${where}: Maximize is named`).toBe('Maximize')
            if (tier.touch) expect.soft(box!.hit!.every((side) => side >= 44), `${where}: Maximize hits 44 by 44 (${box!.hit})`).toBe(true)
          }
          const headNames = await headVerbs.evaluateAll((els) => els.map((b) => ({ aria: b.getAttribute('aria-label'), title: b.getAttribute('title'), wrapper: b.parentElement?.closest('span[title]')?.getAttribute('title') ?? null })))
          console.log(`${where}: the fullscreen header's ${headNames.length} verbs: ${JSON.stringify(headNames)}`)
          // the header carries the chip's verbs MINUS fullscreen (it is the fullscreen): two for a CSV at rest, three in source mode
          expect.soft(headNames.length, `${where}: the header renders the chip's verbs but the fullscreen one (by source: the switch, the syntax toggle, the download)`).toBe(names.length - 1)
          for (const [i, n] of headNames.entries()) {
            expect.soft(n.aria?.trim() ?? '', `${where}: the header's verb ${i + 1} carries an accessible name`).not.toBe('')
            expect.soft(n.wrapper, `${where}: the header's verb ${i + 1}'s wrapper carries no title of its own`).toBeNull()
          }
          const headFired = await buttonNameFires(page, '[data-testid="tor-fullscreen"]')
          console.log(`${where}: axe button-name over the fullscreen: ${headFired.length} fired on ${JSON.stringify(headFired.map((f) => f.split(' ')[0]))}`)
          expect.soft(headFired, `${where}: axe's button-name fires on nothing over the fullscreen`).toEqual([])
          const headBoxes = await hitBoxes(page, `[data-testid="tor-fullscreen"] ${headVerbSel}`)
          console.log(`${where}: the fullscreen header's verbs ${JSON.stringify(headBoxes.map((b) => ({ name: b.name, hit: b.hit, painted: b.painted })))}`)
          if (tier.touch) {
            for (const b of headBoxes) {
              expect.soft(b.hit, `${where}: the header's "${b.name}" is on the page`).not.toBeNull()
              expect.soft(b.hit![0], `${where}: the header's "${b.name}" hits 44 wide`).toBeGreaterThanOrEqual(44)
              expect.soft(b.hit![1], `${where}: the header's "${b.name}" hits 44 tall`).toBeGreaterThanOrEqual(44)
            }
          } else {
            for (const b of headBoxes) expect.soft(b.painted, `${where}: the header's "${b.name}"'s painted box stays 24 square with a mouse`).toEqual([24, 24])
          }
          // close: the × is the primitive's (only when the fullscreen opened)
          if (await modal.isVisible().catch(() => false)) {
            await modal.getByTestId('tor-fullscreen-close').click()
            await expect.soft(modal, `${where}: the × closes the fullscreen`).toBeHidden()
          }
          clean(`${where}: zero failed fetches`)
        })
      })
    }
  })
}
