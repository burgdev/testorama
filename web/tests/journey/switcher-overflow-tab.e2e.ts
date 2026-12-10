/**
 * fix-switcher-overflow-tab-trap (design 4, pins 1, 2 and 7): a scroller
 * the platform focuses is a STEP of the popover's Tab order. The report
 * trail's switcher in All runs with its list overflowing: Tab from the
 * quick filter rests on the list (the panel open), the next on the scope
 * toggle (then Load more where a next page exists), the next closes the
 * panel on the control after the trigger; backward from the toggle, the
 * list, the filter, the trigger. Escape from the list returns to the
 * trigger. The grouping picker's walk (the guard) rests on controls alone.
 *
 * The world: nine testruns of distinct refs created here (a stamp), so the
 * All runs list overflows at every width; each cell READS the overflow
 * before it walks and states its branch. Whether a next page exists is read
 * as a stable fact (the list's page is 50): the seed holds fewer, so the
 * scope toggle is the last control, and the cell says so.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const STAMP = Date.now().toString(36)
const world: { current: string } = { current: '' }

test.beforeAll(async ({ request }) => {
  for (let i = 0; i < 9; i++) {
    const r = await request.post(`/api/v1/projects/${PROJECT}/testruns`, { data: { external_ref: `sot-${STAMP}-${i}`, title: `Tab trap ${STAMP} ${i}` } })
    expect([200, 201]).toContain(r.status())
    const b = (await r.json()) as { data?: { id: string } | null; id?: string }
    world.current = b.data?.id ?? b.id!
  }
})

/** where focus is, in words the assertions read */
async function where(page: Page): Promise<string> {
  return page.evaluate(() => {
    const a = document.activeElement as HTMLElement | null
    if (!a) return 'none'
    const t = a.getAttribute('data-testid')
    if (t) return t
    if (a.classList.contains('rs-list')) return 'list'
    if (a.closest('.tor-pop')) return `in-panel:${a.tagName.toLowerCase()}`
    return `out:${a.tagName.toLowerCase()}:${a.getAttribute('data-testid') ?? a.getAttribute('aria-label') ?? a.className}`
  })
}
const panelOpen = (page: Page) => page.locator('[data-testid="run-switcher-pop"]').count()
/** the panel is gone (auto-retrying, the clock bounding the fact only):
 *  the exit fade's end TorPopover reaches by unmounting the panel —
 *  the fact the old `settle` helper's fixed 450 ms ("Vue's flush and
 *  the exit fade") slept for and masked (fix-test-mechanics-batch
 *  item 2: a fact wait per site, the settle helper retired) */
const panelGone = (page: Page, because: string) =>
  expect(page.locator('[data-testid="run-switcher-pop"]'), because).toHaveCount(0)

async function openAllRuns(page: Page, cell: string) {
  await page.goto(`/projects/${PROJECT}/testruns/${world.current}/report`)
  await appReady(page)
  await page.getByTestId('run-switcher').first().click()
  await expect(page.getByTestId('run-switcher-pop')).toBeVisible()
  const scope = page.getByTestId('run-switcher-scope')
  if ((await scope.getAttribute('aria-pressed')) === 'true') await scope.click()
  await expect(scope, `${cell}: All runs`).toHaveAttribute('aria-pressed', 'false')
  // the list's content settles after the toggle (the old fixed 450 ms
  // reached for Vue's flush): its height read twice alike, auto-retrying
  await expect
    .poll(
      async () => {
        const read = () => page.locator('.rs-list').evaluate((el) => `${el.scrollHeight}/${el.clientHeight}`)
        const a = await read()
        const b = await read()
        return a === b ? a : null
      },
      { timeout: 8_000, message: `${cell}: the list's height settles after the scope toggle (two consecutive reads equal)` },
    )
    .not.toBeNull()
  const m = await page.locator('.rs-list').evaluate((el) => ({ sh: el.scrollHeight, ch: el.clientHeight }))
  const more = await page.getByText('Load older runs').count()
  console.log(`world ${cell}: list ${m.sh} in ${m.ch} (${m.sh > m.ch ? 'overflowing branch' : 'fitting branch'}); next page: ${more ? 'yes (Load more follows the toggle)' : 'no (the toggle is the last control)'}`)
  expect(m.sh, `${cell}: the list overflows (the stated precondition)`).toBeGreaterThan(m.ch)
  return { more: more > 0 }
}

const CELLS: { name: string; theme: 'light' | 'dark'; touch: boolean; w: number; h: number }[] = [
  { name: '1440 light', theme: 'light', touch: false, w: 1440, h: 900 },
  { name: '1440 dark', theme: 'dark', touch: false, w: 1440, h: 900 },
  { name: '390 touch light', theme: 'light', touch: true, w: 390, h: 844 },
]

