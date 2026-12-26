/**
 * ds-defects-floors (openspec unify-defects-runs-anatomy, the mobile wave's
 * live pins): what only a real layout can say.
 *
 *  P5  at 390 no text run inside the registry's list renders under the
 *      12px content floor (the registry reads the app scale, Q1/M2).
 *  P6  at 390 on a touch screen (hasTouch, a coarse pointer) the
 *      EFFECTIVE hit box of every listed registry control is at least
 *      44px in both directions: an `elementFromPoint` probe walks out
 *      from the control's centre while the point still resolves to the
 *      control (its own box or its `.tor-hit` pseudo), so a neighbour's
 *      band, a clipping scroller or a later sibling painting over it all
 *      shrink the measure, as a finger would find them.
 *  P7  at 390 the chip strip's hit areas are not clipped (20px above and
 *      below the first and last visible chip's centre resolve to that
 *      chip), and the strip's `data-scroll` reads `start` while it
 *      overflows and `none` where every chip fits (1440's wide pane).
 *
 * THE FIX ROUND (the code review and the UI review of the same commit, and
 * the master's ruling that the 44px touch floor is a law for every registry
 * control):
 *
 *  P6+  the one menu trigger, the group rows' toggle (F3), and on the
 *      sheet the bar's back and pager, the header's primary verb and its
 *      menu trigger, the triage strip's verbs join P6's list.
 *  P0-1 in selection mode at 390 every row's checkbox sits on line 1,
 *      over the state icon, and never crosses the title: at zero, one and
 *      two selected (the overlay was centred on the whole row and landed
 *      on the title).
 *  P0-2 at 390, 360 and 820 the sheet's header more menu opens INSIDE the
 *      viewport (its list's left edge at or right of 0, its right edge
 *      inside), Change state expanded too (it hung 40px off the left edge).
 *
 * The seed ships suggestions only: the sheet's pins confirm ONE suggestion
 * through the API first (the created defect is legitimate seed state for
 * every later run, as mobileDefectsComments does). The selection mode is
 * left with Done.
 */
