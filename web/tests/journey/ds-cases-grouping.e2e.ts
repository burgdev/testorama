/**
 * ds-cases-grouping (openspec unify-defects-runs-look, task 3.3 + the UI
 * pre-review's F1): Cases' one Group by control at the phone tier — the
 * compact form (the None chip kept, the add button's WORD dropped alone,
 * N10) so Cases reads the registry's own compact grammar at 390 and 360.
 * One family by the owner's "defect view and test run look similiar".
 *
 * THE 44px FLOOR (openspec fix-grouping-control-and-defect-head, F1,
 * design 8's P5): on a touch screen the control's boxes ARE the floor,
 * measured — never read off a style. Before the fix-forward the add
 * stood 44 x 37, the pick 60 x 36 and the x 21 x 36: the shared
 * `.tor-hit` band is as wide as its control and the row under it ate the
 * lower 8 px (the opus UI re-confirmation's grid). Now the primitive's
 * own coarse block makes the chip's painted box 44 tall with its two
 * buttons (the floor is the primitive's, on every host).
 */
import { expect, type Page } from '@playwright/test'
import { test, appReady, assertPickerKeepsPageInside } from './helpers'

const TIERS = [
  ['1440', { width: 1440, height: 900 }, false],
  ['390', { width: 390, height: 844 }, true],
  ['360', { width: 360, height: 800 }, true],
] as const

const BASE = () => process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'

/** the effective hit box of `sel`'s nth match (the floors journeys' own
 *  probe): from its centre, walk each way while elementFromPoint stays
 *  inside the control. A fractional edge (a 44px box at x 225.5) costs
 *  no pixel: the walk runs from the floored AND the ceiled centre and
 *  keeps the wider reach */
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

for (const [name, vp, touch] of TIERS) {
  test(`the cases grouping control at ${name}: the compact form drops the add word alone on a phone`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: BASE(),
      viewport: { width: vp.width, height: vp.height },
      hasTouch: touch,
      isMobile: touch,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    await page.goto('/projects/demo/testcases')
    await appReady(page)
    const control = page.getByTestId('cases-grouping')
    await expect(control).toBeVisible()
    // the compact form's law (design 5, N10): the WORD's visibility is
    // the tier's, the ACCESSIBLE NAME keeps it either way
    const word = control.locator('.tgl-addword')
    const add = control.locator('[data-testid="cases-grouping-add"]')
    if (touch) {
      await expect(word, `${name}: the compact add button carries no visible word`).toHaveCount(0)
    } else {
      await expect(word, `${name}: the wide tier keeps the word`).toHaveCount(1)
    }
    const labelled = await add.getAttribute('aria-label')
    expect(labelled, 'the add button\'s accessible name kept').toContain('Add a grouping level')
    await context.close()
  })
}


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

// ── the 44px floor (fix-grouping-control-and-defect-head, F1; design 8's P5, Cases) ──

