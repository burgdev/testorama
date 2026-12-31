/**
 * ds-defects-look (openspec unify-defects-runs-look, the registry's live
 * pins): what only a real layout can say.
 *
 *  P1 (THE P0, DEF-1) at 1440 (the 360px pane), 820, 390 and 360 every
 *      registry row and group row inside `registry-list` carries
 *      `.tor-list-row-sep` and computes a 1px top border in
 *      --color-border-subtle, but the list's first row and an open group's
 *      first row (none); each row's block padding computes 4px, the group
 *      row's too; the gap from a row's last line's bottom to the next
 *      row's first line's top is at least 8px (4, the hairline, 4).
 *  P2  at every tier the title part's top is below the id part's bottom
 *      (OWNER RULING 2 kept).
 *
 *  WAVE 2 (openspec unify-defects-runs-look, design 3 to 5):
 *  P3  at every tier the registry's h1 computes the List's 24px/600; at
 *      390 the head is one row and the count line sits under it.
 *  P4  at the 360px pane the count line is one line high.
 *  P5  the quick row's parts in order (Sort, Group by, Category,
 *      Override; no spacer); the select-all's home (the quick row on a
 *      fine desktop, the Select bar's "All shown" below 1024 on touch);
 *      at 390 Sort's box is on screen.
 *  P6  the strips: nowrap, one line at every tier, the snap a touch-tier
 *      property, a fade only while the strip can scroll, the wheel
 *      sideways on a fine pointer (released at the end, a horizontal
 *      wheel never touched).
 *
 *  F2 (openspec fix-grouping-control-and-defect-head, design 2 / D2; design
 *  8's P6, two contexts): (a) at 640 and 390 on a FINE pointer the strips
 *      scroll free (no snap: both strips' computed scroll-snap-type reads
 *      none), a 100px notch and a 4px trackpad step move the quick strip by
 *      their own pixels to its end, where the wheel moves the lane's
 *      scroller or the container under the pointer; (b) at 390 on a COARSE
 *      pointer with a mouse wheel, a step the snap rounds back moves the
 *      container under the pointer: never nothing, never swallowed. The
 *      legs open on a strip that overflows (`?group_by=` widens the Group
 *      by control where the flat row fits at 640; a grouping without
 *      Status keeps the status strip in the page).
 *  P8  the tree at ?group_by=status,category: levels nest, no Unknown.
 *
 *  SL (openspec simplify-defects-list, design "Acceptance" P1, P4, P8, P9,
 *  P10, P12 and the evidence pair): the two-line rows of every kind, the
 *  mixed selection's three-line bar, a refused filter's one account of
 *  itself (in the address, typed, in a test run's Defects tab), Custom
 *  patterns at zero and a defect without failures. Kinds, mutes and
 *  dismissed rows are not in the seed: the cells stage them by answering
 *  the reads. Every assertion is soft and every shot is taken before the
 *  assertions beside it, so one build of the base and one of the tip give
 *  the pair by the same cells:
 *
 *    DEFECTS_SHOTS=<dir> DEFECTS_SHOTS_SIDE=before|after DEFECTS_SHOTS_COMMIT=<sha>
 *
 * The seed ships suggestions: the grouping `?group_by=category` renders
 * the group rows. A wrapped title at 390 and 360 is the wide case: the
 * gap is measured between lines, never between boxes.
 */
import { createHash } from 'node:crypto'
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import AxeBuilder from '@axe-core/playwright'
import { expect, type Browser, type Page, type Route } from '@playwright/test'
import { test, appReady, assertPickerKeepsPageInside, filterAtRest } from './helpers'

const TIERS = [
  { name: '1440', width: 1440, height: 900, touch: false },
  { name: '820', width: 820, height: 1000, touch: false },
  { name: '390', width: 390, height: 844, touch: true },
  { name: '360', width: 360, height: 800, touch: true },
] as const

async function open(page: Page, query = '') {
  await page.goto(`/projects/demo/defects${query}`)
  await appReady(page)
  await expect(page.getByTestId('defect-list')).toBeVisible()
  await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
}

/** the boundary facts of every item of the list, measured */
async function boundary(page: Page) {
  return page.evaluate(() => {
    const list = document.querySelector('[data-testid="registry-list"]')!
    const items = [...list.querySelectorAll<HTMLElement>(':scope > [role="treeitem"]')]
    const subtle = (() => {
      const probe = document.createElement('i')
      probe.style.borderTop = '1px solid var(--color-border-subtle)'
      list.appendChild(probe)
      const c = getComputedStyle(probe).borderTopColor
      probe.remove()
      return c
    })()
    return items.map((el, i) => {
      const cs = getComputedStyle(el)
      const lines = [...el.querySelectorAll<HTMLElement>(':scope > .tor-list-row-line')]
      const first = lines[0]!.getBoundingClientRect()
      const last = lines[lines.length - 1]!.getBoundingClientRect()
      const prev = items[i - 1]
      const prevLines = prev ? [...prev.querySelectorAll<HTMLElement>(':scope > .tor-list-row-line')] : []
      const prevLast = prevLines.length ? prevLines[prevLines.length - 1]!.getBoundingClientRect() : null
      return {
        i,
        label: el.getAttribute('data-testid') ?? el.getAttribute('data-row-id') ?? `#${i}`,
        sep: el.classList.contains('tor-list-row-sep'),
        group: el.classList.contains('group-row'),
        prevOpenGroup: !!prev && prev.classList.contains('group-row') && prev.getAttribute('aria-expanded') === 'true',
        border: cs.borderTopWidth,
        borderColor: cs.borderTopColor,
        subtle,
        padTop: cs.paddingTop,
        padBottom: cs.paddingBottom,
        gap: prevLast ? first.top - prevLast.bottom : null,
        lastBottom: last.bottom,
      }
    })
  })
}

for (const t of TIERS) {
  for (const grouped of [false, true]) {
    test(`P1: at ${t.name} the ${grouped ? 'grouped' : 'flat'} registry's rows and group rows carry the boundary`, async ({ browser }) => {
      const context = await browser.newContext({
        baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
        viewport: { width: t.width, height: t.height },
        hasTouch: t.touch,
        isMobile: t.touch,
        reducedMotion: 'reduce',
      })
      const page = await context.newPage()
      await open(page, grouped ? '?group_by=category' : '')
      const rows = await boundary(page)
      expect(rows.length, 'the list renders several rows').toBeGreaterThan(3)
      if (grouped) expect(rows.some((r) => r.group), 'the grouping renders group rows').toBe(true)
      for (const r of rows) {
        expect(r.sep, `${r.label} wears the hairline class`).toBe(true)
        expect(r.padTop, `${r.label} block padding top`).toBe('4px')
        expect(r.padBottom, `${r.label} block padding bottom`).toBe('4px')
        if (r.i === 0 || r.prevOpenGroup) {
          expect(r.border, `${r.label}: the list's first row and an open group's first row wear none`).toBe('0px')
        } else {
          expect(r.border, `${r.label} top border`).toBe('1px')
          expect(r.borderColor, `${r.label} top border colour`).toBe(r.subtle)
          expect(r.gap!, `${r.label}: the gap from the row above's last line (4, the hairline, 4)`).toBeGreaterThanOrEqual(8)
        }
        if (r.i > 0 && r.prevOpenGroup) expect(r.gap!, `${r.label} under an open header`).toBeGreaterThanOrEqual(8)
      }
      await context.close()
    })
  }

  test(`P2: at ${t.name} the title part sits below the id part (the owner's line order)`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: t.width, height: t.height },
      hasTouch: t.touch,
      isMobile: t.touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await open(page)
    const order = await page.evaluate(() => {
      const row = document.querySelector('[data-testid="registry-list"] [data-suggestion], [data-testid="registry-list"] [data-defect]')!
      const id = row.querySelector<HTMLElement>('.tor-list-row-id')!.getBoundingClientRect()
      const title = row.querySelector<HTMLElement>('.tor-list-row-title')!.getBoundingClientRect()
      return { idBottom: id.bottom, titleTop: title.top }
    })
    expect(order.titleTop, 'the title part is below the id part').toBeGreaterThanOrEqual(order.idBottom)
    await context.close()
  })
}

