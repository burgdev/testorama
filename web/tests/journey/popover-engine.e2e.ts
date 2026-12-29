/**
 * THE POPOVER ENGINE (openspec fix-popover-engine-retake, design 5's journey
 * cells J1 to J4; the unit pins P1 to P9, S1 to S3 and L1 live in
 * web/tests/ui/). Every cell was written FIRST and read RED on a build of the
 * tip, with the numbers the design names in its failure messages.
 *
 *   J1  AN OPEN NEVER SCROLLS THE DOCUMENT (item 1). The engine's focus fired
 *       as a plain `focus()` on the UNPLACED panel (the follower places it
 *       one task later) and a document that can scroll scrolled to the end
 *       of the body: on `/settings` General the description popover opened
 *       off-screen at every width up to 1024 (the document 0 → 467 at 390,
 *       386 at 550, 287 at 640, 296 at 820, 322 at 1024). The engine's own
 *       focus now carries `preventScroll`. The cell reads the document's
 *       scroll before and after the open at 390 touch, 550, 640, 820 and
 *       1024, both themes, by a pointer press and by Enter. THE CELLS STAND
 *       ON Labels and properties since simplify-settings-sections took
 *       Reports and the footer off General: the page has to scroll.
 *   J2  A RETAKE AFTER A PICK KEEPS THE PANEL (item 2). A v-model host that
 *       closed its popover itself (the runs list's grouping picker) and a
 *       trigger click inside the 120 ms exit: the retake reported nothing,
 *       the panel unmounted under the live layer and the trigger answered
 *       nothing (five of five on the tip). THE RACE IS ELIMINATED, never
 *       retried (design 6, hazard 5): the page clock is installed after the
 *       open and PAUSED, so the exit's timer is installed and cannot run
 *       before the re-click lands; the clock runs after it. Under the paused
 *       clock only one-shot reads run (`evaluate`, real pointer presses):
 *       Playwright's own polling rides the frame the clock holds.
 *   J3  A CARD THAT GROWS AFTER THE OPEN COMES BACK INSIDE (item 4). The
 *       shift was read once; the description popover with a block appended
 *       after the open ended at [824, 1550] with the document 1550 wide at
 *       1440, and a 14 px growth at 390 left the left edge 2.8 px past the
 *       gutter. The block stands for a HOST's ASYNC CONTENT (design 6,
 *       hazard 6); the cell's facts are the engine's alone (the wrapper's
 *       box, the document's width), never a host's layout. A card wider than
 *       the room less both gutters is its host's content to bound, so the
 *       390 leg grows WITHIN the room.
 *   J4  A SHEET's KEYS ANSWER FROM THE OPEN (item 3). The stack lands the
 *       layer's container in the push and the sheet never landed its own:
 *       the focus rested on `[data-tor-layer]`, one level above
 *       `.tor-sheet-frame`, and the arrows were dead until a tap into the
 *       body (4 of 4 on the tip). The sheet now lands its frame one tick
 *       after the open. The report's Defects sheet at 390 touch by a tap and
 *       by Enter (ArrowRight steps the pick), the registry's sheet at 820
 *       and 390 (ArrowRight steps its pager), the nav's More menu at 390.
 *
 * THE JOURNEY's RUN IS ITS OWN for J4's report leg (the report-defects-sheet
 * journey's shape: two failed results of distinct messages, one suggestion
 * confirmed; hidden at the end, its defect closed as invalid, its suggestion
 * dismissed — each call bounded). Themes by the H1 recipe
 * (ds-defects-floors.e2e.ts). The fetch guard (`clean`) reads at each step.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const PROJECT = 'demo'
const GUTTER = 8 - 0.5

/** a tier of the battery: the phone tiers with a coarse pointer (the
 *  standing recipe: `hasTouch` + `isMobile` below 1024) */
