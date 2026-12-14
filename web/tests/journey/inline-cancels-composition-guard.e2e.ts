/**
 * inline-cancels-composition-guard (openspec fix-inline-cancels-composition-guard,
 * design 5, J1–J3): real Chromium CDP `Input.imeSetComposition` + Escape across
 * all three classes of the change:
 *
 *   J1  Struck layer close: `ResultsTreeSidebar` `tree-custom-label` inside
 *       `TorPopover` stays open with typed text intact under IME Escape; real
 *       Escape closes via `layers.ts` capture phase and returns focus to
 *       `tree-group-by`.
 *   J2  Inline renames: `MilestonesTable` (wide 1440 and narrow 390) and
 *       `DefectHeader` (1440, keeping the seeded title unedited before the real
 *       Escape per design 6 hazard 5) stay open with zero PATCH under IME
 *       Escape and close under real Escape.
 *   J3  Confirm strip, Settings renames & key registry entry gate:
 *       `ConsequenceStrip` (`DismissSuggestionAsk` Note on `DefectsView`),
 *       `FilterGroupsEditor`, `LabelKindRegistry`, and `SpacesSection` stay
 *       open under IME Escape and close/cancel under real unconsumed Escape;
 *       an empty-input `isComposing` Escape on `DefectsView` leaves the defect
 *       detail mounted (`ui/keys.ts` entry gate).
 */
import { test, expect, appReady } from './helpers'
import type { APIRequestContext, CDPSession, Page } from '@playwright/test'

const PROJECT = 'demo'
const CLEAN_PREFIX = 'icg journey '
const STAMP = Date.now().toString(36)
const PREFIX = `${CLEAN_PREFIX}${STAMP}`

test.use({ actionTimeout: 15_000, navigationTimeout: 30_000 })

interface World {
  runId: string
  defectId: string
  defectTitle: string
  suggestionId: string
  milestoneId: string
  milestoneName: string
  filterGroupId: string
  filterGroupName: string
  spaceId: string
  spaceName: string
}

const world: World = {
  runId: '',
  defectId: '',
  defectTitle: '',
  suggestionId: '',
  milestoneId: '',
  milestoneName: `${PREFIX} milestone`,
  filterGroupId: '',
  filterGroupName: `${PREFIX} group`,
  spaceId: '',
  spaceName: `${PREFIX} space`,
}

const idOf = (body: unknown): string =>
  ((body as { data?: { id?: string } | null; id?: string }).data?.id ?? (body as { id?: string }).id)!

async function sweep(request: APIRequestContext): Promise<void> {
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
}

/** Real CDP composition (`Input.imeSetComposition`) followed by `Escape`;
 *  records capture-phase keydown facts (`isComposing`, `defaultPrevented`). */
async function imeEscape(
  page: Page,
  cdp: CDPSession,
  selector: string,
  extraText?: string,
): Promise<{ before: string; visibleAfter: boolean; after: string; keys: string[] }> {
  const loc = page.locator(selector).first()
  await expect(loc, `${selector} visible before IME Escape`).toBeVisible()
  await loc.focus()
  if (extraText !== undefined) {
    await loc.fill(extraText)
  }
  await page.evaluate(() => {
    const w = window as unknown as { __icgKeys?: string[]; __icgCap?: (e: KeyboardEvent) => void }
    if (w.__icgCap) document.removeEventListener('keydown', w.__icgCap, true)
    w.__icgKeys = []
    w.__icgCap = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        w.__icgKeys?.push(`${e.key} composing=${e.isComposing} prevented=${e.defaultPrevented}`)
      }
    }
    document.addEventListener('keydown', w.__icgCap, true)
  })
  await cdp.send('Input.imeSetComposition', { text: 'ka', selectionStart: 0, selectionEnd: 2 })
  await page.waitForTimeout(180)
  const before = await loc.inputValue()
  await page.keyboard.press('Escape')
  await page.waitForTimeout(450)
  const visibleAfter = await loc.isVisible().catch(() => false)
  const after = visibleAfter ? await loc.inputValue().catch(() => '<err>') : '<gone>'
  const keys = await page.evaluate(() => {
    const w = window as unknown as { __icgKeys?: string[]; __icgCap?: (e: KeyboardEvent) => void }
    if (w.__icgCap) document.removeEventListener('keydown', w.__icgCap, true)
    return w.__icgKeys ?? []
  })
  return { before, visibleAfter, after, keys }
}

