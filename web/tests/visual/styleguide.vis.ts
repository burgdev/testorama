/**
 * The styleguide sections in the visual suite (add-design-system S2,
 * task 2.13; §8.4's second source): every `/_styleguide` section in
 * BOTH themes, at desktop and at 390px — deterministic by
 * construction (pure fixtures, the theme carried by the ?sg-theme=
 * query, no API, no store), so no clock or seed dependency rides
 * along.
 *
 * The screenshot TARGET is the styleguide section element itself (not
 * the page): the route renders inside the live shell whose nav badges
 * and connection pill follow SSE — element-scoped shots stay
 * deterministic while the shell stays real (the real tokens, the real
 * Naive provider).
 *
 * THE FIT (fix-styleguide-390-frame, design D2 — the SG-2 fix): the
 * shell's `.content` is THE scroll pane and already ends in the page
 * padding; the bottom bar is the shell grid's own row, not an overlay.
 * A section taller than the pane is CLIPPED by the pane, and the
 * element shot's box runs past the pane's bottom, so it captured the
 * bar row and blank pixels at 390, blank pixels at desktop — cut at
 * exactly the pane's height in every image (852px at desktop, about
 * 744 at 390), because Playwright first scrolls the section's top to
 * the pane's top. So the recipe, per section, in BOTH passes: reset the
 * viewport to the pass's size, `prepare`, read the pane's overflow
 * (`scrollHeight − clientHeight`) and grow the viewport HEIGHT by it.
 * The pane then holds the whole section and the bar (compact only: it
 * is `v-if="compact"`) sits under it. No padding is added anywhere;
 * each section starts from the pass's height, so every image is
 * deterministic. A second round exists only for the integer rounding of
 * `scrollHeight`/`clientHeight` (a fractional layout can leave 1px). At
 * desktop the overflow is the 1320px rail column's, so every desktop
 * section is fitted to about 1455px: the section's own height never
 * drives it, and the dropped-fit mutant reds P2 on the first section.
 *
 * THE PRECONDITIONS (design D4; the fix round added P5 and P6), measured
 * in ONE frame read after the fit and asserted BEFORE the 390 shot, so a
 * re-blessed column can never pass again (the 26 old 390 baselines were
 * 117px wide: the 200px rail never collapsed):
 *   P1 width   the section's box width equals the pane's content-box
 *              width (366px at a 390: the shell's 12px gutter is the
 *              page gutter) — read AFTER the fit, since a pane
 *              scrollbar before it would narrow the box
 *   P2 whole   the pane does not overflow, and the section's bottom
 *              lies at or above the bottom bar's top (390) / the pane's
 *              bottom (desktop — P2 runs before every desktop shot too)
 *   P3 one row every rail button has the same top as the first
 *   P4 seen    the active button's box lies inside the strip's box,
 *              horizontally, within 1px (a snapped scroll offset)
 *   P5 focus   (the fix round, UI review P1-1) a keyboard walk of the
 *              strip: the reader Tabs onto every button in turn and each
 *              focused button lies whole inside the strip's box (±1px).
 *              The browser's own focus scroll leaves a PARTLY visible
 *              button where it is (11 of 36 stops partly hidden before
 *              the view's focus reveal). Run once per 390 pass, before
 *              its first shot: the walk is the strip's own property
 *   P6 head    (the fix round, UI review P1-2) the view's own head fits
 *              the tier: every toggle's label on ONE line inside its
 *              pill, the note on its own line below the eyebrow
 * The desktop rail is unchanged: the 18 desktop baselines that fit the
 * pane stay byte-identical, and the screenshot comparison is the guard
 * — a strip rule written outside the media query changes the sections'
 * width at desktop (measured: TorCopyButton 1172px against 924px, the
 * rail column and the main's padding gone) and the desktop shots red.
 */
import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import { BASE } from './helpers'

/** the S2 sections + S3's card section (S-N/S-L append theirs —
 *  the glob is the registry; this list is the deterministic
 *  enumeration of TODAY's) + the anatomy's six (add-ui-page-anatomy,
 *  task 1.1: their twenty-four baselines are the first of new files) */
