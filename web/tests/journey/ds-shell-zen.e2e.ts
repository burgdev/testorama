/**
 * ds-shell-zen (add-design-system S6b, task 6b): the dashboards shell
 * zone's own zen journey — the real-surface proofs that live in THIS
 * zone (§7.6: "the data-tor-mount counters on the real roots stay
 * with the zone lanes that own them, where the alias URLs and the
 * real writers live"):
 *
 *  1. THE ALIAS, WITH TV: a board `?nav=0&tv=1` URL (the wall-screen
 *     bookmark spelling) opens the FULL shell in zen, read in place —
 *     never rewritten, no embed swap, no remount — and the TV scale
 *     rides it (tv is the surface's own state).
 *  2. NO REMOUNT: the board root carries `data-tor-mount` (the S-N
 *     counter pattern, planted by DashboardBoardView) — every zen
 *     toggle (the exit pill, `f`, Esc, a pushed `?zen=1`) and every
 *     surface writer (the refresh cadence, the focus rung) must keep
 *     the counter and the node identity marks.
 *  3. FLAGS SURVIVE THE SURFACE'S OWN WRITERS (§7.4's contract): tv
 *     stays on across the refresh-cadence write (outside zen — under
 *     zen=1&tv=1 the strip is dropped, improve-dashboards-2 R1.2, so
 *     the cadence writer runs from the exited state) and zen stays on
 *     across the focus-in-place push — every writer starts from the
 *     live query.
 *  4. THE EXIT: the pill drops the alias's chrome-off part (nav=0)
 *     and KEEPS tv (§7.6's exit rule); a tab step is a real
 *     navigation — the tab's own href is its writer, zen does not
 *     ride it (the writer's choice, §7.4), and re-entering through
 *     the FULLSCREEN control spells `?zen=1` (S6b's writer rewrite).
 */
import { test, expect, appReady } from './helpers'

type Page = import('@playwright/test').Page

/** identity marks on the board root + <main> — a remount builds fresh
 *  nodes without them */
async function mark(page: Page, rootSel: string) {
  await page.evaluate(
    ([sel]) => {
      const root = document.querySelector(sel as string)
      const main = document.querySelector('main#main')
      if (root) (root as unknown as Record<string, string>).__torMark = 'root'
      if (main) (main as unknown as Record<string, string>).__torMark = 'main'
    },
    [rootSel],
  )
  return async () => {
    const marks = await page.evaluate(
      ([sel]) => {
        const root = document.querySelector(sel as string) as unknown as Record<string, string> | null
        const main = document.querySelector('main#main') as unknown as Record<string, string> | null
        return { root: root?.__torMark ?? null, main: main?.__torMark ?? null }
      },
      [rootSel],
    )
    expect(marks.root, 'the board root kept its identity mark (no remount)').toBe('root')
    expect(marks.main, '<main> kept its identity mark (no remount)').toBe('main')
  }
}

test('a real board at ?nav=0&tv=1: the alias in the full shell, the TV scale riding it, no remount through every toggle', async ({ page, clean }) => {
  // this test's own board from the first template (the journey seed
  // ships none), deleted in the finally — the shared-server discipline
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  expect(tplRes.ok()).toBe(true)
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const createRes = await page.request.post('/api/v1/projects/demo/dashboards', {
    data: { name: 'ds-shell-zen board', doc: tpl!.doc },
  })
  expect(createRes.ok()).toBe(true)
  const board = ((await createRes.json()) as { data?: { id?: string } }).data
  const boardId = board?.id
  expect(boardId).toBeTruthy()

  try {
    // THE WALL-SCREEN SPELLING: the alias + the TV scale
    await page.goto(`/projects/demo/dashboards/${boardId}?nav=0&tv=1`)
    await appReady(page)

    // the alias landed in the FULL shell in zen — read in place, never
    // rewritten (§7.4: what the address bar shows stays the alias)
    await expect(page.locator('.shell')).toHaveClass(/is-zen/)
    await expect(page.locator('.shell [data-testid="tor-zen-exit"]')).toBeVisible()
    await expect(page).toHaveURL(/nav=0/)
    await expect(page).toHaveURL(/tv=1/)

    // the board root: the S-N counter pattern + the TV scale token
    const root = page.getByTestId('board-surface')
    await expect(root).toBeVisible()
    const mount = await root.getAttribute('data-tor-mount')
    expect(mount, 'the board root carries the mount counter').toBeTruthy()
    await expect(root).toHaveClass(/tv/)
    const assertMarks = await mark(page, '[data-testid="board-surface"]')

    // TV DROPS THE STRIP (improve-dashboards-2 R1.2, Q6 RULED "yes"):
    // no DashboardTabs on a wall — the bar names the board (R1.5) and
    // carries no Exit (R1.3; the pill is the one exit)
    await expect(page.getByTestId('dashboard-tabs')).toHaveCount(0)
    await expect(page.getByTestId('board-bare-header')).toBeVisible()
    await expect(page.getByTestId('board-bare-header')).toContainText('ds-shell-zen board')
    await expect(page.getByTestId('board-bare-exit')).toHaveCount(0)

    // THE EXIT: the pill drops only the chrome-off part — tv stays
    // (§7.6's exit rule: tv/full are the surface's own facts)
    await page.locator('.shell [data-testid="tor-zen-exit"]').click()
    await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
    await expect(page).not.toHaveURL(/nav=0/)
    await expect(page).toHaveURL(/tv=1/)
    await assertMarks()

    // FLAGS SURVIVE THE SURFACE'S OWN WRITERS: out of zen the strip is
    // back (R1.2 drops it under zen=1&tv=1 alone), and the refresh
    // cadence (?refresh=) replaces the query starting from the live
    // one — tv survives the write (zen re-enters below through 'f')
    await page.getByTestId('board-refresh').click()
    await page.locator('.n-dropdown-option', { hasText: /30 seconds/ }).first().locator('.n-dropdown-option-body').click()
    await expect(page).toHaveURL(/refresh=/)
    await expect(page).toHaveURL(/tv=1/)
    await assertMarks()

    // f re-enters through the ?zen=1 spelling (a pushed URL), tv rides
    // along (zen never carries width IN, but tv is already its own flag)
    await page.keyboard.press('f')
    await expect(page.locator('.shell')).toHaveClass(/is-zen/)
    await expect(page).toHaveURL(/zen=1/)
    await expect(page).toHaveURL(/tv=1/)

    // Esc exits; the marks: the surface NEVER remounted through any of it
    await page.keyboard.press('Escape')
    await expect(page.locator('.shell')).not.toHaveClass(/is-zen/)
    await assertMarks()
    expect(await root.getAttribute('data-tor-mount')).toBe(mount)

    clean('board alias tv zen')
  } finally {
    // leave no trace on the shared journey server — in the finally: a red
    // mid-walk must not leak the board into the next run's world (the final
    // code review's F6: the leaked board redded the next run's landing)
    await page.request.delete(`/api/v1/projects/demo/dashboards/${boardId}`)
  }
})

