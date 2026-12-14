/**
 * audit-cells (add-frontend-audit task 4 — the standing suite's
 * JOURNEY tier): the regression-matter matrix cells from the sweep,
 * pinned in a REAL browser at the widths where the class was found.
 *
 *   cell 1  THE SWITCHER WIDTH (fix-mobile-parity-2, the owner's
 *           report 1): the breadcrumb project switcher's menu opens
 *           at 390 CONTENT-SIZED on its 240px floor with 44px rows,
 *           never the trigger's width — measured, not asserted from
 *           source (the unit pin in dashboardCrumb.spec.ts carries
 *           the props/CSS side; THIS is the measured side the audit
 *           owns). The 90vw-ceiling key never renders (S-C1) — no
 *           upper-bound assertion lives here.
 *           THE LEG WAITS ON THE TIER'S OWN ROWS
 *           (fix-journey-preexisting-reds): below 1024 the List is
 *           ul[data-testid="testrun-rows"] (TestRunTable.vue) and the
 *           table renders from 1024 (design-system, add-ui-page-anatomy:
 *           "List tables below 1024 render as TorListRow rows").
 *   cell 2  THE PILLS NEVER DROP (fix-mobile-parity-2, report 2; its
 *           law re-cut by openspec fix-web-red-set, Q16): the measured
 *           name ladder is driven FOR REAL by a self-seeded fixture
 *           (Σ over 10k, a status under 10k: the owner's case shape),
 *           every pill's RENDERED figure proven by a real box + no
 *           clip-path and cross-checked against the run's API counters
 *           so a stale-or-capped figure fails, not only a missing one;
 *           the row does not overflow at 390 and the rung it lands on
 *           is the FIRST that fits (never a named rung: the fixture
 *           once reached rung 2 and the product's own improvement,
 *           8b5dd946, retired that premise).
 *   cell 3  THE DARK CONTRAST PAIR (fix-status-contrast's ink ruling,
 *           pinned at unit level in statusContrast.spec.ts): the
 *           capsule numeral's RESOLVED browser colors clear 4.5:1 on
 *           the fill in dark theme — the sweep's contrast cells
 *           regression-matter exactly this resolved-value drift.
 *
 * Modeled on listsMobile.e2e: a dedicated touch context with the
 * zero-failed-fetches guard mirrored inline (the `clean` fixture
 * binds to the fixture page — the nav.e2e precedent).
 */
import { test, expect, appReady } from './helpers'
import type { Browser, Page } from '@playwright/test'

const VW = 390
const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

/** the audit's touch context: 390, coarse pointer, the fetch guard attached
 *  (a cell's second context passes its own viewport and pointer: the desktop
 *  tier of a cell measured at both tiers keeps the same guard) */
async function auditContext(browser: Browser, viewport: { width: number; height: number } = { width: VW, height: 844 }, touch = true) {
  const context = await browser.newContext({
    baseURL,
    viewport,
    hasTouch: touch,
    isMobile: touch,
  })
  const page = await context.newPage()
  const failures: string[] = []
  page.on('response', (r) => {
    if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) =>
    failures.push(`NETWORK ${r.method()} ${r.url()} ${r.failure()?.errorText ?? ''}`),
  )
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))
  return { context, page, failures }
}

/** the seeded ci-nightly#1 run's id (the visual suite's own resolution) */
async function nightlyRunId(page: Page): Promise<string> {
  const res = await page.request.get('/api/v1/projects/demo/testruns?limit=100')
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
  expect(run, 'ci-nightly#1 seeded on the journey server').toBeTruthy()
  return run!.id
}

/** THE PILLS FIXTURE (the opus fix round, re-read by fix-web-red-set
 *  Q16): the cell seeds its own surface once (idempotent by ref): a
 *  DEDICATED audit-pills project, never demo (a 19.8k-result run would
 *  move every other journey's seeded surface), one 19,839-result batch
 *  under the server's 20k batch cap (~25s the first seed, ~0.2s after).
 *  The counts ARE the owner's case shape: Σ over 10k with failed under
 *  10k, so at the compact rung failed's alias IS its full figure ("9,876")
 *  while Σ's truncates ("19.8k"), exactly the pair the icon-only
 *  regression would eat. Which rung the row lands on at 390 is the
 *  LADDER's measured answer, not the fixture's (it is rung 1 today: the
 *  five pills fill the 374px row with names off), and the cell pins the
 *  law, never the rung. */
const PILLS_PROJECT = 'audit-pills'
const PILLS_REF = 'audit-pills-rung2#1'
const PILLS_COUNTS = [
  { status: 'failed', n: 9876 },
  { status: 'broken', n: 4321 },
  { status: 'passed', n: 5432 },
  { status: 'skipped', n: 210 },
] as const