for (const c of CELLS) {
  test.describe(c.name, () => {
    test.use({ viewport: { width: c.w, height: c.h }, hasTouch: c.touch, isMobile: c.touch, colorScheme: c.theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), c.theme)
    })

    test('pin 1: forward, filter, list, toggle (Load more), out', async ({ page }) => {
      const { more } = await openAllRuns(page, c.name)
      await page.getByTestId('run-switcher-filter').focus()
      await page.keyboard.press('Tab')
      expect(await where(page), 'Tab from the filter rests on the list').toBe('list')
      expect(await panelOpen(page), 'the panel stays open on the list').toBe(1)
      if (c.w === 1440) {
        const ring = await page.locator('.rs-list').evaluate((el) => { const s = getComputedStyle(el); return { style: s.outlineStyle, width: s.outlineWidth, color: s.outlineColor, offset: s.outlineOffset } })
        console.log(`ring ${c.name}: ${JSON.stringify(ring)}`)
        expect(ring.style).toBe('solid')
        expect(ring.color).toBe(c.theme === 'light' ? 'rgb(4, 108, 115)' : 'rgb(39, 202, 133)')
        await page.screenshot({ path: test.info().outputPath(`after-list-focused-${c.theme}-${c.w}.png`) })
      }
      await page.keyboard.press('Tab')
      expect(await where(page), 'the next Tab rests on the scope toggle').toBe('run-switcher-scope')
      expect(await panelOpen(page)).toBe(1)
      if (more) {
        await page.keyboard.press('Tab')
        expect(await where(page), 'a next page exists: Load more follows').toMatch(/tor-more/)
      } else console.log(`state ${c.name}: no next page, the toggle is the last control`)
      await page.keyboard.press('Tab')
      await panelGone(page, 'the last Tab closes the panel')
      const out = await where(page)
      console.log(`out ${c.name}: ${out}`)
      expect(out, 'focus lands on the control after the trigger').toBe(c.touch ? 'report-back-btn' : 'user-chip')
    })

    test('pin 2: backward, toggle, list, filter, trigger; Escape from the list returns to the trigger', async ({ page }) => {
      await openAllRuns(page, c.name)
      await page.getByTestId('run-switcher-scope').focus()
      await page.keyboard.press('Shift+Tab')
      expect(await where(page), 'Shift+Tab from the toggle rests on the list').toBe('list')
      expect(await panelOpen(page)).toBe(1)
      await page.keyboard.press('Shift+Tab')
      expect(await where(page), 'the next rests on the filter').toBe('run-switcher-filter')
      expect(await panelOpen(page)).toBe(1)
      await page.keyboard.press('Shift+Tab')
      await panelGone(page, 'the next Shift+Tab closes on the trigger')
      expect(await where(page), 'the next closes on the trigger').toBe('run-switcher')
      // Escape from the list
      await page.getByTestId('run-switcher').first().click()
      await expect(page.getByTestId('run-switcher-pop')).toBeVisible()
      await page.getByTestId('run-switcher-filter').focus()
      await page.keyboard.press('Tab')
      expect(await where(page)).toBe('list')
      await page.keyboard.press('Escape')
      await panelGone(page, 'Escape closes the panel')
      expect(await where(page), 'Escape returns to the trigger').toBe('run-switcher')
    })
  })
}

test.describe('pin 7: the grouping picker (the guard)', () => {
  test.use({ viewport: { width: 1440, height: 900 } })
  test('the Test runs list picker walks its controls alone, never a scroller', async ({ page }) => {
    await page.goto(`/projects/${PROJECT}/testruns`)
    await appReady(page)
    await page.getByTestId('group-by-add').first().click()
    await expect(page.locator('.tgp-pop')).toBeVisible()
    // the picker's content is rendered (the old fixed 450 ms reached
    // for Vue's flush): the combobox's option list carries its rows —
    // auto-retrying, the clock bounding the fact only
    await expect(page.locator('.tgp-pop [role="option"]').first(), 'the picker entrance: the options render').toBeVisible()
    const seen: string[] = []
    for (let i = 0; i < 14; i++) {
      const info = await page.evaluate(() => {
        const a = document.activeElement as HTMLElement
        const cs = getComputedStyle(a)
        const scroller = !a.hasAttribute('tabindex') && ((cs.overflowY === 'auto' || cs.overflowY === 'scroll') && a.scrollHeight > a.clientHeight)
        return { tag: a.tagName.toLowerCase(), inPanel: !!a.closest('.tgp-pop'), scroller }
      })
      expect(info.scroller, `step ${i}: focus is never on a scroller`).toBe(false)
      seen.push(`${info.tag}${info.inPanel ? '' : '(out)'}`)
      if (!info.inPanel && i > 0) break
      await page.keyboard.press('Tab')
    }
    console.log(`picker walk: ${seen.join(' > ')}`)
    expect(seen.at(-1) ?? '', 'the walk leaves the panel').toContain('(out)')
  })
})
