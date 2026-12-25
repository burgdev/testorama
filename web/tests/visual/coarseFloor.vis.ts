/**
 * THE COARSE-FLOOR CELL (fix-a11y-floors-and-popovers, design 5 + design 8
 * P16; R6 to R8; its measure re-cut by fix-a11y-leftovers, D-F): 390 with
 * touch on, so `(pointer: coarse)` matches — every control of design 5's
 * table measures a hit area of at least 44px tall (44 wide too where R8
 * names it: an icon-only square trigger), and a REAL tap on the extended
 * area of one control per surface activates it.
 *
 * THE MEASURE (A HIT AREA IS MEASURED WHERE A TAP LANDS): `sweepOf` walks
 * out from the control's centre, 1px at a time (four walks, capped at 80)
 * while `document.elementFromPoint` still resolves inside the control,
 * after scrolling it to the viewport's centre; never the pseudo-element's
 * computed inset (the first cut's `hitOf` read 44 where an ancestor's
 * `overflow: hidden` or a later sibling's band cut the tap to 26). The
 * walks come back to the taps: a tap sits 1px inside the swept edge. The
 * cell proves its own measure in the same run: one Milestones control
 * clipped at runtime reads below the floor, its upper band's tap leaves
 * the control alone, and the restored control reads the floor again. THE
 * ON-SCREEN FILTER IS READ BEFORE THE SCROLL, and the report's head is
 * measured BEFORE the tree rows (their centring scroll folds the head).
 *
 * | Surface | Controls | The tap |
 * |---|---|---|
 * | Milestones | Re-derive, Show archived, New milestone (the .tor-hit band) | Show archived's band toggles it |
 * | Cases | every status chip | Failed's band toggles it |
 * | Board | More and Filter | Filter's band opens the ad hoc popover |
 * | Shell crumb | the root link at the compact tier (icon-only: 44 wide too) | measured |
 * | Report head | Zen and Report menu (icon-only), the milestone control, the run switcher, every status chip, the back and Overview verbs | Report menu's band opens it; Failed's band toggles |
 * | Report tree | every row: the row's own box (R6) | measured |
 * | Solo widget page | the back link (`.bw-back`, R7.2): the band by the sweep too (a clipping bar is the F5 class) | a tap BELOW its box (the .tor-hit band) returns to the board with `focus=` |
 * | Traceback viewer | copy/download/fullscreen/syntax (the package's own button draws the extension, R7: 44×44), Wrap; the error block's three | a tap BESIDE the block's download button downloads; the button still paints 24×24 |
 * | Defects registry (fix-journey-preexisting-reds, D-B) | the filter bar's add, save, expand and syntax-help actions (icon-only: 44 wide by the coarse rule's own box, R8's general law) | the help action's left edge opens the syntax help; Escape closes it |
 *
 * Runs in the visual tier (`just visual`) against the seeded journey
 * server; the surfaces are the review's (the full UI review of
 * 2026-12-07, A11Y-2 and DEF-5's viewer half).
 */
import { test, expect, type Browser, type Page } from '@playwright/test'
import { BASE, ensureMobileBoard, frozenNow, prepareView } from './helpers'

const VW = 390
const VH = 844

interface Sweep {
  /** the control's box, read BEFORE the scroll */
  box: { x: number; y: number; width: number; height: number; bottom: number; top: number }
  onScreen: boolean
  /** the walks' reach from the centre (px), and the centre itself, AFTER the scroll */
  walks: { l: number; r: number; u: number; d: number }
  cx: number
  cy: number
  /** the swept hit area */
  w: number
  h: number
  /** the control's box AFTER the scroll (the tap's reference) */
  after: { x: number; y: number; width: number; height: number }
}

/** THE MEASURE: where a tap lands. SELF-CONTAINED: it travels into the
 *  page through evaluate(). The on-screen filter is read from the box
 *  BEFORE the scroll (a scroll can fold the report's head, so a control
 *  that was off-screen is never scrolled to); then the control is
 *  centred (`block: 'center'`: a `nearest` scroll can leave it under a
 *  sticky band and cut the walk) and four walks run out from its centre
 *  while `elementFromPoint` resolves inside it */