const SECTIONS = [
  { id: 'TorCopyButton', testid: 'sg-section-tor-copy-button' },
  { id: 'TorDetailHeader', testid: 'sg-section-tor-detail-header' },
  { id: 'TorEntityId', testid: 'sg-section-tor-entity-id' },
  { id: 'TorEntityIdCard', testid: 'sg-section-tor-entity-id-card' },
  { id: 'TorFilterBar', testid: 'sg-section-tor-filter-bar' },
  { id: 'TorListRow', testid: 'sg-section-tor-list-row' },
  { id: 'TorLoadMore', testid: 'sg-section-tor-load-more' },
  { id: 'TorMetaLine', testid: 'sg-section-tor-meta-line' },
  { id: 'Motion', testid: 'sg-section-motion' },
  { id: 'TorPageHeader', testid: 'sg-section-tor-page-header' },
  { id: 'TorPaneHeader', testid: 'sg-section-tor-pane-header' },
  { id: 'TorPopover', testid: 'sg-section-tor-popover' },
  { id: 'TorSection', testid: 'sg-section-tor-section' },
] as const

type Theme = 'light' | 'dark'

/** the two passes' viewports: the config's default, and the phone */
const DESKTOP = { width: 1440, height: 900 }
const PHONE = { width: 390, height: 844 }

/** one settled paint after a viewport change (two frames: the resize
 *  lays out on the first, paints on the second) */
function twoFrames(page: Page): Promise<void> {
  return page.evaluate(
    () => new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))),
  )
}

async function prepare(page: Page, section: string, theme: Theme, frame390: boolean, viewport: { width: number; height: number }): Promise<void> {
  await page.setViewportSize(viewport)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  const query = new URLSearchParams({ s: section, 'sg-theme': theme })
  if (frame390) query.set('sg-frame', '390')
  await page.goto(`${BASE}/_styleguide?${query.toString()}`)
  await page.getByTestId('styleguide').waitFor({ state: 'visible', timeout: 15_000 })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(350)
}

/** THE FIT (design D2): grow the viewport's height by the pane's
 *  overflow, so the pane holds the whole section. Up to three rounds:
 *  the first does the work, a second only covers the integer rounding
 *  of `scrollHeight`/`clientHeight`. */
async function fitViewportToSection(page: Page, viewport: { width: number; height: number }): Promise<void> {
  let height = viewport.height
  for (let round = 0; round < 3; round++) {
    const overflow = await page.evaluate(() => {
      const pane = document.querySelector<HTMLElement>('.shell .content')
      return pane ? pane.scrollHeight - pane.clientHeight : 0
    })
    if (overflow <= 0) return
    height += overflow
    await page.setViewportSize({ width: viewport.width, height })
    await twoFrames(page)
  }
}

/** the frame's numbers, read in ONE layout pass (design D4) */
interface Frame {
  /** `.content`'s content-box width: clientWidth minus its inline padding */
  paneContentWidth: number
  /** `.content`'s `scrollHeight − clientHeight` */
  paneOverflow: number
  paneBottom: number
  sectionWidth: number
  sectionBottom: number
  /** the bottom bar's top; null when no bar is mounted (desktop) */
  barTop: number | null
  buttonTops: number[]
  activeLeft: number
  activeRight: number
  railLeft: number
  railRight: number
  /** (P6) each head toggle's label, in line boxes (one = unbroken) */
  toggleLabelLines: number[]
  /** (P6) the note starts below the eyebrow, flush with its left edge */
  noteOnOwnLine: boolean
}