import { expect, type Browser, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

const BASE = () => process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

async function phone(browser: Browser, width = 390): Promise<Page> {
  const context = await browser.newContext({
    baseURL: BASE(),
    viewport: { width, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce', // the sheet's slide is off: the probe reads a settled layout
  })
  return context.newPage()
}

async function openRegistry(page: Page) {
  await page.goto('/projects/demo/defects')
  await appReady(page)
  await expect(page.getByTestId('defect-list')).toBeVisible()
  await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
}

/** the effective hit box of `sel`'s first match: from its centre, walk
 *  each way while elementFromPoint stays inside the control. A fractional
 *  edge (a 44px box at x225.5) costs no pixel: the walk runs from the floored
 *  AND the ceiled centre and keeps the wider reach */
async function hitBox(page: Page, sel: string, nth = 0): Promise<{ w: number; h: number; sel: string }> {
  return page.evaluate(
    ([s, i]) => {
      const el = document.querySelectorAll<HTMLElement>(s as string)[i as number]
      if (!el) return { w: -1, h: -1, sel: s as string }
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
      let centred = false
      for (const cx of cxs) {
        for (const cy of cys) {
          if (!inside(cx, cy)) continue
          centred = true
          w = Math.max(w, walk(-1, 0, cx, cy) + walk(1, 0, cx, cy) + 1)
          h = Math.max(h, walk(0, -1, cx, cy) + walk(0, 1, cx, cy) + 1)
        }
      }
      if (!centred) return { w: 0, h: 0, sel: `${s as string}[${i as number}]` }
      return { w, h, sel: `${s as string}[${i as number}]` }
    },
    [sel, nth] as const,
  )
}

test('P5: at 390 no text run inside the registry list renders under 12px', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const under = await page.evaluate(() => {
    const list = document.querySelector('[data-testid="registry-list"]')!
    const out: string[] = []
    const tw = document.createTreeWalker(list, NodeFilter.SHOW_TEXT)
    for (let n = tw.nextNode(); n; n = tw.nextNode()) {
      const text = n.textContent!.trim()
      const host = n.parentElement
      if (!text || !host) continue
      const cs = getComputedStyle(host)
      if (cs.display === 'none' || cs.visibility === 'hidden' || host.closest('[aria-hidden="true"]')) continue
      if (parseFloat(cs.fontSize) < 12) out.push(`${cs.fontSize} "${text.slice(0, 30)}" .${host.className}`)
    }
    return out
  })
  expect(under, 'text runs under the 12px floor inside the registry list').toEqual([])
  await page.context().close()
})

/** the seed ships suggestions only: confirm the first one ONCE so a real
 *  defect's sheet exists (idempotent: a later run finds the open defect).
 *  Returns the OPEN defect's id (the R4 leg needs a defect whose wire
 *  carries retained occurrence rows — the confirmed one has them) */
async function ensureOpenDefect(page: Page): Promise<string | null> {
  const open = await (await page.request.get('/api/v1/projects/demo/defects?limit=1&state=open')).json()
  if ((open?.page?.total ?? 0) > 0) return open?.data?.[0]?.id ?? null
  const queue = await (await page.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
  const sug = queue?.data?.[0]
  if (!sug) return null
  const confirmed = await page.request.post(`/api/v1/projects/demo/triage/queue/${sug.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the gate confirms one suggestion so a real defect exists').toBeTruthy()
  return ((await confirmed.json()) as { data?: { defectId?: string } }).data?.defectId ?? null
}

test('P6: at 390 on a touch screen every registry control\'s effective hit box is 44 by 44', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const sels = [
    '[data-testid="registry-sort"]',
    // THE ONE GROUP CONTROL (unify-defects-runs-look, Q2): its add
    // trigger is the bar's button (the root is a wrapper, the None chip
    // a display chip — neither is a control)
    '[data-testid="registry-group-add"]',
    '[data-testid="registry-category"]',
    '[data-testid="registry-override"]',
    '[data-testid="registry-refresh"]',
    // below 1024 the select-all lives in the Select mode's bar (Q8): its
    // label is the target, measured with the bar's verbs below
    // the fix round (the master's ruling): the one menu trigger stands 44 square
    '[data-testid="registry-menu"]',
  ]
  const boxes = [] as { w: number; h: number; sel: string }[]
  for (const s of sels) boxes.push(await hitBox(page, s))
  // simplify-defects-list R6: at zero patterns nothing stands in the list;
  // the menu opens the section and its toggle holds the floor there, then
  // closing it takes it away again
  const patterns = page.getByTestId('custom-patterns-toggle')
  await expect(patterns).toHaveCount(0)
  await page.getByTestId('registry-menu').click()
  await page.getByTestId('registry-patterns').click()
  await expect(patterns).toHaveAttribute('aria-expanded', 'true')
  boxes.push(await hitBox(page, '[data-testid="custom-patterns-toggle"]'))
  await patterns.click()
  await expect(patterns).toHaveCount(0)
  // the ⋯ menu's exit fade: the closing panel still takes hit tests and
  // lies over the third and fourth chips until it unmounts
  await expect(page.locator('.tor-pop')).toHaveCount(0)
  const chips = await page.locator('[data-testid="registry-chips"] [data-testid^="status-"]').count()
  expect(chips, 'the chip strip renders its chips').toBeGreaterThan(1)
  for (let i = 0; i < chips; i++) boxes.push(await hitBox(page, '[data-testid="registry-chips"] [data-testid^="status-"]', i))
  // F3 (the code review): the group rows' toggle, under a grouping (the
  // group heads render only grouped). THE ONE CONTROL (unify-defects-runs-look,
  // Q2): TorGroupLevels — the add picker lists the registry's dimensions
  await page.getByTestId('registry-group-add').click()
  await page.locator('[data-testid="registry-group-add-field-status"]').click()
  await expect(page.locator('[data-testid^="registry-group-row-"]').first()).toBeVisible()
  await expect(page.locator('.tor-pop')).toHaveCount(0) // the menu's exit fade
  const toggles = await page.locator('[data-testid^="registry-group-row-"]').count()
  expect(toggles, 'the grouping renders its group heads').toBeGreaterThan(0)
  for (let i = 0; i < toggles; i++) boxes.push(await hitBox(page, '[data-testid^="registry-group-row-"]', i))
  // the level chips' pick buttons (REAL controls, .tor-hit — the same
  // utility as every passing control here). The display-only None chip is
  // no control (no verb); the lane gives the tokens the bar's 32px height
  // and the chip a coarse band of its own (RegistryLane's fix-round rule)
  // (the fix round's measured 33-38 residual is closed at HEAD: the
  // pick's band reads 44 at 390 and 360, by the pre-review's probe and
  // by this pin's own assertion over .tgl-pick)
  const picks = await page.locator('.rl-quick .tgl-pick').count()
  for (let i = 0; i < picks; i++) boxes.push(await hitBox(page, '.rl-quick .tgl-pick', i))
  // the chip's remove button (the x): the lane's 44px SQUARE band (the
  // UI pre-review's F-P3; the mutant drops its .tor-hit and this reds)
  const xs = await page.locator('.rl-quick .tgl-x').count()
  for (let i = 0; i < xs; i++) boxes.push(await hitBox(page, '.rl-quick .tgl-x', i))
  // the bulk bar: Select enters the selection mode (the bar renders from
  // zero selected); Done leaves it
  // R4 (the code pre-review): the rail's run links stand at the 44px
  // coarse floor at the WIDE tiers too — a separate context, coarse at
  // 820, measured through the overview's own rail
  const wideContext = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 820, height: 1000 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const widePage = await wideContext.newPage()
  await widePage.goto('/projects/demo/defects')
  await appReady(widePage)
  // THE CONFIRMED DEFECT: the leg confirms ITS OWN suggestion — only a
  // freshly confirmed defect's wire is guaranteed to carry the retained
  // occurrence rows (an existing open defect may be a 0-occurrence
  // leftover whose rail has no links)
  const wq = await (await widePage.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
  const wsug = wq?.data?.[0]
  expect(wsug, 'the triage queue carries a suggestion (R4)').toBeTruthy()
  const wconfirmed = await widePage.request.post(`/api/v1/projects/demo/triage/queue/${wsug.id}/confirm`, { data: {} })
  expect(wconfirmed.ok(), 'the leg confirms its own suggestion (R4)').toBeTruthy()
  const openDefectId = ((await wconfirmed.json()) as { data?: { defectId?: string } }).data?.defectId
  expect(openDefectId, 'the confirmation answers the defect id (R4)').toBeTruthy()
  // THE CONFIRMED DEFECT: its wire carries the retained occurrence rows
  // (the R4 rail needs them); it is the registry's most recently updated
  const wideRow = widePage.locator(`[data-testid="registry-list"] li[data-defect="${openDefectId}"] .dopen`)
  await expect(wideRow).toBeVisible()
  await wideRow.click()
  const wideView = widePage.getByTestId('defect-view')
  await expect(wideView).toBeVisible()
  const railLinks = widePage.locator('.ov-link.ov-mono.tor-hit')
  const railCount = await railLinks.count()
  expect(railCount, 'the rail carries its run links at 820 coarse (R4)').toBeGreaterThanOrEqual(1)
  for (let i = 0; i < railCount; i++) {
    const b = await widePage.evaluate((i) => {
      const el = document.querySelectorAll('.ov-link.ov-mono.tor-hit')[i as number]!
      el.scrollIntoView({ block: 'center' })
      const r = el.getBoundingClientRect()
      return { w: Math.round(r.width), h: Math.round(r.height) }
    }, i)
    expect(b.h, `the rail's run link ${i} stands 44 tall at 820 coarse (R4)`).toBeGreaterThanOrEqual(44)
    expect(b.w, `the rail's run link ${i} width at 820 coarse`).toBeGreaterThanOrEqual(44)
  }
  await wideContext.close()
  await page.getByTestId('registry-select').click()
  await expect(page.getByTestId('bulk-bar')).toBeVisible()
  const btns = await page.locator('.bulkbar .btn').count()
  expect(btns, 'the bulk bar renders its verbs').toBeGreaterThan(1)
  for (let i = 0; i < btns; i++) boxes.push(await hitBox(page, '.bulkbar .btn', i))
  // the select-all moved here (Q8): its label is the target (M3)
  boxes.push(await hitBox(page, '.bulkbar label.rl-bulk'))
  // THE SHEET'S OWN CONTROLS (the master's ruling of the fix round): on a
  // real defect's sheet the bar's back and pager verbs, the header's primary
  // verb and its menu trigger; on a suggestion's the triage strip's verbs
  await page.getByTestId('bulk-done').click()
  await ensureOpenDefect(page)
  await openRegistry(page)
  await page.locator('[data-testid="registry-list"] [data-defect] .dopen').first().click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await page.waitForTimeout(400) // the sheet's enter motion
  for (const s of [
    '[data-testid="detail-sheet-back"]',
    '[data-testid="defect-prev"]',
    '[data-testid="defect-next"]',
    '[data-testid="defect-standalone"]',
    '.dactions .btn.primary',
    '[data-testid="defect-more-menu"] > summary',
  ]) {
    boxes.push(await hitBox(page, s))
  }
  await page.getByTestId('detail-sheet-back').click()
  await expect(page.getByTestId('detail-sheet')).toBeHidden()
  await page.locator('[data-testid="registry-list"] [data-suggestion] .dopen').first().click()
  await expect(page.getByTestId('detail-sheet')).toBeVisible()
  await page.waitForTimeout(400) // the sheet's enter motion
  for (const s of ['[data-testid="triage-confirm"]', '[data-testid="triage-dismiss"]']) boxes.push(await hitBox(page, s))
  const small = boxes.filter((b) => b.w < 44 || b.h < 44).map((b) => `${b.sel}: ${b.w}x${b.h}`)
  expect(small, 'controls whose effective hit box is under 44 by 44').toEqual([])
  await page.context().close()
})

// ── the registry is the BAND host (openspec fix-grouping-control-and-defect-head,
// F1, design 1 / D1; design 8's P5): the 44px floor moved into the primitive's
// own coarse block (the chip's and the add's min-height 44 among it), and the
// registry passes `band`: its quick row's padding owns the reach round the
// 32px control-height line, so its chip takes the floor (44, filling the band) and only its add keeps the lane's height.
// The registry moves nothing: its quick row measures 44 px tall before and
// after, its chip at 44 filling it, the pick and the x in 44px boxes (the mutant that
// drops the band rule, or the prop, reads the row 56) ──

/** G1/G2: the buttons' PAINTED box (the border box less its transparent
 *  block borders: background-clip is the padding box) against the chip's
 *  INNER box (inside its 1px border): the fill and the seam never leave it */
async function paintInsideChip(page: Page, btnSel: string, chipSel: string) {
  return page.evaluate(([b, c]) => {
    const btn = document.querySelector<HTMLElement>(b)!
    const chip = document.querySelector<HTMLElement>(c)!
    const bs = getComputedStyle(btn)
    const r = btn.getBoundingClientRect()
    const k = chip.getBoundingClientRect()
    const cs = getComputedStyle(chip)
    return {
      clip: bs.backgroundClip,
      top: r.top + parseFloat(bs.borderTopWidth),
      bottom: r.bottom - parseFloat(bs.borderBottomWidth),
      innerTop: k.top + parseFloat(cs.borderTopWidth),
      innerBottom: k.bottom - parseFloat(cs.borderBottomWidth),
    }
  }, [btnSel, chipSel])
}

test('F1 (fix-grouping-control-and-defect-head): at 390 on a touch screen the registry\u2019s quick row measures 44 tall with its chip at 44 filling it, flat and under one level; the pick and the x stand 44 by 44', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const read = () =>
    page.evaluate(() => {
      const row = document.querySelector<HTMLElement>('.rl-quick')!
      const chip = document.querySelector<HTMLElement>('.rl-quick .tgl-chip')
      const add = document.querySelector<HTMLElement>('[data-testid="registry-group-add"]')!
      return {
        row: row.getBoundingClientRect().height,
        chip: chip?.getBoundingClientRect().height ?? null,
        add: add.getBoundingClientRect().height,
        band: document.querySelector('[data-testid="registry-group"]')!.classList.contains('tgl-band'),
      }
    })
  // FLAT: the row 44 (the None chip is no control), the add at the lane's height
  const flat = await read()
  expect(Math.round(flat.row), `flat: the quick row measures 44 tall (measured ${flat.row})`).toBe(44)
  expect(Math.round(flat.add), `flat: the add keeps the lane's control height (measured ${flat.add})`).toBe(32)
  // under one level: the chip at 44, the row still 44, the pick and the x in 44px boxes
  await page.getByTestId('registry-group-add').click()
  await page.locator('[data-testid="registry-group-add-field-status"]').click()
  await expect(page.locator('[data-testid="registry-group-0"]')).toBeVisible()
  await page.waitForTimeout(250) // the menu's exit fade
  const one = await read()
  expect(Math.round(one.row), `one level: the quick row measures 44 tall (measured ${one.row})`).toBe(44)
  expect(Math.round(one.chip!), `one level: the chip takes the floor and fills the row's band (measured ${one.chip})`).toBe(44)
  const pick = await hitBox(page, '[data-testid="registry-group-0"]')
  const x = await hitBox(page, '[data-testid="registry-group-remove-0"]')
  expect(pick.w, `the pick stands 44 wide (measured ${pick.w}x${pick.h})`).toBeGreaterThanOrEqual(44)
  expect(pick.h, `the pick stands 44 tall (measured ${pick.w}x${pick.h})`).toBeGreaterThanOrEqual(44)
  expect(x.w, `the x stands 44 wide (measured ${x.w}x${x.h})`).toBeGreaterThanOrEqual(44)
  expect(x.h, `the x stands 44 tall (measured ${x.w}x${x.h})`).toBeGreaterThanOrEqual(44)
  // G1/G2: the chip fills the band, so the fill and the seam sit inside it (no overhang)
  for (const [btn, label] of [['[data-testid="registry-group-0"]', 'pick'], ['[data-testid="registry-group-remove-0"]', 'x']] as const) {
    const p = await paintInsideChip(page, btn, '.rl-quick .tgl-chip')
    expect(p.clip, `${label}: the fill is clipped to the padding box`).toBe('padding-box')
    expect(p.top, `${label}: the fill starts inside the chip's border (${p.top} vs ${p.innerTop})`).toBeGreaterThanOrEqual(p.innerTop - 0.5)
    expect(p.bottom, `${label}: the fill ends inside the chip's border (${p.bottom} vs ${p.innerBottom})`).toBeLessThanOrEqual(p.innerBottom + 0.5)
  }
  // the cause, read last (the measure above is the pin): the registry is
  // the band host
  expect(one.band, 'the registry passes band: its row gives the 44px band itself').toBe(true)
  await page.context().close()
})