interface Tier { width: number; touch: boolean; theme: 'light' | 'dark' }
const TIERS: Tier[] = [
  { width: 390, touch: true, theme: 'light' }, { width: 390, touch: true, theme: 'dark' },
  { width: 550, touch: false, theme: 'light' }, { width: 550, touch: false, theme: 'dark' },
  { width: 640, touch: false, theme: 'light' }, { width: 640, touch: false, theme: 'dark' },
  { width: 820, touch: true, theme: 'light' }, { width: 820, touch: true, theme: 'dark' },
  { width: 1024, touch: false, theme: 'light' }, { width: 1024, touch: false, theme: 'dark' },
]
const heightOf = (width: number) => (width >= 1024 ? 900 : 844)

/** NOTHING STORED SHADOWS THE EMULATED MEDIA (the H1 recipe,
 *  report-defects-sheet.e2e.ts): the stored mode is cleared before the
 *  app's own scripts run, so the resolved scheme follows the emulated one */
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

/** A PAIR's SHOT — taken AFTER the facts are read and logged and BEFORE
 *  they are asserted, so a red build leaves its evidence too. Under
 *  POPVER_PAIRS_DIR when a lane names it (the UI review's before and after
 *  pairs, one flat directory per build), else in the test's own output (the
 *  config's gitignored artifacts directory). */
const PAIRS_DIR = (process.env.POPVER_PAIRS_DIR ?? '').replace(/\/$/, '')
async function shot(page: Page, name: string): Promise<void> {
  const path = PAIRS_DIR ? `${PAIRS_DIR}/${name}.png` : test.info().outputPath(`${name}.png`)
  await page.screenshot({ path })
  console.log(`shot ${path}`)
}

/** the document's scroll, the first popover card's box and where the focus rests */
const openFacts = (page: Page) => page.evaluate(() => {
  const round = (n: number) => Math.round(n * 10) / 10
  const panel = document.querySelector<HTMLElement>('.tor-pop')
  const r = panel?.getBoundingClientRect()
  const a = document.activeElement
  return {
    y: Math.round(window.scrollY),
    range: document.scrollingElement ? document.scrollingElement.scrollHeight - window.innerHeight : null,
    vw: window.innerWidth,
    vh: window.innerHeight,
    panel: r ? [round(r.left), round(r.top), round(r.right), round(r.bottom)] : null,
    focusInPanel: !!a && !!panel && (a === panel || panel.contains(a)),
    focusOn: a ? `${a.tagName}.${(a.className || '').toString().split(' ')[0] ?? ''}#${a.getAttribute('data-testid') ?? ''}` : null,
    focusIsTrigger: !!a && a.getAttribute('data-testid') === 'tor-page-header-desc-more',
  }
})

/** the page header's description popover: the app ready, the trigger in view, the page settled.
 *  THE PAGE SCROLLS: Labels and properties of a project (openspec
 *  simplify-settings-sections: General lost Reports and the footer) */
async function atSettingsLabels(page: Page, theme: 'light' | 'dark'): Promise<void> {
  await clearStoredTheme(page)
  await page.goto('/settings?section=labels')
  await appReady(page)
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
  // THE TRIGGER IS STAGED (simplify-ui-words): the page's sentence is one short
  // line now and fits from 550 up, so the header, which MEASURES truncation and
  // never assumes it, offers no "?" there. The cells need the trigger, not the
  // words: the header's line is lengthened in place, and the measure puts the
  // trigger at the row's end, where a sentence too long for the row has it
  await page.locator('.tor-page-header-desc').evaluate((el) => el.append(' and so on'.repeat(40)))
  await expect(page.getByTestId('tor-page-header-desc-more')).toBeVisible()
  await page.waitForTimeout(600) // the fonts and the first layout landed
}

/** an open of the description popover: `pointer` (a tap on a touch tier, a click elsewhere) or `keyboard` (Enter on the focused trigger) */
async function openDescription(page: Page, how: 'pointer' | 'keyboard', touch: boolean): Promise<void> {
  const trig = page.getByTestId('tor-page-header-desc-more')
  if (how === 'pointer') {
    if (touch) await trig.tap()
    else await trig.click()
  } else {
    await trig.focus()
    await page.keyboard.press('Enter')
  }
  await expect(page.locator('.tor-pop')).toBeVisible()
  await page.waitForTimeout(450)
}