function sweepOf(el: Element, vh: number): Sweep {
  const rc0 = el.getBoundingClientRect()
  const box = { x: rc0.x, y: rc0.y, width: rc0.width, height: rc0.height, bottom: rc0.bottom, top: rc0.top }
  const onScreen = rc0.width > 0 && rc0.height > 0 && rc0.bottom > 0 && rc0.top < vh
  const none = { l: 0, r: 0, u: 0, d: 0 }
  if (!onScreen) return { box, onScreen, walks: none, cx: 0, cy: 0, w: 0, h: 0, after: { x: 0, y: 0, width: 0, height: 0 } }
  el.scrollIntoView({ block: 'center', inline: 'nearest' })
  const rc = el.getBoundingClientRect()
  const cx = Math.round(rc.left + rc.width / 2)
  const cy = Math.round(rc.top + rc.height / 2)
  const inside = (x: number, y: number): boolean => {
    const hit = document.elementFromPoint(x, y)
    return !!hit && (hit === el || el.contains(hit))
  }
  const walk = (dx: number, dy: number): number => {
    let n = 0
    while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
    return n
  }
  const after = { x: rc.x, y: rc.y, width: rc.width, height: rc.height }
  if (!inside(cx, cy)) return { box, onScreen, walks: none, cx, cy, w: 0, h: 0, after }
  const walks = { l: walk(-1, 0), r: walk(1, 0), u: walk(0, -1), d: walk(0, 1) }
  return { box, onScreen, walks, cx, cy, w: walks.l + walks.r + 1, h: walks.u + walks.d + 1, after }
}

const sweep = (page: Page, sel: string): Promise<Sweep> => page.locator(sel).first().evaluate(sweepOf, VH)

interface Control {
  sel: string
  /** icon-only (no visible text): 44 wide as well (R8) */
  iconOnly?: boolean
  /** every match must clear the floor (a chip row); off-screen matches of a long list are not this cell's */
  all?: boolean
}

/** every control is swept, the failures name the control */
async function floorOf(page: Page, surface: string, controls: Control[]): Promise<string[]> {
  const failures: string[] = []
  for (const c of controls) {
    const loc = page.locator(c.sel)
    if ((await loc.count()) === 0) {
      failures.push(`${surface}: ${c.sel} renders not at all`)
      continue
    }
    for (const t of c.all ? await loc.all() : [loc.first()]) {
      const hit = await t.evaluate(sweepOf, VH)
      if (!hit.onScreen) continue // off-screen rows of a long list are not this cell's
      const label = ((await t.getAttribute('aria-label')) || (await t.textContent()) || c.sel).trim().replace(/\s+/g, ' ').slice(0, 40)
      const got = `${hit.w}×${hit.h}`
      if (hit.h < 44 || (c.iconOnly && hit.w < 44)) {
        failures.push(`${surface}: "${label}" (${c.sel}) sweeps ${got}, needs ${c.iconOnly ? '44×44' : '44 tall'}`)
      }
    }
  }
  return failures
}

/** the tap point 1px INSIDE the swept edge: `above` the box's top edge
 *  (the .tor-hit band), `below` its bottom edge, `right` of its right
 *  edge (the viewer buttons' sideways reach). The topmost element there
 *  must be the control itself — a wrapper or a neighbour taking the
 *  point is the failure the computed style cannot see */
async function tapPoint(page: Page, sel: string, where: 'above' | 'below' | 'right'): Promise<{ x: number; y: number }> {
  const sw = await sweep(page, sel)
  const { walks, cx, cy, after } = sw
  const reach =
    where === 'above' ? after.y - (cy - walks.u)
    : where === 'below' ? cy + walks.d - (after.y + after.height)
    : cx + walks.r - (after.x + after.width)
  expect(reach, `${sel}: the swept hit area extends ${where} the box`).toBeGreaterThanOrEqual(4)
  const x = where === 'right' ? cx + walks.r - 1 : cx
  const y = where === 'above' ? cy - walks.u + 1 : where === 'below' ? cy + walks.d - 1 : cy
  const top = await page.evaluate(
    ({ x, y, sel }) => {
      const e = document.elementFromPoint(x, y)
      return e ? { isControl: !!e.closest(sel), tag: e.tagName, cls: String((e as HTMLElement).className).slice(0, 60) } : null
    },
    { x, y, sel },
  )
  expect(top, `${sel}: something is at the tap point`).not.toBeNull()
  expect(top!.isControl, `${sel}: the topmost element at the swept edge is the control (found ${top!.tag}.${top!.cls})`).toBe(true)
  return { x, y }
}