async function pillsRunId(): Promise<string> {
  const list = (await (await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns?limit=10`)).json()) as {
    data?: { id: string; externalRef?: string }[]
  }
  const existing = list.data?.find((r) => r.externalRef === PILLS_REF)
  if (existing) return existing.id
  const created = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ external_ref: PILLS_REF, title: 'Audit pills rung-2 fixture' }),
  })
  expect(created.ok, 'the fixture run creates').toBe(true)
  // the create answers the RAW testrun view (not an envelope) — the
  // demo seed's own `(data ?? body)` shape (web/scripts/demo-seed.sh)
  const createdBody = (await created.json()) as { id?: string; data?: { id: string } }
  const runId = createdBody.data?.id ?? createdBody.id ?? ''
  expect(runId, 'the create answers a run id').toBeTruthy()
  const results: unknown[] = []
  let seq = 0
  for (const { status, n } of PILLS_COUNTS) {
    for (let i = 0; i < n; i++) {
      seq += 1
      results.push({
        uuid: `audit-pills-${status}-${i}`,
        name: `audit pill ${status} #${String(seq).padStart(5, '0')}`,
        status,
        stage: 'finished',
        start: 1795470000000 + seq,
        stop: 1795470000000 + seq + 5,
      })
    }
  }
  const posted = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}/results`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(results),
  })
  expect(posted.ok, `the fixture results post as ONE ${results.length}-result batch (under the 20k batch cap)`).toBe(true)
  // the ingest of a ~19.8k batch can outlive the POST response — poll
  // the run's OWN counters to the expected total BEFORE finishing (a
  // finish that races an in-flight batch cancels it: the run would
  // sit empty and the cell would fail on a fixture, not on the app)
  const expectedTotal = PILLS_COUNTS.reduce((acc, c) => acc + c.n, 0)
  for (let poll = 0; poll < 60; poll++) {
    const detail = (await (await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}`)).json()) as {
      data?: { counters?: { total?: number } }
    }
    if ((detail.data?.counters?.total ?? 0) >= expectedTotal) break
    if (poll === 59) throw new Error(`the fixture batch never landed (counters ${JSON.stringify(detail.data?.counters)})`)
    await new Promise((r) => setTimeout(r, 1000))
  }
  const fin = await fetch(`${baseURL}/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}/finish`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ finish_reason: 'explicit' }),
  })
  expect(fin.ok, 'the fixture run finishes').toBe(true)
  return runId
}

/** open the report and settle on the status row */
async function openReport(page: Page, runId: string, project = 'demo'): Promise<void> {
  await page.goto(`/projects/${project}/testruns/${runId}/report`)
  await expect(page.getByTestId('results-tree-sidebar')).toBeVisible()
  await page.waitForTimeout(400) // the tree's first expansion settles
}

/** the popover ENTRANCE is a scale transform (tor-scale-pop) and
 *  the follower only applies the width clamp after its first layout —
 *  a single boundingBox() samples mid-flight geometry (773px
 *  pre-clamp, ~0.97× during the pop). Wait for two identical reads. */
async function settledWidth(page: Page, locator: ReturnType<Page['locator']>): Promise<number> {
  let prev = -1
  for (let i = 0; i < 25; i++) {
    const b = await locator.boundingBox()
    const w = b ? Math.round(b.width * 10) / 10 : 0
    if (w > 0 && w === prev) return w
    prev = w
    await page.waitForTimeout(100)
  }
  throw new Error('the menu geometry never settled')
}