// ── WAVE 2 (unify-defects-runs-look): the head, the bar, the strips, the tree ──

for (const t of TIERS) {
  test(`P3/P4: at ${t.name} the head reads the List's h1 and the count line stays one line`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: t.width, height: t.height },
      hasTouch: t.touch,
      isMobile: t.touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await open(page)
    const head = await page.evaluate(() => {
      const h1 = document.querySelector<HTMLElement>('[data-testid="defect-list"] h1, .rl-pane-head h1')!
      const cs = getComputedStyle(h1)
      const count = document.querySelector<HTMLElement>('[data-testid="tor-pane-header-count"]')
      const h1r = h1.getBoundingClientRect()
      const countR = count?.getBoundingClientRect()
      const actions = [...document.querySelectorAll<HTMLElement>('.rl-pane-head .tor-pane-header-top button')].map(
        (b) => b.getBoundingClientRect(),
      )
      return {
        size: cs.fontSize,
        weight: cs.fontWeight,
        h1Bottom: h1r.bottom,
        h1Top: h1r.top,
        countTop: countR?.top,
        countHeight: countR?.height,
        actions,
      }
    })
    expect(head.size, "the registry's h1 computes the List's 24px (Q1 (a))").toBe('24px')
    expect(head.weight, 'the h1 keeps its 600').toBe('600')
    expect(head.countTop!, 'the count line sits under the head row').toBeGreaterThanOrEqual(head.h1Bottom - 1)
    if (t.name === '1440') {
      expect(head.countHeight!, 'the count line is one line high in the 360px pane (P4)').toBeLessThanOrEqual(22)
    }
    if (t.name === '390') {
      const sharing = head.actions.some((a) => a.top < head.h1Bottom && a.bottom > head.h1Top)
      expect(sharing, 'at 390 the head stays ONE row: the actions share the h1 band (PAR-D Q3)').toBe(true)
    }
    // at 360 the cluster wrapping UNDER the title is the design's lawful
    // case (P18: 245 + 8 wraps under the 82 to 96px title, 336 held)
    await context.close()
  })

  test(`P5: at ${t.name} the bar reads Sort, Group by, Category, Override and the select-all is at home`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: t.width, height: t.height },
      hasTouch: t.touch,
      isMobile: t.touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await open(page)
    const bar = await page.evaluate(() => {
      const quick = document.querySelector<HTMLElement>('.rl-quick')!
      const order = ['registry-sort', 'registry-group', 'registry-category', 'registry-override'].map((id) => {
        const el = quick.querySelector(`[data-testid="${id}"]`)
        return { id, x: el?.getBoundingClientRect().x ?? -1 }
      })
      const sort = quick.querySelector<HTMLElement>('[data-testid="registry-sort"]')!.getBoundingClientRect()
      return {
        order,
        spacer: Boolean(quick.querySelector('.rl-quick-spacer')),
        bulkInQuick: Boolean(quick.querySelector('[data-testid="bulk-all"]')),
        vw: window.innerWidth,
        sortBox: { left: sort.left, right: sort.right, width: sort.width },
      }
    })
    const xs = bar.order.map((p) => p.x)
    expect(xs.every((x) => x >= 0), 'every part renders').toBe(true)
    expect([...xs].sort((a, b) => a - b).join('|'), 'the parts read in the ruled order (Q8)').toBe(xs.join('|'))
    expect(bar.spacer, 'the quick row carries no spacer').toBe(false)
    // the pre-review's F5b: unconditional — a box off-screen RIGHT (left
    // >= 0, right > vw) used to pass this pin; both edges must hold
    expect(bar.sortBox.left, 'registry-sort on screen (its left inside)').toBeGreaterThanOrEqual(0)
    expect(bar.sortBox.right, 'registry-sort on screen (its right inside)').toBeLessThanOrEqual(bar.vw)
    if (t.width >= 1024 && !t.touch) {
      expect(bar.bulkInQuick, 'from 1024 on a fine pointer the quick row keeps its checkbox first').toBe(true)
    } else {
      // below 1024 or on a coarse pointer the box lives in the Select
      // mode's bar (F1); from zero selected it reads UNchecked, and
      // checking it is the select-all's own verb
      expect(bar.bulkInQuick, 'no select-all in the quick row (Q8)').toBe(false)
      await page.getByTestId('registry-select').click()
      const inBar = page.getByTestId('bulk-bar').getByTestId('bulk-all')
      await expect(inBar).toBeVisible()
      await expect(inBar, 'from zero selected the select-all reads unchecked').not.toBeChecked()
      // the label is the target (the input rides it visually hidden)
      await page.getByTestId('bulk-bar').locator('label.bulk-all-label').click()
      await expect(inBar, 'the select-all checks every shown row (toggle-all as today)').toBeChecked()
      expect((await page.getByTestId('bulk-bar').getByText('All shown').count()), 'the bar labels it "All shown"').toBeGreaterThan(0)
    }
    await context.close()
  })

  test(`P6: at ${t.name} the strips are one line, the snap a touch property, the fade only while scrollable`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width: t.width, height: t.height },
      hasTouch: t.touch,
      isMobile: t.touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await open(page)
    const strips = await page.evaluate(() => {
      const read = (sel: string) => {
        const el = document.querySelector<HTMLElement>(sel)!
        const cs = getComputedStyle(el)
        const r = el.getBoundingClientRect()
        return {
          wrap: cs.flexWrap,
          height: r.height,
          scrollable: el.scrollWidth - el.clientWidth > 1,
          dataScroll: el.getAttribute('data-scroll'),
          snap: cs.scrollSnapType,
        }
      }
      return { quick: read('.rl-quick'), chips: read('[data-testid="registry-chips"]') }
    })
    for (const [name, s] of [['quick', strips.quick], ['chips', strips.chips]] as const) {
      expect(s.wrap, `${name}: nowrap at every tier (Q8)`).toBe('nowrap')
      expect(s.height, `${name}: one line high`).toBeLessThanOrEqual(50)
      if (t.touch) expect(s.snap, `${name}: the snap is a touch-tier property`).toContain('x')
      else expect(s.snap, `${name}: no snap under a wheel (it rounds pixel steps)`).toBe('none')
      if (s.scrollable) {
        expect(['start', 'middle', 'end'], `${name}: the strip fades only while it can scroll (the owner's law)`).toContain(s.dataScroll ?? '')
      } else {
        expect(s.dataScroll ?? 'none', `${name}: no fade where nothing scrolls`).toBe('none')
      }
    }
    await context.close()
  })
}