const toggleBand = async (page: Page, sel: string, where: 'above' | 'below' = 'below'): Promise<void> => {
  const before = await page.locator(sel).first().getAttribute('aria-pressed')
  const p = await tapPoint(page, sel, where)
  await page.touchscreen.tap(p.x, p.y)
  await expect(page.locator(sel).first(), `${sel}: the band's tap toggled it`).not.toHaveAttribute('aria-pressed', before!)
}

test.describe.serial('the coarse floor at 390 with touch (fix-a11y-floors-and-popovers, P16)', () => {
  test('every control of design 5\'s table measures a hit area of at least 44 (44 wide where icon-only), and a tap on one extended area per surface activates it', async ({ browser }) => {
    const now = await frozenNow()
    const list = await fetch(`${BASE}/api/v1/projects/demo/testruns?limit=100&show=hidden`)
    const body = (await list.json()) as { data?: { id: string; externalRef?: string }[] }
    const run = body.data?.find((r) => r.externalRef === 'ci-nightly#1')
    expect(run, 'ci-nightly#1 seeded').toBeTruthy()
    const board = await ensureMobileBoard()
    // the journey's v3 anatomy run: ONE failed result with a 40-line trace
    // (the detail's error block and the traceback viewer carry their verbs)
    const v3 = body.data?.find((r) => r.externalRef === 'journey-v3#1')
    expect(v3, 'journey-v3#1 seeded').toBeTruthy()
    const failedRes = await fetch(`${BASE}/api/v1/projects/demo/testruns/${v3!.id}/results?filter=status==failed&limit=20`)
    const failedBody = (await failedRes.json()) as { data?: { id: string; name?: string }[] }
    expect(failedBody.data?.length, 'journey-v3#1 carries a failed result').toBeGreaterThan(0)
    const failed = failedBody.data![0]!.id
    const v3Report = `/projects/demo/testruns/${v3!.id}/report`
    const report = `/projects/demo/testruns/${run!.id}/report`

    const context = await browser.newContext({ baseURL: BASE, viewport: { width: VW, height: VH }, hasTouch: true, isMobile: true })
    const page = await context.newPage()
    await page.goto(`${BASE}/projects`)
    expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the cell\'s context is a coarse pointer').toBe(true)

    const failures: string[] = []

    // ── Milestones: the header's three actions ──────────────────────────
    await prepareView(page, 'light', '/projects/demo/milestones', 'milestones-table', now)
    failures.push(...(await floorOf(page, 'Milestones', [
      { sel: '[data-testid="rederive-toggle"]' },
      { sel: '[data-testid="milestones-show-archived"]' },
      { sel: '[data-testid="milestone-create-toggle"]' },
    ])))
    await toggleBand(page, '[data-testid="milestones-show-archived"]')

    // ── THE SELF-CHECK: the measure sees a clip ─────────────────────────
    // the first Milestones control's parent clipped at runtime (overflow:
    // hidden at the control's own height) cuts its bands: the sweep reads
    // it below the floor, a tap 1px inside the would-be square's upper
    // edge (the centre, 21px up) leaves it alone, and the restored
    // control reads the floor again. Read through floorOf, the cell's own
    // measure: a computed-inset reading (the first cut's hitOf) would
    // read 44 here and fail this check
    {
      const sel = '[data-testid="rederive-toggle"]'
      const ctl = page.locator(sel).first()
      expect(await floorOf(page, 'Milestones (self-check, unclipped)', [{ sel }]), 'the unclipped control reads the floor').toEqual([])
      const before = await ctl.getAttribute('aria-expanded')
      await ctl.evaluate((e) => {
        const par = e.parentElement as HTMLElement
        par.dataset.clipSelfCheck = `${par.style.overflow}|${par.style.height}`
        par.style.overflow = 'hidden'
        par.style.height = `${e.getBoundingClientRect().height}px`
      })
      expect(await floorOf(page, 'Milestones (self-check, clipped)', [{ sel }]), 'the clipped control reads BELOW the floor: the measure sees a clip').toHaveLength(1)
      const c = await sweep(page, sel)
      await page.touchscreen.tap(c.cx, c.cy - 21)
      await page.waitForTimeout(250)
      expect(await ctl.getAttribute('aria-expanded'), 'a tap at the clipped square\'s upper edge leaves the control alone').toBe(before)
      await ctl.evaluate((e) => {
        const par = e.parentElement as HTMLElement
        const [o, h] = (par.dataset.clipSelfCheck ?? '|').split('|')
        par.style.overflow = o ?? ''
        par.style.height = h ?? ''
        delete par.dataset.clipSelfCheck
      })
      expect(await floorOf(page, 'Milestones (self-check, restored)', [{ sel }]), 'the restored control reads the floor again').toEqual([])
    }

    // ── Cases: the status chips (the scroller owns the reach) ───────────
    await prepareView(page, 'light', '/projects/demo/testcases', 'cases-list', now)
    failures.push(...(await floorOf(page, 'Cases status chips', [{ sel: '[data-testid^="case-status-"]', all: true }])))
    await toggleBand(page, '[data-testid="case-status-failed"]')

    // ── the board: More and Filter ──────────────────────────────────────
    await prepareView(page, 'light', `/spaces/general/projects/mobile/dashboards/${board}`, 'board-filter-bar', now)
    failures.push(...(await floorOf(page, 'Board', [
      { sel: '[data-testid="dashboard-more-trigger"]' },
      { sel: '[data-testid="filter-adhoc-trigger"]' },
    ])))
    {
      const p = await tapPoint(page, '[data-testid="filter-adhoc-trigger"]', 'below')
      await page.touchscreen.tap(p.x, p.y)
      await expect(page.getByTestId('filter-adhoc-builder'), 'the Filter band\'s tap opened the ad hoc popover').toBeVisible()
      await page.keyboard.press('Escape')
      await page.waitForTimeout(250)
    }

    // ── the Defects registry: the filter bar's icon-only actions ──────────
    // (fix-journey-preexisting-reds, D-B: the icon-only rule is GENERAL —
    // STYLEGUIDE "A11y floors", the first site outside design 5's table). The
    // + and the two actions wear .tor-hit, whose band reaches up and down
    // only: without TorFilter.vue's coarse rule they sweep 24×44 on a phone
    // (the mutant that drops the rule reds this row naming the three); with
    // it their own box stands 44 wide and the sweep reads 44×44. Save and
    // Expand stand only with an applied filter (openspec
    // simplify-filter-field, R7), so the registry is opened under one
    await prepareView(page, 'light', '/projects/demo/defects?filter=status%3D%3Dnew', 'defect-list', now)
    failures.push(...(await floorOf(page, 'Defects registry (the filter bar)', [
      { sel: '[data-testid="filter-add"]', iconOnly: true },
      { sel: '[data-testid="filter-save"]', iconOnly: true },
      { sel: '[data-testid="filter-expand"]', iconOnly: true },
    ])))
    {
      // the syntax help is the picker's foot verb (R7): a text control, 44
      // tall by its own box; a REAL tap 1px inside its LEFT edge opens the
      // help, and Escape closes it
      const add = await tapPoint(page, '[data-testid="filter-add"]', 'below')
      await page.touchscreen.tap(add.x, add.y)
      const sel = '[data-testid="filter-picker-help"]'
      await expect(page.locator(sel), 'the picker\'s foot shows the syntax verb').toBeVisible()
      await page.waitForTimeout(250)
      failures.push(...(await floorOf(page, 'Defects registry (the picker\'s foot)', [{ sel }])))
      const sw = await sweep(page, sel)
      const x = sw.cx - sw.walks.l + 1
      const top = await page.evaluate(
        ({ x, y, sel }) => {
          const e = document.elementFromPoint(x, y)
          return e ? { isControl: !!e.closest(sel), tag: e.tagName } : null
        },
        { x, y: sw.cy, sel },
      )
      expect(top, `${sel}: something is at the tap point`).not.toBeNull()
      expect(top!.isControl, `${sel}: the topmost element 1px inside the swept left edge is the control (found ${top!.tag})`).toBe(true)
      await page.touchscreen.tap(x, sw.cy)
      await expect(page.getByTestId('filter-help-dialog'), 'the syntax verb\'s left-edge tap opened the syntax help').toBeVisible()
      await page.keyboard.press('Escape')
      await expect(page.getByTestId('filter-help-dialog'), 'Escape closed the syntax help').toBeHidden()
      await page.waitForTimeout(250)
    }

    // ── the shell crumb's root at the compact tier (icon-only) ──────────
    failures.push(...(await floorOf(page, 'Shell crumb', [{ sel: '.crumb.root', iconOnly: true }])))

    // ── the report: the head, the run switcher, the status chips, the tree ──
    await prepareView(page, 'light', report, 'testrun-report', now)
    failures.push(...(await floorOf(page, 'Report head', [
      { sel: '[data-testid="report-zen"]', iconOnly: true },
      { sel: '[data-testid="report-menu"]', iconOnly: true },
      { sel: '[data-testid="milestone-trigger"]' },
      { sel: '[data-testid="run-switcher"]' },
      { sel: '[data-testid^="status-"]', all: true },
      // the back and Overview verbs: the head's room (fix-a11y-leftovers D-R)
      // never moves a cut onto them
      { sel: '.rp-panehead .tor-pane-header-verb', all: true },
    ])))
    {
      // the Report menu's band below its box opens it
      const p = await tapPoint(page, '[data-testid="report-menu"]', 'below')
      await page.touchscreen.tap(p.x, p.y)
      await expect(page.getByTestId('report-menu'), 'the Report menu band\'s tap opened it').toHaveAttribute('aria-expanded', 'true')
      await page.keyboard.press('Escape')
      await page.waitForTimeout(250)
      // the chip's UPPER band: the sweep reads these chips short below (the
      // compact Arrange cluster's band takes their lower one before item 5's
      // room, a finding of the scratch probe, never a designed tap), so the
      // edge tap is taken above, where the chip keeps its band
      await toggleBand(page, '[data-testid="status-failed"]', 'above')
      // the tree LAST: the row's OWN box is the target (R6), every on-screen
      // row, read BEFORE the sweep's centring scroll (which folds the head)
      const rows = page.locator('.tree-rows .trow')
      const count = await rows.count()
      expect(count, 'the tree renders rows').toBeGreaterThan(0)
      const onScreen: number[] = []
      for (let i = 0; i < count; i++) {
        const r = await rows.nth(i).evaluate((e, vh) => {
          const b = e.getBoundingClientRect()
          return b.bottom > 0 && b.top < vh
        }, VH)
        if (r) onScreen.push(i)
      }
      expect(onScreen.length, 'the tree has rows on screen').toBeGreaterThan(0)
      for (const i of onScreen) {
        const sw = await rows.nth(i).evaluate(sweepOf, VH)
        // a later row's centring scroll can move THIS row off-screen; the
        // sweep then returns h 0 — a false "sweeps 0 tall" (the sonnet
        // review's S2, latent), so an off-screen row is skipped, not failed
        if (!sw.onScreen) continue
        if (sw.h < 44) {
          failures.push(`Report tree: a row sweeps ${sw.h} tall, needs 44 (the row box itself, R6)`)
          break
        }
      }
    }

    // ── the traceback viewer: a failed result's detail ──────────────────
    await prepareView(page, 'light', `${v3Report}#${failed}`, 'testrun-report', now)
    await expect(page.getByTestId('composed-error-block'), 'the failed result carries an error block with a trace').toBeVisible({ timeout: 15_000 })
    failures.push(...(await floorOf(page, 'Traceback viewer', [
      { sel: '.tbv-strip-actions .tbv-hit', iconOnly: true, all: true },
      { sel: 'button.tgl[data-testid$="-wrap"]' },
      { sel: '[data-testid="err-download"] .tbv-hit', iconOnly: true },
      { sel: '[data-testid="err-fullscreen"] .tbv-hit', iconOnly: true },
    ])))
    {
      // R7: a tap BESIDE the block's download button (its own sideways
      // reach) downloads — on the island's wrapper it would miss
      // measured BEFORE the tap: the vendored button's pressed state scales it a hair
      const painted = await page.locator('[data-testid="err-download"] .tbv-hit').first().evaluate((e) => {
        const r = e.getBoundingClientRect()
        return `${Math.round(r.width)}×${Math.round(r.height)}`
      })
      expect(painted, 'the vendored button keeps its 24px visual').toBe('24×24')
      const p = await tapPoint(page, '[data-testid="err-download"] .tbv-hit', 'right')
      const download = page.waitForEvent('download', { timeout: 10_000 })
      await page.touchscreen.tap(p.x, p.y)
      await download
    }

    // ── the solo widget page's back link (improve-dashboards-2 F-OP-2) ──
    {
      const doc = (await fetch(`${BASE}/api/v1/projects/mobile/dashboards/${board}`).then((r) => r.json())) as { data?: { doc?: { widgets?: { id: string }[] } } }
      const wid = doc.data?.doc?.widgets?.[0]?.id
      expect(wid, 'the seeded board carries a widget').toBeTruthy()
      await prepareView(page, 'light', `/spaces/general/projects/mobile/dashboards/${board}/widgets/${wid}`, 'board-widget-back', now)
      failures.push(...(await floorOf(page, 'Solo widget page', [{ sel: '[data-testid="board-widget-back"]' }])))
      // MEASURED, never read off a style (the lane law): the sweep sees the
      // clip the computed inset hides — the title bar's overflow ate 9px of
      // the band while hitOf read 44 (the F5 class)
      const swept = await hitBox(page, '[data-testid="board-widget-back"]')
      if (swept.h < 44) failures.push(`Solo widget page: the back link ([data-testid="board-widget-back"]) SWEEPS ${swept.h} tall, needs 44 tall (a clipping ancestor eats the inset)`)
      const p = await tapPoint(page, '[data-testid="board-widget-back"]', 'below')
      await page.touchscreen.tap(p.x, p.y)
      await expect(page, 'the back link band\'s tap returned to the board').toHaveURL(/focus=/)
    }

    expect(failures, `the 44px coarse floor (390, touch):\n${failures.join('\n')}`).toEqual([])
    await context.close()
  })
})