// ── J1: an open never scrolls the document ──────────────────────────────
for (const tier of TIERS) {
  test.describe(`J1 @${tier.width}${tier.touch ? ' touch' : ''} (${tier.theme})`, () => {
    test.use({ viewport: { width: tier.width, height: heightOf(tier.width) }, hasTouch: tier.touch, isMobile: tier.touch, colorScheme: tier.theme })
    test("an open never scrolls the document: the description popover on /settings Labels and properties, by a pointer press and by Enter", async ({ page, clean }) => {
      await atSettingsLabels(page, tier.theme)
      for (const how of ['pointer', 'keyboard'] as const) {
        const before = await openFacts(page)
        expect(before.range, `@${tier.width}: a document that can scroll, else the cell reads nothing`).toBeGreaterThan(200)
        await openDescription(page, how, tier.touch)
        const after = await openFacts(page)
        console.log(`J1 @${tier.width} ${tier.theme} ${how}: range ${before.range}; scroll ${before.y} -> ${after.y}; panel ${JSON.stringify(after.panel)} in ${after.vw}x${after.vh}; focus ${after.focusOn} (in panel: ${after.focusInPanel})`)
        await shot(page, `j1-${tier.width}-${tier.theme}-${how}`)
        expect(after.y, `${how} @${tier.width} ${tier.theme}: the document's scroll is the same before and after the open (before fix-popover-engine it scrolled to the end of a General section: 467 at 390, 296 at 820, 322 at 1024)`).toBe(before.y)
        expect(after.panel, `${how} @${tier.width} ${tier.theme}: the card is up`).toBeTruthy()
        expect(after.panel![1], `${how} @${tier.width} ${tier.theme}: the panel's top edge is inside the viewport`).toBeGreaterThanOrEqual(0)
        expect(after.panel![3], `${how} @${tier.width} ${tier.theme}: the panel's bottom edge is inside the viewport`).toBeLessThanOrEqual(after.vh)
        expect(after.panel![0], `${how} @${tier.width} ${tier.theme}: the panel's left edge is inside the viewport`).toBeGreaterThanOrEqual(0)
        expect(after.panel![2], `${how} @${tier.width} ${tier.theme}: the panel's right edge is inside the viewport`).toBeLessThanOrEqual(after.vw)
        expect(after.focusInPanel, `${how} @${tier.width} ${tier.theme}: K2, the focus is on the panel`).toBe(true)
        await page.keyboard.press('Escape')
        await expect(page.locator('.tor-pop')).toHaveCount(0)
        await page.waitForTimeout(200)
        const esc = await openFacts(page)
        console.log(`J1 @${tier.width} ${tier.theme} ${how}: Escape -> scroll ${esc.y}, focus ${esc.focusOn}`)
        expect(esc.y, `${how} @${tier.width} ${tier.theme}: Escape leaves the scroll where the open left it`).toBe(before.y)
        expect(esc.focusIsTrigger, `${how} @${tier.width} ${tier.theme}: Escape returns the focus to the trigger`).toBe(true)
      }
      clean(`J1 @${tier.width} ${tier.theme}`)
    })
  })
}

// ── J2: a retake after a pick keeps the panel ───────────────────────────
const pickerFacts = (page: Page) => page.evaluate(() => {
  const pop = document.querySelector<HTMLElement>('.tgp-pop')
  const a = document.activeElement
  return {
    panel: !!pop,
    closing: !!document.querySelector('.tgp-pop')?.closest('.tor-pop')?.classList.contains('tor-pop-closing'), // the engine's class rides the card AROUND the picker's panel
    layers: document.querySelectorAll('[data-tor-layer]').length,
    expanded: document.querySelector('[data-testid="group-by-add"]')?.getAttribute('aria-expanded') ?? null,
    focusInPanel: !!pop && !!a && (a === pop || pop.contains(a)),
  }
})