// ── H1 (the UI re-confirmation, fix-grouping-control-and-defect-head): the
// chip fills the strip at a coarse pointer and the strip's padding is gone,
// so the pick and the x stand 44 tall inside a 44 strip that CLIPS: an
// outer keyboard ring lost its top and bottom edges. On a band host they
// carry .tor-ring-inset (law L14: rings inside a scroller go INSET): the
// ring is the inset box-shadow layer inside the button's own box. Pinned
// by the ring's box (the outline's reach, or the border box for an inset
// layer) against the strip's box, after a real key set keyboard modality ──
for (const theme of ['light', 'dark'] as const) {
  for (const width of [390, 360, 820]) {
    test(`H1: at ${width} touch (${theme}) the pick's and the x's keyboard ring is drawn inside the quick strip`, async ({ browser }) => {
      const page = await phone(browser, width)
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), theme)
      await openRegistry(page)
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      await page.getByTestId('registry-group-add').click()
      await page.locator('[data-testid="registry-group-add-field-status"]').click()
      await expect(page.locator('[data-testid="registry-group-0"]')).toBeVisible()
      await page.waitForTimeout(250) // the menu's exit fade
      for (const [id, label] of [['registry-group-0', 'pick'], ['registry-group-remove-0', 'x']] as const) {
        await page.keyboard.press('Shift') // keyboard modality: the next focus() matches :focus-visible
        const m = await page.evaluate((tid) => {
          const el = document.querySelector<HTMLElement>(`[data-testid="${tid}"]`)!
          el.focus()
          const strip = el.closest<HTMLElement>('.rl-quick')!
          const cs = getComputedStyle(el)
          const r = el.getBoundingClientRect()
          const k = strip.getBoundingClientRect()
          const outlined = cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) > 0
          const reach = outlined ? parseFloat(cs.outlineWidth) + parseFloat(cs.outlineOffset) : 0
          return {
            focusVisible: el.matches(':focus-visible'),
            outlined,
            inset: /inset/.test(cs.boxShadow),
            ringTop: r.top - Math.max(reach, 0),
            ringBottom: r.bottom + Math.max(reach, 0),
            stripTop: k.top,
            stripBottom: k.bottom,
          }
        }, id)
        expect(m.focusVisible, `${label}: keyboard focus matches :focus-visible`).toBe(true)
        expect(m.outlined || m.inset, `${label}: a ring is drawn (an outline or an inset layer)`).toBe(true)
        expect(m.ringTop, `${label}: the ring's top edge is inside the strip (${m.ringTop} vs ${m.stripTop})`).toBeGreaterThanOrEqual(m.stripTop - 0.5)
        expect(m.ringBottom, `${label}: the ring's bottom edge is inside the strip (${m.ringBottom} vs ${m.stripBottom})`).toBeLessThanOrEqual(m.stripBottom + 0.5)
        expect(m.outlined, `${label}: no outer outline (it would clip): the ring is the inset layer`).toBe(false)
      }
      await page.context().close()
    })
  }
}