/** End the synthetic CDP composition cleanly so a subsequent real `Escape`
 *  arrives with `isComposing === false`. */
async function endComposition(page: Page, cdp: CDPSession): Promise<void> {
  await cdp.send('Input.imeSetComposition', { text: '', selectionStart: 0, selectionEnd: 0 })
  await page.waitForTimeout(100)
}

test.beforeAll(async ({ request }) => {
  await sweep(request)

  const runsRes = await request.get(`/api/v1/projects/${PROJECT}/testruns?limit=50`)
  expect(runsRes.ok(), 'seeded testruns readable').toBe(true)
  const runs = ((await runsRes.json()) as {
    data?: Array<{ id: string; lifecycle?: string; counters?: { total?: number } }>
  }).data ?? []
  const withResults = runs.find((r) => r.lifecycle === 'finished' && (r.counters?.total ?? 0) > 0) ?? runs[0]
  expect(withResults, 'at least one finished testrun with results exists').toBeTruthy()
  world.runId = withResults!.id

  const defRes = await request.get(`/api/v1/projects/${PROJECT}/defects?limit=5`)
  expect(defRes.ok(), 'seeded defects readable').toBe(true)
  const defs = ((await defRes.json()) as { data?: Array<{ id: string; title: string }> }).data ?? []
  expect(defs.length, 'at least one seeded defect exists').toBeGreaterThan(0)
  world.defectId = defs[0]!.id
  world.defectTitle = defs[0]!.title

  const queueRes = await request.get(`/api/v1/projects/${PROJECT}/triage/queue?limit=5`)
  expect(queueRes.ok(), 'seeded triage queue readable').toBe(true)
  const sugs = ((await queueRes.json()) as { data?: Array<{ id: string }> }).data ?? []
  expect(sugs.length, 'at least one open suggestion exists').toBeGreaterThan(0)
  world.suggestionId = sugs[0]!.id

  const msCreate = await request.post(`/api/v1/projects/${PROJECT}/milestones`, {
    data: { name: world.milestoneName, kind: 'milestone', description: 'journey fixture (icg)' },
  })
  expect(msCreate.ok(), `created fixture milestone (${msCreate.status()})`).toBe(true)
  world.milestoneId = idOf(await msCreate.json())

  const fgCreate = await request.post(`/api/v1/projects/${PROJECT}/settings/filter-groups`, {
    data: { name: world.filterGroupName },
  })
  expect(fgCreate.ok(), `created fixture filter group (${fgCreate.status()})`).toBe(true)
  world.filterGroupId = idOf(await fgCreate.json())

  const spCreate = await request.post('/api/v1/admin/spaces', {
    data: { name: world.spaceName, position: 99 },
  })
  expect(spCreate.ok(), `created fixture space (${spCreate.status()})`).toBe(true)
  world.spaceId = idOf(await spCreate.json())
})

test.afterAll(async ({ request }) => {
  await sweep(request)
})

test('J1 (struck layer close): ResultsTreeSidebar tree-custom-label in TorPopover stands under IME Escape and closes onto tree-group-by on real Escape', async ({ page, context, clean }) => {
  const cdp = await context.newCDPSession(page)
  await page.goto(`/spaces/general/projects/${PROJECT}/testruns/${encodeURIComponent(world.runId)}`)
  await appReady(page)

  const trigger = page.getByTestId('tree-group-by')
  await expect(trigger).toBeVisible()
  await trigger.click()
  await page.getByTestId('tree-group-custom').click()

  const ime = await imeEscape(page, cdp, '[data-testid="tree-custom-label"]', 'sev')
  console.log(`J1 ResultsTreeSidebar IME: ${JSON.stringify(ime)}`)
  expect(ime.keys.some((k) => k.startsWith('Escape composing=true')), 'J1: Chromium emitted a real composing Escape').toBe(true)
  expect.soft(ime.visibleAfter, 'J1: tree-custom-label stays visible under IME Escape').toBe(true)
  expect.soft(ime.after, 'J1: typed text stays intact under IME Escape').toBe(ime.before)
  expect.soft(await page.getByTestId('tree-group-custom').isVisible(), 'J1: TorPopover stays open under IME Escape').toBe(true)

  // Guard: real Escape closes TorPopover via capture-phase layers.ts and returns focus to tree-group-by
  if (ime.visibleAfter) {
    await endComposition(page, cdp)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(450)
    await expect(page.getByTestId('tree-group-custom'), 'J1: real Escape closes TorPopover').toBeHidden()
    const activeTestid = await page.evaluate(() => document.activeElement?.getAttribute('data-testid'))
    expect(activeTestid, 'J1: real Escape returns focus to tree-group-by').toBe('tree-group-by')
  }

  clean('J1 ResultsTreeSidebar')
})