// audit-quick-strip-snap-parity (branch A): the registry rail's
// load-flip — the hazard the report strip's NO SNAP ruling measured —
// measured absent here (three cold loads, both touch tiers, 2026-12-10;
// the code review FORCED the flip — the chips 0 wide, full at ~500 ms,
// the snap on — and the rail still rested at 0): the rail rests at 0,
// the first chip fully visible. The asymmetry is
// the two landed rulings' lawful one: the report strip carries NO snap
// (fix-mobile-report-regressions task 1), the rail snaps at touch alone
// (fix-grouping-control-and-defect-head D2).
test('P6: at 390 the quick rail rests at 0 through a cold load — the report strip’s load-flip hazard, measured absent', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  // COLD: the first navigation is the load under test — the chips land
  // with the shell and the snap computes against the rendered strip
  await page.goto('/projects/demo/defects')
  await appReady(page)
  await expect(page.locator('.rl-quick > *').first()).toBeVisible()
  const rest = await page.evaluate(() => {
    const rail = document.querySelector<HTMLElement>('.rl-quick')!
    const chip = rail.querySelector<HTMLElement>(':scope > *')!
    const rr = rail.getBoundingClientRect()
    const cr = chip.getBoundingClientRect()
    return {
      scrollLeft: rail.scrollLeft,
      overflow: rail.scrollWidth - rail.clientWidth,
      chipIn: cr.left >= rr.left - 0.5 && cr.right <= rr.right + 0.5,
      snap: getComputedStyle(rail).scrollSnapType,
    }
  })
  expect(rest.overflow, 'the rail overflows at 390 (the fact is not vacuous)').toBeGreaterThan(1)
  expect(rest.snap, 'the snap is on at the touch tier').toContain('x')
  expect(rest.scrollLeft, 'the rail rests at 0 through the cold load (no initial-snap flip)').toBe(0)
  expect(rest.chipIn, 'the first chip fully in view').toBe(true)
  await context.close()
})

/** Wait until a scroll read satisfies `moved` AND holds unchanged across two
 *  consecutive reads (fix-test-mechanics-batch-2 item 1a; config 8 s bound). */
async function waitScrollHeld<T>(
  read: () => Promise<T>,
  moved: (v: T) => boolean,
  message: string,
): Promise<T> {
  let prevKey = ''
  let last!: T
  await expect
    .poll(
      async () => {
        const cur = await read()
        last = cur
        if (!moved(cur)) {
          prevKey = ''
          return false
        }
        const key = JSON.stringify(cur)
        const held = key === prevKey
        prevKey = key
        return held
      },
      { message, intervals: [25, 50, 100, 250] },
    )
    .toBe(true)
  return last
}

test('P6: at 1440 the wheel scrolls the strip sideways, forwards the released delta to the lane\'s scroller, never the page', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 1440, height: 900 },
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await open(page)
  const box = await page.evaluate(() => {
    const el = document.querySelector<HTMLElement>('.rl-quick')!
    const r = el.getBoundingClientRect()
    return { x: r.x + r.width / 2, y: r.y + r.height / 2, max: el.scrollWidth - el.clientWidth }
  })
  expect(box.max, 'the strip overflows in the 360px pane').toBeGreaterThan(1)
  await page.mouse.move(box.x, box.y)
  // a vertical wheel moves the STRIP, never the page
  const before = await page.evaluate(() => ({ left: (document.querySelector('.rl-quick') as HTMLElement).scrollLeft, y: window.scrollY }))
  await page.mouse.wheel(0, 120)
  const mid = await waitScrollHeld(
    () => page.evaluate(() => ({ left: (document.querySelector('.rl-quick') as HTMLElement).scrollLeft, y: window.scrollY })),
    (s) => s.left > before.left,
    'P6@1440: the quick strip scrolled sideways under the vertical wheel and held',
  )
  expect(mid.left, 'the strip took the vertical wheel sideways').toBeGreaterThan(before.left)
  expect(mid.y, 'the page never moves while the strip can scroll').toBe(before.y)
  // wheel to the end: the strip stops at its max. At the wide tiers the
  // strip sits OUTSIDE the lane's .lane-scroll (siblings under the lane
  // root), so the released wheel FORWARDS to that scroller (the fix
  // round's F-R1, the master's ruling): the list scrolls on under the
  // pointer and the page never traps
  for (let i = 0; i < 40; i++) {
    const prev = await page.evaluate(() => (document.querySelector('.rl-quick') as HTMLElement).scrollLeft)
    if (prev >= box.max - 1) break
    await page.mouse.wheel(0, 240)
    await waitScrollHeld(
      () => page.evaluate(() => (document.querySelector('.rl-quick') as HTMLElement).scrollLeft),
      (left) => left > prev || left >= box.max - 1,
      'P6@1440: the quick strip advanced toward its end and held',
    )
  }
  const end = await page.evaluate(() => ({
    left: (document.querySelector('.rl-quick') as HTMLElement).scrollLeft,
    max: (document.querySelector('.rl-quick') as HTMLElement).scrollWidth - (document.querySelector('.rl-quick') as HTMLElement).clientWidth,
    y: window.scrollY,
    lane: (document.querySelector('.lane-scroll') as HTMLElement).scrollTop,
  }))
  expect(end.left, 'the strip reached its end').toBeGreaterThanOrEqual(end.max - 1)
  await page.mouse.wheel(0, 400)
  const released = await waitScrollHeld(
    () =>
      page.evaluate(() => ({
        left: (document.querySelector('.rl-quick') as HTMLElement).scrollLeft,
        y: window.scrollY,
        lane: (document.querySelector('.lane-scroll') as HTMLElement).scrollTop,
      })),
    (s) => s.lane > end.lane,
    'P6@1440: the released wheel forwarded to .lane-scroll and held',
  )
  expect(released.left, 'at its end the wheel is released: the strip holds (never over-scrolls)').toBe(end.left)
  expect(released.lane, 'the released wheel forwards to .lane-scroll: the list scrolls on (F-R1)').toBeGreaterThan(end.lane)
  expect(released.y, 'and nothing traps the wheel: the page holds').toBe(end.y)
  // THE PRE-REVIEW'S F6's pin lives at 390 (the next test): at the wide
  // tiers the strip's own end coincides with the lane scrolled to ITS
  // end, whose rows' bands then claim the strip's hit region — the wheel
  // never reaches the composable at all (measured: elementFromPoint over
  // the strip resolves to a row button), so a wide-tier swallow probe
  // cannot bite. The SOURCE fix stands: the forward gates by direction,
  // never swallowing at the target's own end.
  // a horizontal wheel (a trackpad's deltaX) is the browser's own: the
  // strip scrolls natively and our handler never blocks it (re-centre over
  // the strip: the released wheel above scrolled the pane beneath the pointer)
  const hBox = await centre(page, '.rl-quick')
  await page.mouse.move(hBox.x, hBox.y)
  await page.mouse.wheel(-160, 0)
  const afterH = await waitScrollHeld(
    () => page.evaluate(() => (document.querySelector('.rl-quick') as HTMLElement).scrollLeft),
    (left) => left < end.left,
    'P6@1440: the horizontal wheel scrolled the strip natively and held',
  )
  expect(afterH, 'a horizontal wheel is the browser\'s own: the strip scrolls natively').toBeLessThanOrEqual(end.left)
  await context.close()
})

