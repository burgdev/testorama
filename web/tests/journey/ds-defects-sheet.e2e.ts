/**
 * THE DEFECT DETAIL IS THE SHEET BELOW 1024 (openspec add-ui-page-anatomy,
 * R-U1; task 2.B's oracle, "the sheet journey at 390 and 820"): at the
 * compact (390) AND the narrow (820) tier a FRESH selection from the
 * registry opens the detail as the TorSheet OVER the list; the one-column
 * stack of the detail never renders (the overview pane stays the page
 * column's second block, with no detail inside); closing the sheet returns
 * to the list where it was; no scroll-into-view of a stacked pane fires.
 *
 * THE JOURNEY'S OWN DEFECT (the ds-nav-zen discipline: never mutate the
 * shared seed): the seeded journey server holds SUGGESTIONS only (the
 * detector plugin's candidates; "Open 0"), so the subject is created
 * through the public API in state new, which puts a real `li[data-defect]`
 * row at the head of the registry, and closed as invalid at the end (out
 * of the open lists: the shared server keeps no visible trace).
 * The URL law is the product's: opening PUSHES /defects/:id, the sheet's
 * Back pops it.
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady } from './helpers'

/** the journey's own defect, in state new; its wire id */
async function createDefect(page: Page, title: string): Promise<string> {
  const res = await page.request.post('/api/v1/projects/demo/defects', {
    data: { title, category: 'test', note: 'journey-created; closed as invalid at the end' },
  })
  expect(res.ok(), 'the journey creates its own defect').toBe(true)
  const id = ((await res.json()) as { data?: { id?: string } }).data?.id
  expect(id, 'the created defect carries its id').toBeTruthy()
  return id!
}

async function closeAsInvalid(page: Page, id: string): Promise<void> {
  const res = await page.request.post(`/api/v1/projects/demo/defects/${id}/transition`, { data: { to: 'invalid' } })
  expect(res.ok(), 'the journey closes its own defect as invalid').toBe(true)
}

/** the registry with the journey's defect as its open verb (the stretched
 *  button over the row) */
async function openRegistry(page: Page, defectId: string) {
  await page.goto('/projects/demo/defects')
  await appReady(page)
  await expect(page.getByTestId('defect-list')).toBeVisible()
  const row = page.locator(`[data-testid="registry-list"] li[data-defect="${defectId}"] .dopen`)
  await expect(row).toBeVisible()
  return row
}

/** the facts line's rendered lines, by Range: each line's first
 * character (the break law's probe: no line STARTS on a separator) and
 * whether the dots strip shares a line with the pill */
async function factsLines(page: import('@playwright/test').Page) {
  return page.evaluate(() => {
    const line = document.querySelector<HTMLElement>('.dhead-info[data-testid="tor-meta"]')
    if (!line) return null
    const walker = document.createTreeWalker(line, NodeFilter.SHOW_TEXT)
    const range = document.createRange()
    const lines: { first: string; y: number }[] = []
    let node: Node | null
    while ((node = walker.nextNode())) {
      const t = node.textContent ?? ''
      for (let i = 0; i < t.length; i++) {
        range.setStart(node, i)
        range.setEnd(node, Math.min(i + 1, t.length))
        const rect = range.getBoundingClientRect()
        if (rect.width === 0 && rect.height === 0) continue
        const key = Math.round(rect.top)
        if (!lines.length || Math.abs(key - lines[lines.length - 1]!.y) > 4) {
          lines.push({ first: t[i]!, y: key })
        }
      }
    }
    const dots = line.querySelector('.info-history')
    const pill = line.querySelector('.statepill')
    const dotsRect = dots?.getBoundingClientRect()
    const pillRect = pill?.getBoundingClientRect()
    // THE LAW (design 7, the pre-review's R1): the strip's box sits on the
    // pill's LINE — its CENTRE on the pill's centre's line (a 14px strip
    // beside a 22px pill centres 4px apart; a block-level strip lands on
    // its own line, tens of px away)
    const centreDelta = dotsRect && pillRect
      ? Math.abs((dotsRect.top + dotsRect.height / 2) - (pillRect.top + pillRect.height / 2))
      : -1
    return {
      firsts: lines.map((l) => l.first),
      centreDelta,
      pillPresent: !!pillRect && pillRect.width > 0,
      factCount: line.querySelectorAll('.tor-meta-fact').length,
      dotsW: dotsRect?.width ?? 0,
      dotsH: dotsRect?.height ?? 0,
    }
  })
}