/**
 * THE NVG CELL — the runs list slice (add-no-value-groups' F2, re-cut
 * whole by the fix-forward fix-no-value-groups-floor-and-legend's D2):
 * 390 with touch on, so `(pointer: coarse)` matches — the grouped heads'
 * tap targets MEASURE their hit areas the only honest way, where a tap
 * lands: the `hitBox` sweep walks out from each control's centre while
 * `elementFromPoint` still resolves inside it, at least 44 by 44 — for
 * BOTH controls of the no value head (the disclosure toggle, the narrow
 * link) AND one VALUED head's toggle, the same coarse block serving
 * every head. A computed size fools no measure here: the compact head
 * sits in TorListRow's title part whose overflow: hidden clips
 * `.tor-hit`'s 44px inset down to 26px while the computed inset still
 * reads 44 (the landed change's F5 defect, the lesson line in
 * lane-worker). The floor lives in the controls' OWN boxes (the
 * surface's coarse rule sets min-width AND min-height), so the walk
 * reads the box. Two REAL taps close the cell: 1px inside the TOP edge
 * of the toggle's centred 44 by 44 square flips `aria-expanded`, 1px
 * inside the BOTTOM edge of the link's centred square puts the OR
 * predicate in the URL — the square centred on the control's centre
 * whatever its own box, so under the P1 mutant (the min-height removed)
 * the taps land off the control and red the cell.
 *
 * PROVENANCE (the landing's fold): fix-a11y-floors-and-popovers owns
 * this file on the landed tree with its own table of surfaces; this
 * branch predates that landing, so the NVG cell rides here under the
 * same name. The landing folds both describes into one file. That
 * cell's own `hitOf` reading (the pseudo's computed inset) is ITS
 * queued re-cut (fix-coarse-floor-probe-taps), untouched here.
 *
 * Runs in the visual tier (`just visual`) against the seeded journey
 * server; read-only on the shared seed.
 */