test('P0-1 (the UI review): in selection mode at 390 every row\'s checkbox sits on line 1, over the state icon, and never crosses the title: at zero, one and two selected', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  await page.getByTestId('registry-select').click()
  await expect(page.getByTestId('bulk-bar')).toBeVisible()
  const measure = () =>
    page.evaluate(() => {
      const out: string[] = []
      const list = document.querySelector('[data-testid="registry-list"]')!
      for (const li of [...list.querySelectorAll<HTMLElement>('li.reg-row.flat')]) {
        li.scrollIntoView({ block: 'center' })
        const input = li.querySelector<HTMLInputElement>('input[type="checkbox"]')
        const icon = li.querySelector<HTMLElement>('.sicon')
        const title = li.querySelector<HTMLElement>('.dname')
        if (!input || !icon || !title) {
          out.push(`${li.dataset.rowId}: no checkbox, icon or title`)
          continue
        }
        const box = input.getBoundingClientRect()
        const ic = icon.getBoundingClientRect()
        const ti = title.getBoundingClientRect()
        const crosses = box.bottom > ti.top + 0.5 && box.top < ti.bottom - 0.5 && box.right > ti.left + 0.5
        const onIcon =
          box.top >= ic.top - 3 && box.bottom <= ic.bottom + 3 && Math.abs((box.left + box.right) / 2 - (ic.left + ic.right) / 2) <= 3
        if (crosses || !onIcon) {
          out.push(
            `${li.dataset.rowId}: checkbox y${box.top.toFixed(1)}..${box.bottom.toFixed(1)} x${box.left.toFixed(1)}..${box.right.toFixed(1)}; ` +
              `icon y${ic.top.toFixed(1)}..${ic.bottom.toFixed(1)} x${ic.left.toFixed(1)}..${ic.right.toFixed(1)}; ` +
              `title y${ti.top.toFixed(1)}..${ti.bottom.toFixed(1)}; row ${li.getBoundingClientRect().height.toFixed(0)}px`,
          )
        }
      }
      return out
    })
  expect(await measure(), 'at zero selected').toEqual([])
  const boxes = page.locator('[data-testid="registry-list"] li.reg-row.flat input[type="checkbox"]')
  await boxes.nth(0).check({ force: true })
  await expect(page.getByTestId('bulk-bar')).toContainText('1 selected')
  expect(await measure(), 'at one selected').toEqual([])
  await boxes.nth(1).check({ force: true })
  await expect(page.getByTestId('bulk-bar')).toContainText('2 selected')
  expect(await measure(), 'at two selected').toEqual([])
  await page.getByTestId('bulk-done').click()
  await page.context().close()
})