test("the switcher at 390: the menu is CONTENT-SIZED on its 240px floor with 44px rows, never the trigger's width", async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/projects/demo/testruns')
  // THE LEG (fix-journey-preexisting-reds, a STALE CELL): below 1024 the
  // List is the two-line rows (TestRunTable.vue: ul[data-testid="testrun-rows"]);
  // the table this cell once waited on renders from 1024 (design-system
  // "List tables below 1024 render as TorListRow rows", add-ui-page-anatomy)
  await page.waitForSelector('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')

  // THE LANDED, MEASURED INVARIANT (fix-mobile-parity-2 + the
  // master's spec ruling): the switcher's mobile menu is
  // CONTENT-SIZED between a 240px FLOOR and a 90vw CEILING — with
  // consistentMenuWidth=false the menu does NOT copy the collapsed
  // crumb trigger (~74px — the original "73px dropdown" bug); it
  // holds the floor and sizes to content.
  //
  // SCOPE NOTE (the audit's honesty rule — the suite pins only
  // LANDED fixes): the ceiling's menuProps WIDTH key
  // (min(90vw, max-content)) does not survive Naive's own style
  // binding — that key is GONE (fix-audit-cluster-1 landed S-C1's
  // fix shape: the class-route clamp). The ceiling now renders as
  // .tor-switcher-menu's max-width — 90vw, tightening to the
  // anchor-safe 300px at the ≤640 tier (vueuc's select follower
  // takes no horizontal shift) — and the long-named audit probe
  // project clamps instead of measuring 859px. The mobile-panel
  // "under 90vw is a regression" law applies to panels WITHOUT a
  // content-sized grammar (S-C4's 38vw/84vw panels) — the spec's
  // scenario names both grammars so they agree.
  const trigger = page.getByTestId('project-switcher')
  const triggerWidth = (await trigger.boundingBox())!.width
  await trigger.click()
  const menu = page.locator('.tor-switcher-menu')
  await expect(menu).toBeVisible()
  const floorWidth = await settledWidth(page, menu)
  expect(floorWidth, `the 240px floor holds (got ${floorWidth}px)`).toBeGreaterThanOrEqual(240)
  expect(floorWidth, `never the trigger's width — the original 73px bug (trigger ${triggerWidth}px, menu ${floorWidth}px)`).toBeGreaterThan(triggerWidth + 40)
  // THE CEILING (fix-audit-cluster-1, S-C1's fix shape): the
  // pathological long name clamps to the mobile cap — never past
  // the viewport, never the unclamped 859px
  expect(floorWidth, `the mobile cap holds (got ${floorWidth}px)`).toBeLessThanOrEqual(300.5)
  // the menu's BOX inside the viewport (the ceiling's letter: the clamp
  // keeps the menu never past the edge, whatever its content)
  const mb = (await menu.boundingBox())!
  expect(mb.x, `the menu's left inside the viewport (${mb.x})`).toBeGreaterThanOrEqual(0)
  expect(mb.x + mb.width, `never past the viewport (right ${mb.x + mb.width})`).toBeLessThanOrEqual(VW + 0.5)

  // the 44px rows: the option AND the All-projects action
  const rowBox = await menu.locator('.n-base-select-option').first().boundingBox()
  expect(rowBox!.height, `the option row is a >=44px touch target (got ${rowBox!.height}px)`).toBeGreaterThanOrEqual(43.5)
  const allBox = await menu.locator('.switcher-all').boundingBox()
  expect(allBox!.height, `the All-projects action is a >=44px touch target (got ${allBox!.height}px)`).toBeGreaterThanOrEqual(43.5)
  await page.keyboard.press('Escape')
  await expect(menu).toBeHidden()

  expect(failures, 'switcher cell: zero failed fetches').toEqual([])
  await context.close()
})