for (const tier of [{ width: 1440, touch: false }, { width: 390, touch: true }]) {
  test.describe(`J2 @${tier.width}${tier.touch ? ' touch' : ''}`, () => {
    test.use({ viewport: { width: tier.width, height: heightOf(tier.width) }, hasTouch: tier.touch, isMobile: tier.touch, colorScheme: 'light' })
    test("a retake after a pick keeps the panel: the runs list's grouping picker, the trigger clicked inside the exit", async ({ page, clean }) => {
      await page.goto(`/projects/${PROJECT}/testruns`)
      await appReady(page)
      const trig = page.getByTestId('group-by-add').first()
      await expect(trig).toBeVisible()
      await trig.click()
      const opt = page.locator('[data-testid^="group-by-add-field-"]').first()
      await expect(opt).toBeVisible()
      await page.waitForTimeout(300)
      const ob = (await opt.boundingBox())!
      const tb = (await trig.boundingBox())!
      const press = async (b: { x: number; y: number; width: number; height: number }) => {
        const x = b.x + b.width / 2
        const y = b.y + b.height / 2
        if (tier.touch) await page.touchscreen.tap(x, y)
        else await page.mouse.click(x, y)
      }
      const opened = await pickerFacts(page)
      expect(opened, 'the picker is open: a panel, one layer, aria-expanded true').toEqual({ panel: true, closing: false, layers: 1, expanded: 'true', focusInPanel: expect.any(Boolean) })

      // THE EXIT's TIMER IS HELD: installed after the open, paused at once — the pick's 120 ms
      // exit timer cannot run before the re-click lands, on any box
      await page.clock.install()
      await page.clock.pauseAt((await page.evaluate(() => Date.now())) + 25)
      await press(ob) // THE PICK: the host closes the popover through its own `open` false
      const midFade = await pickerFacts(page)
      expect(midFade, 'the pick began the exit: the panel fading, its layer still in the stack, the trigger collapsed').toMatchObject({ panel: true, closing: true, layers: 1, expanded: 'false' })
      await press(tb) // THE RE-CLICK inside the exit: the retake
      const atRetake = await pickerFacts(page)
      await page.clock.runFor(400)
      await page.clock.resume()
      await page.waitForTimeout(300)
      // the facts are read and logged BEFORE they are asserted: the red on the tip carries its own numbers
      const after = await pickerFacts(page)
      console.log(`J2 @${tier.width}: mid-fade ${JSON.stringify(midFade)}; at the retake ${JSON.stringify(atRetake)}; after ${JSON.stringify(after)}`)
      await shot(page, `j2-${tier.width}-after-retake`)
      expect(after.panel, 'the panel is shown after the retake (before this change: no panel)').toBe(true)
      expect(after.closing).toBe(false)
      expect(after.layers, 'one layer in the stack (before this change: the layer stood under an unmounted panel)').toBe(1)
      expect(after.expanded, "the trigger reads aria-expanded true (before this change: false, five of five)").toBe('true')
      expect(after.focusInPanel, 'K2: the focus is inside the panel').toBe(true)
      await expect(page.locator('.tgp-pop')).toBeVisible()
      // the trigger's next click CLOSES it (before this change: the click opened nothing and the layer stood)
      await trig.click()
      await expect(page.locator('.tgp-pop')).toHaveCount(0)
      await page.waitForTimeout(300)
      expect((await pickerFacts(page)).layers, 'no layer stands after the close').toBe(0)
      clean(`J2 @${tier.width}`)
    })
  })
}

