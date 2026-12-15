/**
 * product-follow-ups-batch-3 (openspec fix-product-follow-ups-batch-3,
 * design 5, J1-J7): end-to-end Chromium journey cells (real CDP IME
 * composition, 1440 desktop + 390 touch, light + dark themes, axe contrast):
 *
 *   J1  DefectHeader rename-blur save (1440 standalone + 390 sheet): edited
 *       draft + real Escape sends 0 PATCH and keeps original title on reload.
 *   J2  DashboardGridEditor consumed Escape & clean board-draft: clean board
 *       Escape deselects widget; dirty board Escape raises unsaved-confirm
 *       while keeping aria-current="true".
 *   J3  Remaining search inputs (DashboardTabs wide & 390 sheet more-search,
 *       DefectCasesSection link-case-search): type="text", survive CDP IME
 *       Escape, explicit clear verb empties and refocuses.
 *   J4  Inline Enter composition guard across renames, settings forms,
 *       ResultsTreeSidebar, TorFilter, and LoginView (macrotask
 *       imeSubmitGuard via page.route): CDP IME Enter sends 0 writes/submits
 *       and keeps inputs open; real uncomposed Enter commits.
 *   J5  FilterGroupsEditor developer/read-only UI via page.route (G3 owns
 *       live single-admin HTTP DELETE /admin/groups/{id} cascade): developer
 *       sees NSelect + .member-x only on own personal filter and assign-ro-*
 *       ("Maintainer role required") on shared project/group filters.
 *   J6  Touch hover stick at 390 touch in both themes (StyleguideView
 *       .sg-rail-btn and TorGroupLevels .tgl-pick keep resting paint after
 *       tap; 1440 mouse hover paints and leaving clears).
 *   J7  CompareModeView history rows at 1440 & 390 in both themes:
 *       "Set as base" stays 1 line, 390 base row has 0 px overlap,
 *       .cmv-hist-run width > 0, meta aligns flush under main, page <= 390,
 *       and axe color-contrast reports 0 violations.
 */
import { test, expect, appReady, firstRunWithResults } from './helpers'
import type { APIRequestContext, CDPSession, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

const PROJECT = 'demo'
const CLEAN_PREFIX = 'pfu3 journey '
const STAMP = Date.now().toString(36)
const PREFIX = `${CLEAN_PREFIX}${STAMP}`

test.use({ actionTimeout: 15_000, navigationTimeout: 30_000 })

interface World {
  defectId: string
  defectOrigTitle: string
  linkedCaseId: string
  linkedCaseOwned: boolean
  boardId: string
  extraBoardIds: string[]
  milestoneId: string
  milestoneName: string
  filterGroupId: string
  filterGroupName: string
  spaceId: string
  spaceName: string
  runId: string
  resultId: string
  /** the stated precondition's runs (removed in afterAll) */
  ownRunIds: string[]
}

const world: World = {
  defectId: '',
  defectOrigTitle: '',
  linkedCaseId: '',
  linkedCaseOwned: false,
  boardId: '',
  extraBoardIds: [],
  milestoneId: '',
  milestoneName: `${PREFIX} milestone`,
  filterGroupId: '',
  filterGroupName: `${PREFIX} group`,
  spaceId: '',
  spaceName: `${PREFIX} space`,
  runId: '',
  resultId: '',
  ownRunIds: [],
}

const idOf = (body: unknown): string =>
  ((body as { data?: { id?: string } | null; id?: string }).data?.id ?? (body as { id?: string }).id)!

/** A result of a run's results listing — the fields the anchor choice reads. */
interface AnchorResult {
  id: string
  caseId?: string
}

async function sweep(request: APIRequestContext): Promise<void> {
  // this file's own runs first (the stated precondition's, and a kept
  // scratch server's leftovers from a battery run before their removal
  // existed): removed through the public API's delete, the one the W2
  // cell uses (hide with purge intent, 202; the run leaves the listing)
  const runRes = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
  if (runRes.ok()) {
    const rows = ((await runRes.json()) as { data?: Array<{ id: string; title?: string }> }).data ?? []
    for (const r of rows) {
      if ((r.title ?? '').startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/projects/${PROJECT}/testruns/${encodeURIComponent(r.id)}`)
      }
    }
  }
  const msRes = await request.get(`/api/v1/projects/${PROJECT}/milestones?includeArchived=1`)
  if (msRes.ok()) {
    const rows = ((await msRes.json()) as { data?: Array<{ id: string; name: string }> }).data ?? []
    for (const m of rows) {
      if (m.name.startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/projects/${PROJECT}/milestones/${encodeURIComponent(m.id)}`)
      }
    }
  }
  const fgRes = await request.get(`/api/v1/projects/${PROJECT}/settings/filter-groups`)
  if (fgRes.ok()) {
    const rows = ((await fgRes.json()) as { data?: Array<{ id: string; name: string }> }).data ?? []
    for (const g of rows) {
      if (g.name.startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/projects/${PROJECT}/settings/filter-groups/${encodeURIComponent(g.id)}`)
      }
    }
  }
  const spRes = await request.get('/api/v1/admin/spaces')
  if (spRes.ok()) {
    const rows = ((await spRes.json()) as { data?: Array<{ id: string; name: string }> }).data ?? []
    for (const s of rows) {
      if (s.name.startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/admin/spaces/${encodeURIComponent(s.id)}`)
      }
    }
  }
  const bRes = await request.get(`/api/v1/projects/${PROJECT}/dashboards`)
  if (bRes.ok()) {
    const rows = ((await bRes.json()) as { data?: Array<{ id: string; name: string }> }).data ?? []
    for (const b of rows) {
      if (b.name.startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/projects/${PROJECT}/dashboards/${encodeURIComponent(b.id)}`)
      }
    }
  }
  const fRes = await request.get(`/api/v1/projects/${PROJECT}/filters`)
  if (fRes.ok()) {
    const rows = ((await fRes.json()) as { data?: Array<{ id: string; name: string }> }).data ?? []
    for (const f of rows) {
      if (f.name.startsWith(CLEAN_PREFIX)) {
        await request.delete(`/api/v1/projects/${PROJECT}/filters/${encodeURIComponent(f.id)}`)
      }
    }
  }
  await request.delete('/api/v1/settings/pfu3_probe_key').catch(() => {})
}

async function imeKey(
  page: Page,
  cdp: CDPSession,
  selector: string,
  key: 'Escape' | 'Enter',
  seedText?: string,
): Promise<{ before: string; after: string; visibleAfter: boolean }> {
  const loc = page.locator(selector).first()
  await expect(loc, `${selector} visible before IME ${key}`).toBeVisible()
  await loc.focus()
  if (seedText !== undefined) {
    await loc.fill(seedText)
  }
  await cdp.send('Input.imeSetComposition', { text: 'ka', selectionStart: 0, selectionEnd: 2 })
  await page.waitForTimeout(160)
  const before = await loc.inputValue()
  await page.keyboard.press(key)
  await page.waitForTimeout(350)
  const visibleAfter = await loc.isVisible().catch(() => false)
  const after = visibleAfter ? await loc.inputValue().catch(() => '') : ''
  return { before, after, visibleAfter }
}

/** THE STATED PRECONDITION (the journey-battery law: "state the world it
 *  needs in its own setup … and set it"): when no listed run holds a result
 *  whose case has a second result across runs, the setup makes two finished
 *  runs of ONE case through the public API — the case's name scoped to this
 *  file's stamp, as the shared `demo` project's grown-seed law asks — and J7
 *  anchors on the newer. Each id reaches `world.ownRunIds` the moment its
 *  run exists, so afterAll removes both on every path (the W2 cell's
 *  delete). Mutant (the change's M5): this road removed, the setup fails
 *  under a window that holds no usable run. */
async function makeOwnAnchor(
  request: APIRequestContext,
  listResults: (run: { id: string; title?: string }) => Promise<AnchorResult[]>,
): Promise<{ run: { id: string; title: string }; results: AnchorResult[]; result: AnchorResult }> {
  const caseName = `${PREFIX} anchor case`
  const start = Date.now() - 60_000
  let newest: { id: string; title: string } | null = null
  for (const k of [1, 2]) {
    const ref = `pfu3-anchor-${STAMP}-${k}`
    const title = `${PREFIX} anchor #${k}`
    const created = await request.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: ref, title } })
    expect(created.status(), `the anchor run #${k} is created through the public API`).toBe(201)
    const id = idOf(await created.json())
    world.ownRunIds.push(id)
    const posted = await request.post(`/api/v1/projects/${PROJECT}/testruns/${encodeURIComponent(id)}/results`, {
      data: [{ uuid: `${ref}-ok`, name: caseName, status: 'passed', stage: 'finished', start: start + k * 1000, stop: start + k * 1000 + 800 }],
    })
    expect(posted.status(), `the anchor run #${k} receives its result`).toBe(200)
    const finished = await request.post(`/api/v1/projects/${PROJECT}/testruns/${encodeURIComponent(id)}/finish`, { data: { finish_reason: 'explicit' } })
    expect(finished.status(), `the anchor run #${k} finishes`).toBe(200)
    newest = { id, title }
  }
  const results = await listResults(newest!)
  expect(results.length, 'the anchor run holds its result (its case now has two across the two runs)').toBeGreaterThan(0)
  return { run: newest!, results, result: results[0]! }
}

