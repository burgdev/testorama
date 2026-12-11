/**
 * The mobile breakages the owner reported, 2026-11-21 (openspec
 * fix-mobile-defects-comments — the e2e leg of the gates): "Defects
 * dont work on mobile. Comments with reply dont work on mobile."
 *
 * Both pages reproduce at 390×844 (the screenshots' width) against
 * the seeded journey server:
 *
 *   DEFECTS  [RETIRED by unify-defects-runs-anatomy M8: the stacked
 *            column, the seam and the overview-under-nav clauses; the
 *            Overview is a verb that opens a sheet below 1024, and the
 *            same truths are read inside it] the stacked column OWNS the scroll (the landed flex-shrink
 *            squeezed the lane into an inner 198px pane — the hard
 *            seam that clipped the open-defect row in half where the
 *            Overview starts); no row crosses the overview's top edge;
 *            the chip row's fade paints the edge that holds more (the
 *            landed masks painted the wrong edge — no affordance,
 *            Dismissed cut mid-word); the overview's tail clears the
 *            bottom bar; the facts line's separators ride with their
 *            facts; the plot carries value labels (no hover on touch).
 *
 *   COMMENTS the reply nests BELOW its parent at full width (the
 *            landed .thread was a flex-ROW: the reply rendered as a
 *            side-by-side column clipped at the viewport edge); the
 *            collapse + reply controls present; the timestamp is one
 *            phrase; the composer's labels never break mid-word and
 *            the Ctrl+Enter hint only renders where a keyboard exists.
 *
 * A dedicated touch context with the zero-failed-fetches guard (the
 * listsMobile precedent — the fixture's `clean` guard is bound to the
 * fixture page). The comment thread is CREATED ONCE via the API and
 * reused (soft-delete cannot unmake it on the shared .journey state).
 */
import { test, expect } from './helpers'
import type { Page } from '@playwright/test'

const VW = 390

/** §4.3 (listsMobile): the document never grows a horizontal
 *  scrollbar, and nothing escapes the viewport outside a
 *  [data-scroll] scroll-fade container. An element whose layout box
 *  extends past the edge but is VISUALLY CLIPPED by an
 *  overflow:hidden ancestor inside the viewport (the registry row's
 *  ellipsized facts line) is not an escape — the gate asserts what
 *  renders, not pre-clip layout geometry */
async function assertScrollGate(page: Page, where: string) {
  const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(docSW, `${where}: documentElement.scrollWidth <= ${VW}`).toBeLessThanOrEqual(VW)
  const escapers = await page.evaluate((vw) => {
    const clippedInside = (el: Element) => {
      for (let a = el.parentElement; a; a = a.parentElement) {
        const cs = getComputedStyle(a)
        const clips = [cs.overflowX, cs.overflowY].some((v) => v === 'hidden' || v === 'clip')
        if (clips && a.getBoundingClientRect().right <= vw + 1) return true
      }
      return false
    }
    const out: string[] = []
    for (const el of document.querySelectorAll('*')) {
      const b = el.getBoundingClientRect()
      if (b.width > 0 && b.right > vw + 1 && !el.closest('[data-scroll]') && !clippedInside(el)) {
        out.push(`${el.tagName.toLowerCase()}.${String(el.className).split(' ')[0]}→${Math.round(b.right)}`)
        if (out.length >= 5) break
      }
    }
    return out
  }, VW)
  expect(escapers, `${where}: no element crosses the right edge outside [data-scroll]`).toEqual([])
}

const ROOT_MARK = 'journey mobile gate: the nesting root'
const REPLY_MARK = 'journey mobile gate: the nested reply'