// THE LAW (openspec fix-web-red-set, design 5, Q16; the quarantine's
// rung-2 premise was retired by the product's own improvement, 8b5dd946:
// the five pills fit the 374px row at rung 1 since the selected sum chip
// stopped growing, so a cell that pins a rung pins the fixture, not the
// product): at 390 the report's status row does not overflow, every pill
// keeps a real rendered figure that reads the API counters, and the rung
// the row lands on is the FIRST that fits.
test('the report status pills at 390: every pill keeps a real rendered figure on the first rung that fits', async ({ browser }) => {
  test.setTimeout(180_000) // the one-time fixture seed measured ~30s (POST + counter settle); idempotent afterwards
  const { context, page, failures } = await auditContext(browser)
  const runId = await pillsRunId()
  await openReport(page, runId, PILLS_PROJECT)

  // The row is a TorStatusCounts group on the MEASURED name ladder
  // (TestRunReportView.vue:3826: name auto, overflow scroll, so the
  // allowed rungs are 0 names+full, 1 names off, 2 compact, never wrap;
  // useNameFit.ts measure: the FIRST allowed rung whose overflow is at
  // most 1px). The ladder's fact is the landed rung FITTING: the row is
  // waited on that fact (a rung of 0 written before the ResizeObserver's
  // probe is a transient, never the oracle)
  const row = page.locator('.rp-statusrow')
  await expect(row).toBeVisible()
  await expect
    .poll(async () => row.evaluate((el) => el.scrollWidth - el.clientWidth), {
      message: 'the ladder settled: the landed rung does not overflow at 390',
    })
    .toBeLessThanOrEqual(1)
  const rung = Number(await row.getAttribute('data-rung'))
  expect([0, 1, 2], `the landed rung is one of this host's allowed rungs (got ${rung})`).toContain(rung)
  // THE FIRST THAT FITS, measured in the page the way the product measures
  // it: the probe writes data-rung and reads scrollWidth against
  // clientWidth, then restores the landed rung (one synchronous task:
  // nothing paints in between, the shape useNameFit.measure runs in). The
  // rung below overflows by more than the ladder's 1px tolerance, or the
  // landed rung is the ladder's first
  const fit = await row.evaluate((el, landed) => {
    const overflowAt = (r: number) => {
      el.dataset.rung = String(r)
      return el.scrollWidth - el.clientWidth
    }
    const landedPx = overflowAt(landed)
    const belowPx = landed > 0 ? overflowAt(landed - 1) : null
    el.dataset.rung = String(landed)
    return { landedPx, belowPx }
  }, rung)
  expect(fit.landedPx, `rung ${rung}: the row does not overflow at 390`).toBeLessThanOrEqual(1)
  if (rung > 0) {
    expect(fit.belowPx, `rung ${rung - 1} overflows at 390 by more than 1px, so rung ${rung} is the FIRST that fits`).toBeGreaterThan(1)
  }

  const pills = row.locator('.pill')
  await expect(pills.first()).toBeVisible()
  const count = await pills.count()
  expect(count, 'the status row renders its pills').toBeGreaterThanOrEqual(5)

  // the run's counters: the cross-check that makes this cell able to fail
  // (a stale or capped figure fails, not only a missing one)
  const detail = (await (await page.request.get(`/api/v1/projects/${PILLS_PROJECT}/testruns/${runId}`)).json()).data as {
    counters: Record<string, number>
  }
  const STATUS_OF: Record<string, string> = { total: 'total', failed: 'failed', broken: 'broken', passed: 'passed', skipped: 'skipped' }
  /** the compact alias of a figure (lib/format.ts compactCount: truncate to
   *  one decimal in thousands, never round; a sub-10k figure IS its full
   *  numeral) */
  const compactOf = (n: number) => (n < 10000 ? n.toLocaleString('en-US') : `${Math.floor((n / 1000) * 10) / 10}k`)

  // EVERY PILL KEEPS A REAL RENDERED FIGURE, proven as a REAL BOX, not a
  // visibility technicality: Playwright counts a 1px clipped box as visible
  // and toHaveText reads hidden text, so the DOM-level drop (the icon-only
  // regression) is caught by GEOMETRY. Since fix-mobile-parity-2 every pill
  // carries TWO figures (TorStatusCount.vue:116 to :119): the full numeral
  // and the compact alias, the alias aria-hidden; the rung CSS owns which
  // one the eye sees (the full one at rungs 0 and 1, the alias at rung 2,
  // the other in the sr-only recipe: 1px, clipped). Exactly one is
  // rendered, and it reads the API counter.
  for (let i = 0; i < count; i++) {
    const pill = pills.nth(i)
    const status = (await pill.getAttribute('class') ?? '').split(/\s+/).map((c) => STATUS_OF[c]).find(Boolean)
    expect(status, `pill ${i} names a status`).toBeTruthy()
    const apiCount = detail.counters[status!]
    expect(typeof apiCount, `pill ${i} (${status}): the run's counter is a number`).toBe('number')
    const rendered = await pill.evaluate((el) =>
      Array.from(el.querySelectorAll<HTMLElement>('.tsc-full, .tsc-compact'))
        .map((f) => {
          const cs = getComputedStyle(f)
          return { kind: f.classList.contains('tsc-full') ? 'full' : 'compact', text: f.textContent ?? '', w: f.getBoundingClientRect().width, cs }
        })
        .filter((f) => f.cs.display !== 'none' && f.cs.clipPath === 'none' && f.cs.visibility !== 'hidden' && f.w >= 4)
        .map((f) => ({ kind: f.kind, text: f.text })),
    )
    expect(rendered, `pill ${i}: exactly one rendered figure at rung ${rung} (a 1px sr-only clip-box is NOT a rendered figure)`).toHaveLength(1)
    expect(rendered[0]!.kind, `pill ${i}: the rendered figure is the ${rung === 2 ? 'compact alias' : 'full numeral'} at rung ${rung}`).toBe(rung === 2 ? 'compact' : 'full')
    expect(rendered[0]!.text, `pill ${i} (${status}): the rendered figure reads the API counter ${apiCount}`).toBe(rung === 2 ? compactOf(apiCount) : apiCount.toLocaleString('en-US'))
    // the full figure always carries the API counter (sr-only at rung 2,
    // still attached and still read)
    await expect(pill.locator('.tsc-full'), `pill ${i}: the full figure carries the API counter`).toHaveText(apiCount.toLocaleString('en-US'))
  }
  // the owner's exact case shape (fix-mobile-parity-2, report 2): a
  // status UNDER 10k never truncates, whatever the rung; Σ over 10k
  // truncates only on the compact rung
  const failed = detail.counters.failed ?? 0
  expect(failed, 'the fixture keeps failed under 10k').toBeLessThan(10000)
  await expect(row.locator('.pill.failed .tsc-compact')).toHaveText(failed.toLocaleString('en-US'))
  expect((detail.counters.total ?? 0), 'the fixture keeps Σ over 10k').toBeGreaterThanOrEqual(10000)
  await expect(row.locator('.pill.total .tsc-compact'), 'the Σ alias is the truncated figure').toHaveText(compactOf(detail.counters.total))

  expect(failures, 'pills cell: zero failed fetches').toEqual([])
  await context.close()
})