test('P6: at 390 the wheel at the strip\'s end releases to the scroller under the pointer (never traps)', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await open(page)
  const box = await page.evaluate(() => {
    const el = document.querySelector<HTMLElement>('.rl-quick')!
    const r = el.getBoundingClientRect()
    return { x: r.x + r.width / 2, y: r.y + r.height / 2 }
  })
  await page.mouse.move(box.x, box.y)
  const read390 = () =>
    page.evaluate(() => {
      const el = document.querySelector<HTMLElement>('.rl-quick')!
      let n: HTMLElement | null = el.parentElement
      let contEl: HTMLElement | null = null
      while (n) {
        if (n.scrollHeight - n.clientHeight > 2 && /(auto|scroll)/.test(getComputedStyle(n).overflowY)) {
          contEl = n
          break
        }
        n = n.parentElement
      }
      return {
        left: el.scrollLeft,
        max: el.scrollWidth - el.clientWidth,
        cont: contEl ? contEl.scrollTop : null,
        contMax: contEl ? contEl.scrollHeight - contEl.clientHeight : null,
        y: window.scrollY,
      }
    })
  const before = await read390()
  // wheel until both the strip and the container under it are exhausted
  for (let i = 0; i < 40; i++) {
    const prev = await read390()
    if (prev.left >= prev.max - 1 && prev.cont !== null && prev.contMax !== null && prev.cont >= prev.contMax - 1) break
    await page.mouse.wheel(0, 300)
    await waitScrollHeld(
      read390,
      (s) => s.left !== prev.left || s.cont !== prev.cont,
      'P6@390: the wheel moved the strip or container under the pointer and held',
    )
  }
  const after = await read390()
  expect(after.left, 'the strip scrolled sideways').toBeGreaterThan(before.left)
  expect(after.cont!, 'as the strip ran out the wheel released to the container under the pointer').toBeGreaterThan(before.cont!)
  expect(after.y, 'the window never traps (the shell\'s own container scrolls, the page does not jump)').toBe(0)
  await context.close()
})

test('P8/F-R2: the group treeitem\'s accessible name reads title, space, count EXACTLY ONCE; the seeded New group exists (#reg-g-new)', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 1440, height: 900 },
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await open(page, '?group_by=status')
  // the seeded second group (seed-journey.sh's journey-new-defect): the
  // state the UI review's axe probe probed (#reg-g-suggested, #reg-g-new)
  const newHead = page.locator('[data-testid="registry-group-head-new"]')
  await expect(newHead).toBeVisible()
  // the group's count is the DB's own state (the other journeys leave
  // New-state defects behind); the law is the NAME reading it exactly
  const newCount = await newHead.locator('[data-testid="registry-group-count"]').textContent()
  expect(newCount ?? '', 'the visible count text').toMatch(/^\d+ defects?$/)
  // the REAL computed name, from Chrome's own accessibility tree (CDP)
  const cdp = await context.newCDPSession(page)
  const { nodes } = await cdp.send('Accessibility.getFullAXTree')
  const names = nodes.filter((n) => n.role?.value === 'treeitem').map((n) => n.name?.value ?? '')
  const nameOfNew = names.find((n) => /^New/.test(n))
  // the seeded group is the deterministic anchor: its name reads title,
  // space, ITS OWN visible count — exactly once
  expect(nameOfNew, 'the seeded New group reads its name exactly once, title, space, count').toBe(`New ${newCount}`)
  // never the doubled form: in EVERY group name the count appears once
  const groups = names.filter((x) => /^\w[\w ]* \d+ defects?$/.test(x))
  expect(groups.length, 'the status groups render to pin').toBeGreaterThanOrEqual(1)
  for (const n of groups) {
    const count = n.replace(/^\w[\w ]* /, '')
    expect(n.split(count).length - 1, `${n}: the count exactly once`).toBe(1)
  }
  await context.close()
})

test('P8: at 1440 ?group_by=status,category nests the tree with levels and no Unknown', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 1440, height: 900 },
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await open(page, '?group_by=status,category')
  const tree = await page.evaluate(() => {
    const items = [...document.querySelectorAll<HTMLElement>('[data-testid="registry-list"] > [role="treeitem"]')]
    return {
      levels: items.map((el) => el.getAttribute('aria-level')),
      unknown: items.some((el) => /unknown/i.test(el.textContent ?? '')),
      count: document.querySelector('[data-testid="tor-pane-header-count"]')?.textContent ?? '',
      expanded: items.filter((el) => el.classList.contains('group-row')).map((el) => el.getAttribute('aria-expanded')),
    }
  })
  expect(tree.levels.length, 'the tree renders').toBeGreaterThan(1)
  expect(tree.levels.every((l) => ['1', '2', '3'].includes(l ?? '')), 'every level is 1, 2 or 3').toBe(true)
  expect(tree.levels, 'a level-2 group renders (the nesting)').toContain('2')
  expect(tree.unknown, 'no synthesized Unknown group (the parity law)').toBe(false)
  expect(tree.count, 'the count line reads the level-1 groups').toMatch(/in \d+ groups?/)
  await context.close()
})


// ── F2 (openspec fix-grouping-control-and-defect-head, design 2 / D2; design 8's P6): the wheel ──

/** the scroll state round a strip: its own left and max, the lane's
 *  scroller, the scroll container under the pointer (the strip's first
 *  scrollable ancestor), the window, and the strip's computed snap */
async function wheelState(page: Page, sel: string) {
  return page.evaluate((s) => {
    const el = document.querySelector<HTMLElement>(s)!
    const lane = document.querySelector<HTMLElement>('.lane-scroll')
    let n: HTMLElement | null = el.parentElement
    let cont: HTMLElement | null = null
    while (n) {
      const cs = getComputedStyle(n)
      if (n.scrollHeight - n.clientHeight > 2 && /(auto|scroll)/.test(cs.overflowY)) {
        cont = n
        break
      }
      n = n.parentElement
    }
    return {
      left: el.scrollLeft,
      max: el.scrollWidth - el.clientWidth,
      lane: lane ? lane.scrollTop : null,
      cont: cont ? cont.scrollTop : null,
      contMax: cont ? cont.scrollHeight - cont.clientHeight : null,
      y: window.scrollY,
      snap: getComputedStyle(el).scrollSnapType,
    }
  }, sel)
}
type WheelState = Awaited<ReturnType<typeof wheelState>>
/** the strip moved by `px` (within a pixel: a fractional seat) */
const movedBy = (a: WheelState, b: WheelState, px: number) => Math.abs(b.left - a.left - px) <= 1
/** something under the pointer moved on: the lane's scroller or the scroll container (whichever owns the scroll at this width) */
const movedOn = (a: WheelState, b: WheelState) =>
  (a.lane !== null && b.lane! > a.lane) || (a.cont !== null && b.cont! > a.cont)
/** the strip's centre, where the pointer sits */
const centre = (page: Page, sel: string) =>
  page.evaluate((s) => {
    const r = document.querySelector<HTMLElement>(s)!.getBoundingClientRect()
    return { x: r.x + r.width / 2, y: r.y + r.height / 2 }
  }, sel)