test('J2 (inline renames): MilestonesTable (wide 1440 & narrow 390) and DefectHeader (1440) stand with zero PATCH under IME Escape and close on real Escape', async ({ browser, clean }) => {
  // 1. MilestonesTable at wide (1440) and narrow (390)
  for (const [label, vp, hasTouch] of [
    ['MilestonesTable-wide-1440', { width: 1440, height: 900 }, false],
    ['MilestonesTable-narrow-390', { width: 390, height: 844 }, true],
  ] as const) {
    const ctx = await browser.newContext({ viewport: vp, hasTouch })
    const page = await ctx.newPage()
    const cdp = await ctx.newCDPSession(page)
    const patches: string[] = []
    page.on('request', (req) => {
      if (req.method() === 'PATCH') patches.push(req.url())
    })
    try {
      await page.goto(`/spaces/general/projects/${PROJECT}/milestones`)
      await appReady(page)
      const menuBtn = page.getByTestId(`milestone-menu-${world.milestoneName}`)
      await expect(menuBtn, `${label}: fixture milestone row menu visible`).toBeVisible()
      await menuBtn.click()
      await page.locator('.menu-item', { hasText: 'Rename' }).first().click()
      // wait past the row menu TorPopover exit fade
      await page.waitForTimeout(250)

      const ime = await imeEscape(page, cdp, 'input[aria-label="Milestone name"]')
      console.log(`J2 ${label} IME: ${JSON.stringify({ ...ime, patches })}`)
      expect(ime.keys.some((k) => k.startsWith('Escape composing=true')), `${label}: real composing Escape observed`).toBe(true)
      expect.soft(ime.visibleAfter, `${label}: rename input stays visible under IME Escape`).toBe(true)
      expect.soft(ime.after, `${label}: rename draft intact under IME Escape`).toBe(ime.before)
      expect.soft(patches, `${label}: zero PATCH under IME Escape`).toEqual([])

      if (ime.visibleAfter) {
        await endComposition(page, cdp)
        await page.keyboard.press('Escape')
        await page.waitForTimeout(300)
        await expect(page.locator('input[aria-label="Milestone name"]'), `${label}: real Escape closes rename input`).toBeHidden()
        expect(patches, `${label}: zero PATCH after real Escape`).toEqual([])
      }
    } finally {
      await ctx.close()
    }
  }

  // 2. DefectHeader at 1440 (design 6 hazard 5: keep title unedited before the real Escape)
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  const page = await ctx.newPage()
  const cdp = await ctx.newCDPSession(page)
  const patches: Array<{ url: string; body: string | null }> = []
  page.on('request', (req) => {
    if (req.method() === 'PATCH') patches.push({ url: req.url(), body: req.postData() })
  })
  try {
    await page.goto(`/spaces/general/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`)
    await appReady(page)
    await expect(page.locator(`.dhead [title="${world.defectId}"]`).first(), 'DefectHeader: seeded defect loaded').toBeVisible()
    await expect(page.getByTestId('defect-rename')).toBeVisible()
    await page.getByTestId('defect-rename').click()

    const ime = await imeEscape(page, cdp, '[data-testid="defect-title-input"]')
    console.log(`J2 DefectHeader-1440 IME: ${JSON.stringify({ ...ime, patches })}`)
    expect(ime.keys.some((k) => k.startsWith('Escape composing=true')), 'DefectHeader: real composing Escape observed').toBe(true)
    expect.soft(ime.visibleAfter, 'DefectHeader: rename input stays visible under IME Escape').toBe(true)
    expect.soft(ime.after, 'DefectHeader: rename draft intact under IME Escape').toBe(ime.before)
    expect.soft(patches, 'DefectHeader: zero PATCH under IME Escape').toEqual([])

    if (ime.visibleAfter) {
      await endComposition(page, cdp)
      // Hazard 5: restore the seeded title before real Escape so pre-existing saveRename blur (8a) stays unprovoked
      await page.getByTestId('defect-title-input').fill(world.defectTitle)
      await page.keyboard.press('Escape')
      await page.waitForTimeout(300)
      await expect(page.getByTestId('defect-title-input'), 'DefectHeader: real Escape closes rename input').toBeHidden()
      expect(patches, 'DefectHeader: zero PATCH after real Escape on unedited title').toEqual([])
    }
  } finally {
    await ctx.close()
  }

  clean('J2 inline renames')
})