// ── J3: a card that grows after the open comes back inside ──────────────
interface GrowthFacts { box: number[] | null; translate: string | null; placement: string | null; docW: number; vw: number; blockW: number | null }
const growthFacts = (page: Page) => page.evaluate(() => {
  const round = (n: number) => Math.round(n * 10) / 10
  const el = document.querySelector<HTMLElement>('.tor-pop')
  const wrap = el?.closest<HTMLElement>('.v-binder-follower-content')
  const r = el?.getBoundingClientRect()
  const g = document.querySelector<HTMLElement>('[data-journey-grow]')
  return {
    box: r ? [round(r.left), round(r.right), round(r.width)] : null,
    translate: wrap?.style.translate ?? null,
    placement: wrap?.getAttribute('v-placement') ?? null,
    docW: document.documentElement.scrollWidth,
    vw: window.innerWidth,
    blockW: g ? round(g.getBoundingClientRect().width) : null,
  } satisfies GrowthFacts
})

/** the growth: a block appended to the OPEN card — the stand-in for a host's
 *  async content (design 6, hazard 6): zero height, unbreakable, `width` wide */
const growCard = (page: Page, width: string) => page.evaluate((w) => {
  const el = document.querySelector<HTMLElement>('.tor-pop')!
  const d = document.createElement('div')
  d.textContent = 'xx'
  d.style.cssText = `white-space:nowrap;max-width:none;width:${w};overflow:visible;line-height:0;height:0`
  d.setAttribute('data-journey-grow', '')
  el.append(d)
}, width)
/** two frames of the page */
const twoFrames = (page: Page) => page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 0)))))

for (const leg of [
  { width: 1440, touch: false, block: '700px', what: 'a 700px block' },
  { width: 390, touch: true, block: 'calc(92vw - 12px)', what: 'a block growing the card 14px, within the room' },
]) {
  for (const theme of ['light', 'dark'] as const) {
    test.describe(`J3 @${leg.width}${leg.touch ? ' touch' : ''} (${theme})`, () => {
      test.use({ viewport: { width: leg.width, height: heightOf(leg.width) }, hasTouch: leg.touch, isMobile: leg.touch, colorScheme: theme })
      test(`a card that grows after the open comes back inside: the description popover with ${leg.what} appended`, async ({ page, clean }) => {
        await atSettingsLabels(page, theme)
        await openDescription(page, 'pointer', leg.touch)
        const pre = await growthFacts(page)
        await growCard(page, leg.block)
        await twoFrames(page)
        const soon = await growthFacts(page)
        await page.waitForTimeout(600)
        const post = await growthFacts(page)
        console.log(`J3 @${leg.width} ${theme}: pre ${JSON.stringify(pre.box)} translate '${pre.translate}' (${pre.placement}); block ${post.blockW}px -> within two frames ${JSON.stringify(soon.box)} translate '${soon.translate}'; settled ${JSON.stringify(post.box)} translate '${post.translate}'; document ${post.docW}/${post.vw}`)
        await shot(page, `j3-${leg.width}-${theme}-grown`)
        const at = `${leg.width} ${theme}`
        expect(post.box![2], `${at}: the card grew (the block is ${post.blockW}px wide)`).toBeGreaterThan(pre.box![2] + 1)
        expect(soon.box, `${at}: within two frames of the change the shift is read again`).toEqual(post.box)
        expect(post.box![0], `${at}: the card's left edge holds the 8px gutter (before this change: ${leg.width === 1440 ? '[824, 1550], the document 1550 wide' : 'the left edge 2.8px past the gutter'})`).toBeGreaterThanOrEqual(GUTTER)
        expect(post.box![1], `${at}: the card's right edge holds the gutter of ${post.vw}`).toBeLessThanOrEqual(post.vw - GUTTER)
        expect(post.docW, `${at}: the document is exactly the viewport's width`).toBe(post.vw)
        expect(post.translate, `${at}: the wrapper carries the shift and the card none`).not.toBe('')
        clean(`J3 @${leg.width} ${theme}`)
      })
    })
  }
}