for (const [name, width, height] of [
  ['640', 640, 900],
  ['390', 390, 844],
] as const) {
  test(`F2 (a): at ${name} on a FINE pointer the strips scroll free (no snap): a 100px notch and a 4px step move the quick strip by their own pixels to its end, where the wheel moves the lane's scroller or the container under the pointer`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
      viewport: { width, height },
      reducedMotion: 'reduce',
    }) // a fine pointer: no touch
    const page = await context.newPage()
    // `?group_by=` widens the Group by control (the flat quick row fits
    // at 640); a grouping without Status keeps the status strip in the page
    await open(page, '?group_by=category,case')
    // BOTH strips read no snap at the fine tier (the mutant: either snap
    // rule's media back to `(pointer: coarse), (max-width: 640px)` reads
    // `x` here, and the 4px step reads 0)
    for (const sel of ['.rl-quick', '.chiprow']) {
      const snap = await page.evaluate((s) => getComputedStyle(document.querySelector<HTMLElement>(s)!).scrollSnapType, sel)
      expect(snap, `${name}: ${sel} carries no snap at a fine pointer`).toBe('none')
    }
    // the leg opens on a strip that overflows
    const start = await wheelState(page, '.rl-quick')
    expect(start.max, `${name}: the quick strip overflows (the widened Group by control)`).toBeGreaterThan(1)
    // a 100px notch: the strip moves by exactly its own pixels, the page
    // and the container under the pointer hold
    await page.mouse.move((await centre(page, '.rl-quick')).x, (await centre(page, '.rl-quick')).y)
    await page.mouse.wheel(0, 100)
    const notched = await waitScrollHeld(
      () => wheelState(page, '.rl-quick'),
      (s) => s.left > start.left,
      `${name}: 100px notch scrolled the quick strip and held`,
    )
    expect(movedBy(start, notched, 100), `${name}: a 100px notch moves the strip by its own pixels (${start.left} → ${notched.left})`).toBe(true)
    expect(notched.y, `${name}: the window holds while the strip scrolls`).toBe(start.y)
    expect(notched.cont, `${name}: the container under the pointer holds while the strip scrolls`).toBe(start.cont)
    // a 4px trackpad step: 4px, never rounded back (the snap is not here)
    await page.mouse.wheel(0, 4)
    const stepped = await waitScrollHeld(
      () => wheelState(page, '.rl-quick'),
      (s) => s.left > notched.left,
      `${name}: 4px step scrolled the quick strip and held`,
    )
    expect(movedBy(notched, stepped, 4), `${name}: a 4px step moves the strip by 4px (${notched.left} → ${stepped.left})`).toBe(true)
    // a 1px step (F2's read-back, C1): the strip takes it and the container
    // holds (the mutant, the tolerance back at 1px: it moves with the strip)
    await page.mouse.wheel(0, 1)
    const one = await waitScrollHeld(
      () => wheelState(page, '.rl-quick'),
      (s) => s.left > stepped.left,
      `${name}: 1px step scrolled the quick strip and held`,
    )
    expect(one.left, `${name}: a 1px step moves the strip (${stepped.left} → ${one.left})`).toBeGreaterThan(stepped.left)
    expect(movedOn(stepped, one), `${name}: the 1px step moves the strip alone, never the lane's scroller or the container with it`).toBe(false)
    expect(one.y, `${name}: the window holds under a 1px step`).toBe(stepped.y)
    // to the end by notches then steps: the strip stops at its max
    let at = one
    for (let i = 0; i < 40 && at.left < at.max - 1; i++) {
      const px = at.max - at.left >= 100 ? 100 : 4
      await page.mouse.wheel(0, px)
      const next = await waitScrollHeld(
        () => wheelState(page, '.rl-quick'),
        (s) => s.left > at.left || s.left >= at.max - 1,
        `${name}: wheel step advanced the quick strip toward its end and held`,
      )
      if (next.left < at.max - 1) expect(movedBy(at, next, px), `${name}: the wheel keeps its own pixels (${at.left} → ${next.left})`).toBe(true)
      at = next
    }
    expect(at.left, `${name}: the strip reached its end`).toBeGreaterThanOrEqual(at.max - 1)
    // AT THE END: the next wheel moves the lane's scroller or the container
    // under the pointer (whichever owns the scroll at this width), and the
    // strip holds; nothing under the pointer can sit still
    expect(at.lane !== null || at.cont !== null, `${name}: something under the pointer can scroll`).toBe(true)
    await page.mouse.wheel(0, 100)
    const released = await waitScrollHeld(
      () => wheelState(page, '.rl-quick'),
      (s) => movedOn(at, s),
      `${name}: the released wheel moved the lane's scroller or container under the pointer and held`,
    )
    expect(released.left, `${name}: at its end the strip holds (never over-scrolls)`).toBe(at.left)
    expect(movedOn(at, released), `${name}: the released wheel moves the lane's scroller or the container under the pointer (lane ${at.lane} → ${released.lane}, container ${at.cont} → ${released.cont})`).toBe(true)
    expect(released.y, `${name}: the window never moves`).toBe(at.y)
    await context.close()
  })
}

test('F2 (b): at 390 on a COARSE pointer a mouse wheel over the snap strip never traps: a step the snap rounds back moves the container under the pointer, a notch the strip takes', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'reduce',
  })
  const page = await context.newPage()
  await open(page) // flat: the quick strip overflows at 390
  const start = await wheelState(page, '.rl-quick')
  expect(start.snap, 'at a coarse pointer the snap is the touch tier\'s own').toContain('x')
  expect(start.max, 'the quick strip overflows').toBeGreaterThan(1)
  expect(start.cont !== null || start.lane !== null, 'something under the pointer can scroll').toBe(true)
  // every wheel is a wheel OVER THE STRIP (the pointer re-centred as the
  // page moves under it): the hard case
  const wheel = async (px: number) => {
    const c = await centre(page, '.rl-quick')
    await page.mouse.move(c.x, c.y)
    const before = await wheelState(page, '.rl-quick')
    await page.mouse.wheel(0, px)
    const after = await waitScrollHeld(
      () => wheelState(page, '.rl-quick'),
      (s) => s.left !== before.left || movedOn(before, s),
      `F2(b)@390: wheel(${px}) moved the strip or container under the pointer and held`,
    )
    return { before, after }
  }
  // a 4px step at the strip's START: the snap rounds the write back — the
  // strip holds, and the wheel moves the container under the pointer (the
  // mutant, the landed shape: nothing moves)
  const step1 = await wheel(4)
  expect(step1.after.left, 'the snap rounded the step back').toBeLessThanOrEqual(1)
  expect(movedOn(step1.before, step1.after), `never nothing: the step moved what sits under the pointer (lane ${step1.before.lane} → ${step1.after.lane}, container ${step1.before.cont} → ${step1.after.cont})`).toBe(true)
  const step2 = await wheel(4)
  expect(step2.after.left).toBeLessThanOrEqual(1)
  expect(movedOn(step2.before, step2.after), 'the second step alike').toBe(true)
  // a notch: the strip takes it (the snap carries it to its end) and the
  // container holds — the strip is not bypassed while it has room
  const notch = await wheel(100)
  expect(notch.after.left, 'the notch moved the strip').toBeGreaterThan(1)
  expect(notch.after.left, 'never past its end').toBeLessThanOrEqual(notch.after.max)
  expect(movedOn(notch.before, notch.after), 'the container holds while the strip takes the wheel').toBe(false)
  // AT THE END: a step and a notch move the container under the pointer
  const endStep = await wheel(4)
  expect(endStep.after.left, 'at its end the strip holds').toBe(notch.after.left)
  expect(movedOn(endStep.before, endStep.after), 'the step at the end moves what sits under the pointer').toBe(true)
  const endNotch = await wheel(100)
  expect(endNotch.after.left).toBe(notch.after.left)
  expect(movedOn(endNotch.before, endNotch.after), 'the notch at the end moves what sits under the pointer').toBe(true)
  expect(endNotch.after.y, 'the window never moves (the shell\'s own container scrolls)').toBe(start.y)
  await context.close()
})

// ── fix-popover-wrapper-overhang, P4: the registry's add picker's wrapper shifts, the page stays inside ──
test('the registry add picker at 390 on a touch screen: the page stays 390 wide and the tab bar stays put (fix-popover-wrapper-overhang P4)', async ({ browser }) => {
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    reducedMotion: 'no-preference',
  })
  const page = await context.newPage()
  await open(page)
  await assertPickerKeepsPageInside(page, 'registry-group-add', 'registry add @390')
  await context.close()
})

// ── SL (openspec simplify-defects-list): the list simplified ──────────

const SHOTS = process.env.DEFECTS_SHOTS ?? ''
const SIDE = process.env.DEFECTS_SHOTS_SIDE ?? ''
const COMMIT = process.env.DEFECTS_SHOTS_COMMIT ?? ''
const API = '/api/v1/projects/demo'
/** a soft read of a fact the base does not have: never the config's 8 s */
const SOON = { timeout: 2_000 }