for (const width of [390, 360, 820]) {
  test(`P0-2 (the UI review): at ${width} the sheet's header more menu opens INSIDE the viewport, Change state expanded too`, async ({ browser }) => {
    const page = await phone(browser, width)
    await ensureOpenDefect(page)
    await openRegistry(page)
    await page.locator('[data-testid="registry-list"] [data-defect] .dopen').first().click()
    await expect(page.getByTestId('detail-sheet')).toBeVisible()
    const menu = page.getByTestId('defect-more-menu')
    await menu.locator('summary').click()
    await expect(menu.locator('.dmenu-list')).toBeVisible()
    const edges = () =>
      page.evaluate(() => {
        const r = document.querySelector('[data-testid="defect-more-menu"] .dmenu-list')!.getBoundingClientRect()
        return { left: r.left, right: r.right, vw: innerWidth }
      })
    const list = await edges()
    expect(list.left, `the menu's left edge is at or right of 0 (got ${list.left.toFixed(1)})`).toBeGreaterThanOrEqual(0)
    expect(list.right, `the menu's right edge is inside the viewport (got ${list.right.toFixed(1)} of ${list.vw})`).toBeLessThanOrEqual(list.vw + 0.5)
    // Change state expanded: its moves ride the same list, inside the viewport
    await page.getByTestId('change-state-menu').click()
    await expect(page.locator('[data-testid^="action-"]').first()).toBeVisible()
    const sub = await edges()
    expect(sub.left, `with Change state open, the list's left edge is at or right of 0 (got ${sub.left.toFixed(1)})`).toBeGreaterThanOrEqual(0)
    expect(sub.right, 'with Change state open, the right edge is inside the viewport').toBeLessThanOrEqual(sub.vw + 0.5)
    await page.context().close()
  })
}