test('the dark-theme status pair: the capsule numeral clears 4.5:1 on its fill (the resolved ink ruling)', async ({ browser }) => {
  const context = await browser.newContext({ baseURL, viewport: { width: 1440, height: 900 } })
  const page = await context.newPage()
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.addInitScript(() => {
    try {
      localStorage.setItem('testorama.theme', 'dark')
    } catch {
      /* private mode: falls back to the emulated scheme */
    }
  })
  const runId = await nightlyRunId(page)
  await openReport(page, runId)
  // the theme applied (the html carries the dark data attribute)
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')

  // measure the RESOLVED pair in the page: the figure's ink vs the
  // nearest non-transparent ancestor fill (the capsule), WCAG 2.x math
  const ratio = await page.evaluate((statusClass) => {
    const pill = document.querySelector(`.rp-statusrow .pill.${statusClass}`)
    if (!pill) throw new Error(`the ${statusClass} pill is missing`)
    const fig = pill.querySelector<HTMLElement>('.tsc-full, .tsc-compact')
    if (!fig) throw new Error('the figure is missing')
    const parse = (c: string): [number, number, number, number] | null => {
      const m = /rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)(?:[,\s/]+([\d.]+))?\)/.exec(c)
      return m ? [+m[1]!, +m[2]!, +m[3]!, m[4] === undefined ? 1 : +m[4]] : null
    }
    let node: HTMLElement | null = fig
    let bg: [number, number, number, number] | null = null
    while (node && node !== document.documentElement) {
      const c = getComputedStyle(node).backgroundColor
      const p = parse(c)
      if (p && p[3] > 0) {
        bg = p
        break
      }
      node = node.parentElement
    }
    const ink = parse(getComputedStyle(fig).color)
    if (!bg || !ink) throw new Error(`unresolvable pair: ink=${ink} bg=${bg}`)
    // composite any alpha over the canvas chain is approximated by the
    // walk above (the capsule law: an OPAQUE fill — alpha 1 expected)
    const lum = (r: number, g: number, b: number) => {
      const f = (v: number) => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      }
      return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
    }
    const l1 = lum(ink[0], ink[1], ink[2])
    const l2 = lum(bg[0], bg[1], bg[2])
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
  }, 'failed')

  expect(ratio, `the failed capsule's numeral clears 4.5:1 in dark (measured ${ratio.toFixed(2)}:1)`).toBeGreaterThanOrEqual(4.5)

  // the Σ pill's neutral pair too (the audit's dark pair is a PAIR of
  // pills: the status hue and the neutral total)
  const totalRatio = await page.evaluate(() => {
    const pill = document.querySelector('.rp-statusrow .pill.total')
    const fig = pill?.querySelector<HTMLElement>('.tsc-full, .tsc-compact')
    if (!pill || !fig) throw new Error('the total pill/figure is missing')
    const parse = (c: string): [number, number, number, number] | null => {
      const m = /rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)(?:[,\s/]+([\d.]+))?\)/.exec(c)
      return m ? [+m[1]!, +m[2]!, +m[3]!, m[4] === undefined ? 1 : +m[4]] : null
    }
    let node: HTMLElement | null = fig
    let bg: [number, number, number, number] | null = null
    while (node && node !== document.documentElement) {
      const p = parse(getComputedStyle(node).backgroundColor)
      if (p && p[3] > 0) {
        bg = p
        break
      }
      node = node.parentElement
    }
    const ink = parse(getComputedStyle(fig).color)
    if (!bg || !ink) throw new Error('unresolvable pair')
    const lum = (r: number, g: number, b: number) => {
      const f = (v: number) => {
        const s = v / 255
        return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
      }
      return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
    }
    const l1 = lum(ink[0], ink[1], ink[2])
    const l2 = lum(bg[0], bg[1], bg[2])
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
  })
  expect(totalRatio, `the Σ capsule's numeral clears 4.5:1 in dark (measured ${totalRatio.toFixed(2)}:1)`).toBeGreaterThanOrEqual(4.5)

  await context.close()
})

/** THE SWEEP'S OWN RESOLUTION (the failed result for the S-C2 cells):
 *  the newest finished run's first failed/broken result — exactly
 *  what the sweep materializes for the report-external cell (the
 *  overflow class was measured on THIS result's traceback). */
async function sweepFailedResult(page: Page): Promise<{ run: string; result: string }> {
  const runs = (await (await page.request.get('/api/v1/projects/demo/testruns?limit=100')).json()) as {
    data?: { id: string; counters?: { total?: number } }[]
  }
  const finished = runs.data?.find((r) => (r.counters?.total ?? 0) > 0)
  expect(finished, 'a finished demo run').toBeTruthy()
  const res = (await (await page.request.get(`/api/v1/projects/demo/testruns/${finished!.id}/results?limit=200`)).json()) as {
    data?: { id: string; status: string }[]
  }
  const failed = res.data?.find((r) => r.status === 'failed' || r.status === 'broken') ?? res.data?.[0]
  expect(failed, 'a failed result on the finished run').toBeTruthy()
  return { run: finished!.id, result: failed!.id }
}

test('the overflow-uniformity cells at 390: report-external and report-compare never scroll sideways (S-C2)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  const { run, result } = await sweepFailedResult(page)

  // BEFORE (smoke-9255f74c): report-external scrollWidth 669 > 390
  // (the traceback island held at the longest code line), report-
  // compare 396 (the head's nowrap texts could not shrink). AFTER:
  // documentElement.scrollWidth == the viewport — measured, the
  // sweep's own gate.
  await page.goto(`/projects/demo/testruns/${run}/report/external/${result}`)
  await page.waitForSelector('[data-testid="report-external"]')
  await page.waitForTimeout(800)
  let sw = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(sw, `report-external never scrolls sideways (scrollWidth ${sw} > 390)`).toBeLessThanOrEqual(390)

  await page.goto(`/testruns/${run}/report/compare-awesome-testorama`)
  await page.waitForTimeout(1500)
  sw = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(sw, `report-compare never scrolls sideways (scrollWidth ${sw} > 390)`).toBeLessThanOrEqual(390)

  expect(failures, 'overflow cells: zero failed fetches').toEqual([])
  await context.close()
})