async function shot(page: Page, name: string): Promise<void> {
  if (!SHOTS) return
  mkdirSync(SHOTS, { recursive: true })
  const file = `${SHOTS}/${name}.png`
  await page.screenshot({ path: file, animations: 'disabled', caret: 'hide' })
  const sha256 = createHash('sha256').update(readFileSync(file)).digest('hex')
  appendFileSync(`${SHOTS}/manifest.jsonl`, `${JSON.stringify({ side: SIDE, commit: COMMIT, shot: `${name}.png`, sha256 })}\n`)
  console.log(`shot ${SIDE}@${COMMIT} ${name}.png ${sha256}`)
}

type Theme = 'light' | 'dark'
type Tier = (typeof TIERS)[number]
const tier = (name: Tier['name']) => TIERS.find((t) => t.name === name)!

async function at(browser: Browser, t: Tier, theme: Theme) {
  // a build without the change waits out every soft read: the shots still land
  test.setTimeout(90_000)
  const context = await browser.newContext({
    baseURL: process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891',
    viewport: { width: t.width, height: t.height },
    hasTouch: t.touch,
    isMobile: t.touch,
    reducedMotion: 'reduce',
    colorScheme: theme,
  })
  const page = await context.newPage()
  await page.addInitScript((v) => localStorage.setItem('testorama.theme', v), theme)
  return { context, page }
}

/** the server's own numbers: the whole set the head and the chips read */
async function wholeSet(page: Page) {
  const total = async (path: string) => {
    const res = await page.request.get(`${API}/${path}`)
    const body = (await res.json()) as { data?: unknown[]; page?: { total?: number } }
    return body.page?.total ?? body.data?.length ?? 0
  }
  const open = await total('defects?limit=1&state=open')
  const closed = await total('defects?limit=1&state=closed')
  const queue = await total('triage/queue?limit=1')
  const dismissed = await total('triage/queue?limit=1&state=dismissed')
  const mutes = await total('mutes?limit=1')
  return { open, closed, queue, dismissed, mutes, all: open + closed + queue + dismissed + mutes }
}

interface Wire {
  id: string
  [k: string]: unknown
}

/** answer a list read with the server's own page, rewritten */
async function rewrite(route: Route, edit: (rows: Wire[]) => Wire[]): Promise<void> {
  const res = await route.fetch()
  const body = (await res.json()) as { data?: Wire[] | null; page?: { total: number } }
  const rows = body.data ?? []
  const next = edit(rows)
  if (body.page) body.page.total += next.length - rows.length
  await route.fulfill({ response: res, json: { ...body, data: next } })
}

const readOf = (path: string, state: string | null) => (url: URL) =>
  url.pathname === `${API}/${path}` && url.searchParams.get('state') === state && url.searchParams.get('limit') !== '1'

/** every kind the registry knows, over the seed's own suggestions */
async function stageKinds(page: Page): Promise<void> {
  const res = await page.request.get(`${API}/defects?limit=1&state=open`)
  const defectId = ((await res.json()) as { data: Wire[] }).data[0]!.id
  const kinds: Record<string, unknown>[] = [
    { kind: 'fingerprint', confidence: undefined, defectId: undefined, occurrences: 9999 },
    { kind: 'fingerprint', confidence: 'medium', defectId, occurrences: 999 },
    { kind: 'verify', defectId, occurrences: 9999 },
    { kind: 'scope', defectId, occurrences: 9999 },
    { kind: 'category', confidence: undefined, defectId: undefined, occurrences: 12 },
  ]
  await page.route(readOf('triage/queue', null), (route) =>
    rewrite(route, (rows) => rows.map((r, i) => (kinds[i] ? { ...r, ...kinds[i] } : r))),
  )
}

/** the suggestion rows' two lines, measured */
function rowFacts(page: Page) {
  return page.evaluate(() =>
    [...document.querySelectorAll<HTMLElement>('[data-testid="registry-list"] [role="treeitem"][data-suggestion]')].map((el) => {
      const id = el.querySelector<HTMLElement>('.idc')!.getBoundingClientRect()
      const facts = el.querySelector<HTMLElement>('.facts')!.getBoundingClientRect()
      const title = el.querySelector<HTMLElement>('.dname')!.getBoundingClientRect()
      return {
        height: Math.round(el.getBoundingClientRect().height * 10) / 10,
        factsOnIdLine: facts.top < id.bottom && facts.bottom > id.top,
        titleUnder: title.top >= id.bottom - 0.5,
        text: (el.textContent ?? '').replace(/\s+/g, ' ').trim(),
        chip: el.querySelector('.kind')?.textContent ?? '',
        tooltip: el.querySelector('.dopen')?.getAttribute('title') ?? '',
      }
    }),
  )
}

for (const [width, theme] of [
  ['1440', 'light'],
  ['390', 'light'],
  ['360', 'light'],
  ['1440', 'dark'],
  ['390', 'dark'],
] as const) {
  test(`SL P1/P2: at ${width} (${theme}) every suggestion row is two lines and says "suggestion" nowhere`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, theme)
    await open(page)
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
    await shot(page, `list-seeded-${width}-${theme}`)
    await stageKinds(page)
    await open(page)
    if (width !== '360') await shot(page, `list-kinds-${width}-${theme}`)
    const rows = await rowFacts(page)
    expect.soft(rows.length, 'the staged suggestions render').toBeGreaterThanOrEqual(5)
    for (const r of rows) {
      expect.soft(r.factsOnIdLine, `${r.text}: the facts stand on the id's line`).toBe(true)
      expect.soft(r.titleUnder, `${r.text}: the title stands under the id's line`).toBe(true)
      if (width === '1440') expect.soft(r.height, `${r.text}: 52px, as a defect's row`).toBe(52)
      expect.soft(r.text.replace(/AssertionError.*$/, '').toLowerCase(), `${r.text}: the word is gone`).not.toMatch(/(fingerprint|verify|scope|category) suggestion/)
    }
    const chips = rows.map((r) => r.chip).filter(Boolean).sort()
    expect.soft(chips, 'the chips of the kinds that do not create on confirm; a plain and a category row wear none').toEqual(['merge candidate', 'scope', 'verify'])
    expect.soft(rows.filter((r) => r.tooltip.includes('category suggestion')).length, 'the tooltip keeps the kind').toBe(1)
    await context.close()
  })
}

/** select every row: the quick row's box, or the Select mode's bar */
async function selectAll(page: Page, t: Tier): Promise<void> {
  if (t.width >= 1024 && !t.touch) {
    await page.getByTestId('bulk-all').check()
    return
  }
  await page.getByTestId('registry-select').click()
  await page.getByTestId('bulk-bar').locator('label.bulk-all-label').click()
}