test('the defects page at 390: the Overview is a verb that opens a sheet, never a stack; inside the sheet the tab affordance paints, the separators ride with their facts, the plot carries value labels and clears the scroll', async ({ browser }) => {
  // RETIRED BY NAME (openspec unify-defects-runs-anatomy, M8): this journey's
  // stacked-column, seam and overview-under-nav clauses pinned the right
  // pane stacked under the list in the page's scroll. The Overview is a verb
  // now: below 1024 no right pane renders, and the verb opens the Overview
  // in a sheet over the list. The same truths are read INSIDE that sheet.
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: VW, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const failures: string[] = []
  const page = await context.newPage()
  page.on('response', (r) => {
    if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) => failures.push(`NETWORK ${r.method()} ${r.url()}`))
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))

  // the plot needs a DEFECT WITH OCCURRENCES — the seed ships queue
  // suggestions AND one open defect with zero occurrences
  // (journey-new-defect), and the old open-total gate counted that
  // defect as covered, so the confirm skipped and the plot ran empty
  // (the ledger's 09:52 finding). The gate reads the open defects' OWN
  // occurrence counts — the list serves them, one call, no new fetch —
  // and confirms the first suggestion when NONE carries occurrences
  // (the master's ruling). The created defect stays legitimate seed
  // state; the gate stays idempotent.
  const open = await (await page.request.get('/api/v1/projects/demo/defects?limit=25&state=open')).json()
  const withOccurrences = ((open?.data ?? []) as Array<{ occurrences?: number }>).some((d) => (d.occurrences ?? 0) > 0)
  if (!withOccurrences) {
    const queue = await (await page.request.get('/api/v1/projects/demo/triage/queue?limit=1')).json()
    const sug = queue?.data?.[0]
    if (sug) {
      const confirmed = await page.request.post(`/api/v1/projects/demo/triage/queue/${sug.id}/confirm`, { data: {} })
      expect(confirmed.ok(), 'the gate confirms one suggestion so the plot has a defect').toBeTruthy()
    }
  }

  await page.goto('/projects/demo/defects')
  await page.waitForSelector('[data-testid="registry-chips"]')
  await page.waitForTimeout(900) // the feeds + the timeline settle

  // ── M8: THE OVERVIEW IS A VERB. No right pane and no Overview block in
  //    the page's scroll at 390; the lane rows render in the page flow (no
  //    inner pane: the old seam is gone with the stack)
  const posture = await page.evaluate(() => ({
    laneOverflowY: getComputedStyle(document.querySelector('.lane-scroll')!).overflowY,
    paneOverflow: getComputedStyle(document.querySelector('.def-body .lane')!).overflow,
    right: !!document.querySelector('.def-right'),
    stacked: !!document.querySelector('[data-testid="defect-detail-scroll"]'),
    verb: !!document.querySelector('[data-testid="registry-overview-btn"]'),
  }))
  expect(posture.right, 'no right pane below 1024').toBe(false)
  expect(posture.stacked, 'the Overview never stacks under the list').toBe(false)
  expect(posture.verb, 'the pane head carries the Overview verb').toBe(true)
  expect(posture.laneOverflowY, 'the lane rows render in the page flow (no inner pane)').toBe('visible')
  expect(posture.paneOverflow).toBe('visible')

  // ── THE TAB AFFORDANCE: the chip row overflows and the fade paints
  //    the RIGHT edge — the edge that holds the cut-off Dismissed
  const chips = await page.evaluate(() => {
    const el = document.querySelector('[data-testid="registry-chips"]') as HTMLElement
    return {
      state: el.getAttribute('data-scroll'),
      mask: getComputedStyle(el).maskImage || getComputedStyle(el).webkitMaskImage,
      overflowX: getComputedStyle(el).overflowX,
    }
  })
  expect(['start', 'middle'], `the status tabs overflow (state=${chips.state})`).toContain(chips.state)
  expect(chips.overflowX).toBe('auto')
  expect(chips.mask, "the fade points 'to left' so the RIGHT edge dissolves").toContain('to left')

  // ── THE OVERVIEW SHEET: the verb opens it over the list, the URL unchanged
  const url = page.url()
  await page.getByTestId('registry-overview-btn').tap()
  await page.waitForSelector('[data-testid="defects-overview-sheet"]')
  // fix-test-mechanics-batch-2 item 1c: wait for the sheet's enter motion and
  // overview bars to land and hold steady across two reads (no fixed sleep)
  let prevSheetKey = ''
  await expect
    .poll(
      async () => {
        const st = await page.evaluate(() => {
          const sheet = document.querySelector<HTMLElement>('[data-testid="defects-overview-sheet"]')
          if (!sheet) return null
          const r = sheet.getBoundingClientRect()
          const running = sheet.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length
          const bars = sheet.querySelectorAll('[data-testid="defect-bar-value"]').length
          return { x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height), running, bars }
        })
        if (!st || st.w <= 0 || st.h <= 0 || st.running > 0 || st.bars <= 0) {
          prevSheetKey = ''
          return false
        }
        const key = JSON.stringify(st)
        const held = key === prevSheetKey
        prevSheetKey = key
        return held
      },
      { message: 'the overview sheet finished entering and rendered its bars at rest', intervals: [25, 50, 100, 250] },
    )
    .toBe(true)

  // ── THE SEPARATOR: every dot rides inside its fact's wrapper — a
  //    wrapped line can never end on an orphan '·' (read in the sheet)
  const seps = await page.evaluate(
    () =>
      [...document.querySelectorAll('[data-testid="defects-overview-sheet"] .ov-facts .fsep')].every(
        (s) => s.parentElement!.classList.contains('factwrap') && !!s.parentElement!.querySelector('.fact'),
      ),
  )
  expect(seps, 'the overview facts separators ride with their facts').toBe(true)

  // ── THE PLOT LABELS: the seeded defect's occurrences read without
  //    a hover (values on the bars), inside the sheet
  const labels = await page.locator('[data-testid="defects-overview-sheet"] [data-testid="defect-bar-value"]').count()
  expect(labels, 'the occurrences plot carries value labels').toBeGreaterThan(0)

  // ── NO CLIPPED TAIL: the sheet's scroller rolled to its end, the
  //    Overview's tail is inside the scrollport (nothing hides under the
  //    sheet's own edge or the bottom nav). fix-test-mechanics-batch-2
  //    item 1a: the clear boxes are read inside the scroll-held poll, and
  //    a sheet with no scroller skips the wait.
  const scrollInit = await page.evaluate(() => {
    const overview = document.querySelector('[data-testid="defects-overview"]') as HTMLElement
    let scroller: HTMLElement | null = null
    for (let a = overview.parentElement; a; a = a.parentElement) {
      const cs = getComputedStyle(a)
      if (/auto|scroll/.test(cs.overflowY) && a.scrollHeight > a.clientHeight + 1) {
        scroller = a
        break
      }
    }
    if (!scroller) {
      const port = overview.parentElement!.getBoundingClientRect()
      const ov = overview.getBoundingClientRect()
      return { scrolled: false, beforeTop: 0, maxTop: 0, ovBottom: Math.round(ov.bottom), portBottom: Math.round(port.bottom) }
    }
    const beforeTop = Math.round(scroller.scrollTop)
    const maxTop = Math.round(scroller.scrollHeight - scroller.clientHeight)
    scroller.scrollTo({ top: 1e9 })
    return { scrolled: true, beforeTop, maxTop, ovBottom: 0, portBottom: 0 }
  })
  let clear = { scrolled: scrollInit.scrolled, ovBottom: scrollInit.ovBottom, portBottom: scrollInit.portBottom }
  if (scrollInit.scrolled) {
    let prevScrollKey = ''
    await expect
      .poll(
        async () => {
          const cur = await page.evaluate(() => {
            const overview = document.querySelector('[data-testid="defects-overview"]') as HTMLElement
            let scroller: HTMLElement | null = null
            for (let a = overview.parentElement; a; a = a.parentElement) {
              const cs = getComputedStyle(a)
              if (/auto|scroll/.test(cs.overflowY) && a.scrollHeight > a.clientHeight + 1) {
                scroller = a
                break
              }
            }
            const port = (scroller ?? overview.parentElement!)!.getBoundingClientRect()
            const ov = overview.getBoundingClientRect()
            return {
              top: scroller ? Math.round(scroller.scrollTop) : 0,
              maxTop: scroller ? Math.round(scroller.scrollHeight - scroller.clientHeight) : 0,
              ovBottom: Math.round(ov.bottom),
              portBottom: Math.round(port.bottom),
            }
          })
          clear = { scrolled: true, ovBottom: cur.ovBottom, portBottom: cur.portBottom }
          if (cur.top <= scrollInit.beforeTop && cur.top < cur.maxTop - 1) {
            prevScrollKey = ''
            return false
          }
          const key = JSON.stringify(cur)
          const held = key === prevScrollKey
          prevScrollKey = key
          return held
        },
        { message: 'the overview sheet scroller reached its end and held', intervals: [25, 50, 100, 250] },
      )
      .toBe(true)
  }
  expect(clear.ovBottom, 'the overview fully clears the sheet scrollport').toBeLessThanOrEqual(clear.portBottom + 1)
  expect(page.url(), 'the sheet is a view-state layer: the URL never moved').toBe(url)

  await assertScrollGate(page, 'defects overview sheet')
  expect(failures, 'defects overview sheet at 390: zero failed fetches').toEqual([])
  await context.close()
})