test('the fullscreen control is the S6b writer: ?zen=1 through the flag builder, the focus rung keeps the flags', async ({ page, clean }) => {
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const createRes = await page.request.post('/api/v1/projects/demo/dashboards', {
    data: { name: 'ds-shell-zen writer board', doc: tpl!.doc },
  })
  const boardId = (((await createRes.json()) as { data?: { id?: string } }).data)?.id
  expect(boardId).toBeTruthy()

  try {
    await page.goto(`/projects/demo/dashboards/${boardId}`)
    await appReady(page)

    // THE WRITER REWRITE (S6b): the ⛶ control spells zen, never nav=0
    // (L20's one chrome-off spelling; the alias stays readable forever)
    await page.getByTestId('board-fullscreen').click()
    await expect(page.locator('.shell')).toHaveClass(/is-zen/)
    await expect(page).toHaveURL(/zen=1/)
    await expect(page).not.toHaveURL(/nav=/)

    // the focus rung pushes ?focus= on top of zen — the flags survive
    // the push (§7.4: every writer starts from the live query)
    const widget = page.locator('[data-testid^="widget-menu-"]').first()
    await widget.click()
    // the menu option body is Naive's own click target
    await page.locator('.n-dropdown-option', { hasText: 'View larger' }).first().locator('.n-dropdown-option-body').click()
    await expect(page).toHaveURL(/focus=/)
    await expect(page).toHaveURL(/zen=1/)

    // Esc walks the ladder: focus first (the narrower escape), zen stays
    await page.keyboard.press('Escape')
    await expect(page).not.toHaveURL(/focus=/)
    await expect(page).toHaveURL(/zen=1/)
    await expect(page.locator('.shell')).toHaveClass(/is-zen/)

    clean('board writer zen')
  } finally {
    // the deletion rides the finally here too (the final code review's F6)
    await page.request.delete(`/api/v1/projects/demo/dashboards/${boardId}`)
  }
})