// ── J4: a sheet's keys answer from the open ─────────────────────────────
interface SheetFacts { onFrame: boolean; onRoot: boolean; y: number; hash: string; pager: string | null; where: string }
const sheetFacts = (page: Page) => page.evaluate(() => {
  const a = document.activeElement
  return {
    onFrame: !!a && a.classList.contains('tor-sheet-frame'),
    onRoot: !!a && a.hasAttribute('data-tor-layer'),
    y: Math.round(window.scrollY),
    hash: location.hash,
    pager: document.querySelector('[data-testid="defect-pager-pos"]')?.textContent?.trim() ?? null,
    where: a ? `${a.tagName}.${(a.className || '').toString().split(' ')[0] ?? ''}|${a.hasAttribute('data-tor-layer') ? 'layer-root' : ''}` : 'none',
  } satisfies SheetFacts
})
/** the sheet up and landed: the frame mounted, the motion done */
async function sheetLanded(page: Page): Promise<void> {
  await page.locator('.tor-sheet-frame').first().waitFor({ state: 'visible', timeout: 10_000 })
  await page.waitForTimeout(700)
}
/** the arrow stepped: the fact before differs from the fact after */
async function arrowSteps(page: Page, key: 'ArrowRight' | 'ArrowLeft', read: () => Promise<string>, what: string): Promise<string> {
  const before = await read()
  await page.keyboard.press(key)
  await page.waitForTimeout(600)
  const after = await read()
  expect(after, `${key} ${what}`).not.toBe(before)
  return after
}

interface OwnRun { id: string; defectId: string; suggestionId: string }

/** two failed results, each its own message (a nonce keeps every invocation's
 *  fingerprints fresh); the run is finished so the detector lists its suggestions */