/** the head row of the no value group: its key is the reserved empty
 *  string on `data-group` (P12's raw-key law), in both tiers' templates */
const head = (sel: string): string => `[data-group=""] ${sel}`

async function phone(browser: Browser): Promise<Page> {
  const context = await browser.newContext({ baseURL: BASE, viewport: { width: VW, height: VH }, hasTouch: true, isMobile: true })
  return context.newPage()
}

/** the floors journey's hitBox sweep, COPIED verbatim from
 *  web/tests/journey/ds-runs-floors.e2e.ts (never imported from a
 *  journey module): from the control's centre, 1px each way while
 *  elementFromPoint stays inside the control. The hit area is where a
 *  tap lands, never a pseudo-element's computed size — a clipping
 *  ancestor clips the hit and leaves the computed style unchanged. */
async function hitBox(page: Page, sel: string): Promise<{ w: number; h: number; sel: string }> {
  return page.evaluate((s) => {
    const el = document.querySelector<HTMLElement>(s)
    if (!el) return { w: -1, h: -1, sel: s }
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    const r = el.getBoundingClientRect()
    const cx = Math.round(r.left + r.width / 2)
    const cy = Math.round(r.top + r.height / 2)
    const inside = (x: number, y: number) => {
      const hit = document.elementFromPoint(x, y)
      return !!hit && (hit === el || el.contains(hit))
    }
    const walk = (dx: number, dy: number) => {
      let n = 0
      while (n < 80 && inside(cx + dx * (n + 1), cy + dy * (n + 1))) n++
      return n
    }
    if (!inside(cx, cy)) return { w: 0, h: 0, sel: s }
    return { w: walk(-1, 0) + walk(1, 0) + 1, h: walk(0, -1) + walk(0, 1) + 1, sel: s }
  }, sel)
}