test('pin 11, the journey half (the code review\u0027s F1/F5): in zen no tab or trigger sits under the pill — the pill\u0027s area resolves to the pill alone and the More trigger is centre-clickable at 1024, 1150 and 1280, no tab at 700 and 900, no reserve at 390', async ({ page, clean }) => {
  // SEVEN boards with row-long names: some hide at the wide tier (the
  // More trigger renders in zen), every tab scrolls at narrow. The
  // lane\u0027s one-board zen fixture could never see this defect — the
  // pill covered nothing because nothing reached its corner.
  const tplRes = await page.request.get('/api/v1/projects/demo/dashboards/templates')
  expect(tplRes.ok()).toBe(true)
  const tpl = ((await tplRes.json()) as { data?: Array<{ name?: string; doc?: unknown }> }).data?.[0]
  expect(tpl?.doc).toBeTruthy()
  const names = [
    'Acceptance Flow Board One', 'Acceptance Flow Board Two', 'Acceptance Flow Board Three',
    'Acceptance Flow Board Four', 'Acceptance Flow Board Five', 'Acceptance Flow Board Six',
    'Acceptance Flow Board Seven',
  ]
  const ids: string[] = []
  for (const name of names) {
    const res = await page.request.post('/api/v1/projects/demo/dashboards', { data: { name, doc: tpl!.doc } })
    const created = ((await res.json()) as { data?: { id?: string } }).data
    expect(created?.id, name).toBeTruthy()
    ids.push(created!.id!)
  }

  const probe = (width: number) => page.evaluate((w): Promise<{ hasPill: boolean; pillHit: boolean; maxRight: number; pillLeft: number; triggerHit: boolean | null }> => {
    const pill = document.querySelector<HTMLElement>('.tor-zen-pill')
    if (!pill) return Promise.resolve({ hasPill: false, pillHit: false, maxRight: 0, pillLeft: 0, triggerHit: null })
    // narrow: scroll the strip to its end — the defect lived there
    // (the last scrolled tab slid under the pill). INSTANT: the
    // scroller's scroll-behavior: smooth would animate the assignment
    // and the rAF read would still see the pre-scroll rects.
    const scroller = document.querySelector<HTMLElement>('.dtabs .dtabs-list') ?? document.querySelector<HTMLElement>('.dchips')
    if (scroller) scroller.scrollTo({ left: scroller.scrollWidth, behavior: 'instant' })
    return new Promise<{ hasPill: boolean; pillHit: boolean; maxRight: number; pillLeft: number; triggerHit: boolean | null }>((resolve) => {
      requestAnimationFrame(() => {
        const box = pill.getBoundingClientRect()
        const hit = (x: number, y: number, root: Element): boolean => {
          const el = document.elementFromPoint(x, y)
          return !!el && root.contains(el)
        }
        // the pill\u0027s area, swept across its width: the pill (or its
        // own content) alone intercepts — never a tab, never a trigger
        const pillHit = [0.12, 0.5, 0.88].every((f) => hit(box.left + box.width * f, box.top + box.height / 2, pill))
        const controls = [
          ...document.querySelectorAll<HTMLElement>('.dtabs [role="tab"], .dtabs-list .dtab-menu, .dtabs .more-trigger, .dchips-row [role="tab"], .dchips-row .more-trigger, [data-testid="board-bare-fullscreen"]'),
        ]
        const maxRight = controls.length ? Math.max(...controls.map((c) => c.getBoundingClientRect().right)) : 0
        const trig = document.querySelector<HTMLElement>('.dtabs .more-trigger, .dchips-row .more-trigger')
        let triggerHit: boolean | null = null
        if (trig) {
          const b = trig.getBoundingClientRect()
          triggerHit = hit(b.left + b.width / 2, b.top + b.height / 2, trig)
        }
        void w
        resolve({ hasPill: true, pillHit, maxRight, pillLeft: box.left, triggerHit })
      })
    })
  }, width)

  // the fixture leaves no trace EVEN on a failed pin: the deletions run
  // in finally, never only at the test's end (the jm9 mutant run leaked
  // seven boards into the shared journey DB when an assertion red mid-loop)
  try {
    await page.goto(`/projects/demo/dashboards/${ids[0]}?zen=1`)
    await appReady(page)

    for (const width of [1280, 1150, 1024, 900, 700]) {
      await page.setViewportSize({ width, height: 800 })
      await page.waitForTimeout(500) // the rows\u0027 ResizeObserver re-measure
      const r = await probe(width)
      expect(r.hasPill, `the pill at ${width}`).toBe(true)
      // 1. the pill\u0027s corner: the pill alone intercepts its own area
      expect(r.pillHit, `the pill\u0027s area resolves to the pill alone at ${width}`).toBe(true)
      // 2. every rendered control of the two rows and the bar ends LEFT
      // of the pill (the strip\u0027s spacer + the bar\u0027s reserve at work)
      expect(r.maxRight, `every control ends left of the pill at ${width}: ${r.maxRight} vs ${r.pillLeft}`).toBeLessThanOrEqual(r.pillLeft + 0.5)
      // 3. the More trigger: present while tabs hide (the three wide
      // widths) and CENTRE-CLICKABLE — under the defect tor-zen-exit
      // intercepts its centre; absent at narrow (no count, R2.1)
      if (width >= 1024) {
        expect(r.triggerHit !== null, `the trigger renders while tabs hide at ${width}`).toBe(true)
        expect(r.triggerHit, `the trigger\u0027s centre is its own at ${width}`).toBe(true)
      } else {
        expect(r.triggerHit, `no trigger at narrow ${width}`).toBeNull()
      }
    }

    // 4. at 390 the pill sits bottom right: no row reserves (R1.4)
    await page.setViewportSize({ width: 390, height: 844 })
    await page.waitForTimeout(500)
    const reserve = await page.evaluate(() => {
      const el = document.querySelector<HTMLElement>('.dchips-row .pill-reserve') ?? document.querySelector<HTMLElement>('.dtabs > .pill-reserve')
      return el ? el.style.minWidth : null
    })
      expect(reserve, 'no reserve at 390').toBe('0px')
    clean('zen seven boards reserve')
  } finally {
    // leave no trace on the shared journey server
    for (const id of ids) await page.request.delete(`/api/v1/projects/demo/dashboards/${id}`)
  }
})