for (const [name, vp] of [['390', { width: 390, height: 844 }], ['360', { width: 360, height: 800 }]] as const) {
  test(`the cases grouping control at ${name} on a touch screen: the add, the pick and the x measure 44 by 44, the chip stands 44 tall (fix-grouping-control-and-defect-head F1)`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: BASE(),
      viewport: { width: vp.width, height: vp.height },
      hasTouch: true,
      isMobile: true,
      reducedMotion: 'reduce',
    })
    const page = await context.newPage()
    // FLAT: the add trigger's box, measured from its centre (the compact
    // form is the glyph alone: 30 wide and 24 tall without the floor)
    await page.goto('/projects/demo/testcases')
    await appReady(page)
    await expect(page.getByTestId('cases-grouping')).toBeVisible()
    const flat = await hitBox(page, '[data-testid="cases-grouping-add"]')
    expect(flat.w, `${name}: from flat the add stands 44 wide (measured ${flat.w}x${flat.h})`).toBeGreaterThanOrEqual(44)
    expect(flat.h, `${name}: from flat the add stands 44 tall (measured ${flat.w}x${flat.h})`).toBeGreaterThanOrEqual(44)
    // THE ADD: a tap on the trigger, the picker's Package row (its click
    // is the DOM's own: the picker's placement at 390 is
    // improve-dashboards-2's fix, not this control's — the pin measures
    // the control). Cases' ceiling is one: the add button leaves
    await page.getByTestId('cases-grouping-add').click()
    await expect(page.locator('[data-testid="cases-grouping-add-field-package"]')).toBeAttached()
    await page.evaluate(() => document.querySelector<HTMLElement>('[data-testid="cases-grouping-add-field-package"]')!.click())
    await expect(page).toHaveURL(/view=tree/)
    await expect(page.getByTestId('cases-grouping-0')).toBeVisible()
    await expect(page.getByTestId('cases-grouping-add'), 'at Cases\' ceiling the add button is gone').toHaveCount(0)
    await page.waitForTimeout(200) // the picker's exit fade
    // UNDER ONE LEVEL: the chip's pick and remove boxes, the chip itself
    const pick = await hitBox(page, '[data-testid="cases-grouping-0"]')
    const x = await hitBox(page, '[data-testid="cases-grouping-remove-0"]')
    expect(pick.w, `${name}: the pick stands 44 wide (measured ${pick.w}x${pick.h})`).toBeGreaterThanOrEqual(44)
    expect(pick.h, `${name}: the pick stands 44 tall (measured ${pick.w}x${pick.h})`).toBeGreaterThanOrEqual(44)
    expect(x.w, `${name}: the x stands 44 wide (measured ${x.w}x${x.h})`).toBeGreaterThanOrEqual(44)
    expect(x.h, `${name}: the x stands 44 tall (measured ${x.w}x${x.h})`).toBeGreaterThanOrEqual(44)
    // the chip's PAINTED box takes the floor (nothing a chip contains
    // paints outside it): Cases' quick row gives no band of its own
    const chip = await page.getByTestId('cases-grouping-chip-0').evaluate((el) => el.getBoundingClientRect().height)
    expect(chip, `${name}: the chip's box stands 44 tall`).toBeGreaterThanOrEqual(44)
    // G1: the pick's and the x's paint stays inside the chip's border
    for (const [btn, label] of [['[data-testid="cases-grouping-0"]', 'pick'], ['[data-testid="cases-grouping-remove-0"]', 'x']] as const) {
      const p = await paintInsideChip(page, btn, '[data-testid="cases-grouping-chip-0"]')
      expect(p.clip, `${label}: the fill is clipped to the padding box`).toBe('padding-box')
      expect(p.top, `${label}: the fill starts inside the chip's border (${p.top} vs ${p.innerTop})`).toBeGreaterThanOrEqual(p.innerTop - 0.5)
      expect(p.bottom, `${label}: the fill ends inside the chip's border (${p.bottom} vs ${p.innerBottom})`).toBeLessThanOrEqual(p.innerBottom + 0.5)
    }
    await context.close()
  })
}

// ── fix-popover-wrapper-overhang, P4: the add picker's wrapper shifts, the page stays inside ──
for (const [name, vp] of [['390', { width: 390, height: 844 }], ['360', { width: 360, height: 800 }]] as const) {
  test(`the cases add picker at ${name} on a touch screen: the page stays ${name} wide and the tab bar stays put (fix-popover-wrapper-overhang P4)`, async ({ browser }) => {
    const context = await browser.newContext({
      baseURL: BASE(),
      viewport: { width: vp.width, height: vp.height },
      hasTouch: true,
      isMobile: true,
      reducedMotion: 'no-preference',
    })
    const page = await context.newPage()
    await page.goto('/projects/demo/testcases')
    await appReady(page)
    await assertPickerKeepsPageInside(page, 'cases-grouping-add', `cases add @${name}`)
    await context.close()
  })
}