async function createOwnRun(page: Page): Promise<string> {
  const nonce = Date.now().toString(36)
  const now = Date.now()
  const made = await page.request.post(`/api/v1/projects/${PROJECT}/testruns`, {
    data: { external_ref: `journey-popover-engine#${nonce}`, title: 'Journey popover engine' },
  })
  expect(made.ok(), 'the journey creates its own testrun').toBe(true)
  const id = ((await made.json()) as { id?: string }).id
  expect(id, 'the created testrun carries its id').toBeTruthy()
  const posted = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/results`, {
    data: [
      {
        uuid: `journey-popover-engine-alpha-${nonce}`, name: 'engine/alpha', fullName: 'com.journey.engine.EngineTest.alpha',
        status: 'failed', stage: 'finished', start: now, stop: now + 900,
        statusDetails: { message: `journey popover engine ${nonce}: alpha refused the token at the login door` },
      },
      {
        uuid: `journey-popover-engine-beta-${nonce}`, name: 'engine/beta', fullName: 'com.journey.engine.EngineTest.beta',
        status: 'failed', stage: 'finished', start: now + 1000, stop: now + 1800,
        statusDetails: { message: `journey popover engine ${nonce}: beta ignored the voucher in the cart total` },
      },
    ],
  })
  expect(posted.ok(), 'the journey posts two failed results of distinct messages').toBe(true)
  const finished = await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${id}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), 'the journey finishes its run').toBe(true)
  return id!
}

type QueueRow = { id: string; sampleMessage?: string }

/** the detector's two run-scoped suggestions, one confirmed: a defect row beside a queue row */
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
  const confirmed = await page.request.post(`/api/v1/projects/${PROJECT}/triage/queue/${beta!.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the journey confirms one suggestion: a defect row beside a queue row').toBe(true)
  const defectId = ((await confirmed.json()) as { data?: { defectId?: string } }).data?.defectId
  expect(defectId, 'the confirmation answers the defect id').toBeTruthy()
  await expect.poll(
    async () =>
      (((await (await page.request.get(`/api/v1/projects/${PROJECT}/defects?filter=testrun==${id}&state=all&limit=60`)).json()) as { data?: { id: string }[] }).data ?? []).some((d) => d.id === defectId),
    { timeout: 20_000, message: 'the run\'s defects feed lists the confirmed defect' },
  ).toBe(true)
  return { id, defectId: defectId!, suggestionId: alpha!.id }
}

/** leave no trace on the shared server: the run hidden, the defect closed as
 *  invalid, the suggestion dismissed — each call BOUNDED (5 s) */
const CLEANUP_TIMEOUT = 5_000
async function cleanOwnRun(page: Page, runId: string, own: OwnRun | null): Promise<void> {
  await page.request.post(`/api/v1/projects/${PROJECT}/testruns/${runId}/hide`, { data: { reason: 'journey popover engine: hidden at the end' }, timeout: CLEANUP_TIMEOUT })
  if (!own) return
  await page.request.post(`/api/v1/projects/${PROJECT}/defects/${own.defectId}/transition`, { data: { to: 'invalid' }, timeout: CLEANUP_TIMEOUT })
  await page.request.post(`/api/v1/projects/${PROJECT}/triage/queue/${own.suggestionId}/dismiss`, { data: { mode: 'future' }, timeout: CLEANUP_TIMEOUT })
}

/** the fixture's scope: the run is CREATED first (so the finally can hide it
 *  even when its suggestions never land), the cell runs on the finished
 *  fixture, and the test's OWN error is kept over the cleanup's */
async function withOwnRun(page: Page, body: (own: OwnRun) => Promise<void>): Promise<void> {
  const runId = await createOwnRun(page)
  let own: OwnRun | null = null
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

const reportUrl = (id: string) => `/projects/${PROJECT}/testruns/${id}/report`
const rowSel = (id: string) => `[data-testid="run-defects-body"] [data-row-id="${id}"]`
const pickOf = (page: Page) => page.evaluate(() => location.hash)

// the report's Defects sheet at 390 touch, both themes: by a tap and by Enter
for (const theme of ['light', 'dark'] as const) {
  test.describe(`J4 report @390 touch (${theme})`, () => {
    test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, colorScheme: theme, reducedMotion: 'reduce' })
    test("a sheet's keys answer from the open: the report's Defects sheet lands its frame by a tap and by Enter; ArrowRight steps the pick with no tap into the body", async ({ page, clean }) => {
      await withOwnRun(page, async (own) => {
        await clearStoredTheme(page)
        await page.goto(reportUrl(own.id))
        await appReady(page)
        await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
        await page.getByTestId('pane-tab-defects').click()
        await expect(page).toHaveURL(/#tab=defects$/)
        await expect(page.locator(`${rowSel(own.defectId)} .dopen`)).toBeVisible()
        for (const how of ['tap', 'Enter'] as const) {
          const before = await sheetFacts(page)
          const verb = page.locator(`${rowSel(own.defectId)} .dopen`)
          if (how === 'tap') await verb.tap()
          else {
            await verb.focus()
            await page.keyboard.press('Enter')
          }
          await sheetLanded(page)
          const atOpen = await sheetFacts(page)
          console.log(`J4 report @390 ${theme} ${how}: at the open ${JSON.stringify(atOpen)}`)
          await shot(page, `j4-report-390-${theme}-${how}`)
          expect(atOpen.onFrame, `${how}: the focus rests on .tor-sheet-frame (before this change: the layer root, one level above)`).toBe(true)
          expect(atOpen.onRoot, `${how}: never on the layer's container`).toBe(false)
          expect(atOpen.y, `${how}: the document's scroll is unmoved by the open`).toBe(before.y)
          expect(atOpen.hash, `${how}: the pick is the defect's`).toContain(`pick=${own.defectId}`)
          const stepped = await arrowSteps(page, 'ArrowRight', () => pickOf(page), 'steps the pick to the queue row with no tap into the body (before this change: dead, 4 of 4)')
          expect(stepped, `${how}: the step landed on the queue row`).toContain(`pick=${own.suggestionId}`)
          const back = await arrowSteps(page, 'ArrowLeft', () => pickOf(page), 'steps back')
          expect(back, `${how}: and back to the defect`).toContain(`pick=${own.defectId}`)
          const after = await sheetFacts(page)
          expect(after.onFrame, `${how}: the focus still rests on the frame through the steps`).toBe(true)
          expect(after.y, `${how}: the scroll is unmoved through the steps`).toBe(before.y)
          // closed by the keyboard: Escape leaves through the URL, the focus back on the verb
          await page.keyboard.press('Escape')
          await expect(page.locator('.tor-sheet-frame')).toHaveCount(0)
          await expect(page).toHaveURL(/#tab=defects$/)
        }
        clean(`J4 report @390 ${theme}`)
      })
    })
  })
}

// the registry's sheet at 820 and 390 touch: a pointer press on the first row
for (const tier of [{ width: 820, touch: false }, { width: 390, touch: true }]) {
  test.describe(`J4 registry @${tier.width}${tier.touch ? ' touch' : ''}`, () => {
    test.use({ viewport: { width: tier.width, height: heightOf(tier.width) }, hasTouch: tier.touch, isMobile: tier.touch, colorScheme: 'light', reducedMotion: 'reduce' })
    test("a sheet's keys answer from the open: the registry's sheet lands its frame; ArrowRight steps its pager", async ({ page, clean }) => {
      await page.goto(`/projects/${PROJECT}/defects`)
      await appReady(page)
      const first = page.locator('[data-testid="registry-list"] [role="treeitem"]').first()
      await expect(first).toBeVisible()
      await page.waitForTimeout(600)
      const before = await sheetFacts(page)
      if (tier.touch) await first.tap()
      else await first.click()
      await sheetLanded(page)
      const atOpen = await sheetFacts(page)
      console.log(`J4 registry @${tier.width}: at the open ${JSON.stringify(atOpen)}`)
      await shot(page, `j4-registry-${tier.width}`)
      expect(atOpen.onFrame, `@${tier.width}: the focus rests on .tor-sheet-frame (before this change: the layer root)`).toBe(true)
      expect(atOpen.onRoot).toBe(false)
      expect(atOpen.y, `@${tier.width}: the scroll is unmoved by the open`).toBe(before.y)
      expect(atOpen.pager, `@${tier.width}: the sheet's pager reads its position`).toMatch(/^\d+ \/ \d+$/)
      const stepped = await arrowSteps(page, 'ArrowRight', () => page.evaluate(() => document.querySelector('[data-testid="defect-pager-pos"]')?.textContent?.trim() ?? ''), 'steps the pager (before this change: still)')
      expect(stepped, `@${tier.width}: the pager moved one on`).not.toBe(atOpen.pager)
      await page.keyboard.press('Escape')
      await expect(page.locator('.tor-sheet-frame')).toHaveCount(0)
      clean(`J4 registry @${tier.width}`)
    })
  })
}

// the nav's More menu (the bottom placement) at 390 touch
test.describe('J4 nav More @390 touch', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, colorScheme: 'light', reducedMotion: 'reduce' })
  test("a sheet's keys answer from the open: the nav's More menu lands its frame", async ({ page, clean }) => {
    await page.goto(`/projects/${PROJECT}/testruns`)
    await appReady(page)
    const more = page.getByTestId('bottom-bar').locator('button', { hasText: /More/ }).first()
    await expect(more).toBeVisible()
    const before = await sheetFacts(page)
    await more.tap()
    await sheetLanded(page)
    await expect(page.locator('.tor-sheet-frame.tor-sheet-menu')).toBeVisible()
    const atOpen = await sheetFacts(page)
    console.log(`J4 nav More @390: at the open ${JSON.stringify(atOpen)}`)
    await shot(page, `j4-nav-more-390`)
    expect(atOpen.onFrame, "the focus rests on the menu sheet's .tor-sheet-frame (before this change: the layer root)").toBe(true)
    expect(atOpen.onRoot).toBe(false)
    expect(atOpen.y, 'the scroll is unmoved by the open').toBe(before.y)
    await page.keyboard.press('Escape')
    await expect(page.locator('.tor-sheet-frame')).toHaveCount(0)
    clean('J4 nav More @390')
  })
})