test('the new-dashboard popover at 390 spans >=90vw (S-C4, the >=90vw law for panels WITHOUT a content-sized grammar)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/spaces/general/projects/demo/dashboards/manage')
  await page.waitForSelector('[data-testid="new-dashboard"]')

  // BEFORE: 0.841 (84vw — a 300px form in a 390 viewport); AGAIN since
  // 2b5bb950 (83.6vw: the tier's rule was a min() of the desktop width).
  // AFTER: the ≤640 tier spans 92vw. THE PANEL OF RECORD is the engine's
  // card (fix-journey-preexisting-reds, cell 2 re-pinned): the popover
  // rides ui/TorPopover since law L38 — the form is the testid'd content,
  // .tor-pop is the panel's box, the content plus the card's own padding
  // and border (design-system "The mobile panel widths follow the two
  // grammars"). The old cell waited on the raw Naive popover's class,
  // retired with the engine, so its law never ran. The width is read
  // SETTLED (the entrance is a scale transform), never after a fixed sleep.
  await page.getByTestId('new-dashboard').click()
  const panel = page.locator('.tor-pop:has([data-testid="new-dashboard-popover"])')
  await expect(panel).toBeVisible()
  const width = await settledWidth(page, panel)
  const ratio = width / VW
  expect(ratio, `the popover panel spans >=90vw at 390 (got ${(ratio * 100).toFixed(1)}vw, ${width}px)`).toBeGreaterThanOrEqual(0.9)
  // inside the viewport, and the page not widened (law L38: an open panel
  // never widens the page)
  const box = (await panel.boundingBox())!
  expect(box.x, `the panel's left inside the viewport (${box.x})`).toBeGreaterThanOrEqual(0)
  expect(box.x + box.width, `the panel's right inside the viewport (${box.x + box.width})`).toBeLessThanOrEqual(VW + 0.5)
  expect(await page.evaluate(() => document.documentElement.scrollWidth), 'the open panel never widens the page').toBeLessThanOrEqual(VW)
  await page.keyboard.press('Escape')
  await expect(panel).toBeHidden()

  expect(failures, 'popover cell: zero failed fetches').toEqual([])
  await context.close()

  // THE DESKTOP TIER keeps the 300px density: the form plus the card's
  // 12px padding and 1px border a side (326 on the tip; a tier's width
  // applied at every width would read far past this)
  const { context: desktop, page: dpage, failures: dfailures } = await auditContext(browser, { width: 1440, height: 900 }, false)
  await dpage.goto('/spaces/general/projects/demo/dashboards/manage')
  await dpage.waitForSelector('[data-testid="new-dashboard"]')
  await dpage.getByTestId('new-dashboard').click()
  const dpanel = dpage.locator('.tor-pop:has([data-testid="new-dashboard-popover"])')
  await expect(dpanel).toBeVisible()
  const dwidth = await settledWidth(dpage, dpanel)
  expect(dwidth, `at 1440 the panel keeps the 300px density (got ${dwidth}px)`).toBeLessThan(340)
  await desktop.close()
  expect(dfailures, 'popover cell at 1440: zero failed fetches').toEqual([])
})

/** THE SWEEP (fix-journey-preexisting-reds, cell 3 re-pinned; design-system
 *  "The coarse-pointer floor reaches the named sites"): every interactive
 *  element of the audit's INT selector that renders a box, measured where a
 *  TAP LANDS and in a position where its own box lies WHOLLY between the
 *  sticky top bar and the bottom tab bar. Pass A is the page at rest (the
 *  old cell's world); the later passes page the registry's one scroller
 *  ([data-testid="defect-list"]) down; chrome inside a bar is measured at
 *  rest; a strip's item off to the side is scrolled into reach by its own
 *  strip. Each pass waits on the scroll POSITION as a fact — two equal
 *  reads a frame apart — never on a fixed sleep (journey-battery "A journey
 *  waits on a stable fact"). THE HIT: from the control's centre (floored AND
 *  ceiled — a fractional edge costs no pixel) a 1px walk each way while
 *  `document.elementFromPoint` resolves inside the control, its ::before
 *  band included (ds-defects-floors' hitBox; coarseFloor.vis.ts's sweepOf):
 *  an ancestor's clip or a later sibling's band reads shorter, as a finger
 *  would find it, where the computed style still reads 44. THE LAW: 44 tall
 *  for all; 44 wide too where the control renders no VISIBLE text (an
 *  icon-only trigger); a text control keeps its own width. THE WORLD, stated:
 *  an element the viewport shows that no pass frees whole between the bars
 *  is `neverFree` (a finding, never a pass); one with a box the viewport
 *  never shows is `outOfReach` (the skip link: off-screen until focused). */
