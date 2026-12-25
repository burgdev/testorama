/**
 * Journeys: keeping a test run forever (openspec add-pin-to-cli-and-ui).
 *
 * The law this journey pins: the retention pin is ONE control on the
 * run's own page (the ⋮ menu, beside the Hide item — the pin's sibling),
 * the pin direction is one click (safe and reversible — granting the
 * sweep's protection needs no confirmation), and the unpin direction
 * ALWAYS confirms (the resumed ladder is an off-screen consequence —
 * the hide family's grammar). The state shows twice: the report's
 * sub-row tag and the runs list's pinned chip (the triage exceptions
 * family); both are data, ungated.
 *
 * The journey pins the whole flow on a DEDICATED seeded target
 * (journey-pin#1 — pinning a demo-seed run would exempt it from the
 * sweep for every other journey): setup and teardown through the public
 * API (the seeder's road); the JOURNEY below only touches the UI.
 *
 * THE EVIDENCE PAIR (A18, the change's design §7): each shot is taken
 * BEFORE its assertion — the base side's run reds only after the
 * pictures exist. The three shots: the open ⋮ menu (with the Keep
 * forever item), the tagged report sub row, the badged runs-list row —
 * at 1440 and 390, light and dark, both sides by this ONE committed
 * recipe.
 */
import { test, expect, appReady } from './helpers'

const TARGET_REF = 'journey-pin#1'

/** setup/teardown (not journey): the gate must start and end from the
 *  same state every run — if a previously FAILED run left the target
 *  pinned, unpin it through the public API. Setup may use the wire (the
 *  seeder does too); the JOURNEY below only touches the UI. */