/** the control's centre in viewport coordinates, read AFTER the
 *  scrollIntoView: the anchor of its centred 44 by 44 square, whatever
 *  its own box measures */
async function centreOf(page: Page, sel: string): Promise<{ x: number; y: number }> {
  return page.evaluate((s) => {
    const el = document.querySelector<HTMLElement>(s)
    if (!el) throw new Error(`${s} renders not at all`)
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    const r = el.getBoundingClientRect()
    return { x: Math.round(r.left + r.width / 2), y: Math.round(r.top + r.height / 2) }
  }, sel)
}

test('add-no-value-groups (F5, the fix-forward): at 390 on a touch screen the grouped heads\' controls measure 44 by 44 by the hitBox sweep, and taps at the edges of their centred squares activate them', async ({ browser }) => {
  const page = await phone(browser)
  // the journey seed's run properties (deploy.region) live on two runs
  // only — everything else joins the reserved key, a PROPERTY level, so
  // the head carries the narrow link (P13's law)
  await page.goto(`${BASE}/projects/demo/testruns?group_by=deploy.region`)
  const narrow = page.locator(head('[data-testid^="group-narrow-"]')).first()
  await expect(narrow, 'the no-value head renders its narrow link').toBeVisible()
  expect(await page.evaluate(() => matchMedia('(pointer: coarse)').matches), 'the cell\'s context is a coarse pointer').toBe(true)

  const failures: string[] = []
  // BOTH controls of the no value head, and one VALUED head's toggle:
  // the same coarse block serves every head (the finding's surface was
  // the no value head; the valued heads' toggles wear the same rule)
  const controls: { sel: string; name: string }[] = [
    { sel: head('[data-testid^="group-narrow-"]'), name: 'the no-value head\'s narrow link' },
    { sel: head('[data-testid^="group-toggle-"]'), name: 'the no-value head\'s toggle' },
    { sel: '[data-group]:not([data-group=""]) [data-testid^="group-toggle-"]', name: "a valued head's toggle" },
  ]
  for (const c of controls) {
    const box = await hitBox(page, c.sel)
    if (box.w < 44 || box.h < 44) {
      failures.push(`Runs list: ${c.name} (${c.sel}) walks ${box.w}×${box.h} from the centre, needs 44×44`)
    }
  }
  expect(failures, `the 44px coarse floor on the grouped heads' controls (390, touch):\n${failures.join('\n')}`).toEqual([])

  // a REAL tap 1px inside the top edge of the toggle's CENTRED 44 by 44
  // square expands the group: under the P1 mutant (min-height removed)
  // the point sits above the 26px control, off it, and nothing flips
  {
    const toggle = head('[data-testid^="group-toggle-"]')
    const { x, y } = await centreOf(page, toggle)
    const before = await page.locator(toggle).first().getAttribute('aria-expanded')
    await page.touchscreen.tap(x, y - 21) // the centred square's top edge, 1px inside
    await expect(page.locator(toggle).first(), 'the top-edge tap of the toggle\'s centred square expanded the group').not.toHaveAttribute('aria-expanded', before!)
  }

  // a REAL tap 1px inside the bottom edge of the link's centred square
  // narrows the list: the OR predicate lands in the URL. Read the
  // centre AFTER the toggle's tap (the expansion may reflow the page)
  {
    const link = head('[data-testid^="group-narrow-"]')
    const { x, y } = await centreOf(page, link)
    await page.touchscreen.tap(x, y + 21) // the centred square's bottom edge, 1px inside
    const url = decodeURIComponent(page.url())
    expect(url, 'the bottom-edge tap of the link\'s centred square narrowed the list (the OR predicate in the URL)').toContain('(deploy.region==\'\',deploy.region=isnull=true)')
  }
  await page.context().close()
})