/** the bar's items by the line each stands on, and what a tap reaches */
function barFacts(page: Page) {
  return page.evaluate(() => {
    const bar = document.querySelector<HTMLElement>('[data-testid="bulk-bar"]')!
    const box = bar.getBoundingClientRect()
    const items = [...bar.querySelectorAll<HTMLElement>('button, span, label')].filter(
      (el) => el.getBoundingClientRect().width > 0 && !el.closest('label span'),
    )
    const lines: { mid: number; words: string[] }[] = []
    for (const el of items) {
      const r = el.getBoundingClientRect()
      const mid = r.top + r.height / 2
      const line = lines.find((l) => Math.abs(l.mid - mid) < 10)
      const word = el.tagName === 'LABEL' ? 'All shown' : (el.textContent ?? '').trim()
      if (line) line.words.push(word)
      else lines.push({ mid, words: [word] })
    }
    const buttons = [...bar.querySelectorAll<HTMLElement>('button')].map((el) => {
      const r = el.getBoundingClientRect()
      const cx = r.left + r.width / 2
      const cy = r.top + r.height / 2
      const reach = (dx: number, dy: number) => {
        let n = 0
        while (n < 40 && el.contains(document.elementFromPoint(cx + dx * (n + 1), cy + dy * (n + 1)))) n++
        return n
      }
      return {
        word: (el.textContent ?? '').trim(),
        name: el.getAttribute('aria-label') ?? (el.textContent ?? '').trim(),
        w: reach(-1, 0) + reach(1, 0) + 1,
        h: reach(0, -1) + reach(0, 1) + 1,
        inside: r.left >= box.left - 0.5 && r.right <= box.right + 0.5,
      }
    })
    return {
      lines: lines.sort((a, b) => a.mid - b.mid).map((l) => l.words.join(' | ')),
      buttons,
      overflow: bar.scrollWidth - bar.clientWidth,
      height: Math.round(box.height),
    }
  })
}

for (const [width, theme] of [
  ['1440', 'light'],
  ['390', 'light'],
  ['360', 'light'],
  ['1440', 'dark'],
] as const) {
  test(`SL P4: at ${width} (${theme}) a mixed selection is three lines, one group per kind`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, theme)
    await open(page)
    const set = await wholeSet(page)
    await selectAll(page, t)
    await expect(page.getByTestId('bulk-count')).toBeVisible()
    await shot(page, `mixed-${width}-${theme}`)
    const bar = await barFacts(page)
    console.log(`measured mixed ${width}: ${JSON.stringify(bar)}`)
    const suggestions = `${set.queue} suggestion${set.queue === 1 ? '' : 's'}`
    const defects = `${set.open + set.closed} defect${set.open + set.closed === 1 ? '' : 's'}`
    expect.soft(bar.lines, 'three lines: the total, then one group per kind').toEqual([
      `${t.touch ? 'All shown | ' : ''}${set.queue + set.open + set.closed} selected${t.touch ? ' | Done' : ''} | Clear`,
      `${suggestions} | Confirm | Dismiss`,
      `${defects} | Keep only defects`,
    ])
    expect.soft(bar.buttons.map((b) => b.name), 'the verbs carry the number').toEqual(
      expect.arrayContaining([`Confirm ${suggestions}`, `Dismiss ${suggestions}`, 'Keep only defects']),
    )
    expect.soft(bar.overflow, 'no overflow').toBeLessThanOrEqual(0)
    for (const b of bar.buttons) {
      expect.soft(b.inside, `${b.word}: inside the bar`).toBe(true)
      if (t.touch) {
        expect.soft(b.w, `${b.word}: a tap lands across 44px`).toBeGreaterThanOrEqual(44)
        expect.soft(b.h, `${b.word}: a tap lands down 44px`).toBeGreaterThanOrEqual(44)
      }
    }
    await axeQuiet(page, '[data-testid="bulk-bar"]', `mixed ${width} ${theme}`)
    await context.close()
  })
}

async function axeQuiet(page: Page, include: string, cell: string): Promise<void> {
  const results = await new AxeBuilder({ page }).include(include).analyze()
  console.log(`axe ${cell}: ${results.violations.length} violations, ${results.passes.length} passes`)
  expect.soft(
    results.violations.map((v) => `${v.impact} ${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`),
    `${cell}: axe`,
  ).toEqual([])
}

const REFUSED = `?filter=${encodeURIComponent('status==nope')}`
const NO_LIST = 'No list for this filter'

/** what a refused filter leaves standing */
async function expectRefused(page: Page, where: string): Promise<void> {
  await expect.soft(page.getByTestId('filter-error'), `${where}: the line`).toBeVisible(SOON)
  await expect.soft(page.getByText(NO_LIST), `${where}: the rows' place`).toBeVisible(SOON)
  await expect.soft(page.getByText('It returns when the filter can be read.'), `${where}: when it returns`).toBeVisible(SOON)
  await expect.soft(page.getByTestId('registry-list'), `${where}: no row`).toHaveCount(0, SOON)
  await expect.soft(page.getByText('No defects match this filter'), `${where}: no claim about the list`).toHaveCount(0, SOON)
  await expect.soft(page.getByText('No defects yet'), `${where}: no claim about the project`).toHaveCount(0, SOON)
  await expect.soft(page.getByTestId('registry-clear-filters'), `${where}: no second clear`).toHaveCount(0, SOON)
  await expect.soft(page.getByTestId('bulk-all'), `${where}: no select all`).toHaveCount(0, SOON)
}

/** the whole-set numbers under a refusal: the head, the chips, the Overview */
async function expectCounts(page: Page, t: Tier, set: Awaited<ReturnType<typeof wholeSet>>, where: string): Promise<void> {
  await expect.soft(page.getByTestId('tor-pane-header-count').first(), `${where}: the head`).toContainText(`${set.all} defect`, SOON)
  const chips = page.getByTestId('registry-chips')
  for (const [name, n] of [['total', set.all], ['open', set.open], ['queue', set.queue]] as const) {
    await expect.soft(chips.getByTestId(`status-${name}`), `${where}: the ${name} chip`).toContainText(String(n), SOON)
  }
  if (t.width < 1024) await page.getByTestId('registry-overview-btn').click()
  const overview = page.getByTestId('defects-overview').first()
  await expect.soft(overview, `${where}: the Overview`).toBeVisible(SOON)
  await expect.soft(overview.getByTestId('ov-open'), `${where}: open`).toContainText(String(set.open), SOON)
  await expect.soft(overview.getByTestId('ov-queue'), `${where}: suggested`).toContainText(String(set.queue), SOON)
  await expect.soft(overview.getByTestId('ov-oldest'), `${where}: no oldest open`).toHaveCount(0, SOON)
  await expect.soft(overview.locator('.ov-latest, .ov-plot'), `${where}: no plot, no latest list`).toHaveCount(0, SOON)
  if (t.width < 1024) {
    await page.keyboard.press('Escape')
    await expect.soft(page.getByTestId('defects-overview')).toHaveCount(0, SOON)
  }
}