test.describe('product-follow-ups-batch-3 (J1-J7)', () => {
  test.beforeAll(async ({ request }) => {
    await sweep(request)

    // Pick a seeded defect and ensure at least 1 linked case so the Cases tab is enabled
    const defsRes = await request.get(`/api/v1/projects/${PROJECT}/defects`)
    expect(defsRes.ok()).toBe(true)
    const defs = ((await defsRes.json()) as { data?: Array<{ id: string; title: string; caseCount?: number }> }).data ?? []
    expect(defs.length).toBeGreaterThan(0)
    const chosen = defs[0]!
    world.defectId = chosen.id
    world.defectOrigTitle = chosen.title

    if ((chosen.caseCount ?? 0) === 0) {
      const casesRes = await request.get(`/api/v1/projects/${PROJECT}/testcases?limit=10`)
      const cases = ((await casesRes.json()) as { data?: Array<{ id: string }> }).data ?? []
      if (cases.length > 0) {
        const linkRes = await request.post(`/api/v1/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}/links`, {
          data: { caseId: cases[0]!.id },
        })
        if (linkRes.ok()) {
          world.linkedCaseId = cases[0]!.id
          world.linkedCaseOwned = true
        }
      }
    }

    // Create a clean board with 2 widgets for J2 (and extra boards so wide More popover renders in J3)
    const boardRes = await request.post(`/api/v1/projects/${PROJECT}/dashboards`, {
      data: {
        name: `${PREFIX} board`,
        scope: 'project',
        doc: {
          version: 2,
          name: `${PREFIX} board`,
          widgets: [
            { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 6, h: 3 }, query: { source: 'runs', metric: 'pass_rate' } },
            { id: 'w2', type: 'verdict-trend', title: 'Trend', gridPos: { x: 8, y: 0, w: 8, h: 5 }, query: { source: 'runs' } },
          ],
        },
      },
    })
    expect(boardRes.ok()).toBe(true)
    world.boardId = idOf(await boardRes.json())

    // Ensure enough boards exist so the wide tab strip overflows into More
    const existingBoardsRes = await request.get(`/api/v1/projects/${PROJECT}/dashboards`)
    const existingBoards = ((await existingBoardsRes.json()) as { data?: Array<{ id: string }> }).data ?? []
    const needExtra = Math.max(0, 8 - existingBoards.length)
    for (let i = 0; i < needExtra; i++) {
      const exRes = await request.post(`/api/v1/projects/${PROJECT}/dashboards`, {
        data: {
          name: `${PREFIX} Extra Board ${i + 1}`,
          scope: 'project',
          doc: { version: 2, name: `${PREFIX} Extra Board ${i + 1}`, widgets: [] },
        },
      })
      if (exRes.ok()) world.extraBoardIds.push(idOf(await exRes.json()))
    }

    // Seed temporary milestone, filter group, and space for J4
    const msRes = await request.post(`/api/v1/projects/${PROJECT}/milestones`, {
      data: { name: world.milestoneName },
    })
    expect(msRes.ok()).toBe(true)
    world.milestoneId = idOf(await msRes.json())

    const fgRes = await request.post(`/api/v1/projects/${PROJECT}/settings/filter-groups`, {
      data: { name: world.filterGroupName, position: 99 },
    })
    expect(fgRes.ok()).toBe(true)
    world.filterGroupId = idOf(await fgRes.json())

    const spRes = await request.post('/api/v1/admin/spaces', {
      data: { name: world.spaceName },
    })
    expect(spRes.ok()).toBe(true)
    world.spaceId = idOf(await spRes.json())

    // Find a run + result for J7 CompareModeView: its history mode lists a
    // result's case ACROSS RUNS (the view reads GET …/testcases/{case}/results
    // and renders one row per answer), so the cell needs a result whose case
    // has a second result in the project — the first "nightly" run holding
    // one, else the newest run holding one, read through that same route
    // (the /history route the old loop called was never registered: 404 on
    // every result, so J7 always got results[0]); and when the window holds
    // none, the setup STATES THE PRECONDITION ITSELF (firstRunWithResults
    // with `serves` and `state`, helpers.ts; fix-micro-2026-12-15-c)
    const runsRes = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=20`)
    expect(runsRes.ok()).toBe(true)
    const runs = ((await runsRes.json()) as { data?: Array<{ id: string; title?: string }> }).data ?? []
    expect(runs.length).toBeGreaterThan(0)
    const listResults = async (run: { id: string; title?: string }): Promise<AnchorResult[]> => {
      const resListRes = await request.get(`/api/v1/projects/${PROJECT}/testruns/${encodeURIComponent(run.id)}/results?limit=50`)
      expect(resListRes.ok(), `the results of "${run.title ?? run.id}" list`).toBe(true)
      return ((await resListRes.json()) as { data?: AnchorResult[] }).data ?? []
    }
    // the case's timeline through the route the view reads (same query),
    // once per case however many runs list it
    const timelines = new Map<string, Promise<number>>()
    const timelineRows = (caseId: string): Promise<number> => {
      let rows = timelines.get(caseId)
      if (rows === undefined) {
        rows = request
          .get(`/api/v1/projects/${PROJECT}/testcases/${encodeURIComponent(caseId)}/results?limit=100&order=created:desc`)
          .then(async (tl) => {
            expect(tl.ok(), `the timeline of case ${caseId} answers`).toBe(true)
            return (((await tl.json()) as { data?: unknown[] }).data ?? []).length
          })
        timelines.set(caseId, rows)
      }
      return rows
    }
    const anchor = await firstRunWithResults(runs, listResults, undefined, {
      serves: async (_run, r) => !!r.caseId && (await timelineRows(r.caseId)) >= 2,
      state: () => makeOwnAnchor(request, listResults),
    })
    world.runId = anchor.run.id
    world.resultId = anchor.result.id
  })

  test.afterAll(async ({ request }) => {
    if (world.defectId && world.defectOrigTitle) {
      await request.patch(`/api/v1/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`, {
        data: { title: world.defectOrigTitle, note: 'pfu3 journey restore' },
      }).catch(() => {})
    }
    if (world.linkedCaseOwned && world.defectId && world.linkedCaseId) {
      await request.delete(`/api/v1/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}/links/${encodeURIComponent(world.linkedCaseId)}`).catch(() => {})
    }
    // the stated precondition's runs go the way the W2 cell's go, then the
    // sweep (a second net over everything titled with this file's prefix)
    for (const id of world.ownRunIds) {
      await request.delete(`/api/v1/projects/${PROJECT}/testruns/${encodeURIComponent(id)}`)
    }
    await sweep(request)
    // THE FILE'S LAST STEP: none of its runs remains in the fifty newest
    const leftRes = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
    expect(leftRes.ok(), 'the runs listing answers after the file').toBe(true)
    const left = ((await leftRes.json()) as { data?: Array<{ id: string; title?: string }> }).data ?? []
    expect(
      left.filter((r) => (r.title ?? '').startsWith(CLEAN_PREFIX)),
      `no run titled "${CLEAN_PREFIX}…" (this file's own) remains in the fifty newest`,
    ).toEqual([])
  })

  test('J1: DefectHeader rename cancel at 1440 & 390 sends 0 PATCH on unmount blur and keeps original title on reload', async ({ browser, request }) => {
    for (const vp of [
      { name: '1440-standalone', width: 1440, height: 900, hasTouch: false },
      { name: '390-compact', width: 390, height: 844, hasTouch: true },
    ]) {
      // Ensure original title before each leg
      await request.patch(`/api/v1/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`, {
        data: { title: world.defectOrigTitle, note: 'pfu3 j1 seed' },
      })
      const ctx = await browser.newContext({
        viewport: { width: vp.width, height: vp.height },
        hasTouch: vp.hasTouch,
        isMobile: vp.hasTouch,
      })
      const page = await ctx.newPage()
      const patches: string[] = []
      page.on('request', (req) => {
        if (req.method() === 'PATCH' && req.url().includes(`/defects/${world.defectId}`)) {
          patches.push(req.postData() ?? '')
        }
      })
      await page.goto(`/spaces/general/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`)
      const renameBtn = page.getByTestId('defect-rename')
      await expect(renameBtn, `${vp.name}: defect-rename visible`).toBeVisible()
      await renameBtn.click()
      const input = page.getByTestId('defect-title-input')
      await expect(input).toBeVisible()
      await input.fill(`cancelled-draft-${vp.name}`)
      await page.keyboard.press('Escape')
      await expect(input).toBeHidden()
      await page.waitForTimeout(300)

      expect(patches, `${vp.name}: zero PATCHes on Escape cancel unmount blur`).toEqual([])
      await page.reload()
      await expect(page.getByTestId('defect-rename'), `${vp.name}: defect-rename visible after reload`).toBeVisible()
      await expect(page.locator('h2').filter({ hasText: world.defectOrigTitle }).first()).toBeVisible()
      await ctx.close()
    }
  })

  test('J2: DashboardGridEditor clean Escape deselects (board-draft escOnlyWhenDirty); dirty Escape raises unsaved-confirm keeping aria-current="true"', async ({ page, clean }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(`/spaces/general/projects/${PROJECT}/dashboards/${encodeURIComponent(world.boardId)}/edit`)
    await appReady(page)
    const item = page.getByTestId('grid-item-w1')
    await expect(item).toBeVisible()

    // 1. Clean board: select w1, focus w1, press real Escape -> deselects, no unsaved-confirm
    await page.getByTestId('builder-config-w1').click()
    await expect(item).toHaveAttribute('aria-current', 'true')
    await item.focus()
    await page.keyboard.press('Escape')
    await expect(item).not.toHaveAttribute('aria-current', 'true')
    await expect(page.getByTestId('unsaved-confirm')).toBeHidden()

    // 2. Dirty board: move w1 with ArrowRight to dirty the draft, select w1, focus w1, press real Escape
    await item.focus()
    await page.keyboard.press('ArrowRight')
    await page.waitForTimeout(150)
    await page.getByTestId('builder-config-w1').click()
    await expect(item).toHaveAttribute('aria-current', 'true')
    await item.focus()
    await page.keyboard.press('Escape')

    await expect(page.getByTestId('unsaved-confirm'), 'dirty Escape raises unsaved-confirm').toBeVisible()
    await expect(item, 'dirty layer-consumed Escape must keep aria-current="true" on focused widget').toHaveAttribute('aria-current', 'true')
    clean('J2 dashboard grid Escape')
  })

  test('J3: All 3 search inputs are type="text", keep text under CDP IME Escape, and clear + refocus via clear verb', async ({ browser }) => {
    // 3a: DashboardTabs wide More popover (1440)
    {
      const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
      const page = await ctx.newPage()
      const cdp = await ctx.newCDPSession(page)
      await page.goto(`/spaces/general/projects/${PROJECT}/dashboards/${encodeURIComponent(world.boardId)}`)
      await appReady(page)
      await page.getByTestId('dashboard-more-trigger').click()
      const inp = page.getByTestId('more-search')
      await expect(inp).toBeVisible()
      expect(await inp.getAttribute('type'), 'wide more-search is type="text"').toBe('text')
      await expect(page.getByTestId('more-search-clear')).toBeHidden()

      const r = await imeKey(page, cdp, '[data-testid="more-search"]', 'Escape', 'Extra')
      expect(r.before, 'composition text present').toContain('Extra')
      expect(r.after, 'wide more-search survives CDP IME Escape').toBe(r.before)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })

      const clr = page.getByTestId('more-search-clear')
      await expect(clr).toBeVisible()
      await clr.click()
      await expect(inp).toHaveValue('')
      await expect(inp).toBeFocused()
      await ctx.close()
    }

    // 3b: DashboardTabs compact 390 sheet
    {
      const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })
      const page = await ctx.newPage()
      const cdp = await ctx.newCDPSession(page)
      await page.goto(`/spaces/general/projects/${PROJECT}/dashboards/${encodeURIComponent(world.boardId)}`)
      await appReady(page)
      await page.getByTestId('dashboard-more-trigger').click()
      const inp = page.getByTestId('more-search')
      await expect(inp).toBeVisible()
      expect(await inp.getAttribute('type'), '390 sheet more-search is type="text"').toBe('text')

      const r = await imeKey(page, cdp, '[data-testid="more-search"]', 'Escape', 'Extra')
      expect(r.after, '390 sheet more-search survives CDP IME Escape').toBe(r.before)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })

      const clr = page.getByTestId('more-search-clear')
      await expect(clr).toBeVisible()
      await clr.click()
      await expect(inp).toHaveValue('')
      await expect(inp).toBeFocused()
      await ctx.close()
    }

    // 3c: DefectCasesSection link-case-search (1440)
    {
      const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
      const page = await ctx.newPage()
      const cdp = await ctx.newCDPSession(page)
      await page.goto(`/spaces/general/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`)
      await appReady(page)
      await page.getByTestId('detail-tab-testcases').click()
      await page.getByTestId('link-case-open').click()
      const inp = page.getByTestId('link-case-search')
      await expect(inp).toBeVisible()
      expect(await inp.getAttribute('type'), 'link-case-search is type="text"').toBe('text')

      const r = await imeKey(page, cdp, '[data-testid="link-case-search"]', 'Escape', 'login')
      expect(r.after, 'link-case-search survives CDP IME Escape').toBe(r.before)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })

      const clr = page.getByTestId('link-case-search-clear')
      await expect(clr).toBeVisible()
      await clr.click()
      await expect(inp).toHaveValue('')
      await expect(inp).toBeFocused()
      await ctx.close()
    }
  })

  test('J4: Real CDP IME Enter stands down across inline renames, settings, ResultsTreeSidebar, TorFilter, and LoginView; real Enter commits', async ({ browser, page, clean }) => {
    const cdp = await page.context().newCDPSession(page)
    await page.setViewportSize({ width: 1440, height: 900 })

    // 4a: DefectHeader inline rename
    {
      const patches: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if (req.method() === 'PATCH' && req.url().includes('/defects/')) patches.push(req.url())
      }
      page.on('request', onReq)
      await page.goto(`/spaces/general/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`)
      await appReady(page)
      await page.getByTestId('defect-rename').click()
      const r = await imeKey(page, cdp, '[data-testid="defect-title-input"]', 'Enter', 'DraftTitle')
      expect(r.visibleAfter, 'DefectHeader input stays open under CDP IME Enter').toBe(true)
      expect(patches, 'DefectHeader sends 0 PATCH under CDP IME Enter').toHaveLength(0)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await page.keyboard.press('Escape')
      page.off('request', onReq)
    }

    // 4b: MilestonesTable wide inline rename
    {
      const patches: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if (req.method() === 'PATCH' && req.url().includes('/milestones/')) patches.push(req.url())
      }
      page.on('request', onReq)
      await page.goto(`/spaces/general/projects/${PROJECT}/milestones`)
      await appReady(page)
      const menuBtn = page.getByTestId(`milestone-menu-${world.milestoneName}`)
      await expect(menuBtn).toBeVisible()
      await menuBtn.click()
      await page.locator('.tor-pop:not(.tor-pop-closing) .menu-item', { hasText: 'Rename' }).click()
      const r = await imeKey(page, cdp, 'input[aria-label="Milestone name"]', 'Enter', `${world.milestoneName} draft`)
      expect(r.visibleAfter, 'MilestonesTable input stays open under CDP IME Enter').toBe(true)
      expect(patches, 'MilestonesTable sends 0 PATCH under CDP IME Enter').toHaveLength(0)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await page.keyboard.press('Escape')
      page.off('request', onReq)
    }

    // 4c: FilterGroupsEditor rename + create
    {
      const writes: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if ((req.method() === 'PATCH' || req.method() === 'POST') && req.url().includes('/filter-groups')) writes.push(`${req.method()} ${req.url()}`)
      }
      page.on('request', onReq)
      await page.goto(`/settings?scope=project&project=${PROJECT}&section=filters`)
      await appReady(page)
      const gBtn = page.locator('[data-testid="fg-row"] .gname', { hasText: world.filterGroupName })
      await expect(gBtn).toBeVisible()
      await gBtn.click()
      const rRen = await imeKey(page, cdp, 'input[aria-label="Group name"]', 'Enter', `${world.filterGroupName} ime`)
      expect(rRen.visibleAfter, 'FilterGroupsEditor rename stays open under CDP IME Enter').toBe(true)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await page.keyboard.press('Escape')
      await expect(page.locator('input[aria-label="Group name"]')).toBeHidden()

      await imeKey(page, cdp, 'input[aria-label="New group name"]', 'Enter', `${PREFIX} draft grp`)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      expect(writes, 'FilterGroupsEditor sends 0 writes under CDP IME Enter').toHaveLength(0)
      page.off('request', onReq)
    }

    // 4d: SpacesSection (moved off @keyup.enter -> @keydown.enter)
    {
      const puts: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if (req.method() === 'PUT' && req.url().includes('/admin/spaces/')) puts.push(req.url())
      }
      page.on('request', onReq)
      await page.goto('/settings?scope=global&section=spaces')
      await appReady(page)
      const card = page.getByTestId(`space-card-${world.spaceId}`)
      await expect(card).toBeVisible()
      await card.getByTestId('space-rename').click()
      const sel = `input[aria-label="Rename ${world.spaceName}"]`
      const r = await imeKey(page, cdp, sel, 'Enter', `${world.spaceName} ime`)
      expect(r.visibleAfter, 'SpacesSection rename stays open under CDP IME Enter').toBe(true)
      expect(puts, 'SpacesSection sends 0 PUT under CDP IME Enter').toHaveLength(0)
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await page.keyboard.press('Escape')
      page.off('request', onReq)
    }

    // 4e: GlobalSettingsSection & TemplateVarsEditor
    {
      const puts: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if (req.method() === 'PUT' && (req.url().includes('/api/v1/settings') || req.url().includes('/api/v1/config/vars'))) puts.push(req.url())
      }
      page.on('request', onReq)
      await page.goto('/settings?scope=global&section=general')
      await appReady(page)
      await page.locator('input[aria-label="New setting name"]').fill('pfu3_probe_key')
      await imeKey(page, cdp, 'input[aria-label="New setting value"]', 'Enter', 'val')
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })

      await page.goto('/settings?scope=global&section=variables')
      await appReady(page)
      await page.locator('input[aria-label="New variable name"]').fill('pfu3_probe_var')
      await imeKey(page, cdp, 'input[aria-label="New variable value"]', 'Enter', 'val')
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })

      expect(puts, 'GlobalSettingsSection & TemplateVarsEditor send 0 PUT under CDP IME Enter').toHaveLength(0)
      page.off('request', onReq)
    }

    // 4f: ResultsTreeSidebar tree-custom-label
    {
      await page.goto(`/spaces/general/projects/${PROJECT}/testruns/${encodeURIComponent(world.runId)}`)
      await appReady(page)
      await page.getByTestId('tree-group-by').click()
      await page.getByTestId('tree-group-custom').click()
      const r = await imeKey(page, cdp, '[data-testid="tree-custom-label"]', 'Enter', 'sev')
      expect(r.visibleAfter, 'ResultsTreeSidebar tree-custom-label stays open under CDP IME Enter').toBe(true)
      // Real uncomposed Enter closes the menu
      await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await page.locator('[data-testid="tree-custom-label"]').fill('severity')
      await page.keyboard.press('Enter')
      await expect(page.getByTestId('tree-custom-label')).toBeHidden()
    }

    // 4g: TorFilter raw input + save-filter name
    {
      const posts: string[] = []
      const onReq = (req: { method: () => string; url: () => string }) => {
        if (req.method() === 'POST' && req.url().endsWith('/filters')) posts.push(req.url())
      }
      page.on('request', onReq)
      await page.goto(`/spaces/general/projects/${PROJECT}/testruns`)
      await appReady(page)
      const beforeUrl = page.url()
      await imeKey(page, cdp, '[data-testid="filter-input"]', 'Enter', 'verdict==failed')
      expect(page.url(), 'TorFilter raw input does not commit/navigate under CDP IME Enter').toBe(beforeUrl)

      await page.goto(`/spaces/general/projects/${PROJECT}/testruns?filter=title==nightly`)
      await appReady(page)
      await page.getByTestId('filter-save').click()
      const rSave = await imeKey(page, cdp, '[data-testid="filter-save-name"]', 'Enter', `${PREFIX} ime filter`)
      expect(rSave.visibleAfter, 'TorFilter save-name stays open under CDP IME Enter').toBe(true)
      expect(posts, 'TorFilter save-name sends 0 POST under CDP IME Enter').toHaveLength(0)
      page.off('request', onReq)
    }

    clean('J4 real-server CDP IME Enter legs')

    // 4h: LoginView via isolated context with page.route (/me 401, /sessions 401, /auth/login spy)
    {
      const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
      const lpage = await ctx.newPage()
      const lcdp = await ctx.newCDPSession(lpage)
      const loginBodies: string[] = []
      await lpage.route('**/api/v1/me', (route) =>
        route.fulfill({ status: 401, contentType: 'application/json', body: JSON.stringify({ error: 'unauthorized' }) }),
      )
      await lpage.route('**/api/v1/auth/sessions', (route) =>
        route.fulfill({ status: 401, contentType: 'application/json', body: JSON.stringify({ error: 'unauthorized' }) }),
      )
      await lpage.route('**/api/v1/auth/oidc/status', (route) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ configured: false }) }),
      )
      await lpage.route('**/api/v1/auth/login', async (route) => {
        loginBodies.push(route.request().postData() ?? '')
        await route.fulfill({
          status: 401,
          contentType: 'application/json',
          body: JSON.stringify({ error: 'login-failed', message: 'invalid credentials' }),
        })
      })

      await lpage.goto('/login')
      await expect(lpage.getByTestId('login-handle')).toBeVisible()
      await lpage.getByTestId('login-handle').fill('alice')
      await lpage.getByTestId('login-password').fill('Secret123!')

      // CDP IME Enter on login-handle must send 0 POST /api/v1/auth/login (macrotask imeSubmitGuard drops trailing form submit)
      await imeKey(lpage, lcdp, '[data-testid="login-handle"]', 'Enter', 'alice')
      await lpage.waitForTimeout(200)
      expect(loginBodies, 'LoginView sends 0 POST /api/v1/auth/login under CDP IME Enter').toHaveLength(0)

      // Real uncomposed Enter submits once
      await lcdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
      await lpage.getByTestId('login-handle').fill('alice')
      await lpage.getByTestId('login-handle').focus()
      await lpage.keyboard.press('Enter')
      await expect.poll(() => loginBodies.length, { timeout: 5000 }).toBe(1)
      await ctx.close()
    }
  })

  test('J5: FilterGroupsEditor developer UI gates Ungrouped NSelect and chip remove on edit rights (G3 owns live single-admin group delete)', async ({ browser }) => {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
    const page = await ctx.newPage()
    await page.route('**/api/v1/me', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            kind: 'user',
            user: { id: 'usr_dev_bob', login: 'bob', display_name: 'Bob Dev', email: 'bob@example.test', is_admin: false, created_at: 1 },
            projects: [{ project: PROJECT, roles: ['developer'], scopes: ['runs:read', 'defects:write'], bypasses_standing_filters: false }],
          },
        }),
      }),
    )
    await page.route(`**/api/v1/projects/${PROJECT}/settings/filter-groups`, (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: [{ id: 'fg_reg', name: 'Regression', position: 0 }],
        }),
      }),
    )
    await page.route(`**/api/v1/projects/${PROJECT}/filters`, (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: [
            { id: 'f_own_ung', projectId: PROJECT, name: 'Bob Personal Ungrouped', filter: 'verdict==failed', favorite: false, scope: 'personal', owner: 'user:usr_dev_bob', createdAt: 1, updatedAt: 1 },
            { id: 'f_proj_ung', projectId: PROJECT, name: 'Project Shared Ungrouped', filter: 'verdict==failed', favorite: false, scope: 'project', createdAt: 1, updatedAt: 1 },
            { id: 'f_grp_ung', projectId: PROJECT, name: 'Group Shared Ungrouped', filter: 'verdict==failed', favorite: false, scope: 'group', groupId: 'grp_crew', createdAt: 1, updatedAt: 1 },
            { id: 'f_own_mem', projectId: PROJECT, name: 'Bob Personal Member', filter: 'verdict==broken', favorite: false, group: 'Regression', scope: 'personal', owner: 'user:usr_dev_bob', createdAt: 1, updatedAt: 1 },
            { id: 'f_proj_mem', projectId: PROJECT, name: 'Project Shared Member', filter: 'verdict==broken', favorite: false, group: 'Regression', scope: 'project', createdAt: 1, updatedAt: 1 },
          ],
        }),
      }),
    )

    await page.goto(`/settings?scope=project&project=${PROJECT}&section=filters`)
    await appReady(page)
    await expect(page.getByTestId('fg-row')).toBeVisible()

    // Ungrouped: own personal gets NSelect; shared project & group get assign-ro-* and NO NSelect
    await expect(page.getByTestId('assign-f_own_ung')).toBeVisible()
    await expect(page.getByTestId('assign-f_proj_ung')).toHaveCount(0)
    await expect(page.getByTestId('assign-f_grp_ung')).toHaveCount(0)
    await expect(page.getByTestId('assign-ro-f_proj_ung')).toHaveText('Maintainer role required')
    await expect(page.getByTestId('assign-ro-f_grp_ung')).toHaveText('Maintainer role required')

    // Member chips: own personal has .member-x; shared project has NO .member-x
    const ownChip = page.locator('.member-chip', { hasText: 'Bob Personal Member' })
    const sharedChip = page.locator('.member-chip', { hasText: 'Project Shared Member' })
    await expect(ownChip.locator('.member-x')).toHaveCount(1)
    await expect(sharedChip.locator('.member-x')).toHaveCount(0)
    await ctx.close()
  })

  test('J6: 390 touch tap keeps resting paint on StyleguideView .sg-rail-btn and TorGroupLevels .tgl-pick in both themes; 1440 mouse hover paints and clears', async ({ browser }) => {
    for (const theme of ['light', 'dark'] as const) {
      // 390 touch leg
      const touchCtx = await browser.newContext({
        viewport: { width: 390, height: 844 },
        hasTouch: true,
        isMobile: true,
      })
      const tPage = await touchCtx.newPage()
      await tPage.addInitScript((t) => { localStorage.setItem('testorama.theme', t) }, theme)

      // StyleguideView .sg-rail-btn
      await tPage.goto('/_styleguide')
      const railBtn = tPage.locator('.sg-rail-btn').nth(2)
      await expect(railBtn).toBeVisible()
      await railBtn.tap()
      await tPage.waitForTimeout(200)
      const sgAfterTap = await railBtn.evaluate((el) => ({
        bg: getComputedStyle(el).backgroundColor,
        color: getComputedStyle(el).color,
      }))
      await tPage.locator('.sg-main').first().tap({ position: { x: 10, y: 10 } })
      await tPage.waitForTimeout(200)
      const sgResting = await railBtn.evaluate((el) => ({
        bg: getComputedStyle(el).backgroundColor,
        color: getComputedStyle(el).color,
      }))
      expect(sgAfterTap.bg, `StyleguideView ${theme} 390 touch: bg stays resting after tap`).toBe(sgResting.bg)
      expect(sgAfterTap.color, `StyleguideView ${theme} 390 touch: color stays resting after tap`).toBe(sgResting.color)

      // TorGroupLevels .tgl-pick
      await tPage.goto(`/spaces/general/projects/${PROJECT}/testruns?group_by=verdict`)
      await appReady(tPage)
      const pick = tPage.locator('.tgl-pick').first()
      await expect(pick).toBeVisible()
      const pickBefore = await pick.evaluate((el) => getComputedStyle(el).backgroundColor)
      await pick.tap()
      await tPage.waitForTimeout(150)
      const pickAfterTap = await pick.evaluate((el) => getComputedStyle(el).backgroundColor)
      expect(pickBefore, `TorGroupLevels ${theme} resting bg is transparent`).toBe('rgba(0, 0, 0, 0)')
      expect(pickAfterTap, `TorGroupLevels ${theme} 390 touch: .tgl-pick stays transparent after tap`).toBe('rgba(0, 0, 0, 0)')
      await touchCtx.close()

      // 1440 mouse hover pair
      const mouseCtx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
      const mPage = await mouseCtx.newPage()
      await mPage.addInitScript((t) => { localStorage.setItem('testorama.theme', t) }, theme)
      await mPage.goto('/_styleguide')
      const mBtn = mPage.locator('.sg-rail-btn').nth(2)
      await expect(mBtn).toBeVisible()
      const mRestBg = await mBtn.evaluate((el) => getComputedStyle(el).backgroundColor)
      await mBtn.hover()
      await mPage.waitForTimeout(100)
      const mHoverBg = await mBtn.evaluate((el) => getComputedStyle(el).backgroundColor)
      expect(mHoverBg, `StyleguideView ${theme} 1440 mouse: hover paints`).not.toBe(mRestBg)
      await mPage.mouse.move(10, 10)
      await mPage.waitForTimeout(100)
      const mLeaveBg = await mBtn.evaluate((el) => getComputedStyle(el).backgroundColor)
      expect(mLeaveBg, `StyleguideView ${theme} 1440 mouse: leaving clears`).toBe(mRestBg)

      await mPage.goto(`/spaces/general/projects/${PROJECT}/testruns?group_by=verdict`)
      await appReady(mPage)
      const mPick = mPage.locator('.tgl-pick').first()
      await expect(mPick).toBeVisible()
      const mPickRest = await mPick.evaluate((el) => getComputedStyle(el).backgroundColor)
      await mPick.hover()
      await mPage.waitForTimeout(100)
      const mPickHover = await mPick.evaluate((el) => getComputedStyle(el).backgroundColor)
      expect(mPickHover, `TorGroupLevels ${theme} 1440 mouse: hover paints`).not.toBe(mPickRest)
      await mPage.mouse.move(10, 10)
      await mPage.waitForTimeout(100)
      const mPickLeave = await mPick.evaluate((el) => getComputedStyle(el).backgroundColor)
      expect(mPickLeave, `TorGroupLevels ${theme} 1440 mouse: leaving clears`).toBe(mPickRest)
      await mouseCtx.close()
    }
  })

  test('J7: CompareModeView history rows at 1440 & 390 in both themes: single-line Set as base, 0 px overlap, non-zero run width, <=390 page, axe 0 contrast violations', async ({ browser }) => {
    const compareUrl = `/spaces/general/projects/${PROJECT}/compare/history?run=${encodeURIComponent(world.runId)}&result=${encodeURIComponent(world.resultId)}`

    for (const theme of ['light', 'dark'] as const) {
      // Desktop 1440 leg
      {
        const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
        const page = await ctx.newPage()
        await page.addInitScript((t) => { localStorage.setItem('testorama.theme', t) }, theme)
        await page.goto(compareUrl)
        await appReady(page)
        await expect(page.locator('.cmv-hist-row.base')).toBeVisible()

        const desk = await page.evaluate(() => {
          const rows = [...document.querySelectorAll<HTMLElement>('.cmv-hist-row')]
          const baseRow = document.querySelector<HTMLElement>('.cmv-hist-row.base')!
          const setbase = document.querySelector<HTMLElement>('.cmv-setbase')
          const setbaseRect = setbase?.getBoundingClientRect()
          const setbaseTextLines = setbase ? (() => {
            const range = document.createRange()
            range.selectNodeContents(setbase)
            return range.getClientRects().length
          })() : 0
          return {
            rowCount: rows.length,
            baseH: Math.round(baseRow.getBoundingClientRect().height * 10) / 10,
            rowHeights: rows.map((r) => Math.round(r.getBoundingClientRect().height * 10) / 10),
            setbaseH: setbaseRect ? Math.round(setbaseRect.height * 10) / 10 : null,
            setbaseLines: setbaseTextLines,
          }
        })
        expect(desk.rowCount, `${theme} 1440: history has >= 2 rows`).toBeGreaterThanOrEqual(2)
        expect(desk.setbaseLines, `${theme} 1440: "Set as base" renders on 1 line`).toBe(1)
        expect(desk.setbaseH ?? 0, `${theme} 1440: "Set as base" height <= 24px`).toBeLessThanOrEqual(24)
        for (const h of desk.rowHeights) {
          expect(h, `${theme} 1440: uniform row height matching base (${desk.baseH})`).toBe(desk.baseH)
        }

        const axe1440 = await new AxeBuilder({ page })
          .include('.cmv-hist-list')
          .withRules(['color-contrast'])
          .analyze()
        expect(axe1440.violations, `${theme} 1440: 0 axe color-contrast violations`).toEqual([])
        await ctx.close()
      }

      // Compact 390 leg
      {
        const ctx = await browser.newContext({ viewport: { width: 390, height: 844 } })
        const page = await ctx.newPage()
        await page.addInitScript((t) => { localStorage.setItem('testorama.theme', t) }, theme)
        await page.goto(compareUrl)
        await appReady(page)
        await expect(page.locator('.cmv-hist-row.base')).toBeVisible()

        const mob = await page.evaluate(() => {
          const baseRow = document.querySelector<HTMLElement>('.cmv-hist-row.base')!
          const main = baseRow.querySelector<HTMLElement>('.cmv-hist-main')!.getBoundingClientRect()
          const run = baseRow.querySelector<HTMLElement>('.cmv-hist-run')!.getBoundingClientRect()
          const cur = baseRow.querySelector<HTMLElement>('.cmv-hist-current')?.getBoundingClientRect()
          const meta = baseRow.querySelector<HTMLElement>('.cmv-hist-meta')!.getBoundingClientRect()
          const metaStyle = getComputedStyle(baseRow.querySelector<HTMLElement>('.cmv-hist-meta')!)
          const metaContentLeft = meta.left + parseFloat(metaStyle.paddingLeft || '0')
          const setbase = document.querySelector<HTMLElement>('.cmv-setbase')
          const setbaseLines = setbase ? (() => {
            const range = document.createRange()
            range.selectNodeContents(setbase)
            return range.getClientRects().length
          })() : 0
          const overlap2D = cur
            ? Math.max(0, Math.min(cur.right, meta.right) - Math.max(cur.left, meta.left)) *
              Math.max(0, Math.min(cur.bottom, meta.bottom) - Math.max(cur.top, meta.top))
            : 0
          return {
            mainLeft: Math.round(main.left * 10) / 10,
            runW: Math.round(run.width * 10) / 10,
            curRight: cur ? Math.round(cur.right * 10) / 10 : null,
            metaTop: Math.round(meta.top * 10) / 10,
            curBottom: cur ? Math.round(cur.bottom * 10) / 10 : null,
            metaContentLeft: Math.round(metaContentLeft * 10) / 10,
            overlap2D: Math.round(overlap2D * 10) / 10,
            setbaseLines,
            pageScrollW: document.documentElement.scrollWidth,
          }
        })
        expect(mob.setbaseLines, `${theme} 390: "Set as base" renders on 1 line`).toBe(1)
        expect(mob.overlap2D, `${theme} 390: 0 px overlap between .cmv-hist-current and .cmv-hist-meta`).toBe(0)
        expect(mob.runW, `${theme} 390: .cmv-hist-run has non-zero readable width`).toBeGreaterThan(20)
        expect(Math.abs(mob.metaContentLeft - mob.mainLeft), `${theme} 390: .cmv-hist-meta aligns flush under .cmv-hist-main`).toBeLessThanOrEqual(2)
        expect(mob.pageScrollW, `${theme} 390: page width <= 390`).toBeLessThanOrEqual(390)

        const axe390 = await new AxeBuilder({ page })
          .include('.cmv-hist-list')
          .withRules(['color-contrast'])
          .analyze()
        expect(axe390.violations, `${theme} 390: 0 axe color-contrast violations`).toEqual([])
        await ctx.close()
      }
    }
  })
})