interface Sweep {
  /** the controls measured between the bars */
  measured: number
  /** rendered with a box, never shown by the viewport in any pass */
  outOfReach: string[]
  /** shown by the viewport, never freed whole between the bars by any scroll */
  neverFree: string[]
  /** under 44 tall, or with no point of its own at its centre */
  underTall: string[]
  /** icon-only (no visible text) and under 44 wide */
  iconOnlyUnderWide: string[]
}
async function sweepFloor(page: Page, only?: string): Promise<Sweep> {
  return page.evaluate(async (only) => {
    const INT = 'button, a[href], input, select, textarea, summary, [role="combobox"], [role="button"], [role="tab"], [role="switch"], [role="checkbox"], [role="menuitem"], [role="option"]'
    const HIDDEN = '.tor-sr, .sr-only, [aria-hidden="true"], .visually-hidden'
    const CHROME = 'header.topbar, [data-testid="bottom-bar"]'
    const raf = () => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done())))
    const describe = (el: Element) => {
      const tid = (el as HTMLElement).dataset?.testid
      const name = (el.getAttribute('aria-label') || el.getAttribute('title') || el.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 36)
      return `${el.tagName.toLowerCase()}${tid ? `[${tid}]` : ''} "${name}"`
    }
    // a text control keeps its own width; an icon-only trigger (no VISIBLE
    // text: every text node hidden, or with no range box) stands 44 wide too
    const visibleText = (el: Element): boolean => {
      const tw = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
      for (let n = tw.nextNode(); n; n = tw.nextNode()) {
        const t = n.textContent!.trim()
        const host = n.parentElement
        if (!t || !host || host.closest(HIDDEN)) continue
        const cs = getComputedStyle(host)
        if (cs.display === 'none' || cs.visibility === 'hidden') continue
        const range = document.createRange()
        range.selectNodeContents(n)
        const rect = range.getBoundingClientRect()
        if (rect.width >= 2 && rect.height >= 2) return true
      }
      return false
    }
    const vw = document.documentElement.clientWidth
    const vh = window.innerHeight
    const bars = () => ({ top: document.querySelector('header.topbar')?.getBoundingClientRect().bottom ?? 0, bottom: document.querySelector('[data-testid="bottom-bar"]')?.getBoundingClientRect().top ?? vh })
    const scroller = document.querySelector<HTMLElement>('[data-testid="defect-list"]')
    const els = Array.from(document.querySelectorAll(INT)).filter((el) => !only || el.matches(only))
    const done = new Set<Element>()
    const seen = new Set<Element>()
    const out: Sweep = { measured: 0, outOfReach: [], neverFree: [], underTall: [], iconOnlyUnderWide: [] }
    let y = 0
    for (let pass = 0; pass < 40; pass++) {
      if (scroller) scroller.scrollTop = y
      // the pass waits on the scroll POSITION as a fact: two equal reads a
      // frame apart (a smooth scroller would still be moving two frames
      // later; a settled one costs two frames)
      let at = -1
      for (let i = 0; i < 120; i++) {
        await raf()
        const nowAt = scroller ? scroller.scrollTop : 0
        if (nowAt === at) break
        at = nowAt
      }
      if (scroller) y = scroller.scrollTop // the browser clamps it at the end
      const b = bars()
      for (const el of els) {
        if (done.has(el)) continue
        const cs = getComputedStyle(el)
        if (cs.display === 'none' || cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue
        if (!el.isConnected) continue // a windowed list unmounts its rows
        let r = el.getBoundingClientRect()
        if (r.width < 1 || r.height < 1) continue
        if (!(r.right > 0 && r.left < vw && r.bottom > 0 && r.top < vh)) continue
        seen.add(el)
        const chrome = !!el.closest(CHROME)
        const betweenBars = () => r.top >= b.top && r.bottom <= b.bottom
        if (!chrome && !betweenBars()) continue // partly under a bar here: a later pass frees it
        if (r.left < 0 || r.right > vw) {
          // a strip's item off to the side: its own strip scrolls it into reach, as a thumb would
          el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
          await raf()
          r = el.getBoundingClientRect()
          if (!(r.left >= 0 && r.right <= vw) || (!chrome && !betweenBars())) continue
        }
        done.add(el)
        const inside = (x: number, y2: number) => {
          const hit = document.elementFromPoint(x, y2)
          return !!hit && (hit === el || el.contains(hit))
        }
        const cxs = [Math.floor(r.left + r.width / 2), Math.ceil(r.left + r.width / 2)]
        const cys = [Math.floor(r.top + r.height / 2), Math.ceil(r.top + r.height / 2)]
        const walk = (dx: number, dy: number, cx: number, cy: number) => {
          let n = 0
          while (n < 120 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
          return n
        }
        let w = 0
        let h = 0
        let centred = false
        for (const cx of cxs) {
          for (const cy of cys) {
            if (!inside(cx, cy)) continue
            centred = true
            w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
            h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
          }
        }
        out.measured += 1
        const own = `${Math.round(r.width)}x${Math.round(r.height)}`
        if (!centred || h < 44) out.underTall.push(`${describe(el)} own ${own} hit ${w}x${h}`)
        else if (!visibleText(el) && w < 44) out.iconOnlyUnderWide.push(`${describe(el)} own ${own} hit ${w}x${h}`)
      }
      if (!scroller || scroller.scrollTop + scroller.clientHeight >= scroller.scrollHeight - 1) break
      y += Math.max(120, Math.floor((b.bottom - b.top) / 2))
    }
    for (const el of els) {
      if (done.has(el) || seen.has(el) || !el.isConnected) continue
      const cs = getComputedStyle(el)
      if (cs.display === 'none' || cs.visibility === 'hidden' || Number(cs.opacity) === 0) continue
      const r = el.getBoundingClientRect()
      if (r.width < 1 || r.height < 1) continue
      out.outOfReach.push(describe(el))
    }
    for (const el of seen) if (!done.has(el)) out.neverFree.push(describe(el))
    return out
  }, only)
}