for (const [width, theme] of [
  ['1440', 'light'],
  ['390', 'light'],
  ['1440', 'dark'],
] as const) {
  test(`SL P8: at ${width} (${theme}) a refused filter in the address has no list and no false number`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, theme)
    await page.goto(`/projects/demo/defects${REFUSED}`)
    await appReady(page)
    await expect(page.getByTestId('filter-error')).toBeVisible()
    await expect(page.getByTestId('registry-chips')).toBeVisible()
    await shot(page, `refused-address-${width}-${theme}`)
    const set = await wholeSet(page)
    await expectRefused(page, `address ${width}`)
    await axeQuiet(page, '[data-testid="defect-lane-empty"], [data-testid="filter-error"]', `refused ${width} ${theme}`)
    await expectCounts(page, t, set, `address ${width}`)
    await context.close()
  })

  test(`SL P9: at ${width} (${theme}) a refused filter typed over the list takes the rows, and stands until the next answer`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, theme)
    await open(page, '?group_by=status')
    const rows = page.locator('[data-testid="registry-list"] [role="treeitem"][data-row-id]')
    const shown = await rows.count()
    if (t.width < 1024) await page.getByTestId('registry-select').click()
    if (t.width >= 1024) {
      // an open detail beside the list: it stays, its pager without a number
      await rows.first().locator('.dopen').click()
      await expect(page.getByTestId('defect-pager-pos').first()).toBeVisible()
    }
    // the box's label is the target (the box shows over the state glyph)
    await rows.nth(1).hover()
    await rows.nth(1).locator('label.tor-hit').click()
    await expect(page.getByTestId('bulk-count')).toBeVisible()
    const field = page.locator('.rl-filterbar [data-testid="filter-input"]')
    const typed = async (text: string) => {
      const input = field
      await input.focus()
      await input.fill(text)
      await input.press('Enter')
    }
    const answered = page.waitForResponse((r) => r.status() === 400)
    await typed('status==nope')
    await answered
    await expect(page.getByTestId('filter-error')).toBeVisible()
    await field.blur()
    await shot(page, `refused-typed-${width}-${theme}`)
    await expectRefused(page, `typed ${width}`)
    await expect.soft(page.getByTestId('bulk-bar').getByTestId('bulk-all'), 'no select all in the bar').toHaveCount(0, SOON)
    await expect.soft(page.locator('input[type="checkbox"]:checked'), 'nothing stays selected').toHaveCount(0, SOON)
    await expect.soft(page.getByTestId('tor-pane-header-count').first(), 'no group scope').not.toContainText('group', SOON)
    // dropped letters would select nothing too: the bar rests first
    await filterAtRest(page)
    await page.keyboard.press('j')
    await page.keyboard.press('x')
    await expect.soft(page.getByText(/^[1-9]\d* selected$/), '`j` then `x` selects nothing').toHaveCount(0, SOON)
    if (t.width >= 1024) {
      await expect.soft(page.getByTestId('defect-right'), 'the open detail stays').toBeVisible(SOON)
      await expect.soft(page.getByTestId('defect-pager-pos').first(), 'its pager shows no number').toHaveText('', SOON)
    }

    // the next read is held: the refusal stands until it answers
    let release: () => void = () => {}
    const hold = () => new Promise<void>((r) => (release = r))
    let gate = hold()
    await page.route(readOf('defects', 'open'), async (route) => {
      await gate
      await route.continue()
    })
    const asked = page.waitForRequest((r) => r.url().includes('alsonope'))
    await typed('status==alsonope')
    await asked
    await expect.soft(page.getByText(NO_LIST), 'from one refused text to the next: R4 until the answer').toBeVisible(SOON)
    await expect.soft(page.getByText('No defects match this filter'), 'never the filtered miss between').toHaveCount(0, SOON)
    const second = page.waitForResponse((r) => r.status() === 400 && r.url().includes('alsonope'))
    release()
    await second
    await expect(page.getByTestId('filter-error')).toBeVisible()
    gate = hold()
    const cleared = page.waitForRequest((r) => r.url().includes('/defects?') && !r.url().includes('filter=') && r.url().includes('limit=30'))
    await page.getByTestId('filter-error').getByRole('button', { name: 'Clear filter' }).click()
    await cleared
    await expect.soft(page.getByText(NO_LIST), 'after Clear filter: R4 until the answer').toBeVisible(SOON)
    await expect.soft(page.getByText(/No defects (match this filter|yet)/), 'never a claim between').toHaveCount(0, SOON)
    release()
    await expect(rows.first()).toBeVisible()
    await expect.soft(rows, 'the rows return, grouping kept').toHaveCount(shown, SOON)
    await expect.soft(page.getByTestId('tor-pane-header-count').first()).toContainText('group', SOON)
    await context.close()
  })
}

for (const width of ['1440', '390'] as const) {
  test(`SL P10: at ${width} the report's Defects tab reads the refusal's words`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, 'light')
    const runs = await page.request.get(`${API}/testruns?limit=50`)
    const run = ((await runs.json()) as { data: { id: string; title: string }[] }).data.find((r) => r.title === 'Nightly regression #1')!
    await page.goto(`/projects/demo/testruns/${run.id}/report#tab=defects`)
    await appReady(page)
    await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
    const input = page.locator('.rl-filterbar [data-testid="filter-input"]')
    const answered = page.waitForResponse((r) => r.status() === 400)
    await input.focus()
    await input.fill('status==nope')
    await input.press('Enter')
    await answered
    await expect(page.getByTestId('filter-error')).toBeVisible()
    await input.blur()
    await shot(page, `refused-report-${width}-light`)
    await expectRefused(page, `report ${width}`)
    await context.close()
  })

  test(`SL P12: at ${width} Custom patterns leaves the list at zero; the menu opens it and takes the focus back`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, 'light')
    // the section's read starts with the page's own, never after its rows
    let patternReads = 0
    page.on('request', (r) => {
      if (new URL(r.url()).pathname === `${API}/custom-patterns`) patternReads++
    })
    let release: () => void = () => {}
    const gate = new Promise<void>((r) => (release = r))
    await page.route(readOf('defects', 'open'), async (route) => {
      await gate
      await route.continue()
    })
    await page.goto('/projects/demo/defects')
    await expect.poll(() => patternReads, { message: 'sent before the rows answered', ...SOON }).toBe(1).catch(() => {})
    expect.soft(patternReads, 'sent before the rows answered').toBe(1)
    release()
    await appReady(page)
    await expect(page.locator('[data-testid="registry-list"] [role="treeitem"]').first()).toBeVisible()
    expect.soft(patternReads, 'and sent once').toBe(1)
    const section = page.getByTestId('custom-patterns-section')
    await expect.soft(section, 'nothing stands above the rows at zero').toHaveCount(0, SOON)
    await page.getByTestId('registry-menu').click()
    const item = page.getByRole('menuitem', { name: 'Custom patterns' })
    const inMenu = (await item.count()) === 1
    expect.soft(inMenu, 'the menu holds the item').toBe(true)
    if (inMenu) await item.click()
    else {
      await page.keyboard.press('Escape')
      await page.getByTestId('custom-patterns-toggle').click()
    }
    await expect(page.getByTestId('custom-patterns-empty')).toBeVisible()
    await shot(page, `patterns-opened-${width}-light`)
    await axeQuiet(page, '[data-testid="custom-patterns-section"]', `patterns ${width}`)
    if (inMenu) {
      const toggle = page.getByTestId('custom-patterns-toggle')
      await expect.soft(toggle, 'the toggle holds the focus').toBeFocused(SOON)
      await expect.soft(toggle).toHaveAttribute('aria-expanded', 'true', SOON)
      await toggle.click()
      await expect.soft(section, 'closed, it leaves').toHaveCount(0, SOON)
      await expect.soft(page.getByTestId('registry-menu'), 'focus lands on the menu').toBeFocused(SOON)
    }
    await context.close()
  })

  test(`SL P14: at ${width} a defect without failures says it once`, async ({ browser }) => {
    const t = tier(width)
    const { context, page } = await at(browser, t, 'light')
    const res = await page.request.get(`${API}/defects?limit=30&state=open`)
    const defect = ((await res.json()) as { data: { id: string; title: string }[] }).data.find((d) => d.title.startsWith('journey-new-defect'))!
    const timeline = page.waitForResponse((r) => r.url().includes(`/defects/${defect.id}/timeline`))
    await page.goto(`/projects/demo/defects/${defect.id}`)
    await appReady(page)
    await timeline
    await expect(page.getByTestId('overview-provenance').or(page.getByTestId('overview-failures'))).toBeVisible()
    await expect(page.getByText(/Loading the/)).toHaveCount(0)
    await shot(page, `no-failures-${width}-light`)
    await expect.soft(page.getByText('No failures kept for this defect yet.'), 'one line').toBeVisible(SOON)
    // the Overview's own words: the disabled "Test runs" tab keeps its
    // reason, which is the tab law's and not one of the three sections
    await expect.soft(page.getByTestId('detail-tab-panel-overview').getByText(/No retained|No recent runs/), 'never three times').toHaveCount(0, SOON)
    await context.close()
  })
}