async function measureFrame(page: Page, testid: string): Promise<Frame> {
  return page.evaluate((id) => {
    const pane = document.querySelector<HTMLElement>('.shell .content')
    const section = document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
    const rail = document.querySelector<HTMLElement>('.sg-rail')
    if (!pane || !section || !rail) throw new Error('frame: the shell pane, the section or the rail is missing')
    const bar = document.querySelector<HTMLElement>('[data-testid="bottom-bar"]')
    const active = rail.querySelector<HTMLElement>('[aria-current="true"]')
    if (!active) throw new Error('frame: no rail button carries aria-current')
    const box = (el: Element) => el.getBoundingClientRect()
    const paneStyle = getComputedStyle(pane)
    // the number of line boxes an element's contents lay out on: a Range
    // over its contents yields one client rect per line box
    const lineBoxes = (el: HTMLElement): number => {
      const range = document.createRange()
      range.selectNodeContents(el)
      const tops = new Set<number>()
      for (const rect of Array.from(range.getClientRects())) {
        if (rect.width > 0 && rect.height > 0) tops.add(Math.round(rect.top))
      }
      return tops.size
    }
    const eyebrow = document.querySelector<HTMLElement>('.sg-head .tor-eyebrow')
    const note = document.querySelector<HTMLElement>('.sg-head .sg-note')
    const toggles = Array.from(document.querySelectorAll<HTMLElement>('.sg-toggles .tor-btn'))
    if (!eyebrow || !note || toggles.length === 0) throw new Error('frame: the head has no eyebrow, no note or no toggle')
    return {
      paneContentWidth: pane.clientWidth - parseFloat(paneStyle.paddingLeft) - parseFloat(paneStyle.paddingRight),
      paneOverflow: pane.scrollHeight - pane.clientHeight,
      paneBottom: box(pane).bottom,
      sectionWidth: box(section).width,
      sectionBottom: box(section).bottom,
      barTop: bar ? box(bar).top : null,
      buttonTops: [...rail.querySelectorAll<HTMLElement>('.sg-rail-btn')].map((b) => box(b).top),
      activeLeft: box(active).left,
      activeRight: box(active).right,
      railLeft: box(rail).left,
      railRight: box(rail).right,
      toggleLabelLines: toggles.map(lineBoxes),
      noteOnOwnLine: box(note).top >= box(eyebrow).bottom - 1 && Math.abs(box(note).left - box(eyebrow).left) <= 1,
    }
  }, testid)
}

/** P1 — the section is as wide as a routed page's content (±1px) */
function pinWidth(f: Frame, where: string): void {
  expect(
    Math.abs(f.sectionWidth - f.paneContentWidth),
    `P1 width (${where}): the section is ${f.sectionWidth}px, the pane's content box ${f.paneContentWidth}px`,
  ).toBeLessThanOrEqual(1)
}

/** P2 — the whole section in the pane, nothing under the bar (390) or
 *  past the pane's bottom (desktop) */
function pinWhole(f: Frame, where: string, compact: boolean): void {
  expect(f.paneOverflow, `P2 whole (${where}): the pane overflows by ${f.paneOverflow}px`).toBeLessThanOrEqual(0)
  if (compact) {
    expect(f.barTop, `P2 whole (${where}): the compact shell mounts its bottom bar`).not.toBeNull()
    expect(f.sectionBottom, `P2 whole (${where}): the section's bottom ${f.sectionBottom} lies under the bar's top ${f.barTop}`).toBeLessThanOrEqual(f.barTop!)
  } else {
    expect(f.sectionBottom, `P2 whole (${where}): the section's bottom ${f.sectionBottom} lies past the pane's bottom ${f.paneBottom}`).toBeLessThanOrEqual(f.paneBottom)
  }
}

/** P3 — the strip is one row: every button shares the first one's top */
function pinOneRow(f: Frame, where: string): void {
  const first = f.buttonTops[0]
  expect(first, `P3 one row (${where}): the rail has buttons`).toBeDefined()
  const wrapped = f.buttonTops.filter((top) => Math.abs(top - first!) > 0.5).length
  expect(wrapped, `P3 one row (${where}): ${wrapped} of ${f.buttonTops.length} rail buttons sit on another row`).toBe(0)
}

/** P4 — the active button is inside the strip's box, horizontally (±1px) */
function pinActiveSeen(f: Frame, where: string): void {
  expect(
    f.activeLeft,
    `P4 active seen (${where}): the active button's left ${f.activeLeft} lies before the strip's left ${f.railLeft}`,
  ).toBeGreaterThanOrEqual(f.railLeft - 1)
  expect(
    f.activeRight,
    `P4 active seen (${where}): the active button's right ${f.activeRight} lies past the strip's right ${f.railRight}`,
  ).toBeLessThanOrEqual(f.railRight + 1)
}

/** P5 — a keyboard walk of the strip (the fix round, UI review P1-1): the
 *  reader Tabs onto every button in turn, and each focused button lies
 *  whole inside the strip's box (±1px). The walk starts at the last stop
 *  before the strip (the frame toggle) and must land on the strip's
 *  buttons in DOM order; the view's focus reveal is what keeps each one
 *  whole. Once per 390 pass. */