// THE QUARANTINE IS LIFTED (openspec test-strategy "A bulk quarantine is a
// dated, owned list that only shrinks"; fix-journey-preexisting-reds, cell 3
// re-pinned): quarantined on 2026-11-28 (54cadef6) on its OWN-BOX measure, 39
// boxes under 44. The landed rulings replaced that measure with the
// hit-area floor (the .tor-hit band: "the button family extends its HIT
// area, never its box"), and under it the one class left on this surface
// was the filter bar's four icon-only actions, 24 wide (D-B) — fixed in its
// zone (TorFilter.vue's coarse rule). The cell's leg had died under the
// annotation too: the hand search input it waited on retired with the one
// TorFilterBar (add-ui-page-anatomy lane B). The annotation and this block
// went together (scripts/check-quarantine.sh reads both); the cell runs,
// and the coarse rule dropped from TorFilter.vue reds it naming the four.
test('the coarse-pointer floor at 390 on the defects surface: every interactive box in reach has a 44px hit, tall for all and wide too where it is icon-only (S-C5, the landed measure)', async ({ browser }) => {
  const { context, page, failures } = await auditContext(browser)
  await page.goto('/projects/demo/defects')
  await appReady(page)
  // THE LEG: the registry's own facts (ds-defects-floors' openRegistry); the
  // hand search input stays retired
  await expect(page.getByTestId('defect-list')).toBeVisible()
  await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
  await expect(page.locator('[data-testid="defect-search-input"]'), 'the hand search input stays retired (the one TorFilterBar)').toHaveCount(0)

  const s = await sweepFloor(page)
  console.log(`S-C5 sweep at 390: ${JSON.stringify(s)}`)
  expect(s.neverFree, `every interactive box the viewport shows is freed whole by some scroll (never freed: ${JSON.stringify(s.neverFree.slice(0, 6))})`).toEqual([])
  expect(s.measured, 'the sweep reached the surface (the registry list rendered)').toBeGreaterThan(10)
  expect(s.underTall, `every interactive box in reach has a >=44px hit, tall (under: ${JSON.stringify(s.underTall.slice(0, 8))})`).toEqual([])
  expect(s.iconOnlyUnderWide, `every icon-only trigger stands >=44px wide (under: ${JSON.stringify(s.iconOnlyUnderWide.slice(0, 8))})`).toEqual([])

  // THE SELF-CHECK (design-system: "the coarse-floor cell SHALL prove its
  // own measure"): one banded control's parent clipped at runtime (overflow:
  // hidden at the control's own height) cuts its band — the same sweep reads
  // it below the floor where a computed-inset reading would still read 44 —
  // and reads the floor again once restored. Each leg after a style change
  // is read SETTLED: expect.poll waits on the sweep's own fact, never on a
  // fixed sleep
  const sel = '[data-testid="registry-refresh"]'
  const ctl = page.locator(sel).first()
  expect((await sweepFloor(page, sel)).underTall, 'the unclipped control reads the floor').toEqual([])
  await ctl.evaluate((e) => {
    const par = e.parentElement as HTMLElement
    par.dataset.clipSelfCheck = `${par.style.overflow}|${par.style.height}`
    par.style.overflow = 'hidden'
    par.style.height = `${e.getBoundingClientRect().height}px`
  })
  await expect
    .poll(async () => (await sweepFloor(page, sel)).underTall, { message: 'the clipped control reads BELOW the floor: the measure sees a clip' })
    .toHaveLength(1)
  await ctl.evaluate((e) => {
    const par = e.parentElement as HTMLElement
    const [o, h] = (par.dataset.clipSelfCheck ?? '|').split('|')
    par.style.overflow = o ?? ''
    par.style.height = h ?? ''
    delete par.dataset.clipSelfCheck
  })
  await expect
    .poll(async () => (await sweepFloor(page, sel)).underTall, { message: 'the restored control reads the floor again' })
    .toEqual([])

  expect(failures, 'coarse-floor cell: zero failed fetches').toEqual([])
  await context.close()
})