async function setTargetPinned(pinned: boolean): Promise<void> {
  const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const list = (await (await fetch(`${base}/api/v1/projects/demo/testruns?show=hidden&limit=100`)).json()) as {
    data?: Array<{ id: string; externalRef?: string; pinned?: boolean }>
  }
  const target = (list.data ?? []).find((r) => r.externalRef === TARGET_REF)
  if (!target) return
  if (target.pinned !== pinned) {
    await fetch(`${base}/api/v1/projects/demo/testruns/${target.id}/${pinned ? 'pin' : 'unpin'}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ reason: 'journey setup' }),
    })
  }
}

/** the target's id, read through the public API (the badge's testid and
 *  the teardown's road both need it) */
async function targetId(): Promise<string> {
  const base = process.env.TOR_JOURNEY_BASE ?? 'http://127.0.0.1:8891'
  const list = (await (await fetch(`${base}/api/v1/projects/demo/testruns?limit=100`)).json()) as {
    data?: Array<{ id: string; externalRef?: string }>
  }
  const target = (list.data ?? []).find((r) => r.externalRef === TARGET_REF)
  if (!target) throw new Error(`journey: ${TARGET_REF} not seeded — run seed-journey.sh first`)
  return target.id
}

const CELLS: { name: string; theme: 'light' | 'dark'; touch: boolean; w: number; h: number }[] = [
  { name: '1440 light', theme: 'light', touch: false, w: 1440, h: 900 },
  { name: '1440 dark', theme: 'dark', touch: false, w: 1440, h: 900 },
  { name: '390 touch light', theme: 'light', touch: true, w: 390, h: 844 },
  { name: '390 touch dark', theme: 'dark', touch: true, w: 390, h: 844 },
]

for (const c of CELLS) {
  test.describe(`keep forever (${c.name})`, () => {
    test.use({ viewport: { width: c.w, height: c.h }, hasTouch: c.touch, isMobile: c.touch, colorScheme: c.theme, reducedMotion: 'reduce' })
    test.beforeEach(async ({ page }) => {
      await page.addInitScript((t) => localStorage.setItem('testorama.theme', t), c.theme)
      await setTargetPinned(false)
      await page.goto('/projects/demo/testruns')
      await appReady(page)
      await expect(page.locator('a.ref', { hasText: TARGET_REF })).toBeVisible()
    })

    test.afterEach(async () => {
      // leave the shared seed state honest even when a leg fails mid-way
      await setTargetPinned(false)
    })

    test('Keep forever in the report menu: one click, the tag and the badge, then the confirmed unpin', async ({ page, clean }) => {
      const id = await targetId()
      const shot = (name: string) => test.info().outputPath(`pin-${name}-${c.theme}-${c.w}.png`)

      // the runs list row starts unbadged
      await expect(page.getByTestId(`run-pinned-${id}`)).toHaveCount(0)

      // open the dedicated target's report
      await page.locator('a.ref', { hasText: TARGET_REF }).click()
      await expect(page.getByTestId('testrun-report')).toBeVisible()

      // the ⋮ menu offers Keep forever — SHOT BEFORE THE ASSERTION (the
      // base side's run reds only after the pictures exist: A18's law)
      await page.getByTestId('report-menu').click()
      await expect(page.locator('.rp-menu')).toBeVisible()
      await page.screenshot({ path: shot('menu') })
      const keep = page.getByRole('menuitem', { name: 'Keep forever' })
      await expect(keep).toBeVisible()
      // the item sits immediately before the Hide item (its sibling)
      await expect(page.getByTestId('menu-hide')).toBeVisible()

      // pin is ONE click: no dialog, the toast names the exemption, the
      // sub row gains the tag
      await keep.click()
      await expect(page.getByTestId('pin-confirm-dialog')).toHaveCount(0)
      const toast = page.getByTestId('toast').filter({ hasText: 'Run pinned: exempt from the retention sweep' })
      await expect(toast).toBeVisible()
      await expect(page.getByTestId('rp-pinned-tag')).toBeVisible()
      await expect(page.getByTestId('rp-pinned-tag')).toHaveAttribute(
        'title',
        'pinned: exempt from the retention sweep and quota tiers; pinned bytes still count toward quota',
      )
      // SHOT BEFORE THE ASSERTION: the tagged report sub row
      await page.screenshot({ path: shot('tag'), fullPage: true })
      clean('run pinned from the report (one click, the toast, the tag)')

      // back to the list: the row gained the badge — SHOT FIRST
      await page.goto('/projects/demo/testruns')
      await appReady(page)
      const row = page.locator('a.ref', { hasText: TARGET_REF })
      await expect(row).toBeVisible()
      await page.screenshot({ path: shot('badge'), fullPage: true })
      const badge = page.getByTestId(`run-pinned-${id}`)
      await expect(badge).toBeVisible()
      await expect(badge).toHaveAttribute(
        'title',
        'pinned: exempt from the retention sweep and quota tiers; pinned bytes still count toward quota',
      )
      clean('the runs list row carries the badge')

      // the report again: the label flipped with the state
      await row.click()
      await expect(page.getByTestId('testrun-report')).toBeVisible()
      await expect(page.getByTestId('rp-pinned-tag')).toBeVisible()

      // the unpin ALWAYS confirms: the dialog names the resumed ladder
      await page.getByTestId('report-menu').click()
      await page.getByRole('menuitem', { name: 'Stop keeping forever' }).click()
      const dialog = page.getByTestId('pin-confirm-dialog')
      await expect(dialog).toBeVisible()
      await expect(dialog).toContainText('Stop keeping this test run?')
      await expect(dialog).toContainText('retention ladder resumes at the next sweep')
      await expect(dialog).toContainText('Pinning again before that sweep restores the protection')

      // Cancel leaves the run pinned
      await page.getByTestId('pin-cancel').click()
      await expect(dialog).toHaveCount(0)
      await expect(page.getByTestId('rp-pinned-tag')).toBeVisible()
      clean('the unpin dialog opened and Cancel left it pinned')

      // confirm: the unpin posts, the toast names the ladder, the tag
      // and the badge leave
      await page.getByTestId('report-menu').click()
      await page.getByRole('menuitem', { name: 'Stop keeping forever' }).click()
      await page.getByTestId('pin-confirm').click()
      await expect(page.getByTestId('toast').filter({ hasText: 'Run unpinned: the retention ladder resumes at the next sweep' })).toBeVisible()
      await expect(page.getByTestId('rp-pinned-tag')).toHaveCount(0)
      clean('run unpinned with confirmation')

      // the list's badge left with the row
      await page.goto('/projects/demo/testruns')
      await appReady(page)
      await expect(page.locator('a.ref', { hasText: TARGET_REF })).toBeVisible()
      await expect(page.getByTestId(`run-pinned-${id}`)).toHaveCount(0)
      clean('the badge left the runs list row')
    })
  })
}