test('the case comments at 390: the reply nests full-width below its parent; the composer never breaks mid-label', async ({ browser }) => {
  const baseURL = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const context = await browser.newContext({
    baseURL,
    viewport: { width: VW, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  const failures: string[] = []
  const page = await context.newPage()
  page.on('response', (r) => {
    if (r.status() >= 400) failures.push(`${r.status()} ${r.request().method()} ${r.url()}`)
  })
  page.on('requestfailed', (r) => failures.push(`NETWORK ${r.method()} ${r.url()}`))
  page.on('pageerror', (e) => failures.push(`PAGEERROR ${String(e).slice(0, 200)}`))

  // the marker thread: created once, reused (a soft delete cannot
  // unmake comments on the shared .journey state — the dashboards
  // journeys' create-once pattern)
  const cases = await (await page.request.get('/api/v1/projects/demo/testcases?limit=5')).json()
  const caseId = cases.data[0].id as string
  const existing = await (
    await page.request.get(`/api/v1/projects/demo/testcases/${caseId}/comments`)
  ).json()
  const root = (existing.data ?? []).find((c: { body: string }) => c.body === ROOT_MARK)
  if (!root) {
    const made = await page.request.post(`/api/v1/projects/demo/testcases/${caseId}/comments`, {
      data: { body: ROOT_MARK },
    })
    expect(made.ok()).toBeTruthy()
    const created = (await made.json()).data as { id: string }
    const reply = await page.request.post(`/api/v1/projects/demo/testcases/${caseId}/comments`, {
      data: { body: REPLY_MARK, parentId: created.id },
    })
    expect(reply.ok()).toBeTruthy()
  }

  await page.goto(`/projects/demo/testcases/${caseId}?tab=comments`)
  await page.waitForSelector('[data-thread]')
  await page.locator('.thread').first().scrollIntoViewIfNeeded()
  await page.waitForTimeout(300)

  // ── THE THREAD LAW: the thread is a column; the reply starts BELOW
  //    its parent's bottom edge, indented one level, inside the
  //    viewport — never a side-by-side column clipped at the edge
  const thread = await page.evaluate(() => {
    const th = document.querySelector('.thread') as HTMLElement
    const rootCard = th.querySelector('.crow.root')!.getBoundingClientRect()
    const repliesEl = th.querySelector('.replies')!
    const reply = repliesEl.querySelector('.crow')!.getBoundingClientRect()
    return {
      dir: getComputedStyle(th).flexDirection,
      rootBottom: Math.round(rootCard.bottom),
      replyTop: Math.round(reply.top),
      replyLeft: Math.round(reply.left),
      rootLeft: Math.round(rootCard.left),
      replyRight: Math.round(reply.right),
      vw: innerWidth,
    }
  })
  expect(thread.dir, 'the thread stacks vertically (never side-by-side panes)').toBe('column')
  expect(thread.replyTop, 'the reply nests below its parent').toBeGreaterThanOrEqual(thread.rootBottom - 1)
  expect(thread.replyLeft, 'the reply is indented one level under the root').toBeGreaterThan(thread.rootLeft + 12)
  expect(thread.replyRight, 'the reply card is not clipped at the viewport edge').toBeLessThanOrEqual(thread.vw - 8)

  // the controls present at mobile width (the clipped column lost them)
  await expect(page.locator('[data-testid^="thread-collapse-"]').first()).toBeVisible()
  await expect(page.locator('[data-testid^="thread-reply-"]').first()).toBeVisible()

  // the timestamp is one phrase (never wrapped mid-word)
  const cwhen = await page.evaluate(() => getComputedStyle(document.querySelector('.cwhen')!).whiteSpace)
  expect(cwhen).toBe('nowrap')

  // ── THE COMPOSER: labels never break mid-word, and the hint is
  //    touch-honest (Ctrl+Enter only where a keyboard exists)
  const composer = await page.evaluate(() => {
    const oneLine = (sel: string) => {
      const el = document.querySelector(sel) as HTMLElement | null
      return el ? el.scrollHeight <= el.clientHeight + 1 : null
    }
    return {
      attach: oneLine('.tme-attach'),
      hint: oneLine('.tme-hint'),
      kbdShown: (() => {
        const el = document.querySelector('.tme-hint .kbd') as HTMLElement | null
        return el ? getComputedStyle(el).display !== 'none' : null
      })(),
      hoverCapable: matchMedia('(hover: hover) and (pointer: fine)').matches,
      inputFont: parseFloat(getComputedStyle(document.querySelector('.tme-input')!).fontSize),
    }
  })
  expect(composer.attach, '"attach (0/5)" keeps one line').toBe(true)
  expect(composer.hint, 'the hint keeps one line').toBe(true)
  expect(composer.kbdShown, 'the Ctrl+Enter half renders exactly where a keyboard exists').toBe(composer.hoverCapable)
  if (!composer.hoverCapable) {
    // the iOS zoom law: a focused input under 16px zooms the viewport
    expect(composer.inputFont).toBeGreaterThanOrEqual(16)
    // and the tool targets are thumb-sized under (hover:none)
    const tool = await page.evaluate(() => {
      const el = document.querySelector('.tme-tool') as HTMLElement
      return Math.min(el.offsetWidth, el.offsetHeight)
    })
    expect(tool).toBeGreaterThanOrEqual(44)
  }

  await assertScrollGate(page, 'comments')
  expect(failures, 'comments at 390: zero failed fetches').toEqual([])
  await context.close()
})