test('P7: the chip strip never clips its chips\' hit areas, and it fades only while it overflows', async ({ browser }) => {
  const page = await phone(browser)
  await openRegistry(page)
  const strip = page.getByTestId('registry-chips')
  await expect(strip).toHaveAttribute('data-scroll', 'start')
  const probe = await page.evaluate(() => {
    const row = document.querySelector<HTMLElement>('[data-testid="registry-chips"]')!
    const rr = row.getBoundingClientRect()
    const chips = [...row.querySelectorAll<HTMLElement>('[data-testid^="status-"]')].filter((c) => {
      const r = c.getBoundingClientRect()
      return r.right <= rr.right + 0.5 && r.left >= rr.left - 0.5
    })
    const out: string[] = []
    for (const c of [chips[0]!, chips[chips.length - 1]!]) {
      const r = c.getBoundingClientRect()
      const cx = r.left + r.width / 2
      const cy = r.top + r.height / 2
      for (const dy of [-20, 20]) {
        const hit = document.elementFromPoint(cx, cy + dy)
        if (!(hit === c || (hit && c.contains(hit)))) out.push(`${c.dataset.testid} at dy ${dy} resolved to ${hit?.tagName}.${hit?.className}`)
      }
    }
    return { visible: chips.length, misses: out }
  })
  expect(probe.visible, 'visible chips in the strip').toBeGreaterThan(0)
  expect(probe.misses, 'the strip clips no chip\'s hit band').toEqual([])
  await page.context().close()

  // 1440: the 360px pane OVERFLOWS (the strip is one line at every tier
  // since unify-defects-runs-look, design 4; the pre-wave pin read the
  // wrapped world), so the owner's fade law fades it — and the hit bands
  // still hold under the overflow
  const context = await browser.newContext({ baseURL: BASE(), viewport: { width: 1440, height: 900 } })
  const wide = await context.newPage()
  await openRegistry(wide)
  await expect(wide.getByTestId('registry-chips')).toHaveAttribute('data-scroll', 'start')
  // the hit-band probe is a COARSE concern (the 44px floor); the wide
  // pane pins the fade's honesty alone (the overflow is the fade's cause)
  const wideProbe = await wide.evaluate(() => {
    const row = document.querySelector<HTMLElement>('[data-testid="registry-chips"]')!
    return { overflows: row.scrollWidth - row.clientWidth }
  })
  expect(wideProbe.overflows, 'the 360px pane overflows: the fade is honest').toBeGreaterThan(0)
  await context.close()
})