async function pinFocusSeen(page: Page, where: string): Promise<void> {
  const buttons = page.locator('.sg-rail-btn')
  const count = await buttons.count()
  expect(count, `P5 focus seen (${where}): the rail has buttons`).toBeGreaterThan(0)
  const order = await buttons.evaluateAll((els) => els.map((el) => el.getAttribute('data-testid')))
  await page.getByTestId('sg-frame-toggle').focus()
  const stops: Array<{ id: string | null; left: number; right: number; railLeft: number; railRight: number }> = []
  for (let i = 0; i < count; i++) {
    await page.keyboard.press('Tab')
    await twoFrames(page)
    stops.push(
      await page.evaluate(() => {
        const el = document.activeElement
        const rail = document.querySelector<HTMLElement>('.sg-rail')
        if (!el || !rail) throw new Error('focus walk: no active element or no rail')
        const b = el.getBoundingClientRect()
        const r = rail.getBoundingClientRect()
        return { id: el.getAttribute('data-testid'), left: b.left, right: b.right, railLeft: r.left, railRight: r.right }
      }),
    )
  }
  // leave the page as `prepare` had it, focus-wise
  await page.evaluate(() => {
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
  })
  expect(stops.map((s) => s.id), `P5 focus seen (${where}): the walk did not stay on the strip, in DOM order`).toEqual(order)
  const hidden = stops.filter((s) => !(s.left >= s.railLeft - 1 && s.right <= s.railRight + 1))
  expect(
    hidden.length,
    `P5 focus seen (${where}): ${hidden.length} of ${count} Tab stops leave the focused button partly hidden: ${hidden.map((s) => s.id).join(', ')}`,
  ).toBe(0)
}

/** P6 — the head fits the tier (the fix round, UI review P1-2): no toggle
 *  label breaks inside its pill, and the note stands on its own line */
function pinHeadFits(f: Frame, where: string): void {
  const broken = f.toggleLabelLines.filter((lines) => lines !== 1).length
  expect(
    broken,
    `P6 head (${where}): ${broken} of ${f.toggleLabelLines.length} toggle labels break inside their pill (line boxes: ${f.toggleLabelLines.join(', ')})`,
  ).toBe(0)
  expect(f.noteOnOwnLine, `P6 head (${where}): the note does not stand on its own line below the eyebrow`).toBe(true)
}

test.describe.serial('the styleguide sections', () => {
  for (const theme of ['light', 'dark'] as const) {
    for (const frame390 of [false, true]) {
      test(`every section (${theme}, ${frame390 ? '390px' : 'desktop'})`, async ({ page }) => {
        const viewport = frame390 ? PHONE : DESKTOP
        const tier = frame390 ? '390' : 'desktop'
        // one baseline per section × theme × frame: the rail + toggles
        // are part of the view's anatomy and stay in every shot
        for (const section of SECTIONS) {
          const where = `${section.id} ${theme} ${tier}`
          // 1. the pass's viewport, then the page
          await prepare(page, section.id, theme, frame390, viewport)
          const target = page.getByTestId(section.testid)
          await target.waitFor({ state: 'visible', timeout: 10_000 })
          // 2. the fit: the pane holds the whole section (design D2)
          await fitViewportToSection(page, viewport)
          // 3. the pins, before any shot (design D4): P2 at both tiers;
          //    P1, P3, P4 and P6 at 390 only — the desktop rail is
          //    unchanged; P5's keyboard walk once per 390 pass, before
          //    its first shot
          const frame = await measureFrame(page, section.testid)
          pinWhole(frame, where, frame390)
          if (frame390) {
            pinWidth(frame, where)
            pinOneRow(frame, where)
            pinActiveSeen(frame, where)
            pinHeadFits(frame, where)
            if (section === SECTIONS[0]) await pinFocusSeen(page, `${theme} ${tier}`)
          }
          await expect(target).toHaveScreenshot(`styleguide-${section.id}-${theme}-${tier}.png`, {
            maxDiffPixelRatio: 0.001,
            animations: 'disabled',
            caret: 'hide',
          })
        }
      })
    }
  }
})