test('J3 (confirm strip, Settings renames & empty-field keymap): ConsequenceStrip, FilterGroupsEditor, LabelKindRegistry, SpacesSection and ui/keys.ts stand under IME Escape and close on real Escape', async ({ page, context, clean }) => {
  const cdp = await context.newCDPSession(page)

  // 1. ConsequenceStrip (DismissSuggestionAsk Note on DefectsView)
  await page.goto(`/spaces/general/projects/${PROJECT}/defects?s=${encodeURIComponent(world.suggestionId)}`)
  await appReady(page)
  await expect(page.locator(`.dhead [title="${world.suggestionId}"]`).first(), 'J3 ConsequenceStrip: seeded suggestion settled').toBeVisible()
  // let DefectsView's initial SSE onResume debounced trueUp (400ms) settle so liveLoad does not reset dismissAsk mid-step
  await page.waitForTimeout(700)
  const dismissBtn = page.locator('.dhead button', { hasText: /Dismiss/i }).first()
  await expect(dismissBtn, 'J3 ConsequenceStrip: Dismiss button visible').toBeVisible()
  await dismissBtn.click()
  const imeStrip = await imeEscape(page, cdp, '[data-testid="dismiss-ask-note"]', 'reason ')
  console.log(`J3 ConsequenceStrip IME: ${JSON.stringify(imeStrip)}`)
  expect(imeStrip.keys.some((k) => k.startsWith('Escape composing=true')), 'J3 ConsequenceStrip: real composing Escape observed').toBe(true)
  expect.soft(imeStrip.visibleAfter, 'J3 ConsequenceStrip: note input stays visible under IME Escape').toBe(true)
  expect.soft(imeStrip.after, 'J3 ConsequenceStrip: note text intact under IME Escape').toBe(imeStrip.before)
  expect.soft(await page.locator('.cstrip').first().isVisible(), 'J3 ConsequenceStrip: strip stays visible under IME Escape').toBe(true)
  if (imeStrip.visibleAfter) {
    await endComposition(page, cdp)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(300)
    await expect(page.locator('.cstrip'), 'J3 ConsequenceStrip: real Escape closes strip').toHaveCount(0)
  }

  // 2. FilterGroupsEditor
  const fgPatches: string[] = []
  const onFgReq = (req: { method: () => string; url: () => string }) => {
    if (req.method() === 'PATCH') fgPatches.push(req.url())
  }
  page.on('request', onFgReq)
  await page.goto(`/settings?scope=project&project=${PROJECT}&section=filters`)
  await appReady(page)
  const fgBtn = page.locator('button.gname', { hasText: world.filterGroupName }).first()
  await expect(fgBtn, 'J3 FilterGroupsEditor: fixture group visible').toBeVisible()
  await fgBtn.click()
  const imeFg = await imeEscape(page, cdp, 'input[aria-label="Group name"]')
  console.log(`J3 FilterGroupsEditor IME: ${JSON.stringify({ ...imeFg, fgPatches })}`)
  expect(imeFg.keys.some((k) => k.startsWith('Escape composing=true')), 'J3 FilterGroupsEditor: real composing Escape observed').toBe(true)
  expect.soft(imeFg.visibleAfter, 'J3 FilterGroupsEditor: rename input stays visible under IME Escape').toBe(true)
  expect.soft(imeFg.after, 'J3 FilterGroupsEditor: rename draft intact under IME Escape').toBe(imeFg.before)
  if (imeFg.visibleAfter) {
    await endComposition(page, cdp)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(300)
    await expect(page.locator('input[aria-label="Group name"]'), 'J3 FilterGroupsEditor: real Escape closes rename input').toBeHidden()
  }
  expect.soft(fgPatches, 'J3 FilterGroupsEditor: zero PATCH').toEqual([])
  page.off('request', onFgReq)

  // 3. LabelKindRegistry
  const lkPuts: string[] = []
  const onLkReq = (req: { method: () => string; url: () => string }) => {
    if (req.method() === 'PUT') lkPuts.push(req.url())
  }
  page.on('request', onLkReq)
  await page.goto(`/settings?scope=project&project=${PROJECT}&section=labels`)
  await appReady(page)
  const lkBtn = page.locator('button.iconbtn.rename, button.displayname').first()
  await expect(lkBtn, 'J3 LabelKindRegistry: rename button visible').toBeVisible()
  await lkBtn.click()
  const imeLk = await imeEscape(page, cdp, 'input[aria-label="Display name"]')
  console.log(`J3 LabelKindRegistry IME: ${JSON.stringify({ ...imeLk, lkPuts })}`)
  expect(imeLk.keys.some((k) => k.startsWith('Escape composing=true')), 'J3 LabelKindRegistry: real composing Escape observed').toBe(true)
  expect.soft(imeLk.visibleAfter, 'J3 LabelKindRegistry: rename input stays visible under IME Escape').toBe(true)
  expect.soft(imeLk.after, 'J3 LabelKindRegistry: rename draft intact under IME Escape').toBe(imeLk.before)
  if (imeLk.visibleAfter) {
    await endComposition(page, cdp)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(300)
    await expect(page.locator('input[aria-label="Display name"]'), 'J3 LabelKindRegistry: real Escape closes rename input').toBeHidden()
  }
  expect.soft(lkPuts, 'J3 LabelKindRegistry: zero PUT').toEqual([])
  page.off('request', onLkReq)

  // 4. SpacesSection (moved from @keyup.esc to @keydown.esc)
  await page.goto('/settings?scope=global&section=spaces')
  await appReady(page)
  const spCard = page.getByTestId(`space-card-${world.spaceId}`)
  await expect(spCard, 'J3 SpacesSection: fixture space card visible').toBeVisible()
  await spCard.getByTestId('space-rename').click()
  const spSel = `input[aria-label="Rename ${world.spaceName}"]`
  const imeSp = await imeEscape(page, cdp, spSel)
  console.log(`J3 SpacesSection IME: ${JSON.stringify(imeSp)}`)
  expect(imeSp.keys.some((k) => k.startsWith('Escape composing=true')), 'J3 SpacesSection: real composing Escape observed').toBe(true)
  expect.soft(imeSp.visibleAfter, 'J3 SpacesSection: rename input stays visible under IME Escape').toBe(true)
  expect.soft(imeSp.after, 'J3 SpacesSection: rename draft intact under IME Escape').toBe(imeSp.before)
  if (imeSp.visibleAfter) {
    await endComposition(page, cdp)
    await page.keyboard.press('Escape')
    await page.waitForTimeout(300)
    await expect(page.locator(spSel), 'J3 SpacesSection: real Escape closes rename input').toBeHidden()
  }

  // 5. ui/keys.ts empty-input isComposing Escape on DefectsView
  await page.goto(`/spaces/general/projects/${PROJECT}/defects/${encodeURIComponent(world.defectId)}`)
  await appReady(page)
  await expect(page.locator(`.dhead [title="${world.defectId}"]`).first(), 'J3 ui/keys.ts: defect detail settled').toBeVisible()
  await expect(page.getByTestId('defect-title'), 'J3 ui/keys.ts: defect detail mounted').toBeVisible()
  const emptyDispatch = await page.evaluate(() => {
    const host = document.querySelector('[data-testid="defect-title"]')?.parentElement
    const tmp = document.createElement('input')
    tmp.type = 'text'
    tmp.value = ''
    host?.appendChild(tmp)
    tmp.focus()
    const ev = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    tmp.dispatchEvent(ev)
    const prevented = ev.defaultPrevented
    tmp.remove()
    return { prevented }
  })
  await page.waitForTimeout(350)
  const detailVisibleAfter = await page.getByTestId('defect-title').isVisible().catch(() => false)
  console.log(`J3 ui/keys.ts empty-input IME: ${JSON.stringify({ ...emptyDispatch, url: page.url(), detailVisibleAfter })}`)
  expect.soft(emptyDispatch.prevented, 'J3 ui/keys.ts: empty-input isComposing Escape stays unprevented').toBe(false)
  expect.soft(page.url(), 'J3 ui/keys.ts: defect URL unmoved').toContain(world.defectId)
  expect.soft(detailVisibleAfter, 'J3 ui/keys.ts: defect detail stays mounted').toBe(true)

  clean('J3 strip, Settings renames & keymap')
})