test('P16 (the pre-review\'s F1, live): on a defect WITH a timeline no rendered line starts on a separator and the dots sit inline with the first fact, at every tier; under 520 the dots are gone', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  // the fixture: confirm the queue's first suggestion — the wire gives
  // the created defect an OCCURRENCE, so its timeline (the dots) renders
  // (the seed ships suggestions only; the confirmed defect is the one
  // defect the fresh seed can guarantee to carry a timeline)
  const context0 = await browser.newContext({ baseURL, viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce' })
  const page0 = await context0.newPage()
  await page0.goto('/projects/demo/defects')
  await appReady(page0)
  const q = await (await page0.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
  const sug = q?.data?.[0]
  expect(sug, 'the triage queue carries a suggestion').toBeTruthy()
  const confirmed = await page0.request.post(`/api/v1/projects/demo/triage/queue/${sug.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the gate confirms one suggestion').toBeTruthy()
  const defectId = ((await confirmed.json()) as { data?: { defectId?: string } }).data?.defectId
  expect(defectId, 'the confirmation answers the defect id').toBeTruthy()
  await context0.close()

  for (const [vn, vp, touch] of [['1440', { width: 1440, height: 900 }, false], ['820', { width: 820, height: 1000 }, false], ['390', { width: 390, height: 844 }, true]] as const) {
    const context = await browser.newContext({ baseURL, viewport: { width: vp.width, height: vp.height }, hasTouch: touch, isMobile: touch, reducedMotion: 'reduce' })
    const page = await context.newPage()
    // the list's OWN click flow (the short deep-link path renders the
    // sheet, whose container is under 520 and lawfully hides the dots —
    // the leg would read its own hide, not the product)
    await page.goto('/projects/demo/defects')
    await appReady(page)
    await page.locator(`[data-testid="registry-list"] li[data-defect="${defectId}"] .dopen`).click()
    // WAIT FOR THE SUBJECT (the pre-review's R1: the leg read 114-783ms
    // before its subject rendered): the facts line always; the DOTS
    // strip only at 641-up (at 390 the container is under 520 and the
    // dots are LAWFULLY hidden — an item-visible wait there times out)
    await page.waitForSelector('.dhead-info[data-testid="tor-meta"]', { timeout: 20000 })
    if (vp.width >= 641) {
      await page.waitForSelector('.dhead-info .info-history .info-history-item', { timeout: 20000 })
    }
    await page.waitForTimeout(400)
    const facts = await factsLines(page)
    expect(facts, 'the facts line renders').toBeTruthy()
    for (const first of facts!.firsts) {
      expect(first, `${vn}: no rendered line starts on a separator (F1a/F-P2)`).not.toBe('·')
    }
    if (vp.width >= 641) {
      // non-vacuous: the strip RENDERED, inline-sized, its centre on the
      // pill's line (a block-level strip lands on its own line, tens of
      // px away — the mutant's signature)
      expect(facts!.dotsW, `${vn}: the dots strip rendered`).toBeGreaterThan(0)
      expect(facts!.dotsH, `${vn}: the strip is inline-sized, never a full-width block`).toBeLessThan(40)
      expect(facts!.centreDelta, `${vn}: the strip's centre on the pill's line (F1a)`).toBeLessThanOrEqual(8)
    } else {
      // non-vacuous: the line rendered with its facts and the DOTS
      // specifically absent (the hide rule reached, not an empty line)
      expect(facts!.pillPresent, 'the pill renders at 390').toBe(true)
      expect(facts!.factCount, 'the facts render at 390').toBeGreaterThanOrEqual(2)
      expect(facts!.dotsW, 'under 520 the dots are gone (F1c: the hide rule reaches)').toBe(0)
    }
    await context.close()
  }
})

test('P10/P14/P16: at 390 the detail header\'s floors, the id chip\'s tier and the facts line\'s air (unify-defects-runs-look 4.2)', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({ baseURL, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, reducedMotion: 'reduce' })
  const page = await context.newPage()
  await page.goto('/projects/demo/defects')
  await appReady(page)
  // a DEFECT row (the timeline strip and the rail's run links need the wire)
  const row = page.locator('[data-testid="registry-list"] li[data-defect] .dopen').first()
  await expect(row).toBeVisible()
  await row.click()
  const view = page.getByTestId('defect-view')
  await expect(view).toBeVisible()

  // the effective hit box: from the centre, the walk along each way
  const boxes = await page.evaluate(() => {
    const measure = (el: Element): { w: number; h: number } => {
      const r = el.getBoundingClientRect()
      const cx = r.left + r.width / 2
      const cy = r.top + r.height / 2
      const inside = (x: number, y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && (hit === el || el.contains(hit))
      }
      if (!inside(cx, cy)) return { w: 0, h: 0 }
      const walk = (dx: number, dy: number) => {
        let n = 0
        while (n < 90 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1 }
    }
    const out: Record<string, { w: number; h: number }> = {}
    for (const sel of ['[data-testid="defect-rename"]', '[data-testid="facts-open-testruns"]', '[data-testid="facts-open-testcases"]']) {
      const el = document.querySelector(sel)
      out[sel] = el ? measure(el) : { w: -1, h: -1 }
    }
    return out
  })
  for (const [sel, box] of Object.entries(boxes)) {
    // the shared law's own clause (base.css): the band reaches into the
    // row's gaps above and below, NEVER SIDEWAYS into a neighbour — the
    // facts line's links are adjacent inline targets, so their floor is
    // the 44px HEIGHT (the width floor belongs to the square trigger
    // alone). P10's "both ways" reads through that clause
    expect(box.h, `${sel} height (P10, the 44px coarse floor)`).toBeGreaterThanOrEqual(44)
  }
  expect(boxes['[data-testid="defect-rename"]']!.w, 'the square trigger\'s width (P10)').toBeGreaterThanOrEqual(44)

  // "Show changes" renders after an update: the journey PATCHes the title
  const defectId = page.url().match(/\/defects\/([^/?]+)/)?.[1]
  expect(defectId, 'the detail URL carries the defect id').toBeTruthy()
  const patch = await page.request.patch(`/api/v1/projects/demo/defects/${defectId}`, { data: { title: 'P10 journey: the updated title' } })
  expect(patch.ok(), 'the journey updates the defect').toBeTruthy()
  const updated = page.getByTestId('defect-updated-line')
  await expect(updated).toBeVisible()
  const showBox = await page.evaluate(() => {
    const el = document.querySelector('.dv-updated-link')!
    const r = el.getBoundingClientRect()
    const cx = r.left + r.width / 2
    const cy = r.top + r.height / 2
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    if (!inside(cx, cy)) return { w: 0, h: 0 }
    const walk = (dx: number, dy: number) => {
      let n = 0
      while (n < 90 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1 }
  })
  expect(showBox.h, 'Show changes height (P10)').toBeGreaterThanOrEqual(44)

  // the overview's run links (the rail and the Last found paragraph):
  // they exist only for a defect with RETAINED rows, so the journey walks
  // the registry's defect rows until one carries them (the sheet's Back
  // keeps the list mounted under the overlay)
  // the overview's run links exist only for a defect with RETAINED
  // occurrence rows, so the journey confirms the queue's first
  // suggestion (the floors journey's own pattern: a real defect from the
  // wire, its creation row carried on the occurrence list) and
  // deep-links its sheet (the detail URL is the product's own law)
  const queue = await (await page.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
  const sug = queue?.data?.[0]
  expect(sug, 'the triage queue carries a suggestion').toBeTruthy()
  const confirmed = await page.request.post(`/api/v1/projects/demo/triage/queue/${sug.id}/confirm`, { data: {} })
  expect(confirmed.ok(), 'the gate confirms one suggestion so a real defect exists').toBeTruthy()
  const confirmedDefectId = ((await confirmed.json()) as { data?: { defectId?: string } }).data?.defectId
  expect(confirmedDefectId, 'the confirmation answers the new defect\'s id').toBeTruthy()
  await page.goto(`/projects/demo/defects/${confirmedDefectId}`)
  await expect(view).toBeVisible()
  // the feed's fetch races the deep link: wait the links in
  await expect(page.locator('.ov-link.ov-mono.tor-hit').first()).toBeVisible({ timeout: 15000 })
  const runCount = await page.locator('.ov-link.ov-mono.tor-hit').count()
  expect(runCount, 'the overview carries its run links').toBeGreaterThanOrEqual(1)
  for (let i = 0; i < runCount; i++) {
    const b = await page.evaluate((i) => {
      const el = document.querySelectorAll('.ov-link.ov-mono.tor-hit')[i as number]!
      // the rail's links sit below the fold at 390: bring each into the
      // viewport before the walk (elementFromPoint needs a painted point)
      el.scrollIntoView({ block: 'center' })
      const r = el.getBoundingClientRect()
      const cx = r.left + r.width / 2
      const cy = r.top + r.height / 2
      const inside = (x: number, y: number) => {
        const hit = document.elementFromPoint(x, y)
        return !!hit && (hit === el || el.contains(hit))
      }
      if (!inside(cx, cy)) return { w: 0, h: 0 }
      const walk = (dx: number, dy: number) => {
        let n = 0
        while (n < 90 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
        return n
      }
      return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1 }
    }, i)
    expect(b.h, `run link ${i} height (P10)`).toBeGreaterThanOrEqual(44)
  }

  // P14: at 390 the id chip LEADS the facts line, below the title, and the
  // title takes its whole row (>= 300px)
  const p14 = await page.evaluate(() => {
    const title = document.querySelector<HTMLElement>('[data-testid="defect-title"]')!
    const chip = document.querySelector<HTMLElement>('.dhead-info .facts-id')
    const titleChip = document.querySelector('.dtitle-row .dtitle-id')
    return {
      chipTop: chip?.getBoundingClientRect().top ?? -1,
      titleBottom: title.getBoundingClientRect().bottom,
      titleW: title.getBoundingClientRect().width,
      chipVisible: !!chip && chip.getBoundingClientRect().width > 0,
      titleChipGone: !titleChip || getComputedStyle(titleChip).display === 'none',
    }
  })
  expect(p14.chipVisible, 'the facts line leads with the id chip at the compact tier (P14)').toBe(true)
  expect(p14.titleChipGone, 'the title row carries no chip at the compact tier').toBe(true)
  expect(p14.chipTop, 'the id chip sits below the title (P14)').toBeGreaterThanOrEqual(p14.titleBottom)
  expect(p14.titleW, 'the title takes its whole row (P14: >= 300px)').toBeGreaterThanOrEqual(300)

  // P16: the facts line's measured wrapped-line air, and no hand separator
  const p16 = await page.evaluate(() => {
    const info = document.querySelector<HTMLElement>('.dhead-info[data-testid="tor-meta"]')!
    const cs = getComputedStyle(info)
    return { text: info.textContent ?? '', pitch: parseFloat(cs.lineHeight), font: parseFloat(cs.fontSize) }
  })
  expect(p16.pitch - p16.font, 'the wrapped lines em-box air (P16, measured)').toBeGreaterThanOrEqual(4)
  expect(p16.text, 'no hand separator survives the join (P16)').not.toContain('|')
  await context.close()
})

for (const width of [390, 820]) {
  test(`the defect detail is the sheet at ${width}: a fresh selection opens it over the list, the detail never stacks, Back returns to the list`, async ({ browser }) => {
    const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
    const context = await browser.newContext({ baseURL, viewport: { width, height: 900 } })
    const page = await context.newPage()
    const failures: string[] = []
    page.on('pageerror', (e) => failures.push(String(e)))
    // the retired m10 verb: if the page calls scrollIntoView, the journey
    // hears of it (the counter is the product's own silence made readable)
    await page.addInitScript(() => {
      const w = window as unknown as { __siv: number }
      w.__siv = 0
      Element.prototype.scrollIntoView = function () {
        w.__siv++
      }
    })

    const defectId = await createDefect(page, `ds-defects-sheet sheet probe (${width})`)
    const row = await openRegistry(page, defectId)
    // the list's URL, to prove the return
    const listUrl = page.url()
    await row.click()
    // the sheet is the detail: a named dialog over the list
    const sheet = page.getByTestId('detail-sheet')
    await expect(sheet).toBeVisible()
    await expect(page).toHaveURL(new RegExp(`/defects/${defectId}`))
    // the stacked pane never carries the detail
    await expect(page.locator('[data-testid="defect-right"] [data-testid="defect-view"]')).toHaveCount(0)
    // no scroll-into-view of a stacked detail fired
    const siv = await page.evaluate(() => (window as unknown as { __siv?: number }).__siv ?? 0)
    expect(siv, 'no scroll-into-view of a stacked detail').toBe(0)
    // the registry list is still under the overlay (never unmounted)
    await expect(page.getByTestId('registry-list')).toHaveCount(1)

    // Back closes the sheet through the URL law and returns to the list
    await page.goBack()
    await expect(sheet).toBeHidden()
    expect(page.url(), 'Back lands on the registry').toBe(listUrl)
    await expect(page.locator(`[data-testid="registry-list"] li[data-defect="${defectId}"]`)).toBeVisible()

    // leave no trace on the shared server
    await closeAsInvalid(page, defectId)
    expect(failures, 'zero page errors').toEqual([])
    await context.close()
  })
}
